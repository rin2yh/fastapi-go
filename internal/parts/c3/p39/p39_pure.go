//go:build !arm64 && !amd64

package p39

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p38"
	"unsafe"
)

func Fn5242(m *base.Module, l0 int32) int32 {
	a := m.M
	var iB, c, iC, c2, iD, iE, iF, c3, c4, bG, cc, c5, c6, c7, c8, c9 int32
	var da, cd, iG, iH, iI, iJ, ce, db, cf, dc, iK, dd, cg, iL, de, iM int32
	var df, dg, dh, di, dj, dk, dl, ch, z, aX, dm, dn, ci, iN, iO, aH int32
	var bH, am, iP, iQ, do, dp, iR, dq, dr, cj, aY, iS, iT, ck, bI, cl int32
	var cm, bJ, bK, cn, co, bL, cp, iU, iV, ds, dt, bM, iW, bN, du, dv int32
	var iX, dw, dx, cq, bO, dy, iY, dz, dA, cr, cs, dB, dC, dD, dE, dF int32
	var ct, cu, iZ, i0, i1, dG, bP, i2, dH, i3, dI, i4, i5, dJ, aZ, dK int32
	var dL, dM, dN, i6, i7, cv, i8, i9, ja, dO, dP, dQ, dR, dS, dT, dU int32
	var jb, jc, dV, jd, a0, a1, dW, dX, dY, dZ, d0, je, d1, jf, jg, jh int32
	var ji, jj, cw, jk, jl, jm, jn, cx, jo, jp, d2, jq, jr, js, jt, ju int32
	var jv, jw, jx, jy, jz, d3, jA, aI, jB, an, d4, jC, d5, aJ, d6, jD int32
	var jE, jF, d7, d8, d9, ea, eb, jG, jH, ao, ec, jI, ed, aK, ee, jJ int32
	var jK, jL, ef, eg, eh, ei, ej, jM, jN, ap, ek, jO, el, aL, em, jP int32
	var jQ, jR, en, eo, ep, eq, er, jS, jT, aq, es, jU, et, aM, eu, jV int32
	var jW, jX, ev, ew, ex, ey, a2, jY, jZ, j0, j1, k, a3, ez, eA, eB int32
	var eC, N, eD, aN, eE, j2, j3, j4, eF, eG, aO, eH, j5, j6, j7, eI int32
	var eJ, aP, eK, j8, j9, ka, eL, eM, aQ, eN, kb, kc, kd, eO, eP, aR int32
	var eQ, ke, kf, kg, eR, eS, eT, eU, cy, kh, ki, kj, kk, cz, kl, km int32
	var kn, ko, eV, cA, kp, eW, kq, I, kr, ks, eX, eY, eZ, kt, ku, e0 int32
	var cB, e1, kv, kw, e2, kx, ar, ky, e3, e4, kz, kA, kB, e5, e6, e7 int32
	var e8, e9, kC, kD, a4, aS, fa, fb, bQ, fc, kE, kF, kG, fd, fe, kH int32
	var kI, aT, ff, l, fg, fh, fi, o, cC, fj, fk, E, fl, a5, fm, fn int32
	var kJ, q, fo, fp, kK, kL, fq, fr, cD, J, fs, U, ft, fu, kM, kN int32
	var kO, fv, a6, kP, kQ, kR, kS, O, kT, kU, a7, kV, kW, kX, fw, kY int32
	var kZ, fx, fy, fz, fA, k0, k1, ak, cE, cF, cG, k2, fB, fC, fD, fE int32
	var k3, k4, k5, fF, fG, fH, fI, fJ, fK, fL, fM, k6, k7, n, fN, F int32
	var bR, fO, fP, P, fQ, bS, fR, fS, k8, V, fT, fU, k9, la, fV, fW int32
	var lb, lc, as, ld, fX, fY, le, lf, lg, fZ, f0, f1, f2, f3, f4, f5 int32
	var f6, f7, bT, lh, f8, li, lj, j, G, f9, bU, ga, lk, ll, lm, gb int32
	var gc, ln, lo, lp, gd, ge, lq, lr, ls, cH, a8, lt, lu, lv, lw, W int32
	var lx, a9, ly, lz, lA, gf, lB, lC, gg, gh, gi, gj, aU, r, gk, gl int32
	var lD, lE, lF, gm, gn, lG, lH, lI, gp, gq, lJ, lK, lL, cI, gr, lM int32
	var lN, lO, ba, lP, lQ, lR, lS, X, lT, bb, lU, lV, lW, gs, lX, lY int32
	var gt, gu, gv, gw, gx, lZ, l1, l2, at, l3, gy, gz, l4, l5, l6, gA int32
	var gB, gC, gD, cJ, cK, l7, gE, l8, b, H, gF, bV, gG, l9, ma, mb int32
	var gH, gI, mc, md, me, gJ, gK, mf, mg, mh, cL, bc, mi, mj, mk, ml int32
	var Y, mm, bd, mn, mo, mp, gL, mq, mr, gM, gN, gO, gP, Z, gQ, gR int32
	var gS, ms, mt, mu, cM, be, mv, mw, mx, my, au, mz, bf, gT, mA, mB int32
	var av, gU, gV, gW, mC, mD, mE, gX, mF, mG, gY, gZ, g0, g1, aa, g2 int32
	var g3, g4, mH, mI, mJ, cN, bg, mK, mL, mM, mN, aw, mO, bh, g5, mP int32
	var mQ, ax, g6, g7, g8, mR, mS, mT, g9, mU, mV, ha, hb, hc, hd, ab int32
	var he, hf, hg, mW, mX, mY, hh, bi, mZ, m0, m1, m2, ay, m3, bj, hi int32
	var m4, m5, az, hj, hk, hl, m6, m7, m8, hm, m9, na, hn, ho, hp, hq int32
	var aV, s, hr, hs, nb, nc, nd, ht, hu, ne, nf, ng, hv, hw, nh, ni int32
	var nj, cO, hx, nk, nl, nm, bk, nn, no, np, nq, ac, nr, bl, ns, nt int32
	var nu, hy, nv, nw, hz, hA, hB, hC, ad, cP, hD, hE, nx, ny, nz, bm int32
	var nA, nB, nC, nD, ae, nE, bn, nF, nG, nH, hF, nI, nJ, hG, hH, hI int32
	var hJ, bW, K, hK, hL, nK, nL, nM, cQ, hM, nN, nO, nP, bo, nQ, nR int32
	var nS, nT, af, nU, bp, nV, nW, nX, hN, nY, nZ, hO, hP, hQ, hR, hS int32
	var n0, n1, n2, aA, n3, hT, hU, n4, n5, n6, hV, hW, hX, hY, L, hZ int32
	var cR, h0, n7, n8, n9, h1, h2, oa, ob, oc, h3, bq, od, oe, of, og int32
	var al, oh, br, h4, h5, oi, oj, ok, h6, h7, aW, h8, h9, ol, om, on int32
	var ia, ib, bX, bY, bZ, b0, b1, b2, b3, b4, ic, ag, ah, id, A, B int32
	var C, D, Q, R, S, T, cS, ai, aj, aB, aC, aD, ie, cT, cU, cV int32
	var cW, cX, ig, t, p, u, v, w, x, y, ih, ii, b5, b6, b7, b8 int32
	var b9, ca, ij, ik, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, il, im int32
	var bC, bD, bE, bF, f, g, h, i, in, io, aE, aF, aG, ip, iq, ir int32
	var is, it, oo, op, oq, cY, cZ, iu, iv, d, e, or, iw, os, ot, c0 int32
	var ix, cb, ou, iy, iz, ov, ow, ox, oy, oz, oA, iA, c1 int32
	var oB int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iK, ky, kT, kU, k2, ld, lx, lT, l3, mm, mz, mO, m3, nr, nE, nU
	_, _ = n3, oh
	iB = m.G0
	c = iB - 256
	m.G0 = c
	iC = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[0])))
	if c2 == 0 {
		goto aO
	}
	if c2 != l0 {
		goto aP
	}
	c1 = 0
F:
	m.G0 = c + 256
	return c1
aO:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c3 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c3 + 1
aQ:
	c4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[0]))) = l0
	bG = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[1]))) = bG
	cc = 0
	if bG != 0 {
		goto aR
	}
	d = cc
	e = 1
a:
	or = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[0])))
	if iw == 0 {
		goto aS
	}
	os = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[1])))
	if d^1|base.B2i32(ot == 0) != 0 {
		cb = iw
		goto aT
	}
	c0 = m.G1
	Fn5262(m, c0+7408, e, c0+778)
	a = m.M
	ix = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[0])))
	if ix == 0 {
		goto i
	}
	cb = ix
aT:
	ou = m.G1
	*(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[0]))) = 0
	iy = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < iy {
		goto i
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = iz
	if iz != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
i:
	oz = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[0])))
	if oA != 0 {
		goto aU
	}
	iA = -1
aV:
	c1 = iA
	goto F
aP:
	iD = m.G1
	iE = m.G6
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	m.Env.PyErr_SetString(m, iF, iD+84102)
	a = m.M
	c1 = -1
	goto F
aR:
	c5 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < c5 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = c5 + 1
aW:
	c6 = m.G1
	c7 = m.Env.PyImport_AddModuleRef(m, c6+13360)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[2]))) = c7
	if c7 == 0 {
		d = cc
		e = 1
		goto a
	}
	c8 = m.G1
	c9 = m.Env.PyImport_AddModuleRef(m, c8+49106)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[3]))) = c9
	if c9 == 0 {
		d = cc
		e = 1
		goto a
	}
	da = 0
	cd = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[0])))
	iH = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[2])))
	iI = m.Env.PyObject_SetAttrString(m, iG, cd+71284, iH)
	a = m.M
	if !(da <= iI) {
		d = da
		e = 1
		goto a
	}
	iJ = m.G7
	ce = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if ce&-65536 == 51314688 {
		goto aX
	}
	db = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(ce) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(ce)>>(uint(db)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	cf = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cf + 7413
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cf + 38923
	dc = c + 48
	iK = m.Env.PyOS_snprintf(m, dc, int32(200), cf+58098, c+db)
	a = m.M
	dd = 1
	cg = 0
	iL = m.Env.PyErr_WarnEx(m, cg, dc, dd)
	a = m.M
	if iL < cg {
		d = cg
		e = dd
		goto a
	}
aX:
	de = 0
	iM = m.G1
	df = m.Env.PyTuple_New(m, de)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[4]))) = df
	if df == 0 {
		d = de
		e = 1
		goto a
	}
	dg = 0
	dh = m.G1
	di = m.Env.PyBytes_FromStringAndSize(m, dh+89434, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[5]))) = di
	if di == 0 {
		d = dg
		e = 1
		goto a
	}
	dj = 0
	dk = m.G1
	dl = m.Env.PyUnicode_FromStringAndSize(m, dk+89434, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[6]))) = dl
	if dl == 0 {
		d = dj
		e = 1
		goto a
	}
	ch = 0
	z = m.Env.PyBytes_FromStringAndSize(m, ch, int32(1733))
	a = m.M
	if z == ch {
		d = ch
		e = 1
		goto a
	}
	aX = z + 16
	dm = 0
	dn = dm
	ci = dm
aY:
	iN = m.G1
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(iN+380416+ci))))
	aH = dn
	bH = iO | 65280
	am = ci + 1
aZ:
	if bH&1 == 0 {
		goto a0
	}
	iP = m.G1
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(iP+380416+am))))
	*(*uint8)(unsafe.Add(a, uint32(aX+aH))) = uint8(iQ)
	do = 1
	bJ = aH + do
	bK = am + do
a1:
	if 1733 <= uint32(bJ) {
		goto a2
	}
	if bH&512 == 0 {
		dn = bJ
		ci = bK
		goto aY
	}
	aH = bJ
	bH = int32(uint32(bH) >> 1)
	am = bK
	goto aZ
a2:
	if bK != 1079 {
		goto a3
	}
	cn = 0
	co = cn
	bL = cn
	cp = cn
a4:
	iU = m.G1
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(iU+379936+bL))))
	ds = iV & 63
	dt = 0
	bM = m.Env.PyUnicode_DecodeUTF8(m, aX+co, ds, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bM
	if bM == dt {
		bN = bM
		goto G
	}
	if uint32(cp) < 15 {
		bN = bM
		goto G
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	iW = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bN = iW
G:
	if bN != 0 {
		goto a5
	}
	du = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < du {
		goto H
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dv
	if dv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	d = 0
	e = 1
	goto a
a0:
	dp = am + 2
	iR = m.G1
	dq = iR + 380416 + am
	dr = int32(*(*int8)(unsafe.Add(a, uint32(dq))))
	cj = dr & 255
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(dq+1))))
	if dr <= -1 {
		goto a6
	}
	ck = dp
	bI = aY
	cl = cj
I:
	cm = bI + 3
	if cm == 0 {
		goto a7
	}
	base.MemoryCopy(m, aX+aH, aX+(aH-(cl+bI))+-3, cm)
a7:
	bJ = cm + aH
	bK = ck
	goto a1
a6:
	if !(base.I32_extend8_s(aY) < 0) {
		ck = dp
		bI = aY & 31
		cl = aY<<2&384 + cj
		goto I
	}
	iS = m.G1
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(iS+380416+am+2))))
	ck = am + 3
	bI = iT
	cl = aY<<7&16256 + cj
	goto I
a3:
	oo = m.G1
	op = m.G6
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	m.Env.PyErr_SetString(m, oq, oo+57320)
	a = m.M
	cY = 0
	cZ = 1
	iu = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iu {
		d = cY
		e = cZ
		goto a
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iv
	if iv != 0 {
		d = cY
		e = cZ
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	d = cY
	e = cZ
	goto a
a8:
	cq = dw
	bO = -44
a9:
	dy = m.G1
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(dy+380368+bO+44))))
	dz = iY & 127
	dA = m.Env.PyBytes_FromStringAndSize(m, aX+cq, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dy+800052+bO+644))) = dA
	if dA != 0 {
		goto ba
	}
	cr = 0
	cs = 1
	dB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dB {
		d = cr
		e = cs
		goto a
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dC
	if dC != 0 {
		d = cr
		e = cs
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	d = cr
	e = cs
	goto a
a5:
	iX = m.G1
	*(*int32)(unsafe.Add(a, uint32(iX+800052+bL+176))) = bN
	dw = co + ds
	dx = cp + 1
	if dx != 106 {
		co = dw
		bL = bL + 4
		cp = dx
		goto a4
	}
	goto a8
bb:
	dE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dE {
		goto J
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dF
	if dF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	ct = 176
bc:
	cu = 1
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ+800052+ct)))
	i1 = m.Env.PyObject_Hash(m, i0)
	a = m.M
	if i1 == -1 {
		goto bd
	}
	dG = ct + 4
	if dG != 644 {
		ct = dG
		goto bc
	}
	bP = 0
	i2 = m.G1
	dH = m.Env.PyLong_FromLong(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[7]))) = dH
	if dH == bP {
		d = bP
		e = cu
		goto a
	}
	i3 = m.G1
	dI = m.Env.PyLong_FromLong(m, int32(413))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[8]))) = dI
	if dI == 0 {
		d = bP
		e = cu
		goto a
	}
	i4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i4 != 0 {
		goto c
	}
	i5 = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = i5
	dJ = 1
	aZ = m.Env.PyTuple_Pack(m, dJ, c)
	a = m.M
	if aZ == 0 {
		goto be
	}
	dK = m.G1
	dL = Fn5243(m, 0, dK+670896, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[9]))) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dM {
		cv = dL
		goto bf
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dN
	if dN != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bg:
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[9])))
	cv = i7
bf:
	if cv != 0 {
		dO = cv
		goto K
	}
be:
	i8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i8 == 0 {
		goto bh
	}
	d = 1
	e = dJ
	goto a
ba:
	dD = bO + 4
	if dD != 0 {
		cq = cq + dz
		bO = dD
		goto a9
	}
	goto bb
c:
	it = 1
	d = it
	e = it
	goto a
L:
	jh = m.Env.PyErr_Occurred(m)
	a = m.M
	if jh != 0 {
		goto c
	}
	ji = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[10])))
	if jj == 0 {
		goto bi
	}
	cw = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[0])))
	jl = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[11])))
	jm = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[12])))
	jn = m.Env.PyObject_SetAttr(m, jk, jl, jm)
	a = m.M
	if jn < 0 {
		goto c
	}
bi:
	cx = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cx == 0 {
		goto c
	}
	jo = m.G1
	jp = m.Env.PyDict_GetItemString(m, cx, jo+7413)
	a = m.M
	if jp != 0 {
		goto bj
	}
	d2 = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[0])))
	jr = m.Env.PyDict_SetItemString(m, cx, d2+7413, jq)
	a = m.M
	if jr < 0 {
		goto c
	}
bj:
	js = Fn5244(m)
	a = m.M
	if js < 0 {
		goto c
	}
	jt = Fn5245(m)
	a = m.M
	if jt < 0 {
		goto c
	}
	ju = Fn5246(m)
	a = m.M
	if ju < 0 {
		goto c
	}
	jv = Fn5247(m)
	a = m.M
	if jv < 0 {
		goto c
	}
	jw = Fn5248(m)
	a = m.M
	if jw < 0 {
		goto c
	}
	jx = Fn5249(m)
	a = m.M
	if jx < 0 {
		goto c
	}
	jy = Fn5250(m)
	a = m.M
	if jy < 0 {
		goto c
	}
	jz = Fn5251(m)
	a = m.M
	if jz < 0 {
		goto c
	}
	d3 = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jA
	aI = 1
	jB = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[14])))
	an = Fn5252(m, jB, c+48, aI)
	a = m.M
	if an != 0 {
		goto bk
	}
	d = aI
	e = 3
	goto a
bd:
	d = 0
	e = cu
	goto a
K:
	dP = m.G1
	dQ = 0
	dR = Fn5243(m, dO, dP+670984, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[15]))) = dR
	if dR == dQ {
		goto bl
	}
	dS = m.G1
	dT = 0
	dU = Fn5243(m, dT, dS+671004, dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[16]))) = dU
	if dU != 0 {
		goto bm
	}
bl:
	jb = m.Env.PyErr_Occurred(m)
	a = m.M
	if jb != 0 {
		goto c
	}
bm:
	jc = m.Env.PyErr_Occurred(m)
	a = m.M
	if jc != 0 {
		goto c
	}
	dV = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if dV == 0 {
		goto k
	}
	jd = m.G1
	a0 = m.Env.PyUnicode_FromStringAndSize(m, jd+80167, int32(9))
	a = m.M
	if a0 == 0 {
		goto k
	}
	a1 = m.Env.PyObject_GetItem(m, dV, a0)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dW {
		goto M
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dX
	if dX != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
M:
	if a1 == 0 {
		goto k
	}
	dY = m.Env.PyObject_IsTrue(m, a1)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dZ {
		goto N
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = d0
	if d0 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
N:
	if dY == -1 {
		goto k
	}
	je = m.G1
	*(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[17]))) = dY
	goto L
bh:
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[9])))
	dO = ja
	goto K
k:
	d1 = 1
	jf = m.G1
	*(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[17]))) = d1
	jg = m.Env.PyErr_Occurred(m)
	a = m.M
	if jg == 0 {
		goto L
	}
	d = 1
	e = d1
	goto a
bk:
	d4 = 3
	jC = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[13])))
	aJ = Fn5253(m, an, d5)
	a = m.M
	if aJ == 0 {
		ai = d4
		aj = an
		goto g
	}
	d6 = 0
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[1])))
	jF = m.Env.PyDict_SetItem(m, jE, d5, aJ)
	a = m.M
	if jF < d6 {
		Q = d4
		R = an
		S = aJ
		T = d6
		goto f
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d7 {
		goto O
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d8
	if d8 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
O:
	d9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d9 {
		goto P
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ea
	if ea != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
P:
	eb = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[19])))
	ao = Fn5252(m, jH, c+48, 1)
	a = m.M
	if ao != 0 {
		goto bn
	}
	d = 1
	e = 5
	goto a
l:
	if aG == 0 {
		goto p
	}
	ip = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ip {
		goto p
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = iq
	if iq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
p:
	if aF == 0 {
		d = aI
		e = aE
		goto a
	}
	ir = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ir {
		d = aI
		e = aE
		goto a
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = is
	if is != 0 {
		d = aI
		e = aE
		goto a
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	d = aI
	e = aE
	goto a
b:
	in = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < in {
		aE = f
		aF = h
		aG = i
		goto l
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = io
	if io != 0 {
		aE = f
		aF = h
		aG = i
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aE = f
	aF = h
	aG = i
	goto l
m:
	if bD == 0 {
		aE = bC
		aF = bE
		aG = bF
		goto l
	}
	f = bC
	g = bD
	h = bE
	i = bF
	goto b
q:
	il = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < il {
		bC = bx
		bD = by
		bE = bz
		bF = bB
		goto m
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = im
	if im != 0 {
		bC = bx
		bD = by
		bE = bz
		bF = bB
		goto m
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	bC = bx
	bD = by
	bE = bz
	bF = bB
	goto m
n:
	if bv == 0 {
		bC = bs
		bD = bt
		bE = bu
		bF = bw
		goto m
	}
	bx = bs
	by = bt
	bz = bu
	bA = bv
	bB = bw
	goto q
Q:
	ij = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ij {
		bs = b5
		bt = b7
		bu = b8
		bv = b9
		bw = ca
		goto n
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = ik
	if ik != 0 {
		bs = b5
		bt = b7
		bu = b8
		bv = b9
		bw = ca
		goto n
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	bs = b5
	bt = b7
	bu = b8
	bv = b9
	bw = ca
	goto n
d:
	ih = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ih {
		goto R
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ii
	if ii != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	if u == 0 {
		bs = t
		bt = v
		bu = w
		bv = x
		bw = y
		goto n
	}
	b5 = t
	b6 = u
	b7 = v
	b8 = w
	b9 = x
	ca = y
	goto Q
r:
	ig = 0
	t = cT
	p = cU
	u = ig
	v = cV
	w = cW
	x = ig
	y = cX
	goto d
j:
	ie = 0
	cT = aB
	cU = aC
	cV = ie
	cW = aD
	cX = ie
	goto r
g:
	aB = ai
	aC = aj
	aD = 0
	goto j
f:
	cS = 0
	t = Q
	p = R
	u = S
	v = cS
	w = T
	x = cS
	y = cS
	goto d
bn:
	ec = 5
	jI = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[18])))
	aK = Fn5253(m, ao, ed)
	a = m.M
	if aK == 0 {
		ai = ec
		aj = ao
		goto g
	}
	ee = 0
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[1])))
	jL = m.Env.PyDict_SetItem(m, jK, ed, aK)
	a = m.M
	if jL < ee {
		Q = ec
		R = ao
		S = aK
		T = ee
		goto f
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ef {
		goto S
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eg
	if eg != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
S:
	eh = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eh {
		goto T
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ei
	if ei != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
T:
	ej = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[21])))
	ap = Fn5252(m, jN, c+48, 1)
	a = m.M
	if ap == 0 {
		d = 1
		e = 6
		goto a
	}
	ek = 6
	jO = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[20])))
	aL = Fn5253(m, ap, el)
	a = m.M
	if aL == 0 {
		ai = ek
		aj = ap
		goto g
	}
	em = 0
	jP = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[1])))
	jR = m.Env.PyDict_SetItem(m, jQ, el, aL)
	a = m.M
	if jR < em {
		Q = ek
		R = ap
		S = aL
		T = em
		goto f
	}
	en = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < en {
		goto U
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eo
	if eo != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
U:
	ep = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ep {
		goto V
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eq
	if eq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
V:
	er = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[23])))
	aq = Fn5252(m, jT, c+48, 1)
	a = m.M
	if aq == 0 {
		d = 1
		e = 7
		goto a
	}
	es = 7
	jU = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[22])))
	aM = Fn5253(m, aq, et)
	a = m.M
	if aM == 0 {
		ai = es
		aj = aq
		goto g
	}
	eu = 0
	jV = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[1])))
	jX = m.Env.PyDict_SetItem(m, jW, et, aM)
	a = m.M
	if jX < eu {
		Q = es
		R = aq
		S = aM
		T = eu
		goto f
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ev {
		goto W
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ew
	if ew != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
W:
	ex = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ex {
		goto X
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ey
	if ey != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
X:
	a2 = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = j0
	oB = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = oB
	j1 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[28])))
	k = Fn5252(m, j1, c+48, 5)
	a = m.M
	if k == 0 {
		d = 1
		e = 8
		goto a
	}
	a3 = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[29])))
	eA = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[27])))
	eB = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[26])))
	eC = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[25])))
	N = 8
	eD = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[24])))
	aN = Fn5253(m, k, eD)
	a = m.M
	if aN == 0 {
		ai = N
		aj = k
		goto g
	}
	eE = 0
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[1])))
	j4 = m.Env.PyDict_SetItem(m, j3, eD, aN)
	a = m.M
	if j4 < eE {
		Q = N
		R = k
		S = aN
		T = eE
		goto f
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eF {
		goto Y
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eG
	if eG != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
Y:
	aO = Fn5253(m, k, eC)
	a = m.M
	if aO == 0 {
		ai = N
		aj = k
		goto g
	}
	eH = 0
	j5 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[1])))
	j7 = m.Env.PyDict_SetItem(m, j6, eC, aO)
	a = m.M
	if j7 < eH {
		Q = N
		R = k
		S = aO
		T = eH
		goto f
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eI {
		goto Z
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eJ
	if eJ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
Z:
	aP = Fn5253(m, k, eB)
	a = m.M
	if aP == 0 {
		ai = N
		aj = k
		goto g
	}
	eK = 0
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[1])))
	ka = m.Env.PyDict_SetItem(m, j9, eB, aP)
	a = m.M
	if ka < eK {
		Q = N
		R = k
		S = aP
		T = eK
		goto f
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eL {
		goto aa
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eM
	if eM != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aa:
	aQ = Fn5253(m, k, eA)
	a = m.M
	if aQ == 0 {
		ai = N
		aj = k
		goto g
	}
	eN = 0
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[1])))
	kd = m.Env.PyDict_SetItem(m, kc, eA, aQ)
	a = m.M
	if kd < eN {
		Q = N
		R = k
		S = aQ
		T = eN
		goto f
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eO {
		goto ab
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eP
	if eP != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ab:
	aR = Fn5253(m, k, ez)
	a = m.M
	if aR == 0 {
		ai = N
		aj = k
		goto g
	}
	eQ = 0
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[1])))
	kg = m.Env.PyDict_SetItem(m, kf, ez, aR)
	a = m.M
	if kg < eQ {
		Q = N
		R = k
		S = aR
		T = eQ
		goto f
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eR {
		goto ac
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eS
	if eS != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ac:
	eT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eT {
		goto ad
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eU
	if eU != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ad:
	cy = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[1])))
	ki = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[30])))
	kj = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[31])))
	kk = m.Env.PyDict_SetItem(m, kh, ki, kj)
	a = m.M
	if !(0 <= kk) {
		d = 1
		e = 10
		goto a
	}
	cz = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[1])))
	km = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[32])))
	kn = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[33])))
	ko = m.Env.PyDict_SetItem(m, kl, km, kn)
	a = m.M
	if !(0 <= ko) {
		d = 1
		e = 11
		goto a
	}
	eV = 0
	cA = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[4])))
	eW = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[34])))
	kq = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[35])))
	I = Fn5254(m, eV, kp, eW, eW, kq, eV)
	a = m.M
	if I == 0 {
		d = 1
		e = 14
		goto a
	}
	kr = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ks = m.G9
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[4])))
	eZ = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[36])))
	if kr != ks {
		goto bo
	}
	kt = m.Env.PyDict_SetItem(m, I, eZ, eY)
	a = m.M
	e0 = kt
bp:
	cB = 0
	if cB <= e0 {
		goto bq
	}
	aB = 15
	aC = I
	aD = cB
	goto j
bo:
	ku = m.Env.PyObject_SetItem(m, I, eZ, eY)
	a = m.M
	e0 = ku
	goto bp
bq:
	e1 = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[4])))
	kw = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[34])))
	e2 = 14
	kx = m.G8
	ar = Fn5255(m, kx, kw, kv, I)
	a = m.M
	if ar == 0 {
		aB = e2
		aC = I
		aD = cB
		goto j
	}
	ky = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	e3 = 0
	e4 = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[1])))
	kA = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[34])))
	kB = m.Env.PyDict_SetItem(m, kz, kA, ar)
	a = m.M
	if kB < e3 {
		Q = e2
		R = I
		S = ar
		T = e3
		goto f
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < e5 {
		goto ae
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = e6
	if e6 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ae:
	e7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e7 {
		goto af
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e8
	if e8 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
af:
	e9 = 18
	kC = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[34])))
	a4 = Fn5256(m, kD)
	a = m.M
	if a4 == 0 {
		d = 1
		e = e9
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	aS = Fn5257(m, a4, c+52, -2147483648)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fa {
		goto ag
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fb
	if fb != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ag:
	if aS == 0 {
		d = 1
		e = e9
		goto a
	}
	bQ = 0
	fc = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[1])))
	kF = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[37])))
	kG = m.Env.PyDict_SetItem(m, kE, kF, aS)
	a = m.M
	if !(bQ <= kG) {
		aB = 18
		aC = aS
		aD = bQ
		goto j
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fd {
		goto ah
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fe
	if fe != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ah:
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[20])))
	aT = Fn5256(m, kI)
	a = m.M
	if aT == 0 {
		d = 1
		e = 21
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aT
	ff = 21
	l = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if l == 0 {
		aB = ff
		aC = aT
		aD = bQ
		goto j
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fg {
		goto ai
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fh
	if fh != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ai:
	fi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fi {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fi + 1
br:
	o = Fn5258(m, l)
	a = m.M
	if o == 0 {
		cC = 0
		t = ff
		p = l
		u = cC
		v = cC
		w = bQ
		x = l
		y = cC
		goto d
	}
	fj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fj {
		goto aj
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fk
	if fk != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aj:
	E = Fn5259(m, o)
	a = m.M
	if E != 0 {
		goto bs
	}
	b1 = 21
	b2 = o
	b3 = 0
	b4 = l
s:
	ic = 0
	b5 = b1
	b6 = b2
	b7 = b3
	b8 = ic
	b9 = b4
	ca = ic
	goto Q
e:
	cT = A
	cU = B
	cV = C
	cW = D
	cX = 0
	goto r
h:
	id = 0
	f = ag
	g = ah
	h = id
	i = id
	goto b
bs:
	fl = 0
	a5 = 21
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[38])))
	kJ = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[35])))
	q = Fn5254(m, E, o, fn, fn, kJ, fl)
	a = m.M
	if q == 0 {
		fo = 0
		t = a5
		p = E
		u = o
		v = fo
		w = fl
		x = l
		y = fo
		goto d
	}
	if o == l {
		goto bt
	}
	fp = 0
	kK = m.G1
	kL = m.Env.PyDict_SetItemString(m, q, kK+71720, l)
	a = m.M
	if kL < fp {
		cE = a5
		cF = fp
		cG = l
		goto t
	}
bt:
	fq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fq {
		goto ak
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fr
	if fr != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ak:
	cD = 0
	J = m.Env.PyList_New(m, cD)
	a = m.M
	if J != 0 {
		goto bu
	}
	fs = 0
	t = a5
	p = E
	u = o
	v = q
	w = cD
	x = fs
	y = fs
	goto d
bv:
	k2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	Fn5261(m, J, ak)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fB {
		goto al
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fC
	if fC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
al:
	fD = 0
	fE = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[1])))
	k4 = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[38])))
	k5 = m.Env.PyDict_SetItem(m, k3, k4, ak)
	a = m.M
	if fD <= k5 {
		goto bw
	}
	t = a5
	p = E
	u = o
	v = q
	w = ak
	x = 0
	y = fD
	goto d
t:
	t = cE
	p = E
	u = o
	v = q
	w = cF
	x = cG
	y = 0
	goto d
bu:
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		cE = 22
		cF = cD
		cG = J
		goto t
	}
	ft = 0
	fu = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[39])))
	kN = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[40])))
	kO = m.Env.PyDict_SetItem(m, U, kM, kN)
	a = m.M
	if !(ft <= kO) {
		t = 22
		p = E
		u = o
		v = q
		w = ft
		x = J
		y = U
		goto d
	}
	fv = 0
	a6 = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[41])))
	kQ = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[35])))
	kR = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[1])))
	kS = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[42])))
	O = Fn5260(m, a6+670720, fv, kP, kQ, kR, kS)
	a = m.M
	if O == 0 {
		t = 22
		p = E
		u = o
		v = q
		w = fv
		x = J
		y = U
		goto d
	}
	kT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	kU = m.Env.PyList_Append(m, J, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+76)) = U
	a7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a7 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a7 + 1
	if a7 == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a7
	if a7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
u:
	kV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	kW = m.G9
	kX = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[43])))
	if kV != kW {
		goto bx
	}
	kY = m.Env.PyDict_SetItem(m, q, fw, O)
	a = m.M
	fx = kY
by:
	fy = 0
	if fy <= fx {
		goto bz
	}
	t = 22
	p = E
	u = o
	v = q
	w = O
	x = J
	y = fy
	goto d
bx:
	kZ = m.Env.PyObject_SetItem(m, q, fw, O)
	a = m.M
	fx = kZ
	goto by
bz:
	fz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fz {
		goto am
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fA
	if fA != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
am:
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[38])))
	ak = Fn5255(m, E, k1, o, q)
	a = m.M
	if ak != 0 {
		goto bv
	}
	cE = a5
	cF = 0
	cG = J
	goto t
bw:
	fF = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fF {
		goto an
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fG
	if fG != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
an:
	fH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fH {
		goto ao
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fI
	if fI != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ao:
	fJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fJ {
		goto ap
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fK
	if fK != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ap:
	fL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fL {
		goto aq
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fM
	if fM != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aq:
	k6 = m.G15
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = k7
	n = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if n == 0 {
		d = 1
		e = 26
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fN {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fN + 1
bA:
	F = Fn5258(m, n)
	a = m.M
	if F == 0 {
		bR = 0
		t = 26
		p = n
		u = n
		v = bR
		w = bR
		x = bR
		y = bR
		goto d
	}
	fO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fO {
		goto ar
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fP
	if fP != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ar:
	P = Fn5259(m, F)
	a = m.M
	if P == 0 {
		b1 = 26
		b2 = n
		b3 = F
		b4 = 0
		goto s
	}
	fQ = 0
	bS = 26
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[44])))
	k8 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[35])))
	V = Fn5254(m, P, F, fS, fS, k8, fQ)
	a = m.M
	if V == 0 {
		fT = 0
		t = bS
		p = P
		u = n
		v = F
		w = fT
		x = fT
		y = fQ
		goto d
	}
	if F == n {
		goto bB
	}
	fU = 0
	k9 = m.G1
	la = m.Env.PyDict_SetItemString(m, V, k9+71720, n)
	a = m.M
	if !(fU <= la) {
		t = bS
		p = P
		u = n
		v = F
		w = V
		x = 0
		y = fU
		goto d
	}
bB:
	fV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fV {
		goto as
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fW
	if fW != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
as:
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[44])))
	as = Fn5255(m, P, lc, F, V)
	a = m.M
	if as == 0 {
		A = bS
		B = P
		C = F
		D = V
		goto e
	}
	ld = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	fX = 0
	fY = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[1])))
	lf = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[44])))
	lg = m.Env.PyDict_SetItem(m, le, lf, as)
	a = m.M
	if !(fX <= lg) {
		t = bS
		p = P
		u = as
		v = F
		w = V
		x = 0
		y = fX
		goto d
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fZ {
		goto at
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = f0
	if f0 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
at:
	f1 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < f1 {
		goto au
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = f2
	if f2 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
au:
	f3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < f3 {
		goto av
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f4
	if f4 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
av:
	f5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < f5 {
		goto aw
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = f6
	if f6 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aw:
	f7 = 0
	bT = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[4])))
	f8 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[45])))
	li = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[35])))
	lj = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[46])))
	j = Fn5254(m, f7, lh, f8, f8, li, lj)
	a = m.M
	if j == 0 {
		d = 1
		e = 30
		goto a
	}
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		f = 33
		g = j
		h = 0
		i = f7
		goto b
	}
	f9 = 0
	bU = 33
	ga = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[47])))
	ll = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[24])))
	lm = m.Env.PyDict_SetItem(m, G, lk, ll)
	a = m.M
	if lm < f9 {
		A = bU
		B = G
		C = j
		D = f9
		goto e
	}
	gb = 0
	gc = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[48])))
	lo = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[49])))
	lp = m.Env.PyDict_SetItem(m, G, ln, lo)
	a = m.M
	if lp < gb {
		A = bU
		B = G
		C = j
		D = gb
		goto e
	}
	gd = 0
	ge = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[39])))
	lr = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[40])))
	ls = m.Env.PyDict_SetItem(m, G, lq, lr)
	a = m.M
	if ls < gd {
		A = bU
		B = G
		C = j
		D = gd
		goto e
	}
	cH = 0
	a8 = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[50])))
	lu = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[35])))
	lv = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[1])))
	lw = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[51])))
	W = Fn5260(m, a8+670736, cH, lt, lu, lv, lw)
	a = m.M
	if W == cH {
		bX = bU
		bY = G
		bZ = j
		b0 = cH
		goto o
	}
	lx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+76)) = G
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a9 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a9 + 1
	if a9 == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a9
	if a9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	ly = *(*int32)(unsafe.Add(a, uint32(j)+4))
	lz = m.G9
	lA = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[43])))
	if ly != lz {
		goto bC
	}
	lB = m.Env.PyDict_SetItem(m, j, gf, W)
	a = m.M
	gg = lB
bD:
	gh = 0
	if gh <= gg {
		goto bE
	}
	f = 33
	g = j
	h = W
	i = gh
	goto b
o:
	cT = bX
	cU = bY
	cV = bZ
	cW = 0
	cX = b0
	goto r
bC:
	lC = m.Env.PyObject_SetItem(m, j, gf, W)
	a = m.M
	gg = lC
	goto bD
bE:
	gi = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gi {
		goto ax
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gj
	if gj != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ax:
	aU = 37
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		ag = aU
		ah = j
		goto h
	}
	gk = 0
	gl = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[52])))
	lE = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[27])))
	lF = m.Env.PyDict_SetItem(m, r, lD, lE)
	a = m.M
	if lF < gk {
		f = aU
		g = j
		h = r
		i = gk
		goto b
	}
	gm = 0
	gn = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[53])))
	lH = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[26])))
	lI = m.Env.PyDict_SetItem(m, r, lG, lH)
	a = m.M
	if lI < gm {
		f = aU
		g = j
		h = r
		i = gm
		goto b
	}
	gp = 0
	gq = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[54])))
	lK = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[29])))
	lL = m.Env.PyDict_SetItem(m, r, lJ, lK)
	a = m.M
	if lL < gp {
		f = aU
		g = j
		h = r
		i = gp
		goto b
	}
	cI = 0
	gr = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[39])))
	lN = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[40])))
	lO = m.Env.PyDict_SetItem(m, r, lM, lN)
	a = m.M
	if lO < cI {
		f = aU
		g = j
		h = r
		i = cI
		goto b
	}
	ba = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[55])))
	lQ = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[35])))
	lR = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[1])))
	lS = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[56])))
	X = Fn5260(m, ba+670752, 8, lP, lQ, lR, lS)
	a = m.M
	if X == 0 {
		f = aU
		g = j
		h = r
		i = cI
		goto b
	}
	lT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = r
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bb {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bb + 1
	if bb == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bb
	if bb != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	lU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	lV = m.G9
	lW = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[57])))
	if lU != lV {
		goto bF
	}
	lX = m.Env.PyDict_SetItem(m, j, gs, X)
	a = m.M
	gt = lX
