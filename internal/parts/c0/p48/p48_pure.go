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
	Fn238(m, bc+114404, d, bc+3037)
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
	m.Env.PyErr_SetString(m, em, ek+124616)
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
	bj = m.Env.PyImport_AddModuleRef(m, bi+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[2]))) = bj
	if bj == 0 {
		c = aF
		d = 1
		goto a
	}
	bk = m.G1
	bl = m.Env.PyImport_AddModuleRef(m, bk+79762)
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
	ep = m.Env.PyObject_SetAttrString(m, en, aG+106005, eo)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aI + 114409
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aI + 61814
	bo = b + 48
	er = m.Env.PyOS_snprintf(m, bo, int32(200), aI+92658, b+bn)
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
	bu = m.Env.PyBytes_FromStringAndSize(m, bt+125401, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[5]))) = bu
	if bu == 0 {
		c = bs
		d = 1
		goto a
	}
	bv = 0
	bw = m.G1
	bx = m.Env.PyUnicode_FromStringAndSize(m, bw+125401, bv)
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
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu+127360+aL))))
	z = bz
	au = ev | 65280
	w = aL + 1
aq:
	if au&1 == 0 {
		goto ar
	}
	ew = m.G1
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(ew+127360+w))))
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
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(eB+127104+ay))))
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
	bC = ey + 127360 + w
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
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(ez+127360+w+2))))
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
	m.Env.PyErr_SetString(m, im, ik+90949)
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
	eK = *(*int32)(unsafe.Add(a, uint32(eJ+912148+aT)))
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
	eN = int32(*(*int8)(unsafe.Add(a, uint32(eM+128024+aD))))
	bR = eN
aD:
	eQ = m.G1
	bS = m.Env.PyLong_FromLong(m, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eQ+912148+aC+484))) = bS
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
	bW = Fn228(m, 0, bV+654544, ac)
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
	e3 = m.Env.PyDict_GetItemString(m, aV, e2+114409)
	a = m.M
	if e3 != 0 {
		goto aJ
	}
	b0 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[0])))
	e5 = m.Env.PyDict_SetItemString(m, aV, b0+114409, e4)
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
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[18]))) = l + 912540
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[19]))) = l + 912520
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[20]))) = l + 912496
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
	*(*int32)(unsafe.Add(a, uint32(eE+912148+ay+156))) = aA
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
	eP = *(*int32)(unsafe.Add(a, uint32(eO+128048+aC+32)))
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
	q = Fn235(m, ad+654480, f9, ga, gb, gc)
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
	r = Fn235(m, ae+654496, gj, gk, gl, gm)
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
	s = Fn235(m, af+654512, gu, gv, gw, gx)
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
	t = Fn235(m, ag+654528, gE, gF, gG, gH)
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
	m.Env.PyErr_SetString(m, iu, is+114404)
	a = m.M
	goto c
al:
	eh = 0
	goto am
}
func Fn754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ay + 51690
	gR = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aV
	}
	cQ = ay + 6360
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
	cS = ay + 30796
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cS
	gS = m.G10
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, ay+124823, b)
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
	Fn389(m, cV+51671, 3257, cV+2451)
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
	Fn389(m, gv+51671, gt, gv+2451)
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
	bx = Fn400(m, a3, c2, c3)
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
	cX = Fn411(m, b1)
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
	gF = Fn526(m, l3, l1+l2<<2, b+64, bX, b+56, l2, bU, gE+51690, bX)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bt + 51690
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bt + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bt + 125401
	gJ = m.G10
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = m.Env.PyErr_Format(m, gK, bt+124823, b+32)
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
	cQ = ay + 7330
	goto aW
aX:
	cR = 1
	goto aY
aZ:
	cS = ay + 125401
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
	Fn389(m, f9+51671, aR, f9+2451)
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
	Fn389(m, fQ+51671, s, fQ+2451)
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
	y = Fn400(m, bh, fh, fg)
	a = m.M
	Fn369(m, ct)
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
	du = Fn411(m, b5)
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
	dB = Fn424(m, hs)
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
	aA = Fn383(m, hA)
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
	dI = Fn411(m, b6)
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
	dK = Fn393(m, j, aA)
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
	dO = Fn383(m, hC)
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
	dS = Fn548(m, ao, hI, 1)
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
	a8 = Fn383(m, hK)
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
	W = Fn383(m, hO)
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
	f = Fn400(m, a9, d8, d9)
	a = m.M
	Fn369(m, ca)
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
	aD = Fn395(m, i, aC, em)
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
	cd = Fn549(m, aD, h6, 2, ep)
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
	es = Fn383(m, h8)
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
	d = Fn400(m, ap, bB, bA)
	a = m.M
	Fn369(m, bd)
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
	x = Fn383(m, iB)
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
	Fn369(m, cf)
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
	ie = Fn598(m, d)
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
	ck = Fn549(m, k, ix, 3, 1)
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
	aH = Fn678(m, aG, i)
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
	aI = Fn394(m, aH, il, 1, 0)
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
	aK = Fn570(m, iq, aJ, 5)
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
	eZ = Fn383(m, iz)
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
	P = Fn615(m, d, iD)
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
	iK = Fn598(m, d)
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
	bi = Fn383(m, iU)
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
func Fn790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 104311
	gc = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto as
	}
	cF = R + 6360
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
	cH = R + 30796
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cH
	gd = m.G10
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_Format(m, ge, R+124823, b)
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
	Fn389(m, cL+100271, 3969, cL+2451)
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
	Fn389(m, fh+100271, f, fh+2451)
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
	aa = *(*int32)(unsafe.Add(a, uint32(cD+916500+cE<<2)+uint32(_consts[119])))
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
	fu = Fn526(m, l3, l1+l2<<2, b+176, aD, b+224, l2, as, ft+104311, aD)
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
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ai + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ai + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ai + 125401
	fO = m.G10
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_Format(m, fP, ai+124823, b+144)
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
	cF = R + 7330
	goto at
au:
	cG = 1
	goto av
aw:
	cH = R + 125401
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
	cZ = Fn411(m, ba)
	a = m.M
	if cZ != 0 {
		s = cZ
		goto H
	}
bK:
	gq = m.G15
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = Fn388(m, S, gr)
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
	Fn392(m, S, B, A, C)
	a = m.M
	gt = m.G5
	if l != gt {
		bc = bb
		goto I
	}
	c2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c2 + 93625
	gu = m.G27
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_Format(m, gv, c2+11197, b+32)
	a = m.M
	f = 3979
	g = d
	h = 0
	goto a
bL:
	Fn392(m, S, B, A, C)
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
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = di + 93625
		gH = m.G27
		gI = *(*int32)(unsafe.Add(a, uint32(gH)))
		gJ = m.Env.PyErr_Format(m, gI, di+11197, b+48)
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
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = dr + 93625
		gT = m.G27
		gU = *(*int32)(unsafe.Add(a, uint32(gT)))
		gV = m.Env.PyErr_Format(m, gU, dr+11197, b+64)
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
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = dA + 93625
		g5 = m.G27
		g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
		g7 = m.Env.PyErr_Format(m, g6, dA+11197, b+80)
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
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = dJ + 93625
		hh = m.G27
		hi = *(*int32)(unsafe.Add(a, uint32(hh)))
		hj = m.Env.PyErr_Format(m, hi, dJ+11197, b+96)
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
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = dS + 93625
		ht = m.G27
		hu = *(*int32)(unsafe.Add(a, uint32(ht)))
		hv = m.Env.PyErr_Format(m, hu, dS+11197, b+112)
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
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d8 + 93625
	hO = m.G27
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_Format(m, hP, d8+11197, b+128)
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
	ad = Fn383(m, ik)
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
	T = Fn383(m, h5)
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
	U = Fn592(m, T, h6, 0)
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
	V = Fn791(m, d, U)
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
	G = Fn792(m, V)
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
	W = Fn383(m, iy)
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
	X = Fn592(m, W, iz, 0)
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
	Y = Fn793(m, d, X)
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
	J = Fn792(m, Y)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH + 112386
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aH + 30796
	e5 = m.G10
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, aH+124823, b+32)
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
	Fn1374(m, e0+112331, 307, e0+2848)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aZ + 112386
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aZ + 30796
	hM = m.G10
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_Format(m, hN, aZ+124823, b+64)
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
	e9 = Fn1500(m, l3, bw, b+96, a7, b+112, l2, aG, e8+112386, a7)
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
	e4 = Fn1500(m, l3, bw, b+96, a4, b+112, l2, aG, e3+112386, a4)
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
	Fn1374(m, eR+112331, aC, eR+2848)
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
	bJ = Fn1377(m, bb)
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
	Fn1343(m, aS)
	a = m.M
	Fn1343(m, aT)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = cM + 25667
	gk = m.G4
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_Format(m, gl, cM+125044, b)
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
	an = Fn1366(m, gy, b+100, -2147483647)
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
	Fn1343(m, S)
	a = m.M
	Fn1343(m, T)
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
	Fn1343(m, gL)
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
	Fn1343(m, aQ)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn1343(m, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bn
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bo
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[142])))
	ao = Fn1366(m, gQ, b+100, -2147483647)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = da + 25667
	gG = m.G4
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = m.Env.PyErr_Format(m, gH, da+125044, b+16)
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
	Fn1343(m, aP)
	a = m.M
	Fn1343(m, aQ)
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
func Fn1696(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn1654(m, b, l1, l2)
	a = m.M
	return c
}
func Fn3803(m *base.Module, l0 int32) int32 {
	a := m.M
	var fn, d, fo, bp, fp, fq, fr, bq, br, aB, aN, bs, bt, bu, bv, bw int32
	var bx, aO, fs, ft, fu, fv, aP, by, aQ, bz, fw, bA, aR, fx, bB, fy int32
	var bC, bD, bE, bF, bG, bH, bI, aS, w, al, bJ, bK, aT, fz, fA, L int32
	var aC, F, fB, fC, bL, bM, fD, bN, bO, aU, am, fE, fF, aV, aD, aW int32
	var aX, aE, aF, aY, aG, aZ, a0, fG, fH, bP, bQ, aH, fI, aI, bR, bS int32
	var fJ, bT, bU, fK, a1, bV, fL, bW, fM, bX, bY, bZ, a2, a3, fN, fO int32
	var fP, b0, an, fQ, b1, fR, b2, b3, fS, b4, fT, fU, b5, ao, b6, b7 int32
	var b8, b9, fV, fW, a4, fX, fY, fZ, ca, cb, cc, cd, ce, cf, cg, f0 int32
	var f1, f2, f3, f4, a5, f5, f6, f7, f8, a6, f9, ga, ch, gb, gc, A int32
	var a7, gd, ge, gf, gg, gh, gi, gj, gk, aJ, gl, gm, a8, ap, gn, t int32
	var aK, ci, cj, ck, B, cl, N, cm, gp, gq, gr, cn, co, O, cp, gs int32
	var gt, gu, cq, cr, P, cs, gv, gw, gx, ct, cu, Q, cv, gy, gz, gA int32
	var cw, cx, cy, cz, cA, gB, a9, gC, G, cB, gD, cC, R, cD, gE, gF int32
	var gG, cE, cF, cG, cH, cI, gH, ba, gI, H, cJ, gJ, cK, S, cL, gK int32
	var gL, gM, cM, cN, cO, cP, bb, gN, bc, gO, x, bd, cQ, cR, T, cS int32
	var U, cT, gP, gQ, gR, cU, cV, V, cW, gS, gT, gU, cX, cY, W, cZ int32
	var gV, gW, gX, c0, c1, c2, c3, aq, gY, gZ, g0, g1, be, g2, u, aL int32
	var c4, c5, c6, C, c7, X, c8, g3, g4, g5, c9, da, Y, db, g6, g7 int32
	var g8, dc, dd, Z, de, g9, ha, hb, df, dg, aa, dh, hc, hd, he, di int32
	var dj, dk, dl, bf, hf, hg, hh, I, dm, hi, dn, ab, do, hj, hk, hl int32
	var dp, dq, dr, ds, bg, hm, hn, dt, ho, J, du, hp, dv, ac, dw, hq int32
	var hr, hs, dx, dy, dz, dA, bh, ht, hu, dB, hv, K, dC, hw, dD, ad int32
	var dE, hx, hy, hz, dF, dG, dH, dI, hA, hB, D, bi, hC, hD, ae, hE int32
	var af, dJ, dK, E, dL, dM, dN, dO, dP, hF, hG, ag, hH, ah, dQ, dR int32
	var ai, dS, dT, dU, dV, dW, hI, hJ, hK, dX, dY, b, q, dZ, hL, hM int32
	var hN, d0, hO, hP, hQ, d1, hR, hS, hT, d2, hU, hV, hW, d3, hX, hY int32
	var hZ, d4, h0, h1, h2, d5, h3, h4, h5, d6, h6, h7, h8, d7, h9, ia int32
	var ib, d8, ic, id, ie, d9, ig, ih, ii, ea, ij, ik, il, eb, im, in int32
	var io, ec, ip, iq, ir, ed, is, it, iu, ee, iv, iw, ix, ef, iy, iz int32
	var iA, ar, iB, eg, iC, iD, iE, v, iF, as, iG, iH, eh, ei, iI, iJ int32
	var ej, iK, iL, iM, ek, iN, iO, at, el, em, iP, iQ, iR, en, eo, c int32
	var ep, r, eq, iS, iT, iU, er, es, iV, iW, iX, et, eu, iY, iZ, i0 int32
	var ev, ew, i1, i2, i3, ex, ey, i4, i5, i6, ez, eA, i7, i8, i9, eB int32
	var eC, ja, jb, jc, eD, eE, jd, je, jf, eF, eG, jg, jh, ji, eH, eI int32
	var jj, jk, jl, eJ, eK, jm, jn, jo, eL, eM, jp, jq, jr, eN, eO, js int32
	var jt, ju, eP, eQ, jv, jw, jx, eR, eS, jy, jz, jA, eT, au, jB, jC int32
	var jD, jE, s, jF, aj, jG, jH, eU, jI, jJ, eV, jK, jL, jM, eW, jN int32
	var jO, jP, eX, jQ, jR, av, eY, jS, jT, jU, eZ, e0, ak, e1, jV, jW int32
	var jX, e2, e3, y, z, n, o, p, h, i, j, g, e4, e5, aw, ax int32
	var ay, e6, e7, az, aA, k, l, e8, e9, fa, bj, bk, fb, fc, jY, jZ int32
	var j0, bl, bm, fd, fe, ff, fg, fh, e, f, j1, fi, j2, j3, bn, fj int32
	var aM, j4, fk, fl, j5, j6, j7, j8, j9, ka, fm, bo int32
	var kb, kc int64
	_, _, _ = fw, iF, jF
	fn = m.G0
	d = fn - 256
	m.G0 = d
	fo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[144])))
	if bp == 0 {
		goto ab
	}
	if bp != l0 {
		goto ac
	}
	bo = 0
