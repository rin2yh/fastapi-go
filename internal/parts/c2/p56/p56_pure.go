//go:build !arm64 && !amd64

package p56

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p55"
	"unsafe"
)

func Fn1212(m *base.Module, l0 int32) int32 {
	a := m.M
	var ht, e, hu, c0, hv, hw, hx, c1, c2, bv, cb, c3, c4, c5, c6, c7 int32
	var c8, cc, hy, hz, hA, hB, cd, c9, ce, da, hC, db, cf, hD, dc, hE int32
	var dd, de, df, dg, dh, di, dj, cg, z, aP, dk, dl, ch, hF, hG, aC int32
	var bw, ak, hH, hI, dm, dn, hJ, do, dp, ci, aQ, hK, hL, cj, bx, ck int32
	var cl, by, bz, cm, cn, bA, co, hM, dq, dr, bB, hN, bC, ds, dt, hO int32
	var du, dv, cp, bD, dw, hP, dx, dy, cq, cr, dz, dA, dB, dC, dD, cs int32
	var hQ, hR, hS, dE, hT, hU, dF, aR, dG, dH, dI, dJ, hV, hW, dK, hX int32
	var hY, hZ, h0, ct, h1, h2, h3, h4, cu, h5, h6, dL, h7, h8, h9, ia int32
	var dM, ib, dN, ic, aD, id, cv, ie, ig, ih, N, dO, dP, bE, dQ, aE int32
	var dR, ii, ij, ik, dS, dT, aF, dU, il, im, in, dV, dW, dX, dY, dZ int32
	var io, ip, al, d0, iq, d1, aG, d2, ir, is, it, d3, d4, d5, d6, iu int32
	var iv, iw, aH, aI, d7, d8, v, bF, d9, ea, eb, bG, c, aJ, ec, ed int32
	var d, aK, ee, ef, eg, ix, b, bH, eh, iy, iz, ei, ej, A, ek, el int32
	var bI, em, iA, iB, iC, en, eo, iD, iE, iF, cw, ep, iG, iH, iI, aS int32
	var iJ, iK, iL, iM, Q, iN, aT, iO, iP, iQ, eq, iR, iS, er, es, et int32
	var eu, bJ, E, ev, ew, iT, iU, iV, cx, ex, iW, iX, iY, aU, iZ, i0 int32
	var i1, i2, R, i3, aV, i4, i5, i6, ey, i7, i8, ez, eA, eB, eC, B int32
	var eD, eE, bK, eF, i9, ja, jb, eG, eH, jc, jd, je, cy, eI, jf, jg int32
	var jh, aW, ji, jj, jk, jl, O, jm, jn, cz, eJ, aX, jo, jp, jq, eK int32
	var jr, js, eL, eM, eN, eO, aY, C, eP, eQ, jt, ju, jv, eR, eS, jw int32
	var jx, jy, cA, eT, jz, jA, jB, aZ, jC, jD, jE, jF, S, jG, a0, jH int32
	var jI, jJ, eU, jK, jL, eV, eW, eX, eY, T, eZ, cB, e0, e1, jM, jN int32
	var jO, a1, jP, jQ, jR, jS, U, jT, a2, jU, jV, jW, e2, jX, jY, e3 int32
	var e4, e5, e6, cC, V, cD, e7, jZ, j0, j1, a3, j2, j3, j4, j5, W int32
	var j6, a4, j7, j8, j9, e8, ka, kb, e9, fa, fb, fc, D, fd, fe, bL int32
	var ff, kc, kd, ke, fg, fh, kf, kg, kh, cE, fi, ki, kj, kk, a5, kl int32
	var km, kn, ko, X, kp, a6, kq, kr, ks, fj, kt, ku, fk, fl, fm, fn int32
	var bM, F, fo, fp, kv, kw, kx, cF, fq, ky, kz, kA, a7, kB, kC, kD int32
	var kE, Y, kF, a8, kG, kH, kI, fr, kJ, kK, fs, ft, fu, fv, kL, kM int32
	var am, fw, kN, fx, fy, kO, kP, kQ, fz, fA, fB, fC, fD, fE, fF, fG int32
	var kR, kS, aL, w, a9, fH, fI, fJ, cG, x, cH, fK, fL, fM, y, fN int32
	var cI, fO, kT, kU, u, fP, kV, kW, fQ, fR, cJ, an, kX, kY, Z, G int32
	var fS, fT, kZ, k0, k1, cK, fU, k2, k3, k4, ba, k5, k6, k7, k8, ao int32
	var k9, bb, ap, fV, fW, fX, fY, la, lb, lc, fZ, ld, le, f0, f1, f2 int32
	var f3, f4, bc, lf, lg, aq, f5, aj, f6, f7, lh, li, lj, bd, lk, ll int32
	var lm, ln, ar, lo, be, as, f8, f9, ga, gb, lp, lq, lr, gc, ls, lt int32
	var gd, ge, gf, gg, cL, at, lu, lv, aa, H, gh, gi, lw, lx, ly, cM int32
	var gj, lz, lA, lB, bf, lC, lD, lE, lF, au, lG, bg, av, gk, gl, gm int32
	var gn, lH, lI, lJ, gp, lK, lL, gq, gr, gs, gt, gu, lM, lN, aw, lO int32
	var gv, gw, lP, lQ, lR, gx, gy, gz, gA, gB, gC, gD, gE, lS, lT, aM int32
	var gF, gG, lU, lV, lW, gH, gI, aN, gJ, gK, lX, lY, lZ, gL, gM, gN int32
	var gO, gP, cN, gQ, gR, gS, gT, bN, cO, gU, gV, gW, I, J, K, L int32
	var gX, bO, gY, h, i, j, k, l, n, gZ, o, p, q, r, s, t int32
	var cP, cQ, cR, cS, cT, bh, cU, cV, g0, g1, g2, aO, ab, ac, ad, P int32
	var ae, af, ag, ah, ai, g3, g4, bP, bQ, bR, bS, bT, bU, bV, bW, g5 int32
	var g6, bi, bj, bk, bl, bm, bn, bo, bX, bY, bZ, b0, b1, b2, b3, g7 int32
	var g8, bp, bq, br, bs, bt, bu, b4, b5, b6, b7, b8, b9, g9, ha, ax int32
	var ay, az, aA, aB, hb, hc, hd, he, hf, hg, hh, hi, hj, l1, l2, l3 int32
	var cW, cX, hk, hl, hm, hn, f, g, l4, ho, l5, l6, cY, hp, ca, l7 int32
	var hq, hr, l8, l9, ma, mb, mc, md, hs, cZ int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = hC, iN, i3, jm, jG, jT, j6, kp, kF, kN, k9, lo, lG, lO
	ht = m.G0
	e = ht - 256
	m.G0 = e
	hu = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[0])))
	if c0 == 0 {
		goto aD
	}
	if c0 != l0 {
		goto aE
	}
	cZ = 0
D:
	m.G0 = e + 256
	return cZ
aD:
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c1 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c1 + 1
aF:
	c2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[0]))) = l0
	bv = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[1]))) = bv
	cb = 0
	if bv != 0 {
		goto aG
	}
	f = cb
	g = 1
a:
	l4 = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[0])))
	if ho == 0 {
		goto aH
	}
	l5 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[1])))
	if f^1|base.B2i32(l6 == 0) != 0 {
		ca = ho
		goto aI
	}
	cY = m.G1
	Fn1228(m, cY+6337, g, cY+1388)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[0])))
	if hp == 0 {
		goto e
	}
	ca = hp
aI:
	l7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[0]))) = 0
	hq = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < hq {
		goto e
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = hr
	if hr != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
e:
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[0])))
	if md != 0 {
		goto aJ
	}
	hs = -1
aK:
	cZ = hs
	goto D
aE:
	hv = m.G1
	hw = m.G6
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	m.Env.PyErr_SetString(m, hx, hv+118494)
	a = m.M
	cZ = -1
	goto D
aG:
	c3 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < c3 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = c3 + 1
aL:
	c4 = m.G1
	c5 = m.Env.PyImport_AddModuleRef(m, c4+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[2]))) = c5
	if c5 == 0 {
		f = cb
		g = 1
		goto a
	}
	c6 = m.G1
	c7 = m.Env.PyImport_AddModuleRef(m, c6+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[3]))) = c7
	if c7 == 0 {
		f = cb
		g = 1
		goto a
	}
	c8 = 0
	cc = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[0])))
	hz = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[2])))
	hA = m.Env.PyObject_SetAttrString(m, hy, cc+95811, hz)
	a = m.M
	if !(c8 <= hA) {
		f = c8
		g = 1
		goto a
	}
	hB = m.G7
	cd = *(*int32)(unsafe.Add(a, uint32(hB)))
	if cd&-65536 == 51314688 {
		goto aM
	}
	c9 = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(cd) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(cd)>>(uint(c9)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	ce = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ce + 6342
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ce + 54375
	da = e + 48
	hC = m.Env.PyOS_snprintf(m, da, int32(200), ce+72655, e+c9)
	a = m.M
	db = 1
	cf = 0
	hD = m.Env.PyErr_WarnEx(m, cf, da, db)
	a = m.M
	if hD < cf {
		f = cf
		g = db
		goto a
	}
aM:
	dc = 0
	hE = m.G1
	dd = m.Env.PyTuple_New(m, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[4]))) = dd
	if dd == 0 {
		f = dc
		g = 1
		goto a
	}
	de = 0
	df = m.G1
	dg = m.Env.PyBytes_FromStringAndSize(m, df+125320, de)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[5]))) = dg
	if dg == 0 {
		f = de
		g = 1
		goto a
	}
	dh = 0
	di = m.G1
	dj = m.Env.PyUnicode_FromStringAndSize(m, di+125320, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[6]))) = dj
	if dj == 0 {
		f = dh
		g = 1
		goto a
	}
	cg = 0
	z = m.Env.PyBytes_FromStringAndSize(m, cg, int32(1074))
	a = m.M
	if z == cg {
		f = cg
		g = 1
		goto a
	}
	aP = z + 16
	dk = 0
	dl = dk
	ch = dk
aN:
	hF = m.G1
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(hF+183712+ch))))
	aC = dl
	bw = hG | 65280
	ak = ch + 1
aO:
	if bw&1 == 0 {
		goto aP
	}
	hH = m.G1
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(hH+183712+ak))))
	*(*uint8)(unsafe.Add(a, uint32(aP+aC))) = uint8(hI)
	dm = 1
	by = aC + dm
	bz = ak + dm
aQ:
	if 1074 <= uint32(by) {
		goto aR
	}
	if bw&512 == 0 {
		dl = by
		ch = bz
		goto aN
	}
	aC = by
	bw = int32(uint32(bw) >> 1)
	ak = bz
	goto aO
aR:
	if bz != 760 {
		goto aS
	}
	cm = 0
	cn = cm
	bA = cm
	co = cm
aT:
	hM = m.G1
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(hM+183392+bA))))
	dr = 0
	bB = m.Env.PyUnicode_DecodeUTF8(m, aP+cn, dq, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bB
	if bB == dr {
		bC = bB
		goto E
	}
	if uint32(co) < 6 {
		bC = bB
		goto E
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	hN = *(*int32)(unsafe.Add(a, uint32(e)+48))
	bC = hN
E:
	if bC != 0 {
		goto aU
	}
	ds = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ds {
		goto m
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dt
	if dt != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	f = 0
	g = 1
	goto a
aP:
	dn = ak + 2
	hJ = m.G1
	do = hJ + 183712 + ak
	dp = int32(*(*int8)(unsafe.Add(a, uint32(do))))
	ci = dp & 255
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(do+1))))
	if dp <= -1 {
		goto aV
	}
	cj = dn
	bx = aQ
	ck = ci
F:
	cl = bx + 3
	if cl == 0 {
		goto aW
	}
	base.MemoryCopy(m, aP+aC, aP+(aC-(ck+bx))+-3, cl)
aW:
	by = cl + aC
	bz = cj
	goto aQ
aV:
	if !(base.I32_extend8_s(aQ) < 0) {
		cj = dn
		bx = aQ & 31
		ck = aQ<<2&384 + ci
		goto F
	}
	hK = m.G1
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(hK+183712+ak+2))))
	cj = ak + 3
	bx = hL
	ck = aQ<<7&16256 + ci
	goto F
G:
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	f = hm
	g = hn
	goto a
aS:
	l1 = m.G1
	l2 = m.G6
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.Env.PyErr_SetString(m, l3, l1+71636)
	a = m.M
	cW = 0
	cX = 1
	hk = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hk {
		f = cW
		g = cX
		goto a
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hl
	if hl != 0 {
		f = cW
		g = cX
		goto a
	}
	hm = cW
	hn = cX
	goto G
aX:
	cp = du
	bD = -44
aY:
	dw = m.G1
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(dw+183664+bD+44))))
	dx = hP & 31
	dy = m.Env.PyBytes_FromStringAndSize(m, aP+cp, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dw+960900+bD+448))) = dy
	if dy != 0 {
		goto aZ
	}
	cq = 0
	cr = 1
	dz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dz {
		f = cq
		g = cr
		goto a
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dA
	if dA == 0 {
		hm = cq
		hn = cr
		goto G
	}
	f = cq
	g = cr
	goto a
aU:
	hO = m.G1
	*(*int32)(unsafe.Add(a, uint32(hO+960900+bA+132))) = bC
	du = cn + dq
	dv = co + 1
	if dv != 68 {
		cn = du
		bA = bA + 4
		co = dv
		goto aT
	}
	goto aX
a0:
	dC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dC {
		goto H
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dD
	if dD != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	cs = 132
a1:
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ+960900+cs)))
	hS = m.Env.PyObject_Hash(m, hR)
	a = m.M
	if hS == -1 {
		goto m
	}
	dE = cs + 4
	if dE != 448 {
		cs = dE
		goto a1
	}
	hT = m.Env.PyErr_Occurred(m)
	a = m.M
	if hT != 0 {
		goto f
	}
	hU = m.G8
	*(*int32)(unsafe.Add(a, uint32(e))) = hU
	dF = 1
	aR = m.Env.PyTuple_Pack(m, dF, e)
	a = m.M
	if aR == 0 {
		goto a2
	}
	dG = m.G1
	dH = Fn1213(m, 0, dG+785600, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[7]))) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dI {
		dK = dH
		goto a3
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dJ
	if dJ != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
a4:
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[7])))
	dK = hW
a3:
	if dK != 0 {
		goto I
	}
a2:
	hX = m.Env.PyErr_Occurred(m)
	a = m.M
	if hX == 0 {
		goto I
	}
	f = 1
	g = dF
	goto a
aZ:
	dB = bD + 4
	if dB != 0 {
		cp = cp + dx
		bD = dB
		goto aY
	}
	goto a0
f:
	hj = 1
	f = hj
	g = hj
	goto a
I:
	hY = m.Env.PyErr_Occurred(m)
	a = m.M
	if hY != 0 {
		goto f
	}
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[8])))
	if h0 == 0 {
		goto a5
	}
	ct = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[0])))
	h2 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[9])))
	h3 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[10])))
	h4 = m.Env.PyObject_SetAttr(m, h1, h2, h3)
	a = m.M
	if h4 < 0 {
		goto f
	}
a5:
	cu = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cu == 0 {
		goto f
	}
	h5 = m.G1
	h6 = m.Env.PyDict_GetItemString(m, cu, h5+6342)
	a = m.M
	if h6 != 0 {
		goto a6
	}
	dL = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[0])))
	h8 = m.Env.PyDict_SetItemString(m, cu, dL+6342, h7)
	a = m.M
	if h8 < 0 {
		goto f
	}
a6:
	h9 = Fn1214(m)
	a = m.M
	if h9 < 0 {
		goto f
	}
	ia = m.G5
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ia
	dM = 1
	ib = m.G1
	dN = m.Env.PyTuple_FromArray(m, e+48, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[11]))) = dN
	if dN == 0 {
		f = 1
		g = dM
		goto a
	}
	ic = Fn1215(m)
	a = m.M
	if ic < 0 {
		goto f
	}
	aD = 1
	id = Fn1216(m)
	a = m.M
	if !(0 <= id) {
		f = aD
		g = 1
		goto a
	}
	cv = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[14])))
	N = Fn1217(m, ih, e+48, 2)
	a = m.M
	if N == 0 {
		f = aD
		g = 6
		goto a
	}
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[13])))
	bE = 6
	dQ = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[12])))
	aE = Fn1218(m, N, dQ)
	a = m.M
	if aE == 0 {
		cU = bE
		cV = N
		goto n
	}
	dR = 0
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[1])))
	ik = m.Env.PyDict_SetItem(m, ij, dQ, aE)
	a = m.M
	if ik < dR {
		cQ = bE
		cR = aE
		cS = N
		cT = dR
		goto o
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dS {
		goto J
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dT
	if dT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
J:
	aF = Fn1218(m, N, dP)
	a = m.M
	if aF == 0 {
		cU = bE
		cV = N
		goto n
	}
	dU = 0
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[1])))
	in = m.Env.PyDict_SetItem(m, im, dP, aF)
	a = m.M
	if in < dU {
		cQ = bE
		cR = aF
		cS = N
		cT = dU
		goto o
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dV {
		goto K
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dW
	if dW != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
K:
	dX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dX {
		goto L
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dY
	if dY != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	dZ = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[16])))
	al = Fn1217(m, ip, e+48, 1)
	a = m.M
	if al != 0 {
		goto a7
	}
	f = 1
	g = 7
	goto a
h:
	if aA == 0 {
		goto p
	}
	hb = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hb {
		goto p
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hc
	if hc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
p:
	if ay == 0 {
		goto q
	}
	hd = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hd {
		goto q
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = he
	if he != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
q:
	if aB == 0 {
		goto r
	}
	hf = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hf {
		goto r
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hg
	if hg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
r:
	if az == 0 {
		f = aD
		g = ax
		goto a
	}
	hh = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hh {
		f = aD
		g = ax
		goto a
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hi
	if hi != 0 {
		f = aD
		g = ax
		goto a
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	f = aD
	g = ax
	goto a
M:
	g9 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < g9 {
		ax = b4
		ay = b5
		az = b7
		aA = b8
		aB = b9
		goto h
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = ha
	if ha != 0 {
		ax = b4
		ay = b5
		az = b7
		aA = b8
		aB = b9
		goto h
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	ax = b4
	ay = b5
	az = b7
	aA = b8
	aB = b9
	goto h
i:
	if br == 0 {
		ax = bp
		ay = bq
		az = bs
		aA = bt
		aB = bu
		goto h
	}
	b4 = bp
	b5 = bq
	b6 = br
	b7 = bs
	b8 = bt
	b9 = bu
	goto M
N:
	g7 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < g7 {
		bp = bX
		bq = bY
		br = bZ
		bs = b0
		bt = b2
		bu = b3
		goto i
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = g8
	if g8 != 0 {
		bp = bX
		bq = bY
		br = bZ
		bs = b0
		bt = b2
		bu = b3
		goto i
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	bp = bX
	bq = bY
	br = bZ
	bs = b0
	bt = b2
	bu = b3
	goto i
j:
	if bm == 0 {
		bp = bi
		bq = bj
		br = bk
		bs = bl
		bt = bn
		bu = bo
		goto i
	}
	bX = bi
	bY = bj
	bZ = bk
	b0 = bl
	b1 = bm
	b2 = bn
	b3 = bo
	goto N
O:
	g5 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < g5 {
		bi = bP
		bj = bR
		bk = bS
		bl = bT
		bm = bU
		bn = bV
		bo = bW
		goto j
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = g6
	if g6 != 0 {
		bi = bP
		bj = bR
		bk = bS
		bl = bT
		bm = bU
		bn = bV
		bo = bW
		goto j
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	bi = bP
	bj = bR
	bk = bS
	bl = bT
	bm = bU
	bn = bV
	bo = bW
	goto j
g:
	g3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < g3 {
		goto P
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = g4
	if g4 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
P:
	if ac == 0 {
		bi = ab
		bj = ad
		bk = ae
		bl = af
		bm = ag
		bn = ah
		bo = ai
		goto j
	}
	bP = ab
	bQ = ac
	bR = ad
	bS = ae
	bT = af
	bU = ag
	bV = ah
	bW = ai
	goto O
Q:
	aO = 0
	ab = g0
	ac = aO
	ad = aO
	P = g1
	ae = aO
	af = g2
	ag = aO
	ah = aO
	ai = aO
	goto g
n:
	g0 = cU
	g1 = cV
	g2 = 0
	goto Q
o:
	bh = 0
	ab = cQ
	ac = cR
	ad = bh
	P = cS
	ae = bh
	af = cT
	ag = bh
	ah = bh
	ai = bh
	goto g
a7:
	d0 = 7
	iq = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[15])))
	aG = Fn1218(m, al, d1)
	a = m.M
	if aG == 0 {
		cU = d0
		cV = al
		goto n
	}
	d2 = 0
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[1])))
	it = m.Env.PyDict_SetItem(m, is, d1, aG)
	a = m.M
	if it < d2 {
		cQ = d0
		cR = aG
		cS = al
		cT = d2
		goto o
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d3 {
		goto R
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d4
	if d4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
R:
	d5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < d5 {
		goto S
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = d6
	if d6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
S:
	iu = m.G27
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = iu
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = iw
	aH = m.Env.PyTuple_FromArray(m, e+48, int32(2))
	a = m.M
	if aH == 0 {
		f = 1
		g = 10
		goto a
	}
	aI = Fn1219(m, aH)
	a = m.M
	if aI == 0 {
		g0 = 10
		g1 = aH
		g2 = 0
		goto Q
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d7 {
		goto T
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d8
	if d8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aI
	v = m.Env.PyTuple_FromArray(m, e+48, int32(1))
	a = m.M
	if v != 0 {
		goto a8
	}
	bF = 0
	h = 10
	i = aI
	j = bF
	k = bF
	l = bF
	n = bF
b:
	gZ = 0
	bP = h
	bQ = i
	bR = j
	bS = k
	bT = gZ
	bU = l
	bV = n
	bW = gZ
	goto O
c:
	cP = 0
	ab = o
	ac = p
	ad = cP
	P = q
	ae = r
	af = s
	ag = t
	ah = cP
	ai = cP
	goto g
a8:
	d9 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d9 {
		goto U
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ea
	if ea != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
U:
	eb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eb {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = eb + 1
a9:
	bG = 10
	c = Fn1220(m, v)
	a = m.M
	if c == 0 {
		aJ = 0
		ab = bG
		ac = v
		ad = aJ
		P = v
		ae = aJ
		af = aJ
		ag = aJ
		ah = aJ
		ai = aJ
		goto g
	}
	ec = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ec {
		goto V
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ed
	if ed != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
V:
	d = Fn1221(m, c)
	a = m.M
	if d == 0 {
		aK = 0
		ab = bG
		ac = aK
		ad = aK
		P = v
		ae = aK
		af = aK
		ag = c
		ah = aK
		ai = aK
		goto g
	}
	ee = 0
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[18])))
	ix = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[19])))
	b = Fn1222(m, d, c, eg, eg, ix, ee)
	a = m.M
	if b == 0 {
		bH = 0
		ab = bG
		ac = d
		ad = bH
		P = v
		ae = bH
		af = ee
		ag = c
		ah = bH
		ai = bH
		goto g
	}
	if c == v {
		goto ba
	}
	eh = 0
	iy = m.G1
	iz = m.Env.PyDict_SetItemString(m, b, iy+96764, v)
	a = m.M
	if iz < eh {
		o = bG
		p = d
		q = v
		r = b
		s = eh
		t = c
		goto c
	}
ba:
	ei = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ei {
		goto W
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ej
	if ej != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
W:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		ek = 0
		h = 11
		i = d
		j = ek
		k = b
		l = c
		n = ek
		goto b
	}
	el = 0
	bI = 11
	em = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[20])))
	iB = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[21])))
	iC = m.Env.PyDict_SetItem(m, A, iA, iB)
	a = m.M
	if iC < el {
		o = bI
		p = d
		q = A
		r = b
		s = el
		t = c
		goto c
	}
	en = 0
	eo = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[22])))
	iE = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[23])))
	iF = m.Env.PyDict_SetItem(m, A, iD, iE)
	a = m.M
	if iF < en {
		o = bI
		p = d
		q = A
		r = b
		s = en
		t = c
		goto c
	}
	cw = 0
	ep = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[24])))
	iH = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[25])))
	iI = m.Env.PyDict_SetItem(m, A, iG, iH)
	a = m.M
	if iI < cw {
		o = bI
		p = d
		q = A
		r = b
		s = cw
		t = c
		goto c
	}
	aS = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[26])))
	iK = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[19])))
	iL = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[1])))
	iM = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[27])))
	Q = Fn1223(m, aS+785424, iJ, iK, iL, iM)
	a = m.M
	if Q == 0 {
		o = bI
		p = d
		q = A
		r = b
		s = cw
		t = c
		goto c
	}
	iN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+76)) = A
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aT + 1
	if aT == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aT
	if aT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	iO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iP = m.G16
	iQ = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[28])))
	if iO != iP {
		goto bb
	}
	iR = m.Env.PyDict_SetItem(m, b, eq, Q)
	a = m.M
	er = iR
bc:
	es = 0
	if es <= er {
		goto bd
	}
	h = 11
	i = d
	j = es
	k = b
	l = c
	n = Q
	goto b
bb:
	iS = m.Env.PyObject_SetItem(m, b, eq, Q)
	a = m.M
	er = iS
	goto bc
bd:
	et = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < et {
		goto X
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eu
	if eu != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
X:
	bJ = 14
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		bO = bJ
		goto k
	}
	ev = 0
	ew = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[20])))
	iU = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[21])))
	iV = m.Env.PyDict_SetItem(m, E, iT, iU)
	a = m.M
	if iV < ev {
		h = bJ
		i = d
		j = ev
		k = b
		l = c
		n = E
		goto b
	}
	cx = 0
	ex = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[24])))
	iX = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[25])))
	iY = m.Env.PyDict_SetItem(m, E, iW, iX)
	a = m.M
	if iY < cx {
		h = bJ
		i = d
		j = cx
		k = b
		l = c
		n = E
		goto b
	}
	aU = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[29])))
	i0 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[19])))
	i1 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[1])))
	i2 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[30])))
	R = Fn1223(m, aU+785440, iZ, i0, i1, i2)
	a = m.M
	if R == 0 {
		h = bJ
		i = d
		j = cx
		k = b
		l = c
		n = E
		goto b
	}
	i3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+76)) = E
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aV {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aV + 1
	if aV == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aV
	if aV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i5 = m.G16
	i6 = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[31])))
	if i4 != i5 {
		goto be
	}
	i7 = m.Env.PyDict_SetItem(m, b, ey, R)
	a = m.M
	ez = i7
bf:
	eA = 0
	if eA <= ez {
		goto bg
	}
	o = 14
	p = d
	q = R
	r = b
	s = eA
	t = c
	goto c
k:
	gY = 0
	h = bO
	i = d
	j = gY
	k = b
	l = c
	n = gY
	goto b
be:
	i8 = m.Env.PyObject_SetItem(m, b, ey, R)
	a = m.M
	ez = i8
	goto bf
bg:
	eB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eB {
		goto Y
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eC
	if eC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Y:
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		eD = 0
		h = 17
		i = d
		j = eD
		k = b
		l = c
		n = eD
		goto b
	}
	eE = 0
	bK = 17
	eF = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[20])))
	ja = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[21])))
	jb = m.Env.PyDict_SetItem(m, B, i9, ja)
	a = m.M
	if jb < eE {
		o = bK
		p = d
		q = B
		r = b
		s = eE
		t = c
		goto c
	}
	eG = 0
	eH = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[32])))
	jd = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[23])))
	je = m.Env.PyDict_SetItem(m, B, jc, jd)
	a = m.M
	if je < eG {
		o = bK
		p = d
		q = B
		r = b
		s = eG
		t = c
		goto c
	}
	cy = 0
	eI = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[24])))
	jg = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[23])))
	jh = m.Env.PyDict_SetItem(m, B, jf, jg)
	a = m.M
	if jh < cy {
		o = bK
		p = d
		q = B
		r = b
		s = cy
		t = c
		goto c
	}
	aW = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[33])))
	jj = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[19])))
	jk = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[1])))
	jl = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[34])))
	O = Fn1223(m, aW+785456, ji, jj, jk, jl)
	a = m.M
	if O == 0 {
		o = bK
		p = d
		q = B
		r = b
		s = cy
		t = c
		goto c
	}
	jm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	jn = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(O)+64)) = cz
	eJ = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < eJ {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = eJ + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(O)+76)) = B
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aX + 1
	if aX == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aX
	if aX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	jo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jp = m.G16
	jq = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[35])))
	if jo != jp {
		goto bi
	}
	jr = m.Env.PyDict_SetItem(m, b, eK, O)
	a = m.M
	eL = jr
bj:
	eM = 0
	if eM <= eL {
		goto bk
	}
	h = 17
	i = d
	j = eM
	k = b
	l = c
	n = O
	goto b
bi:
	js = m.Env.PyObject_SetItem(m, b, eK, O)
	a = m.M
	eL = js
	goto bj
bk:
	eN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eN {
		goto Z
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eO
	if eO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Z:
	aY = 20
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		bO = aY
		goto k
	}
	eP = 0
	eQ = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[20])))
	ju = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[21])))
	jv = m.Env.PyDict_SetItem(m, C, jt, ju)
	a = m.M
	if jv < eP {
		h = aY
		i = d
		j = eP
		k = b
		l = c
		n = C
		goto b
	}
	eR = 0
	eS = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[36])))
	jx = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[23])))
	jy = m.Env.PyDict_SetItem(m, C, jw, jx)
	a = m.M
	if jy < eR {
		h = aY
		i = d
		j = eR
		k = b
		l = c
		n = C
		goto b
	}
	cA = 0
	eT = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[24])))
	jA = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[23])))
	jB = m.Env.PyDict_SetItem(m, C, jz, jA)
	a = m.M
	if jB < cA {
		h = aY
		i = d
		j = cA
		k = b
		l = c
		n = C
		goto b
	}
	aZ = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[37])))
	jD = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[19])))
	jE = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[1])))
	jF = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[38])))
	S = Fn1223(m, aZ+785472, jC, jD, jE, jF)
	a = m.M
	if S == 0 {
		h = aY
		i = d
		j = cA
		k = b
		l = c
		n = C
		goto b
	}
	jG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+76)) = C
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a0 + 1
	if a0 == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	jH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jI = m.G16
	jJ = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[39])))
	if jH != jI {
		goto bl
	}
	jK = m.Env.PyDict_SetItem(m, b, eU, S)
	a = m.M
	eV = jK
bm:
	eW = 0
	if eW <= eV {
		goto bn
	}
	o = 20
	p = d
	q = S
	r = b
	s = eW
	t = c
	goto c
bl:
	jL = m.Env.PyObject_SetItem(m, b, eU, S)
	a = m.M
	eV = jL
	goto bm
bn:
	eX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eX {
		goto aa
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eY
	if eY != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aa:
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		eZ = 0
		h = 23
		i = d
		j = eZ
		k = b
		l = c
		n = eZ
		goto b
	}
	cB = 0
	e0 = 23
	e1 = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[24])))
	jN = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[40])))
	jO = m.Env.PyDict_SetItem(m, T, jM, jN)
	a = m.M
	if jO < cB {
		o = e0
		p = d
		q = T
		r = b
		s = cB
		t = c
		goto c
	}
	a1 = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[41])))
	jQ = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[19])))
	jR = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[1])))
	jS = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[42])))
	U = Fn1223(m, a1+785488, jP, jQ, jR, jS)
	a = m.M
	if U == 0 {
		o = e0
		p = d
		q = T
		r = b
		s = cB
		t = c
		goto c
	}
	jT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+76)) = T
	a2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a2 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a2 + 1
	if a2 == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a2
	if a2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
w:
	jU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jV = m.G16
	jW = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[43])))
	if jU != jV {
		goto bo
	}
	jX = m.Env.PyDict_SetItem(m, b, e2, U)
	a = m.M
	e3 = jX
bp:
	e4 = 0
	if e4 <= e3 {
		goto bq
	}
	h = 23
	i = d
	j = e4
	k = b
	l = c
	n = U
	goto b
bo:
	jY = m.Env.PyObject_SetItem(m, b, e2, U)
	a = m.M
	e3 = jY
	goto bp
bq:
	e5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e5 {
		goto ab
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e6
	if e6 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ab:
	cC = 26
	V = m.Env.PyDict_New(m)
	a = m.M
	if V == 0 {
		bO = cC
		goto k
	}
	cD = 0
	e7 = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[24])))
	j0 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[25])))
	j1 = m.Env.PyDict_SetItem(m, V, jZ, j0)
	a = m.M
	if j1 < cD {
		h = cC
		i = d
		j = cD
		k = b
		l = c
		n = V
		goto b
	}
	a3 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[44])))
	j3 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[19])))
	j4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[1])))
	j5 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[45])))
	W = Fn1223(m, a3+785504, j2, j3, j4, j5)
	a = m.M
	if W == 0 {
		h = cC
		i = d
		j = cD
		k = b
		l = c
		n = V
		goto b
	}
	j6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+76)) = V
	a4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a4 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = a4 + 1
	if a4 == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = a4
	if a4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
x:
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j8 = m.G16
	j9 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[46])))
	if j7 != j8 {
		goto br
	}
	ka = m.Env.PyDict_SetItem(m, b, e8, W)
	a = m.M
	e9 = ka
bs:
	fa = 0
	if fa <= e9 {
		goto bt
	}
	o = 26
	p = d
	q = W
	r = b
	s = fa
	t = c
	goto c
br:
	kb = m.Env.PyObject_SetItem(m, b, e8, W)
	a = m.M
	e9 = kb
	goto bs
bt:
	fb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fb {
		goto ac
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fc
	if fc != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ac:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		fd = 0
		h = 29
		i = d
		j = fd
		k = b
		l = c
		n = fd
		goto b
	}
	fe = 0
	bL = 29
	ff = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[36])))
	kd = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[23])))
	ke = m.Env.PyDict_SetItem(m, D, kc, kd)
	a = m.M
	if ke < fe {
		o = bL
		p = d
		q = D
		r = b
		s = fe
		t = c
		goto c
	}
	fg = 0
	fh = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[47])))
	kg = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[23])))
	kh = m.Env.PyDict_SetItem(m, D, kf, kg)
	a = m.M
	if kh < fg {
		o = bL
		p = d
		q = D
		r = b
		s = fg
		t = c
		goto c
	}
	cE = 0
	fi = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[24])))
	kj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[25])))
	kk = m.Env.PyDict_SetItem(m, D, ki, kj)
	a = m.M
	if kk < cE {
		o = bL
		p = d
		q = D
		r = b
		s = cE
		t = c
		goto c
	}
	a5 = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[48])))
	km = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[19])))
	kn = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[1])))
	ko = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[49])))
	X = Fn1223(m, a5+785520, kl, km, kn, ko)
	a = m.M
	if X == 0 {
		o = bL
		p = d
		q = D
		r = b
		s = cE
		t = c
		goto c
	}
	kp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = D
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a6 + 1
	if a6 == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a6
	if a6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	kq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kr = m.G16
	ks = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[50])))
	if kq != kr {
		goto bu
	}
	kt = m.Env.PyDict_SetItem(m, b, fj, X)
	a = m.M
	fk = kt
bv:
	fl = 0
	if fl <= fk {
		goto bw
	}
	h = 29
	i = d
	j = fl
	k = b
	l = c
	n = X
	goto b
bu:
	ku = m.Env.PyObject_SetItem(m, b, fj, X)
	a = m.M
	fk = ku
	goto bv
bw:
	fm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fm {
		goto ad
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fn
	if fn != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ad:
	bM = 32
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		bO = bM
		goto k
	}
	fo = 0
	fp = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[51])))
	kw = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[23])))
	kx = m.Env.PyDict_SetItem(m, F, kv, kw)
	a = m.M
	if kx < fo {
		h = bM
		i = d
		j = fo
		k = b
		l = c
		n = F
		goto b
	}
	cF = 0
	fq = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[24])))
	kz = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[18])))
	kA = m.Env.PyDict_SetItem(m, F, ky, kz)
	a = m.M
	if kA < cF {
		h = bM
		i = d
		j = cF
		k = b
		l = c
		n = F
		goto b
	}
	a7 = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[52])))
	kC = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[19])))
	kD = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[1])))
	kE = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[53])))
	Y = Fn1223(m, a7+785536, kB, kC, kD, kE)
	a = m.M
	if Y == 0 {
		h = bM
		i = d
		j = cF
		k = b
		l = c
		n = F
		goto b
	}
	kF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+76)) = F
	a8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a8 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a8 + 1
	if a8 == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a8
	if a8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
z:
	kG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kH = m.G16
	kI = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[54])))
	if kG != kH {
		goto bx
	}
	kJ = m.Env.PyDict_SetItem(m, b, fr, Y)
	a = m.M
	fs = kJ
