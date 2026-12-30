//go:build !arm64 && !amd64

package p57

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p56"
	"unsafe"
)

func Fn233(m *base.Module) {
	var a int32
	a = m.G1
	base.MemoryFill(m, 860176+a, int32(0), int32(110948))
	return
}
func Fn2986(m *base.Module, l0 int32) int32 {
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
	Fn3000(m, cq+14671, e, cq+1307)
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
	m.Env.PyErr_SetString(m, gL, gJ+98281)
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
	cx = m.Env.PyImport_AddModuleRef(m, cw+15656)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[2]))) = cx
	if cx == 0 {
		d = bJ
		e = 1
		goto a
	}
	cy = m.G1
	cz = m.Env.PyImport_AddModuleRef(m, cy+56488)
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
	gO = m.Env.PyObject_SetAttrString(m, gM, bK+82552, gN)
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
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bM + 14676
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = bM + 45249
	cC = f + 48
	gQ = m.Env.PyOS_snprintf(m, cC, int32(200), bM+66868, f+cB)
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
	cI = m.Env.PyBytes_FromStringAndSize(m, cH+102944, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[5]))) = cI
	if cI == 0 {
		d = cG
		e = 1
		goto a
	}
	cJ = 0
	cK = m.G1
	cL = m.Env.PyUnicode_FromStringAndSize(m, cK+102944, cJ)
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
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(gT+290640+bP))))
	ao = cN
	bi = gU | 65280
	ae = bP + 1
aH:
	if bi&1 == 0 {
		goto aI
	}
	gV = m.G1
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(gV+290640+ae))))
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
	g1 = int32(*(*uint16)(unsafe.Add(a, uint32(g0+290288+bm))))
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
	cQ = gX + 290640 + ae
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
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(gY+290640+ae+2))))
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
	m.Env.PyErr_SetString(m, lx, lv+66037)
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
	hg = *(*int32)(unsafe.Add(a, uint32(hf+889060+bX)))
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
	dg = Fn2987(m, 0, df+718640, aH)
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
	*(*int32)(unsafe.Add(a, uint32(g3+889060+bm+136))) = bo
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
	hx = m.Env.PyDict_GetItemString(m, b0, hw+14676)
	a = m.M
	if hx != 0 {
		goto aX
	}
	dk = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[0])))
	hz = m.Env.PyDict_SetItemString(m, b0, dk+14676, hy)
	a = m.M
	if hz < 0 {
		goto f
	}
aX:
	K = m.G1
	b1 = m.G9
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[24]))) = b1
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[25]))) = b1
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[26]))) = b1
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[27]))) = K + 889528
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[28]))) = K + 889484
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[29]))) = K + 889476
	hA = Fn2988(m)
	a = m.M
	if hA < 0 {
		goto f
	}
	hB = Fn2989(m)
	a = m.M
	if hB < 0 {
		goto f
	}
	hC = Fn2990(m)
	a = m.M
	if hC < 0 {
		goto f
	}
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[30])))
	aI = 0
	ap = Fn2991(m, hE, aI, aI, aI, aI)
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
	aq = Fn2991(m, hJ, aJ, aJ, aJ, aJ)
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
	af = Fn2991(m, hO, f+48, dt, b2, b2)
	a = m.M
	if af == 0 {
		d = dt
		e = 3
		goto a
	}
	du = 3
	hP = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[32])))
	ar = Fn2992(m, af, dv)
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
	ag = Fn2991(m, hU, f+48, L, hV, L)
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
	as = Fn2992(m, ag, dC)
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
	I = Fn2993(m, h1)
	a = m.M
	if I == 0 {
		d = L
		e = 7
		goto a
	}
	h2 = m.G23
	if I == h2 {
		goto Q
	}
	h3 = m.G24
	if I == h3 {
		goto Q
	}
	h4 = m.G5
	if I != h4 {
		goto a0
	}
Q:
	h5 = m.G23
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
	J = Fn2991(m, h8, f+48, 2, b5, b5)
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
	b = Fn2997(m, eG, iQ, eH, eH, iR, iS)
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
	at = Fn2992(m, J, dP)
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
	au = Fn2992(m, J, dO)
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
	av = Fn2993(m, ih)
	a = m.M
	if av == 0 {
		d = L
		e = 10
		goto a
	}
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = b6
	ii = m.G23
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
	ai = Fn2993(m, io)
	a = m.M
	if ai == 0 {
		d = L
		e = 12
		goto a
	}
	d8 = 12
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[42])))
	ax = Fn2993(m, iq)
	a = m.M
	if ax == 0 {
		bb = d8
		bc = ai
		bd = br
		goto j
	}
	ay = Fn2994(m, ai, ax)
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
	p = Fn2995(m, q)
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
	s = Fn2996(m, p)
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
	r = Fn2997(m, s, p, ek, ek, ir, ei)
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
	it = m.Env.PyDict_SetItemString(m, r, is+83084, q)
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
	N = Fn2998(m, aL+718464, iA, iB, iC, iD)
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
	iG = m.G9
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
	aj = Fn2999(m, s, iL, p, r)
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
	O = Fn2998(m, aO+718480, iZ, i0, i1, i2)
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
	i5 = m.G9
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
	P = Fn2998(m, aR+718496, jf, jg, jh, ji)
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
	jl = m.G9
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
	R = Fn2998(m, aT+718512, js, jt, ju, jv)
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
	jy = m.G9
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
	T = Fn2998(m, aV+718528, jF, jG, jH, jI)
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
	jL = m.G9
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
	V = Fn2998(m, aX+718544, jS, jT, jU, jV)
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
	jY = m.G9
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
	ak = Fn2999(m, j4, j3, j2, b)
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
	c = Fn2997(m, fo, j9, fp, fp, ka, kb)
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
	W = Fn2998(m, a0+718560, ki, kj, kk, kl)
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
	ko = m.G9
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
	X = Fn2998(m, a3+718576, ky, kz, kA, kB)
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
	kE = m.G9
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
	Z = Fn2998(m, a5+718592, kL, kM, kN, kO)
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
	kR = m.G9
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
	ab = Fn2998(m, a7+718608, kY, kZ, k0, k1)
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
	k4 = m.G9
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
	ad = Fn2998(m, a9+718624, lb, lc, ld, le)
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
	lh = m.G9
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
	al = Fn2999(m, ln, lm, ll, c)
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
	m.Env.PyErr_SetString(m, lF, lD+14671)
	a = m.M
	goto h
aC:
	gG = 0
	goto aD
}
func Fn3910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 40495
	hm = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hm
	if -1 < l2 {
		goto aO
	}
	cR = ai + 5666
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cR
	if -1 < l2 {
		goto aQ
	}
	cS = ai + 21592
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cS
	hn = m.G15
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = m.Env.PyErr_Format(m, ho, ai+102398, b)
	a = m.M
e:
	hh = m.G1
	Fn3701(m, hh+40431, 1047, hh+2189)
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
	hw = m.G28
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
	j = Fn3687(m, aC, c5, c6)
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
	hx = m.G29
	if dc == hx {
		goto aX
	}
	hy = m.G12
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
	Fn3701(m, g8+40431, a0, g8+2189)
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
	hl = Fn3786(m, l3, l1+l2<<2, b+80, b+76, l2, bH, hk+40495, cO)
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
	cR = ai + 4913
	goto aP
aQ:
	cS = ai + 102944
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
	hs = m.G17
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
	bO = Fn3704(m, bN)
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
	hI = Fn3813(m)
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
	dw = 21592
be:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dv + dw
	hJ = m.G35
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = m.Env.PyErr_Format(m, hK, dv+44210, b+64)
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
	hB = m.G35
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = m.Env.PyErr_Format(m, hC, hA+102482, b+32)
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
	dk = 21592
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dj + dk
	hE = m.G35
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_Format(m, hF, dj+44210, b+48)
	a = m.M
	u = bQ
	v = B
	goto b
bi:
	dk = 102944
	goto bj
bc:
	aJ = 0
	hM = m.T0[bU].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	hN = Fn3808(m, hM, 2)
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
	dw = 102944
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
	hS = m.G23
	if q == hS {
		goto U
	}
	hT = m.G24
	if q == hT {
		goto U
	}
	hU = m.G5
	if q != hU {
		goto bl
	}
U:
	hV = m.G23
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
	ke = m.G28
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
	cJ = Fn3687(m, ac, bs, bt)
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
	hY = m.G17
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
	bX = Fn3704(m, bW)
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
	j4 = m.G28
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
	cF = Fn3687(m, Z, bq, br)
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
	h8 = m.G17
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
	bZ = Fn3704(m, bY)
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
	jU = m.G28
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
	cC = Fn3687(m, W, bo, bp)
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
	ij = m.G17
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
	b1 = Fn3704(m, b0)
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
	iq = m.G23
	if r == iq {
		goto ai
	}
	ir = m.G24
	if r == ir {
		goto ai
	}
	is = m.G5
	if r != is {
		goto bY
	}