m:
	m.G0 = d + 256
	return bo
ab:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bq {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bq + 1
ad:
	br = m.G1
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[144]))) = l0
	aB = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[145]))) = aB
	aN = 0
	if aB != 0 {
		goto ae
	}
	e = aN
	f = 1
a:
	j1 = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[144])))
	if fi == 0 {
		goto af
	}
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[145])))
	if e^1|base.B2i32(j3 == 0) != 0 {
		aM = fi
		goto ag
	}
	bn = m.G1
	Fn3821(m, bn+27881, f, bn+1858)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[144])))
	if fj == 0 {
		goto g
	}
	aM = fj
ag:
	j4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[144]))) = 0
	fk = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fk {
		goto g
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fl
	if fl != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
g:
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[144])))
	if ka != 0 {
		goto ah
	}
	fm = -1
ai:
	bo = fm
	goto m
ac:
	fp = m.G1
	fq = m.G6
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	m.Env.PyErr_SetString(m, fr, fp+121727)
	a = m.M
	bo = -1
	goto m
ae:
	bs = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bs {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bs + 1
aj:
	bt = m.G1
	bu = m.Env.PyImport_AddModuleRef(m, bt+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[146]))) = bu
	if bu == 0 {
		e = aN
		f = 1
		goto a
	}
	bv = m.G1
	bw = m.Env.PyImport_AddModuleRef(m, bv+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[147]))) = bw
	if bw == 0 {
		e = aN
		f = 1
		goto a
	}
	bx = 0
	aO = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[144])))
	ft = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[146])))
	fu = m.Env.PyObject_SetAttrString(m, fs, aO+106005, ft)
	a = m.M
	if !(bx <= fu) {
		e = bx
		f = 1
		goto a
	}
	fv = m.G7
	aP = *(*int32)(unsafe.Add(a, uint32(fv)))
	if aP&-65536 == 51314688 {
		goto ak
	}
	by = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(aP) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(aP)>>(uint(by)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aQ + 27886
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aQ + 61814
	bz = d + 48
	fw = m.Env.PyOS_snprintf(m, bz, int32(200), aQ+92658, d+by)
	a = m.M
	bA = 1
	aR = 0
	fx = m.Env.PyErr_WarnEx(m, aR, bz, bA)
	a = m.M
	if fx < aR {
		e = aR
		f = bA
		goto a
	}
ak:
	bB = 0
	fy = m.G1
	bC = m.Env.PyTuple_New(m, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[148]))) = bC
	if bC == 0 {
		e = bB
		f = 1
		goto a
	}
	bD = 0
	bE = m.G1
	bF = m.Env.PyBytes_FromStringAndSize(m, bE+125401, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[149]))) = bF
	if bF == 0 {
		e = bD
		f = 1
		goto a
	}
	bG = 0
	bH = m.G1
	bI = m.Env.PyUnicode_FromStringAndSize(m, bH+125401, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[150]))) = bI
	if bI == 0 {
		e = bG
		f = 1
		goto a
	}
	aS = 0
	w = m.Env.PyBytes_FromStringAndSize(m, aS, int32(1305))
	a = m.M
	if w == aS {
		e = aS
		f = 1
		goto a
	}
	al = w + 16
	bJ = 0
	bK = bJ
	aT = bJ
al:
	fz = m.G1
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(fz+327808+aT))))
	L = bK
	aC = fA | 65280
	F = aT + 1
am:
	if aC&1 == 0 {
		goto an
	}
	fB = m.G1
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(fB+327808+F))))
	*(*uint8)(unsafe.Add(a, uint32(al+L))) = uint8(fC)
	bL = 1
	aE = L + bL
	aF = F + bL
ao:
	if 1305 <= uint32(aE) {
		goto ap
	}
	if aC&512 == 0 {
		bK = aE
		aT = aF
		goto al
	}
	L = aE
	aC = int32(uint32(aC) >> 1)
	F = aF
	goto am
ap:
	if aF != 904 {
		goto aq
	}
	aY = 0
	aG = aY
	aZ = aY
	a0 = aY
ar:
	fG = m.G1
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(fG+327360+aG))))
	bP = fH & 63
	bQ = 0
	aH = m.Env.PyUnicode_DecodeUTF8(m, al+aZ, bP, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aH
	if aH == bQ {
		aI = aH
		goto n
	}
	if uint32(a0) < 21 {
		aI = aH
		goto n
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aI = fI
n:
	if aI != 0 {
		goto as
	}
	bR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bR {
		goto o
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bS
	if bS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	fh = 1
at:
	e = 0
	f = fh
	goto a
an:
	bM = F + 2
	fD = m.G1
	bN = fD + 327808 + F
	bO = int32(*(*int8)(unsafe.Add(a, uint32(bN))))
	aU = bO & 255
	am = int32(*(*uint8)(unsafe.Add(a, uint32(bN+1))))
	if bO <= -1 {
		goto au
	}
	aV = bM
	aD = am
	aW = aU
p:
	aX = aD + 3
	if aX == 0 {
		goto av
	}
	base.MemoryCopy(m, al+L, al+(L-(aW+aD))+-3, aX)
av:
	aE = aX + L
	aF = aV
	goto ao
au:
	if !(base.I32_extend8_s(am) < 0) {
		aV = bM
		aD = am & 31
		aW = am<<2&384 + aU
		goto p
	}
	fE = m.G1
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(fE+327808+F+2))))
	aV = F + 3
	aD = fF
	aW = am<<7&16256 + aU
	goto p
q:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	e = ff
	f = fg
	goto a
aq:
	jY = m.G1
	jZ = m.G6
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	m.Env.PyErr_SetString(m, j0, jY+90949)
	a = m.M
	bl = 1
	bm = 0
	fd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fd {
		e = bm
		f = bl
		goto a
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fe
	if fe != 0 {
		e = bm
		f = bl
		goto a
	}
	ff = bm
	fg = bl
	goto q
aw:
	fK = m.G1
	a1 = al + bT
	bV = m.Env.PyBytes_FromStringAndSize(m, a1, int32(83))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[151]))) = bV
	if bV == 0 {
		goto i
	}
	fL = m.G1
	bW = m.Env.PyBytes_FromStringAndSize(m, a1+83, int32(73))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[152]))) = bW
	if bW == 0 {
		goto i
	}
	fM = m.G1
	bX = m.Env.PyBytes_FromStringAndSize(m, a1+156, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[153]))) = bX
	if bX == 0 {
		goto i
	}
	bY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bY {
		goto r
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bZ
	if bZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	a2 = 144
ax:
	a3 = 1
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN+945044+a2)))
	fP = m.Env.PyObject_Hash(m, fO)
	a = m.M
	if fP == -1 {
		fh = a3
		goto at
	}
	b0 = a2 + 4
	if b0 != 600 {
		a2 = b0
		goto ax
	}
	an = 0
	fQ = m.G1
	b1 = m.Env.PyLong_FromLong(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[154]))) = b1
	if b1 == an {
		e = an
		f = a3
		goto a
	}
	fR = m.G1
	b2 = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[155]))) = b2
	if b2 == 0 {
		e = an
		f = a3
		goto a
	}
	b3 = 1
	fS = m.G1
	b4 = m.Env.PyLong_FromLong(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[156]))) = b4
	if b4 == 0 {
		e = an
		f = b3
		goto a
	}
	fT = m.Env.PyErr_Occurred(m)
	a = m.M
	if fT != 0 {
		goto e
	}
	fU = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = fU
	b5 = 1
	ao = m.Env.PyTuple_Pack(m, b5, d)
	a = m.M
	if ao == 0 {
		goto ay
	}
	b6 = m.G1
	b7 = Fn3804(m, 0, b6+721920, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[157]))) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < b8 {
		a4 = b7
		goto az
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = b9
	if b9 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aA:
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[157])))
	a4 = fW
az:
	if a4 != 0 {
		ca = a4
		goto s
	}
ay:
	fX = m.Env.PyErr_Occurred(m)
	a = m.M
	if fX == 0 {
		goto aB
	}
	e = b5
	f = 1
	goto a
