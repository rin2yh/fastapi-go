//go:build !arm64 && !amd64

package p64

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p63"
	"unsafe"
)

func Fn1137(m *base.Module, l0 int32) int32 {
	a := m.M
	var et, b, eu, bj, ev, ew, ex, bk, bl, aC, aO, bm, bn, bo, bp, bq int32
	var br, aP, ey, ez, eA, eB, aQ, bs, aR, bt, eC, bu, aS, eD, bv, eE int32
	var bw, bx, by, bz, bA, bB, bC, aT, o, ae, bD, bE, aU, eF, eG, O int32
	var aD, F, eH, eI, bF, bG, eJ, bH, bI, aV, af, eK, eL, aW, aE, aX int32
	var aY, aF, aG, aZ, aH, a0, a1, eM, eN, bJ, bK, aI, eO, aJ, bL, bM int32
	var eP, bN, bO, eQ, G, bP, eR, bQ, eS, bR, eT, bS, eU, bT, eV, bU int32
	var eW, bV, bW, bX, a2, eX, eY, eZ, bY, e0, bZ, ag, b0, b1, b2, b3 int32
	var e1, e2, b4, e3, e4, e5, e6, a3, e7, e8, e9, fa, a4, fb, fc, b5 int32
	var fd, fe, u, a5, ff, fg, H, fh, fi, fj, b6, P, b7, b8, fk, fl int32
	var fm, b9, ca, aK, fn, fo, Q, cb, fp, fq, fr, cc, cd, ce, fs, ft int32
	var I, cf, fu, cg, R, fv, fw, fx, ch, ci, cj, ck, cl, fy, fz, J int32
	var cm, fA, cn, S, fB, fC, fD, co, cp, cq, cr, a6, fE, fF, fG, t int32
	var cs, ct, aL, cu, T, fH, fI, fJ, cv, cw, U, fK, fL, fM, cx, cy int32
	var cz, cA, cB, fN, fO, K, cC, fP, cD, V, fQ, fR, fS, cE, cF, cG int32
	var cH, cI, fT, fU, L, cJ, fV, cK, W, fW, fX, fY, cL, cM, cN, cO int32
	var fZ, f0, z, f1, cP, f2, cQ, f3, f4, N, cR, cS, f5, f6, ah, X int32
	var cT, cU, cV, cW, cX, cY, f7, f8, f9, cZ, c0, v, a7, c1, c2, ga int32
	var gb, gc, ai, gd, ge, gf, gg, A, gh, aj, c3, gi, gj, gk, c4, c5 int32
	var c6, gl, gm, ak, Y, c7, c8, c9, gn, gp, gq, da, db, q, a8, dc int32
	var gr, gs, gt, dd, gu, gv, gw, al, gx, gy, gz, gA, B, gB, am, de int32
	var gC, gD, gE, df, dg, p, aM, dh, gF, gG, gH, di, gI, gJ, gK, dj int32
	var gL, gM, gN, an, gO, gP, gQ, gR, w, gS, gT, a9, dk, ao, dl, gU int32
	var gV, gW, dm, dn, j, ap, do, gX, gY, gZ, dp, g0, g1, g2, dq, g3 int32
	var g4, g5, dr, g6, g7, g8, aq, g9, ha, hb, hc, x, hd, he, ba, ds int32
	var ar, dt, hf, hg, hh, du, dv, y, dw, dx, hi, hj, hk, as, hl, hm int32
	var hn, ho, C, hp, at, dy, hq, hr, hs, dz, dA, r, bb, dB, ht, hu int32
	var hv, dC, hw, hx, hy, au, hz, hA, hB, hC, D, hD, av, dD, hE, hF int32
	var hG, dE, dF, s, bc, dG, hH, hI, hJ, dH, hK, hL, hM, aw, hN, hO int32
	var hP, hQ, E, hR, ax, dI, hS, hT, hU, dJ, dK, dL, hV, hW, ay, hX int32
	var hY, Z, dM, dN, dO, hZ, h0, h1, dP, dQ, dR, h2, h3, az, h4, h5 int32
	var aa, dS, dT, dU, h6, h7, h8, dV, dW, dX, h9, ia, aA, ib, ic, ab int32
	var dY, dZ, d0, id, ie, ig, d1, d2, aB, ih, ii, ij, ac, d3, ik, il int32
	var im, d4, d5, ad, d6, in, io, ip, d7, d8, e, f, d9, ea, k, l int32
	var eb, ec, n, g, i, h, ed, ee, ef, eg, eh, bd, be, ei, ej, iq int32
	var ir, is, bf, bg, ek, el, em, en, c, d, it, eo, iu, iv, bh, ep int32
	var aN, iw, eq, er, ix, iy, iz, iA, iB, iC, es, bi int32
	var iD, iE int64
	_, _, _, _, _, _, _, _ = eC, gh, gB, gS, hd, hp, hD, hR
	et = m.G0
	b = et - 256
	m.G0 = b
	eu = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[0])))
	if bj == 0 {
		goto ae
	}
	if bj != l0 {
		goto af
	}
	bi = 0
q:
	m.G0 = b + 256
	return bi
ae:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bk {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bk + 1
ag:
	bl = m.G1
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[0]))) = l0
	aC = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[1]))) = aC
	aO = 0
	if aC != 0 {
		goto ah
	}
	c = aO
	d = 1
a:
	it = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[0])))
	if eo == 0 {
		goto ai
	}
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[1])))
	if c^1|base.B2i32(iv == 0) != 0 {
		aN = eo
		goto aj
	}
	bh = m.G1
	Fn1148(m, bh+6283, d, bh+3837)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[0])))
	if ep == 0 {
		goto f
	}
	aN = ep
aj:
	iw = m.G1
	*(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[0]))) = 0
	eq = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eq {
		goto f
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = er
	if er != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
f:
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[0])))
	if iC != 0 {
		goto ak
	}
	es = -1
al:
	bi = es
	goto q
af:
	ev = m.G1
	ew = m.G6
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	m.Env.PyErr_SetString(m, ex, ev+118108)
	a = m.M
	bi = -1
	goto q
ah:
	bm = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bm {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bm + 1
am:
	bn = m.G1
	bo = m.Env.PyImport_AddModuleRef(m, bn+19590)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[2]))) = bo
	if bo == 0 {
		c = aO
		d = 1
		goto a
	}
	bp = m.G1
	bq = m.Env.PyImport_AddModuleRef(m, bp+63221)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[3]))) = bq
	if bq == 0 {
		c = aO
		d = 1
		goto a
	}
	br = 0
	aP = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[0])))
	ez = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[2])))
	eA = m.Env.PyObject_SetAttrString(m, ey, aP+95542, ez)
	a = m.M
	if !(br <= eA) {
		c = br
		d = 1
		goto a
	}
	eB = m.G7
	aQ = *(*int32)(unsafe.Add(a, uint32(eB)))
	if aQ&-65536 == 51314688 {
		goto an
	}
	bs = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(aQ) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(aQ)>>(uint(bs)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aR + 6288
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aR + 54148
	bt = b + 48
	eC = m.Env.PyOS_snprintf(m, bt, int32(200), aR+72410, b+bs)
	a = m.M
	bu = 1
	aS = 0
	eD = m.Env.PyErr_WarnEx(m, aS, bt, bu)
	a = m.M
	if eD < aS {
		c = aS
		d = bu
		goto a
	}
an:
	bv = 0
	eE = m.G1
	bw = m.Env.PyTuple_New(m, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[4]))) = bw
	if bw == 0 {
		c = bv
		d = 1
		goto a
	}
	bx = 0
	by = m.G1
	bz = m.Env.PyBytes_FromStringAndSize(m, by+124857, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[5]))) = bz
	if bz == 0 {
		c = bx
		d = 1
		goto a
	}
	bA = 0
	bB = m.G1
	bC = m.Env.PyUnicode_FromStringAndSize(m, bB+124857, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[6]))) = bC
	if bC == 0 {
		c = bA
		d = 1
		goto a
	}
	aT = 0
	o = m.Env.PyBytes_FromStringAndSize(m, aT, int32(1313))
	a = m.M
	if o == aT {
		c = aT
		d = 1
		goto a
	}
	ae = o + 16
	bD = 0
	bE = bD
	aU = bD
ao:
	eF = m.G1
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(eF+179840+aU))))
	O = bE
	aD = eG | 65280
	F = aU + 1
ap:
	if aD&1 == 0 {
		goto aq
	}
	eH = m.G1
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(eH+179840+F))))
	*(*uint8)(unsafe.Add(a, uint32(ae+O))) = uint8(eI)
	bF = 1
	aF = O + bF
	aG = F + bF
ar:
	if 1313 <= uint32(aF) {
		goto as
	}
	if aD&512 == 0 {
		bE = aF
		aU = aG
		goto ao
	}
	O = aF
	aD = int32(uint32(aD) >> 1)
	F = aG
	goto ap
as:
	if aG != 992 {
		goto at
	}
	aZ = 0
	aH = aZ
	a0 = aZ
	a1 = aZ
au:
	eM = m.G1
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(eM+179536+aH))))
	bJ = eN & 63
	bK = 0
	aI = m.Env.PyUnicode_DecodeUTF8(m, ae+a0, bJ, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI
	if aI == bK {
		aJ = aI
		goto r
	}
	if uint32(a1) < 8 {
		aJ = aI
		goto r
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aJ = eO
r:
	if aJ != 0 {
		goto av
	}
	bL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bL {
		goto i
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bM
	if bM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	c = 0
	d = 1
	goto a
aq:
	bG = F + 2
	eJ = m.G1
	bH = eJ + 179840 + F
	bI = int32(*(*int8)(unsafe.Add(a, uint32(bH))))
	aV = bI & 255
	af = int32(*(*uint8)(unsafe.Add(a, uint32(bH+1))))
	if bI <= -1 {
		goto aw
	}
	aW = bG
	aE = af
	aX = aV
s:
	aY = aE + 3
	if aY == 0 {
		goto ax
	}
	base.MemoryCopy(m, ae+O, ae+(O-(aX+aE))+-3, aY)
ax:
	aF = aY + O
	aG = aW
	goto ar
aw:
	if !(base.I32_extend8_s(af) < 0) {
		aW = bG
		aE = af & 31
		aX = af<<2&384 + aV
		goto s
	}
	eK = m.G1
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(eK+179840+F+2))))
	aW = F + 3
	aE = eL
	aX = af<<7&16256 + aV
	goto s
t:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	c = em
	d = en
	goto a
at:
	iq = m.G1
	ir = m.G6
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	m.Env.PyErr_SetString(m, is, iq+71391)
	a = m.M
	bf = 0
	bg = 1
	ek = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ek {
		c = bf
		d = bg
		goto a
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = el
	if el != 0 {
		c = bf
		d = bg
		goto a
	}
	em = bf
	en = bg
	goto t
ay:
	eQ = m.G1
	G = ae + bN
	bP = m.Env.PyBytes_FromStringAndSize(m, G, int32(34))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[7]))) = bP
	if bP == 0 {
		goto g
	}
	eR = m.G1
	bQ = m.Env.PyBytes_FromStringAndSize(m, G+34, int32(41))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[8]))) = bQ
	if bQ == 0 {
		goto g
	}
	eS = m.G1
	bR = m.Env.PyBytes_FromStringAndSize(m, G+75, int32(59))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[9]))) = bR
	if bR == 0 {
		goto g
	}
	eT = m.G1
	bS = m.Env.PyBytes_FromStringAndSize(m, G+134, int32(21))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[10]))) = bS
	if bS == 0 {
		goto g
	}
	eU = m.G1
	bT = m.Env.PyBytes_FromStringAndSize(m, G+155, int32(17))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[11]))) = bT
	if bT == 0 {
		goto g
	}
	eV = m.G1
	bU = m.Env.PyBytes_FromStringAndSize(m, G+172, int32(28))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[12]))) = bU
	if bU == 0 {
		goto g
	}
	eW = m.G1
	bV = m.Env.PyBytes_FromStringAndSize(m, G+200, int32(108))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[13]))) = bV
	if bV == 0 {
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bW {
		goto u
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bX
	if bX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	a2 = 120
az:
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX+955764+a2)))
	eZ = m.Env.PyObject_Hash(m, eY)
	a = m.M
	if eZ == -1 {
		goto i
	}
	bY = a2 + 4
	if bY != 452 {
		a2 = bY
		goto az
	}
	e0 = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = e0
	bZ = 1
	ag = m.Env.PyTuple_Pack(m, bZ, b)
	a = m.M
	if ag == 0 {
		goto aA
	}
	b0 = m.G1
	b1 = Fn1138(m, 0, b0+781568, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[14]))) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b2 {
		b4 = b1
		goto aB
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = b3
	if b3 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aC:
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[14])))
	b4 = e2
aB:
	if b4 != 0 {
		goto aD
	}
aA:
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 != 0 {
		n = bZ
		goto d
	}
aD:
	e4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e4 != 0 {
		goto h
	}
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[15])))
	if e6 == 0 {
		goto aE
	}
	a3 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[0])))
	e8 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[16])))
	e9 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[17])))
	fa = m.Env.PyObject_SetAttr(m, e7, e8, e9)
	a = m.M
	if fa < 0 {
		goto h
	}
aE:
	a4 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if a4 == 0 {
		goto h
	}
	fb = m.G1
	fc = m.Env.PyDict_GetItemString(m, a4, fb+6288)
	a = m.M
	if fc != 0 {
		goto aF
	}
	b5 = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[0])))
	fe = m.Env.PyDict_SetItemString(m, a4, b5+6288, fd)
	a = m.M
	if fe < 0 {
		goto h
	}
aF:
	u = m.G1
	a5 = m.G16
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[18]))) = a5
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[19]))) = a5
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[20]))) = a5
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[21]))) = u + 956184
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[22]))) = u + 956140
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[23]))) = u + 956068
	ff = Fn1139(m)
	a = m.M
	if ff < 0 {
		goto h
	}
	fg = Fn1140(m)
	a = m.M
	if fg < 0 {
		goto h
	}
	H = 1
	fh = Fn1141(m)
	a = m.M
	if 0 <= fh {
		goto aG
	}
	c = H
	d = 1
	goto a
av:
	eP = m.G1
	*(*int32)(unsafe.Add(a, uint32(eP+955764+aH+120))) = aJ
	bN = a0 + bJ
	bO = a1 + 1
	if bO != 76 {
		aH = aH + 4
		a0 = bN
		a1 = bO
		goto au
	}
	goto ay
g:
	bd = 0
	be = 1
	ei = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ei {
		c = bd
		d = be
		goto a
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ej
	if ej == 0 {
		em = bd
		en = be
		goto t
	}
	c = bd
	d = be
	goto a
h:
	eh = 1
	c = eh
	d = eh
	goto a
c:
	ed = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ed {
		goto v
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ee
	if ee != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	if h == 0 {
		c = H
		d = g
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ef {
		c = H
		d = g
		goto a
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eg
	if eg != 0 {
		c = H
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = H
	d = g
	goto a
w:
	c = 1
	d = 16
	goto a
d:
	c = 1
	d = n
	goto a
aG:
	fi = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[24])))
	b6 = 0
	P = Fn1142(m, fj, b6, b6)
	a = m.M
	if P == 0 {
		c = H
		d = 6
		goto a
	}
	b7 = 0
	b8 = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[1])))
	fl = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[24])))
	fm = m.Env.PyDict_SetItem(m, fk, fl, P)
	a = m.M
	if !(b7 <= fm) {
		g = 6
		i = P
		h = b7
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b9 {
		goto x
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ca
	if ca != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
x:
	aK = 0
	fn = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[25])))
	Q = Fn1142(m, fo, aK, aK)
	a = m.M
	if Q == 0 {
		c = H
		d = 7
		goto a
	}
	cb = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[1])))
	fq = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[25])))
	fr = m.Env.PyDict_SetItem(m, fp, fq, Q)
	a = m.M
	if !(0 <= fr) {
		g = 7
		i = Q
		h = aK
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cc {
		goto y
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cd
	if cd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
y:
	ce = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[27])))
	I = Fn1142(m, ft, b+48, 1)
	a = m.M
	if I == 0 {
		c = 1
		d = 8
		goto a
	}
	cf = 8
	fu = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[26])))
	R = Fn1143(m, I, cg)
	a = m.M
	if R == 0 {
		g = cf
		i = I
		h = aK
		goto c
	}
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[1])))
	fx = m.Env.PyDict_SetItem(m, fw, cg, R)
	a = m.M
	if !(0 <= fx) {
		g = cf
		i = I
		h = R
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ch {
		goto z
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ci
	if ci != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
z:
	cj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cj {
		goto A
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ck
	if ck != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
A:
	cl = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[29])))
	J = Fn1142(m, fz, b+48, 1)
	a = m.M
	if J == 0 {
		c = 1
		d = 9
		goto a
	}
	cm = 9
	fA = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[28])))
	S = Fn1143(m, J, cn)
	a = m.M
	if S == 0 {
		g = cm
		i = J
		h = 0
		goto c
	}
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[1])))
	fD = m.Env.PyDict_SetItem(m, fC, cn, S)
	a = m.M
	if fD < 0 {
		g = cm
		i = J
		h = S
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < co {
		goto B
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cp
	if cp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
B:
	cq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cq {
		goto C
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cr
	if cr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
C:
	a6 = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[32])))
	t = Fn1142(m, fG, b+48, 2)
	a = m.M
	if t == 0 {
		c = 1
		d = 12
		goto a
	}
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[31])))
	aL = 12
	cu = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[30])))
	T = Fn1143(m, t, cu)
	a = m.M
	if T == 0 {
		g = aL
		i = t
		h = 0
		goto c
	}
	fH = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[1])))
	fJ = m.Env.PyDict_SetItem(m, fI, cu, T)
	a = m.M
	if fJ < 0 {
		g = aL
		i = t
		h = T
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cv {
		goto D
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cw
	if cw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
D:
	U = Fn1143(m, t, ct)
	a = m.M
	if U == 0 {
		g = aL
		i = t
		h = 0
		goto c
	}
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[1])))
	fM = m.Env.PyDict_SetItem(m, fL, ct, U)
	a = m.M
	if fM < 0 {
		g = aL
		i = t
		h = U
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cx {
		goto E
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cy
	if cy != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
E:
	cz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cz {
		goto F
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cA
	if cA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	cB = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[34])))
	K = Fn1142(m, fO, b+48, 1)
	a = m.M
	if K == 0 {
		c = 1
		d = 13
		goto a
	}
	cC = 13
	fP = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[33])))
	V = Fn1143(m, K, cD)
	a = m.M
	if V == 0 {
		g = cC
		i = K
		h = 0
		goto c
	}
	fQ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[1])))
	fS = m.Env.PyDict_SetItem(m, fR, cD, V)
	a = m.M
	if fS < 0 {
		g = cC
		i = K
		h = V
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cE {
		goto G
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cF
	if cF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
G:
	cG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cG {
		goto H
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cH
	if cH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	cI = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[36])))
	L = Fn1142(m, fU, b+48, 1)
	a = m.M
	if L == 0 {
		c = 1
		d = 14
		goto a
	}
	cJ = 14
	fV = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[35])))
	W = Fn1143(m, L, cK)
	a = m.M
	if W == 0 {
		g = cJ
		i = L
		h = 0
		goto c
	}
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[1])))
	fY = m.Env.PyDict_SetItem(m, fX, cK, W)
	a = m.M
	if fY < 0 {
		g = cJ
		i = L
		h = W
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cL {
		goto I
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cM
	if cM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
I:
	cN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cN {
		goto J
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cO
	if cO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
J:
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[24])))
	z = Fn1144(m, f0)
	a = m.M
	if z == 0 {
		goto w
	}
	f1 = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[37])))
	f2 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(f2)+72))
	if cQ == 0 {
		goto aH
	}
	f3 = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, z, cP)
	a = m.M
	N = f3
aI:
	if N != 0 {
		goto aJ
	}
	k = 16
	l = z
e:
	eb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eb {
		n = k
		goto d
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ec
	if ec != 0 {
		n = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	c = 1
	d = k
	goto a
aH:
	f4 = m.Env.PyObject_GetAttr(m, z, cP)
	a = m.M
	N = f4
	goto aI
aJ:
	cR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cR {
		goto K
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cS
	if cS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[16])))
	ah = Fn1144(m, f6)
	a = m.M
	if ah != 0 {
		goto aK
	}
	e = 16
	f = N
b:
	d9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d9 {
		n = e
		goto d
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ea
	if ea != 0 {
		n = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = e
	goto d
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	X = Fn1145(m, N, b+52, -2147483647)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cT {
		goto L
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cU
	if cU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
L:
	cV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cV {
		goto M
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cW
	if cW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
M:
	if X == 0 {
		goto w
	}
	cX = 0
	cY = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[1])))
	f8 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[38])))
	f9 = m.Env.PyDict_SetItem(m, f7, f8, X)
	a = m.M
	if !(cX <= f9) {
		g = 16
		i = X
		h = cX
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cZ {
		goto N
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c0
	if c0 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
N:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		c = 1
		d = 19
		goto a
	}
	a7 = 0
	c1 = 19
	c2 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[39])))
	gb = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[31])))
	gc = m.Env.PyDict_SetItem(m, v, ga, gb)
	a = m.M
	if gc < a7 {
		g = c1
		i = v
		h = a7
		goto c
	}
	ai = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[40])))
	ge = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[41])))
	gf = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[1])))
	gg = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[42])))
	A = Fn1146(m, ai+781456, gd, ge, gf, gg)
	a = m.M
	if A == 0 {
		g = c1
		i = v
		h = a7
		goto c
	}
	gh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+76)) = v
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aj {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aj + 1
	if aj == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aj
	if aj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	c3 = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[1])))
	gj = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[40])))
	gk = m.Env.PyDict_SetItem(m, gi, gj, A)
	a = m.M
	if !(0 <= gk) {
		e = 19
		f = A
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c4 {
		goto O
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c5
	if c5 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	c6 = 44
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[40])))
	ak = Fn1144(m, gm)
	a = m.M
	if ak == 0 {
		n = c6
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	Y = Fn1145(m, ak, b+52, -2147483648)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c7 {
		goto P
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c8
	if c8 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
P:
	if Y == 0 {
		n = c6
		goto d
	}
	c9 = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[1])))
	gp = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[43])))
	gq = m.Env.PyDict_SetItem(m, gn, gp, Y)
	a = m.M
	if !(0 <= gq) {
		e = 44
		f = Y
		goto b
	}
	da = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < da {
		goto Q
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = db
	if db != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
Q:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		c = 1
		d = 47
		goto a
	}
	a8 = 47
	dc = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[44])))
	gs = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[45])))
	gt = m.Env.PyDict_SetItem(m, q, gr, gs)
	a = m.M
	if gt < 0 {
		e = a8
		f = q
		goto b
	}
	dd = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[39])))
	gv = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[45])))
	gw = m.Env.PyDict_SetItem(m, q, gu, gv)
	a = m.M
	if gw < 0 {
		e = a8
		f = q
		goto b
	}
	al = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[46])))
	gy = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[41])))
	gz = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[1])))
	gA = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[47])))
	B = Fn1146(m, al+781472, gx, gy, gz, gA)
	a = m.M
	if B == 0 {
		e = a8
		f = q
		goto b
	}
	gB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+76)) = q
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = am + 1
	if am == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	de = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[1])))
	gD = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[46])))
	gE = m.Env.PyDict_SetItem(m, gC, gD, B)
	a = m.M
	if !(0 <= gE) {
		k = 47
		l = B
		goto e
	}
	df = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < df {
		goto R
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dg
	if dg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
R:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		c = 1
		d = 59
		goto a
	}
	aM = 59
	dh = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[48])))
	gG = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[45])))
	gH = m.Env.PyDict_SetItem(m, p, gF, gG)
	a = m.M
	if gH < 0 {
		k = aM
		l = p
		goto e
	}
	di = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[49])))
	gJ = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[50])))
	gK = m.Env.PyDict_SetItem(m, p, gI, gJ)
	a = m.M
	if gK < 0 {
		k = aM
		l = p
		goto e
	}
	dj = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[39])))
	gM = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[51])))
	gN = m.Env.PyDict_SetItem(m, p, gL, gM)
	a = m.M
	if gN < 0 {
		k = aM
		l = p
		goto e
	}
	an = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[52])))
	gP = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[41])))
	gQ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[1])))
	gR = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[53])))
	w = Fn1146(m, an+781488, gO, gP, gQ, gR)
	a = m.M
	if w == 0 {
		k = aM
		l = p
		goto e
	}
	gS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	gT = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(w)+64)) = a9
	dk = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dk {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = dk + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(w)+76)) = p
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ao + 1
	if ao == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	dl = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[1])))
	gV = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[52])))
	gW = m.Env.PyDict_SetItem(m, gU, gV, w)
	a = m.M
	if !(0 <= gW) {
		e = 59
		f = w
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dm {
		goto S
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dn
	if dn != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		c = 1
		d = 74
		goto a
	}
	ap = 74
	do = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[48])))
	gY = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[45])))
	gZ = m.Env.PyDict_SetItem(m, j, gX, gY)
	a = m.M
	if gZ < 0 {
		e = ap
		f = j
		goto b
	}
	dp = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[55])))
	g1 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[51])))
	g2 = m.Env.PyDict_SetItem(m, j, g0, g1)
	a = m.M
	if g2 < 0 {
		e = ap
		f = j
		goto b
	}
	dq = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[49])))
	g4 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[50])))
	g5 = m.Env.PyDict_SetItem(m, j, g3, g4)
	a = m.M
	if g5 < 0 {
		e = ap
		f = j
		goto b
	}
	dr = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[39])))
	g7 = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[30])))
	g8 = m.Env.PyDict_SetItem(m, j, g6, g7)
	a = m.M
	if g8 < 0 {
		e = ap
		f = j
		goto b
	}
	aq = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[56])))
	ha = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[41])))
	hb = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[1])))
	hc = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[57])))
	x = Fn1146(m, aq+781504, g9, ha, hb, hc)
	a = m.M
	if x == 0 {
		e = ap
		f = j
		goto b
	}
	hd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	he = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(x)+64)) = ba
	ds = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ds {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ds + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(x)+76)) = j
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ar + 1
	if ar == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	dt = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[1])))
	hg = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[56])))
	hh = m.Env.PyDict_SetItem(m, hf, hg, x)
	a = m.M
	if !(0 <= hh) {
		k = 74
		l = x
		goto e
	}
	du = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < du {
		goto T
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dv
	if dv != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
T:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		c = 1
		d = 95
		goto a
	}
	dw = 95
	dx = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[39])))
	hj = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[30])))
	hk = m.Env.PyDict_SetItem(m, y, hi, hj)
	a = m.M
	if hk < 0 {
		k = dw
		l = y
		goto e
	}
	as = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[58])))
	hm = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[41])))
	hn = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[1])))
	ho = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[59])))
	C = Fn1146(m, as+781520, hl, hm, hn, ho)
	a = m.M
	if C == 0 {
		k = dw
		l = y
		goto e
	}
	hp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+76)) = y
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < at {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = at + 1
	if at == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = at
	if at != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	dy = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[1])))
	hr = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[58])))
	hs = m.Env.PyDict_SetItem(m, hq, hr, C)
	a = m.M
	if !(0 <= hs) {
		e = 95
		f = C
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dz {
		goto U
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dA
	if dA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
U:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		c = 1
		d = 106
		goto a
	}
	bb = 106
	dB = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[49])))
	hu = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[30])))
	hv = m.Env.PyDict_SetItem(m, r, ht, hu)
	a = m.M
	if hv < 0 {
		e = bb
		f = r
		goto b
	}
	dC = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[39])))
	hx = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[60])))
	hy = m.Env.PyDict_SetItem(m, r, hw, hx)
	a = m.M
	if hy < 0 {
		e = bb
		f = r
		goto b
	}
	au = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[61])))
	hA = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[41])))
	hB = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[1])))
	hC = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[62])))
	D = Fn1146(m, au+781536, hz, hA, hB, hC)
	a = m.M
	if D == 0 {
		e = bb
		f = r
		goto b
	}
	hD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+76)) = r
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = av + 1
	if av == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	dD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[1])))
	hF = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[61])))
	hG = m.Env.PyDict_SetItem(m, hE, hF, D)
	a = m.M
	if !(0 <= hG) {
		k = 106
		l = D
		goto e
	}
	dE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dE {
		goto V
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dF
	if dF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
V:
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		c = 1
		d = 119
		goto a
	}
	bc = 119
	dG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[63])))
	hI = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[60])))
	hJ = m.Env.PyDict_SetItem(m, s, hH, hI)
	a = m.M
	if hJ < 0 {
		k = bc
		l = s
		goto e
	}
	dH = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[39])))
	hL = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[64])))
	hM = m.Env.PyDict_SetItem(m, s, hK, hL)
	a = m.M
	if hM < 0 {
		k = bc
		l = s
		goto e
	}
	aw = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[65])))
	hO = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[41])))
	hP = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[1])))
	hQ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[66])))
	E = Fn1146(m, aw+781552, hN, hO, hP, hQ)
	a = m.M
	if E == 0 {
		k = bc
		l = s
		goto e
	}
	hR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+76)) = s
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ax + 1
	if ax == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	dI = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[1])))
	hT = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[65])))
	hU = m.Env.PyDict_SetItem(m, hS, hT, E)
	a = m.M
	if !(0 <= hU) {
		e = 119
		f = E
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dJ {
		goto W
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dK
	if dK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	dL = 135
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[46])))
	ay = Fn1144(m, hW)
	a = m.M
	if ay == 0 {
		n = dL
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hY
	Z = Fn1145(m, ay, b+52, -2147483647)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dM {
		goto X
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dN
	if dN != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
X:
	if Z == 0 {
		n = dL
		goto d
	}
	dO = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[1])))
	h0 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[68])))
	h1 = m.Env.PyDict_SetItem(m, hZ, h0, Z)
	a = m.M
	if !(0 <= h1) {
		e = 135
		f = Z
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dP {
		goto Y
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dQ
	if dQ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Y:
	dR = 136
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[46])))
	az = Fn1144(m, h3)
	a = m.M
	if az == 0 {
		n = dR
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h5
	aa = Fn1145(m, az, b+52, -2147483647)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dS {
		goto Z
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dT
	if dT != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
Z:
	if aa == 0 {
		n = dR
		goto d
	}
	dU = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[1])))
	h7 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[70])))
	h8 = m.Env.PyDict_SetItem(m, h6, h7, aa)
	a = m.M
	if !(0 <= h8) {
		e = 136
		f = aa
		goto b
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dV {
		goto aa
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dW
	if dW != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aa:
	dX = 137
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[46])))
	aA = Fn1144(m, ia)
	a = m.M
	if aA == 0 {
		n = dX
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ic
	ab = Fn1145(m, aA, b+52, -2147483647)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dY {
		goto ab
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dZ
	if dZ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ab:
	if ab == 0 {
		n = dX
		goto d
	}
	d0 = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[1])))
	ie = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[72])))
	ig = m.Env.PyDict_SetItem(m, id, ie, ab)
	a = m.M
	if !(0 <= ig) {
		e = 137
		f = ab
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d1 {
		goto ac
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = d2
	if d2 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ac:
	aB = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ii
	iD = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iE
	ij = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ij
	ac = Fn1147(m, b+48, 7)
	a = m.M
	if ac == 0 {
		c = 1
		d = 139
		goto a
	}
	d3 = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[1])))
	il = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[73])))
	im = m.Env.PyDict_SetItem(m, ik, il, ac)
	a = m.M
	if !(0 <= im) {
		e = 139
		f = ac
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < d4 {
		goto ad
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = d5
	if d5 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ad:
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		goto h
	}
	d6 = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[1])))
	io = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[74])))
	ip = m.Env.PyDict_SetItem(m, in, io, ad)
	a = m.M
	if !(0 <= ip) {
		e = 1
		f = ad
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d7 {
		goto f
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d8
	if d8 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto f
ai:
	ix = m.Env.PyErr_Occurred(m)
	a = m.M
	if ix != 0 {
		goto f
	}
	iy = m.G1
	iz = m.G3
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	m.Env.PyErr_SetString(m, iA, iy+6283)
	a = m.M
	goto f
ak:
	es = 0
	goto al
}
func Fn2694(m *base.Module, l0 int32) int32 {
	a := m.M
	var fA, d, fB, bR, fC, fD, fE, bS, bT, aR, aS, bU, bV, bW, bX, bY int32
	var bZ, be, fF, fG, fH, fI, bf, b0, bg, b1, fJ, b2, bh, fK, bi, fL int32
	var b3, bj, b4, b5, bk, b6, b7, bl, s, aq, b8, b9, bm, fM, fN, Z int32
	var aT, O, fO, fP, ca, cb, fQ, cc, cd, bn, ar, fR, fS, bo, aU, bp int32
	var bq, aV, aW, br, aX, bs, bt, fT, fU, ce, cf, aY, fV, aZ, cg, ch int32
	var fW, ci, cj, fX, aa, ck, fY, cl, cm, fZ, cn, f0, co, f1, cp, f2 int32
	var cq, cr, cs, bu, a0, f3, f4, f5, ct, a1, f6, cu, f7, cv, f8, cw int32
	var f9, ga, cx, as, cy, cz, cA, cB, gb, gc, cC, gd, ge, bv, gf, cD int32
	var gg, gh, gi, bw, gj, gk, gl, gm, bx, gn, gp, cE, gq, gr, gs, gt int32
	var gu, gv, gw, gx, A, gy, gz, gA, cF, ab, cG, cH, gB, gC, gD, cI int32
	var cJ, by, gE, gF, ac, cK, gG, gH, gI, cL, cM, bz, gJ, gK, ad, cN int32
	var gL, gM, gN, cO, cP, bA, gO, gP, ae, cQ, gQ, gR, gS, cR, cS, bB int32
	var gT, gU, af, cT, gV, gW, gX, cU, cV, a2, gY, gZ, ag, cW, g0, g1 int32
	var g2, cX, cY, cZ, g3, g4, P, c0, g5, c1, ah, c2, g6, g7, g8, c3 int32
	var c4, c5, c6, c7, g9, ha, Q, c8, hb, c9, ai, da, hc, hd, he, db int32
	var dc, dd, de, df, hf, D, dg, dh, a3, di, aj, dj, hg, hh, hi, dk int32
	var dl, ak, dm, hj, hk, hl, dn, do, dp, dq, dr, hm, hn, R, ds, ho int32
	var dt, al, du, hp, hq, hr, dv, dw, dx, dy, hs, ht, H, hu, dz, hv int32
	var dA, hw, hx, S, dB, dC, hy, hz, at, dD, am, dE, dF, dG, dH, bC int32
	var dI, hA, hB, hC, dJ, dK, hD, hE, I, hF, dL, hG, dM, hH, hI, T int32
	var dN, dO, bD, hJ, hK, hL, dP, dQ, dR, dS, hM, hN, U, hO, dT, an int32
	var dU, hP, hQ, hR, dV, dW, dX, dY, dZ, B, d0, bE, d1, hS, hT, hU int32
	var d2, d3, hV, hW, hX, d4, au, hY, hZ, h0, h1, J, h2, av, d5, d6 int32
	var h3, h4, h5, d7, d8, C, d9, bF, ea, h6, h7, h8, eb, ec, h9, ia int32
	var ib, bG, aw, ic, id, ie, ig, K, ih, ax, ed, ee, ii, ij, ik, ef int32
	var eg, l, eh, ay, ei, il, im, in, ej, ek, io, ip, iq, el, em, ir int32
	var is, it, en, eo, iu, iv, iw, ep, az, ix, iy, iz, iA, L, iB, aA int32
	var a4, eq, iC, iD, iE, er, es, iF, iG, ao, et, g, eu, ev, ew, e int32
	var ex, ey, ez, h, eA, aB, bH, eB, iH, iI, f, eC, eD, iJ, iK, eE int32
	var eF, bI, u, eG, E, eH, eI, iL, iM, iN, eJ, iO, iP, iQ, aC, iR int32
	var iS, iT, iU, G, iV, iW, aD, V, eK, eL, iX, iY, iZ, eM, i0, i1 int32
	var eN, eO, eP, eQ, i2, i3, N, eR, i4, eS, eT, eU, eV, i5, i6, i7 int32
	var eW, eX, eY, eZ, e0, e1, e2, e3, ap, e4, e5, i8, i9, ja, e6, e7 int32
	var e8, e9, fa, fb, aE, aF, aG, aH, bJ, a5, a6, i, j, k, bK, a7 int32
	var a8, a9, ba, bb, bc, v, t, r, w, x, y, z, fc, fd, fe, ff int32
	var aI, aJ, aK, aL, aM, fg, fh, aN, aO, aP, aQ, n, o, p, q, fi int32
	var fj, W, X, Y, fk, fl, fm, fn, fo, bL, bM, fp, fq, jb, jc, jd int32
	var bN, bO, fr, fs, ft, fu, F, b, c, je, fv, jf, jg, bP, fw, bd int32
	var jh, fx, fy, ji, jj, jk, jl, jm, jn, fz, bQ int32
	var jo int64
	_, _, _, _, _, _, _ = fJ, h2, ih, iB, iV, iW, i4
	fA = m.G0
	d = fA - 256
	m.G0 = d
	fB = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[75])))
	if bR == 0 {
		goto ao
	}
	if bR != l0 {
		goto ap
	}
	bQ = 0
