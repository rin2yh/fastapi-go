//go:build !arm64 && !amd64

package p38

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p37"
	"unsafe"
)

func Fn791(m *base.Module, l0 int32) int32 {
	a := m.M
	var gJ, b, gK, cf, gL, gM, gN, cg, ch, aR, ba, ci, cj, ck, cl, cm int32
	var cn, bb, gO, gP, gQ, gR, bc, co, bd, cp, gS, cq, be, gT, cr, gU int32
	var cs, ct, cu, cv, cw, cx, cy, bf, n, aS, cz, cA, bg, gV, gW, ad int32
	var aT, s, gX, gY, cB, cC, gZ, cD, cE, bh, aL, g0, g1, bi, aU, bj int32
	var bk, aV, aW, bl, aX, bm, bn, g2, g3, cF, cG, aY, g4, aZ, cH, cI int32
	var g5, cJ, cK, cL, bo, g6, g7, g8, cM, g9, ha, bp, hb, hc, hd, he int32
	var bq, hf, hg, cN, hh, hi, br, hj, hk, hl, t, cO, hm, cP, ae, hn int32
	var ho, hp, cQ, cR, cS, cT, bs, hq, j, hr, hs, u, cU, ht, cV, af int32
	var hu, hv, hw, cW, cX, cY, cZ, bt, hx, hy, hz, v, c0, hA, c1, ag int32
	var hB, hC, hD, c2, c3, c4, c5, bu, hE, hF, hG, w, c6, hH, c7, ah int32
	var hI, hJ, hK, c8, c9, da, db, bv, hL, hM, hN, x, dc, hO, dd, ai int32
	var hP, hQ, hR, de, df, dg, dh, bw, hS, hT, hU, y, di, hV, dj, aj int32
	var hW, hX, hY, dk, dl, dm, dn, bx, hZ, h0, h1, z, do, h2, dp, ak int32
	var h3, h4, h5, dq, dr, ds, dt, by, h6, h7, h8, A, du, h9, dv, al int32
	var ia, ib, ic, dw, dx, dy, dz, bz, id, ie, ig, B, dA, ih, dB, am int32
	var ii, ij, ik, dC, dD, dE, dF, bA, il, im, in, C, dG, io, dH, an int32
	var ip, iq, ir, dI, dJ, dK, dL, bB, is, it, iu, D, dM, iv, dN, ao int32
	var iw, ix, iy, dO, dP, dQ, dR, bC, iz, iA, iB, E, dS, iC, dT, ap int32
	var iD, iE, iF, dU, dV, dW, dX, bD, iG, iH, iI, F, dY, iJ, dZ, aq int32
	var iK, iL, iM, d0, d1, d2, d3, bE, iN, iO, iP, G, d4, iQ, d5, ar int32
	var iR, iS, iT, d6, d7, d8, d9, bF, iU, iV, iW, H, ea, iX, eb, as int32
	var iY, iZ, i0, ec, ed, ee, ef, bG, i1, i2, i3, I, eg, i4, eh, at int32
	var i5, i6, i7, ei, ej, ek, el, bH, i8, i9, ja, J, em, jb, en, au int32
	var jc, jd, je, eo, ep, eq, er, bI, jf, jg, jh, K, es, ji, et, av int32
	var jj, jk, jl, eu, ev, ew, ex, bJ, jm, jn, jo, L, ey, jp, ez, aw int32
	var jq, jr, js, eA, eB, eC, eD, bK, jt, ju, jv, N, eE, jw, eF, ax int32
	var jx, jy, jz, eG, eH, eI, eJ, bL, jA, jB, jC, O, eK, jD, eL, ay int32
	var jE, jF, jG, eM, eN, eO, eP, bM, jH, jI, jJ, P, eQ, jK, eR, az int32
	var jL, jM, jN, eS, eT, eU, eV, bN, jO, jP, jQ, Q, eW, jR, eX, aA int32
	var jS, jT, jU, eY, eZ, e0, e1, bO, jV, jW, jX, R, e2, jY, e3, aB int32
	var jZ, j0, j1, e4, e5, e6, e7, bP, j2, j3, j4, S, e8, j5, e9, aC int32
	var j6, j7, j8, fa, fb, fc, fd, bQ, j9, ka, kb, T, fe, kc, ff, aD int32
	var kd, ke, kf, fg, fh, fi, fj, bR, kg, kh, ki, U, fk, kj, fl, aE int32
	var kk, kl, km, fm, fn, fo, fp, bS, kn, ko, kp, V, fq, kq, fr, aF int32
	var kr, ks, kt, fs, ft, fu, fv, bT, ku, kv, kw, W, fw, kx, fx, aG int32
	var ky, kz, kA, fy, fz, fA, fB, bU, kB, kC, kD, X, fC, kE, fD, aH int32
	var kF, kG, kH, fE, fF, fG, fH, aI, fI, fJ, kI, kJ, kK, fK, fL, h int32
	var i, e, g, f, fM, fN, a0, fO, fP, fQ, kL, kM, kN, bV, bW, fR int32
	var fS, d, c, kO, kP, kQ, kR, kS, aM, aN, kT, a1, fT, kU, a2, bX int32
	var aO, bY, bZ, b0, kV, kW, kX, kY, kZ, fU, fV, b1, fW, k0, a3, fX int32
	var p, b2, Y, fY, o, fZ, f0, b3, f1, f2, f3, f4, f5, f6, k1, k2 int32
	var f7, f8, f9, aJ, aK, k, a4, ga, gb, gc, gd, ge, gf, k3, Z, a5 int32
	var gg, gh, k4, q, gi, k5, a6, b4, aP, b5, b6, b7, k6, gj, gk, aQ int32
	var b8, k7, b9, gl, gm, gn, aa, k8, k9, gp, ca, cb, la, r, a7, cc int32
	var a8, gq, gr, cd, ab, gs, gt, gu, gv, gw, lb, lc, gx, ld, gy, gz int32
	var l, le, lf, gA, ac, lg, gB, gC, gD, gE, gF, lh, a9, li, gG, gH int32
	var lj, lk, gI, ce int32
	var ll, lm, ln, lo, lp int64
	_, _, _ = gS, k2, lg
	gJ = m.G0
	b = gJ - 240
	m.G0 = b
	gK = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[0])))
	if cf == 0 {
		goto aH
	}
	if cf != l0 {
		goto aI
	}
	ce = 0
o:
	m.G0 = b + 240
	return ce
aH:
	cg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cg {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cg + 1
aJ:
	ch = m.G1
	*(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[0]))) = l0
	aR = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[1]))) = aR
	ba = 0
	if aR != 0 {
		goto aK
	}
	d = ba
	c = 1
a:
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[0])))
	if kP == 0 {
		goto aL
	}
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[1])))
	if d^1|base.B2i32(kR == 0) != 0 {
		goto e
	}
	kS = m.G1
	aM = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[2])))
	if aN == 0 {
		goto h
	}
	kT = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[3])))
	if a1 < 1 {
		goto p
	}
	fT = a1 + -1
	kU = *(*int32)(unsafe.Add(a, uint32(aN+fT<<3)+4))
	if kU < c {
		goto h
	}
	if a1 == 1 {
		goto p
	}
	a2 = 0
	bX = fT
aM:
	aO = int32(uint32(bX-a2)>>1) + a2
	bY = *(*int32)(unsafe.Add(a, uint32(aN+aO<<3)+4))
	if c < bY {
		bZ = a2
		b0 = aO
		goto aN
	}
	if c <= bY {
		b1 = aO
		goto aO
	}
	bZ = aO + 1
	b0 = bX
aN:
	if bZ < b0 {
		a2 = bZ
		bX = b0
		goto aM
	}
	fU = aO
	fV = bY
aP:
	b1 = fU + base.B2i32(fV < c)
aO:
	if a1 <= b1 {
		goto h
	}
	fW = aN + b1<<3
	k0 = *(*int32)(unsafe.Add(a, uint32(fW)+4))
	if k0 != c {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(fW)))
	fX = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fX {
		l = a3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = fX + 1
	l = a3
d:
	le = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[1])))
	gA = 0
	ac = m.Env.PyFrame_New(m, aM, l, lf, gA)
	a = m.M
	if ac == gA {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = c
	lg = m.Env.PyTraceBack_Here(m, ac)
	a = m.M
aQ:
	gB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gB {
		goto q
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gC
	if gC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if ac == 0 {
		goto e
	}
	gD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gD {
		goto e
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gE
	if gE != 0 {
		goto e
	}
	gF = ac
aR:
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
e:
	lh = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[0])))
	if a9 == 0 {
		goto f
	}
	li = m.G1
	*(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[0]))) = 0
	gG = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gG {
		goto f
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gH
	if gH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
f:
	lj = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[0])))
	if lk != 0 {
		goto aS
	}
	gI = -1
aT:
	ce = gI
	goto o
aI:
	gL = m.G1
	gM = m.G6
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	m.Env.PyErr_SetString(m, gN, gL+88173)
	a = m.M
	ce = -1
	goto o
aK:
	ci = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ci {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ci + 1
aU:
	cj = m.G1
	ck = m.Env.PyImport_AddModuleRef(m, cj+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[4]))) = ck
	if ck == 0 {
		d = ba
		c = 1
		goto a
	}
	cl = m.G1
	cm = m.Env.PyImport_AddModuleRef(m, cl+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[5]))) = cm
	if cm == 0 {
		d = ba
		c = 1
		goto a
	}
	cn = 0
	bb = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[0])))
	gP = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[4])))
	gQ = m.Env.PyObject_SetAttrString(m, gO, bb+76223, gP)
	a = m.M
	if !(cn <= gQ) {
		d = cn
		c = 1
		goto a
	}
	gR = m.G7
	bc = *(*int32)(unsafe.Add(a, uint32(gR)))
	if bc&-65536 == 51314688 {
		goto aV
	}
	co = 16
	*(*int32)(unsafe.Add(a, uint32(b+co))) = int32(uint32(bc) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+20))) = int32(uint32(bc)>>(uint(co)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b))) = 64424509443
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd + 13244
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bd + 49329
	cp = b + 32
	gS = m.Env.PyOS_snprintf(m, cp, int32(200), bd+66380, b)
	a = m.M
	cq = 1
	be = 0
	gT = m.Env.PyErr_WarnEx(m, be, cp, cq)
	a = m.M
	if gT < be {
		d = be
		c = cq
		goto a
	}
aV:
	cr = 0
	gU = m.G1
	cs = m.Env.PyTuple_New(m, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[6]))) = cs
	if cs == 0 {
		d = cr
		c = 1
		goto a
	}
	ct = 0
	cu = m.G1
	cv = m.Env.PyBytes_FromStringAndSize(m, cu+95378, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[7]))) = cv
	if cv == 0 {
		d = ct
		c = 1
		goto a
	}
	cw = 0
	cx = m.G1
	cy = m.Env.PyUnicode_FromStringAndSize(m, cx+95378, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[8]))) = cy
	if cy == 0 {
		d = cw
		c = 1
		goto a
	}
	bf = 0
	n = m.Env.PyBytes_FromStringAndSize(m, bf, int32(792))
	a = m.M
	if n == bf {
		d = bf
		c = 1
		goto a
	}
	aS = n + 16
	cz = 0
	cA = cz
	bg = cz
aW:
	gV = m.G1
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(gV+116416+bg))))
	ad = cA
	aT = gW | 65280
	s = bg + 1
aX:
	if aT&1 == 0 {
		goto aY
	}
	gX = m.G1
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(gX+116416+s))))
	*(*uint8)(unsafe.Add(a, uint32(aS+ad))) = uint8(gY)
	cB = 1
	aV = ad + cB
	aW = s + cB
aZ:
	if 792 <= uint32(aV) {
		goto a0
	}
	if aT&512 == 0 {
		cA = aV
		bg = aW
		goto aW
	}
	ad = aV
	aT = int32(uint32(aT) >> 1)
	s = aW
	goto aX
a0:
	if aW != 515 {
		goto a1
	}
	bl = 0
	aX = bl
	bm = bl
	bn = bl
a2:
	g2 = m.G1
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(g2+116240+aX))))
	cF = g3 & 63
	cG = 0
	aY = m.Env.PyUnicode_DecodeUTF8(m, aS+bm, cF, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aY
	if aY == cG {
		aZ = aY
		goto r
	}
	if uint32(bn) < 4 {
		aZ = aY
		goto r
	}
	m.Env.PyUnicode_InternInPlace(m, b+32)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aZ = g4
r:
	if aZ != 0 {
		goto a3
	}
	cH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cH {
		goto i
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cI
	if cI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	d = 0
	c = 1
	goto a
aY:
	cC = s + 2
	gZ = m.G1
	cD = gZ + 116416 + s
	cE = int32(*(*int8)(unsafe.Add(a, uint32(cD))))
	bh = cE & 255
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(cD+1))))
	if cE <= -1 {
		goto a4
	}
	bi = cC
	aU = aL
	bj = bh
s:
	bk = aU + 3
	if bk == 0 {
		goto a5
	}
	base.MemoryCopy(m, aS+ad, aS+(ad-(bj+aU))+-3, bk)
a5:
	aV = bk + ad
	aW = bi
	goto aZ
a4:
	if !(base.I32_extend8_s(aL) < 0) {
		bi = cC
		aU = aL & 31
		bj = aL<<2&384 + bh
		goto s
	}
	g0 = m.G1
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(g0+116416+s+2))))
	bi = s + 3
	aU = g1
	bj = aL<<7&16256 + bh
	goto s
a1:
	kL = m.G1
	kM = m.G6
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	m.Env.PyErr_SetString(m, kN, kL+64509)
	a = m.M
	bV = 0
	bW = 1
	fR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fR {
		d = bV
		c = bW
		goto a
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fS
	if fS != 0 {
		d = bV
		c = bW
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	d = bV
	c = bW
	goto a
a6:
	cK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cK {
		goto t
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cL
	if cL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	bo = 24
a7:
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6+818692+bo)))
	g8 = m.Env.PyObject_Hash(m, g7)
	a = m.M
	if g8 == -1 {
		goto i
	}
	cM = bo + 4
	if cM != 196 {
		bo = cM
		goto a7
	}
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[9])))
	if ha == 0 {
		goto a8
	}
	bp = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[0])))
	hc = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[10])))
	hd = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[11])))
	he = m.Env.PyObject_SetAttr(m, hb, hc, hd)
	a = m.M
	if he < 0 {
		goto g
	}
a8:
	bq = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bq == 0 {
		goto g
	}
	hf = m.G1
	hg = m.Env.PyDict_GetItemString(m, bq, hf+13244)
	a = m.M
	if hg != 0 {
		goto a9
	}
	cN = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[0])))
	hi = m.Env.PyDict_SetItemString(m, bq, cN+13244, hh)
	a = m.M
	if hi < 0 {
		goto g
	}
a9:
	br = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[13])))
	hl = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[14])))
	t = Fn792(m, hk, b+32, hl)
	a = m.M
	if t == 0 {
		goto g
	}
	cO = 1
	hm = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[12])))
	ae = Fn793(m, t, cP)
	a = m.M
	if ae == 0 {
		h = cO
		i = t
		goto c
	}
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[1])))
	hp = m.Env.PyDict_SetItem(m, ho, cP, ae)
	a = m.M
	if hp < 0 {
		e = cO
		g = t
		f = ae
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cQ {
		goto u
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cR
	if cR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
u:
	cS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cS {
		goto v
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cT
	if cT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	bs = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hq
	j = 1
	hr = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[13])))
	hs = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[14])))
	u = Fn792(m, hr, b+32, hs)
	a = m.M
	if u != 0 {
		goto ba
	}
	d = j
	c = 2
	goto a
a3:
	g5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(g5+818692+aX+24))) = aZ
	cJ = bn + 1
	if cJ != 43 {
		aX = aX + 4
		bm = bm + cF
		bn = cJ
		goto a2
	}
	goto a6
g:
	fQ = 1
	d = fQ
	c = fQ
	goto a
b:
	fM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fM {
		goto w
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fN
	if fN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	a0 = 1
	if f == 0 {
		d = a0
		c = e
		goto a
	}
	fO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fO {
		d = a0
		c = e
		goto a
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fP
	if fP != 0 {
		d = a0
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = a0
	c = e
	goto a
c:
	e = h
	g = i
	f = 0
	goto b
ba:
	cU = 2
	ht = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[15])))
	af = Fn793(m, u, cV)
	a = m.M
	if af == 0 {
		h = cU
		i = u
		goto c
	}
	hu = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[1])))
	hw = m.Env.PyDict_SetItem(m, hv, cV, af)
	a = m.M
	if hw < 0 {
		e = cU
		g = u
		f = af
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cW {
		goto x
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cX
	if cX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
x:
	cY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cY {
		goto y
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cZ
	if cZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	bt = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[13])))
	hz = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[14])))
	v = Fn792(m, hy, b+32, hz)
	a = m.M
	if v == 0 {
		d = j
		c = 3
		goto a
	}
	c0 = 3
	hA = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[16])))
	ag = Fn793(m, v, c1)
	a = m.M
	if ag == 0 {
		h = c0
		i = v
		goto c
	}
	hB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[1])))
	hD = m.Env.PyDict_SetItem(m, hC, c1, ag)
	a = m.M
	if hD < 0 {
		e = c0
		g = v
		f = ag
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c2 {
		goto z
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c3
	if c3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
z:
	c4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c4 {
		goto A
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c5
	if c5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	bu = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[13])))
	hG = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[14])))
	w = Fn792(m, hF, b+32, hG)
	a = m.M
	if w == 0 {
		d = j
		c = 4
		goto a
	}
	c6 = 4
	hH = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[17])))
	ah = Fn793(m, w, c7)
	a = m.M
	if ah == 0 {
		h = c6
		i = w
		goto c
	}
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[1])))
	hK = m.Env.PyDict_SetItem(m, hJ, c7, ah)
	a = m.M
	if hK < 0 {
		e = c6
		g = w
		f = ah
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c8 {
		goto B
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c9
	if c9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
B:
	da = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < da {
		goto C
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = db
	if db != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
C:
	bv = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[13])))
	hN = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[14])))
	x = Fn792(m, hM, b+32, hN)
	a = m.M
	if x == 0 {
		d = j
		c = 7
		goto a
	}
	dc = 7
	hO = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[18])))
	ai = Fn793(m, x, dd)
	a = m.M
	if ai == 0 {
		h = dc
		i = x
		goto c
	}
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[1])))
	hR = m.Env.PyDict_SetItem(m, hQ, dd, ai)
	a = m.M
	if hR < 0 {
		e = dc
		g = x
		f = ai
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < de {
		goto D
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = df
	if df != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
D:
	dg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dg {
		goto E
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dh
	if dh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	bw = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[13])))
	hU = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[14])))
	y = Fn792(m, hT, b+32, hU)
	a = m.M
	if y == 0 {
		d = j
		c = 8
		goto a
	}
	di = 8
	hV = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[19])))
	aj = Fn793(m, y, dj)
	a = m.M
	if aj == 0 {
		h = di
		i = y
		goto c
	}
	hW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[1])))
	hY = m.Env.PyDict_SetItem(m, hX, dj, aj)
	a = m.M
	if hY < 0 {
		e = di
		g = y
		f = aj
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dk {
		goto F
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dl
	if dl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
F:
	dm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dm {
		goto G
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dn
	if dn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	bx = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[13])))
	h1 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[14])))
	z = Fn792(m, h0, b+32, h1)
	a = m.M
	if z == 0 {
		d = j
		c = 11
		goto a
	}
	do = 11
	h2 = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[20])))
	ak = Fn793(m, z, dp)
	a = m.M
	if ak == 0 {
		h = do
		i = z
		goto c
	}
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[1])))
	h5 = m.Env.PyDict_SetItem(m, h4, dp, ak)
	a = m.M
	if h5 < 0 {
		e = do
		g = z
		f = ak
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dq {
		goto H
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dr
	if dr != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
H:
	ds = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ds {
		goto I
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dt
	if dt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	by = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[13])))
	h8 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[14])))
	A = Fn792(m, h7, b+32, h8)
	a = m.M
	if A == 0 {
		d = j
		c = 12
		goto a
	}
	du = 12
	h9 = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[21])))
	al = Fn793(m, A, dv)
	a = m.M
	if al == 0 {
		h = du
		i = A
		goto c
	}
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[1])))
	ic = m.Env.PyDict_SetItem(m, ib, dv, al)
	a = m.M
	if ic < 0 {
		e = du
		g = A
		f = al
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dw {
		goto J
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dx
	if dx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
J:
	dy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dy {
		goto K
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dz
	if dz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
K:
	bz = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[13])))
	ig = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[14])))
	B = Fn792(m, ie, b+32, ig)
	a = m.M
	if B == 0 {
		d = j
		c = 13
		goto a
	}
	dA = 13
	ih = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[22])))
	am = Fn793(m, B, dB)
	a = m.M
	if am == 0 {
		h = dA
		i = B
		goto c
	}
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[1])))
	ik = m.Env.PyDict_SetItem(m, ij, dB, am)
	a = m.M
	if ik < 0 {
		e = dA
		g = B
		f = am
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dC {
		goto L
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dD
	if dD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
L:
	dE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dE {
		goto M
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dF
	if dF != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
M:
	bA = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = il
	im = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[13])))
	in = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[14])))
	C = Fn792(m, im, b+32, in)
	a = m.M
	if C == 0 {
		d = j
		c = 16
		goto a
	}
	dG = 16
	io = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[23])))
	an = Fn793(m, C, dH)
	a = m.M
	if an == 0 {
		h = dG
		i = C
		goto c
	}
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[1])))
	ir = m.Env.PyDict_SetItem(m, iq, dH, an)
	a = m.M
	if ir < 0 {
		e = dG
		g = C
		f = an
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dI {
		goto N
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dJ
	if dJ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
N:
	dK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dK {
		goto O
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dL
	if dL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	bB = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = is
	it = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[13])))
	iu = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[14])))
	D = Fn792(m, it, b+32, iu)
	a = m.M
	if D == 0 {
		d = j
		c = 19
		goto a
	}
	dM = 19
	iv = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[24])))
	ao = Fn793(m, D, dN)
	a = m.M
	if ao == 0 {
		h = dM
		i = D
		goto c
	}
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[1])))
	iy = m.Env.PyDict_SetItem(m, ix, dN, ao)
	a = m.M
	if iy < 0 {
		e = dM
		g = D
		f = ao
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dO {
		goto P
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dP
	if dP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
P:
	dQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dQ {
		goto Q
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dR
	if dR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	bC = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[13])))
	iB = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[14])))
	E = Fn792(m, iA, b+32, iB)
	a = m.M
	if E == 0 {
		d = j
		c = 20
		goto a
	}
	dS = 20
	iC = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[25])))
	ap = Fn793(m, E, dT)
	a = m.M
	if ap == 0 {
		h = dS
		i = E
		goto c
	}
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[1])))
	iF = m.Env.PyDict_SetItem(m, iE, dT, ap)
	a = m.M
	if iF < 0 {
		e = dS
		g = E
		f = ap
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dU {
		goto R
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dV
	if dV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
R:
	dW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dW {
		goto S
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dX
	if dX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
S:
	bD = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[13])))
	iI = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[14])))
	F = Fn792(m, iH, b+32, iI)
	a = m.M
	if F == 0 {
		d = j
		c = 21
		goto a
	}
	dY = 21
	iJ = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[26])))
	aq = Fn793(m, F, dZ)
	a = m.M
	if aq == 0 {
		h = dY
		i = F
		goto c
	}
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[1])))
	iM = m.Env.PyDict_SetItem(m, iL, dZ, aq)
	a = m.M
	if iM < 0 {
		e = dY
		g = F
		f = aq
		goto b
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < d0 {
		goto T
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = d1
	if d1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
T:
	d2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d2 {
		goto U
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d3
	if d3 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
U:
	bE = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[28])))
	iP = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[29])))
	G = Fn792(m, iO, b+32, iP)
	a = m.M
	if G == 0 {
		d = j
		c = 22
		goto a
	}
	d4 = 22
	iQ = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[27])))
	ar = Fn793(m, G, d5)
	a = m.M
	if ar == 0 {
		h = d4
		i = G
		goto c
	}
	iR = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[1])))
	iT = m.Env.PyDict_SetItem(m, iS, d5, ar)
	a = m.M
	if iT < 0 {
		e = d4
		g = G
		f = ar
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d6 {
		goto V
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = d7
	if d7 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
V:
	d8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d8 {
		goto W
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d9
	if d9 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
W:
	bF = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[28])))
	iW = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[29])))
	H = Fn792(m, iV, b+32, iW)
	a = m.M
	if H == 0 {
		d = j
		c = 23
		goto a
	}
	ea = 23
	iX = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[30])))
	as = Fn793(m, H, eb)
	a = m.M
	if as == 0 {
		h = ea
		i = H
		goto c
	}
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[1])))
	i0 = m.Env.PyDict_SetItem(m, iZ, eb, as)
	a = m.M
	if i0 < 0 {
		e = ea
		g = H
		f = as
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ec {
		goto X
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ed
	if ed != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
X:
	ee = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ee {
		goto Y
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ef
	if ef != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Y:
	bG = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[28])))
	i3 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[29])))
	I = Fn792(m, i2, b+32, i3)
	a = m.M
	if I == 0 {
		d = j
		c = 24
		goto a
	}
	eg = 24
	i4 = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[31])))
	at = Fn793(m, I, eh)
	a = m.M
	if at == 0 {
		h = eg
		i = I
		goto c
	}
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[1])))
	i7 = m.Env.PyDict_SetItem(m, i6, eh, at)
	a = m.M
	if i7 < 0 {
		e = eg
		g = I
		f = at
		goto b
	}
	ei = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ei {
		goto Z
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ej
	if ej != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
Z:
	ek = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ek {
		goto aa
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = el
	if el != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aa:
	bH = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[28])))
	ja = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[29])))
	J = Fn792(m, i9, b+32, ja)
	a = m.M
	if J == 0 {
		d = j
		c = 25
		goto a
	}
	em = 25
	jb = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[32])))
	au = Fn793(m, J, en)
	a = m.M
	if au == 0 {
		h = em
		i = J
		goto c
	}
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[1])))
	je = m.Env.PyDict_SetItem(m, jd, en, au)
	a = m.M
	if je < 0 {
		e = em
		g = J
		f = au
		goto b
	}
	eo = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eo {
		goto ab
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ep
	if ep != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ab:
	eq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eq {
		goto ac
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = er
	if er != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ac:
	bI = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jf
	jg = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[28])))
	jh = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[29])))
	K = Fn792(m, jg, b+32, jh)
	a = m.M
	if K == 0 {
		d = j
		c = 26
		goto a
	}
	es = 26
	ji = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[33])))
	av = Fn793(m, K, et)
	a = m.M
	if av == 0 {
		h = es
		i = K
		goto c
	}
	jj = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[1])))
	jl = m.Env.PyDict_SetItem(m, jk, et, av)
	a = m.M
	if jl < 0 {
		e = es
		g = K
		f = av
		goto b
	}
	eu = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eu {
		goto ad
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ev
	if ev != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ad:
	ew = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ew {
		goto ae
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ex
	if ex != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ae:
	bJ = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[28])))
	jo = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[29])))
	L = Fn792(m, jn, b+32, jo)
	a = m.M
	if L == 0 {
		d = j
		c = 27
		goto a
	}
	ey = 27
	jp = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[34])))
	aw = Fn793(m, L, ez)
	a = m.M
	if aw == 0 {
		h = ey
		i = L
		goto c
	}
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[1])))
	js = m.Env.PyDict_SetItem(m, jr, ez, aw)
	a = m.M
	if js < 0 {
		e = ey
		g = L
		f = aw
		goto b
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eA {
		goto af
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eB
	if eB != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
af:
	eC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eC {
		goto ag
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eD
	if eD != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ag:
	bK = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[28])))
	jv = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[29])))
	N = Fn792(m, ju, b+32, jv)
	a = m.M
	if N == 0 {
		d = j
		c = 28
		goto a
	}
	eE = 28
	jw = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[35])))
	ax = Fn793(m, N, eF)
	a = m.M
	if ax == 0 {
		h = eE
		i = N
		goto c
	}
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[1])))
	jz = m.Env.PyDict_SetItem(m, jy, eF, ax)
	a = m.M
	if jz < 0 {
		e = eE
		g = N
		f = ax
		goto b
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eG {
		goto ah
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eH
	if eH != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ah:
	eI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eI {
		goto ai
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eJ
	if eJ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ai:
	bL = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[28])))
	jC = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[29])))
	O = Fn792(m, jB, b+32, jC)
	a = m.M
	if O == 0 {
		d = j
		c = 29
		goto a
	}
	eK = 29
	jD = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[36])))
	ay = Fn793(m, O, eL)
	a = m.M
	if ay == 0 {
		h = eK
		i = O
		goto c
	}
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[1])))
	jG = m.Env.PyDict_SetItem(m, jF, eL, ay)
	a = m.M
	if jG < 0 {
		e = eK
		g = O
		f = ay
		goto b
	}
	eM = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eM {
		goto aj
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eN
	if eN != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aj:
	eO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eO {
		goto ak
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eP
	if eP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ak:
	bM = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[28])))
	jJ = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[29])))
	P = Fn792(m, jI, b+32, jJ)
	a = m.M
	if P == 0 {
		d = j
		c = 30
		goto a
	}
	eQ = 30
	jK = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[37])))
	az = Fn793(m, P, eR)
	a = m.M
	if az == 0 {
		h = eQ
		i = P
		goto c
	}
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[1])))
	jN = m.Env.PyDict_SetItem(m, jM, eR, az)
	a = m.M
	if jN < 0 {
		e = eQ
		g = P
		f = az
		goto b
	}
	eS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eS {
		goto al
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eT
	if eT != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
al:
	eU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eU {
		goto am
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eV
	if eV != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
am:
	bN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[28])))
	jQ = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[29])))
	Q = Fn792(m, jP, b+32, jQ)
	a = m.M
	if Q == 0 {
		d = j
		c = 31
		goto a
	}
	eW = 31
	jR = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[38])))
	aA = Fn793(m, Q, eX)
	a = m.M
	if aA == 0 {
		h = eW
		i = Q
		goto c
	}
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[1])))
	jU = m.Env.PyDict_SetItem(m, jT, eX, aA)
	a = m.M
	if jU < 0 {
		e = eW
		g = Q
		f = aA
		goto b
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eY {
		goto an
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eZ
	if eZ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
an:
	e0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e0 {
		goto ao
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e1
	if e1 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ao:
	bO = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[28])))
	jX = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[29])))
	R = Fn792(m, jW, b+32, jX)
	a = m.M
	if R == 0 {
		d = j
		c = 32
		goto a
	}
	e2 = 32
	jY = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[39])))
	aB = Fn793(m, R, e3)
	a = m.M
	if aB == 0 {
		h = e2
		i = R
		goto c
	}
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[1])))
	j1 = m.Env.PyDict_SetItem(m, j0, e3, aB)
	a = m.M
	if j1 < 0 {
		e = e2
		g = R
		f = aB
		goto b
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < e4 {
		goto ap
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = e5
	if e5 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ap:
	e6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < e6 {
		goto aq
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = e7
	if e7 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aq:
	bP = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[28])))
	j4 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[29])))
	S = Fn792(m, j3, b+32, j4)
	a = m.M
	if S == 0 {
		d = j
		c = 33
		goto a
	}
	e8 = 33
	j5 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[40])))
	aC = Fn793(m, S, e9)
	a = m.M
	if aC == 0 {
		h = e8
		i = S
		goto c
	}
	j6 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[1])))
	j8 = m.Env.PyDict_SetItem(m, j7, e9, aC)
	a = m.M
	if j8 < 0 {
		e = e8
		g = S
		f = aC
		goto b
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fa {
		goto ar
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fb
	if fb != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ar:
	fc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fc {
		goto as
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fd
	if fd != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
as:
	bQ = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[28])))
	kb = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[29])))
	T = Fn792(m, ka, b+32, kb)
	a = m.M
	if T == 0 {
		d = j
		c = 34
		goto a
	}
	fe = 34
	kc = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[41])))
	aD = Fn793(m, T, ff)
	a = m.M
	if aD == 0 {
		h = fe
		i = T
		goto c
	}
	kd = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[1])))
	kf = m.Env.PyDict_SetItem(m, ke, ff, aD)
	a = m.M
	if kf < 0 {
		e = fe
		g = T
		f = aD
		goto b
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fg {
		goto at
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fh
	if fh != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
at:
	fi = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fi {
		goto au
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fj
	if fj != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
au:
	bR = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[28])))
	ki = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[29])))
	U = Fn792(m, kh, b+32, ki)
	a = m.M
	if U == 0 {
		d = j
		c = 35
		goto a
	}
	fk = 35
	kj = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[42])))
	aE = Fn793(m, U, fl)
	a = m.M
	if aE == 0 {
		h = fk
		i = U
		goto c
	}
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[1])))
	km = m.Env.PyDict_SetItem(m, kl, fl, aE)
	a = m.M
	if km < 0 {
		e = fk
		g = U
		f = aE
		goto b
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fm {
		goto av
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fn
	if fn != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
av:
	fo = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fo {
		goto aw
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fp
	if fp != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aw:
	bS = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[28])))
	kp = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[29])))
	V = Fn792(m, ko, b+32, kp)
	a = m.M
	if V == 0 {
		d = j
		c = 36
		goto a
	}
	fq = 36
	kq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[43])))
	aF = Fn793(m, V, fr)
	a = m.M
	if aF == 0 {
		h = fq
		i = V
		goto c
	}
	kr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[1])))
	kt = m.Env.PyDict_SetItem(m, ks, fr, aF)
	a = m.M
	if kt < 0 {
		e = fq
		g = V
		f = aF
		goto b
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fs {
		goto ax
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ft
	if ft != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ax:
	fu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fu {
		goto ay
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fv
	if fv != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ay:
	bT = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[28])))
	kw = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[29])))
	W = Fn792(m, kv, b+32, kw)
	a = m.M
	if W == 0 {
		d = j
		c = 37
		goto a
	}
	fw = 37
	kx = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[44])))
	aG = Fn793(m, W, fx)
	a = m.M
	if aG == 0 {
		h = fw
		i = W
		goto c
	}
	ky = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[1])))
	kA = m.Env.PyDict_SetItem(m, kz, fx, aG)
	a = m.M
	if kA < 0 {
		e = fw
		g = W
		f = aG
		goto b
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fy {
		goto az
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fz
	if fz != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
az:
	fA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fA {
		goto aA
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fB
	if fB != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aA:
	bU = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[28])))
	kD = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[29])))
	X = Fn792(m, kC, b+32, kD)
	a = m.M
	if X == 0 {
		d = j
		c = 38
		goto a
	}
	fC = 38
	kE = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[45])))
	aH = Fn793(m, X, fD)
	a = m.M
	if aH == 0 {
		h = fC
		i = X
		goto c
	}
	kF = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[1])))
	kH = m.Env.PyDict_SetItem(m, kG, fD, aH)
	a = m.M
	if kH < 0 {
		e = fC
		g = X
		f = aH
		goto b
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fE {
		goto aB
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fF
	if fF != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aB:
	fG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fG {
		goto aC
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fH
	if fH != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aC:
	aI = m.Env.PyDict_New(m)
	a = m.M
	if aI == 0 {
		goto g
	}
	fI = 0
	fJ = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[1])))
	kJ = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[46])))
	kK = m.Env.PyDict_SetItem(m, kI, kJ, aI)
	a = m.M
	if !(fI <= kK) {
		e = 1
		g = aI
		f = fI
		goto b
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fK {
		goto f
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fL
	if fL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto f
h:
	p = *(*int32)(unsafe.Add(a, uint32(aM)+88))
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(aM)+88)) = b2
	if p == b2 {
		goto bb
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fY {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = fY + 1
bc:
	o = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if o == 0 {
		goto aD
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fZ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = fZ + 1
aD:
	f0 = m.G1
	b3 = m.Env.PyCode_NewEmpty(m, f0+3573, f0+13239, c)
	a = m.M
	if b3 != 0 {
		goto bd
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < f1 {
		goto aE
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = f2
	if f2 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aE:
	f3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f3 {
		goto aF
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f4
	if f4 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aF:
	if o == 0 {
		goto e
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f5 {
		goto e
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = f6
	if f6 == 0 {
		gF = o
		goto aR
	}
	goto e
p:
	kZ = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	fU = 0
	fV = kZ
	goto aP
aL:
	kV = m.Env.PyErr_Occurred(m)
	a = m.M
	if kV != 0 {
		goto f
	}
	kW = m.G1
	kX = m.G3
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	m.Env.PyErr_SetString(m, kY, kW+13239)
	a = m.M
	goto f
j:
	a4 = *(*int32)(unsafe.Add(a, uint32(aM)+88))
	*(*int32)(unsafe.Add(a, uint32(aM)+88)) = p
	if a4 == 0 {
		goto k
	}
	ga = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ga {
		goto k
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gb
	if gb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
k:
	if aK == 0 {
		goto l
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gc {
		goto l
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gd
	if gd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
l:
	if aJ == 0 {
		goto m
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ge {
		goto m
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gf
	if gf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
m:
	k3 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[2])))
	if Z != 0 {
		goto be
	}
	a5 = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if a5 == 0 {
		l = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(a5))) = k
	gg = m.G1
	*(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[2]))) = a5
	*(*int64)(unsafe.Add(a, uint32(gg)+uint32(_consts[3]))) = 274877906945
	gh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gh {
		l = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = gh + 1
	l = k
	goto d
bb:
	f7 = 0
	f8 = m.G1
	f9 = m.Env.PyCode_NewEmpty(m, f8+3573, f8+13239, c)
	a = m.M
	if f9 == f7 {
		goto e
	}
	aJ = f7
	aK = b2
	k = f9
	goto j
bd:
	k1 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if k1 == o {
		aJ = o
		aK = Y
		k = b3
		goto j
	}
	k2 = m.Env.PyException_SetTraceback(m, p, o)
	a = m.M
	aJ = o
	aK = Y
	k = b3
	goto j
be:
	k4 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[3])))
	if q < 1 {
		goto aG
	}
	gi = q + -1
	k5 = *(*int32)(unsafe.Add(a, uint32(Z+gi<<3)+4))
	if k5 < c {
		aa = q
		goto n
	}
	if q == 1 {
		goto aG
	}
	a6 = 0
	b4 = gi
bf:
	aP = int32(uint32(b4-a6)>>1) + a6
	b5 = *(*int32)(unsafe.Add(a, uint32(Z+aP<<3)+4))
	if c < b5 {
		b6 = a6
		b7 = aP
		goto bg
	}
	if c <= b5 {
		aQ = aP
		goto bh
	}
	b6 = aP + 1
	b7 = b4
bg:
	if b6 < b7 {
		a6 = b6
		b4 = b7
		goto bf
	}
	gj = aP
	gk = b5
bi:
	aQ = gj + base.B2i32(gk < c)
bh:
	if q <= aQ {
		aa = aQ
		goto n
	}
	b8 = Z + aQ<<3
	k7 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	if k7 != c {
		aa = aQ
		goto n
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = k
	gl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gl {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = gl + 1
bj:
	gm = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < gm {
		l = k
		goto d
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = gn
	if gn != 0 {
		l = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	l = k
	goto d
n:
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[47])))
	if q != k9 {
		r = q
		a7 = Z
		goto bk
	}
	gp = q + 64
	ca = m.Env.PyMem_Realloc(m, Z, gp<<3)
	a = m.M
	if ca == 0 {
		l = k
		goto d
	}
	cb = m.G1
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[47]))) = gp
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[2]))) = ca
	la = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[3])))
	r = la
	a7 = ca