as:
	fJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(fJ+945044+aG+144))) = aI
	bT = aZ + bP
	bU = a0 + 1
	if bU != 111 {
		aG = aG + 4
		aZ = bT
		a0 = bU
		goto ar
	}
	goto aw
i:
	bj = 1
	bk = 0
	fb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fb {
		e = bk
		f = bj
		goto a
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fc
	if fc == 0 {
		ff = bk
		fg = bj
		goto q
	}
	e = bk
	f = bj
	goto a
e:
	fa = 1
	e = fa
	f = fa
	goto a
s:
	cb = m.G1
	cc = 0
	cd = Fn3804(m, ca, cb+722008, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[158]))) = cd
	if cd == cc {
		goto aC
	}
	ce = m.G1
	cf = 0
	cg = Fn3804(m, cf, ce+722028, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[159]))) = cg
	if cg != 0 {
		goto aD
	}
aC:
	f0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f0 != 0 {
		goto e
	}
aD:
	f1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f1 != 0 {
		goto e
	}
	f2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f2 != 0 {
		goto e
	}
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[160])))
	if f4 == 0 {
		goto aE
	}
	a5 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[144])))
	f6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[161])))
	f7 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[162])))
	f8 = m.Env.PyObject_SetAttr(m, f5, f6, f7)
	a = m.M
	if f8 < 0 {
		goto e
	}
aE:
	a6 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if a6 == 0 {
		goto e
	}
	f9 = m.G1
	ga = m.Env.PyDict_GetItemString(m, a6, f9+27886)
	a = m.M
	if ga != 0 {
		goto aF
	}
	ch = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[144])))
	gc = m.Env.PyDict_SetItemString(m, a6, ch+27886, gb)
	a = m.M
	if gc < 0 {
		goto e
	}
aF:
	A = m.G1
	a7 = m.G9
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[163]))) = a7
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[164]))) = a7
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[165]))) = a7
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[166]))) = A + 945620
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[167]))) = A + 945528
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[168]))) = A + 945500
	gd = Fn3805(m)
	a = m.M
	if gd < 0 {
		goto e
	}
	ge = Fn3806(m)
	a = m.M
	if ge < 0 {
		goto e
	}
	gf = Fn3807(m)
	a = m.M
	if gf < 0 {
		goto e
	}
	gg = Fn3808(m)
	a = m.M
	if gg < 0 {
		goto e
	}
	gh = Fn3809(m)
	a = m.M
	if gh < 0 {
		goto e
	}
	gi = Fn3810(m)
	a = m.M
	if gi < 0 {
		goto e
	}
	gj = Fn3811(m)
	a = m.M
	if gj < 0 {
		goto e
	}
	gk = Fn3812(m)
	a = m.M
	if gk < 0 {
		goto e
	}
	aJ = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gl
	kb = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = kb
	gm = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = gm
	a8 = 0
	ap = 1
	gn = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[172])))
	t = Fn3813(m, gn, d+48, 4, a8, a8)
	a = m.M
	if t != 0 {
		goto aG
	}
	e = ap
	f = 3
	goto a
aB:
	fY = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[157])))
	ca = fZ
	goto s
aG:
	aK = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[171])))
	cj = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[173])))
	ck = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[170])))
	B = 3
	cl = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[169])))
	N = Fn3814(m, t, cl)
	a = m.M
	if N == 0 {
		n = B
		o = a8
		p = t
		goto c
	}
	cm = 0
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[145])))
	gr = m.Env.PyDict_SetItem(m, gq, cl, N)
	a = m.M
	if gr < cm {
		h = B
		i = N
		j = cm
		g = t
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cn {
		goto t
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = co
	if co != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
t:
	O = Fn3814(m, t, ck)
	a = m.M
	if O == 0 {
		y = B
		z = t
		goto f
	}
	cp = 0
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[145])))
	gu = m.Env.PyDict_SetItem(m, gt, ck, O)
	a = m.M
	if gu < cp {
		h = B
		i = O
		j = cp
		g = t
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cq {
		goto u
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cr
	if cr != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
u:
	P = Fn3814(m, t, cj)
	a = m.M
	if P == 0 {
		y = B
		z = t
		goto f
	}
	cs = 0
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[145])))
	gx = m.Env.PyDict_SetItem(m, gw, cj, P)
	a = m.M
	if gx < cs {
		h = B
		i = P
		j = cs
		g = t
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ct {
		goto v
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cu
	if cu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
v:
	Q = Fn3814(m, t, ci)
	a = m.M
	if Q == 0 {
		y = B
		z = t
		goto f
	}
	cv = 0
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[145])))
	gA = m.Env.PyDict_SetItem(m, gz, ci, Q)
	a = m.M
	if gA < cv {
		h = B
		i = Q
		j = cv
		g = t
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cw {
		goto w
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cx
	if cx != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	cy = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cy {
		goto x
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cz
	if cz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	cA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gB
	a9 = 0
	gC = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[175])))
	G = Fn3813(m, gC, d+48, 1, a9, a9)
	a = m.M
	if G != 0 {
		goto aH
	}
	e = 1
	f = 4
	goto a
