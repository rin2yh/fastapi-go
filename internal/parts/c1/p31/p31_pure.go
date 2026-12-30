//go:build !arm64 && !amd64

package p31

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p30"
	"unsafe"
)

func Fn797(m *base.Module, l0 int32) int32 {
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
	c3 = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[0])))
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
	*(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[0]))) = l0
	bG = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[1]))) = bG
	bY = 0
	if bG != 0 {
		goto aU
	}
	c = b
	d = bY
	e = 1
a:
	pn = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[0])))
	if iy == 0 {
		goto aV
	}
	po = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[1])))
	if d^1|base.B2i32(pp == 0) != 0 {
		bX = iy
		goto aW
	}
	c0 = m.G1
	Fn814(m, c0+64106, e, c0+3294)
	a = m.M
	iz = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[0])))
	if iz == 0 {
		T = c
		goto g
	}
	bX = iz
aW:
	pq = m.G1
	*(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[0]))) = 0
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
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[0])))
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
	m.Env.PyErr_SetString(m, iH, iF+93848)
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
	c8 = m.Env.PyImport_AddModuleRef(m, c7+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[2]))) = c8
	if c8 == 0 {
		c = b
		d = bY
		e = 1
		goto a
	}
	c9 = m.G1
	da = m.Env.PyImport_AddModuleRef(m, c9+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[3]))) = da
	if da == 0 {
		c = b
		d = bY
		e = 1
		goto a
	}
	db = 0
	bZ = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[0])))
	iJ = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[2])))
	iK = m.Env.PyObject_SetAttrString(m, iI, bZ+76223, iJ)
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
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b1 + 64111
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b1 + 49329
	dc = b + 64
	iM = m.Env.PyOS_snprintf(m, dc, int32(200), b1+66380, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[4]))) = df
	if df == 0 {
		c = b
		d = de
		e = 1
		goto a
	}
	dg = 0
	dh = m.G1
	di = m.Env.PyBytes_FromStringAndSize(m, dh+95378, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[5]))) = di
	if di == 0 {
		c = b
		d = dg
		e = 1
		goto a
	}
	dj = 0
	dk = m.G1
	dl = m.Env.PyUnicode_FromStringAndSize(m, dk+95378, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[6]))) = dl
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
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(iP+117456+b4))))
	aI = dn
	bH = iQ | 65280
	av = b4 + 1
a2:
	if bH&1 == 0 {
		goto a3
	}
	iR = m.G1
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(iR+117456+av))))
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
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(iW+116944+bL))))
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
	dq = iT + 117456 + av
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
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(iU+117456+av+2))))
	b6 = av + 3
	bI = iV
	b7 = a5<<7&16256 + b5
	goto G
a6:
	pk = m.G1
	pl = m.G6
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	m.Env.PyErr_SetString(m, pm, pk+64509)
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
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(dy+117376+bO+80))))
	dA = m.Env.PyBytes_FromStringAndSize(m, a4+cc, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dy+818932+bO+720))) = dA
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
	*(*int32)(unsafe.Add(a, uint32(iZ+818932+bL+212))) = bN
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
	i1 = *(*int32)(unsafe.Add(a, uint32(i0+818932+cf)))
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
	*(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[7]))) = dJ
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
	i5 = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i5
	dK = 1
	a6 = m.Env.PyTuple_Pack(m, dK, b+16)
	a = m.M
	if a6 == 0 {
		goto bg
	}
	dL = m.G1
	dM = Fn798(m, 0, dL+641344, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[8]))) = dM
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
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[8])))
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
	ja = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[8])))
	dQ = Fn798(m, ja, cg+641432, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[9]))) = dQ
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
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[10])))
	if jd == 0 {
		goto bk
	}
	ch = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[0])))
	jf = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[11])))
	jg = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[12])))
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
	jj = m.Env.PyDict_GetItemString(m, ci, ji+64111)
	a = m.M
	if jj != 0 {
		goto bl
	}
	dR = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[0])))
	jl = m.Env.PyDict_SetItemString(m, ci, dR+64111, jk)
	a = m.M
	if jl < 0 {
		goto d
	}
bl:
	jm = Fn799(m)
	a = m.M
	if jm < 0 {
		goto d
	}
	jn = Fn800(m)
	a = m.M
	if jn < 0 {
		goto d
	}
	jo = Fn801(m)
	a = m.M
	if jo < 0 {
		goto d
	}
	jp = Fn802(m)
	a = m.M
	if jp < 0 {
		goto d
	}
	jq = Fn803(m)
	a = m.M
	if jq < 0 {
		goto d
	}
	jr = Fn804(m)
	a = m.M
	if jr < 0 {
		goto d
	}
	js = Fn805(m)
	a = m.M
	if js < 0 {
		goto d
	}
	jt = Fn806(m)
	a = m.M
	if jt < 0 {
		goto d
	}
	ju = Fn807(m)
	a = m.M
	if ju < 0 {
		goto d
	}
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[13])))
	cj = 0
	aJ = Fn808(m, jw, cj, cj)
	a = m.M
	if aJ == cj {
		goto d
	}
	dS = 0
	dT = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[1])))
	jy = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[13])))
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
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[14])))
	aK = Fn808(m, jB, ck, ck)
	a = m.M
	if aK == 0 {
		c = b
		d = dW
		e = 2
		goto a
	}
	dX = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[1])))
	jD = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[14])))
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
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[15])))
	aL = Fn808(m, jG, bP, bP)
	a = m.M
	if aL == 0 {
		c = b
		d = dW
		e = 3
		goto a
	}
	d0 = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[1])))
	jI = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[15])))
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
	jK = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jK
	cl = 1
	jL = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[17])))
	aw = Fn808(m, jL, b+64, cl)
	a = m.M
	if aw == 0 {
		c = b
		d = cl
		e = 4
		goto a
	}
	d4 = 4
	jM = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[16])))
	aM = Fn809(m, aw, d5)
	a = m.M
	if aM == 0 {
		J = aw
		K = d4
		L = bP
		goto e
	}
	d6 = 0
	jN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[1])))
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
	jQ = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jQ
	jR = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jR
	jS = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[20])))
	I = Fn808(m, jS, b+64, 2)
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
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[19])))
	bQ = 5
	ed = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[18])))
	aN = Fn809(m, I, ed)
	a = m.M
	if aN == 0 {
		aE = I
		aF = bQ
		goto h
	}
	ee = 0
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[1])))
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
	aO = Fn809(m, I, ec)
	a = m.M
	if aO == 0 {
		aE = I
		aF = bQ
		goto h
	}
	eh = 0
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[1])))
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
	jZ = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jZ
	cn = 1
	j0 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[22])))
	ax = Fn808(m, j0, b+64, cn)
	a = m.M
	if ax == 0 {
		c = b
		d = cn
		e = 6
		goto a
	}
	en = 6
	j1 = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[21])))
	aP = Fn809(m, ax, eo)
	a = m.M
	if aP == 0 {
		aE = ax
		aF = en
		goto h
	}
	ep = 0
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[1])))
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
	px = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = px
	j5 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j5
	py = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = pz
	eu = 7
	j6 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[14])))
	aQ = Fn808(m, j6, b+64, eu)
	a = m.M
	if aQ == 0 {
		c = b
		d = cn
		e = eu
		goto a
	}
	bR = m.G1
	pA = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = pA
	j7 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j7
	pB = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = pC
	co = 0
bo:
	ev = *(*int32)(unsafe.Add(a, uint32(b+64+co)))
	aR = Fn809(m, aQ, ev)
	a = m.M
	if aR == 0 {
		goto U
	}
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[1])))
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
	kb = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kb
	eC = 1
	kc = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[28])))
	ay = Fn808(m, kc, b+64, eC)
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
	eE = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[27])))
	aS = Fn809(m, ay, eE)
	a = m.M
	if aS == 0 {
		aE = ay
		aF = eD
		goto h
	}
	eF = 0
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[1])))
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
	kh = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kh
	eL = 1
	ki = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[30])))
	az = Fn808(m, ki, b+64, eL)
	a = m.M
	if az == 0 {
		c = b
		d = eL
		e = 18
		goto a
	}
	eM = 18
	kj = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[29])))
	aT = Fn809(m, az, eN)
	a = m.M
	if aT == 0 {
		aE = az
		aF = eM
		goto h
	}
	eO = 0
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[1])))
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
	kn = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kn
	eU = 1
	ko = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[32])))
	aA = Fn808(m, ko, b+64, eU)
	a = m.M
	if aA == 0 {
		c = b
		d = eU
		e = 19
		goto a
	}
	eV = 19
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[31])))
	aU = Fn809(m, aA, kq)
	a = m.M
	if aU == 0 {
		aE = aA
		aF = eV
		goto h
	}
	eW = 0
	eX = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[1])))
	ks = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[33])))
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
	ku = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ku
	n = 1
	kv = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[35])))
	aB = Fn808(m, kv, b+64, n)
	a = m.M
	if aB == 0 {
		c = b
		d = n
		e = 20
		goto a
	}
	e3 = 20
	kw = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[34])))
	aV = Fn809(m, aB, e4)
	a = m.M
	if aV == 0 {
		aE = aB
		aF = e3
		goto h
	}
	e5 = 0
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[1])))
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
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[25])))
	a8 = Fn810(m, kB)
	a = m.M
	if a8 == 0 {
		c = b
		d = n
		e = fa
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	kC = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kD
	aW = Fn811(m, a8, b+68, -2147483647)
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
	kE = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[1])))
	kF = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[36])))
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
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[14])))
	U = Fn810(m, kI)
	a = m.M
	if U == 0 {
		c = b
		d = n
		e = 26
		goto a
	}
	kJ = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[37])))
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
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[13])))
	V = Fn810(m, kO)
	a = m.M
	if V == 0 {
		f = 27
		g = 0
		h = r
		goto b
	}
	kP = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[38])))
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
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[13])))
	W = Fn810(m, kU)
	a = m.M
	if W == 0 {
		i = 28
		j = 0
		k = N
		l = r
		goto c
	}
	kV = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[27])))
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
	kZ = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[1])))
	k0 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[39])))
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
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[33])))
	X = Fn810(m, k3)
	a = m.M
	if X == 0 {
		c = b
		d = n
		e = 31
		goto a
	}
	k4 = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[40])))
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
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k9
	Y = Fn811(m, aY, b+68, -2147483647)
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
	lc = m.G10
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = m.Env.PyErr_Format(m, ld, lb+58379, b)
	a = m.M
	cX = Y
	goto l
bD:
	lf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[42])))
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
	s = Fn812(m, aZ)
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
	li = m.G31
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
	lk = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[1])))
	ll = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[43])))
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
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[19])))
	a0 = Fn810(m, lo)
	a = m.M
	if a0 == 0 {
		f = 35
		g = cr
		h = o
		goto b
	}
	fZ = 0
	lp = m.G30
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
	f3 = m.G30
	lr = m.Env.PyDict_SetItem(m, o, f3, f3)
	a = m.M
	if lr < f2 {
		f = bT
		g = f2
		h = o
		goto b
	}
	f4 = 0
	f5 = m.G31
	ls = m.Env.PyDict_SetItem(m, o, f5, f5)
	a = m.M
	if ls < f4 {
		f = bT
		g = f4
		h = o
		goto b
	}
	f6 = 0
	f7 = m.G47
	lt = m.Env.PyDict_SetItem(m, o, f7, f7)
	a = m.M
	if lt < f6 {
		f = bT
		g = f6
		h = o
		goto b
	}
	cs = 0
	f8 = m.G48
	lu = m.Env.PyDict_SetItem(m, o, f8, f8)
	a = m.M
	if lu < cs {
		f = bT
		g = cs
		h = o
		goto b
	}
	lv = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[16])))
	aD = Fn810(m, lw)
	a = m.M
	if aD == 0 {
		f = 40
		g = cs
		h = o
		goto b
	}
	lx = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[16])))
	a1 = Fn810(m, ly)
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
	lA = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[1])))
	lB = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[44])))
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
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[44])))
	aa = Fn810(m, lE)
	a = m.M
	if aa == 0 {
		c = b
		d = n
		e = 43
		goto a
	}
	lF = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[45])))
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
	t = Fn811(m, a2, b+68, -2147483648)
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
	lK = m.G31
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
	lM = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[1])))
	lN = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[46])))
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
	lP = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[47])))
	lQ = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[48])))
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
	lS = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[49])))
	lT = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[50])))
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
	lV = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[51])))
	lW = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[52])))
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
	lY = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[53])))
	lZ = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[54])))
	l1 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[1])))
	l2 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[55])))
	ac = Fn813(m, a9+641104, lY, lZ, l1, l2)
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
	l4 = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[1])))
	l5 = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[53])))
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
	l7 = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[56])))
	l8 = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[57])))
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
	ma = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[51])))
	mb = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[58])))
	mc = m.Env.PyDict_SetItem(m, u, ma, mb)
	a = m.M
	if mc < cw {
		f = cv
		g = cw
		h = u
		goto b
	}
	bb = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[59])))
	me = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[54])))
	mf = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[1])))
	mg = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[60])))
	ad = Fn813(m, bb+641120, md, me, mf, mg)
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
	mi = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[1])))
	mj = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[59])))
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
	ml = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[56])))
	mm = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[57])))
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
	mo = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[51])))
	mp = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[58])))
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
	mr = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[61])))
	ms = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[54])))
	mt = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[1])))
	mu = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[62])))
	ae = Fn813(m, bd+641136, mr, ms, mt, mu)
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
	mw = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[1])))
	mx = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[61])))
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
	mz = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[63])))
	mA = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[48])))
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
	mC = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[51])))
	mD = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[58])))
	mE = m.Env.PyDict_SetItem(m, w, mC, mD)
	a = m.M
	if mE < cA {
		f = cz
		g = cA
		h = w
		goto b
	}
	bf = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[64])))
	mG = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[54])))
	mH = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[1])))
	mI = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[65])))
	af = Fn813(m, bf+641152, mF, mG, mH, mI)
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
	mK = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[1])))
	mL = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[64])))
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
	mN = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[56])))
	mO = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[57])))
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
	mQ = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[51])))
	mR = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[58])))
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
	mT = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[66])))
	mU = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[54])))
	mV = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[1])))
	mW = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[67])))
	ag = Fn813(m, bh+641168, mT, mU, mV, mW)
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
	mY = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[1])))
	mZ = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[66])))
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
	m1 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[56])))
	m2 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[57])))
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
	m4 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[51])))
	m5 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[58])))
	m6 = m.Env.PyDict_SetItem(m, y, m4, m5)
	a = m.M
	if m6 < cE {
		f = cD
		g = cE
		h = y
		goto b
	}
	bj = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[68])))
	m8 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[54])))
	m9 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[1])))
	na = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[69])))
	ah = Fn813(m, bj+641184, m7, m8, m9, na)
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
	nc = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[1])))
	nd = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[68])))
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
	nf = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[56])))
	ng = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[48])))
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
	ni = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[51])))
	nj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[58])))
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
	nl = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[70])))
	nm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[54])))
	nn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[1])))
	no = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[71])))
	ai = Fn813(m, bl+641200, nl, nm, nn, no)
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
	nq = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[1])))
	nr = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[70])))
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
	nt = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[56])))
	nu = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[57])))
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
	nw = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[51])))
	nx = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[58])))
	ny = m.Env.PyDict_SetItem(m, A, nw, nx)
	a = m.M
	if ny < cI {
		f = cH
		g = cI
		h = A
		goto b
	}
	bn = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[72])))
	nA = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[54])))
	nB = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[1])))
	nC = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[73])))
	aj = Fn813(m, bn+641216, nz, nA, nB, nC)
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
	nE = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[1])))
	nF = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[72])))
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
	nH = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[56])))
	nI = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[48])))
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
	nK = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[51])))
	nL = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[58])))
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
	nN = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[74])))
	nO = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[54])))
	nP = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[1])))
	nQ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[75])))
	ak = Fn813(m, bp+641232, nN, nO, nP, nQ)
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
	nS = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[1])))
	nT = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[74])))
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
	nV = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[56])))
	nW = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[48])))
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
	nY = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[51])))
	nZ = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[58])))
	n0 = m.Env.PyDict_SetItem(m, C, nY, nZ)
	a = m.M
	if n0 < cM {
		f = cL
		g = cM
		h = C
		goto b
	}
	br = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[76])))
	n2 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[54])))
	n3 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[1])))
	n4 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[77])))
	al = Fn813(m, br+641248, n1, n2, n3, n4)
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
	n6 = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[1])))
	n7 = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[76])))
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
	n9 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[56])))
	oa = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[48])))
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
	oc = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[51])))
	od = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[58])))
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
	of = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[78])))
	og = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[54])))
	oh = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[1])))
	oi = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[79])))
	am = Fn813(m, bt+641264, of, og, oh, oi)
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
	ok = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[1])))
	ol = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[78])))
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
	on = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[56])))
	oo = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[48])))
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
	oq = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[51])))
	or = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[58])))
	os = m.Env.PyDict_SetItem(m, E, oq, or)
	a = m.M
	if os < cQ {
		f = cP
		g = cQ
		h = E
		goto b
	}
	bv = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[80])))
	ou = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[54])))
	ov = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[1])))
	ow = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[81])))
	an = Fn813(m, bv+641280, ot, ou, ov, ow)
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
	oy = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[1])))
	oz = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[80])))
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
	oB = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[82])))
	oC = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[48])))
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
	oE = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[51])))
	oF = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[58])))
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
	oH = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[83])))
	oI = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[54])))
	oJ = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[1])))
	oK = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[84])))
	ao = Fn813(m, bx+641296, oH, oI, oJ, oK)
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
	oM = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[1])))
	oN = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[83])))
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
	oP = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[47])))
	oQ = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[48])))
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
	oS = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[51])))
	oT = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[58])))
	oU = m.Env.PyDict_SetItem(m, G, oS, oT)
	a = m.M
	if oU < cU {
		f = cT
		g = cU
		h = G
		goto b
	}
	bz = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[85])))
	oW = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[54])))
	oX = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[1])))
	oY = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[86])))
	ap = Fn813(m, bz+641312, oV, oW, oX, oY)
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
	o0 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[1])))
	o1 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[85])))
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
	o3 = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[56])))
	o4 = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[48])))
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
	o6 = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[51])))
	o7 = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[58])))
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
	o9 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[87])))
	pa = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[54])))
	pb = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[1])))
	pc = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[88])))
	aq = Fn813(m, bB+641328, o9, pa, pb, pc)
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
	pe = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[1])))
	pf = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[87])))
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
	ph = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[1])))
	pi = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[89])))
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
	m.Env.PyErr_SetString(m, pu, ps+64106)
	a = m.M
	T = c
	goto g
aX:
	iC = 0
	goto aY
}
func Fn4704(m *base.Module, l0 int32) int32 {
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
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[90])))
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
	Fn4470(m, k9+62690, cw, k9+1187)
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
	eg = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[91])))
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
	ls = m.G9
	lt = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[92])))
	if ei == ls {
		goto bO
	}
	lu = m.G32
	if ei != lu {
		goto bP
	}
bO:
	lv = Fn4655(m, Z, ej)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = en + 18391
	ly = m.G4
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = m.Env.PyErr_Format(m, lz, en+95018, b)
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
	lB = m.G9
	lC = m.G1
	if eo == lB {
		goto bV
	}
	ep = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[93])))
	lD = m.G32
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
	lH = Fn4692(m, bf, ey, b+44, b+40, b+36, ez)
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
	lI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[94])))
	b7 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[95])))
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
	jR = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[96])))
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
	pD = m.G9
	pE = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[97])))
	if jV == pD {
		goto b3
	}
	pF = m.G32
	if jV != pF {
		goto b4
	}
b3:
	pG = Fn4655(m, R, jW)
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
	pN = m.G9
	pO = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[98])))
	if j2 == pN {
		goto b7
	}
	pP = m.G32
	if j2 != pP {
		goto b8
	}
b7:
	pQ = Fn4655(m, R, j3)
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
	pU = m.G10
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	m.Env.PyErr_SetString(m, pV, pT+55662)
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
	lE = m.G31
	if ev == lE {
		goto as
	}
	lF = m.G30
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
	eS = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[92])))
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
	lK = m.G15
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
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[99])))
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
	lS = m.G16
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	lU = m.Env.PyErr_Format(m, lT, lR+64208, b+16)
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
	lZ = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[94])))
	cM = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[95])))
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
	e1 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[100])))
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
	l2 = m.G15
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	l4 = m.Env.PyErr_GivenExceptionMatches(m, eZ, l3)
	a = m.M
	if l4 == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cm:
	e0 = Fn4473(m, cM)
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
	e5 = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[91])))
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
	md = m.G9
	me = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[101])))
	if e7 == md {
		goto cp
	}
	mf = m.G32
	if e7 != mf {
		goto cq
	}
cp:
	mg = Fn4655(m, ab, e8)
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
	mk = m.G10
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	m.Env.PyErr_SetString(m, ml, mj+55662)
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
	mn = m.G9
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
	fh = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[102])))
	mr = *(*int32)(unsafe.Add(a, uint32(S)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(mr)+64))
	if fi == cO {
		goto cv
	}
	ms = m.G1
	mt = m.Env.Py_EnterRecursiveCall(m, ms+12646)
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
	fp = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[91])))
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
	mC = m.G9
	mD = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[103])))
	if ft == mC {
		goto cA
	}
	mE = m.G32
	if ft != mE {
		goto cB
	}
cA:
	mF = Fn4655(m, ac, fu)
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
	mH = m.G30
	if fx == mH {
		goto cD
	}
	mI = m.G31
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
	mM = m.G30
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
	n7 = m.G9
	n8 = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[104])))
	if hp == n7 {
		goto cJ
	}
	n9 = m.G32
	if hp != n9 {
		goto cK
	}
cJ:
	oa = Fn4655(m, c, hq)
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
	mp = m.G9
	ca = Fn4463(m, mp, b+28, -2147483647, b9)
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
	mw = m.G14
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	m.Env.PyErr_SetString(m, mx, mv+45831)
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
	fN = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[91])))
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
	mV = m.G9
	mW = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[105])))
	if fP == mV {
		goto cR
	}
	mX = m.G32
	if fP != mX {
		goto cS
	}
