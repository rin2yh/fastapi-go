//go:build !arm64 && !amd64

package p62

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p61"
	"unsafe"
)

func Fn401(m *base.Module, l0 int32) int32 {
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
	Fn412(m, bh+5953, d, bh+3625)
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
	m.Env.PyErr_SetString(m, ex, ev+116284)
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
	bo = m.Env.PyImport_AddModuleRef(m, bn+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[2]))) = bo
	if bo == 0 {
		c = aO
		d = 1
		goto a
	}
	bp = m.G1
	bq = m.Env.PyImport_AddModuleRef(m, bp+62459)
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
	eA = m.Env.PyObject_SetAttrString(m, ey, aP+93996, ez)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aR + 5958
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aR + 53884
	bt = b + 48
	eC = m.Env.PyOS_snprintf(m, bt, int32(200), aR+71310, b+bs)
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
	bz = m.Env.PyBytes_FromStringAndSize(m, by+122704, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[5]))) = bz
	if bz == 0 {
		c = bx
		d = 1
		goto a
	}
	bA = 0
	bB = m.G1
	bC = m.Env.PyUnicode_FromStringAndSize(m, bB+122704, bA)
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
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(eF+126448+aU))))
	O = bE
	aD = eG | 65280
	F = aU + 1
ap:
	if aD&1 == 0 {
		goto aq
	}
	eH = m.G1
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(eH+126448+F))))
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
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(eM+126144+aH))))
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
	bH = eJ + 126448 + F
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
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(eK+126448+F+2))))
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
	m.Env.PyErr_SetString(m, is, iq+70322)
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
	eY = *(*int32)(unsafe.Add(a, uint32(eX+900660+a2)))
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
	b1 = Fn402(m, 0, b0+735408, ag)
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
	fc = m.Env.PyDict_GetItemString(m, a4, fb+5958)
	a = m.M
	if fc != 0 {
		goto aF
	}
	b5 = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[0])))
	fe = m.Env.PyDict_SetItemString(m, a4, b5+5958, fd)
	a = m.M
	if fe < 0 {
		goto h
	}
aF:
	u = m.G1
	a5 = m.G9
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[18]))) = a5
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[19]))) = a5
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[20]))) = a5
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[21]))) = u + 901080
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[22]))) = u + 901036
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[23]))) = u + 900964
	ff = Fn403(m)
	a = m.M
	if ff < 0 {
		goto h
	}
	fg = Fn404(m)
	a = m.M
	if fg < 0 {
		goto h
	}
	H = 1
	fh = Fn405(m)
	a = m.M
	if 0 <= fh {
		goto aG
	}
	c = H
	d = 1
	goto a
av:
	eP = m.G1
	*(*int32)(unsafe.Add(a, uint32(eP+900660+aH+120))) = aJ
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
	P = Fn406(m, fj, b6, b6)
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
	Q = Fn406(m, fo, aK, aK)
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
	I = Fn406(m, ft, b+48, 1)
	a = m.M
	if I == 0 {
		c = 1
		d = 8
		goto a
	}
	cf = 8
	fu = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[26])))
	R = Fn407(m, I, cg)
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
	J = Fn406(m, fz, b+48, 1)
	a = m.M
	if J == 0 {
		c = 1
		d = 9
		goto a
	}
	cm = 9
	fA = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[28])))
	S = Fn407(m, J, cn)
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
	t = Fn406(m, fG, b+48, 2)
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
	T = Fn407(m, t, cu)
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
	U = Fn407(m, t, ct)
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
	K = Fn406(m, fO, b+48, 1)
	a = m.M
	if K == 0 {
		c = 1
		d = 13
		goto a
	}
	cC = 13
	fP = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[33])))
	V = Fn407(m, K, cD)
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
	L = Fn406(m, fU, b+48, 1)
	a = m.M
	if L == 0 {
		c = 1
		d = 14
		goto a
	}
	cJ = 14
	fV = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[35])))
	W = Fn407(m, L, cK)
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
	z = Fn408(m, f0)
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
	ah = Fn408(m, f6)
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
	X = Fn409(m, N, b+52, -2147483647)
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
	A = Fn410(m, ai+735296, gd, ge, gf, gg)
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
	ak = Fn408(m, gm)
	a = m.M
	if ak == 0 {
		n = c6
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	Y = Fn409(m, ak, b+52, -2147483648)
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
	B = Fn410(m, al+735312, gx, gy, gz, gA)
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
	w = Fn410(m, an+735328, gO, gP, gQ, gR)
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
	x = Fn410(m, aq+735344, g9, ha, hb, hc)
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
	C = Fn410(m, as+735360, hl, hm, hn, ho)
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
	D = Fn410(m, au+735376, hz, hA, hB, hC)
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
	E = Fn410(m, aw+735392, hN, hO, hP, hQ)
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
	ay = Fn408(m, hW)
	a = m.M
	if ay == 0 {
		n = dL
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hY
	Z = Fn409(m, ay, b+52, -2147483647)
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
	az = Fn408(m, h3)
	a = m.M
	if az == 0 {
		n = dR
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h5
	aa = Fn409(m, az, b+52, -2147483647)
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
	aA = Fn408(m, ia)
	a = m.M
	if aA == 0 {
		n = dX
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ic
	ab = Fn409(m, aA, b+52, -2147483647)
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
	ac = Fn411(m, b+48, 7)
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
	m.Env.PyErr_SetString(m, iA, iy+5953)
	a = m.M
	goto f
ak:
	es = 0
	goto al
}
func Fn546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, x, b, y, d, l, i, n, z, o, A, B, p, C, D, e int32
	var E, F, G, j, q, H, r, I, J, f, s, K, t, L, N, g int32
	var O, P, Q, h, u, v, w, c int32
	var R int64
	_, _ = G, Q
	k = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	y = m.G1
	R = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	if l3 == k {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	l = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 7671
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 122704
	O = m.G10
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, g+122245, b)
	a = m.M
a:
	w = m.G1
	Fn487(m, w+7625, 52, w+1194)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	H = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < r {
		goto i
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(I))) = r + 1
i:
	J = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = J
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	K = m.G5
	if 1073741823 < s {
		c = K
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	L = m.G5
	if t != 0 {
		c = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	N = m.G5
	c = N
	goto b
e:
	if l2 != 1 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	goto d
f:
	B = m.G1
	p = 0
	C = Fn532(m, l3, l, b+64, b+76, l2, d, B+7671, p)
	a = m.M
	if C < p {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 7671
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 122704
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, e+122245, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	z = m.G1
	o = 0
	A = Fn532(m, l3, l, b+64, b+76, l2, d, z+7671, o)
	a = m.M
	if o <= A {
		goto d
	}
	goto c
	goto c
}
func Fn1958(m *base.Module, l0 int32) int32 {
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
	bR = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[76])))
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
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[76]))) = l0
	aR = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[77]))) = aR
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
	bW = m.Env.PyImport_AddModuleRef(m, bV+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[78]))) = bW
	if bW == 0 {
		F = aS
		goto e
	}
	bX = m.G1
	bY = m.Env.PyImport_AddModuleRef(m, bX+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[79]))) = bY
	if bY == 0 {
		F = aS
		goto e
	}
	bZ = 0
	be = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[76])))
	fG = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[78])))
	fH = m.Env.PyObject_SetAttrString(m, fF, be+93996, fG)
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
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bg + 13136
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bg + 53884
	b1 = d + 48
	fJ = m.Env.PyOS_snprintf(m, b1, int32(200), bg+71310, d+b0)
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
	*(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[80]))) = b3
	if b3 == bi {
		F = bi
		goto e
	}
	bj = 0
	b4 = m.G1
	b5 = m.Env.PyBytes_FromStringAndSize(m, b4+122704, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[81]))) = b5
	if b5 == bj {
		F = bj
		goto e
	}
	bk = 0
	b6 = m.G1
	b7 = m.Env.PyUnicode_FromStringAndSize(m, b6+122704, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[82]))) = b7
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
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(fM+210128+bm))))
	Z = b9
	aT = fN | 65280
	O = bm + 1
au:
	if aT&1 == 0 {
		goto av
	}
	fO = m.G1
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(fO+210128+O))))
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
	m.Env.PyErr_SetString(m, fE, fC+116447)
	a = m.M
	bQ = -1
	goto u
g:
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[76])))
	if jn != 0 {
		goto ay
	}
	fz = -1
az:
	bQ = fz
	goto u
a:
	je = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[76])))
	if fv == 0 {
		goto aA
	}
	jf = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[77])))
	if c^1|base.B2i32(jg == 0) != 0 {
		bd = fv
		goto aB
	}
	bP = m.G1
	Fn1979(m, bP+13131, b, bP+1287)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[76])))
	if fw == 0 {
		goto g
	}
	bd = fw
aB:
	jh = m.G1
	*(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[76]))) = 0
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
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(fT+209600+aX))))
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
	cc = fQ + 210128 + O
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
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(fR+210128+O+2))))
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
	m.Env.PyErr_SetString(m, jd, jb+70322)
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
	*(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[83]))) = ck
	if ck == 0 {
		goto h
	}
	fY = m.G1
	cl = 2
	cm = m.Env.PyBytes_FromStringAndSize(m, aa+cl, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[84]))) = cm
	if cm == 0 {
		goto h
	}
	fZ = m.G1
	cn = m.Env.PyBytes_FromStringAndSize(m, aa+4, int32(52))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[85]))) = cn
	if cn == 0 {
		goto h
	}
	f0 = m.G1
	co = m.Env.PyBytes_FromStringAndSize(m, aa+56, int32(63))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[86]))) = co
	if co == 0 {
		goto h
	}
	f1 = m.G1
	cp = m.Env.PyBytes_FromStringAndSize(m, aa+119, int32(413))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[87]))) = cp
	if cp == 0 {
		goto h
	}
	f2 = m.G1
	cq = m.Env.PyBytes_FromStringAndSize(m, aa+532, int32(114))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[88]))) = cq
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
	f4 = *(*int32)(unsafe.Add(a, uint32(f3+913252+bu)))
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
	*(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[89]))) = cu
	if cu == 0 {
		b = a1
		c = a0
		goto a
	}
	f7 = m.G1
	cv = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[90]))) = cv
	if cv == 0 {
		b = a1
		c = a0
		goto a
	}
	f8 = m.G1
	cw = m.Env.PyLong_FromLong(m, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[91]))) = cw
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
	cz = Fn1959(m, 0, cy+758672, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[92]))) = cz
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
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[92])))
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
	*(*int32)(unsafe.Add(a, uint32(fW+913252+aX+152))) = aZ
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
	gf = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[92])))
	cD = Fn1959(m, gf, bv+758760, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[93]))) = cD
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
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[94])))
	if gi == 0 {
		goto aN
	}
	bw = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[76])))
	gk = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[95])))
	gl = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[96])))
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
	gp = m.Env.PyDict_GetItemString(m, bx, gn+13136)
	a = m.M
	if gp != 0 {
		goto aO
	}
	cE = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[76])))
	gr = m.Env.PyDict_SetItemString(m, bx, cE+13136, gq)
	a = m.M
	if gr < 0 {
		goto c
	}
aO:
	gs = Fn1960(m)
	a = m.M
	if gs < 0 {
		goto c
	}
	gt = Fn1961(m)
	a = m.M
	if gt < 0 {
		goto c
	}
	gu = Fn1962(m)
	a = m.M
	if gu < 0 {
		goto c
	}
	gv = Fn1963(m)
	a = m.M
	if gv < 0 {
		goto c
	}
	gw = Fn1964(m)
	a = m.M
	if gw < 0 {
		goto c
	}
	gx = Fn1965(m)
	a = m.M
	if gx < 0 {
		goto c
	}
	A = 1
	gy = Fn1966(m)
	a = m.M
	if gy < 0 {
		F = A
		goto e
	}
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[97])))
	cF = 0
	ab = Fn1967(m, gA, cF, cF)
	a = m.M
	if ab == 0 {
		b = 4
		c = A
		goto a
	}
	cG = 0
	cH = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[77])))
	gC = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[97])))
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
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[98])))
	ac = Fn1967(m, gF, by, by)
	a = m.M
	if ac == 0 {
		b = 5
		c = A
		goto a
	}
	cK = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[77])))
	gH = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[98])))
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
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[99])))
	ad = Fn1967(m, gK, bz, bz)
	a = m.M
	if ad == 0 {
		b = 6
		c = A
		goto a
	}
	cN = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[77])))
	gM = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[99])))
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
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[100])))
	ae = Fn1967(m, gP, bA, bA)
	a = m.M
	if ae == 0 {
		b = 7
		c = A
		goto a
	}
	cQ = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[77])))
	gR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[100])))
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
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[101])))
	af = Fn1967(m, gU, bB, bB)
	a = m.M
	if af == 0 {
		b = 8
		c = A
		goto a
	}
	cT = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[77])))
	gW = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[101])))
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
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[102])))
	ag = Fn1967(m, gZ, a2, a2)
	a = m.M
	if ag == 0 {
		b = 9
		c = A
		goto a
	}
	cW = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[77])))
	g1 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[102])))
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
	g3 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[104])))
	P = Fn1967(m, g4, d+48, 1)
	a = m.M
	if P == 0 {
		b = 10
		c = 1
		goto a
	}
	c0 = 10
	g5 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[103])))
	ah = Fn1968(m, P, c1)
	a = m.M
	if ah == 0 {
		i = c0
		j = P
		k = a2
		goto b
	}
	c2 = 0
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[77])))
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
	g9 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[106])))
	Q = Fn1967(m, ha, d+48, 1)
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
	c9 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[105])))
	ai = Fn1968(m, Q, c9)
	a = m.M
	if ai == 0 {
		a5 = c8
		a6 = Q
		goto j
	}
	da = 0
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[77])))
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
	jo = *(*int64)(unsafe.Add(a, uint32(df)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = jo
	hf = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[98])))
	D = Fn1967(m, hf, d+48, 2)
	a = m.M
	if D == 0 {
		b = 12
		c = 1
		goto a
	}
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[108])))
	a3 = 12
	di = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[107])))
	aj = Fn1968(m, D, di)
	a = m.M
	if aj == 0 {
		a5 = a3
		a6 = D
		goto j
	}
	dj = 0
	hg = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[77])))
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
	ak = Fn1968(m, D, dh)
	a = m.M
	if ak == 0 {
		a5 = a3
		a6 = D
		goto j
	}
	dm = 0
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[77])))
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
	hm = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[110])))
	R = Fn1967(m, hn, d+48, 1)
	a = m.M
	if R == 0 {
		b = 13
		c = 1
		goto a
	}
	ds = 13
	ho = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[109])))
	al = Fn1968(m, R, dt)
	a = m.M
	if al == 0 {
		a5 = ds
		a6 = R
		goto j
	}
	du = 0
	hp = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[77])))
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
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[100])))
	H = Fn1969(m, ht)
	a = m.M
	if H == 0 {
		goto S
	}
	hu = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[111])))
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
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[95])))
	at = Fn1969(m, hz)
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
	am = Fn1970(m, S, d+52, -2147483647)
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
	hA = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[77])))
	hB = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[112])))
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
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[101])))
	I = Fn1969(m, hE)
	a = m.M
	if I == 0 {
		b = 17
		c = 1
		goto a
	}
	hF = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[113])))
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
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[114])))
	hL = m.Env.PyObject_RichCompare(m, T, hK, int32(5))
	a = m.M
	dP = Fn1971(m, hL)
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
	hM = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[116])))
	U = Fn1967(m, hN, d+48, 1)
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
	dT = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[115])))
	an = Fn1968(m, U, dT)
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
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[77])))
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
	hS = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[117])))
	hT = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[118])))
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
	hV = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[119])))
	hW = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[120])))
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
	hY = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[121])))
	hZ = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[122])))
	h0 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[77])))
	h1 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[123])))
	J = Fn1972(m, au+758608, d4, hY, hZ, h0, h1)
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
	h3 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[77])))
	h4 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[121])))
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
	h6 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[117])))
	h7 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[118])))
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
	h9 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[119])))
	ia = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[124])))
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
	ic = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[125])))
	id = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[122])))
	ie = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[77])))
	ig = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[126])))
	K = Fn1972(m, aw+758624, bG, ic, id, ie, ig)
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
	ii = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[77])))
	ij = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[125])))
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
	il = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[127])))
	im = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[128])))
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
	io = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[129])))
	ip = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[130])))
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
	ir = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[117])))
	is = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[131])))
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
	iu = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[119])))
	iv = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[132])))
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
	ix = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[133])))
	iy = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[122])))
	iz = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[77])))
	iA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[134])))
	L = Fn1972(m, az+758640, ep, ix, iy, iz, iA)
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
	iC = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[77])))
	iD = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[133])))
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
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[103])))
	ao = Fn1969(m, iG)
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
	e = Fn1973(m, g)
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
	h = Fn1974(m, e)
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
	eB = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[135])))
	iH = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[122])))
	iI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[136])))
	f = Fn1975(m, h, e, eB, eB, iH, iI)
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
	iK = m.Env.PyDict_SetItemString(m, f, iJ+95045, g)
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
	iL = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[137])))
	iM = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[109])))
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
	iO = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[119])))
	iP = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[138])))
	iQ = m.Env.PyDict_SetItem(m, E, iO, iP)
	a = m.M
	if iQ < 0 {
		goto T
	}
	aC = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[139])))
	iS = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[122])))
	iT = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[77])))
	iU = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[140])))
	G = Fn1972(m, aC+758656, 2, iR, iS, iT, iU)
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
	V = Fn1976(m, G)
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
	iY = m.G9
	iZ = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[141])))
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
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[135])))
	N = Fn1977(m, h, i3, e, f)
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
	Fn1978(m, u, N)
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
	i5 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[77])))
	i6 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[135])))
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
	i8 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[77])))
	i9 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[142])))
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
	m.Env.PyErr_SetString(m, jl, jj+13131)
	a = m.M
	goto g