ai:
	it = m.G23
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
	C = Fn3686(m, iv)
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
	iB = m.G28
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
	aP = Fn3687(m, Q, a8, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aP
	Fn3674(m, aO)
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
	Fn3797(m, aS, jJ, jK, jL)
	a = m.M
	jM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	jN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	jO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn3797(m, an, jM, jN, jO)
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
	Fn3797(m, an, jG, jH, jI)
	a = m.M
	e = d
	f = c
	g = fM
	h = fN
	i = fO
	goto a
D:
	jt = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn3674(m, jt)
	a = m.M
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	ju = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn3674(m, ju)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aq
	Fn3674(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aq
	jv = m.G35
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = Fn3803(m, aS, jw)
	a = m.M
	if jx == aq {
		bm = aq
		bn = bk
		goto E
	}
	cp = m.G1
	Fn3701(m, cp+40431, bk, cp+2189)
	a = m.M
	Fn3796(m, aS, b+136, b+96, b+100)
	a = m.M
	cq = 1078
	jy = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[88])))
	t = Fn3686(m, jy)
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
	Fn3797(m, aS, jD, jE, jF)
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
	s = Fn3686(m, jo)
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
	jq = m.G28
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
	bj = Fn3687(m, aU, fn, fo)
	a = m.M
	Fn3674(m, cj)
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
	Fn3797(m, an, jk, jl, jm)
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
	n = Fn3793(m, R, b7, b7)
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
	Fn3802(m, an, b+124, b+120, b+116)
	a = m.M
	iP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	iQ = m.G25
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
	E = Fn3686(m, iU)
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
	Fn3674(m, iZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aR
	Fn3674(m, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aR
	i0 = m.G35
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = Fn3803(m, an, i1)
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
	iW = m.G28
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
	eQ = Fn3687(m, aQ, eO, eP)
	a = m.M
	Fn3674(m, ca)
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
	Fn3701(m, eW+40431, cb, eW+2189)
	a = m.M
	Fn3796(m, an, b+132, b+128, b+140)
	a = m.M
	aS = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn3802(m, aS, b+112, b+108, b+104)
	a = m.M
	i3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	i4 = m.G22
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
	bf = Fn3911(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bf
	if bf == 0 {
		ff = 0
		goto aA
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	i6 = m.G22
	if i5 == i6 {
		H = bf
		goto F
	}
	i7 = Fn3912(m, b+136)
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
	G = Fn3686(m, jb)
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
	jh = m.G28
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
	cg = Fn3687(m, T, bg, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cg
	Fn3674(m, aT)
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
	jC = m.G28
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
	bl = Fn3687(m, aW, fG, fH)
	a = m.M
	Fn3674(m, ct)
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
func Fn4245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cw, hu, hv, hw, hx, cx, cy, hy, hz, cz, cA int64
	var hA, b, bD, hB, bE, bF, cB, bG, cC, bH, cD, bI, cE, hC, hD, cF int32
	var hE, cG, hF, cH, as, hG, bJ, hH, bK, hI, aO, cI, bL, bM, cJ, bN int32
	var cK, bO, cL, hJ, cM, hK, cN, at, hL, cO, cP, hM, hN, hO, af, bP int32
	var cQ, c, aP, T, hP, hQ, hR, cR, cS, cT, aQ, bQ, hS, hT, hU, cU int32
	var cV, hV, hW, n, cW, cX, cY, cZ, c0, hX, hY, c1, f, c2, bR, c3 int32
	var c4, c5, bS, c6, bT, hZ, bU, U, h0, c7, bV, c8, bW, c9, h1, ag int32
	var y, z, da, h2, bX, h3, au, db, dc, h4, h5, h6, bY, av, w, dd int32
	var de, df, h7, h8, h9, ia, ah, dg, dh, di, dj, bZ, dk, dl, ib, b0 int32
	var ic, aw, dm, dn, id, ie, ig, do, A, ih, dp, ii, dq, ij, ik, i int32
	var aR, aS, dr, ds, il, dt, im, du, in, io, B, b1, b2, dv, ip, b3 int32
	var iq, ax, dw, dx, ir, is, it, b4, V, iu, dy, iv, dz, iw, ix, I int32
	var dA, dB, dC, iy, b5, iz, ay, dD, dE, iA, iB, iC, b6, W, iD, dF int32
	var iE, dG, iF, iG, ai, dH, dI, iH, iI, aj, az, dJ, dK, b7, b8, dL int32
	var dM, X, aT, aU, aV, dN, iJ, aW, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, j, dY, iK, dZ, iL, d0, iM, iN, k, b9, ca, d1, ak, d2 int32
	var iO, d3, d4, iP, aA, d5, d6, d7, d8, d9, ea, aX, eb, ec, iQ, ed int32
	var iR, ee, iS, iT, g, cb, ef, iU, iV, al, cc, eg, eh, ei, iW, iX int32
	var iY, iZ, i0, i1, i2, i3, ej, ek, i4, am, J, el, em, en, i5, eo int32
	var i6, ep, i7, i8, eq, er, es, et, d, eu, i9, cd, ja, aB, ev, ew int32
	var jb, jc, jd, ex, Y, x, ey, ez, eA, eB, je, jf, jg, jh, eC, eD int32
	var eE, eF, eG, eH, ji, ce, jj, aC, eI, eJ, jk, jl, jm, eK, C, jn int32
	var eL, jo, eM, jp, jq, e, aD, eN, eO, jr, eP, js, eQ, jt, ju, o int32
	var aE, eR, jv, cf, jw, aF, eS, eT, jx, jy, jz, eU, D, jA, eV, jB int32
	var eW, jC, jD, aY, eX, eY, eZ, e0, jE, cg, jF, aG, e1, e2, jG, jH int32
	var jI, e3, E, jJ, e4, jK, e5, jL, jM, aZ, e6, e7, jN, jO, aH, aI int32
	var e8, e9, ch, ci, fa, fb, K, a0, Z, a1, fc, jP, fd, fe, ff, fg int32
	var cj, fh, fi, ck, fj, fk, fl, fm, aa, fn, fo, fp, jQ, fq, jR, fr int32
	var jS, jT, l, fs, an, ft, jU, fu, fv, jV, aJ, fw, fx, fy, fz, a2 int32
	var fA, fB, fC, fD, jW, fE, jX, fF, jY, jZ, h, cl, fG, j0, j1, ao int32
	var cm, fH, fI, fJ, j2, j3, j4, j5, j6, j7, j8, j9, fK, fL, ka, ab int32
	var ap, fM, fN, fO, kb, fP, kc, fQ, kd, ke, fR, fS, fT, fU, cn, fV int32
	var fW, fX, fY, fZ, f0, f1, f2, a3, a4, f3, f4, f5, f6, F, G, H int32
	var f7, L, N, O, P, Q, f8, f9, ga, co, cp, aK, p, q, r, s int32
	var t, u, a5, gb, gc, gd, a6, a7, a8, a9, ba, bb, ge, gf, ac, ad int32
	var bc, bd, be, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, aL, bf, gr int32
	var gs, gt, bg, gu, gv, gw, gx, gy, gz, ae, kf, kg, kh, gA, gB, gC int32
	var bh, cq, ki, kj, kk, gD, gE, kl, km, v, gF, gG, gH, gI, kn, ko int32
	var bi, gJ, cr, gK, gL, gM, gN, gO, gP, aq, bj, bk, kp, kq, bl, gQ int32
	var gR, gS, gT, gU, gV, cs, bm, gW, bn, gX, gY, gZ, g0, g1, g2, aM int32
	var ar, bo, bp, g3, g4, bq, g5, g6, br, g7, g8, g9, kr, bs, ct, bt int32
	var cu, ha, R, S, hb, hc, bu, hd, he, bv, hf, hg, bw, hh, hi, bx int32
	var hj, hk, cv, by, ks, kt, ku, bz, hl, hm, bA, hn, ho, bB, hp, hq int32
	var bC, hr, hs, ht, aN int32
	var kv, kw float64
	_, _, _, _ = hL, hO, kq, ku
	cw = 0
	hA = m.G0
	b = hA - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cw
	bD = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hB
	hu = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hv
	if l3 == 0 {
		goto X
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bE < 0 {
		goto l
	}
	if bE == 0 {
		goto X
	}
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto Z
	case 2:
		goto aa
	case 3:
		goto ab
	case 4:
		goto a7
	default:
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = at + 31122
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at + 21592
	hL = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto a9
	}
	cO = at + 4913
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cO
	if l2 < 3 {
		goto bb
	}
	cP = 4
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cP
	hM = m.G15
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_Format(m, hN, at+102398, b)
	a = m.M
g:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bA == 0 {
		goto m
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hn {
		goto m
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = ho
	if ho != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
m:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bB == 0 {
		goto n
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hp {
		goto n
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hq
	if hq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
n:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bC == 0 {
		goto o
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hr {
		goto o
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hs
	if hs != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
o:
	ht = m.G1
	Fn4131(m, ht+30991, 499, ht+1148)
	a = m.M
	aN = 0
h:
	m.G0 = b + 128
	return aN
l:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bz == 0 {
		goto g
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hl {
		goto g
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hm
	if hm != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	by = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = by + 31122
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = by + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = by + 21592
	ks = m.G15
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	ku = m.Env.PyErr_Format(m, kt, by+102398, b+32)
	a = m.M
	goto l
d:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aP
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if T != 0 {
		goto bd
	}
	hP = m.G1
	hQ = m.G6
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	m.Env.PyErr_SetString(m, hR, hP+42410)
	a = m.M
	aM = aP
	ar = 0
	bo = 500
q:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bp == 0 {
		goto r
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < g3 {
		goto r
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = g4
	if g4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
r:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bq == 0 {
		goto s
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < g5 {
		goto s
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = g6
	if g6 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
s:
	br = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if br == 0 {
		goto t
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < g7 {
		goto t
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = g8
	if g8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
t:
	g9 = m.G1
	Fn4131(m, g9+30991, bo, g9+1148)
	a = m.M
	if ar != 0 {
		goto be
	}
	R = aM
	S = 0
i:
	if R == 0 {
		goto u
	}
	hb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hb {
		goto u
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hc
	if hc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
u:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bu == 0 {
		goto v
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hd {
		goto v
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = he
	if he != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
v:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bv == 0 {
		goto w
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hf {
		goto w
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hg
	if hg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
w:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bw == 0 {
		goto x
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hh {
		goto x
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hi
	if hi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
x:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bx == 0 {
		aN = S
		goto h
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hj {
		aN = S
		goto h
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hk
	if hk != 0 {
		aN = S
		goto h
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	aN = S
	goto h
X:
	switch l2 + -3 {
	case 0:
		bL = 0
		goto ac
	case 1:
		goto bf
	default:
		goto a8
	}
Y:
	hC = m.G1
	hD = Fn4171(m, l3, l1+l2<<2, b+64, b+96, l2, bE, hC+31122)
	a = m.M
	if hD < 0 {
		goto l
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cF != 0 {
		as = cF
		goto bg
	}
	hE = m.G5
	cG = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < cG {
		goto bh
	}
	hF = m.G5
	*(*int32)(unsafe.Add(a, uint32(hF))) = cG + 1
bh:
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cH
	as = cH
bg:
	if 2 < uint32(l2) {
		af = as
		goto d
	}
	hG = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if hG != 0 {
		goto bi
	}
	cv = l2
	goto p
Z:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	cE = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cE {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cE + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bI
	goto Y
aa:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cD {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cD + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bH
	goto Z
ab:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cC {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cC + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bG
	goto aa
a7:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cB {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cB + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bF
	goto ab
bi:
	bJ = l2 + 1
	if bJ == 3 {
		af = as
		goto d
	}
	hH = *(*int32)(unsafe.Add(a, uint32(b+96+bJ<<2)))
	if hH == 0 {
		cv = bJ
		goto p
	}
	bK = l2 + 2
	if bK == 3 {
		af = as
		goto d
	}
	hI = *(*int32)(unsafe.Add(a, uint32(b+96+bK<<2)))
	if hI == 0 {
		cv = bK
		goto p
	}
	af = as
	goto d
ac:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cJ {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cJ + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cK {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cK + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	cL = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cL {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cL + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bO
	if bL != 0 {
		af = bL
		goto d
	}
	hJ = m.G5
	cM = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < cM {
		goto bq
	}
	hK = m.G5
	*(*int32)(unsafe.Add(a, uint32(hK))) = cM + 1
bq:
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cN
	af = cN
	goto d
bf:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cI {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cI + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aO
	bL = aO
	goto ac
a9:
	cO = at + 5666
	goto ba
bb:
	cP = 3
	goto bc
ad:
	if 1073741823 < ct {
		R = bs
		S = bt
		goto i
	}
	ha = ct + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = ha
	if ha != 0 {
		R = bs
		S = bt
		goto i
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	R = bs
	S = bt
	goto i
bd:
	cR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cR {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cR + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cS = b + 68
	cT = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[103])))
	bQ = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[104])))
	if bQ != hS {
		goto bt
	}
	cU = 24
bu:
	cV = *(*int32)(unsafe.Add(a, uint32(aQ+cU)))
	if cV == 0 {
		goto ae
	}
	hV = m.T0[cV].(func(*base.Module, int32, int32, int32, int32) int32)(m, aQ, cS, -2147483646, 0)
	a = m.M
	n = hV
bv:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	cX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cX {
		goto af
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cY
	if cY != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
af:
	cZ = 500
	if n != 0 {
		goto bw
	}
	aM = cW
	ar = 0
	bo = cZ
	goto q
ae:
	hW = m.Env.PyObject_VectorcallDict(m, aQ, cS, int32(-2147483646), int32(0))
	a = m.M
	n = hW
	goto bv
bt:
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+85)))
	if hT&8 == 0 {
		goto ae
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bQ)+28))
	cU = hU
	goto bu
bw:
	c0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = c0 + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cQ
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	c1 = 0
	f = m.Env.PyObject_VectorcallMethod(m, hY, b+64, int32(-2147483644), c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	c2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c2 {
		goto y
	}
	bR = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bR
	if bR != 0 {
		c4 = bR
		goto by
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c3 {
		goto y
	}
	c4 = c3
by:
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c5
	if c5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bS
	if f == bS {
		aM = c1
		ar = bS
		bo = cZ
		goto q
	}
	c6 = b + 64 | 4
	bT = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, uint32(bT)+92))
	bU = hZ
bz:
	U = *(*int32)(unsafe.Add(a, uint32(bU)))
	if U == 0 {
		goto bA
	}
	h0 = m.G5
	if U != h0 {
		goto bB
	}
bA:
	c7 = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	if c7 != 0 {
		bU = c7
		goto bz
	}
	bV = 0
	ag = bV
	y = bV
	z = bV
bC:
	da = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[106])))
	bX = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[107])))
	h3 = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, h2, bX, h3)
	a = m.M
	if au == 0 {
		goto bD
	}
	db = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < db {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = db + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = au
	av = au
bF:
	w = Fn4211(m, bP, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = w
	dd = 502
	if w == 0 {
		cp = dd
		goto z
	}
	de = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < de {
		goto ag
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = df
	if df != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	h7 = m.G23
	if w == h7 {
		goto ah
	}
	h8 = m.G24
	if w == h8 {
		goto ah
	}
	h9 = m.G5
	if w != h9 {
		goto bG
	}
ah:
	ia = m.G23
	dh = base.B2i32(w == ia)
bH:
	di = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < di {
		goto ai
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dj
	if dj != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ai:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bZ
	if dh == bZ {
		d = bZ
		goto j
	}
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dk
	dl = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[106])))
	b0 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[108])))
	ic = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, ib, b0, ic)
	a = m.M
	if aw == dk {
		goto bI
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dm {
		A = aw
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dm + 1
	A = aw
aj:
	ih = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[109])))
	ii = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(ii)+72))
	if dq == 0 {
		goto bJ
	}
	ij = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, A, dp)
	a = m.M
	i = ij
bK:
	aR = 503
	if i != 0 {
		goto bL
	}
	aS = 0
	p = aS
	q = A
	r = aS
	s = aR
	t = aS
	u = aS
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a5 == 0 {
		goto A
	}
	gb = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gb {
		goto A
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gc
	if gc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
A:
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gd
	if r == gd {
		ac = p
		ad = q
		bc = s
		bd = t
		be = u
		goto B
	}
	a6 = p
	a7 = q
	a8 = r
	a9 = s
	ba = t
	bb = u
bM:
	ge = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ge {
		ac = a6
		ad = a7
		bc = a9
		bd = ba
		be = bb
		goto B
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gf
	if gf != 0 {
		ac = a6
		ad = a7
		bc = a9
		bd = ba
		be = bb
		goto B
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	ac = a6
	ad = a7
	bc = a9
	bd = ba
	be = bb
B:
	if ac == 0 {
		goto C
	}
	gg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gg {
		goto C
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gh
	if gh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
C:
	if ad == 0 {
		goto D
	}
	gi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gi {
		goto D
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gj
	if gj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
D:
	gp = be
	gq = bc
	aL = bd
bN:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bf == 0 {
		goto E
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gr {
		goto E
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gs
	if gs != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
E:
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gt
	bg = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bg == gt {
		goto F
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gu {
		goto F
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gv
	if gv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
F:
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gw
	if aL == gw {
		goto G
	}
	gx = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gx {
		goto G
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gy
	if gy != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
G:
	gz = m.G1
	Fn4131(m, gz+30991, gq, gz+1148)
	a = m.M
	Fn4174(m, bT, b+116, b+120, b+124)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ae != 0 {
		goto bO
	}
	kf = m.G1
	kg = m.G6
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	m.Env.PyErr_SetString(m, kh, kf+42410)
	a = m.M
	bm = 513
H:
	gW = *(*int32)(unsafe.Add(a, uint32(bT)+92))
	bn = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = ag
	if bn == 0 {
		goto I
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gX {
		goto I
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gY
	if gY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
I:
	if y == 0 {
		goto J
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gZ {
		goto J
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = g0
	if g0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	if z == 0 {
		goto K
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < g1 {
		goto K
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = g2
	if g2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	aM = gp
	ar = f
	bo = bm
	goto q
bB:
	c8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c8 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = c8 + 1
bP:
	bW = *(*int32)(unsafe.Add(a, uint32(U)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < c9 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = c9 + 1
bQ:
	h1 = m.Env.PyException_GetTraceback(m, U)
	a = m.M
	ag = U
	y = bW
	z = h1
	goto bC
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	gp = gl
	gq = gm
	aL = gn
	goto bN
al:
	gk = 0
	gl = gk
	gm = 502
	gn = gk
	goto ak
bD:
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		goto bR
	}
	h4 = m.G17
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = m.Env.PyErr_GivenExceptionMatches(m, dc, h5)
	a = m.M
	if h6 == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	bY = Fn4137(m, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bY
	if bY == 0 {
		goto al
	}
	av = bY
	goto bF
z:
	aK = 0
	p = aK
	q = aK
	r = aK
	s = cp
	t = aK
	u = aK
	goto a
bG:
	ah = 0
	dg = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if dg < ah {
		p = ah
		q = ah
		r = ah
		s = dd
		t = ah
		u = ah
		goto a
	}
	dh = dg
	goto bH
am:
	cp = 503
	goto z
an:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = co
	p = co
	q = B
	r = f9
	s = ga
	t = i
	u = co
	goto a
ao:
	f8 = 0
	p = b1
	q = B
	r = f8
	s = aR
	t = i
	u = f8
	goto a
ap:
	p = b1
	q = B
	r = I
	s = 504
	t = i
	u = 0
	goto a
c:
	p = L
	q = 0
	r = N
	s = O
	t = P
	u = Q
	goto a
b:
	f7 = 0
	L = f7
	N = F
	O = G
	P = f7
	Q = H
	goto c
j:
	eu = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[106])))
	cd = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[110])))
	ja = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, i9, cd, ja)
	a = m.M
	if aB == 0 {
		goto bS
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ev {
		Y = aB
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ev + 1
	Y = aB
aq:
	x = Fn4211(m, bP, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	ey = 507
	if x != 0 {
		goto bT
	}
	ez = 0
	L = Y
	N = ez
	O = ey
	P = ez
	Q = d
	goto c
bI:
	dn = m.Env.PyErr_Occurred(m)
	a = m.M
	if dn == 0 {
		goto bU
	}
	id = m.G17
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = m.Env.PyErr_GivenExceptionMatches(m, dn, ie)
	a = m.M
	if ig == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	do = Fn4137(m, b0)
	a = m.M
	if do == 0 {
		goto am
	}
	A = do
	goto aj
bJ:
	ik = m.Env.PyObject_GetAttr(m, A, dp)
	a = m.M
	i = ik
	goto bK
bL:
	dr = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dr {
		goto ar
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ds
	if ds != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ar:
	il = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[111])))
	im = *(*int32)(unsafe.Add(a, uint32(f)+4))
	du = *(*int32)(unsafe.Add(a, uint32(im)+72))
	if du == 0 {
		goto bV
	}
	in = m.T0[du].(func(*base.Module, int32, int32) int32)(m, f, dt)
	a = m.M
	B = in
bW:
	b1 = 0
	if B != 0 {
		goto bX
	}
	b2 = 0
	p = b1
	q = b2
	r = b2
	s = aR
	t = i
	u = b2
	goto a
bV:
	io = m.Env.PyObject_GetAttr(m, f, dt)
	a = m.M
	B = io
	goto bW
bX:
	dv = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[106])))
	b3 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[108])))
	iq = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, ip, b3, iq)
	a = m.M
	if ax == 0 {
		goto bY
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dw {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dw + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ax
	V = ax
b0:
	iu = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[112])))
	iv = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(iv)+72))
	if dz == 0 {
		goto b1
	}
	iw = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, V, dy)
	a = m.M
	I = iw
b2:
	if I == 0 {
		goto ao
	}
	dA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dA {
		goto as
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dB
	if dB != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
as:
	dC = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[106])))
	b5 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[108])))
	iz = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, iy, b5, iz)
	a = m.M
	if ay == 0 {
		goto b3
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dD {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dD + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ay
	W = ay
b5:
	iD = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[113])))
	iE = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(iE)+72))
	if dG == 0 {
		goto b6
	}
	iF = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, W, dF)
	a = m.M
	ai = iF
b7:
	if ai == 0 {
		goto ap
	}
	dH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dH {
		goto at
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dI
	if dI != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	iH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	iI = m.G28
	if iH == iI {
		goto b8
	}
	X = i
	aT = 0
	aU = c6
	aV = -2147483645
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	dN = 0
	iJ = Fn4124(m, X, aU, aV, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = iJ
	aW = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aW == dN {
		goto M
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dO {
		goto M
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dP
	if dP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dQ {
		goto au
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dR
	if dR != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
au:
	dS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dS {
		goto av
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dT
	if dT != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
av:
	dU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dU {
		goto aw
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dV
	if dV != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aw:
	dW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dW {
		goto ax
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dX
	if dX != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ax:
	j = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if j == 0 {
		cp = aR
		goto z
	}
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dY
	iK = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[114])))
	iL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(iL)+72))
	if d0 == dY {
		goto b9
	}
	iM = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, c, dZ)
	a = m.M
	k = iM
ca:
	b9 = 505
	ca = 0
	if k == ca {
		F = ca
		G = b9
		H = j
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d1 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = d1 + 1
cb:
	ak = m.Env.PyList_New(m, int32(1))
	a = m.M
	if ak != 0 {
		goto cc
	}
	L = k
	N = ca
	O = b9
	P = k
	Q = j
	goto c
bY:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto ay
	}
	ir = m.G17
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = m.Env.PyErr_GivenExceptionMatches(m, dx, is)
	a = m.M
	if it != 0 {
		goto cd
	}
	f9 = 0
	ga = 503
	goto an
ay:
	b4 = Fn4137(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b4
	if b4 == 0 {
		goto ao
	}
	V = b4
	goto b0
cd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
b1:
	ix = m.Env.PyObject_GetAttr(m, V, dy)
	a = m.M
	I = ix
	goto b2
b3:
	dE = m.Env.PyErr_Occurred(m)
	a = m.M
	if dE == 0 {
		goto az
	}
	iA = m.G17
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_GivenExceptionMatches(m, dE, iB)
	a = m.M
	if iC != 0 {
		goto ce
	}
	f9 = I
	ga = 504
	goto an
az:
	b6 = Fn4137(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b6
	if b6 == 0 {
		goto ap
	}
	W = b6
	goto b5
ce:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
b6:
	iG = m.Env.PyObject_GetAttr(m, W, dF)
	a = m.M
	ai = iG
	goto b7
b8:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aj
	az = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dJ {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dJ + 1
cf:
	dK = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dK {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = dK + 1
cg:
	b7 = 4
	b8 = b + 64
	dL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dL {
		X = az
		aT = aj
		aU = b8
		aV = b7
		goto L
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dM
	if dM != 0 {
		X = az
		aT = aj
		aU = b8
		aV = b7
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	X = az
	aT = aj
	aU = b8
	aV = b7
	goto L
b9:
	iN = m.Env.PyObject_GetAttr(m, c, dZ)
	a = m.M
	k = iN
	goto ca
cc:
	d2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d2 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = d2 + 1
ch:
	iO = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	*(*int32)(unsafe.Add(a, uint32(iO))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d4
	iP = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aA = m.Env.PyObject_VectorcallMethod(m, iP, b+64, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aA
	d5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d5 {
		goto aA
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d6
	if d6 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aA:
	d7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < d7 {
		goto aB
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = d8
	if d8 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aB:
	d9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d9 {
		goto aC
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ea
	if ea != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aC:
	aX = 0
	if aA == aX {
		F = aX
		G = b9
		H = j
		goto b
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eb {
		goto aD
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ec
	if ec != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aD:
	iQ = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[117])))
	iR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(iR)+72))
	if ee == 0 {
		goto ci
	}
	iS = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, c, ed)
	a = m.M
	g = iS
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	cb = 506
	if g == 0 {
		F = aX
		G = cb
		H = j
		goto b
	}
	ef = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iU = m.G25
	iV = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[118])))
	if ef != iU {
		goto ck
	}
	cc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cc&1 == 0 {
		goto cl
	}
	eg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eg {
		J = al
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = eg + 1
	J = al
aE:
	el = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < el {
		goto aF
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = em
	if em != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aF:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = en
	i5 = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[117])))
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(i6)+76))
	if ep == en {
		goto cm
	}
	i7 = m.T0[ep].(func(*base.Module, int32, int32, int32) int32)(m, c, eo, J)
	a = m.M
	eq = i7
cn:
	er = 0
	if er <= eq {
		goto co
	}
	L = J
	N = er
	O = cb
	P = 0
	Q = j
	goto c
ci:
	iT = m.Env.PyObject_GetAttr(m, c, ed)
	a = m.M
	g = iT
	goto cj
e:
	if am == 0 {
		F = aX
		G = cb
		H = j
		goto b
	}
	J = am
	goto aE
cp:
	ej = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if eh != 0 {
		goto cq
	}
	ek = ej
cr:
	i4 = m.Env.PyLong_FromLong(m, ek+1)
	a = m.M
	am = i4
	goto e
ck:
	i1 = m.G22
	if ef != i1 {
		goto cs
	}
	kv = *(*float64)(unsafe.Add(a, uint32(g)+8))
	i2 = m.Env.PyFloat_FromDouble(m, base.F64_add(kv, float64(1)))
	a = m.M
	am = i2
	goto e
cl:
	eh = cc & 2
	ei = int32(uint32(cc) >> 3)
	if ei == 1 {
		goto cp
	}
	if ei != 2 {
		goto ct
	}
	hw = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	hx = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	cx = hw<<30 | hx
	if eh != 0 {
		goto cu
	}
	cy = cx
cv:
	iW = m.Env.PyLong_FromLongLong(m, cy+1)
	a = m.M
	am = iW
	goto e
ct:
	iX = m.G25
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+48))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.T0[iZ].(func(*base.Module, int32, int32) int32)(m, g, al)
	a = m.M
	am = i0
	goto e
cu:
	cy = 0 - cx
	goto cv
cs:
	i3 = m.Env.PyNumber_InPlaceAdd(m, g, al)
	a = m.M
	am = i3
	goto e
cq:
	ek = 0 - ej
	goto cr
cm:
	i8 = m.Env.PyObject_SetAttr(m, c, eo, J)
	a = m.M
	eq = i8
	goto cn
co:
	es = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < es {
		d = j
		goto j
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = et
	if et != 0 {
		d = j
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	d = j
	goto j
aG:
	F = 0
	G = 507
	H = d
	goto b
bS:
	ew = m.Env.PyErr_Occurred(m)
	a = m.M
	if ew == 0 {
		goto cw
	}
	jb = m.G17
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = m.Env.PyErr_GivenExceptionMatches(m, ew, jc)
	a = m.M
	if jd == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cw:
	ex = Fn4137(m, cd)
	a = m.M
	if ex == 0 {
		goto aG
	}
	Y = ex
	goto aq
bT:
	eA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eA {
		goto aH
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eB
	if eB != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aH:
	je = m.G23
	if x == je {
		goto aI
	}
	jf = m.G24
	if x == jf {
		goto aI
	}
	jg = m.G5
	if x != jg {
		goto cx
	}
aI:
	jh = m.G23
	eE = base.B2i32(x == jh)
cy:
	eF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eF {
		goto aJ
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eG
	if eG != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if eE != 0 {
		goto cz
	}
	cn = d
cA:
	if y == 0 {
		goto N
	}
	fV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fV {
		goto N
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fW
	if fW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
N:
	if ag == 0 {
		goto O
	}
	fX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fX {
		goto O
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fY
	if fY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
O:
	if z == 0 {
		goto P
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fZ {
		goto P
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = f0
	if f0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
P:
	f1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if f1 <= 1073741823 {
		goto cB
	}
	R = cn
	S = f
	goto i
cx:
	eC = 0
	eD = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if eD < eC {
		F = eC
		G = ey
		H = d
		goto b
	}
	eE = eD
	goto cy
aK:
	F = 0
	G = 508
	H = d
	goto b
aL:
	L = aE
	N = o
	O = 509
	P = e
	Q = d
	goto c
aM:
	f6 = 0
	p = f3
	q = f6
	r = f4
	s = f5
	t = f6
	u = aa
	goto a
k:
	f3 = 0
	f4 = a3
	f5 = a4
	goto aM
cz:
	eH = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[106])))
	ce = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[108])))
	jj = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, ji, ce, jj)
	a = m.M
	if aC == 0 {
		goto cC
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eI {
		C = aC
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = eI + 1
	C = aC
aN:
	jn = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[109])))
	jo = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(jo)+72))
	if eM == 0 {
		goto cD
	}
	jp = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, C, eL)
	a = m.M
	e = jp
cE:
	aD = 508
	if e == 0 {
		F = C
		G = aD
		H = d
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eN {
		goto aO
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eO
	if eO != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aO:
	jr = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[111])))
	js = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(js)+72))
	if eQ == 0 {
		goto cF
	}
	jt = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, f, eP)
	a = m.M
	o = jt
cG:
	aE = 0
	if o != 0 {
		goto cH
	}
	L = aE
	N = 0
	O = aD
	P = e
	Q = d
	goto c
cC:
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ == 0 {
		goto cI
	}
	jk = m.G17
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = m.Env.PyErr_GivenExceptionMatches(m, eJ, jl)
	a = m.M
	if jm == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cI:
	eK = Fn4137(m, ce)
	a = m.M
	if eK == 0 {
		goto aK
	}
	C = eK
	goto aN
cD:
	jq = m.Env.PyObject_GetAttr(m, C, eL)
	a = m.M
	e = jq
	goto cE
cF:
	ju = m.Env.PyObject_GetAttr(m, f, eP)
	a = m.M
	o = ju
	goto cG
cH:
	eR = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[106])))
	cf = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[108])))
	jw = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, jv, cf, jw)
	a = m.M
	if aF == 0 {
		goto cJ
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eS {
		D = aF
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = eS + 1
	D = aF
aP:
	jA = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[119])))
	jB = *(*int32)(unsafe.Add(a, uint32(D)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(jB)+72))
	if eW == 0 {
		goto cK
	}
	jC = m.T0[eW].(func(*base.Module, int32, int32) int32)(m, D, eV)
	a = m.M
	aY = jC
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aY
	if aY != 0 {
		goto cM
	}
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eX
	a6 = eX
	a7 = D
	a8 = o
	a9 = 508
	ba = e
	bb = d
	goto bM
