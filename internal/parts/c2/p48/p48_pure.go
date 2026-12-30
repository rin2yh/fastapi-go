//go:build !arm64 && !amd64

package p48

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p47"
	"unsafe"
)

func Fn232(m *base.Module, l0 int32) int32 {
	a := m.M
	var i1, d, i2, dg, i3, i4, i5, dh, di, bK, cc, dj, dk, dl, dm, dn int32
	var do, cd, i6, i7, i8, i9, ce, dp, cf, dq, ja, dr, cg, jb, ds, jc int32
	var dt, du, dv, dw, dx, dy, dz, ch, s, aY, dA, dB, ci, jd, je, aA int32
	var bL, ah, jf, jg, dC, dD, jh, dE, dF, cj, aZ, ji, jj, ck, bM, cl int32
	var cm, bN, bO, cn, co, bP, cp, jk, jl, dG, dH, bQ, jm, bR, dI, dJ int32
	var jn, dK, dL, cq, bS, dM, jo, dN, dO, cr, cs, dP, dQ, dR, dS, dT int32
	var ct, cu, jp, jq, jr, dU, Q, js, dV, jt, dW, ai, ju, dX, jv, dY int32
	var jw, dZ, jx, d0, jy, d1, jz, d2, jA, jB, d3, a0, d4, d5, d6, d7 int32
	var jC, jD, d8, jE, jF, cv, jG, d9, jH, jI, jJ, cw, jK, jL, jM, jN int32
	var cx, jO, jP, ea, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, cy int32
	var j1, a1, j2, z, cz, eb, ec, aB, ed, aC, ee, j3, j4, j5, ef, eg int32
	var aD, eh, j6, j7, j8, ei, ej, aE, ek, j9, ka, kb, el, em, en, eo int32
	var ep, kc, kd, aj, eq, ke, er, aF, es, kf, kg, kh, et, eu, ev, ew int32
	var cA, ki, kj, kk, R, ex, ey, bT, ez, aG, eA, kl, km, kn, eB, eC int32
	var aH, eD, ko, kp, kq, eE, eF, eG, eH, bU, kr, ks, kt, j, bV, eI int32
	var eJ, eK, Z, eL, aI, eM, ku, kv, kw, eN, eO, aJ, eP, kx, ky, kz int32
	var eQ, eR, aK, eS, kA, kB, kC, eT, eU, aL, eV, kD, kE, kF, eW, eX int32
	var eY, eZ, e0, kG, kH, ak, e1, kI, e2, aM, e3, kJ, kK, kL, e4, e5 int32
	var e6, e7, e8, kM, kN, al, e9, kO, fa, aN, fb, kP, kQ, kR, fc, fd int32
	var fe, ff, fg, kS, kT, am, fh, kU, fi, aO, fj, kV, kW, kX, fk, fl int32
	var fm, fn, kY, kZ, aP, k0, k1, a2, aQ, fo, fp, fq, fr, fs, ft, k2 int32
	var k3, k4, fu, fv, cB, k5, k6, k7, k8, l, fw, aR, fx, k9, la, lb int32
	var fy, fz, lc, ld, le, cC, fA, lf, lg, lh, a3, li, lj, lk, ll, A int32
	var lm, bW, ln, lo, fB, lp, lq, fC, lr, ls, a4, fD, fE, lt, lu, lv int32
	var fF, fG, n, fH, bX, fI, lw, lx, ly, fJ, fK, lz, lA, lB, cD, fL int32
	var lC, lD, lE, a5, lF, lG, lH, lI, B, lJ, bY, lK, lL, fM, cE, lM int32
	var lN, fN, lO, lP, a6, fO, fP, lQ, lR, lS, fQ, fR, h, fS, aS, fT int32
	var lT, lU, lV, fU, fV, lW, lX, lY, fW, fX, lZ, l1, l2, fY, fZ, l3 int32
	var l4, l5, cF, f0, l6, l7, l8, a7, l9, ma, mb, mc, aa, md, a8, f1 int32
	var f2, me, mf, mg, f3, f4, o, f5, a9, f6, mh, mi, mj, f7, f8, mk int32
	var ml, mm, f9, ga, mn, mo, mp, cG, gb, mq, mr, ms, ba, mt, mu, mv int32
	var mw, S, mx, my, cH, gc, bb, gd, ge, mz, mA, mB, gf, gg, f, gh int32
	var an, gi, mC, mD, mE, gj, gk, mF, mG, mH, gl, gm, mI, mJ, mK, gn int32
	var gp, mL, mM, mN, gq, gr, mO, mP, mQ, cI, gs, mR, mS, mT, bc, mU int32
	var mV, mW, mX, T, mY, mZ, cJ, gt, bd, cK, gu, m0, m1, m2, gv, gw int32
	var m3, m4, ab, m5, gx, m6, gy, m7, m8, ao, gz, gA, cL, gB, i, gC int32
	var gD, gE, g, bZ, gF, gG, k, cM, b0, cN, gH, m9, na, e, cO, gI int32
	var nb, nc, gJ, gK, nd, ne, gL, gM, gN, nf, ng, gO, gP, nh, ni, gQ int32
	var gR, gS, nj, nk, gT, gU, nl, nm, gV, gW, gX, nn, no, gY, gZ, np int32
	var nq, g0, g1, g2, nr, ns, g3, g4, nt, nu, g5, g6, g7, nv, nw, g8 int32
	var cP, t, g9, ha, nx, ny, nz, hb, hc, nA, nB, nC, hd, he, nD, nE int32
	var nF, cQ, hf, nG, nH, nI, be, nJ, nK, nL, nM, p, nN, cR, nO, nP int32
	var hg, nQ, nR, ac, nS, hh, nT, hi, nU, nV, cS, hj, hk, nW, nX, bf int32
	var nY, nZ, n0, hl, n1, n2, hm, hn, ho, hp, u, hq, hr, n3, n4, n5 int32
	var hs, ht, n6, n7, n8, hu, hv, n9, oa, ob, cT, hw, oc, od, oe, bg int32
	var of, og, oh, oi, q, oj, b1, ok, ol, hx, om, on, ad, oo, hy, op int32
	var hz, oq, or, cU, hA, hB, os, ot, bh, ou, ov, ow, hC, ox, oy, hD int32
	var hE, hF, hG, ae, hH, hI, oz, oA, oB, bi, oC, oD, oE, oF, ap, oG int32
	var bj, hJ, oH, oI, aq, hK, hL, oJ, oK, oL, hM, oM, oN, hN, hO, hP int32
	var hQ, oO, oP, ar, oQ, hR, hS, oR, oS, oT, hT, hU, hV, hW, hX, hY int32
	var hZ, h0, O, h1, cV, h2, oU, oV, oW, cW, h3, oX, oY, oZ, bk, o0 int32
	var o1, o2, o3, af, o4, bl, h4, h5, o5, o6, o7, h6, h7, P, h8, cX int32
	var h9, o8, o9, pa, cY, ia, pb, pc, pd, bm, pe, pf, pg, ph, ag, pi int32
	var bn, ib, ic, pj, pk, pl, id, ie, aT, ig, ih, pm, pn, po, ii, ij int32
	var bo, bp, bq, ik, br, cZ, c0, c1, il, bs, U, V, im, in, io, ip int32
	var bt, bu, bv, iq, K, L, N, W, X, Y, bw, bx, by, ir, is, it int32
	var iu, iv, b2, b3, b4, b5, c2, as, at, au, av, aU, aV, aW, aX, iw int32
	var ix, iy, iz, iA, c3, C, D, v, w, x, iB, iC, iD, iE, c4, c5 int32
	var c6, c7, c8, c9, da, db, E, r, F, y, G, H, I, J, iF, iG int32
	var iH, iI, bz, bA, bB, bC, bD, bE, iJ, iK, bF, bG, bH, bI, bJ, b6 int32
	var b7, b8, b9, ca, iL, iM, aw, ax, ay, az, iN, iO, iP, iQ, iR, iS int32
	var iT, pp, pq, pr, dc, dd, iU, iV, b, c, ps, iW, pt, pu, de, iX int32
	var cb, pv, iY, iZ, pw, px, py, pz, pA, pB, i0, df int32
	var pC, pD int64
	_, _, _, _, _, _, _, _, _, _, _, _ = ja, lm, lJ, md, mx, mY, nN, oj, oG, oQ, o4, pi
	i1 = m.G0
	d = i1 - 256
	m.G0 = d
	i2 = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[0])))
	if dg == 0 {
		goto aN
	}
	if dg != l0 {
		goto aO
	}
	df = 0
I:
	m.G0 = d + 256
	return df
aN:
	dh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dh {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dh + 1
aP:
	di = m.G1
	*(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[0]))) = l0
	bK = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[1]))) = bK
	cc = 0
	if bK != 0 {
		goto aQ
	}
	b = cc
	c = 1
a:
	ps = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[0])))
	if iW == 0 {
		goto aR
	}
	pt = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[1])))
	if b^1|base.B2i32(pu == 0) != 0 {
		cb = iW
		goto aS
	}
	de = m.G1
	Fn256(m, de+48343, c, de+3800)
	a = m.M
	iX = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[0])))
	if iX == 0 {
		goto h
	}
	cb = iX
aS:
	pv = m.G1
	*(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[0]))) = 0
	iY = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < iY {
		goto h
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = iZ
	if iZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
h:
	pA = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[0])))
	if pB != 0 {
		goto aT
	}
	i0 = -1
aU:
	df = i0
	goto I
aO:
	i3 = m.G1
	i4 = m.G6
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	m.Env.PyErr_SetString(m, i5, i3+120115)
	a = m.M
	df = -1
	goto I
aQ:
	dj = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < dj {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = dj + 1
aV:
	dk = m.G1
	dl = m.Env.PyImport_AddModuleRef(m, dk+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[2]))) = dl
	if dl == 0 {
		b = cc
		c = 1
		goto a
	}
	dm = m.G1
	dn = m.Env.PyImport_AddModuleRef(m, dm+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[3]))) = dn
	if dn == 0 {
		b = cc
		c = 1
		goto a
	}
	do = 0
	cd = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[0])))
	i7 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[2])))
	i8 = m.Env.PyObject_SetAttrString(m, i6, cd+93996, i7)
	a = m.M
	if !(do <= i8) {
		b = do
		c = 1
		goto a
	}
	i9 = m.G7
	ce = *(*int32)(unsafe.Add(a, uint32(i9)))
	if ce&-65536 == 51314688 {
		goto aW
	}
	dp = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(ce) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(ce)>>(uint(dp)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	cf = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cf + 48348
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cf + 53884
	dq = d + 48
	ja = m.Env.PyOS_snprintf(m, dq, int32(200), cf+71310, d+dp)
	a = m.M
	dr = 1
	cg = 0
	jb = m.Env.PyErr_WarnEx(m, cg, dq, dr)
	a = m.M
	if jb < cg {
		b = cg
		c = dr
		goto a
	}
aW:
	ds = 0
	jc = m.G1
	dt = m.Env.PyTuple_New(m, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[4]))) = dt
	if dt == 0 {
		b = ds
		c = 1
		goto a
	}
	du = 0
	dv = m.G1
	dw = m.Env.PyBytes_FromStringAndSize(m, dv+122704, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[5]))) = dw
	if dw == 0 {
		b = du
		c = 1
		goto a
	}
	dx = 0
	dy = m.G1
	dz = m.Env.PyUnicode_FromStringAndSize(m, dy+122704, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[6]))) = dz
	if dz == 0 {
		b = dx
		c = 1
		goto a
	}
	ch = 0
	s = m.Env.PyBytes_FromStringAndSize(m, ch, int32(2678))
	a = m.M
	if s == ch {
		b = ch
		c = 1
		goto a
	}
	aY = s + 16
	dA = 0
	dB = dA
	ci = dA
aX:
	jd = m.G1
	je = int32(*(*uint8)(unsafe.Add(a, uint32(jd+123376+ci))))
	aA = dB
	bL = je | 65280
	ah = ci + 1
aY:
	if bL&1 == 0 {
		goto aZ
	}
	jf = m.G1
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(jf+123376+ah))))
	*(*uint8)(unsafe.Add(a, uint32(aY+aA))) = uint8(jg)
	dC = 1
	bN = aA + dC
	bO = ah + dC
a0:
	if 2678 <= uint32(bN) {
		goto a1
	}
	if bL&512 == 0 {
		dB = bN
		ci = bO
		goto aX
	}
	aA = bN
	bL = int32(uint32(bL) >> 1)
	ah = bO
	goto aY
a1:
	if bO != 1845 {
		goto a2
	}
	cn = 0
	co = cn
	bP = cn
	cp = cn
a3:
	jk = m.G1
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(jk+122720+bP))))
	dG = jl & 127
	dH = 0
	bQ = m.Env.PyUnicode_DecodeUTF8(m, aY+co, dG, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bQ
	if bQ == dH {
		bR = bQ
		goto J
	}
	if uint32(cp) < 31 {
		bR = bQ
		goto J
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	jm = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bR = jm
J:
	if bR != 0 {
		goto a4
	}
	dI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dI {
		goto K
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dJ
	if dJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
K:
	b = 0
	c = 1
	goto a
aZ:
	dD = ah + 2
	jh = m.G1
	dE = jh + 123376 + ah
	dF = int32(*(*int8)(unsafe.Add(a, uint32(dE))))
	cj = dF & 255
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(dE+1))))
	if dF <= -1 {
		goto a5
	}
	ck = dD
	bM = aZ
	cl = cj
L:
	cm = bM + 3
	if cm == 0 {
		goto a6
	}
	base.MemoryCopy(m, aY+aA, aY+(aA-(cl+bM))+-3, cm)
a6:
	bN = cm + aA
	bO = ck
	goto a0
a5:
	if !(base.I32_extend8_s(aZ) < 0) {
		ck = dD
		bM = aZ & 31
		cl = aZ<<2&384 + cj
		goto L
	}
	ji = m.G1
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(ji+123376+ah+2))))
	ck = ah + 3
	bM = jj
	cl = aZ<<7&16256 + cj
	goto L
a2:
	pp = m.G1
	pq = m.G6
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	m.Env.PyErr_SetString(m, pr, pp+70322)
	a = m.M
	dc = 1
	dd = 0
	iU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iU {
		b = dd
		c = dc
		goto a
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iV
	if iV != 0 {
		b = dd
		c = dc
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	b = dd
	c = dc
	goto a
a7:
	cq = dK
	bS = -40
a8:
	dM = m.G1
	jo = int32(*(*uint16)(unsafe.Add(a, uint32(dM+123328+bS+40))))
	dN = jo & 511
	dO = m.Env.PyBytes_FromStringAndSize(m, aY+cq, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dM+899572+bS+840))) = dO
	if dO != 0 {
		goto a9
	}
	cr = 1
	cs = 0
	dP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dP {
		b = cs
		c = cr
		goto a
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dQ
	if dQ != 0 {
		b = cs
		c = cr
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	b = cs
	c = cr
	goto a
a4:
	jn = m.G1
	*(*int32)(unsafe.Add(a, uint32(jn+899572+bP+196))) = bR
	dK = co + dG
	dL = cp + 1
	if dL != 151 {
		co = dK
		bP = bP + 4
		cp = dL
		goto a3
	}
	goto a7
ba:
	dS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dS {
		goto M
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dT
	if dT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	ct = 196
bb:
	cu = 1
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp+899572+ct)))
	jr = m.Env.PyObject_Hash(m, jq)
	a = m.M
	if jr == -1 {
		goto bc
	}
	dU = ct + 4
	if dU == 840 {
		goto bd
	}
	ct = dU
	goto bb
a9:
	dR = bS + 4
	if dR != 0 {
		cq = cq + dN
		bS = dR
		goto a8
	}
	goto ba
bd:
	Q = 0
	js = m.G1
	dV = m.Env.PyLong_FromLong(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[7]))) = dV
	if dV == Q {
		b = Q
		c = cu
		goto a
	}
	jt = m.G1
	dW = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[8]))) = dW
	if dW == 0 {
		b = Q
		c = cu
		goto a
	}
	ai = 1
	ju = m.G1
	dX = m.Env.PyLong_FromLong(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[9]))) = dX
	if dX == 0 {
		b = Q
		c = ai
		goto a
	}
	jv = m.G1
	dY = m.Env.PyLong_FromLong(m, int32(64))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[10]))) = dY
	if dY == 0 {
		b = Q
		c = ai
		goto a
	}
	jw = m.G1
	dZ = m.Env.PyLong_FromLong(m, int32(180))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[11]))) = dZ
	if dZ == 0 {
		b = Q
		c = ai
		goto a
	}
	jx = m.G1
	d0 = m.Env.PyLong_FromLong(m, int32(4096))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[12]))) = d0
	if d0 == 0 {
		b = Q
		c = ai
		goto a
	}
	jy = m.G1
	d1 = m.Env.PyLong_FromLong(m, int32(8192))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[13]))) = d1
	if d1 == 0 {
		b = Q
		c = ai
		goto a
	}
	jz = m.G1
	d2 = m.Env.PyLong_FromLong(m, int32(65536))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[14]))) = d2
	if d2 == 0 {
		b = Q
		c = ai
		goto a
	}
	jA = m.Env.PyErr_Occurred(m)
	a = m.M
	if jA != 0 {
		goto b
	}
	jB = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = jB
	d3 = 1
	a0 = m.Env.PyTuple_Pack(m, d3, d)
	a = m.M
	if a0 == 0 {
		goto be
	}
	d4 = m.G1
	d5 = Fn233(m, 0, d4+732864, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[15]))) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < d6 {
		d8 = d5
		goto bf
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = d7
	if d7 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bg:
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[15])))
	d8 = jD
bf:
	if d8 != 0 {
		goto N
	}
be:
	jE = m.Env.PyErr_Occurred(m)
	a = m.M
	if jE == 0 {
		goto N
	}
	b = d3
	c = 1
	goto a
bc:
	b = 0
	c = cu
	goto a
b:
	iT = 1
	b = iT
	c = iT
	goto a
N:
	jF = m.Env.PyErr_Occurred(m)
	a = m.M
	if jF != 0 {
		goto b
	}
	cv = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[15])))
	d9 = Fn233(m, jG, cv+732952, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[16]))) = d9
	if d9 != 0 {
		goto bh
	}
	jH = m.Env.PyErr_Occurred(m)
	a = m.M
	if jH != 0 {
		goto b
	}
bh:
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[17])))
	if jJ == 0 {
		goto bi
	}
	cw = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[0])))
	jL = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[18])))
	jM = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[19])))
	jN = m.Env.PyObject_SetAttr(m, jK, jL, jM)
	a = m.M
	if jN < 0 {
		goto b
	}
bi:
	cx = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cx == 0 {
		goto b
	}
	jO = m.G1
	jP = m.Env.PyDict_GetItemString(m, cx, jO+48348)
	a = m.M
	if jP != 0 {
		goto bj
	}
	ea = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[0])))
	jR = m.Env.PyDict_SetItemString(m, cx, ea+48348, jQ)
	a = m.M
	if jR < 0 {
		goto b
	}
bj:
	jS = Fn234(m)
	a = m.M
	if jS < 0 {
		goto b
	}
	jT = Fn235(m)
	a = m.M
	if jT < 0 {
		goto b
	}
	jU = Fn236(m)
	a = m.M
	if jU < 0 {
		goto b
	}
	jV = Fn237(m)
	a = m.M
	if jV < 0 {
		goto b
	}
	jW = Fn238(m)
	a = m.M
	if jW < 0 {
		goto b
	}
	jX = Fn239(m)
	a = m.M
	if jX < 0 {
		goto b
	}
	jY = Fn240(m)
	a = m.M
	if jY < 0 {
		goto b
	}
	jZ = Fn241(m)
	a = m.M
	if jZ < 0 {
		goto b
	}
	j0 = Fn242(m)
	a = m.M
	if j0 < 0 {
		goto b
	}
	cy = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = j1
	pC = *(*int64)(unsafe.Add(a, uint32(cy)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = pC
	a1 = 1
	j2 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[22])))
	z = Fn243(m, j2, d+48, 3)
	a = m.M
	if z == 0 {
		b = a1
		c = 4
		goto a
	}
	cz = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[23])))
	ec = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[21])))
	aB = 4
	ed = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[20])))
	aC = Fn244(m, z, ed)
	a = m.M
	if aC == 0 {
		C = aB
		D = z
		goto d
	}
	ee = 0
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[1])))
	j5 = m.Env.PyDict_SetItem(m, j4, ed, aC)
	a = m.M
	if j5 < ee {
		aU = aB
		aV = aC
		aW = z
		aX = ee
		goto k
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ef {
		goto O
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eg
	if eg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
O:
	aD = Fn244(m, z, ec)
	a = m.M
	if aD == 0 {
		C = aB
		D = z
		goto d
	}
	eh = 0
	j6 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[1])))
	j8 = m.Env.PyDict_SetItem(m, j7, ec, aD)
	a = m.M
	if j8 < eh {
		aU = aB
		aV = aD
		aW = z
		aX = eh
		goto k
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ei {
		goto P
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ej
	if ej != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
P:
	aE = Fn244(m, z, eb)
	a = m.M
	if aE == 0 {
		C = aB
		D = z
		goto d
	}
	ek = 0
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[1])))
	kb = m.Env.PyDict_SetItem(m, ka, eb, aE)
	a = m.M
	if kb < ek {
		as = aB
		at = aE
		au = z
		av = ek
		goto j
	}
	el = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < el {
		goto Q
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = em
	if em != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
Q:
	en = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < en {
		goto R
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eo
	if eo != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
R:
	ep = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[25])))
	aj = Fn243(m, kd, d+48, 1)
	a = m.M
	if aj != 0 {
		goto bk
	}
	b = 1
	c = 5
	goto a
p:
	if ax == 0 {
		goto t
	}
	iN = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iN {
		goto t
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iO
	if iO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
t:
	if az == 0 {
		goto u
	}
	iP = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iP {
		goto u
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iQ
	if iQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
u:
	if ay == 0 {
		b = a1
		c = aw
		goto a
	}
	iR = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iR {
		b = a1
		c = aw
		goto a
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iS
	if iS != 0 {
		b = a1
		c = aw
		goto a
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	b = a1
	c = aw
	goto a
S:
	iL = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < iL {
		aw = b6
		ax = b8
		ay = b9
		az = ca
		goto p
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = iM
	if iM != 0 {
		aw = b6
		ax = b8
		ay = b9
		az = ca
		goto p
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	aw = b6
	ax = b8
	ay = b9
	az = ca
	goto p
q:
	if bG == 0 {
		aw = bF
		ax = bH
		ay = bI
		az = bJ
		goto p
	}
	b6 = bF
	b7 = bG
	b8 = bH
	b9 = bI
	ca = bJ
	goto S
v:
	iJ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < iJ {
		bF = bz
		bG = bA
		bH = bB
		bI = bC
		bJ = bD
		goto q
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = iK
	if iK != 0 {
		bF = bz
		bG = bA
		bH = bB
		bI = bC
		bJ = bD
		goto q
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	bF = bz
	bG = bA
	bH = bB
	bI = bC
	bJ = bD
	goto q
e:
	iF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iF {
		goto T
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iG
	if iG != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
T:
	if r == 0 {
		goto w
	}
	iH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iH {
		goto w
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iI
	if iI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	if J == 0 {
		bF = E
		bG = F
		bH = G
		bI = H
		bJ = I
		goto q
	}
	bz = E
	bA = F
	bB = G
	bC = H
	bD = I
	bE = J
	goto v
x:
	E = c5
	r = 0
	F = c6
	y = c7
	G = c8
	H = c9
	I = da
	J = db
	goto e
U:
	c4 = 0
	c5 = iB
	c6 = c4
	c7 = iC
	c8 = c4
	c9 = iD
	da = iE
	db = c4
	goto x
c:
	iB = v
	iC = w
	iD = x
	iE = 0
	goto U
d:
	v = C
	w = D
	x = 0
	goto c
V:
	c3 = 0
	E = iw
	r = ix
	F = c3
	y = iy
	G = c3
	H = iz
	I = iA
	J = c3
	goto e
k:
	iw = aU
	ix = aV
	iy = aW
	iz = aX
	iA = 0
	goto V
j:
	iw = as
	ix = at
	iy = au
	iz = 0
	iA = av
	goto V
bk:
	eq = 5
	ke = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[24])))
	aF = Fn244(m, aj, er)
	a = m.M
	if aF == 0 {
		C = eq
		D = aj
		goto d
	}
	es = 0
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[1])))
	kh = m.Env.PyDict_SetItem(m, kg, er, aF)
	a = m.M
	if kh < es {
		as = eq
		at = aF
		au = aj
		av = es
		goto j
	}
	et = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < et {
		goto W
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eu
	if eu != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
W:
	ev = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ev {
		goto X
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ew
	if ew != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
X:
	cA = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[28])))
	R = Fn243(m, kk, d+48, 2)
	a = m.M
	if R == 0 {
		b = 1
		c = 6
		goto a
	}
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[27])))
	bT = 6
	ez = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[26])))
	aG = Fn244(m, R, ez)
	a = m.M
	if aG == 0 {
		C = bT
		D = R
		goto d
	}
	eA = 0
	kl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[1])))
	kn = m.Env.PyDict_SetItem(m, km, ez, aG)
	a = m.M
	if kn < eA {
		aU = bT
		aV = aG
		aW = R
		aX = eA
		goto k
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eB {
		goto Y
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eC
	if eC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
Y:
	aH = Fn244(m, R, ey)
	a = m.M
	if aH == 0 {
		C = bT
		D = R
		goto d
	}
	eD = 0
	ko = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[1])))
	kq = m.Env.PyDict_SetItem(m, kp, ey, aH)
	a = m.M
	if kq < eD {
		as = bT
		at = aH
		au = R
		av = eD
		goto j
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eE {
		goto Z
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eF
	if eF != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
Z:
	eG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eG {
		goto aa
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eH
	if eH != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aa:
	bU = m.G1
	pD = *(*int64)(unsafe.Add(a, uint32(bU)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = pD
	kr = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = kr
	ks = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[32])))
	j = Fn243(m, kt, d+48, 4)
	a = m.M
	if j == 0 {
		b = 1
		c = 8
		goto a
	}
	bV = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[31])))
	eJ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[30])))
	eK = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[33])))
	Z = 8
	eL = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[29])))
	aI = Fn244(m, j, eL)
	a = m.M
	if aI == 0 {
		C = Z
		D = j
		goto d
	}
	eM = 0
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[1])))
	kw = m.Env.PyDict_SetItem(m, kv, eL, aI)
	a = m.M
	if kw < eM {
		aU = Z
		aV = aI
		aW = j
		aX = eM
		goto k
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eN {
		goto ab
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eO
	if eO != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ab:
	aJ = Fn244(m, j, eK)
	a = m.M
	if aJ == 0 {
		C = Z
		D = j
		goto d
	}
	eP = 0
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[1])))
	kz = m.Env.PyDict_SetItem(m, ky, eK, aJ)
	a = m.M
	if kz < eP {
		aU = Z
		aV = aJ
		aW = j
		aX = eP
		goto k
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eQ {
		goto ac
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eR
	if eR != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ac:
	aK = Fn244(m, j, eJ)
	a = m.M
	if aK == 0 {
		C = Z
		D = j
		goto d
	}
	eS = 0
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[1])))
	kC = m.Env.PyDict_SetItem(m, kB, eJ, aK)
	a = m.M
	if kC < eS {
		aU = Z
		aV = aK
		aW = j
		aX = eS
		goto k
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eT {
		goto ad
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eU
	if eU != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ad:
	aL = Fn244(m, j, eI)
	a = m.M
	if aL == 0 {
		C = Z
		D = j
		goto d
	}
	eV = 0
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[1])))
	kF = m.Env.PyDict_SetItem(m, kE, eI, aL)
	a = m.M
	if kF < eV {
		as = Z
		at = aL
		au = j
		av = eV
		goto j
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eW {
		goto ae
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eX
	if eX != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ae:
	eY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eY {
		goto af
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eZ
	if eZ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	e0 = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = kG
	kH = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[35])))
	ak = Fn243(m, kH, d+48, 1)
	a = m.M
	if ak == 0 {
		b = 1
		c = 14
		goto a
	}
	e1 = 14
	kI = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[34])))
	aM = Fn244(m, ak, e2)
	a = m.M
	if aM == 0 {
		C = e1
		D = ak
		goto d
	}
	e3 = 0
	kJ = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[1])))
	kL = m.Env.PyDict_SetItem(m, kK, e2, aM)
	a = m.M
	if kL < e3 {
		as = e1
		at = aM
		au = ak
		av = e3
		goto j
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < e4 {
		goto ag
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = e5
	if e5 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ag:
	e6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < e6 {
		goto ah
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = e7
	if e7 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ah:
	e8 = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = kM
	kN = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[37])))
	al = Fn243(m, kN, d+48, 1)
	a = m.M
	if al == 0 {
		b = 1
		c = 15
		goto a
	}
	e9 = 15
	kO = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[36])))
	aN = Fn244(m, al, fa)
	a = m.M
	if aN == 0 {
		C = e9
		D = al
		goto d
	}
	fb = 0
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[1])))
	kR = m.Env.PyDict_SetItem(m, kQ, fa, aN)
	a = m.M
	if kR < fb {
		as = e9
		at = aN
		au = al
		av = fb
		goto j
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fc {
		goto ai
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fd
	if fd != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ai:
	fe = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fe {
		goto aj
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ff
	if ff != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aj:
	fg = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = kS
	kT = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[39])))
	am = Fn243(m, kT, d+48, 1)
	a = m.M
	if am == 0 {
		b = 1
		c = 16
		goto a
	}
	fh = 16
	kU = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[38])))
	aO = Fn244(m, am, fi)
	a = m.M
	if aO == 0 {
		C = fh
		D = am
		goto d
	}
	fj = 0
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[1])))
	kX = m.Env.PyDict_SetItem(m, kW, fi, aO)
	a = m.M
	if kX < fj {
		as = fh
		at = aO
		au = am
		av = fj
		goto j
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fk {
		goto ak
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fl
	if fl != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ak:
	fm = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fm {
		goto al
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fn
	if fn != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
al:
	kY = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[24])))
	aP = Fn245(m, kZ)
	a = m.M
	if aP == 0 {
		goto am
	}
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[18])))
	a2 = Fn245(m, k1)
	a = m.M
	if a2 != 0 {
		goto bl
	}
	bw = 18
	bx = 0
	by = aP
r:
	ir = bw
	is = bx
	it = 0
	iu = by
bm:
	iv = 0
	bz = ir
	bA = iv
	bB = iv
	bC = is
	bD = it
	bE = iu
	goto v
am:
	b = 1
	c = 18
	goto a
s:
	c2 = 0
	c5 = b2
	c6 = c2
	c7 = b3
	c8 = c2
	c9 = b4
	da = c2
	db = b5
	goto x
bl:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = a2
	aQ = Fn246(m, aP, d+52, -2147483647)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fo {
		goto an
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fp
	if fp != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
an:
	fq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fq {
		goto ao
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fr
	if fr != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ao:
	if aQ == 0 {
		goto am
	}
	fs = 0
	ft = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[1])))
	k3 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[40])))
	k4 = m.Env.PyDict_SetItem(m, k2, k3, aQ)
	a = m.M
	if !(fs <= k4) {
		v = 18
		w = aQ
		x = fs
		goto c
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fu {
		goto ap
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fv
	if fv != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ap:
	cB = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[1])))
	k6 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[41])))
	k7 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[10])))
	k8 = m.Env.PyDict_SetItem(m, k5, k6, k7)
	a = m.M
	if !(0 <= k8) {
		b = 1
		c = 19
		goto a
	}
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		b = 1
		c = 22
		goto a
	}
	fw = 0
	aR = 22
	fx = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[42])))
	la = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[43])))
	lb = m.Env.PyDict_SetItem(m, l, k9, la)
	a = m.M
	if lb < fw {
		v = aR
		w = l
		x = fw
		goto c
	}
	fy = 0
	fz = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[44])))
	ld = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[45])))
	le = m.Env.PyDict_SetItem(m, l, lc, ld)
	a = m.M
	if le < fy {
		v = aR
		w = l
		x = fy
		goto c
	}
	cC = 0
	fA = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[46])))
	lg = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[43])))
	lh = m.Env.PyDict_SetItem(m, l, lf, lg)
	a = m.M
	if lh < cC {
		v = aR
		w = l
		x = cC
		goto c
	}
	a3 = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[47])))
	lj = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[48])))
	lk = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[1])))
	ll = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[49])))
	A = Fn247(m, a3+732704, li, lj, lk, ll)
	a = m.M
	if A == 0 {
		v = aR
		w = l
		x = cC
		goto c
	}
	lm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	bW = 0
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[50])))
	fB = m.Env.PyObject_CallObject(m, lo, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = fB
	if fB == bW {
		b2 = aR
		b3 = l
		b4 = bW
		b5 = A
		goto s
	}
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[41])))
	fC = Fn245(m, lq)
	a = m.M
	if fC == 0 {
		b2 = aR
		b3 = l
		b4 = bW
		b5 = A
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(A)+76)) = l
	lr = *(*int32)(unsafe.Add(a, uint32(A)+56))
	*(*int32)(unsafe.Add(a, uint32(lr)+8)) = fC
	ls = m.G2
	*(*int32)(unsafe.Add(a, uint32(A)+72)) = ls + 0
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a4 + 1
	if a4 == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	fD = 0
	fE = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[1])))
	lu = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[47])))
	lv = m.Env.PyDict_SetItem(m, lt, lu, A)
	a = m.M
	if !(fD <= lv) {
		bw = 22
		bx = fD
		by = A
		goto r
	}
	fF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fF {
		goto aq
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fG
	if fG != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aq:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		b = 1
		c = 29
		goto a
	}
	fH = 0
	bX = 29
	fI = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[51])))
	lx = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[43])))
	ly = m.Env.PyDict_SetItem(m, n, lw, lx)
	a = m.M
	if ly < fH {
		W = bX
		X = fH
		Y = n
		goto g
	}
	fJ = 0
	fK = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[44])))
	lA = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[45])))
	lB = m.Env.PyDict_SetItem(m, n, lz, lA)
	a = m.M
	if lB < fJ {
		W = bX
		X = fJ
		Y = n
		goto g
	}
	cD = 0
	fL = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[46])))
	lD = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[43])))
	lE = m.Env.PyDict_SetItem(m, n, lC, lD)
	a = m.M
	if lE < cD {
		W = bX
		X = cD
		Y = n
		goto g
	}
	a5 = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[52])))
	lG = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[48])))
	lH = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[1])))
	lI = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[53])))
	B = Fn247(m, a5+732720, lF, lG, lH, lI)
	a = m.M
	if B == 0 {
		W = bX
		X = cD
		Y = n
		goto g
	}
	lJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	bY = 0
	lK = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[50])))
	fM = m.Env.PyObject_CallObject(m, lL, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+56)) = fM
	cE = 29
	if fM == bY {
		b2 = cE
		b3 = B
		b4 = bY
		b5 = n
		goto s
	}
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[41])))
	fN = Fn245(m, lN)
	a = m.M
	if fN == 0 {
		b2 = cE
		b3 = B
		b4 = bY
		b5 = n
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(B)+76)) = n
	lO = *(*int32)(unsafe.Add(a, uint32(B)+56))
	*(*int32)(unsafe.Add(a, uint32(lO)+8)) = fN
	lP = m.G2
	*(*int32)(unsafe.Add(a, uint32(B)+72)) = lP + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a6 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a6 + 1
	if a6 == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	fO = 0
	fP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[1])))
	lR = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[52])))
	lS = m.Env.PyDict_SetItem(m, lQ, lR, B)
	a = m.M
	if lS < fO {
		K = cE
		L = B
		N = fO
		goto f
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fQ {
		goto ar
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fR
	if fR != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ar:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h != 0 {
		goto bn
	}
	b = 1
	c = 37
	goto a
g:
	ir = W
	is = 0
	it = X
	iu = Y
	goto bm
f:
	iB = K
	iC = L
	iD = 0
	iE = N
	goto U
bn:
	fS = 0
	aS = 37
	fT = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[54])))
	lU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[55])))
	lV = m.Env.PyDict_SetItem(m, h, lT, lU)
	a = m.M
	if lV < fS {
		v = aS
		w = h
		x = fS
		goto c
	}
	fU = 0
	fV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[56])))
	lX = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[43])))
	lY = m.Env.PyDict_SetItem(m, h, lW, lX)
	a = m.M
	if lY < fU {
		v = aS
		w = h
		x = fU
		goto c
	}
	fW = 0
	fX = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[57])))
	l1 = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[43])))
	l2 = m.Env.PyDict_SetItem(m, h, lZ, l1)
	a = m.M
	if l2 < fW {
		v = aS
		w = h
		x = fW
		goto c
	}
	fY = 0
	fZ = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[58])))
	l4 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[59])))
	l5 = m.Env.PyDict_SetItem(m, h, l3, l4)
	a = m.M
	if l5 < fY {
		v = aS
		w = h
		x = fY
		goto c
	}
	cF = 0
	f0 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[46])))
	l7 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[60])))
	l8 = m.Env.PyDict_SetItem(m, h, l6, l7)
	a = m.M
	if l8 < cF {
		v = aS
		w = h
		x = cF
		goto c
	}
	a7 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[61])))
	ma = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[48])))
	mb = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[1])))
	mc = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[62])))
	aa = Fn247(m, a7+732736, l9, ma, mb, mc)
	a = m.M
	if aa == 0 {
		v = aS
		w = h
		x = cF
		goto c
	}
	md = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+76)) = h
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a8 + 1
	if a8 == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a8
	if a8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	f1 = 0
	f2 = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[1])))
	mf = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[61])))
	mg = m.Env.PyDict_SetItem(m, me, mf, aa)
	a = m.M
	if !(f1 <= mg) {
		bw = 37
		bx = f1
		by = aa
		goto r
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f3 {
		goto as
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f4
	if f4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
as:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		b = 1
		c = 51
		goto a
	}
	f5 = 0
	a9 = 51
	f6 = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[63])))
	mi = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[64])))
	mj = m.Env.PyDict_SetItem(m, o, mh, mi)
	a = m.M
	if mj < f5 {
		W = a9
		X = f5
		Y = o
		goto g
	}
	f7 = 0
	f8 = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[65])))
	ml = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[45])))
	mm = m.Env.PyDict_SetItem(m, o, mk, ml)
	a = m.M
	if mm < f7 {
		W = a9
		X = f7
		Y = o
		goto g
	}
	f9 = 0
	ga = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[54])))
	mo = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[55])))
	mp = m.Env.PyDict_SetItem(m, o, mn, mo)
	a = m.M
	if mp < f9 {
		W = a9
		X = f9
		Y = o
		goto g
	}
	cG = 0
	gb = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[46])))
	mr = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[66])))
	ms = m.Env.PyDict_SetItem(m, o, mq, mr)
	a = m.M
	if ms < cG {
		W = a9
		X = cG
		Y = o
		goto g
	}
	ba = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[67])))
	mu = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[48])))
	mv = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[1])))
	mw = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[68])))
	S = Fn247(m, ba+732752, mt, mu, mv, mw)
	a = m.M
	if S == 0 {
		W = a9
		X = cG
		Y = o
		goto g
	}
	mx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	my = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(S)+64)) = cH
	gc = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < gc {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = gc + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(S)+76)) = o
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bb {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bb + 1
	if bb == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bb
	if bb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	gd = 0
	ge = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[1])))
	mA = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[67])))
	mB = m.Env.PyDict_SetItem(m, mz, mA, S)
	a = m.M
	if !(gd <= mB) {
		v = 51
		w = S
		x = gd
		goto c
	}
	gf = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gf {
		goto at
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gg
	if gg != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
at:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		b = 1
		c = 79
		goto a
	}
	gh = 0
	an = 79
	gi = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[63])))
	mD = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[64])))
	mE = m.Env.PyDict_SetItem(m, f, mC, mD)
	a = m.M
	if mE < gh {
		K = an
		L = f
		N = gh
		goto f
	}
	gj = 0
	gk = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[70])))
	mG = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[45])))
	mH = m.Env.PyDict_SetItem(m, f, mF, mG)
	a = m.M
	if mH < gj {
		K = an
		L = f
		N = gj
		goto f
	}
	gl = 0
	gm = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[65])))
	mJ = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[45])))
	mK = m.Env.PyDict_SetItem(m, f, mI, mJ)
	a = m.M
	if mK < gl {
		K = an
		L = f
		N = gl
		goto f
	}
	gn = 0
	gp = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[71])))
	mM = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[45])))
	mN = m.Env.PyDict_SetItem(m, f, mL, mM)
	a = m.M
	if mN < gn {
		K = an
		L = f
		N = gn
		goto f
	}
	gq = 0
	gr = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[54])))
	mP = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[55])))
	mQ = m.Env.PyDict_SetItem(m, f, mO, mP)
	a = m.M
	if mQ < gq {
		K = an
		L = f
		N = gq
		goto f
	}
	cI = 0
	gs = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[46])))
	mS = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[66])))
	mT = m.Env.PyDict_SetItem(m, f, mR, mS)
	a = m.M
	if mT < cI {
		K = an
		L = f
		N = cI
		goto f
	}
	bc = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[72])))
	mV = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[48])))
	mW = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[1])))
	mX = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[73])))
	T = Fn247(m, bc+732768, mU, mV, mW, mX)
	a = m.M
	if T == 0 {
		K = an
		L = f
		N = cI
		goto f
	}
	mY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	mZ = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(T)+64)) = cJ
	gt = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < gt {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = gt + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(T)+76)) = f
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bd + 1
	if bd == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bd
	if bd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	cK = 0
	gu = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[1])))
	m1 = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[72])))
	m2 = m.Env.PyDict_SetItem(m, m0, m1, T)
	a = m.M
	if !(cK <= m2) {
		bw = 79
		bx = cK
		by = T
		goto r
	}
	gv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gv {
		goto au
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gw
	if gw != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
au:
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[38])))
	ab = Fn245(m, m4)
	a = m.M
	if ab == 0 {
		b = 1
		c = 104
		goto a
	}
	m5 = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[74])))
	m6 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(m6)+72))
	if gy == 0 {
		goto bq
	}
	m7 = m.T0[gy].(func(*base.Module, int32, int32) int32)(m, ab, gx)
	a = m.M
	ao = m7