ay:
	fz = 0
	goto az
}
func Fn2432(m *base.Module) int32 {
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
	bY = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[145])))
	b1 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[146])))
	b2 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[147])))
	aF = Fn2453(m, b+284, b+288, b0, b1, b2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[148]))) = aF
	if aF == 0 {
		goto a
	}
	p = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[145])))
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[152])))
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[153])))
	aG = Fn2453(m, b+280, b+288, b6, b7, b8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[154]))) = aG
	if aG == 0 {
		goto a
	}
	q = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b9
	aH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aH
	ca = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[145])))
	cc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[152])))
	cd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[156])))
	aI = Fn2453(m, b+276, b+288, cb, cc, cd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[157]))) = aI
	if aI == 0 {
		goto a
	}
	ak = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[145])))
	ch = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[146])))
	ci = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[160])))
	aJ = Fn2453(m, b+272, b+288, cg, ch, ci, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[161]))) = aJ
	if aJ == 0 {
		goto a
	}
	al = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[145])))
	cm = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[152])))
	cn = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[163])))
	aK = Fn2453(m, b+268, b+288, cl, cm, cn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[164]))) = aK
	if aK == 0 {
		goto a
	}
	r = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = co
	aL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aL
	cp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[145])))
	cr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[152])))
	cs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[166])))
	aM = Fn2453(m, b+264, b+288, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[167]))) = aM
	if aM == 0 {
		goto a
	}
	s = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[145])))
	cx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[146])))
	cy = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[171])))
	aN = Fn2453(m, b+260, b+288, cw, cx, cy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[172]))) = aN
	if aN == 0 {
		goto a
	}
	t = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[145])))
	cD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[176])))
	cE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[177])))
	aO = Fn2453(m, b+256, b+288, cC, cD, cE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[178]))) = aO
	if aO == 0 {
		goto a
	}
	u = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[145])))
	cJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[180])))
	cK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[181])))
	aP = Fn2453(m, b+252, b+288, cI, cJ, cK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[182]))) = aP
	if aP == 0 {
		goto a
	}
	v = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[145])))
	cP = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[184])))
	cQ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[181])))
	aQ = Fn2453(m, b+248, b+288, cO, cP, cQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[185]))) = aQ
	if aQ == 0 {
		goto a
	}
	w = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[145])))
	cV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[187])))
	cW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[181])))
	aR = Fn2453(m, b+244, b+288, cU, cV, cW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[188]))) = aR
	if aR == 0 {
		goto a
	}
	x = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[145])))
	c1 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[190])))
	c2 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[181])))
	aS = Fn2453(m, b+240, b+288, c0, c1, c2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[191]))) = aS
	if aS == 0 {
		goto a
	}
	y = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[145])))
	c7 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[193])))
	c8 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[177])))
	aT = Fn2453(m, b+236, b+288, c6, c7, c8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[194]))) = aT
	if aT == 0 {
		goto a
	}
	am = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = da
	db = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[145])))
	dc = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[196])))
	dd = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[197])))
	aU = Fn2453(m, b+232, b+288, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[198]))) = aU
	if aU == 0 {
		goto a
	}
	an = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = de
	df = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[145])))
	dh = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[200])))
	di = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[201])))
	aV = Fn2453(m, b+228, b+288, dg, dh, di, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[202]))) = aV
	if aV == 0 {
		goto a
	}
	z = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[145])))
	dn = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[204])))
	do = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[181])))
	aW = Fn2453(m, b+224, b+288, dm, dn, do, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[205]))) = aW
	if aW == 0 {
		goto a
	}
	A = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[145])))
	dt = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[207])))
	du = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[208])))
	aX = Fn2453(m, b+220, b+288, ds, dt, du, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[209]))) = aX
	if aX == 0 {
		goto a
	}
	ao = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[145])))
	dy = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[211])))
	dz = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[181])))
	aY = Fn2453(m, b+216, b+288, dx, dy, dz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[212]))) = aY
	if aY == 0 {
		goto a
	}
	ap = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[145])))
	dD = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[214])))
	dE = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[208])))
	aZ = Fn2453(m, b+212, b+288, dC, dD, dE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[215]))) = aZ
	if aZ == 0 {
		goto a
	}
	aq = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[145])))
	dI = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[217])))
	dJ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[218])))
	a0 = Fn2453(m, b+208, b+288, dH, dI, dJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[219]))) = a0
	if a0 == 0 {
		goto a
	}
	B = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[145])))
	dO = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[221])))
	dP = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[177])))
	a1 = Fn2453(m, b+204, b+288, dN, dO, dP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[222]))) = a1
	if a1 == 0 {
		goto a
	}
	C = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[145])))
	dU = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[224])))
	dV = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[177])))
	a2 = Fn2453(m, b+200, b+288, dT, dU, dV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[225]))) = a2
	if a2 == 0 {
		goto a
	}
	D = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[145])))
	d0 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[227])))
	d1 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[181])))
	a3 = Fn2453(m, b+196, b+288, dZ, d0, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[228]))) = a3
	if a3 == 0 {
		goto a
	}
	ar = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[145])))
	d5 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[230])))
	d6 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[231])))
	a4 = Fn2453(m, b+192, b+288, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[232]))) = a4
	if a4 == 0 {
		goto a
	}
	as = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[145])))
	ea = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[234])))
	eb = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[235])))
	a5 = Fn2453(m, b+188, b+288, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[236]))) = a5
	if a5 == 0 {
		goto a
	}
	E = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[145])))
	eg = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[238])))
	eh = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[181])))
	a6 = Fn2453(m, b+184, b+288, ef, eg, eh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[239]))) = a6
	if a6 == 0 {
		goto a
	}
	F = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[145])))
	em = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[241])))
	en = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[177])))
	a7 = Fn2453(m, b+180, b+288, el, em, en, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[242]))) = a7
	if a7 == 0 {
		goto a
	}
	G = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[145])))
	es = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[244])))
	et = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[177])))
	a8 = Fn2453(m, b+176, b+288, er, es, et, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[245]))) = a8
	if a8 == 0 {
		goto a
	}
	H = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[145])))
	ey = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[247])))
	ez = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[177])))
	a9 = Fn2453(m, b+172, b+288, ex, ey, ez, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[248]))) = a9
	if a9 == 0 {
		goto a
	}
	at = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[145])))
	eD = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[250])))
	eE = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[235])))
	ba = Fn2453(m, b+168, b+288, eC, eD, eE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[251]))) = ba
	if ba == 0 {
		goto a
	}
	I = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[145])))
	eJ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[253])))
	eK = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[177])))
	bb = Fn2453(m, b+164, b+288, eI, eJ, eK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[254]))) = bb
	if bb == 0 {
		goto a
	}
	au = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[145])))
	eO = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[256])))
	eP = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[235])))
	bc = Fn2453(m, b+160, b+288, eN, eO, eP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[257]))) = bc
	if bc == 0 {
		goto a
	}
	J = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[145])))
	eU = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[259])))
	eV = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[181])))
	bd = Fn2453(m, b+156, b+288, eT, eU, eV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[260]))) = bd
	if bd == 0 {
		goto a
	}
	K = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[145])))
	e0 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[262])))
	e1 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[181])))
	be = Fn2453(m, b+152, b+288, eZ, e0, e1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[263]))) = be
	if be == 0 {
		goto a
	}
	L = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[145])))
	e6 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[265])))
	e7 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[177])))
	bf = Fn2453(m, b+148, b+288, e5, e6, e7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[266]))) = bf
	if bf == 0 {
		goto a
	}
	N = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[145])))
	fc = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[268])))
	fd = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[177])))
	bg = Fn2453(m, b+144, b+288, fb, fc, fd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[269]))) = bg
	if bg == 0 {
		goto a
	}
	O = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[145])))
	fi = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[271])))
	fj = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[177])))
	bh = Fn2453(m, b+140, b+288, fh, fi, fj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[272]))) = bh
	if bh == 0 {
		goto a
	}
	j = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[145])))
	fp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[275])))
	fq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[276])))
	bi = Fn2453(m, b+136, b+288, fo, fp, fq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[277]))) = bi
	if bi == 0 {
		goto a
	}
	P = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[145])))
	fv = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[279])))
	fw = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[181])))
	bj = Fn2453(m, b+132, b+288, fu, fv, fw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[280]))) = bj
	if bj == 0 {
		goto a
	}
	f = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145])))
	fD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[283])))
	fE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[284])))
	bk = Fn2453(m, b+128, b+288, fC, fD, fE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[285]))) = bk
	if bk == 0 {
		goto a
	}
	Q = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[145])))
	fJ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[287])))
	fK = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[288])))
	bl = Fn2453(m, b+124, b+288, fI, fJ, fK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[289]))) = bl
	if bl == 0 {
		goto a
	}
	R = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[145])))
	fP = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[291])))
	fQ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[292])))
	bm = Fn2453(m, b+120, b+288, fO, fP, fQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[293]))) = bm
	if bm == 0 {
		goto a
	}
	g = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[145])))
	fX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[296])))
	fY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[297])))
	bn = Fn2453(m, b+116, b+288, fW, fX, fY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[298]))) = bn
	if bn == 0 {
		goto a
	}
	k = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[145])))
	f4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[301])))
	f5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[302])))
	bo = Fn2453(m, b+112, b+288, f3, f4, f5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[303]))) = bo
	if bo == 0 {
		goto a
	}
	e = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145])))
	gd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[308])))
	ge = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[309])))
	bp = Fn2453(m, b+108, b+288, gc, gd, ge, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[310]))) = bp
	if bp == 0 {
		goto a
	}
	l = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[145])))
	gk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[314])))
	gl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[315])))
	bq = Fn2453(m, b+104, b+288, gj, gk, gl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[316]))) = bq
	if bq == 0 {
		goto a
	}
	d = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gq
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aA
	gr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145])))
	gt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[322])))
	gu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[323])))
	gv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gv
	br = Fn2453(m, b+100, b+288, gs, gt, gu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[325]))) = br
	if br == 0 {
		goto a
	}
	S = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[145])))
	gA = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[327])))
	gB = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[328])))
	bs = Fn2453(m, b+96, b+288, gz, gA, gB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[329]))) = bs
	if bs == 0 {
		goto a
	}
	av = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[145])))
	gF = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[331])))
	gG = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[332])))
	bt = Fn2453(m, b+92, b+288, gE, gF, gG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[333]))) = bt
	if bt == 0 {
		goto a
	}
	aw = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[145])))
	gK = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[335])))
	gL = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[336])))
	bu = Fn2453(m, b+88, b+288, gJ, gK, gL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[337]))) = bu
	if bu == 0 {
		goto a
	}
	h = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gO
	aB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aB
	gP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[145])))
	gR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[322])))
	gS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[341])))
	bv = Fn2453(m, b+84, b+288, gQ, gR, gS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[342]))) = bv
	if bv == 0 {
		goto a
	}
	T = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[145])))
	gX = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[327])))
	gY = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[328])))
	bw = Fn2453(m, b+80, b+288, gW, gX, gY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[344]))) = bw
	if bw == 0 {
		goto a
	}
	ax = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[145])))
	g2 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[331])))
	g3 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[332])))
	bx = Fn2453(m, b+76, b+288, g1, g2, g3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[346]))) = bx
	if bx == 0 {
		goto a
	}
	ay = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[145])))
	g7 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[335])))
	g8 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[336])))
	by = Fn2453(m, b+72, b+288, g6, g7, g8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[348]))) = by
	if by == 0 {
		goto a
	}
	i = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[145])))
	hf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[322])))
	hg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[350])))
	bz = Fn2453(m, b+68, b+288, he, hf, hg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[351]))) = bz
	if bz == 0 {
		goto a
	}
	U = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[145])))
	hl = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[327])))
	hm = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[353])))
	bA = Fn2453(m, b+64, b+288, hk, hl, hm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[354]))) = bA
	if bA == 0 {
		goto a
	}
	n = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ho
	bB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bB
	hp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[145])))
	hr = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[331])))
	hs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[356])))
	bC = Fn2453(m, b+60, b+288, hq, hr, hs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[357]))) = bC
	if bC == 0 {
		goto a
	}
	V = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[145])))
	hx = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[335])))
	hy = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[360])))
	bD = Fn2453(m, b+56, b+288, hw, hx, hy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[361]))) = bD
	if bD == 0 {
		goto a
	}
	W = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[145])))
	hD = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[363])))
	hE = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[364])))
	bE = Fn2453(m, b+52, b+288, hC, hD, hE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[365]))) = bE
	if bE == 0 {
		goto a
	}
	X = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[145])))
	hJ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[367])))
	hK = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[364])))
	bF = Fn2453(m, b+48, b+288, hI, hJ, hK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[368]))) = bF
	if bF == 0 {
		goto a
	}
	o = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[145])))
	hQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[370])))
	hR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[371])))
	bG = Fn2453(m, b+44, b+288, hP, hQ, hR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[372]))) = bG
	if bG == 0 {
		goto a
	}
	Y = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[145])))
	hW = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[374])))
	hX = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[375])))
	bH = Fn2453(m, b+40, b+288, hV, hW, hX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[376]))) = bH
	if bH == 0 {
		goto a
	}
	Z = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[145])))
	h2 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[378])))
	h3 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[375])))
	bI = Fn2453(m, b+36, b+288, h1, h2, h3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[379]))) = bI
	if bI == 0 {
		goto a
	}
	aa = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[145])))
	h8 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[381])))
	h9 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[364])))
	bJ = Fn2453(m, b+32, b+288, h7, h8, h9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[382]))) = bJ
	if bJ == 0 {
		goto a
	}
	ab = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[145])))
	ie = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[384])))
	ig = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[364])))
	bK = Fn2453(m, b+28, b+288, id, ie, ig, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[385]))) = bK
	if bK == 0 {
		goto a
	}
	ac = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[145])))
	il = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[387])))
	im = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[364])))
	bL = Fn2453(m, b+24, b+288, ik, il, im, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[388]))) = bL
	if bL == 0 {
		goto a
	}
	ad = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = in
	io = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[145])))
	ir = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[390])))
	is = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[364])))
	bM = Fn2453(m, b+20, b+288, iq, ir, is, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[391]))) = bM
	if bM == 0 {
		goto a
	}
	ae = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[145])))
	ix = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[393])))
	iy = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[364])))
	bN = Fn2453(m, b+16, b+288, iw, ix, iy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[394]))) = bN
	if bN == 0 {
		goto a
	}
	af = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[145])))
	iD = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[396])))
	iE = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[375])))
	bO = Fn2453(m, b+12, b+288, iC, iD, iE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[397]))) = bO
	if bO == 0 {
		goto a
	}
	ag = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[145])))
	iJ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[399])))
	iK = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[364])))
	bP = Fn2453(m, b+8, b+288, iI, iJ, iK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[400]))) = bP
	if bP == 0 {
		goto a
	}
	ah = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[145])))
	iP = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[402])))
	iQ = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[364])))
	bQ = Fn2453(m, b+4, b+288, iO, iP, iQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[403]))) = bQ
	if bQ == 0 {
		goto a
	}
	ai = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[145])))
	iV = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[405])))
	iW = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[364])))
	bR = Fn2453(m, b, b+288, iU, iV, iW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[406]))) = bR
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
func Fn2988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cJ, ha, b, hb, bG, bH, cK, bI, hc, hd, F, a1, he, hf, hg, a2 int32
	var cL, c, cM, p, hh, hi, u, cN, cO, a3, hj, hk, hl, cP, cQ, hm int32
	var hn, ho, hp, cR, cS, cT, cU, cV, cW, hq, cX, hr, cY, hs, ht, q int32
	var hu, hv, hw, hx, cZ, c0, c1, c2, c3, c4, hy, bJ, hz, aw, c5, c6 int32
	var hA, hB, hC, c7, hD, c8, hE, c9, hF, hG, r, hH, hI, hJ, hK, da int32
	var db, dc, dd, de, df, hL, a4, hM, v, dg, dh, hN, hO, hP, di, dj int32
	var dk, hQ, hR, hS, dl, w, hT, dm, hU, dn, hV, hW, x, do, dp, hX int32
	var hY, bK, bL, dq, dr, ds, dt, du, ax, V, dv, bM, dw, dx, dy, dz int32
	var dA, y, hZ, dB, h0, dC, h1, h2, i, dD, dE, dF, h3, dG, h4, dH int32
	var h5, h6, W, a5, h7, h8, dI, dJ, dK, dL, dM, dN, dO, e, h9, dP int32
	var ia, dQ, ib, ic, s, id, ie, ig, ih, dR, dS, dT, dU, dV, dW, ay int32
	var dX, dY, dZ, d0, ii, ij, d1, d2, d3, d4, d5, d6, ik, bN, il, az int32
	var d7, d8, im, in, io, d9, z, ip, ea, iq, eb, ir, is, t, ec, ed int32
	var ee, it, iu, f, ef, bO, eg, eh, ei, ej, iv, iw, ek, el, a6, em int32
	var ix, bP, a7, en, iy, eo, bQ, ep, eq, aA, iz, iA, iB, iC, bR, er int32
	var es, et, iD, iE, iF, a8, eu, a9, ev, bS, ew, ex, bT, ey, ez, aB int32
	var aC, aD, eA, eB, j, eC, eD, iG, iH, ba, X, eE, iI, Y, iJ, aE int32
	var eF, iK, iL, eG, eH, eI, eJ, eK, eL, eM, d, k, l, iM, iN, iO int32
	var iP, eN, eO, eP, eQ, iQ, eR, iR, eS, iS, iT, Z, bU, iU, iV, eT int32
	var eU, eV, eW, eX, bV, eY, iW, eZ, iX, e0, iY, iZ, A, bb, i0, e1 int32
	var i1, e2, i2, i3, aa, e3, e4, e5, i4, i5, n, e6, e7, e8, e9, fa int32
	var i6, fb, i7, fc, i8, i9, ab, ja, jb, bc, fd, fe, ff, fg, fh, fi int32
	var fj, jc, jd, fk, fl, fm, aF, aG, bW, bX, bY, fn, fo, je, jf, jg int32
	var jh, ji, bZ, b0, b1, aH, B, jj, fp, jk, fq, jl, jm, o, b2, b3 int32
	var ac, fr, fs, ft, fu, jn, b4, jo, aI, fv, fw, jp, jq, jr, fx, C int32
	var js, fy, jt, fz, ju, jv, D, fA, fB, fC, jw, jx, b5, b6, fD, fE int32
	var fF, fG, aJ, ad, fH, fI, b7, aK, fJ, fK, fL, fM, jy, jz, ae, fN int32
	var fO, fP, fQ, fR, fS, bd, fT, af, fU, fV, fW, jA, fX, jB, fY, jC int32
	var jD, G, fZ, f0, jE, f1, jF, f2, jG, jH, ag, be, jI, jJ, f3, f4 int32
	var f5, f6, f7, f8, f9, b8, b9, ga, gb, gc, gd, ge, gf, gg, gh, gi int32
	var g, h, gj, bf, ca, gk, gl, gm, gn, gp, gq, gr, cb, cc, ah, gs int32
	var gt, gu, cd, ce, cf, cg, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE int32
	var gF, gG, gH, gI, gJ, aL, H, aM, aN, aO, aP, aQ, aR, aS, gK, gL int32
	var ch, ci, cj, ck, cl, cm, cn, co, aT, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, aU, gM, gN, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, gO, gP, ai, aj, ak, al, am int32
	var an, ao, ap, aq, bq, br, bs, bt, bu, bv, bw, bx, by, gQ, gR, aV int32
	var aW, I, aX, aY, aZ, bz, J, gS, gT, gU, gV, gW, cI, K, L, N int32
	var O, P, Q, gX, gY, ar, as, at, au, av, bA, bB, bC, bD, bE, gZ int32
	var g0, R, S, T, U, g1, g2, g3, g4, g5, g6, E, bF, g7, g8, g9 int32
	var a0 int32
	var jK int64
	_, _, _, _, _ = hg, hl, iC, iF, ji
	cJ = 0
	ha = m.G0
	b = ha - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cJ
	hb = m.G1
	jK = *(*int64)(unsafe.Add(a, uint32(hb)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jK
	if l3 == cJ {
		goto A
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bG < 0 {
		goto b
	}
	if bG == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto aU
	default:
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	a3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3 + 58681
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a3 + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3 + 122704
	hj = m.G10
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = m.Env.PyErr_Format(m, hk, a3+122245, b+48)
	a = m.M
b:
	g9 = m.G1
	Fn2709(m, g9+58668, 1093, g9+4148)
	a = m.M
	a0 = 0
i:
	m.G0 = b + 128
	return a0
c:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bF == 0 {
		a0 = E
		goto i
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < g7 {
		a0 = E
		goto i
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = g8
	if g8 != 0 {
		a0 = E
		goto i
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	a0 = E
	goto i
j:
	if U == 0 {
		goto m
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < g1 {
		goto m
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = g2
	if g2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
m:
	if T == 0 {
		goto n
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < g3 {
		goto n
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = g4
	if g4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	if R == 0 {
		E = S
		goto c
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < g5 {
		E = S
		goto c
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = g6
	if g6 != 0 {
		E = S
		goto c
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	E = S
	goto c
C:
	gZ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gZ {
		R = bB
		S = bC
		T = bD
		U = bE
		goto j
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = g0
	if g0 != 0 {
		R = bB
		S = bC
		T = bD
		U = bE
		goto j
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	R = bB
	S = bC
	T = bD
	U = bE
	goto j
d:
	if ar == 0 {
		R = as
		S = at
		T = au
		U = av
		goto j
	}
	bA = ar
	bB = as
	bC = at
	bD = au
	bE = av
	goto C
e:
	gX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gX {
		ar = K
		as = L
		at = N
		au = O
		av = P
		goto d
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gY
	if gY != 0 {
		ar = K
		as = L
		at = N
		au = O
		av = P
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	ar = K
	as = L
	at = N
	au = O
	av = P
	goto d
k:
	if I == 0 {
		goto o
	}
	gS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gS {
		goto o
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gT
	if gT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
o:
	if J == 0 {
		goto p
	}
	gU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gU {
		goto p
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gV
	if gV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	gW = m.G1
	Fn2709(m, gW+58668, bz, gW+4148)
	a = m.M
	cI = 0
	if aZ == cI {
		ar = aV
		as = aW
		at = cI
		au = aX
		av = aY
		goto d
	}
	K = aV
	L = aW
	N = cI
	O = aX
	P = aY
	Q = aZ
	goto e
D:
	gQ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gQ {
		aV = bq
		aW = br
		I = bs
		aX = bu
		aY = bv
		aZ = bw
		bz = bx
		J = by
		goto k
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gR
	if gR != 0 {
		aV = bq
		aW = br
		I = bs
		aX = bu
		aY = bv
		aZ = bw
		bz = bx
		J = by
		goto k
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	aV = bq
	aW = br
	I = bs
	aX = bu
	aY = bv
	aZ = bw
	bz = bx
	J = by
	goto k
f:
	if al == 0 {
		aV = ai
		aW = aj
		I = ak
		aX = am
		aY = an
		aZ = ao
		bz = ap
		J = aq
		goto k
	}
	bq = ai
	br = aj
	bs = ak
	bt = al
	bu = am
	bv = an
	bw = ao
	bx = ap
	by = aq
	goto D
E:
	gO = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gO {
		ai = bg
		aj = bh
		ak = bi
		al = bj
		am = bk
		an = bl
		ao = bm
		ap = bn
		aq = bp
		goto f
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gP
	if gP != 0 {
		ai = bg
		aj = bh
		ak = bi
		al = bj
		am = bk
		an = bl
		ao = bm
		ap = bn
		aq = bp
		goto f
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	ai = bg
	aj = bh
	ak = bi
	al = bj
	am = bk
	an = bl
	ao = bm
	ap = bn
	aq = bp
	goto f
F:
	cH = 0
	if cF == cH {
		ai = cy
		aj = cH
		ak = cz
		al = cA
		am = cB
		an = cC
		ao = cD
		ap = cE
		aq = cG
		goto f
	}
	bg = cy
	bh = cH
	bi = cz
	bj = cA
	bk = cB
	bl = cC
	bm = cD
	bn = cE
	bo = cF
	bp = cG
	goto E
q:
	gM = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gM {
		goto G
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gN
	if gN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
G:
	cy = cp
	cz = cq
	cA = cr
	cB = cs
	cC = ct
	cD = cu
	cE = cv
	cF = cw
	cG = cx
	goto F
H:
	aT = 0
	if co == aT {
		cy = ch
		cz = aT
		cA = aT
		cB = ci
		cC = cj
		cD = ck
		cE = cl
		cF = cm
		cG = cn
		goto F
	}
	cp = ch
	cq = aT
	cr = aT
	cs = ci
	ct = cj
	cu = ck
	cv = cl
	cw = cm
	cx = cn
	aU = co
	goto q
g:
	gK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gK {
		goto I
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gL
	if gL != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
I:
	ch = aL
	ci = aM
	cj = aN
	ck = aO
	cl = aP
	cm = aS
	cn = aR
	co = aQ
	goto H
J:
	gJ = 0
	aL = gC
	H = gD
	aM = gE
	aN = gF
	aO = gG
	aP = gH
	aQ = gI
	aR = gJ
	aS = gJ
	goto g
K:
	gC = gw
	gD = gx
	gE = gy
	gF = gz
	gG = gA
	gH = gB
	gI = 0
	goto J
r:
	gv = 0
	gw = cd
	gx = ce
	gy = gv
	gz = gv
	gA = cf
	gB = cg
	goto K
L:
	cd = 0
	ce = gs
	cf = gt
	cg = gu
	goto r
s:
	ah = 0
	cp = ah
	cq = cb
	cr = o
	cs = ah
	ct = ah
	cu = ah
	cv = cc
	cw = ah
	cx = ah
	aU = o
	goto q
M:
	cb = 0
	cc = 1102
	goto s
N:
	gr = m.G1
	Fn2709(m, gr+58668, gm, gr+4148)
	a = m.M
	K = gk
	L = gl
	N = 0
	O = gn
	P = gp
	Q = gq
	goto e
aW:
	ca = 0
	gk = ca
	gl = b8
	gm = 1103
	gn = ca
	gp = ca
	gq = af
	goto N
a:
	gj = m.G1
	Fn2709(m, gj+58668, h, gj+4148)
	a = m.M
	bf = 0
	ar = g
	as = bf
	at = bf
	au = bf
	av = bf
	goto d
aX:
	hm = m.G22
	if u == hm {
		goto O
	}
	hn = m.G21
	if u == hn {
		goto O
	}
	ho = m.G5
	if u != ho {
		goto aY
	}
O:
	hp = m.G22
	cT = base.B2i32(u == hp)
aZ:
	cU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cU {
		goto P
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cV
	if cV != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	if cT == 0 {
		goto a0
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cW {
		E = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cW + 1
	E = c
	goto c
a1:
	if F == 0 {
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cP {
		goto b
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cQ
	if cQ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto b
t:
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cM {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cM + 1
a2:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	u = m.Env.PyObject_VectorcallMethod(m, hi, b+112, int32(-2147483647), p)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		goto Q
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cO
	if cO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	if u != 0 {
		goto aX
	}
	g = p
	h = 1099
	goto a
A:
	if l2 != 1 {
		goto aV
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cL = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cL {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cL + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2
	c = a2
	goto t
B:
	bI = 0
	hc = m.G1
	hd = Fn2835(m, l3, l1+l2<<2, b+112, bI, b+108, l2, bG, hc+58681, bI)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if hd < bI {
		goto a1
	}
	if l2 != 0 {
		c = F
		goto t
	}
	if F != 0 {
		c = F
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1 + 58681
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1 + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a1 + 122704
	he = m.G10
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_Format(m, hf, a1+122245, b+80)
	a = m.M
	goto b
aU:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	cK = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cK {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cK + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bH
	goto B
aY:
	cR = 0
	cS = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if cR <= cS {
		cT = cS
		goto aZ
	}
	gs = u
	gt = cR
	gu = 1099
	goto L
a0:
	hq = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[409])))
	hr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(hr)+72))
	if cY == 0 {
		goto a5
	}
	hs = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, c, cX)
	a = m.M
	q = hs
a6:
	if q != 0 {
		goto a7
	}
	g = p
	h = 1101
	goto a
a5:
	ht = m.Env.PyObject_GetAttr(m, c, cX)
	a = m.M
	q = ht
	goto a6
a7:
	hu = m.G22
	if q == hu {
		goto R
	}
	hv = m.G21
	if q == hv {
		goto R
	}
	hw = m.G5
	if q != hw {
		goto a8
	}
R:
	hx = m.G22
	c1 = base.B2i32(q == hx)
a9:
	c2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c2 {
		goto S
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c3
	if c3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	if c1 == 0 {
		goto ba
	}
	c4 = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[411])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[412])))
	hz = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, hy, bJ, hz)
	a = m.M
	if aw == 0 {
		goto bb
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c5 {
		B = aw
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = c5 + 1
	B = aw
T:
	jj = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[415])))
	jk = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(jk)+72))
	if fq == 0 {
		goto bc
	}
	jl = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, B, fp)
	a = m.M
	o = jl
bd:
	if o != 0 {
		goto be
	}
	b2 = 1102
	b3 = B
U:
	ac = 0
	ga = ac
	gb = ac
	gc = ac
	gd = ac
	ge = ac
	gf = b2
	gg = b3
	gh = ac
bf:
	gi = 0
	bg = ga
	bh = gb
	bi = gi
	bj = gi
	bk = gc
	bl = gd
	bm = ge
	bn = gf
	bo = gg
	bp = gh
	goto E
a8:
	cZ = 0
	c0 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if cZ <= c0 {
		c1 = c0
		goto a9
	}
	gs = q
	gt = cZ
	gu = 1101
	goto L
be:
	fr = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fr {
		goto V
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fs
	if fs != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	ft = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ft {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ft + 1
bg:
	fu = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[411])))
	b4 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[412])))
	jo = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, jn, b4, jo)
	a = m.M
	if aI == 0 {
		goto bh
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fv {
		C = aI
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = fv + 1
	C = aI
W:
	js = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[413])))
	jt = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(jt)+72))
	if fz == 0 {
		goto bi
	}
	ju = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, C, fy)
	a = m.M
	D = ju
bj:
	fA = 1102
	if D == 0 {
		cb = C
		cc = fA
		goto s
	}
	fB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fB {
		goto X
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fC
	if fC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
X:
	jw = *(*int32)(unsafe.Add(a, uint32(D)+4))
	jx = m.G27
	if jw == jx {
		goto bk
	}
	aJ = D
	ad = 0
	fH = b + 116
	fI = -2147483648
bl:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ad
	aK = Fn2720(m, aJ, fH, fI, b7)
	a = m.M
	if ad == b7 {
		goto u
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fJ {
		goto u
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fK
	if fK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
u:
	fL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fL {
		goto Y
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fM
	if fM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
Y:
	if aK != 0 {
		goto bm
	}
	cb = 0
	cc = fA
	goto s
ba:
	hD = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[410])))
	hE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(hE)+72))
	if c9 == 0 {
		goto bn
	}
	hF = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, c, c8)
	a = m.M
	r = hF
bo:
	if r != 0 {
		goto bp
	}
	g = p
	h = 1104
	goto a
bb:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto Z
	}
	hA = m.G13
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_GivenExceptionMatches(m, c6, hB)
	a = m.M
	if hC != 0 {
		goto bq
	}
	g = p
	h = 1102
	goto a
Z:
	c7 = Fn2728(m, bJ)
	a = m.M
	if c7 != 0 {
		B = c7
		goto T
	}
	g = p
	h = 1102
	goto a
bq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
bn:
	hG = m.Env.PyObject_GetAttr(m, c, c8)
	a = m.M
	r = hG
	goto bo
bp:
	hH = m.G22
	if r == hH {
		goto aa
	}
	hI = m.G21
	if r == hI {
		goto aa
	}
	hJ = m.G5
	if r != hJ {
		goto br
	}
aa:
	hK = m.G22
	dc = base.B2i32(r == hK)
bs:
	dd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dd {
		goto ab
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = de
	if de != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ab:
	df = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[411])))
	a4 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[412])))
	hM = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, hL, a4, hM)
	a = m.M
	if dc == 0 {
		goto bt
	}
	if v == 0 {
		goto bu
	}
	dg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dg {
		y = v
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dg + 1
	y = v
ac:
	hZ = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[415])))
	h0 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(h0)+72))
	if dC == 0 {
		goto bv
	}
	h1 = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, y, dB)
	a = m.M
	i = h1
