//go:build !arm64 && !amd64

package p58

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p57"
	"unsafe"
)

func Fn312(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G10
	d = m.G9
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn2906(m *base.Module, l0 int32) int32 {
	a := m.M
	var gH, f, gI, cs, gJ, gK, gL, ct, cu, bh, bJ, cv, cw, cx, cy, cz int32
	var cA, bK, gM, gN, gO, gP, bL, cB, bM, cC, gQ, cD, bN, gR, cE, gS int32
	var cF, cG, cH, cI, cJ, cK, cL, bO, t, aE, cM, cN, bP, gT, gU, ao int32
	var bi, ae, gV, gW, cO, cP, gX, cQ, cR, bQ, aF, gY, gZ, bR, bj, bS int32
	var bT, bk, bl, bU, bm, bV, bW, g0, g1, cS, cT, bn, g2, bo, cU, cV int32
	var g3, cW, cX, aG, g4, C, cY, g5, cZ, g6, c0, g7, c1, g8, c2, g9 int32
	var c3, ha, c4, hb, c5, hc, c6, hd, c7, he, c8, c9, da, bX, bY, hf int32
	var hg, hh, db, bp, hi, dc, hj, dd, hk, hl, de, aH, df, dg, dh, di int32
	var hm, hn, dj, ho, hp, hq, hr, bZ, hs, ht, hu, hv, b0, hw, hx, dk int32
	var hy, hz, K, b1, hA, hB, hC, hD, hE, aI, ap, dl, dm, hF, hG, hH int32
	var dn, do, aJ, hI, hJ, aq, dp, hK, hL, hM, dq, dr, ds, hN, b2, dt int32
	var hO, af, du, hP, dv, ar, dw, hQ, hR, hS, dx, dy, dz, dA, b3, hT int32
	var L, hU, hV, ag, dB, hW, dC, as, dD, hX, hY, hZ, dE, dF, dG, dH int32
	var h0, h1, I, h2, h3, h4, h5, dI, dJ, dK, dL, dM, b4, h6, h7, b5 int32
	var h8, J, dN, dO, bq, dP, at, dQ, h9, ia, ib, dR, dS, au, dT, ic int32
	var id, ie, dU, dV, dW, dX, ig, ih, av, b6, ii, dY, ij, ah, dZ, aw int32
	var d0, d1, d2, d3, d4, br, d5, ik, il, im, d6, d7, in, io, ai, d8 int32
	var ip, iq, ax, ay, d9, ea, eb, ec, q, ed, ee, ef, p, eg, eh, aK int32
	var s, ei, ej, ek, ir, r, el, is, it, em, en, D, eo, ep, iu, iv int32
	var iw, b7, eq, ix, iy, iz, aL, iA, iB, iC, iD, N, iE, aM, iF, iG int32
	var iH, er, iI, iJ, es, et, eu, ev, iK, iL, aj, iM, ew, ex, iN, iO int32
	var iP, ey, ez, eA, eB, eC, eD, eE, eF, eG, bs, iQ, eH, iR, iS, b int32
	var aN, E, eI, eJ, iT, iU, iV, b8, eK, iW, iX, iY, aO, iZ, i0, i1 int32
	var i2, O, i3, aP, i4, i5, i6, eL, i7, i8, eM, eN, eO, eP, aQ, F int32
	var eQ, eR, i9, ja, jb, b9, eS, jc, jd, je, aR, jf, jg, jh, ji, P int32
	var jj, aS, jk, jl, jm, eT, jn, jo, eU, eV, eW, eX, bt, Q, ca, eY int32
	var jp, jq, jr, aT, js, jt, ju, jv, R, jw, aU, jx, jy, jz, eZ, jA int32
	var jB, e0, e1, e2, e3, bu, S, cb, e4, jC, jD, jE, aV, jF, jG, jH int32
	var jI, T, jJ, aW, jK, jL, jM, e5, jN, jO, e6, e7, e8, e9, bv, U int32
	var cc, fa, jP, jQ, jR, aX, jS, jT, jU, jV, V, jW, aY, jX, jY, jZ int32
	var fb, j0, j1, fc, fd, fe, ff, fg, j2, j3, fh, j4, ak, j5, fi, fj int32
	var j6, j7, j8, fk, fl, fm, fn, fo, bw, j9, fp, ka, kb, c, aZ, G int32
	var fq, fr, kc, kd, ke, cd, fs, kf, kg, kh, a0, ki, kj, kk, kl, W int32
	var km, a1, kn, ko, kp, ft, kq, kr, fu, fv, fw, fx, a2, H, fy, fz int32
	var ks, kt, ku, ce, fA, kv, kw, kx, a3, ky, kz, kA, kB, X, kC, a4 int32
	var kD, kE, kF, fB, kG, kH, fC, fD, fE, fF, bx, Y, cf, fG, kI, kJ int32
	var kK, a5, kL, kM, kN, kO, Z, kP, a6, kQ, kR, kS, fH, kT, kU, fI int32
	var fJ, fK, fL, by, aa, cg, fM, kV, kW, kX, a7, kY, kZ, k0, k1, ab int32
	var k2, a8, k3, k4, k5, fN, k6, k7, fO, fP, fQ, fR, bz, ac, ch, fS int32
	var k8, k9, la, a9, lb, lc, ld, le, ad, lf, ba, lg, lh, li, fT, lj int32
	var lk, fU, fV, fW, fX, fY, ll, lm, fZ, ln, al, lo, f0, f1, lp, lq int32
	var lr, f2, f3, f4, f5, az, f6, f7, ls, lt, lu, f8, f9, ga, gb, gc int32
	var gd, ge, k, l, n, o, ci, cj, ck, cl, cm, z, A, gf, bb, bc int32
	var bd, gg, gh, g, h, i, j, gi, u, B, v, w, x, y, gj, gk int32
	var gl, gm, aA, aB, aC, aD, bA, bB, bC, bD, gn, gp, be, bf, bg, bE int32
	var bF, bG, gq, gr, am, an, bH, gs, gt, gu, cn, gv, gw, lv, lw, lx int32
	var co, cp, gx, gy, gz, gA, gB, d, e, ly, gC, lz, lA, cq, gD, bI int32
	var lB, gE, gF, lC, lD, lE, lF, lG, lH, gG, cr int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gQ, iE, iM, i3, jj, jw, jJ, jW, j5, km, kC, kP, k2, lf, lo
	gH = m.G0
	f = gH - 256
	m.G0 = f
	gI = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[0])))
	if cs == 0 {
		goto aw
	}
	if cs != l0 {
		goto ax
	}
	cr = 0
z:
	m.G0 = f + 256
	return cr
aw:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ct {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ct + 1
ay:
	cu = m.G1
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[0]))) = l0
	bh = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[1]))) = bh
	bJ = 0
	if bh != 0 {
		goto az
	}
	d = bJ
	e = 1
a:
	ly = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[0])))
	if gC == 0 {
		goto aA
	}
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[1])))
	if d^1|base.B2i32(lA == 0) != 0 {
		bI = gC
		goto aB
	}
	cq = m.G1
	Fn2920(m, cq+14993, e, cq+1339)
	a = m.M
	gD = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[0])))
	if gD == 0 {
		goto h
	}
	bI = gD
aB:
	lB = m.G1
	*(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[0]))) = 0
	gE = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gE {
		goto h
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gF
	if gF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
h:
	lG = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[0])))
	if lH != 0 {
		goto aC
	}
	gG = -1
aD:
	cr = gG
	goto z
ax:
	gJ = m.G1
	gK = m.G6
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	m.Env.PyErr_SetString(m, gL, gJ+100170)
	a = m.M
	cr = -1
	goto z
az:
	cv = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cv {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cv + 1
aE:
	cw = m.G1
	cx = m.Env.PyImport_AddModuleRef(m, cw+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[2]))) = cx
	if cx == 0 {
		d = bJ
		e = 1
		goto a
	}
	cy = m.G1
	cz = m.Env.PyImport_AddModuleRef(m, cy+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[3]))) = cz
	if cz == 0 {
		d = bJ
		e = 1
		goto a
	}
	cA = 0
	bK = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[0])))
	gN = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[2])))
	gO = m.Env.PyObject_SetAttrString(m, gM, bK+84169, gN)
	a = m.M
	if !(cA <= gO) {
		d = cA
		e = 1
		goto a
	}
	gP = m.G7
	bL = *(*int32)(unsafe.Add(a, uint32(gP)))
	if bL&-65536 == 51314688 {
		goto aF
	}
	cB = 16
	*(*int32)(unsafe.Add(a, uint32(f+32))) = int32(uint32(bL) >> 24)
	*(*int32)(unsafe.Add(a, uint32(f+36))) = int32(uint32(bL)>>(uint(cB)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 64424509443
	bM = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bM + 14998
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = bM + 46433
	cC = f + 48
	gQ = m.Env.PyOS_snprintf(m, cC, int32(200), bM+68343, f+cB)
	a = m.M
	cD = 1
	bN = 0
	gR = m.Env.PyErr_WarnEx(m, bN, cC, cD)
	a = m.M
	if gR < bN {
		d = bN
		e = cD
		goto a
	}
aF:
	cE = 0
	gS = m.G1
	cF = m.Env.PyTuple_New(m, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[4]))) = cF
	if cF == 0 {
		d = cE
		e = 1
		goto a
	}
	cG = 0
	cH = m.G1
	cI = m.Env.PyBytes_FromStringAndSize(m, cH+104833, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[5]))) = cI
	if cI == 0 {
		d = cG
		e = 1
		goto a
	}
	cJ = 0
	cK = m.G1
	cL = m.Env.PyUnicode_FromStringAndSize(m, cK+104833, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[6]))) = cL
	if cL == 0 {
		d = cJ
		e = 1
		goto a
	}
	bO = 0
	t = m.Env.PyBytes_FromStringAndSize(m, bO, int32(3241))
	a = m.M
	if t == bO {
		d = bO
		e = 1
		goto a
	}
	aE = t + 16
	cM = 0
	cN = cM
	bP = cM
aG:
	gT = m.G1
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(gT+290080+bP))))
	ao = cN
	bi = gU | 65280
	ae = bP + 1
aH:
	if bi&1 == 0 {
		goto aI
	}
	gV = m.G1
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(gV+290080+ae))))
	*(*uint8)(unsafe.Add(a, uint32(aE+ao))) = uint8(gW)
	cO = 1
	bk = ao + cO
	bl = ae + cO
aJ:
	if 3241 <= uint32(bk) {
		goto aK
	}
	if bi&512 == 0 {
		cN = bk
		bP = bl
		goto aG
	}
	ao = bk
	bi = int32(uint32(bi) >> 1)
	ae = bl
	goto aH
aK:
	if bl != 1947 {
		goto aL
	}
	bU = 0
	bm = bU
	bV = bU
	bW = bU
aM:
	g0 = m.G1
	g1 = int32(*(*uint16)(unsafe.Add(a, uint32(g0+289728+bm))))
	cS = g1 & 2047
	cT = 0
	bn = m.Env.PyUnicode_DecodeUTF8(m, aE+bV, cS, cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = bn
	if bn == cT {
		bo = bn
		goto A
	}
	if uint32(bW) < 11 {
		bo = bn
		goto A
	}
	m.Env.PyUnicode_InternInPlace(m, f+48)
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, uint32(f)+48))
	bo = g2
A:
	if bo != 0 {
		goto aN
	}
	cU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cU {
		goto B
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cV
	if cV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	gB = 1
aO:
	d = 0
	e = gB
	goto a
aI:
	cP = ae + 2
	gX = m.G1
	cQ = gX + 290080 + ae
	cR = int32(*(*int8)(unsafe.Add(a, uint32(cQ))))
	bQ = cR & 255
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(cQ+1))))
	if cR <= -1 {
		goto aP
	}
	bR = cP
	bj = aF
	bS = bQ
C:
	bT = bj + 3
	if bT == 0 {
		goto aQ
	}
	base.MemoryCopy(m, aE+ao, aE+(ao-(bS+bj))+-3, bT)
aQ:
	bk = bT + ao
	bl = bR
	goto aJ
aP:
	if !(base.I32_extend8_s(aF) < 0) {
		bR = cP
		bj = aF & 31
		bS = aF<<2&384 + bQ
		goto C
	}
	gY = m.G1
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(gY+290080+ae+2))))
	bR = ae + 3
	bj = gZ
	bS = aF<<7&16256 + bQ
	goto C
D:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	d = gz
	e = gA
	goto a
aL:
	lv = m.G1
	lw = m.G6
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	m.Env.PyErr_SetString(m, lx, lv+67512)
	a = m.M
	co = 1
	cp = 0
	gx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gx {
		d = cp
		e = co
		goto a
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gy
	if gy != 0 {
		d = cp
		e = co
		goto a
	}
	gz = cp
	gA = co
	goto D
aR:
	aG = 0
	g4 = m.G1
	C = aE + cW
	cY = m.Env.PyBytes_FromStringAndSize(m, C, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[7]))) = cY
	if cY == aG {
		goto e
	}
	g5 = m.G1
	cZ = m.Env.PyBytes_FromStringAndSize(m, C, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[8]))) = cZ
	if cZ == 0 {
		goto e
	}
	g6 = m.G1
	c0 = m.Env.PyBytes_FromStringAndSize(m, C+1, int32(29))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[9]))) = c0
	if c0 == 0 {
		goto e
	}
	g7 = m.G1
	c1 = m.Env.PyBytes_FromStringAndSize(m, C+30, int32(25))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[10]))) = c1
	if c1 == 0 {
		goto e
	}
	g8 = m.G1
	c2 = m.Env.PyBytes_FromStringAndSize(m, C+55, int32(71))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[11]))) = c2
	if c2 == 0 {
		goto e
	}
	g9 = m.G1
	c3 = m.Env.PyBytes_FromStringAndSize(m, C+126, int32(72))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[12]))) = c3
	if c3 == 0 {
		goto e
	}
	ha = m.G1
	c4 = m.Env.PyBytes_FromStringAndSize(m, C+198, int32(146))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[13]))) = c4
	if c4 == 0 {
		goto e
	}
	hb = m.G1
	c5 = m.Env.PyBytes_FromStringAndSize(m, C+344, int32(180))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[14]))) = c5
	if c5 == 0 {
		goto e
	}
	hc = m.G1
	c6 = m.Env.PyBytes_FromStringAndSize(m, C+524, int32(22))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[15]))) = c6
	if c6 == 0 {
		goto e
	}
	hd = m.G1
	c7 = m.Env.PyBytes_FromStringAndSize(m, C+546, int32(24))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[16]))) = c7
	if c7 == 0 {
		goto e
	}
	he = m.G1
	c8 = m.Env.PyBytes_FromStringAndSize(m, C+570, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[17]))) = c8
	if c8 == 0 {
		goto e
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c9 {
		goto E
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = da
	if da != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	bX = 136
aS:
	bY = 1
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf+900516+bX)))
	hh = m.Env.PyObject_Hash(m, hg)
	a = m.M
	if hh == -1 {
		gB = bY
		goto aO
	}
	db = bX + 4
	if db != 520 {
		bX = db
		goto aS
	}
	bp = 0
	hi = m.G1
	dc = m.Env.PyLong_FromLong(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[18]))) = dc
	if dc == bp {
		d = bp
		e = bY
		goto a
	}
	hj = m.G1
	dd = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[19]))) = dd
	if dd == 0 {
		d = bp
		e = bY
		goto a
	}
	hk = m.Env.PyErr_Occurred(m)
	a = m.M
	if hk != 0 {
		goto f
	}
	hl = m.G8
	*(*int32)(unsafe.Add(a, uint32(f))) = hl
	de = 1
	aH = m.Env.PyTuple_Pack(m, de, f)
	a = m.M
	if aH == 0 {
		goto aT
	}
	df = m.G1
	dg = Fn2907(m, 0, df+722240, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[20]))) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dh {
		dj = dg
		goto aU
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = di
	if di != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aV:
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[20])))
	dj = hn
aU:
	if dj != 0 {
		goto F
	}
aT:
	ho = m.Env.PyErr_Occurred(m)
	a = m.M
	if ho == 0 {
		goto F
	}
	d = de
	e = 1
	goto a
aN:
	g3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(g3+900516+bm+136))) = bo
	cW = bV + cS
	cX = bW + 1
	if cX != 85 {
		bm = bm + 4
		bV = cW
		bW = cX
		goto aM
	}
	goto aR
e:
	cn = 1
	gv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gv {
		d = aG
		e = cn
		goto a
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gw
	if gw == 0 {
		gz = aG
		gA = cn
		goto D
	}
	d = aG
	e = cn
	goto a
f:
	gu = 1
	d = gu
	e = gu
	goto a
F:
	hp = m.Env.PyErr_Occurred(m)
	a = m.M
	if hp != 0 {
		goto f
	}
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[21])))
	if hr == 0 {
		goto aW
	}
	bZ = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[0])))
	ht = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[22])))
	hu = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[23])))
	hv = m.Env.PyObject_SetAttr(m, hs, ht, hu)
	a = m.M
	if hv < 0 {
		goto f
	}
aW:
	b0 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if b0 == 0 {
		goto f
	}
	hw = m.G1
	hx = m.Env.PyDict_GetItemString(m, b0, hw+14998)
	a = m.M
	if hx != 0 {
		goto aX
	}
	dk = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[0])))
	hz = m.Env.PyDict_SetItemString(m, b0, dk+14998, hy)
	a = m.M
	if hz < 0 {
		goto f
	}
aX:
	K = m.G1
	b1 = m.G11
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[24]))) = b1
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[25]))) = b1
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[26]))) = b1
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[27]))) = K + 900984
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[28]))) = K + 900940
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[29]))) = K + 900932
	hA = Fn2908(m)
	a = m.M
	if hA < 0 {
		goto f
	}
	hB = Fn2909(m)
	a = m.M
	if hB < 0 {
		goto f
	}
	hC = Fn2910(m)
	a = m.M
	if hC < 0 {
		goto f
	}
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[30])))
	aI = 0
	ap = Fn2911(m, hE, aI, aI, aI, aI)
	a = m.M
	if ap == aI {
		goto f
	}
	dl = 0
	dm = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[1])))
	hG = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[30])))
	hH = m.Env.PyDict_SetItem(m, hF, hG, ap)
	a = m.M
	if hH < dl {
		gg = ap
		gh = dl
		goto G
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dn {
		goto H
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = do
	if do != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
H:
	aJ = 0
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[31])))
	aq = Fn2911(m, hJ, aJ, aJ, aJ, aJ)
	a = m.M
	if aq != 0 {
		goto aY
	}
	d = 1
	e = 2
	goto a
k:
	bH = 1
	if an == 0 {
		d = bH
		e = am
		goto a
	}
	gs = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gs {
		d = bH
		e = am
		goto a
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gt
	if gt != 0 {
		d = bH
		e = am
		goto a
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	d = bH
	e = am
	goto a
I:
	gq = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gq {
		am = bE
		an = bF
		goto k
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gr
	if gr != 0 {
		am = bE
		an = bF
		goto k
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	am = bE
	an = bF
	goto k
l:
	if bg == 0 {
		am = be
		an = bf
		goto k
	}
	bE = be
	bF = bf
	bG = bg
	goto I
J:
	gn = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gn {
		be = bA
		bf = bB
		bg = bC
		goto l
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gp
	if gp != 0 {
		be = bA
		bf = bB
		bg = bC
		goto l
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	be = bA
	bf = bB
	bg = bC
	goto l
i:
	if aD == 0 {
		be = aA
		bf = aB
		bg = aC
		goto l
	}
	bA = aA
	bB = aB
	bC = aC
	bD = aD
	goto J
g:
	gj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gj {
		goto K
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gk
	if gk != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
K:
	if v == 0 {
		aA = u
		aB = w
		aC = x
		aD = y
		goto i
	}
	gl = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gl {
		aA = u
		aB = w
		aC = x
		aD = y
		goto i
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gm
	if gm != 0 {
		aA = u
		aB = w
		aC = x
		aD = y
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	aA = u
	aB = w
	aC = x
	aD = y
	goto i
b:
	gi = 0
	u = g
	B = h
	v = gi
	w = i
	x = j
	y = gi
	goto g
G:
	g = 1
	h = gg
	i = gh
	j = 0
	goto b
aY:
	dp = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[1])))
	hL = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[31])))
	hM = m.Env.PyDict_SetItem(m, hK, hL, aq)
	a = m.M
	if !(0 <= hM) {
		g = 2
		h = aq
		i = aJ
		j = 0
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dq {
		goto L
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dr
	if dr != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
L:
	ds = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = hN
	b2 = 0
	dt = 1
	hO = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[33])))
	af = Fn2911(m, hO, f+48, dt, b2, b2)
	a = m.M
	if af == 0 {
		d = dt
		e = 3
		goto a
	}
	du = 3
	hP = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[32])))
	ar = Fn2912(m, af, dv)
	a = m.M
	if ar == 0 {
		bb = du
		bc = af
		bd = b2
		goto j
	}
	dw = 0
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[1])))
	hS = m.Env.PyDict_SetItem(m, hR, dv, ar)
	a = m.M
	if hS < dw {
		k = du
		l = af
		n = ar
		o = dw
		goto c
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dx {
		goto M
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dy
	if dy != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ar)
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
	b3 = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = hT
	L = 1
	hU = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[35])))
	hV = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[36])))
	ag = Fn2911(m, hU, f+48, L, hV, L)
	a = m.M
	if ag != 0 {
		goto aZ
	}
	d = L
	e = 5
	goto a
j:
	g = bb
	h = bc
	i = bd
	j = 0
	goto b
d:
	gf = 0
	g = z
	h = A
	i = gf
	j = gf
	goto b
n:
	u = ci
	B = cj
	v = ck
	w = cl
	x = cm
	y = 0
	goto g
c:
	ci = k
	cj = l
	ck = n
	cl = o
	cm = 0
	goto n
aZ:
	dB = 5
	hW = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[34])))
	as = Fn2912(m, ag, dC)
	a = m.M
	if as == 0 {
		z = dB
		A = ag
		goto d
	}
	dD = 0
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[1])))
	hZ = m.Env.PyDict_SetItem(m, hY, dC, as)
	a = m.M
	if hZ < dD {
		k = dB
		l = ag
		n = as
		o = dD
		goto c
	}
	dE = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dE {
		goto O
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dF
	if dF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
O:
	dG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dG {
		goto P
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dH
	if dH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
P:
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[32])))
	I = Fn2913(m, h1)
	a = m.M
	if I == 0 {
		d = L
		e = 7
		goto a
	}
	h2 = m.G9
	if I == h2 {
		goto Q
	}
	h3 = m.G10
	if I == h3 {
		goto Q
	}
	h4 = m.G5
	if I != h4 {
		goto a0
	}
Q:
	h5 = m.G9
	dK = base.B2i32(I == h5)
a1:
	dL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dL {
		goto R
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dM
	if dM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
R:
	if dK == 0 {
		goto m
	}
	b4 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = h7
	b5 = 0
	h8 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[33])))
	J = Fn2911(m, h8, f+48, 2, b5, b5)
	a = m.M
	if J != 0 {
		goto a2
	}
	d = L
	e = 8
	goto a
a0:
	dI = 0
	dJ = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if dI <= dJ {
		dK = dJ
		goto a1
	}
	g = 7
	h = I
	i = dI
	j = 0
	goto b
S:
	ge = 0
	u = ga
	B = gb
	v = ge
	w = gc
	x = ge
	y = gd
	goto g
m:
	eG = 0
	bs = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[4])))
	eH = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[39])))
	iR = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[40])))
	iS = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[41])))
	b = Fn2917(m, eG, iQ, eH, eH, iR, iS)
	a = m.M
	if b != 0 {
		goto a3
	}
	d = L
	e = 21
	goto a
a2:
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[38])))
	bq = 8
	dP = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[37])))
	at = Fn2912(m, J, dP)
	a = m.M
	if at == 0 {
		bb = bq
		bc = J
		bd = b5
		goto j
	}
	dQ = 0
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[1])))
	ib = m.Env.PyDict_SetItem(m, ia, dP, at)
	a = m.M
	if ib < dQ {
		k = bq
		l = J
		n = at
		o = dQ
		goto c
	}
	dR = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dR {
		goto T
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dS
	if dS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
T:
	au = Fn2912(m, J, dO)
	a = m.M
	if au == 0 {
		z = bq
		A = J
		goto d
	}
	dT = 0
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[1])))
	ie = m.Env.PyDict_SetItem(m, id, dO, au)
	a = m.M
	if ie < dT {
		k = bq
		l = J
		n = au
		o = dT
		goto c
	}
	dU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dU {
		goto U
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dV
	if dV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
U:
	dW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dW {
		goto V
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dX
	if dX != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
V:
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[38])))
	av = Fn2913(m, ih)
	a = m.M
	if av == 0 {
		d = L
		e = 10
		goto a
	}
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = b6
	ii = m.G9
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = ii
	dY = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = ij
	ah = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[43])))
	if ah == b6 {
		d4 = av
		goto a4
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dZ {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dZ + 1
a5:
	aw = m.Env.PyObject_Vectorcall(m, av, f+52, int32(-2147483647), ah)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d0 {
		goto W
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = d1
	if d1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
W:
	d2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d2 {
		goto X
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = d3
	if d3 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
X:
	if aw != 0 {
		goto a6
	}
	d4 = 0
a4:
	aA = 10
	aB = 0
	aC = b6
	aD = d4
	goto i
a6:
	br = 0
	d5 = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[1])))
	il = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[42])))
	im = m.Env.PyDict_SetItem(m, ik, il, aw)
	a = m.M
	if !(br <= im) {
		g = 10
		h = aw
		i = br
		j = 0
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d6 {
		goto Y
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d7
	if d7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
Y:
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[37])))
	ai = Fn2913(m, io)
	a = m.M
	if ai == 0 {
		d = L
		e = 12
		goto a
	}
	d8 = 12
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[42])))
	ax = Fn2913(m, iq)
	a = m.M
	if ax == 0 {
		bb = d8
		bc = ai
		bd = br
		goto j
	}
	ay = Fn2914(m, ai, ax)
	a = m.M
	if ay == 0 {
		ga = d8
		gb = ai
		gc = br
		gd = ax
		goto S
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d9 {
		goto Z
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ea
	if ea != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Z:
	eb = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eb {
		goto aa
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ec
	if ec != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ay
	q = m.Env.PyTuple_FromArray(m, f+48, int32(1))
	a = m.M
	if q == 0 {
		bE = 12
		bF = 0
		bG = ay
		goto I
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ed {
		goto ab
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ee
	if ee != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ab:
	ef = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ef {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ef + 1
a7:
	p = Fn2915(m, q)
	a = m.M
	if p == 0 {
		bA = 12
		bB = 0
		bC = q
		bD = q
		goto J
	}
	eg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eg {
		goto ac
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eh
	if eh != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ac:
	aK = 12
	s = Fn2916(m, p)
	a = m.M
	if s == 0 {
		ga = aK
		gb = p
		gc = 0
		gd = q
		goto S
	}
	ei = 0
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[44])))
	ir = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[40])))
	r = Fn2917(m, s, p, ek, ek, ir, ei)
	a = m.M
	if r == 0 {
		u = aK
		B = p
		v = 0
		w = ei
		x = s
		y = q
		goto g
	}
	if p == q {
		goto a8
	}
	el = 0
	is = m.G1
	it = m.Env.PyDict_SetItemString(m, r, is+84701, q)
	a = m.M
	if it < el {
		u = aK
		B = p
		v = r
		w = el
		x = s
		y = q
		goto g
	}
a8:
	em = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < em {
		goto ad
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = en
	if en != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ad:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		ci = 13
		cj = p
		ck = r
		cl = 0
		cm = s
		goto n
	}
	eo = 0
	ep = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[45])))
	iv = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[42])))
	iw = m.Env.PyDict_SetItem(m, D, iu, iv)
	a = m.M
	if !(eo <= iw) {
		u = 13
		B = p
		v = r
		w = eo
		x = s
		y = D
		goto g
	}
	b7 = 0
	eq = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[46])))
	iy = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[47])))
	iz = m.Env.PyDict_SetItem(m, D, ix, iy)
	a = m.M
	if !(b7 <= iz) {
		u = 13
		B = p
		v = r
		w = b7
		x = s
		y = D
		goto g
	}
	aL = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[48])))
	iB = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[40])))
	iC = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[1])))
	iD = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[49])))
	N = Fn2918(m, aL+722064, iA, iB, iC, iD)
	a = m.M
	if N == 0 {
		u = 13
		B = p
		v = r
		w = b7
		x = s
		y = D
		goto g
	}
	iE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+76)) = D
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aM {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aM + 1
	if aM == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aM
	if aM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	iF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	iG = m.G11
	iH = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[50])))
	if iF != iG {
		goto a9
	}
	iI = m.Env.PyDict_SetItem(m, r, er, N)
	a = m.M
	es = iI
ba:
	et = 0
	if et <= es {
		goto bb
	}
	u = 13
	B = p
	v = r
	w = N
	x = s
	y = et
	goto g
a9:
	iJ = m.Env.PyObject_SetItem(m, r, er, N)
	a = m.M
	es = iJ
	goto ba
bb:
	eu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eu {
		goto ae
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ev
	if ev != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ae:
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[44])))
	aj = Fn2919(m, s, iL, p, r)
	a = m.M
	if aj == 0 {
		ci = aK
		cj = p
		ck = r
		cl = 0
		cm = s
		goto n
	}
	iM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	ew = 0
	ex = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[1])))
	iO = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[44])))
	iP = m.Env.PyDict_SetItem(m, iN, iO, aj)
	a = m.M
	if iP < ew {
		u = aK
		B = p
		v = r
		w = aj
		x = s
		y = ew
		goto g
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ey {
		goto af
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ez
	if ez != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
af:
	eA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eA {
		goto ag
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eB
	if eB != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ag:
	eC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eC {
		goto ah
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eD
	if eD != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ah:
	eE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eE {
		goto m
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eF
	if eF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto m
a3:
	aN = 50
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		bb = aN
		bc = b
		bd = eG
		goto j
	}
	eI = 0
	eJ = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[51])))
	iU = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[52])))
	iV = m.Env.PyDict_SetItem(m, E, iT, iU)
	a = m.M
	if iV < eI {
		g = aN
		h = b
		i = eI
		j = E
		goto b
	}
	b8 = 0
	eK = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[46])))
	iX = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[53])))
	iY = m.Env.PyDict_SetItem(m, E, iW, iX)
	a = m.M
	if iY < b8 {
		g = aN
		h = b
		i = b8
		j = E
		goto b
	}
	aO = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[54])))
	i0 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[40])))
	i1 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[1])))
	i2 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[55])))
	O = Fn2918(m, aO+722080, iZ, i0, i1, i2)
	a = m.M
	if O == 0 {
		g = aN
		h = b
		i = b8
		j = E
		goto b
	}
	i3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+76)) = E
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aP {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aP + 1
	if aP == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aP
	if aP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
p:
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i5 = m.G11
	i6 = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[56])))
	if i4 != i5 {
		goto bc
	}
	i7 = m.Env.PyDict_SetItem(m, b, eL, O)
	a = m.M
	eM = i7
bd:
	eN = 0
	if eM < eN {
		k = aN
		l = b
		n = O
		o = eN
		goto c
	}
	eO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eO {
		goto ai
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eP
	if eP != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ai:
	aQ = 54
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		z = aQ
		A = b
		goto d
	}
	eQ = 0
	eR = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[57])))
	ja = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[58])))
	jb = m.Env.PyDict_SetItem(m, F, i9, ja)
	a = m.M
	if jb < eQ {
		k = aQ
		l = b
		n = F
		o = eQ
		goto c
	}
	b9 = 0
	eS = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[46])))
	jd = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[59])))
	je = m.Env.PyDict_SetItem(m, F, jc, jd)
	a = m.M
	if je < b9 {
		k = aQ
		l = b
		n = F
		o = b9
		goto c
	}
	aR = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[60])))
	jg = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[40])))
	jh = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[1])))
	ji = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[61])))
	P = Fn2918(m, aR+722096, jf, jg, jh, ji)
	a = m.M
	if P == 0 {
		k = aQ
		l = b
		n = F
		o = b9
		goto c
	}
	jj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+76)) = F
	aS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aS {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aS + 1
	if aS == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aS
	if aS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	jk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jl = m.G11
	jm = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[50])))
	if jk != jl {
		goto be
	}
	jn = m.Env.PyDict_SetItem(m, b, eT, P)
	a = m.M
	eU = jn