bk:
	if r <= aa {
		gx = r
		goto bl
	}
	cc = (r - aa) & 3
	if cc == 0 {
		cd = r
		goto bm
	}
	a8 = r<<3 + a7 + -8
	gq = cc
bn:
	ll = *(*int64)(unsafe.Add(a, uint32(a8)))
	*(*int64)(unsafe.Add(a, uint32(a8+8))) = ll
	gr = gq + -1
	if gr != 0 {
		a8 = a8 + -8
		gq = gr
		goto bn
	}
	cd = r - cc
bm:
	if 4294967292 < uint32(aa-r) {
		goto bo
	}
	ab = cd<<3 + a7 + -32
	gs = cd
bp:
	gt = ab + 24
	lm = *(*int64)(unsafe.Add(a, uint32(gt)))
	*(*int64)(unsafe.Add(a, uint32(ab+32))) = lm
	gu = ab + 16
	ln = *(*int64)(unsafe.Add(a, uint32(gu)))
	gv = ab + 8
	lo = *(*int64)(unsafe.Add(a, uint32(gv)))
	*(*int64)(unsafe.Add(a, uint32(gu))) = lo
	*(*int64)(unsafe.Add(a, uint32(gt))) = ln
	lp = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(gv))) = lp
	gw = gs + -4
	if aa < gw {
		ab = ab + -32
		gs = gw
		goto bp
	}
bo:
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[3])))
	gx = lc
bl:
	ld = m.G1
	*(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[3]))) = gx + 1
	gy = a7 + aa<<3
	*(*int32)(unsafe.Add(a, uint32(gy))) = k
	*(*int32)(unsafe.Add(a, uint32(gy)+4)) = c
	gz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gz {
		l = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = gz + 1
	l = k
	goto d
aG:
	k6 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	gj = 0
	gk = k6
	goto bi
aS:
	gI = 0
	goto aT
}
func Fn2714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g4, b, an, g5, bz, g6, g7, g8, cw, g9, aN, cx, B, cy, ha, aO int32
	var cz, C, cA, hb, aP, cB, D, cC, hc, cD, hd, cE, n, cF, he, cG int32
	var hf, cH, O, cI, hg, cJ, hh, cK, P, x, E, cL, cM, hi, hj, hk int32
	var hl, hm, ao, cN, cO, bA, hn, ho, hp, hq, bB, cP, hr, bC, hs, ap int32
	var cQ, cR, ht, hu, hv, cS, bD, cT, bE, aQ, hw, hx, hy, Q, hz, cU int32
	var hA, cV, hB, hC, F, cW, cX, cY, hD, hE, bF, bG, cZ, c0, c1, c2 int32
	var c3, aq, aa, c4, c5, c, c6, c7, c8, c9, da, db, dc, bH, hF, hG int32
	var hH, hI, dd, de, df, dg, hJ, hK, dh, aR, di, dj, dk, dl, bI, hL int32
	var dm, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, aS, v, bJ, hX int32
	var dn, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, aT, do, t, bK int32
	var h9, dp, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, aU, w, bL int32
	var im, dq, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, ar, R, bM int32
	var iy, dr, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, as, S, ab int32
	var iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, ds, dt, at, au, av int32
	var aw, du, dv, dw, dx, dy, ac, ad, ae, dz, dA, aV, dB, dC, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, iV, dM, iW, iX, iY, iZ, dN, i0, i1 int32
	var dO, i2, dP, dQ, dR, dS, T, dT, dU, i3, i4, bN, bO, dV, dW, i5 int32
	var aW, aX, ax, bP, bQ, dX, d, dY, dZ, bR, bS, e, f, i6, i7, i8 int32
	var i9, ja, bT, d0, jb, d1, bU, d2, jc, d3, d4, jd, bV, je, bW, d5 int32
	var jf, bX, jg, jh, bY, d6, d7, bZ, d8, ji, aY, d9, ea, jj, jk, jl int32
	var jm, eb, ec, ed, b0, jn, ee, jo, jp, jq, jr, js, jt, ju, jv, jw int32
	var jx, jy, aZ, G, ef, jz, jA, eg, jB, eh, af, ei, ej, ek, el, em int32
	var b1, en, eo, ag, jC, jD, ep, b2, eq, er, jE, jF, jG, jH, es, et int32
	var eu, ev, jI, b3, jJ, ay, ew, ex, jK, jL, jM, ey, y, ez, jN, b4 int32
	var jO, az, eA, eB, jP, jQ, jR, eC, U, ah, eD, eE, eF, q, eG, eH int32
	var eI, eJ, b5, jS, eK, eL, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2 int32
	var j3, a0, j4, b6, a1, eM, z, eN, j5, j6, j7, eO, ai, eP, eQ, eR int32
	var eS, eT, eU, b7, eV, eW, j8, j9, eX, b8, eY, eZ, e0, ka, b9, kb int32
	var aA, e1, e2, kc, kd, ke, e3, H, kf, kg, ca, cb, e4, e5, e6, e7 int32
	var aB, aj, e8, e9, kh, fa, fb, fc, fd, fe, a2, a3, ff, fg, fh, fi int32
	var u, ki, kj, fj, cc, fk, cd, fl, fm, fn, ce, fo, kk, o, fp, fq int32
	var fr, p, fs, ft, fu, kl, a4, km, aC, fv, fw, kn, ko, kp, kq, kr int32
	var ks, fx, kt, ku, kv, kw, kx, V, ak, r, aD, fy, fz, cf, ky, cg int32
	var fA, fB, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, aE, kK, ch int32
	var W, fC, fD, kL, a5, kM, aF, fE, fF, kN, kO, kP, kQ, kR, kS, fG int32
	var kT, kU, kV, kW, kX, fH, X, fI, kY, a6, kZ, aG, fJ, fK, k0, k1 int32
	var k2, k3, k4, k5, fL, k6, k7, k8, k9, la, Y, ci, al, fM, fN, fO int32
	var fP, s, fQ, fR, fS, fT, cj, lb, fU, fV, lc, ld, le, lf, lg, lh int32
	var li, lj, lk, ll, lm, a7, ln, a8, ck, fW, A, fX, lo, lp, fY, fZ int32
	var lq, lr, f0, f1, f2, f3, f4, am, f5, f6, f7, f8, f9, ga, gb, cl int32
	var gc, gd, cm, cn, aH, co, cp, cq, cr, ge, gf, I, J, K, L, N int32
	var a9, ba, bb, cs, ct, cu, cv, gg, h, i, g, j, k, l, bc, gh int32
	var gi, gj, gk, bd, Z, be, bf, bg, bh, gl, gm, gn, gp, gq, aI, aJ int32
	var aK, aL, gr, gs, bi, gt, gu, gv, gw, gx, gy, bj, gz, gA, bk, gB int32
	var gC, bl, gD, gE, bm, gF, gG, bn, gH, gI, bo, gJ, gK, bp, gL, gM int32
	var bq, gN, gO, br, gP, gQ, bs, gR, gS, bt, gT, gU, bu, gV, gW, bv int32
	var gX, gY, bw, gZ, g0, bx, g1, g2, g3, aM int32
	var by, ls, lt, lu, lv int64
	_, _, _, _, _, _, _, _, _, _ = hm, hq, hy, iY, ks, kx, kS, kX, k5, la
	g4 = m.G0
	b = g4 - 272
	m.G0 = b
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = by
	an = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = g5
	ls = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = lv
	if l3 == 0 {
		goto U
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bz < 0 {
		goto c
	}
	if bz == 0 {
		goto U
	}
	if l2 != 0 {
		goto V
	}
	g6 = m.G1
	g7 = Fn2708(m, l3, l1+l2<<2, b+208, b+128, 0, bz, g6+45577)
	a = m.M
	if -1 < g7 {
		goto bf
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ao = g8
bg:
	if ao == 0 {
		goto c
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cN {
		goto c
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cO
	if cO != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
c:
	br = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if br == 0 {
		goto m
	}
	gP = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gP {
		goto m
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gQ
	if gQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
m:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bs == 0 {
		goto n
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gR {
		goto n
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gS
	if gS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
n:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bt == 0 {
		goto o
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gT {
		goto o
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gU
	if gU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
o:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bu == 0 {
		goto p
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gV {
		goto p
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gW
	if gW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
p:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bv == 0 {
		goto q
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gX {
		goto q
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gY
	if gY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
q:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bw == 0 {
		goto r
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gZ {
		goto r
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = g0
	if g0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
r:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bx == 0 {
		goto s
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < g1 {
		goto s
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = g2
	if g2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
s:
	g3 = m.G1
	Fn2668(m, g3+45556, 40, g3+2466)
	a = m.M
	aM = 0
d:
	m.G0 = b + 272
	return aM
W:
	if aI == 0 {
		goto t
	}
	gr = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gr {
		goto t
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gs
	if gs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
t:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if bi == 0 {
		goto u
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gt {
		goto u
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gu
	if gu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
u:
	if aK == 0 {
		goto v
	}
	gv = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gv {
		goto v
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gw
	if gw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
v:
	if aL == 0 {
		goto w
	}
	gx = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gx {
		goto w
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gy
	if gy != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
w:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bj == 0 {
		goto x
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gz {
		goto x
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gA
	if gA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
x:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bk == 0 {
		goto y
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gB {
		goto y
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gC
	if gC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
y:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bl == 0 {
		goto z
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gD {
		goto z
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gE
	if gE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
z:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bm == 0 {
		goto A
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gF {
		goto A
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gG
	if gG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
A:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bn == 0 {
		goto B
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gH {
		goto B
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gI
	if gI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
B:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bo == 0 {
		goto C
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gJ {
		goto C
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gK
	if gK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
C:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bp == 0 {
		goto D
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gL {
		goto D
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gM
	if gM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
D:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bq == 0 {
		aM = aJ
		goto d
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gN {
		aM = aJ
		goto d
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gO
	if gO != 0 {
		aM = aJ
		goto d
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	aM = aJ
	goto d
e:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if bh == 0 {
		goto E
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gl {
		goto E
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gm
	if gm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
E:
	if Z == 0 {
		goto F
	}
	gn = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gn {
		goto F
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gp
	if gp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
F:
	gq = m.G1
	Fn2668(m, gq+45556, bg, gq+2466)
	a = m.M
	aI = bd
	aJ = 0
	aK = be
	aL = bf
	goto W
X:
	hz = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[53])))
	hA = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if cV == 0 {
		goto bh
	}
	hB = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, Q, cU)
	a = m.M
	F = hB
bi:
	if F != 0 {
		goto bj
	}
	cW = 0
	db = cW
	dc = cW
bk:
	bH = 0
	h = bH
	i = db
	g = dc
	j = bH
	k = bH
	l = 148
a:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bc == 0 {
		goto G
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gh {
		goto G
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gi
	if gi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
G:
	if g == 0 {
		goto H
	}
	gj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gj {
		goto H
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gk
	if gk != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	bd = h
	Z = i
	be = k
	bf = j
	bg = l
	goto e
V:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aQ + 45577
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aQ + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aQ + 24961
	hw = m.G10
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_Format(m, hx, aQ+94797, b+16)
	a = m.M
	goto c
bl:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bB
	cP = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[54])))
	bC = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[55])))
	hs = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, hr, bC, hs)
	a = m.M
	if ap == bB {
		goto bm
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cQ {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cQ + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ap
	Q = ap
	goto X
U:
	if l2 != 0 {
		goto V
	}
	bA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bA + 45577
	hn = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hn
	ho = m.G10
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_Format(m, hp, bA+84514, b)
	a = m.M
	goto c
bf:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cw != 0 {
		B = cw
		goto bo
	}
	g9 = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[57])))
	cx = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cx {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cx + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aN
	B = aN
bo:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cy != 0 {
		C = cy
		goto bq
	}
	ha = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[58])))
	cz = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cz {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cz + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aO
	C = aO
bq:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cA != 0 {
		D = cA
		goto bs
	}
	hb = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[59])))
	cB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cB {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cB + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aP
	D = aP
bs:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cC != 0 {
		n = cC
		goto bu
	}
	hc = m.G5
	cD = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < cD {
		goto bv
	}
	hd = m.G5
	*(*int32)(unsafe.Add(a, uint32(hd))) = cD + 1
bv:
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cE
	n = cE
bu:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cF != 0 {
		O = cF
		goto bw
	}
	he = m.G5
	cG = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < cG {
		goto bx
	}
	hf = m.G5
	*(*int32)(unsafe.Add(a, uint32(hf))) = cG + 1
bx:
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cH
	O = cH
bw:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cI != 0 {
		P = cI
		goto by
	}
	hg = m.G5
	cJ = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < cJ {
		goto bz
	}
	hh = m.G5
	*(*int32)(unsafe.Add(a, uint32(hh))) = cJ + 1
bz:
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cK
	P = cK
by:
	x = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if x != 0 {
		goto bA
	}
	cL = b + 208
bB:
	cM = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(cL)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cM + 45577
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hj
	hk = m.G10
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.Env.PyErr_Format(m, hl, cM+84514, b+48)
	a = m.M
	ao = x
	goto bg
bA:
	E = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if E != 0 {
		goto bl
	}
	cL = b + 208 | 4
	goto bB
bm:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto Y
	}
	ht = m.G15
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_GivenExceptionMatches(m, cR, hu)
	a = m.M
	if hv != 0 {
		goto bC
	}
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cS
	cT = cS
bD:
	bE = 0
	bd = bE
	Z = cT
	be = bE
	bf = bE
	bg = 148
	goto e
Y:
	bD = Fn2709(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bD
	if bD != 0 {
		Q = bD
		goto X
	}
	cT = 0
	goto bD
bC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
bh:
	hC = m.Env.PyObject_GetAttr(m, Q, cU)
	a = m.M
	F = hC
	goto bi
bE:
	hF = m.G12
	if P == hF {
		goto Z
	}
	hG = m.G11
	if P == hG {
		goto Z
	}
	hH = m.G5
	if P != hH {
		goto bF
	}
Z:
	hI = m.G12
	df = base.B2i32(P == hI)
bG:
	if df == 0 {
		goto f
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dg {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dg + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = P
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	dh = 0
	aR = m.Env.PyObject_VectorcallMethod(m, hK, b+208, int32(-2147483646), dh)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < di {
		goto aa
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dj
	if dj != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	if aR != 0 {
		goto bI
	}
	a9 = c
	ba = dh
	bb = 150
I:
	cs = a9
	ct = ba
	cu = 0
	cv = bb
ab:
	gg = 0
	h = cs
	i = ct
	g = cu
	j = gg
	k = gg
	l = cv
	goto a
bj:
	cX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cX {
		goto ac
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cY
	if cY != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	hD = *(*int32)(unsafe.Add(a, uint32(F)+4))
	hE = m.G21
	if hD == hE {
		goto bJ
	}
	c3 = b + 212
	aq = F
	aa = 0
	c4 = -2147483648
bK:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aa
	c = Fn2688(m, aq, c3, c4)
	a = m.M
	if aa == c5 {
		goto J
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c6 {
		goto J
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c7
	if c7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
J:
	c8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c8 {
		goto ad
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c9
	if c9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ad:
	da = 0
	if c != 0 {
		goto bE
	}
	db = 0
	dc = da
	goto bk
bJ:
	bF = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cZ {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cZ + 1
bL:
	c0 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < c0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = c0 + 1
bM:
	c1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c1 {
		goto ae
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c2
	if c2 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ae:
	c3 = b + 208
	aq = bF
	aa = bG
	c4 = 1
	goto bK
bF:
	dd = 0
	de = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if dd <= de {
		df = de
		goto bG
	}
	a9 = c
	ba = dd
	bb = 149
	goto I
f:
	bI = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hL = m.G20
	if bI != hL {
		goto bN
	}
	dm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dm {
		v = C
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = dm + 1
	v = C
af:
	bJ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	hX = m.G20
	if bJ != hX {
		goto bO
	}
	dn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dn {
		t = D
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = dn + 1
	t = D
ag:
	bK = *(*int32)(unsafe.Add(a, uint32(E)+4))
	h9 = m.G20
	if bK != h9 {
		goto bP
	}
	dp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dp {
		w = E
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = dp + 1
	w = E
ah:
	bL = *(*int32)(unsafe.Add(a, uint32(B)+4))
	im = m.G20
	if bL != im {
		goto bQ
	}
	dq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dq {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = dq + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = B
	R = B
bS:
	bM = *(*int32)(unsafe.Add(a, uint32(x)+4))
	iy = m.G20
	if bM != iy {
		goto bT
	}
	dr = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dr {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dr + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = x
	S = x
bV:
	ab = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = iP
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = t
	iQ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = v
	iR = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = w
	iS = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = R
	iT = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = S
	iU = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ds = iT + (iS + (iR + iQ)) + iU + 445
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(t)+16))
	at = 25
	au = 31
	av = 2
	aw = 7
	du = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(R)+16))
	dx = *(*int32)(unsafe.Add(a, uint32(S)+16))
	dy = Fn2715(m, b+208, 11, ds, dt<<(uint(at)%32)>>(uint(au)%32)+int32(uint32(dt)>>(uint(av)%32))&aw|(du<<(uint(at)%32)>>(uint(au)%32)+int32(uint32(du)>>(uint(av)%32))&aw)|(dv<<(uint(at)%32)>>(uint(au)%32)+int32(uint32(dv)>>(uint(av)%32))&aw)|(dw<<(uint(at)%32)>>(uint(au)%32)+int32(uint32(dw)>>(uint(av)%32))&aw)|(dx<<(uint(at)%32)>>(uint(au)%32)+int32(uint32(dx)>>(uint(av)%32))&aw))
	a = m.M
	if dy != 0 {
		goto bW
	}
	ac = w
	ad = t
	ae = 152
g:
	dz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dz {
		goto ai
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dA
	if dA != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ai:
	aV = 0
	if ac != 0 {
		cn = aV
		aH = ac
		co = aV
		cp = aV
		cq = ad
		cr = ae
		goto K
	}
	cs = c
	ct = aV
	cu = ad
	cv = ae
	goto ab
bI:
	dk = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dk {
		goto f
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dl
	if dl != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	goto f
bN:
	hM = m.G34
	if bI != hM {
		goto bX
	}
	hN = m.G34
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+44))
	hP = m.T0[hO].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	aS = hP
aj:
	if aS != 0 {
		v = aS
		goto af
	}
	cs = c
	ct = 0
	cu = da
	cv = 157
	goto ab
bX:
	hQ = m.G33
	if bI == hQ {
		hR = m.G33
		hS = *(*int32)(unsafe.Add(a, uint32(hR)+44))
		hT = m.T0[hS].(func(*base.Module, int32) int32)(m, C)
		a = m.M
		aS = hT
		goto aj
	}
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[67])))
	hW = m.Env.PyObject_Format(m, C, hV)
	a = m.M
	aS = hW
	goto aj
b:
	h = c
	i = I
	g = J
	j = L
	k = K
	l = N
	goto a
K:
	ge = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ge {
		goto ak
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gf
	if gf != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ak:
	I = cn
	J = cq
	K = co
	L = cp
	N = cr
	goto b
bW:
	dB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dB {
		goto al
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dC
	if dC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
al:
	dD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dD {
		goto am
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dE
	if dE != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
am:
	dF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dF {
		goto an
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dG
	if dG != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
an:
	dH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dH {
		goto ao
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dI
	if dI != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dJ {
		goto ap
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dK
	if dK != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dy
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dL
	iV = m.G5
	if c != iV {
		goto bY
	}
	dM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dM + 18391
	iW = m.G4
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_Format(m, iX, dM+95018, b+64)
	a = m.M
	iZ = m.G5
	dX = iZ
bZ:
	a9 = dX
	ba = 0
	bb = 171
	goto I
bO:
	hY = m.G34
	if bJ != hY {
		goto b0
	}
	hZ = m.G34
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+44))
	h1 = m.T0[h0].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	aT = h1
aq:
	if aT != 0 {
		t = aT
		goto ag
	}
	do = 0
	ac = do
	ad = do
	ae = 158
	goto g
b0:
	h2 = m.G33
	if bJ == h2 {
		h3 = m.G33
		h4 = *(*int32)(unsafe.Add(a, uint32(h3)+44))
		h5 = m.T0[h4].(func(*base.Module, int32) int32)(m, D)
		a = m.M
		aT = h5
		goto aq
	}
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[67])))
	h8 = m.Env.PyObject_Format(m, D, h7)
	a = m.M
	aT = h8
	goto aq
bP:
	ia = m.G34
	if bK != ia {
		goto b1
	}
	ib = m.G34
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+44))
	id = m.T0[ic].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	aU = id
ar:
	if aU != 0 {
		w = aU
		goto ah
	}
	ac = 0
	ad = t
	ae = 159
	goto g
b1:
	ie = m.G33
	if bK == ie {
		ig = m.G33
		ih = *(*int32)(unsafe.Add(a, uint32(ig)+44))
		ii = m.T0[ih].(func(*base.Module, int32) int32)(m, E)
		a = m.M
		aU = ii
		goto ar
	}
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[67])))
	il = m.Env.PyObject_Format(m, E, ik)
	a = m.M
	aU = il
	goto ar
bQ:
	in = m.G34
	if bL != in {
		goto b2
	}
	io = m.G34
	ip = *(*int32)(unsafe.Add(a, uint32(io)+44))
	iq = m.T0[ip].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	ar = iq
as:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ar
	if ar != 0 {
		R = ar
		goto bS
	}
	ac = w
	ad = t
	ae = 164
	goto g
b2:
	ir = m.G33
	if bL == ir {
		is = m.G33
		it = *(*int32)(unsafe.Add(a, uint32(is)+44))
		iu = m.T0[it].(func(*base.Module, int32) int32)(m, B)
		a = m.M
		ar = iu
		goto as
	}
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[67])))
	ix = m.Env.PyObject_Format(m, B, iw)
	a = m.M
	ar = ix
	goto as
bT:
	iz = m.G34
	if bM != iz {
		goto b3
	}
	iA = m.G34
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+44))
	iC = m.T0[iB].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	as = iC
at:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = as
	if as != 0 {
		S = as
		goto bV
	}
	ac = w
	ad = t
	ae = 168
	goto g
b3:
	iD = m.G33
	if bM == iD {
		iE = m.G33
		iF = *(*int32)(unsafe.Add(a, uint32(iE)+44))
		iG = m.T0[iF].(func(*base.Module, int32) int32)(m, x)
		a = m.M
		as = iG
		goto at
	}
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[67])))
	iJ = m.Env.PyObject_Format(m, x, iI)
	a = m.M
	as = iJ
	goto at
au:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bR
	bS = b + 168
	e = bR
	f = bR
L:
	if dY == 0 {
		goto b4
	}
	i6 = m.Env.PyDict_Size(m, d)
	a = m.M
	if dZ == i6 {
		goto b5
	}
	i7 = m.G1
	i8 = m.G6
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	m.Env.PyErr_SetString(m, i9, i7+42663)
	a = m.M
	aY = -1
M:
	switch aY + 1 {
	case 0:
		h = c
		i = d
		g = 0
		j = e
		k = f
		l = 171
		goto a
	case 1:
		goto N
	default:
	}
av:
	o = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if f == 0 {
		goto O
	}
	fp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fp {
		goto O
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fq
	if fq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fr
	p = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if e == fr {
		goto P
	}
	fs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fs {
		goto P
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ft
	if ft != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	fu = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[54])))
	a4 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[68])))
	km = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, kl, a4, km)
	a = m.M
	if aC == 0 {
		goto b6
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fv {
		V = aC
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = fv + 1
	V = aC
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = o
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ak
	r = Fn2688(m, V, bS, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = r
	aD = 172
	if r == ak {
		I = d
		J = ak
		K = o
		L = p
		N = aD
		goto b
	}
	fy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fy {
		goto ax
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fz
	if fz != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ax:
	cf = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ky = m.G20
	if cf != ky {
		goto b7
	}
	cg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cg {
		fB = cg
		goto b8
	}
	fA = cg + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = fA
	fB = fA
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = r
	ch = fB
	W = r
b9:
	if 1073741823 < ch {
		goto ay
	}
	fC = ch + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fC
	if fC != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ay:
	fD = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[54])))
	a5 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[68])))
	kM = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, kL, a5, kM)
	a = m.M
	if aF == 0 {
		goto ca
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fE {
		X = aF
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = fE + 1
	X = aF
az:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = X
	fI = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[54])))
	a6 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[69])))
	kZ = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, kY, a6, kZ)
	a = m.M
	if aG == 0 {
		goto cb
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fJ {
		Y = aG
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = fJ + 1
	Y = aG
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = p
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ci
	al = Fn2688(m, Y, bS, -2147483647)
	a = m.M
	if al == ci {
		cm = Y
		goto Q
	}
	fM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fM {
		goto aB
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fN
	if fN != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = al
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fO
	fP = 172
	s = Fn2688(m, X, bS, -2147483647)
	a = m.M
	if s == fO {
		I = d
		J = al
		K = o
		L = p
		N = fP
		goto b
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fQ {
		goto aC
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fR
	if fR != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	fS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fS {
		goto aD
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fT
	if fT != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aD:
	cj = *(*int32)(unsafe.Add(a, uint32(s)+4))
	lb = m.G20
	if cj != lb {
		goto cc
	}
	fU = *(*int32)(unsafe.Add(a, uint32(s)))
	if fU <= 1073741823 {
		goto cd
	}
	A = s
R:
	fX = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = lo
	lp = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = lp
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = W
	fY = *(*int32)(unsafe.Add(a, uint32(W)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = A
	fZ = 4
	lq = *(*int32)(unsafe.Add(a, uint32(W)+8))
	lr = *(*int32)(unsafe.Add(a, uint32(A)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	f1 = 25
	f2 = 31
	f3 = 2
	f4 = 7
	am = Fn2715(m, b+176, fZ, lq+lr+fZ, f0<<(uint(f1)%32)>>(uint(f2)%32)+int32(uint32(f0)>>(uint(f3)%32))&f4|(fY<<(uint(f1)%32)>>(uint(f2)%32)+int32(uint32(fY)>>(uint(f3)%32))&f4))
	a = m.M
	if am == 0 {
		I = d
		J = A
		K = o
		L = p
		N = fP
		goto b
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < f5 {
		goto aE
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = f6
	if f6 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < f7 {
		goto aF
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = f8
	if f8 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aF:
	f9 = Fn2717(m, b+260, am)
	a = m.M
	if f9 == 0 {
		cm = am
		goto Q
	}
	ga = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ga {
		goto aG
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gb
	if gb != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aG:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = f9
	gc = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < gc {
		e = p
		f = o
		goto L
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = gd
	if gd != 0 {
		e = p
		f = o
		goto L
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	e = p
	f = o
	goto L
aH:
	d = T
	dY = 0
	dZ = dS
	goto au
bY:
	dN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i0 = m.G9
	i1 = m.G1
	if dN == i0 {
		goto ce
	}
	dO = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[72])))
	i2 = m.G32
	if dN != i2 {
		goto cf
	}
ce:
	dP = m.Env.PyDict_Size(m, c)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if dQ <= 1073741823 {
		goto cg
	}
	ax = c
	bP = 1
	bQ = dP
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ax
	if ax != 0 {
		d = ax
		dY = bP
		dZ = bQ
		goto au
	}
	dX = c
	goto bZ
cf:
	if dO == 0 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	dS = 0
	T = m.Env.PyObject_VectorcallMethod(m, dO, b+176, int32(-2147483647), dS)
	a = m.M
	if T != 0 {
		goto ci
	}
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dT
	a9 = c
	ba = dT
	bb = 171
	goto I
cg:
	dR = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = dQ + dR
	ax = c
	bP = dR
	bQ = dP
	goto aI
h:
	ax = aW
	bP = aX
	bQ = 0
	goto aI
ch:
	i5 = m.Env.PyObject_GetIter(m, c)
	a = m.M
	aW = i5
	aX = 0
	goto h
ci:
	dU = *(*int32)(unsafe.Add(a, uint32(T)+4))
	i3 = m.G31
	if dU == i3 {
		goto aH
	}
	i4 = m.G30
	if dU == i4 {
		goto aH
	}
	bN = m.Env.PyObject_GetIter(m, T)
	a = m.M
	bO = 0
	dV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dV {
		aW = bN
		aX = bO
		goto h
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dW
	if dW != 0 {
		aW = bN
		aX = bO
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	aW = bN
	aX = bO
	goto h
cj:
	cn = d
	aH = cm
	co = o
	cp = p
	cq = ci
	cr = 172
	goto K
i:
	ki = *(*int32)(unsafe.Add(a, uint32(u)+4))
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(ki)+87)))
	if kj&4 == 0 {
		goto ck
	}
	fj = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if fj != 2 {
		goto cl
	}
	cc = *(*int32)(unsafe.Add(a, uint32(u)+16))
	fk = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < fk {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = fk + 1
cm:
	cd = *(*int32)(unsafe.Add(a, uint32(u)+20))
	fl = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < fl {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = fl + 1
cn:
	fm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fm {
		goto aJ
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fn
	if fn != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cc
	goto av
N:
	d9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d9 {
		goto aK
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ea
	if ea != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aK:
	jj = m.G12
	if n == jj {
		goto aL
	}
	jk = m.G11
	if n == jk {
		goto aL
	}
	jl = m.G5
	if n != jl {
		goto co
	}
aL:
	jm = m.G12
	ed = base.B2i32(n == jm)
cp:
	if ed == 0 {
		goto j
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jn = m.G20
	if b0 != jn {
		goto cq
	}
	ee = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ee {
		G = n
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ee + 1
	G = n
aM:
	ef = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jz
	jA = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jA
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = G
	eg = 175
	jB = *(*int32)(unsafe.Add(a, uint32(G)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(G)+16))
	af = Fn2715(m, b+164, 3, jB+47, eh<<25>>31+int32(uint32(eh)>>2)&7)
	a = m.M
	if af != 0 {
		goto cr
	}
	h = c
	i = G
	g = 0
	j = e
	k = f
	l = eg
	goto a
b4:
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jd = m.G31
	if d4 != jd {
		goto cs
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+204))
	je = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if je <= bV {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bV + 1
	bW = *(*int32)(unsafe.Add(a, uint32(d+16+bV<<2)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if d5 < 1073741824 {
		d7 = d5
		bZ = bW
		goto aN
	}
	u = bW
	goto i
b5:
	ja = m.Env.PyDict_Next(m, d, b+204, b+164, b+264)
	a = m.M
	if ja == 0 {
		aY = 0
		goto M
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+164))
	d0 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < d0 {
		d1 = bT
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = d0 + 1
	jb = *(*int32)(unsafe.Add(a, uint32(b)+164))
	d1 = jb
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = d1
	bU = *(*int32)(unsafe.Add(a, uint32(b)+264))
	d2 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < d2 {
		d3 = bU
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = d2 + 1
	jc = *(*int32)(unsafe.Add(a, uint32(b)+264))
	d3 = jc
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d3
	aY = 1
	goto M
cv:
	d8 = m.Env.PyIter_Next(m, d)
	a = m.M
	if d8 != 0 {
		u = d8
		goto i
	}
	ji = Fn2716(m)
	a = m.M
	aY = ji
	goto M
aN:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = d7 + 1
	u = bZ
	goto i
cs:
	jf = m.G30
	if d4 != jf {
		goto cv
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+204))
	jg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jg <= bX {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bX + 1
	jh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(jh+bX<<2)))
	d6 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741824 <= d6 {
		u = bY
		goto i
	}
	d7 = d6
	bZ = bY
	goto aN
aO:
	h = c
	i = 0
	g = ag
	j = e
	k = f
	l = 186
	goto a
aP:
	cn = ff
	aH = fg
	co = f
	cp = e
	cq = fh
	cr = fi
	goto K
aQ:
	h = c
	i = 0
	g = ag
	j = e
	k = f
	l = 194
	goto a
k:
	h = c
	i = a2
	g = 0
	j = e
	k = f
	l = a3
	goto a
co:
	eb = 0
	ec = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if eb <= ec {
		ed = ec
		goto cp
	}
	a2 = eb
	a3 = 174
	goto k
j:
	ag = 0
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[75])))
	ep = Fn2717(m, b+260, jD)
	a = m.M
	if ep != 0 {
		goto cw
	}
	h = c
	i = 0
	g = ag
	j = e
	k = f
	l = 177
	goto a
cq:
	jo = m.G34
	if b0 != jo {
		goto cx
	}
	jp = m.G34
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+44))
	jr = m.T0[jq].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	aZ = jr
aR:
	if aZ != 0 {
		G = aZ
		goto aM
	}
	a2 = 0
	a3 = 175
	goto k
cx:
	js = m.G33
	if b0 == js {
		jt = m.G33
		ju = *(*int32)(unsafe.Add(a, uint32(jt)+44))
		jv = m.T0[ju].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		aZ = jv
		goto aR
	}
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[67])))
	jy = m.Env.PyObject_Format(m, n, jx)
	a = m.M
	aZ = jy
	goto aR
cr:
	ei = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ei {
		goto aS
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ej
	if ej != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aS:
	ek = Fn2717(m, b+260, af)
	a = m.M
	if ek == 0 {
		h = c
		i = 0
		g = af
		j = e
		k = f
		l = eg
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < el {
		goto aT
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = em
	if em != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aT:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ek
	en = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < en {
		goto j
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = eo
	if eo != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	goto j
cw:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < eq {
		goto aU
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = er
	if er != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aU:
	jE = m.G12
	if O == jE {
		goto aV
	}
	jF = m.G11
	if O == jF {
		goto aV
	}
	jG = m.G5
	if O != jG {
		goto cy
	}
aV:
	jH = m.G12
	eu = base.B2i32(O == jH)
cz:
	if eu == 0 {
		goto l
	}
	ev = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[54])))
	b3 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[68])))
	jJ = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, jI, b3, jJ)
	a = m.M
	if ay == 0 {
		goto cA
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ew {
		y = ay
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = ew + 1
	y = ay
aW:
	ez = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[54])))
	b4 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[69])))
	jO = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, jN, b4, jO)
	a = m.M
	if az == 0 {
		goto cB
	}
	eA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eA {
		U = az
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = eA + 1
	U = az
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	ah = Fn2688(m, U, b+268, -2147483647)
	a = m.M
	if ah != 0 {
		goto cC
	}
	h = c
	i = y
	g = U
	j = e
	k = f
	l = 186
	goto a
cy:
	es = 0
	et = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if es <= et {
		eu = et
		goto cz
	}
	a2 = es
	a3 = 184
	goto k
l:
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[76])))
	eX = Fn2717(m, b+260, j9)
	a = m.M
	if eX != 0 {
		goto cD
	}
	h = c
	i = 0
	g = ag
	j = e
	k = f
	l = 189
	goto a
cA:
	ex = m.Env.PyErr_Occurred(m)
	a = m.M
	if ex == 0 {
		goto cE
	}
	jK = m.G15
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = m.Env.PyErr_GivenExceptionMatches(m, ex, jL)
	a = m.M
	if jM == 0 {
		goto aO
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	ey = Fn2709(m, b3)
	a = m.M
	if ey == 0 {
		goto aO
	}
	y = ey
	goto aW
cB:
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto aY
	}
	jP = m.G15
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = m.Env.PyErr_GivenExceptionMatches(m, eB, jQ)
	a = m.M
	if jR != 0 {
		goto cF
	}
	h = c
	i = y
	g = ag
	j = e
	k = f
	l = 186
	goto a
aY:
	eC = Fn2709(m, b4)
	a = m.M
	if eC != 0 {
		U = eC
		goto aX
	}
	h = c
	i = y
	g = ag
	j = e
	k = f
	l = 186
	goto a
cF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aY
cC:
	eD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eD {
		goto aZ
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eE
	if eE != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ah
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eF
	q = Fn2688(m, y, b+268, -2147483647)
	a = m.M
	if q == 0 {
		ff = y
		fg = ah
		fh = eF
		fi = 186
		goto aP
	}
	eG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eG {
		goto a0
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eH
	if eH != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a0:
	eI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eI {
		goto a1
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eJ
	if eJ != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a1:
	b5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jS = m.G20
	if b5 != jS {
		goto cG
	}
	eK = *(*int32)(unsafe.Add(a, uint32(q)))
	if eK <= 1073741823 {
		goto cH
	}
	z = q
S:
	eN = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j6
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = z
	j7 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ai = Fn2715(m, b+164, 3, j7+32, eO<<25>>31+int32(uint32(eO)>>2)&7)
	a = m.M
	if ai != 0 {
		goto cI
	}
	eP = 0
	ff = eP
	fg = z
	fh = eP
	fi = 185
	goto aP
a2:
	if 1073741823 < b6 {
		z = a1
		goto S
	}
	eM = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eM
	if eM != 0 {
		z = a1
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	z = a1
	goto S
cG:
	jT = m.G34
	if b5 != jT {
		goto cJ
	}
	jU = m.G34
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+44))
	jW = m.T0[jV].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	a0 = jW
a3:
	if a0 != 0 {
		goto cK
	}
	h = c
	i = 0
	g = q
	j = e
	k = f
	l = 186
	goto a
cH:
	eL = eK + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = eL
	b6 = eL
	a1 = q
	goto a2
cJ:
	jX = m.G33
	if b5 == jX {
		jY = m.G33
		jZ = *(*int32)(unsafe.Add(a, uint32(jY)+44))
		j0 = m.T0[jZ].(func(*base.Module, int32) int32)(m, q)
		a = m.M
		a0 = j0
		goto a3
	}
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[67])))
	j3 = m.Env.PyObject_Format(m, q, j2)
	a = m.M
	a0 = j3
	goto a3
cK:
	j4 = *(*int32)(unsafe.Add(a, uint32(q)))
	b6 = j4
	a1 = a0
	goto a2
cI:
	eQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eQ {
		goto a4
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eR
	if eR != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a4:
	eS = Fn2717(m, b+260, ai)
	a = m.M
	if eS == 0 {
		h = c
		i = 0
		g = ai
		j = e
		k = f
		l = 185
		goto a
	}
	eT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eT {
		goto a5
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eU
	if eU != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a5:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eS
	eV = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < eV {
		goto l
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = eW
	if eW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	goto l
cD:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < eY {
		goto a6
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = eZ
	if eZ != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
a6:
	e0 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[54])))
	b9 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[79])))
	kb = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, ka, b9, kb)
	a = m.M
	if aA == 0 {
		goto cL
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < e1 {
		H = aA
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = e1 + 1
	H = aA
a7:
	kf = *(*int32)(unsafe.Add(a, uint32(H)+4))
	kg = m.G21
	if kf == kg {
		goto cM
	}
	aB = H
	aj = 0
	e8 = -2147483647
	e9 = b + 268
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aj
	kh = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = kh
	fa = Fn2688(m, aB, e9, e8)
	a = m.M
	if aj == 0 {
		goto T
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fb {
		goto T
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fc
	if fc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
T:
	fd = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fd {
		goto a8
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fe
	if fe != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a8:
	if fa == 0 {
		goto cO
	}
	aI = c
	aJ = fa
	aK = f
	aL = e
	goto W
cL:
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 == 0 {
		goto cP
	}
	kc = m.G15
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	ke = m.Env.PyErr_GivenExceptionMatches(m, e2, kd)
	a = m.M
	if ke == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cP:
	e3 = Fn2709(m, b9)
	a = m.M
	if e3 == 0 {
		goto aQ
	}
	H = e3
	goto a7
cM:
	ca = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(H)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < e4 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = e4 + 1
cQ:
	e5 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < e5 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = e5 + 1
cR:
	e6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e6 {
		goto a9
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e7
	if e7 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a9:
	aB = ca
	aj = cb
	e8 = 2
	e9 = b + 264
	goto cN
cO:
	a2 = 0
	a3 = 194
	goto k
ck:
	kk = Fn2719(m, u, b+252, b+256)
	a = m.M
	if kk == 0 {
		goto av
	}
	h = c
	i = d
	g = 0
	j = e
	k = f
	l = 171
	goto a
cl:
	ce = 0
	fo = 171
	if fj < ce {
		h = c
		i = d
		g = ce
		j = e
		k = f
		l = fo
		goto a
	}
	Fn2718(m, u)
	a = m.M
	h = c
	i = d
	g = ce
	j = e
	k = f
	l = fo
	goto a
b6:
	fw = m.Env.PyErr_Occurred(m)
	a = m.M
	if fw == 0 {
		goto cS
	}
	kn = m.G15
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_GivenExceptionMatches(m, fw, ko)
	a = m.M
	if kp == 0 {
		goto ba
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cS:
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[80])))
	ks = m.Env.PyObject_GetOptionalAttr(m, kr, a4, b+164)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if fx != 0 {
		V = fx
		goto aw
	}
	kt = m.Env.PyErr_Occurred(m)
	a = m.M
	if kt != 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4
	ku = m.G1
	kv = m.G16
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	kx = m.Env.PyErr_Format(m, kw, ku+64208, b+80)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	bd = c
	Z = d
	be = o
	bf = p
	bg = 172
	goto e
b7:
	kz = m.G34
	if cf != kz {
		goto cT
	}
	kA = m.G34
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+44))
	kC = m.T0[kB].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	aE = kC
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aE
	if aE != 0 {
		goto cU
	}
	bd = c
	Z = d
	be = o
	bf = p
	bg = 172
	goto e
cT:
	kD = m.G33
	if cf == kD {
		kE = m.G33
		kF = *(*int32)(unsafe.Add(a, uint32(kE)+44))
		kG = m.T0[kF].(func(*base.Module, int32) int32)(m, r)
		a = m.M
		aE = kG
		goto bb
	}
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[67])))
	kJ = m.Env.PyObject_Format(m, r, kI)
	a = m.M
	aE = kJ
	goto bb
cU:
	kK = *(*int32)(unsafe.Add(a, uint32(r)))
	ch = kK
	W = aE
	goto b9
ca:
	fF = m.Env.PyErr_Occurred(m)
	a = m.M
	if fF == 0 {
		goto cV
	}
	kN = m.G15
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = m.Env.PyErr_GivenExceptionMatches(m, fF, kO)
	a = m.M
	if kP == 0 {
		goto bc
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cV:
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[80])))
	kS = m.Env.PyObject_GetOptionalAttr(m, kR, a5, b+164)
	a = m.M
	fG = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if fG != 0 {
		X = fG
		goto az
	}
	kT = m.Env.PyErr_Occurred(m)
	a = m.M
	if kT != 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a5
	kU = m.G1
	kV = m.G16
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	kX = m.Env.PyErr_Format(m, kW, kU+64208, b+96)
	a = m.M
bc:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fH
	I = d
	J = fH
	K = o
	L = p
	N = aD
	goto b
cb:
	fK = m.Env.PyErr_Occurred(m)
	a = m.M
	if fK == 0 {
		goto cW
	}
	k0 = m.G15
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = m.Env.PyErr_GivenExceptionMatches(m, fK, k1)
	a = m.M
	if k2 == 0 {
		I = d
		J = ak
		K = o
		L = p
		N = aD
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cW:
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[80])))
	k5 = m.Env.PyObject_GetOptionalAttr(m, k4, a6, b+164)
	a = m.M
	fL = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if fL != 0 {
		Y = fL
		goto aA
	}
	k6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k6 != 0 {
		I = d
		J = ak
		K = o
		L = p
		N = aD
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a6
	k7 = m.G1
	k8 = m.G16
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	la = m.Env.PyErr_Format(m, k9, k7+64208, b+112)
	a = m.M
	I = d
	J = ak
	K = o
	L = p
	N = aD
	goto b
Q:
	goto cj
bd:
	if 1073741823 < ck {
		A = a8
		goto R
	}
	fW = ck + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fW
	if fW != 0 {
		A = a8
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	A = a8
	goto R
cc:
	lc = m.G34
	if cj != lc {
		goto cX
	}
	ld = m.G34
	le = *(*int32)(unsafe.Add(a, uint32(ld)+44))
	lf = m.T0[le].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	a7 = lf
be:
	if a7 == 0 {
		cm = s
		goto Q
	}
	ln = *(*int32)(unsafe.Add(a, uint32(s)))
	a8 = a7
	ck = ln
	goto bd
cd:
	fV = fU + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = fV
	a8 = s
	ck = fV
	goto bd
cX:
	lg = m.G33
	if cj == lg {
		lh = m.G33
		li = *(*int32)(unsafe.Add(a, uint32(lh)+44))
		lj = m.T0[li].(func(*base.Module, int32) int32)(m, s)
		a = m.M
		a7 = lj
		goto be
	}
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[67])))
	lm = m.Env.PyObject_Format(m, s, ll)
	a = m.M
	a7 = lm
	goto be
}
func Fn2958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d9, jo, b, jp, dh, di, ea, jq, jr, R, cd, js, jt, ju, ce, eb int32
	var a8, ec, cf, ed, jv, ee, ef, a9, jw, cg, jx, jy, jz, eg, eh, jA int32
	var ei, ej, ek, el, em, en, f, eo, jB, dj, jC, ba, ep, eq, jD, jE int32
	var jF, er, F, jG, jH, dk, dl, es, et, eu, ev, ap, bb, ew, ex, ey int32
	var d, ez, eA, eB, eC, eD, l, u, eE, dm, aq, S, eF, jI, eG, jJ int32
	var jK, e, O, jL, eH, bc, ch, bd, dn, g, G, H, C, I, jM, eI int32
	var jN, jO, jP, jQ, k, eJ, jR, jS, eK, eL, ci, eM, jT, do, cj, eN int32
	var jU, eO, dp, eP, eQ, be, jV, jW, jX, jY, dq, eR, eS, eT, jZ, j0 int32
	var j1, ck, eU, cl, eV, dr, eW, eX, eY, ds, eZ, bf, bg, bh, e0, e1 int32
	var r, e2, e3, j2, e4, j3, cm, ar, j4, as, j5, bi, j6, j7, e5, e6 int32
	var e7, e8, e9, fa, i, j, c, fb, fc, fd, fe, ff, fg, fh, j8, dt int32
	var j9, bj, fi, fj, ka, kb, kc, fk, J, kd, ke, du, dv, fl, fm, fn int32
	var fo, T, at, fp, fq, kf, U, fr, n, fs, ft, fu, fv, fw, fx, fy int32
	var fz, fA, fB, fC, fD, fE, cn, fF, kg, kh, ki, fG, kj, fH, kk, kl int32
	var v, fI, km, fJ, kn, fK, ko, kp, au, kq, kr, co, fL, fM, fN, fO int32
	var fP, fQ, fR, fS, ks, fT, kt, fU, ku, kv, s, fV, kw, fW, kx, fX int32
	var ky, kz, av, kA, kB, cp, fY, fZ, f0, f1, f2, f3, f4, f5, kC, f6 int32
	var kD, f7, kE, kF, t, f8, kG, f9, kH, ga, kI, kJ, aw, gb, kK, kL int32
	var cq, gc, gd, ge, gf, gg, gh, gi, gj, kM, gk, kN, gl, kO, kP, w int32
	var gm, kQ, gn, kR, gp, kS, kT, ax, kU, kV, cr, gq, gr, gs, gt, gu int32
	var gv, gw, gx, gy, gz, kW, kX, gA, gB, gC, cs, gD, gE, gF, kY, dw int32
	var kZ, bk, gG, gH, k0, k1, k2, gI, K, k3, k4, dx, dy, gJ, gK, gL int32
	var gM, ay, V, gN, gO, k5, W, gP, x, gQ, gR, gS, gT, gU, gV, gW int32
	var gX, gY, gZ, k6, k7, g0, g1, g2, g3, g4, ct, k8, g5, k9, cu, cv int32
	var dz, cw, g6, p, cx, bl, y, h, la, lb, g7, lc, dA, g8, dB, g9 int32
	var dC, ha, dD, hb, hc, ld, le, lf, hd, he, lg, lh, li, lj, hf, hg int32
	var hh, lk, dE, ll, bm, hi, hj, lm, ln, lo, hk, D, lp, lq, cy, bn int32
	var hl, hm, hn, ho, lr, hp, dF, ls, hq, hr, X, bo, bp, hs, ht, E int32
	var hu, hv, hw, hx, hy, hz, lt, lu, lv, lw, hA, hB, hC, hD, hE, hF int32
	var lx, hG, ly, hH, lz, lA, q, z, hI, dG, hJ, lB, hK, lC, lD, hL int32
	var cz, hM, lE, hN, lF, lG, lH, dH, cA, hO, hP, hQ, hR, hS, hT, lI int32
	var hU, lJ, hV, lK, lL, az, hW, lM, lN, L, hX, hY, hZ, cB, h0, lO int32
	var h1, h2, Y, lP, lQ, h3, h4, h5, h6, P, h7, h8, lR, bq, lS, lT int32
	var lU, lV, lW, aA, h9, ia, ib, ic, lX, id, br, dI, ie, ig, ih, ii int32
	var ij, ik, il, cC, cD, cE, cF, Z, o, im, in, io, lY, ip, aa, lZ int32
	var l4, iq, cG, ir, l5, is, l6, l7, l8, dJ, cH, it, iu, iv, iw, ix int32
	var iy, iz, bs, iA, iB, iC, iD, iE, iF, iG, iH, bt, bu, bv, bw, dK int32
	var iI, iJ, dL, dM, dN, dO, dP, dQ, A, B, dR, dS, dT, iK, iL, l9 int32
	var ma, mb, mc, md, dU, dV, cI, cJ, cK, aB, cL, cM, cN, cO, cP, cQ int32
	var iM, iN, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, dW, bx, by, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, iO, iP, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, iQ, iR int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, c1, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, iS, iT, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, iU, iV, bW, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, iW, iX, iY, iZ, i0, aW, aX, aY, aZ, a0, a1 int32
	var b8, a2, a3, a4, a5, a6, a7, i1, i2, i3, i4, i5, i6, i7, i8, i9 int32
	var ja, jb, jc, jd, je, jf, jg, jh, ji, b9, ca, jj, Q, N, ao, jk int32
	var jl, df, jm, jn, cb, cc int32
	var me, dg int64
	_, _, _, _, _, _, _ = ju, jw, jz, jY, j1, lP, md
	d9 = 0
	jo = m.G0
	b = jo - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d9
	jp = m.G1
	me = *(*int64)(unsafe.Add(a, uint32(jp)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = me
	if l3 == d9 {
		goto R
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dh < 0 {
		goto b
	}
	if dh == 0 {
		goto R
	}
	switch l2 {
	case 0:
		goto S
	case 1:
		goto bg
	default:
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	cg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cg + 67370
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cg + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cg + 95378
	jx = m.G10
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = m.Env.PyErr_Format(m, jy, cg+94797, b+48)
	a = m.M
b:
	en = m.G1
	Fn2863(m, en+67348, 99, en+2139)
	a = m.M
	cb = 0
	cc = b
h:
	m.G0 = cc + 128
	return cb
d:
	jk = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jk {
		goto T
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jl
	if jl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
T:
	df = *(*int32)(unsafe.Add(a, uint32(N)+108))
	if df == 0 {
		cb = Q
		cc = N
		goto h
	}
	jm = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < jm {
		cb = Q
		cc = N
		goto h
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = jn
	if jn != 0 {
		cb = Q
		cc = N
		goto h
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
	cb = Q
	cc = N
	goto h
e:
	jj = m.G1
	Fn2863(m, jj+67348, b9, jj+2139)
	a = m.M
	Q = 0
	N = b
	ao = ca
	goto d
U:
	eo = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[82])))
	dj = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[83])))
	jC = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, jB, dj, jC)
	a = m.M
	if ba == 0 {
		goto bi
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ep {
		F = ba
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ep + 1
	F = ba
V:
	jG = *(*int32)(unsafe.Add(a, uint32(F)+4))
	jH = m.G21
	if jG == jH {
		goto bj
	}
	ap = 0
	bb = F
	ew = b + 116
	ex = -2147483648
bk:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	d = Fn2861(m, bb, ew, ex)
	a = m.M
	if ap == ey {
		goto q
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ez {
		goto q
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eA
	if eA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
q:
	eB = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eB {
		goto W
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eC
	if eC != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
W:
	if d != 0 {
		goto bl
	}
	b9 = 100
	ca = f
	goto e
X:
	jA = *(*int32)(unsafe.Add(a, uint32(cf)+152))
	ei = m.T0[jA].(func(*base.Module, int32, int32) int32)(m, cf, 0)
	a = m.M
	if ei != 0 {
		f = ei
		goto U
	}
	ej = 99
	ek = m.G5
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < el {
		b9 = ej
		ca = ek
		goto e
	}
	em = m.G5
	*(*int32)(unsafe.Add(a, uint32(em))) = el + 1
	b9 = ej
	ca = em
	goto e
bm:
	if R == 0 {
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eg {
		goto b
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eh
	if eh != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto b
r:
	ec = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[84])))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[85])))
	if ed < 1 {
		goto X
	}
	jv = *(*int32)(unsafe.Add(a, uint32(cf)+16))
	if jv != 12 {
		goto X
	}
	ee = m.G1
	ef = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[85]))) = ef
	a9 = *(*int32)(unsafe.Add(a, uint32(ee+836948+ef<<2)+1868))
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(a9))) = 0
	jw = m.Env.PyObject_Init(m, a9, cf)
	a = m.M
	m.Env.PyObject_GC_Track(m, a9)
	a = m.M
	f = a9
	goto U