cR:
	mY = Fn4655(m, ae, fQ)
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
	m0 = m.G30
	if fT == m0 {
		goto cU
	}
	m1 = m.G31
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
	m5 = m.G30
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
	Fn4440(m, aG)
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
	mO = m.G25
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = Fn4504(m, fK, mP)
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
	m7 = m.G25
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = Fn4504(m, f7, m8)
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
	nb = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[95])))
	at = Fn4462(m, nb)
	a = m.M
	if at == 0 {
		hl = 0
		hm = ci
		goto aX
	}
	nc = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[105])))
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
	gg = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[106])))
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
	gk = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[107])))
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
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[106])))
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
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[95])))
	au = Fn4462(m, ns)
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
	gC = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[108])))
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
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[109])))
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
	nI = m.G9
	nJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[110])))
	if gJ == nI {
		goto di
	}
	nK = m.G32
	if gJ != nK {
		goto dj
	}
di:
	nL = Fn4655(m, h, gK)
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
	gt = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[105])))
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
	gx = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[109])))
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
	Fn4440(m, o)
	a = m.M
	nN = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[111])))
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
	nR = m.G9
	nS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[98])))
	if gS == nR {
		goto du
	}
	nT = m.G32
	if gS != nT {
		goto dv
	}
du:
	nU = Fn4655(m, h, gT)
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
	aK = Fn4655(m, t, aJ)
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
	n6 = m.G21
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
	cl = Fn4463(m, bx, g9, g8, ak)
	a = m.M
	Fn4440(m, df)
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
	nY = m.G10
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	m.Env.PyErr_SetString(m, nZ, nX+55662)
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
	n2 = m.G9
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
	n4 = m.G9
	ck = Fn4463(m, n4, b+28, -2147483647, da)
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
	oe = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = oe
	of = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[113])))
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
	oc = m.G9
	z = Fn4463(m, oc, b+28, -2147483647, hr)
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
	og = m.G12
	if U == og {
		goto bi
	}
	oh = m.G11
	if U == oh {
		goto bi
	}
	oi = m.G5
	if U != oi {
		goto dK
	}
bi:
	oj = m.G12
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
	ok = m.G9
	ol = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[112])))
	if hJ == ok {
		goto dO
	}
	om = m.G32
	if hJ != om {
		goto dP
	}
dO:
	on = Fn4655(m, c, hK)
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
	oq = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[114])))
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
	os = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[115])))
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
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[115])))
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
	oy = m.G9
	oz = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[116])))
	if hV == oy {
		goto dT
	}
	oA = m.G32
	if hV != oA {
		goto dU
	}
dT:
	oB = Fn4655(m, c, hW)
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
	oD = m.G30
	if hZ == oD {
		goto dX
	}
	oE = m.G31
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
	oH = m.G30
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
	pk = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[94])))
	dD = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[95])))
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
	i0 = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[117])))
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
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[118])))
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
	oR = m.G9
	oS = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[119])))
	if ig == oR {
		goto eb
	}
	oT = m.G32
	if ig != oT {
		goto ec
	}
eb:
	oU = Fn4655(m, c, ih)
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
	Fn4440(m, av)
	a = m.M
	Fn4440(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dt
	oN = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[120])))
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
	oK = m.G25
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	oM = Fn4504(m, ia, oL)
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
	oW = m.G9
	oX = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[121])))
	if ij == oW {
		goto em
	}
	oY = m.G32
	if ij != oY {
		goto en
	}
em:
	oZ = Fn4655(m, c, ik)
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
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bn
	W = m.Env.PyObject_VectorcallMethod(m, o2, b+24, int32(-2147483646), int32(0))
	a = m.M
	Fn4440(m, l0)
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
	o3 = m.G9
	o4 = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[122])))
	if it == o3 {
		goto eq
	}
	o5 = m.G32
	if it != o5 {
		goto er
	}
eq:
	o6 = Fn4655(m, c, iu)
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
	pa = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[123])))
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
	pd = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[116])))
	pe = m.Env.PyDict_SetItem(m, u, pd, p)
	a = m.M
	if pe < iy {
		iR = iy
		goto bw
	}
	iz = 0
	pf = Fn4698(m, u, z)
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
	ph = m.G21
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
	cr = Fn4463(m, bA, iF, iG, u)
	a = m.M
	pj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn4440(m, pj)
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
	pm = m.G15
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	po = m.Env.PyErr_GivenExceptionMatches(m, iY, pn)
	a = m.M
	if po == 0 {
		goto aR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ey:
	iZ = Fn4473(m, dD)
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
	pw = m.G21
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
	aQ = Fn4463(m, bK, jd, jc, je)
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
	pX = m.G9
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
	j9 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[102])))
	p1 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ka = *(*int32)(unsafe.Add(a, uint32(p1)+64))
	if ka == j8 {
		goto eG
	}
	p2 = m.G1
	p3 = m.Env.Py_EnterRecursiveCall(m, p2+12646)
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
	pZ = m.G9
	dM = Fn4463(m, pZ, b6, -2147483647, dL)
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
	p6 = m.G14
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	m.Env.PyErr_SetString(m, p7, p5+45831)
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
func Fn5674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fw, m4, m5, m6, m7, fx, fy, m8, m9, fz, fA int64
	var na, b, eh, nb, ei, ej, fB, nc, nd, fC, ne, fD, nf, fE, ek, fF int32
	var ng, fG, nh, fH, el, fI, ni, fJ, nj, fK, em, nk, do, nl, nm, nn int32
	var dp, fL, fM, en, fN, no, dq, np, fO, nq, nr, ns, fP, nt, fQ, fR int32
	var bp, al, k, nu, fS, nv, nw, nx, ny, dr, nz, nA, nB, ds, fT, fU int32
	var dt, fV, fW, du, fX, fY, fZ, f0, f1, f2, f3, nC, eo, nD, ci, f4 int32
	var f5, nE, nF, nG, f6, am, nH, f7, nI, f8, nJ, nK, an, f9, ga, nL int32
	var gb, nM, gc, nN, nO, Z, gd, ge, nP, nQ, nR, nS, gf, gg, gh, gi int32
	var gj, gk, nT, dv, nU, ac, gl, gm, nV, nW, nX, gn, ao, nY, gp, nZ int32
	var gq, n0, n1, ap, gr, gs, n2, gt, n3, gu, n4, n5, aK, gv, gw, gx int32
	var n6, ep, n7, cj, gy, gz, n8, n9, oa, gA, aq, ob, gB, oc, gC, od int32
	var oe, ar, gD, gE, gF, of, gG, og, gH, oh, oi, dw, z, gI, gJ, bq int32
	var gK, gL, gM, gN, oj, ok, ol, gO, as, om, gP, on, gQ, oo, op, at int32
	var gR, gS, oq, gT, or, gU, os, ot, ck, gV, gW, gX, gY, gZ, h, g0 int32
	var ou, eq, ov, cl, g1, g2, ow, ox, oy, g3, au, oz, g4, oA, g5, oB int32
	var oC, br, g6, g7, g8, g9, dx, er, oD, oE, oF, ha, hb, oG, oH, aL int32
	var hc, hd, oI, oJ, g, he, hf, hg, aa, oK, oL, oM, ad, hh, hi, oN int32
	var oO, oP, hj, hk, dy, hl, hm, hn, f, oQ, oR, oS, ae, ho, hp, oT int32
	var oU, hq, oV, hr, i, W, hs, ht, oW, oX, oY, hu, oZ, hv, hw, hx int32
	var o0, o1, bs, hy, hz, aG, o2, o3, o4, aH, hA, dz, X, hB, hC, o5 int32
	var o6, o7, af, hD, hE, o8, o9, pa, hF, hG, es, av, hH, hI, pb, et int32
	var hJ, pc, pd, pe, pf, pg, ag, hK, eu, ph, pi, pj, hL, hM, pk, pl int32
	var hN, hO, hP, hQ, hR, aw, T, hS, hT, pm, pn, po, aI, hU, aM, ah int32
	var hV, hW, hX, pp, pq, hY, pr, hZ, bt, bu, h0, ps, pt, h1, pu, pv int32
	var h2, h3, h4, h5, h6, h7, cm, o, p, l, n, dA, d, dB, h8, pw int32
	var ev, px, cn, h9, ia, py, pz, pA, ib, ax, pB, ic, pC, id, pD, pE int32
	var ay, ie, ig, pF, pG, ew, ex, ih, ii, ij, ik, il, im, bv, co, j int32
	var in, io, ip, iq, ey, ir, is, pH, ez, it, pI, pJ, dC, iu, pK, pL int32
	var iv, iw, ix, dD, bw, pM, iy, u, eA, dE, eB, pN, pO, iz, iA, iB int32
	var c, q, A, r, v, s, w, t, pP, pQ, iC, pR, eC, iD, eD, iE int32
	var iF, eE, eF, iG, iH, pS, pT, pU, iI, iJ, iK, iL, pV, pW, cp, pX int32
	var pY, pZ, ai, iM, iN, p0, p1, p2, iO, iP, iQ, dF, iR, iS, e, az int32
	var iT, iU, iV, iW, iX, iY, p3, p4, bx, eG, iZ, i0, i1, p5, p6, p7 int32
	var p8, p9, qa, qb, qc, i2, i3, qd, by, i4, i5, i6, i7, eH, y, i8 int32
	var i9, qe, ja, qf, qg, qh, qi, cq, eI, jb, jc, qj, jd, qk, ql, qm int32
	var qn, qo, je, qp, jf, qq, cr, jg, qr, jh, eJ, bz, ji, jj, jk, jl int32
	var eK, eL, eM, jm, jn, aA, dG, jo, dH, qs, qt, jp, jq, jr, js, jt int32
	var qu, cs, qv, qw, eN, qx, qy, qz, qA, ju, aB, qB, qC, qD, qE, qF int32
	var eO, jv, jw, jx, jy, qG, qH, qI, qJ, jz, jA, jB, jC, jD, jE, dI int32
	var jF, aN, qK, jG, jH, jI, jJ, jK, jL, jM, dJ, qL, dK, jN, qM, qN int32
	var jO, qO, eP, qP, ct, jP, jQ, qQ, qR, qS, jR, aC, qT, jS, qU, jT int32
	var qV, qW, aj, dL, jU, jV, qX, qY, cu, qZ, q0, eQ, eR, jW, jX, jY int32
	var jZ, bA, cv, j0, j1, bB, j2, j3, j4, j5, j6, j7, eS, bC, j8, j9 int32
	var ka, q1, kb, kc, kd, bD, ke, kf, kg, kh, ki, dM, kj, q2, q3, kk int32
	var eT, eU, eV, kl, bE, eW, km, kn, ko, kp, q4, q5, bF, eX, kq, kr int32
	var ks, q6, q7, q8, q9, ra, rb, rc, rd, kt, dN, ku, re, rf, kv, kw int32
	var rg, bG, aD, kx, ky, kz, kA, rh, ri, rj, rk, B, eY, kB, kC, rl int32
	var cw, rm, rn, eZ, ro, rp, rq, aE, rr, rs, rt, ru, rv, e0, kD, kE int32
	var kF, dO, dP, dQ, kG, rw, cx, kH, kI, kJ, dR, kK, rx, ry, e1, e2 int32
	var e3, kL, cy, U, V, e4, e5, Y, kM, kN, kO, kP, kQ, kR, kS, kT int32
	var kU, aO, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, bH, k7 int32
	var ak, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm int32
	var ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC int32
	var lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS int32
	var lT, lU, e6, e7, e8, x, lV, lW, e9, fa, fb, fc, C, lX, lY, lZ int32
	var l4, l5, l6, l7, l8, l9, ma, mb, mc, md, me, mf, mg, mh, mi, bI int32
	var aJ, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, mj, mk, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo int32
	var fp, fq, fr, fs, ft, fu, fv, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, ml, mm, cz, cA, cB, cC int32
	var cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, dS, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9 int32
	var mn, mo, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, c7, c8, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int32
	var cc, cd, ce, cf, cg, ch, mp, mq, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, mr, ms, mt, mu, ea, eb, ab int32
	var D, E, F, G, H, I, J, K, L, N, O, P, Q, R, S, mv int32
	var c9, aF, da, ec, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, mw int32
	var mx, my, mz, mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM int32
	var mN, mO, mP, mQ, mR, mS, mT, mU, mV, ed, mW, mX, ee, mY, mZ, ef int32
	var m0, m1, eg, m2, m3, dm, dn int32
	var rz, rA float64
	_, _ = nn, nB
	fw = 0
	na = m.G0
	b = na - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fw
	eh = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = nb
	m4 = *(*int64)(unsafe.Add(a, uint32(eh)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(eh)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = m5
	if l3 == 0 {
		goto ai
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ei < 0 {
		goto v
	}
	if ei == 0 {
		goto ai
	}
	switch l2 {
	case 0:
		goto aj
	case 1:
		goto bM
	default:
	}
bN:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	dr = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dr + 53362
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dr + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dr + 95378
	nz = m.G10
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	nB = m.Env.PyErr_Format(m, nA, dr+94797, b)
	a = m.M
k:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ds == 0 {
		goto w
	}
	fT = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < fT {
		goto w
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = fU
	if fU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
w:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dt == 0 {
		goto x
	}
	fV = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < fV {
		goto x
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = fW
	if fW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
x:
	du = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if du == 0 {
		goto y
	}
	fX = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < fX {
		goto y
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = fY
	if fY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
y:
	fZ = m.G1
	Fn5477(m, fZ+53357, 279, fZ+3391)
	a = m.M
	dm = 0
	dn = b
l:
	m.G0 = dn + 144
	return dm
ak:
	if db == 0 {
		goto z
	}
	mw = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < mw {
		goto z
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = mx
	if mx != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
z:
	if dc == 0 {
		goto A
	}
	my = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < my {
		goto A
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = mz
	if mz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
A:
	if dd == 0 {
		goto B
	}
	mA = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < mA {
		goto B
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = mB
	if mB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
B:
	if de == 0 {
		goto C
	}
	mC = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < mC {
		goto C
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = mD
	if mD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
C:
	if df == 0 {
		goto D
	}
	mE = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < mE {
		goto D
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = mF
	if mF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
D:
	if dg == 0 {
		goto E
	}
	mG = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < mG {
		goto E
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = mH
	if mH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
E:
	if dh == 0 {
		goto F
	}
	mI = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < mI {
		goto F
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = mJ
	if mJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
F:
	if di == 0 {
		goto G
	}
	mK = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < mK {
		goto G
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = mL
	if mL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
G:
	if dj == 0 {
		goto H
	}
	mM = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < mM {
		goto H
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = mN
	if mN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
H:
	if dk == 0 {
		goto I
	}
	mO = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < mO {
		goto I
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = mP
	if mP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
I:
	if dl == 0 {
		goto J
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < mQ {
		goto J
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = mR
	if mR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
J:
	if da == 0 {
		goto K
	}
	mS = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < mS {
		goto K
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = mT
	if mT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
K:
	mU = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < mU {
		goto al
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = mV
	if mV != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
al:
	ed = *(*int32)(unsafe.Add(a, uint32(aF)+64))
	if ed == 0 {
		goto L
	}
	mW = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < mW {
		goto L
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = mX
	if mX != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
L:
	ee = *(*int32)(unsafe.Add(a, uint32(aF)+68))
	if ee == 0 {
		goto M
	}
	mY = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < mY {
		goto M
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = mZ
	if mZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
M:
	ef = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if ef == 0 {
		goto N
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < m0 {
		goto N
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = m1
	if m1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
N:
	eg = *(*int32)(unsafe.Add(a, uint32(aF)+76))
	if eg == 0 {
		dm = c9
		dn = aF
		goto l
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < m2 {
		dm = c9
		dn = aF
		goto l
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = m3
	if m3 != 0 {
		dm = c9
		dn = aF
		goto l
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
	dm = c9
	dn = aF
	goto l
a:
	mv = m.G1
	Fn5477(m, mv+53357, G, mv+3391)
	a = m.M
	c9 = 0
	aF = D
	da = E
	ec = F
	db = H
	dc = I
	dd = J
	de = K
	df = L
	dg = N
	dh = O
	di = P
	dj = Q
	dk = R
	dl = S
	goto ak
m:
	ab = 0
	D = b
	E = ea
	F = k
	G = eb
	H = ab
	I = ab
	J = ab
	K = ab
	L = ab
	N = ab
	O = ab
	P = ab
	Q = ab
	R = ab
	S = ab
	goto a
am:
	if f2 == 0 {
		goto bO
	}
	h = k
d:
	g0 = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[127])))
	eq = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[128])))
	ov = *(*int32)(unsafe.Add(a, uint32(eq)+12))
	cl = m.Env.X_PyDict_GetItem_KnownHash(m, ou, eq, ov)
	a = m.M
	if cl == 0 {
		goto bP
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < g1 {
		au = cl
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = g1 + 1
	au = cl
an:
	oz = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[129])))
	oA = *(*int32)(unsafe.Add(a, uint32(au)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(oA)+72))
	if g5 == 0 {
		goto bQ
	}
	oB = m.T0[g5].(func(*base.Module, int32, int32) int32)(m, au, g4)
	a = m.M
	br = oB
bR:
	if br != 0 {
		goto bS
	}
	e9 = au
	fa = h
	fb = 297
	fc = 0
ao:
	C = 0
	lX = e9
	lY = C
	lZ = C
	l4 = fa
	l5 = fb
	l6 = fc
	l7 = C
	l8 = C
	l9 = C
	ma = C
	mb = C
	mc = C
	md = C
	me = C
	mf = C
	mg = C
	mh = C
	mi = C
bT:
	bI = 0
	aJ = lX
	bJ = lY
	bK = lZ
	bL = l4
	bM = l5
	bN = l6
	bO = l7
	bP = l8
	bQ = l9
	bR = ma
	bS = mb
	bT = mc
	bU = md
	bV = me
	bW = mf
	bX = mg
	bY = mh
	bZ = mi
e:
	mj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < mj {
		goto ap
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = mk
	if mk != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ap:
	fd = bI
	fe = bO
	ff = bJ
	fg = bK
	fh = bL
	fi = bM
	fj = bN
	fk = bP
	fl = bQ
	fm = bR
	fn = bS
	fo = bT
	fp = bU
	fq = bV
	fr = bW
	fs = bX
	ft = bY
	fu = bZ
bU:
	fv = 0
	if fd == fv {
		cz = fe
		cA = fv
		cB = ff
		cC = fg
		cD = fh
		cE = fi
		cF = fj
		cG = fk
		cH = fl
		cI = fm
		cJ = fn
		cK = fo
		cL = fp
		cM = fq
		cN = fr
		cO = fs
		cP = ft
		cQ = fu
		goto O
	}
	aP = fd
	aQ = fe
	aR = fv
	aS = ff
	aT = fg
	aU = fh
	aV = fi
	aW = fj
	aX = fk
	aY = fl
	aZ = fm
	a0 = fn
	a1 = fo
	a2 = fp
	a3 = fq
	a4 = fr
	a5 = fs
	a6 = ft
	a7 = fu
n:
	ml = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ml {
		cz = aQ
		cA = aR
		cB = aS
		cC = aT
		cD = aU
		cE = aV
		cF = aW
		cG = aX
		cH = aY
		cI = aZ
		cJ = a0
		cK = a1
		cL = a2
		cM = a3
		cN = a4
		cO = a5
		cP = a6
		cQ = a7
		goto O
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = mm
	if mm != 0 {
		cz = aQ
		cA = aR
		cB = aS
		cC = aT
		cD = aU
		cE = aV
		cF = aW
		cG = aX
		cH = aY
		cI = aZ
		cJ = a0
		cK = a1
		cL = a2
		cM = a3
		cN = a4
		cO = a5
		cP = a6
		cQ = a7
		goto O
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	cz = aQ
	cA = aR
	cB = aS
	cC = aT
	cD = aU
	cE = aV
	cF = aW
	cG = aX
	cH = aY
	cI = aZ
	cJ = a0
	cK = a1
	cL = a2
	cM = a3
	cN = a4
	cO = a5
	cP = a6
	cQ = a7
O:
	if cz == 0 {
		cR = b
		cS = cA
		cT = cB
		cU = cC
		cV = cD
		cW = cE
		cX = cF
		cY = cG
		cZ = cH
		c0 = cI
		c1 = cJ
		c2 = cK
		c3 = cL
		c4 = cM
		c5 = cN
		c6 = cO
		c7 = cP
		c8 = cQ
		goto P
	}
	dS = cz
	dT = cA
	dU = cB
	dV = cC
	dW = cD
	dX = cE
	dY = cF
	dZ = cG
	d0 = cH
	d1 = cI
	d2 = cJ
	d3 = cK
	d4 = cL
	d5 = cM
	d6 = cN
	d7 = cO
	d8 = cP
	d9 = cQ
bV:
	mn = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < mn {
		cR = b
		cS = dT
		cT = dU
		cU = dV
		cV = dW
		cW = dX
		cX = dY
		cY = dZ
		cZ = d0
		c0 = d1
		c1 = d2
		c2 = d3
		c3 = d4
		c4 = d5
		c5 = d6
		c6 = d7
		c7 = d8
		c8 = d9
		goto P
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = mo
	if mo != 0 {
		cR = b
		cS = dT
		cT = dU
		cU = dV
		cV = dW
		cW = dX
		cX = dY
		cY = dZ
		cZ = d0
		c0 = d1
		c1 = d2
		c2 = d3
		c3 = d4
		c4 = d5
		c5 = d6
		c6 = d7
		c7 = d8
		c8 = d9
		goto P
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
	cR = b
	cS = dT
	cT = dU
	cU = dV
	cV = dW
	cW = dX
	cX = dY
	cY = dZ
	cZ = d0
	c0 = d1
	c1 = d2
	c2 = d3
	c3 = d4
	c4 = d5
	c5 = d6
	c6 = d7
	c7 = d8
	c8 = d9
P:
	if cT == 0 {
		a8 = cR
		a9 = cS
		ba = cU
		bb = cV
		bc = cW
		bd = cX
		be = cY
		bf = cZ
		bg = c0
		bh = c1
		bi = c2
		bj = c3
		bk = c4
		bl = c5
		bm = c6
		bn = c7
		bo = c8
		goto Q
	}
	b0 = cR
	b1 = cS
	b2 = cT
	b3 = cU
	b4 = cV
	b5 = cW
	b6 = cX
	b7 = cY
	b8 = cZ
	b9 = c0
	ca = c1
	cb = c2
	cc = c3
	cd = c4
	ce = c5
	cf = c6
	cg = c7
	ch = c8
R:
	mp = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < mp {
		a8 = b0
		a9 = b1
		ba = b3
		bb = b4
		bc = b5
		bd = b6
		be = b7
		bf = b8
		bg = b9
		bh = ca
		bi = cb
		bj = cc
		bk = cd
		bl = ce
		bm = cf
		bn = cg
		bo = ch
		goto Q
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = mq
	if mq != 0 {
		a8 = b0
		a9 = b1
		ba = b3
		bb = b4
		bc = b5
		bd = b6
		be = b7
		bf = b8
		bg = b9
		bh = ca
		bi = cb
		bj = cc
		bk = cd
		bl = ce
		bm = cf
		bn = cg
		bo = ch
		goto Q
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	a8 = b0
	a9 = b1
	ba = b3
	bb = b4
	bc = b5
	bd = b6
	be = b7
	bf = b8
	bg = b9
	bh = ca
	bi = cb
	bj = cc
	bk = cd
	bl = ce
	bm = cf
	bn = cg
	bo = ch
Q:
	if bo == 0 {
		goto S
	}
	mr = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < mr {
		goto S
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ms
	if ms != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
S:
	if ba == 0 {
		D = a8
		E = a9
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
		R = bm
		S = bn
		goto a
	}
	mt = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < mt {
		D = a8
		E = a9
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
		R = bm
		S = bn
		goto a
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = mu
	if mu != 0 {
		D = a8
		E = a9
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
		R = bm
		S = bn
		goto a
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	D = a8
	E = a9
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
	R = bm
	S = bn
	goto a
bW:
	f0 = 0
	f1 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if f0 <= f1 {
		f2 = f1
		goto am
	}
	ea = f0
	eb = 292
	goto m
T:
	nu = *(*int32)(unsafe.Add(a, uint32(b)+64))
	fS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fS {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = fS + 1
bX:
	nv = m.G12
	if k == nv {
		goto aq
	}
	nw = m.G11
	if k == nw {
		goto aq
	}
	nx = m.G5
	if k != nx {
		goto bW
	}
aq:
	ny = m.G12
	f2 = base.B2i32(k == ny)
	goto am
ai:
	if l2 != 1 {
		goto bN
	}
	en = *(*int32)(unsafe.Add(a, uint32(l1)))
	fN = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < fN {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = fN + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = en
	no = m.G11
	dq = *(*int32)(unsafe.Add(a, uint32(no)))
	if dq < 1073741824 {
		goto bZ
	}
	np = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = np
ar:
	nr = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nr
	ns = m.G5
	fP = *(*int32)(unsafe.Add(a, uint32(ns)))
	if 1073741823 < fP {
		goto b0
	}
	nt = m.G5
	*(*int32)(unsafe.Add(a, uint32(nt))) = fP + 1
b0:
	fQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fQ
	fR = m.G11
	bp = fR
	al = fR
	k = fQ
	goto T
v:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dp == 0 {
		goto k
	}
	fL = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < fL {
		goto k
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = fM
	if fM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
	goto k
aj:
	nc = m.G1
	nd = Fn5627(m, l3, l1+l2<<2, b+112, b+64, l2, ei, nc+53362)
	a = m.M
	if nd < 0 {
		goto v
	}
	fC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if fC != 0 {
		ek = fC
		goto b1
	}
	ne = m.G11
	fD = *(*int32)(unsafe.Add(a, uint32(ne)))
	if 1073741823 < fD {
		goto b2
	}
	nf = m.G11
	*(*int32)(unsafe.Add(a, uint32(nf))) = fD + 1
b2:
	fE = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fE
	ek = fE
b1:
	fF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if fF != 0 {
		el = fF
		goto b3
	}
	ng = m.G11
	fG = *(*int32)(unsafe.Add(a, uint32(ng)))
	if 1073741823 < fG {
		goto b4
	}
	nh = m.G11
	*(*int32)(unsafe.Add(a, uint32(nh))) = fG + 1
b4:
	fH = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fH
	el = fH
b3:
	fI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if fI != 0 {
		em = fI
		goto b5
	}
	ni = m.G5
	fJ = *(*int32)(unsafe.Add(a, uint32(ni)))
	if 1073741823 < fJ {
		goto b6
	}
	nj = m.G5
	*(*int32)(unsafe.Add(a, uint32(nj))) = fJ + 1
b6:
	fK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fK
	em = fK
b5:
	if l2 != 0 {
		bp = ek
		al = el
		k = em
		goto T
	}
	nk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if nk != 0 {
		bp = ek
		al = el
		k = em
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	do = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = do + 53362
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = do + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = do + 95378
	nl = m.G10
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	nn = m.Env.PyErr_Format(m, nm, do+94797, b+32)
	a = m.M
	goto v
bM:
	ej = *(*int32)(unsafe.Add(a, uint32(l1)))
	fB = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < fB {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = fB + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ej
	goto aj
bZ:
	fO = m.G11
	*(*int32)(unsafe.Add(a, uint32(fO))) = dq + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fO
	if dq == 1073741823 {
		goto ar
	}
	nq = m.G11
	*(*int32)(unsafe.Add(a, uint32(nq))) = dq + 2
	goto ar
as:
	ea = 0
	eb = 293
	goto m
at:
	e9 = lV
	fa = k
	fb = lW
	fc = 0
	goto ao
U:
	x = 0
	aP = e7
	aQ = x
	aR = x
	aS = x
	aT = x
	aU = k
	aV = e8
	aW = x
	aX = x
	aY = x
	aZ = x
	a0 = x
	a1 = x
	a2 = x
	a3 = x
	a4 = x
	a5 = x
	a6 = x
	a7 = x
	goto n
au:
	ea = 0
	eb = 294
	goto m
V:
	lV = e6
	lW = 294
	goto at
av:
	lU = 0
	bI = lD
	aJ = lE
	bJ = lU
	bK = lF
	bL = lG
	bM = lH
	bN = lI
	bO = lU
	bP = lJ
	bQ = lK
	bR = lL
	bS = lM
	bT = lN
	bU = lO
	bV = lP
	bW = lQ
	bX = lR
	bY = lS
	bZ = lT
	goto e
aw:
	lD = ln
	lE = lo
	lF = lp
	lG = lq
	lH = lr
	lI = ls
	lJ = lt
	lK = lu
	lL = lv
	lM = lw
	lN = lx
	lO = ly
	lP = lz
	lQ = lA
	lR = lB
	lS = lC
	lT = 0
	goto av
ax:
	lm = 0
	ln = k8
	lo = k9
	lp = lm
	lq = la
	lr = lb
	ls = lc
	lt = ld
	lu = le
	lv = lf
	lw = lg
	lx = lh
	ly = li
	lz = lj
	lA = lk
	lB = ll
	lC = lm
	goto aw
ay:
	ak = 0
	k8 = k7
	k9 = aK
	la = k
	lb = gD
	lc = ak
	ld = ak
	le = ak
	lf = ak
	lg = ak
	lh = ak
	li = ak
	lj = ak
	lk = ak
	ll = ak
	goto ax
az:
	ea = 0
	eb = 296
	goto m
aA:
	bH = 0
	dS = kV
	dT = bH
	dU = bH
	dV = bH
	dW = kW
	dX = kX
	dY = kY
	dZ = kZ
	d0 = k0
	d1 = k1
	d2 = k2
	d3 = k3
	d4 = k4
	d5 = k5
	d6 = k6
	d7 = bH
	d8 = bH
	d9 = bH
	goto bV
aB:
	aO = 0
	kV = kQ
	kW = kR
	kX = kS
	kY = kT
	kZ = kU
	k0 = aO
	k1 = aO
	k2 = aO
	k3 = aO
	k4 = aO
	k5 = aO
	k6 = aO
	goto aA
aC:
	kQ = kM
	kR = kN
	kS = kO
	kT = kP
	kU = 0
	goto aB
bO:
	f3 = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[127])))
	eo = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[130])))
	nD = *(*int32)(unsafe.Add(a, uint32(eo)+12))
	ci = m.Env.X_PyDict_GetItem_KnownHash(m, nC, eo, nD)
	a = m.M
	if ci == 0 {
		goto b8
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < f4 {
		am = ci
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = f4 + 1
	am = ci
aD:
	nH = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[131])))
	nI = *(*int32)(unsafe.Add(a, uint32(am)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(nI)+72))
	if f8 == 0 {
		goto b9
	}
	nJ = m.T0[f8].(func(*base.Module, int32, int32) int32)(m, am, f7)
	a = m.M
	an = nJ
ca:
	if an != 0 {
		goto cb
	}
	lV = am
	lW = 293
	goto at
b8:
	f5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f5 == 0 {
		goto cc
	}
	nE = m.G15
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	nG = m.Env.PyErr_GivenExceptionMatches(m, f5, nF)
	a = m.M
	if nG == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	f6 = Fn5484(m, eo)
	a = m.M
	if f6 == 0 {
		goto as
	}
	am = f6
	goto aD
b9:
	nK = m.Env.PyObject_GetAttr(m, am, f7)
	a = m.M
	an = nK
	goto ca
cb:
	f9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f9 {
		goto aE
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ga
	if ga != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aE:
	nL = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[132])))
	nM = *(*int32)(unsafe.Add(a, uint32(an)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(nM)+72))
	if gc == 0 {
		goto cd
	}
	nN = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, an, gb)
	a = m.M
	Z = nN
ce:
	if Z != 0 {
		goto cf
	}
	e7 = an
	e8 = 293
	goto U
cd:
	nO = m.Env.PyObject_GetAttr(m, an, gb)
	a = m.M
	Z = nO
	goto ce
cf:
	gd = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gd {
		goto aF
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ge
	if ge != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aF:
	nP = m.G12
	if Z == nP {
		goto aG
	}
	nQ = m.G11
	if Z == nQ {
		goto aG
	}
	nR = m.G5
	if Z != nR {
		goto cg
	}
aG:
	nS = m.G12
	gh = base.B2i32(Z == nS)
ch:
	gi = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gi {
		goto aH
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gj
	if gj != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aH:
	gk = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[127])))
	dv = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[130])))
	nU = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, nT, dv, nU)
	a = m.M
	if gh == 0 {
		goto ci
	}
	if ac == 0 {
		goto cj
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gl {
		ao = ac
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = gl + 1
	ao = ac
aI:
	nY = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[131])))
	nZ = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(nZ)+72))
	if gq == 0 {
		goto ck
	}
	n0 = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, ao, gp)
	a = m.M
	ap = n0
cl:
	if ap == 0 {
		e6 = ao
		goto V
	}
	gr = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gr {
		goto aJ
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gs
	if gs != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aJ:
	n2 = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[133])))
	n3 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(n3)+72))
	if gu == 0 {
		goto cm
	}
	n4 = m.T0[gu].(func(*base.Module, int32, int32) int32)(m, ap, gt)
	a = m.M
	aK = n4
cn:
	if aK != 0 {
		goto co
	}
	e7 = ap
	e8 = 294
	goto U
cg:
	gf = 0
	gg = m.Env.PyObject_IsTrue(m, Z)
	a = m.M
	if gf <= gg {
		gh = gg
		goto ch
	}
	e9 = Z
	fa = k
	fb = 293
	fc = gf
	goto ao
aK:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = gZ
	goto d
ci:
	if ac == 0 {
		goto cp
	}
	gM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gM {
		as = ac
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = gM + 1
	as = ac
aL:
	om = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[131])))
	on = *(*int32)(unsafe.Add(a, uint32(as)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(on)+72))
	if gQ == 0 {
		goto cq
	}
	oo = m.T0[gQ].(func(*base.Module, int32, int32) int32)(m, as, gP)
	a = m.M
	at = oo
cr:
	if at != 0 {
		goto cs
	}
	kM = as
	kN = k
	kO = 296
	kP = 0
	goto aC
cj:
	gm = m.Env.PyErr_Occurred(m)
	a = m.M
	if gm == 0 {
		goto ct
	}
	nV = m.G15
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	nX = m.Env.PyErr_GivenExceptionMatches(m, gm, nW)
	a = m.M
	if nX == 0 {
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ct:
	gn = Fn5484(m, dv)
	a = m.M
	if gn == 0 {
		goto au
	}
	ao = gn
	goto aI
ck:
	n1 = m.Env.PyObject_GetAttr(m, ao, gp)
	a = m.M
	ap = n1
	goto cl
cm:
	n5 = m.Env.PyObject_GetAttr(m, ap, gt)
	a = m.M
	aK = n5
	goto cn
co:
	gv = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gv {
		goto aM
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gw
	if gw != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aM:
	gx = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[127])))
	ep = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[130])))
	n7 = *(*int32)(unsafe.Add(a, uint32(ep)+12))
	cj = m.Env.X_PyDict_GetItem_KnownHash(m, n6, ep, n7)
	a = m.M
	if cj == 0 {
		goto cu
	}
	gy = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < gy {
		aq = cj
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = gy + 1
	aq = cj
aN:
	ob = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[131])))
	oc = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(oc)+72))
	if gC == 0 {
		goto cv
	}
	od = m.T0[gC].(func(*base.Module, int32, int32) int32)(m, aq, gB)
	a = m.M
	ar = od
cw:
	gD = 294
	if ar == 0 {
		k7 = aq
		goto ay
	}
	gE = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gE {
		goto aO
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gF
	if gF != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aO:
	of = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[132])))
	og = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(og)+72))
	if gH == 0 {
		goto cx
	}
	oh = m.T0[gH].(func(*base.Module, int32, int32) int32)(m, ar, gG)
	a = m.M
	dw = oh