cJ:
	eT = m.Env.PyErr_Occurred(m)
	a = m.M
	if eT == 0 {
		goto cN
	}
	jx = m.G17
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = m.Env.PyErr_GivenExceptionMatches(m, eT, jy)
	a = m.M
	if jz == 0 {
		L = aE
		N = o
		O = aD
		P = e
		Q = d
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cN:
	eU = Fn4137(m, cf)
	a = m.M
	if eU == 0 {
		L = aE
		N = o
		O = aD
		P = e
		Q = d
		goto c
	}
	D = eU
	goto aP
cK:
	jD = m.Env.PyObject_GetAttr(m, D, eV)
	a = m.M
	aY = jD
	goto cL
cM:
	eY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eY {
		goto aQ
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eZ
	if eZ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aQ:
	e0 = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[106])))
	cg = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[108])))
	jF = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, jE, cg, jF)
	a = m.M
	if aG == 0 {
		goto cO
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < e1 {
		E = aG
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = e1 + 1
	E = aG
aR:
	jJ = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[113])))
	jK = *(*int32)(unsafe.Add(a, uint32(E)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(jK)+72))
	if e5 == 0 {
		goto cP
	}
	jL = m.T0[e5].(func(*base.Module, int32, int32) int32)(m, E, e4)
	a = m.M
	aZ = jL
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aZ
	if aZ != 0 {
		goto cR
	}
	p = aE
	q = E
	r = o
	s = 509
	t = e
	u = d
	goto a
cO:
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 == 0 {
		goto cS
	}
	jG = m.G17
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = m.Env.PyErr_GivenExceptionMatches(m, e2, jH)
	a = m.M
	if jI == 0 {
		goto aL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cS:
	e3 = Fn4137(m, cg)
	a = m.M
	if e3 == 0 {
		goto aL
	}
	E = e3
	goto aR
cP:
	jM = m.Env.PyObject_GetAttr(m, E, e4)
	a = m.M
	aZ = jM
	goto cQ
cR:
	e6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < e6 {
		goto aS
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = e7
	if e7 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aS:
	jN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jO = m.G28
	if jN == jO {
		goto cT
	}
	K = 0
	a0 = -2147483645
	Z = e
	a1 = c6
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	fc = 0
	jP = Fn4124(m, Z, a1, a0, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = jP
	if K == fc {
		goto R
	}
	fd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fd {
		goto R
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fe
	if fe != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
R:
	ff = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ff {
		goto aT
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fg
	if fg != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aT:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fh = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < fh {
		goto aU
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = fi
	if fi != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ck = *(*int32)(unsafe.Add(a, uint32(b)+116))
	fj = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < fj {
		goto aV
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = fk
	if fk != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	fl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fl {
		goto aW
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fm
	if fm != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aW:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aa != 0 {
		goto cU
	}
	F = 0
	G = aD
	H = d
	goto b
cT:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	e8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e8 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = e8 + 1
cV:
	e9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e9 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = e9 + 1
cW:
	ch = 4
	ci = b + 64
	fa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fa {
		K = aI
		a0 = ch
		Z = aH
		a1 = ci
		goto Q
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fb
	if fb != 0 {
		K = aI
		a0 = ch
		Z = aH
		a1 = ci
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	K = aI
	a0 = ch
	Z = aH
	a1 = ci
	goto Q
cU:
	if d == 0 {
		goto S
	}
	fn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fn {
		goto S
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fo
	if fo != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fp
	jQ = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[114])))
	jR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(jR)+72))
	if fr == fp {
		goto cX
	}
	jS = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, c, fq)
	a = m.M
	l = jS
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	if l != 0 {
		goto cZ
	}
	a3 = 0
	a4 = 510
	goto k
cX:
	jT = m.Env.PyObject_GetAttr(m, c, fq)
	a = m.M
	l = jT
	goto cY
cZ:
	fs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fs {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fs + 1
c0:
	an = m.Env.PyList_New(m, int32(1))
	a = m.M
	if an == 0 {
		gl = aa
		gm = 510
		gn = l
		goto ak
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ft {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ft + 1
c1:
	jU = *(*int32)(unsafe.Add(a, uint32(an)+12))
	*(*int32)(unsafe.Add(a, uint32(jU))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fv
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fv
	jV = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	aJ = m.Env.PyObject_VectorcallMethod(m, jV, b+64, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aJ
	fw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fw {
		goto aX
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fx
	if fx != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aX:
	fy = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fy {
		goto aY
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fz
	if fz != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aY:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a2
	fA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fA {
		goto aZ
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fB
	if fB != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if aJ == 0 {
		a3 = a2
		a4 = 510
		goto k
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fC {
		goto a0
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fD
	if fD != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
a0:
	jW = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[117])))
	jX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(jX)+72))
	if fF == 0 {
		goto c2
	}
	jY = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, c, fE)
	a = m.M
	h = jY
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	cl = 511
	if h == 0 {
		a3 = a2
		a4 = cl
		goto k
	}
	fG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j0 = m.G25
	j1 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[118])))
	if fG != j0 {
		goto c4
	}
	cm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cm&1 == 0 {
		goto c5
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fH {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = fH + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ao
	ap = ao
c7:
	fM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fM {
		goto a1
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fN
	if fN != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a1:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fO
	kb = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[117])))
	kc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(kc)+76))
	if fQ == fO {
		goto c8
	}
	kd = m.T0[fQ].(func(*base.Module, int32, int32, int32) int32)(m, c, fP, ap)
	a = m.M
	fR = kd
c9:
	fS = 0
	if fS <= fR {
		goto da
	}
	f3 = fS
	f4 = 0
	f5 = cl
	goto aM
c2:
	jZ = m.Env.PyObject_GetAttr(m, c, fE)
	a = m.M
	h = jZ
	goto c3
f:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ab
	if ab == 0 {
		a3 = a2
		a4 = cl
		goto k
	}
	ap = ab
	goto c7
db:
	fK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if fI != 0 {
		goto dc
	}
	fL = fK
dd:
	ka = m.Env.PyLong_FromLong(m, fL+1)
	a = m.M
	ab = ka
	goto f
c4:
	j7 = m.G22
	if fG != j7 {
		goto de
	}
	kw = *(*float64)(unsafe.Add(a, uint32(h)+8))
	j8 = m.Env.PyFloat_FromDouble(m, base.F64_add(kw, float64(1)))
	a = m.M
	ab = j8
	goto f
c5:
	fI = cm & 2
	fJ = int32(uint32(cm) >> 3)
	if fJ == 1 {
		goto db
	}
	if fJ != 2 {
		goto df
	}
	hy = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	hz = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	cz = hy<<30 | hz
	if fI != 0 {
		goto dg
	}
	cA = cz
dh:
	j2 = m.Env.PyLong_FromLongLong(m, cA+1)
	a = m.M
	ab = j2
	goto f
df:
	j3 = m.G25
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+48))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = m.T0[j5].(func(*base.Module, int32, int32) int32)(m, h, ao)
	a = m.M
	ab = j6
	goto f
dg:
	cA = 0 - cz
	goto dh
de:
	j9 = m.Env.PyNumber_InPlaceAdd(m, h, ao)
	a = m.M
	ab = j9
	goto f
dc:
	fL = 0 - fK
	goto dd
c8:
	ke = m.Env.PyObject_SetAttr(m, c, fP, ap)
	a = m.M
	fR = ke
	goto c9
da:
	fT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fT {
		goto a2
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fU
	if fU != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	cn = aa
	goto cA
cB:
	f2 = f1 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = f2
	bs = cn
	ct = f2
	bt = f
	cu = f
	goto ad
bO:
	gA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gA {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = gA + 1
di:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	gB = b + 68
	gC = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[103])))
	cq = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	ki = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[104])))
	if cq != ki {
		goto dj
	}
	gD = 24
dk:
	gE = *(*int32)(unsafe.Add(a, uint32(bh+gD)))
	if gE == 0 {
		goto a3
	}
	kl = m.T0[gE].(func(*base.Module, int32, int32, int32, int32) int32)(m, bh, gB, -2147483646, 0)
	a = m.M
	v = kl