br:
	if ao != 0 {
		goto bs
	}
	bw = 104
	bx = cK
	by = ab
	goto r
bq:
	m8 = m.Env.PyObject_GetAttr(m, ab, gx)
	a = m.M
	ao = m8
	goto br
bs:
	gz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gz {
		goto av
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gA
	if gA != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ao
	cL = 0
	gB = 104
	i = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if i == cL {
		K = gB
		L = ao
		N = cL
		goto f
	}
	gC = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gC {
		goto aw
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gD
	if gD != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aw:
	gE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gE {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gE + 1
bt:
	g = Fn250(m, i)
	a = m.M
	if g == 0 {
		bZ = 0
		E = gB
		r = bZ
		F = bZ
		y = i
		G = bZ
		H = bZ
		I = cL
		J = i
		goto e
	}
	gF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gF {
		goto ax
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gG
	if gG != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ax:
	k = Fn251(m, g)
	a = m.M
	if k == 0 {
		cM = 0
		bz = 104
		bA = g
		bB = cM
		bC = cM
		bD = cM
		bE = i
		goto v
	}
	b0 = 104
	cN = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[75])))
	m9 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[48])))
	na = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[76])))
	e = Fn252(m, k, g, gH, gH, m9, na)
	a = m.M
	if e == 0 {
		cO = 0
		c5 = b0
		c6 = g
		c7 = k
		c8 = cO
		c9 = cO
		da = cO
		db = i
		goto x
	}
	if g == i {
		goto bu
	}
	gI = 0
	nb = m.G1
	nc = m.Env.PyDict_SetItemString(m, e, nb+95045, i)
	a = m.M
	if nc < gI {
		bt = b0
		bu = gI
		bv = i
		goto l
	}
bu:
	gJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gJ {
		goto ay
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gK
	if gK != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ay:
	nd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ne = m.G9
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[13])))
	gN = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[77])))
	if nd != ne {
		goto bv
	}
	nf = m.Env.PyDict_SetItem(m, e, gN, gM)
	a = m.M
	gO = nf
bw:
	gP = 0
	if gP <= gO {
		goto bx
	}
	U = 107
	V = gP
i:
	im = U
	in = V
	io = 0
by:
	ip = 0
	E = im
	r = e
	F = g
	y = k
	G = ip
	H = in
	I = io
	J = ip
	goto e
l:
	iq = 0
	E = bt
	r = e
	F = g
	y = k
	G = iq
	H = iq
	I = bu
	J = bv
	goto e
bv:
	ng = m.Env.PyObject_SetItem(m, e, gN, gM)
	a = m.M
	gO = ng
	goto bw
bx:
	nh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ni = m.G9
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[12])))
	gS = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[78])))
	if nh != ni {
		goto bz
	}
	nj = m.Env.PyDict_SetItem(m, e, gS, gR)
	a = m.M
	gT = nj
bA:
	gU = 0
	if gU <= gT {
		goto bB
	}
	U = 108
	V = gU
	goto i
bz:
	nk = m.Env.PyObject_SetItem(m, e, gS, gR)
	a = m.M
	gT = nk
	goto bA
bB:
	nl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nm = m.G9
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[11])))
	gX = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[79])))
	if nl != nm {
		goto bC
	}
	nn = m.Env.PyDict_SetItem(m, e, gX, gW)
	a = m.M
	gY = nn
bD:
	gZ = 0
	if gZ <= gY {
		goto bE
	}
	U = 109
	V = gZ
	goto i
bC:
	no = m.Env.PyObject_SetItem(m, e, gX, gW)
	a = m.M
	gY = no
	goto bD
bE:
	np = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nq = m.G9
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[14])))
	g2 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[80])))
	if np != nq {
		goto bF
	}
	nr = m.Env.PyDict_SetItem(m, e, g2, g1)
	a = m.M
	g3 = nr
bG:
	g4 = 0
	if g4 <= g3 {
		goto bH
	}
	U = 113
	V = g4
	goto i
bF:
	ns = m.Env.PyObject_SetItem(m, e, g2, g1)
	a = m.M
	g3 = ns
	goto bG
bH:
	nt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nu = m.G9
	g5 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[81])))
	g7 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[82])))
	if nt != nu {
		goto bI
	}
	nv = m.Env.PyDict_SetItem(m, e, g7, g6)
	a = m.M
	g8 = nv
bJ:
	cP = 0
	if cP <= g8 {
		goto bK
	}
	U = 114
	V = cP
	goto i
bI:
	nw = m.Env.PyObject_SetItem(m, e, g7, g6)
	a = m.M
	g8 = nw
	goto bJ
bK:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		U = 116
		V = cP
		goto i
	}
	g9 = 0
	ha = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[83])))
	ny = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[84])))
	nz = m.Env.PyDict_SetItem(m, t, nx, ny)
	a = m.M
	if nz < g9 {
		bs = g9
		goto m
	}
	hb = 0
	hc = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[85])))
	nB = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[86])))
	nC = m.Env.PyDict_SetItem(m, t, nA, nB)
	a = m.M
	if nC < hb {
		bs = hb
		goto m
	}
	hd = 0
	he = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[87])))
	nE = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[88])))
	nF = m.Env.PyDict_SetItem(m, t, nD, nE)
	a = m.M
	if nF < hd {
		bs = hd
		goto m
	}
	cQ = 0
	hf = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[46])))
	nH = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[36])))
	nI = m.Env.PyDict_SetItem(m, t, nG, nH)
	a = m.M
	if nI < cQ {
		bs = cQ
		goto m
	}
	be = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[89])))
	nK = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[48])))
	nL = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[1])))
	nM = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[90])))
	p = Fn247(m, be+732784, nJ, nK, nL, nM)
	a = m.M
	if p == 0 {
		bs = cQ
		goto m
	}
	nN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	cR = 0
	nO = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[50])))
	hg = m.Env.PyObject_CallObject(m, nP, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = hg
	if hg != 0 {
		goto bL
	}
	E = 116
	r = e
	F = g
	y = k
	G = p
	H = 0
	I = cR
	J = t
	goto e
m:
	bt = 116
	bu = bs
	bv = t
	goto l
bL:
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[38])))
	ac = Fn245(m, nR)
	a = m.M
	if ac == 0 {
		E = 120
		r = e
		F = g
		y = k
		G = p
		H = 0
		I = cR
		J = t
		goto e
	}
	nS = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[91])))
	nT = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(nT)+72))
	if hi == 0 {
		goto bM
	}
	nU = m.T0[hi].(func(*base.Module, int32, int32) int32)(m, ac, hh)
	a = m.M
	cS = nU
bN:
	if cS != 0 {
		goto bO
	}
	E = 120
	r = e
	F = g
	y = k
	G = p
	H = 0
	I = ac
	J = t
	goto e
bM:
	nV = m.Env.PyObject_GetAttr(m, ac, hh)
	a = m.M
	cS = nV
	goto bN
bO:
	hj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hj {
		goto az
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hk
	if hk != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(p)+76)) = t
	nW = *(*int32)(unsafe.Add(a, uint32(p)+56))
	*(*int32)(unsafe.Add(a, uint32(nW)+8)) = cS
	nX = m.G2
	*(*int32)(unsafe.Add(a, uint32(p)+72)) = nX + 2
	bf = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bf {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bf + 1
	if bf == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bf
	if bf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	nY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nZ = m.G9
	n0 = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[92])))
	if nY != nZ {
		goto bP
	}
	n1 = m.Env.PyDict_SetItem(m, e, hl, p)
	a = m.M
	hm = n1
bQ:
	hn = 0
	if hn <= hm {
		goto bR
	}
	cZ = 116
	c0 = p
	c1 = hn
aA:
	il = 0
	E = cZ
	r = e
	F = g
	y = k
	G = c0
	H = il
	I = c1
	J = il
	goto e
bP:
	n2 = m.Env.PyObject_SetItem(m, e, hl, p)
	a = m.M
	hm = n2
	goto bQ
bR:
	ho = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ho {
		goto aB
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hp
	if hp != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aB:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		U = 186
		V = 0
		goto i
	}
	hq = 0
	hr = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[83])))
	n4 = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[84])))
	n5 = m.Env.PyDict_SetItem(m, u, n3, n4)
	a = m.M
	if n5 < hq {
		br = hq
		goto n
	}
	hs = 0
	ht = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[85])))
	n7 = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[86])))
	n8 = m.Env.PyDict_SetItem(m, u, n6, n7)
	a = m.M
	if n8 < hs {
		br = hs
		goto n
	}
	hu = 0
	hv = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[93])))
	oa = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[94])))
	ob = m.Env.PyDict_SetItem(m, u, n9, oa)
	a = m.M
	if ob < hu {
		br = hu
		goto n
	}
	cT = 0
	hw = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[46])))
	od = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[60])))
	oe = m.Env.PyDict_SetItem(m, u, oc, od)
	a = m.M
	if oe < cT {
		br = cT
		goto n
	}
	bg = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[95])))
	og = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[48])))
	oh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[1])))
	oi = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[96])))
	q = Fn247(m, bg+732800, of, og, oh, oi)
	a = m.M
	if q == 0 {
		br = cT
		goto n
	}
	oj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	b1 = 0
	ok = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[50])))
	hx = m.Env.PyObject_CallObject(m, ol, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = hx
	if hx != 0 {
		goto bS
	}
	E = 186
	r = e
	F = g
	y = k
	G = u
	H = 0
	I = b1
	J = q
	goto e
n:
	cZ = 186
	c0 = u
	c1 = br
	goto aA
bS:
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[38])))
	ad = Fn245(m, on)
	a = m.M
	if ad == 0 {
		E = 190
		r = e
		F = g
		y = k
		G = u
		H = 0
		I = b1
		J = q
		goto e
	}
	oo = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[97])))
	op = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(op)+72))
	if hz == 0 {
		goto bT
	}
	oq = m.T0[hz].(func(*base.Module, int32, int32) int32)(m, ad, hy)
	a = m.M
	cU = oq
bU:
	if cU != 0 {
		goto bV
	}
	E = 190
	r = e
	F = g
	y = k
	G = u
	H = ad
	I = b1
	J = q
	goto e
bT:
	or = m.Env.PyObject_GetAttr(m, ad, hy)
	a = m.M
	cU = or
	goto bU
bV:
	hA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hA {
		goto aC
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hB
	if hB != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(q)+76)) = u
	os = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(os)+8)) = cU
	ot = m.G2
	*(*int32)(unsafe.Add(a, uint32(q)+72)) = ot + 3
	bh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bh {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bh + 1
	if bh == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bh
	if bh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	ou = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ov = m.G9
	ow = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[98])))
	if ou != ov {
		goto bW
	}
	ox = m.Env.PyDict_SetItem(m, e, hC, q)
	a = m.M
	hD = ox
bX:
	hE = 0
	if hE <= hD {
		goto bY
	}
	bt = 186
	bu = hE
	bv = q
	goto l
bW:
	oy = m.Env.PyObject_SetItem(m, e, hC, q)
	a = m.M
	hD = oy
	goto bX
bY:
	hF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hF {
		goto aD
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hG
	if hG != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aD:
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae == 0 {
		U = 213
		V = 0
		goto i
	}
	hH = 0
	hI = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[46])))
	oA = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[99])))
	oB = m.Env.PyDict_SetItem(m, ae, oz, oA)
	a = m.M
	if oB < hH {
		goto aE
	}
	bi = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[100])))
	oD = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[48])))
	oE = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[1])))
	oF = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[101])))
	ap = Fn247(m, bi+732816, oC, oD, oE, oF)
	a = m.M
	if ap == 0 {
		goto aE
	}
	oG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+76)) = ae
	bj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bj + 1
	if bj == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bj
	if bj != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
F:
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hJ
	oH = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ap
	aq = Fn246(m, oI, d+52, -2147483647)
	a = m.M
	hK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hK {
		goto aF
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hL
	if hL != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aF:
	if aq != 0 {
		goto bZ
	}
	im = 213
	in = 0
	io = hJ
	goto by
aE:
	cZ = 213
	c0 = hH
	c1 = ae
	goto aA
bZ:
	oJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oK = m.G9
	oL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[103])))
	if oJ != oK {
		goto b0
	}
	oM = m.Env.PyDict_SetItem(m, e, hM, aq)
	a = m.M
	hN = oM
b1:
	hO = 0
	if hO <= hN {
		goto b2
	}
	bt = 213
	bu = hO
	bv = aq
	goto l
b0:
	oN = m.Env.PyObject_SetItem(m, e, hM, aq)
	a = m.M
	hN = oN
	goto b1
b2:
	hP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hP {
		goto aG
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hQ
	if hQ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aG:
	oO = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[75])))
	ar = Fn255(m, k, oP, g, e)
	a = m.M
	if ar == 0 {
		U = b0
		V = 0
		goto i
	}
	oQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	hR = 0
	hS = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[1])))
	oS = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[75])))
	oT = m.Env.PyDict_SetItem(m, oR, oS, ar)
	a = m.M
	if oT < hR {
		bt = b0
		bu = hR
		bv = ar
		goto l
	}
	hT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hT {
		goto aH
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hU
	if hU != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aH:
	hV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hV {
		goto aI
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hW
	if hW != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aI:
	hX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hX {
		goto aJ
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hY
	if hY != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aJ:
	hZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hZ {
		goto aK
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h0
	if h0 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aK:
	O = m.Env.PyDict_New(m)
	a = m.M
	if O == 0 {
		b = 1
		c = 219
		goto a
	}
	h1 = 0
	cV = 219
	h2 = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[104])))
	oV = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[64])))
	oW = m.Env.PyDict_SetItem(m, O, oU, oV)
	a = m.M
	if oW < h1 {
		bo = cV
		bp = O
		bq = h1
		goto o
	}
	cW = 0
	h3 = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[46])))
	oY = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[66])))
	oZ = m.Env.PyDict_SetItem(m, O, oX, oY)
	a = m.M
	if oZ < cW {
		bo = cV
		bp = O
		bq = cW
		goto o
	}
	bk = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[105])))
	o1 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[48])))
	o2 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[1])))
	o3 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[106])))
	af = Fn247(m, bk+732832, o0, o1, o2, o3)
	a = m.M
	if af == 0 {
		bo = cV
		bp = O
		bq = cW
		goto o
	}
	o4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = O
	bl = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bl {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bl + 1
	if bl == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bl
	if bl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
G:
	h4 = 0
	h5 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[1])))
	o6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[105])))
	o7 = m.Env.PyDict_SetItem(m, o5, o6, af)
	a = m.M
	if h4 <= o7 {
		goto b3
	}
	v = 219
	w = af
	x = h4
	goto c
o:
	ik = 0
	b6 = bo
	b7 = bp
	b8 = bq
	b9 = ik
	ca = ik
	goto S
b3:
	h6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < h6 {
		goto aL
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = h7
	if h7 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aL:
	P = m.Env.PyDict_New(m)
	a = m.M
	if P == 0 {
		b = 1
		c = 232
		goto a
	}
	h8 = 0
	cX = 232
	h9 = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[107])))
	o9 = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[108])))
	pa = m.Env.PyDict_SetItem(m, P, o8, o9)
	a = m.M
	if pa < h8 {
		K = cX
		L = P
		N = h8
		goto f
	}
	cY = 0
	ia = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[46])))
	pc = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[66])))
	pd = m.Env.PyDict_SetItem(m, P, pb, pc)
	a = m.M
	if pd < cY {
		K = cX
		L = P
		N = cY
		goto f
	}
	bm = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[109])))
	pf = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[48])))
	pg = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[1])))
	ph = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[110])))
	ag = Fn247(m, bm+732848, pe, pf, pg, ph)
	a = m.M
	if ag == 0 {
		K = cX
		L = P
		N = cY
		goto f
	}
	pi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = P
	bn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bn {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bn + 1
	if bn == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bn
	if bn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
H:
	ib = 0
	ic = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[1])))
	pk = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[109])))
	pl = m.Env.PyDict_SetItem(m, pj, pk, ag)
	a = m.M
	if !(ib <= pl) {
		bo = 232
		bp = ag
		bq = ib
		goto o
	}
	id = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < id {
		goto aM
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ie
	if ie != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aM:
	aT = m.Env.PyDict_New(m)
	a = m.M
	if aT == 0 {
		goto b
	}
	ig = 0
	ih = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[1])))
	pn = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[111])))
	po = m.Env.PyDict_SetItem(m, pm, pn, aT)
	a = m.M
	if !(ig <= po) {
		bo = 1
		bp = aT
		bq = ig
		goto o
	}
	ii = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ii {
		goto h
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ij
	if ij != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto h
aR:
	pw = m.Env.PyErr_Occurred(m)
	a = m.M
	if pw != 0 {
		goto h
	}
	px = m.G1
	py = m.G3
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	m.Env.PyErr_SetString(m, pz, px+48343)
	a = m.M
	goto h
aT:
	i0 = 0
	goto aU
}
func Fn4700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn5251(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var nh, b, fO, db, fP, ni, fQ, fR, a6, nj, nk, fS, fT, fU, fV, fW int32
	var c, fX, fY, fZ, nl, eP, nm, bI, f0, f1, nn, no, np, f2, B, nq int32
	var f3, nr, f4, ns, nt, a7, f5, f6, nu, f7, f8, eQ, f9, nv, n, nw int32
	var C, nx, ny, nz, nA, nB, eR, ga, gb, nC, D, nD, nE, nF, nG, nH int32
	var eS, gc, gd, ge, gf, gg, nI, eT, nJ, bJ, gh, gi, gj, gk, nK, nL int32
	var nM, gl, E, nN, gm, nO, gn, nP, nQ, F, gp, gq, nR, nS, eU, eV int32
	var gr, gs, gt, gu, a8, bK, gv, gw, nT, t, gx, gy, gz, gA, nU, nV int32
	var nW, nX, gB, gC, gD, gE, dc, nY, nZ, Z, n0, n1, eW, eX, gF, gG int32
	var gH, gI, a9, dd, gJ, gK, eY, n2, n3, aI, gL, bL, gM, gN, gO, gP int32
	var gQ, gR, gS, G, eZ, gT, gU, ba, gV, gW, gX, n4, e0, n5, bM, gY int32
	var gZ, n6, n7, n8, g0, H, n9, g1, oa, g2, ob, oc, bb, g3, g4, od int32
	var g5, g6, g7, oe, e1, of, bN, g8, g9, og, oh, oi, ha, e2, hb, oj int32
	var I, ok, hc, ol, hd, om, on, bO, he, hf, bP, oo, op, hg, oq, de int32
	var or, u, hh, hi, os, ot, ou, hj, hk, hl, ov, ow, ox, hm, J, oy int32
	var hn, oz, ho, oA, oB, K, hp, hq, oC, oD, e3, e4, hr, hs, ht, hu int32
	var hv, bc, hw, aJ, oE, oF, aK, hx, hy, hz, hA, hB, hC, hD, hE, L int32
	var oG, hF, oH, hG, oI, oJ, N, hH, r, hI, hJ, oK, oL, e5, e6, hK int32
	var hL, hM, hN, hO, aL, hP, bd, oM, oN, aM, hQ, hR, hS, hT, hU, hV int32
	var hW, hX, hY, e7, e8, v, d, oO, oP, hZ, oQ, df, oR, w, h0, h1 int32
	var oS, oT, oU, h2, O, oV, h3, oW, h4, oX, oY, P, x, h5, h6, oZ int32
	var o0, e9, fa, h7, h8, h9, ia, bQ, be, ib, ic, id, ie, ig, ih, ii int32
	var ij, ik, il, o1, o2, o3, im, Q, o4, in, o5, io, o6, o7, R, dg int32
	var ip, iq, o8, o9, fb, fc, ir, is, it, iu, bR, bf, iv, iw, ix, iy int32
	var iz, iA, iB, iC, e, s, fd, fe, iD, pa, pb, pc, iE, pd, pe, pf int32
	var bS, iF, pg, ph, pi, pj, f, bT, o, iG, iH, dh, iI, pk, pl, pm int32
	var iJ, iK, pn, po, pp, iL, iM, pq, pr, ps, iN, bU, pt, pu, pv, pw int32
	var g, bV, iO, px, ff, py, bW, iP, iQ, pz, pA, pB, iR, S, pC, iS int32
	var pD, iT, pE, pF, q, aN, iU, iV, iW, pG, fg, pH, bX, iX, iY, pI int32
	var pJ, pK, iZ, T, pL, i0, pM, i1, pN, pO, U, i2, i3, i4, pP, pQ int32
	var fh, fi, i5, i6, i7, i8, bY, i9, bg, ja, aa, jb, jc, jd, je, fj int32
	var jf, pR, pS, ab, pT, jg, pU, jh, pV, pW, V, di, ji, jj, pX, pY int32
	var fk, fl, jk, jl, jm, jn, bZ, fm, jo, jp, pZ, bh, jq, jr, p0, p1 int32
	var fn, fo, js, jt, ju, jv, dj, jw, bi, jx, p2, aO, jy, h, jz, jA int32
	var jB, jC, jD, jE, jF, jG, dk, jH, jI, jJ, jK, fp, p3, p4, ac, p5 int32
	var jL, p6, jM, p7, p8, i, jN, jO, jP, p9, qa, ad, qb, jQ, qc, jR int32
	var qd, qe, l, jS, jT, jU, jV, fq, qf, qg, ae, qh, jW, qi, jX, qj int32
	var qk, W, dl, jY, jZ, ql, qm, fr, fs, j0, j1, j2, j3, j4, ft, b0 int32
	var j5, fu, j6, j7, dm, X, j8, j9, ka, kb, kc, kd, aP, fv, qn, ke int32
	var qo, qp, qq, qr, qs, qt, qu, qv, qw, qx, qy, qz, b1, b2, bj, qA int32
	var qB, bk, kf, kg, kh, qC, qD, fw, fx, ki, kj, kk, kl, dn, bl, km int32
	var kn, ko, qE, aQ, kp, p, kq, kr, ks, kt, ku, kv, kw, kx, do, ky int32
	var kz, kA, kB, kC, qF, qG, af, kD, kE, kF, qH, kG, qI, kH, qJ, qK int32
	var Y, kI, kJ, kK, qL, qM, fy, fz, kL, kM, kN, kO, dp, kP, bm, kQ int32
	var qN, kR, qO, aR, kS, y, kT, kU, kV, kW, kX, kY, kZ, k0, fA, z int32
	var fB, dq, b3, qP, qQ, qR, qS, fC, fD, aS, k1, qT, k2, qU, qV, qW int32
	var k3, k4, qX, qY, fE, fF, k5, k6, k7, k8, k9, la, dr, bn, qZ, aT int32
	var lb, ds, lc, ld, le, lf, lg, lh, li, lj, lk, ll, b4, lm, ln, lo int32
	var lp, lq, lr, ls, bo, bp, bq, br, lt, lu, lv, bs, lw, lx, ly, b5 int32
	var lz, lA, lB, lC, lD, dt, lE, lF, du, dv, dw, dx, dy, dz, lG, dA int32
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, lH, lI, b6, lJ int32
	var lK, lL, lM, lN, lO, lP, dN, lQ, lR, lS, lT, lU, lV, lW, lX, lY int32
	var lZ, l2, l3, l4, l5, l6, l7, l8, l9, ma, mb, mc, md, me, mf, mg int32
	var mh, dO, dP, dQ, dR, dS, dT, dU, mi, mj, mk, ml, mm, mn, mo, dV int32
	var mp, mq, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, bt, dW, dX, dY int32
	var dZ, d0, d1, d2, d3, d4, d5, d6, d7, mB, mC, b7, b8, b9, ca, cb int32
	var cc, cd, ce, cf, cg, ch, ci, cj, fG, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, mD, mE, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, au, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, aF, aG, mF, mG, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var cv, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, mH, mI, cw int32
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, ek, el, em, en, eo, ep int32
	var eq, er, es, et, eu, mJ, mK, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, mL, mM, cR, cS, cT int32
	var cU, cV, cW, cX, cY, cZ, eF, eG, eH, eI, eJ, eK, eL, eM, eN, mN int32
	var mO, aU, aV, aW, aX, aY, aZ, a0, a1, mP, mQ, mR, mS, mT, mU, mV int32
	var mW, mX, mY, mZ, fH, fI, fJ, fK, fL, fM, c0, c1, eO, c2, c3, c4 int32
	var m0, fN, c5, c6, c7, c8, c9, da, m1, m2, a2, A, a3, a4, a5, m3 int32
	var m4, m5, m6, m7, m8, m9, na, nb, nc, j, k, nd, bH, aH, ne, nf int32
	var ng int64
	_ = nj
	nh = m.G0
	b = nh - 32
	m.G0 = b
	fO = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[112])))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[113])))
	if fP < 1 {
		goto L
	}
	ni = *(*int32)(unsafe.Add(a, uint32(db)+16))
	if ni != 20 {
		goto L
	}
	fQ = m.G1
	fR = fP + -1
	*(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[113]))) = fR
	a6 = *(*int32)(unsafe.Add(a, uint32(fQ+940308+fR<<2)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = 0
	ng = 0
	*(*int64)(unsafe.Add(a, uint32(a6)+8)) = ng
	*(*int64)(unsafe.Add(a, uint32(a6))) = ng
	nj = m.Env.PyObject_Init(m, a6, db)
	a = m.M
	m.Env.PyObject_GC_Track(m, a6)
	a = m.M
	c = a6
bv:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	fX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fX {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fX + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	fY = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < fY {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = fY + 1
bx:
	fZ = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[114])))
	eP = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[115])))
	nm = *(*int32)(unsafe.Add(a, uint32(eP)+12))
	bI = m.Env.X_PyDict_GetItem_KnownHash(m, nl, eP, nm)
	a = m.M
	if bI == 0 {
		goto by
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < f0 {
		B = bI
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = f0 + 1
	B = bI
M:
	nq = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[116])))
	nr = *(*int32)(unsafe.Add(a, uint32(B)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(nr)+72))
	if f4 == 0 {
		goto bz
	}
	ns = m.T0[f4].(func(*base.Module, int32, int32) int32)(m, B, f3)
	a = m.M
	a7 = ns
bA:
	if a7 != 0 {
		goto bB
	}
	mg = B
	mh = 672
bC:
	dO = 0
	dP = mg
	dQ = mh
	dR = dO
	dS = dO
	dT = dO
	dU = dO
l:
	mi = dP
	mj = dQ
	mk = dR
	ml = dS
	mm = 0
	mn = dT
	mo = dU
bD:
	dV = 0
	mp = mi
	mq = dV
	mr = mj
	ms = dV
	mt = mk
	mu = ml
	mv = dV
	mw = mm
	mx = mn
	my = mo
	mz = dV
bE:
	mA = 0
	bt = mp
	dW = mq
	dX = mA
	dY = mr
	dZ = ms
	d0 = mt
	d1 = mu
	d2 = mA
	d3 = mv
	d4 = mw
	d5 = mx
	d6 = my
	d7 = mz
