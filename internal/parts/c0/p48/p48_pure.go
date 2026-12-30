//go:build !arm64 && !amd64

package p48

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p47"
	"unsafe"
)

func Fn227(m *base.Module, l0 int32) int32 {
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
	Fn238(m, bc+112969, d, bc+3008)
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
	m.Env.PyErr_SetString(m, em, ek+123138)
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
	bj = m.Env.PyImport_AddModuleRef(m, bi+24715)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[2]))) = bj
	if bj == 0 {
		c = aF
		d = 1
		goto a
	}
	bk = m.G1
	bl = m.Env.PyImport_AddModuleRef(m, bk+78811)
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
	ep = m.Env.PyObject_SetAttrString(m, en, aG+104650, eo)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aI + 112974
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aI + 61061
	bo = b + 48
	er = m.Env.PyOS_snprintf(m, bo, int32(200), aI+91543, b+bn)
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
	bu = m.Env.PyBytes_FromStringAndSize(m, bt+123923, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[5]))) = bu
	if bu == 0 {
		c = bs
		d = 1
		goto a
	}
	bv = 0
	bw = m.G1
	bx = m.Env.PyUnicode_FromStringAndSize(m, bw+123923, bv)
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
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu+125888+aL))))
	z = bz
	au = ev | 65280
	w = aL + 1
aq:
	if au&1 == 0 {
		goto ar
	}
	ew = m.G1
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(ew+125888+w))))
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
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(eB+125632+ay))))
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
	bC = ey + 125888 + w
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
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(ez+125888+w+2))))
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
	m.Env.PyErr_SetString(m, im, ik+89834)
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
	eK = *(*int32)(unsafe.Add(a, uint32(eJ+896100+aT)))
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
	eN = int32(*(*int8)(unsafe.Add(a, uint32(eM+126552+aD))))
	bR = eN
aD:
	eQ = m.G1
	bS = m.Env.PyLong_FromLong(m, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eQ+896100+aC+484))) = bS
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
	bW = Fn228(m, 0, bV+643424, ac)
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
	e3 = m.Env.PyDict_GetItemString(m, aV, e2+112974)
	a = m.M
	if e3 != 0 {
		goto aJ
	}
	b0 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[0])))
	e5 = m.Env.PyDict_SetItemString(m, aV, b0+112974, e4)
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
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[18]))) = l + 896492
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[19]))) = l + 896472
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[20]))) = l + 896448
	e6 = Fn229(m)
	a = m.M
	if e6 < 0 {
		goto d
	}
	e7 = Fn230(m)
	a = m.M
	if e7 < 0 {
		goto d
	}
	e8 = Fn231(m)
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
	A = Fn232(m, b+48, 10)
	a = m.M
	if A != 0 {
		goto aK
	}
	c = 1
	d = 50
	goto a
aw:
	eE = m.G1
	*(*int32)(unsafe.Add(a, uint32(eE+896100+ay+156))) = aA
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
	eP = *(*int32)(unsafe.Add(a, uint32(eO+126576+aC+32)))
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
	x = Fn232(m, b+48, e)
	a = m.M
	if x == 0 {
		c = e
		d = 63
		goto a
	}
	b4 = 63
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[31])))
	B = Fn233(m, fp)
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
	f = Fn234(m, f7, f8)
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
	q = Fn235(m, ad+643360, f9, ga, gb, gc)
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
	r = Fn235(m, ae+643376, gj, gk, gl, gm)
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
	s = Fn235(m, af+643392, gu, gv, gw, gx)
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
	t = Fn235(m, ag+643408, gE, gF, gG, gH)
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
	y = Fn236(m, gO, gP, f)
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
	D = Fn233(m, gV)
	a = m.M
	if D == 0 {
		c = e
		d = cz
		goto a
	}
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[33])))
	ah = Fn233(m, gX)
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
	E = Fn237(m, D, b+48|4, -2147483645)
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
	F = Fn233(m, g3)
	a = m.M
	if F == 0 {
		c = e
		d = cH
		goto a
	}
	g4 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[35])))
	ai = Fn233(m, g5)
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
	G = Fn237(m, F, b+48|4, -2147483645)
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
	H = Fn233(m, hb)
	a = m.M
	if H == 0 {
		c = e
		d = cP
		goto a
	}
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[37])))
	aj = Fn233(m, hd)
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
	I = Fn237(m, H, b+48|4, -2147483645)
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
	J = Fn233(m, hj)
	a = m.M
	if J == 0 {
		c = e
		d = cX
		goto a
	}
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[39])))
	ak = Fn233(m, hl)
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
	K = Fn237(m, J, b+48|4, -2147483645)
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
	L = Fn233(m, hr)
	a = m.M
	if L == 0 {
		c = e
		d = c5
		goto a
	}
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[41])))
	al = Fn233(m, ht)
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
	N = Fn237(m, L, b+48|4, -2147483645)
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
	O = Fn233(m, hz)
	a = m.M
	if O == 0 {
		c = e
		d = dd
		goto a
	}
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[43])))
	am = Fn233(m, hB)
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
	P = Fn237(m, O, b+48|4, -2147483645)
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
	Q = Fn233(m, hI)
	a = m.M
	if Q == 0 {
		c = e
		d = dm
		goto a
	}
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[45])))
	an = Fn233(m, hK)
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
	R = Fn237(m, Q, b+48|4, -2147483645)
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
	S = Fn233(m, hR)
	a = m.M
	if S == 0 {
		c = e
		d = dv
		goto a
	}
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[47])))
	ao = Fn233(m, hT)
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
	T = Fn237(m, S, b+48|4, -2147483645)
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
	U = Fn233(m, hZ)
	a = m.M
	if U == 0 {
		c = e
		d = dD
		goto a
	}
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[49])))
	ap = Fn233(m, h1)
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
	V = Fn237(m, U, b+48|4, -2147483645)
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
	W = Fn233(m, h7)
	a = m.M
	if W == 0 {
		c = e
		d = dL
		goto a
	}
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[51])))
	aq = Fn233(m, h9)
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
	X = Fn237(m, W, b+48|4, -2147483645)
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
	m.Env.PyErr_SetString(m, iu, is+112969)
	a = m.M
	goto c