u:
	m.G0 = d + 256
	return bQ
ao:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bS {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bS + 1
aq:
	bT = m.G1
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[75]))) = l0
	aR = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[76]))) = aR
	aS = 0
	if aR == aS {
		F = aS
		goto e
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bU {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bU + 1
ar:
	bV = m.G1
	bW = m.Env.PyImport_AddModuleRef(m, bV+19590)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[77]))) = bW
	if bW == 0 {
		F = aS
		goto e
	}
	bX = m.G1
	bY = m.Env.PyImport_AddModuleRef(m, bX+63221)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[78]))) = bY
	if bY == 0 {
		F = aS
		goto e
	}
	bZ = 0
	be = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[75])))
	fG = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[77])))
	fH = m.Env.PyObject_SetAttrString(m, fF, be+95542, fG)
	a = m.M
	if fH < bZ {
		F = bZ
		goto e
	}
	fI = m.G7
	bf = *(*int32)(unsafe.Add(a, uint32(fI)))
	if bf&-65536 == 51314688 {
		goto as
	}
	b0 = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(bf) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(bf)>>(uint(b0)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	bg = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bg + 13354
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bg + 54148
	b1 = d + 48
	fJ = m.Env.PyOS_snprintf(m, b1, int32(200), bg+72410, d+b0)
	a = m.M
	b2 = 1
	bh = 0
	fK = m.Env.PyErr_WarnEx(m, bh, b1, b2)
	a = m.M
	if fK < bh {
		b = b2
		c = bh
		goto a
	}
as:
	bi = 0
	fL = m.G1
	b3 = m.Env.PyTuple_New(m, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[79]))) = b3
	if b3 == bi {
		F = bi
		goto e
	}
	bj = 0
	b4 = m.G1
	b5 = m.Env.PyBytes_FromStringAndSize(m, b4+124857, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[80]))) = b5
	if b5 == bj {
		F = bj
		goto e
	}
	bk = 0
	b6 = m.G1
	b7 = m.Env.PyUnicode_FromStringAndSize(m, b6+124857, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[81]))) = b7
	if b7 == bk {
		F = bk
		goto e
	}
	bl = 0
	s = m.Env.PyBytes_FromStringAndSize(m, bl, int32(3210))
	a = m.M
	if s == bl {
		b = 1
		c = bl
		goto a
	}
	aq = s + 16
	b8 = 0
	b9 = b8
	bm = b8
at:
	fM = m.G1
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(fM+263520+bm))))
	Z = b9
	aT = fN | 65280
	O = bm + 1
au:
	if aT&1 == 0 {
		goto av
	}
	fO = m.G1
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(fO+263520+O))))
	*(*uint8)(unsafe.Add(a, uint32(aq+Z))) = uint8(fP)
	ca = 1
	aV = Z + ca
	aW = O + ca
aw:
	if 3210 <= uint32(aV) {
		goto ax
	}
	if aT&512 == 0 {
		b9 = aV
		bm = aW
		goto at
	}
	Z = aV
	aT = int32(uint32(aT) >> 1)
	O = aW
	goto au
ap:
	fC = m.G1
	fD = m.G6
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	m.Env.PyErr_SetString(m, fE, fC+118271)
	a = m.M
	bQ = -1
	goto u
g:
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[75])))
	if jn != 0 {
		goto ay
	}
	fz = -1
az:
	bQ = fz
	goto u
a:
	je = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[75])))
	if fv == 0 {
		goto aA
	}
	jf = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[76])))
	if c^1|base.B2i32(jg == 0) != 0 {
		bd = fv
		goto aB
	}
	bP = m.G1
	Fn2715(m, bP+13349, b, bP+1481)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[75])))
	if fw == 0 {
		goto g
	}
	bd = fw
aB:
	jh = m.G1
	*(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[75]))) = 0
	fx = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fx {
		goto g
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fy
	if fy != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	goto g
e:
	b = 1
	c = F
	goto a
ax:
	if aW != 2367 {
		goto aC
	}
	br = 0
	aX = br
	bs = br
	bt = br
aD:
	fT = m.G1
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(fT+262992+aX))))
	ce = fU & 2047
	cf = 0
	aY = m.Env.PyUnicode_DecodeUTF8(m, aq+bs, ce, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aY
	if aY == cf {
		aZ = aY
		goto v
	}
	if uint32(bt) < 21 {
		aZ = aY
		goto v
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aZ = fV
v:
	if aZ != 0 {
		goto aE
	}
	cg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cg {
		goto w
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ch
	if ch != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	F = 0
	goto e
av:
	cb = O + 2
	fQ = m.G1
	cc = fQ + 263520 + O
	cd = int32(*(*int8)(unsafe.Add(a, uint32(cc))))
	bn = cd & 255
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(cc+1))))
	if cd <= -1 {
		goto aF
	}
	bo = cb
	aU = ar
	bp = bn
x:
	bq = aU + 3
	if bq == 0 {
		goto aG
	}
	base.MemoryCopy(m, aq+Z, aq+(Z-(bp+aU))+-3, bq)
aG:
	aV = bq + Z
	aW = bo
	goto aw
aF:
	if !(base.I32_extend8_s(ar) < 0) {
		bo = cb
		aU = ar & 31
		bp = ar<<2&384 + bn
		goto x
	}
	fR = m.G1
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(fR+263520+O+2))))
	bo = O + 3
	aU = fS
	bp = ar<<7&16256 + bn
	goto x
y:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	b = ft
	c = fu
	goto a
aC:
	jb = m.G1
	jc = m.G6
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	m.Env.PyErr_SetString(m, jd, jb+71391)
	a = m.M
	bN = 0
	bO = 1
	fr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fr {
		b = bO
		c = bN
		goto a
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fs
	if fs != 0 {
		b = bO
		c = bN
		goto a
	}
	ft = bO
	fu = bN
	goto y
aH:
	fX = m.G1
	aa = aq + ci
	ck = m.Env.PyBytes_FromStringAndSize(m, aa, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[82]))) = ck
	if ck == 0 {
		goto h
	}
	fY = m.G1
	cl = 2
	cm = m.Env.PyBytes_FromStringAndSize(m, aa+cl, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[83]))) = cm
	if cm == 0 {
		goto h
	}
	fZ = m.G1
	cn = m.Env.PyBytes_FromStringAndSize(m, aa+4, int32(52))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[84]))) = cn
	if cn == 0 {
		goto h
	}
	f0 = m.G1
	co = m.Env.PyBytes_FromStringAndSize(m, aa+56, int32(63))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[85]))) = co
	if co == 0 {
		goto h
	}
	f1 = m.G1
	cp = m.Env.PyBytes_FromStringAndSize(m, aa+119, int32(413))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[86]))) = cp
	if cp == 0 {
		goto h
	}
	f2 = m.G1
	cq = m.Env.PyBytes_FromStringAndSize(m, aa+532, int32(114))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[87]))) = cq
	if cq == 0 {
		goto h
	}
	cr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cr {
		goto z
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cs
	if cs != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	bu = 152
aI:
	a0 = 0
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3+968356+bu)))
	f5 = m.Env.PyObject_Hash(m, f4)
	a = m.M
	if f5 == -1 {
		F = a0
		goto e
	}
	ct = bu + 4
	if ct != 692 {
		bu = ct
		goto aI
	}
	a1 = 1
	f6 = m.G1
	cu = m.Env.PyLong_FromLong(m, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[88]))) = cu
	if cu == 0 {
		b = a1
		c = a0
		goto a
	}
	f7 = m.G1
	cv = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[89]))) = cv
	if cv == 0 {
		b = a1
		c = a0
		goto a
	}
	f8 = m.G1
	cw = m.Env.PyLong_FromLong(m, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[90]))) = cw
	if cw == 0 {
		b = a1
		c = a0
		goto a
	}
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 != 0 {
		goto c
	}
	ga = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = ga
	cx = 1
	as = m.Env.PyTuple_Pack(m, cx, d)
	a = m.M
	if as == 0 {
		goto aJ
	}
	cy = m.G1
	cz = Fn2695(m, 0, cy+804832, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[91]))) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cA {
		cC = cz
		goto aK
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cB
	if cB != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aL:
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[91])))
	cC = gc
aK:
	if cC != 0 {
		goto A
	}
aJ:
	gd = m.Env.PyErr_Occurred(m)
	a = m.M
	if gd == 0 {
		goto A
	}
	b = cx
	c = 1
	goto a
aE:
	fW = m.G1
	*(*int32)(unsafe.Add(a, uint32(fW+968356+aX+152))) = aZ
	ci = bs + ce
	cj = bt + 1
	if cj != 129 {
		aX = aX + 4
		bs = ci
		bt = cj
		goto aD
	}
	goto aH
h:
	bL = 0
	bM = 1
	fp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fp {
		b = bM
		c = bL
		goto a
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fq
	if fq == 0 {
		ft = bM
		fu = bL
		goto y
	}
	b = bM
	c = bL
	goto a
c:
	fo = 1
	b = fo
	c = fo
	goto a
A:
	ge = m.Env.PyErr_Occurred(m)
	a = m.M
	if ge != 0 {
		goto c
	}
	bv = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[91])))
	cD = Fn2695(m, gf, bv+804920, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[92]))) = cD
	if cD != 0 {
		goto aM
	}
	gg = m.Env.PyErr_Occurred(m)
	a = m.M
	if gg != 0 {
		goto c
	}
aM:
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[93])))
	if gi == 0 {
		goto aN
	}
	bw = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[75])))
	gk = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[94])))
	gl = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[95])))
	gm = m.Env.PyObject_SetAttr(m, gj, gk, gl)
	a = m.M
	if gm < 0 {
		goto c
	}
aN:
	bx = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bx == 0 {
		goto c
	}
	gn = m.G1
	gp = m.Env.PyDict_GetItemString(m, bx, gn+13354)
	a = m.M
	if gp != 0 {
		goto aO
	}
	cE = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[75])))
	gr = m.Env.PyDict_SetItemString(m, bx, cE+13354, gq)
	a = m.M
	if gr < 0 {
		goto c
	}
aO:
	gs = Fn2696(m)
	a = m.M
	if gs < 0 {
		goto c
	}
	gt = Fn2697(m)
	a = m.M
	if gt < 0 {
		goto c
	}
	gu = Fn2698(m)
	a = m.M
	if gu < 0 {
		goto c
	}
	gv = Fn2699(m)
	a = m.M
	if gv < 0 {
		goto c
	}
	gw = Fn2700(m)
	a = m.M
	if gw < 0 {
		goto c
	}
	gx = Fn2701(m)
	a = m.M
	if gx < 0 {
		goto c
	}
	A = 1
	gy = Fn2702(m)
	a = m.M
	if gy < 0 {
		F = A
		goto e
	}
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[96])))
	cF = 0
	ab = Fn2703(m, gA, cF, cF)
	a = m.M
	if ab == 0 {
		b = 4
		c = A
		goto a
	}
	cG = 0
	cH = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[76])))
	gC = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[96])))
	gD = m.Env.PyDict_SetItem(m, gB, gC, ab)
	a = m.M
	if cG <= gD {
		goto aP
	}
	i = 4
	j = ab
	k = cG
b:
	bK = 0
	a7 = i
	a8 = j
	a9 = bK
	ba = k
	bb = bK
	bc = bK
l:
	v = a7
	t = a8
	r = 0
	w = a9
	x = ba
	y = bb
	z = bc
f:
	fc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fc {
		goto B
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fd
	if fd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	if r == 0 {
		goto m
	}
	fe = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fe {
		goto m
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ff
	if ff != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if z == 0 {
		aN = v
		aO = w
		aP = x
		aQ = y
		goto n
	}
	aI = v
	aJ = w
	aK = x
	aL = y
	aM = z
C:
	fg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fg {
		aN = aI
		aO = aJ
		aP = aK
		aQ = aL
		goto n
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fh
	if fh != 0 {
		aN = aI
		aO = aJ
		aP = aK
		aQ = aL
		goto n
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	aN = aI
	aO = aJ
	aP = aK
	aQ = aL
n:
	if aQ == 0 {
		W = aN
		X = aO
		Y = aP
		goto o
	}
	n = aN
	o = aO
	p = aP
	q = aQ
d:
	fi = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fi {
		W = n
		X = o
		Y = p
		goto o
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fj
	if fj != 0 {
		W = n
		X = o
		Y = p
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	W = n
	X = o
	Y = p
o:
	if X == 0 {
		goto p
	}
	fk = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fk {
		goto p
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fl
	if fl != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	if Y == 0 {
		b = W
		c = A
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fm {
		b = W
		c = A
		goto a
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fn
	if fn != 0 {
		b = W
		c = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	b = W
	c = A
	goto a
aP:
	cI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cI {
		goto D
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cJ
	if cJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
D:
	by = 0
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[97])))
	ac = Fn2703(m, gF, by, by)
	a = m.M
	if ac == 0 {
		b = 5
		c = A
		goto a
	}
	cK = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[76])))
	gH = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[97])))
	gI = m.Env.PyDict_SetItem(m, gG, gH, ac)
	a = m.M
	if !(0 <= gI) {
		i = 5
		j = ac
		k = by
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cL {
		goto E
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cM
	if cM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
E:
	bz = 0
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[98])))
	ad = Fn2703(m, gK, bz, bz)
	a = m.M
	if ad == 0 {
		b = 6
		c = A
		goto a
	}
	cN = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[76])))
	gM = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[98])))
	gN = m.Env.PyDict_SetItem(m, gL, gM, ad)
	a = m.M
	if !(0 <= gN) {
		i = 6
		j = ad
		k = bz
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cO {
		goto F
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cP
	if cP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
F:
	bA = 0
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[99])))
	ae = Fn2703(m, gP, bA, bA)
	a = m.M
	if ae == 0 {
		b = 7
		c = A
		goto a
	}
	cQ = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[76])))
	gR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[99])))
	gS = m.Env.PyDict_SetItem(m, gQ, gR, ae)
	a = m.M
	if !(0 <= gS) {
		i = 7
		j = ae
		k = bA
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cR {
		goto G
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cS
	if cS != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
G:
	bB = 0
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[100])))
	af = Fn2703(m, gU, bB, bB)
	a = m.M
	if af == 0 {
		b = 8
		c = A
		goto a
	}
	cT = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[76])))
	gW = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[100])))
	gX = m.Env.PyDict_SetItem(m, gV, gW, af)
	a = m.M
	if !(0 <= gX) {
		i = 8
		j = af
		k = bB
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cU {
		goto H
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cV
	if cV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
H:
	a2 = 0
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[101])))
	ag = Fn2703(m, gZ, a2, a2)
	a = m.M
	if ag == 0 {
		b = 9
		c = A
		goto a
	}
	cW = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[76])))
	g1 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[101])))
	g2 = m.Env.PyDict_SetItem(m, g0, g1, ag)
	a = m.M
	if !(0 <= g2) {
		i = 9
		j = ag
		k = a2
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cX {
		goto I
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cY
	if cY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
I:
	cZ = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[103])))
	P = Fn2703(m, g4, d+48, 1)
	a = m.M
	if P == 0 {
		b = 10
		c = 1
		goto a
	}
	c0 = 10
	g5 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[102])))
	ah = Fn2704(m, P, c1)
	a = m.M
	if ah == 0 {
		i = c0
		j = P
		k = a2
		goto b
	}
	c2 = 0
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[76])))
	g8 = m.Env.PyDict_SetItem(m, g7, c1, ah)
	a = m.M
	if g8 < c2 {
		aE = c0
		aF = P
		aG = ah
		aH = c2
		goto i
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c3 {
		goto J
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c4
	if c4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
J:
	c5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c5 {
		goto K
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c6
	if c6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
K:
	c7 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[105])))
	Q = Fn2703(m, ha, d+48, 1)
	a = m.M
	if Q != 0 {
		goto aQ
	}
	b = 11
	c = 1
	goto a
j:
	i = a5
	j = a6
	k = 0
	goto b
i:
	bJ = 0
	v = aE
	t = aF
	r = aG
	w = bJ
	x = aH
	y = bJ
	z = bJ
	goto f
aQ:
	c8 = 11
	hb = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[104])))
	ai = Fn2704(m, Q, c9)
	a = m.M
	if ai == 0 {
		a5 = c8
		a6 = Q
		goto j
	}
	da = 0
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[76])))
	he = m.Env.PyDict_SetItem(m, hd, c9, ai)
	a = m.M
	if he < da {
		aE = c8
		aF = Q
		aG = ai
		aH = da
		goto i
	}
	db = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < db {
		goto L
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dc
	if dc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
L:
	dd = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dd {
		goto M
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = de
	if de != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
M:
	df = m.G1
	jo = *(*int64)(unsafe.Add(a, uint32(df)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = jo
	hf = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[97])))
	D = Fn2703(m, hf, d+48, 2)
	a = m.M
	if D == 0 {
		b = 12
		c = 1
		goto a
	}
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[107])))
	a3 = 12
	di = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[106])))
	aj = Fn2704(m, D, di)
	a = m.M
	if aj == 0 {
		a5 = a3
		a6 = D
		goto j
	}
	dj = 0
	hg = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[76])))
	hi = m.Env.PyDict_SetItem(m, hh, di, aj)
	a = m.M
	if hi < dj {
		aE = a3
		aF = D
		aG = aj
		aH = dj
		goto i
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dk {
		goto N
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dl
	if dl != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
N:
	ak = Fn2704(m, D, dh)
	a = m.M
	if ak == 0 {
		a5 = a3
		a6 = D
		goto j
	}
	dm = 0
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[76])))
	hl = m.Env.PyDict_SetItem(m, hk, dh, ak)
	a = m.M
	if hl < dm {
		aE = a3
		aF = D
		aG = ak
		aH = dm
		goto i
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dn {
		goto O
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = do
	if do != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
O:
	dp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dp {
		goto P
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dq
	if dq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	dr = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[109])))
	R = Fn2703(m, hn, d+48, 1)
	a = m.M
	if R == 0 {
		b = 13
		c = 1
		goto a
	}
	ds = 13
	ho = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[108])))
	al = Fn2704(m, R, dt)
	a = m.M
	if al == 0 {
		a5 = ds
		a6 = R
		goto j
	}
	du = 0
	hp = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[76])))
	hr = m.Env.PyDict_SetItem(m, hq, dt, al)
	a = m.M
	if hr < du {
		aE = ds
		aF = R
		aG = al
		aH = du
		goto i
	}
	dv = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dv {
		goto Q
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dw
	if dw != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Q:
	dx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dx {
		goto R
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dy
	if dy != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
R:
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[99])))
	H = Fn2705(m, ht)
	a = m.M
	if H == 0 {
		goto S
	}
	hu = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[110])))
	hv = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(hv)+72))
	if dA == 0 {
		goto aR
	}
	hw = m.T0[dA].(func(*base.Module, int32, int32) int32)(m, H, dz)
	a = m.M
	S = hw
aS:
	if S != 0 {
		goto aT
	}
	e6 = 15
	e7 = 0
	e8 = H
aU:
	e9 = 0
	aI = e6
	aJ = e9
	aK = e7
	aL = e9
	aM = e8
	goto C
S:
	b = 15
	c = 1
	goto a
aR:
	hx = m.Env.PyObject_GetAttr(m, H, dz)
	a = m.M
	S = hx
	goto aS
T:
	v = 127
	t = h
	r = f
	w = E
	x = 0
	y = u
	z = e
	goto f
aV:
	fa = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fa {
		goto g
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fb
	if fb != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto g
aT:
	dB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dB {
		goto U
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dC
	if dC != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
U:
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[94])))
	at = Fn2705(m, hz)
	a = m.M
	if at == 0 {
		dD = 0
		n = 15
		o = dD
		p = dD
		q = S
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = at
	am = Fn2706(m, S, d+52, -2147483647)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dE {
		goto V
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dF
	if dF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
V:
	dG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dG {
		goto W
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dH
	if dH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
W:
	if am == 0 {
		goto S
	}
	bC = 0
	dI = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[76])))
	hB = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[111])))
	hC = m.Env.PyDict_SetItem(m, hA, hB, am)
	a = m.M
	if !(bC <= hC) {
		i = 15
		j = am
		k = bC
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dJ {
		goto X
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dK
	if dK != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
X:
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[100])))
	I = Fn2705(m, hE)
	a = m.M
	if I == 0 {
		b = 17
		c = 1
		goto a
	}
	hF = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[112])))
	hG = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(hG)+72))
	if dM == 0 {
		goto aW
	}
	hH = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, I, dL)
	a = m.M
	T = hH
aX:
	if T != 0 {
		goto aY
	}
	i = 17
	j = I
	k = bC
	goto b
aW:
	hI = m.Env.PyObject_GetAttr(m, I, dL)
	a = m.M
	T = hI
	goto aX
aY:
	dN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dN {
		goto Y
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dO
	if dO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Y:
	bD = 0
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[113])))
	hL = m.Env.PyObject_RichCompare(m, T, hK, int32(5))
	a = m.M
	dP = Fn2707(m, hL)
	a = m.M
	if !(bD <= dP) {
		n = 17
		o = bD
		p = 0
		q = T
		goto d
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dQ {
		goto Z
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dR
	if dR != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Z:
	if dP == 0 {
		goto k
	}
	dS = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[115])))
	U = Fn2703(m, hN, d+48, 1)
	a = m.M
	if U != 0 {
		goto aZ
	}
	b = 18
	c = 1
	goto a
k:
	B = m.Env.PyDict_New(m)
	a = m.M
	if B != 0 {
		goto a0
	}
	b = 21
	c = 1
	goto a
aZ:
	hO = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[114])))
	an = Fn2704(m, U, dT)
	a = m.M
	if an == 0 {
		n = 18
		o = bD
		p = 0
		q = U
		goto d
	}
	dU = 0
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[76])))
	hR = m.Env.PyDict_SetItem(m, hQ, dT, an)
	a = m.M
	if !(dU <= hR) {
		dV = 0
		a7 = 18
		a8 = an
		a9 = dV
		ba = dU
		bb = U
		bc = dV
		goto l
	}
	dW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dW {
		goto aa
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dX
	if dX != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aa:
	dY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dY {
		goto k
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dZ
	if dZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto k
a0:
	d0 = 0
	bE = 21
	d1 = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[116])))
	hT = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[117])))
	hU = m.Env.PyDict_SetItem(m, B, hS, hT)
	a = m.M
	if !(d0 <= hU) {
		n = bE
		o = d0
		p = 0
		q = B
		goto d
	}
	d2 = 0
	d3 = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[118])))
	hW = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[119])))
	hX = m.Env.PyDict_SetItem(m, B, hV, hW)
	a = m.M
	if !(d2 <= hX) {
		n = bE
		o = d2
		p = 0
		q = B
		goto d
	}
	d4 = 0
	au = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[120])))
	hZ = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[121])))
	h0 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[76])))
	h1 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[122])))
	J = Fn2708(m, au+804768, d4, hY, hZ, h0, h1)
	a = m.M
	if J == 0 {
		n = bE
		o = d4
		p = 0
		q = B
		goto d
	}
	h2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+76)) = B
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < av {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = av + 1
	if av == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
q:
	d5 = 0
	d6 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[76])))
	h4 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[120])))
	h5 = m.Env.PyDict_SetItem(m, h3, h4, J)
	a = m.M
	if !(d5 <= h5) {
		i = 21
		j = J
		k = d5
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d7 {
		goto ab
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d8
	if d8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ab:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		b = 30
		c = 1
		goto a
	}
	d9 = 0
	bF = 30
	ea = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[116])))
	h7 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[117])))
	h8 = m.Env.PyDict_SetItem(m, C, h6, h7)
	a = m.M
	if h8 < d9 {
		i = bF
		j = C
		k = d9
		goto b
	}
	eb = 0
	ec = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[118])))
	ia = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[123])))
	ib = m.Env.PyDict_SetItem(m, C, h9, ia)
	a = m.M
	if ib < eb {
		i = bF
		j = C
		k = eb
		goto b
	}
	bG = 0
	aw = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[124])))
	id = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[121])))
	ie = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[76])))
	ig = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[125])))
	K = Fn2708(m, aw+804784, bG, ic, id, ie, ig)
	a = m.M
	if K == bG {
		i = bF
		j = C
		k = bG
		goto b
	}
	ih = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+76)) = C
	ax = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ax {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ax + 1
	if ax == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	ed = 0
	ee = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[76])))
	ij = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[124])))
	ik = m.Env.PyDict_SetItem(m, ii, ij, K)
	a = m.M
	if !(ed <= ik) {
		n = 30
		o = ed
		p = 0
		q = K
		goto d
	}
	ef = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ef {
		goto ac
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eg
	if eg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ac:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		b = 93
		c = 1
		goto a
	}
	eh = 0
	ay = 93
	ei = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[126])))
	im = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[127])))
	in = m.Env.PyDict_SetItem(m, l, il, im)
	a = m.M
	if !(eh <= in) {
		n = ay
		o = eh
		p = 0
		q = l
		goto d
	}
	ej = 0
	ek = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[128])))
	ip = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[129])))
	iq = m.Env.PyDict_SetItem(m, l, io, ip)
	a = m.M
	if !(ej <= iq) {
		n = ay
		o = ej
		p = 0
		q = l
		goto d
	}
	el = 0
	em = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[116])))
	is = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[130])))
	it = m.Env.PyDict_SetItem(m, l, ir, is)
	a = m.M
	if !(el <= it) {
		n = ay
		o = el
		p = 0
		q = l
		goto d
	}
	en = 0
	eo = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[118])))
	iv = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[131])))
	iw = m.Env.PyDict_SetItem(m, l, iu, iv)
	a = m.M
	if !(en <= iw) {
		n = ay
		o = en
		p = 0
		q = l
		goto d
	}
	ep = 0
	az = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[132])))
	iy = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[121])))
	iz = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[76])))
	iA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[133])))
	L = Fn2708(m, az+804800, ep, ix, iy, iz, iA)
	a = m.M
	if L == 0 {
		n = ay
		o = ep
		p = 0
		q = l
		goto d
	}
	iB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+76)) = l
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aA + 1
	if aA == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	a4 = 0
	eq = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[76])))
	iD = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[132])))
	iE = m.Env.PyDict_SetItem(m, iC, iD, L)
	a = m.M
	if !(a4 <= iE) {
		i = 93
		j = L
		k = a4
		goto b
	}
	er = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < er {
		goto ad
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = es
	if es != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ad:
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[102])))
	ao = Fn2705(m, iG)
	a = m.M
	if ao == 0 {
		b = 103
		c = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ao
	et = 103
	g = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if g == 0 {
		i = et
		j = ao
		k = a4
		goto b
	}
	eu = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eu {
		goto ae
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ev
	if ev != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ae:
	ew = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ew {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ew + 1
a1:
	e = Fn2709(m, g)
	a = m.M
	if e == 0 {
		ex = 0
		a7 = et
		a8 = g
		a9 = ex
		ba = a4
		bb = g
		bc = ex
		goto l
	}
	ey = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ey {
		goto af
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ez
	if ez != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
af:
	h = Fn2710(m, e)
	a = m.M
	if h == 0 {
		eA = 0
		aI = 103
		aJ = eA
		aK = eA
		aL = g
		aM = e
		goto C
	}
	aB = 103
	bH = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[134])))
	iH = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[121])))
	iI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[135])))
	f = Fn2711(m, h, e, eB, eB, iH, iI)
	a = m.M
	if f == 0 {
		eC = 0
		a7 = aB
		a8 = h
		a9 = eC
		ba = eC
		bb = g
		bc = e
		goto l
	}
	if e == g {
		goto a2
	}
	eD = 0
	iJ = m.G1
	iK = m.Env.PyDict_SetItemString(m, f, iJ+96495, g)
	a = m.M
	if !(eD <= iK) {
		v = aB
		t = h
		r = f
		w = 0
		x = eD
		y = g
		z = e
		goto f
	}
a2:
	eE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eE {
		goto ag
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eF
	if eF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ag:
	bI = 0
	u = m.Env.PyList_New(m, bI)
	a = m.M
	if u == 0 {
		eG = 0
		v = aB
		t = h
		r = f
		w = eG
		x = bI
		y = eG
		z = e
		goto f
	}
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		v = 127
		t = h
		r = f
		w = 0
		x = bI
		y = u
		z = e
		goto f
	}
	eH = 0
	eI = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[136])))
	iM = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[108])))
	iN = m.Env.PyDict_SetItem(m, E, iL, iM)
	a = m.M
	if !(eH <= iN) {
		v = 127
		t = h
		r = f
		w = E
		x = eH
		y = u
		z = e
		goto f
	}
	eJ = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[118])))
	iP = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[137])))
	iQ = m.Env.PyDict_SetItem(m, E, iO, iP)
	a = m.M
	if iQ < 0 {
		goto T
	}
	aC = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[138])))
	iS = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[121])))
	iT = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[76])))
	iU = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[139])))
	G = Fn2708(m, aC+804816, 2, iR, iS, iT, iU)
	a = m.M
	if G == 0 {
		goto T
	}
	iV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	iW = m.Env.PyList_Append(m, u, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+76)) = E
	aD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aD {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aD + 1
	if aD == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aD
	if aD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	V = Fn2712(m, G)
	a = m.M
	if V == 0 {
		v = 127
		t = h
		r = f
		w = 0
		x = G
		y = u
		z = e
		goto f
	}
	eK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eK {
		goto ah
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eL
	if eL != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ah:
	iX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iY = m.G16
	iZ = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[140])))
	if iX != iY {
		goto a3
	}
	i0 = m.Env.PyDict_SetItem(m, f, eM, V)
	a = m.M
	eN = i0
a4:
	eO = 0
	if eO <= eN {
		goto a5
	}
	v = 127
	t = h
	r = f
	w = V
	x = eO
	y = u
	z = e
	goto f
a3:
	i1 = m.Env.PyObject_SetItem(m, f, eM, V)
	a = m.M
	eN = i1
	goto a4
a5:
	eP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eP {
		goto ai
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eQ
	if eQ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ai:
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[134])))
	N = Fn2713(m, h, i3, e, f)
	a = m.M
	if N == 0 {
		eR = 0
		v = aB
		t = h
		r = f
		w = eR
		x = eR
		y = u
		z = e
		goto f
	}
	i4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	Fn2714(m, u, N)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eS {
		goto aj
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eT
	if eT != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aj:
	eU = 0
	eV = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[76])))
	i6 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[134])))
	i7 = m.Env.PyDict_SetItem(m, i5, i6, N)
	a = m.M
	if !(eU <= i7) {
		v = aB
		t = h
		r = f
		w = N
		x = eU
		y = 0
		z = e
		goto f
	}
	eW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eW {
		goto ak
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eX
	if eX != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ak:
	eY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eY {
		goto al
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eZ
	if eZ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
al:
	e0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e0 {
		goto am
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = e1
	if e1 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
am:
	e2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e2 {
		goto an
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e3
	if e3 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
an:
	ap = m.Env.PyDict_New(m)
	a = m.M
	if ap == 0 {
		goto c
	}
	e4 = 0
	e5 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[76])))
	i9 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[141])))
	ja = m.Env.PyDict_SetItem(m, i8, i9, ap)
	a = m.M
	if e4 <= ja {
		goto aV
	}
	e6 = 1
	e7 = e4
	e8 = ap
	goto aU