bG:
	gu = 0
	if gu <= gt {
		goto bH
	}
	A = 37
	B = X
	C = j
	D = gu
	goto e
bF:
	lY = m.Env.PyObject_SetItem(m, j, gs, X)
	a = m.M
	gt = lY
	goto bG
bH:
	gv = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gv {
		goto ay
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gw
	if gw != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ay:
	gx = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[4])))
	l1 = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[45])))
	l2 = m.G8
	at = Fn5255(m, l2, l1, lZ, j)
	a = m.M
	if at == 0 {
		ag = 30
		ah = j
		goto h
	}
	l3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	gy = 0
	gz = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[1])))
	l5 = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[45])))
	l6 = m.Env.PyDict_SetItem(m, l4, l5, at)
	a = m.M
	if !(gy <= l6) {
		A = 30
		B = at
		C = j
		D = gy
		goto e
	}
	gA = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gA {
		goto az
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gB
	if gB != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
az:
	gC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gC {
		goto aA
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gD
	if gD != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aA:
	cJ = 0
	cK = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[4])))
	gE = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[58])))
	l8 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[35])))
	b = Fn5254(m, cJ, l7, gE, gE, l8, cJ)
	a = m.M
	if b == 0 {
		d = 1
		e = 45
		goto a
	}
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		f = 46
		g = b
		h = 0
		i = cJ
		goto b
	}
	gF = 0
	bV = 46
	gG = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[47])))
	ma = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[24])))
	mb = m.Env.PyDict_SetItem(m, H, l9, ma)
	a = m.M
	if mb < gF {
		A = bV
		B = H
		C = b
		D = gF
		goto e
	}
	gH = 0
	gI = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[48])))
	md = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[49])))
	me = m.Env.PyDict_SetItem(m, H, mc, md)
	a = m.M
	if me < gH {
		A = bV
		B = H
		C = b
		D = gH
		goto e
	}
	gJ = 0
	gK = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[39])))
	mg = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[40])))
	mh = m.Env.PyDict_SetItem(m, H, mf, mg)
	a = m.M
	if mh < gJ {
		A = bV
		B = H
		C = b
		D = gJ
		goto e
	}
	cL = 0
	bc = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[59])))
	mj = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[35])))
	mk = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[1])))
	ml = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[60])))
	Y = Fn5260(m, bc+670768, cL, mi, mj, mk, ml)
	a = m.M
	if Y == cL {
		bX = bV
		bY = H
		bZ = b
		b0 = cL
		goto o
	}
	mm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+76)) = H
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bd {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bd + 1
	if bd == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bd
	if bd != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	mn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mo = m.G9
	mp = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[43])))
	if mn != mo {
		goto bI
	}
	mq = m.Env.PyDict_SetItem(m, b, gL, Y)
	a = m.M
	gM = mq
bJ:
	gN = 0
	if gN <= gM {
		goto bK
	}
	f = 46
	g = b
	h = Y
	i = gN
	goto b
bI:
	mr = m.Env.PyObject_SetItem(m, b, gL, Y)
	a = m.M
	gM = mr
	goto bJ
bK:
	gO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gO {
		goto aB
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gP
	if gP != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aB:
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		ag = 56
		ah = b
		goto h
	}
	gQ = 0
	gR = 56
	gS = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[39])))
	mt = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[27])))
	mu = m.Env.PyDict_SetItem(m, Z, ms, mt)
	a = m.M
	if mu < gQ {
		b1 = gR
		b2 = Z
		b3 = b
		b4 = gQ
		goto s
	}
	cM = 0
	be = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[61])))
	mw = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[35])))
	mx = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[1])))
	my = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[62])))
	au = Fn5260(m, be+670784, cM, mv, mw, mx, my)
	a = m.M
	if au == cM {
		b1 = gR
		b2 = Z
		b3 = b
		b4 = cM
		goto s
	}
	mz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+76)) = Z
	bf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bf {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bf + 1
	if bf == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bf
	if bf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	gT = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gT
	mA = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = au
	av = Fn5257(m, mB, c+52, -2147483647)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gU {
		goto aC
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gV
	if gV != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aC:
	gW = 56
	if av == 0 {
		f = gW
		g = b
		h = 0
		i = gT
		goto b
	}
	mC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mD = m.G9
	mE = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[52])))
	if mC != mD {
		goto bL
	}
	mF = m.Env.PyDict_SetItem(m, b, gX, av)
	a = m.M
	gY = mF
bM:
	gZ = 0
	if gY < gZ {
		f = gW
		g = b
		h = av
		i = gZ
		goto b
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < g0 {
		goto aD
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = g1
	if g1 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aD:
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa != 0 {
		goto bN
	}
	ag = 61
	ah = b
	goto h
bL:
	mG = m.Env.PyObject_SetItem(m, b, gX, av)
	a = m.M
	gY = mG
	goto bM
bN:
	g2 = 0
	g3 = 61
	g4 = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[39])))
	mI = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[26])))
	mJ = m.Env.PyDict_SetItem(m, aa, mH, mI)
	a = m.M
	if mJ < g2 {
		A = g3
		B = aa
		C = b
		D = g2
		goto e
	}
	cN = 0
	bg = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[64])))
	mL = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[35])))
	mM = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[1])))
	mN = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[65])))
	aw = Fn5260(m, bg+670800, cN, mK, mL, mM, mN)
	a = m.M
	if aw == cN {
		A = g3
		B = aa
		C = b
		D = cN
		goto e
	}
	mO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+76)) = aa
	bh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bh {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bh + 1
	if bh == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bh
	if bh != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
z:
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g5
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aw
	ax = Fn5257(m, mQ, c+52, -2147483647)
	a = m.M
	g6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < g6 {
		goto aE
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = g7
	if g7 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aE:
	g8 = 61
	if ax == 0 {
		f = g8
		g = b
		h = 0
		i = g5
		goto b
	}
	mR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mS = m.G9
	mT = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[53])))
	if mR != mS {
		goto bO
	}
	mU = m.Env.PyDict_SetItem(m, b, g9, ax)
	a = m.M
	ha = mU
bP:
	hb = 0
	if ha < hb {
		f = g8
		g = b
		h = ax
		i = hb
		goto b
	}
	hc = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hc {
		goto aF
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hd
	if hd != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aF:
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab != 0 {
		goto bQ
	}
	ag = 66
	ah = b
	goto h
bO:
	mV = m.Env.PyObject_SetItem(m, b, g9, ax)
	a = m.M
	ha = mV
	goto bP
bQ:
	he = 0
	hf = 66
	hg = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[39])))
	mX = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[29])))
	mY = m.Env.PyDict_SetItem(m, ab, mW, mX)
	a = m.M
	if !(he <= mY) {
		bx = hf
		by = b
		bz = he
		bA = ab
		bB = 0
		goto q
	}
	hh = 0
	bi = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[66])))
	m0 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[35])))
	m1 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[1])))
	m2 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[67])))
	ay = Fn5260(m, bi+670816, hh, mZ, m0, m1, m2)
	a = m.M
	if ay == 0 {
		bx = hf
		by = b
		bz = hh
		bA = ab
		bB = 0
		goto q
	}
	m3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+76)) = ab
	bj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bj {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bj + 1
	if bj == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bj
	if bj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
A:
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hi
	m4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ay
	az = Fn5257(m, m5, c+52, -2147483647)
	a = m.M
	hj = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hj {
		goto aG
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hk
	if hk != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aG:
	hl = 66
	if az == 0 {
		f = hl
		g = b
		h = 0
		i = hi
		goto b
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m7 = m.G9
	m8 = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[54])))
	if m6 != m7 {
		goto bR
	}
	m9 = m.Env.PyDict_SetItem(m, b, hm, az)
	a = m.M
	hn = m9
bS:
	ho = 0
	if hn < ho {
		f = hl
		g = b
		h = az
		i = ho
		goto b
	}
	hp = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hp {
		goto aH
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hq
	if hq != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aH:
	aV = 71
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		ag = aV
		ah = b
		goto h
	}
	hr = 0
	hs = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[52])))
	nc = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[27])))
	nd = m.Env.PyDict_SetItem(m, s, nb, nc)
	a = m.M
	if nd < hr {
		f = aV
		g = b
		h = s
		i = hr
		goto b
	}
	ht = 0
	hu = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[53])))
	nf = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[26])))
	ng = m.Env.PyDict_SetItem(m, s, ne, nf)
	a = m.M
	if ng < ht {
		f = aV
		g = b
		h = s
		i = ht
		goto b
	}
	hv = 0
	hw = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[54])))
	ni = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[29])))
	nj = m.Env.PyDict_SetItem(m, s, nh, ni)
	a = m.M
	if nj < hv {
		f = aV
		g = b
		h = s
		i = hv
		goto b
	}
	cO = 0
	hx = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[39])))
	nl = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[40])))
	nm = m.Env.PyDict_SetItem(m, s, nk, nl)
	a = m.M
	if nm < cO {
		f = aV
		g = b
		h = s
		i = cO
		goto b
	}
	bk = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[68])))
	no = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[35])))
	np = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[1])))
	nq = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[69])))
	ac = Fn5260(m, bk+670832, 8, nn, no, np, nq)
	a = m.M
	if ac == 0 {
		f = aV
		g = b
		h = s
		i = cO
		goto b
	}
	nr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+76)) = s
	bl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bl {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bl + 1
	if bl == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bl
	if bl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	ns = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nt = m.G9
	nu = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[57])))
	if ns != nt {
		goto bT
	}
	nv = m.Env.PyDict_SetItem(m, b, hy, ac)
	a = m.M
	hz = nv
bU:
	hA = 0
	if hA <= hz {
		goto bV
	}
	A = 71
	B = ac
	C = b
	D = hA
	goto e
bR:
	na = m.Env.PyObject_SetItem(m, b, hm, az)
	a = m.M
	hn = na
	goto bS
bT:
	nw = m.Env.PyObject_SetItem(m, b, hy, ac)
	a = m.M
	hz = nw
	goto bU
bV:
	hB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hB {
		goto aI
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hC
	if hC != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aI:
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		ag = 104
		ah = b
		goto h
	}
	cP = 0
	hD = 104
	hE = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[39])))
	ny = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[25])))
	nz = m.Env.PyDict_SetItem(m, ad, nx, ny)
	a = m.M
	if nz < cP {
		bX = hD
		bY = ad
		bZ = b
		b0 = cP
		goto o
	}
	bm = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[70])))
	nB = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[35])))
	nC = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[1])))
	nD = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[71])))
	ae = Fn5260(m, bm+670848, 8, nA, nB, nC, nD)
	a = m.M
	if ae == 0 {
		bX = hD
		bY = ad
		bZ = b
		b0 = cP
		goto o
	}
	nE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = ad
	bn = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bn {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bn + 1
	if bn == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bn
	if bn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
C:
	nF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nG = m.G9
	nH = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[72])))
	if nF != nG {
		goto bW
	}
	nI = m.Env.PyDict_SetItem(m, b, hF, ae)
	a = m.M
	hG = nI
bX:
	hH = 0
	if hH <= hG {
		goto bY
	}
	f = 104
	g = b
	h = ae
	i = hH
	goto b
bW:
	nJ = m.Env.PyObject_SetItem(m, b, hF, ae)
	a = m.M
	hG = nJ
	goto bX
bY:
	hI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hI {
		goto aJ
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hJ
	if hJ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aJ:
	bW = 115
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		ag = bW
		ah = b
		goto h
	}
	hK = 0
	hL = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[73])))
	nL = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[25])))
	nM = m.Env.PyDict_SetItem(m, K, nK, nL)
	a = m.M
	if nM < hK {
		f = bW
		g = b
		h = K
		i = hK
		goto b
	}
	cQ = 0
	hM = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[39])))
	nO = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[40])))
	nP = m.Env.PyDict_SetItem(m, K, nN, nO)
	a = m.M
	if nP < cQ {
		f = bW
		g = b
		h = K
		i = cQ
		goto b
	}
	bo = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[74])))
	nR = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[35])))
	nS = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[1])))
	nT = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[75])))
	af = Fn5260(m, bo+670864, 8, nQ, nR, nS, nT)
	a = m.M
	if af == 0 {
		f = bW
		g = b
		h = K
		i = cQ
		goto b
	}
	nU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = K
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bp + 1
	if bp == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bp
	if bp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	nV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nW = m.G9
	nX = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[76])))
	if nV != nW {
		goto bZ
	}
	nY = m.Env.PyDict_SetItem(m, b, hN, af)
	a = m.M
	hO = nY
b0:
	hP = 0
	if hP <= hO {
		goto b1
	}
	A = 115
	B = af
	C = b
	D = hP
	goto e
bZ:
	nZ = m.Env.PyObject_SetItem(m, b, hN, af)
	a = m.M
	hO = nZ
	goto b0
b1:
	hQ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hQ {
		goto aK
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hR
	if hR != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aK:
	hS = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[4])))
	n1 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[58])))
	n2 = m.G8
	aA = Fn5255(m, n2, n1, n0, b)
	a = m.M
	if aA == 0 {
		ag = 45
		ah = b
		goto h
	}
	n3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	hT = 0
	hU = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[1])))
	n5 = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[58])))
	n6 = m.Env.PyDict_SetItem(m, n4, n5, aA)
	a = m.M
	if !(hT <= n6) {
		A = 45
		B = aA
		C = b
		D = hT
		goto e
	}
	hV = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hV {
		goto aL
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hW
	if hW != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aL:
	hX = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < hX {
		goto aM
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = hY
	if hY != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aM:
	L = m.Env.PyDict_New(m)
	a = m.M
	if L == 0 {
		d = 1
		e = 125
		goto a
	}
	hZ = 0
	cR = 125
	h0 = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[52])))
	n8 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[27])))
	n9 = m.Env.PyDict_SetItem(m, L, n7, n8)
	a = m.M
	if !(hZ <= n9) {
		f = cR
		g = L
		h = 0
		i = hZ
		goto b
	}
	h1 = 0
	h2 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[39])))
	ob = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[77])))
	oc = m.Env.PyDict_SetItem(m, L, oa, ob)
	a = m.M
	if !(h1 <= oc) {
		f = cR
		g = L
		h = 0
		i = h1
		goto b
	}
	h3 = 0
	bq = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[78])))
	oe = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[35])))
	of = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[1])))
	og = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[79])))
	al = Fn5260(m, bq+670880, h3, od, oe, of, og)
	a = m.M
	if al == 0 {
		f = cR
		g = L
		h = h3
		i = 0
		goto b
	}
	oh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+76)) = L
	br = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < br {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = br + 1
	if br == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = br
	if br != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
E:
	h4 = 0
	h5 = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[1])))
	oj = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[78])))
	ok = m.Env.PyDict_SetItem(m, oi, oj, al)
	a = m.M
	if !(h4 <= ok) {
		aB = 125
		aC = al
		aD = h4
		goto j
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < h6 {
		goto aN
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = h7
	if h7 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aN:
	aW = m.Env.PyDict_New(m)
	a = m.M
	if aW == 0 {
		goto c
	}
	h8 = 0
	h9 = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[1])))
	om = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[80])))
	on = m.Env.PyDict_SetItem(m, ol, om, aW)
	a = m.M
	if !(h8 <= on) {
		aB = 1
		aC = aW
		aD = h8
		goto j
	}
	ia = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ia {
		goto i
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ib
	if ib != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	goto i
aS:
	ov = m.Env.PyErr_Occurred(m)
	a = m.M
	if ov != 0 {
		goto i
	}
	ow = m.G1
	ox = m.G3
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	m.Env.PyErr_SetString(m, oy, ow+7408)
	a = m.M
	goto i
aU:
	iA = 0
	goto aV
}
func Fn6619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var mA, b, d, fh, dK, dL, fi, dM, fj, fk, mB, mC, bg, mD, cM, fl int32
	var cN, fm, j, c, mE, fn, mF, fo, mG, cO, mH, mI, mJ, fp, fq, cP int32
	var fr, fs, ft, mK, aJ, fu, fv, fw, fx, mL, mM, fy, mN, fz, mO, mP int32
	var at, cQ, fA, fB, fC, fD, cR, mQ, mR, fE, mS, fF, mT, mU, mV, s int32
	var fG, mW, dN, mX, bh, fH, fI, mY, mZ, m0, fJ, C, m1, fK, m2, fL int32
	var m3, m4, au, fM, fN, fO, m5, fP, m6, fQ, m7, m8, aK, fR, m9, na int32
	var dO, dP, fS, fT, fU, fV, fW, aL, fX, bi, fY, i, fZ, f0, f1, f2 int32
	var f3, f4, f5, f6, f7, nb, nc, f8, f9, cS, ga, nd, gb, dQ, gc, gd int32
	var bj, ne, nf, ng, nh, dR, ge, gf, gg, ni, nj, nk, cT, gh, dS, gi int32
	var gj, dT, gk, bk, bl, gl, gm, x, gn, gp, nl, dU, av, bm, gq, nm int32
	var nn, bn, gr, gs, gt, gu, gv, q, D, no, np, nq, nr, gw, ns, gx int32
	var nt, gy, nu, nv, aM, gz, gA, gB, nw, gC, nx, gD, ny, gE, nz, nA int32
	var aw, gF, gG, bo, nB, nC, bp, bq, gH, gI, nD, nE, H, gJ, gK, gL int32
	var gM, gN, nF, nG, nH, nI, gO, gP, ax, gQ, gR, gS, aN, nJ, gT, nK int32
	var gU, nL, nM, aO, gV, gW, gX, nN, gY, nO, gZ, nP, g0, nQ, nR, ay int32
	var g1, g2, g3, g4, g5, g6, dV, nS, dW, g7, br, g8, bs, g9, ha, nT int32
	var hb, hc, hd, dX, e, he, nU, dY, nV, bt, hf, hg, nW, nX, nY, hh int32
	var E, nZ, hi, n0, hj, n1, n2, az, hk, hl, hm, n3, hn, n4, ho, n5 int32
	var n6, aP, hp, n7, n8, dZ, d0, hq, hr, hs, ht, hu, hv, aQ, bu, hw int32
	var o, hx, hy, hz, hA, hB, hC, hD, hE, hF, n9, oa, hG, hH, cU, hI int32
	var ob, hJ, d1, hK, hL, bv, oc, od, oe, of, d2, hM, hN, hO, og, oh int32
	var oi, cV, hP, d3, hQ, d4, hR, hS, bw, bx, hT, hU, y, hV, hW, oj int32
	var d5, aA, by, hX, ok, ol, aR, hY, hZ, h0, h1, h2, f, p, om, h3 int32
	var on, h4, oo, op, k, oq, or, os, ot, h5, h6, cW, ou, ov, ow, ox int32
	var oy, h7, h8, aB, h9, ia, ai, bz, d6, l, ib, oz, oA, ic, id, ie int32
	var ig, d7, cX, oB, ih, ii, oC, d8, cY, cZ, c0, ij, g, c1, bA, ik int32
	var il, I, J, t, oD, oE, im, oF, d9, in, ea, io, ip, eb, ec, iq int32
	var ir, oG, oH, oI, bB, is, it, u, bC, iu, iv, K, oJ, ed, aC, oK int32
	var iw, ee, ix, ef, iy, oL, c2, v, w, oM, iz, oN, iA, oO, oP, L int32
	var iB, oQ, oR, oS, oT, oU, oV, iC, eg, oW, iD, eh, bD, oX, oY, ei int32
	var ej, iE, iF, iG, iH, bE, aS, iI, iJ, r, iK, iL, iM, iN, iO, iP int32
	var iQ, iR, iS, oZ, ek, o0, bF, iT, iU, o1, o2, o3, iV, F, o4, o5 int32
	var iW, o6, o7, iX, o8, el, X, o9, iY, iZ, pa, pb, Y, pc, pd, em int32
	var en, i0, i1, i2, i3, i4, Z, aj, i5, pe, aD, i6, i7, i8, i9, ja int32
	var jb, jc, jd, je, jf, jg, jh, ji, jj, jk, c3, jl, jm, jn, jo, jp int32
	var jq, jr, js, bG, bH, jt, ju, jv, eo, ep, c4, eq, jw, jx, bI, bJ int32
	var bK, jy, jz, c5, c6, c7, G, ak, jA, bL, jB, bM, jC, h, N, jD int32
	var pf, er, pg, bN, jE, jF, ph, pi, pj, jG, n, pk, pl, pm, pn, jH int32
	var po, jI, es, jJ, et, eu, jK, jL, ev, jM, pp, bO, jN, ew, ex, jO int32
	var pq, jP, ey, aT, pr, ps, pt, c8, ez, jQ, eA, jR, pu, jS, eB, jT int32
	var pv, jU, bP, eC, pw, c9, jV, jW, px, py, da, jX, jY, jZ, j0, j1 int32
	var j2, eD, db, j3, j4, j5, j6, dc, j7, j8, j9, ka, kb, kc, bQ, bR int32
	var bS, bT, kd, dd, ke, kf, kg, kh, ki, kj, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, eE, kk, kl, km, pz, kn, ko, pA, pB, pC, aE, eF int32
	var eG, kp, z, A, B, de, df, dg, dh, kq, kr, ks, eH, kt, pD, eI int32
	var pE, bU, ku, kv, pF, pG, pH, kw, al, am, an, ao, ap, aq, kx, pI int32
	var eJ, pJ, bV, ky, kz, pK, pL, pM, kA, aa, pN, pO, eK, eL, kB, kC int32
	var kD, kE, bW, kF, a4, kG, kH, bX, kI, kJ, kK, kL, kM, kN, kO, kP int32
	var kQ, ab, pP, pQ, eM, eN, kR, kS, kT, kU, kV, kW, a5, aF, pR, aG int32
	var kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, bY, eO, k8, k9, la int32
	var pS, lb, lc, pT, pU, pV, aH, bZ, b0, b1, b2, ld, eP, eQ, eR, eS int32
	var eT, eU, eV, le, lf, lg, lh, li, lj, lk, ll, lm, ln, di, dj, dk int32
	var dl, dm, dn, do, dp, dq, dr, ds, lo, lp, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, lq, eW, eX, eY, eZ, e0, b3, e1, e2, e3, e4, e5 int32
	var e6, lr, ls, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, lt, lu int32
	var lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK int32
	var lL, lM, lN, lO, lP, e7, e8, e9, fa, fb, fc, fd, fe, ff, lQ, cf int32
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, lR, lS, dt, du, dv, dw int32
	var aI, dx, dy, dz, dA, dB, dC, dD, lT, lU, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, cA, lV, lW, lX, lY, lZ, l4, l5, l6, l7, l8, l9 int32
	var ma, mb, mc, O, P, Q, ac, R, S, T, U, V, md, fg, me, dE int32
	var dF, dG, mf, dH, cB, cC, cD, cE, cF, cG, cH, cI, cJ, mg, mh, ad int32
	var W, ar, as, ae, af, ag, ah, mi, mj, mk, ml, mm, mn, mo, mp, mq int32
	var mr, dI, ms, mt, dJ, mu, mv, mw, mx, my, mz, cK, cL int32
	_, _, _, _, _, _, _, _, _ = mJ, nh, nk, of, oi, oy, py, pC, pV
	mA = m.G0
	b = mA - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto bV
	}
	cK = b
	cL = 0
l:
	m.G0 = cK + 160
	return cL
bV:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fh
	if l3 == fh {
		goto aq
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dK <= -1 {
		goto c
	}
	if dK == 0 {
		goto aq
	}
	if l2 != 2 {
		goto ar
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < fi {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = fi + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(l1)))
	fj = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < fj {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = fj + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dM
	fk = 0
	mB = m.G1
	mC = Fn6525(m, l3, l1+l2<<2, b+144, d, b+136, fk, dK, mB+25980, 1)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if mC < fk {
		goto bY
	}
	mD = *(*int32)(unsafe.Add(a, uint32(b)+140))
	j = mD
	c = bg
bZ:
	mE = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[81])))
	mF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(mF)+72))
	if fo == 0 {
		goto b0
	}
	mG = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, c, fn)
	a = m.M
	aJ = mG
b1:
	fu = 521
	if aJ != 0 {
		goto b2
	}
	fv = 0
	z = fu
	A = fv
	B = fv
a:
	de = z
	df = A
	dg = B
	dh = 0
u:
	kq = m.G1
	Fn6328(m, kq+25712, de, kq+2057)
	a = m.M
	kr = 0
	ad = kr
	W = b
	ar = d
	as = kr
	ae = df
	af = 0
	ag = dg
	ah = dh
e:
	if ah == 0 {
		goto v
	}
	mi = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < mi {
		goto v
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = mj
	if mj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
v:
	if ae == 0 {
		goto w
	}
	mk = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < mk {
		goto w
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ml
	if ml != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
w:
	if ag == 0 {
		goto x
	}
	mm = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < mm {
		goto x
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = mn
	if mn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
x:
	if af == 0 {
		goto y
	}
	mo = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < mo {
		goto y
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = mp
	if mp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
y:
	if ad == 0 {
		goto z
	}
	mq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < mq {
		goto z
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = mr
	if mr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
z:
	dI = *(*int32)(unsafe.Add(a, uint32(W)+136))
	if dI == 0 {
		goto A
	}
	ms = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < ms {
		goto A
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = mt
	if mt != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
A:
	dJ = *(*int32)(unsafe.Add(a, uint32(W)+140))
	if dJ == 0 {
		goto B
	}
	mu = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < mu {
		goto B
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = mv
	if mv != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
B:
	mw = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741824 <= mw {
		cK = W
		cL = as
		goto l
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = mx
	if mx != 0 {
		cK = W
		cL = as
		goto l
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	cK = W
	cL = as
	goto l
C:
	mz = m.G1
	Fn6328(m, mz+25712, 520, mz+2057)
	a = m.M
	cK = b
	cL = 0
	goto l
b3:
	my = ft + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = my
	if my != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto C
b0:
	mK = m.Env.PyObject_GetAttr(m, c, fn)
	a = m.M
	aJ = mK
	goto b1
c:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cP == 0 {
		goto D
	}
	fr = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < fr {
		goto D
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = fs
	if fs != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
D:
	ft = *(*int32)(unsafe.Add(a, uint32(d)))
	if ft < 1073741824 {
		goto b3
	}
	goto C
bY:
	if bg == 0 {
		goto c
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fp {
		goto c
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fq
	if fq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	goto c
ar:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2
	cO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cO + 25980
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cO + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cO + 18628
	mH = m.G13
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = m.Env.PyErr_Format(m, mI, cO+88888, b+112)
	a = m.M
	goto c
aq:
	if l2 != 2 {
		goto ar
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l1)))
	fl = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < fl {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = fl + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < fm {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = fm + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cN
	j = cN
	c = cM
	goto bZ
E:
	mg = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < mg {
		ad = cB
		W = cC
		ar = cD
		as = cE
		ae = cF
		af = cG
		ag = cH
		ah = cI
		goto e
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = mh
	if mh != 0 {
		ad = cB
		W = cC
		ar = cD
		as = cE
		ae = cF
		af = cG
		ag = cH
		ah = cI
		goto e
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	ad = cB
	W = cC
	ar = cD
	as = cE
	ae = cF
	af = cG
	ag = cH
	ah = cI
	goto e
m:
	mf = m.G1
	Fn6328(m, mf+25712, dE, mf+2057)
	a = m.M
	dH = 0
	cB = dH
	cC = b
	cD = d
	cE = dH
	cF = dF
	cG = dH
	cH = dH
	cI = dG
	cJ = s
	goto E
F:
	me = 0
	dE = 524
	dF = me
	dG = me
	goto m
b:
	md = m.G1
	Fn6328(m, md+25712, ac, md+2057)
	a = m.M
	fg = 0
	if V == fg {
		ad = O
		W = P
		ar = Q
		as = fg
		ae = R
		af = S
		ag = T
		ah = U
		goto e
	}
	cB = O
	cC = P
	cD = Q
	cE = fg
	cF = R
	cG = S
	cH = T
	cI = U
	cJ = V
	goto E
as:
	m.Env.X_Py_Dealloc(m, mc)
	a = m.M
	O = lZ
	P = l4
	Q = l5
	ac = l6
	R = l7
	S = l8
	T = l9
	U = ma
	V = mb
	goto b
at:
	if cA == 0 {
		goto G
	}
	lV = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < lV {
		goto G
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = lW
	if lW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
G:
	if cz == 0 {
		O = cq
		P = cr
		Q = cs
		ac = ct
		R = cu
		S = cv
		T = cw
		U = cx
		V = cy
		goto b
	}
	lX = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < lX {
		O = cq
		P = cr
		Q = cs
		ac = ct
		R = cu
		S = cv
		T = cw
		U = cx
		V = cy
		goto b
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = lY
	if lY != 0 {
		O = cq
		P = cr
		Q = cs
		ac = ct
		R = cu
		S = cv
		T = cw
		U = cx
		V = cy
		goto b
	}
	lZ = cq
	l4 = cr
	l5 = cs
	l6 = ct
	l7 = cu
	l8 = cv
	l9 = cw
	ma = cx
	mb = cy
	mc = cz
	goto as
n:
	if aI == 0 {
		goto H
	}
	lT = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < lT {
		goto H
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = lU
	if lU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
H:
	cq = dB
	cr = du
	cs = dv
	ct = dw
	cu = dz
	cv = dt
	cw = dA
	cx = dy
	cy = dx
	cz = dC
	cA = dD
	goto at
I:
	lR = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < lR {
		dt = cf
		du = b
		dv = d
		dw = cg
		aI = ch
		dx = ci
		dy = ck
		dz = cl
		dA = cm
		dB = cn
		dC = co
		dD = cp
		goto n
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = lS
	if lS != 0 {
		dt = cf
		du = b
		dv = d
		dw = cg
		aI = ch
		dx = ci
		dy = ck
		dz = cl
		dA = cm
		dB = cn
		dC = co
		dD = cp
		goto n
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	dt = cf
	du = b
	dv = d
	dw = cg
	aI = ch
	dx = ci
	dy = ck
	dz = cl
	dA = cm
	dB = cn
	dC = co
	dD = cp
	goto n
J:
	lQ = 0
	cf = e7
	cg = e8
	ch = e9
	ci = fa
	cj = fb
	ck = fc
	cl = fd
	cm = fe
	cn = ff
	co = lQ
	cp = lQ
	goto I
au:
	e7 = lI
	e8 = lJ
	e9 = 0
	fa = lK
	fb = lL
	fc = lM
	fd = lN
	fe = lO
	ff = lP
	goto J
av:
	lH = 0
	lI = lH
	lJ = lB
	lK = lC
	lL = lD
	lM = lE
	lN = lF
	lO = lG
	lP = lH
	goto au
aw:
	lA = 0
	e7 = lA
	e8 = lt
	e9 = lu
	fa = lv
	fb = lw
	fc = lx
	fd = ly
	fe = lz
	ff = lA
	goto J
o:
	if b8 == 0 {
		dt = b4
		du = b
		dv = d
		dw = b5
		aI = b6
		dx = b7
		dy = b9
		dz = ca
		dA = cb
		dB = cc
		dC = cd
		dD = ce
		goto n
	}
	cf = b4
	cg = b5
	ch = b6
	ci = b7
	cj = b8
	ck = b9
	cl = ca
	cm = cb
	cn = cc
	co = cd
	cp = ce
	goto I
K:
	lr = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < lr {
		goto ax
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = ls
	if ls != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
ax:
	b4 = eW
	b5 = eY
	b6 = e0
	b7 = e1
	b8 = eX
	b9 = e2
	ca = eZ
	cb = e3
	cc = e4
	cd = e5
	ce = e6
	goto o
f:
	if a9 != 0 {
		goto b6
	}
	cq = bd
	cr = b
	cs = d
	ct = a6
	cu = a7
	cv = a8
	cw = bc
	cx = bb
	cy = ba
	cz = be
	cA = bf
	goto at
ay:
	lo = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < lo {
		a6 = dj
		a7 = dk
		a8 = dl
		a9 = dm
		ba = dn
		bb = do
		bc = dp
		bd = dq
		be = dr
		bf = ds
		goto f
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = lp
	if lp != 0 {
		a6 = dj
		a7 = dk
		a8 = dl
		a9 = dm
		ba = dn
		bb = do
		bc = dp
		bd = dq
		be = dr
		bf = ds
		goto f
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
	a6 = dj
	a7 = dk
	a8 = dl
	a9 = dm
	ba = dn
	bb = do
	bc = dp
	bd = dq
	be = dr
	bf = ds
	goto f
az:
	ln = 0
	di = le
	dj = lf
	dk = lg
	dl = lh
	dm = li
	dn = lj
	do = lk
	dp = ll
	dq = lm
	dr = ln
	ds = ln
	goto ay
L:
	eV = 0
	le = eP
	lf = eQ
	lg = eR
	lh = eV
	li = eV
	lj = eS
	lk = eT
	ll = eU
	lm = eV
	goto az
g:
	ld = 0
	eP = bZ
	eQ = b0
	eR = ld
	eS = b1
	eT = b2
	eU = ld
	goto L
aA:
	k9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < k9 {
		goto aB
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = la
	if la != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aB:
	pS = Fn6559(m)
	a = m.M
	if pS != 0 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k8
	lb = m.G1
	if av != 0 {
		goto b8
	}
	lc = 18628
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lb + lc
	pT = m.G38
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	pV = m.Env.PyErr_Format(m, pU, lb+37992, b+96)
	a = m.M
b7:
	aH = 0
	b4 = aH
	b5 = 524
	b6 = aH
	b7 = s
	b8 = av
	b9 = aH
	ca = aH
	cb = aH
	cc = aH
	cd = aH
	ce = 0
	goto o
M:
	pP = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	pQ = m.G28
	if pP == pQ {
		goto ca
	}
	kV = -2147483648
	kW = b + 148
	a5 = ab
	aF = 0
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aF
	pR = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[82])))
	if aG == 0 {
		k6 = a5
		k7 = aF
		goto cc
	}
	kX = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < kX {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = kX + 1
cd:
	kY = m.Env.PyObject_Vectorcall(m, a5, kW, kV, aG)
	a = m.M
	if aF == 0 {
		goto N
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < kZ {
		goto N
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = k0
	if k0 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
N:
	k1 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < k1 {
		goto aC
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = k2
	if k2 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aC:
	k3 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < k3 {
		goto aD
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = k4
	if k4 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aD:
	if kY != 0 {
		goto ce
	}
	k5 = 0
	k6 = k5
	k7 = k5
cc:
	bY = 0
	b4 = bY
	b5 = 526
	b6 = bY
	b7 = s
	b8 = k6
	b9 = D
	ca = q
	cb = bY
	cc = bY
	cd = bY
	ce = k7
	goto o
O:
	kx = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[83])))
	eJ = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[84])))
	pJ = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	bV = m.Env.X_PyDict_GetItem_KnownHash(m, pI, eJ, pJ)
	a = m.M
	if bV == 0 {
		goto cf
	}
	ky = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ky {
		aa = bV
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = ky + 1
	aa = bV
aE:
	pN = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	pO = m.G28
	if pN == pO {
		goto cg
	}
	bW = aa
	kF = b + 148
	a4 = 0
	kG = -2147483646
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a4
	kH = 0
	bX = Fn6326(m, bW, kF, kG, kH)
	a = m.M
	if a4 == kH {
		goto P
	}
	kI = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < kI {
		goto P
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = kJ
	if kJ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
P:
	kK = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < kK {
		goto aF
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = kL
	if kL != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aF:
	kM = 541
	if bX == 0 {
		O = al
		P = b
		Q = d
		ac = kM
		R = am
		S = an
		T = ao
		U = ap
		V = aq
		goto b
	}
	kN = 0
	Fn6363(m, bX, kN, kN)
	a = m.M
	kO = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < kO {
		O = al
		P = b
		Q = d
		ac = kM
		R = am
		S = an
		T = ao
		U = ap
		V = aq
		goto b
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = kP
	kQ = 541
	if kP == 0 {
		lZ = al
		l4 = b
		l5 = d
		l6 = kQ
		l7 = am
		l8 = an
		l9 = ao
		ma = ap
		mb = aq
		mc = bX
		goto as
	}
	O = al
	P = b
	Q = d
	ac = kQ
	R = am
	S = an
	T = ao
	U = ap
	V = aq
	goto b
aG:
	if ks == 0 {
		goto ci
	}
	eH = 0
	al = eH
	am = q
	an = eH
	ao = eH
	ap = D
	aq = s
	goto O
b2:
	fw = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fw {
		goto aH
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fx
	if fx != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aH:
	mL = m.G5
	if aJ == mL {
		goto Q
	}
	mM = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[81])))
	mN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(mN)+72))
	if fz == 0 {
		goto cj
	}
	mO = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, c, fy)
	a = m.M
	at = mO
ck:
	cQ = 0
	if at == cQ {
		de = fu
		df = cQ
		dg = cQ
		dh = cQ
		goto u
	}
	fA = 0
	fB = Fn6606(m, j, at)
	a = m.M
	if fA <= fB {
		goto cl
	}
	bZ = at
	b0 = 521
	b1 = fA
	b2 = 0
	goto g
Q:
	ns = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[81])))
	nt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(nt)+72))
	if gy == 0 {
		goto cm
	}
	nu = m.T0[gy].(func(*base.Module, int32, int32) int32)(m, c, gx)
	a = m.M
	aM = nu
cn:
	if aM != 0 {
		goto co
	}
	gz = 0
	z = 527
	A = gz
	B = gz
	goto a
cj:
	mP = m.Env.PyObject_GetAttr(m, c, fy)
	a = m.M
	at = mP
	goto ck
cl:
	fC = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fC {
		goto aI
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fD
	if fD != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aI:
	if fB == 0 {
		goto Q
	}
	cR = 0
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[85])))
	fE = m.Env.PyDict_Contains(m, d, mR)
	a = m.M
	if !(cR <= fE) {
		z = 521
		A = 0
		B = cR
		goto a
	}
	if fE != 1 {
		goto Q
	}
	mS = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[85])))
	mT = m.Env.PyDict_Pop(m, d, fF, b+144)
	a = m.M
	if mT == 0 {
		mU = m.G46
		mV = *(*int32)(unsafe.Add(a, uint32(mU)))
		m.Env.PyErr_SetObject(m, mV, fF)
		a = m.M
		z = 523
		A = 0
		B = cR
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if s == 0 {
		z = 523
		A = 0
		B = cR
		goto a
	}
	fG = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[83])))
	dN = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[86])))
	mX = *(*int32)(unsafe.Add(a, uint32(dN)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, mW, dN, mX)
	a = m.M
	if bh == 0 {
		goto cp
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fH {
		C = bh
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = fH + 1
	C = bh
aJ:
	m1 = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[87])))
	m2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(m2)+72))
	if fL == 0 {
		goto cq
	}
	m3 = m.T0[fL].(func(*base.Module, int32, int32) int32)(m, c, fK)
	a = m.M
	au = m3
cr:
	fM = 524
	fN = 0
	if au != 0 {
		goto cs
	}
	fO = 0
	lB = fM
	lC = s
	lD = C
	lE = fN
	lF = fO
	lG = fO
	goto av
cp:
	fI = m.Env.PyErr_Occurred(m)
	a = m.M
	if fI == 0 {
		goto ct
	}
	mY = m.G15
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = m.Env.PyErr_GivenExceptionMatches(m, fI, mZ)
	a = m.M
	if m0 == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ct:
	fJ = Fn6335(m, dN)
	a = m.M
	if fJ == 0 {
		goto F
	}
	C = fJ
	goto aJ
cq:
	m4 = m.Env.PyObject_GetAttr(m, c, fK)
	a = m.M
	au = m4
	goto cr
cs:
	m5 = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[88])))
	m6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(m6)+72))
	if fQ == 0 {
		goto cu
	}
	m7 = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, c, fP)
	a = m.M
	aK = m7