al:
	eh = 0
	goto am
}
func Fn773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bW, gR, b, cW, bX, bY, cX, bZ, cY, b0, cZ, b1, gS, gT, c0, gU int32
	var c1, gV, c2, a6, gW, b2, gX, a7, c3, b3, b4, c4, b5, c5, gY, c6 int32
	var gZ, c7, av, g0, c8, c9, g1, g2, g3, I, f, J, da, db, dc, g4 int32
	var dd, g5, b6, g6, aw, de, df, g7, g8, g9, ha, hb, dg, B, hc, hd int32
	var b7, b8, dh, di, dj, dk, dl, ax, dm, aj, dn, do, dp, dq, dr, ds int32
	var he, hf, dt, hg, du, hh, c, dv, hi, b9, hj, ay, dw, dx, hk, hl int32
	var hm, dy, C, hn, ho, ca, cb, dz, dA, dB, dC, ak, dD, N, dE, hp int32
	var hq, K, dF, d, dG, dH, dI, dJ, dK, dL, dM, dN, dO, a8, dP, dQ int32
	var dR, hr, hs, cc, e, dS, dT, a9, ht, hu, hv, hw, dU, dV, dW, dX int32
	var dY, ba, hx, dZ, hy, d0, hz, hA, x, hB, d1, d2, hC, hD, hE, d3 int32
	var hF, d4, bb, d5, d6, d7, d8, hG, cd, hH, az, d9, ea, hI, hJ, hK int32
	var eb, ce, ec, ed, O, hL, ee, hM, ef, hN, hO, P, l, cf, eg, eh int32
	var hP, hQ, ei, ej, n, ek, el, hR, em, hS, en, hT, hU, Q, eo, ep int32
	var eq, er, es, et, eu, ev, ew, R, hV, hW, y, ex, ey, ez, eA, eB int32
	var eC, eD, hX, hY, aA, hZ, h0, eE, eF, eG, eH, eI, eJ, h1, h2, h3 int32
	var h4, eK, eL, eM, eN, eO, h5, h6, D, eP, h7, h8, bc, cg, eQ, eR int32
	var eS, eT, aB, eU, ch, eV, eW, eX, eY, E, h9, ia, eZ, e0, h, ib int32
	var e1, ic, e2, id, ie, g, ig, e3, ih, e4, ii, ij, F, ci, e5, e6 int32
	var S, cj, j, e7, e8, e9, fa, bd, ik, il, fb, im, in, al, fc, ck int32
	var be, fd, fe, ff, fg, cl, io, ip, fh, am, T, bf, fi, fj, fk, fl int32
	var fm, z, U, an, V, W, fn, k, fo, fp, fq, fr, fs, iq, ir, o int32
	var is, ft, it, fu, iu, iv, G, bg, fv, fw, iw, ix, cm, i, fx, fy int32
	var cn, fz, iy, iz, iA, iB, fA, fB, fC, X, fD, iC, co, fE, iD, iE int32
	var A, iF, fF, iG, fG, iH, iI, ao, iJ, iK, bh, cp, fH, fI, fJ, fK int32
	var aC, fL, cq, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, cr int32
	var aD, aE, aF, aG, aH, aI, aJ, fY, fZ, f0, aK, cs, ct, cu, f1, cv int32
	var cw, cx, cy, cz, bi, ap, bj, bk, bl, bm, f2, f3, aL, iL, iM, f4 int32
	var f5, f6, f7, f8, bn, f9, ga, cA, bo, bp, aq, ar, as, gb, cB, cC int32
	var cD, cE, cF, cG, cH, cI, H, bq, at, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, gc, gd, cJ, cK, cL, aM, cM, cN, cO, cP, cQ, cR, cS int32
	var ge, gf, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, gg, gh, bB, bC int32
	var Y, bD, bE, bF, Z, bG, bH, gi, gj, gk, gl, cT, gm, gn, aX, p int32
	var q, r, s, t, u, v, w, gp, au, aY, aZ, a0, a1, a2, a3, a4 int32
	var iN, cU, cV, bI, bJ, bK, bL, bM, bN, bO, gq, aa, ab, ac, ad, ae int32
	var af, ag, gr, gs, gt, gu, gv, gw, gx, gy, ah, ai, L, gz, gA, gB int32
	var gC, bP, gD, gE, bQ, gF, gG, bR, gH, gI, gJ, bS, iO, iP, iQ, bT int32
	var gK, gL, bU, gM, gN, bV, gO, gP, gQ, a5 int32
	var iR, iS int64
	var iT float64
	_, _, _ = g0, g3, iQ
	bW = 0
	gR = m.G0
	b = gR - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cW = m.G1
	iR = *(*int64)(unsafe.Add(a, uint32(cW)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(cW)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iS
	if l3 == bW {
		goto H
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bX < 0 {
		goto l
	}
	if bX == 0 {
		goto H
	}
	switch l2 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto aP
	default:
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 71047
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av + 30434
	g0 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aR
	}
	c8 = av + 6331
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c8
	if l2 < 2 {
		goto aT
	}
	c9 = 3
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c9
	g1 = m.G10
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, av+123345, b)
	a = m.M
f:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bU == 0 {
		goto m
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gM {
		goto m
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = gN
	if gN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
m:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bV == 0 {
		goto n
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gO {
		goto n
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = gP
	if gP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
n:
	gQ = m.G1
	Fn388(m, gQ+71028, 3713, gQ+2422)
	a = m.M
	a5 = 0
g:
	m.G0 = b + 112
	return a5
l:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bT == 0 {
		goto f
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gK {
		goto f
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = gL
	if gL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = gJ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bS + 71047
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bS + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bS + 30434
	iO = m.G10
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = m.Env.PyErr_Format(m, iP, bS+123345, b+32)
	a = m.M
	goto l
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = da
	db = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < db {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = db + 1
aV:
	dc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dc {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dc + 1
aW:
	g4 = m.G5
	if I != g4 {
		c = I
		goto aX
	}
	dd = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[79])))
	b6 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[82])))
	g6 = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, g5, b6, g6)
	a = m.M
	if aw == 0 {
		goto aY
	}
	de = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < de {
		B = aw
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = de + 1
	B = aw
M:
	hc = *(*int32)(unsafe.Add(a, uint32(B)+4))
	hd = m.G43
	if hc == hd {
		goto aZ
	}
	dl = b + 84
	ax = B
	dm = -2147483648
	aj = 0
a0:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	do = Fn399(m, ax, dl, dm)
	a = m.M
	if aj == dn {
		goto o
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dp {
		goto o
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dq
	if dq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
o:
	dr = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dr {
		goto N
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ds
	if ds != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
N:
	he = m.G5
	if do == 0 {
		cT = he
		goto p
	}
	hf = m.G5
	dt = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < dt {
		goto O
	}
	hg = m.G5
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = du
	if du != 0 {
		goto O
	}
	hh = m.G5
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
O:
	c = do
aX:
	dv = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[79])))
	b9 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[80])))
	hj = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, hi, b9, hj)
	a = m.M
	if ay == 0 {
		goto a1
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dw {
		C = ay
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dw + 1
	C = ay
P:
	hn = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ho = m.G43
	if hn == ho {
		goto a2
	}
	ak = C
	dD = b + 84
	N = 0
	dE = -2147483647
a3:
	hp = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hp
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	hq = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	if K == 0 {
		dN = ak
		dO = N
		goto a4
	}
	dF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dF {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = dF + 1
a5:
	d = m.Env.PyObject_Vectorcall(m, ak, dD, dE, K)
	a = m.M
	if N == 0 {
		goto q
	}
	dG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dG {
		goto q
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dH
	if dH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
q:
	dI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dI {
		goto Q
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dJ
	if dJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Q:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dL {
		goto R
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dM
	if dM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
R:
	if d != 0 {
		goto a6
	}
	dN = 0
	dO = dK
a4:
	a8 = 0
	cB = a8
	cC = dN
	cD = J
	cE = dO
	cF = a8
	cG = 3718
	cH = a8
	cI = a8
a7:
	H = 0
	if cC == H {
		cJ = cB
		cK = cD
		cL = H
		aM = cE
		cM = cF
		cN = cG
		cO = cH
		cP = cI
		cQ = H
		cR = H
		cS = H
		goto a8
	}
	bq = cB
	at = cC
	br = cD
	bs = cE
	bt = cF
	bu = H
	bv = cG
	bw = cH
	bx = cI
	by = H
	bz = H
	bA = H
r:
	gc = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gc {
		goto S
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gd
	if gd != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
S:
	cJ = bq
	cK = br
	cL = bA
	aM = bs
	cM = bt
	cN = bv
	cO = bw
	cP = bx
	cQ = bz
	cR = bu
	cS = by
a8:
	if aM == 0 {
		goto s
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ge {
		goto s
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gf
	if gf != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
s:
	if cP == 0 {
		bB = cJ
		bC = cK
		Y = cL
		bD = cM
		bE = cN
		bF = cO
		Z = cQ
		bG = cR
		bH = cS
		goto t
	}
	aN = cJ
	aO = cK
	aP = cL
	aQ = cM
	aR = cN
	aS = cO
	aT = cP
	aU = cQ
	aV = cR
	aW = cS
T:
	gg = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gg {
		bB = aN
		bC = aO
		Y = aP
		bD = aQ
		bE = aR
		bF = aS
		Z = aU
		bG = aV
		bH = aW
		goto t
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gh
	if gh != 0 {
		bB = aN
		bC = aO
		Y = aP
		bD = aQ
		bE = aR
		bF = aS
		Z = aU
		bG = aV
		bH = aW
		goto t
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	bB = aN
	bC = aO
	Y = aP
	bD = aQ
	bE = aR
	bF = aS
	Z = aU
	bG = aV
	bH = aW
t:
	if Y == 0 {
		goto u
	}
	gi = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gi {
		goto u
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gj
	if gj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
u:
	if Z == 0 {
		goto v
	}
	gk = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gk {
		goto v
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gl
	if gl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
v:
	p = bB
	q = bC
	r = c
	s = bD
	t = bG
	u = bE
	v = bF
	w = bH
a:
	gp = m.G1
	Fn388(m, gp+71028, u, gp+2422)
	a = m.M
	au = p
	aY = q
	aZ = r
	a0 = 0
	a1 = s
	a2 = t
	a3 = v
	a4 = w
w:
	if au == 0 {
		aa = aY
		ab = aZ
		ac = a0
		ad = a1
		ae = a2
		af = a3
		ag = a4
		goto x
	}
	iN = *(*int32)(unsafe.Add(a, uint32(au)))
	cU = au
	cV = iN
	bI = aY
	bJ = aZ
	bK = a0
	bL = a1
	bM = a2
	bN = a3
	bO = a4
a9:
	if 1073741823 < cV {
		aa = bI
		ab = bJ
		ac = bK
		ad = bL
		ae = bM
		af = bN
		ag = bO
		goto x
	}
	gq = cV + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = gq
	if gq != 0 {
		aa = bI
		ab = bJ
		ac = bK
		ad = bL
		ae = bM
		af = bN
		ag = bO
		goto x
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
	aa = bI
	ab = bJ
	ac = bK
	ad = bL
	ae = bM
	af = bN
	ag = bO
x:
	if ad == 0 {
		goto y
	}
	gr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gr {
		goto y
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gs
	if gs != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
y:
	if af == 0 {
		goto z
	}
	gt = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gt {
		goto z
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gu
	if gu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
z:
	if ag == 0 {
		goto A
	}
	gv = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gv {
		goto A
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gw
	if gw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
A:
	if ae == 0 {
		ah = aa
		ai = ab
		L = ac
		goto h
	}
	gx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gx {
		ah = aa
		ai = ab
		L = ac
		goto h
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gy
	if gy != 0 {
		ah = aa
		ai = ab
		L = ac
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	ah = aa
	ai = ab
	L = ac
h:
	gz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gz {
		goto U
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gA
	if gA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
U:
	gB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gB {
		goto V
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gC
	if gC != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
V:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bP == 0 {
		goto B
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gD {
		goto B
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gE
	if gE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
B:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bQ == 0 {
		goto C
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gF {
		goto C
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gG
	if gG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
C:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bR == 0 {
		a5 = L
		goto g
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gH {
		a5 = L
		goto g
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = gI
	if gI != 0 {
		a5 = L
		goto g
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	a5 = L
	goto g
H:
	switch l2 + -2 {
	case 0:
		b3 = bW
		goto W
	case 1:
		goto ba
	default:
		goto aQ
	}
I:
	b1 = 0
	gS = m.G1
	gT = Fn524(m, l3, l1+l2<<2, b+80, b1, b+64, l2, bX, gS+71047, b1)
	a = m.M
	if gT < b1 {
		goto l
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if c0 != 0 {
		a6 = c0
		goto bb
	}
	gU = m.G5
	c1 = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < c1 {
		goto bc
	}
	gV = m.G5
	*(*int32)(unsafe.Add(a, uint32(gV))) = c1 + 1
bc:
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c2
	a6 = c2
bb:
	if 1 < uint32(l2) {
		I = a6
		goto c
	}
	gW = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if gW == 0 {
		gJ = l2
		goto L
	}
	b2 = l2 + 1
	if b2 == 2 {
		I = a6
		goto c
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b+64+b2<<2)))
	if gX == 0 {
		gJ = b2
		goto L
	}
	I = a6
	goto c
J:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cZ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < cZ {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = cZ + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b0
	goto I
K:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < cY {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = cY + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bZ
	goto J
aP:
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < cX {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = cX + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bY
	goto K
W:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < c4 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = c4 + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c5 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < c5 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = c5 + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b5
	if b3 != 0 {
		I = b3
		goto c
	}
	gY = m.G5
	c6 = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < c6 {
		goto bi
	}
	gZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(gZ))) = c6 + 1
bi:
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c7
	I = c7
	goto c
ba:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < c3 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = c3 + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	b3 = a7
	goto W
aR:
	c8 = av + 7301
	goto aS
aT:
	c9 = 2
	goto aU
X:
	aX = 0
	p = aX
	q = J
	r = gm
	s = aX
	t = aX
	u = gn
	v = aX
	w = aX
	goto a
p:
	gm = cT
	gn = 3716
	goto X
aY:
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df == 0 {
		goto bk
	}
	g7 = m.G11
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.G5
	ha = m.Env.PyErr_GivenExceptionMatches(m, df, g8)
	a = m.M
	if ha == 0 {
		cT = g9
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	hb = m.G5
	dg = Fn410(m, b6)
	a = m.M
	if dg == 0 {
		cT = hb
		goto p
	}
	B = dg
	goto M
aZ:
	b7 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dh {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dh + 1
bl:
	di = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < di {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = di + 1
bm:
	dj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dj {
		goto Y
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dk
	if dk != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Y:
	dl = b + 80
	ax = b7
	dm = 1
	aj = b8
	goto a0
Z:
	gm = c
	gn = 3718
	goto X
a1:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto bn
	}
	hk = m.G11
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.Env.PyErr_GivenExceptionMatches(m, dx, hl)
	a = m.M
	if hm == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	dy = Fn410(m, b9)
	a = m.M
	if dy == 0 {
		goto Z
	}
	C = dy
	goto P
a2:
	ca = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < dz {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = dz + 1
bo:
	dA = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < dA {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = dA + 1
bp:
	dB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dB {
		goto aa
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dC
	if dC != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aa:
	ak = ca
	dD = b + 80
	N = cb
	dE = 2
	goto a3
a6:
	dP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dP {
		goto ab
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dQ
	if dQ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ab:
	dR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dR {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dR + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	cc = 0
	e = m.Env.PyObject_VectorcallMethod(m, hs, b+80, int32(-2147483645), cc)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dS {
		goto ac
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dT
	if dT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ac:
	if e == 0 {
		a9 = 0
		p = a9
		q = d
		r = c
		s = cc
		t = a9
		u = 3720
		v = a9
		w = a9
		goto a
	}
	ht = m.G31
	if e == ht {
		goto ad
	}
	hu = m.G30
	if e == hu {
		goto ad
	}
	hv = m.G5
	if e != hv {
		goto br
	}
ad:
	hw = m.G31
	dW = base.B2i32(e == hw)
bs:
	if dW == 0 {
		goto bt
	}
	dX = *(*int32)(unsafe.Add(a, uint32(e)))
	if dX <= 1073741823 {
		goto bu
	}
	ah = d
	ai = c
	L = e
	goto h
b:
	gb = 0
	p = e
	q = d
	r = c
	s = aq
	t = ar
	u = as
	v = gb
	w = gb
	goto a
br:
	dU = 0
	dV = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if dU <= dV {
		dW = dV
		goto bs
	}
	aq = 0
	ar = dU
	as = 3721
	goto b
bt:
	hx = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[84])))
	hy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(hy)+72))
	if d0 == 0 {
		goto bv
	}
	hz = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, d, dZ)
	a = m.M
	x = hz
bw:
	if x != 0 {
		goto bx
	}
	bo = cc
	bp = 3724
D:
	aq = bo
	ar = 0
	as = bp
	goto b
bu:
	dY = dX + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dY
	ba = 0
	cU = e
	cV = dY
	bI = d
	bJ = c
	bK = e
	bL = ba
	bM = ba
	bN = ba
	bO = ba
	goto a9
bv:
	hA = m.Env.PyObject_GetAttr(m, d, dZ)
	a = m.M
	x = hA
	goto bw
bx:
	hB = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[85])))
	if x != d1 {
		goto by
	}
	bb = 0
E:
	d5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d5 {
		goto ae
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d6
	if d6 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ae:
	if bb == 0 {
		goto bz
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d7 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d7 + 1
bA:
	d8 = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[79])))
	cd = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[86])))
	hH = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, hG, cd, hH)
	a = m.M
	if az == 0 {
		goto bB
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d9 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = d9 + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	aL = az
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aL
	iL = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	f4 = m.Env.PyObject_VectorcallMethod(m, iM, b+80, int32(-2147483646), int32(0))
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f5 {
		goto af
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f6
	if f6 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	f7 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < f7 {
		goto ag
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = f8
	if f8 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ag:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bn
	if f4 == bn {
		goto bE
	}
	f9 = f4
	ga = bn
bF:
	cA = 0
	au = e
	aY = d
	aZ = c
	a0 = f9
	a1 = ga
	a2 = cA
	a3 = cA
	a4 = cA
	goto w
bE:
	bo = bn
	bp = 3725
	goto D
i:
	f2 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < f2 {
		goto ah
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = f3
	if f3 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ah:
	cB = e
	cC = bi
	cD = d
	cE = 0
	cF = bj
	cG = bk
	cH = bl
	cI = bm
	goto a7
F:
	bi = cv
	ap = cw
	bj = 0
	bk = cx
	bl = cy
	bm = cz
	goto i
G:
	f1 = 0
	cv = f1
	cw = cs
	cx = ct
	cy = cu
	cz = f1
	goto F
by:
	d2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hC = m.G36
	if d2 == hC {
		hD = *(*int32)(unsafe.Add(a, uint32(x)+8))
		bb = (hD ^ -1) & 1
		goto E
	}
	hE = m.G35
	if d2 == hE {
		iT = *(*float64)(unsafe.Add(a, uint32(x)+8))
		bb = base.F64_ne(iT, float64(0))
		goto E
	}
	d3 = 0
	hF = m.Env.PyObject_RichCompare(m, x, d1, int32(3))
	a = m.M
	d4 = Fn423(m, hF)
	a = m.M
	if d3 <= d4 {
		bb = d4
		goto E
	}
	cs = x
	ct = 3724
	cu = d3
	goto G
bz:
	hL = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[88])))
	hM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(hM)+72))
	if ef == 0 {
		goto bG
	}
	hN = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, c, ee)
	a = m.M
	P = hN
bH:
	if P != 0 {
		goto bI
	}
	bo = 0
	bp = 3726
	goto D
bB:
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea == 0 {
		goto ai
	}
	hI = m.G11
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = m.Env.PyErr_GivenExceptionMatches(m, ea, hJ)
	a = m.M
	if hK != 0 {
		goto bJ
	}
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eb
	ec = eb
	ed = 3725
bK:
	O = 0
	bq = e
	at = c
	br = d
	bs = O
	bt = ec
	bu = O
	bv = ed
	bw = O
	bx = O
	by = O
	bz = O
	bA = O
	goto r
ai:
	ce = Fn410(m, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ce
	if ce != 0 {
		aL = ce
		goto bD
	}
	ec = 0
	ed = 3725
	goto bK
bJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
bG:
	hO = m.Env.PyObject_GetAttr(m, c, ee)
	a = m.M
	P = hO
	goto bH
bI:
	l = m.Env.PyNumber_Negative(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	cf = 3726
	if l == 0 {
		cs = P
		ct = cf
		cu = 0
		goto G
	}
	eg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eg {
		goto aj
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eh
	if eh != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aj:
	hP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hQ = m.G36
	if hP != hQ {
		goto bL
	}
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ei {
		n = d
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ei + 1
	n = d
ak:
	ek = 0
	el = Fn558(m, l, n)
	a = m.M
	if el < ek {
		goto al
	}
	if el == 0 {
		goto bM
	}
	hR = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[88])))
	hS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	en = *(*int32)(unsafe.Add(a, uint32(hS)+72))
	if en == 0 {
		goto bN
	}
	hT = m.T0[en].(func(*base.Module, int32, int32) int32)(m, c, em)
	a = m.M
	Q = hT
bO:
	if Q == 0 {
		goto al
	}
	eo = 0
	ep = Fn598(m, n, Q)
	a = m.M
	if ep < eo {
		cv = Q
		cw = n
		cx = cf
		cy = eo
		cz = l
		goto F
	}
	eq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eq {
		goto am
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = er
	if er != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
am:
	es = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < es {
		goto an
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = et
	if et != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	eu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eu {
		goto ao
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ev
	if ev != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ao:
	if ep == 0 {
		goto j
	}
	ew = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ew {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ew + 1
bP:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	y = m.Env.PyObject_VectorcallMethod(m, hW, b+80, int32(-2147483647), R)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ex {
		goto ap
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ey
	if ey != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ap:
	if y != 0 {
		goto bQ
	}
	aq = 0
	ar = R
	as = 3729
	goto b
al:
	cv = 0
	cw = n
	cx = cf
	cy = ek
	cz = l
	goto F
aq:
	aK = 0
	aN = e
	aO = d
	aP = aK
	aQ = fY
	aR = fZ
	aS = aK
	aT = f0
	aU = aK
	aV = aK
	aW = aK
	goto T
bL:
	ej = m.Env.PyNumber_Long(m, d)
	a = m.M
	if ej != 0 {
		n = ej
		goto ak
	}
	fY = 0
	fZ = 3726
	f0 = l
	goto aq
bQ:
	h1 = m.G31
	if y == h1 {
		goto ar
	}
	h2 = m.G30
	if y == h2 {
		goto ar
	}
	h3 = m.G5
	if y != h3 {
		goto bR
	}
ar:
	h4 = m.G31
	eM = base.B2i32(y == h4)
bS:
	eN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eN {
		goto as
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eO
	if eO != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
as:
	if eM == 0 {
		goto bT
	}
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[90])))
	D = Fn382(m, h6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	eP = 3730
	if D != 0 {
		goto bU
	}
	aq = 0
	ar = R
	as = eP
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	eD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eD {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eD + 1
bV:
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[86])))
	aA = Fn382(m, hY)
	a = m.M
	if aA != 0 {
		goto bW
	}
	fY = 0
	fZ = 3727
	f0 = c
	goto aq
bM:
	ez = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ez {
		goto at
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eA
	if eA != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
at:
	eB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eB {
		goto j
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eC
	if eC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto j
bN:
	hU = m.Env.PyObject_GetAttr(m, c, em)
	a = m.M
	Q = hU
	goto bO
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aA
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	eE = m.Env.PyObject_VectorcallMethod(m, h0, b+80, int32(-2147483646), int32(0))
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eF {
		goto au
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eG
	if eG != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	eH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eH {
		goto av
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eI
	if eI != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
av:
	eJ = 0
	if eE != 0 {
		f9 = eE
		ga = eJ
		goto bF
	}
	bo = eJ
	bp = 3727
	goto D
bR:
	eK = 0
	eL = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if eK <= eL {
		eM = eL
		goto bS
	}
	cs = y
	ct = 3729
	cu = eK
	goto G
bT:
	h9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ia = m.G36
	if h9 != ia {
		goto bX
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eZ {
		h = d
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eZ + 1
	h = d
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	ib = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[91])))
	ic = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(ic)+72))
	if e2 == 0 {
		goto bY
	}
	id = m.T0[e2].(func(*base.Module, int32, int32) int32)(m, f, e1)
	a = m.M
	g = id
bZ:
	if g != 0 {
		goto b0
	}
	aq = h
	ar = R
	as = 3734
	goto b
bU:
	h7 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	h8 = m.G43
	if h7 == h8 {
		goto b1
	}
	aB = D
	eU = b + 84
	ch = 0
	eV = -2147483647
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ch
	eW = Fn399(m, aB, eU, eV)
	a = m.M
	Fn368(m, ch)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eX {
		goto ax
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eY
	if eY != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ax:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	if eW != 0 {
		au = e
		aY = d
		aZ = c
		a0 = eW
		a1 = E
		a2 = E
		a3 = E
		a4 = E
		goto w
	}
	p = e
	q = d
	r = c
	s = E
	t = E
	u = eP
	v = E
	w = E
	goto a
b1:
	bc = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < eQ {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = eQ + 1
b3:
	eR = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eR {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = eR + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bc
	eS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eS {
		goto ay
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eT
	if eT != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ay:
	aB = bc
	eU = b + 80
	ch = cg
	eV = 2
	goto b2
bX:
	e0 = m.Env.PyNumber_Long(m, d)
	a = m.M
	if e0 != 0 {
		h = e0
		goto aw
	}
	aq = 0
	ar = R
	as = 3733
	goto b
bY:
	ie = m.Env.PyObject_GetAttr(m, f, e1)
	a = m.M
	g = ie
	goto bZ
b0:
	ig = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[88])))
	ih = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(ih)+72))
	if e4 == 0 {
		goto b5
	}
	ii = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, c, e3)
	a = m.M
	F = ii
b6:
	if F != 0 {
		goto b7
	}
	p = e
	q = d
	r = c
	s = h
	t = R
	u = 3735
	v = g
	w = 0
	goto a
b5:
	ij = m.Env.PyObject_GetAttr(m, c, e3)
	a = m.M
	F = ij
	goto b6
b7:
	ci = 3735
	e5 = 0
	e6 = m.Env.PyObject_Size(m, g)
	a = m.M
	if e6 == -1 {
		bi = e5
		ap = F
		bj = h
		bk = ci
		bl = g
		bm = 0
		goto i
	}
	S = m.Env.PyLong_FromSsize_t(m, e6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	if S == 0 {
		bi = e5
		ap = F
		bj = h
		bk = ci
		bl = g
		bm = 0
		goto i
	}
	cj = 0
	j = Fn626(m, F, S, cj)
	a = m.M
	if j == cj {
		bi = cj
		ap = F
		bj = h
		bk = ci
		bl = g
		bm = S
		goto i
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e7 {
		goto az
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e8
	if e8 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
az:
	e9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e9 {
		goto aA
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fa
	if fa != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aA:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bd
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[85])))
	fb = Fn402(m, j, il)
	a = m.M
	if !(bd <= fb) {
		p = e
		q = d
		r = c
		s = h
		t = bd
		u = 3736
		v = g
		w = j
		goto a
	}
	if fb == 0 {
		goto b8
	}
	im = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[92])))
	al = m.Env.PyNumber_Multiply(m, in, j)
	a = m.M
	if al != 0 {
		goto b9
	}
	p = e
	q = d
	r = c
	s = h
	t = bd
	u = 3737
	v = g
	w = j
	goto a
d:
	U = 0
	an = Fn627(m, z, U, U, b+108, U, U, U, U)
	a = m.M
	if an != 0 {
		goto ca
	}
	p = e
	q = d
	r = c
	s = h
	t = U
	u = 3742
	v = z
	w = j
	goto a
b8:
	cl = 0
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[85])))
	fh = Fn400(m, j, ip)
	a = m.M
	if cl <= fh {
		goto cb
	}
	p = e
	q = d
	r = c
	s = h
	t = cl
	u = 3738
	v = g
	w = j
	goto a
b9:
	fc = 0
	ck = Fn590(m, al, g, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ck
	if ck == 0 {
		be = 0
		bq = e
		at = al
		br = d
		bs = be
		bt = h
		bu = be
		bv = 3737
		bw = g
		bx = fc
		by = j
		bz = be
		bA = be
		goto r
	}
	fd = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fd {
		goto aB
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fe
	if fe != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aB:
	ff = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ff {
		goto aC
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fg
	if fg != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	z = ck
	goto d
cb:
	if fh == 0 {
		z = g
		goto d
	}
	am = m.Env.PyNumber_Negative(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	if am == 0 {
		p = e
		q = d
		r = c
		s = h
		t = cl
		u = 3739
		v = g
		w = j
		goto a
	}
	T = 0
	bf = Fn627(m, g, T, T, b+104, T, T, T, T)
	a = m.M
	if bf == 0 {
		fi = 0
		aN = e
		aO = d
		aP = fi
		aQ = h
		aR = 3739
		aS = g
		aT = am
		aU = T
		aV = fi
		aW = j
		goto T
	}
	fj = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fj {
		goto aD
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fk
	if fk != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fl {
		z = bf
		goto d
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fm
	if fm != 0 {
		z = bf
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	z = bf
	goto d
ca:
	V = 0
	W = Fn627(m, z, V, V, V, b+108, V, V, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	if W != 0 {
		goto cc
	}
	fW = V
	fX = 0
cd:
	cr = 0
	aD = an
	aE = cr
	aF = cr
	aG = 3742
	aH = fW
	aI = fX
	aJ = cr
k:
	bq = e
	at = aD
	br = d
	bs = aE
	bt = h
	bu = aF
	bv = aG
	bw = z
	bx = aH
	by = j
	bz = aI
	bA = aJ
	goto r
cc:
	fn = 0
	k = Fn590(m, an, W, fn)
	a = m.M
	if k == 0 {
		fW = W
		fX = fn
		goto cd
	}
	fo = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fo {
		goto aE
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fp
	if fp != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aE:
	fq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fq {
		goto aF
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fr
	if fr != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aF:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fs
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[93])))
	o = Fn382(m, ir)
	a = m.M
	if o == fs {
		goto aG
	}
	is = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[94])))
	it = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(it)+72))
	if fu == 0 {
		goto ce
	}
	iu = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, f, ft)
	a = m.M
	G = iu
cf:
	if G != 0 {
		goto cg
	}
	bg = 0
	aD = o
	aE = bg
	aF = k
	aG = 3743
	aH = bg
	aI = bg
	aJ = bg
	goto k
aG:
	p = e
	q = d
	r = c
	s = h
	t = k
	u = 3743
	v = z
	w = j
	goto a
ce:
	iv = m.Env.PyObject_GetAttr(m, f, ft)
	a = m.M
	G = iv
	goto cf
cg:
	fv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fv {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = fv + 1
ch:
	fw = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	cm = 0
	i = m.Env.PyObject_VectorcallMethod(m, ix, b+80, int32(-2147483646), cm)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fx {
		goto aH
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fy
	if fy != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aH:
	cn = 3744
	if i == 0 {
		fz = 0
		aD = o
		aE = G
		aF = k
		aG = cn
		aH = cm
		aI = fz
		aJ = fz
		goto k
	}
	iy = m.G31
	if i == iy {
		goto aI
	}
	iz = m.G30
	if i == iz {
		goto aI
	}
	iA = m.G5
	if i != iA {
		goto ci
	}
aI:
	iB = m.G31
	fC = base.B2i32(i == iB)
cj:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if fC != 0 {
		goto ck
	}
	if 1073741823 < X {
		goto aJ
	}
	fD = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fD
	if fD != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aJ:
	iC = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[92])))
	fE = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < fE {
		A = co
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = fE + 1
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[92])))
	A = iE
e:
	iF = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[84])))
	iG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(iG)+72))
	if fG == 0 {
		goto cl
	}
	iH = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, f, fF)
	a = m.M
	ao = iH
cm:
	if ao != 0 {
		goto cn
	}
	aD = o
	aE = G
	aF = k
	aG = cn
	aH = cm
	aI = 0
	aJ = A
	goto k
ci:
	fA = 0
	fB = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if fA <= fB {
		fC = fB
		goto cj
	}
	aD = o
	aE = G
	aF = k
	aG = cn
	aH = 0
	aI = i
	aJ = fA
	goto k
ck:
	if 1073741823 < X {
		A = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = X + 1
	if X == 1073741823 {
		A = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		A = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	A = i
	goto e
cl:
	iI = m.Env.PyObject_GetAttr(m, f, fF)
	a = m.M
	ao = iI
	goto cm
cn:
	iJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	iK = m.G43
	if iJ == iK {
		goto co
	}
	aC = o
	fL = b + 80 | 4
	cq = 0
	fM = -2147483645
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	fN = Fn399(m, aC, fL, fM)
	a = m.M
	Fn368(m, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fO {
		goto aK
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fP
	if fP != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aK:
	fQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fQ {
		goto aL
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fR
	if fR != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aL:
	fS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fS {
		goto aM
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fT
	if fT != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aM:
	fU = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fU {
		goto aN
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fV
	if fV != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aN:
	if fN == 0 {
		goto aG
	}
	au = e
	aY = d
	aZ = c
	a0 = fN
	a1 = h
	a2 = k
	a3 = z
	a4 = j
	goto w
co:
	bh = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bh
	cp = *(*int32)(unsafe.Add(a, uint32(o)+8))
	fH = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fH {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = fH + 1
cq:
	fI = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < fI {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = fI + 1
cr:
	fJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fJ {
		goto aO
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fK
	if fK != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aO:
	aC = cp
	fL = b + 80
	cq = bh
	fM = 4
	goto cp
}
func Fn788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fs = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fs
	iI = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[101])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 103078
	gc = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto as
	}
	cF = R + 6331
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
	cH = R + 30434
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cH
	gd = m.G10
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_Format(m, ge, R+123345, b)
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
	Fn388(m, cL+99077, 3969, cL+2422)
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
	Fn388(m, fh+99077, f, fh+2422)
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
	gk = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[79])))
	ba = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[102])))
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
	c9 = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[88])))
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
	ak = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[103])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+224))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[104])))
	if cC < 1 {
		goto J
	}
	ga = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if ga != 16 {
		goto J
	}
	cD = m.G1
	cE = cC + -1
	*(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[104]))) = cE
	aa = *(*int32)(unsafe.Add(a, uint32(cD+900452+cE<<2)+uint32(_consts[105])))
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
	fu = Fn524(m, l3, l1+l2<<2, b+176, aD, b+224, l2, as, ft+103078, aD)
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
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ai + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ai + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ai + 123923
	fO = m.G10
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_Format(m, fP, ai+123345, b+144)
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
	cF = R + 7301
	goto at
au:
	cG = 1
	goto av
aw:
	cH = R + 123923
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
	dc = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[88])))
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
	cZ = Fn410(m, ba)
	a = m.M
	if cZ != 0 {
		s = cZ
		goto H
	}
bK:
	gq = m.G15
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = Fn387(m, S, gr)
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
	Fn391(m, S, B, A, C)
	a = m.M
	gt = m.G5
	if l != gt {
		bc = bb
		goto I
	}
	c2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c2 + 92510
	gu = m.G27
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_Format(m, gv, c2+11168, b+32)
	a = m.M
	f = 3979
	g = d
	h = 0
	goto a
bL:
	Fn391(m, S, B, A, C)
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
	dl = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[106])))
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
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = di + 92510
		gH = m.G27
		gI = *(*int32)(unsafe.Add(a, uint32(gH)))
		gJ = m.Env.PyErr_Format(m, gI, di+11168, b+48)
		a = m.M
		f = 3980
		g = d
		h = 0
		goto a
	}
	gK = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[106])))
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
	du = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[107])))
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
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = dr + 92510
		gT = m.G27
		gU = *(*int32)(unsafe.Add(a, uint32(gT)))
		gV = m.Env.PyErr_Format(m, gU, dr+11168, b+64)
		a = m.M
		f = 3981
		g = d
		h = 0
		goto a
	}
	gW = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[107])))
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
	dD = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[108])))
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
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = dA + 92510
		g5 = m.G27
		g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
		g7 = m.Env.PyErr_Format(m, g6, dA+11168, b+80)
		a = m.M
		f = 3982
		g = d
		h = 0
		goto a
	}
	g8 = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[108])))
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
	dM = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[109])))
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
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = dJ + 92510
		hh = m.G27
		hi = *(*int32)(unsafe.Add(a, uint32(hh)))
		hj = m.Env.PyErr_Format(m, hi, dJ+11168, b+96)
		a = m.M
		f = 3983
		g = d
		h = 0
		goto a
	}
	hk = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[109])))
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
	dV = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[110])))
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
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = dS + 92510
		ht = m.G27
		hu = *(*int32)(unsafe.Add(a, uint32(ht)))
		hv = m.Env.PyErr_Format(m, hu, dS+11168, b+112)
		a = m.M
		f = 3984
		g = d
		h = 0
		goto a
	}
	hw = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[110])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d8 + 92510
	hO = m.G27
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_Format(m, hP, d8+11168, b+128)
	a = m.M
	f = 3992
	g = d
	h = 0
	goto a
cg:
	hJ = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[111])))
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
	d0 = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[111])))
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
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[112])))
	il = m.G9
	ad = Fn382(m, ik)
	a = m.M
	if ad != 0 {
		goto cr
	}
	i = 3999
	j = il
	goto b