cy:
	if dw != 0 {
		goto cz
	}
	z = 0
	lX = aK
	lY = z
	lZ = z
	l4 = k
	l5 = gD
	l6 = z
	l7 = ar
	l8 = z
	l9 = z
	ma = z
	mb = z
	mc = z
	md = z
	me = z
	mf = z
	mg = z
	mh = z
	mi = z
	goto bT
cu:
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz == 0 {
		goto cA
	}
	n8 = m.G15
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	oa = m.Env.PyErr_GivenExceptionMatches(m, gz, n9)
	a = m.M
	if oa == 0 {
		e6 = aK
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cA:
	gA = Fn5484(m, ep)
	a = m.M
	if gA == 0 {
		e6 = aK
		goto V
	}
	aq = gA
	goto aN
cv:
	oe = m.Env.PyObject_GetAttr(m, aq, gB)
	a = m.M
	ar = oe
	goto cw
cx:
	oi = m.Env.PyObject_GetAttr(m, ar, gG)
	a = m.M
	dw = oi
	goto cy
cz:
	gI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gI {
		goto aP
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gJ
	if gJ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aP:
	bq = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bq == 0 {
		k7 = dw
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(bq)+20)) = dw
	*(*int32)(unsafe.Add(a, uint32(bq)+16)) = aK
	gK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gK {
		h = bq
		goto d
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gL
	if gL == 0 {
		gZ = bq
		goto aK
	}
	h = bq
	goto d
cp:
	gN = m.Env.PyErr_Occurred(m)
	a = m.M
	if gN == 0 {
		goto cB
	}
	oj = m.G15
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	ol = m.Env.PyErr_GivenExceptionMatches(m, gN, ok)
	a = m.M
	if ol == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cB:
	gO = Fn5484(m, dv)
	a = m.M
	if gO == 0 {
		goto az
	}
	as = gO
	goto aL
cq:
	op = m.Env.PyObject_GetAttr(m, as, gP)
	a = m.M
	at = op
	goto cr
cs:
	gR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gR {
		goto aQ
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gS
	if gS != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aQ:
	oq = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[133])))
	or = *(*int32)(unsafe.Add(a, uint32(at)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(or)+72))
	if gU == 0 {
		goto cC
	}
	os = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, at, gT)
	a = m.M
	ck = os
cD:
	if ck != 0 {
		goto cE
	}
	e7 = at
	e8 = 296
	goto U
cC:
	ot = m.Env.PyObject_GetAttr(m, at, gT)
	a = m.M
	ck = ot
	goto cD
cE:
	gV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gV {
		goto aR
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gW
	if gW != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aR:
	gX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gX {
		h = ck
		goto d
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gY
	if gY != 0 {
		h = ck
		goto d
	}
	gZ = ck
	goto aK
W:
	Y = 0
	D = b
	E = Y
	F = h
	G = 297
	H = Y
	I = Y
	J = Y
	K = Y
	L = Y
	N = Y
	O = Y
	P = Y
	Q = Y
	R = Y
	S = Y
	goto a
bP:
	g2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g2 == 0 {
		goto cF
	}
	ow = m.G15
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	oy = m.Env.PyErr_GivenExceptionMatches(m, g2, ox)
	a = m.M
	if oy == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cF:
	g3 = Fn5484(m, eq)
	a = m.M
	if g3 == 0 {
		goto W
	}
	au = g3
	goto an
bQ:
	oC = m.Env.PyObject_GetAttr(m, au, g4)
	a = m.M
	br = oC
	goto bR
bS:
	g6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < g6 {
		goto aS
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = g7
	if g7 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	g8 = b + 116
	g9 = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[134])))
	er = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	oD = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[135])))
	if er != oD {
		goto cG
	}
	ha = 24
cH:
	hb = *(*int32)(unsafe.Add(a, uint32(dx+ha)))
	if hb == 0 {
		goto aT
	}
	oG = m.T0[hb].(func(*base.Module, int32, int32, int32, int32) int32)(m, dx, g8, -2147483646, 0)
	a = m.M
	aL = oG
cI:
	hc = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hc {
		goto aU
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hd
	if hd != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aU:
	if aL == 0 {
		goto W
	}
	oI = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[136])))
	g = m.Env.PyUnicode_Join(m, oJ, aL)
	a = m.M
	if g != 0 {
		goto cJ
	}
	kM = aL
	kN = h
	kO = 297
	kP = 0
	goto aC
aT:
	oH = m.Env.PyObject_VectorcallDict(m, dx, g8, int32(-2147483646), int32(0))
	a = m.M
	aL = oH
	goto cI
cG:
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(er)+85)))
	if oE&8 == 0 {
		goto aT
	}
	oF = *(*int32)(unsafe.Add(a, uint32(er)+28))
	ha = oF
	goto cH
cJ:
	he = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < he {
		goto aV
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hf
	if hf != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aV:
	hg = m.Env.PyObject_Size(m, h)
	a = m.M
	if hg == -1 {
		aa = 0
		D = b
		E = aa
		F = h
		G = 298
		H = g
		I = aa
		J = aa
		K = aa
		L = aa
		N = aa
		O = aa
		P = aa
		Q = aa
		R = aa
		S = aa
		goto a
	}
	if hg < 2 {
		goto cK
	}
	oK = m.G5
	if g != oK {
		ad = g
		goto cL
	}
	oL = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[137])))
	ad = oM
cL:
	hh = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hh {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = hh + 1
cM:
	hi = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = oN
	oO = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = oO
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ad
	oP = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	hj = 2
	hk = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	dy = Fn5675(m, b+132, 3, oP+hj, hk<<25>>31+int32(uint32(hk)>>(uint(hj)%32))&7)
	a = m.M
	if dy != 0 {
		goto cN
	}
	kQ = ad
	kR = h
	kS = 298
	kT = g
	kU = 0
	goto aB
f:
	oQ = m.G5
	if g != oQ {
		ae = g
		goto cO
	}
	oR = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[137])))
	ae = oS
cO:
	ho = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ho {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ho + 1
cP:
	hp = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = oT
	oU = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = oU
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ae
	hq = 3
	oV = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	hr = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	i = Fn5675(m, b+132, hq, oV+hq, hr<<25>>31+int32(uint32(hr)>>2)&7)
	a = m.M
	if i != 0 {
		goto cQ
	}
	W = 0
	b0 = b
	b1 = W
	b2 = ae
	b3 = W
	b4 = h
	b5 = 299
	b6 = g
	b7 = f
	b8 = W
	b9 = W
	ca = W
	cb = W
	cc = W
	cd = W
	ce = W
	cf = W
	cg = W
	ch = W
	goto R
cK:
	hn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hn {
		f = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = hn + 1
	f = g
	goto f
cN:
	hl = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hl {
		f = dy
		goto f
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hm
	if hm != 0 {
		f = dy
		goto f
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	f = dy
	goto f
cQ:
	hs = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hs {
		goto aW
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ht
	if ht != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aW:
	oW = m.G5
	oX = m.G11
	oY = m.G12
	hu = base.B2i32(al == oY) | (base.B2i32(al == oX) | base.B2i32(al == oW))
	if hu != 1 {
		goto cR
	}
	oZ = m.G12
	hx = base.B2i32(al == oZ)
cS:
	if hx == 0 {
		goto cT
	}
	o0 = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[141])))
	bs = m.Env.PyUnicode_Concat(m, i, o1)
	a = m.M
	if bs != 0 {
		goto cU
	}
	hy = 0
	hz = 301
cV:
	aG = 0
	D = b
	E = hy
	F = h
	G = hz
	H = g
	I = f
	J = i
	K = aG
	L = aG
	N = aG
	O = aG
	P = aG
	Q = aG
	R = aG
	S = aG
	goto a
X:
	dA = 0
	d = m.Env.PyList_New(m, dA)
	a = m.M
	if d != 0 {
		goto cW
	}
	dB = 0
	D = b
	E = dA
	F = h
	G = 311
	H = g
	I = f
	J = i
	K = o
	L = p
	N = l
	O = n
	P = dB
	Q = dB
	R = dB
	S = dB
	goto a
cT:
	pe = m.G5
	if g != pe {
		ag = g
		goto cX
	}
	pf = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[137])))
	ag = pg