m:
	mB = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < mB {
		goto N
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = mC
	if mC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
N:
	b7 = dW
	b8 = d7
	b9 = dX
	ca = dY
	cb = dZ
	cc = d0
	cd = d1
	ce = d2
	cf = d3
	cg = d4
	ch = d5
	ci = d6
	cj = 0
n:
	fG = 0
	if b8 == fG {
		bu = b7
		bv = b9
		bw = ca
		bx = cb
		by = cc
		bz = cd
		bA = ce
		bB = cf
		bC = cg
		bD = ch
		bE = ci
		bF = fG
		bG = cj
		goto i
	}
	ag = b7
	ah = b8
	ai = b9
	aj = ca
	ak = cb
	al = cc
	am = cd
	an = ce
	ao = cf
	ap = cg
	aq = ch
	ar = ci
	as = fG
	at = cj
d:
	mD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < mD {
		bu = ag
		bv = ai
		bw = aj
		bx = ak
		by = al
		bz = am
		bA = an
		bB = ao
		bC = ap
		bD = aq
		bE = ar
		bF = as
		bG = at
		goto i
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = mE
	if mE != 0 {
		bu = ag
		bv = ai
		bw = aj
		bx = ak
		by = al
		bz = am
		bA = an
		bB = ao
		bC = ap
		bD = aq
		bE = ar
		bF = as
		bG = at
		goto i
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	bu = ag
	bv = ai
	bw = aj
	bx = ak
	by = al
	bz = am
	bA = an
	bB = ao
	bC = ap
	bD = aq
	bE = ar
	bF = as
	bG = at
i:
	if bu == 0 {
		ck = bv
		cl = bw
		cm = bx
		cn = by
		co = bz
		cp = bA
		cq = bB
		cr = bC
		cs = bD
		ct = bE
		cu = bF
		cv = bG
		goto o
	}
	au = bu
	av = bv
	aw = bw
	ax = bx
	ay = by
	az = bz
	aA = bA
	aB = bB
	aC = bC
	aD = bD
	aE = bE
	aF = bF
	aG = bG
e:
	mF = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < mF {
		ck = av
		cl = aw
		cm = ax
		cn = ay
		co = az
		cp = aA
		cq = aB
		cr = aC
		cs = aD
		ct = aE
		cu = aF
		cv = aG
		goto o
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = mG
	if mG != 0 {
		ck = av
		cl = aw
		cm = ax
		cn = ay
		co = az
		cp = aA
		cq = aB
		cr = aC
		cs = aD
		ct = aE
		cu = aF
		cv = aG
		goto o
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	ck = av
	cl = aw
	cm = ax
	cn = ay
	co = az
	cp = aA
	cq = aB
	cr = aC
	cs = aD
	ct = aE
	cu = aF
	cv = aG
o:
	if cm == 0 {
		cw = ck
		cx = cl
		cy = cn
		cz = co
		cA = cp
		cB = cq
		cC = cr
		cD = cs
		cE = ct
		cF = cu
		cG = cv
		goto p
	}
	d8 = ck
	d9 = cl
	ea = cm
	eb = cn
	ec = co
	ed = cp
	ee = cq
	ef = cr
	eg = cs
	eh = ct
	ei = cu
	ej = cv
bF:
	mH = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < mH {
		cw = d8
		cx = d9
		cy = eb
		cz = ec
		cA = ed
		cB = ee
		cC = ef
		cD = eg
		cE = eh
		cF = ei
		cG = ej
		goto p
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = mI
	if mI != 0 {
		cw = d8
		cx = d9
		cy = eb
		cz = ec
		cA = ed
		cB = ee
		cC = ef
		cD = eg
		cE = eh
		cF = ei
		cG = ej
		goto p
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
	cw = d8
	cx = d9
	cy = eb
	cz = ec
	cA = ed
	cB = ee
	cC = ef
	cD = eg
	cE = eh
	cF = ei
	cG = ej
p:
	if cG == 0 {
		cH = cw
		cI = cx
		cJ = cy
		cK = cz
		cL = cA
		cM = cB
		cN = cC
		cO = cD
		cP = cE
		cQ = cF
		goto q
	}
	ek = cw
	el = cx
	em = cy
	en = cz
	eo = cA
	ep = cB
	eq = cC
	er = cD
	es = cE
	et = cF
	eu = cG
bG:
	mJ = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < mJ {
		cH = ek
		cI = el
		cJ = em
		cK = en
		cL = eo
		cM = ep
		cN = eq
		cO = er
		cP = es
		cQ = et
		goto q
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = mK
	if mK != 0 {
		cH = ek
		cI = el
		cJ = em
		cK = en
		cL = eo
		cM = ep
		cN = eq
		cO = er
		cP = es
		cQ = et
		goto q
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
	cH = ek
	cI = el
	cJ = em
	cK = en
	cL = eo
	cM = ep
	cN = eq
	cO = er
	cP = es
	cQ = et
q:
	if cM == 0 {
		cR = cH
		cS = cI
		cT = cJ
		cU = cK
		cV = cL
		cW = cN
		cX = cO
		cY = cP
		cZ = cQ
		goto r
	}
	ev = cH
	ew = cI
	ex = cJ
	ey = cK
	ez = cL
	eA = cM
	eB = cN
	eC = cO
	eD = cP
	eE = cQ
bH:
	mL = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < mL {
		cR = ev
		cS = ew
		cT = ex
		cU = ey
		cV = ez
		cW = eB
		cX = eC
		cY = eD
		cZ = eE
		goto r
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = mM
	if mM != 0 {
		cR = ev
		cS = ew
		cT = ex
		cU = ey
		cV = ez
		cW = eB
		cX = eC
		cY = eD
		cZ = eE
		goto r
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
	cR = ev
	cS = ew
	cT = ex
	cU = ey
	cV = ez
	cW = eB
	cX = eC
	cY = eD
	cZ = eE
r:
	if cV == 0 {
		aU = cR
		aV = cS
		aW = cT
		aX = cU
		aY = cW
		aZ = cX
		a0 = cY
		a1 = cZ
		goto s
	}
	eF = cR
	eG = cS
	eH = cT
	eI = cU
	eJ = cV
	eK = cW
	eL = cX
	eM = cY
	eN = cZ
bI:
	mN = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < mN {
		aU = eF
		aV = eG
		aW = eH
		aX = eI
		aY = eK
		aZ = eL
		a0 = eM
		a1 = eN
		goto s
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = mO
	if mO != 0 {
		aU = eF
		aV = eG
		aW = eH
		aX = eI
		aY = eK
		aZ = eL
		a0 = eM
		a1 = eN
		goto s
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
	aU = eF
	aV = eG
	aW = eH
	aX = eI
	aY = eK
	aZ = eL
	a0 = eM
	a1 = eN
s:
	if a1 == 0 {
		goto t
	}
	mP = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < mP {
		goto t
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = mQ
	if mQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
t:
	if aU == 0 {
		fH = aV
		fI = aW
		fJ = aX
		fK = aY
		fL = aZ
		fM = a0
		goto O
	}
	mR = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < mR {
		fH = aV
		fI = aW
		fJ = aX
		fK = aY
		fL = aZ
		fM = a0
		goto O
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = mS
	if mS != 0 {
		c0 = aZ
		c1 = a0
		eO = aV
		c2 = aW
		c3 = aX
		c4 = aY
		goto u
	}
	mT = aU
	mU = aV
	mV = aW
	mW = aX
	mX = aY
	mY = aZ
	mZ = a0
bJ:
	m.Env.X_Py_Dealloc(m, mT)
	a = m.M
	fH = mU
	fI = mV
	fJ = mW
	fK = mX
	fL = mY
	fM = mZ
O:
	c0 = fL
	c1 = fM
	eO = fH
	c2 = fI
	c3 = fJ
	c4 = fK
u:
	m0 = m.G1
	Fn4944(m, m0+80176, eO, m0+3579)
	a = m.M
	fN = 0
	if c3 == fN {
		a2 = c0
		A = fN
		a3 = c1
		a4 = c2
		a5 = c4
		goto v
	}
	c5 = c0
	c6 = fN
	c7 = c1
	c8 = c2
	c9 = c3
	da = c4
P:
	m1 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < m1 {
		a2 = c5
		A = c6
		a3 = c7
		a4 = c8
		a5 = da
		goto v
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = m2
	if m2 != 0 {
		a2 = c5
		A = c6
		a3 = c7
		a4 = c8
		a5 = da
		goto v
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
	a2 = c5
	A = c6
	a3 = c7
	a4 = c8
	a5 = da
v:
	if a4 == 0 {
		goto w
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < m3 {
		goto w
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = m4
	if m4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
w:
	if a3 == 0 {
		goto x
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < m5 {
		goto x
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = m6
	if m6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
x:
	if a2 == 0 {
		goto y
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < m7 {
		goto y
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = m8
	if m8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
y:
	if a5 == 0 {
		goto z
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < m9 {
		goto z
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = na
	if na != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
z:
	if A != 0 {
		goto bK
	}
	bH = 0
	aH = c
f:
	ne = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ne {
		goto Q
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = nf
	if nf != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
Q:
	m.G0 = b + 32
	return bH
a:
	nd = m.G1
	Fn4944(m, nd+80176, k, nd+3579)
	a = m.M
	bH = 0
	aH = j
	goto f
L:
	nk = *(*int32)(unsafe.Add(a, uint32(db)+152))
	fS = m.T0[nk].(func(*base.Module, int32, int32) int32)(m, db, 0)
	a = m.M
	if fS != 0 {
		c = fS
		goto bv
	}
	fT = 671
	fU = m.G5
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < fV {
		j = fU
		k = fT
		goto a
	}
	fW = m.G5
	*(*int32)(unsafe.Add(a, uint32(fW))) = fV + 1
	j = fW
	k = fT
	goto a
by:
	f1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f1 == 0 {
		goto R
	}
	nn = m.G13
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	np = m.Env.PyErr_GivenExceptionMatches(m, f1, no)
	a = m.M
	if np != 0 {
		goto bL
	}
	j = c
	k = 672
	goto a
R:
	f2 = Fn4947(m, eP)
	a = m.M
	if f2 != 0 {
		B = f2
		goto M
	}
	j = c
	k = 672
	goto a
bL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
bz:
	nt = m.Env.PyObject_GetAttr(m, B, f3)
	a = m.M
	a7 = nt
	goto bA
bB:
	f5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < f5 {
		goto S
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = f6
	if f6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
S:
	nu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < f7 {
		goto T
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = f8
	if f8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
T:
	if nu != a7 {
		goto b
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < f9 {
		n = eQ
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(eQ))) = f9 + 1
	nv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = nv
bM:
	nw = m.G26
	C = m.Env.PyObject_RichCompare(m, n, nw, int32(3))
	a = m.M
	if C == 0 {
		ba = n
		goto g
	}
	nx = m.G22
	if C == nx {
		goto U
	}
	ny = m.G21
	if C == ny {
		goto U
	}
	nz = m.G5
	if C != nz {
		goto bN
	}
U:
	nA = m.G22
	eR = base.B2i32(C == nA)
bO:
	ga = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ga {
		goto V
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gb
	if gb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
V:
	if eR < 0 {
		ba = n
		goto g
	}
	if eR == 0 {
		goto bP
	}
	nC = m.G30
	D = m.Env.PyObject_RichCompare(m, n, nC, int32(3))
	a = m.M
	if D == 0 {
		ba = n
		goto g
	}
	nD = m.G22
	if D == nD {
		goto W
	}
	nE = m.G21
	if D == nE {
		goto W
	}
	nF = m.G5
	if D != nF {
		goto bQ
	}
W:
	nG = m.G22
	eS = base.B2i32(D == nG)
bR:
	gc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gc {
		goto X
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gd
	if gd != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
X:
	if eS < 0 {
		ba = n
		goto g
	}
	ge = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ge {
		goto Y
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gf
	if gf != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	if eS == 0 {
		goto b
	}
	gg = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[114])))
	eT = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[120])))
	nJ = *(*int32)(unsafe.Add(a, uint32(eT)+12))
	bJ = m.Env.X_PyDict_GetItem_KnownHash(m, nI, eT, nJ)
	a = m.M
	if bJ == 0 {
		goto bS
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gh {
		E = bJ
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gh + 1
	E = bJ
Z:
	nN = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[121])))
	nO = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(nO)+72))
	if gn == 0 {
		goto bT
	}
	nP = m.T0[gn].(func(*base.Module, int32, int32) int32)(m, E, gm)
	a = m.M
	F = nP
bU:
	if F != 0 {
		goto bV
	}
	lH = E
	lI = 672
bW:
	b6 = 0
	lJ = lH
	lK = lI
	lL = b6
	lM = b6
	lN = b6
	lO = b6
	lP = b6
bX:
	dN = 0
	lQ = dN
	lR = lJ
	lS = lK
	lT = dN
	lU = lL
	lV = lM
	lW = dN
	lX = lN
	lY = lO
	lZ = lP
	l2 = dN
bY:
	l3 = lQ
	l4 = lR
	l5 = lS
	l6 = lT
	l7 = lU
	l8 = lV
	l9 = 0
	ma = lW
	mb = lX
	mc = lY
	md = lZ
	me = l2
bZ:
	mf = 0
	ag = l3
	ah = l4
	ai = mf
	aj = l5
	ak = l6
	al = l7
	am = l8
	an = l9
	ao = ma
	ap = mb
	aq = mc
	ar = md
	as = mf
	at = me
	goto d
A:
	dM = 0
	if dA == dM {
		bu = dB
		bv = dC
		bw = dD
		bx = dE
		by = dF
		bz = dG
		bA = dH
		bB = dI
		bC = dJ
		bD = dK
		bE = dL
		bF = dM
		bG = dM
		goto i
	}
	bt = dA
	dW = dB
	dX = dC
	dY = dD
	dZ = dE
	d0 = dF
	d1 = dG
	d2 = dH
	d3 = dI
	d4 = dJ
	d5 = dK
	d6 = dL
	d7 = dM
	goto m
j:
	lG = m.G1
	Fn4944(m, lG+80176, dw, lG+3579)
	a = m.M
	c5 = dv
	c6 = 0
	c7 = dx
	c8 = dy
	c9 = d
	da = dz
	goto P
c:
	du = 0
	dv = du
	dw = 681
	dx = du
	dy = du
	dz = du
	goto j
aa:
	dv = g
	dw = lE
	dx = f
	dy = e
	dz = lF
	goto j
ab:
	lE = 709
	lF = 0
	goto aa
ac:
	dt = 0
	d8 = dt
	d9 = lB
	ea = q
	eb = e
	ec = d
	ed = dt
	ee = dt
	ef = lC
	eg = g
	eh = f
	ei = dt
	ej = lD
	goto bF
ad:
	lA = 0
	lB = lz
	lC = lA
	lD = lA
	goto ac
ae:
	lz = 710
	goto ad
af:
	b5 = 0
	au = aa
	av = ly
	aw = jf
	ax = q
	ay = e
	az = d
	aA = b5
	aB = b5
	aC = b5
	aD = g
	aE = f
	aF = b5
	aG = b5
	goto e
ag:
	lx = 0
	lQ = lw
	lR = l
	lS = jV
	lT = lx
	lU = e
	lV = d
	lW = i
	lX = h
	lY = g
	lZ = f
	l2 = lx
	goto bY
ah:
	c5 = g
	c6 = ds
	c7 = f
	c8 = e
	c9 = d
	da = h
	goto P
k:
	lt = *(*int32)(unsafe.Add(a, uint32(bo)))
	if lt <= 1073741823 {
		goto b0
	}
	lu = 0
	c0 = 0
	c1 = lu
	eO = bp
	c2 = bq
	c3 = br
	c4 = lu
	goto u
b:
	gX = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[114])))
	e0 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[115])))
	n5 = *(*int32)(unsafe.Add(a, uint32(e0)+12))
	bM = m.Env.X_PyDict_GetItem_KnownHash(m, n4, e0, n5)
	a = m.M
	if bM == 0 {
		goto b1
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gY {
		H = bM
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = gY + 1
	H = bM
ai:
	n9 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[116])))
	oa = *(*int32)(unsafe.Add(a, uint32(H)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(oa)+72))
	if g2 == 0 {
		goto b2
	}
	ob = m.T0[g2].(func(*base.Module, int32, int32) int32)(m, H, g1)
	a = m.M
	bb = ob
b3:
	if bb != 0 {
		goto b4
	}
	mg = H
	mh = 677
	goto bC
g:
	if ba == 0 {
		goto b5
	}
	gV = 0
	bo = ba
	bp = 672
	bq = gV
	br = gV
	goto k
bN:
	nB = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	eR = nB
	goto bO
bS:
	gk = m.Env.PyErr_Occurred(m)
	a = m.M
	if gk == 0 {
		goto aj
	}
	nK = m.G13
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	nM = m.Env.PyErr_GivenExceptionMatches(m, gk, nL)
	a = m.M
	if nM != 0 {
		goto b6
	}
	j = c
	k = 672
	goto a
bP:
	gi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gi {
		goto b
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gj
	if gj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
bQ:
	nH = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	eS = nH
	goto bR
aj:
	gl = Fn4947(m, eT)
	a = m.M
	if gl != 0 {
		E = gl
		goto Z
	}
	j = c
	k = 672
	goto a
b6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
bT:
	nQ = m.Env.PyObject_GetAttr(m, E, gm)
	a = m.M
	F = nQ
	goto bU
bV:
	gp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gp {
		goto ak
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gq
	if gq != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ak:
	nR = *(*int32)(unsafe.Add(a, uint32(F)+4))
	nS = m.G27
	if nR == nS {
		goto b7
	}
	a8 = 0
	bK = F
	gv = b + 4
	gw = -2147483647
b8:
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	nT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = nT
	t = Fn4931(m, bK, gv, gw)
	a = m.M
	if a8 == 0 {
		goto B
	}
	gx = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gx {
		goto B
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gy
	if gy != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
B:
	gz = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gz {
		goto al
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gA
	if gA != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
al:
	if t != 0 {
		goto b9
	}
	j = c
	k = 672
	goto a
b7:
	eU = *(*int32)(unsafe.Add(a, uint32(F)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(F)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < gr {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(eV))) = gr + 1
ca:
	gs = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < gs {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = gs + 1
cb:
	gt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gt {
		goto am
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gu
	if gu != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
am:
	a8 = eV
	bK = eU
	gv = b
	gw = 2
	goto b8
b9:
	nU = m.G22
	if t == nU {
		goto an
	}
	nV = m.G21
	if t == nV {
		goto an
	}
	nW = m.G5
	if t != nW {
		goto cc
	}
an:
	nX = m.G22
	gC = base.B2i32(t == nX)
cd:
	gD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gD {
		goto ao
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gE
	if gE != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ao:
	if gC != 0 {
		goto b
	}
	dc = 673
	nY = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[122])))
	Z = Fn4925(m, nZ)
	a = m.M
	if Z == 0 {
		j = c
		k = dc
		goto a
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	n1 = m.G27
	if n0 == n1 {
		goto ce
	}
	a9 = Z
	dd = 0
	gJ = b + 4
	gK = -2147483647
cf:
	*(*int32)(unsafe.Add(a, uint32(b))) = dd
	eY = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n2
	n3 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n3
	aI = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[125])))
	if aI == 0 {
		gR = a9
		gS = dd
		goto cg
	}
	gL = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gL {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = gL + 1
ch:
	bL = m.Env.PyObject_Vectorcall(m, a9, gJ, gK, aI)
	a = m.M
	Fn4894(m, dd)
	a = m.M
	gM = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gM {
		goto ap
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gN
	if gN != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ap:
	gO = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gO {
		goto aq
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gP
	if gP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aq:
	if bL != 0 {
		goto ci
	}
	gQ = 0
	gR = gQ
	gS = gQ
cg:
	G = 0
	dA = gR
	dB = gS
	dC = G
	dD = 673
	dE = G
	dF = G
	dG = G
	dH = G
	dI = G
	dJ = G
	dK = G
	dL = G
	goto A
cc:
	gB = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if gB < 0 {
		ba = t
		goto g
	}
	gC = gB
	goto cd
ce:
	eW = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	gF = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < gF {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(eX))) = gF + 1
cj:
	gG = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < gG {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(eW))) = gG + 1
ck:
	gH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gH {
		goto ar
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gI
	if gI != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ar:
	a9 = eW
	dd = eX
	gJ = b
	gK = 2
	goto cf
ci:
	eZ = 0
	Fn4979(m, bL, eZ, eZ, eZ)
	a = m.M
	gT = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gT {
		j = c
		k = dc
		goto a
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gU
	if gU != 0 {
		j = c
		k = dc
		goto a
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	j = c
	k = dc
	goto a
b5:
	gW = m.G1
	Fn4944(m, gW+80176, 672, gW+3579)
	a = m.M
	bH = 0
	aH = c
	goto f
b1:
	gZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gZ == 0 {
		goto as
	}
	n6 = m.G13
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	n8 = m.Env.PyErr_GivenExceptionMatches(m, gZ, n7)
	a = m.M
	if n8 != 0 {
		goto cl
	}
	j = c
	k = 677
	goto a
as:
	g0 = Fn4947(m, e0)
	a = m.M
	if g0 != 0 {
		H = g0
		goto ai
	}
	j = c
	k = 677
	goto a
cl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
b2:
	oc = m.Env.PyObject_GetAttr(m, H, g1)
	a = m.M
	bb = oc
	goto b3
b4:
	g3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < g3 {
		goto at
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = g4
	if g4 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
at:
	od = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g5 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < g5 {
		goto au
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = g6
	if g6 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
au:
	if od != bb {
		goto cm
	}
	g7 = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[114])))
	e1 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[126])))
	of = *(*int32)(unsafe.Add(a, uint32(e1)+12))
	bN = m.Env.X_PyDict_GetItem_KnownHash(m, oe, e1, of)
	a = m.M
	if bN == 0 {
		goto cn
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < g8 {
		I = bN
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = g8 + 1
	I = bN
av:
	ok = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[127])))
	ol = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(ol)+72))
	if hd == 0 {
		goto co
	}
	om = m.T0[hd].(func(*base.Module, int32, int32) int32)(m, I, hc)
	a = m.M
	bO = om
cp:
	if bO != 0 {
		goto cq
	}
	lH = I
	lI = 677
	goto bW
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bP
	oo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	op = m.G30
	hg = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[114])))
	de = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[117])))
	or = *(*int32)(unsafe.Add(a, uint32(de)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, oq, de, or)
	a = m.M
	if oo != op {
		goto cr
	}
	if u == 0 {
		goto cs
	}
	hh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hh {
		L = u
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = hh + 1
	L = u
aw:
	oG = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[128])))
	oH = *(*int32)(unsafe.Add(a, uint32(L)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(oH)+72))
	if hG == 0 {
		goto ct
	}
	oI = m.T0[hG].(func(*base.Module, int32, int32) int32)(m, L, hF)
	a = m.M
	N = oI
cu:
	if N != 0 {
		goto cv
	}
	hH = L
cw:
	r = 0
	au = hH
	av = r
	aw = 679
	ax = r
	ay = r
	az = r
	aA = r
	aB = r
	aC = r
	aD = r
	aE = r
	aF = r
	aG = r
	goto e
cm:
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hb = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < hb {
		bP = e2
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = hb + 1
	oj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bP = oj
	goto h
cn:
	g9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g9 == 0 {
		goto ax
	}
	og = m.G13
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	oi = m.Env.PyErr_GivenExceptionMatches(m, g9, oh)
	a = m.M
	if oi != 0 {
		goto cx
	}
	j = c
	k = 677
	goto a
ax:
	ha = Fn4947(m, e1)
	a = m.M
	if ha != 0 {
		I = ha
		goto av
	}
	j = c
	k = 677
	goto a
cx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
co:
	on = m.Env.PyObject_GetAttr(m, I, hc)
	a = m.M
	bO = on
	goto cp
cq:
	he = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < he {
		bP = bO
		goto h
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hf
	if hf != 0 {
		bP = bO
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	bP = bO
	goto h
ay:
	oO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	oP = m.G30
	hZ = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[114])))
	df = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[117])))
	oR = *(*int32)(unsafe.Add(a, uint32(df)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, oQ, df, oR)
	a = m.M
	if oO != oP {
		goto cy
	}
	if w == 0 {
		goto cz
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < h0 {
		O = w
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = h0 + 1
	O = w
az:
	oV = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[128])))
	oW = *(*int32)(unsafe.Add(a, uint32(O)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(oW)+72))
	if h4 == 0 {
		goto cA
	}
	oX = m.T0[h4].(func(*base.Module, int32, int32) int32)(m, O, h3)
	a = m.M
	P = oX
cB:
	if P != 0 {
		goto cC
	}
	x = 0
	au = O
	av = x
	aw = 681
	ax = x
	ay = x
	az = d
	aA = x
	aB = x
	aC = x
	aD = x
	aE = x
	aF = x
	aG = x
	goto e
C:
	v = 0
	b7 = v
	b8 = e7
	b9 = v
	ca = 679
	cb = e8
	cc = v
	cd = v
	ce = v
	cf = v
	cg = v
	ch = v
	ci = v
	cj = v
	goto n
aA:
	hY = 0
	e7 = hY
	e8 = hY
	goto C
cv:
	hI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hI {
		goto aB
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hJ
	if hJ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aB:
	oK = *(*int32)(unsafe.Add(a, uint32(N)+4))
	oL = m.G27
	if oK == oL {
		goto cD
	}
	hO = b + 4
	aL = 0
	hP = -2147483648
	bd = N
cE:
	oM = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = oM
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	oN = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[129])))
	if aM == 0 {
		e7 = aL
		e8 = bd
		goto C
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hQ {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = hQ + 1
cF:
	hR = m.Env.PyObject_Vectorcall(m, bd, hO, hP, aM)
	a = m.M
	if aL == 0 {
		goto D
	}
	hS = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hS {
		goto D
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hT
	if hT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
D:
	hU = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hU {
		goto aC
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hV
	if hV != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aC:
	hW = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hW {
		goto aD
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hX
	if hX != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aD:
	if hR != 0 {
		d = hR
		goto ay
	}
	goto aA
cr:
	if u == 0 {
		goto cG
	}
	hk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hk {
		J = u
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = hk + 1
	J = u
aE:
	oy = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[118])))
	oz = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(oz)+72))
	if ho == 0 {
		goto cH
	}
	oA = m.T0[ho].(func(*base.Module, int32, int32) int32)(m, J, hn)
	a = m.M
	K = oA
cI:
	if K == 0 {
		hH = J
		goto cw
	}
	hp = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hp {
		goto aF
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hq
	if hq != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aF:
	oC = *(*int32)(unsafe.Add(a, uint32(K)+4))
	oD = m.G27
	if oC == oD {
		goto cJ
	}
	hv = b + 4
	bc = K
	hw = -2147483648
	aJ = 0
cK:
	oE = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = oE
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	oF = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[129])))
	if aK == 0 {
		e7 = bc
		e8 = aJ
		goto C
	}
	hx = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hx {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = hx + 1
cL:
	hy = m.Env.PyObject_Vectorcall(m, bc, hv, hw, aK)
	a = m.M
	if aJ == 0 {
		goto E
	}
	hz = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hz {
		goto E
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hA
	if hA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
E:
	hB = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hB {
		goto aG
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hC
	if hC != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aG:
	hD = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hD {
		goto aH
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hE
	if hE != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aH:
	if hy == 0 {
		goto aA
	}
	d = hy
	goto ay
cs:
	hi = m.Env.PyErr_Occurred(m)
	a = m.M
	if hi == 0 {
		goto aI
	}
	os = m.G13
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	ou = m.Env.PyErr_GivenExceptionMatches(m, hi, ot)
	a = m.M
	if ou != 0 {
		goto cM
	}
	j = c
	k = 679
	goto a
aI:
	hj = Fn4947(m, de)
	a = m.M
	if hj != 0 {
		L = hj
		goto aw
	}
	j = c
	k = 679
	goto a
cM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aI
cG:
	hl = m.Env.PyErr_Occurred(m)
	a = m.M
	if hl == 0 {
		goto aJ
	}
	ov = m.G13
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	ox = m.Env.PyErr_GivenExceptionMatches(m, hl, ow)
	a = m.M
	if ox != 0 {
		goto cN
	}
	j = c
	k = 679
	goto a
aJ:
	hm = Fn4947(m, de)
	a = m.M
	if hm != 0 {
		J = hm
		goto aE
	}
	j = c
	k = 679
	goto a
cN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
cH:
	oB = m.Env.PyObject_GetAttr(m, J, hn)
	a = m.M
	K = oB
	goto cI
cJ:
	e3 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	hr = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < hr {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = hr + 1
cO:
	hs = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < hs {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = hs + 1
cP:
	ht = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ht {
		goto aK
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hu
	if hu != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aK:
	hv = b
	bc = e3
	hw = 1
	aJ = e4
	goto cK
ct:
	oJ = m.Env.PyObject_GetAttr(m, L, hF)
	a = m.M
	N = oJ
	goto cu
cD:
	e5 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	hK = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < hK {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = hK + 1
cQ:
	hL = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < hL {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(e5))) = hL + 1
cR:
	hM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hM {
		goto aL
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hN
	if hN != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aL:
	hO = b
	aL = e6
	hP = 1
	bd = e5
	goto cE
aM:
	s = m.Env.PyDict_New(m)
	a = m.M
	if s != 0 {
		goto cS
	}
	fd = 0
	dv = fd
	dw = 683
	dx = fd
	dy = e
	dz = fd
	goto j
cy:
	if w == 0 {
		goto cT
	}
	ik = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ik {
		Q = w
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ik + 1
	Q = w
aN:
	o4 = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[118])))
	o5 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	io = *(*int32)(unsafe.Add(a, uint32(o5)+72))
	if io == 0 {
		goto cU
	}
	o6 = m.T0[io].(func(*base.Module, int32, int32) int32)(m, Q, in)
	a = m.M
	R = o6
cV:
	if R != 0 {
		goto cW
	}
	dg = 0
	lJ = Q
	lK = 681
	lL = dg
	lM = d
	lN = dg
	lO = dg
	lP = dg
	goto bX
cz:
	h1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h1 == 0 {
		goto cX
	}
	oS = m.G13
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	oU = m.Env.PyErr_GivenExceptionMatches(m, h1, oT)
	a = m.M
	if oU == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cX:
	h2 = Fn4947(m, df)
	a = m.M
	if h2 == 0 {
		goto c
	}
	O = h2
	goto az
cA:
	oY = m.Env.PyObject_GetAttr(m, O, h3)
	a = m.M
	P = oY
	goto cB
cC:
	h5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < h5 {
		goto aO
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = h6
	if h6 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aO:
	oZ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	o0 = m.G27
	if oZ == o0 {
		goto cY
	}
	bQ = P
	be = 0
	ib = b + 4
	ic = -2147483648
cZ:
	id = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = id
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	ie = Fn4931(m, bQ, ib, ic)
	a = m.M
	if be == id {
		goto F
	}
	ig = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ig {
		goto F
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ih
	if ih != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
F:
	ii = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ii {
		goto aP
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ij
	if ij != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aP:
	if ie == 0 {
		goto c
	}
	e = ie
	goto aM
cY:
	e9 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(P)+12))
	h7 = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < h7 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(fa))) = h7 + 1
c0:
	h8 = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < h8 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(e9))) = h8 + 1
c1:
	h9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < h9 {
		goto aQ
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ia
	if ia != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aQ:
	bQ = e9
	be = fa
	ib = b
	ic = 1
	goto cZ
cT:
	il = m.Env.PyErr_Occurred(m)
	a = m.M
	if il == 0 {
		goto c2
	}
	o1 = m.G13
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	o3 = m.Env.PyErr_GivenExceptionMatches(m, il, o2)
	a = m.M
	if o3 == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c2:
	im = Fn4947(m, df)
	a = m.M
	if im == 0 {
		goto c
	}
	Q = im
	goto aN
cU:
	o7 = m.Env.PyObject_GetAttr(m, Q, in)
	a = m.M
	R = o7
	goto cV
cW:
	ip = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ip {
		goto aR
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = iq
	if iq != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aR:
	o8 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	o9 = m.G27
	if o8 == o9 {
		goto c3
	}
	bR = R
	bf = 0
	iv = b + 4
	iw = -2147483648
c4:
	ix = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ix
	*(*int32)(unsafe.Add(a, uint32(b))) = bf
	iy = Fn4931(m, bR, iv, iw)
	a = m.M
	if bf == ix {
		goto G
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < iz {
		goto G
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = iA
	if iA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
G:
	iB = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < iB {
		goto aS
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = iC
	if iC != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aS:
	if iy == 0 {
		goto c
	}
	e = iy
	goto aM
c3:
	fb = *(*int32)(unsafe.Add(a, uint32(R)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ir = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < ir {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(fc))) = ir + 1
c5:
	is = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < is {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(fb))) = is + 1
c6:
	it = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < it {
		goto aT
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iu
	if iu != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aT:
	bR = fb
	bf = fc
	iv = b
	iw = 1
	goto c4
cS:
	fe = 683
	iD = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[130])))
	pb = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[131])))
	pc = m.Env.PyDict_SetItem(m, s, pa, pb)
	a = m.M
	if pc < 0 {
		bo = s
		bp = fe
		bq = e
		br = d
		goto k
	}
	iE = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[132])))
	pe = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[133])))
	pf = m.Env.PyDict_SetItem(m, s, pd, pe)
	a = m.M
	if pf < 0 {
		bo = s
		bp = fe
		bq = e
		br = d
		goto k
	}
	bS = m.G1
	iF = 0
	pg = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[134])))
	ph = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[135])))
	pi = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[114])))
	pj = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[136])))
	f = Fn4932(m, bS+808288, iF, pg, c, ph, pi, pj)
	a = m.M
	if f == iF {
		bo = s
		bp = fe
		bq = e
		br = d
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = s
	bT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bT {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bT + 1
	if bT == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bT
	if bT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		iG = 0
		dv = iG
		dw = 700
		dx = f
		dy = e
		dz = iG
		goto j
	}
	iH = 0
	dh = 700
	iI = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[137])))
	pl = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[138])))
	pm = m.Env.PyDict_SetItem(m, o, pk, pl)
	a = m.M
	if pm < iH {
		dP = o
		dQ = dh
		dR = e
		dS = d
		dT = iH
		dU = f
		goto l
	}
	iJ = 0
	iK = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[139])))
	po = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[140])))
	pp = m.Env.PyDict_SetItem(m, o, pn, po)
	a = m.M
	if pp < iJ {
		dP = o
		dQ = dh
		dR = e
		dS = d
		dT = iJ
		dU = f
		goto l
	}
	iL = 0
	iM = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[132])))
	pr = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[141])))
	ps = m.Env.PyDict_SetItem(m, o, pq, pr)
	a = m.M
	if ps < iL {
		dP = o
		dQ = dh
		dR = e
		dS = d
		dT = iL
		dU = f
		goto l
	}
	iN = 0
	bU = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[142])))
	pu = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[135])))
	pv = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[114])))
	pw = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[143])))
	g = Fn4932(m, bU+808304, iN, pt, c, pu, pv, pw)
	a = m.M
	if g == 0 {
		mi = o
		mj = dh
		mk = e
		ml = d
		mm = iN
		mn = 0
		mo = f
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = o
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bV {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bV + 1
	if bV == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bV
	if bV != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	iO = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[114])))
	ff = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[117])))
	py = *(*int32)(unsafe.Add(a, uint32(ff)+12))
	bW = m.Env.X_PyDict_GetItem_KnownHash(m, px, ff, py)
	a = m.M
	if bW == 0 {
		goto c7
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < iP {
		S = bW
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = iP + 1
	S = bW
aU:
	pC = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[144])))
	pD = *(*int32)(unsafe.Add(a, uint32(S)+4))
	iT = *(*int32)(unsafe.Add(a, uint32(pD)+72))
	if iT == 0 {
		goto c8
	}
	pE = m.T0[iT].(func(*base.Module, int32, int32) int32)(m, S, iS)
	a = m.M
	q = pE
c9:
	if q != 0 {
		goto da
	}
	aN = 0
	au = S
	av = aN
	aw = 709
	ax = aN
	ay = e
	az = d
	aA = aN
	aB = aN
	aC = aN
	aD = g
	aE = f
	aF = aN
	aG = aN
	goto e
c7:
	iQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if iQ == 0 {
		goto db
	}
	pz = m.G13
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	pB = m.Env.PyErr_GivenExceptionMatches(m, iQ, pA)
	a = m.M
	if pB == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
db:
	iR = Fn4947(m, ff)
	a = m.M
	if iR == 0 {
		goto ab
	}
	S = iR
	goto aU
c8:
	pF = m.Env.PyObject_GetAttr(m, S, iS)
	a = m.M
	q = pF
	goto c9
da:
	iU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iU {
		goto aV
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iV
	if iV != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aV:
	iW = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[114])))
	fg = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[117])))
	pH = *(*int32)(unsafe.Add(a, uint32(fg)+12))
	bX = m.Env.X_PyDict_GetItem_KnownHash(m, pG, fg, pH)
	a = m.M
	if bX == 0 {
		goto dc
	}
	iX = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iX {
		T = bX
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = iX + 1
	T = bX
aW:
	pL = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[145])))
	pM = *(*int32)(unsafe.Add(a, uint32(T)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(pM)+72))
	if i1 == 0 {
		goto dd
	}
	pN = m.T0[i1].(func(*base.Module, int32, int32) int32)(m, T, i0)
	a = m.M
	U = pN
de:
	i2 = 710
	if U != 0 {
		goto df
	}
	lB = i2
	lC = 0
	lD = T
	goto ac
dc:
	iY = m.Env.PyErr_Occurred(m)
	a = m.M
	if iY == 0 {
		goto dg
	}
	pI = m.G13
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	pK = m.Env.PyErr_GivenExceptionMatches(m, iY, pJ)
	a = m.M
	if pK == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dg:
	iZ = Fn4947(m, fg)
	a = m.M
	if iZ == 0 {
		goto ae
	}
	T = iZ
	goto aW
dd:
	pO = m.Env.PyObject_GetAttr(m, T, i0)
	a = m.M
	U = pO
	goto de
df:
	i3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < i3 {
		goto aX
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = i4
	if i4 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aX:
	pP = *(*int32)(unsafe.Add(a, uint32(U)+4))
	pQ = m.G27
	if pP == pQ {
		goto dh
	}
	bY = U
	i9 = b + 4
	bg = 0
	ja = -2147483646
di:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = bg
	aa = Fn4931(m, bY, i9, ja)
	a = m.M
	if bg == 0 {
		goto J
	}
	jb = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < jb {
		goto J
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = jc
	if jc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
J:
	jd = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < jd {
		goto aY
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = je
	if je != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aY:
	if aa == 0 {
		lz = i2
		goto ad
	}
	fj = 0
	jf = 711
	pR = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[117])))
	ab = Fn4925(m, pS)
	a = m.M
	if ab == fj {
		ly = fj
		goto af
	}
	pT = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[146])))
	pU = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(pU)+72))
	if jh == 0 {
		goto dj
	}
	pV = m.T0[jh].(func(*base.Module, int32, int32) int32)(m, ab, jg)
	a = m.M
	V = pV
dk:
	if V != 0 {
		goto dl
	}
	di = 0
	au = aa
	av = fj
	aw = jf
	ax = q
	ay = e
	az = d
	aA = di
	aB = di
	aC = di
	aD = g
	aE = f
	aF = di
	aG = ab
	goto e
dh:
	fh = *(*int32)(unsafe.Add(a, uint32(U)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(U)+12))
	i5 = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < i5 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = i5 + 1
dm:
	i6 = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < i6 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(fh))) = i6 + 1
dn:
	i7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < i7 {
		goto aZ
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = i8
	if i8 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aZ:
	bY = fh
	i9 = b
	bg = fi
	ja = 3
	goto di
dj:
	pW = m.Env.PyObject_GetAttr(m, ab, jg)
	a = m.M
	V = pW
	goto dk
dl:
	ji = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ji {
		goto a0
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jj
	if jj != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a0:
	pX = *(*int32)(unsafe.Add(a, uint32(V)+4))
	pY = m.G27
	if pX == pY {
		goto do
	}
	bZ = V
	fm = 0
	jo = b + 4
	jp = -2147483647
dp:
	*(*int32)(unsafe.Add(a, uint32(b))) = fm
	pZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = pZ
	bh = Fn4931(m, bZ, jo, jp)
	a = m.M
	Fn4894(m, fm)
	a = m.M
	jq = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < jq {
		goto a1
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = jr
	if jr != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
a1:
	if bh != 0 {
		goto dq
	}
	ly = 0
	goto af
do:
	fk = *(*int32)(unsafe.Add(a, uint32(V)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(V)+12))
	jk = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < jk {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = jk + 1
dr:
	jl = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < jl {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = jl + 1
ds:
	jm = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jm {
		goto a2
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jn
	if jn != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a2:
	bZ = fk
	fm = fl
	jo = b
	jp = 2
	goto dp
dq:
	p0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	p1 = m.G27
	if p0 == p1 {
		goto dt
	}
	dj = 0
	jw = b + 4
	bi = q
	jx = -2147483648
du:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(b))) = dj
	p2 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[147])))
	if aO == 0 {
		jH = dj
		jI = aa
		jJ = bi
		jK = bh
		goto dv
	}
	jy = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jy {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = jy + 1
dw:
	h = m.Env.PyObject_Vectorcall(m, bi, jw, jx, aO)
	a = m.M
	Fn4894(m, dj)
	a = m.M
	jz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < jz {
		goto a3
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = jA
	if jA != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a3:
	jB = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < jB {
		goto a4
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = jC
	if jC != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
a4:
	jD = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jD {
		goto a5
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jE
	if jE != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a5:
	jF = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < jF {
		goto a6
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = jG
	if jG != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
a6:
	if h != 0 {
		goto dx
	}
	dk = 0
	jH = dk
	jI = dk
	jJ = dk
	jK = dk
dv:
	fp = 0
	dA = jH
	dB = jI
	dC = fp
	dD = 709
	dE = jJ
	dF = e
	dG = d
	dH = fp
	dI = jK
	dJ = fp
	dK = g
	dL = f
	goto A
dt:
	fn = *(*int32)(unsafe.Add(a, uint32(q)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(q)+12))
	js = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < js {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = js + 1
dy:
	jt = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < jt {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = jt + 1
dz:
	ju = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ju {
		goto a7
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jv
	if jv != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a7:
	dj = fo
	jw = b
	bi = fn
	jx = 1
	goto du
dx:
	p3 = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[117])))
	ac = Fn4925(m, p4)
	a = m.M
	if ac == 0 {
		lE = 714
		lF = h
		goto aa
	}
	p5 = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[148])))
	p6 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(p6)+72))
	if jM == 0 {
		goto dA
	}
	p7 = m.T0[jM].(func(*base.Module, int32, int32) int32)(m, ac, jL)
	a = m.M
	i = p7
dB:
	if i != 0 {
		goto dC
	}
	jN = 0
	eF = jN
	eG = 714
	eH = e
	eI = d
	eJ = ac
	eK = h
	eL = g
	eM = f
	eN = jN
	goto bI
dA:
	p8 = m.Env.PyObject_GetAttr(m, ac, jL)
	a = m.M
	i = p8
	goto dB
dC:
	jO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jO {
		goto a8
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = jP
	if jP != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a8:
	p9 = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[117])))
	ad = Fn4925(m, qa)
	a = m.M
	if ad != 0 {
		goto dD
	}
	kD = 715
	kE = 0
dE:
	kF = 0
	ev = kF
	ew = kD
	ex = e
	ey = d
	ez = kE
	eA = i
	eB = h
	eC = g
	eD = f
	eE = kF
	goto bH
dF:
	qH = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[149])))
	qI = *(*int32)(unsafe.Add(a, uint32(af)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(qI)+72))
	if kH == 0 {
		goto dG
	}
	qJ = m.T0[kH].(func(*base.Module, int32, int32) int32)(m, af, kG)
	a = m.M
	Y = qJ
dH:
	if Y != 0 {
		goto dI
	}
	kI = 0
	ek = kI
	el = 724
	em = e
	en = d
	eo = p
	ep = i
	eq = h
	er = g
	es = f
	et = kI
	eu = af
	goto bG
dD:
	qb = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[150])))
	qc = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	jR = *(*int32)(unsafe.Add(a, uint32(qc)+72))
	if jR == 0 {
		goto dJ
	}
	qd = m.T0[jR].(func(*base.Module, int32, int32) int32)(m, ad, jQ)
	a = m.M
	l = qd
dK:
	if l != 0 {
		goto dL
	}
	jS = 0
	j8 = ad
	j9 = jS
	ka = 715
	kb = jS
dM:
	mp = j8
	mq = j9
	mr = ka
	ms = 0
	mt = e
	mu = d
	mv = i
	mw = h
	mx = g
	my = f
	mz = kb
	goto bE
dJ:
	qe = m.Env.PyObject_GetAttr(m, ad, jQ)
	a = m.M
	l = qe
	goto dK
dN:
	kc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < kc {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = kc + 1
dO:
	kd = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(kd)+4)) = fu
	*(*int32)(unsafe.Add(a, uint32(kd))) = h
	aP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fv = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	qn = m.G26
	if fv != qn {
		goto dP
	}
	ke = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ke {
		bj = aP
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ke + 1
	qo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b1 = qo
K:
	if b1 != 0 {
		bj = b1
		goto a9
	}
	b2 = 0
	ag = b2
	ah = l
	ai = X
	aj = 721
	ak = b2
	al = e
	am = d
	an = b2
	ao = i
	ap = h
	aq = g
	ar = f
	as = b2
	at = b2
	goto d
dL:
	jT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jT {
		goto ba
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jU
	if jU != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ba:
	jV = 718
	fq = 0
	qf = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[117])))
	ae = Fn4925(m, qg)
	a = m.M
	if ae == fq {
		lw = fq
		goto ag
	}
	qh = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[145])))
	qi = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	jX = *(*int32)(unsafe.Add(a, uint32(qi)+72))
	if jX == 0 {
		goto dQ
	}
	qj = m.T0[jX].(func(*base.Module, int32, int32) int32)(m, ae, jW)
	a = m.M
	W = qj
dR:
	if W != 0 {
		goto dS
	}
	dl = 0
	ag = fq
	ah = l
	ai = dl
	aj = jV
	ak = dl
	al = e
	am = d
	an = dl
	ao = i
	ap = h
	aq = g
	ar = f
	as = ae
	at = dl
	goto d
dQ:
	qk = m.Env.PyObject_GetAttr(m, ae, jW)
	a = m.M
	W = qk
	goto dR