dl:
	gF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gF {
		goto a4
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gG
	if gG != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a4:
	gH = 513
	if v == 0 {
		bm = gH
		goto H
	}
	gI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gI {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = gI + 1
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cQ
	kn = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	bi = m.Env.PyObject_VectorcallMethod(m, ko, b+64, int32(-2147483646), int32(0))
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gJ {
		goto T
	}
	cr = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cr
	if cr != 0 {
		gL = cr
		goto dn
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gK {
		goto T
	}
	gL = gK
dn:
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gM
	if gM != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
T:
	if bi == 0 {
		bm = gH
		goto H
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gN {
		goto a5
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gO
	if gO != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
a5:
	gP = m.Env.PyThreadState_Get(m)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bk == 0 {
		goto a6
	}
	kp = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	if kp == aq {
		goto a6
	}
	kq = m.Env.PyException_SetTraceback(m, bk, aq)
	a = m.M
a6:
	bl = *(*int32)(unsafe.Add(a, uint32(gP)+88))
	*(*int32)(unsafe.Add(a, uint32(gP)+88)) = bk
	if bl == 0 {
		goto U
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gQ {
		goto U
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gR
	if gR != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
U:
	if bj == 0 {
		goto V
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gS {
		goto V
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gT
	if gT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
V:
	if aq == 0 {
		goto W
	}
	gU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gU {
		goto W
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gV
	if gV != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
W:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cs
	bm = 514
	goto H
a3:
	km = m.Env.PyObject_VectorcallDict(m, bh, gB, int32(-2147483646), int32(0))
	a = m.M
	v = km
	goto dl
dj:
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+85)))
	if kj&8 == 0 {
		goto a3
	}
	kk = *(*int32)(unsafe.Add(a, uint32(cq)+28))
	gD = kk
	goto dk
be:
	kr = *(*int32)(unsafe.Add(a, uint32(ar)))
	bs = aM
	ct = kr
	bt = 0
	cu = ar
	goto ad
}
func Fn4630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bn, eu, b, Z, bo, aJ, aK, bp, aL, bq, aM, br, aN, bs, aO, bt int32
	var aP, bu, aQ, bv, ev, bw, ew, ex, ey, bx, ez, eA, eB, eC, by, eD int32
	var eE, bz, aa, bA, ab, bB, eF, bC, eG, bD, ac, bE, eH, bF, eI, bG int32
	var ad, eJ, aR, eK, aS, bH, aT, bI, aU, bJ, aV, bK, aW, bL, aX, bM int32
	var aY, bN, eL, eM, bO, eN, eO, eP, eQ, bP, eR, eS, bQ, ae, bR, aZ int32
	var bS, eT, bT, eU, bU, a0, bV, eV, bW, eW, bX, K, eX, bY, bZ, eY int32
	var eZ, e0, L, N, O, e1, e2, b0, a1, a2, b1, e3, a3, e4, P, b2 int32
	var b3, e5, e6, e7, b4, a4, s, e8, b5, e9, b6, fa, fb, k, b7, b8 int32
	var fc, fd, af, a5, b9, ca, cb, cc, cd, ce, cf, Q, fe, ff, cg, fg int32
	var ag, ch, ci, cj, ck, cl, ah, cm, cn, co, cp, fh, a6, fi, R, cq int32
	var cr, fj, fk, fl, cs, a7, t, fm, ct, fn, cu, fo, fp, f, l, cv int32
	var cw, fq, fr, ai, a8, cx, cy, cz, cA, E, cB, cC, S, cD, n, cE int32
	var cF, cG, cH, p, fs, cI, cJ, u, ft, cK, cL, cM, c, fu, cN, cO int32
	var v, cP, cQ, cR, aj, fv, w, cS, fw, ak, a9, cT, cU, cV, cW, T int32
	var F, cX, cY, ba, g, cZ, c0, c1, c2, c3, c4, c5, al, fx, bb, x int32
	var fy, c6, bc, c7, bd, c8, fz, y, z, A, q, c9, be, bf, bg, U int32
	var o, da, db, dc, dd, fA, fB, fC, fD, de, df, dg, dh, di, dj, dk int32
	var fE, dl, fF, dm, fG, fH, bh, dn, do, fI, bi, fJ, fK, dp, fL, fM int32
	var fN, fO, G, dq, dr, ds, dt, fP, fQ, du, dv, dw, dx, fR, bj, fS int32
	var V, dy, dz, fT, fU, fV, bk, fW, fX, r, dA, fY, fZ, f0, f1, f2 int32
	var am, an, dB, dC, dD, dE, H, W, dF, dG, f3, B, dH, dI, dJ, dK int32
	var dL, dM, dN, dO, f4, d, e, h, i, j, ao, dP, dQ, I, J, X int32
	var ap, dR, dS, aq, dT, dU, dV, bl, ar, as, at, dW, dX, C, D, dY int32
	var dZ, au, d0, d1, av, d2, d3, aw, d4, d5, ax, d6, d7, ay, d8, d9 int32
	var az, ea, eb, aA, ec, ed, ee, aB, f5, f6, f7, aC, ef, eg, aD, eh int32
	var ei, aE, ej, ek, aF, el, em, aG, en, eo, aH, ep, eq, aI, er, es int32
	var et, Y int32
	var bm, f8, f9, ga, gb int64
	_, _, _, _ = eX, e0, f0, f7
	bn = 0
	eu = m.G0
	b = eu - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bn
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bm
	Z = m.G1
	f8 = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gb
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == bn {
		goto I
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aJ < 0 {
		goto h
	}
	if aJ == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	case 4:
		goto N
	case 5:
		goto O
	case 6:
		goto P
	case 7:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 60858
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 21592
	eX = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ax
	}
	bY = K + 4913
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bY
	if l2 < 2 {
		goto az
	}
	bZ = 7
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bZ
	eY = m.G15
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_Format(m, eZ, K+102398, b)
	a = m.M
d:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aD == 0 {
		goto i
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eh {
		goto i
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ei
	if ei != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
i:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aE == 0 {
		goto j
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ej {
		goto j
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ek
	if ek != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
j:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aF == 0 {
		goto k
	}
	el = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < el {
		goto k
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = em
	if em != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
k:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aG == 0 {
		goto l
	}
	en = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < en {
		goto l
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eo
	if eo != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
l:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aH == 0 {
		goto m
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ep {
		goto m
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eq
	if eq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
m:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aI == 0 {
		goto n
	}
	er = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < er {
		goto n
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = es
	if es != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
n:
	et = m.G1
	Fn4423(m, et+60851, 611, et+2220)
	a = m.M
	Y = 0
e:
	m.G0 = b + 160
	return Y
h:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aC == 0 {
		goto d
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ef {
		goto d
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eg
	if eg != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	goto d
Q:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB + 60858
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB + 21592
	f5 = m.G15
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = m.Env.PyErr_Format(m, f6, aB+102398, b+48)
	a = m.M
	goto h
c:
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a2
	b1 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[125])))
	a3 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[126])))
	e4 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, e3, a3, e4)
	a = m.M
	if P == a2 {
		goto aB
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b2 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = b2 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = P
	s = P
aD:
	e8 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[127])))
	e9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(e9)+72))
	if b6 == 0 {
		goto aE
	}
	fa = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, s, b5)
	a = m.M
	k = fa
aF:
	if k == 0 {
		goto R
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b7 {
		goto S
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b8
	if b8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	fc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fd = m.G28
	if fc == fd {
		goto aG
	}
	cd = 0
	ce = b + 112 | 4
	cf = -2147483645
	Q = k
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ff
	cg = 0
	fg = Fn4448(m, Q, ce, cf, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fg
	ag = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ag == cg {
		goto o
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ch {
		goto o
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ci
	if ci != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
o:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ck {
		goto T
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cl
	if cl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
T:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ah != 0 {
		goto aI
	}
	I = cj
	J = 0
	X = 651
f:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ap == 0 {
		goto p
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dR {
		goto p
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dS
	if dS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
p:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aq == 0 {
		goto q
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dT {
		goto q
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dU
	if dU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
q:
	dV = m.G1
	Fn4423(m, dV+60851, X, dV+2220)
	a = m.M
	bl = 0
	if I == bl {
		C = bl
		D = J
		goto r
	}
	ar = bl
	as = I
	at = J
aJ:
	dW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dW {
		C = ar
		D = at
		goto r
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dX
	if dX != 0 {
		C = ar
		D = at
		goto r
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	C = ar
	D = at
r:
	if D == 0 {
		goto s
	}
	dY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dY {
		goto s
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dZ
	if dZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	au = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if au == 0 {
		goto t
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d0 {
		goto t
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d1
	if d1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
t:
	av = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if av == 0 {
		goto u
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d2 {
		goto u
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = d3
	if d3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
u:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aw == 0 {
		goto v
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d4 {
		goto v
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d5
	if d5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
v:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ax == 0 {
		goto w
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d6 {
		goto w
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = d7
	if d7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
w:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ay == 0 {
		goto x
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d8 {
		goto x
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = d9
	if d9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
x:
	az = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if az == 0 {
		goto y
	}
	ea = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ea {
		goto y
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eb
	if eb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
y:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aA == 0 {
		Y = C
		goto e
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ec {
		Y = C
		goto e
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ed
	if ed != 0 {
		Y = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	Y = C
	goto e
I:
	switch l2 + -2 {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto X
	case 4:
		goto Y
	case 5:
		goto aK
	default:
		goto aw
	}
J:
	ev = m.G1
	bw = 0
	ew = Fn4566(m, l3, l1+l2<<2, b+112, b+80, l2, aJ, ev+60858, bw)
	a = m.M
	if ew < bw {
		goto h
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ex != 0 {
		goto aL
	}
	ey = m.G24
	bx = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < bx {
		goto aM
	}
	ez = m.G24
	*(*int32)(unsafe.Add(a, uint32(ez))) = bx + 1
aM:
	eA = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eA
aL:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if eB != 0 {
		goto aN
	}
	eC = m.G5
	by = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < by {
		goto aO
	}
	eD = m.G5
	*(*int32)(unsafe.Add(a, uint32(eD))) = by + 1
aO:
	eE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eE
aN:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bz != 0 {
		ab = bz
		goto aP
	}
	aa = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bA {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bA + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	ab = aa
aP:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bB != 0 {
		ac = bB
		goto aR
	}
	eF = m.G24
	bC = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < bC {
		goto aS
	}
	eG = m.G24
	*(*int32)(unsafe.Add(a, uint32(eG))) = bC + 1
aS:
	bD = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bD
	ac = bD
aR:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bE != 0 {
		ad = bE
		goto aT
	}
	eH = m.G24
	bF = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < bF {
		goto aU
	}
	eI = m.G24
	*(*int32)(unsafe.Add(a, uint32(eI))) = bF + 1
aU:
	bG = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bG
	ad = bG
aT:
	if 1 < uint32(l2) {
		L = ab
		N = ac
		O = ad
		goto c
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if eJ == 0 {
		ee = l2
		goto Q
	}
	aR = l2 + 1
	if aR == 2 {
		L = ab
		N = ac
		O = ad
		goto c
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b+80+aR<<2)))
	if eK == 0 {
		ee = aR
		goto Q
	}
	L = ab
	N = ac
	O = ad
	goto c
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bv {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bv + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aQ
	goto J
L:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bu {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bu + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	goto K
M:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bt {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bt + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	goto L
N:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bs {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bs + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	goto M
O:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	br = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < br {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = br + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aM
	goto N
P:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bq {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bq + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aL
	goto O
av:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bp = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bp {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bp + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	goto P
U:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bM {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bM + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bN {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bN + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY
	eL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if eL != 0 {
		goto a4
	}
	eM = m.G24
	bO = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < bO {
		goto a5
	}
	eN = m.G24
	*(*int32)(unsafe.Add(a, uint32(eN))) = bO + 1
a5:
	eO = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eO
a4:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if eP != 0 {
		goto a6
	}
	eQ = m.G5
	bP = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < bP {
		goto a7
	}
	eR = m.G5
	*(*int32)(unsafe.Add(a, uint32(eR))) = bP + 1
a7:
	eS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eS
a6:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bQ != 0 {
		aZ = bQ
		goto a8
	}
	ae = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bR {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bR + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ae
	aZ = ae
a8:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bS != 0 {
		a0 = bS
		goto ba
	}
	eT = m.G24
	bT = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < bT {
		goto bb
	}
	eU = m.G24
	*(*int32)(unsafe.Add(a, uint32(eU))) = bT + 1
bb:
	bU = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bU
	a0 = bU
ba:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bV != 0 {
		L = aZ
		N = a0
		O = bV
		goto c
	}
	eV = m.G24
	bW = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < bW {
		goto bc
	}
	eW = m.G24
	*(*int32)(unsafe.Add(a, uint32(eW))) = bW + 1
bc:
	bX = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
	L = aZ
	N = a0
	O = bX
	goto c
V:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bL {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bL + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aW
	goto U
W:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bK {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bK + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aV
	goto V
X:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bJ {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bJ + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aU
	goto W
Y:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bI {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bI + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aT
	goto X
aK:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bH {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bH + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aS
	goto Y
ax:
	bY = K + 5666
	goto ay
az:
	bZ = 2
	goto aA
b:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ao == 0 {
		I = h
		J = i
		X = j
		goto f
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dP {
		I = h
		J = i
		X = j
		goto f
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dQ
	if dQ != 0 {
		I = h
		J = i
		X = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	I = h
	J = i
	X = j
	goto f
a:
	h = 0
	i = d
	j = e
	goto b
R:
	d = 0
	e = 651
	goto a
aB:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto Z
	}
	e5 = m.G17
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_GivenExceptionMatches(m, b3, e6)
	a = m.M
	if e7 != 0 {
		goto bi
	}
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b4
	d = b4
	e = 651
	goto a
Z:
	a4 = Fn4447(m, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a4
	if a4 == 0 {
		goto R
	}
	s = a4
	goto aD
bi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
aE:
	fb = m.Env.PyObject_GetAttr(m, s, b5)
	a = m.M
	k = fb
	goto aF
aG:
	af = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = af
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b9 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = b9 + 1
bj:
	ca = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ca {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ca + 1
bk:
	cb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cb {
		goto aa
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cc
	if cc != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aa:
	cd = af
	ce = b + 112
	cf = 4
	Q = a5
	goto aH
aI:
	cm = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cm {
		goto ab
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cn
	if cn != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ab:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = co
	cp = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[125])))
	a6 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[129])))
	fi = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, fh, a6, fi)
	a = m.M
	if R == co {
		goto bl
	}
	cq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cq {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cq + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = R
	t = R
bn:
	fm = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[130])))
	fn = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(fn)+72))
	if cu == 0 {
		goto bo
	}
	fo = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, t, ct)
	a = m.M
	f = fo
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	l = 652
	if f != 0 {
		goto bq
	}
	d = 0
	e = l
	goto a
bl:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto ac
	}
	fj = m.G17
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_GivenExceptionMatches(m, cr, fk)
	a = m.M
	if fl != 0 {
		goto br
	}
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cs
	d = cs
	e = 652
	goto a
ac:
	a7 = Fn4447(m, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a7
	if a7 != 0 {
		t = a7
		goto bn
	}
	d = 0
	e = 652
	goto a
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
bo:
	fp = m.Env.PyObject_GetAttr(m, t, ct)
	a = m.M
	f = fp
	goto bp
bq:
	cv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cv {
		goto ad
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cw
	if cw != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	fq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fr = m.G28
	if fq == fr {
		goto bs
	}
	E = 0
	cB = b + 116
	cC = -2147483647
	S = f
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	cD = 0
	n = Fn4448(m, S, cB, cC, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = n
	if E == cD {
		goto z
	}
	cE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cE {
		goto z
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cF
	if cF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	cG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cG {
		goto ae
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cH
	if cH != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ae:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = p
	if n == p {
		d = p
		e = l
		goto a
	}
	fs = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[131])))
	u = m.Env.X_PyType_Lookup(m, cI, cJ)
	a = m.M
	if u == 0 {
		goto bu
	}
	ft = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(ft)+136))
	if cK != 0 {
		goto bv
	}
	cL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cL {
		c = u
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cL + 1
	c = u
af:
	fu = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[132])))
	v = m.Env.X_PyType_Lookup(m, cN, cO)
	a = m.M
	if v == 0 {
		goto bw
	}
	cP = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+136))
	if cQ != 0 {
		goto bx
	}
	cR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cR {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cR + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = v
	w = v
	cS = cP
bz:
	fw = m.G28
	if cS == fw {
		goto bA
	}
	T = w
	F = 0
	cX = b + 116
	cY = -2147483648
bB:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	g = Fn4448(m, T, cX, cY, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g
	if F == ba {
		goto A
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cZ {
		goto A
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c0
	if c0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
A:
	c1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c1 {
		goto ag
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c2
	if c2 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ag:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c3
	if g == c3 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c4 {
		goto ah
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c5
	if c5 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	al = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(al)+92))
	bb = fx
bC:
	x = *(*int32)(unsafe.Add(a, uint32(bb)))
	if x == 0 {
		goto bD
	}
	fy = m.G5
	if x != fy {
		goto bE
	}
bD:
	c6 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if c6 != 0 {
		bb = c6
		goto bC
	}
	bc = 0
	y = bc
	z = bc
	A = bc
bF:
	q = m.Env.PySequence_List(m, g)
	a = m.M
	if q != 0 {
		goto bG
	}
	c9 = m.G1
	Fn4423(m, c9+60851, 653, c9+2220)
	a = m.M
	Fn4424(m, al, b+152, b+156, b+148)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bg
	U = m.Env.PyTuple_FromArray(m, b+112, int32(3))
	a = m.M
	if U == 0 {
		goto C
	}
	o = Fn4440(m, c, U, 0)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < da {
		goto ai
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = db
	if db != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ai:
	dc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dc {
		goto aj
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dd
	if dd != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aj:
	if o == 0 {
		goto C
	}
	fA = m.G23
	if o == fA {
		goto ak
	}
	fB = m.G24
	if o == fB {
		goto ak
	}
	fC = m.G5
	if o != fC {
		goto bH
	}
ak:
	fD = m.G23
	bh = base.B2i32(o == fD)
bI:
	dn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dn {
		goto al
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = do
	if do != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
al:
	if bh < 0 {
		goto C
	}
	if bh != 0 {
		goto bJ
	}
	fI = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn4468(m, fI, be, bf, bg)
	a = m.M
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bi
C:
	Fn4425(m, al, z, A, y)
	a = m.M
	h = g
	i = 0
	j = l
	goto b
bs:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cx {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cx + 1
bK:
	cy = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cy {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cy + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ai
	cz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cz {
		goto am
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cA
	if cA != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
am:
	E = a8
	cB = b + 112
	cC = 2
	S = ai
	goto bt
an:
	if q != 0 {
		goto bM
	}
	dA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dA + 20016
	fY = m.G43
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = m.Env.PyErr_Format(m, fZ, dA+7274, b+32)
	a = m.M
	h = g
	i = 0
	j = 654
	goto b
bu:
	fW = m.G4
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	m.Env.PyErr_SetObject(m, fX, cJ)
	a = m.M
	d = p
	e = l
	goto a
bv:
	cM = m.T0[cK].(func(*base.Module, int32, int32, int32) int32)(m, u, n, cI)
	a = m.M
	if cM == 0 {
		d = p
		e = l
		goto a
	}
	c = cM
	goto af
g:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dw
	dx = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[125])))
	bj = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[133])))
	fS = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, fR, bj, fS)
	a = m.M
	if V == dw {
		goto bN
	}
	dy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dy {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = dy + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = V
	r = V
	goto an
bJ:
	Fn4405(m, be)
	a = m.M
	Fn4405(m, bf)
	a = m.M
	Fn4405(m, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	Fn4425(m, al, z, A, y)
	a = m.M
	goto g
B:
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < du {
		d = p
		e = l
		goto a
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dv
	if dv != 0 {
		d = p
		e = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = p
	e = l
	goto a
bw:
	fP = m.G4
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	m.Env.PyErr_SetObject(m, fQ, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	goto B
bx:
	aj = m.T0[cQ].(func(*base.Module, int32, int32, int32) int32)(m, v, n, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aj
	if aj == 0 {
		goto B
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	w = aj
	cS = fv
	goto bz
bA:
	ak = *(*int32)(unsafe.Add(a, uint32(w)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cT {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cT + 1
bP:
	cU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cU {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cU + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ak
	cV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cV {
		goto ao
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cW
	if cW != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ao:
	T = ak
	F = a9
	cX = b + 112
	cY = 1
	goto bB
bE:
	c7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c7 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = c7 + 1
bR:
	bd = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < c8 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = c8 + 1
bS:
	fz = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	y = fz
	z = bd
	A = x
	goto bF
D:
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dq {
		goto ap
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dr
	if dr != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ap:
	if G == 0 {
		h = g
		i = q
		j = l
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ds {
		goto g
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dt
	if dt != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto g
bT:
	fJ = m.G1
	fK = m.Env.Py_EnterRecursiveCall(m, fJ+10679)
	a = m.M
	if fK != 0 {
		goto aq
	}
	dp = m.T0[dm].(func(*base.Module, int32, int32, int32) int32)(m, c, dl, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dp != 0 {
		G = dp
		goto D
	}
	fL = m.Env.PyErr_Occurred(m)
	a = m.M
	if fL != 0 {
		goto aq
	}
	fM = m.G1
	fN = m.G16
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	m.Env.PyErr_SetString(m, fO, fM+42561)
	a = m.M
aq:
	G = 0
	goto D
bH:
	fH = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	bh = fH
	goto bI
bG:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = de
	if z == de {
		goto E
	}
	df = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < df {
		goto E
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dg
	if dg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	if A == 0 {
		goto F
	}
	dh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dh {
		goto F
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = di
	if di != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	if y == 0 {
		goto G
	}
	dj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dj {
		goto G
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dk
	if dk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	fE = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[134])))
	fF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(fF)+64))
	if dm != 0 {
		goto bT
	}
	fG = m.Env.PyObject_Call(m, c, dl, int32(0))
	a = m.M
	G = fG
	goto D
bN:
	dz = m.Env.PyErr_Occurred(m)
	a = m.M
	if dz == 0 {
		goto ar
	}
	fT = m.G17
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_GivenExceptionMatches(m, dz, fU)
	a = m.M
	if fV != 0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	h = g
	i = q
	j = 654
	goto b
ar:
	bk = Fn4447(m, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bk
	if bk != 0 {
		r = bk
		goto an
	}
	h = g
	i = q
	j = 654
	goto b
bU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
bM:
	f1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f2 = m.G28
	if f1 == f2 {
		goto bV
	}
	H = 0
	W = r
	dF = -2147483648
	dG = b + 112 | 4
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = H
	f3 = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[135])))
	if B == 0 {
		goto bX
	}
	dH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dH {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = dH + 1
bY:
	dI = m.Env.PyObject_Vectorcall(m, W, dG, dF, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dI
	if H == 0 {
		goto H
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dJ {
		goto H
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dK
	if dK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dL {
		goto as
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dM
	if dM != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
as:
	dN = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dN {
		goto at
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dO
	if dO != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if dI != 0 {
		goto bZ
	}
bX:
	h = g
	i = q
	j = 654
	goto b
bV:
	am = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = am
	an = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dB {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dB + 1
b0:
	dC = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dC {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dC + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = an
	dD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dD {
		goto au
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dE
	if dE != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
au:
	H = am
	W = an
	dF = 1
	dG = b + 112
	goto bW
bZ:
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	ar = f4
	as = g
	at = q
	goto aJ
}
func Fn9264(m *base.Module) int32 {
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
	cj = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = ck
	jQ = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = jQ
	cl = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[139])))
	cm = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[140])))
	cn = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[141])))
	aM = Fn9295(m, b+632, b+640, cl, cm, cn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[142]))) = aM
	if aM == 0 {
		goto a
	}
	H = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = cp
	jR = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jR
	cq = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[139])))
	cr = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[146])))
	cs = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[147])))
	aN = Fn9295(m, b+624, b+640, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[148]))) = aN
	if aN == 0 {
		goto a
	}
	I = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = cu
	jS = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = jS
	cv = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[139])))
	cw = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[151])))
	cx = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[152])))
	aO = Fn9295(m, b+616, b+640, cv, cw, cx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[153]))) = aO
	if aO == 0 {
		goto a
	}
	J = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = cz
	jT = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = jT
	cA = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[139])))
	cB = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[151])))
	cC = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[156])))
	aP = Fn9295(m, b+608, b+640, cA, cB, cC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[157]))) = aP
	if aP == 0 {
		goto a
	}
	K = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = cE
	jU = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jU
	cF = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[139])))
	cG = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[151])))
	cH = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[160])))
	aQ = Fn9295(m, b+600, b+640, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[161]))) = aQ
	if aQ == 0 {
		goto a
	}
	i = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[139])))
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[169])))
	cR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[170])))
	jV = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jV
	aR = Fn9295(m, b+592, b+640, cP, cQ, cR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[172]))) = aR
	if aR == 0 {
		goto a
	}
	Z = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = cS
	jW = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = jW
	cT = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[139])))
	cU = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[175])))
	cV = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[176])))
	aS = Fn9295(m, b+584, b+640, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[177]))) = aS
	if aS == 0 {
		goto a
	}
	B = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = cY
	jX = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jX
	cZ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[139])))
	c0 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[181])))
	c1 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[182])))
	aT = Fn9295(m, b+576, b+640, cZ, c0, c1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[183]))) = aT
	if aT == 0 {
		goto a
	}
	u = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = c5
	jY = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = jY
	c6 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[139])))
	c7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[189])))
	c8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[190])))
	aU = Fn9295(m, b+568, b+640, c6, c7, c8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[191]))) = aU
	if aU == 0 {
		goto a
	}
	L = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = da
	jZ = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jZ
	db = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[139])))
	dc = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[194])))
	dd = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[195])))
	aV = Fn9295(m, b+560, b+640, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[196]))) = aV
	if aV == 0 {
		goto a
	}
	aa = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = de
	j0 = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j0
	df = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[139])))
	dg = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[146])))
	dh = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[198])))
	aW = Fn9295(m, b+552, b+640, df, dg, dh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[199]))) = aW
	if aW == 0 {
		goto a
	}
	ab = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = di
	j1 = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = j1
	dj = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[139])))
	dk = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[201])))
	dl = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[202])))
	aX = Fn9295(m, b+544, b+640, dj, dk, dl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[203]))) = aX
	if aX == 0 {
		goto a
	}
	C = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = do
	j2 = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j2
	dp = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[139])))
	dq = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[208])))
	dr = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[209])))
	aY = Fn9295(m, b+536, b+640, dp, dq, dr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[210]))) = aY
	if aY == 0 {
		goto a
	}
	j = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[139])))
	dA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[214])))
	dB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[215])))
	j3 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j3
	aZ = Fn9295(m, b+528, b+640, dz, dA, dB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[217]))) = aZ
	if aZ == 0 {
		goto a
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = a0
	aC = m.G1
	j4 = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j4
	dC = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[139])))
	dD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[219])))
	dE = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[220])))
	a1 = Fn9295(m, b+520, b+640, dC, dD, dE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[221]))) = a1
	if a1 == a0 {
		goto a
	}
	f = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = dO
	j5 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = j5
	dP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[139])))
	dQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[228])))
	dR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[229])))
	a2 = Fn9295(m, b+512, b+640, dP, dQ, dR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[230]))) = a2
	if a2 == 0 {
		goto a
	}
	D = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = dU
	j6 = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j6
	dV = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[139])))
	dW = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[232])))
	dX = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[233])))
	a3 = Fn9295(m, b+504, b+640, dV, dW, dX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[234]))) = a3
	if a3 == 0 {
		goto a
	}
	N = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = dZ
	j7 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = j7
	d0 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[139])))
	d1 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[237])))
	d2 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[238])))
	a4 = Fn9295(m, b+496, b+640, d0, d1, d2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[239]))) = a4
	if a4 == 0 {
		goto a
	}
	ac = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = d3
	j8 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = j8
	d4 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[139])))
	d5 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[241])))
	d6 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[242])))
	a5 = Fn9295(m, b+488, b+640, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[243]))) = a5
	if a5 == 0 {
		goto a
	}
	O = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = d8
	j9 = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = j9
	d9 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[139])))
	ea = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[245])))
	eb = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[246])))
	a6 = Fn9295(m, b+480, b+640, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[247]))) = a6
	if a6 == 0 {
		goto a
	}
	q = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = eg
	ka = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ka
	eh = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[139])))
	ei = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[250])))
	ej = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[251])))
	a7 = Fn9295(m, b+472, b+640, eh, ei, ej, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[252]))) = a7
	if a7 == 0 {
		goto a
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = a8
	aD = m.G1
	kb = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = kb
	ek = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[139])))
	el = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[254])))
	em = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[255])))
	a9 = Fn9295(m, b+464, b+640, ek, el, em, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[256]))) = a9
	if a9 == a8 {
		goto a
	}
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = ba
	aE = m.G1
	kc = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = kc
	en = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[139])))
	eo = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[258])))
	ep = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[255])))
	bb = Fn9295(m, b+456, b+640, en, eo, ep, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[259]))) = bb
	if bb == ba {
		goto a
	}
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = bc
	aF = m.G1
	kd = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kd
	eq = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[139])))
	er = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[261])))
	es = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[262])))
	bd = Fn9295(m, b+448, b+640, eq, er, es, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[263]))) = bd
	if bd == bc {
		goto a
	}
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = be
	aG = m.G1
	ke = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ke
	et = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[139])))
	eu = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[265])))
	ev = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[266])))
	bf = Fn9295(m, b+440, b+640, et, eu, ev, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[267]))) = bf
	if bf == be {
		goto a
	}
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = bg
	aH = m.G1
	kf = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kf
	ew = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[139])))
	ex = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[269])))
	ey = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[266])))
	bh = Fn9295(m, b+432, b+640, ew, ex, ey, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[270]))) = bh
	if bh == bg {
		goto a
	}
	n = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = eE
	kg = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kg
	eF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[139])))
	eG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[273])))
	eH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[274])))
	bi = Fn9295(m, b+424, b+640, eF, eG, eH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[275]))) = bi
	if bi == 0 {
		goto a
	}
	h = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[139])))
	eR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[276])))
	eS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[277])))
	kh = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kh
	bj = Fn9295(m, b+416, b+640, eQ, eR, eS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[279]))) = bj
	if bj == 0 {
		goto a
	}
	k = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[139])))
	e1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[280])))
	e2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[281])))
	ki = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ki
	bk = Fn9295(m, b+408, b+640, e0, e1, e2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[283]))) = bk
	if bk == 0 {
		goto a
	}
	r = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = e5
	kj = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+652)) = kj
	e6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = e6
	kk = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = kk
	e7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[139])))
	e8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[287])))
	e9 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[288])))
	bl = Fn9295(m, b+400, b+640, e7, e8, e9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[289]))) = bl
	if bl == 0 {
		goto a
	}
	E = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = fc
	kl = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = kl
	fd = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[139])))
	fe = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[293])))
	ff = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[294])))
	bm = Fn9295(m, b+392, b+640, fd, fe, ff, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[295]))) = bm
	if bm == 0 {
		goto a
	}
	ad = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = fg
	km = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = km
	fh = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[139])))
	fi = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[297])))
	fj = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[298])))
	bn = Fn9295(m, b+384, b+640, fh, fi, fj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[299]))) = bn
	if bn == 0 {
		goto a
	}
	P = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = fl
	kn = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = kn
	fm = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[139])))
	fn = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[302])))
	fo = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[303])))
	bo = Fn9295(m, b+376, b+640, fm, fn, fo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[304]))) = bo
	if bo == 0 {
		goto a
	}
	v = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = fr
	ko = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+652)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = kp
	fs = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[139])))
	ft = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[287])))
	fu = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[306])))
	bp = Fn9295(m, b+368, b+640, fs, ft, fu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[307]))) = bp
	if bp == 0 {
		goto a
	}
	Q = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = fw
	kq = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = kq
	fx = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[139])))
	fy = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[309])))
	fz = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[310])))
	bq = Fn9295(m, b+360, b+640, fx, fy, fz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[311]))) = bq
	if bq == 0 {
		goto a
	}
	o = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fE
	br = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = br
	kr = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = kr
	fF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[139])))
	fG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[314])))
	fH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[315])))
	bs = Fn9295(m, b+352, b+640, fF, fG, fH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[316]))) = bs
	if bs == 0 {
		goto a
	}
	ae = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = fI
	ks = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ks
	fJ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[139])))
	fK = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[318])))
	fL = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[319])))
	bt = Fn9295(m, b+344, b+640, fJ, fK, fL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[320]))) = bt
	if bt == 0 {
		goto a
	}
	s = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fQ
	kt = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[324])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kt
	fR = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[139])))
	fS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[325])))
	fT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[326])))
	bu = Fn9295(m, b+336, b+640, fR, fS, fT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[327]))) = bu
	if bu == 0 {
		goto a
	}
	af = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = fU
	ku = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ku
	fV = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[139])))
	fW = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[297])))
	fX = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[329])))
	bv = Fn9295(m, b+328, b+640, fV, fW, fX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[330]))) = bv
	if bv == 0 {
		goto a
	}
	d = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = ga
	bw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = bw
	gb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = gc
	kv = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = kv
	gd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	ge = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[339])))
	gf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[340])))
	bx = Fn9295(m, b+320, b+640, gd, ge, gf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[341]))) = bx
	if bx == 0 {
		goto a
	}
	e = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = gr
	aI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = aI
	gs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = gt
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = aI
	kw = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[342])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kw
	gu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139])))
	gv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[343])))
	gw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[344])))
	by = Fn9295(m, b+312, b+640, gu, gv, gw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[345]))) = by
	if by == 0 {
		goto a
	}
	g = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = gG
	kx = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[347])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kx
	gH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[139])))
	gI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[287])))
	gJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[348])))
	bz = Fn9295(m, b+304, b+640, gH, gI, gJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[349]))) = bz
	if bz == 0 {
		goto a
	}
	F = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = gM
	ky = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ky
	gN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[139])))
	gO = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[351])))
	gP = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[352])))
	bA = Fn9295(m, b+296, b+640, gN, gO, gP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[353]))) = bA
	if bA == 0 {
		goto a
	}
	w = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = gT
	kz = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = kz
	gU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[139])))
	gV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[357])))
	gW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[358])))
	bB = Fn9295(m, b+288, b+640, gU, gV, gW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[359]))) = bB
	if bB == 0 {
		goto a
	}
	ag = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = gX
	kA = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[360])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = kA
	gY = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[139])))
	gZ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[318])))
	g0 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[361])))
	bC = Fn9295(m, b+280, b+640, gY, gZ, g0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[362]))) = bC
	if bC == 0 {
		goto a
	}
	x = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = g4
	kB = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = kB
	g5 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[139])))
	g6 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[325])))
	g7 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[364])))
	bD = Fn9295(m, b+272, b+640, g5, g6, g7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[365]))) = bD
	if bD == 0 {
		goto a
	}
	ah = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = g8
	kC = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[366])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = kC
	g9 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[139])))
	ha = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[146])))
	hb = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[367])))
	bE = Fn9295(m, b+264, b+640, g9, ha, hb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[368]))) = bE
	if bE == 0 {
		goto a
	}
	ai = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hc
	kD = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[369])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = kD
	hd = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[139])))
	he = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[302])))
	hf = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[370])))
	bF = Fn9295(m, b+256, b+640, hd, he, hf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[371]))) = bF
	if bF == 0 {
		goto a
	}
	aj = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hg
	kE = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[372])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = kE
	hh = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[139])))
	hi = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[297])))
	hj = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[364])))
	bG = Fn9295(m, b+248, b+640, hh, hi, hj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[373]))) = bG
	if bG == 0 {
		goto a
	}
	ak = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hk
	kF = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[374])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = kF
	hl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[139])))
	hm = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[375])))
	hn = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[376])))
	bH = Fn9295(m, b+240, b+640, hl, hm, hn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[377]))) = bH
	if bH == 0 {
		goto a
	}
	al = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = ho
	kG = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = kG
	hp = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[139])))
	hq = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[333])))
	hr = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[376])))
	bI = Fn9295(m, b+232, b+640, hp, hq, hr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[379]))) = bI
	if bI == 0 {
		goto a
	}
	am = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hs
	kH = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[380])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = kH
	ht = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[139])))
	hu = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[335])))
	hv = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[376])))
	bJ = Fn9295(m, b+224, b+640, ht, hu, hv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[381]))) = bJ
	if bJ == 0 {
		goto a
	}
	an = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hw
	kI = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[382])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = kI
	hx = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[139])))
	hy = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[383])))
	hz = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[384])))
	bK = Fn9295(m, b+216, b+640, hx, hy, hz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[385]))) = bK
	if bK == 0 {
		goto a
	}
	ao = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hA
	kJ = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[386])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = kJ
	hB = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[139])))
	hC = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[387])))
	hD = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[364])))
	bL = Fn9295(m, b+208, b+640, hB, hC, hD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[388]))) = bL
	if bL == 0 {
		goto a
	}
	ap = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hE
	kK = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[389])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = kK
	hF = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[139])))
	hG = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[390])))
	hH = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[391])))
	bM = Fn9295(m, b+200, b+640, hF, hG, hH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[392]))) = bM
	if bM == 0 {
		goto a
	}
	aq = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hI
	kL = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = kL
	hJ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[139])))
	hK = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[331])))
	hL = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[394])))
	bN = Fn9295(m, b+192, b+640, hJ, hK, hL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[395]))) = bN
	if bN == 0 {
		goto a
	}
	ar = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hM
	kM = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[396])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = kM
	hN = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[139])))
	hO = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[158])))
	hP = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[397])))
	bO = Fn9295(m, b+184, b+640, hN, hO, hP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[398]))) = bO
	if bO == 0 {
		goto a
	}
	as = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hQ
	kN = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[399])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = kN
	hR = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[139])))
	hS = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[400])))
	hT = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[376])))
	bP = Fn9295(m, b+176, b+640, hR, hS, hT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[401]))) = bP
	if bP == 0 {
		goto a
	}
	at = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hU
	kO = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[402])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = kO
	hV = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[139])))
	hW = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[403])))
	hX = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[367])))
	bQ = Fn9295(m, b+168, b+640, hV, hW, hX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[404]))) = bQ
	if bQ == 0 {
		goto a
	}
	R = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = hZ
	kP = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[405])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = kP
	h0 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[139])))
	h1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[406])))
	h2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[407])))
	bR = Fn9295(m, b+160, b+640, h0, h1, h2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[408]))) = bR
	if bR == 0 {
		goto a
	}
	S = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = h4
	kQ = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = kQ
	h5 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[139])))
	h6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[410])))
	h7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[411])))
	bS = Fn9295(m, b+152, b+640, h5, h6, h7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[412]))) = bS
	if bS == 0 {
		goto a
	}
	T = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = h9
	kR = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[414])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kR
	ia = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[139])))
	ib = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[415])))
	ic = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[416])))
	bT = Fn9295(m, b+144, b+640, ia, ib, ic, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[417]))) = bT
	if bT == 0 {
		goto a
	}
	U = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = ie
	kS = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[418])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kS
	ig = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[139])))
	ih = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[419])))
	ii = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[420])))
	bU = Fn9295(m, b+136, b+640, ig, ih, ii, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[421]))) = bU
	if bU == 0 {
		goto a
	}
	V = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = ik
	kT = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[422])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kT
	il = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[139])))
	im = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[423])))
	in = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[424])))
	bV = Fn9295(m, b+128, b+640, il, im, in, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[425]))) = bV
	if bV == 0 {
		goto a
	}
	W = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = ip
	kU = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[426])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kU
	iq = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[139])))
	ir = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[427])))
	is = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[428])))
	bW = Fn9295(m, b+120, b+640, iq, ir, is, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[429]))) = bW
	if bW == 0 {
		goto a
	}
	au = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = it
	kV = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kV
	iu = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[139])))
	iv = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[431])))
	iw = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[367])))
	bX = Fn9295(m, b+112, b+640, iu, iv, iw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[432]))) = bX
	if bX == 0 {
		goto a
	}
	X = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = iy
	kW = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[433])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kW
	iz = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[139])))
	iA = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[434])))
	iB = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[407])))
	bY = Fn9295(m, b+104, b+640, iz, iA, iB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[435]))) = bY
	if bY == 0 {
		goto a
	}
	av = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = iC
	kX = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[436])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kX
	iD = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[139])))
	iE = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[437])))
	iF = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[438])))
	bZ = Fn9295(m, b+96, b+640, iD, iE, iF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[439]))) = bZ
	if bZ == 0 {
		goto a
	}
	Y = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = iH
	kY = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[441])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kY
	iI = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[139])))
	iJ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[442])))
	iK = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[443])))
	b0 = Fn9295(m, b+88, b+640, iI, iJ, iK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[444]))) = b0
	if b0 == 0 {
		goto a
	}
	aw = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = iL
	kZ = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[445])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kZ
	iM = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[139])))
	iN = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[446])))
	iO = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[367])))
	b1 = Fn9295(m, b+80, b+640, iM, iN, iO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[447]))) = b1
	if b1 == 0 {
		goto a
	}
	y = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = iS
	k0 = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[450])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k0
	iT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[139])))
	iU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[451])))
	iV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[452])))
	b2 = Fn9295(m, b+72, b+640, iT, iU, iV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[453]))) = b2
	if b2 == 0 {
		goto a
	}
	z = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = iX
	iY = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = iZ
	k1 = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[456])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k1
	i0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[139])))
	i1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[457])))
	i2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[458])))
	b3 = Fn9295(m, b+64, b+640, i0, i1, i2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[459]))) = b3
	if b3 == 0 {
		goto a
	}
	ax = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = i3
	k2 = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k2
	i4 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[139])))
	i5 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[461])))
	i6 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[391])))
	b4 = Fn9295(m, b+56, b+640, i4, i5, i6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[462]))) = b4
	if b4 == 0 {
		goto a
	}
	p = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = jc
	k3 = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[464])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k3
	jd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[139])))
	je = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[287])))
	jf = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[465])))
	b5 = Fn9295(m, b+48, b+640, jd, je, jf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[466]))) = b5
	if b5 == 0 {
		goto a
	}
	l = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[468])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = jl
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = b6
	jm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[139])))
	jn = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[471])))
	jo = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[472])))
	k4 = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[473])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k4
	b7 = Fn9295(m, b+40, b+640, jm, jn, jo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[474]))) = b7
	if b7 == 0 {
		goto a
	}
	t = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[468])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = jt
	k5 = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[475])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k5
	ju = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[139])))
	jv = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[476])))
	jw = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[477])))
	b8 = Fn9295(m, b+32, b+640, ju, jv, jw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[478]))) = b8
	if b8 == 0 {
		goto a
	}
	ay = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = jx
	k6 = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[479])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k6
	jy = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[139])))
	jz = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[309])))
	jA = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[480])))
	b9 = Fn9295(m, b+24, b+640, jy, jz, jA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[481]))) = b9
	if b9 == 0 {
		goto a
	}
	az = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = jB
	k7 = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[482])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k7
	jC = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[139])))
	jD = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[318])))
	jE = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[483])))
	ca = Fn9295(m, b+16, b+640, jC, jD, jE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[484]))) = ca
	if ca == 0 {
		goto a
	}
	A = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = jI
	k8 = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[485])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k8
	jJ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[139])))
	jK = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[325])))
	jL = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[486])))
	cb = Fn9295(m, b+8, b+640, jJ, jK, jL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[487]))) = cb
	if cb == 0 {
		goto a
	}
	aA = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = jM
	k9 = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[488])))
	*(*int64)(unsafe.Add(a, uint32(b))) = k9
	jN = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[139])))
	jO = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[293])))
	jP = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[489])))
	cc = Fn9295(m, b, b+640, jN, jO, jP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[490]))) = cc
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
func Fn9926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	gx = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[491])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gx
	kh = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[492])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[495])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 78734
	ho = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aV
	}
	cs = R + 4913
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
	cu = R + 21592
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cu
	hp = m.G15
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = m.Env.PyErr_Format(m, hq, R+102398, b)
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
	Fn9710(m, cJ+78193, 1017, cJ+2355)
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
	Fn9710(m, f8+78193, k, f8+2355)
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
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[496])))
	if hi == 0 {
		goto T
	}
	hj = m.G5
	if hg == hj {
		goto T
	}
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[497])))
	hm = m.G44
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	Fn9836(m, hn, hl)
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
	gz = Fn9802(m, l3, l1+l2<<2, b+64, a0, b+112, l2, aT, gy+78734, a0)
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
	ar = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[498])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as + 102944
	gU = m.G15
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_Format(m, gV, as+102398, b+32)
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
	av = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[498])))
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
	cs = R + 5666
	goto aW