cv:
	if aK != 0 {
		goto cw
	}
	fR = 0
	lt = fM
	lu = au
	lv = s
	lw = C
	lx = fN
	ly = fR
	lz = fR
	goto aw
cu:
	m8 = m.Env.PyObject_GetAttr(m, c, fP)
	a = m.M
	aK = m8
	goto cv
cw:
	m9 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	na = m.G28
	if m9 == na {
		goto cx
	}
	fW = b + 144 | 4
	aL = 0
	fX = -2147483645
	bi = C
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aL
	fY = 0
	i = Fn6326(m, bi, fW, fX, fY)
	a = m.M
	if aL == fY {
		goto R
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fZ {
		goto R
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = f0
	if f0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
R:
	f1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < f1 {
		goto aK
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = f2
	if f2 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aK:
	f3 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < f3 {
		goto aL
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = f4
	if f4 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aL:
	f5 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < f5 {
		goto aM
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = f6
	if f6 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aM:
	if i == 0 {
		goto F
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	nb = m.G21
	if f7 == nb {
		goto cz
	}
	nc = m.G20
	if f7 != nc {
		goto cA
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if f8 != 2 {
		bj = f8
		goto aN
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ga {
		gb = f9
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = ga + 1
	nd = *(*int32)(unsafe.Add(a, uint32(i)+12))
	gb = nd
cB:
	dQ = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if gc <= 1073741823 {
		gj = gc
		dT = dQ
		gk = cS
		goto aO
	}
	bk = dQ
	bl = cS
aP:
	gl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gl {
		q = bk
		D = bl
		goto p
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gm
	if gm == 0 {
		gt = i
		gu = bk
		gv = bl
		goto aQ
	}
	q = bk
	D = bl
p:
	no = m.G11
	if q == no {
		goto aR
	}
	np = m.G12
	if q == np {
		goto aR
	}
	nq = m.G5
	if q != nq {
		goto cC
	}
aR:
	nr = m.G11
	ks = base.B2i32(q == nr)
	goto aG
cx:
	dO = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fS = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < fS {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = fS + 1
cD:
	fT = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < fT {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = fT + 1
cE:
	fU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fU {
		goto aS
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fV
	if fV != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aS:
	fW = b + 144
	aL = dP
	fX = 4
	bi = dO
	goto cy
aQ:
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
	q = gu
	D = gv
	goto p
cF:
	gn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gn {
		goto aT
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gp
	if gp != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aT:
	nl = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(nl)+112))
	av = m.T0[dU].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if av != 0 {
		goto cG
	}
	k8 = 0
	goto aA
aU:
	bZ = i
	b0 = 524
	b1 = s
	b2 = 0
	goto g
cA:
	x = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if x != 0 {
		goto cF
	}
	goto aU
aO:
	*(*int32)(unsafe.Add(a, uint32(dT))) = gj + 1
	bk = dT
	bl = gk
	goto aP
cH:
	cT = *(*int32)(unsafe.Add(a, uint32(i)+16))
	gh = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < gh {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = gh + 1
cI:
	dS = *(*int32)(unsafe.Add(a, uint32(i)+20))
	gi = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741824 <= gi {
		bk = dS
		bl = cT
		goto aP
	}
	gj = gi
	dT = dS
	gk = cT
	goto aO
aN:
	if bj < 3 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	ne = m.G1
	nf = m.G38
	ng = *(*int32)(unsafe.Add(a, uint32(nf)))
	nh = m.Env.PyErr_Format(m, ng, ne+88972, b+64)
	a = m.M
	goto aU
cz:
	gd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if gd == 2 {
		goto cH
	}
	bj = gd
	goto aN
cJ:
	dR = 0
	ge = 524
	if bj < dR {
		bZ = i
		b0 = ge
		b1 = s
		b2 = dR
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bj
	gf = m.G1
	if bj == 1 {
		goto cK
	}
	gg = 18628
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gf + gg
	ni = m.G38
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = m.Env.PyErr_Format(m, nj, gf+37992, b+80)
	a = m.M
	bZ = i
	b0 = ge
	b1 = s
	b2 = dR
	goto g
cK:
	gg = 89434
	goto cL
cG:
	bm = m.T0[dU].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if bm == 0 {
		k8 = 1
		goto aA
	}
	gq = 0
	nm = m.T0[dU].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	nn = Fn6558(m, nm, 2)
	a = m.M
	if !(gq <= nn) {
		bn = 0
		cf = bn
		cg = 524
		ch = x
		ci = s
		cj = av
		ck = gq
		cl = bn
		cm = bn
		cn = bn
		co = bn
		cp = bm
		goto I
	}
	gr = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gr {
		q = bm
		D = av
		goto p
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gs
	if gs != 0 {
		q = bm
		D = av
		goto p
	}
	gt = x
	gu = bm
	gv = av
	goto aQ
cC:
	gw = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= gw {
		ks = gw
		goto aG
	}
	dE = 525
	dF = q
	dG = D
	goto m
cm:
	nv = m.Env.PyObject_GetAttr(m, c, gx)
	a = m.M
	aM = nv
	goto cn
co:
	gA = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gA {
		goto aV
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gB
	if gB != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aV:
	nw = m.G5
	if aM == nw {
		goto aW
	}
	gC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gC {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = gC + 1
cM:
	nx = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[81])))
	ny = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(ny)+72))
	if gE == 0 {
		goto cN
	}
	nz = m.T0[gE].(func(*base.Module, int32, int32) int32)(m, c, gD)
	a = m.M
	aw = nz
cO:
	gF = 527
	gG = 0
	if aw != 0 {
		goto cP
	}
	bo = 0
	lI = bo
	lJ = gF
	lK = gG
	lL = j
	lM = bo
	lN = bo
	lO = bo
	lP = bo
	goto au
aX:
	z = g7
	A = 0
	B = dW
	goto a
aY:
	z = 534
	A = 0
	B = e
	goto a
S:
	kp = 0
	eP = o
	eQ = eF
	eR = kp
	eS = eG
	eT = kp
	eU = e
	goto L
aZ:
	kl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kl {
		goto a0
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = km
	if km != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a0:
	pz = Fn6559(m)
	a = m.M
	if pz != 0 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kk
	kn = m.G1
	if aA != 0 {
		goto cR
	}
	ko = 18628
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kn + ko
	pA = m.G38
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	pC = m.Env.PyErr_Format(m, pB, kn+37992, b+32)
	a = m.M
cQ:
	aE = 0
	b4 = aE
	b5 = 534
	b6 = aE
	b7 = aE
	b8 = aA
	b9 = aE
	ca = aE
	cb = e
	cc = aE
	cd = aE
	ce = 0
	goto o
a1:
	de = 535
	df = f
	dg = e
	dh = p
	goto u
h:
	eE = 0
	if aU == eE {
		a6 = aV
		a7 = aW
		a8 = aX
		a9 = aY
		ba = eE
		bb = aZ
		bc = a0
		bd = a1
		be = a2
		bf = a3
		goto f
	}
	di = aU
	dj = aV
	dk = aW
	dl = aX
	dm = aY
	dn = eE
	do = aZ
	dp = a0
	dq = a1
	dr = a2
	ds = a3
	goto ay
aW:
	nJ = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[81])))
	nK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(nK)+72))
	if gU == 0 {
		goto cT
	}
	nL = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, c, gT)
	a = m.M
	aO = nL
cU:
	if aO != 0 {
		goto cV
	}
	gV = 0
	z = 528
	A = gV
	B = gV
	goto a
cN:
	nA = m.Env.PyObject_GetAttr(m, c, gD)
	a = m.M
	aw = nA
	goto cO
cP:
	nB = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[89])))
	bp = m.Env.PyNumber_Add(m, aw, nC)
	a = m.M
	if bp == 0 {
		bq = 0
		e7 = bq
		e8 = gF
		e9 = aw
		fa = gG
		fb = j
		fc = bq
		fd = bq
		fe = bq
		ff = bq
		goto J
	}
	gH = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gH {
		goto a2
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gI
	if gI != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bp
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = j
	H = m.Env.PyObject_VectorcallMethod(m, nE, b+144, int32(-2147483646), int32(0))
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gJ {
		goto a3
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gK
	if gK != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a3:
	gL = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gL {
		goto a4
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gM
	if gM != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
a4:
	if H == 0 {
		gN = 0
		z = 527
		A = gN
		B = gN
		goto a
	}
	nF = m.G11
	if H == nF {
		goto a5
	}
	nG = m.G12
	if H == nG {
		goto a5
	}
	nH = m.G5
	if H != nH {
		goto cW
	}
a5:
	nI = m.G11
	gQ = base.B2i32(H == nI)
cX:
	gR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gR {
		goto a6
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gS
	if gS != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a6:
	if gQ != 0 {
		goto aW
	}
	aN = 0
	al = aN
	am = aN
	an = aN
	ao = aN
	ap = aN
	aq = aN
	goto O
cW:
	gO = 0
	gP = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if gO <= gP {
		gQ = gP
		goto cX
	}
	ax = 0
	aU = H
	aV = 527
	aW = ax
	aX = ax
	aY = ax
	aZ = ax
	a0 = ax
	a1 = ax
	a2 = ax
	a3 = gO
	goto h
cT:
	nM = m.Env.PyObject_GetAttr(m, c, gT)
	a = m.M
	aO = nM
	goto cU
cV:
	gW = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gW {
		goto a7
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gX
	if gX != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a7:
	nN = m.G5
	if aO != nN {
		goto cY
	}
	gY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gY {
		e = j
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = gY + 1
	e = j
a8:
	he = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[83])))
	dY = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[86])))
	nV = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, nU, dY, nV)
	a = m.M
	if bt == 0 {
		goto cZ
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hf {
		E = bt
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = hf + 1
	E = bt
a9:
	nZ = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[87])))
	n0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(n0)+72))
	if hj == 0 {
		goto c0
	}
	n1 = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, c, hi)
	a = m.M
	az = n1
c1:
	hk = 534
	hl = 0
	if az != 0 {
		goto c2
	}
	hm = 0
	lB = hk
	lC = hl
	lD = E
	lE = hm
	lF = hm
	lG = e
	goto av
ba:
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if h8 != 0 {
		goto c3
	}
	if 1073741823 < aB {
		goto bb
	}
	h9 = aB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = h9
	if h9 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bb:
	ia = 0
	ai = m.Env.PyList_New(m, ia)
	a = m.M
	if ai == ia {
		goto a1
	}
	bz = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bz {
		l = ai
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bz + 1
	if bz == 1073741823 {
		l = ai
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bz
	if bz == 0 {
		d6 = ai
		goto bc
	}
	l = ai
d:
	ib = *(*int32)(unsafe.Add(a, uint32(l)+4))
	oz = m.G20
	if ib == oz {
		goto c4
	}
	oA = m.G21
	if ib != oA {
		goto c5
	}
c4:
	ic = *(*int32)(unsafe.Add(a, uint32(l)))
	if ic <= 1073741823 {
		goto c6
	}
	g = l
	c1 = 0
	bA = 0
T:
	ik = b + 148
	il = 0
	I = il
	J = c1
	t = il
q:
	if bA != 0 {
		goto c7
	}
	oD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	oE = m.G20
	im = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if oD != oE {
		goto c8
	}
	if im <= J {
		goto r
	}
	oF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(oF+J<<2)))
	in = *(*int32)(unsafe.Add(a, uint32(d9)))
	if in < 1073741824 {
		ip = in
		eb = d9
		goto bd
	}
	ec = d9
be:
	u = ec
	bC = J + 1
c9:
	if I == 0 {
		goto U
	}
	iu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < iu {
		goto U
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = iv
	if iv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
U:
	K = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	oJ = *(*int32)(unsafe.Add(a, uint32(K)+92))
	ed = oJ
da:
	aC = *(*int32)(unsafe.Add(a, uint32(ed)))
	if aC == 0 {
		goto db
	}
	oK = m.G5
	if aC != oK {
		goto dc
	}
db:
	iw = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	if iw != 0 {
		ed = iw
		goto da
	}
	ee = 0
	c2 = ee
	v = ee
	w = ee
dd:
	oM = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[91])))
	oN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	iA = *(*int32)(unsafe.Add(a, uint32(oN)+72))
	if iA == 0 {
		goto de
	}
	oO = m.T0[iA].(func(*base.Module, int32, int32) int32)(m, u, iz)
	a = m.M
	L = oO
df:
	iB = 537
	if L == 0 {
		c7 = iB
		G = t
		goto V
	}
	oQ = m.G5
	if f != oQ {
		goto dg
	}
	oR = m.G1
	oS = m.G13
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	m.Env.PyErr_SetString(m, oT, oR+48097)
	a = m.M
	eh = 0
bf:
	eo = t
	ep = 537
	c4 = L
	eq = eh
dh:
	jw = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < jw {
		goto bg
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = jx
	if jx != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
bg:
	if eq == 0 {
		c7 = ep
		G = eo
		goto V
	}
	bI = eo
	bJ = ep
	bK = eq
bh:
	jy = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < jy {
		c5 = bI
		c6 = bJ
		goto W
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = jz
	if jz != 0 {
		c5 = bI
		c6 = bJ
		goto W
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	c5 = bI
	c6 = bJ
W:
	c7 = c6
	G = c5
V:
	ak = *(*int32)(unsafe.Add(a, uint32(K)+88))
	*(*int32)(unsafe.Add(a, uint32(K)+88)) = 0
	if ak != 0 {
		goto di
	}
	jA = 0
	h = jA
	N = jA
X:
	jD = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[83])))
	er = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[84])))
	pg = *(*int32)(unsafe.Add(a, uint32(er)+12))
	bN = m.Env.X_PyDict_GetItem_KnownHash(m, pf, er, pg)
	a = m.M
	if bN == 0 {
		goto dj
	}
	jE = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < jE {
		n = bN
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = jE + 1
	n = bN
bi:
	if h == n {
		c9 = 1
		goto Y
	}
	pk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+84))
	if -1 < pl {
		goto Z
	}
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if pm&64 == 0 {
		goto Z
	}
	pn = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jH = *(*int32)(unsafe.Add(a, uint32(pn)+84))
	if -1 < jH {
		goto bj
	}
	po = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if po&64 == 0 {
		goto bj
	}
	jI = 1
	if h == n {
		bO = jI
		goto i
	}
	es = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if es == 0 {
		goto dk
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(es)+8))
	if 1 <= jJ {
		goto dl
	}
	jN = 0
dm:
	c9 = jN