cs:
	ib = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[113])))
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
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[112])))
	T = Fn382(m, h5)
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
	d9 = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[113])))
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
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[114])))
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
	ei = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[113])))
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
	U = Fn590(m, T, h6, 0)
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
	V = Fn789(m, d, U)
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
	G = Fn790(m, V)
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
	et = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[113])))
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
	e2 = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[115])))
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
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[112])))
	W = Fn382(m, iy)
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
	im = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = im
	in = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[116])))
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
	eK = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[115])))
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
	X = Fn590(m, W, iz, 0)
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
	Y = Fn791(m, d, X)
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
	J = Fn790(m, Y)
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
	eW = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[115])))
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
func Fn966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, al, am, an, ao, ap, c, B, aq, d, ar, as, at, au, C int32
	var av, D, p, E, q, r, F, G, s, H, aw, g, I, t, u, J int32
	var ax, K, v, f, ay, az, aA, k, w, L, x, N, aB, O, y, P int32
	var aC, Q, h, z, aD, A, aE, R, S, T, l, U, V, aF, aG, aH int32
	var W, aI, aJ, aK, i, X, Y, aL, Z, aa, n, ab, ac, j, ad, ae int32
	var aM, af, ag, ah, o, ai, aj, e int32
	_ = aK
	ak = m.G0
	b = ak - 32
	m.G0 = b
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(am)
	if al == 0 {
		goto o
	}
	an = m.G1
	ao = m.G25
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetString(m, ap, an+61832)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	aq = m.G29
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	if l1 == d {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if -1 < as {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if at&64 == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if -1 < C {
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if av&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aE = Fn969(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aE {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	ai = Fn952(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai != 1 {
		goto w
	}
	e = aj
	goto a
e:
	Fn970(m, l1, l2, l3, 0)
	a = m.M
	goto v
u:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[117])))
	if aG != aH {
		goto x
	}
	W = Fn966(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if j == 0 {
		goto y
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aM)
	e = j
	goto a
f:
	aD = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aD
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	aw = m.G14
	g = base.B2i32(d == aw)
	goto b
z:
	u = d + 16
	J = t
D:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ax {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if -1 < az {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aA&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if aB == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aC = m.G14
	if f == aC {
		h = k
		goto d
	}
	goto c
L:
	Fn957(m, l0)
	a = m.M
	goto e
x:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[118])))
	aK = m.Env.PyObject_GetOptionalAttr(m, c, aJ, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	n = Fn961(m, i, b|4, aa+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		j = n
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	af = 0
	ag = Fn951(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ag == 1 {
		e = ah
		goto a
	}
	Fn953(m, ag, ah, 0)
	a = m.M
	e = af
	goto a
w:
	Fn953(m, ai, aj, 0)
	a = m.M
	e = o
	goto a
}
func Fn1534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e2 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e2
	hP = *(*int64)(unsafe.Add(a, uint32(bv)+uint32(_consts[120])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH + 110951
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aH + 30434
	e5 = m.G10
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, aH+123345, b+32)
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
	Fn1370(m, e0+110896, 307, e0+2819)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aZ + 110951
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aZ + 30434
	hM = m.G10
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_Format(m, hN, aZ+123345, b+64)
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
	ff = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[121])))
	bb = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[122])))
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
	aK = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[123])))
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
	e9 = Fn1495(m, l3, bw, b+96, a7, b+112, l2, aG, e8+110951, a7)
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
	e4 = Fn1495(m, l3, bw, b+96, a4, b+112, l2, aG, e3+110951, a4)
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
	Fn1370(m, eR+110896, aC, eR+2819)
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
	bJ = Fn1373(m, bb)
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
	b2 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[124])))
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
	bN = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[125])))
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
	bP = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[125])))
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
	n = Fn1535(m, A, J)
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
	b4 = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[124])))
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
	o = Fn1535(m, B, L)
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
	ce = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[126])))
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
	cg = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[126])))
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
	cp = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[127])))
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
	cr = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[127])))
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
	p = Fn1535(m, C, P)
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
	cA = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[128])))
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
	cF = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[128])))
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
	Fn1339(m, aS)
	a = m.M
	Fn1339(m, aT)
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
	dx = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[129])))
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
	dl = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[128])))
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
	cK = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[128])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = cM + 25335
	gk = m.G4
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_Format(m, gl, cM+123566, b)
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
	cN = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[130])))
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
	gw = Fn1509(m, R, gv, b+140, b+124, b+128, cY)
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
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[131])))
	an = Fn1362(m, gy, b+100, -2147483647)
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
	Fn1339(m, S)
	a = m.M
	Fn1339(m, T)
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
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[130])))
	U = Fn1519(m, G, aN, gK, b+140, b+132)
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
	Fn1339(m, gL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = U
	gM = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aP = aO
	aQ = aO
bW:
	gN = *(*int32)(unsafe.Add(a, uint32(b)+140))
	gO = Fn1509(m, U, gN, b+136, b+120, b+124, gM)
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
	Fn1339(m, aQ)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn1339(m, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bn
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bo
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[131])))
	ao = Fn1362(m, gQ, b+100, -2147483647)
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
	c8 = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[128])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = da + 25335
	gG = m.G4
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = m.Env.PyErr_Format(m, gH, da+123566, b+16)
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
	Fn1339(m, aP)
	a = m.M
	Fn1339(m, aQ)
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
	dn = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[128])))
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
	dz = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[129])))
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
	q = Fn1535(m, H, X)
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
	dJ = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[132])))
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
	dP = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[132])))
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
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[130])))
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
	d5 = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[132])))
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
	ec = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[132])))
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
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[130])))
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
	y = Fn1535(m, x, aa)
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
func Fn1576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hH, b, cX, hI, aZ, cY, bD, cZ, bE, c0, bF, hJ, hK, bG, c1, bH int32
	var c2, a0, hL, hM, hN, bI, hO, hP, c3, bJ, bK, c4, hQ, c5, c6, bL int32
	var ag, ah, hR, hS, hT, hU, c7, a1, aF, c8, g, c9, hV, bM, da, hW int32
	var hX, a2, db, hY, hZ, dc, dd, a3, de, h0, df, bN, dg, f, bO, bP int32
	var dh, j, u, d, e, h1, h2, di, h3, bQ, dj, bR, dk, dl, bS, bT int32
	var dm, dn, h4, h5, h6, do, dp, dq, h7, bU, h8, aG, dr, ds, h9, ia int32
	var ib, dt, v, ic, du, id, dv, ie, ig, w, p, dw, dx, ih, ii, bV int32
	var bW, dy, dz, dA, dB, dC, ai, H, dD, ij, I, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, dN, dO, q, c, a4, dP, dQ, aH, bX, ik, il, bY int32
	var im, bZ, a5, E, dR, in, a6, io, r, dS, dT, ip, iq, ir, dU, x int32
	var is, dV, it, dW, iu, iv, y, b0, dX, dY, iw, ix, b1, b2, dZ, d0 int32
	var d1, d2, aj, d3, J, d4, iy, K, d5, z, d6, d7, d8, d9, ea, eb int32
	var ec, ed, ee, ef, eg, a7, eh, iz, iA, ei, ej, iB, iC, iD, ek, A int32
	var iE, el, iF, em, iG, iH, i, en, eo, iI, ep, iJ, eq, iK, iL, k int32
	var aI, er, es, et, eu, iM, iN, iO, iP, l, iQ, ev, iR, ew, iS, iT int32
	var n, ex, iU, iV, iW, iX, ey, ez, eA, eB, eC, iY, eD, iZ, eE, i0 int32
	var i1, h, i2, i3, b3, b4, i4, i5, i6, i7, aJ, b5, eF, i8, eG, i9 int32
	var ja, jb, eH, jc, jd, je, jf, a8, jg, jh, aK, eI, eJ, eK, ji, b6 int32
	var eL, jj, jk, B, jl, eM, jm, eN, jn, jo, o, eO, jp, jq, jr, js int32
	var eP, eQ, aL, eR, eS, eT, eU, jt, b7, ju, aM, eV, eW, jv, jw, jx int32
	var eX, C, jy, eY, jz, eZ, jA, jB, s, b8, e0, e1, e2, jC, e3, jD int32
	var e4, jE, jF, L, jG, jH, b9, ca, e5, e6, e7, e8, e9, fa, ak, N int32
	var jI, O, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, cb, fl, fm, fn int32
	var fo, fp, fq, fr, P, jJ, jK, cc, cd, fs, ft, fu, fv, Q, al, fw int32
	var fx, jL, R, fy, D, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ int32
	var fK, fL, fM, am, fN, fO, fP, fQ, fR, fS, aN, fT, fU, fV, a9, fW int32
	var jM, jN, fX, jO, jP, an, ce, fY, fZ, f0, jQ, jR, jS, jT, jU, jV int32
	var jW, jX, f1, f2, jY, ao, f3, aO, f4, f5, f6, f7, f8, f9, ga, gb int32
	var gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, cf, gm, gn, gp, aP, S int32
	var gq, gr, gs, gt, gu, T, U, gv, gw, gx, gy, gz, gA, gB, gC, gD int32
	var gE, gF, gG, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs int32
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, gH, gI, gJ, gK, gL int32
	var gM, gN, gO, gP, gQ, V, ap, aq, ar, as, at, au, av, F, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, gR, gS, cE, cF, cG, cH, aQ, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, gT, gU, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, gV, gW, W, X int32
	var br, Y, Z, bs, bt, bu, bv, bw, aa, ab, ac, ad, ae, af, gX, gY int32
	var gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he int32
	var hf, hg, hh, cT, cU, cV, cW, hi, hj, hk, hl, hm, hn, aR, aS, bx int32
	var aT, aU, aV, ho, hp, hq, hr, hs, ht, hu, hv, G, t, by, hw, hx int32
	var bz, hy, hz, aW, bA, jZ, j0, j1, bB, hA, hB, bC, hC, hD, hE, aX int32
	var aY int32
	var j2, j3, j4, hF, hG int64
	var j5 float64
	_, _, _ = hN, i7, j1
	hH = m.G0
	b = hH - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	cX = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hI
	j2 = *(*int64)(unsafe.Add(a, uint32(cX)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j2
	if l3 == 0 {
		goto R
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aZ < 0 {
		goto f
	}
	if aZ == 0 {
		goto R
	}
	cY = l1 + l2<<2
	switch l2 {
	case 0:
		goto aV
	case 1:
		goto S
	case 2:
		goto aW
	default:
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a0 + 56647
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a0 + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a0 + 30434
	hL = m.G10
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.Env.PyErr_Format(m, hM, a0+123345, b+16)
	a = m.M
g:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bC == 0 {
		goto l
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hC {
		goto l
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hD
	if hD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
l:
	hE = m.G1
	Fn1370(m, hE+56633, 644, hE+2819)
	a = m.M
	aX = 0
	aY = b
h:
	m.G0 = aY + 112
	return aX
f:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bB == 0 {
		goto g
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hA {
		goto g
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hB
	if hB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	goto g
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bA + 56647
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bA + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bA + 30434
	jZ = m.G10
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = m.Env.PyErr_Format(m, j0, bA+123345, b+48)
	a = m.M
	goto f
aY:
	aW = ag + 2
	goto a
aZ:
	aW = ag + 3
	goto a
i:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c8 = 0
	g = m.Env.PyList_New(m, c8)
	a = m.M
	if g != 0 {
		goto a0
	}
	c9 = m.G1
	Fn1370(m, c9+56633, 646, c9+2819)
	a = m.M
	G = c8
	t = b
j:
	by = *(*int32)(unsafe.Add(a, uint32(t)+72))
	if by == 0 {
		goto m
	}
	hw = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hw {
		goto m
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hx
	if hx != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
m:
	bz = *(*int32)(unsafe.Add(a, uint32(t)+76))
	if bz == 0 {
		aX = G
		aY = t
		goto h
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hy {
		aX = G
		aY = t
		goto h
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hz
	if hz != 0 {
		aX = G
		aY = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	aX = G
	aY = t
	goto h
T:
	c3 = (2 - l2) & 3
	if c3 == 0 {
		bL = l2
		goto a1
	}
	bJ = l2
	bK = b + 72 + l2<<2
	c4 = c3
a2:
	hQ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if hQ == 0 {
		aW = bJ
		goto a
	}
	c5 = bJ + 1
	c6 = c4 + -1
	if c6 != 0 {
		bJ = c5
		bK = bK + 4
		c4 = c6
		goto a2
	}
	bL = c5
a1:
	if uint32(l2+1) < 3 {
		goto i
	}
	ag = bL
	ah = b + 72 + bL<<2
a3:
	hR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if hR == 0 {
		aW = ag
		goto a
	}
	hS = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if hS != 0 {
		goto a4
	}
	aW = ag + 1
	goto a
aV:
	bI = 0
	hO = m.G1
	hP = Fn1495(m, l3, cY, b+80, bI, b+72, l2, aZ, hO+56647, bI)
	a = m.M
	if hP < bI {
		goto f
	}
	goto T
R:
	if l2 != 2 {
		goto aX
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	c1 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < c1 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = c1 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < c2 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = c2 + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bH
	goto i
S:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)))
	c0 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < c0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = c0 + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bE
	bF = 0
	hJ = m.G1
	hK = Fn1495(m, l3, cY, b+80, bF, b+72, l2, aZ, hJ+56647, bF)
	a = m.M
	if hK < bF {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto T
aW:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cZ {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cZ + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bD
	goto S
a4:
	hT = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	if hT == 0 {
		goto aY
	}
	hU = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	if hU == 0 {
		goto aZ
	}
	c7 = ag + 4
	if c7 != 2 {
		ag = c7
		ah = ah + 16
		goto a3
	}
	goto i
a0:
	hV = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[135])))
	da = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < da {
		a2 = bM
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = da + 1
	hW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[135])))
	a2 = hX
a9:
	db = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	hY = m.G20
	if db == hY {
		goto ba
	}
	hZ = m.G21
	if db != hZ {
		goto bb
	}
ba:
	dc = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dc {
		dd = 0
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dc + 1
	dd = 0
bc:
	dg = 0
	f = aF
	bO = dd
bd:
	bP = b + 84
	dh = 0
	j = dh
	u = dg
	d = a2
	e = dh
n:
	if bO != 0 {
		goto be
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h2 = m.G20
	di = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if h1 != h2 {
		goto bf
	}
	if di <= u {
		goto k
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(h3+u<<2)))
	dj = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if dj < 1073741824 {
		dl = dj
		bS = bQ
		goto U
	}
	bT = bQ
V:
	c = bT
	a4 = u + 1
bg:
	if j == 0 {
		goto o
	}
	dP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dP {
		goto o
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dQ
	if dQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto bh
	}
	bX = aH + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if aH != 1073741823 {
		goto bi
	}
bh:
	ik = *(*int32)(unsafe.Add(a, uint32(c)+4))
	il = *(*int32)(unsafe.Add(a, uint32(ik)+84))
	a5 = il
	E = c + 4
p:
	dR = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[121])))
	a6 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[136])))
	io = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, in, a6, io)
	a = m.M
	if a5&268435456 == 0 {
		goto bj
	}
	if r == 0 {
		goto bk
	}
	dS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dS {
		x = r
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dS + 1
	x = r
W:
	is = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[137])))
	it = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(it)+72))
	if dW == 0 {
		goto bl
	}
	iu = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, x, dV)
	a = m.M
	y = iu
bm:
	b0 = 651
	if y == 0 {
		gx = x
		gy = b0
		goto X
	}
	dX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dX {
		goto Y
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dY
	if dY != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	iw = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ix = m.G43
	if iw == ix {
		goto bn
	}
	aj = y
	d3 = -2147483648
	J = 0
	d4 = bP
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	iy = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[138])))
	if K == 0 {
		ed = aj
		ee = J
		goto bp
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d5 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = d5 + 1
bq:
	z = m.Env.PyObject_Vectorcall(m, aj, d4, d3, K)
	a = m.M
	if J == 0 {
		goto q
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d6 {
		goto q
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d7
	if d7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	d8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d8 {
		goto Z
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d9
	if d9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Z:
	ea = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ea {
		goto aa
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eb
	if eb != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aa:
	if z != 0 {
		goto br
	}
	ec = 0
	ed = ec
	ee = ec
bp:
	ef = 0
	gH = ef
	gI = ed
	gJ = c
	gK = ee
	gL = c
	gM = ef
	gN = f
	gO = d
	gP = e
	gQ = b0
bs:
	V = 0
	ap = gH
	aq = gI
	ar = gJ
	as = V
	at = gK
	au = gL
	av = gM
	F = gN
	aw = gO
	ax = gP
	ay = gQ
	az = V
	aA = V
	aB = V
	aC = V
	aD = V
	aE = V
b:
	gR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gR {
		goto ab
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gS
	if gS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ab:
	cE = ap
	cF = aq
	cG = as
	cH = at
	aQ = au
	cI = av
	cJ = aw
	cK = ax
	cL = ar
	cM = ay
	cN = az
	cO = aA
	cP = aB
	cQ = aC
	cR = aD
	cS = aE
bt:
	if aQ == 0 {
		goto r
	}
	gT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gT {
		goto r
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gU
	if gU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
r:
	if cI == 0 {
		W = cE
		X = cF
		br = b
		Y = cG
		Z = cH
		bs = g
		bt = cJ
		bu = cK
		bv = cL
		bw = cM
		aa = cN
		ab = cO
		ac = cP
		ad = cQ
		ae = cR
		af = cS
		goto s
	}
	ba = cE
	bb = cF
	bc = b
	bd = cG
	be = cH
	bf = cI
	bg = g
	bh = cJ
	bi = cK
	bj = cL
	bk = cM
	bl = cN
	bm = cO
	bn = cP
	bo = cQ
	bp = cR
	bq = cS
bu:
	gV = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gV {
		W = ba
		X = bb
		br = bc
		Y = bd
		Z = be
		bs = bg
		bt = bh
		bu = bi
		bv = bj
		bw = bk
		aa = bl
		ab = bm
		ac = bn
		ad = bo
		ae = bp
		af = bq
		goto s
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gW
	if gW != 0 {
		W = ba
		X = bb
		br = bc
		Y = bd
		Z = be
		bs = bg
		bt = bh
		bu = bi
		bv = bj
		bw = bk
		aa = bl
		ab = bm
		ac = bn
		ad = bo
		ae = bp
		af = bq
		goto s
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	W = ba
	X = bb
	br = bc
	Y = bd
	Z = be
	bs = bg
	bt = bh
	bu = bi
	bv = bj
	bw = bk
	aa = bl
	ab = bm
	ac = bn
	ad = bo
	ae = bp
	af = bq
s:
	if Z == 0 {
		goto t
	}
	gX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gX {
		goto t
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gY
	if gY != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
t:
	if W == 0 {
		goto u
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gZ {
		goto u
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = g0
	if g0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
u:
	if X == 0 {
		goto v
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < g1 {
		goto v
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = g2
	if g2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
v:
	if af == 0 {
		goto w
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < g3 {
		goto w
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = g4
	if g4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
w:
	if ae == 0 {
		goto x
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < g5 {
		goto x
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = g6
	if g6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
x:
	if Y == 0 {
		goto y
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < g7 {
		goto y
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = g8
	if g8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
y:
	if ad == 0 {
		goto z
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < g9 {
		goto z
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ha
	if ha != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
z:
	if ac == 0 {
		goto A
	}
	hb = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hb {
		goto A
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hc
	if hc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
A:
	if ab == 0 {
		goto B
	}
	hd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hd {
		goto B
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = he
	if he != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
B:
	if aa == 0 {
		goto C
	}
	hf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hf {
		goto C
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hg
	if hg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
C:
	hh = m.G1
	Fn1370(m, hh+56633, bw, hh+2819)
	a = m.M
	hj = br
	hk = bs
	hl = bt
	hm = bu
	hn = bv
bv:
	aR = 0
	aS = hj
	bx = hk
	aT = hl
	aU = hm
	aV = hn
bw:
	ho = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ho {
		goto ac
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hp
	if hp != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ac:
	if aT == 0 {
		goto D
	}
	hq = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hq {
		goto D
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hr
	if hr != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
D:
	if aV == 0 {
		goto E
	}
	hs = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hs {
		goto E
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ht
	if ht != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
E:
	if aU == 0 {
		G = aR
		t = aS
		goto j
	}
	hu = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hu {
		G = aR
		t = aS
		goto j
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hv
	if hv != 0 {
		G = aR
		t = aS
		goto j
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	G = aR
	t = aS
	goto j
F:
	hi = m.G1
	Fn1370(m, hi+56633, cT, hi+2819)
	a = m.M
	hj = b
	hk = g
	hl = cU
	hm = cV
	hn = cW
	goto bv
G:
	gH = cv
	gI = 0
	gJ = cw
	gK = cx
	gL = cy
	gM = cz
	gN = cA
	gO = cB
	gP = cC
	gQ = cD
	goto bs
H:
	cv = 0
	cw = cn
	cx = co
	cy = cp
	cz = cq
	cA = cr
	cB = cs
	cC = ct
	cD = cu
	goto G
I:
	cn = cg
	co = 0
	cp = ch
	cq = ci
	cr = cj
	cs = ck
	ct = cl
	cu = cm
	goto H
ad:
	cg = gB
	ch = gC
	ci = 0
	cj = gD
	ck = gE
	cl = gF
	cm = gG
	goto I
bb:
	a3 = m.Env.PyObject_GetIter(m, aF)
	a = m.M
	if a3 == 0 {
		de = 0
		cT = 648
		cU = a2
		cV = de
		cW = de
		goto F
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	df = *(*int32)(unsafe.Add(a, uint32(h0)+112))
	if df != 0 {
		dg = -1
		f = a3
		bO = df
		goto bd
	}
	bN = 0
	gB = bN
	gC = bN
	gD = a3
	gE = a2
	gF = bN
	gG = 648
	goto ad
ae:
	cg = c
	ch = c
	ci = 0
	cj = f
	ck = d
	cl = e
	cm = gA
	goto I
af:
	gA = 651
	goto ae
bx:
	gz = 0
	cv = gx
	cw = c
	cx = gz
	cy = c
	cz = gz
	cA = f
	cB = d
	cC = e
	cD = gy
	goto G
k:
	do = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < do {
		goto ag
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dp
	if dp != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ag:
	dq = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[121])))
	bU = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[136])))
	h8 = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, h7, bU, h8)
	a = m.M
	if aG == 0 {
		goto by
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dr {
		v = aG
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = dr + 1
	v = aG
ah:
	ic = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[139])))
	id = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(id)+72))
	if dv == 0 {
		goto bz
	}
	ie = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, v, du)
	a = m.M
	w = ie
bA:
	if w != 0 {
		goto bB
	}
	p = 0
	ba = p
	bb = p
	bc = b
	bd = p
	be = p
	bf = v
	bg = g
	bh = d
	bi = e
	bj = j
	bk = 663
	bl = p
	bm = p
	bn = p
	bo = p
	bp = p
	bq = p
	goto bu
be:
	dm = m.T0[bO].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if dm != 0 {
		c = dm
		a4 = u
		goto bg
	}
	dn = m.Env.PyErr_Occurred(m)
	a = m.M
	if dn == 0 {
		goto k
	}
	h4 = m.G22
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = Fn1392(m, dn, h5)
	a = m.M
	if h6 != 0 {
		goto bC
	}
	gB = j
	gC = 0
	gD = f
	gE = d
	gF = e
	gG = 648
	goto ad
U:
	*(*int32)(unsafe.Add(a, uint32(bS))) = dl + 1
	bT = bS
	goto V
bf:
	if di <= u {
		goto k
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f+16+u<<2)))
	dk = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < dk {
		bT = bR
		goto V
	}
	dl = dk
	bS = bR
	goto U
bC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
by:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto ai
	}
	h9 = m.G11
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_GivenExceptionMatches(m, ds, ia)
	a = m.M
	if ib != 0 {
		goto bD
	}
	cT = 663
	cU = d
	cV = e
	cW = j
	goto F
ai:
	dt = Fn1373(m, bU)
	a = m.M
	if dt != 0 {
		v = dt
		goto ah
	}
	cT = 663
	cU = d
	cV = e
	cW = j
	goto F
bD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
bz:
	ig = m.Env.PyObject_GetAttr(m, v, du)
	a = m.M
	w = ig
	goto bA
bB:
	dw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dw {
		goto aj
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dx
	if dx != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aj:
	ih = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ii = m.G43
	if ih == ii {
		goto bE
	}
	dC = -2147483648
	ai = w
	H = 0
	dD = bP
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	ij = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[140])))
	if I == 0 {
		dN = ai
		dO = H
		goto bG
	}
	dE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dE {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dE + 1
bH:
	dF = m.Env.PyObject_Vectorcall(m, ai, dD, dC, I)
	a = m.M
	if H == 0 {
		goto J
	}
	dG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dG {
		goto J
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dH
	if dH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
J:
	dI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dI {
		goto ak
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dJ
	if dJ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ak:
	dK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dK {
		goto al
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dL
	if dL != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
al:
	if dF != 0 {
		aR = dF
		aS = b
		bx = g
		aT = d
		aU = e
		aV = j
		goto bw
	}
	dM = 0
	dN = dM
	dO = dM
bG:
	q = 0
	cE = q
	cF = q
	cG = q
	cH = dN
	aQ = dO
	cI = q
	cJ = d
	cK = e
	cL = j
	cM = 663
	cN = q
	cO = q
	cP = q
	cQ = q
	cR = q
	cS = q
	goto bt
bE:
	bV = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dy {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = dy + 1
bI:
	dz = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < dz {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = dz + 1
bJ:
	dA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dA {
		goto am
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dB
	if dB != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
am:
	dC = 1
	ai = bV
	H = bW
	dD = b + 80
	goto bF
bi:
	*(*int32)(unsafe.Add(a, uint32(c))) = aH + 2
	bY = c + 4
	im = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(im)+84))
	if 1073741821 < aH {
		a5 = bZ
		E = bY
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if bX != 0 {
		a5 = bZ
		E = bY
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	a5 = bZ
	E = bY
	goto p
X:
	goto bx
c:
	gv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gv {
		j = c
		u = a4
		d = T
		e = U
		goto n
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gw
	if gw != 0 {
		j = c
		u = a4
		d = T
		e = U
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = c
	u = a4
	d = T
	e = U
	goto n
an:
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
	T = gt
	U = gu
	goto c
ao:
	gq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gq {
		T = d
		U = e
		goto c
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gr
	if gr != 0 {
		T = d
		U = e
		goto c
	}
	gs = z
	gt = d
	gu = e
	goto an
bj:
	if r == 0 {
		goto bK
	}
	ei = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ei {
		A = r
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ei + 1
	A = r
ap:
	iE = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[141])))
	iF = *(*int32)(unsafe.Add(a, uint32(A)+4))
	em = *(*int32)(unsafe.Add(a, uint32(iF)+72))
	if em == 0 {
		goto bL
	}
	iG = m.T0[em].(func(*base.Module, int32, int32) int32)(m, A, el)
	a = m.M
	i = iG
bM:
	if i == 0 {
		gx = A
		gy = 653
		goto X
	}
	en = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < en {
		goto aq
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eo
	if eo != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aq:
	iI = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[142])))
	iJ = *(*int32)(unsafe.Add(a, uint32(E)))
	eq = *(*int32)(unsafe.Add(a, uint32(iJ)+72))
	if eq == 0 {
		goto bN
	}
	iK = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, c, ep)
	a = m.M
	k = iK
bO:
	aI = 0
	if k != 0 {
		goto bP
	}
	cn = c
	co = i
	cp = c
	cq = aI
	cr = f
	cs = d
	ct = e
	cu = 654
	goto H
bk:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto bQ
	}
	ip = m.G11
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_GivenExceptionMatches(m, dT, iq)
	a = m.M
	if ir == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	dU = Fn1373(m, a6)
	a = m.M
	if dU == 0 {
		goto af
	}
	x = dU
	goto W
bl:
	iv = m.Env.PyObject_GetAttr(m, x, dV)
	a = m.M
	y = iv
	goto bm
bn:
	b1 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < dZ {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = dZ + 1
bR:
	d0 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < d0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = d0 + 1
bS:
	d1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d1 {
		goto ar
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d2
	if d2 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ar:
	aj = b1
	d3 = 1
	J = b2
	d4 = b + 80
	goto bo
br:
	eg = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if eg <= a7 {
		goto as
	}
	if a7 <= eg>>1 {
		goto as
	}
	eh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eh {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = eh + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a7 + 1
	iz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(iz+a7<<2))) = z
	goto ao
as:
	iA = m.Env.PyList_Append(m, g, z)
	a = m.M
	if iA != -1 {
		goto ao
	}
	cn = c
	co = 0
	cp = c
	cq = z
	cr = f
	cs = d
	ct = e
	cu = b0
	goto H
at:
	gA = 653
	goto ae
bK:
	ej = m.Env.PyErr_Occurred(m)
	a = m.M
	if ej == 0 {
		goto bU
	}
	iB = m.G11
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = m.Env.PyErr_GivenExceptionMatches(m, ej, iC)
	a = m.M
	if iD == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	ek = Fn1373(m, a6)
	a = m.M
	if ek == 0 {
		goto at
	}
	A = ek
	goto ap
bL:
	iH = m.Env.PyObject_GetAttr(m, A, el)
	a = m.M
	i = iH
	goto bM
bN:
	iL = m.Env.PyObject_GetAttr(m, c, ep)
	a = m.M
	k = iL
	goto bO
bP:
	er = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	es = *(*int32)(unsafe.Add(a, uint32(er)+52))
	et = *(*int32)(unsafe.Add(a, uint32(er)+56))
	if et == 0 {
		goto au
	}
	eu = *(*int32)(unsafe.Add(a, uint32(et)+4))
	if eu == 0 {
		goto au
	}
	iM = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, a1, d)
	a = m.M
	l = iM
av:
	if l != 0 {
		goto bV
	}
	cv = k
	cw = c
	cx = i
	cy = c
	cz = aI
	cA = f
	cB = d
	cC = e
	cD = 655
	goto G
au:
	if es == 0 {
		goto bW
	}
	iN = *(*int32)(unsafe.Add(a, uint32(es)+12))
	if iN != 0 {
		iO = Fn1523(m, a1, d)
		a = m.M
		l = iO
		goto av
	}
bW:
	iP = Fn1524(m, a1, d)
	a = m.M
	l = iP
	goto av
bV:
	iQ = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[143])))
	iR = *(*int32)(unsafe.Add(a, uint32(E)))
	ew = *(*int32)(unsafe.Add(a, uint32(iR)+72))
	if ew == 0 {
		goto bX
	}
	iS = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, c, ev)
	a = m.M
	n = iS
bY:
	ex = 656
	if n == 0 {
		goto K
	}
	iU = m.G31
	if n == iU {
		goto aw
	}
	iV = m.G30
	if n == iV {
		goto aw
	}
	iW = m.G5
	if n != iW {
		goto bZ
	}
aw:
	iX = m.G31
	eA = base.B2i32(n == iX)
b0:
	eB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eB {
		goto ax
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eC
	if eC != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ax:
	if eA == 0 {
		goto b1
	}
	iY = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[143])))
	iZ = *(*int32)(unsafe.Add(a, uint32(E)))
	eE = *(*int32)(unsafe.Add(a, uint32(iZ)+72))
	if eE == 0 {
		goto b2
	}
	i0 = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, c, eD)
	a = m.M
	h = i0
b3:
	if h == 0 {
		goto K
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(i2)+87)))
	if i3&16 == 0 {
		goto b4
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if b3 == 1 {
		goto b5
	}
	b4 = 0
	if b3 < b4 {
		cf = b4
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = b3
	i4 = m.G1
	i5 = m.G25
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = m.Env.PyErr_Format(m, i6, i4+84279, b)
	a = m.M
	cf = b4
ay:
	gm = 0
	gn = h
	gp = cf
b6:
	aP = 0
	ap = k
	aq = gm
	ar = c
	as = gn
	at = i
	au = c
	av = gp
	F = f
	aw = d
	ax = e
	ay = ex
	az = aP
	aA = aP
	aB = aP
	aC = aP
	aD = aP
	aE = l
	goto b
bX:
	iT = m.Env.PyObject_GetAttr(m, c, ev)
	a = m.M
	n = iT
	goto bY
K:
	S = 0
	ap = k
	aq = S
	ar = c
	as = S
	at = i
	au = c
	av = aI
	F = f
	aw = d
	ax = e
	ay = ex
	az = S
	aA = S
	aB = S
	aC = S
	aD = S
	aE = l
	goto b
bZ:
	ey = 0
	ez = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if ey <= ez {
		eA = ez
		goto b0
	}
	gm = ey
	gn = n
	gp = 0
	goto b6
L:
	jl = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[144])))
	jm = *(*int32)(unsafe.Add(a, uint32(E)))
	eN = *(*int32)(unsafe.Add(a, uint32(jm)+72))
	if eN == 0 {
		goto b7
	}
	jn = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, c, eM)
	a = m.M
	o = jn
b8:
	eO = 658
	if o == 0 {
		f6 = eO
		goto az
	}
	jp = m.G31
	if o == jp {
		goto aA
	}
	jq = m.G30
	if o == jq {
		goto aA
	}
	jr = m.G5
	if o != jr {
		goto b9
	}
aA:
	js = m.G31
	eR = base.B2i32(o == js)
ca:
	eS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eS {
		goto aB
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eT
	if eT != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aB:
	if eR == 0 {
		goto cb
	}
	eU = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[121])))
	b7 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[136])))
	ju = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, jt, b7, ju)
	a = m.M
	if aM == 0 {
		goto cc
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eV {
		C = aM
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = eV + 1
	C = aM
aC:
	jy = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[137])))
	jz = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(jz)+72))
	if eZ == 0 {
		goto cd
	}
	jA = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, C, eY)
	a = m.M
	s = jA