aX:
	ct = 1
	goto aY
aZ:
	cu = R + 102944
	goto a0
U:
	hx = m.G23
	if f == hx {
		goto aa
	}
	hy = m.G24
	if f == hy {
		goto aa
	}
	hz = m.G5
	if f != hz {
		goto bI
	}
aa:
	hA = m.G23
	cP = base.B2i32(f == hA)
bJ:
	if cP == 0 {
		goto bK
	}
	hB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hC = m.G11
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
	dC = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[499])))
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
	eD = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[500])))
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
	iN = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[501])))
	bs = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[502])))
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
	iT = m.G28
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
	q = Fn9722(m, ah, em, en)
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
	iU = m.G23
	if q == iU {
		goto ag
	}
	iV = m.G24
	if q == iV {
		goto ag
	}
	iW = m.G5
	if q != iW {
		goto bW
	}
ag:
	iX = m.G23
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
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = iZ
	aG = 1068
	i0 = m.G6
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	ai = Fn9722(m, i1, b+156, -2147483647)
	a = m.M
	if ai == ex {
		l = aG
		goto b
	}
	Fn9836(m, ai, 0)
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
	Fn9712(m, T, K, J, L)
	a = m.M
	h = e
	i = n
	j = x
	k = bm
	goto a
bK:
	cU = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[501])))
	bf = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[504])))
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
	hK = m.G28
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
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[505])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hM
	x = Fn9722(m, ad, c2, c3)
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
	hG = m.G17
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = m.Env.PyErr_GivenExceptionMatches(m, cW, hH)
	a = m.M
	if hI == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b4:
	cX = Fn9729(m, bf)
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
	dd = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[506])))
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
	Fn9694(m, bo)
	a = m.M
	Fn9694(m, bn)
	a = m.M
	ia = m.G4
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = Fn9709(m, T, ib)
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
	Fn9712(m, T, K, J, L)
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
	hV = m.G11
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
	h7 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[507])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[508])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h8
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	di = 1058
	dj = 3
	h9 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(s)+16))
	U = Fn9820(m, b+64, dj, h9+dj, dk<<25>>31+int32(uint32(dk)>>2)&7)
	a = m.M
	if U != 0 {
		goto ci
	}
	bm = di
	bn = 0
	bo = s
	goto an