bw:
	if i != 0 {
		goto bx
	}
	b2 = 1106
	b3 = y
	goto U
ad:
	dY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dY {
		goto ae
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dZ
	if dZ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	if dX != 0 {
		goto by
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d0 + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	d1 = 0
	d2 = m.Env.PyObject_VectorcallMethod(m, ij, b+112, int32(-2147483646), d1)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d3 {
		goto af
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d4
	if d4 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	if d2 == 0 {
		goto bA
	}
	d5 = 0
	bA = e
	bB = d1
	bC = d2
	bD = d5
	bE = d5
	goto C
ag:
	ay = 0
	ai = dT
	aj = ay
	ak = ay
	al = dU
	am = ay
	an = ay
	ao = dV
	ap = dW
	aq = ay
	goto f
br:
	da = 0
	db = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if da <= db {
		dc = db
		goto bs
	}
	dT = 0
	dU = r
	dV = da
	dW = 1104
	goto ag
ah:
	h9 = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[414])))
	ia = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(ia)+72))
	if dQ == 0 {
		goto bB
	}
	ib = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, c, dP)
	a = m.M
	s = ib
bC:
	if s != 0 {
		goto bD
	}
	g = e
	h = 1109
	goto a
bt:
	if v == 0 {
		goto bE
	}
	dj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dj {
		w = v
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dj + 1
	w = v
ai:
	hT = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[413])))
	hU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if dn == 0 {
		goto bF
	}
	hV = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, w, dm)
	a = m.M
	x = hV
bG:
	if x != 0 {
		goto bH
	}
	b2 = 1108
	b3 = w
	goto U
bu:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh == 0 {
		goto aj
	}
	hN = m.G13
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = m.Env.PyErr_GivenExceptionMatches(m, dh, hO)
	a = m.M
	if hP != 0 {
		goto bI
	}
	g = p
	h = 1106
	goto a
aj:
	di = Fn2728(m, a4)
	a = m.M
	if di != 0 {
		y = di
		goto ac
	}
	g = p
	h = 1106
	goto a
bI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
bE:
	dk = m.Env.PyErr_Occurred(m)
	a = m.M
	if dk == 0 {
		goto ak
	}
	hQ = m.G13
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = m.Env.PyErr_GivenExceptionMatches(m, dk, hR)
	a = m.M
	if hS != 0 {
		goto bJ
	}
	g = p
	h = 1108
	goto a
ak:
	dl = Fn2728(m, a4)
	a = m.M
	if dl != 0 {
		w = dl
		goto ai
	}
	g = p
	h = 1108
	goto a
bJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
bF:
	hW = m.Env.PyObject_GetAttr(m, w, dm)
	a = m.M
	x = hW
	goto bG
bH:
	do = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < do {
		goto al
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dp
	if dp != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
al:
	hX = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hY = m.G27
	if hX == hY {
		goto bK
	}
	du = b + 116
	ax = x
	V = 0
	dv = -2147483648
bL:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	dw = Fn2720(m, ax, du, dv, bM)
	a = m.M
	if V == bM {
		goto v
	}
	dx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dx {
		goto v
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dy
	if dy != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
v:
	dz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dz {
		goto am
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dA
	if dA != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
am:
	if dw != 0 {
		e = dw
		goto ah
	}
	g = 0
	h = 1108
	goto a
bK:
	bK = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < dq {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = dq + 1
bM:
	dr = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < dr {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = dr + 1
bN:
	ds = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ds {
		goto an
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dt
	if dt != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
an:
	du = b + 112
	ax = bK
	V = bL
	dv = 1
	goto bL
bv:
	h2 = m.Env.PyObject_GetAttr(m, y, dB)
	a = m.M
	i = h2
	goto bw
bx:
	dD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dD {
		goto ao
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dE
	if dE != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ao:
	dF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dF {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dF + 1
bO:
	h3 = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[410])))
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(h4)+72))
	if dH == 0 {
		goto bP
	}
	h5 = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, c, dG)
	a = m.M
	W = h5
bQ:
	if W != 0 {
		goto bR
	}
	a5 = 0
	gC = a5
	gD = i
	gE = a5
	gF = a5
	gG = a5
	gH = 1106
	gI = i
	goto J
bP:
	h6 = m.Env.PyObject_GetAttr(m, c, dG)
	a = m.M
	W = h6
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	dI = m.Env.PyObject_VectorcallMethod(m, h8, b+112, int32(-2147483646), int32(0))
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dJ {
		goto ap
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dK
	if dK != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ap:
	dL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dL {
		goto aq
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dM
	if dM != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aq:
	dN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dN {
		goto ar
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dO
	if dO != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ar:
	if dI != 0 {
		e = dI
		goto ah
	}
	g = 0
	h = 1106
	goto a
bB:
	ic = m.Env.PyObject_GetAttr(m, c, dP)
	a = m.M
	s = ic
	goto bC
bD:
	id = m.G22
	if s == id {
		goto as
	}
	ie = m.G21
	if s == ie {
		goto as
	}
	ig = m.G5
	if s != ig {
		goto bS
	}
as:
	ih = m.G22
	dX = base.B2i32(s == ih)
	goto ad
bS:
	dR = 0
	dS = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if dR <= dS {
		dX = dS
		goto ad
	}
	dT = e
	dU = s
	dV = dR
	dW = 1109
	goto ag
w:
	ip = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[415])))
	iq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(iq)+72))
	if eb == 0 {
		goto bT
	}
	ir = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, z, ea)
	a = m.M
	t = ir
bU:
	if t != 0 {
		goto bV
	}
	cd = e
	ce = z
	cf = 0
	cg = 1116
	goto r
bA:
	g = e
	h = 1115
	goto a