ce:
	b8 = 657
	if s != 0 {
		goto cf
	}
	e0 = 0
	gb = e0
	gc = b8
	gd = e0
	ge = C
cg:
	gf = gb
	gg = aI
	gh = gc
	gi = gd
	gj = ge
	gk = 0
ch:
	gl = 0
	ap = k
	aq = gf
	ar = c
	as = gl
	at = i
	au = c
	av = gg
	F = f
	aw = d
	ax = e
	ay = gh
	az = gi
	aA = gj
	aB = gk
	aC = gl
	aD = B
	aE = l
	goto b
b1:
	ji = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[145])))
	eL = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < eL {
		B = b6
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = eL + 1
	jj = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[145])))
	B = jk
	goto L
b2:
	i1 = m.Env.PyObject_GetAttr(m, c, eD)
	a = m.M
	h = i1
	goto b3
d:
	eI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eI {
		goto aD
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eJ
	if eJ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aD:
	eK = m.Env.PyLong_FromLong(m, aK)
	a = m.M
	if eK == 0 {
		goto K
	}
	B = eK
	goto L
ci:
	jg = *(*int32)(unsafe.Add(a, uint32(h)+28))
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(jg))))
	aK = jh
	goto d
M:
	if a8 == -1 {
		cf = aI
		goto ay
	}
	aK = a8
	goto d
b4:
	jf = Fn1577(m, h)
	a = m.M
	a8 = jf
	goto M
b5:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b5 = aJ & 32
	switch int32(uint32(aJ)>>2)&7 + -1 {
	case 0:
		goto cj
	case 1:
		goto ck
	default:
	}
	if b5 == 0 {
		goto cl
	}
	if aJ&64 != 0 {
		goto cm
	}
	eH = 28
cn:
	jc = *(*int32)(unsafe.Add(a, uint32(h+eH)))
	a8 = jc
	goto M
ck:
	if b5 == 0 {
		goto co
	}
	if aJ&64 != 0 {
		goto cp
	}
	eG = 28
cq:
	i9 = int32(*(*uint16)(unsafe.Add(a, uint32(h+eG))))
	aK = i9
	goto d
cj:
	if b5 == 0 {
		goto ci
	}
	if aJ&64 != 0 {
		goto cr
	}
	eF = 28
cs:
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(h+eF))))
	aK = i8
	goto d
cr:
	eF = 20
	goto cs
co:
	ja = *(*int32)(unsafe.Add(a, uint32(h)+28))
	jb = int32(*(*uint16)(unsafe.Add(a, uint32(ja))))
	aK = jb
	goto d
cp:
	eG = 20
	goto cq
cl:
	jd = *(*int32)(unsafe.Add(a, uint32(h)+28))
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	a8 = je
	goto M
cm:
	eH = 20
	goto cn
b7:
	jo = m.Env.PyObject_GetAttr(m, c, eM)
	a = m.M
	o = jo
	goto b8
aE:
	gb = f8
	gc = f9
	gd = ga
	ge = 0
	goto cg
az:
	f7 = 0
	f8 = f7
	f9 = f6
	ga = f7
	goto aE
b9:
	eP = 0
	eQ = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if eP <= eQ {
		eR = eQ
		goto ca
	}
	aL = 0
	ap = k
	aq = eP
	ar = c
	as = aL
	at = i
	au = c
	av = aL
	F = f
	aw = d
	ax = e
	ay = eO
	az = aL
	aA = aL
	aB = aL
	aC = o
	aD = B
	aE = l
	goto b
aF:
	f6 = 657
	goto az