by:
	ft = 0
	if ft <= fs {
		goto bz
	}
	o = 32
	p = d
	q = Y
	r = b
	s = ft
	t = c
	goto c
bx:
	kK = m.Env.PyObject_SetItem(m, b, fr, Y)
	a = m.M
	fs = kK
	goto by
bz:
	fu = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fu {
		goto ae
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fv
	if fv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ae:
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[18])))
	am = Fn1224(m, d, kM, c, b)
	a = m.M
	if am == 0 {
		fw = 0
		h = 10
		i = d
		j = fw
		k = b
		l = c
		n = fw
		goto b
	}
	kN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	fx = 0
	fy = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[1])))
	kP = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[18])))
	kQ = m.Env.PyDict_SetItem(m, kO, kP, am)
	a = m.M
	if !(fx <= kQ) {
		o = 10
		p = d
		q = am
		r = b
		s = fx
		t = c
		goto c
	}
	fz = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fz {
		goto af
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fA
	if fA != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
af:
	fB = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fB {
		goto ag
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fC
	if fC != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ag:
	fD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fD {
		goto ah
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fE
	if fE != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ah:
	fF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fF {
		goto ai
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fG
	if fG != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ai:
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[12])))
	aL = Fn1225(m, kS)
	a = m.M
	if aL == 0 {
		f = 1
		g = 36
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aL
	w = m.Env.PyTuple_FromArray(m, e+48, int32(1))
	a = m.M
	if w == 0 {
		a9 = 0
		bX = 36
		bY = a9
		bZ = a9
		b0 = a9
		b1 = aL
		b2 = a9
		b3 = a9
		goto N
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fH {
		goto aj
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fI
	if fI != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aj:
	fJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fJ {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = fJ + 1
bA:
	cG = 36
	x = Fn1220(m, w)
	a = m.M
	if x == 0 {
		cH = 0
		h = cG
		i = w
		j = cH
		k = cH
		l = w
		n = cH
		goto b
	}
	fK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fK {
		goto ak
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fL
	if fL != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ak:
	fM = 0
	y = Fn1221(m, x)
	a = m.M
	if y == 0 {
		fN = 0
		h = cG
		i = w
		j = fN
		k = x
		l = fN
		n = fM
		goto b
	}
	cI = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[55])))
	kT = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[19])))
	kU = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[56])))
	u = Fn1222(m, y, x, fO, fO, kT, kU)
	a = m.M
	if u == 0 {
		h = cG
		i = w
		j = 0
		k = x
		l = y
		n = fM
		goto b
	}
	if x == w {
		goto bB
	}
	fP = 0
	kV = m.G1
	kW = m.Env.PyDict_SetItemString(m, u, kV+96764, w)
	a = m.M
	if !(fP <= kW) {
		o = 36
		p = w
		q = u
		r = x
		s = fP
		t = y
		goto c
	}
bB:
	fQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fQ {
		goto al
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fR
	if fR != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
al:
	cJ = 0
	an = 43
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[13])))
	Z = Fn1225(m, kY)
	a = m.M
	if Z == cJ {
		gU = an
		gV = cJ
		goto am
	}
	G = m.Env.PyDict_New(m)
	a = m.M
	if G != 0 {
		goto bC
	}
	I = an
	J = Z
	K = cJ
	L = 0
d:
	gX = 0
	ab = I
	ac = gX
	ad = J
	P = u
	ae = x
	af = K
	ag = y
	ah = gX
	ai = L
	goto g
am:
	gW = 0
	I = gU
	J = gW
	K = gV
	L = gW
	goto d
bC:
	fS = 0
	fT = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[57])))
	k0 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[18])))
	k1 = m.Env.PyDict_SetItem(m, G, kZ, k0)
	a = m.M
	if k1 < fS {
		I = an
		J = Z
		K = fS
		L = G
		goto d
	}
	cK = 0
	fU = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[24])))
	k3 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[58])))
	k4 = m.Env.PyDict_SetItem(m, G, k2, k3)
	a = m.M
	if k4 < cK {
		I = an
		J = Z
		K = cK
		L = G
		goto d
	}
	ba = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[59])))
	k6 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[19])))
	k7 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[1])))
	k8 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[60])))
	ao = Fn1223(m, ba+785552, k5, k6, k7, k8)
	a = m.M
	if ao == 0 {
		I = an
		J = Z
		K = cK
		L = G
		goto d
	}
	k9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+76)) = G
	bb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bb {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bb + 1
	if bb == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bb
	if bb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = ao
	ap = Fn1226(m, Z, e+52, -2147483647)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fV {
		goto an
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fW
	if fW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
an:
	fX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fX {
		goto ao
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fY
	if fY != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ao:
	if ap == 0 {
		bN = an
		goto l
	}
	la = *(*int32)(unsafe.Add(a, uint32(u)+4))
	lb = m.G16
	lc = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[61])))
	if la != lb {
		goto bD
	}
	ld = m.Env.PyDict_SetItem(m, u, fZ, ap)
	a = m.M
	f0 = ld
bE:
	f1 = 0
	if f0 < f1 {
		o = an
		p = ap
		q = u
		r = x
		s = f1
		t = y
		goto c
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < f2 {
		goto ap
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = f3
	if f3 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ap:
	f4 = 0
	bc = 52
	lf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[13])))
	aq = Fn1225(m, lg)
	a = m.M
	if aq != 0 {
		goto bF
	}
	f5 = 0
	I = bc
	J = f5
	K = f5
	L = f4
	goto d
l:
	cO = 0
	I = bN
	J = cO
	K = cO
	L = cO
	goto d
bD:
	le = m.Env.PyObject_SetItem(m, u, fZ, ap)
	a = m.M
	f0 = le
	goto bE
bF:
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		gR = bc
		gS = aq
		gT = f4
		goto aq
	}
	f6 = 0
	f7 = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[24])))
	li = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[18])))
	lj = m.Env.PyDict_SetItem(m, aj, lh, li)
	a = m.M
	if lj < f6 {
		goto ar
	}
	bd = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[62])))
	ll = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[19])))
	lm = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[1])))
	ln = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[63])))
	ar = Fn1223(m, bd+785568, lk, ll, lm, ln)
	a = m.M
	if ar == 0 {
		goto ar
	}
	lo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+76)) = aj
	be = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < be {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = be + 1
	if be == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = be
	if be != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = ar
	as = Fn1226(m, aq, e+52, -2147483647)
	a = m.M
	f8 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < f8 {
		goto as
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = f9
	if f9 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
as:
	ga = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ga {
		goto at
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gb
	if gb != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
at:
	if as == 0 {
		bN = bc
		goto l
	}
	lp = *(*int32)(unsafe.Add(a, uint32(u)+4))
	lq = m.G16
	lr = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[64])))
	if lp != lq {
		goto bG
	}
	ls = m.Env.PyDict_SetItem(m, u, gc, as)
	a = m.M
	gd = ls
bH:
	ge = 0
	if gd < ge {
		o = bc
		p = as
		q = u
		r = x
		s = ge
		t = y
		goto c
	}
	gf = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gf {
		goto au
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gg
	if gg != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
au:
	cL = 0
	at = 56
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[13])))
	aa = Fn1225(m, lv)
	a = m.M
	if aa == cL {
		gU = at
		gV = cL
		goto am
	}
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		gR = at
		gS = cL
		gT = aa
		goto aq
	}
	gh = 0
	gi = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[65])))
	lx = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[58])))
	ly = m.Env.PyDict_SetItem(m, H, lw, lx)
	a = m.M
	if ly < gh {
		I = at
		J = H
		K = gh
		L = aa
		goto d
	}
	cM = 0
	gj = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[24])))
	lA = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[25])))
	lB = m.Env.PyDict_SetItem(m, H, lz, lA)
	a = m.M
	if lB < cM {
		I = at
		J = H
		K = cM
		L = aa
		goto d
	}
	bf = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[66])))
	lD = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[19])))
	lE = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[1])))
	lF = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[67])))
	au = Fn1223(m, bf+785584, lC, lD, lE, lF)
	a = m.M
	if au == 0 {
		I = at
		J = H
		K = cM
		L = aa
		goto d
	}
	lG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+76)) = H
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bg {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bg + 1
	if bg == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bg
	if bg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = au
	av = Fn1226(m, aa, e+52, -2147483647)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gk {
		goto av
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gl
	if gl != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
av:
	gm = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gm {
		goto aw
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gn
	if gn != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aw:
	if av == 0 {
		bN = at
		goto l
	}
	lH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	lI = m.G16
	lJ = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[68])))
	if lH != lI {
		goto bI
	}
	lK = m.Env.PyDict_SetItem(m, u, gp, av)
	a = m.M
	gq = lK
bJ:
	gr = 0
	if gq < gr {
		o = at
		p = av
		q = u
		r = x
		s = gr
		t = y
		goto c
	}
	gs = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gs {
		goto ax
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gt
	if gt != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ax:
	gu = 36
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[55])))
	aw = Fn1224(m, y, lN, x, u)
	a = m.M
	if aw == 0 {
		bN = gu
		goto l
	}
	lO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	gv = 0
	gw = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[1])))
	lQ = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[55])))
	lR = m.Env.PyDict_SetItem(m, lP, lQ, aw)
	a = m.M
	if lR < gv {
		o = gu
		p = aw
		q = u
		r = x
		s = gv
		t = y
		goto c
	}
	gx = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gx {
		goto ay
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gy
	if gy != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ay:
	gz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gz {
		goto az
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gA
	if gA != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
az:
	gB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gB {
		goto aA
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gC
	if gC != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aA:
	gD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gD {
		goto aB
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gE
	if gE != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aB:
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = lT
	aM = Fn1227(m, e+48, 1)
	a = m.M
	if aM != 0 {
		goto bK
	}
	f = 1
	g = 65
	goto a
aq:
	I = gR
	J = 0
	K = gS
	L = gT
	goto d
ar:
	gQ = 0
	ab = bc
	ac = gQ
	ad = gQ
	P = u
	ae = x
	af = aq
	ag = y
	ah = aj
	ai = f6
	goto g
bG:
	lt = m.Env.PyObject_SetItem(m, u, gc, as)
	a = m.M
	gd = lt
	goto bH
bI:
	lL = m.Env.PyObject_SetItem(m, u, gp, av)
	a = m.M
	gq = lL
	goto bJ
bK:
	gF = 0
	gG = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[1])))
	lV = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[69])))
	lW = m.Env.PyDict_SetItem(m, lU, lV, aM)
	a = m.M
	if gF <= lW {
		goto bL
	}
	gN = 65
	gO = aM
	gP = gF
bM:
	cN = 0
	b4 = gN
	b5 = cN
	b6 = gO
	b7 = cN
	b8 = gP
	b9 = cN
	goto M
bL:
	gH = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gH {
		goto aC
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gI
	if gI != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aC:
	aN = m.Env.PyDict_New(m)
	a = m.M
	if aN == 0 {
		goto f
	}
	gJ = 0
	gK = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[1])))
	lY = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[70])))
	lZ = m.Env.PyDict_SetItem(m, lX, lY, aN)
	a = m.M
	if !(gJ <= lZ) {
		gN = 1
		gO = aN
		gP = gJ
		goto bM
	}
	gL = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gL {
		goto e
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gM
	if gM != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto e
aH:
	l8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if l8 != 0 {
		goto e
	}
	l9 = m.G1
	ma = m.G3
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	m.Env.PyErr_SetString(m, mb, l9+6337)
	a = m.M
	goto e
aJ:
	hs = 0
	goto aK
}
func Fn7738(m *base.Module, l0 int32) int32 {
	a := m.M
	var gW, d, gX, cj, gY, gZ, g0, ck, cl, a6, br, cm, cn, co, cp, cq int32
	var cr, bs, g1, g2, g3, g4, bt, cs, bu, ct, g5, cu, bv, g6, cv, g7 int32
	var cw, cx, cy, cz, cA, cB, cC, bw, r, aG, cD, cE, bx, g8, g9, an int32
	var a7, ac, ha, hb, cF, cG, hc, cH, cI, by, aH, hd, he, bz, a8, bA int32
	var bB, a9, ba, bC, bb, bD, bE, hf, hg, cJ, cK, bc, hh, bd, cL, cM int32
	var hi, cN, cO, hj, ad, cP, hk, cQ, hl, cR, hm, cS, hn, cT, ho, cU int32
	var hp, cV, cW, cX, bF, hq, hr, hs, cY, ht, hu, cZ, aI, c0, c1, c2 int32
	var c3, hv, hw, c4, hx, hy, hz, hA, bG, hB, hC, hD, hE, bH, hF, hG int32
	var c5, hH, hI, E, bI, hJ, hK, ao, hL, hM, hN, c6, ap, bJ, c7, hO int32
	var hP, hQ, c8, c9, da, hR, hS, ae, db, hT, dc, aq, dd, hU, hV, hW int32
	var de, df, dg, dh, bK, hX, hY, hZ, C, di, dj, be, dk, ar, dl, h0 int32
	var h1, h2, dm, dn, as, do, h3, h4, h5, dp, dq, dr, ds, dt, h6, h7 int32
	var af, du, h8, dv, at, dw, h9, ia, ib, dx, dy, dz, dA, bL, ic, id int32
	var ie, ig, bM, ih, ii, ij, c, R, dB, dC, ik, il, im, in, io, ip int32
	var dD, iq, ir, dE, dF, dG, dH, au, s, dI, dJ, is, it, iu, dK, dL int32
	var iv, iw, ix, bN, dM, iy, iz, iA, aJ, iB, iC, iD, iE, F, iF, aK int32
	var iG, iH, iI, dN, iJ, iK, dO, dP, dQ, dR, bf, G, bO, dS, iL, iM int32
	var iN, aL, iO, iP, iQ, iR, H, iS, aM, iT, iU, iV, dT, iW, iX, dU int32
	var dV, dW, dX, aN, A, dY, dZ, iY, iZ, i0, bP, d0, i1, i2, i3, aO int32
	var i4, i5, i6, i7, I, i8, aP, i9, ja, jb, d1, jc, jd, d2, d3, d4 int32
	var d5, bQ, d6, je, jf, u, jg, aQ, jh, ji, S, jj, d7, jk, d8, jl int32
	var jm, ag, d9, ea, jn, bg, jo, ah, eb, aR, ec, ed, ee, ef, eg, av int32
	var eh, ei, ej, ek, jp, jq, jr, el, em, en, eo, ep, eq, bR, js, jt int32
	var ju, e, T, er, es, jv, jw, jx, jy, jz, jA, et, jB, jC, eu, ev int32
	var ew, ex, aw, t, ey, ez, jD, jE, jF, eA, eB, jG, jH, jI, bS, eC int32
	var jJ, jK, jL, aS, jM, jN, jO, jP, J, jQ, aT, jR, jS, jT, eD, jU int32
	var jV, eE, eF, eG, eH, bh, K, bT, eI, jW, jX, jY, aU, jZ, j0, j1 int32
	var j2, L, j3, aV, j4, j5, j6, eJ, j7, j8, eK, eL, eM, eN, bU, eO int32
	var j9, ka, v, kb, aW, kc, kd, U, ke, eP, kf, eQ, kg, kh, ai, eR int32
	var eS, ki, bi, kj, aj, eT, aX, eU, eV, eW, eX, eY, ax, eZ, e0, e1 int32
	var e2, kk, kl, km, e3, e4, e5, e6, e7, e8, bV, kn, ko, kp, b, D int32
	var e9, fa, kq, kr, ks, fb, fc, kt, ku, kv, fd, fe, kw, kx, ky, kz int32
	var kA, kB, ff, kC, kD, fg, fh, fi, fj, kE, kF, kG, fk, kH, kI, kJ int32
	var kK, fl, fm, kL, kM, kN, fn, kO, kP, kQ, kR, fo, fp, kS, kT, kU int32
	var fq, kV, kW, kX, kY, fr, bW, ak, q, fs, ft, kZ, k0, k1, fu, fv int32
	var k2, k3, k4, fw, fx, k5, k6, k7, bX, fy, k8, k9, la, aY, lb, lc int32
	var ld, le, N, lf, aZ, lg, lh, li, fz, lj, lk, fA, fB, fC, fD, a0 int32
	var B, fE, fF, ll, lm, ln, bY, fG, lo, lp, lq, a1, lr, ls, lt, lu int32
	var O, lv, a2, lw, lx, ly, fH, lz, lA, fI, fJ, fK, fL, bZ, fM, lB int32
	var lC, w, lD, a3, lE, lF, V, lG, fN, lH, fO, lI, lJ, al, fP, fQ int32
	var lK, bj, lL, am, fR, a4, fS, fT, fU, fV, fW, ay, fX, fY, fZ, f0 int32
	var lM, lN, lO, f1, f2, f3, f4, f5, f6, az, f7, f8, lP, lQ, lR, f9 int32
	var ga, bk, gb, gc, gd, b0, b1, b2, b3, b4, ge, gf, gg, gh, gi, bl int32
	var bm, bn, bo, bp, gj, gk, gl, gm, gn, gp, gq, gr, gs, b5, b6, b7 int32
	var b8, b9, gt, gu, gv, ca, l, n, o, p, gw, gx, h, i, j, k int32
	var cb, P, Q, x, y, z, cc, W, X, Y, Z, aa, ab, aA, a5, aB int32
	var aC, aD, aE, aF, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ int32
	var gK, cd, ce, gL, gM, lS, lT, lU, cf, cg, gN, gO, gP, gQ, f, g int32
	var lV, gR, lW, lX, ch, gS, bq, lY, gT, gU, lZ, l1, l2, l3, l4, l5 int32
	var gV, ci int32
	_, _, _, _, _, _, _, _, _, _, _ = g5, iF, iS, i8, jg, jQ, j3, kb, lf, lv, lD
	gW = m.G0
	d = gW - 256
	m.G0 = d
	gX = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[71])))
	if cj == 0 {
		goto az
	}
	if cj != l0 {
		goto aA
	}
	ci = 0
y:
	m.G0 = d + 256
	return ci
az:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ck {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ck + 1
aB:
	cl = m.G1
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[71]))) = l0
	a6 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[72]))) = a6
	br = 0
	if a6 != 0 {
		goto aC
	}
	f = br
	g = 1
a:
	lV = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[71])))
	if gR == 0 {
		goto aD
	}
	lW = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[72])))
	if f^1|base.B2i32(lX == 0) != 0 {
		bq = gR
		goto aE
	}
	ch = m.G1
	Fn7750(m, ch+24240, g, ch+2309)
	a = m.M
	gS = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[71])))
	if gS == 0 {
		goto f
	}
	bq = gS
aE:
	lY = m.G1
	*(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[71]))) = 0
	gT = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gT {
		goto f
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gU
	if gU != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
f:
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[71])))
	if l5 != 0 {
		goto aF
	}
	gV = -1
aG:
	ci = gV
	goto y
aA:
	gY = m.G1
	gZ = m.G6
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	m.Env.PyErr_SetString(m, g0, gY+120659)
	a = m.M
	ci = -1
	goto y
aC:
	cm = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cm {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cm + 1
aH:
	cn = m.G1
	co = m.Env.PyImport_AddModuleRef(m, cn+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[73]))) = co
	if co == 0 {
		f = br
		g = 1
		goto a
	}
	cp = m.G1
	cq = m.Env.PyImport_AddModuleRef(m, cp+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[74]))) = cq
	if cq == 0 {
		f = br
		g = 1
		goto a
	}
	cr = 0
	bs = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[71])))
	g2 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[73])))
	g3 = m.Env.PyObject_SetAttrString(m, g1, bs+95811, g2)
	a = m.M
	if !(cr <= g3) {
		f = cr
		g = 1
		goto a
	}
	g4 = m.G7
	bt = *(*int32)(unsafe.Add(a, uint32(g4)))
	if bt&-65536 == 51314688 {
		goto aI
	}
	cs = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(bt) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(bt)>>(uint(cs)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	bu = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bu + 24245
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bu + 54375
	ct = d + 48
	g5 = m.Env.PyOS_snprintf(m, ct, int32(200), bu+72655, d+cs)
	a = m.M
	cu = 1
	bv = 0
	g6 = m.Env.PyErr_WarnEx(m, bv, ct, cu)
	a = m.M
	if g6 < bv {
		f = bv
		g = cu
		goto a
	}
aI:
	cv = 0
	g7 = m.G1
	cw = m.Env.PyTuple_New(m, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[75]))) = cw
	if cw == 0 {
		f = cv
		g = 1
		goto a
	}
	cx = 0
	cy = m.G1
	cz = m.Env.PyBytes_FromStringAndSize(m, cy+125320, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[76]))) = cz
	if cz == 0 {
		f = cx
		g = 1
		goto a
	}
	cA = 0
	cB = m.G1
	cC = m.Env.PyUnicode_FromStringAndSize(m, cB+125320, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[77]))) = cC
	if cC == 0 {
		f = cA
		g = 1
		goto a
	}
	bw = 0
	r = m.Env.PyBytes_FromStringAndSize(m, bw, int32(2727))
	a = m.M
	if r == bw {
		f = bw
		g = 1
		goto a
	}
	aG = r + 16
	cD = 0
	cE = cD
	bx = cD
aJ:
	g8 = m.G1
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(g8+505024+bx))))
	an = cE
	a7 = g9 | 65280
	ac = bx + 1
aK:
	if a7&1 == 0 {
		goto aL
	}
	ha = m.G1
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(ha+505024+ac))))
	*(*uint8)(unsafe.Add(a, uint32(aG+an))) = uint8(hb)
	cF = 1
	a9 = an + cF
	ba = ac + cF
aM:
	if 2727 <= uint32(a9) {
		goto aN
	}
	if a7&512 == 0 {
		cE = a9
		bx = ba
		goto aJ
	}
	an = a9
	a7 = int32(uint32(a7) >> 1)
	ac = ba
	goto aK
aN:
	if ba != 1443 {
		goto aO
	}
	bC = 0
	bb = bC
	bD = bC
	bE = bC
aP:
	hf = m.G1
	hg = int32(*(*uint16)(unsafe.Add(a, uint32(hf+504656+bb))))
	cJ = hg & 511
	cK = 0
	bc = m.Env.PyUnicode_DecodeUTF8(m, aG+bD, cJ, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bc
	if bc == cK {
		bd = bc
		goto z
	}
	if uint32(bE) < 22 {
		bd = bc
		goto z
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bd = hh
z:
	if bd != 0 {
		goto aQ
	}
	cL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cL {
		goto l
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cM
	if cM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	f = 0
	g = 1
	goto a
aL:
	cG = ac + 2
	hc = m.G1
	cH = hc + 505024 + ac
	cI = int32(*(*int8)(unsafe.Add(a, uint32(cH))))
	by = cI & 255
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(cH+1))))
	if cI <= -1 {
		goto aR
	}
	bz = cG
	a8 = aH
	bA = by
A:
	bB = a8 + 3
	if bB == 0 {
		goto aS
	}
	base.MemoryCopy(m, aG+an, aG+(an-(bA+a8))+-3, bB)
aS:
	a9 = bB + an
	ba = bz
	goto aM
aR:
	if !(base.I32_extend8_s(aH) < 0) {
		bz = cG
		a8 = aH & 31
		bA = aH<<2&384 + by
		goto A
	}
	hd = m.G1
	he = int32(*(*uint8)(unsafe.Add(a, uint32(hd+505024+ac+2))))
	bz = ac + 3
	a8 = he
	bA = aH<<7&16256 + by
	goto A
B:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = gP
	g = gQ
	goto a
aO:
	lS = m.G1
	lT = m.G6
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	m.Env.PyErr_SetString(m, lU, lS+71636)
	a = m.M
	cf = 0
	cg = 1
	gN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gN {
		f = cf
		g = cg
		goto a
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gO
	if gO != 0 {
		f = cf
		g = cg
		goto a
	}
	gP = cf
	gQ = cg
	goto B
aT:
	hj = m.G1
	ad = aG + cN
	cP = m.Env.PyBytes_FromStringAndSize(m, ad, int32(103))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[78]))) = cP
	if cP == 0 {
		goto h
	}
	hk = m.G1
	cQ = m.Env.PyBytes_FromStringAndSize(m, ad+103, int32(25))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[79]))) = cQ
	if cQ == 0 {
		goto h
	}
	hl = m.G1
	cR = m.Env.PyBytes_FromStringAndSize(m, ad+128, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[80]))) = cR
	if cR == 0 {
		goto h
	}
	hm = m.G1
	cS = m.Env.PyBytes_FromStringAndSize(m, ad+142, int32(62))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[81]))) = cS
	if cS == 0 {
		goto h
	}
	hn = m.G1
	cT = m.Env.PyBytes_FromStringAndSize(m, ad+204, int32(26))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[82]))) = cT
	if cT == 0 {
		goto h
	}
	ho = m.G1
	cU = m.Env.PyBytes_FromStringAndSize(m, ad+230, int32(68))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[83]))) = cU
	if cU == 0 {
		goto h
	}
	hp = m.G1
	cV = m.Env.PyBytes_FromStringAndSize(m, ad+298, int32(76))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[84]))) = cV
	if cV == 0 {
		goto h
	}
	cW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cW {
		goto C
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cX
	if cX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	bF = 120
aU:
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq+1022212+bF)))
	hs = m.Env.PyObject_Hash(m, hr)
	a = m.M
	if hs == -1 {
		goto l
	}
	cY = bF + 4
	if cY != 512 {
		bF = cY
		goto aU
	}
	ht = m.Env.PyErr_Occurred(m)
	a = m.M
	if ht != 0 {
		goto g
	}
	hu = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = hu
	cZ = 1
	aI = m.Env.PyTuple_Pack(m, cZ, d)
	a = m.M
	if aI == 0 {
		goto aV
	}
	c0 = m.G1
	c1 = Fn7739(m, 0, c0+881216, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[85]))) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < c2 {
		c4 = c1
		goto aW
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = c3
	if c3 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aX:
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[85])))
	c4 = hw
aW:
	if c4 != 0 {
		goto D
	}
aV:
	hx = m.Env.PyErr_Occurred(m)
	a = m.M
	if hx == 0 {
		goto D
	}
	f = 1
	g = cZ
	goto a
aQ:
	hi = m.G1
	*(*int32)(unsafe.Add(a, uint32(hi+1022212+bb+120))) = bd
	cN = bD + cJ
	cO = bE + 1
	if cO != 91 {
		bb = bb + 4
		bD = cN
		bE = cO
		goto aP
	}
	goto aT
h:
	cd = 0
	ce = 1
	gL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gL {
		f = cd
		g = ce
		goto a
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gM
	if gM == 0 {
		gP = cd
		gQ = ce
		goto B
	}
	f = cd
	g = ce
	goto a
g:
	gK = 1
	f = gK
	g = gK
	goto a
D:
	hy = m.Env.PyErr_Occurred(m)
	a = m.M
	if hy != 0 {
		goto g
	}
	hz = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[86])))
	if hA == 0 {
		goto aY
	}
	bG = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[71])))
	hC = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[87])))
	hD = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[88])))
	hE = m.Env.PyObject_SetAttr(m, hB, hC, hD)
	a = m.M
	if hE < 0 {
		goto g
	}
aY:
	bH = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bH == 0 {
		goto g
	}
	hF = m.G1
	hG = m.Env.PyDict_GetItemString(m, bH, hF+24245)
	a = m.M
	if hG != 0 {
		goto aZ
	}
	c5 = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[71])))
	hI = m.Env.PyDict_SetItemString(m, bH, c5+24245, hH)
	a = m.M
	if hI < 0 {
		goto g
	}
aZ:
	E = m.G1
	bI = m.G16
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[89]))) = bI
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[90]))) = bI
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[91]))) = bI
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[92]))) = E + 1022692
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[93]))) = E + 1022640
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[94]))) = E + 1022628
	hJ = Fn7740(m)
	a = m.M
	if hJ < 0 {
		goto g
	}
	hK = Fn7741(m)
	a = m.M
	if hK < 0 {
		goto g
	}
	ao = 1
	hL = Fn7742(m)
	a = m.M
	if !(0 <= hL) {
		f = ao
		g = 1
		goto a
	}
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[95])))
	c6 = 0
	ap = Fn7743(m, hN, c6, c6)
	a = m.M
	if ap == 0 {
		f = ao
		g = 5
		goto a
	}
	bJ = 0
	c7 = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[72])))
	hP = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[95])))
	hQ = m.Env.PyDict_SetItem(m, hO, hP, ap)
	a = m.M
	if bJ <= hQ {
		goto a0
	}
	x = 5
	y = ap
	z = bJ
d:
	cc = 0
	W = x
	X = y
	Y = z
	Z = cc
	aa = cc
	ab = cc
i:
	aA = W
	a5 = X
	aB = Y
	aC = Z
	aD = 0
	aE = aa
	aF = ab
E:
	gy = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gy {
		goto F
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gz
	if gz != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
F:
	if aD == 0 {
		goto m
	}
	gA = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gA {
		goto m
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gB
	if gB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
m:
	if aE == 0 {
		goto n
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gC {
		goto n
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gD
	if gD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
n:
	if aC == 0 {
		goto o
	}
	gE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gE {
		goto o
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gF
	if gF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
o:
	if aF == 0 {
		goto p
	}
	gG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gG {
		goto p
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gH
	if gH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
p:
	if aB == 0 {
		f = ao
		g = aA
		goto a
	}
	gI = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gI {
		f = ao
		g = aA
		goto a
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gJ
	if gJ != 0 {
		f = ao
		g = aA
		goto a
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	f = ao
	g = aA
	goto a
a0:
	c8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c8 {
		goto G
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c9
	if c9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
G:
	da = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[97])))
	ae = Fn7743(m, hS, d+48, 1)
	a = m.M
	if ae == 0 {
		f = 1
		g = 6
		goto a
	}
	db = 6
	hT = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[96])))
	aq = Fn7744(m, ae, dc)
	a = m.M
	if aq == 0 {
		x = db
		y = ae
		z = bJ
		goto d
	}
	dd = 0
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[72])))
	hW = m.Env.PyDict_SetItem(m, hV, dc, aq)
	a = m.M
	if hW < dd {
		h = db
		i = ae
		j = dd
		k = aq
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < de {
		goto H
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = df
	if df != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
H:
	dg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dg {
		goto I
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dh
	if dh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
I:
	bK = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[100])))
	C = Fn7743(m, hZ, d+48, 2)
	a = m.M
	if C != 0 {
		goto a1
	}
	f = 1
	g = 7
	goto a
e:
	x = P
	y = Q
	z = 0
	goto d
b:
	cb = 0
	aA = h
	a5 = i
	aB = j
	aC = cb
	aD = k
	aE = cb
	aF = cb
	goto E
a1:
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[99])))
	be = 7
	dk = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[98])))
	ar = Fn7744(m, C, dk)
	a = m.M
	if ar == 0 {
		P = be
		Q = C
		goto e
	}
	dl = 0
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[72])))
	h2 = m.Env.PyDict_SetItem(m, h1, dk, ar)
	a = m.M
	if h2 < dl {
		h = be
		i = C
		j = dl
		k = ar
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dm {
		goto J
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dn
	if dn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
J:
	as = Fn7744(m, C, dj)
	a = m.M
	if as == 0 {
		P = be
		Q = C
		goto e
	}
	do = 0
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[72])))
	h5 = m.Env.PyDict_SetItem(m, h4, dj, as)
	a = m.M
	if h5 < do {
		h = be
		i = C
		j = do
		k = as
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dp {
		goto K
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dq
	if dq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
K:
	dr = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dr {
		goto L
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ds
	if ds != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	dt = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[102])))
	af = Fn7743(m, h7, d+48, 1)
	a = m.M
	if af == 0 {
		f = 1
		g = 9
		goto a
	}
	du = 9
	h8 = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[101])))
	at = Fn7744(m, af, dv)
	a = m.M
	if at == 0 {
		P = du
		Q = af
		goto e
	}
	dw = 0
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[72])))
	ib = m.Env.PyDict_SetItem(m, ia, dv, at)
	a = m.M
	if ib < dw {
		h = du
		i = af
		j = dw
		k = at
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dx {
		goto M
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dy
	if dy != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
M:
	dz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dz {
		goto N
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dA
	if dA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
N:
	bL = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[72])))
	id = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[103])))
	ie = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[104])))
	ig = m.Env.PyDict_SetItem(m, ic, id, ie)
	a = m.M
	if !(0 <= ig) {
		f = 1
		g = 11
		goto a
	}
	bM = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[105])))
	ii = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[106])))
	ij = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[107])))
	c = Fn7745(m, ih, ii, ij)
	a = m.M
	if c == 0 {
		f = 1
		g = 15
		goto a
	}
	R = m.Env.PyDict_New(m)
	a = m.M
	if R == 0 {
		x = 15
		y = c
		z = 0
		goto d
	}
	dB = 0
	dC = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[108])))
	il = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[109])))
	im = m.Env.PyDict_SetItem(m, R, ik, il)
	a = m.M
	if im < dB {
		gx = dB
		goto O
	}
	in = *(*int32)(unsafe.Add(a, uint32(c)+4))
	io = m.G16
	ip = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[110])))
	if in != io {
		goto a2
	}
	iq = m.Env.PyDict_SetItem(m, c, dD, R)
	a = m.M
	dE = iq
a3:
	dF = 0
	if dE < dF {
		gx = dF
		goto O
	}
	dG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dG {
		goto P
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dH
	if dH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
P:
	au = 27
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		P = au
		Q = c
		goto e
	}
	dI = 0
	dJ = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[111])))
	it = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[112])))
	iu = m.Env.PyDict_SetItem(m, s, is, it)
	a = m.M
	if iu < dI {
		h = au
		i = c
		j = dI
		k = s
		goto b
	}
	dK = 0
	dL = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[113])))
	iw = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[114])))
	ix = m.Env.PyDict_SetItem(m, s, iv, iw)
	a = m.M
	if ix < dK {
		h = au
		i = c
		j = dK
		k = s
		goto b
	}
	bN = 0
	dM = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[115])))
	iz = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[116])))
	iA = m.Env.PyDict_SetItem(m, s, iy, iz)
	a = m.M
	if iA < bN {
		h = au
		i = c
		j = bN
		k = s
		goto b
	}
	aJ = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[117])))
	iC = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[106])))
	iD = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[72])))
	iE = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[118])))
	F = Fn7746(m, aJ+881104, iB, iC, iD, iE)
	a = m.M
	if F == 0 {
		h = au
		i = c
		j = bN
		k = s
		goto b
	}
	iF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+76)) = s
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aK + 1
	if aK == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aK
	if aK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	iG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iH = m.G16
	iI = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[119])))
	if iG != iH {
		goto a4
	}
	iJ = m.Env.PyDict_SetItem(m, c, dN, F)
	a = m.M
	dO = iJ
a5:
	dP = 0
	if dO < dP {
		l = au
		n = c
		o = dP
		p = F
		goto c
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dQ {
		goto Q
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dR
	if dR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Q:
	bf = 30
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		P = bf
		Q = c
		goto e
	}
	bO = 0
	dS = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[115])))
	iM = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[120])))
	iN = m.Env.PyDict_SetItem(m, G, iL, iM)
	a = m.M
	if iN < bO {
		l = bf
		n = c
		o = bO
		p = G
		goto c
	}
	aL = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[121])))
	iP = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[106])))
	iQ = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[72])))
	iR = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[122])))
	H = Fn7746(m, aL+881120, iO, iP, iQ, iR)
	a = m.M
	if H == 0 {
		l = bf
		n = c
		o = bO
		p = G
		goto c
	}
	iS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+76)) = G
	aM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aM {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aM + 1
	if aM == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aM
	if aM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	iT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iU = m.G16
	iV = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[123])))
	if iT != iU {
		goto a6
	}
	iW = m.Env.PyDict_SetItem(m, c, dT, H)
	a = m.M
	dU = iW
a7:
	dV = 0
	if dU < dV {
		h = bf
		i = c
		j = dV
		k = H
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dW {
		goto R
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dX
	if dX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
R:
	aN = 38
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		P = aN
		Q = c
		goto e
	}
	dY = 0
	dZ = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[124])))
	iZ = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[125])))
	i0 = m.Env.PyDict_SetItem(m, A, iY, iZ)
	a = m.M
	if i0 < dY {
		h = aN
		i = c
		j = dY
		k = A
		goto b
	}
	bP = 0
	d0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[115])))
	i2 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[98])))
	i3 = m.Env.PyDict_SetItem(m, A, i1, i2)
	a = m.M
	if i3 < bP {
		h = aN
		i = c
		j = bP
		k = A
		goto b
	}
	aO = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[126])))
	i5 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[106])))
	i6 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[72])))
	i7 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[127])))
	I = Fn7746(m, aO+881136, i4, i5, i6, i7)
	a = m.M
	if I == 0 {
		h = aN
		i = c
		j = bP
		k = A
		goto b
	}
	i8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+76)) = A
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aP + 1
	if aP == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ja = m.G16
	jb = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[128])))
	if i9 != ja {
		goto a8
	}
	jc = m.Env.PyDict_SetItem(m, c, d1, I)
	a = m.M
	d2 = jc