Y:
	jV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jV {
		goto bk
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jW
	if jW != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bk:
	if ak == 0 {
		goto bl
	}
	px = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if px == N {
		goto bl
	}
	py = m.Env.PyException_SetTraceback(m, ak, N)
	a = m.M
bl:
	da = *(*int32)(unsafe.Add(a, uint32(K)+88))
	*(*int32)(unsafe.Add(a, uint32(K)+88)) = ak
	if da == 0 {
		goto aa
	}
	jX = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < jX {
		goto aa
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = jY
	if jY != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
aa:
	if h == 0 {
		goto ab
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jZ {
		goto ab
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = j0
	if j0 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	if N == 0 {
		goto ac
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < j1 {
		goto ac
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = j2
	if j2 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ac:
	if c9 != 0 {
		goto dn
	}
	eD = 0
	bQ = eD
	bR = c7
	bS = eD
	bT = eD
do:
	kd = *(*int32)(unsafe.Add(a, uint32(K)+92))
	dd = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = c2
	if dd == 0 {
		goto ad
	}
	ke = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < ke {
		goto ad
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = kf
	if kf != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
ad:
	if v == 0 {
		goto ae
	}
	kg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kg {
		goto ae
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kh
	if kh != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ae:
	if w == 0 {
		aU = bQ
		aV = bR
		aW = f
		aX = u
		aY = g
		aZ = p
		a0 = e
		a1 = G
		a2 = bS
		a3 = bT
		goto h
	}
	ki = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ki {
		aU = bQ
		aV = bR
		aW = f
		aX = u
		aY = g
		aZ = p
		a0 = e
		a1 = G
		a2 = bS
		a3 = bT
		goto h
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = kj
	if kj != 0 {
		aU = bQ
		aV = bR
		aW = f
		aX = u
		aY = g
		aZ = p
		a0 = e
		a1 = G
		a2 = bS
		a3 = bT
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	aU = bQ
	aV = bR
	aW = f
	aX = u
	aY = g
	aZ = p
	a0 = e
	a1 = G
	a2 = bS
	a3 = bT
	goto h
bm:
	ou = *(*int32)(unsafe.Add(a, uint32(g6)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ou
	ov = m.G1
	ow = m.G13
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	oy = m.Env.PyErr_Format(m, ox, ov+52105, b+48)
	a = m.M
	h7 = 0
	z = 533
	A = h7
	B = h7
	goto a
cY:
	nO = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[81])))
	nP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(nP)+72))
	if g0 == 0 {
		goto dp
	}
	nQ = m.T0[g0].(func(*base.Module, int32, int32) int32)(m, c, gZ)
	a = m.M
	ay = nQ
dq:
	if ay != 0 {
		goto dr
	}
	g1 = 0
	z = 533
	A = g1
	B = g1
	goto a
dp:
	nR = m.Env.PyObject_GetAttr(m, c, gZ)
	a = m.M
	ay = nR
	goto dq
dr:
	g2 = m.Env.PyObject_Size(m, ay)
	a = m.M
	if g2 == -1 {
		g3 = 0
		bZ = ay
		b0 = 533
		b1 = g3
		b2 = g3
		goto g
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < g4 {
		goto bn
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = g5
	if g5 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bn:
	g6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(g6)+56))
	if dV == 0 {
		goto bm
	}
	nS = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	if nS == 0 {
		goto bm
	}
	dW = 0
	g7 = 533
	br = m.Env.PyLong_FromSsize_t(m, g2+1)
	a = m.M
	if br == dW {
		goto aX
	}
	g8 = m.G5
	bs = m.Env.PySlice_New(m, br, g8, g8)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < g9 {
		goto bo
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ha
	if ha != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bo:
	if bs == 0 {
		goto aX
	}
	nT = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	hb = m.T0[nT].(func(*base.Module, int32, int32) int32)(m, j, bs)
	a = m.M
	hc = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hc {
		goto bp
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hd
	if hd != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bp:
	dX = 0
	if hb == dX {
		de = g7
		df = dX
		dg = dW
		dh = dX
		goto u
	}
	e = hb
	goto a8
cZ:
	hg = m.Env.PyErr_Occurred(m)
	a = m.M
	if hg == 0 {
		goto ds
	}
	nW = m.G15
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	nY = m.Env.PyErr_GivenExceptionMatches(m, hg, nX)
	a = m.M
	if nY == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ds:
	hh = Fn6335(m, dY)
	a = m.M
	if hh == 0 {
		goto aY
	}
	E = hh
	goto a9
c0:
	n2 = m.Env.PyObject_GetAttr(m, c, hi)
	a = m.M
	az = n2
	goto c1
c2:
	n3 = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[88])))
	n4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(n4)+72))
	if ho == 0 {
		goto dt
	}
	n5 = m.T0[ho].(func(*base.Module, int32, int32) int32)(m, c, hn)
	a = m.M
	aP = n5
du:
	if aP != 0 {
		goto dv
	}
	hp = 0
	lt = hk
	lu = az
	lv = hl
	lw = E
	lx = hp
	ly = hp
	lz = e
	goto aw
dt:
	n6 = m.Env.PyObject_GetAttr(m, c, hn)
	a = m.M
	aP = n6
	goto du
dv:
	n7 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	n8 = m.G28
	if n7 == n8 {
		goto dw
	}
	hu = b + 144 | 4
	hv = -2147483645
	aQ = 0
	bu = E
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aQ
	hw = 0
	o = Fn6326(m, bu, hu, hv, hw)
	a = m.M
	if aQ == hw {
		goto af
	}
	hx = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hx {
		goto af
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hy
	if hy != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
af:
	hz = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hz {
		goto bq
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hA
	if hA != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bq:
	hB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hB {
		goto br
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hC
	if hC != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
br:
	hD = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hD {
		goto bs
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hE
	if hE != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bs:
	if o != 0 {
		goto dy
	}
	z = 534
	A = 0
	B = e
	goto a
dw:
	dZ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	hq = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < hq {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = hq + 1
dz:
	hr = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < hr {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = hr + 1
dA:
	hs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hs {
		goto bt
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ht
	if ht != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bt:
	hu = b + 144
	hv = 4
	aQ = d0
	bu = dZ
	goto dx
dy:
	hF = *(*int32)(unsafe.Add(a, uint32(o)+4))
	n9 = m.G21
	if hF == n9 {
		goto dB
	}
	oa = m.G20
	if hF != oa {
		goto dC
	}
	hG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if hG != 2 {
		bv = hG
		goto bu
	}
	hH = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(hH)))
	hI = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < hI {
		hJ = hH
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = hI + 1
	ob = *(*int32)(unsafe.Add(a, uint32(o)+12))
	hJ = ob
dD:
	d1 = *(*int32)(unsafe.Add(a, uint32(hJ)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(d1)))
	if hK <= 1073741823 {
		d4 = d1
		hR = hK
		hS = cU
		goto bv
	}
	bw = d1
	bx = cU
bw:
	hT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hT {
		f = bw
		p = bx
		goto s
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hU
	if hU == 0 {
		h0 = o
		h1 = bw
		h2 = bx
		goto bx
	}
	f = bw
	p = bx
s:
	om = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[92])))
	on = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(on)+72))
	if h4 == 0 {
		goto dE
	}
	oo = m.T0[h4].(func(*base.Module, int32, int32) int32)(m, c, h3)
	a = m.M
	k = oo
dF:
	if k == 0 {
		goto a1
	}
	oq = m.G11
	if k == oq {
		goto by
	}
	or = m.G12
	if k == or {
		goto by
	}
	os = m.G5
	if k != os {
		goto dG
	}
by:
	ot = m.G11
	h8 = base.B2i32(k == ot)
	goto ba
bx:
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
	f = h1
	p = h2
	goto s
dH:
	hV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hV {
		goto bz
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hW
	if hW != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bz:
	oj = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(oj)+112))
	aA = m.T0[d5].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if aA != 0 {
		goto dI
	}
	kk = 0
	goto aZ
bA:
	eF = 534
	eG = 0
	goto S
dC:
	y = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if y != 0 {
		goto dH
	}
	goto bA
bv:
	*(*int32)(unsafe.Add(a, uint32(d4))) = hR + 1
	bw = d4
	bx = hS
	goto bw
dJ:
	cV = *(*int32)(unsafe.Add(a, uint32(o)+16))
	hP = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < hP {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = hP + 1
dK:
	d3 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	hQ = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741824 <= hQ {
		bw = d3
		bx = cV
		goto bw
	}
	d4 = d3
	hR = hQ
	hS = cV
	goto bv
bu:
	if bv < 3 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	oc = m.G1
	od = m.G38
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	of = m.Env.PyErr_Format(m, oe, oc+88972, b)
	a = m.M
	goto bA
dB:
	hL = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if hL == 2 {
		goto dJ
	}
	bv = hL
	goto bu
dL:
	d2 = 0
	hM = 534
	if bv < d2 {
		eF = hM
		eG = d2
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bv
	hN = m.G1
	if bv == 1 {
		goto dM
	}
	hO = 18628
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hN + hO
	og = m.G38
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	oi = m.Env.PyErr_Format(m, oh, hN+37992, b+16)
	a = m.M
	eF = hM
	eG = d2
	goto S
dM:
	hO = 89434
	goto dN
dI:
	by = m.T0[d5].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if by == 0 {
		kk = 1
		goto aZ
	}
	hX = 0
	ok = m.T0[d5].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	ol = Fn6558(m, ok, 2)
	a = m.M
	if !(hX <= ol) {
		aR = 0
		eW = aR
		eX = aA
		eY = 534
		eZ = aR
		e0 = y
		b3 = by
		e1 = aR
		e2 = aR
		e3 = e
		e4 = aR
		e5 = aR
		e6 = hX
		goto K
	}
	hY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hY {
		f = by
		p = aA
		goto s
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hZ
	if hZ != 0 {
		f = by
		p = aA
		goto s
	}
	h0 = y
	h1 = by
	h2 = aA
	goto bx
dE:
	op = m.Env.PyObject_GetAttr(m, c, h3)
	a = m.M
	k = op
	goto dF
dG:
	h5 = 0
	h6 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if h5 <= h6 {
		h8 = h6
		goto ba
	}
	cW = 0
	a6 = 535
	a7 = f
	a8 = cW
	a9 = k
	ba = h5
	bb = p
	bc = e
	bd = cW
	be = cW
	bf = cW
	goto f
bc:
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
	l = d6
	goto d
c3:
	if 1073741823 < aB {
		l = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aB + 1
	if aB == 1073741823 {
		l = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		l = k
		goto d
	}
	d6 = k
	goto bc
bB:
	if 1073741823 < d8 {
		g = cY
		c1 = cZ
		bA = c0
		goto T
	}
	ij = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ij
	if ij != 0 {
		g = cY
		c1 = cZ
		bA = c0
		goto T
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = cY
	c1 = cZ
	bA = c0
	goto T
c5:
	ig = 535
	d7 = 0
	cX = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if cX == d7 {
		eP = l
		eQ = ig
		eR = f
		eS = d7
		eT = p
		eU = e
		goto L
	}
	oB = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(oB)+112))
	if ih != 0 {
		goto dO
	}
	ii = 0
	le = l
	lf = ig
	lg = f
	lh = ii
	li = cX
	lj = d7
	lk = p
	ll = e
	lm = ii
	goto az
c6:
	id = ic + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = id
	ie = 0
	d8 = id
	cY = l
	cZ = ie
	c0 = ie
	goto bB
dO:
	oC = *(*int32)(unsafe.Add(a, uint32(l)))
	d8 = oC
	cY = cX
	cZ = -1
	c0 = ih
	goto bB
r:
	is = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < is {
		goto bC
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = it
	if it != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bC:
	al = t
	am = f
	an = I
	ao = e
	ap = p
	aq = 0
	goto O
c7:
	iq = m.T0[bA].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if iq != 0 {
		u = iq
		bC = J
		goto c9
	}
	ir = m.Env.PyErr_Occurred(m)
	a = m.M
	if ir == 0 {
		goto r
	}
	oG = m.G37
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	oI = Fn6364(m, ir, oH)
	a = m.M
	if oI != 0 {
		goto dP
	}
	bB = 0
	eW = I
	eX = bB
	eY = 535
	eZ = f
	e0 = bB
	b3 = g
	e1 = bB
	e2 = p
	e3 = e
	e4 = t
	e5 = bB
	e6 = bB
	goto K
bd:
	*(*int32)(unsafe.Add(a, uint32(eb))) = ip + 1
	ec = eb
	goto be
c8:
	if im <= J {
		goto r
	}
	ea = *(*int32)(unsafe.Add(a, uint32(g+16+J<<2)))
	io = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < io {
		ec = ea
		goto be
	}
	ip = io
	eb = ea
	goto bd
dP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
dc:
	ix = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ix {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ix + 1
dQ:
	ef = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < iy {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = iy + 1
dR:
	oL = m.Env.PyException_GetTraceback(m, aC)
	a = m.M
	c2 = aC
	v = ef
	w = oL
	goto dd
de:
	oP = m.Env.PyObject_GetAttr(m, u, iz)
	a = m.M
	L = oP
	goto df
ag:
	c5 = r
	c6 = 538
	goto W
t:
	ad = r
	W = b
	ar = d
	as = i7
	ae = f
	af = u
	ag = e
	ah = p
	goto e
bD:
	oX = *(*int32)(unsafe.Add(a, uint32(L)+4))
	oY = m.G28
	if oX == oY {
		goto dS
	}
	bE = L
	aS = 0
	iI = -2147483647
	iJ = ik
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aS
	r = m.Env.PyObject_VectorcallDict(m, bE, iJ, iI, bD)
	a = m.M
	if aS == 0 {
		goto ah
	}
	iK = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < iK {
		goto ah
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = iL
	if iL != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ah:
	iM = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < iM {
		goto bE
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = iN
	if iN != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bE:
	iO = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < iO {
		goto bF
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = iP
	if iP != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bF:
	if r == 0 {
		c7 = iB
		G = t
		goto V
	}
	if t == 0 {
		goto ai
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iQ {
		goto ai
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iR
	if iR != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ai:
	iS = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[83])))
	ek = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[93])))
	o0 = *(*int32)(unsafe.Add(a, uint32(ek)+12))
	bF = m.Env.X_PyDict_GetItem_KnownHash(m, oZ, ek, o0)
	a = m.M
	if bF == 0 {
		goto dU
	}
	iT = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < iT {
		F = bF
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = iT + 1
	F = bF
bG:
	o4 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	o5 = m.G10
	if o4 != o5 {
		goto dV
	}
	iW = *(*int32)(unsafe.Add(a, uint32(r)))
	o6 = m.G10
	if 1073741823 < iW {
		el = o6
		X = r
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = iW + 1
	o7 = m.G10
	el = o7
	X = r
bH:
	o9 = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[94])))
	iZ = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if iZ == 0 {
		goto dW
	}
	pa = m.T0[iZ].(func(*base.Module, int32, int32) int32)(m, r, iY)
	a = m.M
	Y = pa
dX:
	if Y != 0 {
		goto dY
	}
	bG = 0
	bH = F
aj:
	jt = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jt {
		goto bI
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ju
	if ju != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bI:
	jv = 538
	if bG == 0 {
		bI = r
		bJ = jv
		bK = bH
		goto bh
	}
	eo = r
	ep = jv
	c4 = bG
	eq = bH
	goto dh
dg:
	oU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	oV = m.G9
	if oU != oV {
		goto dZ
	}
	iC = m.Env.PyDict_Copy(m, f)
	a = m.M
	if iC != 0 {
		bD = iC
		goto bD
	}
	eh = 0
	goto bf
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eg
	oW = m.G9
	iD = Fn6326(m, oW, ik, -2147483647, eg)
	a = m.M
	if iD != 0 {
		bD = iD
		goto bD
	}
	eh = eg
	goto bf
dS:
	ei = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(L)+12))
	iE = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < iE {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = iE + 1
d0:
	iF = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < iF {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(ei))) = iF + 1
d1:
	iG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iG {
		goto bJ
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iH
	if iH != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bJ:
	bE = ei
	aS = ej
	iI = 2
	iJ = b + 144
	goto dT
dU:
	iU = m.Env.PyErr_Occurred(m)
	a = m.M
	if iU == 0 {
		goto d2
	}
	o1 = m.G15
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	o3 = m.Env.PyErr_GivenExceptionMatches(m, iU, o2)
	a = m.M
	if o3 == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d2:
	iV = Fn6335(m, ek)
	a = m.M
	if iV == 0 {
		goto ag
	}
	F = iV
	goto bG
dV:
	iX = m.Env.PyObject_Str(m, r)
	a = m.M
	if iX == 0 {
		bI = r
		bJ = 538
		bK = F
		goto bh
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	el = o8
	X = iX
	goto bH
dW:
	pb = m.Env.PyObject_GetAttr(m, r, iY)
	a = m.M
	Y = pb
	goto dX
dY:
	pc = *(*int32)(unsafe.Add(a, uint32(F)+4))
	pd = m.G28
	if pc == pd {
		goto d3
	}
	i4 = -2147483648
	Z = 0
	aj = F
	i5 = b + 144 | 4
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Z
	pe = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[95])))
	if aD == 0 {
		goto d5
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < i6 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = i6 + 1
d6:
	i7 = m.Env.PyObject_Vectorcall(m, aj, i5, i4, aD)
	a = m.M
	if Z == 0 {
		goto ak
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < i8 {
		goto ak
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = i9
	if i9 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ak:
	ja = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ja {
		goto bK
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = jb
	if jb != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bK:
	jc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jc {
		goto bL
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = jd
	if jd != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bL:
	je = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < je {
		goto bM
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jf
	if jf != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bM:
	jg = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < jg {
		goto bN
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = jh
	if jh != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bN:
	if i7 == 0 {
		goto ag
	}
	ji = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ji {
		goto bO
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = jj
	if jj != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bO:
	jk = *(*int32)(unsafe.Add(a, uint32(K)+92))
	c3 = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = c2
	if c3 == 0 {
		goto al
	}
	jl = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < jl {
		goto al
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = jm
	if jm != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
al:
	if v == 0 {
		goto am
	}
	jn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jn {
		goto am
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jo
	if jo != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
am:
	if w == 0 {
		goto t
	}
	jp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jp {
		goto t
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jq
	if jq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto t
d3:
	em = *(*int32)(unsafe.Add(a, uint32(F)+8))
	en = *(*int32)(unsafe.Add(a, uint32(F)+12))
	i0 = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < i0 {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = i0 + 1
d7:
	i1 = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < i1 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = i1 + 1
d8:
	i2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < i2 {
		goto bP
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = i3
	if i3 != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bP:
	i4 = 1
	Z = en
	aj = em
	i5 = b + 144
	goto d4
d5:
	jr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jr {
		bG = Z
		bH = aj
		goto aj
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = js
	if js != 0 {
		bG = Z
		bH = aj
		goto aj
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	bG = Z
	bH = aj
	goto aj
di:
	bL = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	jB = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < jB {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = jB + 1
d9:
	bM = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if bM == 0 {
		h = bL
		N = 0
		goto X
	}
	jC = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < jC {
		h = bL
		N = bM
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = jC + 1
	h = bL
	N = bM
	goto X
dj:
	jF = m.Env.PyErr_Occurred(m)
	a = m.M
	if jF == 0 {
		goto ea
	}
	ph = m.G15
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	pj = m.Env.PyErr_GivenExceptionMatches(m, jF, pi)
	a = m.M
	if pj == 0 {
		goto eb
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ea:
	jG = Fn6335(m, er)
	a = m.M
	if jG != 0 {
		n = jG
		goto bi
	}
eb:
	bQ = h
	bR = 539
	bS = N
	bT = ak
	goto do
Z:
	pw = m.Env.PyErr_GivenExceptionMatches(m, h, n)
	a = m.M
	c9 = pw
	goto Y
bj:
	if jH&67108864 == 0 {
		goto Z
	}
	ew = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 1 <= ew {
		goto ec
	}
	eC = 0
bQ:
	c9 = eC
	goto Y
i:
	jN = bO
	goto dm
dk:
	ev = h
ed:
	if ev == 0 {
		goto ee
	}
	jM = *(*int32)(unsafe.Add(a, uint32(ev)+128))
	if jM != n {
		ev = jM
		goto ed
	}
	bO = jI
	goto i
dl:
	et = es + 16
	eu = jJ + -1
ef:
	jK = *(*int32)(unsafe.Add(a, uint32(et)))
	jL = base.B2i32(jK == n)
	if jK == n {
		bO = jL
		goto i
	}
	if eu != 0 {
		et = et + 4
		eu = eu + -1
		goto ef
	}
	bO = jL
	goto i
ee:
	pp = m.G18
	bO = base.B2i32(n == pp)
	goto i
ec:
	ex = n + 16
	jO = ew
eg:
	pq = *(*int32)(unsafe.Add(a, uint32(ex)))
	if h == pq {
		goto eh
	}
	jP = jO + -1
	if jP != 0 {
		ex = ex + 4
		jO = jP
		goto eg
	}
	ey = 0
ei:
	aT = *(*int32)(unsafe.Add(a, uint32(n+16+ey<<2)))
	pr = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+84))
	if -1 < ps {
		goto j
	}
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+87)))
	if pt&64 == 0 {
		goto j
	}
	c8 = 1
	if h == aT {
		bP = c8
		goto k
	}
	ez = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if ez == 0 {
		goto ej
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(ez)+8))
	if jQ < 1 {
		goto j
	}
	eA = ez + 16
	jR = jQ
ek:
	pu = *(*int32)(unsafe.Add(a, uint32(eA)))
	if pu == aT {
		bP = c8
		goto k
	}
	jS = jR + -1
	if jS == 0 {
		goto j
	}
	eA = eA + 4
	jR = jS
	goto ek
eh:
	eC = 1
	goto bQ
k:
	eC = bP
	goto bQ
el:
	bP = 0
	goto k
j:
	jU = ey + 1
	if jU != ew {
		ey = jU
		goto ei
	}
	goto el
ej:
	eB = h
em:
	if eB == 0 {
		goto en
	}
	jT = *(*int32)(unsafe.Add(a, uint32(eB)+128))
	if jT != aT {
		eB = jT
		goto em
	}
	bP = c8
	goto k
en:
	pv = m.G18
	if aT == pv {
		bP = c8
		goto k
	}
	goto j
dn:
	db = *(*int32)(unsafe.Add(a, uint32(K)+88))
	j3 = 0
	*(*int32)(unsafe.Add(a, uint32(K)+88)) = j3
	if db == j3 {
		goto an
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < j4 {
		goto an
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = j5
	if j5 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
an:
	j6 = *(*int32)(unsafe.Add(a, uint32(K)+92))
	dc = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = c2
	if dc == 0 {
		goto ao
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < j7 {
		goto ao
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = j8
	if j8 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
ao:
	if v == 0 {
		goto ap
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < j9 {
		goto ap
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ka
	if ka != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ap:
	if w == 0 {
		I = u
		J = bC
		t = G
		goto q
	}
	kb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < kb {
		I = u
		J = bC
		t = G
		goto q
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = kc
	if kc != 0 {
		I = u
		J = bC
		t = G
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	I = u
	J = bC
	t = G
	goto q
cR:
	ko = 89434
	goto cS
ci:
	kt = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[83])))
	eI = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[93])))
	pE = *(*int32)(unsafe.Add(a, uint32(eI)+12))
	bU = m.Env.X_PyDict_GetItem_KnownHash(m, pD, eI, pE)
	a = m.M
	if bU == 0 {
		goto eo
	}
	ku = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ku {
		ab = bU
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = ku + 1
	ab = bU
	goto M
eo:
	kv = m.Env.PyErr_Occurred(m)
	a = m.M
	if kv == 0 {
		goto bR
	}
	pF = m.G15
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	pH = m.Env.PyErr_GivenExceptionMatches(m, kv, pG)
	a = m.M
	if pH != 0 {
		goto ep
	}
	dE = 526
	dF = q
	dG = D
	goto m
bR:
	kw = Fn6335(m, eI)
	a = m.M
	if kw != 0 {
		ab = kw
		goto M
	}
	dE = 526
	dF = q
	dG = D
	goto m
ep:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bR
cf:
	kz = m.Env.PyErr_Occurred(m)
	a = m.M
	if kz == 0 {
		goto bS
	}
	pK = m.G15
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	pM = m.Env.PyErr_GivenExceptionMatches(m, kz, pL)
	a = m.M
	if pM != 0 {
		goto eq
	}
	O = al
	P = b
	Q = d
	ac = 541
	R = am
	S = an
	T = ao
	U = ap
	V = aq
	goto b
bS:
	kA = Fn6335(m, eJ)
	a = m.M
	if kA != 0 {
		aa = kA
		goto aE
	}
	O = al
	P = b
	Q = d
	ac = 541
	R = am
	S = an
	T = ao
	U = ap
	V = aq
	goto b
eq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bS
cg:
	eK = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	kB = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < kB {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = kB + 1
er:
	kC = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < kC {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = kC + 1
es:
	kD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < kD {
		goto bT
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = kE
	if kE != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bT:
	bW = eK
	kF = b + 144
	a4 = eL
	kG = 3
	goto ch
ca:
	eM = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	kR = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < kR {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(eN))) = kR + 1
et:
	kS = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < kS {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(eM))) = kS + 1
eu:
	kT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < kT {
		goto bU
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = kU
	if kU != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bU:
	kV = 1
	kW = b + 144
	a5 = eM
	aF = eN
	goto cb
ce:
	eO = 0
	cB = eO
	cC = b
	cD = d
	cE = kY
	cF = q
	cG = eO
	cH = eO
	cI = D
	cJ = s
	goto E
b8:
	lc = 89434
	goto b9
b6:
	lq = 0
	eW = a8
	eX = lq
	eY = a6
	eZ = a7
	e0 = lq
	b3 = a9
	e1 = ba
	e2 = bb
	e3 = bc
	e4 = bd
	e5 = be
	e6 = bf
	goto K
}
func Fn6638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, kD, b, bm, cc, cd, dO, ce, dP, cf, dQ, cg, dR, ch, dS, ci int32
	var kE, kF, dT, kG, dU, kH, dV, cj, dW, kI, dX, kJ, dY, ck, dZ, kK int32
	var d0, kL, d1, cl, d2, kM, d3, kN, d4, cm, d5, kO, d6, kP, d7, cn int32
	var d8, kQ, d9, kR, ea, co, kS, bn, kT, kU, kV, bo, eb, ec, ar, bp int32
	var ed, ee, bq, ef, eg, eh, br, ei, ej, ek, el, bs, em, cp, cq, cr int32
	var cs, ct, en, kW, eo, kX, ep, eq, kY, er, kZ, es, et, k0, eu, k1 int32
	var ev, ew, k2, ex, k3, ey, ez, k4, bt, k5, eA, k6, cu, X, v, bu int32
	var bv, J, bw, k7, c, eB, eC, as, k8, eD, eE, eF, k9, la, lb, bx int32
	var eG, eH, by, eI, eJ, bz, eK, eL, bA, eM, eN, bB, eO, eP, bC, eQ int32
	var eR, eS, eT, Y, lc, eU, ld, eV, le, lf, eW, eX, eY, lg, eZ, lh int32
	var e0, li, lj, e1, cv, lk, ll, e2, lm, e3, ln, lo, cw, e4, K, lp int32
	var e5, lq, e6, lr, ls, e7, e8, e9, fa, fb, lt, lu, fc, lv, cx, lw int32
	var aO, fd, fe, lx, ly, lz, ff, w, lA, lB, cy, cz, fg, fh, fi, fj int32
	var aP, at, fk, fl, fm, Z, fn, fo, fp, fq, lC, fr, lD, fs, lE, lF int32
	var ft, fu, fv, fw, lG, cA, lH, aQ, fx, fy, lI, lJ, lK, fz, x, lL int32
	var fA, lM, fB, lN, lO, y, fC, fD, lP, lQ, cB, cC, fE, fF, fG, fH int32
	var aR, au, fI, fJ, fK, r, fL, fM, fN, fO, aS, lR, lS, lT, lU, fP int32
	var fQ, fR, fS, fT, lV, fU, lW, cD, lX, aT, fV, fW, lY, lZ, l4, fX int32
	var z, l5, fY, l6, fZ, l7, l8, s, f0, f1, f2, l9, cE, ma, aU, f3 int32
	var f4, mb, mc, md, f5, av, me, mf, cF, cG, f6, f7, f8, f9, aw, ga int32
	var gb, aV, mg, mh, gc, bD, gd, ge, gf, gg, gh, gi, cH, gj, gk, gl int32
	var mi, cI, mj, aW, gm, gn, mk, ml, mm, gp, A, mn, mo, cJ, cK, gq int32
	var gr, gs, gt, ax, aX, gu, gv, gw, aa, gx, gy, gz, gA, mp, gB, mq int32
	var gC, mr, ms, gD, gE, gF, gG, mt, cL, mu, aY, gH, gI, mv, mw, mx int32
	var gJ, B, my, gK, mz, gL, mA, mB, C, gM, gN, mC, mD, cM, cN, gO int32
	var gP, gQ, gR, aZ, ay, gS, gT, gU, t, gV, gW, gX, gY, cO, mE, mF int32
	var mG, mH, gZ, g0, g1, g2, g3, mI, mJ, L, mK, g4, mL, g5, mM, mN int32
	var u, g6, g7, mO, mP, a0, mQ, mR, cP, cQ, g8, g9, ha, hb, cR, hc int32
	var hd, a1, mS, mT, bE, he, hf, hg, hh, cS, hi, hj, hk, mU, mV, N int32
	var mW, mX, cT, cU, hl, hm, hn, ho, cV, a2, hp, hq, ab, hr, hs, mY int32
	var ht, mZ, hu, m0, m1, hv, hw, hx, hy, m2, hz, m3, hA, m4, m5, hB int32
	var hC, hD, cW, cX, m6, hE, m7, hF, m8, m9, O, na, hG, nb, hH, nc int32
	var nd, hI, hJ, hK, hL, ne, nf, ng, nh, hM, hN, hO, cY, cZ, ni, nj int32
	var q, hP, nk, nl, hQ, hR, hS, hT, hU, bF, az, aA, aB, hV, nm, hW int32
	var c0, nn, c1, bG, bH, bI, hX, d, bJ, a3, c2, h, i, j, D, no int32
	var np, hY, nq, c3, hZ, c4, h0, h1, c5, c6, h2, h3, nr, ns, nt, h4 int32
	var h5, e, bK, h6, nu, nv, h7, h8, bL, h9, nw, c7, bM, ia, nx, ib int32
	var c8, ic, id, a4, ny, nz, nA, nB, c9, ie, ig, ih, nC, nD, nE, bN int32
	var ii, bO, ij, da, ik, il, im, in, db, a5, a6, a7, io, ip, o, iq int32
	var ir, nF, nG, bP, ac, is, nH, aC, nI, a8, nJ, nK, it, iu, iv, iw int32
	var ix, iy, n, k, l, iz, iA, iB, iC, iD, iE, nL, iF, nM, iG, nN int32
	var nO, bQ, iH, dc, P, nP, nQ, iI, iJ, ad, E, iK, iL, iM, iN, nR int32
	var nS, nT, nU, nV, iO, nW, nX, iP, dd, nY, iQ, iR, ae, nZ, iS, n0 int32
	var n1, iT, n2, n3, n4, n5, iU, af, iV, iW, iX, iY, n6, iZ, n7, i0 int32
	var n8, n9, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, je int32
	var jf, jg, jh, ji, F, G, H, oa, ob, oc, I, od, jj, oe, jk, of int32
	var og, ag, de, df, dg, dh, di, jl, oh, oi, dj, dk, jm, jn, jo, jp int32
	var bR, aD, jq, jr, oj, ah, js, ai, jt, ju, jv, jw, jx, jy, dl, jz int32
	var jA, jB, ok, jC, ol, jD, om, on, jE, jF, jG, jH, jI, jJ, jK, dm int32
	var bS, dn, jL, jM, oo, op, oq, or, os, jN, a9, aj, ak, al, am, an int32
	var ao, ap, jO, jP, do, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0 int32
	var j1, dp, j2, j3, j4, bT, dq, dr, ds, dt, du, dv, dw, dx, dy, dz int32
	var dA, ba, dB, dC, dD, dE, j5, j6, bU, bV, bW, aE, dF, dG, dH, dI int32
	var dJ, bb, dK, dL, dM, j7, j8, bX, bY, bZ, b0, b1, b2, b3, b4, bc int32
	var bd, be, bf, bg, bh, bi, bj, j9, ka, Q, R, S, T, U, V, W int32
	var kb, kc, kd, ke, kf, kg, f, g, kh, aF, aG, aH, aI, aJ, ki, aK int32
	var p, aL, aM, aN, kj, kk, kl, km, kn, ko, b5, kp, kq, b6, kr, ks int32
	var b7, kt, ku, b8, kv, kw, b9, kx, ky, ca, kz, kA, cb, kB, kC, bk int32
	var bl int32
	var dN, ot, ou, ov, ow int64
	_, _, _, _, _, _ = kV, k8, lb, nB, nE, os
	aq = 0
	kD = m.G0
	b = kD - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aq
	dN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dN
	bm = m.G1
	ot = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ow
	if l3 == aq {
		goto Z
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cc < 0 {
		goto p
	}
	if cc == 0 {
		goto Z
	}
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto ad
	case 4:
		goto ae
	case 5:
		goto bw
	default:
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 68419
	k8 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto by
	}
	eD = as + 4318
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eD
	if l2 < 1 {
		goto bA
	}
	eE = 5
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eE
	if l2 < 1 {
		goto bC
	}
	eF = as + 18628
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eF
	k9 = m.G13
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = m.Env.PyErr_Format(m, la, as+88888, b)
	a = m.M
f:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bx == 0 {
		goto q
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < eG {
		goto q
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = eH
	if eH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
q:
	by = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if by == 0 {
		goto r
	}
	eI = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < eI {
		goto r
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = eJ
	if eJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
r:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bz == 0 {
		goto s
	}
	eK = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < eK {
		goto s
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = eL
	if eL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
s:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bA == 0 {
		goto t
	}
	eM = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < eM {
		goto t
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = eN
	if eN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
t:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bB == 0 {
		goto u
	}
	eO = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < eO {
		goto u
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = eP
	if eP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
u:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bC == 0 {
		goto v
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < eQ {
		goto v
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = eR
	if eR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
v:
	eS = m.G1
	Fn6328(m, eS+64674, 601, eS+2057)
	a = m.M
	bk = b
	bl = 0
g:
	m.G0 = bk + 176
	return bl
w:
	if aN == 0 {
		goto x
	}
	kj = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < kj {
		goto x
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = kk
	if kk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
x:
	if aL == 0 {
		goto y
	}
	kl = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kl {
		goto y
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = km
	if km != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
y:
	if aK == 0 {
		goto z
	}
	kn = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < kn {
		goto z
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ko
	if ko != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
z:
	b5 = *(*int32)(unsafe.Add(a, uint32(p)+144))
	if b5 == 0 {
		goto A
	}
	kp = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < kp {
		goto A
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = kq
	if kq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
A:
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+148))
	if b6 == 0 {
		goto B
	}
	kr = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < kr {
		goto B
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = ks
	if ks != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
B:
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+152))
	if b7 == 0 {
		goto C
	}
	kt = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < kt {
		goto C
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = ku
	if ku != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
C:
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+156))
	if b8 == 0 {
		goto D
	}
	kv = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < kv {
		goto D
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = kw
	if kw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
D:
	b9 = *(*int32)(unsafe.Add(a, uint32(p)+160))
	if b9 == 0 {
		goto E
	}
	kx = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < kx {
		goto E
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = ky
	if ky != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
E:
	ca = *(*int32)(unsafe.Add(a, uint32(p)+164))
	if ca == 0 {
		goto F
	}
	kz = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < kz {
		goto F
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = kA
	if kA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
F:
	cb = *(*int32)(unsafe.Add(a, uint32(p)+168))
	if cb == 0 {
		bk = p
		bl = aM
		goto g
	}
	kB = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < kB {
		bk = p
		bl = aM
		goto g
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = kC
	if kC != 0 {
		bk = p
		bl = aM
		goto g
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	bk = p
	bl = aM
	goto g
c:
	ki = m.G1
	Fn6328(m, ki+64674, aJ, ki+2057)
	a = m.M
	aK = aF
	p = aG
	aL = aH
	aM = 0
	aN = aI
	goto w
a:
	kh = 0
	aF = f
	aG = b
	aH = kh
	aI = kh
	aJ = g
	goto c
af:
	lc = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[92])))
	ld = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(ld)+76))
	if eV == 0 {
		goto bE
	}
	le = m.T0[eV].(func(*base.Module, int32, int32, int32) int32)(m, c, eU, Y)
	a = m.M
	eW = le
bF:
	if 0 <= eW {
		goto bG
	}
	az = Y
	aA = 0
	aB = 613
e:
	hV = 0
	de = hV
	df = hV
	dg = az
	dh = aA
	di = aB
ag:
	jl = 0
	aj = de
	ak = df
	al = dg
	am = dh
	an = jl
	ao = jl
	ap = di
d:
	dy = aj
	dz = 0
	dA = ak
	ba = al
	dB = am
	dC = an
	dD = ao
	dE = ap
ah:
	j5 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < j5 {
		goto ai
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = j6
	if j6 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ai:
	bX = dy
	bY = dz
	bZ = dA
	b0 = dB
	b1 = dC
	b2 = dD
	b3 = dE
	b4 = 0
aj:
	if b2 == 0 {
		Q = bX
		R = bY
		S = bZ
		T = b0
		U = b1
		V = b3
		W = b4
		goto h
	}
	bc = bX
	bd = bY
	be = bZ
	bf = b0
	bg = b1
	bh = b2
	bi = b3
	bj = b4
ak:
	j9 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < j9 {
		Q = bc
		R = bd
		S = be
		T = bf
		U = bg
		V = bi
		W = bj
		goto h
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ka
	if ka != 0 {
		Q = bc
		R = bd
		S = be
		T = bf
		U = bg
		V = bi
		W = bj
		goto h
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	Q = bc
	R = bd
	S = be
	T = bf
	U = bg
	V = bi
	W = bj
h:
	if U == 0 {
		goto G
	}
	kb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < kb {
		goto G
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = kc
	if kc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
G:
	if R == 0 {
		goto H
	}
	kd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < kd {
		goto H
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ke
	if ke != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
H:
	if W == 0 {
		aF = Q
		aG = b
		aH = S
		aI = T
		aJ = V
		goto c
	}
	kf = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < kf {
		aF = Q
		aG = b
		aH = S
		aI = T
		aJ = V
		goto c
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = kg
	if kg != 0 {
		aF = Q
		aG = b
		aH = S
		aI = T
		aJ = V
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	aF = Q
	aG = b
	aH = S
	aI = T
	aJ = V
	goto c
bH:
	eT = m.Env.PySequence_List(m, bu)
	a = m.M
	if eT != 0 {
		Y = eT
		goto af
	}
	f = 0
	g = 613
	goto a
I:
	k7 = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bu != k7 {
		goto bH
	}
	eB = 0
	eC = m.Env.PyList_New(m, eB)
	a = m.M
	if eC != 0 {
		Y = eC
		goto af
	}
	f = eB
	g = 613
	goto a
Z:
	ar = 0
	switch l2 + -1 {
	case 0:
		cp = ar
		cq = aq
		cr = ar
		cs = ar
		goto al
	case 1:
		ej = aq
		ek = ar
		el = ar
		goto am
	case 2:
		eg = aq
		eh = ar
		goto an
	case 3:
		ee = aq
		goto ao
	case 4:
		goto bI
	default:
		goto bx
	}
p:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bo == 0 {
		goto f
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < eb {
		goto f
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ec
	if ec != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	goto f
aa:
	ci = 0
	kE = m.G1
	kF = Fn6525(m, l3, l1+l2<<2, b+112, ci, b+144, l2, cc, kE+68419, ci)
	a = m.M
	if kF < ci {
		goto p
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dT != 0 {
		cj = dT
		goto bJ
	}
	kG = m.G5
	dU = *(*int32)(unsafe.Add(a, uint32(kG)))
	if 1073741823 < dU {
		goto bK
	}
	kH = m.G5
	*(*int32)(unsafe.Add(a, uint32(kH))) = dU + 1
bK:
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dV
	cj = dV
bJ:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dW != 0 {
		ck = dW
		goto bL
	}
	kI = m.G11
	dX = *(*int32)(unsafe.Add(a, uint32(kI)))
	if 1073741823 < dX {
		goto bM
	}
	kJ = m.G11
	*(*int32)(unsafe.Add(a, uint32(kJ))) = dX + 1
bM:
	dY = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dY
	ck = dY
bL:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dZ != 0 {
		cl = dZ
		goto bN
	}
	kK = m.G5
	d0 = *(*int32)(unsafe.Add(a, uint32(kK)))
	if 1073741823 < d0 {
		goto bO
	}
	kL = m.G5
	*(*int32)(unsafe.Add(a, uint32(kL))) = d0 + 1
bO:
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d1
	cl = d1
bN:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if d2 != 0 {
		cm = d2
		goto bP
	}
	kM = m.G5
	d3 = *(*int32)(unsafe.Add(a, uint32(kM)))
	if 1073741823 < d3 {
		goto bQ
	}
	kN = m.G5
	*(*int32)(unsafe.Add(a, uint32(kN))) = d3 + 1
bQ:
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d4
	cm = d4
bP:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if d5 != 0 {
		cn = d5
		goto bR
	}
	kO = m.G5
	d6 = *(*int32)(unsafe.Add(a, uint32(kO)))
	if 1073741823 < d6 {
		goto bS
	}
	kP = m.G5
	*(*int32)(unsafe.Add(a, uint32(kP))) = d6 + 1
bS:
	d7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d7
	cn = d7
bR:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if d8 != 0 {
		co = d8
		goto bT
	}
	kQ = m.G5
	d9 = *(*int32)(unsafe.Add(a, uint32(kQ)))
	if 1073741823 < d9 {
		goto bU
	}
	kR = m.G5
	*(*int32)(unsafe.Add(a, uint32(kR))) = d9 + 1
bU:
	ea = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ea
	co = ea
bT:
	if l2 != 0 {
		X = cl
		v = cm
		bu = cj
		bv = ck
		J = cn
		bw = co
		goto I
	}
	kS = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if kS != 0 {
		X = cl
		v = cm
		bu = cj
		bv = ck
		J = cn
		bw = co
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bn + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bn + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bn + 89434
	kT = m.G13
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = m.Env.PyErr_Format(m, kU, bn+88888, b+80)
	a = m.M
	goto p
ab:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)))
	dS = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < dS {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = dS + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ch
	goto aa
ac:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < dR {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = dR + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cg
	goto ab
ad:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < dQ {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = dQ + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cf
	goto ac
ae:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dP {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = dP + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ce
	goto ad
bw:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dO = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dO {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dO + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cd
	goto ae
al:
	ct = *(*int32)(unsafe.Add(a, uint32(l1)))
	en = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < en {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = en + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ct
	if cr != 0 {
		eq = cr
		goto b1
	}
	kW = m.G5
	eo = *(*int32)(unsafe.Add(a, uint32(kW)))
	if 1073741823 < eo {
		goto b2
	}
	kX = m.G5
	*(*int32)(unsafe.Add(a, uint32(kX))) = eo + 1
b2:
	ep = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ep
	eq = ep
b1:
	if cs != 0 {
		et = cs
		goto b3
	}
	kY = m.G11
	er = *(*int32)(unsafe.Add(a, uint32(kY)))
	if 1073741823 < er {
		goto b4
	}
	kZ = m.G11
	*(*int32)(unsafe.Add(a, uint32(kZ))) = er + 1
b4:
	es = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = es
	et = es
b3:
	if cp != 0 {
		ew = cp
		goto b5
	}
	k0 = m.G5
	eu = *(*int32)(unsafe.Add(a, uint32(k0)))
	if 1073741823 < eu {
		goto b6
	}
	k1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(k1))) = eu + 1
b6:
	ev = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ev
	ew = ev
b5:
	if cq != 0 {
		ez = cq
		goto b7
	}
	k2 = m.G5
	ex = *(*int32)(unsafe.Add(a, uint32(k2)))
	if 1073741823 < ex {
		goto b8
	}
	k3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(k3))) = ex + 1
b8:
	ey = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ey
	ez = ey
b7:
	k4 = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(k4)))
	if bt < 1073741824 {
		goto b9
	}
	k5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = k5
ap:
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cu
	X = ew
	v = ez
	bu = eq
	bv = et
	J = cu
	bw = cu
	goto I
am:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	em = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < em {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = em + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bs
	cp = ek
	cq = ej
	cr = bs
	cs = el
	goto al
an:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ei {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ei + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = br
	ej = eg
	ek = eh
	el = br
	goto am
ao:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ef {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ef + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bq
	eg = ee
	eh = bq
	goto an
bI:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ed = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ed {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ed + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bp
	ee = bp
	goto ao
b9:
	eA = m.G5
	*(*int32)(unsafe.Add(a, uint32(eA))) = bt + 1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eA
	if bt == 1073741823 {
		goto ap
	}
	k6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(k6))) = bt + 2
	goto ap
by:
	eD = as + 5029
	goto bz
bA:
	eE = 1
	goto bB
bC:
	eF = as + 89434
	goto bD
bE:
	lf = m.Env.PyObject_SetAttr(m, c, eU, Y)
	a = m.M
	eW = lf
	goto bF
J:
	f = 0
	g = 618
	goto a
aq:
	f = 0
	g = 620
	goto a
K:
	j7 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < j7 {
		goto ar
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = j8
	if j8 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ar:
	bX = dF
	bY = dM
	bZ = dH
	b0 = dI
	b1 = dJ
	b2 = dK
	b3 = dL
	b4 = dG
	goto aj
i:
	aE = 0
	dF = aE
	dG = bU
	dH = aE
	dI = aE
	dJ = aE
	bb = bV
	dK = aE
	dL = bW
	dM = aE
	goto K
as:
	dx = 0
	if dt == dx {
		Q = dq
		R = dr
		S = ds
		T = du
		U = dv
		V = dw
		W = dx
		goto h
	}
	dy = dq
	dz = dr
	dA = ds
	ba = dt
	dB = du
	dC = dv
	dD = dx
	dE = dw
	goto ah
at:
	bT = 0
	dq = bT
	dr = j2
	ds = bT
	dt = j3
	du = bT
	dv = bT
	dw = j4
	goto as
L:
	f = dp
	g = 621
	goto a
au:
	j1 = 0
	bc = jV
	bd = j1
	be = jW
	bf = jX
	bg = jY
	bh = jZ
	bi = j0
	bj = j1
	goto ak
av:
	jV = jQ
	jW = jR
	jX = jS
	jY = 0
	jZ = jT
	j0 = jU
	goto au
aw:
	do = 0
	jQ = do
	jR = do
	jS = do
	jT = jO
	jU = jP
	goto av
ax:
	bU = 0
	bV = s
	bW = 624
	goto i
ay:
	f = cH
	g = 626
	goto a
M:
	jL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jL {
		goto az
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jM
	if jM != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
az:
	oo = Fn6559(m)
	a = m.M
	if oo != 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dm
	op = m.G1
	oq = m.G38
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	os = m.Env.PyErr_Format(m, or, op+37992, b+64)
	a = m.M
ce:
	jN = 638
	a9 = 0
	if ac == a9 {
		bc = h
		bd = a9
		be = i
		bf = j
		bg = bS
		bh = d
		bi = jN
		bj = a9
		goto ak
	}
	dF = h
	dG = a9
	dH = i
	dI = j
	dJ = bS
	bb = ac
	dK = d
	dL = jN
	dM = a9
	goto K
j:
	aj = l
	ak = k
	al = ae
	am = n
	an = E
	ao = d
	ap = dc
	goto d
k:
	jI = m.G5
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < jJ {
		aK = F
		p = b
		aL = G
		aM = jI
		aN = H
		goto w
	}
	jK = m.G5
	*(*int32)(unsafe.Add(a, uint32(jK))) = jJ + 1
	aK = F
	p = b
	aL = G
	aM = jK
	aN = H
	goto w
cf:
	oh = *(*int32)(unsafe.Add(a, uint32(I)+4))
	oi = m.G28
	if oh == oi {
		goto cg
	}
	bR = 0
	aD = I
	jq = b + 116
	jr = -2147483647
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bR
	oj = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[100])))
	if ah == 0 {
		jz = bR
		jA = aD
		jB = ag
		goto ci
	}
	js = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < js {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = js + 1
cj:
	ai = m.Env.PyObject_Vectorcall(m, aD, jq, jr, ah)
	a = m.M
	Fn6289(m, bR)
	a = m.M
	jt = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jt {
		goto aA
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ju
	if ju != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aA:
	jv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jv {
		goto aB
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jw
	if jw != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aB:
	jx = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jx {
		goto aC
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jy
	if jy != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aC:
	if ai != 0 {
		goto ck
	}
	dl = 0
	jz = dl
	jA = dl
	jB = dl
ci:
	dq = F
	dr = jz
	ds = G
	dt = jA
	du = H
	dv = jB
	dw = 641
	goto as
l:
	oa = m.G5
	if bw == oa {
		goto k
	}
	ob = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[101])))
	I = Fn6325(m, oc)
	a = m.M
	if I != 0 {
		goto cl
	}
	aF = F
	aG = b
	aH = G
	aI = H
	aJ = 641
	goto c
m:
	c2 = 0
	h = c2
	i = c2
	j = c2
	D = bJ
N:
	if a3 != 0 {
		goto cm
	}
	no = *(*int32)(unsafe.Add(a, uint32(d)+4))
	np = m.G20
	hY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if no != np {
		goto cn
	}
	if hY <= D {
		goto n
	}
	nq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(nq+D<<2)))
	hZ = *(*int32)(unsafe.Add(a, uint32(c3)))
	if hZ < 1073741824 {
		h1 = hZ
		c5 = c3
		goto aD
	}
	c6 = c3
aE:
	e = c6
	bK = D + 1
co:
	h6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nu = m.G21
	if h6 == nu {
		goto cp
	}
	nv = m.G20
	if h6 != nv {
		goto cq
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h7 != 3 {
		a4 = h7
		goto aF
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(h8)))
	h9 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < h9 {
		c7 = h8
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = h9 + 1
	nw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c7 = nw
cr:
	bM = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ia {
		ib = c7
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = ia + 1
	nx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ib = nx
cs:
	c8 = *(*int32)(unsafe.Add(a, uint32(ib)+8))
	ic = *(*int32)(unsafe.Add(a, uint32(c8)))
	if ic <= 1073741823 {
		il = ic
		im = bL
		in = bM
		db = c8
		goto aG
	}
	a5 = bL
	a6 = bM
	a7 = c8
aH:
	io = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < io {
		n = a5
		k = a6
		l = a7
		goto o
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ip
	if ip == 0 {
		iv = e
		iw = a5
		ix = a6
		iy = a7
		goto aI
	}
	n = a5
	k = a6
	l = a7
o:
	if j == 0 {
		goto O
	}
	iz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iz {
		goto O
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = iA
	if iA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	if i == 0 {
		goto P
	}
	iB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < iB {
		goto P
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = iC
	if iC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	if h == 0 {
		goto Q
	}
	iD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iD {
		goto Q
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iE
	if iE != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	nL = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[102])))
	nM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(nM)+72))
	if iG == 0 {
		goto ct
	}
	nN = m.T0[iG].(func(*base.Module, int32, int32) int32)(m, c, iF)
	a = m.M
	bQ = nN
cu:
	if bQ != 0 {
		goto cv
	}
	iH = 0
	i5 = iH
	i6 = 639
	i7 = iH
cw:
	i8 = i5
	i9 = 0
	ja = i6
	jb = i7
cx:
	jc = l
	jd = i8
	je = i9
	jf = ja
	jg = jb
cy:
	bX = jc
	bY = jd
	bZ = k
	b0 = n
	b1 = je
	b2 = d
	b3 = jf
	b4 = jg
	goto aj
aJ:
	if 1073741823 < c1 {
		d = bG
		bJ = bH
		a3 = bI
		goto m
	}
	hX = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hX
	if hX != 0 {
		d = bG
		bJ = bH
		a3 = bI
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = bG
	bJ = bH
	a3 = bI
	goto m
cz:
	nm = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(nm)+112))
	if hW != 0 {
		goto cA
	}
	c0 = 0
	aj = c0
	ak = c0
	al = q
	am = hU
	an = c0
	ao = bF
	ap = hT
	goto d
bG:
	eX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eX {
		goto aK
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eY
	if eY != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aK:
	lg = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[103])))
	lh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(lh)+76))
	if e0 == 0 {
		goto cB
	}
	li = m.T0[e0].(func(*base.Module, int32, int32, int32) int32)(m, c, eZ, bv)
	a = m.M
	e1 = li
cC:
	cv = 0
	if cv <= e1 {
		goto cD
	}
	f = cv
	g = 614
	goto a
cB:
	lj = m.Env.PyObject_SetAttr(m, c, eZ, bv)
	a = m.M
	e1 = lj
	goto cC
cD:
	lk = m.G5
	if X != lk {
		goto cE
	}
	ll = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[104])))
	lm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(lm)+72))
	if e3 == 0 {
		goto cF
	}
	ln = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, c, e2)
	a = m.M
	cw = ln
cG:
	if cw != 0 {
		K = cw
		goto R
	}
	f = cv
	g = 615
	goto a
R:
	lp = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[105])))
	lq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(lq)+76))
	if e6 == 0 {
		goto cH
	}
	lr = m.T0[e6].(func(*base.Module, int32, int32, int32) int32)(m, c, e5, K)
	a = m.M
	e7 = lr
cI:
	e8 = 0
	if e8 <= e7 {
		goto cJ
	}
	e9 = 0
	de = e9
	df = e9
	dg = K
	dh = e8
	di = 615
	goto ag
cE:
	e4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e4 {
		K = X
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = e4 + 1
	K = X
	goto R
cF:
	lo = m.Env.PyObject_GetAttr(m, c, e2)
	a = m.M
	cw = lo
	goto cG
cH:
	ls = m.Env.PyObject_SetAttr(m, c, e5, K)
	a = m.M
	e7 = ls
	goto cI
cJ:
	fa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fa {
		goto aL
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fb
	if fb != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aL:
	lt = m.G5
	lu = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[83])))
	if v != lt {
		goto cK
	}
	lv = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[106])))
	lw = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, fc, cx, lw)
	a = m.M
	if aO == 0 {
		goto cL
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fd {
		w = aO
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = fd + 1
	w = aO
aM:
	lA = *(*int32)(unsafe.Add(a, uint32(w)+4))
	lB = m.G28
	if lA == lB {
		goto cM
	}
	aP = w
	at = 0
	fk = b + 116
	fl = -2147483647
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	fm = 0
	Z = Fn6326(m, aP, fk, fl, fm)
	a = m.M
	if at == fm {
		goto S
	}
	fn = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fn {
		goto S
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fo
	if fo != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
S:
	fp = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fp {
		goto aN
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fq
	if fq != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aN:
	if Z == 0 {
		goto J
	}
	lC = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[107])))
	lD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(lD)+76))
	if fs == 0 {
		goto cO
	}
	lE = m.T0[fs].(func(*base.Module, int32, int32, int32) int32)(m, c, fr, Z)
	a = m.M
	ft = lE
cP:
	fu = 0
	if fu <= ft {
		goto cQ
	}
	az = Z
	aA = fu
	aB = 618
	goto e
b:
	m6 = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[108])))
	m7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(m7)+72))
	if hF == 0 {
		goto cR
	}
	m8 = m.T0[hF].(func(*base.Module, int32, int32) int32)(m, c, hE)
	a = m.M
	O = m8
cS:
	if O != 0 {
		goto cT
	}
	f = 0
	g = 636
	goto a
T:
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	goto b
cK:
	lG = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[109])))
	lH = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, fc, cA, lH)
	a = m.M
	if aQ == 0 {
		goto cU
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fx {
		x = aQ
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fx + 1
	x = aQ
aO:
	lL = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[110])))
	lM = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(lM)+72))
	if fB == 0 {
		goto cV
	}
	lN = m.T0[fB].(func(*base.Module, int32, int32) int32)(m, x, fA)
	a = m.M
	y = lN
cW:
	if y != 0 {
		goto cX
	}
	bU = 0
	bV = x
	bW = 620
	goto i
cL:
	fe = m.Env.PyErr_Occurred(m)
	a = m.M
	if fe == 0 {
		goto cY
	}
	lx = m.G15
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = m.Env.PyErr_GivenExceptionMatches(m, fe, ly)
	a = m.M
	if lz == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cY:
	ff = Fn6335(m, cx)
	a = m.M
	if ff == 0 {
		goto J
	}
	w = ff
	goto aM
cM:
	cy = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(w)+12))
	fg = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fg {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fg + 1
cZ:
	fh = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fh {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fh + 1
c0:
	fi = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fi {
		goto aP
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fj
	if fj != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aP:
	aP = cy
	at = cz
	fk = b + 112
	fl = 2
	goto cN
cO:
	lF = m.Env.PyObject_SetAttr(m, c, fr, Z)
	a = m.M
	ft = lF
	goto cP
cQ:
	fv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fv {
		goto b
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fw
	if fw == 0 {
		cX = Z
		goto T
	}
	goto b
cU:
	fy = m.Env.PyErr_Occurred(m)
	a = m.M
	if fy == 0 {
		goto c1
	}
	lI = m.G15
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = m.Env.PyErr_GivenExceptionMatches(m, fy, lJ)
	a = m.M
	if lK == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c1:
	fz = Fn6335(m, cA)
	a = m.M
	if fz == 0 {
		goto aq
	}
	x = fz
	goto aO
cV:
	lO = m.Env.PyObject_GetAttr(m, x, fA)
	a = m.M
	y = lO
	goto cW
cX:
	fC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fC {
		goto aQ
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fD
	if fD != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aQ:
	lP = *(*int32)(unsafe.Add(a, uint32(y)+4))
	lQ = m.G28
	if lP == lQ {
		goto c2
	}
	aR = y
	au = 0
	fI = b + 116
	fJ = -2147483647
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	fK = 0
	r = Fn6326(m, aR, fI, fJ, fK)
	a = m.M
	if au == fK {
		goto U
	}
	fL = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fL {
		goto U
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fM
	if fM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
U:
	fN = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fN {
		goto aR
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fO
	if fO != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aR:
	aS = 0
	if r != 0 {
		goto c4
	}
	f = aS
	g = 620
	goto a
c2:
	cB = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fE {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fE + 1
c5:
	fF = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < fF {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = fF + 1
c6:
	fG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fG {
		goto aS
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fH
	if fH != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aS:
	aR = cB
	au = cC
	fI = b + 112
	fJ = 2
	goto c3
c4:
	lR = m.G11
	if r == lR {
		goto aT
	}
	lS = m.G12
	if r == lS {
		goto aT
	}
	lT = m.G5
	if r != lT {
		goto c7
	}
aT:
	lU = m.G11
	fR = base.B2i32(r == lU)
c8:
	fS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fS {
		goto aU
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fT
	if fT != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aU:
	lV = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[83])))
	if fR == 0 {
		goto c9
	}
	lW = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[111])))
	lX = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, fU, cD, lX)
	a = m.M
	if aT == 0 {
		goto da
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fV {
		z = aT
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = fV + 1
	z = aT
aV:
	l5 = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[112])))
	l6 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(l6)+72))
	if fZ == 0 {
		goto db
	}
	l7 = m.T0[fZ].(func(*base.Module, int32, int32) int32)(m, z, fY)
	a = m.M
	s = l7
dc:
	if s != 0 {
		goto dd
	}
	jO = z
	jP = 621
	goto aw
c7:
	fP = 0
	fQ = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if fP <= fQ {
		fR = fQ
		goto c8
	}
	j2 = fP
	j3 = r
	j4 = 620
	goto at
c9:
	mt = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[109])))
	mu = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, fU, cL, mu)
	a = m.M
	if aY == 0 {
		goto de
	}
	gH = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gH {
		B = aY
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = gH + 1
	B = aY
aW:
	my = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[113])))
	mz = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(mz)+72))
	if gL == 0 {
		goto df
	}
	mA = m.T0[gL].(func(*base.Module, int32, int32) int32)(m, B, gK)
	a = m.M
	C = mA
dg:
	if C != 0 {
		goto dh
	}
	bU = 0
	bV = B
	bW = 627
	goto i
da:
	fW = m.Env.PyErr_Occurred(m)
	a = m.M
	if fW == 0 {
		goto di
	}
	lY = m.G15
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	l4 = m.Env.PyErr_GivenExceptionMatches(m, fW, lZ)
	a = m.M
	if l4 == 0 {
		dp = aS
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
di:
	fX = Fn6335(m, cD)
	a = m.M
	if fX == 0 {
		dp = aS
		goto L
	}
	z = fX
	goto aV
db:
	l8 = m.Env.PyObject_GetAttr(m, z, fY)
	a = m.M
	s = l8
	goto dc
dd:
	f0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < f0 {
		goto aX
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = f1
	if f1 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aX:
	f2 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[83])))
	cE = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[114])))
	ma = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, l9, cE, ma)
	a = m.M
	if aU == 0 {
		goto dj
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < f3 {
		av = aU
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = f3 + 1
	av = aU
aY:
	me = *(*int32)(unsafe.Add(a, uint32(s)+4))
	mf = m.G28
	if me == mf {
		goto dk
	}
	aw = 0
	ga = b + 116
	gb = -2147483646
	aV = s
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = mh
	gc = 0
	bD = Fn6326(m, aV, ga, gb, gc)
	a = m.M
	if aw == gc {
		goto V
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gd {
		goto V
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ge
	if ge != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
V:
	gf = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gf {
		goto aZ
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gg
	if gg != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aZ:
	gh = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gh {
		goto a0
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gi
	if gi != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
a0:
	cH = 0
	if bD == cH {
		dp = cH
		goto L
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gj {
		goto a1
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gk
	if gk != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
a1:
	gl = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[83])))
	cI = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[116])))
	mj = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, mi, cI, mj)
	a = m.M
	if aW == 0 {
		goto dm
	}
	gm = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gm {
		A = aW
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = gm + 1
	A = aW
a2:
	mn = *(*int32)(unsafe.Add(a, uint32(A)+4))
	mo = m.G28
	if mn == mo {
		goto dn
	}
	ax = 0
	aX = A
	gu = b + 116
	gv = -2147483647
do:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ax
	gw = 0
	aa = Fn6326(m, aX, gu, gv, gw)
	a = m.M
	if ax == gw {
		goto W
	}
	gx = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gx {
		goto W
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gy
	if gy != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
W:
	gz = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gz {
		goto a3
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gA
	if gA != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
a3:
	if aa != 0 {
		goto dp
	}
	f = 0
	g = 626
	goto a
dj:
	f4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f4 == 0 {
		goto dq
	}
	mb = m.G15
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = m.Env.PyErr_GivenExceptionMatches(m, f4, mc)
	a = m.M
	if md == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dq:
	f5 = Fn6335(m, cE)
	a = m.M
	if f5 == 0 {
		goto ax
	}
	av = f5
	goto aY
dk:
	cF = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(s)+12))
	f6 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < f6 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = f6 + 1
dr:
	f7 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < f7 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = f7 + 1
ds:
	f8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f8 {
		goto a4
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = f9
	if f9 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a4:
	aw = cG
	ga = b + 112
	gb = 3
	aV = cF
	goto dl
dm:
	gn = m.Env.PyErr_Occurred(m)
	a = m.M
	if gn == 0 {
		goto dt
	}
	mk = m.G15
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	mm = m.Env.PyErr_GivenExceptionMatches(m, gn, ml)
	a = m.M
	if mm == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dt:
	gp = Fn6335(m, cI)
	a = m.M
	if gp == 0 {
		goto ay
	}
	A = gp
	goto a2
dn:
	cJ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(A)+12))
	gq = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < gq {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = gq + 1
du:
	gr = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < gr {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = gr + 1
dv:
	gs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gs {
		goto a5
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gt
	if gt != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a5:
	ax = cK
	aX = cJ
	gu = b + 112
	gv = 2
	goto do
dp:
	mp = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[107])))
	mq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(mq)+76))
	if gC == 0 {
		goto dw
	}
	mr = m.T0[gC].(func(*base.Module, int32, int32, int32) int32)(m, c, gB, aa)
	a = m.M
	gD = mr