N:
	jJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jK = m.G43
	if jJ == jK {
		goto ct
	}
	Q = 0
	al = i
	fw = b + 80 | 4
	fx = -2147483648
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	jL = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[146])))
	if R == 0 {
		fN = k
		fO = Q
		fP = P
		fQ = al
		fR = B
		fS = l
		goto cv
	}
	fy = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fy {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = fy + 1
cw:
	D = m.Env.PyObject_Vectorcall(m, al, fw, fx, R)
	a = m.M
	if Q == 0 {
		goto O
	}
	fz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fz {
		goto O
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fA
	if fA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
O:
	fB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fB {
		goto aG
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fC
	if fC != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aG:
	fD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fD {
		goto aH
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fE
	if fE != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aH:
	fF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fF {
		goto aI
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fG
	if fG != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aI:
	fH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fH {
		goto aJ
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fI
	if fI != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aJ:
	fJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fJ {
		goto aK
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fK
	if fK != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aK:
	fL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fL {
		goto aL
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fM
	if fM != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aL:
	if D != 0 {
		goto cx
	}
	am = 0
	fN = am
	fO = am
	fP = am
	fQ = am
	fR = am
	fS = am
cv:
	aN = 0
	ap = fN
	aq = fO
	ar = c
	as = fP
	at = fQ
	au = c
	av = aN
	F = f
	aw = d
	ax = e
	ay = 653
	az = aN
	aA = aN
	aB = aN
	aC = aN
	aD = fR
	aE = fS
	goto b
cb:
	fp = m.G5
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < fq {
		P = fp
		goto N
	}
	fr = m.G5
	*(*int32)(unsafe.Add(a, uint32(fr))) = fq + 1
	P = fr
	goto N
cc:
	eW = m.Env.PyErr_Occurred(m)
	a = m.M
	if eW == 0 {
		goto cy
	}
	jv = m.G11
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = m.Env.PyErr_GivenExceptionMatches(m, eW, jw)
	a = m.M
	if jx == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cy:
	eX = Fn1373(m, b7)
	a = m.M
	if eX == 0 {
		goto aF
	}
	C = eX
	goto aC
cd:
	jB = m.Env.PyObject_GetAttr(m, C, eY)
	a = m.M
	s = jB
	goto ce
cf:
	e1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e1 {
		goto aM
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = e2
	if e2 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aM:
	jC = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[144])))
	jD = *(*int32)(unsafe.Add(a, uint32(E)))
	e4 = *(*int32)(unsafe.Add(a, uint32(jD)+72))
	if e4 == 0 {
		goto cz
	}
	jE = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, c, e3)
	a = m.M
	L = jE
cA:
	if L != 0 {
		goto cB
	}
	f8 = 0
	f9 = b8
	ga = s
	goto aE
cz:
	jF = m.Env.PyObject_GetAttr(m, c, e3)
	a = m.M
	L = jF
	goto cA
cB:
	jG = *(*int32)(unsafe.Add(a, uint32(s)+4))
	jH = m.G43
	if jG == jH {
		goto cC
	}
	e9 = -2147483648
	fa = bP
	ak = s
	N = 0
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	jI = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[138])))
	if O == 0 {
		fl = ak
		fm = L
		fn = N
		goto cE
	}
	fb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fb {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = fb + 1
cF:
	fc = m.Env.PyObject_Vectorcall(m, ak, fa, e9, O)
	a = m.M
	if N == 0 {
		goto P
	}
	fd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fd {
		goto P
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fe
	if fe != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
P:
	ff = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ff {
		goto aN
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fg
	if fg != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aN:
	fh = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fh {
		goto aO
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fi
	if fi != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aO:
	fj = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fj {
		goto aP
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fk
	if fk != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aP:
	if fc != 0 {
		P = fc
		goto N
	}
	cb = 0
	fl = cb
	fm = cb
	fn = cb
cE:
	fo = 0
	gf = fo
	gg = fo
	gh = b8
	gi = fl
	gj = fm
	gk = fn
	goto ch
cC:
	b9 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(s)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < e5 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = e5 + 1
cG:
	e6 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < e6 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = e6 + 1
cH:
	e7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e7 {
		goto aQ
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e8
	if e8 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aQ:
	e9 = 1
	fa = b + 80
	ak = b9
	N = ca
	goto cD
ct:
	cc = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < fs {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = fs + 1
cI:
	ft = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ft {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = ft + 1
cJ:
	fu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fu {
		goto aR
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fv
	if fv != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aR:
	Q = cd
	al = cc
	fw = b + 80
	fx = 1
	goto cu
cx:
	if e == 0 {
		goto Q
	}
	fT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fT {
		goto Q
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fU
	if fU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	fV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fV <= a9 {
		goto aS
	}
	if a9 <= fV>>1 {
		goto aS
	}
	fW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fW {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = fW + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a9 + 1
	jM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(jM+a9<<2))) = D
cL:
	fX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jO = m.G36
	jP = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[147])))
	if fX != jO {
		goto cM
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ce&1 == 0 {
		goto cN
	}
	fY = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fY {
		aO = an
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = fY + 1
	aO = an
aT:
	f4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if f4 <= 1073741823 {
		goto cO
	}
	T = aO
	U = D
	goto c
aU:
	cg = c
	ch = c
	ci = 0
	cj = f
	ck = d
	cl = D
	cm = f3
	goto I
aS:
	jN = m.Env.PyList_Append(m, g, D)
	a = m.M
	if jN != -1 {
		goto cL
	}
	f3 = 661
	goto aU
e:
	if ao != 0 {
		aO = ao
		goto aT
	}
	f3 = 662
	goto aU
cP:
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if fZ != 0 {
		goto cQ
	}
	f2 = f1
cR:
	jY = m.Env.PyLong_FromLong(m, f2+1)
	a = m.M
	ao = jY
	goto e
cM:
	jV = m.G35
	if fX != jV {
		goto cS
	}
	j5 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	jW = m.Env.PyFloat_FromDouble(m, base.F64_add(j5, float64(1)))
	a = m.M
	ao = jW
	goto e
cN:
	fZ = ce & 2
	f0 = int32(uint32(ce) >> 3)
	if f0 == 1 {
		goto cP
	}
	if f0 != 2 {
		goto cT
	}
	j3 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	j4 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	hF = j3<<30 | j4
	if fZ != 0 {
		goto cU
	}
	hG = hF
cV:
	jQ = m.Env.PyLong_FromLongLong(m, hG+1)
	a = m.M
	ao = jQ
	goto e
cT:
	jR = m.G36
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+48))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = m.T0[jT].(func(*base.Module, int32, int32) int32)(m, d, an)
	a = m.M
	ao = jU
	goto e
cU:
	hG = 0 - hF
	goto cV
cS:
	jX = m.Env.PyNumber_InPlaceAdd(m, d, an)
	a = m.M
	ao = jX
	goto e
cQ:
	f2 = 0 - f1
	goto cR
cO:
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f5
	if f5 != 0 {
		T = aO
		U = D
		goto c
	}
	gs = d
	gt = aO
	gu = D
	goto an
}
func Fn11023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gh, b, be, gi, aD, ca, bf, cb, bg, cc, bh, cd, bi, ce, gj, gk int32
	var bj, cf, bk, cg, bl, ch, bm, ci, aE, gl, gm, gn, gp, gq, cj, ck int32
	var bn, cl, bo, gr, cm, cn, bp, P, Q, gs, gt, gu, gv, co, cp, cq int32
	var e, d, c, i, cr, cs, bq, gw, gx, h, ct, cu, gy, cv, r, gz int32
	var br, u, gA, cw, af, cx, aF, cy, gB, R, S, E, cz, gC, gD, T int32
	var cA, cB, gE, cC, cD, cE, gF, gG, gH, cF, ag, cG, cH, gI, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, bs, cQ, cR, aG, cS, gJ, f, gK, F, gL int32
	var n, gM, gN, gO, ah, bt, bu, cT, cU, bv, bw, cV, bx, gP, by, cW int32
	var gQ, cX, bz, cY, bA, bB, cZ, c0, bC, c1, gR, j, aH, gS, gT, c2 int32
	var c3, c4, gU, gV, bD, aI, c5, c6, gW, c7, c8, c9, gX, da, gY, db int32
	var gZ, g0, U, g1, g2, g3, G, dc, dd, de, df, g4, aJ, dg, dh, di int32
	var g5, bE, g6, ai, dj, dk, g7, g8, g9, ha, hb, dl, dm, hc, g, hd int32
	var H, he, o, hf, hg, hh, aj, bF, bG, dn, do, bH, bI, dp, bJ, hi int32
	var bK, dq, hj, dr, bL, ds, bM, bN, dt, du, bO, dv, hk, k, aK, hl int32
	var hm, dw, dx, dy, V, aL, aM, hn, ho, aN, dz, dA, dB, dC, dD, dE int32
	var aO, hp, hq, dF, hr, dG, bP, bQ, bR, I, v, hs, dH, ht, hu, hv int32
	var hw, hx, bS, hy, dI, bT, dJ, hz, dK, bU, dL, hA, hB, bV, hC, l int32
	var dM, dN, hD, hE, aP, dO, dP, dQ, dR, dS, dT, hF, dU, dV, dW, hG int32
	var dX, aQ, dY, dZ, hH, hI, hJ, hK, hL, hM, W, hN, ak, al, am, bW int32
	var bX, bY, bZ, d0, d1, d2, d3, d4, d5, aR, d6, d7, d8, d9, ea, eb int32
	var ec, ed, s, hO, ee, hP, ef, hQ, hR, p, hS, b0, eg, eh, ei, hT int32
	var ej, hU, ek, hV, hW, J, hX, el, hY, hZ, b1, b2, em, en, eo, ep int32
	var eq, er, K, X, h0, L, es, an, et, eu, ev, ew, ex, ey, ez, eA int32
	var b3, eB, eC, eD, h1, h2, h3, aS, eE, eF, eG, eH, h4, b4, eI, eJ int32
	var h5, eK, h6, h7, h8, h9, ia, ao, eL, ap, aq, eM, aT, eN, eO, eP int32
	var eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, w, x, y, z, A, B int32
	var C, D, e0, aU, ib, aV, aW, e1, e2, e3, e4, e5, e6, ar, N, aX int32
	var e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, aY, fk, fl int32
	var fm, aZ, fn, fo, fp, t, ic, fq, id, fr, fs, ft, b5, fu, as, fv int32
	var b6, fw, Y, b7, Z, ie, fx, ig, fy, fz, fA, a0, fB, fC, fD, fE int32
	var fF, fG, aa, a1, a2, ih, ii, a3, fH, fI, fJ, fK, fL, fM, O, ij int32
	var a4, fN, ik, fO, il, im, at, au, av, aw, ax, ay, in, ab, io, fP int32
	var ip, fQ, fR, b8, fS, b9, ac, az, q, ad, ae, fT, fU, fV, fW, fX int32
	var fY, a5, fZ, f0, a6, f1, f2, a7, f3, f4, a8, f5, f6, aA, a9, iq int32
	var ir, is, ba, f7, f8, bb, f9, ga, bc, gb, gc, bd, gd, ge, gf, aB int32
	var aC int32
	var gg, it, iu int64
	_, _, _, _ = gn, ho, ii, is
	gh = m.G0
	b = gh - 160
	m.G0 = b
	gg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gg
	be = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gi
	it = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iu
	if l3 == 0 {
		goto ab
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD < 0 {
		goto e
	}
	if aD == 0 {
		goto ab
	}
	ca = l1 + l2<<2
	switch l2 {
	case 0:
		goto aS
	case 1:
		goto ac
	case 2:
		goto ad
	case 3:
		goto ae
	case 4:
		goto aT
	default:
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE + 18632
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE + 30434
	gl = m.G10
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = m.Env.PyErr_Format(m, gm, aE+123345, b)
	a = m.M
f:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bb == 0 {
		goto m
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < f9 {
		goto m
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = ga
	if ga != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
m:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bc == 0 {
		goto n
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gb {
		goto n
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gc
	if gc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
n:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bd == 0 {
		goto o
	}
	gd = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gd {
		goto o
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ge
	if ge != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
o:
	gf = m.G1
	Fn10781(m, gf+18586, 651, gf+933)
	a = m.M
	aB = b
	aC = 0
g:
	m.G0 = aB + 160
	return aC
e:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ba == 0 {
		goto f
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < f7 {
		goto f
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = f8
	if f8 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	a9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a9 + 18632
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a9 + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a9 + 30434
	iq = m.G10
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = m.Env.PyErr_Format(m, ir, a9+123345, b+32)
	a = m.M
	goto e
aV:
	aA = Q + 2
	goto c
aW:
	aA = Q + 3
	goto c
h:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cr {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cr + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cs {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cs + 1
aY:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bq
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	h = m.Env.PyObject_VectorcallMethod(m, gx, b+80, int32(-2147483647), bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ct {
		goto af
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cu
	if cu != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	gy = m.G1
	if h != 0 {
		goto aZ
	}
	at = bq
	au = c
	av = b
	aw = h
	ax = 652
	ay = gy + 933
i:
	in = m.G1
	Fn10781(m, in+18586, ax, ay)
	a = m.M
	ac = at
	az = au
	q = av
	ad = 0
	ae = aw
ag:
	if ae == 0 {
		goto p
	}
	fT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fT {
		goto p
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fU
	if fU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
p:
	if ac == 0 {
		goto q
	}
	fV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fV {
		goto q
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fW
	if fW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
q:
	fX = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fX {
		goto ah
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fY
	if fY != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ah:
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+64))
	if a5 == 0 {
		goto r
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fZ {
		goto r
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = f0
	if f0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
r:
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+68))
	if a6 == 0 {
		goto s
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < f1 {
		goto s
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = f2
	if f2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
s:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+72))
	if a7 == 0 {
		goto t
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < f3 {
		goto t
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = f4
	if f4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
t:
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+76))
	if a8 == 0 {
		aB = q
		aC = ad
		goto g
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < f5 {
		aB = q
		aC = ad
		goto g
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = f6
	if f6 != 0 {
		aB = q
		aC = ad
		goto g
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	aB = q
	aC = ad
	goto g
ai:
	cj = 0
	ck = (cj - l2) & 3
	if ck == cj {
		bp = l2
		goto a0
	}
	bn = b + 64 + l2<<2
	cl = ck
	bo = l2
a1:
	gr = *(*int32)(unsafe.Add(a, uint32(bn)))
	if gr == 0 {
		aA = bo
		goto c
	}
	cm = bo + 1
	cn = cl + -1
	if cn != 0 {
		bn = bn + 4
		cl = cn
		bo = cm
		goto a1
	}
	bp = cm
a0:
	if uint32(l2+-1) < 3 {
		goto h
	}
	P = b + 64 + bp<<2
	Q = bp
a2:
	gs = *(*int32)(unsafe.Add(a, uint32(P)))
	if gs == 0 {
		aA = Q
		goto c
	}
	gt = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if gt != 0 {
		goto a3
	}
	aA = Q + 1
	goto c
aS:
	gp = m.G1
	gq = Fn10947(m, l3, ca, b+80, b+64, l2, aD, gp+18632)
	a = m.M
	if gq < 0 {
		goto e
	}
	goto ai
ab:
	if l2 != 4 {
		goto aU
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	cf = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cf {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cf + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cg {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cg + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ch {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ch + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ci {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = ci + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bm
	goto h
ac:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ce {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = ce + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bi
	gj = m.G1
	gk = Fn10947(m, l3, ca, b+80, b+64, l2, aD, gj+18632)
	a = m.M
	if gk < 0 {
		goto e
	}
	if 3 < uint32(l2) {
		goto h
	}
	goto ai
ad:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cd {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cd + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	goto ac
ae:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cc {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cc + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bg
	goto ad
aT:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cb {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cb + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bf
	goto ae
a3:
	gu = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if gu == 0 {
		goto aV
	}
	gv = *(*int32)(unsafe.Add(a, uint32(P+12)))
	if gv == 0 {
		goto aW
	}
	co = 4
	cp = Q + co
	if cp != co {
		P = P + 16
		Q = cp
		goto a2
	}
	goto h
d:
	io = m.G5
	fP = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < fP {
		goto bc
	}
	ip = m.G5
	*(*int32)(unsafe.Add(a, uint32(ip))) = fP + 1
bc:
	fQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fQ {
		goto aj
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fR
	if fR != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	b8 = m.G5
	fS = *(*int32)(unsafe.Add(a, uint32(b8)))
	if fS <= 1073741823 {
		goto bd
	}
	ac = ab
	az = b8
	q = b
	ad = b8
	ae = h
	goto ag
aZ:
	if h != 0 {
		goto be
	}
	cv = 652
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gz = *(*int32)(unsafe.Add(a, uint32(r)+92))
	br = gz
bg:
	u = *(*int32)(unsafe.Add(a, uint32(br)))
	if u == 0 {
		goto bh
	}
	gA = m.G5
	if u != gA {
		goto bi
	}
bh:
	cw = *(*int32)(unsafe.Add(a, uint32(br)+4))
	if cw != 0 {
		br = cw
		goto bg
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = af
	R = af
	S = af
	E = af
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cz {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cz + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cq
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	T = m.Env.PyObject_VectorcallMethod(m, gD, b+80, int32(-2147483646), int32(0))
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cA {
		goto ak
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cB
	if cB != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	gE = m.G1
	if T == 0 {
		goto bl
	}
	cC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cC {
		goto al
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cD
	if cD != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cE {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cE + 1
bm:
	gF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gF
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	cF = 0
	ag = m.Env.PyObject_VectorcallMethod(m, gH, b+80, int32(-2147483646), cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ag
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cG {
		goto am
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cH
	if cH != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	gI = m.G1
	if ag != 0 {
		goto bn
	}
	ak = cF
	al = 670
	am = gI + 933
j:
	bW = ak
	bX = al
	bY = am
	bZ = 0
an:
	d0 = bW
	d1 = bX
	d2 = bY
	d3 = bZ
	d4 = 0
bo:
	d5 = 0
	d6 = d5
	d7 = d0
	d8 = d1
	d9 = d2
	ea = d3
	eb = d4
	ec = d5
bp:
	w = 0
	x = d6
	y = d7
	z = d8
	A = d9
	B = ea
	C = eb
	D = ec
k:
	e0 = *(*int32)(unsafe.Add(a, uint32(r)+92))
	aU = *(*int32)(unsafe.Add(a, uint32(e0)))
	ib = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(e0))) = ib
	aV = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aU == 0 {
		goto u
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < e1 {
		goto u
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = e2
	if e2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
u:
	if aW == 0 {
		goto v
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < e3 {
		goto v
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = e4
	if e4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
v:
	if aV == 0 {
		goto w
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e5 {
		goto w
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = e6
	if e6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
w:
	ar = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = N
	aX = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aX == N {
		goto x
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e7 {
		goto x
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e8
	if e8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
x:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e9
	if y == e9 {
		goto y
	}
	fa = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fa {
		goto y
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fb
	if fb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	if B == 0 {
		goto z
	}
	fc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fc {
		goto z
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fd
	if fd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	if C == 0 {
		goto A
	}
	fe = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fe {
		goto A
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ff
	if ff != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	if x == 0 {
		goto B
	}
	fg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fg {
		goto B
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fh
	if fh != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	if D == 0 {
		goto C
	}
	fi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fi {
		goto C
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fj
	if fj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aY == 0 {
		goto D
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fk {
		goto D
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fl
	if fl != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
D:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fm
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aZ == fm {
		goto E
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fn {
		goto E
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fo
	if fo != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
E:
	fp = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	t = *(*int32)(unsafe.Add(a, uint32(fp)))
	ic = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(fp))) = ic
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fq
	if t == fq {
		goto bq
	}
	id = m.G5
	if t != id {
		goto br
	}
bq:
	fr = 0
	if t == fr {
		goto F
	}
	fs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fs {
		goto F
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ft
	if ft != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	fw = 0
	Y = fw
	b7 = fr
	Z = fw
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Y
	Fn10782(m, ar, b+140, b+144, b+148)
	a = m.M
	ie = m.G5
	fx = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < fx {
		goto bt
	}
	ig = m.G5
	*(*int32)(unsafe.Add(a, uint32(ig))) = fx + 1
bt:
	fy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fy {
		goto ao
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fz
	if fz != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	fA = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	a0 = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = b7
	if a0 == 0 {
		goto G
	}
	fB = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fB {
		goto G
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fC
	if fC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
G:
	if Z == 0 {
		goto H
	}
	fD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fD {
		goto H
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fE
	if fE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
H:
	if Y == 0 {
		goto I
	}
	fF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fF {
		goto I
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fG
	if fG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
I:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+148))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if a2 == 0 {
		goto ap
	}
	ih = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	if ih == aa {
		goto ap
	}
	ii = m.Env.PyException_SetTraceback(m, a2, aa)
	a = m.M
ap:
	a3 = *(*int32)(unsafe.Add(a, uint32(ar)+88))
	*(*int32)(unsafe.Add(a, uint32(ar)+88)) = a2
	if a3 == 0 {
		goto J
	}
	fH = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fH {
		goto J
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fI
	if fI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
J:
	if a1 == 0 {
		goto K
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fJ {
		goto K
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fK
	if fK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
K:
	if aa == 0 {
		goto L
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fL {
		goto L
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fM
	if fM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
L:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O
	ij = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a4 == O {
		at = w
		au = ij
		av = b
		aw = h
		ax = z
		ay = A
		goto i
	}
	fN = *(*int32)(unsafe.Add(a, uint32(a4)))
	ik = m.G5
	if 1073741823 < fN {
		at = w
		au = ik
		av = b
		aw = h
		ax = z
		ay = A
		goto i
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fO
	il = m.G5
	if fO != 0 {
		at = w
		au = il
		av = b
		aw = h
		ax = z
		ay = A
		goto i
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	im = m.G5
	at = w
	au = im
	av = b
	aw = h
	ax = z
	ay = A
	goto i
be:
	cv = 0
	goto bf
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = u
	cx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cx {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cx + 1
bu:
	aF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aF
	cy = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cy {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cy + 1
bv:
	gB = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	R = u
	S = aF
	E = gB
	goto bj
aq:
	eZ = 0
	w = G
	x = eZ
	y = eU
	z = eV
	A = eW
	B = eX
	C = eY
	D = eZ
	goto k
ar:
	eM = *(*int32)(unsafe.Add(a, uint32(r)+92))
	aT = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eL
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eN
	if aT == eN {
		goto M
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eO {
		goto M
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eP
	if eP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
M:
	if ap == 0 {
		goto N
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eQ {
		goto N
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eR
	if eR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
N:
	if aq == 0 {
		ab = ao
		goto d
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eS {
		ab = ao
		goto d
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eT
	if eT != 0 {
		ab = ao
		goto d
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	ab = ao
	goto d
O:
	hO = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[154])))
	hP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(hP)+72))
	if ef == 0 {
		goto bw
	}
	hQ = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, s, ee)
	a = m.M
	p = hQ
bx:
	hS = m.G1
	b0 = 664
	if p != 0 {
		goto by
	}
	eg = 0
	w = G
	x = s
	y = eg
	z = b0
	A = hS + 933
	B = c
	C = aJ
	D = eg
	goto k
as:
	eU = 0
	eV = 664
	eW = ed
	eX = c
	eY = aJ
	goto aq
at:
	aR = 0
	d6 = aR
	d7 = bP
	d8 = bQ
	d9 = bR
	ea = aR
	eb = aR
	ec = aR
	goto bp
bl:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aG
	cS = *(*int32)(unsafe.Add(a, uint32(r)+88))
	if cS == aG {
		f = aG
		goto bz
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	f = gJ
bz:
	gK = m.G80
	F = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = m.G79
	if f == F {
		goto P
	}
	n = *(*int32)(unsafe.Add(a, uint32(gL)))
	if f == n {
		goto P
	}
	gM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+84))
	if -1 < gN {
		goto au
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if gO&64 == 0 {
		goto au
	}
	if F == 0 {
		goto bA
	}
	ah = 1
	if f == F {
		j = ah
		goto a
	}
	if f == n {
		j = ah
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if bt != 0 {
		goto bB
	}
	bu = f
bC:
	if bu == 0 {
		goto bD
	}
	cT = *(*int32)(unsafe.Add(a, uint32(bu)+128))
	if cT != F {
		bu = cT
		goto bC
	}
	j = ah
a:
	aH = j
Q:
	c2 = aH
bE:
	if c2 == 0 {
		goto bF
	}
P:
	c3 = m.G1
	Fn10781(m, c3+18586, 654, c3+933)
	a = m.M
	Fn10782(m, r, b+156, b+152, b+136)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c4 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c4 + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bD = 0
	aI = m.Env.PyObject_VectorcallMethod(m, gV, b+80, int32(-2147483646), bD)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c5 {
		goto av
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c6
	if c6 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
av:
	gW = m.G1
	if aI != 0 {
		goto bH
	}
	bW = 0
	bX = 660
	bY = gW + 933
	bZ = bD
	goto an
bn:
	cI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cI {
		goto aw
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cJ
	if cJ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aw:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cK
	if S == cK {
		goto R
	}
	cL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cL {
		goto R
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cM
	if cM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
R:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cN
	if R == cN {
		goto S
	}
	cO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cO {
		goto S
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cP
	if cP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
S:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bs
	if E == bs {
		goto T
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cQ {
		goto T
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cR
	if cR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	ab = bs
	goto d
bF:
	dm = *(*int32)(unsafe.Add(a, uint32(r)+88))
	if dm != 0 {
		goto bI
	}
	g = 0
bJ:
	hd = m.G74
	H = *(*int32)(unsafe.Add(a, uint32(hd)))
	he = m.G75
	if g == H {
		goto U
	}
	o = *(*int32)(unsafe.Add(a, uint32(he)))
	if g == o {
		goto U
	}
	hf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+84))
	if -1 < hg {
		goto ax
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if hh&64 == 0 {
		goto ax
	}
	if H == 0 {
		goto bK
	}
	aj = 1
	if g == H {
		k = aj
		goto b
	}
	if g == o {
		k = aj
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if bF != 0 {
		goto bL
	}
	bG = g
bM:
	if bG == 0 {
		goto bN
	}
	dn = *(*int32)(unsafe.Add(a, uint32(bG)+128))
	if dn != H {
		bG = dn
		goto bM
	}
	k = aj
b:
	aK = k
V:
	dw = aK
bO:
	if dw == 0 {
		goto bP
	}
U:
	dx = m.G1
	Fn10781(m, dx+18586, 654, dx+933)
	a = m.M
	Fn10782(m, r, b+136, b+152, b+156)
	a = m.M
	dy = m.Env.PyThreadState_Get(m)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aM == 0 {
		goto ay
	}
	hn = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	if hn == V {
		goto ay
	}
	ho = m.Env.PyException_SetTraceback(m, aM, V)
	a = m.M
ay:
	aN = *(*int32)(unsafe.Add(a, uint32(dy)+88))
	*(*int32)(unsafe.Add(a, uint32(dy)+88)) = aM
	if aN == 0 {
		goto W
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dz {
		goto W
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dA
	if dA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
W:
	if aL == 0 {
		goto X
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dB {
		goto X
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dC
	if dC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
X:
	if V == 0 {
		goto Y
	}
	dD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dD {
		goto Y
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dE
	if dE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Y:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aO
	hp = m.G1
	ak = aO
	al = 666
	am = hp + 933
	goto j
au:
	gS = m.Env.PyErr_GivenExceptionMatches(m, f, F)
	a = m.M
	if gS != 0 {
		goto P
	}
	gT = m.Env.PyErr_GivenExceptionMatches(m, f, n)
	a = m.M
	c2 = gT
	goto bE
bA:
	cX = 1
	if f == n {
		j = cX
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if bz == 0 {
		goto bQ
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	if 1 <= cY {
		goto bR
	}
	aH = 0
	goto Q
bD:
	gP = m.G14
	if F == gP {
		j = ah
		goto a
	}
	by = f
bS:
	if by == 0 {
		goto bT
	}
	cW = *(*int32)(unsafe.Add(a, uint32(by)+128))
	if cW != n {
		by = cW
		goto bS
	}
	j = ah
	goto a
bB:
	cU = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if !(1 <= cU) {
		aH = 0
		goto Q
	}
	bv = bt + 16
	bw = cU + -1
bU:
	cV = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = base.B2i32(cV == F) | base.B2i32(cV == n)
	if bx != 0 {
		j = bx
		goto a
	}
	if bw != 0 {
		bv = bv + 4
		bw = bw + -1
		goto bU
	}
	j = bx
	goto a
bT:
	gQ = m.G14
	aH = base.B2i32(n == gQ)
	goto Q
bQ:
	bC = f
bV:
	if bC == 0 {
		goto bW
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bC)+128))
	if c1 != n {
		bC = c1
		goto bV
	}
	j = cX
	goto a
bR:
	bA = bz + 16
	bB = cY + -1
bX:
	cZ = *(*int32)(unsafe.Add(a, uint32(bA)))
	c0 = base.B2i32(cZ == n)
	if cZ == n {
		j = c0
		goto a
	}
	if bB != 0 {
		bA = bA + 4
		bB = bB + -1
		goto bX
	}
	j = c0
	goto a
bW:
	gR = m.G14
	j = base.B2i32(n == gR)
	goto a
bH:
	c7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < c7 {
		goto az
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = c8
	if c8 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
az:
	c9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c9 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c9 + 1
bY:
	gX = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[156])))
	gY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	db = *(*int32)(unsafe.Add(a, uint32(gY)+72))
	if db == 0 {
		goto bZ
	}
	gZ = m.T0[db].(func(*base.Module, int32, int32) int32)(m, d, da)
	a = m.M
	U = gZ
b0:
	g1 = m.G1
	if U != 0 {
		goto b1
	}
	bW = d
	bX = 662
	bY = g1 + 933
	bZ = bD
	goto an
bZ:
	g0 = m.Env.PyObject_GetAttr(m, d, da)
	a = m.M
	U = g0
	goto b0
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	G = m.Env.PyObject_VectorcallMethod(m, g3, b+80, int32(-2147483642), int32(0))
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dc {
		goto aA
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dd
	if dd != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aA:
	de = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < de {
		goto aB
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = df
	if df != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aB:
	g4 = m.G1
	aJ = 0
	if G == 0 {
		dg = 0
		d0 = dg
		d1 = 661
		d2 = g4 + 933
		d3 = dg
		d4 = aJ
		goto bo
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dh {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dh + 1
b2:
	di = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[158])))
	bE = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[159])))
	g6 = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, g5, bE, g6)
	a = m.M
	if ai == 0 {
		goto b3
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dj {
		s = ai
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dj + 1
	s = ai
	goto O
b3:
	dk = m.Env.PyErr_Occurred(m)
	a = m.M
	if dk == 0 {
		goto aC
	}
	g7 = m.G1
	g8 = m.G11
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = m.Env.PyErr_GivenExceptionMatches(m, dk, g9)
	a = m.M
	if ha != 0 {
		goto b4
	}
	ed = g7 + 933
	goto as
aC:
	hb = m.G1
	dl = Fn10802(m, bE)
	a = m.M
	if dl != 0 {
		s = dl
		goto O
	}
	ed = hb + 933
	goto as
b4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aC
bI:
	hc = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	g = hc
	goto bJ
bP:
	hq = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(r)+88))
	hr = m.G70
	dG = 654
	bP = 0
	if dF != 0 {
		goto b5
	}
	ak = bP
	al = dG
	am = hq + 933
	goto j
ax:
	hl = m.Env.PyErr_GivenExceptionMatches(m, g, H)
	a = m.M
	if hl != 0 {
		goto U
	}
	hm = m.Env.PyErr_GivenExceptionMatches(m, g, o)
	a = m.M
	dw = hm
	goto bO
bK:
	dr = 1
	if g == o {
		k = dr
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if bL == 0 {
		goto b6
	}
	ds = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	if 1 <= ds {
		goto b7
	}
	aK = 0
	goto V
bN:
	hi = m.G14
	if H == hi {
		k = aj
		goto b
	}
	bK = g
b8:
	if bK == 0 {
		goto b9
	}
	dq = *(*int32)(unsafe.Add(a, uint32(bK)+128))
	if dq != o {
		bK = dq
		goto b8
	}
	k = aj
	goto b
bL:
	do = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	if !(1 <= do) {
		aK = 0
		goto V
	}
	bH = bF + 16
	bI = do + -1
ca:
	dp = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = base.B2i32(dp == H) | base.B2i32(dp == o)
	if bJ != 0 {
		k = bJ
		goto b
	}
	if bI != 0 {
		bH = bH + 4
		bI = bI + -1
		goto ca
	}
	k = bJ
	goto b
b9:
	hj = m.G14
	aK = base.B2i32(o == hj)
	goto V
b6:
	bO = g
cb:
	if bO == 0 {
		goto cc
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bO)+128))
	if dv != o {
		bO = dv
		goto cb
	}
	k = dr
	goto b
b7:
	bM = bL + 16
	bN = ds + -1
cd:
	dt = *(*int32)(unsafe.Add(a, uint32(bM)))
	du = base.B2i32(dt == o)
	if dt == o {
		k = du
		goto b
	}
	if bN != 0 {
		bM = bM + 4
		bN = bN + -1
		goto cd
	}
	k = du
	goto b
cc:
	hk = m.G14
	k = base.B2i32(o == hk)
	goto b
b5:
	if T != 0 {
		goto ce
	}
	bQ = 654
cf:
	if T != 0 {
		goto cg
	}
	bR = gE + 933
ch:
	I = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	v = *(*int32)(unsafe.Add(a, uint32(hr)))
	if I == v {
		goto Z
	}
	hs = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(hs)+84))
	if dH&67108864 == 0 {
		goto ci
	}
	ht = Fn10800(m, I, v)
	a = m.M
	bV = ht
aD:
	if bV == 0 {
		goto at
	}
Z:
	hC = m.G1
	Fn10781(m, hC+18586, bQ, bR)
	a = m.M
	Fn10782(m, r, b+156, b+152, b+136)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+152))
	dM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dM {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dM + 1
cj:
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dN {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dN + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aP = m.Env.PyObject_VectorcallMethod(m, hE, b+80, int32(-2147483646), int32(0))
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dO {
		goto aE
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dP
	if dP != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aE:
	if aP == 0 {
		goto cl
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dQ {
		goto aF
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dR
	if dR != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aF:
	dS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dS {
		goto aG
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dT
	if dT != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aG:
	hF = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn10759(m, hF)
	a = m.M
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dV {
		goto aH
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dW
	if dW != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	hG = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn10759(m, hG)
	a = m.M
	ao = dU
	eL = R
	ap = S
	aq = E
	goto ar
ce:
	bQ = cv
	goto cf
cg:
	bR = 0
	goto ch
ci:
	hu = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+84))
	if -1 < hv {
		goto l
	}
	if -1 < dH {
		goto l
	}
	hw = *(*int32)(unsafe.Add(a, uint32(I)+84))
	if hw&1073741824 == 0 {
		goto l
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if hx&64 == 0 {
		goto l
	}
	bS = *(*int32)(unsafe.Add(a, uint32(I)+172))
	if bS == 0 {
		goto cm
	}
	hy = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	if 1 <= dI {
		goto cn
	}
	ak = bP
	al = dG
	am = hy + 933
	goto j
l:
	hB = m.Env.PyErr_GivenExceptionMatches(m, I, v)
	a = m.M
	bV = hB
	goto aD
cm:
	bU = I
co:
	if bU == 0 {
		goto cp
	}
	dL = *(*int32)(unsafe.Add(a, uint32(bU)+128))
	if dL != v {
		bU = dL
		goto co
	}
	goto Z
cn:
	bT = bS + 16
	dJ = dI
cq:
	hz = *(*int32)(unsafe.Add(a, uint32(bT)))
	if hz == v {
		goto Z
	}
	dK = dJ + -1
	if dK != 0 {
		bT = bT + 4
		dJ = dK
		goto cq
	}
	goto at
cp:
	hA = m.G14
	bV = base.B2i32(v == hA)
	goto aD
cl:
	dX = 0
	aQ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dX
	Fn10976(m, aQ, b+120, b+116, b+112)
	a = m.M
	Fn10782(m, aQ, b+132, b+128, b+124)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dY {
		goto aI
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dZ
	if dZ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aI:
	hH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hI = *(*int32)(unsafe.Add(a, uint32(b)+116))
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn10783(m, aQ, hH, hI, hJ)
	a = m.M
	hK = *(*int32)(unsafe.Add(a, uint32(b)+132))
	hL = *(*int32)(unsafe.Add(a, uint32(b)+128))
	hM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn10827(m, aQ, hK, hL, hM)
	a = m.M
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	hN = m.G1
	ak = dX
	al = 668
	am = hN + 933
	goto j
bw:
	hR = m.Env.PyObject_GetAttr(m, s, ee)
	a = m.M
	p = hR
	goto bx
by:
	eh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eh {
		goto aJ
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ei
	if ei != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aJ:
	hT = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[161])))
	hU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if ek == 0 {
		goto cr
	}
	hV = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, d, ej)
	a = m.M
	J = hV
cs:
	hX = m.G1
	if J != 0 {
		goto ct
	}
	el = 0
	w = G
	x = el
	y = el
	z = b0
	A = hX + 933
	B = c
	C = aJ
	D = p
	goto k
cr:
	hW = m.Env.PyObject_GetAttr(m, d, ej)
	a = m.M
	J = hW
	goto cs
ct:
	hY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hZ = m.G43
	if hY == hZ {
		goto cu
	}
	eq = -2147483646
	er = b + 80 | 4
	K = 0
	X = p
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	h0 = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[162])))
	if L == 0 {
		eB = J
		eC = K
		eD = X
		goto cw
	}
	es = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < es {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = es + 1
cx:
	an = m.Env.PyObject_Vectorcall(m, X, er, eq, L)
	a = m.M
	if K == 0 {
		goto aa
	}
	et = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < et {
		goto aa
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eu
	if eu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aa:
	ev = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ev {
		goto aK
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ew
	if ew != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aK:
	ex = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ex {
		goto aL
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ey
	if ey != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aL:
	ez = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ez {
		goto aM
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eA
	if eA != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aM:
	if an != 0 {
		goto cy
	}
	b3 = 0
	eB = b3
	eC = b3
	eD = b3
cw:
	h1 = m.G1
	w = G
	x = eB
	y = 0
	z = b0
	A = h1 + 933
	B = c
	C = eC
	D = eD
	goto k
cu:
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	em = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < em {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = em + 1
cz:
	en = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < en {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = en + 1
cA:
	eo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eo {
		goto aN
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ep
	if ep != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aN:
	eq = 3
	er = b + 80
	K = b2
	X = b1
	goto cv
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aS = m.Env.PyObject_VectorcallMethod(m, h3, b+80, int32(-2147483646), int32(0))
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eE {
		goto aO
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eF
	if eF != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aO:
	eG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eG {
		goto aP
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eH
	if eH != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aP:
	h4 = m.G1
	if aS == 0 {
		b4 = 0
		eU = b4
		eV = 663
		eW = h4 + 933
		eX = b4
		eY = b4
		goto aq
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eI {
		goto aQ
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eJ
	if eJ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aQ:
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn10759(m, h5)
	a = m.M
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eK
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn10759(m, h6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eK
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn10759(m, h7)
	a = m.M
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ia = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ao = G
	eL = h9
	ap = ia
	aq = h8
	goto ar
br:
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fu {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = fu + 1
cB:
	as = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if as != 0 {
		goto cC
	}
	b6 = 0
aR:
	Y = b6
	b7 = t
	Z = b5
	goto bs
cC:
	fv = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fv {
		b6 = as
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = fv + 1
	b6 = as
	goto aR
bd:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = fS + 1
	ac = ab
	az = b9
	q = b
	ad = b9
	ae = h
	goto ag
}
func Fn13408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fq, b, bD, fr, aW, aX, bE, aY, bF, fs, bG, ft, bH, fu, bI, fv int32
	var bJ, aZ, fw, au, fx, fy, fz, av, bK, bL, aw, bM, a0, a1, bN, fA int32
	var bO, fB, bP, ax, d, a2, fC, bQ, fD, bR, fE, J, fF, bS, bT, bU int32
	var fG, fH, fI, ay, bV, bW, bX, fJ, q, fK, bY, bZ, A, fL, b0, b1 int32
	var b2, e, fM, b3, b4, B, b5, b6, b7, az, fN, C, b8, fO, aA, a3 int32
	var b9, ca, cb, cc, Z, K, cd, ce, cf, aa, cg, ch, ci, cj, ck, cl int32
	var cm, cn, co, a4, ab, fP, a5, D, fQ, cp, a6, cq, a7, cr, fR, aB int32
	var g, h, fS, cs, fT, ct, fU, fV, f, cu, fW, a8, fX, ac, cv, cw int32
	var fY, fZ, f0, a9, f1, f2, ba, cx, cy, f3, f4, ad, bb, cz, cA, cB int32
	var cC, f5, bc, f6, ae, cD, cE, f7, f8, f9, bd, af, cF, cG, cH, cI int32
	var cJ, ga, cK, gb, cL, gc, cM, cN, cO, cP, gd, be, ge, ag, cQ, cR int32
	var gf, gg, gh, bf, gi, r, cS, gj, bg, gk, ah, cT, cU, gl, gm, gn int32
	var bh, ai, cV, cW, cX, cY, cZ, c0, gp, aC, gq, c1, gr, gs, aD, gt int32
	var c2, gu, gv, j, c3, c4, gw, gx, aj, c5, bi, c6, c7, c8, c9, da int32
	var db, gy, dc, gz, dd, gA, gB, k, bj, de, gC, bk, gD, ak, df, dg int32
	var gE, gF, gG, bl, al, dh, di, dj, dk, gH, bm, gI, am, dl, dm, gJ int32
	var gK, gL, bn, dn, do, an, dp, dq, dr, ds, dt, gM, du, gN, dv, gO int32
	var dw, dx, gP, bo, gQ, ao, dy, dz, gR, gS, gT, bp, gU, E, bq, dA int32
	var gV, br, gW, ap, dB, dC, gX, gY, gZ, bs, L, dD, dE, dF, dG, dH int32
	var g0, dI, g1, dJ, g2, g3, aE, aF, dK, dL, dM, aG, dN, dO, dP, dQ int32
	var dR, dS, g4, dT, g5, dU, g6, g7, g8, u, g9, ha, N, aq, dV, dW int32
	var bt, bu, dX, dY, F, ar, aH, aI, dZ, O, d0, d1, d2, d3, d4, hb int32
	var hc, d5, hd, he, hf, hg, P, d6, d7, d8, d9, v, hh, hi, Q, R int32
	var ea, eb, bv, bw, ec, ed, w, G, aJ, aK, ee, S, ef, eg, eh, ei int32
	var ej, ek, el, em, en, x, hj, hk, T, U, eo, ep, bx, by, eq, er int32
	var y, H, aL, aM, es, V, et, eu, ev, ew, ex, ey, ez, eA, eB, eC int32
	var bz, bA, bB, l, n, eD, eE, c, aN, eF, eG, i, aO, eH, eI, as int32
	var eJ, W, X, s, Y, hl, eK, hm, hn, ho, eL, hp, hq, hr, hs, o int32
	var eM, eN, eO, eP, ht, hu, hv, hw, hx, bC, eQ, eR, hy, aP, I, eS int32
	var aQ, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, aR, e6 int32
	var e7, e8, e9, fa, fb, fc, fd, fe, p, aS, ff, fg, z, aT, fh, fi int32
	var fj, fk, fl, t, aU, fm, fn, aV, fo, fp, at int32
	var hz int64
	_, _, _ = fz, fF, fI
	fq = m.G0
	b = fq - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bD = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fr
	hz = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hz
	if l3 == 0 {
		goto L
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aW < 0 {
		goto k
	}
	if aW == 0 {
		goto L
	}
	switch l2 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto aM
	default:
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 49686
	fF = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aO
	}
	bS = J + 6331
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bS
	if l2 < 1 {
		goto aQ
	}
	bT = 2
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bT
	if l2 < 1 {
		goto aS
	}
	bU = J + 30434
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bU
	fG = m.G10
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_Format(m, fH, J+123345, b)
	a = m.M
f:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ay == 0 {
		goto l
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bV {
		goto l
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bW
	if bW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
l:
	bX = m.G1
	Fn13203(m, bX+49654, 461, bX+2568)
	a = m.M
	at = 0
g:
	m.G0 = b + 96
	return at
O:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	if q != 0 {
		goto aU
	}
	z = 0
h:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aT == 0 {
		goto m
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fh {
		goto m
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fi
	if fi != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
m:
	if z == 0 {
		goto n
	}
	fj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fj {
		goto n
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fk
	if fk != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	fl = m.G1
	Fn13203(m, fl+49654, 479, fl+2568)
	a = m.M
	t = 0
e:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aU == 0 {
		goto o
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fm {
		goto o
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fn
	if fn != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
o:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aV == 0 {
		at = t
		goto g
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fo {
		at = t
		goto g
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fp
	if fp != 0 {
		at = t
		goto g
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	at = t
	goto g
aV:
	fJ = m.Env.PyObject_GetAttr(m, d, bQ)
	a = m.M
	q = fJ
	goto O
i:
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a2
	fC = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[166])))
	fD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(fD)+72))
	if bR == a2 {
		goto aV
	}
	fE = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, d, bQ)
	a = m.M
	q = fE
	goto O
L:
	switch l2 + -1 {
	case 0:
		a0 = 0
		goto P
	case 1:
		goto aW
	default:
		goto aN
	}
k:
	av = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if av == 0 {
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bK {
		goto f
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = bL
	if bL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto f
M:
	fs = m.G1
	bG = 0
	ft = Fn13324(m, l3, l1+l2<<2, b+72, b+64, l2, aW, fs+49686, bG)
	a = m.M
	if ft < bG {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bH != 0 {
		aZ = bH
		goto aX
	}
	fu = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < bI {
		goto aY
	}
	fv = m.G5
	*(*int32)(unsafe.Add(a, uint32(fv))) = bI + 1
aY:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ
	aZ = bJ
aX:
	if l2 != 0 {
		ax = aZ
		goto i
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if fw != 0 {
		ax = aZ
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au + 49686
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au + 123923
	fx = m.G10
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_Format(m, fy, au+123345, b+32)
	a = m.M
	goto k
N:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bF = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bF {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bF + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	goto M
aM:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bE {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bE + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	goto N
P:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bN {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bN + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	if a0 != 0 {
		ax = a0
		goto i
	}
	fA = m.G5
	bO = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < bO {
		goto a2
	}
	fB = m.G5
	*(*int32)(unsafe.Add(a, uint32(fB))) = bO + 1
a2:
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bP
	ax = bP
	goto i
aW:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bM {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bM + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	a0 = aw
	goto P
aO:
	bS = J + 7301
	goto aP
aQ:
	bT = 1
	goto aR
aS:
	bU = J + 123923
	goto aT
aU:
	fK = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[167])))
	A = m.Env.X_PyType_Lookup(m, bY, bZ)
	a = m.M
	if A == 0 {
		goto a4
	}
	fL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(fL)+136))
	if b0 != 0 {
		goto a5
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b1 {
		e = A
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = b1 + 1
	e = A
Q:
	fM = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[168])))
	B = m.Env.X_PyType_Lookup(m, b3, b4)
	a = m.M
	if B == 0 {
		goto a6
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+136))
	if b6 != 0 {
		goto a7
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b7 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b7 + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	C = B
	b8 = b5
a9:
	fO = m.G43
	if b8 == fO {
		goto ba
	}
	Z = C
	K = 0
	cd = b + 76
	ce = -2147483648
bb:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	aa = Fn13193(m, Z, cd, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	if K == cf {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cg {
		goto p
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ch
	if ch != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
p:
	ci = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ci {
		goto R
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cj
	if cj != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
R:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ck
	if aa == ck {
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cl {
		goto S
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cm
	if cm != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cn = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cn {
		goto T
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = co
	if co != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
T:
	a4 = b + 76
	ab = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	a5 = fP
bc:
	D = *(*int32)(unsafe.Add(a, uint32(a5)))
	if D == 0 {
		goto bd
	}
	fQ = m.G5
	if D != fQ {
		goto be
	}
bd:
	cp = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if cp != 0 {
		a5 = cp
		goto bc
	}
	a6 = 0
	aB = a6
	g = a6
	h = a6
bf:
	fS = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[169])))
	fT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(fT)+72))
	if ct == 0 {
		goto bg
	}
	fU = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, d, cs)
	a = m.M
	f = fU
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	if f != 0 {
		goto bi
	}
	c = 480
a:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aN == 0 {
		i = c
		goto b
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eF {
		i = c
		goto b
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eG
	if eG != 0 {
		i = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	i = c
b:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aO == 0 {
		as = i
		goto j
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eH {
		as = i
		goto j
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eI
	if eI != 0 {
		as = i
		goto j
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	as = i
j:
	eJ = m.G1
	Fn13203(m, eJ+49654, as, eJ+2568)
	a = m.M
	Fn13334(m, ab, b+92, b+88, b+84)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	X = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	Y = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if Y == 0 {
		I = s
		goto r
	}
	hl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(hl)+64))
	if eK != 0 {
		goto bj
	}
	hm = m.Env.PyObject_Call(m, e, Y, int32(0))
	a = m.M
	o = hm
U:
	eM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eM {
		goto V
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eN
	if eN != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
V:
	eO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eO {
		goto W
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eP
	if eP != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
W:
	if o == 0 {
		I = s
		goto r
	}
	ht = m.G31
	if o == ht {
		goto X
	}
	hu = m.G30
	if o == hu {
		goto X
	}
	hv = m.G5
	if o != hv {
		goto bk
	}
X:
	hw = m.G31
	bC = base.B2i32(o == hw)
bl:
	eQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eQ {
		goto Y
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eR
	if eR != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	if bC < 0 {
		I = s
		goto r
	}
	if bC != 0 {
		goto bm
	}
	hy = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn13227(m, hy, W, X, s)
	a = m.M
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	I = aP
r:
	eS = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = aB
	if aQ == 0 {
		goto s
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eT {
		goto s
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eU
	if eU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
s:
	if g == 0 {
		goto t
	}
	eV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eV {
		goto t
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eW
	if eW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if h == 0 {
		p = I
		goto d
	}
	eX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eX {
		p = I
		goto d
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eY
	if eY != 0 {
		p = I
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	p = I
d:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aS == 0 {
		z = p
		goto h
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ff {
		z = p
		goto h
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fg
	if fg != 0 {
		z = p
		goto h
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	z = p
	goto h
c:
	eD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eD {
		c = n
		goto a
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eE
	if eE != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	c = n
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	l = bz
	n = bB
	goto c
Z:
	hj = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hk = m.G43
	if hj == hk {
		goto bn
	}
	y = 0
	H = x
	aL = -2147483648
	aM = a4
v:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	V = Fn13193(m, H, aM, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	if y == es {
		goto w
	}
	et = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < et {
		goto w
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eu
	if eu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ev = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ev {
		goto aa
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ew
	if ew != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aa:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ex
	if V == ex {
		goto bo
	}
	ey = 0
	Fn13237(m, V, ey, ey)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ez {
		goto ab
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eA
	if eA != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	c = 481
	goto a
ac:
	hh = *(*int32)(unsafe.Add(a, uint32(v)+4))
	hi = m.G43
	if hh == hi {
		goto bp
	}
	w = 0
	G = v
	aJ = -2147483648
	aK = a4
x:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	S = Fn13193(m, G, aK, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	if w == ee {
		goto y
	}
	ef = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ef {
		goto y
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eg
	if eg != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	eh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eh {
		goto ad
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ei
	if ei != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ad:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ej
	ek = 488
	if S == ej {
		c = ek
		goto a
	}
	el = 0
	Fn13237(m, S, el, el)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < em {
		goto ae
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = en
	if en != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	c = ek
	goto a
z:
	p = 0
	goto d
af:
	bb = 480
	cz = Fn13350(m, f, ad)
	a = m.M
	if cz < 0 {
		l = f
		n = bb
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cA {
		goto ag
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cB
	if cB != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ag:
	if cz != 0 {
		goto bq
	}
	cC = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[170])))
	bc = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[171])))
	f6 = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, f5, bc, f6)
	a = m.M
	if ae == 0 {
		goto br
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cD {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cD + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	af = ae
bt:
	cF = Fn13350(m, f, af)
	a = m.M
	if cF < 0 {
		l = f
		n = bb
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cG {
		goto ah
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cH
	if cH != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cI {
		goto ai
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cJ
	if cJ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if cF != 0 {
		goto aj
	}
	ga = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[169])))
	gb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(gb)+72))
	if cL == 0 {
		goto bu
	}
	gc = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, d, cK)
	a = m.M
	r = gc
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	if r != 0 {
		goto bw
	}
	c = 482
	goto a
a4:
	f3 = m.G4
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	m.Env.PyErr_SetObject(m, f4, bZ)
	a = m.M
	goto z
a5:
	b2 = m.T0[b0].(func(*base.Module, int32, int32, int32) int32)(m, A, q, bY)
	a = m.M
	if b2 == 0 {
		goto z
	}
	e = b2
	goto Q
q:
	ba = 0
	cx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cx {
		p = ba
		goto d
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cy
	if cy != 0 {
		p = ba
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	p = ba
	goto d
a6:
	f1 = m.G4
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	m.Env.PyErr_SetObject(m, f2, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto q
a7:
	az = m.T0[b6].(func(*base.Module, int32, int32, int32) int32)(m, B, q, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	if az == 0 {
		goto q
	}
	fN = *(*int32)(unsafe.Add(a, uint32(az)+4))
	C = az
	b8 = fN
	goto a9
ba:
	aA = *(*int32)(unsafe.Add(a, uint32(C)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b9 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = b9 + 1
bx:
	ca = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ca {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ca + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aA
	cb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cb {
		goto ak
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cc
	if cc != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ak:
	Z = aA
	K = a3
	cd = b + 72
	ce = 1
	goto bb
be:
	cq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cq {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cq + 1
bz:
	a7 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cr {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cr + 1
bA:
	fR = m.Env.PyException_GetTraceback(m, D)
	a = m.M
	aB = D
	g = a7
	h = fR
	goto bf
bg:
	fV = m.Env.PyObject_GetAttr(m, d, cs)
	a = m.M
	f = fV
	goto bh
bi:
	cu = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[170])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[172])))
	fX = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, fW, a8, fX)
	a = m.M
	if ac == 0 {
		goto bB
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cv {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cv + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	ad = ac
	goto af
bB:
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto al
	}
	fY = m.G11
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = m.Env.PyErr_GivenExceptionMatches(m, cw, fZ)
	a = m.M
	if f0 != 0 {
		goto bD
	}
	bz = f
	bA = b + 88
	bB = 480
	goto u
al:
	a9 = Fn13206(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a9
	if a9 != 0 {
		ad = a9
		goto af
	}
	l = f
	n = 480
	goto c
bD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
bu:
	gi = m.Env.PyObject_GetAttr(m, d, cK)
	a = m.M
	r = gi
	goto bv
aj:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cO
	cP = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[170])))
	be = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[173])))
	ge = *(*int32)(unsafe.Add(a, uint32(be)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, gd, be, ge)
	a = m.M
	if ag == cO {
		goto bE
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cQ {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cQ + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	x = ag
	goto Z
bq:
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cM {
		goto am
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cN
	if cN != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto aj
br:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto an
	}
	f7 = m.G11
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_GivenExceptionMatches(m, cE, f8)
	a = m.M
	if f9 != 0 {
		goto bG
	}
	bz = f
	bA = b + 88
	bB = 480
	goto u
an:
	bd = Fn13206(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
	if bd == 0 {
		l = f
		n = bb
		goto c
	}
	af = bd
	goto bt
bG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bE:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto ao
	}
	gf = m.G11
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_GivenExceptionMatches(m, cR, gg)
	a = m.M
	if gh != 0 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	c = 481
	goto a
ao:
	bf = Fn13206(m, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bf
	if bf != 0 {
		x = bf
		goto Z
	}
	c = 481
	goto a
bH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
bw:
	cS = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[170])))
	bg = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[174])))
	gk = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gj, bg, gk)
	a = m.M
	if ah == 0 {
		goto bI
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cT {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cT + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	ai = ah
bK:
	cV = Fn13350(m, r, ai)
	a = m.M
	if 0 <= cV {
		goto bL
	}
	l = r
	n = 482
	goto c
bI:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto ap
	}
	gl = m.G11
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = m.Env.PyErr_GivenExceptionMatches(m, cU, gm)
	a = m.M
	if gn != 0 {
		goto bM
	}
	bz = r
	bA = b + 84
	bB = 482
	goto u
ap:
	bh = Fn13206(m, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	if bh != 0 {
		ai = bh
		goto bK
	}
	l = r
	n = 482
	goto c
bM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
bL:
	cW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cW {
		goto aq
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cX
	if cX != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cY {
		goto ar
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cZ
	if cZ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ar:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c0
	gp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(gp)+72))
	if cV == c0 {
		goto bN
	}
	gq = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[175])))
	if aC == 0 {
		goto bO
	}
	gr = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, d, c1)
	a = m.M
	aD = gr
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	if aD == 0 {
		goto bQ
	}
	aF = aD
	dK = b + 84
bR:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(dK))) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = aB
	if aG == dL {
		goto A
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dN {
		goto A
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dO
	if dO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
A:
	if g == 0 {
		goto B
	}
	dP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dP {
		goto B
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dQ
	if dQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	if h == 0 {
		goto C
	}
	dR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dR {
		goto C
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dS
	if dS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	g4 = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[176])))
	g5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(g5)+64))
	if dU != 0 {
		goto bS
	}
	g6 = m.Env.PyObject_Call(m, e, dT, int32(0))
	a = m.M
	P = g6
as:
	d6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d6 {
		goto at
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d7
	if d7 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
at:
	if P == 0 {
		goto z
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d8 {
		t = aF
		goto e
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d9
	if d9 != 0 {
		t = aF
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	t = aF
	goto e
bS:
	hb = m.G1
	hc = m.Env.Py_EnterRecursiveCall(m, hb+19374)
	a = m.M
	if hc != 0 {
		goto au
	}
	d5 = m.T0[dU].(func(*base.Module, int32, int32, int32) int32)(m, e, dT, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if d5 != 0 {
		P = d5
		goto as
	}
	hd = m.Env.PyErr_Occurred(m)
	a = m.M
	if hd != 0 {
		goto au
	}
	he = m.G1
	hf = m.G12
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	m.Env.PyErr_SetString(m, hg, he+55649)
	a = m.M
au:
	P = 0
	goto as
bT:
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[177])))
	u = Fn13192(m, g8)
	a = m.M
	if u != 0 {
		goto bU
	}
	as = 492
	goto j
bV:
	c = 490
	goto a
av:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	bq = 489
	if E == 0 {
		c = bq
		goto a
	}
	dA = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[170])))
	br = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[174])))
	gW = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, gV, br, gW)
	a = m.M
	if ap == 0 {
		goto bW
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dB {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dB + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	L = ap
bY:
	dD = Fn13350(m, E, L)
	a = m.M
	if 0 <= dD {
		goto bZ
	}
	l = L
	n = 489
	goto c
b0:
	gU = m.Env.PyObject_GetAttr(m, d, du)
	a = m.M
	E = gU
	goto av
aw:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dw
	dx = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[170])))
	bo = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[173])))
	gQ = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, gP, bo, gQ)
	a = m.M
	if ao == dw {
		goto b1
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dy {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dy + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	v = ao
	goto ac
ax:
	dp = Fn13350(m, k, an)
	a = m.M
	if dp < 0 {
		c = bj
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dq {
		goto ay
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dr
	if dr != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ds = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ds {
		goto az
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dt
	if dt != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if dp != 0 {
		goto aw
	}
	gM = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[169])))
	gN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(gN)+72))
	if dv == 0 {
		goto b0
	}
	gO = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, d, du)
	a = m.M
	E = gO
	goto av
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	i = 487
	goto b
aB:
	dh = Fn13350(m, k, al)
	a = m.M
	if dh < 0 {
		c = bj
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < di {
		goto aC
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dj
	if dj != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aC:
	if dh != 0 {
		goto b3
	}
	dk = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[170])))
	bm = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[171])))
	gI = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, gH, bm, gI)
	a = m.M
	if am == 0 {
		goto b4
	}
	dl = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dl {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dl + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	an = am
	goto ax
bQ:
	c = 483
	goto a
bN:
	gt = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[166])))
	if aC == 0 {
		goto b6
	}
	gu = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, d, c2)
	a = m.M
	j = gu
b7:
	c3 = 485
	if j == 0 {
		i = c3
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c4 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = c4 + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	aj = m.Env.PyObject_VectorcallMethod(m, gx, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	c5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if c5 < 1073741824 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
D:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c9
	if aj == c9 {
		i = c3
		goto b
	}
	da = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < da {
		goto aD
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = db
	if db != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aD:
	gy = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[169])))
	gz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(gz)+72))
	if dd == 0 {
		goto ca
	}
	gA = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, d, dc)
	a = m.M
	k = gA
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	bj = 487
	if k == 0 {
		c = bj
		goto a
	}
	de = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[170])))
	bk = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[172])))
	gD = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, gC, bk, gD)
	a = m.M
	if ak == 0 {
		goto cc
	}
	df = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < df {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = df + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	al = ak
	goto aB
bO:
	gs = m.Env.PyObject_GetAttr(m, d, c1)
	a = m.M
	aD = gs
	goto bP
b6:
	gv = m.Env.PyObject_GetAttr(m, d, c2)
	a = m.M
	j = gv
	goto b7
b9:
	bi = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	if bi == 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	c7 = bi
cf:
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c8
	if c8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto D
ce:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c6 {
		goto D
	}
	c7 = c6
	goto cf
ca:
	gB = m.Env.PyObject_GetAttr(m, d, dc)
	a = m.M
	k = gB
	goto cb
cc:
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg == 0 {
		goto cg
	}
	gE = m.G11
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_GivenExceptionMatches(m, dg, gF)
	a = m.M
	if gG == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cg:
	bl = Fn13206(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bl
	if bl != 0 {
		al = bl
		goto aB
	}
	i = 487
	goto b
b3:
	dn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dn {
		goto aE
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = do
	if do != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto aw
b4:
	dm = m.Env.PyErr_Occurred(m)
	a = m.M
	if dm == 0 {
		goto ch
	}
	gJ = m.G11
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = m.Env.PyErr_GivenExceptionMatches(m, dm, gK)
	a = m.M
	if gL == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ch:
	bn = Fn13206(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bn
	if bn != 0 {
		an = bn
		goto ax
	}
	i = 487
	goto b
b1:
	dz = m.Env.PyErr_Occurred(m)
	a = m.M
	if dz == 0 {
		goto aF
	}
	gR = m.G11
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = m.Env.PyErr_GivenExceptionMatches(m, dz, gS)
	a = m.M
	if gT != 0 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	c = 488
	goto a
aF:
	bp = Fn13206(m, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bp
	if bp != 0 {
		v = bp
		goto ac
	}
	c = 488
	goto a
ci:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
bW:
	dC = m.Env.PyErr_Occurred(m)
	a = m.M
	if dC == 0 {
		goto aG
	}
	gX = m.G11
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_GivenExceptionMatches(m, dC, gY)
	a = m.M
	if gZ != 0 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	c = bq
	goto a
aG:
	bs = Fn13206(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bs
	if bs == 0 {
		c = bq
		goto a
	}
	L = bs
	goto bY
cj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aG
bZ:
	dE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dE {
		goto aH
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dF
	if dF != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	dG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dG {
		goto aI
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dH
	if dH != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aI:
	if dD == 0 {
		goto bT
	}
	g0 = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[175])))
	g1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(g1)+72))
	if dJ == 0 {
		goto ck
	}
	g2 = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, d, dI)
	a = m.M
	aE = g2
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE
	if aE == 0 {
		goto bV
	}
	aF = aE
	dK = b + 92
	goto bR
ck:
	g3 = m.Env.PyObject_GetAttr(m, d, dI)
	a = m.M
	aE = g3
	goto cl
bU:
	g9 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ha = m.G43
	if g9 == ha {
		goto cm
	}
	F = u
	ar = 0
	aH = -2147483648
	aI = a4
E:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	O = Fn13193(m, F, aI, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	Fn13174(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d0 {
		goto aJ
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d1
	if d1 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if O != 0 {
		goto cn
	}
	i = 492
	goto b
cm:
	N = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dV {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dV + 1
co:
	dW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dW {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = dW + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	bt = 1
	bu = b + 72
	dX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dX {
		F = N
		ar = aq
		aH = bt
		aI = bu
		goto E
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dY
	if dY != 0 {
		F = N
		ar = aq
		aH = bt
		aI = bu
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	F = N
	ar = aq
	aH = bt
	aI = bu
	goto E
cn:
	d2 = 0
	Fn13237(m, O, d2, d2)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d3 {
		goto aK
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d4
	if d4 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	c = 492
	goto a
bp:
	Q = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ea {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ea + 1
cq:
	eb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eb {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = eb + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R
	bv = 1
	bw = b + 72
	ec = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ec {
		w = Q
		G = R
		aJ = bv
		aK = bw
		goto x
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ed
	if ed != 0 {
		w = Q
		G = R
		aJ = bv
		aK = bw
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	w = Q
	G = R
	aJ = bv
	aK = bw
	goto x
bn:
	T = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	U = *(*int32)(unsafe.Add(a, uint32(x)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eo {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = eo + 1
cs:
	ep = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ep {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ep + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = U
	bx = 1
	by = b + 72
	eq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eq {
		y = T
		H = U
		aL = bx
		aM = by
		goto v
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = er
	if er != 0 {
		y = T
		H = U
		aL = bx
		aM = by
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	y = T
	H = U
	aL = bx
	aM = by
	goto v
bo:
	eB = 481
	eC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if eC == 0 {
		c = eB
		goto a
	}
	l = eC
	n = eB
	goto c
bm:
	if W == 0 {
		goto F
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eZ {
		goto F
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = e0
	if e0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
F:
	if X == 0 {
		goto G
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e1 {
		goto G
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e2
	if e2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
G:
	if s == 0 {
		goto H
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e3 {
		goto H
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e4
	if e4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	e5 = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	aR = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = aB
	if aR == 0 {
		goto I
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e6 {
		goto I
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e7
	if e7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
I:
	if g == 0 {
		goto J
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e8 {
		goto J
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e9
	if e9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	if h == 0 {
		goto K
	}
	fa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fa {
		goto K
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fb
	if fb != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	fc = m.G5
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < fd {
		t = fc
		goto e
	}
	fe = m.G5
	*(*int32)(unsafe.Add(a, uint32(fe))) = fd + 1
	t = fe
	goto e
bj:
	hn = m.G1
	ho = m.Env.Py_EnterRecursiveCall(m, hn+19374)
	a = m.M
	if ho != 0 {
		goto aL
	}
	eL = m.T0[eK].(func(*base.Module, int32, int32, int32) int32)(m, e, Y, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eL != 0 {
		o = eL
		goto U
	}
	hp = m.Env.PyErr_Occurred(m)
	a = m.M
	if hp != 0 {
		goto aL
	}
	hq = m.G1
	hr = m.G12
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	m.Env.PyErr_SetString(m, hs, hq+55649)
	a = m.M
aL:
	o = 0
	goto U
bk:
	hx = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	bC = hx
	goto bl
}
func Fn14383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bO, fw, b, bP, aD, bQ, a1, bR, a2, bS, a3, bT, fx, fy, a4, bU int32
	var a5, bV, a6, bW, aE, fz, fA, fB, fC, fD, bX, bY, a7, a8, fE, a9 int32
	var ba, O, P, fF, fG, fH, fI, bZ, j, bb, b0, bc, bd, be, fJ, fK int32
	var b1, b2, fL, bf, aF, b3, c, fM, A, fN, b4, fO, Z, bg, b5, bh int32
	var b6, b7, b8, b9, aa, ca, bi, bj, bk, fP, fQ, bl, cb, fR, fS, fT int32
	var fU, bm, fV, fW, ab, cc, aG, cd, fX, k, fY, ce, fZ, bn, f0, cf int32
	var l, f1, f2, f3, f4, f5, aH, cg, ch, f6, ac, bo, ci, bp, cj, ck int32
	var cl, cm, ad, cn, bq, br, bs, f7, f8, bt, co, f9, ga, ae, gb, gc int32
	var af, cp, aI, cq, cr, gd, ge, gf, gg, ag, cs, ct, g, cu, cv, cw int32
	var gh, bu, gi, ah, cx, cy, gj, gk, gl, cz, n, gm, cA, gn, cB, gp int32
	var gq, o, cC, cD, gr, gs, bv, bw, cE, cF, cG, cH, cI, ai, Q, cJ int32
	var d, cK, cL, cM, cN, aj, gt, cO, gu, gv, bx, cP, gw, cQ, p, gx int32
	var gy, gz, gA, gB, aJ, cR, cS, gC, cT, gD, aK, by, cU, cV, cW, cX int32
	var cY, ak, cZ, bz, bA, bB, gE, gF, c0, c1, gG, bC, c2, gH, c3, q int32
	var gI, gJ, gK, gL, gM, aL, c4, c5, gN, gO, gP, gQ, gR, c6, gS, gT int32
	var gU, gV, gW, c7, gX, gY, gZ, g0, r, g1, g2, g3, g4, g5, aM, c8 int32
	var c9, bD, bE, w, g6, g7, f, da, db, dc, g8, bF, g9, al, dd, de int32
	var ha, hb, hc, df, s, hd, dg, he, dh, hf, hg, t, di, dj, dk, hh int32
	var hi, bG, bH, dl, dm, dn, do, dp, R, am, dq, B, dr, ds, dt, du int32
	var dv, u, hj, hk, hl, hm, hn, bI, dw, dx, dy, dz, dA, dB, dC, dD int32
	var ho, bJ, hp, an, dE, dF, hq, hr, hs, dG, C, dH, dI, dJ, ht, dK int32
	var aN, hu, hv, hw, dL, h, hx, hy, S, dM, D, dN, dO, hz, dP, aO int32
	var hA, hB, hC, dQ, x, dR, dS, dT, hD, hE, dU, hF, hG, dV, dW, dX int32
	var dY, dZ, ao, d0, d1, d2, d3, hH, hI, ap, d4, d5, d6, d7, d8, d9 int32
	var ea, hJ, bK, hK, aq, eb, ec, hL, hM, hN, ed, E, ee, ef, eg, hO int32
	var eh, aP, hP, hQ, hR, ei, i, hS, hT, T, ej, F, ek, el, hU, em int32
	var aQ, hV, hW, hX, en, y, eo, ep, eq, hY, hZ, er, h0, h1, es, et int32
	var eu, ev, ew, ar, ex, ey, ez, eA, h2, h3, as, eB, eC, eD, eE, eF int32
	var eG, eH, eI, eJ, h4, bL, h5, at, eK, eL, h6, h7, h8, eM, G, h9 int32
	var eN, eO, eP, ia, bM, ib, au, eQ, eR, ic, id, ie, eS, H, ig, eT int32
	var eU, eV, eW, eX, e, eY, U, I, V, W, eZ, e0, J, K, L, e1 int32
	var e2, av, aw, e3, e4, e5, ax, X, bN, e6, e7, e8, e9, fa, v, N int32
	var fb, fc, fd, z, fe, ff, aR, aS, fg, aT, ay, fh, fi, aU, fj, fk int32
	var aV, fl, fm, aW, fn, fo, az, aX, ih, ii, ij, aY, fp, fq, aZ, fr int32
	var fs, a0, ft, fu, fv, aA int32
	var ik, il int64
	var Y, im, in, aB, aC float64
	_, _ = fB, ij
	bO = 0
	fw = m.G0
	b = fw - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bP = m.G1
	ik = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = il
	if l3 == bO {
		goto K
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD < 0 {
		goto l
	}
	if aD == 0 {
		goto K
	}
	bQ = l1 + l2<<2
	switch l2 {
	case 0:
		goto aR
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto aS
	default:
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE + 50910
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE + 30434
	fz = m.G10
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_Format(m, fA, aE+123345, b)
	a = m.M
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aZ == 0 {
		goto t
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fr {
		goto t
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fs
	if fs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
t:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a0 == 0 {
		goto u
	}
	ft = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ft {
		goto u
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fu
	if fu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
u:
	fv = m.G1
	Fn14309(m, fv+50902, 178, fv+2550)
	a = m.M
	aA = 0
n:
	m.G0 = b + 96
	return aA
l:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aY == 0 {
		goto m
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fp {
		goto m
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fq
	if fq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	goto m
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX + 50910
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aX + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aX + 30434
	ih = m.G10
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = m.Env.PyErr_Format(m, ii, aX+123345, b+32)
	a = m.M
	goto l
aU:
	az = P + 2
	goto i
aV:
	az = P + 3
	goto i
aW:
	az = l2 + a8
	goto i
o:
	j = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		bc = bb
		goto aX
	}
	b0 = bb + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = b0
	bc = b0
aX:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	be = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fK = m.G36
	if fJ != fK {
		goto aY
	}
	if bc <= 1073741823 {
		goto aZ
	}
	c = j
v:
	fM = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[181])))
	fN = m.G5
	if A == fN {
		goto N
	}
	if A == c {
		goto w
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fO = m.G36
	if b4 != fO {
		goto a0
	}
	Z = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Z != bg {
		goto a1
	}
	aa = int32(uint32(Z) >> 3)
a2:
	if aa == 0 {
		goto w
	}
	if aa == 1 {
		goto a3
	}
	ca = aa<<2 + 8
	bi = aa
	bj = c + ca
	bk = A + ca
a4:
	fP = *(*int32)(unsafe.Add(a, uint32(bk)))
	fQ = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = fP - fQ
	if uint32(bi) < 2 {
		ab = bl
		goto O
	}
	cb = -4
	if bl == 0 {
		bi = bi + -1
		bj = bj + cb
		bk = bk + cb
		goto a4
	}
	ab = bl
O:
	if ab == 0 {
		goto w
	}
	if Z&2 != 0 {
		goto a5
	}
	cc = ab
a6:
	aG = cc
x:
	cd = base.B2i32(aG < 1)
a7:
	if cd == 0 {
		goto j
	}
w:
	fX = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[182])))
	fY = m.G5
	if k == fY {
		goto P
	}
	if c == k {
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fZ = m.G35
	if ce != fZ {
		goto a8
	}
	Y = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 15 < uint32(bn) {
		goto a9
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if base.F64_le(Y, base.F64_convert_i32_s(f0*(1-bn&3))) != 0 {
		goto d
	}
j:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cr
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ge
	gf = m.G25
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	ag = Fn14308(m, gg, b+84, -2147483647)
	a = m.M
	if ag == cr {
		goto y
	}
	Fn14350(m, ag, 0)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cs {
		goto y
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ct
	if ct != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
y:
	aR = c
	aS = 182
z:
	fg = m.G1
	Fn14309(m, fg+50902, aS, fg+2550)
	a = m.M
	aT = aR
	ay = 0
ba:
	fh = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fh {
		goto Q
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fi
	if fi != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
Q:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aU == 0 {
		goto A
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fj {
		goto A
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fk
	if fk != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
A:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aV == 0 {
		goto B
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fl {
		goto B
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fm
	if fm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
B:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aW == 0 {
		aA = ay
		goto n
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fn {
		aA = ay
		goto n
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fo
	if fo != 0 {
		aA = ay
		goto n
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	aA = ay
	goto n
R:
	bX = 3
	bY = l2 & bX
	if bY == bX {
		ba = l2
		goto bb
	}
	a7 = b + 56 + l2<<2
	a8 = 0
bc:
	fE = *(*int32)(unsafe.Add(a, uint32(a7)))
	if fE == 0 {
		goto aW
	}
	a9 = a8 + 1
	if bY^a9 != 3 {
		a7 = a7 + 4
		a8 = a9
		goto bc
	}
	ba = l2 + a9
bb:
	if uint32(l2) < 3 {
		goto o
	}
	O = b + 56 + ba<<2
	P = ba
bd:
	fF = *(*int32)(unsafe.Add(a, uint32(O)))
	if fF == 0 {
		az = P
		goto i
	}
	fG = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if fG != 0 {
		goto be
	}
	az = P + 1
	goto i
aR:
	fC = m.G1
	fD = Fn14349(m, l3, bQ, b+80, b+56, l2, aD, fC+50910)
	a = m.M
	if fD < 0 {
		goto l
	}
	goto R
K:
	if l2 != 3 {
		goto aT
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bU {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bU + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bV {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bV + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bW {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bW + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	goto o
L:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bT = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bT {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bT + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a3
	fx = m.G1
	fy = Fn14349(m, l3, bQ, b+80, b+56, l2, aD, fx+50910)
	a = m.M
	if fy < 0 {
		goto l
	}
	if 2 < uint32(l2) {
		goto o
	}
	goto R
M:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bS {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bS + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	goto L
aS:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bR {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bR + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	goto M
be:
	fH = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if fH == 0 {
		goto aU
	}
	fI = *(*int32)(unsafe.Add(a, uint32(O+12)))
	if fI == 0 {
		goto aV
	}
	bZ = P + 4
	if bZ != 3 {
		O = O + 16
		P = bZ
		goto bd
	}
	goto o
S:
	if 1073741823 < bf {
		c = aF
		goto v
	}
	b3 = bf + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b3
	if b3 != 0 {
		c = aF
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = aF
	goto v
aY:
	b2 = m.Env.PyNumber_Long(m, j)
	a = m.M
	if b2 != 0 {
		goto bl
	}
	aR = j
	aS = 180
	goto z
aZ:
	b1 = bc + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = b1
	bf = b1
	aF = j
	goto S
bl:
	fL = *(*int32)(unsafe.Add(a, uint32(j)))
	bf = fL
	aF = b2
	goto S
d:
	g = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if g != 0 {
		goto bm
	}
	aR = c
	aS = 183
	goto z
C:
	aR = c
	aS = 181
	goto z
a3:
	fV = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = fV - fW
	goto O
T:
	if 0 <= bm {
		cd = bm
		goto a7
	}
	goto C
N:
	fT = m.Env.PyObject_RichCompare(m, A, c, int32(1))
	a = m.M
	fU = Fn14366(m, fT)
	a = m.M
	bm = fU
	goto T
a0:
	fR = m.G35
	if b4 != fR {
		goto N
	}
	fS = Fn14384(m, A, c)
	a = m.M
	bm = fS
	goto T
a1:
	b5 = 3
	bh = Z & b5
	b6 = bg & b5
	if !(uint32(bh) <= uint32(b6)) {
		aG = -1
		goto x
	}
	if !(uint32(b6) <= uint32(bh)) {
		aG = 1
		goto x
	}
	b7 = 3
	b8 = int32(uint32(Z) >> (uint(b7) % 32))
	b9 = (b8 - int32(uint32(bg)>>(uint(b7)%32))) * (1 - bh)
	if b9 != 0 {
		aG = b9
		goto x
	}
	aa = b8
	goto a2
a5:
	cc = 0 - ab
	goto a6
U:
	if cq != 0 {
		goto d
	}
	goto j
p:
	cq = base.B2i32(aI < 1)
	goto U
D:
	if af == 0 {
		goto d
	}
	if ac&2 != 0 {
		goto bn
	}
	cp = af
bo:
	aI = cp
	goto p
bp:
	gb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gc = *(*int32)(unsafe.Add(a, uint32(k)+12))
	af = gb - gc
	goto D
q:
	if ae < 0 {
		goto C
	}
	cq = ae
	goto U
P:
	f9 = m.Env.PyObject_RichCompare(m, c, k, int32(1))
	a = m.M
	ga = Fn14366(m, f9)
	a = m.M
	ae = ga
	goto q
a8:
	f6 = m.G36
	if ce != f6 {
		goto P
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ac != bo {
		goto bq
	}
	ad = int32(uint32(ac) >> 3)
br:
	if ad == 0 {
		goto d
	}
	if ad == 1 {
		goto bp
	}
	cn = ad<<2 + 8
	bq = ad
	br = k + cn
	bs = c + cn
bs:
	f7 = *(*int32)(unsafe.Add(a, uint32(bs)))
	f8 = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = f7 - f8
	if uint32(bq) < 2 {
		af = bt
		goto D
	}
	co = -4
	if bt == 0 {
		bq = bq + -1
		br = br + co
		bs = bs + co
		goto bs
	}
	af = bt
	goto D
a9:
	if uint64(base.I64_reinterpret_f64(Y)<<1) < 18437736874454810624 {
		goto bt
	}
	if base.F64_le(Y, float64(0)) != 0 {
		goto d
	}
	goto j
bt:
	cf = bn & 3
	if base.F64_ge(Y, float64(0)) == 0 {
		goto bu
	}
	if 1 < uint32(cf) {
		goto j
	}
	if base.F64_lt(Y, float64(1.073741824e+09)) != 0 {
		goto d
	}
bv:
	l = m.Env.PyObject_RichCompare(m, c, k, int32(1))
	a = m.M
	if l == 0 {
		goto C
	}
	f1 = m.G31
	if l == f1 {
		goto V
	}
	f2 = m.G30
	if l == f2 {
		goto V
	}
	f3 = m.G5
	if l != f3 {
		goto bw
	}
V:
	f4 = m.G31
	aH = base.B2i32(l == f4)
bx:
	cg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cg {
		ae = aH
		goto q
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ch
	if ch != 0 {
		ae = aH
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ae = aH
	goto q
bu:
	if cf == 0 {
		goto d
	}
	if base.F64_gt(Y, float64(-1.073741824e+09)) != 0 {
		goto j
	}
	goto bv
bw:
	f5 = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	aH = f5
	goto bx
bq:
	ci = 3
	bp = ac & ci
	cj = bo & ci
	if !(uint32(bp) <= uint32(cj)) {
		aI = -1
		goto p
	}
	if !(uint32(cj) <= uint32(bp)) {
		aI = 1
		goto p
	}
	ck = 3
	cl = int32(uint32(ac) >> (uint(ck) % 32))
	cm = (cl - int32(uint32(bo)>>(uint(ck)%32))) * (1 - bp)
	if cm != 0 {
		aI = cm
		goto p
	}
	ad = cl
	goto br
bn:
	cp = 0 - af
	goto bo
bm:
	cu = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cu {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cu + 1
by:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = be
	cv = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cv {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cv + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bd
	cw = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[184])))
	bu = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[185])))
	gi = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gh, bu, gi)
	a = m.M
	if ah == 0 {
		goto bA
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cx {
		n = ah
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cx + 1
	n = ah
W:
	gm = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[186])))
	gn = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if cB == 0 {
		goto bB
	}
	gp = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, n, cA)
	a = m.M
	o = gp
bC:
	if o != 0 {
		goto bD
	}
	J = n
	K = 0
	L = 184
r:
	e1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e1 {
		av = K
		aw = L
		goto E
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e2
	if e2 != 0 {
		av = K
		aw = L
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	av = K
	aw = L
E:
	if av != 0 {
		e4 = av
		e5 = aw
		goto X
	}
	e3 = m.G1
	Fn14309(m, e3+50902, aw, e3+2550)
	a = m.M
	z = 0
e:
	fe = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fe {
		goto Y
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ff
	if ff != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	aT = c
	ay = z
	goto ba
f:
	fb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fb {
		goto Z
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fc
	if fc != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Z:
	fd = m.G1
	Fn14309(m, fd+50902, N, fd+2550)
	a = m.M
	z = 0
	goto e
s:
	v = d
	N = 184
	goto f
F:
	e6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < e6 {
		goto aa
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = e7
	if e7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aa:
	if X == 0 {
		goto G
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e8 {
		goto G
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e9
	if e9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
G:
	fa = m.G1
	Fn14309(m, fa+50902, bN, fa+2550)
	a = m.M
	z = 0
	goto e
X:
	ax = e4
	X = 0
	bN = e5
	goto F
k:
	eZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eZ {
		goto ab
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e0
	if e0 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ab:
	if U == 0 {
		av = V
		aw = W
		goto E
	}
	J = U
	K = V
	L = W
	goto r
a:
	eY = m.G1
	Fn14309(m, eY+50902, e, eY+2550)
	a = m.M
	z = 0
	goto e
bA:
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy == 0 {
		goto ac
	}
	gj = m.G11
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_GivenExceptionMatches(m, cy, gk)
	a = m.M
	if gl != 0 {
		goto bE
	}
	e = 184
	goto a
ac:
	cz = Fn14315(m, bu)
	a = m.M
	if cz != 0 {
		n = cz
		goto W
	}
	e = 184
	goto a
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
bB:
	gq = m.Env.PyObject_GetAttr(m, n, cA)
	a = m.M
	o = gq
	goto bC
bD:
	cC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cC {
		goto ad
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cD
	if cD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ad:
	gr = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gs = m.G43
	if gr == gs {
		goto bF
	}
	cI = b + 84
	ai = o
	Q = 0
	cJ = -2147483647
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	d = Fn14308(m, ai, cI, cJ)
	a = m.M
	if Q == 0 {
		goto H
	}
	cK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cK {
		goto H
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cL
	if cL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
H:
	cM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cM {
		goto ae
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cN
	if cN != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ae:
	if d != 0 {
		goto bH
	}
	e = 184
	goto a
bF:
	bv = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cE {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cE + 1
bI:
	cF = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cF {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cF + 1
bJ:
	cG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cG {
		goto af
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cH
	if cH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
af:
	cI = b + 80
	ai = bv
	Q = bw
	cJ = 2
	goto bG
bH:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gt = m.G35
	if aj != gt {
		goto bK
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gu = m.G35
	if cO != gu {
		goto bL
	}
	im = *(*float64)(unsafe.Add(a, uint32(d)+8))
	in = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_ne(im, in) != 0 {
		goto c
	}
	f = 1
b:
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < da {
		goto ag
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = db
	if db != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ag:
	if f == 0 {
		goto ah
	}
	dc = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[184])))
	bF = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[187])))
	g9 = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, g8, bF, g9)
	a = m.M
	if al == 0 {
		goto bM
	}
	dd = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dd {
		s = al
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dd + 1
	s = al
ai:
	hd = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[186])))
	he = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(he)+72))
	if dh == 0 {
		goto bN
	}
	hf = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, s, dg)
	a = m.M
	t = hf
bO:
	if t != 0 {
		goto bP
	}
	di = 0
	U = di
	I = s
	V = di
	W = 185
	goto k
c:
	f = 0
	goto b
bQ:
	g6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = base.B2i32(g6-g7 == 0)
	goto b
g:
	if w < 0 {
		goto s
	}
	f = w
	goto b
I:
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	w = bD
	goto g
h:
	r = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if r == 0 {
		goto s
	}
	g1 = m.G31
	if r == g1 {
		goto aj
	}
	g2 = m.G30
	if r == g2 {
		goto aj
	}
	g3 = m.G5
	if r != g3 {
		goto bR
	}
aj:
	g4 = m.G31
	aM = base.B2i32(r == g4)
bS:
	c8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c8 {
		w = aM
		goto g
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c9
	if c9 != 0 {
		w = aM
		goto g
	}
	bD = aM
	bE = r
	goto I
bK:
	gC = m.G36
	if aj != gC {
		goto bT
	}
	if d == c {
		f = 1
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gD = m.G36
	if cT != gD {
		goto bU
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aK != by {
		goto bV
	}
	ak = int32(uint32(aK) >> 3)
bW:
	if ak == 0 {
		f = 1
		goto b
	}
	if ak == 1 {
		goto bQ
	}
	cZ = ak<<2 + 8
	bz = d + cZ
	bA = ak
	bB = c + cZ
bX:
	gE = *(*int32)(unsafe.Add(a, uint32(bz)))
	gF = *(*int32)(unsafe.Add(a, uint32(bB)))
	c0 = gE - gF
	if uint32(bA) < 2 {
		goto bY
	}
	c1 = -4
	if c0 == 0 {
		bz = bz + c1
		bA = bA + -1
		bB = bB + c1
		goto bX
	}
bY:
	f = base.B2i32(c0 == 0)
	goto b
bL:
	gv = m.G36
	if cO != gv {
		goto h
	}
	aB = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bx) {
		goto bZ
	}
	cP = 1
	gw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_ne(aB, base.F64_convert_i32_s(gw*(cP-bx&3))) != 0 {
		goto c
	}
	f = cP
	goto b
bZ:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(aB)<<1) {
		goto c
	}
	cQ = bx & 3
	if base.F64_ge(aB, float64(0)) == 0 {
		goto b0
	}
	if 1 < uint32(cQ) {
		goto c
	}
	if base.F64_lt(aB, float64(1.073741824e+09)) != 0 {
		goto c
	}
b1:
	p = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if p == 0 {
		goto s
	}
	gx = m.G31
	if p == gx {
		goto ak
	}
	gy = m.G30
	if p == gy {
		goto ak
	}
	gz = m.G5
	if p != gz {
		goto b2
	}
ak:
	gA = m.G31
	aJ = base.B2i32(p == gA)
b3:
	cR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cR {
		w = aJ
		goto g
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cS
	if cS == 0 {
		bD = aJ
		bE = p
		goto I
	}
	w = aJ
	goto g
b0:
	if cQ == 0 {
		goto c
	}
	if base.F64_gt(aB, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto b1
b2:
	gB = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	aJ = gB
	goto b3
bT:
	gN = m.G17
	if aj != gN {
		goto b4
	}
	if d != c {
		goto b5
	}
	f = 1
	goto b
bU:
	gG = m.G35
	if cT != gG {
		goto h
	}
	aC = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bC) {
		goto b6
	}
	c2 = 1
	gH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_eq(aC, base.F64_convert_i32_s(gH*(c2-bC&3))) != 0 {
		f = c2
		goto b
	}
	goto c
bV:
	cU = 3
	cV = aK & cU
	if cV != by&cU {
		f = 0
		goto b
	}
	cW = 0
	cX = 3
	cY = int32(uint32(aK) >> (uint(cX) % 32))
	if base.B2i32(cY-int32(uint32(by)>>(uint(cX)%32)) != cW)&base.B2i32(cV != 1) != 0 {
		f = cW
		goto b
	}
	ak = cY
	goto bW
b6:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(aC)<<1) {
		goto c
	}
	c3 = bC & 3
	if base.F64_ge(aC, float64(0)) == 0 {
		goto b7
	}
	if 1 < uint32(c3) {
		goto c
	}
	if base.F64_lt(aC, float64(1.073741824e+09)) != 0 {
		goto c
	}
b8:
	q = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if q == 0 {
		goto s
	}
	gI = m.G31
	if q == gI {
		goto al
	}
	gJ = m.G30
	if q == gJ {
		goto al
	}
	gK = m.G5
	if q != gK {
		goto b9
	}
al:
	gL = m.G31
	aL = base.B2i32(q == gL)
ca:
	c4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c4 {
		w = aL
		goto g
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c5
	if c5 == 0 {
		bD = aL
		bE = q
		goto I
	}
	w = aL
	goto g
b7:
	if c3 == 0 {
		goto c
	}
	if base.F64_gt(aC, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto b8
b9:
	gM = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	aL = gM
	goto ca
b4:
	gR = m.G37
	if aj != gR {
		goto cb
	}
	if d != c {
		goto cc
	}
	f = 1
	goto b
b5:
	gO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gP = m.G17
	if gO != gP {
		goto h
	}
	gQ = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	f = base.B2i32(gQ != 0)
	goto b
cb:
	gW = m.G38
	if aj != gW {
		goto h
	}
	if d != c {
		goto cd
	}
	f = 1
	goto b
cc:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gS = m.G37
	if c6 == gS {
		gT = Fn14385(m, d, c)
		a = m.M
		f = gT
		goto b
	}
	gU = m.G38
	if c6 != gU {
		goto h
	}
	gV = Fn14386(m, d, c)
	a = m.M
	f = gV
	goto b
cd:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gX = m.G38
	if c7 == gX {
		gY = Fn14387(m, d, c)
		a = m.M
		f = gY
		goto b
	}
	gZ = m.G37
	if c7 != gZ {
		goto h
	}
	g0 = Fn14388(m, d, c)
	a = m.M
	f = g0
	goto b
bR:
	g5 = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	aM = g5
	goto bS
ah:
	dD = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[184])))
	bJ = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[185])))
	hp = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, ho, bJ, hp)
	a = m.M
	if an == 0 {
		goto ce
	}
	dE = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dE {
		C = an
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dE + 1
	C = an
am:
	dH = m.Env.PySequence_Contains(m, C, g)
	a = m.M
	if 0 <= dH {
		goto cf
	}
	v = C
	N = 187
	goto f
bM:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto an
	}
	ha = m.G11
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_GivenExceptionMatches(m, de, hb)
	a = m.M
	if hc != 0 {
		goto cg
	}
	e = 185
	goto a
an:
	df = Fn14315(m, bF)
	a = m.M
	if df != 0 {
		s = df
		goto ai
	}
	e = 185
	goto a
cg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bN:
	hg = m.Env.PyObject_GetAttr(m, s, dg)
	a = m.M
	t = hg
	goto bO
bP:
	dj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dj {
		goto ao
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dk
	if dk != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ao:
	hh = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hi = m.G43
	if hh == hi {
		goto ch
	}
	dp = b + 84
	R = 0
	am = t
	dq = -2147483647
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R
	B = Fn14308(m, am, dp, dq)
	a = m.M
	if R == 0 {
		goto J
	}
	dr = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dr {
		goto J
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ds
	if ds != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
J:
	dt = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dt {
		goto ap
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = du
	if du != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ap:
	if B != 0 {
		goto cj
	}
	e = 185
	goto a
ch:
	bG = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dl {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dl + 1
ck:
	dm = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dm {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dm + 1
cl:
	dn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dn {
		goto aq
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = do
	if do != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aq:
	dp = b + 80
	R = bH
	am = bG
	dq = 2
	goto ci
cj:
	dv = 185
	u = m.Env.PyObject_RichCompare(m, B, g, int32(2))
	a = m.M
	if u == 0 {
		v = B
		N = dv
		goto f
	}
	hj = m.G31
	if u == hj {
		goto ar
	}
	hk = m.G30
	if u == hk {
		goto ar
	}
	hl = m.G5
	if u != hl {
		goto cm
	}
ar:
	hm = m.G31
	bI = base.B2i32(u == hm)
cn:
	dw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dw {
		goto as
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dx
	if dx != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
as:
	if bI < 0 {
		v = B
		N = dv
		goto f
	}
	dy = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dy {
		goto at
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dz
	if dz != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
at:
	if bI == 0 {
		goto ah
	}
	dA = m.G5
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < dB {
		z = dA
		goto e
	}
	dC = m.G5
	*(*int32)(unsafe.Add(a, uint32(dC))) = dB + 1
	z = dC
	goto e
cm:
	hn = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	bI = hn
	goto cn
ce:
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF == 0 {
		goto au
	}
	hq = m.G11
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_GivenExceptionMatches(m, dF, hr)
	a = m.M
	if hs != 0 {
		goto co
	}
	e = 187
	goto a
au:
	dG = Fn14315(m, bJ)
	a = m.M
	if dG != 0 {
		C = dG
		goto am
	}
	e = 187
	goto a
co:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
cf:
	dI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dI {
		goto av
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dJ
	if dJ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
av:
	if dH != 1 {
		goto cp
	}
	ht = m.G1
	dK = 189
	aN = m.Env.PyObject_Str(m, g)
	a = m.M
	if aN == 0 {
		e = dK
		goto a
	}
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[188])))
	hv = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	hw = m.G17
	if hv == hw {
		h = aN
		goto cq
	}
	dL = Fn14370(m, aN, hu)
	a = m.M
	if dL == 0 {
		e = dK
		goto a
	}
	h = dL
cq:
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[185])))
	S = Fn14307(m, hy)
	a = m.M
	if S != 0 {
		goto cr
	}
	e4 = h
	e5 = 189
	goto X
cs:
	eJ = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[184])))
	bL = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[185])))
	h5 = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, h4, bL, h5)
	a = m.M
	if at == 0 {
		goto ct
	}
	eK = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eK {
		G = at
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = eK + 1
	G = at
aw:
	h9 = m.Env.PyObject_SetItem(m, G, g, c)
	a = m.M
	if 0 <= h9 {
		goto cu
	}
	v = G
	N = 193
	goto f
ax:
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
	e = eI
	goto a
cp:
	ea = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[184])))
	bK = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[187])))
	hK = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, hJ, bK, hK)
	a = m.M
	if aq == 0 {
		goto cv
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eb {
		E = aq
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = eb + 1
	E = aq
ay:
	ee = m.Env.PySequence_Contains(m, E, c)
	a = m.M
	if 0 <= ee {
		goto cw
	}
	v = E
	N = 190
	goto f
cr:
	dM = 0
	D = Fn14389(m, S, g)
	a = m.M
	if D == 0 {
		U = dM
		I = S
		V = h
		W = 189
		goto k
	}
	dN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dN {
		goto az
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dO
	if dO != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
az:
	hz = m.G1
	dP = 189
	aO = m.Env.PyObject_Str(m, D)
	a = m.M
	if aO == 0 {
		ax = h
		X = D
		bN = dP
		goto F
	}
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[188])))
	hB = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	hC = m.G17
	if hB == hC {
		x = aO
		goto cx
	}
	dQ = Fn14370(m, aO, hA)
	a = m.M
	if dQ == 0 {
		ax = h
		X = D
		bN = dP
		goto F
	}
	x = dQ
cx:
	dR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dR {
		goto aA
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dS
	if dS != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aA:
	dT = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hE
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	dU = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	hF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	hG = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dW = 25
	dX = 31
	dY = 2
	dZ = 7
	ao = Fn14371(m, b+80, 4, hF+hG+37, dV<<(uint(dW)%32)>>(uint(dX)%32)+int32(uint32(dV)>>(uint(dY)%32))&dZ|(dU<<(uint(dW)%32)>>(uint(dX)%32)+int32(uint32(dU)>>(uint(dY)%32))&dZ))
	a = m.M
	if ao == 0 {
		U = dM
		I = x
		V = h
		W = 188
		goto k
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d0 {
		goto aB
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d1
	if d1 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aB:
	d2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d2 {
		goto aC
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d3
	if d3 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	hH = m.G25
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	ap = Fn14308(m, hI, b+76, -2147483647)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d4 {
		goto aD
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = d5
	if d5 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aD:
	d6 = 188
	if ap == 0 {
		e = d6
		goto a
	}
	Fn14350(m, ap, 0)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d7 {
		e = d6
		goto a
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = d8
	d9 = 188
	if d8 == 0 {
		eH = ap
		eI = d9
		goto ax
	}
	e = d9
	goto a
cv:
	ec = m.Env.PyErr_Occurred(m)
	a = m.M
	if ec == 0 {
		goto aE
	}
	hL = m.G11
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.Env.PyErr_GivenExceptionMatches(m, ec, hM)
	a = m.M
	if hN != 0 {
		goto cy
	}
	e = 190
	goto a
aE:
	ed = Fn14315(m, bK)
	a = m.M
	if ed != 0 {
		E = ed
		goto ay
	}
	e = 190
	goto a
cy:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
cw:
	ef = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ef {
		goto aF
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eg
	if eg != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aF:
	if ee != 1 {
		goto cs
	}
	hO = m.G1
	eh = 192
	aP = m.Env.PyObject_Str(m, c)
	a = m.M
	if aP == 0 {
		e = eh
		goto a
	}
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[188])))
	hQ = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	hR = m.G17
	if hQ == hR {
		i = aP
		goto cz
	}
	ei = Fn14370(m, aP, hP)
	a = m.M
	if ei == 0 {
		e = eh
		goto a
	}
	i = ei
cz:
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[187])))
	T = Fn14307(m, hT)
	a = m.M
	if T == 0 {
		J = i
		K = 0
		L = 192
		goto r
	}
	ej = 0
	F = Fn14389(m, T, c)
	a = m.M
	if F == 0 {
		U = i
		I = T
		V = ej
		W = 192
		goto k
	}
	ek = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ek {
		goto aG
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = el
	if el != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aG:
	hU = m.G1
	em = 192
	aQ = m.Env.PyObject_Str(m, F)
	a = m.M
	if aQ == 0 {
		J = i
		K = F
		L = em
		goto r
	}
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[188])))
	hW = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	hX = m.G17
	if hW == hX {
		y = aQ
		goto aH
	}
	en = Fn14370(m, aQ, hV)
	a = m.M
	if en != 0 {
		y = en
		goto aH
	}
	J = i
	K = F
	L = em
	goto r
aH:
	eo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eo {
		goto aI
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ep
	if ep != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aI:
	eq = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hZ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	er = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	h0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	h1 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	es = *(*int32)(unsafe.Add(a, uint32(y)+16))
	et = 25
	eu = 31
	ev = 2
	ew = 7
	ar = Fn14371(m, b+80, 4, h0+h1+32, es<<(uint(et)%32)>>(uint(eu)%32)+int32(uint32(es)>>(uint(ev)%32))&ew|(er<<(uint(et)%32)>>(uint(eu)%32)+int32(uint32(er)>>(uint(ev)%32))&ew))
	a = m.M
	if ar == 0 {
		U = i
		I = y
		V = ej
		W = 191
		goto k
	}
	ex = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ex {
		goto aJ
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ey
	if ey != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aJ:
	ez = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ez {
		goto aK
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eA
	if eA != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	h2 = m.G25
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	as = Fn14308(m, h3, b+76, -2147483647)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eB {
		goto aL
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eC
	if eC != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aL:
	eD = 191
	if as == 0 {
		e = eD
		goto a
	}
	Fn14350(m, as, 0)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eE {
		e = eD
		goto a
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eF
	eG = 191
	if eF != 0 {
		e = eG
		goto a
	}
	eH = as
	eI = eG
	goto ax
ct:
	eL = m.Env.PyErr_Occurred(m)
	a = m.M
	if eL == 0 {
		goto aM
	}
	h6 = m.G11
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = m.Env.PyErr_GivenExceptionMatches(m, eL, h7)
	a = m.M
	if h8 != 0 {
		goto cA
	}
	e = 193
	goto a
aM:
	eM = Fn14315(m, bL)
	a = m.M
	if eM != 0 {
		G = eM
		goto aw
	}
	e = 193
	goto a
cA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aM
cu:
	eN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eN {
		goto aN
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eO
	if eO != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aN:
	eP = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[184])))
	bM = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[187])))
	ib = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, ia, bM, ib)
	a = m.M
	if au == 0 {
		goto cB
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eQ {
		H = au
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = eQ + 1
	H = au
aO:
	ig = m.Env.PyObject_SetItem(m, H, c, g)
	a = m.M
	if 0 <= ig {
		goto cC
	}
	v = H
	N = 194
	goto f
cB:
	eR = m.Env.PyErr_Occurred(m)
	a = m.M
	if eR == 0 {
		goto aP
	}
	ic = m.G11
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_GivenExceptionMatches(m, eR, id)
	a = m.M
	if ie != 0 {
		goto cD
	}
	e = 194
	goto a
aP:
	eS = Fn14315(m, bM)
	a = m.M
	if eS != 0 {
		H = eS
		goto aO
	}
	e = 194
	goto a
cD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aP
cC:
	eT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eT {
		goto aQ
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eU
	if eU != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aQ:
	eV = m.G5
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < eW {
		z = eV
		goto e
	}
	eX = m.G5
	*(*int32)(unsafe.Add(a, uint32(eX))) = eW + 1
	z = eX
	goto e
}