a9:
	d3 = 0
	if d2 < d3 {
		l = aN
		n = c
		o = d3
		p = I
		goto c
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d4 {
		goto S
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d5
	if d5 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
S:
	bQ = 0
	d6 = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[105])))
	jf = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[75])))
	u = Fn7747(m, je, jf, c)
	a = m.M
	if u != 0 {
		goto ba
	}
	gt = 15
	gu = c
	gv = bQ
bb:
	ca = 0
	W = gt
	X = gu
	Y = ca
	Z = gv
	aa = ca
	ab = ca
	goto i
O:
	h = 15
	i = c
	j = gx
	k = R
	goto b
a2:
	ir = m.Env.PyObject_SetItem(m, c, dD, R)
	a = m.M
	dE = ir
	goto a3
a4:
	iK = m.Env.PyObject_SetItem(m, c, dN, F)
	a = m.M
	dO = iK
	goto a5
c:
	gw = 0
	W = l
	X = n
	Y = o
	Z = gw
	aa = p
	ab = gw
	goto i
a6:
	iX = m.Env.PyObject_SetItem(m, c, dT, H)
	a = m.M
	dU = iX
	goto a7
a8:
	jd = m.Env.PyObject_SetItem(m, c, d1, I)
	a = m.M
	d2 = jd
	goto a9
ba:
	jg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	aQ = 14
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[95])))
	S = Fn7748(m, ji)
	a = m.M
	if S == 0 {
		gp = aQ
		gq = c
		gr = bQ
		gs = u
		goto T
	}
	jj = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[129])))
	jk = *(*int32)(unsafe.Add(a, uint32(S)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(jk)+72))
	if d8 == 0 {
		goto bc
	}
	jl = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, S, d7)
	a = m.M
	ag = jl
bd:
	if ag == 0 {
		gj = aQ
		gk = c
		gl = bQ
		gm = u
		gn = S
		goto U
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d9 {
		goto V
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ea
	if ea != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
V:
	jn = m.G18
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = jn
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bg
	jo = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[130])))
	if ah == bg {
		bl = aQ
		bm = c
		bn = ag
		bo = u
		bp = bg
		goto j
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eb {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = eb + 1
be:
	aR = m.Env.PyObject_Vectorcall(m, ag, d+52, int32(-2147483648), ah)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ec {
		goto W
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ed
	if ed != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
W:
	ee = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ee {
		goto X
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ef
	if ef != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
X:
	if aR == 0 {
		gf = aQ
		gg = c
		gh = u
		gi = bg
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = u
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = eg
	av = Fn7749(m, aR, d+52, -2147483647)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eh {
		goto Z
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ei
	if ei != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
Z:
	if av == 0 {
		l = aQ
		n = c
		o = eg
		p = u
		goto c
	}
	ej = 0
	ek = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[72])))
	jq = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[105])))
	jr = m.Env.PyDict_SetItem(m, jp, jq, av)
	a = m.M
	if ej <= jr {
		goto bf
	}
	b0 = 15
	b1 = c
	b2 = ej
	b3 = av
	b4 = u
aa:
	ge = 0
	aA = b0
	a5 = b1
	aB = b2
	aC = ge
	aD = b3
	aE = b4
	aF = ge
	goto E
t:
	W = b5
	X = b6
	Y = b7
	Z = b8
	aa = b9
	ab = 0
	goto i
T:
	b5 = gp
	b6 = gq
	b7 = 0
	b8 = gr
	b9 = gs
	goto t
bc:
	jm = m.Env.PyObject_GetAttr(m, S, d7)
	a = m.M
	ag = jm
	goto bd
U:
	W = gj
	X = gk
	Y = 0
	Z = gl
	aa = gm
	ab = gn
	goto i
j:
	W = bl
	X = bm
	Y = bn
	Z = 0
	aa = bo
	ab = bp
	goto i
Y:
	bl = gf
	bm = gg
	bn = 0
	bo = gh
	bp = gi
	goto j
bf:
	el = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < el {
		goto ab
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = em
	if em != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ab:
	en = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < en {
		goto ac
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eo
	if eo != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ac:
	ep = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ep {
		goto ad
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eq
	if eq != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	bR = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[131])))
	jt = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[106])))
	ju = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[132])))
	e = Fn7745(m, js, jt, ju)
	a = m.M
	if e == 0 {
		f = 1
		g = 57
		goto a
	}
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		x = 57
		y = e
		z = 0
		goto d
	}
	er = 0
	es = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[133])))
	jw = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[134])))
	jx = m.Env.PyDict_SetItem(m, T, jv, jw)
	a = m.M
	if jx < er {
		gc = er
		goto ae
	}
	jy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jz = m.G16
	jA = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[110])))
	if jy != jz {
		goto bg
	}
	jB = m.Env.PyDict_SetItem(m, e, et, T)
	a = m.M
	eu = jB
bh:
	ev = 0
	if eu < ev {
		gc = ev
		goto ae
	}
	ew = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ew {
		goto af
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ex
	if ex != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
af:
	aw = 69
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		P = aw
		Q = e
		goto e
	}
	ey = 0
	ez = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[135])))
	jE = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[136])))
	jF = m.Env.PyDict_SetItem(m, t, jD, jE)
	a = m.M
	if jF < ey {
		l = aw
		n = e
		o = ey
		p = t
		goto c
	}
	eA = 0
	eB = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[133])))
	jH = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[136])))
	jI = m.Env.PyDict_SetItem(m, t, jG, jH)
	a = m.M
	if jI < eA {
		l = aw
		n = e
		o = eA
		p = t
		goto c
	}
	bS = 0
	eC = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[115])))
	jK = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[116])))
	jL = m.Env.PyDict_SetItem(m, t, jJ, jK)
	a = m.M
	if jL < bS {
		l = aw
		n = e
		o = bS
		p = t
		goto c
	}
	aS = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[137])))
	jN = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[106])))
	jO = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[72])))
	jP = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[138])))
	J = Fn7746(m, aS+881152, jM, jN, jO, jP)
	a = m.M
	if J == 0 {
		l = aw
		n = e
		o = bS
		p = t
		goto c
	}
	jQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+76)) = t
	aT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aT {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aT + 1
	if aT == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	jR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jS = m.G16
	jT = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[119])))
	if jR != jS {
		goto bi
	}
	jU = m.Env.PyDict_SetItem(m, e, eD, J)
	a = m.M
	eE = jU
bj:
	eF = 0
	if eE < eF {
		h = aw
		i = e
		j = eF
		k = J
		goto b
	}
	eG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eG {
		goto ag
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eH
	if eH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ag:
	bh = 72
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		P = bh
		Q = e
		goto e
	}
	bT = 0
	eI = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[115])))
	jX = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[139])))
	jY = m.Env.PyDict_SetItem(m, K, jW, jX)
	a = m.M
	if jY < bT {
		h = bh
		i = e
		j = bT
		k = K
		goto b
	}
	aU = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[140])))
	j0 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[106])))
	j1 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[72])))
	j2 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[141])))
	L = Fn7746(m, aU+881168, jZ, j0, j1, j2)
	a = m.M
	if L == 0 {
		h = bh
		i = e
		j = bT
		k = K
		goto b
	}
	j3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+76)) = K
	aV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aV {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aV + 1
	if aV == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aV
	if aV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
v:
	j4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j5 = m.G16
	j6 = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[123])))
	if j4 != j5 {
		goto bk
	}
	j7 = m.Env.PyDict_SetItem(m, e, eJ, L)
	a = m.M
	eK = j7
bl:
	eL = 0
	if eK < eL {
		l = bh
		n = e
		o = eL
		p = L
		goto c
	}
	eM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eM {
		goto ah
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eN
	if eN != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ah:
	bU = 0
	eO = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[131])))
	ka = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[75])))
	v = Fn7747(m, j9, ka, e)
	a = m.M
	if v != 0 {
		goto bm
	}
	x = 57
	y = e
	z = bU
	goto d
ae:
	gd = 0
	W = 57
	X = e
	Y = gc
	Z = gd
	aa = T
	ab = gd
	goto i
bg:
	jC = m.Env.PyObject_SetItem(m, e, et, T)
	a = m.M
	eu = jC
	goto bh
bi:
	jV = m.Env.PyObject_SetItem(m, e, eD, J)
	a = m.M
	eE = jV
	goto bj
bk:
	j8 = m.Env.PyObject_SetItem(m, e, eJ, L)
	a = m.M
	eK = j8
	goto bl
bm:
	kb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	aW = 56
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[95])))
	U = Fn7748(m, kd)
	a = m.M
	if U == 0 {
		l = aW
		n = e
		o = bU
		p = v
		goto c
	}
	ke = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[129])))
	kf = *(*int32)(unsafe.Add(a, uint32(U)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(kf)+72))
	if eQ == 0 {
		goto bn
	}
	kg = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, U, eP)
	a = m.M
	ai = kg
bo:
	if ai == 0 {
		bl = aW
		bm = e
		bn = bU
		bo = v
		bp = U
		goto j
	}
	eR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eR {
		goto ai
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eS
	if eS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ai:
	ki = m.G18
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ki
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bi
	kj = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[130])))
	if aj == bi {
		b5 = aW
		b6 = e
		b7 = bi
		b8 = ai
		b9 = v
		goto t
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eT {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = eT + 1
bp:
	aX = m.Env.PyObject_Vectorcall(m, ai, d+52, int32(-2147483648), aj)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eU {
		goto aj
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eV
	if eV != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aj:
	eW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eW {
		goto ak
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eX
	if eX != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ak:
	if aX != 0 {
		goto bq
	}
	b5 = aW
	b6 = e
	b7 = bi
	b8 = 0
	b9 = v
	goto t
bn:
	kh = m.Env.PyObject_GetAttr(m, U, eP)
	a = m.M
	ai = kh
	goto bo
bq:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = v
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = eY
	ax = Fn7749(m, aX, d+52, -2147483647)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eZ {
		goto al
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e0
	if e0 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
al:
	if ax == 0 {
		l = aW
		n = e
		o = eY
		p = v
		goto c
	}
	e1 = 0
	e2 = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[72])))
	kl = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[131])))
	km = m.Env.PyDict_SetItem(m, kk, kl, ax)
	a = m.M
	if !(e1 <= km) {
		b0 = 57
		b1 = e
		b2 = e1
		b3 = ax
		b4 = v
		goto aa
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < e3 {
		goto am
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = e4
	if e4 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
am:
	e5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e5 {
		goto an
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e6
	if e6 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
an:
	e7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e7 {
		goto ao
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e8
	if e8 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ao:
	bV = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[142])))
	ko = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[106])))
	kp = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[143])))
	b = Fn7745(m, kn, ko, kp)
	a = m.M
	if b == 0 {
		f = 1
		g = 88
		goto a
	}
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		x = 88
		y = b
		z = 0
		goto d
	}
	e9 = 0
	fa = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[144])))
	kr = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[145])))
	ks = m.Env.PyDict_SetItem(m, D, kq, kr)
	a = m.M
	if ks < e9 {
		bk = e9
		goto k
	}
	fb = 0
	fc = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[146])))
	ku = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[147])))
	kv = m.Env.PyDict_SetItem(m, D, kt, ku)
	a = m.M
	if kv < fb {
		bk = fb
		goto k
	}
	fd = 0
	fe = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[148])))
	kx = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[145])))
	ky = m.Env.PyDict_SetItem(m, D, kw, kx)
	a = m.M
	if ky < fd {
		bk = fd
		goto k
	}
	kz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kA = m.G16
	kB = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[110])))
	if kz != kA {
		goto br
	}
	kC = m.Env.PyDict_SetItem(m, b, ff, D)
	a = m.M
	fg = kC
bs:
	fh = 0
	if fg < fh {
		bk = fh
		goto k
	}
	fi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fi {
		goto ap
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fj
	if fj != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ap:
	kE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kF = m.G16
	kG = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[144])))
	if kE != kF {
		goto bt
	}
	kH = m.G5
	kI = m.Env.PyDict_SetItem(m, b, fk, kH)
	a = m.M
	fl = kI
bu:
	fm = 0
	if fm <= fl {
		goto bv
	}
	x = 100
	y = b
	z = fm
	goto d
k:
	gb = 0
	W = 88
	X = b
	Y = bk
	Z = gb
	aa = D
	ab = gb
	goto i
br:
	kD = m.Env.PyObject_SetItem(m, b, ff, D)
	a = m.M
	fg = kD
	goto bs
bt:
	kJ = m.G5
	kK = m.Env.PyObject_SetItem(m, b, fk, kJ)
	a = m.M
	fl = kK
	goto bu
bv:
	kL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kM = m.G16
	kN = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[146])))
	if kL != kM {
		goto bw
	}
	kO = m.G5
	kP = m.Env.PyDict_SetItem(m, b, fn, kO)
	a = m.M
	fo = kP
bx:
	fp = 0
	if fp <= fo {
		goto by
	}
	x = 101
	y = b
	z = fp
	goto d
bw:
	kQ = m.G5
	kR = m.Env.PyObject_SetItem(m, b, fn, kQ)
	a = m.M
	fo = kR
	goto bx
by:
	kS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kT = m.G16
	kU = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[148])))
	if kS != kT {
		goto bz
	}
	kV = m.G5
	kW = m.Env.PyDict_SetItem(m, b, fq, kV)
	a = m.M
	fr = kW
bA:
	bW = 0
	if bW <= fr {
		goto bB
	}
	x = 102
	y = b
	z = bW
	goto d
bz:
	kX = m.G5
	kY = m.Env.PyObject_SetItem(m, b, fq, kX)
	a = m.M
	fr = kY
	goto bA
bB:
	ak = 104
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		x = ak
		y = b
		z = bW
		goto d
	}
	fs = 0
	ft = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[149])))
	k0 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[150])))
	k1 = m.Env.PyDict_SetItem(m, q, kZ, k0)
	a = m.M
	if k1 < fs {
		l = ak
		n = b
		o = fs
		p = q
		goto c
	}
	fu = 0
	fv = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[151])))
	k3 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[152])))
	k4 = m.Env.PyDict_SetItem(m, q, k2, k3)
	a = m.M
	if k4 < fu {
		l = ak
		n = b
		o = fu
		p = q
		goto c
	}
	fw = 0
	fx = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[153])))
	k6 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[112])))
	k7 = m.Env.PyDict_SetItem(m, q, k5, k6)
	a = m.M
	if k7 < fw {
		l = ak
		n = b
		o = fw
		p = q
		goto c
	}
	bX = 0
	fy = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[115])))
	k9 = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[154])))
	la = m.Env.PyDict_SetItem(m, q, k8, k9)
	a = m.M
	if la < bX {
		l = ak
		n = b
		o = bX
		p = q
		goto c
	}
	aY = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[155])))
	lc = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[106])))
	ld = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[72])))
	le = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[156])))
	N = Fn7746(m, aY+881184, lb, lc, ld, le)
	a = m.M
	if N == 0 {
		l = ak
		n = b
		o = bX
		p = q
		goto c
	}
	lf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+76)) = q
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aZ {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ + 1
	if aZ == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	lg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lh = m.G16
	li = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[157])))
	if lg != lh {
		goto bC
	}
	lj = m.Env.PyDict_SetItem(m, b, fz, N)
	a = m.M
	fA = lj
bD:
	fB = 0
	if fA < fB {
		h = ak
		i = b
		j = fB
		k = N
		goto b
	}
	fC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fC {
		goto aq
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fD
	if fD != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aq:
	a0 = 126
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		P = a0
		Q = b
		goto e
	}
	fE = 0
	fF = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[153])))
	lm = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[112])))
	ln = m.Env.PyDict_SetItem(m, B, ll, lm)
	a = m.M
	if ln < fE {
		h = a0
		i = b
		j = fE
		k = B
		goto b
	}
	bY = 0
	fG = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[115])))
	lp = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[158])))
	lq = m.Env.PyDict_SetItem(m, B, lo, lp)
	a = m.M
	if lq < bY {
		h = a0
		i = b
		j = bY
		k = B
		goto b
	}
	a1 = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[159])))
	ls = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[106])))
	lt = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[72])))
	lu = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[160])))
	O = Fn7746(m, a1+881200, lr, ls, lt, lu)
	a = m.M
	if O == 0 {
		h = a0
		i = b
		j = bY
		k = B
		goto b
	}
	lv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+76)) = B
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a2 + 1
	if a2 == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a2
	if a2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	lw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lx = m.G16
	ly = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[161])))
	if lw != lx {
		goto bE
	}
	lz = m.Env.PyDict_SetItem(m, b, fH, O)
	a = m.M
	fI = lz
bF:
	fJ = 0
	if fI < fJ {
		l = a0
		n = b
		o = fJ
		p = O
		goto c
	}
	fK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fK {
		goto ar
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fL
	if fL != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ar:
	bZ = 0
	fM = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[142])))
	lC = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[75])))
	w = Fn7747(m, lB, lC, b)
	a = m.M
	if w != 0 {
		goto bG
	}
	gt = 88
	gu = b
	gv = bZ
	goto bb
bC:
	lk = m.Env.PyObject_SetItem(m, b, fz, N)
	a = m.M
	fA = lk
	goto bD
bE:
	lA = m.Env.PyObject_SetItem(m, b, fH, O)
	a = m.M
	fI = lA
	goto bF
bG:
	lD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	a3 = 87
	lE = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[95])))
	V = Fn7748(m, lF)
	a = m.M
	if V == 0 {
		gp = a3
		gq = b
		gr = bZ
		gs = w
		goto T
	}
	lG = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[129])))
	lH = *(*int32)(unsafe.Add(a, uint32(V)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(lH)+72))
	if fO == 0 {
		goto bH
	}
	lI = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, V, fN)
	a = m.M
	al = lI
bI:
	if al == 0 {
		gj = a3
		gk = b
		gl = bZ
		gm = w
		gn = V
		goto U
	}
	fP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fP {
		goto as
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fQ
	if fQ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
as:
	lK = m.G18
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = lK
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bj
	lL = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[130])))
	if am == bj {
		bl = a3
		bm = b
		bn = al
		bo = w
		bp = bj
		goto j
	}
	fR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fR {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = fR + 1
bJ:
	a4 = m.Env.PyObject_Vectorcall(m, al, d+52, int32(-2147483648), am)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fS {
		goto at
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fT
	if fT != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
at:
	fU = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fU {
		goto au
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fV
	if fV != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
au:
	if a4 == 0 {
		gf = a3
		gg = b
		gh = w
		gi = bj
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = w
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = fW
	ay = Fn7749(m, a4, d+52, -2147483647)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fX {
		goto av
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fY
	if fY != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
av:
	if ay == 0 {
		l = a3
		n = b
		o = fW
		p = w
		goto c
	}
	fZ = 0
	f0 = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[72])))
	lN = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[142])))
	lO = m.Env.PyDict_SetItem(m, lM, lN, ay)
	a = m.M
	if fZ <= lO {
		goto bK
	}
	b0 = 88
	b1 = b
	b2 = fZ
	b3 = ay
	b4 = w
	goto aa
bH:
	lJ = m.Env.PyObject_GetAttr(m, V, fN)
	a = m.M
	al = lJ
	goto bI
bK:
	f1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < f1 {
		goto aw
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = f2
	if f2 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aw:
	f3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < f3 {
		goto ax
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = f4
	if f4 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ax:
	f5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f5 {
		goto ay
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f6
	if f6 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ay:
	az = m.Env.PyDict_New(m)
	a = m.M
	if az == 0 {
		goto g
	}
	f7 = 0
	f8 = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[72])))
	lQ = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[162])))
	lR = m.Env.PyDict_SetItem(m, lP, lQ, az)
	a = m.M
	if !(f7 <= lR) {
		x = 1
		y = az
		z = f7
		goto d
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < f9 {
		goto f
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ga
	if ga != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto f
aD:
	lZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lZ != 0 {
		goto f
	}
	l1 = m.G1
	l2 = m.G3
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.Env.PyErr_SetString(m, l3, l1+24240)
	a = m.M
	goto f
aF:
	gV = 0
	goto aG
}
func Fn8684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b1, fB, b, b2, aT, b3, bm, b4, bn, b5, bo, b6, fC, fD, bp, b7 int32
	var bq, b8, br, b9, aU, fE, fF, fG, fH, fI, ca, cb, bs, bt, fJ, bu int32
	var bv, S, T, fK, fL, fM, fN, cc, e, cd, fO, f, fP, fQ, ao, ap int32
	var ce, cf, bw, bx, cg, ch, r, A, aV, aW, U, ci, cj, ck, cl, fR int32
	var cm, fS, cn, fT, fU, B, co, cp, fV, by, fW, aq, cq, cr, fX, fY int32
	var fZ, cs, V, ct, cu, cv, cw, cx, cy, cz, cA, f0, cB, f1, cC, f2 int32
	var f3, W, cD, f4, f5, cE, cF, cG, cH, cI, cJ, cK, d, cL, f6, bz int32
	var f7, ar, cM, cN, f8, f9, ga, cO, h, gb, cP, gc, cQ, gd, ge, C int32
	var bA, gf, gg, bB, bC, cR, cS, cT, cU, D, X, cV, cW, bD, gh, gi int32
	var E, cX, c, cY, cZ, c0, c1, c2, c3, c4, c5, bE, c6, c7, c8, bF int32
	var gj, gk, gl, gm, c9, da, db, dc, gn, aX, gp, j, dd, de, gq, gr int32
	var gs, df, g, dg, gt, bG, gu, as, dh, di, gv, gw, gx, dj, k, gy int32
	var dk, gz, dl, gA, gB, F, dm, dn, do, gC, dp, gD, dq, gE, gF, Y int32
	var bH, gG, gH, bI, bJ, dr, ds, dt, du, at, Z, dv, dw, G, dx, dy int32
	var dz, dA, dB, dC, dD, dE, dF, gI, bK, gJ, au, dG, dH, gK, gL, gM int32
	var dI, dJ, dK, gN, gO, gP, dL, i, dM, gQ, bL, gR, av, dN, dO, gS int32
	var gT, gU, dP, l, gV, dQ, gW, dR, gX, gY, H, dS, dT, dU, gZ, dV int32
	var g0, dW, g1, g2, aa, dX, g3, g4, bM, bN, dY, dZ, d0, d1, aw, ab int32
	var d2, d3, I, d4, d5, d6, d7, d8, d9, ea, eb, ec, g5, bO, g6, ax int32
	var ed, ee, g7, g8, g9, ef, n, ha, eg, hb, eh, hc, hd, o, ei, ej int32
	var he, hf, bP, bQ, ek, el, em, en, J, eo, ep, ac, hg, K, eq, er int32
	var es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, p, hh, eE, hi int32
	var eF, hj, hk, q, eG, eH, eI, hl, hm, bR, bS, eJ, eK, eL, eM, ad int32
	var L, eN, eO, hn, N, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ int32
	var e0, bT, bU, bV, bW, bX, bY, bZ, aY, aZ, a0, a1, a2, a3, a4, e1 int32
	var e2, ae, af, ag, ah, ai, aj, ay, az, aA, ak, al, am, an, e3, e4 int32
	var e5, e6, e7, e8, b0, s, t, u, v, w, x, y, e9, fa, aB, aC int32
	var aD, aE, aF, aG, a5, a6, a7, a8, a9, ba, fb, fc, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, fd, fe, bb, bc, bd, be, ff, O, P, Q int32
	var R, fg, fh, fi, fj, fk, fl, fm, fn, z, bf, fo, fp, bg, fq, fr int32
	var bh, fs, ft, aR, bi, ho, hp, hq, bj, fu, fv, bk, fw, fx, bl, fy int32
	var fz, fA, aS int32
	var hr, hs int64
	_, _ = fG, hq
	b1 = 0
	fB = m.G0
	b = fB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	b2 = m.G1
	hr = *(*int64)(unsafe.Add(a, uint32(b2)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b2)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hs
	if l3 == b1 {
		goto G
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aT < 0 {
		goto d
	}
	if aT == 0 {
		goto G
	}
	b3 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aC
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto aD
	default:
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aU + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aU + 27635
	fE = m.G15
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_Format(m, fF, aU+124861, b)
	a = m.M
e:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bk == 0 {
		goto n
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fw {
		goto n
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fx
	if fx != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
n:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bl == 0 {
		goto o
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fy {
		goto o
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fz
	if fz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
o:
	fA = m.G1
	Fn8573(m, fA+108455, 127, fA+1635)
	a = m.M
	aS = 0
f:
	m.G0 = b + 96
	return aS
d:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bj == 0 {
		goto e
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fu {
		goto e
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fv
	if fv != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bi + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bi + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bi + 27635
	ho = m.G15
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_Format(m, hp, bi+124861, b+32)
	a = m.M
	goto d
aF:
	aR = T + 2
	goto b
aG:
	aR = T + 3
	goto b
aH:
	aR = l2 + bt
	goto b
g:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cd + 1
aI:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	fP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fQ = m.G12
	if fP == fQ {
		goto aJ
	}
	r = 0
	A = e
	aV = b + 84
	aW = -2147483647
p:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fO
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	U = Fn8566(m, A, aV, aW)
	a = m.M
	if r == 0 {
		goto q
	}
	ci = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ci {
		goto q
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cj
	if cj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	ck = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ck {
		goto J
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cl
	if cl != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	if U == 0 {
		goto aK
	}
	fR = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[165])))
	fS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(fS)+72))
	if cn == 0 {
		goto aL
	}
	fT = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, f, cm)
	a = m.M
	B = fT
aM:
	if B != 0 {
		goto aN
	}
	co = 0
	ay = 131
	az = co
	aA = co
h:
	ak = ay
	al = az
	am = 0
	an = aA
c:
	e3 = m.G1
	Fn8573(m, e3+108455, ak, e3+1635)
	a = m.M
	O = al
	P = am
	Q = 0
	R = an
r:
	fg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fg {
		goto K
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fh
	if fh != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
K:
	if R == 0 {
		goto s
	}
	fi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fi {
		goto s
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fj
	if fj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
s:
	if O == 0 {
		goto t
	}
	fk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fk {
		goto t
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fl
	if fl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
t:
	if P == 0 {
		z = Q
		goto i
	}
	fm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fm {
		z = Q
		goto i
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fn
	if fn != 0 {
		z = Q
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	z = Q
i:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bf == 0 {
		goto u
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fo {
		goto u
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fp
	if fp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
u:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bg == 0 {
		goto v
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fq {
		goto v
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fr
	if fr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
v:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bh == 0 {
		aS = z
		goto f
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fs {
		aS = z
		goto f
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ft
	if ft != 0 {
		aS = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	aS = z
	goto f
L:
	ca = 3
	cb = l2 & ca
	if cb == ca {
		bv = l2
		goto aO
	}
	bs = b + 64 + l2<<2
	bt = 0
aP:
	fJ = *(*int32)(unsafe.Add(a, uint32(bs)))
	if fJ == 0 {
		goto aH
	}
	bu = bt + 1
	if cb^bu != 3 {
		bs = bs + 4
		bt = bu
		goto aP
	}
	bv = l2 + bu
aO:
	if uint32(l2) < 3 {
		goto g
	}
	S = b + 64 + bv<<2
	T = bv
aQ:
	fK = *(*int32)(unsafe.Add(a, uint32(S)))
	if fK == 0 {
		aR = T
		goto b
	}
	fL = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if fL != 0 {
		goto aR
	}
	aR = T + 1
	goto b
aC:
	fH = m.G1
	fI = Fn8678(m, l3, b3, b+80, b+64, l2, aT, fH+109833)
	a = m.M
	if fI < 0 {
		goto d
	}
	goto L
G:
	if l2 != 3 {
		goto aE
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	b7 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < b7 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = b7 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < b8 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = b8 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < b9 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = b9 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	goto g
H:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < b6 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = b6 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bo
	fC = m.G1
	fD = Fn8678(m, l3, b3, b+80, b+64, l2, aT, fC+109833)
	a = m.M
	if fD < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto L
I:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < b5 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = b5 + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bn
	goto H
aD:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < b4 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = b4 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bm
	goto I
aR:
	fM = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if fM == 0 {
		goto aF
	}
	fN = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if fN == 0 {
		goto aG
	}
	cc = T + 4
	if cc != 3 {
		S = S + 16
		T = cc
		goto aQ
	}
	goto g
aJ:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ce {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = ce + 1
aY:
	cf = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cf {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cf + 1
aZ:
	bw = 2
	bx = b + 80
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cg {
		r = ap
		A = ao
		aV = bx
		aW = bw
		goto p
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ch
	if ch != 0 {
		r = ap
		A = ao
		aV = bx
		aW = bw
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	r = ap
	A = ao
	aV = bx
	aW = bw
	goto p
j:
	ff = m.G1
	Fn8573(m, ff+108455, be, ff+1635)
	a = m.M
	O = bb
	P = bc
	Q = 0
	R = bd
	goto r
w:
	fd = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fd {
		bb = aN
		bc = aO
		bd = aP
		be = aQ
		goto j
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fe
	if fe != 0 {
		bb = aN
		bc = aO
		bd = aP
		be = aQ
		goto j
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	bb = aN
	bc = aO
	bd = aP
	be = aQ
	goto j
k:
	if aH == 0 {
		bb = aI
		bc = aJ
		bd = aK
		be = aL
		goto j
	}
	aM = aH
	aN = aI
	aO = aJ
	aP = aK
	aQ = aL
	goto w
M:
	fb = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fb {
		aH = a5
		aI = a7
		aJ = a8
		aK = a9
		aL = ba
		goto k
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fc
	if fc != 0 {
		aH = a5
		aI = a7
		aJ = a8
		aK = a9
		aL = ba
		goto k
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	aH = a5
	aI = a7
	aJ = a8
	aK = a9
	aL = ba
	goto k
l:
	if aC == 0 {
		aH = aB
		aI = aD
		aJ = aE
		aK = aF
		aL = aG
		goto k
	}
	a5 = aB
	a6 = aC
	a7 = aD
	a8 = aE
	a9 = aF
	ba = aG
	goto M
a:
	e9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e9 {
		aB = t
		aC = u
		aD = v
		aE = w
		aF = x
		aG = y
		goto l
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fa
	if fa != 0 {
		aB = t
		aC = u
		aD = v
		aE = w
		aF = x
		aG = y
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	aB = t
	aC = u
	aD = v
	aE = w
	aF = x
	aG = y
	goto l
N:
	b0 = 0
	s = e5
	t = e6
	u = e7
	v = b0
	w = b0
	x = b0
	y = e8
	goto a
O:
	e4 = 0
	e5 = B
	e6 = e4
	e7 = e4
	e8 = 131
	goto N
x:
	cL = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[166])))
	bz = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[167])))
	f7 = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, f6, bz, f7)
	a = m.M
	if ar == 0 {
		goto a0
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cM {
		h = ar
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cM + 1
	h = ar
P:
	gb = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[168])))
	gc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if cQ == 0 {
		goto a1
	}
	gd = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, f, cP)
	a = m.M
	C = gd
a2:
	if C != 0 {
		goto a3
	}
	bA = 0
	a5 = bA
	a6 = h
	a7 = bA
	a8 = bA
	a9 = d
	ba = 135
	goto M
aK:
	cK = m.G1
	Fn8573(m, cK+108455, 128, cK+1635)
	a = m.M
	z = 0
	goto i
aL:
	fU = m.Env.PyObject_GetAttr(m, f, cm)
	a = m.M
	B = fU
	goto aM
aN:
	cp = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[166])))
	by = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[169])))
	fW = *(*int32)(unsafe.Add(a, uint32(by)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, fV, by, fW)
	a = m.M
	if aq == 0 {
		goto a4
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cq {
		V = aq
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cq + 1
	V = aq
Q:
	ct = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ct {
		goto R
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cu
	if cu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
R:
	cv = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cv {
		goto S
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cw
	if cw != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
S:
	if B != V {
		goto a5
	}
	cx = m.G5
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < cy {
		d = cx
		goto x
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = cy + 1
	d = cz
	goto x
a4:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto a6
	}
	fX = m.G22
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = m.Env.PyErr_GivenExceptionMatches(m, cr, fY)
	a = m.M
	if fZ == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	cs = Fn8576(m, by)
	a = m.M
	if cs == 0 {
		goto O
	}
	V = cs
	goto Q
a5:
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cA {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cA + 1
a7:
	f0 = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[165])))
	f1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(f1)+72))
	if cC == 0 {
		goto a8
	}
	f2 = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, f, cB)
	a = m.M
	W = f2
a9:
	if W != 0 {
		goto ba
	}
	cD = 0
	e5 = e
	e6 = cD
	e7 = cD
	e8 = 132
	goto N
a8:
	f3 = m.Env.PyObject_GetAttr(m, f, cB)
	a = m.M
	W = f3
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	cE = m.Env.PyObject_VectorcallMethod(m, f5, b+80, int32(-2147483646), int32(0))
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cF {
		goto T
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cG
	if cG != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	cH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cH {
		goto U
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cI
	if cI != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
U:
	if cE != 0 {
		d = cE
		goto x
	}
	cJ = 0
	ay = 132
	az = cJ
	aA = cJ
	goto h
V:
	ay = 135
	az = 0
	aA = d
	goto h
a0:
	cN = m.Env.PyErr_Occurred(m)
	a = m.M
	if cN == 0 {
		goto bb
	}
	f8 = m.G22
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = m.Env.PyErr_GivenExceptionMatches(m, cN, f9)
	a = m.M
	if ga == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	cO = Fn8576(m, bz)
	a = m.M
	if cO == 0 {
		goto V
	}
	h = cO
	goto P
a1:
	ge = m.Env.PyObject_GetAttr(m, f, cP)
	a = m.M
	C = ge
	goto a2
a3:
	gf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gg = m.G12
	if gf == gg {
		goto bc
	}
	D = 0
	X = h
	cV = b + 80 | 4
	cW = -2147483647
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	bD = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gi
	E = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[173])))
	if E == 0 {
		c6 = C
		c7 = D
		c8 = X
		goto be
	}
	cX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cX {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cX + 1
bf:
	c = m.Env.PyObject_Vectorcall(m, X, cV, cW, E)
	a = m.M
	if D == 0 {
		goto y
	}
	cY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cY {
		goto y
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cZ
	if cZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	c0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c0 {
		goto W
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c1
	if c1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
W:
	c2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c2 {
		goto X
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c3
	if c3 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
X:
	c4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c4 {
		goto Y
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c5
	if c5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Y:
	if c != 0 {
		goto bg
	}
	bE = 0
	c6 = bE
	c7 = bE
	c8 = bE
be:
	bF = 0
	bT = c6
	bU = c7
	bV = bF
	bW = c8
	bX = bF
	bY = bF
	bZ = 135
bh:
	if bU == 0 {
		ae = bT
		af = bV
		ag = bW
		ah = bX
		ai = bY
		aj = bZ
		goto m
	}
	aY = bT
	aZ = bU
	a0 = bV
	a1 = bW
	a2 = bX
	a3 = bY
	a4 = bZ
bi:
	e1 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e1 {
		ae = aY
		af = a0
		ag = a1
		ah = a2
		ai = a3
		aj = a4
		goto m
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e2
	if e2 != 0 {
		ae = aY
		af = a0
		ag = a1
		ah = a2
		ai = a3
		aj = a4
		goto m
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	ae = aY
	af = a0
	ag = a1
	ah = a2
	ai = a3
	aj = a4
m:
	if ae == 0 {
		aB = af
		aC = ag
		aD = ah
		aE = ai
		aF = d
		aG = aj
		goto l
	}
	s = ae
	t = af
	u = ag
	v = ah
	w = ai
	x = d
	y = aj
	goto a
bc:
	bB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cR {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cR + 1
bj:
	cS = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cS {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cS + 1
bk:
	cT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cT {
		goto Z
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cU
	if cU != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	D = bC
	X = bB
	cV = b + 80
	cW = 2
	goto bd
z:
	ay = 137
	az = c
	aA = d
	goto h
aa:
	aM = g
	aN = c
	aO = 0
	aP = d
	aQ = 137
	goto w
bg:
	gj = m.G18
	if c == gj {
		goto ab
	}
	gk = m.G17
	if c == gk {
		goto ab
	}
	gl = m.G5
	if c != gl {
		goto bl
	}
ab:
	gm = m.G18
	db = base.B2i32(c == gm)
bm:
	dc = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[166])))
	aX = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[174])))
	gp = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, gn, aX, gp)
	a = m.M
	if db == 0 {
		goto bn
	}
	if j == 0 {
		goto bo
	}
	dd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dd {
		g = j
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dd + 1
	g = j
ac:
	dg = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[166])))
	bG = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[175])))
	gu = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, gt, bG, gu)
	a = m.M
	if as == 0 {
		goto bp
	}
	dh = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dh {
		k = as
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dh + 1
	k = as
ad:
	gy = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[176])))
	gz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(gz)+72))
	if dl == 0 {
		goto bq
	}
	gA = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, k, dk)
	a = m.M
	F = gA
br:
	if F != 0 {
		goto bs
	}
	dm = 0
	s = k
	t = g
	u = dm
	v = c
	w = dm
	x = d
	y = 137
	goto a
bl:
	c9 = 0
	da = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if c9 <= da {
		db = da
		goto bm
	}
	ak = 136
	al = c
	am = c9
	an = d
	goto c
A:
	hh = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[177])))
	hi = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(hi)+72))
	if eF == 0 {
		goto bt
	}
	hj = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, p, eE)
	a = m.M
	q = hj