aA:
	ji = m.Env.PyErr_Occurred(m)
	a = m.M
	if ji != 0 {
		goto g
	}
	jj = m.G1
	jk = m.G3
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	m.Env.PyErr_SetString(m, jl, jj+13349)
	a = m.M
	goto g
ay:
	fz = 0
	goto az
}
func Fn3168(m *base.Module) int32 {
	a := m.M
	var bX, b, aE, c, aj, bY, bZ, b0, b1, b2, aF, p, b3, b4, b5, b6 int32
	var b7, b8, aG, q, b9, aH, ca, cb, cc, cd, aI, ak, ce, cf, cg, ch int32
	var ci, aJ, al, cj, ck, cl, cm, cn, aK, r, co, aL, cp, cq, cr, cs int32
	var aM, s, ct, cu, cv, cw, cx, cy, aN, t, cz, cA, cB, cC, cD, cE int32
	var aO, u, cF, cG, cH, cI, cJ, cK, aP, v, cL, cM, cN, cO, cP, cQ int32
	var aQ, w, cR, cS, cT, cU, cV, cW, aR, x, cX, cY, cZ, c0, c1, c2 int32
	var aS, y, c3, c4, c5, c6, c7, c8, aT, am, c9, da, db, dc, dd, aU int32
	var an, de, df, dg, dh, di, aV, z, dj, dk, dl, dm, dn, do, aW, A int32
	var dp, dq, dr, ds, dt, du, aX, ao, dv, dw, dx, dy, dz, aY, ap, dA int32
	var dB, dC, dD, dE, aZ, aq, dF, dG, dH, dI, dJ, a0, B, dK, dL, dM int32
	var dN, dO, dP, a1, C, dQ, dR, dS, dT, dU, dV, a2, D, dW, dX, dY int32
	var dZ, d0, d1, a3, ar, d2, d3, d4, d5, d6, a4, as, d7, d8, d9, ea int32
	var eb, a5, E, ec, ed, ee, ef, eg, eh, a6, F, ei, ej, ek, el, em int32
	var en, a7, G, eo, ep, eq, er, es, et, a8, H, eu, ev, ew, ex, ey int32
	var ez, a9, at, eA, eB, eC, eD, eE, ba, I, eF, eG, eH, eI, eJ, eK int32
	var bb, au, eL, eM, eN, eO, eP, bc, J, eQ, eR, eS, eT, eU, eV, bd int32
	var K, eW, eX, eY, eZ, e0, e1, be, L, e2, e3, e4, e5, e6, e7, bf int32
	var N, e8, e9, fa, fb, fc, fd, bg, O, fe, ff, fg, fh, fi, fj, bh int32
	var j, fk, fl, fm, fn, fo, fp, fq, bi, P, fr, fs, ft, fu, fv, fw int32
	var bj, f, fx, fy, fz, fA, fB, fC, fD, fE, bk, Q, fF, fG, fH, fI int32
	var fJ, fK, bl, R, fL, fM, fN, fO, fP, fQ, bm, g, fR, fS, fT, fU int32
	var fV, fW, fX, fY, bn, k, fZ, f0, f1, f2, f3, f4, f5, bo, e, f6 int32
	var f7, f8, f9, ga, gb, gc, gd, ge, bp, l, gf, gg, gh, gi, gj, gk int32
	var gl, bq, d, gm, gn, gp, gq, aA, gr, gs, gt, gu, gv, br, S, gw int32
	var gx, gy, gz, gA, gB, bs, av, gC, gD, gE, gF, gG, bt, aw, gH, gI int32
	var gJ, gK, gL, bu, h, gM, gN, gO, aB, gP, gQ, gR, gS, bv, T, gT int32
	var gU, gV, gW, gX, gY, bw, ax, gZ, g0, g1, g2, g3, bx, ay, g4, g5 int32
	var g6, g7, g8, by, i, g9, ha, hb, hc, hd, he, hf, hg, bz, U, hh int32
	var hi, hj, hk, hl, hm, bA, n, hn, ho, bB, hp, hq, hr, hs, bC, V int32
	var ht, hu, hv, hw, hx, hy, bD, W, hz, hA, hB, hC, hD, hE, bE, X int32
	var hF, hG, hH, hI, hJ, hK, bF, o, hL, hM, hN, hO, hP, hQ, hR, bG int32
	var Y, hS, hT, hU, hV, hW, hX, bH, Z, hY, hZ, h0, h1, h2, h3, bI int32
	var aa, h4, h5, h6, h7, h8, h9, bJ, ab, ia, ib, ic, id, ie, ig, bK int32
	var ac, ih, ii, ij, ik, il, im, bL, ad, in, io, ip, iq, ir, is, bM int32
	var ae, it, iu, iv, iw, ix, iy, bN, af, iz, iA, iB, iC, iD, iE, bO int32
	var ag, iF, iG, iH, iI, iJ, iK, bP, ah, iL, iM, iN, iO, iP, iQ, bQ int32
	var ai, iR, iS, iT, iU, iV, iW, bR, bS, bT, aC, bU, aD, bV, bW, az int32
	bX = m.G0
	b = bX - 320
	m.G0 = b
	aE = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		az = aE
		goto b
	}
	aj = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[144])))
	b1 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[145])))
	b2 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[146])))
	aF = Fn3189(m, b+284, b+288, b0, b1, b2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[147]))) = aF
	if aF == 0 {
		goto a
	}
	p = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[144])))
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[151])))
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[152])))
	aG = Fn3189(m, b+280, b+288, b6, b7, b8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[153]))) = aG
	if aG == 0 {
		goto a
	}
	q = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b9
	aH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aH
	ca = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[144])))
	cc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[151])))
	cd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[155])))
	aI = Fn3189(m, b+276, b+288, cb, cc, cd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[156]))) = aI
	if aI == 0 {
		goto a
	}
	ak = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[144])))
	ch = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[145])))
	ci = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[159])))
	aJ = Fn3189(m, b+272, b+288, cg, ch, ci, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[160]))) = aJ
	if aJ == 0 {
		goto a
	}
	al = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[144])))
	cm = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[151])))
	cn = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[162])))
	aK = Fn3189(m, b+268, b+288, cl, cm, cn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[163]))) = aK
	if aK == 0 {
		goto a
	}
	r = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = co
	aL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aL
	cp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[144])))
	cr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[151])))
	cs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[165])))
	aM = Fn3189(m, b+264, b+288, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[166]))) = aM
	if aM == 0 {
		goto a
	}
	s = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[144])))
	cx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[145])))
	cy = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[170])))
	aN = Fn3189(m, b+260, b+288, cw, cx, cy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[171]))) = aN
	if aN == 0 {
		goto a
	}
	t = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[144])))
	cD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[175])))
	cE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[176])))
	aO = Fn3189(m, b+256, b+288, cC, cD, cE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[177]))) = aO
	if aO == 0 {
		goto a
	}
	u = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[144])))
	cJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[179])))
	cK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[180])))
	aP = Fn3189(m, b+252, b+288, cI, cJ, cK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[181]))) = aP
	if aP == 0 {
		goto a
	}
	v = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[144])))
	cP = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[183])))
	cQ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[180])))
	aQ = Fn3189(m, b+248, b+288, cO, cP, cQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[184]))) = aQ
	if aQ == 0 {
		goto a
	}
	w = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[144])))
	cV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[186])))
	cW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[180])))
	aR = Fn3189(m, b+244, b+288, cU, cV, cW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[187]))) = aR
	if aR == 0 {
		goto a
	}
	x = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[144])))
	c1 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[189])))
	c2 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[180])))
	aS = Fn3189(m, b+240, b+288, c0, c1, c2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[190]))) = aS
	if aS == 0 {
		goto a
	}
	y = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[144])))
	c7 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[192])))
	c8 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[176])))
	aT = Fn3189(m, b+236, b+288, c6, c7, c8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[193]))) = aT
	if aT == 0 {
		goto a
	}
	am = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = da
	db = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[144])))
	dc = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[195])))
	dd = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[196])))
	aU = Fn3189(m, b+232, b+288, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[197]))) = aU
	if aU == 0 {
		goto a
	}
	an = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = de
	df = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[144])))
	dh = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[199])))
	di = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[200])))
	aV = Fn3189(m, b+228, b+288, dg, dh, di, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[201]))) = aV
	if aV == 0 {
		goto a
	}
	z = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[144])))
	dn = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[203])))
	do = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[180])))
	aW = Fn3189(m, b+224, b+288, dm, dn, do, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[204]))) = aW
	if aW == 0 {
		goto a
	}
	A = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[144])))
	dt = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[206])))
	du = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[207])))
	aX = Fn3189(m, b+220, b+288, ds, dt, du, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[208]))) = aX
	if aX == 0 {
		goto a
	}
	ao = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[144])))
	dy = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[210])))
	dz = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[180])))
	aY = Fn3189(m, b+216, b+288, dx, dy, dz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[211]))) = aY
	if aY == 0 {
		goto a
	}
	ap = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[144])))
	dD = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[213])))
	dE = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[207])))
	aZ = Fn3189(m, b+212, b+288, dC, dD, dE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[214]))) = aZ
	if aZ == 0 {
		goto a
	}
	aq = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[144])))
	dI = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[216])))
	dJ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[217])))
	a0 = Fn3189(m, b+208, b+288, dH, dI, dJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[218]))) = a0
	if a0 == 0 {
		goto a
	}
	B = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[144])))
	dO = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[220])))
	dP = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[176])))
	a1 = Fn3189(m, b+204, b+288, dN, dO, dP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[221]))) = a1
	if a1 == 0 {
		goto a
	}
	C = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[144])))
	dU = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[223])))
	dV = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[176])))
	a2 = Fn3189(m, b+200, b+288, dT, dU, dV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[224]))) = a2
	if a2 == 0 {
		goto a
	}
	D = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[144])))
	d0 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[226])))
	d1 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[180])))
	a3 = Fn3189(m, b+196, b+288, dZ, d0, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[227]))) = a3
	if a3 == 0 {
		goto a
	}
	ar = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[144])))
	d5 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[229])))
	d6 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[230])))
	a4 = Fn3189(m, b+192, b+288, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[231]))) = a4
	if a4 == 0 {
		goto a
	}
	as = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[144])))
	ea = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[233])))
	eb = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[234])))
	a5 = Fn3189(m, b+188, b+288, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[235]))) = a5
	if a5 == 0 {
		goto a
	}
	E = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[144])))
	eg = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[237])))
	eh = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[180])))
	a6 = Fn3189(m, b+184, b+288, ef, eg, eh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[238]))) = a6
	if a6 == 0 {
		goto a
	}
	F = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[144])))
	em = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[240])))
	en = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[176])))
	a7 = Fn3189(m, b+180, b+288, el, em, en, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[241]))) = a7
	if a7 == 0 {
		goto a
	}
	G = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[144])))
	es = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[243])))
	et = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[176])))
	a8 = Fn3189(m, b+176, b+288, er, es, et, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[244]))) = a8
	if a8 == 0 {
		goto a
	}
	H = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[144])))
	ey = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[246])))
	ez = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[176])))
	a9 = Fn3189(m, b+172, b+288, ex, ey, ez, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[247]))) = a9
	if a9 == 0 {
		goto a
	}
	at = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[144])))
	eD = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[249])))
	eE = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[234])))
	ba = Fn3189(m, b+168, b+288, eC, eD, eE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[250]))) = ba
	if ba == 0 {
		goto a
	}
	I = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[144])))
	eJ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[252])))
	eK = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[176])))
	bb = Fn3189(m, b+164, b+288, eI, eJ, eK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[253]))) = bb
	if bb == 0 {
		goto a
	}
	au = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[144])))
	eO = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[255])))
	eP = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[234])))
	bc = Fn3189(m, b+160, b+288, eN, eO, eP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[256]))) = bc
	if bc == 0 {
		goto a
	}
	J = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[144])))
	eU = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[258])))
	eV = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[180])))
	bd = Fn3189(m, b+156, b+288, eT, eU, eV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[259]))) = bd
	if bd == 0 {
		goto a
	}
	K = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[144])))
	e0 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[261])))
	e1 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[180])))
	be = Fn3189(m, b+152, b+288, eZ, e0, e1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[262]))) = be
	if be == 0 {
		goto a
	}
	L = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[144])))
	e6 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[264])))
	e7 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[176])))
	bf = Fn3189(m, b+148, b+288, e5, e6, e7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[265]))) = bf
	if bf == 0 {
		goto a
	}
	N = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[144])))
	fc = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[267])))
	fd = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[176])))
	bg = Fn3189(m, b+144, b+288, fb, fc, fd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[268]))) = bg
	if bg == 0 {
		goto a
	}
	O = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[144])))
	fi = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[270])))
	fj = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[176])))
	bh = Fn3189(m, b+140, b+288, fh, fi, fj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[271]))) = bh
	if bh == 0 {
		goto a
	}
	j = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[144])))
	fp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[274])))
	fq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[275])))
	bi = Fn3189(m, b+136, b+288, fo, fp, fq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[276]))) = bi
	if bi == 0 {
		goto a
	}
	P = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[144])))
	fv = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[278])))
	fw = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[180])))
	bj = Fn3189(m, b+132, b+288, fu, fv, fw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[279]))) = bj
	if bj == 0 {
		goto a
	}
	f = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144])))
	fD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[282])))
	fE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[283])))
	bk = Fn3189(m, b+128, b+288, fC, fD, fE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[284]))) = bk
	if bk == 0 {
		goto a
	}
	Q = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[144])))
	fJ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[286])))
	fK = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[287])))
	bl = Fn3189(m, b+124, b+288, fI, fJ, fK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[288]))) = bl
	if bl == 0 {
		goto a
	}
	R = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[144])))
	fP = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[290])))
	fQ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[291])))
	bm = Fn3189(m, b+120, b+288, fO, fP, fQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[292]))) = bm
	if bm == 0 {
		goto a
	}
	g = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[144])))
	fX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[295])))
	fY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[296])))
	bn = Fn3189(m, b+116, b+288, fW, fX, fY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[297]))) = bn
	if bn == 0 {
		goto a
	}
	k = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[144])))
	f4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[300])))
	f5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[301])))
	bo = Fn3189(m, b+112, b+288, f3, f4, f5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[302]))) = bo
	if bo == 0 {
		goto a
	}
	e = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
	gd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[307])))
	ge = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[308])))
	bp = Fn3189(m, b+108, b+288, gc, gd, ge, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[309]))) = bp
	if bp == 0 {
		goto a
	}
	l = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[144])))
	gk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[313])))
	gl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[314])))
	bq = Fn3189(m, b+104, b+288, gj, gk, gl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[315]))) = bq
	if bq == 0 {
		goto a
	}
	d = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gq
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aA
	gr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[144])))
	gt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[321])))
	gu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[322])))
	gv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gv
	br = Fn3189(m, b+100, b+288, gs, gt, gu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[324]))) = br
	if br == 0 {
		goto a
	}
	S = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[144])))
	gA = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[326])))
	gB = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[327])))
	bs = Fn3189(m, b+96, b+288, gz, gA, gB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[328]))) = bs
	if bs == 0 {
		goto a
	}
	av = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[144])))
	gF = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[330])))
	gG = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[331])))
	bt = Fn3189(m, b+92, b+288, gE, gF, gG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[332]))) = bt
	if bt == 0 {
		goto a
	}
	aw = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[144])))
	gK = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[334])))
	gL = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[335])))
	bu = Fn3189(m, b+88, b+288, gJ, gK, gL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[336]))) = bu
	if bu == 0 {
		goto a
	}
	h = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gO
	aB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aB
	gP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[144])))
	gR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[321])))
	gS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[340])))
	bv = Fn3189(m, b+84, b+288, gQ, gR, gS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[341]))) = bv
	if bv == 0 {
		goto a
	}
	T = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[144])))
	gX = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[326])))
	gY = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[327])))
	bw = Fn3189(m, b+80, b+288, gW, gX, gY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[343]))) = bw
	if bw == 0 {
		goto a
	}
	ax = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[144])))
	g2 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[330])))
	g3 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[331])))
	bx = Fn3189(m, b+76, b+288, g1, g2, g3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[345]))) = bx
	if bx == 0 {
		goto a
	}
	ay = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[144])))
	g7 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[334])))
	g8 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[335])))
	by = Fn3189(m, b+72, b+288, g6, g7, g8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[347]))) = by
	if by == 0 {
		goto a
	}
	i = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[144])))
	hf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[321])))
	hg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[349])))
	bz = Fn3189(m, b+68, b+288, he, hf, hg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[350]))) = bz
	if bz == 0 {
		goto a
	}
	U = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[144])))
	hl = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[326])))
	hm = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[352])))
	bA = Fn3189(m, b+64, b+288, hk, hl, hm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[353]))) = bA
	if bA == 0 {
		goto a
	}
	n = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ho
	bB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bB
	hp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[144])))
	hr = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[330])))
	hs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[355])))
	bC = Fn3189(m, b+60, b+288, hq, hr, hs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[356]))) = bC
	if bC == 0 {
		goto a
	}
	V = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[144])))
	hx = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[334])))
	hy = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[359])))
	bD = Fn3189(m, b+56, b+288, hw, hx, hy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[360]))) = bD
	if bD == 0 {
		goto a
	}
	W = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[144])))
	hD = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[362])))
	hE = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[363])))
	bE = Fn3189(m, b+52, b+288, hC, hD, hE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[364]))) = bE
	if bE == 0 {
		goto a
	}
	X = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[144])))
	hJ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[366])))
	hK = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[363])))
	bF = Fn3189(m, b+48, b+288, hI, hJ, hK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[367]))) = bF
	if bF == 0 {
		goto a
	}
	o = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[144])))
	hQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[369])))
	hR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[370])))
	bG = Fn3189(m, b+44, b+288, hP, hQ, hR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[371]))) = bG
	if bG == 0 {
		goto a
	}
	Y = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[144])))
	hW = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[373])))
	hX = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[374])))
	bH = Fn3189(m, b+40, b+288, hV, hW, hX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[375]))) = bH
	if bH == 0 {
		goto a
	}
	Z = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[144])))
	h2 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[377])))
	h3 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[374])))
	bI = Fn3189(m, b+36, b+288, h1, h2, h3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[378]))) = bI
	if bI == 0 {
		goto a
	}
	aa = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[144])))
	h8 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[380])))
	h9 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[363])))
	bJ = Fn3189(m, b+32, b+288, h7, h8, h9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[381]))) = bJ
	if bJ == 0 {
		goto a
	}
	ab = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[144])))
	ie = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[383])))
	ig = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[363])))
	bK = Fn3189(m, b+28, b+288, id, ie, ig, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[384]))) = bK
	if bK == 0 {
		goto a
	}
	ac = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[144])))
	il = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[386])))
	im = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[363])))
	bL = Fn3189(m, b+24, b+288, ik, il, im, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[387]))) = bL
	if bL == 0 {
		goto a
	}
	ad = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = in
	io = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[144])))
	ir = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[389])))
	is = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[363])))
	bM = Fn3189(m, b+20, b+288, iq, ir, is, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[390]))) = bM
	if bM == 0 {
		goto a
	}
	ae = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[144])))
	ix = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[392])))
	iy = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[363])))
	bN = Fn3189(m, b+16, b+288, iw, ix, iy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[393]))) = bN
	if bN == 0 {
		goto a
	}
	af = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[144])))
	iD = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[395])))
	iE = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[374])))
	bO = Fn3189(m, b+12, b+288, iC, iD, iE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[396]))) = bO
	if bO == 0 {
		goto a
	}
	ag = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[144])))
	iJ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[398])))
	iK = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[363])))
	bP = Fn3189(m, b+8, b+288, iI, iJ, iK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[399]))) = bP
	if bP == 0 {
		goto a
	}
	ah = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[144])))
	iP = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[401])))
	iQ = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[363])))
	bQ = Fn3189(m, b+4, b+288, iO, iP, iQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[402]))) = bQ
	if bQ == 0 {
		goto a
	}
	ai = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[144])))
	iV = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[404])))
	iW = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[363])))
	bR = Fn3189(m, b, b+288, iU, iV, iW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[405]))) = bR
	if bR == 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		az = 0
		goto b
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bT
	aC = 0
	if bT == aC {
		bW = aC
		goto c
	}
	az = aC
b:
	m.G0 = b + 320
	return az
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	az = bW
	goto b
a:
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		az = aE
		goto b
	}
	aD = -1
	bV = bU + aD
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		az = aD
		goto b
	}
	bW = aD
	goto c
}
func Fn7617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, gh, b, ch, bm, bn, ci, bo, cj, bp, ck, gi, gj, cl, gk, cm int32
	var gl, cn, aJ, gm, bq, gn, aK, co, br, bs, cp, bt, cq, gp, cr, gq int32
	var cs, ai, gr, ct, cu, gs, gt, gu, X, aL, q, cv, bu, aj, gv, bv int32
	var Q, gw, cw, bw, cx, bx, cy, gx, by, D, E, cz, cA, gy, bz, gz int32
	var ak, cB, cC, gA, gB, gC, cD, F, gD, gE, aM, bA, cE, cF, cG, cH int32
	var cI, al, cJ, cK, gF, aN, cL, cM, aO, cN, cO, r, cP, gG, gH, cQ int32
	var cR, bB, cS, gI, cT, bC, cU, cV, am, gJ, gK, gL, gM, bD, cW, cX int32
	var cY, gN, gO, gP, aP, cZ, bE, c0, an, c1, u, aQ, c2, c3, bF, gQ int32
	var bG, H, c4, c5, c6, c7, aR, gR, c8, gS, gT, c9, da, db, dc, dd int32
	var gU, gV, gW, de, df, dg, dh, di, o, ao, dj, gX, gY, dk, dl, bH int32
	var dm, gZ, dn, bI, do, dp, ap, g0, g1, g2, g3, bJ, dq, dr, ds, g4 int32
	var g5, g6, bK, dt, bL, du, dv, bM, aq, dw, dx, bN, v, dy, dz, g7 int32
	var bO, bP, ar, dA, g8, g9, dB, dC, dD, dE, c, d, s, dF, ha, hb int32
	var dG, dH, bQ, dI, hc, dJ, aS, dK, dL, as, hd, he, hf, hg, dM, bR int32
	var dN, dO, dP, hh, hi, hj, aT, dQ, at, dR, bS, bT, dS, dT, dU, w int32
	var dV, dW, dX, bU, hk, bV, Y, bW, dY, dZ, d0, hl, d1, d2, hm, hn int32
	var ho, Z, hp, hq, d3, d4, g, e, bX, d5, d6, d7, d8, bY, bZ, hr int32
	var hs, A, R, d9, ht, hu, hv, hw, hx, au, av, ea, eb, b0, b1, ec int32
	var ed, S, aU, aV, aw, hy, hz, aa, ee, ef, eg, eh, ei, aW, ej, ek int32
	var el, hA, B, aX, em, ab, en, eo, ep, eq, b2, b3, hB, er, es, b4 int32
	var aY, et, p, ax, b5, ac, eu, ev, ew, ex, ey, b6, ad, ez, eA, eB int32
	var eC, eD, aZ, hC, hD, G, b7, T, eE, hE, hF, hG, hH, hI, a0, b8 int32
	var eF, eG, eH, eI, b9, ay, eJ, eK, hJ, hK, ae, eL, eM, eN, eO, eP int32
	var eQ, a1, eR, eS, af, eT, eU, a2, eV, eW, eX, eY, eZ, e0, ag, ca int32
	var cb, az, e1, e2, e3, e4, e5, aA, aB, aC, aD, aE, e6, e7, e8, e9 int32
	var fa, hL, fb, fc, hM, hN, hO, a3, a4, fd, x, y, z, a5, h, i int32
	var j, k, l, n, f, a6, fe, ff, fg, a7, fh, fi, fj, fk, fl, a8 int32
	var fm, fn, U, fo, hP, V, I, hQ, fp, hR, hS, hT, hU, hV, cc, fq int32
	var cd, fr, hW, fs, ce, ft, hX, hY, cf, fu, cg, hZ, fv, h0, h1, h2 int32
	var h3, h4, h5, h6, h7, h8, h9, ia, a9, W, aF, ib, ic, aG, fw, fx int32
	var fy, id, ie, aH, fz, fA, ah, fB, fC, t, C, fD, ba, fE, fF, fG int32
	var fH, fI, fJ, bb, fK, fL, bc, fM, fN, bd, fO, fP, fQ, fR, fS, J int32
	var K, L, N, O, P, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, be int32
	var f3, f4, bf, f5, f6, bg, f7, f8, f9, bh, ig, ih, ii, bi, ga, gb int32
	var bj, gc, gd, bk, ge, gf, gg, aI int32
	var ij, ik int64
	_, _, _, _, _, _, _, _, _, _, _, _ = gr, gu, gM, gP, gW, g3, g6, hg, hj, ho, hO, ii
	bl = 0
	gh = m.G0
	b = gh - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 0
	ch = m.G1
	ij = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ik
	if l3 == bl {
		goto Q
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bm < 0 {
		goto n
	}
	if bm == 0 {
		goto Q
	}
	switch l2 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto aL
	default:
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 37451
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai + 27538
	gr = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aN
	}
	ct = ai + 6718
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ct
	if l2 < 2 {
		goto aP
	}
	cu = 3
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cu
	gs = m.G15
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, ai+124398, b)
	a = m.M
f:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if bj == 0 {
		goto o
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gc {
		goto o
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gd
	if gd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
o:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if bk == 0 {
		goto p
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ge {
		goto p
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gf
	if gf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
p:
	gg = m.G1
	Fn7462(m, gg+37420, 401, gg+1676)
	a = m.M
	aI = 0
g:
	m.G0 = b + 256
	return aI
n:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if bi == 0 {
		goto f
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ga {
		goto f
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gb
	if gb != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	goto f
U:
	*(*int32)(unsafe.Add(a, uint32(b+192))) = f9
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 2
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bh + 37451
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bh + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bh + 27538
	ig = m.G15
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_Format(m, ih, bh+124398, b+176)
	a = m.M
	goto n
d:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+236))
	q = *(*int32)(unsafe.Add(a, uint32(b)+232))
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cv
	bu = b + 212
	aj = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(aj)+92))
	bv = gv
aR:
	Q = *(*int32)(unsafe.Add(a, uint32(bv)))
	if Q == 0 {
		goto aS
	}
	gw = m.G5
	if Q != gw {
		goto aT
	}
aS:
	cw = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if cw != 0 {
		bv = cw
		goto aR
	}
	bw = 0
	by = bw
	D = bw
	E = bw
aU:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cz
	cA = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[408])))
	bz = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[409])))
	gz = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, gy, bz, gz)
	a = m.M
	if ak == cz {
		goto aV
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cB {
		F = ak
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cB + 1
	F = ak
V:
	gD = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gE = m.G12
	if gD == gE {
		goto aW
	}
	cI = 0
	al = F
	cJ = bu
	cK = -2147483647
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cI
	gF = Fn7459(m, al, cJ, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gF
	aN = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if aN == 0 {
		goto q
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cL {
		goto q
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = cM
	if cM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
q:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aO
	cN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cN {
		goto W
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cO
	if cO != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
W:
	r = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if r != 0 {
		goto aY
	}
	x = aO
	y = 0
	z = 404
b:
	a5 = 0
	h = x
	i = y
	j = a5
	k = a5
	l = a5
	n = a5
	f = z
a:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if a6 == 0 {
		goto r
	}
	fe = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fe {
		goto r
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ff
	if ff != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
r:
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fg
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if a7 == fg {
		goto s
	}
	fh = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fh {
		goto s
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fi
	if fi != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
s:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fj
	if h == fj {
		goto t
	}
	fk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fk {
		goto t
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fl
	if fl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if a8 == 0 {
		goto u
	}
	fm = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fm {
		goto u
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fn
	if fn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
u:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = U
	fo = *(*int32)(unsafe.Add(a, uint32(aj)+88))
	hP = m.G15
	if fo == U {
		t = U
		C = f
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	I = *(*int32)(unsafe.Add(a, uint32(hP)))
	if V == I {
		goto v
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(hQ)+84))
	if fp&67108864 == 0 {
		goto aZ
	}
	hR = Fn7559(m, V, I)
	a = m.M
	cf = hR
X:
	if cf == 0 {
		t = U
		C = f
		goto c
	}
v:
	fu = m.G1
	Fn7462(m, fu+37420, f, fu+1676)
	a = m.M
	Fn7560(m, aj, b+252, b+244, b+248)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hZ = m.G27
	if cg != hZ {
		goto a0
	}
	fv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fv {
		W = q
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = fv + 1
	W = q
Y:
	aF = 422
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[410])))
	aG = m.Env.PyUnicode_Concat(m, ic, W)
	a = m.M
	if aG != 0 {
		goto a1
	}
	t = W
	C = aF
c:
	fD = *(*int32)(unsafe.Add(a, uint32(aj)+92))
	ba = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = by
	if ba == 0 {
		goto w
	}
	fE = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fE {
		goto w
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fF
	if fF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
w:
	if D == 0 {
		goto x
	}
	fG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fG {
		goto x
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fH
	if fH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
x:
	if E == 0 {
		goto y
	}
	fI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fI {
		goto y
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fJ
	if fJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
y:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if bb == 0 {
		goto z
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fK {
		goto z
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fL
	if fL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
z:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bc == 0 {
		goto A
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fM {
		goto A
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fN
	if fN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
A:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if bd == 0 {
		goto B
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fO {
		goto B
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fP
	if fP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
B:
	if t == 0 {
		goto C
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fQ {
		goto C
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fR
	if fR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	fS = m.G1
	Fn7462(m, fS+37420, C, fS+1676)
	a = m.M
	J = 0
	K = i
	L = j
	N = k
	O = l
	P = n
h:
	if N == 0 {
		goto D
	}
	fT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fT {
		goto D
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fU
	if fU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
D:
	if P == 0 {
		goto E
	}
	fV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fV {
		goto E
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fW
	if fW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
E:
	if O == 0 {
		goto F
	}
	fX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fX {
		goto F
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fY
	if fY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
F:
	if L == 0 {
		goto G
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fZ {
		goto G
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = f0
	if f0 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
G:
	if K == 0 {
		goto H
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < f1 {
		goto H
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = f2
	if f2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	be = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if be == 0 {
		goto I
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < f3 {
		goto I
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = f4
	if f4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
I:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if bf == 0 {
		goto J
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < f5 {
		goto J
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = f6
	if f6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
J:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if bg == 0 {
		aI = J
		goto g
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < f7 {
		aI = J
		goto g
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = f8
	if f8 != 0 {
		aI = J
		goto g
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aI = J
	goto g
Q:
	switch l2 + -2 {
	case 0:
		br = bl
		goto Z
	case 1:
		goto a2
	default:
		goto aM
	}
R:
	gi = m.G1
	gj = Fn7553(m, l3, l1+l2<<2, b+208, b+232, l2, bm, gi+37451)
	a = m.M
	if gj < 0 {
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cl != 0 {
		aJ = cl
		goto a3
	}
	gk = m.G5
	cm = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < cm {
		goto a4
	}
	gl = m.G5
	*(*int32)(unsafe.Add(a, uint32(gl))) = cm + 1
a4:
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cn
	aJ = cn
a3:
	if 1 < uint32(l2) {
		X = aJ
		goto d
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b+232+l2<<2)))
	if gm == 0 {
		f9 = l2
		goto U
	}
	bq = l2 + 1
	if bq == 2 {
		X = aJ
		goto d
	}
	gn = *(*int32)(unsafe.Add(a, uint32(b+232+bq<<2)))
	if gn == 0 {
		f9 = bq
		goto U
	}
	X = aJ
	goto d
S:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ck {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ck + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bp
	goto R
T:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cj {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cj + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bo
	goto S
aL:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ci {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = ci + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bn
	goto T
Z:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cp {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cp + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	cq = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cq {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cq + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bt
	if br != 0 {
		X = br
		goto d
	}
	gp = m.G5
	cr = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < cr {
		goto ba
	}
	gq = m.G5
	*(*int32)(unsafe.Add(a, uint32(gq))) = cr + 1
ba:
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cs
	X = cs
	goto d
a2:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	co = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < co {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = co + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aK
	br = aK
	goto Z
aN:
	ct = ai + 7192
	goto aO
aP:
	cu = 2
	goto aQ
aT:
	cx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cx {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cx + 1
bc:
	bx = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cy {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cy + 1
bd:
	gx = m.Env.PyException_GetTraceback(m, Q)
	a = m.M
	by = Q
	D = bx
	E = gx
	goto aU
aa:
	fd = 0
	x = fd
	y = fd
	z = 404
	goto b
aV:
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC == 0 {
		goto be
	}
	gA = m.G22
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_GivenExceptionMatches(m, cC, gB)
	a = m.M
	if gC == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	cD = Fn7469(m, bz)
	a = m.M
	if cD == 0 {
		goto aa
	}
	F = cD
	goto V
aW:
	aM = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aM
	bA = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cE {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cE + 1
bf:
	cF = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cF {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cF + 1
bg:
	cG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cG {
		goto ab
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cH
	if cH != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ab:
	cI = aM
	al = bA
	cJ = b + 208
	cK = 2
	goto aX
aY:
	cP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gG = m.G13
	if cP == gG {
		goto bh
	}
	gH = m.G14
	if cP != gH {
		goto bi
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if cQ != 2 {
		am = cQ
		goto ac
	}
	cR = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cS {
		cT = cR
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cS + 1
	gI = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cT = gI
bj:
	bC = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cU {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cU + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bC
	an = bB
ad:
	c1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if c1 <= 1073741823 {
		goto bl
	}
	o = an
	ao = b + 252
i:
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	dj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gX = m.G13
	if dj == gX {
		goto bm
	}
	gY = m.G14
	if dj != gY {
		goto bn
	}
	dk = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if dk != 2 {
		ap = dk
		goto ae
	}
	dl = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dm {
		dn = dl
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dm + 1
	gZ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dn = gZ
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	do = *(*int32)(unsafe.Add(a, uint32(bI)))
	if do <= 1073741823 {
		dv = do
		bM = bI
		goto af
	}
	aq = bI
ag:
	dw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dw {
		c = aq
		goto j
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dx
	if dx == 0 {
		dD = o
		dE = aq
		goto ah
	}
	c = aq
j:
	d = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)+248))
	dF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ha = m.G13
	if dF == ha {
		goto bp
	}
	hb = m.G14
	if dF != hb {
		goto bq
	}
	dG = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if dG != 2 {
		as = dG
		goto ai
	}
	dH = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dI {
		dJ = dH
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dI + 1
	hc = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dJ = hc
br:
	aS = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dK {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = dK + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aS
	bS = aS
	bT = bQ
aj:
	dS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dS {
		goto ak
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dT
	if dT != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	g = bS
	e = bT
bt:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bX
	d5 = 406
	d6 = Fn7587(m, d, aL)
	a = m.M
	if bX <= d6 {
		goto bu
	}
	h = bX
	i = 0
	j = g
	k = d
	l = e
	n = c
	f = d5
	goto a
k:
	x = a3
	y = 0
	z = a4
	goto b
al:
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
	o = dg
	ao = di
	goto i
bl:
	de = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = de
	df = b + 252
	if de != 0 {
		o = an
		ao = df
		goto i
	}
	dg = an
	dh = r
	di = df
	goto al
bi:
	u = m.Env.PyObject_GetIter(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = u
	aQ = 403
	if u == 0 {
		a3 = aO
		a4 = aQ
		goto k
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c2 {
		goto am
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c3
	if c3 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
am:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bF
	gQ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(gQ)+112))
	H = m.T0[bG].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if H == bF {
		c5 = bF
		goto bv
	}
	c4 = m.T0[bG].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c4
	if c4 != 0 {
		goto bw
	}
	c5 = 1
bv:
	c6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c6 {
		goto an
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c7
	if c7 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
an:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aR
	gR = Fn7570(m)
	a = m.M
	if gR == aR {
		goto bx
	}
	x = H
	y = aR
	z = aQ
	goto b
by:
	aP = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cZ {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cZ + 1
bz:
	bE = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bE
	c0 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < c0 {
		an = aP
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = c0 + 1
	an = aP
	goto ad
ac:
	if am < 3 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	gJ = m.G1
	gK = m.G9
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_Format(m, gL, gJ+124482, b+128)
	a = m.M
	x = aO
	y = 0
	z = 403
	goto b
bh:
	cV = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if cV == 2 {
		goto by
	}
	am = cV
	goto ac
bA:
	bD = 0
	cW = 403
	if am < bD {
		a3 = bD
		a4 = cW
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = am
	cX = m.G1
	if am != 0 {
		goto bB
	}
	cY = 27538
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cX + cY
	gN = m.G9
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.Env.PyErr_Format(m, gO, cX+52812, b+144)
	a = m.M
	x = bD
	y = 0
	z = cW
	goto b
bB:
	cY = 124857
	goto bC
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c5
	dc = m.G1
	if H != 0 {
		goto bD
	}
	dd = 27538
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dc + dd
	gU = m.G9
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_Format(m, gV, dc+52812, b+160)
	a = m.M
	x = H
	y = aR
	z = aQ
	goto b
bw:
	c8 = 0
	gS = m.T0[bG].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	gT = Fn7568(m, gS)
	a = m.M
	if gT < c8 {
		x = H
		y = c8
		z = aQ
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if !(c9 <= 1073741823) {
		o = H
		ao = b + 244
		goto i
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = da
	db = b + 244
	if da == 0 {
		dg = H
		dh = u
		di = db
		goto al
	}
	o = H
	ao = db
	goto i
bD:
	dd = 124857
	goto bE
ao:
	e8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e8 {
		goto ap
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e9
	if e9 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ap:
	fa = 0
	hL = Fn7570(m)
	a = m.M
	if hL != 0 {
		a3 = fa
		a4 = bN
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e7
	fb = m.G1
	if bP != 0 {
		goto bF
	}
	fc = 27538
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fb + fc
	hM = m.G9
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_Format(m, hN, fb+52812, b+112)
	a = m.M
	x = fa
	y = 0
	z = bN
	goto b
e:
	e6 = 0
	h = aA
	i = aB
	j = e6
	k = aC
	l = e6
	n = aD
	f = aE
	goto a
K:
	e1 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e1 {
		goto aq
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = e2
	if e2 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aq:
	e3 = 0
	if ag == e3 {
		goto L
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < e4 {
		goto L
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = e5
	if e5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
L:
	aA = 0
	aB = e3
	aC = ca
	aD = cb
	aE = 403
	goto e
ah:
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
	c = dE
	goto j
bn:
	bN = 403
	v = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if v == 0 {
		a3 = o
		a4 = bN
		goto k
	}
	dy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dy {
		goto ar
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dz
	if dz != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ar:
	g7 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(g7)+112))
	bP = m.T0[bO].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bP
	if bP != 0 {
		goto bH
	}
	e7 = 0
	goto ao
af:
	*(*int32)(unsafe.Add(a, uint32(bM))) = dv + 1
	aq = bM
	goto ag
bI:
	bK = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bK
	dt = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < dt {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = dt + 1
bJ:
	bL = *(*int32)(unsafe.Add(a, uint32(o)+20))
	du = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741824 <= du {
		aq = bL
		goto ag
	}
	dv = du
	bM = bL
	goto af
ae:
	if ap < 3 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	g0 = m.G1
	g1 = m.G9
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, g0+124482, b+80)
	a = m.M
	x = o
	y = 0
	z = 403
	goto b
bm:
	dp = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if dp == 2 {
		goto bI
	}
	ap = dp
	goto ae
bK:
	bJ = 0
	dq = 403
	if ap < bJ {
		x = o
		y = bJ
		z = dq
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap
	dr = m.G1
	if ap != 0 {
		goto bL
	}
	ds = 27538
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dr + ds
	g4 = m.G9
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = m.Env.PyErr_Format(m, g5, dr+52812, b+96)
	a = m.M
	x = o
	y = bJ
	z = dq
	goto b
bL:
	ds = 124857
	goto bM
bH:
	ar = m.T0[bO].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if ar == 0 {
		e7 = 1
		goto ao
	}
	dA = 0
	g8 = m.T0[bO].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	g9 = Fn7568(m, g8)
	a = m.M
	if !(dA <= g9) {
		ag = v
		ca = dA
		cb = 0
		az = ar
		goto K
	}
	dB = *(*int32)(unsafe.Add(a, uint32(v)))
	if !(dB <= 1073741823) {
		c = ar
		goto j
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dC
	if dC != 0 {
		c = ar
		goto j
	}
	dD = v
	dE = ar
	goto ah
bq:
	dU = 403
	w = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if w != 0 {
		goto bN
	}
	dV = 0
	aA = dV
	aB = dV
	aC = d
	aD = c
	aE = dU
	goto e
bO:
	aT = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dQ {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dQ + 1
bP:
	at = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = at
	dR = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dR {
		bS = at
		bT = aT
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dR + 1
	bS = at
	bT = aT
	goto aj
ai:
	if as < 3 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	hd = m.G1
	he = m.G9
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_Format(m, hf, hd+124482, b+32)
	a = m.M
	dM = 0
	aA = dM
	aB = dM
	aC = d
	aD = c
	aE = 403
	goto e
bp:
	dL = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if dL == 2 {
		goto bO
	}
	as = dL
	goto ai
bQ:
	bR = 0
	dN = 403
	if !(bR <= as) {
		aA = bR
		aB = 0
		aC = d
		aD = c
		aE = dN
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	dO = m.G1
	if as != 0 {
		goto bR
	}
	dP = 27538
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dO + dP
	hh = m.G9
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.Env.PyErr_Format(m, hi, dO+52812, b+48)
	a = m.M
	aA = bR
	aB = 0
	aC = d
	aD = c
	aE = dN
	goto e
bR:
	dP = 124857
	goto bS
bN:
	dW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dW {
		goto as
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dX
	if dX != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
as:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bU
	hk = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(hk)+112))
	Y = m.T0[bV].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if Y == bU {
		dY = bU
		goto bT
	}
	bW = m.T0[bV].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bW
	if bW != 0 {
		goto bU
	}
	dY = 1
bT:
	dZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dZ {
		goto at
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d0
	if d0 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
at:
	hl = Fn7570(m)
	a = m.M
	if hl != 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dY
	d1 = m.G1
	if Y != 0 {
		goto bW
	}
	d2 = 27538
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d1 + d2
	hm = m.G9
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = m.Env.PyErr_Format(m, hn, d1+52812, b+64)
	a = m.M
bV:
	Z = 0
	if Y == Z {
		h = Z
		i = Z
		j = Z
		k = d
		l = Z
		n = c
		f = dU
		goto a
	}
	ag = Z
	ca = d
	cb = c
	az = Y
	goto K
bU:
	hp = m.T0[bV].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	hq = Fn7568(m, hp)
	a = m.M
	if hq < 0 {
		ag = w
		ca = d
		cb = c
		az = Y
		goto K
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d3 {
		goto au
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d4
	if d4 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
au:
	g = bW
	e = Y
	goto bt
bW:
	d2 = 124857
	goto bX
bu:
	if d6 == 0 {
		goto av
	}
	d7 = 0
	d8 = Fn7587(m, e, aL)
	a = m.M
	if d7 <= d8 {
		goto bY
	}
	h = d7
	i = 0
	j = g
	k = d
	l = e
	n = c
	f = d5
	goto a
av:
	hA = m.G5
	if X != hA {
		goto bZ
	}
	af = 0
aw:
	eT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eT {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = eT + 1
b0:
	eU = *(*int32)(unsafe.Add(a, uint32(aj)+92))
	a2 = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = by
	if a2 == 0 {
		goto M
	}
	eV = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eV {
		goto M
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eW
	if eW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
M:
	if D == 0 {
		goto N
	}
	eX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eX {
		goto N
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eY
	if eY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
N:
	if E == 0 {
		J = q
		K = af
		L = g
		N = d
		O = e
		P = c
		goto h
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eZ {
		J = q
		K = af
		L = g
		N = d
		O = e
		P = c
		goto h
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = e0
	if e0 != 0 {
		J = q
		K = af
		L = g
		N = d
		O = e
		P = c
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	J = q
	K = af
	L = g
	N = d
	O = e
	P = c
	goto h
bY:
	if d8 == 0 {
		goto av
	}
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bY
	bZ = 407
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[411])))
	A = Fn7458(m, hs)
	a = m.M
	if A == 0 {
		h = 0
		i = bY
		j = g
		k = d
		l = e
		n = c
		f = bZ
		goto a
	}
	R = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = R
	if R == 0 {
		h = A
		i = bY
		j = g
		k = d
		l = e
		n = c
		f = 409
		goto a
	}
	d9 = 0
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[412])))
	hv = m.Env.PyDict_SetItem(m, R, hu, aL)
	a = m.M
	if !(d9 <= hv) {
		h = A
		i = d9
		j = g
		k = d
		l = e
		n = c
		f = 409
		goto a
	}
	hw = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hx = m.G12
	if hw == hx {
		goto b1
	}
	S = A
	aU = -2147483646
	aV = bu
	aw = 0
O:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aw
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = hz
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = R
	aa = Fn7459(m, S, aV, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aa
	Fn7445(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	ee = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ee {
		goto ax
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ef
	if ef != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ax:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eh {
		goto ay
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ei
	if ei != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ay:
	if aa != 0 {
		goto b2
	}
	h = eg
	i = 0
	j = g
	k = d
	l = e
	n = c
	f = bZ
	goto a
b1:
	au = *(*int32)(unsafe.Add(a, uint32(A)+8))
	av = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ea {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = ea + 1
b3:
	eb = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eb {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = eb + 1
b4:
	b0 = 3
	b1 = b + 208
	ec = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ec {
		S = au
		aU = b0
		aV = b1
		aw = av
		goto O
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ed
	if ed != 0 {
		S = au
		aU = b0
		aV = b1
		aw = av
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	S = au
	aU = b0
	aV = b1
	aw = av
	goto O
b2:
	aW = 0
	Fn7495(m, aa, aW, aW, aW)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ej {
		goto az
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ek
	if ek != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
az:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = el
	h = aW
	i = el
	j = g
	k = d
	l = e
	n = c
	f = bZ
	goto a
bZ:
	B = Fn7618(m, X, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = B
	aX = 412
	em = 0
	if B == 0 {
		h = em
		i = 0
		j = g
		k = d
		l = e
		n = c
		f = aX
		goto a
	}
	ab = m.Env.PyLong_FromLong(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ab
	if ab == 0 {
		h = em
		i = 0
		j = g
		k = d
		l = e
		n = c
		f = aX
		goto a
	}
	en = 0
	eo = Fn7610(m, ab, B)
	a = m.M
	if !(en <= eo) {
		h = en
		i = 0
		j = g
		k = d
		l = e
		n = c
		f = aX
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ep {
		goto aA
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eq
	if eq != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aA:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b2
	if eo == b2 {
		goto b5
	}
	b3 = m.Env.PyLong_FromLong(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b3
	if b3 != 0 {
		goto b6
	}
	h = b2
	i = 0
	j = g
	k = d
	l = e
	n = c
	f = aX
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = p
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ax + 1
	if ax == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	if ax != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
P:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b5
	ac = Fn7618(m, c, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ac
	eu = 413
	if ac == b5 {
		h = b5
		i = p
		j = g
		k = d
		l = e
		n = c
		f = eu
		goto a
	}
	ev = 0
	ew = Fn7587(m, ac, p)
	a = m.M
	if ew < ev {
		h = ev
		i = p
		j = g
		k = d
		l = e
		n = c
		f = eu
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ex {
		goto aB
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ey
	if ey != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aB:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b6
	if ew == b6 {
		af = p
		goto aw
	}
	ad = Fn7618(m, g, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ad
	ez = 414
	if ad == 0 {
		h = b6
		i = p
		j = g
		k = d
		l = e
		n = c
		f = ez
		goto a
	}
	eA = 0
	eB = Fn7587(m, ad, p)
	a = m.M
	if eB < eA {
		h = eA
		i = p
		j = g
		k = d
		l = e
		n = c
		f = ez
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eC {
		goto aC
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eD
	if eD != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aC:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aZ
	if eB == aZ {
		af = p
		goto aw
	}
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[411])))
	G = Fn7458(m, hD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = G
	b7 = 416
	if G == 0 {
		h = aZ
		i = p
		j = g
		k = d
		l = e
		n = c
		f = b7
		goto a
	}
	T = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = T
	if T != 0 {
		goto b7
	}
	h = aZ
	i = p
	j = g
	k = d
	l = e
	n = c
	f = 418
	goto a
aD:
	if 1073741823 < b4 {
		p = aY
		goto l
	}
	et = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = et
	if et != 0 {
		p = aY
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	p = aY
	goto l
b5:
	er = *(*int32)(unsafe.Add(a, uint32(B)))
	if er <= 1073741823 {
		goto b8
	}
	p = B
	goto l
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	hB = *(*int32)(unsafe.Add(a, uint32(B)))
	b4 = hB
	aY = b3
	goto aD
b8:
	es = er + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = es
	b4 = es
	aY = B
	goto aD
b7:
	eE = 0
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[414])))
	hG = m.Env.PyDict_SetItem(m, T, hF, p)
	a = m.M
	if !(eE <= hG) {
		h = eE
		i = p
		j = g
		k = d
		l = e
		n = c
		f = 418
		goto a
	}
	hH = *(*int32)(unsafe.Add(a, uint32(G)+4))
	hI = m.G12
	if hH == hI {
		goto b9
	}
	b9 = 0
	ay = G
	eJ = -2147483646
	eK = bu
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b9
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = hK
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = T
	ae = Fn7459(m, ay, eK, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ae
	Fn7445(m, b9)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eL {
		goto aE
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eM
	if eM != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aE:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eO {
		goto aF
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eP
	if eP != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aF:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eQ
	if ae == eQ {
		h = eN
		i = p
		j = g
		k = d
		l = e
		n = c
		f = b7
		goto a
	}
	a1 = 0
	Fn7495(m, ae, a1, a1, a1)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eR {
		goto aG
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eS
	if eS != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	h = a1
	i = p
	j = g
	k = d
	l = e
	n = c
	f = b7
	goto a
b9:
	a0 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < eF {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = eF + 1
cb:
	eG = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eG {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = eG + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = a0
	eH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eH {
		goto aH
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eI
	if eI != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aH:
	b9 = b8
	ay = a0
	eJ = 3
	eK = b + 208
	goto ca
bF:
	fc = 124857
	goto bG
aZ:
	hS = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+84))
	if -1 < hT {
		goto m
	}
	if -1 < fp {
		goto m
	}
	hU = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if hU&1073741824 == 0 {
		goto m
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(I)+87)))
	if hV&64 == 0 {
		goto m
	}
	cc = *(*int32)(unsafe.Add(a, uint32(V)+172))
	if cc == 0 {
		goto cd
	}
	fq = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	if fq < 1 {
		t = U
		C = f
		goto c
	}
	cd = cc + 16
	fr = fq
ce:
	hW = *(*int32)(unsafe.Add(a, uint32(cd)))
	if hW == I {
		goto v
	}
	fs = fr + -1
	if fs == 0 {
		t = U
		C = f
		goto c
	}
	cd = cd + 4
	fr = fs
	goto ce
m:
	hY = m.Env.PyErr_GivenExceptionMatches(m, V, I)
	a = m.M
	cf = hY
	goto X
cd:
	ce = V
cf:
	if ce == 0 {
		goto cg
	}
	ft = *(*int32)(unsafe.Add(a, uint32(ce)+128))
	if ft != I {
		ce = ft
		goto cf
	}
	goto v
cg:
	hX = m.G24
	cf = base.B2i32(I == hX)
	goto X
a0:
	h0 = m.G26
	if cg != h0 {
		goto ch
	}
	h1 = m.G26
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+44))
	h3 = m.T0[h2].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	a9 = h3
aI:
	if a9 == 0 {
		t = U
		C = 422
		goto c
	}
	W = a9
	goto Y
ch:
	h4 = m.G10
	if cg == h4 {
		h5 = m.G10
		h6 = *(*int32)(unsafe.Add(a, uint32(h5)+44))
		h7 = m.T0[h6].(func(*base.Module, int32) int32)(m, q)
		a = m.M
		a9 = h7
		goto aI
	}
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[416])))
	ia = m.Env.PyObject_Format(m, q, h9)
	a = m.M
	a9 = ia
	goto aI
a1:
	fw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fw {
		goto aJ
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fx
	if fx != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aJ:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fy
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aG
	id = m.G15
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	aH = Fn7459(m, ie, b+212, -2147483647)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fz {
		goto aK
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fA
	if fA != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aK:
	if aH == 0 {
		t = fy
		C = aF
		goto c
	}
	ah = 0
	Fn7495(m, aH, ah, ah, ah)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fB {
		t = ah
		C = aF
		goto c
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fC
	if fC != 0 {
		t = ah
		C = aF
		goto c
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	t = ah
	C = aF
	goto c
}
func Fn8447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bs, gl, b, y, b7, gm, a4, b8, bt, b9, bu, ca, gn, gp, bv, cb int32
	var bw, cc, a5, gq, gr, gs, gt, gu, cd, bx, by, ce, gv, cf, cg, bz int32
	var am, an, gw, gx, gy, gz, ch, aH, bA, ci, l, cj, n, ck, gA, gB int32
	var cl, cm, a6, gC, cn, aI, co, d, bB, a7, a8, bC, bD, f, e, g int32
	var cp, cq, ae, j, gD, gE, cr, gF, bE, cs, bF, ct, cu, bG, bH, cv int32
	var cw, gG, gH, gI, cx, cy, a9, cz, cA, B, gJ, cB, gK, cC, bI, bJ int32
	var gL, gM, cD, gN, gO, gP, gQ, cE, O, cF, cG, gR, cH, gS, cI, gT int32
	var gU, cJ, cK, cL, ao, c, cM, cN, cO, gV, bK, gW, aJ, cP, cQ, gX int32
	var gY, gZ, cR, ag, cS, cT, cU, g0, cV, g1, cW, g2, g3, ah, cX, aK int32
	var g4, cY, cZ, g5, c0, g6, c1, c2, g7, c3, g8, c4, g9, ha, h, hb int32
	var c5, c6, c7, aL, hc, hd, c8, he, hf, hg, ba, hh, hi, hj, aM, hk int32
	var hl, c9, da, hm, hn, i, ho, db, dc, bL, hp, dd, hq, hr, hs, ht int32
	var hu, de, hv, hw, df, bM, hx, dg, hy, ap, hz, hA, hB, hC, hD, hE int32
	var hF, hG, hH, hI, hJ, hK, hL, dh, di, dj, hM, hN, dk, hO, dl, hP int32
	var dm, hQ, dn, hR, bN, hS, aN, do, dp, hT, hU, hV, dq, P, hW, hX int32
	var bO, bP, dr, ds, dt, du, aO, dv, aq, dw, hY, hZ, h0, h1, dx, bb int32
	var dy, dz, dA, dB, dC, dD, h2, h3, h4, h5, h6, dE, h7, bQ, h8, aP int32
	var dF, dG, h9, ia, ib, ic, id, dH, Q, ie, ig, bR, bS, dI, dJ, dK int32
	var dL, aQ, dM, ar, dN, ih, ii, ij, ik, dO, bc, dP, dQ, dR, dS, il int32
	var dT, im, dU, dV, bT, bU, af, dW, in, bV, io, aR, dX, dY, ip, iq int32
	var ir, dZ, R, is, d0, it, d1, iu, iv, S, bW, d2, d3, iw, ix, bX int32
	var bY, d4, d5, d6, d7, aS, as, d8, d9, ea, C, eb, ec, ed, ee, ef int32
	var iy, iz, iA, iB, eg, eh, ei, ej, ek, el, iC, iD, iE, em, bd, en int32
	var iF, iG, eo, z, o, iH, ep, iI, eq, iJ, iK, A, er, iL, iM, iN int32
	var iO, es, et, eu, ev, ew, aT, D, ex, iP, bZ, iQ, aU, ey, ez, iR int32
	var iS, iT, eA, p, eB, iU, iV, eC, eD, eE, be, iW, eF, iX, b0, bf int32
	var bg, bh, eG, bi, k, aV, T, q, iY, iZ, eH, i0, b1, eI, b2, eJ int32
	var eK, b3, b4, eL, eM, i1, i2, i3, eN, eO, eP, eQ, bj, b5, eR, eS int32
	var eT, eU, E, bk, eV, eW, i4, i5, i6, eX, i7, i8, ai, i9, eY, eZ int32
	var aW, aX, e0, e1, ja, e2, jb, e3, jc, jd, aj, e4, bl, e5, e6, e7 int32
	var e8, e9, fa, fb, fc, je, jf, jg, aY, aZ, fd, fe, ff, b6, fg, fh int32
	var fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx int32
	var fy, fz, r, s, t, u, v, w, x, U, V, W, X, Y, Z, aa int32
	var ab, F, G, H, ac, I, J, K, L, N, fA, fB, fC, fD, fE, fF int32
	var fG, fH, at, au, av, aw, ax, fI, fJ, fK, bm, fL, fM, fN, fO, fP int32
	var fQ, fR, fS, fT, ay, az, aA, aB, aC, aD, a0, aE, aF, aG, fU, fV int32
	var fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, ad, ak, al, bn int32
	var f8, f9, bo, ga, gb, gc, gd, a1, bp, jh, ji, jj, bq, ge, gf, br int32
	var gg, gh, gi, gj, gk, a2, a3 int32
	var jk int64
	_, _, _ = gs, hJ, jj
	bs = 0
	gl = m.G0
	b = gl - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == bs {
		a2 = b
		a3 = bs
		goto j
	}
	b7 = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gm
	jk = *(*int64)(unsafe.Add(a, uint32(b7)+uint32(_consts[418])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jk
	if l3 == 0 {
		goto O
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a4 < 0 {
		goto k
	}
	if a4 == 0 {
		goto O
	}
	b8 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aW
	case 1:
		goto P
	case 2:
		goto aX
	default:
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a5 + 11876
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a5 + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a5 + 27538
	gq = m.G15
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = m.Env.PyErr_Format(m, gr, a5+124398, b+32)
	a = m.M
l:
	br = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if br == 0 {
		goto r
	}
	gg = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gg {
		goto r
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gh
	if gh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
r:
	gi = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741824 <= gi {
		goto Q
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gj
	if gj != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Q:
	gk = m.G1
	Fn8298(m, gk+11850, 651, gk+2515)
	a = m.M
	a2 = b
	a3 = bs
j:
	m.G0 = a2 + 112
	return a3
k:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bq == 0 {
		goto l
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ge {
		goto l
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gf
	if gf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	goto l
e:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	bp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bp + 11876
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bp + 27538
	jh = m.G15
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = m.Env.PyErr_Format(m, ji, bp+124398, b+64)
	a = m.M
	goto k
aZ:
	a1 = am + 2
	goto e
a0:
	a1 = am + 3
	goto e
m:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ci = 0
	l = m.Env.PyList_New(m, ci)
	a = m.M
	if l != 0 {
		goto a1
	}
	cj = m.G1
	Fn8298(m, cj+11850, 679, cj+2515)
	a = m.M
	ad = b
	ak = ci
	al = y
n:
	bn = *(*int32)(unsafe.Add(a, uint32(ad)+88))
	if bn == 0 {
		goto s
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < f8 {
		goto s
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = f9
	if f9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
s:
	bo = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	if bo == 0 {
		goto t
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ga {
		goto t
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gb
	if gb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
t:
	gc = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741824 <= gc {
		a2 = ad
		a3 = ak
		goto j
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gd
	if gd != 0 {
		a2 = ad
		a3 = ak
		goto j
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	a2 = ad
	a3 = ak
	goto j
R:
	cd = (2 - l2) & 3
	if cd == 0 {
		bz = l2
		goto a2
	}
	bx = l2
	by = b + 88 + l2<<2
	ce = cd
a3:
	gv = *(*int32)(unsafe.Add(a, uint32(by)))
	if gv == 0 {
		a1 = bx
		goto e
	}
	cf = bx + 1
	cg = ce + -1
	if cg != 0 {
		bx = cf
		by = by + 4
		ce = cg
		goto a3
	}
	bz = cf
a2:
	if uint32(l2+1) < 3 {
		goto m
	}
	am = bz
	an = b + 88 + bz<<2
a4:
	gw = *(*int32)(unsafe.Add(a, uint32(an)))
	if gw == 0 {
		a1 = am
		goto e
	}
	gx = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if gx != 0 {
		goto a5
	}
	a1 = am + 1
	goto e
aW:
	gt = m.G1
	gu = Fn8423(m, l3, b8, b+96, y, b+88, l2, a4, gt+11876, 1)
	a = m.M
	if gu < 0 {
		goto k
	}
	goto R
O:
	if l2 != 2 {
		goto aY
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	cb = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cb {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cb + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cc {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cc + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bw
	goto m
P:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	ca = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ca {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ca + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bu
	gn = m.G1
	gp = Fn8423(m, l3, b8, b+96, y, b+88, l2, a4, gn+11876, 1)
	a = m.M
	if gp < 0 {
		goto k
	}
	if 1 < uint32(l2) {
		goto m
	}
	goto R
aX:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < b9 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = b9 + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bt
	goto P
a5:
	gy = *(*int32)(unsafe.Add(a, uint32(an+8)))
	if gy == 0 {
		goto aZ
	}
	gz = *(*int32)(unsafe.Add(a, uint32(an+12)))
	if gz == 0 {
		goto a0
	}
	ch = am + 4
	if ch != 2 {
		am = ch
		an = an + 16
		goto a4
	}
	goto m
a1:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n != 0 {
		goto ba
	}
	fJ = 680
bb:
	fK = m.G1
	Fn8298(m, fK+11850, fJ, fK+2515)
	a = m.M
	bm = 0
	fL = b
	fM = y
	fN = bm
	fO = bm
	fP = l
	fQ = n
	fR = bm
	fS = bm
bc:
	fT = 0
	ay = fT
	az = fL
	aA = fT
	aB = fM
	aC = fN
	aD = fO
	a0 = fP
	aE = fQ
	aF = fR
	aG = fS
S:
	fU = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fU {
		goto T
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fV
	if fV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
T:
	if aE == 0 {
		goto u
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fW {
		goto u
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fX
	if fX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
u:
	if aC == 0 {
		goto v
	}
	fY = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fY {
		goto v
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fZ
	if fZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
v:
	if aD == 0 {
		goto w
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < f0 {
		goto w
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = f1
	if f1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
w:
	if aF == 0 {
		goto x
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < f2 {
		goto x
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = f3
	if f3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
x:
	if aG == 0 {
		goto y
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < f4 {
		goto y
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = f5
	if f5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
y:
	if ay == 0 {
		ad = az
		ak = aA
		al = aB
		goto n
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < f6 {
		ad = az
		ak = aA
		al = aB
		goto n
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = f7
	if f7 != 0 {
		ad = az
		ak = aA
		al = aB
		goto n
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	ad = az
	ak = aA
	al = aB
	goto n
ba:
	ck = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	gA = m.G14
	if ck == gA {
		goto bd
	}
	gB = m.G13
	if ck != gB {
		goto be
	}
bd:
	cl = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cl {
		cm = 0
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cl + 1
	cm = 0
bf:
	co = 0
	d = aH
	bB = cm
bg:
	a7 = b + 100
	a8 = 0
	bC = co
	bD = a8
	f = a8
	e = a8
	g = a8
U:
	cp = bC
	cq = bD
bh:
	ae = cp
	j = cq
V:
	if bB != 0 {
		goto bi
	}
	gD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gE = m.G14
	cr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gD != gE {
		goto bj
	}
	if cr <= ae {
		goto o
	}
	gF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(gF+ae<<2)))
	cs = *(*int32)(unsafe.Add(a, uint32(bE)))
	if cs < 1073741824 {
		cu = cs
		bG = bE
		goto W
	}
	bH = bE
X:
	ao = ae + 1
	c = bH
bk:
	if j == 0 {
		goto z
	}
	cM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cM {
		goto z
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cN
	if cN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	cO = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[419])))
	bK = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[420])))
	gW = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, gV, bK, gW)
	a = m.M
	if aJ == 0 {
		goto bl
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cP {
		ag = aJ
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cP + 1
	ag = aJ
Y:
	cS = m.Env.PyObject_IsInstance(m, c, ag)
	a = m.M
	if cS != -1 {
		goto bm
	}
	U = ag
	V = 0
	W = d
	X = c
	Y = f
	Z = 683
	aa = g
	ab = e
b:
	F = U
	G = V
	H = 0
	ac = W
	I = X
	J = Y
	K = Z
	L = aa
	N = ab
d:
	fA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fA {
		goto Z
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fB
	if fB != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
Z:
	if F == 0 {
		goto A
	}
	fC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fC {
		goto A
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fD
	if fD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
A:
	if G == 0 {
		goto B
	}
	fE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fE {
		goto B
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fF
	if fF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
B:
	if H == 0 {
		at = I
		au = J
		av = K
		aw = L
		ax = N
		goto f
	}
	fG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fG {
		at = I
		au = J
		av = K
		aw = L
		ax = N
		goto f
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fH
	if fH != 0 {
		at = I
		au = J
		av = K
		aw = L
		ax = N
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	at = I
	au = J
	av = K
	aw = L
	ax = N
f:
	fI = m.G1
	Fn8298(m, fI+11850, av, fI+2515)
	a = m.M
	fL = b
	fM = y
	fN = at
	fO = au
	fP = l
	fQ = n
	fR = aw
	fS = ax
	goto bc
a:
	U = r
	V = 0
	W = s
	X = t
	Y = u
	Z = v
	aa = w
	ab = x
	goto b
be:
	a6 = m.Env.PyObject_GetIter(m, aH)
	a = m.M
	if a6 == 0 {
		fJ = 682
		goto bb
	}
	gC = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(gC)+112))
	if cn != 0 {
		co = -1
		d = a6
		bB = cn
		goto bg
	}
	aI = 0
	r = aI
	s = a6
	t = aI
	u = aI
	v = 682
	w = aI
	x = aI
	goto a
aa:
	r = 0
	s = d
	t = c
	u = f
	v = 683
	w = g
	x = e
	goto a
ab:
	fz = 0
	F = fz
	G = fz
	H = aK
	ac = d
	I = c
	J = fv
	K = fw
	L = fx
	N = fy
	goto d
ac:
	fv = ft
	fw = fu
	fx = g
	fy = e
	goto ab
ad:
	U = 0
	V = aL
	W = d
	X = c
	Y = fr
	Z = fs
	aa = h
	ab = e
	goto b
ae:
	U = 0
	V = aL
	W = d
	X = c
	Y = fp
	Z = fq
	aa = h
	ab = i
	goto b
af:
	fp = fn
	fq = fo
	goto ae
ag:
	r = fk
	s = d
	t = c
	u = fl
	v = fm
	w = h
	x = i
	goto a
ah:
	fk = fh
	fl = fi
	fm = fj
	goto ag
ai:
	U = ap
	V = aL
	W = d
	X = c
	Y = fg
	Z = 695
	aa = h
	ab = i
	goto b
aj:
	fp = i
	fq = 702
	goto ae
C:
	fv = o
	fw = b6
	fx = h
	fy = z
	goto ab
ak:
	U = fd
	V = fe
	W = d
	X = c
	Y = o
	Z = ff
	aa = h
	ab = z
	goto b
al:
	F = D
	G = 0
	H = aK
	ac = d
	I = c
	J = o
	K = aT
	L = h
	N = z
	goto d
g:
	F = D
	G = aY
	H = aZ
	ac = d
	I = c
	J = o
	K = aT
	L = h
	N = z
	goto d
bn:
	r = fc
	s = d
	t = c
	u = o
	v = 736
	w = h
	x = z
	goto a
p:
	iH = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[421])))
	iI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(iI)+72))
	if eq == 0 {
		goto bo
	}
	iJ = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, c, ep)
	a = m.M
	A = iJ
bp:
	er = 730
	if A == 0 {
		b6 = er
		goto C
	}
	iL = m.G18
	if A == iL {
		goto am
	}
	iM = m.G17
	if A == iM {
		goto am
	}
	iN = m.G5
	if A != iN {
		goto bq
	}
am:
	iO = m.G18
	eu = base.B2i32(A == iO)
br:
	ev = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ev {
		goto an
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ew
	if ew != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
an:
	if eu == 0 {
		goto bs
	}
	aT = 731
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		b6 = aT
		goto C
	}
	ex = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[419])))
	bZ = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[422])))
	iQ = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, iP, bZ, iQ)
	a = m.M
	if aU == 0 {
		goto bt
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ey {
		p = aU
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ey + 1
	p = aU
ao:
	eB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	iU = m.G14
	if eB == iU {
		goto bu
	}
	iV = m.G13
	if eB != iV {
		goto bv
	}
bu:
	eC = *(*int32)(unsafe.Add(a, uint32(p)))
	if eC <= 1073741823 {
		goto bw
	}
	bi = 0
	k = p
	aV = 0
D:
	T = bi
	q = 0
E:
	if aV != 0 {
		goto bx
	}
	iY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iZ = m.G14
	eH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if iY != iZ {
		goto by
	}
	if eH <= T {
		goto q
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(i0+T<<2)))
	eI = *(*int32)(unsafe.Add(a, uint32(b1)))
	if eI < 1073741824 {
		eK = eI
		b3 = b1
		goto ap
	}
	b4 = b1
aq:
	E = b4
	bk = T + 1
bz:
	if q == 0 {
		goto F
	}
	eV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eV {
		goto F
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eW
	if eW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	i4 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(i4)+87)))
	if i5&16 == 0 {
		goto ar
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(i6)+72))
	if eX == 0 {
		goto ar
	}
	i7 = m.T0[eX].(func(*base.Module, int32, int32) int32)(m, c, E)
	a = m.M
	ai = i7
bA:
	if ai != 0 {
		goto bB
	}
	aW = 0
	aX = E
as:
	e0 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e0 {
		aY = aW
		aZ = k
		goto g
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e1
	if e1 != 0 {
		aY = aW
		aZ = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	aY = aW
	aZ = k
	goto g
at:
	z = i
	o = i
	goto p
au:
	fn = eo
	fo = 709
	goto af
av:
	r = 0
	s = d
	t = c
	u = f
	v = 737
	w = g
	x = e
	goto a
bC:
	r = ef
	s = d
	t = c
	u = f
	v = 740
	w = g
	x = e
	goto a
o:
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cx {
		goto aw
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cy
	if cy != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aw:
	a9 = Fn8430(m, n, y)
	a = m.M
	if a9 != 0 {
		goto bD
	}
	at = j
	au = f
	av = 742
	aw = g
	ax = e
	goto f
bi:
	cv = m.T0[bB].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if cv != 0 {
		ao = ae
		c = cv
		goto bk
	}
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto o
	}
	gG = m.G25
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = Fn8321(m, cw, gH)
	a = m.M
	if gI != 0 {
		goto bE
	}
	r = 0
	s = d
	t = j
	u = f
	v = 682
	w = g
	x = e
	goto a
W:
	*(*int32)(unsafe.Add(a, uint32(bG))) = cu + 1
	bH = bG
	goto X
bj:
	if cr <= ae {
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d+16+ae<<2)))
	ct = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ct {
		bH = bF
		goto X
	}
	cu = ct
	bG = bF
	goto W
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
bD:
	cz = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cz {
		goto ax
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = cA
	if cA != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ax:
	B = m.Env.PyDict_Copy(m, n)
	a = m.M
	if B == 0 {
		at = j
		au = f
		av = 743
		aw = g
		ax = e
		goto f
	}
	gJ = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[423])))
	gK = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(gK)+64))
	if cC == 0 {
		goto bF
	}
	bI = 743
	bJ = 0
	gL = m.G1
	gM = m.Env.Py_EnterRecursiveCall(m, gL+12755)
	a = m.M
	if gM != 0 {
		r = bJ
		s = B
		t = j
		u = f
		v = bI
		w = g
		x = e
		goto a
	}
	cD = m.T0[cC].(func(*base.Module, int32, int32, int32) int32)(m, bA, cB, B)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cD != 0 {
		O = cD
		goto ay
	}
	gN = m.Env.PyErr_Occurred(m)
	a = m.M
	if gN != 0 {
		r = bJ
		s = B
		t = j
		u = f
		v = bI
		w = g
		x = e
		goto a
	}
	gO = m.G1
	gP = m.G20
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	m.Env.PyErr_SetString(m, gQ, gO+51292)
	a = m.M
	r = bJ
	s = B
	t = j
	u = f
	v = bI
	w = g
	x = e
	goto a
ay:
	cF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cF {
		goto az
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cG
	if cG != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
az:
	gR = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[424])))
	gS = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(gS)+76))
	if cI == 0 {
		goto bG
	}
	gT = m.T0[cI].(func(*base.Module, int32, int32, int32) int32)(m, O, cH, l)
	a = m.M
	cJ = gT
bH:
	if -1 < cJ {
		goto bI
	}
	cK = m.G1
	Fn8298(m, cK+11850, 744, cK+2515)
	a = m.M
	ay = O
	az = b
	aA = 0
	aB = y
	aC = j
	aD = f
	a0 = l
	aE = n
	aF = g
	aG = e
	goto S
bF:
	cE = m.Env.PyObject_Call(m, bA, cB, B)
	a = m.M
	if cE != 0 {
		O = cE
		goto ay
	}
	r = 0
	s = B
	t = j
	u = f
	v = 743
	w = g
	x = e
	goto a
bG:
	gU = m.Env.PyObject_SetAttr(m, O, cH, l)
	a = m.M
	cJ = gU
	goto bH
bI:
	cL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cL {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cL + 1
bJ:
	ay = O
	az = b
	aA = O
	aB = y
	aC = j
	aD = f
	a0 = l
	aE = n
	aF = g
	aG = e
	goto S
bl:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto bK
	}
	gX = m.G22
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_GivenExceptionMatches(m, cQ, gY)
	a = m.M
	if gZ == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	cR = Fn8301(m, bK)
	a = m.M
	if cR == 0 {
		goto aa
	}
	ag = cR
	goto Y
bm:
	cT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cT {
		goto aA
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cU
	if cU != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aA:
	if cS == 0 {
		goto bL
	}
	g0 = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[424])))
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(g1)+72))
	if cW == 0 {
		goto bM
	}
	g2 = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, c, cV)
	a = m.M
	ah = g2
bN:
	cX = 684
	aK = 0
	if ah == aK {
		ft = f
		fu = cX
		goto ac
	}
	g4 = m.Env.PyList_Extend(m, l, ah)
	a = m.M
	if g4 != -1 {
		goto bO
	}
	F = ah
	G = 0
	H = aK
	ac = d
	I = c
	J = f
	K = cX
	L = g
	N = e
	goto d
bL:
	dW = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[419])))
	bV = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[425])))
	io = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, in, bV, io)
	a = m.M
	if aR == 0 {
		goto bP
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dX {
		R = aR
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = dX + 1
	R = aR
aB:
	is = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[426])))
	it = *(*int32)(unsafe.Add(a, uint32(R)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(it)+72))
	if d1 == 0 {
		goto bQ
	}
	iu = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, R, d0)
	a = m.M
	S = iu
bR:
	bW = 737
	if S != 0 {
		goto bS
	}
	U = 0
	V = R
	W = d
	X = c
	Y = f
	Z = bW
	aa = g
	ab = e
	goto b
bM:
	g3 = m.Env.PyObject_GetAttr(m, c, cV)
	a = m.M
	ah = g3
	goto bN
bO:
	cY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cY {
		goto aC
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cZ
	if cZ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aC:
	g5 = m.G5
	c0 = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < c0 {
		goto bT
	}
	g6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g6))) = c0 + 1
bT:
	if f == 0 {
		goto G
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c1 {
		goto G
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c2
	if c2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	g7 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[427])))
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(g8)+72))
	if c4 == 0 {
		goto bU
	}
	g9 = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, c, c3)
	a = m.M
	h = g9
bV:
	hb = m.G5
	if h != 0 {
		goto bW
	}
	ft = hb
	fu = 687
	goto ac
bU:
	ha = m.Env.PyObject_GetAttr(m, c, c3)
	a = m.M
	h = ha
	goto bV
bW:
	if g == 0 {
		goto H
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c5 {
		goto H
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c6
	if c6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	c7 = m.G5
	if h == c7 {
		z = e
		o = c7
		goto p
	}
	aL = 0
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[427])))
	c8 = m.Env.PyDict_Contains(m, n, hd)
	a = m.M
	he = m.G5
	if !(aL <= c8) {
		fr = he
		fs = 688
		goto ad
	}
	hf = m.G5
	if c8 != 1 {
		z = e
		o = hf
		goto p
	}
	hg = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[427])))
	hh = m.Env.PyDict_GetItemRef(m, n, ba, b+96)
	a = m.M
	if hh != 0 {
		goto h
	}
	hi = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(hi)+87)))
	if hj&4 == 0 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ba
	aM = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	if aM == 0 {
		goto h
	}
	hk = m.G36
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	m.Env.PyErr_SetObject(m, hl, aM)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < c9 {
		goto h
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = da
	if da != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ho = m.G5
	if i != 0 {
		goto bY
	}
	fr = ho
	fs = 690
	goto ad
bX:
	hm = m.G36
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	m.Env.PyErr_SetObject(m, hn, ba)
	a = m.M
	goto h
bY:
	if e == 0 {
		goto I
	}
	db = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < db {
		goto I
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dc
	if dc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	bL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+87)))
	if hp&32 == 0 {
		goto bZ
	}
	dd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+87)))
	if hq&32 == 0 {
		goto b0
	}
	hr = m.G5
	if i != hr {
		goto b1
	}
	hs = m.G1
	ht = m.G15
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	m.Env.PyErr_SetString(m, hu, hs+62359)
	a = m.M
	de = m.G5
	U = 0
	V = aL
	W = d
	X = c
	Y = de
	Z = 694
	aa = h
	ab = de
	goto b
c:
	z = i
	o = af
	goto p
J:
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	af = bU
	goto c
bZ:
	h2 = *(*int32)(unsafe.Add(a, uint32(bL)+64))
	h3 = m.G5
	if h2 == 0 {
		af = h3
		goto c
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(h4)+87)))
	h6 = m.G5
	if h5&32 == 0 {
		af = h6
		goto c
	}
	dE = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[419])))
	bQ = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[428])))
	h8 = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, h7, bQ, h8)
	a = m.M
	if aP == 0 {
		goto b2
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dF {
		Q = aP
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = dF + 1
	Q = aP
aD:
	ie = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ig = m.G12
	if ie == ig {
		goto b3
	}
	aQ = Q
	dM = -2147483646
	ar = 0
	dN = a7
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
	ih = m.G61
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ii
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ik
	dO = 0
	bc = Fn8283(m, aQ, dN, dM, dO)
	a = m.M
	if ar == dO {
		goto K
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dP {
		goto K
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dQ
	if dQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
K:
	dR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dR {
		goto aE
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dS
	if dS != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aE:
	il = m.G5
	if bc != 0 {
		goto b5
	}
	fh = 0
	fi = il
	fj = 709
	goto ah
b0:
	hM = *(*int32)(unsafe.Add(a, uint32(dd)+64))
	hN = m.G5
	if hM == 0 {
		af = hN
		goto c
	}
	dk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dk {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dk + 1
b6:
	hO = m.G5
	dl = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < dl {
		goto aF
	}
	hP = m.G5
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = dm
	if dm != 0 {
		goto aF
	}
	hQ = m.G5
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
aF:
	dn = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[419])))
	bN = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[428])))
	hS = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, hR, bN, hS)
	a = m.M
	if aN == 0 {
		goto b7
	}
	do = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < do {
		P = aN
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = do + 1
	P = aN
aG:
	hW = *(*int32)(unsafe.Add(a, uint32(P)+4))
	hX = m.G12
	if hW == hX {
		goto b8
	}
	aO = P
	dv = -2147483646
	aq = 0
	dw = a7
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aq
	hY = m.G61
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hZ
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h1
	dx = 0
	bb = Fn8283(m, aO, dw, dv, dx)
	a = m.M
	if aq == dx {
		goto L
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dy {
		goto L
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dz
	if dz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
L:
	dA = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dA {
		goto aH
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dB
	if dB != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aH:
	if bb != 0 {
		goto ca
	}
	fk = 0
	fl = i
	fm = 702
	goto ag
b1:
	hv = m.G16
	if bL != hv {
		goto cb
	}
	hw = m.G5
	df = m.Env.PyDict_Copy(m, i)
	a = m.M
	if df != 0 {
		ap = df
		goto aI
	}
	fn = hw
	fo = 694
	goto af
aI:
	hz = m.Env.PyDict_Update(m, ap, h)
	a = m.M
	if -1 < hz {
		goto cc
	}
	hA = m.G4
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.G5
	hD = m.Env.PyErr_ExceptionMatches(m, hB)
	a = m.M
	if hD == 0 {
		fg = hC
		goto ai
	}
	hE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = hF
	hG = m.G1
	hH = m.G15
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_Format(m, hI, hG+55268, b)
	a = m.M
	hK = m.G5
	fg = hK
	goto ai
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bM
	hx = m.G16
	dg = Fn8283(m, hx, a7, -2147483647, bM)
	a = m.M
	hy = m.G5
	if dg != 0 {
		ap = dg
		goto aI
	}
	fh = bM
	fi = hy
	fj = 693
	goto ah
cc:
	hL = m.G5
	dh = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < dh {
		af = ap
		goto c
	}
	di = m.G5
	dj = dh + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = dj
	if dj == 0 {
		bT = di
		bU = ap
		goto J
	}
	af = ap
	goto c
b7:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto cd
	}
	hT = m.G22
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_GivenExceptionMatches(m, dp, hU)
	a = m.M
	if hV == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cd:
	dq = Fn8301(m, bN)
	a = m.M
	if dq == 0 {
		goto aj
	}
	P = dq
	goto aG
b8:
	bO = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(P)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < dr {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = dr + 1
ce:
	ds = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ds {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = ds + 1
cf:
	dt = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dt {
		goto aJ
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = du
	if du != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aJ:
	aO = bO
	dv = 3
	aq = bP
	dw = b + 96
	goto b9
ca:
	dC = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dC {
		goto at
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = dD
	if dD != 0 {
		goto at
	}
	bT = bb
	bU = i
	goto J
b2:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		goto cg
	}
	h9 = m.G22
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.G5
	ic = m.Env.PyErr_GivenExceptionMatches(m, dG, ia)
	a = m.M
	if ic == 0 {
		eo = ib
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cg:
	id = m.G5
	dH = Fn8301(m, bQ)
	a = m.M
	if dH == 0 {
		eo = id
		goto au
	}
	Q = dH
	goto aD
b3:
	bR = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < dI {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = dI + 1
ch:
	dJ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < dJ {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = dJ + 1
ci:
	dK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dK {
		goto aK
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dL
	if dL != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aK:
	aQ = bR
	dM = 3
	ar = bS
	dN = b + 96
	goto b4
b5:
	dT = *(*int32)(unsafe.Add(a, uint32(bc)))
	im = m.G5
	if 1073741823 < dT {
		af = im
		goto c
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dU
	dV = m.G5
	if dU != 0 {
		af = dV
		goto c
	}
	bT = bc
	bU = dV
	goto J
bP:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto cj
	}
	ip = m.G22
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_GivenExceptionMatches(m, dY, iq)
	a = m.M
	if ir == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cj:
	dZ = Fn8301(m, bV)
	a = m.M
	if dZ == 0 {
		goto av
	}
	R = dZ
	goto aB
bQ:
	iv = m.Env.PyObject_GetAttr(m, R, d0)
	a = m.M
	S = iv
	goto bR
bS:
	d2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d2 {
		goto aL
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d3
	if d3 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aL:
	iw = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ix = m.G12
	if iw == ix {
		goto ck
	}
	aS = S
	as = 0
	d8 = -2147483647
	d9 = a7
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as
	ea = 0
	C = Fn8283(m, aS, d9, d8, ea)
	a = m.M
	if as == ea {
		goto M
	}
	eb = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eb {
		goto M
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ec
	if ec != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
M:
	ed = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ed {
		goto aM
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ee
	if ee != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aM:
	ef = 0
	if C != 0 {
		goto cm
	}
	r = ef
	s = d
	t = c
	u = f
	v = bW
	w = g
	x = e
	goto a
ck:
	bX = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(S)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < d4 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = d4 + 1
cn:
	d5 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < d5 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = d5 + 1
co:
	d6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d6 {
		goto aN
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d7
	if d7 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aN:
	aS = bX
	as = bY
	d8 = 2
	d9 = b + 96
	goto cl
cm:
	iy = m.G18
	if C == iy {
		goto aO
	}
	iz = m.G17
	if C == iz {
		goto aO
	}
	iA = m.G5
	if C != iA {
		goto cp
	}
aO:
	iB = m.G18
	ei = base.B2i32(C == iB)
cq:
	ej = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ej {
		goto aP
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ek
	if ek != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aP:
	if ei == 0 {
		goto cr
	}
	el = 0
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[430])))
	iE = m.Env.PyDict_SetItem(m, n, iD, c)
	a = m.M
	if el <= iE {
		ae = ao
		j = c
		goto V
	}
	r = el
	s = d
	t = c
	u = f
	v = 738
	w = g
	x = e
	goto a
cp:
	eg = 0
	eh = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if eg <= eh {
		ei = eh
		goto cq
	}
	U = C
	V = eg
	W = d
	X = c
	Y = f
	Z = bW
	aa = g
	ab = e
	goto b
cr:
	em = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if em <= bd {
		goto aQ
	}
	if bd <= em>>1 {
		goto aQ
	}
	en = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < en {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = en + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bd + 1
	iF = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(iF+bd<<2))) = c
	cp = ao
	cq = c
	goto bh
aQ:
	iG = m.Env.PyList_Append(m, l, c)
	a = m.M
	if iG != -1 {
		ae = ao
		j = c
		goto V
	}
	goto bC
bo:
	iK = m.Env.PyObject_GetAttr(m, c, ep)
	a = m.M
	A = iK
	goto bp
bq:
	es = 0
	et = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if et < es {
		fd = A
		fe = es
		ff = er
		goto ak
	}
	eu = et
	goto br
i:
	fb = m.G5
	if o == fb {
		bC = ao
		bD = c
		f = fb
		e = z
		g = h
		goto U
	}
	fc = 0
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[427])))
	jg = m.Env.PyDict_SetItem(m, n, jf, o)
	a = m.M
	if fc <= jg {
		bC = ao
		bD = c
		f = o
		e = z
		g = h
		goto U
	}
	goto bn
aR:
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
	goto i
bs:
	ja = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[431])))
	jb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(jb)+72))
	if e3 == 0 {
		goto ct
	}
	jc = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, c, e2)
	a = m.M
	aj = jc
cu:
	e4 = 733
	if aj == 0 {
		b6 = e4
		goto C
	}
	bl = Fn8430(m, n, aj)
	a = m.M
	if bl != 0 {
		goto cv
	}
	e5 = 0
	F = e5
	G = e5
	H = aj
	ac = d
	I = c
	J = o
	K = e4
	L = h
	N = z
	goto d
bt:
	ez = m.Env.PyErr_Occurred(m)
	a = m.M
	if ez == 0 {
		goto cw
	}
	iR = m.G22
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = m.Env.PyErr_GivenExceptionMatches(m, ez, iS)
	a = m.M
	if iT == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cw:
	eA = Fn8301(m, bZ)
	a = m.M
	if eA == 0 {
		goto al
	}
	p = eA
	goto ao
aS:
	if 1073741823 < b0 {
		bi = bf
		k = bg
		aV = bh
		goto D
	}
	eG = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eG
	if eG != 0 {
		bi = bf
		k = bg
		aV = bh
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bi = bf
	k = bg
	aV = bh
	goto D
bv:
	be = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if be != 0 {
		goto cx
	}
	F = D
	G = p
	H = aK
	ac = d
	I = c
	J = o
	K = aT
	L = h
	N = z
	goto d
bw:
	eD = eC + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = eD
	eE = 0
	b0 = eD
	bf = eE
	bg = p
	bh = eE
	goto aS
cx:
	iW = *(*int32)(unsafe.Add(a, uint32(be)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(iW)+112))
	if eF == 0 {
		aY = p
		aZ = be
		goto g
	}
	iX = *(*int32)(unsafe.Add(a, uint32(p)))
	b0 = iX
	bf = -1
	bg = be
	bh = eF
	goto aS
cy:
	eR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eR {
		goto aT
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eS
	if eS != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aT:
	eT = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eT {
		goto i
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = eU
	if eU == 0 {
		fa = bj
		goto aR
	}
	goto i
cz:
	b5 = 0
	if q == b5 {
		aY = b5
		aZ = k
		goto g
	}
	aW = b5
	aX = q
	goto as
q:
	eN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eN {
		goto aU
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eO
	if eO != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aU:
	if q == 0 {
		goto N
	}
	eP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eP {
		goto N
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eQ
	if eQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	bj = Fn8430(m, n, D)
	a = m.M
	if bj != 0 {
		goto cy
	}
	fd = D
	fe = 0
	ff = aT
	goto ak
bx:
	eL = m.T0[aV].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if eL != 0 {
		E = eL
		bk = T
		goto bz
	}
	eM = m.Env.PyErr_Occurred(m)
	a = m.M
	if eM == 0 {
		goto q
	}
	i1 = m.G25
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = Fn8321(m, eM, i2)
	a = m.M
	if i3 == 0 {
		goto cz
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
ap:
	*(*int32)(unsafe.Add(a, uint32(b3))) = eK + 1
	b4 = b3
	goto aq
by:
	if eH <= T {
		goto q
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(k+16+T<<2)))
	eJ = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < eJ {
		b4 = b2
		goto aq
	}
	eK = eJ
	b3 = b2
	goto ap
ar:
	i8 = m.Env.PyObject_GetAttr(m, c, E)
	a = m.M
	ai = i8
	goto bA
bB:
	i9 = m.Env.PyDict_SetItem(m, D, E, ai)
	a = m.M
	if i9 != 0 {
		aW = ai
		aX = E
		goto as
	}
	eY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eY {
		T = bk
		q = E
		goto E
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eZ
	if eZ != 0 {
		T = bk
		q = E
		goto E
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	T = bk
	q = E
	goto E
ct:
	jd = m.Env.PyObject_GetAttr(m, c, e2)
	a = m.M
	aj = jd
	goto cu
cv:
	e6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e6 {
		goto aV
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = e7
	if e7 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aV:
	e8 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < e8 {
		goto i
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = e9
	if e9 != 0 {
		goto i
	}
	fa = bl
	goto aR
}
func Fn8914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bC, gc, b, cj, bD, bE, ck, bF, cl, bG, cm, gd, ge, cn, gf, bi int32
	var co, bj, gg, bH, gh, bk, cp, bI, bJ, cq, bK, cr, gi, bl, cs, an int32
	var gj, ct, cu, gk, gl, gm, N, gn, cv, gp, c, gq, cw, gr, gs, cx int32
	var cy, gt, cz, gu, cA, gv, gw, u, gx, gy, gz, gA, cB, cC, ao, cD int32
	var cE, cF, bm, gB, gC, v, gD, cG, bL, gE, cH, gF, gG, j, cI, bM int32
	var O, bN, gH, cJ, cK, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS int32
	var bn, ap, gT, bO, bo, cL, A, cM, gU, gV, gW, cN, P, aq, cO, cP int32
	var gX, gY, bP, bQ, cQ, cR, cS, cT, cU, cV, bp, Q, cW, gZ, C, cX int32
	var ar, cY, cZ, c0, c1, c2, c3, bR, c4, c5, c6, R, bS, c7, c8, c9 int32
	var g0, g1, e, da, db, dc, g2, g3, bT, f, dd, de, df, g4, bU, g5 int32
	var as, dg, dh, g6, g7, g8, di, w, dj, g9, bV, ha, at, dk, dl, hb int32
	var hc, hd, dm, D, dn, do, he, hf, dp, au, dq, dr, ds, hg, hh, bW int32
	var bX, dt, du, dv, dw, S, dx, dy, av, d, dz, dA, dB, dC, dD, dE int32
	var dF, dG, hi, dH, hj, hk, bq, g, dI, dJ, dK, dL, dM, dN, hl, hm int32
	var hn, ho, n, dO, hp, dP, dQ, hq, hr, hs, dR, ht, dS, hu, aw, dT int32
	var dU, hv, hw, dV, bY, hx, hy, k, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, hz, hA, hB, hC, i, bZ, d5, d6, hD, hE, d7, b0, hF, d8, d9 int32
	var hG, hH, hI, hJ, hK, hL, hM, hN, ea, eb, hO, x, ec, ed, ee, hP int32
	var ef, eg, eh, ei, ej, hQ, b1, hR, ax, ek, el, hS, hT, hU, em, y int32
	var en, hV, b2, hW, ay, eo, ep, hX, hY, hZ, eq, E, er, es, h0, h1 int32
	var et, az, eu, ev, h2, h3, b3, b4, ew, ex, ey, ez, T, eA, eB, aA int32
	var eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, U, V, h4, eN, h5 int32
	var eO, eP, h, o, eQ, h6, h7, eR, br, eS, eT, h8, eU, eV, eW, b5 int32
	var h9, ia, l, eX, eY, ib, ic, eZ, id, e0, ie, ig, z, ih, ii, ij int32
	var ik, il, e1, e2, im, e3, e4, e5, in, e6, io, e7, ip, iq, F, ir int32
	var e8, is, it, iu, iv, e9, fa, fb, iw, ix, bs, fc, fd, iy, fe, ff int32
	var iz, fg, iA, fh, iB, iC, iD, iE, fi, iF, fj, iG, iH, fk, fl, fm int32
	var fn, fo, fp, W, X, Y, Z, aa, ab, ac, ad, fq, bt, fr, fs, ft int32
	var fu, fv, fw, fx, fy, fz, b6, b7, b8, fA, p, q, r, s, t, fB int32
	var G, fC, b9, ca, cb, cc, cd, ce, aB, cf, cg, ch, fD, fE, ae, af int32
	var ag, ah, ai, aj, ak, al, am, fF, fG, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, fH, fI, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, fJ, fK, a6, a7, a8, bu, a9 int32
	var ba, fL, ci, bb, bc, bd, be, bf, bg, fM, fN, H, I, J, K, L int32
	var fO, fP, fQ, fR, fS, fT, fU, fV, B, bv, fW, fX, bw, fY, fZ, bx int32
	var f0, f1, f2, by, iI, iJ, iK, bz, f3, f4, bA, f5, f6, bB, f7, f8 int32
	var f9, bh int32
	var iL, iM, iN, iO, ga, gb int64
	var iP, iQ float64
	_, _, _ = gj, gm, iK
	bC = 0
	gc = m.G0
	b = gc - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	cj = m.G1
	iL = *(*int64)(unsafe.Add(a, uint32(cj)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(cj)+uint32(_consts[433])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iM
	if l3 == bC {
		goto I
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bD < 0 {
		goto p
	}
	if bD == 0 {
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
		goto aN
	default:
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 59892
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 27538
	gj = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aP
	}
	ct = an + 6718
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ct
	if l2 < 2 {
		goto aR
	}
	cu = 3
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cu
	gk = m.G15
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_Format(m, gl, an+124398, b)
	a = m.M
f:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bA == 0 {
		goto q
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < f5 {
		goto q
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = f6
	if f6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
q:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bB == 0 {
		goto r
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < f7 {
		goto r
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = f8
	if f8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
r:
	f9 = m.G1
	Fn8736(m, f9+59852, 403, f9+3760)
	a = m.M
	bh = 0
g:
	m.G0 = b + 112
	return bh
p:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bz == 0 {
		goto f
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < f3 {
		goto f
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = f4
	if f4 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	goto f
M:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	by = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = by + 59892
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = by + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = by + 27538
	iI = m.G15
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = m.Env.PyErr_Format(m, iJ, by+124398, b+32)
	a = m.M
	goto p
d:
	gn = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[435])))
	gp = *(*int32)(unsafe.Add(a, uint32(b)+92))
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	gq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(gq)+76))
	if cw == 0 {
		goto aT
	}
	gr = m.T0[cw].(func(*base.Module, int32, int32, int32) int32)(m, c, cv, N)
	a = m.M
	cx = gr
aU:
	cy = 0
	if cy <= cx {
		goto aV
	}
	G = 416
b:
	fC = m.G1
	Fn8736(m, fC+59852, G, fC+3760)
	a = m.M
	B = cy
h:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bv == 0 {
		goto s
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fW {
		goto s
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fX
	if fX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
s:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bw == 0 {
		goto t
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fY {
		goto t
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fZ
	if fZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
t:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bx == 0 {
		bh = B
		goto g
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < f0 {
		bh = B
		goto g
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = f1
	if f1 != 0 {
		bh = B
		goto g
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	bh = B
	goto g
I:
	switch l2 + -2 {
	case 0:
		bI = bC
		goto N
	case 1:
		goto aW
	default:
		goto aO
	}
J:
	gd = m.G1
	ge = Fn8873(m, l3, l1+l2<<2, b+64, b+88, l2, bD, gd+59892)
	a = m.M
	if ge < 0 {
		goto p
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cn != 0 {
		bj = cn
		goto aX
	}
	gf = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[434])))
	co = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < co {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = co + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bi
	bj = bi
aX:
	if 1 < uint32(l2) {
		N = bj
		goto d
	}
	gg = *(*int32)(unsafe.Add(a, uint32(b+88+l2<<2)))
	if gg == 0 {
		f2 = l2
		goto M
	}
	bH = l2 + 1
	if bH == 2 {
		N = bj
		goto d
	}
	gh = *(*int32)(unsafe.Add(a, uint32(b+88+bH<<2)))
	if gh == 0 {
		f2 = bH
		goto M
	}
	N = bj
	goto d
K:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	cm = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cm {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cm + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bG
	goto J
L:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cl {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cl + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bF
	goto K
aN:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ck {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = ck + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bE
	goto L
N:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cq {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cq + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	cr = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cr {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cr + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bK
	if bI != 0 {
		N = bI
		goto d
	}
	gi = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[434])))
	cs = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cs {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cs + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bl
	N = bl
	goto d
aW:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cp {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cp + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bk
	bI = bk
	goto N
aP:
	ct = an + 7192
	goto aQ
aR:
	cu = 2
	goto aS
aT:
	gs = m.Env.PyObject_SetAttr(m, c, cv, N)
	a = m.M
	cx = gs
	goto aU
i:
	if J == 0 {
		goto u
	}
	fO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fO {
		goto u
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fP
	if fP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
u:
	if I == 0 {
		goto v
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fQ {
		goto v
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fR
	if fR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
v:
	if K == 0 {
		goto w
	}
	fS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fS {
		goto w
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fT
	if fT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
w:
	if L == 0 {
		B = H
		goto h
	}
	fU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fU {
		B = H
		goto h
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fV
	if fV != 0 {
		B = H
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	B = H
	goto h
x:
	fM = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fM {
		H = bc
		I = bd
		J = be
		K = bf
		L = bg
		goto i
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fN
	if fN != 0 {
		H = bc
		I = bd
		J = be
		K = bf
		L = bg
		goto i
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	H = bc
	I = bd
	J = be
	K = bf
	L = bg
	goto i
j:
	fL = m.G1
	Fn8736(m, fL+59852, bu, fL+3760)
	a = m.M
	ci = 0
	if a6 == ci {
		H = ci
		I = a7
		J = a8
		K = a9
		L = ba
		goto i
	}
	bb = a6
	bc = ci
	bd = a7
	be = a8
	bf = a9
	bg = ba
	goto x
y:
	fJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fJ {
		a6 = aZ
		a7 = a0
		a8 = a1
		bu = a2
		a9 = a3
		ba = a4
		goto j
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fK
	if fK != 0 {
		a6 = aZ
		a7 = a0
		a8 = a1
		bu = a2
		a9 = a3
		ba = a4
		goto j
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	a6 = aZ
	a7 = a0
	a8 = a1
	bu = a2
	a9 = a3
	ba = a4
	goto j
k:
	if aY == 0 {
		a6 = aS
		a7 = aT
		a8 = aU
		bu = aV
		a9 = aW
		ba = aX
		goto j
	}
	aZ = aS
	a0 = aT
	a1 = aU
	a2 = aV
	a3 = aW
	a4 = aX
	a5 = aY
	goto y
z:
	fH = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fH {
		aS = aK
		aT = aL
		aU = aM
		aV = aN
		aW = aO
		aX = aQ
		aY = aR
		goto k
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fI
	if fI != 0 {
		aS = aK
		aT = aL
		aU = aM
		aV = aN
		aW = aO
		aX = aQ
		aY = aR
		goto k
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	aS = aK
	aT = aL
	aU = aM
	aV = aN
	aW = aO
	aX = aQ
	aY = aR
	goto k
l:
	if aH == 0 {
		aS = aC
		aT = aD
		aU = aE
		aV = aF
		aW = aG
		aX = aI
		aY = aJ
		goto k
	}
	aK = aC
	aL = aD
	aM = aE
	aN = aF
	aO = aG
	aP = aH
	aQ = aI
	aR = aJ
	goto z
m:
	fF = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fF {
		aC = ae
		aD = af
		aE = ag
		aF = ah
		aG = ai
		aH = aj
		aI = al
		aJ = am
		goto l
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fG
	if fG != 0 {
		aC = ae
		aD = af
		aE = ag
		aF = ah
		aG = ai
		aH = aj
		aI = al
		aJ = am
		goto l
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	aC = ae
	aD = af
	aE = ag
	aF = ah
	aG = ai
	aH = aj
	aI = al
	aJ = am
	goto l
O:
	if aB == 0 {
		goto A
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fD {
		goto A
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fE
	if fE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
A:
	if cf == 0 {
		aC = b9
		aD = ca
		aE = cb
		aF = cc
		aG = cd
		aH = ce
		aI = cg
		aJ = ch
		goto l
	}
	ae = b9
	af = ca
	ag = cb
	ah = cc
	ai = cd
	aj = ce
	ak = cf
	al = cg
	am = ch
	goto m
aV:
	gt = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[436])))
	gu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(gu)+72))
	if cA == 0 {
		goto a6
	}
	gv = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, c, cz)
	a = m.M
	u = gv
a7:
	if u != 0 {
		goto a8
	}
	G = 417
	goto b
a6:
	gw = m.Env.PyObject_GetAttr(m, c, cz)
	a = m.M
	u = gw
	goto a7
a8:
	gx = m.G18
	if u == gx {
		goto P
	}
	gy = m.G17
	if u == gy {
		goto P
	}
	gz = m.G5
	if u != gz {
		goto a9
	}
P:
	gA = m.G18
	cD = base.B2i32(u == gA)
ba:
	cE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cE {
		goto Q
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cF
	if cF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Q:
	if cD == 0 {
		goto bb
	}
	bm = 418
	gB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[442])))
	v = Fn8723(m, gC)
	a = m.M
	if v == 0 {
		G = bm
		goto b
	}
	gD = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[443])))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(gE)+72))
	if cH == 0 {
		goto bc
	}
	gF = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, bL, cG)
	a = m.M
	j = gF
bd:
	cI = 420
	bM = 0
	if j != 0 {
		goto be
	}
	O = 0
	ae = bM
	af = O
	ag = O
	ah = cI
	ai = O
	aj = O
	ak = v
	al = O
	am = O
	goto m
a:
	fB = m.G1
	Fn8736(m, fB+59852, q, fB+3760)
	a = m.M
	bb = p
	bc = 0
	bd = r
	be = f
	bf = s
	bg = t
	goto x
B:
	fA = 0
	p = e
	q = b7
	r = b8
	s = fA
	t = fA
	goto a
R:
	b7 = 427
	b8 = bT
	goto B
S:
	b6 = 0
	aZ = e
	a0 = b6
	a1 = f
	a2 = 427
	a3 = b6
	a4 = b6
	a5 = w
	goto y
C:
	p = k
	q = 434
	r = d
	s = g
	t = 0
	goto a
T:
	aZ = k
	a0 = d
	a1 = f
	a2 = 434
	a3 = g
	a4 = 0
	a5 = y
	goto y
U:
	fy = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fy {
		goto V
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fz
	if fz != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
V:
	b9 = fq
	ca = fr
	cb = fs
	cc = ft
	cd = fu
	ce = 0
	aB = fw
	cf = 0
	cg = fv
	ch = fx
	goto O
c:
	fq = W
	bt = X
	fr = Y
	fs = Z
	ft = aa
	fu = ab
	fv = ac
	fw = ad
	fx = 0
	goto U
a9:
	cB = 0
	cC = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if cB <= cC {
		cD = cC
		goto ba
	}
	ao = 0
	W = cB
	X = u
	Y = ao
	Z = ao
	aa = 417
	ab = ao
	ac = ao
	ad = ao
	goto c
bb:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c9 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c9 + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gp
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, g1, b+64, int32(-2147483646), int32(0))
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < da {
		goto W
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = db
	if db != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	if e != 0 {
		goto bg
	}
	G = 424
	goto b
bc:
	gG = m.Env.PyObject_GetAttr(m, bL, cG)
	a = m.M
	j = gG
	goto bd
be:
	bN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gH = m.G27
	if bN != gH {
		goto bh
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if cJ <= 1073741823 {
		goto bi
	}
	A = j
D:
	cM = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gV
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	gW = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(A)+16))
	P = Fn8908(m, b+64, 3, gW+141, cN<<25>>31+int32(uint32(cN)>>2)&7)
	a = m.M
	if P != 0 {
		goto bj
	}
	aq = 0
	ae = bM
	af = aq
	ag = aq
	ah = 419
	ai = aq
	aj = aq
	ak = v
	al = aq
	am = A
	goto m
X:
	if 1073741823 < bO {
		A = bo
		goto D
	}
	cL = bO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cL
	if cL != 0 {
		A = bo
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	A = bo
	goto D
bh:
	gI = m.G26
	if bN != gI {
		goto bk
	}
	gJ = m.G26
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+44))
	gL = m.T0[gK].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	bn = gL
Y:
	if bn != 0 {
		goto bl
	}
	ap = 0
	ae = bM
	af = ap
	ag = ap
	ah = cI
	ai = ap
	aj = j
	ak = v
	al = ap
	am = ap
	goto m
bi:
	cK = cJ + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cK
	bO = cK
	bo = j
	goto X
bk:
	gM = m.G10
	if bN == gM {
		gN = m.G10
		gO = *(*int32)(unsafe.Add(a, uint32(gN)+44))
		gP = m.T0[gO].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		bn = gP
		goto Y
	}
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[446])))
	gS = m.Env.PyObject_Format(m, j, gR)
	a = m.M
	bn = gS
	goto Y
bl:
	gT = *(*int32)(unsafe.Add(a, uint32(j)))
	bO = gT
	bo = bn
	goto X
bj:
	cO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cO {
		goto Z
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cP
	if cP != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Z:
	gX = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gY = m.G12
	if gX == gY {
		goto bm
	}
	cU = b + 104
	cV = -2147483647
	bp = 0
	Q = v
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	cW = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gZ
	C = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[448])))
	if C == 0 {
		c4 = P
		c5 = bp
		c6 = Q
		goto bo
	}
	cX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cX {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cX + 1
bp:
	ar = m.Env.PyObject_Vectorcall(m, Q, cU, cV, C)
	a = m.M
	Fn8704(m, bp)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cY {
		goto aa
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cZ
	if cZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aa:
	c0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c0 {
		goto ab
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c1
	if c1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ab:
	c2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c2 {
		goto ac
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c3
	if c3 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ac:
	if ar != 0 {
		goto bq
	}
	bR = 0
	c4 = bR
	c5 = bR
	c6 = bR
bo:
	R = 0
	b9 = R
	ca = R
	cb = R
	cc = 418
	cd = R
	ce = c4
	aB = c5
	cf = c6
	cg = R
	ch = R
	goto O
bm:
	bP = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < cQ {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cQ + 1
br:
	cR = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cR {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cR + 1
bs:
	cS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cS {
		goto ad
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cT
	if cT != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ad:
	cU = b + 100
	cV = 2
	bp = bQ
	Q = bP
	goto bn
bq:
	bS = 0
	Fn8771(m, ar, bS, bS, bS)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c7 {
		G = bm
		goto b
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c8
	if c8 != 0 {
		G = bm
		goto b
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	G = bm
	goto b
bg:
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dc {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dc + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bT = 0
	f = m.Env.PyObject_VectorcallMethod(m, g3, b+64, int32(-2147483646), bT)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dd {
		goto ae
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = de
	if de != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	if f == 0 {
		b7 = 425
		b8 = bT
		goto B
	}
	df = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[439])))
	bU = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[440])))
	g5 = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, g4, bU, g5)
	a = m.M
	if as == 0 {
		goto bu
	}
	dg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dg {
		w = as
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dg + 1
	w = as
af:
	dj = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[439])))
	bV = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[441])))
	ha = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, g9, bV, ha)
	a = m.M
	if at == 0 {
		goto bv
	}
	dk = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dk {
		D = at
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dk + 1
	D = at
ag:
	dn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dn {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dn + 1
bw:
	do = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	dp = 0
	au = m.Env.PyObject_VectorcallMethod(m, hf, b+64, int32(-2147483646), dp)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dq {
		goto ah
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dr
	if dr != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ah:
	if au != 0 {
		goto bx
	}
	ds = 0
	aK = e
	aL = ds
	aM = f
	aN = 427
	aO = ds
	aP = D
	aQ = dp
	aR = w
	goto z
bu:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh == 0 {
		goto by
	}
	g6 = m.G22
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = m.Env.PyErr_GivenExceptionMatches(m, dh, g7)
	a = m.M
	if g8 == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	di = Fn8739(m, bU)
	a = m.M
	if di == 0 {
		goto R
	}
	w = di
	goto af
bv:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto bz
	}
	hb = m.G22
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_GivenExceptionMatches(m, dl, hc)
	a = m.M
	if hd == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	dm = Fn8739(m, bV)
	a = m.M
	if dm == 0 {
		goto S
	}
	D = dm
	goto ag
bx:
	hg = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hh = m.G12
	if hg == hh {
		goto bA
	}
	S = 0
	dx = b + 68
	dy = -2147483646
	av = w
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	d = Fn8729(m, av, dx, dy)
	a = m.M
	if S == 0 {
		goto E
	}
	dz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dz {
		goto E
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dA
	if dA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
E:
	dB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dB {
		goto ai
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dC
	if dC != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ai:
	dD = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dD {
		goto aj
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dE
	if dE != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aj:
	dF = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dF {
		goto ak
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dG
	if dG != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ak:
	if d != 0 {
		goto bC
	}
	b7 = 427
	b8 = 0
	goto B
bA:
	bW = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < dt {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = dt + 1
bD:
	du = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < du {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = du + 1
bE:
	dv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dv {
		goto al
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dw
	if dw != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
al:
	S = bX
	dx = b + 64
	dy = 3
	av = bW
	goto bB
bC:
	hi = m.G5
	if d != hi {
		goto bF
	}
	h = e
	o = 0
F:
	eQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eQ {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eQ + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	eR = 0
	br = m.Env.PyObject_VectorcallMethod(m, h7, b+64, int32(-2147483646), eR)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eS {
		goto am
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eT
	if eT != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	h8 = m.G5
	if br != 0 {
		goto bH
	}
	p = h
	q = 437
	r = h8
	s = o
	t = eR
	goto a
bF:
	dH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dH {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dH + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bq = 0
	g = m.Env.PyObject_VectorcallMethod(m, hk, b+64, int32(-2147483646), bq)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dI {
		goto an
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dJ
	if dJ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	if g == 0 {
		p = e
		q = 429
		r = d
		s = 0
		t = bq
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+52))
	dM = *(*int32)(unsafe.Add(a, uint32(dK)+56))
	if dM == 0 {
		goto ao
	}
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	if dN == 0 {
		goto ao
	}
	hl = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, f, d)
	a = m.M
	n = hl
ap:
	dO = 430
	if n == 0 {
		p = e
		q = dO
		r = d
		s = g
		t = bq
		goto a
	}
	hp = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[453])))
	if n != dP {
		goto bJ
	}
	aw = 1
n:
	dT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dT {
		goto aq
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dU
	if dU != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aq:
	if aw == 0 {
		U = e
		V = d
		goto G
	}
	hv = m.G5
	if g == hv {
		U = e
		V = d
		goto G
	}
	hw = m.Env.PyObject_Size(m, e)
	a = m.M
	switch hw + 1 {
	case 0:
		p = e
		q = dO
		r = d
		s = g
		t = bq
		goto a
	default:
		U = e
		V = d
	case 2:
		goto bK
	}
G:
	h4 = m.G5
	eN = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < eN {
		goto bL
	}
	h5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h5))) = eN + 1
bL:
	eO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eO {
		h = U
		o = g
		goto F
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eP
	if eP != 0 {
		h = U
		o = g
		goto F
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	h = U
	o = g
	goto F
ao:
	if dL == 0 {
		goto bM
	}
	hm = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	if hm != 0 {
		hn = Fn8740(m, f, d)
		a = m.M
		n = hn
		goto ap
	}
bM:
	ho = Fn8741(m, f, d)
	a = m.M
	n = ho
	goto ap
bJ:
	dQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hq = m.G26
	if dQ != hq {
		goto bN
	}
	hr = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if hr&-6 != 8 {
		aw = 0
		goto n
	}
	hu = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aw = base.B2i32(hu == 1)
	goto n
bN:
	hs = m.G10
	if dQ == hs {
		iP = *(*float64)(unsafe.Add(a, uint32(n)+8))
		aw = base.F64_eq(iP, float64(1))
		goto n
	}
	dR = 0
	ht = m.Env.PyObject_RichCompare(m, n, dP, int32(2))
	a = m.M
	dS = Fn8889(m, ht)
	a = m.M
	if dR <= dS {
		aw = dS
		goto n
	}
	W = e
	X = n
	Y = d
	Z = f
	aa = 430
	ab = g
	ac = dR
	ad = 0
	goto c
bK:
	dV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dV {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dV + 1
bO:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bY
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	k = m.Env.PyObject_VectorcallMethod(m, hy, b+64, int32(-2147483647), bY)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dW {
		goto ar
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dX
	if dX != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ar:
	if k == 0 {
		p = e
		q = 432
		r = d
		s = g
		t = bY
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dY {
		goto as
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dZ
	if dZ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
as:
	d0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d0 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = d0 + 1
bP:
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+52))
	d3 = *(*int32)(unsafe.Add(a, uint32(d1)+56))
	if d3 == 0 {
		goto at
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	if d4 == 0 {
		goto at
	}
	hz = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, f, d)
	a = m.M
	i = hz
au:
	bZ = 433
	d5 = 0
	if i != 0 {
		goto bQ
	}
	W = k
	X = d
	Y = d
	Z = f
	aa = bZ
	ab = g
	ac = d5
	ad = 0
	goto c
at:
	if d2 == 0 {
		goto bR
	}
	hA = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	if hA != 0 {
		hB = Fn8740(m, f, d)
		a = m.M
		i = hB
		goto au
	}
bR:
	hC = Fn8741(m, f, d)
	a = m.M
	i = hC
	goto au
bQ:
	d6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hD = m.G26
	hE = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[453])))
	if d6 != hD {
		goto bS
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if b0&1 == 0 {
		goto bT
	}
	hF = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	x = hF
e:
	if x != 0 {
		goto bU
	}
	fq = k
	bt = d
	fr = d
	fs = f
	ft = bZ
	fu = g
	fv = d5
	fw = 0
	fx = i
	goto U
bV:
	ea = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if d8 != 0 {
		goto bW
	}
	eb = ea
bX:
	hO = m.Env.PyLong_FromLong(m, eb+-1)
	a = m.M
	x = hO
	goto e
bS:
	hL = m.G10
	if d6 != hL {
		goto bY
	}
	iQ = *(*float64)(unsafe.Add(a, uint32(i)+8))
	hM = m.Env.PyFloat_FromDouble(m, base.F64_add(iQ, float64(-1)))
	a = m.M
	x = hM
	goto e
bT:
	d8 = b0 & 2
	d9 = int32(uint32(b0) >> 3)
	if d9 == 1 {
		goto bV
	}
	if d9 != 2 {
		goto bZ
	}
	iN = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	iO = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	ga = iN<<30 | iO
	if d8 != 0 {
		goto b0
	}
	gb = ga
b1:
	hG = m.Env.PyLong_FromLongLong(m, gb+-1)
	a = m.M
	x = hG
	goto e
bZ:
	hH = m.G26
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+48))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+4))
	hK = m.T0[hJ].(func(*base.Module, int32, int32) int32)(m, i, d7)
	a = m.M
	x = hK
	goto e
b0:
	gb = 0 - ga
	goto b1
bY:
	hN = m.Env.PyNumber_InPlaceSubtract(m, i, d7)
	a = m.M
	x = hN
	goto e
bW:
	eb = 0 - ea
	goto bX
bU:
	ec = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ec {
		goto av
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ed
	if ed != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
av:
	ee = 0
	hP = m.Env.PyObject_SetItem(m, f, d, x)
	a = m.M
	if !(ee <= hP) {
		W = k
		X = d
		Y = d
		Z = f
		aa = bZ
		ab = g
		ac = ee
		ad = x
		goto c
	}
	ef = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ef {
		goto aw
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eg
	if eg != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aw:
	eh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eh {
		goto ax
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ei
	if ei != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ax:
	ej = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[439])))
	b1 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[440])))
	hR = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, hQ, b1, hR)
	a = m.M
	if ax == 0 {
		goto b2
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ek {
		y = ax
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ek + 1
	y = ax
ay:
	en = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[439])))
	b2 = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[441])))
	hW = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, hV, b2, hW)
	a = m.M
	if ay == 0 {
		goto b3
	}
	eo = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eo {
		E = ay
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = eo + 1
	E = ay
az:
	er = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < er {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = er + 1
b4:
	es = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	et = 0
	az = m.Env.PyObject_VectorcallMethod(m, h1, b+64, int32(-2147483646), et)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eu {
		goto aA
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ev
	if ev != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aA:
	if az != 0 {
		goto b5
	}
	aK = k
	aL = d
	aM = f
	aN = 434
	aO = g
	aP = E
	aQ = et
	aR = y
	goto z
b2:
	el = m.Env.PyErr_Occurred(m)
	a = m.M
	if el == 0 {
		goto b6
	}
	hS = m.G22
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = m.Env.PyErr_GivenExceptionMatches(m, el, hT)
	a = m.M
	if hU == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b6:
	em = Fn8739(m, b1)
	a = m.M
	if em == 0 {
		goto C
	}
	y = em
	goto ay
b3:
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep == 0 {
		goto b7
	}
	hX = m.G22
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = m.Env.PyErr_GivenExceptionMatches(m, ep, hY)
	a = m.M
	if hZ == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	eq = Fn8739(m, b2)
	a = m.M
	if eq == 0 {
		goto T
	}
	E = eq
	goto az
b5:
	h2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h3 = m.G12
	if h2 == h3 {
		goto b8
	}
	T = 0
	eA = -2147483646
	eB = b + 68
	aA = y
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	eC = Fn8729(m, aA, eB, eA)
	a = m.M
	if T == 0 {
		goto H
	}
	eD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eD {
		goto H
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eE
	if eE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
H:
	eF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eF {
		goto aB
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eG
	if eG != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aB:
	eH = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eH {
		goto aC
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eI
	if eI != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aC:
	eJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eJ {
		goto aD
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eK
	if eK != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aD:
	if eC == 0 {
		goto C
	}
	eL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eL {
		goto aE
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eM
	if eM != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aE:
	U = k
	V = eC
	goto G
b8:
	b3 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ew {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = ew + 1
ca:
	ex = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ex {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = ex + 1
cb:
	ey = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ey {
		goto aF
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ez
	if ez != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aF:
	T = b4
	eA = 3
	eB = b + 64
	aA = b3
	goto b9
bH:
	eU = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < eU {
		goto aG
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = eV
	if eV != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aG:
	eW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eW {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eW + 1
cc:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b5
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	l = m.Env.PyObject_VectorcallMethod(m, ia, b+64, int32(-2147483647), b5)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eX {
		goto aH
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eY
	if eY != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aH:
	ib = m.G5
	if l == 0 {
		p = h
		q = 438
		r = ib
		s = o
		t = b5
		goto a
	}
	ic = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[456])))
	id = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(id)+72))
	if e0 == 0 {
		goto cd
	}
	ie = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, c, eZ)
	a = m.M
	z = ie
ce:
	ih = m.G5
	if z != 0 {
		goto cf
	}
	p = h
	q = 440
	r = ih
	s = o
	t = l
	goto a
cd:
	ig = m.Env.PyObject_GetAttr(m, c, eZ)
	a = m.M
	z = ig
	goto ce
cf:
	ii = m.G18
	if z == ii {
		goto aI
	}
	ij = m.G17
	if z == ij {
		goto aI
	}
	ik = m.G5
	if z != ik {
		goto cg
	}
aI:
	il = m.G18
	e3 = base.B2i32(z == il)
ch:
	e4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < e4 {
		goto aJ
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = e5
	if e5 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aJ:
	if e3 == 0 {
		goto o
	}
	in = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[456])))
	io = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(io)+72))
	if e7 == 0 {
		goto ci
	}
	ip = m.T0[e7].(func(*base.Module, int32, int32) int32)(m, c, e6)
	a = m.M
	F = ip
cj:
	ir = m.G5
	if F != 0 {
		goto ck
	}
	p = h
	q = 441
	r = ir
	s = o
	t = l
	goto a
cg:
	e1 = 0
	e2 = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	im = m.G5
	if e1 <= e2 {
		e3 = e2
		goto ch
	}
	W = h
	X = z
	Y = im
	Z = f
	aa = 440
	ab = o
	ac = l
	ad = e1
	goto c
o:
	fb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fb {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fb + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[457])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	bs = m.Env.PyObject_VectorcallMethod(m, ix, b+64, int32(-2147483646), int32(0))
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fc {
		goto aK
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fd
	if fd != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aK:
	iy = m.G5
	if bs != 0 {
		goto cm
	}
	p = h
	q = 443
	r = iy
	s = o
	t = l
	goto a
ci:
	iq = m.Env.PyObject_GetAttr(m, c, e6)
	a = m.M
	F = iq
	goto cj
ck:
	e8 = 0
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[458])))
	iu = m.Env.PyObject_SetItem(m, h, it, F)
	a = m.M
	iv = m.G5
	if !(e8 <= iu) {
		W = h
		X = F
		Y = iv
		Z = f
		aa = 441
		ab = o
		ac = l
		ad = e8
		goto c
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e9 {
		goto o
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fa
	if fa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto o
cm:
	fe = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fe {
		goto aL
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ff
	if ff != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aL:
	iz = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[436])))
	iA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(iA)+76))
	if fh == 0 {
		goto cn
	}
	iB = m.G18
	iC = m.T0[fh].(func(*base.Module, int32, int32, int32) int32)(m, c, fg, iB)
	a = m.M
	fi = iC
co:
	iF = m.G5
	if 0 <= fi {
		goto cp
	}
	fo = 449
	fp = iF
cq:
	p = bs
	q = fo
	r = fp
	s = o
	t = l
	goto a
cn:
	iD = m.G18
	iE = m.Env.PyObject_SetAttr(m, c, fg, iD)
	a = m.M
	fi = iE
	goto co
cp:
	fj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fj {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fj + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	fk = m.Env.PyObject_VectorcallMethod(m, iH, b+64, int32(-2147483646), int32(0))
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fl {
		goto aM
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fm
	if fm != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aM:
	fn = m.G5
	if fk != 0 {
		bb = bs
		bc = fk
		bd = fn
		be = f
		bf = o
		bg = l
		goto x
	}
	fo = 450
	fp = fn
	goto cq
}
func Fn9799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, aa, b, ab, q, r, w, ac, ad, d, l, ae, af, ag, n, x int32
	var g, y, ah, s, ai, h, z, o, aj, ak, al, A, B, C, am, an int32
	var ao, D, c, ap, E, aq, F, ar, as, e, at, au, t, u, G, H int32
	var I, J, f, i, K, L, N, O, P, Q, R, S, T, U, V, W int32
	var j, p, X, Y, Z, k int32
	var av int64
	_, _ = ag, al
	v = 0
	aa = m.G0
	b = aa - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	ab = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	if l3 == v {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 5249
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 124857
	aj = m.G15
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, o+124398, b)
	a = m.M
a:
	Z = m.G1
	Fn9626(m, Z+5188, 1898, Z+2429)
	a = m.M
	k = 0
c:
	m.G0 = b + 64
	return k
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if p == 0 {
		k = j
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		k = j
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = j
	goto c
b:
	W = m.G1
	Fn9626(m, W+5188, 1899, W+2429)
	a = m.M
	j = 0
	goto i
d:
	ap = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[463])))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if F == 0 {
		goto o
	}
	ar = m.T0[F].(func(*base.Module, int32, int32) int32)(m, g, E)
	a = m.M
	e = ar
p:
	if e == 0 {
		goto q
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = m.G12
	if at == au {
		goto r
	}
	f = 0
	i = c
	K = b + 60
	L = -2147483647
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	N = Fn9612(m, i, K, L)
	a = m.M
	if f == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if N == 0 {
		goto b
	}
	j = N
	goto i
t:
	C = m.Env.PyErr_Occurred(m)
	a = m.M
	if C == 0 {
		goto u
	}
	am = m.G22
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_GivenExceptionMatches(m, C, an)
	a = m.M
	if ao == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	D = Fn9629(m, s)
	a = m.M
	if D == 0 {
		goto b
	}
	c = D
	goto d
v:
	if d == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
f:
	y = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[461])))
	s = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[462])))
	ai = *(*int32)(unsafe.Add(a, uint32(s)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ah, s, ai)
	a = m.M
	if h == 0 {
		goto t
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		c = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = z + 1
	c = h
	goto d
g:
	if l2 != 1 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < x {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = x + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	g = n
	goto f
h:
	ac = m.G1
	ad = Fn9730(m, l3, l1+l2<<2, b+56, b+52, l2, q, ac+5249)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ad < 0 {
		goto v
	}
	if l2 != 0 {
		g = d
		goto f
	}
	if d != 0 {
		g = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 5249
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 124857
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, l+124398, b+32)
	a = m.M
	goto a
m:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < w {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = w + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	goto h
o:
	as = m.Env.PyObject_GetAttr(m, g, E)
	a = m.M
	e = as
	goto p
q:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
r:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
y:
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
z:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto l
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	f = u
	i = t
	K = b + 56
	L = 2
	goto s
}
func Fn11131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fw, b, bU, fx, aO, bV, bk, bW, bl, bX, bm, fy, fz, bn, bY, bo int32
	var bZ, aP, fA, fB, fC, bp, fD, fE, b0, bq, br, b1, fF, b2, b3, bs int32
	var aa, ab, fG, fH, fI, fJ, b4, n, o, b5, fK, b6, fL, b7, fM, fN int32
	var ac, aQ, fO, fP, c, b8, b9, ca, cb, bt, cc, cd, fQ, fR, l, ce int32
	var cf, fS, fT, fU, fV, cg, ch, ci, J, cj, fW, ck, fX, cl, fY, fZ int32
	var z, f0, cm, f1, cn, f2, f3, q, bu, co, cp, cq, cr, f4, f5, cs int32
	var E, ct, bv, cu, cv, cw, am, bw, d, f6, f7, cx, f8, cy, f9, ga int32
	var r, gb, gc, gd, ge, gf, cz, cA, bx, gg, cB, aR, cC, gh, gi, gj int32
	var gk, cD, gl, gm, gn, cE, cF, gp, gq, F, gr, gs, by, bz, cG, cH int32
	var cI, cJ, an, bA, cK, cL, v, cM, cN, ao, gt, gu, gv, gw, cO, cP int32
	var cQ, cR, cS, cT, gx, cU, aS, gy, gz, gA, cV, s, aT, gB, gC, ad int32
	var cW, aU, p, cX, cY, bB, gD, cZ, c0, gE, gF, gG, gH, gI, gJ, gK int32
	var gL, gM, gN, gO, aV, c1, gP, bC, aW, c2, w, bD, gQ, gR, gS, c3 int32
	var gT, gU, c4, c5, c6, c7, c8, ap, c9, da, db, dc, dd, gV, gW, aq int32
	var de, df, dg, aX, dh, di, dj, bE, dk, dl, dm, dn, gX, bF, gY, ar int32
	var do, dp, gZ, g0, g1, g2, g3, dq, A, g4, dr, g5, ds, g6, g7, B int32
	var g8, dt, du, g9, ha, bG, bH, dv, dw, dx, dy, as, ae, dz, dA, hb int32
	var hc, hd, he, aY, dB, dC, dD, dE, hf, dF, dG, hg, dH, hh, dI, hi int32
	var hj, e, hk, hl, dJ, hm, dK, hn, ho, f, af, ag, dL, hp, aZ, hq int32
	var hr, hs, dM, ht, dN, dO, hu, hv, hw, hx, dP, dQ, hy, dR, dS, hz int32
	var dT, hA, dU, hB, dV, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, bI int32
	var hM, dW, hN, dX, dY, dZ, hO, d0, d1, hP, hQ, d2, hR, d3, d4, hS int32
	var hT, d5, hU, d6, d7, d8, hV, hW, d9, ea, hX, eb, hY, ec, hZ, ed int32
	var h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, x, a0, ia, a1, bJ, a2 int32
	var ee, t, ef, eg, ib, eh, ah, ei, ic, id, ej, ek, g, ie, el, ig int32
	var em, ih, ii, u, ij, ik, il, im, en, eo, ep, eq, er, es, a3, et int32
	var in, eu, ev, K, io, ip, ew, ex, ey, ez, L, eA, iq, at, ir, is int32
	var it, iu, iv, au, eB, eC, iw, ix, a4, eD, eE, eF, eG, av, a5, eH int32
	var bK, eI, eJ, eK, eL, C, iy, eM, iz, eN, iA, iB, D, iC, eO, iD int32
	var eP, iE, iF, N, eQ, eR, eS, iG, iH, iI, eT, eU, eV, eW, eX, G int32
	var y, H, I, eY, eZ, a6, a7, a8, O, P, Q, R, S, T, e0, e1 int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, bL, bM, bN, bO, bP int32
	var bQ, a9, e2, e3, U, V, W, X, Y, Z, e4, e5, aH, aI, aJ, aK int32
	var aL, ba, bb, bc, bd, be, e6, e7, e8, e9, fa, fb, fc, fd, h, i int32
	var j, k, fe, ai, aj, ak, al, ff, fg, fh, fi, fj, fk, bf, fl, fm int32
	var bg, fn, fo, aM, bh, iJ, iK, iL, bi, fp, fq, bj, fr, fs, ft, aN int32
	var iM, bR int64
	var iN, iO, fu, bS, iP, fv, bT, iQ float64
	_, _, _, _, _ = fC, hK, h8, io, iL
	fw = m.G0
	b = fw - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	bU = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[464])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fx
	iM = *(*int64)(unsafe.Add(a, uint32(bU)+uint32(_consts[465])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iM
	if l3 == 0 {
		goto L
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO < 0 {
		goto j
	}
	if aO == 0 {
		goto L
	}
	bV = l1 + l2<<2
	switch l2 {
	case 0:
		goto aF
	case 1:
		goto M
	case 2:
		goto aG
	default:
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP + 70148
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aP + 27538
	fA = m.G15
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_Format(m, fB, aP+124398, b+32)
	a = m.M
k:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bj == 0 {
		goto s
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fr {
		goto s
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fs
	if fs != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
s:
	ft = m.G1
	Fn11015(m, ft+70116, 93, ft+2158)
	a = m.M
	aN = 0
l:
	m.G0 = b + 144
	return aN
j:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bi == 0 {
		goto k
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fp {
		goto k
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fq
	if fq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	goto k
f:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh + 70148
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bh + 27538
	iJ = m.G15
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = m.Env.PyErr_Format(m, iK, bh+124398, b+64)
	a = m.M
	goto j
aI:
	aM = aa + 2
	goto f
aJ:
	aM = aa + 3
	goto f
m:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b5 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = b5 + 1
aK:
	fK = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[466])))
	fL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(fL)+72))
	if b7 == 0 {
		goto aL
	}
	fM = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, n, b6)
	a = m.M
	ac = fM
aM:
	if ac != 0 {
		goto aN
	}
	aQ = 0
	O = aQ
	P = o
	Q = aQ
	R = 96
	S = aQ
	T = aQ
n:
	e0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e0 {
		aw = O
		ax = Q
		ay = R
		az = S
		aA = T
		goto t
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e1
	if e1 != 0 {
		aw = O
		ax = Q
		ay = R
		az = S
		aA = T
		goto t
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	aw = O
	ax = Q
	ay = R
	az = S
	aA = T
t:
	if az != 0 {
		goto aO
	}
	h = aw
	i = aA
	j = ax
	k = ay
a:
	fe = m.G1
	Fn11015(m, fe+70116, k, fe+2158)
	a = m.M
	ai = h
	aj = i
	ak = 0
	al = j
N:
	if al == 0 {
		goto u
	}
	ff = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ff {
		goto u
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fg
	if fg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
u:
	if ai == 0 {
		goto v
	}
	fh = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fh {
		goto v
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fi
	if fi != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
v:
	if aj == 0 {
		goto w
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fj {
		goto w
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fk
	if fk != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
w:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bf == 0 {
		goto x
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fl {
		goto x
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fm
	if fm != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
x:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bg == 0 {
		aN = ak
		goto l
	}
	fn = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fn {
		aN = ak
		goto l
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fo
	if fo != 0 {
		aN = ak
		goto l
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aN = ak
	goto l
O:
	b0 = (2 - l2) & 3
	if b0 == 0 {
		bs = l2
		goto aP
	}
	bq = l2
	br = b + 96 + l2<<2
	b1 = b0
aQ:
	fF = *(*int32)(unsafe.Add(a, uint32(br)))
	if fF == 0 {
		aM = bq
		goto f
	}
	b2 = bq + 1
	b3 = b1 + -1
	if b3 != 0 {
		bq = b2
		br = br + 4
		b1 = b3
		goto aQ
	}
	bs = b2
aP:
	if uint32(l2+1) < 3 {
		goto m
	}
	aa = bs
	ab = b + 96 + bs<<2
aR:
	fG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if fG == 0 {
		aM = aa
		goto f
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if fH != 0 {
		goto aS
	}
	aM = aa + 1
	goto f
aF:
	bp = 0
	fD = m.G1
	fE = Fn11120(m, l3, bV, b+112, bp, b+96, l2, aO, fD+70148, bp)
	a = m.M
	if fE < bp {
		goto j
	}
	goto O
L:
	if l2 != 2 {
		goto aH
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bY {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = bY + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bZ {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = bZ + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bo
	goto m
M:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bX {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = bX + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bl
	bm = 0
	fy = m.G1
	fz = Fn11120(m, l3, bV, b+112, bm, b+96, l2, aO, fy+70148, bm)
	a = m.M
	if fz < bm {
		goto j
	}
	if 1 < uint32(l2) {
		goto m
	}
	goto O
aG:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bW {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = bW + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bk
	goto M
aS:
	fI = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if fI == 0 {
		goto aI
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	if fJ == 0 {
		goto aJ
	}
	b4 = aa + 4
	if b4 != 2 {
		aa = b4
		ab = ab + 16
		goto aR
	}
	goto m
aL:
	fN = m.Env.PyObject_GetAttr(m, n, b6)
	a = m.M
	ac = fN
	goto aM
P:
	fd = 0
	h = c
	i = fd
	j = fd
	k = 98
	goto a
Q:
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
	h = e8
	i = e9
	j = fa
	k = fc
	goto a
R:
	e6 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < e6 {
		h = ba
		i = bb
		j = bc
		k = be
		goto a
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = e7
	if e7 != 0 {
		h = ba
		i = bb
		j = bc
		k = be
		goto a
	}
	e8 = ba
	e9 = bb
	fa = bc
	fb = bd
	fc = be
	goto Q
o:
	if aK == 0 {
		h = aH
		i = aI
		j = aJ
		k = aL
		goto a
	}
	ba = aH
	bb = aI
	bc = aJ
	bd = aK
	be = aL
	goto R
g:
	e4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e4 {
		aH = U
		aI = V
		aJ = W
		aK = Y
		aL = Z
		goto o
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e5
	if e5 != 0 {
		aH = U
		aI = V
		aJ = W
		aK = Y
		aL = Z
		goto o
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	aH = U
	aI = V
	aJ = W
	aK = Y
	aL = Z
	goto o
S:
	e2 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e2 {
		goto T
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = e3
	if e3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
T:
	if bO == 0 {
		aH = bL
		aI = bM
		aJ = bN
		aK = bP
		aL = bQ
		goto o
	}
	U = bL
	V = bM
	W = bN
	X = bO
	Y = bP
	Z = bQ
	goto g
h:
	bL = aB
	bM = aC
	bN = aD
	bO = 0
	bP = aE
	bQ = aF
	a9 = aG
	goto S
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ac
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	c = m.Env.PyObject_VectorcallMethod(m, fP, b+112, int32(-2147483646), int32(0))
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b8 {
		goto U
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b9
	if b9 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	ca = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ca {
		goto V
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cb
	if cb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
V:
	if c == 0 {
		bt = 0
		h = bt
		i = bt
		j = bt
		k = 96
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cc + 1
aX:
	cd = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[468])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	l = m.Env.PyObject_VectorcallMethod(m, fR, b+112, int32(-2147483646), int32(0))
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto W
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cf
	if cf != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	if l == 0 {
		goto P
	}
	fS = m.G18
	if l == fS {
		goto X
	}
	fT = m.G17
	if l == fT {
		goto X
	}
	fU = m.G5
	if l != fU {
		goto aY
	}
X:
	fV = m.G18
	ci = base.B2i32(l == fV)
aZ:
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if ci != 0 {
		goto a0
	}
	if 1073741823 < J {
		goto Y
	}
	cj = J + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cj
	if cj != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	fW = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[470])))
	fX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if cl == 0 {
		goto a1
	}
	fY = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, n, ck)
	a = m.M
	z = fY
a2:
	if z == 0 {
		goto P
	}
	f0 = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[471])))
	f1 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(f1)+72))
	if cn == 0 {
		goto a3
	}
	f2 = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, z, cm)
	a = m.M
	q = f2
a4:
	if q != 0 {
		goto a5
	}
	bu = 0
	U = c
	V = bu
	W = bu
	X = z
	Y = bu
	Z = 98
	goto g
aY:
	cg = 0
	ch = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if cg <= ch {
		ci = ch
		goto aZ
	}
	aw = c
	ax = 0
	ay = 98
	az = l
	aA = cg
	goto t
d:
	f6 = m.G5
	if d != f6 {
		goto a6
	}
	f7 = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[472])))
	f8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(f8)+72))
	if cy == 0 {
		goto a7
	}
	f9 = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, n, cx)
	a = m.M
	r = f9
a8:
	gb = m.G5
	if r != 0 {
		goto a9
	}
	h = c
	i = gb
	j = 0
	k = 100
	goto a
Z:
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	d = bw
	goto d
a3:
	f3 = m.Env.PyObject_GetAttr(m, z, cm)
	a = m.M
	q = f3
	goto a4
a0:
	if 1073741823 < J {
		d = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = J + 1
	if J == 1073741823 {
		d = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	if J == 0 {
		bw = l
		goto Z
	}
	d = l
	goto d
a1:
	fZ = m.Env.PyObject_GetAttr(m, n, ck)
	a = m.M
	z = fZ
	goto a2
a5:
	co = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < co {
		goto aa
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cp
	if cp != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aa:
	cq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cq {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cq + 1
ba:
	cr = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[468])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	cs = 0
	E = m.Env.PyObject_VectorcallMethod(m, f5, b+112, int32(-2147483646), cs)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ct {
		goto y
	}
	bv = ct + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bv
	if bv != 0 {
		cv = bv
		goto bb
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cu {
		goto y
	}
	cv = cu
bb:
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cw
	if cw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	if E == 0 {
		h = c
		i = 0
		j = cs
		k = 98
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < am {
		d = E
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = am + 1
	if am == 1073741823 {
		d = E
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = am
	if am != 0 {
		d = E
		goto d
	}
	bw = E
	goto Z
z:
	if a7 != 0 {
		goto bc
	}
	h = c
	i = d
	j = a6
	k = a8
	goto a
b:
	eY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eY {
		goto ab
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eZ
	if eZ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	a6 = G
	a7 = H
	a8 = I
	goto z
e:
	ie = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[473])))
	ig = *(*int32)(unsafe.Add(a, uint32(o)+4))
	em = *(*int32)(unsafe.Add(a, uint32(ig)+72))
	if em == 0 {
		goto bd
	}
	ih = m.T0[em].(func(*base.Module, int32, int32) int32)(m, o, el)
	a = m.M
	u = ih
be:
	if u != 0 {
		goto bf
	}
	h = c
	i = d
	j = g
	k = 117
	goto a
ac:
	dl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dl {
		goto ad
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dm
	if dm != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	if dk == 0 {
		goto p
	}
	dn = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[474])))
	bF = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[475])))
	gY = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, gX, bF, gY)
	a = m.M
	if ar == 0 {
		goto bg
	}
	do = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < do {
		A = ar
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = do + 1
	A = ar
ae:
	g4 = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[476])))
	g5 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	if ds == 0 {
		goto bh
	}
	g6 = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, A, dr)
	a = m.M
	B = g6
bi:
	g8 = m.G5
	if B != 0 {
		goto bj
	}
	ba = c
	bb = g8
	bc = 0
	bd = A
	be = 101
	goto R
a6:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+87)))
	if gg&16 == 0 {
		goto bk
	}
	cB = 0
	aR = m.Env.PySet_New(m, cB)
	a = m.M
	if aR != 0 {
		goto bl
	}
	h = c
	i = d
	j = cB
	k = 109
	goto a
a7:
	ga = m.Env.PyObject_GetAttr(m, n, cx)
	a = m.M
	r = ga
	goto a8
a9:
	gc = m.G18
	if r == gc {
		goto af
	}
	gd = m.G17
	if r == gd {
		goto af
	}
	ge = m.G5
	if r != ge {
		goto bm
	}
af:
	gf = m.G18
	dk = base.B2i32(r == gf)
	goto ac
bm:
	cz = 0
	cA = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if cz <= cA {
		dk = cA
		goto ac
	}
	G = cz
	y = r
	H = 0
	I = 100
	goto b
bk:
	gi = m.G55
	if bx == gi {
		goto A
	}
	gj = m.G55
	gk = m.Env.PyType_IsSubtype(m, bx, gj)
	a = m.M
	if gk != 0 {
		goto A
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gl = m.G48
	if cD == gl {
		goto A
	}
	gm = m.G48
	gn = m.Env.PyType_IsSubtype(m, cD, gm)
	a = m.M
	if gn == 0 {
		goto bn
	}
A:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cE + 1
	g = d
	goto e
bl:
	cC = 0
	gh = m.Env.PySet_Add(m, aR, d)
	a = m.M
	if cC <= gh {
		g = aR
		goto e
	}
	O = c
	P = aR
	Q = 0
	R = 109
	S = cC
	T = d
	goto n
bn:
	cF = 112
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[477])))
	F = Fn11004(m, gq)
	a = m.M
	if F == 0 {
		h = c
		i = d
		j = 0
		k = cF
		goto a
	}
	gr = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gs = m.G12
	if gr == gs {
		goto bo
	}
	an = F
	bA = 0
	cK = b + 116
	cL = -2147483647
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bA
	v = Fn11003(m, an, cK, cL)
	a = m.M
	Fn10989(m, bA)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cM {
		goto ag
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cN
	if cN != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ag:
	ao = 0
	if v == ao {
		h = c
		i = d
		j = ao
		k = cF
		goto a
	}
	gt = m.G18
	if v == gt {
		goto ah
	}
	gu = m.G17
	if v == gu {
		goto ah
	}
	gv = m.G5
	if v != gv {
		goto bq
	}
ah:
	gw = m.G18
	cQ = base.B2i32(v == gw)
br:
	cR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cR {
		goto ai
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cS
	if cS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ai:
	if cQ == 0 {
		goto bs
	}
	cT = m.Env.PySequence_List(m, d)
	a = m.M
	if cT != 0 {
		g = cT
		goto e
	}
	h = c
	i = d
	j = ao
	k = 113
	goto a
bo:
	by = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cG {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cG + 1
bt:
	cH = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cH {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cH + 1
bu:
	cI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cI {
		goto aj
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cJ
	if cJ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aj:
	an = by
	bA = bz
	cK = b + 112
	cL = 2
	goto bp
bq:
	cO = 0
	cP = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if cO <= cP {
		cQ = cP
		goto br
	}
	a6 = cO
	a7 = v
	a8 = 112
	goto z
bs:
	gx = m.G1
	cU = 115
	aS = m.Env.PyObject_Repr(m, d)
	a = m.M
	if aS == 0 {
		h = c
		i = d
		j = ao
		k = cU
		goto a
	}
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[478])))
	gz = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	gA = m.G27
	if gz == gA {
		s = aS
		goto bv
	}
	cV = Fn11132(m, aS, gy)
	a = m.M
	if cV == 0 {
		h = c
		i = d
		j = ao
		k = cU
		goto a
	}
	s = cV
bv:
	aT = 115
	gB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[479])))
	ad = Fn11004(m, gC)
	a = m.M
	if ad == 0 {
		cW = 0
		aB = c
		aC = d
		aD = cW
		aE = cW
		aF = aT
		aG = s
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aU
	p = Fn11003(m, ad, b+116, -2147483647)
	a = m.M
	if p == aU {
		aB = c
		aC = d
		aD = aU
		aE = ad
		aF = aT
		aG = s
		goto h
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cX {
		goto ak
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cY
	if cY != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ak:
	bB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gD = m.G27
	if bB != gD {
		goto bw
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if cZ <= 1073741823 {
		goto bx
	}
	w = p
B:
	bD = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[482])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gS
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	c3 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = w
	gT = *(*int32)(unsafe.Add(a, uint32(s)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	c5 = 25
	c6 = 31
	c7 = 2
	c8 = 7
	ap = Fn11133(m, b+112, 5, gT+gU+53, c4<<(uint(c5)%32)>>(uint(c6)%32)+int32(uint32(c4)>>(uint(c7)%32))&c8|(c3<<(uint(c5)%32)>>(uint(c6)%32)+int32(uint32(c3)>>(uint(c7)%32))&c8))
	a = m.M
	if ap == 0 {
		aB = c
		aC = d
		aD = aU
		aE = w
		aF = aT
		aG = s
		goto h
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c9 {
		goto al
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = da
	if da != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
al:
	db = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < db {
		goto am
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dc
	if dc != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
am:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap
	gV = m.G15
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	aq = Fn11003(m, gW, b+108, -2147483647)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < de {
		goto an
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = df
	if df != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
an:
	dg = 115
	if aq == 0 {
		h = c
		i = d
		j = dd
		k = dg
		goto a
	}
	aX = 0
	Fn11050(m, aq, aX, aX, aX)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dh {
		h = c
		i = d
		j = aX
		k = dg
		goto a
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = di
	dj = 115
	bE = 0
	if di == bE {
		e8 = c
		e9 = d
		fa = bE
		fb = aq
		fc = dj
		goto Q
	}
	h = c
	i = d
	j = bE
	k = dj
	goto a
ao:
	if 1073741823 < bC {
		w = aW
		goto B
	}
	c2 = bC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c2
	if c2 != 0 {
		w = aW
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	w = aW
	goto B
bw:
	gE = m.G26
	if bB != gE {
		goto by
	}
	gF = m.G26
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+44))
	gH = m.T0[gG].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	aV = gH
ap:
	if aV != 0 {
		goto bz
	}
	c1 = 0
	bL = c
	bM = d
	bN = c1
	bO = p
	bP = c1
	bQ = aT
	a9 = s
	goto S
bx:
	c0 = cZ + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = c0
	bC = c0
	aW = p
	goto ao
by:
	gI = m.G10
	if bB == gI {
		gJ = m.G10
		gK = *(*int32)(unsafe.Add(a, uint32(gJ)+44))
		gL = m.T0[gK].(func(*base.Module, int32) int32)(m, p)
		a = m.M
		aV = gL
		goto ap
	}
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[478])))
	gO = m.Env.PyObject_Format(m, p, gN)
	a = m.M
	aV = gO
	goto ap
bz:
	gP = *(*int32)(unsafe.Add(a, uint32(p)))
	bC = gP
	aW = aV
	goto ao
p:
	hg = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[483])))
	hh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if dI == 0 {
		goto bA
	}
	hi = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, o, dH)
	a = m.M
	e = hi
bB:
	hk = m.G5
	if e != 0 {
		goto bC
	}
	h = c
	i = hk
	j = 0
	k = 107
	goto a
bg:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto aq
	}
	gZ = m.G22
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.G5
	g2 = m.Env.PyErr_GivenExceptionMatches(m, dp, g0)
	a = m.M
	if g2 != 0 {
		goto bD
	}
	h = c
	i = g1
	j = 0
	k = 101
	goto a
aq:
	g3 = m.G5
	dq = Fn11018(m, bF)
	a = m.M
	if dq != 0 {
		A = dq
		goto ae
	}
	h = c
	i = g3
	j = 0
	k = 101
	goto a
bD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
bh:
	g7 = m.Env.PyObject_GetAttr(m, A, dr)
	a = m.M
	B = g7
	goto bi
bj:
	dt = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dt {
		goto ar
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = du
	if du != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ar:
	g9 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ha = m.G12
	if g9 == ha {
		goto bE
	}
	as = B
	ae = 0
	dz = b + 116
	dA = -2147483646
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
	hb = m.G72
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hc
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[484])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = he
	aY = Fn11003(m, as, dz, dA)
	a = m.M
	if ae == 0 {
		goto C
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dB {
		goto C
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dC
	if dC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
C:
	dD = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dD {
		goto as
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dE
	if dE != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
as:
	hf = m.G5
	if aY != 0 {
		goto bG
	}
	h = c
	i = hf
	j = 0
	k = 101
	goto a
bE:
	bG = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dv {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dv + 1
bH:
	dw = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dw {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dw + 1
bI:
	dx = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dx {
		goto at
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dy
	if dy != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
at:
	as = bG
	ae = bH
	dz = b + 112
	dA = 3
	goto bF
bG:
	dF = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dF {
		goto p
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = dG
	if dG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	goto p
bA:
	hj = m.Env.PyObject_GetAttr(m, o, dH)
	a = m.M
	e = hj
	goto bB
bC:
	hl = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[466])))
	hm = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(hm)+72))
	if dK == 0 {
		goto bJ
	}
	hn = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, n, dJ)
	a = m.M
	f = hn
bK:
	af = 107
	ag = 0
	if f != 0 {
		goto bL
	}
	G = ag
	y = e
	H = 0
	I = af
	goto b
bJ:
	ho = m.Env.PyObject_GetAttr(m, n, dJ)
	a = m.M
	f = ho
	goto bK
bL:
	dL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hp = m.G10
	if dL != hp {
		goto bM
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hq = m.G10
	if aZ != hq {
		goto bN
	}
	iN = *(*float64)(unsafe.Add(a, uint32(f)+8))
	iO = *(*float64)(unsafe.Add(a, uint32(e)+8))
	hr = m.Env.PyFloat_FromDouble(m, base.F64_add(iN, iO))
	a = m.M
	x = hr
c:
	if x == 0 {
		G = ag
		y = e
		H = f
		I = af
		goto b
	}
	a0 = x
D:
	ia = *(*int32)(unsafe.Add(a, uint32(e)))
	bJ = ia
	a2 = a0
bO:
	if 1073741823 < bJ {
		t = a2
		goto i
	}
	ee = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ee
	if ee != 0 {
		t = a2
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	t = a2
i:
	ef = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ef {
		goto au
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eg
	if eg != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
au:
	ib = m.G5
	eh = 0
	ah = m.Env.PySet_New(m, eh)
	a = m.M
	if ah != 0 {
		goto bP
	}
	aB = c
	aC = ib
	aD = eh
	aE = 0
	aF = 107
	aG = t
	goto h
E:
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	bJ = a1
	a2 = e
	goto bO
bM:
	hL = m.G26
	if dL != hL {
		goto bQ
	}
	bI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hM = m.G26
	if bI != hM {
		goto bR
	}
	dW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(dW) {
		goto bS
	}
	hN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dX = hN * (1 - dW&3)
	if dX != 0 {
		goto bT
	}
	dY = *(*int32)(unsafe.Add(a, uint32(f)))
	if dY < 1073741824 {
		d8 = dY
		goto av
	}
	a0 = f
	goto D
bN:
	hs = m.G26
	if aZ != hs {
		goto bU
	}
	dM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(dM) {
		goto bV
	}
	ht = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dN = ht * (1 - dM&3)
	if dN != 0 {
		goto bW
	}
	dO = *(*int32)(unsafe.Add(a, uint32(e)))
	if dO <= 1073741823 {
		goto bX
	}
	t = e
	goto i
bU:
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+87)))
	if hw&1 == 0 {
		goto F
	}
	hx = m.G10
	dP = *(*int32)(unsafe.Add(a, uint32(hx)+48))
	if dP == 0 {
		goto F
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	if dQ == 0 {
		goto F
	}
	hy = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	x = hy
	goto c
G:
	iP = *(*float64)(unsafe.Add(a, uint32(e)+8))
	hv = m.Env.PyFloat_FromDouble(m, base.F64_add(bS, iP))
	a = m.M
	x = hv
	goto c
bW:
	bS = base.F64_convert_i32_s(dN)
	goto G
bV:
	fu = m.Env.PyLong_AsDouble(m, f)
	a = m.M
	if base.F64_ne(fu, float64(-1)) != 0 {
		bS = fu
		goto G
	}
	hu = m.Env.PyErr_Occurred(m)
	a = m.M
	if hu == 0 {
		bS = float64(-1)
		goto G
	}
	G = ag
	y = e
	H = f
	I = af
	goto b
bX:
	a1 = dO + 1
	goto E
F:
	dR = *(*int32)(unsafe.Add(a, uint32(aZ)+48))
	if dR == 0 {
		goto q
	}
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	if dS == 0 {
		goto q
	}
	hz = m.G33
	dT = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	if hz != dT {
		x = dT
		goto c
	}
	hA = m.G33
	dU = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < dU {
		goto q
	}
	hB = m.G33
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = dV
	if dV != 0 {
		goto q
	}
	hC = m.G33
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 43
	hD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+12))
	hF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hG
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hE
	hH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 112
	hI = m.G15
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = m.Env.PyErr_Format(m, hJ, hH+124702, b)
	a = m.M
	G = ag
	y = e
	H = f
	I = af
	goto b
bQ:
	h9 = m.Env.PyNumber_Add(m, e, f)
	a = m.M
	x = h9
	goto c
H:
	d9 = *(*int32)(unsafe.Add(a, uint32(bI)+48))
	if d9 == 0 {
		goto r
	}
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	if ea == 0 {
		goto r
	}
	hX = m.G33
	eb = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	if hX != eb {
		x = eb
		goto c
	}
	hY = m.G33
	ec = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < ec {
		goto r
	}
	hZ = m.G33
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = ed
	if ed != 0 {
		goto r
	}
	h0 = m.G33
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 43
	h1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+12))
	h3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h2
	h5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 112
	h6 = m.G15
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = m.Env.PyErr_Format(m, h7, h5+124702, b+16)
	a = m.M
	G = ag
	y = e
	H = f
	I = af
	goto b
I:
	iQ = *(*float64)(unsafe.Add(a, uint32(f)+8))
	hW = m.Env.PyFloat_FromDouble(m, base.F64_add(bT, iQ))
	a = m.M
	x = hW
	goto c
bY:
	bT = base.F64_convert_i32_s(d6)
	goto I
bZ:
	fv = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(fv, float64(-1)) != 0 {
		bT = fv
		goto I
	}
	hV = m.Env.PyErr_Occurred(m)
	a = m.M
	if hV == 0 {
		bT = float64(-1)
		goto I
	}
	G = ag
	y = e
	H = f
	I = af
	goto b
av:
	*(*int32)(unsafe.Add(a, uint32(f))) = d8 + 1
	a0 = f
	goto D
bR:
	hT = m.G10
	if bI != hT {
		goto H
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(d5) {
		goto bZ
	}
	hU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d6 = hU * (1 - d5&3)
	if d6 != 0 {
		goto bY
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= d7 {
		a0 = f
		goto D
	}
	d8 = d7
	goto av
aw:
	hR = m.G26
	d3 = *(*int32)(unsafe.Add(a, uint32(hR)+48))
	if d3 == 0 {
		goto H
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if d4 == 0 {
		goto H
	}
	hS = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	x = hS
	goto c
bS:
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if hQ&1 == 0 {
		goto aw
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if d2 <= 1073741823 {
		goto b0
	}
	t = e
	goto i
bT:
	dZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(dZ) {
		goto aw
	}
	hO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d0 = hO * (1 - dZ&3)
	if d0 != 0 {
		goto b1
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if d1 <= 1073741823 {
		goto b2
	}
	t = e
	goto i
b1:
	hP = m.Env.PyLong_FromSsize_t(m, d0+dX)
	a = m.M
	x = hP
	goto c
b2:
	a1 = d1 + 1
	goto E
b0:
	a1 = d2 + 1
	goto E
bP:
	ei = 0
	ic = m.Env.PySet_Add(m, ah, t)
	a = m.M
	id = m.G5
	if !(ei <= ic) {
		O = c
		P = ah
		Q = ei
		R = 107
		S = t
		T = id
		goto n
	}
	ej = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ej {
		g = ah
		goto e
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ek
	if ek != 0 {
		g = ah
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	g = ah
	goto e
bd:
	ii = m.Env.PyObject_GetAttr(m, o, el)
	a = m.M
	u = ii
	goto be
bf:
	ij = m.G18
	if u == ij {
		goto ax
	}
	ik = m.G17
	if u == ik {
		goto ax
	}
	il = m.G5
	if u != il {
		goto b3
	}
ax:
	im = m.G18
	eo = base.B2i32(u == im)
b4:
	ep = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ep {
		goto ay
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eq
	if eq != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ay:
	if eo == 0 {
		goto b5
	}
	C = g
J:
	iy = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[470])))
	iz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(iz)+72))
	if eN == 0 {
		goto b6
	}
	iA = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, n, eM)
	a = m.M
	D = iA
b7:
	if D != 0 {
		goto b8
	}
	h = c
	i = d
	j = C
	k = 119
	goto a
b3:
	en = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if 0 <= en {
		eo = en
		goto b4
	}
	a6 = g
	a7 = u
	a8 = 117
	goto z
b5:
	er = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < er {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = er + 1
b9:
	es = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[485])))
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[486])))
	if et < 1 {
		goto az
	}
	in = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	if in != 28 {
		goto az
	}
	eu = m.G1
	ev = et + -1
	*(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[486]))) = ev
	K = *(*int32)(unsafe.Add(a, uint32(eu+1054420+ev<<2)+1360))
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = 0
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = bR
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = bR
	*(*int64)(unsafe.Add(a, uint32(K))) = bR
	io = m.Env.PyObject_Init(m, K, a3)
	a = m.M
	m.Env.PyObject_GC_Track(m, K)
	a = m.M
	L = K
ca:
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = g
	eA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eA {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eA + 1
cb:
	iq = m.G2
	at = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[487])))
	is = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[488])))
	it = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[489])))
	iu = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[490])))
	iv = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[491])))
	au = Fn11135(m, ir, iq+6041, is, L, it, iu, iv)
	a = m.M
	if au == 0 {
		av = L
		goto K
	}
	eB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eB {
		goto aA
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eC
	if eC != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[492])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	a4 = m.Env.PyObject_VectorcallMethod(m, ix, b+112, int32(-2147483646), int32(0))
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eD {
		goto aB
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eE
	if eE != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aB:
	eF = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eF {
		goto aC
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eG
	if eG != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aC:
	if a4 == 0 {
		h = c
		i = d
		j = g
		k = 118
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eK {
		C = a4
		goto J
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eL
	if eL != 0 {
		C = a4
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	C = a4
	goto J
K:
	a5 = 118
	eH = m.G1
	Fn11015(m, eH+34470, a5, eH+2158)
	a = m.M
	bK = 0
	eI = *(*int32)(unsafe.Add(a, uint32(av)))
	if eI <= 1073741823 {
		goto cc
	}
	U = c
	V = d
	W = g
	X = g
	Y = bK
	Z = a5
	goto g
az:
	ip = *(*int32)(unsafe.Add(a, uint32(a3)+152))
	ew = m.T0[ip].(func(*base.Module, int32, int32) int32)(m, a3, 0)
	a = m.M
	if ew != 0 {
		L = ew
		goto ca
	}
	ex = m.G5
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < ey {
		av = ex
		goto K
	}
	ez = m.G5
	*(*int32)(unsafe.Add(a, uint32(ez))) = ey + 1
	av = ez
	goto K
cc:
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eJ
	if eJ != 0 {
		U = c
		V = d
		W = g
		X = g
		Y = bK
		Z = a5
		goto g
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	U = c
	V = d
	W = g
	X = g
	Y = bK
	Z = a5
	goto g
b6:
	iB = m.Env.PyObject_GetAttr(m, n, eM)
	a = m.M
	D = iB
	goto b7
b8:
	iC = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[471])))
	iD = *(*int32)(unsafe.Add(a, uint32(D)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(iD)+72))
	if eP == 0 {
		goto cd
	}
	iE = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, D, eO)
	a = m.M
	N = iE
ce:
	if N != 0 {
		goto cf
	}
	O = c
	P = D
	Q = C
	R = 119
	S = 0
	T = d
	goto n
cd:
	iF = m.Env.PyObject_GetAttr(m, D, eO)
	a = m.M
	N = iF
	goto ce
cf:
	eQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eQ {
		goto aD
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eR
	if eR != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aD:
	eS = 0
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[493])))
	iI = m.Env.PyObject_SetItem(m, N, iH, C)
	a = m.M
	if !(eS <= iI) {
		G = C
		y = N
		H = eS
		I = 119
		goto b
	}
	eT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eT {
		goto aE
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eU
	if eU != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aE:
	eV = m.G5
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < eW {
		ai = c
		aj = d
		ak = eV
		al = C
		goto N
	}
	eX = m.G5
	*(*int32)(unsafe.Add(a, uint32(eX))) = eW + 1
	ai = c
	aj = d
	ak = eX
	al = C
	goto N
bc:
	O = c
	P = a7
	Q = a6
	R = a8
	S = 0
	T = d
	goto n
aO:
	aB = aw
	aC = aA
	aD = ax
	aE = 0
	aF = ay
	aG = az
	goto h
}
func Fn11675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gQ, b, cK, gR, bF, cL, b4, cM, b5, cN, b6, gS, gT, b7, cO, b8 int32
	var cP, bG, gU, gV, gW, b9, gX, gY, cQ, ca, cb, cR, gZ, cS, cT, cc int32
	var ak, al, g0, g1, g2, g3, cU, g4, cV, k, g, g5, cW, g6, g7, cX int32
	var cY, cZ, g8, c0, g9, c1, ha, hb, am, C, hc, hd, d, c2, c3, c4 int32
	var c5, c6, he, hf, c7, bH, c8, c9, da, db, dc, dd, de, hg, hh, df int32
	var e, dg, dh, di, dj, dk, hi, hj, dl, l, dm, dn, do, hk, hl, hm int32
	var hn, dp, dq, bI, dr, T, ds, dt, du, dv, c, ho, hp, hq, hr, dw int32
	var dx, dy, hs, dz, ht, dA, hu, hv, r, hw, dB, hx, dC, hy, hz, j int32
	var dD, dE, dF, hA, hB, hC, hD, dG, dH, cd, dI, U, dJ, ce, dK, f int32
	var aM, hE, dL, hF, hG, cf, dM, hH, dN, dO, hI, bJ, dP, hJ, aN, cg int32
	var dQ, ch, dR, dS, dT, dU, aO, dV, ci, cj, ck, hK, hL, cl, dW, hM int32
	var cm, dX, hN, dY, dZ, s, hO, hP, hQ, hR, hS, bK, d0, d1, hT, hU int32
	var hV, d2, hW, hX, d3, hY, hZ, h0, h1, h2, d4, h3, h4, h5, h6, t int32
	var h7, h8, h9, ia, ib, bL, d5, d6, ic, id, aP, d7, bM, u, ie, ig int32
	var ih, ii, ij, bN, d8, d9, cn, co, D, ea, h, eb, ec, ik, ed, il int32
	var ee, im, in, v, io, ef, ip, eg, iq, ir, eh, ei, ej, ek, is, el int32
	var it, em, iu, iv, w, iw, en, ix, eo, iy, iz, ep, eq, er, es, iA int32
	var et, iB, eu, iC, iD, ev, ew, ex, E, F, G, H, ey, ez, iE, iF int32
	var bO, i, eA, eB, iG, eC, iH, cp, iI, aQ, eD, eE, iJ, iK, iL, eF int32
	var x, iM, eG, iN, eH, iO, iP, o, eI, eJ, eK, eL, eM, eN, eO, iQ int32
	var eP, iR, eQ, iS, iT, y, eR, iU, eS, iV, eT, iW, iX, an, eU, eV int32
	var eW, iY, iZ, cq, cr, eX, eY, eZ, e0, e1, ao, aR, e2, e3, I, e4 int32
	var e5, e6, e7, e8, e9, i0, fa, i1, fb, i2, i3, z, fc, aS, aT, aU int32
	var fd, i4, fe, i5, ff, i6, i7, fg, fh, fi, fj, fk, fl, fm, fn, fo int32
	var fp, fq, fr, fs, ft, i8, i9, fu, n, fv, fw, ja, jb, jc, J, jd int32
	var fx, je, fy, jf, jg, p, fz, fA, jh, fB, ji, fC, jj, jk, A, fD int32
	var fE, jl, fF, jm, fG, jn, jo, K, fH, fI, jp, jq, cs, ct, fJ, fK int32
	var fL, fM, aV, fN, fO, V, jr, js, W, fP, L, fQ, fR, fS, fT, fU int32
	var fV, fW, jt, fX, ju, fY, jv, jw, B, jx, fZ, jy, f0, jz, jA, f1 int32
	var f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, cu, cv, cw, cx, bP, gc int32
	var gd, ge, gf, gg, gh, gi, gj, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var cH, cI, ap, aq, ar, as, at, au, av, aw, ax, ay, az, gk, gl, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, gm, gn, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, gp, gq, bo, bp, bq, br, bs, bt, bu int32
	var bv, bQ, bR, bS, bT, bU, bV, bW, bX, gr, gs, bw, bx, by, bz, bA int32
	var bY, bB, gt, cJ, N, O, P, Q, R, gu, X, Y, Z, aa, ab, ac int32
	var ad, gv, gw, ae, af, ag, ah, ai, aj, gx, gy, gz, gA, gB, gC, gD int32
	var gE, gF, gG, q, S, bZ, gH, gI, b0, gJ, gK, bC, b1, jB, jC, jD int32
	var b2, gL, gM, b3, gN, gO, gP, bD, bE int32
	var jE int64
	var jF, jG, aK, aL float64
	_, _ = gW, jD
	gQ = m.G0
	b = gQ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	cK = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[494])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gR
	jE = *(*int64)(unsafe.Add(a, uint32(cK)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jE
	if l3 == 0 {
		goto K
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bF < 0 {
		goto i
	}
	if bF == 0 {
		goto K
	}
	cL = l1 + l2<<2
	switch l2 {
	case 0:
		goto aG
	case 1:
		goto L
	case 2:
		goto aH
	default:
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	bG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bG + 55927
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bG + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bG + 27538
	gU = m.G15
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_Format(m, gV, bG+124398, b)
	a = m.M
j:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b3 == 0 {
		goto u
	}
	gN = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gN {
		goto u
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = gO
	if gO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
u:
	gP = m.G1
	Fn11507(m, gP+55897, 516, gP+2541)
	a = m.M
	bD = b
	bE = 0
k:
	m.G0 = bD + 80
	return bE
i:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if b2 == 0 {
		goto j
	}
	gL = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gL {
		goto j
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = gM
	if gM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	goto j
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	b1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b1 + 55927
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b1 + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b1 + 27538
	jB = m.G15
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = m.Env.PyErr_Format(m, jC, b1+124398, b+32)
	a = m.M
	goto i
aJ:
	bC = ak + 2
	goto g
aK:
	bC = ak + 3
	goto g
l:
	g4 = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[496])))
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(g5)+76))
	if cW == 0 {
		goto aL
	}
	g6 = m.T0[cW].(func(*base.Module, int32, int32, int32) int32)(m, g, cV, k)
	a = m.M
	cX = g6
aM:
	cY = 0
	if cY <= cX {
		goto aN
	}
	gF = 517
aO:
	gG = m.G1
	Fn11507(m, gG+55897, gF, gG+2541)
	a = m.M
	q = b
	S = cY
m:
	bZ = *(*int32)(unsafe.Add(a, uint32(q)+56))
	if bZ == 0 {
		goto v
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gH {
		goto v
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gI
	if gI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
v:
	b0 = *(*int32)(unsafe.Add(a, uint32(q)+60))
	if b0 == 0 {
		bD = q
		bE = S
		goto k
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gJ {
		bD = q
		bE = S
		goto k
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = gK
	if gK != 0 {
		bD = q
		bE = S
		goto k
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	bD = q
	bE = S
	goto k
M:
	cQ = (2 - l2) & 3
	if cQ == 0 {
		cc = l2
		goto aP
	}
	ca = l2
	cb = b + 56 + l2<<2
	cR = cQ
aQ:
	gZ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if gZ == 0 {
		bC = ca
		goto g
	}
	cS = ca + 1
	cT = cR + -1
	if cT != 0 {
		ca = cS
		cb = cb + 4
		cR = cT
		goto aQ
	}
	cc = cS
aP:
	if uint32(l2+1) < 3 {
		goto l
	}
	ak = cc
	al = b + 56 + cc<<2
aR:
	g0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if g0 == 0 {
		bC = ak
		goto g
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(al+4)))
	if g1 != 0 {
		goto aS
	}
	bC = ak + 1
	goto g
aG:
	b9 = 0
	gX = m.G1
	gY = Fn11625(m, l3, cL, b+64, b9, b+56, l2, bF, gX+55927, b9)
	a = m.M
	if gY < b9 {
		goto i
	}
	goto M
K:
	if l2 != 2 {
		goto aI
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cO = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < cO {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = cO + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < cP {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = cP + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b8
	goto l
L:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cN = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < cN {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = cN + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b5
	b6 = 0
	gS = m.G1
	gT = Fn11625(m, l3, cL, b+64, b6, b+56, l2, bF, gS+55927, b6)
	a = m.M
	if gT < b6 {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto M
aH:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < cM {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = cM + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b4
	goto L
aS:
	g2 = *(*int32)(unsafe.Add(a, uint32(al+8)))
	if g2 == 0 {
		goto aJ
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(al+12)))
	if g3 == 0 {
		goto aK
	}
	cU = ak + 4
	if cU != 2 {
		ak = cU
		al = al + 16
		goto aR
	}
	goto l
aL:
	g7 = m.Env.PyObject_SetAttr(m, g, cV, k)
	a = m.M
	cX = g7
	goto aM
aN:
	cZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cZ {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cZ + 1
aX:
	g8 = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[497])))
	g9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(g9)+72))
	if c1 == 0 {
		goto aY
	}
	ha = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, g, c0)
	a = m.M
	am = ha
aZ:
	if am != 0 {
		goto a0
	}
	C = 0
	ap = C
	aq = k
	ar = b
	as = C
	at = C
	au = C
	av = C
	aw = 518
	ax = C
	ay = C
	az = C
w:
	gk = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gk {
		aA = ap
		aB = ar
		aC = as
		aD = at
		aE = au
		aF = av
		aG = aw
		aH = ax
		aI = ay
		aJ = az
		goto n
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gl
	if gl != 0 {
		aA = ap
		aB = ar
		aC = as
		aD = at
		aE = au
		aF = av
		aG = aw
		aH = ax
		aI = ay
		aJ = az
		goto n
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	aA = ap
	aB = ar
	aC = as
	aD = at
	aE = au
	aF = av
	aG = aw
	aH = ax
	aI = ay
	aJ = az
n:
	if aD == 0 {
		a6 = aA
		a7 = aB
		a8 = aC
		a9 = aE
		ba = aF
		bb = aG
		bc = aH
		bd = aI
		be = aJ
		goto x
	}
	aW = aA
	aX = aB
	aY = aC
	aZ = aD
	a0 = aE
	a1 = aF
	a2 = aG
	a3 = aH
	a4 = aI
	a5 = aJ
N:
	gm = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gm {
		a6 = aW
		a7 = aX
		a8 = aY
		a9 = a0
		ba = a1
		bb = a2
		bc = a3
		bd = a4
		be = a5
		goto x
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gn
	if gn != 0 {
		a6 = aW
		a7 = aX
		a8 = aY
		a9 = a0
		ba = a1
		bb = a2
		bc = a3
		bd = a4
		be = a5
		goto x
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	a6 = aW
	a7 = aX
	a8 = aY
	a9 = a0
	ba = a1
	bb = a2
	bc = a3
	bd = a4
	be = a5
x:
	if bd == 0 {
		bo = a6
		bp = a7
		bq = a8
		br = a9
		bs = ba
		bt = bb
		bu = bc
		bv = be
		goto y
	}
	bf = a6
	bg = a7
	bh = a8
	bi = a9
	bj = ba
	bk = bb
	bl = bc
	bm = bd
	bn = be
O:
	gp = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gp {
		bo = bf
		bp = bg
		bq = bh
		br = bi
		bs = bj
		bt = bk
		bu = bl
		bv = bn
		goto y
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gq
	if gq != 0 {
		bo = bf
		bp = bg
		bq = bh
		br = bi
		bs = bj
		bt = bk
		bu = bl
		bv = bn
		goto y
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	bo = bf
	bp = bg
	bq = bh
	br = bi
	bs = bj
	bt = bk
	bu = bl
	bv = bn
y:
	if bv == 0 {
		bw = bo
		bx = bp
		by = bq
		bz = br
		bA = bs
		bY = bt
		bB = bu
		goto z
	}
	bQ = bo
	bR = bp
	bS = bq
	bT = br
	bU = bs
	bV = bt
	bW = bu
	bX = bv
a1:
	gr = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gr {
		bw = bQ
		bx = bR
		by = bS
		bz = bT
		bA = bU
		bY = bV
		bB = bW
		goto z
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = gs
	if gs != 0 {
		bw = bQ
		bx = bR
		by = bS
		bz = bT
		bA = bU
		bY = bV
		bB = bW
		goto z
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	bw = bQ
	bx = bR
	by = bS
	bz = bT
	bA = bU
	bY = bV
	bB = bW
z:
	gt = m.G1
	Fn11507(m, gt+55897, bY, gt+2541)
	a = m.M
	cJ = 0
	if by == cJ {
		ae = bw
		af = bx
		ag = cJ
		ah = bz
		ai = bA
		aj = bB
		goto A
	}
	X = bw
	Y = bx
	Z = by
	aa = cJ
	ab = bz
	ac = bA
	ad = bB
o:
	gv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gv {
		ae = X
		af = Y
		ag = aa
		ah = ab
		ai = ac
		aj = ad
		goto A
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gw
	if gw != 0 {
		ae = X
		af = Y
		ag = aa
		ah = ab
		ai = ac
		aj = ad
		goto A
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	ae = X
	af = Y
	ag = aa
	ah = ab
	ai = ac
	aj = ad
A:
	if ae == 0 {
		goto B
	}
	gx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gx {
		goto B
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gy
	if gy != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
B:
	if ah == 0 {
		goto C
	}
	gz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gz {
		goto C
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gA
	if gA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
C:
	if ai == 0 {
		goto D
	}
	gB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gB {
		goto D
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gC
	if gC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
D:
	if aj == 0 {
		q = af
		S = ag
		goto m
	}
	gD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gD {
		q = af
		S = ag
		goto m
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gE
	if gE != 0 {
		q = af
		S = ag
		goto m
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	q = af
	S = ag
	goto m
aY:
	hb = m.Env.PyObject_GetAttr(m, g, c0)
	a = m.M
	am = hb
	goto aZ
c:
	gu = m.G1
	Fn11507(m, gu+55897, O, gu+2541)
	a = m.M
	X = N
	Y = b
	Z = d
	aa = 0
	ab = P
	ac = Q
	ad = R
	goto o
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[498])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	d = m.Env.PyObject_VectorcallMethod(m, hd, b+64, int32(-2147483646), int32(0))
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c2 {
		goto P
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c3
	if c3 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	c4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c4 {
		goto Q
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c5
	if c5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Q:
	if d == 0 {
		gF = 518
		goto aO
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c6 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = c6 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[499])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	c7 = 0
	bH = m.Env.PyObject_VectorcallMethod(m, hf, b+64, int32(-2147483646), c7)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c8 {
		goto R
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c9
	if c9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	if bH != 0 {
		goto a3
	}
	da = 0
	E = c7
	F = 519
	G = da
	H = da
d:
	N = E
	O = F
	P = G
	Q = H
	R = 0
	goto c
S:
	cI = 0
	if cz == cI {
		aA = cy
		aB = cA
		aC = cB
		aD = cC
		aE = cD
		aF = cE
		aG = cF
		aH = cG
		aI = cH
		aJ = cI
		goto n
	}
	ap = cy
	aq = cz
	ar = cA
	as = cB
	at = cC
	au = cD
	av = cE
	aw = cF
	ax = cG
	ay = cH
	az = cI
	goto w
T:
	gi = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gi {
		goto U
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gj
	if gj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
U:
	cy = e
	cz = gh
	cA = b
	cB = d
	cC = gc
	cD = c
	cE = gd
	cF = ge
	cG = gg
	cH = gf
	goto S
p:
	fs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fs {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fs + 1
a4:
	ft = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[500])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[501])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	fu = 0
	n = m.Env.PyObject_VectorcallMethod(m, i9, b+64, int32(-2147483646), fu)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fv {
		goto V
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fw
	if fw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
V:
	if n != 0 {
		goto a5
	}
	N = e
	O = 529
	P = c
	Q = i
	R = fu
	goto c
a6:
	fo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fo {
		goto W
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fp
	if fp != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
W:
	fq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fq {
		goto p
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fr
	if fr != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto p
X:
	fn = 0
	bP = fi
	gc = fj
	gd = fk
	ge = fl
	gf = fm
	gg = fn
	gh = fn
	goto T
a7:
	i4 = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[502])))
	i5 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(i5)+76))
	if ff == 0 {
		goto a8
	}
	i6 = m.T0[ff].(func(*base.Module, int32, int32, int32) int32)(m, z, fe, I)
	a = m.M
	fg = i6
a9:
	fh = 0
	if fh <= fg {
		goto a6
	}
	fi = I
	fj = fh
	fk = i
	fl = fc
	fm = z
	goto X
h:
	fd = 0
	fi = aS
	fj = fd
	fk = aT
	fl = aU
	fm = fd
	goto X
ba:
	eN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eN {
		goto Y
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eO
	if eO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	iQ = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[503])))
	iR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(iR)+72))
	if eQ == 0 {
		goto bb
	}
	iS = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, g, eP)
	a = m.M
	y = iS
bc:
	if y != 0 {
		goto bd
	}
	eR = 0
	bf = e
	bg = b
	bh = d
	bi = c
	bj = i
	bk = 528
	bl = eR
	bm = o
	bn = eR
	goto O
Z:
	eM = 0
	aW = e
	aX = b
	aY = d
	aZ = eI
	a0 = c
	a1 = eJ
	a2 = eK
	a3 = eM
	a4 = eM
	a5 = eL
	goto N
E:
	ey = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ey {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ey + 1
be:
	ez = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[502])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[501])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bO = 0
	i = m.Env.PyObject_VectorcallMethod(m, iF, b+64, int32(-2147483646), bO)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eA {
		goto aa
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eB
	if eB != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	if i != 0 {
		goto bf
	}
	N = e
	O = 526
	P = c
	Q = 0
	R = bO
	goto c
a3:
	db = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < db {
		goto ab
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = dc
	if dc != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ab:
	dd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dd {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dd + 1
bg:
	de = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[504])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[501])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	df = 0
	e = m.Env.PyObject_VectorcallMethod(m, hh, b+64, int32(-2147483646), df)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dg {
		goto ac
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dh
	if dh != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ac:
	if e == 0 {
		di = 0
		E = di
		F = 520
		G = df
		H = di
		goto d
	}
	dj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dj {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dj + 1
bh:
	dk = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[505])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[501])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	dl = 0
	l = m.Env.PyObject_VectorcallMethod(m, hj, b+64, int32(-2147483646), dl)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dm {
		goto ad
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dn
	if dn != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ad:
	do = 521
	if l == 0 {
		E = e
		F = do
		G = dl
		H = 0
		goto d
	}
	hk = m.G18
	if l == hk {
		goto ae
	}
	hl = m.G17
	if l == hl {
		goto ae
	}
	hm = m.G5
	if l != hm {
		goto bi
	}
ae:
	hn = m.G18
	dr = base.B2i32(l == hn)
bj:
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if dr != 0 {
		goto bk
	}
	if 1073741823 < T {
		goto af
	}
	ds = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ds
	if ds != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
af:
	dt = 0
	du = m.Env.PyLong_FromLong(m, dt)
	a = m.M
	if du != 0 {
		c = du
		goto ag
	}
	dv = 0
	N = e
	O = do
	P = dv
	Q = dv
	R = dt
	goto c
bi:
	dp = 0
	dq = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if dp <= dq {
		dr = dq
		goto bj
	}
	bI = 0
	aA = e
	aB = b
	aC = d
	aD = l
	aE = bI
	aF = bI
	aG = 521
	aH = dp
	aI = bI
	aJ = bI
	goto n
ag:
	ho = m.G18
	if e == ho {
		goto ah
	}
	hp = m.G17
	if e == hp {
		goto ah
	}
	hq = m.G5
	if e != hq {
		goto bl
	}
ah:
	hr = m.G18
	dy = base.B2i32(e == hr)
bm:
	if dy == 0 {
		goto E
	}
	hs = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[503])))
	ht = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(ht)+72))
	if dA == 0 {
		goto bn
	}
	hu = m.T0[dA].(func(*base.Module, int32, int32) int32)(m, g, dz)
	a = m.M
	r = hu
bo:
	if r != 0 {
		goto bp
	}
	E = e
	F = 522
	G = c
	H = 0
	goto d
bk:
	if 1073741823 < T {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = T + 1
	if T == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	c = l
	goto ag
ai:
	E = e
	F = 522
	G = c
	H = ex
	goto d
bl:
	dw = 0
	dx = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if dx < dw {
		ex = dw
		goto ai
	}
	dy = dx
	goto bm
bn:
	hv = m.Env.PyObject_GetAttr(m, g, dz)
	a = m.M
	r = hv
	goto bo
bp:
	hw = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[505])))
	hx = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(hx)+72))
	if dC == 0 {
		goto bq
	}
	hy = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, r, dB)
	a = m.M
	j = hy
br:
	if j != 0 {
		goto bs
	}
	dD = 0
	eI = r
	eJ = dD
	eK = 522
	eL = dD
	goto Z
bq:
	hz = m.Env.PyObject_GetAttr(m, r, dB)
	a = m.M
	j = hz
	goto br
bs:
	dE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dE {
		goto aj
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dF
	if dF != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aj:
	hA = m.G18
	if j == hA {
		goto ak
	}
	hB = m.G17
	if j == hB {
		goto ak
	}
	hC = m.G5
	if j != hC {
		goto bt
	}
ak:
	hD = m.G18
	dI = base.B2i32(j == hD)
bu:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if dI != 0 {
		goto bv
	}
	if 1073741823 < U {
		goto al
	}
	dJ = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dJ
	if dJ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
al:
	ce = 0
	dK = m.Env.PyLong_FromLong(m, ce)
	a = m.M
	if dK == ce {
		ex = ce
		goto ai
	}
	f = dK
q:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hE = m.G10
	if aM != hE {
		goto bw
	}
	dL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hF = m.G10
	if dL != hF {
		goto bx
	}
	jF = *(*float64)(unsafe.Add(a, uint32(c)+8))
	jG = *(*float64)(unsafe.Add(a, uint32(f)+8))
	if base.F64_ge(jF, jG) == 0 {
		goto b
	}
	h = 1
a:
	eb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eb {
		goto am
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ec
	if ec != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
am:
	if h == 0 {
		goto E
	}
	ik = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[503])))
	il = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(il)+72))
	if ee == 0 {
		goto by
	}
	im = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, g, ed)
	a = m.M
	v = im
bz:
	if v != 0 {
		goto bA
	}
	E = e
	F = 523
	G = c
	H = 0
	goto d
bt:
	dG = 0
	dH = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if dG <= dH {
		dI = dH
		goto bu
	}
	cd = 0
	cy = e
	cz = j
	cA = b
	cB = d
	cC = cd
	cD = c
	cE = dG
	cF = 522
	cG = cd
	cH = cd
	goto S
bv:
	if 1073741823 < U {
		f = j
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U + 1
	if U == 1073741823 {
		f = j
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		f = j
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = j
	goto q
e:
	ea = 0
	if ea <= D {
		h = D
		goto a
	}
	aS = f
	aT = ea
	aU = 522
	goto h
G:
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	D = cn
	goto e
bB:
	ie = m.G18
	if u == ie {
		goto an
	}
	ig = m.G17
	if u == ig {
		goto an
	}
	ih = m.G5
	if u != ih {
		goto bC
	}
an:
	ii = m.G18
	bN = base.B2i32(u == ii)
bD:
	d8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d8 {
		D = bN
		goto e
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d9
	if d9 != 0 {
		D = bN
		goto e
	}
	cn = bN
	co = u
	goto G
r:
	aS = f
	aT = 0
	aU = 522
	goto h
ao:
	u = m.Env.PyObject_RichCompare(m, c, f, int32(5))
	a = m.M
	if u != 0 {
		goto bB
	}
	goto r
s:
	h = int32(uint32(bM^-1) >> 31)
	goto a
H:
	if aP != 0 {
		goto bE
	}
	h = 1
	goto a
b:
	h = 0
	goto a
bF:
	ic = *(*int32)(unsafe.Add(a, uint32(c)+12))
	id = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aP = ic - id
	goto H
f:
	t = m.Env.PyObject_RichCompare(m, c, f, int32(5))
	a = m.M
	if t == 0 {
		goto r
	}
	h7 = m.G18
	if t == h7 {
		goto ap
	}
	h8 = m.G17
	if t == h8 {
		goto ap
	}
	h9 = m.G5
	if t != h9 {
		goto bG
	}
ap:
	ia = m.G18
	bL = base.B2i32(t == ia)
bH:
	d5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d5 {
		D = bL
		goto e
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d6
	if d6 != 0 {
		D = bL
		goto e
	}
	cn = bL
	co = t
	goto G
bw:
	hI = m.G26
	if aM != hI {
		goto bI
	}
	bJ = 1
	if c == f {
		h = bJ
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hJ = m.G26
	if dP != hJ {
		goto bJ
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aN != cg {
		goto bK
	}
	aO = int32(uint32(aN) >> 3)
bL:
	if aO == 0 {
		h = bJ
		goto a
	}
	if aO == 1 {
		goto bF
	}
	dV = aO<<2 + 8
	ci = c + dV
	cj = aO
	ck = f + dV
bM:
	hK = *(*int32)(unsafe.Add(a, uint32(ci)))
	hL = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = hK - hL
	if uint32(cj) < 2 {
		aP = cl
		goto H
	}
	dW = -4
	if cl == 0 {
		ci = ci + dW
		cj = cj + -1
		ck = ck + dW
		goto bM
	}
	aP = cl
	goto H
bx:
	hG = m.G26
	if dL != hG {
		goto f
	}
	aK = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(cf) {
		goto bN
	}
	dM = 1
	hH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if base.F64_ge(aK, base.F64_convert_i32_s(hH*(dM-cf&3))) == 0 {
		goto b
	}
	h = dM
	goto a
bN:
	if uint64(base.I64_reinterpret_f64(aK)<<1) < 18437736874454810624 {
		goto bO
	}
	if base.F64_ge(aK, float64(0)) == 0 {
		goto b
	}
	h = 1
	goto a
bO:
	dN = cf & 3
	if base.F64_ge(aK, float64(0)) == 0 {
		goto bP
	}
	dO = 1
	if uint32(dO) < uint32(dN) {
		h = dO
		goto a
	}
	if base.F64_lt(aK, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto ao
bP:
	if dN == 0 {
		goto b
	}
	if base.F64_gt(aK, float64(-1.073741824e+09)) == 0 {
		goto ao
	}
	h = 1
	goto a
bI:
	hT = m.G27
	if aM != hT {
		goto bQ
	}
	if c != f {
		goto bR
	}
	h = 1
	goto a
bJ:
	hM = m.G10
	if dP != hM {
		goto f
	}
	aL = *(*float64)(unsafe.Add(a, uint32(f)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(cm) {
		goto bS
	}
	dX = 1
	hN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_le(aL, base.F64_convert_i32_s(hN*(dX-cm&3))) != 0 {
		h = dX
		goto a
	}
	goto b
bK:
	dQ = 3
	ch = aN & dQ
	dR = cg & dQ
	if !(uint32(ch) <= uint32(dR)) {
		bM = -1
		goto s
	}
	if !(uint32(dR) <= uint32(ch)) {
		bM = 1
		goto s
	}
	dS = 3
	dT = int32(uint32(aN) >> (uint(dS) % 32))
	dU = (dT - int32(uint32(cg)>>(uint(dS)%32))) * (1 - ch)
	if dU != 0 {
		bM = dU
		goto s
	}
	aO = dT
	goto bL
bS:
	if uint64(base.I64_reinterpret_f64(aL)<<1) < 18437736874454810624 {
		goto bT
	}
	if base.F64_le(aL, float64(0)) == 0 {
		goto b
	}
	h = bJ
	goto a
bT:
	dY = cm & 3
	if base.F64_ge(aL, float64(0)) == 0 {
		goto bU
	}
	dZ = 1
	if uint32(dZ) < uint32(dY) {
		goto b
	}
	if base.F64_lt(aL, float64(1.073741824e+09)) != 0 {
		h = dZ
		goto a
	}
bV:
	s = m.Env.PyObject_RichCompare(m, c, f, int32(5))
	a = m.M
	if s == 0 {
		goto r
	}
	hO = m.G18
	if s == hO {
		goto aq
	}
	hP = m.G17
	if s == hP {
		goto aq
	}
	hQ = m.G5
	if s != hQ {
		goto bW
	}
aq:
	hR = m.G18
	bK = base.B2i32(s == hR)
bX:
	d0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d0 {
		D = bK
		goto e
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d1
	if d1 == 0 {
		cn = bK
		co = s
		goto G
	}
	D = bK
	goto e
bU:
	if dY == 0 {
		h = bJ
		goto a
	}
	if base.F64_gt(aL, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto bV
bW:
	hS = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	bK = hS
	goto bX
bQ:
	hX = m.G31
	if aM != hX {
		goto bY
	}
	if c != f {
		goto bZ
	}
	h = 1
	goto a
bR:
	hU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hV = m.G27
	if hU != hV {
		goto f
	}
	d2 = m.Env.PyUnicode_Compare(m, c, f)
	a = m.M
	if d2 != -1 {
		goto b0
	}
	hW = m.Env.PyErr_Occurred(m)
	a = m.M
	if hW != 0 {
		goto r
	}
b0:
	h = int32(uint32(d2^-1) >> 31)
	goto a
bY:
	h2 = m.G32
	if aM != h2 {
		goto f
	}
	if c != f {
		goto b1
	}
	h = 1
	goto a
bZ:
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hY = m.G31
	if d3 == hY {
		hZ = Fn11676(m, c, f)
		a = m.M
		h = hZ
		goto a
	}
	h0 = m.G32
	if d3 != h0 {
		goto f
	}
	h1 = Fn11677(m, c, f)
	a = m.M
	h = h1
	goto a
b1:
	d4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h3 = m.G32
	if d4 == h3 {
		h4 = Fn11678(m, c, f)
		a = m.M
		h = h4
		goto a
	}
	h5 = m.G31
	if d4 != h5 {
		goto f
	}
	h6 = Fn11679(m, c, f)
	a = m.M
	h = h6
	goto a
bG:
	ib = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	bL = ib
	goto bH
bE:
	if aN&2 != 0 {
		goto b2
	}
	d7 = aP
b3:
	bM = d7
	goto s
b2:
	d7 = 0 - aP
	goto b3
bC:
	ij = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	bN = ij
	goto bD
by:
	in = m.Env.PyObject_GetAttr(m, g, ed)
	a = m.M
	v = in
	goto bz
bA:
	io = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[504])))
	ip = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(ip)+76))
	if eg == 0 {
		goto b4
	}
	iq = m.T0[eg].(func(*base.Module, int32, int32, int32) int32)(m, v, ef, e)
	a = m.M
	eh = iq
b5:
	ei = 0
	if ei <= eh {
		goto b6
	}
	aS = v
	aT = ei
	aU = 523
	goto h
b4:
	ir = m.Env.PyObject_SetAttr(m, v, ef, e)
	a = m.M
	eh = ir
	goto b5
b6:
	ej = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ej {
		goto ar
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ek
	if ek != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ar:
	is = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[503])))
	it = *(*int32)(unsafe.Add(a, uint32(g)+4))
	em = *(*int32)(unsafe.Add(a, uint32(it)+72))
	if em == 0 {
		goto b7
	}
	iu = m.T0[em].(func(*base.Module, int32, int32) int32)(m, g, el)
	a = m.M
	w = iu
b8:
	if w != 0 {
		goto b9
	}
	E = e
	F = 524
	G = c
	H = 0
	goto d
b7:
	iv = m.Env.PyObject_GetAttr(m, g, el)
	a = m.M
	w = iv
	goto b8
b9:
	iw = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[505])))
	ix = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(ix)+76))
	if eo == 0 {
		goto ca
	}
	iy = m.T0[eo].(func(*base.Module, int32, int32, int32) int32)(m, w, en, c)
	a = m.M
	ep = iy
cb:
	eq = 0
	if eq <= ep {
		goto cc
	}
	aS = w
	aT = eq
	aU = 524
	goto h
ca:
	iz = m.Env.PyObject_SetAttr(m, w, en, c)
	a = m.M
	ep = iz
	goto cb
cc:
	er = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < er {
		goto as
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = es
	if es != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
as:
	iA = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[504])))
	iB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(iB)+76))
	if eu == 0 {
		goto cd
	}
	iC = m.T0[eu].(func(*base.Module, int32, int32, int32) int32)(m, g, et, e)
	a = m.M
	ev = iC
ce:
	ew = 0
	if ew <= ev {
		goto E
	}
	E = e
	F = 525
	G = c
	H = ew
	goto d
cd:
	iD = m.Env.PyObject_SetAttr(m, g, et, e)
	a = m.M
	ev = iD
	goto ce
bf:
	iG = m.G5
	if i == iG {
		goto p
	}
	eC = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[506])))
	cp = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[507])))
	iI = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, iH, cp, iI)
	a = m.M
	if aQ == 0 {
		goto cf
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eD {
		x = aQ
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eD + 1
	x = aQ
at:
	iM = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[508])))
	iN = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(iN)+72))
	if eH == 0 {
		goto cg
	}
	iO = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, x, eG)
	a = m.M
	o = iO
ch:
	if o != 0 {
		goto ba
	}
	eI = x
	eJ = i
	eK = 528
	eL = 0
	goto Z
cf:
	eE = m.Env.PyErr_Occurred(m)
	a = m.M
	if eE == 0 {
		goto au
	}
	iJ = m.G22
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = m.Env.PyErr_GivenExceptionMatches(m, eE, iK)
	a = m.M
	if iL != 0 {
		goto ci
	}
	N = e
	O = 528
	P = c
	Q = i
	R = bO
	goto c
au:
	eF = Fn11510(m, cp)
	a = m.M
	if eF != 0 {
		x = eF
		goto at
	}
	N = e
	O = 528
	P = c
	Q = i
	R = bO
	goto c
ci:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
cg:
	iP = m.Env.PyObject_GetAttr(m, x, eG)
	a = m.M
	o = iP
	goto ch
bb:
	iT = m.Env.PyObject_GetAttr(m, g, eP)
	a = m.M
	y = iT
	goto bc
bd:
	iU = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[502])))
	iV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(iV)+72))
	if eT == 0 {
		goto cj
	}
	iW = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, y, eS)
	a = m.M
	an = iW
ck:
	if an != 0 {
		goto cl
	}
	eU = 0
	aW = e
	aX = b
	aY = d
	aZ = y
	a0 = c
	a1 = i
	a2 = 528
	a3 = eU
	a4 = o
	a5 = eU
	goto N
cj:
	iX = m.Env.PyObject_GetAttr(m, y, eS)
	a = m.M
	an = iX
	goto ck
cl:
	eV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eV {
		goto av
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eW
	if eW != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
av:
	iY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	iZ = m.G12
	if iY == iZ {
		goto cm
	}
	e1 = b + 68
	ao = 0
	aR = o
	e2 = -2147483646
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	e3 = 0
	I = Fn11494(m, aR, e1, e2, e3)
	a = m.M
	if ao == e3 {
		goto I
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < e4 {
		goto I
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = e5
	if e5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
I:
	e6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e6 {
		goto aw
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = e7
	if e7 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aw:
	e8 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e8 {
		goto ax
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e9
	if e9 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ax:
	if I != 0 {
		goto co
	}
	N = e
	O = 528
	P = c
	Q = i
	R = 0
	goto c
cm:
	cq = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(o)+12))
	eX = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < eX {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = eX + 1
cp:
	eY = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < eY {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = eY + 1
cq:
	eZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eZ {
		goto ay
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e0
	if e0 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ay:
	e1 = b + 64
	ao = cr
	aR = cq
	e2 = 3
	goto cn
co:
	i0 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[503])))
	i1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(i1)+72))
	if fb == 0 {
		goto cr
	}
	i2 = m.T0[fb].(func(*base.Module, int32, int32) int32)(m, g, fa)
	a = m.M
	z = i2
cs:
	fc = 528
	if z != 0 {
		goto a7
	}
	aS = I
	aT = i
	aU = fc
	goto h
cr:
	i3 = m.Env.PyObject_GetAttr(m, g, fa)
	a = m.M
	z = i3
	goto cs
a8:
	i7 = m.Env.PyObject_SetAttr(m, z, fe, I)
	a = m.M
	fg = i7
	goto a9
a5:
	ja = m.G5
	if n == ja {
		goto t
	}
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[507])))
	J = Fn11493(m, jc)
	a = m.M
	if J != 0 {
		goto ct
	}
	N = e
	O = 531
	P = c
	Q = i
	R = n
	goto c
J:
	ap = e
	aq = cu
	ar = b
	as = d
	at = cv
	au = c
	av = i
	aw = cw
	ax = n
	ay = cx
	az = 0
	goto w
cu:
	ga = 531
	gb = 0
	if aV != 0 {
		bP = aV
		gc = K
		gd = i
		ge = ga
		gf = gb
		gg = n
		gh = V
		goto T
	}
	cu = V
	cv = K
	cw = ga
	cx = gb
	goto J
t:
	f7 = m.G5
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	if f8 <= 1073741823 {
		goto cv
	}
	X = e
	Y = b
	Z = d
	aa = f7
	ab = c
	ac = i
	ad = n
	goto o
ct:
	jd = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[508])))
	je = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(je)+72))
	if fy == 0 {
		goto cw
	}
	jf = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, J, fx)
	a = m.M
	p = jf
cx:
	if p != 0 {
		goto cy
	}
	bQ = e
	bR = b
	bS = d
	bT = c
	bU = i
	bV = 531
	bW = n
	bX = J
	goto a1
cw:
	jg = m.Env.PyObject_GetAttr(m, J, fx)
	a = m.M
	p = jg
	goto cx
cy:
	fz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fz {
		goto az
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fA
	if fA != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
az:
	jh = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[503])))
	ji = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(ji)+72))
	if fC == 0 {
		goto cz
	}
	jj = m.T0[fC].(func(*base.Module, int32, int32) int32)(m, g, fB)
	a = m.M
	A = jj
cA:
	fD = 531
	fE = 0
	if A != 0 {
		goto cB
	}
	cu = p
	cv = 0
	cw = fD
	cx = fE
	goto J
cz:
	jk = m.Env.PyObject_GetAttr(m, g, fB)
	a = m.M
	A = jk
	goto cA
cB:
	jl = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[500])))
	jm = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(jm)+72))
	if fG == 0 {
		goto cC
	}
	jn = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, A, fF)
	a = m.M
	K = jn
