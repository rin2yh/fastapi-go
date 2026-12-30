//go:build !arm64 && !amd64

package p54

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p53"
	"unsafe"
)

func Fn229(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+613200)
	return b
}
func Fn232(m *base.Module, l0 int32) int32 {
	a := m.M
	var ei, b, ej, be, ek, el, em, bf, bg, at, aF, bh, bi, bj, bk, bl int32
	var bm, aG, en, eo, ep, eq, aH, bn, aI, bo, er, bp, aJ, es, bq, et int32
	var br, bs, bt, bu, bv, bw, bx, aK, i, aa, by, bz, aL, eu, ev, z int32
	var au, w, ew, ex, bA, bB, ey, bC, bD, aM, ab, ez, eA, aN, av, aO int32
	var aP, aw, ax, aQ, ay, aR, aS, eB, eC, bE, bF, az, eD, aA, bG, bH int32
	var eE, bI, bJ, eF, aB, bK, eG, bL, eH, bM, eI, bN, bO, bP, aT, eJ int32
	var eK, eL, bQ, aC, aD, eM, eN, eO, eP, bR, eQ, bS, bT, eR, bU, ac int32
	var bV, bW, bX, bY, eS, eT, bZ, eU, eV, eW, eX, aU, eY, eZ, e0, e1 int32
	var aV, e2, e3, b0, e4, e5, l, aW, e6, e7, e8, j, e9, fa, fb, fc int32
	var fd, fe, ff, fg, fh, fi, A, aX, b1, fj, fk, fl, b2, b3, fm, fn int32
	var e, x, b4, fo, fp, B, C, b5, b6, b7, b8, b9, fq, fr, fs, ca int32
	var cb, aY, ft, fu, fv, fw, aZ, fx, fy, fz, fA, a0, fB, fC, fD, fE int32
	var a1, fF, fG, fH, fI, a2, fJ, fK, fL, fM, a3, fN, fO, fP, fQ, a4 int32
	var fR, fS, fT, fU, a5, fV, fW, fX, fY, a6, fZ, f0, f1, f2, a7, f3 int32
	var f4, f5, f6, cc, f7, f8, f, ad, f9, ga, gb, gc, q, gd, ge, gf int32
	var gg, cd, gh, gi, ce, cf, cg, ae, gj, gk, gl, gm, r, gn, gp, gq int32
	var gr, ch, gs, gt, ci, cj, ck, af, gu, gv, gw, gx, s, gy, gz, gA int32
	var gB, cl, gC, gD, cm, cn, co, ag, gE, gF, gG, gH, t, gI, gJ, gK int32
	var gL, cp, gM, gN, cq, cr, cs, ct, gO, gP, y, gQ, cu, gR, gS, gT int32
	var cv, cw, cx, cy, cz, gU, gV, D, gW, gX, ah, gY, E, cA, cB, cC int32
	var cD, cE, gZ, g0, g1, cF, cG, cH, g2, g3, F, g4, g5, ai, g6, G int32
	var cI, cJ, cK, cL, cM, g7, g8, g9, cN, cO, cP, ha, hb, H, hc, hd int32
	var aj, he, I, cQ, cR, cS, cT, cU, hf, hg, hh, cV, cW, cX, hi, hj int32
	var J, hk, hl, ak, hm, K, cY, cZ, c0, c1, c2, hn, ho, hp, c3, c4 int32
	var c5, hq, hr, L, hs, ht, al, hu, N, c6, c7, c8, c9, da, hv, hw int32
	var hx, db, dc, dd, hy, hz, O, hA, hB, am, de, hC, hD, P, df, dg int32
	var dh, di, dj, hE, hF, hG, dk, dl, dm, hH, hI, Q, hJ, hK, an, dn int32
	var hL, hM, R, do, dp, dq, dr, ds, hN, hO, hP, dt, du, dv, hQ, hR int32
	var S, hS, hT, ao, hU, T, dw, dx, dy, dz, dA, hV, hW, hX, dB, dC int32
	var dD, hY, hZ, U, h0, h1, ap, h2, V, dE, dF, dG, dH, dI, h3, h4 int32
	var h5, dJ, dK, dL, h6, h7, W, h8, h9, aq, ia, ib, ic, X, dM, dN int32
	var dO, dP, dQ, id, ie, ig, dR, dS, Y, dT, ih, ii, ij, dU, dV, ar int32
	var as, dW, dX, u, n, v, dY, dZ, d0, d1, o, k, p, d2, d3, g int32
	var h, d4, d5, Z, d6, a8, a9, d7, d8, ik, il, im, ba, bb, d9, ea int32
	var eb, ec, c, d, in, ed, io, ip, bc, ee, aE, iq, ef, eg, ir, is int32
	var it, iu, iv, iw, eh, bd int32
	var ix, iy, iz, iA, iB, iC, iD int64
	_, _, _, _, _, _ = er, gd, gn, gy, gI, gQ
	ei = m.G0
	b = ei - 256
	m.G0 = b
	ej = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[0])))
	if be == 0 {
		goto af
	}
	if be != l0 {
		goto ag
	}
	bd = 0
j:
	m.G0 = b + 256
	return bd
af:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bf {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bf + 1
ah:
	bg = m.G1
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[0]))) = l0
	at = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[1]))) = at
	aF = 0
	if at != 0 {
		goto ai
	}
	c = aF
	d = 1
a:
	in = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[0])))
	if ed == 0 {
		goto aj
	}
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[1])))
	if c^1|base.B2i32(ip == 0) != 0 {
		aE = ed
		goto ak
	}
	bc = m.G1
	Fn243(m, bc+89756, d, bc+2415)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[0])))
	if ee == 0 {
		goto c
	}
	aE = ee
ak:
	iq = m.G1
	*(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[0]))) = 0
	ef = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ef {
		goto c
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eg
	if eg != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
c:
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[0])))
	if iw != 0 {
		goto al
	}
	eh = -1
am:
	bd = eh
	goto j
ag:
	ek = m.G1
	el = m.G6
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	m.Env.PyErr_SetString(m, em, ek+98072)
	a = m.M
	bd = -1
	goto j
ai:
	bh = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bh {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bh + 1
an:
	bi = m.G1
	bj = m.Env.PyImport_AddModuleRef(m, bi+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[2]))) = bj
	if bj == 0 {
		c = aF
		d = 1
		goto a
	}
	bk = m.G1
	bl = m.Env.PyImport_AddModuleRef(m, bk+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[3]))) = bl
	if bl == 0 {
		c = aF
		d = 1
		goto a
	}
	bm = 0
	aG = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[0])))
	eo = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[2])))
	ep = m.Env.PyObject_SetAttrString(m, en, aG+83040, eo)
	a = m.M
	if !(bm <= ep) {
		c = bm
		d = 1
		goto a
	}
	eq = m.G7
	aH = *(*int32)(unsafe.Add(a, uint32(eq)))
	if aH&-65536 == 51314688 {
		goto ao
	}
	bn = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(aH) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(aH)>>(uint(bn)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aI + 89761
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aI + 50801
	bo = b + 48
	er = m.Env.PyOS_snprintf(m, bo, int32(200), aI+74492, b+bn)
	a = m.M
	bp = 1
	aJ = 0
	es = m.Env.PyErr_WarnEx(m, aJ, bo, bp)
	a = m.M
	if es < aJ {
		c = aJ
		d = bp
		goto a
	}
ao:
	bq = 0
	et = m.G1
	br = m.Env.PyTuple_New(m, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[4]))) = br
	if br == 0 {
		c = bq
		d = 1
		goto a
	}
	bs = 0
	bt = m.G1
	bu = m.Env.PyBytes_FromStringAndSize(m, bt+98896, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[5]))) = bu
	if bu == 0 {
		c = bs
		d = 1
		goto a
	}
	bv = 0
	bw = m.G1
	bx = m.Env.PyUnicode_FromStringAndSize(m, bw+98896, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[6]))) = bx
	if bx == 0 {
		c = bv
		d = 1
		goto a
	}
	aK = 0
	i = m.Env.PyBytes_FromStringAndSize(m, aK, int32(890))
	a = m.M
	if i == aK {
		c = aK
		d = 1
		goto a
	}
	aa = i + 16
	by = 0
	bz = by
	aL = by
ap:
	eu = m.G1
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu+100864+aL))))
	z = bz
	au = ev | 65280
	w = aL + 1
aq:
	if au&1 == 0 {
		goto ar
	}
	ew = m.G1
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(ew+100864+w))))
	*(*uint8)(unsafe.Add(a, uint32(aa+z))) = uint8(ex)
	bA = 1
	aw = z + bA
	ax = w + bA
as:
	if 890 <= uint32(aw) {
		goto at
	}
	if au&512 == 0 {
		bz = aw
		aL = ax
		goto ap
	}
	z = aw
	au = int32(uint32(au) >> 1)
	w = ax
	goto aq
at:
	if ax != 663 {
		goto au
	}
	aQ = 0
	ay = aQ
	aR = aQ
	aS = aQ
av:
	eB = m.G1
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(eB+100608+ay))))
	bE = eC & 31
	bF = 0
	az = m.Env.PyUnicode_DecodeUTF8(m, aa+aR, bE, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	if az == bF {
		aA = az
		goto k
	}
	if uint32(aS) < 2 {
		aA = az
		goto k
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aA = eD
k:
	if aA != 0 {
		goto aw
	}
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bG {
		goto h
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bH
	if bH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	c = 0
	d = 1
	goto a
ar:
	bB = w + 2
	ey = m.G1
	bC = ey + 100864 + w
	bD = int32(*(*int8)(unsafe.Add(a, uint32(bC))))
	aM = bD & 255
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(bC+1))))
	if bD <= -1 {
		goto ax
	}
	aN = bB
	av = ab
	aO = aM
l:
	aP = av + 3
	if aP == 0 {
		goto ay
	}
	base.MemoryCopy(m, aa+z, aa+(z-(aO+av))+-3, aP)
ay:
	aw = aP + z
	ax = aN
	goto as
ax:
	if !(base.I32_extend8_s(ab) < 0) {
		aN = bB
		av = ab & 31
		aO = ab<<2&384 + aM
		goto l
	}
	ez = m.G1
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(ez+100864+w+2))))
	aN = w + 3
	av = eA
	aO = ab<<7&16256 + aM
	goto l
m:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	c = eb
	d = ec
	goto a
au:
	ik = m.G1
	il = m.G6
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	m.Env.PyErr_SetString(m, im, ik+73750)
	a = m.M
	ba = 0
	bb = 1
	d9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d9 {
		c = ba
		d = bb
		goto a
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ea
	if ea != 0 {
		c = ba
		d = bb
		goto a
	}
	eb = ba
	ec = bb
	goto m
az:
	eF = m.G1
	aB = aa + bI
	bK = m.Env.PyBytes_FromStringAndSize(m, aB, int32(24))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[7]))) = bK
	if bK == 0 {
		goto i
	}
	eG = m.G1
	bL = m.Env.PyBytes_FromStringAndSize(m, aB+24, int32(27))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[8]))) = bL
	if bL == 0 {
		goto i
	}
	eH = m.G1
	bM = m.Env.PyBytes_FromStringAndSize(m, aB+51, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[9]))) = bM
	if bM == 0 {
		goto i
	}
	eI = m.G1
	bN = m.Env.PyBytes_FromStringAndSize(m, aB+62, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[10]))) = bN
	if bN == 0 {
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bO {
		goto n
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bP
	if bP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	aT = 156
aA:
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ+768036+aT)))
	eL = m.Env.PyObject_Hash(m, eK)
	a = m.M
	if eL == -1 {
		goto h
	}
	bQ = aT + 4
	if bQ != 416 {
		aT = bQ
		goto aA
	}
	aC = -68
	aD = 0
aB:
	if 8 < uint32(aD) {
		goto aC
	}
	eM = m.G1
	eN = int32(*(*int8)(unsafe.Add(a, uint32(eM+101528+aD))))
	bR = eN
aD:
	eQ = m.G1
	bS = m.Env.PyLong_FromLong(m, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eQ+768036+aC+484))) = bS
	if bS == 0 {
		goto h
	}
	bT = aC + 4
	if bT != 0 {
		aC = bT
		aD = aD + 1
		goto aB
	}
	eR = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = eR
	bU = 1
	ac = m.Env.PyTuple_Pack(m, bU, b)
	a = m.M
	if ac == 0 {
		goto aE
	}
	bV = m.G1
	bW = Fn233(m, 0, bV+613360, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[11]))) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bX {
		bZ = bW
		goto aF
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bY
	if bY != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aG:
	eS = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[11])))
	bZ = eT
aF:
	if bZ != 0 {
		goto aH
	}
aE:
	eU = m.Env.PyErr_Occurred(m)
	a = m.M
	if eU != 0 {
		Z = bU
		goto f
	}
aH:
	eV = m.Env.PyErr_Occurred(m)
	a = m.M
	if eV != 0 {
		goto d
	}
	eW = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[12])))
	if eX == 0 {
		goto aI
	}
	aU = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[0])))
	eZ = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[13])))
	e0 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[14])))
	e1 = m.Env.PyObject_SetAttr(m, eY, eZ, e0)
	a = m.M
	if e1 < 0 {
		goto d
	}
aI:
	aV = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aV == 0 {
		goto d
	}
	e2 = m.G1
	e3 = m.Env.PyDict_GetItemString(m, aV, e2+89761)
	a = m.M
	if e3 != 0 {
		goto aJ
	}
	b0 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[0])))
	e5 = m.Env.PyDict_SetItemString(m, aV, b0+89761, e4)
	a = m.M
	if e5 < 0 {
		goto d
	}
aJ:
	l = m.G1
	aW = m.G9
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[15]))) = aW
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[16]))) = aW
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[17]))) = aW
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[18]))) = l + 768428
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[19]))) = l + 768408
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[20]))) = l + 768384
	e6 = Fn234(m)
	a = m.M
	if e6 < 0 {
		goto d
	}
	e7 = Fn235(m)
	a = m.M
	if e7 < 0 {
		goto d
	}
	e8 = Fn236(m)
	a = m.M
	if e8 < 0 {
		goto d
	}
	j = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fi
	A = Fn237(m, b+48, 10)
	a = m.M
	if A != 0 {
		goto aK
	}
	c = 1
	d = 50
	goto a
aw:
	eE = m.G1
	*(*int32)(unsafe.Add(a, uint32(eE+768036+ay+156))) = aA
	bI = aR + bE
	bJ = aS + 1
	if bJ != 61 {
		ay = ay + 4
		aR = bI
		aS = bJ
		goto av
	}
	goto az
i:
	a8 = 0
	a9 = 1
	d7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d7 {
		c = a8
		d = a9
		goto a
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d8
	if d8 == 0 {
		eb = a8
		ec = a9
		goto m
	}
	c = a8
	d = a9
	goto a
aC:
	eO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(eO+101552+aC+32)))
	bR = eP
	goto aD
d:
	d6 = 1
	c = d6
	d = d6
	goto a
f:
	c = 1
	d = Z
	goto a
aK:
	aX = 0
	b1 = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[1])))
	fk = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[31])))
	fl = m.Env.PyDict_SetItem(m, fj, fk, A)
	a = m.M
	if aX <= fl {
		goto aL
	}
	u = 50
	n = A
	v = aX
g:
	dY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dY {
		goto o
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dZ
	if dZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if v == 0 {
		Z = u
		goto f
	}
	d0 = u
	d1 = v
aM:
	o = d0
	k = d1
	p = 0
e:
	d2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d2 {
		goto p
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d3
	if d3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if p == 0 {
		Z = o
		goto f
	}
	g = o
	h = p
b:
	d4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d4 {
		Z = g
		goto f
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d5
	if d5 != 0 {
		Z = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	Z = g
	goto f
aL:
	b2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b2 {
		goto q
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b3
	if b3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fn
	e = 1
	x = Fn237(m, b+48, e)
	a = m.M
	if x == 0 {
		c = e
		d = 63
		goto a
	}
	b4 = 63
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[31])))
	B = Fn238(m, fp)
	a = m.M
	if B == 0 {
		u = b4
		n = x
		v = aX
		goto g
	}
	C = m.Env.PyNumber_Add(m, x, B)
	a = m.M
	if C == 0 {
		u = b4
		n = x
		v = B
		goto g
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b5 {
		goto r
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b6
	if b6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	b7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b7 {
		goto s
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b8
	if b8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
s:
	b9 = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[1])))
	fr = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[32])))
	fs = m.Env.PyDict_SetItem(m, fq, fr, C)
	a = m.M
	if !(0 <= fs) {
		g = 63
		h = C
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ca {
		goto t
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cb
	if cb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	aY = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[1])))
	fu = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[33])))
	fv = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[34])))
	fw = m.Env.PyDict_SetItem(m, ft, fu, fv)
	a = m.M
	if !(0 <= fw) {
		c = e
		d = 69
		goto a
	}
	aZ = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[1])))
	fy = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[35])))
	fz = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[36])))
	fA = m.Env.PyDict_SetItem(m, fx, fy, fz)
	a = m.M
	if !(0 <= fA) {
		c = e
		d = 70
		goto a
	}
	a0 = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[1])))
	fC = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[37])))
	fD = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[38])))
	fE = m.Env.PyDict_SetItem(m, fB, fC, fD)
	a = m.M
	if !(0 <= fE) {
		c = e
		d = 71
		goto a
	}
	a1 = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[1])))
	fG = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[39])))
	fH = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[40])))
	fI = m.Env.PyDict_SetItem(m, fF, fG, fH)
	a = m.M
	if !(0 <= fI) {
		c = e
		d = 72
		goto a
	}
	a2 = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[1])))
	fK = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[41])))
	fL = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[42])))
	fM = m.Env.PyDict_SetItem(m, fJ, fK, fL)
	a = m.M
	if !(0 <= fM) {
		c = e
		d = 73
		goto a
	}
	a3 = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[1])))
	fO = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[43])))
	fP = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[44])))
	fQ = m.Env.PyDict_SetItem(m, fN, fO, fP)
	a = m.M
	if !(0 <= fQ) {
		c = e
		d = 74
		goto a
	}
	a4 = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[1])))
	fS = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[45])))
	fT = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[46])))
	fU = m.Env.PyDict_SetItem(m, fR, fS, fT)
	a = m.M
	if !(0 <= fU) {
		c = e
		d = 75
		goto a
	}
	a5 = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[1])))
	fW = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[47])))
	fX = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[48])))
	fY = m.Env.PyDict_SetItem(m, fV, fW, fX)
	a = m.M
	if !(0 <= fY) {
		c = e
		d = 76
		goto a
	}
	a6 = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[1])))
	f0 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[49])))
	f1 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[50])))
	f2 = m.Env.PyDict_SetItem(m, fZ, f0, f1)
	a = m.M
	if !(0 <= f2) {
		c = e
		d = 77
		goto a
	}
	a7 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[1])))
	f4 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[51])))
	f5 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[52])))
	f6 = m.Env.PyDict_SetItem(m, f3, f4, f5)
	a = m.M
	if !(0 <= f6) {
		c = e
		d = 78
		goto a
	}
	cc = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[53])))
	f8 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[54])))
	f = Fn239(m, f7, f8)
	a = m.M
	if f == 0 {
		c = e
		d = 81
		goto a
	}
	ad = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[55])))
	ga = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[54])))
	gb = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[1])))
	gc = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[56])))
	q = Fn240(m, ad+613296, f9, ga, gb, gc)
	a = m.M
	if q == 0 {
		g = 83
		h = f
		goto b
	}
	gd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gf = m.G9
	gg = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[57])))
	if ge != gf {
		goto aN
	}
	gh = m.Env.PyDict_SetItem(m, f, cd, q)
	a = m.M
	ce = gh
aO:
	if 0 <= ce {
		goto aP
	}
	o = 83
	k = q
	p = f
	goto e
aN:
	gi = m.Env.PyObject_SetItem(m, f, cd, q)
	a = m.M
	ce = gi
	goto aO
aP:
	cf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cf {
		goto u
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cg
	if cg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	ae = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[58])))
	gk = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[54])))
	gl = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[1])))
	gm = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[59])))
	r = Fn240(m, ae+613312, gj, gk, gl, gm)
	a = m.M
	if r == 0 {
		g = 88
		h = f
		goto b
	}
	gn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gq = m.G9
	gr = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[60])))
	if gp != gq {
		goto aQ
	}
	gs = m.Env.PyDict_SetItem(m, f, ch, r)
	a = m.M
	ci = gs
aR:
	if 0 <= ci {
		goto aS
	}
	o = 88
	k = r
	p = f
	goto e
aQ:
	gt = m.Env.PyObject_SetItem(m, f, ch, r)
	a = m.M
	ci = gt
	goto aR
aS:
	cj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cj {
		goto v
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ck
	if ck != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	af = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[61])))
	gv = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[54])))
	gw = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[1])))
	gx = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[62])))
	s = Fn240(m, af+613328, gu, gv, gw, gx)
	a = m.M
	if s == 0 {
		g = 95
		h = f
		goto b
	}
	gy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	gz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gA = m.G9
	gB = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[63])))
	if gz != gA {
		goto aT
	}
	gC = m.Env.PyDict_SetItem(m, f, cl, s)
	a = m.M
	cm = gC
aU:
	if 0 <= cm {
		goto aV
	}
	o = 95
	k = s
	p = f
	goto e
aT:
	gD = m.Env.PyObject_SetItem(m, f, cl, s)
	a = m.M
	cm = gD
	goto aU
aV:
	cn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cn {
		goto w
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = co
	if co != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	ag = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[64])))
	gF = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[54])))
	gG = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[1])))
	gH = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[65])))
	t = Fn240(m, ag+613344, gE, gF, gG, gH)
	a = m.M
	if t == 0 {
		g = 103
		h = f
		goto b
	}
	gI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gK = m.G9
	gL = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[66])))
	if gJ != gK {
		goto aW
	}
	gM = m.Env.PyDict_SetItem(m, f, cp, t)
	a = m.M
	cq = gM
aX:
	if 0 <= cq {
		goto aY
	}
	o = 103
	k = t
	p = f
	goto e
aW:
	gN = m.Env.PyObject_SetItem(m, f, cp, t)
	a = m.M
	cq = gN
	goto aX
aY:
	cr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cr {
		goto x
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cs
	if cs != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	ct = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[53])))
	gP = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[4])))
	y = Fn241(m, gO, gP, f)
	a = m.M
	if y == 0 {
		g = 81
		h = f
		goto b
	}
	gQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	cu = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[1])))
	gS = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[53])))
	gT = m.Env.PyDict_SetItem(m, gR, gS, y)
	a = m.M
	if !(0 <= gT) {
		o = 81
		k = y
		p = f
		goto e
	}
	cv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cv {
		goto y
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cw
	if cw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	cx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cx {
		goto z
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cy
	if cy != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	cz = 109
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[53])))
	D = Fn238(m, gV)
	a = m.M
	if D == 0 {
		c = e
		d = cz
		goto a
	}
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[33])))
	ah = Fn238(m, gX)
	a = m.M
	if ah == 0 {
		u = 111
		n = D
		v = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	gY = m.G1
	ix = *(*int64)(unsafe.Add(a, uint32(gY)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ix
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	E = Fn242(m, D, b+48|4, -2147483645)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cA {
		goto A
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cB
	if cB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
A:
	cC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cC {
		goto B
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cD
	if cD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
B:
	if E == 0 {
		c = e
		d = cz
		goto a
	}
	cE = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[1])))
	g0 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[21])))
	g1 = m.Env.PyDict_SetItem(m, gZ, g0, E)
	a = m.M
	if !(0 <= g1) {
		g = 109
		h = E
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cF {
		goto C
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cG
	if cG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	cH = 113
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[53])))
	F = Fn238(m, g3)
	a = m.M
	if F == 0 {
		c = e
		d = cH
		goto a
	}
	g4 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[35])))
	ai = Fn238(m, g5)
	a = m.M
	if ai != 0 {
		goto aZ
	}
	ar = 115
	as = F
D:
	dW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dW {
		c = e
		d = ar
		goto a
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dX
	if dX != 0 {
		c = e
		d = ar
		goto a
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	c = e
	d = ar
	goto a
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	g6 = m.G1
	iy = *(*int64)(unsafe.Add(a, uint32(g6)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = iy
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	G = Fn242(m, F, b+48|4, -2147483645)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cI {
		goto E
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cJ
	if cJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
E:
	cK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cK {
		goto F
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cL
	if cL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
F:
	if G == 0 {
		c = e
		d = cH
		goto a
	}
	cM = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[1])))
	g8 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[22])))
	g9 = m.Env.PyDict_SetItem(m, g7, g8, G)
	a = m.M
	if !(0 <= g9) {
		g = 113
		h = G
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cN {
		goto G
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cO
	if cO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
G:
	cP = 117
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[53])))
	H = Fn238(m, hb)
	a = m.M
	if H == 0 {
		c = e
		d = cP
		goto a
	}
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[37])))
	aj = Fn238(m, hd)
	a = m.M
	if aj == 0 {
		o = 119
		k = H
		p = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	he = m.G1
	iz = *(*int64)(unsafe.Add(a, uint32(he)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = iz
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	I = Fn242(m, H, b+48|4, -2147483645)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cQ {
		goto H
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cR
	if cR != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
H:
	cS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cS {
		goto I
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cT
	if cT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
I:
	if I == 0 {
		c = e
		d = cP
		goto a
	}
	cU = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[1])))
	hg = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[23])))
	hh = m.Env.PyDict_SetItem(m, hf, hg, I)
	a = m.M
	if !(0 <= hh) {
		g = 117
		h = I
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cV {
		goto J
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cW
	if cW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
J:
	cX = 121
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[53])))
	J = Fn238(m, hj)
	a = m.M
	if J == 0 {
		c = e
		d = cX
		goto a
	}
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[39])))
	ak = Fn238(m, hl)
	a = m.M
	if ak == 0 {
		u = 123
		n = J
		v = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	hm = m.G1
	iA = *(*int64)(unsafe.Add(a, uint32(hm)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = base.I64_rotl(iA, int64(32))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	K = Fn242(m, J, b+48|4, -2147483645)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cY {
		goto K
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cZ
	if cZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
K:
	c0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c0 {
		goto L
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c1
	if c1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
L:
	if K == 0 {
		c = e
		d = cX
		goto a
	}
	c2 = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[1])))
	ho = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[24])))
	hp = m.Env.PyDict_SetItem(m, hn, ho, K)
	a = m.M
	if !(0 <= hp) {
		g = 121
		h = K
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c3 {
		goto M
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c4
	if c4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
M:
	c5 = 125
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[53])))
	L = Fn238(m, hr)
	a = m.M
	if L == 0 {
		c = e
		d = c5
		goto a
	}
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[41])))
	al = Fn238(m, ht)
	a = m.M
	if al == 0 {
		ar = 127
		as = L
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	hu = m.G1
	iB = *(*int64)(unsafe.Add(a, uint32(hu)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = iB
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	N = Fn242(m, L, b+48|4, -2147483645)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c6 {
		goto N
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c7
	if c7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
N:
	c8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c8 {
		goto O
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c9
	if c9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
O:
	if N == 0 {
		c = e
		d = c5
		goto a
	}
	da = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[1])))
	hw = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[25])))
	hx = m.Env.PyDict_SetItem(m, hv, hw, N)
	a = m.M
	if !(0 <= hx) {
		g = 125
		h = N
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < db {
		goto P
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dc
	if dc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
P:
	dd = 129
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[53])))
	O = Fn238(m, hz)
	a = m.M
	if O == 0 {
		c = e
		d = dd
		goto a
	}
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[43])))
	am = Fn238(m, hB)
	a = m.M
	if am == 0 {
		o = 131
		k = O
		p = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	de = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hD
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	P = Fn242(m, O, b+48|4, -2147483645)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < df {
		goto Q
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dg
	if dg != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Q:
	dh = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dh {
		goto R
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = di
	if di != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
R:
	if P == 0 {
		c = e
		d = dd
		goto a
	}
	dj = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[1])))
	hF = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[26])))
	hG = m.Env.PyDict_SetItem(m, hE, hF, P)
	a = m.M
	if !(0 <= hG) {
		g = 129
		h = P
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dk {
		goto S
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dl
	if dl != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
S:
	dm = 133
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[53])))
	Q = Fn238(m, hI)
	a = m.M
	if Q == 0 {
		c = e
		d = dm
		goto a
	}
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[45])))
	an = Fn238(m, hK)
	a = m.M
	if an == 0 {
		u = 135
		n = Q
		v = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	dn = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hM
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	R = Fn242(m, Q, b+48|4, -2147483645)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < do {
		goto T
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dp
	if dp != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
T:
	dq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dq {
		goto U
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dr
	if dr != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
U:
	if R == 0 {
		c = e
		d = dm
		goto a
	}
	ds = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[1])))
	hO = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[27])))
	hP = m.Env.PyDict_SetItem(m, hN, hO, R)
	a = m.M
	if !(0 <= hP) {
		g = 133
		h = R
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dt {
		goto V
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = du
	if du != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
V:
	dv = 137
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[53])))
	S = Fn238(m, hR)
	a = m.M
	if S == 0 {
		c = e
		d = dv
		goto a
	}
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[47])))
	ao = Fn238(m, hT)
	a = m.M
	if ao == 0 {
		ar = 139
		as = S
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	hU = m.G1
	iC = *(*int64)(unsafe.Add(a, uint32(hU)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = iC
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	T = Fn242(m, S, b+48|4, -2147483645)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dw {
		goto W
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dx
	if dx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
W:
	dy = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dy {
		goto X
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dz
	if dz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
X:
	if T == 0 {
		c = e
		d = dv
		goto a
	}
	dA = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[1])))
	hW = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[28])))
	hX = m.Env.PyDict_SetItem(m, hV, hW, T)
	a = m.M
	if !(0 <= hX) {
		g = 137
		h = T
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dB {
		goto Y
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dC
	if dC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Y:
	dD = 141
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[53])))
	U = Fn238(m, hZ)
	a = m.M
	if U == 0 {
		c = e
		d = dD
		goto a
	}
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[49])))
	ap = Fn238(m, h1)
	a = m.M
	if ap == 0 {
		d0 = 143
		d1 = U
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	h2 = m.G1
	iD = *(*int64)(unsafe.Add(a, uint32(h2)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = iD
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	V = Fn242(m, U, b+48|4, -2147483645)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dE {
		goto Z
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dF
	if dF != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
Z:
	dG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dG {
		goto aa
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dH
	if dH != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aa:
	if V == 0 {
		c = e
		d = dD
		goto a
	}
	dI = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[1])))
	h4 = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[29])))
	h5 = m.Env.PyDict_SetItem(m, h3, h4, V)
	a = m.M
	if !(0 <= h5) {
		g = 141
		h = V
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dJ {
		goto ab
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dK
	if dK != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ab:
	dL = 145
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[53])))
	W = Fn238(m, h7)
	a = m.M
	if W == 0 {
		c = e
		d = dL
		goto a
	}
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[51])))
	aq = Fn238(m, h9)
	a = m.M
	if aq == 0 {
		u = 147
		n = W
		v = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ia = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ia
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ic
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq
	X = Fn242(m, W, b+48|4, -2147483645)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dM {
		goto ac
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dN
	if dN != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ac:
	dO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dO {
		goto ad
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dP
	if dP != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ad:
	if X == 0 {
		c = e
		d = dL
		goto a
	}
	dQ = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[1])))
	ie = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[30])))
	ig = m.Env.PyDict_SetItem(m, id, ie, X)
	a = m.M
	if !(0 <= ig) {
		g = 145
		h = X
		goto b
	}
	dR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dR {
		goto ae
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dS
	if dS != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ae:
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		goto d
	}
	dT = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[1])))
	ii = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[76])))
	ij = m.Env.PyDict_SetItem(m, ih, ii, Y)
	a = m.M
	if !(0 <= ij) {
		g = 1
		h = Y
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dU {
		goto c
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dV
	if dV != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto c
aj:
	ir = m.Env.PyErr_Occurred(m)
	a = m.M
	if ir != 0 {
		goto c
	}
	is = m.G1
	it = m.G3
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	m.Env.PyErr_SetString(m, iu, is+89756)
	a = m.M
	goto c
al:
	eh = 0
	goto am
}
func Fn757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gC, b, cB, gD, bU, bV, cC, bW, cD, bX, gE, gF, cE, gG, cF, gH int32
	var cG, bY, gI, bt, gJ, gK, gL, bu, cH, cI, bv, cJ, bZ, b0, cK, gM int32
	var cL, gN, cM, al, j, cN, gO, cO, gP, b1, gQ, a2, cP, ay, gR, cQ int32
	var cR, cS, gS, gT, gU, bw, cT, cU, cV, cW, gV, gW, gX, gY, gZ, cX int32
	var T, g0, g1, b2, b3, cY, cZ, c0, c1, az, c2, a3, c3, c4, bx, c5 int32
	var c6, c7, c8, g2, g3, c9, g4, da, g5, c, b4, db, dc, g6, am, dd int32
	var g7, g8, e, de, df, dg, dh, g9, ha, hb, hc, di, dj, an, dk, dl int32
	var hd, he, hf, hg, dm, dn, do, dp, hh, b5, hi, a4, dq, dr, ds, hj int32
	var hk, hl, dt, du, dv, a5, hm, hn, O, dw, dx, ho, dy, dz, hp, hq int32
	var hr, dA, hs, dB, ht, a6, dC, dD, dE, hu, b6, hv, a7, dF, dG, dH int32
	var hw, hx, hy, b7, dI, hz, hA, aA, dJ, dK, dL, dM, dN, hB, hC, dO int32
	var hD, dP, hE, dQ, hF, hG, ao, dR, hH, hI, dS, dT, dU, dV, hJ, hK int32
	var a8, aB, dW, hL, hM, dX, dY, dZ, d0, d1, d2, d3, hN, hO, W, hP int32
	var hQ, b8, b9, d4, d5, d6, d7, a9, d8, ca, d9, f, ea, eb, cb, hR int32
	var ec, hS, ed, hT, hU, g, ba, hV, ee, hW, ef, hX, hY, h, X, hZ int32
	var eg, h0, eh, h1, h2, i, by, ei, cc, h3, h4, aC, ej, ek, el, em int32
	var aD, en, eo, ep, h5, h6, cd, bz, eq, er, ce, h7, h8, es, et, eu int32
	var k, cf, Y, h9, ia, bb, bc, ev, ew, cg, ch, ex, ey, ap, bd, bA int32
	var bB, d, ez, eA, aE, ib, ic, id, eB, ie, ig, U, ih, ii, eC, eD int32
	var aF, eE, ij, ci, bC, cj, eF, Z, eG, eH, eI, aG, aH, eJ, eK, ik int32
	var il, aI, eL, eM, im, in, io, aJ, eN, eO, ip, iq, aK, eP, eQ, R int32
	var eR, eS, ir, is, it, iu, eT, be, iv, eU, eV, eW, iw, ix, ck, eX int32
	var eY, iy, iz, eZ, iA, iB, x, cl, bf, iC, iD, P, e0, iE, iF, e1 int32
	var e2, e3, e4, iG, bD, cm, e5, S, iH, iI, iJ, e6, iK, iL, V, iM int32
	var iN, e7, e8, bE, bF, bG, bH, bI, cn, bJ, bK, bL, co, e9, aL, fa int32
	var iO, bM, cp, cq, fb, aa, bg, iP, iQ, cr, cs, fc, fd, fe, ff, ct int32
	var fg, bh, fh, y, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, cu int32
	var iR, iS, w, ft, fu, fv, fw, fx, iT, iU, bi, cv, iV, iW, aM, fy int32
	var fz, fA, fB, fC, iX, iY, aN, fD, fE, fF, fG, fH, fI, iZ, fJ, i0 int32
	var fK, i1, i2, fL, fM, ab, ac, ad, ae, af, ag, ah, ai, cw, fN, fO int32
	var bN, bO, aO, fP, z, A, aP, l, n, o, p, q, r, s, t, u int32
	var v, fQ, bP, bQ, aQ, cx, cy, cz, aj, B, C, D, E, F, G, H int32
	var Q, I, J, K, L, N, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0 int32
	var f1, f2, f3, f4, f5, f6, f7, f8, aq, ar, aR, as, at, au, av, aw int32
	var ax, f9, bj, aS, ak, aT, aU, aV, aW, aX, aY, aZ, a0, a1, ga, gb int32
	var gc, gd, bk, bl, bm, bn, bo, bp, bq, ge, gf, gg, gh, gi, gj, gk int32
	var gl, gm, gn, gp, gq, gr, gs, cA, gt, gu, gv, br, bR, gw, gx, bS int32
	var gy, gz, bT, gA, gB, bs int32
	var i3 int64
	var i4 float64
	_, _, _ = gL, gR, gU
	gC = m.G0
	b = gC - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	cB = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gD
	i3 = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i3
	if l3 == 0 {
		goto J
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bU < 0 {
		goto q
	}
	if bU == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto aT
	default:
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ay + 42451
	gR = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aV
	}
	cQ = ay + 5792
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cQ
	if l2 < 1 {
		goto aX
	}
	cR = 2
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cR
	if l2 < 1 {
		goto aZ
	}
	cS = ay + 24710
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cS
	gS = m.G10
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, ay+98279, b)
	a = m.M
g:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bw == 0 {
		goto r
	}
	cT = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cT {
		goto r
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = cU
	if cU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
r:
	cV = m.G1
	Fn393(m, cV+42432, 3257, cV+1936)
	a = m.M
	bs = 0
h:
	m.G0 = b + 80
	return bs
M:
	gw = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gw {
		goto N
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = gx
	if gx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
N:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bS == 0 {
		goto s
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gy {
		goto s
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = gz
	if gz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
s:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bT == 0 {
		bs = br
		goto h
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gA {
		bs = br
		goto h
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = gB
	if gB != 0 {
		bs = br
		goto h
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	bs = br
	goto h
O:
	gv = m.G1
	Fn393(m, gv+42432, gt, gv+1936)
	a = m.M
	br = 0
	bR = gu
	goto M
t:
	gt = 3261
	gu = cA
	goto O
i:
	b4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b4 {
		dc = b4
		goto a1
	}
	db = b4 + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = db
	dc = db
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	g6 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[79])))
	if am == 0 {
		goto a2
	}
	dd = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dd {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dd + 1
a3:
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[80])))
	e = m.Env.PyObject_VectorcallMethod(m, g8, b+64, int32(-2147483647), am)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < de {
		goto P
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = df
	if df != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	dg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dg {
		goto Q
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dh
	if dh != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Q:
	if e != 0 {
		goto a4
	}
	gt = 3264
	gu = c
	goto O
u:
	g0 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	g1 = m.G43
	if g0 == g1 {
		goto a5
	}
	az = 0
	c2 = b + 68
	a3 = T
	c3 = -2147483648
a6:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	bx = Fn404(m, a3, c2, c3)
	a = m.M
	if az == c4 {
		goto v
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c5 {
		goto v
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = c6
	if c6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
v:
	c7 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < c7 {
		goto R
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = c8
	if c8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
R:
	g2 = m.G5
	if bx == 0 {
		cA = g2
		goto t
	}
	g3 = m.G5
	c9 = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < c9 {
		c = bx
		goto i
	}
	g4 = m.G5
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = da
	if da != 0 {
		c = bx
		goto i
	}
	g5 = m.G5
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
	c = bx
	goto i
a7:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto a8
	}
	gV = m.G11
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.G5
	gY = m.Env.PyErr_GivenExceptionMatches(m, cW, gW)
	a = m.M
	if gY == 0 {
		cA = gX
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	gZ = m.G5
	cX = Fn415(m, b1)
	a = m.M
	if cX == 0 {
		cA = gZ
		goto t
	}
	T = cX
	goto u
j:
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cN {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cN + 1
a9:
	gO = m.G5
	if al != gO {
		c = al
		goto i
	}
	cO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[81])))
	b1 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[82])))
	gQ = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, gP, b1, gQ)
	a = m.M
	if a2 == 0 {
		goto a7
	}
	cP = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cP {
		T = a2
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cP + 1
	T = a2
	goto u
J:
	switch l2 + -1 {
	case 0:
		bZ = 0
		goto S
	case 1:
		goto ba
	default:
		goto aU
	}
q:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bu == 0 {
		goto g
	}
	cH = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cH {
		goto g
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = cI
	if cI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	goto g
K:
	bX = 0
	gE = m.G1
	gF = Fn529(m, l3, l1+l2<<2, b+64, bX, b+56, l2, bU, gE+42451, bX)
	a = m.M
	if gF < bX {
		goto q
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cE != 0 {
		bY = cE
		goto bb
	}
	gG = m.G5
	cF = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < cF {
		goto bc
	}
	gH = m.G5
	*(*int32)(unsafe.Add(a, uint32(gH))) = cF + 1
bc:
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cG
	bY = cG
bb:
	if l2 != 0 {
		al = bY
		goto j
	}
	gI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if gI != 0 {
		al = bY
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bt + 42451
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bt + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bt + 98896
	gJ = m.G10
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = m.Env.PyErr_Format(m, gK, bt+98279, b+32)
	a = m.M
	goto q
L:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)))
	cD = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < cD {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = cD + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bW
	goto K
aT:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < cC {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = cC + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bV
	goto L
S:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cK = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < cK {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = cK + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b0
	if bZ != 0 {
		al = bZ
		goto j
	}
	gM = m.G5
	cL = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < cL {
		goto bg
	}
	gN = m.G5
	*(*int32)(unsafe.Add(a, uint32(gN))) = cL + 1
bg:
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cM
	al = cM
	goto j
ba:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cJ {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cJ + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bv
	bZ = bv
	goto S
aV:
	cQ = ay + 6863
	goto aW
aX:
	cR = 1
	goto aY
aZ:
	cS = ay + 98896
	goto a0
a5:
	b2 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < cY {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = cY + 1
bi:
	cZ = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < cZ {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = cZ + 1
bj:
	c0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c0 {
		goto T
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c1
	if c1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
T:
	az = b3
	c2 = b + 64
	a3 = b2
	c3 = 1
	goto a6
U:
	if bl == 0 {
		goto w
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ge {
		goto w
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gf
	if gf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
w:
	if bo == 0 {
		goto x
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gg {
		goto x
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gh
	if gh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
x:
	if bp == 0 {
		goto y
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gi {
		goto y
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gj
	if gj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
y:
	if bq == 0 {
		goto z
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gk {
		goto z
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gl
	if gl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
z:
	if bn == 0 {
		goto A
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gm {
		goto A
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gn
	if gn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
A:
	if bm == 0 {
		goto B
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gp {
		goto B
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gq
	if gq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
B:
	if bk == 0 {
		goto C
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gr {
		goto C
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gs
	if gs != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
C:
	br = gc
	bR = gd
	goto M
d:
	ga = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ga {
		goto V
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gb
	if gb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
V:
	gc = aY
	gd = aT
	bk = aU
	bl = aV
	bm = aW
	bn = aX
	bo = aZ
	bp = a0
	bq = a1
	goto U
W:
	aS = 0
	ak = e
	aT = c
	aU = aS
	aV = 0
	aW = aS
	aX = aS
	aY = e
	aZ = aS
	a0 = aS
	a1 = aS
	goto d
e:
	f9 = m.G1
	Fn393(m, f9+42432, aR, f9+1936)
	a = m.M
	bj = 0
	if aq == bj {
		gc = bj
		gd = ar
		bk = bj
		bl = as
		bm = at
		bn = au
		bo = av
		bp = aw
		bq = ax
		goto U
	}
	ak = aq
	aT = ar
	aU = bj
	aV = as
	aW = at
	aX = au
	aY = bj
	aZ = av
	a0 = aw
	a1 = ax
	goto d
X:
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
	aq = fZ
	ar = f0
	aR = f1
	as = f2
	at = f3
	au = f4
	av = f5
	aw = f6
	ax = f7
	goto e
c:
	fR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fR {
		goto Y
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fS
	if fS != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Y:
	if B == 0 {
		goto D
	}
	fT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fT {
		goto D
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fU
	if fU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	if I == 0 {
		goto E
	}
	fV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fV {
		goto E
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fW
	if fW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	if N == 0 {
		aq = C
		ar = D
		aR = E
		as = F
		at = G
		au = H
		av = J
		aw = K
		ax = L
		goto e
	}
	fX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fX {
		aq = C
		ar = D
		aR = E
		as = F
		at = G
		au = H
		av = J
		aw = K
		ax = L
		goto e
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fY
	if fY != 0 {
		aq = C
		ar = D
		aR = E
		as = F
		at = G
		au = H
		av = J
		aw = K
		ax = L
		goto e
	}
	fZ = C
	f0 = D
	f1 = E
	f2 = F
	f3 = G
	f4 = H
	f5 = J
	f6 = K
	f7 = L
	f8 = N
	goto X
F:
	aj = 0
	B = aj
	C = e
	D = c
	E = cx
	F = aj
	G = aj
	H = aj
	Q = cy
	I = aj
	J = aj
	K = aj
	L = aj
	N = cz
	goto c
k:
	aQ = 0
	ak = e
	aT = c
	aU = aQ
	aV = bP
	aW = aQ
	aX = aQ
	aY = bQ
	aZ = aQ
	a0 = aQ
	a1 = aQ
	goto d
a:
	fQ = m.G1
	Fn393(m, fQ+42432, s, fQ+1936)
	a = m.M
	ak = l
	aT = n
	aU = o
	aV = p
	aW = q
	aX = r
	aY = 0
	aZ = t
	a0 = u
	a1 = v
	goto d
b:
	aP = 0
	l = e
	n = c
	o = z
	p = aP
	q = aP
	r = aP
	s = A
	t = aP
	u = aP
	v = aP
	goto a
Z:
	z = fP
	A = 3274
	goto b
l:
	aO = 0
	ak = e
	aT = c
	aU = bN
	aV = aO
	aW = aO
	aX = aO
	aY = bO
	aZ = aO
	a0 = aO
	a1 = aO
	goto d
f:
	cw = 0
	fN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fN {
		l = e
		n = c
		o = cw
		p = ab
		q = ac
		r = ad
		s = ae
		t = af
		u = ag
		v = ah
		goto a
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fO
	if fO != 0 {
		l = e
		n = c
		o = cw
		p = ab
		q = ac
		r = ad
		s = ae
		t = af
		u = ag
		v = ah
		goto a
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	l = e
	n = c
	o = cw
	p = ab
	q = ac
	r = ad
	s = ae
	t = af
	u = ag
	v = ah
	goto a
m:
	bg = m.Env.PyNumber_Negative(m, k)
	a = m.M
	if bg == 0 {
		B = cl
		C = e
		D = c
		E = bf
		F = f
		G = d
		H = k
		Q = x
		I = S
		J = g
		K = h
		L = i
		N = aa
		goto c
	}
	iP = *(*int32)(unsafe.Add(a, uint32(x)+4))
	iQ = m.G43
	if iP == iQ {
		goto bk
	}
	ct = 0
	fg = -2147483645
	bh = x
	fh = eu
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	y = Fn404(m, bh, fh, fg)
	a = m.M
	Fn373(m, ct)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fi {
		goto aa
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fj
	if fj != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aa:
	fk = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fk {
		goto ab
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fl
	if fl != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ab:
	fm = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fm {
		goto ac
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fn
	if fn != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ac:
	fo = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fo {
		goto ad
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fp
	if fp != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ad:
	if y != 0 {
		goto bm
	}
	l = e
	n = c
	o = 0
	p = f
	q = d
	r = k
	s = 3299
	t = g
	u = h
	v = i
	goto a
ae:
	if 1073741823 < cq {
		aa = bM
		goto m
	}
	fb = cq + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = fb
	if fb != 0 {
		aa = bM
		goto m
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	aa = bM
	goto m
G:
	fa = m.Env.PyObject_Str(m, aL)
	a = m.M
	if fa != 0 {
		goto bn
	}
	B = aL
	C = e
	D = c
	E = bf
	F = f
	G = d
	H = k
	Q = x
	I = S
	J = g
	K = h
	L = i
	N = 0
	goto c
af:
	if 1073741823 < cn {
		aq = bE
		ar = c
		aR = bF
		as = bG
		at = bH
		au = bI
		av = bJ
		aw = bK
		ax = bL
		goto e
	}
	e9 = cn + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = e9
	if e9 != 0 {
		aq = bE
		ar = c
		aR = bF
		as = bG
		at = bH
		au = bI
		av = bJ
		aw = bK
		ax = bL
		goto e
	}
	fZ = bE
	f0 = c
	f1 = bF
	f2 = bG
	f3 = bH
	f4 = bI
	f5 = bJ
	f6 = bK
	f7 = bL
	f8 = co
	goto X
ag:
	if dk == 0 {
		goto bo
	}
	dl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dl {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dl + 1
	goto W
a2:
	an = 0
	bE = an
	bF = 3264
	bG = an
	bH = an
	bI = an
	cn = dc
	bJ = an
	bK = an
	bL = an
	co = j
	goto af
a4:
	g9 = m.G31
	if e == g9 {
		goto ah
	}
	ha = m.G30
	if e == ha {
		goto ah
	}
	hb = m.G5
	if e != hb {
		goto bp
	}
ah:
	hc = m.G31
	dk = base.B2i32(e == hc)
	goto ag
bp:
	di = 0
	dj = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if di <= dj {
		dk = dj
		goto ag
	}
	z = di
	A = 3265
	goto b
bo:
	hd = m.G31
	if j == hd {
		goto ai
	}
	he = m.G30
	if j == he {
		goto ai
	}
	hf = m.G5
	if j != hf {
		goto bq
	}
ai:
	hg = m.G31
	do = base.B2i32(j == hg)
br:
	if do != 0 {
		goto bs
	}
	dp = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[81])))
	b5 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[83])))
	hi = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, hh, b5, hi)
	a = m.M
	if a4 == 0 {
		goto bt
	}
	dq = 0
	dr = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dr {
		bP = dq
		bQ = a4
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dr + 1
	bP = dq
	bQ = a4
	goto k
bq:
	dm = 0
	dn = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if dm <= dn {
		do = dn
		goto br
	}
	z = dm
	A = 3269
	goto b
bs:
	dv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dv {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dv + 1
bu:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	O = m.Env.PyObject_VectorcallMethod(m, hn, b+64, int32(-2147483647), a5)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dw {
		goto aj
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dx
	if dx != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aj:
	if O != 0 {
		goto bv
	}
	z = a5
	A = 3273
	goto b
bt:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto ak
	}
	hj = m.G11
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = m.Env.PyErr_GivenExceptionMatches(m, ds, hk)
	a = m.M
	if hl != 0 {
		goto bw
	}
	z = 0
	A = 3270
	goto b
ak:
	dt = 0
	du = Fn415(m, b5)
	a = m.M
	if du != 0 {
		bN = dt
		bO = du
		goto l
	}
	z = dt
	A = 3270
	goto b
bw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
bv:
	ho = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[85])))
	if O != dy {
		goto bx
	}
	a6 = 1
n:
	dC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dC {
		goto al
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dD
	if dD != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
al:
	if a6 == 0 {
		goto by
	}
	dE = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[81])))
	b6 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[86])))
	hv = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, hu, b6, hv)
	a = m.M
	if a7 == 0 {
		goto bz
	}
	dF = 0
	dG = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dG {
		bP = dF
		bQ = a7
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = dG + 1
	bP = dF
	bQ = a7
	goto k
bx:
	dz = *(*int32)(unsafe.Add(a, uint32(O)+4))
	hp = m.G36
	if dz != hp {
		goto bA
	}
	hq = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if hq&-6 != 8 {
		a6 = 0
		goto n
	}
	ht = *(*int32)(unsafe.Add(a, uint32(O)+12))
	a6 = base.B2i32(ht == 1)
	goto n
bA:
	hr = m.G35
	if dz == hr {
		i4 = *(*float64)(unsafe.Add(a, uint32(O)+8))
		a6 = base.F64_eq(i4, float64(1))
		goto n
	}
	dA = 0
	hs = m.Env.PyObject_RichCompare(m, O, dy, int32(2))
	a = m.M
	dB = Fn428(m, hs)
	a = m.M
	if dA <= dB {
		a6 = dB
		goto n
	}
	cx = 3273
	cy = O
	cz = dA
	goto F
by:
	hz = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[87])))
	aA = Fn387(m, hA)
	a = m.M
	if aA != 0 {
		goto bB
	}
	z = a5
	A = 3277
	goto b
bz:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto bC
	}
	hw = m.G11
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_GivenExceptionMatches(m, dH, hx)
	a = m.M
	if hy == 0 {
		fP = a5
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bC:
	b7 = 0
	dI = Fn415(m, b6)
	a = m.M
	if dI == b7 {
		fP = b7
		goto Z
	}
	bN = b7
	bO = dI
	goto l
bB:
	dJ = 0
	dK = Fn397(m, j, aA)
	a = m.M
	if !(dJ <= dK) {
		cx = 3277
		cy = aA
		cz = dJ
		goto F
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dL {
		goto am
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dM
	if dM != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
am:
	if dK == 0 {
		goto bD
	}
	dN = 0
	hB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[88])))
	dO = Fn387(m, hC)
	a = m.M
	if dO != 0 {
		bN = dN
		bO = dO
		goto l
	}
	z = dN
	A = 3278
	goto b
bD:
	hD = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[89])))
	hE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(hE)+72))
	if dQ == 0 {
		goto bE
	}
	hF = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, j, dP)
	a = m.M
	ao = hF
bF:
	if ao != 0 {
		goto bG
	}
	z = 0
	A = 3281
	goto b
bE:
	hG = m.Env.PyObject_GetAttr(m, j, dP)
	a = m.M
	ao = hG
	goto bF
bG:
	dR = 0
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[85])))
	dS = Fn551(m, ao, hI, 1)
	a = m.M
	if !(dR <= dS) {
		cx = 3281
		cy = ao
		cz = dR
		goto F
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dT {
		goto an
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dU
	if dU != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
an:
	if dS == 0 {
		goto bH
	}
	dV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dV {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dV + 1
bI:
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[90])))
	a8 = Fn387(m, hK)
	a = m.M
	if a8 != 0 {
		goto bJ
	}
	aB = 0
	ab = aB
	ac = aB
	ad = aB
	ae = 3282
	af = aB
	ag = aB
	ah = aB
	ai = c
	goto f
bH:
	d3 = 3286
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[91])))
	W = Fn387(m, hO)
	a = m.M
	if W != 0 {
		goto bK
	}
	z = 0
	A = d3
	goto b
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	dW = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	dX = m.Env.PyObject_VectorcallMethod(m, hM, b+64, int32(-2147483645), int32(0))
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dY {
		goto ao
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dZ
	if dZ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	d0 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < d0 {
		goto ap
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = d1
	if d1 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
ap:
	d2 = 0
	if dX != 0 {
		bN = d2
		bO = dX
		goto l
	}
	z = d2
	A = 3282
	goto b
bK:
	hP = *(*int32)(unsafe.Add(a, uint32(W)+4))
	hQ = m.G43
	if hP == hQ {
		goto bL
	}
	a9 = W
	d8 = b + 68
	ca = 0
	d9 = -2147483647
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ca
	f = Fn404(m, a9, d8, d9)
	a = m.M
	Fn373(m, ca)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ea {
		goto aq
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eb
	if eb != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aq:
	cb = 0
	if f == cb {
		z = cb
		A = d3
		goto b
	}
	hR = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[94])))
	hS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(hS)+72))
	if ed == 0 {
		goto bN
	}
	hT = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, f, ec)
	a = m.M
	g = hT
bO:
	if g != 0 {
		goto bP
	}
	ba = 0
	l = e
	n = c
	o = cb
	p = f
	q = ba
	r = ba
	s = 3287
	t = ba
	u = ba
	v = ba
	goto a
bL:
	b8 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < d4 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = d4 + 1
bQ:
	d5 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < d5 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = d5 + 1
bR:
	d6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d6 {
		goto ar
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d7
	if d7 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ar:
	a9 = b8
	d8 = b + 64
	ca = b9
	d9 = 2
	goto bM
bN:
	hU = m.Env.PyObject_GetAttr(m, f, ec)
	a = m.M
	g = hU
	goto bO
bP:
	hV = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[95])))
	hW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(hW)+72))
	if ef == 0 {
		goto bS
	}
	hX = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, f, ee)
	a = m.M
	h = hX
bT:
	if h != 0 {
		goto bU
	}
	X = 0
	B = X
	C = e
	D = c
	E = 3287
	F = f
	G = X
	H = X
	Q = g
	I = X
	J = X
	K = X
	L = X
	N = X
	goto c
bS:
	hY = m.Env.PyObject_GetAttr(m, f, ee)
	a = m.M
	h = hY
	goto bT
bU:
	hZ = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[96])))
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(h0)+72))
	if eh == 0 {
		goto bV
	}
	h1 = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, c, eg)
	a = m.M
	i = h1
bW:
	if i != 0 {
		goto bX
	}
	by = 0
	l = e
	n = c
	o = by
	p = f
	q = by
	r = by
	s = 3288
	t = g
	u = h
	v = by
	goto a
bV:
	h2 = m.Env.PyObject_GetAttr(m, c, eg)
	a = m.M
	i = h2
	goto bW
bX:
	ei = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ei {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ei + 1
bY:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cc
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	aC = m.Env.PyObject_VectorcallMethod(m, h4, b+64, int32(-2147483647), cc)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ej {
		goto as
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ek
	if ek != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
as:
	if aC == 0 {
		el = 0
		l = e
		n = c
		o = cc
		p = f
		q = el
		r = el
		s = 3292
		t = g
		u = h
		v = i
		goto a
	}
	em = 0
	aD = Fn399(m, i, aC, em)
	a = m.M
	if aD == 0 {
		ab = f
		ac = 0
		ad = em
		ae = 3292
		af = g
		ag = h
		ah = i
		ai = aC
		goto f
	}
	en = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < en {
		goto at
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eo
	if eo != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
at:
	ep = 0
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[98])))
	cd = Fn552(m, aD, h6, 2, ep)
	a = m.M
	if cd == 0 {
		bz = 0
		B = bz
		C = e
		D = c
		E = 3292
		F = f
		G = bz
		H = bz
		Q = aD
		I = bz
		J = g
		K = h
		L = i
		N = ep
		goto c
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eq {
		goto au
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = er
	if er != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
au:
	ce = 3294
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[99])))
	es = Fn387(m, h8)
	a = m.M
	if es == 0 {
		et = 0
		l = e
		n = c
		o = et
		p = f
		q = et
		r = cd
		s = ce
		t = g
		u = h
		v = i
		goto a
	}
	eu = b + 64 | 4
	k = cd
	cf = 0
	Y = es
bZ:
	h9 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ia = m.G43
	if h9 == ia {
		goto b0
	}
	ap = Y
	bd = 0
	bA = -2147483645
	bB = eu
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bd
	d = Fn404(m, ap, bB, bA)
	a = m.M
	Fn373(m, bd)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ez {
		goto av
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eA
	if eA != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
av:
	aE = 0
	if d != 0 {
		goto b1
	}
	l = e
	n = c
	o = aE
	p = f
	q = cf
	r = k
	s = ce
	t = g
	u = h
	v = i
	goto a
b2:
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[100])))
	x = Fn387(m, iB)
	a = m.M
	if x != 0 {
		goto b3
	}
	l = e
	n = c
	o = aE
	p = f
	q = d
	r = k
	s = 3299
	t = g
	u = h
	v = i
	goto a
b4:
	l = e
	n = c
	o = aE
	p = f
	q = d
	r = ck
	s = ce
	t = g
	u = h
	v = i
	goto a