bf:
	eV = 0
	if eU < eV {
		g = aQ
		h = b
		i = eV
		j = P
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eW {
		goto aj
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eX
	if eX != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aj:
	bt = 90
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q == 0 {
		z = bt
		A = b
		goto d
	}
	ca = 0
	eY = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[46])))
	jq = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[53])))
	jr = m.Env.PyDict_SetItem(m, Q, jp, jq)
	a = m.M
	if jr < ca {
		g = bt
		h = b
		i = ca
		j = Q
		goto b
	}
	aT = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[62])))
	jt = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[40])))
	ju = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[1])))
	jv = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[63])))
	R = Fn2918(m, aT+722112, js, jt, ju, jv)
	a = m.M
	if R == 0 {
		g = bt
		h = b
		i = ca
		j = Q
		goto b
	}
	jw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+76)) = Q
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aU {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aU + 1
	if aU == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aU
	if aU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
r:
	jx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jy = m.G11
	jz = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[64])))
	if jx != jy {
		goto bg
	}
	jA = m.Env.PyDict_SetItem(m, b, eZ, R)
	a = m.M
	e0 = jA
bh:
	e1 = 0
	if e0 < e1 {
		k = bt
		l = b
		n = R
		o = e1
		goto c
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < e2 {
		goto ak
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = e3
	if e3 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ak:
	bu = 97
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		z = bu
		A = b
		goto d
	}
	cb = 0
	e4 = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[46])))
	jD = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[53])))
	jE = m.Env.PyDict_SetItem(m, S, jC, jD)
	a = m.M
	if jE < cb {
		k = bu
		l = b
		n = S
		o = cb
		goto c
	}
	aV = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[65])))
	jG = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[40])))
	jH = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[1])))
	jI = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[66])))
	T = Fn2918(m, aV+722128, jF, jG, jH, jI)
	a = m.M
	if T == 0 {
		k = bu
		l = b
		n = S
		o = cb
		goto c
	}
	jJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+76)) = S
	aW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aW {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aW + 1
	if aW == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aW
	if aW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
s:
	jK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jL = m.G11
	jM = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[67])))
	if jK != jL {
		goto bi
	}
	jN = m.Env.PyDict_SetItem(m, b, e5, T)
	a = m.M
	e6 = jN
bj:
	e7 = 0
	if e6 < e7 {
		g = bu
		h = b
		i = e7
		j = T
		goto b
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e8 {
		goto al
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e9
	if e9 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
al:
	bv = 114
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		z = bv
		A = b
		goto d
	}
	cc = 0
	fa = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[46])))
	jQ = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[68])))
	jR = m.Env.PyDict_SetItem(m, U, jP, jQ)
	a = m.M
	if jR < cc {
		g = bv
		h = b
		i = cc
		j = U
		goto b
	}
	aX = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[69])))
	jT = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[40])))
	jU = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[1])))
	jV = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[70])))
	V = Fn2918(m, aX+722144, jS, jT, jU, jV)
	a = m.M
	if V == 0 {
		g = bv
		h = b
		i = cc
		j = U
		goto b
	}
	jW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+76)) = U
	aY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aY {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aY + 1
	if aY == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aY
	if aY != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
t:
	jX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jY = m.G11
	jZ = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[71])))
	if jX != jY {
		goto bk
	}
	j0 = m.Env.PyDict_SetItem(m, b, fb, V)
	a = m.M
	fc = j0
bl:
	fd = 0
	if fc < fd {
		k = bv
		l = b
		n = V
		o = fd
		goto c
	}
	fe = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fe {
		goto am
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ff
	if ff != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
am:
	fg = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[4])))
	j3 = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[39])))
	fh = 21
	j4 = m.G8
	ak = Fn2919(m, j4, j3, j2, b)
	a = m.M
	if ak == 0 {
		z = fh
		A = b
		goto d
	}
	j5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	fi = 0
	fj = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[1])))
	j7 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[39])))
	j8 = m.Env.PyDict_SetItem(m, j6, j7, ak)
	a = m.M
	if j8 < fi {
		k = fh
		l = b
		n = ak
		o = fi
		goto c
	}
	fk = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fk {
		goto an
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fl
	if fl != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
an:
	fm = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fm {
		goto ao
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fn
	if fn != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ao:
	fo = 0
	bw = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[4])))
	fp = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[72])))
	ka = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[40])))
	kb = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[73])))
	c = Fn2917(m, fo, j9, fp, fp, ka, kb)
	a = m.M
	if c != 0 {
		goto bm
	}
	d = L
	e = 118
	goto a
bc:
	i8 = m.Env.PyObject_SetItem(m, b, eL, O)
	a = m.M
	eM = i8
	goto bd
be:
	jo = m.Env.PyObject_SetItem(m, b, eT, P)
	a = m.M
	eU = jo
	goto bf
bg:
	jB = m.Env.PyObject_SetItem(m, b, eZ, R)
	a = m.M
	e0 = jB
	goto bh
bi:
	jO = m.Env.PyObject_SetItem(m, b, e5, T)
	a = m.M
	e6 = jO
	goto bj
bk:
	j1 = m.Env.PyObject_SetItem(m, b, fb, V)
	a = m.M
	fc = j1
	goto bl
bm:
	aZ = 128
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		bb = aZ
		bc = c
		bd = fo
		goto j
	}
	fq = 0
	fr = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[51])))
	kd = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[52])))
	ke = m.Env.PyDict_SetItem(m, G, kc, kd)
	a = m.M
	if ke < fq {
		k = aZ
		l = c
		n = G
		o = fq
		goto c
	}
	cd = 0
	fs = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[46])))
	kg = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[53])))
	kh = m.Env.PyDict_SetItem(m, G, kf, kg)
	a = m.M
	if kh < cd {
		k = aZ
		l = c
		n = G
		o = cd
		goto c
	}
	a0 = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[74])))
	kj = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[40])))
	kk = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[1])))
	kl = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[75])))
	W = Fn2918(m, a0+722160, ki, kj, kk, kl)
	a = m.M
	if W == 0 {
		k = aZ
		l = c
		n = G
		o = cd
		goto c
	}
	km = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+76)) = G
	a1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a1 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a1 + 1
	if a1 == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a1
	if a1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
u:
	kn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ko = m.G11
	kp = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[56])))
	if kn != ko {
		goto bn
	}
	kq = m.Env.PyDict_SetItem(m, c, ft, W)
	a = m.M
	fu = kq
bo:
	fv = 0
	if fu < fv {
		g = aZ
		h = c
		i = fv
		j = W
		goto b
	}
	fw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fw {
		goto ap
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fx
	if fx != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ap:
	a2 = 132
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		z = a2
		A = c
		goto d
	}
	fy = 0
	fz = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[57])))
	kt = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[58])))
	ku = m.Env.PyDict_SetItem(m, H, ks, kt)
	a = m.M
	if ku < fy {
		g = a2
		h = c
		i = fy
		j = H
		goto b
	}
	ce = 0
	fA = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[46])))
	kw = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[59])))
	kx = m.Env.PyDict_SetItem(m, H, kv, kw)
	a = m.M
	if kx < ce {
		g = a2
		h = c
		i = ce
		j = H
		goto b
	}
	a3 = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[76])))
	kz = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[40])))
	kA = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[1])))
	kB = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[77])))
	X = Fn2918(m, a3+722176, ky, kz, kA, kB)
	a = m.M
	if X == 0 {
		g = a2
		h = c
		i = ce
		j = H
		goto b
	}
	kC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = H
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a4 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a4 + 1
	if a4 == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a4
	if a4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
v:
	kD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kE = m.G11
	kF = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[50])))
	if kD != kE {
		goto bp
	}
	kG = m.Env.PyDict_SetItem(m, c, fB, X)
	a = m.M
	fC = kG
bq:
	fD = 0
	if fC < fD {
		k = a2
		l = c
		n = X
		o = fD
		goto c
	}
	fE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fE {
		goto aq
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fF
	if fF != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aq:
	bx = 159
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		z = bx
		A = c
		goto d
	}
	cf = 0
	fG = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[46])))
	kJ = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[53])))
	kK = m.Env.PyDict_SetItem(m, Y, kI, kJ)
	a = m.M
	if kK < cf {
		k = bx
		l = c
		n = Y
		o = cf
		goto c
	}
	a5 = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[78])))
	kM = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[40])))
	kN = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[1])))
	kO = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[79])))
	Z = Fn2918(m, a5+722192, kL, kM, kN, kO)
	a = m.M
	if Z == 0 {
		k = bx
		l = c
		n = Y
		o = cf
		goto c
	}
	kP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+76)) = Y
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a6 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a6 + 1
	if a6 == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a6
	if a6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
w:
	kQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kR = m.G11
	kS = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[64])))
	if kQ != kR {
		goto br
	}
	kT = m.Env.PyDict_SetItem(m, c, fH, Z)
	a = m.M
	fI = kT
bs:
	fJ = 0
	if fI < fJ {
		g = bx
		h = c
		i = fJ
		j = Z
		goto b
	}
	fK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fK {
		goto ar
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fL
	if fL != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ar:
	by = 166
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		z = by
		A = c
		goto d
	}
	cg = 0
	fM = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[46])))
	kW = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[53])))
	kX = m.Env.PyDict_SetItem(m, aa, kV, kW)
	a = m.M
	if kX < cg {
		g = by
		h = c
		i = cg
		j = aa
		goto b
	}
	a7 = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[80])))
	kZ = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[40])))
	k0 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[1])))
	k1 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[81])))
	ab = Fn2918(m, a7+722208, kY, kZ, k0, k1)
	a = m.M
	if ab == 0 {
		g = by
		h = c
		i = cg
		j = aa
		goto b
	}
	k2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+76)) = aa
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a8 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a8 + 1
	if a8 == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a8
	if a8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
x:
	k3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k4 = m.G11
	k5 = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[67])))
	if k3 != k4 {
		goto bt
	}
	k6 = m.Env.PyDict_SetItem(m, c, fN, ab)
	a = m.M
	fO = k6
bu:
	fP = 0
	if fO < fP {
		k = by
		l = c
		n = ab
		o = fP
		goto c
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fQ {
		goto as
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fR
	if fR != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
as:
	bz = 184
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		z = bz
		A = c
		goto d
	}
	ch = 0
	fS = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[46])))
	k9 = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[68])))
	la = m.Env.PyDict_SetItem(m, ac, k8, k9)
	a = m.M
	if la < ch {
		k = bz
		l = c
		n = ac
		o = ch
		goto c
	}
	a9 = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[82])))
	lc = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[40])))
	ld = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[1])))
	le = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[83])))
	ad = Fn2918(m, a9+722224, lb, lc, ld, le)
	a = m.M
	if ad == 0 {
		k = bz
		l = c
		n = ac
		o = ch
		goto c
	}
	lf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+76)) = ac
	ba = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ba {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ba + 1
	if ba == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ba
	if ba != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
y:
	lg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lh = m.G11
	li = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[71])))
	if lg != lh {
		goto bv
	}
	lj = m.Env.PyDict_SetItem(m, c, fT, ad)
	a = m.M
	fU = lj
bw:
	fV = 0
	if fU < fV {
		g = bz
		h = c
		i = fV
		j = ad
		goto b
	}
	fW = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fW {
		goto at
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fX
	if fX != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
at:
	fY = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[4])))
	lm = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[72])))
	fZ = 118
	ln = m.G8
	al = Fn2919(m, ln, lm, ll, c)
	a = m.M
	if al == 0 {
		z = fZ
		A = c
		goto d
	}
	lo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	f0 = 0
	f1 = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[1])))
	lq = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[72])))
	lr = m.Env.PyDict_SetItem(m, lp, lq, al)
	a = m.M
	if lr < f0 {
		g = fZ
		h = c
		i = f0
		j = al
		goto b
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < f2 {
		goto au
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = f3
	if f3 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
au:
	f4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f4 {
		goto av
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f5
	if f5 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
av:
	az = m.Env.PyDict_New(m)
	a = m.M
	if az == 0 {
		goto f
	}
	f6 = 0
	f7 = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[1])))
	lt = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[84])))
	lu = m.Env.PyDict_SetItem(m, ls, lt, az)
	a = m.M
	if lu < f6 {
		gg = az
		gh = f6
		goto G
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < f8 {
		goto h
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = f9
	if f9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto h
bn:
	kr = m.Env.PyObject_SetItem(m, c, ft, W)
	a = m.M
	fu = kr
	goto bo
bp:
	kH = m.Env.PyObject_SetItem(m, c, fB, X)
	a = m.M
	fC = kH
	goto bq
br:
	kU = m.Env.PyObject_SetItem(m, c, fH, Z)
	a = m.M
	fI = kU
	goto bs
bt:
	k7 = m.Env.PyObject_SetItem(m, c, fN, ab)
	a = m.M
	fO = k7
	goto bu
bv:
	lk = m.Env.PyObject_SetItem(m, c, fT, ad)
	a = m.M
	fU = lk
	goto bw
aA:
	lC = m.Env.PyErr_Occurred(m)
	a = m.M
	if lC != 0 {
		goto h
	}
	lD = m.G1
	lE = m.G3
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	m.Env.PyErr_SetString(m, lF, lD+14993)
	a = m.M
	goto h
aC:
	gG = 0
	goto aD
}
func Fn3832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cM, hi, b, hj, bH, bI, cN, hk, cO, hl, ah, bJ, cP, bK, cQ, ai int32
	var hm, cR, cS, hn, ho, hp, cT, cU, bL, cV, bM, a2, aA, cW, k, cX int32
	var hq, bN, hr, aB, cY, cZ, hs, ht, hu, c0, bO, A, hv, hw, a3, a4 int32
	var c1, c2, c3, c4, aj, aC, c5, c6, j, c7, c8, a5, c9, da, db, B int32
	var dc, hx, hy, dd, de, aD, df, hz, dg, bP, dh, di, aE, hA, hB, hC int32
	var hD, bQ, dj, dk, hE, hF, hG, aF, dl, bR, dm, bS, dn, do, aG, aH int32
	var dp, l, dq, dr, bT, hH, bU, ak, aI, ds, dt, du, bV, hI, dv, dw int32
	var hJ, hK, hL, aJ, hM, hN, dx, dy, dz, dA, dB, dC, dD, dE, dF, d int32
	var c, aK, a6, hO, dG, hP, dH, hQ, hR, q, hS, hT, hU, hV, dI, dJ int32
	var dK, dL, dM, dN, dO, dP, hW, bW, hX, aL, dQ, dR, hY, hZ, h0, dS int32
	var bX, dT, h1, dU, h2, dV, h3, h4, N, dW, dX, h5, dY, dZ, h6, bY int32
	var h7, aM, d0, d1, h8, h9, ia, d2, bZ, d3, ib, d4, ic, d5, id, ie int32
	var O, d6, d7, ig, d8, d9, ih, b0, ii, aN, ea, eb, ij, ik, il, ec int32
	var b1, ed, im, ee, in, ef, io, ip, r, iq, ir, is, it, eg, eh, ei int32
	var ej, ek, a7, iu, iv, C, b2, iw, el, ix, em, iy, iz, P, iA, iB int32
	var iC, iD, al, am, en, eo, b3, b4, ep, eq, Q, aO, a8, a9, aP, er int32
	var es, et, eu, ev, ew, ex, b5, iE, b6, ey, iF, iG, iH, ez, iI, eA int32
	var iJ, iK, D, eB, eC, eD, iL, ba, iM, bb, iN, iO, R, b7, n, eE int32
	var eF, an, iP, iQ, b8, eG, eH, eI, iR, iS, b9, bc, eJ, iT, iU, E int32
	var iV, iW, bd, be, eK, eL, eM, eN, eO, aQ, ca, eP, iX, iY, eQ, eR int32
	var eS, eT, eU, o, cb, eV, aR, iZ, i0, i1, i2, eW, aS, i3, i4, eX int32
	var bf, i5, i6, i7, eY, i8, i9, F, eZ, e0, e1, e2, cc, ja, jb, G int32
	var cd, jc, e3, jd, e4, je, jf, S, jg, jh, ji, jj, ao, ap, e5, e6 int32
	var ce, cf, e7, e8, T, aT, bg, bh, cg, e9, fa, fb, fc, fd, fe, jk int32
	var jl, jm, ff, H, fg, fh, ch, jn, jo, s, fi, jp, jq, bi, ci, fj int32
	var fk, fl, fm, fn, aU, cj, fo, jr, js, bj, fp, fq, ck, cl, fr, fs int32
	var cm, ft, fu, cn, fv, fw, fx, p, bk, co, jt, aq, ju, jv, jw, jx int32
	var cp, cq, jy, t, fy, fz, jz, jA, aV, fA, fB, jB, jC, cr, cs, fC int32
	var fD, fE, fF, fG, aW, ct, fH, bl, fI, fJ, fK, fL, bm, bn, jD, jE int32
	var jF, fM, fN, fO, jG, jH, jI, cu, fP, fQ, cv, fR, fS, cw, fT, fU int32
	var cx, fV, fW, cy, fX, fY, cz, fZ, f0, f1, f2, f3, f4, f5, aX, aY int32
	var aZ, jJ, jK, jL, jM, jN, jO, f6, f7, f8, U, jP, f9, jQ, ga, jR int32
	var jS, V, gb, jT, jU, jV, jW, ar, as, gc, gd, cA, cB, ge, gf, I int32
	var W, bo, bp, jX, jY, cC, gg, gh, gi, gj, gk, gl, gm, X, jZ, gn int32
	var j0, gp, j1, j2, Y, gq, j3, j4, j5, j6, at, au, gr, gs, cD, cE int32
	var gt, gu, J, Z, bq, br, j7, j8, cF, gv, gw, gx, gy, gz, gA, gB int32
	var aa, j9, gC, ka, gD, kb, kc, ab, gE, cG, gF, kd, ke, kf, kg, av int32
	var aw, gG, gH, cH, cI, gI, gJ, K, ac, bs, bt, cJ, gK, gL, gM, gN int32
	var gO, gP, gQ, bu, gR, ad, gS, u, v, cK, e, f, g, h, i, gT int32
	var bv, bw, bx, by, bz, bA, gU, gV, ax, ay, L, az, a0, bB, gW, gX int32
	var bC, gY, gZ, bD, g0, g1, bE, g2, g3, bF, g4, g5, g6, g7, g8, cL int32
	var w, x, y, z, g9, ha, ae, af, ag, hb, hc, hd, he, bG, hf, hg int32
	var hh, a1 int32
	var kh int64
	_, _, _, _ = hp, hD, hG, hL
	cM = 0
	hi = m.G0
	b = hi - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cM
	hj = m.G1
	kh = *(*int64)(unsafe.Add(a, uint32(hj)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kh
	if l3 == cM {
		goto H
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bH <= -1 {
		goto e
	}
	if bH == 0 {
		goto H
	}
	switch l2 {
	case 0:
		goto I
	case 1:
		goto aM
	default:
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 41194
	hm = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hm
	if -1 < l2 {
		goto aO
	}
	cR = ai + 5883
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cR
	if -1 < l2 {
		goto aQ
	}
	cS = ai + 21920
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cS
	hn = m.G12
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = m.Env.PyErr_Format(m, ho, ai+104287, b)
	a = m.M
e:
	hh = m.G1
	Fn3622(m, hh+41130, 1047, hh+2194)
	a = m.M
	a1 = 0
g:
	m.G0 = b + 144
	return a1
J:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = k
	cX = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[86])))
	bN = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[87])))
	hr = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, hq, bN, hr)
	a = m.M
	if aB == k {
		goto aS
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cY {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cY + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aB
	A = aB
aU:
	hv = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hw = m.G21
	if hv == hw {
		goto aV
	}
	aj = 0
	aC = A
	c5 = b + 84
	c6 = -2147483647
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	j = Fn3608(m, aC, c5, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	if aj == 0 {
		goto l
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c7 {
		goto l
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c8
	if c8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
l:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a5
	c9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c9 {
		goto K
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = da
	if da != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
K:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = db
	B = 1048
	if j == db {
		u = a5
		v = B
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hx = m.G31
	if dc == hx {
		goto aX
	}
	hy = m.G32
	if dc != hy {
		goto aY
	}
	dd = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dd != 2 {
		aE = dd
		goto L
	}
	de = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < df {
		dg = de
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = df + 1
	hz = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dg = hz
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aD
	bP = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(bP)))
	if dh <= 1073741823 {
		bS = bP
		dn = aD
		do = dh
		goto M
	}
	aG = bP
	aH = aD
N:
	dp = *(*int32)(unsafe.Add(a, uint32(j)))
	if dp <= 1073741823 {
		goto a0
	}
	d = aG
	c = aH
	aK = b + 140
h:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(aK))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a6
	hO = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[88])))
	hP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(hP)+72))
	if dH == a6 {
		goto a1
	}
	hQ = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, c, dG)
	a = m.M
	q = hQ
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	if q != 0 {
		goto a3
	}
	ad = 1051
c:
	gS = 0
	ax = d
	ay = c
	L = gS
	az = gS
	a0 = ad
i:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bB == 0 {
		goto m
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gW {
		goto m
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gX
	if gX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
m:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bC == 0 {
		goto n
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gY {
		goto n
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gZ
	if gZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
n:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bD == 0 {
		goto o
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < g0 {
		goto o
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = g1
	if g1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
o:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bE == 0 {
		goto p
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < g2 {
		goto p
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = g3
	if g3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
p:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bF == 0 {
		goto q
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < g4 {
		goto q
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = g5
	if g5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
q:
	if L == 0 {
		goto r
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < g6 {
		goto r
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = g7
	if g7 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
r:
	g8 = m.G1
	Fn3622(m, g8+41130, a0, g8+2194)
	a = m.M
	cL = 0
	if ay == cL {
		ae = ax
		af = cL
		ag = az
		goto s
	}
	w = ax
	x = ay
	y = cL
	z = az
d:
	g9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g9 {
		ae = w
		af = y
		ag = z
		goto s
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ha
	if ha != 0 {
		ae = w
		af = y
		ag = z
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	ae = w
	af = y
	ag = z
s:
	if ae == 0 {
		goto t
	}
	hb = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hb {
		goto t
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hc
	if hc != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
t:
	if ag == 0 {
		goto u
	}
	hd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hd {
		goto u
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = he
	if he != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
u:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bG == 0 {
		a1 = af
		goto g
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hf {
		a1 = af
		goto g
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hg
	if hg != 0 {
		a1 = af
		goto g
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	a1 = af
	goto g
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aA
	cW = aA
	goto J
v:
	*(*int32)(unsafe.Add(a, uint32(a2))) = bM + 1
	aA = a2
	goto j
a4:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)))
	cV = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741824 <= cV {
		aA = bL
		goto j
	}
	bM = cV
	a2 = bL
	goto v
a5:
	if ah == 0 {
		goto e
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cT {
		goto e
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cU
	if cU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto e
H:
	switch l2 {
	case 0:
		goto a6
	case 1:
		goto a4
	default:
		goto aN
	}
I:
	hk = m.G1
	cO = 0
	hl = Fn3708(m, l3, l1+l2<<2, b+80, b+76, l2, bH, hk+41194, cO)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if hl < cO {
		goto a5
	}
	if ah != 0 {
		cW = ah
		goto J
	}
	bJ = m.G5
	cP = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if cP < 1073741824 {
		bM = cP
		a2 = bJ
		goto v
	}
	aA = bJ
	goto j
aM:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	cN = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cN {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cN + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bI
	goto I
a6:
	bK = m.G5
	cQ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if cQ < 1073741824 {
		bM = cQ
		a2 = bK
		goto v
	}
	aA = bK
	goto j
aO:
	cR = ai + 5130
	goto aP
aQ:
	cS = ai + 104833
	goto aR
O:
	gU = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gU {
		ax = bv
		ay = bw
		L = by
		az = bz
		a0 = bA
		goto i
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gV
	if gV != 0 {
		ax = bv
		ay = bw
		L = by
		az = bz
		a0 = bA
		goto i
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	ax = bv
	ay = bw
	L = by
	az = bz
	a0 = bA
	goto i
a:
	gT = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if gT == 0 {
		ax = e
		ay = f
		L = g
		az = h
		a0 = i
		goto i
	}
	bv = e
	bw = f
	bx = gT
	by = g
	bz = h
	bA = i
	goto O
b:
	cK = 0
	e = cK
	f = cK
	g = u
	h = cK
	i = v
	goto a
aS:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto P
	}
	hs = m.G16
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_GivenExceptionMatches(m, cZ, ht)
	a = m.M
	if hu != 0 {
		goto a8
	}
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c0
	u = c0
	v = 1048
	goto b
P:
	bO = Fn3625(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bO
	if bO != 0 {
		A = bO
		goto aU
	}
	u = 0
	v = 1048
	goto b
a8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aV:
	a3 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < c1 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = c1 + 1
a9:
	c2 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < c2 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = c2 + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a4
	c3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c3 {
		goto Q
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c4
	if c4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	aj = a3
	aC = a4
	c5 = b + 80
	c6 = 2
	goto aW
R:
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
	d = dC
	c = dD
	aK = dF
	goto h
a0:
	dA = dp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dA
	dB = b + 140
	if dA != 0 {
		d = aG
		c = aH
		aK = dB
		goto h
	}
	dC = aG
	dD = aH
	dE = j
	dF = dB
	goto R
aY:
	l = m.Env.PyObject_GetIter(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l
	if l == 0 {
		u = a5
		v = B
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dq {
		goto S
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dr
	if dr != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bT
	hH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(hH)+112))
	ak = m.T0[bU].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ak
	if ak == bT {
		ds = bT
		goto bb
	}
	aI = m.T0[bU].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aI
	if aI != 0 {
		goto bc
	}
	ds = 1
bb:
	dt = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dt {
		goto T
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = du
	if du != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
T:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bV
	hI = Fn3735(m)
	a = m.M
	if hI != 0 {
		u = bV
		v = B
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ds
	dv = m.G1
	if ak != 0 {
		goto bd
	}
	dw = 21920
be:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dv + dw
	hJ = m.G22
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = m.Env.PyErr_Format(m, hK, dv+45284, b+64)
	a = m.M
	u = bV
	v = B
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(bS))) = do + 1
	aG = bS
	aH = dn
	goto N
bf:
	aF = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aF
	dl = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dl {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dl + 1
bg:
	bR = *(*int32)(unsafe.Add(a, uint32(j)+20))
	dm = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741824 <= dm {
		aG = bR
		aH = aF
		goto N
	}
	bS = bR
	dn = aF
	do = dm
	goto M
L:
	if aE < 3 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	hA = m.G1
	hB = m.G22
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = m.Env.PyErr_Format(m, hC, hA+104371, b+32)
	a = m.M
	u = a5
	v = B
	goto b
aX:
	di = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if di == 2 {
		goto bf
	}
	aE = di
	goto L
bh:
	bQ = 0
	if aE < bQ {
		u = bQ
		v = B
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	dj = m.G1
	if aE == 1 {
		goto bi
	}
	dk = 21920
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dj + dk
	hE = m.G22
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_Format(m, hF, dj+45284, b+48)
	a = m.M
	u = bQ
	v = B
	goto b
bi:
	dk = 104833
	goto bj
bc:
	aJ = 0
	hM = m.T0[bU].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	hN = Fn3730(m, hM, 2)
	a = m.M
	if hN < aJ {
		e = aJ
		f = aJ
		g = aJ
		h = aJ
		i = B
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l)))
	if dx <= 1073741823 {
		goto bk
	}
	d = aI
	c = ak
	aK = b + 128
	goto h
bd:
	dw = 104833
	goto be
bk:
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dy
	dz = b + 128
	if dy == 0 {
		dC = aI
		dD = ak
		dE = l
		dF = dz
		goto R
	}
	d = aI
	c = ak
	aK = dz
	goto h
a1:
	hR = m.Env.PyObject_GetAttr(m, c, dG)
	a = m.M
	q = hR
	goto a2
a3:
	hS = m.G9
	if q == hS {
		goto U
	}
	hT = m.G10
	if q == hT {
		goto U
	}
	hU = m.G5
	if q != hU {
		goto bl
	}
U:
	hV = m.G9
	dK = base.B2i32(q == hV)
bm:
	dL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dL {
		goto V
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dM
	if dM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dN
	if dK == dN {
		goto bn
	}
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dO
	dP = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[86])))
	bW = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[88])))
	hX = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, hW, bW, hX)
	a = m.M
	if aL == dO {
		goto bo
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dQ {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = dQ + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aL
	aa = aL
bq:
	j9 = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[88])))
	ka = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(ka)+72))
	if gD == 0 {
		goto br
	}
	kb = m.T0[gD].(func(*base.Module, int32, int32) int32)(m, c, gC)
	a = m.M
	ab = kb
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ab
	gE = 1052
	if ab != 0 {
		goto bt
	}
	cG = gE
W:
	gF = 0
	e = d
	f = c
	g = gF
	h = gF
	i = cG
	goto a
bl:
	dI = 0
	dJ = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if dI <= dJ {
		dK = dJ
		goto bm
	}
	e = d
	f = c
	g = dI
	h = 0
	i = 1051
	goto a
k:
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gR
	w = d
	x = c
	y = bu
	z = gR
	goto d
bt:
	kd = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ke = m.G21
	if kd == ke {
		goto bu
	}
	kf = *(*int32)(unsafe.Add(a, uint32(b)+132))
	kg = *(*int32)(unsafe.Add(a, uint32(b)+136))
	K = kg
	ac = kf
	bs = b + 84
	bt = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	cJ = Fn3608(m, ac, bs, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cJ
	if K == 0 {
		goto x
	}
	gK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gK {
		goto x
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gL
	if gL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	gM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gM {
		goto X
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gN
	if gN != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	gO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gO {
		goto Y
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gP
	if gP != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
Y:
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gQ
	if cJ != 0 {
		bu = cJ
		goto k
	}
	e = d
	f = c
	g = gQ
	h = 0
	i = gE
	goto a
bn:
	h1 = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[89])))
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(h2)+72))
	if dV == 0 {
		goto bv
	}
	h3 = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, c, dU)
	a = m.M
	N = h3
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = N
	if N != 0 {
		goto bx
	}
	ad = 1054
	goto c
bo:
	dR = m.Env.PyErr_Occurred(m)
	a = m.M
	if dR == 0 {
		goto Z
	}
	hY = m.G16
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = m.Env.PyErr_GivenExceptionMatches(m, dR, hZ)
	a = m.M
	if h0 != 0 {
		goto by
	}
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dS
	dT = dS
bz:
	e = d
	f = c
	g = dT
	h = 0
	i = 1052
	goto a
Z:
	bX = Fn3625(m, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bX
	if bX != 0 {
		aa = bX
		goto bq
	}
	dT = 0
	goto bz
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
bv:
	h4 = m.Env.PyObject_GetAttr(m, c, dU)
	a = m.M
	N = h4
	goto bw
bx:
	dW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dW {
		goto aa
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dX
	if dX != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	h5 = m.G5
	if N == h5 {
		goto bA
	}
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dY
	dZ = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[86])))
	bY = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[93])))
	h7 = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, h6, bY, h7)
	a = m.M
	if aM == dY {
		goto bB
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = d0 + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aM
	X = aM
bD:
	jZ = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[89])))
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(j0)+72))
	if gp == 0 {
		goto bE
	}
	j1 = m.T0[gp].(func(*base.Module, int32, int32) int32)(m, c, gn)
	a = m.M
	Y = j1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Y
	gq = 1055
	if Y == 0 {
		cG = gq
		goto W
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	j4 = m.G21
	if j3 == j4 {
		goto bG
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	J = j6
	Z = j5
	bq = b + 84
	br = -2147483646
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j8
	cF = Fn3608(m, Z, bq, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cF
	if J == 0 {
		goto z
	}
	gv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gv {
		goto z
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gw
	if gw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	gx = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gx {
		goto ab
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gy
	if gy != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	gz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gz {
		goto ac
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gA
	if gA != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ac:
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gB
	if cF != 0 {
		bu = cF
		goto k
	}
	e = d
	f = c
	g = gB
	h = 0
	i = gq
	goto a
bA:
	ib = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[90])))
	ic = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(ic)+72))
	if d5 == 0 {
		goto bH
	}
	id = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, c, d4)
	a = m.M
	O = id
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = O
	if O != 0 {
		goto bJ
	}
	ad = 1057
	goto c
bB:
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto ad
	}
	h8 = m.G16
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = m.Env.PyErr_GivenExceptionMatches(m, d1, h9)
	a = m.M
	if ia != 0 {
		goto bK
	}
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d2
	d3 = d2
bL:
	e = d
	f = c
	g = d3
	h = 0
	i = 1055
	goto a
ad:
	bZ = Fn3625(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bZ
	if bZ != 0 {
		X = bZ
		goto bD
	}
	d3 = 0
	goto bL
bK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
bH:
	ie = m.Env.PyObject_GetAttr(m, c, d4)
	a = m.M
	O = ie
	goto bI
bJ:
	d6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d6 {
		goto ae
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d7
	if d7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	ig = m.G5
	if O == ig {
		goto bM
	}
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d8
	d9 = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[86])))
	b0 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[95])))
	ii = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, ih, b0, ii)
	a = m.M
	if aN == d8 {
		goto bN
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ea {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ea + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aN
	U = aN
bP:
	jP = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[90])))
	jQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(jQ)+72))
	if ga == 0 {
		goto bQ
	}
	jR = m.T0[ga].(func(*base.Module, int32, int32) int32)(m, c, f9)
	a = m.M
	V = jR
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	gb = 1058
	if V == 0 {
		cG = gb
		goto W
	}
	jT = *(*int32)(unsafe.Add(a, uint32(U)+4))
	jU = m.G21
	if jT == jU {
		goto bS
	}
	jV = *(*int32)(unsafe.Add(a, uint32(b)+136))
	jW = *(*int32)(unsafe.Add(a, uint32(b)+128))
	I = jW
	W = jV
	bo = b + 84
	bp = -2147483646
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jY
	cC = Fn3608(m, W, bo, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cC
	if I == 0 {
		goto B
	}
	gg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gg {
		goto B
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gh
	if gh != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	gi = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gi {
		goto af
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gj
	if gj != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	gk = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gk {
		goto ag
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gl
	if gl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ag:
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gm
	if cC != 0 {
		bu = cC
		goto k
	}
	e = d
	f = c
	g = gm
	h = 0
	i = gb
	goto a
bM:
	im = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[91])))
	in = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(in)+72))
	if ef == 0 {
		goto bT
	}
	io = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, c, ee)
	a = m.M
	r = io
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = r
	if r != 0 {
		goto bV
	}
	ad = 1060
	goto c