dS:
	jY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jY {
		goto bb
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jZ
	if jZ != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bb:
	ql = *(*int32)(unsafe.Add(a, uint32(W)+4))
	qm = m.G27
	if ql == qm {
		goto dT
	}
	j4 = b + 4
	ft = 0
	b0 = W
	j5 = -2147483646
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = ft
	fu = Fn4931(m, b0, j4, j5)
	a = m.M
	Fn4894(m, ft)
	a = m.M
	j6 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < j6 {
		goto bc
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = j7
	if j7 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bc:
	dm = 0
	if fu == dm {
		lw = dm
		goto ag
	}
	X = m.Env.PyList_New(m, int32(2))
	a = m.M
	if X != 0 {
		goto dN
	}
	j8 = fu
	j9 = dm
	ka = 716
	kb = l
	goto dM
dT:
	fr = *(*int32)(unsafe.Add(a, uint32(W)+8))
	fs = *(*int32)(unsafe.Add(a, uint32(W)+12))
	j0 = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < j0 {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(fs))) = j0 + 1
dV:
	j1 = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < j1 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(fr))) = j1 + 1
dW:
	j2 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < j2 {
		goto bd
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = j3
	if j3 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bd:
	j4 = b
	ft = fs
	b0 = fr
	j5 = 3
	goto dU
a9:
	qA = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[151])))
	bk = m.Env.PyUnicode_Concat(m, qB, bj)
	a = m.M
	if bk != 0 {
		goto dX
	}
	kf = 0
	bt = bj
	dW = dm
	dX = X
	dY = 721
	dZ = kf
	d0 = e
	d1 = d
	d2 = kf
	d3 = i
	d4 = h
	d5 = g
	d6 = f
	d7 = l
	goto m
dP:
	qp = m.G24
	if fv == qp {
		qq = m.G24
		qr = *(*int32)(unsafe.Add(a, uint32(qq)+44))
		qs = m.T0[qr].(func(*base.Module, int32) int32)(m, aP)
		a = m.M
		b1 = qs
		goto K
	}
	qt = m.G25
	if fv == qt {
		qu = m.G25
		qv = *(*int32)(unsafe.Add(a, uint32(qu)+44))
		qw = m.T0[qv].(func(*base.Module, int32) int32)(m, aP)
		a = m.M
		b1 = qw
		goto K
	}
	qx = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[152])))
	qz = m.Env.PyObject_Format(m, aP, qy)
	a = m.M
	b1 = qz
	goto K
dX:
	kg = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < kg {
		goto be
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = kh
	if kh != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
be:
	qC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	qD = m.G27
	if qC == qD {
		goto dY
	}
	dn = 0
	bl = l
	km = -2147483647
	kn = b | 4
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(b))) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bk
	ko = m.G1
	qE = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = qE
	aQ = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[154])))
	if aQ == 0 {
		ky = dn
		kz = bl
		kA = X
		kB = bk
		goto d0
	}
	kp = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < kp {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = kp + 1
d1:
	p = m.Env.PyObject_Vectorcall(m, bl, kn, km, aQ)
	a = m.M
	Fn4894(m, dn)
	a = m.M
	kq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < kq {
		goto bf
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = kr
	if kr != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bf:
	ks = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ks {
		goto bg
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = kt
	if kt != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bg:
	ku = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ku {
		goto bh
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = kv
	if kv != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bh:
	kw = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < kw {
		goto bi
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = kx
	if kx != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bi:
	if p != 0 {
		goto d2
	}
	do = 0
	ky = do
	kz = do
	kA = do
	kB = do
d0:
	kC = 0
	b7 = ky
	b8 = kz
	b9 = kA
	ca = 715
	cb = kC
	cc = e
	cd = d
	ce = kC
	cf = i
	cg = h
	ch = g
	ci = f
	cj = kB
	goto n
dY:
	fw = *(*int32)(unsafe.Add(a, uint32(l)+8))
	fx = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ki = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < ki {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(fx))) = ki + 1
d3:
	kj = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < kj {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = kj + 1
d4:
	kk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kk {
		goto bj
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = kl
	if kl != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bj:
	dn = fx
	bl = fw
	km = 2
	kn = b
	goto dZ
d2:
	qF = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[117])))
	af = Fn4925(m, qG)
	a = m.M
	if af != 0 {
		goto dF
	}
	kD = 724
	kE = p
	goto dE
dG:
	qK = m.Env.PyObject_GetAttr(m, af, kG)
	a = m.M
	Y = qK
	goto dH
dI:
	kJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < kJ {
		goto bk
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = kK
	if kK != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bk:
	qL = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	qM = m.G27
	if qL == qM {
		goto d5
	}
	dp = 0
	kP = b | 4
	bm = Y
	kQ = -2147483647
d6:
	qN = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = qN
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = dp
	kR = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = qO
	aR = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[156])))
	if aR == 0 {
		kY = dp
		kZ = bm
		goto d7
	}
	kS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < kS {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = kS + 1
d8:
	y = m.Env.PyObject_Vectorcall(m, bm, kP, kQ, aR)
	a = m.M
	Fn4894(m, dp)
	a = m.M
	kT = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < kT {
		goto bl
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = kU
	if kU != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bl:
	kV = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < kV {
		goto bm
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = kW
	if kW != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bm:
	if y != 0 {
		goto d9
	}
	kX = 0
	kY = kX
	kZ = kX
d7:
	k0 = 0
	dA = kY
	dB = k0
	dC = kZ
	dD = 724
	dE = k0
	dF = e
	dG = d
	dH = p
	dI = i
	dJ = h
	dK = g
	dL = f
	goto A
d5:
	fy = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	kL = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < kL {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(fz))) = kL + 1
ea:
	kM = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < kM {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(fy))) = kM + 1
eb:
	kN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < kN {
		goto bn
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = kO
	if kO != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bn:
	dp = fz
	kP = b
	bm = fy
	kQ = 2
	goto d6
d9:
	fA = 725
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		fB = 0
		l3 = fB
		l4 = y
		l5 = fA
		l6 = fB
		l7 = e
		l8 = d
		l9 = p
		ma = i
		mb = h
		mc = g
		md = f
		me = fB
		goto bZ
	}
	dq = 0
	b3 = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[157])))
	qQ = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[135])))
	qR = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[114])))
	qS = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[158])))
	fC = Fn4932(m, b3+808320, dq, qP, dq, qQ, qR, qS)
	a = m.M
	if fC == 0 {
		fD = 0
		ag = dq
		ah = y
		ai = z
		aj = fA
		ak = fD
		al = e
		am = d
		an = p
		ao = i
		ap = h
		aq = g
		ar = f
		as = fD
		at = fD
		goto d
	}
	aS = m.Env.PyList_New(m, int32(1))
	a = m.M
	if aS == 0 {
		k1 = 0
		ag = dq
		ah = y
		ai = z
		aj = fA
		ak = k1
		al = e
		am = d
		an = p
		ao = i
		ap = h
		aq = g
		ar = f
		as = k1
		at = fC
		goto d
	}
	qT = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	*(*int32)(unsafe.Add(a, uint32(qT))) = fC
	k2 = 0
	qU = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[159])))
	qW = m.Env.PyDict_SetItem(m, z, qV, aS)
	a = m.M
	if !(k2 <= qW) {
		bt = aS
		dW = k2
		dX = z
		dY = 725
		dZ = 0
		d0 = e
		d1 = d
		d2 = p
		d3 = i
		d4 = h
		d5 = g
		d6 = f
		d7 = y
		goto m
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < k3 {
		goto bo
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = k4
	if k4 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bo:
	qX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	qY = m.G27
	if qX == qY {
		goto ec
	}
	k9 = b | 4
	la = -2147483648
	dr = 0
	bn = i
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = dr
	qZ = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[160])))
	if aT == 0 {
		lm = y
		ln = z
		lo = dr
		lp = p
		lq = bn
		goto ee
	}
	lb = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < lb {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = lb + 1
ef:
	ds = m.Env.PyObject_Vectorcall(m, bn, k9, la, aT)
	a = m.M
	Fn4894(m, dr)
	a = m.M
	lc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < lc {
		goto bp
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ld
	if ld != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bp:
	le = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < le {
		goto bq
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = lf
	if lf != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bq:
	lg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < lg {
		goto br
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = lh
	if lh != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
br:
	li = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < li {
		goto bs
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = lj
	if lj != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bs:
	lk = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < lk {
		goto bt
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ll
	if ll != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bt:
	if ds != 0 {
		goto eg
	}
	b4 = 0
	lm = b4
	ln = b4
	lo = b4
	lp = b4
	lq = b4
ee:
	lr = 0
	b7 = lr
	b8 = lm
	b9 = ln
	ca = 714
	cb = lo
	cc = e
	cd = d
	ce = lp
	cf = lq
	cg = h
	ch = g
	ci = f
	cj = lr
	goto n
ec:
	fE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	k5 = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < k5 {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(fF))) = k5 + 1
eh:
	k6 = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < k6 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = k6 + 1
ei:
	k7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < k7 {
		goto bu
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = k8
	if k8 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bu:
	k9 = b
	la = 1
	dr = fF
	bn = fE
	goto ed
eg:
	ls = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < ls {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = ls + 1
	goto ah
b0:
	lv = lt + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = lv
	bs = 0
	if lv != 0 {
		c0 = bs
		c1 = bs
		eO = bp
		c2 = bq
		c3 = br
		c4 = bs
		goto u
	}
	mT = bo
	mU = bp
	mV = bq
	mW = br
	mX = bs
	mY = bs
	mZ = bs
	goto bJ
bK:
	nb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < nb {
		bH = A
		aH = c
		goto f
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = nc
	if nc != 0 {
		bH = A
		aH = c
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	bH = A
	aH = c
	goto f
}
func Fn5372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dC, jq, b, dD, be, dE, cr, dF, cs, dG, ct, dH, jr, js, cu, dI int32
	var cv, dJ, cw, dK, bf, jt, ju, jv, jw, jx, dL, dM, cx, cy, jy, cz int32
	var cA, aw, ax, jz, jA, jB, jC, dN, ao, i, w, n, dO, jD, jE, jF int32
	var jG, dP, dQ, dR, aM, dS, dT, jH, cB, jI, aN, dU, dV, jJ, jK, jL int32
	var dW, y, jM, jN, bg, cC, dX, dY, dZ, d0, d1, aO, d2, d3, e, bh int32
	var d4, d5, cD, d6, d7, d8, d9, ea, jO, jP, eb, jQ, jR, jS, l, jT int32
	var aP, jU, jV, cE, jW, jX, jY, ec, z, ed, jZ, j0, j1, j2, j3, cF int32
	var ee, ef, eg, j4, aQ, eh, ei, ej, j5, j6, ek, j7, j8, j9, ay, el int32
	var ka, kb, em, az, en, eo, ep, kc, kd, ke, eq, er, es, cG, kf, kg int32
	var et, kh, eu, ki, ev, kj, kk, o, ew, ex, ey, kl, km, ez, bi, eA int32
	var cH, eB, eC, eD, eE, eF, d, c, eG, eH, kn, cI, ko, aR, eI, eJ int32
	var kp, kq, kr, eK, r, ks, eL, kt, eM, ku, kv, bj, cJ, cK, kw, eN int32
	var kx, eO, ky, kz, A, kA, eP, kB, eQ, kC, kD, bk, aS, eR, eS, kE int32
	var kF, bl, cL, eT, eU, eV, eW, aT, eX, eY, eZ, j, bm, e0, e1, cM int32
	var e2, e3, cN, e4, e5, e6, e7, e8, e9, kG, kH, fa, fb, bn, fc, kI int32
	var fd, cO, fe, ff, aU, kJ, kK, kL, kM, cP, fg, fh, fi, kN, kO, kP int32
	var bo, fj, cQ, fk, fl, cR, fm, aV, aW, fn, fo, p, fp, fq, kQ, cS int32
	var bp, cT, fr, kR, kS, fs, ft, f, g, fu, kT, fv, kU, fw, kV, kW int32
	var B, kX, fx, kY, fy, kZ, k0, ap, fz, fA, fB, k1, cU, k2, aX, fC int32
	var fD, k3, k4, k5, fE, aA, fF, fG, fH, fI, k6, fJ, k7, fK, k8, k9 int32
	var C, la, fL, lb, fM, lc, ld, bq, fN, fO, br, bs, le, lf, U, lg int32
	var fP, lh, fQ, li, lj, x, fR, fS, lk, fT, ll, fU, lm, ln, V, lo int32
	var fV, lp, fW, lq, lr, D, ls, fX, lt, fY, lu, lv, aq, fZ, f0, lw int32
	var lx, bt, cV, f1, f2, f3, f4, aY, bu, f5, f6, ly, W, f7, f8, f9 int32
	var ga, gb, gc, gd, ge, gf, gg, gh, bv, lz, cW, lA, lB, lC, gi, h int32
	var gj, gk, lD, cX, lE, aZ, cY, gl, gm, lF, lG, lH, gn, bw, lI, bx int32
	var a0, gp, gq, gr, gs, gt, lJ, lK, gu, cZ, gv, gw, k, lL, gx, lM int32
	var gy, lN, lO, E, c0, c1, lP, gz, lQ, gA, lR, lS, ar, gB, gC, c2 int32
	var lT, lU, gD, gE, gF, F, gG, lV, lW, X, a1, lX, gH, lY, gI, lZ int32
	var l4, q, gJ, gK, l5, gL, l6, gM, l7, l8, by, l9, gN, ma, gO, mb int32
	var mc, G, gP, md, gQ, me, gR, mf, mg, as, gS, gT, mh, mi, bz, c3 int32
	var gU, gV, gW, gX, gY, gZ, aB, g0, mj, at, g1, mk, ml, c4, g2, g3 int32
	var g4, g5, g6, g7, g8, g9, a2, ha, hb, mm, mn, mo, hc, hd, mp, mq int32
	var mr, he, ms, hf, mt, mu, H, bA, mv, hg, mw, hh, mx, my, au, hi int32
	var hj, c5, mz, mA, hk, hl, hm, hn, ho, hp, hq, bB, mB, mC, aC, c6 int32
	var mD, mE, Y, mF, hr, mG, hs, mH, mI, s, ht, hu, mJ, hv, mK, hw int32
	var mL, mM, Z, mN, hx, mO, hy, mP, mQ, I, mR, hz, mS, hA, mT, mU int32
	var bC, hB, hC, mV, mW, bD, c7, hD, hE, hF, hG, aD, hH, hI, hJ, mX int32
	var a3, hK, aE, mY, hL, hM, c8, hN, hO, c9, hP, hQ, hR, hS, hT, hU int32
	var hV, hW, hX, hY, hZ, mZ, m0, m1, h0, h1, aa, a4, a5, a6, a7, a8 int32
	var h2, da, db, dc, h3, J, K, h4, h5, dd, de, df, dg, dh, di, bE int32
	var m2, bF, m3, m4, m5, m6, m7, h6, av, h7, h8, m8, m9, ab, na, h9 int32
	var nb, ia, nc, nd, L, ib, ic, ne, nf, dj, dk, id, ie, ig, ih, a9 int32
	var ii, dl, ij, ba, ik, il, bb, im, in, io, aF, bG, ip, iq, ng, nh int32
	var ni, nj, nk, nl, aG, ir, nm, nn, no, is, it, dm, iu, iv, iw, ix int32
	var dn, iy, np, iz, iA, nq, nr, ns, do, dp, bH, bI, bJ, aH, aI, aJ int32
	var aK, aL, iB, iC, bK, iD, iE, iF, iG, iH, iI, iJ, bL, bM, bN, bO int32
	var bP, bQ, bR, dq, dr, bS, iK, ac, ad, ae, af, ds, bT, bU, bV, bW int32
	var bX, bY, bZ, dt, du, dv, dw, dx, dy, dz, dA, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, iL, N, O, t, P, Q, R, S, u, ag, T, v int32
	var b9, iM, iN, iO, iP, ca, iQ, iR, iS, iT, cb, iU, iV, iW, iX, iY int32
	var dB, cc, cd, ce, cf, cg, ch, ci, cj, iZ, i0, ah, ai, aj, ak, al int32
	var am, an, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, ck, jd int32
	var je, cl, jf, jg, cm, jh, ji, bc, cn, nt, nu, nv, co, jj, jk, cp int32
	var jl, jm, cq, jn, jo, jp, bd int32
	var nw, nx int64
	_, _, _, _, _ = jv, kM, kP, ns, nv
	dC = 0
	jq = m.G0
	b = jq - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	dD = m.G1
	nw = *(*int64)(unsafe.Add(a, uint32(dD)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(dD)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nx
	if l3 == dC {
		goto T
	}
	be = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if be < 0 {
		goto g
	}
	if be == 0 {
		goto T
	}
	dE = l1 + l2<<2
	switch l2 {
	case 0:
		goto bn
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto bo
	default:
	}
bp:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bf + 18145
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bf + 27185
	jt = m.G10
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	jv = m.Env.PyErr_Format(m, ju, bf+122245, b+48)
	a = m.M
h:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cp == 0 {
		goto s
	}
	jl = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jl {
		goto s
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = jm
	if jm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
s:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cq == 0 {
		goto t
	}
	jn = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jn {
		goto t
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = jo
	if jo != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
t:
	jp = m.G1
	Fn4944(m, jp+18094, 2550, jp+3579)
	a = m.M
	bd = 0
i:
	m.G0 = b + 208
	return bd
g:
	co = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if co == 0 {
		goto h
	}
	jj = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < jj {
		goto h
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = jk
	if jk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	cn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cn + 18145
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cn + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cn + 27185
	nt = m.G10
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	nv = m.Env.PyErr_Format(m, nu, cn+122245, b+80)
	a = m.M
	goto g
bq:
	bc = ax + 2
	goto e
br:
	bc = ax + 3
	goto e
bs:
	bc = l2 + cy
	goto e
j:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+120))
	i = *(*int32)(unsafe.Add(a, uint32(b)+112))
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = n
	dO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dO {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = dO + 1
bt:
	jD = m.G22
	if ao == jD {
		goto W
	}
	jE = m.G21
	if ao == jE {
		goto W
	}
	jF = m.G5
	if ao != jF {
		goto bu
	}
W:
	jG = m.G22
	dR = base.B2i32(ao == jG)
bv:
	if dR != 0 {
		goto bw
	}
	aM = 0
	aa = w
	a4 = aM
	a5 = aM
	a6 = aM
	a7 = aM
	a8 = aM
k:
	h2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < h2 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = h2 + 1
bx:
	ah = aa
	ai = a4
	aj = aa
	ak = a8
	al = a5
	am = a6
	an = a7
l:
	if al == 0 {
		goto u
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < i1 {
		goto u
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = i2
	if i2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
u:
	if ak == 0 {
		goto v
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < i3 {
		goto v
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = i4
	if i4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
v:
	if an == 0 {
		goto w
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < i5 {
		goto w
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = i6
	if i6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
w:
	if am == 0 {
		goto x
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < i7 {
		goto x
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = i8
	if i8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
x:
	if ai == 0 {
		goto X
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < i9 {
		goto X
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ja
	if ja != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
by:
	if ah == 0 {
		goto y
	}
X:
	jb = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jb {
		goto y
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jc
	if jc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
y:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ck == 0 {
		goto z
	}
	jd = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jd {
		goto z
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = je
	if je != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
z:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cl == 0 {
		goto A
	}
	jf = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < jf {
		goto A
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = jg
	if jg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
A:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cm == 0 {
		bd = aj
		goto i
	}
	jh = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < jh {
		bd = aj
		goto i
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = ji
	if ji != 0 {
		bd = aj
		goto i
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	bd = aj
	goto i
Y:
	dL = 3
	dM = l2 & dL
	if dM == dL {
		cA = l2
		goto bz
	}
	cx = b + 112 + l2<<2
	cy = 0
bA:
	jy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if jy == 0 {
		goto bs
	}
	cz = cy + 1
	if dM^cz != 3 {
		cx = cx + 4
		cy = cz
		goto bA
	}
	cA = l2 + cz
bz:
	if uint32(l2) < 3 {
		goto j
	}
	aw = b + 112 + cA<<2
	ax = cA
bB:
	jz = *(*int32)(unsafe.Add(a, uint32(aw)))
	if jz == 0 {
		bc = ax
		goto e
	}
	jA = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	if jA != 0 {
		goto bC
	}
	bc = ax + 1
	goto e
bn:
	jw = m.G1
	jx = Fn5146(m, l3, dE, b+128, b+112, l2, be, jw+18145)
	a = m.M
	if jx < 0 {
		goto g
	}
	goto Y
T:
	if l2 != 3 {
		goto bp
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l1)))
	dI = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < dI {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = dI + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < dJ {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = dJ + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < dK {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = dK + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cw
	goto j
U:
	ct = *(*int32)(unsafe.Add(a, uint32(l1)))
	dH = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < dH {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = dH + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ct
	jr = m.G1
	js = Fn5146(m, l3, dE, b+128, b+112, l2, be, jr+18145)
	a = m.M
	if js < 0 {
		goto g
	}
	if 2 < uint32(l2) {
		goto j
	}
	goto Y
V:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < dG {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = dG + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cs
	goto U
bo:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < dF {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = dF + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cr
	goto V
bC:
	jB = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	if jB == 0 {
		goto bq
	}
	jC = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	if jC == 0 {
		goto br
	}
	dN = ax + 4
	if dN != 3 {
		aw = aw + 16
		ax = dN
		goto bB
	}
	goto j
Z:
	iZ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < iZ {
		ah = cc
		ai = cd
		aj = ce
		ak = cf
		al = cg
		am = ch
		an = cj
		goto l
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = i0
	if i0 != 0 {
		ah = cc
		ai = cd
		aj = ce
		ak = cf
		al = cg
		am = ch
		an = cj
		goto l
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	ah = cc
	ai = cd
	aj = ce
	ak = cf
	al = cg
	am = ch
	an = cj
	goto l
b:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if b9 == 0 {
		goto B
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < iM {
		goto B
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = iN
	if iN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
B:
	if t == 0 {
		goto C
	}
	iO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iO {
		goto C
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iP
	if iP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ca == 0 {
		goto D
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < iQ {
		goto D
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = iR
	if iR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
D:
	if v == 0 {
		goto E
	}
	iS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iS {
		goto E
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iT
	if iT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cb == 0 {
		goto F
	}
	iU = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < iU {
		goto F
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = iV
	if iV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
F:
	if u == 0 {
		goto G
	}
	iW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iW {
		goto G
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iX
	if iX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	iY = m.G1
	Fn4944(m, iY+18094, ag, iY+3579)
	a = m.M
	dB = 0
	if S == dB {
		ah = N
		ai = O
		aj = dB
		ak = P
		al = Q
		am = R
		an = T
		goto l
	}
	cc = N
	cd = O
	ce = dB
	cf = P
	cg = Q
	ch = R
	ci = S
	cj = T
	goto Z
m:
	iL = 0
	N = b0
	O = b1
	t = b2
	P = b3
	Q = b4
	R = b5
	S = b6
	u = iL
	ag = b7
	T = b8
	v = iL
	goto b
H:
	b0 = dt
	b1 = du
	b2 = 0
	b3 = dv
	b4 = dw
	b5 = dx
	b6 = dy
	b7 = dz
	b8 = dA
	goto m
n:
	dt = bT
	du = 0
	dv = bU
	dw = bV
	dx = bW
	dy = bX
	dz = bY
	dA = bZ
	goto H
c:
	ds = 0
	bT = ac
	bU = ds
	bV = ad
	bW = ds
	bX = ae
	bY = af
	bZ = ds
	goto n
bu:
	dP = 0
	dQ = m.Env.PyObject_IsTrue(m, ao)
	a = m.M
	if dP <= dQ {
		dR = dQ
		goto bv
	}
	ac = w
	ad = 0
	ae = dP
	af = 2556
	goto c
aa:
	iK = 0
	ac = w
	ad = iK
	ae = iK
	af = 2557
	goto c
I:
	bS = 0
	bT = dq
	bU = bS
	bV = bS
	bW = cD
	bX = bS
	bY = dr
	bZ = bS
	goto n
o:
	bT = bL
	bU = bR
	bV = bM
	bW = bN
	bX = bO
	bY = bP
	bZ = bQ
	goto n
ab:
	iI = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < iI {
		goto ac
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = iJ
	if iJ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ac:
	bL = iC
	bM = iD
	bN = cD
	bO = iE
	bP = iF
	bQ = iG
	bR = iH
	goto o
d:
	iB = 0
	iC = aH
	bK = aI
	iD = aJ
	iE = aK
	iF = aL
	iG = iB
	iH = iB
	goto ab
ad:
	bJ = 0
	cc = e
	cd = bJ
	ce = e
	cf = bJ
	cg = 0
	ch = bJ
	ci = ay
	cj = bJ
	goto Z
ae:
	ac = d
	ad = c
	ae = 0
	af = 2567
	goto c
af:
	bI = 0
	b0 = d
	b1 = bI
	b2 = r
	b3 = bI
	b4 = c
	b5 = bI
	b6 = cK
	b7 = cJ
	b8 = bI
	goto m
J:
	bH = 0
	b0 = d
	b1 = bH
	b2 = bp
	b3 = bH
	b4 = c
	b5 = bH
	b6 = do
	b7 = dp
	b8 = bH
	goto m
ag:
	iw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iw {
		goto ah
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ix
	if ix != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ah:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dn
	iy = 2567
	np = Fn5162(m)
	a = m.M
	if np != 0 {
		do = dn
		dp = iy
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iv
	iz = m.G1
	if bp != 0 {
		goto bJ
	}
	iA = 27185
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iz + iA
	nq = m.G17
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	ns = m.Env.PyErr_Format(m, nr, iz+52540, b+32)
	a = m.M
	do = dn
	dp = iy
	goto J
K:
	iu = 0
	bT = d
	bU = g
	bV = c
	bW = iu
	bX = iu
	bY = dm
	bZ = f
	goto n
L:
	dm = 2569
	goto K
ai:
	iC = d
	bK = is
	iD = c
	iE = 0
	iF = it
	iG = f
	iH = g
	goto ab
M:
	Fn4894(m, di)
	a = m.M
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn4894(m, m2)
	a = m.M
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bF
	Fn4894(m, dg)
	a = m.M
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn4894(m, m3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bF
	Fn4894(m, dh)
	a = m.M
	m4 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn4894(m, m4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bF
	m5 = m.G11
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m7 = Fn5256(m, br, m6)
	a = m.M
	if m7 == bF {
		ir = bE
		goto bL
	}
	h6 = m.G1
	Fn4944(m, h6+18094, bE, h6+3579)
	a = m.M
	Fn5254(m, br, b+196, b+200, b+204)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+200))
	h7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < h7 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = h7 + 1
bM:
	h8 = 0
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[163])))
	ab = Fn4925(m, m9)
	a = m.M
	if ab == h8 {
		aF = h8
		goto f
	}
	na = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[164])))
	nb = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(nb)+72))
	if ia == 0 {
		goto bN
	}
	nc = m.T0[ia].(func(*base.Module, int32, int32) int32)(m, ab, h9)
	a = m.M
	L = nc
bO:
	if L != 0 {
		goto bP
	}
	aF = ab
f:
	bG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	Fn4894(m, aF)
	a = m.M
	Fn5257(m, bG, b+168, b+164, b+160)
	a = m.M
	Fn5254(m, bG, b+180, b+176, b+172)
	a = m.M
	ip = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ip {
		goto aj
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = iq
	if iq != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aj:
	ng = *(*int32)(unsafe.Add(a, uint32(b)+168))
	nh = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ni = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn5258(m, bG, ng, nh, ni)
	a = m.M
	nj = *(*int32)(unsafe.Add(a, uint32(b)+180))
	nk = *(*int32)(unsafe.Add(a, uint32(b)+176))
	nl = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn4969(m, bG, nj, nk, nl)
	a = m.M
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aG
	ir = 2580
bL:
	nm = *(*int32)(unsafe.Add(a, uint32(b)+192))
	nn = *(*int32)(unsafe.Add(a, uint32(b)+188))
	no = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn5258(m, br, nm, nn, no)
	a = m.M
	dm = ir
	goto K
N:
	dg = dd
	dh = de
	di = 0
	bE = df
	goto M
ak:
	h5 = 0
	dd = h5
	de = h5
	df = h4
	goto N
al:
	dd = V
	de = 0
	df = 2577
	goto N
a:
	dt = d
	du = k
	dv = g
	dw = c
	dx = h
	dy = J
	dz = K
	dA = f
	goto H
O:
	h3 = 0
	N = d
	O = k
	t = da
	P = g
	Q = c
	R = h
	S = h3
	u = h3
	ag = db
	T = f
	v = dc
	goto b
am:
	N = d
	O = k
	t = s
	P = g
	Q = c
	R = h
	S = aC
	u = Z
	ag = 2602
	T = f
	v = 0
	goto b
bw:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dS
	dT = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[114])))
	cB = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[165])))
	jI = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, jH, cB, jI)
	a = m.M
	if aN == dS {
		goto bQ
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dU {
		y = aN
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dU + 1
	y = aN
an:
	jM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	jN = m.G27
	if jM == jN {
		goto bR
	}
	d1 = 0
	aO = y
	d2 = b + 132
	d3 = -2147483647
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d1
	e = Fn4931(m, aO, d2, d3)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bh == 0 {
		goto P
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < d4 {
		goto P
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = d5
	if d5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
P:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cD
	d6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d6 {
		goto ao
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = d7
	if d7 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ao:
	if e != 0 {
		goto bT
	}
	dq = w
	dr = 2557
	goto I
bQ:
	dV = m.Env.PyErr_Occurred(m)
	a = m.M
	if dV == 0 {
		goto bU
	}
	jJ = m.G13
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jL = m.Env.PyErr_GivenExceptionMatches(m, dV, jK)
	a = m.M
	if jL == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	dW = Fn4947(m, cB)
	a = m.M
	if dW == 0 {
		goto aa
	}
	y = dW
	goto an
bR:
	bg = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bg
	cC = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dX {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = dX + 1
bV:
	dY = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < dY {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = dY + 1
bW:
	dZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dZ {
		goto ap
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d0
	if d0 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ap:
	d1 = bg
	aO = cC
	d2 = b + 128
	d3 = 2
	goto bS
bT:
	d8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d8 {
		goto aq
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d9
	if d9 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aq:
	ea = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jO = m.G9
	jP = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[166])))
	if ea == jO {
		goto bX
	}
	jQ = m.G33
	if ea != jQ {
		goto bY
	}
bX:
	jR = Fn4930(m, e, eb)
	a = m.M
	l = jR
bZ:
	if l != 0 {
		goto b0
	}
	dq = e
	dr = 2558
	goto I
bY:
	jS = m.Env.PyObject_GetItem(m, e, eb)
	a = m.M
	l = jS
	goto bZ
b0:
	jT = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[167])))
	jU = m.G5
	if aP != jU {
		goto b1
	}
	jV = m.G5
	if l != jV {
		goto p
	}
	aQ = 1
q:
	eh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eh {
		goto ar
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ei
	if ei != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ar:
	if aQ == 0 {
		goto b2
	}
	ej = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j5 = m.G9
	j6 = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[168])))
	if ej == j5 {
		goto b3
	}
	j7 = m.G33
	if ej != j7 {
		goto b4
	}
b3:
	j8 = Fn4930(m, e, ek)
	a = m.M
	ay = j8
b5:
	if ay != 0 {
		goto b6
	}
	dq = e
	dr = 2559
	goto I
b7:
	j4 = m.Env.PyUnicode_Equal(m, l, aP)
	a = m.M
	aQ = base.B2i32(j4 != 0)
	goto q
p:
	ec = 2558
	z = m.Env.PyObject_RichCompare(m, l, aP, int32(2))
	a = m.M
	if z != 0 {
		goto b8
	}
	ed = 0
	aH = e
	aI = l
	aJ = ed
	aK = ed
	aL = ec
	goto d
b1:
	cE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jW = m.G25
	if cE == jW {
		goto p
	}
	jX = m.G24
	if cE != jX {
		goto b9
	}
	if l != aP {
		goto p
	}
	aQ = 1
	goto q
b9:
	jY = m.G26
	if cE != jY {
		goto p
	}
	if l != aP {
		goto b7
	}
	aQ = 1
	goto q
b8:
	jZ = m.G22
	if z == jZ {
		goto as
	}
	j0 = m.G21
	if z == j0 {
		goto as
	}
	j1 = m.G5
	if z != j1 {
		goto ca
	}
as:
	j2 = m.G22
	cF = base.B2i32(z == j2)
cb:
	ee = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ee {
		goto at
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ef
	if ef != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
at:
	eg = 0
	if eg <= cF {
		aQ = cF
		goto q
	}
	aH = e
	aI = l
	aJ = 0
	aK = eg
	aL = ec
	goto d
ca:
	j3 = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	cF = j3
	goto cb
b2:
	cG = 0
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[169])))
	et = m.Env.PySequence_Contains(m, e, kg)
	a = m.M
	if cG <= et {
		goto cc
	}
	ex = 2562
cd:
	ac = e
	ad = 0
	ae = cG
	af = ex
	goto c
b4:
	j9 = m.Env.PyObject_GetItem(m, e, ek)
	a = m.M
	ay = j9
	goto b5
b6:
	el = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < el {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = el + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ay
	ka = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	em = 0
	az = m.Env.PyObject_VectorcallMethod(m, kb, b+128, int32(-2147483645), em)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < en {
		goto au
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eo
	if eo != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
au:
	if az == 0 {
		ac = e
		ad = em
		ae = ay
		af = 2560
		goto c
	}
	ep = 0
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[168])))
	ke = m.Env.PyObject_SetItem(m, e, kd, az)
	a = m.M
	if !(ep <= ke) {
		aH = e
		aI = az
		aJ = ep
		aK = ay
		aL = 2560
		goto d
	}
	eq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eq {
		goto av
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = er
	if er != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
av:
	es = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < es {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = es + 1
	goto ad
r:
	c = Fn5141(m, ao, -1, 1)
	a = m.M
	if c != 0 {
		goto cf
	}
	ac = d
	ad = 0
	ae = cG
	af = 2566
	goto c
cg:
	ey = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ey {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ey + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e
	kl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	ez = 0
	bi = m.Env.PyObject_VectorcallMethod(m, km, b+128, int32(-2147483646), ez)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eA {
		goto Q
	}
	cH = eA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cH
	if cH != 0 {
		eC = cH
		goto ci
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eB {
		goto Q
	}
	eC = eB
ci:
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eD
	if eD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	if bi != 0 {
		goto cj
	}
	ac = e
	ad = ez
	ae = 0
	af = ew
	goto c
cc:
	if et != 1 {
		d = e
		goto r
	}
	kh = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[172])))
	ki = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(ki)+72))
	if ev == 0 {
		goto ck
	}
	kj = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, i, eu)
	a = m.M
	o = kj
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = o
	ew = 2563
	if o != 0 {
		goto cg
	}
	ex = ew
	goto cd
ck:
	kk = m.Env.PyObject_GetAttr(m, i, eu)
	a = m.M
	o = kk
	goto cl
cj:
	eE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eE {
		d = bi
		goto r
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eF
	if eF != 0 {
		d = bi
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = bi
	goto r
cf:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eG
	eH = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[114])))
	cI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[173])))
	ko = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, kn, cI, ko)
	a = m.M
	if aR == eG {
		goto cm
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eI {
		r = aR
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = eI + 1
	r = aR
aw:
	ks = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[174])))
	kt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(kt)+72))
	if eM == 0 {
		goto cn
	}
	ku = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, c, eL)
	a = m.M
	bj = ku
co:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bj
	cJ = 2567
	cK = 0
	if bj == cK {
		goto af
	}
	kw = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[139])))
	kx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(kx)+72))
	if eO == 0 {
		goto cp
	}
	ky = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, c, eN)
	a = m.M
	A = ky
cq:
	if A == 0 {
		goto af
	}
	kA = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[175])))
	kB = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(kB)+72))
	if eQ == 0 {
		goto cr
	}
	kC = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, A, eP)
	a = m.M
	bk = kC
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bk
	if bk != 0 {
		goto ct
	}
	aS = 0
	N = d
	O = aS
	t = r
	P = aS
	Q = c
	R = aS
	S = cK
	u = aS
	ag = cJ
	T = aS
	v = A
	goto b
cm:
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ == 0 {
		goto cu
	}
	kp = m.G13
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = m.Env.PyErr_GivenExceptionMatches(m, eJ, kq)
	a = m.M
	if kr == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cu:
	eK = Fn4947(m, cI)
	a = m.M
	if eK == 0 {
		goto ae
	}
	r = eK
	goto aw
cn:
	kv = m.Env.PyObject_GetAttr(m, c, eL)
	a = m.M
	bj = kv
	goto co
cp:
	kz = m.Env.PyObject_GetAttr(m, c, eN)
	a = m.M
	A = kz
	goto cq
cr:
	kD = m.Env.PyObject_GetAttr(m, A, eP)
	a = m.M
	bk = kD
	goto cs
ct:
	eR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eR {
		goto ax
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eS
	if eS != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ax:
	kE = *(*int32)(unsafe.Add(a, uint32(r)+4))
	kF = m.G27
	if kE == kF {
		goto cv
	}
	aT = r
	eX = 0
	eY = b + 132
	eZ = -2147483646
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eX
	j = Fn4931(m, aT, eY, eZ)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bm == 0 {
		goto R
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < e0 {
		goto R
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = e1
	if e1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	cM = *(*int32)(unsafe.Add(a, uint32(b)+200))
	e2 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < e2 {
		goto ay
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = e3
	if e3 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	cN = *(*int32)(unsafe.Add(a, uint32(b)+196))
	e4 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < e4 {
		goto az
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = e5
	if e5 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
az:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < e7 {
		goto aA
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = e8
	if e8 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aA:
	if j == 0 {
		ac = d
		ad = c
		ae = e6
		af = cJ
		goto c
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kG = m.G29
	if e9 == kG {
		goto cx
	}
	kH = m.G28
	if e9 != kH {
		goto cy
	}
	fa = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if fa != 2 {
		aU = fa
		goto aB
	}
	fb = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fc {
		fd = fb
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = fc + 1
	kI = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fd = kI
cz:
	cO = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(cO)))
	if fe <= 1073741823 {
		fl = fe
		cR = cO
		fm = bn
		goto aC
	}
	aV = cO
	aW = bn
aD:
	fn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fn {
		f = aV
		g = aW
		goto S
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fo
	if fo != 0 {
		f = aV
		g = aW
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = aV
	g = aW
S:
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fu
	kT = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[139])))
	kU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(kU)+72))
	if fw == fu {
		goto cA
	}
	kV = m.T0[fw].(func(*base.Module, int32, int32) int32)(m, c, fv)
	a = m.M
	B = kV
cB:
	if B == 0 {
		goto L
	}
	kX = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[176])))
	kY = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(kY)+72))
	if fy == 0 {
		goto cC
	}
	kZ = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, B, fx)
	a = m.M
	ap = kZ
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ap
	if ap != 0 {
		goto cE
	}
	is = B
	it = 2569
	goto ai
cv:
	bl = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bl
	cL = *(*int32)(unsafe.Add(a, uint32(r)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eT {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = eT + 1
cF:
	eU = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < eU {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = eU + 1
cG:
	eV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eV {
		goto aE
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eW
	if eW != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aE:
	aT = cL
	eX = bl
	eY = b + 128
	eZ = 3
	goto cw
cH:
	fp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fp {
		goto aF
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fq
	if fq != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aF:
	kQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(kQ)+112))
	bp = m.T0[cS].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if bp != 0 {
		goto cI
	}
	iv = 0
	goto ag
aG:
	aH = d
	aI = j
	aJ = c
	aK = 0
	aL = 2567
	goto d
cy:
	p = m.Env.PyObject_GetIter(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = p
	if p != 0 {
		goto cH
	}
	goto aG
aC:
	*(*int32)(unsafe.Add(a, uint32(cR))) = fl + 1
	aV = cR
	aW = fm
	goto aD
cJ:
	bo = *(*int32)(unsafe.Add(a, uint32(j)+16))
	fj = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fj {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = fj + 1
cK:
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	fk = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741824 <= fk {
		aV = cQ
		aW = bo
		goto aD
	}
	fl = fk
	cR = cQ
	fm = bo
	goto aC
aB:
	if aU < 3 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	kJ = m.G1
	kK = m.G17
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = m.Env.PyErr_Format(m, kL, kJ+122329, b)
	a = m.M
	goto aG
cx:
	ff = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ff == 2 {
		goto cJ
	}
	aU = ff
	goto aB
cL:
	cP = 0
	fg = 2567
	if !(cP <= aU) {
		aH = d
		aI = j
		aJ = c
		aK = cP
		aL = fg
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aU
	fh = m.G1
	if aU == 1 {
		goto cM
	}
	fi = 27185
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fh + fi
	kN = m.G17
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = m.Env.PyErr_Format(m, kO, fh+52540, b+16)
	a = m.M
	aH = d
	aI = j
	aJ = c
	aK = cP
	aL = fg
	goto d
cM:
	fi = 122704
	goto cN
cI:
	cT = m.T0[cS].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cT
	if cT == 0 {
		iv = 1
		goto ag
	}
	fr = 0
	kR = m.T0[cS].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	kS = Fn5165(m, kR, 2)
	a = m.M
	if !(fr <= kS) {
		do = fr
		dp = 2567
		goto J
	}
	fs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fs {
		goto aH
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ft
	if ft != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	f = cT
	g = bp
	goto S
cA:
	kW = m.Env.PyObject_GetAttr(m, c, fv)
	a = m.M
	B = kW
	goto cB
cC:
	k0 = m.Env.PyObject_GetAttr(m, B, fx)
	a = m.M
	ap = k0
	goto cD
cE:
	fz = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fz {
		goto aI
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fA
	if fA != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aI:
	fB = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[114])))
	cU = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[177])))
	k2 = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, k1, cU, k2)
	a = m.M
	if aX == 0 {
		goto cO
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fC {
		aA = aX
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fC + 1
	aA = aX
aJ:
	fF = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fF {
		goto aK
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fG
	if fG != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	fH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fH {
		goto aL
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fI
	if fI != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aL:
	if ap == aA {
		goto cP
	}
	k6 = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[139])))
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(k7)+72))
	if fK == 0 {
		goto cQ
	}
	k8 = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, c, fJ)
	a = m.M
	C = k8
cR:
	if C != 0 {
		goto cS
	}
	dm = 2570
	goto K
cO:
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == 0 {
		goto cT
	}
	k3 = m.G13
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = m.Env.PyErr_GivenExceptionMatches(m, fD, k4)
	a = m.M
	if k5 == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cT:
	fE = Fn4947(m, cU)
	a = m.M
	if fE == 0 {
		goto L
	}
	aA = fE
	goto aJ
aM:
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(gi))) = gj
	gk = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[114])))
	cX = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[177])))
	lE = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, lD, cX, lE)
	a = m.M
	if aZ == gj {
		goto cU
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cY {
		bx = cY
		a0 = aZ
		goto aN
	}
	gl = cY + 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gl
	bx = gl
	a0 = aZ
aN:
	if 1073741823 < bx {
		goto aO
	}
	gp = bx + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gp
	if gp != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aO:
	if h != a0 {
		goto cV
	}
	gq = m.G5
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < gr {
		k = gq
		goto aP
	}
	gs = m.G5
	*(*int32)(unsafe.Add(a, uint32(gs))) = gr + 1
	k = gs
aP:
	lL = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[139])))
	lM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(lM)+72))
	if gy == 0 {
		goto cW
	}
	lN = m.T0[gy].(func(*base.Module, int32, int32) int32)(m, c, gx)
	a = m.M
	E = lN
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = E
	c0 = 2587
	c1 = 0
	if E == c1 {
		J = c1
		K = c0
		goto a
	}
	lP = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[175])))
	lQ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(lQ)+72))
	if gA == 0 {
		goto cY
	}
	lR = m.T0[gA].(func(*base.Module, int32, int32) int32)(m, E, gz)
	a = m.M
	ar = lR
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ar
	if ar == 0 {
		J = c1
		K = c0
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gB {
		goto aQ
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gC
	if gC != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aQ:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c2
	lT = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[178])))
	gD = Fn5158(m, ar, lU)
	a = m.M
	if gD < c2 {
		J = c2
		K = c0
		goto a
	}
	gE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gE {
		goto aR
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gF
	if gF != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aR:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = F
	if gD == F {
		goto c0
	}
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gG
	lV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[117])))
	X = Fn4925(m, lW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = X
	a1 = 2588
	if X == gG {
		J = F
		K = a1
		goto a
	}
	lX = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[179])))
	lY = *(*int32)(unsafe.Add(a, uint32(X)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(lY)+72))
	if gI == 0 {
		goto c1
	}
	lZ = m.T0[gI].(func(*base.Module, int32, int32) int32)(m, X, gH)
	a = m.M
	q = lZ