d:
	e8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e8 {
		e = ap
		f = k
		goto a
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = e9
	if e9 != 0 {
		e = ap
		f = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = ap
	f = k
	goto a
h:
	if aA == 0 {
		e = ap
		f = az
		goto a
	}
	k = az
	l = aA
	goto d
j:
	e6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < e6 {
		az = aw
		aA = ay
		goto h
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = e7
	if e7 != 0 {
		az = aw
		aA = ay
		goto h
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	az = aw
	aA = ay
	goto h
b:
	e4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e4 {
		goto y
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e5
	if e5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if i == 0 {
		az = h
		aA = j
		goto h
	}
	aw = h
	ax = i
	ay = j
	goto j
c:
	h = n
	i = 0
	j = o
	g = p
	goto b
f:
	n = y
	o = 0
	p = z
	goto c
aH:
	cB = 4
	gD = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[174])))
	R = Fn3814(m, G, cC)
	a = m.M
	if R == 0 {
		n = cB
		o = a9
		p = G
		goto c
	}
	cD = 0
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[145])))
	gG = m.Env.PyDict_SetItem(m, gF, cC, R)
	a = m.M
	if gG < cD {
		h = cB
		i = R
		j = cD
		g = G
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cE {
		goto z
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cF
	if cF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
z:
	cG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cG {
		goto A
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cH
	if cH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	cI = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gH
	ba = 0
	gI = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[177])))
	H = Fn3813(m, gI, d+48, 1, ba, ba)
	a = m.M
	if H == 0 {
		e = 1
		f = 5
		goto a
	}
	cJ = 5
	gJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[176])))
	S = Fn3814(m, H, cK)
	a = m.M
	if S == 0 {
		n = cJ
		o = ba
		p = H
		goto c
	}
	cL = 0
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[145])))
	gM = m.Env.PyDict_SetItem(m, gL, cK, S)
	a = m.M
	if gM < cL {
		h = cJ
		i = S
		j = cL
		g = H
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cM {
		goto B
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cN
	if cN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
B:
	cO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cO {
		goto C
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cP
	if cP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
C:
	bb = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gN
	kc = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = kc
	bc = 0
	gO = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[180])))
	x = Fn3813(m, gO, d+48, 3, bc, bc)
	a = m.M
	if x == 0 {
		e = 1
		f = 6
		goto a
	}
	bd = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[181])))
	cR = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[179])))
	T = 6
	cS = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[178])))
	U = Fn3814(m, x, cS)
	a = m.M
	if U == 0 {
		n = T
		o = bc
		p = x
		goto c
	}
	cT = 0
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[145])))
	gR = m.Env.PyDict_SetItem(m, gQ, cS, U)
	a = m.M
	if gR < cT {
		h = T
		i = U
		j = cT
		g = x
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cU {
		goto D
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cV
	if cV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
D:
	V = Fn3814(m, x, cR)
	a = m.M
	if V == 0 {
		y = T
		z = x
		goto f
	}
	cW = 0
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[145])))
	gU = m.Env.PyDict_SetItem(m, gT, cR, V)
	a = m.M
	if gU < cW {
		h = T
		i = V
		j = cW
		g = x
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cX {
		goto E
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cY
	if cY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
E:
	W = Fn3814(m, x, cQ)
	a = m.M
	if W == 0 {
		y = T
		z = x
		goto f
	}
	cZ = 0
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[145])))
	gX = m.Env.PyDict_SetItem(m, gW, cQ, W)
	a = m.M
	if gX < cZ {
		h = T
		i = W
		j = cZ
		g = x
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c0 {
		goto F
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c1
	if c1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
F:
	c2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c2 {
		goto G
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c3
	if c3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
G:
	aq = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = g1
	be = 0
	g2 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[186])))
	u = Fn3813(m, g2, d+48, 4, be, be)
	a = m.M
	if u == 0 {
		e = 1
		f = 7
		goto a
	}
	aL = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[185])))
	c5 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[184])))
	c6 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[183])))
	C = 7
	c7 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[182])))
	X = Fn3814(m, u, c7)
	a = m.M
	if X == 0 {
		n = C
		o = be
		p = u
		goto c
	}
	c8 = 0
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[145])))
	g5 = m.Env.PyDict_SetItem(m, g4, c7, X)
	a = m.M
	if g5 < c8 {
		h = C
		i = X
		j = c8
		g = u
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c9 {
		goto H
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = da
	if da != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
H:
	Y = Fn3814(m, u, c6)
	a = m.M
	if Y == 0 {
		y = C
		z = u
		goto f
	}
	db = 0
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[145])))
	g8 = m.Env.PyDict_SetItem(m, g7, c6, Y)
	a = m.M
	if g8 < db {
		h = C
		i = Y
		j = db
		g = u
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dc {
		goto I
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dd
	if dd != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
I:
	Z = Fn3814(m, u, c5)
	a = m.M
	if Z == 0 {
		y = C
		z = u
		goto f
	}
	de = 0
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[145])))
	hb = m.Env.PyDict_SetItem(m, ha, c5, Z)
	a = m.M
	if hb < de {
		h = C
		i = Z
		j = de
		g = u
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < df {
		goto J
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dg
	if dg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
J:
	aa = Fn3814(m, u, c4)
	a = m.M
	if aa == 0 {
		y = C
		z = u
		goto f
	}
	dh = 0
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[145])))
	he = m.Env.PyDict_SetItem(m, hd, c4, aa)
	a = m.M
	if he < dh {
		h = C
		i = aa
		j = dh
		g = u
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < di {
		goto K
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dj
	if dj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
K:
	dk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dk {
		goto L
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dl
	if dl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	bf = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[188])))
	hh = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[189])))
	I = Fn3813(m, hg, d+48, 1, hh, 2)
	a = m.M
	if I == 0 {
		e = 1
		f = 9
		goto a
	}
	dm = 9
	hi = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[187])))
	ab = Fn3814(m, I, dn)
	a = m.M
	if ab == 0 {
		y = dm
		z = I
		goto f
	}
	do = 0
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[145])))
	hl = m.Env.PyDict_SetItem(m, hk, dn, ab)
	a = m.M
	if hl < do {
		h = dm
		i = ab
		j = do
		g = I
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dp {
		goto M
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dq
	if dq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
M:
	dr = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dr {
		goto N
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ds
	if ds != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
N:
	bg = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[191])))
	dt = 1
	ho = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[192])))
	J = Fn3813(m, hn, d+48, dt, ho, dt)
	a = m.M
	if J == 0 {
		e = 1
		f = 10
		goto a
	}
	du = 10
	hp = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[190])))
	ac = Fn3814(m, J, dv)
	a = m.M
	if ac == 0 {
		y = du
		z = J
		goto f
	}
	dw = 0
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[145])))
	hs = m.Env.PyDict_SetItem(m, hr, dv, ac)
	a = m.M
	if hs < dw {
		h = du
		i = ac
		j = dw
		g = J
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dx {
		goto O
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dy
	if dy != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
O:
	dz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dz {
		goto P
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dA
	if dA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
P:
	bh = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[194])))
	dB = 1
	hv = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[195])))
	K = Fn3813(m, hu, d+48, dB, hv, dB)
	a = m.M
	if K == 0 {
		e = 1
		f = 11
		goto a
	}
	dC = 11
	hw = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[193])))
	ad = Fn3814(m, K, dD)
	a = m.M
	if ad == 0 {
		y = dC
		z = K
		goto f
	}
	dE = 0
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[145])))
	hz = m.Env.PyDict_SetItem(m, hy, dD, ad)
	a = m.M
	if hz < dE {
		h = dC
		i = ad
		j = dE
		g = K
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dF {
		goto Q
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dG
	if dG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
Q:
	dH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dH {
		goto R
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dI
	if dI != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
R:
	hA = m.G37
	hB = m.G17
	D = m.Env.PyNumber_Or(m, hB, hA)
	a = m.M
	if D == 0 {
		e = 1
		f = 13
		goto a
	}
	bi = 13
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[176])))
	ae = Fn3815(m, hD)
	a = m.M
	if ae == 0 {
		y = bi
		z = D
		goto f
	}
	hE = m.G17
	af = Fn3816(m, ae, hE)
	a = m.M
	if af == 0 {
		h = bi
		i = ae
		j = 0
		g = D
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dJ {
		goto S
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dK
	if dK != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
S:
	E = Fn3817(m, D, af)
	a = m.M
	if E == 0 {
		n = bi
		o = af
		p = D
		goto c
	}
	dL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dL {
		goto T
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dM
	if dM != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
T:
	dN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dN {
		goto U
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dO
	if dO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
U:
	dP = 13
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[176])))
	ag = Fn3815(m, hG)
	a = m.M
	if ag == 0 {
		aw = dP
		ax = E
		ay = 0
		goto j
	}
	hH = m.G37
	ah = Fn3816(m, ag, hH)
	a = m.M
	if ah == 0 {
		aw = dP
		ax = E
		ay = ag
		goto j
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dQ {
		goto V
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dR
	if dR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
V:
	ai = Fn3817(m, E, ah)
	a = m.M
	if ai == 0 {
		h = 13
		i = E
		j = 0
		g = ah
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dS {
		goto W
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dT
	if dT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	dU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dU {
		goto X
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dV
	if dV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
X:
	dW = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[145])))
	hJ = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[196])))
	hK = m.Env.PyDict_SetItem(m, hI, hJ, ai)
	a = m.M
	if !(0 <= hK) {
		k = 13
		l = ai
		goto d
	}
	dX = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dX {
		goto Y
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dY
	if dY != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Y:
	b = m.Env.X_PyDict_NewPresized(m, int32(17))
	a = m.M
	if b == 0 {
		e = 1
		f = 16
		goto a
	}
	q = 16
	dZ = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[197])))
	hM = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[198])))
	hN = m.Env.PyDict_SetItem(m, b, hL, hM)
	a = m.M
	if hN < 0 {
		k = q
		l = b
		goto d
	}
	d0 = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[199])))
	hP = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[200])))
	hQ = m.Env.PyDict_SetItem(m, b, hO, hP)
	a = m.M
	if hQ < 0 {
		k = q
		l = b
		goto d
	}
	d1 = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[201])))
	hS = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[202])))
	hT = m.Env.PyDict_SetItem(m, b, hR, hS)
	a = m.M
	if hT < 0 {
		k = q
		l = b
		goto d
	}
	d2 = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[203])))
	hV = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[202])))
	hW = m.Env.PyDict_SetItem(m, b, hU, hV)
	a = m.M
	if hW < 0 {
		k = q
		l = b
		goto d
	}
	d3 = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[204])))
	hY = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[202])))
	hZ = m.Env.PyDict_SetItem(m, b, hX, hY)
	a = m.M
	if hZ < 0 {
		k = q
		l = b
		goto d
	}
	d4 = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[205])))
	h1 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[206])))
	h2 = m.Env.PyDict_SetItem(m, b, h0, h1)
	a = m.M
	if h2 < 0 {
		k = q
		l = b
		goto d
	}
	d5 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[207])))
	h4 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[208])))
	h5 = m.Env.PyDict_SetItem(m, b, h3, h4)
	a = m.M
	if h5 < 0 {
		k = q
		l = b
		goto d
	}
	d6 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[209])))
	h7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[210])))
	h8 = m.Env.PyDict_SetItem(m, b, h6, h7)
	a = m.M
	if h8 < 0 {
		k = q
		l = b
		goto d
	}
	d7 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[211])))
	ia = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[183])))
	ib = m.Env.PyDict_SetItem(m, b, h9, ia)
	a = m.M
	if ib < 0 {
		k = q
		l = b
		goto d
	}
	d8 = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[212])))
	id = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[213])))
	ie = m.Env.PyDict_SetItem(m, b, ic, id)
	a = m.M
	if ie < 0 {
		k = q
		l = b
		goto d
	}
	d9 = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[214])))
	ih = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[206])))
	ii = m.Env.PyDict_SetItem(m, b, ig, ih)
	a = m.M
	if ii < 0 {
		k = q
		l = b
		goto d
	}
	ea = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[215])))
	ik = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[216])))
	il = m.Env.PyDict_SetItem(m, b, ij, ik)
	a = m.M
	if il < 0 {
		k = q
		l = b
		goto d
	}
	eb = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[217])))
	in = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[218])))
	io = m.Env.PyDict_SetItem(m, b, im, in)
	a = m.M
	if io < 0 {
		k = q
		l = b
		goto d
	}
	ec = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[219])))
	iq = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[218])))
	ir = m.Env.PyDict_SetItem(m, b, ip, iq)
	a = m.M
	if ir < 0 {
		k = q
		l = b
		goto d
	}
	ed = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[220])))
	it = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[221])))
	iu = m.Env.PyDict_SetItem(m, b, is, it)
	a = m.M
	if iu < 0 {
		k = q
		l = b
		goto d
	}
	ee = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[222])))
	iw = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[213])))
	ix = m.Env.PyDict_SetItem(m, b, iv, iw)
	a = m.M
	if ix < 0 {
		k = q
		l = b
		goto d
	}
	ef = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[223])))
	iz = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[224])))
	iA = m.Env.PyDict_SetItem(m, b, iy, iz)
	a = m.M
	if iA < 0 {
		k = q
		l = b
		goto d
	}
	ar = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[225])))
	eg = 0
	iC = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[226])))
	iD = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[145])))
	iE = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[227])))
	v = Fn3818(m, ar+721888, iB, eg, iC, iD, iE)
	a = m.M
	if v == eg {
		k = q
		l = b
		goto d
	}
	iF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	as = 0
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[228])))
	eh = m.Env.PyObject_CallObject(m, iH, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = eh
	ei = 16
	if eh == as {
		h = ei
		i = as
		j = b
		g = v
		goto b
	}
	iI = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[178])))
	ej = Fn3815(m, iJ)
	a = m.M
	if ej == 0 {
		h = 21
		i = as
		j = b
		g = v
		goto b
	}
	iK = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(iK)+8)) = ej
	iL = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[178])))
	ek = Fn3815(m, iM)
	a = m.M
	if ek == 0 {
		h = 22
		i = as
		j = b
		g = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(v)+76)) = b
	iN = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(iN)+12)) = ek
	iO = m.G2
	*(*int32)(unsafe.Add(a, uint32(v)+72)) = iO + 2304
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < at {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = at + 1
	if at == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
k:
	el = 0
	em = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[145])))
	iQ = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[225])))
	iR = m.Env.PyDict_SetItem(m, iP, iQ, v)
	a = m.M
	if iR < el {
		n = ei
		o = el
		p = v
		goto c
	}
	en = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < en {
		goto Z
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eo
	if eo != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Z:
	c = m.Env.X_PyDict_NewPresized(m, int32(15))
	a = m.M
	if c == 0 {
		e = 1
		f = 122
		goto a
	}
	ep = 0
	r = 122
	eq = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[197])))
	iT = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[198])))
	iU = m.Env.PyDict_SetItem(m, c, iS, iT)
	a = m.M
	if iU < ep {
		n = r
		o = ep
		p = c
		goto c
	}
	er = 0
	es = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[201])))
	iW = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[202])))
	iX = m.Env.PyDict_SetItem(m, c, iV, iW)
	a = m.M
	if iX < er {
		n = r
		o = er
		p = c
		goto c
	}
	et = 0
	eu = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[203])))
	iZ = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[202])))
	i0 = m.Env.PyDict_SetItem(m, c, iY, iZ)
	a = m.M
	if i0 < et {
		n = r
		o = et
		p = c
		goto c
	}
	ev = 0
	ew = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[204])))
	i2 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[202])))
	i3 = m.Env.PyDict_SetItem(m, c, i1, i2)
	a = m.M
	if i3 < ev {
		n = r
		o = ev
		p = c
		goto c
	}
	ex = 0
	ey = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[207])))
	i5 = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[208])))
	i6 = m.Env.PyDict_SetItem(m, c, i4, i5)
	a = m.M
	if i6 < ex {
		n = r
		o = ex
		p = c
		goto c
	}
	ez = 0
	eA = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[209])))
	i8 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[210])))
	i9 = m.Env.PyDict_SetItem(m, c, i7, i8)
	a = m.M
	if i9 < ez {
		n = r
		o = ez
		p = c
		goto c
	}
	eB = 0
	eC = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[211])))
	jb = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[183])))
	jc = m.Env.PyDict_SetItem(m, c, ja, jb)
	a = m.M
	if jc < eB {
		n = r
		o = eB
		p = c
		goto c
	}
	eD = 0
	eE = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[212])))
	je = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[213])))
	jf = m.Env.PyDict_SetItem(m, c, jd, je)
	a = m.M
	if jf < eD {
		n = r
		o = eD
		p = c
		goto c
	}
	eF = 0
	eG = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[214])))
	jh = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[206])))
	ji = m.Env.PyDict_SetItem(m, c, jg, jh)
	a = m.M
	if ji < eF {
		n = r
		o = eF
		p = c
		goto c
	}
	eH = 0
	eI = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[215])))
	jk = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[216])))
	jl = m.Env.PyDict_SetItem(m, c, jj, jk)
	a = m.M
	if jl < eH {
		n = r
		o = eH
		p = c
		goto c
	}
	eJ = 0
	eK = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[217])))
	jn = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[218])))
	jo = m.Env.PyDict_SetItem(m, c, jm, jn)
	a = m.M
	if jo < eJ {
		n = r
		o = eJ
		p = c
		goto c
	}
	eL = 0
	eM = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[219])))
	jq = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[218])))
	jr = m.Env.PyDict_SetItem(m, c, jp, jq)
	a = m.M
	if jr < eL {
		n = r
		o = eL
		p = c
		goto c
	}
	eN = 0
	eO = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[220])))
	jt = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[221])))
	ju = m.Env.PyDict_SetItem(m, c, js, jt)
	a = m.M
	if ju < eN {
		n = r
		o = eN
		p = c
		goto c
	}
	eP = 0
	eQ = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[222])))
	jw = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[213])))
	jx = m.Env.PyDict_SetItem(m, c, jv, jw)
	a = m.M
	if jx < eP {
		n = r
		o = eP
		p = c
		goto c
	}
	eR = 0
	eS = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[223])))
	jz = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[187])))
	jA = m.Env.PyDict_SetItem(m, c, jy, jz)
	a = m.M
	if jA < eR {
		n = r
		o = eR
		p = c
		goto c
	}
	eT = 0
	au = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[229])))
	jC = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[226])))
	jD = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[145])))
	jE = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[230])))
	s = Fn3818(m, au+721904, jB, eT, jC, jD, jE)
	a = m.M
	if s == 0 {
		h = r
		i = eT
		j = 0
		g = c
		goto b
	}
	jF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	aj = 0
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[231])))
	eU = m.Env.PyObject_CallObject(m, jH, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+56)) = eU
	if eU == aj {
		h = r
		i = aj
		j = s
		g = c
		goto b
	}
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[178])))
	eV = Fn3815(m, jJ)
	a = m.M
	if eV == 0 {
		h = 125
		i = aj
		j = s
		g = c
		goto b
	}
	jK = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(jK)+8)) = eV
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[178])))
	eW = Fn3815(m, jM)
	a = m.M
	if eW == 0 {
		h = 126
		i = aj
		j = s
		g = c
		goto b
	}
	jN = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(jN)+12)) = eW
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[178])))
	eX = Fn3815(m, jP)
	a = m.M
	if eX == 0 {
		h = 127
		i = aj
		j = s
		g = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = c
	jQ = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(jQ)+16)) = eX
	jR = m.G2
	*(*int32)(unsafe.Add(a, uint32(s)+72)) = jR + 2305
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
	if av == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	eY = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[145])))
	jT = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[229])))
	jU = m.Env.PyDict_SetItem(m, jS, jT, s)
	a = m.M
	if !(0 <= jU) {
		k = 122
		l = s
		goto d
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eZ {
		goto aa
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e0
	if e0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aa:
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak == 0 {
		goto e
	}
	e1 = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[145])))
	jW = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[232])))
	jX = m.Env.PyDict_SetItem(m, jV, jW, ak)
	a = m.M
	if !(0 <= jX) {
		k = 1
		l = ak
		goto d
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < e2 {
		goto g
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = e3
	if e3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto g
af:
	j5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j5 != 0 {
		goto g
	}
	j6 = m.G1
	j7 = m.G3
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	m.Env.PyErr_SetString(m, j8, j6+27881)
	a = m.M
	goto g
ah:
	fm = 0
	goto ai
}
func Fn7388(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, fE, b, c, fF, fG, a5, b9, fH, fI, fJ, a6, a7, a8, fK, fL int32
	var fM, fN, aj, a9, ca, cb, cc, ba, bb, Z, fO, fP, aa, cd, ce, aL int32
	var fQ, fR, ab, cf, cg, ch, aM, ci, cj, fS, fT, ck, fU, fV, fW, cl int32
	var bc, fX, fY, fZ, f0, cm, cn, f1, bd, co, cp, cq, cr, cs, f2, f3 int32
	var ct, f4, cu, cv, cw, f5, be, cx, f6, f7, cy, f8, bf, cz, f9, ga int32
	var cA, gb, bg, cB, gc, gd, cC, t, cD, aN, cE, ge, gf, gg, cF, cG int32
	var gh, gi, gj, cH, cI, gk, gl, gm, bh, ak, gn, gp, gq, gr, aO, al int32
	var gs, z, am, gt, gu, gv, gw, bi, cJ, gx, gy, gz, L, cK, gA, bj int32
	var cL, cM, bk, gB, N, an, gC, gD, gE, cN, cO, cP, gF, O, cQ, gG int32
	var bl, cR, cS, bm, gH, P, ao, gI, gJ, gK, gL, bn, cT, gM, gN, gO int32
	var Q, cU, gP, bo, cV, cW, cX, aP, bp, gQ, gR, cY, ap, gS, gT, gU int32
	var ac, cZ, aQ, c0, c1, aR, gV, c2, gW, A, bq, c3, gX, B, c4, c5 int32
	var c6, gY, c7, c8, c9, da, br, aS, db, C, dc, dd, aq, bs, de, df int32
	var dg, dh, gZ, bt, g0, ar, di, dj, g1, g2, g3, dk, bu, D, g4, g5 int32
	var aT, aU, dl, dm, dn, do, as, dp, ad, dq, g6, bv, dr, ds, dt, du int32
	var dv, g7, bw, dw, g8, g9, dx, dy, dz, dA, dB, dC, bx, dD, dE, dF int32
	var E, ha, R, hb, dG, hc, at, by, dH, bz, dI, dJ, dK, dL, au, dM int32
	var bA, bB, bC, hd, he, bD, dN, hf, hg, hh, hi, bE, dO, hj, aV, bF int32
	var hk, hl, dP, o, hm, v, bG, hn, dQ, dR, ho, dS, dT, hp, hq, hr int32
	var dU, hs, dV, dW, ht, hu, dX, hv, hw, hx, dY, dZ, hy, d0, hz, d1 int32
	var hA, d2, hB, hC, hD, hE, hF, hG, hH, hI, hJ, d3, hK, hL, av, d4 int32
	var aW, d5, hM, bH, S, hN, d6, bI, d7, bJ, d8, hO, T, U, V, d9 int32
	var hP, bK, hQ, aw, ea, eb, hR, hS, hT, ec, ax, ed, hU, ae, ee, ef int32
	var eg, eh, ei, ej, hV, aX, ek, el, hW, bL, hX, hY, w, em, hZ, h0 int32
	var af, ay, en, eo, bM, bN, ep, eq, az, aY, W, aZ, er, ag, es, et int32
	var bO, eu, ev, ew, ex, bP, ey, ez, h1, h2, s, h3, u, eA, eB, h4 int32
	var eC, eD, h5, h6, h7, eE, h8, eF, a0, eG, eH, h9, ia, ib, bQ, bR int32
	var eI, eJ, bS, eK, ic, eL, id, F, eM, ie, ig, ah, bT, eN, eO, eP int32
	var ih, ii, ij, ik, il, im, in, io, eQ, eR, ip, X, bU, bV, eS, eT int32
	var eU, eV, iq, p, q, r, aA, ir, is, it, iu, eW, iv, iw, bW, ix int32
	var iy, G, iz, iA, bX, bY, eX, eY, eZ, e0, e1, aB, e2, bZ, aC, e3 int32
	var e4, e5, e6, e7, b0, b1, e8, e9, iB, iC, iD, aD, aE, aF, aG, H int32
	var aH, I, J, fa, fb, iE, fc, fd, b2, fe, ff, b3, fg, fh, b4, fi int32
	var fj, fk, a1, fl, fm, fn, fo, fp, fq, fr, e, f, d, g, h, a2 int32
	var fs, ft, j, k, i, l, n, a3, fu, fv, fw, fx, ai, aI, Y, aJ int32
	var a4, fy, fz, iF, fA, x, K, aK, iG, b5, b6 int32
	var b7, iH, iI, fB, fC int64
	var fD, b8, iJ, iK, iL float64
	_ = hJ
	y = 0
	fE = m.G0
	b = fE - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fF {
	case 0:
		goto aG
	case 1:
		goto aH
	case 2:
		goto aI
	case 3:
		goto aJ
	case 4:
		goto aK
	default:
		b5 = b
		b6 = y
	}
J:
	m.G0 = b5 + 48
	return b6
k:
	iG = *(*int32)(unsafe.Add(a, uint32(aK)+44))
	b5 = aK
	b6 = iG
	goto J
c:
	*(*int32)(unsafe.Add(a, uint32(x)+56)) = -1
	Fn7081(m, x)
	a = m.M
	aK = K
	goto k
e:
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	if a4 == 0 {
		goto o
	}
	fy = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fy {
		goto o
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fz
	if fz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
o:
	iF = *(*int32)(unsafe.Add(a, uint32(aI)+88))
	if iF == 0 {
		x = ai
		K = Y
		goto c
	}
	Fn7332(m, 1)
	a = m.M
	fA = m.G1
	Fn7068(m, fA+85085, aJ, fA+1506)
	a = m.M
	x = ai
	K = Y
	goto c
b:
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if a3 == 0 {
		goto p
	}
	fu = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fu {
		goto p
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fv
	if fv != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
p:
	if l == 0 {
		ai = j
		aI = k
		Y = i
		aJ = n
		goto e
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fw {
		ai = j
		aI = k
		Y = i
		aJ = n
		goto e
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fx
	if fx != 0 {
		ai = j
		aI = k
		Y = i
		aJ = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ai = j
	aI = k
	Y = i
	aJ = n
	goto e
a:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if a2 == 0 {
		j = e
		k = f
		i = d
		l = g
		n = h
		goto b
	}
	fs = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fs {
		j = e
		k = f
		i = d
		l = g
		n = h
		goto b
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ft
	if ft != 0 {
		j = e
		k = f
		i = d
		l = g
		n = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	j = e
	k = f
	i = d
	l = g
	n = h
	goto b
f:
	fa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < fb {
		goto aL
	}
	iE = m.G5
	*(*int32)(unsafe.Add(a, uint32(iE))) = fb + 1
aL:
	if H == 0 {
		goto q
	}
	fc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fc {
		goto q
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fd
	if fd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	fe = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fe {
		goto K
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = ff
	if ff != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fg = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fg {
		goto L
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = fh
	if fh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fi = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < fi {
		goto M
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = fj
	if fj != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
M:
	fk = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	a1 = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = aH
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fl
	if a1 == fl {
		goto r
	}
	fm = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fm {
		goto r
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fn
	if fn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
r:
	if I == 0 {
		goto s
	}
	fo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fo {
		goto s
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fp
	if fp != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
s:
	if J == 0 {
		x = l0
		K = b
		goto c
	}
	fq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fq {
		x = l0
		K = b
		goto c
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fr
	if fr != 0 {
		x = l0
		K = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	x = l0
	K = b
	goto c
g:
	Fn7336(m, l1, aF, aE, aG)
	a = m.M
	e = l0
	f = l1
	d = b
	g = 0
	h = aD
	goto a
h:
	aA = 0
	Fn7023(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aA
	Fn7023(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA
	ir = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn7023(m, ir)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA
	is = m.G63
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = Fn7330(m, l1, it)
	a = m.M
	if iu != 0 {
		goto aM
	}
	aD = 451
	aE = p
	aF = q
	aG = r
	goto g
i:
	eU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < eV {
		x = l0
		K = b
		goto c
	}
	iq = m.G5
	*(*int32)(unsafe.Add(a, uint32(iq))) = eV + 1
	x = l0
	K = b
	goto c
N:
	dC = l2
	bx = dy
	dD = dz
	dE = dA
	dF = dB
O:
	switch bx {
	case 0:
		goto aN
	default:
	}
	hj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dC
	Fn7023(m, hj)
	a = m.M
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aV
	Fn7023(m, dE)
	a = m.M
	Fn7023(m, dD)
	a = m.M
	Fn7023(m, dF)
	a = m.M
	bF = 458
	hk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hl = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dP = Fn7394(m, hk, hl)
	a = m.M
	if dP < aV {
		e = l0
		f = l1
		d = b
		g = aV
		h = bF
		goto a
	}
	if dP == 0 {
		goto P
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hm = m.G5
	v = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if o == hm {
		goto aO
	}
	bG = *(*int32)(unsafe.Add(a, uint32(v)+4))
	hn = m.G36
	if bG != hn {
		goto aP
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 15 < uint32(dQ) {
		goto aQ
	}
	dR = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 15 < uint32(dR) {
		goto Q
	}
	ho = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dS = ho * (1 - dR&3)
	if dS != 0 {
		goto aR
	}
	dT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dT {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dT + 1
R:
	s = o
d:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	if s == 0 {
		e = l0
		f = l1
		d = b
		g = aV
		h = bF
		goto a
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	u = m.Env.PyNumber_Remainder(m, s, h3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	if u != 0 {
		goto aS
	}
	j = l0
	k = l1
	i = b
	l = 0
	n = 458
	goto b
S:
	dy = 0
	dz = y
	dA = y
	dB = y
	goto N
T:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cw
	f5 = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[233])))
	cx = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cx {
		cy = be
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cx + 1
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[233])))
	cy = f7
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cy
	f8 = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[234])))
	cz = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cz {
		cA = bf
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cz + 1
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[234])))
	cA = ga
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cA
	gb = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[235])))
	cB = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cB {
		cC = bg
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cB + 1
	gc = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[235])))
	cC = gd
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cC
	t = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	if t != 0 {
		goto aW
	}
	j = l0
	k = l1
	i = b
	l = 0
	n = 413
	goto b
aK:
	if l2 != 0 {
		goto i
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = 466
	goto a
aJ:
	if l2 != 0 {
		goto S
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = 461
	goto a
aI:
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	b7 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = b7
	ct = *(*int32)(unsafe.Add(a, uint32(c)+76))
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = b7
	cu = *(*int32)(unsafe.Add(a, uint32(c)+84))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f3
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f4
	if l2 != 0 {
		H = 0
		aH = cv
		I = ct
		J = cu
		goto f
	}
	aD = 454
	aE = cv
	aF = ct
	aG = cu
	goto g
aH:
	co = *(*int32)(unsafe.Add(a, uint32(c)+68))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(c)+72))
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cr
	if l2 == cr {
		p = co
		q = cp
		r = cq
		goto h
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cs {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cs + 1
aX:
	dy = 1
	dz = co
	dA = cp
	dB = cq
	goto N
aG:
	fG = m.G5
	if l2 == fG {
		goto aY
	}
	a5 = 0
	b9 = 394
	if l2 == a5 {
		e = l0
		f = l1
		d = b
		g = a5
		h = b9
		goto a
	}
	fH = m.G1
	fI = m.G10
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	m.Env.PyErr_SetString(m, fJ, fH+34790)
	a = m.M
	e = l0
	f = l1
	d = b
	g = a5
	h = b9
	goto a
aY:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	switch a7 + 1 {
	case 0:
		e = l0
		f = l1
		d = b
		g = 0
		h = 400
		goto a
	case 1:
		goto aZ
	default:
	}
	if a7 < 4 {
		goto a0
	}
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ba
	bb = 401
	Z = Fn7389(m, a7+1)
	a = m.M
	if Z == ba {
		e = l0
		f = l1
		d = b
		g = ba
		h = bb
		goto a
	}
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[236])))
	aa = m.Env.PyUnicode_Concat(m, fP, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa
	if aa != 0 {
		goto a1
	}
	e = l0
	f = l1
	d = b
	g = Z
	h = bb
	goto a
aZ:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a8
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fL
	fM = m.G10
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	aj = Fn7060(m, fN, b+28, -2147483647)
	a = m.M
	Fn7023(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a8
	if aj == 0 {
		ai = l0
		aI = l1
		Y = b
		aJ = 399
		goto e
	}
	a9 = 0
	Fn7104(m, aj, a9, a9, a9)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ca {
		goto U
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cb
	if cb != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
U:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cc
	j = l0
	k = l1
	i = b
	l = cc
	n = 399
	goto b
a0:
	fS = m.G60
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(fT)+64))
	if ck == 0 {
		goto a2
	}
	fU = m.G1
	fV = m.Env.Py_EnterRecursiveCall(m, fU+19531)
	a = m.M
	if fV != 0 {
		goto t
	}
	fW = m.G60
	cl = 0
	bc = m.T0[ck].(func(*base.Module, int32, int32, int32) int32)(m, fW, a6, cl)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bc == cl {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bc
	cw = bc
	goto T
a1:
	cd = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cd {
		goto V
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ce
	if ce != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
V:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	fQ = m.G10
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	ab = Fn7060(m, fR, b+28, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	Fn7023(m, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL
	cf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cf {
		goto W
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cg
	if cg != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
W:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ch
	if ab == ch {
		e = l0
		f = l1
		d = b
		g = aL
		h = bb
		goto a
	}
	aM = 0
	Fn7104(m, ab, aM, aM, aM)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ci {
		goto X
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cj
	if cj != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	j = l0
	k = l1
	i = b
	l = aM
	n = 401
	goto b
a2:
	cn = 0
	f1 = m.G60
	bd = m.Env.PyObject_Call(m, f1, a6, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bd
	if bd != 0 {
		cw = bd
		goto T
	}
	j = l0
	k = l1
	i = b
	l = cn
	n = 403
	goto b
t:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cm
	j = l0
	k = l1
	i = b
	l = cm
	n = 403
	goto b
a3:
	fX = m.Env.PyErr_Occurred(m)
	a = m.M
	if fX != 0 {
		goto t
	}
	fY = m.G1
	fZ = m.G12
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	m.Env.PyErr_SetString(m, f0, fY+56327)
	a = m.M
	goto t
aW:
	cD = 0
	aN = 413
	cE = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[238])))
	gf = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[239])))
	gg = m.Env.PyDict_SetItem(m, t, ge, gf)
	a = m.M
	if gg < cD {
		e = l0
		f = l1
		d = b
		g = cD
		h = aN
		goto a
	}
	cF = 0
	cG = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[240])))
	gi = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[241])))
	gj = m.Env.PyDict_SetItem(m, t, gh, gi)
	a = m.M
	if gj < cF {
		e = l0
		f = l1
		d = b
		g = cF
		h = aN
		goto a
	}
	cH = 0
	cI = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[242])))
	gl = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[243])))
	gm = m.Env.PyDict_SetItem(m, t, gk, gl)
	a = m.M
	if gm < cH {
		e = l0
		f = l1
		d = b
		g = cH
		h = aN
		goto a
	}
	bh = 0
	ak = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[244])))
	gp = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[245])))
	gq = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[246])))
	gr = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[247])))
	aO = Fn7065(m, ak+792552, bh, gn, gp, gq, gr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aO
	if aO == bh {
		e = l0
		f = l1
		d = b
		g = bh
		h = aN
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+76)) = t
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = al + 1
	if al == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = al
	if al != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	gs = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(gs)+8))
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	if am < 1073741824 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	gt = m.G5
	if z == gt {
		goto v
	}