bN:
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb == 0 {
		goto ah
	}
	ij = m.G16
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = m.Env.PyErr_GivenExceptionMatches(m, eb, ik)
	a = m.M
	if il != 0 {
		goto bW
	}
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ec
	ed = ec
bX:
	e = d
	f = c
	g = ed
	h = 0
	i = 1058
	goto a
ah:
	b1 = Fn3625(m, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b1
	if b1 != 0 {
		U = b1
		goto bP
	}
	ed = 0
	goto bX
bW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
bT:
	ip = m.Env.PyObject_GetAttr(m, c, ee)
	a = m.M
	r = ip
	goto bU
bV:
	iq = m.G9
	if r == iq {
		goto ai
	}
	ir = m.G10
	if r == ir {
		goto ai
	}
	is = m.G5
	if r != is {
		goto bY
	}
ai:
	it = m.G9
	ei = base.B2i32(r == it)
bZ:
	ej = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ej {
		goto aj
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ek
	if ek != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aj:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a7
	if ei == a7 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[97])))
	C = Fn3607(m, iv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = C
	b2 = 1061
	if C != 0 {
		goto b1
	}
	e = d
	f = c
	g = a7
	h = 0
	i = b2
	goto a
bY:
	eg = 0
	eh = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if eg <= eh {
		ei = eh
		goto bZ
	}
	e = d
	f = c
	g = eg
	h = 0
	i = 1060
	goto a
b0:
	iH = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[92])))
	iI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(iI)+72))
	if eA == 0 {
		goto b2
	}
	iJ = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, c, ez)
	a = m.M
	D = iJ
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = D
	if D != 0 {
		goto b4
	}
	ad = 1065
	goto c
b1:
	iw = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[91])))
	ix = *(*int32)(unsafe.Add(a, uint32(c)+4))
	em = *(*int32)(unsafe.Add(a, uint32(ix)+72))
	if em == 0 {
		goto b5
	}
	iy = m.T0[em].(func(*base.Module, int32, int32) int32)(m, c, el)
	a = m.M
	P = iy
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = P
	if P != 0 {
		goto b7
	}
	e = d
	f = c
	g = a7
	h = 0
	i = b2
	goto a
b5:
	iz = m.Env.PyObject_GetAttr(m, c, el)
	a = m.M
	P = iz
	goto b6
b7:
	iA = *(*int32)(unsafe.Add(a, uint32(C)+4))
	iB = m.G21
	if iA == iB {
		goto b8
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b)+132))
	iD = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Q = iC
	aO = iD
	a8 = b + 84
	a9 = -2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	aP = Fn3608(m, Q, a8, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aP
	Fn3595(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < er {
		goto ak
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = es
	if es != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	et = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < et {
		goto al
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eu
	if eu != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
al:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ev
	if aP != 0 {
		goto b9
	}
	e = d
	f = c
	g = ev
	h = 0
	i = b2
	goto a
b8:
	al = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = al
	am = *(*int32)(unsafe.Add(a, uint32(C)+8))
	en = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < en {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = en + 1
ca:
	eo = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eo {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = eo + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = am
	b3 = 2
	b4 = b + 80
	ep = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ep {
		Q = am
		aO = al
		a8 = b4
		a9 = b3
		goto C
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eq
	if eq != 0 {
		Q = am
		aO = al
		a8 = b4
		a9 = b3
		goto C
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	Q = am
	aO = al
	a8 = b4
	a9 = b3
	goto C
b9:
	ew = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ew {
		goto am
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ex
	if ex != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
am:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b5
	iE = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[98])))
	ey = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ey {
		w = d
		x = c
		y = b6
		z = b5
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = ey + 1
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[98])))
	w = d
	x = c
	y = iG
	z = b5
	goto d
b2:
	iK = m.Env.PyObject_GetAttr(m, c, ez)
	a = m.M
	D = iK
	goto b3
b4:
	eB = m.Env.PyObject_Size(m, D)
	a = m.M
	if eB != -1 {
		goto cc
	}
	f6 = D
	f7 = 1065
cd:
	f8 = 0
	bv = d
	bw = c
	bx = f6
	by = f8
	bz = f8
	bA = f7
	goto O
cc:
	eC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eC {
		goto an
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eD
	if eD != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	iL = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[92])))
	iM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(iM)+72))
	if eB != 1 {
		goto ce
	}
	if bb == 0 {
		goto cf
	}
	iN = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, c, ba)
	a = m.M
	R = iN
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = R
	if R != 0 {
		goto ch
	}
	ad = 1066
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	jK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	jL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn3719(m, aS, jJ, jK, jL)
	a = m.M
	jM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	jN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	jO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn3719(m, an, jM, jN, jO)
	a = m.M
	w = d
	x = c
	y = aX
	z = aZ
	goto d
ao:
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
	aX = f2
	aY = f3
	aZ = f4
	goto f