c2:
	if q == 0 {
		J = F
		K = a1
		goto a
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gJ {
		goto aS
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gK
	if gK != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aS:
	l5 = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[174])))
	l6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(l6)+72))
	if gM == 0 {
		goto c3
	}
	l7 = m.T0[gM].(func(*base.Module, int32, int32) int32)(m, c, gL)
	a = m.M
	by = l7
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = by
	if by != 0 {
		goto c5
	}
	hl = F
	hm = 2589
	hn = q
c6:
	ho = 0
	N = d
	O = k
	t = ho
	P = g
	Q = c
	R = h
	S = hl
	u = ho
	ag = hm
	T = f
	v = hn
	goto b
cP:
	br = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5255(m, br, b+192, b+188, b+184)
	a = m.M
	bs = 2576
	le = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[180])))
	U = Fn4925(m, lf)
	a = m.M
	if U == 0 {
		h4 = bs
		goto ak
	}
	lg = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[181])))
	lh = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(lh)+72))
	if fQ == 0 {
		goto c7
	}
	li = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, U, fP)
	a = m.M
	x = li
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = x
	if x != 0 {
		goto c9
	}
	dd = U
	de = 0
	df = bs
	goto N
cQ:
	k9 = m.Env.PyObject_GetAttr(m, c, fJ)
	a = m.M
	C = k9
	goto cR
cS:
	la = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[176])))
	lb = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(lb)+72))
	if fM == 0 {
		goto da
	}
	lc = m.T0[fM].(func(*base.Module, int32, int32) int32)(m, C, fL)
	a = m.M
	bq = lc
db:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bq
	if bq != 0 {
		goto dc
	}
	is = C
	it = 2570
	goto ai
da:
	ld = m.Env.PyObject_GetAttr(m, C, fL)
	a = m.M
	bq = ld
	goto db
dc:
	fN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fN {
		goto aT
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fO
	if fO != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aT:
	gi = b + 196
	h = bq
	goto aM
c7:
	lj = m.Env.PyObject_GetAttr(m, U, fP)
	a = m.M
	x = lj
	goto c8
c9:
	fR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fR {
		goto aU
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fS
	if fS != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aU:
	lk = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[174])))
	ll = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(ll)+72))
	if fU == 0 {
		goto dd
	}
	lm = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, c, fT)
	a = m.M
	V = lm
de:
	if V != 0 {
		goto df
	}
	h4 = 2577
	goto ak
dd:
	ln = m.Env.PyObject_GetAttr(m, c, fT)
	a = m.M
	V = ln
	goto de
df:
	lo = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[182])))
	lp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(lp)+72))
	if fW == 0 {
		goto dg
	}
	lq = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, i, fV)
	a = m.M
	D = lq
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = D
	if D == 0 {
		goto al
	}
	ls = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[183])))
	lt = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(lt)+72))
	if fY == 0 {
		goto di
	}
	lu = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, D, fX)
	a = m.M
	aq = lu
dj:
	if aq == 0 {
		goto al
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fZ {
		goto aV
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = f0
	if f0 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aV:
	lw = *(*int32)(unsafe.Add(a, uint32(x)+4))
	lx = m.G27
	if lw == lx {
		goto dk
	}
	aY = x
	bu = 0
	f5 = b + 132
	f6 = -2147483647
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bu
	ly = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = W
	if W == 0 {
		dg = V
		dh = aq
		di = bu
		bE = bs
		goto M
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < f7 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = f7 + 1
dm:
	f8 = m.Env.PyObject_Vectorcall(m, aY, f5, f6, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f8
	Fn4894(m, bu)
	a = m.M
	f9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < f9 {
		goto aW
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ga
	if ga != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aW:
	gb = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gb {
		goto aX
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gc
	if gc != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aX:
	gd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gd {
		goto aY
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ge
	if ge != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aY:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gg {
		goto aZ
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gh
	if gh != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aZ:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bv
	if f8 == bv {
		dg = bv
		dh = gf
		di = bv
		bE = bs
		goto M
	}
	lz = *(*int32)(unsafe.Add(a, uint32(b)+196))
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cW
	lA = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn4894(m, lA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cW
	lB = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn4894(m, lB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cW
	lC = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn4894(m, lC)
	a = m.M
	gi = b + 184
	h = lz
	goto aM
dg:
	lr = m.Env.PyObject_GetAttr(m, i, fV)
	a = m.M
	D = lr
	goto dh
di:
	lv = m.Env.PyObject_GetAttr(m, D, fX)
	a = m.M
	aq = lv
	goto dj
dk:
	bt = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(x)+12))
	f1 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < f1 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = f1 + 1
dn:
	f2 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < f2 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = f2 + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bt
	f3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < f3 {
		goto a0
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = f4
	if f4 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a0:
	aY = bt
	bu = cV
	f5 = b + 128
	f6 = 2
	goto dl
cU:
	gm = m.Env.PyErr_Occurred(m)
	a = m.M
	if gm == 0 {
		goto a1
	}
	lF = m.G13
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	lH = m.Env.PyErr_GivenExceptionMatches(m, gm, lG)
	a = m.M
	if lH != 0 {
		goto dp
	}
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gn
	bL = d
	bM = c
	bN = h
	bO = gn
	bP = 2582
	bQ = f
	bR = g
	goto o
a1:
	bw = Fn4947(m, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bw
	if bw != 0 {
		goto dq
	}
	bL = d
	bM = c
	bN = h
	bO = 0
	bP = 2582
	bQ = f
	bR = g
	goto o
dp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a1
dq:
	lI = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = lI
	a0 = bw
	goto aN
cV:
	gt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gt {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gt + 1
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	lJ = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	gu = 0
	cZ = m.Env.PyObject_VectorcallMethod(m, lK, b+128, int32(-2147483646), gu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cZ
	gv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gv {
		goto a2
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gw
	if gw != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	if cZ != 0 {
		k = cZ
		goto aP
	}
	bL = d
	bM = c
	bN = h
	bO = gu
	bP = 2585
	bQ = f
	bR = g
	goto o
cW:
	lO = m.Env.PyObject_GetAttr(m, c, gx)
	a = m.M
	E = lO
	goto cX
cY:
	lS = m.Env.PyObject_GetAttr(m, E, gz)
	a = m.M
	ar = lS
	goto cZ
a3:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aC
	c6 = 2597
	mD = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[117])))
	Y = Fn4925(m, mE)
	a = m.M
	if Y == aC {
		J = aC
		K = c6
		goto a
	}
	mF = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[149])))
	mG = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(mG)+72))
	if hs == 0 {
		goto ds
	}
	mH = m.T0[hs].(func(*base.Module, int32, int32) int32)(m, Y, hr)
	a = m.M
	s = mH
dt:
	if s != 0 {
		goto du
	}
	hW = 0
	hX = aC
	hY = Y
dv:
	N = d
	O = k
	t = hW
	P = g
	Q = c
	R = h
	S = hX
	u = hY
	ag = c6
	T = f
	v = 0
	goto b
dw:
	hp = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hp {
		goto a4
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hq
	if hq != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a4:
	if hk != 0 {
		goto a3
	}
	bB = 0
	mB = m.G55
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	Fn4979(m, mC, bB, bB, bB)
	a = m.M
	dt = d
	du = k
	dv = g
	dw = c
	dx = h
	dy = bB
	dz = bA
	dA = f
	goto H
c0:
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[186])))
	if mq == 0 {
		goto a3
	}
	mr = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[139])))
	ms = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(ms)+72))
	if hf == 0 {
		goto dx
	}
	mt = m.T0[hf].(func(*base.Module, int32, int32) int32)(m, c, he)
	a = m.M
	H = mt
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = H
	bA = 2596
	if H == 0 {
		J = F
		K = bA
		goto a
	}
	mv = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[175])))
	mw = *(*int32)(unsafe.Add(a, uint32(H)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(mw)+72))
	if hh == 0 {
		goto dz
	}
	mx = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, H, hg)
	a = m.M
	au = mx
dA:
	if au == 0 {
		J = F
		K = bA
		goto a
	}
	hi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hi {
		goto a5
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hj
	if hj != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a5:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c5
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[187])))
	hk = Fn5158(m, au, mA)
	a = m.M
	if c5 <= hk {
		goto dw
	}
	hl = c5
	hm = bA
	hn = au
	goto c6
c1:
	l4 = m.Env.PyObject_GetAttr(m, X, gH)
	a = m.M
	q = l4
	goto c2
c3:
	l8 = m.Env.PyObject_GetAttr(m, c, gL)
	a = m.M
	by = l8
	goto c4
c5:
	l9 = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[139])))
	ma = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(ma)+72))
	if gO == 0 {
		goto dB
	}
	mb = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, c, gN)
	a = m.M
	G = mb
dC:
	if G != 0 {
		goto dD
	}
	gP = 0
	N = d
	O = k
	t = gP
	P = g
	Q = c
	R = h
	S = F
	u = gP
	ag = 2593
	T = f
	v = q
	goto b
dB:
	mc = m.Env.PyObject_GetAttr(m, c, gN)
	a = m.M
	G = mc
	goto dC
dD:
	md = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[188])))
	me = *(*int32)(unsafe.Add(a, uint32(G)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(me)+72))
	if gR == 0 {
		goto dE
	}
	mf = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, G, gQ)
	a = m.M
	as = mf
dF:
	if as != 0 {
		goto dG
	}
	N = d
	O = k
	t = 0
	P = g
	Q = c
	R = h
	S = F
	u = G
	ag = 2593
	T = f
	v = q
	goto b
dE:
	mg = m.Env.PyObject_GetAttr(m, G, gQ)
	a = m.M
	as = mg
	goto dF