b0:
	bb = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ev {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ev + 1
b5:
	ew = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ew {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = ew + 1
b6:
	cg = 4
	ch = b + 64
	ex = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ex {
		ap = bb
		bd = bc
		bA = cg
		bB = ch
		goto H
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ey
	if ey != 0 {
		ap = bb
		bd = bc
		bA = cg
		bB = ch
		goto H
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	ap = bb
	bd = bc
	bA = cg
	bB = ch
	goto H
b1:
	Fn373(m, cf)
	a = m.M
	ib = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ic = m.G36
	if ib != ic {
		goto b7
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if id&2 != 0 {
		goto b8
	}
	eB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eB {
		aF = d
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eB + 1
	aF = d
aw:
	eE = m.Env.PyObject_Str(m, aF)
	a = m.M
	if eE != 0 {
		goto b9
	}
	ab = f
	ac = d
	ad = k
	ae = 3296
	af = g
	ag = h
	ah = i
	ai = aF
	goto f
o:
	eG = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if eG == -1 {
		be = Z
		goto p
	}
	eH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eH {
		goto ax
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eI
	if eI != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ax:
	aG = m.Env.PyLong_FromSsize_t(m, eG)
	a = m.M
	if aG != 0 {
		goto ca
	}
	l = e
	n = c
	o = aE
	p = f
	q = d
	r = k
	s = 3296
	t = g
	u = h
	v = i
	goto a
ay:
	if 1073741823 < ci {
		Z = bC
		goto o
	}
	eF = ci + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = eF
	if eF != 0 {
		Z = bC
		goto o
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	Z = bC
	goto o
az:
	if U != 0 {
		goto cb
	}
	l = e
	n = c
	o = aE
	p = f
	q = d
	r = k
	s = 3296
	t = g
	u = h
	v = i
	goto a
b7:
	ig = m.Env.PyNumber_Absolute(m, d)
	a = m.M
	U = ig
	goto az
b8:
	ie = Fn601(m, d)
	a = m.M
	U = ie
	goto az
cb:
	ih = *(*int32)(unsafe.Add(a, uint32(U)+4))
	ii = m.G17
	if ih != ii {
		aF = U
		goto aw
	}
	eC = *(*int32)(unsafe.Add(a, uint32(U)))
	if !(eC <= 1073741823) {
		Z = U
		goto o
	}
	eD = eC + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = eD
	ci = eD
	bC = U
	cj = U
	goto ay
b9:
	ij = *(*int32)(unsafe.Add(a, uint32(aF)))
	ci = ij
	bC = eE
	cj = aF
	goto ay
aA:
	eV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eV {
		goto aB
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eW
	if eW != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aB:
	if eU != 0 {
		goto b2
	}
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[101])))
	ck = Fn552(m, k, ix, 3, 1)
	a = m.M
	if ck != 0 {
		goto cc
	}
	l = e
	n = c
	o = aE
	p = f
	q = d
	r = k
	s = 3298
	t = g
	u = h
	v = i
	goto a
p:
	iv = *(*int32)(unsafe.Add(a, uint32(be)))
	bE = e
	bF = 3296
	bG = f
	bH = d
	bI = k
	cn = iv
	bJ = g
	bK = h
	bL = i
	co = be
	goto af
ca:
	aH = Fn681(m, aG, i)
	a = m.M
	if aH == 0 {
		be = aG
		goto p
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eJ {
		goto aC
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eK
	if eK != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aC:
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[85])))
	aI = Fn398(m, aH, il, 1, 0)
	a = m.M
	if aI == 0 {
		ab = f
		ac = d
		ad = k
		ae = 3296
		af = g
		ag = h
		ah = i
		ai = aH
		goto f
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eL {
		goto aD
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eM
	if eM != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aD:
	im = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[102])))
	io = m.G5
	aJ = m.Env.PyNumber_Power(m, in, aI, io)
	a = m.M
	if aJ == 0 {
		be = aI
		goto p
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eN {
		goto aE
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eO
	if eO != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aE:
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[103])))
	aK = Fn573(m, iq, aJ, 5)
	a = m.M
	if aK == 0 {
		ab = f
		ac = d
		ad = k
		ae = 3296
		af = g
		ag = h
		ah = i
		ai = aJ
		goto f
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eP {
		goto aF
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eQ
	if eQ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aF:
	R = m.Env.PyNumber_Remainder(m, d, aK)
	a = m.M
	if R == 0 {
		be = aK
		goto p
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eR {
		goto aG
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eS
	if eS != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aG:
	ir = m.G31
	if R == ir {
		goto aH
	}
	is = m.G30
	if R == is {
		goto aH
	}
	it = m.G5
	if R != it {
		goto cd
	}
aH:
	iu = m.G31
	eU = base.B2i32(R == iu)
	goto aA
cd:
	eT = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if 0 <= eT {
		eU = eT
		goto aA
	}
	ab = f
	ac = d
	ad = k
	ae = 3296
	af = g
	ag = h
	ah = i
	ai = R
	goto f
cc:
	eX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eX {
		goto aI
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eY
	if eY != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aI:
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[99])))
	eZ = Fn387(m, iz)
	a = m.M
	if eZ != 0 {
		k = ck
		cf = d
		Y = eZ
		goto bZ
	}
	goto b4
b3:
	cl = 0
	bf = 3299
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[104])))
	P = Fn618(m, d, iD)
	a = m.M
	if P == 0 {
		e0 = 0
		B = cl
		C = e
		D = c
		E = bf
		F = f
		G = d
		H = k
		Q = x
		I = e0
		J = g
		K = h
		L = i
		N = e0
		goto c
	}
	iE = *(*int32)(unsafe.Add(a, uint32(P)+4))
	iF = m.G36
	if iE != iF {
		goto ce
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if e1 <= 1073741823 {
		goto cf
	}
	S = P
I:
	iH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iI = m.G36
	if iH != iI {
		goto cg
	}
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if iJ&2 != 0 {
		goto ch
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e6 {
		aL = d
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e6 + 1
	aL = d
	goto G
aJ:
	if 1073741823 < cm {
		S = bD
		goto I
	}
	e5 = cm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e5
	if e5 != 0 {
		S = bD
		goto I
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	S = bD
	goto I
ce:
	e3 = m.Env.PyNumber_Long(m, P)
	a = m.M
	if e3 != 0 {
		goto ci
	}
	e4 = 0
	B = P
	C = e
	D = c
	E = bf
	F = f
	G = d
	H = k
	Q = x
	I = e4
	J = g
	K = h
	L = i
	N = e4
	goto c
cf:
	e2 = e1 + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = e2
	bD = P
	cm = e2
	goto aJ
ci:
	iG = *(*int32)(unsafe.Add(a, uint32(P)))
	bD = e3
	cm = iG
	goto aJ
aK:
	if V != 0 {
		goto cj
	}
	B = cl
	C = e
	D = c
	E = bf
	F = f
	G = d
	H = k
	Q = x
	I = S
	J = g
	K = h
	L = i
	N = 0
	goto c
cg:
	iL = m.Env.PyNumber_Absolute(m, d)
	a = m.M
	V = iL
	goto aK
ch:
	iK = Fn601(m, d)
	a = m.M
	V = iK
	goto aK
cj:
	iM = *(*int32)(unsafe.Add(a, uint32(V)+4))
	iN = m.G17
	if iM != iN {
		aL = V
		goto G
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if !(e7 <= 1073741823) {
		aa = V
		goto m
	}
	e8 = e7 + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = e8
	bM = V
	cp = V
	cq = e8
	goto ae
bn:
	iO = *(*int32)(unsafe.Add(a, uint32(aL)))
	bM = fa
	cp = aL
	cq = iO
	goto ae
bk:
	cr = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(x)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < fc {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = fc + 1
ck:
	fd = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < fd {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = fd + 1
cl:
	fe = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fe {
		goto aL
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ff
	if ff != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aL:
	ct = cs
	fg = 4
	bh = cr
	fh = b + 64
	goto bl
bm:
	fq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fq {
		goto aM
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fr
	if fr != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aM:
	fs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fs {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fs + 1
cm:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cu
	iR = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	w = m.Env.PyObject_VectorcallMethod(m, iS, b+64, int32(-2147483647), cu)
	a = m.M
	ft = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ft {
		goto aN
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fu
	if fu != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aN:
	if w == 0 {
		l = y
		n = c
		o = cu
		p = f
		q = d
		r = k
		s = 3301
		t = g
		u = h
		v = i
		goto a
	}
	fv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fv {
		goto aO
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fw
	if fw != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aO:
	fx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fx {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = fx + 1
cn:
	iT = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[106])))
	bi = Fn387(m, iU)
	a = m.M
	if bi == 0 {
		cv = 0
		B = cv
		C = y
		D = w
		E = 3302
		F = f
		G = d
		H = k
		Q = w
		I = cv
		J = g
		K = h
		L = i
		N = cv
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	aM = m.Env.PyObject_VectorcallMethod(m, iW, b+64, int32(-2147483646), int32(0))
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fy {
		goto aP
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fz
	if fz != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aP:
	fA = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fA {
		goto aQ
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fB
	if fB != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aQ:
	if aM != 0 {
		goto co
	}
	fF = 0
	fG = 3302
cp:
	l = y
	n = w
	o = fF
	p = f
	q = d
	r = k
	s = fG
	t = g
	u = h
	v = i
	goto a
cq:
	fH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fH {
		goto aR
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fI
	if fI != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aR:
	iZ = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[108])))
	i0 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(i0)+76))
	if fK == 0 {
		goto cr
	}
	i1 = m.T0[fK].(func(*base.Module, int32, int32, int32) int32)(m, w, fJ, aM)
	a = m.M
	fL = i1
cs:
	if 0 <= fL {
		goto ct
	}
	l = aN
	n = w
	o = aM
	p = f
	q = d
	r = k
	s = 3304
	t = g
	u = h
	v = i
	goto a
co:
	fC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fC {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = fC + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	aN = m.Env.PyObject_VectorcallMethod(m, iY, b+64, int32(-2147483646), int32(0))
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fD {
		goto aS
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fE
	if fE != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aS:
	if aN != 0 {
		goto cq
	}
	fF = aM
	fG = 3303
	goto cp
cr:
	i2 = m.Env.PyObject_SetAttr(m, w, fJ, aM)
	a = m.M
	fL = i2
	goto cs
ct:
	fM = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fM {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = fM + 1
cv:
	ak = aN
	aT = w
	aU = aM
	aV = f
	aW = d
	aX = k
	aY = aN
	aZ = g
	a0 = h
	a1 = i
	goto d
}
func Fn793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fr, b, N, fs, ah, as, at, bp, au, bq, av, br, aw, bs, ax, bt int32
	var ay, bu, az, bv, aA, bw, aB, bx, aC, by, aD, ft, fu, bz, fv, bA int32
	var fw, bB, aE, bC, fx, bD, fy, bE, aF, bF, fz, bG, fA, bH, aG, bI int32
	var fB, bJ, fC, bK, aH, bL, fD, bM, fE, bN, aI, bO, fF, bP, fG, bQ int32
	var aJ, bR, fH, bS, fI, bT, aK, bU, fJ, bV, fK, bW, aL, bX, fL, bY int32
	var fM, bZ, aM, fN, ai, fO, fP, fQ, aN, b0, aO, b1, aP, b2, aQ, b3 int32
	var aR, b4, aS, b5, aT, b6, aU, b7, aj, b8, b9, aV, ca, fR, aW, fS int32
	var cb, fT, cc, aX, cd, fU, ce, fV, cf, aY, cg, fW, ch, fX, ci, aZ int32
	var cj, fY, ck, fZ, cl, a0, cm, f0, cn, f1, co, a1, cp, f2, cq, f3 int32
	var cr, a2, cs, f4, ct, f5, cu, a3, cv, f6, cw, f7, cx, a4, cy, f8 int32
	var cz, f9, cA, O, l, n, P, o, p, q, r, Q, cB, ak, e, cC int32
	var ga, cD, cE, aa, gb, R, gc, cF, cG, cH, gd, ge, gf, al, a5, am int32
	var cI, cJ, cK, cL, a6, gg, cM, cN, cO, cP, cQ, d, cR, cS, S, gh int32
	var a7, z, gi, cT, a8, cU, a9, cV, gj, A, B, C, cW, gk, ba, gl int32
	var ab, cX, cY, gm, gn, gp, cZ, gq, gr, gs, an, bb, c0, c1, gt, c2 int32
	var gu, gv, gw, s, c3, c4, c5, c6, c7, c8, gx, gy, c9, gz, da, gA int32
	var bc, db, gB, bd, t, c, gC, dc, gD, dd, gE, gF, de, df, dg, gG int32
	var dh, di, gH, gI, gJ, gK, dj, gL, dk, gM, gN, be, u, gO, dl, gP int32
	var dm, gQ, gR, dn, do, dp, gS, dq, dr, gT, gU, gV, gW, ds, gX, dt int32
	var gY, gZ, bf, v, g0, du, g1, dv, g2, g3, dw, dx, dy, g4, dz, dA int32
	var g5, g6, g7, g8, dB, g9, dC, ha, hb, bg, w, hc, dD, hd, dE, he int32
	var hf, dF, dG, dH, hg, dI, dJ, hh, hi, hj, hk, dK, hl, dL, hm, hn int32
	var bh, x, ho, dM, hp, dN, hq, hr, dO, dP, dQ, hs, dR, dS, ht, hu int32
	var hv, hw, dT, hx, dU, hy, hz, bi, y, hA, dV, hB, dW, hC, hD, dX int32
	var dY, dZ, hE, D, hF, d0, hG, d1, hH, hI, d2, d3, d4, hJ, d5, hK int32
	var d6, hL, hM, d7, E, hN, d8, hO, hP, hQ, hR, d9, hS, ea, hT, hU int32
	var k, eb, ec, ed, hV, hW, F, ee, bj, ef, eg, eh, hX, ei, hY, ej int32
	var hZ, h0, ek, el, em, ac, h1, h2, h3, bk, ao, h4, h5, T, h6, U int32
	var en, eo, V, ep, eq, G, er, es, h7, et, h8, eu, h9, ia, ev, ew int32
	var ex, ey, ib, ez, eA, ic, eB, id, ie, eC, H, ig, ih, eD, ii, ij int32
	var ik, il, ad, eE, im, in, eF, I, eG, io, eH, ip, eI, eJ, iq, eK int32
	var ir, eL, is, it, eM, eN, eO, ae, iu, iv, iw, bl, ap, ix, iy, W int32
	var eP, iz, X, eQ, eR, Y, eS, eT, J, eU, eV, iA, eW, iB, eX, iC int32
	var iD, eY, eZ, e0, e1, iE, e2, e3, iF, e4, iG, iH, e5, aq, bm, e6 int32
	var e7, e8, e9, fa, K, L, fb, fc, fd, fe, i, j, ff, fg, f, g int32
	var h, fh, af, Z, bn, fi, fj, fk, fl, bo, ar, fm, fn, fo, fp int32
	var ag, iI, iJ, iK, iL, iM, fq int64
	_, _, _, _, _, _, _, _, _, _, _ = fQ, gb, gc, gf, gw, gJ, gV, g7, hj, hv, hQ
	fr = m.G0
	b = fr - 272
	m.G0 = b
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	N = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fs
	iI = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iM
	if l3 == 0 {
		goto u
	}
	ah = 0
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < ah {
		al = ah
		goto h
	}
	if as == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	case 5:
		goto A
	case 6:
		goto B
	case 7:
		goto C
	case 8:
		goto D
	case 9:
		goto E
	case 10:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 81865
	gc = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto as
	}
	cF = R + 5792
at:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cF
	if l2 < 1 {
		goto au
	}
	cG = 10
av:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cG
	if l2 < 1 {
		goto aw
	}
	cH = R + 24710
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cH
	gd = m.G10
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_Format(m, ge, R+98279, b)
	a = m.M
	al = 0
h:
	a5 = al
ay:
	am = *(*int32)(unsafe.Add(a, uint32(b+224+a5)))
	if am == 0 {
		goto i
	}
	cI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cI {
		goto i
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cJ
	if cJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
i:
	cK = a5 + 4
	if cK != 40 {
		a5 = cK
		goto ay
	}
	cL = m.G1
	Fn393(m, cL+78618, 3969, cL+1936)
	a = m.M
	fp = 0
az:
	m.G0 = b + 272
	return fp
j:
	if Z == 0 {
		goto k
	}
	fi = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fi {
		goto k
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fj
	if fj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
k:
	fk = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fk {
		goto F
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fl
	if fl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
F:
	bo = 0
aA:
	ar = *(*int32)(unsafe.Add(a, uint32(b+224+bo)))
	if ar == 0 {
		goto l
	}
	fm = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fm {
		goto l
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fn
	if fn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
l:
	fo = bo + 4
	if fo != 40 {
		bo = fo
		goto aA
	}
	fp = bn
	goto az
a:
	fh = m.G1
	Fn393(m, fh+78618, f, fh+1936)
	a = m.M
	af = g
	Z = h
	bn = 0
	goto j
G:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = O
	cR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cR {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cR + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	cS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cS {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cS + 1
aC:
	S = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(S)+92))
	a7 = gh
aD:
	z = *(*int32)(unsafe.Add(a, uint32(a7)))
	if z == 0 {
		goto aE
	}
	gi = m.G5
	if z != gi {
		goto aF
	}
aE:
	cT = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if cT != 0 {
		a7 = cT
		goto aD
	}
	a8 = 0
	A = a8
	B = a8
	C = a8
aG:
	cW = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[81])))
	ba = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[116])))
	gl = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, gk, ba, gl)
	a = m.M
	if ab == 0 {
		goto aH
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cX {
		s = ab
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cX + 1
	s = ab
H:
	if B == 0 {
		goto m
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c3 {
		goto m
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c4
	if c4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	if A == 0 {
		goto n
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c5 {
		goto n
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c6
	if c6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	if C == 0 {
		goto o
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c7 {
		goto o
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c8
	if c8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	gx = m.G5
	if l != gx {
		bc = s
		goto I
	}
	gy = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[96])))
	gz = *(*int32)(unsafe.Add(a, uint32(s)+4))
	da = *(*int32)(unsafe.Add(a, uint32(gz)+72))
	if da == 0 {
		goto aI
	}
	gA = m.T0[da].(func(*base.Module, int32, int32) int32)(m, s, c9)
	a = m.M
	bd = gA
aJ:
	if bd != 0 {
		t = bd
		c = s
		goto p
	}
	f = 3979
	g = d
	h = s
	goto a
J:
	a6 = 0
	gg = *(*int32)(unsafe.Add(a, uint32(ak)+152))
	cM = m.T0[gg].(func(*base.Module, int32, int32) int32)(m, ak, a6)
	a = m.M
	if cM != 0 {
		d = cM
		goto G
	}
	cN = 3969
	cO = m.G5
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < cP {
		f = cN
		g = cO
		h = a6
		goto a
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cP + 1
	f = cN
	g = cQ
	h = a6
	goto a
f:
	cB = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[117])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+224))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[118])))
	if cC < 1 {
		goto J
	}
	ga = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if ga != 16 {
		goto J
	}
	cD = m.G1
	cE = cC + -1
	*(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[118]))) = cE
	aa = *(*int32)(unsafe.Add(a, uint32(cD+772388+cE<<2)+uint32(_consts[119])))
	fq = 0
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = fq
	*(*int64)(unsafe.Add(a, uint32(aa))) = fq
	gb = m.Env.PyObject_Init(m, aa, ak)
	a = m.M
	m.Env.PyObject_GC_Track(m, aa)
	a = m.M
	d = aa
	goto G
u:
	switch l2 + -1 {
	case 0:
		b9 = 0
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
		goto Q
	case 7:
		goto R
	case 8:
		goto S
	case 9:
		goto aK
	default:
		goto ar
	}
v:
	aD = 0
	ft = m.G1
	fu = Fn529(m, l3, l1+l2<<2, b+176, aD, b+224, l2, as, ft+81865, aD)
	a = m.M
	if fu < aD {
		al = ah
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if bz != 0 {
		aE = bz
		goto aL
	}
	fv = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < bA {
		goto aM
	}
	fw = m.G5
	*(*int32)(unsafe.Add(a, uint32(fw))) = bA + 1
aM:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bB
	aE = bB
aL:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if bC != 0 {
		aF = bC
		goto aN
	}
	fx = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < bD {
		goto aO
	}
	fy = m.G5
	*(*int32)(unsafe.Add(a, uint32(fy))) = bD + 1
aO:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bE
	aF = bE
aN:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if bF != 0 {
		aG = bF
		goto aP
	}
	fz = m.G5
	bG = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < bG {
		goto aQ
	}
	fA = m.G5
	*(*int32)(unsafe.Add(a, uint32(fA))) = bG + 1
aQ:
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bH
	aG = bH
aP:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if bI != 0 {
		aH = bI
		goto aR
	}
	fB = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < bJ {
		goto aS
	}
	fC = m.G5
	*(*int32)(unsafe.Add(a, uint32(fC))) = bJ + 1
aS:
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bK
	aH = bK
aR:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if bL != 0 {
		aI = bL
		goto aT
	}
	fD = m.G5
	bM = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < bM {
		goto aU
	}
	fE = m.G5
	*(*int32)(unsafe.Add(a, uint32(fE))) = bM + 1
aU:
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bN
	aI = bN
aT:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bO != 0 {
		aJ = bO
		goto aV
	}
	fF = m.G5
	bP = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < bP {
		goto aW
	}
	fG = m.G5
	*(*int32)(unsafe.Add(a, uint32(fG))) = bP + 1
aW:
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bQ
	aJ = bQ
aV:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if bR != 0 {
		aK = bR
		goto aX
	}
	fH = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < bS {
		goto aY
	}
	fI = m.G5
	*(*int32)(unsafe.Add(a, uint32(fI))) = bS + 1
aY:
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bT
	aK = bT
aX:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bU != 0 {
		aL = bU
		goto aZ
	}
	fJ = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < bV {
		goto a0
	}
	fK = m.G5
	*(*int32)(unsafe.Add(a, uint32(fK))) = bV + 1
a0:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bW
	aL = bW
aZ:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if bX != 0 {
		aM = bX
		goto a1
	}
	fL = m.G5
	bY = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < bY {
		goto a2
	}
	fM = m.G5
	*(*int32)(unsafe.Add(a, uint32(fM))) = bY + 1
a2:
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bZ
	aM = bZ
a1:
	if l2 != 0 {
		O = aK
		l = aE
		n = aF
		P = aL
		o = aG
		p = aH
		q = aI
		r = aJ
		Q = aM
		goto f
	}
	fN = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if fN != 0 {
		O = aK
		l = aE
		n = aF
		P = aL
		o = aG
		p = aH
		q = aI
		r = aJ
		Q = aM
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ai + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ai + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ai + 98896
	fO = m.G10
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_Format(m, fP, ai+98279, b+144)
	a = m.M
	al = ah
	goto h
w:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < by {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = by + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aC
	goto v
x:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bx {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bx + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aB
	goto w
y:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bw {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bw + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aA
	goto x
z:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bv {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bv + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = az
	goto y
A:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bu {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bu + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ay
	goto z
B:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bt {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bt + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ax
	goto A
C:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bs = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bs {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bs + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aw
	goto B
D:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	br = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < br {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = br + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = av
	goto C
E:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bq = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bq {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bq + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = au
	goto D
aq:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bp = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bp {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bp + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = at
	goto E
K:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	ca = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ca {
		aW = b9
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = ca + 1
	fR = *(*int32)(unsafe.Add(a, uint32(b)+228))
	aW = fR
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aV
	if aW != 0 {
		aX = aW
		goto be
	}
	fS = m.G5
	cb = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < cb {
		goto bf
	}
	fT = m.G5
	*(*int32)(unsafe.Add(a, uint32(fT))) = cb + 1
bf:
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cc
	aX = cc
be:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if cd != 0 {
		aY = cd
		goto bg
	}
	fU = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < ce {
		goto bh
	}
	fV = m.G5
	*(*int32)(unsafe.Add(a, uint32(fV))) = ce + 1
bh:
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cf
	aY = cf
bg:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cg != 0 {
		aZ = cg
		goto bi
	}
	fW = m.G5
	ch = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < ch {
		goto bj
	}
	fX = m.G5
	*(*int32)(unsafe.Add(a, uint32(fX))) = ch + 1
bj:
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ci
	aZ = ci
bi:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cj != 0 {
		a0 = cj
		goto bk
	}
	fY = m.G5
	ck = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < ck {
		goto bl
	}
	fZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(fZ))) = ck + 1
bl:
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cl
	a0 = cl
bk:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cm != 0 {
		a1 = cm
		goto bm
	}
	f0 = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < cn {
		goto bn
	}
	f1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f1))) = cn + 1
bn:
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = co
	a1 = co
bm:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cp != 0 {
		a2 = cp
		goto bo
	}
	f2 = m.G5
	cq = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < cq {
		goto bp
	}
	f3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f3))) = cq + 1
bp:
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cr
	a2 = cr
bo:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if cs != 0 {
		a3 = cs
		goto bq
	}
	f4 = m.G5
	ct = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < ct {
		goto br
	}
	f5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f5))) = ct + 1
br:
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cu
	a3 = cu
bq:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cv != 0 {
		a4 = cv
		goto bs
	}
	f6 = m.G5
	cw = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < cw {
		goto bt
	}
	f7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f7))) = cw + 1
bt:
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cx
	a4 = cx
bs:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cy != 0 {
		O = a3
		l = aX
		n = aY
		P = a4
		o = aZ
		p = a0
		q = a1
		r = a2
		Q = cy
		goto f
	}
	f8 = m.G5
	cz = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < cz {
		goto bu
	}
	f9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f9))) = cz + 1
bu:
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cA
	O = a3
	l = aX
	n = aY
	P = a4
	o = aZ
	p = a0
	q = a1
	r = a2
	Q = cA
	goto f
L:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b8 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = b8 + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aj
	b9 = aj
	goto K
M:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < b7 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = b7 + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aU
	goto L
N:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < b6 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = b6 + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aT
	goto M
O:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < b5 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = b5 + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aS
	goto N
P:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < b4 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = b4 + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aR
	goto O
Q:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < b3 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b3 + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aQ
	goto P
R:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	b2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b2 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = b2 + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aP
	goto Q
S:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	b1 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < b1 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = b1 + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aO
	goto R
aK:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	b0 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < b0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = b0 + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aN
	goto S
as:
	cF = R + 6863
	goto at
au:
	cG = 1
	goto av
aw:
	cH = R + 98896
	goto ax
aF:
	cU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cU {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cU + 1
bE:
	a9 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cV {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cV + 1
bF:
	gj = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	A = z
	B = a9
	C = gj
	goto aG
p:
	gC = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[96])))
	gD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(gD)+76))
	if dd == 0 {
		goto bG
	}
	gE = m.T0[dd].(func(*base.Module, int32, int32, int32) int32)(m, e, dc, t)
	a = m.M
	de = gE
bH:
	if 0 <= de {
		goto bI
	}
	i = 3979
	j = t
b:
	ff = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ff {
		f = i
		g = d
		h = c
		goto a
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fg
	if fg != 0 {
		f = i
		g = d
		h = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = i
	g = d
	h = c
	goto a
aI:
	gB = m.Env.PyObject_GetAttr(m, s, c9)
	a = m.M
	bd = gB
	goto aJ
I:
	db = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < db {
		t = l
		c = bc
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = db + 1
	t = l
	c = bc
	goto p
aH:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto bJ
	}
	gm = m.G11
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_GivenExceptionMatches(m, cY, gn)
	a = m.M
	if gp == 0 {
		goto bK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	cZ = Fn415(m, ba)
	a = m.M
	if cZ != 0 {
		s = cZ
		goto H
	}
bK:
	gq = m.G15
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = Fn392(m, S, gr)
	a = m.M
	if gs == 0 {
		goto bL
	}
	an = *(*int32)(unsafe.Add(a, uint32(S)+88))
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(S)+88)) = bb
	if an == bb {
		goto q
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c0 {
		goto q
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c1
	if c1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
q:
	Fn396(m, S, B, A, C)
	a = m.M
	gt = m.G5
	if l != gt {
		bc = bb
		goto I
	}
	c2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c2 + 75288
	gu = m.G27
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_Format(m, gv, c2+11032, b+32)
	a = m.M
	f = 3979
	g = d
	h = 0
	goto a
bL:
	Fn396(m, S, B, A, C)
	a = m.M
	f = 3975
	g = d
	h = 0
	goto a
bG:
	gF = m.Env.PyObject_SetAttr(m, e, dc, t)
	a = m.M
	de = gF
	goto bH
bI:
	df = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < df {
		goto T
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dg
	if dg != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	gG = m.G5
	if n == gG {
		goto bM
	}
	dh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dh {
		u = n
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dh + 1
	u = n
U:
	gO = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[108])))
	gP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(gP)+76))
	if dm == 0 {
		goto bN
	}
	gQ = m.T0[dm].(func(*base.Module, int32, int32, int32) int32)(m, e, dl, u)
	a = m.M
	dn = gQ
bO:
	if 0 <= dn {
		goto bP
	}
	i = 3980
	j = u
	goto b
bM:
	if c == 0 {
		di = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = di + 75288
		gH = m.G27
		gI = *(*int32)(unsafe.Add(a, uint32(gH)))
		gJ = m.Env.PyErr_Format(m, gI, di+11032, b+48)
		a = m.M
		f = 3980
		g = d
		h = 0
		goto a
	}
	gK = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[108])))
	gL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(gL)+72))
	if dk == 0 {
		goto bQ
	}
	gM = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, c, dj)
	a = m.M
	be = gM
bR:
	if be != 0 {
		u = be
		goto U
	}
	f = 3980
	g = d
	h = c
	goto a
bQ:
	gN = m.Env.PyObject_GetAttr(m, c, dj)
	a = m.M
	be = gN
	goto bR
bN:
	gR = m.Env.PyObject_SetAttr(m, e, dl, u)
	a = m.M
	dn = gR
	goto bO
bP:
	do = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < do {
		goto V
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dp
	if dp != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
V:
	gS = m.G5
	if o == gS {
		goto bS
	}
	dq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dq {
		v = o
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dq + 1
	v = o
W:
	g0 = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[120])))
	g1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(g1)+76))
	if dv == 0 {
		goto bT
	}
	g2 = m.T0[dv].(func(*base.Module, int32, int32, int32) int32)(m, e, du, v)
	a = m.M
	dw = g2
bU:
	if 0 <= dw {
		goto bV
	}
	i = 3981
	j = v
	goto b
bS:
	if c == 0 {
		dr = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = dr + 75288
		gT = m.G27
		gU = *(*int32)(unsafe.Add(a, uint32(gT)))
		gV = m.Env.PyErr_Format(m, gU, dr+11032, b+64)
		a = m.M
		f = 3981
		g = d
		h = 0
		goto a
	}
	gW = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[120])))
	gX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(gX)+72))
	if dt == 0 {
		goto bW
	}
	gY = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, c, ds)
	a = m.M
	bf = gY
bX:
	if bf != 0 {
		v = bf
		goto W
	}
	f = 3981
	g = d
	h = c
	goto a
bW:
	gZ = m.Env.PyObject_GetAttr(m, c, ds)
	a = m.M
	bf = gZ
	goto bX
bT:
	g3 = m.Env.PyObject_SetAttr(m, e, du, v)
	a = m.M
	dw = g3
	goto bU
bV:
	dx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dx {
		goto X
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dy
	if dy != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
X:
	g4 = m.G5
	if p == g4 {
		goto bY
	}
	dz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dz {
		w = p
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dz + 1
	w = p
Y:
	hc = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[121])))
	hd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(hd)+76))
	if dE == 0 {
		goto bZ
	}
	he = m.T0[dE].(func(*base.Module, int32, int32, int32) int32)(m, e, dD, w)
	a = m.M
	dF = he
b0:
	if 0 <= dF {
		goto b1
	}
	i = 3982
	j = w
	goto b
bY:
	if c == 0 {
		dA = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = dA + 75288
		g5 = m.G27
		g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
		g7 = m.Env.PyErr_Format(m, g6, dA+11032, b+80)
		a = m.M
		f = 3982
		g = d
		h = 0
		goto a
	}
	g8 = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[121])))
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(g9)+72))
	if dC == 0 {
		goto b2
	}
	ha = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, c, dB)
	a = m.M
	bg = ha
b3:
	if bg != 0 {
		w = bg
		goto Y
	}
	f = 3982
	g = d
	h = c
	goto a
b2:
	hb = m.Env.PyObject_GetAttr(m, c, dB)
	a = m.M
	bg = hb
	goto b3
bZ:
	hf = m.Env.PyObject_SetAttr(m, e, dD, w)
	a = m.M
	dF = hf
	goto b0
b1:
	dG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dG {
		goto Z
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dH
	if dH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Z:
	hg = m.G5
	if q == hg {
		goto b4
	}
	dI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dI {
		x = q
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dI + 1
	x = q
aa:
	ho = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[122])))
	hp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(hp)+76))
	if dN == 0 {
		goto b5
	}
	hq = m.T0[dN].(func(*base.Module, int32, int32, int32) int32)(m, e, dM, x)
	a = m.M
	dO = hq
b6:
	if 0 <= dO {
		goto b7
	}
	i = 3983
	j = x
	goto b
b4:
	if c == 0 {
		dJ = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = dJ + 75288
		hh = m.G27
		hi = *(*int32)(unsafe.Add(a, uint32(hh)))
		hj = m.Env.PyErr_Format(m, hi, dJ+11032, b+96)
		a = m.M
		f = 3983
		g = d
		h = 0
		goto a
	}
	hk = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[122])))
	hl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(hl)+72))
	if dL == 0 {
		goto b8
	}
	hm = m.T0[dL].(func(*base.Module, int32, int32) int32)(m, c, dK)
	a = m.M
	bh = hm
b9:
	if bh != 0 {
		x = bh
		goto aa
	}
	f = 3983
	g = d
	h = c
	goto a
b8:
	hn = m.Env.PyObject_GetAttr(m, c, dK)
	a = m.M
	bh = hn
	goto b9
b5:
	hr = m.Env.PyObject_SetAttr(m, e, dM, x)
	a = m.M
	dO = hr
	goto b6
b7:
	dP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dP {
		goto ab
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dQ
	if dQ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ab:
	hs = m.G5
	if r == hs {
		goto ca
	}
	dR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dR {
		y = r
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dR + 1
	y = r
ac:
	hA = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[123])))
	hB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(hB)+76))
	if dW == 0 {
		goto cb
	}
	hC = m.T0[dW].(func(*base.Module, int32, int32, int32) int32)(m, e, dV, y)
	a = m.M
	dX = hC
cc:
	if 0 <= dX {
		goto cd
	}
	i = 3984
	j = y
	goto b
ca:
	if c == 0 {
		dS = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = dS + 75288
		ht = m.G27
		hu = *(*int32)(unsafe.Add(a, uint32(ht)))
		hv = m.Env.PyErr_Format(m, hu, dS+11032, b+112)
		a = m.M
		f = 3984
		g = d
		h = 0
		goto a
	}
	hw = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[123])))
	hx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(hx)+72))
	if dU == 0 {
		goto ce
	}
	hy = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, c, dT)
	a = m.M
	bi = hy
cf:
	if bi != 0 {
		y = bi
		goto ac
	}
	f = 3984
	g = d
	h = c
	goto a
ce:
	hz = m.Env.PyObject_GetAttr(m, c, dT)
	a = m.M
	bi = hz
	goto cf
cb:
	hD = m.Env.PyObject_SetAttr(m, e, dV, y)
	a = m.M
	dX = hD
	goto cc
cd:
	dY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dY {
		goto ad
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dZ
	if dZ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ad:
	hE = m.G5
	if Q != hE {
		goto cg
	}
	D = m.Env.PyList_New(m, int32(0))
	a = m.M
	if D != 0 {
		goto ch
	}
	f = 3987
	g = d
	h = c
	goto a
g:
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hN = m.G5
	if E != hN {
		goto ci
	}
	if c != 0 {
		goto cj
	}
	d8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d8 + 75288
	hO = m.G27
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_Format(m, hP, d8+11032, b+128)
	a = m.M
	f = 3992
	g = d
	h = 0
	goto a
cg:
	hJ = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[124])))
	hK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(hK)+76))
	if d6 == 0 {
		goto ck
	}
	hL = m.T0[d6].(func(*base.Module, int32, int32, int32) int32)(m, e, d5, Q)
	a = m.M
	d7 = hL
cl:
	if 0 <= d7 {
		goto g
	}
	f = 3989
	g = d
	h = c
	goto a
ch:
	hF = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[124])))
	hG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(hG)+76))
	if d1 == 0 {
		goto cm
	}
	hH = m.T0[d1].(func(*base.Module, int32, int32, int32) int32)(m, e, d0, D)
	a = m.M
	d2 = hH
cn:
	if 0 <= d2 {
		goto co
	}
	i = 3987
	j = D
	goto b
cm:
	hI = m.Env.PyObject_SetAttr(m, e, d0, D)
	a = m.M
	d2 = hI
	goto cn
co:
	d3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d3 {
		goto g
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d4
	if d4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto g
ck:
	hM = m.Env.PyObject_SetAttr(m, e, d5, Q)
	a = m.M
	d7 = hM
	goto cl
ae:
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
	f = fd
	g = d
	h = c
	goto a
e:
	fb = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fb {
		f = K
		g = d
		h = c
		goto a
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fc
	if fc != 0 {
		f = K
		g = d
		h = c
		goto a
	}
	fd = K
	fe = L
	goto ae
c:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ig = m.G5
	if H != ig {
		goto cp
	}
	ih = m.G9
	eD = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < eD {
		goto cq
	}
	ii = m.G9
	*(*int32)(unsafe.Add(a, uint32(ii))) = eD + 1
cq:
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[125])))
	il = m.G9
	ad = Fn387(m, ik)
	a = m.M
	if ad != 0 {
		goto cr
	}
	i = 3999
	j = il
	goto b
cs:
	ib = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[126])))
	eA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ic = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(ic)+76))
	if eB == 0 {
		goto ct
	}
	id = m.T0[eB].(func(*base.Module, int32, int32, int32) int32)(m, e, ez, eA)
	a = m.M
	eC = id
cu:
	if 0 <= eC {
		goto c
	}
	f = 3996
	g = d
	h = c
	goto a
af:
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
	goto c
ci:
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if ac < 1073741824 {
		goto cv
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+84))
	ao = h2
r:
	if ao&536870912 != 0 {
		goto cs
	}
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[125])))
	T = Fn387(m, h5)
	a = m.M
	if T != 0 {
		goto cw
	}
	f = 3994
	g = d
	h = c
	goto a
cj:
	hR = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[126])))
	hS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(hS)+72))
	if ea == 0 {
		goto cx
	}
	hT = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, c, d9)
	a = m.M
	k = hT
cy:
	eb = 3992
	if k == 0 {
		f = eb
		g = d
		h = c
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ec {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ec + 1
cz:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ed
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = k
	F = m.Env.PyObject_VectorcallMethod(m, hW, b+176, int32(-2147483647), ed)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ee {
		goto s
	}
	bj = ee + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	if bj != 0 {
		eg = bj
		goto cA
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ef {
		goto s
	}
	eg = ef
cA:
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eh
	if eh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	if F == 0 {
		f = eb
		g = d
		h = c
		goto a
	}
	hX = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[126])))
	hY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(hY)+76))
	if ej == 0 {
		goto cB
	}
	hZ = m.T0[ej].(func(*base.Module, int32, int32, int32) int32)(m, e, ei, F)
	a = m.M
	ek = hZ
cC:
	if 0 <= ek {
		goto cD
	}
	i = 3992
	j = F
	goto b
cx:
	hU = m.Env.PyObject_GetAttr(m, c, d9)
	a = m.M
	k = hU
	goto cy
cB:
	h0 = m.Env.PyObject_SetAttr(m, e, ei, F)
	a = m.M
	ek = h0
	goto cC
cD:
	el = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < el {
		goto c
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = em
	if em == 0 {
		ey = F
		goto af
	}
	goto c
cv:
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
	h3 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(h3)+84))
	if ac == 1073741823 {
		ao = bk
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ac
	if ac != 0 {
		ao = bk
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	ao = bk
	goto r
cw:
	h6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = Fn595(m, T, h6, 0)
	a = m.M
	if U == 0 {
		i = 3994
		j = T
		goto b
	}
	en = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < en {
		goto ag
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eo
	if eo != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ag:
	V = Fn794(m, d, U)
	a = m.M
	if V == 0 {
		K = 3994
		L = U
		goto e
	}
	ep = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ep {
		goto ah
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eq
	if eq != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ah:
	G = Fn795(m, V)
	a = m.M
	if G == 0 {
		i = 3994
		j = V
		goto b
	}
	er = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < er {
		goto ai
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = es
	if es != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ai:
	h7 = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[126])))
	h8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(h8)+76))
	if eu == 0 {
		goto cE
	}
	h9 = m.T0[eu].(func(*base.Module, int32, int32, int32) int32)(m, e, et, G)
	a = m.M
	ev = h9
cF:
	if 0 <= ev {
		goto cG
	}
	K = 3994
	L = G
	goto e
cE:
	ia = m.Env.PyObject_SetAttr(m, e, et, G)
	a = m.M
	ev = ia
	goto cF
cG:
	ew = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ew {
		goto c
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ex
	if ex != 0 {
		goto c
	}
	ey = G
	goto af
ct:
	ie = m.Env.PyObject_SetAttr(m, e, ez, eA)
	a = m.M
	eC = ie
	goto cu
d:
	e8 = m.G5
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < e9 {
		af = d
		Z = c
		bn = e8
		goto j
	}
	fa = m.G5
	*(*int32)(unsafe.Add(a, uint32(fa))) = e9 + 1
	af = d
	Z = c
	bn = fa
	goto j
aj:
	bm = 4001
	e6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < e6 {
		f = bm
		g = d
		h = c
		goto a
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = e7
	if e7 != 0 {
		f = bm
		g = d
		h = c
		goto a
	}
	fd = bm
	fe = aq
	goto ae
cH:
	iE = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[128])))
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	iF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(iF)+76))
	if e4 == 0 {
		goto cI
	}
	iG = m.T0[e4].(func(*base.Module, int32, int32, int32) int32)(m, e, e2, e3)
	a = m.M
	e5 = iG
cJ:
	if 0 <= e5 {
		goto d
	}
	f = 4003
	g = d
	h = c
	goto a
ak:
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
	goto d
cp:
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if ae < 1073741824 {
		goto cK
	}
	iu = *(*int32)(unsafe.Add(a, uint32(H)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+84))
	ap = iv
t:
	if ap&536870912 != 0 {
		goto cH
	}
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[125])))
	W = Fn387(m, iy)
	a = m.M
	if W != 0 {
		goto cL
	}
	f = 4001
	g = d
	h = c
	goto a
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ad
	eE = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = im
	in = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[129])))
	eF = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eF
	I = m.Env.PyObject_VectorcallMethod(m, in, b+176, int32(-2147483645), int32(0))
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < eG {
		goto al
	}
	io = m.G9
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(io))) = eH
	if eH != 0 {
		goto al
	}
	ip = m.G9
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
al:
	eI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eI {
		goto am
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eJ
	if eJ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
am:
	if I == 0 {
		f = 3999
		g = d
		h = c
		goto a
	}
	iq = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[128])))
	ir = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(ir)+76))
	if eL == 0 {
		goto cM
	}
	is = m.T0[eL].(func(*base.Module, int32, int32, int32) int32)(m, e, eK, I)
	a = m.M
	eM = is
cN:
	if 0 <= eM {
		goto cO
	}
	K = 3999
	L = I
	goto e
cM:
	it = m.Env.PyObject_SetAttr(m, e, eK, I)
	a = m.M
	eM = it
	goto cN