R:
	if l2 != 1 {
		goto bh
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	eb = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < eb {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = eb + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ce
	a8 = ce
	goto r
S:
	jq = m.G1
	jr = Fn2959(m, l3, l1+l2<<2, b+112, b+108, l2, dh, jq+67370)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if jr < 0 {
		goto bm
	}
	if l2 != 0 {
		a8 = R
		goto r
	}
	if R != 0 {
		a8 = R
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	cd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cd + 67370
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cd + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cd + 95378
	js = m.G10
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	ju = m.Env.PyErr_Format(m, jt, cd+94797, b+80)
	a = m.M
	goto b
bg:
	di = *(*int32)(unsafe.Add(a, uint32(l1)))
	ea = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < ea {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = ea + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = di
	goto S
bi:
	eq = m.Env.PyErr_Occurred(m)
	a = m.M
	if eq == 0 {
		goto Y
	}
	jD = m.G15
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = m.Env.PyErr_GivenExceptionMatches(m, eq, jE)
	a = m.M
	if jF != 0 {
		goto bp
	}
	b9 = 100
	ca = f
	goto e
Y:
	er = Fn2866(m, dj)
	a = m.M
	if er != 0 {
		F = er
		goto V
	}
	b9 = 100
	ca = f
	goto e
bp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
bj:
	dk = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(F)+12))
	es = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < es {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = es + 1
bq:
	et = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < et {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = et + 1
br:
	eu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eu {
		goto Z
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ev
	if ev != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Z:
	ap = dl
	bb = dk
	ew = b + 112
	ex = 1
	goto bk
bl:
	eD = 0
	l = m.Env.PyList_New(m, eD)
	a = m.M
	if l != 0 {
		goto bs
	}
	iX = 101
bt:
	iY = iX
	iZ = 0
bu:
	i0 = m.G1
	Fn2863(m, i0+67348, iY, i0+2139)
	a = m.M
	aW = 0
	aX = aW
	aY = b
	aZ = aW
	a0 = f
	a1 = aW
	b8 = d
	a2 = eD
	a3 = l
	a4 = iZ
	a5 = aW
	a6 = aW
	a7 = aW
aa:
	i1 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < i1 {
		goto ab
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = i2
	if i2 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
ab:
	if a3 == 0 {
		goto s
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < i3 {
		goto s
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = i4
	if i4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
s:
	if a4 == 0 {
		goto t
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < i5 {
		goto t
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = i6
	if i6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
t:
	if a2 == 0 {
		goto u
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < i7 {
		goto u
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = i8
	if i8 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
u:
	if a5 == 0 {
		goto v
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < i9 {
		goto v
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ja
	if ja != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
v:
	if a1 == 0 {
		goto w
	}
	jb = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jb {
		goto w
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = jc
	if jc != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
w:
	if a6 == 0 {
		goto x
	}
	jd = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < jd {
		goto x
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = je
	if je != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
x:
	if a7 == 0 {
		goto y
	}
	jf = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jf {
		goto y
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = jg
	if jg != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
y:
	if aZ == 0 {
		Q = aX
		N = aY
		ao = a0
		goto d
	}
	jh = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jh {
		Q = aX
		N = aY
		ao = a0
		goto d
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ji
	if ji != 0 {
		Q = aX
		N = aY
		ao = a0
		goto d
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	Q = aX
	N = aY
	ao = a0
	goto d
bs:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		iX = 102
		goto bt
	}
	eE = 0
	dm = m.Env.PyList_New(m, eE)
	a = m.M
	if dm == 0 {
		iY = 103
		iZ = u
		goto bu
	}
	aq = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if aq != 0 {
		goto bv
	}
	S = 0
	cI = S
	cJ = eE
	cK = S
	aB = dm
	cL = S
	cM = S
	cN = 103
	cO = S
	cP = S
	cQ = S
z:
	iM = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iM {
		goto ac
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = iN
	if iN != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ac:
	cR = cI
	cS = cL
	cT = 0
	cU = cK
	cV = cJ
	cW = cN
	cX = cO
	cY = cQ
	cZ = cM
	c0 = cP
ad:
	dW = 0
	if cS == dW {
		aC = cR
		aD = cT
		aE = cU
		aF = dW
		aG = cV
		aH = cW
		aI = cX
		aJ = cY
		aK = cZ
		aL = c0
		goto i
	}
	bx = cR
	by = cS
	bz = cT
	bA = cU
	bB = dW
	bC = cV
	bD = cW
	bE = cX
	bF = cY
	bG = cZ
	bH = c0
ae:
	iO = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < iO {
		aC = bx
		aD = bz
		aE = bA
		aF = bB
		aG = bC
		aH = bD
		aI = bE
		aJ = bF
		aK = bG
		aL = bH
		goto i
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = iP
	if iP != 0 {
		aC = bx
		aD = bz
		aE = bA
		aF = bB
		aG = bC
		aH = bD
		aI = bE
		aJ = bF
		aK = bG
		aL = bH
		goto i
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	aC = bx
	aD = bz
	aE = bA
	aF = bB
	aG = bC
	aH = bD
	aI = bE
	aJ = bF
	aK = bG
	aL = bH
i:
	if aD == 0 {
		bI = aC
		bJ = b
		bK = aE
		bL = aF
		bM = f
		bN = d
		bO = aG
		bP = l
		bQ = u
		bR = aH
		bS = aI
		bT = aJ
		bU = aK
		bV = aL
		goto A
	}
	aM = aC
	aN = aD
	aO = aE
	aP = aF
	aQ = aG
	aR = aH
	aS = aI
	aT = aJ
	aU = aK
	aV = aL
B:
	iQ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iQ {
		bI = aM
		bJ = b
		bK = aO
		bL = aP
		bM = f
		bN = d
		bO = aQ
		bP = l
		bQ = u
		bR = aR
		bS = aS
		bT = aT
		bU = aU
		bV = aV
		goto A
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = iR
	if iR != 0 {
		bI = aM
		bJ = b
		bK = aO
		bL = aP
		bM = f
		bN = d
		bO = aQ
		bP = l
		bQ = u
		bR = aR
		bS = aS
		bT = aT
		bU = aU
		bV = aV
		goto A
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	bI = aM
	bJ = b
	bK = aO
	bL = aP
	bM = f
	bN = d
	bO = aQ
	bP = l
	bQ = u
	bR = aR
	bS = aS
	bT = aT
	bU = aU
	bV = aV
A:
	if bI == 0 {
		ab = bJ
		ac = bK
		ad = bL
		ae = bM
		af = bN
		ag = bO
		ah = bP
		ai = bQ
		aj = bR
		ak = bS
		al = bT
		am = bU
		an = bV
		goto C
	}
	c1 = bI
	c2 = bJ
	c3 = bK
	c4 = bL
	c5 = bM
	c6 = bN
	c7 = bO
	c8 = bP
	c9 = bQ
	da = bR
	db = bS
	dc = bT
	dd = bU
	de = bV
bw:
	iS = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < iS {
		ab = c2
		ac = c3
		ad = c4
		ae = c5
		af = c6
		ag = c7
		ah = c8
		ai = c9
		aj = da
		ak = db
		al = dc
		am = dd
		an = de
		goto C
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = iT
	if iT != 0 {
		ab = c2
		ac = c3
		ad = c4
		ae = c5
		af = c6
		ag = c7
		ah = c8
		ai = c9
		aj = da
		ak = db
		al = dc
		am = dd
		an = de
		goto C
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	ab = c2
	ac = c3
	ad = c4
	ae = c5
	af = c6
	ag = c7
	ah = c8
	ai = c9
	aj = da
	ak = db
	al = dc
	am = dd
	an = de
C:
	if ad == 0 {
		bW = ab
		bX = ac
		bY = ae
		bZ = af
		b0 = ag
		b1 = ah
		b2 = ai
		b3 = aj
		b4 = ak
		b5 = al
		b6 = am
		b7 = an
		goto j
	}
	iU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iU {
		bW = ab
		bX = ac
		bY = ae
		bZ = af
		b0 = ag
		b1 = ah
		b2 = ai
		b3 = aj
		b4 = ak
		b5 = al
		b6 = am
		b7 = an
		goto j
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iV
	if iV != 0 {
		bW = ab
		bX = ac
		bY = ae
		bZ = af
		b0 = ag
		b1 = ah
		b2 = ai
		b3 = aj
		b4 = ak
		b5 = al
		b6 = am
		b7 = an
		goto j
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	bW = ab
	bX = ac
	bY = ae
	bZ = af
	b0 = ag
	b1 = ah
	b2 = ai
	b3 = aj
	b4 = ak
	b5 = al
	b6 = am
	b7 = an
j:
	dX = bW
	dY = bX
	dZ = bY
	d0 = b6
	d1 = bZ
	d2 = b0
	d3 = b1
	d4 = b2
	d5 = b3
	d6 = b4
	d7 = b7
	d8 = b5
af:
	iW = m.G1
	Fn2863(m, iW+67348, d5, iW+2139)
	a = m.M
	aX = 0
	aY = dX
	aZ = dY
	a0 = dZ
	a1 = d0
	b8 = d1
	a2 = d2
	a3 = d3
	a4 = d4
	a5 = d6
	a6 = d7
	a7 = d8
	goto aa
bv:
	eF = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eF {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = eF + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = dm
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = a8
	jI = m.G12
	eG = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < eG {
		goto by
	}
	jJ = m.G12
	*(*int32)(unsafe.Add(a, uint32(jJ))) = eG + 1
by:
	jK = m.G12
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = jK
	e = m.Env.PyList_New(m, int32(1))
	a = m.M
	if e == 0 {
		O = 0
		aM = O
		aN = aq
		aO = O
		aP = O
		aQ = O
		aR = 103
		aS = O
		aT = O
		aU = O
		aV = O
		goto B
	}
	jL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(jL))) = aq
	eH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eH != 0 {
		goto bz
	}
	bc = 0
	iB = bc
	iC = bc
	iD = bc
	iE = bc
	iF = bc
bA:
	iG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iG {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iG + 1
bB:
	aX = d
	aY = b
	aZ = iB
	a0 = f
	a1 = iC
	b8 = d
	a2 = e
	a3 = l
	a4 = u
	a5 = iF
	a6 = iD
	a7 = iE
	goto aa
D:
	cI = 0
	cJ = e
	cK = g
	aB = k
	cL = dU
	cM = G
	cN = dV
	cO = I
	cP = H
	cQ = C
	goto z
E:
	iK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iK {
		goto ag
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iL
	if iL != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ag:
	l9 = Fn2964(m)
	a = m.M
	if l9 != 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dS
	ma = m.G1
	mb = m.G24
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = m.Env.PyErr_Format(m, mc, ma+48057, b+32)
	a = m.M
bC:
	cR = 0
	cS = dR
	cT = ar
	cU = g
	cV = e
	cW = 105
	cX = I
	cY = C
	cZ = G
	c0 = H
	goto ad
ah:
	bW = b
	bX = g
	bY = f
	bZ = d
	b0 = e
	b1 = l
	b2 = u
	b3 = 106
	b4 = c
	b5 = C
	b6 = i
	b7 = j
	goto j
a:
	dX = b
	dY = A
	dZ = f
	d0 = i
	d1 = d
	d2 = e
	d3 = l
	d4 = u
	d5 = B
	d6 = c
	d7 = j
	d8 = n
	goto af
ai:
	A = g
	B = 113
	goto a
F:
	bx = dL
	by = dM
	bz = dN
	bA = dO
	bB = dP
	bC = e
	bD = dQ
	bE = c
	bF = n
	bG = i
	bH = j
	goto ae
aj:
	dL = 0
	dM = dK
	dN = dK
	dO = g
	dP = iI
	dQ = iJ
	goto F
ak:
	A = g
	B = 114
	goto a
al:
	A = g
	B = 115
	goto a
am:
	A = g
	B = 116
	goto a
an:
	A = g
	B = 118
	goto a
f:
	c1 = bt
	c2 = b
	c3 = bu
	c4 = bv
	c5 = f
	c6 = d
	c7 = e
	c8 = l
	c9 = u
	da = bw
	db = c
	dc = n
	dd = i
	de = j
	goto bw
ao:
	bt = p
	bu = o
	bv = iH
	bw = 120
	goto f
bz:
	ch = b + 116
	bd = 0
	dn = eH
	g = bd
	G = bd
	H = bd
	C = bd
	I = bd
bD:
	jM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if dn <= jM>>1 {
		goto bE
	}
	eI = dn + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = eI
	jN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	jO = *(*int32)(unsafe.Add(a, uint32(jN+eI<<2)))
	k = jO
bF:
	if k != 0 {
		goto bG
	}
	dX = b
	dY = g
	dZ = f
	d0 = G
	d1 = d
	d2 = e
	d3 = l
	d4 = u
	d5 = 105
	d6 = I
	d7 = H
	d8 = C
	goto af
bH:
	iB = bs
	iC = i
	iD = j
	iE = n
	iF = c
	goto bA
bE:
	jP = m.G1
	jQ = Fn2960(m, jP+837064, e)
	a = m.M
	k = jQ
	goto bF
bG:
	eJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jR = m.G31
	if eJ == jR {
		goto bI
	}
	jS = m.G30
	if eJ != jS {
		goto bJ
	}
	eK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if eK != 3 {
		be = eK
		goto ap
	}
	eL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < eM {
		do = eL
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = eM + 1
	jT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	do = jT
bK:
	cj = *(*int32)(unsafe.Add(a, uint32(do)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < eN {
		eO = do
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = eN + 1
	jU = *(*int32)(unsafe.Add(a, uint32(k)+12))
	eO = jU
bL:
	dp = *(*int32)(unsafe.Add(a, uint32(eO)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(dp)))
	if eP <= 1073741823 {
		eX = eP
		eY = cj
		ds = dp
		eZ = ci
		goto aq
	}
	bf = cj
	bg = dp
	bh = ci
ar:
	e0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e0 {
		i = bf
		j = bg
		c = bh
		goto k
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e1
	if e1 == 0 {
		e7 = k
		e8 = bf
		e9 = bg
		fa = bh
		goto as
	}
	i = bf
	j = bg
	c = bh
k:
	if I == 0 {
		goto G
	}
	fb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fb {
		goto G
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fc
	if fc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
G:
	if G == 0 {
		goto H
	}
	fd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fd {
		goto H
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fe
	if fe != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
H:
	if H == 0 {
		goto I
	}
	ff = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ff {
		goto I
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fg
	if fg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
I:
	fh = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[82])))
	dt = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[86])))
	j9 = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, j8, dt, j9)
	a = m.M
	if bj == 0 {
		goto bM
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fi {
		J = bj
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fi + 1
	J = bj
at:
	kd = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ke = m.G21
	if kd == ke {
		goto bN
	}
	T = 0
	at = J
	fp = -2147483648
	fq = ch
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	kf = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[87])))
	if U == 0 {
		fz = T
		fA = at
		goto bP
	}
	fr = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fr {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = fr + 1
bQ:
	n = m.Env.PyObject_Vectorcall(m, at, fq, fp, U)
	a = m.M
	if T == 0 {
		goto J
	}
	fs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fs {
		goto J
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ft
	if ft != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
J:
	fu = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fu {
		goto au
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fv
	if fv != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
au:
	fw = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fw {
		goto av
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fx
	if fx != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
av:
	if n != 0 {
		goto bR
	}
	fy = 0
	fz = fy
	fA = fy
bP:
	cR = fz
	cS = fA
	cT = 0
	cU = g
	cV = e
	cW = 106
	cX = c
	cY = C
	cZ = i
	c0 = j
	goto ad
as:
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
	i = e8
	j = e9
	c = fa
	goto k
bS:
	e2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e2 {
		goto aw
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e3
	if e3 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aw:
	j2 = m.G1
	e4 = 0
	j3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(j3)+112))
	ar = m.T0[cm].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if ar != 0 {
		goto bT
	}
	dR = e4
	dS = j2 + 24961
	dT = 0
	goto E
ax:
	dU = 0
	dV = 105
	goto D
bJ:
	r = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if r != 0 {
		goto bS
	}
	goto ax
aq:
	*(*int32)(unsafe.Add(a, uint32(ds))) = eX + 1
	bf = eY
	bg = ds
	bh = eZ
	goto ar
bU:
	ck = *(*int32)(unsafe.Add(a, uint32(k)+16))
	eU = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < eU {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = eU + 1
bV:
	cl = *(*int32)(unsafe.Add(a, uint32(k)+20))
	eV = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < eV {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = eV + 1
bW:
	dr = *(*int32)(unsafe.Add(a, uint32(k)+24))
	eW = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741824 <= eW {
		bf = cl
		bg = dr
		bh = ck
		goto ar
	}
	eX = eW
	eY = cl
	ds = dr
	eZ = ck
	goto aq
ap:
	if be < 4 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	jV = m.G1
	jW = m.G24
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	jY = m.Env.PyErr_Format(m, jX, jV+94881, b)
	a = m.M
	goto ax
bI:
	eQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if eQ == 3 {
		goto bU
	}
	be = eQ
	goto ap
bX:
	dq = 0
	eR = 105
	if be < dq {
		dU = dq
		dV = eR
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = be
	eS = m.G1
	if be == 1 {
		goto bY
	}
	eT = 24961
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eS + eT
	jZ = m.G24
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = m.Env.PyErr_Format(m, j0, eS+48057, b+16)
	a = m.M
	dU = dq
	dV = eR
	goto D
bY:
	eT = 95378
	goto bZ
bT:
	j4 = m.G1
	as = m.T0[cm].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if as == 0 {
		dR = e4
		dS = j4 + 95378
		dT = 1
		goto E
	}
	j5 = m.G1
	bi = m.T0[cm].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if bi == 0 {
		dR = as
		dS = j5 + 24961
		dT = 2
		goto E
	}
	j6 = m.T0[cm].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	j7 = Fn2961(m, j6, 3)
	a = m.M
	if !(0 <= j7) {
		bx = bi
		by = as
		bz = ar
		bA = g
		bB = r
		bC = e
		bD = 105
		bE = I
		bF = C
		bG = G
		bH = H
		goto ae
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < e5 {
		i = as
		j = bi
		c = ar
		goto k
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = e6
	if e6 != 0 {
		i = as
		j = bi
		c = ar
		goto k
	}
	e7 = r
	e8 = as
	e9 = bi
	fa = ar
	goto as
bM:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto b0
	}
	ka = m.G15
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = m.Env.PyErr_GivenExceptionMatches(m, fj, kb)
	a = m.M
	if kc == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	fk = Fn2866(m, dt)
	a = m.M
	if fk == 0 {
		goto ah
	}
	J = fk
	goto at
bN:
	du = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < fl {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = fl + 1
b1:
	fm = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < fm {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = fm + 1
b2:
	fn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fn {
		goto ay
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fo
	if fo != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ay:
	T = dv
	at = du
	fp = 1
	fq = b + 112
	goto bO
bR:
	if C == 0 {
		goto K
	}
	fB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fB {
		goto K
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fC
	if fC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	fD = m.Env.PySequence_Contains(m, l, n)
	a = m.M
	if !(0 <= fD) {
		A = g
		B = 110
		goto a
	}
	if fD == 1 {
		bs = g
		goto l
	}
	fE = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if fE <= cn {
		goto az
	}
	if cn <= fE>>1 {
		goto az
	}
	fF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fF {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fF + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = cn + 1
	kg = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(kg+cn<<2))) = n
b4:
	ki = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[88])))
	kj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(kj)+72))
	if fH == 0 {
		goto b5
	}
	kk = m.T0[fH].(func(*base.Module, int32, int32) int32)(m, d, fG)
	a = m.M
	v = kk
b6:
	if v == 0 {
		goto ai
	}
	fI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fI {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = fI + 1
b7:
	km = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[88])))
	kn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if fK == 0 {
		goto b8
	}
	ko = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, c, fJ)
	a = m.M
	au = ko
b9:
	if au != 0 {
		goto ca
	}
	dK = v
	iI = 0
	iJ = 113
	goto aj
l:
	iA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if iA != 0 {
		dn = iA
		g = bs
		G = i
		H = j
		C = n
		I = c
		goto bD
	}
	goto bH
az:
	kh = m.Env.PyList_Append(m, l, n)
	a = m.M
	if kh != -1 {
		goto b4
	}
	A = g
	B = 112
	goto a
b5:
	kl = m.Env.PyObject_GetAttr(m, d, fG)
	a = m.M
	v = kl
	goto b6
b8:
	kp = m.Env.PyObject_GetAttr(m, c, fJ)
	a = m.M
	au = kp
	goto b9
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	co = m.Env.PyObject_VectorcallMethod(m, kr, b+112, int32(-2147483646), int32(0))
	a = m.M
	fL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fL {
		goto aA
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fM
	if fM != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aA:
	fN = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fN {
		goto aB
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fO
	if fO != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aB:
	fP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fP {
		goto aC
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fQ
	if fQ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aC:
	if co == 0 {
		goto ai
	}
	fR = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < fR {
		goto aD
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = fS
	if fS != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
aD:
	ks = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[90])))
	kt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(kt)+72))
	if fU == 0 {
		goto cb
	}
	ku = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, d, fT)
	a = m.M
	s = ku
cc:
	if s == 0 {
		goto ak
	}
	fV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fV {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = fV + 1
cd:
	kw = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[90])))
	kx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(kx)+72))
	if fX == 0 {
		goto ce
	}
	ky = m.T0[fX].(func(*base.Module, int32, int32) int32)(m, c, fW)
	a = m.M
	av = ky
cf:
	if av != 0 {
		goto cg
	}
	aM = s
	aN = s
	aO = g
	aP = 0
	aQ = e
	aR = 114
	aS = c
	aT = n
	aU = i
	aV = j
	goto B
cb:
	kv = m.Env.PyObject_GetAttr(m, d, fT)
	a = m.M
	s = kv
	goto cc
ce:
	kz = m.Env.PyObject_GetAttr(m, c, fW)
	a = m.M
	av = kz
	goto cf
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = av
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	cp = m.Env.PyObject_VectorcallMethod(m, kB, b+112, int32(-2147483646), int32(0))
	a = m.M
	fY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fY {
		goto aE
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fZ
	if fZ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aE:
	f0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < f0 {
		goto aF
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = f1
	if f1 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aF:
	f2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f2 {
		goto aG
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = f3
	if f3 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aG:
	if cp == 0 {
		goto ak
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < f4 {
		goto aH
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = f5
	if f5 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
aH:
	kC = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[91])))
	kD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(kD)+72))
	if f7 == 0 {
		goto ch
	}
	kE = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, d, f6)
	a = m.M
	t = kE
ci:
	if t == 0 {
		goto al
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f8 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = f8 + 1
cj:
	kG = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[91])))
	kH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(kH)+72))
	if ga == 0 {
		goto ck
	}
	kI = m.T0[ga].(func(*base.Module, int32, int32) int32)(m, c, f9)
	a = m.M
	aw = kI
cl:
	if aw != 0 {
		goto cm
	}
	gb = 0
	dL = t
	dM = t
	dN = gb
	dO = g
	dP = gb
	dQ = 115
	goto F
ch:
	kF = m.Env.PyObject_GetAttr(m, d, f6)
	a = m.M
	t = kF
	goto ci
ck:
	kJ = m.Env.PyObject_GetAttr(m, c, f9)
	a = m.M
	aw = kJ
	goto cl
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aw
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	cq = m.Env.PyObject_VectorcallMethod(m, kL, b+112, int32(-2147483646), int32(0))
	a = m.M
	gc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gc {
		goto aI
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gd
	if gd != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aI:
	ge = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ge {
		goto aJ
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gf
	if gf != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aJ:
	gg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gg {
		goto aK
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gh
	if gh != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aK:
	if cq == 0 {
		goto al
	}
	gi = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < gi {
		goto aL
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = gj
	if gj != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
aL:
	kM = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[92])))
	kN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(kN)+72))
	if gl == 0 {
		goto cn
	}
	kO = m.T0[gl].(func(*base.Module, int32, int32) int32)(m, d, gk)
	a = m.M
	w = kO
co:
	if w == 0 {
		goto am
	}
	gm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gm {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = gm + 1
cp:
	kQ = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[92])))
	kR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(kR)+72))
	if gp == 0 {
		goto cq
	}
	kS = m.T0[gp].(func(*base.Module, int32, int32) int32)(m, c, gn)
	a = m.M
	ax = kS
cr:
	if ax != 0 {
		goto cs
	}
	dK = w
	iI = 0
	iJ = 116
	goto aj
cn:
	kP = m.Env.PyObject_GetAttr(m, d, gk)
	a = m.M
	w = kP
	goto co
cq:
	kT = m.Env.PyObject_GetAttr(m, c, gn)
	a = m.M
	ax = kT
	goto cr
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ax
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	cr = m.Env.PyObject_VectorcallMethod(m, kV, b+112, int32(-2147483646), int32(0))
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gq {
		goto aM
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gr
	if gr != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aM:
	gs = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gs {
		goto aN
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gt
	if gt != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aN:
	gu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gu {
		goto aO
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gv
	if gv != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aO:
	if cr == 0 {
		goto am
	}
	gw = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < gw {
		goto aP
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = gx
	if gx != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
aP:
	gy = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gy {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gy + 1
ct:
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gz
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	gA = m.Env.PyObject_VectorcallMethod(m, kX, b+112, int32(-2147483647), gz)
	a = m.M
	gB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gB {
		goto aQ
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gC
	if gC != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aQ:
	if gA == 0 {
		A = g
		B = 117
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = gA
	if cs == 0 {
		goto L
	}
	gD = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < gD {
		goto L
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = gE
	if gE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
L:
	gF = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[82])))
	dw = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[94])))
	kZ = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, kY, dw, kZ)
	a = m.M
	if bk == 0 {
		goto cu
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gG {
		K = bk
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = gG + 1
	K = bk
aR:
	k3 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	k4 = m.G21
	if k3 == k4 {
		goto cv
	}
	ay = K
	V = 0
	gN = -2147483648
	gO = ch
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	k5 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[95])))
	if W == 0 {
		gX = ay
		gY = V
		goto cx
	}
	gP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gP {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = gP + 1
cy:
	x = m.Env.PyObject_Vectorcall(m, ay, gO, gN, W)
	a = m.M
	if V == 0 {
		goto M
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gQ {
		goto M
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gR
	if gR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
M:
	gS = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gS {
		goto aS
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gT
	if gT != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aS:
	gU = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gU {
		goto aT
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gV
	if gV != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aT:
	if x != 0 {
		goto cz
	}
	gW = 0
	gX = gW
	gY = gW
cx:
	aC = gX
	aD = gY
	aE = g
	aF = 0
	aG = e
	aH = 118
	aI = c
	aJ = n
	aK = i
	aL = j
	goto i
cu:
	gH = m.Env.PyErr_Occurred(m)
	a = m.M
	if gH == 0 {
		goto cA
	}
	k0 = m.G15
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = m.Env.PyErr_GivenExceptionMatches(m, gH, k1)
	a = m.M
	if k2 == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cA:
	gI = Fn2866(m, dw)
	a = m.M
	if gI == 0 {
		goto an
	}
	K = gI
	goto aR
cv:
	dx = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(K)+12))
	gJ = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < gJ {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = gJ + 1
cB:
	gK = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < gK {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = gK + 1
cC:
	gL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gL {
		goto aU
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gM
	if gM != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aU:
	ay = dx
	V = dy
	gN = 1
	gO = b + 112
	goto cw
cz:
	gZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	k6 = m.G30
	if gZ == k6 {
		goto cD
	}
	k7 = m.G31
	if gZ != k7 {
		goto cE
	}
cD:
	g0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if g0 <= 1073741823 {
		goto cF
	}
	p = x
	cx = 0
	bl = 0
N:
	y = cx
	h = g
c:
	if bl != 0 {
		goto cG
	}
	la = *(*int32)(unsafe.Add(a, uint32(p)+4))
	lb = m.G30
	g7 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if la != lb {
		goto cH
	}
	if g7 <= y {
		goto m
	}
	lc = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(lc+y<<2)))
	g8 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if g8 < 1073741824 {
		dC = dA
		ha = g8
		goto aV
	}
	dD = dA
aW:
	Z = y + 1
	o = dD
cI:
	if h == 0 {
		goto O
	}
	im = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < im {
		goto O
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = in
	if in != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	io = 0
	lY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ip = m.Env.PySequence_Contains(m, lY, o)
	a = m.M
	if io <= ip {
		goto cJ
	}
	bt = p
	bu = o
	bv = io
	bw = 119
	goto f
aX:
	cI = iv
	cJ = e
	cK = iw
	aB = ix
	cL = iy
	cM = i
	cN = iz
	cO = c
	cP = j
	cQ = n
	goto z
aY:
	if 1073741823 < dz {
		p = cu
		cx = cv
		bl = cw
		goto N
	}
	g6 = dz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g6
	if g6 != 0 {
		p = cu
		cx = cv
		bl = cw
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = cu
	cx = cv
	bl = cw
	goto N
cE:
	g3 = 118
	g4 = 0
	ct = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if ct != 0 {
		goto cK
	}
	cI = 0
	cJ = e
	cK = g
	aB = x
	cL = g4
	cM = i
	cN = g3
	cO = c
	cP = j
	cQ = n
	goto z
cF:
	g1 = g0 + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = g1
	g2 = 0
	cu = x
	cv = g2
	dz = g1
	cw = g2
	goto aY
cK:
	k8 = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(k8)+112))
	if g5 == 0 {
		iv = ct
		iw = g
		ix = x
		iy = g4
		iz = g3
		goto aX
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(x)))
	cu = ct
	cv = -1
	dz = k9
	cw = g5
	goto aY
m:
	hd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hd {
		goto aZ
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = he
	if he != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aZ:
	lg = m.G12
	if j == lg {
		goto a0
	}
	lh = m.G11
	if j == lh {
		goto a0
	}
	li = m.G5
	if j != li {
		goto cL
	}
a0:
	lj = m.G12
	hg = base.B2i32(j == lj)
cM:
	if hg != 0 {
		goto g
	}
	hh = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[82])))
	dE = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[96])))
	ll = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, lk, dE, ll)
	a = m.M
	if bm == 0 {
		goto cN
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hi {
		D = bm
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = hi + 1
	D = bm
a1:
	lp = *(*int32)(unsafe.Add(a, uint32(D)+4))
	lq = m.G21
	if lp != lq {
		goto cO
	}
	cy = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(D)+12))
	hl = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hl {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = hl + 1
cP:
	hm = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < hm {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = hm + 1
cQ:
	hn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hn {
		goto a2
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ho
	if ho != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bn
	lr = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[95])))
	if hp == 0 {
		goto cR
	}
	hr = b + 112
	X = hp
	bo = bn
	bp = cy
	hs = 1
cS:
	ht = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ht {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ht + 1
cT:
	E = m.Env.PyObject_Vectorcall(m, bp, hr, hs, X)
	a = m.M
	if bo == 0 {
		goto P
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hu {
		goto P
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hv
	if hv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
P:
	hw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hw {
		goto a3
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hx
	if hx != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a3:
	hy = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hy {
		goto a4
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = hz
	if hz != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
a4:
	if E == 0 {
		goto n
	}
	lt = m.G12
	if E == lt {
		goto a5
	}
	lu = m.G11
	if E == lu {
		goto a5
	}
	lv = m.G5
	if E != lv {
		goto cU
	}
a5:
	lw = m.G12
	hD = base.B2i32(E == lw)
cV:
	hE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hE {
		goto a6
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hF
	if hF != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a6:
	if hD == 0 {
		goto g
	}
	lx = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[97])))
	ly = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(ly)+72))
	if hH == 0 {
		goto cW
	}
	lz = m.T0[hH].(func(*base.Module, int32, int32) int32)(m, d, hG)
	a = m.M
	q = lz
cX:
	if q != 0 {
		goto cY
	}
	A = h
	B = 122
	goto a
cG:
	hb = m.T0[bl].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if hb != 0 {
		Z = y
		o = hb
		goto cI
	}
	hc = m.Env.PyErr_Occurred(m)
	a = m.M
	if hc == 0 {
		goto m
	}
	ld = m.G25
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = Fn2885(m, hc, le)
	a = m.M
	if lf != 0 {
		goto cZ
	}
	bt = p
	bu = h
	bv = 0
	bw = 118
	goto f
aV:
	*(*int32)(unsafe.Add(a, uint32(dC))) = ha + 1
	dD = dC
	goto aW
cH:
	if g7 <= y {
		goto m
	}
	dB = *(*int32)(unsafe.Add(a, uint32(p+16+y<<2)))
	g9 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < g9 {
		dD = dB
		goto aW
	}
	dC = dB
	ha = g9
	goto aV
cZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
n:
	A = h
	B = 121
	goto a
cL:
	hf = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if hf < 0 {
		goto n
	}
	hg = hf
	goto cM
o:
	dL = cC
	dM = cD
	dN = 0
	dO = h
	dP = cE
	dQ = cF
	goto F
a7:
	cC = q
	cD = z
	cE = il
	cF = 122
	goto o
g:
	lI = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[98])))
	lJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(lJ)+72))
	if hV == 0 {
		goto c0
	}
	lK = m.T0[hV].(func(*base.Module, int32, int32) int32)(m, c, hU)
	a = m.M
	az = lK
c1:
	hW = 127
	if az == 0 {
		A = h
		B = hW
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	L = Fn2861(m, lN, ch, -2147483647)
	a = m.M
	hX = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hX {
		goto a8
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hY
	if hY != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a8:
	if L == 0 {
		A = h
		B = hW
		goto a
	}
	hZ = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[100])))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[101])))
	if h0 < 1 {
		goto a9
	}
	lO = *(*int32)(unsafe.Add(a, uint32(cB)+16))
	if lO != 32 {
		goto a9
	}
	h1 = m.G1
	h2 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[101]))) = h2
	Y = *(*int32)(unsafe.Add(a, uint32(h1+836948+h2<<2)+1904))
	dg = 0
	*(*int64)(unsafe.Add(a, uint32(Y)+24)) = dg
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = dg
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = dg
	*(*int64)(unsafe.Add(a, uint32(Y))) = dg
	lP = m.Env.PyObject_Init(m, Y, cB)
	a = m.M
	m.Env.PyObject_GC_Track(m, Y)
	a = m.M
	P = Y