dG:
	gS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gS {
		goto a6
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gT
	if gT != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a6:
	mh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mi = m.G27
	if mh == mi {
		goto dH
	}
	gY = 0
	gZ = b + 128 | 4
	aB = q
	g0 = -2147483647
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gY
	mj = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[189])))
	if at == 0 {
		da = as
		db = a1
		dc = aB
		goto O
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < g1 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = g1 + 1
dJ:
	mk = m.Env.PyObject_Vectorcall(m, aB, gZ, g0, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mk
	ml = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn4894(m, ml)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	g2 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < g2 {
		goto a7
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = g3
	if g3 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	g4 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < g4 {
		goto a8
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = g5
	if g5 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a8:
	g6 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < g6 {
		goto a9
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = g7
	if g7 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
a9:
	g8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < g8 {
		goto ba
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = g9
	if g9 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ba:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if a2 != 0 {
		goto dK
	}
	ha = 0
	da = ha
	db = a1
	dc = ha
	goto O
dH:
	bz = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bz
	c3 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gU {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = gU + 1
dL:
	gV = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < gV {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = gV + 1
dM:
	gW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gW {
		goto bb
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gX
	if gX != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bb:
	gY = bz
	gZ = b + 128
	aB = c3
	g0 = 2
	goto dI
dK:
	hb = 0
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[190])))
	mo = m.Env.PyObject_SetItem(m, d, mn, a2)
	a = m.M
	if mo < hb {
		J = hb
		K = a1
		goto a
	}
	hc = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hc {
		goto bc
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hd
	if hd != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	aa = d
	a4 = k
	a5 = c
	a6 = h
	a7 = f
	a8 = g
	goto k
dx:
	mu = m.Env.PyObject_GetAttr(m, c, he)
	a = m.M
	H = mu
	goto dy
dz:
	my = m.Env.PyObject_GetAttr(m, H, hg)
	a = m.M
	au = my
	goto dA
ds:
	mI = m.Env.PyObject_GetAttr(m, Y, hr)
	a = m.M
	s = mI
	goto dt
dN:
	hZ = 0
	mZ = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[190])))
	m1 = m.Env.PyObject_SetItem(m, d, m0, aE)
	a = m.M
	if m1 < hZ {
		da = hZ
		db = c6
		dc = aE
		goto O
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < h0 {
		aa = d
		a4 = k
		a5 = c
		a6 = h
		a7 = f
		a8 = g
		goto k
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = h1
	if h1 != 0 {
		aa = d
		a4 = k
		a5 = c
		a6 = h
		a7 = f
		a8 = g
		goto k
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	aa = d
	a4 = k
	a5 = c
	a6 = h
	a7 = f
	a8 = g
	goto k
du:
	ht = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ht {
		goto bd
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hu
	if hu != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bd:
	mJ = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[174])))
	mK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(mK)+72))
	if hw == 0 {
		goto dO
	}
	mL = m.T0[hw].(func(*base.Module, int32, int32) int32)(m, c, hv)
	a = m.M
	Z = mL
dP:
	if Z != 0 {
		goto dQ
	}
	b0 = d
	b1 = k
	b2 = s
	b3 = g
	b4 = c
	b5 = h
	b6 = aC
	b7 = 2598
	b8 = f
	goto m
dO:
	mM = m.Env.PyObject_GetAttr(m, c, hv)
	a = m.M
	Z = mM
	goto dP
dQ:
	mN = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[139])))
	mO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(mO)+72))
	if hy == 0 {
		goto dR
	}
	mP = m.T0[hy].(func(*base.Module, int32, int32) int32)(m, c, hx)
	a = m.M
	I = mP
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = I
	if I == 0 {
		goto am
	}
	mR = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[188])))
	mS = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(mS)+72))
	if hA == 0 {
		goto dT
	}
	mT = m.T0[hA].(func(*base.Module, int32, int32) int32)(m, I, hz)
	a = m.M
	bC = mT
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bC
	if bC == 0 {
		goto am
	}
	hB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hB {
		goto be
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hC
	if hC != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
be:
	mV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	mW = m.G27
	if mV == mW {
		goto dV
	}
	aD = s
	hH = 0
	hI = b + 128 | 4
	hJ = -2147483647
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hH
	mX = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a3
	if a3 == 0 {
		hU = aD
		hV = Z
		goto dX
	}
	hK = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hK {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = hK + 1
dY:
	aE = m.Env.PyObject_Vectorcall(m, aD, hI, hJ, a3)
	a = m.M
	mY = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn4894(m, mY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	hL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hL {
		goto bf
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hM
	if hM != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bf:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	hN = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < hN {
		goto bg
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = hO
	if hO != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	hP = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < hP {
		goto bh
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = hQ
	if hQ != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	hR = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hR {
		goto bi
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hS
	if hS != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bi:
	if aE != 0 {
		goto dN
	}
	hT = 0
	hU = hT
	hV = hT
dX:
	hW = hU
	hX = 0
	hY = hV
	goto dv
dR:
	mQ = m.Env.PyObject_GetAttr(m, c, hx)
	a = m.M
	I = mQ
	goto dS
dT:
	mU = m.Env.PyObject_GetAttr(m, I, hz)
	a = m.M
	bC = mU
	goto dU
dV:
	bD = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bD
	c7 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	hD = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hD {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = hD + 1
dZ:
	hE = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < hE {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = hE + 1
d0:
	hF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hF {
		goto bj
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hG
	if hG != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bj:
	aD = c7
	hH = bD
	hI = b + 128
	hJ = 2
	goto dW
bN:
	nd = m.Env.PyObject_GetAttr(m, ab, h9)
	a = m.M
	L = nd
	goto bO
bP:
	ib = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ib {
		goto bk
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ic
	if ic != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bk:
	ne = *(*int32)(unsafe.Add(a, uint32(L)+4))
	nf = m.G27
	if ne == nf {
		goto d1
	}
	a9 = L
	ii = b + 132
	dl = 0
	ij = -2147483647
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dl
	ba = Fn4931(m, a9, ii, ij)
	a = m.M
	Fn4894(m, dl)
	a = m.M
	ik = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ik {
		goto bl
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = il
	if il != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bl:
	bb = 0
	if ba == bb {
		aF = bb
		goto f
	}
	im = 0
	Fn4979(m, ba, im, im, av)
	a = m.M
	in = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < in {
		aF = bb
		goto f
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = io
	if io != 0 {
		aF = bb
		goto f
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	aF = bb
	goto f
d1:
	dj = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(L)+12))
	id = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < id {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = id + 1
d3:
	ie = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < ie {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = ie + 1
d4:
	ig = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ig {
		goto bm
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ih
	if ih != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bm:
	a9 = dj
	ii = b + 128
	dl = dk
	ij = 2
	goto d2
bJ:
	iA = 122704
	goto bK
}
func Fn8199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, dz, b, ba, aq, ar, bb, as, bc, at, bd, dA, dB, be, dC, bf int32
	var dD, bg, X, dE, au, dF, Y, bh, av, aw, bi, ax, bj, dG, bk, dH int32
	var bl, O, dI, bm, bn, dJ, dK, dL, c, g, d, dM, bo, f, bp, ay int32
	var dN, dO, h, bq, br, az, bs, Z, dP, P, dQ, dR, aA, dS, dT, dU int32
	var dV, i, bt, dW, dX, bu, bv, bw, bx, aa, by, dY, bz, bA, bB, o int32
	var aB, u, l, dZ, d0, bC, d1, aC, bD, aD, bE, aE, bF, aF, bG, bH int32
	var d2, d3, d4, bI, bJ, bK, bL, Q, bM, aG, y, bN, bO, bP, d5, d6 int32
	var w, bQ, bR, d7, aH, d8, d9, bS, bT, bU, bV, ab, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, r, ea, eb, ec, ed, ee, aI, b4, b5, b6, b7, ef int32
	var eg, R, eh, ei, aJ, ej, ek, el, b8, s, em, en, eo, ep, eq, aK int32
	var b9, ca, cb, er, S, cc, cd, z, ce, es, cf, cg, ch, T, ci, cj int32
	var ck, e, cl, et, eu, cm, cn, co, ac, ev, cp, j, aL, ad, q, t int32
	var ew, ex, cq, ey, aM, cr, aN, cs, aO, ct, aP, cu, cv, ez, eA, eB int32
	var cw, cx, cy, cz, n, ae, cA, cB, cC, cD, cE, cF, cG, eC, eD, eE int32
	var eF, v, aQ, cH, cI, eG, x, cJ, eH, eI, A, cK, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, eJ, cU, cV, B, C, D, E, F, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, cW, G, af, H, U, I int32
	var ag, ah, a4, J, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, a5 int32
	var a6, c8, c9, a7, da, eK, a8, db, dc, a9, dd, de, K, L, N, df int32
	var dg, dh, di, dj, dk, k, p, ai, dl, dm, aj, dn, do, ak, dp, dq int32
	var dr, al, eL, eM, eN, am, ds, dt, an, du, dv, ao, dw, dx, dy, V int32
	var W int32
	var eO, eP int64
	_, _, _ = dI, dL, eN
	ap = 0
	dz = m.G0
	b = dz - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ba = m.G1
	eO = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eP
	if l3 == ap {
		goto G
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto m
	}
	if aq == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto at
	default:
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 57682
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 27185
	dI = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto av
	}
	bm = O + 6388
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bm
	if l2 < 2 {
		goto ax
	}
	bn = 3
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bn
	dJ = m.G10
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, O+122245, b)
	a = m.M
e:
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if an == 0 {
		goto n
	}
	du = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < du {
		goto n
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dv
	if dv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ao == 0 {
		goto o
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dw {
		goto o
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dx
	if dx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
o:
	dy = m.G1
	Fn8000(m, dy+57642, 607, dy+3548)
	a = m.M
	V = b
	W = 0
f:
	m.G0 = V + 96
	return W
m:
	am = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if am == 0 {
		goto e
	}
	ds = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ds {
		goto e
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dt
	if dt != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto e
K:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = dr
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al + 57682
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al + 27185
	eL = m.G10
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, al+122245, b+32)
	a = m.M
	goto m
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dM)+84))
	if bo&536870912 == 0 {
		goto az
	}
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto aA
	}
	dj = 610
aB:
	dk = m.G1
	Fn8000(m, dk+57642, dj, dk+3548)
	a = m.M
	k = b
	p = 0
a:
	ai = *(*int32)(unsafe.Add(a, uint32(k)+80))
	if ai == 0 {
		goto p
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dl {
		goto p
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dm
	if dm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
p:
	aj = *(*int32)(unsafe.Add(a, uint32(k)+84))
	if aj == 0 {
		goto q
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dn {
		goto q
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = do
	if do != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	ak = *(*int32)(unsafe.Add(a, uint32(k)+88))
	if ak == 0 {
		V = k
		W = p
		goto f
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dp {
		V = k
		W = p
		goto f
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dq
	if dq != 0 {
		V = k
		W = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	V = k
	W = p
	goto f
G:
	switch l2 + -2 {
	case 0:
		av = ap
		goto L
	case 1:
		goto aC
	default:
		goto au
	}
H:
	dA = m.G1
	dB = Fn8137(m, l3, l1+l2<<2, b+64, b+80, l2, aq, dA+57682)
	a = m.M
	if dB < 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if be != 0 {
		X = be
		goto aD
	}
	dC = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < bf {
		goto aE
	}
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(dD))) = bf + 1
aE:
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bg
	X = bg
aD:
	if 1 < uint32(l2) {
		c = X
		goto d
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if dE == 0 {
		dr = l2
		goto K
	}
	au = l2 + 1
	if au == 2 {
		c = X
		goto d
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b+80+au<<2)))
	if dF == 0 {
		dr = au
		goto K
	}
	c = X
	goto d
I:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bd {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bd + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	goto H
J:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bc {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bc + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	goto I
at:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bb {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bb + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	goto J
L:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bi {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bi + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bj {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bj + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax
	if av != 0 {
		c = av
		goto d
	}
	dG = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < bk {
		goto aK
	}
	dH = m.G5
	*(*int32)(unsafe.Add(a, uint32(dH))) = bk + 1
aK:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bl
	c = bl
	goto d
aC:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bh {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bh + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	av = Y
	goto L
av:
	bm = O + 6849
	goto aw
ax:
	bn = 2
	goto ay
r:
	if N == 0 {
		goto s
	}
	df = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < df {
		goto s
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dg
	if dg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
s:
	if K == 0 {
		k = b
		p = L
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dh {
		k = b
		p = L
		goto a
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = di
	if di != 0 {
		k = b
		p = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	k = b
	p = L
	goto a
M:
	if 1073741823 < a8 {
		goto N
	}
	de = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = de
	if de != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
N:
	K = db
	L = dc
	N = dd
	goto r
O:
	eK = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = eK
	db = c9
	dc = 0
	a9 = a7
	dd = da
	goto M
t:
	c8 = m.G1
	Fn8000(m, c8+57642, a5, c8+3548)
	a = m.M
	c9 = 0
	a7 = f
	da = a6
	goto O
u:
	cX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cX {
		goto P
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cY
	if cY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
P:
	if J == 0 {
		goto v
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cZ {
		goto v
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c0
	if c0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
v:
	if G == 0 {
		goto w
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c1 {
		goto w
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c2
	if c2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	if I == 0 {
		goto x
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c3 {
		goto x
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c4
	if c4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
x:
	if H == 0 {
		goto y
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c5 {
		goto y
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c6
	if c6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
y:
	c7 = m.G1
	Fn8000(m, c7+57642, a4, c7+3548)
	a = m.M
	if ag == 0 {
		goto aM
	}
	c9 = af
	a7 = ag
	da = ah
	goto O
z:
	cW = 0
	G = cW
	af = aX
	H = aY
	U = aZ
	I = cW
	ag = a0
	ah = a1
	a4 = a2
	J = a3
	goto u
A:
	aX = aR
	aY = 0
	aZ = aS
	a0 = aT
	a1 = aU
	a2 = aV
	a3 = aW
	goto z
b:
	aR = B
	aS = C
	aT = D
	aU = E
	aV = F
	aW = 0
	goto A
c:
	cl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	et = m.G28
	if cl == et {
		goto aN
	}
	eu = m.G29
	if cl != eu {
		goto aO
	}
aN:
	cm = 0
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cn {
		j = e
		aL = cm
		ad = cm
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cn + 1
	co = 0
	j = e
	aL = co
	ad = co
Q:
	q = 0
	t = aL
B:
	if ad != 0 {
		goto aP
	}
	ew = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ex = m.G28
	cq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ew != ex {
		goto aQ
	}
	if cq <= t {
		goto g
	}
	ey = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(ey+t<<2)))
	cr = *(*int32)(unsafe.Add(a, uint32(aM)))
	if cr < 1073741824 {
		aO = aM
		ct = cr
		goto R
	}
	aP = aM
S:
	n = aP
	ae = t + 1
aR:
	if q == 0 {
		goto C
	}
	cA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cA {
		goto C
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cB
	if cB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	cC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cC {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cC + 1
aS:
	cD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+52))
	cF = *(*int32)(unsafe.Add(a, uint32(cD)+56))
	if cF == 0 {
		goto T
	}
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	if cG == 0 {
		goto T
	}
	eC = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, d, n)
	a = m.M
	v = eC
U:
	aQ = 615
	cH = 0
	if v != 0 {
		goto aT
	}
	cI = 0
	G = g
	af = n
	H = cI
	U = j
	I = cI
	ag = f
	ah = e
	a4 = aQ
	J = cH
	goto u
V:
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	e = ck
	goto c
h:
	if T <= 1073741823 {
		goto aU
	}
	e = h
	goto c
W:
	B = 0
	C = c
	D = f
	E = h
	F = ch
	goto b
X:
	if b7 != 0 {
		goto aV
	}
	ef = *(*int32)(unsafe.Add(a, uint32(c)))
	T = ef
	goto h
i:
	b3 = 612
	r = m.Env.PyObject_RichCompare(m, c, P, int32(3))
	a = m.M
	if r == 0 {
		ch = b3
		goto W
	}
	ea = m.G22
	if r == ea {
		goto Y
	}
	eb = m.G21
	if r == eb {
		goto Y
	}
	ec = m.G5
	if r != ec {
		goto aW
	}
Y:
	ed = m.G22
	aI = base.B2i32(r == ed)
aX:
	b4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b4 {
		goto Z
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b5
	if b5 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	b6 = 0
	if aI < b6 {
		B = b6
		C = c
		D = f
		E = h
		F = b3
		goto b
	}
	b7 = aI
	goto X
az:
	if bo&33554432 == 0 {
		goto aY
	}
	i = m.Env.PyList_New(m, int32(0))
	a = m.M
	if i != 0 {
		goto aZ
	}
	dj = 618
	goto aB
aA:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bp + 1
a0:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	h = m.Env.PyObject_VectorcallMethod(m, dO, b+64, int32(-2147483647), ay)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		goto aa
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	if br != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	if h == 0 {
		a5 = 611
		a6 = ay
		goto t
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		Z = az
		goto a1
	}
	bs = az + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	Z = bs
a1:
	dP = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[194])))
	dQ = m.G5
	if P != dQ {
		goto a2
	}
	dR = m.G5
	if c != dR {
		goto i
	}
	T = Z
	goto h
a2:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dS = m.G25
	if aA == dS {
		goto i
	}
	dT = m.G24
	if aA != dT {
		goto a3
	}
	if c == P {
		T = Z
		goto h
	}
	goto i
a3:
	dU = m.G26
	if aA != dU {
		goto i
	}
	if c == P {
		T = Z
		goto h
	}
	dV = m.Env.PyUnicode_Equal(m, c, P)
	a = m.M
	b7 = base.B2i32(dV == 0)
	goto X
ab:
	b2 = 0
	aR = b2
	aS = i
	aT = b0
	aU = b2
	aV = b1
	aW = bZ
	goto A
ac:
	u = bB
	l = 0
ad:
	if aB != 0 {
		goto a4
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d0 = m.G28
	bC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if dZ != d0 {
		goto a5
	}
	if bC <= u {
		goto j
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(d1+u<<2)))
	bD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bD < 1073741824 {
		aE = aC
		bF = bD
		goto ae
	}
	aF = aC
af:
	aG = u + 1
	y = aF
a6:
	if l == 0 {
		goto D
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bN {
		goto D
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bO
	if bO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bP {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bP + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	w = m.Env.PyObject_VectorcallMethod(m, d6, b+64, int32(-2147483645), int32(0))
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bQ {
		goto ag
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bR
	if bR != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ag:
	if w == 0 {
		bU = y
		goto ah
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if d7 <= aH {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aH + 1
	d8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(d8+aH<<2))) = w
	u = aG
	l = y
	goto ad
aY:
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bA {
		k = b
		p = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bA + 1
	k = b
	p = d
	goto a
aZ:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dW = m.G28
	if bt == dW {
		goto a9
	}
	dX = m.G29
	if bt != dX {
		goto ba
	}
a9:
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bu {
		bv = 0
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bu + 1
	bv = 0
bb:
	bB = 0
	o = d
	aB = bv
	goto ac
ba:
	bw = 618
	bx = 0
	aa = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if aa == 0 {
		by = 0
		B = by
		C = i
		D = bx
		E = by
		F = bw
		goto b
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dY)+112))
	if bz != 0 {
		bB = -1
		o = aa
		aB = bz
		goto ac
	}
	bZ = aa
	b0 = bx
	b1 = bw
	goto ab
ai:
	bW = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bW {
		goto aj
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bX
	if bX != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aj:
	bY = 0
	aX = bY
	aY = bV
	aZ = i
	a0 = 0
	a1 = bY
	a2 = 618
	a3 = o
	goto z
ah:
	bV = 0
	ab = bU
	goto ai
bc:
	bM = 0
	if l == bM {
		goto bd
	}
	bU = l
	goto ah
j:
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bI {
		goto ak
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bJ
	if bJ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ak:
	if l == 0 {
		goto E
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		goto E
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= Q {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Q + 1
	if Q == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	k = b
	p = i
	goto a
a4:
	bG = m.T0[aB].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if bG != 0 {
		aG = u
		y = bG
		goto a6
	}
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto j
	}
	d2 = m.G18
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = Fn8024(m, bH, d3)
	a = m.M
	if d4 == 0 {
		goto bc
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
ae:
	*(*int32)(unsafe.Add(a, uint32(aE))) = bF + 1
	aF = aE
	goto af
a5:
	if bC <= u {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o+16+u<<2)))
	bE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bE {
		aF = aD
		goto af
	}
	aE = aD
	bF = bE
	goto ae
bd:
	bZ = o
	b0 = bM
	b1 = 618
	goto ab
a8:
	d9 = m.Env.PyList_Append(m, i, w)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bS {
		goto al
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bT
	if bT != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
al:
	if d9 == 0 {
		u = aG
		l = y
		goto ad
	}
	bV = w
	ab = y
	goto ai
aW:
	ee = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	aI = ee
	goto aX
aV:
	eg = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[196])))
	eh = m.G5
	if R != eh {
		goto be
	}
	ei = m.G5
	if c != ei {
		goto k
	}
	S = 0
l:
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		goto am
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cd
	if cd != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	if S != 0 {
		goto bf
	}
	e = h
	goto c
bg:
	er = m.Env.PyUnicode_Equal(m, c, R)
	a = m.M
	S = base.B2i32(er == 0)
	goto l
k:
	b8 = 612
	s = m.Env.PyObject_RichCompare(m, c, R, int32(3))
	a = m.M
	if s == 0 {
		ch = b8
		goto W
	}
	em = m.G22
	if s == em {
		goto an
	}
	en = m.G21
	if s == en {
		goto an
	}
	eo = m.G5
	if s != eo {
		goto bh
	}
an:
	ep = m.G22
	aK = base.B2i32(s == ep)
bi:
	b9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b9 {
		goto ao
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ca
	if ca != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ao:
	cb = 0
	if aK < cb {
		B = cb
		C = c
		D = f
		E = h
		F = b8
		goto b
	}
	S = aK
	goto l
be:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ej = m.G25
	if aJ == ej {
		goto k
	}
	ek = m.G24
	if aJ != ek {
		goto bj
	}
	if c != R {
		goto k
	}
	S = 0
	goto l
bj:
	el = m.G26
	if aJ != el {
		goto k
	}
	if c != R {
		goto bg
	}
	S = 0
	goto l
bh:
	eq = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	aK = eq
	goto bi
bf:
	z = m.Env.PySequence_List(m, h)
	a = m.M
	if z == 0 {
		a5 = 613
		a6 = h
		goto t
	}
	ce = 0
	es = m.Env.PyList_Sort(m, z)
	a = m.M
	if !(ce <= es) {
		B = ce
		C = z
		D = f
		E = h
		F = 613
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cf {
		e = z
		goto c
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cg
	if cg == 0 {
		cj = h
		ck = z
		goto V
	}
	e = z
	goto c
aU:
	ci = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ci
	if ci != 0 {
		e = h
		goto c
	}
	cj = c
	ck = h
	goto V
aO:
	ac = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if ac == 0 {
		a5 = 614
		a6 = e
		goto t
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(ev)+112))
	if cp != 0 {
		j = ac
		aL = -1
		ad = cp
		goto Q
	}
	B = 0
	C = ac
	D = f
	E = e
	F = 614
	goto b
g:
	cw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cw {
		goto ap
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cx
	if cx != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ap:
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	if cy <= 1073741823 {
		goto bk
	}
	K = q
	L = f
	N = e
	goto r
aP:
	cu = m.T0[ad].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if cu != 0 {
		n = cu
		ae = t
		goto aR
	}
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto g
	}
	ez = m.G18
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = Fn8024(m, cv, eA)
	a = m.M
	if eB != 0 {
		goto bl
	}
	aR = q
	aS = j
	aT = f
	aU = e
	aV = 614
	aW = 0
	goto A
R:
	*(*int32)(unsafe.Add(a, uint32(aO))) = ct + 1
	aP = aO
	goto S
aQ:
	if cq <= t {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j+16+t<<2)))
	cs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cs {
		aP = aN
		goto S
	}
	aO = aN
	ct = cs
	goto R
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
bk:
	cz = cy + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cz
	a8 = cz
	db = q
	dc = f
	a9 = f
	dd = e
	goto M
T:
	if cE == 0 {
		goto bm
	}
	eD = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	if eD != 0 {
		eE = Fn8004(m, d, n)
		a = m.M
		v = eE
		goto U
	}
bm:
	eF = Fn8005(m, d, n)
	a = m.M
	v = eF
	goto U
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	eG = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[197])))
	if x == 0 {
		cR = g
		cS = v
		goto bn
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cJ {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cJ + 1
bo:
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[195])))
	A = m.Env.PyObject_VectorcallMethod(m, eI, b+64, int32(-2147483646), x)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cK {
		goto aq
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cL
	if cL != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aq:
	cM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cM {
		goto ar
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cN
	if cN != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ar:
	cO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cO {
		goto as
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cP
	if cP != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
as:
	if A != 0 {
		goto bp
	}
	cQ = 0
	cR = cQ
	cS = cQ
bn:
	G = cR
	af = n
	H = 0
	U = j
	I = cS
	ag = f
	ah = e
	a4 = aQ
	J = cH
	goto u
bp:
	cT = 0
	eJ = m.Env.PyDict_SetItem(m, f, n, A)
	a = m.M
	if !(cT <= eJ) {
		aX = n
		aY = cT
		aZ = j
		a0 = f
		a1 = e
		a2 = aQ
		a3 = A
		goto z
	}
	cU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cU {
		q = n
		t = ae
		goto B
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cV
	if cV != 0 {
		q = n
		t = ae
		goto B
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	q = n
	t = ae
	goto B
aM:
	K = af
	L = 0
	N = ah
	goto r
}
func Fn8356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dV, jk, b, dW, bT, dX, cM, dY, cN, dZ, cO, d0, jl, jm, cP, d1 int32
	var cQ, d2, cR, d3, bU, jn, jo, jp, jq, jr, d4, d5, cS, cT, js, cU int32
	var cV, aJ, aK, jt, ju, jv, jw, d6, q, jx, l, cW, jy, d7, jz, d8 int32
	var jA, jB, p, d9, ea, eb, jC, jD, jE, jF, ec, ed, bd, ee, al, ef int32
	var jG, eg, jH, eh, jI, jJ, C, cX, be, cY, bf, e, ei, jK, jL, bg int32
	var bh, ej, ek, cZ, c0, el, em, U, bV, am, bW, d, en, eo, ep, eq int32
	var er, jM, es, jN, et, jO, jP, an, eu, ev, ew, ex, bX, ey, ez, jQ int32
	var jR, c, eA, eB, jS, eC, jT, c1, jU, bi, eD, eE, jV, jW, jX, jY int32
	var jZ, eF, v, j0, eG, j1, eH, j2, j3, aL, j4, eI, j5, j6, c2, c3 int32
	var eJ, eK, eL, eM, bj, eN, aM, eO, aN, eP, eQ, eR, eS, eT, eU, j7 int32
	var j8, j9, ka, kb, eV, eW, kc, kd, ke, eX, kf, eY, kg, kh, aO, ki int32
	var kj, eZ, e0, kk, e1, kl, c4, km, bk, e2, e3, kn, ko, kp, e4, kq int32
	var c5, kr, bl, e5, e6, ks, kt, ku, c6, V, kv, kw, kx, ky, kz, kA int32
	var kB, e7, kC, e8, w, kD, e9, kE, fa, kF, kG, x, bY, bZ, kH, kI int32
	var kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, fb, fc, kW int32
	var kX, b0, c7, fd, fe, ff, fg, bm, fh, aP, fi, aQ, fj, fk, fl, fm int32
	var fn, fo, fp, kY, kZ, k0, fq, fr, D, k1, fs, k2, ft, k3, k4, E int32
	var fu, fv, k5, k6, c8, c9, fw, fx, fy, fz, bn, aR, fA, fB, k7, k8 int32
	var k9, la, b1, fC, fD, fE, fF, fG, fH, fI, lb, da, lc, bo, fJ, fK int32
	var ld, le, lf, fL, n, b2, fM, o, fN, lg, fO, lh, li, lj, lk, db int32
	var ll, lm, fP, fQ, ln, dc, ao, fR, lo, fS, fT, fU, lp, lq, dd, de int32
	var fV, fW, lr, aS, W, fX, F, fY, fZ, ap, aT, f0, ls, lt, G, f1 int32
	var f2, f3, lu, lv, f4, f5, f6, b3, lw, f7, df, dg, b4, H, aq, ar int32
	var lx, ly, f8, lz, dh, f9, di, ga, dj, gb, b5, dk, gc, lA, lB, lC int32
	var gd, ge, lD, as, gf, gg, gh, lE, dl, gi, lF, lG, lH, gj, gk, lI int32
	var gl, lJ, gm, lK, lL, at, gn, gp, dm, gq, gr, gs, gt, lM, lN, dn int32
	var do, gu, gv, gw, gx, bp, dp, gy, gz, aU, dq, gA, gB, gC, gD, lO int32
	var lP, lQ, gE, gF, gG, lR, lS, lT, gH, lU, gI, lV, lW, aV, lX, lY int32
	var gJ, gK, gL, gM, lZ, dr, l4, bq, gN, gO, l5, l6, l7, gP, l8, gQ int32
	var l9, gR, ma, mb, aW, mc, md, gS, gT, me, mf, X, mg, gU, mh, gV int32
	var mi, mj, y, gW, gX, mk, ml, b6, ds, gY, gZ, g0, g1, br, g2, dt int32
	var g3, mm, mn, mo, mp, b7, g4, g5, g6, g7, g8, mq, mr, z, bs, s int32
	var g9, ms, ha, mt, hb, mu, mv, Y, hc, hd, mw, he, mx, my, mz, mA int32
	var hf, mB, mC, t, du, dv, dw, hg, hh, au, I, Z, hi, mD, mE, mF int32
	var r, hj, hk, hl, mG, mH, hm, hn, ho, b8, mI, hp, hq, hr, bt, hs int32
	var ht, mJ, mK, mL, b9, dx, hu, hv, hw, hx, hy, dy, bu, hz, aX, hA int32
	var hB, hC, hD, mM, mN, mO, hE, hF, dz, dA, ca, J, av, K, mP, mQ int32
	var hG, mR, dB, hH, dC, hI, dD, hJ, dE, hK, hL, mS, mT, mU, hM, hN int32
	var aw, hO, hP, hQ, mV, dF, hR, mW, mX, mY, ax, ay, az, aA, u, mZ int32
	var hS, m0, hT, m1, m2, k, hU, hV, m3, cb, m4, m5, m6, hW, m7, hX int32
	var hY, m8, m9, na, nb, hZ, h0, nc, h1, h2, nd, h3, ne, h4, nf, h5 int32
	var ng, nh, ni, nj, nk, nl, nm, nn, no, np, dG, nq, h6, nr, h7, h8 int32
	var h9, ns, ia, ib, nt, nu, ic, nv, id, ie, nw, nx, ig, ny, ih, ii int32
	var nz, nA, ij, ik, nB, il, nC, im, nD, in, nE, nF, nG, nH, nI, nJ int32
	var nK, nL, nM, nN, A, dH, bv, nO, dI, dJ, cc, io, aa, nP, nQ, cd int32
	var dK, ip, iq, ir, is, it, iu, iv, bw, aY, ce, iw, ix, iy, iz, iA int32
	var iB, nR, nS, nT, iC, iD, iE, iF, dL, dM, dN, cf, cg, iG, iH, aB int32
	var bx, ch, iI, iJ, L, N, O, P, Q, R, S, T, aZ, a0, a1, a2 int32
	var a3, ci, cj, ck, cl, cm, cn, co, cp, iK, iL, a4, a5, a6, a7, a8 int32
	var a9, ba, ab, ac, ad, ae, af, ag, ah, ai, iM, iN, by, bz, bA, bB int32
	var bC, bD, bE, cq, cr, cs, ct, cu, cv, cw, iO, iP, bF, bG, bH, bI int32
	var bJ, bK, cx, cy, cz, cA, cB, cC, iQ, iR, bb, aj, bc, iS, iT, g int32
	var f, h, i, j, cD, iU, iV, aC, ak, aD, aE, aF, cE, iW, iX, iY int32
	var dO, dP, dQ, dR, dS, bL, bM, bN, bO, bP, iZ, i0, aG, aH, B, aI int32
	var i1, i2, i3, i4, cF, i5, i6, cG, i7, i8, cH, i9, ja, bQ, cI, nU int32
	var nV, nW, cJ, jb, jc, cK, jd, je, cL, jf, jg, jh, bR, bS int32
	var nX, nY int64
	var nZ, n0, ji, dT, n1, jj, dU, n2 float64
	_, _, _, _, _, _, _ = jp, kV, lj, mz, no, nM, nW
	dV = 0
	jk = m.G0
	b = jk - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	dW = m.G1
	nX = *(*int64)(unsafe.Add(a, uint32(dW)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(dW)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = nY
	if l3 == dV {
		goto ad
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bT < 0 {
		goto p
	}
	if bT == 0 {
		goto ad
	}
	dX = l1 + l2<<2
	switch l2 {
	case 0:
		goto br
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto bs
	default:
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	bU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bU + 105029
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bU + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bU + 27185
	jn = m.G10
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_Format(m, jo, bU+122245, b+80)
	a = m.M
q:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cK == 0 {
		goto D
	}
	jd = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < jd {
		goto D
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = je
	if je != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
D:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cL == 0 {
		goto E
	}
	jf = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < jf {
		goto E
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = jg
	if jg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
E:
	jh = m.G1
	Fn8000(m, jh+104240, 3102, jh+3548)
	a = m.M
	bR = 0
	bS = b
r:
	m.G0 = bS + 192
	return bR
p:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cJ == 0 {
		goto q
	}
	jb = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < jb {
		goto q
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = jc
	if jc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	goto q
l:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 3
	cI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cI + 105029
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cI + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cI + 27185
	nU = m.G10
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	nW = m.Env.PyErr_Format(m, nV, cI+122245, b+112)
	a = m.M
	goto p
bu:
	bQ = aK + 2
	goto l
bv:
	bQ = aK + 3
	goto l
bw:
	bQ = l2 + cT
	goto l
s:
	q = *(*int32)(unsafe.Add(a, uint32(b)+168))
	jx = *(*int32)(unsafe.Add(a, uint32(b)+164))
	l = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cW
	jy = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[200])))
	jz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(jz)+72))
	if d8 == cW {
		goto bx
	}
	jA = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, l, d7)
	a = m.M
	p = jA
by:
	d9 = 3105
	ea = 0
	if p != 0 {
		goto bz
	}
	eb = 0
	g = eb
	f = b
	h = eb
	i = ea
	j = d9
a:
	cD = *(*int32)(unsafe.Add(a, uint32(f)+176))
	if cD == 0 {
		aC = g
		ak = f
		aD = h
		aE = i
		aF = j
		goto e
	}
	iU = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < iU {
		aC = g
		ak = f
		aD = h
		aE = i
		aF = j
		goto e
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = iV
	if iV != 0 {
		aC = g
		ak = f
		aD = h
		aE = i
		aF = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	aC = g
	ak = f
	aD = h
	aE = i
	aF = j
e:
	cE = *(*int32)(unsafe.Add(a, uint32(ak)+172))
	if cE == 0 {
		goto F
	}
	iW = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < iW {
		goto F
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = iX
	if iX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
F:
	iY = m.G1
	Fn8000(m, iY+104240, aF, iY+3548)
	a = m.M
	dO = 0
	dP = aC
	dQ = ak
	dR = aD
	dS = aE
bA:
	if dS == 0 {
		aG = dO
		aH = dP
		B = dQ
		aI = dR
		goto G
	}
	bL = dO
	bM = dP
	bN = dQ
	bO = dR
	bP = dS
ag:
	iZ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < iZ {
		aG = bL
		aH = bM
		B = bN
		aI = bO
		goto G
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = i0
	if i0 != 0 {
		aG = bL
		aH = bM
		B = bN
		aI = bO
		goto G
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	aG = bL
	aH = bM
	B = bN
	aI = bO
G:
	if aH == 0 {
		goto H
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < i1 {
		goto H
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = i2
	if i2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
H:
	if aI == 0 {
		goto I
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < i3 {
		goto I
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = i4
	if i4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
I:
	cF = *(*int32)(unsafe.Add(a, uint32(B)+160))
	if cF == 0 {
		goto J
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < i5 {
		goto J
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = i6
	if i6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
J:
	cG = *(*int32)(unsafe.Add(a, uint32(B)+164))
	if cG == 0 {
		goto K
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < i7 {
		goto K
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = i8
	if i8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
K:
	cH = *(*int32)(unsafe.Add(a, uint32(B)+168))
	if cH == 0 {
		bR = aG
		bS = B
		goto r
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < i9 {
		bR = aG
		bS = B
		goto r
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = ja
	if ja != 0 {
		bR = aG
		bS = B
		goto r
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	bR = aG
	bS = B
	goto r
ah:
	d4 = 3
	d5 = l2 & d4
	if d5 == d4 {
		cV = l2
		goto bB
	}
	cS = b + 160 + l2<<2
	cT = 0
bC:
	js = *(*int32)(unsafe.Add(a, uint32(cS)))
	if js == 0 {
		goto bw
	}
	cU = cT + 1
	if d5^cU != 3 {
		cS = cS + 4
		cT = cU
		goto bC
	}
	cV = l2 + cU
bB:
	if uint32(l2) < 3 {
		goto s
	}
	aJ = b + 160 + cV<<2
	aK = cV
bD:
	jt = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if jt == 0 {
		bQ = aK
		goto l
	}
	ju = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	if ju != 0 {
		goto bE
	}
	bQ = aK + 1
	goto l
br:
	jq = m.G1
	jr = Fn8137(m, l3, dX, b+144, b+160, l2, bT, jq+105029)
	a = m.M
	if jr < 0 {
		goto p
	}
	goto ah
ad:
	if l2 != 3 {
		goto bt
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l1)))
	d1 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < d1 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = d1 + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < d2 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = d2 + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < d3 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = d3 + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cR
	goto s
ae:
	cO = *(*int32)(unsafe.Add(a, uint32(l1)))
	d0 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < d0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = d0 + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cO
	jl = m.G1
	jm = Fn8137(m, l3, dX, b+144, b+160, l2, bT, jl+105029)
	a = m.M
	if jm < 0 {
		goto p
	}
	if 2 < uint32(l2) {
		goto s
	}
	goto ah
af:
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < dZ {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = dZ + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cN
	goto ae
bs:
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < dY {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = dY + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cM
	goto af
bE:
	jv = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	if jv == 0 {
		goto bu
	}
	jw = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	if jw == 0 {
		goto bv
	}
	d6 = aK + 4
	if d6 != 3 {
		aJ = aJ + 16
		aK = d6
		goto bD
	}
	goto s
bx:
	jB = m.Env.PyObject_GetAttr(m, l, d7)
	a = m.M
	p = jB
	goto by
bz:
	jC = m.G22
	if p == jC {
		goto ai
	}
	jD = m.G21
	if p == jD {
		goto ai
	}
	jE = m.G5
	if p != jE {
		goto bL
	}
ai:
	jF = m.G22
	ee = base.B2i32(p == jF)
bM:
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if ee != 0 {
		goto bN
	}
	if 1073741823 < al {
		goto aj
	}
	ef = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ef
	if ef != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aj:
	jG = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[200])))
	jH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(jH)+72))
	if eh == 0 {
		goto bO
	}
	jI = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, q, eg)
	a = m.M
	C = jI
bP:
	cX = 0
	if C == cX {
		g = cX
		f = b
		h = cX
		i = ea
		j = d9
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < be {
		bf = C
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = be + 1
	if be == 1073741823 {
		bf = C
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = be
	if be == 0 {
		cY = C
		goto ak
	}
	e = C
al:
	ei = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ei {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ei + 1
bQ:
	jK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jL = m.G27
	if jK == jL {
		goto bR
	}
	U = 0
	bV = b + 148
	am = q
	bW = -2147483647
L:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jx
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = U
	d = Fn7993(m, am, bV, bW)
	a = m.M
	if U == 0 {
		goto M
	}
	en = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < en {
		goto M
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eo
	if eo != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
M:
	ep = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ep {
		goto am
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eq
	if eq != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
am:
	er = 0
	if d != 0 {
		goto bS
	}
	g = 0
	f = b
	h = er
	i = e
	j = 3106
	goto a
f:
	iS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < iS {
		goto an
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = iT
	if iT != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
an:
	g = d
	f = b
	h = bb
	i = e
	j = bc
	goto a
ao:
	iQ = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < iQ {
		g = cx
		f = cy
		h = cz
		i = cA
		j = cB
		goto a
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = iR
	if iR != 0 {
		g = cx
		f = cy
		h = cz
		i = cA
		j = cB
		goto a
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	g = cx
	f = cy
	h = cz
	i = cA
	j = cB
	goto a
t:
	if bK == 0 {
		g = bF
		f = bG
		h = bH
		i = bI
		j = bJ
		goto a
	}
	cx = bF
	cy = bG
	cz = bH
	cA = bI
	cB = bJ
	cC = bK
	goto ao
ap:
	iO = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < iO {
		bF = cq
		bG = cr
		bH = cs
		bI = ct
		bJ = cv
		bK = cw
		goto t
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = iP
	if iP != 0 {
		bF = cq
		bG = cr
		bH = cs
		bI = ct
		bJ = cv
		bK = cw
		goto t
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	bF = cq
	bG = cr
	bH = cs
	bI = ct
	bJ = cv
	bK = cw
	goto t
u:
	if bC == 0 {
		bF = by
		bG = bz
		bH = bA
		bI = bB
		bJ = bD
		bK = bE
		goto t
	}
	cq = by
	cr = bz
	cs = bA
	ct = bB
	cu = bC
	cv = bD
	cw = bE
	goto ap
g:
	iM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iM {
		by = ab
		bz = ac
		bA = ad
		bB = ae
		bC = af
		bD = ag
		bE = ah
		goto u
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = iN
	if iN != 0 {
		by = ab
		bz = ac
		bA = ad
		bB = ae
		bC = af
		bD = ag
		bE = ah
		goto u
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	by = ab
	bz = ac
	bA = ad
	bB = ae
	bC = af
	bD = ag
	bE = ah
	goto u
n:
	if ba == 0 {
		by = a4
		bz = b
		bA = a5
		bB = a6
		bC = a7
		bD = a8
		bE = a9
		goto u
	}
	ab = a4
	ac = b
	ad = a5
	ae = a6
	af = a7
	ag = a8
	ah = a9
	ai = ba
	goto g
aq:
	iK = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < iK {
		a4 = cj
		a5 = ck
		a6 = cl
		a7 = cm
		a8 = cn
		a9 = co
		ba = cp
		goto n
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = iL
	if iL != 0 {
		a4 = cj
		a5 = ck
		a6 = cl
		a7 = cm
		a8 = cn
		a9 = co
		ba = cp
		goto n
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	a4 = cj
	a5 = ck
	a6 = cl
	a7 = cm
	a8 = cn
	a9 = co
	ba = cp
	goto n
h:
	ci = aZ
	cj = d
	ck = a0
	cl = e
	cm = a1
	cn = a2
	co = 0
	cp = a3
	goto aq
b:
	if L != 0 {
		ci = L
		cj = N
		ck = O
		cl = P
		cm = Q
		cn = R
		co = S
		cp = T
		goto aq
	}
	a4 = N
	a5 = O
	a6 = P
	a7 = Q
	a8 = R
	a9 = S
	ba = T
	goto n
bL:
	ec = 0
	ed = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if ec <= ed {
		ee = ed
		goto bM
	}
	bd = 0
	L = p
	N = bd
	O = bd
	P = bd
	Q = bd
	R = 3105
	S = ec
	T = bd
	goto b
m:
	e = bf
	goto al
ak:
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
	bf = cY
	goto m
bN:
	if 1073741823 < al {
		bf = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = al + 1
	if al == 1073741823 {
		bf = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		e = p
		goto al
	}
	cY = p
	goto ak
bO:
	jJ = m.Env.PyObject_GetAttr(m, q, eg)
	a = m.M
	C = jJ
	goto bP
bR:
	bg = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ej {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = ej + 1
bT:
	ek = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ek {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = ek + 1
bU:
	cZ = 2
	c0 = b + 144
	el = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < el {
		U = bh
		bV = c0
		am = bg
		bW = cZ
		goto L
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = em
	if em != 0 {
		U = bh
		bV = c0
		am = bg
		bW = cZ
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	U = bh
	bV = c0
	am = bg
	bW = cZ
	goto L
bS:
	jM = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[200])))
	jN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	et = *(*int32)(unsafe.Add(a, uint32(jN)+72))
	if et == 0 {
		goto bV
	}
	jO = m.T0[et].(func(*base.Module, int32, int32) int32)(m, q, es)
	a = m.M
	an = jO
bW:
	if an != 0 {
		goto bX
	}
	g = d
	f = b
	h = er
	i = e
	j = 3107
	goto a
bV:
	jP = m.Env.PyObject_GetAttr(m, q, es)
	a = m.M
	an = jP
	goto bW
bX:
	eu = 0
	ev = Fn8187(m, e, an)
	a = m.M
	if !(eu <= ev) {
		bb = eu
		aj = an
		bc = 3107
		goto f
	}
	ew = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ew {
		goto ar
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ex
	if ex != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ar:
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if ev == 0 {
		goto bY
	}
	ey = 0
	if bX <= 1073741823 {
		goto bZ
	}
	bL = d
	bM = d
	bN = b
	bO = ey
	bP = e
	goto ag
bY:
	if 1073741823 < bX {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bX + 1
b0:
	ez = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jQ
	jR = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	c = m.Env.PyObject_VectorcallMethod(m, jR, b+144, int32(-2147483646), int32(0))
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eA {
		goto as
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eB
	if eB != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	if c != 0 {
		goto b1
	}
	g = d
	f = b
	h = 0
	i = e
	j = 3109
	goto a
bZ:
	*(*int32)(unsafe.Add(a, uint32(d))) = bX + 1
	bL = d
	bM = d
	bN = b
	bO = ey
	bP = e
	goto ag
b1:
	jS = m.G5
	if c != jS {
		goto v
	}
	eC = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[203])))
	c1 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[204])))
	jU = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, jT, c1, jU)
	a = m.M
	if bi == 0 {
		goto b2
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eD {
		v = bi
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = eD + 1
	v = bi
at:
	j0 = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[201])))
	j1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(j1)+72))
	if eH == 0 {
		goto b3
	}
	j2 = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, l, eG)
	a = m.M
	aL = j2
b4:
	j4 = m.G5
	if aL != 0 {
		goto b5
	}
	eI = 0
	aZ = v
	a0 = j4
	a1 = eI
	a2 = 3111
	a3 = eI
	goto h
v:
	kc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(kc)+87)))
	if kd&32 == 0 {
		goto i
	}
	ke = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[201])))
	kf = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(kf)+72))
	if eY == 0 {
		goto b6
	}
	kg = m.T0[eY].(func(*base.Module, int32, int32) int32)(m, l, eX)
	a = m.M
	aO = kg
b7:
	if aO != 0 {
		goto b8
	}
	g = d
	f = b
	h = c
	i = e
	j = 3113
	goto a
b2:
	eE = m.Env.PyErr_Occurred(m)
	a = m.M
	if eE == 0 {
		goto au
	}
	jV = m.G13
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	jX = m.G5
	jY = m.Env.PyErr_GivenExceptionMatches(m, eE, jW)
	a = m.M
	if jY != 0 {
		goto b9
	}
	g = d
	f = b
	h = jX
	i = e
	j = 3111
	goto a
au:
	jZ = m.G5
	eF = Fn8003(m, c1)
	a = m.M
	if eF != 0 {
		v = eF
		goto at
	}
	g = d
	f = b
	h = jZ
	i = e
	j = 3111
	goto a
b9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
b3:
	j3 = m.Env.PyObject_GetAttr(m, l, eG)
	a = m.M
	aL = j3
	goto b4
b5:
	j5 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	j6 = m.G27
	if j5 == j6 {
		goto ca
	}
	bj = v
	eN = b + 148
	aM = 0
	eO = -2147483647
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aM
	aN = Fn7993(m, bj, eN, eO)
	a = m.M
	if aM == 0 {
		goto N
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eP {
		goto N
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eQ
	if eQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
N:
	eR = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eR {
		goto av
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eS
	if eS != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
av:
	eT = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eT {
		goto aw
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = eU
	if eU != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aw:
	j7 = m.G5
	if aN != 0 {
		goto cc
	}
	g = d
	f = b
	h = j7
	i = e
	j = 3111
	goto a
ca:
	c2 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < eJ {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = eJ + 1
cd:
	eK = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < eK {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = eK + 1
ce:
	eL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eL {
		goto ax
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eM
	if eM != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ax:
	bj = c2
	eN = b + 144
	aM = c3
	eO = 2
	goto cb
cc:
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[201])))
	ka = m.Env.PyObject_SetItem(m, d, j9, aN)
	a = m.M
	kb = m.G5
	if !(0 <= ka) {
		bb = kb
		aj = aN
		bc = 3111
		goto f
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eV {
		goto v
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eW
	if eW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto v
w:
	bx = 0
	ch = 3121
	if aB == bx {
		L = n
		N = d
		O = c
		P = e
		Q = o
		R = ch
		S = F
		T = bx
		goto b
	}
	iI = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iI {
		L = n
		N = d
		O = c
		P = e
		Q = o
		R = ch
		S = F
		T = bx
		goto b
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = iJ
	if iJ != 0 {
		L = n
		N = d
		O = c
		P = e
		Q = o
		R = ch
		S = F
		T = bx
		goto b
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	L = n
	N = d
	O = c
	P = e
	Q = o
	R = ch
	S = F
	T = bx
	goto b
ay:
	iG = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < iG {
		aB = cf
		goto w
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = iH
	if iH != 0 {
		aB = cf
		goto w
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	aB = cf
	goto w
az:
	if dN == 0 {
		aB = dM
		goto w
	}
	cf = dM
	cg = dN
	goto ay
O:
	dM = G
	dN = dL
	goto az
i:
	lR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(lR)+87)))
	if lS&2 == 0 {
		goto d
	}
	lT = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[201])))
	lU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(lU)+72))
	if gI == 0 {
		goto cf
	}
	lV = m.T0[gI].(func(*base.Module, int32, int32) int32)(m, l, gH)
	a = m.M
	aV = lV
cg:
	if aV != 0 {
		goto ch
	}
	g = d
	f = b
	h = c
	i = e
	j = 3126
	goto a
b6:
	kh = m.Env.PyObject_GetAttr(m, l, eX)
	a = m.M
	aO = kh
	goto b7
b8:
	ki = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+84))
	eZ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eZ {
		goto aA
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = e0
	if e0 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aA:
	kk = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[203])))
	if kj&33554432 == 0 {
		goto ci
	}
	kl = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[205])))
	km = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, e1, c4, km)
	a = m.M
	if bk == 0 {
		goto cj
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < e2 {
		D = bk
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = e2 + 1
	D = bk
aB:
	k1 = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[206])))
	k2 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(k2)+72))
	if ft == 0 {
		goto ck
	}
	k3 = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, D, fs)
	a = m.M
	E = k3
cl:
	if E != 0 {
		goto cm
	}
	cq = d
	cr = b
	cs = c
	ct = e
	cu = D
	cv = 3114
	cw = 0
	goto ap
aC:
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
	goto i
ci:
	kq = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[204])))
	kr = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, e1, c5, kr)
	a = m.M
	if bl == 0 {
		goto cn
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < e5 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = e5 + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bl
	V = bl
cp:
	kv = m.G5
	if c != kv {
		goto cq
	}
	kw = m.G1
	kx = m.G10
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	m.Env.PyErr_SetString(m, ky, kw+61584)
	a = m.M
	kz = m.G5
	g = d
	f = b
	h = kz
	i = e
	j = 3124
	goto a
cj:
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 == 0 {
		goto aD
	}
	kn = m.G13
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_GivenExceptionMatches(m, e3, ko)
	a = m.M
	if kp != 0 {
		goto cr
	}
	g = d
	f = b
	h = c
	i = e
	j = 3114
	goto a
aD:
	e4 = Fn8003(m, c4)
	a = m.M
	if e4 != 0 {
		D = e4
		goto aB
	}
	g = d
	f = b
	h = c
	i = e
	j = 3114
	goto a
cr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
P:
	aC = d
	ak = b
	aD = c
	aE = e
	aF = 3124
	goto e
cn:
	e6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e6 == 0 {
		goto aE
	}
	ks = m.G13
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	ku = m.Env.PyErr_GivenExceptionMatches(m, e6, kt)
	a = m.M
	if ku != 0 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	goto P
aE:
	c6 = Fn8003(m, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c6
	if c6 == 0 {
		goto P
	}
	V = c6
	goto cp
cs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
cq:
	kA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kB = m.G9
	if kA != kB {
		goto ct
	}
	e7 = m.Env.PyDict_Copy(m, c)
	a = m.M
	if e7 != 0 {
		w = e7
		goto aF
	}
	g = d
	f = b
	h = c
	i = e
	j = 3124
	goto a
aF:
	kD = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[201])))
	kE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(kE)+72))
	if fa == 0 {
		goto cu
	}
	kF = m.T0[fa].(func(*base.Module, int32, int32) int32)(m, l, e9)
	a = m.M
	x = kF
cv:
	bY = 3124
	bZ = 0
	if x != 0 {
		goto cw
	}
	ab = d
	ac = b
	ad = c
	ae = e
	af = bZ
	ag = bY
	ah = 0
	ai = w
	goto g
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	kC = m.G9
	e8 = Fn7993(m, kC, b+148, -2147483647)
	a = m.M
	if e8 != 0 {
		w = e8
		goto aF
	}
	g = d
	f = b
	h = c
	i = e
	j = 3124
	goto a
cu:
	kG = m.Env.PyObject_GetAttr(m, l, e9)
	a = m.M
	x = kG
	goto cv
cw:
	kH = m.G5
	if x == kH {
		kI = m.G1
		kJ = m.G10
		kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
		m.Env.PyErr_SetString(m, kK, kI+61584)
		a = m.M
		kL = m.G5
		ab = d
		ac = b
		ad = c
		ae = e
		af = bZ
		ag = bY
		ah = kL
		ai = w
		goto g
	}
	kM = m.Env.PyDict_Update(m, w, x)
	a = m.M
	if -1 < kM {
		goto cx
	}
	kN = m.G4
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = m.Env.PyErr_ExceptionMatches(m, kO)
	a = m.M
	if kP == 0 {
		ab = d
		ac = b
		ad = c
		ae = e
		af = bZ
		ag = bY
		ah = x
		ai = w
		goto g
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kR
	kS = m.G1
	kT = m.G10
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = m.Env.PyErr_Format(m, kU, kS+54983, b+48)
	a = m.M
	ab = d
	ac = b
	ad = c
	ae = e
	af = bZ
	ag = bY
	ah = x
	ai = w
	goto g
cx:
	fb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fb {
		goto aG
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fc
	if fc != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aG:
	kW = *(*int32)(unsafe.Add(a, uint32(V)+4))
	kX = m.G27
	if kW == kX {
		goto cy
	}
	bm = V
	fh = b + 148
	aP = 0
	fi = -2147483647
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aP
	aQ = Fn7993(m, bm, fh, fi)
	a = m.M
	if aP == 0 {
		goto Q
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fj {
		goto Q
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fk
	if fk != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
Q:
	fl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fl {
		goto aH
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fm
	if fm != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aH:
	fn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fn {
		goto aI
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fo
	if fo != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aI:
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fp
	if aQ == fp {
		goto P
	}
	kY = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[201])))
	k0 = m.Env.PyObject_SetItem(m, d, kZ, aQ)
	a = m.M
	if 0 <= k0 {
		goto cA
	}
	bb = c
	aj = aQ
	bc = 3124
	goto f
cy:
	b0 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < fd {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = fd + 1
cB:
	fe = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < fe {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = fe + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b0
	ff = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ff {
		goto aJ
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fg
	if fg != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aJ:
	bm = b0
	fh = b + 144
	aP = c7
	fi = 2
	goto cz
cA:
	fq = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fq {
		goto i
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fr
	if fr != 0 {
		goto i
	}
	gG = aQ
	goto aC
ck:
	k4 = m.Env.PyObject_GetAttr(m, D, fs)
	a = m.M
	E = k4
	goto cl
cm:
	fu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fu {
		goto aK
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fv
	if fv != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aK:
	k5 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	k6 = m.G27
	if k5 == k6 {
		goto cD
	}
	bn = E
	aR = 0
	fA = b + 148
	fB = -2147483646
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aR
	k7 = m.G60
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k8
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = la
	b1 = Fn7993(m, bn, fA, fB)
	a = m.M
	if aR == 0 {
		goto R
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fC {
		goto R
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fD
	if fD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
R:
	fE = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fE {
		goto aL
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fF
	if fF != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aL:
	if b1 != 0 {
		goto cF
	}
	g = d
	f = b
	h = c
	i = e
	j = 3114
	goto a
cD:
	c8 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fw = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < fw {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = fw + 1
cG:
	fx = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < fx {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = fx + 1
cH:
	fy = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fy {
		goto aM
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fz
	if fz != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aM:
	bn = c8
	aR = c9
	fA = b + 144
	fB = 3
	goto cE
cF:
	fG = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < fG {
		goto aN
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = fH
	if fH != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aN:
	fI = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[203])))
	da = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[204])))
	lc = *(*int32)(unsafe.Add(a, uint32(da)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, lb, da, lc)
	a = m.M
	if bo == 0 {
		goto cI
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fJ {
		n = bo
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = fJ + 1
	n = bo
aO:
	b2 = 3121
	fM = 0
	o = m.Env.PyList_New(m, fM)
	a = m.M
	if o != 0 {
		goto cJ
	}
	aZ = n
	a0 = c
	a1 = 0
	a2 = b2
	a3 = fM
	goto h
cI:
	fK = m.Env.PyErr_Occurred(m)
	a = m.M
	if fK == 0 {
		goto aP
	}
	ld = m.G13
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = m.Env.PyErr_GivenExceptionMatches(m, fK, le)
	a = m.M
	if lf != 0 {
		goto cK
	}
	g = d
	f = b
	h = c
	i = e
	j = 3120
	goto a
aP:
	fL = Fn8003(m, da)
	a = m.M
	if fL != 0 {
		n = fL
		goto aO
	}
	g = d
	f = b
	h = c
	i = e
	j = 3120
	goto a
cK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aP
cJ:
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fN
	lg = m.G5
	if c == lg {
		fO = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = fO + 22721
		lh = m.G4
		li = *(*int32)(unsafe.Add(a, uint32(lh)))
		lj = m.Env.PyErr_Format(m, li, fO+122409, b+64)
		a = m.M
		lk = m.G5
		aZ = n
		a0 = lk
		a1 = o
		a2 = b2
		a3 = fN
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ll = m.G9
	lm = m.G1
	if db == ll {
		goto cL
	}
	fP = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[208])))
	fQ = m.G33
	ln = base.B2i32(db == fQ)
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ln
	if db == fQ {
		goto aQ
	}
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dc
	if fP == dc {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	ao = m.Env.PyObject_VectorcallMethod(m, fP, b+144, int32(-2147483647), int32(0))
	a = m.M
	if ao != 0 {
		goto cN
	}
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fR
	aZ = n
	a0 = c
	a1 = o
	a2 = b2
	a3 = fR
	goto h
aR:
	fY = 0
	fZ = fX
	ap = fY
	aT = fY
cO:
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = f0
	ls = *(*int32)(unsafe.Add(a, uint32(b)+184))
	lt = Fn8157(m, F, ls, b+188, f0, b+176, fZ)
	a = m.M
	switch lt + 1 {
	case 0:
		dM = ap
		dN = aT
		goto az
	case 1:
		goto cP
	default:
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ap == 0 {
		goto S
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < f1 {
		goto S
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = f2
	if f2 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
S:
	f3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	lu = m.G28
	if f3 == lu {
		goto cQ
	}
	lv = m.G29
	if f3 != lv {
		goto cR
	}
cQ:
	f4 = 0
	f5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < f5 {
		df = G
		dg = f4
		b4 = f4
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = f5 + 1
	f6 = 0
	df = G
	dg = f6
	b4 = f6
aS:
	H = df
	aq = dg
	ar = aT
cS:
	if b4 != 0 {
		goto cT
	}
	lx = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ly = m.G28
	f8 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if lx != ly {
		goto cU
	}
	if f8 <= aq {
		goto x
	}
	lz = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(lz+aq<<2)))
	f9 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if f9 < 1073741824 {
		dj = dh
		gb = f9
		goto aT
	}
	b5 = dh
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b5
	as = b5
	gf = aq + 1
cV:
	if ar == 0 {
		goto T
	}
	gg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gg {
		goto T
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gh
	if gh != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	lE = *(*int32)(unsafe.Add(a, uint32(o)+16))
	dl = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if lE <= dl {
		goto cW
	}
	gi = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gi {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = gi + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = dl + 1
	lF = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(lF+dl<<2))) = as
cY:
	lH = *(*int32)(unsafe.Add(a, uint32(b)+176))
	H = lH
	aq = gf
	ar = as
	goto cS
aV:
	fX = 0
	F = ao
	goto aR
j:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = W
	if W != 0 {
		fX = aS
		F = W
		goto aR
	}
	aZ = n
	a0 = c
	a1 = o
	a2 = b2
	a3 = 0
	goto h
cM:
	lr = m.Env.PyObject_GetIter(m, c)
	a = m.M
	aS = dc
	W = lr
	goto j
cN:
	fU = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	lp = m.G29
	if fU == lp {
		goto aV
	}
	lq = m.G28
	if fU == lq {
		goto aV
	}
	dd = m.Env.PyObject_GetIter(m, ao)
	a = m.M
	de = 0
	fV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fV {
		aS = de
		W = dd
		goto j
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fW
	if fW != 0 {
		aS = de
		W = dd
		goto j
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	aS = de
	W = dd
	goto j
aQ:
	lo = m.Env.PyDict_Size(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = lo
	fS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fS {
		aS = 1
		W = c
		goto j
	}
	fT = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = fS + fT
	aS = fT
	W = c
	goto j
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 1
	goto aQ
cP:
	gj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gj {
		goto aW
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gk
	if gk != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aW:
	Fn7968(m, aT)
	a = m.M
	Fn7968(m, ap)
	a = m.M
	lI = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[201])))
	lJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(lJ)+72))
	if gm == 0 {
		goto cZ
	}
	lK = m.T0[gm].(func(*base.Module, int32, int32) int32)(m, l, gl)
	a = m.M
	at = lK
c0:
	gn = 0
	gp = 3121
	if at != 0 {
		goto c1
	}
	L = n
	N = d
	O = c
	P = e
	Q = o
	R = gp
	S = 0
	T = gn
	goto b
cR:
	b3 = m.Env.PyObject_GetIter(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b3
	if b3 == 0 {
		dL = aT
		goto O
	}
	lw = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(lw)+112))
	if f7 == 0 {
		dL = aT
		goto O
	}
	df = b3
	dg = -1
	b4 = f7
	goto aS
x:
	gd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gd {
		goto aX
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ge
	if ge != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aX:
	lD = *(*int32)(unsafe.Add(a, uint32(b)+180))
	fZ = lD
	ap = G
	aT = ar
	goto cO
cT:
	dk = m.T0[b4].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dk
	if dk != 0 {
		as = dk
		gf = aq
		goto cV
	}
	gc = m.Env.PyErr_Occurred(m)
	a = m.M
	if gc == 0 {
		goto x
	}
	lA = m.G18
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = Fn8024(m, gc, lB)
	a = m.M
	if lC == 0 {
		dL = ar
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
aT:
	*(*int32)(unsafe.Add(a, uint32(dj))) = gb + 1
	b5 = dj
	goto aU
cU:
	if f8 <= aq {
		goto x
	}
	di = *(*int32)(unsafe.Add(a, uint32(H+aq<<2+16)))
	ga = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < ga {
		b5 = di
		goto aU
	}
	dj = di
	gb = ga
	goto aT
cW:
	lG = m.Env.PyList_Append(m, o, as)
	a = m.M
	if lG == 0 {
		goto cY
	}
	cf = G
	cg = as
	goto ay
cZ:
	lL = m.Env.PyObject_GetAttr(m, l, gl)
	a = m.M
	at = lL
	goto c0
c1:
	dm = m.Env.PyNumber_Add(m, o, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dm
	if dm == 0 {
		L = n
		N = d
		O = c
		P = e
		Q = o
		R = gp
		S = at
		T = gn
		goto b
	}
	gq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gq {
		goto aY
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gr
	if gr != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aY:
	gs = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gs {
		goto aZ
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gt
	if gt != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aZ:
	lM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lN = m.G27
	if lM == lN {
		goto c2
	}
	bp = n
	dp = 0
	gy = -2147483647
	gz = b + 148
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dp
	aU = Fn7993(m, bp, gz, gy)
	a = m.M
	Fn7968(m, dp)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(b)+176))
	gA = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < gA {
		goto a0
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = gB
	if gB != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	gC = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gC {
		goto a1
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gD
	if gD != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
a1:
	if aU != 0 {
		goto c4
	}
	g = d
	f = b
	h = c
	i = e
	j = 3120
	goto a
c2:
	dn = *(*int32)(unsafe.Add(a, uint32(n)+8))
	do = *(*int32)(unsafe.Add(a, uint32(n)+12))
	gu = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < gu {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = gu + 1
c5:
	gv = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < gv {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = gv + 1
c6:
	gw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gw {
		goto a2
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gx
	if gx != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a2:
	bp = dn
	dp = do
	gy = 2
	gz = b + 144
	goto c3
c4:
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[201])))
	lQ = m.Env.PyObject_SetItem(m, d, lP, aU)
	a = m.M
	if !(0 <= lQ) {
		bb = c
		aj = aU
		bc = 3120
		goto f
	}
	gE = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gE {
		goto i
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gF
	if gF != 0 {
		goto i
	}
	gG = aU
	goto aC
o:
	aZ = k
	a0 = c
	a1 = 0
	a2 = 3127
	a3 = u
	goto h
d:
	iF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iF {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iF + 1
c7:
	dO = d
	dP = d
	dQ = b
	dR = c
	dS = e
	goto bA
cf:
	lW = m.Env.PyObject_GetAttr(m, l, gH)
	a = m.M
	aV = lW
	goto cg
ch:
	lX = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+84))
	gJ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gJ {
		goto a3
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gK
	if gK != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
a3:
	if lY&33554432 == 0 {
		goto c8
	}
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gL
	gM = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[203])))
	dr = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[204])))
	l4 = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, lZ, dr, l4)
	a = m.M
	if bq == gL {
		goto c9
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gN {
		u = bq
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = gN + 1
	u = bq
a4:
	mZ = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[201])))
	m0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(m0)+72))
	if hT == 0 {
		goto da
	}
	m1 = m.T0[hT].(func(*base.Module, int32, int32) int32)(m, l, hS)
	a = m.M
	k = m1
db:
	if k != 0 {
		goto dc
	}
	hU = 0
	ab = d
	ac = b
	ad = c
	ae = e
	af = hU
	ag = 3127
	ah = hU
	ai = u
	goto g
a5:
	m.Env.X_Py_Dealloc(m, iE)
	a = m.M
	goto d
c8:
	l8 = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[201])))
	l9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(l9)+72))
	if gR == 0 {
		goto dd
	}
	ma = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, l, gQ)
	a = m.M
	aW = ma
de:
	if aW != 0 {
		goto df
	}
	g = d
	f = b
	h = c
	i = e
	j = 3128
	goto a
c9:
	gO = m.Env.PyErr_Occurred(m)
	a = m.M
	if gO == 0 {
		goto a6
	}
	l5 = m.G13
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	l7 = m.Env.PyErr_GivenExceptionMatches(m, gO, l6)
	a = m.M
	if l7 != 0 {
		goto dg
	}
	g = d
	f = b
	h = c
	i = e
	j = 3127
	goto a
a6:
	gP = Fn8003(m, dr)
	a = m.M
	if gP != 0 {
		u = gP
		goto a4
	}
	g = d
	f = b
	h = c
	i = e
	j = 3127
	goto a
dg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a6
dd:
	mb = m.Env.PyObject_GetAttr(m, l, gQ)
	a = m.M
	aW = mb
	goto de
df:
	mc = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	md = *(*int32)(unsafe.Add(a, uint32(mc)+84))
	gS = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gS {
		goto a7
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gT
	if gT != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
a7:
	if md&536870912 == 0 {
		goto d
	}
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[205])))
	X = Fn7987(m, mf)
	a = m.M
	if X == 0 {
		g = d
		f = b
		h = c
		i = e
		j = 3129
		goto a
	}
	mg = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[206])))
	mh = *(*int32)(unsafe.Add(a, uint32(X)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(mh)+72))
	if gV == 0 {
		goto dh
	}
	mi = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, X, gU)
	a = m.M
	y = mi
di:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = y
	if y != 0 {
		goto dj
	}
	cx = d
	cy = b
	cz = c
	cA = e
	cB = 3129
	cC = X
	goto ao
dh:
	mj = m.Env.PyObject_GetAttr(m, X, gU)
	a = m.M
	y = mj
	goto di
dj:
	gW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gW {
		goto a8
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gX
	if gX != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a8:
	mk = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ml = m.G27
	if mk == ml {
		goto dk
	}
	br = y
	g2 = b + 148
	dt = 0
	g3 = -2147483646
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dt
	mm = m.G60
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = mn
	mo = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mp
	b7 = Fn7993(m, br, g2, g3)
	a = m.M
	Fn7968(m, dt)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < g4 {
		goto a9
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = g5
	if g5 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	if b7 != 0 {
		goto dm
	}
	aC = d
	ak = b
	aD = c
	aE = e
	aF = 3129
	goto e
dk:
	b6 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(y)+12))
	gY = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < gY {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = gY + 1
dn:
	gZ = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gZ {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = gZ + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b6
	g0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < g0 {
		goto ba
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = g1
	if g1 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ba:
	br = b6
	g2 = b + 144
	dt = ds
	g3 = 3
	goto dl
dm:
	g6 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < g6 {
		goto bb
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = g7
	if g7 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
bb:
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = g8
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[204])))
	z = Fn7987(m, mr)
	a = m.M
	if z == 0 {
		aC = d
		ak = b
		aD = c
		aE = e
		aF = 3135
		goto e
	}
	bs = 0
	s = m.Env.PyList_New(m, bs)
	a = m.M
	if s == bs {
		ax = bs
		ay = bs
		az = g8
		aA = bs
		goto k
	}
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g9
	ms = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[201])))
	mt = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(mt)+72))
	if hb == g9 {
		goto dp
	}
	mu = m.T0[hb].(func(*base.Module, int32, int32) int32)(m, l, ha)
	a = m.M
	Y = mu
dq:
	hc = 0
	if Y != 0 {
		goto dr
	}
	hd = 0
	du = hc
	dv = hd
	dw = hd
bc:
	ax = du
	ay = 0
	az = dv
	aA = dw
k:
	Fn7968(m, aA)
	a = m.M
	Fn7968(m, ay)
	a = m.M
	L = ax
	N = d
	O = c
	P = e
	Q = az
	R = 3136
	S = s
	T = z
	goto b
dp:
	mv = m.Env.PyObject_GetAttr(m, l, ha)
	a = m.M
	Y = mv
	goto dq
ds:
	hg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hg {
		goto bd
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hh
	if hh != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bd:
	au = 0
	I = au
	Z = au
U:
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hi
	mD = *(*int32)(unsafe.Add(a, uint32(b)+188))
	mE = *(*int32)(unsafe.Add(a, uint32(b)+180))
	mF = Fn8157(m, t, mD, b+184, hi, b+172, mE)
	a = m.M
	switch mF + 1 {
	case 0:
		ax = t
		ay = I
		az = au
		aA = Z
		goto k
	case 1:
		goto dt
	default:
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if I == 0 {
		goto V
	}
	hj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hj {
		goto V
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hk
	if hk != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
V:
	hl = *(*int32)(unsafe.Add(a, uint32(r)+4))
	mG = m.G28
	if hl == mG {
		goto du
	}
	mH = m.G29
	if hl != mH {
		goto dv
	}
du:
	hm = 0
	hn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hn {
		dz = r
		dA = hm
		ca = hm
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = hn + 1
	ho = 0
	dz = r
	dA = ho
	ca = ho
be:
	J = dz
	av = dA
	K = Z
dw:
	if ca != 0 {
		goto dx
	}
	mP = *(*int32)(unsafe.Add(a, uint32(J)+4))
	mQ = m.G28
	hG = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if mP != mQ {
		goto dy
	}
	if hG <= av {
		goto y
	}
	mR = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(mR+av<<2)))
	hH = *(*int32)(unsafe.Add(a, uint32(dB)))
	if hH < 1073741824 {
		dD = dB
		hJ = hH
		goto bf
	}
	dE = dB
bg:
	aw = dE
	hO = av + 1
dz:
	if K == 0 {
		goto W
	}
	hP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hP {
		goto W
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hQ
	if hQ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
W:
	mV = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dF = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if mV <= dF {
		goto dA
	}
	hR = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hR {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = hR + 1
dB:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = dF + 1
	mW = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(mW+dF<<2))) = aw
dC:
	mY = *(*int32)(unsafe.Add(a, uint32(b)+172))
	J = mY
	av = hO
	K = aw
	goto dw
dr:
	mw = m.G5
	if Y == mw {
		he = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = he + 22721
		mx = m.G4
		my = *(*int32)(unsafe.Add(a, uint32(mx)))
		mz = m.Env.PyErr_Format(m, my, he+122409, b)
		a = m.M
		mA = m.G5
		du = hc
		dv = mA
		dw = 0
		goto bc
	}
	hf = 0
	mB = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[208])))
	t = Fn8159(m, Y, hf, mC, b+188, b+180)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = t
	if t != 0 {
		goto ds
	}
	du = 0
	dv = Y
	dw = hf
	goto bc
dt:
	hq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hq {
		goto bh
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hr
	if hr != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bh:
	Fn7968(m, Z)
	a = m.M
	Fn7968(m, I)
	a = m.M
	bt = m.Env.PyNumber_Add(m, c, s)
	a = m.M
	if bt != 0 {
		goto dD
	}
	a4 = d
	a5 = c
	a6 = e
	a7 = 0
	a8 = 3136
	a9 = s
	ba = z
	goto n
dv:
	b8 = m.Env.PyObject_GetIter(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b8
	if b8 == 0 {
		ax = t
		ay = r
		az = au
		aA = Z
		goto k
	}
	mI = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(mI)+112))
	if hp != 0 {
		dz = b8
		dA = -1
		ca = hp
		goto be
	}
	ax = t
	ay = r
	az = au
	aA = Z
	goto k
dD:
	hs = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hs {
		goto bi
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ht
	if ht != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bi:
	mJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	mK = m.G27
	if mJ == mK {
		goto dE
	}
	mL = *(*int32)(unsafe.Add(a, uint32(b)+176))
	hy = -2147483647
	dy = mL
	bu = z
	hz = b + 148
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bt
	aX = Fn7993(m, bu, hz, hy)
	a = m.M
	Fn7968(m, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	hA = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hA {
		goto bj
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hB
	if hB != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bj:
	hC = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hC {
		goto bk
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hD
	if hD != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bk:
	if aX != 0 {
		goto dG
	}
	g = d
	f = b
	h = c
	i = e
	j = 3135
	goto a
dE:
	b9 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b9
	dx = *(*int32)(unsafe.Add(a, uint32(z)+8))
	hu = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hu {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = hu + 1
dH:
	hv = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < hv {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = hv + 1
dI:
	hw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hw {
		goto bl
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hx
	if hx != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bl:
	hy = 2
	dy = b9
	bu = dx
	hz = b + 144
	goto dF
dG:
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[201])))
	mO = m.Env.PyObject_SetItem(m, d, mN, aX)
	a = m.M
	if !(0 <= mO) {
		bb = c
		aj = aX
		bc = 3135
		goto f
	}
	hE = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hE {
		goto d
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hF
	if hF != 0 {
		goto d
	}
	iE = aX
	goto a5
y:
	hM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hM {
		I = r
		Z = K
		goto U
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hN
	if hN != 0 {
		I = r
		Z = K
		goto U
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	I = r
	Z = K
	goto U
dx:
	hK = m.T0[ca].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if hK != 0 {
		aw = hK
		hO = av
		goto dz
	}
	hL = m.Env.PyErr_Occurred(m)
	a = m.M
	if hL == 0 {
		goto y
	}
	mS = m.G18
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	mU = Fn8024(m, hL, mT)
	a = m.M
	if mU != 0 {
		goto dJ
	}
	ax = t
	ay = r
	az = au
	aA = K
	goto k
bf:
	*(*int32)(unsafe.Add(a, uint32(dD))) = hJ + 1
	dE = dD
	goto bg
dy:
	if hG <= av {
		goto y
	}
	dC = *(*int32)(unsafe.Add(a, uint32(J+av<<2+16)))
	hI = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < hI {
		dE = dC
		goto bg
	}
	dD = dC
	hJ = hI
	goto bf
dJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
dA:
	mX = m.Env.PyList_Append(m, s, aw)
	a = m.M
	if mX == 0 {
		goto dC
	}
	ax = t
	ay = r
	az = au
	aA = aw
	goto k
da:
	m2 = m.Env.PyObject_GetAttr(m, l, hS)
	a = m.M
	k = m2
	goto db
dc:
	hV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m3 = m.G25
	if hV != m3 {
		goto dK
	}
	cb = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m4 = m.G25
	if cb != m4 {
		goto dL
	}
	nZ = *(*float64)(unsafe.Add(a, uint32(k)+8))
	n0 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	m5 = m.Env.PyFloat_FromDouble(m, base.F64_add(nZ, n0))
	a = m.M
	A = m5
c:
	if A == 0 {
		goto o
	}
	bv = A
z:
	nO = *(*int32)(unsafe.Add(a, uint32(k)))
	dJ = nO
	cc = bv
dM:
	if 1073741823 < dJ {
		aa = cc
		goto A
	}
	io = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = io
	if io != 0 {
		aa = cc
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aa = cc
A:
	nP = *(*int32)(unsafe.Add(a, uint32(u)+4))
	nQ = m.G27
	if nP == nQ {
		goto dN
	}
	it = 0
	iu = b + 148
	iv = -2147483647
	bw = u
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = it
	aY = Fn7993(m, bw, iu, iv)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ce == 0 {
		goto X
	}
	iw = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < iw {
		goto X
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = ix
	if ix != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	iy = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iy {
		goto bm
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iz
	if iz != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bm:
	iA = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < iA {
		goto bn
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = iB
	if iB != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bn:
	if aY != 0 {
		goto dP
	}
	g = d
	f = b
	h = c
	i = e
	j = 3127
	goto a
bo:
	*(*int32)(unsafe.Add(a, uint32(k))) = dI
	dJ = dI
	cc = k
	goto dM
Y:
	*(*int32)(unsafe.Add(a, uint32(c))) = dH + 1
	bv = c
	goto z
dK:
	np = m.G24
	if hV != np {
		goto dQ
	}
	dG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	nq = m.G24
	if dG != nq {
		goto dR
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(h6) {
		goto dS
	}
	nr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h7 = nr * (1 - h6&3)
	if h7 != 0 {
		goto dT
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if h8 <= 1073741823 {
		goto dU
	}
	aa = k
	goto A
dL:
	m6 = m.G24
	if cb != m6 {
		goto dV
	}
	hW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 15 < uint32(hW) {
		goto dW
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	hX = m7 * (1 - hW&3)
	if hX != 0 {
		goto dX
	}
	hY = *(*int32)(unsafe.Add(a, uint32(c)))
	if hY < 1073741824 {
		dH = hY
		goto Y
	}
	bv = c
	goto z
dV:
	na = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+87)))
	if na&1 == 0 {
		goto Z
	}
	nb = m.G25
	hZ = *(*int32)(unsafe.Add(a, uint32(nb)+48))
	if hZ == 0 {
		goto Z
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if h0 == 0 {
		goto Z
	}
	nc = m.T0[h0].(func(*base.Module, int32, int32) int32)(m, c, k)
	a = m.M
	A = nc
	goto c
aa:
	n1 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	m9 = m.Env.PyFloat_FromDouble(m, base.F64_add(dT, n1))
	a = m.M
	A = m9
	goto c
dX:
	dT = base.F64_convert_i32_s(hX)
	goto aa
dW:
	ji = m.Env.PyLong_AsDouble(m, k)
	a = m.M
	if base.F64_ne(ji, float64(-1)) != 0 {
		dT = ji
		goto aa
	}
	m8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m8 == 0 {
		dT = float64(-1)
		goto aa
	}
	goto o
Z:
	h1 = *(*int32)(unsafe.Add(a, uint32(cb)+48))
	if h1 == 0 {
		goto B
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	if h2 == 0 {
		goto B
	}
	nd = m.G32
	h3 = m.T0[h2].(func(*base.Module, int32, int32) int32)(m, c, k)
	a = m.M
	if nd != h3 {
		A = h3
		goto c
	}
	ne = m.G32
	h4 = *(*int32)(unsafe.Add(a, uint32(ne)))
	if 1073741823 < h4 {
		goto B
	}
	nf = m.G32
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(nf))) = h5
	if h5 != 0 {
		goto B
	}
	ng = m.G32
	m.Env.X_Py_Dealloc(m, ng)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 43
	nh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+12))
	nj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = nk
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ni
	nl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 144
	nm = m.G10
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = m.Env.PyErr_Format(m, nn, nl+122549, b+16)
	a = m.M
	goto o
dQ:
	nN = m.Env.PyNumber_Add(m, c, k)
	a = m.M
	A = nN
	goto c
ab:
	ij = *(*int32)(unsafe.Add(a, uint32(dG)+48))
	if ij == 0 {
		goto C
	}
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	if ik == 0 {
		goto C
	}
	nB = m.G32
	il = m.T0[ik].(func(*base.Module, int32, int32) int32)(m, c, k)
	a = m.M
	if nB != il {
		A = il
		goto c
	}
	nC = m.G32
	im = *(*int32)(unsafe.Add(a, uint32(nC)))
	if 1073741823 < im {
		goto C
	}
	nD = m.G32
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(nD))) = in
	if in != 0 {
		goto C
	}
	nE = m.G32
	m.Env.X_Py_Dealloc(m, nE)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 43
	nF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+12))
	nH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = nI
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nG
	nJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 144
	nK = m.G10
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	nM = m.Env.PyErr_Format(m, nL, nJ+122549, b+32)
	a = m.M
	goto o
dR:
	nx = m.G25
	if dG != nx {
		goto ab
	}
	ig = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(ig) {
		goto dY
	}
	ny = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ih = ny * (1 - ig&3)
	if ih != 0 {
		goto dZ
	}
	ii = *(*int32)(unsafe.Add(a, uint32(k)))
	if ii <= 1073741823 {
		goto d0
	}
	aa = k
	goto A
bp:
	nv = m.G24
	id = *(*int32)(unsafe.Add(a, uint32(nv)+48))
	if id == 0 {
		goto ab
	}
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	if ie == 0 {
		goto ab
	}
	nw = m.T0[ie].(func(*base.Module, int32, int32) int32)(m, c, k)
	a = m.M
	A = nw
	goto c
dS:
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if nu&1 == 0 {
		goto bp
	}
	ic = *(*int32)(unsafe.Add(a, uint32(c)))
	if ic < 1073741824 {
		dH = ic
		goto Y
	}
	bv = c
	goto z
dT:
	h9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 15 < uint32(h9) {
		goto bp
	}
	ns = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ia = ns * (1 - h9&3)
	if ia != 0 {
		goto d1
	}
	ib = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= ib {
		bv = c
		goto z
	}
	dH = ib
	goto Y
dU:
	dI = h8 + 1
	goto bo
d1:
	nt = m.Env.PyLong_FromSsize_t(m, ia+h7)
	a = m.M
	A = nt
	goto c
ac:
	n2 = *(*float64)(unsafe.Add(a, uint32(k)+8))
	nA = m.Env.PyFloat_FromDouble(m, base.F64_add(dU, n2))
	a = m.M
	A = nA
	goto c
dZ:
	dU = base.F64_convert_i32_s(ih)
	goto ac
dY:
	jj = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(jj, float64(-1)) != 0 {
		dU = jj
		goto ac
	}
	nz = m.Env.PyErr_Occurred(m)
	a = m.M
	if nz != 0 {
		goto o
	}
	dU = float64(-1)
	goto ac
d0:
	dI = ii + 1
	goto bo
dN:
	cd = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cd
	dK = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ip = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ip {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = ip + 1
d2:
	iq = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < iq {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = iq + 1
d3:
	ir = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ir {
		goto bq
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = is
	if is != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bq:
	it = cd
	iu = b + 144
	iv = 2
	bw = dK
	goto dO
dP:
	nR = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[201])))
	nT = m.Env.PyObject_SetItem(m, d, nS, aY)
	a = m.M
	if !(0 <= nT) {
		bb = c
		aj = aY
		bc = 3127
		goto f
	}
	iC = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < iC {
		goto d
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = iD
	if iD != 0 {
		goto d
	}
	iE = aY
	goto a5
}
func Fn10999(m *base.Module, l0 int32) int32 {
	a := m.M
	var hI, g, hJ, cc, hK, hL, hM, cd, ce, bi, bv, cf, cg, ch, ci, cj int32
	var ck, bw, hN, hO, hP, hQ, bx, cl, by, cm, hR, cn, bz, hS, co, hT int32
	var cp, cq, cr, cs, ct, cu, cv, bA, o, aX, cw, cx, bB, hU, hV, ak int32
	var bj, Q, hW, hX, cy, cz, hY, cA, cB, bC, aY, hZ, h0, bD, bk, bE int32
	var bF, bl, bm, bG, bn, bH, bI, h1, h2, cC, cD, bo, h3, bp, cE, cF int32
	var h4, cG, cH, h5, z, cI, h6, cJ, h7, cK, h8, cL, h9, cM, ia, cN int32
	var ib, cO, ic, cP, id, cQ, cR, cS, bJ, bq, ie, ig, ih, cT, aZ, ii int32
	var cU, ij, cV, ik, cW, il, im, cX, a0, cY, cZ, c0, c1, in, io, c2 int32
	var ip, iq, ir, is, bK, it, iu, iv, iw, bL, ix, iy, c3, iz, iA, A int32
	var bM, iB, iC, iD, iE, iF, bN, al, bO, c4, iG, iH, iI, c5, c6, c7 int32
	var iJ, c8, iK, R, c9, iL, da, am, db, iM, iN, iO, dc, dd, de, df int32
	var dg, iP, dh, iQ, S, di, iR, dj, an, dk, iS, iT, iU, dl, dm, dn int32
	var do, dp, iV, bP, iW, T, dq, iX, dr, ao, ds, iY, iZ, i0, dt, du int32
	var dv, dw, br, i1, ap, bQ, bR, dx, aq, i2, i3, i4, dy, dz, dA, dB int32
	var dC, dD, i5, dE, i6, U, dF, i7, dG, ar, dH, i8, i9, ja, dI, dJ int32
	var dK, dL, dM, jb, dN, jc, V, dO, jd, dP, as, dQ, je, jf, jg, dR int32
	var dS, dT, dU, dV, jh, bS, ji, W, dW, jj, dX, at, dY, jk, jl, jm int32
	var dZ, d0, d1, d2, au, jn, jo, jp, jq, jr, js, k, a1, d3, d4, d5 int32
	var d6, w, d7, av, d8, jt, ju, jv, d9, ea, aw, eb, jw, jx, jy, ec int32
	var ed, ax, ee, jz, jA, jB, ef, eg, ay, eh, jC, jD, jE, ei, ej, az int32
	var ek, jF, jG, jH, el, em, en, eo, ep, jI, eq, jJ, X, er, jK, es int32
	var aA, et, jL, jM, jN, eu, ev, ew, ex, ey, jO, ez, jP, Y, eA, jQ int32
	var eB, aB, eC, jR, jS, jT, eD, eE, eF, eG, eH, jU, x, jV, Z, eI int32
	var jW, eJ, aC, eK, jX, jY, jZ, eL, eM, eN, eO, eP, j0, y, eQ, eR int32
	var bs, eS, aD, eT, j1, j2, j3, eU, eV, aE, eW, j4, j5, j6, eX, eY int32
	var eZ, e0, bT, j7, j8, j9, ka, q, e1, bU, e2, kb, kc, kd, bV, e3 int32
	var ke, kf, kg, a2, kh, ki, kj, kk, B, kl, a3, e4, e5, km, kn, ko int32
	var e6, e7, r, e8, bW, e9, kp, kq, kr, bX, fa, ks, kt, ku, a4, kv int32
	var kw, kx, ky, C, kz, a5, bY, fb, kA, kB, kC, fc, fd, f, j, a6 int32
	var kD, kE, kF, kG, aa, kH, fe, kI, kJ, ff, fg, kK, kL, aF, fh, fi int32
	var kM, kN, fj, fk, fl, kO, kP, D, kQ, fm, kR, fn, kS, kT, E, fo int32
	var fp, kU, kV, aG, kW, fq, fr, fs, ft, fu, kX, kY, F, kZ, fv, k0 int32
	var fw, k1, k2, G, fx, fy, k3, k4, aH, k5, fz, fA, fB, fC, fD, k6 int32
	var k7, H, k8, fE, k9, fF, la, lb, I, fG, fH, lc, ld, aI, le, fI int32
	var fJ, fK, fL, fM, lf, lg, J, lh, fN, li, fO, lj, lk, K, fP, fQ int32
	var a7, ll, lm, ln, lo, ab, lp, lq, fR, fS, fT, fU, fV, lr, ls, ac int32
	var lt, lu, aJ, lv, fW, fX, fY, fZ, f0, lw, lx, ad, a8, ly, lz, lA int32
	var lB, ae, lC, lD, f1, f2, f3, f4, bZ, lE, lF, lG, lH, lI, aK, f5 int32
	var lJ, lK, f6, f7, lL, lM, aL, f8, f9, lN, lO, ga, gb, lP, lQ, aM int32
	var gc, gd, lR, lS, ge, gf, lT, lU, aN, gg, gh, lV, lW, gi, gj, lX int32
	var lY, aO, gk, gl, lZ, l1, gm, gn, l2, l3, aP, gp, gq, l4, l5, gr int32
	var gs, l6, l7, aQ, gt, gu, l8, l9, gv, gw, ma, mb, aR, gx, gy, mc int32
	var md, gz, gA, me, mf, aS, gB, gC, mg, mh, gD, gE, mi, mj, aT, gF int32
	var gG, mk, ml, gH, gI, gJ, mm, mn, af, a9, mo, mp, mq, mr, ag, ms int32
	var mt, gK, gL, gM, gN, mu, mv, aU, gO, gP, mw, mx, gQ, gR, my, mz int32
	var aV, gS, gT, mA, mB, gU, gV, b0, mC, mD, mE, mF, mG, aW, gW, mH int32
	var mI, gX, gY, gZ, g0, mJ, mK, mL, g1, g2, s, g3, b1, g4, mM, mN int32
	var mO, b2, g5, mP, mQ, mR, ba, mS, mT, mU, mV, L, mW, bb, g6, mX int32
	var mY, mZ, g7, g8, p, bt, g9, m0, m1, m2, ha, m3, m4, m5, hb, m6 int32
	var m7, m8, bc, m9, na, nb, nc, N, nd, bd, hc, hd, ne, nf, ng, he int32
	var hf, t, hg, b3, hh, nh, ni, nj, b4, hi, nk, nl, nm, be, nn, no int32
	var np, nq, O, nr, bf, hj, ns, nt, nu, hk, hl, P, hm, hn, nv, nw int32
	var nx, ho, ny, nz, nA, hp, hq, l, n, hr, c, b, d, e, hs, ht int32
	var ah, ai, aj, hu, hv, bg, bh, u, v, b5, hw, hx, hy, b6, b7, hz int32
	var hA, nB, nC, nD, b8, b9, hB, hC, h, i, nE, hD, nF, nG, ca, hE int32
	var bu, nH, hF, hG, nI, nJ, nK, nL, nM, nN, hH, cb int32
	var nO, nP, nQ, nR, nS, nT, nU int64
	_, _, _, _, _, _, _, _, _, _ = hR, kl, kz, kH, lp, lC, ms, mW, nd, nr
	hI = m.G0
	g = hI - 256
	m.G0 = g
	hJ = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[210])))
	if cc == 0 {
		goto aN
	}
	if cc != l0 {
		goto aO
	}
	cb = 0
o:
	m.G0 = g + 256
	return cb
aN:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cd {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cd + 1
aP:
	ce = m.G1
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[210]))) = l0
	bi = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[211]))) = bi
	bv = 0
	if bi != 0 {
		goto aQ
	}
	h = bv
	i = 1
b:
	nE = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[210])))
	if hD == 0 {
		goto aR
	}
	nF = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[211])))
	if h^1|base.B2i32(nG == 0) != 0 {
		bu = hD
		goto aS
	}
	ca = m.G1
	Fn11008(m, ca+46930, i, ca+2726)
	a = m.M
	hE = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[210])))
	if hE == 0 {
		goto g
	}
	bu = hE
aS:
	nH = m.G1
	*(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[210]))) = 0
	hF = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hF {
		goto g
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hG
	if hG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
g:
	nM = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[210])))
	if nN != 0 {
		goto aT
	}
	hH = -1
aU:
	cb = hH
	goto o
aO:
	hK = m.G1
	hL = m.G6
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	m.Env.PyErr_SetString(m, hM, hK+119690)
	a = m.M
	cb = -1
	goto o
aQ:
	cf = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cf {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cf + 1
aV:
	cg = m.G1
	ch = m.Env.PyImport_AddModuleRef(m, cg+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[212]))) = ch
	if ch == 0 {
		h = bv
		i = 1
		goto b
	}
	ci = m.G1
	cj = m.Env.PyImport_AddModuleRef(m, ci+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[213]))) = cj
	if cj == 0 {
		h = bv
		i = 1
		goto b
	}
	ck = 0
	bw = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[210])))
	hO = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[212])))
	hP = m.Env.PyObject_SetAttrString(m, hN, bw+93996, hO)
	a = m.M
	if !(ck <= hP) {
		h = ck
		i = 1
		goto b
	}
	hQ = m.G7
	bx = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if bx&-65536 == 51314688 {
		goto aW
	}
	cl = 16
	*(*int32)(unsafe.Add(a, uint32(g+32))) = int32(uint32(bx) >> 24)
	*(*int32)(unsafe.Add(a, uint32(g+36))) = int32(uint32(bx)>>(uint(cl)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 64424509443
	by = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = by + 46935
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = by + 53884
	cm = g + 48
	hR = m.Env.PyOS_snprintf(m, cm, int32(200), by+71310, g+cl)
	a = m.M
	cn = 1
	bz = 0
	hS = m.Env.PyErr_WarnEx(m, bz, cm, cn)
	a = m.M
	if hS < bz {
		h = bz
		i = cn
		goto b
	}
aW:
	co = 0
	hT = m.G1
	cp = m.Env.PyTuple_New(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[214]))) = cp
	if cp == 0 {
		h = co
		i = 1
		goto b
	}
	cq = 0
	cr = m.G1
	cs = m.Env.PyBytes_FromStringAndSize(m, cr+122704, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[215]))) = cs
	if cs == 0 {
		h = cq
		i = 1
		goto b
	}
	ct = 0
	cu = m.G1
	cv = m.Env.PyUnicode_FromStringAndSize(m, cu+122704, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[216]))) = cv
	if cv == 0 {
		h = ct
		i = 1
		goto b
	}
	bA = 0
	o = m.Env.PyBytes_FromStringAndSize(m, bA, int32(1833))
	a = m.M
	if o == bA {
		h = bA
		i = 1
		goto b
	}
	aX = o + 16
	cw = 0
	cx = cw
	bB = cw