cX:
	hK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hK {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = hK + 1
cY:
	eu = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ph
	pi = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = pi
	pj = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = pj
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	hL = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	hM = 5
	pk = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	pl = *(*int32)(unsafe.Add(a, uint32(i)+8))
	hN = *(*int32)(unsafe.Add(a, uint32(i)+16))
	hO = 25
	hP = 31
	hQ = 2
	hR = 7
	aw = Fn5675(m, b+112, hM, pk+pl+hM, hN<<(uint(hO)%32)>>(uint(hP)%32)+int32(uint32(hN)>>(uint(hQ)%32))&hR|(hL<<(uint(hO)%32)>>(uint(hP)%32)+int32(uint32(hL)>>(uint(hQ)%32))&hR))
	a = m.M
	if aw != 0 {
		goto cZ
	}
	T = 0
	aP = ag
	aQ = T
	aR = T
	aS = T
	aT = T
	aU = h
	aV = 306
	aW = g
	aX = f
	aY = i
	aZ = T
	a0 = T
	a1 = T
	a2 = T
	a3 = T
	a4 = T
	a5 = T
	a6 = T
	a7 = T
	goto n
cU:
	o2 = m.G5
	if f != o2 {
		aH = f
		goto c0
	}
	o3 = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[137])))
	aH = o4
c0:
	hA = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hA {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = hA + 1
c1:
	dz = m.Env.PyUnicode_Concat(m, bs, aH)
	a = m.M
	if dz != 0 {
		goto c2
	}
	X = 0
	aP = aH
	aQ = X
	aR = X
	aS = X
	aT = X
	aU = h
	aV = 302
	aW = g
	aX = f
	aY = i
	aZ = bs
	a0 = X
	a1 = X
	a2 = X
	a3 = X
	a4 = X
	a5 = X
	a6 = X
	a7 = X
	goto n
cR:
	hv = 0
	hw = m.Env.PyObject_IsTrue(m, al)
	a = m.M
	if hv <= hw {
		hx = hw
		goto cS
	}
	hy = hv
	hz = 300
	goto cV
c2:
	hB = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hB {
		goto aX
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hC
	if hC != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aX:
	o5 = m.G5
	if f != o5 {
		af = f
		goto c3
	}
	o6 = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[137])))
	af = o7
c3:
	hD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hD {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = hD + 1
c4:
	hE = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o8
	o9 = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = o9
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = af
	pa = *(*int32)(unsafe.Add(a, uint32(af)+8))
	hF = 7
	hG = *(*int32)(unsafe.Add(a, uint32(af)+16))
	es = Fn5675(m, b+132, 3, pa+hF, hG<<25>>31+int32(uint32(hG)>>2)&hF)
	a = m.M
	if es == 0 {
		av = 0
		b0 = b
		b1 = av
		b2 = af
		b3 = av
		b4 = h
		b5 = 303
		b6 = g
		b7 = f
		b8 = i
		b9 = bs
		ca = dz
		cb = av
		cc = av
		cd = av
		ce = av
		cf = av
		cg = av
		ch = av
		goto R
	}
	hH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hH {
		goto aY
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hI
	if hI != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aY:
	pb = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[146])))
	hJ = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < hJ {
		o = bs
		p = dz
		l = es
		n = et
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = hJ + 1
	pc = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[146])))
	o = bs
	p = dz
	l = es
	n = pd
	goto X
cZ:
	hS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hS {
		goto aZ
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hT
	if hT != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aZ:
	pm = m.G5
	if f != pm {
		aI = f
		goto c5
	}
	pn = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[137])))
	aI = po
c5:
	hU = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hU {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = hU + 1
c6:
	aM = m.Env.PyUnicode_Concat(m, aw, aI)
	a = m.M
	if aM == 0 {
		ah = 0
		b0 = b
		b1 = ah
		b2 = aI
		b3 = ah
		b4 = h
		b5 = 307
		b6 = g
		b7 = f
		b8 = i
		b9 = aw
		ca = ah
		cb = ah
		cc = ah
		cd = ah
		ce = ah
		cf = ah
		cg = ah
		ch = ah
		goto R
	}
	hV = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hV {
		goto a0
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hW
	if hW != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
a0:
	hX = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = pp
	pq = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = pq
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aM
	hY = 0
	pr = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	hZ = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	bt = Fn5675(m, b+132, 3, pr+5, hZ<<25>>31+int32(uint32(hZ)>>2)&7)
	a = m.M
	if bt == 0 {
		bu = 0
		D = b
		E = hY
		F = h
		G = 308
		H = g
		I = f
		J = i
		K = aw
		L = aM
		N = bu
		O = bu
		P = bu
		Q = bu
		R = bu
		S = bu
		goto a
	}
	h0 = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ps
	pt = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = pt
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bt
	h1 = *(*int32)(unsafe.Add(a, uint32(bt)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	pu = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	pv = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	h2 = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	h3 = 25
	h4 = 31
	h5 = 2
	h6 = 7
	h7 = Fn5675(m, b+96, 4, pu+pv+5, h2<<(uint(h3)%32)>>(uint(h4)%32)+int32(uint32(h2)>>(uint(h5)%32))&h6|(h1<<(uint(h3)%32)>>(uint(h4)%32)+int32(uint32(h1)>>(uint(h5)%32))&h6))
	a = m.M
	if h7 != 0 {
		o = aw
		p = aM
		l = bt
		n = h7
		goto X
	}
	cm = 0
	D = b
	E = hY
	F = h
	G = 309
	H = g
	I = f
	J = i
	K = aw
	L = aM
	N = bt
	O = cm
	P = cm
	Q = cm
	R = cm
	S = cm
	goto a
cW:
	h8 = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[127])))
	ev = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[128])))
	px = *(*int32)(unsafe.Add(a, uint32(ev)+12))
	cn = m.Env.X_PyDict_GetItem_KnownHash(m, pw, ev, px)
	a = m.M
	if cn == 0 {
		goto c7
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < h9 {
		ax = cn
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = h9 + 1
	ax = cn
a1:
	pB = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[149])))
	pC = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	id = *(*int32)(unsafe.Add(a, uint32(pC)+72))
	if id == 0 {
		goto c8
	}
	pD = m.T0[id].(func(*base.Module, int32, int32) int32)(m, ax, ic)
	a = m.M
	ay = pD
c9:
	if ay != 0 {
		goto da
	}
	kV = ax
	kW = h
	kX = 312
	kY = g
	kZ = f
	k0 = i
	k1 = o
	k2 = p
	k3 = l
	k4 = n
	k5 = d
	k6 = 0
	goto aA
Y:
	e5 = 0
	D = b
	E = e4
	F = h
	G = 312
	H = g
	I = f
	J = i
	K = o
	L = p
	N = l
	O = n
	P = d
	Q = e5
	R = e5
	S = e5
	goto a
c7:
	ia = m.Env.PyErr_Occurred(m)
	a = m.M
	if ia == 0 {
		goto db
	}
	py = m.G15
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	pA = m.Env.PyErr_GivenExceptionMatches(m, ia, pz)
	a = m.M
	if pA == 0 {
		e4 = dA
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
db:
	ib = Fn5484(m, ev)
	a = m.M
	if ib == 0 {
		e4 = dA
		goto Y
	}
	ax = ib
	goto a1
c8:
	pE = m.Env.PyObject_GetAttr(m, ax, ic)
	a = m.M
	ay = pE
	goto c9
da:
	ie = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ie {
		goto a2
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ig
	if ig != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a2:
	pF = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	pG = m.G21
	if pF == pG {
		goto dc
	}
	il = -2147483646
	im = b + 84
	bv = 0
	co = ay
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = nu
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bv
	j = Fn5470(m, co, im, il)
	a = m.M
	if bv == 0 {
		goto Z
	}
	in = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < in {
		goto Z
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = io
	if io != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
Z:
	ip = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ip {
		goto a3
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = iq
	if iq != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
a3:
	ey = 0
	if j == ey {
		e4 = ey
		goto Y
	}
	ir = m.Env.PyObject_Size(m, j)
	a = m.M
	if ir != -1 {
		goto de
	}
	is = 0
	D = b
	E = ey
	F = h
	G = 313
	H = g
	I = f
	J = i
	K = o
	L = p
	N = l
	O = n
	P = d
	Q = j
	R = is
	S = is
	goto a
dc:
	ew = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	ih = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < ih {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = ih + 1
df:
	ii = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < ii {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = ii + 1
dg:
	ij = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ij {
		goto a4
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ik
	if ik != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a4:
	il = 3
	im = b + 80
	bv = ex
	co = ew
	goto dd
de:
	pH = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[150])))
	it = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < it {
		dC = ez
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = it + 1
	pI = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[150])))
	dC = pJ
dh:
	iu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	pK = m.G30
	if iu == pK {
		goto di
	}
	pL = m.G31
	if iu != pL {
		goto dj
	}
di:
	iv = 0
	iw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iw {
		u = j
		eA = iv
		dE = iv
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = iw + 1
	ix = 0
	u = j
	eA = ix
	dE = ix
a5:
	eB = ir + -1
	pN = m.G5
	pO = m.G11
	iz = m.G12
	iA = base.B2i32(bp == iz)
	iB = 0
	q = dC
	r = eA
	s = iB
	t = iB
	c = q
	A = r
	v = s
	w = t
c:
	if dE != 0 {
		goto dk
	}
	pP = *(*int32)(unsafe.Add(a, uint32(u)+4))
	pQ = m.G30
	iC = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if pP != pQ {
		goto dl
	}
	if iC <= A {
		goto o
	}
	pR = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(pR+A<<2)))
	iD = *(*int32)(unsafe.Add(a, uint32(eC)))
	if iD < 1073741824 {
		iF = iD
		eE = eC
		goto a6
	}
	eF = eC
a7:
	e = eF
	az = A + 1
dm:
	if w == 0 {
		goto aa
	}
	iT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iT {
		goto aa
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iU
	if iU != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aa:
	iV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iV {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iV + 1
dn:
	if v == 0 {
		goto ab
	}
	iW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iW {
		goto ab
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iX
	if iX != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ab:
	iY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p3 = m.G34
	p4 = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[151])))
	if iY != p3 {
		goto do
	}
	eG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eG&1 == 0 {
		goto dp
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < iZ {
		y = bx
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = iZ + 1
	y = bx
a8:
	i8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i8 {
		goto a9
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i9
	if i9 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a9:
	qe = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[143])))
	if e == ja {
		goto ba
	}
	qf = m.G5
	if e == qf {
		goto p
	}
	qg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	qh = m.G20
	if qg != qh {
		goto dq
	}
	qi = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if qi != 1 {
		goto p
	}
	cq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eI = cq & 32
	jb = int32(uint32(cq)>>2) & 7
	if jb == 1 {
		goto dr
	}
	if jb != 2 {
		goto ds
	}
	if eI == 0 {
		goto dt
	}
	if cq&64 != 0 {
		goto du
	}
	jc = 28
dv:
	qj = int32(*(*uint16)(unsafe.Add(a, uint32(e+jc))))
	cr = qj
q:
	if cr != 42 {
		goto p
	}
ba:
	eJ = 316
	bz = m.Env.PyLong_FromSsize_t(m, eB)
	a = m.M
	if bz == 0 {
		cy = eJ
		goto g
	}
	ji = 0
	jj = Fn5676(m, c, bz)
	a = m.M
	if jj < ji {
		dO = ji
		dP = eJ
		dQ = bz
		goto r
	}
	jk = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < jk {
		goto bb
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = jl
	if jl != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bb:
	if jj == 0 {
		goto dw
	}
	eK = *(*int32)(unsafe.Add(a, uint32(p)))
	if eK < 1073741824 {
		eM = p
		jm = eK
		goto bc
	}
	aA = p
	dG = eK
bd:
	jo = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jo <= dH {
		goto be
	}
	if dH <= jo>>1 {
		goto be
	}
	if 1073741823 < dG {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dG + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dH + 1
	qs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(qs+dH<<2))) = aA
dy:
	jp = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jp {
		q = y
		r = az
		s = c
		t = e
		c = q
		A = r
		v = s
		w = t
		goto c
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = jq
	if jq != 0 {
		q = y
		r = az
		s = c
		t = e
		c = q
		A = r
		v = s
		w = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ac:
	q = y
	r = az
	s = c
	t = e
	c = q
	A = r
	v = s
	w = t
	goto c
dj:
	dD = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if dD == 0 {
		bw = 0
		fd = dC
		fe = bw
		ff = bw
		fg = bw
		fh = h
		fi = 314
		fj = g
		fk = f
		fl = i
		fm = o
		fn = p
		fo = l
		fp = n
		fq = d
		fr = j
		fs = bw
		ft = bw
		fu = bw
		goto bU
	}
	pM = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(pM)+112))
	if iy != 0 {
		u = dD
		eA = -1
		dE = iy
		goto a5
	}
	k8 = dC
	k9 = dD
	la = h
	lb = 314
	lc = g
	ld = f
	le = i
	lf = o
	lg = p
	lh = l
	li = n
	lj = d
	lk = j
	ll = 0
	goto ax
b:
	ln = y
	lo = u
	lp = U
	lq = h
	lr = V
	ls = g
	lt = f
	lu = i
	lv = o
	lw = p
	lx = l
	ly = n
	lz = d
	lA = j
	lB = c
	lC = e
	goto aw
g:
	U = 0
	V = cy
	goto b
ad:
	kL = 0
	bI = y
	aJ = u
	bJ = e1
	bK = e2
	bL = h
	bM = e3
	bN = g
	bO = kL
	bP = f
	bQ = i
	bR = o
	bS = p
	bT = l
	bU = n
	bV = d
	bW = j
	bX = c
	bY = e
	bZ = kL
	goto e
dz:
	U = 0
	V = 320
	goto b
bf:
	eH = 0
	bI = c
	aJ = u
	bJ = eH
	bK = i4
	bL = h
	bM = i5
	bN = g
	bO = eH
	bP = f
	bQ = i
	bR = o
	bS = p
	bT = l
	bU = n
	bV = d
	bW = j
	bX = i6
	bY = i7
	bZ = eH
	goto e
o:
	iI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iI {
		goto bg
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iJ
	if iJ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bg:
	iK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iK {
		goto bh
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iL
	if iL != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bh:
	pV = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[136])))
	cp = m.Env.PyUnicode_Join(m, pW, d)
	a = m.M
	if cp != 0 {
		goto dA
	}
	D = b
	E = 0
	F = h
	G = 330
	H = g
	I = f
	J = i
	K = o
	L = p
	N = l
	O = n
	P = d
	Q = j
	R = v
	S = w
	goto a
dk:
	iG = m.T0[dE].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if iG != 0 {
		e = iG
		az = A
		goto dm
	}
	iH = m.Env.PyErr_Occurred(m)
	a = m.M
	if iH == 0 {
		goto o
	}
	pS = m.G25
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	pU = Fn5501(m, iH, pT)
	a = m.M
	if pU != 0 {
		goto dB
	}
	i4 = 0
	i5 = 314
	i6 = v
	i7 = w
	goto bf
a6:
	*(*int32)(unsafe.Add(a, uint32(eE))) = iF + 1
	eF = eE
	goto a7
dl:
	if iC <= A {
		goto o
	}
	eD = *(*int32)(unsafe.Add(a, uint32(u+16+A<<2)))
	iE = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < iE {
		eF = eD
		goto a7
	}
	iF = iE
	eE = eD
	goto a6
dB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
dA:
	pX = m.G5
	if cp != pX {
		ai = cp
		goto dC
	}
	pY = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[137])))
	ai = pZ
dC:
	iM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iM {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = iM + 1
dD:
	iN = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = p0
	p1 = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = p1
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ai
	p2 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	iO = 7
	iP = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	iQ = Fn5675(m, b+132, 3, p2+iO, iP<<25>>31+int32(uint32(iP)>>2)&iO)
	a = m.M
	if iQ == 0 {
		dF = 0
		aP = ai
		aQ = dF
		aR = cp
		aS = dF
		aT = dF
		aU = h
		aV = 331
		aW = g
		aX = f
		aY = i
		aZ = o
		a0 = p
		a1 = l
		a2 = n
		a3 = d
		a4 = j
		a5 = v
		a6 = w
		a7 = dF
		goto n
	}
	iR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iR {
		goto bi
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = iS
	if iS != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bi:
	c9 = iQ
	aF = b
	da = cp
	ec = h
	db = g
	dc = f
	dd = i
	de = o
	df = p
	dg = l
	dh = n
	di = d
	dj = j
	dk = v
	dl = w
	goto ak
h:
	if by != 0 {
		y = by
		goto a8
	}
	i4 = 0
	i5 = 314
	i6 = c
	i7 = e
	goto bf
dE:
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i0 != 0 {
		goto dF
	}
	i3 = i2
dG:
	qd = m.Env.PyLong_FromLong(m, i3+1)
	a = m.M
	by = qd
	goto h
do:
	qa = m.G33
	if iY != qa {
		goto dH
	}
	rz = *(*float64)(unsafe.Add(a, uint32(c)+8))
	qb = m.Env.PyFloat_FromDouble(m, base.F64_add(rz, float64(1)))
	a = m.M
	by = qb
	goto h
dp:
	i0 = eG & 2
	i1 = int32(uint32(eG) >> 3)
	if i1 == 1 {
		goto dE
	}
	if i1 != 2 {
		goto dI
	}
	m6 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	m7 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	fx = m6<<30 | m7
	if i0 != 0 {
		goto dJ
	}
	fy = fx
dK:
	p5 = m.Env.PyLong_FromLongLong(m, fy+1)
	a = m.M
	by = p5
	goto h
dI:
	p6 = m.G34
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)+48))
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	p9 = m.T0[p8].(func(*base.Module, int32, int32) int32)(m, c, bx)
	a = m.M
	by = p9
	goto h
dJ:
	fy = 0 - fx
	goto dK
dH:
	qc = m.Env.PyNumber_Add(m, c, bx)
	a = m.M
	by = qc
	goto h
dF:
	i3 = 0 - i2
	goto dG
bj:
	ry = m.Env.PyList_Append(m, d, l)
	a = m.M
	if ry != -1 {
		q = y
		r = az
		s = c
		t = e
		c = q
		A = r
		v = s
		w = t
		goto c
	}
	goto dz
i:
	kH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kH {
		goto bk
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kI
	if kI != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bk:
	if cx == 0 {
		q = y
		r = az
		s = c
		t = e
		c = q
		A = r
		v = s
		w = t
		goto c
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if kJ <= dR {
		goto bj
	}
	if dR <= kJ>>1 {
		goto bj
	}
	kK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kK {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = kK + 1
dL:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dR + 1
	rx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(rx+dR<<2))) = l
	goto ac
dM:
	rw = m.Env.PyUnicode_Equal(m, B, cw)
	a = m.M
	cx = base.B2i32(rw == 0)
	goto i
r:
	kG = 0
	bI = y
	aJ = u
	bJ = kG
	bK = dO
	bL = h
	bM = dP
	bN = g
	bO = dQ
	bP = f
	bQ = i
	bR = o
	bS = p
	bT = l
	bU = n
	bV = d
	bW = j
	bX = c
	bY = e
	bZ = kG
	goto e
p:
	if iA|(base.B2i32(bp == pO)|base.B2i32(bp == pN)) != 0 {
		jt = iA
		goto bl
	}
	jr = 0
	js = m.Env.PyObject_IsTrue(m, bp)
	a = m.M
	if jr <= js {
		jt = js
		goto bl
	}
	U = jr
	V = 317
	goto b
dq:
	jg = 0
	qr = m.Env.PyObject_RichCompare(m, e, ja, int32(2))
	a = m.M
	jh = Fn5651(m, qr)
	a = m.M
	if jg <= jh {
		goto dN
	}
	U = jg
	V = 315
	goto b
ds:
	if eI == 0 {
		goto dO
	}
	if cq&64 != 0 {
		goto dP
	}
	je = 28
dQ:
	jf = e + je
dR:
	qq = *(*int32)(unsafe.Add(a, uint32(jf)))
	cr = qq
	goto q
dt:
	qn = *(*int32)(unsafe.Add(a, uint32(e)+28))
	qo = int32(*(*uint16)(unsafe.Add(a, uint32(qn))))
	cr = qo
	goto q
dr:
	if eI == 0 {
		goto dS
	}
	if cq&64 != 0 {
		goto dT
	}
	jd = 28
dU:
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(e+jd))))
	cr = qk
	goto q
du:
	jc = 20
	goto dv
dS:
	ql = *(*int32)(unsafe.Add(a, uint32(e)+28))
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(ql))))
	cr = qm
	goto q
dT:
	jd = 20
	goto dU
dO:
	qp = *(*int32)(unsafe.Add(a, uint32(e)+28))
	jf = qp
	goto dR
dP:
	je = 20
	goto dQ
dN:
	if jh == 0 {
		goto p
	}
	goto ba
bc:
	jn = jm + 1
	*(*int32)(unsafe.Add(a, uint32(eM))) = jn
	aA = eM
	dG = jn
	goto bd
dw:
	eL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eL {
		aA = o
		dG = eL
		goto bd
	}
	eM = o
	jm = eL
	goto bc
be:
	qt = m.Env.PyList_Append(m, d, aA)
	a = m.M
	if qt != -1 {
		goto dy
	}
	e1 = aA
	e2 = 0
	e3 = eJ
	goto ad
bl:
	if jt == 0 {
		goto bm
	}
	qu = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[154])))
	qv = m.G5
	if cs != qv {
		goto dV
	}
	qw = m.G5
	if e != qw {
		goto s
	}