Y:
	gz = *(*int32)(unsafe.Add(a, uint32(c)+36))
	L = *(*int32)(unsafe.Add(a, uint32(gz)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cK {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cK + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	gA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bj = Fn7390(m, L, gA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bj
	if bj != 0 {
		goto a6
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = 427
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	gB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	N = *(*int32)(unsafe.Add(a, uint32(gB)+12))
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	if an < 1073741824 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	gC = m.G5
	if N == gC {
		goto x
	}
Z:
	gF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	O = *(*int32)(unsafe.Add(a, uint32(gF)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cQ {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cQ + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O
	gG = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bl = Fn7390(m, O, gG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bl
	if bl != 0 {
		goto a9
	}
	j = l0
	k = l1
	i = b
	l = 0
	n = 432
	goto b
v:
	gw = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[248])))
	cJ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cJ {
		bk = bi
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cJ + 1
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[248])))
	bk = gy
	goto w
a4:
	*(*int32)(unsafe.Add(a, uint32(z))) = am + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	if am == 1073741823 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = am
	if am != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	gu = m.G5
	if z != gu {
		goto Y
	}
	goto v
aa:
	gv = m.G5
	if z != gv {
		goto Y
	}
	goto v
a6:
	cL = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cL {
		goto ab
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cM
	if cM != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	bk = bj
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	gH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	P = *(*int32)(unsafe.Add(a, uint32(gH)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if ao < 1073741824 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	gI = m.G5
	if P == gI {
		goto z
	}
ac:
	gO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Q = *(*int32)(unsafe.Add(a, uint32(gO)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cU {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cU + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	gP = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bo = Fn7390(m, Q, gP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bo
	if bo != 0 {
		goto bc
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = 435
	goto a
x:
	cN = m.G5
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < cO {
		bm = cN
		goto y
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = cO + 1
	bm = cP
	goto y
a7:
	*(*int32)(unsafe.Add(a, uint32(N))) = an + 1
	if an == 1073741823 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = an
	if an != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	gD = m.G5
	if N != gD {
		goto Z
	}
	goto x
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	gE = m.G5
	if N != gE {
		goto Z
	}
	goto x
a9:
	cR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cR {
		goto ae
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cS
	if cS != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	bm = bl
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aP
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bp
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[248])))
	cY = Fn7391(m, aP, gR)
	a = m.M
	if bp <= cY {
		goto bd
	}
	e = l0
	f = l1
	d = b
	g = bp
	h = 438
	goto a
z:
	gL = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[249])))
	cT = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cT {
		aP = bn
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cT + 1
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[249])))
	aP = gN
	goto A
ba:
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
	if ao == 1073741823 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao
	if ao != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	gJ = m.G5
	if P != gJ {
		goto ac
	}
	goto z
af:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	gK = m.G5
	if P != gK {
		goto ac
	}
	goto z
bc:
	cV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cV {
		goto ag
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cW
	if cW != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ag:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cX
	aP = bo
	goto A
bd:
	if cY == 0 {
		goto be
	}
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ap
	gS = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gS
	gT = m.G25
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	ac = Fn7060(m, gU, b+28, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac
	Fn7023(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap
	cZ = 439
	if ac == ap {
		e = l0
		f = l1
		d = b
		g = ap
		h = cZ
		goto a
	}
	aQ = 0
	Fn7104(m, ac, aQ, aQ, aQ)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c0 {
		goto ah
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c1
	if c1 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	e = l0
	f = l1
	d = b
	g = aQ
	h = cZ
	goto a
be:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+56))
	gV = m.G5
	if aR == gV {
		goto ai
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < c2 {
		A = aR
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = c2 + 1
	gW = *(*int32)(unsafe.Add(a, uint32(c)+56))
	A = gW
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	bq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	c3 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < c3 {
		B = bq
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = c3 + 1
	gX = *(*int32)(unsafe.Add(a, uint32(c)+40))
	B = gX
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B
	c4 = 0
	c5 = Fn7392(m, A, B)
	a = m.M
	if c4 <= c5 {
		goto bh
	}
	e = l0
	f = l1
	d = b
	g = c4
	h = 443
	goto a
ai:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dg
	dh = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[246])))
	bt = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[250])))
	g0 = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, gZ, bt, g0)
	a = m.M
	if ar == dg {
		goto bi
	}
	di = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < di {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = di + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar
	D = ar
bk:
	g4 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	g5 = m.G43
	if g4 == g5 {
		goto bl
	}
	as = D
	dp = b + 28
	ad = 0
	dq = -2147483647
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g6
	bv = Fn7060(m, as, dp, dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bv
	if ad == 0 {
		goto B
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dr {
		goto B
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ds
	if ds != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
B:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < du {
		goto aj
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dv
	if dv != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if bv != 0 {
		goto bn
	}
	e = l0
	f = l1
	d = b
	g = dt
	h = 445
	goto a
bh:
	if c5 == 0 {
		goto bo
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c6 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = c6 + 1
bp:
	gY = *(*int32)(unsafe.Add(a, uint32(B)))
	da = b + 32
	br = gY
bq:
	aS = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aS
	if 1073741823 < br {
		C = aS
		goto C
	}
	db = br + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = db
	if db != 0 {
		C = aS
		goto C
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	C = aS
C:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	dc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dc {
		goto ak
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dd
	if dd != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ak:
	aq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aq {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aq + 1
	if aq == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aq
	if aq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = C
	de = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < de {
		goto al
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = df
	if df != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto ai
bo:
	c7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if !(c7 < 1073741824) {
		c8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = c8
		C = c8
		goto C
	}
	c9 = c7 + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = c9
	da = b + 36
	br = c9
	goto bq
bi:
	dj = m.Env.PyErr_Occurred(m)
	a = m.M
	if dj == 0 {
		goto am
	}
	g1 = m.G11
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_GivenExceptionMatches(m, dj, g2)
	a = m.M
	if g3 != 0 {
		goto br
	}
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dk
	e = l0
	f = l1
	d = b
	g = dk
	h = 445
	goto a
am:
	bu = Fn7071(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bu
	if bu != 0 {
		D = bu
		goto bk
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = 445
	goto a
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
bl:
	aT = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dl {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dl + 1
bs:
	dm = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dm {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dm + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aU
	dn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dn {
		goto an
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = do
	if do != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
an:
	as = aU
	dp = b + 24
	ad = aT
	dq = 2
	goto bm
bn:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	g7 = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[248])))
	dw = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dw {
		dx = bw
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = dw + 1
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[248])))
	dx = g9
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dx
	goto S
bv:
	dC = hV
	bx = 1
	dD = T
	dE = U
	dF = V
	goto O
P:
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eM = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ie = m.G36
	ig = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[249])))
	if eM != ie {
		goto bw
	}
	bT = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if bT&1 == 0 {
		goto bx
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eN {
		bU = ah
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = eN + 1
	bU = ah
ao:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bU
	eS = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < eS {
		goto ap
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = eT
	if eT != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	bx = 0
	goto O
aO:
	h1 = m.G5
	h2 = m.Env.PyNumber_Subtract(m, h1, v)
	a = m.M
	s = h2
	goto d
l:
	hW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if hW != 0 {
		goto i
	}
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bL
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[251])))
	w = Fn7058(m, hY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	em = 466
	if w == bL {
		e = l0
		f = l1
		d = b
		g = bL
		h = em
		goto a
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h0 = m.G43
	if hZ == h0 {
		goto by
	}
	az = 0
	aY = b + 28
	W = w
	aZ = -2147483648
E:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = az
	ag = Fn7060(m, W, aY, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ag
	Fn7023(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = er
	es = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < es {
		goto aq
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = et
	if et != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aq:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bO
	if ag == bO {
		e = l0
		f = l1
		d = b
		g = bO
		h = em
		goto a
	}
	eu = Fn7328(m, l0, ag, b+44)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ev {
		goto ar
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ew
	if ew != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ar:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ex
	if eu == 1 {
		goto bz
	}
	if eu == 0 {
		goto bA
	}
	j = l0
	k = l1
	i = b
	l = ex
	n = 466
	goto b
as:
	hM = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bH = hM
bB:
	S = *(*int32)(unsafe.Add(a, uint32(bH)))
	if S == 0 {
		goto bC
	}
	hN = m.G5
	if S != hN {
		goto bD
	}
bC:
	d6 = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	if d6 != 0 {
		bH = d6
		goto bB
	}
	bI = 0
	T = bI
	U = bI
	V = bI
bE:
	d9 = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[246])))
	bK = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[252])))
	hQ = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, hP, bK, hQ)
	a = m.M
	if aw == 0 {
		goto bF
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ea {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ea + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = aw
bH:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ed
	hU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hU
	ae = Fn7060(m, ax, b+28, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae
	ee = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ee {
		goto at
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ef
	if ef != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
at:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eg
	if ae == eg {
		p = T
		q = U
		r = V
		goto h
	}
	eh = Fn7328(m, l0, ae, b+44)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ei {
		goto au
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ej
	if ej != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if eh == 1 {
		goto bI
	}
	if eh != 0 {
		p = T
		q = U
		r = V
		goto h
	}
	hV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto bv
av:
	if d5 == 0 {
		goto l
	}
	goto as
m:
	d5 = int32(uint32(aW) >> 31)
	goto av
F:
	if av == 0 {
		goto l
	}
	if at&2 != 0 {
		goto bJ
	}
	d4 = av
bK:
	aW = d4
	goto m
bL:
	hK = *(*int32)(unsafe.Add(a, uint32(R)+12))
	hL = *(*int32)(unsafe.Add(a, uint32(E)+12))
	av = hK - hL
	goto F
aN:
	E = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ha = m.G5
	if E == ha {
		goto as
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hb = m.G5
	if R == hb {
		goto aw
	}
	if R == E {
		goto l
	}
	dG = *(*int32)(unsafe.Add(a, uint32(E)+4))
	hc = m.G36
	if dG != hc {
		goto bM
	}
	at = *(*int32)(unsafe.Add(a, uint32(R)+8))
	by = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if at != by {
		goto bN
	}
	au = int32(uint32(at) >> 3)
bO:
	if au == 0 {
		goto l
	}
	if au == 1 {
		goto bL
	}
	dM = au<<2 + 8
	bA = au
	bB = R + dM
	bC = E + dM
bP:
	hd = *(*int32)(unsafe.Add(a, uint32(bB)))
	he = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = hd - he
	if uint32(bA) < 2 {
		av = bD
		goto F
	}
	dN = -4
	if bD == 0 {
		bA = bA + -1
		bB = bB + dN
		bC = bC + dN
		goto bP
	}
	av = bD
	goto F
ax:
	dO = 0
	if dO <= bE {
		d5 = bE
		goto av
	}
	e = l0
	f = l1
	d = b
	g = dO
	h = 449
	goto a
aw:
	hh = m.Env.PyObject_RichCompare(m, R, E, int32(0))
	a = m.M
	hi = Fn7059(m, hh)
	a = m.M
	bE = hi
	goto ax
bM:
	hf = m.G35
	if dG != hf {
		goto aw
	}
	hg = Fn7393(m, R, E)
	a = m.M
	bE = hg
	goto ax
bN:
	dH = 3
	bz = at & dH
	dI = by & dH
	if uint32(dI) < uint32(bz) {
		aW = -1
		goto m
	}
	if uint32(bz) < uint32(dI) {
		aW = 1
		goto m
	}
	dJ = 3
	dK = int32(uint32(at) >> (uint(dJ) % 32))
	dL = (dK - int32(uint32(by)>>(uint(dJ)%32))) * (1 - bz)
	if dL != 0 {
		aW = dL
		goto m
	}
	au = dK
	goto bO
ay:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d3
	e = l0
	f = l1
	d = b
	g = d3
	h = bF
	goto a
G:
	dY = *(*int32)(unsafe.Add(a, uint32(bG)+48))
	if dY == 0 {
		goto n
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	if dZ == 0 {
		goto n
	}
	hy = m.G41
	d0 = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, o, v)
	a = m.M
	if hy != d0 {
		s = d0
		goto d
	}
	hz = m.G41
	d1 = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < d1 {
		goto n
	}
	hA = m.G41
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = d2
	if d2 != 0 {
		goto n
	}
	hB = m.G41
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 45
	hC = *(*int32)(unsafe.Add(a, uint32(v)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+12))
	hE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hF
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hD
	hG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	hH = m.G10
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_Format(m, hI, hG+125184, b)
	a = m.M
	goto ay
aP:
	hu = m.G35
	if bG != hu {
		goto G
	}
	dX = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 15 < uint32(dX) {
		goto bQ
	}
	hv = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b8 = base.F64_convert_i32_s(hv * (1 - dX&3))
az:
	iJ = *(*float64)(unsafe.Add(a, uint32(v)+8))
	hx = m.Env.PyFloat_FromDouble(m, base.F64_sub(b8, iJ))
	a = m.M
	s = hx
	goto d
Q:
	hs = m.G36
	dV = *(*int32)(unsafe.Add(a, uint32(hs)+48))
	if dV == 0 {
		goto G
	}
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	if dW == 0 {
		goto G
	}
	ht = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, o, v)
	a = m.M
	s = ht
	goto d
bR:
	*(*int32)(unsafe.Add(a, uint32(o))) = dU + 1
	s = o
	goto d
aQ:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if hr&1 == 0 {
		goto Q
	}
	dU = *(*int32)(unsafe.Add(a, uint32(o)))
	if dU <= 1073741823 {
		goto bR
	}
	goto R
aR:
	hp = *(*int32)(unsafe.Add(a, uint32(o)+12))
	hq = m.Env.PyLong_FromSsize_t(m, hp*(1-dQ&3)-dS)
	a = m.M
	s = hq
	goto d
bQ:
	fD = m.Env.PyLong_AsDouble(m, o)
	a = m.M
	if base.F64_ne(fD, float64(-1)) != 0 {
		b8 = fD
		goto az
	}
	hw = m.Env.PyErr_Occurred(m)
	a = m.M
	if hw != 0 {
		goto ay
	}
	b8 = float64(-1)
	goto az
bJ:
	d4 = 0 - av
	goto bK
bD:
	d7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d7 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = d7 + 1
bS:
	bJ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < d8 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = d8 + 1
bT:
	hO = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	T = S
	U = bJ
	V = hO
	goto bE
bF:
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb == 0 {
		goto bU
	}
	hR = m.G11
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = m.Env.PyErr_GivenExceptionMatches(m, eb, hS)
	a = m.M
	if hT == 0 {
		p = T
		q = U
		r = V
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	ec = Fn7071(m, bK)
	a = m.M
	if ec == 0 {
		p = T
		q = U
		r = V
		goto h
	}
	ax = ec
	goto bH
bI:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = U
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aX == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ek = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ek {
		goto H
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = el
	if el != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aK = b
	goto k
by:
	af = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(w)+12))
	en = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < en {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = en + 1
bV:
	eo = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eo {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = eo + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af
	bM = 1
	bN = b + 24
	ep = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ep {
		az = ay
		aY = bN
		W = af
		aZ = bM
		goto E
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eq
	if eq != 0 {
		az = ay
		aY = bN
		W = af
		aZ = bM
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	az = ay
	aY = bN
	W = af
	aZ = bM
	goto E
bA:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ey = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ey {
		goto i
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ez
	if ez != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	goto i
bz:
	Fn7092(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	aK = b
	goto k
aS:
	eA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eA {
		goto aA
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eB
	if eB != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	h4 = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[248])))
	if u == eC {
		a0 = 1
		goto I
	}
	eD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h5 = m.G36
	if eD != h5 {
		goto bX
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a0 = h6 & 1
I:
	eG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eG {
		goto aB
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eH
	if eH != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aB:
	if a0 == 0 {
		goto P
	}
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ib = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[249])))
	bQ = Fn7395(m, ia, ib, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bQ
	if bQ == 0 {
		j = l0
		k = l1
		i = b
		l = 0
		n = 459
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bQ
	eI = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < eI {
		goto aC
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = eJ
	if eJ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	bS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eK {
		eL = bS
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = eK + 1
	ic = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eL = ic
bY:
	Fn7092(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	id = Fn7350(m, eL)
	a = m.M
	b5 = b
	b6 = id
	goto J
bZ:
	e = l0
	f = l1
	d = b
	g = eE
	h = 458
	goto a
bX:
	h7 = m.G35
	if eD == h7 {
		iK = *(*float64)(unsafe.Add(a, uint32(u)+8))
		a0 = base.F64_eq(iK, float64(0))
		goto I
	}
	eE = 0
	h8 = m.Env.PyObject_RichCompare(m, u, eC, int32(2))
	a = m.M
	eF = Fn7059(m, h8)
	a = m.M
	if eF < eE {
		goto bZ
	}
	a0 = eF
	goto I
b0:
	j = l0
	k = l1
	i = b
	l = 0
	n = 463
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	if X == 0 {
		goto b0
	}
	bU = X
	goto ao
b1:
	eQ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if eO != 0 {
		goto b2
	}
	eR = eQ
b3:
	ip = m.Env.PyLong_FromLong(m, eR+1)
	a = m.M
	X = ip
	goto j
bw:
	im = m.G35
	if eM != im {
		goto b4
	}
	iL = *(*float64)(unsafe.Add(a, uint32(F)+8))
	in = m.Env.PyFloat_FromDouble(m, base.F64_add(iL, float64(1)))
	a = m.M
	X = in
	goto j
bx:
	eO = bT & 2
	eP = int32(uint32(bT) >> 3)
	if eP == 1 {
		goto b1
	}
	if eP != 2 {
		goto b5
	}
	iH = int64(*(*uint32)(unsafe.Add(a, uint32(F)+16)))
	iI = int64(*(*uint32)(unsafe.Add(a, uint32(F)+12)))
	fB = iH<<30 | iI
	if eO != 0 {
		goto b6
	}
	fC = fB
b7:
	ih = m.Env.PyLong_FromLongLong(m, fC+1)
	a = m.M
	X = ih
	goto j
b5:
	ii = m.G36
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+48))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = m.T0[ik].(func(*base.Module, int32, int32) int32)(m, F, ah)
	a = m.M
	X = il
	goto j
b6:
	fC = 0 - fB
	goto b7
b4:
	io = m.Env.PyNumber_InPlaceAdd(m, F, ah)
	a = m.M
	X = io
	goto j
b2:
	eR = 0 - eQ
	goto b3
aM:
	eW = m.G1
	Fn7068(m, eW+85069, 451, eW+1506)
	a = m.M
	Fn7331(m, l1, b+32, b+40, b+36)
	a = m.M
	iv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if iv != 0 {
		iw = *(*int32)(unsafe.Add(a, uint32(b)+44))
		H = iw
		aH = p
		I = q
		J = r
		goto f
	}
	bW = 454
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[251])))
	G = Fn7058(m, iy)
	a = m.M
	if G == 0 {
		aD = bW
		aE = p
		aF = q
		aG = r
		goto g
	}
	iz = *(*int32)(unsafe.Add(a, uint32(G)+4))
	iA = m.G43
	if iz == iA {
		goto b8
	}
	e1 = b + 28
	aB = G
	e2 = -2147483648
	bZ = 0
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bZ
	aC = Fn7060(m, aB, e1, e2)
	a = m.M
	Fn7023(m, bZ)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < e3 {
		goto aD
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = e4
	if e4 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aD:
	if aC == 0 {
		aD = bW
		aE = p
		aF = q
		aG = r
		goto g
	}
	e5 = Fn7328(m, l0, aC, b+44)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < e6 {
		goto aE
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = e7
	if e7 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aE:
	if e5 == 1 {
		goto ca
	}
	if e5 != 0 {
		aD = bW
		aE = p
		aF = q
		aG = r
		goto g
	}
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e8 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < e8 {
		H = b0
		aH = p
		I = q
		J = r
		goto f
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = e9
	if e9 != 0 {
		H = b0
		aH = p
		I = q
		J = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	H = b0
	aH = p
	I = q
	J = r
	goto f
b8:
	bX = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eX = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < eX {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = eX + 1
cb:
	eY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < eY {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = eY + 1
cc:
	eZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eZ {
		goto aF
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e0
	if e0 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aF:
	e1 = b + 24
	aB = bX
	e2 = 1
	bZ = bY
	goto b9
ca:
	iB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = iC
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = q
	iD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = iD
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	aK = b
	goto k
}
func Fn11275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	gi = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gi
	it = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[255])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aE + 18789
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE + 30796
	gl = m.G10
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = m.Env.PyErr_Format(m, gm, aE+124823, b)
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
	Fn11032(m, gf+18743, 651, gf+933)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a9 + 18789
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a9 + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a9 + 30796
	iq = m.G10
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = m.Env.PyErr_Format(m, ir, a9+124823, b+32)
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
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[256])))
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
	Fn11032(m, in+18743, ax, ay)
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
	gq = Fn11199(m, l3, ca, b+80, b+64, l2, aD, gp+18789)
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
	gk = Fn11199(m, l3, ca, b+80, b+64, l2, aD, gj+18789)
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
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[257])))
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
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[258])))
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
	Fn11033(m, ar, b+140, b+144, b+148)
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
	ee = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[259])))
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
	Fn11032(m, c3+18743, 654, c3+933)
	a = m.M
	Fn11033(m, r, b+156, b+152, b+136)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c4 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c4 + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[260])))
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
	hd = m.G75
	H = *(*int32)(unsafe.Add(a, uint32(hd)))
	he = m.G76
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
	Fn11032(m, dx+18743, 654, dx+933)
	a = m.M
	Fn11033(m, r, b+136, b+152, b+156)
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
	da = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[261])))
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
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[262])))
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
	g5 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[263])))
	bE = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[264])))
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
	dl = Fn11053(m, bE)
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
	ht = Fn11051(m, I, v)
	a = m.M
	bV = ht