aX:
	hU = m.G1
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(hU+715856+bB))))
	ak = cx
	bj = hV | 65280
	Q = bB + 1
aY:
	if bj&1 == 0 {
		goto aZ
	}
	hW = m.G1
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(hW+715856+Q))))
	*(*uint8)(unsafe.Add(a, uint32(aX+ak))) = uint8(hX)
	cy = 1
	bl = ak + cy
	bm = Q + cy
a0:
	if 1833 <= uint32(bl) {
		goto a1
	}
	if bj&512 == 0 {
		cx = bl
		bB = bm
		goto aX
	}
	ak = bl
	bj = int32(uint32(bj) >> 1)
	Q = bm
	goto aY
a1:
	if bm != 1422 {
		goto a2
	}
	bG = 0
	bn = bG
	bH = bG
	bI = bG
a3:
	h1 = m.G1
	h2 = int32(*(*uint16)(unsafe.Add(a, uint32(h1+715408+bn))))
	cC = h2 & 511
	cD = 0
	bo = m.Env.PyUnicode_DecodeUTF8(m, aX+bH, cC, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = bo
	if bo == cD {
		bp = bo
		goto p
	}
	if uint32(bI) < 15 {
		bp = bo
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, g+48)
	a = m.M
	h3 = *(*int32)(unsafe.Add(a, uint32(g)+48))
	bp = h3
p:
	if bp != 0 {
		goto a4
	}
	cE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cE {
		goto q
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cF
	if cF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	h = 0
	i = 1
	goto b
aZ:
	cz = Q + 2
	hY = m.G1
	cA = hY + 715856 + Q
	cB = int32(*(*int8)(unsafe.Add(a, uint32(cA))))
	bC = cB & 255
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(cA+1))))
	if cB <= -1 {
		goto a5
	}
	bD = cz
	bk = aY
	bE = bC
r:
	bF = bk + 3
	if bF == 0 {
		goto a6
	}
	base.MemoryCopy(m, aX+ak, aX+(ak-(bE+bk))+-3, bF)
a6:
	bl = bF + ak
	bm = bD
	goto a0
a5:
	if !(base.I32_extend8_s(aY) < 0) {
		bD = cz
		bk = aY & 31
		bE = aY<<2&384 + bC
		goto r
	}
	hZ = m.G1
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(hZ+715856+Q+2))))
	bD = Q + 3
	bk = h0
	bE = aY<<7&16256 + bC
	goto r
a2:
	nB = m.G1
	nC = m.G6
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	m.Env.PyErr_SetString(m, nD, nB+70322)
	a = m.M
	b8 = 1
	b9 = 0
	hB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hB {
		h = b9
		i = b8
		goto b
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hC
	if hC != 0 {
		h = b9
		i = b8
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	h = b9
	i = b8
	goto b
a7:
	h5 = m.G1
	z = aX + cG
	cI = m.Env.PyBytes_FromStringAndSize(m, z, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[217]))) = cI
	if cI == 0 {
		goto e
	}
	h6 = m.G1
	cJ = m.Env.PyBytes_FromStringAndSize(m, z+6, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[218]))) = cJ
	if cJ == 0 {
		goto e
	}
	h7 = m.G1
	cK = m.Env.PyBytes_FromStringAndSize(m, z+14, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[219]))) = cK
	if cK == 0 {
		goto e
	}
	h8 = m.G1
	cL = m.Env.PyBytes_FromStringAndSize(m, z+20, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[220]))) = cL
	if cL == 0 {
		goto e
	}
	h9 = m.G1
	cM = m.Env.PyBytes_FromStringAndSize(m, z+28, int32(17))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[221]))) = cM
	if cM == 0 {
		goto e
	}
	ia = m.G1
	cN = m.Env.PyBytes_FromStringAndSize(m, z+45, int32(124))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[222]))) = cN
	if cN == 0 {
		goto e
	}
	ib = m.G1
	cO = m.Env.PyBytes_FromStringAndSize(m, z+169, int32(100))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[223]))) = cO
	if cO == 0 {
		goto e
	}
	ic = m.G1
	cP = m.Env.PyBytes_FromStringAndSize(m, z+269, int32(42))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[224]))) = cP
	if cP == 0 {
		goto e
	}
	id = m.G1
	cQ = m.Env.PyBytes_FromStringAndSize(m, z+311, int32(64))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[225]))) = cQ
	if cQ == 0 {
		goto e
	}
	cR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cR {
		goto s
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cS
	if cS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	bJ = 128
a8:
	bq = 1
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie+1006772+bJ)))
	ih = m.Env.PyObject_Hash(m, ig)
	a = m.M
	if ih == -1 {
		goto a9
	}
	cT = bJ + 4
	if cT != 612 {
		bJ = cT
		goto a8
	}
	aZ = 0
	ii = m.G1
	cU = m.Env.PyLong_FromLong(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[226]))) = cU
	if cU == aZ {
		h = aZ
		i = bq
		goto b
	}
	ij = m.G1
	cV = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[227]))) = cV
	if cV == 0 {
		h = aZ
		i = bq
		goto b
	}
	ik = m.G1
	cW = m.Env.PyLong_FromLong(m, int32(60))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[228]))) = cW
	if cW == 0 {
		h = aZ
		i = bq
		goto b
	}
	il = m.Env.PyErr_Occurred(m)
	a = m.M
	if il != 0 {
		goto d
	}
	im = m.G8
	*(*int32)(unsafe.Add(a, uint32(g))) = im
	cX = 1
	a0 = m.Env.PyTuple_Pack(m, cX, g)
	a = m.M
	if a0 == 0 {
		goto ba
	}
	cY = m.G1
	cZ = Fn11000(m, 0, cY+894064, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[229]))) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < c0 {
		c2 = cZ
		goto bb
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = c1
	if c1 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bc:
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[229])))
	c2 = io