ci:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+140))
	fP = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < fP {
		goto ap
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = fQ
	if fQ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	cv = *(*int32)(unsafe.Add(a, uint32(b)+136))
	fR = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < fR {
		goto aq
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = fS
	if fS != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(b)+132))
	fT = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < fT {
		goto ar
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = fU
	if fU != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	cx = *(*int32)(unsafe.Add(a, uint32(b)+128))
	fV = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fV {
		goto as
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = fW
	if fW != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(b)+100))
	fX = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fX {
		goto at
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = fY
	if fY != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fZ = *(*int32)(unsafe.Add(a, uint32(cz)))
	if fZ <= 1073741823 {
		goto cj
	}
	aX = bl
	aY = b + 96
	aZ = p
	goto f
au:
	jG = *(*int32)(unsafe.Add(a, uint32(b)+124))
	jH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	jI = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn3719(m, an, jG, jH, jI)
	a = m.M
	e = d
	f = c
	g = fM
	h = fN
	i = fO
	goto a
D:
	jt = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn3595(m, jt)
	a = m.M
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	ju = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn3595(m, ju)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aq
	Fn3595(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aq
	jv = m.G22
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = Fn3725(m, aS, jw)
	a = m.M
	if jx == aq {
		bm = aq
		bn = bk
		goto E
	}
	cp = m.G1
	Fn3622(m, cp+41130, bk, cp+2194)
	a = m.M
	Fn3718(m, aS, b+136, b+96, b+100)
	a = m.M
	cq = 1078
	jy = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[88])))
	t = Fn3607(m, jy)
	a = m.M
	if t == 0 {
		bm = aq
		bn = cq
		goto E
	}
	fy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fy {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = fy + 1
ck:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fz
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	aV = m.Env.PyObject_VectorcallMethod(m, jA, b+80, int32(-2147483647), fz)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fA {
		goto av
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fB
	if fB != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
av:
	if aV != 0 {
		goto cl
	}
	bm = t
	bn = cq
E:
	jD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	jE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	jF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn3719(m, aS, jD, jE, jF)
	a = m.M
	fM = bm
	fN = p
	fO = bn
	goto au
F:
	fg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fg {
		goto aw
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fh
	if fh != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aw:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ch
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[95])))
	s = Fn3607(m, jo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	fi = 1075
	if s == ch {
		p = H
		bk = fi
		co = ch
		goto D
	}
	jp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	jq = m.G21
	if jp == jq {
		goto cm
	}
	fn = b + 84
	aU = s
	cj = 0
	fo = -2147483646
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	jr = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = js
	bj = Fn3608(m, aU, fn, fo)
	a = m.M
	Fn3595(m, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	fp = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fp {
		goto ax
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fq
	if fq != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ax:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ck
	if bj == ck {
		p = H
		bk = fi
		co = ck
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(b)+140))
	fr = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < fr {
		goto ay
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = fs
	if fs != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	cm = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ft = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ft {
		goto az
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = fu
	if fu != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	cn = *(*int32)(unsafe.Add(a, uint32(b)+128))
	fv = *(*int32)(unsafe.Add(a, uint32(cn)))
	if fv <= 1073741823 {
		goto co
	}
	aX = bj
	aY = b + 128
	aZ = H
	goto f
aA:
	p = o
	bk = 1074
	co = ff
	goto D
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	jk = *(*int32)(unsafe.Add(a, uint32(b)+124))
	jl = *(*int32)(unsafe.Add(a, uint32(b)+120))
	jm = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn3719(m, an, jk, jl, jm)
	a = m.M
	w = d
	x = c
	y = eQ
	z = bc
	goto d
ce:
	if bb == 0 {
		goto cq
	}
	i8 = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, c, ba)
	a = m.M
	F = i8
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = F
	if F != 0 {
		goto cs
	}
	ad = 1080
	goto c
cf:
	iO = m.Env.PyObject_GetAttr(m, c, ba)
	a = m.M
	R = iO
	goto cg
ch:
	b7 = 0
	n = Fn3715(m, R, b7, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = n
	if n == 0 {
		e = d
		f = c
		g = b7
		h = 0
		i = 1066
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eE {
		goto aB
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eF
	if eF != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aB:
	an = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn3724(m, an, b+124, b+120, b+116)
	a = m.M
	iP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	iQ = m.G28
	if iP != iQ {
		goto ct
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b8 {
		eH = b8
		goto cu
	}
	eG = b8 + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = eG
	eH = eG
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = n
	b9 = eH
	bc = n
cv:
	if 1073741823 < b9 {
		goto aC
	}
	eJ = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eJ
	if eJ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aC:
	iT = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[93])))
	E = Fn3607(m, iU)
	a = m.M
	if E != 0 {
		goto cw
	}
	eU = 0
cx:
	o = bc
	cb = 1070
	eV = eU
cy:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aR
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn3595(m, iZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aR
	Fn3595(m, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aR
	i0 = m.G22
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = Fn3725(m, an, i1)
	a = m.M
	if i2 != 0 {
		goto cz
	}
	fM = aR
	fN = o
	fO = cb
	goto au
ct:
	eI = m.Env.PyNumber_Long(m, n)
	a = m.M
	if eI == 0 {
		iR = *(*int32)(unsafe.Add(a, uint32(b)+128))
		o = n
		cb = 1069
		eV = iR
		goto cy
	}
	iS = *(*int32)(unsafe.Add(a, uint32(n)))
	b9 = iS
	bc = eI
	goto cv
cw:
	iV = *(*int32)(unsafe.Add(a, uint32(E)+4))
	iW = m.G21
	if iV == iW {
		goto cA
	}
	eO = b + 84
	aQ = E
	ca = 0
	eP = -2147483646
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bc
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iY
	eQ = Fn3608(m, aQ, eO, eP)
	a = m.M
	Fn3595(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	eR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eR {
		goto aD
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eS
	if eS != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aD:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eT
	if eQ != 0 {
		goto cp
	}
	eU = eT
	goto cx
cA:
	bd = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(E)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eK {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = eK + 1
cC:
	eL = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eL {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = eL + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = be
	eM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eM {
		goto aE
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eN
	if eN != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aE:
	eO = b + 80
	aQ = be
	ca = bd
	eP = 3
	goto cB
cz:
	eW = m.G1
	Fn3622(m, eW+41130, cb, eW+2194)
	a = m.M
	Fn3718(m, an, b+132, b+128, b+140)
	a = m.M
	aS = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn3724(m, aS, b+112, b+108, b+104)
	a = m.M
	i3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	i4 = m.G29
	if i3 != i4 {
		goto cE
	}
	eX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eX {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = eX + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	H = o
	goto F
cE:
	bf = Fn3833(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bf
	if bf == 0 {
		ff = 0
		goto aA
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	i6 = m.G29
	if i5 == i6 {
		H = bf
		goto F
	}
	i7 = Fn3834(m, b+136)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if 0 <= i7 {
		H = eY
		goto F
	}
	ff = eY
	goto aA
cq:
	i9 = m.Env.PyObject_GetAttr(m, c, ba)
	a = m.M
	F = i9
	goto cr
cs:
	eZ = m.Env.PyObject_Size(m, F)
	a = m.M
	if eZ == -1 {
		f6 = F
		f7 = 1080
		goto cd
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e0 {
		goto aF
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e1
	if e1 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aF:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e2
	if eZ < 2 {
		goto cG
	}
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cc
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[88])))
	G = Fn3607(m, jb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = G
	cd = 1081
	if G != 0 {
		goto cH
	}
	e = d
	f = c
	g = cc
	h = 0
	i = cd
	goto a
cG:
	fe = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fe {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fe + 1
cI:
	w = d
	x = c
	y = d
	z = e2
	goto d
cH:
	jc = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[92])))
	jd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(jd)+72))
	if e4 == 0 {
		goto cJ
	}
	je = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, c, e3)
	a = m.M
	S = je
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	if S != 0 {
		goto cL
	}
	e = d
	f = c
	g = cc
	h = 0
	i = cd
	goto a
cJ:
	jf = m.Env.PyObject_GetAttr(m, c, e3)
	a = m.M
	S = jf
	goto cK
cL:
	jg = *(*int32)(unsafe.Add(a, uint32(G)+4))
	jh = m.G21
	if jg == jh {
		goto cM
	}
	ji = *(*int32)(unsafe.Add(a, uint32(b)+132))
	jj = *(*int32)(unsafe.Add(a, uint32(b)+128))
	T = ji
	aT = jj
	bg = b + 84
	bh = -2147483647
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	cg = Fn3608(m, T, bg, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cg
	Fn3595(m, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	e9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e9 {
		goto aG
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fa
	if fa != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	fb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fb {
		goto aH
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fc
	if fc != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aH:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fd
	if cg != 0 {
		bu = cg
		goto k
	}
	e = d
	f = c
	g = fd
	h = 0
	i = cd
	goto a
cM:
	ao = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(G)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < e5 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = e5 + 1
cN:
	e6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < e6 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = e6 + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ap
	ce = 2
	cf = b + 80
	e7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e7 {
		T = ap
		aT = ao
		bg = cf
		bh = ce
		goto G
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e8
	if e8 != 0 {
		T = ap
		aT = ao
		bg = cf
		bh = ce
		goto G
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	T = ap
	aT = ao
	bg = cf
	bh = ce
	goto G
cm:
	bi = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(s)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < fj {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = fj + 1
cP:
	fk = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fk {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fk + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bi
	fl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fl {
		goto aI
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fm
	if fm != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aI:
	fn = b + 80
	aU = bi
	cj = ci
	fo = 3
	goto cn
co:
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = fw
	fx = b + 128
	if fw != 0 {
		aX = bj
		aY = fx
		aZ = H
		goto f
	}
	f2 = bj
	f3 = fx
	f4 = H
	f5 = cn
	goto ao
cl:
	jB = *(*int32)(unsafe.Add(a, uint32(t)+4))
	jC = m.G21
	if jB == jC {
		goto cR
	}
	fG = b + 84
	aW = t
	ct = 0
	fH = -2147483647
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aV
	bl = Fn3608(m, aW, fG, fH)
	a = m.M
	Fn3595(m, ct)
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fI {
		goto aJ
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fJ
	if fJ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aJ:
	fK = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fK {
		goto aK
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fL
	if fL != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aK:
	if bl != 0 {
		goto ci
	}
	bm = 0
	bn = cq
	goto E
cR:
	cr = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(t)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < fC {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = fC + 1
cT:
	fD = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < fD {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = fD + 1
cU:
	fE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fE {
		goto aL
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fF
	if fF != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aL:
	fG = b + 80
	aW = cr
	ct = cs
	fH = 2
	goto cS
cj:
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = f0
	f1 = b + 96
	if f0 != 0 {
		aX = bl
		aY = f1
		aZ = p
		goto f
	}
	f2 = bl
	f3 = f1
	f4 = p
	f5 = cz
	goto ao
bQ:
	jS = m.Env.PyObject_GetAttr(m, c, f9)
	a = m.M
	V = jS
	goto bR
bS:
	ar = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(U)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gc {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = gc + 1
cV:
	gd = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gd {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = gd + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = as
	cA = 3
	cB = b + 80
	ge = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ge {
		I = ar
		W = as
		bo = cB
		bp = cA
		goto A
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gf
	if gf != 0 {
		I = ar
		W = as
		bo = cB
		bp = cA
		goto A
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	I = ar
	W = as
	bo = cB
	bp = cA
	goto A
bE:
	j2 = m.Env.PyObject_GetAttr(m, c, gn)
	a = m.M
	Y = j2
	goto bF
bG:
	at = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = at
	au = *(*int32)(unsafe.Add(a, uint32(X)+8))
	gr = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gr {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = gr + 1
cX:
	gs = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gs {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = gs + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = au
	cD = 3
	cE = b + 80
	gt = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gt {
		J = at
		Z = au
		bq = cE
		br = cD
		goto y
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gu
	if gu != 0 {
		J = at
		Z = au
		bq = cE
		br = cD
		goto y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	J = at
	Z = au
	bq = cE
	br = cD
	goto y
br:
	kc = m.Env.PyObject_GetAttr(m, c, gC)
	a = m.M
	ab = kc
	goto bs
bu:
	av = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gG {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = gG + 1
cZ:
	gH = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gH {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = gH + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aw
	cH = 2
	cI = b + 80
	gI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gI {
		K = av
		ac = aw
		bs = cI
		bt = cH
		goto w
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gJ
	if gJ != 0 {
		K = av
		ac = aw
		bs = cI
		bt = cH
		goto w
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	K = av
	ac = aw
	bs = cI
	bt = cH
	goto w
}
func Fn4907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i6, b, b5, i7, b6, b7, dV, b8, dW, b9, dX, ca, dY, i8, i9, dZ int32
	var ja, bi, d0, ay, jb, cb, jc, cc, jd, bj, d1, cd, ce, d2, cf, d3 int32
	var cg, d4, je, bk, d5, az, jf, d6, d7, jg, jh, ji, l, e, jj, H int32
	var d8, ch, jk, jl, A, d9, ea, eb, jm, jn, ec, d, ed, ee, ef, eg int32
	var eh, ci, ei, ej, jo, cj, jp, aA, ek, el, jq, jr, js, em, D, jt int32
	var en, ju, eo, jv, jw, C, ck, ep, eq, jx, er, jy, es, jz, jA, c int32
	var Y, et, jB, bl, jC, jD, jE, eu, jF, jG, ev, jH, jI, jJ, ew, ex int32
	var jK, ey, ez, jL, eA, jM, eB, jN, eC, jO, jP, jQ, jR, jS, jT, jU int32
	var jV, jW, jX, bm, jY, eD, jZ, eE, eF, eG, eH, j0, eI, eJ, j1, j2 int32
	var eK, j3, eL, eM, j4, j5, eN, j6, j7, eO, eP, j8, eQ, j9, eR, ka int32
	var eS, kb, eT, cl, eU, kc, kd, eV, ke, eW, kf, eX, kg, kh, ki, y int32
	var eY, kj, L, N, I, cm, bn, cn, eZ, J, kk, kl, co, cp, e0, e1 int32
	var e2, e3, Z, e4, e5, aB, aC, e6, e7, e8, e9, fa, fb, km, kn, g int32
	var fc, fd, fe, ff, fg, cq, fh, ko, kp, fi, fj, bo, fk, kq, cr, bp int32
	var fl, kr, cs, bq, fm, ks, fn, ct, fo, fp, aD, kt, ku, kv, kw, cu int32
	var fq, fr, fs, kx, ky, kz, br, ft, bs, fu, bt, fv, cv, fw, fx, fy int32
	var fz, fA, cw, aE, aF, aG, aH, fB, fC, s, fD, fE, kA, kB, aI, aa int32
	var cx, kC, fF, O, kD, ab, kE, aJ, fG, kF, kG, ac, fH, fI, fJ, fK int32
	var fL, fM, fN, n, o, h, p, fO, fP, fQ, kH, kI, fR, fS, fT, bu int32
	var cy, cz, cA, cB, cC, cD, cE, fU, kJ, fV, bv, cF, j, bw, cG, t int32
	var u, v, B, kK, kL, fW, kM, cH, fX, cI, fY, cJ, fZ, cK, f0, f1 int32
	var kN, kO, kP, f2, f3, cL, ad, f4, f5, f6, f7, f8, cM, k, ae, f9 int32
	var kQ, kR, ga, gb, bx, gc, kS, cN, by, gd, kT, ge, cO, gf, gg, aK int32
	var kU, kV, kW, kX, cP, gh, gi, gj, kY, kZ, k0, bz, gk, bA, gl, cQ int32
	var gm, gn, cR, gp, gq, aL, aM, aN, gr, gs, cS, w, gt, gu, k1, k2 int32
	var bB, af, gv, k3, ag, k4, aO, gw, k5, k6, gx, gy, gz, gA, gB, gC int32
	var i, q, r, gD, gE, gF, gG, gH, gI, gJ, k7, cT, k8, aP, gK, gL int32
	var k9, la, lb, gM, E, lc, gN, ld, gO, le, lf, P, ah, gP, gQ, gR int32
	var cU, gS, gT, gU, gV, lg, cV, lh, aQ, gW, gX, li, lj, lk, gY, F int32
	var ll, gZ, lm, g0, ln, lo, Q, g1, g2, g3, g4, g5, g6, g7, aR, ai int32
	var g8, f, g9, R, lp, ha, lq, hb, lr, ls, S, z, hc, hd, he, hf int32
	var lt, lu, lv, hg, hh, lw, hi, hj, lx, ly, lz, hk, lA, hl, hm, lB int32
	var lC, lD, lE, x, hn, ho, hp, hq, hr, hs, cW, lF, cX, ht, aS, lG int32
	var aT, hu, hv, hw, hx, lH, lI, bC, hy, hz, hA, hB, hC, hD, lJ, lK int32
	var lL, lM, lN, cY, hE, bD, bE, bF, bG, bH, hF, cZ, c0, c1, hG, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, hH, hI, lO, lP, lQ int32
	var lR, lS, hJ, hK, hL, hM, hN, bI, bJ, hO, hP, hQ, hR, hS, hT, hU int32
	var bK, bL, bM, bN, hV, hW, lT, lU, lV, lW, lX, K, de, df, aj, hX int32
	var hY, hZ, h0, h1, h2, h3, h4, h5, h6, dg, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, h7, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, a7, h8, h9, dv, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, ia, ib, ic, id, ie, G, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ig, ih, T, U, bO int32
	var bP, V, bQ, bR, W, X, bS, bT, bU, bV, ii, ij, ik, il, im, in int32
	var io, ip, iq, ir, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, is, a8, a9 int32
	var ba, bb, bc, bd, be, bf, bg, it, iu, iv, iw, ix, iy, iz, iA, iB int32
	var iC, iD, iE, iF, iG, iH, iI, iJ, iK, bW, iL, iM, bX, iN, iO, bY int32
	var iP, iQ, bZ, iR, iS, dS, b0, lY, lZ, l4, b1, iT, iU, b2, iV, iW int32
	var b3, iX, iY, b4, iZ, i0, i1, bh int32
	var i2, l5, l6 int64
	var l7, l8, i3, dT, i4, i5, dU, l9 float64
	_, _, _, _, _, _, _, _, _, _, _ = jf, ji, jW, kw, kz, kX, k0, lN, lS, lX, l4
	i6 = m.G0
	b = i6 - 240
	m.G0 = b
	i2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i2
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i2
	b5 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = i7
	l5 = *(*int64)(unsafe.Add(a, uint32(b5)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b5)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = l6
	if l3 == 0 {
		goto ag
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b6 < 0 {
		goto t
	}
	if b6 == 0 {
		goto ag
	}
	switch l2 {
	case 0:
		goto ah
	case 1:
		goto ai
	case 2:
		goto aj
	case 3:
		goto ak
	case 4:
		goto bl
	default:
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = az + 21148
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az + 21920
	jf = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto bn
	}
	d6 = az + 5130
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d6
	if l2 < 3 {
		goto bp
	}
	d7 = 4
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d7
	jg = m.G12
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = m.Env.PyErr_Format(m, jh, az+104287, b)
	a = m.M
h:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if b2 == 0 {
		goto u
	}
	iV = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iV {
		goto u
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = iW
	if iW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
u:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if b3 == 0 {
		goto v
	}
	iX = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < iX {
		goto v
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = iY
	if iY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
v:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if b4 == 0 {
		goto w
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < iZ {
		goto w
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = i0
	if i0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
w:
	i1 = m.G1
	Fn4766(m, i1+21141, 579, i1+922)
	a = m.M
	bh = 0
i:
	m.G0 = b + 240
	return bh
t:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if b1 == 0 {
		goto h
	}
	iT = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < iT {
		goto h
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iU
	if iU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	goto h
x:
	*(*int32)(unsafe.Add(a, uint32(b+176))) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 3
	b0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b0 + 21148
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b0 + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b0 + 21920
	lY = m.G12
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	l4 = m.Env.PyErr_Format(m, lZ, b0+104287, b+160)
	a = m.M
	goto t
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)+232))
	jj = *(*int32)(unsafe.Add(a, uint32(b)+228))
	H = *(*int32)(unsafe.Add(a, uint32(b)+224))
	d8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d8 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = d8 + 1
br:
	ch = 0
	jk = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[103])))
	A = Fn4761(m, jl, ch, ch)
	a = m.M
	if A != 0 {
		goto bs
	}
	d9 = 0
	ef = 586
	eg = d9
	eh = d9
bt:
	ci = 0
	cy = ci
	cz = ef
	cA = l
	cB = eg
	cC = eh
	cD = ci
	cE = ci
al:
	fU = 0
	dJ = cy
	dK = fU
	dL = fU
	dM = cz
	dN = cA
	dO = cB
	dP = cC
	dQ = cD
	dR = cE
am:
	is = m.G1
	Fn4766(m, is+21141, dM, is+922)
	a = m.M
	a8 = dJ
	a9 = dK
	ba = dL
	bb = ch
	bc = dN
	bd = dO
	be = dP
	bf = dQ
	bg = dR
bu:
	if A == 0 {
		goto y
	}
	it = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < it {
		goto y
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iu
	if iu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
y:
	if bd == 0 {
		goto z
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < iv {
		goto z
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = iw
	if iw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
z:
	if be == 0 {
		goto A
	}
	ix = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ix {
		goto A
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = iy
	if iy != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
A:
	if bf == 0 {
		goto B
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < iz {
		goto B
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = iA
	if iA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
B:
	if bg == 0 {
		goto C
	}
	iB = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < iB {
		goto C
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = iC
	if iC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
C:
	if a8 == 0 {
		goto D
	}
	iD = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < iD {
		goto D
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = iE
	if iE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
D:
	if a9 == 0 {
		goto E
	}
	iF = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < iF {
		goto E
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = iG
	if iG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
E:
	if ba == 0 {
		goto F
	}
	iH = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < iH {
		goto F
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = iI
	if iI != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
F:
	if bc == 0 {
		goto G
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < iJ {
		goto G
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = iK
	if iK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
G:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if bW == 0 {
		goto H
	}
	iL = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < iL {
		goto H
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = iM
	if iM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
H:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if bX == 0 {
		goto I
	}
	iN = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iN {
		goto I
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = iO
	if iO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
I:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if bY == 0 {
		goto J
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iP {
		goto J
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = iQ
	if iQ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
J:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if bZ == 0 {
		bh = bb
		goto i
	}
	iR = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iR {
		bh = bb
		goto i
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iS
	if iS != 0 {
		bh = bb
		goto i
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	bh = bb
	goto i
ag:
	switch l2 + -3 {
	case 0:
		cd = 0
		goto an
	case 1:
		goto bv
	default:
		goto bm
	}
ah:
	i8 = m.G1
	i9 = Fn4845(m, l3, l1+l2<<2, b+192, b+224, l2, b6, i8+21148)
	a = m.M
	if i9 < 0 {
		goto t
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dZ != 0 {
		ay = dZ
		goto bw
	}
	ja = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[104])))
	d0 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < d0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = d0 + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bi
	ay = bi
bw:
	if 2 < uint32(l2) {
		l = ay
		goto c
	}
	jb = *(*int32)(unsafe.Add(a, uint32(b+224+l2<<2)))
	if jb != 0 {
		goto by
	}
	dS = l2
	goto x
ai:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)))
	dY = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < dY {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = dY + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ca
	goto ah
aj:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dX {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dX + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b9
	goto ai
ak:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dW {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dW + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = b8
	goto aj
bl:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dV {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dV + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b7
	goto ak
by:
	cb = l2 + 1
	if cb == 3 {
		l = ay
		goto c
	}
	jc = *(*int32)(unsafe.Add(a, uint32(b+224+cb<<2)))
	if jc == 0 {
		dS = cb
		goto x
	}
	cc = l2 + 2
	if cc == 3 {
		l = ay
		goto c
	}
	jd = *(*int32)(unsafe.Add(a, uint32(b+224+cc<<2)))
	if jd == 0 {
		dS = cc
		goto x
	}
	l = ay
	goto c
an:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < d2 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = d2 + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < d3 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = d3 + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(l1)))
	d4 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < d4 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = d4 + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cg
	if cd != 0 {
		l = cd
		goto c
	}
	je = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[104])))
	d5 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < d5 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = d5 + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bk
	l = bk
	goto c
bv:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < d1 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = d1 + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bj
	cd = bj
	goto an
bn:
	d6 = az + 5883
	goto bo
bp:
	d7 = 3
	goto bq
j:
	if U == 0 {
		goto K
	}
	ii = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ii {
		goto K
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ij
	if ij != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
K:
	if X == 0 {
		goto L
	}
	ik = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ik {
		goto L
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = il
	if il != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
L:
	if V == 0 {
		goto M
	}
	im = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < im {
		goto M
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = in
	if in != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
M:
	if W == 0 {
		goto N
	}
	io = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < io {
		goto N
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ip
	if ip != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
N:
	if T == 0 {
		goto O
	}
	iq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < iq {
		goto O
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ir
	if ir != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
O:
	dJ = bS
	dK = bT
	dL = bP
	dM = bR
	dN = bQ
	dO = d
	dP = bV
	dQ = bU
	dR = bO
	goto am
k:
	ig = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ig {
		T = ak
		U = al
		bO = am
		bP = an
		V = ao
		bQ = ap
		bR = ar
		W = as
		X = at
		bS = au
		bT = av
		bU = aw
		bV = ax
		goto j
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ih
	if ih != 0 {
		T = ak
		U = al
		bO = am
		bP = an
		V = ao
		bQ = ap
		bR = ar
		W = as
		X = at
		bS = au
		bT = av
		bU = aw
		bV = ax
		goto j
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	T = ak
	U = al
	bO = am
	bP = an
	V = ao
	bQ = ap
	bR = ar
	W = as
	X = at
	bS = au
	bT = av
	bU = aw
	bV = ax
	goto j
ao:
	G = 0
	ak = G
	al = G
	am = G
	an = G
	ao = ic
	ap = l
	aq = H
	ar = id
	as = G
	at = ie
	au = G
	av = G
	aw = G
	ax = G
	goto k
ap:
	ib = 0
	ic = ib
	id = ia
	ie = ib
	goto ao
aq:
	ia = 591
	goto ap
ar:
	if dB == 0 {
		T = dv
		U = dw
		bO = dx
		bP = dy
		V = dz
		bQ = dA
		bR = dC
		W = dD
		X = dE
		bS = dF
		bT = dG
		bU = dH
		bV = dI
		goto j
	}
	ak = dv
	al = dw
	am = dx
	an = dy
	ao = dz
	ap = dA
	aq = dB
	ar = dC
	as = dD
	at = dE
	au = dF
	av = dG
	aw = dH
	ax = dI
	goto k
P:
	h8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < h8 {
		goto as
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = h9
	if h9 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
as:
	dv = dh
	dw = di
	dx = dq
	dy = dj
	dz = dk
	dA = dn
	dB = dl
	dC = dm
	dD = dr
	dE = ds
	dF = dt
	dG = du
	dH = dp
	dI = do
	goto ar
e:
	h7 = 0
	dh = aU
	di = aV
	dj = aW
	dk = h7
	dl = aX
	dm = aY
	dn = aZ
	do = a0
	dp = a1
	dq = a2
	dr = a3
	ds = h7
	dt = a4
	du = a5
	a7 = a6
	goto P
at:
	dg = 0
	aU = hX
	aV = hY
	aW = dg
	aX = hZ
	aY = h0
	aZ = h1
	a0 = h2
	a1 = h3
	a2 = h4
	a3 = h5
	a4 = dg
	a5 = dg
	a6 = h6
	goto e
Q:
	aj = 0
	hX = aj
	hY = de
	hZ = aj
	h0 = df
	h1 = l
	h2 = aj
	h3 = aj
	h4 = aj
	h5 = aj
	h6 = g
	goto at
l:
	hV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hV {
		goto au
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hW
	if hW != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
au:
	lT = Fn4869(m)
	a = m.M
	if lT != 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	lU = m.G1
	lV = m.G22
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	lX = m.Env.PyErr_Format(m, lW, lU+45284, b+128)
	a = m.M
bI:
	K = 0
	dv = 0
	dw = aa
	dx = K
	dy = K
	dz = K
	dA = l
	dB = bM
	dC = 590
	dD = bN
	dE = K
	dF = K
	dG = K
	dH = K
	dI = K
	goto ar
R:
	cG = 0
	t = cG
	u = cG
	v = cG
	B = cF
f:
	if bw != 0 {
		goto bJ
	}
	kK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kL = m.G32
	fW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if kK != kL {
		goto bK
	}
	if fW <= B {
		goto m
	}
	kM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(kM+B<<2)))
	fX = *(*int32)(unsafe.Add(a, uint32(cH)))
	if fX < 1073741824 {
		cJ = cH
		fZ = fX
		goto av
	}
	cK = cH
aw:
	k = cK
	ae = B + 1
bL:
	f9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	kQ = m.G31
	if f9 == kQ {
		goto bM
	}
	kR = m.G32
	if f9 != kR {
		goto bN
	}
	ga = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ga != 3 {
		aK = ga
		goto ax
	}
	gb = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gc {
		cN = gb
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = gc + 1
	kS = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cN = kS
bO:
	by = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gd {
		ge = cN
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = gd + 1
	kT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ge = kT
bP:
	cO = *(*int32)(unsafe.Add(a, uint32(ge)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(cO)))
	if gf <= 1073741823 {
		gn = gf
		cR = cO
		gp = bx
		gq = by
		goto ay
	}
	aL = cO
	aM = bx
	aN = by
az:
	gr = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gr {
		i = aL
		q = aM
		r = aN
		goto n
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gs
	if gs == 0 {
		gz = k
		gA = aL
		gB = aM
		gC = aN
		goto aA
	}
	i = aL
	q = aM
	r = aN
n:
	if t == 0 {
		goto S
	}
	gD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gD {
		goto S
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gE
	if gE != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
S:
	if u == 0 {
		goto T
	}
	gF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gF {
		goto T
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gG
	if gG != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	if v == 0 {
		goto U
	}
	gH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gH {
		goto U
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gI
	if gI != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	gJ = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[105])))
	cT = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[106])))
	k8 = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, k7, cT, k8)
	a = m.M
	if aP == 0 {
		goto bQ
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gK {
		E = aP
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = gK + 1
	E = aP
aB:
	lc = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[107])))
	ld = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(ld)+72))
	if gO == 0 {
		goto bR
	}
	le = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, E, gN)
	a = m.M
	P = le
bS:
	ah = 593
	if P != 0 {
		goto bT
	}
	gP = 0
	bD = E
	bE = gP
	bF = gP
	bG = ah
V:
	aU = bD
	aV = bE
	aW = i
	aX = bF
	aY = bG
	aZ = n
	a0 = o
	a1 = h
	a2 = p
	a3 = 0
	a4 = q
	a5 = r
	a6 = j
	goto e
bU:
	kJ = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(kJ)+112))
	if fV != 0 {
		cF = -1
		j = bu
		bw = fV
		goto R
	}
	bv = 0
	hX = bv
	hY = bv
	hZ = bv
	h0 = 592
	h1 = n
	h2 = o
	h3 = h
	h4 = p
	h5 = bv
	h6 = bu
	goto at
bV:
	ei = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ei {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ei + 1
bW:
	ej = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[105])))
	cj = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[106])))
	jp = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, jo, cj, jp)
	a = m.M
	if aA == 0 {
		goto bX
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ek {
		D = aA
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ek + 1
	D = aA
aC:
	jt = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[108])))
	ju = *(*int32)(unsafe.Add(a, uint32(D)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(ju)+72))
	if eo == 0 {
		goto bY
	}
	jv = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, D, en)
	a = m.M
	C = jv
bZ:
	ck = 591
	if C != 0 {
		goto b0
	}
	ic = D
	id = ck
	ie = 0
	goto ao
bs:
	ea = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ea {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ea + 1
b1:
	eb = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = A
	ec = 0
	d = m.Env.PyObject_VectorcallMethod(m, jn, b+192, int32(-2147483646), ec)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ed {
		goto aD
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ee
	if ee != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aD:
	if d != 0 {
		goto bV
	}
	ef = 589
	eg = 0
	eh = ec
	goto bt
bX:
	el = m.Env.PyErr_Occurred(m)
	a = m.M
	if el == 0 {
		goto b2
	}
	jq = m.G16
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = m.Env.PyErr_GivenExceptionMatches(m, el, jr)
	a = m.M
	if js == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b2:
	em = Fn4790(m, cj)
	a = m.M
	if em == 0 {
		goto aq
	}
	D = em
	goto aC
bY:
	jw = m.Env.PyObject_GetAttr(m, D, en)
	a = m.M
	C = jw
	goto bZ
b0:
	ep = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ep {
		goto aE
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eq
	if eq != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aE:
	jx = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[110])))
	jy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	es = *(*int32)(unsafe.Add(a, uint32(jy)+72))
	if es == 0 {
		goto b3
	}
	jz = m.T0[es].(func(*base.Module, int32, int32) int32)(m, d, er)
	a = m.M
	c = jz
b4:
	Y = 0
	if c != 0 {
		goto b5
	}
	L = 0
	N = Y
d:
	I = 0
	ak = I
	al = I
	am = I
	an = I
	ao = L
	ap = l
	aq = H
	ar = ck
	as = C
	at = N
	au = I
	av = I
	aw = I
	ax = I
	goto k
b3:
	jA = m.Env.PyObject_GetAttr(m, d, er)
	a = m.M
	c = jA
	goto b4
g:
	kk = *(*int32)(unsafe.Add(a, uint32(C)+4))
	kl = m.G21
	if kk == kl {
		goto b6
	}
	Z = 0
	e4 = b + 196
	e5 = -2147483647
	aB = C
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Z
	aC = Fn4772(m, aB, e4, e5)
	a = m.M
	if Z == 0 {
		goto W
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < e6 {
		goto W
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e7
	if e7 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
W:
	e8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e8 {
		goto aF
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e9
	if e9 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aF:
	fa = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fa {
		goto aG
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fb
	if fb != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aG:
	if aC == 0 {
		ia = ck
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = jj
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = H
	g = m.Env.PyObject_VectorcallMethod(m, kn, b+192, int32(-2147483645), int32(0))
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fc {
		goto aH
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fd
	if fd != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aH:
	fe = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fe {
		goto aI
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ff
	if ff != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aI:
	fg = 0
	if g != 0 {
		goto b8
	}
	cq = 0
	cy = fg
	cz = 590
	cA = l
	cB = d
	cC = cq
	cD = cq
	cE = cq
	goto al
aJ:
	if 1073741823 < cn {
		J = bn
		goto g
	}
	eZ = cn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eZ
	if eZ != 0 {
		J = bn
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	J = bn
	goto g
aK:
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	bn = c
	cn = cm
	goto aJ
b5:
	et = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jB = m.G29
	if et != jB {
		goto b9
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jC = m.G29
	if bl != jC {
		goto ca
	}
	l7 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	l8 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	jD = m.Env.PyFloat_FromDouble(m, base.F64_mul(l7, l8))
	a = m.M
	y = jD
a:
	if y == 0 {
		L = c
		N = Y
		goto d
	}
	eY = y
cb:
	kj = *(*int32)(unsafe.Add(a, uint32(c)))
	bn = eY
	cn = kj
	goto aJ
X:
	l9 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ki = m.Env.PyFloat_FromDouble(m, base.F64_mul(dU, l9))
	a = m.M
	y = ki
	goto a
cc:
	kh = m.Env.PyNumber_Multiply(m, e, c)
	a = m.M
	y = kh
	goto a
Y:
	eO = *(*int32)(unsafe.Add(a, uint32(bm)+48))
	if eO == 0 {
		goto o
	}
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+8))
	if eP == 0 {
		goto o
	}
	j8 = m.G37
	eQ = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, e, c)
	a = m.M
	if j8 != eQ {
		y = eQ
		goto a
	}
	j9 = m.G37
	eR = *(*int32)(unsafe.Add(a, uint32(j9)))
	if 1073741823 < eR {
		goto o
	}
	ka = m.G37
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ka))) = eS
	if eS != 0 {
		goto o
	}
	kb = m.G37
	m.Env.X_Py_Dealloc(m, kb)
	a = m.M
o:
	eT = *(*int32)(unsafe.Add(a, uint32(bm)+52))
	if eT == 0 {
		goto aL
	}
	cl = *(*int32)(unsafe.Add(a, uint32(eT)+8))
	if cl == 0 {
		goto aL
	}
	eU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(eU) {
		goto cd
	}
	kc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	kd = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, c, kc*(1-eU&3))
	a = m.M
	y = kd
	goto a
ce:
	j5 = m.G29
	if bm != j5 {
		goto Y
	}
	eN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(eN) {
		goto cf
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dU = base.F64_convert_i32_s(j6 * (1 - eN&3))
	goto X
aM:
	j3 = m.G28
	eL = *(*int32)(unsafe.Add(a, uint32(j3)+48))
	if eL == 0 {
		goto Y
	}
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+8))
	if eM == 0 {
		goto Y
	}
	j4 = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, e, c)
	a = m.M
	y = j4
	goto a
cg:
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if j2&1 == 0 {
		goto aM
	}
	eK = *(*int32)(unsafe.Add(a, uint32(c)))
	if eK <= 1073741823 {
		goto ch
	}
	J = c
	goto g
ci:
	eH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(eH) {
		goto aM
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eI = j0 * (1 - eH&3)
	if eI != 0 {
		goto cj
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if eJ <= 1073741823 {
		goto ck
	}
	J = c
	goto g
Z:
	eY = e
	goto cb
aN:
	*(*int32)(unsafe.Add(a, uint32(e))) = eG + 1
	goto Z
b9:
	jX = m.G28
	if et != jX {
		goto cc
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jY = m.G28
	if bm != jY {
		goto ce
	}
	eD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(eD) {
		goto cg
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eE = jZ * (1 - eD&3)
	if eE != 0 {
		goto ci
	}
	eF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= eF {
		goto Z
	}
	eG = eF
	goto aN
ca:
	jE = m.G28
	if bl != jE {
		goto cl
	}
	eu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(eu) {
		goto cm
	}
	jF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dT = base.F64_convert_i32_s(jF * (1 - eu&3))
aO:
	i4 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if base.F64_ne(i4, float64(0)) != 0 {
		goto cn
	}
	ev = *(*int32)(unsafe.Add(a, uint32(e)))
	if ev < 1073741824 {
		eG = ev
		goto aN
	}
	goto Z
cl:
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+87)))
	if jI&1 == 0 {
		goto aa
	}
	jJ = m.G29
	ew = *(*int32)(unsafe.Add(a, uint32(jJ)+48))
	if ew == 0 {
		goto aa
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+8))
	if ex == 0 {
		goto aa
	}
	jK = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, e, c)
	a = m.M
	y = jK
	goto a
cm:
	i3 = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(i3, float64(-1)) != 0 {
		dT = i3
		goto aO
	}
	jG = m.Env.PyErr_Occurred(m)
	a = m.M
	if jG != 0 {
		L = c
		N = Y
		goto d
	}
	dT = float64(-1)
	goto aO
cn:
	jH = m.Env.PyFloat_FromDouble(m, base.F64_mul(dT, i4))
	a = m.M
	y = jH
	goto a
aa:
	ey = *(*int32)(unsafe.Add(a, uint32(bl)+48))
	if ey == 0 {
		goto p
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	if ez == 0 {
		goto p
	}
	jL = m.G37
	eA = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, e, c)
	a = m.M
	if jL != eA {
		y = eA
		goto a
	}
	jM = m.G37
	eB = *(*int32)(unsafe.Add(a, uint32(jM)))
	if 1073741823 < eB {
		goto p
	}
	jN = m.G37
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(jN))) = eC
	if eC != 0 {
		goto p
	}
	jO = m.G37
	m.Env.X_Py_Dealloc(m, jO)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 42
	jP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+12))
	jR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jS
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = jQ
	jT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 192
	jU = m.G12
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = m.Env.PyErr_Format(m, jV, jT+104678, b+144)
	a = m.M
	L = c
	N = Y
	goto d
cj:
	j1 = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(eI)*base.I64_extend_i32_s(eE))
	a = m.M
	y = j1
	goto a
ck:
	cm = eJ + 1
	goto aK
ch:
	cm = eK + 1
	goto aK
cf:
	i5 = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(i5, float64(-1)) != 0 {
		dU = i5
		goto X
	}
	j7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j7 == 0 {
		dU = float64(-1)
		goto X
	}
	L = c
	N = Y
	goto d
aL:
	eX = 0
	kg = m.G1
	Fn4888(m, e, c, kg+104203, eX)
	a = m.M
	L = c
	N = eX
	goto d
cd:
	eV = m.Env.PyLong_AsSsize_t(m, e)
	a = m.M
	if eV != -1 {
		eW = eV
		goto co
	}
	ke = m.Env.PyErr_Occurred(m)
	a = m.M
	if ke != 0 {
		L = c
		N = Y
		goto d
	}
	eW = -1
co:
	kf = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, c, eW)
	a = m.M
	y = kf
	goto a
b6:
	co = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(C)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < e0 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = e0 + 1
cp:
	e1 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < e1 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = e1 + 1
cq:
	e2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e2 {
		goto aP
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = e3
	if e3 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aP:
	Z = cp
	e4 = b + 192
	e5 = 2
	aB = co
	goto b7
b8:
	fh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ko = m.G31
	if fh == ko {
		goto cr
	}
	kp = m.G32
	if fh != kp {
		goto cs
	}
	fi = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fi != 4 {
		aD = fi
		goto aQ
	}
	fj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fk {
		cr = fj
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = fk + 1
	kq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cr = kq
ct:
	bp = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fl {
		cs = cr
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = fl + 1
	kr = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cs = kr
cu:
	bq = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fm {
		fn = cs
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = fm + 1
	ks = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fn = ks
cv:
	ct = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(ct)))
	if fo <= 1073741823 {
		fx = fo
		fy = bq
		fz = bo
		fA = bp
		cw = ct
		goto aR
	}
	aE = bq
	aF = bo
	aG = bp
	aH = ct
aS:
	fB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fB {
		n = aE
		o = aF
		h = aG
		p = aH
		goto q
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fC
	if fC == 0 {
		fJ = aE
		fK = aF
		fL = aG
		fM = aH
		fN = g
		goto aT
	}
	n = aE
	o = aF
	h = aG
	p = aH
q:
	fO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fO {
		goto aU
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fP
	if fP != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aU:
	fQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	kH = m.G32
	if fQ == kH {
		goto cw
	}
	kI = m.G31
	if fQ != kI {
		goto cx
	}
cw:
	fR = 0
	fS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fS {
		cF = fR
		j = h
		bw = fR
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fS + 1
	fT = 0
	cF = fT
	j = h
	bw = fT
	goto R
aT:
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
	n = fJ
	o = fK
	h = fL
	p = fM
	goto q
cy:
	fD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fD {
		goto aV
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fE
	if fE != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aV:
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(kB)+112))
	aa = m.T0[aI].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aa != 0 {
		goto cz
	}
	cx = 0
	bK = kA + 21920
	bL = cx
	bM = cx
	bN = cx
	goto l
aW:
	de = 0
	df = 590
	goto Q
cs:
	s = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if s != 0 {
		goto cy
	}
	goto aW
aR:
	*(*int32)(unsafe.Add(a, uint32(cw))) = fx + 1
	aE = fy
	aF = fz
	aG = fA
	aH = cw
	goto aS
cA:
	br = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ft = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ft {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ft + 1
cB:
	bs = *(*int32)(unsafe.Add(a, uint32(g)+20))
	fu = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fu {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = fu + 1
cC:
	bt = *(*int32)(unsafe.Add(a, uint32(g)+24))
	fv = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fv {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = fv + 1
cD:
	cv = *(*int32)(unsafe.Add(a, uint32(g)+28))
	fw = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741824 <= fw {
		aE = bt
		aF = br
		aG = bs
		aH = cv
		goto aS
	}
	fx = fw
	fy = bt
	fz = br
	fA = bs
	cw = cv
	goto aR
aQ:
	if aD < 5 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 4
	kt = m.G1
	ku = m.G22
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = m.Env.PyErr_Format(m, kv, kt+104371, b+96)
	a = m.M
	goto aW
cr:
	fp = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fp == 4 {
		goto cA
	}
	aD = fp
	goto aQ
cE:
	cu = 0
	fq = 590
	if aD < cu {
		de = cu
		df = fq
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	fr = m.G1
	if aD == 1 {
		goto cF
	}
	fs = 21920
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fr + fs
	kx = m.G22
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = m.Env.PyErr_Format(m, ky, fr+45284, b+112)
	a = m.M
	de = cu
	df = fq
	goto Q
cF:
	fs = 104833
	goto cG
cz:
	kC = m.G1
	fF = 0
	O = m.T0[aI].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if O == 0 {
		bK = kC + 104833
		bL = 1
		bM = 0
		bN = fF
		goto l
	}
	kD = m.G1
	ab = m.T0[aI].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if ab == 0 {
		bK = kD + 21920
		bL = 2
		bM = O
		bN = fF
		goto l
	}
	kE = m.G1
	aJ = m.T0[aI].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aJ == 0 {
		bK = kE + 21920
		bL = 3
		bM = O
		bN = ab
		goto l
	}
	fG = 0
	kF = m.T0[aI].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	kG = Fn4868(m, kF, 4)
	a = m.M
	if !(fG <= kG) {
		ac = 0
		ak = aJ
		al = aa
		am = ac
		an = ac
		ao = fG
		ap = l
		aq = O
		ar = 590
		as = ab
		at = s
		au = ac
		av = ac
		aw = ac
		ax = ac
		goto k
	}
	fH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fH {
		n = ab
		o = aa
		h = O
		p = aJ
		goto q
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fI
	if fI != 0 {
		n = ab
		o = aa
		h = O
		p = aJ
		goto q
	}
	fJ = ab
	fK = aa
	fL = O
	fM = aJ
	fN = s
	goto aT
cx:
	bu = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if bu != 0 {
		goto bU
	}
	cy = fg
	cz = 592
	cA = n
	cB = d
	cC = o
	cD = h
	cE = p
	goto al
aX:
	aU = hP
	aV = hQ
	aW = v
	aX = hR
	aY = hS
	aZ = n
	a0 = o
	a1 = h
	a2 = p
	a3 = hT
	a4 = t
	a5 = u
	a6 = hU
	goto e
r:
	hO = 0
	hP = k
	hQ = bI
	hR = hO
	hS = bJ
	hT = hO
	hU = j
	goto aX
aY:
	hP = 0
	hQ = hJ
	hR = hK
	hS = hL
	hT = hM
	hU = hN
	goto aX
ab:
	hH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hH {
		goto aZ
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hI
	if hI != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aZ:
	lO = Fn4869(m)
	a = m.M
	if lO != 0 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = db
	lP = m.G1
	lQ = m.G22
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lS = m.Env.PyErr_Format(m, lR, lP+45284, b+80)
	a = m.M
cH:
	hJ = 0
	hK = dd
	hL = cS
	hM = af
	hN = j
	goto aY
ac:
	dh = c2
	di = c3
	dj = c4
	dk = 0
	dl = c5
	dm = c6
	dn = n
	do = o
	dp = h
	dq = p
	dr = c7
	ds = c8
	dt = c9
	du = da
	a7 = j
	goto P
ad:
	hG = 0
	aU = hG
	aV = cZ
	aW = i
	aX = c0
	aY = c1
	aZ = n
	a0 = o
	a1 = h
	a2 = p
	a3 = hG
	a4 = q
	a5 = r
	a6 = j
	goto e
s:
	hF = 0
	cZ = hF
	c0 = hF
	c1 = bH
	goto ad
a0:
	bH = 593
	goto s
a1:
	bD = ai
	bE = d
	bF = 0
	bG = aR
	goto V
a2:
	bD = ai
	bE = d
	bF = f
	bG = aR
	goto V
ae:
	hE = 0
	c2 = ai
	c3 = d
	c4 = i
	c5 = hE
	c6 = cY
	c7 = hE
	c8 = x
	c9 = q
	da = r
	goto ac
cI:
	lJ = *(*int32)(unsafe.Add(a, uint32(hs)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = lJ
	lK = m.G1
	lL = m.G12
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	lN = m.Env.PyErr_Format(m, lM, lK+61493, b+32)
	a = m.M
	cY = 594
	goto ae
a3:
	cM = 0
	hJ = cM
	hK = cM
	hL = f7
	hM = cM
	hN = f8
	goto aY
m:
	f2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < f2 {
		goto a4
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = f3
	if f3 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a4:
	cL = m.Env.PySequence_List(m, d)
	a = m.M
	if cL != 0 {
		goto cJ
	}
	dJ = t
	dK = u
	dL = v
	dM = 597
	dN = n
	dO = d
	dP = o
	dQ = h
	dR = p
	goto am
bJ:
	f0 = m.T0[bw].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if f0 != 0 {
		k = f0
		ae = B
		goto bL
	}
	f1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f1 == 0 {
		goto m
	}
	kN = m.G23
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = Fn4842(m, f1, kO)
	a = m.M
	if kP != 0 {
		goto cK
	}
	f7 = 592
	f8 = j
	goto a3
av:
	*(*int32)(unsafe.Add(a, uint32(cJ))) = fZ + 1
	cK = cJ
	goto aw
bK:
	if fW <= B {
		goto m
	}
	cI = *(*int32)(unsafe.Add(a, uint32(j+16+B<<2)))
	fY = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < fY {
		cK = cI
		goto aw
	}
	cJ = cI
	fZ = fY
	goto av
cK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
cJ:
	ad = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if ad == 0 {
		f7 = 597
		f8 = cL
		goto a3
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f4 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = f4 + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = cL
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = o
	f5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < f5 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = f5 + 1
cM:
	*(*int32)(unsafe.Add(a, uint32(ad)+24)) = n
	f6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f6 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = f6 + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(ad)+28)) = p
	a8 = t
	a9 = u
	ba = v
	bb = ad
	bc = n
	bd = d
	be = o
	bf = h
	bg = p
	goto bu
aA:
	m.Env.X_Py_Dealloc(m, gz)
	a = m.M
	i = gA
	q = gB
	r = gC
	goto n
bN:
	cS = 592
	w = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if w != 0 {
		goto cO
	}
	bI = 0
	bJ = cS
	goto r
ay:
	*(*int32)(unsafe.Add(a, uint32(cR))) = gn + 1
	aL = cR
	aM = gp
	aN = gq
	goto az
cP:
	bz = *(*int32)(unsafe.Add(a, uint32(k)+16))
	gk = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gk {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = gk + 1
cQ:
	bA = *(*int32)(unsafe.Add(a, uint32(k)+20))
	gl = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gl {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = gl + 1
cR:
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+24))
	gm = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741824 <= gm {
		aL = cQ
		aM = bz
		aN = bA
		goto az
	}
	gn = gm
	cR = cQ
	gp = bz
	gq = bA
	goto ay
ax:
	if aK < 4 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	kU = m.G1
	kV = m.G22
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	kX = m.Env.PyErr_Format(m, kW, kU+104371, b+48)
	a = m.M
	bI = 0
	bJ = 592
	goto r
bM:
	gg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gg == 3 {
		goto cP
	}
	aK = gg
	goto ax
cS:
	cP = 0
	gh = 592
	if aK < cP {
		bI = cP
		bJ = gh
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	gi = m.G1
	if aK == 1 {
		goto cT
	}
	gj = 21920
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gi + gj
	kY = m.G22
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	k0 = m.Env.PyErr_Format(m, kZ, gi+45284, b+64)
	a = m.M
	bI = cP
	bJ = gh
	goto r
cT:
	gj = 104833
	goto cU
cO:
	gt = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gt {
		goto a5
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gu
	if gu != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a5:
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(k2)+112))
	af = m.T0[bB].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if af == 0 {
		gv = 0
		db = k1 + 21920
		dc = gv
		dd = gv
		goto ab
	}
	k3 = m.G1
	ag = m.T0[bB].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if ag == 0 {
		db = k3 + 104833
		dc = 1
		dd = 0
		goto ab
	}
	k4 = m.G1
	aO = m.T0[bB].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if aO == 0 {
		db = k4 + 21920
		dc = 2
		dd = ag
		goto ab
	}
	gw = 0
	k5 = m.T0[bB].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	k6 = Fn4868(m, k5, 3)
	a = m.M
	if !(gw <= k6) {
		c2 = gw
		c3 = aO
		c4 = v
		c5 = ag
		c6 = cS
		c7 = af
		c8 = w
		c9 = t
		da = u
		goto ac
	}
	gx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gx {
		i = aO
		q = af
		r = ag
		goto n
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gy
	if gy != 0 {
		i = aO
		q = af
		r = ag
		goto n
	}
	gz = w
	gA = aO
	gB = af
	gC = ag
	goto aA
bQ:
	gL = m.Env.PyErr_Occurred(m)
	a = m.M
	if gL == 0 {
		goto cV
	}
	k9 = m.G16
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = m.Env.PyErr_GivenExceptionMatches(m, gL, la)
	a = m.M
	if lb == 0 {
		goto a0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cV:
	gM = Fn4790(m, cT)
	a = m.M
	if gM == 0 {
		goto a0
	}
	E = gM
	goto aB
bR:
	lf = m.Env.PyObject_GetAttr(m, E, gN)
	a = m.M
	P = lf
	goto bS
bT:
	gQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gQ {
		goto a6
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gR
	if gR != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a6:
	cU = 0
	gS = Fn4908(m, q, P)
	a = m.M
	if gS < cU {
		cZ = P
		c0 = cU
		c1 = ah
		goto ad
	}
	gT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gT {
		goto a7
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gU
	if gU != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
a7:
	if gS == 0 {
		t = q
		u = r
		v = i
		B = ae
		goto f
	}
	gV = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[105])))
	cV = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[106])))
	lh = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, lg, cV, lh)
	a = m.M
	if aQ == 0 {
		goto cW
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gW {
		F = aQ
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gW + 1
	F = aQ
a8:
	ll = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[112])))
	lm = *(*int32)(unsafe.Add(a, uint32(F)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(lm)+72))
	if g0 == 0 {
		goto cX
	}
	ln = m.T0[g0].(func(*base.Module, int32, int32) int32)(m, F, gZ)
	a = m.M
	Q = ln
cY:
	if Q == 0 {
		cZ = F
		c0 = cU
		c1 = ah
		goto ad
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < g1 {
		goto a9
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = g2
	if g2 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a9:
	g3 = 0
	g4 = Fn4908(m, r, Q)
	a = m.M
	if g3 <= g4 {
		goto cZ
	}
	bD = Q
	bE = g3
	bF = 0
	bG = ah
	goto V
cW:
	gX = m.Env.PyErr_Occurred(m)
	a = m.M
	if gX == 0 {
		goto c0
	}
	li = m.G16
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = m.Env.PyErr_GivenExceptionMatches(m, gX, lj)
	a = m.M
	if lk == 0 {
		bH = ah
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c0:
	gY = Fn4790(m, cV)
	a = m.M
	if gY == 0 {
		bH = ah
		goto s
	}
	F = gY
	goto a8
cX:
	lo = m.Env.PyObject_GetAttr(m, F, gZ)
	a = m.M
	Q = lo
	goto cY
cZ:
	g5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < g5 {
		goto ba
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = g6
	if g6 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ba:
	if g4 == 0 {
		t = q
		u = r
		v = i
		B = ae
		goto f
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g7 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g7 + 1
c1:
	aR = 595
	ai = 0
	g8 = m.Env.PyObject_Size(m, i)
	a = m.M
	if g8 == -1 {
		goto a1
	}
	f = m.Env.PyLong_FromSsize_t(m, g8)
	a = m.M
	if f == 0 {
		goto a1
	}
	g9 = m.Env.PyObject_Size(m, i)
	a = m.M
	if g9 == -1 {
		goto a2
	}
	R = m.Env.PyLong_FromSsize_t(m, g9)
	a = m.M
	if R == 0 {
		goto a2
	}
	lp = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[110])))
	lq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(lq)+72))
	if hb == 0 {
		goto c2
	}
	lr = m.T0[hb].(func(*base.Module, int32, int32) int32)(m, d, ha)
	a = m.M
	S = lr
c3:
	if S != 0 {
		goto c4
	}
	aU = ai
	aV = d
	aW = i
	aX = f
	aY = aR
	aZ = n
	a0 = o
	a1 = h
	a2 = p
	a3 = R
	a4 = q
	a5 = r
	a6 = j
	goto e
c2:
	ls = m.Env.PyObject_GetAttr(m, d, ha)
	a = m.M
	S = ls
	goto c3
c4:
	z = m.Env.PyNumber_Remainder(m, R, S)
	a = m.M
	if z == 0 {
		c2 = ai
		c3 = d
		c4 = i
		c5 = f
		c6 = aR
		c7 = R
		c8 = S
		c9 = q
		da = r
		goto ac
	}
	hc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hc {
		goto bb
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hd
	if hd != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bb:
	he = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < he {
		goto bc
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hf
	if hf != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bc:
	lt = m.G5
	if f == lt {
		goto c5
	}
	lu = *(*int32)(unsafe.Add(a, uint32(z)+4))
	lv = m.G28
	if lu != lv {
		goto af
	}
	hg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(hg) {
		goto c6
	}
	hh = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if 15 < uint32(hh) {
		goto bd
	}
	lw = *(*int32)(unsafe.Add(a, uint32(z)+12))
	hi = lw * (1 - hh&3)
	if hi != 0 {
		goto c7
	}
	hj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hj {
		x = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hj + 1
	x = f
b:
	if x != 0 {
		goto c8
	}
	hn = 0
	dh = ai
	di = d
	dj = i
	dk = z
	dl = f
	dm = aR
	dn = n
	do = o
	dp = h
	dq = p
	dr = hn
	ds = hn
	dt = q
	du = r
	a7 = j
	goto P
c5:
	lD = m.G5
	lE = m.Env.PyNumber_Subtract(m, lD, z)
	a = m.M
	x = lE
	goto b
af:
	lC = Fn4883(m, f, z)
	a = m.M
	x = lC
	goto b
bd:
	lA = m.G28
	hl = *(*int32)(unsafe.Add(a, uint32(lA)+48))
	if hl == 0 {
		goto af
	}
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+4))
	if hm == 0 {
		goto af
	}
	lB = m.T0[hm].(func(*base.Module, int32, int32) int32)(m, f, z)
	a = m.M
	x = lB
	goto b
c6:
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if lz&1 == 0 {
		goto bd
	}
	hk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hk {
		x = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hk + 1
	x = f
	goto b
c7:
	lx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ly = m.Env.PyLong_FromSsize_t(m, lx*(1-hg&3)-hi)
	a = m.M
	x = ly
	goto b
c8:
	ho = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ho {
		goto be
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hp
	if hp != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
be:
	hq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hq {
		goto bf
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hr
	if hr != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bf:
	hs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(hs)+56))
	if cW == 0 {
		goto bg
	}
	lF = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	if lF == 0 {
		goto bg
	}
	cX = 594
	ht = m.G5
	aS = m.Env.PySlice_New(m, ht, x, ht)
	a = m.M
	if aS == 0 {
		cY = cX
		goto ae
	}
	lG = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	aT = m.T0[lG].(func(*base.Module, int32, int32) int32)(m, i, aS)
	a = m.M
	hu = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hu {
		goto bh
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hv
	if hv != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bh:
	if aT == 0 {
		cY = cX
		goto ae
	}
	hw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hw {
		goto bi
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hx
	if hx != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aT
	lH = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	bC = m.Env.PyObject_VectorcallMethod(m, lI, b+192, int32(-2147483646), int32(0))
	a = m.M
	hy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hy {
		goto bj
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hz
	if hz != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bj:
	hA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hA {
		goto bk
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hB
	if hB != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bk:
	if bC == 0 {
		bH = cX
		goto s
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hC {
		t = q
		u = r
		v = i
		B = ae
		goto f
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hD
	if hD != 0 {
		t = q
		u = r
		v = i
		B = ae
		goto f
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	t = q
	u = r
	v = i
	B = ae
	goto f
bg:
	goto cI
}
func Fn9632(m *base.Module) int32 {
	a := m.M
	var ci, b, aL, c, G, cj, ck, cl, cm, cn, aM, H, co, cp, cq, cr int32
	var cs, aN, I, ct, cu, cv, cw, cx, aO, J, cy, cz, cA, cB, cC, aP int32
	var K, cD, cE, cF, cG, cH, aQ, i, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, aR, Z, cS, cT, cU, cV, aS, B, cW, cX, cY, cZ, c0, c1 int32
	var aT, u, c2, c3, c4, c5, c6, c7, c8, aU, L, c9, da, db, dc, dd int32
	var aV, aa, de, df, dg, dh, aW, ab, di, dj, dk, dl, aX, C, dm, dn int32
	var do, dp, dq, dr, aY, j, ds, dt, du, dv, dw, dx, dy, dz, dA, dB int32
	var aZ, a0, aC, dC, dD, dE, a1, f, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var dN, dO, dP, dQ, dR, a2, D, dS, dT, dU, dV, dW, dX, a3, N, dY int32
	var dZ, d0, d1, d2, a4, ac, d3, d4, d5, d6, a5, O, d7, d8, d9, ea int32
	var eb, a6, q, ec, ed, ee, ef, eg, eh, ei, ej, a7, a8, aD, ek, el int32
	var em, a9, ba, aE, en, eo, ep, bb, bc, aF, eq, er, es, bd, be, aG int32
	var et, eu, ev, bf, bg, aH, ew, ex, ey, bh, n, ez, eA, eB, eC, eD int32
	var eE, eF, eG, eH, bi, h, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR int32
	var eS, bj, k, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, bk, r, e3 int32
	var e4, e5, e6, e7, e8, e9, bl, E, fa, fb, fc, fd, fe, ff, bm, ad int32
	var fg, fh, fi, fj, bn, P, fk, fl, fm, fn, fo, bo, v, fp, fq, fr int32
	var fs, ft, fu, bp, Q, fv, fw, fx, fy, fz, bq, o, fA, fB, fC, fD int32
	var fE, br, fF, fG, fH, bs, ae, fI, fJ, fK, fL, bt, s, fM, fN, fO int32
	var fP, fQ, fR, fS, fT, bu, af, fU, fV, fW, fX, bv, d, fY, fZ, f0 int32
	var f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, bw, gb, gc, gd, ge, gf int32
	var bx, e, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, aI, gs, gt int32
	var gu, gv, gw, by, g, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH int32
	var gI, gJ, bz, F, gK, gL, gM, gN, gO, gP, bA, w, gQ, gR, gS, gT int32
	var gU, gV, gW, bB, ag, gX, gY, gZ, g0, bC, x, g1, g2, g3, g4, g5 int32
	var g6, g7, bD, ah, g8, g9, ha, hb, bE, ai, hc, hd, he, hf, bF, aj int32
	var hg, hh, hi, hj, bG, ak, hk, hl, hm, hn, bH, al, ho, hp, hq, hr int32
	var bI, am, hs, ht, hu, hv, bJ, an, hw, hx, hy, hz, bK, ao, hA, hB int32
	var hC, hD, bL, ap, hE, hF, hG, hH, bM, aq, hI, hJ, hK, hL, bN, ar int32
	var hM, hN, hO, hP, bO, as, hQ, hR, hS, hT, bP, at, hU, hV, hW, hX int32
	var bQ, R, hY, hZ, h0, h1, h2, bR, S, h3, h4, h5, h6, h7, bS, T int32
	var h8, h9, ia, ib, ic, bT, U, id, ie, ig, ih, ii, bU, V, ij, ik int32
	var il, im, in, bV, W, io, ip, iq, ir, is, bW, au, it, iu, iv, iw int32
	var bX, X, ix, iy, iz, iA, iB, bY, av, iC, iD, iE, iF, bZ, Y, iG int32
	var iH, iI, iJ, iK, b0, aw, iL, iM, iN, iO, b1, y, iP, iQ, iR, iS int32
	var iT, iU, iV, b2, z, iW, iX, iY, iZ, i0, i1, i2, b3, ax, i3, i4 int32
	var i5, i6, b4, p, i7, i8, i9, ja, jb, jc, jd, je, jf, b5, l, jg int32
	var jh, ji, jj, jk, jl, b6, jm, jn, jo, b7, t, jp, jq, jr, js, jt int32
	var ju, jv, jw, b8, ay, jx, jy, jz, jA, b9, az, jB, jC, jD, jE, ca int32
	var A, jF, jG, jH, jI, jJ, jK, jL, cb, aA, jM, jN, jO, jP, cc, cd int32
	var ce, aJ, cf, aK, cg, ch, aB int32
	var jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5 int64
	var j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl int64
	var km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB int64
	var kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR int64
	var kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7 int64
	var k8, k9 int64
	ci = m.G0
	b = ci - 720
	m.G0 = b
	aL = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		aB = aL
		goto b
	}
	G = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = ck
	jQ = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = jQ
	cl = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[117])))
	cm = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[118])))
	cn = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[119])))
	aM = Fn9663(m, b+632, b+640, cl, cm, cn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[120]))) = aM
	if aM == 0 {
		goto a
	}
	H = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = cp
	jR = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jR
	cq = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[117])))
	cr = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[124])))
	cs = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[125])))
	aN = Fn9663(m, b+624, b+640, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[126]))) = aN
	if aN == 0 {
		goto a
	}
	I = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = cu
	jS = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = jS
	cv = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[117])))
	cw = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[129])))
	cx = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[130])))
	aO = Fn9663(m, b+616, b+640, cv, cw, cx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[131]))) = aO
	if aO == 0 {
		goto a
	}
	J = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = cz
	jT = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = jT
	cA = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[117])))
	cB = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[129])))
	cC = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[134])))
	aP = Fn9663(m, b+608, b+640, cA, cB, cC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[135]))) = aP
	if aP == 0 {
		goto a
	}
	K = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = cE
	jU = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jU
	cF = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[117])))
	cG = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[129])))
	cH = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[138])))
	aQ = Fn9663(m, b+600, b+640, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[139]))) = aQ
	if aQ == 0 {
		goto a
	}
	i = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[117])))
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[147])))
	cR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[148])))
	jV = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jV
	aR = Fn9663(m, b+592, b+640, cP, cQ, cR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[150]))) = aR
	if aR == 0 {
		goto a
	}
	Z = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = cS
	jW = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = jW
	cT = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[117])))
	cU = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[153])))
	cV = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[154])))
	aS = Fn9663(m, b+584, b+640, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[155]))) = aS
	if aS == 0 {
		goto a
	}
	B = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = cY
	jX = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jX
	cZ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[117])))
	c0 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[159])))
	c1 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[160])))
	aT = Fn9663(m, b+576, b+640, cZ, c0, c1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[161]))) = aT
	if aT == 0 {
		goto a
	}
	u = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = c5
	jY = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = jY
	c6 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[117])))
	c7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[167])))
	c8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[168])))
	aU = Fn9663(m, b+568, b+640, c6, c7, c8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[169]))) = aU
	if aU == 0 {
		goto a
	}
	L = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = da
	jZ = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jZ
	db = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[117])))
	dc = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[172])))
	dd = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[173])))
	aV = Fn9663(m, b+560, b+640, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[174]))) = aV
	if aV == 0 {
		goto a
	}
	aa = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = de
	j0 = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j0
	df = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[117])))
	dg = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[124])))
	dh = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[176])))
	aW = Fn9663(m, b+552, b+640, df, dg, dh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[177]))) = aW
	if aW == 0 {
		goto a
	}
	ab = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = di
	j1 = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = j1
	dj = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[117])))
	dk = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[179])))
	dl = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[180])))
	aX = Fn9663(m, b+544, b+640, dj, dk, dl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[181]))) = aX
	if aX == 0 {
		goto a
	}
	C = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = do
	j2 = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j2
	dp = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[117])))
	dq = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[186])))
	dr = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[187])))
	aY = Fn9663(m, b+536, b+640, dp, dq, dr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[188]))) = aY
	if aY == 0 {
		goto a
	}
	j = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[117])))
	dA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[192])))
	dB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[193])))
	j3 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j3
	aZ = Fn9663(m, b+528, b+640, dz, dA, dB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[195]))) = aZ
	if aZ == 0 {
		goto a
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = a0
	aC = m.G1
	j4 = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j4
	dC = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[117])))
	dD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[197])))
	dE = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[198])))
	a1 = Fn9663(m, b+520, b+640, dC, dD, dE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[199]))) = a1
	if a1 == a0 {
		goto a
	}
	f = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = dO
	j5 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = j5
	dP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[117])))
	dQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[206])))
	dR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[207])))
	a2 = Fn9663(m, b+512, b+640, dP, dQ, dR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[208]))) = a2
	if a2 == 0 {
		goto a
	}
	D = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = dU
	j6 = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j6
	dV = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[117])))
	dW = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[210])))
	dX = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[211])))
	a3 = Fn9663(m, b+504, b+640, dV, dW, dX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[212]))) = a3
	if a3 == 0 {
		goto a
	}
	N = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = dZ
	j7 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = j7
	d0 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[117])))
	d1 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[215])))
	d2 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[216])))
	a4 = Fn9663(m, b+496, b+640, d0, d1, d2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[217]))) = a4
	if a4 == 0 {
		goto a
	}
	ac = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = d3
	j8 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = j8
	d4 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[117])))
	d5 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[219])))
	d6 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[220])))
	a5 = Fn9663(m, b+488, b+640, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[221]))) = a5
	if a5 == 0 {
		goto a
	}
	O = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = d8
	j9 = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = j9
	d9 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[117])))
	ea = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[223])))
	eb = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[224])))
	a6 = Fn9663(m, b+480, b+640, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[225]))) = a6
	if a6 == 0 {
		goto a
	}
	q = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = eg
	ka = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ka
	eh = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[117])))
	ei = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[228])))
	ej = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[229])))
	a7 = Fn9663(m, b+472, b+640, eh, ei, ej, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[230]))) = a7
	if a7 == 0 {
		goto a
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = a8
	aD = m.G1
	kb = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = kb
	ek = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[117])))
	el = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[232])))
	em = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[233])))
	a9 = Fn9663(m, b+464, b+640, ek, el, em, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[234]))) = a9
	if a9 == a8 {
		goto a
	}
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = ba
	aE = m.G1
	kc = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = kc
	en = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[117])))
	eo = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[236])))
	ep = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[233])))
	bb = Fn9663(m, b+456, b+640, en, eo, ep, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[237]))) = bb
	if bb == ba {
		goto a
	}
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = bc
	aF = m.G1
	kd = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kd
	eq = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[117])))
	er = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[239])))
	es = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[240])))
	bd = Fn9663(m, b+448, b+640, eq, er, es, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[241]))) = bd
	if bd == bc {
		goto a
	}
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = be
	aG = m.G1
	ke = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ke
	et = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[117])))
	eu = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[243])))
	ev = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[244])))
	bf = Fn9663(m, b+440, b+640, et, eu, ev, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[245]))) = bf
	if bf == be {
		goto a
	}
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = bg
	aH = m.G1
	kf = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kf
	ew = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[117])))
	ex = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[247])))
	ey = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[244])))
	bh = Fn9663(m, b+432, b+640, ew, ex, ey, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[248]))) = bh
	if bh == bg {
		goto a
	}
	n = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = eE
	kg = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kg
	eF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[117])))
	eG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[251])))
	eH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[252])))
	bi = Fn9663(m, b+424, b+640, eF, eG, eH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[253]))) = bi
	if bi == 0 {
		goto a
	}
	h = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[117])))
	eR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[254])))
	eS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[255])))
	kh = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kh
	bj = Fn9663(m, b+416, b+640, eQ, eR, eS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[257]))) = bj
	if bj == 0 {
		goto a
	}
	k = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[117])))
	e1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[258])))
	e2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[259])))
	ki = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ki
	bk = Fn9663(m, b+408, b+640, e0, e1, e2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[261]))) = bk
	if bk == 0 {
		goto a
	}
	r = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = e5
	kj = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+652)) = kj
	e6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = e6
	kk = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = kk
	e7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[117])))
	e8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[265])))
	e9 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[266])))
	bl = Fn9663(m, b+400, b+640, e7, e8, e9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[267]))) = bl
	if bl == 0 {
		goto a
	}
	E = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = fc
	kl = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = kl
	fd = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[117])))
	fe = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[271])))
	ff = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[272])))
	bm = Fn9663(m, b+392, b+640, fd, fe, ff, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[273]))) = bm
	if bm == 0 {
		goto a
	}
	ad = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = fg
	km = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = km
	fh = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[117])))
	fi = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[275])))
	fj = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[276])))
	bn = Fn9663(m, b+384, b+640, fh, fi, fj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[277]))) = bn
	if bn == 0 {
		goto a
	}
	P = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = fl
	kn = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[279])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = kn
	fm = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[117])))
	fn = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[280])))
	fo = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[281])))
	bo = Fn9663(m, b+376, b+640, fm, fn, fo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[282]))) = bo
	if bo == 0 {
		goto a
	}
	v = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = fr
	ko = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+652)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = kp
	fs = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[117])))
	ft = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[265])))
	fu = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[284])))
	bp = Fn9663(m, b+368, b+640, fs, ft, fu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[285]))) = bp
	if bp == 0 {
		goto a
	}
	Q = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = fw
	kq = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = kq
	fx = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[117])))
	fy = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[287])))
	fz = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[288])))
	bq = Fn9663(m, b+360, b+640, fx, fy, fz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[289]))) = bq
	if bq == 0 {
		goto a
	}
	o = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fE
	br = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = br
	kr = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = kr
	fF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[117])))
	fG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[292])))
	fH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[293])))
	bs = Fn9663(m, b+352, b+640, fF, fG, fH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[294]))) = bs
	if bs == 0 {
		goto a
	}
	ae = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = fI
	ks = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ks
	fJ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[117])))
	fK = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[296])))
	fL = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[297])))
	bt = Fn9663(m, b+344, b+640, fJ, fK, fL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[298]))) = bt
	if bt == 0 {
		goto a
	}
	s = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fQ
	kt = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kt
	fR = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[117])))
	fS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[303])))
	fT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[304])))
	bu = Fn9663(m, b+336, b+640, fR, fS, fT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[305]))) = bu
	if bu == 0 {
		goto a
	}
	af = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = fU
	ku = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ku
	fV = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[117])))
	fW = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[275])))
	fX = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[307])))
	bv = Fn9663(m, b+328, b+640, fV, fW, fX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[308]))) = bv
	if bv == 0 {
		goto a
	}
	d = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = ga
	bw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = bw
	gb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = gc
	kv = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = kv
	gd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	ge = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[317])))
	gf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[318])))
	bx = Fn9663(m, b+320, b+640, gd, ge, gf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[319]))) = bx
	if bx == 0 {
		goto a
	}
	e = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = gr
	aI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = aI
	gs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = gt
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = aI
	kw = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kw
	gu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117])))
	gv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[321])))
	gw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[322])))
	by = Fn9663(m, b+312, b+640, gu, gv, gw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[323]))) = by
	if by == 0 {
		goto a
	}
	g = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = gG
	kx = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kx
	gH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[117])))
	gI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[265])))
	gJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[326])))
	bz = Fn9663(m, b+304, b+640, gH, gI, gJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[327]))) = bz
	if bz == 0 {
		goto a
	}
	F = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = gM
	ky = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ky
	gN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[117])))
	gO = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[329])))
	gP = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[330])))
	bA = Fn9663(m, b+296, b+640, gN, gO, gP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[331]))) = bA
	if bA == 0 {
		goto a
	}
	w = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = gT
	kz = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = kz
	gU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[117])))
	gV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[335])))
	gW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[336])))
	bB = Fn9663(m, b+288, b+640, gU, gV, gW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[337]))) = bB
	if bB == 0 {
		goto a
	}
	ag = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = gX
	kA = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = kA
	gY = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[117])))
	gZ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[296])))
	g0 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[339])))
	bC = Fn9663(m, b+280, b+640, gY, gZ, g0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[340]))) = bC
	if bC == 0 {
		goto a
	}
	x = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = g4
	kB = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[341])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = kB
	g5 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[117])))
	g6 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[303])))
	g7 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[342])))
	bD = Fn9663(m, b+272, b+640, g5, g6, g7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[343]))) = bD
	if bD == 0 {
		goto a
	}
	ah = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = g8
	kC = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[344])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = kC
	g9 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[117])))
	ha = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[124])))
	hb = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[345])))
	bE = Fn9663(m, b+264, b+640, g9, ha, hb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[346]))) = bE
	if bE == 0 {
		goto a
	}
	ai = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hc
	kD = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[347])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = kD
	hd = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[117])))
	he = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[280])))
	hf = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[348])))
	bF = Fn9663(m, b+256, b+640, hd, he, hf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[349]))) = bF
	if bF == 0 {
		goto a
	}
	aj = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hg
	kE = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = kE
	hh = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[117])))
	hi = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[275])))
	hj = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[342])))
	bG = Fn9663(m, b+248, b+640, hh, hi, hj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[351]))) = bG
	if bG == 0 {
		goto a
	}
	ak = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hk
	kF = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = kF
	hl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[117])))
	hm = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[353])))
	hn = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[354])))
	bH = Fn9663(m, b+240, b+640, hl, hm, hn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[355]))) = bH
	if bH == 0 {
		goto a
	}
	al = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = ho
	kG = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = kG
	hp = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[117])))
	hq = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[311])))
	hr = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[354])))
	bI = Fn9663(m, b+232, b+640, hp, hq, hr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[357]))) = bI
	if bI == 0 {
		goto a
	}
	am = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hs
	kH = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[358])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = kH
	ht = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[117])))
	hu = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[313])))
	hv = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[354])))
	bJ = Fn9663(m, b+224, b+640, ht, hu, hv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[359]))) = bJ
	if bJ == 0 {
		goto a
	}
	an = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hw
	kI = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[360])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = kI
	hx = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[117])))
	hy = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[361])))
	hz = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[362])))
	bK = Fn9663(m, b+216, b+640, hx, hy, hz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[363]))) = bK
	if bK == 0 {
		goto a
	}
	ao = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hA
	kJ = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = kJ
	hB = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[117])))
	hC = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[365])))
	hD = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[342])))
	bL = Fn9663(m, b+208, b+640, hB, hC, hD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[366]))) = bL
	if bL == 0 {
		goto a
	}
	ap = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hE
	kK = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[367])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = kK
	hF = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[117])))
	hG = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[368])))
	hH = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[369])))
	bM = Fn9663(m, b+200, b+640, hF, hG, hH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[370]))) = bM
	if bM == 0 {
		goto a
	}
	aq = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hI
	kL = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[371])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = kL
	hJ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[117])))
	hK = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[309])))
	hL = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[372])))
	bN = Fn9663(m, b+192, b+640, hJ, hK, hL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[373]))) = bN
	if bN == 0 {
		goto a
	}
	ar = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hM
	kM = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[374])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = kM
	hN = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[117])))
	hO = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[136])))
	hP = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[375])))
	bO = Fn9663(m, b+184, b+640, hN, hO, hP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[376]))) = bO
	if bO == 0 {
		goto a
	}
	as = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hQ
	kN = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[377])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = kN
	hR = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[117])))
	hS = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[378])))
	hT = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[354])))
	bP = Fn9663(m, b+176, b+640, hR, hS, hT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[379]))) = bP
	if bP == 0 {
		goto a
	}
	at = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hU
	kO = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[380])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = kO
	hV = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[117])))
	hW = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[381])))
	hX = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[345])))
	bQ = Fn9663(m, b+168, b+640, hV, hW, hX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[382]))) = bQ
	if bQ == 0 {
		goto a
	}
	R = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = hZ
	kP = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[383])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = kP
	h0 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[117])))
	h1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[384])))
	h2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[385])))
	bR = Fn9663(m, b+160, b+640, h0, h1, h2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[386]))) = bR
	if bR == 0 {
		goto a
	}
	S = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = h4
	kQ = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[387])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = kQ
	h5 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[117])))
	h6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[388])))
	h7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[389])))
	bS = Fn9663(m, b+152, b+640, h5, h6, h7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[390]))) = bS
	if bS == 0 {
		goto a
	}
	T = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = h9
	kR = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kR
	ia = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[117])))
	ib = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[393])))
	ic = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[394])))
	bT = Fn9663(m, b+144, b+640, ia, ib, ic, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[395]))) = bT
	if bT == 0 {
		goto a
	}
	U = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = ie
	kS = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[396])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kS
	ig = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[117])))
	ih = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[397])))
	ii = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[398])))
	bU = Fn9663(m, b+136, b+640, ig, ih, ii, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[399]))) = bU
	if bU == 0 {
		goto a
	}
	V = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = ik
	kT = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[400])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kT
	il = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[117])))
	im = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[401])))
	in = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[402])))
	bV = Fn9663(m, b+128, b+640, il, im, in, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[403]))) = bV
	if bV == 0 {
		goto a
	}
	W = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = ip
	kU = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kU
	iq = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[117])))
	ir = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[405])))
	is = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[406])))
	bW = Fn9663(m, b+120, b+640, iq, ir, is, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[407]))) = bW
	if bW == 0 {
		goto a
	}
	au = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = it
	kV = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kV
	iu = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[117])))
	iv = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[409])))
	iw = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[345])))
	bX = Fn9663(m, b+112, b+640, iu, iv, iw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[410]))) = bX
	if bX == 0 {
		goto a
	}
	X = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = iy
	kW = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[411])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kW
	iz = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[117])))
	iA = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[412])))
	iB = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[385])))
	bY = Fn9663(m, b+104, b+640, iz, iA, iB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[413]))) = bY
	if bY == 0 {
		goto a
	}
	av = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = iC
	kX = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[414])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kX
	iD = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[117])))
	iE = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[415])))
	iF = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[416])))
	bZ = Fn9663(m, b+96, b+640, iD, iE, iF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[417]))) = bZ
	if bZ == 0 {
		goto a
	}
	Y = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = iH
	kY = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[419])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kY
	iI = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[117])))
	iJ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[420])))
	iK = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[421])))
	b0 = Fn9663(m, b+88, b+640, iI, iJ, iK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[422]))) = b0
	if b0 == 0 {
		goto a
	}
	aw = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = iL
	kZ = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[423])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kZ
	iM = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[117])))
	iN = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[424])))
	iO = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[345])))
	b1 = Fn9663(m, b+80, b+640, iM, iN, iO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[425]))) = b1
	if b1 == 0 {
		goto a
	}
	y = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = iS
	k0 = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[428])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k0
	iT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[117])))
	iU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[429])))
	iV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[430])))
	b2 = Fn9663(m, b+72, b+640, iT, iU, iV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[431]))) = b2
	if b2 == 0 {
		goto a
	}
	z = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = iX
	iY = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = iZ
	k1 = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k1
	i0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[117])))
	i1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[435])))
	i2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[436])))
	b3 = Fn9663(m, b+64, b+640, i0, i1, i2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[437]))) = b3
	if b3 == 0 {
		goto a
	}
	ax = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = i3
	k2 = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[438])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k2
	i4 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[117])))
	i5 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[439])))
	i6 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[369])))
	b4 = Fn9663(m, b+56, b+640, i4, i5, i6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[440]))) = b4
	if b4 == 0 {
		goto a
	}
	p = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = jc
	k3 = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[442])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k3
	jd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[117])))
	je = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[265])))
	jf = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[443])))
	b5 = Fn9663(m, b+48, b+640, jd, je, jf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[444]))) = b5
	if b5 == 0 {
		goto a
	}
	l = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = jl
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = b6
	jm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[117])))
	jn = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[449])))
	jo = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[450])))
	k4 = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k4
	b7 = Fn9663(m, b+40, b+640, jm, jn, jo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[452]))) = b7
	if b7 == 0 {
		goto a
	}
	t = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = jt
	k5 = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[453])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k5
	ju = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[117])))
	jv = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[454])))
	jw = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[455])))
	b8 = Fn9663(m, b+32, b+640, ju, jv, jw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[456]))) = b8
	if b8 == 0 {
		goto a
	}
	ay = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = jx
	k6 = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[457])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k6
	jy = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[117])))
	jz = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[287])))
	jA = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[458])))
	b9 = Fn9663(m, b+24, b+640, jy, jz, jA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[459]))) = b9
	if b9 == 0 {
		goto a
	}
	az = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = jB
	k7 = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k7
	jC = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[117])))
	jD = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[296])))
	jE = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[461])))
	ca = Fn9663(m, b+16, b+640, jC, jD, jE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[462]))) = ca
	if ca == 0 {
		goto a
	}
	A = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = jI
	k8 = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[463])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k8
	jJ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[117])))
	jK = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[303])))
	jL = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[464])))
	cb = Fn9663(m, b+8, b+640, jJ, jK, jL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[465]))) = cb
	if cb == 0 {
		goto a
	}
	aA = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = jM
	k9 = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[466])))
	*(*int64)(unsafe.Add(a, uint32(b))) = k9
	jN = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[117])))
	jO = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[271])))
	jP = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[467])))
	cc = Fn9663(m, b, b+640, jN, jO, jP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[468]))) = cc
	if cc == 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		aB = 0
		goto b
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ce
	aJ = 0
	if ce == aJ {
		ch = aJ
		goto c
	}
	aB = aJ