ch:
	hW = m.G25
	if bl != hW {
		goto cj
	}
	hX = m.G25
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
	h0 = m.G22
	if bl == h0 {
		h1 = m.G22
		h2 = *(*int32)(unsafe.Add(a, uint32(h1)+44))
		h3 = m.T0[h2].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		aE = h3
		goto ap
	}
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[509])))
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
	dF = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[510])))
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
	dI = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[511])))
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
	dL = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[512])))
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
	iv = m.G23
	if p == iv {
		goto cu
	}
	iw = m.G24
	if p != iw {
		goto cv
	}
cu:
	ix = m.G23
	ed = base.B2i32(p == ix)
	goto ac
ct:
	dP = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[501])))
	bp = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[513])))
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
	iE = m.G28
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
	y = Fn9722(m, af, dX, dY)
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
	d4 = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[514])))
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
	iA = m.G17
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_GivenExceptionMatches(m, dR, iB)
	a = m.M
	if iC == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cC:
	dS = Fn9729(m, bp)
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
	d8 = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[515])))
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
	eA = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[515])))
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
	iP = m.G17
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = m.Env.PyErr_GivenExceptionMatches(m, eg, iQ)
	a = m.M
	if iR == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cK:
	eh = Fn9729(m, bs)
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
	eG = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[516])))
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
	jg = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[501])))
	bv = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[517])))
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
	jl = m.G23
	if o == jl {
		goto az
	}
	jm = m.G24
	if o == jm {
		goto az
	}
	jn = m.G5
	if o != jn {
		goto cR
	}
az:
	jo = m.G23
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
	eR = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[518])))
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
	ji = m.G17
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = m.Env.PyErr_GivenExceptionMatches(m, eL, jj)
	a = m.M
	if jk == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cV:
	eM = Fn9729(m, bv)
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
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[519])))
	A = Fn9714(m, jw)
	a = m.M
	if A == 0 {
		l = eU
		goto b
	}
	jx = *(*int32)(unsafe.Add(a, uint32(A)+4))
	jy = m.G28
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
	N = Fn9722(m, ak, eZ, e0)
	a = m.M
	Fn9694(m, by)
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
	e3 = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[520])))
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
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[521])))
	B = Fn9714(m, jE)
	a = m.M
	if B == 0 {
		l = e8
		goto b
	}
	jF = *(*int32)(unsafe.Add(a, uint32(B)+4))
	jG = m.G28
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
	O = Fn9722(m, al, fd, fe)
	a = m.M
	Fn9694(m, bB)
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
	fh = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[522])))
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
	fm = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[523])))
	jM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(jM)+76))
	if fn == 0 {
		goto da
	}
	jN = m.G23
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
	jP = m.G23
	jQ = m.Env.PyObject_SetAttr(m, c, fm, jP)
	a = m.M
	fo = jQ
	goto db
