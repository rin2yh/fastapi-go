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
	Fn238(m, bc+112343, d, bc+2900)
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
	m.Env.PyErr_SetString(m, em, ek+122190)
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
	bj = m.Env.PyImport_AddModuleRef(m, bi+24444)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[2]))) = bj
	if bj == 0 {
		c = aF
		d = 1
		goto a
	}
	bk = m.G1
	bl = m.Env.PyImport_AddModuleRef(m, bk+78359)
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
	ep = m.Env.PyObject_SetAttrString(m, en, aG+104043, eo)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aI + 112348
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aI + 60639
	bo = b + 48
	er = m.Env.PyOS_snprintf(m, bo, int32(200), aI+90976, b+bn)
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
	bu = m.Env.PyBytes_FromStringAndSize(m, bt+122975, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[5]))) = bu
	if bu == 0 {
		c = bs
		d = 1
		goto a
	}
	bv = 0
	bw = m.G1
	bx = m.Env.PyUnicode_FromStringAndSize(m, bw+122975, bv)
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
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu+124928+aL))))
	z = bz
	au = ev | 65280
	w = aL + 1
aq:
	if au&1 == 0 {
		goto ar
	}
	ew = m.G1
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(ew+124928+w))))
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
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(eB+124672+ay))))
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
	bC = ey + 124928 + w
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
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(ez+124928+w+2))))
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
	m.Env.PyErr_SetString(m, im, ik+89267)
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
	eK = *(*int32)(unsafe.Add(a, uint32(eJ+884196+aT)))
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
	eN = int32(*(*int8)(unsafe.Add(a, uint32(eM+125592+aD))))
	bR = eN
aD:
	eQ = m.G1
	bS = m.Env.PyLong_FromLong(m, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eQ+884196+aC+484))) = bS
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
	bW = Fn228(m, 0, bV+634096, ac)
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
	e3 = m.Env.PyDict_GetItemString(m, aV, e2+112348)
	a = m.M
	if e3 != 0 {
		goto aJ
	}
	b0 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[0])))
	e5 = m.Env.PyDict_SetItemString(m, aV, b0+112348, e4)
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
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[18]))) = l + 884588
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[19]))) = l + 884568
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[20]))) = l + 884544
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
	*(*int32)(unsafe.Add(a, uint32(eE+884196+ay+156))) = aA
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
	eP = *(*int32)(unsafe.Add(a, uint32(eO+125616+aC+32)))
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
	q = Fn235(m, ad+634032, f9, ga, gb, gc)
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
	r = Fn235(m, ae+634048, gj, gk, gl, gm)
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
	s = Fn235(m, af+634064, gu, gv, gw, gx)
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
	t = Fn235(m, ag+634080, gE, gF, gG, gH)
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
	m.Env.PyErr_SetString(m, iu, is+112343)
	a = m.M
	goto c
al:
	eh = 0
	goto am
}
func Fn685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, b, P, aM, q, Q, z, R, A, S, B, aN, aO, C, T, D int32
	var U, r, aP, aQ, aR, E, aS, aT, V, F, G, W, aU, X, Y, H int32
	var h, i, aV, aW, aX, aY, Z, aa, aZ, I, a0, J, a1, k, ab, ac int32
	var a2, a3, a4, ad, c, a5, ae, a6, af, a7, a8, j, a9, ba, l, n int32
	var ag, ah, K, L, ai, aj, g, e, s, t, d, ak, al, am, an, ao int32
	var ap, bb, bc, bd, be, aq, ar, as, at, bf, N, au, bg, bh, bi, O int32
	var av, bj, bk, aw, ax, ay, az, aA, aB, f, u, aC, aD, v, aE, aF int32
	var o, w, bl, bm, bn, x, aG, aH, y, aI, aJ, aK, p int32
	var bo int64
	_, _ = aR, bn
	aL = m.G0
	b = aL - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	P = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	bo = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bo
	if l3 == 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto l
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto m
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 48440
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 30144
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+122397, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aK = m.G1
	Fn388(m, aK+48421, 1815, aK+2351)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 48440
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 30144
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, w+122397, b+32)
	a = m.M
	goto c
x:
	o = h + 2
	goto b
y:
	o = h + 3
	goto b
f:
	aa = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a0 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[79])))
	J = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[80])))
	a1 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a0, J, a1)
	a = m.M
	if k == 0 {
		goto z
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		c = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ab + 1
	c = k
n:
	a5 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[81])))
	a6 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if af == 0 {
		goto A
	}
	a7 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, I, ae)
	a = m.M
	j = a7
B:
	if j == 0 {
		goto C
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = m.G43
	if a9 == ba {
		goto D
	}
	g = c
	e = 0
	s = b + 68
	t = -2147483646
i:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	d = Fn399(m, g, s, t)
	a = m.M
	if e == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if d == 0 {
		goto a
	}
	bb = m.G31
	if d == bb {
		goto q
	}
	bc = m.G30
	if d == bc {
		goto q
	}
	bd = m.G5
	if d != bd {
		goto E
	}
q:
	be = m.G31
	ar = base.B2i32(d == be)
F:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if ar == 0 {
		goto G
	}
	bf = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[82])))
	au = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < au {
		f = N
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = au + 1
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[82])))
	f = bh
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		p = f
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		p = f
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		p = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = f
	goto e
s:
	V = (2 - l2) & 3
	if V == 0 {
		H = l2
		goto H
	}
	F = l2
	G = b + 56 + l2<<2
	W = V
I:
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	if aU == 0 {
		o = F
		goto b
	}
	X = F + 1
	Y = W + -1
	if Y != 0 {
		F = X
		G = G + 4
		W = Y
		goto I
	}
	H = X
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = H
	i = b + 56 + H<<2
J:
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if aV == 0 {
		o = h
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aW != 0 {
		goto K
	}
	o = h + 1
	goto b
u:
	E = 0
	aS = m.G1
	aT = Fn524(m, l3, Q, b+64, E, b+56, l2, q, aS+48440, E)
	a = m.M
	if aT < E {
		goto c
	}
	goto s
l:
	if l2 != 2 {
		goto w
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto f
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	B = 0
	aN = m.G1
	aO = Fn524(m, l3, Q, b+64, B, b+56, l2, q, aN+48440, B)
	a = m.M
	if aO < B {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
v:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto m
K:
	aX = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aX == 0 {
		goto x
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aY == 0 {
		goto y
	}
	Z = h + 4
	if Z != 2 {
		h = Z
		i = i + 16
		goto J
	}
	goto f
a:
	aB = m.G1
	Fn388(m, aB+48421, 1817, aB+2351)
	a = m.M
	f = 0
	goto g
z:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto P
	}
	a2 = m.G11
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_GivenExceptionMatches(m, ac, a3)
	a = m.M
	if a4 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ad = Fn410(m, J)
	a = m.M
	if ad == 0 {
		goto a
	}
	c = ad
	goto n
A:
	a8 = m.Env.PyObject_GetAttr(m, I, ae)
	a = m.M
	j = a8
	goto B
t:
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto a
C:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto a
	}
	aA = c
	goto t
D:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ag + 1
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ah + 1
R:
	K = 3
	L = b + 64
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		g = l
		e = n
		s = L
		t = K
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		g = l
		e = n
		s = L
		t = K
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = l
	e = n
	s = L
	t = K
	goto i
S:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax == 0 {
		aA = d
		goto t
	}
	goto a
E:
	aq = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aq < 0 {
		goto S
	}
	ar = aq
	goto F
G:
	bi = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[83])))
	av = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < av {
		f = O
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = av + 1
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[83])))
	f = bk
	goto g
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
	iR = *(*int64)(unsafe.Add(a, uint32(cW)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(cW)+uint32(_consts[85])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 70595
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av + 30144
	g0 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aR
	}
	c8 = av + 6181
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
	g3 = m.Env.PyErr_Format(m, g2, av+122397, b)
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
	Fn388(m, gQ+70576, 3713, gQ+2351)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bS + 70595
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bS + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bS + 30144
	iO = m.G10
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = m.Env.PyErr_Format(m, iP, bS+122397, b+32)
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
	b6 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[88])))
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
	b9 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[86])))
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
	K = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[87])))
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
	Fn388(m, gp+70576, u, gp+2351)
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
	gT = Fn524(m, l3, l1+l2<<2, b+80, b1, b+64, l2, bX, gS+70595, b1)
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
	c8 = av + 7131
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
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[89])))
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
	dZ = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[90])))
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
	d1 = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[82])))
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
	cd = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[91])))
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
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[92])))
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
	ee = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[93])))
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
	em = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[93])))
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
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[94])))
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
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[95])))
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
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[91])))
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
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[92])))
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
	e1 = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[81])))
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
	e3 = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[93])))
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
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[82])))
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
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[96])))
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
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[82])))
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
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[97])))
	o = Fn382(m, ir)
	a = m.M
	if o == fs {
		goto aG
	}
	is = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[98])))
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
	iw = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[99])))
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
	co = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[96])))
	fE = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < fE {
		A = co
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = fE + 1
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[96])))
	A = iE