b:
	m.G0 = b + 720
	return aB
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aB = ch
	goto b
a:
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cf {
		aB = aL
		goto b
	}
	aK = -1
	cg = cf + aK
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	if cg != 0 {
		aB = aK
		goto b
	}
	ch = aK
	goto c
}
func Fn9795(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ap, fi, b, c, bN, fj, a4, bO, bP, bQ, S, D, a5, fk, f, bR int32
	var bS, fl, fm, bT, fn, fo, fp, fq, bU, bV, bW, a6, bX, fr, a7, fs int32
	var V, bY, bZ, ft, fu, fv, b0, t, fw, b1, fx, b2, fy, fz, u, b3 int32
	var b4, fA, fB, aq, a8, b5, b6, b7, b8, W, b9, ca, cb, fC, ar, cc int32
	var cd, ce, cf, as, d, cg, ch, fD, fE, fF, fG, ci, cj, ck, cl, at int32
	var cm, fH, fI, cn, a9, co, cp, cq, fJ, ba, fK, X, cr, cs, fL, fM int32
	var fN, ct, bb, bc, bd, be, bf, K, fO, cu, fP, cv, fQ, fR, k, bg int32
	var cw, cx, fS, Y, fT, fU, bh, fV, fW, fX, v, cy, fY, fZ, f0, f1 int32
	var f2, bi, cz, cA, cB, f3, Z, cC, cD, cE, cF, f4, bj, f5, aa, cG int32
	var cH, f6, f7, f8, cI, w, f9, cJ, ga, cK, gb, gc, l, E, cL, cM int32
	var cN, cO, gd, ge, x, cP, bk, cQ, cR, cS, ab, cT, gf, bl, gg, ac int32
	var cU, cV, gh, gi, gj, cW, y, gk, cX, gl, cY, gm, gn, p, cZ, c0 int32
	var c1, c2, gp, gq, z, c3, bm, c4, c5, c6, L, gr, bn, c7, c8, gs int32
	var gt, gu, au, gv, c9, da, gw, gx, gy, av, gz, gA, aw, db, dc, gB int32
	var gC, gD, ax, gE, gF, ay, dd, de, gG, gH, gI, az, gJ, gK, aA, df int32
	var dg, gL, gM, gN, ad, dh, gO, aB, di, gP, gQ, dj, dk, dl, dm, bo int32
	var gR, gS, aC, dn, do, gT, gU, gV, aD, gW, gX, aE, dp, dq, gY, gZ int32
	var g0, ae, dr, g1, aF, ds, g2, g3, af, g4, bp, N, g5, dt, bq, du int32
	var br, dv, g6, n, O, j, dw, dx, g7, bs, g8, ag, dy, dz, g9, ha int32
	var hb, dA, A, hc, dB, hd, dC, he, hf, r, dD, dE, hg, hh, T, U int32
	var dF, dG, bt, bu, dH, dI, aG, F, aH, P, dJ, B, dK, dL, bv, dM int32
	var dN, dO, dP, aI, dQ, hi, hj, dR, dS, dT, dU, dV, dW, dX, dY, dZ int32
	var Q, d0, aJ, d1, d2, d3, aK, d4, d5, bw, d6, d7, d8, hk, e, hl int32
	var R, hm, q, hn, ho, hp, ah, bx, by, d9, ea, bz, bA, eb, bB, hq int32
	var bC, ec, hr, ed, bD, ee, bE, bF, ef, eg, bG, eh, hs, o, aL, ht int32
	var hu, ei, aM, hv, bH, hw, ai, ej, ek, hx, hy, hz, el, C, hA, em int32
	var hB, en, hC, hD, s, eo, ep, eq, er, aN, es, hE, hF, et, eu, aO int32
	var ev, ew, ex, aP, ey, ez, eA, aQ, eB, eC, eD, aR, eE, eF, eG, eH int32
	var eI, eJ, eK, bI, bJ, aj, ak, al, eL, aS, eM, eN, eO, eP, eQ, eR int32
	var eS, eT, eU, G, H, eV, eW, eX, g, h, i, eY, eZ, aT, aU, aV int32
	var aW, aX, aY, e0, e1, bK, e2, bL, am, an, aZ, e3, e4, a0, e5, e6 int32
	var e7, e8, e9, fa, fb, hG, a1, a2, a3, bM, fc, I, J, ao, fd, fe int32
	var ff, fg, fh int32
	_ = fq
	ap = 0
	fi = m.G0
	b = fi - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap
	c = m.Env.PyList_New(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto aE
	}
	bN = 0
	bc = ap
	bd = 162
	be = bN
	bf = bN
N:
	bK = bc
	e2 = bd
	bL = be
	am = bf
	an = 0
aF:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aZ == 0 {
		goto k
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e3 {
		goto k
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e4
	if e4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
k:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if a0 == 0 {
		goto l
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e5 {
		goto l
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = e6
	if e6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
l:
	if am == 0 {
		goto m
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e7 {
		goto m
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e8
	if e8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
m:
	if an == 0 {
		goto n
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e9 {
		goto n
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fa
	if fa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
n:
	fb = m.G1
	Fn9652(m, fb+5799, e2, fb+2501)
	a = m.M
	if c != 0 {
		goto aG
	}
	I = bK
	J = bL
	ao = 0
e:
	if I == 0 {
		goto o
	}
	fd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fd {
		goto o
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fe
	if fe != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
o:
	if J == 0 {
		goto p
	}
	ff = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ff {
		goto p
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fg
	if fg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	m.G0 = b + 32
	return ao
O:
	if 1073741823 < bM {
		I = a1
		J = a2
		ao = a3
		goto e
	}
	fc = bM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fc
	if fc != 0 {
		I = a1
		J = a2
		ao = a3
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	I = a1
	J = a2
	ao = a3
	goto e
f:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aY == 0 {
		goto q
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e0 {
		goto q
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e1
	if e1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
q:
	bK = aU
	e2 = aT
	bL = aW
	am = aV
	an = aX
	goto aF
P:
	eZ = 0
	aT = 166
	aU = f
	aV = eZ
	aW = D
	aX = eZ
	goto f
Q:
	aT = 166
	aU = f
	aV = eY
	aW = D
	aX = 0
	goto f
a:
	aT = g
	aU = f
	aV = h
	aW = d
	aX = i
	goto f
R:
	fO = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[136])))
	fP = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(fP)+72))
	if cv == 0 {
		goto aH
	}
	fQ = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, K, cu)
	a = m.M
	k = fQ
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	bg = 170
	if k == 0 {
		eW = bg
		eX = as
		goto S
	}
	cw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cw {
		goto T
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cx
	if cx != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	fS = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[469])))
	fT = m.G5
	if Y != fT {
		goto aJ
	}
	fU = m.G5
	if k != fU {
		goto g
	}
	Z = 1
h:
	cC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cC {
		goto U
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cD
	if cD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cE
	if Z == cE {
		goto aK
	}
	cF = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[470])))
	bj = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[471])))
	f5 = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, f4, bj, f5)
	a = m.M
	if aa == 0 {
		goto aL
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cG {
		w = aa
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cG + 1
	w = aa
V:
	f9 = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[141])))
	ga = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(ga)+72))
	if cK == 0 {
		goto aM
	}
	gb = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, w, cJ)
	a = m.M
	l = gb
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	E = 171
	if l == 0 {
		G = E
		H = w
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cL {
		goto W
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cM
	if cM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	cN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cN {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cN + 1
aO:
	cO = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	x = m.Env.PyObject_VectorcallMethod(m, ge, b+12, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	cP = *(*int32)(unsafe.Add(a, uint32(l)))
	if cP < 1073741824 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
r:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	if x == ab {
		eW = E
		eX = ab
		goto S
	}
	cT = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[470])))
	bl = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[471])))
	gg = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, gf, bl, gg)
	a = m.M
	if ac == 0 {
		goto aQ
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cU {
		y = ac
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cU + 1
	y = ac
X:
	gk = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[141])))
	gl = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(gl)+72))
	if cY == 0 {
		goto aR
	}
	gm = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, y, cX)
	a = m.M
	p = gm