bu:
	if q != 0 {
		goto bv
	}
	eG = 0
	s = p
	t = eG
	u = eG
	v = c
	w = G
	x = d
	y = 138
	goto a
bn:
	if j == 0 {
		goto bw
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dJ {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dJ + 1
bx:
	i = j
by:
	dM = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[166])))
	bL = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[175])))
	gR = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, gQ, bL, gR)
	a = m.M
	if av == 0 {
		goto bz
	}
	dN = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dN {
		l = av
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dN + 1
	l = av
ae:
	gV = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[178])))
	gW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if dR == 0 {
		goto bA
	}
	gX = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, l, dQ)
	a = m.M
	H = gX
bB:
	dS = 144
	if H == 0 {
		eB = l
		eC = dS
		goto af
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dT {
		goto ag
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dU
	if dU != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ag:
	gZ = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[168])))
	g0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(g0)+72))
	if dW == 0 {
		goto bC
	}
	g1 = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, f, dV)
	a = m.M
	aa = g1
bD:
	if aa != 0 {
		goto bE
	}
	dX = 0
	s = i
	t = dX
	u = H
	v = c
	w = dX
	x = d
	y = dS
	goto a
bo:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto bF
	}
	gq = m.G22
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = m.Env.PyErr_GivenExceptionMatches(m, de, gr)
	a = m.M
	if gs == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	df = Fn8576(m, aX)
	a = m.M
	if df == 0 {
		goto z
	}
	g = df
	goto ac
bp:
	di = m.Env.PyErr_Occurred(m)
	a = m.M
	if di == 0 {
		goto bG
	}
	gv = m.G22
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = m.Env.PyErr_GivenExceptionMatches(m, di, gw)
	a = m.M
	if gx == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	dj = Fn8576(m, bG)
	a = m.M
	if dj == 0 {
		goto aa
	}
	k = dj
	goto ad
bq:
	gB = m.Env.PyObject_GetAttr(m, k, dk)
	a = m.M
	F = gB
	goto br
bs:
	dn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dn {
		goto ah
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = do
	if do != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ah:
	gC = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[168])))
	gD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(gD)+72))
	if dq == 0 {
		goto bH
	}
	gE = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, f, dp)
	a = m.M
	Y = gE
bI:
	if Y != 0 {
		goto bJ
	}
	bH = 0
	aY = bH
	aZ = F
	a0 = g
	a1 = bH
	a2 = c
	a3 = bH
	a4 = 137
	goto bi
bH:
	gF = m.Env.PyObject_GetAttr(m, f, dp)
	a = m.M
	Y = gF
	goto bI
bJ:
	gG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gH = m.G12
	if gG == gH {
		goto bK
	}
	at = g
	Z = 0
	dv = b + 84
	dw = -2147483646
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	G = Fn8566(m, at, dv, dw)
	a = m.M
	if Z == 0 {
		goto B
	}
	dx = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dx {
		goto B
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dy
	if dy != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
B:
	dz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dz {
		goto ai
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dA
	if dA != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ai:
	dB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dB {
		goto aj
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dC
	if dC != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aj:
	dD = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dD {
		goto ak
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dE
	if dE != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ak:
	if G == 0 {
		goto z
	}
	dF = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[166])))
	bK = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[175])))
	gJ = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, gI, bK, gJ)
	a = m.M
	if au == 0 {
		goto bM
	}
	dG = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dG {
		p = au
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dG + 1
	p = au
	goto A
bK:
	bI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < dr {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dr + 1
bN:
	ds = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ds {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = ds + 1
bO:
	dt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dt {
		goto al
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = du
	if du != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
al:
	at = bI
	Z = bJ
	dv = b + 80
	dw = 3
	goto bL
bM:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto am
	}
	gK = m.G22
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_GivenExceptionMatches(m, dH, gL)
	a = m.M
	if gM != 0 {
		goto bP
	}
	ak = 138
	al = c
	am = G
	an = d
	goto c
am:
	dI = Fn8576(m, bK)
	a = m.M
	if dI != 0 {
		p = dI
		goto A
	}
	ak = 138
	al = c
	am = G
	an = d
	goto c
bP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
C:
	ay = 144
	az = c
	aA = d
	goto h
bw:
	dK = m.Env.PyErr_Occurred(m)
	a = m.M
	if dK == 0 {
		goto bQ
	}
	gN = m.G22
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.Env.PyErr_GivenExceptionMatches(m, dK, gO)
	a = m.M
	if gP == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	dL = Fn8576(m, aX)
	a = m.M
	if dL == 0 {
		goto C
	}
	i = dL
	goto by
af:
	eD = 0
	s = i
	t = eB
	u = eD
	v = c
	w = eD
	x = d
	y = eC
	goto a
an:
	eB = 0
	eC = 144
	goto af
bz:
	dO = m.Env.PyErr_Occurred(m)
	a = m.M
	if dO == 0 {
		goto bR
	}
	gS = m.G22
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_GivenExceptionMatches(m, dO, gT)
	a = m.M
	if gU == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	dP = Fn8576(m, bL)
	a = m.M
	if dP == 0 {
		goto an
	}
	l = dP
	goto ae
bA:
	gY = m.Env.PyObject_GetAttr(m, l, dQ)
	a = m.M
	H = gY
	goto bB
bC:
	g2 = m.Env.PyObject_GetAttr(m, f, dV)
	a = m.M
	aa = g2
	goto bD
bE:
	g3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g4 = m.G12
	if g3 == g4 {
		goto bS
	}
	aw = i
	ab = 0
	d2 = b + 84
	d3 = -2147483646
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	I = Fn8566(m, aw, d2, d3)
	a = m.M
	if ab == 0 {
		goto D
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d4 {
		goto D
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = d5
	if d5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
D:
	d6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d6 {
		goto ao
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d7
	if d7 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ao:
	d8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d8 {
		goto ap
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d9
	if d9 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ap:
	ea = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ea {
		goto aq
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eb
	if eb != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aq:
	if I == 0 {
		goto C
	}
	ec = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[166])))
	bO = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[175])))
	g6 = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, g5, bO, g6)
	a = m.M
	if ax == 0 {
		goto bU
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ed {
		n = ax
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ed + 1
	n = ax
ar:
	ha = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[179])))
	hb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(hb)+72))
	if eh == 0 {
		goto bV
	}
	hc = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, n, eg)
	a = m.M
	o = hc
bW:
	if o != 0 {
		goto bX
	}
	aM = n
	aN = c
	aO = I
	aP = d
	aQ = 145
	goto w