by:
	d6 = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[411])))
	bN = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[412])))
	il = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, ik, bN, il)
	a = m.M
	if az == 0 {
		goto bW
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d7 {
		z = az
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = d7 + 1
	z = az
	goto w
bW:
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 == 0 {
		goto at
	}
	im = m.G13
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = m.Env.PyErr_GivenExceptionMatches(m, d8, in)
	a = m.M
	if io != 0 {
		goto bX
	}
	g = e
	h = 1116
	goto a
at:
	d9 = Fn2728(m, bN)
	a = m.M
	if d9 != 0 {
		z = d9
		goto w
	}
	g = e
	h = 1116
	goto a
bX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bT:
	is = m.Env.PyObject_GetAttr(m, z, ea)
	a = m.M
	t = is
	goto bU
bV:
	ec = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ec {
		goto au
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ed
	if ed != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
au:
	ee = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ee {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ee + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	f = m.Env.PyObject_VectorcallMethod(m, iu, b+112, int32(-2147483646), int32(0))
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ef {
		goto x
	}
	bO = ef + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bO
	if bO != 0 {
		eh = bO
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eg {
		goto x
	}
	eh = eg
bZ:
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ei
	if ei != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	if f == 0 {
		g = e
		h = 1116
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iv = m.G29
	if ej == iv {
		goto b0
	}
	iw = m.G28
	if ej != iw {
		goto b1
	}
	ek = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ek != 3 {
		aA = ek
		goto av
	}
	el = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < em {
		bP = el
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = em + 1
	ix = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bP = ix
b2:
	a7 = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	en = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < en {
		eo = bP
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = en + 1
	iy = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eo = iy
b3:
	bQ = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if ep <= 1073741823 {
		ex = ep
		bT = bQ
		ey = a7
		ez = a6
		goto aw
	}
	aB = bQ
	aC = a7
	aD = a6
ax:
	eA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eA {
		d = aB
		k = aC
		l = aD
		goto l
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eB
	if eB == 0 {
		eJ = f
		eK = aB
		eL = aC
		eM = aD
		goto ay
	}
	d = aB
	k = aC
	l = aD
l:
	iM = m.G22
	if d == iM {
		goto az
	}
	iN = m.G21
	if d == iN {
		goto az
	}
	iO = m.G5
	if d != iO {
		goto b4
	}
az:
	iP = m.G22
	eP = base.B2i32(d == iP)
b5:
	if eP != 0 {
		goto b6
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eQ {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eQ + 1
b7:
	iQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[414])))
	iR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(iR)+72))
	if eS == 0 {
		goto b8
	}
	iS = m.T0[eS].(func(*base.Module, int32, int32) int32)(m, c, eR)
	a = m.M
	Z = iS
b9:
	if Z != 0 {
		goto ca
	}
	bU = 0
	aL = e
	H = c
	aM = d
	aN = k
	aO = l
	aP = 1118
	aQ = bU
	aR = bU
	aS = bU
	goto g
y:
	aH = 0
	bq = e
	br = aH
	bs = b0
	bt = f
	bu = aH
	bv = aH
	bw = aH
	bx = b1
	by = aH
	goto D
z:
	fn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fn {
		goto aA
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fo
	if fo != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aA:
	je = Fn2904(m)
	a = m.M
	if je != 0 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bW
	jf = m.G1
	jg = m.G17
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = m.Env.PyErr_Format(m, jh, jf+52540, b+32)
	a = m.M
cb:
	bZ = 0
	ch = e
	ci = bZ
	cj = bZ
	ck = 0
	cl = 1116
	cm = X
	cn = bZ
	co = bY
	goto H
ay:
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
	d = eK
	k = eL
	l = eM
	goto l
cc:
	eC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eC {
		goto aB
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eD
	if eD != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aB:
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(iH)+112))
	X = m.T0[ba].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if X != 0 {
		goto cd
	}
	eE = 0
	bW = iG + 27185
	bX = eE
	bY = eE
	goto z
aC:
	b0 = 0
	b1 = 1116
	goto y
b1:
	j = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if j != 0 {
		goto cc
	}
	goto aC
aw:
	*(*int32)(unsafe.Add(a, uint32(bT))) = ex + 1
	aB = bT
	aC = ey
	aD = ez
	goto ax
ce:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	eu = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eu {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = eu + 1
cf:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ev = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ev {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = ev + 1
cg:
	bS = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ew = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741824 <= ew {
		aB = bS
		aC = a9
		aD = a8
		goto ax
	}
	ex = ew
	bT = bS
	ey = a9
	ez = a8
	goto aw
av:
	if aA < 4 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	iz = m.G1
	iA = m.G17
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_Format(m, iB, iz+122329, b)
	a = m.M
	goto aC
b0:
	eq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eq == 3 {
		goto ce
	}
	aA = eq
	goto av
ch:
	bR = 0
	er = 1116
	if aA < bR {
		b0 = bR
		b1 = er
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA
	es = m.G1
	if aA == 1 {
		goto ci
	}
	et = 27185
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = es + et
	iD = m.G17
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = m.Env.PyErr_Format(m, iE, es+52540, b+16)
	a = m.M
	b0 = bR
	b1 = er
	goto y
ci:
	et = 122704
	goto cj
cd:
	iI = m.G1
	Y = m.T0[ba].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if Y == 0 {
		bW = iI + 122704
		bX = 1
		bY = 0
		goto z
	}
	iJ = m.G1
	aE = m.T0[ba].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if aE == 0 {
		bW = iJ + 27185
		bX = 2
		bY = Y
		goto z
	}
	eF = 0
	iK = m.T0[ba].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	iL = Fn2903(m, iK, 3)
	a = m.M
	if !(eF <= iL) {
		eG = 0
		aL = e
		H = aE
		aM = eG
		aN = eG
		aO = eF
		aP = 1116
		aQ = Y
		aR = j
		aS = X
		goto g
	}
	eH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eH {
		d = aE
		k = Y
		l = X
		goto l
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eI
	if eI != 0 {
		d = aE
		k = Y
		l = X
		goto l
	}
	eJ = j
	eK = aE
	eL = Y
	eM = X
	goto ay
h:
	gk = e
	gl = aF
	gm = aG
	gn = d
	gp = k
	gq = l
	goto N
b4:
	eN = 0
	eO = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if eN <= eO {
		eP = eO
		goto b5
	}
	aF = eN
	aG = 1117
	goto h
b6:
	eY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eY {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eY + 1
ck:
	iW = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[419])))
	iX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(iX)+72))
	if e0 == 0 {
		goto cl
	}
	iY = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, c, eZ)
	a = m.M
	A = iY
cm:
	if A != 0 {
		goto cn
	}
	bb = 0
	cp = e
	cq = bb
	cr = bb
	cs = d
	ct = k
	cu = l
	cv = 1119
	cw = bb
	cx = bb
	aU = d
	goto q
b8:
	iT = m.Env.PyObject_GetAttr(m, c, eR)
	a = m.M
	Z = iT
	goto b9
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	iU = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	eT = m.Env.PyObject_VectorcallMethod(m, iV, b+112, int32(-2147483644), int32(0))
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eU {
		goto aD
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eV
	if eV != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	eW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eW {
		goto aE
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eX
	if eX != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aE:
	bV = 0
	if eT != bV {
		K = e
		L = bV
		N = eT
		O = d
		P = k
		Q = l
		goto e
	}
	aF = bV
	aG = 1118
	goto h
cl:
	iZ = m.Env.PyObject_GetAttr(m, c, eZ)
	a = m.M
	A = iZ
	goto cm
cn:
	i0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[421])))
	i1 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(i1)+72))
	if e2 == 0 {
		goto co
	}
	i2 = m.T0[e2].(func(*base.Module, int32, int32) int32)(m, A, e1)
	a = m.M
	aa = i2
cp:
	if aa != 0 {
		goto cq
	}
	e3 = 0
	aL = e
	H = A
	aM = d
	aN = k
	aO = l
	aP = 1119
	aQ = d
	aR = e3
	aS = e3
	goto g
co:
	i3 = m.Env.PyObject_GetAttr(m, A, e1)
	a = m.M
	aa = i3
	goto cp
cq:
	e4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < e4 {
		goto aF
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = e5
	if e5 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aa
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	n = m.Env.PyObject_VectorcallMethod(m, i5, b+112, int32(-2147483646), int32(0))
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e6 {
		goto aG
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e7
	if e7 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aG:
	e8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < e8 {
		goto aH
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = e9
	if e9 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aH:
	if n == 0 {
		aF = 0
		aG = 1119
		goto h
	}
	fa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fa {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fa + 1
cr:
	i6 = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[414])))
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if fc == 0 {
		goto cs
	}
	i8 = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, c, fb)
	a = m.M
	ab = i8
ct:
	if ab != 0 {
		goto cu
	}
	ga = e
	gb = n
	gc = d
	gd = k
	ge = l
	gf = 1120
	gg = n
	gh = 0
	goto bf
cs:
	i9 = m.Env.PyObject_GetAttr(m, c, fb)
	a = m.M
	ab = i9
	goto ct
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ab
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	bc = m.Env.PyObject_VectorcallMethod(m, jb, b+112, int32(-2147483646), int32(0))
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fd {
		goto aI
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fe
	if fe != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aI:
	ff = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ff {
		goto aJ
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fg
	if fg != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aJ:
	if bc == 0 {
		aF = n
		aG = 1120
		goto h
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fh {
		goto aK
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fi
	if fi != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aK:
	fj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fj {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fj + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	fk = m.Env.PyObject_VectorcallMethod(m, jd, b+112, int32(-2147483644), int32(0))
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fl {
		goto aL
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fm
	if fm != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aL:
	if fk != 0 {
		K = e
		L = n
		N = fk
		O = d
		P = k
		Q = l
		goto e
	}
	aF = n
	aG = 1121
	goto h
bc:
	jm = m.Env.PyObject_GetAttr(m, B, fp)
	a = m.M
	o = jm
	goto bd
bh:
	fw = m.Env.PyErr_Occurred(m)
	a = m.M
	if fw == 0 {
		goto cw
	}
	jp = m.G13
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = m.Env.PyErr_GivenExceptionMatches(m, fw, jq)
	a = m.M
	if jr == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cw:
	fx = Fn2728(m, b4)
	a = m.M
	if fx == 0 {
		goto M
	}
	C = fx
	goto W
bi:
	jv = m.Env.PyObject_GetAttr(m, C, fy)
	a = m.M
	D = jv
	goto bj
bk:
	b5 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fD = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fD {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = fD + 1
cx:
	fE = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fE {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = fE + 1
cy:
	fF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fF {
		goto aM
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fG
	if fG != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aM:
	aJ = b5
	ad = b6
	fH = b + 112
	fI = 1
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aK
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	ae = m.Env.PyObject_VectorcallMethod(m, jz, b+112, int32(-2147483646), int32(0))
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fN {
		goto aN
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fO
	if fO != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aN:
	fP = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fP {
		goto aO
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fQ
	if fQ != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aO:
	fR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fR {
		goto aP
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fS
	if fS != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aP:
	bd = 0
	if ae == 0 {
		g = bd
		h = 1102
		goto a
	}
	fT = 0
	af = Fn2852(m, ae, fT, fT)
	a = m.M
	if af == 0 {
		cd = bd
		ce = ae
		cf = 0
		cg = 1102
		goto r
	}
	fU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fU {
		goto aQ
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fV
	if fV != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aQ:
	fW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fW {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fW + 1
cz:
	jA = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[409])))
	jB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(jB)+72))
	if fY == 0 {
		goto cA
	}
	jC = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, c, fX)
	a = m.M
	G = jC
cB:
	fZ = 1103
	if G != 0 {
		goto cC
	}
	f0 = 0
	gw = bd
	gx = c
	gy = f0
	gz = f0
	gA = af
	gB = fZ
	goto K
cA:
	jD = m.Env.PyObject_GetAttr(m, c, fX)
	a = m.M
	G = jD
	goto cB
cC:
	jE = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[414])))
	jF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(jF)+72))
	if f2 == 0 {
		goto cD
	}
	jG = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, c, f1)
	a = m.M
	ag = jG
cE:
	if ag != 0 {
		goto cF
	}
	be = 0
	aL = bd
	H = c
	aM = be
	aN = be
	aO = af
	aP = fZ
	aQ = be
	aR = be
	aS = G
	goto g
cD:
	jH = m.Env.PyObject_GetAttr(m, c, f1)
	a = m.M
	ag = jH
	goto cE
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	f3 = m.Env.PyObject_VectorcallMethod(m, jJ, b+112, int32(-2147483644), int32(0))
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f4 {
		goto aR
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f5
	if f5 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aR:
	f6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < f6 {
		goto aS
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = f7
	if f7 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aS:
	f8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f8 {
		goto aT
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = f9
	if f9 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aT:
	b8 = 0
	if f3 == b8 {
		goto aW
	}
	b9 = 0
	K = b9
	L = b8
	N = f3
	O = b9
	P = b9
	Q = af
	goto e
}
func Fn5304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hH, b, dw, hI, bE, dx, cB, dy, cC, dz, hJ, hK, cD, dA, cE, dB int32
	var bF, hL, hM, hN, hO, hP, dC, cF, cG, dD, hQ, dE, dF, cH, au, av int32
	var hR, hS, hT, hU, dG, hV, k, dH, hW, hX, Y, dI, hY, hZ, h, dJ int32
	var dK, dL, dM, dN, dO, d, dP, h0, h1, dQ, dR, dS, bG, h2, dT, aw int32
	var cI, i, bH, aM, cJ, c, j, bI, bJ, h3, h4, dU, h5, cK, dV, cL int32
	var dW, dX, cM, cN, dY, dZ, h6, h7, h8, d0, d1, bK, h9, d2, ia, cO int32
	var ib, aN, d3, d4, ic, id, ie, d5, D, ig, d6, ih, d7, ii, ij, E int32
	var cP, d8, d9, ik, il, aO, aP, ea, eb, cQ, cR, ec, ed, Z, S, bL int32
	var bM, ee, ef, eg, eh, ei, ej, ek, cS, im, cT, el, em, g, cU, cV int32
	var en, eo, in, ep, bN, aQ, n, cW, eq, io, e, er, es, et, eu, ip int32
	var cX, iq, aR, ev, ew, ir, is, it, ex, l, ey, iu, cY, iv, aS, ez int32
	var eA, iw, ix, iy, eB, T, eC, bO, aT, eD, eE, iz, iA, aU, eF, eG int32
	var eH, eI, cZ, iB, iC, c0, c1, eJ, eK, eL, eM, eN, ax, aV, eO, y int32
	var eP, eQ, eR, eS, eT, eU, eV, eW, ay, eX, eY, iD, iE, F, eZ, c2 int32
	var e0, e1, e2, e3, e4, iF, e5, o, e6, e7, e8, bP, e9, iG, iH, fa int32
	var bQ, fb, iI, iJ, iK, fc, fd, fe, iL, iM, bR, c3, bS, ff, fg, iN int32
	var c4, iO, aW, fh, fi, iP, iQ, iR, fj, G, iS, fk, iT, fl, iU, iV int32
	var H, fm, fn, iW, iX, c5, c6, fo, fp, fq, fr, aX, fs, az, ft, fu int32
	var fv, fw, fx, fy, bT, aY, aZ, a0, fz, I, z, J, K, fA, iY, c7 int32
	var iZ, a1, fB, fC, i0, i1, i2, fD, L, i3, fE, i4, fF, i5, i6, N int32
	var c8, fG, fH, i7, i8, c9, da, fI, fJ, fK, fL, a2, fM, fN, aA, bU int32
	var fO, fP, fQ, fR, fS, fT, U, V, W, p, fU, i9, db, ja, a3, fV int32
	var fW, jb, jc, jd, fX, O, je, fY, jf, fZ, jg, jh, P, bV, f0, f1 int32
	var ji, jj, dc, dd, f2, f3, f4, f5, aB, f6, f7, a4, bW, f8, f9, ga int32
	var gb, gc, gd, Q, ge, f, A, gf, gg, gh, jk, de, jl, a5, gi, gj int32
	var gk, jm, jn, jo, df, jp, dg, a6, gl, gm, jq, dh, jr, a7, gn, gp int32
	var gq, js, jt, ju, di, jv, dj, a8, gr, gs, jw, jx, R, gt, gu, gv int32
	var gw, gx, bX, gy, jy, jz, gz, gA, gB, a9, ba, bb, bc, bd, be, bf int32
	var bg, gC, gD, gE, gF, gG, gH, bY, bZ, b0, b1, dk, dl, dm, dn, do int32
	var dp, dq, dr, gI, gJ, gK, gL, gM, gN, gO, gP, ds, bh, bi, bj, bk int32
	var bl, aC, bm, bn, bo, bp, bq, gQ, gR, dt, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, gS, gT, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var bA, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, gU, gV int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, gW, gX, gY, gZ int32
	var g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, q, r, s, t int32
	var u, v, w, x, B, hc, du, hd, he, hf, hg, hh, hi, dv, cq, cr int32
	var cs, ct, cu, cv, hj, aD, aE, aF, aG, aH, aI, aJ, aK, aL, hk, hl int32
	var am, an, ao, ap, aq, ar, as, at, hm, hn, ho, hp, hq, hr, hs, ht int32
	var hu, hv, hw, hx, C, X, cw, hy, hz, cx, hA, hB, bB, cy, jA, jB int32
	var jC, cz, hC, hD, cA, hE, hF, hG, bC, bD int32
	var jD int64
	_, _ = hN, jC
	hH = m.G0
	b = hH - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	dw = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hI
	jD = *(*int64)(unsafe.Add(a, uint32(dw)+uint32(_consts[425])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jD
	if l3 == 0 {
		goto S
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bE < 0 {
		goto g
	}
	if bE == 0 {
		goto S
	}
	dx = l1 + l2<<2
	switch l2 {
	case 0:
		goto a0
	case 1:
		goto T
	case 2:
		goto a1
	default:
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	bF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bF + 78784
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bF + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bF + 27185
	hL = m.G10
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.Env.PyErr_Format(m, hM, bF+122245, b)
	a = m.M
h:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cA == 0 {
		goto t
	}
	hE = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < hE {
		goto t
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = hF
	if hF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
t:
	hG = m.G1
	Fn4944(m, hG+78733, 1421, hG+3579)
	a = m.M
	bC = b
	bD = 0
i:
	m.G0 = bC + 80
	return bD
g:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cz == 0 {
		goto h
	}
	hC = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < hC {
		goto h
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = hD
	if hD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	cy = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cy + 78784
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cy + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cy + 27185
	jA = m.G10
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = m.Env.PyErr_Format(m, jB, cy+122245, b+32)
	a = m.M
	goto g
a3:
	bB = au + 2
	goto c
a4:
	bB = au + 3
	goto c
j:
	hV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dH {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dH + 1
a5:
	hW = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hW
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hV
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	hX = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[426])))
	if Y == 0 {
		goto a6
	}
	dI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dI {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dI + 1
a7:
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[427])))
	h = m.Env.PyObject_VectorcallMethod(m, hZ, b+64, int32(-2147483646), Y)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dJ {
		goto U
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dK
	if dK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	dL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dL {
		goto V
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dM
	if dM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
V:
	if h != 0 {
		goto a8
	}
	dN = m.G1
	Fn4944(m, dN+78733, 1423, dN+3579)
	a = m.M
	C = b
	X = 0
k:
	cw = *(*int32)(unsafe.Add(a, uint32(C)+56))
	if cw == 0 {
		goto u
	}
	hy = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < hy {
		goto u
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = hz
	if hz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
u:
	cx = *(*int32)(unsafe.Add(a, uint32(C)+60))
	if cx == 0 {
		bC = C
		bD = X
		goto i
	}
	hA = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < hA {
		bC = C
		bD = X
		goto i
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = hB
	if hB != 0 {
		bC = C
		bD = X
		goto i
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
	bC = C
	bD = X
	goto i
W:
	dC = (2 - l2) & 3
	if dC == 0 {
		cH = l2
		goto a9
	}
	cF = l2
	cG = b + 56 + l2<<2
	dD = dC
ba:
	hQ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if hQ == 0 {
		bB = cF
		goto c
	}
	dE = cF + 1
	dF = dD + -1
	if dF != 0 {
		cF = dE
		cG = cG + 4
		dD = dF
		goto ba
	}
	cH = dE
a9:
	if uint32(l2+1) < 3 {
		goto j
	}
	au = cH
	av = b + 56 + cH<<2
bb:
	hR = *(*int32)(unsafe.Add(a, uint32(av)))
	if hR == 0 {
		bB = au
		goto c
	}
	hS = *(*int32)(unsafe.Add(a, uint32(av+4)))
	if hS != 0 {
		goto bc
	}
	bB = au + 1
	goto c
a0:
	hO = m.G1
	hP = Fn5146(m, l3, dx, b+64, b+56, l2, bE, hO+78784)
	a = m.M
	if hP < 0 {
		goto g
	}
	goto W
S:
	if l2 != 2 {
		goto a2
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l1)))
	dA = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < dA {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = dA + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < dB {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = dB + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cE
	goto j
T:
	cC = *(*int32)(unsafe.Add(a, uint32(l1)))
	dz = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < dz {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = dz + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cC
	hJ = m.G1
	hK = Fn5146(m, l3, dx, b+64, b+56, l2, bE, hJ+78784)
	a = m.M
	if hK < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto W
a1:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < dy {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = dy + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cB
	goto T
bc:
	hT = *(*int32)(unsafe.Add(a, uint32(av+8)))
	if hT == 0 {
		goto a3
	}
	hU = *(*int32)(unsafe.Add(a, uint32(av+12)))
	if hU == 0 {
		goto a4
	}
	dG = au + 4
	if dG != 2 {
		au = dG
		av = av + 16
		goto bb
	}
	goto j
l:
	if at == 0 {
		goto v
	}
	hm = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hm {
		goto v
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hn
	if hn != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
v:
	if am == 0 {
		goto w
	}
	ho = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ho {
		goto w
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hp
	if hp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
w:
	if ap == 0 {
		goto x
	}
	hq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hq {
		goto x
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hr
	if hr != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
x:
	if ar == 0 {
		goto y
	}
	hs = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hs {
		goto y
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ht
	if ht != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
y:
	if an == 0 {
		goto z
	}
	hu = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hu {
		goto z
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hv
	if hv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
z:
	if aq == 0 {
		C = ao
		X = as
		goto k
	}
	hw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hw {
		C = ao
		X = as
		goto k
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hx
	if hx != 0 {
		C = ao
		X = as
		goto k
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	C = ao
	X = as
	goto k
m:
	hk = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hk {
		am = aD
		an = aE
		ao = aF
		ap = aG
		aq = aH
		ar = aI
		as = aK
		at = aL
		goto l
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hl
	if hl != 0 {
		am = aD
		an = aE
		ao = aF
		ap = aG
		aq = aH
		ar = aI
		as = aK
		at = aL
		goto l
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	am = aD
	an = aE
	ao = aF
	ap = aG
	aq = aH
	ar = aI
	as = aK
	at = aL
	goto l
n:
	hj = m.G1
	Fn4944(m, hj+78733, cr, hj+3579)
	a = m.M
	aD = cq
	aE = cs
	aF = b
	aG = ct
	aH = cu
	aI = cv
	aJ = h
	aK = dO
	aL = d
	goto m
X:
	dv = 0
	cq = hg
	cr = hh
	cs = dv
	ct = hi
	cu = dv
	cv = dv
	goto n
Y:
	hg = he
	hh = hf
	hi = 0
	goto X
Z:
	he = 0
	hf = hd
	goto Y
a:
	hc = m.G1
	Fn4944(m, hc+78733, B, hc+3579)
	a = m.M
	du = 0
	if w == du {
		am = q
		an = r
		ao = s
		ap = t
		aq = u
		ar = v
		as = du
		at = x
		goto l
	}
	aD = q
	aE = r
	aF = s
	aG = t
	aH = u
	aI = v
	aJ = w
	aK = du
	aL = x
	goto m
aa:
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
	q = g2
	r = g3
	s = g4
	t = g5
	u = g6
	v = g7
	w = g9
	x = ha
	B = hb
	goto a
o:
	if aj == 0 {
		goto A
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gW {
		goto A
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gX
	if gX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
A:
	if al == 0 {
		goto B
	}
	gY = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gY {
		goto B
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gZ
	if gZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
B:
	if ag == 0 {
		q = aa
		r = ab
		s = ac
		t = ad
		u = ae
		v = af
		w = ah
		x = ai
		B = ak
		goto a
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < g0 {
		q = aa
		r = ab
		s = ac
		t = ad
		u = ae
		v = af
		w = ah
		x = ai
		B = ak
		goto a
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = g1
	if g1 != 0 {
		q = aa
		r = ab
		s = ac
		t = ad
		u = ae
		v = af
		w = ah
		x = ai
		B = ak
		goto a
	}
	g2 = aa
	g3 = ab
	g4 = ac
	g5 = ad
	g6 = ae
	g7 = af
	g8 = ag
	g9 = ah
	ha = ai
	hb = ak
	goto aa
ab:
	gU = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < gU {
		aa = cd
		ab = ce
		ac = cf
		ad = cg
		ae = ch
		af = ci
		ag = cj
		ah = ck
		ai = cl
		aj = cm
		ak = cn
		al = co
		goto o
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = gV
	if gV != 0 {
		aa = cd
		ab = ce
		ac = cf
		ad = cg
		ae = ch
		af = ci
		ag = cj
		ah = ck
		ai = cl
		aj = cm
		ak = cn
		al = co
		goto o
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	aa = cd
	ab = ce
	ac = cf
	ad = cg
	ae = ch
	af = ci
	ag = cj
	ah = ck
	ai = cl
	aj = cm
	ak = cn
	al = co
	goto o
p:
	if bA == 0 {
		aa = br
		ab = bs
		ac = b
		ad = bt
		ae = bu
		af = bv
		ag = bw
		ah = h
		ai = d
		aj = bx
		ak = by
		al = bz
		goto o
	}
	cd = br
	ce = bs
	cf = b
	cg = bt
	ch = bu
	ci = bv
	cj = bw
	ck = h
	cl = d
	cm = bx
	cn = by
	co = bz
	cp = bA
	goto ab
ac:
	gS = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gS {
		br = b2
		bs = b4
		bt = b5
		bu = b6
		bv = b7
		bw = b8
		bx = b9
		by = ca
		bz = cb
		bA = cc
		goto p
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = gT
	if gT != 0 {
		br = b2
		bs = b4
		bt = b5
		bu = b6
		bv = b7
		bw = b8
		bx = b9
		by = ca
		bz = cb
		bA = cc
		goto p
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	br = b2
	bs = b4
	bt = b5
	bu = b6
	bv = b7
	bw = b8
	bx = b9
	by = ca
	bz = cb
	bA = cc
	goto p
q:
	gQ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gQ {
		goto ad
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gR
	if gR != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ad:
	dt = 0
	if bi == dt {
		br = bh
		bs = bj
		bt = dt
		bu = bk
		bv = bl
		bw = bm
		bx = bn
		by = bo
		bz = bp
		bA = bq
		goto p
	}
	b2 = bh
	b3 = bi
	b4 = bj
	b5 = dt
	b6 = bk
	b7 = bl
	b8 = bm
	b9 = bn
	ca = bo
	cb = bp
	cc = bq
	goto ac
ae:
	ds = 0
	bh = gI
	bi = gJ
	bj = gK
	bk = gL
	bl = gM
	aC = gN
	bm = ds
	bn = ds
	bo = gO
	bp = ds
	bq = gP
	goto q
C:
	gI = dl
	gJ = dm
	gK = dn
	gL = do
	gM = dp
	gN = dq
	gO = dr
	gP = 0
	goto ae
r:
	dk = 0
	dl = bY
	dm = dk
	dn = dk
	do = dk
	dp = bZ
	dq = b0
	dr = b1
	goto C
af:
	bY = gF
	bZ = 0
	b0 = gG
	b1 = gH
	goto r
ag:
	bY = f
	bZ = 0
	b0 = i
	b1 = 1428
	goto r
ah:
	bY = f
	bZ = 0
	b0 = i
	b1 = 1430
	goto r
D:
	gC = *(*int32)(unsafe.Add(a, uint32(bd)))
	if gC <= 1073741823 {
		goto bh
	}
	q = a9
	r = ba
	s = b
	t = 0
	u = bb
	v = bc
	w = be
	x = bf
	B = bg
	goto a
E:
	aM = b + 68
	cJ = 0
	c = cJ
	j = cI
	bI = cJ
	bJ = cJ
b:
	if bH != 0 {
		goto bi
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	h4 = m.G28
	dU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if h3 != h4 {
		goto bj
	}
	if dU <= j {
		goto s
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(h5+j<<2)))
	dV = *(*int32)(unsafe.Add(a, uint32(cK)))
	if dV < 1073741824 {
		dX = dV
		cM = cK
		goto ai
	}
	cN = cK
aj:
	f = cN
	A = j + 1
bk:
	if c == 0 {
		goto F
	}
	gf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gf {
		goto F
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gg
	if gg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	gh = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[428])))
	de = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[429])))
	jl = *(*int32)(unsafe.Add(a, uint32(de)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, jk, de, jl)
	a = m.M
	if a5 == 0 {
		goto bl
	}
	gi = *(*int32)(unsafe.Add(a, uint32(a5)))
	if gi < 1073741824 {
		goto bm
	}
	if f == a5 {
		c = f
		j = A
		bJ = 1
		goto b
	}
ak:
	gm = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[428])))
	dh = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[430])))
	jr = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, jq, dh, jr)
	a = m.M
	if a7 == 0 {
		goto bn
	}
	gn = *(*int32)(unsafe.Add(a, uint32(a7)))
	if gn < 1073741824 {
		goto bo
	}
	if f == a7 {
		c = f
		j = A
		bI = 1
		goto b
	}
al:
	gs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gs {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = gs + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	R = m.Env.PyObject_VectorcallMethod(m, jx, b+64, int32(-2147483646), int32(0))
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gt {
		goto am
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gu
	if gu != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
am:
	gv = 1433
	gw = 0
	if R != 0 {
		goto bq
	}
	bY = f
	bZ = gw
	b0 = i
	b1 = gv
	goto r
a6:
	aw = 0
	a9 = aw
	ba = aw
	bb = aw
	bc = aw
	bd = k
	be = aw
	bf = aw
	bg = 1423
	goto D
a8:
	dO = 0
	d = m.Env.PyList_New(m, dO)
	a = m.M
	if d == 0 {
		hd = 1424
		goto Z
	}
	dP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	h0 = m.G28
	if dP == h0 {
		goto br
	}
	h1 = m.G29
	if dP != h1 {
		goto bs
	}
br:
	dQ = 0
	dR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dR {
		cI = dQ
		i = h
		bH = dQ
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dR + 1
	dS = 0
	cI = dS
	i = h
	bH = dS
	goto E
bs:
	bG = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if bG == 0 {
		hd = 1427
		goto Z
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(h2)+112))
	if dT != 0 {
		cI = -1
		i = bG
		bH = dT
		goto E
	}
	gF = 0
	gG = bG
	gH = 1427
	goto af
s:
	d0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d0 {
		goto an
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d1
	if d1 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
an:
	bK = 0
	h9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch h9 + 1 {
	case 0:
		q = c
		r = bK
		s = b
		t = bK
		u = bK
		v = bK
		w = h
		x = d
		B = 1439
		goto a
	case 1:
		goto bt
	case 2:
		goto bu
	default:
	}
	em = 0
	g = m.Env.PyList_New(m, em)
	a = m.M
	if g != 0 {
		goto bv
	}
	cU = 0
	q = c
	r = cU
	s = b
	t = em
	u = cU
	v = cU
	w = h
	x = d
	B = 1442
	goto a
bi:
	dY = m.T0[bH].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if dY != 0 {
		f = dY
		A = j
		goto bk
	}
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == 0 {
		goto s
	}
	h6 = m.G18
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = Fn4968(m, dZ, h7)
	a = m.M
	if h8 != 0 {
		goto bw
	}
	gF = c
	gG = i
	gH = 1427
	goto af
ai:
	*(*int32)(unsafe.Add(a, uint32(cM))) = dX + 1
	cN = cM
	goto aj
bj:
	if dU <= j {
		goto s
	}
	cL = *(*int32)(unsafe.Add(a, uint32(i+16+j<<2)))
	dW = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < dW {
		cN = cL
		goto aj
	}
	dX = dW
	cM = cL
	goto ai
bw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
ao:
	he = c
	hf = 1437
	goto Y
d:
	if bI != 0 {
		goto bx
	}
	Q = p
G:
	ge = *(*int32)(unsafe.Add(a, uint32(Q)))
	if ge <= 1073741823 {
		goto by
	}
	aD = c
	aE = U
	aF = b
	aG = Q
	aH = V
	aI = W
	aJ = h
	aK = Q
	aL = d
	goto m
ap:
	if bJ != 0 {
		goto bz
	}
	U = I
	V = J
	W = K
	p = z
	goto d
aq:
	fz = 0
	I = fz
	z = cT
	J = 0
	K = fz
	goto ap
bu:
	im = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(im)))
	el = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < el {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = el + 1
	goto aq
bt:
	d2 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[428])))
	cO = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[432])))
	ib = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, ia, cO, ib)
	a = m.M
	if aN == 0 {
		goto bA
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d3 {
		D = aN
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = d3 + 1
	D = aN
ar:
	ig = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[433])))
	ih = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(ih)+72))
	if d7 == 0 {
		goto bB
	}
	ii = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, D, d6)
	a = m.M
	E = ii
bC:
	if E != 0 {
		goto bD
	}
	cP = 0
	a9 = c
	ba = cP
	bb = cP
	bc = cP
	bd = D
	be = h
	bf = d
	bg = 1437
	goto D
bA:
	d4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d4 == 0 {
		goto bE
	}
	ic = m.G13
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_GivenExceptionMatches(m, d4, id)
	a = m.M
	if ie == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	d5 = Fn4947(m, cO)
	a = m.M
	if d5 == 0 {
		goto ao
	}
	D = d5
	goto ar
bB:
	ij = m.Env.PyObject_GetAttr(m, D, d6)
	a = m.M
	E = ij
	goto bC
bD:
	d8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d8 {
		goto as
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d9
	if d9 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
as:
	ik = *(*int32)(unsafe.Add(a, uint32(E)+4))
	il = m.G27
	if ik == il {
		goto bF
	}
	Z = E
	S = 0
	bL = -2147483648
	bM = aM
H:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ef = Fn4931(m, Z, bM, bL)
	a = m.M
	if S == ee {
		goto I
	}
	eg = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eg {
		goto I
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eh
	if eh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
I:
	ei = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ei {
		goto at
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ej
	if ej != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
at:
	ek = 0
	if ef == ek {
		goto bG
	}
	cS = 0
	U = cS
	V = cS
	W = cS
	p = ef
	goto d
bF:
	aO = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ea {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ea + 1
bH:
	eb = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eb {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = eb + 1
bI:
	cQ = 1
	cR = b + 64
	ec = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ec {
		Z = aO
		S = aP
		bL = cQ
		bM = cR
		goto H
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ed
	if ed != 0 {
		Z = aO
		S = aP
		bL = cQ
		bM = cR
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	Z = aO
	S = aP
	bL = cQ
	bM = cR
	goto H
bG:
	hg = c
	hh = 1437
	hi = ek
	goto X
bv:
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cV {
		eo = cV
		goto bJ
	}
	en = cV + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = en
	eo = en
bJ:
	in = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= in {
		goto bK
	}
	ep = 0
	bR = ep
	c3 = eo
	bS = ep
bL:
	if 1073741823 < c3 {
		goto au
	}
	ff = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ff
	if ff != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
au:
	fg = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[428])))
	c4 = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[432])))
	iO = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, iN, c4, iO)
	a = m.M
	if aW == 0 {
		goto bM
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fh {
		G = aW
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = fh + 1
	G = aW
av:
	iS = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[434])))
	iT = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(iT)+72))
	if fl == 0 {
		goto bN
	}
	iU = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, G, fk)
	a = m.M
	H = iU
bO:
	if H != 0 {
		goto bP
	}
	a9 = c
	ba = bR
	bb = bS
	bc = g
	bd = G
	be = h
	bf = d
	bg = 1449
	goto D
e:
	dl = c
	dm = aY
	dn = e
	do = aZ
	dp = g
	dq = d
	dr = a0
	goto C
aw:
	aY = 0
	aZ = n
	a0 = 1444
	goto e
ax:
	bT = 0
	bh = c
	bi = bT
	bj = e
	bk = n
	bl = g
	aC = d
	bm = bT
	bn = l
	bo = 1444
	bp = bT
	bq = bT
	goto q
bK:
	bN = 0
	aQ = bN
	n = bN
	cW = bN
	eq = bN
bQ:
	io = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = *(*int32)(unsafe.Add(a, uint32(io+cW)))
	er = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < er {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = er + 1
bR:
	if aQ == 0 {
		goto J
	}
	es = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < es {
		goto J
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = et
	if et != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
J:
	eu = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[428])))
	cX = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[435])))
	iq = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, ip, cX, iq)
	a = m.M
	if aR == 0 {
		goto bS
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ev {
		l = aR
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ev + 1
	l = aR
ay:
	ey = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[428])))
	cY = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[436])))
	iv = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, iu, cY, iv)
	a = m.M
	if aS == 0 {
		goto bT
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ez {
		T = aS
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ez + 1
	T = aS
az:
	eC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eC {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eC + 1
bU:
	bO = 1444
	aT = m.Env.PyDict_New(m)
	a = m.M
	if aT != 0 {
		goto bV
	}
	eD = 0
	bh = c
	bi = eD
	bj = e
	bk = n
	bl = g
	aC = d
	bm = e
	bn = l
	bo = bO
	bp = T
	bq = eD
	goto q
bW:
	iM = *(*int32)(unsafe.Add(a, uint32(d)))
	bR = e
	c3 = iM
	bS = F
	goto bL
bS:
	ew = m.Env.PyErr_Occurred(m)
	a = m.M
	if ew == 0 {
		goto bX
	}
	ir = m.G13
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = m.Env.PyErr_GivenExceptionMatches(m, ew, is)
	a = m.M
	if it == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	ex = Fn4947(m, cX)
	a = m.M
	if ex == 0 {
		goto aw
	}
	l = ex
	goto ay
bT:
	eA = m.Env.PyErr_Occurred(m)
	a = m.M
	if eA == 0 {
		goto bY
	}
	iw = m.G13
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	iy = m.Env.PyErr_GivenExceptionMatches(m, eA, ix)
	a = m.M
	if iy == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bY:
	eB = Fn4947(m, cY)
	a = m.M
	if eB == 0 {
		goto ax
	}
	T = eB
	goto az
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	eE = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aU = m.Env.PyObject_VectorcallMethod(m, iA, b+64, int32(-2147483645), int32(0))
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eF {
		goto aA
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eG
	if eG != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aA:
	eH = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eH {
		goto aB
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eI
	if eI != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aB:
	if aU == 0 {
		cZ = 0
		bh = c
		bi = cZ
		bj = e
		bk = n
		bl = g
		aC = d
		bm = cZ
		bn = l
		bo = bO
		bp = T
		bq = cZ
		goto q
	}
	iB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	iC = m.G27
	if iB == iC {
		goto bZ
	}
	eN = -2147483646
	ax = 0
	aV = l
	eO = aM
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	y = Fn4931(m, aV, eO, eN)
	a = m.M
	if ax == 0 {
		goto K
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eP {
		goto K
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eQ
	if eQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
K:
	eR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eR {
		goto aC
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eS
	if eS != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aC:
	eT = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eT {
		goto aD
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eU
	if eU != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aD:
	eV = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eV {
		goto aE
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eW
	if eW != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aE:
	ay = 0
	if y == ay {
		aY = ay
		aZ = n
		a0 = bO
		goto e
	}
	eX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eX {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = eX + 1
b1:
	eY = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	F = m.Env.PyObject_VectorcallMethod(m, iE, b+64, int32(-2147483646), int32(0))
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eZ {
		goto L
	}
	c2 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c2
	if c2 != 0 {
		e1 = c2
		goto b2
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < e0 {
		goto L
	}
	e1 = e0
b2:
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = e2
	if e2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	if F == 0 {
		aY = ay
		aZ = n
		a0 = bO
		goto e
	}
	if n == 0 {
		goto M
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e3 {
		goto M
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e4
	if e4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	iF = m.G5
	if F == iF {
		goto b3
	}
	e5 = 1446
	o = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if o != 0 {
		goto b4
	}
	aY = ay
	aZ = F
	a0 = e5
	goto e
bZ:
	c0 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < eJ {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = eJ + 1
b5:
	eK = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < eK {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = eK + 1
b6:
	eL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eL {
		goto aF
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eM
	if eM != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aF:
	eN = 3
	ax = c1
	aV = c0
	eO = b + 64
	goto b0
f:
	fe = eq + 1
	iL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fe < iL {
		aQ = e
		n = F
		cW = cW + 4
		eq = fe
		goto bQ
	}
	goto bW
aG:
	fc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fc {
		goto f
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fd
	if fd != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto f
b3:
	fa = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fa <= bQ {
		goto aH
	}
	if bQ <= fa>>1 {
		goto aH
	}
	fb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fb {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fb + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bQ + 1
	iI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(iI+bQ<<2))) = e
	goto f
b4:
	e6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e6 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = e6 + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = e
	e7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e7 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = e7 + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = F
	e8 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if e8 <= bP {
		goto aI
	}
	if bP <= e8>>1 {
		goto aI
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e9 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = e9 + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bP + 1
	iG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(iG+bP<<2))) = o
	goto aG
aI:
	iH = m.Env.PyList_Append(m, g, o)
	a = m.M
	if iH != -1 {
		goto aG
	}
	gI = c
	gJ = ay
	gK = e
	gL = F
	gM = g
	gN = d
	gO = e5
	gP = o
	goto ae
aH:
	iJ = m.Env.PyList_Append(m, g, e)
	a = m.M
	iK = m.G5
	if iJ != -1 {
		goto f
	}
	aY = ay
	aZ = iK
	a0 = 1448
	goto e
N:
	cq = c
	cr = 1449
	cs = bR
	ct = 0
	cu = bS
	cv = g
	goto n
bM:
	fi = m.Env.PyErr_Occurred(m)
	a = m.M
	if fi == 0 {
		goto cb
	}
	iP = m.G13
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = m.Env.PyErr_GivenExceptionMatches(m, fi, iQ)
	a = m.M
	if iR == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cb:
	fj = Fn4947(m, c4)
	a = m.M
	if fj == 0 {
		goto N
	}
	G = fj
	goto av
bN:
	iV = m.Env.PyObject_GetAttr(m, G, fk)
	a = m.M
	H = iV
	goto bO
bP:
	fm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fm {
		goto aJ
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fn
	if fn != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aJ:
	iW = *(*int32)(unsafe.Add(a, uint32(H)+4))
	iX = m.G27
	if iW == iX {
		goto cc
	}
	aX = H
	fs = -2147483647
	az = 0
	ft = aM
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	fu = Fn4931(m, aX, ft, fs)
	a = m.M
	if az == 0 {
		goto O
	}
	fv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fv {
		goto O
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fw
	if fw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
O:
	fx = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fx {
		goto aK
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fy
	if fy != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aK:
	if fu == 0 {
		goto N
	}
	I = bR
	z = fu
	J = bS
	K = g
	goto ap
cc:
	c5 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < fo {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = fo + 1
ce:
	fp = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < fp {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = fp + 1
cf:
	fq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fq {
		goto aL
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fr
	if fr != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aL:
	aX = c5
	fs = 2
	az = c6
	ft = b + 64
	goto cd
bz:
	fA = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[428])))
	c7 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[432])))
	iZ = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, iY, c7, iZ)
	a = m.M
	if a1 == 0 {
		goto cg
	}
	fB = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fB {
		L = a1
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = fB + 1
	L = a1
aM:
	i3 = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[440])))
	i4 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(i4)+72))
	if fF == 0 {
		goto ch
	}
	i5 = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, L, fE)
	a = m.M
	N = i5
ci:
	if N != 0 {
		goto cj
	}
	c8 = 0
	cd = c
	ce = I
	cf = b
	cg = z
	ch = J
	ci = K
	cj = c8
	ck = h
	cl = d
	cm = c8
	cn = 1452
	co = c8
	cp = L
	goto ab
cg:
	fC = m.Env.PyErr_Occurred(m)
	a = m.M
	if fC == 0 {
		goto aN
	}
	i0 = m.G13
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_GivenExceptionMatches(m, fC, i1)
	a = m.M
	if i2 != 0 {
		goto ck
	}
	q = c
	r = I
	s = b
	t = z
	u = J
	v = K
	w = h
	x = d
	B = 1452
	goto a
aN:
	fD = Fn4947(m, c7)
	a = m.M
	if fD != 0 {
		L = fD
		goto aM
	}
	q = c
	r = I
	s = b
	t = z
	u = J
	v = K
	w = h
	x = d
	B = 1452
	goto a
ck:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
ch:
	i6 = m.Env.PyObject_GetAttr(m, L, fE)
	a = m.M
	N = i6
	goto ci
cj:
	fG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fG {
		goto aO
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fH
	if fH != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aO:
	i7 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	i8 = m.G27
	if i7 == i8 {
		goto cl
	}
	a2 = N
	fM = -2147483647
	fN = aM
	aA = 0
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	bU = Fn4931(m, a2, fN, fM)
	a = m.M
	if aA == 0 {
		goto P
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fO {
		goto P
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fP
	if fP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
P:
	fQ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fQ {
		goto aP
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fR
	if fR != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aP:
	if bU != 0 {
		goto cn
	}
	cq = c
	cr = 1452
	cs = I
	ct = z
	cu = J
	cv = K
	goto n
cl:
	c9 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	da = *(*int32)(unsafe.Add(a, uint32(N)+12))
	fI = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < fI {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = fI + 1
co:
	fJ = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < fJ {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = fJ + 1
cp:
	fK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fK {
		goto aQ
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fL
	if fL != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aQ:
	a2 = c9
	fM = 2
	fN = b + 64
	aA = da
	goto cm
cn:
	fS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fS {
		U = I
		V = J
		W = K
		p = bU
		goto d
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fT
	if fT != 0 {
		U = I
		V = J
		W = K
		p = bU
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	U = I
	V = J
	W = K
	p = bU
	goto d
Q:
	cq = c
	cr = 1454
	cs = U
	ct = p
	cu = V
	cv = W
	goto n
bx:
	fU = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[428])))
	db = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[432])))
	ja = *(*int32)(unsafe.Add(a, uint32(db)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, i9, db, ja)
	a = m.M
	if a3 == 0 {
		goto cq
	}
	fV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fV {
		O = a3
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = fV + 1
	O = a3
aR:
	je = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[441])))
	jf = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(jf)+72))
	if fZ == 0 {
		goto cr
	}
	jg = m.T0[fZ].(func(*base.Module, int32, int32) int32)(m, O, fY)
	a = m.M
	P = jg
cs:
	if P != 0 {
		goto ct
	}
	bV = 0
	b2 = c
	b3 = O
	b4 = U
	b5 = p
	b6 = V
	b7 = W
	b8 = bV
	b9 = bV
	ca = 1454
	cb = bV
	cc = bV
	goto ac
cq:
	fW = m.Env.PyErr_Occurred(m)
	a = m.M
	if fW == 0 {
		goto cu
	}
	jb = m.G13
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = m.Env.PyErr_GivenExceptionMatches(m, fW, jc)
	a = m.M
	if jd == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cu:
	fX = Fn4947(m, db)
	a = m.M
	if fX == 0 {
		goto Q
	}
	O = fX
	goto aR
cr:
	jh = m.Env.PyObject_GetAttr(m, O, fY)
	a = m.M
	P = jh
	goto cs
ct:
	f0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f0 {
		goto aS
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = f1
	if f1 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aS:
	ji = *(*int32)(unsafe.Add(a, uint32(P)+4))
	jj = m.G27
	if ji == jj {
		goto cv
	}
	aB = 0
	f6 = -2147483647
	f7 = aM
	a4 = P
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	bW = Fn4931(m, a4, f7, f6)
	a = m.M
	if aB == 0 {
		goto R
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < f8 {
		goto R
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = f9
	if f9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
R:
	ga = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ga {
		goto aT
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gb
	if gb != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aT:
	if bW == 0 {
		goto Q
	}
	gc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gc {
		Q = bW
		goto G
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gd
	if gd != 0 {
		Q = bW
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	Q = bW
	goto G
cv:
	dc = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(P)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < f2 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = f2 + 1
cx:
	f3 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < f3 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = f3 + 1
cy:
	f4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < f4 {
		goto aU
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f5
	if f5 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aU:
	aB = dd
	f6 = 2
	f7 = b + 64
	a4 = dc
	goto cw
by:
	*(*int32)(unsafe.Add(a, uint32(Q))) = ge + 1
	aD = c
	aE = U
	aF = b
	aG = Q
	aH = V
	aI = W
	aJ = h
	aK = Q
	aL = d
	goto m
aV:
	if 1073741823 < dg {
		goto aW
	}
	gl = dg + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gl
	if gl != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	if f == a6 {
		c = f
		j = A
		bJ = 1
		goto b
	}
	goto ak
bl:
	gk = m.Env.PyErr_Occurred(m)
	a = m.M
	if gk == 0 {
		goto cz
	}
	jm = m.G13
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = m.Env.PyErr_GivenExceptionMatches(m, gk, jn)
	a = m.M
	if jo == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cz:
	df = Fn4947(m, de)
	a = m.M
	if df == 0 {
		goto ag
	}
	jp = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = jp
	a6 = df
	goto aV
bm:
	gj = gi + 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gj
	dg = gj
	a6 = a5
	goto aV
aW:
	if f == a6 {
		c = f
		j = A
		bJ = 1
		goto b
	}
	goto ak
aX:
	if 1073741823 < dj {
		goto aY
	}
	gr = dj + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gr
	if gr != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	if f == a8 {
		c = f
		j = A
		bI = 1
		goto b
	}
	goto al
bn:
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq == 0 {
		goto cA
	}
	js = m.G13
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	ju = m.Env.PyErr_GivenExceptionMatches(m, gq, jt)
	a = m.M
	if ju == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cA:
	di = Fn4947(m, dh)
	a = m.M
	if di == 0 {
		goto ah
	}
	jv = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = jv
	a8 = di
	goto aX
bo:
	gp = gn + 1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gp
	dj = gp
	a8 = a7
	goto aX
aY:
	if f == a8 {
		c = f
		j = A
		bI = 1
		goto b
	}
	goto al
bq:
	gx = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gx <= bX {
		goto aZ
	}
	if bX <= gx>>1 {
		goto aZ
	}
	gy = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gy {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = gy + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bX + 1
	jy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(jy+bX<<2))) = R
cC:
	gA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gA {
		c = f
		j = A
		goto b
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gB
	if gB != 0 {
		c = f
		j = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	c = f
	j = A
	goto b
aZ:
	jz = m.Env.PyList_Append(m, d, R)
	a = m.M
	if jz != -1 {
		goto cC
	}
	gz = 0
	dl = f
	dm = R
	dn = gz
	do = gz
	dp = gw
	dq = i
	dr = gv
	goto C
bh:
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gD
	gE = 0
	if gD != 0 {
		q = a9
		r = ba
		s = b
		t = gE
		u = bb
		v = bc
		w = be
		x = bf
		B = bg
		goto a
	}
	g2 = a9
	g3 = ba
	g4 = b
	g5 = gE
	g6 = bb
	g7 = bc
	g8 = bd
	g9 = be
	ha = bf
	hb = bg
	goto aa
}
func Fn5330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ht, b, c0, hu, bd, c1, b0, c2, b1, c3, hv, hw, b2, c4, b3, c5 int32
	var be, hx, hy, hz, hA, hB, c6, b4, b5, c7, hC, c8, c9, b6, Z, aa int32
	var hD, hE, hF, hG, da, b7, bf, F, hH, hI, db, hJ, ab, dc, hK, hL int32
	var e, b8, aA, dd, de, d, b9, bg, aB, hM, hN, hO, hP, ca, df, G int32
	var dg, hQ, dh, hR, hS, hT, cb, di, dj, dk, hU, cc, hV, aC, dl, dm int32
	var hW, hX, hY, dn, p, hZ, do, h0, dp, h1, h2, f, bh, dq, dr, ds int32
	var h3, cd, h4, aD, dt, du, h5, h6, h7, dv, q, h8, h9, ce, cf, dw int32
	var dx, dy, dz, aE, dA, ac, dB, ia, ib, H, dC, dD, dE, dF, dG, ic int32
	var cg, id, aF, dH, dI, ie, ig, ih, dJ, r, ii, dK, ij, dL, ik, il int32
	var s, dM, dN, dO, im, in, ch, ci, dP, dQ, dR, dS, ad, aG, dT, dU int32
	var dV, ae, dW, dX, dY, dZ, d0, io, ip, cj, ck, d1, d2, d3, d4, af int32
	var I, d5, d6, d7, iq, J, d8, c, d9, ea, eb, ec, ed, ee, ef, eg int32
	var eh, ei, bi, ej, ek, el, em, cl, en, ir, cm, is, aH, eo, ep, it int32
	var iu, iv, eq, t, iw, er, ix, es, iy, iz, ag, cn, co, cp, cq, cr int32
	var et, eu, ev, ew, ex, iA, cs, iB, aI, ey, ez, iC, iD, iE, eA, u int32
	var iF, eB, iG, eC, iH, iI, ah, bj, eD, eE, eF, eG, eH, iJ, ct, iK int32
	var aJ, eI, eJ, iL, iM, iN, eK, v, iO, eL, iP, eM, iQ, iR, g, eN int32
	var eO, iS, eP, iT, eQ, iU, iV, K, iW, iX, cu, cv, eR, eS, eT, eU int32
	var eV, L, eW, ai, iY, N, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6 int32
	var cw, e7, e8, e9, fa, fb, iZ, i0, O, fc, i1, i2, aj, fd, fe, ff int32
	var fg, fh, cx, aK, h, fi, fj, i3, i4, i5, i6, w, i7, fk, i8, fl int32
	var i9, ja, i, jb, fm, fn, jc, fo, jd, fp, je, jf, x, jg, jh, ji int32
	var cy, cz, fq, fr, fs, ft, aL, fu, fv, P, jj, Q, fw, fx, fy, fz int32
	var fA, fB, fC, fD, jk, fE, jl, jm, jn, jo, jp, y, jq, fF, jr, fG int32
	var js, jt, j, ju, cA, fH, fI, jv, fJ, jw, fK, jx, jy, R, jz, jA int32
	var jB, cB, cC, fL, fM, fN, fO, fP, fQ, ak, bk, jC, S, fR, fS, fT int32
	var fU, fV, fW, fX, fY, cD, fZ, f0, f1, jD, jE, jF, jG, k, jH, f2 int32
	var bl, jI, jJ, jK, f3, z, f4, jL, jM, jN, f5, aM, f6, f7, jO, jP int32
	var cE, cF, f8, f9, ga, gb, aN, gc, cG, gd, aO, ge, gf, gg, gh, bm int32
	var cH, gi, gj, gk, aP, gl, cI, cJ, cK, gm, bn, bo, bp, bq, br, bs int32
	var gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD int32
	var bt, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, cU, gP, cV, cW, cX, gQ, gR, gS, gT, gU, gV int32
	var cY, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, gW, gX, bE, bF, T int32
	var bG, bH, bI, bJ, bK, bL, gY, gZ, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var aQ, al, am, an, ao, ap, aq, ar, as, g0, g1, at, au, av, aw, ax int32
	var ay, az, aR, aS, aT, aU, aV, aW, aX, g2, g3, U, aY, aZ, a0, a1 int32
	var a2, g4, g5, a3, a4, a5, a6, a7, g6, g7, a8, bU, a9, ba, g8, cZ int32
	var g9, ha, l, n, o, hb, A, B, C, D, hc, hd, V, W, X, Y int32
	var he, hf, hg, hh, hi, hj, E, bV, hk, hl, bW, hm, hn, bb, bX, jQ int32
	var jR, jS, bY, ho, hp, bZ, hq, hr, hs, bc int32
	var jT int64
	_, _ = hz, jS
	ht = m.G0
	b = ht - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	c0 = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hu
	jT = *(*int64)(unsafe.Add(a, uint32(c0)+uint32(_consts[443])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jT
	if l3 == 0 {
		goto E
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bd < 0 {
		goto d
	}
	if bd == 0 {
		goto E
	}
	c1 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aM
	case 1:
		goto F
	case 2:
		goto aN
	default:
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = be + 77929
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = be + 27185
	hx = m.G10
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = m.Env.PyErr_Format(m, hy, be+122245, b)
	a = m.M
e:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bZ == 0 {
		goto k
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hq {
		goto k
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hr
	if hr != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
k:
	hs = m.G1
	Fn4944(m, hs+77878, 1927, hs+3579)
	a = m.M
	bc = 0
f:
	m.G0 = b + 96
	return bc
d:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bY == 0 {
		goto e
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ho {
		goto e
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hp
	if hp != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bX + 77929
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bX + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bX + 27185
	jQ = m.G10
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = m.Env.PyErr_Format(m, jR, bX+122245, b+32)
	a = m.M
	goto d
aP:
	bb = Z + 2
	goto b
aQ:
	bb = Z + 3
	goto b
g:
	b7 = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	F = *(*int32)(unsafe.Add(a, uint32(b)+64))
	hH = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[445])))
	db = 1
	hJ = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[446])))
	ab = Fn4923(m, hI, b+80, db, hJ, db)
	a = m.M
	if ab != 0 {
		goto aR
	}
	dc = m.G1
	Fn4944(m, dc+77878, 1928, dc+3579)
	a = m.M
	E = 0
h:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bV == 0 {
		goto l
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hk {
		goto l
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hl
	if hl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
l:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bW == 0 {
		bc = E
		goto f
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hm {
		bc = E
		goto f
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hn
	if hn != 0 {
		bc = E
		goto f
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	bc = E
	goto f
G:
	c6 = (2 - l2) & 3
	if c6 == 0 {
		b6 = l2
		goto aS
	}
	b4 = l2
	b5 = b + 64 + l2<<2
	c7 = c6
aT:
	hC = *(*int32)(unsafe.Add(a, uint32(b5)))
	if hC == 0 {
		bb = b4
		goto b
	}
	c8 = b4 + 1
	c9 = c7 + -1
	if c9 != 0 {
		b4 = c8
		b5 = b5 + 4
		c7 = c9
		goto aT
	}
	b6 = c8
aS:
	if uint32(l2+1) < 3 {
		goto g
	}
	Z = b6
	aa = b + 64 + b6<<2
aU:
	hD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if hD == 0 {
		bb = Z
		goto b
	}
	hE = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if hE != 0 {
		goto aV
	}
	bb = Z + 1
	goto b
aM:
	hA = m.G1
	hB = Fn5146(m, l3, c1, b+80, b+64, l2, bd, hA+77929)
	a = m.M
	if hB < 0 {
		goto d
	}
	goto G
E:
	if l2 != 2 {
		goto aO
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c4 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < c4 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = c4 + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < c5 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = c5 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b3
	goto g
F:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < c3 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = c3 + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b1
	hv = m.G1
	hw = Fn5146(m, l3, c1, b+80, b+64, l2, bd, hv+77929)
	a = m.M
	if hw < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto G
aN:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < c2 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = c2 + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0
	goto F
aV:
	hF = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	if hF == 0 {
		goto aP
	}
	hG = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	if hG == 0 {
		goto aQ
	}
	da = Z + 4
	if da != 2 {
		Z = da
		aa = aa + 16
		goto aU
	}
	goto g
aR:
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[444])))
	e = Fn4924(m, ab, hL)
	a = m.M
	if e != 0 {
		goto a0
	}
	b8 = 0
	cn = ab
	co = b8
	cp = 1928
	cq = b8
	cr = b8
H:
	bn = cn
	bo = 0
	bp = co
	bq = cp
	br = cq
	bs = cr
m:
	gn = bn
	gp = bo
	gq = 0
	gr = bp
	gs = bq
	gt = br
	gu = bs
a1:
	gv = gn
	gw = 0
	gx = gp
	gy = gq
	gz = gr
	gA = gs
	gB = gt
	gC = gu
a2:
	gD = 0
	bt = gv
	gE = gw
	gF = gx
	gG = gy
	gH = gD
	gI = gD
	gJ = gz
	gK = gA
	gL = gB
	gM = gC
a3:
	gN = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gN {
		goto I
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gO
	if gO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
I:
	cL = gE
	cM = gF
	cN = gG
	cO = gH
	cP = gI
	cQ = gJ
	cR = gK
	cS = gM
	cT = gL
a4:
	cU = 0
	if cM == cU {
		bE = cU
		bF = cL
		T = cN
		bG = cO
		bH = cP
		bI = cQ
		bJ = cR
		bK = cS
		bL = cT
		goto n
	}
	bu = cU
	bv = cL
	bw = cM
	bx = cN
	by = cO
	bz = cP
	bA = cQ
	bB = cR
	bC = cS
	bD = cT
a5:
	gW = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gW {
		bE = bu
		bF = bv
		T = bx
		bG = by
		bH = bz
		bI = bA
		bJ = bB
		bK = bC
		bL = bD
		goto n
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gX
	if gX != 0 {
		bE = bu
		bF = bv
		T = bx
		bG = by
		bH = bz
		bI = bA
		bJ = bB
		bK = bC
		bL = bD
		goto n
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	bE = bu
	bF = bv
	T = bx
	bG = by
	bH = bz
	bI = bA
	bJ = bB
	bK = bC
	bL = bD
n:
	if T == 0 {
		goto o
	}
	gY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gY {
		goto o
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gZ
	if gZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
o:
	bM = bF
	bN = bE
	bO = bG
	bP = bH
	bQ = bI
	bR = bJ
	bS = bK
	bT = bL
J:
	if bM == 0 {
		at = bN
		au = bO
		av = bP
		aw = bQ
		ax = bR
		ay = bS
		az = bT
		goto i
	}
	al = bM
	am = bN
	an = bO
	ao = bP
	ap = bQ
	aq = bR
	ar = bS
	as = bT
p:
	g0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < g0 {
		at = am
		au = an
		av = ao
		aw = ap
		ax = aq
		ay = ar
		az = as
		goto i
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = g1
	if g1 != 0 {
		at = am
		au = an
		av = ao
		aw = ap
		ax = aq
		ay = ar
		az = as
		goto i
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	at = am
	au = an
	av = ao
	aw = ap
	ax = aq
	ay = ar
	az = as
i:
	if au == 0 {
		U = at
		aY = av
		aZ = aw
		a0 = ax
		a1 = ay
		a2 = az
		goto q
	}
	aR = at
	aS = au
	aT = av
	aU = aw
	aV = ax
	aW = ay
	aX = az
K:
	g2 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < g2 {
		U = aR
		aY = aT
		aZ = aU
		a0 = aV
		a1 = aW
		a2 = aX
		goto q
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = g3
	if g3 != 0 {
		U = aR
		aY = aT
		aZ = aU
		a0 = aV
		a1 = aW
		a2 = aX
		goto q
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	U = aR
	aY = aT
	aZ = aU
	a0 = aV
	a1 = aW
	a2 = aX
q:
	if U == 0 {
		goto r
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < g4 {
		goto r
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = g5
	if g5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
r:
	if aY == 0 {
		a8 = aZ
		bU = a0
		a9 = a1
		ba = a2
		goto s
	}
	a3 = aY
	a4 = aZ
	a5 = a0
	a6 = a1
	a7 = a2
L:
	g6 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < g6 {
		a8 = a4
		bU = a5
		a9 = a6
		ba = a7
		goto s
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = g7
	if g7 != 0 {
		a8 = a4
		bU = a5
		a9 = a6
		ba = a7
		goto s
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	a8 = a4
	bU = a5
	a9 = a6
	ba = a7
s:
	g8 = m.G1
	Fn4944(m, g8+77878, bU, g8+3579)
	a = m.M
	cZ = 0
	if e == cZ {
		V = cZ
		W = a8
		X = a9
		Y = ba
		goto t
	}
	A = cZ
	B = a8
	C = a9
	D = ba
c:
	hc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hc {
		V = A
		W = B
		X = C
		Y = D
		goto t
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hd
	if hd != 0 {
		V = A
		W = B
		X = C
		Y = D
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	V = A
	W = B
	X = C
	Y = D
t:
	if Y == 0 {
		goto u
	}
	he = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < he {
		goto u
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hf
	if hf != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
u:
	if X == 0 {
		goto v
	}
	hg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hg {
		goto v
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hh
	if hh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
v:
	if W == 0 {
		E = V
		goto h
	}
	hi = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hi {
		E = V
		goto h
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hj
	if hj != 0 {
		E = V
		goto h
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	E = V
	goto h
a:
	hb = m.G1
	Fn4944(m, hb+77878, l, hb+3579)
	a = m.M
	A = 0
	B = n
	C = o
	D = d
	goto c
M:
	ha = 0
	l = g9
	n = ha
	o = ha
	goto a
N:
	g9 = 1931
	goto M
w:
	aQ = 0
	al = f
	am = aQ
	an = aQ
	ao = aQ
	ap = aQ
	aq = 1932
	ar = aQ
	as = d
	goto p
O:
	cY = 0
	bu = gQ
	bv = gR
	bw = gS
	bx = cY
	by = gT
	bz = gU
	bA = cY
	bB = gV
	bC = cY
	bD = d
	goto a5
x:
	gQ = cV
	gR = f
	gS = H
	gT = 0
	gU = cW
	gV = cX
	goto O
P:
	gP = 0
	cV = gP
	cW = gP
	cX = 1932
	goto x
j:
	l = 1934
	n = 0
	o = c
	goto a
a6:
	et = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < et {
		goto Q
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eu
	if eu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Q:
	ev = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ev {
		goto R
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ew
	if ew != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
R:
	if bf == ag {
		goto S
	}
	ex = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[428])))
	cs = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[447])))
	iB = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, iA, cs, iB)
	a = m.M
	if aI == 0 {
		goto a7
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ey {
		u = aI
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ey + 1
	u = aI
T:
	iF = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[448])))
	iG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(iG)+72))
	if eC == 0 {
		goto a8
	}
	iH = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, u, eB)
	a = m.M
	ah = iH
a9:
	if ah != 0 {
		goto ba
	}
	bj = 0
	al = u
	am = bj
	an = bj
	ao = bj
	ap = bj
	aq = 1934
	ar = c
	as = d
	goto p
a0:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aA + 1
	if aA == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	dd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dd {
		goto U
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = de
	if de != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
U:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		g9 = 1930
		goto M
	}
	b9 = 1930
	bg = 0
	aB = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[449])))
	hN = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[450])))
	hO = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[428])))
	hP = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[451])))
	ca = Fn4932(m, aB+808872, bg, hM, bg, hN, hO, hP)
	a = m.M
	if ca == 0 {
		df = 0
		cn = d
		co = df
		cp = b9
		cq = bg
		cr = df
		goto H
	}
	G = m.Env.PyList_New(m, int32(1))
	a = m.M
	if G == 0 {
		dg = 0
		bn = d
		bo = ca
		bp = dg
		bq = b9
		br = bg
		bs = dg
		goto m
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = ca
	dh = 0
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[452])))
	hT = m.Env.PyDict_SetItem(m, d, hS, G)
	a = m.M
	if !(dh <= hT) {
		cb = 0
		gn = d
		gp = cb
		gq = G
		gr = cb
		gs = b9
		gt = dh
		gu = cb
		goto a1
	}
	di = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < di {
		goto V
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dj
	if dj != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
V:
	dk = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[428])))
	cc = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[432])))
	hV = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, hU, cc, hV)
	a = m.M
	if aC == 0 {
		goto bb
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dl {
		p = aC
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dl + 1
	p = aC
W:
	hZ = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[453])))
	h0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(h0)+72))
	if dp == 0 {
		goto bc
	}
	h1 = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, p, do)
	a = m.M
	f = h1
bd:
	if f != 0 {
		goto be
	}
	bh = 0
	gQ = bh
	gR = bh
	gS = p
	gT = bh
	gU = bh
	gV = 1931
	goto O
bb:
	dm = m.Env.PyErr_Occurred(m)
	a = m.M
	if dm == 0 {
		goto bf
	}
	hW = m.G13
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = m.Env.PyErr_GivenExceptionMatches(m, dm, hX)
	a = m.M
	if hY == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	dn = Fn4947(m, cc)
	a = m.M
	if dn == 0 {
		goto N
	}
	p = dn
	goto W
bc:
	h2 = m.Env.PyObject_GetAttr(m, p, do)
	a = m.M
	f = h2
	goto bd
be:
	dq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dq {
		goto X
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dr
	if dr != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
X:
	ds = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[428])))
	cd = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[454])))
	h4 = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, h3, cd, h4)
	a = m.M
	if aD == 0 {
		goto bg
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dt {
		q = aD
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dt + 1
	q = aD
Y:
	h8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	h9 = m.G27
	if h8 == h9 {
		goto bh
	}
	aE = q
	dA = b + 84
	ac = 0
	dB = -2147483647
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ib
	H = Fn4931(m, aE, dA, dB)
	a = m.M
	if ac == 0 {
		goto z
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dC {
		goto z
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dD
	if dD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
z:
	dE = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dE {
		goto Z
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dF
	if dF != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
Z:
	if H == 0 {
		goto w
	}
	dG = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[428])))
	cg = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[432])))
	id = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, ic, cg, id)
	a = m.M
	if aF == 0 {
		goto bj
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dH {
		r = aF
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dH + 1
	r = aF
aa:
	ii = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[456])))
	ij = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(ij)+72))
	if dL == 0 {
		goto bk
	}
	ik = m.T0[dL].(func(*base.Module, int32, int32) int32)(m, r, dK)
	a = m.M
	s = ik