aS:
	if p != 0 {
		goto aT
	}
	g = 172
	h = ab
	i = y
	goto a
aE:
	fj = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[474])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a4
	bO = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bO {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bO + 1
aU:
	fh = 16
	bP = b + fh
	bQ = 0
	S = bQ
	D = bQ
	a5 = fh
aV:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f = *(*int32)(unsafe.Add(a, uint32(fk+a5)))
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bR {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bR + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	bS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fl = m.G27
	if bS == fl {
		goto Y
	}
	fm = m.G5
	if f == fm {
		goto Y
	}
	bT = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bT + 22063
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fn
	fo = m.G12
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = m.Env.PyErr_Format(m, fp, bT+21685, b)
	a = m.M
	bU = 0
	aT = 165
	aU = S
	aV = bU
	aW = D
	aX = bU
	goto f
aX:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	co = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < co {
		goto Z
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = cp
	if cp != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
Z:
	cq = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[470])))
	ba = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[471])))
	fK = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, fJ, ba, fK)
	a = m.M
	if X == 0 {
		goto aY
	}
	cr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cr {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cr + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X
	K = X
	goto R
Y:
	if S == 0 {
		goto s
	}
	bV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bV {
		goto s
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bW
	if bW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
s:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a6
	bX = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[470])))
	a7 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[471])))
	fs = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, fr, a7, fs)
	a = m.M
	if V == a6 {
		goto a0
	}
	bY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bY {
		t = V
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bY + 1
	t = V
aa:
	fw = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[475])))
	fx = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(fx)+72))
	if b2 == 0 {
		goto a1
	}
	fy = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, t, b1)
	a = m.M
	u = fy
a2:
	if u == 0 {
		eY = t
		goto Q
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b3 {
		goto ab
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b4
	if b4 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ab:
	fA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fB = m.G21
	if fA == fB {
		goto a3
	}
	W = u
	b9 = 0
	ca = -2147483647
	cb = bP
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b9
	fC = Fn9646(m, W, cb, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fC
	ar = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ar == 0 {
		goto t
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cc {
		goto t
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cd
	if cd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ce {
		goto ac
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cf
	if cf != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ac:
	as = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d == as {
		eY = as
		goto Q
	}
	if D == 0 {
		goto u
	}
	cg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cg {
		goto u
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ch
	if ch != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	fD = m.G9
	if d == fD {
		goto ad
	}
	fE = m.G10
	if d == fE {
		goto ad
	}
	fF = m.G5
	if d != fF {
		goto a5
	}
ad:
	fG = m.G9
	ck = base.B2i32(d == fG)
a6:
	if ck == 0 {
		goto ae
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cl <= at {
		goto af
	}
	if at <= cl>>1 {
		goto af
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cm {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cm + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at + 1
	fH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fH+at<<2))) = d
ae:
	cn = a5 + 4
	if cn != 28 {
		S = f
		D = d
		a5 = cn
		goto aV
	}
	goto aX
a0:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto a8
	}
	ft = m.G16
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_GivenExceptionMatches(m, bZ, fu)
	a = m.M
	if fv == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	b0 = Fn9665(m, a7)
	a = m.M
	if b0 == 0 {
		goto P
	}
	t = b0
	goto aa
a1:
	fz = m.Env.PyObject_GetAttr(m, t, b1)
	a = m.M
	u = fz
	goto a2
a3:
	aq = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq
	a8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < b5 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = b5 + 1
a9:
	b6 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < b6 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = b6 + 1
ba:
	b7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b7 {
		goto ag
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b8
	if b8 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ag:
	W = a8
	b9 = aq
	ca = 2
	cb = b + 12
	goto a4
a5:
	ci = 0
	cj = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ci <= cj {
		ck = cj
		goto a6
	}
	g = 167
	h = 0
	i = ci
	goto a
af:
	fI = m.Env.PyList_Append(m, c, d)
	a = m.M
	if fI != -1 {
		goto ae
	}
	g = 167
	h = as
	i = 0
	goto a
aY:
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs == 0 {
		goto ah
	}
	fL = m.G16
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_GivenExceptionMatches(m, cs, fM)
	a = m.M
	if fN != 0 {
		goto bb
	}
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ct
	bc = f
	bd = 170
	be = d
	bf = ct
	goto N
ah:
	bb = Fn9665(m, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bb
	if bb != 0 {
		K = bb
		goto R
	}
	bc = f
	bd = 170
	be = d
	bf = 0
	goto N
bb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
aH:
	fR = m.Env.PyObject_GetAttr(m, K, cu)
	a = m.M
	k = fR
	goto aI
S:
	g = eW
	h = eX
	i = 0
	goto a
ai:
	eV = 0
	g = 171
	h = eV
	i = eV
	goto a
c:
	g = G
	h = 0
	i = H
	goto a
bc:
	f3 = m.Env.PyUnicode_Equal(m, k, Y)
	a = m.M
	Z = base.B2i32(f3 != 0)
	goto h
g:
	v = m.Env.PyObject_RichCompare(m, k, Y, int32(2))
	a = m.M
	if v != 0 {
		goto bd
	}
	cy = 0
	g = bg
	h = cy
	i = cy
	goto a
aJ:
	bh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fV = m.G29
	if bh == fV {
		goto g
	}
	fW = m.G28
	if bh != fW {
		goto be
	}
	if k != Y {
		goto g
	}
	Z = 1
	goto h
be:
	fX = m.G27
	if bh != fX {
		goto g
	}
	if k != Y {
		goto bc
	}
	Z = 1
	goto h
bd:
	fY = m.G9
	if v == fY {
		goto aj
	}
	fZ = m.G10
	if v == fZ {
		goto aj
	}
	f0 = m.G5
	if v != f0 {
		goto bf
	}
aj:
	f1 = m.G9
	bi = base.B2i32(v == f1)
bg:
	cz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cz {
		goto ak
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cA
	if cA != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ak:
	cB = 0
	if cB <= bi {
		Z = bi
		goto h
	}
	G = bg
	H = cB
	goto c
bf:
	f2 = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	bi = f2
	goto bg
al:
	g = 172
	h = ab
	i = 0
	goto a
v:
	eU = 0
	g = 175
	h = eU
	i = eU
	goto a
w:
	af = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, uint32(af)+92))
	bp = g4
bh:
	N = *(*int32)(unsafe.Add(a, uint32(bp)))
	if N == 0 {
		goto bi
	}
	g5 = m.G5
	if N != g5 {
		goto bj
	}
bi:
	dt = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if dt != 0 {
		bp = dt
		goto bh
	}
	bq = 0
	n = bq
	O = bq
	j = bq
bk:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dw
	dx = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[470])))
	bs = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[471])))
	g8 = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, g7, bs, g8)
	a = m.M
	if ag == dw {
		goto bl
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dy {
		A = ag
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dy + 1
	A = ag
am:
	hc = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[476])))
	hd = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(hd)+72))
	if dC == 0 {
		goto bm
	}
	he = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, A, dB)
	a = m.M
	r = he
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	if r == 0 {
		Q = A
		goto i
	}
	dD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dD {
		goto an
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dE
	if dE != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
an:
	hg = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hh = m.G21
	if hg == hh {
		goto bo
	}
	aG = -2147483648
	F = 0
	aH = bP
	P = r
x:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	B = Fn9646(m, P, aH, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if F == dJ {
		goto y
	}
	dK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dK {
		goto y
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dL
	if dL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
y:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bv
	dM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dM {
		goto ao
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dN
	if dN != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ao:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dO
	if B == dO {
		Q = bv
		goto i
	}
	dP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dP <= aI {
		goto ap
	}
	if aI <= dP>>1 {
		goto ap
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dQ {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = dQ + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aI + 1
	hi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(hi+aI<<2))) = B
bq:
	dR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dR {
		goto aq
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dS
	if dS != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aq:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dT
	if j == dT {
		goto z
	}
	dU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dU {
		goto z
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dV
	if dV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if O == 0 {
		goto A
	}
	dW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dW {
		goto A
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dX
	if dX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
A:
	if n == 0 {
		goto d
	}
	dY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dY {
		goto d
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dZ
	if dZ != 0 {
		goto d
	}
br:
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	eS = *(*int32)(unsafe.Add(a, uint32(c)))
	if eS <= 1073741823 {
		goto bs
	}
	I = f
	J = d
	ao = c
	goto e
aK:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gS = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[477])))
	if gR <= bo {
		goto bt
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dn {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dn + 1
bu:
	do = bo + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = do
	gT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gT+bo<<2))) = aC
	aD = do
bv:
	gW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gX = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[478])))
	if gW <= aD {
		goto bw
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dp {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dp + 1
bx:
	dq = aD + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dq
	gY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gY+aD<<2))) = aE
	ae = dq
by:
	dr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g1 = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[479])))
	if dr <= ae {
		goto ar
	}
	if ae <= dr>>1 {
		goto ar
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ds {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ds + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae + 1
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(g2+ae<<2))) = aF
	goto w
aL:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto bA
	}
	f6 = m.G16
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_GivenExceptionMatches(m, cH, f7)
	a = m.M
	if f8 == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bA:
	cI = Fn9665(m, bj)
	a = m.M
	if cI == 0 {
		goto ai
	}
	w = cI
	goto V
aM:
	gc = m.Env.PyObject_GetAttr(m, w, cJ)
	a = m.M
	l = gc
	goto aN
aP:
	bk = cP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bk
	if bk == 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	cR = bk
bC:
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cS
	if cS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto r
bB:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cQ {
		goto r
	}
	cR = cQ
	goto bC
aQ:
	cV = m.Env.PyErr_Occurred(m)
	a = m.M
	if cV == 0 {
		goto bD
	}
	gh = m.G16
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_GivenExceptionMatches(m, cV, gi)
	a = m.M
	if gj == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	cW = Fn9665(m, bl)
	a = m.M
	if cW == 0 {
		goto al
	}
	y = cW
	goto X
aR:
	gn = m.Env.PyObject_GetAttr(m, y, cX)
	a = m.M
	p = gn
	goto aS
aT:
	cZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cZ {
		goto as
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c0
	if c0 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
as:
	c1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c1 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = c1 + 1
bE:
	c2 = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	z = m.Env.PyObject_VectorcallMethod(m, gq, b+12, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	c3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if c3 < 1073741824 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
B:
	L = 0
	if z != 0 {
		goto bG
	}
	g = 172
	h = 0
	i = L
	goto a
bF:
	bm = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bm
	if bm == 0 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	c5 = bm
bI:
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c6
	if c6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto B
bH:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c4 {
		goto B
	}
	c5 = c4
	goto bI
bG:
	gr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gr <= bn {
		goto bJ
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c7 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = c7 + 1
bK:
	c8 = bn + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c8
	gs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gs+bn<<2))) = x
	au = c8
bL:
	gv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if gv <= au {
		goto bM
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c9 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = c9 + 1
bN:
	da = au + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = da
	gw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gw+au<<2))) = z
	av = da
bO:
	gz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gA = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[482])))
	if gz <= av {
		goto bP
	}
	db = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < db {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = db + 1
bQ:
	dc = av + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dc
	gB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gB+av<<2))) = aw
	ax = dc
bR:
	gE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gF = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[483])))
	if gE <= ax {
		goto bS
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dd {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dd + 1
bT:
	de = ax + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = de
	gG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gG+ax<<2))) = ay
	az = de
bU:
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gK = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[484])))
	if gJ <= az {
		goto bV
	}
	df = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < df {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = df + 1
bW:
	dg = az + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dg
	gL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gL+az<<2))) = aA
	ad = dg
bX:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gO = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[485])))
	if dh <= ad {
		goto at
	}
	if ad <= dh>>1 {
		goto at
	}
	di = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < di {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = di + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad + 1
	gP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gP+ad<<2))) = aB