bS:
	bM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < dY {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = dY + 1
bY:
	dZ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dZ {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = dZ + 1
bZ:
	d0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d0 {
		goto as
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d1
	if d1 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
as:
	aw = bM
	ab = bN
	d2 = b + 80
	d3 = 3
	goto bT
bU:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee == 0 {
		goto at
	}
	g7 = m.G22
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_GivenExceptionMatches(m, ee, g8)
	a = m.M
	if g9 != 0 {
		goto b0
	}
	ak = 145
	al = c
	am = I
	an = d
	goto c
at:
	ef = Fn8576(m, bO)
	a = m.M
	if ef != 0 {
		n = ef
		goto ar
	}
	ak = 145
	al = c
	am = I
	an = d
	goto c
b0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bV:
	hd = m.Env.PyObject_GetAttr(m, n, eg)
	a = m.M
	o = hd
	goto bW
bX:
	ei = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ei {
		goto au
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ej
	if ej != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
au:
	he = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hf = m.G12
	if he == hf {
		goto b1
	}
	J = 0
	eo = b + 80 | 4
	ep = -2147483647
	ac = o
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	hg = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[180])))
	if K == 0 {
		ez = J
		eA = ac
		goto b3
	}
	eq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eq {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = eq + 1
b4:
	er = m.Env.PyObject_Vectorcall(m, ac, eo, ep, K)
	a = m.M
	if J == 0 {
		goto E
	}
	es = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < es {
		goto E
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = et
	if et != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
E:
	eu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eu {
		goto av
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ev
	if ev != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
av:
	ew = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ew {
		goto aw
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ex
	if ex != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aw:
	if er != 0 {
		O = c
		P = I
		Q = er
		R = d
		goto r
	}
	ey = 0
	ez = ey
	eA = ey
b3:
	ae = ez
	af = 0
	ag = eA
	ah = c
	ai = I
	aj = 145
	goto m
b1:
	bP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ek {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ek + 1
b5:
	el = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < el {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = el + 1
b6:
	em = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < em {
		goto ax
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = en
	if en != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ax:
	J = bQ
	eo = b + 80
	ep = 2
	ac = bP
	goto b2
bt:
	hk = m.Env.PyObject_GetAttr(m, p, eE)
	a = m.M
	q = hk
	goto bu
bv:
	eH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eH {
		goto ay
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eI
	if eI != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ay:
	hl = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hm = m.G12
	if hl == hm {
		goto b7
	}
	ad = q
	L = 0
	eN = b + 80 | 4
	eO = -2147483647
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	hn = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[180])))
	if N == 0 {
		eY = ad
		eZ = L
		goto b9
	}
	eP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eP {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = eP + 1
ca:
	eQ = m.Env.PyObject_Vectorcall(m, ad, eN, eO, N)
	a = m.M
	if L == 0 {
		goto F
	}
	eR = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eR {
		goto F
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eS
	if eS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
F:
	eT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eT {
		goto az
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eU
	if eU != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
az:
	eV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eV {
		goto aA
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eW
	if eW != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aA:
	if eQ != 0 {
		O = c
		P = G
		Q = eQ
		R = d
		goto r
	}
	eX = 0
	eY = eX
	eZ = eX
b9:
	e0 = 0
	bT = e0
	bU = eY
	bV = eZ
	bW = e0
	bX = c
	bY = G
	bZ = 138
	goto bh
b7:
	bR = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(q)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eJ {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = eJ + 1
cb:
	eK = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < eK {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = eK + 1
cc:
	eL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eL {
		goto aB
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eM
	if eM != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aB:
	ad = bR
	L = bS
	eN = b + 80
	eO = 2
	goto b8
}
func Fn9023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ic, b, c0, id, aS, c1, bN, c2, bO, c3, ie, ig, bP, c4, bQ, c5 int32
	var aT, ih, ii, ij, ik, il, c6, bR, bS, c7, im, c8, c9, bT, Z, aa int32
	var in, io, ip, iq, da, aU, f, C, h, db, ir, is, dc, it, iu, iv int32
	var o, at, iw, dd, ix, iy, iz, de, iA, iB, df, iC, iD, dg, dh, bU int32
	var L, bV, di, iE, iF, bW, bX, dj, dk, iG, D, ab, dl, E, dm, dn int32
	var do, F, d, e, dp, iH, iI, g, dq, dr, ds, s, dt, du, dv, iJ int32
	var bY, iK, au, dw, dx, iL, iM, iN, dy, bZ, dz, dA, dB, iO, iP, w int32
	var dC, ac, dD, iQ, iR, ad, ae, dE, dF, b0, b1, dG, dH, N, aV, aW int32
	var av, x, dI, dJ, b2, dK, dL, u, dM, iS, iT, iU, dN, iV, iW, dO int32
	var af, dP, dQ, iX, G, dR, dS, iY, iZ, i0, O, dT, dU, dV, dW, i1 int32
	var dX, dY, i2, b3, i3, dZ, aw, ax, b4, d0, i4, ag, b5, d1, i5, t int32
	var d2, d3, d4, d5, d6, d7, i6, i7, ah, d8, d9, i8, ea, eb, i9, ja int32
	var jb, ec, ed, ee, ef, eg, eh, jc, jd, je, ei, ej, jf, jg, ek, jh int32
	var el, em, en, ji, jj, jk, b6, b7, aX, eo, ep, eq, ay, er, es, et int32
	var eu, jl, ev, jm, ew, jn, b8, jo, aY, ex, ey, jp, jq, jr, js, jt int32
	var ju, ez, eA, eB, jv, jw, b9, eC, jx, jy, aZ, jz, eD, jA, eE, jB int32
	var eF, eG, ca, eH, eI, cb, eJ, eK, eL, eM, jC, cc, eN, eO, c, q int32
	var jD, cd, P, jE, eP, ce, eQ, cf, eR, jF, H, k, p, eS, jG, jH int32
	var v, eT, eU, eV, eW, eX, jI, jJ, eY, eZ, cg, e0, e1, e2, e3, jK int32
	var jL, e4, ch, e5, jM, jN, Q, e6, e7, ci, e8, e9, fa, fb, fc, fd int32
	var fe, ff, fg, fh, fi, a0, fj, fk, fl, a1, fm, fn, a2, fo, fp, I int32
	var cj, fq, ai, fr, aj, fs, y, i, ft, jO, ck, jP, az, fu, fv, jQ int32
	var jR, jS, cl, l, jT, jU, jV, jW, fw, jX, fx, cm, fy, cn, co, fz int32
	var fA, cp, fB, jY, aA, fC, cq, cr, fD, jZ, fE, cs, ak, j0, j1, j2 int32
	var a3, ct, fF, cu, fG, j3, fH, cv, fI, j4, fJ, aB, cw, j5, a4, fK int32
	var fL, fM, j6, j7, a5, fN, fO, fP, fQ, fR, fS, fT, fU, cx, fV, fW int32
	var cy, fX, fY, fZ, a6, f0, f1, f2, a7, f3, f4, f5, f6, f7, f8, f9 int32
	var J, ga, gb, al, gc, am, gd, z, j, ge, j8, cz, j9, aC, gf, gg int32
	var ka, kb, kc, cA, n, kd, ke, kf, kg, gh, kh, gi, cB, gj, cC, cD int32
	var gk, gl, cE, gm, ki, aD, gn, cF, cG, gp, kj, gq, cH, an, kk, kl int32
	var km, a8, cI, gr, cJ, gs, kn, gt, cK, gu, ko, gv, aE, cL, kp, a9 int32
	var gw, gx, gy, kq, kr, ba, gz, gA, gB, gC, gD, gE, cM, gF, r, gG int32
	var gH, ks, gI, kt, gJ, ku, kv, ao, gK, kw, kx, bb, gL, gM, gN, gO int32
	var ky, gP, gQ, gR, gS, bc, gT, gU, gV, gW, gX, bd, gY, gZ, g0, be int32
	var g1, g2, g3, g4, g5, g6, g7, cN, g8, g9, K, ha, A, cO, kz, hb int32
	var hc, cP, hd, aF, he, cQ, hf, aG, hg, aH, hh, hi, hj, bf, hk, hl int32
	var hm, hn, ho, hp, ap, bg, bh, kA, kB, bi, hq, hr, hs, ht, hu, hv int32
	var hw, cR, cS, R, hx, bj, hy, hz, hA, hB, aI, hC, hD, aq, ar, as int32
	var hE, aJ, aK, aL, S, aM, aN, aO, hF, hG, bk, bl, bm, hH, cT, cU int32
	var cV, cW, cX, bn, bo, bp, bq, br, bs, bt, hI, hJ, bu, bv, bw, cY int32
	var bx, by, bz, hK, hL, bA, hM, hN, bB, hO, hP, hQ, cZ, bC, bD, bE int32
	var bF, bG, bH, hR, hS, T, U, B, V, W, X, Y, hT, hU, hV, hW int32
	var hX, hY, hZ, h0, h1, h2, bI, h3, h4, bJ, h5, h6, aP, bK, kC, kD int32
	var kE, bL, h7, h8, bM, h9, ia, ib, aQ, aR int32
	var kF int64
	_, _, _, _, _, _ = ij, iz, j7, kr, kB, kE
	ic = m.G0
	b = ic - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	c0 = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = id
	kF = *(*int64)(unsafe.Add(a, uint32(c0)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kF
	if l3 == 0 {
		goto az
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aS < 0 {
		goto n
	}
	if aS == 0 {
		goto az
	}
	c1 = l1 + l2<<2
	switch l2 {
	case 0:
		goto bn
	case 1:
		goto aA
	case 2:
		goto bo
	default:
	}
bp:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT + 80058
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aT + 27635
	ih = m.G15
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = m.Env.PyErr_Format(m, ii, aT+124861, b+16)
	a = m.M
o:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bM == 0 {
		goto u
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < h9 {
		goto u
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = ia
	if ia != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
u:
	ib = m.G1
	Fn8765(m, ib+80018, 1467, ib+3787)
	a = m.M
	aQ = 0
	aR = b
p:
	m.G0 = aR + 144
	return aQ
n:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bL == 0 {
		goto o
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < h7 {
		goto o
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = h8
	if h8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	goto o
d:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bK + 80058
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bK + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bK + 27635
	kC = m.G15
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = m.Env.PyErr_Format(m, kD, bK+124861, b+48)
	a = m.M
	goto n
bq:
	aP = Z + 2
	goto d
br:
	aP = Z + 3
	goto d
q:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	h = m.Env.PyDict_New(m)
	a = m.M
	if h != 0 {
		goto bs
	}
	bk = 0
	bl = C
	bm = 1478
v:
	hH = 0
	cT = bk
	cU = hH
	cV = bl
	cW = bm
	cX = hH
aB:
	bn = cT
	bo = cU
	bp = cV
	bq = 0
	br = cW
	bs = cX
w:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bt == 0 {
		goto x
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hI {
		goto x
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hJ
	if hJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
x:
	bu = bn
	bv = bp
	bw = bq
	cY = br
	bx = bo
	by = bs
aC:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bz == 0 {
		goto y
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hK {
		goto y
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hL
	if hL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
y:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bA == 0 {
		goto z
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hM {
		goto z
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hN
	if hN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
z:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bB == 0 {
		goto A
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hO {
		goto A
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hP
	if hP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
A:
	hQ = m.G1
	Fn8765(m, hQ+80018, cY, hQ+3787)
	a = m.M
	cZ = 0
	if h == cZ {
		T = bu
		U = cZ
		B = b
		V = bv
		W = bw
		X = bx
		Y = by
		goto B
	}
	bC = bu
	bD = cZ
	bE = bv
	bF = bw
	bG = bx
	bH = by
bt:
	hR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hR {
		T = bC
		U = bD
		B = b
		V = bE
		W = bF
		X = bG
		Y = bH
		goto B
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hS
	if hS != 0 {
		T = bC
		U = bD
		B = b
		V = bE
		W = bF
		X = bG
		Y = bH
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	T = bC
	U = bD
	B = b
	V = bE
	W = bF
	X = bG
	Y = bH
B:
	if V == 0 {
		goto C
	}
	hT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hT {
		goto C
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hU
	if hU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
C:
	if T == 0 {
		goto D
	}
	hV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hV {
		goto D
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hW
	if hW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
D:
	if Y == 0 {
		goto E
	}
	hX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hX {
		goto E
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hY
	if hY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
E:
	if X == 0 {
		goto F
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hZ {
		goto F
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = h0
	if h0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
F:
	if W == 0 {
		goto G
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < h1 {
		goto G
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = h2
	if h2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
G:
	bI = *(*int32)(unsafe.Add(a, uint32(B)+80))
	if bI == 0 {
		goto H
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < h3 {
		goto H
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = h4
	if h4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
H:
	bJ = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if bJ == 0 {
		aQ = U
		aR = B
		goto p
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < h5 {
		aQ = U
		aR = B
		goto p
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = h6
	if h6 != 0 {
		aQ = U
		aR = B
		goto p
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	aQ = U
	aR = B
	goto p
aD:
	c6 = (2 - l2) & 3
	if c6 == 0 {
		bT = l2
		goto bu
	}
	bR = l2
	bS = b + 80 + l2<<2
	c7 = c6
bv:
	im = *(*int32)(unsafe.Add(a, uint32(bS)))
	if im == 0 {
		aP = bR
		goto d
	}
	c8 = bR + 1
	c9 = c7 + -1
	if c9 != 0 {
		bR = c8
		bS = bS + 4
		c7 = c9
		goto bv
	}
	bT = c8
bu:
	if uint32(l2+1) < 3 {
		goto q
	}
	Z = bT
	aa = b + 80 + bT<<2
bw:
	in = *(*int32)(unsafe.Add(a, uint32(aa)))
	if in == 0 {
		aP = Z
		goto d
	}
	io = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if io != 0 {
		goto bx
	}
	aP = Z + 1
	goto d
bn:
	ik = m.G1
	il = Fn8903(m, l3, c1, b+88, b+80, l2, aS, ik+80058)
	a = m.M
	if il < 0 {
		goto n
	}
	goto aD
az:
	if l2 != 2 {
		goto bp
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	c4 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < c4 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = c4 + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < c5 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = c5 + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bQ
	goto q
aA:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < c3 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = c3 + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bO
	ie = m.G1
	ig = Fn8903(m, l3, c1, b+88, b+80, l2, aS, ie+80058)
	a = m.M
	if ig < 0 {
		goto n
	}
	if 1 < uint32(l2) {
		goto q
	}
	goto aD
bo:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < c2 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = c2 + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bN
	goto aA
bx:
	ip = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	if ip == 0 {
		goto bq
	}
	iq = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	if iq == 0 {
		goto br
	}
	da = Z + 4
	if da != 2 {
		Z = da
		aa = aa + 16
		goto bw
	}
	goto q
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	db = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	ir = m.G16
	is = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[183])))
	if db == ir {
		goto bC
	}
	it = m.G35
	if db != it {
		goto bD
	}
bC:
	iu = Fn8924(m, aU, dc)
	a = m.M
	o = iu
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	if o != 0 {
		goto bF
	}
	at = 0
	bu = at
	bv = at
	bw = at
	cY = 1479
	bx = at
	by = at
	goto aC
bD:
	iv = m.Env.PyObject_GetItem(m, aU, dc)
	a = m.M
	o = iv
	goto bE
bF:
	iw = m.G5
	if o != iw {
		goto bG
	}
	dd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dd + 20102
	ix = m.G4
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = m.Env.PyErr_Format(m, iy, dd+125025, b)
	a = m.M
bH:
	dl = 0
	bk = dl
	bl = dl
	bm = 1479
	goto v
aE:
	dn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dn {
		goto aF
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = do
	if do != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aF:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = F
	d = F
	e = F
a:
	dp = 0
	iH = *(*int32)(unsafe.Add(a, uint32(b)+132))
	iI = Fn8923(m, E, iH, b+136, b+124, b+128, dm)
	a = m.M
	switch iI + 1 {
	case 0:
		aJ = d
		aK = dp
		aL = e
		S = E
		aM = dp
		aN = 1479
		aO = F
		goto r
	case 1:
		goto bI
	default:
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if e == 0 {
		goto I
	}
	dq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dq {
		goto I
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dr
	if dr != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ds
	s = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if d == ds {
		goto J
	}
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dt {
		goto J
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = du
	if du != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	dv = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[184])))
	bY = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[185])))
	iK = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, iJ, bY, iK)
	a = m.M
	if au == 0 {
		goto bJ
	}
	dw = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dw {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dw + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = au
	ay = au
bL:
	er = m.Env.PyObject_IsInstance(m, g, ay)
	a = m.M
	if er == -1 {
		b8 = F
		goto K
	}
	es = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < es {
		goto aG
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = et
	if et != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aG:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eu
	if er == eu {
		goto bM
	}
	jl = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[186])))
	jm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(jm)+72))
	if ew == 0 {
		goto bN
	}
	jn = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, g, ev)
	a = m.M
	aY = jn
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aY
	if aY != 0 {
		goto bP
	}
	aq = g
	ar = 1481
	as = F
e:
	hE = 0
	aJ = s
	aK = hE
	aL = aq
	S = E
	aM = hE
	aN = ar
	aO = as
r:
	hF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hF {
		goto aH
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hG
	if hG != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aH:
	bn = aJ
	bo = aK
	bp = aL
	bq = aM
	br = aN
	bs = aO
	goto w
aI:
	E = L
	dm = 0
	goto aE
bG:
	de = *(*int32)(unsafe.Add(a, uint32(o)+4))
	iA = m.G16
	iB = m.G1
	if de == iA {
		goto bQ
	}
	df = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[187])))
	iC = m.G35
	if de != iC {
		goto bR
	}
bQ:
	iD = m.Env.PyDict_Size(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = iD
	dg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dg {
		D = o
		ab = 1
		goto f
	}
	dh = 1
	*(*int32)(unsafe.Add(a, uint32(o))) = dg + dh
	D = o
	ab = dh
f:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = D
	if D != 0 {
		E = D
		dm = ab
		goto aE
	}
	goto bH
bR:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bU
	if df == bU {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	L = m.Env.PyObject_VectorcallMethod(m, df, b+88, int32(-2147483647), int32(0))
	a = m.M
	if L != 0 {
		goto bT
	}
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bV
	bk = bV
	bl = bV
	bm = 1479
	goto v
bS:
	iG = m.Env.PyObject_GetIter(m, o)
	a = m.M
	D = iG
	ab = bU
	goto f
bT:
	di = *(*int32)(unsafe.Add(a, uint32(L)+4))
	iE = m.G13
	if di == iE {
		goto aI
	}
	iF = m.G14
	if di == iF {
		goto aI
	}
	bW = m.Env.PyObject_GetIter(m, L)
	a = m.M
	bX = 0
	dj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dj {
		D = bW
		ab = bX
		goto f
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dk
	if dk != 0 {
		D = bW
		ab = bX
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	D = bW
	ab = bX
	goto f
L:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	d = s
	e = c
	goto a
b:
	q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jD = *(*int32)(unsafe.Add(a, uint32(q)+92))
	cd = jD
bU:
	P = *(*int32)(unsafe.Add(a, uint32(cd)))
	if P == 0 {
		goto bV
	}
	jE = m.G5
	if P != jE {
		goto bW
	}
bV:
	eP = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	if eP != 0 {
		cd = eP
		goto bU
	}
	ce = 0
	H = ce
	k = ce
	p = ce
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	eS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eS {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eS + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	v = m.Env.PyObject_VectorcallMethod(m, jH, b+88, int32(-2147483646), int32(0))
	a = m.M
	eT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eT {
		goto aJ
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eU
	if eU != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aJ:
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eV
	if v == eV {
		goto g
	}
	eW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eW {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = eW + 1
bZ:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eX
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	eY = m.Env.PyObject_VectorcallMethod(m, jJ, b+88, int32(-2147483647), eX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if eZ < 1073741824 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
M:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e3
	if eY == e3 {
		goto c
	}
	jK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jL = m.G27
	if jK != jL {
		goto b1
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e4 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e4 + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	e5 = c
b3:
	jM = *(*int32)(unsafe.Add(a, uint32(b)+128))
	jN = m.Env.PyDict_SetItem(m, h, e5, jM)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if jN < 0 {
		goto b4
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e6 {
		goto aK
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e7
	if e7 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ci = *(*int32)(unsafe.Add(a, uint32(b)+128))
	e8 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < e8 {
		goto aL
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = e9
	if e9 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
aL:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fa
	if k == fa {
		goto N
	}
	fb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fb {
		goto N
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fc
	if fc != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	if H == 0 {
		goto O
	}
	fd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fd {
		goto O
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fe
	if fe != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	if p == 0 {
		d = s
		e = c
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ff {
		d = s
		e = c
		goto a
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fg
	if fg != 0 {
		d = s
		e = c
		goto a
	}
	goto L
bM:
	jp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jq = m.G47
	if jp != jq {
		goto b5
	}
	jr = m.G18
	if g == jr {
		goto aM
	}
	js = m.G17
	if g == js {
		goto aM
	}
	jt = m.G5
	if g != jt {
		goto b6
	}
aM:
	ju = m.G18
	eF = base.B2i32(g == ju)
b7:
	if eF == 0 {
		goto b8
	}
	eG = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[190])))
	eH = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741824 <= eH {
		cc = ca
		goto aN
	}
	eK = eG + 1037984
	eL = eH
	eM = ca
b9:
	*(*int32)(unsafe.Add(a, uint32(eM))) = eL + 1
	jC = *(*int32)(unsafe.Add(a, uint32(eK)))
	cc = jC
aN:
	eN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eN {
		goto aO
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eO
	if eO != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	c = cc
	goto b
bN:
	jo = m.Env.PyObject_GetAttr(m, g, ev)
	a = m.M
	aY = jo
	goto bO
K:
	aq = g
	ar = 1480
	as = b8
	goto e
bI:
	dz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dz {
		goto aP
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dA
	if dA != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aP:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dB
	iO = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[191])))
	w = Fn8752(m, iP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = w
	if w != 0 {
		goto ca
	}
	dC = 0
	bu = d
	bv = e
	bw = dB
	cY = 1497
	bx = dC
	by = dC
	goto aC
bJ:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto aQ
	}
	iL = m.G22
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = m.Env.PyErr_GivenExceptionMatches(m, dx, iM)
	a = m.M
	if iN != 0 {
		goto cb
	}
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dy
	b8 = dy
	goto K
aQ:
	bZ = Fn8768(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bZ
	if bZ != 0 {
		ay = bZ
		goto bL
	}
	b8 = F
	goto K
cb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aQ
ca:
	ac = Fn9024(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	dD = 1497
	if ac == 0 {
		bk = d
		bl = e
		bm = dD
		goto v
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iR = m.G12
	if iQ == iR {
		goto cc
	}
	N = w
	aV = -2147483647
	aW = b + 92
	av = 0
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ac
	x = Fn8758(m, N, aW, aV)
	a = m.M
	Fn8733(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	dI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dI {
		goto aR
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dJ
	if dJ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aR:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b2
	dK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dK {
		goto aS
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dL
	if dL != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if x != 0 {
		goto cd
	}
	cT = d
	cU = b2
	cV = e
	cW = dD
	cX = 0
	goto aB
cc:
	ad = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dE {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dE + 1
ce:
	dF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dF {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dF + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	b0 = 2
	b1 = b + 88
	dG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dG {
		N = ae
		aV = b0
		aW = b1
		av = ad
		goto P
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dH
	if dH != 0 {
		N = ae
		aV = b0
		aW = b1
		av = ad
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	N = ae
	aV = b0
	aW = b1
	av = ad
	goto P
cd:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		cT = d
		cU = b2
		cV = e
		cW = 1498
		cX = x
		goto aB
	}
	dM = 0
	iS = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[192])))
	iU = m.Env.PyDict_SetItem(m, u, iT, x)
	a = m.M
	if !(dM <= iU) {
		aJ = d
		aK = dM
		aL = e
		S = u
		aM = 0
		aN = 1498
		aO = x
		goto r
	}
	dN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dN {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dN + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aU
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	dO = 0
	af = m.Env.PyObject_VectorcallMethod(m, iW, b+88, int32(-2147483645), dO)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dP {
		goto aT
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dQ
	if dQ != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if af == 0 {
		bn = d
		bo = u
		bp = e
		bq = dO
		br = 1501
		bs = x
		goto w
	}
	iX = m.G5
	if af == iX {
		goto s
	}
	G = m.Env.PyDict_New(m)
	a = m.M
	if G != 0 {
		goto ch
	}
	bn = d
	bo = u
	bp = e
	bq = af
	br = 1504
	bs = x
	goto w
s:
	eq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eq {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = eq + 1
ci:
	bC = d
	bD = u
	bE = e
	bF = af
	bG = u
	bH = x
	goto bt
ch:
	dR = 0
	dS = 1504
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[194])))
	i0 = m.Env.PyDict_SetItem(m, G, iZ, af)
	a = m.M
	if i0 < dR {
		aX = dS
		goto Q
	}
	O = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O
	dT = 0
	if O == dT {
		b6 = dR
		b7 = dT
		goto aU
	}
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dU
	dV = m.Env.PyDict_Size(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dW {
		dX = dV
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dW + 1
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	dX = i1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	dY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	i2 = m.Env.PyDict_Size(m, h)
	a = m.M
	if dX == i2 {
		goto ck
	}
	el = dU
	em = dY
	en = 0
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	ji = m.G1
	jj = m.G6
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	m.Env.PyErr_SetString(m, jk, ji+48711)
	a = m.M
	b6 = el
	b7 = en
aU:
	Fn8733(m, b7)
	a = m.M
	Fn8733(m, b6)
	a = m.M
	aX = 1505
Q:
	aJ = d
	aK = u
	aL = e
	S = G
	aM = af
	aN = aX
	aO = x
	goto r
cm:
	eo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eo {
		goto s
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ep
	if ep != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto s
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	b6 = t
	b7 = ag
	goto aU
ck:
	b3 = 0
	i3 = m.Env.PyDict_Next(m, h, b+132, b+88, b+140)
	a = m.M
	if i3 == b3 {
		ec = b3
		ed = dY
		ee = b3
		goto cn
	}
	dZ = 0
	aw = dZ
	ax = dZ
co:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d0 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < d0 {
		ag = b4
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = d0 + 1
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ag = i4
cp:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	d1 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < d1 {
		t = b5
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = d1 + 1
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	t = i5
cq:
	if ax == 0 {
		goto R
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d2 {
		goto R
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = d3
	if d3 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
R:
	if aw == 0 {
		goto S
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d4 {
		goto S
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d5
	if d5 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
S:
	d6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d6 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = d6 + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	d7 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[196])))
	ah = m.Env.PyObject_VectorcallMethod(m, i7, b+88, int32(-2147483645), int32(0))
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d8 {
		goto aW
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d9
	if d9 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aW:
	if ah == 0 {
		goto aV
	}
	i8 = m.Env.PyDict_SetItem(m, O, ag, ah)
	a = m.M
	if i8 != 0 {
		goto aV
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ea {
		goto aX
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eb
	if eb != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aX:
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ja = m.Env.PyDict_Size(m, h)
	a = m.M
	if i9 != ja {
		goto cs
	}
	jb = m.Env.PyDict_Next(m, h, b+132, b+88, b+140)
	a = m.M
	if jb != 0 {
		aw = t
		ax = ag
		goto co
	}
	ec = t
	ed = 0
	ee = ag
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	ef = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ef {
		goto aY
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eg
	if eg != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aY:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eh
	Fn8733(m, ee)
	a = m.M
	Fn8733(m, ec)
	a = m.M
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[197])))
	je = m.Env.PyDict_SetItem(m, G, jd, O)
	a = m.M
	if je < eh {
		aX = dS
		goto Q
	}
	ei = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ei {
		goto aZ
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ej
	if ej != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aZ:
	jf = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[198])))
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ek
	jh = m.Env.PyDict_SetItem(m, u, jg, G)
	a = m.M
	if ek <= jh {
		goto cm
	}
	aX = 1503
	goto Q
cs:
	el = t
	em = 0
	en = ag
	goto cl
bP:
	ex = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ex {
		goto a0
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ey
	if ey != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	c = aY
	goto b
b5:
	jv = m.G5
	if g != jv {
		c = g
		goto b
	}
	jw = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[199])))
	eC = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < eC {
		aZ = b9
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = eC + 1
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[199])))
	aZ = jy
ct:
	jz = m.G5
	eD = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < eD {
		c = aZ
		goto b
	}
	jA = m.G5
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(jA))) = eE
	if eE != 0 {
		c = aZ
		goto b
	}
	jB = m.G5
	m.Env.X_Py_Dealloc(m, jB)
	a = m.M
	c = aZ
	goto b
b6:
	ez = 0
	eA = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if ez <= eA {
		eF = eA
		goto b7
	}
	eB = 0
	aJ = s
	aK = ez
	aL = g
	S = E
	aM = eB
	aN = 1485
	aO = eB
	goto r
b8:
	eI = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[200])))
	eJ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < eJ {
		cc = cb
		goto aN
	}
	eK = eI + 1036736
	eL = eJ
	eM = cb
	goto b9
bW:
	eQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eQ {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = eQ + 1
cu:
	cf = *(*int32)(unsafe.Add(a, uint32(P)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < eR {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = eR + 1
cv:
	jF = m.Env.PyException_GetTraceback(m, P)
	a = m.M
	H = P
	k = cf
	p = jF
	goto bX
g:
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fl
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a1 == fl {
		goto T
	}
	fm = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fm {
		goto T
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fn
	if fn != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
T:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a2 == 0 {
		goto U
	}
	fo = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fo {
		goto U
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fp
	if fp != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
U:
	I = *(*int32)(unsafe.Add(a, uint32(q)+88))
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	if I != 0 {
		goto cw
	}
	fq = 0
	y = fq
	i = fq
V:
	ft = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[184])))
	ck = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[201])))
	jP = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, jO, ck, jP)
	a = m.M
	if az == 0 {
		goto cx
	}
	fu = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fu {
		l = az
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = fu + 1
	l = az
a1:
	if i == l {
		a4 = 1
		goto W
	}
	jT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+84))
	if -1 < jU {
		goto X
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if jV&64 == 0 {
		goto X
	}
	jW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(jW)+84))
	if -1 < fw {
		goto a2
	}
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if jX&64 == 0 {
		goto a2
	}
	fx = 1
	if i == l {
		aA = fx
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if cm == 0 {
		goto cy
	}
	fy = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	if 1 <= fy {
		goto cz
	}
	fC = 0
cA:
	a4 = fC
W:
	fK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fK {
		goto a3
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fL
	if fL != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a3:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fM
	if I == fM {
		goto a4
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if j6 == y {
		goto a4
	}
	j7 = m.Env.PyException_SetTraceback(m, I, y)
	a = m.M
a4:
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+88))
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = I
	if a5 == 0 {
		goto Y
	}
	fN = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fN {
		goto Y
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fO
	if fO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
Y:
	if i == 0 {
		goto Z
	}
	fP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fP {
		goto Z
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fQ
	if fQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	if y == 0 {
		goto aa
	}
	fR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fR {
		goto aa
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fS
	if fS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aa:
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fT
	if a4 == fT {
		goto cB
	}
	fU = m.G1
	Fn8765(m, fU+80018, 1491, fU+3787)
	a = m.M
	Fn8918(m, q, b+124, b+120, b+128)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fV = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fV {
		goto a5
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = fW
	if fW != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(b)+120))
	fX = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fX {
		goto a6
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = fY
	if fY != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
a6:
	fZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fZ
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a6 == fZ {
		goto ab
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < f0 {
		goto ab
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = f1
	if f1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ab:
	f2 = *(*int32)(unsafe.Add(a, uint32(q)+92))
	a7 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = H
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = f3
	if a7 == f3 {
		goto ac
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < f4 {
		goto ac
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = f5
	if f5 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ac:
	if k == 0 {
		goto ad
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < f6 {
		goto ad
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = f7
	if f7 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ad:
	if p == 0 {
		d = s
		e = c
		goto a
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f8 {
		d = s
		e = c
		goto a
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f9
	if f9 != 0 {
		d = s
		e = c
		goto a
	}
	goto L
b0:
	cg = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cg
	if cg == 0 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	e1 = cg
cD:
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e2
	if e2 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto M
cC:
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e0 {
		goto M
	}
	e1 = e0
	goto cD
c:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a0 == 0 {
		goto g
	}
	fj = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fj {
		goto g
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fk
	if fk != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	goto g
b1:
	ch = m.Env.PyObject_Str(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ch
	if ch == 0 {
		goto c
	}
	e5 = ch
	goto b3
b4:
	if Q == 0 {
		goto c
	}
	fh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fh {
		goto c
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fi
	if fi != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto c
cw:
	ai = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ai
	fr = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fr {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = fr + 1
cE:
	aj = *(*int32)(unsafe.Add(a, uint32(I)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aj
	if aj == 0 {
		y = 0
		i = ai
		goto V
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fs {
		y = aj
		i = ai
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = fs + 1
	y = aj
	i = ai
	goto V
t:
	hx = *(*int32)(unsafe.Add(a, uint32(q)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = H
	if bj == 0 {
		goto ae
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hy {
		goto ae
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hz
	if hz != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ae:
	if k == 0 {
		goto af
	}
	hA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hA {
		goto af
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hB
	if hB != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
af:
	aI = 0
	if p == aI {
		aq = c
		ar = R
		as = aI
		goto e
	}
	hC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hC {
		aq = c
		ar = R
		as = aI
		goto e
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hD
	if hD != 0 {
		aq = c
		ar = R
		as = aI
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	aq = c
	ar = R
	as = aI
	goto e
ag:
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	R = cS
	goto t
cx:
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto a7
	}
	jQ = m.G22
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = m.Env.PyErr_GivenExceptionMatches(m, fv, jR)
	a = m.M
	if jS != 0 {
		goto cF
	}
	cR = b + 116
	cS = 1492
	goto ag
a7:
	cl = Fn8768(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cl
	if cl != 0 {
		l = cl
		goto a1
	}
	R = 1492
	goto t
cF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a7
X:
	j5 = m.Env.PyErr_GivenExceptionMatches(m, i, l)
	a = m.M
	a4 = j5
	goto W
a2:
	if fw&67108864 == 0 {
		goto X
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 1 <= cq {
		goto cG
	}
	cw = 0
a8:
	a4 = cw
	goto W
h:
	fC = aA
	goto cA
cy:
	cp = i
cH:
	if cp == 0 {
		goto cI
	}
	fB = *(*int32)(unsafe.Add(a, uint32(cp)+128))
	if fB != l {
		cp = fB
		goto cH
	}
	aA = fx
	goto h
cz:
	cn = cm + 16
	co = fy + -1
cJ:
	fz = *(*int32)(unsafe.Add(a, uint32(cn)))
	fA = base.B2i32(fz == l)
	if fz == l {
		aA = fA
		goto h
	}
	if co != 0 {
		cn = cn + 4
		co = co + -1
		goto cJ
	}
	aA = fA
	goto h
cI:
	jY = m.G24
	aA = base.B2i32(l == jY)
	goto h
cG:
	cr = l + 16
	fD = cq
cK:
	jZ = *(*int32)(unsafe.Add(a, uint32(cr)))
	if i == jZ {
		goto cL
	}
	fE = fD + -1
	if fE != 0 {
		cr = cr + 4
		fD = fE
		goto cK
	}
	cs = 0
cM:
	ak = *(*int32)(unsafe.Add(a, uint32(l+16+cs<<2)))
	j0 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+84))
	if -1 < j1 {
		goto i
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+87)))
	if j2&64 == 0 {
		goto i
	}
	a3 = 1
	if i == ak {
		aB = a3
		goto j
	}
	ct = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if ct == 0 {
		goto cN
	}
	fF = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	if fF < 1 {
		goto i
	}
	cu = ct + 16
	fG = fF
cO:
	j3 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if j3 == ak {
		aB = a3
		goto j
	}
	fH = fG + -1
	if fH == 0 {
		goto i
	}
	cu = cu + 4
	fG = fH
	goto cO
cL:
	cw = 1
	goto a8
j:
	cw = aB
	goto a8
cP:
	aB = 0
	goto j
i:
	fJ = cs + 1
	if fJ != cq {
		cs = fJ
		goto cM
	}
	goto cP
cN:
	cv = i
cQ:
	if cv == 0 {
		goto cR
	}
	fI = *(*int32)(unsafe.Add(a, uint32(cv)+128))
	if fI != ak {
		cv = fI
		goto cQ
	}
	aB = a3
	goto j
cR:
	j4 = m.G24
	if ak == j4 {
		aB = a3
		goto j
	}
	goto i
cB:
	J = *(*int32)(unsafe.Add(a, uint32(q)+88))
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = ga
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ga
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	if J != 0 {
		goto cS
	}
	gb = 0
	z = gb
	j = gb
ah:
	ge = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[184])))
	cz = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[202])))
	j9 = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, j8, cz, j9)
	a = m.M
	if aC == 0 {
		goto cT
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gf {
		n = aC
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = gf + 1
	n = aC
a9:
	if j == n {
		a9 = 1
		goto ai
	}
	kd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+84))
	if -1 < ke {
		goto aj
	}
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if kf&64 == 0 {
		goto aj
	}
	kg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(kg)+84))
	if -1 < gh {
		goto ba
	}
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if kh&64 == 0 {
		goto ba
	}
	gi = 1
	if j == n {
		aD = gi
		goto k
	}
	cB = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if cB == 0 {
		goto cU
	}
	gj = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	if 1 <= gj {
		goto cV
	}
	gn = 0
cW:
	a9 = gn
ai:
	gw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gw {
		goto bb
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gx
	if gx != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bb:
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gy
	if J == gy {
		goto bc
	}
	kq = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if kq == z {
		goto bc
	}
	kr = m.Env.PyException_SetTraceback(m, J, z)
	a = m.M
bc:
	ba = *(*int32)(unsafe.Add(a, uint32(q)+88))
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = J
	if ba == 0 {
		goto ak
	}
	gz = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gz {
		goto ak
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gA
	if gA != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ak:
	if j == 0 {
		goto al
	}
	gB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gB {
		goto al
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gC
	if gC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
al:
	if z == 0 {
		goto am
	}
	gD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gD {
		goto am
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gE
	if gE != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
am:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cM
	if a9 != 0 {
		goto cX
	}
	R = 1491
	goto t
cS:
	al = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = al
	gc = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gc {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = gc + 1
cY:
	am = *(*int32)(unsafe.Add(a, uint32(J)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = am
	if am == 0 {
		z = 0
		j = al
		goto ah
	}
	gd = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gd {
		z = am
		j = al
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = gd + 1
	z = am
	j = al
	goto ah
cT:
	gg = m.Env.PyErr_Occurred(m)
	a = m.M
	if gg == 0 {
		goto bd
	}
	ka = m.G22
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = m.Env.PyErr_GivenExceptionMatches(m, gg, kb)
	a = m.M
	if kc != 0 {
		goto cZ
	}
	cR = b + 116
	cS = 1494
	goto ag
bd:
	cA = Fn8768(m, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cA
	if cA != 0 {
		n = cA
		goto a9
	}
	R = 1494
	goto t
cZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bd
aj:
	kp = m.Env.PyErr_GivenExceptionMatches(m, j, n)
	a = m.M
	a9 = kp
	goto ai
ba:
	if gh&67108864 == 0 {
		goto aj
	}
	cF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 1 <= cF {
		goto c0
	}
	cL = 0
be:
	a9 = cL
	goto ai
k:
	gn = aD
	goto cW
cU:
	cE = j
c1:
	if cE == 0 {
		goto c2
	}
	gm = *(*int32)(unsafe.Add(a, uint32(cE)+128))
	if gm != n {
		cE = gm
		goto c1
	}
	aD = gi
	goto k
cV:
	cC = cB + 16
	cD = gj + -1
c3:
	gk = *(*int32)(unsafe.Add(a, uint32(cC)))
	gl = base.B2i32(gk == n)
	if gk == n {
		aD = gl
		goto k
	}
	if cD != 0 {
		cC = cC + 4
		cD = cD + -1
		goto c3
	}
	aD = gl
	goto k
c2:
	ki = m.G24
	aD = base.B2i32(n == ki)
	goto k
c0:
	cG = n + 16
	gp = cF
c4:
	kj = *(*int32)(unsafe.Add(a, uint32(cG)))
	if j == kj {
		goto c5
	}
	gq = gp + -1
	if gq != 0 {
		cG = cG + 4
		gp = gq
		goto c4
	}
	cH = 0
c6:
	an = *(*int32)(unsafe.Add(a, uint32(n+16+cH<<2)))
	kk = *(*int32)(unsafe.Add(a, uint32(an)+4))
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+84))
	if -1 < kl {
		goto l
	}
	km = int32(*(*uint8)(unsafe.Add(a, uint32(an)+87)))
	if km&64 == 0 {
		goto l
	}
	a8 = 1
	if j == an {
		aE = a8
		goto m
	}
	cI = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if cI == 0 {
		goto c7
	}
	gr = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	if gr < 1 {
		goto l
	}
	cJ = cI + 16
	gs = gr
c8:
	kn = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if kn == an {
		aE = a8
		goto m
	}
	gt = gs + -1
	if gt == 0 {
		goto l
	}
	cJ = cJ + 4
	gs = gt
	goto c8
c5:
	cL = 1
	goto be
m:
	cL = aE
	goto be
c9:
	aE = 0
	goto m
l:
	gv = cH + 1
	if gv != cF {
		cH = gv
		goto c6
	}
	goto c9
c7:
	cK = j
da:
	if cK == 0 {
		goto db
	}
	gu = *(*int32)(unsafe.Add(a, uint32(cK)+128))
	if gu != an {
		cK = gu
		goto da
	}
	aE = a8
	goto m
db:
	ko = m.G24
	if an == ko {
		aE = a8
		goto m
	}
	goto l
cX:
	gF = m.G1
	Fn8765(m, gF+80018, 1491, gF+3787)
	a = m.M
	Fn8918(m, q, b+124, b+120, b+128)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+120))
	gG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gG {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = gG + 1
dc:
	gH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gH {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gH + 1
dd:
	ks = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[203])))
	kt = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(kt)+72))
	if gJ == 0 {
		goto de
	}
	ku = m.T0[gJ].(func(*base.Module, int32, int32) int32)(m, r, gI)
	a = m.M
	ao = ku
df:
	if ao == 0 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	gK = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = kw
	kx = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	bb = m.Env.PyObject_VectorcallMethod(m, kx, b+88, int32(-2147483645), int32(0))
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gL {
		goto bf
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gM
	if gM != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bf:
	gN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gN {
		goto bg
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gO
	if gO != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bg:
	if bb != 0 {
		goto dh
	}
	ky = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	K = ky
an:
	ha = *(*int32)(unsafe.Add(a, uint32(K)+92))
	A = *(*int32)(unsafe.Add(a, uint32(ha)))
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(ha))) = cO
	if A == cO {
		goto di
	}
	kz = m.G5
	if A != kz {
		goto dj
	}
di:
	if A == 0 {
		goto ao
	}
	hb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hb {
		goto ao
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hc
	if hc != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ao:
	hf = 0
	aG = hf
	hg = cO
	aH = hf
dk:
	Fn8918(m, K, b+112, b+108, b+104)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hh {
		goto bh
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hi
	if hi != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bh:
	hj = *(*int32)(unsafe.Add(a, uint32(K)+92))
	bf = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hg
	if bf == 0 {
		goto ap
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hk {
		goto ap
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hl
	if hl != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ap:
	if aG == 0 {
		goto aq
	}
	hm = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hm {
		goto aq
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hn
	if hn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aq:
	if aH == 0 {
		goto ar
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ho {
		goto ar
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hp
	if hp != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ar:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bh == 0 {
		goto bi
	}
	kA = *(*int32)(unsafe.Add(a, uint32(bh)+20))
	if kA == ap {
		goto bi
	}
	kB = m.Env.PyException_SetTraceback(m, bh, ap)
	a = m.M
bi:
	bi = *(*int32)(unsafe.Add(a, uint32(K)+88))
	*(*int32)(unsafe.Add(a, uint32(K)+88)) = bh
	if bi == 0 {
		goto as
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hq {
		goto as
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hr
	if hr != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
as:
	if bg == 0 {
		goto at
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hs {
		goto at
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ht
	if ht != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
at:
	if ap == 0 {
		goto au
	}
	hu = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hu {
		goto au
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hv
	if hv != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
au:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hw
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hw
	cR = b + 104
	cS = 1495
	goto ag
de:
	kv = m.Env.PyObject_GetAttr(m, r, gI)
	a = m.M
	ao = kv
	goto df
dg:
	cN = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	g8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < g8 {
		K = cN
		goto an
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = g9
	if g9 != 0 {
		K = cN
		goto an
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = cN
	goto an
dh:
	gP = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gP {
		goto bj
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gQ
	if gQ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	gR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gR {
		goto bk
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gS
	if gS != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bk:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bc == 0 {
		goto av
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gT {
		goto av
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gU
	if gU != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	gV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gV {
		goto bl
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gW
	if gW != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bl:
	gX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gX
	bd = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bd == gX {
		goto aw
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gY {
		goto aw
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gZ
	if gZ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aw:
	g0 = *(*int32)(unsafe.Add(a, uint32(q)+92))
	be = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = H
	g1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g1
	if be == g1 {
		goto ax
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < g2 {
		goto ax
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = g3
	if g3 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ax:
	if k == 0 {
		goto ay
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < g4 {
		goto ay
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = g5
	if g5 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ay:
	if p == 0 {
		d = s
		e = c
		goto a
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < g6 {
		d = s
		e = c
		goto a
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = g7
	if g7 != 0 {
		d = s
		e = c
		goto a
	}
	goto L
dj:
	cP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < hd {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = hd + 1
dl:
	aF = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if aF != 0 {
		goto dm
	}
	cQ = 0
bm:
	aG = cP
	hg = A
	aH = cQ
	goto dk
dm:
	he = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < he {
		cQ = aF
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = he + 1
	cQ = aF
	goto bm
}
func Fn9077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hw, b, c0, hx, bg, c1, b0, c2, b1, c3, hy, hz, b2, c4, b3, c5 int32
	var bh, hA, hB, hC, hD, hE, c6, b4, b5, c7, hF, c8, c9, b6, aq, ar int32
	var hG, hH, hI, hJ, da, o, D, S, bi, hK, hL, hM, hN, as, db, bj int32
	var bk, dc, hO, hP, dd, aI, aJ, hQ, E, bl, hR, de, df, dg, b7, dh int32
	var di, dj, hS, b8, b9, ca, dk, dl, c, d, dm, dn, hT, do, hU, dp int32
	var hV, hW, F, hX, dq, hY, dr, hZ, h0, e, ds, dt, h1, du, h2, dv int32
	var h3, h4, p, h5, aK, h6, h7, cb, h8, h9, ia, dw, G, ib, ic, id int32
	var ie, ig, cc, dx, dy, dz, ih, aL, dA, dB, bm, dC, ii, ij, dD, dE int32
	var ik, il, dF, dG, im, cd, in, aM, dH, dI, io, ip, iq, dJ, g, dK int32
	var T, dL, ir, dM, is, it, iu, iv, dN, iw, ix, dO, iy, dP, dQ, dR int32
	var dS, Z, dT, dU, iz, iA, ce, cf, dV, dW, iB, bn, bo, aN, cg, ch int32
	var bp, bq, br, bs, ci, dX, dY, at, au, av, aw, H, dZ, d0, d1, bt int32
	var bu, bv, t, u, iC, f, d2, d3, d4, U, d5, d6, cj, d7, bw, iD int32
	var aO, iE, iF, ck, iG, iH, iI, iJ, d8, d9, ea, eb, ec, ed, iK, iL int32
	var cl, cm, ee, ef, eg, eh, ax, aP, ei, ej, iM, iN, iO, iP, ek, el int32
	var cn, em, en, eo, ep, eq, er, es, et, I, iQ, iR, iS, iT, iU, co int32
	var eu, ev, ew, iV, iW, aQ, iX, iY, cp, iZ, i0, i1, J, i2, i3, i4 int32
	var i5, i6, cq, ex, ey, i7, aR, ez, eA, eB, i8, i9, cr, cs, bx, eC int32
	var eD, eE, aS, eF, eG, aT, ct, eH, K, aU, ja, cu, aa, jb, eI, cv int32
	var eJ, cw, eK, jc, cx, L, N, eL, eM, jd, je, aV, aW, eN, eO, cy int32
	var cz, eP, eQ, by, V, ab, bz, jf, jg, eR, eS, eT, eU, cA, O, jh int32
	var ji, jj, jk, eV, eW, eX, eY, eZ, e0, e1, jl, cB, jm, aX, e2, e3 int32
	var jn, jo, jp, e4, cC, cD, e5, jq, e6, jr, js, aY, aZ, e7, e8, cE int32
	var cF, e9, fa, v, q, bA, bB, jt, ju, a0, fb, jv, fc, fd, cG, fe int32
	var ff, cH, fg, fh, fi, fj, cI, fk, r, fl, jw, fm, jx, fn, jy, jz int32
	var ac, fo, jA, W, fp, jB, jC, ay, fq, fr, fs, ft, fu, fv, fw, fx int32
	var fy, cJ, fz, bC, fA, fB, fC, fD, fE, cK, cL, fF, fG, w, x, y int32
	var bD, fH, fI, fJ, fK, B, C, z, fL, bE, fM, fN, fO, bF, fP, fQ int32
	var fR, fS, fT, bG, fU, fV, fW, fX, fY, fZ, jD, ad, X, jE, f0, jF int32
	var jG, jH, jI, jJ, cM, f1, cN, f2, jK, f3, cO, f4, jL, jM, cP, f5 int32
	var az, f6, f7, jN, cQ, jO, a1, f8, f9, jP, jQ, jR, ga, cR, ae, jS int32
	var gb, jT, gc, jU, jV, A, gd, ge, cS, jW, gf, jX, jY, jZ, j0, j1 int32
	var j2, j3, j4, j5, j6, j7, a2, a3, j8, j9, a4, gg, gh, gi, ka, kb int32
	var a5, a6, gj, gk, cT, cU, gl, gm, Y, af, bH, bI, a7, gn, gp, gq int32
	var gr, gs, gt, a8, gu, gv, gw, s, a9, bJ, gx, gy, bK, gz, gA, gB int32
	var P, bL, kc, gC, gD, cV, gE, ba, gF, cW, gG, bb, gH, bc, gI, gJ int32
	var gK, bM, gL, gM, gN, gO, gP, gQ, aA, bN, bO, kd, ke, bP, gR, gS int32
	var gT, gU, gV, gW, cX, aB, gX, bQ, gY, gZ, g0, g1, cY, g2, g3, aC int32
	var aD, aE, aF, aG, h, i, j, k, l, n, bR, g4, g5, g6, g7, Q int32
	var ag, ah, ai, aH, bS, g8, g9, ha, hb, bT, hc, hd, bU, he, hf, hg int32
	var cZ, aj, ak, al, am, hh, hi, an, R, ao, ap, hj, hk, hl, hm, bV int32
	var hn, ho, bW, hp, hq, bd, bX, kf, kg, kh, bY, hr, hs, bZ, ht, hu int32
	var hv, be, bf int32
	var ki int64
	_, _, _, _ = hC, iu, ke, kh
	hw = m.G0
	b = hw - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	c0 = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hx
	ki = *(*int64)(unsafe.Add(a, uint32(c0)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ki
	if l3 == 0 {
		goto ao
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bg < 0 {
		goto i
	}
	if bg == 0 {
		goto ao
	}
	c1 = l1 + l2<<2
	switch l2 {
	case 0:
		goto bg
	case 1:
		goto ap
	case 2:
		goto bh
	default:
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bh + 9898
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bh + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bh + 27635
	hA = m.G15
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_Format(m, hB, bh+124861, b+16)
	a = m.M
j:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bZ == 0 {
		goto w
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ht {
		goto w
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hu
	if hu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
w:
	hv = m.G1
	Fn8765(m, hv+9858, 2540, hv+3787)
	a = m.M
	be = b
	bf = 0
k:
	m.G0 = be + 128
	return bf
i:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bY == 0 {
		goto j
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hr {
		goto j
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hs
	if hs != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bX + 9898
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bX + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bX + 27635
	kf = m.G15
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = m.Env.PyErr_Format(m, kg, bX+124861, b+48)
	a = m.M
	goto i
bj:
	bd = aq + 2
	goto e
bk:
	bd = aq + 3
	goto e
l:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	bi = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[210])))
	hN = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[211])))
	as = Fn8750(m, hM, b+80, 2, hN, 1)
	a = m.M
	if as != 0 {
		goto bl
	}
	db = 0
	at = db
	au = S
	av = db
	aw = 2551
f:
	aC = 0
	aD = at
	aE = au
	aF = av
	aG = aw
g:
	h = 0
	i = aC
	j = aD
	k = aE
	l = aF
	n = aG
a:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bR == 0 {
		goto x
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < g4 {
		goto x
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = g5
	if g5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
x:
	if i == 0 {
		Q = h
		ag = j
		ah = k
		ai = l
		aH = n
		goto h
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < g6 {
		Q = h
		ag = j
		ah = k
		ai = l
		aH = n
		goto h
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = g7
	if g7 != 0 {
		Q = h
		ag = j
		ah = k
		ai = l
		aH = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	Q = h
	ag = j
	ah = k
	ai = l
	aH = n
h:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bS == 0 {
		goto y
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < g8 {
		goto y
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = g9
	if g9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
y:
	if Q == 0 {
		goto z
	}
	ha = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ha {
		goto z
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hb
	if hb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bT == 0 {
		goto A
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hc {
		goto A
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hd
	if hd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
A:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bU == 0 {
		goto B
	}
	he = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < he {
		goto B
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hf
	if hf != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
B:
	hg = m.G1
	Fn8765(m, hg+9858, aH, hg+3787)
	a = m.M
	cZ = 0
	if ah == cZ {
		an = ag
		R = b
		ao = cZ
		ap = ai
		goto C
	}
	aj = ag
	ak = cZ
	al = ah
	am = ai
m:
	hh = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hh {
		an = aj
		R = b
		ao = ak
		ap = am
		goto C
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hi
	if hi != 0 {
		an = aj
		R = b
		ao = ak
		ap = am
		goto C
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	an = aj
	R = b
	ao = ak
	ap = am
C:
	if ap == 0 {
		goto D
	}
	hj = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hj {
		goto D
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hk
	if hk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
D:
	if an == 0 {
		goto E
	}
	hl = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hl {
		goto E
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hm
	if hm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
E:
	bV = *(*int32)(unsafe.Add(a, uint32(R)+72))
	if bV == 0 {
		goto F
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hn {
		goto F
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = ho
	if ho != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
F:
	bW = *(*int32)(unsafe.Add(a, uint32(R)+76))
	if bW == 0 {
		be = R
		bf = ao
		goto k
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hp {
		be = R
		bf = ao
		goto k
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hq
	if hq != 0 {
		be = R
		bf = ao
		goto k
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	be = R
	bf = ao
	goto k
aq:
	c6 = (2 - l2) & 3
	if c6 == 0 {
		b6 = l2
		goto bm
	}
	b4 = l2
	b5 = b + 72 + l2<<2
	c7 = c6
bn:
	hF = *(*int32)(unsafe.Add(a, uint32(b5)))
	if hF == 0 {
		bd = b4
		goto e
	}
	c8 = b4 + 1
	c9 = c7 + -1
	if c9 != 0 {
		b4 = c8
		b5 = b5 + 4
		c7 = c9
		goto bn
	}
	b6 = c8
bm:
	if uint32(l2+1) < 3 {
		goto l
	}
	aq = b6
	ar = b + 72 + b6<<2
bo:
	hG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if hG == 0 {
		bd = aq
		goto e
	}
	hH = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	if hH != 0 {
		goto bp
	}
	bd = aq + 1
	goto e
bg:
	hD = m.G1
	hE = Fn8903(m, l3, c1, b+80, b+72, l2, bg, hD+9898)
	a = m.M
	if hE < 0 {
		goto i
	}
	goto aq
ao:
	if l2 != 2 {
		goto bi
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c4 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < c4 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = c4 + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < c5 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = c5 + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b3
	goto l
ap:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < c3 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = c3 + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
	hy = m.G1
	hz = Fn8903(m, l3, c1, b+80, b+72, l2, bg, hy+9898)
	a = m.M
	if hz < 0 {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto aq
bh:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < c2 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = c2 + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b0
	goto ap
bp:
	hI = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	if hI == 0 {
		goto bj
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	if hJ == 0 {
		goto bk
	}
	da = aq + 4
	if da != 2 {
		aq = da
		ar = ar + 16
		goto bo
	}
	goto l
ar:
	h = bm
	i = 0
	j = e
	k = c
	l = d
	n = 2557
	goto a
G:
	aU = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ja = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	cu = ja
bu:
	aa = *(*int32)(unsafe.Add(a, uint32(cu)))
	if aa == 0 {
		goto bv
	}
	jb = m.G5
	if aa != jb {
		goto bw
	}
bv:
	eI = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	if eI != 0 {
		cu = eI
		goto bu
	}
	cv = 0
	cx = cv
	L = cv
	N = cv
bx:
	eL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eL {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eL + 1
by:
	eM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eM {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eM + 1
bz:
	jd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	je = m.G12
	if jd == je {
		goto bA
	}
	by = -2147483647
	V = 0
	ab = d
	bz = bj
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	jf = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jf
	jg = Fn8758(m, ab, bz, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jg
	if V == 0 {
		goto I
	}
	eR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eR {
		goto I
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eS
	if eS != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
I:
	eT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eT {
		goto as
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eU
	if eU != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
as:
	cA = 2564
	O = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if O != 0 {
		goto bB
	}
	B = c
	C = 0
	z = cA
d:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fL
	bE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bE == fL {
		goto J
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fM {
		goto J
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = fN
	if fN != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
J:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fO
	bF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bF == fO {
		goto K
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < fP {
		goto K
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = fQ
	if fQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
K:
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fR
	if C == fR {
		goto L
	}
	fS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fS {
		goto L
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fT
	if fT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bG == 0 {
		goto M
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fU {
		goto M
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = fV
	if fV != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
M:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fW
	if B == fW {
		goto N
	}
	fX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fX {
		goto N
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fY
	if fY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	fZ = *(*int32)(unsafe.Add(a, uint32(aU)+88))
	jD = m.G22
	if fZ == 0 {
		aB = z
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(fZ)+4))
	X = *(*int32)(unsafe.Add(a, uint32(jD)))
	if ad == X {
		goto O
	}
	jE = *(*int32)(unsafe.Add(a, uint32(X)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(jE)+84))
	if f0&67108864 == 0 {
		goto bC
	}
	jF = Fn8942(m, ad, X)
	a = m.M
	cP = jF
at:
	if cP == 0 {
		aB = z
		goto n
	}
O:
	f5 = m.G1
	Fn8765(m, f5+9858, z, f5+3787)
	a = m.M
	Fn8918(m, aU, b+120, b+116, b+112)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(b)+116))
	f6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < f6 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = f6 + 1
bD:
	f7 = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[184])))
	cQ = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[212])))
	jO = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, jN, cQ, jO)
	a = m.M
	if a1 == 0 {
		goto bE
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < f8 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = f8 + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a1
	ae = a1
bG:
	jS = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[213])))
	jT = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(jT)+72))
	if gc == 0 {
		goto bH
	}
	jU = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, ae, gb)
	a = m.M
	A = jU
bI:
	if A != 0 {
		goto bJ
	}
	s = 0
b:
	a9 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bJ
	if s == bJ {
		goto P
	}
	gx = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gx {
		goto P
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gy
	if gy != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bK == 0 {
		goto Q
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gz {
		goto Q
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gA
	if gA != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
Q:
	gB = *(*int32)(unsafe.Add(a, uint32(a9)+92))
	P = *(*int32)(unsafe.Add(a, uint32(gB)))
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(gB))) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bL
	if P == bL {
		goto bK
	}
	kc = m.G5
	if P != kc {
		goto bL
	}
bK:
	if P == 0 {
		goto R
	}
	gC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gC {
		goto R
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gD
	if gD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
R:
	gG = 0
	bb = gG
	gH = bL
	bc = gG
bM:
	Fn8918(m, a9, b+104, b+100, b+96)
	a = m.M
	gI = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gI {
		goto au
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gJ
	if gJ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
au:
	gK = *(*int32)(unsafe.Add(a, uint32(a9)+92))
	bM = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gH
	if bM == 0 {
		goto S
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gL {
		goto S
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gM
	if gM != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
S:
	if bc == 0 {
		goto T
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gN {
		goto T
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gO
	if gO != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
T:
	if bb == 0 {
		goto U
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gP {
		goto U
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gQ
	if gQ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
U:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bO == 0 {
		goto av
	}
	kd = *(*int32)(unsafe.Add(a, uint32(bO)+20))
	if kd == aA {
		goto av
	}
	ke = m.Env.PyException_SetTraceback(m, bO, aA)
	a = m.M
av:
	bP = *(*int32)(unsafe.Add(a, uint32(a9)+88))
	*(*int32)(unsafe.Add(a, uint32(a9)+88)) = bO
	if bP == 0 {
		goto V
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gR {
		goto V
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gS
	if gS != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
V:
	if bN == 0 {
		goto W
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gT {
		goto W
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = gU
	if gU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
W:
	if aA == 0 {
		goto X
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gV {
		goto X
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gW
	if gW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
X:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cX
	aB = 2568
n:
	gX = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	bQ = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = cx
	if bQ == 0 {
		goto Y
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gY {
		goto Y
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gZ
	if gZ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
Y:
	if L == 0 {
		goto Z
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < g0 {
		goto Z
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = g1
	if g1 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Z:
	cY = 0
	if N == cY {
		goto aa
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < g2 {
		goto aa
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = g3
	if g3 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	aC = cY
	aD = K
	aE = c
	aF = d
	aG = aB
	goto g
aw:
	d1 = 0
	bt = d1
	bu = b + 112
	bv = d1
ab:
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	t = bv
	u = bt
ax:
	iC = Fn8923(m, H, dZ, b+124, b+112, b+108, d0)
	a = m.M
	switch iC + 1 {
	case 0:
		cr = t
		cs = u
		goto ay
	case 1:
		goto bN
	default:
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		goto ac
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d2 {
		goto ac
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d3
	if d3 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ac:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d4
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == d4 {
		goto ad
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d5 {
		goto ad
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d6
	if d6 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ad:
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cj {
		bw = cj
		goto bO
	}
	d7 = cj + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = d7
	bw = d7
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	iD = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[214])))
	iE = m.G5
	if aO != iE {
		goto bP
	}
	iF = m.G5
	if f != iF {
		goto o
	}
	aT = bw
ae:
	ct = b + 108
	if 1073741823 < aT {
		bt = f
		bu = ct
		bv = U
		goto ab
	}
	eH = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eH
	if eH != 0 {
		bt = f
		bu = ct
		bv = U
		goto ab
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	bt = f
	bu = ct
	bv = U
	goto ab
az:
	H = Z
	dZ = 0
	d0 = dS
	goto aw
bl:
	bj = b + 84
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bk
	dc = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hP
	dd = bk
	aI = bk
	aJ = bk
bQ:
	hQ = *(*int32)(unsafe.Add(a, uint32(b+80+dd<<2)))
	E = Fn8751(m, as, hQ)
	a = m.M
	if E == 0 {
		goto bR
	}
	bl = *(*int32)(unsafe.Add(a, uint32(E)))
	hR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	switch hR {
	case 0:
		goto bS
	case 1:
		goto bT
	default:
		b7 = bl
		dh = aI
		di = aJ
	}
bU:
	if 1073741823 < b7 {
		goto aA
	}
	dj = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dj
	if dj != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aA:
	hS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	b8 = hS
	b9 = dh
	ca = di
bV:
	dk = 1
	dl = b8 + dk
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dl
	if b8 < dk {
		dd = dl
		aI = b9
		aJ = ca
		goto bQ
	}
	c = b9
	d = ca
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dm {
		goto aB
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dn
	if dn != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aB:
	hT = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[215])))
	hU = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if dp == 0 {
		goto bX
	}
	hV = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, D, do)
	a = m.M
	F = hV
bY:
	if F != 0 {
		goto bZ
	}
	at = 0
	au = c
	av = d
	aw = 2553
	goto f
aC:
	ci = 0
	dX = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dX {
		at = ci
		au = bq
		av = br
		aw = bs
		goto f
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = dY
	if dY != 0 {
		at = ci
		au = bq
		av = br
		aw = bs
		goto f
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	at = ci
	au = bq
	av = br
	aw = bs
	goto f
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 2
	c = aI
	d = E
	goto bW
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bp = as
	bq = aI
	br = aJ
	bs = 2551
	goto aC
aD:
	dg = bl + 1
	*(*int32)(unsafe.Add(a, uint32(E))) = dg
	b7 = dg
	dh = de
	di = df
	goto bU
bT:
	if 1073741824 <= bl {
		goto b0
	}
	de = aI
	df = E
	goto aD
bS:
	if bl < 1073741824 {
		de = E
		df = aJ
		goto aD
	}
	b8 = 0
	b9 = E
	ca = aJ
	goto bV
bX:
	hW = m.Env.PyObject_GetAttr(m, D, do)
	a = m.M
	F = hW
	goto bY
bZ:
	hX = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[216])))
	hY = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(hY)+72))
	if dr == 0 {
		goto b1
	}
	hZ = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, F, dq)
	a = m.M
	e = hZ
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	if e != 0 {
		goto b3
	}
	bp = F
	bq = c
	br = d
	bs = 2553
	goto aC
b1:
	h0 = m.Env.PyObject_GetAttr(m, F, dq)
	a = m.M
	e = h0
	goto b2
b3:
	ds = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ds {
		goto aE
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dt
	if dt != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aE:
	h1 = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[217])))
	h2 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(h2)+72))
	if dv == 0 {
		goto b4
	}
	h3 = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, D, du)
	a = m.M
	p = h3
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	if p != 0 {
		goto b6
	}
	Q = 0
	ag = e
	ah = c
	ai = d
	aH = 2554
	goto h
b4:
	h4 = m.Env.PyObject_GetAttr(m, D, du)
	a = m.M
	p = h4
	goto b5
b6:
	h5 = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[218])))
	h6 = m.G5
	if aK != h6 {
		goto b7
	}
	h7 = m.G5
	if p != h7 {
		goto p
	}
	aL = 1
q:
	dA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dA {
		goto aF
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dB
	if dB != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aF:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bm
	if aL != 0 {
		goto b8
	}
	K = e
	goto G
b9:
	ih = m.Env.PyUnicode_Equal(m, p, aK)
	a = m.M
	aL = base.B2i32(ih != 0)
	goto q
p:
	dw = 2554
	G = m.Env.PyObject_RichCompare(m, p, aK, int32(2))
	a = m.M
	if G == 0 {
		at = e
		au = c
		av = d
		aw = dw
		goto f
	}
	ib = m.G18
	if G == ib {
		goto aG
	}
	ic = m.G17
	if G == ic {
		goto aG
	}
	id = m.G5
	if G != id {
		goto ca
	}
aG:
	ie = m.G18
	cc = base.B2i32(G == ie)
cb:
	dx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dx {
		goto aH
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dy
	if dy != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aH:
	dz = 0
	if dz <= cc {
		aL = cc
		goto q
	}
	aC = dz
	aD = e
	aE = c
	aF = d
	aG = dw
	goto g
b7:
	cb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h8 = m.G10
	if cb == h8 {
		goto p
	}
	h9 = m.G26
	if cb != h9 {
		goto cc
	}
	if p != aK {
		goto p
	}
	aL = 1
	goto q
cc:
	ia = m.G27
	if cb != ia {
		goto p
	}
	if p != aK {
		goto b9
	}
	aL = 1
	goto q
ca:
	ig = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	cc = ig
	goto cb
b8:
	dC = 2554
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[214])))
	dD = m.Env.PySequence_Contains(m, e, ij)
	a = m.M
	if !(0 <= dD) {
		h = bm
		i = 0
		j = e
		k = c
		l = d
		n = dC
		goto a
	}
	if dD == 1 {
		goto cd
	}
	dE = 0
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[219])))
	dF = m.Env.PySequence_Contains(m, e, il)
	a = m.M
	if dF < dE {
		aC = dE
		aD = e
		aE = c
		aF = d
		aG = dC
		goto g
	}
	if dF != 1 {
		K = e
		goto G
	}
cd:
	dG = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[184])))
	cd = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[220])))
	in = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, im, cd, in)
	a = m.M
	if aM == 0 {
		goto ce
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dH {
		g = aM
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = dH + 1
	g = aM
aI:
	dK = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dK
	T = 2559
	if dK == 0 {
		h = bm
		i = g
		j = e
		k = c
		l = d
		n = T
		goto a
	}
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dL
	ir = m.G5
	if e != ir {
		goto cf
	}
	dM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dM + 20102
	is = m.G4
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = m.Env.PyErr_Format(m, it, dM+125025, b)
	a = m.M
	iv = m.G5
	h = dL
	i = g
	j = iv
	k = c
	l = d
	n = T
	goto a
ce:
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI == 0 {
		goto cg
	}
	io = m.G22
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = m.Env.PyErr_GivenExceptionMatches(m, dI, ip)
	a = m.M
	if iq == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cg:
	dJ = Fn8768(m, cd)
	a = m.M
	if dJ == 0 {
		goto ar
	}
	g = dJ
	goto aI
cf:
	dN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iw = m.G16
	ix = m.G1
	if dN == iw {
		goto ch
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[187])))
	iy = m.G35
	if dN != iy {
		goto ci
	}
ch:
	dP = m.Env.PyDict_Size(m, e)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if dQ <= 1073741823 {
		goto cj
	}
	aN = e
	cg = dP
	ch = 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aN
	if aN == 0 {
		aC = g
		aD = e
		aE = c
		aF = d
		aG = T
		goto g
	}
	H = aN
	dZ = cg
	d0 = ch
	goto aw
ci:
	if dO == 0 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	dS = 0
	Z = m.Env.PyObject_VectorcallMethod(m, dO, b+80, int32(-2147483647), dS)
	a = m.M
	if Z != 0 {
		goto cl
	}
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dT
	h = dT
	i = g
	j = e
	k = c
	l = d
	n = T
	goto a
cj:
	dR = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dQ + dR
	aN = e
	cg = dP
	ch = dR
	goto aJ
r:
	aN = bn
	cg = bo
	ch = 0
	goto aJ
ck:
	iB = m.Env.PyObject_GetIter(m, e)
	a = m.M
	bn = iB
	bo = 0
	goto r
cl:
	dU = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	iz = m.G13
	if dU == iz {
		goto az
	}
	iA = m.G14
	if dU == iA {
		goto az
	}
	ce = m.Env.PyObject_GetIter(m, Z)
	a = m.M
	cf = 0
	dV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dV {
		bn = ce
		bo = cf
		goto r
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dW
	if dW != 0 {
		bn = ce
		bo = cf
		goto r
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	bn = ce
	bo = cf
	goto r
aK:
	if aS == 0 {
		h = H
		i = g
		j = e
		k = c
		l = d
		n = T
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eF {
		h = H
		i = g
		j = e
		k = c
		l = d
		n = T
		goto a
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eG
	if eG != 0 {
		h = H
		i = g
		j = e
		k = c
		l = d
		n = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	h = H
	i = g
	j = e
	k = c
	l = d
	n = T
	goto a
aL:
	eD = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < eD {
		goto aM
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = eE
	if eE != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aM:
	aS = eC
	goto aK
ay:
	if cs == 0 {
		aS = cr
		goto aK
	}
	bx = cs
	eC = cr
	goto aL
s:
	cr = U
	cs = f
	goto ay
aN:
	if ew != 0 {
		goto cm
	}
	iV = *(*int32)(unsafe.Add(a, uint32(f)))
	aT = iV
	goto ae
o:
	I = m.Env.PyObject_RichCompare(m, f, aO, int32(3))
	a = m.M
	if I == 0 {
		goto s
	}
	iQ = m.G18
	if I == iQ {
		goto aO
	}
	iR = m.G17
	if I == iR {
		goto aO
	}
	iS = m.G5
	if I != iS {
		goto cn
	}
aO:
	iT = m.G18
	co = base.B2i32(I == iT)
co:
	eu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eu {
		goto aP
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ev
	if ev != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aP:
	if co < 0 {
		goto s
	}
	ew = co
	goto aN
bN:
	d8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d8 {
		goto aQ
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d9
	if d9 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aQ:
	if u == 0 {
		goto af
	}
	ea = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ea {
		goto af
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eb
	if eb != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	if t == 0 {
		goto ag
	}
	ec = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ec {
		goto ag
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ed
	if ed != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ag:
	iK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iL = m.G12
	if iK == iL {
		goto cp
	}
	ax = 0
	aP = g
	ei = -2147483646
	ej = bj
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax
	iM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = iM
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iO
	iP = Fn8758(m, aP, ej, ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = iP
	if ax == 0 {
		goto ah
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ek {
		goto ah
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = el
	if el != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ah:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+116))
	em = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < em {
		goto aR
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = en
	if en != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
aR:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ep {
		goto aS
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eq
	if eq != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aS:
	er = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if er != 0 {
		goto cr
	}
	Q = eo
	ag = e
	ah = c
	ai = d
	aH = 2557
	goto h
bP:
	ck = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iG = m.G10
	if ck == iG {
		goto o
	}
	iH = m.G26
	if ck != iH {
		goto cs
	}
	if f == aO {
		aT = bw
		goto ae
	}
	goto o
cs:
	iI = m.G27
	if ck != iI {
		goto o
	}
	if f == aO {
		aT = bw
		goto ae
	}
	iJ = m.Env.PyUnicode_Equal(m, f, aO)
	a = m.M
	ew = base.B2i32(iJ == 0)
	goto aN
cp:
	cl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ee {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = ee + 1
ct:
	ef = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ef {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = ef + 1
cu:
	eg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eg {
		goto aT
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eh
	if eh != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aT:
	ax = cm
	aP = cl
	ei = 3
	ej = b + 80
	goto cq
cr:
	es = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < es {
		goto aU
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = et
	if et != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	K = er
	goto G
cn:
	iU = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	co = iU
	goto co
cm:
	iW = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[219])))
	iX = m.G5
	if aQ != iX {
		goto cv
	}
	iY = m.G5
	if f != iY {
		goto t
	}
	aR = 0
u:
	ez = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ez {
		goto aV
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eA
	if eA != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aV:
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eB
	if aR == eB {
		t = U
		u = f
		goto ax
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	i9 = m.Env.PyDict_SetItem(m, i8, f, U)
	a = m.M
	if i9 == 0 {
		t = U
		u = f
		goto ax
	}
	bx = f
	eC = U
	goto aL
cw:
	i7 = m.Env.PyUnicode_Equal(m, f, aQ)
	a = m.M
	aR = base.B2i32(i7 == 0)
	goto u
t:
	J = m.Env.PyObject_RichCompare(m, f, aQ, int32(3))
	a = m.M
	if J == 0 {
		goto s
	}
	i2 = m.G18
	if J == i2 {
		goto aW
	}
	i3 = m.G17
	if J == i3 {
		goto aW
	}
	i4 = m.G5
	if J != i4 {
		goto cx
	}
aW:
	i5 = m.G18
	cq = base.B2i32(J == i5)
cy:
	ex = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ex {
		goto aX
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ey
	if ey != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aX:
	if cq < 0 {
		goto s
	}
	aR = cq
	goto u
cv:
	cp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iZ = m.G10
	if cp == iZ {
		goto t
	}
	i0 = m.G26
	if cp != i0 {
		goto cz
	}
	if f != aQ {
		goto t
	}
	aR = 0
	goto u
cz:
	i1 = m.G27
	if cp != i1 {
		goto t
	}
	if f != aQ {
		goto cw
	}
	aR = 0
	goto u
cx:
	i6 = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	cq = i6
	goto cy
bw:
	eJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eJ {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = eJ + 1
cA:
	cw = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < eK {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = eK + 1
cB:
	jc = m.Env.PyException_GetTraceback(m, aa)
	a = m.M
	cx = aa
	L = cw
	N = jc
	goto bx
bA:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eN {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = eN + 1
cC:
	eO = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eO {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = eO + 1
cD:
	cy = 2
	cz = b + 80
	eP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eP {
		by = cy
		V = aW
		ab = aV
		bz = cz
		goto H
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eQ
	if eQ != 0 {
		by = cy
		V = aW
		ab = aV
		bz = cz
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	by = cy
	V = aW
	ab = aV
	bz = cz
	goto H
bB:
	jh = m.G18
	if O == jh {
		goto aY
	}
	ji = m.G17
	if O == ji {
		goto aY
	}
	jj = m.G5
	if O != jj {
		goto cE
	}
aY:
	jk = m.G18
	eX = base.B2i32(O == jk)
cF:
	eY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eY {
		goto aZ
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eZ
	if eZ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aZ:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e0
	if eX == e0 {
		goto cG
	}
	e1 = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[184])))
	cB = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[222])))
	jm = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, jl, cB, jm)
	a = m.M
	if aX == 0 {
		goto cH
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e2 {
		cC = aX
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = e2 + 1
	cC = aX
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cC
cI:
	jr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	js = m.G12
	if jr == js {
		goto cJ
	}
	v = c
	q = 0
	bA = -2147483647
	bB = bj
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	jt = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jt
	ju = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a0
	if a0 == 0 {
		goto cK
	}
	fb = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fb {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = fb + 1
cL:
	jv = m.Env.PyObject_Vectorcall(m, v, bB, bA, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jv
	if q == 0 {
		goto aj
	}
	fc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fc {
		goto aj
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fd
	if fd != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fe = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < fe {
		goto a1
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = ff
	if ff != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	fg = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < fg {
		goto a2
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = fh
	if fh != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	fi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fi {
		goto a3
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fj
	if fj != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a3:
	cI = 2564
	fk = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if r != 0 {
		goto cM
	}
	w = fk
	x = 0
	y = cI
c:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bD == 0 {
		B = w
		C = x
		z = y
		goto d
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fH {
		B = w
		C = x
		z = y
		goto d
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = fI
	if fI != 0 {
		B = w
		C = x
		z = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	B = w
	C = x
	z = y
	goto d
a4:
	B = c
	C = 0
	z = cA
	goto d
cN:
	fJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if fJ <= 1073741823 {
		goto cO
	}
	aj = K
	ak = ay
	al = c
	am = d
	goto m
cE:
	eV = 0
	eW = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if eV <= eW {
		eX = eW
		goto cF
	}
	w = c
	x = eV
	y = 2564
	goto c
cG:
	cD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < e5 {
		e6 = cD
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = e5 + 1
	jq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e6 = jq
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e6
	goto cI
cH:
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 == 0 {
		goto cQ
	}
	jn = m.G22
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_GivenExceptionMatches(m, e3, jo)
	a = m.M
	if jp == 0 {
		goto a4
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cQ:
	e4 = Fn8768(m, cB)
	a = m.M
	if e4 == 0 {
		goto a4
	}
	cC = e4
	goto a0
cJ:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e7 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e7 + 1
cR:
	e8 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e8 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = e8 + 1
cS:
	cE = 2
	cF = b + 80
	e9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e9 {
		v = aY
		q = aZ
		bA = cE
		bB = cF
		goto ai
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fa
	if fa != 0 {
		v = aY
		q = aZ
		bA = cE
		bB = cF
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	v = aY
	q = aZ
	bA = cE
	bB = cF
	goto ai
cK:
	if q != 0 {
		goto cT
	}
	B = v
	C = 0
	z = cA
	goto d
cM:
	fl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fl {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = fl + 1
cU:
	jw = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[224])))
	jx = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(jx)+72))
	if fn == 0 {
		goto cV
	}
	jy = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, D, fm)
	a = m.M
	ac = jy
cW:
	if ac != 0 {
		goto cX
	}
	w = fk
	x = r
	y = 2565
	goto c
cV:
	jz = m.Env.PyObject_GetAttr(m, D, fm)
	a = m.M
	ac = jz
	goto cW
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	fo = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = jA
	W = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	if W == 0 {
		w = ac
		x = r
		y = cI
		goto c
	}
	fp = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fp {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = fp + 1
cY:
	jB = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[227])))
	ay = m.Env.PyObject_VectorcallMethod(m, jC, b+80, int32(-2147483646), W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ay
	fq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fq {
		goto a5
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fr
	if fr != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a5:
	fs = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fs {
		goto a6
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ft
	if ft != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a6:
	fu = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fu {
		goto a7
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fv
	if fv != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a7:
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fx {
		goto a8
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fy
	if fy != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a8:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cJ
	if ay == cJ {
		w = fw
		x = cJ
		y = cI
		goto c
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	bC = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = cx
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fA
	if bC == fA {
		goto ak
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fB {
		goto ak
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = fC
	if fC != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
ak:
	if L == 0 {
		goto al
	}
	fD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fD {
		goto al
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fE
	if fE != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
al:
	if N != 0 {
		goto cN
	}
	aj = K
	ak = ay
	al = c
	am = d
	goto m
cT:
	cK = 2564
	cL = 0
	fF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fF {
		w = v
		x = cL
		y = cK
		goto c
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fG
	if fG != 0 {
		w = v
		x = cL
		y = cK
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	w = v
	x = cL
	y = cK
	goto c
cO:
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fK
	if fK != 0 {
		aj = K
		ak = ay
		al = c
		am = d
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	aj = K
	ak = ay
	al = c
	am = d
	goto m
bC:
	jG = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+84))
	if -1 < jH {
		goto v
	}
	if -1 < f0 {
		goto v
	}
	jI = *(*int32)(unsafe.Add(a, uint32(ad)+84))
	if jI&1073741824 == 0 {
		goto v
	}
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(X)+87)))
	if jJ&64 == 0 {
		goto v
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ad)+172))
	if cM == 0 {
		goto cZ
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	if f1 < 1 {
		aB = z
		goto n
	}
	cN = cM + 16
	f2 = f1
c0:
	jK = *(*int32)(unsafe.Add(a, uint32(cN)))
	if jK == X {
		goto O
	}
	f3 = f2 + -1
	if f3 == 0 {
		aB = z
		goto n
	}
	cN = cN + 4
	f2 = f3
	goto c0
v:
	jM = m.Env.PyErr_GivenExceptionMatches(m, ad, X)
	a = m.M
	cP = jM
	goto at
cZ:
	cO = ad
c1:
	if cO == 0 {
		goto c2
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(cO)+128))
	if f4 != X {
		cO = f4
		goto c1
	}
	goto O
c2:
	jL = m.G24
	cP = base.B2i32(X == jL)
	goto at
bE:
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 == 0 {
		goto a9
	}
	jP = m.G22
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = m.Env.PyErr_GivenExceptionMatches(m, f9, jQ)
	a = m.M
	if jR != 0 {
		goto c3
	}
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ga
	s = ga
	goto b
a9:
	cR = Fn8768(m, cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cR
	if cR != 0 {
		ae = cR
		goto bG
	}
	s = 0
	goto b
c3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a9
bH:
	jV = m.Env.PyObject_GetAttr(m, ae, gb)
	a = m.M
	A = jV
	goto bI
bJ:
	gd = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gd {
		goto ba
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ge
	if ge != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ba:
	cS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jW = m.G27
	if cS != jW {
		goto c4
	}
	gf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gf {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = gf + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	a3 = o
c6:
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[228])))
	a4 = m.Env.PyUnicode_Concat(m, j9, a3)
	a = m.M
	if a4 == 0 {
		s = A
		goto b
	}
	gg = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gg {
		goto bb
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gh
	if gh != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bb:
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gi
	ka = *(*int32)(unsafe.Add(a, uint32(A)+4))
	kb = m.G12
	if ka == kb {
		goto c7
	}
	Y = gi
	af = A
	bH = -2147483647
	bI = bj
am:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y
	a7 = Fn8758(m, af, bI, bH)
	a = m.M
	if Y == 0 {
		goto an
	}
	gn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gn {
		goto an
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gp
	if gp != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
an:
	gq = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gq {
		goto bc
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gr
	if gr != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bc:
	gs = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gs {
		goto bd
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gt
	if gt != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bd:
	a8 = 0
	if a7 == a8 {
		s = a8
		goto b
	}
	gu = 0
	Fn8800(m, a7, gu, gu, az)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gv {
		s = a8
		goto b
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gw
	if gw != 0 {
		s = a8
		goto b
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	s = a8
	goto b
c4:
	jX = m.G26
	if cS != jX {
		goto c8
	}
	jY = m.G26
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+44))
	j0 = m.T0[jZ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	a2 = j0
be:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2
	if a2 == 0 {
		s = A
		goto b
	}
	a3 = a2
	goto c6
c8:
	j1 = m.G10
	if cS == j1 {
		j2 = m.G10
		j3 = *(*int32)(unsafe.Add(a, uint32(j2)+44))
		j4 = m.T0[j3].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		a2 = j4
		goto be
	}
	j5 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[229])))
	j7 = m.Env.PyObject_Format(m, o, j6)
	a = m.M
	a2 = j7
	goto be
c7:
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	gj = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gj {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = gj + 1
c9:
	gk = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gk {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = gk + 1
da:
	cT = 2
	cU = b + 80
	gl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gl {
		Y = a6
		af = a5
		bH = cT
		bI = cU
		goto am
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gm
	if gm != 0 {
		Y = a6
		af = a5
		bH = cT
		bI = cU
		goto am
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	Y = a6
	af = a5
	bH = cT
	bI = cU
	goto am
bL:
	cV = *(*int32)(unsafe.Add(a, uint32(P)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < gE {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = gE + 1
db:
	ba = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if ba != 0 {
		goto dc
	}
	cW = 0
bf:
	bb = cW
	gH = P
	bc = cV
	goto bM
dc:
	gF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gF {
		cW = ba
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = gF + 1
	cW = ba
	goto bf
aa:
	aC = cY
	aD = K
	aE = c
	aF = d
	aG = aB
	goto g
}
func Fn9479(m *base.Module, l0 int32) int32 {
	a := m.M
	var gR, b, gS, ca, gT, gU, gV, cb, cc, a8, bw, cd, ce, cf, cg, ch int32
	var ci, bx, gW, gX, gY, gZ, by, cj, bz, ck, g0, cl, bA, g1, cm, g2 int32
	var cn, co, cp, cq, cr, cs, ct, bB, v, aC, cu, cv, bC, g3, g4, ag int32
	var a9, Z, g5, g6, cw, cx, g7, cy, cz, bD, aD, g8, g9, bE, ba, bF int32
	var bG, bb, bc, bH, bI, bd, bJ, ha, hb, cA, cB, be, hc, bf, cC, cD int32
	var hd, cE, cF, bK, bg, cG, he, cH, cI, bL, bM, cJ, cK, cL, cM, cN int32
	var bN, hf, hg, hh, cO, hi, cP, aE, cQ, cR, cS, cT, hj, hk, cU, hl int32
	var hm, hn, bO, ho, cV, hp, hq, hr, bP, hs, ht, hu, hv, bQ, hw, hx int32
	var cW, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, P, hJ, hK, bh int32
	var ah, cX, cY, hL, hM, hN, cZ, c0, bR, hO, hP, bS, hQ, E, c1, c2 int32
	var bi, c3, ai, c4, hR, hS, hT, c5, c6, aj, c7, hU, hV, hW, c8, c9 int32
	var da, db, aF, hX, hY, hZ, h0, bT, h1, q, bj, dc, dd, de, Q, df int32
	var ak, dg, h2, h3, h4, dh, di, al, dj, h5, h6, h7, dk, dl, am, dm int32
	var h8, h9, ia, dn, do, an, dp, ib, ic, id, dq, dr, ds, dt, bk, ie int32
	var ig, bU, ih, r, bl, du, dv, dw, R, dx, ao, dy, ii, ij, ik, dz int32
	var dA, ap, dB, il, im, in, dC, dD, aq, dE, io, ip, iq, dF, dG, ar int32
	var dH, ir, is, it, dI, dJ, dK, dL, dM, iu, bV, iv, aa, dN, iw, dO int32
	var as, dP, ix, iy, iz, dQ, dR, dS, dT, iA, iB, F, iC, iD, iE, iF int32
	var dU, dV, dW, dX, dY, aG, iG, iH, iI, iJ, s, bm, dZ, d0, d1, S int32
	var d2, at, d3, iK, iL, iM, d4, d5, au, d6, iN, iO, iP, d7, d8, av int32
	var d9, iQ, iR, iS, ea, eb, aw, ec, iT, iU, iV, ed, ee, ef, eg, eh int32
	var iW, iX, aH, iY, iZ, ax, ei, ej, ek, el, i0, i1, i2, em, en, eo int32
	var i3, i4, aI, i5, i6, ay, ep, eq, bW, er, i7, i8, i9, es, et, ja int32
	var jb, az, jc, jd, aA, eu, ev, bX, ew, je, jf, jg, ex, ey, jh, ji int32
	var T, jj, ez, jk, eA, jl, jm, w, eB, eC, eD, jn, jo, jp, eE, eF int32
	var eG, eH, jq, bn, bY, eI, U, eJ, eK, jr, js, jt, eL, eM, f, eN int32
	var G, eO, ju, jv, jw, eP, eQ, jx, jy, jz, eR, eS, jA, jB, jC, eT int32
	var eU, jD, jE, jF, eV, eW, jG, jH, jI, eX, eY, jJ, jK, jL, eZ, e0 int32
	var jM, jN, jO, e1, e2, jP, jQ, jR, e3, e4, jS, jT, jU, e5, aJ, jV int32
	var jW, jX, jY, I, e6, jZ, j0, bZ, e7, aK, e8, e9, j1, j2, j3, fa int32
	var fb, b0, j4, j5, j6, c, j7, j8, fc, fd, fe, j9, ka, ff, b1, z int32
	var g, fg, fh, kb, kc, kd, fi, fj, ke, kf, kg, fk, fl, kh, ki, kj int32
	var fm, fn, kk, kl, km, fo, fp, kn, ko, kp, fq, fr, kq, kr, ks, fs int32
	var ft, kt, ku, kv, fu, fv, kw, kx, ky, fw, fx, kz, kA, kB, b2, aL int32
	var kC, kD, kE, kF, H, kG, kH, b3, fy, aM, kI, kJ, kK, fz, kL, kM int32
	var fA, fB, fC, fD, aN, J, fE, fF, kN, kO, kP, b4, aO, kQ, kR, kS int32
	var kT, ab, kU, aP, fG, kV, kW, ac, fH, fI, kX, kY, kZ, fJ, k0, k1 int32
	var fK, fL, fM, fN, aQ, D, fO, fP, k2, k3, k4, fQ, fR, k5, k6, k7 int32
	var b5, aR, k8, k9, la, lb, K, lc, aS, ld, le, lf, fS, lg, lh, fT int32
	var fU, fV, fW, fX, fY, li, lj, ad, lk, fZ, f0, ll, lm, ln, f1, f2 int32
	var f3, f4, x, f5, bo, f6, lo, lp, lq, f7, f8, lr, ls, lt, f9, ga int32
	var lu, lv, lw, gb, aT, lx, ly, lz, lA, V, lB, aU, gc, lC, lD, lE int32
	var gd, ge, y, bp, gf, lF, lG, lH, gg, lI, lJ, lK, gh, lL, lM, lN int32
	var aV, lO, gi, lP, lQ, lR, W, lS, aW, gj, gk, lT, lU, lV, gl, gm int32
	var aB, gn, gp, lW, lX, lY, gq, gr, aX, aY, aZ, gs, A, B, C, gt int32
	var t, u, gu, h, i, j, k, gv, L, N, O, l, n, o, p, gw int32
	var a0, bq, br, bs, bt, bu, gx, gy, a1, a2, a3, a4, a5, gz, gA, a6 int32
	var a7, ae, af, gB, gC, gD, gE, X, Y, gF, gG, gH, lZ, l1, l2, b6 int32
	var b7, gI, gJ, gK, gL, d, e, l3, gM, l4, l5, b8, gN, bv, l6, gO int32
	var gP, l7, l8, l9, ma, mb, mc, gQ, b9 int32
	var md, me int64
	_, _, _, _, _, _, _, _ = g0, jZ, kG, kU, lc, lk, lB, lS
	gR = m.G0
	b = gR - 256
	m.G0 = b
	gS = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[230])))
	if ca == 0 {
		goto au
	}
	if ca != l0 {
		goto av
	}
	b9 = 0
w:
	m.G0 = b + 256
	return b9
au:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cb {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cb + 1
aw:
	cc = m.G1
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[230]))) = l0
	a8 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[231]))) = a8
	bw = 0
	if a8 != 0 {
		goto ax
	}
	d = bw
	e = 1
a:
	l3 = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[230])))
	if gM == 0 {
		goto ay
	}
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[231])))
	if d^1|base.B2i32(l5 == 0) != 0 {
		bv = gM
		goto az
	}
	b8 = m.G1
	Fn9498(m, b8+38908, e, b8+2696)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[230])))
	if gN == 0 {
		goto h
	}
	bv = gN
az:
	l6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[230]))) = 0
	gO = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gO {
		goto h
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gP
	if gP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
h:
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[230])))
	if mc != 0 {
		goto aA
	}
	gQ = -1
aB:
	b9 = gQ
	goto w
av:
	gT = m.G1
	gU = m.G6
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	m.Env.PyErr_SetString(m, gV, gT+121644)
	a = m.M
	b9 = -1
	goto w
ax:
	cd = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cd {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cd + 1
aC:
	ce = m.G1
	cf = m.Env.PyImport_AddModuleRef(m, ce+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[232]))) = cf
	if cf == 0 {
		d = bw
		e = 1
		goto a
	}
	cg = m.G1
	ch = m.Env.PyImport_AddModuleRef(m, cg+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[233]))) = ch
	if ch == 0 {
		d = bw
		e = 1
		goto a
	}
	ci = 0
	bx = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[230])))
	gX = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[232])))
	gY = m.Env.PyObject_SetAttrString(m, gW, bx+95811, gX)
	a = m.M
	if !(ci <= gY) {
		d = ci
		e = 1
		goto a
	}
	gZ = m.G7
	by = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if by&-65536 == 51314688 {
		goto aD
	}
	cj = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(by) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(by)>>(uint(cj)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bz + 38913
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bz + 54375
	ck = b + 48
	g0 = m.Env.PyOS_snprintf(m, ck, int32(200), bz+72655, b+cj)
	a = m.M
	cl = 1
	bA = 0
	g1 = m.Env.PyErr_WarnEx(m, bA, ck, cl)
	a = m.M
	if g1 < bA {
		d = bA
		e = cl
		goto a
	}
aD:
	cm = 0
	g2 = m.G1
	cn = m.Env.PyTuple_New(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[234]))) = cn
	if cn == 0 {
		d = cm
		e = 1
		goto a
	}
	co = 0
	cp = m.G1
	cq = m.Env.PyBytes_FromStringAndSize(m, cp+125320, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[235]))) = cq
	if cq == 0 {
		d = co
		e = 1
		goto a
	}
	cr = 0
	cs = m.G1
	ct = m.Env.PyUnicode_FromStringAndSize(m, cs+125320, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[236]))) = ct
	if ct == 0 {
		d = cr
		e = 1
		goto a
	}
	bB = 0
	v = m.Env.PyBytes_FromStringAndSize(m, bB, int32(2516))
	a = m.M
	if v == bB {
		d = bB
		e = 1
		goto a
	}
	aC = v + 16
	cu = 0
	cv = cu
	bC = cu
aE:
	g3 = m.G1
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(g3+660992+bC))))
	ag = cv
	a9 = g4 | 65280
	Z = bC + 1
aF:
	if a9&1 == 0 {
		goto aG
	}
	g5 = m.G1
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(g5+660992+Z))))
	*(*uint8)(unsafe.Add(a, uint32(aC+ag))) = uint8(g6)
	cw = 1
	bb = ag + cw
	bc = Z + cw
aH:
	if 2516 <= uint32(bb) {
		goto aI
	}
	if a9&512 == 0 {
		cv = bb
		bC = bc
		goto aE
	}
	ag = bb
	a9 = int32(uint32(a9) >> 1)
	Z = bc
	goto aF
aI:
	if bc != 1651 {
		goto aJ
	}
	bH = 0
	bI = bH
	bd = bH
	bJ = bH
aK:
	ha = m.G1
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(ha+660336+bd))))
	cA = hb & 63
	cB = 0
	be = m.Env.PyUnicode_DecodeUTF8(m, aC+bI, cA, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = be
	if be == cB {
		bf = be
		goto x
	}
	if uint32(bJ) < 23 {
		bf = be
		goto x
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	hc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bf = hc
x:
	if bf != 0 {
		goto aL
	}
	cC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cC {
		goto l
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cD
	if cD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	d = 0
	e = 1
	goto a
aG:
	cx = Z + 2
	g7 = m.G1
	cy = g7 + 660992 + Z
	cz = int32(*(*int8)(unsafe.Add(a, uint32(cy))))
	bD = cz & 255
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(cy+1))))
	if cz <= -1 {
		goto aM
	}
	bE = cx
	ba = aD
	bF = bD
y:
	bG = ba + 3
	if bG == 0 {
		goto aN
	}
	base.MemoryCopy(m, aC+ag, aC+(ag-(bF+ba))+-3, bG)
aN:
	bb = bG + ag
	bc = bE
	goto aH
aM:
	if !(base.I32_extend8_s(aD) < 0) {
		bE = cx
		ba = aD & 31
		bF = aD<<2&384 + bD
		goto y
	}
	g8 = m.G1
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(g8+660992+Z+2))))
	bE = Z + 3
	ba = g9
	bF = aD<<7&16256 + bD
	goto y
z:
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	d = gK
	e = gL
	goto a
aJ:
	lZ = m.G1
	l1 = m.G6
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.Env.PyErr_SetString(m, l2, lZ+71636)
	a = m.M
	b6 = 1
	b7 = 0
	gI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gI {
		d = b7
		e = b6
		goto a
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gJ
	if gJ != 0 {
		d = b7
		e = b6
		goto a
	}
	gK = b7
	gL = b6
	goto z
aO:
	bK = cE
	bg = -40
aP:
	cG = m.G1
	he = int32(*(*uint16)(unsafe.Add(a, uint32(cG+660944+bg+40))))
	cH = he & 511
	cI = m.Env.PyBytes_FromStringAndSize(m, aC+bK, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cG+1042852+bg+824))) = cI
	if cI != 0 {
		goto aQ
	}
	bL = 1
	bM = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cJ {
		d = bM
		e = bL
		goto a
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cK
	if cK == 0 {
		gK = bM
		gL = bL
		goto z
	}
	d = bM
	e = bL
	goto a
aL:
	hd = m.G1
	*(*int32)(unsafe.Add(a, uint32(hd+1042852+bd+188))) = bf
	cE = bI + cA
	cF = bJ + 1
	if cF != 149 {
		bI = cE
		bd = bd + 4
		bJ = cF
		goto aK
	}
	goto aO
aR:
	cM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cM {
		goto A
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cN
	if cN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	bN = 188
aS:
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf+1042852+bN)))
	hh = m.Env.PyObject_Hash(m, hg)
	a = m.M
	if hh == -1 {
		goto l
	}
	cO = bN + 4
	if cO != 824 {
		bN = cO
		goto aS
	}
	hi = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = hi
	cP = 1
	aE = m.Env.PyTuple_Pack(m, cP, b)
	a = m.M
	if aE == 0 {
		goto aT
	}
	cQ = m.G1
	cR = Fn9480(m, 0, cQ+908640, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[237]))) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cS {
		cU = cR
		goto aU
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cT
	if cT != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aV:
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[237])))
	cU = hk
aU:
	if cU != 0 {
		goto B
	}
aT:
	hl = m.Env.PyErr_Occurred(m)
	a = m.M
	if hl == 0 {
		goto B
	}
	d = cP
	e = 1
	goto a
aQ:
	cL = bg + 4
	if cL != 0 {
		bK = bK + cH
		bg = cL
		goto aP
	}
	goto aR
B:
	hm = m.Env.PyErr_Occurred(m)
	a = m.M
	if hm != 0 {
		goto c
	}
	hn = m.Env.PyErr_Occurred(m)
	a = m.M
	if hn != 0 {
		goto c
	}
	bO = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[237])))
	cV = Fn9480(m, ho, bO+908728, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[238]))) = cV
	if cV != 0 {
		goto aW
	}
	hp = m.Env.PyErr_Occurred(m)
	a = m.M
	if hp != 0 {
		goto c
	}
aW:
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[239])))
	if hr == 0 {
		goto aX
	}
	bP = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[230])))
	ht = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[240])))
	hu = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[241])))
	hv = m.Env.PyObject_SetAttr(m, hs, ht, hu)
	a = m.M
	if hv < 0 {
		goto c
	}
aX:
	bQ = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bQ == 0 {
		goto c
	}
	hw = m.G1
	hx = m.Env.PyDict_GetItemString(m, bQ, hw+38913)
	a = m.M
	if hx != 0 {
		goto aY
	}
	cW = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[230])))
	hz = m.Env.PyDict_SetItemString(m, bQ, cW+38913, hy)
	a = m.M
	if hz < 0 {
		goto c
	}
aY:
	hA = Fn9481(m)
	a = m.M
	if hA < 0 {
		goto c
	}
	hB = Fn9482(m)
	a = m.M
	if hB < 0 {
		goto c
	}
	hC = Fn9483(m)
	a = m.M
	if hC < 0 {
		goto c
	}
	hD = Fn9484(m)
	a = m.M
	if hD < 0 {
		goto c
	}
	hE = Fn9485(m)
	a = m.M
	if hE < 0 {
		goto c
	}
	hF = Fn9486(m)
	a = m.M
	if hF < 0 {
		goto c
	}
	hG = Fn9487(m)
	a = m.M
	if hG < 0 {
		goto c
	}
	hH = Fn9488(m)
	a = m.M
	if hH < 0 {
		goto c
	}
	hI = Fn9489(m)
	a = m.M
	if hI < 0 {
		goto c
	}
	P = 1
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[242])))
	bh = 0
	ah = Fn9490(m, hK, bh, bh, bh, bh)
	a = m.M
	if ah != 0 {
		goto aZ
	}
	d = P
	e = 5
	goto a
c:
	gH = 1
	d = gH
	e = gH
	goto a
aZ:
	cX = 0
	cY = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[231])))
	hM = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[242])))
	hN = m.Env.PyDict_SetItem(m, hL, hM, ah)
	a = m.M
	if cX <= hN {
		goto a0
	}
	l = ah
	n = 5
	o = cX
	p = 0
d:
	gw = 0
	a0 = l
	bq = n
	br = gw
	bs = o
	bt = gw
	bu = p
C:
	gx = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gx {
		goto D
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gy
	if gy != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
D:
	if br == 0 {
		a6 = bq
		a7 = bs
		ae = bt
		af = bu
		goto m
	}
	a1 = bq
	a2 = br
	a3 = bs
	a4 = bt
	a5 = bu
E:
	gz = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gz {
		a6 = a1
		a7 = a3
		ae = a4
		af = a5
		goto m
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gA
	if gA != 0 {
		a6 = a1
		a7 = a3
		ae = a4
		af = a5
		goto m
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	a6 = a1
	a7 = a3
	ae = a4
	af = a5
m:
	if ae == 0 {
		goto n
	}
	gB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gB {
		goto n
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gC
	if gC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
n:
	if af == 0 {
		goto o
	}
	gD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gD {
		goto o
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gE
	if gE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
o:
	if a7 == 0 {
		d = P
		e = a6
		goto a
	}
	X = a6
	Y = a7
i:
	gF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gF {
		d = P
		e = X
		goto a
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gG
	if gG != 0 {
		d = P
		e = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	d = P
	e = X
	goto a
a0:
	cZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cZ {
		goto F
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c0
	if c0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
F:
	bR = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hP
	bS = 0
	hQ = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[245])))
	E = Fn9490(m, hQ, b+48, 2, bS, bS)
	a = m.M
	if E == 0 {
		d = P
		e = 6
		goto a
	}
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[244])))
	bi = 6
	c3 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[243])))
	ai = Fn9491(m, E, c3)
	a = m.M
	if ai == 0 {
		L = E
		N = bi
		O = bS
		goto g
	}
	c4 = 0
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[231])))
	hT = m.Env.PyDict_SetItem(m, hS, c3, ai)
	a = m.M
	if hT < c4 {
		h = E
		i = bi
		j = ai
		k = c4
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c5 {
		goto G
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c6
	if c6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
G:
	aj = Fn9491(m, E, c2)
	a = m.M
	if aj == 0 {
		t = E
		u = bi
		goto e
	}
	c7 = 0
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[231])))
	hW = m.Env.PyDict_SetItem(m, hV, c2, aj)
	a = m.M
	if hW < c7 {
		h = E
		i = bi
		j = aj
		k = c7
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c8 {
		goto H
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c9
	if c9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
H:
	da = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < da {
		goto I
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = db
	if db != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	aF = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h0
	bT = 0
	h1 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[250])))
	q = Fn9490(m, h1, b+48, 4, bT, bT)
	a = m.M
	if q != 0 {
		goto a1
	}
	d = P
	e = 7
	goto a
g:
	l = L
	n = N
	o = O
	p = 0
	goto d
b:
	gv = 0
	a0 = h
	bq = i
	br = j
	bs = k
	bt = gv
	bu = gv
	goto C
e:
	gu = 0
	l = t
	n = u
	o = gu
	p = gu
	goto d
a1:
	bj = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[249])))
	dd = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[248])))
	de = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[247])))
	Q = 7
	df = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[246])))
	ak = Fn9491(m, q, df)
	a = m.M
	if ak == 0 {
		L = q
		N = Q
		O = bT
		goto g
	}
	dg = 0
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[231])))
	h4 = m.Env.PyDict_SetItem(m, h3, df, ak)
	a = m.M
	if h4 < dg {
		h = q
		i = Q
		j = ak
		k = dg
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dh {
		goto J
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = di
	if di != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
J:
	al = Fn9491(m, q, de)
	a = m.M
	if al == 0 {
		t = q
		u = Q
		goto e
	}
	dj = 0
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[231])))
	h7 = m.Env.PyDict_SetItem(m, h6, de, al)
	a = m.M
	if h7 < dj {
		h = q
		i = Q
		j = al
		k = dj
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dk {
		goto K
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dl
	if dl != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
K:
	am = Fn9491(m, q, dd)
	a = m.M
	if am == 0 {
		t = q
		u = Q
		goto e
	}
	dm = 0
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[231])))
	ia = m.Env.PyDict_SetItem(m, h9, dd, am)
	a = m.M
	if ia < dm {
		h = q
		i = Q
		j = am
		k = dm
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dn {
		goto L
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = do
	if do != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
L:
	an = Fn9491(m, q, dc)
	a = m.M
	if an == 0 {
		t = q
		u = Q
		goto e
	}
	dp = 0
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[231])))
	id = m.Env.PyDict_SetItem(m, ic, dc, an)
	a = m.M
	if id < dp {
		h = q
		i = Q
		j = an
		k = dp
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dq {
		goto M
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dr
	if dr != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
M:
	ds = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ds {
		goto N
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dt
	if dt != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	bk = m.G1
	md = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = md
	ie = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ig
	bU = 0
	ih = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[254])))
	r = Fn9490(m, ih, b+48, 4, bU, bU)
	a = m.M
	if r == 0 {
		d = P
		e = 9
		goto a
	}
	bl = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[253])))
	dv = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[252])))
	dw = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[255])))
	R = 9
	dx = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[251])))
	ao = Fn9491(m, r, dx)
	a = m.M
	if ao == 0 {
		L = r
		N = R
		O = bU
		goto g
	}
	dy = 0
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[231])))
	ik = m.Env.PyDict_SetItem(m, ij, dx, ao)
	a = m.M
	if ik < dy {
		h = r
		i = R
		j = ao
		k = dy
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dz {
		goto O
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dA
	if dA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
O:
	ap = Fn9491(m, r, dw)
	a = m.M
	if ap == 0 {
		t = r
		u = R
		goto e
	}
	dB = 0
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[231])))
	in = m.Env.PyDict_SetItem(m, im, dw, ap)
	a = m.M
	if in < dB {
		h = r
		i = R
		j = ap
		k = dB
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dC {
		goto P
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dD
	if dD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
P:
	aq = Fn9491(m, r, dv)
	a = m.M
	if aq == 0 {
		t = r
		u = R
		goto e
	}
	dE = 0
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[231])))
	iq = m.Env.PyDict_SetItem(m, ip, dv, aq)
	a = m.M
	if iq < dE {
		h = r
		i = R
		j = aq
		k = dE
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dF {
		goto Q
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dG
	if dG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
Q:
	ar = Fn9491(m, r, du)
	a = m.M
	if ar == 0 {
		t = r
		u = R
		goto e
	}
	dH = 0
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[231])))
	it = m.Env.PyDict_SetItem(m, is, du, ar)
	a = m.M
	if it < dH {
		h = r
		i = R
		j = ar
		k = dH
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dI {
		goto R
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dJ
	if dJ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
R:
	dK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dK {
		goto S
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dL
	if dL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
S:
	dM = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iu
	bV = 0
	iv = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[257])))
	aa = Fn9490(m, iv, b+48, 1, bV, bV)
	a = m.M
	if aa == 0 {
		d = 1
		e = 10
		goto a
	}
	dN = 10
	iw = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[256])))
	as = Fn9491(m, aa, dO)
	a = m.M
	if as == 0 {
		L = aa
		N = dN
		O = bV
		goto g
	}
	dP = 0
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[231])))
	iz = m.Env.PyDict_SetItem(m, iy, dO, as)
	a = m.M
	if iz < dP {
		h = aa
		i = dN
		j = as
		k = dP
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dQ {
		goto T
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dR
	if dR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
T:
	dS = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dS {
		goto U
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dT
	if dT != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
U:
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[246])))
	F = Fn9492(m, iB)
	a = m.M
	if F == 0 {
		d = 1
		e = 12
		goto a
	}
	iC = m.G18
	if F == iC {
		goto V
	}
	iD = m.G17
	if F == iD {
		goto V
	}
	iE = m.G5
	if F != iE {
		goto a2
	}
V:
	iF = m.G18
	dW = base.B2i32(F == iF)
a3:
	dX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dX {
		goto W
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dY
	if dY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
W:
	if dW == 0 {
		goto k
	}
	aG = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iH
	me = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = me
	iI = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[261])))
	iJ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[262])))
	s = Fn9490(m, iI, b+48, 4, iJ, 1)
	a = m.M
	if s != 0 {
		goto a4
	}
	d = 1
	e = 13
	goto a
a2:
	dU = 0
	dV = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if dU <= dV {
		dW = dV
		goto a3
	}
	l = F
	n = 12
	o = dU
	p = 0
	goto d
k:
	eh = 16
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[256])))
	aH = Fn9492(m, iX)
	a = m.M
	if aH != 0 {
		goto a5
	}
	d = 1
	e = eh
	goto a
a4:
	bm = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[263])))
	d0 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[260])))
	d1 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[259])))
	S = 13
	d2 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[258])))
	at = Fn9491(m, s, d2)
	a = m.M
	if at == 0 {
		t = s
		u = S
		goto e
	}
	d3 = 0
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[231])))
	iM = m.Env.PyDict_SetItem(m, iL, d2, at)
	a = m.M
	if iM < d3 {
		h = s
		i = S
		j = at
		k = d3
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d4 {
		goto X
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d5
	if d5 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
X:
	au = Fn9491(m, s, d1)
	a = m.M
	if au == 0 {
		t = s
		u = S
		goto e
	}
	d6 = 0
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[231])))
	iP = m.Env.PyDict_SetItem(m, iO, d1, au)
	a = m.M
	if iP < d6 {
		h = s
		i = S
		j = au
		k = d6
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d7 {
		goto Y
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d8
	if d8 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
Y:
	av = Fn9491(m, s, d0)
	a = m.M
	if av == 0 {
		t = s
		u = S
		goto e
	}
	d9 = 0
	iQ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[231])))
	iS = m.Env.PyDict_SetItem(m, iR, d0, av)
	a = m.M
	if iS < d9 {
		h = s
		i = S
		j = av
		k = d9
		goto b
	}
	ea = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ea {
		goto Z
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eb
	if eb != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
Z:
	aw = Fn9491(m, s, dZ)
	a = m.M
	if aw == 0 {
		t = s
		u = S
		goto e
	}
	ec = 0
	iT = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[231])))
	iV = m.Env.PyDict_SetItem(m, iU, dZ, aw)
	a = m.M
	if iV < ec {
		h = s
		i = S
		j = aw
		k = ec
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ed {
		goto aa
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ee
	if ee != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aa:
	ef = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ef {
		goto k
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eg
	if eg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto k
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iZ
	ax = Fn9493(m, aH, b+52, -2147483647)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ei {
		goto ab
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ej
	if ej != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ab:
	if ax == 0 {
		d = 1
		e = eh
		goto a
	}
	ek = 0
	el = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[231])))
	i1 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[264])))
	i2 = m.Env.PyDict_SetItem(m, i0, i1, ax)
	a = m.M
	if !(ek <= i2) {
		l = ax
		n = 16
		o = ek
		p = 0
		goto d
	}
	em = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < em {
		goto ac
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = en
	if en != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ac:
	eo = 17
	i3 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[249])))
	aI = Fn9492(m, i4)
	a = m.M
	if aI == 0 {
		d = 1
		e = eo
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i6
	ay = Fn9493(m, aI, b+52, -2147483647)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ep {
		goto ad
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eq
	if eq != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ad:
	if ay == 0 {
		d = 1
		e = eo
		goto a
	}
	bW = 0
	er = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[231])))
	i8 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[265])))
	i9 = m.Env.PyDict_SetItem(m, i7, i8, ay)
	a = m.M
	if !(bW <= i9) {
		l = ay
		n = 17
		o = bW
		p = 0
		goto d
	}
	es = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < es {
		goto ae
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = et
	if et != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ae:
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[248])))
	az = Fn9492(m, jb)
	a = m.M
	if az == 0 {
		d = 1
		e = 18
		goto a
	}
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[266])))
	aA = Fn9494(m, az, jd)
	a = m.M
	if aA == 0 {
		l = az
		n = 18
		o = bW
		p = 0
		goto d
	}
	eu = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eu {
		goto af
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ev
	if ev != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
af:
	bX = 0
	ew = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[231])))
	jf = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[267])))
	jg = m.Env.PyDict_SetItem(m, je, jf, aA)
	a = m.M
	if bX <= jg {
		goto a6
	}
	A = 18
	B = aA
	C = bX