e:
	iF = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[90])))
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
	hI = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hI
	j2 = *(*int64)(unsafe.Add(a, uint32(cX)+uint32(_consts[101])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a0 + 56225
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a0 + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a0 + 30144
	hL = m.G10
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.Env.PyErr_Format(m, hM, a0+122397, b+16)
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
	Fn1370(m, hE+56211, 644, hE+2711)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bA + 56225
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bA + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bA + 30144
	jZ = m.G10
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = m.Env.PyErr_Format(m, j0, bA+122397, b+48)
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
	Fn1370(m, c9+56211, 646, c9+2711)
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
	hP = Fn1495(m, l3, cY, b+80, bI, b+72, l2, aZ, hO+56225, bI)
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
	hK = Fn1495(m, l3, cY, b+80, bF, b+72, l2, aZ, hJ+56225, bF)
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
	bM = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[102])))
	da = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < da {
		a2 = bM
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = da + 1
	hW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[102])))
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
	in = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[103])))
	a6 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[104])))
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
	dV = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[105])))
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
	K = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[106])))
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
	Fn1370(m, hh+56211, bw, hh+2711)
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
	Fn1370(m, hi+56211, cT, hi+2711)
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
	h7 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[103])))
	bU = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[104])))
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
	du = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[107])))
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
	I = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[108])))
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
	el = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[109])))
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
	ep = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[110])))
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
	ev = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[111])))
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
	eD = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[111])))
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
	i7 = m.Env.PyErr_Format(m, i6, i4+83734, b)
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
	eM = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[112])))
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
	jt = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[103])))
	b7 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[104])))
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
	eY = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[105])))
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
	b6 = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[113])))
	eL = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < eL {
		B = b6
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = eL + 1
	jj = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[113])))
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
	R = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[114])))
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
	e3 = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[112])))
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
	O = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[106])))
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
	an = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[115])))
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
func Fn6492(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, fn, b, c, fo, fp, fq, bL, bM, fr, fs, ft, aS, J, fu, bN int32
	var aT, bO, aU, bP, fv, bQ, bR, bS, fw, aV, fx, ad, bT, bU, fy, fz int32
	var fA, aW, fB, fC, fD, bV, fE, bW, fF, aX, fG, fH, aY, aZ, a0, bX int32
	var bY, bZ, D, fI, fJ, O, P, b0, b1, a1, b2, b3, E, K, aq, ar int32
	var b4, L, b5, b6, b7, b8, b9, ca, fK, cb, a2, fL, cc, fM, fN, cd int32
	var ce, cf, cg, fO, ch, a3, fP, ci, fQ, fR, g, cj, ck, cl, fS, fT int32
	var Q, cm, a4, cn, co, cp, cq, cr, cs, ct, fU, fV, fW, as, cu, cv int32
	var fX, a5, cw, fY, cx, a6, fZ, cy, f0, f1, h, cz, cA, f2, f3, f4 int32
	var ae, cB, a7, cC, cD, cE, cF, cG, cH, cI, at, cJ, cK, cL, au, cM int32
	var cN, cO, av, cP, cQ, cR, f5, cS, a8, f6, cT, cU, cV, o, cW, cX int32
	var f7, f8, R, cY, a9, cZ, c0, c1, c2, c3, c4, c5, ba, c6, c7, aw int32
	var c8, c9, f9, da, bb, ga, db, gb, gc, u, gd, ge, dc, gf, dd, gg int32
	var gh, v, gi, de, df, gj, dg, bc, gk, dh, gl, gm, i, gn, af, gp int32
	var gq, bd, di, dj, be, gr, gs, bf, S, dk, dl, gt, dm, gu, gv, dn int32
	var bg, gw, gx, gy, gz, gA, bh, gB, p, do, w, ag, gC, dp, dq, bi int32
	var dr, ah, ds, bj, dt, q, r, s, gD, du, bk, gE, dv, gF, gG, x int32
	var gH, dw, gI, dx, gJ, gK, y, dy, dz, gL, dA, bl, gM, dB, gN, gO int32
	var j, gP, gQ, bm, dC, dD, bn, gR, T, bo, dE, dF, gS, dG, gT, gU int32
	var dH, bp, gV, gW, gX, gY, dI, bq, ai, dJ, dK, dL, dM, dN, dO, dP int32
	var gZ, g0, g1, g2, g3, g4, ax, dQ, dR, U, br, V, bs, bt, W, bu int32
	var dS, ay, dT, dU, dV, dW, dX, dY, dZ, X, az, aA, g5, g6, aB, d0 int32
	var d1, d2, d3, d4, d5, bv, z, F, G, H, g7, bw, g8, g9, ha, aj int32
	var d6, d7, d8, d9, ea, eb, ec, hb, aC, ed, ee, hc, Y, ef, hd, eg int32
	var A, aD, eh, ei, B, ej, aE, ek, el, bx, em, he, N, I, hf, en int32
	var hg, hh, hi, hj, hk, by, eo, bz, ep, hl, eq, bA, er, hm, hn, bB int32
	var es, Z, et, ho, eu, bC, hp, ev, hq, hr, l, ew, ex, hs, ht, hu int32
	var aF, ey, bD, ez, eA, eB, eC, eD, eE, aG, hv, aa, hw, aH, eF, eG int32
	var eH, eI, eJ, eK, bE, bF, ab, eL, C, bG, hx, eM, eN, bH, eO, ak int32
	var eP, bI, eQ, al, eR, am, bJ, eS, eT, eU, eV, aI, eW, eX, eY, eZ int32
	var e0, e1, ac, aJ, aK, hy, hz, aL, e2, e3, e4, e5, e6, e7, bK, n int32
	var t, e8, aM, hA, aN, aO, e9, fa, fb, fc, hB, hC, fd, fe, hD, hE int32
	var d, e, f, aP, ff, fg, an, ao, ap, aQ, fh, fi, aR, fj, fk, hF int32
	var hG, hH, fl int32
	var fm int64
	_, _, _ = g6, hw, hz
	k = 0
	fn = m.G0
	b = fn - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fo {
	case 0:
		goto aC
	case 1:
		goto aD
	case 2:
		goto aE
	case 3:
		goto aF
	case 4:
		goto aG
	default:
		fl = k
	}
aH:
	m.G0 = b + 48
	return fl
e:
	hH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fl = hH
	goto aH
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6332(m, l0)
	a = m.M
	goto e
f:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aQ == 0 {
		goto k
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fh {
		goto k
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fi
	if fi != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
k:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aR == 0 {
		goto l
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fj {
		goto l
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fk
	if fk != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
l:
	hF = *(*int32)(unsafe.Add(a, uint32(an)+88))
	if hF == 0 {
		goto j
	}
	hG = m.G1
	Fn6495(m)
	a = m.M
	Fn6319(m, hG+52471, ao, ap)
	a = m.M
	goto j
a:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aP == 0 {
		an = d
		ao = e
		ap = f
		goto f
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ff {
		an = d
		ao = e
		ap = f
		goto f
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fg
	if fg != 0 {
		an = d
		ao = e
		ap = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	an = d
	ao = e
	ap = f
	goto f
c:
	e8 = *(*int32)(unsafe.Add(a, uint32(n)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(e8)))
	hA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(e8))) = hA
	aN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aM == 0 {
		goto m
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < e9 {
		goto m
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fa
	if fa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
m:
	if aO == 0 {
		goto n
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fb {
		goto n
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fc
	if fc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
n:
	hB = m.G1
	if aN != 0 {
		goto aI
	}
	d = n
	e = t
	f = hB + 2662
	goto a
g:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ej
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aE == ej {
		goto o
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ek {
		goto o
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = el
	if el != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
o:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bx
	em = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	he = m.G70
	if em == bx {
		n = l1
		t = B
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(em)+4))
	I = *(*int32)(unsafe.Add(a, uint32(he)))
	if N == I {
		goto p
	}
	hf = *(*int32)(unsafe.Add(a, uint32(I)+4))
	en = *(*int32)(unsafe.Add(a, uint32(hf)+84))
	if en&67108864 == 0 {
		goto aJ
	}
	hg = Fn6484(m, N, I)
	a = m.M
	bB = hg
Z:
	if bB == 0 {
		n = l1
		t = B
		goto c
	}
p:
	es = m.G1
	Fn6319(m, es+52424, B, es+2662)
	a = m.M
	Fn6478(m, l1, b+28, b+20, b+24)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	et = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < et {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = et + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	ho = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[116])))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hp = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(hp)+72))
	if ev == 0 {
		goto aL
	}
	hq = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, bC, eu)
	a = m.M
	l = hq
aM:
	ew = 143
	if l == 0 {
		bF = ew
		goto aa
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ex {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ex + 1
aN:
	hs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hs
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	aF = m.Env.PyObject_VectorcallMethod(m, hu, b, int32(-2147483646), int32(0))
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ey {
		goto q
	}
	bD = ey + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		eA = bD
		goto aO
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ez {
		goto q
	}
	eA = ez
aO:
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eB
	if eB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if aF == 0 {
		bF = ew
		goto aa
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eC {
		goto ab
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eD
	if eD != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ab:
	eE = m.Env.PyThreadState_Get(m)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hv = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if hv == aa {
		goto aP
	}
	hw = m.Env.PyException_SetTraceback(m, Z, aa)
	a = m.M
aP:
	aH = *(*int32)(unsafe.Add(a, uint32(eE)+88))
	*(*int32)(unsafe.Add(a, uint32(eE)+88)) = Z
	if aH == 0 {
		goto r
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eF {
		goto r
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eG
	if eG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
r:
	if aG == 0 {
		goto s
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eH {
		goto s
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eI
	if eI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
s:
	if aa == 0 {
		goto t
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eJ {
		goto t
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eK
	if eK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
t:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bE
	bF = 144
aa:
	ab = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	C = *(*int32)(unsafe.Add(a, uint32(eL)))
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(eL))) = bG
	if C == bG {
		goto aQ
	}
	hx = m.G5
	if C != hx {
		goto aR
	}
aQ:
	if C == 0 {
		goto u
	}
	eM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eM {
		goto u
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eN
	if eN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
u:
	eQ = 0
	al = eQ
	eR = bG
	am = eQ
aS:
	Fn6478(m, ab, b+16, b+12, b+8)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eS {
		goto ac
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eT
	if eT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
ac:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eR
	if aI == eU {
		goto v
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eW {
		goto v
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eX
	if eX != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
v:
	if am == 0 {
		goto w
	}
	eY = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eY {
		goto w
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eZ
	if eZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
w:
	if al == 0 {
		goto x
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e0 {
		goto x
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = e1
	if e1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
x:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aK == 0 {
		goto ad
	}
	hy = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	if hy == ac {
		goto ad
	}
	hz = m.Env.PyException_SetTraceback(m, aK, ac)
	a = m.M
ad:
	aL = *(*int32)(unsafe.Add(a, uint32(ab)+88))
	*(*int32)(unsafe.Add(a, uint32(ab)+88)) = aK
	if aL == 0 {
		goto y
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e2 {
		goto y
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = e3
	if e3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
y:
	if aJ == 0 {
		goto z
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e4 {
		goto z
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e5
	if e5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
z:
	if ac == 0 {
		goto A
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < e6 {
		goto A
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = e7
	if e7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
A:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bK
	n = ab
	t = bF
	goto c
d:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aD == 0 {
		B = A
		goto g
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eh {
		B = A
		goto g
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ei
	if ei != 0 {
		B = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	B = A
	goto g
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y
	ef = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ef {
		eg = Y
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ef + 1
	hd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eg = hd
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eg
	goto j
ae:
	d6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d6 {
		goto af
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d7
	if d7 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d8 {
		goto ag
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d9
	if d9 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	ea = Fn6494(m, l0, aj, b+44)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eb {
		goto ah
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ec
	if ec != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	hb = m.G1
	if ea == 1 {
		goto aU
	}
	if ea == 0 {
		goto aV
	}
	d = l1
	e = af
	f = hb + 2662
	goto a
b:
	Fn6477(m, z, G, H, F)
	a = m.M
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn6288(m, g7)
	a = m.M
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bw
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn6288(m, g8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bw
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn6288(m, g9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bw
	ha = m.G1
	d = z
	e = 158
	f = ha + 2662
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = br
	dS = *(*int32)(unsafe.Add(a, uint32(U)+92))
	ay = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bu
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dT
	if ay == dT {
		goto D
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dU {
		goto D
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dV
	if dV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
D:
	if W == 0 {
		goto E
	}
	dW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dW {
		goto E
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dX
	if dX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
E:
	if V == 0 {
		goto F
	}
	dY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dY {
		goto F
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dZ
	if dZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
F:
	X = *(*int32)(unsafe.Add(a, uint32(b)+40))
	az = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aA == 0 {
		goto ai
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if g5 == X {
		goto ai
	}
	g6 = m.Env.PyException_SetTraceback(m, aA, X)
	a = m.M
ai:
	aB = *(*int32)(unsafe.Add(a, uint32(U)+88))
	*(*int32)(unsafe.Add(a, uint32(U)+88)) = aA
	if aB == 0 {
		goto G
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d0 {
		goto G
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d1
	if d1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
G:
	if az == 0 {
		goto H
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d2 {
		goto H
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = d3
	if d3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
H:
	if X == 0 {
		goto I
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d4 {
		goto I
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d5
	if d5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
I:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bv
	d = U
	e = bs
	f = bt
	goto a
h:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(p)+92))
	w = *(*int32)(unsafe.Add(a, uint32(do)))
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(do))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag
	if w == ag {
		goto aW
	}
	gC = m.G5
	if w != gC {
		goto aX
	}
aW:
	if w == 0 {
		goto J
	}
	dp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dp {
		goto J
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dq
	if dq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	dt = 0
	q = dt
	r = dt
	s = ag
aY:
	Fn6478(m, p, b+32, b+36, b+40)
	a = m.M
	gD = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[118])))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gE = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(gE)+72))
	if dv == 0 {
		goto aZ
	}
	gF = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, bk, du)
	a = m.M
	x = gF
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	if x == 0 {
		z = p
		F = q
		G = r
		H = s
		goto b
	}
	gH = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[119])))
	gI = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if dx == 0 {
		goto a1
	}
	gJ = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, x, dw)
	a = m.M
	y = gJ
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	if y == 0 {
		z = p
		F = q
		G = r
		H = s
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dy {
		goto aj
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dz
	if dz != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aj:
	gL = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[120])))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gM = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(gM)+72))
	if dB == 0 {
		goto a3
	}
	gN = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, bl, dA)
	a = m.M
	j = gN
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if j == 0 {
		z = p
		F = q
		G = r
		H = s
		goto b
	}
	gP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gQ = m.G21
	if gP != gQ {
		goto a5
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bm {
		dD = bm
		goto a6
	}
	dC = bm + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = dC
	dD = dC
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	T = j
	bo = dD
a7:
	if 1073741823 < bo {
		goto ak
	}
	dE = bo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dE
	if dE != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ak:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dF
	gS = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(gS)+64))
	if dG == dF {
		goto a8
	}
	gT = m.G1
	gU = m.Env.Py_EnterRecursiveCall(m, gT+19140)
	a = m.M
	if gU != 0 {
		goto K
	}
	dH = 0
	bp = m.T0[dG].(func(*base.Module, int32, int32, int32) int32)(m, y, T, dH)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bp == dH {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bp
	ai = bp
ba:
	dJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dJ {
		goto al
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dK
	if dK != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dL {
		goto am
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dM
	if dM != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	dN = Fn6494(m, l0, ai, b+44)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dO {
		goto an
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dP
	if dP != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if dN == 1 {
		goto bb
	}
	if dN != 0 {
		z = p
		F = q
		G = r
		H = s
		goto b
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	g0 = m.G1
	U = p
	br = gZ
	V = q
	bs = 153
	bt = g0 + 2662
	W = r
	bu = s
	goto C
ao:
	f9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[118])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ga = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	db = *(*int32)(unsafe.Add(a, uint32(ga)+72))
	if db == 0 {
		goto bc
	}
	gb = m.T0[db].(func(*base.Module, int32, int32) int32)(m, bb, da)
	a = m.M
	u = gb
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	gd = m.G1
	if u != 0 {
		goto be
	}
	d = l1
	e = 158
	f = gd + 2662
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a5
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cw
	fY = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[116])))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fZ = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(fZ)+72))
	if cy == cw {
		goto bf
	}
	f0 = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, a6, cx)
	a = m.M
	h = f0
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	cz = 146
	if h == 0 {
		n = l1
		t = cz
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cA {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cA + 1
bh:
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f2
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	ae = m.Env.PyObject_VectorcallMethod(m, f4, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
	cB = *(*int32)(unsafe.Add(a, uint32(h)))
	if cB < 1073741824 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
M:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cF
	if ae == cF {
		n = l1
		t = cz
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cG {
		goto ap
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cH
	if cH != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ap:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cI
	at = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if at == cI {
		goto N
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cJ {
		goto N
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cK
	if cK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
N:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cL
	au = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if au == cL {
		goto O
	}
	cM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cM {
		goto O
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cN
	if cN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
O:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cO
	av = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if av == cO {
		goto P
	}
	cP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cP {
		goto P
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cQ
	if cQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
P:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cR
	f5 = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[122])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f6 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if cT == cR {
		goto bj
	}
	cU = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, a8, cS)
	a = m.M
	if cU == 0 {
		goto h
	}
	o = cU
bk:
	cW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cW {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cW + 1
bl:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cX
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	R = m.Env.PyObject_VectorcallMethod(m, f8, b, int32(-2147483647), cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	cY = *(*int32)(unsafe.Add(a, uint32(o)))
	if cY < 1073741824 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
Q:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c2
	if R == c2 {
		goto h
	}
	c3 = Fn6494(m, l0, R, b+44)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c4 {
		goto aq
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c5
	if c5 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aq:
	if c3 == 1 {
		goto bn
	}
	if c3 != 0 {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c6 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < c6 {
		goto ar
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = c7
	if c7 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto ao
as:
	fI = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fJ = m.G43
	if fI == fJ {
		goto bo
	}
	E = 0
	K = D
	aq = -2147483648
	ar = b + 4
R:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	L = Fn6312(m, K, ar, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	if E == b4 {
		goto S
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b5 {
		goto S
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b6
	if b6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b7 {
		goto at
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b8
	if b8 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
at:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b9
	ca = 140
	if L == b9 {
		A = ca
		goto d
	}
	fK = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[122])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fL = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(fL)+76))
	if cc == 0 {
		goto bp
	}
	fM = m.T0[cc].(func(*base.Module, int32, int32, int32) int32)(m, a2, cb, L)
	a = m.M
	cd = fM
bq:
	if cd < 0 {
		A = ca
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ce {
		goto au
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cf
	if cf != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
au:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cg
	fO = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[118])))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fP = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(fP)+72))
	if ci == cg {
		goto br
	}
	fQ = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, a3, ch)
	a = m.M
	g = fQ
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	cj = 141
	if g == 0 {
		A = cj
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ck {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ck + 1
bt:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cl
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Q = m.Env.PyObject_VectorcallMethod(m, fT, b, int32(-2147483647), cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	if cm < 1073741824 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
T:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cq
	if Q == cq {
		A = cj
		goto d
	}
	cr = Fn6494(m, l0, Q, b+44)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cs {
		goto av
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ct
	if ct != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
av:
	if cr == 1 {
		goto bv
	}
	if cr == 0 {
		goto bw
	}
	B = 141
	goto g
aw:
	A = 140
	goto d
aG:
	fF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aX
	fG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fm = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = fm
	aY = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aX
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = fm
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fF
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fH
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fG
	if l2 == aX {
		z = l1
		F = aY
		G = aZ
		H = a0
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bZ {
		U = l1
		br = l2
		V = aY
		bs = bY
		bt = bX
		W = aZ
		bu = a0
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bZ + 1
	U = l1
	br = l2
	V = aY
	bs = bY
	bt = bX
	W = aZ
	bu = a0
	goto C
aF:
	fE = m.G1
	if l2 != 0 {
		goto bx
	}
	d = l1
	e = 158
	f = fE + 2662
	goto a
aE:
	if l2 == 0 {
		goto h
	}
	goto ao
aD:
	fB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	fC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fB
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fD
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fC
	if l2 != 0 {
		goto by
	}
	A = 141
	goto d
aC:
	fp = m.G5
	if l2 == fp {
		goto bz
	}
	fq = m.G1
	bL = 138
	if l2 != 0 {
		goto bA
	}
	d = l1
	e = bL
	f = fq + 2662
	goto a
bz:
	ft = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aS = ft
bB:
	J = *(*int32)(unsafe.Add(a, uint32(aS)))
	if J == 0 {
		goto bC
	}
	fu = m.G5
	if J != fu {
		goto bD
	}
bC:
	bN = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if bN != 0 {
		aS = bN
		goto bB
	}
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aT
	bQ = aT
bE:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bQ
	bS = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[125])))
	aV = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[126])))
	fx = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fw, aV, fx)
	a = m.M
	if ad == bR {
		goto bF
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bT {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bT + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	D = ad
	goto as
bA:
	bM = m.G1
	fr = m.G10
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	m.Env.PyErr_SetString(m, fs, bM+77816)
	a = m.M
	d = l1
	e = bL
	f = bM + 2662
	goto a
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	bO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bO {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bO + 1
bH:
	aU = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aU
	bP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bP {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bP + 1
bI:
	fv = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	bQ = fv
	goto bE
bF:
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto ax
	}
	fy = m.G11
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = m.Env.PyErr_GivenExceptionMatches(m, bU, fz)
	a = m.M
	if fA != 0 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto aw
ax:
	aW = Fn6322(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aW
	if aW != 0 {
		D = aW
		goto as
	}
	goto aw
bJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
by:
	bV = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bV {
		a5 = l2
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bV + 1
	a5 = l2
	goto L
bx:
	bW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bW {
		Y = l2
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bW + 1
	Y = l2
	goto B
bo:
	O = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int32)(unsafe.Add(a, uint32(D)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = b0 + 1
bK:
	b1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b1 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = b1 + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P
	a1 = 1
	b2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b2 {
		E = O
		K = P
		aq = a1
		ar = b
		goto R
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b3
	if b3 != 0 {
		E = O
		K = P
		aq = a1
		ar = b
		goto R
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	E = O
	K = P
	aq = a1
	ar = b
	goto R
bp:
	fN = m.Env.PyObject_SetAttr(m, a2, cb, L)
	a = m.M
	cd = fN
	goto bq
br:
	fR = m.Env.PyObject_GetAttr(m, a3, ch)
	a = m.M
	g = fR
	goto bs
bu:
	a4 = cm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 == 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	co = a4
bN:
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cp
	if cp != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto T
bM:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cn {
		goto T
	}
	co = cn
	goto bN
bw:
	fX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	a5 = fX
	goto L
bv:
	fU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fW
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if as == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cu = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cu {
		goto U
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cv
	if cv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto e
bf:
	f1 = m.Env.PyObject_GetAttr(m, a6, cx)
	a = m.M
	h = f1
	goto bg
bi:
	a7 = cB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	if a7 == 0 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	cD = a7
bP:
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cE
	if cE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto M
bO:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	cC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cC {
		goto M
	}
	cD = cC
	goto bP
bj:
	cV = m.Env.PyObject_GetAttr(m, a8, cS)
	a = m.M
	if cV == 0 {
		goto h
	}
	o = cV
	goto bk
bm:
	a9 = cY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 == 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	c0 = a9
bR:
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c1
	if c1 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto Q
bQ:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cZ {
		goto Q
	}
	c0 = cZ
	goto bR
bn:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aw == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c8 {
		goto V
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = c9
	if c9 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto e
bc:
	gc = m.Env.PyObject_GetAttr(m, bb, da)
	a = m.M
	u = gc
	goto bd
be:
	ge = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[119])))
	gf = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if dd == 0 {
		goto bS
	}
	gg = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, u, dc)
	a = m.M
	v = gg
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	gi = m.G1
	if v != 0 {
		goto bU
	}
	an = l1
	ao = 158
	ap = gi + 2662
	goto f
bS:
	gh = m.Env.PyObject_GetAttr(m, u, dc)
	a = m.M
	v = gh
	goto bT
bU:
	de = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < de {
		goto ay
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = df
	if df != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ay:
	gj = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[120])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gk = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(gk)+72))
	if dh == 0 {
		goto bV
	}
	gl = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, bc, dg)
	a = m.M
	i = gl
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	gn = m.G1
	af = 158
	if i != 0 {
		goto bX
	}
	d = l1
	e = af
	f = gn + 2662
	goto a
bV:
	gm = m.Env.PyObject_GetAttr(m, bc, dg)
	a = m.M
	i = gm
	goto bW
bX:
	gp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gq = m.G21
	if gp != gq {
		goto bY
	}
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		dj = bd
		goto bZ
	}
	di = bd + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = di
	dj = di
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	bf = dj
	S = i
b0:
	if 1073741823 < bf {
		goto az
	}
	dk = bf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dk
	if dk != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
az:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dl
	gt = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(gt)+64))
	if dm == dl {
		goto b1
	}
	gu = m.G1
	gv = m.Env.Py_EnterRecursiveCall(m, gu+19140)
	a = m.M
	if gv != 0 {
		goto W
	}
	dn = 0
	bg = m.T0[dm].(func(*base.Module, int32, int32, int32) int32)(m, v, S, dn)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bg == dn {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bg
	aj = bg
	goto ae
bY:
	be = m.Env.PySequence_Tuple(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = be
	gr = m.G1
	if be == 0 {
		d = l1
		e = af
		f = gr + 2662
		goto a
	}
	gs = *(*int32)(unsafe.Add(a, uint32(i)))
	bf = gs
	S = be
	goto b0
b1:
	bh = m.Env.PyObject_Call(m, v, S, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bh
	gB = m.G1
	if bh != 0 {
		aj = bh
		goto ae
	}
	d = l1
	e = af
	f = gB + 2662
	goto a
W:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	gA = m.G1
	d = l1
	e = af
	f = gA + 2662
	goto a
b2:
	gw = m.Env.PyErr_Occurred(m)
	a = m.M
	if gw != 0 {
		goto W
	}
	gx = m.G1
	gy = m.G12
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	m.Env.PyErr_SetString(m, gz, gx+55227)
	a = m.M
	goto W
aX:
	bi = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < dr {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = dr + 1
b3:
	ah = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if ah != 0 {
		goto b4
	}
	bj = 0
aA:
	q = bj
	r = bi
	s = w
	goto aY
b4:
	ds = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ds {
		bj = ah
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ds + 1
	bj = ah
	goto aA
aZ:
	gG = m.Env.PyObject_GetAttr(m, bk, du)
	a = m.M
	x = gG
	goto a0
a1:
	gK = m.Env.PyObject_GetAttr(m, x, dw)
	a = m.M
	y = gK
	goto a2
a3:
	gO = m.Env.PyObject_GetAttr(m, bl, dA)
	a = m.M
	j = gO
	goto a4
a5:
	bn = m.Env.PySequence_Tuple(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bn
	if bn == 0 {
		z = p
		F = q
		G = r
		H = s
		goto b
	}
	gR = *(*int32)(unsafe.Add(a, uint32(j)))
	T = bn
	bo = gR
	goto a7
a8:
	dI = 0
	bq = m.Env.PyObject_Call(m, y, T, dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bq
	if bq == dI {
		z = p
		F = q
		G = r
		H = s
		goto b
	}
	ai = bq
	goto ba
K:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	z = p
	F = q
	G = r
	H = s
	goto b
a9:
	gV = m.Env.PyErr_Occurred(m)
	a = m.M
	if gV != 0 {
		goto K
	}
	gW = m.G1
	gX = m.G12
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	m.Env.PyErr_SetString(m, gY, gW+55227)
	a = m.M
	goto K
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = q
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g3
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 657129996288
	g4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g4 + 2662
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ax == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dQ {
		goto X
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dR
	if dR != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	goto e
aV:
	hc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Y = hc
	goto B
aU:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aC == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ed = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ed {
		goto Y
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ee
	if ee != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto e
aJ:
	hh = *(*int32)(unsafe.Add(a, uint32(N)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+84))
	if -1 < hi {
		goto i
	}
	if -1 < en {
		goto i
	}
	hj = *(*int32)(unsafe.Add(a, uint32(N)+84))
	if hj&1073741824 == 0 {
		goto i
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(I)+87)))
	if hk&64 == 0 {
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(N)+172))
	if by == 0 {
		goto b5
	}
	eo = *(*int32)(unsafe.Add(a, uint32(by)+8))
	if eo < 1 {
		n = l1
		t = B
		goto c
	}
	bz = by + 16
	ep = eo
b6:
	hl = *(*int32)(unsafe.Add(a, uint32(bz)))
	if hl == I {
		goto p
	}
	eq = ep + -1
	if eq == 0 {
		n = l1
		t = B
		goto c
	}
	bz = bz + 4
	ep = eq
	goto b6
i:
	hn = m.Env.PyErr_GivenExceptionMatches(m, N, I)
	a = m.M
	bB = hn
	goto Z
b5:
	bA = N
b7:
	if bA == 0 {
		goto b8
	}
	er = *(*int32)(unsafe.Add(a, uint32(bA)+128))
	if er != I {
		bA = er
		goto b7
	}
	goto p
b8:
	hm = m.G14
	bB = base.B2i32(I == hm)
	goto Z
aL:
	hr = m.Env.PyObject_GetAttr(m, bC, eu)
	a = m.M
	l = hr
	goto aM
aR:
	bH = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eO {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eO + 1
b9:
	ak = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ak != 0 {
		goto ca
	}
	bI = 0
aB:
	al = bI
	eR = C
	am = bH
	goto aS
ca:
	eP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eP {
		bI = ak
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = eP + 1
	bI = ak
	goto aB
aI:
	hC = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(aN)))
	if !(fd <= 1073741823) {
		d = n
		e = t
		f = hC + 2662
		goto a
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fe
	hD = m.G1
	if fe != 0 {
		d = n
		e = t
		f = hD + 2662
		goto a
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	hE = m.G1
	d = n
	e = t
	f = hE + 2662
	goto a
}
func Fn8127(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bh, fk, b, d, fl, fm, bi, fn, fo, fp, fq, fr, X, fs, ft, fu int32
	var fv, bj, bk, bl, fw, fx, ay, bm, aK, bn, bo, Y, fy, fz, fA, fB int32
	var bp, bq, Z, fC, fD, fE, fF, br, bs, bt, fG, az, fH, g, bu, bv int32
	var fI, fJ, fK, bw, bx, by, fL, fM, fN, bz, i, fO, bA, fP, bB, fQ int32
	var fR, j, bC, bD, fS, bE, fT, bF, fU, fV, aa, bG, bH, k, fW, bI int32
	var fX, bJ, fY, fZ, l, bK, bL, bM, f0, bN, f1, bO, f2, f3, ab, bP int32
	var bQ, bR, bS, bT, ac, bU, f4, aL, f5, ad, bV, bW, f6, f7, f8, bX int32
	var n, f9, bY, ga, bZ, gb, gc, o, b0, b1, gd, ge, aM, aN, b2, b3 int32
	var b4, b5, O, ae, b6, b7, gf, b8, b9, ca, cb, cc, aO, cd, ce, cf int32
	var gg, aP, gh, af, cg, ch, gi, gj, gk, ci, E, ag, gl, gm, cj, ck int32
	var cl, gn, cm, aQ, gp, cn, gq, gr, e, co, gs, aR, gt, ah, cp, cq int32
	var gu, gv, gw, cr, p, gx, cs, gy, ct, gz, gA, F, aA, cu, cv, f int32
	var cw, cx, gB, gC, cy, gD, cz, gE, cA, cB, cC, cD, gF, cE, cF, gG int32
	var gH, cG, gI, cH, cI, gJ, cJ, cK, gK, cL, gL, cM, gM, cN, gN, gO int32
	var gP, gQ, gR, gS, gT, gU, gV, gW, ai, cO, aB, gX, aC, aS, cP, q int32
	var cQ, cR, gY, cS, aT, gZ, cT, g0, g1, cU, cV, cW, cX, cY, g2, aU int32
	var g3, aj, cZ, c0, g4, g5, g6, c1, r, g7, c2, g8, c3, g9, ha, s int32
	var c4, c5, c6, hb, hc, aV, aW, c7, c8, c9, da, P, ak, db, dc, dd int32
	var de, df, dg, dh, di, dj, hd, aX, he, al, dk, dl, hf, hg, hh, dm int32
	var t, hi, dn, hj, do, hk, hl, u, dp, dq, hm, hn, aY, aZ, dr, ds int32
	var dt, du, Q, am, dv, dw, dx, dy, dz, dA, dB, dC, ho, hp, a0, hq int32
	var hr, hs, R, ht, hu, G, dD, dE, dF, dG, dH, a1, dI, hv, C, hw int32
	var hx, a2, a3, dJ, dK, dL, dM, dN, an, dO, a4, hy, dP, dQ, dR, dS int32
	var dT, dU, a5, dV, hz, a6, hA, ao, dW, dX, hB, hC, hD, dY, v, hE int32
	var dZ, hF, d0, hG, hH, S, d1, d2, d3, hI, hJ, d4, d5, ap, d6, hK int32
	var H, d7, hL, hM, d8, d9, ea, eb, ec, hN, a7, hO, aq, ed, ee, hP int32
	var hQ, hR, ef, w, hS, eg, hT, eh, hU, hV, h, ei, ej, hW, ek, a8 int32
	var hX, el, hY, hZ, T, h0, h1, a9, ba, em, en, eo, ep, U, eq, ar int32
	var er, h2, h3, h4, as, es, et, eu, ev, ew, ex, ey, ez, eA, eB, h5 int32
	var aD, bb, eC, h6, D, h7, h8, bc, bd, eD, eE, eF, eG, I, eH, V int32
	var eI, h9, ia, ib, ic, J, eJ, x, eK, eL, eM, eN, eO, eP, eQ, eR int32
	var eS, eT, id, eU, be, ie, eV, ig, ih, W, ii, ij, at, eW, eX, eY int32
	var eZ, e0, e1, e2, e3, bf, e4, e5, bg, e6, ik, e7, aE, e8, e9, K int32
	var L, y, N, fa, fb, aF, aG, aH, z, A, B, fc, fd, au, av, aw int32
	var ax, fe, ff, aI, aJ, fg, fh, c, il, fi, im, fj int32
	var in, io, ip, iq int64
	_ = gV
	bh = 0
	fk = m.G0
	b = fk - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bh
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fl {
	case 0:
		goto aK
	case 1:
		goto aL
	case 2:
		goto aM
	default:
		fj = bh
	}
aN:
	m.G0 = b + 48
	return fj
m:
	im = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fj = im
	goto aN
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7970(m, l0)
	a = m.M
	goto m
a:
	il = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if il == 0 {
		goto n
	}
	fi = m.G1
	Fn8134(m)
	a = m.M
	Fn7957(m, fi+44667, c, fi+1407)
	a = m.M
	goto n
z:
	fg = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fg {
		c = aJ
		goto a
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fh
	if fh != 0 {
		c = aJ
		goto a
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	c = aJ
	goto a
o:
	fe = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fe {
		c = ax
		goto a
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ff
	if ff != 0 {
		c = ax
		goto a
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	c = ax
	goto a
f:
	if au == 0 {
		c = av
		goto a
	}
	aw = au
	ax = av
	goto o
b:
	fc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fc {
		au = z
		av = B
		goto f
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fd
	if fd != 0 {
		au = z
		av = B
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	au = z
	av = B
	goto f
p:
	if aG == 0 {
		au = aF
		av = aH
		goto f
	}
	z = aF
	A = aG
	B = aH
	goto b
c:
	fa = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fa {
		goto A
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fb
	if fb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	aF = K
	aG = N
	aH = L
	goto p
B:
	K = 0
	L = 140
	y = e
	N = ag
	goto c
aO:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aE == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < e8 {
		goto q
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = e9
	if e9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto m
g:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+56))
	e6 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < e6 {
		e7 = bg
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = e6 + 1
	ik = *(*int32)(unsafe.Add(a, uint32(d)+56))
	e7 = ik
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e7
	goto n
h:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aD
	bb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eC = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eC {
		D = bb
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = eC + 1
	h6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = h6
aQ:
	h7 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	h8 = m.G43
	if h7 == h8 {
		goto aR
	}
	I = 0
	eH = b + 16 | 4
	V = D
	eI = -2147483648
aS:
	iq = *(*int64)(unsafe.Add(a, uint32(d)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(iq, int64(32))
	h9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h9
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	ia = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ib
	ic = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[134])))
	if J != 0 {
		goto aT
	}
	eR = I
	eS = V
aU:
	aF = eR
	aG = eS
	aH = 173
	goto p
i:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+40))
	fy = m.G31
	if Y == fy {
		goto C
	}
	fz = m.G30
	if Y == fz {
		goto C
	}
	fA = m.G5
	if Y != fA {
		goto aV
	}
C:
	fB = m.G31
	bq = base.B2i32(Y == fB)
aW:
	if bq != 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+36))
	fC = m.G31
	if Z == fC {
		goto D
	}
	fD = m.G30
	if Z == fD {
		goto D
	}
	fE = m.G5
	if Z != fE {
		goto aX
	}
D:
	fF = m.G31
	bs = base.B2i32(Z == fF)
aY:
	bt = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[127])))
	az = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[128])))
	fH = *(*int32)(unsafe.Add(a, uint32(az)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, fG, az, fH)
	a = m.M
	if bs == 0 {
		goto aZ
	}
	if g == 0 {
		goto a0
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bu {
		k = g
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bu + 1
	k = g
E:
	fW = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[135])))
	fX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if bJ == 0 {
		goto a1
	}
	fY = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, k, bI)
	a = m.M
	l = fY
a2:
	if l != 0 {
		goto a3
	}
	bK = k
a4:
	z = 0
	A = bK
	B = 134
	goto b
F:
	fw = m.G31
	fx = m.G30
	if bl != 0 {
		goto a5
	}
	ay = fw
a6:
	bm = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bm {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bm + 1
a7:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ay
	bn = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bn {
		goto i
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = bo
	if bo != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto i
aM:
	if l2 != 0 {
		goto g
	}
	c = 180
	goto a
aL:
	if l2 != 0 {
		goto a8
	}
	c = 164
	goto a
aK:
	fm = m.G5
	if l2 == fm {
		goto a9
	}
	bi = 100
	if l2 == 0 {
		c = bi
		goto a
	}
	fn = m.G1
	fo = m.G10
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	m.Env.PyErr_SetString(m, fp, fn+77816)
	a = m.M
	c = bi
	goto a
a9:
	fq = *(*int32)(unsafe.Add(a, uint32(d)+36))
	fr = m.G5
	if fq != fr {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fs = m.G31
	if X == fs {
		goto G
	}
	ft = m.G30
	if X == ft {
		goto G
	}
	fu = m.G5
	if X != fu {
		goto ba
	}
G:
	fv = m.G31
	bl = base.B2i32(X == fv)
	goto F
ba:
	bj = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	if 0 <= bj {
		bl = bj
		goto F
	}
	c = 130
	goto a
a8:
	bk = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bk {
		aD = l2
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bk + 1
	aD = l2
	goto h
a5:
	ay = fx
	goto a6
aV:
	bp = m.Env.PyObject_IsTrue(m, Y)
	a = m.M
	if 0 <= bp {
		bq = bp
		goto aW
	}
	c = 132
	goto a
d:
	cY = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[127])))
	aU = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[128])))
	g3 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, g2, aU, g3)
	a = m.M
	if aj == 0 {
		goto bb
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cZ {
		r = aj
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cZ + 1
	r = aj
H:
	g7 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[129])))
	g8 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(g8)+72))
	if c3 == 0 {
		goto bc
	}
	g9 = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, r, c2)
	a = m.M
	s = g9
bd:
	if s != 0 {
		goto be
	}
	c4 = 0
	K = c4
	L = 142
	y = r
	N = c4
	goto c
aX:
	br = m.Env.PyObject_IsTrue(m, Z)
	a = m.M
	if 0 <= br {
		bs = br
		goto aY
	}
	c = 134
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ac
	bU = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[127])))
	aL = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[128])))
	f5 = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, f4, aL, f5)
	a = m.M
	if ad == 0 {
		goto bf
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bV {
		n = ad
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bV + 1
	n = ad
I:
	f9 = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[136])))
	ga = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(ga)+72))
	if bZ == 0 {
		goto bg
	}
	gb = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, n, bY)
	a = m.M
	o = gb
bh:
	if o != 0 {
		goto bi
	}
	aI = n
	aJ = 136
	goto z
J:
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	ac = bT
	goto e
bj:
	bQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bQ {
		ac = ab
		goto e
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bR
	if bR != 0 {
		ac = ab
		goto e
	}
	bS = l
	bT = ab
	goto J
K:
	aI = bP
	aJ = 134
	goto z
a3:
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bL {
		goto L
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bM
	if bM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	f0 = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[137])))
	f1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(f1)+72))
	if bO == 0 {
		goto bk
	}
	f2 = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, l, bN)
	a = m.M
	ab = f2
bl:
	if ab != 0 {
		goto bj
	}
	bP = l
	goto K
aZ:
	if g == 0 {
		goto bm
	}
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bx {
		i = g
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bx + 1
	i = g
M:
	fO = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[135])))
	fP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(fP)+72))
	if bB == 0 {
		goto bn
	}
	fQ = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, i, bA)
	a = m.M
	j = fQ
bo:
	if j == 0 {
		bK = i
		goto a4
	}
	bC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bC {
		goto N
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bD
	if bD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	fS = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[138])))
	fT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(fT)+72))
	if bF == 0 {
		goto bp
	}
	fU = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, j, bE)
	a = m.M
	aa = fU
bq:
	if aa == 0 {
		bP = j
		goto K
	}
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bG {
		ac = aa
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bH
	if bH != 0 {
		ac = aa
		goto e
	}
	bS = j
	bT = aa
	goto J
a0:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto O
	}
	fI = m.G11
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = m.Env.PyErr_GivenExceptionMatches(m, bv, fJ)
	a = m.M
	if fK != 0 {
		goto br
	}
	c = 134
	goto a
O:
	bw = Fn7960(m, az)
	a = m.M
	if bw != 0 {
		k = bw
		goto E
	}
	c = 134
	goto a
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
bm:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto P
	}
	fL = m.G11
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_GivenExceptionMatches(m, by, fM)
	a = m.M
	if fN != 0 {
		goto bs
	}
	c = 134
	goto a
P:
	bz = Fn7960(m, az)
	a = m.M
	if bz != 0 {
		i = bz
		goto M
	}
	c = 134
	goto a
bs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
bn:
	fR = m.Env.PyObject_GetAttr(m, i, bA)
	a = m.M
	j = fR
	goto bo
bp:
	fV = m.Env.PyObject_GetAttr(m, j, bE)
	a = m.M
	aa = fV
	goto bq
a1:
	fZ = m.Env.PyObject_GetAttr(m, k, bI)
	a = m.M
	l = fZ
	goto a2
bk:
	f3 = m.Env.PyObject_GetAttr(m, l, bN)
	a = m.M
	ab = f3
	goto bl
bf:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto Q
	}
	f6 = m.G11
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_GivenExceptionMatches(m, bW, f7)
	a = m.M
	if f8 != 0 {
		goto bt
	}
	c = 136
	goto a
Q:
	bX = Fn7960(m, aL)
	a = m.M
	if bX != 0 {
		n = bX
		goto I
	}
	c = 136
	goto a
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
bg:
	gc = m.Env.PyObject_GetAttr(m, n, bY)
	a = m.M
	o = gc
	goto bh
bi:
	b0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b0 {
		goto R
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b1
	if b1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	gd = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ge = m.G43
	if gd == ge {
		goto bu
	}
	O = 0
	ae = o
	b6 = -2147483647
	b7 = b + 20
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	gf = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gf
	b8 = Fn7949(m, ae, b7, b6)
	a = m.M
	if O == 0 {
		goto r
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b9 {
		goto r
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ca
	if ca != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
r:
	cb = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cb {
		goto S
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cc
	if cc != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
S:
	if b8 != 0 {
		goto bw
	}
	c = 136
	goto a
bu:
	aM = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < b2 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = b2 + 1
bx:
	b3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < b3 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = b3 + 1
by:
	b4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b4 {
		goto T
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b5
	if b5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	O = aN
	ae = aM
	b6 = 2
	b7 = b + 16
	goto bv
bw:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = b8
	cd = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cd {
		goto U
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ce
	if ce != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
U:
	cf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[127])))
	aP = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[128])))
	gh = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, gg, aP, gh)
	a = m.M
	if af == 0 {
		goto bz
	}
	cg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cg {
		E = af
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cg + 1
	E = af
V:
	ag = 0
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[139])))
	cj = m.Env.PyObject_HasAttrWithError(m, E, gm)
	a = m.M
	if cj != -1 {
		goto bA
	}
	K = 0
	L = 139
	y = E
	N = ag
	goto c
bz:
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto W
	}
	gi = m.G11
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_GivenExceptionMatches(m, ch, gj)
	a = m.M
	if gk != 0 {
		goto bB
	}
	c = 139
	goto a
W:
	ci = Fn7960(m, aP)
	a = m.M
	if ci != 0 {
		E = ci
		goto V
	}
	c = 139
	goto a
bB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
bA:
	ck = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ck {
		goto X
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cl
	if cl != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
X:
	if cj == 0 {
		goto d
	}
	gn = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[140])))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	gp = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(gp)+72))
	if cn == 0 {
		goto bC
	}
	gq = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, aQ, cm)
	a = m.M
	e = gq