bZ:
	dj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dj {
		goto au
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dk
	if dk != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	dl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dl {
		goto av
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dm
	if dm != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto w
bJ:
	gt = m.Env.PyList_Append(m, c, x)
	a = m.M
	if gt == -1 {
		G = E
		H = L
		goto c
	}
	gu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	au = gu
	goto bL
bM:
	gx = m.Env.PyList_Append(m, c, z)
	a = m.M
	if gx == -1 {
		G = E
		H = L
		goto c
	}
	gy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = gy
	goto bO
bP:
	gC = m.Env.PyList_Append(m, c, aw)
	a = m.M
	if gC == -1 {
		G = E
		H = L
		goto c
	}
	gD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = gD
	goto bR
bS:
	gH = m.Env.PyList_Append(m, c, ay)
	a = m.M
	if gH == -1 {
		G = E
		H = L
		goto c
	}
	gI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = gI
	goto bU
bV:
	gM = m.Env.PyList_Append(m, c, aA)
	a = m.M
	if gM == -1 {
		G = E
		H = L
		goto c
	}
	gN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = gN
	goto bX
at:
	gQ = m.Env.PyList_Append(m, c, aB)
	a = m.M
	if gQ == -1 {
		G = E
		H = L
		goto c
	}
	goto bZ
bt:
	gU = m.Env.PyList_Append(m, c, aC)
	a = m.M
	if gU == -1 {
		goto v
	}
	gV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aD = gV
	goto bv
bw:
	gZ = m.Env.PyList_Append(m, c, aE)
	a = m.M
	if gZ == -1 {
		goto v
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ae = g0
	goto by
ar:
	g3 = m.Env.PyList_Append(m, c, aF)
	a = m.M
	if g3 == -1 {
		goto v
	}
	goto w
bj:
	du = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < du {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = du + 1
b0:
	br = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dv {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dv + 1
b1:
	g6 = m.Env.PyException_GetTraceback(m, N)
	a = m.M
	n = g6
	O = N
	j = br
	goto bk
i:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d0
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aJ == d0 {
		goto C
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d1 {
		goto C
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d2
	if d2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
C:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d3
	aK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aK == d3 {
		goto D
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d4 {
		goto D
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d5
	if d5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
D:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bw
	if Q == bw {
		goto E
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d6 {
		goto E
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d7
	if d7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
E:
	d8 = *(*int32)(unsafe.Add(a, uint32(af)+88))
	if d8 == 0 {
		e = bw
		goto b2
	}
	hk = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	e = hk
b2:
	hl = m.G4
	R = *(*int32)(unsafe.Add(a, uint32(hl)))
	hm = m.G55
	if e == R {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(hm)))
	if e == q {
		goto j
	}
	hn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+84))
	if -1 < ho {
		goto aw
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if hp&64 == 0 {
		goto aw
	}
	if R == 0 {
		goto b3
	}
	ah = 1
	if e == R {
		o = ah
		goto b
	}
	if e == q {
		o = ah
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if bx != 0 {
		goto b4
	}
	by = e
b5:
	if by == 0 {
		goto b6
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(by)+128))
	if d9 != R {
		by = d9
		goto b5
	}
	o = ah
b:
	aL = o
F:
	ei = aL
b7:
	if ei != 0 {
		goto j
	}
	bI = 179
	bJ = 0
ax:
	aj = bI
	ak = 0
	al = bJ
b8:
	eL = *(*int32)(unsafe.Add(a, uint32(af)+92))
	aS = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = O
	if aS == 0 {
		goto G
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eM {
		goto G
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eN
	if eN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
G:
	if j == 0 {
		goto H
	}
	eO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eO {
		goto H
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eP
	if eP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	if n == 0 {
		g = aj
		h = ak
		i = al
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eQ {
		g = aj
		h = ak
		i = al
		goto a
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eR
	if eR != 0 {
		g = aj
		h = ak
		i = al
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = aj
	h = ak
	i = al
	goto a
ay:
	Q = 0
	goto i
bl:
	dz = m.Env.PyErr_Occurred(m)
	a = m.M
	if dz == 0 {
		goto b9
	}
	g9 = m.G16
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_GivenExceptionMatches(m, dz, ha)
	a = m.M
	if hb == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	dA = Fn9665(m, bs)
	a = m.M
	if dA == 0 {
		goto ay
	}
	A = dA
	goto am
bm:
	hf = m.Env.PyObject_GetAttr(m, A, dB)
	a = m.M
	r = hf
	goto bn
bo:
	T = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T
	U = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dF {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = dF + 1
ca:
	dG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dG {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dG + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = U
	bt = 1
	bu = b + 12
	dH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dH {
		aG = bt
		F = T
		aH = bu
		P = U
		goto x
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dI
	if dI != 0 {
		aG = bt
		F = T
		aH = bu
		P = U
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	aG = bt
	F = T
	aH = bu
	P = U
	goto x
ap:
	hj = m.Env.PyList_Append(m, c, B)
	a = m.M
	if hj == -1 {
		Q = bv
		goto i
	}
	goto bq
j:
	aM = m.G1
	Fn9652(m, aM+5799, 179, aM+2501)
	a = m.M
	Fn9653(m, af, b+24, b+28, b+20)
	a = m.M
	hv = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[470])))
	bH = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[471])))
	hw = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, hv, bH, hw)
	a = m.M
	if ai == 0 {
		goto cc
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ej {
		C = ai
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ej + 1
	C = ai
az:
	hA = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[486])))
	hB = *(*int32)(unsafe.Add(a, uint32(C)+4))
	en = *(*int32)(unsafe.Add(a, uint32(hB)+72))
	if en == 0 {
		goto cd
	}
	hC = m.T0[en].(func(*base.Module, int32, int32) int32)(m, C, em)
	a = m.M
	s = hC
ce:
	eo = 181
	if s != 0 {
		goto cf
	}
	aj = eo
	ak = C
	al = 0
	goto b8
aw:
	ht = m.Env.PyErr_GivenExceptionMatches(m, e, R)
	a = m.M
	if ht != 0 {
		goto j
	}
	hu = m.Env.PyErr_GivenExceptionMatches(m, e, q)
	a = m.M
	ei = hu
	goto b7
b3:
	ed = 1
	if e == q {
		o = ed
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if bD == 0 {
		goto cg
	}
	ee = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	if 1 <= ee {
		goto ch
	}
	aL = 0
	goto F
b6:
	hq = m.G18
	if R == hq {
		o = ah
		goto b
	}
	bC = e
ci:
	if bC == 0 {
		goto cj
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bC)+128))
	if ec != q {
		bC = ec
		goto ci
	}
	o = ah
	goto b
b4:
	ea = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if !(1 <= ea) {
		aL = 0
		goto F
	}
	bz = bx + 16
	bA = ea + -1
ck:
	eb = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = base.B2i32(eb == R) | base.B2i32(eb == q)
	if bB != 0 {
		o = bB
		goto b
	}
	if bA != 0 {
		bz = bz + 4
		bA = bA + -1
		goto ck
	}
	o = bB
	goto b
cj:
	hr = m.G18
	aL = base.B2i32(q == hr)
	goto F
cg:
	bG = e
cl:
	if bG == 0 {
		goto cm
	}
	eh = *(*int32)(unsafe.Add(a, uint32(bG)+128))
	if eh != q {
		bG = eh
		goto cl
	}
	o = ed
	goto b
ch:
	bE = bD + 16
	bF = ee + -1
cn:
	ef = *(*int32)(unsafe.Add(a, uint32(bE)))
	eg = base.B2i32(ef == q)
	if ef == q {
		o = eg
		goto b
	}
	if bF != 0 {
		bE = bE + 4
		bF = bF + -1
		goto cn
	}
	o = eg
	goto b
cm:
	hs = m.G18
	o = base.B2i32(q == hs)
	goto b
aA:
	bI = 181
	bJ = 0
	goto ax
cc:
	ek = m.Env.PyErr_Occurred(m)
	a = m.M
	if ek == 0 {
		goto co
	}
	hx = m.G16
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = m.Env.PyErr_GivenExceptionMatches(m, ek, hy)
	a = m.M
	if hz == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
co:
	el = Fn9665(m, bH)
	a = m.M
	if el == 0 {
		goto aA
	}
	C = el
	goto az
cd:
	hD = m.Env.PyObject_GetAttr(m, C, em)
	a = m.M
	s = hD
	goto ce
cf:
	ep = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ep {
		goto aB
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eq
	if eq != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aB:
	er = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if er <= aN {
		goto aC
	}
	if aN <= er>>1 {
		goto aC
	}
	es = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < es {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = es + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aN + 1
	hE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(hE+aN<<2))) = s
cq:
	et = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < et {
		goto aD
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eu
	if eu != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aD:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aO == 0 {
		goto I
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ev {
		goto I
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ew
	if ew != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
I:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ex
	aP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aP == ex {
		goto J
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ey {
		goto J
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ez
	if ez != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
J:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eA
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aQ == eA {
		goto K
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eB {
		goto K
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eC
	if eC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
K:
	eD = *(*int32)(unsafe.Add(a, uint32(af)+92))
	aR = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = O
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eE
	if aR == eE {
		goto L
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eF {
		goto L
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eG
	if eG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
L:
	if j == 0 {
		goto M
	}
	eH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eH {
		goto M
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eI
	if eI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	if n == 0 {
		goto d
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eJ {
		goto d
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eK
	if eK == 0 {
		goto br
	}
	goto d
aC:
	hF = m.Env.PyList_Append(m, c, s)
	a = m.M
	if hF == -1 {
		bI = eo
		bJ = s
		goto ax
	}
	goto cq
bs:
	eT = eS + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = eT
	a1 = f
	a2 = d
	a3 = c
	bM = eT
	goto O
aG:
	hG = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = bK
	a2 = bL
	a3 = 0
	bM = hG
	goto O
}
func Fn10296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gw, b, Z, gx, aT, aU, bI, aV, bJ, aW, bK, aX, bL, aY, bM, aZ int32
	var bN, a0, gy, gz, gA, gB, bO, gC, gD, gE, gF, bP, gG, gH, gI, gJ int32
	var bQ, gK, gL, bR, gM, ar, bS, a1, bT, gN, bU, gO, bV, a2, bW, gP int32
	var bX, gQ, bY, a3, bZ, gR, b0, gS, b1, a4, gT, as, gU, gV, gW, at int32
	var b2, b3, a5, b4, a6, b5, a7, b6, a8, b7, au, b8, b9, a9, ca, gX int32
	var cb, gY, cc, gZ, g0, g1, g2, cd, g3, g4, g5, g6, ce, g7, g8, cf int32
	var g9, av, cg, ba, ch, ha, ci, hb, cj, bb, ck, hc, cl, hd, cm, bc int32
	var cn, he, co, hf, cp, w, aa, p, ab, Q, hg, c, f, cq, cr, hh int32
	var hi, hj, hk, hl, hm, hn, R, ho, cs, ct, cu, hp, hq, hr, aw, cv int32
	var cw, ax, cx, cy, ay, cz, cA, az, cB, cC, aA, cD, cE, aB, cF, cG int32
	var aC, cH, cI, cJ, hs, ht, cK, hu, cL, hv, cM, hw, e, hx, hy, hz int32
	var hA, cN, cO, cP, hB, hC, cQ, cR, cS, hD, bd, aD, be, cT, cU, hE int32
	var bf, hF, ac, cV, cW, hG, hH, hI, cX, r, hJ, hK, bg, bh, cY, cZ int32
	var c0, c1, ad, S, c2, c3, hL, hM, x, c4, c5, c6, c7, c8, c9, hN int32
	var T, hO, bi, I, hP, da, bj, db, bk, dc, hQ, J, K, L, hR, dd int32
	var hS, de, hT, hU, n, df, bl, hV, dg, hW, hX, hY, hZ, h0, h1, h2 int32
	var h3, h4, h5, h6, aE, s, dh, h7, h8, di, dj, h9, dk, U, dl, dm int32
	var dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, bm, bn, bo, ia int32
	var ib, ic, aF, dz, dA, dB, g, d, id, dC, ie, dD, ig, ih, dE, ii int32
	var dF, ij, dG, ik, il, dH, im, dI, in, dJ, io, ip, dK, iq, dL, ir int32
	var dM, is, it, dN, iu, iv, iw, ix, dO, dP, iy, bp, iz, ae, dQ, dR int32
	var iA, iB, iC, dS, t, iD, iE, bq, br, dT, dU, dV, dW, dX, af, dY int32
	var V, dZ, y, d0, d1, d2, d3, iF, d4, iG, d5, iH, iI, z, d6, d7 int32
	var iJ, d8, iK, d9, iL, iM, ea, eb, ec, ed, ee, iN, bs, iO, ag, ef int32
	var eg, iP, iQ, iR, eh, u, iS, iT, bt, bu, ei, ej, ek, el, em, ah int32
	var en, W, eo, q, ep, eq, er, es, iU, iV, iW, iX, et, eu, ev, ew int32
	var ex, iY, iZ, aG, i0, i1, ai, ey, ez, i2, eA, i3, eB, i4, i5, eC int32
	var i6, eD, i7, eE, i8, i9, eF, ja, eG, jb, eH, jc, jd, je, jf, eI int32
	var eJ, jg, bv, jh, aj, eK, eL, ji, jj, jk, eM, o, jl, jm, jn, jo int32
	var eN, eO, eP, eQ, jp, eR, jq, eS, jr, js, jt, ju, eT, eU, jv, jw int32
	var A, jx, jy, bw, bx, eV, eW, eX, eY, ak, eZ, e0, by, N, e1, e2 int32
	var jz, e3, jA, e4, jB, jC, e5, e6, e7, e8, jD, jE, B, jF, jG, bz int32
	var bA, e9, fa, fb, fc, al, fd, fe, bB, O, ff, fg, jH, fh, jI, fi int32
	var jJ, jK, fj, fk, fl, jL, fm, jM, fn, jN, jO, jP, jQ, fo, jR, jS int32
	var C, jT, fp, jU, fq, jV, jW, D, fr, fs, jX, ft, jY, fu, jZ, j0 int32
	var fv, fw, fx, fy, j1, j2, E, j3, j4, bC, bD, fz, fA, fB, fC, fD int32
	var am, fE, bE, P, fF, fG, j5, fH, j6, fI, j7, j8, fJ, fK, fL, j9 int32
	var ka, F, kb, fM, kc, fN, kd, ke, v, fO, fP, kf, kg, bF, bG, fQ int32
	var fR, fS, fT, an, bH, fU, fV, aH, fW, fX, fY, fZ, f0, f1, f2, f3 int32
	var G, H, f4, f5, X, Y, f6, f7, l, h, i, j, k, f8, aI, ao int32
	var ap, aJ, f9, ga, gb, gc, gd, ge, aK, gf, gg, aL, gh, gi, aM, gj int32
	var gk, aN, gl, gm, aO, gn, gp, aP, gq, gr, aQ, gs, gt, aR, gu, gv int32
	var aq int32
	var aS, kh, ki, kj, kk int64
	_, _, _ = gW, ho, hr
	gw = m.G0
	b = gw - 160
	m.G0 = b
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aS
	Z = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[487])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gx
	kh = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[488])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[489])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[490])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[491])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kk
	if l3 == 0 {
		goto J
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aT < 0 {
		goto k
	}
	if aT == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto N
	case 4:
		goto O
	case 5:
		goto P
	case 6:
		goto aT
	default:
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 80351
	ho = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aV
	}
	cs = R + 5130
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cs
	if l2 < 1 {
		goto aX
	}
	ct = 6
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ct
	if l2 < 1 {
		goto aZ
	}
	cu = R + 21920
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cu
	hp = m.G12
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = m.Env.PyErr_Format(m, hq, R+104287, b)
	a = m.M
e:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aw == 0 {
		goto l
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cv {
		goto l
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cw
	if cw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
l:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ax == 0 {
		goto m
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cx {
		goto m
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cy
	if cy != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
m:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ay == 0 {
		goto n
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cz {
		goto n
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cA
	if cA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
n:
	az = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if az == 0 {
		goto o
	}
	cB = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cB {
		goto o
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cC
	if cC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
o:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aA == 0 {
		goto p
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cD {
		goto p
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cE
	if cE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
p:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aB == 0 {
		goto q
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cF {
		goto q
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cG
	if cG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
q:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aC == 0 {
		goto r
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cH {
		goto r
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cI
	if cI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
r:
	cJ = m.G1
	Fn10080(m, cJ+79810, 1017, cJ+2360)
	a = m.M
	aq = 0
f:
	m.G0 = b + 160
	return aq
Q:
	if ap == 0 {
		goto s
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < f9 {
		goto s
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ga
	if ga != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
s:
	gb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gb {
		goto R
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gc
	if gc != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
R:
	gd = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gd {
		goto S
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ge
	if ge != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
S:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aK == 0 {
		goto t
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gf {
		goto t
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gg
	if gg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
t:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aL == 0 {
		goto u
	}
	gh = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gh {
		goto u
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gi
	if gi != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
u:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aM == 0 {
		goto v
	}
	gj = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gj {
		goto v
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gk
	if gk != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
v:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aN == 0 {
		goto w
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gl {
		goto w
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gm
	if gm != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
w:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aO == 0 {
		goto x
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gn {
		goto x
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gp
	if gp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
x:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aP == 0 {
		goto y
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gq {
		goto y
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gr
	if gr != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aQ == 0 {
		goto z
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gs {
		goto z
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gt
	if gt != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
z:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aR == 0 {
		aq = ao
		goto f
	}
	gu = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gu {
		aq = ao
		goto f
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gv
	if gv != 0 {
		aq = ao
		goto f
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	aq = ao
	goto f
a:
	f8 = m.G1
	Fn10080(m, f8+79810, k, f8+2360)
	a = m.M
	aI = h
	ao = 0
	ap = i
	aJ = j
	goto Q
T:
	hs = m.G5
	if w != hs {
		e = w
		goto U
	}
	ht = m.G5
	cK = m.Env.PyDict_New(m)
	a = m.M
	if cK != 0 {
		goto a1
	}
	h = ht
	i = 0
	j = f
	k = 1050
	goto a
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hg = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	f = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cq {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cq + 1
a2:
	cr = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cr {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cr + 1
a3:
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[492])))
	if hi == 0 {
		goto T
	}
	hj = m.G5
	if hg == hj {
		goto T
	}
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[493])))
	hm = m.G40
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	Fn10206(m, hn, hl)
	a = m.M
	h = w
	i = 0
	j = f
	k = 1048
	goto a
J:
	switch l2 + -1 {
	case 0:
		b9 = 0
		goto V
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	case 4:
		goto Z
	case 5:
		goto a4
	default:
		goto aU
	}
k:
	at = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if at == 0 {
		goto e
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < b2 {
		goto e
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = b3
	if b3 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto e
K:
	a0 = 0
	gy = m.G1
	gz = Fn10172(m, l3, l1+l2<<2, b+64, a0, b+112, l2, aT, gy+80351, a0)
	a = m.M
	if gz < a0 {
		goto k
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if gA != 0 {
		goto a5
	}
	gB = m.G5
	bO = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < bO {
		goto a6
	}
	gC = m.G5
	*(*int32)(unsafe.Add(a, uint32(gC))) = bO + 1
a6:
	gD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gD
a5:
	gE = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if gE != 0 {
		goto a7
	}
	gF = m.G5
	bP = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < bP {
		goto a8
	}
	gG = m.G5
	*(*int32)(unsafe.Add(a, uint32(gG))) = bP + 1
a8:
	gH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gH
a7:
	gI = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if gI != 0 {
		goto a9
	}
	gJ = m.G5
	bQ = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < bQ {
		goto ba
	}
	gK = m.G5
	*(*int32)(unsafe.Add(a, uint32(gK))) = bQ + 1
ba:
	gL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gL
a9:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bR != 0 {
		a1 = bR
		goto bb
	}
	gM = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[494])))
	bS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bS {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bS + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ar
	a1 = ar
bb:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bT != 0 {
		a2 = bT
		goto bd
	}
	gN = m.G5
	bU = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < bU {
		goto be
	}
	gO = m.G5
	*(*int32)(unsafe.Add(a, uint32(gO))) = bU + 1
be:
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bV
	a2 = bV
bd:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bW != 0 {
		a3 = bW
		goto bf
	}
	gP = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < bX {
		goto bg
	}
	gQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(gQ))) = bX + 1
bg:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bY
	a3 = bY
bf:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bZ != 0 {
		a4 = bZ
		goto bh
	}
	gR = m.G5
	b0 = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < b0 {
		goto bi
	}
	gS = m.G5
	*(*int32)(unsafe.Add(a, uint32(gS))) = b0 + 1
bi:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b1
	a4 = b1
bh:
	if l2 != 0 {
		w = a2
		aa = a1
		p = a3
		ab = a4
		goto g
	}
	gT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if gT != 0 {
		w = a2
		aa = a1
		p = a3
		ab = a4
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as + 104833
	gU = m.G12
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_Format(m, gV, as+104287, b+32)
	a = m.M
	goto k
L:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bN {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bN + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	goto K
M:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bM {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bM + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aY
	goto L
N:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bL {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bL + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aX
	goto M
O:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bK {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bK + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aW
	goto N
P:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bJ {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bJ + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aV
	goto O
aT:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bI {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bI + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aU
	goto P
V:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ca = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ca {
		cb = b9
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = ca + 1
	gX = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cb = gX
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a9
	if cb != 0 {
		goto bq
	}
	gY = m.G5
	cc = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < cc {
		goto br
	}
	gZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(gZ))) = cc + 1
br:
	g0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g0
bq:
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if g1 != 0 {
		goto bs
	}
	g2 = m.G5
	cd = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < cd {
		goto bt
	}
	g3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g3))) = cd + 1
bt:
	g4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g4
bs:
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if g5 != 0 {
		goto bu
	}
	g6 = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < ce {
		goto bv
	}
	g7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g7))) = ce + 1
bv:
	g8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g8
bu:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cf != 0 {
		ba = cf
		goto bw
	}
	g9 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[494])))
	cg = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cg {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cg + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = av
	ba = av
bw:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ch != 0 {
		bb = ch
		goto by
	}
	ha = m.G5
	ci = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < ci {
		goto bz
	}
	hb = m.G5
	*(*int32)(unsafe.Add(a, uint32(hb))) = ci + 1
bz:
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cj
	bb = cj
by:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ck != 0 {
		bc = ck
		goto bA
	}
	hc = m.G5
	cl = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < cl {
		goto bB
	}
	hd = m.G5
	*(*int32)(unsafe.Add(a, uint32(hd))) = cl + 1
bB:
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cm
	bc = cm
bA:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cn != 0 {
		w = bb
		aa = ba
		p = bc
		ab = cn
		goto g
	}
	he = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < co {
		goto bC
	}
	hf = m.G5
	*(*int32)(unsafe.Add(a, uint32(hf))) = co + 1
bC:
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cp
	w = bb
	aa = ba
	p = bc
	ab = cp
	goto g
W:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < b8 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = b8 + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	b9 = au
	goto V
X:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < b7 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = b7 + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a8
	goto W
Y:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < b6 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = b6 + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a7
	goto X
Z:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < b5 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = b5 + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a6
	goto Y
a4:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < b4 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = b4 + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a5
	goto Z
aV:
	cs = R + 5883
	goto aW
aX:
	ct = 1
	goto aY
aZ:
	cu = R + 104833
	goto a0
U:
	hx = m.G9
	if f == hx {
		goto aa
	}
	hy = m.G10
	if f == hy {
		goto aa
	}
	hz = m.G5
	if f != hz {
		goto bI
	}
aa:
	hA = m.G9
	cP = base.B2i32(f == hA)
bJ:
	if cP == 0 {
		goto bK
	}
	hB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hC = m.G27
	if hB != hC {
		goto bL
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if cQ <= 1073741823 {
		goto bM
	}
	g = 0
	d = f
c:
	id = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[495])))
	ie = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(ie)+76))
	if dD == 0 {
		goto bN
	}
	ig = m.T0[dD].(func(*base.Module, int32, int32, int32) int32)(m, c, dC, Q)
	a = m.M
	dE = ig
bO:
	if 0 <= dE {
		goto bP
	}
	h = e
	i = g
	j = d
	k = 1062
	goto a
a1:
	hu = m.G5
	cL = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < cL {
		goto ab
	}
	hv = m.G5
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = cM
	if cM != 0 {
		goto ab
	}
	hw = m.G5
	m.Env.X_Py_Dealloc(m, hw)
	a = m.M
ab:
	e = cK
	goto U
bI:
	cN = 0
	cO = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if cN <= cO {
		cP = cO
		goto bJ
	}
	h = e
	i = cN
	j = f
	k = 1051
	goto a
A:
	h = e
	i = 0
	j = f
	k = 1054
	goto a
h:
	h = e
	i = g
	j = d
	k = 1067
	goto a
b:
	h = e
	i = g
	j = d
	k = l
	goto a
i:
	f6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < f6 {
		l = Y
		goto b
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = f7
	if f7 != 0 {
		l = Y
		goto b
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	h = e
	i = g
	j = d
	k = Y
	goto a
d:
	f4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < f4 {
		l = H
		goto b
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = f5
	if f5 != 0 {
		l = H
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	l = H
	goto b
j:
	i6 = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[496])))
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(i7)+76))
	if eE == 0 {
		goto bQ
	}
	i8 = m.T0[eE].(func(*base.Module, int32, int32, int32) int32)(m, c, eD, ab)
	a = m.M
	eF = i8
bR:
	if 0 <= eF {
		goto bS
	}
	h = e
	i = g
	j = d
	k = 1072
	goto a
ac:
	if ed == 0 {
		goto ad
	}
	ee = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[497])))
	bs = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[498])))
	iO = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, iN, bs, iO)
	a = m.M
	if ag == 0 {
		goto bT
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ef {
		u = ag
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ef + 1
	u = ag
ae:
	iS = *(*int32)(unsafe.Add(a, uint32(u)+4))
	iT = m.G21
	if iS == iT {
		goto bU
	}
	em = b + 156
	ah = u
	en = -2147483648
	W = 0
bV:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = W
	q = Fn10092(m, ah, em, en)
	a = m.M
	if W == eo {
		goto B
	}
	ep = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ep {
		goto B
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eq
	if eq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
B:
	er = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < er {
		goto af
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = es
	if es != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
af:
	if q == 0 {
		goto h
	}
	iU = m.G9
	if q == iU {
		goto ag
	}
	iV = m.G10
	if q == iV {
		goto ag
	}
	iW = m.G5
	if q != iW {
		goto bW
	}
ag:
	iX = m.G9
	eu = base.B2i32(q == iX)
bX:
	ev = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ev {
		goto ah
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ew
	if ew != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ah:
	if eu != 0 {
		goto ad
	}
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ex
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[499])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = iZ
	aG = 1068
	i0 = m.G6
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	ai = Fn10092(m, i1, b+156, -2147483647)
	a = m.M
	if ai == ex {
		l = aG
		goto b
	}
	Fn10206(m, ai, 0)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ey {
		l = aG
		goto b
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ez
	if ez != 0 {
		l = aG
		goto b
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	h = e
	i = g
	j = d
	k = aG
	goto a
C:
	h = e
	i = g
	j = d
	k = 1071
	goto a
bY:
	Fn10082(m, T, K, J, L)
	a = m.M
	h = e
	i = n
	j = x
	k = bm
	goto a
bK:
	cU = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[497])))
	bf = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[500])))
	hF = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, hE, bf, hF)
	a = m.M
	if ac == 0 {
		goto bZ
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cV {
		r = ac
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cV + 1
	r = ac
ai:
	hJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hK = m.G21
	if hJ == hK {
		goto b0
	}
	ad = r
	S = 0
	c2 = b + 68
	c3 = -2147483647
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[501])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hM
	x = Fn10092(m, ad, c2, c3)
	a = m.M
	if S == 0 {
		goto D
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c4 {
		goto D
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c5
	if c5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
D:
	c6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c6 {
		goto aj
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c7
	if c7 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aj:
	if x == 0 {
		goto A
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c8 {
		goto ak
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c9
	if c9 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ak:
	hN = m.G5
	if Q != hN {
		goto b2
	}
	g = 0
	d = x
	goto c
al:
	be = 0
	if 1073741823 < bd {
		g = be
		d = aD
		goto c
	}
	cT = bd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cT
	if cT != 0 {
		g = be
		d = aD
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = be
	d = aD
	goto c
bL:
	cS = m.Env.PyObject_Str(m, f)
	a = m.M
	if cS != 0 {
		goto b3
	}
	h = e
	i = 0
	j = f
	k = 1052
	goto a
bM:
	cR = cQ + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cR
	bd = cR
	aD = f
	goto al
b3:
	hD = *(*int32)(unsafe.Add(a, uint32(f)))
	bd = hD
	aD = cS
	goto al
bZ:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto b4
	}
	hG = m.G16
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = m.Env.PyErr_GivenExceptionMatches(m, cW, hH)
	a = m.M
	if hI == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b4:
	cX = Fn10099(m, bf)
	a = m.M
	if cX == 0 {
		goto A
	}
	r = cX
	goto ai
b0:
	bg = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cY {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cY + 1
b5:
	cZ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cZ {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cZ + 1
b6:
	c0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c0 {
		goto am
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c1
	if c1 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
am:
	ad = bg
	S = bh
	c2 = b + 64
	c3 = 2
	goto b1
b2:
	T = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hO = *(*int32)(unsafe.Add(a, uint32(T)+92))
	bi = hO
b7:
	I = *(*int32)(unsafe.Add(a, uint32(bi)))
	if I == 0 {
		goto b8
	}
	hP = m.G5
	if I != hP {
		goto b9
	}
b8:
	da = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if da != 0 {
		bi = da
		goto b7
	}
	bj = 0
	J = bj
	K = bj
	L = bj
ca:
	hR = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[502])))
	hS = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	de = *(*int32)(unsafe.Add(a, uint32(hS)+72))
	if de == 0 {
		goto cb
	}
	hT = m.T0[de].(func(*base.Module, int32, int32) int32)(m, Q, dd)
	a = m.M
	n = hT
cc:
	df = 0
	if n != 0 {
		goto cd
	}
	dy = 1057
ce:
	bm = dy
	bn = 0
	bo = df
an:
	Fn10064(m, bo)
	a = m.M
	Fn10064(m, bn)
	a = m.M
	ia = m.G4
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = Fn10079(m, T, ib)
	a = m.M
	if ic == 0 {
		goto bY
	}
	aF = *(*int32)(unsafe.Add(a, uint32(T)+88))
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(T)+88)) = dz
	if aF == dz {
		goto E
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dA {
		goto E
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dB
	if dB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
E:
	Fn10082(m, T, K, J, L)
	a = m.M
	g = n
	d = x
	goto c
b9:
	db = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < db {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = db + 1
cf:
	bk = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dc {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dc + 1
cg:
	hQ = m.Env.PyException_GetTraceback(m, I)
	a = m.M
	J = I
	K = bk
	L = hQ
	goto ca
cb:
	hU = m.Env.PyObject_GetAttr(m, Q, dd)
	a = m.M
	n = hU
	goto cc
cd:
	bl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hV = m.G27
	if bl != hV {
		goto ch
	}
	dg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dg {
		s = n
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dg + 1
	s = n
ao:
	dh = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[504])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h8
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	di = 1058
	dj = 3
	h9 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(s)+16))
	U = Fn10190(m, b+64, dj, h9+dj, dk<<25>>31+int32(uint32(dk)>>2)&7)
	a = m.M
	if U != 0 {
		goto ci
	}
	bm = di
	bn = 0
	bo = s
	goto an
ch:
	hW = m.G28
	if bl != hW {
		goto cj
	}
	hX = m.G28
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+44))
	hZ = m.T0[hY].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	aE = hZ
ap:
	if aE != 0 {
		s = aE
		goto ao
	}
	dy = 1058
	goto ce
cj:
	h0 = m.G29
	if bl == h0 {
		h1 = m.G29
		h2 = *(*int32)(unsafe.Add(a, uint32(h1)+44))
		h3 = m.T0[h2].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		aE = h3
		goto ap
	}
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[505])))
	h6 = m.Env.PyObject_Format(m, n, h5)
	a = m.M
	aE = h6
	goto ap
ci:
	dl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dl {
		goto aq
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dm
	if dm != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aq:
	dn = m.Env.PyNumber_InPlaceAdd(m, x, U)
	a = m.M
	if dn == 0 {
		bm = di
		bn = U
		bo = df
		goto an
	}
	do = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < do {
		goto ar
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dp
	if dp != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ar:
	dq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dq {
		goto as
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dr
	if dr != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
as:
	if K == 0 {
		goto F
	}
	ds = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ds {
		goto F
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dt
	if dt != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
F:
	if J == 0 {
		goto G
	}
	du = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < du {
		goto G
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dv
	if dv != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
G:
	if L == 0 {
		goto H
	}
	dw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dw {
		goto H
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dx
	if dx != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
H:
	g = n
	d = dn
	goto c
bN:
	ih = m.Env.PyObject_SetAttr(m, c, dC, Q)
	a = m.M
	dE = ih
	goto bO
bP:
	ii = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[506])))
	ij = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(ij)+76))
	if dG == 0 {
		goto ck
	}
	ik = m.T0[dG].(func(*base.Module, int32, int32, int32) int32)(m, c, dF, d)
	a = m.M
	dH = ik
cl:
	if 0 <= dH {
		goto cm
	}
	h = e
	i = g
	j = d
	k = 1063
	goto a
ck:
	il = m.Env.PyObject_SetAttr(m, c, dF, d)
	a = m.M
	dH = il
	goto cl
cm:
	im = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[507])))
	in = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(in)+76))
	if dJ == 0 {
		goto cn
	}
	io = m.T0[dJ].(func(*base.Module, int32, int32, int32) int32)(m, c, dI, aa)
	a = m.M
	dK = io
co:
	if 0 <= dK {
		goto cp
	}
	h = e
	i = g
	j = d
	k = 1064
	goto a
cn:
	ip = m.Env.PyObject_SetAttr(m, c, dI, aa)
	a = m.M
	dK = ip
	goto co
cp:
	iq = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[508])))
	ir = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(ir)+76))
	if dM == 0 {
		goto cq
	}
	is = m.T0[dM].(func(*base.Module, int32, int32, int32) int32)(m, c, dL, e)
	a = m.M
	dN = is
cr:
	if 0 <= dN {
		goto cs
	}
	h = e
	i = g
	j = d
	k = 1065
	goto a
cq:
	it = m.Env.PyObject_SetAttr(m, c, dL, e)
	a = m.M
	dN = it
	goto cr
cs:
	iu = m.G5
	if p == iu {
		goto ct
	}
	iv = m.G9
	if p == iv {
		goto cu
	}
	iw = m.G10
	if p != iw {
		goto cv
	}
cu:
	ix = m.G9
	ed = base.B2i32(p == ix)
	goto ac
ct:
	dP = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[497])))
	bp = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[509])))
	iz = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, iy, bp, iz)
	a = m.M
	if ae == 0 {
		goto cw
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dQ {
		t = ae
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dQ + 1
	t = ae
at:
	iD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	iE = m.G21
	if iD == iE {
		goto cx
	}
	dX = b + 156
	af = t
	dY = -2147483648
	V = 0
cy:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = V
	y = Fn10092(m, af, dX, dY)
	a = m.M
	if V == dZ {
		goto I
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d0 {
		goto I
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = d1
	if d1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
I:
	d2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < d2 {
		goto au
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = d3
	if d3 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
au:
	if y == 0 {
		goto C
	}
	iF = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[510])))
	iG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(iG)+72))
	if d5 == 0 {
		goto cz
	}
	iH = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, y, d4)
	a = m.M
	z = iH
cA:
	if z != 0 {
		goto cB
	}
	X = y
	Y = 1071
	goto i
cv:
	dO = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= dO {
		ed = dO
		goto ac
	}
	goto h
cw:
	dR = m.Env.PyErr_Occurred(m)
	a = m.M
	if dR == 0 {
		goto cC
	}
	iA = m.G16
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_GivenExceptionMatches(m, dR, iB)
	a = m.M
	if iC == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cC:
	dS = Fn10099(m, bp)
	a = m.M
	if dS == 0 {
		goto C
	}
	t = dS
	goto at
cx:
	bq = *(*int32)(unsafe.Add(a, uint32(t)+8))
	br = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dT {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dT + 1
cD:
	dU = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dU {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dU + 1
cE:
	dV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dV {
		goto av
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dW
	if dW != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
av:
	dX = b + 152
	af = bq
	dY = 1
	V = br
	goto cy
cz:
	iI = m.Env.PyObject_GetAttr(m, y, d4)
	a = m.M
	z = iI
	goto cA
cB:
	d6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d6 {
		goto aw
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d7
	if d7 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aw:
	iJ = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[511])))
	iK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(iK)+76))
	if d9 == 0 {
		goto cF
	}
	iL = m.T0[d9].(func(*base.Module, int32, int32, int32) int32)(m, c, d8, z)
	a = m.M
	ea = iL
cG:
	if 0 <= ea {
		goto cH
	}
	G = z
	H = 1071
	goto d
cF:
	iM = m.Env.PyObject_SetAttr(m, c, d8, z)
	a = m.M
	ea = iM
	goto cG
cH:
	eb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eb {
		goto j
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ec
	if ec != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto j
ad:
	i2 = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[511])))
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(i3)+76))
	if eB == 0 {
		goto cI
	}
	i4 = m.T0[eB].(func(*base.Module, int32, int32, int32) int32)(m, c, eA, p)
	a = m.M
	eC = i4
cJ:
	if 0 <= eC {
		goto j
	}
	h = e
	i = g
	j = d
	k = 1069
	goto a
bT:
	eg = m.Env.PyErr_Occurred(m)
	a = m.M
	if eg == 0 {
		goto cK
	}
	iP = m.G16
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = m.Env.PyErr_GivenExceptionMatches(m, eg, iQ)
	a = m.M
	if iR == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cK:
	eh = Fn10099(m, bs)
	a = m.M
	if eh == 0 {
		goto h
	}
	u = eh
	goto ae
bU:
	bt = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ei {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ei + 1
cL:
	ej = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ej {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = ej + 1
cM:
	ek = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ek {
		goto ax
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = el
	if el != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ax:
	em = b + 152
	ah = bt
	en = 1
	W = bu
	goto bV
bW:
	et = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= et {
		eu = et
		goto bX
	}
	X = q
	Y = 1067
	goto i
cI:
	i5 = m.Env.PyObject_SetAttr(m, c, eA, p)
	a = m.M
	eC = i5
	goto cJ
bQ:
	i9 = m.Env.PyObject_SetAttr(m, c, eD, ab)
	a = m.M
	eF = i9
	goto bR
bS:
	ja = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[512])))
	jb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(jb)+76))
	if eH == 0 {
		goto cN
	}
	jc = m.G5
	jd = m.T0[eH].(func(*base.Module, int32, int32, int32) int32)(m, c, eG, jc)
	a = m.M
	eI = jd
cO:
	if 0 <= eI {
		goto cP
	}
	h = e
	i = g
	j = d
	k = 1073
	goto a
cN:
	je = m.G5
	jf = m.Env.PyObject_SetAttr(m, c, eG, je)
	a = m.M
	eI = jf
	goto cO
cP:
	eJ = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[497])))
	bv = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[513])))
	jh = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, jg, bv, jh)
	a = m.M
	if aj == 0 {
		goto cQ
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eK {
		o = aj
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = eK + 1
	o = aj
ay:
	jl = m.G9
	if o == jl {
		goto az
	}
	jm = m.G10
	if o == jm {
		goto az
	}
	jn = m.G5
	if o != jn {
		goto cR
	}
az:
	jo = m.G9
	eO = base.B2i32(o == jo)
cS:
	eP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eP {
		goto aA
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eQ
	if eQ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aA:
	if eO == 0 {
		goto aB
	}
	jp = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[514])))
	jq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(jq)+76))
	if eS == 0 {
		goto cT
	}
	jr = m.G5
	js = m.T0[eS].(func(*base.Module, int32, int32, int32) int32)(m, c, eR, jr)
	a = m.M
	eT = js
cU:
	if 0 <= eT {
		goto aB
	}
	h = e
	i = g
	j = d
	k = 1075
	goto a
aC:
	h = e
	i = g
	j = d
	k = 1074
	goto a
cQ:
	eL = m.Env.PyErr_Occurred(m)
	a = m.M
	if eL == 0 {
		goto cV
	}
	ji = m.G16
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = m.Env.PyErr_GivenExceptionMatches(m, eL, jj)
	a = m.M
	if jk == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cV:
	eM = Fn10099(m, bv)
	a = m.M
	if eM == 0 {
		goto aC
	}
	o = eM
	goto ay
cR:
	eN = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= eN {
		eO = eN
		goto cS
	}
	G = o
	H = 1074
	goto d
aB:
	eU = 1076
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[515])))
	A = Fn10084(m, jw)
	a = m.M
	if A == 0 {
		l = eU
		goto b
	}
	jx = *(*int32)(unsafe.Add(a, uint32(A)+4))
	jy = m.G21
	if jx == jy {
		goto cW
	}
	ak = A
	eZ = b + 156
	e0 = -2147483648
	by = 0
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = by
	N = Fn10092(m, ak, eZ, e0)
	a = m.M
	Fn10064(m, by)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < e1 {
		goto aD
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = e2
	if e2 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aD:
	if N == 0 {
		l = eU
		goto b
	}
	jz = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[516])))
	jA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(jA)+76))
	if e4 == 0 {
		goto cY
	}
	jB = m.T0[e4].(func(*base.Module, int32, int32, int32) int32)(m, c, e3, N)
	a = m.M
	e5 = jB
cZ:
	if 0 <= e5 {
		goto c0
	}
	G = N
	H = 1076
	goto d
cT:
	jt = m.G5
	ju = m.Env.PyObject_SetAttr(m, c, eR, jt)
	a = m.M
	eT = ju
	goto cU
cW:
	bw = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(A)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < eV {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = eV + 1
c1:
	eW = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < eW {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = eW + 1
c2:
	eX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eX {
		goto aE
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eY
	if eY != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aE:
	ak = bw
	eZ = b + 152
	e0 = 1
	by = bx
	goto cX
cY:
	jC = m.Env.PyObject_SetAttr(m, c, e3, N)
	a = m.M
	e5 = jC
	goto cZ
c0:
	e6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e6 {
		goto aF
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e7
	if e7 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aF:
	e8 = 1077
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[517])))
	B = Fn10084(m, jE)
	a = m.M
	if B == 0 {
		l = e8
		goto b
	}
	jF = *(*int32)(unsafe.Add(a, uint32(B)+4))
	jG = m.G21
	if jF == jG {
		goto c3
	}
	al = B
	fd = b + 156
	fe = -2147483648
	bB = 0
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bB
	O = Fn10092(m, al, fd, fe)
	a = m.M
	Fn10064(m, bB)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ff {
		goto aG
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fg
	if fg != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aG:
	if O == 0 {
		l = e8
		goto b
	}
	jH = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[518])))
	jI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(jI)+76))
	if fi == 0 {
		goto c5
	}
	jJ = m.T0[fi].(func(*base.Module, int32, int32, int32) int32)(m, c, fh, O)
	a = m.M
	fj = jJ
c6:
	if 0 <= fj {
		goto c7
	}
	G = O
	H = 1077
	goto d
c3:
	bz = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(B)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < e9 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = e9 + 1
c8:
	fa = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fa {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = fa + 1
c9:
	fb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fb {
		goto aH
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fc
	if fc != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aH:
	al = bz
	fd = b + 152
	fe = 1
	bB = bA
	goto c4
c5:
	jK = m.Env.PyObject_SetAttr(m, c, fh, O)
	a = m.M
	fj = jK
	goto c6
c7:
	fk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fk {
		goto aI
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fl
	if fl != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aI:
	jL = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[519])))
	jM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(jM)+76))
	if fn == 0 {
		goto da
	}
	jN = m.G9
	jO = m.T0[fn].(func(*base.Module, int32, int32, int32) int32)(m, c, fm, jN)
	a = m.M
	fo = jO
db:
	if 0 <= fo {
		goto dc
	}
	h = e
	i = g
	j = d
	k = 1078
	goto a
da:
	jP = m.G9
	jQ = m.Env.PyObject_SetAttr(m, c, fm, jP)
	a = m.M
	fo = jQ
	goto db
dc:
	jR = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[520])))
	C = Fn10084(m, jS)
	a = m.M
	if C == 0 {
		h = e
		i = g
		j = d
		k = 1080
		goto a
	}
	jT = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[521])))
	jU = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(jU)+72))
	if fq == 0 {
		goto dd
	}
	jV = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, C, fp)
	a = m.M
	D = jV
de:
	if D != 0 {
		goto df
	}
	G = C
	H = 1080
	goto d
dd:
	jW = m.Env.PyObject_GetAttr(m, C, fp)
	a = m.M
	D = jW
	goto de
df:
	fr = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fr {
		goto aJ
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fs
	if fs != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aJ:
	jX = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[522])))
	jY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(jY)+76))
	if fu == 0 {
		goto dg
	}
	jZ = m.T0[fu].(func(*base.Module, int32, int32, int32) int32)(m, c, ft, D)
	a = m.M
	fv = jZ
dh:
	if 0 <= fv {
		goto di
	}
	X = D
	Y = 1080
	goto i
dg:
	j0 = m.Env.PyObject_SetAttr(m, c, ft, D)
	a = m.M
	fv = j0
	goto dh
di:
	fw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fw {
		goto aK
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fx
	if fx != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aK:
	fy = 1081
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[523])))
	E = Fn10084(m, j2)
	a = m.M
	if E == 0 {
		l = fy
		goto b
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	j4 = m.G21
	if j3 == j4 {
		goto dj
	}
	fD = b + 156
	am = E
	fE = -2147483648
	bE = 0
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bE
	P = Fn10092(m, am, fD, fE)
	a = m.M
	Fn10064(m, bE)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fF {
		goto aL
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fG
	if fG != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aL:
	if P == 0 {
		l = fy
		goto b
	}
	j5 = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[524])))
	j6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(j6)+76))
	if fI == 0 {
		goto dl
	}
	j7 = m.T0[fI].(func(*base.Module, int32, int32, int32) int32)(m, c, fH, P)
	a = m.M
	fJ = j7
dm:
	if 0 <= fJ {
		goto dn
	}
	X = P
	Y = 1081
	goto i
dj:
	bC = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fz {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = fz + 1
do:
	fA = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fA {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = fA + 1
dp:
	fB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fB {
		goto aM
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fC
	if fC != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aM:
	fD = b + 152
	am = bC
	fE = 1
	bE = bD
	goto dk
dl:
	j8 = m.Env.PyObject_SetAttr(m, c, fH, P)
	a = m.M
	fJ = j8
	goto dm
dn:
	fK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fK {
		goto aN
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fL
	if fL != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aN:
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[525])))
	F = Fn10084(m, ka)
	a = m.M
	if F == 0 {
		goto aO
	}
	kb = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[526])))
	kc = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(kc)+72))
	if fN == 0 {
		goto dq
	}
	kd = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, F, fM)
	a = m.M
	v = kd
dr:
	if v != 0 {
		goto ds
	}
	G = F
	H = 1083
	goto d
aO:
	h = e
	i = g
	j = d
	k = 1083
	goto a
dq:
	ke = m.Env.PyObject_GetAttr(m, F, fM)
	a = m.M
	v = ke
	goto dr
ds:
	fO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fO {
		goto aP
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fP
	if fP != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aP:
	kf = *(*int32)(unsafe.Add(a, uint32(v)+4))
	kg = m.G21
	if kf == kg {
		goto dt
	}
	an = v
	bH = 0
	fU = -2147483647
	fV = b + 156
du:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bH
	aH = Fn10092(m, an, fV, fU)
	a = m.M
	Fn10064(m, bH)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fW {
		goto aQ
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fX
	if fX != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aQ:
	if aH == 0 {
		goto aO
	}
	fY = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fY {
		goto aR
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fZ
	if fZ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aR:
	f0 = m.G5
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < f1 {
		f3 = f0
		goto dv
	}
	f2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f2))) = f1 + 1
	f3 = f2