ae:
	kl = 318
	bE = m.Env.PyLong_FromSsize_t(m, eB)
	a = m.M
	if bE == 0 {
		cy = kl
		goto g
	}
	eW = 0
	km = Fn5676(m, c, bE)
	a = m.M
	if km < eW {
		e1 = bE
		e2 = eW
		e3 = kl
		goto ad
	}
	kn = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < kn {
		goto bn
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = ko
	if ko != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bn:
	if km == 0 {
		goto dW
	}
	kp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q4 = m.G34
	q5 = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[151])))
	if kp != q4 {
		goto dX
	}
	eX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eX&1 == 0 {
		goto dY
	}
	kq = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < kq {
		aD = bF
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = kq + 1
	aD = bF
bo:
	kx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+52))
	kz = *(*int32)(unsafe.Add(a, uint32(kx)+56))
	if kz == 0 {
		goto bp
	}
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+4))
	if kA == 0 {
		goto bp
	}
	rh = m.T0[kA].(func(*base.Module, int32, int32) int32)(m, j, aD)
	a = m.M
	B = rh
bq:
	eY = 319
	if B == 0 {
		e1 = aD
		e2 = eW
		e3 = eY
		goto ad
	}
	kB = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < kB {
		goto br
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = kC
	if kC != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
br:
	rl = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[154])))
	rm = m.G5
	if cw != rm {
		goto dZ
	}
	rn = m.G5
	if B != rn {
		goto t
	}
	cx = 0
	goto i
bm:
	qG = m.G12
	if e == qG {
		goto bs
	}
	qH = m.G11
	if e == qH {
		goto bs
	}
	qI = m.G5
	if e != qI {
		goto d0
	}
bs:
	qJ = m.G12
	jB = base.B2i32(e == qJ)
d1:
	if jB == 0 {
		goto u
	}
	if hu != 0 {
		jE = base.B2i32(al == iz)
		goto bt
	}
	jC = 0
	jD = m.Env.PyObject_IsTrue(m, al)
	a = m.M
	if jC <= jD {
		jE = jD
		goto bt
	}
	U = jC
	V = 325
	goto b
bu:
	if jy != 0 {
		goto ae
	}
	goto bm
s:
	ju = 317
	aB = m.Env.PyObject_RichCompare(m, e, cs, int32(2))
	a = m.M
	if aB == 0 {
		cy = ju
		goto g
	}
	qB = m.G12
	if aB == qB {
		goto bv
	}
	qC = m.G11
	if aB == qC {
		goto bv
	}
	qD = m.G5
	if aB != qD {
		goto d2
	}
bv:
	qE = m.G12
	eO = base.B2i32(aB == qE)
d3:
	jv = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < jv {
		goto bw
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = jw
	if jw != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bw:
	jx = 0
	if eO < jx {
		U = jx
		V = ju
		goto b
	}
	jy = eO
	goto bu
dV:
	eN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	qx = m.G33
	if eN == qx {
		goto s
	}
	qy = m.G34
	if eN != qy {
		goto d4
	}
	if e == cs {
		goto ae
	}
	goto s
d4:
	qz = m.G20
	if eN != qz {
		goto s
	}
	if e == cs {
		goto ae
	}
	qA = m.Env.PyUnicode_Equal(m, e, cs)
	a = m.M
	jy = base.B2i32(qA != 0)
	goto bu
d2:
	qF = m.Env.PyObject_IsTrue(m, aB)
	a = m.M
	eO = qF
	goto d3
d0:
	jz = 0
	jA = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if jz <= jA {
		jB = jA
		goto d1
	}
	U = jz
	V = 324
	goto b
bx:
	U = 0
	V = 327
	goto b
af:
	lD = y
	lE = u
	lF = eT
	lG = h
	lH = eU
	lI = g
	lJ = f
	lK = i
	lL = o
	lM = p
	lN = l
	lO = n
	lP = d
	lQ = j
	lR = c
	lS = e
	lT = eV
	goto av
by:
	eT = kk
	eU = dL
	eV = 0
	goto af
u:
	kd = 328
	bD = m.Env.PyLong_FromSsize_t(m, eB)
	a = m.M
	if bD == 0 {
		cy = kd
		goto g
	}
	ke = 0
	kf = Fn5676(m, c, bD)
	a = m.M
	if kf < ke {
		eT = bD
		eU = kd
		eV = ke
		goto af
	}
	kg = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < kg {
		goto bz
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = kh
	if kh != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bz:
	if kf == 0 {
		q = y
		r = az
		s = c
		t = e
		c = q
		A = r
		v = s
		w = t
		goto c
	}
	ki = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ki <= dM {
		goto bA
	}
	if dM <= ki>>1 {
		goto bA
	}
	kj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < kj {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = kj + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dM + 1
	q2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(q2+dM<<2))) = f
	goto ac
bt:
	if jE != 0 {
		goto ag
	}
	dI = 0
	jF = 325
	aN = Fn5667(m, e, dI, dI)
	a = m.M
	if aN == dI {
		U = dI
		V = jF
		goto b
	}
	qK = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[155])))
	if aN != jG {
		goto d6
	}
	jJ = 0
d7:
	jK = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jK {
		goto bB
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jL
	if jL != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bB:
	if jJ != 0 {
		goto ag
	}
	jM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	qL = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[156])))
	if jM <= dJ {
		goto bC
	}
	if dJ <= jM>>1 {
		goto bC
	}
	jN = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < jN {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = jN + 1
d8:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dJ + 1
	qM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(qM+dJ<<2))) = dK
ag:
	jO = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[127])))
	eP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[157])))
	qP = *(*int32)(unsafe.Add(a, uint32(eP)+12))
	ct = m.Env.X_PyDict_GetItem_KnownHash(m, qO, eP, qP)
	a = m.M
	if ct == 0 {
		goto d9
	}
	jP = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < jP {
		aC = ct
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = jP + 1
	aC = ct
bD:
	qT = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[158])))
	qU = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(qU)+72))
	if jT == 0 {
		goto ea
	}
	qV = m.T0[jT].(func(*base.Module, int32, int32) int32)(m, aC, jS)
	a = m.M
	aj = qV
eb:
	dL = 327
	if aj != 0 {
		goto ec
	}
	eT = 0
	eU = dL
	eV = aC
	goto af
d6:
	jH = 0
	jI = m.Env.PyUnicode_Contains(m, jG, aN)
	a = m.M
	if jI < jH {
		dO = jH
		dP = jF
		dQ = aN
		goto r
	}
	jJ = base.B2i32(jI != 1)
	goto d7
bC:
	qN = m.Env.PyList_Append(m, d, dK)
	a = m.M
	if qN != -1 {
		goto ag
	}
	U = 0
	V = 326
	goto b
d9:
	jQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jQ == 0 {
		goto ed
	}
	qQ = m.G15
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	qS = m.Env.PyErr_GivenExceptionMatches(m, jQ, qR)
	a = m.M
	if qS == 0 {
		goto bx
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ed:
	jR = Fn5484(m, eP)
	a = m.M
	if jR == 0 {
		goto bx
	}
	aC = jR
	goto bD
ea:
	qW = m.Env.PyObject_GetAttr(m, aC, jS)
	a = m.M
	aj = qW
	goto eb
ec:
	jU = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jU {
		goto bE
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jV
	if jV != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bE:
	qX = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[143])))
	cu = m.Env.PyUnicode_Concat(m, i, qY)
	a = m.M
	if cu == 0 {
		kk = aj
		goto by
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	q0 = m.G21
	if qZ == q0 {
		goto ee
	}
	bA = 0
	cv = aj
	j0 = b + 80 | 4
	j1 = -2147483645
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bA
	bB = Fn5470(m, cv, j0, j1)
	a = m.M
	if bA == 0 {
		goto ah
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < j2 {
		goto ah
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = j3
	if j3 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
ah:
	j4 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < j4 {
		goto bF
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = j5
	if j5 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
bF:
	j6 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < j6 {
		goto bG
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = j7
	if j7 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
bG:
	if bB == 0 {
		cy = dL
		goto g
	}
	eS = 0
	bC = Fn5667(m, bB, eS, eS)
	a = m.M
	if bC != 0 {
		goto eg
	}
	j8 = 0
	bI = y
	aJ = u
	bJ = j8
	bK = j8
	bL = h
	bM = dL
	bN = g
	bO = bB
	bP = f
	bQ = i
	bR = o
	bS = p
	bT = l
	bU = n
	bV = d
	bW = j
	bX = c
	bY = e
	bZ = eS
	goto e
ee:
	eQ = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	jW = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < jW {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = jW + 1
eh:
	jX = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < jX {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(eQ))) = jX + 1
ei:
	jY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < jY {
		goto bH
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = jZ
	if jZ != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bH:
	bA = eR
	cv = eQ
	j0 = b + 80
	j1 = 4
	goto ef
eg:
	j9 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < j9 {
		goto bI
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ka
	if ka != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bI:
	q1 = m.Env.PyList_Extend(m, d, bC)
	a = m.M
	if q1 == -1 {
		kk = bC
		goto by
	}
	kb = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < kb {
		goto u
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = kc
	if kc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	goto u
bA:
	q3 = m.Env.PyList_Append(m, d, f)
	a = m.M
	if q3 != -1 {
		q = y
		r = az
		s = c
		t = e
		c = q
		A = r
		v = s
		w = t
		goto c
	}
	U = 0
	V = 329
	goto b
j:
	if bG != 0 {
		aD = bG
		goto bo
	}
	U = 0
	V = 319
	goto b
ej:
	kv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if kr != 0 {
		goto ek
	}
	kw = kv
el:
	rg = m.Env.PyLong_FromLong(m, kw+1)
	a = m.M
	bG = rg
	goto j
dW:
	kt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if kt <= dN {
		goto bJ
	}
	if dN <= kt>>1 {
		goto bJ
	}
	ku = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ku {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ku + 1
em:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dN + 1
	re = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(re+dN<<2))) = n
	goto ac
dX:
	rb = m.G33
	if kp != rb {
		goto en
	}
	rA = *(*float64)(unsafe.Add(a, uint32(c)+8))
	rc = m.Env.PyFloat_FromDouble(m, base.F64_add(rA, float64(1)))
	a = m.M
	bG = rc
	goto j
dY:
	kr = eX & 2
	ks = int32(uint32(eX) >> 3)
	if ks == 1 {
		goto ej
	}
	if ks != 2 {
		goto eo
	}
	m8 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	m9 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	fz = m8<<30 | m9
	if kr != 0 {
		goto ep
	}
	fA = fz
eq:
	q6 = m.Env.PyLong_FromLongLong(m, fA+1)
	a = m.M
	bG = q6
	goto j
eo:
	q7 = m.G34
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+48))
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	ra = m.T0[q9].(func(*base.Module, int32, int32) int32)(m, c, bF)
	a = m.M
	bG = ra
	goto j
ep:
	fA = 0 - fz
	goto eq
en:
	rd = m.Env.PyNumber_Add(m, c, bF)
	a = m.M
	bG = rd
	goto j
bJ:
	rf = m.Env.PyList_Append(m, d, n)
	a = m.M
	if rf != -1 {
		q = y
		r = az
		s = c
		t = e
		c = q
		A = r
		v = s
		w = t
		goto c
	}
	U = 0
	V = 322
	goto b
ek:
	kw = 0 - kv
	goto el
bp:
	if ky == 0 {
		goto er
	}
	ri = *(*int32)(unsafe.Add(a, uint32(ky)+12))
	if ri != 0 {
		rj = Fn5677(m, j, aD)
		a = m.M
		B = rj
		goto bq
	}
er:
	rk = Fn5678(m, j, aD)
	a = m.M
	B = rk
	goto bq
t:
	aE = m.Env.PyObject_RichCompare(m, B, cw, int32(3))
	a = m.M
	if aE != 0 {
		goto es
	}
	dO = 0
	dP = eY
	dQ = B
	goto r
dZ:
	eZ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ro = m.G33
	if eZ == ro {
		goto t
	}
	rp = m.G34
	if eZ != rp {
		goto et
	}
	if B != cw {
		goto t
	}
	cx = 0
	goto i
et:
	rq = m.G20
	if eZ != rq {
		goto t
	}
	if B != cw {
		goto dM
	}
	cx = 0
	goto i
es:
	rr = m.G12
	if aE == rr {
		goto bK
	}
	rs = m.G11
	if aE == rs {
		goto bK
	}
	rt = m.G5
	if aE != rt {
		goto eu
	}
bK:
	ru = m.G12
	e0 = base.B2i32(aE == ru)
ev:
	kD = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kD {
		goto bL
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = kE
	if kE != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bL:
	kF = 0
	if kF <= e0 {
		cx = e0
		goto i
	}
	dO = kF
	dP = eY
	dQ = B
	goto r
eu:
	rv = m.Env.PyObject_IsTrue(m, aE)
	a = m.M
	e0 = rv
	goto ev
}
func Fn5714(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, i9, b, ja, ds, jb, jc, jd, dt, du, bs, B, dv, dw, dx, dy int32
	var dz, dA, cc, je, jf, jg, jh, cd, dB, ce, dC, ji, cf, jj, cg, jk int32
	var dD, ch, dE, dF, ci, dG, dH, cj, i, aT, dI, dJ, ck, jl, jm, ak int32
	var bt, R, jn, jo, dK, dL, jp, dM, dN, cl, aU, jq, jr, cm, bu, cn int32
	var co, bv, bw, cp, bx, cq, cr, js, jt, dO, dP, by, ju, bz, dQ, dR int32
	var jv, dS, dT, jw, aV, dU, jx, dV, jy, dW, jz, dX, jA, dY, dZ, d0 int32
	var cs, ct, jB, jC, jD, d1, cu, jE, d2, jF, d3, d4, jG, aW, aX, d5 int32
	var d6, d7, d8, d9, jH, ea, jI, jJ, jK, eb, aY, ec, ed, ee, ef, jL int32
	var jM, eg, jN, bA, jO, eh, jP, jQ, jR, ei, cv, jS, jT, jU, jV, cw int32
	var jW, jX, ej, ek, jY, jZ, el, j0, em, j1, en, j2, eo, cx, j3, ep int32
	var cy, j4, j5, j6, j7, eq, cz, j8, j9, ka, kb, kc, kd, al, am, er int32
	var es, cA, et, ke, kf, kg, eu, ev, kh, ki, an, ao, ew, ex, cB, ey int32
	var kj, kk, kl, ez, eA, km, kn, ap, ko, kp, aq, eB, eC, cC, eD, kq int32
	var kr, ks, eE, eF, ar, f, eG, eH, eI, kt, ku, kv, eJ, eK, cD, C int32
	var cE, eL, kw, kx, ky, eM, kz, kA, kB, cF, eN, kC, kD, kE, eO, eP int32
	var aZ, kF, kG, kH, kI, S, eQ, kJ, cG, eR, kK, kL, kM, eS, eT, a0 int32
	var kN, kO, kP, kQ, T, eU, kR, cH, eV, kS, kT, kU, eW, eX, a1, kV int32
	var kW, kX, kY, U, eY, kZ, cI, eZ, k0, k1, k2, e0, e1, a2, k3, k4 int32
	var k5, k6, V, e2, k7, e3, e4, k8, k9, la, e5, e6, a3, e7, lb, lc int32
	var cJ, as, e8, e9, ld, le, lf, fa, fb, fc, lg, lh, at, fd, fe, li int32
	var lj, lk, ff, fg, fh, ll, lm, au, fi, fj, ln, lo, lp, fk, fl, av int32
	var lq, lr, x, bB, ls, fm, lt, fn, lu, lv, y, fo, fp, lw, lx, D int32
	var ly, fq, lz, fr, lA, lB, W, fs, ft, bC, X, fu, fv, fw, fx, cK int32
	var fy, fz, lC, lD, lE, fA, fB, bD, lF, lG, lH, a4, a5, a6, cL, fC int32
	var fD, fE, a7, aw, a8, a9, Y, lI, lJ, lK, lL, bE, lM, lN, lO, lP int32
	var lQ, lR, ax, fF, fG, lS, lT, lU, fH, fI, lV, lW, ay, fJ, fK, lX int32
	var lY, lZ, fL, fM, bF, l1, l2, l3, l4, l5, l6, az, fN, l7, fO, l8 int32
	var Z, l9, fP, aA, fQ, ma, mb, mc, fR, fS, cM, fT, fU, cN, md, me int32
	var aB, mf, mg, aC, fV, fW, cO, fX, mh, mi, mj, fY, fZ, bG, mk, ml int32
	var mm, ba, bb, bc, E, mn, mo, mp, mq, bH, f0, f1, f2, mr, ms, mt int32
	var aD, f3, mu, cP, mv, aa, mw, mx, my, mz, f4, aE, mA, mB, mC, f5 int32
	var f6, f7, f8, cQ, f9, mD, mE, aF, ga, gb, mF, mG, ab, gc, gd, cR int32
	var ge, mH, mI, mJ, gf, gg, mK, cS, mL, mM, bd, be, bf, F, mN, mO int32
	var mP, mQ, bI, gh, gi, gj, mR, mS, mT, G, ac, bJ, cT, gk, mU, mV int32
	var mW, bg, mX, mY, mZ, m0, H, m1, bh, aG, gl, m2, m3, m4, gm, gn int32
	var m5, m6, u, gp, m7, m8, gq, gr, gs, gt, cU, m9, gu, na, cV, bK int32
	var bL, gv, bM, bi, I, J, nb, nc, gw, nd, cW, gx, cX, gy, gz, cY int32
	var bN, cZ, gA, ne, nf, ng, gB, gC, gD, gE, gF, c0, nh, gG, ni, nj int32
	var gH, gI, aH, c1, gJ, gK, c2, nk, gL, nl, nm, gM, gN, gO, gP, c3 int32
	var nn, gQ, no, np, gR, gS, gT, gU, c4, nq, gV, nr, ns, gW, gX, c5 int32
	var gY, gZ, c6, nt, g0, nu, nv, g1, g2, g3, g4, c7, nw, g5, nx, ny int32
	var g6, c8, aI, g7, g8, nz, nA, nB, g9, ha, bj, c9, hb, hc, hd, nC int32
	var nD, nE, he, hf, bk, nF, nG, z, nH, nI, nJ, bl, hg, nK, nL, bO int32
	var bP, hh, hi, hj, hk, bm, hl, da, hm, K, hn, ho, hp, hq, hr, nM int32
	var L, hs, nN, nO, aJ, nP, ht, hu, hv, hw, hx, hy, bQ, nQ, nR, nS int32
	var hz, hA, bR, bS, bT, s, nT, nU, nV, db, nW, j, hB, dc, nX, hC int32
	var hD, nY, nZ, n0, n1, n2, n3, n4, n5, n6, n7, n8, bU, n9, dd, bV int32
	var hE, l, oa, ob, k, hF, de, oc, hG, hH, od, oe, of, og, oh, oi int32
	var oj, ok, ol, om, on, bW, oo, df, bX, hI, v, dg, op, oq, or, hJ int32
	var os, ot, hK, hL, hM, hN, hO, aK, hP, hQ, hR, hS, hT, bn, hU, ou int32
	var ov, ow, hV, hW, ox, oy, aL, ad, t, oz, oA, aM, hX, oB, oC, oD int32
	var hY, hZ, n, h0, h1, oE, oF, oG, bo, bY, h2, h3, h4, h5, h6, h7 int32
	var h8, h9, ia, bZ, oH, oI, aN, ib, oJ, oK, aO, ae, ic, id, ie, ig int32
	var ih, oL, N, ii, oM, oN, aP, oO, ij, ik, il, im, in, io, ip, iq int32
	var dh, oP, ir, oQ, oR, is, it, iu, iv, iw, di, oS, ix, oT, oU, iy int32
	var b0, oV, dj, oW, oX, oY, oZ, o0, o1, o2, o3, aQ, aR, b1, b2, b3 int32
	var o, p, q, r, o4, o5, o6, b4, b5, iz, aS, o7, o8, o9, iA, iB int32
	var c, d, e, iC, dk, dl, dm, iD, A, iE, iF, iG, iH, iI, dn, iJ int32
	var iK, pa, pb, pc, do, iL, iM, iN, bp, g, h, dp, af, ag, ah, ai int32
	var aj, b6, iO, iP, O, bq, P, Q, br, b7, iQ, iR, b8, iS, iT, b9 int32
	var iU, iV, ca, iW, iX, iY, iZ, i0, i1, i2, i3, pd, i4, pe, pf, dq int32
	var i5, cb, pg, i6, i7, ph, pi, pj, pk, pl, pm, i8, dr int32
	_, _, _, _, _, _ = ji, kJ, kR, kZ, k7, m1
	w = 0
	i9 = m.G0
	b = i9 - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
	ja = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[159])))
	if ds == w {
		goto a7
	}
	if ds == l0 {
		dr = w
		goto L
	}
	jb = m.G1
	jc = m.G6
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	m.Env.PyErr_SetString(m, jd, jb+94316)
	a = m.M
	dr = -1
L:
	m.G0 = b + 288
	return dr
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0
	dt = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dt {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dt + 1
a8:
	du = m.G1
	*(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[159]))) = l0
	bs = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[160]))) = bs
	B = 1
	if bs == 0 {
		bp = B
		goto g
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dv {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dv + 1
a9:
	dw = m.G1
	dx = m.Env.PyImport_AddModuleRef(m, dw+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[161]))) = dx
	if dx == 0 {
		bp = B
		goto g
	}
	dy = m.G1
	dz = m.Env.PyImport_AddModuleRef(m, dy+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[162]))) = dz
	if dz == 0 {
		bp = B
		goto g
	}
	dA = 0
	cc = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[159])))
	jf = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[161])))
	jg = m.Env.PyObject_SetAttrString(m, je, cc+76223, jf)
	a = m.M
	if jg < dA {
		g = dA
		h = B
		goto b
	}
	jh = m.G7
	cd = *(*int32)(unsafe.Add(a, uint32(jh)))
	if cd&-65536 == 51314688 {
		goto M
	}
	dB = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(cd) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(cd)>>(uint(dB)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	ce = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ce + 67051
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ce + 49329
	dC = b + 80
	ji = m.Env.PyOS_snprintf(m, dC, int32(200), ce+66380, b+dB)
	a = m.M
	cf = 0
	jj = m.Env.PyErr_WarnEx(m, cf, dC, int32(1))
	a = m.M
	if cf <= jj {
		goto M
	}
	g = cf
	h = 1
b:
	dp = 0
	af = g
	ag = h
	ah = dp
	ai = dp
	aj = dp
r:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if b6 == 0 {
		O = af
		bq = ag
		P = ah
		Q = ai
		br = aj
		goto j
	}
	iO = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < iO {
		O = af
		bq = ag
		P = ah
		Q = ai
		br = aj
		goto j
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = iP
	if iP != 0 {
		O = af
		bq = ag
		P = ah
		Q = ai
		br = aj
		goto j
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	O = af
	bq = ag
	P = ah
	Q = ai
	br = aj
j:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if b7 == 0 {
		goto s
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < iQ {
		goto s
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = iR
	if iR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
s:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if b8 == 0 {
		goto t
	}
	iS = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < iS {
		goto t
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = iT
	if iT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
t:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if b9 == 0 {
		goto u
	}
	iU = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < iU {
		goto u
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = iV
	if iV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
u:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ca == 0 {
		goto v
	}
	iW = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < iW {
		goto v
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = iX
	if iX != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
v:
	if Q == 0 {
		goto w
	}
	iY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iY {
		goto w
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = iZ
	if iZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	if P == 0 {
		goto x
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < i0 {
		goto x
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = i1
	if i1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
x:
	if O == 0 {
		goto y
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < i2 {
		goto y
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = i3
	if i3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
y:
	pd = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[159])))
	if i4 == 0 {
		goto ba
	}
	pe = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[160])))
	if br^1|base.B2i32(pf == 0) != 0 {
		cb = i4
		goto bb
	}
	dq = m.G1
	Fn5726(m, dq+67046, bq, dq+3406)
	a = m.M
	i5 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[159])))
	if i5 == 0 {
		goto d
	}
	cb = i5
bb:
	pg = m.G1
	*(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[159]))) = 0
	i6 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < i6 {
		goto d
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = i7
	if i7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
d:
	pl = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[159])))
	if pm != 0 {
		goto bc
	}
	i8 = -1