bl:
	dM = 1932
	if s != 0 {
		goto bm
	}
	cV = r
	cW = 0
	cX = dM
	goto x
bg:
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto bn
	}
	h5 = m.G13
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = m.Env.PyErr_GivenExceptionMatches(m, du, h6)
	a = m.M
	if h7 == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	dv = Fn4947(m, cd)
	a = m.M
	if dv == 0 {
		goto w
	}
	q = dv
	goto Y
bh:
	ce = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < dw {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = dw + 1
bo:
	dx = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dx {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = dx + 1
bp:
	dy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dy {
		goto ab
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dz
	if dz != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ab:
	aE = ce
	dA = b + 80
	ac = cf
	dB = 2
	goto bi
bj:
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI == 0 {
		goto bq
	}
	ie = m.G13
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = m.Env.PyErr_GivenExceptionMatches(m, dI, ig)
	a = m.M
	if ih == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	dJ = Fn4947(m, cg)
	a = m.M
	if dJ == 0 {
		goto P
	}
	r = dJ
	goto aa
bk:
	il = m.Env.PyObject_GetAttr(m, r, dK)
	a = m.M
	s = il
	goto bl
bm:
	dN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dN {
		goto ac
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dO
	if dO != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ac:
	im = *(*int32)(unsafe.Add(a, uint32(s)+4))
	in = m.G27
	if im == in {
		goto br
	}
	ad = 0
	aG = s
	dT = b + 84
	dU = -2147483648
bs:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = Fn4931(m, aG, dT, dU)
	a = m.M
	if ad == dV {
		goto A
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dW {
		goto A
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dX
	if dX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
A:
	dY = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dY {
		goto ad
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dZ
	if dZ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ad:
	if ae != 0 {
		goto bt
	}
	d0 = 0
	cV = d0
	cW = d0
	cX = dM
	goto x
br:
	ch = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < dP {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = dP + 1
bu:
	dQ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < dQ {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = dQ + 1
bv:
	dR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dR {
		goto ae
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dS
	if dS != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	ad = ci
	aG = ch
	dT = b + 80
	dU = 1
	goto bs
bt:
	io = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ip = m.G27
	if io == ip {
		goto bw
	}
	af = f
	I = 0
	d5 = -2147483647
	d6 = b + 80 | 4
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	d7 = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[457])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = iq
	J = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[458])))
	if J == 0 {
		ej = af
		ek = H
		el = I
		em = ae
		goto by
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d8 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = d8 + 1
bz:
	c = m.Env.PyObject_Vectorcall(m, af, d6, d5, J)
	a = m.M
	if I == 0 {
		goto B
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d9 {
		goto B
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ea
	if ea != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	eb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eb {
		goto af
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ec
	if ec != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
af:
	ed = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ed {
		goto ag
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ee
	if ee != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ag:
	ef = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ef {
		goto ah
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eg
	if eg != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ah:
	eh = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eh {
		goto ai
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ei
	if ei != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ai:
	if c != 0 {
		goto bA
	}
	bi = 0
	ej = bi
	ek = bi
	el = bi
	em = bi
by:
	cl = 0
	cL = ej
	cM = ek
	cN = el
	cO = em
	cP = cl
	cQ = cl
	cR = 1931
	cS = cl
	cT = d
	goto a4
bw:
	cj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < d1 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = d1 + 1
bB:
	d2 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < d2 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = d2 + 1
bC:
	d3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d3 {
		goto aj
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d4
	if d4 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aj:
	af = cj
	I = ck
	d5 = 2
	d6 = b + 80
	goto bx
bA:
	en = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[428])))
	cm = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[459])))
	is = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, ir, cm, is)
	a = m.M
	if aH == 0 {
		goto bD
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eo {
		t = aH
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = eo + 1
	t = aH
ak:
	iw = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[448])))
	ix = *(*int32)(unsafe.Add(a, uint32(t)+4))
	es = *(*int32)(unsafe.Add(a, uint32(ix)+72))
	if es == 0 {
		goto bE
	}
	iy = m.T0[es].(func(*base.Module, int32, int32) int32)(m, t, er)
	a = m.M
	ag = iy
bF:
	if ag != 0 {
		goto a6
	}
	cn = t
	co = 0
	cp = 1934
	cq = d
	cr = c
	goto H
bD:
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep == 0 {
		goto bG
	}
	it = m.G13
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = m.Env.PyErr_GivenExceptionMatches(m, ep, iu)
	a = m.M
	if iv == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	eq = Fn4947(m, cm)
	a = m.M
	if eq == 0 {
		goto j
	}
	t = eq
	goto ak
bE:
	iz = m.Env.PyObject_GetAttr(m, t, er)
	a = m.M
	ag = iz
	goto bF
al:
	l = 1936
	n = 0
	o = c
	goto a
C:
	gm = 0
	aR = gm
	aS = cI
	aT = gm
	aU = cJ
	aV = cK
	aW = c
	aX = d
	goto K
bH:
	fb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fb {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = fb + 1
bI:
	iZ = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = iZ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	i0 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[426])))
	if O != 0 {
		goto bJ
	}
	fh = F
bK:
	cx = 0
	at = cx
	au = fh
	av = cx
	aw = cx
	ax = 1940
	ay = c
	az = d
	goto i
S:
	eH = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[428])))
	ct = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[432])))
	iK = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, iJ, ct, iK)
	a = m.M
	if aJ == 0 {
		goto bL
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eI {
		v = aJ
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eI + 1
	v = aJ
am:
	iO = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[460])))
	iP = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(iP)+72))
	if eM == 0 {
		goto bM
	}
	iQ = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, v, eL)
	a = m.M
	g = iQ