dv:
	aI = e
	ao = f3
	ap = g
	aJ = d
	goto Q
dt:
	bF = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(v)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fQ {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = fQ + 1
dw:
	fR = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < fR {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = fR + 1
dx:
	fS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fS {
		goto aS
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fT
	if fT != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aS:
	an = bF
	bH = bG
	fU = 2
	fV = b + 152
	goto du
}
func Fn10307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bJ, ge, b, gf, a3, a4, bK, a5, gg, gh, w, ax, gi, gj, gk, ay int32
	var bL, c, T, bM, bN, gl, gm, U, bO, bP, az, gn, gp, gq, bQ, bR int32
	var bS, bT, bU, gr, a6, gs, V, bV, bW, gt, gu, gv, a7, i, gw, gx int32
	var gy, gz, bX, bY, bZ, b0, a8, b1, gA, gB, W, b2, b3, b4, b5, gC int32
	var a9, b6, gD, gE, X, b7, b8, b9, ca, cb, gF, cc, gG, cd, gH, gI int32
	var f, ce, cf, cg, gJ, gK, Y, ch, ba, ci, cj, ck, cl, cm, cn, co int32
	var gL, bb, gM, Z, cp, cq, gN, gO, gP, bc, q, gQ, cr, cs, x, gR int32
	var ct, cu, bd, aA, cv, gS, cw, cx, y, cy, cz, cA, aB, gT, z, cB int32
	var gU, aC, aD, cC, cD, cE, cF, aa, H, cG, cH, cI, ab, cJ, cK, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, aE, gV, be, r, gW, cT, aF, cU, bf int32
	var cV, gX, ac, I, A, cW, gY, bg, gZ, ad, cX, cY, g0, g1, g2, bh int32
	var g3, g4, cZ, c0, g5, g6, B, g7, c1, g8, c2, g9, ha, C, c3, hb int32
	var c4, c5, c6, c7, c8, hc, bi, hd, ae, c9, da, he, hf, hg, bj, af int32
	var db, hh, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, D, hi, dn int32
	var hj, do, hk, hl, hm, dp, hn, ho, hp, hq, J, dq, dr, ds, dt, du int32
	var dv, dw, dx, K, L, hr, dy, bk, bl, bm, N, aG, j, dz, dA, dB int32
	var dC, dD, hs, ht, hu, hv, hw, bn, dE, dF, hx, bo, hy, hz, dG, hA int32
	var hB, dH, hC, bp, hD, ag, dI, dJ, hE, hF, hG, bq, k, hH, hI, hJ int32
	var hK, dK, dL, dM, dN, dO, dP, dQ, hL, br, hM, ah, dR, dS, hN, hO int32
	var hP, bs, E, hQ, dT, hR, dU, hS, hT, g, aH, dV, dW, dX, hU, bt int32
	var hV, ai, dY, dZ, hW, hX, hY, bu, aj, hZ, h0, aI, aJ, d0, d1, d2 int32
	var d3, ak, O, d4, d5, al, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef int32
	var h1, bv, h2, am, eg, eh, h3, h4, h5, bw, l, h6, h7, h8, h9, ei int32
	var ej, ek, el, em, en, eo, ia, bx, ib, an, ep, eq, ic, id, ie, by int32
	var F, ig, er, ih, es, ii, ij, h, et, eu, ev, ew, ik, bz, il, ao int32
	var ex, ey, im, in, io, bA, ap, ip, iq, aK, aL, ez, eA, eB, eC, aq int32
	var P, eD, eE, ar, eF, eG, eH, eI, eJ, eK, bB, eL, eM, aM, ir, bC int32
	var s, is, eN, as, eO, aN, eP, it, eQ, bD, eR, iu, eS, iv, eT, iw int32
	var ix, e, iy, eU, iz, eV, iA, eW, iB, iC, G, iD, iE, at, eX, eY int32
	var eZ, e0, e1, e2, e3, e4, e5, e6, bE, iF, iG, iH, e7, e8, iI, iJ int32
	var au, e9, fa, fb, fc, iK, iL, iM, iN, iO, iP, fd, fe, iQ, iR, aO int32
	var ff, fg, fh, fi, fj, fk, fl, iS, iT, iU, d, iV, t, u, Q, aP int32
	var fm, fn, aQ, fo, fp, aR, fq, fr, aS, fs, ft, fu, n, bF, iW, fv int32
	var fw, bG, fx, av, fy, bH, fz, o, p, bI, fA, fB, iX, iY, aT, fC int32
	var fD, fE, fF, fG, aU, fH, fI, fJ, fK, fL, fM, R, aV, aW, iZ, i0 int32
	var aX, fN, fO, fP, fQ, fR, fS, fT, aY, fU, fV, fW, fX, fY, fZ, aZ int32
	var f0, f1, a0, f2, f3, f4, a1, f5, f6, f7, f8, f9, v, ga, S, a2 int32
	var gb, gc, gd, aw int32
	var i1 int64
	_, _, _ = gk, gq, i0
	bJ = 0
	ge = m.G0
	b = ge - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bJ
	gf = m.G1
	i1 = *(*int64)(unsafe.Add(a, uint32(gf)+uint32(_consts[527])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i1
	if l3 == bJ {
		goto J
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a3 < 0 {
		goto c
	}
	if a3 == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto aZ
	default:
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = az + 32571
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az + 104833
	gn = m.G12
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_Format(m, gp, az+104287, b)
	a = m.M
c:
	gd = m.G1
	Fn10080(m, gd+32554, 1202, gd+2360)
	a = m.M
	aw = 0
f:
	m.G0 = b + 96
	return aw
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a2 == 0 {
		aw = S
		goto f
	}
	gb = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gb {
		aw = S
		goto f
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gc
	if gc != 0 {
		aw = S
		goto f
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	aw = S
	goto f
b:
	ga = m.G1
	Fn10080(m, ga+32554, v, ga+2360)
	a = m.M
	S = 0
	goto h
d:
	Q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aP
	if t == aP {
		goto i
	}
	fm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fm {
		goto i
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fn
	if fn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aQ == 0 {
		goto j
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fo {
		goto j
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fp
	if fp != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
j:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aR == 0 {
		goto k
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fq {
		goto k
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fr
	if fr != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
k:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aS == 0 {
		goto l
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fs {
		goto l
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ft
	if ft != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
l:
	fu = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	n = *(*int32)(unsafe.Add(a, uint32(fu)))
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(fu))) = bF
	if n == bF {
		goto a1
	}
	iW = m.G5
	if n != iW {
		goto a2
	}
a1:
	if n == 0 {
		goto m
	}
	fv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fv {
		goto m
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fw
	if fw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	fz = 0
	o = fz
	p = fz
	bI = bF
a3:
	Fn10081(m, Q, b+72, b+68, b+80)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fA {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fA + 1
a4:
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fB
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[528])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aT = m.Env.PyObject_VectorcallMethod(m, iY, b+56, int32(-2147483647), fB)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fC {
		goto L
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fD
	if fD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	if aT == 0 {
		goto a5
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fE {
		goto M
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fF
	if fF != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
M:
	fG = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	aU = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = bI
	if aU == 0 {
		goto n
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fH {
		goto n
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fI
	if fI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
n:
	if p == 0 {
		goto o
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fJ {
		goto o
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fK
	if fK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if o == 0 {
		goto p
	}
	fL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fL {
		goto p
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fM
	if fM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aW == 0 {
		goto N
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(aW)+20))
	if iZ == R {
		goto N
	}
	i0 = m.Env.PyException_SetTraceback(m, aW, R)
	a = m.M
N:
	aX = *(*int32)(unsafe.Add(a, uint32(Q)+88))
	*(*int32)(unsafe.Add(a, uint32(Q)+88)) = aW
	if aX == 0 {
		goto q
	}
	fN = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fN {
		goto q
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fO
	if fO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
q:
	if aV == 0 {
		goto r
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fP {
		goto r
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fQ
	if fQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
r:
	if R == 0 {
		v = u
		goto b
	}
	fR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fR {
		v = u
		goto b
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fS
	if fS == 0 {
		f8 = R
		f9 = u
		goto O
	}
	v = u
	goto b
P:
	t = 0
	u = 1205
	goto d
Q:
	t = 0
	u = 1209
	goto d
a:
	iV = *(*int32)(unsafe.Add(a, uint32(b)+92))
	t = iV
	u = d
	goto d
a6:
	bS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bS {
		goto R
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bT
	if bT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
R:
	bU = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[497])))
	a6 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[513])))
	gs = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, gr, a6, gs)
	a = m.M
	if V == 0 {
		goto a7
	}
	bV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bV {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bV + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	i = V
a9:
	gw = m.G9
	if i == gw {
		goto S
	}
	gx = m.G10
	if i == gx {
		goto S
	}
	gy = m.G5
	if i != gy {
		goto ba
	}
S:
	gz = m.G9
	bY = base.B2i32(i == gz)
bb:
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bZ {
		goto T
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b0
	if b0 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if bY == 0 {
		a9 = a8
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	if 1073741823 < a8 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a8 + 1
bc:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b1
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[529])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	W = m.Env.PyObject_VectorcallMethod(m, gB, b+56, int32(-2147483647), b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = W
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b2 {
		goto V
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b3
	if b3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if W != 0 {
		goto bd
	}
	d = 1206
	goto a
be:
	if w == 0 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bQ {
		goto c
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bR
	if bR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
s:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bM + 1
bf:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bN
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[530])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	U = m.Env.PyObject_VectorcallMethod(m, gm, b+56, int32(-2147483647), bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto W
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if U != 0 {
		goto a6
	}
	d = 1204
	goto a
J:
	if l2 != 1 {
		goto a0
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	bL = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bL {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bL + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay
	c = ay
	goto s
K:
	a5 = 0
	gg = m.G1
	gh = Fn10172(m, l3, l1+l2<<2, b+56, a5, b+52, l2, a3, gg+32571, a5)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if gh < a5 {
		goto be
	}
	if l2 != 0 {
		c = w
		goto s
	}
	if w != 0 {
		c = w
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax + 32571
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ax + 104833
	gi = m.G12
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_Format(m, gj, ax+104287, b+32)
	a = m.M
	goto c
aZ:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bK = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bK {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bK + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	goto K
a7:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto bi
	}
	gt = m.G16
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_GivenExceptionMatches(m, bW, gu)
	a = m.M
	if gv == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	a7 = Fn10099(m, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a7
	if a7 == 0 {
		goto P
	}
	i = a7
	goto a9
ba:
	bX = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bX {
		bY = bX
		goto bb
	}
	d = 1205
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	if 1073741823 < a9 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a9 + 1
bj:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b6
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[531])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	X = m.Env.PyObject_VectorcallMethod(m, gE, b+56, int32(-2147483647), b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b7 {
		goto X
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b8
	if b8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if X != 0 {
		goto bk
	}
	d = 1207
	goto a
bd:
	b4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b4 {
		goto Y
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b5
	if b5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Y:
	gC = *(*int32)(unsafe.Add(a, uint32(c)))
	a9 = gC
	goto U
bk:
	b9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b9 {
		goto Z
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ca
	if ca != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Z:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cb
	gF = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[518])))
	gG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(gG)+72))
	if cd == cb {
		goto bl
	}
	gH = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, c, cc)
	a = m.M
	f = gH
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	ce = 1208
	if f == 0 {
		d = ce
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cf {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cf + 1
bn:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cg
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	Y = m.Env.PyObject_VectorcallMethod(m, gK, b+56, int32(-2147483647), cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if ch < 1073741824 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
t:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cl
	if Y == cl {
		d = ce
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cm {
		goto aa
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cn
	if cn != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aa:
	co = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[497])))
	bb = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[533])))
	gM = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, gL, bb, gM)
	a = m.M
	if Z == 0 {
		goto bp
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cp {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cp + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	q = Z
br:
	gQ = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[534])))
	x = m.Env.X_PyType_Lookup(m, cr, cs)
	a = m.M
	if x == 0 {
		goto bs
	}
	gR = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(gR)+136))
	if ct != 0 {
		goto bt
	}
	cu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cu {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cu + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	aA = x
bv:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cv
	gS = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[535])))
	y = m.Env.X_PyType_Lookup(m, cw, cx)
	a = m.M
	if y == cv {
		goto bw
	}
	cy = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+136))
	if cz != 0 {
		goto bx
	}
	cA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cA {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cA + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	z = y
	cB = cy
bz:
	gU = m.G21
	if cB == gU {
		goto bA
	}
	aa = z
	H = 0
	cG = b + 60
	cH = -2147483648
bB:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	ab = Fn10092(m, aa, cG, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	if H == cI {
		goto u
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cJ {
		goto u
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cK
	if cK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cL {
		goto ab
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cM
	if cM != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ab:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cN
	if ab == cN {
		goto v
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cO {
		goto ac
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cP
	if cP != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cQ {
		goto ad
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cR
	if cR != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ad:
	cS = b + 60
	aE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gV = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	be = gV
bC:
	r = *(*int32)(unsafe.Add(a, uint32(be)))
	if r == 0 {
		goto bD
	}
	gW = m.G5
	if r != gW {
		goto bE
	}
bD:
	cT = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if cT != 0 {
		be = cT
		goto bC
	}
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	ac = aF
	I = aF
	A = aF
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	cW = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[497])))
	bg = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[536])))
	gZ = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, gY, bg, gZ)
	a = m.M
	if ad == 0 {
		goto bG
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cX {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cX + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	B = ad
bI:
	g7 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[512])))
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(g8)+72))
	if c2 == 0 {
		goto bJ
	}
	g9 = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, c, c1)
	a = m.M
	C = g9
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	c3 = 1210
	if C == 0 {
		K = B
		L = c3
		goto e
	}
	hb = m.Env.PyObject_SetItem(m, B, C, c)
	a = m.M
	if hb < 0 {
		K = B
		L = c3
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c4 {
		goto ae
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c5
	if c5 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c6 {
		goto af
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c7
	if c7 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
af:
	c8 = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[497])))
	bi = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[537])))
	hd = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, hc, bi, hd)
	a = m.M
	if ae == 0 {
		goto bL
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c9 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = c9 + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	af = ae
bN:
	db = 0
	hh = m.Env.PyObject_DelItem(m, af, c)
	a = m.M
	if db <= hh {
		goto bO
	}
	K = db
	L = 1211
e:
	Fn10064(m, K)
	a = m.M
	hr = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn10064(m, hr)
	a = m.M
	dy = m.G1
	Fn10080(m, dy+32554, L, dy+2360)
	a = m.M
	Fn10081(m, aE, b+84, b+92, b+76)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bm
	N = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	if N == 0 {
		goto w
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	j = Fn10093(m, aG, N, 0)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dz {
		goto ag
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dA
	if dA != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	dB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dB {
		goto ah
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dC
	if dC != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ah:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dD
	if j == dD {
		goto w
	}
	hs = m.G9
	if j == hs {
		goto ai
	}
	ht = m.G10
	if j == ht {
		goto ai
	}
	hu = m.G5
	if j != hu {
		goto bP
	}
ai:
	hv = m.G9
	bn = base.B2i32(j == hv)
bQ:
	dE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dE {
		goto aj
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dF
	if dF != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aj:
	if bn < 0 {
		goto w
	}
	if bn != 0 {
		goto bR
	}
	hx = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn10170(m, hx, bk, bl, bm)
	a = m.M
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bo
w:
	hy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	hz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn10082(m, aE, A, hy, hz)
	a = m.M
g:
	d = 1209
	goto a
bl:
	gI = m.Env.PyObject_GetAttr(m, c, cc)
	a = m.M
	f = gI
	goto bm
bo:
	ba = ch + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
	if ba == 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cj = ba
bT:
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ck
	if ck != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto t
bS:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ci = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ci {
		goto t
	}
	cj = ci
	goto bT
bp:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto bU
	}
	gN = m.G16
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.Env.PyErr_GivenExceptionMatches(m, cq, gO)
	a = m.M
	if gP == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	bc = Fn10099(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bc
	if bc == 0 {
		goto Q
	}
	q = bc
	goto br
ak:
	hH = m.G9
	if k == hH {
		goto al
	}
	hI = m.G10
	if k == hI {
		goto al
	}
	hJ = m.G5
	if k != hJ {
		goto bV
	}
al:
	hK = m.G9
	dL = base.B2i32(k == hK)
bW:
	dM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dM {
		goto am
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dN
	if dN != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
am:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dO
	if dL == dO {
		goto x
	}
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dP
	dQ = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[497])))
	br = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[520])))
	hM = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, hL, br, hM)
	a = m.M
	if ah == dP {
		goto bX
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dR {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dR + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	E = ah
bZ:
	hQ = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[538])))
	hR = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(hR)+72))
	if dU == 0 {
		goto b0
	}
	hS = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, E, dT)
	a = m.M
	g = hS
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	aH = 1214
	if g == 0 {
		d = aH
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dV {
		goto an
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dW
	if dW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
an:
	dX = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[497])))
	bt = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[539])))
	hV = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, hU, bt, hV)
	a = m.M
	if ai == 0 {
		goto b2
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dY {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dY + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	aj = ai
b4:
	hZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h0 = m.G21
	if hZ == h0 {
		goto b5
	}
	ak = g
	O = 0
	d4 = -2147483647
	d5 = cS
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	al = Fn10092(m, ak, d5, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	if O == 0 {
		goto y
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d6 {
		goto y
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d7
	if d7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	d8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d8 {
		goto ao
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d9
	if d9 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ea = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ea {
		goto ap
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eb
	if eb != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ap:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ec
	if al == ec {
		d = aH
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ed {
		goto x
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ee
	if ee != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
x:
	ef = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[497])))
	bv = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[540])))
	h2 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, h1, bv, h2)
	a = m.M
	if am == 0 {
		goto b7
	}
	eg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eg {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = eg + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	l = am
b9:
	h6 = m.G9
	if l == h6 {
		goto aq
	}
	h7 = m.G10
	if l == h7 {
		goto aq
	}
	h8 = m.G5
	if l != h8 {
		goto ca
	}
aq:
	h9 = m.G9
	ej = base.B2i32(l == h9)
cb:
	ek = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ek {
		goto ar
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = el
	if el != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ar:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = em
	if ej == em {
		goto as
	}
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = en
	eo = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[497])))
	bx = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[520])))
	ib = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, ia, bx, ib)
	a = m.M
	if an == en {
		goto cc
	}
	ep = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ep {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = ep + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	F = an
ce:
	ig = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[541])))
	ih = *(*int32)(unsafe.Add(a, uint32(F)+4))
	es = *(*int32)(unsafe.Add(a, uint32(ih)+72))
	if es == 0 {
		goto cf
	}
	ii = m.T0[es].(func(*base.Module, int32, int32) int32)(m, F, er)
	a = m.M
	h = ii
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	et = 1216
	if h != 0 {
		goto ch
	}
	t = 0
	u = et
	goto d
z:
	dH = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[497])))
	bp = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[539])))
	hD = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, hC, bp, hD)
	a = m.M
	if ag == 0 {
		goto ci
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dI {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dI + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	k = ag
	goto ak
at:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx
	K = dx
	L = dw
	goto e
bs:
	g5 = m.G4
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	m.Env.PyErr_SetObject(m, g6, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	goto g
bt:
	bd = m.T0[ct].(func(*base.Module, int32, int32, int32) int32)(m, x, q, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bd
	if bd == 0 {
		goto g
	}
	aA = bd
	goto bv
v:
	cZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cZ {
		goto au
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = c0
	if c0 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	goto g
bw:
	g3 = m.G4
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	m.Env.PyErr_SetObject(m, g4, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto v
bx:
	aB = m.T0[cz].(func(*base.Module, int32, int32, int32) int32)(m, y, q, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB
	if aB == 0 {
		goto v
	}
	gT = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	z = aB
	cB = gT
	goto bz
bA:
	aC = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cC {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cC + 1
ck:
	cD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cD {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cD + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	cE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cE {
		goto av
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cF
	if cF != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
av:
	aa = aD
	H = aC
	cG = b + 56
	cH = 1
	goto bB
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	cU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cU {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cU + 1
cm:
	bf = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cV {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cV + 1
cn:
	gX = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	ac = r
	I = gX
	A = bf
	goto bF
bG:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto aw
	}
	g0 = m.G16
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = m.Env.PyErr_GivenExceptionMatches(m, cY, g1)
	a = m.M
	if g2 != 0 {
		goto co
	}
	dv = b + 92
	dw = 1210
	goto at
aw:
	bh = Fn10099(m, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh
	if bh != 0 {
		B = bh
		goto bI
	}
	K = 0
	L = 1210
	goto e
co:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
bJ:
	ha = m.Env.PyObject_GetAttr(m, c, c1)
	a = m.M
	C = ha
	goto bK
bL:
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		goto ax
	}
	he = m.G16
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_GivenExceptionMatches(m, da, hf)
	a = m.M
	if hg != 0 {
		goto cp
	}
	dv = b + 84
	dw = 1211
	goto at
ax:
	bj = Fn10099(m, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	if bj != 0 {
		af = bj
		goto bN
	}
	K = 0
	L = 1211
	goto e
cp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
bO:
	dc = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dc {
		goto ay
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dd
	if dd != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ay:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = de
	if A == de {
		goto A
	}
	df = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < df {
		goto A
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dg
	if dg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	if ac == 0 {
		goto B
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dh {
		goto B
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = di
	if di != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
B:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dj
	if I == dj {
		goto C
	}
	dk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dk {
		goto C
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dl
	if dl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
C:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dm
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == dm {
		goto z
	}
	hi = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[542])))
	hj = *(*int32)(unsafe.Add(a, uint32(D)+4))
	do = *(*int32)(unsafe.Add(a, uint32(hj)+64))
	if do != 0 {
		goto cq
	}
	hk = m.Env.PyObject_Call(m, D, dn, int32(0))
	a = m.M
	J = hk
az:
	dq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dq {
		goto aA
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dr
	if dr != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aA:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ds
	if J == ds {
		goto g
	}
	dt = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dt {
		goto aB
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = du
	if du != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto z
cq:
	hl = m.G1
	hm = m.Env.Py_EnterRecursiveCall(m, hl+11065)
	a = m.M
	if hm != 0 {
		goto aC
	}
	dp = m.T0[do].(func(*base.Module, int32, int32, int32) int32)(m, D, dn, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dp != 0 {
		J = dp
		goto az
	}
	hn = m.Env.PyErr_Occurred(m)
	a = m.M
	if hn != 0 {
		goto aC
	}
	ho = m.G1
	hp = m.G19
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	m.Env.PyErr_SetString(m, hq, ho+43629)
	a = m.M
aC:
	J = 0
	goto az
bR:
	Fn10064(m, bk)
	a = m.M
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dG
	Fn10064(m, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dG
	Fn10064(m, bm)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	hB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn10082(m, aE, A, hA, hB)
	a = m.M
	goto z
bP:
	hw = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	bn = hw
	goto bQ
ci:
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ == 0 {
		goto aD
	}
	hE = m.G16
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_GivenExceptionMatches(m, dJ, hF)
	a = m.M
	if hG != 0 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	d = 1213
	goto a
aD:
	bq = Fn10099(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bq
	if bq != 0 {
		k = bq
		goto ak
	}
	d = 1213
	goto a
cr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
bV:
	dK = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= dK {
		dL = dK
		goto bW
	}
	d = 1213
	goto a
bX:
	dS = m.Env.PyErr_Occurred(m)
	a = m.M
	if dS == 0 {
		goto aE
	}
	hN = m.G16
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = m.Env.PyErr_GivenExceptionMatches(m, dS, hO)
	a = m.M
	if hP != 0 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	d = 1214
	goto a
aE:
	bs = Fn10099(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bs
	if bs != 0 {
		E = bs
		goto bZ
	}
	d = 1214
	goto a
cs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
b0:
	hT = m.Env.PyObject_GetAttr(m, E, dT)
	a = m.M
	g = hT
	goto b1
b2:
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == 0 {
		goto aF
	}
	hW = m.G16
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = m.Env.PyErr_GivenExceptionMatches(m, dZ, hX)
	a = m.M
	if hY != 0 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	d = aH
	goto a
aF:
	bu = Fn10099(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu
	if bu == 0 {
		d = aH
		goto a
	}
	aj = bu
	goto b4
ct:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
b5:
	aI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d0 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = d0 + 1
cu:
	d1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d1 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d1 + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aJ
	d2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d2 {
		goto aG
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d3
	if d3 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aG:
	ak = aJ
	O = aI
	d4 = 2
	d5 = b + 56
	goto b6
b7:
	eh = m.Env.PyErr_Occurred(m)
	a = m.M
	if eh == 0 {
		goto aH
	}
	h3 = m.G16
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = m.Env.PyErr_GivenExceptionMatches(m, eh, h4)
	a = m.M
	if h5 != 0 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	d = 1215
	goto a
aH:
	bw = Fn10099(m, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bw
	if bw != 0 {
		l = bw
		goto b9
	}
	d = 1215
	goto a
cw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aH
ca:
	ei = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= ei {
		ej = ei
		goto cb
	}
	d = 1215
	goto a
as:
	aM = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ir = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	bC = ir
cx:
	s = *(*int32)(unsafe.Add(a, uint32(bC)))
	if s == 0 {
		goto cy
	}
	is = m.G5
	if s != is {
		goto cz
	}
cy:
	eN = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if eN != 0 {
		bC = eN
		goto cx
	}
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	eQ = as
	bD = as
	eR = as
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	iu = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[496])))
	iv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(iv)+72))
	if eT == 0 {
		goto cB
	}
	iw = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, c, eS)
	a = m.M
	e = iw
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	if e != 0 {
		goto cD
	}
	iy = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bE = iy
aI:
	Fn10064(m, bE)
	a = m.M
	iF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10064(m, iF)
	a = m.M
	iG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn10064(m, iG)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10064(m, iH)
	a = m.M
	e7 = m.G1
	Fn10080(m, e7+32554, 1219, e7+2360)
	a = m.M
	Fn10081(m, aM, b+76, b+84, b+88)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e8 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e8 + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	iI = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[524])))
	au = m.Env.PyObject_VectorcallMethod(m, iJ, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = au
	e9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e9 {
		goto aJ
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fa
	if fa != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aJ:
	if au == 0 {
		goto cF
	}
	fb = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fb {
		goto aK
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fc
	if fc != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aK:
	iK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn10064(m, iK)
	a = m.M
	iL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn10064(m, iL)
	a = m.M
	iM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10064(m, iM)
	a = m.M
	iN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	iO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	iP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10082(m, aM, iN, iO, iP)
	a = m.M
cG:
	fd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fd {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fd + 1
cH:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fe
	iQ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[528])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aO = m.Env.PyObject_VectorcallMethod(m, iR, b+56, int32(-2147483647), fe)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ff {
		goto aL
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fg
	if fg != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aL:
	if aO != 0 {
		goto cI
	}
	v = 1223
	goto b
cc:
	eq = m.Env.PyErr_Occurred(m)
	a = m.M
	if eq == 0 {
		goto aM
	}
	ic = m.G16
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_GivenExceptionMatches(m, eq, id)
	a = m.M
	if ie != 0 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	d = 1216
	goto a
aM:
	by = Fn10099(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = by
	if by != 0 {
		F = by
		goto ce
	}
	d = 1216
	goto a
cJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aM
cf:
	ij = m.Env.PyObject_GetAttr(m, F, er)
	a = m.M
	h = ij
	goto cg
ch:
	eu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eu {
		goto aN
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ev
	if ev != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aN:
	ew = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[497])))
	bz = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[540])))
	il = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, ik, bz, il)
	a = m.M
	if ao == 0 {
		goto cK
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ex {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = ex + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	ap = ao
cM:
	ip = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iq = m.G21
	if ip == iq {
		goto cN
	}
	aq = h
	P = 0
	eD = -2147483647
	eE = cS
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	ar = Fn10092(m, aq, eE, eD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	if P == 0 {
		goto D
	}
	eF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eF {
		goto D
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eG
	if eG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	eH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eH {
		goto aO
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eI
	if eI != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eJ {
		goto aP
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eK
	if eK != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aP:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bB
	if ar == bB {
		t = bB
		u = et
		goto d
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eL {
		goto aQ
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eM
	if eM != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto as
cK:
	ey = m.Env.PyErr_Occurred(m)
	a = m.M
	if ey == 0 {
		goto aR
	}
	im = m.G16
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = m.Env.PyErr_GivenExceptionMatches(m, ey, in)
	a = m.M
	if io != 0 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	d = 1216
	goto a
aR:
	bA = Fn10099(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bA
	if bA != 0 {
		ap = bA
		goto cM
	}
	d = 1216
	goto a
cP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aR
cN:
	aK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ez {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ez + 1
cQ:
	eA = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eA {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = eA + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aL
	eB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eB {
		goto aS
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eC
	if eC != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aS:
	aq = aL
	P = aK
	eD = 2
	eE = b + 56
	goto cO
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	eO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eO {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = eO + 1
cS:
	aN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN
	eP = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eP {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = eP + 1
cT:
	it = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	eQ = s
	bD = it
	eR = aN
	goto cA
cB:
	ix = m.Env.PyObject_GetAttr(m, c, eS)
	a = m.M
	e = ix
	goto cC
cF:
	iS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	iT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	iU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10082(m, aM, iS, iT, iU)
	a = m.M
	d = 1221
	goto a
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	eU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eU {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eU + 1
cU:
	iz = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[543])))
	iA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(iA)+72))
	if eW == 0 {
		goto cV
	}
	iB = m.T0[eW].(func(*base.Module, int32, int32) int32)(m, c, eV)
	a = m.M
	G = iB
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	if G != 0 {
		goto cX
	}
	bE = e
	goto aI
cV:
	iC = m.Env.PyObject_GetAttr(m, c, eV)
	a = m.M
	G = iC
	goto cW
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[543])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	at = m.Env.PyObject_VectorcallMethod(m, iE, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = at
	eX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eX {
		goto aT
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eY
	if eY != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	eZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eZ {
		goto aU
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e0
	if e0 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aU:
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e2 {
		goto aV
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e3
	if e3 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aV:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e4
	if at == e4 {
		bE = e1
		goto aI
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < e5 {
		goto aW
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = e6
	if e6 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aW:
	Fn10064(m, eR)
	a = m.M
	Fn10064(m, eQ)
	a = m.M
	Fn10064(m, bD)
	a = m.M
	goto cG
cI:
	fh = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fh {
		goto aX
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fi
	if fi != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aX:
	fj = m.G5
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < fk {
		S = fj
		goto h
	}
	fl = m.G5
	*(*int32)(unsafe.Add(a, uint32(fl))) = fk + 1
	S = fl
	goto h
a2:
	bG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fx {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = fx + 1
cY:
	av = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if av != 0 {
		goto cZ
	}
	bH = 0
aY:
	o = bH
	p = bG
	bI = n
	goto a3
cZ:
	fy = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fy {
		bH = av
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = fy + 1
	bH = av
	goto aY
O:
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
	v = f9
	goto b
a5:
	fT = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	aY = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = bI
	if aY == 0 {
		goto E
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fU {
		goto E
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fV
	if fV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
E:
	if p == 0 {
		goto F
	}
	fW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fW {
		goto F
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fX
	if fX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	if o == 0 {
		goto G
	}
	fY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fY {
		goto G
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fZ
	if fZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aZ == 0 {
		goto H
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < f0 {
		goto H
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = f1
	if f1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
H:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a0 == 0 {
		goto I
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < f2 {
		goto I
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = f3
	if f3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
I:
	f4 = 1223
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a1 == 0 {
		v = f4
		goto b
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < f5 {
		v = f4
		goto b
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = f6
	f7 = 1223
	if f6 != 0 {
		v = f7
		goto b
	}
	f8 = a1
	f9 = f7
	goto O
}