c2:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = f
	h7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < h7 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = h7 + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = L
	h8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < h8 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = h8 + 1
c4:
	lR = m.G2
	bq = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[102])))
	lT = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[103])))
	lU = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[104])))
	lV = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[105])))
	lW = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[106])))
	aA = Fn2963(m, lS, lR+1502, lT, P, lU, lV, lW)
	a = m.M
	if aA == 0 {
		br = P
		goto Q
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < h9 {
		goto ba
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ia
	if ia != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ba:
	ib = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ib {
		goto bb
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ic
	if ic != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bb:
	lX = m.Env.PyList_Extend(m, e, aA)
	a = m.M
	if lX != -1 {
		goto c5
	}
	id = 0
	aM = id
	aN = aA
	aO = h
	aP = id
	aQ = e
	aR = 125
	aS = c
	aT = n
	aU = i
	aV = j
	goto B
cN:
	hj = m.Env.PyErr_Occurred(m)
	a = m.M
	if hj == 0 {
		goto c6
	}
	lm = m.G15
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	lo = m.Env.PyErr_GivenExceptionMatches(m, hj, ln)
	a = m.M
	if lo == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c6:
	hk = Fn2866(m, dE)
	a = m.M
	if hk == 0 {
		goto n
	}
	D = hk
	goto a1
c7:
	hC = 0
	cC = hC
	cD = D
	cE = hC
	cF = 121
	goto o
cR:
	iv = 0
	iw = h
	ix = bn
	iy = cy
	iz = 121
	goto aX
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dF
	ls = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[95])))
	if hq == dF {
		goto c7
	}
	hr = ch
	X = hq
	bo = dF
	bp = D
	hs = -2147483648
	goto cS
cU:
	hA = 0
	hB = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if hA <= hB {
		hD = hB
		goto cV
	}
	bt = E
	bu = h
	bv = hA
	bw = 121
	goto f
cW:
	lA = m.Env.PyObject_GetAttr(m, d, hG)
	a = m.M
	q = lA
	goto cX