cO:
	eN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eN {
		goto d
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eO
	if eO == 0 {
		e1 = I
		goto ak
	}
	goto d
cK:
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
	iw = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(iw)+84))
	if ae == 1073741823 {
		ap = bl
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae
	if ae != 0 {
		ap = bl
		goto t
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	ap = bl
	goto t
cL:
	eP = 4001
	iz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = Fn595(m, W, iz, 0)
	a = m.M
	if X == 0 {
		K = eP
		L = W
		goto e
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eQ {
		goto an
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eR
	if eR != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
an:
	Y = Fn796(m, d, X)
	a = m.M
	if Y == 0 {
		aq = X
		goto aj
	}
	eS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eS {
		goto ao
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eT
	if eT != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ao:
	J = Fn795(m, Y)
	a = m.M
	if J == 0 {
		K = eP
		L = Y
		goto e
	}
	eU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eU {
		goto ap
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eV
	if eV != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ap:
	iA = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[128])))
	iB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(iB)+76))
	if eX == 0 {
		goto cP
	}
	iC = m.T0[eX].(func(*base.Module, int32, int32, int32) int32)(m, e, eW, J)
	a = m.M
	eY = iC
cQ:
	if eY < 0 {
		aq = J
		goto aj
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eZ {
		goto d
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e0
	if e0 != 0 {
		goto d
	}
	e1 = J
	goto ak
cP:
	iD = m.Env.PyObject_SetAttr(m, e, eW, J)
	a = m.M
	eY = iD
	goto cQ
cI:
	iH = m.Env.PyObject_SetAttr(m, e, e2, e3)
	a = m.M
	e5 = iH
	goto cJ
}
func Fn1539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e1, b, bv, e2, aG, bw, a2, bx, a3, by, a4, e3, e4, a5, bz, a6 int32
	var bA, aH, e5, e6, e7, a7, e8, e9, bB, a8, a9, bC, fa, bD, bE, ba int32
	var ah, ai, fb, fc, fd, fe, bF, e, g, aI, bG, ff, bb, fg, as, bH int32
	var bI, fh, fi, fj, bJ, z, bK, aJ, bL, fk, aK, bM, fl, bN, fm, bO int32
	var fn, fo, A, fp, bP, fq, bQ, fr, fs, J, bR, bS, n, bT, bU, bV int32
	var bW, ft, fu, fv, fw, bX, bY, bZ, b0, K, b1, fx, b2, fy, b3, fz int32
	var fA, B, fB, b4, fC, b5, fD, fE, L, o, b6, b7, b8, b9, fF, fG int32
	var fH, fI, ca, cb, cc, N, cd, fJ, ce, fK, cf, fL, fM, O, fN, cg int32
	var fO, ch, fP, fQ, aj, ci, cj, ck, cl, cm, cn, co, fR, cp, fS, cq int32
	var fT, fU, C, fV, cr, fW, cs, fX, fY, P, p, ct, cu, cv, cw, fZ int32
	var f0, f1, f2, cx, cy, Q, cz, f3, cA, f4, cB, f5, f6, ak, cC, f7 int32
	var f8, cD, cE, f9, cF, ga, cG, gb, gc, al, gd, ge, cH, cI, s, cJ int32
	var gf, cK, gg, cL, gh, gi, r, aL, at, gj, cM, gk, gl, gm, bc, gn int32
	var gp, cN, cO, gq, bd, D, cP, gr, cQ, cR, cS, cT, gs, gt, be, bf int32
	var cU, cV, gu, E, am, R, bg, cW, cX, aM, S, T, cY, gv, gw, bh int32
	var cZ, c0, bi, c1, c2, bj, gx, gy, an, gz, c3, c4, gA, c5, c6, F int32
	var c7, gB, c8, gC, c9, gD, gE, G, bk, gF, da, gG, gH, gI, bl, aN int32
	var gJ, gK, U, db, dc, aO, gL, gM, aP, aQ, gN, gO, bm, bn, bo, gP int32
	var gQ, ao, gR, dd, de, df, dg, bp, dh, di, dj, dk, gS, dl, gT, dm int32
	var gU, gV, V, gW, dn, gX, do, gY, gZ, ap, dp, dq, dr, ds, g0, g1 int32
	var au, dt, i, g2, g3, g4, g5, du, dv, W, dw, g6, dx, g7, dy, g8 int32
	var g9, H, ha, dz, hb, dA, hc, hd, X, q, dB, dC, dD, dE, he, hf int32
	var hg, hh, dF, dG, Y, dH, dI, hi, dJ, hj, dK, hk, hl, u, bq, hm int32
	var hn, ho, hp, dL, dM, dN, dO, hq, dP, hr, dQ, hs, ht, v, dR, dS int32
	var hu, hv, aq, dT, br, dU, dV, dW, I, dX, dY, bs, dZ, hw, aR, d0 int32
	var d1, d2, d3, d4, x, hx, d5, hy, d6, hz, hA, w, bt, hB, hC, hD int32
	var hE, d7, d8, d9, ea, eb, hF, ec, hG, ed, hH, hI, t, ee, ef, hJ int32
	var hK, ar, eg, bu, eh, ei, ej, ek, Z, el, em, en, hL, eo, ep, eq int32
	var er, es, et, aa, y, eu, ev, ew, ex, av, ey, aS, aT, aw, ax, ez int32
	var eA, eB, eC, j, k, l, eD, eE, ay, az, ab, ac, ad, eF, eG, ae int32
	var af, aA, aB, eH, eI, eJ, eK, f, h, aU, eL, eM, ag, aC, aV, eN int32
	var eO, aW, eP, eQ, eR, d, c, aX, eS, eT, aY, eU, eV, aD, aZ, hM int32
	var hN, hO, a0, eW, eX, a1, eY, eZ, e0, aE, aF int32
	var hP int64
	_, _, _, _ = e7, gm, gI, hO
	e1 = m.G0
	b = e1 - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	bv = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e2
	hP = *(*int64)(unsafe.Add(a, uint32(bv)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hP
	if l3 == 0 {
		goto D
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG < 0 {
		goto i
	}
	if aG == 0 {
		goto D
	}
	bw = l1 + l2<<2
	switch l2 {
	case 0:
		goto aH
	case 1:
		goto E
	case 2:
		goto aI
	default:
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH + 87864
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aH + 24710
	e5 = m.G10
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, aH+98279, b+32)
	a = m.M
j:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a1 == 0 {
		goto p
	}
	eY = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eY {
		goto p
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eZ
	if eZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
p:
	e0 = m.G1
	Fn1375(m, e0+87809, 307, e0+2201)
	a = m.M
	aE = 0
	aF = b
k:
	m.G0 = aF + 144
	return aE
i:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a0 == 0 {
		goto j
	}
	eW = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eW {
		goto j
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eX
	if eX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aZ + 87864
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aZ + 24710
	hM = m.G10
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_Format(m, hN, aZ+98279, b+64)
	a = m.M
	goto i
aK:
	aD = ah + 2
	goto f
aL:
	aD = ah + 3
	goto f
l:
	e = *(*int32)(unsafe.Add(a, uint32(b)+116))
	g = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aI
	bG = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[132])))
	bb = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[133])))
	fg = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, ff, bb, fg)
	a = m.M
	if as == aI {
		goto aM
	}
	bH = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bH {
		z = as
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bH + 1
	z = as
F:
	bK = m.Env.PyObject_IsInstance(m, e, z)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if bK == -1 {
		goto aN
	}
	if 1073741823 < aJ {
		goto G
	}
	bL = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bL
	if bL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
G:
	if bK != 0 {
		goto aO
	}
	fk = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[134])))
	bM = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bM {
		d = aK
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bM + 1
	d = aK
	c = b
a:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if aX == 0 {
		goto q
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eS {
		goto q
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eT
	if eT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
q:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if aY == 0 {
		aE = d
		aF = c
		goto k
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eU {
		aE = d
		aF = c
		goto k
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eV
	if eV != 0 {
		aE = d
		aF = c
		goto k
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	aE = d
	aF = c
	goto k
H:
	bB = (2 - l2) & 3
	if bB == 0 {
		ba = l2
		goto aP
	}
	a8 = l2
	a9 = b + 112 + l2<<2
	bC = bB
aQ:
	fa = *(*int32)(unsafe.Add(a, uint32(a9)))
	if fa == 0 {
		aD = a8
		goto f
	}
	bD = a8 + 1
	bE = bC + -1
	if bE != 0 {
		a8 = bD
		a9 = a9 + 4
		bC = bE
		goto aQ
	}
	ba = bD
aP:
	if uint32(l2+1) < 3 {
		goto l
	}
	ah = ba
	ai = b + 112 + ba<<2
aR:
	fb = *(*int32)(unsafe.Add(a, uint32(ai)))
	if fb == 0 {
		aD = ah
		goto f
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	if fc != 0 {
		goto aS
	}
	aD = ah + 1
	goto f
aH:
	a7 = 0
	e8 = m.G1
	e9 = Fn1500(m, l3, bw, b+96, a7, b+112, l2, aG, e8+87864, a7)
	a = m.M
	if e9 < a7 {
		goto i
	}
	goto H
D:
	if l2 != 2 {
		goto aJ
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bz {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bz + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bA {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bA + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a6
	goto l
E:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < by {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = by + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a3
	a4 = 0
	e3 = m.G1
	e4 = Fn1500(m, l3, bw, b+96, a4, b+112, l2, aG, e3+87864, a4)
	a = m.M
	if e4 < a4 {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto H
aI:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bx {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bx + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a2
	goto E
aS:
	fd = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	if fd == 0 {
		goto aK
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	if fe == 0 {
		goto aL
	}
	bF = ah + 4
	if bF != 2 {
		ah = bF
		ai = ai + 16
		goto aR
	}
	goto l
g:
	aV = *(*int32)(unsafe.Add(a, uint32(ag)+124))
	if aV == 0 {
		goto r
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eN {
		goto r
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eO
	if eO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
r:
	aW = *(*int32)(unsafe.Add(a, uint32(ag)+120))
	if aW == 0 {
		goto s
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eP {
		goto s
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eQ
	if eQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
s:
	eR = m.G1
	Fn1375(m, eR+87809, aC, eR+2201)
	a = m.M
	d = 0
	c = ag
	goto a
b:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if aU == 0 {
		ag = f
		aC = h
		goto g
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eL {
		ag = f
		aC = h
		goto g
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eM
	if eM != 0 {
		ag = f
		aC = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	ag = f
	aC = h
	goto g
aM:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto I
	}
	fh = m.G11
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = m.Env.PyErr_GivenExceptionMatches(m, bI, fi)
	a = m.M
	if fj != 0 {
		goto aX
	}
	f = b
	h = 308
	goto b
I:
	bJ = Fn1378(m, bb)
	a = m.M
	if bJ != 0 {
		z = bJ
		goto F
	}
	f = b
	h = 308
	goto b
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
J:
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
	f = b
	h = eK
	goto b
t:
	eH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eH {
		f = b
		h = aB
		goto b
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eI
	if eI != 0 {
		f = b
		h = aB
		goto b
	}
	eJ = aA
	eK = aB
	goto J
d:
	if ae == 0 {
		f = b
		h = af
		goto b
	}
	aA = ae
	aB = af
	goto t
h:
	eF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eF {
		ae = ab
		af = ad
		goto d
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eG
	if eG != 0 {
		ae = ab
		af = ad
		goto d
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	ae = ab
	af = ad
	goto d
m:
	if ay == 0 {
		f = b
		h = az
		goto b
	}
	ab = 0
	ac = ay
	ad = az
	goto h
c:
	eD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eD {
		ay = k
		az = l
		goto m
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eE
	if eE != 0 {
		ay = k
		az = l
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ay = k
	az = l
	goto m
K:
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if b0 == 0 {
		goto aY
	}
	if 1073741823 < K {
		goto L
	}
	b1 = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b1
	if b1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	fx = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[135])))
	fy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(fy)+72))
	if b3 == 0 {
		goto aZ
	}
	fz = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, g, b2)
	a = m.M
	B = fz
a0:
	if B != 0 {
		goto a1
	}
	f = b
	h = 312
	goto b
aN:
	if aJ <= 1073741823 {
		goto a2
	}
	f = b
	h = 308
	goto b
aO:
	fl = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[136])))
	fm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(fm)+72))
	if bO == 0 {
		goto a3
	}
	fn = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, g, bN)
	a = m.M
	A = fn
a4:
	if A != 0 {
		goto a5
	}
	f = b
	h = 311
	goto b
a3:
	fo = m.Env.PyObject_GetAttr(m, g, bN)
	a = m.M
	A = fo
	goto a4
a5:
	fp = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[136])))
	fq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	if bQ == 0 {
		goto a6
	}
	fr = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, e, bP)
	a = m.M
	J = fr
a7:
	bR = 0
	bS = 311
	if J == bR {
		j = A
		k = bR
		l = bS
		goto c
	}
	n = Fn1540(m, A, J)
	a = m.M
	if n != 0 {
		goto a8
	}
	j = A
	k = J
	l = bS
	goto c
a6:
	fs = m.Env.PyObject_GetAttr(m, e, bP)
	a = m.M
	J = fs
	goto a7
a8:
	bT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bT {
		goto M
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bU
	if bU != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
M:
	bV = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bV {
		goto N
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bW
	if bW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
N:
	ft = m.G31
	if n == ft {
		goto O
	}
	fu = m.G30
	if n == fu {
		goto O
	}
	fv = m.G5
	if n != fv {
		goto a9
	}
O:
	fw = m.G31
	b0 = base.B2i32(n == fw)
	goto K
a9:
	bX = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= bX {
		b0 = bX
		goto K
	}
	ae = n
	af = 311
	goto d
a2:
	bY = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bY
	bZ = 308
	if bY != 0 {
		f = b
		h = bZ
		goto b
	}
	eJ = z
	eK = bZ
	goto J
a1:
	fB = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[135])))
	fC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(fC)+72))
	if b5 == 0 {
		goto ba
	}
	fD = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, e, b4)
	a = m.M
	L = fD
bb:
	if L != 0 {
		goto bc
	}
	aA = B
	aB = 312
	goto t
aY:
	if 1073741823 < K {
		d = n
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = K + 1
	if K == 1073741823 {
		d = n
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	if K != 0 {
		d = n
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	d = n
	c = b
	goto a
aZ:
	fA = m.Env.PyObject_GetAttr(m, g, b2)
	a = m.M
	B = fA
	goto a0
ba:
	fE = m.Env.PyObject_GetAttr(m, e, b4)
	a = m.M
	L = fE
	goto bb
bc:
	o = Fn1540(m, B, L)
	a = m.M
	if o == 0 {
		ab = B
		ac = L
		ad = 312
		goto h
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b6 {
		goto P
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b7
	if b7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
P:
	b8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b8 {
		goto Q
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b9
	if b9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Q:
	fF = m.G31
	if o == fF {
		goto R
	}
	fG = m.G30
	if o == fG {
		goto R
	}
	fH = m.G5
	if o != fH {
		goto bd
	}
R:
	fI = m.G31
	cc = base.B2i32(o == fI)
be:
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if cc == 0 {
		goto bf
	}
	if 1073741823 < N {
		goto S
	}
	cd = N + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cd
	if cd != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
S:
	fJ = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[137])))
	fK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(fK)+72))
	if cf == 0 {
		goto bg
	}
	fL = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, g, ce)
	a = m.M
	O = fL
bh:
	if O != 0 {
		goto bi
	}
	f = b
	h = 315
	goto b
bd:
	ca = 0
	cb = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if ca <= cb {
		cc = cb
		goto be
	}
	j = o
	k = ca
	l = 312
	goto c
bi:
	fN = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[137])))
	fO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fO)+72))
	if ch == 0 {
		goto bj
	}
	fP = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, e, cg)
	a = m.M
	aj = fP
bk:
	if aj != 0 {
		goto bl
	}
	j = O
	k = 0
	l = 315
	goto c
bf:
	if N <= 1073741823 {
		goto bm
	}
	d = o
	c = b
	goto a
bg:
	fM = m.Env.PyObject_GetAttr(m, g, ce)
	a = m.M
	O = fM
	goto bh
bm:
	*(*int32)(unsafe.Add(a, uint32(o))) = N + 1
	if N == 1073741823 {
		d = o
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	if N != 0 {
		d = o
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	d = o
	c = b
	goto a
bj:
	fQ = m.Env.PyObject_GetAttr(m, e, cg)
	a = m.M
	aj = fQ
	goto bk
bl:
	ci = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ci {
		goto T
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cj
	if cj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
T:
	ck = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ck {
		goto U
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cl
	if cl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
U:
	if O == aj {
		goto bn
	}
	cm = m.G30
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < cn {
		d = cm
		c = b
		goto a
	}
	co = m.G30
	*(*int32)(unsafe.Add(a, uint32(co))) = cn + 1
	d = co
	c = b
	goto a
bn:
	fR = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[138])))
	fS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(fS)+72))
	if cq == 0 {
		goto bo
	}
	fT = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, g, cp)
	a = m.M
	C = fT
bp:
	if C != 0 {
		goto bq
	}
	f = b
	h = 316
	goto b
bo:
	fU = m.Env.PyObject_GetAttr(m, g, cp)
	a = m.M
	C = fU
	goto bp
bq:
	fV = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[138])))
	fW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if cs == 0 {
		goto br
	}
	fX = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, e, cr)
	a = m.M
	P = fX
bs:
	if P != 0 {
		goto bt
	}
	ab = 0
	ac = C
	ad = 316
	goto h
br:
	fY = m.Env.PyObject_GetAttr(m, e, cr)
	a = m.M
	P = fY
	goto bs
bt:
	p = Fn1540(m, C, P)
	a = m.M
	if p == 0 {
		j = P
		k = C
		l = 316
		goto c
	}
	ct = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ct {
		goto V
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cu
	if cu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
V:
	cv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cv {
		goto W
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cw
	if cw != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
W:
	fZ = m.G31
	if p == fZ {
		goto X
	}
	f0 = m.G30
	if p == f0 {
		goto X
	}
	f1 = m.G5
	if p != f1 {
		goto bu
	}
X:
	f2 = m.G31
	cy = base.B2i32(p == f2)
bv:
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if cy == 0 {
		goto bw
	}
	if 1073741823 < Q {
		goto Y
	}
	cz = Q + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cz
	if cz != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	f3 = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[139])))
	f4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(f4)+72))
	if cB == 0 {
		goto bx
	}
	f5 = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, g, cA)
	a = m.M
	ak = f5
by:
	cC = 321
	if ak == 0 {
		f = b
		h = cC
		goto b
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+84))
	cD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cD {
		goto Z
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cE
	if cE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
Z:
	if f8&536870912 == 0 {
		goto aa
	}
	f9 = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[139])))
	ga = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(ga)+72))
	if cG == 0 {
		goto bz
	}
	gb = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, e, cF)
	a = m.M
	al = gb
bA:
	if al == 0 {
		f = b
		h = cC
		goto b
	}
	gd = *(*int32)(unsafe.Add(a, uint32(al)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+84))
	cH = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cH {
		goto ab
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cI
	if cI != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ab:
	if ge&536870912 == 0 {
		goto aa
	}
	s = m.Env.PyDict_New(m)
	a = m.M
	if s != 0 {
		goto bB
	}
	f = b
	h = 319
	goto b
bu:
	cx = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= cx {
		cy = cx
		goto bv
	}
	ae = p
	af = 316
	goto d
ac:
	if aw == 0 {
		goto u
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ez {
		goto u
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eA
	if eA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
u:
	if ax == 0 {
		goto v
	}
	eB = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eB {
		goto v
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eC
	if eC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
v:
	j = s
	k = R
	l = at
	goto c
ad:
	aw = bi
	ax = bh
	goto ac
n:
	Fn1344(m, aS)
	a = m.M
	Fn1344(m, aT)
	a = m.M
	j = s
	k = F
	l = 320
	goto c
ae:
	aS = bn
	aT = bm
	goto n
w:
	g2 = m.G31
	if i == g2 {
		goto af
	}
	g3 = m.G30
	if i == g3 {
		goto af
	}
	g4 = m.G5
	if i != g4 {
		goto bC
	}
af:
	g5 = m.G31
	dv = base.B2i32(i == g5)
bD:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if dv == 0 {
		goto bE
	}
	if 1073741823 < W {
		goto ag
	}
	dw = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dw
	if dw != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	g6 = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[140])))
	g7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(g7)+72))
	if dy == 0 {
		goto bF
	}
	g8 = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, g, dx)
	a = m.M
	H = g8
bG:
	if H != 0 {
		goto bH
	}
	f = b
	h = 324
	goto b
aa:
	gS = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[139])))
	gT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(gT)+72))
	if dm == 0 {
		goto bI
	}
	gU = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, g, dl)
	a = m.M
	V = gU
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = V
	if V != 0 {
		goto bK
	}
	ag = b
	aC = 322
	goto g
bz:
	gc = m.Env.PyObject_GetAttr(m, e, cF)
	a = m.M
	al = gc
	goto bA
bw:
	if 1073741823 < Q {
		d = p
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Q + 1
	if Q == 1073741823 {
		d = p
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Q
	if Q != 0 {
		d = p
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	d = p
	c = b
	goto a
bx:
	f6 = m.Env.PyObject_GetAttr(m, g, cA)
	a = m.M
	ak = f6
	goto by
bB:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cJ
	gf = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[139])))
	gg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(gg)+72))
	if cL == cJ {
		goto bL
	}
	gh = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, g, cK)
	a = m.M
	r = gh
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = r
	aL = 0
	at = 319
	if r == aL {
		j = s
		k = aL
		l = at
		goto c
	}
	gj = m.G5
	if r != gj {
		goto bN
	}
	cM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cM + 20833
	gk = m.G4
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_Format(m, gl, cM+98539, b)
	a = m.M
	j = s
	k = aL
	l = at
	goto c
bL:
	gi = m.Env.PyObject_GetAttr(m, g, cK)
	a = m.M
	r = gi
	goto bM
bN:
	bc = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gn = m.G9
	gp = m.G1
	if bc == gn {
		goto bO
	}
	cN = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[141])))
	cO = m.G28
	gq = base.B2i32(bc == cO)
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gq
	if bc == cO {
		goto ah
	}
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bd
	if cN == bd {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = r
	D = m.Env.PyObject_VectorcallMethod(m, cN, b+96, int32(-2147483647), int32(0))
	a = m.M
	if D != 0 {
		goto bQ
	}
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cP
	j = s
	k = cP
	l = at
	goto c
x:
	cW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cW {
		goto ai
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cX
	if cX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ai:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aM
	S = aM
	T = aM
	cY = bg
bR:
	gv = *(*int32)(unsafe.Add(a, uint32(b)+136))
	gw = Fn1514(m, R, gv, b+140, b+124, b+128, cY)
	a = m.M
	switch gw + 1 {
	case 0:
		aw = S
		ax = T
		goto ac
	case 1:
		goto bS
	default:
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if T == 0 {
		goto y
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cZ {
		goto y
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c0
	if c0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
y:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if S == 0 {
		goto z
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c1 {
		goto z
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c2
	if c2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bi
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bj
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[142])))
	an = Fn1367(m, gy, b+100, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = an
	if an == bj {
		goto ad
	}
	gz = m.Env.PyDict_SetItem(m, s, bh, an)
	a = m.M
	if gz != 0 {
		goto ad
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c3 {
		goto aj
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c4
	if c4 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	gA = *(*int32)(unsafe.Add(a, uint32(b)+132))
	S = bi
	T = bh
	cY = gA
	goto bR
e:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = E
	if E == 0 {
		j = s
		k = aL
		l = at
		goto c
	}
	R = E
	bg = am
	goto x
bP:
	gu = m.Env.PyObject_GetIter(m, r)
	a = m.M
	E = gu
	am = bd
	goto e
bQ:
	cS = 0
	cT = *(*int32)(unsafe.Add(a, uint32(D)+4))
	gs = m.G21
	if cT != gs {
		goto bT
	}
	R = D
	bg = cS
	goto x
ah:
	gr = m.Env.PyDict_Size(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gr
	cQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cQ {
		E = r
		am = 1
		goto e
	}
	cR = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = cQ + cR
	E = r
	am = cR
	goto e
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 1
	goto ah
bT:
	gt = m.G20
	if cT == gt {
		R = D
		bg = cS
		goto x
	}
	be = m.Env.PyObject_GetIter(m, D)
	a = m.M
	bf = 0
	cU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cU {
		E = be
		am = bf
		goto e
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cV
	if cV != 0 {
		E = be
		am = bf
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	E = be
	am = bf
	goto e
bS:
	c5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c5 {
		goto ak
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c6
	if c6 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ak:
	Fn1344(m, S)
	a = m.M
	Fn1344(m, T)
	a = m.M
	F = m.Env.PyDict_New(m)
	a = m.M
	if F != 0 {
		goto bU
	}
	bl = 0
al:
	aS = bl
	aT = 0
	goto n
bV:
	aN = 0
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[141])))
	U = Fn1524(m, G, aN, gK, b+140, b+132)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = U
	if U == aN {
		aS = aN
		aT = aN
		goto n
	}
	db = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < db {
		goto am
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dc
	if dc != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
am:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aO
	gL = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn1344(m, gL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = U
	gM = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aP = aO
	aQ = aO
bW:
	gN = *(*int32)(unsafe.Add(a, uint32(b)+140))
	gO = Fn1514(m, U, gN, b+136, b+120, b+124, gM)
	a = m.M
	switch gO + 1 {
	case 0:
		aS = aP
		aT = aQ
		goto n
	case 1:
		goto bX
	default:
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn1344(m, aQ)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn1344(m, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bn
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bo
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[142])))
	ao = Fn1367(m, gQ, b+100, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	if ao == bo {
		goto ae
	}
	gR = m.Env.PyDict_SetItem(m, F, bm, ao)
	a = m.M
	if gR != 0 {
		goto ae
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dd {
		goto an
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = de
	if de != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	aP = bn
	aQ = bm
	goto bW
bU:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c7
	gB = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[139])))
	gC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(gC)+72))
	if c9 == c7 {
		goto bY
	}
	gD = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, e, c8)
	a = m.M
	G = gD
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = G
	bk = 0
	if G == bk {
		bl = bk
		goto al
	}
	gF = m.G5
	if G != gF {
		goto bV
	}
	da = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = da + 20833
	gG = m.G4
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = m.Env.PyErr_Format(m, gH, da+98539, b+16)
	a = m.M
	bl = bk
	goto al
bY:
	gE = m.Env.PyObject_GetAttr(m, e, c8)
	a = m.M
	G = gE
	goto bZ
bX:
	df = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < df {
		goto ao
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dg
	if dg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ao:
	Fn1344(m, aP)
	a = m.M
	Fn1344(m, aQ)
	a = m.M
	bp = m.Env.PyObject_RichCompare(m, s, F, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bp
	if bp == 0 {
		j = s
		k = F
		l = 320
		goto c
	}
	dh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dh {
		goto ap
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = di
	if di != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ap:
	dj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dj {
		goto aq
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dk
	if dk != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	i = bp
	goto w
bI:
	gV = m.Env.PyObject_GetAttr(m, g, dl)
	a = m.M
	V = gV
	goto bJ
bK:
	gW = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[139])))
	gX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	do = *(*int32)(unsafe.Add(a, uint32(gX)+72))
	if do == 0 {
		goto b0
	}
	gY = m.T0[do].(func(*base.Module, int32, int32) int32)(m, e, dn)
	a = m.M
	ap = gY
b1:
	if ap != 0 {
		goto b2
	}
	f = b
	h = 322
	goto b
b0:
	gZ = m.Env.PyObject_GetAttr(m, e, dn)
	a = m.M
	ap = gZ
	goto b1
b2:
	dp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dp {
		goto ar
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dq
	if dq != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	dr = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dr {
		goto as
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ds
	if ds != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
as:
	g0 = m.G30
	g1 = m.G31
	if V == ap {
		goto b3
	}
	au = g0
b4:
	dt = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dt {
		i = au
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dt + 1
	i = au
	goto w
b3:
	au = g1
	goto b4
bC:
	du = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= du {
		dv = du
		goto bD
	}
	ae = i
	af = 319
	goto d
bH:
	ha = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[140])))
	hb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(hb)+72))
	if dA == 0 {
		goto b5
	}
	hc = m.T0[dA].(func(*base.Module, int32, int32) int32)(m, e, dz)
	a = m.M
	X = hc
b6:
	if X != 0 {
		goto b7
	}
	aA = H
	aB = 324
	goto t
bE:
	if 1073741823 < W {
		d = i
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = W + 1
	if W == 1073741823 {
		d = i
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		d = i
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = i
	c = b
	goto a
bF:
	g9 = m.Env.PyObject_GetAttr(m, g, dx)
	a = m.M
	H = g9
	goto bG
b5:
	hd = m.Env.PyObject_GetAttr(m, e, dz)
	a = m.M
	X = hd
	goto b6
b7:
	q = Fn1540(m, H, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = q
	if q == 0 {
		ab = H
		ac = X
		ad = 324
		goto h
	}
	dB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dB {
		goto at
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dC
	if dC != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
at:
	dD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dD {
		goto au
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dE
	if dE != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
au:
	he = m.G31
	if q == he {
		goto av
	}
	hf = m.G30
	if q == hf {
		goto av
	}
	hg = m.G5
	if q != hg {
		goto b8
	}
av:
	hh = m.G31
	dG = base.B2i32(q == hh)
b9:
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if dG == 0 {
		goto ca
	}
	if 1073741823 < Y {
		goto aw
	}
	dH = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dH
	if dH != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aw:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dI
	hi = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[143])))
	hj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(hj)+72))
	if dK == dI {
		goto cb
	}
	hk = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, g, dJ)
	a = m.M
	u = hk
cc:
	bq = 326
	if u == 0 {
		f = b
		h = bq
		goto b
	}
	hm = m.G31
	if u == hm {
		goto ax
	}
	hn = m.G30
	if u == hn {
		goto ax
	}
	ho = m.G5
	if u != ho {
		goto cd
	}
ax:
	hp = m.G31
	dM = base.B2i32(u == hp)
ce:
	dN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dN {
		goto ay
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dO
	if dO != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ay:
	if dM == 0 {
		goto cf
	}
	hq = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[143])))
	hr = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(hr)+72))
	if dQ == 0 {
		goto cg
	}
	hs = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, g, dP)
	a = m.M
	v = hs