bD:
	if e != 0 {
		goto bE
	}
	c = 140
	goto a
bC:
	gr = m.Env.PyObject_GetAttr(m, aQ, cm)
	a = m.M
	e = gr
	goto bD
bE:
	co = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[127])))
	aR = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[128])))
	gt = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gs, aR, gt)
	a = m.M
	if ah == 0 {
		goto bF
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cp {
		p = ah
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cp + 1
	p = ah
Y:
	gx = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[139])))
	gy = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(gy)+72))
	if ct == 0 {
		goto bG
	}
	gz = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, p, cs)
	a = m.M
	F = gz
bH:
	aA = 140
	if F == 0 {
		K = p
		L = aA
		y = e
		N = ag
		goto c
	}
	cu = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cu {
		goto Z
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cv
	if cv != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	f = m.Env.PyNumber_Invert(m, F)
	a = m.M
	if f != 0 {
		goto bI
	}
	K = 0
	L = aA
	y = e
	N = F
	goto c
bF:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto bJ
	}
	gu = m.G11
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_GivenExceptionMatches(m, cq, gv)
	a = m.M
	if gw == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	cr = Fn7960(m, aR)
	a = m.M
	if cr == 0 {
		goto B
	}
	p = cr
	goto Y
bG:
	gA = m.Env.PyObject_GetAttr(m, p, cs)
	a = m.M
	F = gA
	goto bH