dc:
	jR = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[524])))
	C = Fn9714(m, jS)
	a = m.M
	if C == 0 {
		h = e
		i = g
		j = d
		k = 1080
		goto a
	}
	jT = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[525])))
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
	ft = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[526])))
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
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[527])))
	E = Fn9714(m, j2)
	a = m.M
	if E == 0 {
		l = fy
		goto b
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	j4 = m.G28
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
	P = Fn9722(m, am, fD, fE)
	a = m.M
	Fn9694(m, bE)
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
	fH = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[528])))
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
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[529])))
	F = Fn9714(m, ka)
	a = m.M
	if F == 0 {
		goto aO
	}
	kb = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[530])))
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
	kg = m.G28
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
	aH = Fn9722(m, an, fV, fU)
	a = m.M
	Fn9694(m, bH)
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
func Fn11222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cD, hb, b, hc, bK, bL, cE, bM, hd, he, Q, aX, hf, hg, hh, aY int32
	var cF, g, an, hi, cG, hj, cH, hk, aZ, hl, hm, hn, cI, cJ, ho, l int32
	var hp, cK, hq, hr, hs, ht, hu, cL, cM, cN, cO, cP, cQ, cR, bN, cS int32
	var hv, c, cT, bO, hw, hx, q, cU, cV, hy, hz, hA, hB, hC, hD, cW int32
	var cX, bP, cY, cZ, c0, bQ, hE, hF, aB, c1, c2, hG, aC, bR, c3, c4 int32
	var R, hH, c5, hI, c6, a0, hJ, j, v, a1, a2, hK, c7, hL, bS, hM int32
	var aD, c8, c9, hN, hO, hP, da, hQ, bT, hR, S, hS, db, hT, dc, hU int32
	var hV, n, hW, dd, de, df, hX, hY, hZ, h0, h1, dg, dh, di, dj, dk int32
	var dl, dm, dn, h2, h3, a3, do, dp, bU, h4, dq, dr, ds, h5, bV, h6 int32
	var aE, dt, du, h7, h8, h9, dv, ia, bW, ib, T, ic, dw, id, dx, ie int32
	var ig, ih, ii, dy, ij, dz, dA, dB, d, ik, il, im, in, io, dC, dD int32
	var dE, ip, iq, dF, ir, dG, is, it, iu, iv, e, iw, dH, dI, aF, ix int32
	var bX, U, iy, dJ, bY, dK, bZ, dL, iz, dM, dN, iA, iB, ao, ap, dO int32
	var dP, b0, b1, dQ, dR, a4, J, a5, V, b2, W, dS, dT, dU, dV, dW int32
	var iC, dX, dY, dZ, a6, d0, d1, d2, a7, d3, d4, d5, a8, d6, d7, X int32
	var iD, d8, iE, d9, Y, Z, aa, K, iF, ea, iG, iH, iI, iJ, iK, b3 int32
	var iL, eb, ec, b4, iM, ed, b5, ee, iN, iO, b6, b7, iP, b8, iQ, aG int32
	var ef, eg, iR, iS, iT, iU, iV, eh, w, iW, ei, iX, ej, iY, iZ, i int32
	var i0, aq, ek, el, em, i1, b9, i2, aH, en, eo, i3, i4, i5, i6, i7 int32
	var ep, eq, er, x, i8, es, i9, et, ja, jb, y, jc, eu, ev, jd, je int32
	var ca, cb, ew, ex, ey, ez, ar, eA, aI, eB, cc, o, eC, eD, eE, eF int32
	var jf, aJ, eG, jg, jh, eH, eI, ji, eJ, jj, cd, a9, eK, k, jk, eL int32
	var eM, jl, eN, jm, jn, jo, eO, eP, ba, eQ, eR, eS, eT, eU, eV, bb int32
	var eW, eX, eY, bc, eZ, e0, e1, bd, e2, e3, e4, be, jp, e5, bf, bg int32
	var e6, e7, e8, e9, fa, fb, fc, jq, jr, bh, bi, bj, ce, bk, bl, fd int32
	var fe, ff, fg, ab, ac, ad, ae, af, ag, fh, bm, js, bn, bo, fi, fj int32
	var fk, fl, fm, fn, as, at, jt, ju, jv, fo, jw, fp, jx, jy, ah, jz int32
	var jA, fq, fr, fs, ft, fu, bp, jB, jC, jD, cf, cg, ch, ci, cj, ck int32
	var cl, cm, cn, aK, aL, aM, aN, co, fv, fw, au, cp, cq, cr, ai, z int32
	var r, s, f, aj, ak, A, al, t, u, av, bq, br, fx, fy, fz, fA int32
	var fB, fC, fD, fE, fF, fG, fH, bs, fI, fJ, fK, bt, fL, fM, fN, B int32
	var cs, jE, fO, fP, fQ, ct, fR, aO, fS, cu, fT, C, D, cv, fU, jF int32
	var cw, jG, aP, fV, fW, jH, jI, jJ, fX, cx, L, jK, fY, jL, fZ, jM int32
	var jN, jO, jP, f0, f1, f2, f3, f4, jQ, jR, jS, f5, cy, jT, jU, aQ int32
	var f6, f7, f8, f9, ga, bu, gb, gc, gd, ge, gf, gg, aw, bv, bw, jV int32
	var jW, bx, gh, gi, gj, gk, gl, gm, cz, gn, aR, aS, gp, by, gq, gr int32
	var gs, gt, gu, gv, bz, gw, gx, gy, bA, gz, gA, gB, bB, gC, gD, jX int32
	var N, h, O, gE, gF, jY, cA, jZ, aT, gG, gH, j0, j1, j2, j3, cB int32
	var j4, P, j5, gI, j6, gJ, j7, j8, j9, ka, gK, bC, bD, bE, bF, bG int32
	var kb, gL, gM, gN, cC, kc, kd, ke, gO, gP, kf, kg, aU, gQ, gR, kh int32
	var gS, gT, gU, gV, gW, gX, ki, kj, E, p, F, G, H, I, bH, gY int32
	var gZ, bI, g0, g1, kk, ax, ay, am, az, aA, g2, g3, g4, g5, g6, g7 int32
	var bJ, g8, g9, ha, aV, aW int32
	var kl int64
	_, _, _, _, _ = hh, hn, jS, jW, ke
	cD = 0
	hb = m.G0
	b = hb - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cD
	hc = m.G1
	kl = *(*int64)(unsafe.Add(a, uint32(hc)+uint32(_consts[531])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kl
	if l3 == cD {
		goto af
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bK < 0 {
		goto b
	}
	if bK == 0 {
		goto af
	}
	switch l2 {
	case 0:
		goto ag
	case 1:
		goto bb
	default:
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aZ + 67232
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aZ + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aZ + 102944
	hl = m.G15
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_Format(m, hm, aZ+102398, b+32)
	a = m.M
b:
	ha = m.G1
	Fn10991(m, ha+67215, 543, ha+2375)
	a = m.M
	aV = 0
	aW = b
e:
	m.G0 = aW + 128
	return aV
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	hp = m.G1
	cK = 550
	if l != 0 {
		goto bd
	}
	cp = 0
	cq = cK
	cr = hp + 2375
ai:
	ai = 0
	z = ai
	r = ai
	s = cp
	f = ai
	aj = cq
	ak = cr
	A = ai
	al = ai
	t = ai
	u = ai
c:
	av = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if br == bq {
		goto i
	}
	fx = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fx {
		goto i
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fy
	if fy != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
i:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fz
	if s == fz {
		goto j
	}
	fA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fA {
		goto j
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fB
	if fB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	if t == 0 {
		goto k
	}
	fC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fC {
		goto k
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fD
	if fD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	if r == 0 {
		goto l
	}
	fE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fE {
		goto l
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fF
	if fF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	if u == 0 {
		goto m
	}
	fG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fG {
		goto m
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fH
	if fH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bs == 0 {
		goto n
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fI {
		goto n
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fJ
	if fJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
n:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fK
	bt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bt == fK {
		goto o
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fL {
		goto o
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fM
	if fM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
o:
	fN = *(*int32)(unsafe.Add(a, uint32(av)+92))
	B = *(*int32)(unsafe.Add(a, uint32(fN)))
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(fN))) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cs
	if B == cs {
		goto be
	}
	jE = m.G5
	if B != jE {
		goto bf
	}
be:
	fO = 0
	if B == fO {
		goto p
	}
	fP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fP {
		goto p
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fQ
	if fQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	fT = 0
	C = fT
	D = fT
	cv = fO
bg:
	Fn11120(m, av, b+108, b+112, b+120)
	a = m.M
	fU = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[532])))
	cw = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[533])))
	jG = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, jF, cw, jG)
	a = m.M
	if aP == 0 {
		goto bh
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fV {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = fV + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aP
	L = aP
bj:
	jK = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[534])))
	jL = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(jL)+76))
	if fZ == 0 {
		goto bk
	}
	jM = m.G23
	jN = m.T0[fZ].(func(*base.Module, int32, int32, int32) int32)(m, L, fY, jM)
	a = m.M
	f0 = jN
bl:
	if f0 < 0 {
		gn = L
		goto aj
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < f1 {
		goto ak
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = f2
	if f2 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ak:
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f3
	if al == f3 {
		goto al
	}
	if f != 0 {
		goto bm
	}
	f4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f4 + 67339
	jQ = m.G43
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = m.Env.PyErr_Format(m, jR, f4+7274, b)
	a = m.M
	aR = 0
	aS = 576
q:
	gp = *(*int32)(unsafe.Add(a, uint32(av)+92))
	by = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = cv
	if by == 0 {
		goto r
	}
	gq = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gq {
		goto r
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gr
	if gr != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
r:
	if D == 0 {
		goto s
	}
	gs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gs {
		goto s
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gt
	if gt != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	if C == 0 {
		goto t
	}
	gu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gu {
		goto t
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gv
	if gv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bz == 0 {
		goto u
	}
	gw = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gw {
		goto u
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gx
	if gx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
u:
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gy
	bA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bA == gy {
		goto v
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gz {
		goto v
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gA
	if gA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
v:
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gB
	bB = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bB == gB {
		goto w
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gC {
		goto w
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gD
	if gD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	jX = m.G1
	if aR != 0 {
		bC = z
		bD = aR
		bE = f
		bF = aS
		bG = A
		goto am
	}
	E = z
	p = b
	F = f
	G = aS
	H = jX + 2375
	I = A
a:
	bH = *(*int32)(unsafe.Add(a, uint32(p)+116))
	if bH == 0 {
		goto x
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gY {
		goto x
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gZ
	if gZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
x:
	bI = *(*int32)(unsafe.Add(a, uint32(p)+104))
	if bI == 0 {
		goto y
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < g0 {
		goto y
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = g1
	if g1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
y:
	kk = m.G1
	Fn10991(m, kk+67215, G, H)
	a = m.M
	ax = E
	ay = 0
	am = p
	az = F
	aA = I
an:
	if az == 0 {
		goto z
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < g2 {
		goto z
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = g3
	if g3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
z:
	if ax == 0 {
		goto A
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < g4 {
		goto A
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = g5
	if g5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
A:
	if aA == 0 {
		goto B
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < g6 {
		goto B
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = g7
	if g7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
B:
	bJ = *(*int32)(unsafe.Add(a, uint32(am)+92))
	if bJ == 0 {
		aV = ay
		aW = am
		goto e
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < g8 {
		aV = ay
		aW = am
		goto e
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = g9
	if g9 != 0 {
		aV = ay
		aW = am
		goto e
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	aV = ay
	aW = am
	goto e
bn:
	ho = m.Env.PyObject_GetAttr(m, g, cG)
	a = m.M
	l = ho
	goto ah
bo:
	if Q == 0 {
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cI {
		goto b
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cJ
	if cJ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto b
C:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	hi = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[535])))
	hj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(hj)+72))
	if cH == an {
		goto bn
	}
	hk = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, g, cG)
	a = m.M
	l = hk
	goto ah
af:
	if l2 != 1 {
		goto bc
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	cF = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cF {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cF + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY
	g = aY
	goto C
ag:
	bM = 0
	hd = m.G1
	he = Fn11118(m, l3, l1+l2<<2, b+96, bM, b+92, l2, bK, hd+67232, bM)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if he < bM {
		goto bo
	}
	if l2 != 0 {
		g = Q
		goto C
	}
	if Q != 0 {
		g = Q
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX + 67232
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aX + 102944
	hf = m.G15
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = m.Env.PyErr_Format(m, hg, aX+102398, b+64)
	a = m.M
	goto b
bb:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)))
	cE = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cE {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cE + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bL
	goto ag
br:
	gX = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gX
	ki = m.G1
	if gX == 0 {
		goto bs
	}
	E = bC
	p = b
	F = bE
	G = bF
	H = ki + 2375
	I = bG
	goto a
bt:
	gM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gM {
		goto ao
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gN
	if gN != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if gE != 0 {
		goto ap
	}
	if h != 0 {
		goto bu
	}
	cC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cC + 67339
	kc = m.G43
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	ke = m.Env.PyErr_Format(m, kd, cC+7274, b+16)
	a = m.M
	E = N
	p = b
	F = 0
	G = 576
	H = cC + 2375
	I = O
	goto a
am:
	kb = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(bD)))
	if gL <= 1073741823 {
		goto br
	}
	E = bC
	p = b
	F = bE
	G = bF
	H = kb + 2375
	I = bG
	goto a
aq:
	gF = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[532])))
	cA = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[533])))
	jZ = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, jY, cA, jZ)
	a = m.M
	if aT == 0 {
		goto bv
	}
	gG = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gG {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = gG + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aT
	P = aT
bx:
	j5 = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[534])))
	j6 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(j6)+76))
	if gJ == 0 {
		goto by
	}
	j7 = m.G23
	j8 = m.T0[gJ].(func(*base.Module, int32, int32, int32) int32)(m, P, gI, j7)
	a = m.M
	gK = j8
bz:
	if 0 <= gK {
		goto bt
	}
	bC = N
	bD = P
	bE = h
	bF = 574
	bG = O
	goto am
bd:
	hq = m.G23
	if l == hq {
		goto ar
	}
	hr = m.G24
	if l == hr {
		goto ar
	}
	hs = m.G5
	if l != hs {
		goto bA
	}
ar:
	ht = m.G23
	cN = base.B2i32(l == ht)
bB:
	cO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cO {
		goto as
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cP
	if cP != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
as:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cQ
	if cN != 0 {
		goto bC
	}
	cR = 0
	N = cR
	h = cR
	O = cQ
	gE = 1
	goto aq
bA:
	hu = m.G1
	cL = 0
	cM = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if cL <= cM {
		cN = cM
		goto bB
	}
	cp = cL
	cq = cK
	cr = hu + 2375
	goto ai
bC:
	bN = 0
	cS = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[536])))
	c = Fn10978(m, hv, bN, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	if c == 0 {
		cp = bN
		cq = 551
		cr = cS + 2375
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cT {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cT + 1
bD:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bO
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[537])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	q = m.Env.PyObject_VectorcallMethod(m, hx, b+96, int32(-2147483647), bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cU {
		goto at
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cV
	if cV != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	hy = m.G1
	if q != 0 {
		goto bE
	}
	fv = bO
	fw = hy + 2375
bF:
	au = 0
	z = au
	r = au
	s = fv
	f = c
	aj = 552
	ak = fw
	A = au
	al = au
	t = au
	u = au
	goto c
bE:
	hz = m.G23
	if q == hz {
		goto au
	}
	hA = m.G24
	if q == hA {
		goto au
	}
	hB = m.G5
	if q != hB {
		goto bG
	}
au:
	hC = m.G23
	bP = base.B2i32(q == hC)
bH:
	cY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cY {
		goto av
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cZ
	if cZ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
av:
	if bP != 0 {
		goto bI
	}
	R = 0
D:
	hH = m.G5
	c5 = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < c5 {
		goto bJ
	}
	hI = m.G5
	*(*int32)(unsafe.Add(a, uint32(hI))) = c5 + 1
bJ:
	c6 = b + 100
	a0 = 0
	hJ = m.G5
	j = hJ
	v = a0
	a1 = a0
	a2 = a0
aw:
	hK = m.G5
	if j == hK {
		goto ax
	}
	c7 = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[532])))
	bS = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[533])))
	hM = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, hL, bS, hM)
	a = m.M
	if aD == 0 {
		goto bK
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < c8 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = c8 + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aD
	S = aD
bM:
	hS = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[538])))
	hT = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(hT)+72))
	if dc == 0 {
		goto bN
	}
	hU = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, S, db)
	a = m.M
	n = hU
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	hW = m.G1
	dd = 557
	if n != 0 {
		goto bP
	}
	cl = j
	cm = dd
	cn = hW + 2375
ay:
	aK = cl
	aL = 0
	aM = cm
	aN = cn
f:
	co = 0
	z = aK
	r = co
	s = aL
	f = c
	aj = aM
	ak = aN
	A = v
	al = R
	t = co
	u = co
	goto c
bG:
	hD = m.G1
	cW = 0
	cX = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if cW <= cX {
		bP = cX
		goto bH
	}
	fv = cW
	fw = hD + 2375
	goto bF
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c0 + 1
bQ:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bQ
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[539])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aB = m.Env.PyObject_VectorcallMethod(m, hF, b+96, int32(-2147483647), bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aB
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c1 {
		goto az
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c2
	if c2 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	hG = m.G1
	if aB == 0 {
		aC = 0
		z = aC
		r = aC
		s = bQ
		f = c
		aj = 554
		ak = hG + 2375
		A = aC
		al = 1
		t = aC
		u = aC
		goto c
	}
	bR = 1
	c3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c3 {
		R = bR
		goto D
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c4
	if c4 != 0 {
		R = bR
		goto D
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	R = bR
	goto D
E:
	ck = 0
	z = a3
	r = ck
	s = ci
	f = c
	aj = 559
	ak = cj
	A = v
	al = R
	t = ck
	u = ck
	goto c
F:
	ch = 0
	z = d
	r = ch
	s = cf
	f = c
	aj = 571
	ak = cg
	A = e
	al = R
	t = ch
	u = ch
	goto c
bR:
	bp = 0
	jB = m.G44
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	Fn11025(m, jC, bp, bp, bp)
	a = m.M
	jD = m.G1
	cf = bp
	cg = jD + 2375
	goto F
aA:
	ik = m.G23
	if d == ik {
		goto aB
	}
	il = m.G24
	if d == il {
		goto aB
	}
	im = m.G5
	if d != im {
		goto bS
	}
aB:
	in = m.G23
	dE = base.B2i32(d == in)
bT:
	if dE == 0 {
		N = d
		h = c
		O = v
		gE = base.B2i32(bP == a0)
		goto aq
	}
	ip = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iq = m.G12
	if ip != iq {
		goto bU
	}
	dF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ir = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if dF <= ir>>1 {
		goto bV
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dG
	is = *(*int32)(unsafe.Add(a, uint32(d)+12))
	it = *(*int32)(unsafe.Add(a, uint32(is+dG<<2)))
	e = it
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	iw = m.G1
	if e != 0 {
		goto bW
	}
	cl = d
	cm = 562
	cn = iw + 2375
	goto ay
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	dm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dm {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dm + 1
bX:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dn
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[540])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	a3 = m.Env.PyObject_VectorcallMethod(m, h3, b+96, int32(-2147483647), dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a3
	do = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < do {
		goto aD
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dp
	if dp != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aD:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bU
	h4 = m.G1
	if a3 != 0 {
		goto bY
	}
	aK = j
	aL = bU
	aM = 558
	aN = h4 + 2375
	goto f
bK:
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 == 0 {
		goto aE
	}
	hN = m.G17
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = m.Env.PyErr_GivenExceptionMatches(m, c9, hO)
	a = m.M
	if hP != 0 {
		goto bZ
	}
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = da
	hQ = m.G1
	aK = j
	aL = da
	aM = 557
	aN = hQ + 2375
	goto f
aE:
	bT = Fn10994(m, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bT
	hR = m.G1
	if bT != 0 {
		S = bT
		goto bM
	}
	cl = j
	cm = 557
	cn = hR + 2375
	goto ay
bZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
bN:
	hV = m.Env.PyObject_GetAttr(m, S, db)
	a = m.M
	n = hV
	goto bO
bP:
	de = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < de {
		goto aF
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = df
	if df != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	hX = m.G23
	if n == hX {
		goto aG
	}
	hY = m.G24
	if n == hY {
		goto aG
	}
	hZ = m.G5
	if n != hZ {
		goto b0
	}
aG:
	h0 = m.G23
	di = base.B2i32(n == h0)
b1:
	dj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dj {
		goto aH
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dk
	if dk != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aH:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dl
	if di == dl {
		d = j
		goto aA
	}
	goto ax
b0:
	h1 = m.G1
	dg = 0
	dh = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if dg <= dh {
		di = dh
		goto b1
	}
	aK = j
	aL = dg
	aM = dd
	aN = h1 + 2375
	goto f
bY:
	dq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dq {
		goto aI
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dr
	if dr != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aI:
	ds = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[532])))
	bV = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[533])))
	h6 = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, h5, bV, h6)
	a = m.M
	if aE == 0 {
		goto b2
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dt {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dt + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aE
	T = aE
b4:
	ic = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[538])))
	id = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(id)+76))
	if dx == 0 {
		goto b5
	}
	ie = m.G24
	ig = m.T0[dx].(func(*base.Module, int32, int32, int32) int32)(m, T, dw, ie)
	a = m.M
	dy = ig
b6:
	ij = m.G1
	dz = 0
	if dz <= dy {
		goto b7
	}
	ci = dz
	cj = ij + 2375
	goto E
b2:
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto aJ
	}
	h7 = m.G17
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_GivenExceptionMatches(m, du, h8)
	a = m.M
	if h9 != 0 {
		goto b8
	}
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dv
	ia = m.G1
	ci = dv
	cj = ia + 2375
	goto E