ch:
	if v == 0 {
		f = b
		h = bq
		goto b
	}
	dR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dR {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dR + 1
ci:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dS
	hu = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v
	aq = m.Env.PyObject_VectorcallMethod(m, hv, b+96, int32(-2147483647), dS)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dT {
		goto A
	}
	br = dT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = br
	if br != 0 {
		dV = br
		goto cj
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dU {
		goto A
	}
	dV = dU
cj:
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dW
	if dW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	if aq == 0 {
		f = b
		h = bq
		goto b
	}
	I = m.Env.PySequence_List(m, aq)
	a = m.M
	if I == 0 {
		ey = aq
		goto az
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dX {
		goto aA
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dY
	if dY != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aA:
	bs = 0
	dZ = 326
	hw = m.Env.PyList_Sort(m, I)
	a = m.M
	if hw < bs {
		j = I
		k = bs
		l = dZ
		goto c
	}
	aR = m.Env.PyList_AsTuple(m, I)
	a = m.M
	if aR == 0 {
		j = I
		k = bs
		l = dZ
		goto c
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d0 {
		x = aR
		goto o
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d1
	if d1 != 0 {
		x = aR
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	x = aR
o:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = x
	hx = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[143])))
	hy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(hy)+72))
	if d6 == 0 {
		goto ck
	}
	hz = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, e, d5)
	a = m.M
	w = hz
cl:
	bt = 327
	if w == 0 {
		f = b
		h = bt
		goto b
	}
	hB = m.G31
	if w == hB {
		goto aB
	}
	hC = m.G30
	if w == hC {
		goto aB
	}
	hD = m.G5
	if w != hD {
		goto cm
	}
aB:
	hE = m.G31
	d9 = base.B2i32(w == hE)
cn:
	ea = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ea {
		goto aC
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eb
	if eb != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aC:
	if d9 == 0 {
		goto co
	}
	hF = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[143])))
	hG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(hG)+72))
	if ed == 0 {
		goto cp
	}
	hH = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, e, ec)
	a = m.M
	t = hH
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = t
	if t == 0 {
		f = b
		h = bt
		goto b
	}
	ee = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ee {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ee + 1
cr:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ef
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	ar = m.Env.PyObject_VectorcallMethod(m, hK, b+96, int32(-2147483647), ef)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eg {
		goto B
	}
	bu = eg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bu
	if bu != 0 {
		ei = bu
		goto cs
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eh {
		goto B
	}
	ei = eh
cs:
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ej
	if ej != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ek
	if ar == ek {
		f = b
		h = bt
		goto b
	}
	Z = m.Env.PySequence_List(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Z
	if Z != 0 {
		goto ct
	}
	j = ar
	k = 0
	l = 327
	goto c
b8:
	dF = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= dF {
		dG = dF
		goto b9
	}
	f = b
	h = 324
	goto b
cd:
	dL = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if 0 <= dL {
		dM = dL
		goto ce
	}
	ay = u
	az = 326
	goto m
ca:
	if Y <= 1073741823 {
		goto cu
	}
	d = q
	c = b
	goto a
cb:
	hl = m.Env.PyObject_GetAttr(m, g, dJ)
	a = m.M
	u = hl
	goto cc
cu:
	*(*int32)(unsafe.Add(a, uint32(q))) = Y + 1
	if Y == 1073741823 {
		d = q
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	if Y != 0 {
		d = q
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = q
	c = b
	goto a
az:
	ab = 0
	ac = ey
	ad = 326
	goto h
cf:
	d2 = m.G5
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < d3 {
		x = d2
		goto o
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = d3 + 1
	x = d4
	goto o
cg:
	ht = m.Env.PyObject_GetAttr(m, g, dP)
	a = m.M
	v = ht
	goto ch
ck:
	hA = m.Env.PyObject_GetAttr(m, e, d5)
	a = m.M
	w = hA
	goto cl
cm:
	d7 = 0
	d8 = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if d7 <= d8 {
		d9 = d8
		goto cn
	}
	j = w
	k = d7
	l = 327
	goto c
C:
	y = Fn1540(m, x, aa)
	a = m.M
	if y == 0 {
		ey = aa
		goto az
	}
	eu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eu {
		goto aD
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ev
	if ev != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aD:
	ew = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ew {
		goto aE
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ex
	if ex != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aE:
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		d = y
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = av + 1
	if av == 1073741823 {
		d = y
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = av
	if av != 0 {
		d = y
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	d = y
	c = b
	goto a
co:
	er = m.G5
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < es {
		aa = er
		goto C
	}
	et = m.G5
	*(*int32)(unsafe.Add(a, uint32(et))) = es + 1
	aa = et
	goto C
cp:
	hI = m.Env.PyObject_GetAttr(m, e, ec)
	a = m.M
	t = hI
	goto cq
ct:
	el = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < el {
		goto aF
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = em
	if em != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aF:
	en = 327
	hL = m.Env.PyList_Sort(m, Z)
	a = m.M
	if hL < 0 {
		f = b
		h = en
		goto b
	}
	eo = m.Env.PyList_AsTuple(m, Z)
	a = m.M
	if eo == 0 {
		f = b
		h = en
		goto b
	}
	ep = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ep {
		goto aG
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eq
	if eq != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	aa = eo
	goto C
}
func Fn7648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b7, hG, b, da, b8, b9, db, ca, dc, cb, dd, cc, hH, hI, de, hJ int32
	var df, hK, dg, bD, hL, cd, hM, bE, dh, ce, cf, di, cg, dj, hN, dk int32
	var hO, dl, a0, hP, dm, dn, hQ, hR, hS, a1, w, k, do, hT, hU, ch int32
	var bF, dp, dq, dr, ds, hV, dt, hW, du, hX, hY, C, dv, hZ, h0, h1 int32
	var h2, dw, dx, dy, dz, dA, h3, dB, h4, dC, h5, h6, D, h7, h8, h9 int32
	var ia, dD, dE, dF, dG, dH, ib, dI, ic, dJ, id, ie, ao, dK, ig, dL int32
	var ih, dM, ii, ij, x, bG, dN, ik, il, dO, dP, dQ, dR, ci, bH, im int32
	var dS, a2, in, cj, bI, bJ, bK, dT, bL, c, a3, a4, n, o, p, q int32
	var r, s, I, io, ip, dU, iq, ck, dV, cl, dW, dX, cm, cn, dY, dZ int32
	var ir, is, it, ap, d0, d1, g, bM, d2, iu, iv, d3, d4, bN, d5, iw int32
	var co, bO, d6, ix, d7, cp, d8, d9, a5, iy, iz, iA, iB, cq, ea, eb int32
	var ec, iC, iD, iE, bP, ed, bQ, ee, cr, ef, eg, eh, ei, cs, a6, a7 int32
	var a8, ej, ek, y, el, em, iF, iG, bR, a9, en, iH, aq, iI, ba, eo int32
	var iJ, iK, ep, eq, er, es, et, eu, d, l, h, ev, ew, ex, ey, ez int32
	var eA, ct, iL, Y, bb, eB, bc, u, cu, iM, eC, eD, eE, j, E, e int32
	var f, eF, iN, iO, iP, eG, eH, eI, iQ, iR, ar, cv, eJ, eK, eL, iS int32
	var iT, iU, iV, iW, iX, iY, iZ, eM, eN, eO, eP, i0, as, i, eQ, eR int32
	var i1, eS, eT, i2, i3, i4, eU, i5, eV, cw, i6, cx, eW, i7, i8, bd int32
	var eX, eY, cy, i9, eZ, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk int32
	var bS, t, jl, e0, jm, jn, e1, jo, jp, jq, jr, A, Z, e2, js, cz int32
	var jt, be, e3, e4, ju, jv, jw, e5, J, jx, e6, jy, e7, jz, jA, bT int32
	var e8, e9, B, fa, jB, fb, jC, jD, fc, jE, jF, jG, jH, fd, z, fe int32
	var ff, fg, fh, cA, jI, fi, fj, jJ, jK, jL, jM, jN, jO, jP, jQ, jR int32
	var jS, jT, bU, fk, jU, bV, cB, fl, G, jV, jW, fm, jX, jY, cC, fn int32
	var fo, fp, fq, bf, fr, fs, ft, fu, fv, fw, fx, v, fy, fz, jZ, cD int32
	var j0, bg, fA, fB, j1, j2, j3, fC, F, fD, j4, cE, j5, bh, fE, fF int32
	var j6, j7, j8, fG, aa, j9, fH, ka, fI, kb, kc, at, kd, ke, cF, cG int32
	var fJ, fK, fL, fM, bi, fN, fO, au, cH, kf, fP, kg, kh, fQ, bj, fR int32
	var fS, fT, fU, fV, fW, fX, fY, ki, kj, kk, bW, fZ, f0, f1, f2, f3 int32
	var f4, f5, bX, cI, cJ, cK, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf int32
	var gg, gh, gi, gj, gk, gl, cL, cM, cN, cO, cP, cQ, cR, cS, gm, gn int32
	var gp, gq, gr, gs, cT, cU, cV, gt, gu, kl, km, kn, ko, kp, gv, gw int32
	var gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, av, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR int32
	var gS, gT, L, N, H, O, P, Q, R, S, T, U, V, W, X, gU int32
	var gV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, gW, gX, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, gY, gZ, g0, g1 int32
	var g2, g3, g4, g5, g6, g7, g8, g9, aK, bu, bv, bw, bx, by, bz, ha int32
	var hb, hc, bY, bZ, bA, aL, aM, aN, aO, aP, aQ, aR, aS, hd, aT, aU int32
	var K, aV, aW, aX, aY, aZ, he, hf, hg, hh, hi, hj, hk, hl, hm, hn int32
	var ho, hp, b0, hq, hr, b1, hs, ht, b2, hu, hv, hw, b3, kq, kr, ks int32
	var b4, hx, hy, b5, hz, hA, b6, hB, hC, hD, bB, bC int32
	var kt, ku, kv, kw, hE, hF int64
	var kx, ky float64
	_, _, _, _, _, _ = hP, hS, iB, iE, kp, ks
	b7 = 0
	hG = m.G0
	b = hG - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	da = m.G1
	kt = *(*int64)(unsafe.Add(a, uint32(da)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(da)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ku
	if l3 == b7 {
		goto T
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b8 < 0 {
		goto o
	}
	if b8 == 0 {
		goto T
	}
	switch l2 {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto a2
	default:
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a0 + 41409
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a0 + 24710
	hP = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto a4
	}
	dm = a0 + 5792
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dm
	if l2 < 2 {
		goto a6
	}
	dn = 3
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dn
	hQ = m.G10
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = m.Env.PyErr_Format(m, hR, a0+98279, b)
	a = m.M
g:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if b5 == 0 {
		goto p
	}
	hz = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < hz {
		goto p
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = hA
	if hA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
p:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if b6 == 0 {
		goto q
	}
	hB = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < hB {
		goto q
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = hC
	if hC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
q:
	hD = m.G1
	Fn7465(m, hD+41395, 464, hD+1473)
	a = m.M
	bB = 0
	bC = b
h:
	m.G0 = bC + 192
	return bB
o:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b4 == 0 {
		goto g
	}
	hx = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < hx {
		goto g
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = hy
	if hy != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	goto g
X:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = hw
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	b3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b3 + 41409
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b3 + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b3 + 24710
	kq = m.G10
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = m.Env.PyErr_Format(m, kr, b3+98279, b+80)
	a = m.M
	goto o
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	k = *(*int32)(unsafe.Add(a, uint32(b)+112))
	do = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < do {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = do + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = w
	hT = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = k
	ch = 0
	bF = m.Env.PyObject_VectorcallMethod(m, hU, b+128, int32(-2147483645), ch)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dp {
		goto Y
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dq
	if dq != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Y:
	if bF != 0 {
		goto a9
	}
	bY = ch
	bZ = 465
r:
	bA = 0
	aL = bA
	aM = b
	aN = bA
	aO = bY
	aP = bZ
	aQ = bA
	aR = bA
	aS = bA
d:
	hd = m.G1
	Fn7465(m, hd+41395, aP, hd+1473)
	a = m.M
	aT = aL
	aU = 0
	K = aM
	aV = aN
	aW = aO
	aX = aQ
	aY = aR
	aZ = aS
Z:
	if aT == 0 {
		goto s
	}
	he = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < he {
		goto s
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hf
	if hf != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
s:
	if aZ == 0 {
		goto t
	}
	hg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hg {
		goto t
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hh
	if hh != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
t:
	if aY == 0 {
		goto u
	}
	hi = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hi {
		goto u
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hj
	if hj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
u:
	if aX == 0 {
		goto v
	}
	hk = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hk {
		goto v
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hl
	if hl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
v:
	if aV == 0 {
		goto w
	}
	hm = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hm {
		goto w
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hn
	if hn != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
w:
	if aW == 0 {
		goto x
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ho {
		goto x
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = hp
	if hp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
x:
	b0 = *(*int32)(unsafe.Add(a, uint32(K)+112))
	if b0 == 0 {
		goto y
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hq {
		goto y
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = hr
	if hr != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
y:
	b1 = *(*int32)(unsafe.Add(a, uint32(K)+116))
	if b1 == 0 {
		goto z
	}
	hs = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hs {
		goto z
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ht
	if ht != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
z:
	b2 = *(*int32)(unsafe.Add(a, uint32(K)+120))
	if b2 == 0 {
		bB = aU
		bC = K
		goto h
	}
	hu = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hu {
		bB = aU
		bC = K
		goto h
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hv
	if hv != 0 {
		bB = aU
		bC = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	bB = aU
	bC = K
	goto h
T:
	switch l2 + -2 {
	case 0:
		ce = b7
		goto aa
	case 1:
		goto ba
	default:
		goto a3
	}
U:
	cc = 0
	hH = m.G1
	hI = Fn7598(m, l3, l1+l2<<2, b+128, cc, b+112, l2, b8, hH+41409, cc)
	a = m.M
	if hI < cc {
		goto o
	}
	de = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if de != 0 {
		bD = de
		goto bb
	}
	hJ = m.G30
	df = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < df {
		goto bc
	}
	hK = m.G30
	*(*int32)(unsafe.Add(a, uint32(hK))) = df + 1
bc:
	dg = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dg
	bD = dg
bb:
	if 1 < uint32(l2) {
		a1 = bD
		goto c
	}
	hL = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if hL == 0 {
		hw = l2
		goto X
	}
	cd = l2 + 1
	if cd == 2 {
		a1 = bD
		goto c
	}
	hM = *(*int32)(unsafe.Add(a, uint32(b+112+cd<<2)))
	if hM == 0 {
		hw = cd
		goto X
	}
	a1 = bD
	goto c
V:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)))
	dd = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < dd {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = dd + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cb
	goto U
W:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < dc {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = dc + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ca
	goto V
a2:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	db = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < db {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = db + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b9
	goto W
aa:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	di = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < di {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = di + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(l1)))
	dj = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < dj {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = dj + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cg
	if ce != 0 {
		a1 = ce
		goto c
	}
	hN = m.G30
	dk = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < dk {
		goto bi
	}
	hO = m.G30
	*(*int32)(unsafe.Add(a, uint32(hO))) = dk + 1
bi:
	dl = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dl
	a1 = dl
	goto c
ba:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dh {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dh + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bE
	ce = bE
	goto aa
a4:
	dm = a0 + 6863
	goto a5
a6:
	dn = 2
	goto a7
a9:
	dr = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dr {
		goto ab
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = ds
	if ds != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
ab:
	hV = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[147])))
	hW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	du = *(*int32)(unsafe.Add(a, uint32(hW)+72))
	if du == 0 {
		goto bk
	}
	hX = m.T0[du].(func(*base.Module, int32, int32) int32)(m, k, dt)
	a = m.M
	C = hX
bl:
	dv = 466
	if C == 0 {
		bY = ch
		bZ = dv
		goto r
	}
	hZ = m.G31
	if C == hZ {
		goto ac
	}
	h0 = m.G30
	if C == h0 {
		goto ac
	}
	h1 = m.G5
	if C != h1 {
		goto bm
	}
ac:
	h2 = m.G31
	dy = base.B2i32(C == h2)
bn:
	dz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dz {
		goto ad
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dA
	if dA != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ad:
	if dy == 0 {
		goto ae
	}
	h3 = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[148])))
	h4 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(h4)+72))
	if dC == 0 {
		goto bo
	}
	h5 = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, w, dB)
	a = m.M
	D = h5
bp:
	if D != 0 {
		goto bq
	}
	bY = 0
	bZ = dv
	goto r
bk:
	hY = m.Env.PyObject_GetAttr(m, k, dt)
	a = m.M
	C = hY
	goto bl
i:
	ha = m.G5
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < hb {
		aT = bu
		aU = ha
		K = b
		aV = bv
		aW = bw
		aX = bx
		aY = by
		aZ = bz
		goto Z
	}
	hc = m.G5
	*(*int32)(unsafe.Add(a, uint32(hc))) = hb + 1
	aT = bu
	aU = hc
	K = b
	aV = bv
	aW = bw
	aX = bx
	aY = by
	aZ = bz
	goto Z
ae:
	aK = 0
	bu = aK
	bv = aK
	bw = aK
	bx = aK
	by = aK
	bz = aK
	goto i
j:
	if ac == 0 {
		goto A
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gY {
		goto A
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gZ
	if gZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
A:
	if an == 0 {
		goto B
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < g0 {
		goto B
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = g1
	if g1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
B:
	if am == 0 {
		goto C
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g2 {
		goto C
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = g3
	if g3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
C:
	if al == 0 {
		goto D
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < g4 {
		goto D
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = g5
	if g5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
D:
	if ad == 0 {
		goto E
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < g6 {
		goto E
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = g7
	if g7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
E:
	if ae == 0 {
		aL = ab
		aM = b
		aN = af
		aO = ag
		aP = ah
		aQ = ai
		aR = aj
		aS = ak
		goto d
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < g8 {
		aL = ab
		aM = b
		aN = af
		aO = ag
		aP = ah
		aQ = ai
		aR = aj
		aS = ak
		goto d
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = g9
	if g9 != 0 {
		aL = ab
		aM = b
		aN = af
		aO = ag
		aP = ah
		aQ = ai
		aR = aj
		aS = ak
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	aL = ab
	aM = b
	aN = af
	aO = ag
	aP = ah
	aQ = ai
	aR = aj
	aS = ak
	goto d
k:
	gW = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gW {
		ab = aw
		ac = ax
		ad = ay
		ae = az
		af = aA
		ag = aB
		ah = aC
		ai = aD
		aj = aE
		ak = aF
		al = aH
		am = aI
		an = aJ
		goto j
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gX
	if gX != 0 {
		ab = aw
		ac = ax
		ad = ay
		ae = az
		af = aA
		ag = aB
		ah = aC
		ai = aD
		aj = aE
		ak = aF
		al = aH
		am = aI
		an = aJ
		goto j
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	ab = aw
	ac = ax
	ad = ay
	ae = az
	af = aA
	ag = aB
	ah = aC
	ai = aD
	aj = aE
	ak = aF
	al = aH
	am = aI
	an = aJ
	goto j
af:
	if c6 == 0 {
		ab = cW
		ac = cX
		ad = cY
		ae = cZ
		af = c0
		ag = c1
		ah = c2
		ai = c3
		aj = c4
		ak = c5
		al = c7
		am = c8
		an = c9
		goto j
	}
	aw = cW
	ax = cX
	ay = cY
	az = cZ
	aA = c0
	aB = c1
	aC = c2
	aD = c3
	aE = c4
	aF = c5
	aG = c6
	aH = c7
	aI = c8
	aJ = c9
	goto k
a:
	gU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gU {
		goto ag
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gV
	if gV != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ag:
	cW = L
	cX = N
	cY = 0
	cZ = 0
	c0 = O
	c1 = P
	c2 = Q
	c3 = R
	c4 = S
	c5 = T
	c6 = U
	c7 = V
	c8 = W
	c9 = X
	goto af
ah:
	L = gI
	N = gJ
	H = gK
	O = gL
	P = gM
	Q = gN
	R = gO
	S = gP
	T = gQ
	U = gR
	V = 0
	W = gS
	X = gT
	goto a
e:
	gH = 0
	gI = bk
	gJ = bl
	gK = bm
	gL = bn
	gM = bo
	gN = bp
	gO = bq
	gP = br
	gQ = bs
	gR = bt
	gS = gH
	gT = gH
	goto ah
ai:
	av = 0
	bk = gD
	bl = av
	bm = gE
	bn = av
	bo = av
	bp = gF
	bq = av
	br = av
	bs = gG
	bt = av
	goto e
aj:
	gD = gB
	gE = gC
	gF = 466
	gG = 0
	goto ai
bm:
	dw = 0
	dx = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if dx < dw {
		gB = dw
		gC = C
		goto aj
	}
	dy = dx
	goto bn
bo:
	h6 = m.Env.PyObject_GetAttr(m, w, dB)
	a = m.M
	D = h6
	goto bp
bq:
	h7 = m.G31
	if D == h7 {
		goto ak
	}
	h8 = m.G30
	if D == h8 {
		goto ak
	}
	h9 = m.G5
	if D != h9 {
		goto br
	}
ak:
	ia = m.G31
	dF = base.B2i32(D == ia)
bs:
	dG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dG {
		goto al
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dH
	if dH != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
al:
	if dF == 0 {
		goto ae
	}
	ib = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[149])))
	ic = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(ic)+72))
	if dJ == 0 {
		goto bt
	}
	id = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, w, dI)
	a = m.M
	ao = id
bu:
	dK = 0
	if ao != 0 {
		goto bv
	}
	bY = dK
	bZ = 467
	goto r
br:
	dD = 0
	dE = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if dE < dD {
		gB = dD
		gC = D
		goto aj
	}
	dF = dE
	goto bs
bt:
	ie = m.Env.PyObject_GetAttr(m, w, dI)
	a = m.M
	ao = ie
	goto bu
bv:
	ig = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[148])))
	ih = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(ih)+72))
	if dM == 0 {
		goto bw
	}
	ii = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, w, dL)
	a = m.M
	x = ii
bx:
	if x != 0 {
		goto by
	}
	bG = 0
	aL = ao
	aM = b
	aN = bG
	aO = dK
	aP = 468
	aQ = bG
	aR = bG
	aS = bG
	goto d
bw:
	ij = m.Env.PyObject_GetAttr(m, w, dL)
	a = m.M
	x = ij
	goto bx
by:
	dN = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ik = m.G20
	if dN == ik {
		goto bz
	}
	il = m.G21
	if dN != il {
		goto bA
	}
bz:
	dO = *(*int32)(unsafe.Add(a, uint32(x)))
	if dO <= 1073741823 {
		goto bB
	}
	bL = 0
	c = x
	a3 = 0
F:
	a4 = 0
	n = ao
	o = a4
	p = a4
	q = a4
	r = a4
	s = a4
	I = bL
G:
	if a3 != 0 {
		goto bC
	}
	io = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ip = m.G20
	dU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if io != ip {
		goto bD
	}
	if dU <= I {
		goto l
	}
	iq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(iq+I<<2)))
	dV = *(*int32)(unsafe.Add(a, uint32(ck)))
	if dV < 1073741824 {
		dX = dV
		cm = ck
		goto am
	}
	cn = ck
an:
	g = cn
	bM = I + 1
bE:
	d2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iu = m.G21
	if d2 == iu {
		goto bF
	}
	iv = m.G20
	if d2 != iv {
		goto bG
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d3 != 3 {
		a5 = d3
		goto ao
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < d5 {
		co = d4
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = d5 + 1
	iw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	co = iw
bH:
	bO = *(*int32)(unsafe.Add(a, uint32(co)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < d6 {
		d7 = co
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = d6 + 1
	ix = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d7 = ix
bI:
	cp = *(*int32)(unsafe.Add(a, uint32(d7)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if d8 <= 1073741823 {
		eg = d8
		eh = bN
		ei = bO
		cs = cp
		goto ap
	}
	a6 = bN
	a7 = bO
	a8 = cp
aq:
	ej = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ej {
		d = a6
		l = a7
		h = a8
		goto m
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ek
	if ek == 0 {
		er = g
		es = a6
		et = a7
		eu = a8
		goto ar
	}
	d = a6
	l = a7
	h = a8
m:
	if s == 0 {
		goto H
	}
	ev = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ev {
		goto H
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ew
	if ew != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	if r == 0 {
		goto I
	}
	ex = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ex {
		goto I
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ey
	if ey != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	if q == 0 {
		goto J
	}
	ez = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ez {
		goto J
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eA
	if eA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ct
	iL = m.G53
	Y = Fn7449(m, iL, b+132, -2147483647, ct)
	a = m.M
	if Y != 0 {
		goto bJ
	}
	bb = 0
	aw = n
	ax = bb
	ay = bb
	az = bb
	aA = o
	aB = p
	aC = 469
	aD = h
	aE = l
	aF = d
	aG = c
	aH = ct
	aI = bb
	aJ = bb
	goto k
as:
	if 1073741823 < cj {
		bL = bI
		c = bJ
		a3 = bK
		goto F
	}
	dT = cj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dT
	if dT != 0 {
		bL = bI
		c = bJ
		a3 = bK
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	bL = bI
	c = bJ
	a3 = bK
	goto F
bA:
	dR = 468
	ci = 0
	bH = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if bH == ci {
		gD = ao
		gE = x
		gF = dR
		gG = ci
		goto ai
	}
	im = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(im)+112))
	if dS != 0 {
		goto bK
	}
	a2 = 0
	bk = ao
	bl = a2
	bm = x
	bn = a2
	bo = a2
	bp = dR
	bq = a2
	br = a2
	bs = ci
	bt = bH
	goto e
bB:
	dP = dO + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = dP
	dQ = 0
	cj = dP
	bI = dQ
	bJ = x
	bK = dQ
	goto as
bK:
	in = *(*int32)(unsafe.Add(a, uint32(x)))
	cj = in
	bI = -1
	bJ = bH
	bK = dS
	goto as
at:
	aw = n
	ax = a9
	ay = gw
	az = 0
	aA = o
	aB = p
	aC = gx
	aD = q
	aE = r
	aF = s
	aG = c
	aH = gy
	aI = gz
	aJ = gA
	goto k
K:
	gt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gt {
		goto au
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gu
	if gu != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
au:
	kl = Fn7469(m)
	a = m.M
	if kl != 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cU
	km = m.G1
	kn = m.G25
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_Format(m, ko, km+49421, b+64)
	a = m.M
bL:
	gv = 0
	gw = gv
	gx = 468
	gy = 0
	gz = gv
	gA = cV
	goto at
av:
	gs = 0
	L = gm
	N = gs
	H = gn
	O = gp
	P = gq
	Q = gr
	R = h
	S = l
	T = d
	U = c
	V = bc
	W = u
	X = gs
	goto a
L:
	cW = cL
	cX = cM
	cY = cN
	cZ = cO
	c0 = cP
	c1 = cQ
	c2 = cR
	c3 = h
	c4 = l
	c5 = d
	c6 = c
	c7 = 0
	c8 = u
	c9 = cS
	goto af
aw:
	gl = 0
	cL = gf
	cM = gg
	cN = gl
	cO = gh
	cP = gi
	cQ = gj
	cR = gk
	cS = gl
	goto L
ax:
	gf = ga
	gg = gb
	gh = 0
	gi = gc
	gj = gd
	gk = ge
	goto aw
ay:
	ga = f6
	gb = 0
	gc = f7
	gd = f8
	ge = f9
	goto ax
M:
	ga = cI
	gb = cJ
	gc = f
	gd = e
	ge = cK
	goto ax
az:
	L = i
	N = 0
	H = t
	O = f
	P = e
	Q = Z
	R = h
	S = l
	T = d
	U = c
	V = bc
	W = u
	X = A
	goto a
n:
	L = i
	N = bX
	H = t
	O = f
	P = e
	Q = Z
	R = h
	S = l
	T = d
	U = c
	V = bc
	W = u
	X = A
	goto a
N:
	gf = i
	gg = k
	gh = 0
	gi = f
	gj = v
	gk = 478
	goto aw
bM:
	f5 = 0
	cL = i
	cM = k
	cN = F
	cO = f5
	cP = f
	cQ = v
	cR = 478
	cS = f5
	goto L
l:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d0 {
		bu = n
		bv = o
		bw = p
		bx = q
		by = r
		bz = s
		goto i
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d1
	if d1 != 0 {
		bu = n
		bv = o
		bw = p
		bx = q
		by = r
		bz = s
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bu = n
	bv = o
	bw = p
	bx = q
	by = r
	bz = s
	goto i
bC:
	dY = m.T0[a3].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if dY != 0 {
		g = dY
		bM = I
		goto bE
	}
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == 0 {
		goto l
	}
	ir = m.G22
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = Fn7464(m, dZ, is)
	a = m.M
	if it != 0 {
		goto bN
	}
	ap = 0
	aw = n
	ax = ap
	ay = ap
	az = ap
	aA = o
	aB = p
	aC = 468
	aD = q
	aE = r
	aF = s
	aG = c
	aH = ap
	aI = ap
	aJ = ap
	goto k
am:
	*(*int32)(unsafe.Add(a, uint32(cm))) = dX + 1
	cn = cm
	goto an
bD:
	if dU <= I {
		goto l
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c+16+I<<2)))
	dW = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < dW {
		cn = cl
		goto an
	}
	dX = dW
	cm = cl
	goto am
bN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
ar:
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
	d = es
	l = et
	h = eu
	goto m
bO:
	el = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < el {
		goto aA
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = em
	if em != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aA:
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(iG)+112))
	a9 = m.T0[bR].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if a9 != 0 {
		goto bP
	}
	en = 0
	cT = en
	cU = iF + 24710
	cV = en
	goto K
aB:
	bk = n
	bl = 0
	bm = g
	bn = o
	bo = p
	bp = 468
	bq = q
	br = r
	bs = s
	bt = c
	goto e
bG:
	y = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if y != 0 {
		goto bO
	}
	goto aB
ap:
	*(*int32)(unsafe.Add(a, uint32(cs))) = eg + 1
	a6 = eh
	a7 = ei
	a8 = cs
	goto aq
bQ:
	bP = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ed = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ed {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = ed + 1
bR:
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ee = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ee {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ee + 1
bS:
	cr = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ef = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741824 <= ef {
		a6 = bP
		a7 = bQ
		a8 = cr
		goto aq
	}
	eg = ef
	eh = bP
	ei = bQ
	cs = cr
	goto ap
ao:
	if a5 < 4 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	iy = m.G1
	iz = m.G25
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = m.Env.PyErr_Format(m, iA, iy+98363, b+32)
	a = m.M
	goto aB
bF:
	d9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d9 == 3 {
		goto bQ
	}
	a5 = d9
	goto ao
bT:
	cq = 0
	ea = 468
	if a5 < cq {
		bk = n
		bl = cq
		bm = g
		bn = o
		bo = p
		bp = ea
		bq = q
		br = r
		bs = s
		bt = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a5
	eb = m.G1
	if a5 == 1 {
		goto bU
	}
	ec = 24710
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eb + ec
	iC = m.G25
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_Format(m, iD, eb+49421, b+48)
	a = m.M
	bk = n
	bl = cq
	bm = g
	bn = o
	bo = p
	bp = ea
	bq = q
	br = r
	bs = s
	bt = c
	goto e
bU:
	ec = 98896
	goto bV
bP:
	iH = m.G1
	aq = m.T0[bR].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if aq == 0 {
		cT = 1
		cU = iH + 98896
		cV = 0
		goto K
	}
	iI = m.G1
	ba = m.T0[bR].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if ba == 0 {
		cT = 2
		cU = iI + 24710
		cV = aq
		goto K
	}
	eo = 0
	iJ = m.T0[bR].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	iK = Fn7596(m, iJ, 3)
	a = m.M
	if !(eo <= iK) {
		gw = eo
		gx = 468
		gy = y
		gz = ba
		gA = aq
		goto at
	}
	ep = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ep {
		d = a9
		l = aq
		h = ba
		goto m
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eq
	if eq != 0 {
		d = a9
		l = aq
		h = ba
		goto m
	}
	er = y
	es = a9
	et = aq
	eu = ba
	goto ar
bJ:
	eB = 469
	bc = 0
	u = m.Env.PyObject_GetIter(m, Y)
	a = m.M
	if u == 0 {
		cu = 0
		L = n
		N = cu
		H = Y
		O = o
		P = p
		Q = eB
		R = h
		S = l
		T = d
		U = c
		V = bc
		W = cu
		X = cu
		goto a
	}
	iM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(iM)+112))
	if eC == 0 {
		gm = n
		gn = Y
		gp = o
		gq = p
		gr = eB
		goto av
	}
	eD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eD {
		goto aC
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eE
	if eE != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aC:
	j = n
	E = o
	e = p
O:
	f = m.T0[eC].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if f != 0 {
		goto bW
	}
	eF = m.Env.PyErr_Occurred(m)
	a = m.M
	if eF == 0 {
		goto aD
	}
	iN = m.G22
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	iP = Fn7464(m, eF, iO)
	a = m.M
	if iP != 0 {
		goto bX
	}
	f6 = j
	f7 = E
	f8 = e
	f9 = 469
	goto ay
P:
	eQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eQ {
		goto aE
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eR
	if eR != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aE:
	i1 = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[150])))
	if f == eS {
		goto aF
	}
	eT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i2 = m.G36
	if eT != i2 {
		goto bY
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cw = i3 & 1
aG:
	if cw != 0 {
		goto aF
	}
	i6 = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[151])))
	eW = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < eW {
		bd = cx
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = eW + 1
	i7 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[151])))
	bd = i8
bZ:
	if e == 0 {
		v = bd
		goto b
	}
	eX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eX {
		v = bd
		goto b
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eY
	if eY == 0 {
		fx = bd
		goto aH
	}
	v = bd
b:
	fy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fy {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = fy + 1
b0:
	fz = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[152])))
	cD = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[153])))
	j0 = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, jZ, cD, j0)
	a = m.M
	if bg == 0 {
		goto b1
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fA {
		F = bg
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = fA + 1
	F = bg
aI:
	fD = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[152])))
	cE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[154])))
	j5 = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, j4, cE, j5)
	a = m.M
	if bh == 0 {
		goto b2
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fE {
		aa = bh
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = fE + 1
	aa = bh
aJ:
	j9 = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[155])))
	ka = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(ka)+72))
	if fI == 0 {
		goto b3
	}
	kb = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, w, fH)
	a = m.M
	at = kb
b4:
	if at != 0 {
		goto b5
	}
	cL = i
	cM = k
	cN = F
	cO = aa
	cP = f
	cQ = v
	cR = 479
	cS = 0
	goto L
f:
	if as != 0 {
		i = as
		goto P
	}
	cI = j
	cJ = 0
	cK = 470
	goto M
b6:
	eO = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if eK != 0 {
		goto b7
	}
	eP = eO
b8:
	i0 = m.Env.PyLong_FromLong(m, eP+2)
	a = m.M
	as = i0
	goto f
aD:
	eM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eM {
		n = j
		o = E
		p = e
		q = h
		r = l
		s = d
		I = bM
		goto G
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eN
	if eN != 0 {
		n = j
		o = E
		p = e
		q = h
		r = l
		s = d
		I = bM
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	n = j
	o = E
	p = e
	q = h
	r = l
	s = d
	I = bM
	goto G
bX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
bW:
	if E == 0 {
		goto Q
	}
	eG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eG {
		goto Q
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eH
	if eH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	eI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iQ = m.G36
	iR = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[156])))
	if eI != iQ {
		goto b9
	}
	cv = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cv&1 == 0 {
		goto ca
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eJ {
		i = ar
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = eJ + 1
	i = ar
	goto P
b9:
	iX = m.G35
	if eI != iX {
		goto cb
	}
	kx = *(*float64)(unsafe.Add(a, uint32(j)+8))
	iY = m.Env.PyFloat_FromDouble(m, base.F64_add(kx, float64(2)))
	a = m.M
	as = iY
	goto f
ca:
	eK = cv & 2
	eL = int32(uint32(cv) >> 3)
	if eL == 1 {
		goto b6
	}
	if eL != 2 {
		goto cc
	}
	kv = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	kw = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	hE = kv<<30 | kw
	if eK != 0 {
		goto cd
	}
	hF = hE
ce:
	iS = m.Env.PyLong_FromLongLong(m, hF+2)
	a = m.M
	as = iS
	goto f
cc:
	iT = m.G36
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+48))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = m.T0[iV].(func(*base.Module, int32, int32) int32)(m, j, ar)
	a = m.M
	as = iW
	goto f
cd:
	hF = 0 - hE
	goto ce
cb:
	iZ = m.Env.PyNumber_InPlaceAdd(m, j, ar)
	a = m.M
	as = iZ
	goto f
b7:
	eP = 0 - eO
	goto b8
aH:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	v = fx
	goto b
aF:
	cy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i9 = m.G17
	if cy != i9 {
		goto cf
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eZ {
		t = d
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eZ + 1
	t = d
aK:
	jl = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[157])))
	jm = m.G36
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(jn)+72))
	if e1 == 0 {
		goto cg
	}
	jo = m.G36
	jp = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, jo, e0)
	a = m.M
	A = jp
ch:
	Z = 474
	if A != 0 {
		goto ci
	}
	gm = i
	gn = t
	gp = f
	gq = e
	gr = Z
	goto av
bY:
	i4 = m.G35
	if eT == i4 {
		ky = *(*float64)(unsafe.Add(a, uint32(f)+8))
		cw = base.F64_eq(ky, float64(0))
		goto aG
	}
	eU = 0
	i5 = m.Env.PyObject_RichCompare(m, f, eS, int32(2))
	a = m.M
	eV = Fn7472(m, i5)
	a = m.M
	if eU <= eV {
		cw = eV
		goto aG
	}
	cI = i
	cJ = eU
	cK = 473
	goto M
cf:
	ja = m.G36
	if cy != ja {
		goto cj
	}
	jb = m.G36
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+44))
	jd = m.T0[jc].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bS = jd
aL:
	if bS != 0 {
		t = bS
		goto aK
	}
	cI = i
	cJ = 0
	cK = 474
	goto M
cj:
	je = m.G35
	if cy == je {
		jf = m.G35
		jg = *(*int32)(unsafe.Add(a, uint32(jf)+44))
		jh = m.T0[jg].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		bS = jh
		goto aL
	}
	ji = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[158])))
	jk = m.Env.PyObject_Format(m, d, jj)
	a = m.M
	bS = jk
	goto aL
cg:
	jq = m.G36
	jr = m.Env.PyObject_GetAttr(m, jq, e0)
	a = m.M
	A = jr
	goto ch
ci:
	e2 = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[152])))
	cz = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[159])))
	jt = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	be = m.Env.X_PyDict_GetItem_KnownHash(m, js, cz, jt)
	a = m.M
	if be == 0 {
		goto ck
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < e3 {
		J = be
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = e3 + 1
	J = be
aM:
	jx = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[160])))
	jy = *(*int32)(unsafe.Add(a, uint32(J)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(jy)+72))
	if e7 == 0 {
		goto cl
	}
	jz = m.T0[e7].(func(*base.Module, int32, int32) int32)(m, J, e6)
	a = m.M
	bT = jz
cm:
	if bT == 0 {
		bX = J
		goto n
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e8 {
		goto aN
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e9
	if e9 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aN:
	B = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if B != 0 {
		goto cn
	}
	L = i
	N = 0
	H = t
	O = f
	P = e
	Q = Z
	R = h
	S = l
	T = d
	U = c
	V = bT
	W = u
	X = A
	goto a
ck:
	e4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e4 == 0 {
		goto co
	}
	ju = m.G11
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_GivenExceptionMatches(m, e4, jv)
	a = m.M
	if jw == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
co:
	e5 = Fn7466(m, cz)
	a = m.M
	if e5 == 0 {
		goto az
	}
	J = e5
	goto aM
cl:
	jA = m.Env.PyObject_GetAttr(m, J, e6)
	a = m.M
	bT = jA
	goto cm
cn:
	fa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fa {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fa + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = bT
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = h
	jB = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(jB)+64))
	if fb == 0 {
		goto cq
	}
	jC = m.G1
	jD = m.Env.Py_EnterRecursiveCall(m, jC+15237)
	a = m.M
	if jD != 0 {
		bX = B
		goto n
	}
	fc = m.T0[fb].(func(*base.Module, int32, int32, int32) int32)(m, A, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fc != 0 {
		z = fc
		goto aO
	}
	jE = m.Env.PyErr_Occurred(m)
	a = m.M
	if jE != 0 {
		bX = B
		goto n
	}
	jF = m.G1
	jG = m.G12
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	m.Env.PyErr_SetString(m, jH, jF+46857)
	a = m.M
	bX = B
	goto n
aO:
	fe = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fe {
		goto aP
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ff
	if ff != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aP:
	fg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fg {
		goto aQ
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fh
	if fh != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aQ:
	cA = *(*int32)(unsafe.Add(a, uint32(z)+4))
	jI = m.G17
	if cA != jI {
		goto cr
	}
	fi = *(*int32)(unsafe.Add(a, uint32(z)))
	if fi <= 1073741823 {
		goto cs
	}
	G = z
R:
	jV = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = jW
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = t
	fm = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = G
	jX = *(*int32)(unsafe.Add(a, uint32(t)+8))
	jY = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cC = 2
	fn = *(*int32)(unsafe.Add(a, uint32(G)+16))
	fo = 25
	fp = 31
	fq = 7
	bf = Fn7649(m, b+180, 3, jX+jY+cC, fn<<(uint(fo)%32)>>(uint(fp)%32)+int32(uint32(fn)>>(uint(cC)%32))&fq|(fm<<(uint(fo)%32)>>(uint(fp)%32)+int32(uint32(fm)>>(uint(cC)%32))&fq))
	a = m.M
	if bf != 0 {
		goto ct
	}
	L = i
	N = G
	H = t
	O = f
	P = e
	Q = Z
	R = h
	S = l
	T = d
	U = c
	V = bc
	W = u
	X = 0
	goto a
cq:
	fd = m.Env.PyObject_Call(m, A, B, int32(0))
	a = m.M
	if fd != 0 {
		z = fd
		goto aO
	}
	gI = i
	gJ = B
	gK = t
	gL = f
	gM = e
	gN = Z
	gO = h
	gP = l
	gQ = d
	gR = c
	gS = u
	gT = A
	goto ah
aR:
	if 1073741823 < cB {
		G = bV
		goto R
	}
	fl = cB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fl
	if fl != 0 {
		G = bV
		goto R
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	G = bV
	goto R
cr:
	jJ = m.G36
	if cA != jJ {
		goto cu
	}
	jK = m.G36
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+44))
	jM = m.T0[jL].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	bU = jM
aS:
	if bU != 0 {
		goto cv
	}
	fk = 0
	L = i
	N = fk
	H = t
	O = f
	P = e
	Q = Z
	R = h
	S = l
	T = d
	U = c
	V = z
	W = u
	X = fk
	goto a
cs:
	fj = fi + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = fj
	bV = z
	cB = fj
	goto aR
cu:
	jN = m.G35
	if cA == jN {
		jO = m.G35
		jP = *(*int32)(unsafe.Add(a, uint32(jO)+44))
		jQ = m.T0[jP].(func(*base.Module, int32) int32)(m, z)
		a = m.M
		bU = jQ
		goto aS
	}
	jR = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[158])))
	jT = m.Env.PyObject_Format(m, z, jS)
	a = m.M
	bU = jT
	goto aS
cv:
	jU = *(*int32)(unsafe.Add(a, uint32(z)))
	bV = bU
	cB = jU
	goto aR
ct:
	fr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fr {
		goto aT
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fs
	if fs != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aT:
	ft = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ft {
		goto aU
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fu
	if fu != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aU:
	if e == 0 {
		v = bf
		goto b
	}
	fv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fv {
		v = bf
		goto b
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fw
	if fw != 0 {
		v = bf
		goto b
	}
	fx = bf
	goto aH
b1:
	fB = m.Env.PyErr_Occurred(m)
	a = m.M
	if fB == 0 {
		goto cw
	}
	j1 = m.G11
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = m.Env.PyErr_GivenExceptionMatches(m, fB, j2)
	a = m.M
	if j3 == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cw:
	fC = Fn7466(m, cD)
	a = m.M
	if fC == 0 {
		goto N
	}
	F = fC
	goto aI
aV:
	goto bM
b2:
	fF = m.Env.PyErr_Occurred(m)
	a = m.M
	if fF == 0 {
		goto cx
	}
	j6 = m.G11
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j8 = m.Env.PyErr_GivenExceptionMatches(m, fF, j7)
	a = m.M
	if j8 == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cx:
	fG = Fn7466(m, cE)
	a = m.M
	if fG == 0 {
		goto aV
	}
	aa = fG
	goto aJ
b3:
	kc = m.Env.PyObject_GetAttr(m, w, fH)
	a = m.M
	at = kc
	goto b4
b5:
	kd = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ke = m.G43
	if kd == ke {
		goto cy
	}
	bi = F
	fN = -2147483637
	fO = b + 128 | 4
	au = 0
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = at
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cH
	kf = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = kf
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cH
	fP = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = kh
	fQ = 0
	bj = Fn7449(m, bi, fO, fN, fQ)
	a = m.M
	if au == fQ {
		goto S
	}
	fR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fR {
		goto S
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fS
	if fS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
S:
	fT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fT {
		goto aW
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fU
	if fU != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aW:
	fV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fV {
		goto aX
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fW
	if fW != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aX:
	fX = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fX {
		goto aY
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fY
	if fY != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aY:
	if bj == 0 {
		goto N
	}
	ki = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ki
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bj
	kj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = k
	bW = m.Env.PyObject_VectorcallMethod(m, kk, b+128, int32(-2147483645), int32(0))
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fZ {
		goto aZ
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = f0
	if f0 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aZ:
	f1 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < f1 {
		goto a0
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = f2
	if f2 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
a0:
	if bW != 0 {
		goto cA
	}
	f6 = i
	f7 = f
	f8 = v
	f9 = 477
	goto ay
cy:
	cF = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(F)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < fJ {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = fJ + 1
cB:
	fK = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < fK {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = fK + 1
cC:
	fL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fL {
		goto a1
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fM
	if fM != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a1:
	bi = cF
	fN = 12
	fO = b + 128
	au = cG
	goto cz
cA:
	f3 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < f3 {
		j = i
		E = f
		e = v
		goto O
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = f4
	if f4 != 0 {
		j = i
		E = f
		e = v
		goto O
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	j = i
	E = f
	e = v
	goto O
}
func Fn7724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cA, gJ, b, gK, b0, b1, cB, b2, gL, gM, ar, b3, cC, b4, cD, as int32
	var gN, cE, cF, gO, gP, gQ, cG, cH, b5, cI, a5, b6, aC, f, X, cJ int32
	var gR, gS, cK, p, cL, a6, gT, gU, c, cM, cN, gV, cO, gW, cP, gX int32
	var gY, g, y, Y, cQ, cR, gZ, g0, g1, at, cS, g2, g3, g4, g5, cT int32
	var g6, cU, g7, g8, cV, g9, ha, hb, hc, cW, a7, cX, cY, cZ, c0, c1 int32
	var c2, hd, c3, he, c4, hf, hg, i, au, b7, z, c5, c6, hh, hi, hj int32
	var b8, c7, hk, hl, hm, hn, c8, ho, c9, hp, hq, b9, hr, hs, ht, hu int32
	var da, ca, a8, db, dc, dd, de, df, dg, hv, dh, hw, di, hx, hy, h int32
	var A, Z, dj, dk, hz, hA, hB, av, dl, hC, hD, hE, hF, dm, hG, dn int32
	var hH, hI, do, hJ, hK, hL, hM, dp, a9, dq, dr, ds, dt, du, dv, hN int32
	var dw, hO, dx, hP, hQ, t, aD, cb, O, dy, dz, hR, hS, hT, cc, dA int32
	var hU, hV, hW, hX, hY, aE, dB, dC, dD, dE, dF, dG, dH, ba, hZ, h0 int32
	var h1, aa, dI, h2, h3, aF, dJ, dK, dL, dM, dN, dO, dP, h4, P, dQ int32
	var h5, h6, d, dR, dS, dT, dU, dV, dW, dX, dY, h7, dZ, h8, d0, h9 int32
	var ia, e, ib, d1, ic, id, ie, ig, aG, cd, d2, d3, ih, d4, ii, ij int32
	var ik, il, im, d5, in, d6, io, aH, d7, d8, ip, d9, ab, bb, ea, eb int32
	var ec, iq, ce, ed, ir, is, aI, cf, cg, it, iu, Q, iv, ee, iw, ef int32
	var ix, iy, B, eg, eh, iz, ei, iA, ej, iB, iC, r, ek, el, em, en int32
	var iD, iE, ch, eo, ci, ep, eq, er, es, et, iF, eu, iG, ev, iH, iI int32
	var j, ew, iJ, ex, iK, ey, iL, iM, ac, ez, cj, eA, iN, iO, s, eB int32
	var eC, eD, bc, aJ, iP, iQ, q, iR, iS, C, iT, iU, bd, ck, eE, eF int32
	var eG, eH, aK, cl, eI, eJ, eK, k, eL, eM, eN, eO, eP, be, eQ, eR int32
	var iV, iW, cm, eS, eT, eU, cn, aw, co, aL, D, eV, eW, eX, eY, iX int32
	var iY, iZ, i0, i1, cp, eZ, e0, i2, bf, bg, i3, i4, i5, ax, aM, i6 int32
	var i7, i8, i9, ja, aN, e1, e2, e3, e4, E, F, R, bh, e5, jb, jc int32
	var G, e6, e7, aO, jd, je, jf, e8, jg, jh, ji, cq, jj, jk, H, e9 int32
	var jl, fa, jm, fb, jn, jo, u, jp, fc, jq, fd, jr, js, I, cr, jt int32
	var fe, ju, ff, jv, jw, S, fg, fh, jx, fi, jy, fj, jz, jA, ad, jB int32
	var jC, bi, bj, fk, fl, fm, fn, aP, bk, fo, fp, jD, ae, fq, aQ, fr int32
	var fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, ay, fD, fE, fF, fG int32
	var fH, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, fI, fJ, fK, fL, fM int32
	var fN, cs, fO, fP, fQ, fR, fS, fT, v, w, x, fU, fV, fW, fX, fY int32
	var aR, T, U, V, W, ct, cu, cv, cw, cx, fZ, aS, aT, aU, aV, aW int32
	var aX, aY, cy, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, l int32
	var n, o, aZ, a0, a1, a2, a3, az, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, gc, gd, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, af int32
	var ag, ah, J, aA, ai, aj, K, L, N, ak, bQ, ge, gf, gg, gh, bR int32
	var gi, gj, gk, gl, gm, gn, gp, gq, gr, cz, bS, bT, bU, bV, bW, bX int32
	var bY, gs, gt, aB, al, am, an, ao, ap, aq, gu, gv, gw, gx, gy, gz int32
	var gA, gB, gC, gD, gE, gF, bZ, gG, gH, gI, a4 int32
	var jE int64
	_, _ = gQ, ji
	cA = 0
	gJ = m.G0
	b = gJ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cA
	gK = m.G1
	jE = *(*int64)(unsafe.Add(a, uint32(gK)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jE
	if l3 == cA {
		goto D
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b0 <= -1 {
		goto d
	}
	if b0 == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto aH
	default:
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 43271
	gN = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gN
	if -1 < l2 {
		goto aJ
	}
	cE = as + 6863
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cE
	if -1 < l2 {
		goto aL
	}
	cF = as + 24710
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cF
	gO = m.G10
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_Format(m, gP, as+98279, b)
	a = m.M
d:
	gI = m.G1
	Fn7465(m, gI+43231, 1146, gI+1473)
	a = m.M
	a4 = 0
g:
	m.G0 = b + 96
	return a4
F:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	cJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cJ {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cJ + 1
aN:
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[163])))
	cK = 0
	p = Fn7443(m, gS, cK, cK)
	a = m.M
	if p != 0 {
		goto aO
	}
	T = f
	U = X
	V = 0
	W = 1147
c:
	ct = T
	cu = U
	cv = V
	cw = W
	cx = 0
G:
	fZ = 0
	aS = ct
	aT = cu
	aU = cv
	aV = cw
	aW = cx
	aX = fZ
	aY = fZ
h:
	cy = 0
	f0 = aS
	f1 = aT
	f2 = aU
	f3 = aV
	f4 = aW
	f5 = cy
	f6 = cy
	f7 = cy
	f8 = aX
	f9 = aY
aP:
	af = f0
	ag = f1
	ah = f2
	J = 0
	aA = f3
	ai = f4
	aj = f5
	K = f6
	L = f7
	N = f8
	ak = f9
e:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bQ == 0 {
		goto l
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ge {
		goto l
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gf
	if gf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
l:
	if J == 0 {
		goto m
	}
	gg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gg {
		goto m
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gh
	if gh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bR == 0 {
		goto n
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gi {
		goto n
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = gj
	if gj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
n:
	if K == 0 {
		goto o
	}
	gk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gk {
		goto o
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gl
	if gl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
o:
	if L == 0 {
		goto p
	}
	gm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gm {
		goto p
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gn
	if gn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
p:
	if N == 0 {
		goto q
	}
	gp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gp {
		goto q
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gq
	if gq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
q:
	gr = m.G1
	Fn7465(m, gr+43231, aA, gr+1473)
	a = m.M
	cz = 0
	if p == cz {
		aB = af
		al = ag
		am = ah
		an = cz
		ao = ai
		ap = aj
		aq = ak
		goto r
	}
	bS = af
	bT = ag
	bU = ah
	bV = cz
	bW = ai
	bX = aj
	bY = ak
aQ:
	gs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gs {
		aB = bS
		al = bT
		am = bU
		an = bV
		ao = bW
		ap = bX
		aq = bY
		goto r
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gt
	if gt != 0 {
		aB = bS
		al = bT
		am = bU
		an = bV
		ao = bW
		ap = bX
		aq = bY
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	aB = bS
	al = bT
	am = bU
	an = bV
	ao = bW
	ap = bX
	aq = bY
r:
	if al == 0 {
		goto s
	}
	gu = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gu {
		goto s
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gv
	if gv != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
s:
	if am == 0 {
		goto t
	}
	gw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gw {
		goto t
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gx
	if gx != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
t:
	if ao == 0 {
		goto u
	}
	gy = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gy {
		goto u
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gz
	if gz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
u:
	if aq == 0 {
		goto v
	}
	gA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gA {
		goto v
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gB
	if gB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
v:
	if ap == 0 {
		goto w
	}
	gC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gC {
		goto w
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gD
	if gD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
w:
	gE = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gE {
		goto H
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gF
	if gF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
H:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bZ == 0 {
		a4 = an
		goto g
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gG {
		a4 = an
		goto g
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gH
	if gH != 0 {
		a4 = an
		goto g
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	a4 = an
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC
	f = aC
	goto F
x:
	*(*int32)(unsafe.Add(a, uint32(a5))) = b6 + 1
	aC = a5
	goto i
aR:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cI = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741824 <= cI {
		aC = b5
		goto i
	}
	a5 = b5
	b6 = cI
	goto x
aS:
	if ar == 0 {
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cG {
		goto d
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cH
	if cH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto d
D:
	switch l2 {
	case 0:
		goto aT
	case 1:
		goto aR
	default:
		goto aI
	}
E:
	b2 = 0
	gL = m.G1
	gM = Fn7598(m, l3, l1+l2<<2, b+48, b2, b+44, l2, b0, gL+43271, b2)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if gM < b2 {
		goto aS
	}
	if ar != 0 {
		f = ar
		goto F
	}
	b3 = m.G5
	cC = *(*int32)(unsafe.Add(a, uint32(b3)))
	if cC < 1073741824 {
		a5 = b3
		b6 = cC
		goto x
	}
	aC = b3
	goto i
aH:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cB = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < cB {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = cB + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b1
	goto E
aT:
	b4 = m.G5
	cD = *(*int32)(unsafe.Add(a, uint32(b4)))
	if cD < 1073741824 {
		a5 = b4
		b6 = cD
		goto x
	}
	aC = b4
	goto i
aJ:
	cE = as + 5792
	goto aK
aL:
	cF = as + 98896
	goto aM
j:
	af = bL
	ag = c
	ah = bG
	J = bH
	aA = bI
	ai = bJ
	aj = bK
	K = bM
	L = bN
	N = bO
	ak = bP
	goto e
I:
	gc = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gc {
		bG = bv
		bH = bx
		bI = by
		bJ = bz
		bK = bA
		bL = bB
		bM = bC
		bN = bD
		bO = bE
		bP = bF
		goto j
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gd
	if gd != 0 {
		bG = bv
		bH = bx
		bI = by
		bJ = bz
		bK = bA
		bL = bB
		bM = bC
		bN = bD
		bO = bE
		bP = bF
		goto j
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	bG = bv
	bH = bx
	bI = by
	bJ = bz
	bK = bA
	bL = bB
	bM = bC
	bN = bD
	bO = bE
	bP = bF
	goto j
f:
	az = 0
	bv = aZ
	bw = a0
	bx = az
	by = a1
	bz = a2
	bA = az
	bB = a3
	bC = az
	bD = az
	bE = az
	bF = az
	goto I
a:
	aZ = l
	a0 = n
	a1 = o
	a2 = 0
	a3 = f
	goto f
J:
	l = 0
	n = ga
	o = gb
	goto a
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	cL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cL {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cL + 1
aV:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	c = m.Env.PyObject_VectorcallMethod(m, gU, b+48, int32(-2147483647), a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	cM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cM {
		goto K
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cN
	if cN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if c == 0 {
		T = f
		U = 0
		V = a6
		W = 1149
		goto c
	}
	gV = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[165])))
	gW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if cP == 0 {
		goto aW
	}
	gX = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, c, cO)
	a = m.M
	g = gX
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	if g != 0 {
		goto aY
	}
	T = f
	U = c
	V = a6
	W = 1150
	goto c
aW:
	gY = m.Env.PyObject_GetAttr(m, c, cO)
	a = m.M
	g = gY
	goto aX
aY:
	y = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	Y = 1150
	if y == 0 {
		ga = g
		gb = Y
		goto J
	}
	cQ = 0
	cR = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[166])))
	g0 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[167])))
	g1 = m.Env.PyDict_SetItem(m, y, gZ, g0)
	a = m.M
	if g1 < cQ {
		l = cQ
		n = g
		o = Y
		goto a
	}
	at = 0
	cS = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[168])))
	g3 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[169])))
	g4 = m.Env.PyDict_SetItem(m, y, g2, g3)
	a = m.M
	if g4 < at {
		l = at
		n = g
		o = Y
		goto a
	}
	g5 = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[170])))
	g6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(g6)+64))
	if cU == 0 {
		goto aZ
	}
	g7 = m.G1
	g8 = m.Env.Py_EnterRecursiveCall(m, g7+15237)
	a = m.M
	if g8 != 0 {
		l = at
		n = g
		o = Y
		goto a
	}
	cV = m.T0[cU].(func(*base.Module, int32, int32, int32) int32)(m, g, cT, y)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cV != 0 {
		a7 = cV
		goto L
	}
	g9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g9 != 0 {
		l = at
		n = g
		o = Y
		goto a
	}
	ha = m.G1
	hb = m.G12
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	m.Env.PyErr_SetString(m, hc, ha+46857)
	a = m.M
	l = at
	n = g
	o = Y
	goto a
L:
	cX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cX {
		goto M
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cY
	if cY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cZ {
		goto N
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c0
	if c0 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < c1 {
		goto O
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = c2
	if c2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
O:
	hd = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[165])))
	he = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(he)+72))
	if c4 == 0 {
		goto a0
	}
	hf = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, c, c3)
	a = m.M
	i = hf
a1:
	au = 1152
	b7 = 0
	if i == b7 {
		T = f
		U = c
		V = b7
		W = au
		goto c
	}
	z = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	if z == 0 {
		v = b7
		w = i
		x = au
		goto b
	}
	c5 = 0
	c6 = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[166])))
	hi = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[167])))
	hj = m.Env.PyDict_SetItem(m, z, hh, hi)
	a = m.M
	if hj < c5 {
		v = c5
		w = i
		x = au
		goto b
	}
	b8 = 0
	c7 = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[168])))
	hl = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[171])))
	hm = m.Env.PyDict_SetItem(m, z, hk, hl)
	a = m.M
	if hm < b8 {
		v = b8
		w = i
		x = au
		goto b
	}
	hn = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[172])))
	ho = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(ho)+64))
	if c9 == 0 {
		goto a2
	}
	hp = m.G1
	hq = m.Env.Py_EnterRecursiveCall(m, hp+15237)
	a = m.M
	if hq != 0 {
		goto y
	}
	b9 = m.T0[c9].(func(*base.Module, int32, int32, int32) int32)(m, i, c8, z)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b9 == 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b9
	a8 = b9
a4:
	db = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < db {
		goto P
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dc
	if dc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	dd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dd {
		goto Q
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = de
	if de != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	df = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < df {
		goto R
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = dg
	if dg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
R:
	hv = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[165])))
	hw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = *(*int32)(unsafe.Add(a, uint32(hw)+72))
	if di == 0 {
		goto a5
	}
	hx = m.T0[di].(func(*base.Module, int32, int32) int32)(m, c, dh)
	a = m.M
	h = hx
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	if h != 0 {
		goto a7
	}
	T = f
	U = c
	V = 0
	W = 1154
	goto c
aZ:
	cW = m.Env.PyObject_Call(m, g, cT, y)
	a = m.M
	if cW == 0 {
		l = at
		n = g
		o = Y
		goto a
	}
	a7 = cW
	goto L
a0:
	hg = m.Env.PyObject_GetAttr(m, c, c3)
	a = m.M
	i = hg
	goto a1
S:
	aR = 0
	af = fU
	ag = c
	ah = fV
	J = fW
	aA = fX
	ai = fY
	aj = aR
	K = aR
	L = aR
	N = aR
	ak = aR
	goto e
b:
	fU = f
	fV = v
	fW = w
	fX = x
	fY = 0
	goto S
a2:
	ca = m.Env.PyObject_Call(m, i, c8, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ca
	if ca == 0 {
		v = b8
		w = i
		x = au
		goto b
	}
	a8 = ca
	goto a4
y:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = da
	v = da
	w = i
	x = au
	goto b
a3:
	hr = m.Env.PyErr_Occurred(m)
	a = m.M
	if hr != 0 {
		goto y
	}
	hs = m.G1
	ht = m.G12
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	m.Env.PyErr_SetString(m, hu, hs+46857)
	a = m.M
	goto y
a5:
	hy = m.Env.PyObject_GetAttr(m, c, dh)
	a = m.M
	h = hy
	goto a6
a7:
	A = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	Z = 1154
	if A == 0 {
		ga = h
		gb = Z
		goto J
	}
	dj = 0
	dk = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[166])))
	hA = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[167])))
	hB = m.Env.PyDict_SetItem(m, A, hz, hA)
	a = m.M
	if hB < dj {
		l = dj
		n = h
		o = Z
		goto a
	}
	av = 0
	dl = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[168])))
	hD = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[173])))
	hE = m.Env.PyDict_SetItem(m, A, hC, hD)
	a = m.M
	if hE < av {
		l = av
		n = h
		o = Z
		goto a
	}
	hF = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[174])))
	hG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(hG)+64))
	if dn == 0 {
		goto a8
	}
	hH = m.G1
	hI = m.Env.Py_EnterRecursiveCall(m, hH+15237)
	a = m.M
	if hI != 0 {
		l = av
		n = h
		o = Z
		goto a
	}
	do = m.T0[dn].(func(*base.Module, int32, int32, int32) int32)(m, h, dm, A)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if do != 0 {
		a9 = do
		goto T
	}
	hJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hJ != 0 {
		l = av
		n = h
		o = Z
		goto a
	}
	hK = m.G1
	hL = m.G12
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	m.Env.PyErr_SetString(m, hM, hK+46857)
	a = m.M
	l = av
	n = h
	o = Z
	goto a