f:
	gt = 0
	a1 = A
	a2 = B
	a3 = gt
	a4 = C
	a5 = gt
	goto E
a6:
	ex = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ex {
		goto ag
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ey
	if ey != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ag:
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[267])))
	T = Fn9492(m, ji)
	a = m.M
	if T == 0 {
		d = 1
		e = 19
		goto a
	}
	jj = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[268])))
	jk = *(*int32)(unsafe.Add(a, uint32(T)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(jk)+72))
	if eA == 0 {
		goto a7
	}
	jl = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, T, ez)
	a = m.M
	w = jl
a8:
	eB = 19
	if w == 0 {
		A = eB
		B = T
		C = bX
		goto f
	}
	eC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eC {
		goto ah
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eD
	if eD != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ah:
	jn = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jo = m.G14
	if jn != jo {
		goto ai
	}
	jp = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, w)
	a = m.M
	if jp == 0 {
		goto ai
	}
	eE = *(*int32)(unsafe.Add(a, uint32(w)))
	if eE <= 1073741823 {
		goto a9
	}
	U = w
p:
	eJ = 0
	eK = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[231])))
	js = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[269])))
	jt = m.Env.PyDict_SetItem(m, jr, js, U)
	a = m.M
	if jt < eJ {
		A = eB
		B = U
		C = eJ
		goto f
	}
	eL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eL {
		goto aj
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eM
	if eM != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aj:
	f = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if f != 0 {
		goto ba
	}
	d = 1
	e = 22
	goto a
a7:
	jm = m.Env.PyObject_GetAttr(m, T, ez)
	a = m.M
	w = jm
	goto a8
ak:
	if 1073741823 < bY {
		U = bn
		goto p
	}
	eI = bY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eI
	if eI != 0 {
		U = bn
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	U = bn
	goto p
ai:
	eG = m.Env.PySequence_List(m, w)
	a = m.M
	if eG != 0 {
		goto bb
	}
	eH = 0
	l = w
	n = 19
	o = eH
	p = eH
	goto d
a9:
	eF = eE + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = eF
	bn = w
	bY = eF
	goto ak
bb:
	jq = *(*int32)(unsafe.Add(a, uint32(w)))
	bn = eG
	bY = jq
	goto ak
ba:
	eN = 0
	G = 22
	eO = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[270])))
	jv = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[255])))
	jw = m.Env.PyDict_SetItem(m, f, ju, jv)
	a = m.M
	if jw < eN {
		A = G
		B = f
		C = eN
		goto f
	}
	eP = 0
	eQ = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[271])))
	jy = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[247])))
	jz = m.Env.PyDict_SetItem(m, f, jx, jy)
	a = m.M
	if jz < eP {
		A = G
		B = f
		C = eP
		goto f
	}
	eR = 0
	eS = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[272])))
	jB = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[273])))
	jC = m.Env.PyDict_SetItem(m, f, jA, jB)
	a = m.M
	if jC < eR {
		A = G
		B = f
		C = eR
		goto f
	}
	eT = 0
	eU = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[274])))
	jE = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[273])))
	jF = m.Env.PyDict_SetItem(m, f, jD, jE)
	a = m.M
	if jF < eT {
		A = G
		B = f
		C = eT
		goto f
	}
	eV = 0
	eW = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[275])))
	jH = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[260])))
	jI = m.Env.PyDict_SetItem(m, f, jG, jH)
	a = m.M
	if jI < eV {
		A = G
		B = f
		C = eV
		goto f
	}
	eX = 0
	eY = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[276])))
	jK = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[277])))
	jL = m.Env.PyDict_SetItem(m, f, jJ, jK)
	a = m.M
	if jL < eX {
		A = G
		B = f
		C = eX
		goto f
	}
	eZ = 0
	e0 = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[278])))
	jN = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[279])))
	jO = m.Env.PyDict_SetItem(m, f, jM, jN)
	a = m.M
	if jO < eZ {
		A = G
		B = f
		C = eZ
		goto f
	}
	e1 = 0
	e2 = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[280])))
	jQ = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[281])))
	jR = m.Env.PyDict_SetItem(m, f, jP, jQ)
	a = m.M
	if jR < e1 {
		A = G
		B = f
		C = e1
		goto f
	}
	e3 = 0
	e4 = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[282])))
	jT = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[283])))
	jU = m.Env.PyDict_SetItem(m, f, jS, jT)
	a = m.M
	if jU < e3 {
		A = G
		B = f
		C = e3
		goto f
	}
	e5 = 0
	aJ = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[284])))
	jW = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[285])))
	jX = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[231])))
	jY = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[286])))
	I = Fn9495(m, aJ+908544, jV, e5, jW, jX, jY)
	a = m.M
	if I == 0 {
		e6 = 0
		a1 = G
		a2 = f
		a3 = e5
		a4 = e6
		a5 = e6
		goto E
	}
	jZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	j0 = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(I)+64)) = bZ
	e7 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < e7 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = e7 + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(I)+76)) = f
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aK + 1
	if aK == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	e8 = 0
	e9 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[231])))
	j2 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[284])))
	j3 = m.Env.PyDict_SetItem(m, j1, j2, I)
	a = m.M
	if !(e8 <= j3) {
		l = I
		n = 22
		o = e8
		p = 0
		goto d
	}
	fa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fa {
		goto al
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fb
	if fb != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
al:
	b0 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[288])))
	j5 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[285])))
	j6 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[289])))
	c = Fn9496(m, j4, j5, j6)
	a = m.M
	if c == 0 {
		d = 1
		e = 56
		goto a
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j8 = m.G16
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[290])))
	fe = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[291])))
	if j7 != j8 {
		goto bd
	}
	j9 = m.Env.PyDict_SetItem(m, c, fe, fd)
	a = m.M
	ff = j9