bd:
	dr = i8
	goto L
g:
	g = 0
	h = bp
	goto b
M:
	cg = 0
	jk = m.G1
	dD = m.Env.PyTuple_New(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[163]))) = dD
	if dD == cg {
		g = cg
		h = B
		goto b
	}
	ch = 0
	dE = m.G1
	dF = m.Env.PyBytes_FromStringAndSize(m, dE+95378, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[164]))) = dF
	if dF == ch {
		g = ch
		h = B
		goto b
	}
	ci = 0
	dG = m.G1
	dH = m.Env.PyUnicode_FromStringAndSize(m, dG+95378, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[165]))) = dH
	if dH == ci {
		g = ci
		h = B
		goto b
	}
	cj = 0
	i = m.Env.PyBytes_FromStringAndSize(m, cj, int32(4783))
	a = m.M
	if i == cj {
		g = cj
		h = B
		goto b
	}
	aT = i + 16
	dI = 0
	dJ = dI
	ck = dI
be:
	jl = m.G1
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(jl+278816+ck))))
	ak = dJ
	bt = jm | 65280
	R = ck + 1
bf:
	if bt&1 == 0 {
		goto bg
	}
	jn = m.G1
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(jn+278816+R))))
	*(*uint8)(unsafe.Add(a, uint32(aT+ak))) = uint8(jo)
	dK = 1
	bv = ak + dK
	bw = R + dK
bh:
	if 4783 <= uint32(bv) {
		goto bi
	}
	if bt&512 == 0 {
		dJ = bv
		ck = bw
		goto be
	}
	ak = bv
	bt = int32(uint32(bt) >> 1)
	R = bw
	goto bf
bi:
	if bw != 3138 {
		goto bj
	}
	cp = 0
	bx = cp
	cq = cp
	cr = cp
bk:
	js = m.G1
	jt = int32(*(*uint16)(unsafe.Add(a, uint32(js+278400+bx))))
	dO = jt & 4095
	dP = 0
	by = m.Env.PyUnicode_DecodeUTF8(m, aT+cq, dO, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = by
	if by == dP {
		bz = by
		goto N
	}
	if uint32(cr) < 14 {
		bz = by
		goto N
	}
	m.Env.PyUnicode_InternInPlace(m, b+80)
	a = m.M
	ju = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bz = ju
N:
	if bz != 0 {
		goto bl
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dQ {
		goto O
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dR
	if dR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	g = 0
	h = 1
	goto b
bg:
	dL = R + 2
	jp = m.G1
	dM = jp + 278816 + R
	dN = int32(*(*int8)(unsafe.Add(a, uint32(dM))))
	cl = dN & 255
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(dM+1))))
	if dN <= -1 {
		goto bm
	}
	cm = dL
	bu = aU
	cn = cl
P:
	co = bu + 3
	if co == 0 {
		goto bn
	}
	base.MemoryCopy(m, aT+ak, aT+(ak-(cn+bu))+-3, co)
bn:
	bv = co + ak
	bw = cm
	goto bh
bm:
	if !(base.I32_extend8_s(aU) < 0) {
		cm = dL
		bu = aU & 31
		cn = aU<<2&384 + cl
		goto P
	}
	jq = m.G1
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(jq+278816+R+2))))
	cm = R + 3
	bu = jr
	cn = aU<<7&16256 + cl
	goto P
Q:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = 0
	h = iN
	goto b
bj:
	pa = m.G1
	pb = m.G6
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	m.Env.PyErr_SetString(m, pc, pa+64509)
	a = m.M
	do = 1
	iL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < iL {
		g = 0
		h = do
		goto b
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = iM
	if iM != 0 {
		g = 0
		h = do
		goto b
	}
	iN = do
	goto Q
bo:
	jw = m.G1
	aV = aT + dS
	dU = m.Env.PyBytes_FromStringAndSize(m, aV, int32(409))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[166]))) = dU
	if dU == 0 {
		goto h
	}
	jx = m.G1
	dV = m.Env.PyBytes_FromStringAndSize(m, aV+409, int32(86))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[167]))) = dV
	if dV == 0 {
		goto h
	}
	jy = m.G1
	dW = m.Env.PyBytes_FromStringAndSize(m, aV+495, int32(86))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[168]))) = dW
	if dW == 0 {
		goto h
	}
	jz = m.G1
	dX = m.Env.PyBytes_FromStringAndSize(m, aV+581, int32(20))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[169]))) = dX
	if dX == 0 {
		goto h
	}
	jA = m.G1
	dY = m.Env.PyBytes_FromStringAndSize(m, aV+601, int32(195))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[170]))) = dY
	if dY == 0 {
		goto h
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dZ {
		goto R
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d0
	if d0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
R:
	cs = 124
bp:
	ct = 1
	jB = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(jB+860964+cs)))
	jD = m.Env.PyObject_Hash(m, jC)
	a = m.M
	if jD == -1 {
		bp = ct
		goto g
	}
	d1 = cs + 4
	if d1 != 552 {
		cs = d1
		goto bp
	}
	cu = 0
	jE = m.G1
	d2 = m.Env.PyLong_FromLong(m, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[171]))) = d2
	if d2 == cu {
		g = cu
		h = ct
		goto b
	}
	jF = m.G1
	d3 = m.Env.PyLong_FromLong(m, int32(262144))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[172]))) = d3
	if d3 == 0 {
		bp = ct
		goto g
	}
	d4 = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if d4 == 0 {
		goto k
	}
	jG = m.G1
	aW = m.Env.PyUnicode_FromStringAndSize(m, jG+82819, int32(9))
	a = m.M
	if aW == 0 {
		goto k
	}
	aX = m.Env.PyObject_GetItem(m, d4, aW)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < d5 {
		goto S
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = d6
	if d6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
S:
	if aX == 0 {
		goto k
	}
	d7 = m.Env.PyObject_IsTrue(m, aX)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < d8 {
		goto T
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = d9
	if d9 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
T:
	if d7 == -1 {
		goto k
	}
	jH = m.G1
	*(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[173]))) = d7
bq:
	jK = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = jK
	eb = 1
	aY = m.Env.PyTuple_Pack(m, eb, b)
	a = m.M
	if aY == 0 {
		goto br
	}
	ec = m.G1
	ed = Fn5715(m, 0, ec+722320, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[174]))) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ee {
		eg = ed
		goto bs
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ef
	if ef != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bt:
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[174])))
	eg = jM
bs:
	if eg != 0 {
		goto bu
	}
br:
	jN = m.Env.PyErr_Occurred(m)
	a = m.M
	if jN != 0 {
		eh = eb
		goto U
	}
bu:
	bA = 0
	jO = m.Env.PyErr_Occurred(m)
	a = m.M
	if jO == bA {
		goto bv
	}
	A = bA
e:
	iE = A
	iF = 1
bw:
	iG = iE
	iH = iF
	iI = 0
bx:
	af = iG
	ag = iH
	ah = iI
	ai = 0
	aj = 1
	goto r
bl:
	jv = m.G1
	*(*int32)(unsafe.Add(a, uint32(jv+860964+bx+124))) = bz
	dS = cq + dO
	dT = cr + 1
	if dT != 102 {
		bx = bx + 4
		cq = dS
		cr = dT
		goto bk
	}
	goto bo
h:
	dn = 1
	iJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < iJ {
		g = 0
		h = dn
		goto b
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = iK
	if iK != 0 {
		g = 0
		h = dn
		goto b
	}
	iN = dn
	goto Q
bv:
	jP = m.Env.PyErr_Occurred(m)
	a = m.M
	if jP != 0 {
		A = bA
		goto e
	}
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[175])))
	if jR == 0 {
		goto V
	}
	ei = 0
	cv = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[159])))
	jT = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[176])))
	jU = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[177])))
	jV = m.Env.PyObject_SetAttr(m, jS, jT, jU)
	a = m.M
	if ei <= jV {
		goto V
	}
	iG = 0
	iH = 1
	iI = ei
	goto bx
U:
	iE = 0
	iF = eh
	goto bw
k:
	ea = 1
	jI = m.G1
	*(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[173]))) = ea
	jJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jJ != 0 {
		eh = ea
		goto U
	}
	goto bq
V:
	cw = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cw == 0 {
		A = bA
		goto e
	}
	jW = m.G1
	jX = m.Env.PyDict_GetItemString(m, cw, jW+67051)
	a = m.M
	if jX != 0 {
		goto by
	}
	ej = 0
	ek = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[159])))
	jZ = m.Env.PyDict_SetItemString(m, cw, ek+67051, jY)
	a = m.M
	if jZ < ej {
		A = ej
		goto e
	}
by:
	el = 0
	j0 = Fn5716(m)
	a = m.M
	if j0 < el {
		A = el
		goto e
	}
	em = 0
	j1 = Fn5717(m)
	a = m.M
	if j1 < em {
		A = em
		goto e
	}
	en = 0
	j2 = Fn5718(m)
	a = m.M
	if j2 < en {
		A = en
		goto e
	}
	eo = 0
	cx = 1
	j3 = Fn5719(m)
	a = m.M
	if eo <= j3 {
		goto bz
	}
	c = eo
	d = 1
	e = cx
a:
	iC = 0
	af = c
	ag = d
	ah = iC
	ai = iC
	aj = e
	goto r
z:
	iD = 0
	O = iD
	bq = dl
	P = iD
	Q = dm
	br = 1
	goto j
A:
	dl = dk
	dm = 0
	goto z
bz:
	ep = 0
	cy = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[160])))
	j5 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[178])))
	j6 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[179])))
	j7 = m.Env.PyDict_SetItem(m, j4, j5, j6)
	a = m.M
	if !(ep <= j7) {
		c = ep
		d = 5
		e = cx
		goto a
	}
	eq = 0
	cz = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[160])))
	j9 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[180])))
	ka = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[181])))
	kb = m.Env.PyDict_SetItem(m, j8, j9, ka)
	a = m.M
	if !(eq <= kb) {
		c = eq
		d = 58
		e = cx
		goto a
	}
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[180])))
	al = Fn5720(m, kd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	if al == 0 {
		dk = 64
		goto A
	}
	am = m.Env.PySet_New(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	if am == 0 {
		c = 0
		d = 64
		e = 1
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < er {
		goto W
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = es
	if es != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
W:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cA
	et = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[160])))
	kf = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[182])))
	kg = m.Env.PyDict_SetItem(m, ke, kf, am)
	a = m.M
	if !(cA <= kg) {
		dl = 64
		dm = cA
		goto z
	}
	eu = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eu {
		goto X
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ev
	if ev != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
X:
	kh = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[180])))
	an = Fn5720(m, ki)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	if an == 0 {
		c = 0
		d = 65
		e = 1
		goto a
	}
	ao = m.Env.PySet_New(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	if ao == 0 {
		dk = 65
		goto A
	}
	ew = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ew {
		goto Y
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ex
	if ex != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
Y:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cB
	ey = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[160])))
	kk = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[183])))
	kl = m.Env.PyDict_SetItem(m, kj, kk, ao)
	a = m.M
	if !(cB <= kl) {
		c = cB
		d = 65
		e = 1
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ez {
		goto Z
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eA
	if eA != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
Z:
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[180])))
	ap = Fn5720(m, kn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	if ap == 0 {
		dk = 67
		goto A
	}
	ko = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[184])))
	aq = m.Env.PyNumber_Add(m, ap, kp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	if aq == 0 {
		c = 0
		d = 67
		e = 1
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eB {
		goto aa
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eC
	if eC != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aa:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cC
	eD = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[160])))
	kr = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[185])))
	ks = m.Env.PyDict_SetItem(m, kq, kr, aq)
	a = m.M
	if !(cC <= ks) {
		dl = 67
		dm = cC
		goto z
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eE {
		goto ab
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eF
	if eF != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ab:
	ar = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	f = 1
	eG = 71
	if ar == 0 {
		iA = eG
		iB = f
		goto ac
	}
	eH = 0
	eI = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[160])))
	ku = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[186])))
	kv = m.Env.PyDict_SetItem(m, kt, ku, ar)
	a = m.M
	if kv < eH {
		c = eH
		d = eG
		e = f
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eJ {
		goto ad
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eK
	if eK != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ad:
	cD = 0
	C = m.Env.PySet_New(m, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	cE = 79
	if C == cD {
		c = cD
		d = cE
		e = f
		goto a
	}
	eL = 0
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[187])))
	ky = m.Env.PySet_Add(m, C, kx)
	a = m.M
	if ky < eL {
		c = eL
		d = cE
		e = f
		goto a
	}
	eM = 0
	kz = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[188])))
	kB = m.Env.PySet_Add(m, C, kA)
	a = m.M
	if kB < eM {
		c = eM
		d = cE
		e = f
		goto a
	}
	cF = 0
	eN = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[160])))
	kD = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[189])))
	kE = m.Env.PyDict_SetItem(m, kC, kD, C)
	a = m.M
	if cF <= kE {
		goto bA
	}
	c = cF
	d = 78
	e = f
	goto a
ac:
	c = 0
	d = iA
	e = iB
	goto a
bA:
	eO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eO {
		goto ae
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eP
	if eP != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ae:
	aZ = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[190])))
	kG = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[191])))
	kH = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[160])))
	kI = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[192])))
	S = Fn5721(m, aZ+722240, kF, kG, kH, kI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	eQ = 82
	if S == 0 {
		c = cF
		d = eQ
		e = f
		goto a
	}
	kJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	cG = 0
	eR = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[160])))
	kL = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[190])))
	kM = m.Env.PyDict_SetItem(m, kK, kL, S)
	a = m.M
	if kM < cG {
		c = cG
		d = eQ
		e = f
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eS {
		goto af
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eT
	if eT != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
af:
	a0 = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[193])))
	kO = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[191])))
	kP = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[160])))
	kQ = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[194])))
	T = Fn5721(m, a0+722256, kN, kO, kP, kQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	eU = 132
	if T == 0 {
		c = cG
		d = eU
		e = f
		goto a
	}
	kR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	cH = 0
	eV = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[160])))
	kT = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[193])))
	kU = m.Env.PyDict_SetItem(m, kS, kT, T)
	a = m.M
	if kU < cH {
		c = cH
		d = eU
		e = f
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eW {
		goto ag
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eX
	if eX != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ag:
	a1 = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[195])))
	kW = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[191])))
	kX = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[160])))
	kY = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[196])))
	U = Fn5721(m, a1+722272, kV, kW, kX, kY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	eY = 162
	if U == 0 {
		c = cH
		d = eY
		e = f
		goto a
	}
	kZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	cI = 0
	eZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[160])))
	k1 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[195])))
	k2 = m.Env.PyDict_SetItem(m, k0, k1, U)
	a = m.M
	if k2 < cI {
		c = cI
		d = eY
		e = f
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e0 {
		goto ah
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e1
	if e1 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ah:
	a2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[197])))
	k4 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[191])))
	k5 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[160])))
	k6 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[198])))
	V = Fn5721(m, a2+722288, k3, k4, k5, k6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	e2 = 170
	if V == 0 {
		c = cI
		d = e2
		e = f
		goto a
	}
	k7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	e3 = 0
	e4 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[160])))
	k9 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[197])))
	la = m.Env.PyDict_SetItem(m, k8, k9, V)
	a = m.M
	if la < e3 {
		c = e3
		d = e2
		e = f
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < e5 {
		goto ai
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = e6
	if e6 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ai:
	a3 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5722(m, a3, b+76, b+64, b+60)
	a = m.M
	e7 = 190
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[199])))
	cJ = 0
	as = Fn5723(m, lc, cJ, cJ)
	a = m.M
	if as == cJ {
		cL = e7
		goto B
	}
	e8 = 0
	e9 = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[160])))
	le = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[199])))
	lf = m.Env.PyDict_SetItem(m, ld, le, as)
	a = m.M
	if lf < e8 {
		a4 = as
		a5 = e7
		a6 = e8
		goto l
	}
	fa = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fa {
		goto aj
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fb
	if fb != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aj:
	fc = 191
	lg = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[197])))
	at = Fn5720(m, lh)
	a = m.M
	if at == 0 {
		cL = fc
		goto B
	}
	fd = 0
	fe = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[160])))
	lj = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[200])))
	lk = m.Env.PyDict_SetItem(m, li, lj, at)
	a = m.M
	if lk < fd {
		a4 = at
		a5 = fc
		a6 = fd
		goto l
	}
	ff = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ff {
		goto ak
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fg
	if fg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ak:
	fh = 192
	ll = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[193])))
	au = Fn5720(m, lm)
	a = m.M
	if au == 0 {
		cL = fh
		goto B
	}
	fi = 0
	fj = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[160])))
	lo = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[201])))
	lp = m.Env.PyDict_SetItem(m, ln, lo, au)
	a = m.M
	if lp < fi {
		a4 = au
		a5 = fh
		a6 = fi
		goto l
	}
	fk = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fk {
		goto al
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fl
	if fl != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
al:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[183])))
	x = Fn5720(m, lr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	bB = 193
	if x != 0 {
		goto bB
	}
	a4 = av
	a5 = bB
	a6 = 0
l:
	a7 = a4
	aw = a5
	a8 = a6
	a9 = 0
m:
	Y = 0
	Fn5713(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	Fn5713(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	Fn5713(m, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	Fn5713(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	lI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn5713(m, lI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	lJ = m.G3
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lL = Fn5725(m, a3, lK)
	a = m.M
	if lL == Y {
		aS = aw
		goto i
	}
	bE = m.G1
	Fn5726(m, bE+67051, aw, bE+3406)
	a = m.M
	Fn5727(m, a3, b+68, b+52, b+48)
	a = m.M
	lM = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[160])))
	lN = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[199])))
	lO = m.G5
	lP = m.Env.PyDict_SetItem(m, lM, lN, lO)
	a = m.M
	if 0 <= lP {
		goto bC
	}
	aS = 196
i:
	o7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	o9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5728(m, a3, o7, o8, o9)
	a = m.M
	c = 0
	d = aS
	e = f
	goto a
am:
	az = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5722(m, az, b+60, b+64, b+76)
	a = m.M
	fN = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l7
	fO = 202
	l8 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[199])))
	Z = Fn5723(m, l8, b+80, 1)
	a = m.M
	if Z != 0 {
		goto bD
	}
	fQ = 0
bE:
	ba = fQ
	bb = fO
	bc = 0
n:
	E = 0
	Fn5713(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	Fn5713(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	mn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn5713(m, mn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	Fn5713(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	Fn5713(m, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	mo = m.G3
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = Fn5725(m, az, mp)
	a = m.M
	if mq == E {
		goto bF
	}
	bH = *(*int32)(unsafe.Add(a, uint32(az)+88))
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(az)+88)) = f0
	if bH == f0 {
		goto C
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < f1 {
		goto C
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = f2
	if f2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
C:
	mr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ms = *(*int32)(unsafe.Add(a, uint32(b)+64))
	mt = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn5728(m, az, mr, ms, mt)
	a = m.M
bG:
	aD = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5722(m, aD, b+76, b+64, b+60)
	a = m.M
	f3 = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = mu
	cP = 210
	mv = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[199])))
	aa = Fn5723(m, mv, b+80, 1)
	a = m.M
	if aa != 0 {
		goto bH
	}
	ga = cP
	gb = 0
bI:
	bd = 0
	be = ga
	bf = gb
o:
	F = 0
	Fn5713(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	Fn5713(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	mN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn5713(m, mN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	Fn5713(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	Fn5713(m, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F
	mO = m.G3
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = Fn5725(m, aD, mP)
	a = m.M
	if mQ == F {
		goto bJ
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aD)+88))
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(aD)+88)) = gh
	if bI == gh {
		goto D
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gi {
		goto D
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gj
	if gj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
D:
	mR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	mS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	mT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5728(m, aD, mR, mS, mT)
	a = m.M
bK:
	G = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	ac = 1
	bJ = 216
	if G == 0 {
		iA = bJ
		iB = ac
		goto ac
	}
	cT = 0
	gk = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[204])))
	mV = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[172])))
	mW = m.Env.PyDict_SetItem(m, G, mU, mV)
	a = m.M
	if mW < cT {
		c = cT
		d = bJ
		e = ac
		goto a
	}
	bg = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[205])))
	mY = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[191])))
	mZ = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[160])))
	m0 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[206])))
	H = Fn5721(m, bg+722304, mX, mY, mZ, m0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	if H == 0 {
		c = cT
		d = bJ
		e = ac
		goto a
	}
	m1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+68)) = G
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bh + 1
	if bh == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bh
	if bh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
E:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aG
	gl = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[160])))
	m3 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[205])))
	m4 = m.Env.PyDict_SetItem(m, m2, m3, H)
	a = m.M
	if m4 < aG {
		c = aG
		d = bJ
		e = ac
		goto a
	}
	gm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gm {
		goto an
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gn
	if gn != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
an:
	m5 = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[180])))
	u = Fn5720(m, m6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	if u == 0 {
		b4 = aG
		b5 = ac
		goto p
	}
	gp = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m7 = m.G30
	if gp == m7 {
		goto bL
	}
	m8 = m.G31
	if gp != m8 {
		goto bM
	}
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	gq = 0
	gr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gr {
		bM = gq
		bi = gq
		goto F
	}
	gs = gr + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = gs
	gt = 0
	cV = gs
	bK = gt
	bL = gt
bN:
	if 1073741823 < cV {
		bM = bK
		bi = bL
		goto F
	}
	gv = cV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gv
	if gv != 0 {
		bM = bK
		bi = bL
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	bM = bK
	bi = bL
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	I = bM
ao:
	J = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bi != 0 {
		goto bO
	}
	nb = *(*int32)(unsafe.Add(a, uint32(J)+4))
	nc = m.G30
	gw = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if nb != nc {
		goto bP
	}
	if gw <= I {
		goto q
	}
	nd = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(nd+I<<2)))
	gx = *(*int32)(unsafe.Add(a, uint32(cW)))
	if gx < 1073741824 {
		gz = gx
		cY = cW
		goto ap
	}
	bN = cW
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bN
	bj = bN
	c9 = I + 1
bQ:
	hb = 0
	hc = 1
	hd = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[160])))
	nD = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[207])))
	nE = m.Env.PyDict_SetItem(m, nC, nD, bj)
	a = m.M
	if nE < hb {
		b4 = hb
		b5 = hc
		goto p
	}
	he = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < he {
		goto ar
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hf
	if hf != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ar:
	bk = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5722(m, bk, b+60, b+64, b+76)
	a = m.M
	nF = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[201])))
	z = Fn5720(m, nG)
	a = m.M
	if z != 0 {
		goto bR
	}
	nH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hz = 0
	hA = nH
bS:
	bR = 0
	bS = hz
	bT = hA
G:
	Fn5713(m, bR)
	a = m.M
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	Fn5713(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	Fn5713(m, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	Fn5713(m, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	nT = m.G24
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = Fn5725(m, bk, nU)
	a = m.M
	if nV != 0 {
		goto bT
	}
	b1 = s
	b2 = 268
	b3 = 0
H:
	o = b1
	p = b2
	q = b3
	r = 0
c:
	o4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	o5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	o6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn5728(m, bk, o4, o5, o6)
	a = m.M
	af = o
	ag = p
	ah = q
	ai = r
	aj = hc
	goto r
as:
	fE = 0
	a7 = fE
	aw = fC
	a8 = fD
	a9 = fE
	goto m
B:
	fC = cL
	fD = 0
	goto as
bB:
	ls = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[208])))
	lt = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(lt)+72))
	if fn == 0 {
		goto bU
	}
	lu = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, x, fm)
	a = m.M
	y = lu
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	if y != 0 {
		goto bW
	}
	a7 = av
	aw = bB
	a8 = 0
	a9 = x
	goto m
bU:
	lv = m.Env.PyObject_GetAttr(m, x, fm)
	a = m.M
	y = lv
	goto bV
bW:
	fo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fo {
		goto at
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fp
	if fp != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
at:
	lw = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[199])))
	D = Fn5720(m, lx)
	a = m.M
	if D == 0 {
		a7 = av
		aw = 194
		a8 = y
		a9 = 0
		goto m
	}
	ly = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[209])))
	lz = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(lz)+72))
	if fr == 0 {
		goto bX
	}
	lA = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, D, fq)
	a = m.M
	W = lA
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	if W != 0 {
		goto bZ
	}
	a7 = av
	aw = 194
	a8 = y
	a9 = D
	goto m
bX:
	lB = m.Env.PyObject_GetAttr(m, D, fq)
	a = m.M
	W = lB
	goto bY
bZ:
	fs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fs {
		goto au
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ft
	if ft != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
au:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	X = Fn5724(m, y, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	Fn5713(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
	fu = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fu {
		goto av
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fv
	if fv != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	fw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fw {
		goto aw
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fx
	if fx != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aw:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cK
	if X == cK {
		fC = bB
		fD = cK
		goto as
	}
	fy = 0
	fz = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[160])))
	lD = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[183])))
	lE = m.Env.PyDict_SetItem(m, lC, lD, X)
	a = m.M
	if lE < fy {
		a4 = X
		a5 = bB
		a6 = fy
		goto l
	}
	fA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fA {
		goto ax
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fB
	if fB != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ax:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bD
	lF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn5713(m, lF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bD
	lG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn5713(m, lG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bD
	lH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5713(m, lH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bD
	goto am
bC:
	lQ = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[195])))
	ax = Fn5720(m, lR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	fF = 197
	if ax == 0 {
		aS = fF
		goto i
	}
	fG = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[160])))
	lT = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[200])))
	lU = m.Env.PyDict_SetItem(m, lS, lT, ax)
	a = m.M
	if lU < 0 {
		aS = fF
		goto i
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fH {
		goto ay
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fI
	if fI != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ay:
	lV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[190])))
	ay = Fn5720(m, lW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	fJ = 198
	if ay == 0 {
		aS = fJ
		goto i
	}
	fK = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[160])))
	lY = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[201])))
	lZ = m.Env.PyDict_SetItem(m, lX, lY, ay)
	a = m.M
	if lZ < 0 {
		aS = fJ
		goto i
	}
	fL = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fL {
		goto az
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fM
	if fM != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
az:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bF
	l1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn5713(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bF
	l2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5713(m, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bF
	l3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn5713(m, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bF
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5728(m, a3, l4, l5, l6)
	a = m.M
	goto am
aA:
	c = 0
	d = iz
	e = 1
	goto a
p:
	c = b4
	d = 264
	e = b5
	goto a
f:
	b1 = aQ
	b2 = aR
	b3 = 0
	goto H
bJ:
	o1 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	o2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	o3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5728(m, aD, o1, o2, o3)
	a = m.M
	iz = be
	goto aA
b0:
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[210])))
	ab = m.Env.PyNumber_InPlaceAdd(m, aF, mG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	if ab == 0 {
		bd = aF
		be = cQ
		bf = f9
		goto o
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gc {
		goto aB
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gd
	if gd != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aB:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cR
	ge = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[160])))
	mI = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[185])))
	mJ = m.Env.PyDict_SetItem(m, mH, mI, ab)
	a = m.M
	if cR <= mJ {
		goto b1
	}
	bd = cR
	be = cQ
	bf = ab
	goto o
bH:
	mz = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[203])))
	aE = Fn5729(m, aa, f4)
	a = m.M
	if aE != 0 {
		goto b2
	}
	bd = aa
	be = cP
	bf = 0
	goto o
bF:
	mw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	mx = *(*int32)(unsafe.Add(a, uint32(b)+64))
	my = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn5728(m, az, mw, mx, my)
	a = m.M
	iz = bb
	goto aA
b3:
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[160])))
	mc = m.Env.PyDict_SetItem(m, mb, fP, aA)
	a = m.M
	if mc < 0 {
		ba = Z
		bb = fO
		bc = aA
		goto n
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fR {
		goto aC
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fS
	if fS != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aC:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cM
	fT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fT {
		goto aD
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fU
	if fU != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aD:
	cN = 203
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[185])))
	aB = Fn5720(m, me)
	a = m.M
	if aB != 0 {
		goto b4
	}
	ba = 0
	bb = cN
	bc = cM
	goto n
bD:
	l9 = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[202])))
	aA = Fn5729(m, Z, fP)
	a = m.M
	if aA != 0 {
		goto b3
	}
	fQ = Z
	goto bE
b4:
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[211])))
	aC = m.Env.PyNumber_InPlaceAdd(m, aB, mg)
	a = m.M
	if aC == 0 {
		ba = aB
		bb = cN
		bc = cM
		goto n
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fV {
		goto aE
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fW
	if fW != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aE:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cO
	fX = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[160])))
	mi = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[185])))
	mj = m.Env.PyDict_SetItem(m, mh, mi, aC)
	a = m.M
	if !(cO <= mj) {
		ba = cO
		bb = cN
		bc = aC
		goto n
	}
	fY = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fY {
		goto aF
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fZ
	if fZ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aF:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bG
	mk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5713(m, mk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bG
	ml = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn5713(m, ml)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bG
	mm = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn5713(m, mm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bG
	goto bG
b2:
	mA = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[160])))
	mC = m.Env.PyDict_SetItem(m, mB, f4, aE)
	a = m.M
	if mC < 0 {
		bd = aa
		be = cP
		bf = aE
		goto o
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < f5 {
		goto aG
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = f6
	if f6 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aG:
	f7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f7 {
		goto aH
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f8
	if f8 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aH:
	cQ = 211
	f9 = 0
	mD = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[185])))
	aF = Fn5720(m, mE)
	a = m.M
	if aF != 0 {
		goto b0
	}
	ga = cQ
	gb = f9
	goto bI
b1:
	gf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gf {
		goto aI
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gg
	if gg != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aI:
	mK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn5713(m, mK)
	a = m.M
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cS
	mL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn5713(m, mL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cS
	mM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5713(m, mM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cS
	goto bK
bM:
	cU = m.Env.PyObject_GetIter(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cU
	if cU == 0 {
		b4 = aG
		b5 = ac
		goto p
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(m9)+112))
	if gu == 0 {
		b4 = aG
		b5 = ac
		goto p
	}
	na = *(*int32)(unsafe.Add(a, uint32(u)))
	cV = na
	bK = -1
	bL = gu
	goto bN
q:
	gB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gB {
		goto aJ
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gC
	if gC != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aJ:
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gD
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[180])))
	c0 = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[159])))
	nh = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(nh)+76))
	if gG == gD {
		goto b5
	}
	ni = m.T0[gG].(func(*base.Module, int32, int32, int32) int32)(m, c0, gF, 0)
	a = m.M
	gH = ni
b6:
	gI = 0
	aH = 1
	c1 = 296
	if gH < gI {
		c = gI
		d = c1
		e = aH
		goto a
	}
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[207])))
	c2 = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[159])))
	nk = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(nk)+76))
	if gL == 0 {
		goto b7
	}
	nl = m.T0[gL].(func(*base.Module, int32, int32, int32) int32)(m, c2, gK, 0)
	a = m.M
	gM = nl
b8:
	gN = 0
	if gM < gN {
		c = gN
		d = c1
		e = aH
		goto a
	}
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[201])))
	c3 = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[159])))
	nn = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(nn)+76))
	if gQ == 0 {
		goto b9
	}
	no = m.T0[gQ].(func(*base.Module, int32, int32, int32) int32)(m, c3, gP, 0)
	a = m.M
	gR = no
ca:
	gS = 0
	if gR < gS {
		c = gS
		d = c1
		e = aH
		goto a
	}
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[195])))
	c4 = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[159])))
	nq = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(nq)+76))
	if gV == 0 {
		goto cb
	}
	nr = m.T0[gV].(func(*base.Module, int32, int32, int32) int32)(m, c4, gU, 0)
	a = m.M
	gW = nr
cc:
	gX = 0
	c5 = 297
	if gW < gX {
		c = gX
		d = c5
		e = aH
		goto a
	}
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[197])))
	c6 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[159])))
	nt = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(nt)+76))
	if g0 == 0 {
		goto cd
	}
	nu = m.T0[g0].(func(*base.Module, int32, int32, int32) int32)(m, c6, gZ, 0)
	a = m.M
	g1 = nu
ce:
	g2 = 0
	if g1 < g2 {
		c = g2
		d = c5
		e = aH
		goto a
	}
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[193])))
	c7 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[159])))
	nw = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(nw)+76))
	if g5 == 0 {
		goto cf
	}
	nx = m.T0[g5].(func(*base.Module, int32, int32, int32) int32)(m, c7, g4, 0)
	a = m.M
	g6 = nx
cg:
	c8 = 0
	if g6 < c8 {
		c = c8
		d = c5
		e = aH
		goto a
	}
	aI = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI
	if aI == 0 {
		A = c8
		goto e
	}
	g7 = 0
	g8 = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[160])))
	nA = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[212])))
	nB = m.Env.PyDict_SetItem(m, nz, nA, aI)
	a = m.M
	if nB < g7 {
		A = g7
		goto e
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < g9 {
		goto d
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ha
	if ha != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto d
bO:
	cZ = m.T0[bi].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cZ
	if cZ != 0 {
		bj = cZ
		c9 = I
		goto bQ
	}
	gA = m.Env.PyErr_Occurred(m)
	a = m.M
	if gA == 0 {
		goto q
	}
	ne = m.G25
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	ng = Fn5730(m, gA, nf)
	a = m.M
	if ng != 0 {
		goto ch
	}
	c = 0
	d = 264
	e = 1
	goto a
ap:
	*(*int32)(unsafe.Add(a, uint32(cY))) = gz + 1
	bN = cY
	goto aq
bP:
	if gw <= I {
		goto q
	}
	cX = *(*int32)(unsafe.Add(a, uint32(J+I<<2+16)))
	gy = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < gy {
		bN = cX
		goto aq
	}
	gz = gy
	cY = cX
	goto ap
ch:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
b5:
	nj = m.Env.PyObject_SetAttr(m, c0, gF, int32(0))
	a = m.M
	gH = nj
	goto b6
b7:
	nm = m.Env.PyObject_SetAttr(m, c2, gK, int32(0))
	a = m.M
	gM = nm
	goto b8
b9:
	np = m.Env.PyObject_SetAttr(m, c3, gP, int32(0))
	a = m.M
	gR = np
	goto ca
cb:
	ns = m.Env.PyObject_SetAttr(m, c4, gU, int32(0))
	a = m.M
	gW = ns
	goto cc
cd:
	nv = m.Env.PyObject_SetAttr(m, c6, gZ, int32(0))
	a = m.M
	g1 = nv
	goto ce
cf:
	ny = m.Env.PyObject_SetAttr(m, c7, g4, int32(0))
	a = m.M
	g6 = ny
	goto cg
bR:
	nI = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[207])))
	bl = Fn5720(m, nJ)
	a = m.M
	if bl == 0 {
		hg = 0
		bR = z
		bS = hg
		bT = hg
		goto G
	}
	nK = *(*int32)(unsafe.Add(a, uint32(z)+4))
	nL = m.G21
	if nK == nL {
		goto ci
	}
	bm = z
	hl = -2147483647
	da = 0
	hm = b + 44
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bl
	K = Fn5724(m, bm, hm, hl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	Fn5713(m, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	hn = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hn {
		goto aK
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ho
	if ho != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	hp = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hp {
		goto aL
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hq
	if hq != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aL:
	hr = 0
	if K != 0 {
		goto ck
	}
	hz = 0
	hA = hr
	goto bS
ci:
	bO = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(z)+8))
	hh = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hh {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = hh + 1
cl:
	hi = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hi {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = hi + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bP
	hj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hj {
		goto aM
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hk
	if hk != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aM:
	bm = bP
	hl = 2
	da = bO
	hm = b + 40
	goto cj
ck:
	nM = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[160])))
	hs = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hs {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = hs + 1
cn:
	nN = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[207])))
	aJ = Fn5720(m, nO)
	a = m.M
	if aJ == 0 {
		bR = L
		bS = K
		bT = hr
		goto G
	}
	nP = m.Env.PyObject_SetItem(m, L, aJ, K)
	a = m.M
	if !(0 <= nP) {
		bR = L
		bS = K
		bT = aJ
		goto G
	}
	ht = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ht {
		goto aN
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hu
	if hu != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	hv = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hv {
		goto aO
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hw
	if hw != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	hx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hx {
		goto aP
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hy
	if hy != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aP:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bQ
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5713(m, nQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bQ
	nR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn5713(m, nR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bQ
	nS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn5713(m, nS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bQ
	I = c9
	goto ao
bT:
	db = m.G1
	Fn5726(m, db+67051, 268, db+3406)
	a = m.M
	Fn5727(m, bk, b+52, b+56, b+72)
	a = m.M
	nW = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[207])))
	j = Fn5720(m, nW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	hB = 276
	if j == 0 {
		aQ = s
		aR = hB
		goto f
	}
	dc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	nX = m.G20
	if dc != nX {
		goto co
	}
	hC = *(*int32)(unsafe.Add(a, uint32(j)))
	if hC <= 1073741823 {
		goto cp
	}
	l = j
I:
	oa = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[207])))
	k = Fn5720(m, ob)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	hF = 289
	if k != 0 {
		goto cq
	}
	o = s
	p = hF
	q = 0
	r = l
	goto c
aQ:
	if 1073741823 < dd {
		l = bV
		goto I
	}
	hE = dd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hE
	if hE != 0 {
		l = bV
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = bV
	goto I
co:
	nY = m.G34
	if dc != nY {
		goto cr
	}
	nZ = m.G34
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)+44))
	n1 = m.T0[n0].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	bU = n1
aR:
	if bU == 0 {
		aQ = s
		aR = hB
		goto f
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(j)))
	dd = n9
	bV = bU
	goto aQ
cp:
	hD = hC + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = hD
	dd = hD
	bV = j
	goto aQ
cr:
	n2 = m.G33
	if dc == n2 {
		n3 = m.G33
		n4 = *(*int32)(unsafe.Add(a, uint32(n3)+44))
		n5 = m.T0[n4].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		bU = n5
		goto aR
	}
	n6 = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[165])))
	n8 = m.Env.PyObject_Format(m, j, n7)
	a = m.M
	bU = n8
	goto aR
cq:
	de = *(*int32)(unsafe.Add(a, uint32(k)+4))
	oc = m.G20
	if de != oc {
		goto cs
	}
	hG = *(*int32)(unsafe.Add(a, uint32(k)))
	if hG <= 1073741823 {
		goto ct
	}
	v = k
J:
	dg = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = op
	oq = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = oq
	or = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = or
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	hJ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	os = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ot = *(*int32)(unsafe.Add(a, uint32(v)+8))
	hK = *(*int32)(unsafe.Add(a, uint32(v)+16))
	hL = 25
	hM = 31
	hN = 2
	hO = 7
	aK = Fn5731(m, b+80, 5, os+ot+773, hK<<(uint(hL)%32)>>(uint(hM)%32)+int32(uint32(hK)>>(uint(hN)%32))&hO|(hJ<<(uint(hL)%32)>>(uint(hM)%32)+int32(uint32(hJ)>>(uint(hN)%32))&hO))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	hP = 275
	if aK == 0 {
		o = s
		p = hP
		q = v
		r = l
		goto c
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hQ {
		goto aS
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hR
	if hR != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aS:
	hS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hS {
		goto aT
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hT
	if hT != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aT:
	bn = 0
	hU = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[160])))
	ov = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[216])))
	ow = m.Env.PyDict_SetItem(m, ou, ov, aK)
	a = m.M
	if ow < bn {
		aQ = bn
		aR = hP
		goto f
	}
	hV = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hV {
		goto aU
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hW
	if hW != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aU:
	ox = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[216])))
	aL = Fn5720(m, oy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	ad = 291
	if aL == 0 {
		aQ = bn
		aR = ad
		goto f
	}
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		aQ = bn
		aR = ad
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	oz = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[217])))
	aM = Fn5724(m, oA, b+44, -2147483648)
	a = m.M
	if aM == 0 {
		b1 = bn
		b2 = ad
		b3 = t
		goto H
	}
	hX = 0
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[218])))
	oD = m.Env.PyDict_SetItem(m, t, oC, aM)
	a = m.M
	if oD < hX {
		o = hX
		p = ad
		q = t
		r = aM
		goto c
	}
	hY = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hY {
		goto aV
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hZ
	if hZ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aV:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n != 0 {
		goto cu
	}
	b1 = 0
	b2 = ad
	b3 = t
	goto H
aW:
	if 1073741823 < df {
		v = bX
		goto J
	}
	hI = df + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hI
	if hI != 0 {
		v = bX
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	v = bX
	goto J
cs:
	od = m.G34
	if de != od {
		goto cv
	}
	oe = m.G34
	of = *(*int32)(unsafe.Add(a, uint32(oe)+44))
	og = m.T0[of].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	bW = og
aX:
	if bW != 0 {
		goto cw
	}
	o = s
	p = hF
	q = 0
	r = l
	goto c
ct:
	hH = hG + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = hH
	df = hH
	bX = k
	goto aW
cv:
	oh = m.G33
	if de == oh {
		oi = m.G33
		oj = *(*int32)(unsafe.Add(a, uint32(oi)+44))
		ok = m.T0[oj].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		bW = ok
		goto aX
	}
	ol = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[165])))
	on = m.Env.PyObject_Format(m, k, om)
	a = m.M
	bW = on
	goto aX
cw:
	oo = *(*int32)(unsafe.Add(a, uint32(k)))
	df = oo
	bX = bW
	goto aW