bI:
	cw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cw {
		goto aa
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cx
	if cx != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aa:
	gB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gC = m.G36
	if gB != gC {
		goto bK
	}
	cy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gD = m.G36
	if cy != gD {
		goto s
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(cz) {
		goto bL
	}
	gE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cA = gE * (1 - cz&3)
	if cA != 0 {
		goto bM
	}
	cB = *(*int32)(unsafe.Add(a, uint32(e)))
	if cB <= 1073741823 {
		goto bN
	}
	q = e
t:
	cQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cQ {
		goto ab
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cR
	if cR != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ab:
	gY = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[140])))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+40))
	gZ = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(gZ)+76))
	if cT == 0 {
		goto bO
	}
	g0 = m.T0[cT].(func(*base.Module, int32, int32, int32) int32)(m, aT, cS, q)
	a = m.M
	cU = g0
bP:
	cV = 0
	if cV <= cU {
		goto bQ
	}
	z = cV
	A = q
	B = 140
	goto b
ac:
	if 1073741823 < aS {
		q = aC
		goto t
	}
	cP = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cP
	if cP != 0 {
		q = aC
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	q = aC
	goto t
j:
	gX = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = aB
	aS = gX
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(f))) = cO + 1
	aB = f
	goto j
k:
	if ai == 0 {
		K = f
		L = aA
		y = e
		N = ag
		goto c
	}
	aB = ai
	goto j
bK:
	gW = m.Env.PyNumber_InPlaceAnd(m, e, f)
	a = m.M
	ai = gW
	goto k
s:
	cJ = *(*int32)(unsafe.Add(a, uint32(cy)+48))
	if cJ == 0 {
		goto l
	}
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+52))
	if cK == 0 {
		goto l
	}
	gK = m.G41
	cL = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	if gK != cL {
		ai = cL
		goto k
	}
	gL = m.G41
	cM = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < cM {
		goto l
	}
	gM = m.G41
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = cN
	if cN != 0 {
		goto l
	}
	gN = m.G41
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15654
	gO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+12))
	gQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gR
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gP
	gS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 16
	gT = m.G10
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_Format(m, gU, gS+122758, b)
	a = m.M
	K = f
	L = aA
	y = e
	N = ag
	goto c
ae:
	gI = m.G36
	cH = *(*int32)(unsafe.Add(a, uint32(gI)+48))
	if cH == 0 {
		goto s
	}
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+52))
	if cI == 0 {
		goto s
	}
	gJ = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	ai = gJ
	goto k
bL:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if gH&1 == 0 {
		goto ae
	}
	cG = *(*int32)(unsafe.Add(a, uint32(f)))
	if cG < 1073741824 {
		cO = cG
		goto ad
	}
	aB = f
	goto j
bM:
	cD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(cD) {
		goto ae
	}
	gF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cE = gF * (1 - cD&3)
	if cE != 0 {
		goto bR
	}
	cF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= cF {
		aB = f
		goto j
	}
	cO = cF
	goto ad
bN:
	cC = cB + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cC
	aC = e
	aS = cC
	goto ac
bR:
	gG = m.Env.PyLong_FromSsize_t(m, cE&cA)
	a = m.M
	ai = gG
	goto k
bO:
	g1 = m.Env.PyObject_SetAttr(m, aT, cS, q)
	a = m.M
	cU = g1
	goto bP
bQ:
	cW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cW {
		goto d
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cX
	if cX != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto d
bb:
	c0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c0 == 0 {
		goto af
	}
	g4 = m.G11
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = m.Env.PyErr_GivenExceptionMatches(m, c0, g5)
	a = m.M
	if g6 != 0 {
		goto bS
	}
	c = 142
	goto a
af:
	c1 = Fn7960(m, aU)
	a = m.M
	if c1 != 0 {
		r = c1
		goto H
	}
	c = 142
	goto a
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
bc:
	ha = m.Env.PyObject_GetAttr(m, r, c2)
	a = m.M
	s = ha
	goto bd
be:
	c5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c5 {
		goto ag
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c6
	if c6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ag:
	hb = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hc = m.G43
	if hb == hc {
		goto bT
	}
	P = 0
	ak = s
	db = -2147483648
	dc = b + 20
bU:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	de = Fn7949(m, ak, dc, db)
	a = m.M
	if P == dd {
		goto u
	}
	df = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < df {
		goto u
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dg
	if dg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
u:
	dh = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dh {
		goto ah
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = di
	if di != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ah:
	if de != 0 {
		goto bV
	}
	c = 142
	goto a
bT:
	aV = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < c7 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = c7 + 1
bW:
	c8 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < c8 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = c8 + 1
bX:
	c9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c9 {
		goto ai
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = da
	if da != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ai:
	P = aW
	ak = aV
	db = 1
	dc = b + 16
	goto bU
bV:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = de
	dj = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[127])))
	aX = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[128])))
	he = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, hd, aX, he)
	a = m.M
	if al == 0 {
		goto bY
	}
	dk = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dk {
		t = al
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dk + 1
	t = al
aj:
	hi = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[129])))
	hj = *(*int32)(unsafe.Add(a, uint32(t)+4))
	do = *(*int32)(unsafe.Add(a, uint32(hj)+72))
	if do == 0 {
		goto bZ
	}
	hk = m.T0[do].(func(*base.Module, int32, int32) int32)(m, t, dn)
	a = m.M
	u = hk
b0:
	if u != 0 {
		goto b1
	}
	aw = t
	ax = 143
	goto o
bY:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto ak
	}
	hf = m.G11
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = m.Env.PyErr_GivenExceptionMatches(m, dl, hg)
	a = m.M
	if hh != 0 {
		goto b2
	}
	c = 143
	goto a
ak:
	dm = Fn7960(m, aX)
	a = m.M
	if dm != 0 {
		t = dm
		goto aj
	}
	c = 143
	goto a
b2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
bZ:
	hl = m.Env.PyObject_GetAttr(m, t, dn)
	a = m.M
	u = hl
	goto b0
b1:
	dp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dp {
		goto al
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dq
	if dq != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
al:
	hm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hn = m.G43
	if hm == hn {
		goto b3
	}
	Q = 0
	am = u
	dv = -2147483648
	dw = b + 20
b4:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	dy = Fn7949(m, am, dw, dv)
	a = m.M
	if Q == dx {
		goto v
	}
	dz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dz {
		goto v
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dA
	if dA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
v:
	dB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dB {
		goto am
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dC
	if dC != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
am:
	if dy != 0 {
		goto b5
	}
	c = 143
	goto a
b3:
	aY = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dr {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dr + 1
b6:
	ds = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ds {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = ds + 1
b7:
	dt = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dt {
		goto an
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = du
	if du != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
an:
	Q = aZ
	am = aY
	dv = 1
	dw = b + 16
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dy
	ho = *(*int32)(unsafe.Add(a, uint32(d)+20))
	hp = m.G5
	if ho == hp {
		goto b8
	}
	a0 = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[142])))
	hs = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[143])))
	R = Fn7945(m, hr, b+16, 1, hs, 2)
	a = m.M
	if R != 0 {
		goto b9
	}
	c = 148
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a5
	dV = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[127])))
	a6 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[128])))
	hA = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, hz, a6, hA)
	a = m.M
	if ao == 0 {
		goto ca
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dW {
		v = ao
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dW + 1
	v = ao
ao:
	hE = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[130])))
	hF = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(hF)+72))
	if d0 == 0 {
		goto cb
	}
	hG = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, v, dZ)
	a = m.M
	S = hG
cc:
	d1 = 0
	if S != 0 {
		goto cd
	}
	z = d1
	A = v
	B = 156
	goto b
b8:
	dS = m.G5
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < dT {
		a5 = dS
		goto w
	}
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(dU))) = dT + 1
	a5 = dU
	goto w
b9:
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[141])))
	G = Fn7946(m, R, hu)
	a = m.M
	if G == 0 {
		z = 0
		A = R
		B = 148
		goto b
	}
	dD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dD {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dD + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = G
	dE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dE {
		goto ap
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dF
	if dF != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ap:
	dG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dG {
		goto aq
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dH
	if dH != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aq:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dI = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dI {
		C = a1
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dI + 1
	hv = *(*int32)(unsafe.Add(a, uint32(d)+24))
	C = hv
cf:
	hw = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hx = m.G43
	if hw == hx {
		goto cg
	}
	dN = b + 20
	an = C
	dO = -2147483647
	a4 = 0
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a4
	hy = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hy
	dP = Fn7949(m, an, dN, dO)
	a = m.M
	Fn7923(m, a4)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dQ {
		goto ar
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dR
	if dR != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ar:
	if dP != 0 {
		a5 = dP
		goto w
	}
	c = 150
	goto a
cg:
	a2 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dJ {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dJ + 1
ci:
	dK = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dK {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dK + 1
cj:
	dL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dL {
		goto as
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dM
	if dM != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
as:
	dN = b + 16
	an = a2
	dO = 2
	a4 = a3
	goto ch
ca:
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto at
	}
	hB = m.G11
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = m.Env.PyErr_GivenExceptionMatches(m, dX, hC)
	a = m.M
	if hD != 0 {
		goto ck
	}
	c = 156
	goto a
at:
	dY = Fn7960(m, a6)
	a = m.M
	if dY != 0 {
		v = dY
		goto ao
	}
	c = 156
	goto a
ck:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
cb:
	hH = m.Env.PyObject_GetAttr(m, v, dZ)
	a = m.M
	S = hH
	goto cc
cd:
	d2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d2 {
		goto au
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d3
	if d3 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
au:
	hI = *(*int32)(unsafe.Add(a, uint32(d)+40))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d4 {
		goto av
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d5
	if d5 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
av:
	if hJ != S {
		goto cl
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+40))
	d6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d6 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = d6 + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap
	in = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = in
	io = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = base.I64_rotl(io, int64(32))
	hK = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[144])))
	if H == 0 {
		eb = ap
		goto cn
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d7 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = d7 + 1
co:
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[133])))
	d8 = m.Env.PyObject_VectorcallMethod(m, hM, b+16, int32(-2147483645), H)
	a = m.M
	Fn7923(m, ap)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d9 {
		goto aw
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ea
	if ea != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aw:
	if d8 != 0 {
		aD = d8
		goto h
	}
	eb = 0
cn:
	aF = 0
	aG = eb
	aH = 157
	goto p
cl:
	ec = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[127])))
	a7 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[131])))
	hO = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, hN, a7, hO)
	a = m.M
	if aq == 0 {
		goto cp
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ed {
		w = aq
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = ed + 1
	w = aq
ax:
	hS = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[132])))
	hT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(hT)+72))
	if eh == 0 {
		goto cq
	}
	hU = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, w, eg)
	a = m.M
	h = hU
cr:
	if h != 0 {
		goto cs
	}
	z = d1
	A = w
	B = 164
	goto b