bN:
	if g != 0 {
		goto bO
	}
	a3 = v
	a4 = 0
	a5 = 1936
	a6 = c
	a7 = d
	goto L
a7:
	ez = m.Env.PyErr_Occurred(m)
	a = m.M
	if ez == 0 {
		goto bP
	}
	iC = m.G13
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_GivenExceptionMatches(m, ez, iD)
	a = m.M
	if iE == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bP:
	eA = Fn4947(m, cs)
	a = m.M
	if eA == 0 {
		goto j
	}
	u = eA
	goto T
a8:
	iI = m.Env.PyObject_GetAttr(m, u, eB)
	a = m.M
	ah = iI
	goto a9
ba:
	eD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eD {
		goto an
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eE
	if eE != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
an:
	eF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eF {
		goto ao
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eG
	if eG != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ao:
	if bf != ah {
		goto bH
	}
	goto S
bL:
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ == 0 {
		goto bQ
	}
	iL = m.G13
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = m.Env.PyErr_GivenExceptionMatches(m, eJ, iM)
	a = m.M
	if iN == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	eK = Fn4947(m, ct)
	a = m.M
	if eK == 0 {
		goto al
	}
	v = eK
	goto am
bM:
	iR = m.Env.PyObject_GetAttr(m, v, eL)
	a = m.M
	g = iR
	goto bN
bO:
	eN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eN {
		goto ap
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eO
	if eO != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ap:
	iS = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[461])))
	iT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(iT)+72))
	if eQ == 0 {
		goto bR
	}
	iU = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, e, eP)
	a = m.M
	K = iU