T:
	dq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dq {
		goto U
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dr
	if dr != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ds = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ds {
		goto V
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dt
	if dt != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	du = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < du {
		goto W
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = dv
	if dv != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
W:
	hN = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[165])))
	hO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(hO)+72))
	if dx == 0 {
		goto a9
	}
	hP = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, c, dw)
	a = m.M
	t = hP
ba:
	aD = 1156
	cb = 0
	if t == cb {
		T = f
		U = c
		V = cb
		W = aD
		goto c
	}
	O = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	if O == 0 {
		v = cb
		w = t
		x = aD
		goto b
	}
	dy = 0
	dz = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[166])))
	hS = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[167])))
	hT = m.Env.PyDict_SetItem(m, O, hR, hS)
	a = m.M
	if hT < dy {
		v = dy
		w = t
		x = aD
		goto b
	}
	cc = 0
	dA = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[168])))
	hV = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[175])))
	hW = m.Env.PyDict_SetItem(m, O, hU, hV)
	a = m.M
	if hW < cc {
		v = cc
		w = t
		x = aD
		goto b
	}
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[176])))
	aE = Fn7457(m, t, hY, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE
	if aE == 0 {
		v = cc
		w = t
		x = aD
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dB {
		goto X
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dC
	if dC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	dD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dD {
		goto Y
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dE
	if dE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Y:
	dF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dF {
		goto Z
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dG
	if dG != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	dH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dH {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dH + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	ba = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h1
	aa = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[180])))
	if aa == 0 {
		goto bc
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dI {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dI + 1
bd:
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[165])))
	aF = m.Env.PyObject_VectorcallMethod(m, h3, b+48, int32(-2147483646), aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF
	dJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dJ {
		goto aa
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dK
	if dK != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dL {
		goto ab
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dM
	if dM != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ab:
	if aF != 0 {
		goto be
	}
bc:
	T = f
	U = c
	V = 0
	W = 1158
	goto c
a8:
	dp = m.Env.PyObject_Call(m, h, dm, A)
	a = m.M
	if dp == 0 {
		l = av
		n = h
		o = Z
		goto a
	}
	a9 = dp
	goto T
a9:
	hQ = m.Env.PyObject_GetAttr(m, c, dw)
	a = m.M
	t = hQ
	goto ba
be:
	dN = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dN {
		goto ac
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dO
	if dO != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	dP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dP {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dP + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	h4 = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	if P == 0 {
		dW = c
		goto bg
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dQ {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = dQ + 1
bh:
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[182])))
	d = m.Env.PyObject_VectorcallMethod(m, h6, b+48, int32(-2147483647), P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	dR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dR {
		goto ad
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dS
	if dS != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	dT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dT {
		goto ae
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dU
	if dU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ae:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dV
	if d != 0 {
		goto bi
	}
	dW = dV
bg:
	v = 0
	w = dW
	x = 1159
	goto b
bi:
	dX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dX {
		goto af
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dY
	if dY != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
af:
	h7 = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[177])))
	h8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(h8)+72))
	if d0 == 0 {
		goto bj
	}
	h9 = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, d, dZ)
	a = m.M
	e = h9
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	if e != 0 {
		goto bl
	}
	fT = 1160
bm:
	T = d
	U = c
	V = 0
	W = fT
	goto c
bj:
	ia = m.Env.PyObject_GetAttr(m, d, dZ)
	a = m.M
	e = ia
	goto bk
bl:
	ib = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[179])))
	if e != d1 {
		goto bn
	}
	bb = 1
z:
	ea = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ea {
		goto ag
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eb
	if eb != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ag:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ec
	if bb == ec {
		goto bo
	}
	iq = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[183])))
	ed = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ed {
		aI = ce
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = ed + 1
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[183])))
	aI = is
bp:
	cf = 1162
	cg = 0
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[159])))
	Q = Fn7447(m, iu)
	a = m.M
	if Q == cg {
		goto ah
	}
	iv = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[184])))
	iw = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(iw)+72))
	if ef == 0 {
		goto bq
	}
	ix = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, Q, ee)
	a = m.M
	B = ix
br:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	if B != 0 {
		goto bs
	}
	fU = d
	fV = aI
	fW = Q
	fX = cf
	fY = cg
	goto S
ah:
	ct = d
	cu = c
	cv = aI
	cw = cf
	cx = cg
	goto G
ai:
	aS = d
	aT = c
	aU = fO
	aV = fP
	aW = fQ
	aX = fR
	aY = fS
	goto h
aj:
	cs = 0
	f0 = d
	f1 = c
	f2 = E
	f3 = e9
	f4 = F
	f5 = G
	f6 = cs
	f7 = cs
	f8 = cs
	f9 = R
	goto aP
bt:
	fI = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fI {
		goto ak
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fJ
	if fJ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	fK = m.G5
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < fL {
		fN = fK
		goto bu
	}
	fM = m.G5
	*(*int32)(unsafe.Add(a, uint32(fM))) = fL + 1
	fN = fM
bu:
	bS = d
	bT = c
	bU = E
	bV = fN
	bW = F
	bX = G
	bY = R
	goto aQ
A:
	if bm == 0 {
		bG = bl
		bH = bn
		bI = bo
		bJ = bp
		bK = bq
		bL = d
		bM = br
		bN = bs
		bO = bt
		bP = bu
		goto j
	}
	bv = bl
	bw = bm
	bx = bn
	by = bo
	bz = bp
	bA = bq
	bB = d
	bC = br
	bD = bs
	bE = bt
	bF = bu
	goto I
bn:
	ic = m.G5
	if e == ic {
		bb = 0
		goto z
	}
	id = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ie = m.G17
	if id != ie {
		goto bv
	}
	ig = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ig != 1 {
		goto bw
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cd = aG & 32
	d2 = int32(uint32(aG)>>2) & 7
	if d2 == 1 {
		goto bx
	}
	if d2 != 2 {
		goto by
	}
	if cd == 0 {
		goto bz
	}
	if aG&64 != 0 {
		goto bA
	}
	d3 = 28
bB:
	ih = int32(*(*uint16)(unsafe.Add(a, uint32(e+d3))))
	aH = ih
k:
	if aH == 45 {
		d7 = 1
		goto bC
	}
bw:
	d7 = 0
bC:
	bb = d7
	goto z
bv:
	d8 = 0
	ip = m.Env.PyObject_RichCompare(m, e, d1, int32(2))
	a = m.M
	d9 = Fn7472(m, ip)
	a = m.M
	if d8 <= d9 {
		bb = d9
		goto z
	}
	ab = 0
	bl = ab
	bm = e
	bn = d8
	bo = 1160
	bp = ab
	bq = ab
	br = ab
	bs = ab
	bt = ab
	bu = ab
	goto A
by:
	if cd == 0 {
		goto bD
	}
	if aG&64 != 0 {
		goto bE
	}
	d5 = 28
bF:
	d6 = e + d5
bG:
	io = *(*int32)(unsafe.Add(a, uint32(d6)))
	aH = io
	goto k
bz:
	il = *(*int32)(unsafe.Add(a, uint32(e)+28))
	im = int32(*(*uint16)(unsafe.Add(a, uint32(il))))
	aH = im
	goto k
bx:
	if cd == 0 {
		goto bH
	}
	if aG&64 != 0 {
		goto bI
	}
	d4 = 28
bJ:
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(e+d4))))
	aH = ii
	goto k
bA:
	d3 = 20
	goto bB
bH:
	ij = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(ij))))
	aH = ik
	goto k
bI:
	d4 = 20
	goto bJ
bD:
	in = *(*int32)(unsafe.Add(a, uint32(e)+28))
	d6 = in
	goto bG
bE:
	d5 = 20
	goto bF
bK:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cq
	jj = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[185])))
	H = Fn7447(m, jk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	e9 = 1168
	if H == cq {
		goto aj
	}
	jl = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[147])))
	jm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(jm)+72))
	if fb == 0 {
		goto bL
	}
	jn = m.T0[fb].(func(*base.Module, int32, int32) int32)(m, d, fa)
	a = m.M
	u = jn
bM:
	if u == 0 {
		goto aj
	}
	jp = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[186])))
	jq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(jq)+72))
	if fd == 0 {
		goto bN
	}
	jr = m.T0[fd].(func(*base.Module, int32, int32) int32)(m, d, fc)
	a = m.M
	I = jr
bO:
	if I != 0 {
		goto bP
	}
	cr = 0
	af = d
	ag = c
	ah = E
	J = u
	aA = e9
	ai = F
	aj = G
	K = cr
	L = cr
	N = cr
	ak = R
	goto e
bQ:
	Fn7424(m, cn)
	a = m.M
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	Fn7424(m, aw)
	a = m.M
	Fn7424(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	jd = *(*int32)(unsafe.Add(a, uint32(b)+80))
	je = *(*int32)(unsafe.Add(a, uint32(b)+76))
	jf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn7607(m, be, jd, je, jf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aO
	e8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e8 + 69333
	jg = m.G27
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = m.Env.PyErr_Format(m, jh, e8+11032, b+32)
	a = m.M
	aS = d
	aT = c
	aU = j
	aV = 1167
	aW = aO
	aX = aO
	aY = k
	goto h
al:
	e6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e6 {
		aZ = j
		a0 = s
		a1 = bc
		a2 = aJ
		a3 = d
		goto f
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e7
	if e7 != 0 {
		aZ = j
		a0 = s
		a1 = bc
		a2 = aJ
		a3 = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	aZ = j
	a0 = s
	a1 = bc
	a2 = aJ
	a3 = d
	goto f
am:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bh
	e5 = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[188])))
	G = Fn7449(m, jc, b+48|4, -2147483645, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	if G != 0 {
		goto bK
	}
	fO = E
	fP = 1167
	fQ = F
	fR = bh
	fS = R
	goto ai
bo:
	iF = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[177])))
	iG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(iG)+72))
	if ev == 0 {
		goto bR
	}
	iH = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, d, eu)
	a = m.M
	j = iH
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	if j != 0 {
		goto bT
	}
	fT = 1164
	goto bm
bq:
	iy = m.Env.PyObject_GetAttr(m, Q, ee)
	a = m.M
	B = iy
	goto br
bs:
	eg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eg {
		goto an
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eh
	if eh != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
an:
	iz = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[189])))
	iA = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(iA)+72))
	if ej == 0 {
		goto bU
	}
	iB = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, B, ei)
	a = m.M
	r = iB
bV:
	if r == 0 {
		goto ah
	}
	ek = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ek {
		goto ao
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = el
	if el != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	em = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < em {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = em + 1
bW:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = en
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	ch = m.Env.PyObject_VectorcallMethod(m, iE, b+48, int32(-2147483647), en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ch
	eo = *(*int32)(unsafe.Add(a, uint32(r)))
	if eo < 1073741824 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
B:
	es = 0
	if ch != 0 {
		E = aI
		F = ch
		R = es
		goto am
	}
	et = 0
	aS = d
	aT = c
	aU = aI
	aV = cf
	aW = et
	aX = et
	aY = es
	goto h
bU:
	iC = m.Env.PyObject_GetAttr(m, B, ei)
	a = m.M
	r = iC
	goto bV
bX:
	ci = eo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ci
	if ci == 0 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	eq = ci
bZ:
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = er
	if er != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto B
bY:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ep = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ep {
		goto B
	}
	eq = ep
	goto bZ
bR:
	iI = m.Env.PyObject_GetAttr(m, d, eu)
	a = m.M
	j = iI
	goto bS
bT:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ew
	iJ = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[177])))
	iK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(iK)+72))
	if ey == ew {
		goto b0
	}
	iL = m.T0[ey].(func(*base.Module, int32, int32) int32)(m, d, ex)
	a = m.M
	ac = iL
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	ez = 1165
	if ac != 0 {
		goto b2
	}
	ct = d
	cu = c
	cv = j
	cw = ez
	cx = 0
	goto G
b0:
	iM = m.Env.PyObject_GetAttr(m, d, ex)
	a = m.M
	ac = iM
	goto b1