bb:
	if c2 != 0 {
		goto t
	}
ba:
	ip = m.Env.PyErr_Occurred(m)
	a = m.M
	if ip == 0 {
		goto t
	}
	h = cX
	i = 1
	goto b
a4:
	h4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(h4+1006772+bn+128))) = bp
	cG = bH + cC
	cH = bI + 1
	if cH != 112 {
		bn = bn + 4
		bH = cG
		bI = cH
		goto a3
	}
	goto a7
e:
	b6 = 1
	b7 = 0
	hz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hz {
		h = b7
		i = b6
		goto b
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hA
	if hA != 0 {
		h = b7
		i = b6
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	h = b7
	i = b6
	goto b
d:
	hy = 1
	h = hy
	i = hy
	goto b
bd:
	h = 1
	i = bg
	goto b
f:
	b5 = 1
	hw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hw {
		h = b5
		i = u
		goto b
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hx
	if hx != 0 {
		h = b5
		i = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = b5
	i = u
	goto b
i:
	if bh == 0 {
		goto bd
	}
	u = bg
	v = bh
	goto f
h:
	hu = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hu {
		bg = ah
		bh = ai
		goto i
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hv
	if hv != 0 {
		bg = ah
		bh = ai
		goto i
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	bg = ah
	bh = ai
	goto i
a:
	hs = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < hs {
		goto u
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ht
	if ht != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
u:
	if e == 0 {
		bg = c
		bh = d
		goto i
	}
	ah = c
	ai = d
	aj = e
	goto h
c:
	hr = 0
	c = l
	b = n
	d = hr
	e = hr
	goto a
a9:
	h = 0
	i = bq
	goto b
t:
	iq = m.Env.PyErr_Occurred(m)
	a = m.M
	if iq != 0 {
		goto d
	}
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[230])))
	if is == 0 {
		goto be
	}
	bK = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[210])))
	iu = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[231])))
	iv = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[232])))
	iw = m.Env.PyObject_SetAttr(m, it, iu, iv)
	a = m.M
	if iw < 0 {
		goto d
	}
be:
	bL = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bL == 0 {
		goto d
	}
	ix = m.G1
	iy = m.Env.PyDict_GetItemString(m, bL, ix+46935)
	a = m.M
	if iy != 0 {
		goto bf
	}
	c3 = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[210])))
	iA = m.Env.PyDict_SetItemString(m, bL, c3+46935, iz)
	a = m.M
	if iA < 0 {
		goto d
	}
bf:
	A = m.G1
	bM = m.G9
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[233]))) = bM
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[234]))) = bM
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[235]))) = bM
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[236]))) = A + 1007344
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[237]))) = A + 1007256
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[238]))) = A + 1007228
	iB = Fn11001(m)
	a = m.M
	if iB < 0 {
		goto d
	}
	iC = Fn11002(m)
	a = m.M
	if iC < 0 {
		goto d
	}
	iD = Fn11003(m)
	a = m.M
	if iD < 0 {
		goto d
	}
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[239])))
	bN = 0
	al = Fn11004(m, iF, bN, bN)
	a = m.M
	if al == bN {
		goto d
	}
	bO = 0
	c4 = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[211])))
	iH = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[239])))
	iI = m.Env.PyDict_SetItem(m, iG, iH, al)
	a = m.M
	if !(bO <= iI) {
		c = 1
		b = al
		d = bO
		e = 0
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c5 {
		goto v
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c6
	if c6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
v:
	c7 = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = iJ
	c8 = 1
	iK = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[241])))
	R = Fn11004(m, iK, g+48, c8)
	a = m.M
	if R == 0 {
		h = c8
		i = 2
		goto b
	}
	c9 = 2
	iL = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[240])))
	am = Fn11005(m, R, da)
	a = m.M
	if am == 0 {
		c = c9
		b = R
		d = bO
		e = 0
		goto a
	}
	db = 0
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[211])))
	iO = m.Env.PyDict_SetItem(m, iN, da, am)
	a = m.M
	if iO < db {
		c = c9
		b = R
		d = db
		e = am
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dc {
		goto w
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dd
	if dd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
w:
	de = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < de {
		goto x
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = df
	if df != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
x:
	dg = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = iP
	dh = 1
	iQ = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[243])))
	S = Fn11004(m, iQ, g+48, dh)
	a = m.M
	if S == 0 {
		h = dh
		i = 3
		goto b
	}
	di = 3
	iR = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[242])))
	an = Fn11005(m, S, dj)
	a = m.M
	if an == 0 {
		l = di
		n = S
		goto c
	}
	dk = 0
	iS = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[211])))
	iU = m.Env.PyDict_SetItem(m, iT, dj, an)
	a = m.M
	if iU < dk {
		c = di
		b = S
		d = dk
		e = an
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dl {
		goto y
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dm
	if dm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
y:
	dn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dn {
		goto z
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = do
	if do != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
z:
	dp = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = iV
	bP = 1
	iW = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[245])))
	T = Fn11004(m, iW, g+48, bP)
	a = m.M
	if T == 0 {
		h = bP
		i = 4
		goto b
	}
	dq = 4
	iX = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[244])))
	ao = Fn11005(m, T, dr)
	a = m.M
	if ao == 0 {
		l = dq
		n = T
		goto c
	}
	ds = 0
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[211])))
	i0 = m.Env.PyDict_SetItem(m, iZ, dr, ao)
	a = m.M
	if i0 < ds {
		c = dq
		b = T
		d = ds
		e = ao
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dt {
		goto A
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = du
	if du != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
A:
	dv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dv {
		goto B
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dw
	if dw != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	br = m.G1
	nO = *(*int64)(unsafe.Add(a, uint32(br)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(br)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(br)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(g)+64)) = nQ
	i1 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[249])))
	ap = Fn11004(m, i1, g+48, 6)
	a = m.M
	if ap == 0 {
		h = bP
		i = 5
		goto b
	}
	bQ = m.G1
	nR = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(g)+64)) = nT
	bR = 0
bg:
	dx = *(*int32)(unsafe.Add(a, uint32(g+48+bR)))
	aq = Fn11005(m, ap, dx)
	a = m.M
	if aq == 0 {
		goto C
	}
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[211])))
	i4 = m.Env.PyDict_SetItem(m, i3, dx, aq)
	a = m.M
	if i4 < 0 {
		goto C
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dy {
		goto D
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dz
	if dz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
D:
	dA = bR + 4
	if dA != 24 {
		bR = dA
		goto bg
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dB {
		goto E
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dC
	if dC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
E:
	dD = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = i5
	dE = 1
	i6 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[251])))
	U = Fn11004(m, i6, g+48, dE)
	a = m.M
	if U != 0 {
		goto bh
	}
	h = dE
	i = 6
	goto b
C:
	c = 5
	b = ap
	d = 0
	e = aq
	goto a
bh:
	dF = 6
	i7 = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[250])))
	ar = Fn11005(m, U, dG)
	a = m.M
	if ar == 0 {
		l = dF
		n = U
		goto c
	}
	dH = 0
	i8 = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[211])))
	ja = m.Env.PyDict_SetItem(m, i9, dG, ar)
	a = m.M
	if ja < dH {
		c = dF
		b = U
		d = dH
		e = ar
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dI {
		goto F
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dJ
	if dJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
F:
	dK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dK {
		goto G
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dL
	if dL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
G:
	dM = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = jb
	dN = 1
	jc = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[253])))
	V = Fn11004(m, jc, g+48, dN)
	a = m.M
	if V == 0 {
		h = dN
		i = 7
		goto b
	}
	dO = 7
	jd = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[252])))
	as = Fn11005(m, V, dP)
	a = m.M
	if as == 0 {
		l = dO
		n = V
		goto c
	}
	dQ = 0
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[211])))
	jg = m.Env.PyDict_SetItem(m, jf, dP, as)
	a = m.M
	if jg < dQ {
		c = dO
		b = V
		d = dQ
		e = as
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dR {
		goto H
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dS
	if dS != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
H:
	dT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dT {
		goto I
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dU
	if dU != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
I:
	dV = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = jh
	bS = 1
	ji = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[255])))
	W = Fn11004(m, ji, g+48, bS)
	a = m.M
	if W == 0 {
		h = bS
		i = 8
		goto b
	}
	dW = 8
	jj = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[254])))
	at = Fn11005(m, W, dX)
	a = m.M
	if at == 0 {
		l = dW
		n = W
		goto c
	}
	dY = 0
	jk = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[211])))
	jm = m.Env.PyDict_SetItem(m, jl, dX, at)
	a = m.M
	if jm < dY {
		c = dW
		b = W
		d = dY
		e = at
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dZ {
		goto J
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d0
	if d0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
J:
	d1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d1 {
		goto K
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d2
	if d2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
K:
	au = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[261])))
	k = Fn11004(m, js, g+48, 5)
	a = m.M
	if k == 0 {
		h = bS
		i = 9
		goto b
	}
	a1 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[260])))
	d4 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[259])))
	d5 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[258])))
	d6 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[257])))
	w = 9
	d7 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[256])))
	av = Fn11005(m, k, d7)
	a = m.M
	if av == 0 {
		l = w
		n = k
		goto c
	}
	d8 = 0
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[211])))
	jv = m.Env.PyDict_SetItem(m, ju, d7, av)
	a = m.M
	if jv < d8 {
		c = w
		b = k
		d = d8
		e = av
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d9 {
		goto L
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ea
	if ea != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
L:
	aw = Fn11005(m, k, d6)
	a = m.M
	if aw == 0 {
		l = w
		n = k
		goto c
	}
	eb = 0
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[211])))
	jy = m.Env.PyDict_SetItem(m, jx, d6, aw)
	a = m.M
	if jy < eb {
		c = w
		b = k
		d = eb
		e = aw
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ec {
		goto M
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ed
	if ed != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
M:
	ax = Fn11005(m, k, d5)
	a = m.M
	if ax == 0 {
		l = w
		n = k
		goto c
	}
	ee = 0
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[211])))
	jB = m.Env.PyDict_SetItem(m, jA, d5, ax)
	a = m.M
	if jB < ee {
		c = w
		b = k
		d = ee
		e = ax
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ef {
		goto N
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eg
	if eg != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
N:
	ay = Fn11005(m, k, d4)
	a = m.M
	if ay == 0 {
		l = w
		n = k
		goto c
	}
	eh = 0
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[211])))
	jE = m.Env.PyDict_SetItem(m, jD, d4, ay)
	a = m.M
	if jE < eh {
		c = w
		b = k
		d = eh
		e = ay
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ei {
		goto O
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ej
	if ej != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
O:
	az = Fn11005(m, k, d3)
	a = m.M
	if az == 0 {
		l = w
		n = k
		goto c
	}
	ek = 0
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[211])))
	jH = m.Env.PyDict_SetItem(m, jG, d3, az)
	a = m.M
	if jH < ek {
		c = w
		b = k
		d = ek
		e = az
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < el {
		goto P
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = em
	if em != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
P:
	en = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < en {
		goto Q
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eo
	if eo != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	ep = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = jI
	eq = 1
	jJ = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[263])))
	X = Fn11004(m, jJ, g+48, eq)
	a = m.M
	if X == 0 {
		h = eq
		i = 10
		goto b
	}
	er = 10
	jK = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[262])))
	aA = Fn11005(m, X, es)
	a = m.M
	if aA == 0 {
		l = er
		n = X
		goto c
	}
	et = 0
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[211])))
	jN = m.Env.PyDict_SetItem(m, jM, es, aA)
	a = m.M
	if jN < et {
		c = er
		b = X
		d = et
		e = aA
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eu {
		goto R
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ev
	if ev != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
R:
	ew = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ew {
		goto S
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ex
	if ex != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
S:
	ey = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = jO
	ez = 1
	jP = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[265])))
	Y = Fn11004(m, jP, g+48, ez)
	a = m.M
	if Y == 0 {
		h = ez
		i = 12
		goto b
	}
	eA = 12
	jQ = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[264])))
	aB = Fn11005(m, Y, eB)
	a = m.M
	if aB == 0 {
		l = eA
		n = Y
		goto c
	}
	eC = 0
	jR = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[211])))
	jT = m.Env.PyDict_SetItem(m, jS, eB, aB)
	a = m.M
	if jT < eC {
		c = eA
		b = Y
		d = eC
		e = aB
		goto a
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eD {
		goto T
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eE
	if eE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
T:
	eF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eF {
		goto U
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eG
	if eG != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
U:
	eH = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = jU
	x = 1
	jV = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[267])))
	Z = Fn11004(m, jV, g+48, x)
	a = m.M
	if Z == 0 {
		h = x
		i = 13
		goto b
	}
	eI = 13
	jW = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[266])))
	aC = Fn11005(m, Z, eJ)
	a = m.M
	if aC == 0 {
		l = eI
		n = Z
		goto c
	}
	eK = 0
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[211])))
	jZ = m.Env.PyDict_SetItem(m, jY, eJ, aC)
	a = m.M
	if jZ < eK {
		c = eI
		b = Z
		d = eK
		e = aC
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eL {
		goto V
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eM
	if eM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
V:
	eN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eN {
		goto W
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eO
	if eO != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
W:
	eP = m.G1
	nU = *(*int64)(unsafe.Add(a, uint32(eP)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = nU
	j0 = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[269])))
	y = Fn11004(m, j0, g+48, 2)
	a = m.M
	if y == 0 {
		h = x
		i = 14
		goto b
	}
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[270])))
	bs = 14
	eS = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[268])))
	aD = Fn11005(m, y, eS)
	a = m.M
	if aD == 0 {
		l = bs
		n = y
		goto c
	}
	eT = 0
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[211])))
	j3 = m.Env.PyDict_SetItem(m, j2, eS, aD)
	a = m.M
	if j3 < eT {
		c = bs
		b = y
		d = eT
		e = aD
		goto a
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eU {
		goto X
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eV
	if eV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
X:
	aE = Fn11005(m, y, eR)
	a = m.M
	if aE == 0 {
		l = bs
		n = y
		goto c
	}
	eW = 0
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[211])))
	j6 = m.Env.PyDict_SetItem(m, j5, eR, aE)
	a = m.M
	if j6 < eW {
		c = bs
		b = y
		d = eW
		e = aE
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eX {
		goto Y
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eY
	if eY != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
Y:
	eZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eZ {
		goto Z
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = e0
	if e0 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Z:
	bT = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[211])))
	j8 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[271])))
	j9 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[272])))
	ka = m.Env.PyDict_SetItem(m, j7, j8, j9)
	a = m.M
	if !(0 <= ka) {
		h = x
		i = 16
		goto b
	}
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		h = x
		i = 19
		goto b
	}
	e1 = 0
	bU = 19
	e2 = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[273])))
	kc = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[274])))
	kd = m.Env.PyDict_SetItem(m, q, kb, kc)
	a = m.M
	if !(e1 <= kd) {
		c = bU
		b = q
		d = e1
		e = 0
		goto a
	}
	bV = 0
	e3 = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[275])))
	kf = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[276])))
	kg = m.Env.PyDict_SetItem(m, q, ke, kf)
	a = m.M
	if !(bV <= kg) {
		c = bU
		b = q
		d = bV
		e = 0
		goto a
	}
	a2 = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[277])))
	ki = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[278])))
	kj = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[211])))
	kk = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[279])))
	B = Fn11006(m, a2+893920, kh, ki, kj, kk)
	a = m.M
	if B == 0 {
		c = bU
		b = q
		d = bV
		e = 0
		goto a
	}
	kl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+76)) = q
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a3 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a3 + 1
	if a3 == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	e4 = 0
	e5 = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[211])))
	kn = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[277])))
	ko = m.Env.PyDict_SetItem(m, km, kn, B)
	a = m.M
	if !(e4 <= ko) {
		ah = 19
		ai = e4
		aj = B
		goto h
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < e6 {
		goto aa
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = e7
	if e7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aa:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		h = x
		i = 23
		goto b
	}
	e8 = 0
	bW = 23
	e9 = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[280])))
	kq = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[242])))
	kr = m.Env.PyDict_SetItem(m, r, kp, kq)
	a = m.M
	if kr < e8 {
		ah = bW
		ai = e8
		aj = r
		goto h
	}
	bX = 0
	fa = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[275])))
	kt = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[281])))
	ku = m.Env.PyDict_SetItem(m, r, ks, kt)
	a = m.M
	if ku < bX {
		ah = bW
		ai = bX
		aj = r
		goto h
	}
	a4 = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[282])))
	kw = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[278])))
	kx = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[211])))
	ky = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[283])))
	C = Fn11006(m, a4+893936, kv, kw, kx, ky)
	a = m.M
	if C == 0 {
		ah = bW
		ai = bX
		aj = r
		goto h
	}
	kz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+76)) = r
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a5 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a5 + 1
	if a5 == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	bY = 0
	fb = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[211])))
	kB = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[282])))
	kC = m.Env.PyDict_SetItem(m, kA, kB, C)
	a = m.M
	if !(bY <= kC) {
		c = 23
		b = C
		d = bY
		e = 0
		goto a
	}
	fc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fc {
		goto ab
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fd
	if fd != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ab:
	f = m.Env.X_PyDict_NewPresized(m, int32(24))
	a = m.M
	if f == 0 {
		h = x
		i = 45
		goto b
	}
	j = 45
	a6 = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[284])))
	kE = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[278])))
	kF = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[211])))
	kG = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[285])))
	aa = Fn11006(m, a6+893952, kD, kE, kF, kG)
	a = m.M
	if aa == 0 {
		c = j
		b = f
		d = bY
		e = 0
		goto a
	}
	kH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	fe = 0
	kI = m.G30
	kJ = m.Env.PyDict_SetItem(m, f, kI, aa)
	a = m.M
	if kJ < fe {
		c = j
		b = f
		d = fe
		e = aa
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ff {
		goto ac
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fg
	if fg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ac:
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[264])))
	aF = Fn11007(m, kL)
	a = m.M
	if aF == 0 {
		fh = 0
		c = 46
		b = f
		d = fh
		e = fh
		goto a
	}
	fi = 0
	kM = m.G26
	kN = m.Env.PyDict_SetItem(m, f, aF, kM)
	a = m.M
	if kN < fi {
		c = j
		b = f
		d = fi
		e = aF
		goto a
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fj {
		goto ad
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fk
	if fk != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ad:
	fl = 0
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[239])))
	D = Fn11007(m, kP)
	a = m.M
	if D == 0 {
		c = 47
		b = f
		d = 0
		e = fl
		goto a
	}
	kQ = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[286])))
	kR = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(kR)+72))
	if fn == 0 {
		goto bi
	}
	kS = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, D, fm)
	a = m.M
	E = kS
bj:
	if E != 0 {
		goto bk
	}
	c = 47
	b = f
	d = 0
	e = D
	goto a
bi:
	kT = m.Env.PyObject_GetAttr(m, D, fm)
	a = m.M
	E = kT
	goto bj
bk:
	fo = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fo {
		goto ae
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fp
	if fp != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ae:
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[277])))
	aG = Fn11007(m, kV)
	a = m.M
	if aG == 0 {
		c = 47
		b = f
		d = E
		e = fl
		goto a
	}
	kW = m.Env.PyDict_SetItem(m, f, E, aG)
	a = m.M
	if !(0 <= kW) {
		c = j
		b = f
		d = E
		e = aG
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fq {
		goto af
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fr
	if fr != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
af:
	fs = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fs {
		goto ag
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ft
	if ft != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ag:
	fu = 0
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[239])))
	F = Fn11007(m, kY)
	a = m.M
	if F == 0 {
		c = 48
		b = f
		d = 0
		e = fu
		goto a
	}
	kZ = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[239])))
	k0 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(k0)+72))
	if fw == 0 {
		goto bl
	}
	k1 = m.T0[fw].(func(*base.Module, int32, int32) int32)(m, F, fv)
	a = m.M
	G = k1
bm:
	if G != 0 {
		goto bn
	}
	c = 48
	b = f
	d = 0
	e = F
	goto a
bl:
	k2 = m.Env.PyObject_GetAttr(m, F, fv)
	a = m.M
	G = k2
	goto bm
bn:
	fx = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fx {
		goto ah
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fy
	if fy != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ah:
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[277])))
	aH = Fn11007(m, k4)
	a = m.M
	if aH == 0 {
		c = 48
		b = f
		d = G
		e = fu
		goto a
	}
	k5 = m.Env.PyDict_SetItem(m, f, G, aH)
	a = m.M
	if !(0 <= k5) {
		c = j
		b = f
		d = G
		e = aH
		goto a
	}
	fz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fz {
		goto ai
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fA
	if fA != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ai:
	fB = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fB {
		goto aj
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fC
	if fC != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aj:
	fD = 0
	k6 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[239])))
	H = Fn11007(m, k7)
	a = m.M
	if H == 0 {
		c = 49
		b = f
		d = 0
		e = fD
		goto a
	}
	k8 = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[287])))
	k9 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(k9)+72))
	if fF == 0 {
		goto bo
	}
	la = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, H, fE)
	a = m.M
	I = la
bp:
	if I != 0 {
		goto bq
	}
	c = 49
	b = f
	d = 0
	e = H
	goto a
bo:
	lb = m.Env.PyObject_GetAttr(m, H, fE)
	a = m.M
	I = lb
	goto bp
bq:
	fG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fG {
		goto ak
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fH
	if fH != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ak:
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[277])))
	aI = Fn11007(m, ld)
	a = m.M
	if aI == 0 {
		c = 49
		b = f
		d = I
		e = fD
		goto a
	}
	le = m.Env.PyDict_SetItem(m, f, I, aI)
	a = m.M
	if !(0 <= le) {
		c = j
		b = f
		d = I
		e = aI
		goto a
	}
	fI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fI {
		goto al
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fJ
	if fJ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
al:
	fK = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fK {
		goto am
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fL
	if fL != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
am:
	fM = 0
	lf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[239])))
	J = Fn11007(m, lg)
	a = m.M
	if J == 0 {
		c = 50
		b = f
		d = 0
		e = fM
		goto a
	}
	lh = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[288])))
	li = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(li)+72))
	if fO == 0 {
		goto br
	}
	lj = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, J, fN)
	a = m.M
	K = lj
bs:
	if K != 0 {
		goto bt
	}
	c = 50
	b = f
	d = 0
	e = J
	goto a
br:
	lk = m.Env.PyObject_GetAttr(m, J, fN)
	a = m.M
	K = lk
	goto bs
bt:
	fP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fP {
		goto an
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fQ
	if fQ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
an:
	a7 = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[284])))
	lm = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[278])))
	ln = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[211])))
	lo = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[289])))
	ab = Fn11006(m, a7+893968, ll, lm, ln, lo)
	a = m.M
	if ab == 0 {
		c = 50
		b = f
		d = K
		e = fM
		goto a
	}
	lp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	lq = m.Env.PyDict_SetItem(m, f, K, ab)
	a = m.M
	if !(0 <= lq) {
		c = j
		b = f
		d = K
		e = ab
		goto a
	}
	fR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fR {
		goto ao
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fS
	if fS != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ao:
	fT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fT {
		goto ap
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fU
	if fU != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ap:
	fV = 0
	lr = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[242])))
	ac = Fn11007(m, ls)
	a = m.M
	if ac == 0 {
		c = 51
		b = f
		d = fV
		e = 0
		goto a
	}
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[282])))
	aJ = Fn11007(m, lu)
	a = m.M
	if aJ == 0 {
		c = 51
		b = f
		d = fV
		e = ac
		goto a
	}
	lv = m.Env.PyDict_SetItem(m, f, ac, aJ)
	a = m.M
	if !(0 <= lv) {
		c = j
		b = f
		d = aJ
		e = ac
		goto a
	}
	fW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fW {
		goto aq
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fX
	if fX != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aq:
	fY = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fY {
		goto ar
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fZ
	if fZ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ar:
	f0 = 0
	lw = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[244])))
	ad = Fn11007(m, lx)
	a = m.M
	if ad == 0 {
		c = 52
		b = f
		d = 0
		e = f0
		goto a
	}
	a8 = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[284])))
	lz = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[278])))
	lA = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[211])))
	lB = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[290])))
	ae = Fn11006(m, a8+893984, ly, lz, lA, lB)
	a = m.M
	if ae == 0 {
		c = 52
		b = f
		d = ad
		e = f0
		goto a
	}
	lC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	lD = m.Env.PyDict_SetItem(m, f, ad, ae)
	a = m.M
	if !(0 <= lD) {
		c = j
		b = f
		d = ad
		e = ae
		goto a
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < f1 {
		goto as
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = f2
	if f2 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
as:
	f3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < f3 {
		goto at
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = f4
	if f4 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
at:
	bZ = 0
	lE = m.G28
	lF = m.G40
	lG = m.Env.PyDict_SetItem(m, f, lF, lE)
	a = m.M
	if !(bZ <= lG) {
		c = j
		b = f
		d = bZ
		e = 0
		goto a
	}
	lH = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[240])))
	aK = Fn11007(m, lI)
	a = m.M
	if aK == 0 {
		c = 54
		b = f
		d = bZ
		e = 0
		goto a
	}
	f5 = 0
	lJ = m.G28
	lK = m.Env.PyDict_SetItem(m, f, aK, lJ)
	a = m.M
	if lK < f5 {
		c = j
		b = f
		d = f5
		e = aK
		goto a
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < f6 {
		goto au
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = f7
	if f7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
au:
	lL = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[254])))
	aL = Fn11007(m, lM)
	a = m.M
	if aL == 0 {
		f8 = 0
		c = 55
		b = f
		d = f8
		e = f8
		goto a
	}
	f9 = 0
	lN = m.G28
	lO = m.Env.PyDict_SetItem(m, f, aL, lN)
	a = m.M
	if lO < f9 {
		c = j
		b = f
		d = f9
		e = aL
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ga {
		goto av
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gb
	if gb != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
av:
	lP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[246])))
	aM = Fn11007(m, lQ)
	a = m.M
	if aM == 0 {
		gc = 0
		c = 56
		b = f
		d = gc
		e = gc
		goto a
	}
	gd = 0
	lR = m.G26
	lS = m.Env.PyDict_SetItem(m, f, aM, lR)
	a = m.M
	if lS < gd {
		c = j
		b = f
		d = gd
		e = aM
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ge {
		goto aw
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gf
	if gf != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aw:
	lT = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[291])))
	aN = Fn11007(m, lU)
	a = m.M
	if aN == 0 {
		gg = 0
		c = 57
		b = f
		d = gg
		e = gg
		goto a
	}
	gh = 0
	lV = m.G26
	lW = m.Env.PyDict_SetItem(m, f, aN, lV)
	a = m.M
	if lW < gh {
		c = j
		b = f
		d = gh
		e = aN
		goto a
	}
	gi = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gi {
		goto ax
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gj
	if gj != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ax:
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[247])))
	aO = Fn11007(m, lY)
	a = m.M
	if aO == 0 {
		gk = 0
		c = 58
		b = f
		d = gk
		e = gk
		goto a
	}
	gl = 0
	lZ = m.G26
	l1 = m.Env.PyDict_SetItem(m, f, aO, lZ)
	a = m.M
	if l1 < gl {
		c = j
		b = f
		d = gl
		e = aO
		goto a
	}
	gm = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gm {
		goto ay
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gn
	if gn != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ay:
	l2 = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[292])))
	aP = Fn11007(m, l3)
	a = m.M
	if aP == 0 {
		gp = 0
		c = 59
		b = f
		d = gp
		e = gp
		goto a
	}
	gq = 0
	l4 = m.G26
	l5 = m.Env.PyDict_SetItem(m, f, aP, l4)
	a = m.M
	if l5 < gq {
		c = j
		b = f
		d = gq
		e = aP
		goto a
	}
	gr = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gr {
		goto az
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gs
	if gs != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
az:
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[248])))
	aQ = Fn11007(m, l7)
	a = m.M
	if aQ == 0 {
		gt = 0
		c = 60
		b = f
		d = gt
		e = gt
		goto a
	}
	gu = 0
	l8 = m.G26
	l9 = m.Env.PyDict_SetItem(m, f, aQ, l8)
	a = m.M
	if l9 < gu {
		c = j
		b = f
		d = gu
		e = aQ
		goto a
	}
	gv = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gv {
		goto aA
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gw
	if gw != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aA:
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[293])))
	aR = Fn11007(m, mb)
	a = m.M
	if aR == 0 {
		gx = 0
		c = 61
		b = f
		d = gx
		e = gx
		goto a
	}
	gy = 0
	mc = m.G26
	md = m.Env.PyDict_SetItem(m, f, aR, mc)
	a = m.M
	if md < gy {
		c = j
		b = f
		d = gy
		e = aR
		goto a
	}
	gz = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gz {
		goto aB
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gA
	if gA != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aB:
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[266])))
	aS = Fn11007(m, mf)
	a = m.M
	if aS == 0 {
		gB = 0
		c = 62
		b = f
		d = gB
		e = gB
		goto a
	}
	gC = 0
	mg = m.G26
	mh = m.Env.PyDict_SetItem(m, f, aS, mg)
	a = m.M
	if mh < gC {
		c = j
		b = f
		d = gC
		e = aS
		goto a
	}
	gD = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gD {
		goto aC
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gE
	if gE != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aC:
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[250])))
	aT = Fn11007(m, mj)
	a = m.M
	if aT == 0 {
		gF = 0
		c = 63
		b = f
		d = gF
		e = gF
		goto a
	}
	gG = 0
	mk = m.G26
	ml = m.Env.PyDict_SetItem(m, f, aT, mk)
	a = m.M
	if ml < gG {
		c = j
		b = f
		d = gG
		e = aT
		goto a
	}
	gH = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gH {
		goto aD
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gI
	if gI != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aD:
	gJ = 0
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[252])))
	af = Fn11007(m, mn)
	a = m.M
	if af == 0 {
		c = 64
		b = f
		d = gJ
		e = 0
		goto a
	}
	a9 = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[284])))
	mp = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[278])))
	mq = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[211])))
	mr = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[294])))
	ag = Fn11006(m, a9+894000, mo, mp, mq, mr)
	a = m.M
	if ag == 0 {
		c = 64
		b = f
		d = gJ
		e = af
		goto a
	}
	ms = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	mt = m.Env.PyDict_SetItem(m, f, af, ag)
	a = m.M
	if !(0 <= mt) {
		c = j
		b = f
		d = ag
		e = af
		goto a
	}
	gK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gK {
		goto aE
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gL
	if gL != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aE:
	gM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gM {
		goto aF
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gN
	if gN != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aF:
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[268])))
	aU = Fn11007(m, mv)
	a = m.M
	if aU == 0 {
		gO = 0
		c = 65
		b = f
		d = gO
		e = gO
		goto a
	}
	gP = 0
	mw = m.G26
	mx = m.Env.PyDict_SetItem(m, f, aU, mw)
	a = m.M
	if mx < gP {
		c = j
		b = f
		d = aU
		e = gP
		goto a
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gQ {
		goto aG
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gR
	if gR != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aG:
	my = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[270])))
	aV = Fn11007(m, mz)
	a = m.M
	if aV == 0 {
		gS = 0
		c = 66
		b = f
		d = gS
		e = gS
		goto a
	}
	gT = 0
	mA = m.G26
	mB = m.Env.PyDict_SetItem(m, f, aV, mA)
	a = m.M
	if mB < gT {
		c = j
		b = f
		d = aV
		e = gT
		goto a
	}
	gU = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gU {
		goto aH
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gV
	if gV != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aH:
	b0 = 0
	mC = m.G28
	mD = m.G53
	mE = m.Env.PyDict_SetItem(m, f, mD, mC)
	a = m.M
	if !(b0 <= mE) {
		c = j
		b = f
		d = b0
		e = 0
		goto a
	}
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[262])))
	aW = Fn11007(m, mG)
	a = m.M
	if aW == 0 {
		c = 68
		b = f
		d = b0
		e = 0
		goto a
	}
	gW = 0
	mH = m.G26
	mI = m.Env.PyDict_SetItem(m, f, aW, mH)
	a = m.M
	if !(gW <= mI) {
		c = j
		b = f
		d = aW
		e = gW
		goto a
	}
	gX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gX {
		goto aI
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gY
	if gY != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aI:
	gZ = 0
	g0 = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[211])))
	mK = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[295])))
	mL = m.Env.PyDict_SetItem(m, mJ, mK, f)
	a = m.M
	if !(gZ <= mL) {
		c = 44
		b = f
		d = gZ
		e = 0
		goto a
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < g1 {
		goto aJ
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = g2
	if g2 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aJ:
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		h = x
		i = 72
		goto b
	}
	g3 = 0
	b1 = 72
	g4 = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[296])))
	mN = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[256])))
	mO = m.Env.PyDict_SetItem(m, s, mM, mN)
	a = m.M
	if !(g3 <= mO) {
		c = b1
		b = s
		d = g3
		e = 0
		goto a
	}
	b2 = 0
	g5 = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[275])))
	mQ = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[256])))
	mR = m.Env.PyDict_SetItem(m, s, mP, mQ)
	a = m.M
	if !(b2 <= mR) {
		c = b1
		b = s
		d = b2
		e = 0
		goto a
	}
	ba = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[297])))
	mT = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[278])))
	mU = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[211])))
	mV = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[298])))
	L = Fn11006(m, ba+894016, mS, mT, mU, mV)
	a = m.M
	if L == 0 {
		c = b1
		b = s
		d = b2
		e = 0
		goto a
	}
	mW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+76)) = s
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bb {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bb + 1
	if bb == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bb
	if bb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	g6 = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[211])))
	mY = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[297])))
	mZ = m.Env.PyDict_SetItem(m, mX, mY, L)
	a = m.M
	if !(0 <= mZ) {
		u = 72
		v = L
		goto f
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < g7 {
		goto aK
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = g8
	if g8 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aK:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		h = x
		i = 93
		goto b
	}
	bt = 93
	g9 = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[299])))
	m1 = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[300])))
	m2 = m.Env.PyDict_SetItem(m, p, m0, m1)
	a = m.M
	if m2 < 0 {
		u = bt
		v = p
		goto f
	}
	ha = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[296])))
	m4 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[256])))
	m5 = m.Env.PyDict_SetItem(m, p, m3, m4)
	a = m.M
	if m5 < 0 {
		u = bt
		v = p
		goto f
	}
	hb = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[275])))
	m7 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[256])))
	m8 = m.Env.PyDict_SetItem(m, p, m6, m7)
	a = m.M
	if m8 < 0 {
		u = bt
		v = p
		goto f
	}
	bc = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[301])))
	na = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[278])))
	nb = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[211])))
	nc = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[302])))
	N = Fn11006(m, bc+894032, m9, na, nb, nc)
	a = m.M
	if N == 0 {
		u = bt
		v = p
		goto f
	}
	nd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+76)) = p
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bd {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bd + 1
	if bd == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	hc = 0
	hd = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[211])))
	nf = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[301])))
	ng = m.Env.PyDict_SetItem(m, ne, nf, N)
	a = m.M
	if !(hc <= ng) {
		c = 93
		b = N
		d = hc
		e = 0
		goto a
	}
	he = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < he {
		goto aL
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hf
	if hf != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aL:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		h = x
		i = 106
		goto b
	}
	hg = 0
	b3 = 106
	hh = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[303])))
	ni = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[304])))
	nj = m.Env.PyDict_SetItem(m, t, nh, ni)
	a = m.M
	if !(hg <= nj) {
		c = b3
		b = t
		d = hg
		e = 0
		goto a
	}
	b4 = 0
	hi = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[275])))
	nl = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[276])))
	nm = m.Env.PyDict_SetItem(m, t, nk, nl)
	a = m.M
	if !(b4 <= nm) {
		c = b3
		b = t
		d = b4
		e = 0
		goto a
	}
	be = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[305])))
	no = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[278])))
	np = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[211])))
	nq = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[306])))
	O = Fn11006(m, be+894048, nn, no, np, nq)
	a = m.M
	if O == 0 {
		c = b3
		b = t
		d = b4
		e = 0
		goto a
	}
	nr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+76)) = t
	bf = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bf {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bf + 1
	if bf == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bf
	if bf != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	hj = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[211])))
	nt = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[305])))
	nu = m.Env.PyDict_SetItem(m, ns, nt, O)
	a = m.M
	if !(0 <= nu) {
		u = 106
		v = O
		goto f
	}
	hk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hk {
		goto aM
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hl
	if hl != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aM:
	P = m.Env.PyDict_New(m)
	a = m.M
	if P == 0 {
		goto d
	}
	hm = 1
	hn = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[307])))
	nw = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[308])))
	nx = m.Env.PyDict_SetItem(m, P, nv, nw)
	a = m.M
	if nx < 0 {
		u = hm
		v = P
		goto f
	}
	ho = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[211])))
	nz = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[309])))
	nA = m.Env.PyDict_SetItem(m, ny, nz, P)
	a = m.M
	if nA < 0 {
		u = hm
		v = P
		goto f
	}
	hp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hp {
		goto g
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hq
	if hq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto g
aR:
	nI = m.Env.PyErr_Occurred(m)
	a = m.M
	if nI != 0 {
		goto g
	}
	nJ = m.G1
	nK = m.G3
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	m.Env.PyErr_SetString(m, nL, nJ+46930)
	a = m.M
	goto g
aT:
	hH = 0
	goto aU
}