bS:
	if K != 0 {
		goto bT
	}
	cI = g
	cJ = 0
	cK = 1937
	goto C
bR:
	iV = m.Env.PyObject_GetAttr(m, e, eP)
	a = m.M
	K = iV
	goto bS
bT:
	iW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iX = m.G27
	if iW == iX {
		goto bU
	}
	eV = b + 80 | 4
	L = 0
	eW = -2147483647
	ai = g
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	iY = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[462])))
	if N == 0 {
		e7 = L
		e8 = ai
		e9 = K
		goto bW
	}
	eX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eX {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = eX + 1
bX:
	eY = m.Env.PyObject_Vectorcall(m, ai, eV, eW, N)
	a = m.M
	if L == 0 {
		goto D
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eZ {
		goto D
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = e0
	if e0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
D:
	e1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e1 {
		goto aq
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e2
	if e2 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aq:
	e3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e3 {
		goto ar
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e4
	if e4 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ar:
	e5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < e5 {
		goto as
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = e6
	if e6 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
as:
	if eY != 0 {
		goto bY
	}
	cw = 0
	e7 = cw
	e8 = cw
	e9 = cw
bW:
	fa = 0
	bM = e7
	bN = fa
	bO = e8
	bP = e9
	bQ = fa
	bR = 1936
	bS = c
	bT = d
	goto J
bU:
	cu = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < eR {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = eR + 1
bZ:
	eS = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < eS {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = eS + 1
b0:
	eT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eT {
		goto at
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eU
	if eU != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
at:
	eV = b + 80
	L = cv
	eW = 2
	ai = cu
	goto bV
bY:
	A = eY
	B = 0
	C = c
	D = d
	goto c
b1:
	aK = 0
	h = Fn5141(m, aj, aK, aK)
	a = m.M
	if h != 0 {
		goto b2
	}
	bn = aj
	bo = aK
	bp = 0
	bq = 1943
	br = d
	bs = c
	goto m
bJ:
	fc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fc {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = fc + 1
b3:
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[427])))
	aj = m.Env.PyObject_VectorcallMethod(m, i2, b+80, int32(-2147483646), O)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fd {
		goto au
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fe
	if fe != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
au:
	ff = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ff {
		goto av
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fg
	if fg != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
av:
	if aj != 0 {
		goto b1
	}
	fh = 0
	goto bK
b2:
	fi = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fi {
		goto aw
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fj
	if fj != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aw:
	i3 = m.G26
	if h != i3 {
		goto b4
	}
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[432])))
	i6 = m.G26
	w = Fn4925(m, i5)
	a = m.M
	if w != 0 {
		goto b5
	}
	l = 1945
	n = i6
	o = c
	goto a
ax:
	bn = k
	bo = aK
	bp = h
	bq = f2
	br = d
	bs = c
	goto m
b6:
	gk = 1945
	aP = 0
	gl = m.G26
	if aL == aP {
		aR = aP
		aS = x
		aT = P
		aU = gl
		aV = gk
		aW = c
		aX = d
		goto K
	}
	bt = aL
	gE = aP
	gF = aP
	gG = aP
	gH = x
	gI = P
	gJ = gl
	gK = gk
	gL = d
	gM = c
	goto a3
b4:
	jm = m.G30
	if h != jm {
		goto b7
	}
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[432])))
	jp = m.G30
	y = Fn4925(m, jo)
	a = m.M
	if y != 0 {
		goto b8
	}
	l = 1949
	n = jp
	o = c
	goto a
b5:
	i7 = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[460])))
	i8 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(i8)+72))
	if fl == 0 {
		goto b9
	}
	i9 = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, w, fk)
	a = m.M
	i = i9