b2:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cj
	eA = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	s = Fn7449(m, iO, b+52, -2147483646, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	eB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eB {
		goto ap
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eC
	if eC != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if s == 0 {
		eD = 0
		aS = d
		aT = c
		aU = j
		aV = ez
		aW = eD
		aX = cj
		aY = eD
		goto h
	}
	bc = 1165
	aJ = 0
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[193])))
	q = Fn7723(m, s, iQ)
	a = m.M
	if q == aJ {
		aZ = j
		a0 = s
		a1 = bc
		a2 = aJ
		a3 = d
		goto f
	}
	iR = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[194])))
	C = Fn7723(m, s, iS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	if C == 0 {
		goto al
	}
	iT = *(*int32)(unsafe.Add(a, uint32(C)+4))
	iU = m.G43
	if iT == iU {
		goto b3
	}
	aK = C
	cl = 0
	eI = b + 52
	eJ = -2147483648
b4:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cl
	k = Fn7449(m, aK, eI, eJ, eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	Fn7424(m, cl)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eL {
		goto aq
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eM
	if eM != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aq:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eN
	if k == eN {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	eO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eO {
		goto ar
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eP
	if eP != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ar:
	be = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn7605(m, be, b+80, b+76, b+72)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eQ {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = eQ + 1
b5:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eR
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	cm = m.Env.PyObject_VectorcallMethod(m, iW, b+48, int32(-2147483647), eR)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eS {
		goto as
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eT
	if eT != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if cm != 0 {
		goto b6
	}
	eU = m.G1
	Fn7465(m, eU+43231, 1166, eU+1473)
	a = m.M
	Fn7610(m, be, b+84, b+92, b+88)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cn
	aw = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	co = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = co
	aL = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if aL == 0 {
		bg = aw
		goto C
	}
	D = Fn7457(m, q, aL, 0)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eV {
		goto at
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eW
	if eW != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
at:
	eX = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eX {
		goto au
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eY
	if eY != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
au:
	if D == 0 {
		bg = aw
		goto C
	}
	iX = m.G31
	if D == iX {
		goto av
	}
	iY = m.G30
	if D == iY {
		goto av
	}
	iZ = m.G5
	if D != iZ {
		goto b7
	}
av:
	i0 = m.G31
	cp = base.B2i32(D == i0)
b8:
	eZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eZ {
		goto aw
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = e0
	if e0 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aw:
	if cp < 0 {
		bg = aw
		goto C
	}
	if cp != 0 {
		goto bQ
	}
	i2 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn7494(m, i2, cn, aw, co)
	a = m.M
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bf
	bg = bf
C:
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn7607(m, be, i3, i4, i5)
	a = m.M
	ax = 0
	bl = j
	bm = bg
	bn = ax
	bo = 1165
	bp = ax
	bq = ax
	br = ax
	bs = ax
	bt = ax
	bu = k
	goto A
b3:
	bd = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < eE {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = eE + 1
b9:
	eF = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eF {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = eF + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bd
	eG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eG {
		goto ax
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eH
	if eH != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ax:
	aK = bd
	cl = ck
	eI = b + 48
	eJ = 1
	goto b4
b6:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn7424(m, i6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn7424(m, i7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn7424(m, i8)
	a = m.M
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[195])))
	aN = Fn7457(m, q, ja, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aN
	e1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e1 {
		goto ay
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e2
	if e2 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ay:
	if aN != 0 {
		goto cb
	}
	fO = j
	fP = 1165
	fQ = cm
	fR = aM
	fS = k
	goto ai
b7:
	i1 = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	cp = i1
	goto b8
cb:
	e3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < e3 {
		goto az
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = e4
	if e4 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	E = j
	F = cm
	R = k
	goto am
bL:
	jo = m.Env.PyObject_GetAttr(m, d, fa)
	a = m.M
	u = jo
	goto bM
bN:
	js = m.Env.PyObject_GetAttr(m, d, fc)
	a = m.M
	I = js
	goto bO
bP:
	jt = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[196])))
	ju = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(ju)+72))
	if ff == 0 {
		goto cc
	}
	jv = m.T0[ff].(func(*base.Module, int32, int32) int32)(m, d, fe)
	a = m.M
	S = jv
cd:
	fg = 1169
	if S != 0 {
		goto ce
	}
	fh = 0
	af = d
	ag = c
	ah = E
	J = u
	aA = fg
	ai = F
	aj = G
	K = I
	L = fh
	N = fh
	ak = R
	goto e
cc:
	jw = m.Env.PyObject_GetAttr(m, d, fe)
	a = m.M
	S = jw
	goto cd
ce:
	jx = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[197])))
	jy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(jy)+72))
	if fj == 0 {
		goto cf
	}
	jz = m.T0[fj].(func(*base.Module, int32, int32) int32)(m, d, fi)
	a = m.M
	ad = jz
cg:
	if ad != 0 {
		goto ch
	}
	af = d
	ag = c
	ah = E
	J = u
	aA = fg
	ai = F
	aj = G
	K = I
	L = S
	N = 0
	ak = R
	goto e
cf:
	jA = m.Env.PyObject_GetAttr(m, d, fi)
	a = m.M
	ad = jA
	goto cg
ch:
	jB = *(*int32)(unsafe.Add(a, uint32(H)+4))
	jC = m.G43
	if jB == jC {
		goto ci
	}
	aP = H
	bk = 0
	fo = b + 48 | 4
	fp = -2147483647
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bk
	jD = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[198])))
	if ae == 0 {
		fD = bk
		fE = u
		fF = I
		fG = S
		fH = ad
		goto ck
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fq {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = fq + 1
cl:
	aQ = m.Env.PyObject_Vectorcall(m, aP, fo, fp, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aQ
	Fn7424(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	fr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fr {
		goto aA
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fs
	if fs != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aA:
	ft = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ft {
		goto aB
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fu
	if fu != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aB:
	fv = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fv {
		goto aC
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fw
	if fw != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aC:
	fx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fx {
		goto aD
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fy
	if fy != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aD:
	fz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fz {
		goto aE
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fA
	if fA != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aE:
	fB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fB {
		goto aF
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fC
	if fC != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aF:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	if aQ != 0 {
		goto bt
	}
	fD = ay
	fE = ay
	fF = ay
	fG = ay
	fH = ay
ck:
	bl = E
	bm = fD
	bn = fE
	bo = 1168
	bp = F
	bq = G
	br = fF
	bs = fG
	bt = fH
	bu = R
	goto A
ci:
	bi = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(H)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fk {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fk + 1
cm:
	fl = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fl {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fl + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	fm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fm {
		goto aG
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fn
	if fn != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aG:
	aP = bj
	bk = bi
	fo = b + 48
	fp = 2
	goto cj
}
func Fn8309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bU, fS, b, fT, bk, bl, bV, bm, fU, fV, E, aT, fW, fX, fY, aU int32
	var bW, c, bX, bY, fZ, bn, f0, ac, bZ, aV, f1, f2, f3, b0, b1, b2 int32
	var f4, f5, f6, b3, v, f7, f8, bo, bp, b4, b5, b6, b7, b8, ad, R int32
	var b9, ca, d, cb, cc, cd, ce, f9, ga, gb, gc, cf, cg, ch, ci, gd int32
	var ge, y, gf, cj, gg, ck, gh, gi, p, cl, cm, gj, S, cn, gk, gl int32
	var co, z, cp, cq, cr, gm, gn, cs, gp, gq, gr, gs, ct, gt, gu, bq int32
	var br, cu, cv, cw, cx, bs, cy, cz, ae, af, cA, cB, cC, cD, aW, ag int32
	var cE, cF, cG, bt, j, cH, gv, cI, gw, gx, gy, gz, ah, bu, cJ, cK int32
	var gA, cL, gB, gC, gD, gE, gF, cM, gG, cN, gH, ai, cO, gI, cP, aX int32
	var cQ, cR, gJ, gK, A, gL, cS, gM, cT, gN, gO, q, cU, cV, gP, T int32
	var cW, gQ, gR, cX, B, cY, cZ, c0, gS, gT, c1, gU, gV, gW, gX, gY int32
	var gZ, bv, bw, c2, c3, c4, c5, aj, bx, c6, c7, ak, c8, c9, da, db int32
	var aY, al, dc, dd, de, df, g0, by, g1, am, dg, dh, g2, g3, g4, di int32
	var n, g5, dj, g6, dk, bz, g7, g8, bA, dl, g9, ha, hb, hc, dm, dn int32
	var s, do, dp, hd, he, dq, aZ, dr, hf, ds, hg, hh, hi, bB, a0, dt int32
	var du, dv, dw, dx, dy, dz, hj, hk, hl, hm, hn, dA, ho, hp, t, dB int32
	var dC, dD, hq, bC, hr, an, dE, dF, hs, ht, hu, dG, w, hv, hw, bD int32
	var bE, dH, dI, dJ, dK, dL, ao, U, dM, l, dN, dO, dP, dQ, dR, hx int32
	var hy, dS, dT, a1, dU, hz, dV, bF, dW, dX, ap, hA, hB, hC, hD, bG int32
	var dY, dZ, d0, hE, hF, hG, a2, d1, bH, d2, bI, d3, d4, aq, ar, d5 int32
	var d6, o, d7, d8, hH, bJ, F, as, hI, hJ, d9, ea, eb, ec, ed, e int32
	var f, ee, ef, hK, hL, eg, a3, eh, hM, hN, hO, hP, ei, a4, ej, ek int32
	var hQ, hR, hS, hT, el, em, at, k, hU, en, hV, hW, hX, hY, au, bK int32
	var eo, ep, hZ, eq, h0, h1, h2, h3, h4, er, h5, es, h6, av, et, h7 int32
	var eu, a5, ev, ew, h8, h9, C, ia, ex, ib, ey, ic, id, r, ez, eA int32
	var eB, ie, V, eC, ig, ih, D, eD, eE, eF, ii, ij, eG, ik, il, im int32
	var in, io, ip, bL, bM, eH, eI, eJ, eK, bN, eL, eM, aw, ax, eN, eO int32
	var eP, eQ, eR, eS, eT, eU, iq, bO, ir, ay, eV, eW, is, it, iu, eX int32
	var x, iv, eY, iw, eZ, bP, ix, iy, bQ, e0, iz, iA, iB, iC, e1, e2 int32
	var u, e3, e4, iD, iE, e5, a6, e6, iF, iG, iH, iI, e7, a7, e8, e9 int32
	var fa, fb, fc, fd, fe, iJ, iK, iL, iM, iN, iO, iP, bR, a8, ff, a9 int32
	var ba, fg, fh, fi, iQ, fj, fk, iR, iS, iT, bS, bT, fl, az, aA, aB int32
	var bb, fm, fn, fo, fp, fq, fr, g, h, i, fs, ft, fu, fv, fw, fx int32
	var aC, aD, aE, aF, aG, aH, fy, fz, fA, fB, aI, aJ, aK, aL, aM, aN int32
	var fC, fD, W, X, Y, Z, aa, G, H, I, J, K, fE, fF, aO, aP int32
	var aQ, aR, L, N, O, P, fG, fH, bc, bd, be, fI, bf, bg, ab, fJ int32
	var fK, fL, fM, bh, bi, fN, fO, Q, bj, fP, fQ, fR, aS int32
	var iU int64
	_, _, _, _, _, _, _, _, _, _ = fY, f3, gs, gX, hn, hD, hG, in, iN, iT
	bU = 0
	fS = m.G0
	b = fS - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bU
	fT = m.G1
	iU = *(*int64)(unsafe.Add(a, uint32(fT)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iU
	if l3 == bU {
		goto E
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bk < 0 {
		goto b
	}
	if bk == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto aP
	default:
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	aV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aV + 47467
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aV + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aV + 98896
	f1 = m.G10
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = m.Env.PyErr_Format(m, f2, aV+98279, b+128)
	a = m.M
b:
	fR = m.G1
	Fn7966(m, fR+47440, 2087, fR+1698)
	a = m.M
	aS = 0
g:
	m.G0 = b + 192
	return aS
h:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bj == 0 {
		aS = Q
		goto g
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fP {
		aS = Q
		goto g
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fQ
	if fQ != 0 {
		aS = Q
		goto g
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	aS = Q
	goto g
G:
	fN = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fN {
		Q = bh
		goto h
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fO
	if fO != 0 {
		Q = bh
		goto h
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	Q = bh
	goto h
r:
	fJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fJ {
		goto H
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fK
	if fK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	if ab == 0 {
		goto s
	}
	fL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fL {
		goto s
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fM
	if fM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
s:
	if bg == 0 {
		Q = bf
		goto h
	}
	bh = bf
	bi = bg
	goto G
i:
	fI = m.G1
	Fn7966(m, fI+47440, be, fI+1698)
	a = m.M
	bf = 0
	bg = bc
	ab = bd
	goto r
c:
	fG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fG {
		bc = L
		bd = N
		be = P
		goto i
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fH
	if fH != 0 {
		bc = L
		bd = N
		be = P
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	bc = L
	bd = N
	be = P
	goto i
j:
	if aQ == 0 {
		bc = aO
		bd = aP
		be = aR
		goto i
	}
	L = aO
	N = aP
	O = aQ
	P = aR
	goto c
d:
	fE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fE {
		aO = H
		aP = I
		aQ = J
		aR = K
		goto j
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fF
	if fF != 0 {
		aO = H
		aP = I
		aQ = J
		aR = K
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	aO = H
	aP = I
	aQ = J
	aR = K
	goto j
e:
	if W == 0 {
		aO = X
		aP = Y
		aQ = Z
		aR = aa
		goto j
	}
	G = W
	H = X
	I = Y
	J = Z
	K = aa
	goto d
t:
	fC = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fC {
		W = aI
		X = aJ
		Y = aL
		Z = aM
		aa = aN
		goto e
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fD
	if fD != 0 {
		W = aI
		X = aJ
		Y = aL
		Z = aM
		aa = aN
		goto e
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	W = aI
	X = aJ
	Y = aL
	Z = aM
	aa = aN
	goto e
I:
	fB = 0
	aI = fB
	aJ = c
	aK = fy
	aL = fB
	aM = fz
	aN = fA
	goto t
k:
	if aE == 0 {
		W = aC
		X = aD
		Y = aF
		Z = aG
		aa = aH
		goto e
	}
	aI = aC
	aJ = aD
	aK = aE
	aL = aF
	aM = aG
	aN = aH
	goto t
J:
	aC = ft
	aD = fu
	aE = fv
	aF = fw
	aG = 0
	aH = fx
	goto k
a:
	fs = m.G1
	Fn7966(m, fs+47440, g, fs+1698)
	a = m.M
	bf = 0
	bg = h
	ab = i
	goto r
K:
	if ci != 0 {
		goto aR
	}
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[202])))
	y = Fn7955(m, ge)
	a = m.M
	if y != 0 {
		goto aS
	}
	g = 2092
	h = c
	i = 0
	goto a
u:
	ch = m.G1
	Fn7966(m, ch+47440, 2090, ch+1698)
	a = m.M
	bh = 0
	bi = c
	goto G
v:
	f7 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f8 = m.G43
	if f7 == f8 {
		goto aT
	}
	b8 = b + 188
	ad = v
	R = 0
	b9 = -2147483648
aU:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = R
	d = Fn7958(m, ad, b8, b9)
	a = m.M
	if R == ca {
		goto w
	}
	cb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cb {
		goto w
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cc
	if cc != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
w:
	cd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cd {
		goto L
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ce
	if ce != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
L:
	if d == 0 {
		goto u
	}
	f9 = m.G31
	if c == f9 {
		goto M
	}
	ga = m.G30
	if c == ga {
		goto M
	}
	gb = m.G5
	if c != gb {
		goto aV
	}
M:
	gc = m.G31
	ci = base.B2i32(c == gc)
	goto K
aW:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto aX
	}
	f4 = m.G11
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_GivenExceptionMatches(m, b2, f5)
	a = m.M
	if f6 == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	b3 = Fn7969(m, bn)
	a = m.M
	if b3 == 0 {
		goto u
	}
	v = b3
	goto v
aY:
	if E == 0 {
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b0 {
		goto b
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b1
	if b1 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto b
x:
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bX {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bX + 1
aZ:
	bY = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[200])))
	bn = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[201])))
	f0 = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, fZ, bn, f0)
	a = m.M
	if ac == 0 {
		goto aW
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bZ {
		v = ac
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bZ + 1
	v = ac
	goto v
E:
	if l2 != 1 {
		goto aQ
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bW = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bW {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bW + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aU
	c = aU
	goto x
F:
	bm = 0
	fU = m.G1
	fV = Fn8112(m, l3, l1+l2<<2, b+184, bm, b+180, l2, bk, fU+47467, bm)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if fV < bm {
		goto aY
	}
	if l2 != 0 {
		c = E
		goto x
	}
	if E != 0 {
		c = E
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b+176))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 1
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aT + 47467
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aT + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aT + 98896
	fW = m.G10
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_Format(m, fX, aT+98279, b+160)
	a = m.M
	goto b
aP:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bV {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = bV + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bl
	goto F
aT:
	bo = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < b4 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = b4 + 1
a2:
	b5 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < b5 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = b5 + 1
a3:
	b6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b6 {
		goto N
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b7
	if b7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	b8 = b + 184
	ad = bo
	R = bp
	b9 = 1
	goto aU
aV:
	cf = 0
	cg = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if cf <= cg {
		ci = cg
		goto K
	}
	g = 2091
	h = c
	i = cf
	goto a
aR:
	bt = 0
	j = Fn8133(m, c, bt, bt)
	a = m.M
	if j != 0 {
		goto a4
	}
	g = 2094
	h = c
	i = bt
	goto a
aS:
	gf = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[203])))
	gg = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(gg)+72))
	if ck == 0 {
		goto a5
	}
	gh = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, y, cj)
	a = m.M
	p = gh
a6:
	if p != 0 {
		goto a7
	}
	fy = y
	fz = 0
	fA = 2092
	goto I
a5:
	gi = m.Env.PyObject_GetAttr(m, y, cj)
	a = m.M
	p = gi
	goto a6
a7:
	cl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cl {
		goto O
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cm
	if cm != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	gj = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[204])))
	cn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cn {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cn + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = S
	co = 0
	z = m.Env.PyObject_VectorcallMethod(m, gl, b+184, int32(-2147483646), co)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cp {
		goto P
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cq
	if cq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
P:
	if z == 0 {
		L = c
		N = co
		O = p
		P = 2093
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gm = m.G17
	if cr == gm {
		goto a9
	}
	gn = m.G5
	if z != gn {
		cs = m.G1
		gp = *(*int32)(unsafe.Add(a, uint32(cr)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = cs + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = gp
		gq = m.G10
		gr = *(*int32)(unsafe.Add(a, uint32(gq)))
		gs = m.Env.PyErr_Format(m, gr, cs+24481, b)
		a = m.M
		ct = 0
		aC = ct
		aD = c
		aE = z
		aF = ct
		aG = p
		aH = 2093
		goto k
	}
a9:
	gt = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gu = m.G43
	if gt == gu {
		goto ba
	}
	bs = 0
	cy = b + 188
	cz = -2147483647
	ae = p
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = z
	af = Fn7958(m, ae, cy, cz)
	a = m.M
	Fn7932(m, bs)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cA {
		goto Q
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cB
	if cB != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	cC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cC {
		goto R
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cD
	if cD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
R:
	aW = 2092
	ag = 0
	if af == ag {
		g = aW
		h = c
		i = ag
		goto a
	}
	cE = 0
	Fn8001(m, af, cE, cE)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cF {
		g = aW
		h = c
		i = ag
		goto a
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cG
	if cG != 0 {
		g = aW
		h = c
		i = ag
		goto a
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	g = aW
	h = c
	i = ag
	goto a
ba:
	bq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	br = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cu {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cu + 1
bc:
	cv = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cv {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cv + 1
bd:
	cw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cw {
		goto S
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cx
	if cx != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	bs = br
	cy = b + 184
	cz = 2
	ae = bq
	goto bb
a4:
	cH = 0
	gv = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[206])))
	if j == cI {
		aX = cH
		goto y
	}
	gw = m.G5
	if j == gw {
		goto T
	}
	gx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gy = m.G17
	if gx != gy {
		goto be
	}
	gz = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if gz != 1 {
		goto T
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bu = ah & 32
	cJ = int32(uint32(ah)>>2) & 7
	if cJ == 1 {
		goto bf
	}
	if cJ != 2 {
		goto bg
	}
	if bu == 0 {
		goto bh
	}
	if ah&64 != 0 {
		goto bi
	}
	cK = 28
bj:
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(j+cK))))
	ai = gA
l:
	if ai == 91 {
		aX = cH
		goto y
	}
T:
	aX = 1
y:
	cQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cQ {
		goto U
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cR
	if cR != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
U:
	if aX == 0 {
		goto bk
	}
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[202])))
	A = Fn7955(m, gK)
	a = m.M
	if A != 0 {
		goto bl
	}
	g = 2095
	h = c
	i = 0
	goto a
V:
	g = 2098
	h = c
	i = 0
	goto a
W:
	fq = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fq {
		goto X
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fr
	if fr != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
X:
	aC = 0
	aD = fn
	aE = fm
	aF = 0
	aG = fo
	aH = fp
	goto k
f:
	bb = az
	fm = aA
	fn = c
	fo = 0
	fp = aB
	goto W
be:
	cO = 0
	gI = m.Env.PyObject_RichCompare(m, j, cI, int32(3))
	a = m.M
	cP = Fn8148(m, gI)
	a = m.M
	if cO <= cP {
		aX = cP
		goto y
	}
	az = j
	aA = cO
	aB = 2094
	goto f
bg:
	if bu == 0 {
		goto bm
	}
	if ah&64 != 0 {
		goto bn
	}
	cM = 28
bo:
	cN = j + cM
bp:
	gH = *(*int32)(unsafe.Add(a, uint32(cN)))
	ai = gH
	goto l
bh:
	gE = *(*int32)(unsafe.Add(a, uint32(j)+28))
	gF = int32(*(*uint16)(unsafe.Add(a, uint32(gE))))
	ai = gF
	goto l
bf:
	if bu == 0 {
		goto bq
	}
	if ah&64 != 0 {
		goto br
	}
	cL = 28
bs:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(j+cL))))
	ai = gB
	goto l
bi:
	cK = 20
	goto bj
bq:
	gC = *(*int32)(unsafe.Add(a, uint32(j)+28))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(gC))))
	ai = gD
	goto l
br:
	cL = 20
	goto bs
bm:
	gG = *(*int32)(unsafe.Add(a, uint32(j)+28))
	cN = gG
	goto bp
bn:
	cM = 20
	goto bo
bk:
	df = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[200])))
	by = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[207])))
	g1 = *(*int32)(unsafe.Add(a, uint32(by)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, g0, by, g1)
	a = m.M
	if am == 0 {
		goto bt
	}
	dg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dg {
		n = am
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dg + 1
	n = am
Y:
	g5 = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[208])))
	g6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(g6)+64))
	if dk == 0 {
		goto bu
	}
	bz = 2098
	g7 = m.G1
	g8 = m.Env.Py_EnterRecursiveCall(m, g7+15237)
	a = m.M
	if g8 == 0 {
		goto bv
	}
	az = n
	aA = 0
	aB = bz
	goto f
bl:
	gL = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[203])))
	gM = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(gM)+72))
	if cT == 0 {
		goto bw
	}
	gN = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, A, cS)
	a = m.M
	q = gN
bx:
	if q != 0 {
		goto by
	}
	fy = A
	fz = 0
	fA = 2095
	goto I
bw:
	gO = m.Env.PyObject_GetAttr(m, A, cS)
	a = m.M
	q = gO
	goto bx
by:
	cU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cU {
		goto Z
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cV
	if cV != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Z:
	gP = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[209])))
	cW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cW {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cW + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = T
	cX = 0
	B = m.Env.PyObject_VectorcallMethod(m, gR, b+184, int32(-2147483646), cX)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cY {
		goto aa
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cZ
	if cZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aa:
	if B == 0 {
		G = q
		H = c
		I = cX
		J = 0
		K = 2097
		goto d
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gS = m.G17
	if c0 == gS {
		goto bA
	}
	gT = m.G5
	if B != gT {
		c1 = m.G1
		gU = *(*int32)(unsafe.Add(a, uint32(c0)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = c1 + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+116)) = gU
		gV = m.G10
		gW = *(*int32)(unsafe.Add(a, uint32(gV)))
		gX = m.Env.PyErr_Format(m, gW, c1+24481, b+112)
		a = m.M
		ft = q
		fu = c
		fv = B
		fw = 0
		fx = 2097
		goto J
	}
bA:
	gY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gZ = m.G43
	if gY == gZ {
		goto bB
	}
	aj = q
	bx = 0
	c6 = b + 188
	c7 = -2147483647
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = B
	ak = Fn7958(m, aj, c6, c7)
	a = m.M
	Fn7932(m, bx)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c8 {
		goto ab
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c9
	if c9 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ab:
	da = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < da {
		goto ac
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = db
	if db != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ac:
	aY = 2095
	al = 0
	if ak == al {
		g = aY
		h = c
		i = al
		goto a
	}
	dc = 0
	Fn8001(m, ak, dc, dc)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dd {
		g = aY
		h = c
		i = al
		goto a
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = de
	if de != 0 {
		g = aY
		h = c
		i = al
		goto a
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	g = aY
	h = c
	i = al
	goto a
bB:
	bv = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(q)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < c2 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = c2 + 1
bD:
	c3 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < c3 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = c3 + 1
bE:
	c4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c4 {
		goto ad
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c5
	if c5 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ad:
	aj = bv
	bx = bw
	c6 = b + 184
	c7 = 2
	goto bC
bt:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh == 0 {
		goto bF
	}
	g2 = m.G11
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_GivenExceptionMatches(m, dh, g3)
	a = m.M
	if g4 == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	di = Fn7969(m, by)
	a = m.M
	if di == 0 {
		goto V
	}
	n = di
	goto Y
ae:
	do = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < do {
		goto af
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dp
	if dp != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
af:
	hd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	he = m.G20
	if hd != he {
		goto bG
	}
	dq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dq <= aZ {
		goto ag
	}
	if aZ <= dq>>1 {
		goto ag
	}
	dr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dr {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dr + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aZ + 1
	hf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(hf+aZ<<2))) = s
m:
	dv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dv {
		goto ah
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dw
	if dw != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ah:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+56))
	if dy == 0 {
		goto bI
	}
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	if dz != 0 {
		goto bJ
	}
bI:
	hj = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hj
	hk = m.G1
	hl = m.G10
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_Format(m, hm, hk+67404, b+16)
	a = m.M
	g = 2099
	h = c
	i = 0
	goto a
bu:
	dm = 0
	dn = m.Env.PyObject_Call(m, n, dj, dm)
	a = m.M
	if dn != 0 {
		s = dn
		goto ae
	}
	az = n
	aA = dm
	aB = 2098
	goto f
bv:
	bA = 0
	dl = m.T0[dk].(func(*base.Module, int32, int32, int32) int32)(m, n, dj, bA)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dl != 0 {
		s = dl
		goto ae
	}
	g9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g9 != 0 {
		az = n
		aA = bA
		aB = bz
		goto f
	}
	ha = m.G1
	hb = m.G12
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	m.Env.PyErr_SetString(m, hc, ha+46857)
	a = m.M
	az = n
	aA = bA
	aB = bz
	goto f
ai:
	G = s
	H = c
	I = fl
	J = 0
	K = 2098
	goto d
bG:
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d
	bB = 0
	a0 = m.Env.PyObject_VectorcallMethod(m, hi, b+184, int32(-2147483646), bB)
	a = m.M
	if a0 == bB {
		fl = bB
		goto ai
	}
	dt = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dt {
		goto m
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = du
	if du != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	goto m
ag:
	ds = 0
	hg = m.Env.PyList_Append(m, d, s)
	a = m.M
	if ds <= hg {
		goto m
	}
	fl = ds
	goto ai
bJ:
	dA = 0
	ho = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[211])))
	t = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, c, hp)
	a = m.M
	if t == 0 {
		g = 2099
		h = c
		i = dA
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dB {
		goto aj
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dC
	if dC != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	dD = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[200])))
	bC = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[212])))
	hr = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, hq, bC, hr)
	a = m.M
	if an == 0 {
		goto bK
	}
	dE = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dE {
		w = an
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dE + 1
	w = an
ak:
	hv = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hw = m.G43
	if hv == hw {
		goto bL
	}
	dL = b + 188
	ao = w
	U = 0
	dM = -2147483647
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = U
	l = Fn7958(m, ao, dL, dM)
	a = m.M
	if U == 0 {
		goto z
	}
	dN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dN {
		goto z
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dO
	if dO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
z:
	dP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dP {
		goto al
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dQ
	if dQ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
al:
	if l != 0 {
		goto bN
	}
	g = 2100
	h = t
	i = 0
	goto a
am:
	g = 2100
	h = t
	i = dA
	goto a
bK:
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF == 0 {
		goto bO
	}
	hs = m.G11
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_GivenExceptionMatches(m, dF, ht)
	a = m.M
	if hu == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	dG = Fn7969(m, bC)
	a = m.M
	if dG == 0 {
		goto am
	}
	w = dG
	goto ak
bL:
	bD = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dH {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dH + 1
bP:
	dI = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dI {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dI + 1
bQ:
	dJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dJ {
		goto an
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dK
	if dK != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
an:
	dL = b + 184
	ao = bD
	U = bE
	dM = 2
	goto bM
bN:
	dR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hx = m.G21
	if dR == hx {
		goto bR
	}
	hy = m.G20
	if dR != hy {
		goto bS
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if dS != 2 {
		ap = dS
		goto ao
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dU {
		dV = dT
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dU + 1
	hz = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dV = hz
bT:
	bF = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(bF)))
	if dW <= 1073741823 {
		bI = bF
		d3 = dW
		d4 = a1
		goto ap
	}
	aq = bF
	ar = a1
aq:
	d5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d5 {
		e = aq
		f = ar
		goto n
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d6
	if d6 == 0 {
		eb = l
		ec = aq
		ed = ar
		goto ar
	}
	e = aq
	f = ar
n:
	ee = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ee {
		goto as
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ef
	if ef != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
as:
	hK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hL = m.G20
	if hK != hL {
		goto bU
	}
	eg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eg <= a3 {
		goto at
	}
	if a3 <= eg>>1 {
		goto at
	}
	eh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eh {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eh + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a3 + 1
	hM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(hM+a3<<2))) = f
o:
	hQ = m.G31
	if e == hQ {
		goto au
	}
	hR = m.G30
	if e == hR {
		goto au
	}
	hS = m.G5
	if e != hS {
		goto bW
	}
au:
	hT = m.G31
	em = base.B2i32(e == hT)
bX:
	if em == 0 {
		goto bY
	}
	at = 0
	k = Fn8133(m, e, at, at)
	a = m.M
	if k == at {
		goto av
	}
	hU = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[213])))
	if k == en {
		a5 = at
		goto A
	}
	hV = m.G5
	if k == hV {
		goto aw
	}
	hW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hX = m.G17
	if hW != hX {
		goto bZ
	}
	hY = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if hY != 1 {
		goto aw
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bK = au & 32
	eo = int32(uint32(au)>>2) & 7
	if eo == 1 {
		goto b0
	}
	if eo != 2 {
		goto b1
	}
	if bK == 0 {
		goto b2
	}
	if au&64 != 0 {
		goto b3
	}
	ep = 28
b4:
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32(k+ep))))
	av = hZ
p:
	if av == 93 {
		a5 = at
		goto A
	}
aw:
	a5 = 1
A:
	ev = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ev {
		goto ax
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ew
	if ew != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ax:
	if a5 == 0 {
		goto b5
	}
bY:
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[202])))
	C = Fn7955(m, h9)
	a = m.M
	if C != 0 {
		goto b6
	}
	g = 2103
	h = e
	i = f
	goto a
B:
	G = l
	H = t
	I = bS
	J = 0
	K = bT
	goto d
ay:
	fh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fh {
		goto az
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fi
	if fi != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
az:
	iQ = Fn8220(m)
	a = m.M
	if iQ != 0 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fg
	fj = m.G1
	if F != 0 {
		goto b8
	}
	fk = 24710
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fj + fk
	iR = m.G25
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = m.Env.PyErr_Format(m, iS, fj+49421, b+96)
	a = m.M
b7:
	ft = 0
	fu = t
	fv = F
	fw = 0
	fx = 2100
	goto J
ar:
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
	e = ec
	f = ed
	goto n
ca:
	d7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d7 {
		goto aA
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d8
	if d8 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aA:
	hH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(hH)+112))
	F = m.T0[bJ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if F != 0 {
		goto cb
	}
	fg = 0
	goto ay
aB:
	bS = 0
	bT = 2100
	goto B
bS:
	o = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if o != 0 {
		goto ca
	}
	goto aB
ap:
	*(*int32)(unsafe.Add(a, uint32(bI))) = d3 + 1
	aq = bI
	ar = d4
	goto aq
cc:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < d1 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = d1 + 1
cd:
	bH = *(*int32)(unsafe.Add(a, uint32(l)+20))
	d2 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741824 <= d2 {
		aq = bH
		ar = a2
		goto aq
	}
	bI = bH
	d3 = d2
	d4 = a2
	goto ap
ao:
	if ap < 3 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	hA = m.G1
	hB = m.G25
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = m.Env.PyErr_Format(m, hC, hA+98363, b+64)
	a = m.M
	goto aB
bR:
	dX = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if dX == 2 {
		goto cc
	}
	ap = dX
	goto ao
ce:
	bG = 0
	dY = 2100
	if ap < bG {
		bS = bG
		bT = dY
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	dZ = m.G1
	if ap == 1 {
		goto cf
	}
	d0 = 24710
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dZ + d0
	hE = m.G25
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_Format(m, hF, dZ+49421, b+80)
	a = m.M
	bS = bG
	bT = dY
	goto B
cf:
	d0 = 98896
	goto cg
cb:
	as = m.T0[bJ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if as == 0 {
		fg = 1
		goto ay
	}
	hI = m.T0[bJ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	hJ = Fn8223(m, hI, 2)
	a = m.M
	if !(0 <= hJ) {
		bb = as
		fm = F
		fn = t
		fo = o
		fp = 2100
		goto W
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d9 {
		e = as
		f = F
		goto n
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ea
	if ea != 0 {
		e = as
		f = F
		goto n
	}
	eb = o
	ec = as
	ed = F
	goto ar
aC:
	g = 2101
	h = e
	i = f
	goto a
bU:
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d
	ei = 0
	a4 = m.Env.PyObject_VectorcallMethod(m, hP, b+184, int32(-2147483646), ei)
	a = m.M
	if a4 == ei {
		goto aC
	}
	ej = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ej {
		goto o
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ek
	if ek != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	goto o
at:
	hN = m.Env.PyList_Append(m, d, f)
	a = m.M
	if 0 <= hN {
		goto o
	}
	goto aC
b5:
	eU = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[200])))
	bO = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[207])))
	ir = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, iq, bO, ir)
	a = m.M
	if ay == 0 {
		goto ch
	}
	eV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eV {
		x = ay
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = eV + 1
	x = ay
aD:
	iv = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[214])))
	iw = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(iw)+64))
	if eZ == 0 {
		goto ci
	}
	bP = 2106
	ix = m.G1
	iy = m.Env.Py_EnterRecursiveCall(m, ix+15237)
	a = m.M
	if iy == 0 {
		goto cj
	}
	a9 = 0
	ba = bP
C:
	G = x
	H = e
	I = f
	J = a9
	K = ba
	goto d
bZ:
	et = 0
	h7 = m.Env.PyObject_RichCompare(m, k, en, int32(3))
	a = m.M
	eu = Fn8148(m, h7)
	a = m.M
	if et <= eu {
		a5 = eu
		goto A
	}
	W = k
	X = e
	Y = f
	Z = et
	aa = 2102
	goto e
b1:
	if bK == 0 {
		goto ck
	}
	if au&64 != 0 {
		goto cl
	}
	er = 28
cm:
	es = k + er
cn:
	h6 = *(*int32)(unsafe.Add(a, uint32(es)))
	av = h6
	goto p
b2:
	h3 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	h4 = int32(*(*uint16)(unsafe.Add(a, uint32(h3))))
	av = h4
	goto p
b0:
	if bK == 0 {
		goto co
	}
	if au&64 != 0 {
		goto cp
	}
	eq = 28
cq:
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(k+eq))))
	av = h0
	goto p
av:
	g = 2102
	h = e
	i = f
	goto a
bW:
	el = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if el < 0 {
		goto av
	}
	em = el
	goto bX
b3:
	ep = 20
	goto b4
co:
	h1 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(h1))))
	av = h2
	goto p
cp:
	eq = 20
	goto cq
ck:
	h5 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	es = h5
	goto cn
cl:
	er = 20
	goto cm
b6:
	ia = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[203])))
	ib = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(ib)+72))
	if ey == 0 {
		goto cr
	}
	ic = m.T0[ey].(func(*base.Module, int32, int32) int32)(m, C, ex)
	a = m.M
	r = ic
cs:
	if r != 0 {
		goto ct
	}
	ez = 0
	aI = ez
	aJ = e
	aK = C
	aL = f
	aM = ez
	aN = 2103
	goto t
cr:
	id = m.Env.PyObject_GetAttr(m, C, ex)
	a = m.M
	r = id
	goto cs