cp:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee == 0 {
		goto ay
	}
	hP = m.G11
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = m.Env.PyErr_GivenExceptionMatches(m, ee, hQ)
	a = m.M
	if hR != 0 {
		goto ct
	}
	c = 164
	goto a
ay:
	ef = Fn7960(m, a7)
	a = m.M
	if ef != 0 {
		w = ef
		goto ax
	}
	c = 164
	goto a
ct:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
cq:
	hV = m.Env.PyObject_GetAttr(m, w, eg)
	a = m.M
	h = hV
	goto cr
cs:
	ei = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ei {
		goto az
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ej
	if ej != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
az:
	hW = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[133])))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	hX = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	el = *(*int32)(unsafe.Add(a, uint32(hX)+72))
	if el == 0 {
		goto cu
	}
	hY = m.T0[el].(func(*base.Module, int32, int32) int32)(m, a8, ek)
	a = m.M
	T = hY
cv:
	if T != 0 {
		goto cw
	}
	aw = h
	ax = 165
	goto o
cu:
	hZ = m.Env.PyObject_GetAttr(m, a8, ek)
	a = m.M
	T = hZ
	goto cv
cw:
	h0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	h1 = m.G43
	if h0 == h1 {
		goto cx
	}
	U = 0
	eq = b + 16 | 4
	ar = h
	er = -2147483642
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	h2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h3
	h4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h2
	ip = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_rotl(ip, int64(32))
	as = Fn7949(m, ar, eq, er)
	a = m.M
	if U == 0 {
		goto x
	}
	es = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < es {
		goto x
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = et
	if et != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
x:
	eu = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eu {
		goto aA
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ev
	if ev != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aA:
	ew = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ew {
		goto aB
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ex
	if ex != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aB:
	ey = 164
	if as == 0 {
		c = ey
		goto a
	}
	ez = Fn8133(m, l0, as, b+44)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eA {
		goto aC
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eB
	if eB != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aC:
	if ez == 1 {
		goto cz
	}
	if ez != 0 {
		c = ey
		goto a
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	aD = h5
	goto h
cx:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+12))
	em = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < em {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = em + 1
cA:
	en = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < en {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = en + 1
cB:
	eo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eo {
		goto aD
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ep
	if ep != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aD:
	U = ba
	eq = b + 16
	ar = a9
	er = 7
	goto cy
cz:
	Fn7980(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto m
aR:
	bc = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eD {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = eD + 1
cC:
	eE = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eE {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = eE + 1
cD:
	eF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eF {
		goto aE
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eG
	if eG != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aE:
	I = bd
	eH = b + 16
	V = bc
	eI = 1
	goto aS
cE:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = x
	eT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eT {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = eT + 1
cF:
	id = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[145])))
	be = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ie = *(*int32)(unsafe.Add(a, uint32(be)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(ie)+72))
	if eV == 0 {
		goto cG
	}
	ig = m.T0[eV].(func(*base.Module, int32, int32) int32)(m, be, eU)
	a = m.M
	W = ig
cH:
	if W != 0 {
		goto cI
	}
	z = 0
	A = x
	B = 180
	goto b
aT:
	eJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eJ {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = eJ + 1
cJ:
	x = m.Env.PyObject_Vectorcall(m, V, eH, eI, J)
	a = m.M
	if I == 0 {
		goto y
	}
	eK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eK {
		goto y
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eL
	if eL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
y:
	eM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eM {
		goto aF
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eN
	if eN != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aF:
	eO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eO {
		goto aG
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eP
	if eP != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aG:
	if x != 0 {
		goto cE
	}
	eQ = 0
	eR = eQ
	eS = eQ
	goto aU
cG:
	ih = m.Env.PyObject_GetAttr(m, be, eU)
	a = m.M
	W = ih
	goto cH
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	at = m.Env.PyObject_VectorcallMethod(m, ij, b+16, int32(-2147483646), int32(0))
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eW {
		goto aH
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eX
	if eX != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aH:
	eY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eY {
		goto aI
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eZ
	if eZ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aI:
	e0 = 180
	if at == 0 {
		c = e0
		goto a
	}
	e1 = Fn8133(m, l0, at, b+44)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < e2 {
		goto aJ
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = e3
	if e3 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aJ:
	if e1 == 1 {
		goto aO
	}
	if e1 != 0 {
		c = e0
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e4 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < e4 {
		goto g
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = e5
	if e5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto g
}
func Fn11246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, eQ, b, eR, aE, aF, a3, eS, eT, A, ak, eU, eV, eW, al, a4 int32
	var c, am, eX, a5, eY, a6, eZ, e0, an, e1, e2, e3, a7, a8, e4, e5 int32
	var a9, R, e6, aG, B, e7, ba, aH, bb, aI, bc, e8, C, e, f, e9 int32
	var bd, fa, be, fb, fc, g, bf, bg, bh, fd, fe, h, bi, aJ, bj, bk int32
	var bl, bm, ff, fg, fh, fi, bn, bo, bp, bq, br, bs, bt, fj, aK, fk int32
	var S, bu, bv, fl, fm, fn, bw, t, fo, bx, fp, by, fq, fr, l, bz int32
	var bA, fs, ft, ao, ap, bB, bC, bD, bE, N, T, bF, bG, fu, fv, U int32
	var bH, bI, bJ, bK, fw, aL, aM, bL, bM, fx, bN, fy, bO, fz, fA, i int32
	var bP, fB, aN, fC, V, bQ, bR, fD, fE, fF, aO, D, fG, bS, fH, bT int32
	var fI, fJ, E, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, fK, fL, fM int32
	var fN, W, b4, b5, b6, b7, fO, b8, fP, b9, fQ, fR, F, ca, fS, aP int32
	var fT, X, cb, cc, fU, fV, fW, aQ, w, fX, cd, fY, ce, fZ, f0, G int32
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, f1, aR, f2, Y, cq int32
	var cr, f3, f4, f5, aS, x, f6, cs, f7, ct, f8, f9, O, cu, cv, cw int32
	var ga, gb, Z, cx, cy, cz, cA, cB, cC, gc, cD, gd, cE, ge, gf, j int32
	var cF, gg, gh, gi, gj, cG, cH, cI, cJ, gk, cK, gl, cL, aq, cM, cN int32
	var cO, cP, gm, cQ, gn, cR, gp, gq, cS, cT, gr, gs, aa, cU, cV, cW int32
	var cX, gt, cY, gu, cZ, gv, gw, H, aT, c0, gx, aU, gy, ab, c1, c2 int32
	var gz, gA, gB, c3, u, gC, c4, gD, c5, gE, gF, I, c6, c7, c8, c9 int32
	var da, db, dc, dd, de, gG, gH, ac, df, dg, dh, di, dj, gI, gJ, y int32
	var gK, dk, gL, dl, gM, gN, P, dm, dn, gO, gP, ad, do, dp, dq, dr int32
	var ds, dt, du, dv, gQ, gR, ae, dw, dx, dy, dz, gS, dA, gT, dB, gU int32
	var gV, J, gW, gX, v, gY, dC, gZ, dD, g0, g1, K, dE, dF, dG, dH int32
	var dI, dJ, dK, dL, dM, dN, g2, g3, af, dO, dP, dQ, dR, ar, dS, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, n, o, p, d1, d2, as, ag, ah, d3 int32
	var d4, d, q, at, d5, d6, d7, au, d8, d9, ea, eb, g4, L, z, g5 int32
	var ec, g6, g7, g8, g9, ha, aV, ed, aW, ee, hb, ef, aX, eg, hc, hd int32
	var aY, aZ, eh, he, ei, hf, hg, k, ej, ek, el, hh, hi, av, em, a0 int32
	var en, eo, ep, eq, er, es, Q, aw, ax, hj, hk, ay, et, eu, ev, ew int32
	var ex, ey, a1, r, ez, az, eA, eB, eC, eD, eE, eF, ai, aA, eG, eH int32
	var aB, eI, eJ, aC, eK, eL, eM, s, aD, eN, eO, eP, aj int32
	var hl int64
	_, _, _ = eW, e3, hk
	a2 = 0
	eQ = m.G0
	b = eQ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a2
	eR = m.G1
	hl = *(*int64)(unsafe.Add(a, uint32(eR)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hl
	if l3 == a2 {
		goto I
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aE < 0 {
		goto e
	}
	if aE == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto aE
	default:
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 86691
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 122975
	e1 = m.G10
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_Format(m, e2, an+122397, b)
	a = m.M
e:
	eP = m.G1
	Fn11106(m, eP+86622, 453, eP+2201)
	a = m.M
	aj = 0
i:
	m.G0 = b + 80
	return aj
K:
	if 0 <= a9 {
		goto aG
	}
	ai = 461
j:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aA == 0 {
		goto o
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eG {
		goto o
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eH
	if eH != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
o:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aB == 0 {
		goto p
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eI {
		goto p
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eJ
	if eJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
p:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aC == 0 {
		goto q
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eK {
		goto q
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eL
	if eL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
q:
	eM = m.G1
	Fn11106(m, eM+86622, ai, eM+2201)
	a = m.M
	s = 0
f:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aD == 0 {
		aj = s
		goto i
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eN {
		aj = s
		goto i
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eO
	if eO != 0 {
		aj = s
		goto i
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	aj = s
	goto i
aH:
	e4 = m.G31
	e5 = m.Env.PyObject_SetAttr(m, c, a5, e4)
	a = m.M
	a9 = e5
	goto K
aI:
	if A == 0 {
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a7 {
		goto e
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a8
	if a8 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto e
r:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	eX = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[148])))
	eY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(eY)+76))
	if a6 == am {
		goto aH
	}
	eZ = m.G31
	e0 = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, eZ)
	a = m.M
	a9 = e0
	goto K
I:
	if l2 != 1 {
		goto aF
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a4 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a4 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	c = al
	goto r
J:
	eS = m.G1
	eT = Fn11177(m, l3, l1+l2<<2, b+56, b+52, l2, aE, eS+86691)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if eT < 0 {
		goto aI
	}
	if l2 != 0 {
		c = A
		goto r
	}
	if A != 0 {
		c = A
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak + 86691
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak + 122975
	eU = m.G10
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, ak+122397, b+32)
	a = m.M
	goto e
aE:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < a3 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = a3 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	goto J
aG:
	R = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(R)+92))
	aG = e6
aL:
	B = *(*int32)(unsafe.Add(a, uint32(aG)))
	if B == 0 {
		goto aM
	}
	e7 = m.G5
	if B != e7 {
		goto aN
	}
aM:
	ba = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if ba != 0 {
		aG = ba
		goto aL
	}
	aH = 0
	C = aH
	e = aH
	f = aH
aO:
	e9 = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[149])))
	fa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(fa)+72))
	if be == 0 {
		goto aP
	}
	fb = m.T0[be].(func(*base.Module, int32, int32) int32)(m, c, bd)
	a = m.M
	g = fb
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	bf = 463
	if g == 0 {
		d = bf
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bg {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bg + 1
aR:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	h = m.Env.PyObject_VectorcallMethod(m, fe, b+56, int32(-2147483647), bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bi {
		goto s
	}
	aJ = bi + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		bk = aJ
		goto aS
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bj {
		goto s
	}
	bk = bj
aS:
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bl
	if bl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bm
	if h == bm {
		d = bf
		goto a
	}
	ff = m.G31
	if h == ff {
		goto L
	}
	fg = m.G30
	if h == fg {
		goto L
	}
	fh = m.G5
	if h != fh {
		goto aT
	}
L:
	fi = m.G31
	bo = base.B2i32(h == fi)
aU:
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto M
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = br
	if bo == br {
		goto k
	}
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	bt = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[151])))
	aK = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[152])))
	fk = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, fj, aK, fk)
	a = m.M
	if S == bs {
		goto aV
	}
	bu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bu {
		t = S
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bu + 1
	t = S
N:
	fo = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[153])))
	fp = *(*int32)(unsafe.Add(a, uint32(t)+4))
	by = *(*int32)(unsafe.Add(a, uint32(fp)+72))
	if by == 0 {
		goto aW
	}
	fq = m.T0[by].(func(*base.Module, int32, int32) int32)(m, t, bx)
	a = m.M
	l = fq
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	if l != 0 {
		goto aY
	}
	ag = t
	ah = 464
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	d3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d3 {
		q = ah
		goto h
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = d4
	if d4 != 0 {
		q = ah
		goto h
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	q = ah
h:
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if at == 0 {
		goto t
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d5 {
		goto t
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d6
	if d6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
t:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d7
	au = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if au == d7 {
		goto u
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d8 {
		goto u
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d9
	if d9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
u:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(R)+88))
	g4 = m.G11
	if eb == ea {
		r = q
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	z = *(*int32)(unsafe.Add(a, uint32(g4)))
	if L == z {
		goto v
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(g5)+84))
	if ec&67108864 == 0 {
		goto aZ
	}
	g6 = Fn11120(m, L, z)
	a = m.M
	aY = g6
P:
	if aY == 0 {
		r = q
		goto g
	}
v:
	aZ = m.G1
	Fn11106(m, aZ+86622, q, aZ+2201)
	a = m.M
	Fn11107(m, R, b+68, b+72, b+76)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[154])))
	he = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(he)+72))
	if ei == 0 {
		goto a0
	}
	hf = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, c, eh)
	a = m.M
	k = hf
a1:
	ej = 485
	if k == 0 {
		r = ej
		goto g
	}
	ek = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ek {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ek + 1
a2:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = el
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	av = m.Env.PyObject_VectorcallMethod(m, hi, b+56, int32(-2147483647), el)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < em {
		goto w
	}
	a0 = em + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		eo = a0
		goto a3
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < en {
		goto w
	}
	eo = en
a3:
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ep
	if ep != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if av == 0 {
		r = ej
		goto g
	}
	eq = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eq {
		goto Q
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = er
	if er != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
Q:
	es = m.Env.PyThreadState_Get(m)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ax == 0 {
		goto R
	}
	hj = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	if hj == Q {
		goto R
	}
	hk = m.Env.PyException_SetTraceback(m, ax, Q)
	a = m.M
R:
	ay = *(*int32)(unsafe.Add(a, uint32(es)+88))
	*(*int32)(unsafe.Add(a, uint32(es)+88)) = ax
	if ay == 0 {
		goto x
	}
	et = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < et {
		goto x
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eu
	if eu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
x:
	if aw == 0 {
		goto y
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ev {
		goto y
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ew
	if ew != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
y:
	if Q == 0 {
		goto z
	}
	ex = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ex {
		goto z
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ey
	if ey != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1
	r = 486
g:
	ez = *(*int32)(unsafe.Add(a, uint32(R)+92))
	az = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = C
	if az == 0 {
		goto A
	}
	eA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eA {
		goto A
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eB
	if eB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
A:
	if e == 0 {
		goto B
	}
	eC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eC {
		goto B
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eD
	if eD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	if f == 0 {
		ai = r
		goto j
	}
	eE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eE {
		ai = r
		goto j
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eF
	if eF != 0 {
		ai = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ai = r
	goto j
aN:
	bb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bb {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bb + 1
a4:
	aI = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bc {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bc + 1
a5:
	e8 = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	C = B
	e = aI
	f = e8
	goto aO
aP:
	fc = m.Env.PyObject_GetAttr(m, c, bd)
	a = m.M
	g = fc
	goto aQ
a:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	q = d
	goto h
S:
	d = 464
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	q = as
	goto h
d:
	d1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d1 {
		as = p
		goto l
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d2
	if d2 != 0 {
		as = p
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	as = p
	goto l
k:
	fx = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[156])))
	fy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(fy)+72))
	if bO == 0 {
		goto a6
	}
	fz = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, c, bN)
	a = m.M
	i = fz
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	if i != 0 {
		goto a8
	}
	n = 466
c:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	q = n
	goto h
a9:
	bL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bL {
		goto k
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bM
	if bM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto k
T:
	if aL == 0 {
		as = aM
		goto l
	}
	o = aL
	p = aM
	goto d
aT:
	bn = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bn {
		bo = bn
		goto aU
	}
	aL = h
	aM = 463
	goto T
aV:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto ba
	}
	fl = m.G11
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = m.Env.PyErr_GivenExceptionMatches(m, bv, fm)
	a = m.M
	if fn == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	bw = Fn11122(m, aK)
	a = m.M
	if bw == 0 {
		goto S
	}
	t = bw
	goto N
aW:
	fr = m.Env.PyObject_GetAttr(m, t, bx)
	a = m.M
	l = fr
	goto aX
aY:
	bz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bz {
		goto U
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bA
	if bA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
U:
	fs = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ft = m.G43
	if fs == ft {
		goto bb
	}
	N = 0
	T = l
	bF = -2147483646
	bG = b + 60
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fv
	U = Fn11117(m, T, bG, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	if N == 0 {
		goto C
	}
	bH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bH {
		goto C
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bI
	if bI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bJ {
		goto V
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bK
	if bK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if U != 0 {
		goto a9
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aL = fw
	aM = 464
	goto T
bb:
	ao = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bB {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bB + 1
bd:
	bC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bC {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bC + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	bD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bD {
		goto W
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bE
	if bE != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	N = ao
	T = ap
	bF = 3
	bG = b + 56
	goto bc
a6:
	fA = m.Env.PyObject_GetAttr(m, c, bN)
	a = m.M
	i = fA
	goto a7
a8:
	bP = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[151])))
	aN = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[158])))
	fC = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, fB, aN, fC)
	a = m.M
	if V == 0 {
		goto bf
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bQ {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bQ + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	D = V
bh:
	fG = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[159])))
	fH = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(fH)+72))
	if bT == 0 {
		goto bi
	}
	fI = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, D, bS)
	a = m.M
	E = fI
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	bU = 466
	if E == 0 {
		o = i
		p = bU
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bV {
		goto X
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bW
	if bW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
X:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX
	bY = Fn11229(m, i, E)
	a = m.M
	if bY < bX {
		o = i
		p = bU
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bZ {
		goto Y
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b0
	if b0 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	b1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b1 {
		goto Z
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b2
	if b2 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Z:
	if bY == 0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b3 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b3 + 1
bl:
	fK = m.G83
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fL
	fM = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	W = m.Env.PyObject_VectorcallMethod(m, fN, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b4 {
		goto aa
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b5
	if b5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if W != 0 {
		goto bm
	}
	n = 467
	goto c
bf:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto ab
	}
	fD = m.G11
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = m.Env.PyErr_GivenExceptionMatches(m, bR, fE)
	a = m.M
	if fF != 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	o = i
	p = 466
	goto d
ab:
	aO = Fn11122(m, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	if aO != 0 {
		D = aO
		goto bh
	}
	o = i
	p = 466
	goto d
bn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
bi:
	fJ = m.Env.PyObject_GetAttr(m, D, bS)
	a = m.M
	E = fJ
	goto bj
ac:
	n = 470
	goto c
b:
	if e == 0 {
		goto D
	}
	dS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dS {
		goto D
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dT
	if dT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	if C == 0 {
		goto E
	}
	dU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dU {
		goto E
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dV
	if dV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	if f == 0 {
		goto F
	}
	dW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dW {
		goto F
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dX
	if dX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	dY = m.G5
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < dZ {
		s = dY
		goto f
	}
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d0))) = dZ + 1
	s = d0
	goto f
m:
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto b
bk:
	fO = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[156])))
	fP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(fP)+72))
	if b9 == 0 {
		goto bo
	}
	fQ = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, c, b8)
	a = m.M
	F = fQ
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	if F != 0 {
		goto bq
	}
	d = 469
	goto a
bm:
	b6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b6 {
		goto b
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b7
	if b7 == 0 {
		ar = W
		goto m
	}
	goto b
bo:
	fR = m.Env.PyObject_GetAttr(m, c, b8)
	a = m.M
	F = fR
	goto bp
bq:
	ca = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[151])))
	aP = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[158])))
	fT = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, fS, aP, fT)
	a = m.M
	if X == 0 {
		goto br
	}
	cb = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cb {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cb + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	w = X
bt:
	fX = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[161])))
	fY = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(fY)+72))
	if ce == 0 {
		goto bu
	}
	fZ = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, w, cd)
	a = m.M
	G = fZ
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	if G != 0 {
		goto bw
	}
	o = w
	p = 469
	goto d
br:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto ad
	}
	fU = m.G11
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_GivenExceptionMatches(m, cc, fV)
	a = m.M
	if fW != 0 {
		goto bx
	}
	n = 469
	goto c
ad:
	aQ = Fn11122(m, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	if aQ != 0 {
		w = aQ
		goto bt
	}
	n = 469
	goto c
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
bu:
	f0 = m.Env.PyObject_GetAttr(m, w, cd)
	a = m.M
	G = f0
	goto bv
bw:
	cf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cf {
		goto ae
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cg
	if cg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ae:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ch
	ci = Fn11229(m, F, G)
	a = m.M
	if !(ch <= ci) {
		n = 469
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cj {
		goto af
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ck
	if ck != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cl {
		goto ag
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cm
	if cm != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ag:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cn
	if ci == cn {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < co {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = co + 1
bz:
	cp = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[151])))
	aR = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[158])))
	f2 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, f1, aR, f2)
	a = m.M
	if Y == 0 {
		goto bA
	}
	cq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cq {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cq + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	x = Y
bC:
	f6 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[162])))
	f7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(f7)+72))
	if ct == 0 {
		goto bD
	}
	f8 = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, x, cs)
	a = m.M
	O = f8