ca:
	jb = m.G26
	if i != 0 {
		goto cb
	}
	cI = w
	cJ = jb
	cK = 1945
	goto C
b9:
	ja = m.Env.PyObject_GetAttr(m, w, fk)
	a = m.M
	i = ja
	goto ca
cb:
	fm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fm {
		goto ay
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fn
	if fn != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ay:
	jc = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[463])))
	jd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(jd)+72))
	if fp == 0 {
		goto cc
	}
	je = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, e, fo)
	a = m.M
	x = je
cd:
	jg = m.G26
	if x != 0 {
		goto ce
	}
	a3 = i
	a4 = jg
	a5 = 1946
	a6 = c
	a7 = d
	goto L
cc:
	jf = m.Env.PyObject_GetAttr(m, e, fo)
	a = m.M
	x = jf
	goto cd
ce:
	jh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ji = m.G27
	if jh == ji {
		goto cf
	}
	aL = 0
	fu = -2147483647
	fv = b + 80 | 4
	P = i
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	jj = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[462])))
	if Q == 0 {
		goto b6
	}
	fw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fw {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = fw + 1
ch:
	fx = m.Env.PyObject_Vectorcall(m, P, fv, fu, Q)
	a = m.M
	Fn4894(m, aL)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fy {
		goto az
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fz
	if fz != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
az:
	fA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fA {
		goto aA
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fB
	if fB != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aA:
	fC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fC {
		goto aB
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fD
	if fD != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aB:
	jk = m.G26
	if fx != 0 {
		A = fx
		B = jk
		C = c
		D = d
		goto c
	}
	fE = m.G1
	Fn4944(m, fE+77878, 1945, fE+3579)
	a = m.M
	jl = m.G26
	A = 0
	B = jl
	C = c
	D = d
	goto c
cf:
	cy = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fq {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fq + 1
ci:
	fr = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fr {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fr + 1
cj:
	fs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fs {
		goto aC
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ft
	if ft != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aC:
	aL = cz
	fu = 2
	fv = b + 80
	P = cy
	goto cg
b7:
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[464])))
	k = Fn4925(m, jG)
	a = m.M
	if k != 0 {
		goto ck
	}
	l = 1953
	n = h
	o = c
	goto a
b8:
	jq = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[460])))
	jr = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(jr)+72))
	if fG == 0 {
		goto cl
	}
	js = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, y, fF)
	a = m.M
	j = js
cm:
	ju = m.G30
	if j != 0 {
		goto cn
	}
	cA = 0
	al = y
	am = cA
	an = cA
	ao = cA
	ap = ju
	aq = 1949
	ar = c
	as = d
	goto p
cl:
	jt = m.Env.PyObject_GetAttr(m, y, fF)
	a = m.M
	j = jt
	goto cm
cn:
	fH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fH {
		goto aD
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fI
	if fI != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aD:
	jv = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[465])))
	jw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(jw)+72))
	if fK == 0 {
		goto co
	}
	jx = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, e, fJ)
	a = m.M
	R = jx
cp:
	jz = m.G30
	if R != 0 {
		goto cq
	}
	cI = j
	cJ = jz
	cK = 1950
	goto C
co:
	jy = m.Env.PyObject_GetAttr(m, e, fJ)
	a = m.M
	R = jy
	goto cp
cq:
	jA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jB = m.G27
	if jA == jB {
		goto cr
	}
	fP = b + 80 | 4
	fQ = -2147483647
	ak = j
	bk = 0
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bk
	jC = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[462])))
	if S == 0 {
		fZ = R
		f0 = ak
		f1 = bk
		goto ct
	}
	fR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fR {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = fR + 1
cu:
	fS = m.Env.PyObject_Vectorcall(m, ak, fP, fQ, S)
	a = m.M
	Fn4894(m, bk)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fT {
		goto aE
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fU
	if fU != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aE:
	fV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fV {
		goto aF
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fW
	if fW != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aF:
	fX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fX {
		goto aG
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fY
	if fY != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aG:
	if fS != 0 {
		goto cv
	}
	cD = 0
	fZ = cD
	f0 = cD
	f1 = cD
ct:
	jD = m.G30
	bM = fZ
	bN = 0
	bO = f0
	bP = f1
	bQ = jD
	bR = 1949
	bS = c
	bT = d
	goto J
cr:
	cB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fL {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fL + 1
cw:
	fM = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < fM {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = fM + 1
cx:
	fN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fN {
		goto aH
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fO
	if fO != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aH:
	fP = b + 80
	fQ = 2
	ak = cB
	bk = cC
	goto cs
cv:
	jE = m.G30
	A = fS
	B = jE
	C = c
	D = d
	goto c
ck:
	jH = m.G1
	f2 = 1953
	bl = m.Env.PyObject_Repr(m, bf)
	a = m.M
	if bl == 0 {
		goto ax
	}
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[466])))
	jJ = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	jK = m.G26
	if jJ == jK {
		z = bl
		goto cy
	}
	f3 = Fn5267(m, bl, jI)
	a = m.M
	if f3 == 0 {
		goto ax
	}
	z = f3
cy:
	f4 = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[468])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jM
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	jN = *(*int32)(unsafe.Add(a, uint32(z)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	aM = Fn5155(m, b+80, 3, jN+45, f5<<25>>31+int32(uint32(f5)>>2)&7)
	a = m.M
	if aM == 0 {
		gv = k
		gw = z
		gx = aK
		gy = 0
		gz = h
		gA = f2
		gB = d
		gC = c
		goto a2
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < f6 {
		goto aI
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = f7
	if f7 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aI:
	jO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jP = m.G27
	if jO == jP {
		goto cz
	}
	aN = k
	gc = b + 76
	cG = 0
	gd = -2147483647
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM
	aO = Fn4931(m, aN, gc, gd)
	a = m.M
	Fn4894(m, cG)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ge {
		goto aJ
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gf
	if gf != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aJ:
	gg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gg {
		goto aK
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gh
	if gh != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aK:
	bm = 1953
	if aO == 0 {
		l = bm
		n = h
		o = c
		goto a
	}
	cH = 0
	Fn4979(m, aO, cH, cH, cH)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gi {
		l = bm
		n = h
		o = c
		goto a
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gj
	if gj != 0 {
		l = bm
		n = h
		o = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	l = bm
	n = h
	o = c
	goto a
cz:
	cE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	f8 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < f8 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = f8 + 1
cB:
	f9 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < f9 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = f9 + 1
cC:
	ga = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ga {
		goto aL
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gb
	if gb != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aL:
	aN = cE
	gc = b + 72
	cG = cF
	gd = 2
	goto cA
}
func Fn6881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ij = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[469])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[470])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 37044
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai + 27185
	gr = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aN
	}
	ct = ai + 6388
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ct
	if l2 < 2 {
		goto aP
	}
	cu = 3
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cu
	gs = m.G10
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, ai+122245, b)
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
	Fn6726(m, gg+37013, 401, gg+1482)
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
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bh + 37044
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bh + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bh + 27185
	ig = m.G10
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_Format(m, ih, bh+122245, b+176)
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
	gy = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[471])))
	bz = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[472])))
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
	gE = m.G27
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
	gF = Fn6723(m, al, cJ, cK)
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
	hP = m.G10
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
	hR = Fn6823(m, V, I)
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
	Fn6726(m, fu+37013, f, fu+1482)
	a = m.M
	Fn6824(m, aj, b+252, b+244, b+248)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hZ = m.G26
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
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[473])))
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
	Fn6726(m, fS+37013, C, fS+1482)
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
	gj = Fn6817(m, l3, l1+l2<<2, b+208, b+232, l2, bm, gi+37044)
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
	ct = ai + 6849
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
	gA = m.G13
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_GivenExceptionMatches(m, cC, gB)
	a = m.M
	if gC == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	cD = Fn6733(m, bz)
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
	gG = m.G29
	if cP == gG {
		goto bh
	}
	gH = m.G28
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
	gX = m.G29
	if dj == gX {
		goto bm
	}
	gY = m.G28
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
	ha = m.G29
	if dF == ha {
		goto bp
	}
	hb = m.G28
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
	d6 = Fn6851(m, d, aL)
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
	gR = Fn6834(m)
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
	gK = m.G17
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_Format(m, gL, gJ+122329, b+128)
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
	cY = 27185
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cX + cY
	gN = m.G17
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.Env.PyErr_Format(m, gO, cX+52540, b+144)
	a = m.M
	x = bD
	y = 0
	z = cW
	goto b
bB:
	cY = 122704
	goto bC
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c5
	dc = m.G1
	if H != 0 {
		goto bD
	}
	dd = 27185
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dc + dd
	gU = m.G17
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_Format(m, gV, dc+52540, b+160)
	a = m.M
	x = H
	y = aR
	z = aQ
	goto b
bw:
	c8 = 0
	gS = m.T0[bG].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	gT = Fn6832(m, gS)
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
	dd = 122704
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
	hL = Fn6834(m)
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
	fc = 27185
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fb + fc
	hM = m.G17
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_Format(m, hN, fb+52540, b+112)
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
	g1 = m.G17
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, g0+122329, b+80)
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
	ds = 27185
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dr + ds
	g4 = m.G17
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = m.Env.PyErr_Format(m, g5, dr+52540, b+96)
	a = m.M
	x = o
	y = bJ
	z = dq
	goto b
bL:
	ds = 122704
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
	g9 = Fn6832(m, g8)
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
	he = m.G17
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_Format(m, hf, hd+122329, b+32)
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
	dP = 27185
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dO + dP
	hh = m.G17
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.Env.PyErr_Format(m, hi, dO+52540, b+48)
	a = m.M
	aA = bR
	aB = 0
	aC = d
	aD = c
	aE = dN
	goto e
bR:
	dP = 122704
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
	hl = Fn6834(m)
	a = m.M
	if hl != 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dY
	d1 = m.G1
	if Y != 0 {
		goto bW
	}
	d2 = 27185
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d1 + d2
	hm = m.G17
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = m.Env.PyErr_Format(m, hn, d1+52540, b+64)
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
	hq = Fn6832(m, hp)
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
	d2 = 122704
	goto bX
bu:
	if d6 == 0 {
		goto av
	}
	d7 = 0
	d8 = Fn6851(m, e, aL)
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
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[474])))
	A = Fn6722(m, hs)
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
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[475])))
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
	hx = m.G27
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
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[476])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = hz
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = R
	aa = Fn6723(m, S, aV, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aa
	Fn6709(m, aw)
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
	Fn6759(m, aa, aW, aW, aW)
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
	B = Fn6882(m, X, aL)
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
	eo = Fn6874(m, ab, B)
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
	ac = Fn6882(m, c, d)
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
	ew = Fn6851(m, ac, p)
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
	ad = Fn6882(m, g, e)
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
	eB = Fn6851(m, ad, p)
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
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[474])))
	G = Fn6722(m, hD)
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
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[477])))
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
	hI = m.G27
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
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = hK
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = T
	ae = Fn6723(m, ay, eK, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ae
	Fn6709(m, b9)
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
	Fn6759(m, ae, a1, a1, a1)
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
	fc = 122704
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
	hX = m.G15
	cf = base.B2i32(I == hX)
	goto X
a0:
	h0 = m.G24
	if cg != h0 {
		goto ch
	}
	h1 = m.G24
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
	h4 = m.G25
	if cg == h4 {
		h5 = m.G25
		h6 = *(*int32)(unsafe.Add(a, uint32(h5)+44))
		h7 = m.T0[h6].(func(*base.Module, int32) int32)(m, q)
		a = m.M
		a9 = h7
		goto aI
	}
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[479])))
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
	id = m.G10
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	aH = Fn6723(m, ie, b+212, -2147483647)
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
	Fn6759(m, aH, ah, ah, ah)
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
func Fn10939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	gR = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gR
	jE = *(*int64)(unsafe.Add(a, uint32(cK)+uint32(_consts[481])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = bG + 55548
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bG + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bG + 27185
	gU = m.G10
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_Format(m, gV, bG+122245, b)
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
	Fn10771(m, gP+55518, 516, gP+2309)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b1 + 55548
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b1 + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b1 + 27185
	jB = m.G10
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = m.Env.PyErr_Format(m, jC, b1+122245, b+32)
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
	cV = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[482])))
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
	Fn10771(m, gG+55518, gF, gG+2309)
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
	gY = Fn10889(m, l3, cL, b+64, b9, b+56, l2, bF, gX+55548, b9)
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
	gT = Fn10889(m, l3, cL, b+64, b6, b+56, l2, bF, gS+55548, b6)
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
	c0 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[483])))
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
	Fn10771(m, gt+55518, bY, gt+2309)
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
	Fn10771(m, gu+55518, O, gu+2309)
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
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[484])))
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
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[485])))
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
	i8 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[486])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[487])))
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
	fe = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[488])))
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
	eP = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[489])))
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
	iE = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[488])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[487])))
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
	hg = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[490])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[487])))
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
	hi = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[491])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[487])))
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
	hk = m.G22
	if l == hk {
		goto ae
	}
	hl = m.G21
	if l == hl {
		goto ae
	}
	hm = m.G5
	if l != hm {
		goto bi
	}
ae:
	hn = m.G22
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
	ho = m.G22
	if e == ho {
		goto ah
	}
	hp = m.G21
	if e == hp {
		goto ah
	}
	hq = m.G5
	if e != hq {
		goto bl
	}
ah:
	hr = m.G22
	dy = base.B2i32(e == hr)
bm:
	if dy == 0 {
		goto E
	}
	hs = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[489])))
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
	dB = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[491])))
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
	hA = m.G22
	if j == hA {
		goto ak
	}
	hB = m.G21
	if j == hB {
		goto ak
	}
	hC = m.G5
	if j != hC {
		goto bt
	}
ak:
	hD = m.G22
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
	hE = m.G25
	if aM != hE {
		goto bw
	}
	dL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hF = m.G25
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
	ed = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[489])))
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
	ie = m.G22
	if u == ie {
		goto an
	}
	ig = m.G21
	if u == ig {
		goto an
	}
	ih = m.G5
	if u != ih {
		goto bC
	}
an:
	ii = m.G22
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
	h7 = m.G22
	if t == h7 {
		goto ap
	}
	h8 = m.G21
	if t == h8 {
		goto ap
	}
	h9 = m.G5
	if t != h9 {
		goto bG
	}
ap:
	ia = m.G22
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
	hI = m.G24
	if aM != hI {
		goto bI
	}
	bJ = 1
	if c == f {
		h = bJ
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hJ = m.G24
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
	hG = m.G24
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
	hT = m.G26
	if aM != hT {
		goto bQ
	}
	if c != f {
		goto bR
	}
	h = 1
	goto a
bJ:
	hM = m.G25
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
	hO = m.G22
	if s == hO {
		goto aq
	}
	hP = m.G21
	if s == hP {
		goto aq
	}
	hQ = m.G5
	if s != hQ {
		goto bW
	}
aq:
	hR = m.G22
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
	hX = m.G30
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
	hV = m.G26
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
	h2 = m.G31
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
	hY = m.G30
	if d3 == hY {
		hZ = Fn10940(m, c, f)
		a = m.M
		h = hZ
		goto a
	}
	h0 = m.G31
	if d3 != h0 {
		goto f
	}
	h1 = Fn10941(m, c, f)
	a = m.M
	h = h1
	goto a
b1:
	d4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h3 = m.G31
	if d4 == h3 {
		h4 = Fn10942(m, c, f)
		a = m.M
		h = h4
		goto a
	}
	h5 = m.G30
	if d4 != h5 {
		goto f
	}
	h6 = Fn10943(m, c, f)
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
	ef = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[490])))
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
	el = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[489])))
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
	en = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[491])))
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
	et = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[490])))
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
	iH = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[492])))
	cp = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[493])))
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
	eG = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[494])))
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
	iJ = m.G13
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
	eF = Fn10774(m, cp)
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
	eS = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[488])))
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
	iZ = m.G27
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
	I = Fn10758(m, aR, e1, e2, e3)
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
	fa = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[489])))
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
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[493])))
	J = Fn10757(m, jc)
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
	fx = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[494])))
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
	fB = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[489])))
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
	fF = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[486])))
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
	jq = m.G27
	if jp == jq {
		goto cF
	}
	aV = 0
	fN = b + 64 | 4
	fO = -2147483646
	V = p
cG:
	jr = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jr
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	js = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[495])))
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
	Fn10740(m, aV)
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
	Fn10771(m, fW+55518, 531, fW+2309)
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
	fX = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[489])))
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
	fZ = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[486])))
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