cY:
	z = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if z == 0 {
		bt = q
		bu = h
		bv = 0
		bw = 123
		goto f
	}
	hI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hI {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hI + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = c
	dG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	hJ = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < hJ {
		hK = dG
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = hJ + 1
	lB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	hK = lB
c9:
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = hK
	lC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	lD = m.G30
	if lC != lD {
		goto da
	}
	hL = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if hL <= cz {
		goto bc
	}
	if cz <= hL>>1 {
		goto bc
	}
	hM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hM {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = hM + 1
db:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = cz + 1
	lE = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(lE+cz<<2))) = z
p:
	hQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hQ {
		goto bd
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hR
	if hR != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bd:
	hS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hS {
		goto g
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hT
	if hT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto g
da:
	lG = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	dH = 0
	cA = m.Env.PyObject_VectorcallMethod(m, lH, b+112, int32(-2147483646), dH)
	a = m.M
	if cA == dH {
		il = dH
		goto a7
	}
	hO = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < hO {
		goto p
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = hP
	if hP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	goto p
bc:
	hN = 0
	lF = m.Env.PyList_Append(m, q, z)
	a = m.M
	if hN <= lF {
		goto p
	}
	il = hN
	goto a7
c0:
	lL = m.Env.PyObject_GetAttr(m, c, hU)
	a = m.M
	az = lL
	goto c1
be:
	cC = 0
	cD = L
	cE = ig
	cF = dI
	goto o
c5:
	ij = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ij {
		bs = h
		goto l
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ik
	if ik != 0 {
		bs = h
		goto l
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	bs = h
	goto l
Q:
	dI = 126
	ie = m.G1
	Fn2863(m, ie+31750, dI, ie+2139)
	a = m.M
	ig = 0
	ih = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ih {
		goto be
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ii
	if ii != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	cC = 0
	cD = L
	cE = ig
	cF = dI
	goto o
a9:
	lQ = *(*int32)(unsafe.Add(a, uint32(cB)+152))
	h3 = m.T0[lQ].(func(*base.Module, int32, int32) int32)(m, cB, 0)
	a = m.M
	if h3 != 0 {
		P = h3
		goto c2
	}
	h4 = m.G5
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < h5 {
		br = h4
		goto Q
	}
	h6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h6))) = h5 + 1
	br = h6
	goto Q
cJ:
	if ip != 0 {
		y = Z
		h = o
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	lZ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	l4 = m.G30
	if lZ != l4 {
		goto dc
	}
	iq = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if iq <= cG {
		goto bf
	}
	if cG <= iq>>1 {
		goto bf
	}
	ir = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ir {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ir + 1
dd:
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = cG + 1
	l5 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(l5+cG<<2))) = o
	y = Z
	h = o
	goto c
dc:
	l7 = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	dJ = 0
	cH = m.Env.PyObject_VectorcallMethod(m, l8, b+112, int32(-2147483646), dJ)
	a = m.M
	if cH == dJ {
		iH = dJ
		goto ao
	}
	it = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < it {
		y = Z
		h = o
		goto c
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = iu
	if iu != 0 {
		y = Z
		h = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	y = Z
	h = o
	goto c
bf:
	is = 0
	l6 = m.Env.PyList_Append(m, aa, o)
	a = m.M
	if is <= l6 {
		y = Z
		h = o
		goto c
	}
	iH = is
	goto ao
}
func Fn4658(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, g0, b, c, g1, g2, bv, cz, g3, g4, g5, cA, g6, bw, g7, av int32
	var cB, cC, g8, g9, ha, cD, C, hb, cE, hc, cF, hd, he, z, cG, cH int32
	var cI, hf, hg, a6, bx, cJ, cK, cL, cM, cN, ag, aw, cO, hh, cP, ax int32
	var cQ, cR, cS, cT, by, cU, cV, ay, az, hi, hj, hk, hl, bz, aA, hm int32
	var hn, ho, hp, bA, bB, cW, hq, hr, cX, hs, ht, hu, a7, s, bC, cY int32
	var hv, hw, hx, H, bD, cZ, c0, hy, hz, hA, c1, c2, hB, hC, hD, bE int32
	var hE, hF, hG, c3, c4, bF, c5, hH, hI, c6, hJ, hK, hL, W, bG, hM int32
	var hN, hO, c7, c8, bH, c9, hP, hQ, da, hR, hS, hT, X, bI, hU, hV int32
	var hW, db, dc, bJ, dd, hX, hY, de, hZ, h0, h1, Y, df, h2, h3, h4 int32
	var dg, dh, a8, h5, h6, h7, h8, bK, di, h9, ia, dj, ib, ic, id, t int32
	var dk, dl, dm, ie, ig, dn, ah, do, bL, dp, dq, dr, ds, ih, ii, ij int32
	var dt, du, bM, dv, ik, il, dw, im, in, io, u, dx, dy, dz, ip, iq int32
	var dA, ai, dB, bN, dC, dD, dE, dF, ir, is, it, dG, dH, bO, dI, iu int32
	var iv, iw, aj, dJ, A, bP, dK, ix, iy, dL, iz, iA, iB, f, dM, iC int32
	var iD, dN, dO, dP, a9, dQ, iE, dR, iF, ba, bQ, bb, bc, dS, d, bd int32
	var aB, Z, iG, iH, dT, iI, bR, dU, bS, dV, dW, bT, bU, dX, dY, iJ int32
	var iK, iL, dZ, d0, iM, d1, ak, iN, be, iO, bV, d2, d3, bW, d4, iP int32
	var iQ, d5, iR, iS, iT, aa, d6, bX, iU, iV, iW, d7, d8, bY, d9, iX int32
	var iY, ea, iZ, i0, i1, ab, eb, i2, i3, i4, ec, ed, ee, i5, ef, bZ int32
	var i6, eg, i7, i8, k, eh, ei, b0, i9, ja, al, ej, b1, ek, el, em int32
	var en, eo, jb, jc, jd, ep, eq, bf, er, je, jf, jg, jh, ji, b2, aC int32
	var es, et, eu, b3, ev, ew, jj, jk, jl, jm, e, ex, ey, jn, jo, ez int32
	var eA, b4, eB, jp, eC, b5, eD, eE, aD, jq, jr, js, jt, b6, eF, eG int32
	var ju, jv, jw, b7, eH, b8, eI, b9, eJ, aE, eK, eL, l, eM, eN, jx int32
	var ca, cb, aF, eO, jy, jz, eP, eQ, eR, eS, aG, jA, jB, jC, bg, eT int32
	var eU, jD, cc, jE, bh, bi, eV, eW, jF, aH, jG, cd, aI, jH, jI, eX int32
	var jJ, jK, n, aJ, am, eY, an, eZ, bj, aK, jL, jM, aL, jN, e0, e1 int32
	var ao, bk, e2, e3, e4, jO, jP, jQ, ce, cf, jR, I, jS, e5, jT, e6 int32
	var jU, jV, D, e7, e8, jW, jX, cg, ch, e9, fa, fb, fc, ci, aM, fd int32
	var fe, ff, bl, fg, fh, fi, fj, jY, cj, jZ, j0, j1, j2, j3, aN, aO int32
	var j4, j5, j6, J, ac, j7, j8, j9, ka, kb, kc, E, bm, ad, kd, ke int32
	var kf, K, fk, kg, kh, ki, fl, fm, kj, kk, bn, ck, fn, fo, fp, fq int32
	var aP, cl, fr, fs, kl, km, kn, aQ, ft, fu, fv, fw, fx, fy, fz, fA int32
	var ko, fB, cm, kp, fC, kq, kr, B, fD, fE, ks, kt, cn, ku, kv, aR int32
	var fF, fG, fH, fI, fJ, F, kw, kx, ky, kz, kA, kB, ap, aq, kC, kD int32
	var kE, kF, ae, kG, kH, aS, fK, fL, fM, bo, fN, fO, fP, bp, fQ, fR int32
	var kI, fS, fT, kJ, co, kK, aT, fU, fV, kL, kM, kN, fW, cp, fX, L int32
	var cq, af, kO, kP, kQ, N, fY, fZ, kR, kS, kT, f0, f1, kU, kV, bq int32
	var br, f2, f3, f4, f5, f6, ar, aU, f7, kW, kX, kY, f8, aV, f9, ga int32
	var gb, gc, gd, ge, cr, gf, gg, kZ, gh, cs, k0, gi, k1, k2, v, gj int32
	var gk, k3, k4, k5, k6, aW, gl, ct, gm, gn, gp, gq, gr, gs, gt, k7 int32
	var gu, gv, gw, cu, k8, gx, gy, gz, gA, k9, la, lb, gB, as, at, au int32
	var aX, gC, o, cv, cw, cx, gD, p, q, g, h, i, j, gE, gF, gG int32
	var gH, gI, O, P, Q, R, S, T, lc, aY, aZ, a0, a1, a2, a3, a4 int32
	var gJ, gK, gL, gM, gN, gO, G, U, w, x, y, V, bs, gP, gQ, bt int32
	var gR, gS, gT, gU, gV, gW, ld, gX, a5, bu, cy, le, gY, gZ int32
	_, _, _ = jt, jw, lb
	r = 0
	g0 = m.G0
	b = g0 - 112
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	g1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch g1 {
	case 0:
		goto aI
	case 1:
		goto aJ
	default:
		gY = b
		gZ = r
	}
aK:
	m.G0 = gY + 112
	return gZ
G:
	le = *(*int32)(unsafe.Add(a, uint32(cy)+108))
	gY = cy
	gZ = le
	goto aK
i:
	*(*int32)(unsafe.Add(a, uint32(a5)+56)) = -1
	Fn4481(m, a5)
	a = m.M
	cy = bu
	goto G
d:
	bs = *(*int32)(unsafe.Add(a, uint32(x)+100))
	if bs == 0 {
		goto n
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gP {
		goto n
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gQ
	if gQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
n:
	bt = *(*int32)(unsafe.Add(a, uint32(x)+96))
	if bt == 0 {
		goto o
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gR {
		goto o
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gS
	if gS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
o:
	if w == 0 {
		goto p
	}
	gT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gT {
		goto p
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gU
	if gU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	if y == 0 {
		goto q
	}
	gV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gV {
		goto q
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gW
	if gW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
q:
	ld = *(*int32)(unsafe.Add(a, uint32(U)+88))
	if ld == 0 {
		a5 = G
		bu = x
		goto i
	}
	gX = m.G1
	Fn4648(m)
	a = m.M
	Fn4470(m, gX+58006, V, gX+1187)
	a = m.M
	a5 = G
	bu = x
	goto i
H:
	if a4 == 0 {
		goto r
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gJ {
		goto r
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gK
	if gK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
r:
	if a3 == 0 {
		goto s
	}
	gL = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gL {
		goto s
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gM
	if gM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
s:
	if a0 == 0 {
		G = l0
		U = aY
		w = aZ
		x = b
		y = a1
		V = a2
		goto d
	}
	gN = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gN {
		G = l0
		U = aY
		w = aZ
		x = b
		y = a1
		V = a2
		goto d
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gO
	if gO != 0 {
		G = l0
		U = aY
		w = aZ
		x = b
		y = a1
		V = a2
		goto d
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	G = l0
	U = aY
	w = aZ
	x = b
	y = a1
	V = a2
	goto d
e:
	lc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aY = O
	aZ = P
	a0 = Q
	a1 = R
	a2 = S
	a3 = T
	a4 = lc
	goto H
I:
	O = gE
	P = gF
	Q = gG
	R = gH
	S = gI
	T = 0
	goto e
a:
	gE = g
	gF = h
	gG = 0
	gH = i
	gI = j
	goto I
b:
	g = l1
	h = 0
	i = p
	j = q
	goto a
J:
	gD = 0
	g = l1
	h = gD
	i = gD
	j = 136
	goto a
t:
	cx = 0
	O = l1
	P = cx
	Q = cv
	R = cx
	S = cw
	T = cx
	goto e
c:
	g = l1
	h = 0
	i = o
	j = 166
	goto a
g:
	gC = 0
	g = l1
	h = gC
	i = gC
	j = aX
	goto a
f:
	O = l1
	P = 0
	Q = as
	R = at
	S = A
	T = au
	goto e
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gu
	gz = m.G1
	if cb != 0 {
		goto aM
	}
	gA = 24961
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gz + gA
	k9 = m.G24
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = m.Env.PyErr_Format(m, la, gz+48057, b+32)
	a = m.M
	gB = 0
	O = l1
	P = gB
	Q = d
	R = cu
	S = A
	T = gB
	goto e
K:
	gy = 0
	O = l1
	P = gy
	Q = d
	R = gx
	S = A
	T = gy
	goto e
L:
	gv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gv {
		goto M
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gw
	if gw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	cu = 0
	k8 = Fn4656(m)
	a = m.M
	if k8 == cu {
		goto aL
	}
	gx = cu
	goto K
N:
	kI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if kI != 0 {
		goto aO
	}
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fS
	fT = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[108])))
	co = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[109])))
	kK = *(*int32)(unsafe.Add(a, uint32(co)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, kJ, co, kK)
	a = m.M
	if aT == fS {
		goto aP
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fU {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = fU + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aT
	L = aT
aR:
	cq = 188
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		aX = cq
		goto g
	}
	kO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kP = m.G11
	kQ = m.G12
	if kO != 0 {
		goto aS
	}
	N = kP
aT:
	fY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fY {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = fY + 1
aU:
	fZ = 0
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[110])))
	kT = m.Env.PyDict_SetItem(m, af, kS, N)
	a = m.M
	if kT < fZ {
		gE = l1
		gF = fZ
		gG = af
		gH = N
		gI = cq
		goto I
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < f0 {
		goto O
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = f1
	if f1 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
O:
	kU = *(*int32)(unsafe.Add(a, uint32(L)+4))
	kV = m.G21
	if kU == kV {
		goto aV
	}
	f6 = b + 48 | 4
	ar = 0
	aU = L
	f7 = -2147483645
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	kW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kW
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kY
	f8 = 0
	aV = Fn4463(m, aU, f6, f7, f8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aV
	if ar == f8 {
		goto u
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < f9 {
		goto u
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ga
	if ga != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	gb = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gb {
		goto P
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gc
	if gc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
P:
	gd = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gd {
		goto Q
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ge
	if ge != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
Q:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cr
	if aV == cr {
		p = cr
		q = cq
		goto b
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gf {
		goto R
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gg
	if gg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
aO:
	kZ = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[112])))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+44))
	k0 = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(k0)+72))
	if gi == 0 {
		goto aX
	}
	k1 = m.T0[gi].(func(*base.Module, int32, int32) int32)(m, cs, gh)
	a = m.M
	v = k1
aY:
	gj = 189
	if v == 0 {
		aX = gj
		goto g
	}
	gk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gk {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = gk + 1
aZ:
	k3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k3
	k4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k4
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	aW = m.Env.PyObject_VectorcallMethod(m, k6, b+48, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aW
	gl = *(*int32)(unsafe.Add(a, uint32(v)))
	if gl < 1073741824 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
v:
	if aW == 0 {
		aX = gj
		goto g
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gq {
		goto S
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gr
	if gr != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
S:
	gs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < gt {
		a5 = l0
		bu = b
		goto i
	}
	k7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(k7))) = gt + 1
	a5 = l0
	bu = b
	goto i
T:
	if aS == 0 {
		goto w
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fK {
		goto w
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fL
	if fL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
w:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fM
	bo = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bo == fM {
		goto x
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fN {
		goto x
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fO
	if fO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
x:
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fP
	bp = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bp == fP {
		goto y
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fQ {
		goto y
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fR
	if fR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto N
z:
	n = 0
	Fn4440(m, n)
	a = m.M
	Fn4440(m, n)
	a = m.M
	Fn4440(m, n)
	a = m.M
	Fn4440(m, n)
	a = m.M
	Fn4440(m, n)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aJ
	if aJ == n {
		bj = n
		aK = n
		goto A
	}
	am = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	eY = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eY {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = eY + 1
a1:
	an = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = an
	if an != 0 {
		goto a2
	}
	bj = 0
	aK = am
A:
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[114])))
	aL = Fn4462(m, jM)
	a = m.M
	if aL != 0 {
		goto a3
	}
	aN = 182
	aO = n
j:
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn4636(m, l1, j4, j5, j6)
	a = m.M
	J = 0
	ac = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn4440(m, j7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	Fn4440(m, J)
	a = m.M
	Fn4440(m, aO)
	a = m.M
	Fn4440(m, J)
	a = m.M
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn4440(m, j8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn4440(m, j9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	Fn4642(m, ac, b+80, b+76, b+72)
	a = m.M
	Fn4633(m, ac, b+84, b+88, b+92)
	a = m.M
	ka = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ka != 0 {
		goto a4
	}
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[109])))
	E = Fn4462(m, kc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	bm = 188
	if E == 0 {
		ap = J
		aq = bm
		goto h
	}
	ad = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	if ad == 0 {
		ap = J
		aq = bm
		goto h
	}
	kd = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ke = m.G11
	kf = m.G12
	if kd != 0 {
		goto a5
	}
	K = ke
a6:
	fk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fk {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = fk + 1
a7:
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[110])))
	ki = m.Env.PyDict_SetItem(m, ad, kh, K)
	a = m.M
	if ki < 0 {
		ap = K
		aq = bm
		goto h
	}
	fl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fl {
		goto U
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fm
	if fm != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
U:
	kj = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kk = m.G21
	if kj == kk {
		goto a8
	}
	aP = E
	cl = 0
	fr = b + 48 | 4
	fs = -2147483645
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cl
	kl = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kl
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kn
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	aQ = Fn4463(m, aP, fr, fs, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aQ
	Fn4440(m, cl)
	a = m.M
	ft = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ft {
		goto V
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fu
	if fu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
V:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fw {
		goto W
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fx
	if fx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
W:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fy
	if aQ == fy {
		ap = fv
		aq = bm
		goto h
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fz {
		goto X
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fA
	if fA != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
a4:
	ko = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[112])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+44))
	kp = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(kp)+72))
	if fC == 0 {
		goto ba
	}
	kq = m.T0[fC].(func(*base.Module, int32, int32) int32)(m, cm, fB)
	a = m.M
	B = kq
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	fD = 189
	if B != 0 {
		goto bc
	}
	ap = 0
	aq = fD
h:
	kC = *(*int32)(unsafe.Add(a, uint32(b)+80))
	kD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	kE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4636(m, ac, kC, kD, kE)
	a = m.M
	kF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn4440(m, kF)
	a = m.M
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	kG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn4440(m, kG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	kH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn4440(m, kH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	g = ac
	h = ae
	i = ap
	j = aq
	goto a
aJ:
	eX = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	jJ = *(*int32)(unsafe.Add(a, uint32(c)+68))
	jK = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jK
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jJ
	if l2 != 0 {
		aS = eX
		goto T
	}
	goto z
aI:
	g2 = m.G5
	if l2 == g2 {
		goto bd
	}
	bv = 0
	cz = 135
	if l2 == bv {
		p = bv
		q = cz
		goto b
	}
	g3 = m.G1
	g4 = m.G10
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	m.Env.PyErr_SetString(m, g5, g3+56311)
	a = m.M
	g = l1
	h = 0
	i = bv
	j = cz
	goto a
bd:
	cA = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[108])))
	bw = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[115])))
	g7 = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, g6, bw, g7)
	a = m.M
	if av == 0 {
		goto be
	}
	cB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cB {
		C = av
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cB + 1
	C = av
Y:
	hb = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[116])))
	hc = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(hc)+72))
	if cF == 0 {
		goto bf
	}
	hd = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, C, cE)
	a = m.M
	z = hd
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	cG = 136
	if z == 0 {
		cv = C
		cw = cG
		goto t
	}
	cH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cH {
		goto Z
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cI
	if cI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Z:
	hf = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hg = m.G21
	if hf == hg {
		goto bh
	}
	cN = b + 52
	ag = 0
	aw = z
	cO = -2147483647
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	hh = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hh
	cP = 0
	ax = Fn4463(m, aw, cN, cO, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	if ag == cP {
		goto B
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cQ {
		goto B
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cR
	if cR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
B:
	cS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cS {
		goto aa
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cT
	if cT != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aa:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = by
	if ax == by {
		p = by
		q = cG
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cU {
		goto ab
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cV
	if cV != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ab:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ay
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	az = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[117])))
	hj = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[118])))
	hk = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[108])))
	hl = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[119])))
	bz = Fn4464(m, az+705700, 8, hi, c, hj, hk, hl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bz
	if bz != 0 {
		goto bj
	}
	G = l0
	U = l1
	w = ay
	x = b
	y = 0
	V = 140
	goto d
be:
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC == 0 {
		goto bk
	}
	g8 = m.G15
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = m.Env.PyErr_GivenExceptionMatches(m, cC, g9)
	a = m.M
	if ha == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	cD = Fn4473(m, bw)
	a = m.M
	if cD == 0 {
		goto J
	}
	C = cD
	goto Y
bf:
	he = m.Env.PyObject_GetAttr(m, C, cE)
	a = m.M
	z = he
	goto bg
bh:
	a6 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cJ {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cJ + 1
bl:
	cK = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cK {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cK + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a6
	cL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cL {
		goto ac
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cM
	if cM != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ac:
	cN = b + 48
	ag = bx
	aw = a6
	cO = 2
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bz
	aA = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[120])))
	hn = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[118])))
	ho = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[108])))
	hp = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[121])))
	bA = Fn4464(m, aA+705716, 8, hm, c, hn, ho, hp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bA
	if bA == 0 {
		G = l0
		U = l1
		w = ay
		x = b
		y = 0
		V = 150
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cW = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	hq = m.G9
	hr = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[122])))
	if cW == hq {
		goto bn
	}
	hs = m.G32
	if cW != hs {
		goto bo
	}
bn:
	ht = Fn4655(m, bB, cX)
	a = m.M
	a7 = ht
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a7
	if a7 != 0 {
		goto bq
	}
	G = l0
	U = l1
	w = ay
	x = b
	y = 0
	V = 164
	goto d
bo:
	hu = m.Env.PyObject_GetItem(m, bB, cX)
	a = m.M
	a7 = hu
	goto bp
bq:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a7
	s = m.Env.X_PyDict_NewPresized(m, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	if s == 0 {
		G = l0
		U = l1
		w = ay
		x = b
		y = 0
		V = 166
		goto d
	}
	bC = 0
	cY = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[123])))
	hw = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[124])))
	hx = m.Env.PyDict_SetItem(m, s, hv, hw)
	a = m.M
	if hx < bC {
		o = bC
		goto c
	}
	H = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	bD = 167
	if H == 0 {
		p = bC
		q = bD
		goto b
	}
	cZ = 0
	c0 = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[125])))
	hz = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[126])))
	hA = m.Env.PyDict_SetItem(m, H, hy, hz)
	a = m.M
	if hA < cZ {
		p = cZ
		q = bD
		goto b
	}
	c1 = 0
	c2 = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[127])))
	hC = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[128])))
	hD = m.Env.PyDict_SetItem(m, H, hB, hC)
	a = m.M
	if hD < c1 {
		p = c1
		q = bD
		goto b
	}
	bE = 0
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[129])))
	hG = m.Env.PyDict_SetItem(m, s, hF, H)
	a = m.M
	if hG < bE {
		o = bE
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c3 {
		goto ad
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c4
	if c4 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ad:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	c5 = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	hH = m.G9
	hI = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[130])))
	if c5 == hH {
		goto br
	}
	hJ = m.G32
	if c5 != hJ {
		goto bs
	}
br:
	hK = Fn4655(m, bF, c6)
	a = m.M
	W = hK
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	if W != 0 {
		goto bu
	}
	g = l1
	h = 0
	i = bE
	j = 168
	goto a
bs:
	hL = m.Env.PyObject_GetItem(m, bF, c6)
	a = m.M
	W = hL
	goto bt
bu:
	bG = 0
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[130])))
	hO = m.Env.PyDict_SetItem(m, s, hN, W)
	a = m.M
	if hO < bG {
		o = bG
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c7 {
		goto ae
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c8
	if c8 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ae:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	c9 = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	hP = m.G9
	hQ = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[131])))
	if c9 == hP {
		goto bv
	}
	hR = m.G32
	if c9 != hR {
		goto bw
	}
bv:
	hS = Fn4655(m, bH, da)
	a = m.M
	X = hS
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	if X != 0 {
		goto by
	}
	g = l1
	h = 0
	i = bG
	j = 169
	goto a
bw:
	hT = m.Env.PyObject_GetItem(m, bH, da)
	a = m.M
	X = hT
	goto bx
by:
	bI = 0
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[131])))
	hW = m.Env.PyDict_SetItem(m, s, hV, X)
	a = m.M
	if hW < bI {
		o = bI
		goto c
	}
	db = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < db {
		goto af
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dc
	if dc != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
af:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dd = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	hX = m.G9
	hY = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[132])))
	if dd == hX {
		goto bz
	}
	hZ = m.G32
	if dd != hZ {
		goto bA
	}
bz:
	h0 = Fn4655(m, bJ, de)
	a = m.M
	Y = h0
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	if Y != 0 {
		goto bC
	}
	g = l1
	h = 0
	i = bI
	j = 170
	goto a
bA:
	h1 = m.Env.PyObject_GetItem(m, bJ, de)
	a = m.M
	Y = h1
	goto bB
bC:
	df = 0
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[132])))
	h4 = m.Env.PyDict_SetItem(m, s, h3, Y)
	a = m.M
	if h4 < df {
		o = df
		goto c
	}
	dg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dg {
		goto ag
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dh
	if dh != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ag:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a8
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[122])))
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	h8 = m.Env.PyDict_SetItem(m, s, h6, h7)
	a = m.M
	if h8 < a8 {
		o = a8
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	di = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	h9 = m.G9
	ia = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[133])))
	if di == h9 {
		goto bD
	}
	ib = m.G32
	if di != ib {
		goto bE
	}
bD:
	ic = Fn4655(m, bK, dj)
	a = m.M
	t = ic
bF:
	dk = 172
	if t == 0 {
		p = a8
		q = dk
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dl {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dl + 1
bG:
	dm = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	dn = 0
	ah = m.Env.PyObject_VectorcallMethod(m, ig, b+48, int32(-2147483646), dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	do = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < do {
		goto C
	}
	bL = do + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bL
	if bL != 0 {
		dq = bL
		goto bH
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dp {
		goto C
	}
	dq = dp
bH:
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dr
	if dr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	if ah == 0 {
		p = dn
		q = dk
		goto b
	}
	ds = 0
	ih = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[133])))
	ij = m.Env.PyDict_SetItem(m, s, ii, ah)
	a = m.M
	if ij < ds {
		o = ds
		goto c
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dt {
		goto ah
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = du
	if du != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	ik = m.G9
	il = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[136])))
	if dv == ik {
		goto bI
	}
	im = m.G32
	if dv != im {
		goto bJ
	}
bI:
	in = Fn4655(m, bM, dw)
	a = m.M
	u = in
bK:
	dx = 173
	if u == 0 {
		aX = dx
		goto g
	}
	dy = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dy {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dy + 1
bL:
	dz = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	dA = 0
	ai = m.Env.PyObject_VectorcallMethod(m, iq, b+48, int32(-2147483646), dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	dB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dB {
		goto D
	}
	bN = dB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bN
	if bN != 0 {
		dD = bN
		goto bM
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dC {
		goto D
	}
	dD = dC
bM:
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dE
	if dE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	if ai == 0 {
		p = dA
		q = dx
		goto b
	}
	dF = 0
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[137])))
	it = m.Env.PyDict_SetItem(m, s, is, ai)
	a = m.M
	if it < dF {
		o = dF
		goto c
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dG {
		goto ai
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dH
	if dH != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ai:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bO
	dI = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[138])))
	iv = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[139])))
	iw = m.Env.PyDict_SetItem(m, s, iu, iv)
	a = m.M
	if iw < bO {
		o = bO
		goto c
	}
	aj = 0
	dJ = m.Env.PyList_New(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dJ
	A = 175
	if dJ == aj {
		p = aj
		q = A
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dK = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	ix = m.G9
	iy = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[140])))
	if dK == ix {
		goto bN
	}
	iz = m.G32
	if dK != iz {
		goto bO
	}
bN:
	iA = Fn4655(m, bP, dL)
	a = m.M
	f = iA
bP:
	if f == 0 {
		p = aj
		q = A
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iC = m.G30
	if dM == iC {
		goto bQ
	}
	iD = m.G31
	if dM != iD {
		goto bR
	}
bQ:
	dN = *(*int32)(unsafe.Add(a, uint32(f)))
	if dN <= 1073741823 {
		goto bS
	}
	d = f
	bd = 0
	aB = 0
E:
	Z = bd
bT:
	if aB != 0 {
		goto bU
	}
	iG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iH = m.G30
	dT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if iG != iH {
		goto bV
	}
	if dT <= Z {
		goto k
	}
	iI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(iI+Z<<2)))
	dU = *(*int32)(unsafe.Add(a, uint32(bR)))
	if dU < 1073741824 {
		dW = dU
		bT = bR
		goto aj
	}
	bU = bR
ak:
	e = bU
	ex = Z + 1
bW:
	ey = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jn = m.G31
	if ey == jn {
		goto bX
	}
	jo = m.G30
	if ey != jo {
		goto bY
	}
	ez = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ez != 2 {
		aD = ez
		goto al
	}
	eA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < eB {
		eC = eA
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = eB + 1
	jp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eC = jp
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(b5)))
	if eD <= 1073741823 {
		b9 = b5
		eJ = eD
		goto am
	}
	aE = b5
an:
	eK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eK {
		aG = aE
		goto l
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eL
	if eL == 0 {
		eR = aE
		eS = e
		goto ao
	}
	aG = aE
l:
	jA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = jB
	Fn4440(m, jA)
	a = m.M
	jC = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	Fn4440(m, jC)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eT = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eT {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = eT + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bg
	eU = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jD
	cc = 0
	jE = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[135])))
	bh = m.Env.PyObject_VectorcallMethod(m, jE, b+48, int32(-2147483646), cc)
	a = m.M
	Fn4440(m, bg)
	a = m.M
	if bh == cc {
		gx = cc
		goto K
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+56))
	eV = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eV {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = eV + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bi
	eW = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jF
	aH = 0
	jG = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[135])))
	cd = m.Env.PyObject_VectorcallMethod(m, jG, b+48, int32(-2147483646), aH)
	a = m.M
	Fn4440(m, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	if cd == aH {
		as = d
		at = aH
		au = bh
		goto f
	}
	aI = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aI
	if aI == 0 {
		O = l1
		P = cd
		Q = d
		R = aH
		S = A
		T = bh
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+20)) = cd
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = bh
	jH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	jI = Fn4659(m, jH, aI)
	a = m.M
	if jI != 0 {
		cv = d
		cw = A
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	Z = ex
	goto bT
bE:
	id = m.Env.PyObject_GetItem(m, bK, dj)
	a = m.M
	t = id
	goto bF
bJ:
	io = m.Env.PyObject_GetItem(m, bM, dw)
	a = m.M
	u = io
	goto bK
bO:
	iB = m.Env.PyObject_GetItem(m, bP, dL)
	a = m.M
	f = iB
	goto bP
ap:
	if 1073741823 < bQ {
		d = ba
		bd = bb
		aB = bc
		goto E
	}
	dS = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dS
	if dS != 0 {
		d = ba
		bd = bb
		aB = bc
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = ba
	bd = bb
	aB = bc
	goto E
bR:
	a9 = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if a9 != 0 {
		goto b2
	}
	dQ = 0
	O = l1
	P = dQ
	Q = dQ
	R = aj
	S = A
	T = f
	goto e
bS:
	dO = dN + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = dO
	dP = 0
	ba = f
	bQ = dO
	bb = dP
	bc = dP
	goto ap
b2:
	iE = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(iE)+112))
	if dR == 0 {
		as = a9
		at = aj
		au = f
		goto f
	}
	iF = *(*int32)(unsafe.Add(a, uint32(f)))
	ba = a9
	bQ = iF
	bb = -1
	bc = dR
	goto ap
k:
	dZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dZ {
		goto aq
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d0
	if d0 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aq:
	iM = m.G1
	d1 = 0
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[140])))
	be = *(*int32)(unsafe.Add(a, uint32(b)+100))
	iO = m.Env.PyDict_SetItem(m, ak, iN, be)
	a = m.M
	if d1 <= iO {
		goto b3
	}
	bV = 0
	aY = l1
	aZ = bV
	a0 = bV
	a1 = d1
	a2 = 166
	a3 = bV
	a4 = ak
	goto H
bU:
	dX = m.T0[aB].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if dX != 0 {
		e = dX
		ex = Z
		goto bW
	}
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto k
	}
	iJ = m.G25
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = Fn4504(m, dY, iK)
	a = m.M
	if iL == 0 {
		cv = d
		cw = A
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
aj:
	*(*int32)(unsafe.Add(a, uint32(bT))) = dW + 1
	bU = bT
	goto ak
bV:
	if dT <= Z {
		goto k
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d+16+Z<<2)))
	dV = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < dV {
		bU = bS
		goto ak
	}
	dW = dV
	bT = bS
	goto aj
b3:
	d2 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < d2 {
		goto ar
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = d3
	if d3 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ar:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d4 = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	iP = m.G9
	iQ = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[141])))
	if d4 == iP {
		goto b4
	}
	iR = m.G32
	if d4 != iR {
		goto b5
	}
b4:
	iS = Fn4655(m, bW, d5)
	a = m.M
	aa = iS
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	if aa != 0 {
		goto b7
	}
	d6 = 0
	g = l1
	h = d6
	i = d6
	j = 176
	goto a
b5:
	iT = m.Env.PyObject_GetItem(m, bW, d5)
	a = m.M
	aa = iT
	goto b6
b7:
	bX = 0
	iU = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[141])))
	iW = m.Env.PyDict_SetItem(m, ak, iV, aa)
	a = m.M
	if iW < bX {
		o = bX
		goto c
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d7 {
		goto as
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d8
	if d8 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
as:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d9 = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	iX = m.G9
	iY = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[142])))
	if d9 == iX {
		goto b8
	}
	iZ = m.G32
	if d9 != iZ {
		goto b9
	}
b8:
	i0 = Fn4655(m, bY, ea)
	a = m.M
	ab = i0
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	if ab != 0 {
		goto cb
	}
	g = l1
	h = 0
	i = bX
	j = 177
	goto a
b9:
	i1 = m.Env.PyObject_GetItem(m, bY, ea)
	a = m.M
	ab = i1
	goto ca