bE:
	if O != 0 {
		goto bF
	}
	o = x
	p = 470
	goto d
by:
	gt = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[156])))
	gu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(gu)+72))
	if cZ == 0 {
		goto bG
	}
	gv = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, c, cY)
	a = m.M
	H = gv
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	aT = 476
	if H == 0 {
		d = aT
		goto a
	}
	c0 = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[151])))
	aU = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[158])))
	gy = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, gx, aU, gy)
	a = m.M
	if ab == 0 {
		goto bI
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c1 {
		u = ab
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = c1 + 1
	u = ab
ah:
	gC = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[162])))
	gD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(gD)+72))
	if c5 == 0 {
		goto bJ
	}
	gE = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, u, c4)
	a = m.M
	I = gE
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	if I != 0 {
		goto bL
	}
	ag = u
	ah = 476
	goto O
bA:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto ai
	}
	f3 = m.G11
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_GivenExceptionMatches(m, cr, f4)
	a = m.M
	if f5 != 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto ac
ai:
	aS = Fn11122(m, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	if aS == 0 {
		goto ac
	}
	x = aS
	goto bC
bM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
bD:
	f9 = m.Env.PyObject_GetAttr(m, x, cs)
	a = m.M
	O = f9
	goto bE
bF:
	cu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cu {
		goto aj
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cv
	if cv != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aj:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Z = m.Env.PyObject_VectorcallMethod(m, gb, b+56, int32(-2147483646), cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cx {
		goto ak
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cy
	if cy != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	cz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cz {
		goto al
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cA
	if cA != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
al:
	if Z == 0 {
		d = 470
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cB {
		goto am
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cC
	if cC != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
am:
	gc = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[164])))
	gd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(gd)+72))
	if cE == 0 {
		goto bN
	}
	ge = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, c, cD)
	a = m.M
	j = ge
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	cF = 471
	if j == 0 {
		d = cF
		goto a
	}
	gg = m.G31
	if j == gg {
		goto an
	}
	gh = m.G30
	if j == gh {
		goto an
	}
	gi = m.G5
	if j != gi {
		goto bP
	}
an:
	gj = m.G31
	cH = base.B2i32(j == gj)
bQ:
	cI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cI {
		goto ao
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cJ
	if cJ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ao:
	if cH == 0 {
		goto bR
	}
	gk = m.G31
	cK = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < cK {
		goto bS
	}
	gl = m.G31
	*(*int32)(unsafe.Add(a, uint32(gl))) = cK + 1
bS:
	cL = *(*int32)(unsafe.Add(a, uint32(R)+92))
	aq = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = C
	if aq == 0 {
		goto G
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cM {
		goto G
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cN
	if cN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
G:
	if e == 0 {
		goto H
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cO {
		goto H
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cP
	if cP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	gm = m.G31
	if f == 0 {
		s = gm
		goto f
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(f)))
	gn = m.G31
	if 1073741823 < cQ {
		s = gn
		goto f
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cR
	gp = m.G31
	if cR != 0 {
		s = gp
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	gq = m.G31
	s = gq
	goto f
bN:
	gf = m.Env.PyObject_GetAttr(m, c, cD)
	a = m.M
	j = gf
	goto bO
bP:
	cG = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if cG < 0 {
		d = cF
		goto a
	}
	cH = cG
	goto bQ
bR:
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cS {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cS + 1
bT:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cT
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aa = m.Env.PyObject_VectorcallMethod(m, gs, b+56, int32(-2147483647), cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cU {
		goto ap
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cV
	if cV != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ap:
	if aa == 0 {
		d = 474
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cW {
		goto b
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cX
	if cX == 0 {
		ar = aa
		goto m
	}
	goto b
bG:
	gw = m.Env.PyObject_GetAttr(m, c, cY)
	a = m.M
	H = gw
	goto bH
bI:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto bU
	}
	gz = m.G11
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = m.Env.PyErr_GivenExceptionMatches(m, c2, gA)
	a = m.M
	if gB == 0 {
		d = aT
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	c3 = Fn11122(m, aU)
	a = m.M
	if c3 == 0 {
		d = aT
		goto a
	}
	u = c3
	goto ah
bJ:
	gF = m.Env.PyObject_GetAttr(m, u, c4)
	a = m.M
	I = gF
	goto bK
bL:
	c6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c6 {
		goto aq
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c7
	if c7 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aq:
	c8 = Fn11229(m, H, I)
	a = m.M
	if !(0 <= c8) {
		d = 476
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c9 {
		goto ar
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = da
	if da != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	db = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < db {
		goto as
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dc
	if dc != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
as:
	if c8 == 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dd {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dd + 1
bW:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = de
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ac = m.Env.PyObject_VectorcallMethod(m, gH, b+56, int32(-2147483647), de)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	df = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < df {
		goto at
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dg
	if dg != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if ac != 0 {
		goto bX
	}
	d = 477
	goto a
bV:
	gS = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[156])))
	gT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(gT)+72))
	if dB == 0 {
		goto bY
	}
	gU = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, c, dA)
	a = m.M
	J = gU
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	if J != 0 {
		goto b0
	}
	d = 481
	goto a
bX:
	dh = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dh {
		goto au
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = di
	if di != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dj {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dj + 1
b1:
	gI = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[158])))
	y = Fn11110(m, gJ)
	a = m.M
	if y == 0 {
		d = 478
		goto a
	}
	gK = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[167])))
	gL = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(gL)+72))
	if dl == 0 {
		goto b2
	}
	gM = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, y, dk)
	a = m.M
	P = gM
b3:
	if P != 0 {
		goto b4
	}
	ag = y
	ah = 478
	goto O
b2:
	gN = m.Env.PyObject_GetAttr(m, y, dk)
	a = m.M
	P = gN
	goto b3
b4:
	dm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dm {
		goto av
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dn
	if dn != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ad = m.Env.PyObject_VectorcallMethod(m, gP, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	do = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < do {
		goto aw
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dp
	if dp != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	dq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dq {
		goto ax
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dr
	if dr != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ax:
	if ad == 0 {
		n = 478
		goto c
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ds {
		goto ay
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dt
	if dt != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ay:
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < du {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = du + 1
b5:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dv
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ae = m.Env.PyObject_VectorcallMethod(m, gR, b+56, int32(-2147483647), dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	dw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dw {
		goto az
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dx
	if dx != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if ae == 0 {
		n = 479
		goto c
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dy {
		goto b
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dz
	if dz == 0 {
		ar = ae
		goto m
	}
	goto b
bY:
	gV = m.Env.PyObject_GetAttr(m, c, dA)
	a = m.M
	J = gV
	goto bZ
b0:
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[158])))
	v = Fn11110(m, gX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	if v == 0 {
		n = 481
		goto c
	}
	gY = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[167])))
	gZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(gZ)+72))
	if dD == 0 {
		goto b6
	}
	g0 = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, v, dC)
	a = m.M
	K = g0
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	if K != 0 {
		goto b8
	}
	o = v
	p = 481
	goto d
b6:
	g1 = m.Env.PyObject_GetAttr(m, v, dC)
	a = m.M
	K = g1
	goto b7
b8:
	dE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dE {
		goto aA
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dF
	if dF != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aA:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dG
	dH = Fn11229(m, J, K)
	a = m.M
	if !(dG <= dH) {
		n = 481
		goto c
	}
	dI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dI {
		goto aB
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dJ
	if dJ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aB:
	dK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dK {
		goto aC
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dL
	if dL != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aC:
	if dH == 0 {
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dM {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dM + 1
b9:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dN
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	af = m.Env.PyObject_VectorcallMethod(m, g3, b+56, int32(-2147483647), dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dO {
		goto aD
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dP
	if dP != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if af == 0 {
		d = 482
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dQ {
		goto b
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dR
	if dR != 0 {
		goto b
	}
	ar = af
	goto m
aZ:
	g7 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+84))
	if -1 < g8 {
		goto n
	}
	if -1 < ec {
		goto n
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(L)+84))
	if g9&1073741824 == 0 {
		goto n
	}
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if ha&64 == 0 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(L)+172))
	if aV == 0 {
		goto ca
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if ed < 1 {
		r = q
		goto g
	}
	aW = aV + 16
	ee = ed
cb:
	hb = *(*int32)(unsafe.Add(a, uint32(aW)))
	if hb == z {
		goto v
	}
	ef = ee + -1
	if ef == 0 {
		r = q
		goto g
	}
	aW = aW + 4
	ee = ef
	goto cb
n:
	hd = m.Env.PyErr_GivenExceptionMatches(m, L, z)
	a = m.M
	aY = hd
	goto P
ca:
	aX = L
cc:
	if aX == 0 {
		goto cd
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aX)+128))
	if eg != z {
		aX = eg
		goto cc
	}
	goto v
cd:
	hc = m.G14
	aY = base.B2i32(z == hc)
	goto P
a0:
	hg = m.Env.PyObject_GetAttr(m, c, eh)
	a = m.M
	k = hg
	goto a1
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
	fr = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fr
	hz = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[170])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 49332
	fF = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aO
	}
	bS = J + 6181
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
	bU = J + 30144
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bU
	fG = m.G10
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_Format(m, fH, J+122397, b)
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
	Fn13203(m, bX+49300, 461, bX+2479)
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
	Fn13203(m, fl+49300, 479, fl+2479)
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
	bQ = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[171])))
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
	ft = Fn13324(m, l3, l1+l2<<2, b+72, b+64, l2, aW, fs+49332, bG)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au + 49332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au + 122975
	fx = m.G10
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_Format(m, fy, au+122397, b+32)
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
	bS = J + 7131
	goto aP
aQ:
	bT = 1
	goto aR
aS:
	bU = J + 122975
	goto aT
aU:
	fK = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[172])))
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
	b4 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[173])))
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
	cs = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[174])))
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
	Fn13203(m, eJ+49300, as, eJ+2479)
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
	f5 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[175])))
	bc = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[176])))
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
	cK = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[174])))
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
	fW = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[175])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[177])))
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
	gd = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[175])))
	be = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[178])))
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
	gj = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[175])))
	bg = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[179])))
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
	c1 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[180])))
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
	dT = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[181])))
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
	hc = m.Env.Py_EnterRecursiveCall(m, hb+19140)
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
	m.Env.PyErr_SetString(m, hg, he+55227)
	a = m.M
au:
	P = 0
	goto as