dx:
	gE = 0
	if gE <= gD {
		goto dy
	}
	az = aa
	aA = gE
	aB = 626
	goto e
dw:
	ms = m.Env.PyObject_SetAttr(m, c, gB, aa)
	a = m.M
	gD = ms
	goto dx
dy:
	gF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gF {
		goto b
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gG
	if gG != 0 {
		goto b
	}
	cX = aa
	goto T
X:
	f = cW
	g = 627
	goto a
de:
	gI = m.Env.PyErr_Occurred(m)
	a = m.M
	if gI == 0 {
		goto dz
	}
	mv = m.G15
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	mx = m.Env.PyErr_GivenExceptionMatches(m, gI, mw)
	a = m.M
	if mx == 0 {
		cW = aS
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dz:
	gJ = Fn6335(m, cL)
	a = m.M
	if gJ == 0 {
		cW = aS
		goto X
	}
	B = gJ
	goto aW
df:
	mB = m.Env.PyObject_GetAttr(m, B, gK)
	a = m.M
	C = mB
	goto dg
dh:
	gM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gM {
		goto a6
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gN
	if gN != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a6:
	mC = *(*int32)(unsafe.Add(a, uint32(C)+4))
	mD = m.G28
	if mC == mD {
		goto dA
	}
	aZ = C
	ay = 0
	gS = b + 116
	gT = -2147483647
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ay
	gU = 0
	t = Fn6326(m, aZ, gS, gT, gU)
	a = m.M
	if ay == gU {
		goto Y
	}
	gV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gV {
		goto Y
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gW
	if gW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
Y:
	gX = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gX {
		goto a7
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gY
	if gY != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
a7:
	cO = 0
	if t == cO {
		cW = cO
		goto X
	}
	mE = m.G11
	if t == mE {
		goto a8
	}
	mF = m.G12
	if t == mF {
		goto a8
	}
	mG = m.G5
	if t != mG {
		goto dC
	}
a8:
	mH = m.G11
	g1 = base.B2i32(t == mH)
dD:
	g2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < g2 {
		goto a9
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = g3
	if g3 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a9:
	if g1 == 0 {
		goto dE
	}
	mI = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[111])))
	L = Fn6325(m, mJ)
	a = m.M
	if L == 0 {
		hD = cO
		goto ba
	}
	mK = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[112])))
	mL = *(*int32)(unsafe.Add(a, uint32(L)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(mL)+72))
	if g5 == 0 {
		goto dF
	}
	mM = m.T0[g5].(func(*base.Module, int32, int32) int32)(m, L, g4)
	a = m.M
	u = mM
dG:
	if u != 0 {
		goto dH
	}
	jO = L
	jP = 628
	goto aw
dA:
	cM = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < gO {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = gO + 1
dI:
	gP = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gP {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = gP + 1
dJ:
	gQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gQ {
		goto bb
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gR
	if gR != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bb:
	aZ = cM
	ay = cN
	gS = b + 112
	gT = 2
	goto dB
dC:
	gZ = 0
	g0 = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if gZ <= g0 {
		g1 = g0
		goto dD
	}
	j2 = gZ
	j3 = t
	j4 = 627
	goto at
ba:
	f = hD
	g = 628
	goto a
dE:
	m2 = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[107])))
	m3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(m3)+76))
	if hA == 0 {
		goto dK
	}
	m4 = m.T0[hA].(func(*base.Module, int32, int32, int32) int32)(m, c, hz, v)
	a = m.M
	hB = m4
dL:
	hC = 0
	if hC <= hB {
		goto b
	}
	f = hC
	g = 634
	goto a
dF:
	mN = m.Env.PyObject_GetAttr(m, L, g4)
	a = m.M
	u = mN
	goto dG
dH:
	g6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < g6 {
		goto bc
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = g7
	if g7 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bc:
	mO = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[114])))
	a0 = Fn6325(m, mP)
	a = m.M
	if a0 == 0 {
		bU = 0
		bV = u
		bW = 630
		goto i
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	mR = m.G28
	if mQ == mR {
		goto dM
	}
	cR = 0
	hc = b + 116
	hd = -2147483646
	a1 = u
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cR
	mS = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = mT
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a0
	bE = Fn6326(m, a1, hc, hd, 0)
	a = m.M
	Fn6289(m, cR)
	a = m.M
	he = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < he {
		goto bd
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = hf
	if hf != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bd:
	hg = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hg {
		goto be
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hh
	if hh != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
be:
	cS = 0
	if bE == cS {
		hD = cS
		goto ba
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hi {
		goto bf
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hj
	if hj != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bf:
	hk = 632
	mU = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[118])))
	N = Fn6325(m, mV)
	a = m.M
	if N == 0 {
		f = cS
		g = hk
		goto a
	}
	mW = *(*int32)(unsafe.Add(a, uint32(N)+4))
	mX = m.G28
	if mW == mX {
		goto dO
	}
	cV = 0
	a2 = N
	hp = b + 116
	hq = -2147483647
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cV
	ab = Fn6326(m, a2, hp, hq, 0)
	a = m.M
	Fn6289(m, cV)
	a = m.M
	hr = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hr {
		goto bg
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hs
	if hs != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bg:
	if ab != 0 {
		goto dQ
	}
	f = 0
	g = hk
	goto a
dM:
	cP = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	g8 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < g8 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = g8 + 1
dR:
	g9 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < g9 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = g9 + 1
dS:
	ha = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ha {
		goto bh
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hb
	if hb != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bh:
	cR = cQ
	hc = b + 112
	hd = 3
	a1 = cP
	goto dN
dO:
	cT = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(N)+12))
	hl = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < hl {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = hl + 1
dT:
	hm = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < hm {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = hm + 1
dU:
	hn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hn {
		goto bi
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ho
	if ho != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bi:
	cV = cU
	a2 = cT
	hp = b + 112
	hq = 2
	goto dP
dQ:
	mY = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[107])))
	mZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(mZ)+76))
	if hu == 0 {
		goto dV
	}
	m0 = m.T0[hu].(func(*base.Module, int32, int32, int32) int32)(m, c, ht, ab)
	a = m.M
	hv = m0
dW:
	hw = 0
	if hw <= hv {
		goto dX
	}
	az = ab
	aA = hw
	aB = 632
	goto e
dV:
	m1 = m.Env.PyObject_SetAttr(m, c, ht, ab)
	a = m.M
	hv = m1
	goto dW
dX:
	hx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hx {
		goto b
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hy
	if hy == 0 {
		cX = ab
		goto T
	}
	goto b
dK:
	m5 = m.Env.PyObject_SetAttr(m, c, hz, v)
	a = m.M
	hB = m5
	goto dL
cR:
	m9 = m.Env.PyObject_GetAttr(m, c, hE)
	a = m.M
	O = m9
	goto cS
cT:
	na = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[102])))
	nb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(nb)+76))
	if hH == 0 {
		goto dY
	}
	nc = m.T0[hH].(func(*base.Module, int32, int32, int32) int32)(m, c, hG, O)
	a = m.M
	hI = nc
dZ:
	hJ = 0
	if hJ <= hI {
		goto d0
	}
	az = O
	aA = hJ
	aB = 636
	goto e
dY:
	nd = m.Env.PyObject_SetAttr(m, c, hG, O)
	a = m.M
	hI = nd
	goto dZ
d0:
	hK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hK {
		goto bj
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hL
	if hL != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bj:
	ne = m.G11
	if J == ne {
		goto bk
	}
	nf = m.G12
	if J == nf {
		goto bk
	}
	ng = m.G5
	if J != ng {
		goto d1
	}
bk:
	nh = m.G11
	hO = base.B2i32(J == nh)
d2:
	if hO != 0 {
		goto d3
	}
	cY = 0
	F = cY
	G = cY
	H = cY
	goto l
d1:
	hM = 0
	hN = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if hM <= hN {
		hO = hN
		goto d2
	}
	f = hM
	g = 637
	goto a
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cZ
	ni = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[119])))
	q = Fn6326(m, nj, b+116, -2147483647, cZ)
	a = m.M
	if q == 0 {
		f = cZ
		g = 638
		goto a
	}
	hP = *(*int32)(unsafe.Add(a, uint32(q)+4))
	nk = m.G20
	if hP == nk {
		goto d4
	}
	nl = m.G21
	if hP != nl {
		goto d5
	}
d4:
	hQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if hQ <= 1073741823 {
		goto d6
	}
	d = q
	bJ = 0
	a3 = 0
	goto m
d5:
	hT = 638
	hU = 0
	bF = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if bF != 0 {
		goto cz
	}
	az = q
	aA = hU
	aB = hT
	goto e
d6:
	hR = hQ + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = hR
	hS = 0
	c1 = hR
	bG = q
	bH = hS
	bI = hS
	goto aJ
cA:
	nn = *(*int32)(unsafe.Add(a, uint32(q)))
	c1 = nn
	bG = bF
	bH = -1
	bI = hW
	goto aJ
n:
	h4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h4 {
		F = h
		G = i
		H = j
		goto l
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = h5
	if h5 != 0 {
		F = h
		G = i
		H = j
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	F = h
	G = i
	H = j
	goto l
cm:
	h2 = m.T0[a3].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if h2 != 0 {
		e = h2
		bK = D
		goto co
	}
	h3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h3 == 0 {
		goto n
	}
	nr = m.G37
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	nt = Fn6364(m, h3, ns)
	a = m.M
	if nt != 0 {
		goto d7
	}
	jQ = h
	jR = i
	jS = j
	jT = d
	jU = 638
	goto av
aD:
	*(*int32)(unsafe.Add(a, uint32(c5))) = h1 + 1
	c6 = c5
	goto aE
cn:
	if hY <= D {
		goto n
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d+16+D<<2)))
	h0 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < h0 {
		c6 = c4
		goto aE
	}
	h1 = h0
	c5 = c4
	goto aD
d7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
aI:
	m.Env.X_Py_Dealloc(m, iv)
	a = m.M
	n = iw
	k = ix
	l = iy
	goto o
d8:
	iq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iq {
		goto bl
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ir
	if ir != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bl:
	nF = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(nG)+112))
	ac = m.T0[bP].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if ac != 0 {
		goto d9
	}
	is = 0
	dm = nF + 18628
	bS = is
	dn = is
	goto M
bm:
	aj = h
	ak = i
	al = e
	am = j
	an = 0
	ao = d
	ap = 638
	goto d
cq:
	o = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if o != 0 {
		goto d8
	}
	goto bm
aG:
	*(*int32)(unsafe.Add(a, uint32(db))) = il + 1
	a5 = im
	a6 = in
	a7 = db
	goto aH
ea:
	bN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ii = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ii {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = ii + 1
eb:
	bO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ij = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ij {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = ij + 1
ec:
	da = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ik = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741824 <= ik {
		a5 = bN
		a6 = bO
		a7 = da
		goto aH
	}
	il = ik
	im = bN
	in = bO
	db = da
	goto aG
aF:
	if a4 < 4 {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	ny = m.G1
	nz = m.G38
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	nB = m.Env.PyErr_Format(m, nA, ny+88972, b+32)
	a = m.M
	goto bm
cp:
	id = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if id == 3 {
		goto ea
	}
	a4 = id
	goto aF
ed:
	c9 = 0
	ie = 638
	if a4 < c9 {
		aj = h
		ak = i
		al = e
		am = j
		an = c9
		ao = d
		ap = ie
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a4
	ig = m.G1
	if a4 == 1 {
		goto ee
	}
	ih = 18628
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ig + ih
	nC = m.G38
	nD = *(*int32)(unsafe.Add(a, uint32(nC)))
	nE = m.Env.PyErr_Format(m, nD, ig+37992, b+48)
	a = m.M
	aj = h
	ak = i
	al = e
	am = j
	an = c9
	ao = d
	ap = ie
	goto d
ee:
	ih = 89434
	goto ef
d9:
	nH = m.G1
	aC = m.T0[bP].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aC == 0 {
		dm = nH + 89434
		bS = 0
		dn = 1
		goto M
	}
	nI = m.G1
	a8 = m.T0[bP].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if a8 == 0 {
		dm = nI + 18628
		bS = aC
		dn = 2
		goto M
	}
	nJ = m.T0[bP].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	nK = Fn6558(m, nJ, 3)
	a = m.M
	if !(0 <= nK) {
		dF = h
		dG = o
		dH = i
		dI = j
		dJ = aC
		bb = ac
		dK = d
		dL = 638
		dM = a8
		goto K
	}
	it = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < it {
		n = ac
		k = aC
		l = a8
		goto o
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iu
	if iu != 0 {
		n = ac
		k = aC
		l = a8
		goto o
	}
	iv = o
	iw = ac
	ix = aC
	iy = a8
	goto aI
ct:
	nO = m.Env.PyObject_GetAttr(m, c, iF)
	a = m.M
	bQ = nO
	goto cu
eg:
	jh = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < jh {
		h = l
		i = k
		j = n
		D = bK
		goto N
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ji
	if ji != 0 {
		h = l
		i = k
		j = n
		D = bK
		goto N
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	h = l
	i = k
	j = n
	D = bK
	goto N
cv:
	dc = 639
	P = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if P == 0 {
		aj = l
		ak = k
		al = bQ
		am = n
		an = 0
		ao = d
		ap = dc
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = bQ
	nP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	nQ = m.G21
	if nP != nQ {
		goto eh
	}
	iI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iI {
		ad = k
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = iI + 1
	ad = k
bn:
	E = m.Env.PyNumber_Add(m, P, ad)
	a = m.M
	if E != 0 {
		goto ei
	}
	dy = l
	dz = P
	dA = k
	ba = ad
	dB = n
	dC = 0
	dD = d
	dE = dc
	goto ah
bo:
	i5 = i3
	i6 = 639
	i7 = i4
	goto cw
eh:
	iJ = m.Env.PySequence_Tuple(m, k)
	a = m.M
	if iJ != 0 {
		ad = iJ
		goto bn
	}
	i3 = P
	i4 = 0
	goto bo
ei:
	iK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iK {
		goto bp
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = iL
	if iL != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bp:
	iM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iM {
		goto bq
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iN
	if iN != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bq:
	nR = m.G5
	if l == nR {
		nS = m.G1
		nT = m.G13
		nU = *(*int32)(unsafe.Add(a, uint32(nT)))
		m.Env.PyErr_SetString(m, nU, nS+48097)
		a = m.M
		nV = m.G5
		iO = 0
		jc = nV
		jd = iO
		je = E
		jf = 639
		jg = iO
		goto cy
	}
	nW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	nX = m.G9
	if nW != nX {
		goto ej
	}
	iP = m.Env.PyDict_Copy(m, l)
	a = m.M
	if iP != 0 {
		ae = iP
		goto br
	}
	iR = 0
ek:
	i8 = 0
	i9 = E
	ja = 639
	jb = iR
	goto cx
br:
	nZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(nZ)+64))
	if iS == 0 {
		goto el
	}
	n0 = m.G1
	n1 = m.Env.Py_EnterRecursiveCall(m, n0+9520)
	a = m.M
	if n1 != 0 {
		goto j
	}
	iT = m.T0[iS].(func(*base.Module, int32, int32, int32) int32)(m, n, E, ae)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if iT != 0 {
		af = iT
		goto bs
	}
	n2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n2 != 0 {
		goto j
	}
	n3 = m.G1
	n4 = m.G16
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	m.Env.PyErr_SetString(m, n5, n3+36487)
	a = m.M
	goto j
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dd
	nY = m.G9
	iQ = Fn6326(m, nY, b+116, -2147483647, dd)
	a = m.M
	if iQ != 0 {
		ae = iQ
		goto br
	}
	iR = dd
	goto ek
bs:
	iV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iV {
		goto bt
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iW
	if iW != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bt:
	iX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iX {
		goto bu
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iY
	if iY != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bu:
	n6 = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[102])))
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(n7)+76))
	if i0 == 0 {
		goto em
	}
	n8 = m.T0[i0].(func(*base.Module, int32, int32, int32) int32)(m, c, iZ, af)
	a = m.M
	i1 = n8
en:
	i2 = 0
	if i2 <= i1 {
		goto eg
	}
	i3 = af
	i4 = i2
	goto bo
el:
	iU = m.Env.PyObject_Call(m, n, E, ae)
	a = m.M
	if iU == 0 {
		goto j
	}
	af = iU
	goto bs
em:
	n9 = m.Env.PyObject_SetAttr(m, c, iZ, af)
	a = m.M
	i1 = n9
	goto en
cl:
	od = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[102])))
	oe = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(oe)+72))
	if jk == 0 {
		goto eo
	}
	of = m.T0[jk].(func(*base.Module, int32, int32) int32)(m, c, jj)
	a = m.M
	ag = of
ep:
	if ag != 0 {
		goto cf
	}
	de = F
	df = G
	dg = I
	dh = H
	di = 641
	goto ag
eo:
	og = m.Env.PyObject_GetAttr(m, c, jj)
	a = m.M
	ag = og
	goto ep
cg:
	dj = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(I)+12))
	jm = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < jm {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = jm + 1
eq:
	jn = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < jn {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = jn + 1
er:
	jo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jo {
		goto bv
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jp
	if jp != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bv:
	bR = dk
	aD = dj
	jq = b + 112
	jr = 2
	goto ch
ck:
	ok = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[102])))
	ol = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jD = *(*int32)(unsafe.Add(a, uint32(ol)+76))
	if jD == 0 {
		goto es
	}
	om = m.T0[jD].(func(*base.Module, int32, int32, int32) int32)(m, c, jC, ai)
	a = m.M
	jE = om
et:
	jF = 0
	if jF <= jE {
		goto eu
	}
	jV = F
	jW = G
	jX = H
	jY = jF
	jZ = ai
	j0 = 641
	goto au
es:
	on = m.Env.PyObject_SetAttr(m, c, jC, ai)
	a = m.M
	jE = on
	goto et
eu:
	jG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jG {
		goto k
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = jH
	if jH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto k
}
func Fn7149(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ay, h9, b, c, ia, ib, cY, bG, ic, id, ie, ig, cZ, bH, ih, c0 int32
	var ii, ij, O, c1, ik, bI, il, az, c2, c3, im, in, io, c4, bJ, c5 int32
	var c6, c7, P, ip, c8, iq, c9, ir, is, Q, da, db, dc, bK, dd, de int32
	var df, dg, dh, bL, di, it, iu, dj, iv, iw, ix, ag, dk, iy, f, iz int32
	var aA, iA, iB, bM, iC, iD, iE, iF, iG, dl, bN, iH, dm, iI, iJ, R int32
	var bO, bl, dn, iK, bP, iL, aB, do, dp, iM, iN, iO, bQ, dq, p, iP int32
	var dr, iQ, ds, iR, iS, S, dt, du, dv, dw, dx, dy, dz, dA, dB, bR int32
	var dC, iT, iU, dD, iV, iW, iX, T, dE, dF, iY, k, iZ, aC, i0, i1 int32
	var bS, i2, i3, i4, i5, i6, dG, bT, i7, dH, i8, i9, U, dI, bU, dJ int32
	var ja, bV, jb, aD, dK, dL, jc, jd, je, dM, bW, V, jf, dN, jg, dO int32
	var jh, ji, W, bX, dP, dQ, bY, dR, dS, dT, dU, dV, dW, dX, bZ, dY int32
	var jj, jk, dZ, jl, jm, jn, n, jo, aE, jp, jq, b0, jr, js, jt, ju int32
	var jv, jw, q, aF, jx, jy, bm, b1, d0, d1, d2, d3, b2, aG, d4, d5 int32
	var jz, jA, ah, d6, d7, b3, aH, d8, d9, ea, r, jB, jC, jD, jE, jF int32
	var b4, eb, ec, bn, ed, ee, jG, jH, aI, ef, jI, jJ, jK, b5, aJ, aK int32
	var jL, jM, aL, eg, eh, aM, jN, jO, ai, ei, ej, aN, ek, el, aO, aj int32
	var jP, em, b6, jQ, en, jR, jS, s, ak, b7, jT, eo, jU, ep, jV, jW int32
	var b8, eq, jX, jY, jZ, j0, b9, er, o, es, et, j1, j2, j3, j4, eu int32
	var ev, ew, ex, ey, ca, ez, j5, j6, C, eA, j7, eB, j8, eC, j9, ka int32
	var D, eD, eE, kb, eF, cb, kc, eG, kd, ke, eH, bo, eI, eJ, al, eK int32
	var kf, kg, kh, eL, am, eM, eN, eO, eP, eQ, eR, eS, eT, cc, eU, eV int32
	var eW, t, ki, kj, kk, kl, km, cd, eX, eY, bp, eZ, kn, aP, ko, kp int32
	var ce, kq, kr, ks, kt, e0, u, ku, kv, kw, kx, ky, cf, e1, e2, bq int32
	var aQ, e3, e4, aR, e5, e6, kz, cg, br, kA, kB, kC, e7, an, kD, kE int32
	var ao, e8, e9, bs, kF, kG, ap, fa, fb, ch, fc, fd, fe, ff, fg, kH int32
	var X, kI, aS, kJ, kK, ci, kL, kM, kN, kO, fh, v, kP, kQ, kR, kS int32
	var kT, cj, fi, fj, bt, fk, fl, kU, ck, kV, aT, fm, fn, kW, kX, kY int32
	var fo, cl, fp, Y, kZ, fq, k0, fr, k1, k2, E, fs, ft, fu, fv, k3 int32
	var fw, cm, k4, fx, k5, k6, fy, bu, fz, fA, k7, cn, Z, k8, fB, co int32
	var fC, cp, fD, k9, aU, aV, aW, aa, fE, la, lb, lc, aX, fF, fG, fH int32
	var fI, fJ, fK, cq, fL, fM, aY, aZ, a0, fN, fO, fP, fQ, fR, fS, bv int32
	var fT, fU, cr, cs, ct, F, ld, le, lf, lg, cu, cv, lh, G, li, fV int32
	var lj, fW, lk, ll, H, fX, fY, lm, fZ, cw, ln, f0, lo, lp, f1, f2 int32
	var f3, f4, a1, lq, lr, I, ls, lt, cx, cy, f5, f6, f7, f8, f9, bw int32
	var ga, aq, gb, lu, ab, gc, a2, gd, ge, gf, gg, gh, gi, gj, a3, gk int32
	var gl, ar, as, gm, gn, gp, cz, cA, cB, cC, gq, w, lv, lw, lx, ly int32
	var lz, cD, gr, gs, gt, gu, lA, a4, lB, lC, cE, lD, lE, lF, lG, gv int32
	var x, lH, lI, lJ, lK, lL, cF, gw, gx, gy, gz, lM, a5, lN, lO, cG int32
	var lP, lQ, lR, gA, y, lS, lT, lU, lV, lW, cH, gB, gC, gD, lX, a6 int32
	var gE, gF, gG, lY, lZ, a7, l3, l4, l5, cI, a8, l6, l7, at, gH, gI int32
	var a9, l8, l9, ba, gJ, gK, gL, bx, bb, gM, gN, gO, gP, ma, bc, mb int32
	var au, mc, cJ, md, me, mf, mg, gQ, z, mh, mi, mj, mk, ml, cK, gR int32
	var gS, by, gT, gU, mm, cL, mn, bd, gV, gW, mo, mp, mq, gX, A, mr int32
	var gY, ms, gZ, mt, mu, J, g0, g1, g2, mv, g3, cM, mw, g4, mx, my int32
	var g5, bz, g6, g7, mz, be, mA, av, mB, cN, mC, mD, mE, mF, g8, B int32
	var mG, mH, mI, mJ, mK, cO, g9, ha, bA, hb, hc, mL, cP, mM, bf, hd int32
	var he, mN, mO, mP, hf, cQ, cR, mQ, mR, K, mS, hg, mT, hh, mU, mV int32
	var L, hi, hj, mW, hk, cS, mX, hl, mY, mZ, hm, bB, hn, ho, ac, m0 int32
	var hp, m1, hq, m2, m3, N, hr, hs, ht, hu, m4, hv, cT, m5, hw, m6 int32
	var m7, hx, hy, hz, hA, cU, aw, hB, m8, m9, na, hC, ax, hD, hE, hF int32
	var hG, hH, hI, hJ, hK, cV, hL, hM, cW, bC, hN, hO, hP, hQ, nb, bg int32
	var bh, hR, l, cX, hS, ad, ae, af, d, e, hT, g, h, i, j, bD int32
	var hU, hV, bi, hW, bj, bk, bE, hX, hY, hZ, h0, bF, h1, h2, h3, h4 int32
	var h5, h6, nc, h7, nd, h8 int32
	ay = 0
	h9 = m.G0
	b = h9 - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ia {
	case 0:
		goto bk
	case 1:
		goto bl
	case 2:
		goto bm
	case 3:
		goto bn
	default:
		h8 = ay
	}
bo:
	m.G0 = b + 32
	return h8
k:
	nd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h8 = nd
	goto bo
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6947(m, l0)
	a = m.M
	goto k
S:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bE == 0 {
		goto A
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hX {
		goto A
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hY
	if hY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
A:
	if bi == 0 {
		goto B
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hZ {
		goto B
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = h0
	if h0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
B:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bF == 0 {
		goto C
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < h1 {
		goto C
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = h2
	if h2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
C:
	if bj == 0 {
		goto D
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < h3 {
		goto D
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = h4
	if h4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
D:
	if bk == 0 {
		goto E
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < h5 {
		goto E
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = h6
	if h6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
E:
	nc = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if nc == 0 {
		goto l
	}
	Fn7141(m, 0)
	a = m.M
	h7 = m.G1
	Fn6933(m, h7+55317, hW, h7+944)
	a = m.M
	goto l
b:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bD == 0 {
		goto F
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hU {
		goto F
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hV
	if hV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
F:
	bi = g
	hW = h
	bj = i
	bk = j
	goto S
a:
	hT = 0
	g = hT
	h = d
	i = e
	j = hT
	goto b
f:
	bi = ad
	hW = ae
	bj = 0
	bk = af
	goto S
G:
	hS = 0
	ad = hS
	ae = cX
	af = hS
	goto f
c:
	d = l
	e = 0
	goto a
h:
	hR = 0
	g = bg
	h = bh
	i = hR
	j = hR
	goto b
T:
	d = 77
	e = 0
	goto a
d:
	hP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < hQ {
		goto l
	}
	nb = m.G5
	*(*int32)(unsafe.Add(a, uint32(nb))) = hQ + 1
	goto l
bp:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bC == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	hN = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hN {
		goto H
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hO
	if hO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto k
I:
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
	goto d
m:
	ma = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[120])))
	mb = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bc != mb {
		goto bq
	}
	mc = m.G5
	if au != mc {
		goto n
	}
J:
	gU = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[121])))
	cL = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[122])))
	mn = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, mm, cL, mn)
	a = m.M
	if bd == 0 {
		goto br
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gV {
		A = bd
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = gV + 1
	A = bd
U:
	mr = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[123])))
	ms = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(ms)+72))
	if gZ == 0 {
		goto bs
	}
	mt = m.T0[gZ].(func(*base.Module, int32, int32) int32)(m, A, gY)
	a = m.M
	J = mt
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	g0 = 77
	if J == 0 {
		bg = A
		bh = g0
		goto h
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < g1 {
		goto V
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = g2
	if g2 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
V:
	mv = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[124])))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mw = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(mw)+76))
	if g4 == 0 {
		goto bu
	}
	mx = m.T0[g4].(func(*base.Module, int32, int32, int32) int32)(m, cM, g3, J)
	a = m.M
	g5 = mx
bv:
	bz = 0
	if g5 < bz {
		g = bz
		h = g0
		i = bz
		j = bz
		goto b
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < g6 {
		goto g
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = g7
	if g7 == 0 {
		cU = J
		goto K
	}
g:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hB = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hB {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = hB + 1
bw:
	m8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = m8
	m9 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	hC = 0
	ax = m.Env.PyObject_VectorcallMethod(m, na, b+8, int32(-2147483646), hC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ax
	hD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hD {
		goto W
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hE
	if hE != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
W:
	hF = 82
	if ax == 0 {
		d = hF
		e = hC
		goto a
	}
	hG = Fn7139(m, l0, ax, b+28)
	a = m.M
	hH = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hH {
		goto X
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hI
	if hI != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
X:
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hJ
	if hG == 1 {
		goto bp
	}
	hK = 0
	if hG != 0 {
		g = hK
		h = hF
		i = hJ
		j = hK
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hL = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < hL {
		goto d
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = hM
	if hM != 0 {
		goto d
	}
	cW = cV
	goto I
e:
	gO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gO {
		goto m
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gP
	if gP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto m
Y:
	if gu == 0 {
		goto e
	}
	lA = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[120])))
	lB = m.G5
	if a4 != lB {
		goto bx
	}
	lC = m.G5
	if f == lC {
		goto e
	}
L:
	gv = 71
	x = m.Env.PyObject_RichCompare(m, f, a4, int32(3))
	a = m.M
	if x == 0 {
		bg = f
		bh = gv
		goto h
	}
	lH = m.G11
	if x == lH {
		goto Z
	}
	lI = m.G12
	if x == lI {
		goto Z
	}
	lJ = m.G5
	if x != lJ {
		goto by
	}
Z:
	lK = m.G11
	cF = base.B2i32(x == lK)
bz:
	gw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gw {
		goto aa
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gx
	if gx != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aa:
	gy = 0
	if gy <= cF {
		gz = cF
		goto ab
	}
	g = f
	h = gv
	i = gy
	j = 0
	goto b
o:
	gq = 71
	w = m.Env.PyObject_RichCompare(m, f, aA, int32(3))
	a = m.M
	if w == 0 {
		bg = f
		bh = gq
		goto h
	}
	lv = m.G11
	if w == lv {
		goto ac
	}
	lw = m.G12
	if w == lw {
		goto ac
	}
	lx = m.G5
	if w != lx {
		goto bA
	}
ac:
	ly = m.G11
	cD = base.B2i32(w == ly)
bB:
	gr = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gr {
		goto ad
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gs
	if gs != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ad:
	gt = 0
	if gt <= cD {
		gu = cD
		goto Y
	}
	g = f
	h = gq
	i = gt
	j = 0
	goto b
M:
	F = 0
	Fn6901(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	Fn6901(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	ld = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn6901(m, ld)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	le = m.G54
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = Fn7150(m, l1, lf)
	a = m.M
	if lg != 0 {
		goto bC
	}
	ar = 92
	as = F
i:
	gm = ar
	gn = as
	gp = 0
bD:
	cz = 0
	cA = gm
	cB = gn
	cC = gp
ae:
	Fn7151(m, l1, cs, cr, ct)
	a = m.M
	g = cz
	h = cA
	i = cB
	j = cC
	goto b
bE:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aW
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aV
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bv == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fT = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fT {
		goto N
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fU
	if fU != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto k
af:
	if aZ == 0 {
		goto O
	}
	fN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fN {
		goto O
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fO
	if fO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
O:
	if aY == 0 {
		goto P
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fP {
		goto P
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fQ
	if fQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
P:
	if a0 == 0 {
		goto d
	}
	fR = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fR {
		goto d
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fS
	if fS == 0 {
		cW = a0
		goto I
	}
	goto d
ag:
	ip = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[126])))
	iq = *(*int32)(unsafe.Add(a, uint32(P)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(iq)+72))
	if c9 == 0 {
		goto bF
	}
	ir = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, P, c8)
	a = m.M
	Q = ir
bG:
	da = 69
	if Q == 0 {
		l = da
		goto c
	}
	db = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < db {
		goto ah
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dc
	if dc != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ah:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bK
	dd = Fn7138(m, O, Q)
	a = m.M
	if bK <= dd {
		goto bH
	}
	g = Q
	h = da
	i = bK
	j = 0
	goto b
bn:
	if l2 != 0 {
		goto d
	}
	d = 102
	e = 0
	goto a
bm:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	if l2 != 0 {
		aY = c5
		aZ = c6
		a0 = c7
		goto af
	}
	cr = c5
	cs = c6
	ct = c7
	goto M
bl:
	if l2 != 0 {
		goto d
	}
	d = 82
	e = 0
	goto a
bk:
	ib = m.G5
	if l2 == ib {
		goto bI
	}
	cY = 65
	bG = 0
	if l2 == bG {
		d = cY
		e = bG
		goto a
	}
	ic = m.G1
	id = m.G13
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	m.Env.PyErr_SetString(m, ie, ic+48817)
	a = m.M
	d = cY
	e = bG
	goto a
bI:
	ig = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[124])))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ih = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(ih)+72))
	if c0 == 0 {
		goto bJ
	}
	ii = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, bH, cZ)
	a = m.M
	O = ii
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	if O != 0 {
		goto bL
	}
	cX = 69
	goto G
bJ:
	ij = m.Env.PyObject_GetAttr(m, bH, cZ)
	a = m.M
	O = ij
	goto bK
bL:
	c1 = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[121])))
	bI = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[122])))
	il = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, ik, bI, il)
	a = m.M
	if az == 0 {
		goto bM
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c2 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = c2 + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az
	P = az
	goto ag
bM:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto ai
	}
	im = m.G15
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = m.Env.PyErr_GivenExceptionMatches(m, c3, in)
	a = m.M
	if io != 0 {
		goto bO
	}
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c4
	d = 69
	e = c4
	goto a
ai:
	bJ = Fn6936(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bJ
	if bJ != 0 {
		P = bJ
		goto ag
	}
	d = 69
	e = 0
	goto a
bO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
bF:
	is = m.Env.PyObject_GetAttr(m, P, c8)
	a = m.M
	Q = is
	goto bG
bH:
	de = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < de {
		goto aj
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = df
	if df != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	dg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dg {
		goto ak
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dh
	if dh != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ak:
	if dd == 0 {
		goto bP
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	di = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	it = m.G9
	iu = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[127])))
	if di == it {
		goto bQ
	}
	iv = m.G22
	if di != iv {
		goto bR
	}
bQ:
	iw = Fn7133(m, bL, dj)
	a = m.M
	ag = iw
bS:
	if ag != 0 {
		goto bT
	}
	d = 70
	e = 0
	goto a
bP:
	iG = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[124])))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iH = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(iH)+72))
	if dm == 0 {
		goto bU
	}
	iI = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, bN, dl)
	a = m.M
	R = iI
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	bO = 83
	bl = 0
	if R == bl {
		d = bO
		e = bl
		goto a
	}
	dn = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[121])))
	bP = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[122])))
	iL = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, iK, bP, iL)
	a = m.M
	if aB == 0 {
		goto bW
	}
	do = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < do {
		p = aB
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = do + 1
	p = aB
al:
	iP = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[128])))
	iQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(iQ)+72))
	if ds == 0 {
		goto bX
	}
	iR = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, p, dr)
	a = m.M
	S = iR
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S
	if S != 0 {
		goto bZ
	}
	ad = p
	ae = 83
	af = 0
	goto f
bR:
	ix = m.Env.PyObject_GetItem(m, bL, dj)
	a = m.M
	ag = ix
	goto bS
bT:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ag
	dk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dk {
		f = ag
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dk + 1
	iy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = iy
b0:
	iz = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[129])))
	iA = m.G5
	if aA != iA {
		goto b1
	}
	iB = m.G5
	if f != iB {
		goto o
	}
	goto e
b1:
	bM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iC = m.G27
	if bM == iC {
		goto o
	}
	iD = m.G26
	if bM != iD {
		goto b2
	}
	if f == aA {
		goto e
	}
	goto o
b2:
	iE = m.G10
	if bM != iE {
		goto o
	}
	if f == aA {
		goto e
	}
	iF = m.Env.PyUnicode_Equal(m, f, aA)
	a = m.M
	gu = base.B2i32(iF == 0)
	goto Y
bU:
	iJ = m.Env.PyObject_GetAttr(m, bN, dl)
	a = m.M
	R = iJ
	goto bV
bW:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto b3
	}
	iM = m.G15
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = m.Env.PyErr_GivenExceptionMatches(m, dp, iN)
	a = m.M
	if iO == 0 {
		d = bO
		e = bl
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	bQ = 0
	dq = Fn6936(m, bP)
	a = m.M
	if dq == bQ {
		g = bQ
		h = bO
		i = bl
		j = bQ
		goto b
	}
	p = dq
	goto al
bX:
	iS = m.Env.PyObject_GetAttr(m, p, dr)
	a = m.M
	S = iS
	goto bY
bZ:
	dt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dt {
		goto am
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = du
	if du != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
am:
	dv = 0
	dw = Fn7138(m, R, S)
	a = m.M
	if !(dv <= dw) {
		d = 83
		e = dv
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dx {
		goto an
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dy
	if dy != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	dz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dz {
		goto ao
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dA
	if dA != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ao:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dB
	if dw == dB {
		goto b4
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	iT = m.G9
	iU = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[127])))
	if dC == iT {
		goto b5
	}
	iV = m.G22
	if dC != iV {
		goto b6
	}
b5:
	iW = Fn7133(m, bR, dD)
	a = m.M
	T = iW
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = T
	dE = 0
	if T != 0 {
		goto b8
	}
	ad = dE
	ae = 84
	af = 0
	goto f
ap:
	kI = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[120])))
	kJ = m.G5
	if aS != kJ {
		goto b9
	}
	kK = m.G5
	if X != kK {
		goto p
	}
Q:
	fl = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[121])))
	ck = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[122])))
	kV = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, kU, ck, kV)
	a = m.M
	if aT == 0 {
		goto ca
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fm {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = fm + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aT
	Y = aT
cc:
	kZ = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[123])))
	k0 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(k0)+72))
	if fr == 0 {
		goto cd
	}
	k1 = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, Y, fq)
	a = m.M
	E = k1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	fs = 90
	if E == 0 {
		l = fs
		goto c
	}
	ft = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ft {
		goto aq
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fu
	if fu != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aq:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fv
	k3 = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[124])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k4 = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(k4)+76))
	if fx == fv {
		goto cf
	}
	k5 = m.T0[fx].(func(*base.Module, int32, int32, int32) int32)(m, cm, fw, E)
	a = m.M
	fy = k5