cb:
	eb = 0
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[142])))
	i4 = m.Env.PyDict_SetItem(m, ak, i3, ab)
	a = m.M
	if i4 < eb {
		o = eb
		goto c
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ec {
		goto at
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ed
	if ed != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
at:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ee
	i5 = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[143])))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	i6 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(i6)+72))
	if eg == ee {
		goto cc
	}
	i7 = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, bZ, ef)
	a = m.M
	k = i7
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	eh = 178
	if k == 0 {
		aX = eh
		goto g
	}
	ei = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ei {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ei + 1
ce:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b0
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	al = m.Env.PyObject_VectorcallMethod(m, ja, b+48, int32(-2147483647), b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	ej = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ej {
		goto F
	}
	b1 = ej + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b1
	if b1 != 0 {
		el = b1
		goto cf
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ek {
		goto F
	}
	el = ek
cf:
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = em
	if em != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = en
	if al == en {
		p = b0
		q = eh
		goto b
	}
	eo = 0
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[143])))
	jd = m.Env.PyDict_SetItem(m, ak, jc, al)
	a = m.M
	if jd < eo {
		o = eo
		goto c
	}
	ep = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ep {
		goto au
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eq
	if eq != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	Fn4634(m, l1, b+92, b+88, b+84)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(c)+44))
	er = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < er {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = er + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bf
	je = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = je
	jf = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jf
	jg = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jg
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[145])))
	b2 = 0
	aC = m.Env.PyObject_VectorcallMethod(m, ji, b+48, int32(-2147483644), b2)
	a = m.M
	Fn4440(m, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b2
	if aC == b2 {
		goto z
	}
	es = Fn4647(m, l0, aC, b+108)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < et {
		goto av
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eu
	if eu != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if es == 1 {
		goto ch
	}
	if es != 0 {
		goto z
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ev = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ev {
		goto aw
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = ew
	if ew != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	jj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aS = jj
	goto T
cc:
	i8 = m.Env.PyObject_GetAttr(m, bZ, ef)
	a = m.M
	k = i8
	goto cd
ch:
	jk = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = jm
	Fn4491(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	cy = b
	goto G
ao:
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
	aG = eR
	goto l
bY:
	l = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if l != 0 {
		goto ci
	}
	as = d
	at = 0
	au = e
	goto f
am:
	*(*int32)(unsafe.Add(a, uint32(b9))) = eJ + 1
	aE = b9
	goto an
cj:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b7
	eH = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < eH {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = eH + 1
ck:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	eI = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741824 <= eI {
		aE = b8
		goto an
	}
	b9 = b8
	eJ = eI
	goto am
al:
	if aD < 3 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	jq = m.G1
	jr = m.G24
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	jt = m.Env.PyErr_Format(m, js, jq+94881, b)
	a = m.M
	as = d
	at = 0
	au = e
	goto f
bX:
	eE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eE == 2 {
		goto cj
	}
	aD = eE
	goto al
cl:
	b6 = 0
	if aD < b6 {
		as = d
		at = b6
		au = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
	eF = m.G1
	if aD == 1 {
		goto cm
	}
	eG = 24961
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eF + eG
	ju = m.G24
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_Format(m, jv, eF+48057, b+16)
	a = m.M
	as = d
	at = b6
	au = e
	goto f
cm:
	eG = 95378
	goto cn
ci:
	eM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eM {
		goto ax
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eN
	if eN != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ax:
	jx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(jx)+112))
	cb = m.T0[ca].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cb
	if cb == 0 {
		gu = 0
		goto L
	}
	aF = m.T0[ca].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if aF == 0 {
		gu = 1
		goto L
	}
	eO = 0
	jy = m.T0[ca].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	jz = Fn4653(m, jy, 2)
	a = m.M
	if jz < eO {
		O = l1
		P = aF
		Q = d
		R = l
		S = A
		T = eO
		goto e
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eP {
		aG = aF
		goto l
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eQ
	if eQ != 0 {
		aG = aF
		goto l
	}
	eR = aF
	eS = l
	goto ao
a2:
	eZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eZ {
		bj = an
		aK = am
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = eZ + 1
	bj = an
	aK = am
	goto A
a3:
	jN = Fn4504(m, aK, aL)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e0 {
		goto ay
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = e1
	if e1 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ay:
	Fn4498(m, l1, aK, aJ, bj)
	a = m.M
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	if jN == ao {
		goto co
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = e2
	if bk == e2 {
		goto m
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < e3 {
		goto m
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = e4
	if e4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
m:
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn4636(m, l1, j1, j2, j3)
	a = m.M
	goto N
co:
	jO = m.G15
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = Fn4635(m, l1, jP)
	a = m.M
	if jQ == 0 {
		aN = 181
		aO = ao
		goto j
	}
	ce = m.G1
	Fn4470(m, ce+57983, 181, ce+1187)
	a = m.M
	Fn4633(m, l1, b+96, b+100, b+104)
	a = m.M
	cf = 185
	jR = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[146])))
	I = Fn4462(m, jR)
	a = m.M
	if I == 0 {
		aN = cf
		aO = ao
		goto j
	}
	jS = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[147])))
	jT = *(*int32)(unsafe.Add(a, uint32(I)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(jT)+72))
	if e6 == 0 {
		goto cp
	}
	jU = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, I, e5)
	a = m.M
	D = jU
cq:
	if D != 0 {
		goto cr
	}
	aN = cf
	aO = I
	goto j
cp:
	jV = m.Env.PyObject_GetAttr(m, I, e5)
	a = m.M
	D = jV
	goto cq
cr:
	e7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e7 {
		goto az
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e8
	if e8 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
az:
	jW = *(*int32)(unsafe.Add(a, uint32(D)+4))
	jX = m.G21
	if jW == jX {
		goto cs
	}
	ci = 0
	aM = D
	fd = b + 52
	fe = -2147483648
ct:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ff
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ci
	bl = Fn4463(m, aM, fd, fe, ff)
	a = m.M
	Fn4440(m, ci)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fg {
		goto aA
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fh
	if fh != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aA:
	if bl != 0 {
		goto cu
	}
	aN = cf
	aO = 0
	goto j
cs:
	cg = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(D)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < e9 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = e9 + 1
cv:
	fa = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fa {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = fa + 1
cw:
	fb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fb {
		goto aB
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fc
	if fc != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aB:
	ci = ch
	aM = cg
	fd = b + 48
	fe = 1
	goto ct
cu:
	fi = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fi {
		goto aC
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fj
	if fj != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aC:
	jY = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn4440(m, jY)
	a = m.M
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cj
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn4440(m, jZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cj
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn4440(m, j0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cj
	goto m
a5:
	K = kf
	goto a6
a8:
	bn = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fn = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < fn {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = fn + 1
cx:
	fo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fo {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = fo + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bn
	fp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fp {
		goto aD
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fq
	if fq != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aD:
	aP = bn
	cl = ck
	fr = b + 48
	fs = 4
	goto a9
ba:
	kr = m.Env.PyObject_GetAttr(m, cm, fB)
	a = m.M
	B = kr
	goto bb
bc:
	fE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fE {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = fE + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
	ks = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kt
	cn = 0
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[113])))
	aR = m.Env.PyObject_VectorcallMethod(m, kv, b+48, int32(-2147483645), cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	Fn4440(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cn
	fF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fF {
		goto aE
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fG
	if fG != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aE:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fH
	if aR == fH {
		ap = cn
		aq = fD
		goto h
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fI {
		goto aF
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fJ
	if fJ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aF:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	kw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	kx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ky = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4636(m, ac, kw, kx, ky)
	a = m.M
	kz = *(*int32)(unsafe.Add(a, uint32(b)+84))
	kA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	kB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn4498(m, ac, kz, kA, kB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	g = ac
	h = F
	i = F
	j = aN
	goto a
aP:
	fV = m.Env.PyErr_Occurred(m)
	a = m.M
	if fV == 0 {
		goto aG
	}
	kL = m.G15
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = m.Env.PyErr_GivenExceptionMatches(m, fV, kM)
	a = m.M
	if kN != 0 {
		goto cA
	}
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fW
	fX = fW
cB:
	g = l1
	h = 0
	i = fX
	j = 188
	goto a
aG:
	cp = Fn4473(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cp
	if cp != 0 {
		L = cp
		goto aR
	}
	fX = 0
	goto cB
cA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aG
aS:
	N = kQ
	goto aT
aV:
	bq = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(L)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < f2 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = f2 + 1
cC:
	f3 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < f3 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = f3 + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = br
	f4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < f4 {
		goto aH
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = f5
	if f5 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aH:
	f6 = b + 48
	ar = bq
	aU = br
	f7 = 4
	goto aW
aX:
	k2 = m.Env.PyObject_GetAttr(m, cs, gh)
	a = m.M
	v = k2
	goto aY
a0:
	ct = gl + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ct
	if ct == 0 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	gn = ct
cF:
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gp
	if gp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto v
cE:
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	gm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gm {
		goto v
	}
	gn = gm
	goto cF
aM:
	gA = 95378
	goto aN
}
func Fn6523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hA, b, cz, hB, aY, cA, by, cB, bz, cC, bA, hC, hD, bB, cD, bC int32
	var cE, aZ, hE, hF, hG, bD, hH, hI, cF, bE, bF, cG, hJ, cH, cI, bG int32
	var ah, ai, hK, hL, hM, hN, cJ, d, c, bH, hO, cK, hP, cL, hQ, hR int32
	var S, bI, cM, cN, hS, hT, cO, hU, cP, hV, hW, s, hX, hY, hZ, h0 int32
	var cQ, cR, cS, cT, cU, bJ, cV, bK, h1, h2, aB, cW, cX, cY, cZ, h3 int32
	var c0, h4, c1, h5, c2, h6, h7, x, c3, h8, h9, a0, bL, c4, c5, c6 int32
	var c7, bM, c8, aC, c9, bN, aj, da, db, T, a1, dc, dd, ia, U, de int32
	var ib, ic, df, dg, dh, bO, ak, di, dj, dk, bP, id, dl, a2, bQ, ie int32
	var ig, ih, dm, dn, ii, ij, al, do, dp, dq, am, dr, ds, aD, ik, il int32
	var im, in, dt, io, du, ip, iq, V, dv, ir, is, dw, dx, dy, a3, dz int32
	var it, iu, aE, a4, dA, dB, dC, iv, iw, dD, e, dE, dF, dG, ix, iy int32
	var iz, dH, iA, dI, dJ, dK, iB, bR, iC, aF, dL, dM, iD, iE, iF, dN int32
	var y, iG, dO, iH, dP, iI, iJ, w, dQ, dR, dS, iK, iL, a5, a6, dT int32
	var dU, dV, dW, an, aG, dX, dY, iM, iN, dZ, aH, d0, d1, d2, d3, d4 int32
	var ao, d5, d6, aI, iO, bS, W, iP, d7, bT, d8, bU, d9, iQ, X, g int32
	var p, iR, ea, iS, eb, iT, iU, t, ec, iV, iW, a7, ed, bV, ee, ef int32
	var eg, eh, ei, ej, ek, el, em, en, eo, bW, ep, eq, er, z, es, iX int32
	var a8, Y, L, iY, et, iZ, i0, i1, i2, i3, bX, eu, bY, ev, i4, ew int32
	var bZ, ex, i5, i6, b0, a9, i7, b1, i8, aJ, ey, ez, i9, ja, jb, eA int32
	var A, jc, eB, jd, eC, je, jf, B, b2, eD, eE, jg, eF, jh, eG, ji int32
	var jj, Z, eH, eI, eJ, eK, eL, eM, jk, jl, eN, eO, eP, ba, eQ, jm int32
	var eR, h, b3, bb, q, C, jn, jo, eS, jp, b4, eT, b5, eU, eV, b6 int32
	var b7, eW, eX, jq, jr, js, eY, eZ, bc, e0, e1, e2, bd, e3, e4, e5 int32
	var be, e6, e7, e8, bf, e9, fa, fb, fc, fd, fe, ff, aa, bg, fg, fh int32
	var jt, fi, ju, fj, jv, jw, u, fk, fl, fm, jx, jy, bh, fn, b8, fo int32
	var fp, fq, fr, fs, jz, b9, jA, ca, ft, jB, jC, jD, jE, ap, cb, jF int32
	var jG, aK, fu, fv, aq, fw, fx, bi, fy, ab, fz, D, E, F, G, fA int32
	var bj, fB, fC, fD, fE, fF, fG, fH, fI, N, fJ, fK, fL, fM, O, P int32
	var Q, cc, fN, jH, fO, jI, fP, jJ, jK, ac, fQ, jL, jM, fR, fS, fT int32
	var cd, ce, fU, jN, jO, aL, cf, fV, fW, jP, ad, fX, jQ, fY, jR, fZ int32
	var jS, jT, ae, cg, jU, jV, f, f0, f1, f2, f3, bk, f4, f5, f6, jW int32
	var R, jX, jY, jZ, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, j0 int32
	var j1, ch, gi, gj, gk, gl, gm, H, gn, gp, j2, ci, j3, aM, gq, gr int32
	var j4, j5, j6, gs, cj, gt, gu, gv, gw, af, j7, gx, j8, gy, j9, ka int32
	var I, gz, gA, gB, kb, kc, ar, aN, gC, gD, ck, cl, gE, gF, ag, bl int32
	var bm, bn, kd, ke, gG, kf, bo, gH, gI, gJ, gK, bp, gL, gM, gN, kg int32
	var gO, kh, gP, ki, kj, r, gQ, gR, kk, kl, aO, gS, cm, gT, gU, gV int32
	var cn, gW, gX, co, cp, gY, cq, cr, cs, gZ, g0, g1, g2, g3, g4, g5 int32
	var g6, ct, i, j, k, l, n, o, bq, g7, g8, as, at, g9, ha, hb int32
	var cu, aP, aQ, aR, aS, aT, aU, br, hc, hd, au, cv, av, cw, cx, cy int32
	var bs, he, hf, hg, hh, hi, hj, hk, aw, ax, ay, az, aA, hl, hm, hn int32
	var ho, J, K, v, hp, hq, bt, hr, hs, bu, ht, hu, aV, bv, km, kn int32
	var ko, bw, hv, hw, bx, hx, hy, hz, aW, aX int32
	var kp int64
	_, _ = hG, ko
	hA = m.G0
	b = hA - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	cz = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hB
	kp = *(*int64)(unsafe.Add(a, uint32(cz)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kp
	if l3 == 0 {
		goto W
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aY < 0 {
		goto i
	}
	if aY == 0 {
		goto W
	}
	cA = l1 + l2<<2
	switch l2 {
	case 0:
		goto a6
	case 1:
		goto X
	case 2:
		goto a7
	default:
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ + 62405
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aZ + 24961
	hE = m.G10
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_Format(m, hF, aZ+94797, b)
	a = m.M
j:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bx == 0 {
		goto r
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hx {
		goto r
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hy
	if hy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
r:
	hz = m.G1
	Fn6298(m, hz+62306, 1089, hz+1266)
	a = m.M
	aW = 0
	aX = b
k:
	m.G0 = aX + 96
	return aW
i:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bw == 0 {
		goto j
	}
	hv = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hv {
		goto j
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hw
	if hw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bv + 62405
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bv + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bv + 24961
	km = m.G10
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = m.Env.PyErr_Format(m, kn, bv+94797, b+32)
	a = m.M
	goto i
a9:
	aV = ah + 2
	goto f
ba:
	aV = ah + 3
	goto f
l:
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bH
	hO = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[150])))
	hP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(hP)+72))
	if cL == bH {
		goto bb
	}
	hQ = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, c, cK)
	a = m.M
	S = hQ
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	bI = 0
	if S != 0 {
		goto bd
	}
	as = bI
	at = 1095
g:
	g9 = 0
	ha = as
	hb = at
be:
	cu = 0
	aP = cu
	aQ = cu
	aR = cu
	aS = g9
	aT = ha
	aU = hb
m:
	br = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if br == 0 {
		goto s
	}
	hc = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hc {
		goto s
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hd
	if hd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
s:
	au = aP
	cv = aQ
	av = aR
	cw = aS
	cx = aT
	cy = aU
Y:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bs == 0 {
		goto t
	}
	he = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < he {
		goto t
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hf
	if hf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
t:
	if av == 0 {
		goto u
	}
	hg = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hg {
		goto u
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hh
	if hh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
u:
	if au == 0 {
		goto v
	}
	hi = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hi {
		goto v
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hj
	if hj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
v:
	hk = m.G1
	Fn6298(m, hk+62306, cy, hk+1266)
	a = m.M
	aw = cv
	ax = 0
	ay = b
	az = cw
	aA = cx
Z:
	if aA == 0 {
		goto w
	}
	hl = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hl {
		goto w
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hm
	if hm != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
w:
	if az == 0 {
		J = aw
		K = ax
		v = ay
		goto h
	}
	hn = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hn {
		J = aw
		K = ax
		v = ay
		goto h
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ho
	if ho != 0 {
		J = aw
		K = ax
		v = ay
		goto h
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	J = aw
	K = ax
	v = ay
h:
	if J == 0 {
		goto x
	}
	hp = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hp {
		goto x
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hq
	if hq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
x:
	bt = *(*int32)(unsafe.Add(a, uint32(v)+56))
	if bt == 0 {
		goto y
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hr {
		goto y
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hs
	if hs != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
y:
	bu = *(*int32)(unsafe.Add(a, uint32(v)+60))
	if bu == 0 {
		aW = K
		aX = v
		goto k
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ht {
		aW = K
		aX = v
		goto k
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hu
	if hu != 0 {
		aW = K
		aX = v
		goto k
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	aW = K
	aX = v
	goto k
aa:
	cF = (2 - l2) & 3
	if cF == 0 {
		bG = l2
		goto bf
	}
	bE = l2
	bF = b + 56 + l2<<2
	cG = cF
bg:
	hJ = *(*int32)(unsafe.Add(a, uint32(bF)))
	if hJ == 0 {
		aV = bE
		goto f
	}
	cH = bE + 1
	cI = cG + -1
	if cI != 0 {
		bE = cH
		bF = bF + 4
		cG = cI
		goto bg
	}
	bG = cH
bf:
	if uint32(l2+1) < 3 {
		goto l
	}
	ah = bG
	ai = b + 56 + bG<<2
bh:
	hK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if hK == 0 {
		aV = ah
		goto f
	}
	hL = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	if hL != 0 {
		goto bi
	}
	aV = ah + 1
	goto f
a6:
	bD = 0
	hH = m.G1
	hI = Fn6398(m, l3, cA, b+64, bD, b+56, l2, aY, hH+62405, bD)
	a = m.M
	if hI < bD {
		goto i
	}
	goto aa
W:
	if l2 != 2 {
		goto a8
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	cD = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cD {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cD + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cE {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cE + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bC
	goto l
X:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	cC = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cC {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cC + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bz
	bA = 0
	hC = m.G1
	hD = Fn6398(m, l3, cA, b+64, bA, b+56, l2, aY, hC+62405, bA)
	a = m.M
	if hD < bA {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto aa
a7:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cB {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cB + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = by
	goto X
bi:
	hM = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	if hM == 0 {
		goto a9
	}
	hN = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	if hN == 0 {
		goto ba
	}
	cJ = ah + 4
	if cJ != 2 {
		ah = cJ
		ai = ai + 16
		goto bh
	}
	goto l
bb:
	hR = m.Env.PyObject_GetAttr(m, c, cK)
	a = m.M
	S = hR
	goto bc
bd:
	cM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cM {
		goto ab
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cN
	if cN != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ab:
	hS = m.G5
	if S != hS {
		goto n
	}
	hT = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[151])))
	hU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if cP == 0 {
		goto bn
	}
	hV = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, c, cO)
	a = m.M
	s = hV
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	if s != 0 {
		goto bp
	}
	as = bI
	at = 1096
	goto g
a:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bq == 0 {
		aP = i
		aQ = j
		aR = k
		aS = l
		aT = n
		aU = o
		goto m
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < g7 {
		aP = i
		aQ = j
		aR = k
		aS = l
		aT = n
		aU = o
		goto m
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = g8
	if g8 != 0 {
		aP = i
		aQ = j
		aR = k
		aS = l
		aT = n
		aU = o
		goto m
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	aP = i
	aQ = j
	aR = k
	aS = l
	aT = n
	aU = o
	goto m
ac:
	ct = 0
	i = g6
	j = ct
	k = ct
	l = ct
	n = e
	o = 1107
	goto a
ad:
	if fN == 0 {
		goto z
	}
	jH = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[152])))
	jI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(jI)+72))
	if fP == 0 {
		goto bq
	}
	jJ = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, c, fO)
	a = m.M
	ac = jJ
br:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ac
	if ac != 0 {
		goto bs
	}
	as = e
	at = 1107
	goto g
b:
	cc = 0
	i = O
	j = cc
	k = P
	l = cc
	n = cc
	o = Q
	goto a
ae:
	aD = 0
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[153])))
	im = m.Env.PyObject_HasAttrWithError(m, d, il)
	a = m.M
	switch im + 1 {
	case 0:
		i = aD
		j = aD
		k = aD
		l = aD
		n = aD
		o = 1103
		goto a
	case 1:
		goto bt
	default:
	}
	in = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[152])))
	io = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = *(*int32)(unsafe.Add(a, uint32(io)+72))
	if du == 0 {
		goto bu
	}
	ip = m.T0[du].(func(*base.Module, int32, int32) int32)(m, c, dt)
	a = m.M
	V = ip
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	if V != 0 {
		goto bw
	}
	as = 0
	at = 1104
	goto g
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	bP = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = id
	dl = b + 68
	a2 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[155])))
	bQ = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[156])))
	if bQ != ie {
		goto by
	}
	dm = 24
bz:
	dn = *(*int32)(unsafe.Add(a, uint32(a2+dm)))
	if dn == 0 {
		goto af
	}
	ii = m.T0[dn].(func(*base.Module, int32, int32, int32, int32) int32)(m, a2, dl, -2147483646, 0)
	a = m.M
	al = ii
bA:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	dp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dp {
		goto ag
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dq
	if dq != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ag:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	if al == am {
		i = do
		j = am
		k = am
		l = am
		n = am
		o = di
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dr {
		goto ah
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ds
	if ds != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto ae
ai:
	O = dj
	P = 0
	Q = dk
	goto b
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	if U != 0 {
		goto bB
	}
	as = bI
	at = 1101
	goto g
bC:
	ia = m.Env.PyObject_GetAttr(m, c, c0)
	a = m.M
	U = ia
	goto aj
bD:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c2
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[157])))
	x = Fn6279(m, h7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	c3 = 1099
	if x == c2 {
		dj = bJ
		dk = c3
		goto ai
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	h9 = m.G21
	if h8 == h9 {
		goto bE
	}
	bM = 0
	c8 = -2147483648
	aC = x
	c9 = b + 68
bF:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bM
	aj = Fn6282(m, aC, c9, c8, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aj
	Fn6265(m, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bN
	da = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < da {
		goto ak
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = db
	if db != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ak:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	if aj == T {
		i = T
		j = T
		k = T
		l = T
		n = T
		o = c3
		goto a
	}
	a1 = 0
	Fn6335(m, aj, a1, a1, a1)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dc {
		goto al
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dd
	if dd != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	as = a1
	at = 1099
	goto g
n:
	h3 = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[152])))
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(h4)+72))
	if c1 == 0 {
		goto bC
	}
	h5 = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, c, c0)
	a = m.M
	U = h5
	goto aj
bn:
	hW = m.Env.PyObject_GetAttr(m, c, cO)
	a = m.M
	s = hW
	goto bo
bp:
	hX = m.G12
	if s == hX {
		goto am
	}
	hY = m.G11
	if s == hY {
		goto am
	}
	hZ = m.G5
	if s != hZ {
		goto bG
	}
am:
	h0 = m.G12
	cS = base.B2i32(s == h0)
bH:
	cT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cT {
		goto an
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cU
	if cU != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
an:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bJ
	if cS == bJ {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	cV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cV {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cV + 1
bI:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bK
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aB = m.Env.PyObject_VectorcallMethod(m, h2, b+64, int32(-2147483647), bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cW {
		goto ao
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cX
	if cX != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if aB != 0 {
		goto bJ
	}
	O = bK
	P = 0
	Q = 1097
	goto b
bG:
	cQ = 0
	cR = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if cQ <= cR {
		cS = cR
		goto bH
	}
	O = cQ
	P = 0
	Q = 1096
	goto b
bJ:
	cY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cY {
		goto n
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cZ
	if cZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto n
bE:
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < c4 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = c4 + 1
bK:
	c5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < c5 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = c5 + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	c6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c6 {
		goto ap
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c7
	if c7 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ap:
	bM = bL
	c8 = 1
	aC = a0
	c9 = b + 64
	goto bF
bB:
	de = 0
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[159])))
	df = Fn6427(m, U, ic)
	a = m.M
	if !(de <= df) {
		O = de
		P = 0
		Q = 1101
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dg {
		goto aq
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dh
	if dh != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aq:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bO
	if df == bO {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ak = m.Env.PyObject_Repr(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	di = 1102
	if ak != 0 {
		goto bx
	}
	dj = bO
	dk = di
	goto ai
af:
	ij = m.Env.PyObject_VectorcallDict(m, a2, dl, int32(-2147483646), int32(0))
	a = m.M
	al = ij
	goto bA
by:
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+85)))
	if ig&8 == 0 {
		goto af
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bQ)+28))
	dm = ih
	goto bz
bt:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dJ
	dK = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[160])))
	bR = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[161])))
	iC = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, iB, bR, iC)
	a = m.M
	if aF == dJ {
		goto bM
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dL {
		y = aF
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dL + 1
	y = aF
ar:
	iG = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[162])))
	iH = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(iH)+72))
	if dP == 0 {
		goto bN
	}
	iI = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, y, dO)
	a = m.M
	w = iI
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	dQ = 1115
	if w != 0 {
		goto bP
	}
	O = 0
	P = y
	Q = dQ
	goto b
bu:
	iq = m.Env.PyObject_GetAttr(m, c, dt)
	a = m.M
	V = iq
	goto bv
bw:
	dv = 0
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[159])))
	dw = Fn6427(m, V, is)
	a = m.M
	if !(dv <= dw) {
		O = dv
		P = 0
		Q = 1104
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dx {
		goto as
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dy
	if dy != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
as:
	if dw == 0 {
		goto o
	}
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	dz = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[155])))
	aE = Fn6282(m, iu, b+68, -2147483647, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE
	if aE != 0 {
		goto bQ
	}
	a4 = 0
	au = a3
	cv = a4
	av = a4
	cw = a4
	cx = a4
	cy = 1105
	goto Y
o:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dC {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dC + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	dD = 0
	e = m.Env.PyObject_VectorcallMethod(m, iw, b+64, int32(-2147483646), dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dE {
		goto at
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dF
	if dF != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if e != 0 {
		goto bS
	}
	O = dD
	P = 0
	Q = 1106
	goto b
bQ:
	dA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dA {
		goto o
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dB
	if dB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto o
bS:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dG
	ix = m.G5
	iy = m.G11
	iz = m.G12
	dH = base.B2i32(e == iz) | (base.B2i32(e == iy) | base.B2i32(e == ix))
	if dH == 1 {
		iA = m.G12
		fN = base.B2i32(e == iA)
		goto ad
	}
	dI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= dI {
		fN = dI
		goto ad
	}
	g6 = dG
	goto ac
au:
	fM = 0
	O = fM
	P = fM
	Q = 1115
	goto b
bM:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto bT
	}
	iD = m.G15
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = m.Env.PyErr_GivenExceptionMatches(m, dM, iE)
	a = m.M
	if iF == 0 {
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bT:
	dN = Fn6301(m, bR)
	a = m.M
	if dN == 0 {
		goto au
	}
	y = dN
	goto ar
bN:
	iJ = m.Env.PyObject_GetAttr(m, y, dO)
	a = m.M
	w = iJ
	goto bO
bP:
	dR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dR {
		goto av
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dS
	if dS != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
av:
	iK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iL = m.G21
	if iK == iL {
		goto bU
	}
	an = 0
	aG = w
	dX = b + 64 | 4
	dY = -2147483645
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iN
	dZ = 0
	aH = Fn6282(m, aG, dX, dY, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aH
	if an == dZ {
		goto A
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d0 {
		goto A
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = d1
	if d1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
A:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d3 {
		goto aw
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d4
	if d4 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aw:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	if aH == ao {
		i = d2
		j = ao
		k = ao
		l = ao
		n = ao
		o = dQ
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d5 {
		goto ax
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d6
	if d6 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aI = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iO = *(*int32)(unsafe.Add(a, uint32(aI)+92))
	bS = iO
bW:
	W = *(*int32)(unsafe.Add(a, uint32(bS)))
	if W == 0 {
		goto bX
	}
	iP = m.G5
	if W != iP {
		goto bY
	}
bX:
	d7 = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if d7 != 0 {
		bS = d7
		goto bW
	}
	bT = 0
	X = bT
	g = bT
	p = bT
bZ:
	iR = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[150])))
	iS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(iS)+72))
	if eb == 0 {
		goto b0
	}
	iT = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, c, ea)
	a = m.M
	t = iT
b1:
	if t == 0 {
		goto ay
	}
	ec = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ec {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ec + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	a7 = m.Env.PyObject_VectorcallMethod(m, iW, b+64, int32(-2147483646), int32(0))
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(t)))
	if ed < 1073741824 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
B:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eh
	if a7 == eh {
		goto ay
	}
	ei = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ei {
		goto az
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ej
	if ej != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
az:
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ek
	if g == ek {
		goto C
	}
	el = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < el {
		goto C
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = em
	if em != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	if X == 0 {
		goto D
	}
	en = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < en {
		goto D
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eo
	if eo != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
D:
	bW = 0
	if p == bW {
		N = bW
		goto e
	}
	ep = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ep {
		N = bW
		goto e
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eq
	er = 0
	if eq != 0 {
		N = er
		goto e
	}
	fI = er
b4:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	N = fI
e:
	fJ = m.G5
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < fK {
		J = N
		K = fJ
		v = b
		goto h
	}
	fL = m.G5
	*(*int32)(unsafe.Add(a, uint32(fL))) = fK + 1
	J = N
	K = fL
	v = b
	goto h
bU:
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dT {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dT + 1
b5:
	dU = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dU {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = dU + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	dV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dV {
		goto aA
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dW
	if dW != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aA:
	an = a5
	aG = a6
	dX = b + 64
	dY = 4
	goto bV
bY:
	d8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d8 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = d8 + 1
b7:
	bU = *(*int32)(unsafe.Add(a, uint32(W)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < d9 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = d9 + 1
b8:
	iQ = m.Env.PyException_GetTraceback(m, W)
	a = m.M
	X = W
	g = bU
	p = iQ
	goto bZ
b0:
	iU = m.Env.PyObject_GetAttr(m, c, ea)
	a = m.M
	t = iU
	goto b1
ay:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	es = *(*int32)(unsafe.Add(a, uint32(aI)+88))
	iX = m.G10
	a8 = 1117
	if es == z {
		ab = a8
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(es)+4))
	L = *(*int32)(unsafe.Add(a, uint32(iX)))
	if Y == L {
		goto E
	}
	iY = *(*int32)(unsafe.Add(a, uint32(L)+4))
	et = *(*int32)(unsafe.Add(a, uint32(iY)+84))
	if et&67108864 == 0 {
		goto b9
	}
	iZ = Fn6309(m, Y, L)
	a = m.M
	b0 = iZ
aB:
	if b0 == 0 {
		ab = a8
		goto d
	}
E:
	a9 = m.G1
	Fn6298(m, a9+62306, 1117, a9+1266)
	a = m.M
	Fn6399(m, aI, b+92, b+84, b+88)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[160])))
	b1 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[167])))
	i8 = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, i7, b1, i8)
	a = m.M
	if aJ == 0 {
		goto ca
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ey {
		A = aJ
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ey + 1
	A = aJ
aC:
	jc = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[168])))
	jd = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(jd)+72))
	if eC == 0 {
		goto cb
	}
	je = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, A, eB)
	a = m.M
	B = je
cc:
	b2 = 1119
	if B != 0 {
		goto cd
	}
	D = 0
	E = z
	F = A
	G = b2
c:
	fA = *(*int32)(unsafe.Add(a, uint32(aI)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = X
	if bj == 0 {
		goto F
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fB {
		goto F
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fC
	if fC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
F:
	if g == 0 {
		goto G
	}
	fD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fD {
		goto G
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fE
	if fE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	fF = 0
	if p == fF {
		goto H
	}
	fG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fG {
		goto H
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fH
	if fH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	i = D
	j = E
	k = F
	l = fF
	n = 0
	o = G
	goto a
b3:
	bV = ed + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bV
	if bV == 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ef = bV
cf:
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eg
	if eg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto B
ce:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ee = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ee {
		goto B
	}
	ef = ee
	goto cf
d:
	fz = 0
	D = fz
	E = z
	F = fz
	G = ab
	goto c
b9:
	i0 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+84))
	if -1 < i1 {
		goto p
	}
	if -1 < et {
		goto p
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(Y)+84))
	if i2&1073741824 == 0 {
		goto p
	}
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+87)))
	if i3&64 == 0 {
		goto p
	}
	bX = *(*int32)(unsafe.Add(a, uint32(Y)+172))
	if bX == 0 {
		goto cg
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	if eu < 1 {
		ab = a8
		goto d
	}
	bY = bX + 16
	ev = eu
ch:
	i4 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if i4 == L {
		goto E
	}
	ew = ev + -1
	if ew == 0 {
		ab = a8
		goto d
	}
	bY = bY + 4
	ev = ew
	goto ch
p:
	i6 = m.Env.PyErr_GivenExceptionMatches(m, Y, L)
	a = m.M
	b0 = i6
	goto aB
cg:
	bZ = Y
ci:
	if bZ == 0 {
		goto cj
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bZ)+128))
	if ex != L {
		bZ = ex
		goto ci
	}
	goto E
cj:
	i5 = m.G18
	b0 = base.B2i32(L == i5)
	goto aB
aD:
	ab = 1119
	goto d
ca:
	ez = m.Env.PyErr_Occurred(m)
	a = m.M
	if ez == 0 {
		goto ck
	}
	i9 = m.G15
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = m.Env.PyErr_GivenExceptionMatches(m, ez, ja)
	a = m.M
	if jb == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	eA = Fn6301(m, b1)
	a = m.M
	if eA == 0 {
		goto aD
	}
	A = eA
	goto aC
cb:
	jf = m.Env.PyObject_GetAttr(m, A, eB)
	a = m.M
	B = jf
	goto cc
cd:
	eD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eD {
		goto aE
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eE
	if eE != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aE:
	jg = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[169])))
	jh = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(jh)+72))
	if eG == 0 {
		goto cl
	}
	ji = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, B, eF)
	a = m.M
	Z = ji
cm:
	if Z != 0 {
		goto cn
	}
	D = B
	E = z
	F = 0
	G = b2
	goto c
cl:
	jj = m.Env.PyObject_GetAttr(m, B, eF)
	a = m.M
	Z = jj
	goto cm
cn:
	eH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eH {
		goto aF
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eI
	if eI != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aF:
	eJ = m.Env.PyObject_IsInstance(m, d, Z)
	a = m.M
	if eJ == -1 {
		D = 0
		E = z
		F = Z
		G = b2
		goto c
	}
	eK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eK {
		goto aG
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eL
	if eL != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aG:
	if eJ == 0 {
		goto co
	}
	eM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jk = m.G30
	if eM == jk {
		goto cp
	}
	jl = m.G31
	if eM != jl {
		goto cq
	}
cp:
	eN = *(*int32)(unsafe.Add(a, uint32(d)))
	if eN <= 1073741823 {
		goto cr
	}
	h = d
	b3 = 0
	bb = 0
aH:
	q = 0
	C = b3
I:
	if bb != 0 {
		goto cs
	}
	jn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jo = m.G30
	eS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if jn != jo {
		goto ct
	}
	if eS <= C {
		goto q
	}
	jp = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(jp+C<<2)))
	eT = *(*int32)(unsafe.Add(a, uint32(b4)))
	if eT < 1073741824 {
		eV = eT
		b6 = b4
		goto aI
	}
	b7 = b4
aJ:
	aa = b7
	bg = C + 1
cu:
	if q == 0 {
		goto J
	}
	fg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fg {
		goto J
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fh
	if fh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	jt = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[150])))
	ju = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(ju)+72))
	if fj == 0 {
		goto cv
	}
	jv = m.T0[fj].(func(*base.Module, int32, int32) int32)(m, c, fi)
	a = m.M
	u = jv
cw:
	fk = 0
	fl = 1121
	if u != 0 {
		goto cx
	}
	D = fk
	E = aa
	F = h
	G = fl
	goto c
co:
	jz = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[170])))
	jA = m.G5
	ca = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if b9 == jA {
		goto cy
	}
	ft = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	jB = *(*int32)(unsafe.Add(a, uint32(ft)+84))
	jC = m.G20
	if ft == jC {
		goto aK
	}
	if jB&268435456 == 0 {
		goto aK
	}
cy:
	jD = m.Env.PyNumber_Remainder(m, b9, ca)
	a = m.M
	ap = jD
cz:
	if ap != 0 {
		goto cA
	}
	ab = 1124
	goto d
cq:
	eP = 1120
	ba = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if ba == 0 {
		ab = eP
		goto d
	}
	eQ = 0
	jm = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(jm)+112))
	if eR == eQ {
		D = eQ
		E = z
		F = ba
		G = eP
		goto c
	}
	h = ba
	b3 = -1
	bb = eR
	goto aH
cr:
	*(*int32)(unsafe.Add(a, uint32(d))) = eN + 1
	eO = 0
	h = d
	b3 = eO
	bb = eO
	goto aH