bT:
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[182])))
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
	gV = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[175])))
	br = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[179])))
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
	gP = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[175])))
	bo = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[178])))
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
	du = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[174])))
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
	gH = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[175])))
	bm = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[176])))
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
	c2 = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[171])))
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
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[183])))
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
	dc = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[174])))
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
	gC = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[175])))
	bk = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[177])))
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
	dI = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[180])))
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
	ho = m.Env.Py_EnterRecursiveCall(m, hn+19140)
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
	m.Env.PyErr_SetString(m, hs, hq+55227)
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
func Fn13519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fz, b, b3, fA, bg, bh, b4, bi, b5, bj, b6, bk, b7, bl, fB, fC int32
	var b8, fD, b9, fE, ca, aF, cb, fF, cc, fG, bm, aG, cd, ce, aH, cf int32
	var bn, bo, bp, cg, bq, ch, fH, ci, fI, cj, aI, fJ, ck, fK, ad, fL int32
	var cl, cm, fM, fN, fO, aJ, cn, co, aK, cp, cq, aL, cr, cs, aM, ct int32
	var cu, cv, aN, cw, p, d, ae, g, br, cx, cy, cz, cA, fP, fQ, af int32
	var cB, fR, fS, fT, bs, fU, cC, cD, bt, fV, cE, bu, cF, e, fW, fX int32
	var fY, fZ, f0, cG, cH, f1, cI, cJ, f2, bv, f3, ag, cK, cL, f4, f5 int32
	var f6, cM, f7, bw, f8, cN, cO, f9, bx, ga, ah, cP, cQ, gb, gc, gd int32
	var ge, gf, cR, u, gg, cS, gh, cT, gi, gj, s, gk, cU, cV, cW, cX int32
	var gl, gm, aO, aP, cY, cZ, c0, c1, ai, P, c2, c3, c4, aj, c5, c6 int32
	var c7, c8, c9, gn, da, gp, db, gq, dc, dd, D, gr, de, gs, df, gt int32
	var gu, Q, gv, by, dg, dh, gw, di, gx, dj, dk, gy, c, gz, gA, gB int32
	var dl, gC, dm, gD, gE, aQ, aR, dn, do, bz, dp, dq, dr, R, gF, gG int32
	var ds, dt, du, gH, dv, gI, bA, gJ, ak, dw, dx, gK, gL, gM, dy, gN int32
	var bB, gO, E, gP, dz, gQ, dA, gR, gS, f, gT, dB, dC, dD, al, gU int32
	var dE, gV, gW, gX, bC, gY, gZ, dF, g0, g1, dG, g2, aS, bD, dH, dI int32
	var dJ, dK, am, g3, dL, bE, bF, bG, g4, g5, bH, dM, g6, bI, g7, g8 int32
	var dN, g9, ha, hb, hc, hd, he, hf, hg, dO, hh, hi, dP, hj, hk, hl int32
	var hm, hn, ho, dQ, hp, hq, hr, hs, ht, hu, bJ, hv, bK, hw, hx, S int32
	var dR, h, dS, bL, dT, dU, hy, dV, hz, dW, hA, r, an, hB, bM, F int32
	var hC, dX, bN, dY, bO, dZ, hD, G, H, I, d0, hE, bP, hF, ao, d1 int32
	var d2, hG, hH, hI, bQ, bR, d3, v, d4, d5, d6, d7, hJ, hK, hL, hM int32
	var x, d8, d9, aT, hN, hO, ea, hP, hQ, hR, eb, ec, ed, ee, ef, eg int32
	var eh, hS, hT, ap, T, U, hU, V, hV, hW, hX, hY, ei, J, hZ, h0 int32
	var h1, ej, bS, h2, h3, t, ek, el, em, en, h4, h5, bT, i, eo, bU int32
	var ep, eq, er, es, h6, h7, W, et, h8, eu, ev, h9, ew, ia, ex, ib int32
	var ic, ey, ez, id, eA, ie, eB, ig, ih, eC, eD, ii, eE, ij, eF, ik int32
	var il, eG, bV, im, in, io, ip, eH, eI, eJ, bW, iq, ir, y, eK, is int32
	var eL, it, eM, iu, iv, w, eN, eO, iw, ix, aq, ar, eP, eQ, bX, bY int32
	var eR, eS, K, aU, as, aV, aW, eT, eU, eV, eW, iy, bZ, iz, iA, X int32
	var eX, eY, at, au, aX, aY, av, aw, ax, ay, az, iB, iC, Y, b0, aZ int32
	var a0, a1, a2, eZ, e0, a3, iD, iE, Z, e1, e2, e3, e4, e5, e6, j int32
	var k, l, n, o, e7, aa, ab, ac, L, z, aA, A, a4, e8, e9, fa int32
	var fb, a5, fc, fd, a6, fe, ff, fg, fh, fi, iF, b1, a7, a8, a9, ba int32
	var bb, b2, fj, B, N, q, O, C, fk, fl, fm, fn, fo, fp, bc, fq int32
	var fr, bd, fs, ft, be, fu, fv, bf, fw, fx, aB, aC int32
	var fy, iG int64
	var iH, iI, aD, aE float64
	_, _ = fL, fO
	fz = m.G0
	b = fz - 80
	m.G0 = b
	fy = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fy
	b3 = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fA
	iG = *(*int64)(unsafe.Add(a, uint32(b3)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iG
	if l3 == 0 {
		goto M
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bg <= -1 {
		goto f
	}
	if bg == 0 {
		goto M
	}
	switch l2 + -2 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto az
	default:
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad + 94073
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad + 30144
	fL = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aB
	}
	cl = ad + 6181
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cl
	if l2 < 2 {
		goto aD
	}
	cm = 4
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cm
	fM = m.G10
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = m.Env.PyErr_Format(m, fN, ad+122397, b)
	a = m.M
f:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aK == 0 {
		goto p
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cp {
		goto p
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cq
	if cq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
p:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aL == 0 {
		goto q
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cr {
		goto q
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cs
	if cs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
q:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aM == 0 {
		goto r
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ct {
		goto r
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = cu
	if cu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
r:
	cv = m.G1
	Fn13446(m, cv+93740, 118, cv+2762)
	a = m.M
	aB = 0
	aC = b
h:
	m.G0 = aC + 80
	return aB
s:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+32))
	g = *(*int32)(unsafe.Add(a, uint32(b)+36))
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = br
	cx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cx {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cx + 1
aF:
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cy {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cy + 1
aG:
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cz {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cz + 1
aH:
	cA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+87)))
	if fP&1 != 0 {
		goto aI
	}
	fQ = m.G1
	af = m.Env.PyObject_Repr(m, g)
	a = m.M
	if af != 0 {
		goto aJ
	}
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cB
	j = p
	k = g
	l = d
	n = cB
	o = 121
a:
	e7 = 0
	aa = j
	ab = k
	ac = l
	L = e7
	z = n
	aA = o
	A = e7
i:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a4 == 0 {
		goto t
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e8 {
		goto t
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = e9
	if e9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
t:
	if A == 0 {
		goto u
	}
	fa = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fa {
		goto u
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fb
	if fb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a5 == 0 {
		goto v
	}
	fc = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fc {
		goto v
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fd
	if fd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
v:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a6 == 0 {
		goto w
	}
	fe = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fe {
		goto w
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ff
	if ff != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
w:
	if z == 0 {
		goto x
	}
	fg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fg {
		goto x
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fh
	if fh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
x:
	fi = m.G1
	Fn13446(m, fi+93740, aA, fi+2762)
	a = m.M
	if L != 0 {
		goto aK
	}
	B = 0
	N = aa
	q = b
	O = ab
	C = ac
j:
	fk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fk {
		goto P
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fl
	if fl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
P:
	fm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fm {
		goto Q
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fn
	if fn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Q:
	if C == 0 {
		goto y
	}
	fo = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fo {
		goto y
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fp
	if fp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	bc = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if bc == 0 {
		goto z
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fq {
		goto z
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fr
	if fr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
z:
	bd = *(*int32)(unsafe.Add(a, uint32(q)+36))
	if bd == 0 {
		goto A
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fs {
		goto A
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ft
	if ft != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
A:
	be = *(*int32)(unsafe.Add(a, uint32(q)+40))
	if be == 0 {
		goto B
	}
	fu = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fu {
		goto B
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fv
	if fv != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
B:
	bf = *(*int32)(unsafe.Add(a, uint32(q)+44))
	if bf == 0 {
		aB = B
		aC = q
		goto h
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fw {
		aB = B
		aC = q
		goto h
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fx
	if fx != 0 {
		aB = B
		aC = q
		goto h
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	aB = B
	aC = q
	goto h
k:
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cw
	p = aN
	d = cw
	goto s
aL:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aJ == 0 {
		goto f
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cn {
		goto f
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = co
	if co != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto f
M:
	bm = 0
	switch l2 + -2 {
	case 0:
		bn = bm
		bo = bm
		goto R
	case 1:
		ce = bm
		goto S
	case 2:
		goto aM
	default:
		goto aA
	}
N:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b6 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b6 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	b7 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < b7 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = b7 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bk
	bl = 0
	fB = m.G1
	fC = Fn13492(m, l3, l1+l2<<2, b+56, bl, b+32|8, l2+-2, bg, fB+94073, bl)
	a = m.M
	if fC < bl {
		goto aL
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b8 != 0 {
		aF = b8
		goto aP
	}
	fD = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < b9 {
		goto aQ
	}
	fE = m.G5
	*(*int32)(unsafe.Add(a, uint32(fE))) = b9 + 1
aQ:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ca
	aF = ca
aP:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cb != 0 {
		p = aF
		d = cb
		goto s
	}
	fF = m.G5
	cc = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < cc {
		aN = aF
		goto k
	}
	fG = m.G5
	*(*int32)(unsafe.Add(a, uint32(fG))) = cc + 1
	aN = aF
	goto k
O:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < b5 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = b5 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bi
	goto N
az:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < b4 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = b4 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bh
	goto O
R:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cg {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cg + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ch = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ch {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ch + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bq
	if bn != 0 {
		aI = bn
		goto aV
	}
	fH = m.G5
	ci = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < ci {
		goto aW
	}
	fI = m.G5
	*(*int32)(unsafe.Add(a, uint32(fI))) = ci + 1
aW:
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cj
	aI = cj
aV:
	if bo != 0 {
		p = aI
		d = bo
		goto s
	}
	fJ = m.G5
	ck = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < ck {
		aN = aI
		goto k
	}
	fK = m.G5
	*(*int32)(unsafe.Add(a, uint32(fK))) = ck + 1
	aN = aI
	goto k
S:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cf {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cf + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aH
	bn = aH
	bo = ce
	goto R
aM:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cd {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cd + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aG
	ce = aG
	goto S
aB:
	cl = ad + 7131
	goto aC
aD:
	cm = 2
	goto aE
T:
	if 1073741823 < b2 {
		B = a7
		N = a8
		q = a9
		O = ba
		C = bb
		goto j
	}
	fj = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = fj
	if fj != 0 {
		B = a7
		N = a8
		q = a9
		O = ba
		C = bb
		goto j
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	B = a7
	N = a8
	q = a9
	O = ba
	C = bb
	goto j
aZ:
	eZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eZ {
		goto U
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = e0
	if e0 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
U:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	iD = m.G10
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	Z = Fn13443(m, iE, b+60, -2147483647, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	e1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e1 {
		goto V
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e2
	if e2 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
V:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e3
	if Z == e3 {
		j = p
		k = g
		l = d
		n = a3
		o = b0
		goto a
	}
	e4 = 0
	Fn13514(m, Z, e4)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < e5 {
		goto W
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e6
	if e6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	j = p
	k = g
	l = d
	n = e4
	o = b0
	goto a
l:
	j = aZ
	k = a0
	l = a1
	n = 0
	o = a2
	goto a
X:
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[186])))
	Y = m.Env.PyUnicode_Concat(m, iC, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	b0 = 121
	if Y != 0 {
		goto aZ
	}
	aZ = p
	a0 = g
	a1 = d
	a2 = b0
	goto l
aI:
	fU = m.G36
	if cA != fU {
		goto a0
	}
	cC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cC {
		e = g
		goto a1
	}
	cD = cC + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cD
	cE = g
	bu = cD
a2:
	if 1073741823 < bu {
		goto Y
	}
	cF = bu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cF
	if cF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	e = cE
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	fW = m.G5
	if p != fW {
		c = p
		goto e
	}
	fX = m.G31
	if d == fX {
		goto Z
	}
	fY = m.G30
	if d == fY {
		goto Z
	}
	fZ = m.G5
	if d != fZ {
		goto a3
	}
Z:
	f0 = m.G31
	cI = base.B2i32(d == f0)
a4:
	if cI == 0 {
		goto a5
	}
	cJ = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[187])))
	bv = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[188])))
	f3 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, f2, bv, f3)
	a = m.M
	if ag == 0 {
		goto a6
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cK {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cK + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	D = ag
a8:
	gr = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[189])))
	gs = *(*int32)(unsafe.Add(a, uint32(D)+4))
	df = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if df == 0 {
		goto a9
	}
	gt = m.T0[df].(func(*base.Module, int32, int32) int32)(m, D, de)
	a = m.M
	Q = gt
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	gv = m.G5
	if Q != 0 {
		goto bb
	}
	by = 0
	aa = gv
	ab = e
	ac = d
	L = by
	z = by
	aA = 125
	A = by
	goto i
aJ:
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[190])))
	fS = *(*int32)(unsafe.Add(a, uint32(af)+4))
	fT = m.G17
	if fS == fT {
		*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
		az = af
		goto X
	}
	bs = Fn13520(m, af, fR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	if bs != 0 {
		az = bs
		goto X
	}
	j = p
	k = g
	l = d
	n = 0
	o = 121
	goto a
a0:
	bt = m.Env.PyNumber_Long(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bt
	if bt == 0 {
		j = p
		k = g
		l = d
		n = 0
		o = 122
		goto a
	}
	fV = *(*int32)(unsafe.Add(a, uint32(g)))
	cE = bt
	bu = fV
	goto a2
e:
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[191])))
	if gA == 0 {
		goto aa
	}
	gB = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[192])))
	gC = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(gC)+72))
	if dm == 0 {
		goto bc
	}
	gD = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, ae, dl)
	a = m.M
	aQ = gD
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	aR = 128
	if aQ == 0 {
		aZ = c
		a0 = e
		a1 = d
		a2 = aR
		goto l
	}
	dn = 0
	do = m.Env.PySequence_Contains(m, aQ, c)
	a = m.M
	if do < dn {
		j = c
		k = e
		l = d
		n = dn
		o = aR
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dp = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dp {
		goto ab
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = dq
	if dq != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
ab:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dr
	if do == 1 {
		goto aa
	}
	R = m.Env.PyObject_Repr(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	if R == 0 {
		j = c
		k = e
		l = d
		n = dr
		o = aR
		goto a
	}
	gF = m.G23
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	Fn13514(m, gG, R)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ds {
		goto ac
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dt
	if dt != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ac:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = du
	j = c
	k = e
	l = d
	n = du
	o = aR
	goto a
a3:
	cG = 0
	cH = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	f1 = m.G5
	if cG <= cH {
		cI = cH
		goto a4
	}
	j = f1
	k = e
	l = d
	n = cG
	o = 124
	goto a
ad:
	gy = m.G5
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
	c = dk
	goto e
a5:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cN
	cO = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[187])))
	bx = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[188])))
	ga = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, f9, bx, ga)
	a = m.M
	if ah == cN {
		goto be
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cP {
		u = ah
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cP + 1
	u = ah
ae:
	gg = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[193])))
	gh = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(gh)+72))
	if cT == 0 {
		goto bf
	}
	gi = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, u, cS)
	a = m.M
	s = gi
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	gk = m.G5
	cU = 127
	if s != 0 {
		goto bh
	}
	cV = 0
	aa = gk
	ab = e
	ac = d
	L = cV
	z = cV
	aA = cU
	A = u
	goto i
a6:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto af
	}
	f4 = m.G11
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_GivenExceptionMatches(m, cL, f5)
	a = m.M
	if f6 != 0 {
		goto bi
	}
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cM
	f7 = m.G5
	j = f7
	k = e
	l = d
	n = cM
	o = 125
	goto a
af:
	bw = Fn13448(m, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bw
	f8 = m.G5
	if bw != 0 {
		D = bw
		goto a8
	}
	j = f8
	k = e
	l = d
	n = 0
	o = 125
	goto a
bi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
ag:
	j = dd
	k = e
	l = d
	n = 0
	o = 127
	goto a
be:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto bj
	}
	gb = m.G11
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = m.G5
	ge = m.Env.PyErr_GivenExceptionMatches(m, cQ, gc)
	a = m.M
	if ge == 0 {
		dd = gd
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	gf = m.G5
	cR = Fn13448(m, bx)
	a = m.M
	if cR == 0 {
		dd = gf
		goto ag
	}
	u = cR
	goto ae
bf:
	gj = m.Env.PyObject_GetAttr(m, u, cS)
	a = m.M
	s = gj
	goto bg
bh:
	cW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cW {
		goto ah
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cX
	if cX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ah:
	gl = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gm = m.G43
	if gl == gm {
		goto bk
	}
	ai = s
	P = 0
	c2 = b + 60
	c3 = -2147483647
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	c4 = 0
	aj = Fn13443(m, ai, c2, c3, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	if P == c4 {
		goto C
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c5 {
		goto C
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c6
	if c6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
C:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c8 {
		goto ai
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c9
	if c9 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	gn = m.G5
	if aj != 0 {
		goto bm
	}
	da = 0
	aa = gn
	ab = e
	ac = d
	L = c7
	z = da
	aA = cU
	A = da
	goto i
bk:
	aO = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cY {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cY + 1
bn:
	cZ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cZ {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cZ + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	c0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c0 {
		goto aj
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c1
	if c1 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aj:
	ai = aP
	P = aO
	c2 = b + 56
	c3 = 2
	goto bl
bm:
	gp = m.G5
	db = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < db {
		c = aj
		goto e
	}
	gq = m.G5
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = dc
	if dc != 0 {
		c = aj
		goto e
	}
	dk = aj
	goto ad
a9:
	gu = m.Env.PyObject_GetAttr(m, D, de)
	a = m.M
	Q = gu
	goto ba
bb:
	dg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dg {
		goto ak
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dh
	if dh != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	gw = m.G5
	di = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < di {
		c = Q
		goto e
	}
	gx = m.G5
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = dj
	if dj != 0 {
		c = Q
		goto e
	}
	dk = Q
	goto ad
aa:
	gH = m.G5
	if d != gH {
		r = d
		goto bp
	}
	dv = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[187])))
	bA = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[188])))
	gJ = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, gI, bA, gJ)
	a = m.M
	if ak == 0 {
		goto bq
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dw {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dw + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	E = ak
bs:
	gP = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[189])))
	gQ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(gQ)+72))
	if dA == 0 {
		goto bt
	}
	gR = m.T0[dA].(func(*base.Module, int32, int32) int32)(m, E, dz)
	a = m.M
	f = gR
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	gT = m.G5
	dB = 130
	if f == 0 {
		aZ = c
		a0 = e
		a1 = gT
		a2 = dB
		goto l
	}
	dC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dC {
		goto al
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dD
	if dD != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gU = m.G35
	if al != gU {
		goto bv
	}
	dE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gV = m.G35
	if dE != gV {
		goto bw
	}
	iH = *(*float64)(unsafe.Add(a, uint32(f)+8))
	iI = *(*float64)(unsafe.Add(a, uint32(c)+8))
	gW = m.G31
	if base.F64_ne(iI, iH) != 0 {
		goto c
	}
	h = gW
b:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	dS = h
bx:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dT = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < dT {
		goto am
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = dU
	if dU != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	hy = m.G5
	dV = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < dV {
		goto an
	}
	hz = m.G5
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = dW
	if dW != 0 {
		goto an
	}
	hA = m.G5
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
an:
	r = dS
bp:
	an = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hB = *(*int32)(unsafe.Add(a, uint32(an)+92))
	bM = hB
by:
	F = *(*int32)(unsafe.Add(a, uint32(bM)))
	if F == 0 {
		goto bz
	}
	hC = m.G5
	if F != hC {
		goto bA
	}
bz:
	dX = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if dX != 0 {
		bM = dX
		goto by
	}
	bN = 0
	G = bN
	H = bN
	I = bN
bB:
	d0 = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[187])))
	bP = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[194])))
	hF = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, hE, bP, hF)
	a = m.M
	if ao == 0 {
		goto bC
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d1 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = d1 + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	v = ao
bE:
	d4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+52))
	d6 = *(*int32)(unsafe.Add(a, uint32(d4)+56))
	if d6 == 0 {
		goto ao
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	if d7 == 0 {
		goto ao
	}
	hJ = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, v, e)
	a = m.M
	x = hJ
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	if x != 0 {
		goto bF
	}
	ap = v
	T = 0
	U = 132
m:
	hU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn13425(m, hU)
	a = m.M
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	hV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn13425(m, hV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	Fn13425(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	hW = m.G54
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = Fn13500(m, an, hX)
	a = m.M
	if hY == V {
		aX = V
		aY = U
		goto D
	}
	ei = m.G1
	Fn13446(m, ei+93740, U, ei+2762)
	a = m.M
	Fn13501(m, an, b+72, b+68, b+76)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != 0 {
		goto bG
	}
	hZ = m.G1
	h0 = m.G6
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	m.Env.PyErr_SetString(m, h1, hZ+54429)
	a = m.M
	aX = V
	aY = 135
D:
	av = T
	aw = aX
	ax = aY
	ay = 0
n:
	Fn13504(m, an, H, G, I)
	a = m.M
	aa = c
	ab = e
	ac = r
	L = av
	z = aw
	aA = ax
	A = ay
	goto i
bc:
	gE = m.Env.PyObject_GetAttr(m, ae, dl)
	a = m.M
	aQ = gE
	goto bd
bq:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto aq
	}
	gK = m.G11
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_GivenExceptionMatches(m, dx, gL)
	a = m.M
	if gM != 0 {
		goto bH
	}
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dy
	gN = m.G5
	j = c
	k = e
	l = gN
	n = dy
	o = 130
	goto a
aq:
	bB = Fn13448(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB
	gO = m.G5
	if bB != 0 {
		E = bB
		goto bs
	}
	j = c
	k = e
	l = gO
	n = 0
	o = 130
	goto a
bH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
bt:
	gS = m.Env.PyObject_GetAttr(m, E, dz)
	a = m.M
	f = gS
	goto bu
E:
	dR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dR {
		h = S
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = dR + 1
	h = S
	goto b
F:
	hx = m.G30
	S = hx
	goto E
G:
	hw = m.G31
	if bK == 0 {
		S = hw
		goto E
	}
	goto F
d:
	bJ = m.Env.PyObject_RichCompare(m, c, f, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ
	hv = m.G5
	if bJ == 0 {
		aZ = c
		a0 = e
		a1 = hv
		a2 = dB
		goto l
	}
	dS = bJ
	goto bx
bI:
	ht = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hu = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bK = ht - hu
	goto G
bJ:
	ha = m.G17
	if al != ha {
		goto bK
	}
	hb = m.G31
	if c == f {
		h = hb
		goto b
	}
	hc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hd = m.G17
	if hc != hd {
		goto d
	}
	he = m.G30
	hf = m.G31
	hg = m.Env.PyUnicode_Equal(m, c, f)
	a = m.M
	if hg != 0 {
		goto bL
	}
	dO = he
bM:
	h = dO
	goto b
c:
	g9 = m.G30
	h = g9
	goto b
bv:
	g0 = m.G36
	if al != g0 {
		goto bJ
	}
	g1 = m.G31
	if c == f {
		h = g1
		goto b
	}
	dG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g2 = m.G36
	if dG != g2 {
		goto bN
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aS != bD {
		goto bO
	}
	am = int32(uint32(aS) >> 3)
bP:
	g3 = m.G31
	if am == 0 {
		S = g3
		goto E
	}
	if am == 1 {
		goto bI
	}
	dL = am<<2 + 8
	bE = c + dL
	bF = f + dL
	bG = am
bQ:
	g4 = *(*int32)(unsafe.Add(a, uint32(bE)))
	g5 = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = g4 - g5
	if uint32(bG) < 2 {
		bK = bH
		goto G
	}
	dM = -4
	if bH == 0 {
		bE = bE + dM
		bF = bF + dM
		bG = bG + -1
		goto bQ
	}
	bK = bH
	goto G
bw:
	gX = m.G36
	if dE != gX {
		goto d
	}
	aD = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(bC) {
		goto bR
	}
	gY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	gZ = m.G31
	if base.F64_ne(aD, base.F64_convert_i32_s(gY*(1-bC&3))) != 0 {
		goto c
	}
	h = gZ
	goto b
bR:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(aD)<<1) {
		goto c
	}
	dF = bC & 3
	if base.F64_ge(aD, float64(0)) == 0 {
		goto bS
	}
	if 1 < uint32(dF) {
		goto c
	}
	if base.F64_lt(aD, float64(1.073741824e+09)) == 0 {
		goto d
	}
	goto c
bS:
	if dF == 0 {
		goto c
	}
	if base.F64_gt(aD, float64(-1.073741824e+09)) == 0 {
		goto d
	}
	goto c
bN:
	g6 = m.G35
	if dG != g6 {
		goto d
	}
	aE = *(*float64)(unsafe.Add(a, uint32(f)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bI) {
		goto bT
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g8 = m.G31
	if base.F64_ne(aE, base.F64_convert_i32_s(g7*(1-bI&3))) != 0 {
		goto c
	}
	h = g8
	goto b
bO:
	dH = 3
	dI = aS & dH
	if dI != bD&dH {
		goto F
	}
	dJ = 3
	dK = int32(uint32(aS) >> (uint(dJ) % 32))
	if base.B2i32(dK-int32(uint32(bD)>>(uint(dJ)%32)) != 0)&base.B2i32(dI != 1) != 0 {
		goto F
	}
	am = dK
	goto bP
bT:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(aE)<<1) {
		goto c
	}
	dN = bI & 3
	if base.F64_ge(aE, float64(0)) == 0 {
		goto bU
	}
	if 1 < uint32(dN) {
		goto c
	}
	if base.F64_lt(aE, float64(1.073741824e+09)) != 0 {
		goto c
	}
	goto d
bU:
	if dN == 0 {
		goto c
	}
	if base.F64_gt(aE, float64(-1.073741824e+09)) == 0 {
		goto d
	}
	goto c
bK:
	hh = m.G37
	if al != hh {
		goto bV
	}
	hi = m.G31
	if c == f {
		h = hi
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hj = m.G37
	if dP != hj {
		goto bW
	}
	hk = Fn13521(m, c, f)
	a = m.M
	h = hk
	goto b
bL:
	dO = hf
	goto bM
bV:
	hn = m.G38
	if al != hn {
		goto d
	}
	ho = m.G31
	if c == f {
		h = ho
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hp = m.G38
	if dQ != hp {
		goto bX
	}
	hq = Fn13523(m, c, f)
	a = m.M
	h = hq
	goto b
bW:
	hl = m.G38
	if dP != hl {
		goto d
	}
	hm = Fn13522(m, c, f)
	a = m.M
	h = hm
	goto b
bX:
	hr = m.G37
	if dQ != hr {
		goto d
	}
	hs = Fn13524(m, c, f)
	a = m.M
	h = hs
	goto b
bA:
	dY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dY {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dY + 1
bY:
	bO = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < dZ {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = dZ + 1
bZ:
	hD = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	G = F
	H = bO
	I = hD
	goto bB
g:
	av = i
	aw = at
	ax = au
	ay = 0
	goto n
ar:
	eX = *(*int32)(unsafe.Add(a, uint32(X)))
	if eX <= 1073741823 {
		goto b0
	}
	B = X
	N = c
	q = b
	O = e
	C = r
	goto j
bC:
	d2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d2 == 0 {
		goto as
	}
	hG = m.G11
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = m.Env.PyErr_GivenExceptionMatches(m, d2, hH)
	a = m.M
	if hI != 0 {
		goto b1
	}
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bQ
	ap = bQ
	T = bQ
	U = 132
	goto m
as:
	bR = Fn13448(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bR
	if bR != 0 {
		v = bR
		goto bE
	}
	d3 = 0
	ap = d3
	T = d3
	U = 132
	goto m
b1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
ao:
	if d5 == 0 {
		goto b2
	}
	hK = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	if hK != 0 {
		hL = Fn13525(m, v, e)
		a = m.M
		x = hL
		goto ap
	}
b2:
	hM = Fn13526(m, v, e)
	a = m.M
	x = hM
	goto ap
bF:
	d8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d8 {
		goto at
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d9
	if d9 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
at:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[191])))
	if hO == aT {
		goto b3
	}
	ea = 133
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[195])))
	hR = m.Env.PyObject_HasAttrWithError(m, x, hQ)
	a = m.M
	switch hR + 1 {
	case 0:
		ap = aT
		T = x
		U = ea
		goto m
	case 1:
		goto b4
	default:
	}
b3:
	if H == 0 {
		goto H
	}
	eb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eb {
		goto H
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ec
	if ec != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
H:
	if G == 0 {
		goto I
	}
	ed = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ed {
		goto I
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ee
	if ee != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
I:
	if I == 0 {
		goto J
	}
	ef = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ef {
		goto J
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eg
	if eg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
J:
	X = x
	goto ar
b4:
	eh = 0
	hS = m.G23
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	Fn13514(m, hT, eh)
	a = m.M
	ap = eh
	T = x
	U = ea
	goto m
bG:
	ej = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ej {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ej + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bS
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	t = Fn13443(m, h3, b+60, -2147483646, bS)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ek {
		goto au
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = el
	if el != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
au:
	em = 135
	if t == 0 {
		aX = bS
		aY = em
		goto D
	}
	en = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < en {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = en + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	bT = 0
	i = m.Env.PyObject_VectorcallMethod(m, h5, b+56, int32(-2147483646), bT)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eo {
		goto K
	}
	bU = eo + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bU
	if bU != 0 {
		eq = bU
		goto b7
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ep {
		goto K
	}
	eq = ep
b7:
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = er
	if er != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	if i == 0 {
		aX = bT
		aY = em
		goto D
	}
	Fn13425(m, T)
	a = m.M
	es = 136
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[194])))
	W = Fn13436(m, h7)
	a = m.M
	if W == 0 {
		at = bT
		au = es
		goto g
	}
	et = 0
	h8 = m.Env.PyObject_SetItem(m, W, e, i)
	a = m.M
	if !(et <= h8) {
		av = i
		aw = et
		ax = es
		ay = W
		goto n
	}
	eu = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eu {
		goto av
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ev
	if ev != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
av:
	h9 = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[198])))
	ia = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(ia)+76))
	if ex == 0 {
		goto b8
	}
	ib = m.T0[ex].(func(*base.Module, int32, int32, int32) int32)(m, i, ew, e)
	a = m.M
	ey = ib
b9:
	ez = 0
	if ez <= ey {
		goto ca
	}
	at = ez
	au = 137
	goto g
b8:
	ic = m.Env.PyObject_SetAttr(m, i, ew, e)
	a = m.M
	ey = ic
	goto b9
ca:
	id = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[199])))
	ie = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(ie)+76))
	if eB == 0 {
		goto cb
	}
	ig = m.T0[eB].(func(*base.Module, int32, int32, int32) int32)(m, i, eA, c)
	a = m.M
	eC = ig
cc:
	eD = 0
	if eD <= eC {
		goto cd
	}
	at = eD
	au = 138
	goto g
cb:
	ih = m.Env.PyObject_SetAttr(m, i, eA, c)
	a = m.M
	eC = ih
	goto cc
cd:
	ii = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[195])))
	ij = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(ij)+76))
	if eF == 0 {
		goto ce
	}
	ik = m.T0[eF].(func(*base.Module, int32, int32, int32) int32)(m, i, eE, r)
	a = m.M
	eG = ik