aD:
	if bV == 0 {
		goto at
	}
Z:
	hC = m.G1
	Fn11032(m, hC+18743, bQ, bR)
	a = m.M
	Fn11033(m, r, b+156, b+152, b+136)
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
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[265])))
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
	Fn11010(m, hF)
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
	Fn11010(m, hG)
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
	Fn11228(m, aQ, b+120, b+116, b+112)
	a = m.M
	Fn11033(m, aQ, b+132, b+128, b+124)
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
	Fn11034(m, aQ, hH, hI, hJ)
	a = m.M
	hK = *(*int32)(unsafe.Add(a, uint32(b)+132))
	hL = *(*int32)(unsafe.Add(a, uint32(b)+128))
	hM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn11078(m, aQ, hK, hL, hM)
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
	ej = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[266])))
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
	L = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[267])))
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
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[268])))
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
	Fn11010(m, h5)
	a = m.M
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eK
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn11010(m, h6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eK
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn11010(m, h7)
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
func Fn14643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ik = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[270])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aE + 51588
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE + 30796
	fz = m.G10
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_Format(m, fA, aE+124823, b)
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
	Fn14569(m, fv+51580, 178, fv+2579)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX + 51588
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aX + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aX + 30796
	ih = m.G10
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = m.Env.PyErr_Format(m, ii, aX+124823, b+32)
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
	A = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[271])))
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
	k = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[272])))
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
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ge
	gf = m.G25
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	ag = Fn14568(m, gg, b+84, -2147483647)
	a = m.M
	if ag == cr {
		goto y
	}
	Fn14610(m, ag, 0)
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
	Fn14569(m, fg+51580, aS, fg+2579)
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
	fD = Fn14609(m, l3, bQ, b+80, b+56, l2, aD, fC+51588)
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
	fy = Fn14609(m, l3, bQ, b+80, b+56, l2, aD, fx+51588)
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
	fU = Fn14626(m, fT)
	a = m.M
	bm = fU
	goto T