ct:
	eA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eA {
		goto aE
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eB
	if eB != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aE:
	ie = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[215])))
	eC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eC {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = eC + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = V
	D = m.Env.PyObject_VectorcallMethod(m, ih, b+184, int32(-2147483646), int32(0))
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eD {
		goto aF
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eE
	if eE != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aF:
	if D == 0 {
		L = e
		N = f
		O = r
		P = 2105
		goto c
	}
	eF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ii = m.G17
	if eF == ii {
		goto cv
	}
	ij = m.G5
	if D != ij {
		eG = m.G1
		ik = *(*int32)(unsafe.Add(a, uint32(eF)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = eG + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = ik
		il = m.G10
		im = *(*int32)(unsafe.Add(a, uint32(il)))
		in = m.Env.PyErr_Format(m, im, eG+24481, b+32)
		a = m.M
		aC = 0
		aD = e
		aE = D
		aF = f
		aG = r
		aH = 2105
		goto k
	}
cv:
	io = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ip = m.G43
	if io == ip {
		goto cw
	}
	bN = 0
	eL = b + 188
	eM = -2147483647
	aw = r
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = D
	ax = Fn7958(m, aw, eL, eM)
	a = m.M
	Fn7932(m, bN)
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eN {
		goto aG
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eO
	if eO != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aG:
	eP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eP {
		goto aH
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eQ
	if eQ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aH:
	if ax == 0 {
		goto D
	}
	eR = 0
	Fn8001(m, ax, eR, eR)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eS {
		goto D
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eT
	if eT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
D:
	g = 2103
	h = e
	i = f
	goto a
cw:
	bL = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(r)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eH {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eH + 1
cy:
	eI = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < eI {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = eI + 1
cz:
	eJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eJ {
		goto aI
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eK
	if eK != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aI:
	bN = bM
	eL = b + 184
	eM = 2
	aw = bL
	goto cx
aJ:
	g = 2106
	h = e
	i = f
	goto a
ch:
	eW = m.Env.PyErr_Occurred(m)
	a = m.M
	if eW == 0 {
		goto cA
	}
	is = m.G11
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = m.Env.PyErr_GivenExceptionMatches(m, eW, it)
	a = m.M
	if iu == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cA:
	eX = Fn7969(m, bO)
	a = m.M
	if eX == 0 {
		goto aJ
	}
	x = eX
	goto aD
aK:
	e3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e3 {
		goto aL
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e4
	if e4 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aL:
	iD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iE = m.G20
	if iD != iE {
		goto cB
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e5 <= a6 {
		goto aM
	}
	if a6 <= e5>>1 {
		goto aM
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e6 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = e6 + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a6 + 1
	iF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(iF+a6<<2))) = u
q:
	fa = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fa {
		goto aN
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fb
	if fb != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aN:
	fc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+56))
	if fd == 0 {
		goto cD
	}
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	if fe != 0 {
		goto cE
	}
cD:
	iJ = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iJ
	iK = m.G1
	iL = m.G10
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = m.Env.PyErr_Format(m, iM, iK+67404, b+48)
	a = m.M
cF:
	g = 2107
	h = e
	i = f
	goto a
ci:
	e1 = 0
	e2 = m.Env.PyObject_Call(m, x, eY, e1)
	a = m.M
	if e2 != 0 {
		u = e2
		goto aK
	}
	a9 = e1
	ba = 2106
	goto C
cj:
	bQ = 0
	e0 = m.T0[eZ].(func(*base.Module, int32, int32, int32) int32)(m, x, eY, bQ)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if e0 != 0 {
		u = e0
		goto aK
	}
	iz = m.Env.PyErr_Occurred(m)
	a = m.M
	if iz != 0 {
		a9 = bQ
		ba = bP
		goto C
	}
	iA = m.G1
	iB = m.G12
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	m.Env.PyErr_SetString(m, iC, iA+46857)
	a = m.M
	a9 = bQ
	ba = bP
	goto C
aO:
	L = e
	N = f
	O = u
	P = 2106
	goto c
cB:
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d
	e7 = 0
	a7 = m.Env.PyObject_VectorcallMethod(m, iI, b+184, int32(-2147483646), e7)
	a = m.M
	if a7 == e7 {
		goto aO
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < e8 {
		goto q
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = e9
	if e9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	goto q
aM:
	iG = m.Env.PyList_Append(m, d, u)
	a = m.M
	if 0 <= iG {
		goto q
	}
	goto aO
cG:
	a8 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a8 != 0 {
		goto cH
	}
	L = e
	N = f
	O = bR
	P = 2107
	goto c
cE:
	iO = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[211])))
	bR = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, e, iP)
	a = m.M
	if bR != 0 {
		goto cG
	}
	goto cF
cH:
	ff = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ff {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ff + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(a8)+20)) = bR
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = d
	bf = a8
	bg = e
	ab = f
	goto r
b8:
	fk = 98896
	goto b9
}
func Fn8322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cj, gO, b, gP, bC, bD, ck, bE, gQ, gR, E, a5, gS, gT, gU, a6 int32
	var cl, e, cm, cn, gV, bF, gW, ah, co, a7, gX, gY, gZ, cp, cq, cr int32
	var g0, g1, g2, cs, v, g3, g4, bG, bH, ct, cu, cv, cw, cx, ai, S int32
	var cy, cz, d, cA, cB, cC, cD, g5, g6, g7, g8, cE, cF, cG, cH, a8 int32
	var F, cI, g9, bI, ha, aj, cJ, cK, hb, hc, hd, cL, G, cM, cN, cO int32
	var cP, cQ, cR, cS, he, bJ, hf, ak, cT, cU, hg, hh, hi, cV, w, hj int32
	var hk, bK, bL, cW, cX, cY, cZ, al, c0, T, c1, i, c2, c3, c4, c5 int32
	var c6, hl, hm, c7, c8, a9, c9, hn, da, bM, db, dc, am, ho, hp, hq int32
	var hr, bN, dd, de, df, hs, ht, hu, ba, dg, bO, dh, bP, di, dj, an int32
	var ao, dk, dl, o, dm, dn, hv, bQ, H, ap, do, hw, hx, dp, dq, dr int32
	var ds, dt, s, l, du, dv, hy, hz, dw, bb, dx, hA, hB, hC, hD, dy int32
	var bc, dz, dA, dB, dC, dD, hE, dE, dF, hF, hG, hH, dG, bR, bS, dH int32
	var c, f, hI, hJ, hK, hL, dI, dJ, bT, I, dK, hM, bU, hN, aq, dL int32
	var dM, hO, hP, hQ, dN, J, dO, dP, dQ, dR, dS, dT, hR, hS, z, hT int32
	var dU, hU, dV, hV, hW, r, dW, dX, dY, hX, U, dZ, hY, hZ, A, d0 int32
	var d1, d2, h0, h1, d3, h2, h3, h4, h5, h6, h7, bV, bW, d4, d5, d6 int32
	var d7, d8, bX, d9, ar, as, ea, eb, ec, ed, bd, ee, ef, eg, eh, h8 int32
	var bY, h9, at, ei, ej, ia, ib, ic, ek, x, id, ie, bZ, b0, el, em int32
	var en, eo, au, V, ep, eq, j, er, es, et, eu, ev, ig, ih, ew, ex int32
	var be, ey, ii, ez, b1, eA, eB, av, ij, ik, il, im, b2, eC, eD, eE int32
	var in, io, ip, bf, eF, b3, eG, eH, b4, eI, aw, ax, eJ, eK, p, eL int32
	var eM, iq, b5, K, ay, ir, is, eN, eO, eP, eQ, eR, eS, eT, eU, eV int32
	var g, h, eW, eX, eY, eZ, it, iu, e0, bg, e1, iv, iw, ix, iy, e2 int32
	var bh, e3, e4, iz, iA, iB, iC, e5, e6, b6, L, e7, iD, b7, iE, az int32
	var e8, e9, iF, iG, iH, fa, N, fb, fc, fd, fe, ff, fg, fh, iI, b8 int32
	var iJ, aA, fi, fj, iK, iL, iM, fk, y, iN, iO, b9, ca, fl, fm, fn int32
	var fo, W, aB, fp, fq, k, fr, fs, ft, fu, fv, iP, iQ, fw, fx, bi int32
	var fy, iR, fz, cb, fA, fB, aC, iS, iT, iU, iV, fC, fD, fE, iW, iX int32
	var iY, bj, fF, cc, fG, fH, cd, fI, aD, aE, fJ, fK, q, fL, fM, iZ int32
	var ce, O, aF, fN, i0, i1, fO, fP, fQ, fR, fS, t, n, fT, fU, fV int32
	var fW, i2, i3, fX, bk, fY, i4, i5, i6, i7, fZ, bl, f0, f1, f2, f3 int32
	var f4, i8, f5, f6, i9, ja, jb, bm, f7, f8, f9, ga, cf, u, P, bn int32
	var gb, gc, cg, gd, ge, gf, jc, gg, gh, jd, je, jf, ch, ci, B, C int32
	var D, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, Q, aG, aH int32
	var aI, aJ, aK, aL, gv, gw, X, Y, Z, aa, ab, ac, bo, bp, bq, br int32
	var bs, bt, gx, gy, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, gz, gA int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, gB, gC, bu, bv, bw, gD, ad, ae int32
	var af, gE, bx, by, ag, gF, gG, gH, gI, bz, bA, gJ, gK, R, bB, gL int32
	var gM, gN, a4 int32
	var jg int64
	_, _, _, _, _, _, _, _, _, _, _, _ = gU, gZ, hr, hu, hH, h5, im, ip, iV, iY, jb, jf
	cj = 0
	gO = m.G0
	b = gO - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cj
	gP = m.G1
	jg = *(*int64)(unsafe.Add(a, uint32(gP)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jg
	if l3 == cj {
		goto J
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bC < 0 {
		goto b
	}
	if bC == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto bc
	default:
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(b+176))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 1
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a7 + 58290
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a7 + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a7 + 98896
	gX = m.G10
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_Format(m, gY, a7+98279, b+160)
	a = m.M
b:
	gN = m.G1
	Fn7966(m, gN+58263, 2420, gN+1698)
	a = m.M
	a4 = 0
i:
	m.G0 = b + 224
	return a4
j:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if bB == 0 {
		a4 = R
		goto i
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gL {
		a4 = R
		goto i
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gM
	if gM != 0 {
		a4 = R
		goto i
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	a4 = R
	goto i
L:
	gJ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gJ {
		R = bz
		goto j
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gK
	if gK != 0 {
		R = bz
		goto j
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	R = bz
	goto j
r:
	gF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gF {
		goto M
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gG
	if gG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	if ag == 0 {
		goto s
	}
	gH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gH {
		goto s
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gI
	if gI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
s:
	if by == 0 {
		R = bx
		goto j
	}
	bz = bx
	bA = by
	goto L
c:
	gE = m.G1
	Fn7966(m, gE+58263, ae, gE+1698)
	a = m.M
	bx = 0
	by = ad
	ag = af
	goto r
k:
	gD = m.G1
	Fn7966(m, gD+58263, bw, gD+1698)
	a = m.M
	bx = 0
	by = bu
	ag = bv
	goto r
t:
	gB = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gB {
		bu = a0
		bv = a1
		bw = a2
		goto k
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gC
	if gC != 0 {
		bu = a0
		bv = a1
		bw = a2
		goto k
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	bu = a0
	bv = a1
	bw = a2
	goto k
l:
	if aZ == 0 {
		bu = aW
		bv = aX
		bw = aY
		goto k
	}
	a0 = aW
	a1 = aX
	a2 = aY
	a3 = aZ
	goto t
u:
	gz = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gz {
		aW = aR
		aX = aT
		aY = aU
		aZ = aV
		goto l
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gA
	if gA != 0 {
		aW = aR
		aX = aT
		aY = aU
		aZ = aV
		goto l
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	aW = aR
	aX = aT
	aY = aU
	aZ = aV
	goto l
m:
	if aN == 0 {
		aW = aM
		aX = aO
		aY = aP
		aZ = aQ
		goto l
	}
	aR = aM
	aS = aN
	aT = aO
	aU = aP
	aV = aQ
	goto u
N:
	gx = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gx {
		aM = bo
		aN = bp
		aO = bq
		aP = bs
		aQ = bt
		goto m
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gy
	if gy != 0 {
		aM = bo
		aN = bp
		aO = bq
		aP = bs
		aQ = bt
		goto m
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	aM = bo
	aN = bp
	aO = bq
	aP = bs
	aQ = bt
	goto m
f:
	if aa == 0 {
		aM = X
		aN = Y
		aO = Z
		aP = ab
		aQ = ac
		goto m
	}
	bo = X
	bp = Y
	bq = Z
	br = aa
	bs = ab
	bt = ac
	goto N
g:
	gv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gv {
		goto O
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gw
	if gw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
O:
	X = aI
	Y = aG
	Z = aJ
	aa = aH
	ab = aK
	ac = aL
	goto f
P:
	gu = 0
	Q = gp
	aG = gq
	aH = gu
	aI = gr
	aJ = gs
	aK = gt
	aL = gu
	goto g
Q:
	Q = gi
	aG = 0
	aH = gj
	aI = gk
	aJ = gl
	aK = gm
	aL = gn
	goto g
R:
	aR = c
	aS = I
	aT = f
	aU = 2432
	aV = 0
	goto u
a:
	ad = B
	ae = C
	af = D
	goto c
v:
	B = c
	C = 2435
	D = f
	goto a
w:
	gp = j
	gq = ch
	gr = c
	gs = f
	gt = ci
	goto P
S:
	ge = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ge {
		goto T
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gf
	if gf != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
T:
	jc = Fn8220(m)
	a = m.M
	if jc != 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gd
	gg = m.G1
	if K != 0 {
		goto bf
	}
	gh = 24710
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gg + gh
	jd = m.G25
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_Format(m, je, gg+49421, b+80)
	a = m.M
be:
	X = c
	Y = 0
	Z = f
	aa = K
	ab = 2435
	ac = 0
	goto f
x:
	ad = g
	ae = cg
	af = h
	goto c
U:
	cg = 2436
	goto x
d:
	bn = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bn != 0 {
		goto bh
	}
	ad = u
	ae = 2440
	af = P
	goto c
V:
	u = g
	P = h
	goto d
W:
	cg = 2437
	goto x
X:
	cf = 0
	Q = f7
	aG = cf
	aH = cf
	aI = f8
	aJ = f9
	aK = ga
	aL = cf
	goto g
e:
	hI = m.G31
	if c == hI {
		goto Y
	}
	hJ = m.G30
	if c == hJ {
		goto Y
	}
	hK = m.G5
	if c != hK {
		goto bi
	}
Y:
	hL = m.G31
	dJ = base.B2i32(c == hL)
bj:
	if dJ == 0 {
		goto Z
	}
	bT = 0
	I = Fn8133(m, c, bT, bT)
	a = m.M
	if I == bT {
		goto aa
	}
	dK = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[200])))
	bU = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[217])))
	hN = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, hM, bU, hN)
	a = m.M
	if aq == 0 {
		goto bk
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dL {
		J = aq
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dL + 1
	J = aq
ab:
	dO = 0
	dP = m.Env.PySequence_Contains(m, J, I)
	a = m.M
	if dO <= dP {
		goto bl
	}
	Q = J
	aG = I
	aH = 0
	aI = c
	aJ = f
	aK = 2432
	aL = dO
	goto g
ac:
	c = e
	f = 0
	goto e
ad:
	ad = e
	ae = 2429
	af = dH
	goto c
ae:
	if cH == 0 {
		goto ac
	}
	a8 = 0
	F = Fn8133(m, e, a8, a8)
	a = m.M
	if F == a8 {
		dH = a8
		goto ad
	}
	cI = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[200])))
	bI = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[218])))
	ha = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, g9, bI, ha)
	a = m.M
	if aj == 0 {
		goto bm
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cJ {
		G = aj
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cJ + 1
	G = aj
af:
	cM = 0
	cN = m.Env.PySequence_Contains(m, G, F)
	a = m.M
	if cM <= cN {
		goto bn
	}
	gp = F
	gq = G
	gr = e
	gs = cM
	gt = 2429
	goto P
y:
	cG = m.G1
	Fn7966(m, cG+58263, 2428, cG+1698)
	a = m.M
	bz = 0
	bA = e
	goto L
z:
	g3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g4 = m.G43
	if g3 == g4 {
		goto bo
	}
	cx = b + 220
	ai = v
	S = 0
	cy = -2147483648
bp:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = S
	d = Fn7958(m, ai, cx, cy)
	a = m.M
	if S == cz {
		goto A
	}
	cA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cA {
		goto A
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cB
	if cB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	cC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cC {
		goto ag
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cD
	if cD != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ag:
	if d == 0 {
		goto y
	}
	g5 = m.G31
	if e == g5 {
		goto ah
	}
	g6 = m.G30
	if e == g6 {
		goto ah
	}
	g7 = m.G5
	if e != g7 {
		goto bq
	}
ah:
	g8 = m.G31
	cH = base.B2i32(e == g8)
	goto ae
br:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto bs
	}
	g0 = m.G11
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = m.Env.PyErr_GivenExceptionMatches(m, cr, g1)
	a = m.M
	if g2 == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	cs = Fn7969(m, bF)
	a = m.M
	if cs == 0 {
		goto y
	}
	v = cs
	goto z
bt:
	if E == 0 {
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cp {
		goto b
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cq
	if cq != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto b
B:
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cm + 1
bu:
	cn = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[200])))
	bF = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[216])))
	gW = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gV, bF, gW)
	a = m.M
	if ah == 0 {
		goto br
	}
	co = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < co {
		v = ah
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = co + 1
	v = ah
	goto z
J:
	if l2 != 1 {
		goto bd
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cl {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cl + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = a6
	e = a6
	goto B
K:
	bE = 0
	gQ = m.G1
	gR = Fn8112(m, l3, l1+l2<<2, b+216, bE, b+212, l2, bC, gQ+58290, bE)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if gR < bE {
		goto bt
	}
	if l2 != 0 {
		e = E
		goto B
	}
	if E != 0 {
		e = E
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+208))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 1
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a5 + 58290
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a5 + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a5 + 98896
	gS = m.G10
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, a5+98279, b+192)
	a = m.M
	goto b
bc:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ck {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = ck + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bD
	goto K
bo:
	bG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ct {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = ct + 1
bx:
	cu = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cu {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cu + 1
by:
	cv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cv {
		goto ai
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cw
	if cw != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ai:
	cx = b + 216
	ai = bG
	S = bH
	cy = 1
	goto bp
bq:
	cE = 0
	cF = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if cE <= cF {
		cH = cF
		goto ae
	}
	dH = cE
	goto ad
aj:
	f7 = F
	f8 = e
	f9 = 0
	ga = 2429
	goto X
bm:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto bz
	}
	hb = m.G11
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_GivenExceptionMatches(m, cK, hc)
	a = m.M
	if hd == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	cL = Fn7969(m, bI)
	a = m.M
	if cL == 0 {
		goto aj
	}
	G = cL
	goto af
bn:
	cO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cO {
		goto ak
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cP
	if cP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ak:
	cQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cQ {
		goto al
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cR
	if cR != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
al:
	if cN != 1 {
		goto ac
	}
	cS = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[200])))
	bJ = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[219])))
	hf = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, he, bJ, hf)
	a = m.M
	if ak == 0 {
		goto bA
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cT {
		w = ak
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cT + 1
	w = ak
am:
	hj = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hk = m.G43
	if hj == hk {
		goto bB
	}
	al = w
	c0 = b + 220
	T = 0
	c1 = -2147483647
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = T
	i = Fn7958(m, al, c0, c1)
	a = m.M
	if T == 0 {
		goto C
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c2 {
		goto C
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c3
	if c3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
C:
	c4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c4 {
		goto an
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c5
	if c5 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
an:
	if i == 0 {
		goto D
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hl = m.G21
	if c6 == hl {
		goto bD
	}
	hm = m.G20
	if c6 != hm {
		goto bE
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if c7 != 2 {
		am = c7
		goto ao
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < c9 {
		da = c8
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = c9 + 1
	hn = *(*int32)(unsafe.Add(a, uint32(i)+12))
	da = hn
bF:
	bM = *(*int32)(unsafe.Add(a, uint32(da)+4))
	db = *(*int32)(unsafe.Add(a, uint32(bM)))
	if db <= 1073741823 {
		bP = bM
		di = db
		dj = a9
		goto ap
	}
	an = bM
	ao = a9
aq:
	dk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dk {
		s = an
		l = ao
		goto n
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dl
	if dl == 0 {
		dr = an
		ds = i
		dt = ao
		goto ar
	}
	s = an
	l = ao
n:
	du = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < du {
		goto as
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dv
	if dv != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
as:
	hy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hz = m.G20
	if hy != hz {
		goto bG
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dw <= bb {
		goto at
	}
	if bb <= dw>>1 {
		goto at
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dx {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dx + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bb + 1
	hA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(hA+bb<<2))) = l
	c = s
	f = l
	goto e
D:
	ad = e
	ae = 2430
	af = 0
	goto c
bA:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto bI
	}
	hg = m.G11
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = m.Env.PyErr_GivenExceptionMatches(m, cU, hh)
	a = m.M
	if hi == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	cV = Fn7969(m, bJ)
	a = m.M
	if cV == 0 {
		goto D
	}
	w = cV
	goto am
bB:
	bK = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cW {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cW + 1
bJ:
	cX = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cX {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cX + 1
bK:
	cY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cY {
		goto au
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cZ
	if cZ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
au:
	al = bK
	c0 = b + 216
	T = bL
	c1 = 2
	goto bC
E:
	aR = e
	aS = i
	aT = bR
	aU = bS
	aV = 0
	goto u
av:
	dC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dC {
		goto aw
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dD
	if dD != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aw:
	hE = Fn8220(m)
	a = m.M
	if hE != 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dB
	dE = m.G1
	if H != 0 {
		goto bM
	}
	dF = 24710
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dE + dF
	hF = m.G25
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_Format(m, hG, dE+49421, b+144)
	a = m.M
bL:
	dG = 0
	X = e
	Y = dG
	Z = 0
	aa = H
	ab = 2430
	ac = dG
	goto f
ar:
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
	s = dr
	l = dt
	goto n
bO:
	dm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dm {
		goto ax
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dn
	if dn != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ax:
	hv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(hv)+112))
	H = m.T0[bQ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if H != 0 {
		goto bP
	}
	dB = 0
	goto av
ay:
	bR = 0
	bS = 2430
	goto E
bE:
	o = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if o != 0 {
		goto bO
	}
	goto ay
ap:
	*(*int32)(unsafe.Add(a, uint32(bP))) = di + 1
	an = bP
	ao = dj
	goto aq
bQ:
	ba = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dg {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dg + 1
bR:
	bO = *(*int32)(unsafe.Add(a, uint32(i)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741824 <= dh {
		an = bO
		ao = ba
		goto aq
	}
	bP = bO
	di = dh
	dj = ba
	goto ap
ao:
	if am < 3 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	ho = m.G1
	hp = m.G25
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = m.Env.PyErr_Format(m, hq, ho+98363, b+112)
	a = m.M
	goto ay
bD:
	dc = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dc == 2 {
		goto bQ
	}
	am = dc
	goto ao
bS:
	bN = 0
	dd = 2430
	if am < bN {
		bR = bN
		bS = dd
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = am
	de = m.G1
	if am == 1 {
		goto bT
	}
	df = 24710
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = de + df
	hs = m.G25
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_Format(m, ht, de+49421, b+128)
	a = m.M
	bR = bN
	bS = dd
	goto E
bT:
	df = 98896
	goto bU
bP:
	ap = m.T0[bQ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if ap == 0 {
		dB = 1
		goto av
	}
	do = 0
	hw = m.T0[bQ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	hx = Fn8223(m, hw, 2)
	a = m.M
	if !(do <= hx) {
		gi = ap
		gj = H
		gk = e
		gl = do
		gm = 2430
		gn = o
		goto Q
	}
	dp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dp {
		s = ap
		l = H
		goto n
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dq
	if dq != 0 {
		s = ap
		l = H
		goto n
	}
	dr = ap
	ds = o
	dt = H
	goto ar
az:
	B = s
	C = 2431
	D = l
	goto a
bG:
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	dy = 0
	bc = m.Env.PyObject_VectorcallMethod(m, hD, b+216, int32(-2147483646), dy)
	a = m.M
	if bc == dy {
		goto az
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dz {
		c = s
		f = l
		goto e
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dA
	if dA != 0 {
		c = s
		f = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	c = s
	f = l
	goto e
at:
	hB = m.Env.PyList_Append(m, d, l)
	a = m.M
	if 0 <= hB {
		c = s
		f = l
		goto e
	}
	goto az
bM:
	dF = 98896
	goto bN
h:
	if f == 0 {
		goto F
	}
	eW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eW {
		goto F
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eX
	if eX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	eY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eY {
		goto aA
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eZ
	if eZ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	it = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iu = m.G20
	if it != iu {
		goto bV
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e0 <= bg {
		goto aB
	}
	if bg <= e0>>1 {
		goto aB
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e1 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = e1 + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bg + 1
	iv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(iv+bg<<2))) = h
o:
	iz = m.G31
	if g == iz {
		goto aC
	}
	iA = m.G30
	if g == iA {
		goto aC
	}
	iB = m.G5
	if g != iB {
		goto bX
	}
aC:
	iC = m.G31
	e6 = base.B2i32(g == iC)
bY:
	if e6 == 0 {
		goto V
	}
	b6 = 0
	L = Fn8133(m, g, b6, b6)
	a = m.M
	if L == b6 {
		goto W
	}
	e7 = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[200])))
	b7 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[218])))
	iE = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, iD, b7, iE)
	a = m.M
	if az == 0 {
		goto bZ
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e8 {
		N = az
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = e8 + 1
	N = az
aD:
	fb = 0
	fc = m.Env.PySequence_Contains(m, N, L)
	a = m.M
	if fb <= fc {
		goto b0
	}
	gi = L
	gj = fb
	gk = g
	gl = h
	gm = 2437
	gn = N
	goto Q
aE:
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
	g = eU
	h = eV
	goto h
b1:
	eR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eR {
		g = ay
		h = K
		goto h
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eS
	if eS != 0 {
		g = ay
		h = K
		goto h
	}
	eT = p
	eU = ay
	eV = K
	goto aE
aF:
	bo = c
	bp = eN
	bq = f
	br = eO
	bs = eP
	bt = eQ
	goto N
Z:
	eh = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[200])))
	bY = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[220])))
	h9 = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, h8, bY, h9)
	a = m.M
	if at == 0 {
		goto b2
	}
	ei = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ei {
		x = at
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = ei + 1
	x = at
aG:
	id = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ie = m.G43
	if id == ie {
		goto b3
	}
	au = x
	V = 0
	ep = b + 220
	eq = -2147483647
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = V
	j = Fn7958(m, au, ep, eq)
	a = m.M
	if V == 0 {
		goto G
	}
	er = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < er {
		goto G
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = es
	if es != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
G:
	et = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < et {
		goto aH
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eu
	if eu != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aH:
	if j == 0 {
		goto v
	}
	ev = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ig = m.G21
	if ev == ig {
		goto b5
	}
	ih = m.G20
	if ev != ih {
		goto b6
	}
	ew = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ew != 2 {
		av = ew
		goto aI
	}
	ex = *(*int32)(unsafe.Add(a, uint32(j)+12))
	be = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ey {
		ez = ex
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = ey + 1
	ii = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ez = ii
b7:
	b1 = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(b1)))
	if eA <= 1073741823 {
		eH = eA
		b4 = b1
		eI = be
		goto aJ
	}
	aw = b1
	ax = be
aK:
	eJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eJ {
		g = aw
		h = ax
		goto h
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eK
	if eK == 0 {
		eT = j
		eU = aw
		eV = ax
		goto aE
	}
	g = aw
	h = ax
	goto h
bk:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto b8
	}
	hO = m.G11
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_GivenExceptionMatches(m, dM, hP)
	a = m.M
	if hQ == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	dN = Fn7969(m, bU)
	a = m.M
	if dN == 0 {
		goto R
	}
	J = dN
	goto ab
aa:
	B = c
	C = 2432
	D = f
	goto a
bi:
	dI = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if dI < 0 {
		goto aa
	}
	dJ = dI
	goto bj
bl:
	dQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dQ {
		goto aL
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dR
	if dR != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aL:
	dS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dS {
		goto aM
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dT
	if dT != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aM:
	if dP != 1 {
		goto Z
	}
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[202])))
	z = Fn7955(m, hS)
	a = m.M
	if z == 0 {
		B = c
		C = 2433
		D = f
		goto a
	}
	hT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[203])))
	hU = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if dV == 0 {
		goto b9
	}
	hV = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, z, dU)
	a = m.M
	r = hV
ca:
	if r != 0 {
		goto cb
	}
	dW = 0
	eN = dW
	eO = z
	eP = 2433
	eQ = dW
	goto aF
b9:
	hW = m.Env.PyObject_GetAttr(m, z, dU)
	a = m.M
	r = hW
	goto ca
cb:
	dX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dX {
		goto aN
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dY
	if dY != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aN:
	hX = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[221])))
	dZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dZ {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dZ + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = U
	A = m.Env.PyObject_VectorcallMethod(m, hZ, b+216, int32(-2147483646), int32(0))
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d0 {
		goto aO
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d1
	if d1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aO:
	if A == 0 {
		a0 = c
		a1 = f
		a2 = 2434
		a3 = r
		goto t
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	h0 = m.G17
	if d2 == h0 {
		goto cd
	}
	h1 = m.G5
	if A != h1 {
		d3 = m.G1
		h2 = *(*int32)(unsafe.Add(a, uint32(d2)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = d3 + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = h2
		h3 = m.G10
		h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
		h5 = m.Env.PyErr_Format(m, h4, d3+24481, b+96)
		a = m.M
		X = c
		Y = 0
		Z = f
		aa = A
		ab = 2434
		ac = r
		goto f
	}
cd:
	h6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h7 = m.G43
	if h6 == h7 {
		goto ce
	}
	d8 = b + 220
	bX = 0
	d9 = -2147483647
	ar = r
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = A
	as = Fn7958(m, ar, d8, d9)
	a = m.M
	Fn7932(m, bX)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ea {
		goto aP
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eb
	if eb != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aP:
	ec = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ec {
		goto aQ
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ed
	if ed != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aQ:
	bd = 2433
	if as == 0 {
		B = c
		C = bd
		D = f
		goto a
	}
	ee = 0
	Fn8001(m, as, ee, ee)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ef {
		B = c
		C = bd
		D = f
		goto a
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eg
	if eg != 0 {
		B = c
		C = bd
		D = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	B = c
	C = bd
	D = f
	goto a
ce:
	bV = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(r)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < d4 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = d4 + 1
cg:
	d5 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < d5 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = d5 + 1
ch:
	d6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d6 {
		goto aR
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d7
	if d7 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aR:
	d8 = b + 216
	bX = bW
	d9 = 2
	ar = bV
	goto cf
b2:
	ej = m.Env.PyErr_Occurred(m)
	a = m.M
	if ej == 0 {
		goto ci
	}
	ia = m.G11
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_GivenExceptionMatches(m, ej, ib)
	a = m.M
	if ic == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	ek = Fn7969(m, bY)
	a = m.M
	if ek == 0 {
		goto v
	}
	x = ek
	goto aG
b3:
	bZ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	el = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < el {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = el + 1
cj:
	em = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < em {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = em + 1
ck:
	en = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < en {
		goto aS
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eo
	if eo != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aS:
	au = bZ
	V = b0
	ep = b + 216
	eq = 2
	goto b4
cl:
	eL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eL {
		goto aT
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eM
	if eM != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aT:
	iq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(iq)+112))
	K = m.T0[b5].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if K != 0 {
		goto cm
	}
	gd = 0
	goto S
aU:
	ch = 0
	ci = 2435
	goto w
b6:
	p = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if p != 0 {
		goto cl
	}
	goto aU
aJ:
	*(*int32)(unsafe.Add(a, uint32(b4))) = eH + 1
	aw = b4
	ax = eI
	goto aK
cn:
	bf = *(*int32)(unsafe.Add(a, uint32(j)+16))
	eF = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eF {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = eF + 1
co:
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	eG = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741824 <= eG {
		aw = b3
		ax = bf
		goto aK
	}
	eH = eG
	b4 = b3
	eI = bf
	goto aJ
aI:
	if av < 3 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	ij = m.G1
	ik = m.G25
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = m.Env.PyErr_Format(m, il, ij+98363, b+48)
	a = m.M
	goto aU
b5:
	eB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eB == 2 {
		goto cn
	}
	av = eB
	goto aI
cp:
	b2 = 0
	eC = 2435
	if av < b2 {
		ch = b2
		ci = eC
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	eD = m.G1
	if av == 1 {
		goto cq
	}
	eE = 24710
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eD + eE
	in = m.G25
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = m.Env.PyErr_Format(m, io, eD+49421, b+64)
	a = m.M
	ch = b2
	ci = eC
	goto w
cq:
	eE = 98896
	goto cr
cm:
	ay = m.T0[b5].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if ay == 0 {
		gd = 1
		goto S
	}
	ir = m.T0[b5].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	is = Fn8223(m, ir, 2)
	a = m.M
	if 0 <= is {
		goto b1
	}
	eN = p
	eO = K
	eP = 2435
	eQ = ay
	goto aF
bV:
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	e2 = 0
	bh = m.Env.PyObject_VectorcallMethod(m, iy, b+216, int32(-2147483646), e2)
	a = m.M
	if bh == e2 {
		goto U
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < e3 {
		goto o
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = e4
	if e4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	goto o
aB:
	iw = m.Env.PyList_Append(m, d, h)
	a = m.M
	if 0 <= iw {
		goto o
	}
	goto U
bX:
	e5 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if e5 < 0 {
		goto W
	}
	e6 = e5
	goto bY
aV:
	f7 = L
	f8 = g
	f9 = h
	ga = 2437
	goto X
bZ:
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 == 0 {
		goto cs
	}
	iF = m.G11
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_GivenExceptionMatches(m, e9, iG)
	a = m.M
	if iH == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cs:
	fa = Fn7969(m, b7)
	a = m.M
	if fa == 0 {
		goto aV
	}
	N = fa
	goto aD
b0:
	fd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fd {
		goto aW
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fe
	if fe != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aW:
	ff = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ff {
		goto aX
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fg
	if fg != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aX:
	if fc != 1 {
		goto V
	}
	fh = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[200])))
	b8 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[219])))
	iJ = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, iI, b8, iJ)
	a = m.M
	if aA == 0 {
		goto ct
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fi {
		y = aA
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = fi + 1
	y = aA
aY:
	iN = *(*int32)(unsafe.Add(a, uint32(y)+4))
	iO = m.G43
	if iN == iO {
		goto cu
	}
	W = 0
	aB = y
	fp = b + 220
	fq = -2147483647
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = W
	k = Fn7958(m, aB, fp, fq)
	a = m.M
	if W == 0 {
		goto H
	}
	fr = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fr {
		goto H
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fs
	if fs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
H:
	ft = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ft {
		goto aZ
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fu
	if fu != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aZ:
	if k == 0 {
		goto I
	}
	fv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iP = m.G21
	if fv == iP {
		goto cw
	}
	iQ = m.G20
	if fv != iQ {
		goto cx
	}
	fw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fw != 2 {
		aC = fw
		goto a0
	}
	fx = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fy {
		fz = fx
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fy + 1
	iR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fz = iR
cy:
	cb = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(cb)))
	if fA <= 1073741823 {
		fH = fA
		cd = cb
		fI = bi
		goto a1
	}
	aD = cb
	aE = bi
a2:
	fJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fJ {
		t = aD
		n = aE
		goto p
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fK
	if fK == 0 {
		fQ = aD
		fR = aE
		fS = k
		goto a3
	}
	t = aD
	n = aE
p:
	fT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fT {
		goto a4
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fU
	if fU != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a4:
	fV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fV {
		goto a5
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fW
	if fW != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a5:
	i2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i3 = m.G20
	if i2 != i3 {
		goto cz
	}
	fX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fX <= bk {
		goto a6
	}
	if bk <= fX>>1 {
		goto a6
	}
	fY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fY {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fY + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bk + 1
	i4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(i4+bk<<2))) = n
	u = t
	P = n
	goto d
I:
	cg = 2438
	goto x
ct:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto cB
	}
	iK = m.G11
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = m.Env.PyErr_GivenExceptionMatches(m, fj, iL)
	a = m.M
	if iM == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cB:
	fk = Fn7969(m, b8)
	a = m.M
	if fk == 0 {
		goto I
	}
	y = fk
	goto aY
cu:
	b9 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < fl {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = fl + 1
cC:
	fm = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fm {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = fm + 1
cD:
	fn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fn {
		goto a7
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fo
	if fo != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a7:
	W = ca
	aB = b9
	fp = b + 216
	fq = 2
	goto cv
q:
	a0 = g
	a1 = h
	a2 = bm
	a3 = k
	goto t
a8:
	f3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < f3 {
		goto a9
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = f4
	if f4 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a9:
	i8 = Fn8220(m)
	a = m.M
	if i8 != 0 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f2
	f5 = m.G1
	if O != 0 {
		goto cF
	}
	f6 = 24710
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f5 + f6
	i9 = m.G25
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = m.Env.PyErr_Format(m, ja, f5+49421, b+32)
	a = m.M
cE:
	X = g
	Y = 0
	Z = h
	aa = O
	ab = 2438
	ac = 0
	goto f
a3:
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
	t = fQ
	n = fR
	goto p
cx:
	q = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if q != 0 {
		goto cH
	}
	bm = 2438
	goto q
a1:
	*(*int32)(unsafe.Add(a, uint32(cd))) = fH + 1
	aD = cd
	aE = fI
	goto a2
cI:
	bj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	fF = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fF {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fF + 1
cJ:
	cc = *(*int32)(unsafe.Add(a, uint32(k)+20))
	fG = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741824 <= fG {
		aD = cc
		aE = bj
		goto a2
	}
	fH = fG
	cd = cc
	fI = bj
	goto a1
a0:
	if aC < 3 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	iS = m.G1
	iT = m.G25
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = m.Env.PyErr_Format(m, iU, iS+98363, b)
	a = m.M
	bm = 2438
	goto q
cw:
	fB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fB == 2 {
		goto cI
	}
	aC = fB
	goto a0
cK:
	fC = 2438
	if aC < 0 {
		bm = fC
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	fD = m.G1
	if aC == 1 {
		goto cL
	}
	fE = 24710
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fD + fE
	iW = m.G25
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_Format(m, iX, fD+49421, b+16)
	a = m.M
	bm = fC
	goto q
cL:
	fE = 98896
	goto cM
cH:
	fL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fL {
		goto ba
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fM
	if fM != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ba:
	iZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(iZ)+112))
	O = m.T0[ce].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if O == 0 {
		f2 = 0
		goto a8
	}
	aF = m.T0[ce].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aF == 0 {
		f2 = 1
		goto a8
	}
	fN = 0
	i0 = m.T0[ce].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	i1 = Fn8223(m, i0, 2)
	a = m.M
	if !(fN <= i1) {
		Q = aF
		aG = q
		aH = O
		aI = g
		aJ = h
		aK = 2438
		aL = fN
		goto g
	}
	fO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fO {
		t = aF
		n = O
		goto p
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fP
	if fP != 0 {
		t = aF
		n = O
		goto p
	}
	fQ = aF
	fR = O
	fS = q
	goto a3
bb:
	ad = t
	ae = 2439
	af = n
	goto c
cz:
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	fZ = 0
	bl = m.Env.PyObject_VectorcallMethod(m, i7, b+216, int32(-2147483646), fZ)
	a = m.M
	if bl == fZ {
		goto bb
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < f0 {
		u = t
		P = n
		goto d
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = f1
	if f1 != 0 {
		u = t
		P = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	u = t
	P = n
	goto d
a6:
	i5 = m.Env.PyList_Append(m, d, n)
	a = m.M
	if 0 <= i5 {
		u = t
		P = n
		goto d
	}
	goto bb
cF:
	f6 = 98896
	goto cG
bh:
	gb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gb {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gb + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(bn)+16)) = d
	gc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gc {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = gc + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(bn)+20)) = u
	bx = bn
	by = u
	ag = P
	goto r
bf:
	gh = 98896
	goto bg
}