cf:
	bV = 0
	if bV <= eG {
		goto cg
	}
	eK = 139
ch:
	av = i
	aw = 0
	ax = eK
	ay = bV
	goto n
ce:
	il = m.Env.PyObject_SetAttr(m, i, eE, r)
	a = m.M
	eG = il
	goto cf
o:
	iy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn13425(m, iy)
	a = m.M
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bZ
	iz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn13425(m, iz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bZ
	iA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn13425(m, iA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bZ
	Fn13504(m, an, H, G, I)
	a = m.M
	X = i
	goto ar
ci:
	is = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[200])))
	it = *(*int32)(unsafe.Add(a, uint32(y)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(it)+72))
	if eM == 0 {
		goto cj
	}
	iu = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, y, eL)
	a = m.M
	w = iu
ck:
	if w != 0 {
		goto cl
	}
	av = i
	aw = y
	ax = bW
	ay = bV
	goto n
cg:
	im = m.G31
	if r == im {
		goto aw
	}
	in = m.G30
	if r == in {
		goto aw
	}
	io = m.G5
	if r != io {
		goto cm
	}
aw:
	ip = m.G31
	eJ = base.B2i32(r == ip)
cn:
	if eJ == 0 {
		goto o
	}
	bW = 142
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[188])))
	y = Fn13436(m, ir)
	a = m.M
	if y != 0 {
		goto ci
	}
	eK = bW
	goto ch
cm:
	eH = 0
	eI = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if eH <= eI {
		eJ = eI
		goto cn
	}
	at = eH
	au = 140
	goto g
cj:
	iv = m.Env.PyObject_GetAttr(m, y, eL)
	a = m.M
	w = iv
	goto ck
cl:
	eN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eN {
		goto ax
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eO
	if eO != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ax:
	iw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ix = m.G43
	if iw == ix {
		goto co
	}
	K = w
	aU = -2147483647
	as = 0
	aV = b + 60
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	aW = Fn13443(m, K, aV, aU, 0)
	a = m.M
	Fn13425(m, as)
	a = m.M
	eT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eT {
		goto ay
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eU
	if eU != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ay:
	if aW != 0 {
		goto cp
	}
	at = 0
	au = bW
	goto g
co:
	aq = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eP {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = eP + 1
cq:
	eQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eQ {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = eQ + 1
cr:
	bX = 2
	bY = b + 56
	eR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eR {
		K = aq
		aU = bX
		as = ar
		aV = bY
		goto L
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eS
	if eS != 0 {
		K = aq
		aU = bX
		as = ar
		aV = bY
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	K = aq
	aU = bX
	as = ar
	aV = bY
	goto L
cp:
	eV = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eV {
		goto o
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eW
	if eW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	goto o
b0:
	eY = eX + 1
	*(*int32)(unsafe.Add(a, uint32(X))) = eY
	b1 = X
	a7 = X
	a8 = c
	a9 = b
	ba = e
	bb = r
	b2 = eY
	goto T
aK:
	iF = *(*int32)(unsafe.Add(a, uint32(L)))
	b1 = L
	a7 = 0
	a8 = aa
	a9 = b
	ba = ab
	bb = ac
	b2 = iF
	goto T
}