be:
	b1 = 0
	if b1 <= ff {
		goto bf
	}
	l = c
	n = 59
	o = b1
	p = 0
	goto d
bd:
	ka = m.Env.PyObject_SetItem(m, c, fe, fd)
	a = m.M
	ff = ka
	goto be
bf:
	z = 61
	g = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if g == 0 {
		L = c
		N = z
		O = b1
		goto g
	}
	fg = 0
	fh = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[270])))
	kc = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[255])))
	kd = m.Env.PyDict_SetItem(m, g, kb, kc)
	a = m.M
	if kd < fg {
		h = c
		i = z
		j = g
		k = fg
		goto b
	}
	fi = 0
	fj = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[271])))
	kf = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[247])))
	kg = m.Env.PyDict_SetItem(m, g, ke, kf)
	a = m.M
	if kg < fi {
		h = c
		i = z
		j = g
		k = fi
		goto b
	}
	fk = 0
	fl = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[292])))
	ki = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[263])))
	kj = m.Env.PyDict_SetItem(m, g, kh, ki)
	a = m.M
	if kj < fk {
		h = c
		i = z
		j = g
		k = fk
		goto b
	}
	fm = 0
	fn = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[275])))
	kl = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[260])))
	km = m.Env.PyDict_SetItem(m, g, kk, kl)
	a = m.M
	if km < fm {
		h = c
		i = z
		j = g
		k = fm
		goto b
	}
	fo = 0
	fp = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[276])))
	ko = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[277])))
	kp = m.Env.PyDict_SetItem(m, g, kn, ko)
	a = m.M
	if kp < fo {
		h = c
		i = z
		j = g
		k = fo
		goto b
	}
	fq = 0
	fr = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[293])))
	kr = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[294])))
	ks = m.Env.PyDict_SetItem(m, g, kq, kr)
	a = m.M
	if ks < fq {
		h = c
		i = z
		j = g
		k = fq
		goto b
	}
	fs = 0
	ft = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[278])))
	ku = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[295])))
	kv = m.Env.PyDict_SetItem(m, g, kt, ku)
	a = m.M
	if kv < fs {
		h = c
		i = z
		j = g
		k = fs
		goto b
	}
	fu = 0
	fv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[280])))
	kx = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[281])))
	ky = m.Env.PyDict_SetItem(m, g, kw, kx)
	a = m.M
	if ky < fu {
		h = c
		i = z
		j = g
		k = fu
		goto b
	}
	fw = 0
	fx = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[282])))
	kA = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[296])))
	kB = m.Env.PyDict_SetItem(m, g, kz, kA)
	a = m.M
	if kB < fw {
		h = c
		i = z
		j = g
		k = fw
		goto b
	}
	b2 = 0
	aL = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[297])))
	kD = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[285])))
	kE = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[231])))
	kF = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[298])))
	H = Fn9495(m, aL+908560, kC, b2, kD, kE, kF)
	a = m.M
	if H == b2 {
		h = c
		i = z
		j = g
		k = b2
		goto b
	}
	kG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	kH = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(H)+64)) = b3
	fy = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fy {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = fy + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(H)+76)) = g
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aM + 1
	if aM == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	kI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kJ = m.G16
	kK = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[300])))
	if kI != kJ {
		goto bh
	}
	kL = m.Env.PyDict_SetItem(m, c, fz, H)
	a = m.M
	fA = kL
bi:
	fB = 0
	if fA < fB {
		aX = z
		aY = fB
		aZ = H
		goto j
	}
	fC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fC {
		goto am
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fD
	if fD != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
am:
	aN = 96
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		t = c
		u = aN
		goto e
	}
	fE = 0
	fF = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[282])))
	kO = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[252])))
	kP = m.Env.PyDict_SetItem(m, J, kN, kO)
	a = m.M
	if kP < fE {
		l = c
		n = aN
		o = fE
		p = J
		goto d
	}
	b4 = 0
	aO = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[301])))
	kR = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[285])))
	kS = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[231])))
	kT = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[302])))
	ab = Fn9495(m, aO+908576, kQ, b4, kR, kS, kT)
	a = m.M
	if ab == b4 {
		l = c
		n = aN
		o = b4
		p = J
		goto d
	}
	kU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+76)) = J
	aP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aP {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aP + 1
	if aP == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aP
	if aP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fG
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	ac = Fn9493(m, kW, b+52, -2147483647)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fH {
		goto an
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fI
	if fI != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
an:
	if ac == 0 {
		L = c
		N = aN
		O = fG
		goto g
	}
	kX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kY = m.G16
	kZ = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[304])))
	if kX != kY {
		goto bj
	}
	k0 = m.Env.PyDict_SetItem(m, c, fJ, ac)
	a = m.M
	fK = k0
bk:
	fL = 0
	if fK < fL {
		aX = aN
		aY = fL
		aZ = ac
		goto j
	}
	fM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fM {
		goto ao
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fN
	if fN != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ao:
	aQ = 104
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		t = c
		u = aQ
		goto e
	}
	fO = 0
	fP = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[305])))
	k3 = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[273])))
	k4 = m.Env.PyDict_SetItem(m, D, k2, k3)
	a = m.M
	if k4 < fO {
		aX = aQ
		aY = fO
		aZ = D
		goto j
	}
	fQ = 0
	fR = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[282])))
	k6 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[247])))
	k7 = m.Env.PyDict_SetItem(m, D, k5, k6)
	a = m.M
	if k7 < fQ {
		aX = aQ
		aY = fQ
		aZ = D
		goto j
	}
	b5 = 0
	aR = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[306])))
	k9 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[285])))
	la = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[231])))
	lb = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[307])))
	K = Fn9495(m, aR+908592, k8, b5, k9, la, lb)
	a = m.M
	if K == b5 {
		aX = aQ
		aY = b5
		aZ = D
		goto j
	}
	lc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+76)) = D
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aS {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aS + 1
	if aS == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	ld = *(*int32)(unsafe.Add(a, uint32(c)+4))
	le = m.G16
	lf = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[308])))
	if ld != le {
		goto bl
	}
	lg = m.Env.PyDict_SetItem(m, c, fS, K)
	a = m.M
	fT = lg
bm:
	fU = 0
	if fU <= fT {
		goto bn
	}
	l = c
	n = aQ
	o = K
	p = fU
	goto d
bh:
	kM = m.Env.PyObject_SetItem(m, c, fz, H)
	a = m.M
	fA = kM
	goto bi
j:
	gs = 0
	a0 = c
	bq = aX
	br = gs
	bs = aY
	bt = aZ
	bu = gs
	goto C
bj:
	k1 = m.Env.PyObject_SetItem(m, c, fJ, ac)
	a = m.M
	fK = k1
	goto bk
bl:
	lh = m.Env.PyObject_SetItem(m, c, fS, K)
	a = m.M
	fT = lh
	goto bm
bn:
	fV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fV {
		goto ap
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fW
	if fW != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ap:
	fX = 56
	fY = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[288])))
	lj = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[234])))
	ad = Fn9497(m, li, lj, c)
	a = m.M
	if ad == 0 {
		t = c
		u = fX
		goto e
	}
	lk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	fZ = 0
	f0 = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[231])))
	lm = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[288])))
	ln = m.Env.PyDict_SetItem(m, ll, lm, ad)
	a = m.M
	if ln < fZ {
		l = c
		n = fX
		o = ad
		p = fZ
		goto d
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < f1 {
		goto aq
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = f2
	if f2 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aq:
	f3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f3 {
		goto ar
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f4
	if f4 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ar:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		d = 1
		e = 108
		goto a
	}
	f5 = 0
	bo = 108
	f6 = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[309])))
	lp = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[310])))
	lq = m.Env.PyDict_SetItem(m, x, lo, lp)
	a = m.M
	if lq < f5 {
		L = x
		N = bo
		O = f5
		goto g
	}
	f7 = 0
	f8 = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[311])))
	ls = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[312])))
	lt = m.Env.PyDict_SetItem(m, x, lr, ls)
	a = m.M
	if lt < f7 {
		L = x
		N = bo
		O = f7
		goto g
	}
	f9 = 0
	ga = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[282])))
	lv = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[310])))
	lw = m.Env.PyDict_SetItem(m, x, lu, lv)
	a = m.M
	if lw < f9 {
		L = x
		N = bo
		O = f9
		goto g
	}
	gb = 0
	aT = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[313])))
	ly = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[285])))
	lz = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[231])))
	lA = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[314])))
	V = Fn9495(m, aT+908608, lx, gb, ly, lz, lA)
	a = m.M
	if V == 0 {
		l = x
		n = bo
		o = 0
		p = gb
		goto d
	}
	lB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+76)) = x
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aU + 1
	if aU == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aU
	if aU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	gc = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[231])))
	lD = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[313])))
	lE = m.Env.PyDict_SetItem(m, lC, lD, V)
	a = m.M
	if !(0 <= lE) {
		X = 108
		Y = V
		goto i
	}
	gd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gd {
		goto as
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ge
	if ge != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
as:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		d = 1
		e = 140
		goto a
	}
	bp = 140
	gf = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[315])))
	lG = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[258])))
	lH = m.Env.PyDict_SetItem(m, y, lF, lG)
	a = m.M
	if lH < 0 {
		X = bp
		Y = y
		goto i
	}
	gg = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[316])))
	lJ = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[273])))
	lK = m.Env.PyDict_SetItem(m, y, lI, lJ)
	a = m.M
	if lK < 0 {
		X = bp
		Y = y
		goto i
	}
	gh = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[282])))
	lM = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[281])))
	lN = m.Env.PyDict_SetItem(m, y, lL, lM)
	a = m.M
	if lN < 0 {
		X = bp
		Y = y
		goto i
	}
	aV = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[317])))
	gi = 0
	lP = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[285])))
	lQ = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[231])))
	lR = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[318])))
	W = Fn9495(m, aV+908624, lO, gi, lP, lQ, lR)
	a = m.M
	if W == gi {
		X = bp
		Y = y
		goto i
	}
	lS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+76)) = y
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aW + 1
	if aW == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aW
	if aW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	gj = 0
	gk = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[231])))
	lU = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[317])))
	lV = m.Env.PyDict_SetItem(m, lT, lU, W)
	a = m.M
	if !(gj <= lV) {
		l = W
		n = 140
		o = gj
		p = 0
		goto d
	}
	gl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gl {
		goto at
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gm
	if gm != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
at:
	aB = m.Env.PyDict_New(m)
	a = m.M
	if aB == 0 {
		goto c
	}
	gn = 0
	gp = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[231])))
	lX = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[319])))
	lY = m.Env.PyDict_SetItem(m, lW, lX, aB)
	a = m.M
	if !(gn <= lY) {
		l = aB
		n = 1
		o = gn
		p = 0
		goto d
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gq {
		goto h
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gr
	if gr != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto h
ay:
	l7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if l7 != 0 {
		goto h
	}
	l8 = m.G1
	l9 = m.G3
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	m.Env.PyErr_SetString(m, ma, l8+38908)
	a = m.M
	goto h
aA:
	gQ = 0
	goto aB
}
func Fn11763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cr, hy, b, hz, bP, bQ, cs, bR, hA, hB, Q, bn, hC, hD, hE, bo int32
	var ct, d, cu, hF, bS, hG, ax, cv, bp, hH, hI, hJ, cw, cx, cy, hK int32
	var hL, hM, cz, s, hN, cA, hO, cB, hP, hQ, ag, hR, hS, bT, bU, cC int32
	var cD, cE, cF, ay, cG, ah, cH, cI, c, cJ, cK, cL, cM, cN, cO, hT int32
	var cP, hU, cQ, hV, hW, L, cR, hX, bV, hY, az, cS, cT, hZ, h0, h1 int32
	var cU, R, cV, cW, cX, cY, cZ, c0, c1, h2, bW, h3, aA, c2, c3, h4 int32
	var h5, h6, c4, h7, c5, h8, c6, h9, ia, N, c7, ib, bX, ic, aB, c8 int32
	var c9, id, ie, ig, da, S, db, dc, dd, de, df, dg, ih, j, dh, ii int32
	var di, ij, dj, ik, il, l, bq, dk, dl, br, dm, im, dn, do, aC, in int32
	var io, dp, dq, dr, ds, ip, dt, iq, du, ir, is, O, dv, it, bY, iu int32
	var aD, dw, dx, iv, iw, ix, dy, T, dz, dA, dB, dC, dD, dE, iy, iz int32
	var iA, dF, iB, dG, iC, iD, n, dH, iE, iF, iG, iH, dI, dJ, iI, dK int32
	var iJ, dL, iK, iL, U, dM, iM, bZ, iN, aE, dN, dO, iO, iP, iQ, dP int32
	var V, dQ, dR, dS, dT, dU, dV, dW, iR, b0, iS, aF, dX, dY, iT, iU int32
	var iV, dZ, o, iW, d0, iX, d1, iY, iZ, w, d2, d3, d4, d5, i0, i1 int32
	var i2, i3, k, d6, d7, d8, d9, ea, i4, i5, bs, eb, b1, ec, ed, ee int32
	var ef, eg, eh, ei, ej, ek, el, em, en, eo, i6, i7, b2, i8, h, ep int32
	var eq, i9, b3, ja, aG, er, es, jb, jc, jd, et, t, je, eu, jf, ev int32
	var jg, jh, ai, aH, b4, ji, jj, b5, b6, ew, ex, ey, ez, eA, aI, aj int32
	var eB, eC, u, eD, eE, eF, eG, eH, eI, aJ, jk, eJ, jl, eK, jm, jn int32
	var v, eL, bt, eM, jo, eN, eO, aK, jp, jq, eP, eQ, eR, eS, W, eT int32
	var jr, aL, js, jt, ju, jv, jw, x, eU, eV, eW, eX, jx, jy, b7, jz int32
	var jA, jB, aM, b8, eY, eZ, e0, jC, jD, e1, ak, e2, e3, e4, e5, jE int32
	var jF, aN, e6, e7, e8, jG, jH, X, e9, fa, fb, fc, fd, fe, ff, jI int32
	var jJ, fg, jK, jL, jM, jN, fh, fi, fj, fk, fl, b9, Y, fm, jO, aO int32
	var jP, jQ, jR, jS, jT, y, fn, fo, fp, fq, jU, jV, ca, jW, jX, jY int32
	var aP, bu, fr, fs, ft, jZ, j0, fu, al, fv, fw, fx, fy, j1, j2, aQ int32
	var fz, fA, j3, j4, Z, fB, fC, fD, fE, fF, j5, j6, fG, fH, fI, j7 int32
	var j8, j9, ka, z, kb, fJ, kc, fK, kd, ke, A, bv, bw, bx, fL, fM int32
	var fN, fO, fP, kf, fQ, kg, fR, kh, ki, aa, fS, fT, cb, i, fU, fV int32
	var fW, fX, cc, kj, fY, fZ, kk, kl, km, kn, ko, kp, kq, kr, ks, kt int32
	var ku, by, kv, cd, bz, f0, p, ce, kw, f1, kx, ky, kz, kA, kB, kC int32
	var kD, kE, kF, kG, kH, bA, f2, B, cf, kI, kJ, kK, f3, kL, kM, f4 int32
	var f5, f6, f7, f8, bB, f9, ga, gb, gc, gd, ge, gf, bC, e, kN, gg int32
	var kO, gh, kP, kQ, q, gi, kR, kS, kT, kU, gj, gk, gl, gm, kV, gn int32
	var kW, gp, kX, kY, P, gq, kZ, cg, k0, aR, gr, gs, k1, k2, k3, gt int32
	var ab, gu, gv, gw, gx, gy, k4, gz, k5, gA, k6, k7, r, k8, k9, la int32
	var lb, gB, gC, gD, gE, gF, ch, lc, gG, ld, le, lf, lg, lh, li, lj int32
	var lk, ll, lm, ln, bD, C, gH, lo, lp, lq, gI, bE, gJ, gK, gL, gM int32
	var D, gN, lr, ci, ls, aS, gO, gP, lt, lu, lv, gQ, E, lw, lx, cj int32
	var ck, gR, gS, gT, gU, am, aT, gV, gW, gX, gY, gZ, g0, g1, g2, an int32
	var ao, ap, ac, ad, ae, af, g3, g4, g5, g6, g7, aU, aV, aW, aX, aY int32
	var aZ, bF, g8, g9, ha, hb, hc, hd, he, hf, cl, cm, cn, co, cp, cq int32
	var a0, a1, a2, a3, a4, a5, hg, hh, a6, a7, a8, a9, ba, F, G, H int32
	var I, J, K, hi, hj, bb, bc, bd, be, bf, bG, bH, bI, bJ, bK, hk int32
	var hl, aq, ar, as, at, bg, bh, bi, bj, hm, hn, au, av, aw, bL, bM int32
	var bN, ho, hp, f, g, hq, bk, bl, hr, hs, bO, ht, hu, hv, bm int32
	var ly, hw, hx int64
	_, _, _, _, _, _, _, _ = hE, hJ, in, jp, jD, jN, j0, ka
	cr = 0
	hy = m.G0
	b = hy - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cr
	hz = m.G1
	ly = *(*int64)(unsafe.Add(a, uint32(hz)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ly
	if l3 == cr {
		goto B
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bP < 0 {
		goto d
	}
	if bP == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto a9
	default:
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	bp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bp + 5134
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bp + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bp + 125320
	hH = m.G15
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_Format(m, hI, bp+124861, b+32)
	a = m.M
d:
	hv = m.G1
	Fn11546(m, hv+5104, 1171, hv+2541)
	a = m.M
	bm = 0
h:
	m.G0 = b + 144
	return bm
D:
	if bl == 0 {
		goto n
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hr {
		goto n
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hs
	if hs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
n:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bO == 0 {
		bm = bk
		goto h
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ht {
		bm = bk
		goto h
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hu
	if hu != 0 {
		bm = bk
		goto h
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	bm = bk
	goto h
a:
	hq = m.G1
	Fn11546(m, hq+5104, g, hq+2541)
	a = m.M
	bk = 0
	bl = f
	goto D
o:
	f = 0
	g = 1172
	goto a
p:
	hN = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[323])))
	hO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(hO)+72))
	if cB == 0 {
		goto bb
	}
	hP = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, d, cA)
	a = m.M
	ag = hP
bc:
	if ag != 0 {
		goto bd
	}
	bv = s
	bw = 0
	bx = 1172
q:
	fL = bv
	fM = bw
	fN = bx
	fO = 0
be:
	fP = 0
	F = fL
	G = fM
	H = fP
	I = fP
	J = fN
	K = fO
e:
	hi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hi {
		bb = G
		bc = H
		bd = I
		be = J
		bf = K
		goto r
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hj
	if hj != 0 {
		bb = G
		bc = H
		bd = I
		be = J
		bf = K
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	bb = G
	bc = H
	bd = I
	be = J
	bf = K
r:
	if bf == 0 {
		aq = bb
		ar = bc
		as = bd
		at = be
		goto i
	}
	bG = bb
	bH = bc
	bI = bd
	bJ = be
	bK = bf
bf:
	hk = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hk {
		aq = bG
		ar = bH
		as = bI
		at = bJ
		goto i
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hl
	if hl != 0 {
		aq = bG
		ar = bH
		as = bI
		at = bJ
		goto i
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	aq = bG
	ar = bH
	as = bI
	at = bJ
i:
	if as == 0 {
		au = aq
		av = ar
		aw = at
		goto j
	}
	bg = aq
	bh = ar
	bi = as
	bj = at
E:
	hm = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hm {
		au = bg
		av = bh
		aw = bj
		goto j
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hn
	if hn != 0 {
		au = bg
		av = bh
		aw = bj
		goto j
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	au = bg
	av = bh
	aw = bj
j:
	if av == 0 {
		f = au
		g = aw
		goto a
	}
	bL = au
	bM = av
	bN = aw
bg:
	ho = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ho {
		f = bL
		g = bN
		goto a
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hp
	if hp != 0 {
		f = bL
		g = bN
		goto a
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	f = bL
	g = bN
	goto a
bh:
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy == 0 {
		goto bi
	}
	hK = m.G22
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_GivenExceptionMatches(m, cy, hL)
	a = m.M
	if hM == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	cz = Fn11549(m, bS)
	a = m.M
	if cz == 0 {
		goto o
	}
	s = cz
	goto p
bj:
	if Q == 0 {
		goto d
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cw {
		goto d
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cx
	if cx != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto d
s:
	cu = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[321])))
	bS = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[322])))
	hG = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, hF, bS, hG)
	a = m.M
	if ax == 0 {
		goto bh
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cv {
		s = ax
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cv + 1
	s = ax
	goto p
B:
	if l2 != 1 {
		goto ba
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	ct = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ct {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = ct + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bo
	d = bo
	goto s
C:
	bR = 0
	hA = m.G1
	hB = Fn11665(m, l3, l1+l2<<2, b+112, bR, b+88, l2, bP, hA+5134, bR)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if hB < bR {
		goto bj
	}
	if l2 != 0 {
		d = Q
		goto s
	}
	if Q != 0 {
		d = Q
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	bn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bn + 5134
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bn + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bn + 125320
	hC = m.G15
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = m.Env.PyErr_Format(m, hD, bn+124861, b+64)
	a = m.M
	goto d
a9:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	cs = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < cs {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cs + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bQ
	goto C
bb:
	hQ = m.Env.PyObject_GetAttr(m, d, cA)
	a = m.M
	ag = hQ
	goto bc
k:
	if a6 == 0 {
		bb = c
		bc = a7
		bd = a8
		be = a9
		bf = ba
		goto r
	}
	F = a6
	G = c
	H = a7
	I = a8
	J = a9
	K = ba
	goto e
t:
	hg = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hg {
		a6 = a0
		a7 = a1
		a8 = a2
		a9 = a3
		ba = a4
		goto k
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = hh
	if hh != 0 {
		a6 = a0
		a7 = a1
		a8 = a2
		a9 = a3
		ba = a4
		goto k
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	a6 = a0
	a7 = a1
	a8 = a2
	a9 = a3
	ba = a4
	goto k
F:
	if cq == 0 {
		a6 = cl
		a7 = cm
		a8 = cn
		a9 = co
		ba = cp
		goto k
	}
	a0 = cl
	a1 = cm
	a2 = cn
	a3 = co
	a4 = cp
	a5 = cq
	goto t
G:
	he = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < he {
		goto H
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hf
	if hf != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
H:
	cl = g8
	cm = g9
	cn = ha
	co = hb
	cp = hc
	cq = hd
	goto F
g:
	bF = aU
	g8 = aV
	g9 = 0
	ha = aW
	hb = aX
	hc = aY
	hd = aZ
	goto G
I:
	aU = g3
	aV = g4
	aW = 0
	aX = g5
	aY = g6
	aZ = g7
	goto g
c:
	g3 = ac
	g4 = ad
	g5 = ae
	g6 = 0
	g7 = af
	goto I
f:
	ac = an
	ad = 0
	ae = ao
	af = ap
	goto c
J:
	an = L
	ao = 1174
	ap = 0
	goto f
b:
	kN = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[324])))
	kO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(kO)+72))
	if gh == 0 {
		goto bm
	}
	kP = m.T0[gh].(func(*base.Module, int32, int32) int32)(m, d, gg)
	a = m.M
	q = kP
bn:
	gi = 1186
	if q != 0 {
		goto bo
	}
	f = e
	g = gi
	goto a
l:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = bC
	goto b
bp:
	kf = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[323])))
	kg = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(kg)+72))
	if fR == 0 {
		goto bq
	}
	kh = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, A, fQ)
	a = m.M
	aa = kh
br:
	if aa != 0 {
		goto bs
	}
	ac = A
	ad = z
	ae = 1175
	af = 0
	goto c
bd:
	hR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hS = m.G12
	if hR == hS {
		goto bt
	}
	ay = s
	cG = b + 116
	ah = 0
	cH = -2147483647
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah
	cI = 0
	c = Fn11533(m, ay, cG, cH, cI)
	a = m.M
	if ah == cI {
		goto u
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cJ {
		goto u
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cK
	if cK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
u:
	cL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cL {
		goto K
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cM
	if cM != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
K:
	cN = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cN {
		goto L
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cO
	if cO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
L:
	if c == 0 {
		goto o
	}
	hT = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[325])))
	hU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if cQ == 0 {
		goto bv
	}
	hV = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, d, cP)
	a = m.M
	L = hV
bw:
	if L != 0 {
		goto bx
	}
	f = c
	g = 1174
	goto a
bt:
	bT = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cC {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cC + 1
by:
	cD = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < cD {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = cD + 1
bz:
	cE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cE {
		goto M
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cF
	if cF != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	ay = bT
	cG = b + 112
	ah = bU
	cH = 2
	goto bu
bv:
	hW = m.Env.PyObject_GetAttr(m, d, cP)
	a = m.M
	L = hW
	goto bw
bx:
	cR = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[321])))
	bV = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[326])))
	hY = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, hX, bV, hY)
	a = m.M
	if az == 0 {
		goto bA
	}
	cS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cS {
		R = az
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cS + 1
	R = az
N:
	cV = 0
	cW = m.Env.PySequence_Contains(m, R, L)
	a = m.M
	if cV <= cW {
		goto bB
	}
	ac = L
	ad = R
	ae = 1174
	af = cV
	goto c
bA:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto bC
	}
	hZ = m.G22
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = m.Env.PyErr_GivenExceptionMatches(m, cT, h0)
	a = m.M
	if h1 == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bC:
	cU = Fn11549(m, bV)
	a = m.M
	if cU == 0 {
		goto J
	}
	R = cU
	goto N