cg:
	bu = 0
	if fy < bu {
		g = bu
		h = fs
		i = bu
		j = bu
		goto b
	}
	fz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fz {
		goto ar
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fA
	if fA != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
ch:
	k7 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cn = k7
ci:
	Z = *(*int32)(unsafe.Add(a, uint32(cn)))
	if Z == 0 {
		goto cj
	}
	k8 = m.G5
	if Z != k8 {
		goto ck
	}
cj:
	fB = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	if fB != 0 {
		cn = fB
		goto ci
	}
	co = 0
	aU = co
	aV = co
	aW = co
cl:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	fE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fE {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = fE + 1
cm:
	la = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = la
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	aX = m.Env.PyObject_VectorcallMethod(m, lc, b+8, int32(-2147483646), int32(0))
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fF {
		goto as
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fG
	if fG != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
as:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fH
	if aX == fH {
		cr = aU
		cs = aV
		ct = aW
		goto M
	}
	fI = Fn7139(m, l0, aX, b+28)
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fJ {
		goto at
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fK
	if fK != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if fI == 1 {
		goto bE
	}
	if fI != 0 {
		cr = aU
		cs = aV
		ct = aW
		goto M
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fL = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < fL {
		goto au
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = fM
	if fM != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aY = aU
	aZ = aV
	a0 = aW
	goto af
q:
	ff = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ff {
		goto av
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fg
	if fg != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	kH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = kH
	goto ap
aw:
	if eZ == 0 {
		goto q
	}
	kn = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[120])))
	ko = m.G5
	if aP != ko {
		goto cn
	}
	kp = m.G5
	if k != kp {
		goto r
	}
	aQ = 0
s:
	e3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e3 {
		goto ax
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e4
	if e4 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ax:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aR
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aQ == aR {
		X = e5
		goto ap
	}
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e6
	kz = m.G1
	cg = 87
	br = m.Env.PyObject_Repr(m, e5)
	a = m.M
	if br == e6 {
		d = cg
		e = aR
		goto a
	}
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[130])))
	kB = *(*int32)(unsafe.Add(a, uint32(br)+4))
	kC = m.G10
	if kB == kC {
		an = br
		goto co
	}
	e7 = Fn7140(m, br, kA)
	a = m.M
	if e7 == 0 {
		d = cg
		e = aR
		goto a
	}
	an = e7
co:
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[131])))
	ao = m.Env.PyUnicode_Concat(m, kE, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ao
	if ao != 0 {
		goto cp
	}
	g = an
	h = cg
	i = aR
	j = 0
	goto b
t:
	eW = 85
	t = m.Env.PyObject_RichCompare(m, k, aC, int32(3))
	a = m.M
	if t == 0 {
		l = eW
		goto c
	}
	ki = m.G11
	if t == ki {
		goto ay
	}
	kj = m.G12
	if t == kj {
		goto ay
	}
	kk = m.G5
	if t != kk {
		goto cq
	}
ay:
	kl = m.G11
	cd = base.B2i32(t == kl)
cr:
	eX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eX {
		goto az
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eY
	if eY != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
az:
	bp = 0
	if cd < bp {
		g = bp
		h = eW
		i = bp
		j = bp
		goto b
	}
	eZ = cd
	goto aw
b4:
	i6 = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[124])))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i7 = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if dH == 0 {
		goto cs
	}
	i8 = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, bT, dG)
	a = m.M
	U = i8
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	dI = 96
	bU = 0
	if U == bU {
		d = dI
		e = bU
		goto a
	}
	dJ = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[121])))
	bV = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[122])))
	jb = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, ja, bV, jb)
	a = m.M
	if aD == 0 {
		goto cu
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dK {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dK + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aD
	V = aD
cw:
	jf = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[132])))
	jg = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(jg)+72))
	if dO == 0 {
		goto cx
	}
	jh = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, V, dN)
	a = m.M
	W = jh
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	bX = 0
	if W == bX {
		g = bX
		h = dI
		i = bU
		j = bX
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dP {
		goto aA
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dQ
	if dQ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aA:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bY
	dR = Fn7138(m, U, W)
	a = m.M
	if bY <= dR {
		goto cz
	}
	dS = bY
cA:
	ad = dS
	ae = 96
	af = 0
	goto f
b6:
	iX = m.Env.PyObject_GetItem(m, bR, dD)
	a = m.M
	T = iX
	goto b7
b8:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	dF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dF {
		k = T
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = dF + 1
	iY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = iY
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	iZ = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[133])))
	i0 = m.G5
	if aC != i0 {
		goto cC
	}
	i1 = m.G5
	if k != i1 {
		goto t
	}
	goto q
cC:
	bS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	i2 = m.G27
	if bS == i2 {
		goto t
	}
	i3 = m.G26
	if bS != i3 {
		goto cD
	}
	if k == aC {
		goto q
	}
	goto t
cD:
	i4 = m.G10
	if bS != i4 {
		goto t
	}
	if k == aC {
		goto q
	}
	i5 = m.Env.PyUnicode_Equal(m, k, aC)
	a = m.M
	eZ = base.B2i32(i5 == 0)
	goto aw
cs:
	i9 = m.Env.PyObject_GetAttr(m, bT, dG)
	a = m.M
	U = i9
	goto ct
cz:
	dT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dT {
		goto aB
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dU
	if dU != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	dV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dV {
		goto aC
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dW
	if dW != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aC:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dX
	if dR == dX {
		goto cE
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	jj = m.G9
	jk = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[127])))
	if dY == jj {
		goto cF
	}
	jl = m.G22
	if dY != jl {
		goto cG
	}
cF:
	jm = Fn7133(m, bZ, dZ)
	a = m.M
	n = jm
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if n != 0 {
		goto cI
	}
	d = 97
	e = 0
	goto a
cu:
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL == 0 {
		goto aD
	}
	jc = m.G15
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = m.Env.PyErr_GivenExceptionMatches(m, dL, jd)
	a = m.M
	if je != 0 {
		goto cJ
	}
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dM
	dS = dM
	goto cA
aD:
	bW = Fn6936(m, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bW
	if bW != 0 {
		V = bW
		goto cw
	}
	cX = 96
	goto G
cJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
cx:
	ji = m.Env.PyObject_GetAttr(m, V, dN)
	a = m.M
	W = ji
	goto cy
u:
	jP = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[134])))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jQ = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	en = *(*int32)(unsafe.Add(a, uint32(jQ)+72))
	if en == 0 {
		goto cK
	}
	jR = m.T0[en].(func(*base.Module, int32, int32) int32)(m, b6, em)
	a = m.M
	s = jR
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	ak = 100
	b7 = 0
	if s == b7 {
		d = ak
		e = b7
		goto a
	}
	jT = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[135])))
	jU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(jU)+64))
	if ep == 0 {
		goto cM
	}
	jV = m.G1
	jW = m.Env.Py_EnterRecursiveCall(m, jV+9520)
	a = m.M
	if jW != 0 {
		d = ak
		e = b7
		goto a
	}
	b8 = 0
	eq = m.T0[ep].(func(*base.Module, int32, int32, int32) int32)(m, s, eo, b8)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eq != 0 {
		o = eq
		goto aE
	}
	jX = m.Env.PyErr_Occurred(m)
	a = m.M
	if jX != 0 {
		d = ak
		e = b8
		goto a
	}
	jY = m.G1
	jZ = m.G16
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	m.Env.PyErr_SetString(m, j0, jY+36487)
	a = m.M
	d = ak
	e = b8
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj
	d = aO
	e = aj
	goto a
aF:
	if ed == 0 {
		goto u
	}
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ee
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aI = m.Env.PyObject_Repr(m, jH)
	a = m.M
	if aI != 0 {
		goto cN
	}
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ef
	ad = ee
	ae = 99
	af = ef
	goto f
v:
	ea = 98
	r = m.Env.PyObject_RichCompare(m, n, aE, int32(3))
	a = m.M
	if r == 0 {
		l = ea
		goto c
	}
	jB = m.G11
	if r == jB {
		goto aG
	}
	jC = m.G12
	if r == jC {
		goto aG
	}
	jD = m.G5
	if r != jD {
		goto cO
	}
aG:
	jE = m.G11
	b4 = base.B2i32(r == jE)
cP:
	eb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eb {
		goto aH
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ec
	if ec != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aH:
	bn = 0
	if b4 < bn {
		g = bn
		h = ea
		i = bn
		j = bn
		goto b
	}
	ed = b4
	goto aF
cE:
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[136])))
	q = Fn6925(m, jw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	aF = 104
	if q == 0 {
		l = aF
		goto c
	}
	jx = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jy = m.G28
	if jx == jy {
		goto cQ
	}
	b2 = 0
	aG = q
	d4 = b + 12
	d5 = -2147483647
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b2
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jA
	ah = Fn6937(m, aG, d4, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ah
	Fn6901(m, b2)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d6 {
		goto aI
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d7
	if d7 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aI:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b3
	if ah == b3 {
		d = aF
		e = b3
		goto a
	}
	aH = 0
	Fn6970(m, ah, aH, aH)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d8 {
		aO = aF
		aj = aH
		goto j
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = d9
	if d9 != 0 {
		aO = aF
		aj = aH
		goto j
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	d = aF
	e = aH
	goto a
cG:
	jn = m.Env.PyObject_GetItem(m, bZ, dZ)
	a = m.M
	n = jn
	goto cH
cI:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	jo = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[138])))
	jp = m.G5
	if aE != jp {
		goto cS
	}
	jq = m.G5
	if n != jq {
		goto v
	}
	goto u
cS:
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jr = m.G27
	if b0 == jr {
		goto v
	}
	js = m.G26
	if b0 != js {
		goto cT
	}
	if n == aE {
		goto u
	}
	goto v
cT:
	jt = m.G10
	if b0 != jt {
		goto v
	}
	if n == aE {
		goto u
	}
	ju = m.Env.PyUnicode_Equal(m, n, aE)
	a = m.M
	ed = base.B2i32(ju == 0)
	goto aF
cQ:
	bm = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < d0 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = d0 + 1
cU:
	d1 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < d1 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = d1 + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bm
	d2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d2 {
		goto aJ
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d3
	if d3 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aJ:
	b2 = b1
	aG = bm
	d4 = b + 8
	d5 = 2
	goto cR
cO:
	jF = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	b4 = jF
	goto cP
cN:
	jI = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[130])))
	jJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	jK = m.G10
	if jJ != jK {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aI
	aJ = aI
cX:
	aK = 99
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[139])))
	aL = m.Env.PyUnicode_Concat(m, jM, aJ)
	a = m.M
	if aL == 0 {
		l = aK
		goto c
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eg {
		goto aK
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eh
	if eh != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aK:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aL
	jN = m.G6
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	ai = Fn6937(m, jO, b+12, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	Fn6901(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aM
	ei = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ei {
		goto aL
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ej
	if ej != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aL:
	if ai == 0 {
		d = aK
		e = aM
		goto a
	}
	aN = 0
	Fn6970(m, ai, aN, aN)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ek {
		aO = aK
		aj = aN
		goto j
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = el
	if el != 0 {
		aO = aK
		aj = aN
		goto j
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	aO = aK
	aj = aN
	goto j
cW:
	b5 = Fn7140(m, aI, jI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b5
	if b5 != 0 {
		aJ = b5
		goto cX
	}
	cX = 99
	goto G
cK:
	jS = m.Env.PyObject_GetAttr(m, b6, em)
	a = m.M
	s = jS
	goto cL
aE:
	es = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < es {
		goto aM
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = et
	if et != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	j1 = m.G11
	if o == j1 {
		goto aN
	}
	j2 = m.G12
	if o == j2 {
		goto aN
	}
	j3 = m.G5
	if o != j3 {
		goto cY
	}
aN:
	j4 = m.G11
	ew = base.B2i32(o == j4)
cZ:
	ex = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ex {
		goto aO
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ey
	if ey != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aO:
	if ew != 0 {
		goto w
	}
	ca = 101
	ez = 0
	j5 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[122])))
	C = Fn6925(m, j6)
	a = m.M
	if C != 0 {
		goto c0
	}
	eA = 0
	g = eA
	h = ca
	i = eA
	j = ez
	goto b
cM:
	b9 = 0
	er = m.Env.PyObject_Call(m, s, eo, b9)
	a = m.M
	if er == b9 {
		d = ak
		e = b9
		goto a
	}
	o = er
	goto aE
cY:
	eu = 0
	ev = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if eu <= ev {
		ew = ev
		goto cZ
	}
	g = 0
	h = ak
	i = o
	j = eu
	goto b
w:
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eK {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = eK + 1
c1:
	kf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = kf
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	eL = 0
	am = m.Env.PyObject_VectorcallMethod(m, kh, b+8, int32(-2147483646), eL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = am
	eM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eM {
		goto aP
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eN
	if eN != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aP:
	eO = 102
	if am == 0 {
		d = eO
		e = eL
		goto a
	}
	eP = Fn7139(m, l0, am, b+28)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eQ {
		goto aQ
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eR
	if eR != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aQ:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eS
	if eP == 1 {
		goto c2
	}
	eT = 0
	if eP != 0 {
		g = eT
		h = eO
		i = eS
		j = eT
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eU = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < eU {
		goto d
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = eV
	if eV == 0 {
		cW = cc
		goto I
	}
	goto d
c0:
	j7 = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[123])))
	j8 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(j8)+72))
	if eC == 0 {
		goto c3
	}
	j9 = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, C, eB)
	a = m.M
	D = j9
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	if D != 0 {
		goto c5
	}
	g = 0
	h = ca
	i = C
	j = ez
	goto b
c3:
	ka = m.Env.PyObject_GetAttr(m, C, eB)
	a = m.M
	D = ka
	goto c4
c5:
	eD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eD {
		goto aR
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eE
	if eE != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aR:
	kb = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[124])))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kc = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(kc)+76))
	if eG == 0 {
		goto c6
	}
	kd = m.T0[eG].(func(*base.Module, int32, int32, int32) int32)(m, cb, eF, D)
	a = m.M
	eH = kd
c7:
	bo = 0
	if eH < bo {
		g = bo
		h = ca
		i = bo
		j = bo
		goto b
	}
	eI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eI {
		goto w
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eJ
	if eJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto w
c6:
	ke = m.Env.PyObject_SetAttr(m, cb, eF, D)
	a = m.M
	eH = ke
	goto c7
c2:
	Fn6958(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto k
cq:
	km = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	cd = km
	goto cr
r:
	e0 = 85
	u = m.Env.PyObject_RichCompare(m, k, aP, int32(3))
	a = m.M
	if u == 0 {
		l = e0
		goto c
	}
	ku = m.G11
	if u == ku {
		goto aS
	}
	kv = m.G12
	if u == kv {
		goto aS
	}
	kw = m.G5
	if u != kw {
		goto c8
	}
aS:
	kx = m.G11
	cf = base.B2i32(u == kx)
c9:
	e1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e1 {
		goto aT
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e2
	if e2 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aT:
	bq = 0
	if cf < bq {
		g = bq
		h = e0
		i = bq
		j = bq
		goto b
	}
	aQ = cf
	goto s
cn:
	ce = *(*int32)(unsafe.Add(a, uint32(k)+4))
	kq = m.G27
	if ce == kq {
		goto r
	}
	kr = m.G26
	if ce != kr {
		goto da
	}
	if k != aP {
		goto r
	}
	aQ = 0
	goto s
da:
	ks = m.G10
	if ce != ks {
		goto r
	}
	if k == aP {
		aQ = 0
		goto s
	}
	kt = m.Env.PyUnicode_Equal(m, k, aP)
	a = m.M
	aQ = base.B2i32(kt == 0)
	goto s
c8:
	ky = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	cf = ky
	goto c9
cp:
	e8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e8 {
		goto aU
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = e9
	if e9 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aU:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	kF = m.G6
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	ap = Fn6937(m, kG, b+12, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ap
	Fn6901(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bs
	fa = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fa {
		goto aV
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fb
	if fb != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if ap == 0 {
		d = 86
		e = bs
		goto a
	}
	ch = 0
	Fn6970(m, ap, ch, ch)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fc {
		goto aW
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fd
	if fd != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aW:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fe
	ad = ch
	ae = 86
	af = fe
	goto f
aX:
	if fk == 0 {
		goto ch
	}
	goto Q
p:
	fh = 89
	v = m.Env.PyObject_RichCompare(m, X, aS, int32(2))
	a = m.M
	if v == 0 {
		l = fh
		goto c
	}
	kP = m.G11
	if v == kP {
		goto aY
	}
	kQ = m.G12
	if v == kQ {
		goto aY
	}
	kR = m.G5
	if v != kR {
		goto db
	}
aY:
	kS = m.G11
	cj = base.B2i32(v == kS)
dc:
	fi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fi {
		goto aZ
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fj
	if fj != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aZ:
	bt = 0
	if cj < bt {
		g = bt
		h = fh
		i = bt
		j = bt
		goto b
	}
	fk = cj
	goto aX
b9:
	ci = *(*int32)(unsafe.Add(a, uint32(X)+4))
	kL = m.G27
	if ci == kL {
		goto p
	}
	kM = m.G26
	if ci != kM {
		goto dd
	}
	if X == aS {
		goto Q
	}
	goto p
dd:
	kN = m.G10
	if ci != kN {
		goto p
	}
	if X == aS {
		goto Q
	}
	kO = m.Env.PyUnicode_Equal(m, X, aS)
	a = m.M
	fk = base.B2i32(kO != 0)
	goto aX
db:
	kT = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	cj = kT
	goto dc
ca:
	fn = m.Env.PyErr_Occurred(m)
	a = m.M
	if fn == 0 {
		goto a0
	}
	kW = m.G15
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	kY = m.Env.PyErr_GivenExceptionMatches(m, fn, kX)
	a = m.M
	if kY != 0 {
		goto de
	}
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fo
	fp = fo
df:
	ad = fp
	ae = 90
	af = 0
	goto f
a0:
	cl = Fn6936(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cl
	if cl != 0 {
		Y = cl
		goto cc
	}
	fp = dE
	goto df
de:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a0
cd:
	k2 = m.Env.PyObject_GetAttr(m, Y, fq)
	a = m.M
	E = k2
	goto ce
cf:
	k6 = m.Env.PyObject_SetAttr(m, cm, fw, E)
	a = m.M
	fy = k6
	goto cg
ck:
	fC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fC {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = fC + 1
dg:
	cp = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < fD {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = fD + 1
dh:
	k9 = m.Env.PyException_GetTraceback(m, Z)
	a = m.M
	aU = Z
	aV = cp
	aW = k9
	goto cl
bC:
	cu = m.G1
	Fn6933(m, cu+55143, 92, cu+944)
	a = m.M
	Fn7147(m, l1, b+20, b+24, b+16)
	a = m.M
	cv = 94
	lh = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[122])))
	G = Fn6925(m, lh)
	a = m.M
	if G == 0 {
		ar = cv
		as = F
		goto i
	}
	li = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[123])))
	lj = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(lj)+72))
	if fW == 0 {
		goto di
	}
	lk = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, G, fV)
	a = m.M
	H = lk
dj:
	if H != 0 {
		goto dk
	}
	cz = G
	cA = cv
	cB = F
	cC = 0
	goto ae
di:
	ll = m.Env.PyObject_GetAttr(m, G, fV)
	a = m.M
	H = ll
	goto dj
dk:
	fX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fX {
		goto a1
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fY
	if fY != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a1:
	lm = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[124])))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ln = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(ln)+76))
	if f0 == 0 {
		goto dl
	}
	lo = m.T0[f0].(func(*base.Module, int32, int32, int32) int32)(m, cw, fZ, H)
	a = m.M
	f1 = lo
dm:
	f2 = 0
	if f2 <= f1 {
		goto dn
	}
	gm = cv
	gn = H
	gp = f2
	goto bD
dl:
	lp = m.Env.PyObject_SetAttr(m, cw, fZ, H)
	a = m.M
	f1 = lp
	goto dm
dn:
	f3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < f3 {
		goto a2
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = f4
	if f4 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a2:
	a1 = 95
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[140])))
	I = Fn6925(m, lr)
	a = m.M
	if I == 0 {
		ar = a1
		as = 0
		goto i
	}
	ls = *(*int32)(unsafe.Add(a, uint32(I)+4))
	lt = m.G28
	if ls == lt {
		goto do
	}
	f9 = b + 12
	bw = 0
	ga = -2147483648
	aq = I
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bw
	gb = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = lu
	ab = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[142])))
	if ab == 0 {
		gi = bw
		gj = aq
		goto dq
	}
	gc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gc {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = gc + 1
dr:
	a2 = m.Env.PyObject_Vectorcall(m, aq, f9, ga, ab)
	a = m.M
	Fn6901(m, bw)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gd {
		goto a3
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ge
	if ge != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a3:
	gf = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gf {
		goto a4
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gg
	if gg != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
a4:
	if a2 != 0 {
		goto ds
	}
	gh = 0
	gi = gh
	gj = gh
dq:
	cz = gi
	cA = a1
	cB = 0
	cC = gj
	goto ae
do:
	cx = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(I)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < f5 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = f5 + 1
dt:
	f6 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < f6 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = f6 + 1
du:
	f7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < f7 {
		goto a5
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = f8
	if f8 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a5:
	f9 = b + 8
	bw = cy
	ga = 1
	aq = cx
	goto dp
ds:
	a3 = 0
	Fn6970(m, a2, a3, a3)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gk {
		ar = a1
		as = a3
		goto i
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gl
	if gl != 0 {
		ar = a1
		as = a3
		goto i
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	ar = a1
	as = a3
	goto i
bA:
	lz = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	cD = lz
	goto bB
ab:
	if gz == 0 {
		goto e
	}
	lM = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[143])))
	lN = m.G5
	if a5 != lN {
		goto dv
	}
	lO = m.G5
	if f != lO {
		goto x
	}
	a6 = 0
y:
	gE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gE {
		goto a6
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gF
	if gF != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a6:
	if a6 == 0 {
		goto m
	}
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gG
	lY = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a7 = m.Env.PyObject_Repr(m, lZ)
	a = m.M
	if a7 != 0 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	d = 74
	e = gG
	goto a
bx:
	cE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lD = m.G27
	if cE == lD {
		goto L
	}
	lE = m.G26
	if cE != lE {
		goto dx
	}
	if f == a4 {
		goto e
	}
	goto L
dx:
	lF = m.G10
	if cE != lF {
		goto L
	}
	if f == a4 {
		goto e
	}
	lG = m.Env.PyUnicode_Equal(m, f, a4)
	a = m.M
	gz = base.B2i32(lG == 0)
	goto ab
by:
	lL = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	cF = lL
	goto bz
dy:
	lX = m.Env.PyUnicode_Equal(m, f, a5)
	a = m.M
	a6 = base.B2i32(lX == 0)
	goto y
x:
	gA = 71
	y = m.Env.PyObject_RichCompare(m, f, a5, int32(3))
	a = m.M
	if y == 0 {
		bg = f
		bh = gA
		goto h
	}
	lS = m.G11
	if y == lS {
		goto a7
	}
	lT = m.G12
	if y == lT {
		goto a7
	}
	lU = m.G5
	if y != lU {
		goto dz
	}
a7:
	lV = m.G11
	cH = base.B2i32(y == lV)
dA:
	gB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gB {
		goto a8
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gC
	if gC != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a8:
	gD = 0
	if gD <= cH {
		a6 = cH
		goto y
	}
	g = f
	h = gA
	i = gD
	j = 0
	goto b
dv:
	cG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lP = m.G27
	if cG == lP {
		goto x
	}
	lQ = m.G26
	if cG != lQ {
		goto dB
	}
	if f != a5 {
		goto x
	}
	a6 = 0
	goto y
dB:
	lR = m.G10
	if cG != lR {
		goto x
	}
	if f != a5 {
		goto dy
	}
	a6 = 0
	goto y
dz:
	lW = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	cH = lW
	goto dA
dw:
	l3 = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[130])))
	l4 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	l5 = m.G10
	if l4 != l5 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a7
	a8 = a7
dD:
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[144])))
	at = m.Env.PyUnicode_Concat(m, l7, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at
	if at != 0 {
		goto dE
	}
	d = 73
	e = 0
	goto a
dC:
	cI = Fn7140(m, a7, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cI
	if cI != 0 {
		a8 = cI
		goto dD
	}
	d = 74
	e = 0
	goto a
dE:
	gH = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gH {
		goto a9
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gI
	if gI != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
a9:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at
	l8 = m.G6
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ba = Fn6937(m, l9, b+12, -2147483647)
	a = m.M
	Fn6901(m, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a9
	gJ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gJ {
		goto ba
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gK
	if gK != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ba:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gL
	bx = 72
	if ba == gL {
		d = bx
		e = a9
		goto a
	}
	bb = 0
	Fn6970(m, ba, bb, bb)
	a = m.M
	gM = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gM {
		d = bx
		e = bb
		goto a
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gN
	if gN != 0 {
		d = bx
		e = bb
		goto a
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	d = bx
	e = bb
	goto a
K:
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
	goto g
dF:
	mz = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[143])))
	mA = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if be != mA {
		goto dG
	}
	mB = m.G5
	if av != mB {
		goto z
	}
R:
	hc = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[121])))
	cP = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[122])))
	mM = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, mL, cP, mM)
	a = m.M
	if bf == 0 {
		goto dH
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hd {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = hd + 1
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bf
	ac = bf
dJ:
	m0 = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[132])))
	m1 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(m1)+72))
	if hq == 0 {
		goto dK
	}
	m2 = m.T0[hq].(func(*base.Module, int32, int32) int32)(m, ac, hp)
	a = m.M
	N = m2
dL:
	hr = 79
	if N == 0 {
		l = hr
		goto c
	}
	hs = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hs {
		goto bb
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ht
	if ht != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bb:
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hu
	m4 = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[124])))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m5 = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(m5)+76))
	if hw == hu {
		goto dM
	}
	m6 = m.T0[hw].(func(*base.Module, int32, int32, int32) int32)(m, cT, hv, N)
	a = m.M
	hx = m6
dN:
	hy = 0
	if hy <= hx {
		goto dO
	}
	g = N
	h = hr
	i = hy
	j = 0
	goto b
bc:
	if gT == 0 {
		goto dF
	}
	goto J
n:
	gQ = 76
	z = m.Env.PyObject_RichCompare(m, au, bc, int32(2))
	a = m.M
	if z == 0 {
		l = gQ
		goto c
	}
	mh = m.G11
	if z == mh {
		goto bd
	}
	mi = m.G12
	if z == mi {
		goto bd
	}
	mj = m.G5
	if z != mj {
		goto dP
	}
bd:
	mk = m.G11
	cK = base.B2i32(z == mk)
dQ:
	gR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gR {
		goto be
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gS
	if gS != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
be:
	by = 0
	if cK < by {
		g = by
		h = gQ
		i = by
		j = by
		goto b
	}
	gT = cK
	goto bc
bq:
	cJ = *(*int32)(unsafe.Add(a, uint32(au)+4))
	md = m.G27
	if cJ == md {
		goto n
	}
	me = m.G26
	if cJ != me {
		goto dR
	}
	if au == bc {
		goto J
	}
	goto n
dR:
	mf = m.G10
	if cJ != mf {
		goto n
	}
	if au == bc {
		goto J
	}
	mg = m.Env.PyUnicode_Equal(m, au, bc)
	a = m.M
	gT = base.B2i32(mg != 0)
	goto bc
dP:
	ml = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	cK = ml
	goto dQ
br:
	gW = m.Env.PyErr_Occurred(m)
	a = m.M
	if gW == 0 {
		goto dS
	}
	mo = m.G15
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = m.Env.PyErr_GivenExceptionMatches(m, gW, mp)
	a = m.M
	if mq == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dS:
	gX = Fn6936(m, cL)
	a = m.M
	if gX == 0 {
		goto T
	}
	A = gX
	goto U
bs:
	mu = m.Env.PyObject_GetAttr(m, A, gY)
	a = m.M
	J = mu
	goto bt
bu:
	my = m.Env.PyObject_SetAttr(m, cM, g3, J)
	a = m.M
	g5 = my
	goto bv
dT:
	cR = 81
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[122])))
	K = Fn6925(m, mR)
	a = m.M
	if K == 0 {
		l = cR
		goto c
	}
	mS = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[128])))
	mT = *(*int32)(unsafe.Add(a, uint32(K)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(mT)+72))
	if hh == 0 {
		goto dU
	}
	mU = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, K, hg)
	a = m.M
	L = mU
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	if L == 0 {
		bg = K
		bh = cR
		goto h
	}
	hi = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hi {
		goto bf
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hj
	if hj != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bf:
	mW = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[124])))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mX = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(mX)+76))
	if hl == 0 {
		goto dW
	}
	mY = m.T0[hl].(func(*base.Module, int32, int32, int32) int32)(m, cS, hk, L)
	a = m.M
	hm = mY