aJ:
	bW = Fn10994(m, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bW
	ib = m.G1
	if bW != 0 {
		T = bW
		goto b4
	}
	ci = bU
	cj = ib + 2375
	goto E
b8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
b5:
	ih = m.G24
	ii = m.Env.PyObject_SetAttr(m, T, dw, ih)
	a = m.M
	dy = ii
	goto b6
b7:
	dA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dA {
		goto aK
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dB
	if dB != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	d = a3
	goto aA
bS:
	io = m.G1
	dC = 0
	dD = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if dC <= dD {
		dE = dD
		goto bT
	}
	aK = d
	aL = dC
	aM = 560
	aN = io + 2375
	goto f
bU:
	iv = Fn11224(m, d)
	a = m.M
	e = iv
	goto aC
bV:
	iu = Fn11223(m, d)
	a = m.M
	e = iu
	goto aC
bW:
	if v == 0 {
		goto G
	}
	dH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dH {
		goto G
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dI
	if dI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	aF = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ix = *(*int32)(unsafe.Add(a, uint32(aF)+92))
	bX = ix
b9:
	U = *(*int32)(unsafe.Add(a, uint32(bX)))
	if U == 0 {
		goto ca
	}
	iy = m.G5
	if U != iy {
		goto cb
	}
ca:
	dJ = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if dJ != 0 {
		bX = dJ
		goto b9
	}
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bY
	dM = bY
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dN {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dN + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	iA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iB = m.G28
	if iA == iB {
		goto ce
	}
	a4 = -2147483648
	J = 0
	a5 = c6
	V = e
H:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	W = Fn10989(m, V, a5, a4, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	if J == b2 {
		goto I
	}
	dS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dS {
		goto I
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dT
	if dT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dU {
		goto aL
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dV
	if dV != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aL:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dW
	iC = m.G1
	if W == dW {
		goto cf
	}
	dX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dX {
		goto aM
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dY
	if dY != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aM:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dZ
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a6 == dZ {
		goto J
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < d0 {
		goto J
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = d1
	if d1 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
J:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d2
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a7 == d2 {
		goto K
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < d3 {
		goto K
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = d4
	if d4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
K:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d5
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a8 == d5 {
		goto L
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < d6 {
		goto L
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = d7
	if d7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	as = a1
	at = a2
g:
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[541])))
	if ju == 0 {
		j = d
		v = e
		a1 = as
		a2 = at
		goto aw
	}
	jv = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[535])))
	jw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(jw)+72))
	if fp == 0 {
		goto cg
	}
	jx = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, g, fo)
	a = m.M
	ah = jx
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ah
	jz = m.G1
	if ah != 0 {
		goto ci
	}
	cf = 0
	cg = jz + 2375
	goto F
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	dK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dK {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dK + 1
cj:
	bZ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bZ
	dL = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < dL {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dL + 1
ck:
	iz = m.Env.PyException_GetTraceback(m, U)
	a = m.M
	dM = iz
	goto cc
ce:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dO {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dO + 1
cl:
	dP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dP {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dP + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	b0 = 1
	b1 = b + 96
	dQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dQ {
		a4 = b0
		J = ao
		a5 = b1
		V = ap
		goto H
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dR
	if dR != 0 {
		a4 = b0
		J = ao
		a5 = b1
		V = ap
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	a4 = b0
	J = ao
	a5 = b1
	V = ap
	goto H
cf:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	iD = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(aF)+88))
	iE = m.G17
	d9 = 568
	if d8 != 0 {
		goto cn
	}
	bk = d9
	bl = iD + 2375
M:
	fd = 0
	fe = bk
	ff = bl
co:
	fg = 0
	ab = fg
	ac = fd
	ad = fe
	ae = ff
	af = fg
	ag = X
d:
	fh = *(*int32)(unsafe.Add(a, uint32(aF)+92))
	bm = *(*int32)(unsafe.Add(a, uint32(fh)))
	js = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(fh))) = js
	bn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bm == 0 {
		goto N
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fi {
		goto N
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fj
	if fj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
N:
	if bo == 0 {
		goto O
	}
	fk = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fk {
		goto O
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fl
	if fl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
O:
	if bn == 0 {
		goto P
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fm {
		goto P
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fn
	if fn != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
P:
	z = d
	r = ab
	s = ac
	f = c
	aj = ad
	ak = ae
	A = e
	al = R
	t = af
	u = ag
	goto c
cn:
	if W != 0 {
		goto cp
	}
	Y = 568
cq:
	if W != 0 {
		goto cr
	}
	Z = iC + 2375
cs:
	aa = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	K = *(*int32)(unsafe.Add(a, uint32(iE)))
	if aa == K {
		goto Q
	}
	iF = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(iF)+84))
	if ea&67108864 == 0 {
		goto ct
	}
	iG = Fn11127(m, aa, K)
	a = m.M
	b6 = iG
aN:
	if b6 == 0 {
		goto aO
	}
Q:
	b7 = m.G1
	Fn10991(m, b7+67215, Y, Z)
	a = m.M
	Fn11120(m, aF, b+116, b+104, b+124)
	a = m.M
	iP = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[532])))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[542])))
	iQ = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, iP, b8, iQ)
	a = m.M
	if aG == 0 {
		goto cu
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ef {
		w = aG
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ef + 1
	w = aG
aP:
	iW = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[543])))
	iX = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(iX)+72))
	if ej == 0 {
		goto cv
	}
	iY = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, w, ei)
	a = m.M
	i = iY
cw:
	i0 = m.G1
	aq = 570
	if i != 0 {
		goto cx
	}
	fd = w
	fe = aq
	ff = i0 + 2375
	goto co
cp:
	Y = a2
	goto cq
cr:
	Z = a1
	goto cs
aO:
	ce = 0
	ab = ce
	ac = ce
	ad = Y
	ae = Z
	af = ce
	ag = X
	goto d
ct:
	iH = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+84))
	if -1 < iI {
		goto h
	}
	if -1 < ea {
		goto h
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(aa)+84))
	if iJ&1073741824 == 0 {
		goto h
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(K)+87)))
	if iK&64 == 0 {
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)+172))
	if b3 == 0 {
		goto cy
	}
	iL = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	if 1 <= eb {
		goto cz
	}
	bk = d9
	bl = iL + 2375
	goto M
h:
	iO = m.Env.PyErr_GivenExceptionMatches(m, aa, K)
	a = m.M
	b6 = iO
	goto aN
cy:
	b5 = aa
cA:
	if b5 == 0 {
		goto cB
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b5)+128))
	if ee != K {
		b5 = ee
		goto cA
	}
	goto Q
cz:
	ec = eb
	b4 = b3 + 16
cC:
	iM = *(*int32)(unsafe.Add(a, uint32(b4)))
	if iM == K {
		goto Q
	}
	ed = ec + -1
	if ed != 0 {
		ec = ed
		b4 = b4 + 4
		goto cC
	}
	goto aO
cB:
	iN = m.G20
	b6 = base.B2i32(K == iN)
	goto aN
cu:
	eg = m.Env.PyErr_Occurred(m)
	a = m.M
	if eg == 0 {
		goto aQ
	}
	iR = m.G1
	iS = m.G17
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = m.Env.PyErr_GivenExceptionMatches(m, eg, iT)
	a = m.M
	if iU != 0 {
		goto cD
	}
	bk = 570
	bl = iR + 2375
	goto M
aQ:
	iV = m.G1
	eh = Fn10994(m, b8)
	a = m.M
	if eh != 0 {
		w = eh
		goto aP
	}
	bk = 570
	bl = iV + 2375
	goto M
cD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aQ
cv:
	iZ = m.Env.PyObject_GetAttr(m, w, ei)
	a = m.M
	i = iZ
	goto cw
cx:
	ek = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ek {
		goto aR
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = el
	if el != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aR:
	em = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[532])))
	b9 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[542])))
	i2 = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, i1, b9, i2)
	a = m.M
	if aH == 0 {
		goto cE
	}
	en = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < en {
		x = aH
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = en + 1
	x = aH
aS:
	i8 = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[544])))
	i9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	et = *(*int32)(unsafe.Add(a, uint32(i9)+72))
	if et == 0 {
		goto cF
	}
	ja = m.T0[et].(func(*base.Module, int32, int32) int32)(m, x, es)
	a = m.M
	y = ja
cG:
	jc = m.G1
	if y != 0 {
		goto cH
	}
	bh = x
	bi = jc + 2375
	bj = X
R:
	ab = bh
	ac = 0
	ad = aq
	ae = bi
	af = i
	ag = bj
	goto d
cE:
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto aT
	}
	i3 = m.G1
	i4 = m.G17
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = m.Env.PyErr_GivenExceptionMatches(m, eo, i5)
	a = m.M
	if i6 != 0 {
		goto cI
	}
	eq = i3 + 2375
cJ:
	er = 0
	ab = er
	ac = er
	ad = aq
	ae = eq
	af = i
	ag = X
	goto d
aT:
	i7 = m.G1
	ep = Fn10994(m, b9)
	a = m.M
	if ep != 0 {
		x = ep
		goto aS
	}
	eq = i7 + 2375
	goto cJ
cI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aT
cF:
	jb = m.Env.PyObject_GetAttr(m, x, es)
	a = m.M
	y = jb
	goto cG
cH:
	eu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eu {
		goto aU
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ev
	if ev != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aU:
	jd = *(*int32)(unsafe.Add(a, uint32(y)+4))
	je = m.G28
	if jd == je {
		goto cK
	}
	ar = 0
	eA = -2147483648
	aI = y
	eB = c6
cL:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
	o = Fn10989(m, aI, eB, eA, cc)
	a = m.M
	if ar == cc {
		goto S
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eC {
		goto S
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eD
	if eD != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
S:
	eE = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eE {
		goto aV
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eF
	if eF != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aV:
	jf = m.G1
	aJ = 0
	if o != 0 {
		goto cM
	}
	eG = 0
	ab = aJ
	ac = eG
	ad = aq
	ae = jf + 2375
	af = i
	ag = eG
	goto d
cK:
	ca = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ew {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = ew + 1
cN:
	ex = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ex {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = ex + 1
cO:
	ey = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ey {
		goto aW
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ez
	if ez != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aW:
	ar = cb
	eA = 1
	aI = ca
	eB = b + 96
	goto cL
cM:
	jg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jh = m.G29
	if jg != jh {
		goto cP
	}
	eH = *(*int32)(unsafe.Add(a, uint32(o)))
	if eH <= 1073741823 {
		goto cQ
	}
	k = o
T:
	jk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(jk)+64))
	if eL == 0 {
		goto cR
	}
	eM = m.G1
	jl = m.Env.Py_EnterRecursiveCall(m, eM+10679)
	a = m.M
	if jl == 0 {
		goto cS
	}
	bh = aJ
	bi = eM + 2375
	bj = k
	goto R
aX:
	if 1073741823 < cd {
		k = a9
		goto T
	}
	eK = cd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eK
	if eK != 0 {
		k = a9
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	k = a9
	goto T
cP:
	ji = m.G1
	eJ = m.Env.PySequence_Tuple(m, o)
	a = m.M
	if eJ != 0 {
		goto cT
	}
	ab = aJ
	ac = o
	ad = aq
	ae = ji + 2375
	af = i
	ag = 0
	goto d
cQ:
	eI = eH + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = eI
	cd = eI
	a9 = o
	goto aX
cT:
	jj = *(*int32)(unsafe.Add(a, uint32(o)))
	cd = jj
	a9 = eJ
	goto aX
cU:
	fc = m.G1
	jq = m.G16
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	m.Env.PyErr_SetString(m, jr, fc+42561)
	a = m.M
	bh = aJ
	bi = fc + 2375
	bj = k
	goto R
aY:
	eQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eQ {
		goto aZ
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eR
	if eR != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aZ:
	eS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eS {
		goto a0
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eT
	if eT != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a0:
	eU = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eU {
		goto a1
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eV
	if eV != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
a1:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bb == 0 {
		goto U
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eW {
		goto U
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eX
	if eX != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
U:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eY
	bc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bc == eY {
		goto V
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eZ {
		goto V
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e0
	if e0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
V:
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e1
	bd = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bd == e1 {
		goto W
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < e2 {
		goto W
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = e3
	if e3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
W:
	e4 = *(*int32)(unsafe.Add(a, uint32(aF)+92))
	be = *(*int32)(unsafe.Add(a, uint32(e4)))
	jp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(e4))) = jp
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e5
	bf = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if be == e5 {
		goto X
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < e6 {
		goto X
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = e7
	if e7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
X:
	if bg == 0 {
		goto Y
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < e8 {
		goto Y
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = e9
	if e9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
Y:
	if bf == 0 {
		as = Z
		at = Y
		goto g
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fa {
		as = Z
		at = Y
		goto g
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fb
	if fb != 0 {
		as = Z
		at = Y
		goto g
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	as = Z
	at = Y
	goto g
cR:
	jo = m.G1
	eO = 0
	eP = m.Env.PyObject_Call(m, i, k, eO)
	a = m.M
	if eP != 0 {
		ba = eP
		goto aY
	}
	ab = 0
	ac = eO
	ad = aq
	ae = jo + 2375
	af = i
	ag = k
	goto d
cS:
	eN = m.T0[eL].(func(*base.Module, int32, int32, int32) int32)(m, i, k, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eN != 0 {
		ba = eN
		goto aY
	}
	jm = m.G1
	jn = m.Env.PyErr_Occurred(m)
	a = m.M
	if jn == 0 {
		goto cU
	}
	bh = aJ
	bi = jm + 2375
	bj = k
	goto R
cg:
	jy = m.Env.PyObject_GetAttr(m, g, fo)
	a = m.M
	ah = jy
	goto ch
ci:
	jA = m.G1
	fq = 0
	fr = m.Env.PySequence_Contains(m, ah, e)
	a = m.M
	if !(fq <= fr) {
		cf = fq
		cg = jA + 2375
		goto F
	}
	fs = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fs {
		goto a2
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ft
	if ft != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a2:
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fu
	if fr == fu {
		j = d
		v = e
		a1 = as
		a2 = at
		goto aw
	}
	goto bR
bf:
	ct = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < fR {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = fR + 1
cV:
	aO = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if aO != 0 {
		goto cW
	}
	cu = 0
a3:
	C = cu
	D = ct
	cv = B
	goto bg
cW:
	fS = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fS {
		cu = aO
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = fS + 1
	cu = aO
	goto a3
aj:
	aR = gn
	aS = 574
	goto q
bh:
	fW = m.Env.PyErr_Occurred(m)
	a = m.M
	if fW == 0 {
		goto a4
	}
	jH = m.G17
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	jJ = m.Env.PyErr_GivenExceptionMatches(m, fW, jI)
	a = m.M
	if jJ != 0 {
		goto cX
	}
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fX
	gn = fX
	goto aj
a4:
	cx = Fn10994(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cx
	if cx != 0 {
		L = cx
		goto bj
	}
	aR = 0
	aS = 574
	goto q
cX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a4
bk:
	jO = m.G23
	jP = m.Env.PyObject_SetAttr(m, L, fY, jO)
	a = m.M
	f0 = jP
	goto bl
al:
	ga = *(*int32)(unsafe.Add(a, uint32(av)+92))
	bu = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = cv
	if bu == 0 {
		goto Z
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gb {
		goto Z
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gc
	if gc != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
Z:
	if D == 0 {
		goto aa
	}
	gd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gd {
		goto aa
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ge
	if ge != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aa:
	if C == 0 {
		goto ab
	}
	gf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gf {
		goto ab
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gg
	if gg != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ab:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bw == 0 {
		goto a5
	}
	jV = *(*int32)(unsafe.Add(a, uint32(bw)+20))
	if jV == aw {
		goto a5
	}
	jW = m.Env.PyException_SetTraceback(m, bw, aw)
	a = m.M
a5:
	bx = *(*int32)(unsafe.Add(a, uint32(av)+88))
	*(*int32)(unsafe.Add(a, uint32(av)+88)) = bw
	if bx == 0 {
		goto ac
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gh {
		goto ac
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gi
	if gi != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ac:
	if bv == 0 {
		goto ad
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gj {
		goto ad
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gk
	if gk != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ad:
	if aw == 0 {
		goto ae
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gl {
		goto ae
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gm
	if gm != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ae:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cz
	E = z
	p = b
	F = f
	G = aj
	H = ak
	I = A
	goto a
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	f5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f5 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = f5 + 1
cY:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cy
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[545])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	aQ = m.Env.PyObject_VectorcallMethod(m, jU, b+96, int32(-2147483647), cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aQ
	f6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f6 {
		goto a6
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f7
	if f7 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if aQ == 0 {
		aR = cy
		aS = 576
		goto q
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < f8 {
		goto a7
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = f9
	if f9 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto al
bv:
	gH = m.Env.PyErr_Occurred(m)
	a = m.M
	if gH == 0 {
		goto a8
	}
	j0 = m.G17
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	j2 = m.Env.PyErr_GivenExceptionMatches(m, gH, j1)
	a = m.M
	if j2 != 0 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	j3 = m.G1
	E = N
	p = b
	F = h
	G = 574
	H = j3 + 2375
	I = O
	goto a
a8:
	cB = Fn10994(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cB
	j4 = m.G1
	if cB != 0 {
		P = cB
		goto bx
	}
	E = N
	p = b
	F = h
	G = 574
	H = j4 + 2375
	I = O
	goto a
cZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a8
by:
	j9 = m.G23
	ka = m.Env.PyObject_SetAttr(m, P, gI, j9)
	a = m.M
	gK = ka
	goto bz
ap:
	gU = m.G5
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < gV {
		ax = N
		ay = gU
		am = b
		az = h
		aA = O
		goto an
	}
	gW = m.G5
	*(*int32)(unsafe.Add(a, uint32(gW))) = gV + 1
	ax = N
	ay = gW
	am = b
	az = h
	aA = O
	goto an
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	gO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gO {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gO + 1
c0:
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gP
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[545])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	aU = m.Env.PyObject_VectorcallMethod(m, kg, b+96, int32(-2147483647), gP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aU
	gQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gQ {
		goto a9
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gR
	if gR != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	kh = m.G1
	if aU == 0 {
		E = N
		p = b
		F = h
		G = 576
		H = kh + 2375
		I = O
		goto a
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gS {
		goto ba
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gT
	if gT != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto ap
bs:
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	kj = m.G1
	E = bC
	p = b
	F = bE
	G = bF
	H = kj + 2375
	I = bG
	goto a
}