bB:
	cX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cX {
		goto O
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cY
	if cY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
O:
	cZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cZ {
		goto P
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c0
	if c0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
P:
	if cW != 1 {
		goto bD
	}
	c1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[321])))
	bW = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[322])))
	h3 = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, h2, bW, h3)
	a = m.M
	if aA == 0 {
		goto bE
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c2 {
		z = aA
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = c2 + 1
	z = aA
Q:
	kb = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[327])))
	kc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(kc)+72))
	if fK == 0 {
		goto bF
	}
	kd = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, d, fJ)
	a = m.M
	A = kd
bG:
	if A != 0 {
		goto bp
	}
	bv = z
	bw = c
	bx = 1175
	goto q
bD:
	h7 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[325])))
	h8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(h8)+72))
	if c6 == 0 {
		goto bH
	}
	h9 = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, d, c5)
	a = m.M
	N = h9
bI:
	if N != 0 {
		goto bJ
	}
	f = c
	g = 1176
	goto a
bE:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto R
	}
	h4 = m.G22
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = m.Env.PyErr_GivenExceptionMatches(m, c3, h5)
	a = m.M
	if h6 != 0 {
		goto bK
	}
	f = c
	g = 1175
	goto a
R:
	c4 = Fn11549(m, bW)
	a = m.M
	if c4 != 0 {
		z = c4
		goto Q
	}
	f = c
	g = 1175
	goto a
bK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
bH:
	ia = m.Env.PyObject_GetAttr(m, d, c5)
	a = m.M
	N = ia
	goto bI
bJ:
	c7 = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[321])))
	bX = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[328])))
	ic = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, ib, bX, ic)
	a = m.M
	if aB == 0 {
		goto bL
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c8 {
		S = aB
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = c8 + 1
	S = aB
S:
	db = 0
	dc = Fn11732(m, N, S)
	a = m.M
	if db <= dc {
		goto bM
	}
	ac = S
	ad = N
	ae = 1176
	af = db
	goto c
T:
	bv = N
	bw = c
	bx = 1176
	goto q
bL:
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 == 0 {
		goto bN
	}
	id = m.G22
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = m.Env.PyErr_GivenExceptionMatches(m, c9, ie)
	a = m.M
	if ig == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bN:
	da = Fn11549(m, bX)
	a = m.M
	if da == 0 {
		goto T
	}
	S = da
	goto S
bM:
	dd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dd {
		goto U
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = de
	if de != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
U:
	df = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < df {
		goto V
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dg
	if dg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
V:
	if dc == 0 {
		goto bO
	}
	ih = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[329])))
	dh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dh {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dh + 1
bP:
	ii = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[330])))
	ij = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(ij)+72))
	if dj == 0 {
		goto bQ
	}
	ik = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, d, di)
	a = m.M
	l = ik
bR:
	bq = 0
	if l != 0 {
		goto bS
	}
	dk = 0
	F = j
	G = c
	H = dk
	I = bq
	J = 1177
	K = dk
	goto e
bT:
	fx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fx {
		goto W
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fy
	if fy != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
W:
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[331])))
	aQ = m.Env.PyUnicode_Join(m, j2, al)
	a = m.M
	if aQ != 0 {
		goto bU
	}
	fL = j
	fM = c
	fN = 1177
	fO = al
	goto be
X:
	fw = 0
	a0 = j
	a1 = fv
	a2 = fw
	a3 = 1177
	a4 = fw
	a5 = y
	goto t
bV:
	jZ = m.G5
	j0 = Fn11564(m, y, jZ, b+112)
	a = m.M
	fu = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+60)) = uint8(fu)
	al = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if al != 0 {
		goto bT
	}
	fv = fu
	goto X
v:
	bu = 1177
	fr = m.G1
	Fn11546(m, fr+32606, bu, fr+2541)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(aP)))
	if fs <= 1073741823 {
		goto bW
	}
	F = j
	G = c
	H = 0
	I = bq
	J = bu
	K = l
	goto e
Y:
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = l
	fm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fm {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fm + 1
bX:
	jO = m.G2
	aO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[332])))
	jQ = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[333])))
	jR = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[334])))
	jS = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[335])))
	jT = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[336])))
	y = Fn11683(m, jP, jO+6364, jQ, Y, jR, jS, jT)
	a = m.M
	if y == 0 {
		aP = Y
		goto v
	}
	fn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fn {
		goto Z
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fo
	if fo != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
Z:
	fp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fp {
		goto aa
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fq
	if fq != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(y)+60)))
	jV = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+60)) = uint8(jV)
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ca
	if jU == ca {
		goto bV
	}
	jW = m.G1
	jX = m.G9
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	m.Env.PyErr_SetString(m, jY, jW+54900)
	a = m.M
	fv = ca
	goto X
bO:
	ip = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[325])))
	iq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	du = *(*int32)(unsafe.Add(a, uint32(iq)+72))
	if du == 0 {
		goto bY
	}
	ir = m.T0[du].(func(*base.Module, int32, int32) int32)(m, d, dt)
	a = m.M
	O = ir
bZ:
	if O != 0 {
		goto b0
	}
	f = c
	g = 1178
	goto a
bQ:
	il = m.Env.PyObject_GetAttr(m, d, di)
	a = m.M
	l = il
	goto bR
bS:
	dl = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[337])))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[338])))
	if dm < 1 {
		goto b1
	}
	im = *(*int32)(unsafe.Add(a, uint32(br)+16))
	if im == 16 {
		dn = m.G1
		do = dm + -1
		*(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[338]))) = do
		aC = *(*int32)(unsafe.Add(a, uint32(dn+1063716+do<<2)+2644))
		hw = 0
		*(*int64)(unsafe.Add(a, uint32(aC)+8)) = hw
		*(*int64)(unsafe.Add(a, uint32(aC))) = hw
		in = m.Env.PyObject_Init(m, aC, br)
		a = m.M
		m.Env.PyObject_GC_Track(m, aC)
		a = m.M
		Y = aC
		goto Y
	}
b1:
	io = *(*int32)(unsafe.Add(a, uint32(br)+152))
	dp = m.T0[io].(func(*base.Module, int32, int32) int32)(m, br, 0)
	a = m.M
	if dp != 0 {
		Y = dp
		goto Y
	}
	dq = m.G5
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < dr {
		aP = dq
		goto v
	}
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(ds))) = dr + 1
	aP = ds
	goto v
bY:
	is = m.Env.PyObject_GetAttr(m, d, dt)
	a = m.M
	O = is
	goto bZ
b0:
	dv = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[321])))
	bY = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[339])))
	iu = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, it, bY, iu)
	a = m.M
	if aD == 0 {
		goto b2
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dw {
		T = aD
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dw + 1
	T = aD
ab:
	dz = 0
	dA = Fn11732(m, O, T)
	a = m.M
	if dz <= dA {
		goto b3
	}
	ac = O
	ad = dz
	ae = 1178
	af = T
	goto c
ac:
	an = O
	ao = 1178
	ap = 0
	goto f
b2:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto b4
	}
	iv = m.G22
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ix = m.Env.PyErr_GivenExceptionMatches(m, dx, iw)
	a = m.M
	if ix == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b4:
	dy = Fn11549(m, bY)
	a = m.M
	if dy == 0 {
		goto ac
	}
	T = dy
	goto ab
b3:
	dB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dB {
		goto ad
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dC
	if dC != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ad:
	dD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dD {
		goto ae
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dE
	if dE != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ae:
	if dA == 0 {
		goto b5
	}
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[340])))
	if iz == 0 {
		goto af
	}
	iA = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[330])))
	iB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(iB)+72))
	if dG == 0 {
		goto b6
	}
	iC = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, d, dF)
	a = m.M
	n = iC
b7:
	dH = 1179
	if n == 0 {
		f = c
		g = dH
		goto a
	}
	iE = m.G18
	if n == iE {
		goto ag
	}
	iF = m.G17
	if n == iF {
		goto ag
	}
	iG = m.G5
	if n != iG {
		goto b8
	}
ag:
	iH = m.G18
	em = base.B2i32(n == iH)
b9:
	en = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < en {
		goto ah
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eo
	if eo != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ah:
	if em != 0 {
		goto af
	}
	i6 = m.G57
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	b2 = 0
	Fn11581(m, i7, b2, b2, b2)
	a = m.M
	f = c
	g = dH
	goto a
ai:
	b9 = 0
	cl = fj
	cm = b9
	cn = b9
	co = fk
	cp = b9
	cq = fl
	goto F
af:
	i8 = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[341])))
	ep = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ep {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ep + 1
ca:
	eq = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[321])))
	b3 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[322])))
	ja = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, i9, b3, ja)
	a = m.M
	if aG == 0 {
		goto cb
	}
	er = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < er {
		t = aG
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = er + 1
	t = aG
aj:
	je = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[323])))
	jf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(jf)+72))
	if ev == 0 {
		goto cc
	}
	jg = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, d, eu)
	a = m.M
	ai = jg
cd:
	aH = 1181
	if ai != 0 {
		goto ce
	}
	b4 = 0
	aU = h
	aV = b4
	aW = t
	aX = aH
	aY = b4
	aZ = b4
	goto g
b5:
	iI = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[325])))
	iJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(iJ)+72))
	if dL == 0 {
		goto cf
	}
	iK = m.T0[dL].(func(*base.Module, int32, int32) int32)(m, d, dK)
	a = m.M
	U = iK
cg:
	if U != 0 {
		goto ch
	}
	f = c
	g = 1183
	goto a
b6:
	iD = m.Env.PyObject_GetAttr(m, d, dF)
	a = m.M
	n = iD
	goto b7
b8:
	dI = 0
	dJ = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if dI <= dJ {
		em = dJ
		goto b9
	}
	fj = dI
	fk = 1179
	fl = n
	goto ai
cf:
	iL = m.Env.PyObject_GetAttr(m, d, dK)
	a = m.M
	U = iL
	goto cg
ch:
	dM = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[321])))
	bZ = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[342])))
	iN = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, iM, bZ, iN)
	a = m.M
	if aE == 0 {
		goto ci
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dN {
		V = aE
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dN + 1
	V = aE
ak:
	dQ = 0
	dR = Fn11685(m, U, V)
	a = m.M
	if dQ <= dR {
		goto cj
	}
	ei = V
	ej = dQ
	ek = 1183
ck:
	el = 0
	a0 = el
	a1 = ei
	a2 = ej
	a3 = ek
	a4 = el
	a5 = U
	goto t
al:
	eh = 0
	ei = eh
	ej = eh
	ek = 1183
	goto ck
ci:
	dO = m.Env.PyErr_Occurred(m)
	a = m.M
	if dO == 0 {
		goto cl
	}
	iO = m.G22
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = m.Env.PyErr_GivenExceptionMatches(m, dO, iP)
	a = m.M
	if iQ == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cl:
	dP = Fn11549(m, bZ)
	a = m.M
	if dP == 0 {
		goto al
	}
	V = dP
	goto ak
cj:
	dS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dS {
		goto am
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dT
	if dT != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
am:
	dU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dU {
		goto an
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dV
	if dV != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
an:
	if dR == 0 {
		e = c
		goto b
	}
	dW = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[321])))
	b0 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[343])))
	iS = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, iR, b0, iS)
	a = m.M
	if aF == 0 {
		goto cm
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dX {
		o = aF
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dX + 1
	o = aF
ao:
	iW = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[325])))
	iX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(iX)+72))
	if d1 == 0 {
		goto cn
	}
	iY = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, d, d0)
	a = m.M
	w = iY
co:
	if w != 0 {
		goto cp
	}
	bv = o
	bw = c
	bx = 1184
	goto q
cm:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto ap
	}
	iT = m.G22
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = m.Env.PyErr_GivenExceptionMatches(m, dY, iU)
	a = m.M
	if iV != 0 {
		goto cq
	}
	f = c
	g = 1184
	goto a
ap:
	dZ = Fn11549(m, b0)
	a = m.M
	if dZ != 0 {
		o = dZ
		goto ao
	}
	f = c
	g = 1184
	goto a
cq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
cn:
	iZ = m.Env.PyObject_GetAttr(m, d, d0)
	a = m.M
	w = iZ
	goto co
cp:
	d2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+52))
	d4 = *(*int32)(unsafe.Add(a, uint32(d2)+56))
	if d4 == 0 {
		goto aq
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	if d5 == 0 {
		goto aq
	}
	i0 = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, o, w)
	a = m.M
	k = i0
ar:
	if k != 0 {
		goto cr
	}
	ac = w
	ad = o
	ae = 1184
	af = 0
	goto c
aq:
	if d3 == 0 {
		goto cs
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	if i1 != 0 {
		i2 = Fn11554(m, o, w)
		a = m.M
		k = i2
		goto ar
	}
cs:
	i3 = Fn11555(m, o, w)
	a = m.M
	k = i3
	goto ar
cr:
	d6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d6 {
		goto as
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d7
	if d7 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
as:
	d8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d8 {
		goto at
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d9
	if d9 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
at:
	ea = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ea {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ea + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	bs = m.Env.PyObject_VectorcallMethod(m, i5, b+112, int32(-2147483646), int32(0))
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eb {
		goto w
	}
	b1 = eb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b1
	if b1 != 0 {
		ed = b1
		goto cu
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ec {
		goto w
	}
	ed = ec
cu:
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ee
	if ee != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if bs == 0 {
		f = c
		g = 1184
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ef {
		e = bs
		goto b
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eg
	if eg != 0 {
		e = bs
		goto b
	}
	bC = bs
	goto l
au:
	an = h
	ao = 1181
	ap = 0
	goto f
cb:
	es = m.Env.PyErr_Occurred(m)
	a = m.M
	if es == 0 {
		goto cv
	}
	jb = m.G22
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = m.Env.PyErr_GivenExceptionMatches(m, es, jc)
	a = m.M
	if jd == 0 {
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	et = Fn11549(m, b3)
	a = m.M
	if et == 0 {
		goto au
	}
	t = et
	goto aj
cc:
	jh = m.Env.PyObject_GetAttr(m, d, eu)
	a = m.M
	ai = jh
	goto cd
ce:
	ji = *(*int32)(unsafe.Add(a, uint32(t)+4))
	jj = m.G12
	if ji == jj {
		goto cw
	}
	eA = b + 116
	aI = t
	aj = 0
	eB = -2147483647
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aj
	eC = 0
	u = Fn11533(m, aI, eA, eB, eC)
	a = m.M
	if aj == eC {
		goto x
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eD {
		goto x
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eE
	if eE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
x:
	eF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eF {
		goto av
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eG
	if eG != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
av:
	eH = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eH {
		goto aw
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eI
	if eI != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aw:
	aJ = 0
	if u == aJ {
		an = h
		ao = aH
		ap = aJ
		goto f
	}
	jk = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[330])))
	jl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(jl)+72))
	if eK == 0 {
		goto cy
	}
	jm = m.T0[eK].(func(*base.Module, int32, int32) int32)(m, d, eJ)
	a = m.M
	v = jm
cz:
	if v == 0 {
		ac = h
		ad = u
		ae = aH
		af = aJ
		goto c
	}
	eL = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[345])))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[346])))
	if eM < 1 {
		goto ax
	}
	jo = *(*int32)(unsafe.Add(a, uint32(bt)+16))
	if jo != 16 {
		goto ax
	}
	eN = m.G1
	eO = eM + -1
	*(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[346]))) = eO
	aK = *(*int32)(unsafe.Add(a, uint32(eN+1063716+eO<<2)+2680))
	hx = 0
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = hx
	*(*int64)(unsafe.Add(a, uint32(aK))) = hx
	jp = m.Env.PyObject_Init(m, aK, bt)
	a = m.M
	m.Env.PyObject_GC_Track(m, aK)
	a = m.M
	W = aK
cA:
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = v
	eT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eT {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = eT + 1
cB:
	jr = m.G2
	aL = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[332])))
	jt = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[347])))
	ju = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[334])))
	jv = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[335])))
	jw = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[336])))
	x = Fn11683(m, js, jr+6363, jt, W, ju, jv, jw)
	a = m.M
	if x == 0 {
		aM = W
		goto y
	}
	eU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eU {
		goto ay
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eV
	if eV != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ay:
	eW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eW {
		goto az
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eX
	if eX != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
az:
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(x)+60)))
	jy = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+60)) = uint8(jy)
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b7
	if jx == b7 {
		goto cC
	}
	jz = m.G1
	jA = m.G9
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	m.Env.PyErr_SetString(m, jB, jz+54900)
	a = m.M
	e2 = b7
cD:
	e3 = 0
	bF = h
	g8 = u
	g9 = x
	ha = e3
	hb = aH
	hc = e3
	hd = e2
	goto G
cw:
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ew {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = ew + 1
cE:
	ex = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < ex {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = ex + 1
cF:
	ey = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ey {
		goto aA
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ez
	if ez != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aA:
	eA = b + 112
	aI = b5
	aj = b6
	eB = 2
	goto cx
cy:
	jn = m.Env.PyObject_GetAttr(m, d, eJ)
	a = m.M
	v = jn
	goto cz
aB:
	aU = h
	aV = u
	aW = v
	aX = b8
	aY = 0
	aZ = aJ
	goto g
cG:
	e4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e4 {
		goto aC
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e5
	if e5 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aC:
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[331])))
	aN = m.Env.PyUnicode_Join(m, jF, ak)
	a = m.M
	if aN != 0 {
		goto cH
	}
	e6 = 0
	aU = h
	aV = u
	aW = ak
	aX = aH
	aY = e6
	aZ = e6
	goto g
cC:
	jC = m.G5
	jD = Fn11564(m, x, jC, b+112)
	a = m.M
	e1 = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+60)) = uint8(e1)
	ak = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ak != 0 {
		goto cG
	}
	e2 = e1
	goto cD
y:
	b8 = 1181
	eY = m.G1
	Fn11546(m, eY+32606, b8, eY+2541)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eZ {
		goto aB
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = e0
	if e0 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	aU = h
	aV = u
	aW = v
	aX = b8
	aY = 0
	aZ = aJ
	goto g
ax:
	jq = *(*int32)(unsafe.Add(a, uint32(bt)+152))
	eP = m.T0[jq].(func(*base.Module, int32, int32) int32)(m, bt, 0)
	a = m.M
	if eP != 0 {
		W = eP
		goto cA
	}
	eQ = m.G5
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < eR {
		aM = eQ
		goto y
	}
	eS = m.G5
	*(*int32)(unsafe.Add(a, uint32(eS))) = eR + 1
	aM = eS
	goto y
cH:
	e7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < e7 {
		goto aD
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = e8
	if e8 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	X = m.Env.PyObject_VectorcallMethod(m, jH, b+112, int32(-2147483645), int32(0))
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e9 {
		goto aE
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fa
	if fa != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aE:
	fb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fb {
		goto aF
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fc
	if fc != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aF:
	fd = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fd {
		goto aG
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fe
	if fe != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aG:
	if X == 0 {
		f = c
		g = 1180
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, uint32(X)+4))
	jI = m.G27
	if ff == jI {
		goto cI
	}
	jJ = m.G5
	if X != jJ {
		fg = m.G1
		jK = *(*int32)(unsafe.Add(a, uint32(ff)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = fg + 28075
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = jK
		jL = m.G15
		jM = *(*int32)(unsafe.Add(a, uint32(jL)))
		jN = m.Env.PyErr_Format(m, jM, fg+27530, b)
		a = m.M
		fj = 0
		fk = 1180
		fl = X
		goto ai
	}
cI:
	fh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fh {
		e = X
		goto b
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fi
	if fi == 0 {
		bC = X
		goto l
	}
	e = X
	goto b
bW:
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ft
	if ft != 0 {
		F = j
		G = c
		H = 0
		I = bq
		J = bu
		K = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	F = j
	G = c
	H = 0
	I = bq
	J = bu
	K = l
	goto e
bU:
	fz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fz {
		goto aH
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fA
	if fA != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aQ
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	Z = m.Env.PyObject_VectorcallMethod(m, j4, b+112, int32(-2147483646), int32(0))
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fB {
		goto aI
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fC
	if fC != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aI:
	fD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fD {
		goto aJ
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fE
	if fE != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aJ:
	if Z == 0 {
		f = c
		g = 1177
		goto a
	}
	fF = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	j5 = m.G27
	if fF == j5 {
		goto cJ
	}
	j6 = m.G5
	if Z != j6 {
		goto cK
	}
cJ:
	fG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fG {
		e = Z
		goto b
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fH
	if fH == 0 {
		bC = Z
		goto l
	}
	e = Z
	goto b
cK:
	fI = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(fF)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fI + 28075
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j7
	j8 = m.G15
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = m.Env.PyErr_Format(m, j9, fI+27530, b+16)
	a = m.M
	an = Z
	ao = 1177
	ap = 0
	goto f
bF:
	ke = m.Env.PyObject_GetAttr(m, d, fJ)
	a = m.M
	A = ke
	goto bG
bq:
	ki = m.Env.PyObject_GetAttr(m, A, fQ)
	a = m.M
	aa = ki
	goto br
bs:
	fS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fS {
		goto aK
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fT
	if fT != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aa
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cb
	i = Fn11533(m, z, b+116, -2147483647, cb)
	a = m.M
	if i == 0 {
		F = z
		G = c
		H = 0
		I = cb
		J = 1175
		K = aa
		goto e
	}
	fU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fU {
		goto aL
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fV
	if fV != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aL:
	fW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fW {
		goto aM
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fX
	if fX != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aM:
	cc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	kj = m.G27
	if cc != kj {
		goto cL
	}
	fY = *(*int32)(unsafe.Add(a, uint32(i)))
	if fY <= 1073741823 {
		goto cM
	}
	p = i
z:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kw = m.G27
	if ce != kw {
		goto cN
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f1 {
		B = c
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f1 + 1
	B = c
aN:
	cf = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = kK
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	f3 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	kL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	kM = *(*int32)(unsafe.Add(a, uint32(B)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	f5 = 25
	f6 = 31
	f7 = 2
	f8 = 7
	bB = Fn11728(m, b+112, 5, kL+kM+11, f4<<(uint(f5)%32)>>(uint(f6)%32)+int32(uint32(f4)>>(uint(f7)%32))&f8|(f3<<(uint(f5)%32)>>(uint(f6)%32)+int32(uint32(f3)>>(uint(f7)%32))&f8))
	a = m.M
	if bB != 0 {
		goto cO
	}
	f9 = 0
	g3 = B
	g4 = f9
	g5 = 1175
	g6 = p
	g7 = f9
	goto I
aO:
	if 1073741823 < cd {
		p = bz
		goto z
	}
	f0 = cd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = f0
	if f0 != 0 {
		p = bz
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	p = bz
	goto z
cL:
	kk = m.G26
	if cc != kk {
		goto cP
	}
	kl = m.G26
	km = *(*int32)(unsafe.Add(a, uint32(kl)+44))
	kn = m.T0[km].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	by = kn
aP:
	if by != 0 {
		goto cQ
	}
	an = i
	ao = 1175
	ap = 0
	goto f
cM:
	fZ = fY + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = fZ
	cd = fZ
	bz = i
	goto aO
cP:
	ko = m.G10
	if cc == ko {
		kp = m.G10
		kq = *(*int32)(unsafe.Add(a, uint32(kp)+44))
		kr = m.T0[kq].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		by = kr
		goto aP
	}
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[350])))
	ku = m.Env.PyObject_Format(m, i, kt)
	a = m.M
	by = ku
	goto aP
cQ:
	kv = *(*int32)(unsafe.Add(a, uint32(i)))
	cd = kv
	bz = by
	goto aO
cN:
	kx = m.G26
	if ce != kx {
		goto cR
	}
	ky = m.G26
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+44))
	kA = m.T0[kz].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	bA = kA
aQ:
	if bA != 0 {
		B = bA
		goto aN
	}
	f2 = 0
	bG = c
	bH = f2
	bI = f2
	bJ = 1175
	bK = p
	goto bf
cR:
	kB = m.G10
	if ce == kB {
		kC = m.G10
		kD = *(*int32)(unsafe.Add(a, uint32(kC)+44))
		kE = m.T0[kD].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		bA = kE
		goto aQ
	}
	kF = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[350])))
	kH = m.Env.PyObject_Format(m, c, kG)
	a = m.M
	bA = kH
	goto aQ
cO:
	ga = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ga {
		goto aR
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gb
	if gb != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aR:
	gc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gc {
		goto aS
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gd
	if gd != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aS:
	ge = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ge {
		e = bB
		goto b
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gf
	if gf != 0 {
		e = bB
		goto b
	}
	bC = bB
	goto l
bm:
	kQ = m.Env.PyObject_GetAttr(m, d, gg)
	a = m.M
	q = kQ
	goto bn
bo:
	kR = m.G18
	if q == kR {
		goto aT
	}
	kS = m.G17
	if q == kS {
		goto aT
	}
	kT = m.G5
	if q != kT {
		goto cS
	}
aT:
	kU = m.G18
	gk = base.B2i32(q == kU)
cT:
	gl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gl {
		goto aU
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gm
	if gm != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aU:
	if gk != 0 {
		goto cU
	}
	D = e
m:
	gN = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[321])))
	ci = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[351])))
	ls = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, lr, ci, ls)
	a = m.M
	if aS == 0 {
		goto cV
	}
	gO = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gO {
		E = aS
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = gO + 1
	E = aS
aV:
	lw = *(*int32)(unsafe.Add(a, uint32(E)+4))
	lx = m.G12
	if lw == lx {
		goto cW
	}
	am = 0
	aT = E
	gV = b + 96
	gW = -2147483647
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	gX = 0
	gY = Fn11533(m, aT, gV, gW, gX)
	a = m.M
	if am == gX {
		goto A
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gZ {
		goto A
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = g0
	if g0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
A:
	g1 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < g1 {
		goto aW
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = g2
	if g2 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aW:
	if gY != 0 {
		bk = gY
		bl = D
		goto D
	}
	f = D
	g = 1188
	goto a
cS:
	gj = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= gj {
		gk = gj
		goto cT
	}
	au = e
	av = q
	aw = 1186
	goto j
aX:
	bL = e
	bM = P
	bN = 1186
	goto bg
cU:
	kV = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[325])))
	kW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(kW)+72))
	if gp == 0 {
		goto cY
	}
	kX = m.T0[gp].(func(*base.Module, int32, int32) int32)(m, d, gn)
	a = m.M
	P = kX
cZ:
	if P != 0 {
		goto c0
	}
	f = e
	g = gi
	goto a
cY:
	kY = m.Env.PyObject_GetAttr(m, d, gn)
	a = m.M
	P = kY
	goto cZ
c0:
	gq = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[321])))
	cg = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[342])))
	k0 = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, kZ, cg, k0)
	a = m.M
	if aR == 0 {
		goto c1
	}
	gr = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gr {
		ab = aR
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = gr + 1
	ab = aR
aY:
	gu = Fn11685(m, P, ab)
	a = m.M
	if 0 <= gu {
		goto c2
	}
	bg = e
	bh = P
	bi = ab
	bj = 1186
	goto E
c1:
	gs = m.Env.PyErr_Occurred(m)
	a = m.M
	if gs == 0 {
		goto c3
	}
	k1 = m.G22
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	k3 = m.Env.PyErr_GivenExceptionMatches(m, gs, k2)
	a = m.M
	if k3 == 0 {
		goto aX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c3:
	gt = Fn11549(m, cg)
	a = m.M
	if gt == 0 {
		goto aX
	}
	ab = gt
	goto aY
c2:
	gv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gv {
		goto aZ
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gw
	if gw != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aZ:
	gx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gx {
		goto a0
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gy
	if gy != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a0:
	if gu != 0 {
		goto a1
	}
	k4 = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[330])))
	k5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(k5)+72))
	if gA == 0 {
		goto c4
	}
	k6 = m.T0[gA].(func(*base.Module, int32, int32) int32)(m, d, gz)
	a = m.M
	r = k6
c5:
	if r != 0 {
		goto c6
	}
	f = e
	g = 1186
	goto a
a1:
	ch = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lc = m.G27
	if ch != lc {
		goto c7
	}
	gG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gG {
		C = e
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gG + 1
	C = e
a2:
	gH = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lo
	lp = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = lp
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	lq = *(*int32)(unsafe.Add(a, uint32(C)+8))
	gI = *(*int32)(unsafe.Add(a, uint32(C)+16))
	bE = Fn11728(m, b+100, 3, lq+10, gI<<25>>31+int32(uint32(gI)>>2)&7)
	a = m.M
	if bE != 0 {
		goto c8
	}
	bg = e
	bh = 0
	bi = C
	bj = 1187
	goto E
c4:
	k7 = m.Env.PyObject_GetAttr(m, d, gz)
	a = m.M
	r = k7
	goto c5
c6:
	k8 = m.G18
	if r == k8 {
		goto a3
	}
	k9 = m.G17
	if r == k9 {
		goto a3
	}
	la = m.G5
	if r != la {
		goto c9
	}
a3:
	lb = m.G18
	gD = base.B2i32(r == lb)
da:
	gE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gE {
		goto a4
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gF
	if gF != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a4:
	if gD == 0 {
		goto a1
	}
	D = e
	goto m
c9:
	gB = 0
	gC = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if gB <= gC {
		gD = gC
		goto da
	}
	aq = e
	ar = gB
	as = r
	at = 1186
	goto i
c7:
	ld = m.G26
	if ch != ld {
		goto db
	}
	le = m.G26
	lf = *(*int32)(unsafe.Add(a, uint32(le)+44))
	lg = m.T0[lf].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bD = lg
a5:
	if bD != 0 {
		C = bD
		goto a2
	}
	f = e
	g = 1187
	goto a
db:
	lh = m.G10
	if ch == lh {
		li = m.G10
		lj = *(*int32)(unsafe.Add(a, uint32(li)+44))
		lk = m.T0[lj].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		bD = lk
		goto a5
	}
	ll = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[350])))
	ln = m.Env.PyObject_Format(m, e, lm)
	a = m.M
	bD = ln
	goto a5
c8:
	gJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gJ {
		goto a6
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gK
	if gK != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a6:
	gL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gL {
		D = bE
		goto m
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gM
	if gM != 0 {
		D = bE
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	D = bE
	goto m
cV:
	gP = m.Env.PyErr_Occurred(m)
	a = m.M
	if gP == 0 {
		goto a7
	}
	lt = m.G22
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	lv = m.Env.PyErr_GivenExceptionMatches(m, gP, lu)
	a = m.M
	if lv != 0 {
		goto dc
	}
	f = D
	g = 1188
	goto a
a7:
	gQ = Fn11549(m, ci)
	a = m.M
	if gQ != 0 {
		E = gQ
		goto aV
	}
	f = D
	g = 1188
	goto a
dc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a7
cW:
	cj = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(E)+12))
	gR = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < gR {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = gR + 1
dd:
	gS = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < gS {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = gS + 1
de:
	gT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gT {
		goto a8
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gU
	if gU != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a8:
	am = ck
	aT = cj
	gV = b + 92
	gW = 2
	goto cX
}