dX:
	bB = 0
	if hm < bB {
		g = bB
		h = cR
		i = bB
		j = bB
		goto b
	}
	hn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hn {
		goto g
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ho
	if ho != 0 {
		goto g
	}
	cU = L
	goto K
bg:
	if hb == 0 {
		goto dT
	}
	goto R
z:
	g8 = 78
	B = m.Env.PyObject_RichCompare(m, av, be, int32(2))
	a = m.M
	if B == 0 {
		l = g8
		goto c
	}
	mG = m.G11
	if B == mG {
		goto bh
	}
	mH = m.G12
	if B == mH {
		goto bh
	}
	mI = m.G5
	if B != mI {
		goto dY
	}
bh:
	mJ = m.G11
	cO = base.B2i32(B == mJ)
dZ:
	g9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < g9 {
		goto bi
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ha
	if ha != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bi:
	bA = 0
	if cO < bA {
		g = bA
		h = g8
		i = bA
		j = bA
		goto b
	}
	hb = cO
	goto bg
dG:
	cN = *(*int32)(unsafe.Add(a, uint32(av)+4))
	mC = m.G27
	if cN == mC {
		goto z
	}
	mD = m.G26
	if cN != mD {
		goto d0
	}
	if av == be {
		goto R
	}
	goto z
d0:
	mE = m.G10
	if cN != mE {
		goto z
	}
	if av == be {
		goto R
	}
	mF = m.Env.PyUnicode_Equal(m, av, be)
	a = m.M
	hb = base.B2i32(mF != 0)
	goto bg
dY:
	mK = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	cO = mK
	goto dZ
dH:
	he = m.Env.PyErr_Occurred(m)
	a = m.M
	if he == 0 {
		goto bj
	}
	mN = m.G15
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = m.Env.PyErr_GivenExceptionMatches(m, he, mO)
	a = m.M
	if mP != 0 {
		goto d1
	}
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hf
	d = 79
	e = hf
	goto a
bj:
	cQ = Fn6936(m, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cQ
	if cQ != 0 {
		ac = cQ
		goto dJ
	}
	d = 79
	e = 0
	goto a
d1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bj
dU:
	mV = m.Env.PyObject_GetAttr(m, K, hg)
	a = m.M
	L = mV
	goto dV
dW:
	mZ = m.Env.PyObject_SetAttr(m, cS, hk, L)
	a = m.M
	hm = mZ
	goto dX
dK:
	m3 = m.Env.PyObject_GetAttr(m, ac, hp)
	a = m.M
	N = m3
	goto dL
dM:
	m7 = m.Env.PyObject_SetAttr(m, cT, hv, N)
	a = m.M
	hx = m7
	goto dN
dO:
	hz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hz {
		goto g
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hA
	if hA != 0 {
		goto g
	}
	cU = N
	goto K
}
func Fn8741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a5, fY, b, cm, bC, bD, cn, bE, co, bF, cp, bG, fZ, f0, cq, f1 int32
	var cr, f2, cs, bH, ct, f3, cu, f4, cv, bI, f5, a6, f6, f7, f8, a7 int32
	var cw, cx, a8, cy, cz, a9, cA, bJ, bK, bL, cB, f9, cC, ga, cD, bM int32
	var gb, cE, gc, cF, k, ba, n, cG, cH, cI, gd, bN, ge, Y, cJ, G int32
	var gf, cK, cL, cM, gg, gh, gi, bb, cN, cO, bc, cP, cQ, cR, cS, gj int32
	var gk, gl, cT, o, gm, gn, bO, bP, cU, cV, cW, cX, Z, cY, H, cZ int32
	var d, c0, c1, c2, c3, c4, gp, gq, c5, c6, bd, c7, gr, bQ, be, c8 int32
	var gs, bR, bf, c9, gt, bS, bg, da, gu, db, bT, dc, dd, aa, gv, gw int32
	var gx, gy, bU, de, df, dg, gz, gA, gB, bh, dh, bi, di, bj, dj, bk int32
	var dk, bV, dl, dm, dn, do, bW, dp, dq, ab, ac, ad, ae, af, dr, ds int32
	var j, dt, du, gC, gD, I, t, bl, gE, bX, u, dv, gF, y, gG, J int32
	var gH, ag, gI, gJ, dw, dx, dy, dz, dA, dB, dC, dD, c, e, g, h int32
	var i, dE, dF, dG, dH, gK, gL, gM, gN, dI, dJ, dK, dL, dM, gO, bY int32
	var dN, gP, gQ, p, dO, gR, bZ, gS, ah, dP, dQ, gT, gU, gV, dR, z int32
	var dS, dT, dU, dV, dW, dX, bm, gW, gX, dY, dZ, gY, b0, gZ, ai, d0 int32
	var d1, g0, g1, g2, d2, d3, d4, d5, q, g3, g4, b1, b2, d6, d7, d8 int32
	var d9, A, ea, eb, K, g5, g6, B, ec, f, ed, ee, ef, eg, eh, ei int32
	var ej, ek, el, em, g7, g8, en, eo, bn, ep, g9, eq, b3, er, es, aj int32
	var ha, hb, hc, hd, b4, et, eu, ev, he, hf, hg, bo, ew, b5, ex, ey int32
	var b6, ez, ak, al, eA, eB, l, eC, eD, hh, b7, v, am, eE, hi, hj int32
	var eF, eG, eH, eI, eJ, C, D, eK, eL, r, s, w, eM, eN, eO, eP int32
	var eQ, eR, eS, eT, eU, b8, eV, hk, eW, eX, hl, hm, hn, eY, eZ, e0 int32
	var b9, ca, cb, cc, cd, e1, bp, bq, br, e2, an, L, ao, N, O, e3 int32
	var e4, ho, hp, hq, hr, hs, ap, e5, e6, bs, e7, e8, e9, fa, bt, bu int32
	var bv, bw, fb, fc, fd, fe, P, ff, ce, cf, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq int32
	var fr, fs, ft, aB, aC, x, aD, aE, aF, aG, aH, aI, aJ, fu, fv, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, E, fw, fx, Q, R, S, T, U, V int32
	var W, X, fy, fz, aS, F, aT, aU, aV, aW, bx, fA, fB, fC, aX, cg int32
	var ch, ci, cj, ck, cl, aY, fD, fE, fF, fG, aZ, fH, a0, a1, fI, fJ int32
	var fK, fL, fM, fN, a2, a3, by, fO, fP, fQ, fR, bz, fS, fT, bA, fU int32
	var fV, bB, fW, fX, a4 int32
	var ht, hu int64
	_, _, _, _, _, _, _, _, _ = f8, gf, gi, gy, gB, hd, hg, hn, hs
	a5 = 0
	fY = m.G0
	b = fY - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	cm = m.G1
	ht = *(*int64)(unsafe.Add(a, uint32(cm)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(cm)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hu
	if l3 == a5 {
		goto G
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bC < 0 {
		goto m
	}
	if bC == 0 {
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
		goto aC
	default:
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 44731
	gf = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aE
	}
	cK = G + 4318
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cK
	if l2 < 1 {
		goto aG
	}
	cL = 3
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cL
	if l2 < 1 {
		goto aI
	}
	cM = G + 18628
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cM
	gg = m.G13
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = m.Env.PyErr_Format(m, gh, G+88888, b)
	a = m.M
d:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bb == 0 {
		goto n
	}
	cN = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cN {
		goto n
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = cO
	if cO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
n:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bc == 0 {
		goto o
	}
	cP = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cP {
		goto o
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = cQ
	if cQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
o:
	cR = m.G1
	Fn8555(m, cR+44718, 484, cR+2168)
	a = m.M
	a4 = 0
e:
	m.G0 = b + 192
	return a4
K:
	fO = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fO {
		goto L
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fP
	if fP != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
L:
	if a2 == 0 {
		goto p
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fQ {
		goto p
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fR
	if fR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
p:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bz == 0 {
		goto q
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fS {
		goto q
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = fT
	if fT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
q:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bA == 0 {
		goto r
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fU {
		goto r
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fV
	if fV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
r:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bB == 0 {
		a4 = a3
		goto e
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fW {
		a4 = a3
		goto e
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = fX
	if fX != 0 {
		a4 = a3
		goto e
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	a4 = a3
	goto e
M:
	if a1 == 0 {
		goto s
	}
	fI = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fI {
		goto s
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fJ
	if fJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
s:
	if a0 == 0 {
		goto t
	}
	fK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fK {
		goto t
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fL
	if fL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
t:
	if aZ == 0 {
		goto u
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fM {
		goto u
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fN
	if fN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
u:
	a2 = fF
	a3 = fG
	by = fH
	goto K
v:
	fD = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fD {
		goto N
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fE
	if fE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
N:
	fF = cg
	fG = ch
	aZ = ci
	fH = cj
	a0 = ck
	a1 = cl
	goto M
f:
	if F == 0 {
		goto w
	}
	fA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fA {
		goto w
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fB
	if fB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
w:
	fC = m.G1
	Fn8555(m, fC+44718, bx, fC+2168)
	a = m.M
	aX = 0
	if aW == aX {
		fF = aS
		fG = aX
		aZ = aX
		fH = aT
		a0 = aU
		a1 = aV
		goto M
	}
	cg = aS
	ch = aX
	ci = aX
	cj = aT
	ck = aU
	cl = aV
	aY = aW
	goto v
g:
	fy = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fy {
		aS = Q
		F = S
		aT = T
		aU = U
		aV = V
		aW = W
		bx = X
		goto f
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fz
	if fz != 0 {
		aS = Q
		F = S
		aT = T
		aU = U
		aV = V
		aW = W
		bx = X
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	aS = Q
	F = S
	aT = T
	aU = U
	aV = V
	aW = W
	bx = X
	goto f
h:
	if E == 0 {
		goto x
	}
	fw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fw {
		goto x
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fx
	if fx != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
x:
	if aL == 0 {
		aS = aK
		F = aM
		aT = aN
		aU = aO
		aV = aP
		aW = aQ
		bx = aR
		goto f
	}
	Q = aK
	R = aL
	S = aM
	T = aN
	U = aO
	V = aP
	W = aQ
	X = aR
	goto g
a:
	if x == 0 {
		goto y
	}
	fu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fu {
		goto y
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fv
	if fv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	aK = aB
	aL = aC
	aM = aI
	aN = aD
	aO = aE
	aP = aF
	aQ = aG
	aR = aH
	E = aJ
	goto h
O:
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
	aB = fj
	aC = fl
	x = fm
	aD = fn
	aE = fo
	aF = fp
	aG = fq
	aH = fr
	aI = fs
	aJ = ft
	goto a
z:
	fg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fg {
		aB = ar
		aC = at
		x = au
		aD = av
		aE = aw
		aF = ax
		aG = ay
		aH = az
		aI = 0
		aJ = aA
		goto a
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fh
	fi = 0
	if fh != 0 {
		aB = ar
		aC = at
		x = au
		aD = av
		aE = aw
		aF = ax
		aG = ay
		aH = az
		aI = fi
		aJ = aA
		goto a
	}
	fj = ar
	fk = as
	fl = at
	fm = au
	fn = av
	fo = aw
	fp = ax
	fq = ay
	fr = az
	fs = fi
	ft = aA
	goto O
A:
	aq = 0
	ar = k
	as = d
	at = aq
	au = ce
	av = n
	aw = aq
	ax = aq
	ay = aq
	az = cf
	aA = aq
	goto z
P:
	fb = 0
	if t == fb {
		goto Q
	}
	fc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fc {
		goto Q
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fd
	fe = 485
	P = 0
	if fd != 0 {
		aB = k
		aC = bt
		x = bu
		aD = n
		aE = P
		aF = P
		aG = P
		aH = fe
		aI = bv
		aJ = bw
		goto a
	}
	fj = k
	fk = t
	fl = bt
	fm = bu
	fn = n
	fo = P
	fp = P
	fq = P
	fr = fe
	fs = bv
	ft = bw
	goto O
R:
	e9 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < e9 {
		goto S
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fa
	if fa != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
S:
	bt = e6
	bu = e5
	bv = e7
	bw = e8
	goto P
b:
	e3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e3 {
		goto T
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e4
	if e4 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	ho = Fn8717(m)
	a = m.M
	if ho != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	hp = m.G1
	hq = m.G38
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_Format(m, hr, hp+37992, b+112)
	a = m.M
aK:
	ap = 0
	if N == ap {
		bt = ap
		bu = L
		bv = ap
		bw = O
		goto P
	}
	e5 = L
	e6 = ap
	bs = N
	e7 = ap
	e8 = O
	goto R
i:
	e2 = m.G1
	Fn8555(m, e2+44718, bp, e2+2168)
	a = m.M
	cg = c
	ch = 0
	ci = bq
	cj = br
	ck = g
	cl = h
	aY = i
	goto v
U:
	bp = 486
	bq = e1
	br = e
	goto i
V:
	if dL == 0 {
		goto aL
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dM {
		p = c
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dM + 1
	p = c
B:
	dO = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[147])))
	bZ = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[149])))
	gS = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gR, bZ, gS)
	a = m.M
	if ah == 0 {
		goto aM
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dP {
		z = ah
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dP + 1
	z = ah
W:
	dS = 0
	dT = m.Env.PySequence_Contains(m, z, p)
	a = m.M
	if dS <= dT {
		goto aN
	}
	b9 = p
	ca = z
	cb = 486
	cc = dS
aO:
	cd = 0
	if b9 == cd {
		aK = c
		aL = ca
		aM = cd
		aN = e
		aO = g
		aP = h
		aQ = i
		aR = cb
		E = cc
		goto h
	}
	ar = c
	as = b9
	at = ca
	au = cd
	av = e
	aw = g
	ax = h
	ay = i
	az = cb
	aA = cc
	goto z
C:
	dK = m.G1
	Fn8555(m, dK+44718, 485, dK+2168)
	a = m.M
	a2 = k
	a3 = 0
	by = n
	goto K
D:
	gm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gn = m.G28
	if gm == gn {
		goto aP
	}
	Z = o
	cY = b + 176 | 4
	H = 0
	cZ = -2147483645
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = H
	d = Fn8545(m, Z, cY, cZ)
	a = m.M
	if H == 0 {
		goto E
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c0 {
		goto E
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c1
	if c1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
E:
	c2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c2 {
		goto X
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c3
	if c3 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
X:
	if d == 0 {
		goto C
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gp = m.G21
	if c4 == gp {
		goto aR
	}
	gq = m.G20
	if c4 != gq {
		goto aS
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c5 != 5 {
		aa = c5
		goto Y
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < c7 {
		bQ = c6
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = c7 + 1
	gr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bQ = gr
aT:
	be = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < c8 {
		bR = bQ
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = c8 + 1
	gs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bR = gs
aU:
	bf = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < c9 {
		bS = bR
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = c9 + 1
	gt = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bS = gt
aV:
	bg = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	da = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < da {
		db = bS
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = da + 1
	gu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	db = gu
aW:
	bT = *(*int32)(unsafe.Add(a, uint32(db)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(bT)))
	if dc <= 1073741823 {
		dm = bd
		dn = dc
		do = bf
		bW = bT
		dp = bg
		dq = be
		goto Z
	}
	ab = bd
	ac = bf
	ad = bT
	ae = bg
	af = be
aa:
	dr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dr {
		c = ab
		e = ac
		g = ad
		h = ae
		i = af
		goto j
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ds
	if ds == 0 {
		dy = ab
		dz = d
		dA = ac
		dB = ad
		dC = ae
		dD = af
		goto ab
	}
	c = ab
	e = ac
	g = ad
	h = ae
	i = af
j:
	dE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dE {
		goto ac
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dF
	if dF != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ac:
	dG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dG {
		goto ad
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dH
	if dH != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ad:
	gK = m.G11
	if c == gK {
		goto ae
	}
	gL = m.G12
	if c == gL {
		goto ae
	}
	gM = m.G5
	if c != gM {
		goto aX
	}
ae:
	gN = m.G11
	dL = base.B2i32(c == gN)
	goto V
aY:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto aZ
	}
	gj = m.G15
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_GivenExceptionMatches(m, cS, gk)
	a = m.M
	if gl == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	cT = Fn8562(m, bN)
	a = m.M
	if cT == 0 {
		goto C
	}
	o = cT
	goto D
k:
	n = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cG {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cG + 1
a0:
	cH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cH {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cH + 1
a1:
	cI = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[147])))
	bN = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[148])))
	ge = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, gd, bN, ge)
	a = m.M
	if Y == 0 {
		goto aY
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cJ {
		o = Y
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cJ + 1
	o = Y
	goto D
G:
	switch l2 + -1 {
	case 0:
		bJ = 0
		bK = a5
		goto af
	case 1:
		cz = a5
		goto ag
	case 2:
		goto a2
	default:
		goto aD
	}
m:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if a7 == 0 {
		goto d
	}
	cw = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cw {
		goto d
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = cx
	if cx != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	goto d
H:
	bG = 0
	fZ = m.G1
	f0 = Fn8685(m, l3, l1+l2<<2, b+176, bG, b+160, l2, bC, fZ+44731, bG)
	a = m.M
	if f0 < bG {
		goto m
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cq != 0 {
		bH = cq
		goto a3
	}
	f1 = m.G5
	cr = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < cr {
		goto a4
	}
	f2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f2))) = cr + 1
a4:
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cs
	bH = cs
a3:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ct != 0 {
		bI = ct
		goto a5
	}
	f3 = m.G11
	cu = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < cu {
		goto a6
	}
	f4 = m.G11
	*(*int32)(unsafe.Add(a, uint32(f4))) = cu + 1
a6:
	cv = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cv
	bI = cv
a5:
	if l2 != 0 {
		k = bH
		ba = bI
		goto k
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if f5 != 0 {
		k = bH
		ba = bI
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a6 + 44731
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a6 + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a6 + 89434
	f6 = m.G13
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_Format(m, f7, a6+88888, b+128)
	a = m.M
	goto m
I:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cp {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cp + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bF
	goto H
J:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	co = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < co {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = co + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bE
	goto I
aC:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cn {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cn + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bD
	goto J
af:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)))
	cB = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cB {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cB + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bL
	if bJ != 0 {
		bM = bJ
		goto bb
	}
	f9 = m.G5
	cC = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < cC {
		goto bc
	}
	ga = m.G5
	*(*int32)(unsafe.Add(a, uint32(ga))) = cC + 1
bc:
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cD
	bM = cD
bb:
	if bK != 0 {
		k = bM
		ba = bK
		goto k
	}
	gb = m.G11
	cE = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < cE {
		goto bd
	}
	gc = m.G11
	*(*int32)(unsafe.Add(a, uint32(gc))) = cE + 1
bd:
	cF = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cF
	k = bM
	ba = cF
	goto k
ag:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cA {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cA + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a9
	bJ = a9
	bK = cz
	goto af
a2:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cy {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cy + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a8
	cz = a8
	goto ag
aE:
	cK = G + 5029
	goto aF
aG:
	cL = 1
	goto aH
aI:
	cM = G + 89434
	goto aJ
aP:
	bO = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cU {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cU + 1
bg:
	cV = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cV {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cV + 1
bh:
	cW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cW {
		goto ah
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cX
	if cX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ah:
	Z = bO
	cY = b + 176
	H = bP
	cZ = 4
	goto aQ
ab:
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	c = dy
	e = dA
	g = dB
	h = dC
	i = dD
	goto j
bi:
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dt {
		goto ai
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = du
	if du != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ai:
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	I = *(*int32)(unsafe.Add(a, uint32(gD)+112))
	t = m.T0[I].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if t != 0 {
		goto bj
	}
	bl = 0
	an = gC + 18628
	L = bl
	ao = bl
	N = bl
	O = bl
	goto b
aj:
	ce = 0
	cf = 485
	goto A
aS:
	j = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if j != 0 {
		goto bi
	}
	goto aj
Z:
	*(*int32)(unsafe.Add(a, uint32(bW))) = dn + 1
	ab = dm
	ac = do
	ad = bW
	ae = dp
	af = dq
	goto aa
bk:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dh {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = dh + 1
bl:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+20))
	di = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < di {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = di + 1
bm:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dj = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dj {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dj + 1
bn:
	bk = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dk = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dk {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dk + 1
bo:
	bV = *(*int32)(unsafe.Add(a, uint32(d)+32))
	dl = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741824 <= dl {
		ab = bh
		ac = bj
		ad = bV
		ae = bk
		af = bi
		goto aa
	}
	dm = bh
	dn = dl
	do = bj
	bW = bV
	dp = bk
	dq = bi
	goto Z
Y:
	if aa < 6 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 5
	gv = m.G1
	gw = m.G38
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = m.Env.PyErr_Format(m, gx, gv+88972, b+80)
	a = m.M
	goto aj
aR:
	dd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dd == 5 {
		goto bk
	}
	aa = dd
	goto Y
bp:
	bU = 0
	de = 485
	if aa < bU {
		ce = bU
		cf = de
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	df = m.G1
	if aa == 1 {
		goto bq
	}
	dg = 18628
br:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = df + dg
	gz = m.G38
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = m.Env.PyErr_Format(m, gA, df+37992, b+96)
	a = m.M
	ce = bU
	cf = de
	goto A
bq:
	dg = 89434
	goto br
bj:
	gE = m.G1
	bX = 0
	u = m.T0[I].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if u == 0 {
		dv = 0
		an = gE + 89434
		L = dv
		ao = 1
		N = dv
		O = bX
		goto b
	}
	gF = m.G1
	y = m.T0[I].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if y == 0 {
		an = gF + 18628
		L = 0
		ao = 2
		N = u
		O = bX
		goto b
	}
	gG = m.G1
	J = m.T0[I].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if J == 0 {
		an = gG + 18628
		L = y
		ao = 3
		N = u
		O = bX
		goto b
	}
	gH = m.G1
	ag = m.T0[I].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if ag == 0 {
		an = gH + 18628
		L = y
		ao = 4
		N = u
		O = J
		goto b
	}
	gI = m.T0[I].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	gJ = Fn8715(m, gI, 5)
	a = m.M
	if !(0 <= gJ) {
		e5 = y
		e6 = ag
		bs = u
		e7 = j
		e8 = J
		goto R
	}
	dw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dw {
		c = t
		e = y
		g = ag
		h = J
		i = u
		goto j
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dx
	if dx != 0 {
		c = t
		e = y
		g = ag
		h = J
		i = u
		goto j
	}
	dy = t
	dz = j
	dA = y
	dB = ag
	dC = J
	dD = u
	goto ab
aX:
	dI = 0
	dJ = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if dI <= dJ {
		dL = dJ
		goto V
	}
	e1 = dI
	goto U
aL:
	gO = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[150])))
	dN = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < dN {
		p = bY
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = dN + 1
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[150])))
	p = gQ
	goto B
ak:
	b9 = eY
	ca = 0
	cb = eZ
	cc = e0
	goto aO
al:
	eY = p
	eZ = 486
	e0 = 0
	goto ak
aM:
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ == 0 {
		goto bs
	}
	gT = m.G15
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_GivenExceptionMatches(m, dQ, gU)
	a = m.M
	if gV == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	dR = Fn8562(m, bZ)
	a = m.M
	if dR == 0 {
		goto al
	}
	z = dR
	goto W
aN:
	dU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dU {
		goto am
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dV
	if dV != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
am:
	dW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dW {
		goto an
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dX
	if dX != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
an:
	if dT != 1 {
		goto ao
	}
	bm = 0
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[151])))
	dY = m.Env.PySequence_Contains(m, e, gX)
	a = m.M
	if dY < bm {
		e1 = bm
		goto U
	}
	if dY != 1 {
		goto ao
	}
	dZ = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[147])))
	b0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[152])))
	gZ = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, gY, b0, gZ)
	a = m.M
	if ai == 0 {
		goto bt
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d0 {
		q = ai
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = d0 + 1
	q = ai
ap:
	g3 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g4 = m.G28
	if g3 == g4 {
		goto bu
	}
	A = 0
	ea = -2147483647
	eb = b + 180
	K = q
bv:
	g5 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = A
	g6 = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[153])))
	if B == 0 {
		ek = A
		el = K
		goto bw
	}
	ec = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ec {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ec + 1
bx:
	f = m.Env.PyObject_Vectorcall(m, K, eb, ea, B)
	a = m.M
	if A == 0 {
		goto F
	}
	ed = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ed {
		goto F
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ee
	if ee != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	ef = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ef {
		goto aq
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eg
	if eg != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aq:
	eh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eh {
		goto ar
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ei
	if ei != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ar:
	if f != 0 {
		goto by
	}
	ej = 0
	ek = ej
	el = ej
bw:
	eY = ek
	eZ = 487
	e0 = el
	goto ak
as:
	eT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eT {
		goto at
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eU
	if eU != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
at:
	b8 = 0
	eV = 487
	hk = Fn8717(m)
	a = m.M
	if hk == b8 {
		goto bz
	}
	aK = c
	aL = 0
	aM = b8
	aN = e
	aO = g
	aP = h
	aQ = i
	aR = eV
	E = v
	goto h
c:
	w = m.Env.PyTuple_New(m, int32(6))
	a = m.M
	if w != 0 {
		goto bA
	}
	bp = 490
	bq = r
	br = s
	goto i
ao:
	d3 = m.G5
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < d4 {
		r = d3
		s = e
		goto c
	}
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d5))) = d4 + 1
	r = d5
	s = e
	goto c
bt:
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto au
	}
	g0 = m.G15
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = m.Env.PyErr_GivenExceptionMatches(m, d1, g1)
	a = m.M
	if g2 != 0 {
		goto bB
	}
	bp = 487
	bq = bm
	br = e
	goto i
au:
	d2 = Fn8562(m, b0)
	a = m.M
	if d2 != 0 {
		q = d2
		goto ap
	}
	bp = 487
	bq = bm
	br = e
	goto i
bB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
bu:
	b1 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < d6 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = d6 + 1
bC:
	d7 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < d7 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = d7 + 1
bD:
	d8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d8 {
		goto av
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d9
	if d9 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
av:
	A = b2
	ea = 2
	eb = b + 176
	K = b1
	goto bv
by:
	em = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g7 = m.G21
	if em == g7 {
		goto bE
	}
	g8 = m.G20
	if em != g8 {
		goto bF
	}
	en = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if en != 2 {
		aj = en
		goto aw
	}
	eo = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ep {
		eq = eo
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = ep + 1
	g9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eq = g9
bG:
	b3 = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	er = *(*int32)(unsafe.Add(a, uint32(b3)))
	if er <= 1073741823 {
		ey = er
		b6 = b3
		ez = bn
		goto ax
	}
	ak = b3
	al = bn
ay:
	eA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eA {
		C = ak
		D = al
		goto l
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eB
	if eB == 0 {
		eH = f
		eI = ak
		eJ = al
		goto az
	}
	C = ak
	D = al
l:
	eK = *(*int32)(unsafe.Add(a, uint32(e)))
	if eK <= 1073741823 {
		goto bH
	}
	r = C
	s = D
	goto c
az:
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
	C = eI
	D = eJ
	goto l
bI:
	eC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eC {
		goto aA
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eD
	if eD != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aA:
	hh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(hh)+112))
	v = m.T0[b7].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if v != 0 {
		goto bJ
	}
	eS = 0
	goto as
aB:
	Q = c
	R = f
	S = 0
	T = e
	U = g
	V = h
	W = i
	X = 487
	goto g
bF:
	l = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if l != 0 {
		goto bI
	}
	goto aB
ax:
	*(*int32)(unsafe.Add(a, uint32(b6))) = ey + 1
	ak = b6
	al = ez
	goto ay
bK:
	bo = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ew = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ew {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = ew + 1
bL:
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ex = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741824 <= ex {
		ak = b5
		al = bo
		goto ay
	}
	ey = ex
	b6 = b5
	ez = bo
	goto ax
aw:
	if aj < 3 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	ha = m.G1
	hb = m.G38
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_Format(m, hc, ha+88972, b+32)
	a = m.M
	goto aB
bE:
	es = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if es == 2 {
		goto bK
	}
	aj = es
	goto aw
bM:
	b4 = 0
	et = 487
	if aj < b4 {
		Q = c
		R = f
		S = b4
		T = e
		U = g
		V = h
		W = i
		X = et
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	eu = m.G1
	if aj == 1 {
		goto bN
	}
	ev = 18628
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eu + ev
	he = m.G38
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_Format(m, hf, eu+37992, b+48)
	a = m.M
	Q = c
	R = f
	S = b4
	T = e
	U = g
	V = h
	W = i
	X = et
	goto g
bN:
	ev = 89434
	goto bO
bJ:
	am = m.T0[b7].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if am == 0 {
		eS = 1
		goto as
	}
	eE = 0
	hi = m.T0[b7].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	hj = Fn8715(m, hi, 2)
	a = m.M
	if !(eE <= hj) {
		ar = c
		as = l
		at = eE
		au = am
		av = e
		aw = g
		ax = h
		ay = i
		az = 487
		aA = v
		goto z
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eF {
		C = am
		D = v
		goto l
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eG
	if eG != 0 {
		C = am
		D = v
		goto l
	}
	eH = l
	eI = am
	eJ = v
	goto az
bH:
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eL
	if eL != 0 {
		r = C
		s = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	r = C
	s = D
	goto c
bA:
	eM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eM {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eM + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = c
	eN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eN {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eN + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = i
	eO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eO {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = eO + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = s
	eP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eP {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = eP + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = r
	eQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eQ {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eQ + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = h
	eR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eR {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eR + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = g
	cg = c
	ch = w
	ci = r
	cj = s
	ck = g
	cl = h
	aY = i
	goto v
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eS
	eW = m.G1
	if v != 0 {
		goto bV
	}
	eX = 18628
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eW + eX
	hl = m.G38
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_Format(m, hm, eW+37992, b+64)
	a = m.M
	aK = c
	aL = 0
	aM = b8
	aN = e
	aO = g
	aP = h
	aQ = i
	aR = eV
	E = v
	goto h
bV:
	eX = 89434
	goto bW
Q:
	ff = 0
	aB = k
	aC = bt
	x = bu
	aD = n
	aE = ff
	aF = ff
	aG = fb
	aH = 485
	aI = bv
	aJ = bw
	goto a
}
func Fn9691(m *base.Module, l0 int32) int32 {
	a := m.M
	var cV, lf, b, lg, eL, lh, eM, li, lj, N, q, lk, eN, ll, eO, lm int32
	var ln, cW, dk, lo, lp, lq, lr, eP, dl, R, dm, eQ, cX, eR, eS, eT int32
	var eU, eV, dn, ls, lt, c, eW, eX, do, eY, eZ, aI, lu, dp, aJ, lv int32
	var e0, dq, e1, dr, e2, lw, aK, u, v, e3, e4, lx, ds, ly, b1, e5 int32
	var e6, lz, lA, lB, e7, dt, e8, be, b2, e9, fa, fb, fc, lC, lD, cY int32
	var fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, lE int32
	var du, lF, b3, fs, ft, lG, lH, lI, fu, bf, lJ, lK, d, fv, fw, fx int32
	var fy, fz, fA, dv, fB, fC, r, fD, lL, dw, lM, b4, fE, fF, lN, lO int32
	var lP, fG, s, lQ, lR, fH, lS, cZ, dx, fI, fJ, fK, fL, fM, b5, fN int32
	var dy, dz, dA, lT, lU, dB, fO, lV, lW, lX, lY, dC, fP, lZ, l1, dD int32
	var aL, fQ, fR, fS, fT, fU, fV, fW, l2, l3, l4, l5, l6, l7, l8, ah int32
	var fX, fY, l9, dE, ma, b6, fZ, f0, mb, mc, md, dF, f1, bg, f2, f3 int32
	var f4, f5, f6, f7, f8, f9, ga, gb, me, mf, mg, mh, mi, dG, mj, mk int32
	var p, gc, ml, aM, mm, mn, dH, mo, mp, mq, dI, mr, ms, mt, dJ, gd int32
	var mu, ge, S, mv, mw, mx, my, mz, dK, gf, gg, gh, aN, gi, gj, gk int32
	var gl, mA, dL, mB, b7, gm, gn, mC, mD, mE, gp, T, mF, gq, mG, gr int32
	var mH, mI, y, gs, gt, gu, mJ, dM, mK, b8, gv, gw, mL, mM, mN, gx int32
	var bh, mO, mP, c0, dN, gy, gz, gA, gB, gC, bi, gD, b9, aO, gE, gF int32
	var gG, gH, gI, gJ, dO, t, gK, gL, dP, mQ, mR, mS, mT, mU, aP, gM int32
	var aQ, bj, gN, gO, gP, mV, gQ, gR, dQ, mW, mX, O, mY, mZ, bk, bl int32
	var gS, ca, cb, gT, gU, m0, m1, bm, cc, gV, gW, dR, dS, gX, gY, aR int32
	var cd, c1, c2, dT, gZ, g0, g1, g2, aS, g3, m2, dU, m3, ce, g4, g5 int32
	var m4, m5, m6, dV, dW, g6, bn, g7, dX, ai, g8, g9, ha, m7, dY, m8 int32
	var cf, hb, hc, m9, na, nb, hd, dZ, bo, he, z, c3, hf, hg, hh, hi int32
	var c4, bp, hj, hk, hl, hm, d0, hn, nc, ho, hp, d1, U, hq, cg, e int32
	var hr, hs, nd, ne, ht, c5, hu, hv, hw, hx, hy, hz, nf, d2, ng, ch int32
	var hA, hB, nh, ni, nj, hC, aj, hD, nk, d3, nl, ci, hE, hF, nm, nn int32
	var no, hG, d4, hH, hI, d5, bq, hJ, cj, c6, hK, hL, hM, hN, hO, np int32
	var nq, f, hP, hQ, hR, hS, hT, hU, hV, hW, nr, d6, ns, ck, hX, hY int32
	var nt, nu, nv, d7, br, cl, nw, nx, g, hZ, h0, h1, h2, h3, h4, ny int32
	var nz, h5, nA, nB, bs, h6, bt, h7, h8, bu, h, h9, ia, d8, ib, ic int32
	var aT, nC, nD, aU, id, ie, d9, ig, ih, ii, ij, ea, nE, ik, nF, eb int32
	var nG, nH, nI, ak, nJ, il, nK, im, nL, nM, A, c7, in, io, ip, iq int32
	var ir, is, it, iu, iv, iw, nN, nO, cm, cn, nP, nQ, c8, ec, ix, iy int32
	var iz, iA, ed, iB, co, iC, w, iD, iE, iF, iG, ee, nR, nS, nT, ef int32
	var iH, eg, nU, c9, o, iI, iJ, nV, nW, aV, x, da, iK, iL, iM, nX int32
	var nY, aW, iN, aX, iO, iP, nZ, n0, aY, iQ, iR, eh, bv, iS, iT, iU int32
	var bw, iV, iW, bx, al, iX, iY, iZ, i0, n1, i1, by, n2, i2, i3, ei int32
	var n3, n4, P, cp, n5, n6, bz, cq, i4, i5, ej, ek, i6, i7, aZ, db int32
	var dc, cr, i8, i9, ja, jb, jc, jd, n7, je, n8, dd, n9, el, em, en int32
	var jf, jg, jh, ji, jj, eo, ep, jk, jl, jm, jn, jo, jp, jq, jr, js int32
	var jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, cs, jG, jH int32
	var jI, jJ, jK, jL, jM, jN, ct, jO, jP, jQ, jR, jS, jT, jU, jV, jW int32
	var de, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb int32
	var kc, kd, ke, cu, kf, eq, er, es, et, eu, ev, am, ew, ex, ey, ez int32
	var bA, eA, eB, eC, a0, an, bB, kg, kh, ki, kj, kk, kl, eD, oa, a1 int32
	var ao, ob, km, oc, od, oe, of, og, eE, kn, ko, eF, oh, kp, eG, kq int32
	var oi, oj, eH, kr, ks, df, kt, ku, ok, kv, ol, kw, dg, kx, ky, kz int32
	var kA, om, kB, kC, on, kD, oo, op, dh, bC, kE, di, kF, kG, kH, kI int32
	var kJ, eI, kK, kL, kM, kN, i, j, k, l, n, dj, V, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, kO, kP, eJ, W, X, Y, Z, aa int32
	var ab, Q, ac, ad, ae, af, ag, kQ, kR, eK, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, kS, kT, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var kU, kV, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, kW, kX, B, C, D, E int32
	var F, G, H, I, J, K, L, kY, cT, aA, cU, aB, aC, aD, aE, aF int32
	var aG, aH, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9, la, lb, lc int32
	var ld, le int32
	_, _ = l6, mi
	cV = 0
	lf = m.G0
	b = lf - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cV
	lg = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[154])))
	lh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(lh)+72))
	if eM == cV {
		goto bL
	}
	li = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, l0, eL)
	a = m.M
	N = li
bM:
	q = 0
	if N != 0 {
		goto bN
	}
	fz = 352
	fA = 0
bO:
	dv = 0
	i = dv
	j = fz
	k = fA
	l = dv
	n = dv
a:
	dj = 0
	B = b
	C = i
	D = q
	E = j
	F = k
	G = l
	H = n
	I = dj
	J = dj
	K = dj
	L = dj
b:
	kY = m.G1
	Fn9467(m, kY+59327, E, kY+2593)
	a = m.M
	cT = B
	aA = C
	cU = D
	aB = F
	aC = G
	aD = H
	aE = I
	aF = J
	aG = K
	aH = L
j:
	if aB == 0 {
		goto q
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < kZ {
		goto q
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = k0
	if k0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
q:
	if aA == 0 {
		goto r
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < k1 {
		goto r
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = k2
	if k2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
r:
	if aC == 0 {
		goto s
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < k3 {
		goto s
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = k4
	if k4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
s:
	if aD == 0 {
		goto t
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < k5 {
		goto t
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = k6
	if k6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
t:
	if aE == 0 {
		goto u
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < k7 {
		goto u
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = k8
	if k8 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
u:
	if aH == 0 {
		goto v
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < k9 {
		goto v
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = la
	if la != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
v:
	if aG == 0 {
		goto w
	}
	lb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < lb {
		goto w
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = lc
	if lc != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
w:
	if aF == 0 {
		goto x
	}
	ld = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ld {
		goto x
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = le
	if le != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
x:
	m.G0 = cT + 64
	return cU
bL:
	lj = m.Env.PyObject_GetAttr(m, l0, eL)
	a = m.M
	N = lj
	goto bM
y:
	kW = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < kW {
		B = cH
		C = cJ
		D = cK
		E = cL
		F = cM
		G = cN
		H = cO
		I = cP
		J = cQ
		K = cR
		L = cS
		goto b
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = kX
	if kX != 0 {
		B = cH
		C = cJ
		D = cK
		E = cL
		F = cM
		G = cN
		H = cO
		I = cP
		J = cQ
		K = cR
		L = cS
		goto b
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	B = cH
	C = cJ
	D = cK
	E = cL
	F = cM
	G = cN
	H = cO
	I = cP
	J = cQ
	K = cR
	L = cS
	goto b
k:
	if cw == 0 {
		B = cv
		C = cx
		D = cy
		E = cz
		F = cA
		G = cB
		H = cC
		I = cD
		J = cE
		K = cF
		L = cG
		goto b
	}
	cH = cv
	cI = cw
	cJ = cx
	cK = cy
	cL = cz
	cM = cA
	cN = cB
	cO = cC
	cP = cD
	cQ = cE
	cR = cF
	cS = cG
	goto y
l:
	kU = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < kU {
		cv = bO
		cw = bP
		cx = bQ
		cy = bR
		cz = bS
		cA = bT
		cB = bU
		cC = bV
		cD = bW
		cE = bY
		cF = bZ
		cG = b0
		goto k
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = kV
	if kV != 0 {
		cv = bO
		cw = bP
		cx = bQ
		cy = bR
		cz = bS
		cA = bT
		cB = bU
		cC = bV
		cD = bW
		cE = bY
		cF = bZ
		cG = b0
		goto k
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	cv = bO
	cw = bP
	cx = bQ
	cy = bR
	cz = bS
	cA = bT
	cB = bU
	cC = bV
	cD = bW
	cE = bY
	cF = bZ
	cG = b0
	goto k
g:
	if bK == 0 {
		cv = b
		cw = bD
		cx = bE
		cy = q
		cz = bF
		cA = bG
		cB = bH
		cC = bI
		cD = bJ
		cE = bL
		cF = bM
		cG = bN
		goto k
	}
	bO = b
	bP = bD
	bQ = bE
	bR = q
	bS = bF
	bT = bG
	bU = bH
	bV = bI
	bW = bJ
	bX = bK
	bY = bL
	bZ = bM
	b0 = bN
	goto l
h:
	kS = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < kS {
		bD = a2
		bE = a3
		bF = a4
		bG = a5
		bH = a6
		bI = a7
		bJ = a8
		bK = a9
		bL = ba
		bM = bb
		bN = bc
		goto g
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = kT
	if kT != 0 {
		bD = a2
		bE = a3
		bF = a4
		bG = a5
		bH = a6
		bI = a7
		bJ = a8
		bK = a9
		bL = ba
		bM = bb
		bN = bc
		goto g
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	bD = a2
	bE = a3
	bF = a4
	bG = a5
	bH = a6
	bI = a7
	bJ = a8
	bK = a9
	bL = ba
	bM = bb
	bN = bc
	goto g
c:
	kQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < kQ {
		goto U
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = kR
	if kR != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
U:
	eK = 0
	if ag == eK {
		bD = eK
		bE = W
		bF = X
		bG = Y
		bH = Z
		bI = aa
		bJ = ab
		bK = ac
		bL = ad
		bM = ae
		bN = af
		goto g
	}
	a2 = eK
	a3 = W
	a4 = X
	a5 = Y
	a6 = Z
	a7 = aa
	a8 = ab
	a9 = ac
	ba = ad
	bb = ae
	bc = af
	bd = ag
	goto h
d:
	kO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kO {
		goto V
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = kP
	if kP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
V:
	eJ = 0
	if av == eJ {
		bD = eJ
		bE = ap
		bF = aq
		bG = ar
		bH = as
		bI = at
		bJ = au
		bK = aw
		bL = ax
		bM = ay
		bN = az
		goto g
	}
	W = ap
	X = aq
	Y = ar
	Z = as
	aa = at
	ab = au
	Q = av
	ac = aw
	ad = ax
	ae = ay
	af = az
	ag = eJ
	goto c
i:
	kl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kl
	eD = *(*int32)(unsafe.Add(a, uint32(aI)+88))
	oa = m.G54
	if eD == kl {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(oa)))
	if a1 != ao {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+88)) = 0
	df = eD
bQ:
	kt = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < kt {
		goto z
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = ku
	if ku != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
z:
	ok = m.G5
	kv = *(*int32)(unsafe.Add(a, uint32(ok)))
	if 1073741823 < kv {
		goto bR
	}
	ol = m.G5
	*(*int32)(unsafe.Add(a, uint32(ol))) = kv + 1
bR:
	kw = *(*int32)(unsafe.Add(a, uint32(aI)+92))
	dg = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = aK
	if dg == 0 {
		goto A
	}
	kx = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < kx {
		goto A
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = ky
	if ky != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
A:
	if u == 0 {
		goto B
	}
	kz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < kz {
		goto B
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kA
	if kA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	om = m.G5
	kB = 0
	if v == kB {
		dh = om
		goto C
	}
	kC = *(*int32)(unsafe.Add(a, uint32(v)))
	on = m.G5
	if 1073741823 < kC {
		dh = on
		goto C
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kD
	oo = m.G5
	if kD != 0 {
		dh = oo
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	op = m.G5
	dh = op
C:
	bC = 0
	cT = b
	aA = bC
	cU = dh
	aB = c
	aC = bC
	aD = bC
	aE = kB
	aF = bC
	aG = bC
	aH = bC
	goto j
D:
	kg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kg {
		goto W
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = kh
	if kh != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
W:
	ki = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ki
	if bB == ki {
		goto i
	}
	kj = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < kj {
		goto i
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = kk
	if kk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	goto i
X:
	an = 0
	bO = b
	bP = an
	bQ = an
	bR = q
	bS = 362
	bT = c
	bU = an
	bV = an
	bW = an
	bX = l0
	bY = an
	bZ = an
	b0 = an
	goto l
Y:
	i = d
	j = 363
	k = c
	l = fB
	n = 0
	goto a
E:
	a0 = 0
	W = d
	X = eA
	Y = c
	Z = a0
	aa = a0
	ab = eB
	Q = eC
	ac = a0
	ad = a0
	ae = a0
	af = a0
	ag = a0
	goto c
Z:
	eA = 363
	eB = 0
	eC = r
	goto E
F:
	bA = 0
	V = ew
	ap = d
	aq = ex
	ar = c
	as = bA
	at = bA
	au = ey
	av = ez
	aw = bA
	ax = bA
	ay = bA
	az = bA
	goto d
G:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(eu))) = am
	V = eq
	ap = er
	aq = es
	ar = et
	as = am
	at = ev
	au = am
	av = am
	aw = am
	ax = am
	ay = am
	az = am
	goto d
bS:
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fB
	fC = m.Env.PyObject_Size(m, d)
	a = m.M
	if fC == -1 {
		goto Y
	}
	r = m.Env.PyLong_FromSsize_t(m, fC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	if r == 0 {
		goto Y
	}
	fD = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[155])))
	dw = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[156])))
	lM = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	b4 = m.Env.X_PyDict_GetItem_KnownHash(m, lL, dw, lM)
	a = m.M
	if b4 == 0 {
		goto bT
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < fE {
		s = b4
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = fE + 1
	s = b4
aa:
	lQ = m.G5
	if r != lQ {
		goto bU
	}
	lR = m.G5
	if s != lR {
		goto ab
	}
	aL = 1
e:
	fQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fQ {
		goto ac
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fR
	if fR != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	fS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fS {
		goto ad
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fT
	if fT != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	if aL == 0 {
		goto H
	}
	fU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+56))
	if fV == 0 {
		goto bV
	}
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+4))
	if fW != 0 {
		goto bW
	}
bV:
	l2 = *(*int32)(unsafe.Add(a, uint32(fU)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	l3 = m.G1
	l4 = m.G13
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	l6 = m.Env.PyErr_Format(m, l5, l3+52105, b)
	a = m.M
bX:
	fX = 0
	i = d
	j = 364
	k = c
	l = fX
	n = fX
	goto a
bN:
	lk = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[157])))
	ll = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(ll)+64))
	if eO == 0 {
		goto bY
	}
	lm = m.G1
	ln = m.Env.Py_EnterRecursiveCall(m, lm+9520)
	a = m.M
	if ln == 0 {
		goto bZ
	}
	dm = 0
ae:
	eQ = 0
	eq = N
	er = eQ
	es = 352
	et = eQ
	eu = b + 56
	ev = dm
	goto G
af:
	eR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eR {
		goto ag
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eS
	if eS != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ag:
	eT = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < eT {
		goto ah
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = eU
	if eU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
ah:
	eV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eV {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eV + 1
b0:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dn
	ls = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	c = m.Env.PyObject_VectorcallMethod(m, lt, b+32, int32(-2147483647), dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	eW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eW {
		goto ai
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = eX
	if eX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ai:
	if c != 0 {
		goto b1
	}
	do = 0
	i = dn
	j = 353
	k = do
	l = do
	n = do
	goto a
bY:
	eP = 0
	dl = m.Env.PyObject_Call(m, N, eN, eP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dl
	if dl != 0 {
		cX = dl
		goto af
	}
	R = 0
	V = N
	ap = R
	aq = 352
	ar = R
	as = R
	at = R
	au = eP
	av = R
	aw = R
	ax = R
	ay = R
	az = R
	goto d
bZ:
	cW = 0
	dk = m.T0[eO].(func(*base.Module, int32, int32, int32) int32)(m, N, eN, cW)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dk != cW {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = dk
		cX = dk
		goto af
	}
	lo = m.Env.PyErr_Occurred(m)
	a = m.M
	if lo != 0 {
		dm = cW
		goto ae
	}
	lp = m.G1
	lq = m.G16
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	m.Env.PyErr_SetString(m, lr, lp+36487)
	a = m.M
	dm = cW
	goto ae
b1:
	eY = b + 36
	eZ = b + 32 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aI = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lu = *(*int32)(unsafe.Add(a, uint32(aI)+92))
	dp = lu
b2:
	aJ = *(*int32)(unsafe.Add(a, uint32(dp)))
	if aJ == 0 {
		goto b3
	}
	lv = m.G5
	if aJ != lv {
		goto b4
	}
b3:
	e0 = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	if e0 != 0 {
		dp = e0
		goto b2
	}
	dq = 0
	aK = dq
	u = dq
	v = dq
b5:
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < e3 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e3 + 1
b6:
	e4 = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[155])))
	ds = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[156])))
	ly = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	b1 = m.Env.X_PyDict_GetItem_KnownHash(m, lx, ds, ly)
	a = m.M
	if b1 == 0 {
		goto b7
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < e5 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = e5 + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b1
	be = b1
b9:
	b2 = m.Env.PyNumber_Negative(m, be)
	a = m.M
	if b2 != 0 {
		goto ca
	}
	bB = be
	goto D
b4:
	e1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e1 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e1 + 1
cb:
	dr = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < e2 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = e2 + 1
cc:
	lw = m.Env.PyException_GetTraceback(m, aJ)
	a = m.M
	aK = aJ
	u = dr
	v = lw
	goto b5
b7:
	e6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e6 == 0 {
		goto aj
	}
	lz = m.G15
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	lB = m.Env.PyErr_GivenExceptionMatches(m, e6, lA)
	a = m.M
	if lB != 0 {
		goto cd
	}
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e7
	bB = e7
	goto D
aj:
	dt = Fn9486(m, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dt
	e8 = 0
	if dt == e8 {
		bB = e8
		goto D
	}
	be = dt
	goto b9
cd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
ca:
	e9 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < e9 {
		goto ak
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fa
	if fa != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ak:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fb
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b2
	fc = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lC
	lD = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	cY = m.Env.PyObject_VectorcallMethod(m, lD, b+32, int32(-2147483645), fb)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fd {
		goto al
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fe
	if fe != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
al:
	ff = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ff {
		goto am
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = fg
	if fg != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
am:
	if cY == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
		goto i
	}
	fh = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < fh {
		goto an
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = fi
	if fi != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
an:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fj
	if u == fj {
		goto I
	}
	fk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fk {
		goto I
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fl
	if fl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
I:
	if aK == 0 {
		goto J
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fm {
		goto J
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fn
	if fn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
J:
	if v == 0 {
		goto K
	}
	fo = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fo {
		goto K
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fp
	if fp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	fq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fq {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fq + 1
ce:
	fr = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[155])))
	du = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[156])))
	lF = *(*int32)(unsafe.Add(a, uint32(du)+12))
	b3 = m.Env.X_PyDict_GetItem_KnownHash(m, lE, du, lF)
	a = m.M
	if b3 == 0 {
		goto cf
	}
	fs = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fs {
		bf = b3
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = fs + 1
	bf = b3
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bf
	lJ = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	d = m.Env.PyObject_VectorcallMethod(m, lK, b+32, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	fv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fv {
		goto ap
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fw
	if fw != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ap:
	fx = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fx {
		goto aq
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fy
	if fy != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aq:
	if d != 0 {
		goto bS
	}
	fz = 362
	fA = c
	goto bO
cf:
	ft = m.Env.PyErr_Occurred(m)
	a = m.M
	if ft == 0 {
		goto cg
	}
	lG = m.G15
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = m.Env.PyErr_GivenExceptionMatches(m, ft, lH)
	a = m.M
	if lI == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cg:
	fu = Fn9486(m, du)
	a = m.M
	if fu == 0 {
		goto X
	}
	bf = fu
	goto ao
bT:
	fF = m.Env.PyErr_Occurred(m)
	a = m.M
	if fF == 0 {
		goto ch
	}
	lN = m.G15
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	lP = m.Env.PyErr_GivenExceptionMatches(m, fF, lO)
	a = m.M
	if lP == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ch:
	fG = Fn9486(m, dw)
	a = m.M
	if fG == 0 {
		goto Z
	}
	s = fG
	goto aa
L:
	aL = base.B2i32(dD == 0)
	goto e
ci:
	lZ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	l1 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dD = lZ - l1
	goto L
ar:
	fP = 0
	if fP <= dC {
		aL = dC
		goto e
	}
	ew = s
	ex = 363
	ey = fP
	ez = r
	goto F
ab:
	lX = m.Env.PyObject_RichCompare(m, r, s, int32(2))
	a = m.M
	lY = Fn9640(m, lX)
	a = m.M
	dC = lY
	goto ar
bU:
	if r == s {
		aL = 1
		goto e
	}
	fH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	lS = m.G26
	if fH != lS {
		goto cj
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if cZ != dx {
		goto ck
	}
	b5 = int32(uint32(cZ) >> 3)
cl:
	if b5 == 0 {
		aL = 1
		goto e
	}
	if b5 == 1 {
		goto ci
	}
	fN = b5<<2 + 8
	dy = r + fN
	dz = b5
	dA = s + fN
cm:
	lT = *(*int32)(unsafe.Add(a, uint32(dy)))
	lU = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = lT - lU
	if uint32(dz) < 2 {
		dD = dB
		goto L
	}
	fO = -4
	if dB == 0 {
		dy = dy + fO
		dz = dz + -1
		dA = dA + fO
		goto cm
	}
	dD = dB
	goto L
cj:
	lV = m.G27
	if fH != lV {
		goto ab
	}
	lW = Fn9651(m, r, s)
	a = m.M
	dC = lW
	goto ar
ck:
	fI = 3
	fJ = cZ & fI
	if fJ != dx&fI {
		aL = 0
		goto e
	}
	fK = 0
	fL = 3
	fM = int32(uint32(cZ) >> (uint(fL) % 32))
	if base.B2i32(fM-int32(uint32(dx)>>(uint(fL)%32)) != fK)&base.B2i32(fJ != 1) != 0 {
		aL = fK
		goto e
	}
	b5 = fM
	goto cl
as:
	kf = 0
	i = d
	j = 367
	k = c
	l = kf
	n = kf
	goto a
at:
	cu = 0
	bO = b
	bP = kb
	bQ = d
	bR = q
	bS = kc
	bT = c
	bU = cu
	bV = cu
	bW = kd
	bX = ke
	bY = cu
	bZ = cu
	b0 = cu
	goto l
au:
	kb = 0
	kc = j8
	kd = j9
	ke = ka
	goto at
av:
	j8 = j6
	j9 = 0
	ka = j7
	goto au
aw:
	j5 = 0
	a2 = j5
	a3 = d
	a4 = jX
	a5 = c
	a6 = jY
	a7 = jZ
	a8 = j5
	a9 = j0
	ba = j1
	bb = j2
	bc = j3
	bd = j4
	goto h
ax:
	de = 0
	jX = jT
	jY = jU
	jZ = jV
	j0 = de
	j1 = de
	j2 = de
	j3 = de
	j4 = jW
	goto aw
ay:
	jT = jQ
	jU = jR
	jV = 0
	jW = jS
	goto ax
az:
	jQ = 367
	jR = 0
	jS = y
	goto ay
aA:
	i = d
	j = jO
	k = c
	l = 0
	n = jP
	goto a
H:
	g3 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[155])))
	dU = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[161])))
	m3 = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	ce = m.Env.X_PyDict_GetItem_KnownHash(m, m2, dU, m3)
	a = m.M
	if ce == 0 {
		goto cn
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < g4 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = g4 + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ce
	bn = ce
cp:
	g7 = 382
	dX = 0
	ai = Fn9665(m, c, bn, dX)
	a = m.M
	if ai == dX {
		jQ = g7
		jR = dX
		jS = bn
		goto ay
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < g8 {
		goto aB
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = g9
	if g9 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aB:
	ha = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[155])))
	dY = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[156])))
	m8 = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	cf = m.Env.X_PyDict_GetItem_KnownHash(m, m7, dY, m8)
	a = m.M
	if cf == 0 {
		goto cq
	}
	hb = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < hb {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = hb + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cf
	bo = cf
cs:
	he = 0
	z = Fn9665(m, ai, bo, he)
	a = m.M
	if z != 0 {
		goto ct
	}
	c3 = 0
	jX = g7
	jY = he
	jZ = c3
	j0 = ai
	j1 = c3
	j2 = c3
	j3 = c3
	j4 = bo
	goto aw
cu:
	fY = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[155])))
	dE = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[162])))
	ma = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	b6 = m.Env.X_PyDict_GetItem_KnownHash(m, l9, dE, ma)
	a = m.M
	if b6 == 0 {
		goto cv
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fZ {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = fZ + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b6
	bg = b6
cx:
	f2 = 0
	f3 = Fn9641(m, ah, bg)
	a = m.M
	if f2 <= f3 {
		goto cy
	}
	ew = ah
	ex = 364
	ey = f2
	ez = bg
	goto F
bW:
	l7 = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[163])))
	ah = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, d, l8)
	a = m.M
	if ah != 0 {
		goto cu
	}
	goto bX
cv:
	f0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f0 == 0 {
		goto aC
	}
	mb = m.G15
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = m.Env.PyErr_GivenExceptionMatches(m, f0, mc)
	a = m.M
	if md != 0 {
		goto cz
	}
	eq = ah
	er = d
	es = 364
	et = c
	eu = b + 56
	ev = 0
	goto G
aC:
	dF = Fn9486(m, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dF
	if dF != 0 {
		bg = dF
		goto cx
	}
	f1 = 0
	ew = ah
	ex = 364
	ey = f1
	ez = f1
	goto F
cz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aC
cy:
	f4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < f4 {
		goto aD
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = f5
	if f5 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aD:
	f6 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < f6 {
		goto aE
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = f7
	if f7 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aE:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f8
	if f3 == f8 {
		goto H
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+56))
	if ga == 0 {
		goto cA
	}
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+4))
	if gb != 0 {
		goto cB
	}
cA:
	me = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = me
	mf = m.G1
	mg = m.G13
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	mi = m.Env.PyErr_Format(m, mh, mf+52105, b+16)
	a = m.M
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dG
	i = d
	j = 365
	k = c
	l = dG
	n = dG
	goto a
cB:
	mj = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[164])))
	p = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, d, mk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	if p == 0 {
		gc = 0
		i = d
		j = 365
		k = c
		l = gc
		n = gc
		goto a
	}
	ml = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[165])))
	mm = m.G5
	if aM != mm {
		goto cC
	}
	mn = m.G5
	if p != mn {
		goto n
	}
	aN = 1
f:
	gi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gi {
		goto aF
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gj
	if gj != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aF:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gk
	if aN == gk {
		goto H
	}
	gl = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[155])))
	dL = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[166])))
	mB = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	b7 = m.Env.X_PyDict_GetItem_KnownHash(m, mA, dL, mB)
	a = m.M
	if b7 == 0 {
		goto cD
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gm {
		T = b7
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = gm + 1
	T = b7
aG:
	mF = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[167])))
	mG = *(*int32)(unsafe.Add(a, uint32(T)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(mG)+72))
	if gr == 0 {
		goto cE
	}
	mH = m.T0[gr].(func(*base.Module, int32, int32) int32)(m, T, gq)
	a = m.M
	y = mH
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	if y != 0 {
		goto cG
	}
	j6 = 367
	j7 = T
	goto av
n:
	ge = 365
	S = m.Env.PyObject_RichCompare(m, p, aM, int32(2))
	a = m.M
	if S != 0 {
		goto cH
	}
	eA = ge
	eB = 0
	eC = p
	goto E
cC:
	dH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	mo = m.G27
	if dH == mo {
		goto n
	}
	mp = m.G26
	if dH != mp {
		goto cI
	}
	if p != aM {
		goto n
	}
	aN = 1
	goto f
cI:
	mq = m.G32
	if dH != mq {
		goto n
	}
	if p == aM {
		aN = 1
		goto f
	}
	dI = *(*int32)(unsafe.Add(a, uint32(p)+8))
	mr = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if dI != mr {
		goto aH
	}
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+16)))
	if ms != mt {
		goto aH
	}
	dJ = 1
	if dI == dJ {
		aN = dJ
		goto f
	}
	gd = 16
	mu = m.Env.Memcmp(m, p+gd, aM+gd, dI)
	a = m.M
	if mu == 0 {
		aN = dJ
		goto f
	}
aH:
	aN = 0
	goto f
cH:
	mv = m.G11
	if S == mv {
		goto aI
	}
	mw = m.G12
	if S == mw {
		goto aI
	}
	mx = m.G5
	if S != mx {
		goto cJ
	}
aI:
	my = m.G11
	dK = base.B2i32(S == my)
cK:
	gf = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gf {
		goto aJ
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gg
	if gg != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aJ:
	gh = 0
	if dK < gh {
		eA = ge
		eB = gh
		eC = p
		goto E
	}
	aN = dK
	goto f
cJ:
	mz = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	dK = mz
	goto cK
cD:
	gn = m.Env.PyErr_Occurred(m)
	a = m.M
	if gn == 0 {
		goto cL
	}
	mC = m.G15
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	mE = m.Env.PyErr_GivenExceptionMatches(m, gn, mD)
	a = m.M
	if mE == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cL:
	gp = Fn9486(m, dL)
	a = m.M
	if gp == 0 {
		goto as
	}
	T = gp
	goto aG
cE:
	mI = m.Env.PyObject_GetAttr(m, T, gq)
	a = m.M
	y = mI
	goto cF
cG:
	gs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gs {
		goto aK
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gt
	if gt != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aK:
	gu = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[155])))
	dM = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[168])))
	mK = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	b8 = m.Env.X_PyDict_GetItem_KnownHash(m, mJ, dM, mK)
	a = m.M
	if b8 == 0 {
		goto cM
	}
	gv = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < gv {
		bh = b8
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = gv + 1
	bh = b8
aL:
	mO = *(*int32)(unsafe.Add(a, uint32(y)+4))
	mP = m.G28
	if mO == mP {
		goto cN
	}
	gC = -2147483646
	bi = 0
	gD = eY
	b9 = y
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bi
	aO = Fn9476(m, b9, gD, gC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aO
	if bi == 0 {
		goto M
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gE {
		goto M
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gF
	if gF != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
M:
	gG = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gG {
		goto aM
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gH
	if gH != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aM:
	gI = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < gI {
		goto aN
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = gJ
	if gJ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aN:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dO
	if aO != 0 {
		goto cP
	}
	jO = 367
	jP = dO
	goto aA
cM:
	gw = m.Env.PyErr_Occurred(m)
	a = m.M
	if gw == 0 {
		goto cQ
	}
	mL = m.G15
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	mN = m.Env.PyErr_GivenExceptionMatches(m, gw, mM)
	a = m.M
	if mN == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cQ:
	gx = Fn9486(m, dM)
	a = m.M
	if gx == 0 {
		goto az
	}
	bh = gx
	goto aL
cN:
	c0 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(y)+12))
	gy = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < gy {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = gy + 1
cR:
	gz = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < gz {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = gz + 1
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c0
	gA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gA {
		goto aO
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gB
	if gB != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aO:
	gC = 3
	bi = dN
	gD = b + 32
	b9 = c0
	goto cO
cP:
	t = m.Env.PySequence_List(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	if t == 0 {
		i = d
		j = 368
		k = c
		l = aO
		n = dO
		goto a
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gK {
		goto aP
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gL
	if gL != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aP:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dP
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[169])))
	mS = Fn9692(m, t, mR)
	a = m.M
	if mS == -1 {
		i = d
		j = 371
		k = c
		l = t
		n = dP
		goto a
	}
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[156])))
	aP = Fn9465(m, mU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aP
	if aP == 0 {
		i = d
		j = 372
		k = c
		l = t
		n = dP
		goto a
	}
	gM = 0
	aQ = Fn9665(m, c, aP, gM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	if aQ == 0 {
		bj = 0
		W = d
		X = 372
		Y = c
		Z = t
		aa = bj
		ab = gM
		Q = aP
		ac = bj
		ad = bj
		ae = bj
		af = bj
		ag = bj
		goto c
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gN {
		goto aQ
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gO
	if gO != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aQ:
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gP
	mV = Fn9692(m, t, aQ)
	a = m.M
	if mV == -1 {
		jT = 372
		jU = t
		jV = gP
		jW = aQ
		goto ax
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gQ {
		goto aR
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gR
	if gR != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aR:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dQ
	mW = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[170])))
	O = Fn9465(m, mX)
	a = m.M
	if O == 0 {
		i = d
		j = 375
		k = c
		l = t
		n = dQ
		goto a
	}
	mY = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[156])))
	bk = Fn9465(m, mZ)
	a = m.M
	if bk == 0 {
		bl = 0
		bO = b
		bP = bl
		bQ = d
		bR = q
		bS = 375
		bT = c
		bU = t
		bV = bl
		bW = bl
		bX = O
		bY = bl
		bZ = bl
		b0 = bl
		goto l
	}
	gS = 0
	ca = Fn9665(m, c, bk, gS)
	a = m.M
	if ca == 0 {
		cb = 0
		V = bk
		ap = d
		aq = 375
		ar = c
		as = t
		at = cb
		au = gS
		av = cb
		aw = O
		ax = cb
		ay = cb
		az = cb
		goto d
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gT {
		goto aS
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gU
	if gU != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aS:
	m0 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	m1 = m.G28
	if m0 == m1 {
		goto cT
	}
	aR = O
	cd = 0
	c1 = -2147483645
	c2 = eZ
N:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ca
	dT = Fn9476(m, aR, c2, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dT
	Fn9445(m, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	gZ = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < gZ {
		goto aT
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = g0
	if g0 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
aT:
	g1 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < g1 {
		goto aU
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = g2
	if g2 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aU:
	if dT != 0 {
		goto cU
	}
	i = d
	j = 375
	k = c
	l = t
	n = 0
	goto a
cT:
	bm = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bm
	cc = *(*int32)(unsafe.Add(a, uint32(O)+8))
	gV = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gV {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = gV + 1
cV:
	gW = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < gW {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = gW + 1
cW:
	dR = 4
	dS = b + 32
	gX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gX {
		aR = cc
		cd = bm
		c1 = dR
		c2 = dS
		goto N
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gY
	if gY != 0 {
		aR = cc
		cd = bm
		c1 = dR
		c2 = dS
		goto N
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	aR = cc
	cd = bm
	c1 = dR
	c2 = dS
	goto N
cU:
	aS = 0
	Fn9445(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS
	cT = b
	aA = d
	cU = dT
	aB = c
	aC = t
	aD = aS
	aE = aS
	aF = aS
	aG = aS
	aH = aS
	goto j
cn:
	g5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g5 == 0 {
		goto aV
	}
	m4 = m.G15
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	m6 = m.Env.PyErr_GivenExceptionMatches(m, g5, m5)
	a = m.M
	if m6 != 0 {
		goto cX
	}
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dV
	i = d
	j = 382
	k = c
	l = dV
	n = dV
	goto a
aV:
	dW = Fn9486(m, dU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dW
	if dW != 0 {
		bn = dW
		goto cp
	}
	g6 = 0
	i = d
	j = 382
	k = c
	l = g6
	n = g6
	goto a
cX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aV
cq:
	hc = m.Env.PyErr_Occurred(m)
	a = m.M
	if hc == 0 {
		goto aW
	}
	m9 = m.G15
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	nb = m.Env.PyErr_GivenExceptionMatches(m, hc, na)
	a = m.M
	if nb != 0 {
		goto cY
	}
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hd
	j8 = 382
	j9 = hd
	ka = ai
	goto au
aW:
	dZ = Fn9486(m, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dZ
	if dZ != 0 {
		bo = dZ
		goto cs
	}
	j6 = 382
	j7 = ai
	goto av
cY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aW
ct:
	hf = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hf {
		goto aX
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hg
	if hg != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aX:
	hh = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hh {
		goto aY
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hi
	if hi != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aY:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c4
	bp = m.Env.PyLong_FromLong(m, c4)
	a = m.M
	if bp == c4 {
		jN = c4
		goto aZ
	}
	hj = 0
	hk = Fn9693(m, bp, z)
	a = m.M
	if hj <= hk {
		goto cZ
	}
	kb = z
	kc = 382
	kd = hj
	ke = bp
	goto at
aZ:
	ct = 0
	cH = b
	cI = z
	cJ = d
	cK = q
	cL = 382
	cM = c
	cN = jN
	cO = ct
	cP = ct
	cQ = ct
	cR = ct
	cS = ct
	goto y
cZ:
	hl = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hl {
		goto a0
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = hm
	if hm != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
a0:
	if hk == 0 {
		goto c0
	}
	d0 = 0
	hn = m.Env.PyLong_FromLong(m, d0)
	a = m.M
	if hn == d0 {
		jN = d0
		goto aZ
	}
	nc = *(*int32)(unsafe.Add(a, uint32(z)))
	d1 = nc
	U = hn
c1:
	if 1073741823 < d1 {
		goto a1
	}
	hq = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hq
	if hq != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a1:
	cg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cg {
		e = U
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cg + 1
	if cg == 1073741823 {
		e = U
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cg
	if cg != 0 {
		e = U
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	e = U
o:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	hr = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hr {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hr + 1
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	hs = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nd
	ne = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	ht = 0
	c5 = m.Env.PyObject_VectorcallMethod(m, ne, b+32, int32(-2147483645), ht)
	a = m.M
	hu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hu {
		goto a2
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = hv
	if hv != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if c5 != 0 {
		goto c3
	}
	i = d
	j = 383
	k = c
	l = ht
	n = e
	goto a
c0:
	ho = *(*int32)(unsafe.Add(a, uint32(z)))
	if !(ho <= 1073741823) {
		e = z
		goto o
	}
	hp = ho + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = hp
	d1 = hp
	U = z
	goto c1
c3:
	hw = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < hw {
		goto a3
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = hx
	if hx != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	hy = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hy {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hy + 1
c4:
	hz = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[155])))
	d2 = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[161])))
	ng = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	ch = m.Env.X_PyDict_GetItem_KnownHash(m, nf, d2, ng)
	a = m.M
	if ch == 0 {
		goto c5
	}
	hA = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < hA {
		aj = ch
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = hA + 1
	aj = ch
a4:
	hD = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[155])))
	d3 = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[156])))
	nl = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	ci = m.Env.X_PyDict_GetItem_KnownHash(m, nk, d3, nl)
	a = m.M
	if ci == 0 {
		goto c6
	}
	hE = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < hE {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = hE + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ci
	bq = ci
c8:
	hJ = 0
	cj = Fn9667(m, aj, bq, hJ)
	a = m.M
	if cj != 0 {
		goto c9
	}
	c6 = 0
	W = d
	X = 384
	Y = c
	Z = c6
	aa = e
	ab = hJ
	Q = bq
	ac = aj
	ad = c6
	ae = c6
	af = c6
	ag = l0
	goto c
a5:
	jM = 0
	a2 = jM
	a3 = d
	a4 = jG
	a5 = c
	a6 = jH
	a7 = e
	a8 = jM
	a9 = jI
	ba = jJ
	bb = jK
	bc = jL
	bd = l0
	goto h
a6:
	cs = 0
	jG = 384
	jH = cs
	jI = cs
	jJ = cs
	jK = cs
	jL = cs
	goto a5
c5:
	hB = m.Env.PyErr_Occurred(m)
	a = m.M
	if hB == 0 {
		goto da
	}
	nh = m.G15
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	nj = m.Env.PyErr_GivenExceptionMatches(m, hB, ni)
	a = m.M
	if nj == 0 {
		goto a6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
da:
	hC = Fn9486(m, d2)
	a = m.M
	if hC == 0 {
		goto a6
	}
	aj = hC
	goto a4
c6:
	hF = m.Env.PyErr_Occurred(m)
	a = m.M
	if hF == 0 {
		goto a7
	}
	nm = m.G15
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = m.Env.PyErr_GivenExceptionMatches(m, hF, nn)
	a = m.M
	if no != 0 {
		goto db
	}
	hG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hG
	hH = 384
	hI = hG
dc:
	d5 = 0
	jG = hH
	jH = hI
	jI = aj
	jJ = d5
	jK = d5
	jL = d5
	goto a5
a7:
	d4 = Fn9486(m, d3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d4
	if d4 != 0 {
		bq = d4
		goto c8
	}
	hH = 384
	hI = 0
	goto dc
db:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a7
c9:
	hK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hK {
		goto a8
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hL
	if hL != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a8:
	hM = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hM {
		goto a9
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hN
	if hN != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
a9:
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hO
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cj
	np = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	f = m.Env.PyObject_VectorcallMethod(m, nq, b+32, int32(-2147483646), hO)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hP {
		goto ba
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = hQ
	if hQ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	hR = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < hR {
		goto bb
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = hS
	if hS != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
bb:
	if f == 0 {
		jO = 384
		jP = e
		goto aA
	}
	hT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hT {
		goto bc
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hU
	if hU != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bc:
	hV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hV {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hV + 1
dd:
	hW = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[155])))
	d6 = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[162])))
	ns = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	ck = m.Env.X_PyDict_GetItem_KnownHash(m, nr, d6, ns)
	a = m.M
	if ck == 0 {
		goto de
	}
	hX = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < hX {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = hX + 1
df:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ck
	cl = ck
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cl
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	g = m.Env.PyObject_VectorcallMethod(m, nx, b+32, int32(-2147483646), int32(0))
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hZ {
		goto bd
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = h0
	if h0 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bd:
	h1 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < h1 {
		goto be
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = h2
	if h2 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
be:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h3
	if g != 0 {
		goto dh
	}
	i = f
	j = 385
	k = c
	l = h3
	n = e
	goto a
bf:
	jF = 0
	B = b
	C = f
	D = q
	E = jC
	F = c
	G = jD
	H = e
	I = g
	J = jF
	K = jF
	L = jE
	goto b
bg:
	jC = jB
	jD = h4
	jE = 0
	goto bf
bh:
	jA = 0
	cH = b
	cI = jw
	cJ = f
	cK = q
	cL = jx
	cM = c
	cN = jy
	cO = e
	cP = g
	cQ = jA
	cR = jA
	cS = jz
	goto y
bi:
	jv = 0
	a2 = jv
	a3 = f
	a4 = jp
	a5 = c
	a6 = jq
	a7 = e
	a8 = g
	a9 = jv
	ba = jr
	bb = js
	bc = jt
	bd = ju
	goto h
bj:
	jo = 0
	jp = jk
	jq = jl
	jr = jo
	js = jo
	jt = jm
	ju = jn
	goto bi
O:
	jC = eo
	jD = ep
	jE = h
	goto bf
bk:
	cT = b
	aA = f
	cU = jg
	aB = c
	aC = 0
	aD = e
	aE = g
	aF = jh
	aG = ji
	aH = jj
	goto j
bl:
	eo = 392
	ep = jf
	goto O
P:
	W = f
	X = el
	Y = c
	Z = o
	aa = e
	ab = g
	Q = aX
	ac = em
	ad = 0
	ae = x
	af = h
	ag = en
	goto c
bm:
	B = b
	C = f
	D = q
	E = 399
	F = c
	G = o
	H = e
	I = g
	J = al
	K = x
	L = h
	goto b
di:
	n7 = m.G5
	je = *(*int32)(unsafe.Add(a, uint32(n7)))
	if 1073741823 < je {
		goto dj
	}
	n8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(n8))) = je + 1
dj:
	dd = 0
	Fn9445(m, dd)
	a = m.M
	n9 = m.G5
	jg = n9
	jh = dd
	ji = dd
	jj = dd
	goto bk
dk:
	iv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < iv {
		goto bn
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = iw
	if iw != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bn:
	nN = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[168])))
	cm = Fn9465(m, nO)
	a = m.M
	if cm != 0 {
		goto dl
	}
	cn = 0
	W = f
	X = 392
	Y = c
	Z = cn
	aa = e
	ab = g
	Q = A
	ac = cn
	ad = cn
	ae = cn
	af = h
	ag = cn
	goto c
bo:
	V = in
	ap = f
	aq = io
	ar = c
	as = 0
	at = e
	au = ip
	av = iq
	aw = ir
	ax = is
	ay = it
	az = iu
	goto d
de:
	hY = m.Env.PyErr_Occurred(m)
	a = m.M
	if hY == 0 {
		goto bp
	}
	nt = m.G15
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	nv = m.Env.PyErr_GivenExceptionMatches(m, hY, nu)
	a = m.M
	if nv != 0 {
		goto dm
	}
	eq = f
	er = f
	es = 385
	et = c
	eu = b + 52
	ev = e
	goto G
bp:
	d7 = Fn9486(m, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d7
	if d7 != 0 {
		cl = d7
		goto dg
	}
	br = 0
	in = f
	io = 385
	ip = br
	iq = br
	ir = br
	is = br
	it = br
	iu = br
	goto bo
dm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bp
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	h4 = 0
	ny = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[171])))
	h5 = Fn9694(m, g, nz)
	a = m.M
	if !(h4 <= h5) {
		jB = 386
		goto bg
	}
	if h5 == 0 {
		goto di
	}
	nA = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[156])))
	bs = Fn9465(m, nB)
	a = m.M
	if bs == 0 {
		jB = 388
		goto bg
	}
	h6 = 0
	bt = Fn9667(m, g, bs, h6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bt
	if bt == 0 {
		jw = bs
		jx = 388
		jy = h6
		jz = 0
		goto bh
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < h7 {
		goto bq
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = h8
	if h8 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bq:
	bu = 0
	h = Fn9629(m, f, bu, bu, b+60, b+52, bu, bu, bu)
	a = m.M
	if h == 0 {
		jk = 388
		jl = bu
		jm = 0
		jn = bt
		goto bj
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < h9 {
		goto br
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ia
	if ia != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
br:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d8
	ib = 389
	ic = m.Env.PyObject_Size(m, h)
	a = m.M
	if ic == -1 {
		eo = ib
		ep = d8
		goto O
	}
	aT = m.Env.PyLong_FromSsize_t(m, ic)
	a = m.M
	if aT == 0 {
		eo = ib
		ep = d8
		goto O
	}
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[156])))
	aU = Fn9465(m, nD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU
	if aU == 0 {
		jw = aT
		jx = 389
		jy = 0
		jz = h
		goto bh
	}
	id = 0
	ie = Fn9678(m, aT, aU)
	a = m.M
	if !(id <= ie) {
		d9 = 0
		a2 = aT
		a3 = f
		a4 = 389
		a5 = c
		a6 = id
		a7 = e
		a8 = g
		a9 = d9
		ba = d9
		bb = d9
		bc = h
		bd = aU
		goto h
	}
	ig = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ig {
		goto bs
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ih
	if ih != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bs:
	ii = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ii {
		goto bt
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ij
	if ij != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bt:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ea
	if ie == ea {
		goto dn
	}
	nE = m.G5
	ik = *(*int32)(unsafe.Add(a, uint32(nE)))
	if 1073741823 < ik {
		goto do
	}
	nF = m.G5
	*(*int32)(unsafe.Add(a, uint32(nF))) = ik + 1
do:
	eb = 0
	Fn9445(m, eb)
	a = m.M
	nG = m.G5
	jg = nG
	jh = eb
	ji = eb
	jj = h
	goto bk
dn:
	nH = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[166])))
	ak = Fn9465(m, nI)
	a = m.M
	if ak == 0 {
		jf = ea
		goto bl
	}
	nJ = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[167])))
	nK = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	im = *(*int32)(unsafe.Add(a, uint32(nK)+72))
	if im == 0 {
		goto dp
	}
	nL = m.T0[im].(func(*base.Module, int32, int32) int32)(m, ak, il)
	a = m.M
	A = nL
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	if A != 0 {
		goto dk
	}
	c7 = 0
	in = ak
	io = 392
	ip = g
	iq = c7
	ir = c7
	is = c7
	it = c7
	iu = h
	goto bo
dp:
	nM = m.Env.PyObject_GetAttr(m, ak, il)
	a = m.M
	A = nM
	goto dq
dl:
	nP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	nQ = m.G28
	if nP == nQ {
		goto dr
	}
	ed = 0
	iB = -2147483646
	co = A
	iC = eY
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cm
	w = Fn9476(m, co, iC, iB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	Fn9445(m, ed)
	a = m.M
	iD = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < iD {
		goto bu
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = iE
	if iE != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
bu:
	iF = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < iF {
		goto bv
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = iG
	if iG != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
bv:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ee
	if w == ee {
		jf = ee
		goto bl
	}
	nR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	nS = m.G20
	if nR != nS {
		goto bw
	}
	nT = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, w)
	a = m.M
	if nT == 0 {
		goto bw
	}
	ef = *(*int32)(unsafe.Add(a, uint32(w)))
	if ef <= 1073741823 {
		goto dt
	}
	c9 = ef
	o = w
bx:
	if 1073741823 < c9 {
		goto by
	}
	iI = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iI
	if iI != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
by:
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iJ
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[173])))
	aV = Fn9465(m, nW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aV
	if aV != 0 {
		goto du
	}
	B = b
	C = f
	D = q
	E = 393
	F = c
	G = o
	H = e
	I = g
	J = 0
	K = iJ
	L = h
	goto b
dr:
	c8 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ix = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < ix {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = ix + 1
dv:
	iy = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < iy {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = iy + 1
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c8
	iz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iz {
		goto bz
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iA
	if iA != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bz:
	ed = ec
	iB = 3
	co = c8
	iC = b + 32
	goto ds
bw:
	eg = m.Env.PySequence_List(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eg
	if eg != 0 {
		goto dx
	}
	jk = 392
	jl = 0
	jm = h
	jn = w
	goto bj
dt:
	iH = ef + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = iH
	c9 = iH
	o = w
	goto bx
dx:
	nU = *(*int32)(unsafe.Add(a, uint32(w)))
	c9 = nU
	o = eg
	goto bx
du:
	x = Fn9649(m, o, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	if x == 0 {
		da = 0
		W = f
		X = 393
		Y = c
		Z = o
		aa = e
		ab = g
		Q = aV
		ac = da
		ad = da
		ae = da
		af = h
		ag = da
		goto c
	}
	iK = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iK {
		goto bA
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = iL
	if iL != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bA:
	iM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iM
	nX = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[156])))
	aW = Fn9465(m, nY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW
	if aW == 0 {
		B = b
		C = f
		D = q
		E = 394
		F = c
		G = o
		H = e
		I = g
		J = iM
		K = x
		L = h
		goto b
	}
	iN = 0
	aX = Fn9667(m, g, aW, iN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aX
	if aX == 0 {
		jp = 394
		jq = o
		jr = iN
		js = x
		jt = h
		ju = aW
		goto bi
	}
	iO = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iO {
		goto bB
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = iP
	if iP != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bB:
	nZ = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[156])))
	aY = Fn9465(m, n0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY
	iQ = 394
	if aY == 0 {
		iR = 0
		el = iQ
		em = iR
		en = iR
		goto P
	}
	eh = 0
	bv = Fn9667(m, g, aY, eh)
	a = m.M
	if bv == eh {
		el = iQ
		em = eh
		en = aY
		goto P
	}
	iS = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < iS {
		goto bC
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = iT
	if iT != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bC:
	iU = 0
	bw = Fn9667(m, bv, x, iU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bw
	if bw == 0 {
		V = bv
		ap = f
		aq = 394
		ar = c
		as = o
		at = e
		au = g
		av = aX
		aw = iU
		ax = 0
		ay = x
		az = h
		goto d
	}
	iV = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < iV {
		goto bD
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = iW
	if iW != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bD:
	bx = 0
	al = Fn9629(m, f, bx, bx, b+56, b+52, bx, bx, bx)
	a = m.M
	if al == 0 {
		el = 394
		em = bx
		en = bw
		goto P
	}
	iX = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < iX {
		goto bE
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = iY
	if iY != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	iZ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < iZ {
		goto bF
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = i0
	if i0 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	n1 = Fn9692(m, o, al)
	a = m.M
	if n1 == -1 {
		B = b
		C = f
		D = q
		E = 395
		F = c
		G = o
		H = e
		I = g
		J = al
		K = x
		L = h
		goto b
	}
	i1 = 0
	by = Fn9667(m, e, g, i1)
	a = m.M
	if by == 0 {
		B = b
		C = f
		D = q
		E = 396
		F = c
		G = o
		H = e
		I = g
		J = al
		K = x
		L = h
		goto b
	}
	n2 = Fn9692(m, o, by)
	a = m.M
	if n2 == -1 {
		V = by
		ap = f
		aq = 396
		ar = c
		as = o
		at = e
		au = g
		av = i1
		aw = 0
		ax = al
		ay = x
		az = h
		goto d
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < i2 {
		goto bG
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = i3
	if i3 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bG:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ei
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[170])))
	P = Fn9465(m, n4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	if P == ei {
		goto bm
	}
	cp = Fn9667(m, e, g, 0)
	a = m.M
	if cp == 0 {
		W = f
		X = 399
		Y = c
		Z = o
		aa = e
		ab = g
		Q = P
		ac = 0
		ad = al
		ae = x
		af = h
		ag = ei
		goto c
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	n6 = m.G28
	if n5 == n6 {
		goto dy
	}
	aZ = P
	db = -2147483645
	dc = eZ
	cr = 0
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cp
	i8 = Fn9476(m, aZ, dc, db)
	a = m.M
	Fn9445(m, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	i9 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < i9 {
		goto bH
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = ja
	if ja != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
bH:
	jb = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jb {
		goto bI
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jc
	if jc != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bI:
	jd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jd
	if i8 == jd {
		goto bm
	}
	Fn9445(m, 0)
	a = m.M
	cT = b
	aA = f
	cU = i8
	aB = c
	aC = o
	aD = e
	aE = g
	aF = al
	aG = x
	aH = h
	goto j
dy:
	bz = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(P)+12))
	i4 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < i4 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = i4 + 1
dz:
	i5 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < i5 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = i5 + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bz
	ej = 4
	ek = b + 32
	i6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < i6 {
		aZ = bz
		db = ej
		dc = ek
		cr = cq
		goto Q
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = i7
	if i7 != 0 {
		aZ = bz
		db = ej
		dc = ek
		cr = cq
		goto Q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	aZ = bz
	db = ej
	dc = ek
	cr = cq
	goto Q
m:
	kE = *(*int32)(unsafe.Add(a, uint32(aI)+92))
	di = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = aK
	if di == 0 {
		goto R
	}
	kF = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < kF {
		goto R
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = kG
	if kG != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
R:
	if u == 0 {
		goto S
	}
	kH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < kH {
		goto S
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kI
	if kI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
S:
	kJ = 359
	eI = 0
	if v == eI {
		goto T
	}
	kK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kK {
		goto T
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kL
	if kL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	kM = 0
	i = eI
	j = kJ
	k = c
	l = kM
	n = kM
	goto a
bP:
	ob = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	km = *(*int32)(unsafe.Add(a, uint32(ob)+84))
	if km&67108864 == 0 {
		goto dB
	}
	oc = Fn9487(m, a1, ao)
	a = m.M
	eH = oc
bJ:
	if eH == 0 {
		goto m
	}
bK:
	kr = *(*int32)(unsafe.Add(a, uint32(aI)+88))
	ks = 0
	*(*int32)(unsafe.Add(a, uint32(aI)+88)) = ks
	if kr == ks {
		goto z
	}
	df = kr
	goto bQ
dB:
	od = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	oe = *(*int32)(unsafe.Add(a, uint32(od)+84))
	if -1 < oe {
		goto p
	}
	if -1 < km {
		goto p
	}
	of = *(*int32)(unsafe.Add(a, uint32(a1)+84))
	if of&1073741824 == 0 {
		goto p
	}
	og = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+87)))
	if og&64 == 0 {
		goto p
	}
	eE = *(*int32)(unsafe.Add(a, uint32(a1)+172))
	if eE == 0 {
		goto dC
	}
	kn = *(*int32)(unsafe.Add(a, uint32(eE)+8))
	if kn < 1 {
		goto m
	}
	ko = kn
	eF = eE + 16
dD:
	oh = *(*int32)(unsafe.Add(a, uint32(eF)))
	if oh == ao {
		goto bK
	}
	kp = ko + -1
	if kp == 0 {
		goto m
	}
	ko = kp
	eF = eF + 4
	goto dD
p:
	oj = m.Env.PyErr_GivenExceptionMatches(m, a1, ao)
	a = m.M
	eH = oj
	goto bJ
dC:
	eG = a1
dE:
	if eG == 0 {
		goto dF
	}
	kq = *(*int32)(unsafe.Add(a, uint32(eG)+128))
	if kq != ao {
		eG = kq
		goto dE
	}
	goto bK
dF:
	oi = m.G18
	eH = base.B2i32(ao == oi)
	goto bJ
T:
	kN = 0
	i = eI
	j = kJ
	k = c
	l = kN
	n = kN
	goto a
}