cD:
	if K != 0 {
		goto cE
	}
	ap = e
	aq = p
	ar = b
	as = d
	at = 0
	au = c
	av = i
	aw = fD
	ax = n
	ay = fE
	az = A
	goto w
cC:
	jo = m.Env.PyObject_GetAttr(m, A, fF)
	a = m.M
	K = jo
	goto cD
cE:
	fH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fH {
		goto aA
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fI
	if fI != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aA:
	jp = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jq = m.G12
	if jp == jq {
		goto cF
	}
	aV = 0
	fN = b + 64 | 4
	fO = -2147483646
	V = p
cG:
	jr = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jr
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	js = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[509])))
	if W == 0 {
		goto cu
	}
	fP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fP {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = fP + 1
cH:
	L = m.Env.PyObject_Vectorcall(m, V, fN, fO, W)
	a = m.M
	Fn11476(m, aV)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fQ {
		goto aB
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fR
	if fR != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aB:
	fS = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fS {
		goto aC
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fT
	if fT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aC:
	fU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fU {
		goto aD
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fV
	if fV != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aD:
	if L != 0 {
		goto cI
	}
	fW = m.G1
	Fn11507(m, fW+55897, 531, fW+2541)
	a = m.M
	X = e
	Y = b
	Z = d
	aa = 0
	ab = c
	ac = i
	ad = n
	goto o
cF:
	cs = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < fJ {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = fJ + 1
cJ:
	fK = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < fK {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = fK + 1
cK:
	fL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fL {
		goto aE
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fM
	if fM != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aE:
	aV = ct
	fN = b + 64
	fO = 3
	V = cs
	goto cG
cI:
	jt = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[503])))
	ju = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(ju)+72))
	if fY == 0 {
		goto cL
	}
	jv = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, g, fX)
	a = m.M
	B = jv
cM:
	if B != 0 {
		goto cN
	}
	bf = e
	bg = b
	bh = d
	bi = c
	bj = i
	bk = 531
	bl = n
	bm = L
	bn = 0
	goto O
cL:
	jw = m.Env.PyObject_GetAttr(m, g, fX)
	a = m.M
	B = jw
	goto cM
cN:
	jx = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[500])))
	jy = *(*int32)(unsafe.Add(a, uint32(B)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(jy)+76))
	if f0 == 0 {
		goto cO
	}
	jz = m.T0[f0].(func(*base.Module, int32, int32, int32) int32)(m, B, fZ, L)
	a = m.M
	f1 = jz
cP:
	f2 = 0
	if f2 <= f1 {
		goto cQ
	}
	cu = B
	cv = f2
	cw = 531
	cx = L
	goto J
cO:
	jA = m.Env.PyObject_SetAttr(m, B, fZ, L)
	a = m.M
	f1 = jA
	goto cP
cQ:
	f3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < f3 {
		goto aF
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = f4
	if f4 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aF:
	f5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < f5 {
		goto t
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = f6
	if f6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto t
cv:
	f9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f9))) = f8 + 1
	X = e
	Y = b
	Z = d
	aa = f9
	ab = c
	ac = i
	ad = n
	goto o
}