a0:
	fR = m.G35
	if b4 != fR {
		goto N
	}
	fS = Fn14644(m, A, c)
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
	ga = Fn14626(m, f9)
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
	gh = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[274])))
	bu = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[275])))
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
	cA = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[276])))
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
	Fn14569(m, e3+51580, aw, e3+2579)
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
	Fn14569(m, fd+51580, N, fd+2579)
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
	Fn14569(m, fa+51580, bN, fa+2579)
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
	Fn14569(m, eY+51580, e, eY+2579)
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
	cz = Fn14575(m, bu)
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
	d = Fn14568(m, ai, cI, cJ)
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
	g8 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[274])))
	bF = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[277])))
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
	dg = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[276])))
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
		gT = Fn14645(m, d, c)
		a = m.M
		f = gT
		goto b
	}
	gU = m.G38
	if c6 != gU {
		goto h
	}
	gV = Fn14646(m, d, c)
	a = m.M
	f = gV
	goto b
cd:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gX = m.G38
	if c7 == gX {
		gY = Fn14647(m, d, c)
		a = m.M
		f = gY
		goto b
	}
	gZ = m.G37
	if c7 != gZ {
		goto h
	}
	g0 = Fn14648(m, d, c)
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
	ho = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[274])))
	bJ = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[275])))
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
	df = Fn14575(m, bF)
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
	B = Fn14568(m, am, dp, dq)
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
	dG = Fn14575(m, bJ)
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
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[278])))
	hv = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	hw = m.G17
	if hv == hw {
		h = aN
		goto cq
	}
	dL = Fn14630(m, aN, hu)
	a = m.M
	if dL == 0 {
		e = dK
		goto a
	}
	h = dL