cu:
	h0 = 0
	h1 = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[160])))
	oF = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[219])))
	oG = m.Env.PyDict_SetItem(m, oE, oF, n)
	a = m.M
	if !(h0 <= oG) {
		o = h0
		p = ad
		q = t
		r = n
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bo {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bo + 1
	if bo == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bo
	if bo != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	bY = Fn5732(m, aL, t, n)
	a = m.M
	if bY == 0 {
		o = n
		p = ad
		q = t
		r = 0
		goto c
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < h2 {
		goto aY
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = h3
	if h3 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	h4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < h4 {
		goto aZ
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = h5
	if h5 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aZ:
	h6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < h6 {
		goto a0
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = h7
	if h7 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a0:
	h8 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < h8 {
		goto a1
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = h9
	if h9 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
a1:
	ia = 0
	bZ = 292
	oH = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[219])))
	aN = Fn5720(m, oI)
	a = m.M
	if aN == 0 {
		ib = 0
		o = ib
		p = bZ
		q = ib
		r = ia
		goto c
	}
	oJ = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[207])))
	aO = Fn5720(m, oK)
	a = m.M
	if aO != 0 {
		goto cx
	}
	ic = 0
cy:
	o = ic
	p = bZ
	q = 0
	r = aN
	goto c
cz:
	id = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < id {
		goto a2
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ie
	if ie != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a2:
	ig = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ig {
		goto a3
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ih
	if ih != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a3:
	oL = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[160])))
	ii = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ii {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ii + 1
cA:
	oM = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[207])))
	aP = Fn5720(m, oN)
	a = m.M
	if aP == 0 {
		o = N
		p = bZ
		q = ae
		r = ia
		goto c
	}
	oO = m.Env.PyObject_SetItem(m, N, aP, ae)
	a = m.M
	if 0 <= oO {
		goto cB
	}
	o = N
	p = bZ
	q = ae
	r = aP
	goto c
cx:
	ae = Fn5733(m, aN, aO)
	a = m.M
	if ae != 0 {
		goto cz
	}
	ic = aO
	goto cy
cB:
	ij = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ij {
		goto a4
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ik
	if ik != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a4:
	il = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < il {
		goto a5
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = im
	if im != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
a5:
	in = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < in {
		goto a6
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = io
	if io != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a6:
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[216])))
	dh = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[159])))
	oP = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	ir = *(*int32)(unsafe.Add(a, uint32(oP)+76))
	if ir == 0 {
		goto cC
	}
	oQ = m.T0[ir].(func(*base.Module, int32, int32, int32) int32)(m, dh, iq, 0)
	a = m.M
	is = oQ
cD:
	it = 0
	iu = 293
	if is < it {
		aQ = it
		aR = iu
		goto f
	}
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[219])))
	di = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[159])))
	oS = *(*int32)(unsafe.Add(a, uint32(di)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(oS)+76))
	if ix == 0 {
		goto cE
	}
	oT = m.T0[ix].(func(*base.Module, int32, int32, int32) int32)(m, di, iw, 0)
	a = m.M
	iy = oT
cF:
	b0 = 0
	if iy < b0 {
		o = b0
		p = iu
		q = b0
		r = b0
		goto c
	}
	oV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5713(m, oV)
	a = m.M
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dj
	oW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn5713(m, oW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dj
	oX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn5713(m, oX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dj
	oY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	oZ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	o0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn5728(m, bk, oY, oZ, o0)
	a = m.M
	I = c9
	goto ao
cC:
	oR = m.Env.PyObject_SetAttr(m, dh, iq, int32(0))
	a = m.M
	is = oR
	goto cD
cE:
	oU = m.Env.PyObject_SetAttr(m, di, iw, int32(0))
	a = m.M
	iy = oU
	goto cF
ba:
	ph = m.Env.PyErr_Occurred(m)
	a = m.M
	if ph != 0 {
		goto d
	}
	pi = m.G1
	pj = m.G3
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	m.Env.PyErr_SetString(m, pk, pi+67046)
	a = m.M
	goto d
bc:
	i8 = 0
	goto bd
}
func Fn9010(m *base.Module, l0 int32) int32 {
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
	c6 = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[220])))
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
	m.Env.PyErr_SetString(m, ip, in+90470)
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
	*(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[220]))) = l0
	aH = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[221]))) = aH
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
	db = m.Env.PyImport_AddModuleRef(m, da+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[222]))) = db
	if db == 0 {
		C = x
		goto e
	}
	dc = m.G1
	dd = m.Env.PyImport_AddModuleRef(m, dc+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[223]))) = dd
	if dd == 0 {
		C = x
		goto e
	}
	de = 0
	bp = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[220])))
	ir = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[222])))
	is = m.Env.PyObject_SetAttrString(m, iq, bp+76223, ir)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = br + 21679
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = br + 49329
	dg = b + 64
	iu = m.Env.PyOS_snprintf(m, dg, int32(200), br+66380, b+df)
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
	ig = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[220])))
	if ig == 0 {
		goto aw
	}
	pd = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[221])))
	if aG^1|base.B2i32(pe == 0) != 0 {
		bo = ig
		goto ax
	}
	c4 = m.G1
	Fn9023(m, c4+21674, aF, c4+2340)
	a = m.M
	ih = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[220])))
	if ih == 0 {
		goto f
	}
	bo = ih
ax:
	pf = m.G1
	*(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[220]))) = 0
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
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[220])))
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
	*(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[224]))) = dh
	if dh == bt {
		l = bt
		n = x
		goto c
	}
	bu = 0
	di = m.G1
	dj = m.Env.PyBytes_FromStringAndSize(m, di+95378, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[225]))) = dj
	if dj == bu {
		l = bu
		n = x
		goto c
	}
	bv = 0
	dk = m.G1
	dl = m.Env.PyUnicode_FromStringAndSize(m, dk+95378, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[226]))) = dl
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
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(ix+507392+bx))))
	J = dn
	aI = iy | 65280
	F = bx + 1
aB:
	if aI&1 == 0 {
		goto aC
	}
	iz = m.G1
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(iz+507392+F))))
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
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(iE+504848+aM))))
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
	dq = iB + 507392 + F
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
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(iC+507392+F+2))))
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
	m.Env.PyErr_SetString(m, pb, o9+64509)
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
	iH = int32(*(*uint16)(unsafe.Add(a, uint32(dy+507296+aP+96))))
	dz = iH & 2047
	dA = m.Env.PyBytes_FromStringAndSize(m, X+bF, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dy+913076+aP+2796))) = dA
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
	*(*int32)(unsafe.Add(a, uint32(iG+913076+aM+260))) = aO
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
	iJ = *(*int32)(unsafe.Add(a, uint32(iI+913076+bH)))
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
	*(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[227]))) = dI
	if dI == bI {
		l = bI
		n = dG
		goto c
	}
	aQ = 1
	iM = m.G1
	dJ = m.Env.PyLong_FromLong(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[228]))) = dJ
	if dJ == 0 {
		C = aQ
		goto e
	}
	iN = m.G1
	dK = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[229]))) = dK
	if dK == 0 {
		C = aQ
		goto e
	}
	iO = m.G1
	dL = m.Env.PyLong_FromLong(m, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[230]))) = dL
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
	iQ = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = iQ
	dM = 1
	Z = m.Env.PyTuple_Pack(m, dM, b)
	a = m.M
	if Z == 0 {
		goto aP
	}
	dN = m.G1
	dO = Fn9011(m, 0, dN+771168, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[231]))) = dO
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
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[231])))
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
	iV = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[231])))
	dT = Fn9011(m, iV, bK+771256, dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[232]))) = dT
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
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[233])))
	if iY == 0 {
		goto aT
	}
	dU = 0
	bL = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[220])))
	i0 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[234])))
	i1 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[235])))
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
	i4 = m.Env.PyDict_GetItemString(m, bM, i3+21679)
	a = m.M
	if i4 != 0 {
		goto aU
	}
	dW = 0
	dX = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[220])))
	i6 = m.Env.PyDict_SetItemString(m, bM, dX+21679, i5)
	a = m.M
	if i6 < dW {
		p = dW
		goto d
	}
aU:
	dY = 0
	i7 = Fn9012(m)
	a = m.M
	if i7 < dY {
		p = dY
		goto d
	}
	dZ = 0
	i8 = Fn9013(m)
	a = m.M
	if i8 < dZ {
		p = dZ
		goto d
	}
	d0 = 0
	i9 = Fn9014(m)
	a = m.M
	if i9 < d0 {
		p = d0
		goto d
	}
	d1 = 0
	ja = Fn9015(m)
	a = m.M
	if ja < d1 {
		p = d1
		goto d
	}
	d2 = 0
	jb = Fn9016(m)
	a = m.M
	if jb < d2 {
		p = d2
		goto d
	}
	d3 = 0
	jc = Fn9017(m)
	a = m.M
	if jc < d3 {
		p = d3
		goto d
	}
	d4 = 0
	bN = 1
	jd = Fn9018(m)
	a = m.M
	if !(d4 <= jd) {
		c = d4
		d = 1
		e = bN
		goto a
	}
	aR = 0
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[236])))
	aS = Fn9019(m, jf, aR, aR)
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
	jg = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[221])))
	jh = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[236])))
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
	Fn9020(m, aa, b+60, b+52, b+48)
	a = m.M
	ea = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[238])))
	bQ = Fn9019(m, jk, b+64, 1)
	a = m.M
	if bQ == bP {
		bR = bP
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bQ
	eb = 0
	jl = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[237])))
	K = Fn9021(m, bQ, ec)
	a = m.M
	if K == eb {
		bR = eb
		goto v
	}
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[221])))
	jo = m.Env.PyDict_SetItem(m, jn, ec, K)
	a = m.M
	if 0 <= jo {
		goto aV
	}
	bR = K
v:
	jp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9009(m, jp)
	a = m.M
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ed
	Fn9009(m, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ed
	jq = m.G3
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = Fn9022(m, aa, jr)
	a = m.M
	if js != 0 {
		goto aW
	}
	ei = 29
aX:
	jA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	jC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9025(m, aa, jA, jB, jC)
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
	Fn9020(m, ab, b+48, b+52, b+60)
	a = m.M
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[239])))
	bT = 0
	L = Fn9019(m, jK, bT, bT)
	a = m.M
	if L == bT {
		goto x
	}
	ek = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[221])))
	jM = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[240])))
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
	Fn9009(m, jO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV
	jP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9009(m, jP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aV
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9009(m, jQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
aZ:
	o = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j8
	j9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ka
	pm = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = pm
	kb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = kb
	kc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ke
	pn = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = base.I64_rotl(pn, int64(32))
	kf = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kh
	bV = Fn9026(m, b+64, 14)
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
	Fn9009(m, jD)
	a = m.M
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ej
	jE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9009(m, jE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ej
	jF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9009(m, jF)
	a = m.M
	jG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	jI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9025(m, aa, jG, jH, jI)
	a = m.M
	goto w
aW:
	aU = m.G1
	Fn9023(m, aU+21679, 29, aU+2340)
	a = m.M
	Fn9024(m, aa, b+56, b+44, b+40)
	a = m.M
	jw = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[221])))
	jx = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[237])))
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
	Fn9009(m, jt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	ju = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9009(m, ju)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aT
	jv = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9009(m, jv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aT
	goto w
x:
	jR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9009(m, jR)
	a = m.M
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aW
	Fn9009(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aW
	Fn9009(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aW
	jS = m.G3
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = Fn9022(m, ab, jT)
	a = m.M
	if jU != 0 {
		goto a2
	}
	en = 34
a3:
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9025(m, ab, jZ, j0, j1)
	a = m.M
	h2 = en
	goto aY
a4:
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9009(m, j2)
	a = m.M
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bU
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9009(m, j3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bU
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9009(m, j4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bU
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9025(m, ab, j5, j6, j7)
	a = m.M
	goto aZ
a2:
	aX = m.G1
	Fn9023(m, aX+21679, 34, aX+2340)
	a = m.M
	Fn9024(m, ab, b+40, b+44, b+56)
	a = m.M
	jV = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[221])))
	jW = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[240])))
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
	ki = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[221])))
	kj = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[253])))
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
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[236])))
	ac = Fn9027(m, km)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	if ac == 0 {
		g = es
		h = 45
		i = 1
		goto b
	}
	kn = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[254])))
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
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[255])))
	ey = Fn9028(m, G, ks)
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
	kt = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[221])))
	ku = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[241])))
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
	kC = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[221])))
	kD = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[242])))
	kE = m.G11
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
	kw = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kw
	po = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = po
	eG = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eG
	kx = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kx
	ky = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ky
	pp = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = base.I64_rotl(pp, int64(32))
	P = Fn9026(m, b+64, 9)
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
	kz = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[221])))
	kA = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[241])))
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
	kG = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[221])))
	kH = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[262])))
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
	kK = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[243])))
	kL = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[263])))
	kM = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[264])))
	f = Fn9029(m, kK, kL, kM)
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
	kN = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[265])))
	kO = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[263])))
	kP = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[221])))
	kQ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[266])))
	b3 = Fn9030(m, ad+770832, b2, kN, b2, kO, kP, kQ)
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
	b4 = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(kT)+64)) = b4
	eP = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < eP {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = eP + 1
ba:
	kU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kV = m.G9
	kW = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[268])))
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
	kZ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[269])))
	k0 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[263])))
	k1 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[221])))
	k2 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[270])))
	b6 = Fn9030(m, ae+770848, aZ, kZ, aZ, k0, k1, k2)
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
	b7 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(k5)+64)) = b7
	eW = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < eW {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = eW + 1
be:
	k6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k7 = m.G9
	k8 = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[245])))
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
	lb = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[272])))
	lc = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[263])))
	ld = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[221])))
	le = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[273])))
	b9 = Fn9030(m, af+770864, a0, lb, a0, lc, ld, le)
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
	ca = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(lh)+64)) = ca
	e3 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < e3 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = e3 + 1
bi:
	li = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lj = m.G9
	lk = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[274])))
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
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[275])))
	lp = m.G12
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
	lr = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[276])))
	ls = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[263])))
	lt = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[221])))
	lu = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[277])))
	r = Fn9030(m, ag+770880, a1, lr, a1, ls, lt, lu)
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
	lx = m.G9
	ly = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[249])))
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
	lB = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[278])))
	lC = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[263])))
	lD = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[221])))
	lE = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[279])))
	y = Fn9030(m, ah+770896, a2, lB, a2, lC, lD, lE)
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
	lH = m.G9
	lI = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[280])))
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
	lL = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[281])))
	lM = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[263])))
	lN = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[221])))
	lO = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[282])))
	s = Fn9030(m, ai+770912, a3, lL, a3, lM, lN, lO)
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
	cg = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(s)+64)) = cg
	fr = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fr {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = fr + 1
bq:
	lR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lS = m.G9
	lT = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[244])))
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
	lW = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[283])))
	lX = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[263])))
	lY = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[221])))
	lZ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[284])))
	t = Fn9030(m, aj+770928, a4, lW, a4, lX, lY, lZ)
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
	ch = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = ch
	fy = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < fy {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = fy + 1
bt:
	l3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l4 = m.G9
	l5 = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[285])))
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
	l8 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[286])))
	l9 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[263])))
	ma = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[221])))
	mb = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[287])))
	u = Fn9030(m, ak+770944, a5, l8, a5, l9, ma, mb)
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
	ci = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(u)+64)) = ci
	fF = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < fF {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = fF + 1
bw:
	me = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mf = m.G9
	mg = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[288])))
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
	mj = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[289])))
	mk = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[263])))
	ml = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[221])))
	mm = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[290])))
	v = Fn9030(m, al+770960, a6, mj, a6, mk, ml, mm)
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
	cj = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = cj
	fM = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < fM {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = fM + 1
bz:
	mp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mq = m.G9
	mr = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[291])))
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
	mu = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[292])))
	mv = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[263])))
	mw = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[221])))
	mx = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[293])))
	w = Fn9030(m, am+770976, a7, mu, a7, mv, mw, mx)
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
	ck = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(w)+64)) = ck
	fT = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < fT {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = fT + 1
bC:
	mA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mB = m.G9
	mC = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[294])))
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
	mF = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[295])))
	mG = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[263])))
	mH = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[221])))
	mI = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[296])))
	H = Fn9030(m, an+770992, 2, mF, fZ, mG, mH, mI)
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
	f0 = Fn9031(m, H)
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
	mL = m.G9
	mM = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[297])))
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
	mP = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[243])))
	mQ = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[224])))
	cm = Fn9032(m, mP, mQ, f)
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
	mS = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[221])))
	mT = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[243])))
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
	mW = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[274])))
	mX = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[263])))
	mY = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[221])))
	mZ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[298])))
	z = Fn9030(m, ap+771008, co, mW, co, mX, mY, mZ)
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
	cp = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(z)+64)) = cp
	gj = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < gj {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = gj + 1
bJ:
	cq = 0
	gk = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[221])))
	m3 = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[274])))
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
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[275])))
	m7 = m.G12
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
	m9 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[249])))
	na = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[263])))
	nb = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[221])))
	nc = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[299])))
	cs = Fn9030(m, aq+771024, cr, m9, cr, na, nb, nc)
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
	nf = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[221])))
	ng = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[249])))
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
	nj = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[244])))
	nk = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[263])))
	nl = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[221])))
	nm = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[300])))
	cv = Fn9030(m, as+771040, a8, nj, a8, nk, nl, nm)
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
	cw = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[271])))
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
	nq = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[221])))
	nr = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[244])))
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
	nt = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[285])))
	nu = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[263])))
	nv = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[221])))
	nw = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[301])))
	cy = Fn9030(m, at+771056, a9, nt, a9, nu, nv, nw)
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
	cz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[271])))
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
	nA = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[221])))
	nB = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[285])))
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
	nD = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[245])))
	nE = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[263])))
	nF = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[221])))
	nG = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[302])))
	cB = Fn9030(m, au+771072, ba, nD, ba, nE, nF, nG)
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
	cC = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[271])))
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
	nK = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[221])))
	nL = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[245])))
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
	nN = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[246])))
	nO = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[263])))
	nP = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[221])))
	nQ = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[303])))
	cE = Fn9030(m, av+771088, bb, nN, bb, nO, nP, nQ)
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
	cF = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[304])))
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
	nU = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[221])))
	nV = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[246])))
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
	nX = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[247])))
	nY = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[263])))
	nZ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[221])))
	n0 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[305])))
	cH = Fn9030(m, aw+771104, bc, nX, bc, nY, nZ, n0)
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
	n2 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[221])))
	n3 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[247])))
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
	n6 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[306])))
	n7 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[263])))
	n8 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[221])))
	n9 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[307])))
	cJ = Fn9030(m, ax+771120, bd, n6, bd, n7, n8, n9)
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
	ob = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[221])))
	oc = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[306])))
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
	og = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[306])))
	Q = Fn9027(m, og)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	if Q == 0 {
		c = cL
		d = 716
		e = g0
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	oh = Fn9033(m, Q, b+68, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oh
	cM = 0
	Fn9009(m, cM)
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
	oi = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[308])))
	oj = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[263])))
	ok = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[221])))
	ol = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[309])))
	cN = Fn9030(m, ay+771136, bf, oi, bf, oj, ok, ol)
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
	on = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[221])))
	oo = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[308])))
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
	or = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[310])))
	os = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[263])))
	ot = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[221])))
	ou = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[311])))
	cP = Fn9030(m, az+771152, bg, or, bg, os, ot, ou)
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
	cQ = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[304])))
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
	oy = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[221])))
	oz = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[310])))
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
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[234])))
	cS = Fn9027(m, oC)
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
	oE = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[235])))
	hm = Fn9028(m, cS, oE)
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
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[236])))
	cV = 0
	bi = Fn9019(m, oG, cV, cV)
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
	oH = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[221])))
	oI = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[236])))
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
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[310])))
	R = Fn9027(m, oL)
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
	oM = Fn9033(m, R, b+68, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oM
	cY = 0
	Fn9009(m, cY)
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
	oN = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[221])))
	oO = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[312])))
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
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[312])))
	S = Fn9027(m, oR)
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
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[313])))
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
	oV = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	oW = Fn9033(m, oV, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oW
	Fn9009(m, aC)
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
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[236])))
	B = Fn9027(m, oY)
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
	hI = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[315])))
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
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[312])))
	U = Fn9027(m, o4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U
	if U == 0 {
		c = T
		d = aE
		e = aD
		goto a
	}
	V = Fn9034(m, U)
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
	W = Fn9035(m, V)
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
	o5 = Fn9033(m, I, b+68, -2147483647)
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
	o6 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[221])))
	o7 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[316])))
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
	m.Env.PyErr_SetString(m, pj, ph+21674)
	a = m.M
	goto f
ay:
	ik = 0
	goto az
}
func Fn10490(m *base.Module) int32 {
	a := m.M
	var v, b, k, c, g, w, x, y, z, A, B, l, d, C, D, E int32
	var F, G, H, I, J, K, n, e, L, N, O, P, Q, R, S, T int32
	var U, o, f, V, W, X, Y, Z, aa, ab, ac, p, q, r, i, s int32
	var j, t, u, h int32
	v = m.G0
	b = v - 48
	m.G0 = b
	k = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		h = k
		goto a
	}
	g = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[320])))
	A = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[321])))
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[322])))
	l = Fn10505(m, b+12, b+16, z, A, B, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[323]))) = l
	if l == 0 {
		goto b
	}
	d = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[320])))
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[329])))
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[330])))
	n = Fn10505(m, b+8, b+16, I, J, K, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[331]))) = n
	if n == 0 {
		goto b
	}
	e = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	O = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	S = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[320])))
	T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[334])))
	U = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[335])))
	o = Fn10505(m, b+4, b+16, S, T, U, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[336]))) = o
	if o == 0 {
		goto b
	}
	f = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	X = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[320])))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[340])))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[341])))
	p = Fn10505(m, b, b+16, aa, ab, ac, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[342]))) = p
	if p == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		h = 0
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	i = 0
	if r == i {
		u = i
		goto c
	}
	h = i
a:
	m.G0 = b + 48
	return h
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = u
	goto a
b:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		h = k
		goto a
	}
	j = -1
	t = s + j
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		h = j
		goto a
	}
	u = j
	goto c
}