q:
	eY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eY {
		goto aL
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eZ
	if eZ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aL:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bc == 0 {
		goto K
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < e0 {
		goto K
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e1
	if e1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
K:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e2
	bd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bd == e2 {
		goto L
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < e3 {
		goto L
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = e4
	if e4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
L:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e5
	be = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if be == e5 {
		goto M
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < e6 {
		goto M
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = e7
	if e7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
M:
	e8 = *(*int32)(unsafe.Add(a, uint32(aI)+92))
	bf = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = X
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e9
	if bf == e9 {
		goto N
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fa {
		goto N
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fb
	if fb != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
N:
	if g == 0 {
		goto O
	}
	fc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fc {
		goto O
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fd
	if fd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	if p == 0 {
		N = q
		goto e
	}
	fe = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fe {
		N = q
		goto e
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ff
	if ff == 0 {
		fI = q
		goto b4
	}
	N = q
	goto e
cs:
	eW = m.T0[bb].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if eW != 0 {
		aa = eW
		bg = C
		goto cu
	}
	eX = m.Env.PyErr_Occurred(m)
	a = m.M
	if eX == 0 {
		goto q
	}
	jq = m.G25
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = Fn6326(m, eX, jr)
	a = m.M
	if js != 0 {
		goto cB
	}
	D = 0
	E = q
	F = h
	G = 1120
	goto c
aI:
	*(*int32)(unsafe.Add(a, uint32(b6))) = eV + 1
	b7 = b6
	goto aJ
ct:
	if eS <= C {
		goto q
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(h+16+C<<2)))
	eU = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < eU {
		b7 = b5
		goto aJ
	}
	eV = eU
	b6 = b5
	goto aI
cB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
cv:
	jw = m.Env.PyObject_GetAttr(m, c, fi)
	a = m.M
	u = jw
	goto cw
cx:
	fm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fm {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = fm + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	bh = m.Env.PyObject_VectorcallMethod(m, jy, b+64, int32(-2147483646), int32(0))
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fn {
		goto P
	}
	b8 = fn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b8
	if b8 != 0 {
		fp = b8
		goto cD
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fo {
		goto P
	}
	fp = fo
cD:
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fq
	if fq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	if bh == 0 {
		D = fk
		E = aa
		F = h
		G = fl
		goto c
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fr {
		q = aa
		C = bg
		goto I
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fs
	if fs != 0 {
		q = aa
		C = bg
		goto I
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	q = aa
	C = bg
	goto I
aK:
	jE = m.Env.PyUnicode_Format(m, b9, ca)
	a = m.M
	ap = jE
	goto cz
cA:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	jF = m.G10
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	aK = Fn6282(m, jG, b+68, -2147483647, cb)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fu {
		goto aM
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fv
	if fv != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aM:
	if aK == 0 {
		bi = cb
		goto Q
	}
	aq = 0
	Fn6335(m, aK, aq, aq, aq)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fw {
		bi = aq
		goto Q
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fx
	if fx != 0 {
		bi = aq
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	bi = aq
Q:
	fy = 0
	D = bi
	E = fy
	F = fy
	G = 1123
	goto c
z:
	jP = m.G12
	ad = 0
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	fX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fX {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fX + 1
cF:
	jQ = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[171])))
	jR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(jR)+72))
	if fZ == 0 {
		goto cG
	}
	jS = m.T0[fZ].(func(*base.Module, int32, int32) int32)(m, c, fY)
	a = m.M
	ae = jS
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	cg = 1109
	if ae == 0 {
		g0 = ad
		g1 = cg
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	jU = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	f = m.Env.PyObject_VectorcallMethod(m, jV, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	f0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f0 {
		goto aO
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f1
	if f1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	f2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < f2 {
		goto aP
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = f3
	if f3 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aP:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk
	if f == bk {
		cq = bk
		cr = ad
		cs = cg
		goto R
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f4 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = f4 + 1
cI:
	if ad == 0 {
		goto S
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < f5 {
		goto S
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = f6
	if f6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
S:
	jW = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if jW == R {
		goto aQ
	}
	jX = m.G11
	if R == jX {
		goto aQ
	}
	jY = m.G5
	if R != jY {
		goto cJ
	}
aQ:
	jZ = m.G12
	f9 = base.B2i32(R == jZ)
cK:
	ga = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ga {
		goto aR
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gb
	if gb != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aR:
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gc
	if f9 == gc {
		goto cL
	}
	if dH != 0 {
		gf = base.B2i32(e == jP)
		goto aS
	}
	gd = 0
	ge = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if gd <= ge {
		gf = ge
		goto aS
	}
	co = gd
	cp = 1110
aT:
	gY = 0
	i = co
	j = gY
	k = gY
	l = f
	n = e
	o = cp
	goto a
bq:
	jK = m.Env.PyObject_GetAttr(m, c, fO)
	a = m.M
	ac = jK
	goto br
bs:
	fQ = 0
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[159])))
	fR = Fn6427(m, ac, jM)
	a = m.M
	if fR < fQ {
		g6 = fQ
		goto ac
	}
	fS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fS {
		goto aU
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fT
	if fT != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aU:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cd
	if fR == cd {
		goto z
	}
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ce
	fU = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[155])))
	aL = Fn6282(m, jO, b+68, -2147483647, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aL
	if aL == 0 {
		cf = 0
		au = cd
		cv = cf
		av = cf
		cw = cf
		cx = e
		cy = 1108
		goto Y
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fV {
		goto aV
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fW
	if fW != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto z
aW:
	g5 = 0
	i = g2
	j = g5
	k = g5
	l = g3
	n = e
	o = g4
	goto a
aN:
	g2 = 0
	g3 = g0
	g4 = g1
	goto aW
R:
	gZ = 0
	i = gZ
	j = gZ
	k = cq
	l = cr
	n = e
	o = cs
	goto a
cM:
	cq = bk
	cr = H
	cs = 1112
	goto R
cG:
	jT = m.Env.PyObject_GetAttr(m, c, fY)
	a = m.M
	ae = jT
	goto cH
cJ:
	f7 = 0
	f8 = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if f8 < f7 {
		co = f7
		cp = cg
		goto aT
	}
	f9 = f8
	goto cK
aX:
	goto cM
aY:
	j7 = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[162])))
	j8 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(j8)+72))
	if gy == 0 {
		goto cN
	}
	j9 = m.T0[gy].(func(*base.Module, int32, int32) int32)(m, af, gx)
	a = m.M
	I = j9
cO:
	if I == 0 {
		goto aX
	}
	gz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gz {
		goto aZ
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gA
	if gA != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aZ:
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gB
	kb = *(*int32)(unsafe.Add(a, uint32(I)+4))
	kc = m.G21
	if kb == kc {
		goto cP
	}
	ag = I
	bl = gB
	bm = -2147483645
	bn = b + 64 | 4
T:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	kd = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ke
	gG = 0
	kf = Fn6282(m, ag, bn, bm, gG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = kf
	bo = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bo == gG {
		goto U
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gH {
		goto U
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gI
	if gI != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	gJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gJ {
		goto a0
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gK
	if gK != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a0:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bp != 0 {
		goto cQ
	}
	g9 = H
	ha = e
	hb = 1112
	goto be
cL:
	gt = 0
	gu = m.G5
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < gv {
		aw = gt
		ax = gu
		ay = b
		az = f
		aA = e
		goto Z
	}
	gw = m.G5
	*(*int32)(unsafe.Add(a, uint32(gw))) = gv + 1
	aw = gt
	ax = gw
	ay = b
	az = f
	aA = e
	goto Z
aS:
	if gf != 0 {
		goto cR
	}
	H = f
cS:
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gn
	gp = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[160])))
	ci = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[161])))
	j3 = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, j2, ci, j3)
	a = m.M
	if aM == gn {
		goto cT
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gq {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = gq + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aM
	af = aM
	goto aY
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	gg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gg {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gg + 1
cV:
	gh = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	ch = m.Env.PyObject_VectorcallMethod(m, j1, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ch
	gi = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gi {
		goto a1
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gj
	if gj != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a1:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gk
	if ch == 0 {
		co = gk
		cp = 1111
		goto aT
	}
	gl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gl {
		goto a2
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gm
	if gm != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	H = ch
	goto cS
cT:
	gr = m.Env.PyErr_Occurred(m)
	a = m.M
	if gr == 0 {
		goto a3
	}
	j4 = m.G15
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = m.Env.PyErr_GivenExceptionMatches(m, gr, j5)
	a = m.M
	if j6 != 0 {
		goto cW
	}
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gs
	g2 = gs
	g3 = H
	g4 = 1112
	goto aW
a3:
	cj = Fn6301(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cj
	if cj != 0 {
		af = cj
		goto aY
	}
	goto aX
cW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a3
cN:
	ka = m.Env.PyObject_GetAttr(m, af, gx)
	a = m.M
	I = ka
	goto cO
cP:
	ar = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	aN = *(*int32)(unsafe.Add(a, uint32(I)+8))
	gC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gC {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = gC + 1
cX:
	gD = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gD {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = gD + 1
cY:
	ck = 4
	cl = b + 64
	gE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gE {
		ag = aN
		bl = ar
		bm = ck
		bn = cl
		goto T
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gF
	if gF != 0 {
		ag = aN
		bl = ar
		bm = ck
		bn = cl
		goto T
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	ag = aN
	bl = ar
	bm = ck
	bn = cl
	goto T
cQ:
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
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gN
	kg = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[150])))
	kh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(kh)+72))
	if gP == gN {
		goto cZ
	}
	ki = m.T0[gP].(func(*base.Module, int32, int32) int32)(m, c, gO)
	a = m.M
	r = ki
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	gQ = 1113
	if r == 0 {
		g0 = H
		g1 = gQ
		goto aN
	}
	gR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gR {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = gR + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	aO = m.Env.PyObject_VectorcallMethod(m, kl, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aO
	gS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gS {
		goto V
	}
	cm = gS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cm
	if cm != 0 {
		gU = cm
		goto c2
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	gT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gT {
		goto V
	}
	gU = gT
c2:
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gV
	if gV != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
V:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cn
	if aO == cn {
		cq = cn
		cr = H
		cs = gQ
		goto R
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gW {
		goto a5
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gX
	if gX != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ad = H
	goto cE
cZ:
	kj = m.Env.PyObject_GetAttr(m, c, gO)
	a = m.M
	r = kj
	goto c0
}
func Fn8322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dd, iC, b, iD, cb, cc, de, iE, iF, al, bq, iG, iH, iI, br, df int32
	var am, a3, an, bs, iJ, iK, iL, dg, dh, di, e, cd, g, ce, dj, iM int32
	var iN, dk, dl, bt, dm, iO, dn, do, d, dp, cf, cg, f, q, iP, iQ int32
	var dq, iR, ch, dr, ci, ds, dt, cj, bu, ck, du, iS, iT, iU, dv, dw int32
	var aM, dx, l, dy, dz, dA, iV, dB, dC, bv, iW, dD, iX, cl, iY, a4 int32
	var dE, dF, iZ, i0, i1, dG, K, i2, i3, cm, cn, dH, dI, dJ, dK, aN int32
	var a5, dL, dM, i4, dN, dO, dP, dQ, ao, co, C, dR, i5, i6, dS, dT int32
	var dU, bw, i7, dV, dW, i8, cp, bx, by, bz, dX, bA, a6, n, dY, o int32
	var L, p, i9, ja, dZ, jb, cq, d0, cr, d1, cs, d2, bB, ct, d3, jc int32
	var jd, je, d4, d5, r, bC, d6, jf, jg, d7, d8, cu, d9, jh, ea, cv int32
	var eb, ec, a7, ji, jj, jk, jl, cw, ed, ee, jm, jn, jo, bD, ef, cx int32
	var eg, cy, eh, ei, u, ej, ek, cz, jp, cA, ap, el, em, en, eo, jq int32
	var jr, js, ep, eq, N, er, es, aO, et, eu, ev, ew, jt, cB, ju, a8 int32
	var ex, ey, jv, jw, jx, ez, O, jy, jz, bE, cC, eA, eB, eC, eD, eE int32
	var a9, eF, eG, jA, bF, eH, eI, eJ, eK, eL, ba, jB, eM, eN, eO, eP int32
	var jC, jD, jE, aP, aQ, eQ, eR, jF, cD, jG, bb, eS, eT, jH, jI, jJ int32
	var eU, D, cE, eV, jK, jL, bG, cF, eW, eX, eY, eZ, bc, e0, e1, e2 int32
	var e3, bH, e4, e5, cG, e6, e7, e8, e9, fa, fb, fc, c, E, fd, fe int32
	var ff, jM, cH, jN, bd, fg, fh, jO, jP, jQ, cI, be, cJ, fi, fj, fk int32
	var fl, fm, jR, P, fn, jS, fo, jT, fp, jU, jV, aa, cK, cL, fq, fr int32
	var jW, fs, jX, ft, jY, jZ, aq, fu, fv, fw, fx, fy, fz, j0, bf, fA int32
	var fB, j1, j2, cM, aR, bI, j3, j4, j5, fC, v, fD, fE, fF, j6, bJ int32
	var fG, j7, fH, ar, j8, bg, j9, ka, kb, cN, kc, kd, fI, ke, fJ, kf int32
	var kg, as, cO, kh, fK, ki, fL, kj, kk, at, bK, fM, fN, fO, fP, fQ int32
	var fR, fS, kl, Q, fT, km, fU, kn, fV, ko, kp, au, cP, fW, fX, kq int32
	var fY, kr, fZ, ks, kt, av, f0, f1, f2, f3, f4, f5, f6, ab, ku, bh int32
	var bL, kv, kw, kx, f7, w, f8, f9, ga, ky, bM, gb, kz, gc, aw, kA int32
	var bN, kB, kC, kD, gd, ac, ge, gf, gg, kE, kF, gh, kG, kH, gi, gj int32
	var gk, gl, gm, aS, gn, gp, gq, gr, gs, cQ, kI, kJ, aT, gt, gu, gv int32
	var bi, gw, gx, gy, gz, bj, kK, cR, ax, kL, gA, cS, gB, cT, gC, kM int32
	var ay, az, aA, kN, gD, kO, gE, kP, kQ, F, gF, bO, gG, kR, kS, gH int32
	var gI, gJ, gK, gL, gM, gN, gO, gP, kT, bP, kU, kV, kW, cU, gQ, kX int32
	var gR, kY, kZ, aB, gS, k0, gT, gU, k1, cV, k2, k3, gV, k4, R, gW int32
	var k5, gX, k6, gY, k7, k8, aC, cW, cX, gZ, g0, k9, g1, la, g2, lb int32
	var lc, aD, g3, g4, g5, g6, g7, g8, ld, bk, g9, ha, le, hb, lf, bl int32
	var lg, lh, li, cY, lj, aE, cZ, bQ, hc, hd, he, lk, bR, hf, ll, hg int32
	var ad, lm, bS, ln, lo, lp, hh, ae, hi, hj, hk, lq, lr, hl, hm, ls int32
	var lt, hn, ho, hp, hq, hr, bm, hs, ht, hu, hv, hw, lu, lv, aU, hx int32
	var hy, bn, hz, hA, hB, hC, hD, hE, hF, hG, c0, c1, c2, c3, c4, c5 int32
	var c6, hH, aF, hI, hJ, hK, lw, lx, hL, ly, lz, hM, hN, hO, hP, hQ int32
	var aV, hR, hS, hT, hU, hV, c7, lA, lB, aW, hW, hX, hY, bo, hZ, h0 int32
	var h1, h2, c8, c9, da, G, H, I, h3, aX, aY, aZ, h4, a0, a1, a2 int32
	var h5, h, i, j, k, db, S, T, U, V, W, X, Y, Z, h6, h7 int32
	var bT, bU, bV, bW, bX, bY, bZ, h8, h9, ia, b0, af, ag, ah, ai, aj int32
	var ak, ib, x, y, z, J, A, B, s, t, b1, ic, id, ie, ig, ih int32
	var ii, b2, ij, ik, b3, il, im, in, dc, b4, b5, b6, b7, b8, b9, io int32
	var ip, aG, aH, aI, aJ, aK, aL, iq, ir, is, it, iu, iv, iw, ix, iy int32
	var iz, ca, iA, iB, bp int32
	var lC int64
	_, _, _, _, _ = iI, iL, jl, jo, jE
	dd = 0
	iC = m.G0
	b = iC - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dd
	iD = m.G1
	lC = *(*int64)(unsafe.Add(a, uint32(iD)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lC
	if l3 == dd {
		goto N
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cb < 0 {
		goto f
	}
	if cb == 0 {
		goto N
	}
	switch l2 {
	case 0:
		goto O
	case 1:
		goto a9
	default:
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	bs = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bs + 21187
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bs + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bs + 95378
	iJ = m.G10
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = m.Env.PyErr_Format(m, iK, bs+94797, b+48)
	a = m.M
f:
	h8 = m.G1
	Fn8063(m, h8+21177, 301, h8+1558)
	a = m.M
	bp = 0
j:
	m.G0 = b + 144
	return bp
k:
	if aJ == 0 {
		goto o
	}
	iq = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < iq {
		goto o
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ir
	if ir != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
o:
	if aK == 0 {
		goto p
	}
	is = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < is {
		goto p
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = it
	if it != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
p:
	if aI == 0 {
		goto q
	}
	iu = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iu {
		goto q
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iv
	if iv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
q:
	if aG == 0 {
		goto r
	}
	iw = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iw {
		goto r
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ix
	if ix != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
r:
	if aL == 0 {
		goto s
	}
	iy = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < iy {
		goto s
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = iz
	if iz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
s:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ca == 0 {
		bp = aH
		goto j
	}
	iA = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < iA {
		bp = aH
		goto j
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = iB
	if iB != 0 {
		bp = aH
		goto j
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	bp = aH
	goto j
P:
	io = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < io {
		aG = b4
		aH = b5
		aI = b6
		aJ = b7
		aK = b8
		aL = b9
		goto k
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ip
	if ip != 0 {
		aG = b4
		aH = b5
		aI = b6
		aJ = b7
		aK = b8
		aL = b9
		goto k
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	aG = b4
	aH = b5
	aI = b6
	aJ = b7
	aK = b8
	aL = b9
	goto k
b:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if b1 == 0 {
		goto t
	}
	ic = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ic {
		goto t
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = id
	if id != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
t:
	if s == 0 {
		goto u
	}
	ie = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ie {
		goto u
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ig
	if ig != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	if t == 0 {
		goto v
	}
	ih = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ih {
		goto v
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ii
	if ii != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if b2 == 0 {
		goto w
	}
	ij = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ij {
		goto w
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = ik
	if ik != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
w:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if b3 == 0 {
		goto x
	}
	il = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < il {
		goto x
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = im
	if im != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
x:
	in = m.G1
	Fn8063(m, in+21177, J, in+1558)
	a = m.M
	dc = 0
	if an == dc {
		aG = x
		aH = dc
		aI = y
		aJ = z
		aK = A
		aL = B
		goto k
	}
	b4 = x
	b5 = dc
	b6 = y
	b7 = z
	b8 = A
	b9 = B
	goto P
e:
	ib = 0
	x = af
	y = ag
	z = ah
	J = ai
	A = aj
	B = ak
	s = ib
	t = ib
	goto b
Q:
	b0 = 0
	af = b0
	ag = b0
	ah = h9
	ai = ia
	aj = b0
	ak = b0
	goto e
bb:
	di = 0
	e = m.Env.PyList_New(m, di)
	a = m.M
	if e != 0 {
		goto bc
	}
	h9 = di
	ia = 320
	goto Q
bd:
	if al == 0 {
		goto f
	}
	dg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dg {
		goto f
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dh
	if dh != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto f
y:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a3
	an = m.Env.PyList_New(m, a3)
	a = m.M
	if an != 0 {
		goto bb
	}
	h9 = a3
	ia = 319
	goto Q
N:
	if l2 != 1 {
		goto ba
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	df = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < df {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = df + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = br
	am = br
	goto y
O:
	iE = m.G1
	iF = Fn8248(m, l3, l1+l2<<2, b+112, b+100, l2, cb, iE+21187)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if iF < 0 {
		goto bd
	}
	if l2 != 0 {
		am = al
		goto y
	}
	if al != 0 {
		am = al
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bq + 21187
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bq + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bq + 95378
	iG = m.G10
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = m.Env.PyErr_Format(m, iH, bq+94797, b+80)
	a = m.M
	goto f
a9:
	cc = *(*int32)(unsafe.Add(a, uint32(l1)))
	de = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < de {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = de + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cc
	goto O
bc:
	cd = 0
	g = m.Env.PyList_New(m, cd)
	a = m.M
	if g == 0 {
		ce = 0
		af = ce
		ag = cd
		ah = e
		ai = 321
		aj = ce
		ak = ce
		goto e
	}
	dj = *(*int32)(unsafe.Add(a, uint32(am)+4))
	iM = m.G30
	if dj == iM {
		goto bg
	}
	iN = m.G31
	if dj != iN {
		goto bh
	}
bg:
	dk = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dk {
		dl = 0
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dk + 1
	dl = 0
bi:
	d = am
	dp = 0
	cf = dl
bj:
	cg = b + 116
	f = 0
	q = dp
d:
	if cf != 0 {
		goto bk
	}
	iP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iQ = m.G30
	dq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if iP != iQ {
		goto bl
	}
	if dq <= q {
		goto l
	}
	iR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(iR+q<<2)))
	dr = *(*int32)(unsafe.Add(a, uint32(ch)))
	if dr < 1073741824 {
		dt = dr
		cj = ch
		goto R
	}
	bu = ch
S:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bu
	c = bu
	E = q + 1
bm:
	if f == 0 {
		goto z
	}
	fd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fd {
		goto z
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fe
	if fe != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	ff = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[176])))
	cH = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[177])))
	jN = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, jM, cH, jN)
	a = m.M
	if bd == 0 {
		goto bn
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fg {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = fg + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bd
	be = bd
bp:
	cJ = 0
	fi = m.Env.PyObject_IsInstance(m, c, be)
	a = m.M
	if fi != -1 {
		goto bq
	}
	h = cJ
	i = c
	j = d
	k = 325
a:
	db = 0
	S = h
	T = i
	U = j
	V = e
	W = k
	X = db
	Y = db
	Z = db
g:
	h6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < h6 {
		bT = S
		bU = T
		bV = V
		bW = W
		bX = X
		bY = Y
		bZ = Z
		goto A
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = h7
	if h7 != 0 {
		bT = S
		bU = T
		bV = V
		bW = W
		bX = X
		bY = Y
		bZ = Z
		goto A
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	bT = S
	bU = T
	bV = V
	bW = W
	bX = X
	bY = Y
	bZ = Z
A:
	x = bT
	y = bU
	z = bV
	J = bW
	A = g
	B = bX
	s = bY
	t = bZ
	goto b
bh:
	bt = m.Env.PyObject_GetIter(m, am)
	a = m.M
	if bt == 0 {
		dm = 0
		af = dm
		ag = cd
		ah = e
		ai = 324
		aj = g
		ak = dm
		goto e
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(iO)+112))
	if dn != 0 {
		d = bt
		dp = -1
		cf = dn
		goto bj
	}
	do = 0
	h = do
	i = do
	j = bt
	k = 324
	goto a
h:
	h5 = 0
	S = a0
	T = c
	U = d
	V = e
	W = a1
	X = h5
	Y = a2
	Z = h5
	goto g
i:
	h4 = 0
	S = aX
	T = c
	U = d
	V = e
	W = aY
	X = h4
	Y = h4
	Z = aZ
	goto g
c:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = h3
	aX = h3
	aY = H
	aZ = I
	goto i
B:
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	G = c9
	H = da
	I = 0
	goto c
T:
	hI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hI {
		goto U
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hJ
	if hJ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
U:
	hK = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lw
	lx = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = lx
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	hL = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aF
	ly = *(*int32)(unsafe.Add(a, uint32(v)+8))
	lz = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	hM = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	hN = 25
	hO = 31
	hP = 2
	hQ = 7
	aV = Fn8292(m, b+112, 4, ly+lz+33, hM<<(uint(hN)%32)>>(uint(hO)%32)+int32(uint32(hM)>>(uint(hP)%32))&hQ|(hL<<(uint(hN)%32)>>(uint(hO)%32)+int32(uint32(hL)>>(uint(hP)%32))&hQ))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aV
	hR = 327
	if aV == 0 {
		aX = aR
		aY = hR
		aZ = v
		goto i
	}
	hS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hS {
		goto V
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hT
	if hT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
V:
	hU = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hU {
		goto W
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = hV
	if hV != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
W:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aV
	lA = m.G10
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	aW = Fn8056(m, lB, b+108, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aW
	hW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hW {
		goto X
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hX
	if hX != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
X:
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hY
	if aW == hY {
		h = c7
		i = c
		j = d
		k = hR
		goto a
	}
	bo = 0
	Fn8097(m, aW, bo, bo, bo)
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if hZ <= 1073741823 {
		goto br
	}
	G = b + 140
	H = 327
	I = bo
	goto c
Y:
	hH = 0
	if c2 != 0 {
		S = c0
		T = c1
		U = c2
		V = c3
		W = c4
		X = c5
		Y = hH
		Z = c6
		goto g
	}
	bT = c0
	bU = c1
	bV = c3
	bW = c4
	bX = c5
	bY = hH
	bZ = c6
	goto A
Z:
	Fn8256(m, bj, aA, ay, az)
	a = m.M
	c0 = 0
	c1 = c
	c2 = d
	c3 = e
	c4 = hF
	c5 = bP
	c6 = hG
	goto Y
aa:
	hF = hE
	hG = 0
	goto Z
bs:
	hB = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hB
	hC = b + 140
	hD = 340
	if hB == 0 {
		c8 = aU
		c9 = hC
		da = hD
		goto B
	}
	G = hC
	H = hD
	I = bn
	goto c
ab:
	h = 0
	i = c
	j = d
	k = hA
	goto a
ac:
	cZ = 341
	bQ = 0
	hc = -1
	hd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	he = hd + hc
	if uint32(hd) <= uint32(he) {
		goto bt
	}
	lk = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(lk+he<<2)))
	hf = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hf {
		hg = bR
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = hf + 1
	ad = bR
bu:
	if ad == 0 {
		h = bQ
		i = c
		j = d
		k = cZ
		goto a
	}
	lm = m.G1
	bS = m.Env.PyObject_Str(m, ad)
	a = m.M
	if bS == 0 {
		aX = bQ
		aY = cZ
		aZ = ad
		goto i
	}
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[180])))
	lo = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	lp = m.G20
	if lo == lp {
		ae = bS
		goto bv
	}
	hh = Fn8249(m, bS, ln)
	a = m.M
	if hh == 0 {
		aX = bQ
		aY = cZ
		aZ = ad
		goto i
	}
	ae = hh
bv:
	hi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hi {
		goto ae
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hj
	if hj != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ae:
	hk = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = lr
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aE
	hl = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	hm = 340
	ls = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	lt = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	hn = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	ho = 25
	hp = 31
	hq = 2
	hr = 7
	bm = Fn8292(m, b+112, 4, ls+lt+33, hn<<(uint(ho)%32)>>(uint(hp)%32)+int32(uint32(hn)>>(uint(hq)%32))&hr|(hl<<(uint(ho)%32)>>(uint(hp)%32)+int32(uint32(hl)>>(uint(hq)%32))&hr))
	a = m.M
	if bm == 0 {
		a0 = bQ
		a1 = hm
		a2 = ae
		goto h
	}
	hs = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hs {
		goto af
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ht
	if ht != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	hu = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hu {
		goto ag
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hv
	if hv != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ag:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hw
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bm
	lu = m.G10
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	aU = Fn8056(m, lv, b+108, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hw
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aU
	hx = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hx {
		goto ah
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hy
	if hy != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ah:
	if aU == 0 {
		hA = hm
		goto ab
	}
	bn = 0
	Fn8097(m, aU, bn, bn, bn)
	a = m.M
	hz = *(*int32)(unsafe.Add(a, uint32(aU)))
	if hz <= 1073741823 {
		goto bs
	}
	G = b + 140
	H = 340
	I = bn
	goto c
bw:
	h = 0
	i = c
	j = d
	k = 342
	goto a
ai:
	h = 0
	i = f
	j = fb
	k = fc
	goto a
l:
	dv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dv {
		goto aj
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dw
	if dw != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aj:
	aM = m.Env.PySet_New(m, e)
	a = m.M
	if aM != 0 {
		goto bx
	}
	dx = 0
	af = dx
	ag = f
	ah = e
	ai = 345
	aj = g
	ak = dx
	goto e
bk:
	ck = m.T0[cf].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ck
	if ck != 0 {
		c = ck
		E = q
		goto bm
	}
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto l
	}
	iS = m.G25
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = Fn8086(m, du, iT)
	a = m.M
	if iU != 0 {
		goto by
	}
	fb = d
	fc = 324
	goto ai
R:
	*(*int32)(unsafe.Add(a, uint32(cj))) = dt + 1
	bu = cj
	goto S
bl:
	if dq <= q {
		goto l
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d+16+q<<2)))
	ds = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ds {
		bu = ci
		goto S
	}
	dt = ds
	cj = ci
	goto R
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
bx:
	l = m.Env.PySequence_List(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l
	if l == 0 {
		fb = aM
		fc = 345
		goto ai
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dy {
		goto ak
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dz
	if dz != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ak:
	dA = 0
	iV = m.Env.PyList_Sort(m, l)
	a = m.M
	if !(dA <= iV) {
		af = dA
		ag = f
		ah = e
		ai = 345
		aj = g
		ak = 0
		goto e
	}
	dB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dB {
		goto al
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dC
	if dC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
al:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bv
	iW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if iW == bv {
		aP = bv
		aQ = bv
		goto m
	}
	dD = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[176])))
	cl = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[181])))
	iY = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, iX, cl, iY)
	a = m.M
	if a4 == 0 {
		goto bz
	}
	dE = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dE {
		K = a4
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dE + 1
	K = a4
am:
	i2 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	i3 = m.G21
	if i2 == i3 {
		goto bA
	}
	aN = 0
	a5 = K
	dL = -2147483647
	dM = cg
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aN
	i4 = Fn8056(m, a5, dM, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i4
	if aN == 0 {
		goto C
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dN {
		goto C
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dO
	if dO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
C:
	dP = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dP {
		goto an
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = dQ
	if dQ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
an:
	ao = 349
	co = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if C == co {
		goto ao
	}
	dR = *(*int32)(unsafe.Add(a, uint32(C)+4))
	i5 = m.G30
	if dR == i5 {
		goto bC
	}
	i6 = m.G31
	if dR != i6 {
		goto bD
	}
bC:
	dS = *(*int32)(unsafe.Add(a, uint32(C)))
	if dS <= 1073741823 {
		goto bE
	}
	bA = 0
	a6 = 0
	n = C
D:
	dY = 0
	o = dY
	L = bA
	p = dY
E:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if a6 != 0 {
		goto bF
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ja = m.G30
	dZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if i9 != ja {
		goto bG
	}
	if dZ <= L {
		goto n
	}
	jb = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(jb+L<<2)))
	d0 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if d0 < 1073741824 {
		cs = cq
		d2 = d0
		goto ap
	}
	bB = cq
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bB
	r = bB
	bC = L + 1
bH:
	d6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jf = m.G31
	if d6 == jf {
		goto bI
	}
	jg = m.G30
	if d6 != jg {
		goto bJ
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if d7 != 2 {
		a7 = d7
		goto ar
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < d9 {
		ea = d8
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = d9 + 1
	jh = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ea = jh
bK:
	cv = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < eb {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = eb + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cv
	cy = cu
as:
	eh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eh {
		goto at
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ei
	if ei != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	N = cy
F:
	if o == 0 {
		goto G
	}
	er = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < er {
		goto G
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = es
	if es != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if p == 0 {
		goto H
	}
	et = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < et {
		goto H
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eu
	if eu != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ev
	ew = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[176])))
	cB = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[182])))
	ju = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, jt, cB, ju)
	a = m.M
	if a8 == ev {
		goto bM
	}
	ex = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ex {
		O = a8
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = ex + 1
	O = a8
au:
	jy = *(*int32)(unsafe.Add(a, uint32(O)+4))
	jz = m.G21
	if jy == jz {
		goto bN
	}
	eE = 0
	a9 = O
	eF = cg
	eG = -2147483646
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eE
	jA = Fn8056(m, a9, eF, eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = jA
	bF = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bF == 0 {
		goto I
	}
	eH = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eH {
		goto I
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = eI
	if eI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eJ {
		goto av
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eK
	if eK != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
av:
	eL = 0
	ba = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ba == eL {
		goto aw
	}
	jB = m.Env.PyList_Extend(m, an, ba)
	a = m.M
	if jB == -1 {
		goto aw
	}
	eM = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eM {
		o = N
		L = bC
		p = aO
		goto E
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eN
	if eN != 0 {
		o = N
		L = bC
		p = aO
		goto E
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	o = N
	L = bC
	p = aO
	goto E
ax:
	fa = 0
	af = fa
	ag = f
	ah = l
	ai = 349
	aj = g
	ak = fa
	goto e
ao:
	af = co
	ag = f
	ah = l
	ai = ao
	aj = g
	ak = 0
	goto e
ay:
	c0 = o
	c1 = f
	c2 = ap
	c3 = l
	c4 = 349
	c5 = p
	c6 = n
	goto Y
az:
	x = N
	y = f
	z = l
	J = 350
	A = g
	B = aO
	s = 0
	t = n
	goto b
aw:
	x = N
	y = f
	z = l
	J = 350
	A = g
	B = aO
	s = eL
	t = n
	goto b
m:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eQ
	eR = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[176])))
	cD = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[183])))
	jG = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, jF, cD, jG)
	a = m.M
	if bb == eQ {
		goto bP
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eS {
		D = bb
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = eS + 1
	D = bb
aA:
	cE = m.Env.PyNumber_Add(m, an, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cE
	if cE != 0 {
		goto bQ
	}
	eV = 0
	S = aP
	T = f
	U = D
	V = l
	W = 352
	X = aQ
	Y = eV
	Z = eV
	goto g
bz:
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF == 0 {
		goto bR
	}
	iZ = m.G15
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = m.Env.PyErr_GivenExceptionMatches(m, dF, i0)
	a = m.M
	if i1 == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	dG = Fn8070(m, cl)
	a = m.M
	if dG == 0 {
		goto ax
	}
	K = dG
	goto am
bA:
	cm = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(K)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dH {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = dH + 1
bS:
	dI = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < dI {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = dI + 1
bT:
	dJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dJ {
		goto aB
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dK
	if dK != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aB:
	aN = cn
	a5 = cm
	dL = 2
	dM = b + 112
	goto bB
aC:
	if 1073741823 < cp {
		bA = bx
		a6 = by
		n = bz
		goto D
	}
	dX = cp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dX
	if dX != 0 {
		bA = bx
		a6 = by
		n = bz
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	bA = bx
	a6 = by
	n = bz
	goto D
bD:
	bw = m.Env.PyObject_GetIter(m, C)
	a = m.M
	if bw == 0 {
		goto ao
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(i7)+112))
	if dV != 0 {
		goto bU
	}
	dW = 0
	x = co
	y = f
	z = l
	J = ao
	A = g
	B = dW
	s = dW
	t = bw
	goto b
bE:
	dT = dS + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = dT
	dU = 0
	cp = dT
	bx = dU
	by = dU
	bz = C
	goto aC
bU:
	i8 = *(*int32)(unsafe.Add(a, uint32(C)))
	cp = i8
	bx = -1
	by = dV
	bz = bw
	goto aC
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = em
	eO = m.G1
	if ap != 0 {
		goto bW
	}
	eP = 24961
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eO + eP
	jC = m.G24
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	jE = m.Env.PyErr_Format(m, jD, eO+48057, b+32)
	a = m.M
	goto ay
n:
	d4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d4 {
		aP = o
		aQ = p
		goto m
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d5
	if d5 != 0 {
		aP = o
		aQ = p
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aP = o
	aQ = p
	goto m
bF:
	ct = m.T0[a6].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ct
	if ct != 0 {
		r = ct
		bC = L
		goto bH
	}
	d3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d3 == 0 {
		goto n
	}
	jc = m.G25
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = Fn8086(m, d3, jd)
	a = m.M
	if je != 0 {
		goto bY
	}
	x = o
	y = f
	z = l
	J = ao
	A = g
	B = p
	s = 0
	t = n
	goto b
ap:
	*(*int32)(unsafe.Add(a, uint32(cs))) = d2 + 1
	bB = cs
	goto aq
bG:
	if dZ <= L {
		goto n
	}
	cr = *(*int32)(unsafe.Add(a, uint32(n+16+L<<2)))
	d1 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < d1 {
		bB = cr
		goto aq
	}
	cs = cr
	d2 = d1
	goto ap
bY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
bJ:
	u = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if u != 0 {
		goto bZ
	}
	x = o
	y = f
	z = l
	J = ao
	A = g
	B = p
	s = 0
	t = n
	goto b
b0:
	bD = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ef = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ef {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = ef + 1
b1:
	cx = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cx
	eg = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < eg {
		cy = bD
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = eg + 1
	cy = bD
	goto as
ar:
	if a7 < 3 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	ji = m.G1
	jj = m.G24
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = m.Env.PyErr_Format(m, jk, ji+94881, b)
	a = m.M
	x = o
	y = f
	z = l
	J = ao
	A = g
	B = p
	s = 0
	t = n
	goto b
bI:
	ec = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if ec == 2 {
		goto b0
	}
	a7 = ec
	goto ar
b2:
	cw = 0
	if a7 < cw {
		x = o
		y = f
		z = l
		J = ao
		A = g
		B = p
		s = cw
		t = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a7
	ed = m.G1
	if a7 == 1 {
		goto b3
	}
	ee = 24961
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ed + ee
	jm = m.G24
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = m.Env.PyErr_Format(m, jn, ed+48057, b+16)
	a = m.M
	x = o
	y = f
	z = l
	J = ao
	A = g
	B = p
	s = cw
	t = n
	goto b
b3:
	ee = 95378
	goto b4
bZ:
	ej = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ej {
		goto aD
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ek
	if ek != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aD:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cz
	jp = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(jp)+112))
	ap = m.T0[cA].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if ap == cz {
		em = cz
		goto b5
	}
	el = m.T0[cA].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = el
	if el != 0 {
		goto b6
	}
	em = 1
b5:
	en = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < en {
		goto aE
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eo
	if eo != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aE:
	jq = Fn8323(m)
	a = m.M
	if jq == 0 {
		goto bV
	}
	goto ay
b6:
	jr = m.T0[cA].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	js = Fn8324(m, jr, 2)
	a = m.M
	if !(0 <= js) {
		S = o
		T = f
		U = ap
		V = l
		W = 349
		X = p
		Y = u
		Z = n
		goto g
	}
	ep = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ep {
		N = ap
		goto F
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eq
	if eq != 0 {
		N = ap
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	N = ap
	goto F
bM:
	ey = m.Env.PyErr_Occurred(m)
	a = m.M
	if ey == 0 {
		goto b7
	}
	jv = m.G15
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = m.Env.PyErr_GivenExceptionMatches(m, ey, jw)
	a = m.M
	if jx == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	ez = Fn8070(m, cB)
	a = m.M
	if ez == 0 {
		goto az
	}
	O = ez
	goto au
bN:
	bE = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bE
	cC = *(*int32)(unsafe.Add(a, uint32(O)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eA {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = eA + 1
b8:
	eB = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < eB {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = eB + 1
b9:
	eC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eC {
		goto aF
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eD
	if eD != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aF:
	eE = bE
	a9 = cC
	eF = b + 112
	eG = 3
	goto bO
bW:
	eP = 95378
	goto bX
J:
	af = aP
	ag = f
	ah = l
	ai = 352
	aj = g
	ak = aQ
	goto e
bP:
	eT = m.Env.PyErr_Occurred(m)
	a = m.M
	if eT == 0 {
		goto ca
	}
	jH = m.G15
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	jJ = m.Env.PyErr_GivenExceptionMatches(m, eT, jI)
	a = m.M
	if jJ == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ca:
	eU = Fn8070(m, cD)
	a = m.M
	if eU == 0 {
		goto J
	}
	D = eU
	goto aA
bQ:
	jK = *(*int32)(unsafe.Add(a, uint32(D)+4))
	jL = m.G21
	if jK == jL {
		goto cb
	}
	bc = D
	e0 = 0
	e1 = -2147483647
	e2 = cg
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e0
	e3 = Fn8056(m, bc, e2, e1)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bH == 0 {
		goto K
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < e4 {
		goto K
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = e5
	if e5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	cG = *(*int32)(unsafe.Add(a, uint32(b)+132))
	e6 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < e6 {
		goto aG
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = e7
	if e7 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < e8 {
		goto aH
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e9
	if e9 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aH:
	if e3 != 0 {
		b4 = aP
		b5 = e3
		b6 = f
		b7 = l
		b8 = g
		b9 = aQ
		goto P
	}
	goto J
cb:
	bG = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bG
	cF = *(*int32)(unsafe.Add(a, uint32(D)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < eW {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = eW + 1
cd:
	eX = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < eX {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = eX + 1
ce:
	eY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eY {
		goto aI
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eZ
	if eZ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aI:
	bc = cF
	e0 = bG
	e1 = 2
	e2 = b + 112
	goto cc
bn:
	fh = m.Env.PyErr_Occurred(m)
	a = m.M
	if fh == 0 {
		goto aJ
	}
	jO = m.G15
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = m.Env.PyErr_GivenExceptionMatches(m, fh, jP)
	a = m.M
	if jQ != 0 {
		goto cf
	}
	G = b + 140
	H = 325
	I = 0
	goto c
aJ:
	cI = Fn8070(m, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cI
	if cI != 0 {
		be = cI
		goto bp
	}
	h = 0
	i = c
	j = d
	k = 325
	goto a
cf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
bq:
	fj = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fj {
		goto aK
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fk
	if fk != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aK:
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fl
	if fi == fl {
		goto cg
	}
	fm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fm != 0 {
		goto ch
	}
	bf = 0
ci:
	fA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if fA <= bf {
		goto aL
	}
	if bf <= fA>>1 {
		goto aL
	}
	fB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fB {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fB + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bf + 1
	j1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(j1+bf<<2))) = c
	f = c
	q = E
	goto d
cg:
	kd = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[184])))
	ke = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(ke)+72))
	if fJ == 0 {
		goto ck
	}
	kf = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, c, fI)
	a = m.M
	as = kf
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = as
	cO = 330
	if as == 0 {
		h = cJ
		i = c
		j = d
		k = cO
		goto a
	}
	kh = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[185])))
	ki = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(ki)+72))
	if fL == 0 {
		goto cm
	}
	kj = m.T0[fL].(func(*base.Module, int32, int32) int32)(m, c, fK)
	a = m.M
	at = kj
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = at
	if at == 0 {
		h = cJ
		i = c
		j = d
		k = cO
		goto a
	}
	bK = 0
	fM = Fn8291(m, as, at)
	a = m.M
	if fM < bK {
		h = bK
		i = c
		j = d
		k = cO
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fN {
		goto aM
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fO
	if fO != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	fP = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fP {
		goto aN
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fQ
	if fQ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aN:
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fR
	if fM == fR {
		goto co
	}
	fS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fS == 0 {
		goto aO
	}
	kl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(kl+fS<<2+-4)))
	fT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fT {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = fT + 1
cp:
	km = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Q
	kn = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if fV == 0 {
		goto cq
	}
	ko = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, Q, fU)
	a = m.M
	au = ko
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = au
	cP = 331
	if au == 0 {
		h = bK
		i = c
		j = d
		k = cP
		goto a
	}
	fW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fW {
		goto aP
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fX
	if fX != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aP:
	kq = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[186])))
	kr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(kr)+72))
	if fZ == 0 {
		goto cs
	}
	ks = m.T0[fZ].(func(*base.Module, int32, int32) int32)(m, c, fY)
	a = m.M
	av = ks
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = av
	if av == 0 {
		h = bK
		i = c
		j = d
		k = cP
		goto a
	}
	f0 = 0
	f1 = Fn8269(m, au, av)
	a = m.M
	if f1 < f0 {
		h = f0
		i = c
		j = d
		k = cP
		goto a
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < f2 {
		goto aQ
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = f3
	if f3 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	f4 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < f4 {
		goto aR
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = f5
	if f5 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aR:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f6
	if f1 == f6 {
		goto aO
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ab
	ku = m.G1
	bh = 333
	bL = m.Env.PyObject_Str(m, c)
	a = m.M
	if bL == ab {
		h = ab
		i = c
		j = d
		k = bh
		goto a
	}
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[180])))
	kw = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	kx = m.G20
	if kw == kx {
		w = bL
		goto cu
	}
	f7 = Fn8249(m, bL, kv)
	a = m.M
	if f7 == 0 {
		h = ab
		i = c
		j = d
		k = bh
		goto a
	}
	w = f7
cu:
	f8 = -1
	f9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ga = f9 + f8
	if uint32(f9) <= uint32(ga) {
		goto cv
	}
	ky = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(ky+ga<<2)))
	gb = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gb {
		gc = bM
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = gb + 1
	aw = bM
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aw
	if aw == 0 {
		a0 = ab
		a1 = bh
		a2 = w
		goto h
	}
	kA = m.G1
	bN = m.Env.PyObject_Str(m, aw)
	a = m.M
	if bN == 0 {
		a0 = ab
		a1 = bh
		a2 = w
		goto h
	}
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[180])))
	kC = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	kD = m.G20
	if kC == kD {
		ac = bN
		goto cx
	}
	gd = Fn8249(m, bN, kB)
	a = m.M
	if gd == 0 {
		a0 = ab
		a1 = bh
		a2 = w
		goto h
	}
	ac = gd
cx:
	ge = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ge {
		goto aT
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gf
	if gf != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aT:
	gg = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = kF
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	gh = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	kG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	kH = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	gi = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	gj = 25
	gk = 31
	gl = 2
	gm = 7
	aS = Fn8292(m, b+112, 4, kG+kH+33, gi<<(uint(gj)%32)>>(uint(gk)%32)+int32(uint32(gi)>>(uint(gl)%32))&gm|(gh<<(uint(gj)%32)>>(uint(gk)%32)+int32(uint32(gh)>>(uint(gl)%32))&gm))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aS
	gn = 332
	if aS != 0 {
		goto cy
	}
	S = ab
	T = c
	U = d
	V = e
	W = gn
	X = 0
	Y = w
	Z = ac
	goto g
aL:
	kc = m.Env.PyList_Append(m, e, c)
	a = m.M
	if kc != -1 {
		f = c
		q = E
		goto d
	}
	h = 0
	i = c
	j = d
	k = 329
	goto a
cz:
	j2 = m.G1
	cM = 328
	aR = 0
	bI = m.Env.PyObject_Str(m, c)
	a = m.M
	if bI == aR {
		h = aR
		i = c
		j = d
		k = cM
		goto a
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[180])))
	j4 = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	j5 = m.G20
	if j4 == j5 {
		v = bI
		goto cA
	}
	fC = Fn8249(m, bI, j3)
	a = m.M
	if fC == 0 {
		h = aR
		i = c
		j = d
		k = cM
		goto a
	}
	v = fC
cA:
	fD = -1
	fE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fF = fE + fD
	if uint32(fE) <= uint32(fF) {
		goto cB
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(j6+fF<<2)))
	fG = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fG {
		fH = bJ
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fG + 1
	ar = bJ
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ar
	if ar == 0 {
		aX = aR
		aY = cM
		aZ = v
		goto i
	}
	j8 = m.G1
	bg = m.Env.PyObject_Str(m, ar)
	a = m.M
	if bg != 0 {
		goto cD
	}
	G = b + 132
	H = 328
	I = v
	goto c
ch:
	jR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = *(*int32)(unsafe.Add(a, uint32(jR+fm<<2+-4)))
	fn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fn {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = fn + 1
cE:
	jS = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = P
	jT = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(jT)+72))
	if fp == 0 {
		goto cF
	}
	jU = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, P, fo)
	a = m.M
	aa = jU
cG:
	cK = 326
	cL = 0
	if aa == cL {
		h = cL
		i = c
		j = d
		k = cK
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fq {
		goto aV
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fr
	if fr != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aV:
	jW = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[186])))
	jX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(jX)+72))
	if ft == 0 {
		goto cH
	}
	jY = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, c, fs)
	a = m.M
	aq = jY
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aq
	if aq == 0 {
		a0 = cL
		a1 = cK
		a2 = aa
		goto h
	}
	fu = 0
	fv = Fn8269(m, aa, aq)
	a = m.M
	if fv < fu {
		a0 = fu
		a1 = cK
		a2 = aa
		goto h
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fw {
		goto aW
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fx
	if fx != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aW:
	fy = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fy {
		goto aX
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fz
	if fz != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if fv != 0 {
		goto cz
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bf = j0
	goto ci
cF:
	jV = m.Env.PyObject_GetAttr(m, P, fo)
	a = m.M
	aa = jV
	goto cG
cH:
	jZ = m.Env.PyObject_GetAttr(m, c, fs)
	a = m.M
	aq = jZ
	goto cI
aU:
	ar = fH
	goto cC
cB:
	j7 = Fn8326(m, e, fD)
	a = m.M
	fH = j7
	goto aU
cD:
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[180])))
	ka = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	kb = m.G20
	if ka == kb {
		*(*int32)(unsafe.Add(a, uint32(b)+132)) = bg
		aF = bg
		goto T
	}
	cN = Fn8249(m, bg, j9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cN
	if cN != 0 {
		aF = cN
		goto T
	}
	aX = aR
	aY = 328
	aZ = v
	goto i
ck:
	kg = m.Env.PyObject_GetAttr(m, c, fI)
	a = m.M
	as = kg
	goto cl
cm:
	kk = m.Env.PyObject_GetAttr(m, c, fK)
	a = m.M
	at = kk
	goto cn
co:
	gV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if gV != 0 {
		goto cJ
	}
	bk = 0
cK:
	g9 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if g9 <= bk {
		goto aY
	}
	if bk <= g9>>1 {
		goto aY
	}
	ha = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ha {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ha + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bk + 1
	le = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(le+bk<<2))) = c
	f = c
	q = E
	goto d
aO:
	bj = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kK = *(*int32)(unsafe.Add(a, uint32(bj)+92))
	cR = kK
cM:
	ax = *(*int32)(unsafe.Add(a, uint32(cR)))
	if ax == 0 {
		goto cN
	}
	kL = m.G5
	if ax != kL {
		goto cO
	}
cN:
	gA = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	if gA != 0 {
		cR = gA
		goto cM
	}
	cS = 0
	ay = cS
	az = cS
	aA = cS
cP:
	kN = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[187])))
	kO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(kO)+72))
	if gE == 0 {
		goto cQ
	}
	kP = m.T0[gE].(func(*base.Module, int32, int32) int32)(m, c, gD)
	a = m.M
	F = kP
cR:
	if F == 0 {
		goto aZ
	}
	gF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gF <= bO {
		goto a0
	}
	if bO <= gF>>1 {
		goto a0
	}
	gG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gG {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = gG + 1
cS:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bO + 1
	kR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(kR+bO<<2))) = F
cT:
	gH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gH {
		goto a1
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gI
	if gI != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a1:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gJ
	if aA == gJ {
		goto L
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gK {
		goto L
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gL
	if gL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
L:
	if ay == 0 {
		goto M
	}
	gM = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gM {
		goto M
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gN
	if gN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
M:
	if az == 0 {
		f = c
		q = E
		goto d
	}
	gO = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gO {
		f = c
		q = E
		goto d
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gP
	if gP != 0 {
		f = c
		q = E
		goto d
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	f = c
	q = E
	goto d
cq:
	kp = m.Env.PyObject_GetAttr(m, Q, fU)
	a = m.M
	au = kp
	goto cr
cs:
	kt = m.Env.PyObject_GetAttr(m, c, fY)
	a = m.M
	av = kt
	goto ct
aS:
	aw = gc
	goto cw
cv:
	kz = Fn8326(m, e, f8)
	a = m.M
	gc = kz
	goto aS
cy:
	gp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gp {
		goto a2
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gq
	if gq != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a2:
	gr = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gr {
		goto a3
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gs
	if gs != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a3:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	kI = m.G10
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	aT = Fn8056(m, kJ, b+108, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aT
	gt = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gt {
		goto a4
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gu
	if gu != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
a4:
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gv
	if aT == gv {
		h = cQ
		i = c
		j = d
		k = gn
		goto a
	}
	bi = 0
	Fn8097(m, aT, bi, bi, bi)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(aT)))
	if !(gw <= 1073741823) {
		G = b + 136
		H = 332
		I = bi
		goto c
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gx
	gy = b + 136
	gz = 332
	if gx == 0 {
		c8 = aT
		c9 = gy
		da = gz
		goto B
	}
	G = gy
	H = gz
	I = bi
	goto c
cO:
	gB = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gB {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = gB + 1
cU:
	cT = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < gC {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = gC + 1
cV:
	kM = m.Env.PyException_GetTraceback(m, ax)
	a = m.M
	ay = ax
	az = kM
	aA = cT
	goto cP
cQ:
	kQ = m.Env.PyObject_GetAttr(m, c, gD)
	a = m.M
	F = kQ
	goto cR
aZ:
	kT = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn8022(m, kT)
	a = m.M
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bP
	Fn8022(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bP
	kU = m.G4
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = Fn8262(m, bj, kV)
	a = m.M
	if kW != 0 {
		goto cW
	}
	hE = 335
	goto aa
a0:
	kS = m.Env.PyList_Append(m, e, F)
	a = m.M
	if kS == -1 {
		goto aZ
	}
	goto cT
cW:
	cU = m.G1
	Fn8063(m, cU+21177, 335, cU+1558)
	a = m.M
	Fn8261(m, bj, b+136, b+132, b+140)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[188])))
	kX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(kX)+72))
	if gR == 0 {
		goto cX
	}
	kY = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, c, gQ)
	a = m.M
	aB = kY
cY:
	gS = 337
	if aB == 0 {
		hE = gS
		goto aa
	}
	k0 = Fn8319(m, e, aB)
	a = m.M
	if k0 == -1 {
		hF = gS
		hG = aB
		goto Z
	}
	gT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gT {
		goto a5
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gU
	if gU != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a5:
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn8022(m, k1)
	a = m.M
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cV
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn8022(m, k2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cV
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn8022(m, k3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cV
	Fn8256(m, bj, aA, ay, az)
	a = m.M
	f = c
	q = E
	goto d
cX:
	kZ = m.Env.PyObject_GetAttr(m, c, gQ)
	a = m.M
	aB = kZ
	goto cY
aY:
	lj = m.Env.PyList_Append(m, g, c)
	a = m.M
	if lj != -1 {
		f = c
		q = E
		goto d
	}
	goto bw
cZ:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hb
	lf = m.G1
	bl = m.Env.PyObject_Str(m, c)
	a = m.M
	if bl != 0 {
		goto c0
	}
	G = b + 136
	H = 341
	I = hb
	goto c
cJ:
	k4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	R = *(*int32)(unsafe.Add(a, uint32(k4+gV<<2+-4)))
	gW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gW {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = gW + 1
c1:
	k5 = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = R
	k6 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(k6)+72))
	if gY == 0 {
		goto c2
	}
	k7 = m.T0[gY].(func(*base.Module, int32, int32) int32)(m, R, gX)
	a = m.M
	aC = k7
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aC
	cW = 339
	cX = 0
	if aC == cX {
		h = cX
		i = c
		j = d
		k = cW
		goto a
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gZ {
		goto a6
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = g0
	if g0 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a6:
	k9 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[186])))
	la = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(la)+72))
	if g2 == 0 {
		goto c4
	}
	lb = m.T0[g2].(func(*base.Module, int32, int32) int32)(m, c, g1)
	a = m.M
	aD = lb
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aD
	if aD == 0 {
		h = cX
		i = c
		j = d
		k = cW
		goto a
	}
	g3 = 0
	g4 = Fn8269(m, aC, aD)
	a = m.M
	if g4 < g3 {
		h = g3
		i = c
		j = d
		k = cW
		goto a
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < g5 {
		goto a7
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = g6
	if g6 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	g7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < g7 {
		goto a8
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = g8
	if g8 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if g4 != 0 {
		goto cZ
	}
	ld = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bk = ld
	goto cK
c2:
	k8 = m.Env.PyObject_GetAttr(m, R, gX)
	a = m.M
	aC = k8
	goto c3
c4:
	lc = m.Env.PyObject_GetAttr(m, c, g1)
	a = m.M
	aD = lc
	goto c5
c0:
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[180])))
	lh = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	li = m.G20
	if lh == li {
		*(*int32)(unsafe.Add(a, uint32(b)+136)) = bl
		aE = bl
		goto ac
	}
	cY = Fn8249(m, bl, lg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cY
	if cY != 0 {
		aE = cY
		goto ac
	}
	hA = 341
	goto ab
ad:
	ad = hg
	goto bu
bt:
	ll = Fn8326(m, g, hc)
	a = m.M
	hg = ll
	goto ad
br:
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = h0
	h1 = b + 140
	h2 = 327
	if h0 != 0 {
		G = h1
		H = h2
		I = bo
		goto c
	}
	c8 = aW
	c9 = h1
	da = h2
	goto B
}
func Fn8993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, dQ, b, dR, aE, aF, bm, dS, dT, D, ad, dU, dV, dW, ae, bn int32
	var o, bo, S, dX, aG, E, dY, bp, aH, af, dZ, d0, d1, bq, br, bs int32
	var aI, bt, d2, aJ, q, r, bu, d3, d4, bv, bw, ag, bx, d5, by, ah int32
	var bz, bA, T, d6, d7, d8, d9, aK, bB, bC, bD, ea, eb, ec, ai, bE int32
	var aj, bF, h, ed, aL, F, aM, bG, ee, ef, bH, bI, bJ, J, d, bK int32
	var eg, eh, aN, bL, ei, ej, ak, ek, bM, el, bN, em, c, en, al, bO int32
	var aO, eo, ep, bP, eq, bQ, er, bR, es, et, s, U, eu, bS, ev, bT int32
	var ew, ex, am, aP, ey, ez, eA, eB, aQ, aR, e, bU, bV, bW, eC, eD int32
	var bX, bY, an, bZ, eE, b0, aS, b1, b2, V, eF, eG, eH, eI, aT, b3 int32
	var b4, b5, eJ, eK, eL, W, b6, aU, b7, aV, b8, b9, i, ca, cb, aW int32
	var eM, aX, K, cc, cd, ce, cf, cg, ch, eN, ci, cj, eO, eP, eQ, ck int32
	var eR, eS, cl, cm, ao, cn, co, cp, eT, eU, aY, cq, eV, eW, cr, g int32
	var t, eX, eY, G, l, cs, ct, cu, eZ, e0, e1, e2, cv, cw, cx, e3 int32
	var e4, L, cy, aZ, a0, cz, cA, cB, cC, ap, a1, cD, cE, a2, cF, cG int32
	var cH, a3, a4, X, Y, a5, cI, N, O, P, Q, cJ, aq, cK, cL, cM int32
	var cN, cO, cP, cQ, cR, cS, a6, e5, cT, cU, e6, e7, e8, cV, H, R int32
	var ar, as, at, au, cW, cX, a7, a8, cY, cZ, c0, c1, c2, c3, u, v int32
	var w, x, p, j, c4, av, c5, c6, c7, aw, c8, c9, a9, da, db, dc int32
	var e9, f, fa, I, fb, n, fc, fd, fe, Z, ba, bb, dd, de, bc, bd int32
	var df, be, ff, bf, dg, fg, dh, bg, di, bh, bi, dj, dk, bj, dl, fh int32
	var k, ax, fi, fj, dm, bk, dn, fk, ay, fl, fm, aa, do, fn, dp, dq int32
	var ab, dr, az, ds, dt, du, dv, dw, dx, aA, dy, dz, aB, dA, dB, aC int32
	var dC, dD, dE, y, z, A, B, C, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var aD, dN, dO, dP, ac int32
	var fo int64
	_, _, _, _, _, _, _, _ = dW, d1, d9, ec, eI, eL, eQ, e8
	bl = 0
	dQ = m.G0
	b = dQ - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bl
	dR = m.G1
	fo = *(*int64)(unsafe.Add(a, uint32(dR)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fo
	if l3 == bl {
		goto G
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aE < 0 {
		goto c
	}
	if aE == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af + 56978
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af + 95378
	dZ = m.G10
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, af+94797, b+96)
	a = m.M
c:
	dP = m.G1
	Fn8838(m, dP+56971, 510, dP+3178)
	a = m.M
	ac = 0
e:
	m.G0 = b + 176
	return ac
I:
	bu = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d3 = m.G31
	if bu == d3 {
		goto ah
	}
	d4 = m.G30
	if bu != d4 {
		goto ai
	}
	bv = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if bv != 2 {
		T = bv
		goto J
	}
	bw = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bx {
		by = bw
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bx + 1
	d5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	by = d5
aj:
	ah = *(*int32)(unsafe.Add(a, uint32(by)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bz {
		J = ag
		d = ah
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bz + 1
	J = ag
	d = ah
f:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bK
	eg = m.G5
	if J != eg {
		c = J
		goto j
	}
	eh = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[190])))
	bL = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bL {
		ak = aN
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bL + 1
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[190])))
	ak = ej
ak:
	ek = m.G5
	bM = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < bM {
		c = ak
		goto j
	}
	el = m.G5
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = bN
	if bN != 0 {
		c = ak
		goto j
	}
	em = m.G5
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
	c = ak
j:
	en = m.G5
	if d != en {
		goto al
	}
	al = 0
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if bO < 1073741824 {
		cE = al
		a2 = c
		cF = al
		cG = c
		cH = bO
		goto K
	}
	N = al
	O = c
	P = al
	Q = c
L:
	cJ = *(*int32)(unsafe.Add(a, uint32(S)+92))
	aq = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aJ
	if aq == 0 {
		goto k
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cK {
		goto k
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cL
	if cL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
k:
	if q == 0 {
		goto l
	}
	cM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cM {
		goto l
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cN
	if cN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	if r == 0 {
		y = N
		z = O
		A = P
		B = d
		C = Q
		goto g
	}
	cO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cO {
		y = N
		z = O
		A = P
		B = d
		C = Q
		goto g
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cP
	if cP != 0 {
		y = N
		z = O
		A = P
		B = d
		C = Q
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	y = N
	z = O
	A = P
	B = d
	C = Q
g:
	if C == 0 {
		goto m
	}
	dF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dF {
		goto m
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dG
	if dG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	if B == 0 {
		goto n
	}
	dH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dH {
		goto n
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dI
	if dI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	if y == 0 {
		goto o
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dJ {
		goto o
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dK
	if dK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	if A == 0 {
		goto p
	}
	dL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dL {
		goto p
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dM
	if dM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aD == 0 {
		ac = z
		goto e
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dN {
		ac = z
		goto e
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dO
	if dO != 0 {
		ac = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	ac = z
	goto e
am:
	bs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bs {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bs + 1
an:
	aI = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bt {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bt + 1
ao:
	d2 = m.Env.PyException_GetTraceback(m, E)
	a = m.M
	aJ = E
	q = aI
	r = d2
	goto I
ap:
	if D == 0 {
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bq {
		goto c
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = br
	if br != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto c
q:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bo
	S = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(S)+92))
	aG = dX
aq:
	E = *(*int32)(unsafe.Add(a, uint32(aG)))
	if E == 0 {
		goto ar
	}
	dY = m.G5
	if E != dY {
		goto am
	}
ar:
	bp = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if bp != 0 {
		aG = bp
		goto aq
	}
	aH = 0
	aJ = aH
	q = aH
	r = aH
	goto I
G:
	if l2 != 1 {
		goto ag
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bn {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bn + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ae
	o = ae
	goto q
H:
	dS = m.G1
	dT = Fn8934(m, l3, l1+l2<<2, b+152, b+148, l2, aE, dS+56978)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dT < 0 {
		goto ap
	}
	if l2 != 0 {
		o = D
		goto q
	}
	if D != 0 {
		o = D
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ad + 56978
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ad + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ad + 95378
	dU = m.G10
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_Format(m, dV, ad+94797, b+128)
	a = m.M
	goto c
af:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bm {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bm + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aF
	goto H
b:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c4
	av = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if av == c4 {
		goto r
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c5 {
		goto r
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = c6
	if c6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
r:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c7
	aw = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aw == c7 {
		goto s
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c8 {
		goto s
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = c9
	if c9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
s:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a9
	if j == a9 {
		goto t
	}
	da = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < da {
		goto t
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = db
	if db != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	dc = *(*int32)(unsafe.Add(a, uint32(S)+88))
	if dc == 0 {
		f = a9
		goto au
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	f = e9
au:
	fa = m.G10
	I = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = m.G24
	if f == I {
		goto u
	}
	n = *(*int32)(unsafe.Add(a, uint32(fb)))
	if f == n {
		goto u
	}
	fc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+84))
	if -1 < fd {
		goto M
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if fe&64 == 0 {
		goto M
	}
	if I == 0 {
		goto av
	}
	Z = 1
	if f == I {
		k = Z
		goto a
	}
	if f == n {
		k = Z
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if ba != 0 {
		goto aw
	}
	bb = f
ax:
	if bb == 0 {
		goto ay
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bb)+128))
	if dd != I {
		bb = dd
		goto ax
	}
	k = Z
a:
	ax = k
v:
	dm = ax
az:
	if dm == 0 {
		ab = p
		goto h
	}
u:
	bk = m.G1
	Fn8838(m, bk+56971, p, bk+3178)
	a = m.M
	Fn8839(m, S, b+172, b+164, b+168)
	a = m.M
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dn
	fk = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fk
	ay = 535
	fl = m.G10
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	aa = Fn8842(m, fm, b+156, -2147483647)
	a = m.M
	if aa == dn {
		ab = ay
		goto h
	}
	do = 0
	fn = m.G5
	Fn8883(m, aa, do, do, fn)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dp {
		ab = ay
		goto h
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dq
	if dq != 0 {
		ab = ay
		goto h
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	ab = ay
h:
	dr = *(*int32)(unsafe.Add(a, uint32(S)+92))
	az = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = aJ
	if az == 0 {
		goto w
	}
	ds = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ds {
		goto w
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dt
	if dt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
w:
	if q == 0 {
		goto x
	}
	du = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < du {
		goto x
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dv
	if dv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if r == 0 {
		goto y
	}
	dw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dw {
		goto y
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dx
	if dx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aA == 0 {
		goto z
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dy {
		goto z
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dz
	if dz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
z:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aB == 0 {
		goto A
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dA {
		goto A
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dB
	if dB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
A:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aC == 0 {
		goto B
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dC {
		goto B
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dD
	if dD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
B:
	dE = m.G1
	Fn8838(m, dE+56971, ab, dE+3178)
	a = m.M
	y = u
	z = 0
	A = v
	B = w
	C = x
	goto g
N:
	c3 = 0
	u = cZ
	v = c3
	w = c0
	x = c1
	p = c2
	j = c3
	goto b
C:
	cY = 0
	cZ = cY
	c0 = cY
	c1 = a7
	c2 = a8
	goto N
i:
	cW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cW {
		goto O
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cX
	if cX != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
O:
	u = au
	v = 0
	w = at
	x = ar
	p = as
	j = 0
	goto b
P:
	cR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cR {
		goto Q
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cS
	if cS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a6
	e5 = Fn8845(m)
	a = m.M
	if e5 != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cQ
	cT = m.G1
	if F != 0 {
		goto aB
	}
	cU = 24961
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cT + cU
	e6 = m.G24
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_Format(m, e7, cT+48057, b+80)
	a = m.M
aA:
	cV = 519
	H = 0
	if F == H {
		u = H
		v = H
		w = H
		x = a6
		p = cV
		j = H
		goto b
	}
	R = F
	ar = a6
	as = cV
	at = H
	au = H
	goto i
aD:
	ed = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ed)+112))
	F = m.T0[aL].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = F
	if F != 0 {
		goto aE
	}
	cQ = 0
	goto P
R:
	a7 = 0
	a8 = 519
	goto C
ai:
	h = m.Env.PyObject_GetIter(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = h
	if h != 0 {
		goto aD
	}
	goto R
aF:
	ai = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bE {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bE + 1
aG:
	aj = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bF {
		J = ai
		d = aj
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bF + 1
	J = ai
	d = aj
	goto f
J:
	if T < 3 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	d6 = m.G1
	d7 = m.G24
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_Format(m, d8, d6+94881, b+48)
	a = m.M
	goto R
ah:
	bA = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if bA == 2 {
		goto aF
	}
	T = bA
	goto J
aH:
	aK = 0
	bB = 519
	if T < aK {
		a7 = aK
		a8 = bB
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	bC = m.G1
	if T == 1 {
		goto aI
	}
	bD = 24961
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bC + bD
	ea = m.G24
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_Format(m, eb, bC+48057, b+64)
	a = m.M
	a7 = aK
	a8 = bB
	goto C
aI:
	bD = 95378
	goto aJ
aE:
	aM = m.T0[aL].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aM
	if aM == 0 {
		cQ = 1
		goto P
	}
	bG = 0
	ee = m.T0[aL].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ef = Fn8846(m, ee, 2)
	a = m.M
	if !(bG <= ef) {
		bH = 0
		R = F
		ar = bG
		as = 519
		at = bH
		au = bH
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bI {
		goto S
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ
	if bJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	J = F
	d = aM
	goto f
D:
	cI = 0
	u = cI
	v = aO
	w = d
	x = c
	p = a5
	j = cI
	goto b
d:
	cZ = X
	c0 = d
	c1 = c
	c2 = Y
	goto N
E:
	R = e
	ar = c
	as = a3
	at = d
	au = a4
	goto i
K:
	*(*int32)(unsafe.Add(a, uint32(a2))) = cH + 1
	N = cE
	O = a2
	P = cF
	Q = cG
	goto L
al:
	aO = 0
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[192])))
	bP = m.Env.PySequence_Contains(m, c, ep)
	a = m.M
	if !(aO <= bP) {
		a5 = 526
		goto D
	}
	if bP != 1 {
		goto aK
	}
	eq = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[193])))
	er = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if bR == 0 {
		goto aL
	}
	es = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, c, bQ)
	a = m.M
	s = es
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = s
	U = 527
	if s == 0 {
		a5 = U
		goto D
	}
	eu = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[194])))
	ev = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(ev)+64))
	if bT == 0 {
		goto aN
	}
	ew = m.G1
	ex = m.Env.Py_EnterRecursiveCall(m, ew+12646)
	a = m.M
	if ex != 0 {
		a5 = U
		goto D
	}
	am = 0
	aP = m.T0[bT].(func(*base.Module, int32, int32, int32) int32)(m, s, bS, am)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aP == am {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aP
	e = aP
aP:
	bU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bU {
		goto T
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bV
	if bV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eC = m.G31
	if bW == eC {
		goto aQ
	}
	eD = m.G30
	if bW != eD {
		goto aR
	}
	bX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bX != 2 {
		V = bX
		goto U
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	an = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bZ {
		b0 = bY
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bZ + 1
	eE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b0 = eE
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = an
	aS = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < b1 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = b1 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aS
	aV = an
V:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto W
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b9
	if b9 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ao = aV
F:
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto X
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = co
	if co != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cp
	eT = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cp
	g = eT
	t = ao
aU:
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[195])))
	G = m.Env.PyNumber_Add(m, t, eY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = G
	if G != 0 {
		goto aV
	}
	u = g
	v = aO
	w = d
	x = t
	p = 530
	j = 0
	goto b
aK:
	eU = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[196])))
	cq = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cq {
		cr = aY
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cq + 1
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[196])))
	cr = eW
aW:
	g = cr
	t = c
	goto aU
aL:
	et = m.Env.PyObject_GetAttr(m, c, bQ)
	a = m.M
	s = et
	goto aM
aN:
	aQ = 0
	aR = m.Env.PyObject_Call(m, s, bS, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aR
	if aR == aQ {
		X = aQ
		Y = U
		goto d
	}
	e = aR
	goto aP
aO:
	ey = m.Env.PyErr_Occurred(m)
	a = m.M
	if ey != 0 {
		X = am
		Y = U
		goto d
	}
	ez = m.G1
	eA = m.G14
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	m.Env.PyErr_SetString(m, eB, ez+45831)
	a = m.M
	X = am
	Y = U
	goto d
aX:
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ca {
		goto Y
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	if cb != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Y:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aW
	eM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(eM)+112))
	K = m.T0[aX].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = K
	if K == aW {
		cd = aW
		goto aY
	}
	cc = m.T0[aX].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cc
	if cc != 0 {
		goto aZ
	}
	cd = 1
aY:
	ce = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ce {
		goto Z
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cf
	if cf != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	cg = 527
	ch = 0
	eN = Fn8845(m)
	a = m.M
	if eN != 0 {
		X = ch
		Y = cg
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cd
	ci = m.G1
	if K != 0 {
		goto a0
	}
	cj = 24961
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ci + cj
	eO = m.G24
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, ci+48057, b+32)
	a = m.M
	X = ch
	Y = cg
	goto d
aa:
	a3 = 527
	a4 = 0
	goto E
aR:
	i = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if i != 0 {
		goto aX
	}
	goto aa
a2:
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = W
	b6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b6 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b6 + 1
a3:
	aU = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aU
	b7 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < b7 {
		aV = W
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = b7 + 1
	aV = W
	goto V
U:
	if V < 3 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eF = m.G1
	eG = m.G24
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_Format(m, eH, eF+94881, b)
	a = m.M
	goto aa
aQ:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b2 == 2 {
		goto a2
	}
	V = b2
	goto U
a4:
	aT = 0
	b3 = 527
	if V < aT {
		a3 = b3
		a4 = aT
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	b4 = m.G1
	if V == 1 {
		goto a5
	}
	b5 = 24961
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b4 + b5
	eJ = m.G24
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_Format(m, eK, b4+48057, b+16)
	a = m.M
	a3 = b3
	a4 = aT
	goto E
a5:
	b5 = 95378
	goto a6
aZ:
	ck = 0
	eR = m.T0[aX].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	eS = Fn8846(m, eR, 2)
	a = m.M
	if ck <= eS {
		goto a7
	}
	u = ck
	v = 0
	w = d
	x = c
	p = 527
	j = i
	goto b
a0:
	cj = 95378
	goto a1
a7:
	cl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cl {
		ao = K
		goto F
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cm
	if cm != 0 {
		ao = K
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	ao = K
	goto F
aV:
	l = Fn8967(m, G, d, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l
	if l == 0 {
		R = G
		ar = t
		as = 530
		at = d
		au = g
		goto i
	}
	cs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cs {
		goto ab
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ct
	if ct != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ab:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cu
	eZ = m.G12
	if g == eZ {
		goto ac
	}
	e0 = m.G11
	if g == e0 {
		goto ac
	}
	e1 = m.G5
	if g != e1 {
		goto a8
	}
ac:
	e2 = m.G12
	cx = base.B2i32(g == e2)
a9:
	if cx != 0 {
		goto ba
	}
	ap = l
	a1 = l
bb:
	cD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741824 <= cD {
		N = g
		O = ap
		P = a1
		Q = t
		goto L
	}
	cE = g
	a2 = ap
	cF = a1
	cG = t
	cH = cD
	goto K
a8:
	cv = 0
	cw = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if cv <= cw {
		cx = cw
		goto a9
	}
	u = g
	v = l
	w = d
	x = t
	p = 531
	j = cv
	goto b
ba:
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[192])))
	L = m.Env.PyNumber_Add(m, e4, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = L
	cy = 532
	aZ = 0
	if L == aZ {
		u = g
		v = l
		w = d
		x = t
		p = cy
		j = aZ
		goto b
	}
	a0 = Fn8967(m, l, L, 1)
	a = m.M
	if a0 == 0 {
		u = g
		v = l
		w = d
		x = t
		p = cy
		j = aZ
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cz {
		goto ad
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cA
	if cA != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	cB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cB {
		goto ae
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cC
	if cC != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ap = a0
	a1 = a0
	goto bb
aB:
	cU = 95378
	goto aC
M:
	fi = m.Env.PyErr_GivenExceptionMatches(m, f, I)
	a = m.M
	if fi != 0 {
		goto u
	}
	fj = m.Env.PyErr_GivenExceptionMatches(m, f, n)
	a = m.M
	dm = fj
	goto az
av:
	dh = 1
	if f == n {
		k = dh
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if bg == 0 {
		goto bc
	}
	di = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if 1 <= di {
		goto bd
	}
	ax = 0
	goto v
ay:
	ff = m.G18
	if I == ff {
		k = Z
		goto a
	}
	bf = f
be:
	if bf == 0 {
		goto bf
	}
	dg = *(*int32)(unsafe.Add(a, uint32(bf)+128))
	if dg != n {
		bf = dg
		goto be
	}
	k = Z
	goto a
aw:
	de = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if !(1 <= de) {
		ax = 0
		goto v
	}
	bc = ba + 16
	bd = de + -1
bg:
	df = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = base.B2i32(df == I) | base.B2i32(df == n)
	if be != 0 {
		k = be
		goto a
	}
	if bd != 0 {
		bc = bc + 4
		bd = bd + -1
		goto bg
	}
	k = be
	goto a
bf:
	fg = m.G18
	ax = base.B2i32(n == fg)
	goto v
bc:
	bj = f
bh:
	if bj == 0 {
		goto bi
	}
	dl = *(*int32)(unsafe.Add(a, uint32(bj)+128))
	if dl != n {
		bj = dl
		goto bh
	}
	k = dh
	goto a
bd:
	bh = bg + 16
	bi = di + -1
bj:
	dj = *(*int32)(unsafe.Add(a, uint32(bh)))
	dk = base.B2i32(dj == n)
	if dj == n {
		k = dk
		goto a
	}
	if bi != 0 {
		bh = bh + 4
		bi = bi + -1
		goto bj
	}
	k = dk
	goto a
bi:
	fh = m.G18
	k = base.B2i32(n == fh)
	goto a
}