cq:
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[275])))
	S = Fn14567(m, hy)
	a = m.M
	if S != 0 {
		goto cr
	}
	e4 = h
	e5 = 189
	goto X
cs:
	eJ = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[274])))
	bL = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[275])))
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
	hJ = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[274])))
	bK = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[277])))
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
	D = Fn14649(m, S, g)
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
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[278])))
	hB = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	hC = m.G17
	if hB == hC {
		x = aO
		goto cx
	}
	dQ = Fn14630(m, aO, hA)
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
	hD = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[280])))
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
	ao = Fn14631(m, b+80, 4, hF+hG+37, dV<<(uint(dW)%32)>>(uint(dX)%32)+int32(uint32(dV)>>(uint(dY)%32))&dZ|(dU<<(uint(dW)%32)>>(uint(dX)%32)+int32(uint32(dU)>>(uint(dY)%32))&dZ))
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
	ap = Fn14568(m, hI, b+76, -2147483647)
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
	Fn14610(m, ap, 0)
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
	ed = Fn14575(m, bK)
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
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[278])))
	hQ = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	hR = m.G17
	if hQ == hR {
		i = aP
		goto cz
	}
	ei = Fn14630(m, aP, hP)
	a = m.M
	if ei == 0 {
		e = eh
		goto a
	}
	i = ei
cz:
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[277])))
	T = Fn14567(m, hT)
	a = m.M
	if T == 0 {
		J = i
		K = 0
		L = 192
		goto r
	}
	ej = 0
	F = Fn14649(m, T, c)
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
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[278])))
	hW = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	hX = m.G17
	if hW == hX {
		y = aQ
		goto aH
	}
	en = Fn14630(m, aQ, hV)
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
	hY = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[282])))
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
	ar = Fn14631(m, b+80, 4, h0+h1+32, es<<(uint(et)%32)>>(uint(eu)%32)+int32(uint32(es)>>(uint(ev)%32))&ew|(er<<(uint(et)%32)>>(uint(eu)%32)+int32(uint32(er)>>(uint(ev)%32))&ew))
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
	as = Fn14568(m, h3, b+76, -2147483647)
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
	Fn14610(m, as, 0)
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
	eM = Fn14575(m, bL)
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
	ia = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[274])))
	bM = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[277])))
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
	eS = Fn14575(m, bM)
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
