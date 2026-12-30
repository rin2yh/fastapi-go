//go:build !arm64 && !amd64

package p36

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p35"
	"unsafe"
)

func Fn1503(m *base.Module, l0 int32) int32 {
	a := m.M
	var ei, d, ej, bq, ek, el, em, br, bs, ax, aU, bt, bu, bv, bw, bx int32
	var by, aV, en, eo, ep, eq, aW, bz, aX, bA, er, bB, aY, es, bC, et int32
	var bD, bE, bF, bG, bH, bI, bJ, aZ, v, ae, bK, bL, a0, eu, ev, R int32
	var ay, J, ew, ex, bM, bN, ey, bO, bP, a1, af, ez, eA, a2, az, a3 int32
	var a4, aA, aB, a5, aC, a6, a7, eB, eC, bQ, bR, aD, eD, aE, bS, bT int32
	var eE, bU, bV, eF, bW, aF, a8, a9, bX, bY, ba, eG, eH, eI, bZ, eJ int32
	var eK, b0, ag, b1, b2, b3, b4, eL, eM, b5, eN, eO, eP, eQ, bb, eR int32
	var eS, eT, eU, bc, eV, eW, b6, eX, eY, y, bd, eZ, e0, ah, e1, e2 int32
	var e3, e4, be, ai, e5, n, aG, b7, b8, b9, A, ca, S, cb, e6, e7 int32
	var e8, cc, cd, T, ce, e9, fa, fb, cf, cg, U, ch, fc, fd, fe, ci int32
	var cj, V, ck, ff, fg, fh, cl, cm, cn, co, cp, fi, bf, fj, K, cq int32
	var fk, cr, W, cs, fl, fm, fn, ct, cu, cv, cw, fo, fp, w, fq, fr int32
	var fs, ft, cx, cy, cz, cA, cB, bg, fu, cC, fv, x, cD, cE, aH, cF int32
	var X, cG, fw, fx, fy, cH, cI, Y, cJ, fz, fA, fB, cK, cL, cM, cN int32
	var bh, fC, fD, cO, fE, L, cP, fF, cQ, Z, cR, fG, fH, fI, cS, cT int32
	var cU, cV, fJ, fK, aa, bi, cW, j, cX, cY, cZ, e, c0, c1, c2, f int32
	var c3, t, fL, fM, fN, fO, i, bj, c4, fP, fQ, g, fR, fS, c5, c6 int32
	var h, c7, fT, fU, fV, c8, fW, fX, fY, c9, fZ, f0, f1, da, f2, f3 int32
	var f4, db, f5, f6, f7, dc, f8, f9, ga, dd, gb, gc, gd, ge, gf, gg int32
	var de, gh, gi, df, dg, dh, gj, gk, N, gl, di, gm, gn, gp, dj, dk int32
	var dl, dm, dn, do, dp, dq, dr, ds, k, dt, aj, gq, gr, gs, gt, du int32
	var gu, gv, gw, gx, dv, gy, gz, gA, gB, bk, gC, gD, gE, gF, u, dw int32
	var dx, gG, gH, gI, dy, dz, gJ, gK, gL, dA, dB, gM, gN, gO, dC, dD int32
	var gP, gQ, gR, dE, dF, gS, gT, gU, bl, dG, gV, gW, gX, aI, gY, gZ int32
	var g0, g1, z, g2, dH, dI, dJ, dK, dL, dM, dN, dO, g3, g4, g5, dP int32
	var dQ, ab, dR, dS, g6, g7, g8, dT, dU, O, dV, ac, ad, B, C, D int32
	var E, dW, ak, al, am, dX, aJ, aK, aL, aM, aN, o, p, q, l, r int32
	var s, dY, dZ, aO, aP, aQ, aR, aS, d0, d1, an, ao, ap, aq, F, G int32
	var H, I, d2, d3, ar, as, at, au, av, aw, d4, d5, P, Q, d6, d7 int32
	var d8, g9, ha, hb, bm, bn, d9, ea, eb, ec, b, c, hc, ed, hd, he int32
	var bo, ee, aT, hf, ef, eg, hg, hh, hi, hj, hk, hl, eh, bp int32
	var hm int64
	_, _, _ = er, gl, g2
	ei = m.G0
	d = ei - 256
	m.G0 = d
	ej = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[0])))
	if bq == 0 {
		goto Y
	}
	if bq != l0 {
		goto Z
	}
	bp = 0
q:
	m.G0 = d + 256
	return bp
Y:
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < br {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = br + 1
aa:
	bs = m.G1
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[0]))) = l0
	ax = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[1]))) = ax
	aU = 0
	if ax != 0 {
		goto ab
	}
	b = aU
	c = 1
a:
	hc = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[0])))
	if ed == 0 {
		goto ac
	}
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[1])))
	if b^1|base.B2i32(he == 0) != 0 {
		aT = ed
		goto ad
	}
	bo = m.G1
	Fn1515(m, bo+59324, c, bo+2560)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[0])))
	if ee == 0 {
		goto c
	}
	aT = ee
ad:
	hf = m.G1
	*(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[0]))) = 0
	ef = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ef {
		goto c
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eg
	if eg != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
c:
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[0])))
	if hl != 0 {
		goto ae
	}
	eh = -1
af:
	bp = eh
	goto q
Z:
	ek = m.G1
	el = m.G6
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	m.Env.PyErr_SetString(m, em, ek+103826)
	a = m.M
	bp = -1
	goto q
ab:
	bt = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bt {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bt + 1
ag:
	bu = m.G1
	bv = m.Env.PyImport_AddModuleRef(m, bu+14628)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[2]))) = bv
	if bv == 0 {
		b = aU
		c = 1
		goto a
	}
	bw = m.G1
	bx = m.Env.PyImport_AddModuleRef(m, bw+50455)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[3]))) = bx
	if bx == 0 {
		b = aU
		c = 1
		goto a
	}
	by = 0
	aV = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[0])))
	eo = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[2])))
	ep = m.Env.PyObject_SetAttrString(m, en, aV+79008, eo)
	a = m.M
	if !(by <= ep) {
		b = by
		c = 1
		goto a
	}
	eq = m.G7
	aW = *(*int32)(unsafe.Add(a, uint32(eq)))
	if aW&-65536 == 51314688 {
		goto ah
	}
	bz = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(aW) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(aW)>>(uint(bz)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aX + 59329
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aX + 43003
	bA = d + 48
	er = m.Env.PyOS_snprintf(m, bA, int32(200), aX+57353, d+bz)
	a = m.M
	bB = 1
	aY = 0
	es = m.Env.PyErr_WarnEx(m, aY, bA, bB)
	a = m.M
	if es < aY {
		b = aY
		c = bB
		goto a
	}
ah:
	bC = 0
	et = m.G1
	bD = m.Env.PyTuple_New(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[4]))) = bD
	if bD == 0 {
		b = bC
		c = 1
		goto a
	}
	bE = 0
	bF = m.G1
	bG = m.Env.PyBytes_FromStringAndSize(m, bF+104795, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[5]))) = bG
	if bG == 0 {
		b = bE
		c = 1
		goto a
	}
	bH = 0
	bI = m.G1
	bJ = m.Env.PyUnicode_FromStringAndSize(m, bI+104795, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[6]))) = bJ
	if bJ == 0 {
		b = bH
		c = 1
		goto a
	}
	aZ = 0
	v = m.Env.PyBytes_FromStringAndSize(m, aZ, int32(3299))
	a = m.M
	if v == aZ {
		b = aZ
		c = 1
		goto a
	}
	ae = v + 16
	bK = 0
	bL = bK
	a0 = bK
ai:
	eu = m.G1
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu+173456+a0))))
	R = bL
	ay = ev | 65280
	J = a0 + 1
aj:
	if ay&1 == 0 {
		goto ak
	}
	ew = m.G1
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(ew+173456+J))))
	*(*uint8)(unsafe.Add(a, uint32(ae+R))) = uint8(ex)
	bM = 1
	aA = R + bM
	aB = J + bM
al:
	if 3299 <= uint32(aA) {
		goto am
	}
	if ay&512 == 0 {
		bL = aA
		a0 = aB
		goto ai
	}
	R = aA
	ay = int32(uint32(ay) >> 1)
	J = aB
	goto aj
am:
	if aB != 1979 {
		goto an
	}
	a5 = 0
	aC = a5
	a6 = a5
	a7 = a5
ao:
	eB = m.G1
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(eB+173184+aC))))
	bQ = eC & 2047
	bR = 0
	aD = m.Env.PyUnicode_DecodeUTF8(m, ae+a6, bQ, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aD
	if aD == bR {
		aE = aD
		goto r
	}
	if uint32(a7) < 13 {
		aE = aD
		goto r
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aE = eD
r:
	if aE != 0 {
		goto ap
	}
	bS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bS {
		goto o
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bT
	if bT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	b = 0
	c = 1
	goto a
ak:
	bN = J + 2
	ey = m.G1
	bO = ey + 173456 + J
	bP = int32(*(*int8)(unsafe.Add(a, uint32(bO))))
	a1 = bP & 255
	af = int32(*(*uint8)(unsafe.Add(a, uint32(bO+1))))
	if bP <= -1 {
		goto aq
	}
	a2 = bN
	az = af
	a3 = a1
s:
	a4 = az + 3
	if a4 == 0 {
		goto ar
	}
	base.MemoryCopy(m, ae+R, ae+(R-(a3+az))+-3, a4)
ar:
	aA = a4 + R
	aB = a2
	goto al
aq:
	if !(base.I32_extend8_s(af) < 0) {
		a2 = bN
		az = af & 31
		a3 = af<<2&384 + a1
		goto s
	}
	ez = m.G1
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(ez+173456+J+2))))
	a2 = J + 3
	az = eA
	a3 = af<<7&16256 + a1
	goto s
t:
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	b = eb
	c = ec
	goto a
an:
	g9 = m.G1
	ha = m.G6
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	m.Env.PyErr_SetString(m, hb, g9+56996)
	a = m.M
	bm = 1
	bn = 0
	d9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d9 {
		b = bn
		c = bm
		goto a
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ea
	if ea != 0 {
		b = bn
		c = bm
		goto a
	}
	eb = bn
	ec = bm
	goto t
as:
	eF = m.G1
	bW = m.Env.PyBytes_FromStringAndSize(m, ae+bU, int32(272))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[7]))) = bW
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if bW != 0 {
		goto at
	}
	a8 = 1
	a9 = 0
	if 1073741823 < aF {
		b = a9
		c = a8
		goto a
	}
	bX = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bX
	if bX == 0 {
		eb = a9
		ec = a8
		goto t
	}
	b = a9
	c = a8
	goto a
ap:
	eE = m.G1
	*(*int32)(unsafe.Add(a, uint32(eE+797284+aC+88))) = aE
	bU = a6 + bQ
	bV = a7 + 1
	if bV != 68 {
		aC = aC + 4
		a6 = bU
		a7 = bV
		goto ao
	}
	goto as
at:
	if 1073741823 < aF {
		goto u
	}
	bY = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bY
	if bY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	ba = 88
au:
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG+797284+ba)))
	eI = m.Env.PyObject_Hash(m, eH)
	a = m.M
	if eI == -1 {
		goto o
	}
	bZ = ba + 4
	if bZ != 364 {
		ba = bZ
		goto au
	}
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ != 0 {
		goto d
	}
	eK = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = eK
	b0 = 1
	ag = m.Env.PyTuple_Pack(m, b0, d)
	a = m.M
	if ag == 0 {
		goto av
	}
	b1 = m.G1
	b2 = Fn1504(m, 0, b1+661088, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[8]))) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b3 {
		b5 = b2
		goto aw
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = b4
	if b4 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ax:
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[8])))
	b5 = eM
aw:
	if b5 != 0 {
		goto v
	}
av:
	eN = m.Env.PyErr_Occurred(m)
	a = m.M
	if eN == 0 {
		goto v
	}
	b = b0
	c = 1
	goto a
d:
	d8 = 1
	b = d8
	c = d8
	goto a
v:
	eO = m.Env.PyErr_Occurred(m)
	a = m.M
	if eO != 0 {
		goto d
	}
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[9])))
	if eQ == 0 {
		goto ay
	}
	bb = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[0])))
	eS = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[10])))
	eT = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[11])))
	eU = m.Env.PyObject_SetAttr(m, eR, eS, eT)
	a = m.M
	if eU < 0 {
		goto d
	}
ay:
	bc = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bc == 0 {
		goto d
	}
	eV = m.G1
	eW = m.Env.PyDict_GetItemString(m, bc, eV+59329)
	a = m.M
	if eW != 0 {
		goto az
	}
	b6 = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[0])))
	eY = m.Env.PyDict_SetItemString(m, bc, b6+59329, eX)
	a = m.M
	if eY < 0 {
		goto d
	}
az:
	y = m.G1
	bd = m.G10
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[12]))) = bd
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[13]))) = bd
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[14]))) = bd
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[15]))) = y + 797632
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[16]))) = y + 797572
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[17]))) = y + 797560
	eZ = Fn1505(m)
	a = m.M
	if eZ < 0 {
		goto d
	}
	e0 = Fn1506(m)
	a = m.M
	if e0 < 0 {
		goto d
	}
	ah = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = e4
	be = 0
	ai = 1
	e5 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[22])))
	n = Fn1507(m, e5, d+48, 4, be, be)
	a = m.M
	if n == 0 {
		b = ai
		c = 3
		goto a
	}
	aG = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[21])))
	b8 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[20])))
	b9 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[19])))
	A = 3
	ca = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[18])))
	S = Fn1508(m, n, ca)
	a = m.M
	if S == 0 {
		ak = A
		al = be
		am = n
		goto i
	}
	cb = 0
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[1])))
	e8 = m.Env.PyDict_SetItem(m, e7, ca, S)
	a = m.M
	if e8 < cb {
		B = S
		C = A
		D = cb
		E = n
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cc {
		goto w
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cd
	if cd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
w:
	T = Fn1508(m, n, b9)
	a = m.M
	if T == 0 {
		ac = A
		ad = n
		goto g
	}
	ce = 0
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[1])))
	fb = m.Env.PyDict_SetItem(m, fa, b9, T)
	a = m.M
	if fb < ce {
		B = T
		C = A
		D = ce
		E = n
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cf {
		goto x
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cg
	if cg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
x:
	U = Fn1508(m, n, b8)
	a = m.M
	if U == 0 {
		ac = A
		ad = n
		goto g
	}
	ch = 0
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[1])))
	fe = m.Env.PyDict_SetItem(m, fd, b8, U)
	a = m.M
	if fe < ch {
		B = U
		C = A
		D = ch
		E = n
		goto e
	}
	ci = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ci {
		goto y
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cj
	if cj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
y:
	V = Fn1508(m, n, b7)
	a = m.M
	if V == 0 {
		ac = A
		ad = n
		goto g
	}
	ck = 0
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[1])))
	fh = m.Env.PyDict_SetItem(m, fg, b7, V)
	a = m.M
	if fh < ck {
		B = V
		C = A
		D = ck
		E = n
		goto e
	}
	cl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cl {
		goto z
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cm
	if cm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
z:
	cn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cn {
		goto A
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = co
	if co != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	cp = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = fi
	bf = 0
	fj = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[24])))
	K = Fn1507(m, fj, d+48, 1, bf, bf)
	a = m.M
	if K != 0 {
		goto aA
	}
	b = 1
	c = 4
	goto a
j:
	if Q == 0 {
		b = ai
		c = P
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d6 {
		b = ai
		c = P
		goto a
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d7
	if d7 != 0 {
		b = ai
		c = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	b = ai
	c = P
	goto a
p:
	d4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d4 {
		P = au
		Q = av
		goto j
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d5
	if d5 != 0 {
		P = au
		Q = av
		goto j
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	P = au
	Q = av
	goto j
k:
	if at == 0 {
		P = ar
		Q = as
		goto j
	}
	au = ar
	av = as
	aw = at
	goto p
h:
	d2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d2 {
		ar = F
		as = G
		at = I
		goto k
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d3
	if d3 != 0 {
		ar = F
		as = G
		at = I
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	ar = F
	as = G
	at = I
	goto k
l:
	if ap == 0 {
		ar = an
		as = ao
		at = aq
		goto k
	}
	F = an
	G = ao
	H = ap
	I = aq
	goto h
B:
	d0 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d0 {
		an = aP
		ao = aQ
		ap = aR
		aq = aS
		goto l
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = d1
	if d1 != 0 {
		an = aP
		ao = aQ
		ap = aR
		aq = aS
		goto l
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	an = aP
	ao = aQ
	ap = aR
	aq = aS
	goto l
b:
	dY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dY {
		goto C
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dZ
	if dZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	if o == 0 {
		an = p
		ao = q
		ap = r
		aq = s
		goto l
	}
	aO = o
	aP = p
	aQ = q
	aR = r
	aS = s
	goto B
m:
	o = 0
	p = aJ
	q = aK
	l = aL
	r = aM
	s = aN
	goto b
i:
	dX = 0
	aJ = ak
	aK = al
	aL = am
	aM = dX
	aN = dX
	goto m
e:
	dW = 0
	o = B
	p = C
	q = D
	l = E
	r = dW
	s = dW
	goto b
g:
	ak = ac
	al = 0
	am = ad
	goto i
aA:
	cq = 4
	fk = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[23])))
	W = Fn1508(m, K, cr)
	a = m.M
	if W == 0 {
		ak = cq
		al = bf
		am = K
		goto i
	}
	cs = 0
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[1])))
	fn = m.Env.PyDict_SetItem(m, fm, cr, W)
	a = m.M
	if fn < cs {
		B = W
		C = cq
		D = cs
		E = K
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ct {
		goto D
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cu
	if cu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
D:
	cv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cv {
		goto E
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cw
	if cw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
E:
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[18])))
	w = Fn1509(m, fp)
	a = m.M
	if w == 0 {
		b = 1
		c = 6
		goto a
	}
	fq = m.G12
	if w == fq {
		goto F
	}
	fr = m.G11
	if w == fr {
		goto F
	}
	fs = m.G5
	if w != fs {
		goto aB
	}
F:
	ft = m.G12
	cz = base.B2i32(w == ft)
aC:
	cA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cA {
		goto G
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cB
	if cB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
G:
	if cz == 0 {
		goto n
	}
	bg = m.G1
	hm = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = hm
	fu = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[26])))
	cC = 2
	fv = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[27])))
	x = Fn1507(m, fu, d+48, cC, fv, cC)
	a = m.M
	if x != 0 {
		goto aD
	}
	b = 1
	c = 7
	goto a
aB:
	cx = 0
	cy = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if cx <= cy {
		cz = cy
		goto aC
	}
	ak = 6
	al = cx
	am = w
	goto i
n:
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[20])))
	aa = Fn1509(m, fK)
	a = m.M
	if aa != 0 {
		goto aE
	}
	b = 1
	c = 13
	goto a
aD:
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[28])))
	aH = 7
	cF = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[25])))
	X = Fn1508(m, x, cF)
	a = m.M
	if X == 0 {
		ac = aH
		ad = x
		goto g
	}
	cG = 0
	fw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[1])))
	fy = m.Env.PyDict_SetItem(m, fx, cF, X)
	a = m.M
	if fy < cG {
		B = X
		C = aH
		D = cG
		E = x
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cH {
		goto H
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cI
	if cI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
H:
	Y = Fn1508(m, x, cE)
	a = m.M
	if Y == 0 {
		ac = aH
		ad = x
		goto g
	}
	cJ = 0
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[1])))
	fB = m.Env.PyDict_SetItem(m, fA, cE, Y)
	a = m.M
	if fB < cJ {
		B = Y
		C = aH
		D = cJ
		E = x
		goto e
	}
	cK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cK {
		goto I
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cL
	if cL != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
I:
	cM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cM {
		goto J
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cN
	if cN != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
J:
	bh = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[30])))
	cO = 1
	fE = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[31])))
	L = Fn1507(m, fD, d+48, cO, fE, cO)
	a = m.M
	if L == 0 {
		b = 1
		c = 8
		goto a
	}
	cP = 8
	fF = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[29])))
	Z = Fn1508(m, L, cQ)
	a = m.M
	if Z == 0 {
		ac = cP
		ad = L
		goto g
	}
	cR = 0
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[1])))
	fI = m.Env.PyDict_SetItem(m, fH, cQ, Z)
	a = m.M
	if fI < cR {
		B = Z
		C = cP
		D = cR
		E = L
		goto e
	}
	cS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cS {
		goto K
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cT
	if cT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
K:
	cU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cU {
		goto n
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cV
	if cV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto n
aE:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aa
	bi = 0
	cW = 13
	j = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if j == bi {
		ak = cW
		al = bi
		am = aa
		goto i
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cX {
		goto L
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cY
	if cY != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
L:
	cZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cZ {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cZ + 1
aF:
	e = Fn1510(m, j)
	a = m.M
	if e == 0 {
		c0 = 0
		o = j
		p = cW
		q = bi
		l = j
		r = c0
		s = c0
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c1 {
		goto M
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c2
	if c2 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		c3 = 0
		aO = j
		aP = 13
		aQ = c3
		aR = e
		aS = c3
		goto B
	}
	t = 13
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[32])))
	fN = m.G11
	fO = m.Env.PyDict_SetItem(m, f, fM, fN)
	a = m.M
	if fO < 0 {
		goto N
	}
	i = Fn1511(m, e, f)
	a = m.M
	if i == 0 {
		goto N
	}
	bj = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[33])))
	fP = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[34])))
	fQ = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[35])))
	g = Fn1512(m, i, e, c4, c4, f, fP, fQ)
	a = m.M
	if g != 0 {
		goto aG
	}
	o = j
	p = t
	q = 0
	l = f
	r = e
	s = i
	goto b
N:
	dV = 0
	o = j
	p = t
	q = dV
	l = f
	r = e
	s = dV
	goto b
aG:
	if e == j {
		goto aH
	}
	fR = m.G1
	fS = m.Env.PyDict_SetItemString(m, g, fR+79956, j)
	a = m.M
	if fS < 0 {
		o = j
		p = t
		q = g
		l = f
		r = e
		s = i
		goto b
	}
aH:
	c5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c5 {
		goto O
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c6
	if c6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		aJ = t
		aK = g
		aL = f
		aM = e
		aN = i
		goto m
	}
	c7 = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[36])))
	fU = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[37])))
	fV = m.Env.PyDict_SetItem(m, h, fT, fU)
	a = m.M
	if fV < 0 {
		o = h
		p = t
		q = g
		l = f
		r = e
		s = i
		goto b
	}
	c8 = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[38])))
	fX = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[37])))
	fY = m.Env.PyDict_SetItem(m, h, fW, fX)
	a = m.M
	if fY < 0 {
		o = h
		p = t
		q = g
		l = f
		r = e
		s = i
		goto b
	}
	c9 = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[39])))
	f0 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[40])))
	f1 = m.Env.PyDict_SetItem(m, h, fZ, f0)
	a = m.M
	if f1 < 0 {
		o = h
		p = t
		q = g
		l = f
		r = e
		s = i
		goto b
	}
	da = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[41])))
	f3 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[25])))
	f4 = m.Env.PyDict_SetItem(m, h, f2, f3)
	a = m.M
	if f4 < 0 {
		o = h
		p = t
		q = g
		l = f
		r = e
		s = i
		goto b
	}
	db = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[42])))
	f6 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[43])))
	f7 = m.Env.PyDict_SetItem(m, h, f5, f6)
	a = m.M
	if f7 < 0 {
		o = h
		p = t
		q = g
		l = f
		r = e
		s = i
		goto b
	}
	dc = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[44])))
	f9 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[45])))
	ga = m.Env.PyDict_SetItem(m, h, f8, f9)
	a = m.M
	if ga < 0 {
		o = h
		p = t
		q = g
		l = f
		r = e
		s = i
		goto b
	}
	dd = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[46])))
	gc = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[45])))
	gd = m.Env.PyDict_SetItem(m, h, gb, gc)
	a = m.M
	if gd < 0 {
		o = h
		p = t
		q = g
		l = f
		r = e
		s = i
		goto b
	}
	ge = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gf = m.G10
	gg = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[47])))
	if ge != gf {
		goto aI
	}
	gh = m.Env.PyDict_SetItem(m, g, de, h)
	a = m.M
	df = gh
aJ:
	if df < 0 {
		o = h
		p = t
		q = g
		l = f
		r = e
		s = i
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dg {
		goto P
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dh
	if dh != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[33])))
	N = Fn1513(m, i, gk, e, g, f)
	a = m.M
	if N == 0 {
		aJ = t
		aK = g
		aL = f
		aM = e
		aN = i
		goto m
	}
	gl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	di = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[1])))
	gn = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[33])))
	gp = m.Env.PyDict_SetItem(m, gm, gn, N)
	a = m.M
	if gp < 0 {
		o = N
		p = t
		q = g
		l = f
		r = e
		s = i
		goto b
	}
	dj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dj {
		goto Q
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dk
	if dk != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Q:
	dl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dl {
		goto R
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dm
	if dm != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	dn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dn {
		goto S
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = do
	if do != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	dp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dp {
		goto T
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dq
	if dq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	dr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dr {
		goto U
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ds
	if ds != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k != 0 {
		goto aK
	}
	b = 1
	c = 47
	goto a
aI:
	gi = m.Env.PyObject_SetItem(m, g, de, h)
	a = m.M
	df = gi
	goto aJ
aK:
	dt = 0
	aj = 47
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[36])))
	gs = m.G5
	gt = m.Env.PyDict_SetItem(m, k, gr, gs)
	a = m.M
	if !(dt <= gt) {
		F = aj
		G = dt
		H = k
		I = 0
		goto h
	}
	du = 0
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[38])))
	gw = m.G5
	gx = m.Env.PyDict_SetItem(m, k, gv, gw)
	a = m.M
	if !(du <= gx) {
		F = aj
		G = du
		H = k
		I = 0
		goto h
	}
	dv = 0
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[41])))
	gA = m.G5
	gB = m.Env.PyDict_SetItem(m, k, gz, gA)
	a = m.M
	if !(dv <= gB) {
		F = aj
		G = dv
		H = k
		I = 0
		goto h
	}
	bk = 0
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[42])))
	gE = m.G5
	gF = m.Env.PyDict_SetItem(m, k, gD, gE)
	a = m.M
	if !(bk <= gF) {
		F = aj
		G = bk
		H = k
		I = 0
		goto h
	}
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		F = aj
		G = bk
		H = k
		I = 0
		goto h
	}
	dw = 0
	dx = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[48])))
	gH = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[19])))
	gI = m.Env.PyDict_SetItem(m, u, gG, gH)
	a = m.M
	if gI < dw {
		O = dw
		goto f
	}
	dy = 0
	dz = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[36])))
	gK = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[49])))
	gL = m.Env.PyDict_SetItem(m, u, gJ, gK)
	a = m.M
	if gL < dy {
		O = dy
		goto f
	}
	dA = 0
	dB = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[38])))
	gN = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[49])))
	gO = m.Env.PyDict_SetItem(m, u, gM, gN)
	a = m.M
	if gO < dA {
		O = dA
		goto f
	}
	dC = 0
	dD = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[41])))
	gQ = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[50])))
	gR = m.Env.PyDict_SetItem(m, u, gP, gQ)
	a = m.M
	if gR < dC {
		O = dC
		goto f
	}
	dE = 0
	dF = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[42])))
	gT = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[51])))
	gU = m.Env.PyDict_SetItem(m, u, gS, gT)
	a = m.M
	if gU < dE {
		O = dE
		goto f
	}
	bl = 0
	dG = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[52])))
	gW = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[53])))
	gX = m.Env.PyDict_SetItem(m, u, gV, gW)
	a = m.M
	if gX < bl {
		O = bl
		goto f
	}
	aI = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[54])))
	gZ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[34])))
	g0 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[1])))
	g1 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[55])))
	z = Fn1514(m, gY, gZ, g0, g1)
	a = m.M
	if z == 0 {
		O = bl
		goto f
	}
	g2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+68)) = k
	dH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dH {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dH + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(z)+76)) = u
	dI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dI {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dI + 1
aM:
	dJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dJ {
		goto V
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dK
	if dK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	dL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dL {
		goto W
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dM
	if dM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
W:
	dN = 0
	dO = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[1])))
	g4 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[54])))
	g5 = m.Env.PyDict_SetItem(m, g3, g4, z)
	a = m.M
	if dN <= g5 {
		goto aN
	}
	au = 47
	av = dN
	aw = z
	goto p
f:
	aJ = 47
	aK = O
	aL = u
	aM = k
	aN = 0
	goto m
aN:
	dP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dP {
		goto X
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dQ
	if dQ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
X:
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		goto d
	}
	dR = 0
	dS = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[1])))
	g7 = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[56])))
	g8 = m.Env.PyDict_SetItem(m, g6, g7, ab)
	a = m.M
	if !(dR <= g8) {
		au = 1
		av = dR
		aw = ab
		goto p
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dT {
		goto c
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dU
	if dU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto c
ac:
	hg = m.Env.PyErr_Occurred(m)
	a = m.M
	if hg != 0 {
		goto c
	}
	hh = m.G1
	hi = m.G3
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	m.Env.PyErr_SetString(m, hj, hh+59324)
	a = m.M
	goto c
ae:
	eh = 0
	goto af
}
func Fn1926(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var eg, mi, b, eh, mj, c6, mk, bq, ei, ej, ml, mm, mn, ek, c7, ab int32
	var mo, mp, cf, c8, el, em, en, eo, br, ep, eq, a6, er, d, es, et int32
	var eu, ev, ew, c9, ac, ex, t, an, cg, mq, mr, z, ey, bs, ms, mt int32
	var u, ez, da, eA, eB, eC, eD, mu, eE, mv, mw, mx, eF, my, mz, eG int32
	var mA, eH, eI, eJ, eK, ao, eL, eM, mB, mC, db, dc, eN, eO, mD, ch int32
	var ci, dd, de, bt, eP, eQ, ad, eR, eS, ap, aq, a7, mE, mF, mG, eT int32
	var v, w, c, x, f, mH, g, eU, eV, eW, e, eX, eY, eZ, mI, df int32
	var mJ, bu, e0, e1, mK, mL, mM, e2, dg, e3, e4, cj, dh, e5, e6, bv int32
	var e7, e8, e9, fa, mN, fb, mO, fc, mP, di, mQ, h, fd, fe, ff, mR int32
	var dj, mS, bw, fg, fh, mT, mU, mV, fi, dk, bx, fj, fk, fl, fm, fn int32
	var fo, mW, dl, mX, by, fp, fq, mY, mZ, m0, fr, Q, m1, fs, m2, ft int32
	var m3, m4, A, bz, fu, fv, fw, m5, m6, bA, bB, fx, fy, dm, dn, fz int32
	var fA, ar, ae, ck, cl, fB, as, fC, fD, fE, fF, fG, fH, m7, fI, m8 int32
	var fJ, m9, na, at, nb, nc, cm, do, fK, fL, fM, fN, fO, a8, fP, fQ int32
	var nd, au, fR, ne, cn, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, bC int32
	var nf, f2, ng, f3, nh, ni, av, f4, nj, f5, f6, f7, f8, f9, nk, dp int32
	var nl, bD, ga, gb, nm, nn, no, gc, dq, bE, gd, ge, gf, gg, np, gh int32
	var nq, dr, nr, bF, gi, gj, ns, nt, nu, gk, R, nv, gl, nw, gm, nx int32
	var ny, B, bG, gn, gp, gq, nz, nA, a9, bH, gr, gs, ds, dt, gt, gu int32
	var af, aw, co, cp, gv, ax, gw, gx, gy, gz, du, nB, gA, nC, gB, nD int32
	var nE, cq, nF, nG, dv, dw, gC, gD, gE, gF, ba, ay, gG, gH, nH, az int32
	var gI, nI, gJ, gK, gL, gM, dx, gN, gO, gP, gQ, gR, gS, bI, nJ, gT int32
	var nK, gU, nL, nM, aA, gV, nN, gW, gX, gY, gZ, nO, dy, nP, bJ, g0 int32
	var g1, nQ, nR, nS, g2, dz, bK, g3, g4, g5, g6, nT, g7, nU, dA, nV int32
	var bL, g8, g9, nW, nX, nY, ha, S, nZ, hb, n0, hc, n1, n2, I, cr int32
	var hd, he, hf, n3, n4, bM, bN, hg, hh, dB, dC, hi, hj, ag, aB, cs int32
	var ct, hk, aC, hl, hm, hn, ho, hp, n5, hq, n6, hr, n7, n8, aD, n9 int32
	var oa, cu, dD, hs, ht, hu, hv, bO, hw, aE, hx, ob, aF, hy, hz, hA int32
	var hB, hC, hD, hE, hF, hG, hH, hI, hJ, cv, hK, hL, hM, oc, hN, od int32
	var hO, oe, of, aG, hP, cw, og, hQ, hR, hS, hT, oh, dE, oi, bP, hU int32
	var hV, oj, ok, ol, hW, dF, bQ, hX, hY, hZ, h0, h1, h2, om, dG, on int32
	var bR, h3, h4, oo, op, oq, h5, T, or, h6, os, h7, ot, ou, C, bS int32
	var h8, h9, ia, ov, ow, bT, bU, ib, ic, dH, dI, id, ie, aH, ah, cx int32
	var cy, ig, aI, ih, ii, ij, ik, il, ox, im, oy, in, oz, oA, aJ, oB int32
	var oC, cz, dJ, io, ip, iq, ir, is, bb, it, iu, oD, aK, iv, oE, cA int32
	var iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, bV, oF, iG, oG, iH, oH int32
	var oI, aL, iI, oJ, iJ, iK, iL, iM, iN, oK, dK, oL, bW, iO, iP, oM int32
	var oN, oO, iQ, dL, bX, iR, iS, iT, iU, oP, iV, oQ, dM, oR, bY, iW int32
	var iX, oS, oT, oU, iY, U, oV, iZ, oW, i0, oX, oY, D, bZ, i1, i2 int32
	var i3, oZ, o0, bc, b0, i4, i5, dN, dO, i6, i7, ai, aM, cB, cC, i8 int32
	var aN, i9, ja, jb, jc, dP, o1, jd, o2, je, o3, o4, cD, o5, o6, dQ int32
	var dR, jf, jg, jh, ji, bd, aO, jj, jk, o7, aP, jl, o8, jm, jn, jo int32
	var jp, dS, jq, jr, js, jt, ju, jv, b1, o9, jw, pa, jx, pb, pc, aQ int32
	var jy, pd, jz, jA, jB, jC, pe, dT, pf, b2, jD, jE, pg, ph, pi, jF int32
	var dU, b3, jG, jH, jI, jJ, b4, pj, pk, aj, pl, jK, pm, jL, pn, po int32
	var J, jM, jN, jO, pp, pq, b5, b6, jP, jQ, dV, dW, jR, jS, aR, b7 int32
	var cE, cF, aS, jT, jU, jV, pr, jW, ps, jX, pt, pu, aT, jY, jZ, j0 int32
	var j1, pv, pw, cG, dX, j2, j3, j4, j5, b8, cH, j6, j7, px, aU, j8 int32
	var j9, ka, kb, kc, kd, ke, kf, kg, kh, cI, ki, kj, kk, py, kl, pz int32
	var km, pA, pB, aV, kn, cJ, pC, ko, kp, kq, kr, dY, pD, ks, pE, pF int32
	var dZ, pG, pH, y, kt, d0, ku, kv, d1, kw, kx, ky, pI, pJ, kz, d2 int32
	var pK, d3, pL, pM, d4, b9, pN, pO, ak, pP, kA, pQ, kB, pR, pS, K int32
	var kC, kD, kE, kF, pT, pU, ca, cb, kG, kH, d5, d6, kI, kJ, cc, aW int32
	var cK, cL, be, kK, kL, kM, pV, pW, cM, d7, kN, kO, kP, kQ, kR, kS int32
	var bf, kT, pX, pY, aX, kU, pZ, p0, kV, kW, kX, kY, kZ, k0, cd, k1 int32
	var k2, k3, k4, p1, k5, p2, k6, p3, p4, aY, k7, k8, k9, la, lb, lc int32
	var p5, ld, le, lf, lg, aZ, a0, l, lh, li, lj, p6, lk, p7, ll, p8 int32
	var p9, cN, d8, E, lm, ln, cO, lo, qa, qb, lp, lq, lr, ls, lt, lu int32
	var lv, d9, ea, eb, ec, lw, lx, al, ly, lz, lA, lB, lC, ed, cP, cQ int32
	var cR, cS, cT, cU, cV, lD, i, j, k, L, N, O, P, lE, n, o int32
	var p, q, r, s, lF, lG, ee, lH, lI, lJ, lK, lL, lM, lN, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, lO, lP, lQ, lR, ce, bp, F, V, W int32
	var X, Y, G, am, H, Z, aa, cW, lS, lT, cX, lU, lV, lW, lX, lY int32
	var lZ, l3, l4, l5, ef, cY, cZ, c0, c1, c2, c3, c4, l6, l7, c5, a1 int32
	var a2, a3, a4, a5, l8, l9, ma, mb, mc, md, me, mf, mg, mh int32
	_ = mx
	eg = 0
	mi = m.G0
	b = mi - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eg
	eh = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[57])))
	c6 = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[58])))
	mk = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, mj, c6, mk)
	a = m.M
	if bq == eg {
		goto bN
	}
	ei = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ei {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ei + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bq
	ab = bq
bP:
	mo = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	mp = m.G22
	if mo == mp {
		goto bQ
	}
	br = ab
	ep = b + 20
	eq = -2147483648
	a6 = 0
bR:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a6
	d = Fn1776(m, br, ep, eq)
	a = m.M
	if a6 == er {
		goto m
	}
	es = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < es {
		goto m
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = et
	if et != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
m:
	eu = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < eu {
		goto V
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ev
	if ev != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
V:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ew
	if d != 0 {
		goto bS
	}
	c9 = ew
W:
	ac = 0
	F = c9
	V = ac
	W = ac
	X = ac
	Y = ac
	G = ac
	am = 535
	H = ac
	Z = ac
	aa = ac
f:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cW == 0 {
		goto n
	}
	lS = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < lS {
		goto n
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = lT
	if lT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
n:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cX == 0 {
		goto o
	}
	lU = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < lU {
		goto o
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = lV
	if lV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
o:
	if G == 0 {
		goto p
	}
	lW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < lW {
		goto p
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = lX
	if lX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	if H == 0 {
		goto q
	}
	lY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < lY {
		goto q
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = lZ
	if lZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	if F == 0 {
		goto r
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < l3 {
		goto r
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = l4
	if l4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	l5 = m.G1
	Fn1782(m, l5+11812, am, l5+798)
	a = m.M
	ef = 0
	if V == ef {
		c5 = ef
		a1 = W
		a2 = X
		a3 = Y
		a4 = Z
		a5 = aa
		goto s
	}
	cY = ef
	cZ = V
	c0 = W
	c1 = X
	c2 = Y
	c3 = Z
	c4 = aa
bT:
	l6 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < l6 {
		c5 = cY
		a1 = c0
		a2 = c1
		a3 = c2
		a4 = c3
		a5 = c4
		goto s
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = l7
	if l7 != 0 {
		c5 = cY
		a1 = c0
		a2 = c1
		a3 = c2
		a4 = c3
		a5 = c4
		goto s
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
	c5 = cY
	a1 = c0
	a2 = c1
	a3 = c2
	a4 = c3
	a5 = c4
s:
	if a3 == 0 {
		goto t
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < l8 {
		goto t
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = l9
	if l9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
t:
	if a1 == 0 {
		goto u
	}
	ma = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ma {
		goto u
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = mb
	if mb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
u:
	if a2 == 0 {
		goto v
	}
	mc = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < mc {
		goto v
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = md
	if md != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
v:
	if a5 == 0 {
		goto w
	}
	me = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < me {
		goto w
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = mf
	if mf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
w:
	if a4 == 0 {
		goto x
	}
	mg = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < mg {
		goto x
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = mh
	if mh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
x:
	m.G0 = b + 64
	return c5
bS:
	ex = 0
	t = m.Env.PyList_New(m, ex)
	a = m.M
	if t != 0 {
		goto bU
	}
	an = 0
	F = ex
	V = d
	W = an
	X = an
	Y = an
	G = an
	am = 536
	H = an
	Z = an
	aa = an
	goto f
bN:
	ej = m.Env.PyErr_Occurred(m)
	a = m.M
	if ej == 0 {
		goto X
	}
	ml = m.G17
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	mn = m.Env.PyErr_GivenExceptionMatches(m, ej, mm)
	a = m.M
	if mn != 0 {
		goto bV
	}
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ek
	c9 = ek
	goto W
X:
	c7 = Fn1785(m, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c7
	if c7 != 0 {
		ab = c7
		goto bP
	}
	c9 = 0
	goto W
bV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
bQ:
	cf = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	el = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < el {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = el + 1
bW:
	em = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < em {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = em + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cf
	en = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < en {
		goto Y
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eo
	if eo != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Y:
	br = cf
	ep = b + 16
	eq = 1
	a6 = c8
	goto bR
bU:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cg
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[59])))
	z = Fn1776(m, mr, b+20, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	if z == cg {
		ce = cg
		goto i
	}
	ey = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ey {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ey + 1
bY:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bs
	ms = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	u = m.Env.PyObject_VectorcallMethod(m, mt, b+16, int32(-2147483647), bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	ez = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ez {
		goto y
	}
	da = ez + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = da
	if da != 0 {
		eB = da
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eA {
		goto y
	}
	eB = eA
bZ:
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eC
	if eC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eD
	if u == eD {
		ce = bs
		goto i
	}
	mu = m.G5
	if u != mu {
		goto b0
	}
	eE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = eE + 14935
	mv = m.G4
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	mx = m.Env.PyErr_Format(m, mw, eE+104551, b)
	a = m.M
	ce = bs
i:
	bp = 0
	F = ce
	V = d
	W = bp
	X = bp
	Y = t
	G = bp
	am = 543
	H = bp
	Z = bp
	aa = bp
	goto f
b0:
	eF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	my = m.G10
	mz = m.G1
	if eF == my {
		goto b1
	}
	eG = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[61])))
	mA = m.G38
	if eF != mA {
		goto b2
	}
b1:
	eH = m.Env.PyDict_Size(m, u)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(u)))
	if eI <= 1073741823 {
		goto b3
	}
	dd = eH
	de = 1
	bt = u
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bt
	if bt == 0 {
		ce = bs
		goto i
	}
	eP = dd
	eQ = de
	ad = bt
b4:
	eR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eR {
		goto aa
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eS
	if eS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	ap = b + 20
	aq = b + 16 | 4
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a7
	mE = m.G5
	mF = m.G11
	mG = m.G12
	eT = base.B2i32(l2 == mG)
	v = a7
	w = a7
	c = a7
	x = a7
h:
	f = 0
	mH = Fn1915(m, ad, eP, b+56, b+52, b+60, eQ)
	a = m.M
	switch mH + 1 {
	case 0:
		bg = f
		bh = v
		bi = w
		bj = f
		bk = 543
		bl = f
		bm = c
		bn = x
		bo = f
		goto ab
	case 1:
		goto b5
	default:
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == 0 {
		goto z
	}
	eU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eU {
		goto z
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eV
	if eV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eW
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == eW {
		goto A
	}
	eX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eX {
		goto A
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eY
	if eY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	eZ = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[57])))
	df = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[62])))
	mJ = *(*int32)(unsafe.Add(a, uint32(df)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, mI, df, mJ)
	a = m.M
	if bu == 0 {
		goto b6
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < e0 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = e0 + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bu
	bv = bu
b8:
	e7 = m.Env.PyObject_IsInstance(m, e, bv)
	a = m.M
	if e7 == -1 {
		di = f
		goto B
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < e8 {
		goto ac
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = e9
	if e9 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ac:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fa
	if e7 == fa {
		v = g
		w = e
		goto h
	}
	mN = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[63])))
	mO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(mO)+72))
	if fc == 0 {
		goto b9
	}
	mP = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, e, fb)
	a = m.M
	h = mP
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	if h != 0 {
		goto cb
	}
	lF = f
	lG = 545
cc:
	ee = 0
	lH = lF
	lI = ee
	lJ = lG
	lK = ee
	lL = c
	lM = x
	lN = ee
cd:
	bg = lH
	bh = g
	bi = e
	bj = lI
	bk = lJ
	bl = lK
	bm = lL
	bn = lM
	bo = lN
ab:
	lO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < lO {
		goto ad
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = lP
	if lP != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ad:
	if bo == 0 {
		F = bg
		V = d
		W = bh
		X = bi
		Y = t
		G = bj
		am = bk
		H = bl
		Z = bm
		aa = bn
		goto f
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < lQ {
		F = bg
		V = d
		W = bh
		X = bi
		Y = t
		G = bj
		am = bk
		H = bl
		Z = bm
		aa = bn
		goto f
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = lR
	if lR != 0 {
		F = bg
		V = d
		W = bh
		X = bi
		Y = t
		G = bj
		am = bk
		H = bl
		Z = bm
		aa = bn
		goto f
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	F = bg
	V = d
	W = bh
	X = bi
	Y = t
	G = bj
	am = bk
	H = bl
	Z = bm
	aa = bn
	goto f
ae:
	eP = 0
	eQ = eK
	ad = ao
	goto b4
b2:
	if eG == 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	eK = 0
	ao = m.Env.PyObject_VectorcallMethod(m, eG, b+16, int32(-2147483647), eK)
	a = m.M
	if ao != 0 {
		goto cf
	}
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eL
	ce = eL
	goto i
b3:
	eJ = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = eI + eJ
	dd = eH
	de = eJ
	bt = u
	goto Z
j:
	dd = ch
	de = 0
	bt = ci
	goto Z
ce:
	mD = m.Env.PyObject_GetIter(m, u)
	a = m.M
	ch = 0
	ci = mD
	goto j
cf:
	eM = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	mB = m.G32
	if eM == mB {
		goto ae
	}
	mC = m.G37
	if eM == mC {
		goto ae
	}
	db = m.Env.PyObject_GetIter(m, ao)
	a = m.M
	dc = 0
	eN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eN {
		ch = dc
		ci = db
		goto j
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eO
	if eO != 0 {
		ch = dc
		ci = db
		goto j
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	ch = dc
	ci = db
	goto j
b:
	lH = n
	lI = o
	lJ = p
	lK = q
	lL = r
	lM = h
	lN = s
	goto cd
d:
	lE = 0
	n = L
	o = lE
	p = N
	q = O
	r = P
	s = lE
	goto b
a:
	L = i
	N = j
	O = 0
	P = k
	goto d
af:
	i = f
	j = 547
	k = c
	goto a
k:
	lD = 0
	n = cT
	o = lD
	p = cU
	q = lD
	r = c
	s = cV
	goto b
l:
	n = cP
	o = cQ
	p = cR
	q = 0
	r = c
	s = cS
	goto b
ag:
	ed = 0
	cP = ed
	cQ = ed
	cR = lC
	cS = ed
	goto l
ah:
	lB = 0
	n = lB
	o = ly
	p = lz
	q = lA
	r = c
	s = lB
	goto b
ai:
	i = f
	j = 551
	k = c
	goto a
e:
	i = 0
	j = al
	k = c
	goto a
aj:
	i = f
	j = 555
	k = c
	goto a
ak:
	L = 0
	N = lw
	O = lx
	P = c
	goto d
al:
	i = f
	j = 559
	k = c
	goto a
am:
	i = f
	j = 563
	k = c
	goto a
cg:
	n = d9
	o = ea
	p = eb
	q = ec
	r = y
	s = 0
	goto b
b9:
	mQ = m.Env.PyObject_GetAttr(m, e, fb)
	a = m.M
	h = mQ
	goto ca
B:
	lF = di
	lG = 544
	goto cc
b5:
	e3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < e3 {
		goto an
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = e4
	if e4 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
an:
	cj = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if cj != 0 {
		goto ch
	}
	dh = 0
	F = dh
	V = d
	W = v
	X = w
	Y = t
	G = dh
	am = 580
	H = dh
	Z = c
	aa = x
	goto f
b6:
	e1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e1 == 0 {
		goto ao
	}
	mK = m.G17
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	mM = m.Env.PyErr_GivenExceptionMatches(m, e1, mL)
	a = m.M
	if mM != 0 {
		goto ci
	}
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e2
	di = e2
	goto B
ao:
	dg = Fn1785(m, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dg
	if dg != 0 {
		bv = dg
		goto b8
	}
	di = f
	goto B
ci:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
ch:
	e5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e5 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e5 + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(cj)+16)) = d
	e6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < e6 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = e6 + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(cj)+20)) = t
	cY = cj
	cZ = d
	c0 = v
	c1 = w
	c2 = t
	c3 = c
	c4 = x
	goto bT
cb:
	if x == 0 {
		goto C
	}
	fd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fd {
		goto C
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fe
	if fe != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	ff = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[57])))
	dj = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[64])))
	mS = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, mR, dj, mS)
	a = m.M
	if bw == 0 {
		goto cl
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fg {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = fg + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bw
	bx = bw
cn:
	fj = m.Env.PyObject_IsInstance(m, h, bx)
	a = m.M
	if fj == -1 {
		goto ap
	}
	fk = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fk {
		goto aq
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fl
	if fl != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aq:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fm
	if fj == fm {
		goto co
	}
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fn
	fo = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[57])))
	dl = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[65])))
	mX = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	by = m.Env.X_PyDict_GetItem_KnownHash(m, mW, dl, mX)
	a = m.M
	if by == fn {
		goto cp
	}
	fp = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fp {
		Q = by
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = fp + 1
	Q = by
ar:
	m1 = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[66])))
	m2 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(m2)+72))
	if ft == 0 {
		goto cq
	}
	m3 = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, Q, fs)
	a = m.M
	A = m3
cr:
	bz = 547
	if A == 0 {
		cT = f
		cU = bz
		cV = Q
		goto k
	}
	fu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fu {
		goto as
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fv
	if fv != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
as:
	fw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < fw {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = fw + 1
cs:
	m5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m6 = m.G22
	if m5 == m6 {
		goto ct
	}
	ar = l1
	ae = 0
	ck = -2147483648
	cl = ap
D:
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fB
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	as = Fn1776(m, ar, cl, ck)
	a = m.M
	if ae == fB {
		goto E
	}
	fC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fC {
		goto E
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fD
	if fD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
E:
	fE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fE {
		goto at
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fF
	if fF != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
at:
	fG = 0
	if as != 0 {
		goto cu
	}
	fH = 0
	n = fH
	o = A
	p = 548
	q = fG
	r = c
	s = fH
	goto b
F:
	goto cg
au:
	lu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < lu {
		v = g
		w = e
		c = l
		x = h
		goto h
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = lv
	if lv != 0 {
		v = g
		w = e
		c = l
		x = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	v = g
	w = e
	c = l
	x = h
	goto h
av:
	lt = 0
	n = lp
	o = lq
	p = lr
	q = lt
	r = ls
	s = lt
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	if eT|(base.B2i32(l2 == mF)|base.B2i32(l2 == mE)) != 0 {
		lj = eT
		goto aw
	}
	lh = 0
	li = m.Env.PyObject_IsTrue(m, l2)
	a = m.M
	if lh <= li {
		lj = li
		goto aw
	}
	L = 0
	N = 577
	O = lh
	P = l
	goto d
g:
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	l = a0
	goto c
co:
	f9 = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[57])))
	dp = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[67])))
	nl = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, nk, dp, nl)
	a = m.M
	if bD == 0 {
		goto cv
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ga {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = ga + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bD
	bE = bD
cx:
	gd = m.Env.PyObject_IsInstance(m, h, bE)
	a = m.M
	if gd == -1 {
		goto ax
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ge {
		goto ay
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gf
	if gf != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ay:
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gg
	np = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[57])))
	if gd == gg {
		goto cy
	}
	nq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[65])))
	nr = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	bF = m.Env.X_PyDict_GetItem_KnownHash(m, gh, dr, nr)
	a = m.M
	if bF == 0 {
		goto cz
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gi {
		R = bF
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = gi + 1
	R = bF
az:
	nv = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[66])))
	nw = *(*int32)(unsafe.Add(a, uint32(R)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(nw)+72))
	if gm == 0 {
		goto cA
	}
	nx = m.T0[gm].(func(*base.Module, int32, int32) int32)(m, R, gl)
	a = m.M
	B = nx
cB:
	bG = 551
	if B == 0 {
		L = f
		N = bG
		O = R
		P = c
		goto d
	}
	gn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gn {
		goto aA
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gp
	if gp != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aA:
	gq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gq {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = gq + 1
cC:
	nz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nA = m.G22
	if nz == nA {
		goto cD
	}
	af = 0
	aw = l1
	co = -2147483648
	cp = ap
G:
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gv
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af
	ax = Fn1776(m, aw, cp, co)
	a = m.M
	if af == gv {
		goto H
	}
	gw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gw {
		goto H
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gx
	if gx != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
H:
	gy = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gy {
		goto aB
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gz
	if gz != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aB:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = du
	if ax != 0 {
		goto cE
	}
	lp = B
	lq = du
	lr = 552
	ls = c
	goto av
cp:
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq == 0 {
		goto cF
	}
	mY = m.G17
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = m.Env.PyErr_GivenExceptionMatches(m, fq, mZ)
	a = m.M
	if m0 == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cF:
	fr = Fn1785(m, dl)
	a = m.M
	if fr == 0 {
		goto af
	}
	Q = fr
	goto ar
ap:
	i = f
	j = 546
	k = c
	goto a
cl:
	fh = m.Env.PyErr_Occurred(m)
	a = m.M
	if fh == 0 {
		goto aC
	}
	mT = m.G17
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	mV = m.Env.PyErr_GivenExceptionMatches(m, fh, mU)
	a = m.M
	if mV != 0 {
		goto cG
	}
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fi
	i = fi
	j = 546
	k = c
	goto a
aC:
	dk = Fn1785(m, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dk
	if dk == 0 {
		goto ap
	}
	bx = dk
	goto cn
cG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aC
cq:
	m4 = m.Env.PyObject_GetAttr(m, Q, fs)
	a = m.M
	A = m4
	goto cr
ct:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fx = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fx {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = fx + 1
cH:
	fy = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fy {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = fy + 1
cI:
	dm = 1
	dn = b + 16
	fz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < fz {
		ar = bA
		ae = bB
		ck = dm
		cl = dn
		goto D
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = fA
	if fA != 0 {
		ar = bA
		ae = bB
		ck = dm
		cl = dn
		goto D
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	ar = bA
	ae = bB
	ck = dm
	cl = dn
	goto D
cu:
	m7 = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[68])))
	m8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(m8)+72))
	if fJ == 0 {
		goto cJ
	}
	m9 = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, e, fI)
	a = m.M
	at = m9
cK:
	if at != 0 {
		goto cL
	}
	n = 0
	o = A
	p = 548
	q = fG
	r = c
	s = as
	goto b
cJ:
	na = m.Env.PyObject_GetAttr(m, e, fI)
	a = m.M
	at = na
	goto cK
cL:
	nb = *(*int32)(unsafe.Add(a, uint32(A)+4))
	nc = m.G22
	if nb == nc {
		goto cM
	}
	fO = 0
	a8 = A
	fP = -2147483647
	fQ = aq
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fO
	nd = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[69])))
	if au != 0 {
		goto cO
	}
	cP = at
	cQ = a8
	cR = bz
	cS = as
	goto l
cM:
	cm = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cm
	do = *(*int32)(unsafe.Add(a, uint32(A)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < fK {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = fK + 1
cP:
	fL = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < fL {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = fL + 1
cQ:
	fM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fM {
		goto aD
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fN
	if fN != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aD:
	fO = cm
	a8 = do
	fP = 2
	fQ = b + 16
	goto cN
cO:
	fR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fR {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = fR + 1
cR:
	ne = m.Env.PyObject_Vectorcall(m, a8, fQ, fP, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ne
	cn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cn == 0 {
		goto I
	}
	fS = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < fS {
		goto I
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = fT
	if fT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	fU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fU {
		goto aE
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fV
	if fV != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aE:
	fW = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fW {
		goto aF
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fX
	if fX != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aF:
	fY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fY {
		goto aG
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fZ
	if fZ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aG:
	f0 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < f0 {
		goto aH
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = f1
	if f1 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aH:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bC == 0 {
		lC = bz
		goto ag
	}
	nf = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[70])))
	ng = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(ng)+72))
	if f3 == 0 {
		goto cS
	}
	nh = m.T0[f3].(func(*base.Module, int32, int32) int32)(m, d, f2)
	a = m.M
	av = nh
cT:
	if av == 0 {
		al = bz
		goto e
	}
	f4 = 0
	nj = m.Env.PyObject_SetItem(m, av, g, bC)
	a = m.M
	if nj < f4 {
		ly = av
		lz = bz
		lA = f4
		goto ah
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < f5 {
		goto aI
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = f6
	if f6 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aI:
	f7 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < f7 {
		l = c
		goto c
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = f8
	if f8 == 0 {
		aZ = bC
		a0 = c
		goto g
	}
	l = c
	goto c
cS:
	ni = m.Env.PyObject_GetAttr(m, d, f2)
	a = m.M
	av = ni
	goto cT
cy:
	nO = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[71])))
	nP = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	bJ = m.Env.X_PyDict_GetItem_KnownHash(m, gh, dy, nP)
	a = m.M
	if bJ == 0 {
		goto cU
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < g0 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = g0 + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bJ
	bK = bJ
cW:
	g3 = m.Env.PyObject_IsInstance(m, h, bK)
	a = m.M
	if g3 == -1 {
		goto aJ
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < g4 {
		goto aK
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = g5
	if g5 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aK:
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g6
	nT = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[57])))
	if g3 == g6 {
		goto cX
	}
	nU = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[65])))
	nV = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	bL = m.Env.X_PyDict_GetItem_KnownHash(m, g7, dA, nV)
	a = m.M
	if bL == 0 {
		goto cY
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < g8 {
		S = bL
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = g8 + 1
	S = bL
aL:
	nZ = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[66])))
	n0 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(n0)+72))
	if hc == 0 {
		goto cZ
	}
	n1 = m.T0[hc].(func(*base.Module, int32, int32) int32)(m, S, hb)
	a = m.M
	I = n1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	cr = 555
	if I == 0 {
		cT = f
		cU = cr
		cV = S
		goto k
	}
	hd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hd {
		goto aM
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = he
	if he != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aM:
	hf = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hf {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = hf + 1
c1:
	n3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n4 = m.G22
	if n3 == n4 {
		goto c2
	}
	ag = 0
	aB = l1
	cs = -2147483648
	ct = ap
J:
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hk
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ag
	aC = Fn1776(m, aB, ct, cs)
	a = m.M
	if ag == hk {
		goto K
	}
	hl = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hl {
		goto K
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hm
	if hm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
K:
	hn = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hn {
		goto aN
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ho
	if ho != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aN:
	hp = 0
	if aC != 0 {
		goto c3
	}
	L = 0
	N = 556
	O = hp
	P = c
	goto d
cz:
	gj = m.Env.PyErr_Occurred(m)
	a = m.M
	if gj == 0 {
		goto c4
	}
	ns = m.G17
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	nu = m.Env.PyErr_GivenExceptionMatches(m, gj, nt)
	a = m.M
	if nu == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c4:
	gk = Fn1785(m, dr)
	a = m.M
	if gk == 0 {
		goto ai
	}
	R = gk
	goto az
ax:
	i = f
	j = 550
	k = c
	goto a
cv:
	gb = m.Env.PyErr_Occurred(m)
	a = m.M
	if gb == 0 {
		goto aO
	}
	nm = m.G17
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = m.Env.PyErr_GivenExceptionMatches(m, gb, nn)
	a = m.M
	if no != 0 {
		goto c5
	}
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gc
	i = gc
	j = 550
	k = c
	goto a
aO:
	dq = Fn1785(m, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dq
	if dq == 0 {
		goto ax
	}
	bE = dq
	goto cx
c5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aO
cA:
	ny = m.Env.PyObject_GetAttr(m, R, gl)
	a = m.M
	B = ny
	goto cB
cD:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gr {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = gr + 1
c6:
	gs = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gs {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = gs + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a9
	ds = 1
	dt = b + 16
	gt = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gt {
		af = bH
		aw = a9
		co = ds
		cp = dt
		goto G
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = gu
	if gu != 0 {
		af = bH
		aw = a9
		co = ds
		cp = dt
		goto G
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	af = bH
	aw = a9
	co = ds
	cp = dt
	goto G
cE:
	nB = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[68])))
	nC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(nC)+72))
	if gB == 0 {
		goto c8
	}
	nD = m.T0[gB].(func(*base.Module, int32, int32) int32)(m, e, gA)
	a = m.M
	cq = nD
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cq
	if cq != 0 {
		goto da
	}
	n = B
	o = du
	p = 552
	q = ax
	r = c
	s = 0
	goto b
c8:
	nE = m.Env.PyObject_GetAttr(m, e, gA)
	a = m.M
	cq = nE
	goto c9
da:
	nF = *(*int32)(unsafe.Add(a, uint32(B)+4))
	nG = m.G22
	if nF == nG {
		goto db
	}
	ba = B
	ay = 0
	gG = -2147483647
	gH = aq
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay
	nH = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[69])))
	if az != 0 {
		goto dd
	}
	n = ba
	o = ay
	p = bG
	q = ax
	r = c
	s = 0
	goto b
db:
	dv = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(B)+12))
	gC = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < gC {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = gC + 1
de:
	gD = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < gD {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = gD + 1
df:
	gE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gE {
		goto aP
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gF
	if gF != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aP:
	ba = dv
	ay = dw
	gG = 2
	gH = b + 16
	goto dc
dd:
	gI = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gI {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = gI + 1
dg:
	nI = m.Env.PyObject_Vectorcall(m, ba, gH, gG, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = nI
	if ay == 0 {
		goto L
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gJ {
		goto L
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gK
	if gK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
L:
	gL = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gL {
		goto aQ
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gM
	if gM != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aQ:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gN = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < gN {
		goto aR
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = gO
	if gO != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	gP = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gP {
		goto aS
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gQ
	if gQ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aS:
	gR = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gR {
		goto aT
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gS
	if gS != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aT:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bI == 0 {
		al = bG
		goto e
	}
	nJ = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[72])))
	nK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(nK)+72))
	if gU == 0 {
		goto dh
	}
	nL = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, d, gT)
	a = m.M
	aA = nL
di:
	if aA == 0 {
		al = bG
		goto e
	}
	gV = 0
	nN = m.Env.PyObject_SetItem(m, aA, g, bI)
	a = m.M
	if gV <= nN {
		goto dj
	}
	L = aA
	N = bG
	O = gV
	P = c
	goto d
dh:
	nM = m.Env.PyObject_GetAttr(m, d, gT)
	a = m.M
	aA = nM
	goto di
dj:
	gW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gW {
		goto aU
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gX
	if gX != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aU:
	gY = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gY {
		l = c
		goto c
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gZ
	if gZ == 0 {
		aZ = bI
		a0 = c
		goto g
	}
	l = c
	goto c
dk:
	dY = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = pD
	ks = 571
	pE = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[74])))
	pF = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[75])))
	dZ = Fn1771(m, pE, b+16, 1, pF, 2)
	a = m.M
	if dZ == 0 {
		i = f
		j = ks
		k = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dZ
	pG = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[73])))
	y = Fn1772(m, dZ, pH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	if y == 0 {
		i = f
		j = ks
		k = c
		goto a
	}
	kt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kt {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = kt + 1
dl:
	Fn1760(m, c)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ku = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < ku {
		goto aV
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = kv
	if kv != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	kw = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < kw {
		goto aW
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = kx
	if kx != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
aW:
	ky = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ky
	pI = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[76])))
	if pJ == ky {
		goto dm
	}
	kz = 573
	d2 = 0
	pK = m.Env.PyObject_IsInstance(m, h, y)
	a = m.M
	switch pK + 1 {
	case 0:
		bg = f
		bh = g
		bi = e
		bj = d2
		bk = kz
		bl = d2
		bm = y
		bn = h
		bo = d2
		goto ab
	case 1:
		goto dn
	default:
	}
dm:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d4
	b9 = 574
	pN = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[65])))
	ak = Fn1773(m, pO)
	a = m.M
	if ak != 0 {
		goto do
	}
	k9 = 0
	la = b9
	lb = d4
dp:
	d9 = k9
	ea = 0
	eb = la
	ec = lb
	goto F
dq:
	pv = *(*int32)(unsafe.Add(a, uint32(J)+4))
	pw = m.G22
	if pv == pw {
		goto dr
	}
	b8 = J
	cH = 0
	j6 = -2147483647
	j7 = aq
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cH
	px = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[69])))
	if aU == 0 {
		ki = aT
		kj = aS
		kk = cH
		goto dt
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < j8 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = j8 + 1
du:
	j9 = m.Env.PyObject_Vectorcall(m, b8, j7, j6, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j9
	Fn1760(m, cH)
	a = m.M
	ka = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ka {
		goto aX
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = kb
	if kb != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aX:
	kc = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kc {
		goto aY
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kd
	if kd != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aY:
	ke = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ke {
		goto aZ
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = kf
	if kf != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aZ:
	kg = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < kg {
		goto a0
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = kh
	if kh != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
a0:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cI
	if j9 != 0 {
		goto dv
	}
	ki = cI
	kj = cI
	kk = cI
dt:
	n = kk
	o = ki
	p = b4
	q = kj
	r = c
	s = 0
	goto b
a1:
	j1 = 0
	n = j1
	o = j1
	p = jY
	q = jZ
	r = c
	s = j0
	goto b
cX:
	oh = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[77])))
	oi = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	bP = m.Env.X_PyDict_GetItem_KnownHash(m, g7, dE, oi)
	a = m.M
	if bP == 0 {
		goto dw
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hU {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = hU + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bP
	bQ = bP
dy:
	hX = m.Env.PyObject_IsInstance(m, h, bQ)
	a = m.M
	if hX == -1 {
		goto a2
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hY {
		goto a3
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hZ
	if hZ != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
a3:
	h0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h0
	if hX == h0 {
		goto dz
	}
	h1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h1
	h2 = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[57])))
	dG = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[65])))
	on = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	bR = m.Env.X_PyDict_GetItem_KnownHash(m, om, dG, on)
	a = m.M
	if bR == h1 {
		goto dA
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < h3 {
		T = bR
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = h3 + 1
	T = bR
a4:
	or = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[66])))
	os = *(*int32)(unsafe.Add(a, uint32(T)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(os)+72))
	if h7 == 0 {
		goto dB
	}
	ot = m.T0[h7].(func(*base.Module, int32, int32) int32)(m, T, h6)
	a = m.M
	C = ot
dC:
	bS = 559
	if C == 0 {
		L = f
		N = bS
		O = T
		P = c
		goto d
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < h8 {
		goto a5
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = h9
	if h9 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a5:
	ia = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ia {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ia + 1
dD:
	ov = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ow = m.G22
	if ov == ow {
		goto dE
	}
	aH = l1
	ah = 0
	cx = -2147483648
	cy = ap
M:
	ig = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ig
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah
	aI = Fn1776(m, aH, cy, cx)
	a = m.M
	if ah == ig {
		goto N
	}
	ih = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ih {
		goto N
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ii
	if ii != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
N:
	ij = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ij {
		goto a6
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ik
	if ik != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a6:
	il = 0
	if aI != 0 {
		goto dF
	}
	cP = 0
	cQ = C
	cR = 560
	cS = il
	goto l
cY:
	g9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g9 == 0 {
		goto dG
	}
	nW = m.G17
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	nY = m.Env.PyErr_GivenExceptionMatches(m, g9, nX)
	a = m.M
	if nY == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dG:
	ha = Fn1785(m, dA)
	a = m.M
	if ha == 0 {
		goto aj
	}
	S = ha
	goto aL
aJ:
	i = f
	j = 554
	k = c
	goto a
cU:
	g1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g1 == 0 {
		goto a7
	}
	nQ = m.G17
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nS = m.Env.PyErr_GivenExceptionMatches(m, g1, nR)
	a = m.M
	if nS != 0 {
		goto dH
	}
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g2
	i = g2
	j = 554
	k = c
	goto a
a7:
	dz = Fn1785(m, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dz
	if dz == 0 {
		goto aJ
	}
	bK = dz
	goto cW
dH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a7
cZ:
	n2 = m.Env.PyObject_GetAttr(m, S, hb)
	a = m.M
	I = n2
	goto c0
c2:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	hg = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hg {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = hg + 1
dI:
	hh = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hh {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = hh + 1
dJ:
	dB = 1
	dC = b + 16
	hi = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hi {
		ag = bN
		aB = bM
		cs = dB
		ct = dC
		goto J
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = hj
	if hj != 0 {
		ag = bN
		aB = bM
		cs = dB
		ct = dC
		goto J
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	ag = bN
	aB = bM
	cs = dB
	ct = dC
	goto J
c3:
	n5 = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[68])))
	n6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(n6)+72))
	if hr == 0 {
		goto dK
	}
	n7 = m.T0[hr].(func(*base.Module, int32, int32) int32)(m, e, hq)
	a = m.M
	aD = n7
dL:
	if aD != 0 {
		goto dM
	}
	jY = 556
	jZ = hp
	j0 = aC
	goto a1
dK:
	n8 = m.Env.PyObject_GetAttr(m, e, hq)
	a = m.M
	aD = n8
	goto dL
dM:
	n9 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	oa = m.G22
	if n9 == oa {
		goto dN
	}
	bO = I
	hw = -2147483647
	aE = 0
	hx = aq
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aE
	ob = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[69])))
	if aF == 0 {
		hK = aD
		hL = aE
		hM = aC
		goto dP
	}
	hy = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hy {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = hy + 1
dQ:
	hz = m.Env.PyObject_Vectorcall(m, bO, hx, hw, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hz
	if aE == 0 {
		goto O
	}
	hA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hA {
		goto O
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hB
	if hB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
O:
	hC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hC {
		goto a8
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = hD
	if hD != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
a8:
	hE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hE {
		goto a9
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hF
	if hF != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a9:
	hG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hG {
		goto ba
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = hH
	if hH != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ba:
	hI = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hI {
		goto bb
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hJ
	if hJ != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bb:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cv
	if hz != 0 {
		goto dR
	}
	hK = cv
	hL = cv
	hM = cv
dP:
	n = hL
	o = hK
	p = cr
	q = 0
	r = c
	s = hM
	goto b
dN:
	cu = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(I)+12))
	hs = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < hs {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = hs + 1
dS:
	ht = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ht {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = ht + 1
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cu
	hu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hu {
		goto bc
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hv
	if hv != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bc:
	bO = cu
	hw = 2
	aE = dD
	hx = b + 16
	goto dO
dR:
	oc = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[78])))
	od = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(od)+72))
	if hO == 0 {
		goto dU
	}
	oe = m.T0[hO].(func(*base.Module, int32, int32) int32)(m, d, hN)
	a = m.M
	aG = oe
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	if aG == 0 {
		al = cr
		goto e
	}
	hP = 0
	cw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	og = m.Env.PyObject_SetItem(m, aG, g, cw)
	a = m.M
	if og < hP {
		lw = cr
		lx = hP
		goto ak
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hQ {
		goto bd
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hR
	if hR != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	hS = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < hS {
		l = c
		goto c
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = hT
	if hT == 0 {
		aZ = cw
		a0 = c
		goto g
	}
	l = c
	goto c
dU:
	of = m.Env.PyObject_GetAttr(m, d, hN)
	a = m.M
	aG = of
	goto dV
dz:
	iN = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[57])))
	dK = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[79])))
	oL = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	bW = m.Env.X_PyDict_GetItem_KnownHash(m, oK, dK, oL)
	a = m.M
	if bW == 0 {
		goto dW
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < iO {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = iO + 1
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bW
	bX = bW
dY:
	iR = m.Env.PyObject_IsInstance(m, h, bX)
	a = m.M
	if iR == -1 {
		goto be
	}
	iS = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iS {
		goto bf
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = iT
	if iT != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bf:
	iU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iU
	oP = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[57])))
	if iR == iU {
		goto dZ
	}
	oQ = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[65])))
	oR = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	bY = m.Env.X_PyDict_GetItem_KnownHash(m, iV, dM, oR)
	a = m.M
	if bY == 0 {
		goto d0
	}
	iW = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iW {
		U = bY
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = iW + 1
	U = bY
bg:
	oV = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[66])))
	oW = *(*int32)(unsafe.Add(a, uint32(U)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(oW)+72))
	if i0 == 0 {
		goto d1
	}
	oX = m.T0[i0].(func(*base.Module, int32, int32) int32)(m, U, iZ)
	a = m.M
	D = oX
d2:
	bZ = 563
	if D == 0 {
		cT = f
		cU = bZ
		cV = U
		goto k
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < i1 {
		goto bh
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = i2
	if i2 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bh:
	i3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < i3 {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i3 + 1
d3:
	oZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o0 = m.G22
	if oZ == o0 {
		goto d4
	}
	ai = 0
	aM = l1
	cB = -2147483648
	cC = ap
P:
	i8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai
	aN = Fn1776(m, aM, cC, cB)
	a = m.M
	if ai == i8 {
		goto Q
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < i9 {
		goto Q
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ja
	if ja != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Q:
	jb = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jb {
		goto bi
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jc
	if jc != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bi:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dP
	if aN != 0 {
		goto d5
	}
	L = D
	N = 564
	O = dP
	P = c
	goto d
dA:
	h4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h4 == 0 {
		goto d6
	}
	oo = m.G17
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	oq = m.Env.PyErr_GivenExceptionMatches(m, h4, op)
	a = m.M
	if oq == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d6:
	h5 = Fn1785(m, dG)
	a = m.M
	if h5 == 0 {
		goto al
	}
	T = h5
	goto a4
a2:
	i = f
	j = 558
	k = c
	goto a
dw:
	hV = m.Env.PyErr_Occurred(m)
	a = m.M
	if hV == 0 {
		goto bj
	}
	oj = m.G17
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	ol = m.Env.PyErr_GivenExceptionMatches(m, hV, ok)
	a = m.M
	if ol != 0 {
		goto d7
	}
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hW
	i = hW
	j = 558
	k = c
	goto a
bj:
	dF = Fn1785(m, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dF
	if dF == 0 {
		goto a2
	}
	bQ = dF
	goto dy
d7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bj
dB:
	ou = m.Env.PyObject_GetAttr(m, T, h6)
	a = m.M
	C = ou
	goto dC
dE:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ib = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ib {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = ib + 1
d8:
	ic = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ic {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = ic + 1
d9:
	dH = 1
	dI = b + 16
	id = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < id {
		aH = bT
		ah = bU
		cx = dH
		cy = dI
		goto M
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ie
	if ie != 0 {
		aH = bT
		ah = bU
		cx = dH
		cy = dI
		goto M
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	aH = bT
	ah = bU
	cx = dH
	cy = dI
	goto M
dF:
	ox = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[68])))
	oy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	in = *(*int32)(unsafe.Add(a, uint32(oy)+72))
	if in == 0 {
		goto ea
	}
	oz = m.T0[in].(func(*base.Module, int32, int32) int32)(m, e, im)
	a = m.M
	aJ = oz
eb:
	if aJ != 0 {
		goto ec
	}
	n = 0
	o = C
	p = 560
	q = aI
	r = c
	s = il
	goto b
ea:
	oA = m.Env.PyObject_GetAttr(m, e, im)
	a = m.M
	aJ = oA
	goto eb
ec:
	oB = *(*int32)(unsafe.Add(a, uint32(C)+4))
	oC = m.G22
	if oB == oC {
		goto ed
	}
	is = 0
	bb = C
	it = -2147483647
	iu = aq
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = is
	oD = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[69])))
	if aK != 0 {
		goto ef
	}
	n = aJ
	o = bb
	p = bS
	q = aI
	r = c
	s = 0
	goto b
ed:
	cz = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cz
	dJ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	io = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < io {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = io + 1
eg:
	ip = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < ip {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = ip + 1
eh:
	iq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iq {
		goto bk
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ir
	if ir != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bk:
	is = cz
	bb = dJ
	it = 2
	iu = b + 16
	goto ee
ef:
	iv = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < iv {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = iv + 1
ei:
	oE = m.Env.PyObject_Vectorcall(m, bb, iu, it, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = oE
	cA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cA == 0 {
		goto R
	}
	iw = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < iw {
		goto R
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = ix
	if ix != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	iy = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iy {
		goto bl
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iz
	if iz != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bl:
	iA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < iA {
		goto bm
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = iB
	if iB != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bm:
	iC = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < iC {
		goto bn
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = iD
	if iD != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bn:
	iE = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < iE {
		goto bo
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = iF
	if iF != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bo:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bV == 0 {
		al = bS
		goto e
	}
	oF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[80])))
	oG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(oG)+72))
	if iH == 0 {
		goto ej
	}
	oH = m.T0[iH].(func(*base.Module, int32, int32) int32)(m, d, iG)
	a = m.M
	aL = oH
ek:
	if aL == 0 {
		al = bS
		goto e
	}
	iI = 0
	oJ = m.Env.PyObject_SetItem(m, aL, g, bV)
	a = m.M
	if oJ < iI {
		ly = aL
		lz = bS
		lA = iI
		goto ah
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < iJ {
		goto bp
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = iK
	if iK != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bp:
	iL = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iL {
		l = c
		goto c
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iM
	if iM == 0 {
		aZ = bV
		a0 = c
		goto g
	}
	l = c
	goto c
ej:
	oI = m.Env.PyObject_GetAttr(m, d, iG)
	a = m.M
	aL = oI
	goto ek
dZ:
	pe = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[81])))
	pf = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	b2 = m.Env.X_PyDict_GetItem_KnownHash(m, iV, dT, pf)
	a = m.M
	if b2 == 0 {
		goto el
	}
	jD = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < jD {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = jD + 1
em:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b2
	b3 = b2
en:
	jG = m.Env.PyObject_IsInstance(m, h, b3)
	a = m.M
	if jG == -1 {
		goto bq
	}
	jH = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < jH {
		goto br
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = jI
	if jI != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
br:
	jJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jJ
	if jG == jJ {
		goto dk
	}
	b4 = 567
	pj = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[65])))
	aj = Fn1773(m, pk)
	a = m.M
	if aj == 0 {
		i = f
		j = b4
		k = c
		goto a
	}
	pl = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[66])))
	pm = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	jL = *(*int32)(unsafe.Add(a, uint32(pm)+72))
	if jL == 0 {
		goto eo
	}
	pn = m.T0[jL].(func(*base.Module, int32, int32) int32)(m, aj, jK)
	a = m.M
	J = pn
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	if J == 0 {
		L = f
		N = b4
		O = aj
		P = c
		goto d
	}
	jM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < jM {
		goto bs
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = jN
	if jN != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bs:
	jO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < jO {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = jO + 1
eq:
	pp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pq = m.G22
	if pp == pq {
		goto er
	}
	aR = l1
	b7 = 0
	cE = -2147483648
	cF = ap
S:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b7
	aS = Fn1776(m, aR, cF, cE)
	a = m.M
	Fn1760(m, b7)
	a = m.M
	jT = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < jT {
		goto bt
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jU
	if jU != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bt:
	jV = 0
	if aS != 0 {
		goto es
	}
	cT = 0
	cU = 568
	cV = jV
	goto k
d0:
	iX = m.Env.PyErr_Occurred(m)
	a = m.M
	if iX == 0 {
		goto et
	}
	oS = m.G17
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	oU = m.Env.PyErr_GivenExceptionMatches(m, iX, oT)
	a = m.M
	if oU == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
et:
	iY = Fn1785(m, dM)
	a = m.M
	if iY == 0 {
		goto am
	}
	U = iY
	goto bg
be:
	i = f
	j = 562
	k = c
	goto a
dW:
	iP = m.Env.PyErr_Occurred(m)
	a = m.M
	if iP == 0 {
		goto bu
	}
	oM = m.G17
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	oO = m.Env.PyErr_GivenExceptionMatches(m, iP, oN)
	a = m.M
	if oO != 0 {
		goto eu
	}
	iQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iQ
	i = iQ
	j = 562
	k = c
	goto a
bu:
	dL = Fn1785(m, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dL
	if dL == 0 {
		goto be
	}
	bX = dL
	goto dY
eu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bu
d1:
	oY = m.Env.PyObject_GetAttr(m, U, iZ)
	a = m.M
	D = oY
	goto d2
d4:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i4 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < i4 {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = i4 + 1
ev:
	i5 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < i5 {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = i5 + 1
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bc
	dN = 1
	dO = b + 16
	i6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < i6 {
		ai = b0
		aM = bc
		cB = dN
		cC = dO
		goto P
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = i7
	if i7 != 0 {
		ai = b0
		aM = bc
		cB = dN
		cC = dO
		goto P
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	ai = b0
	aM = bc
	cB = dN
	cC = dO
	goto P
d5:
	o1 = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[68])))
	o2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	je = *(*int32)(unsafe.Add(a, uint32(o2)+72))
	if je == 0 {
		goto ex
	}
	o3 = m.T0[je].(func(*base.Module, int32, int32) int32)(m, e, jd)
	a = m.M
	cD = o3
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cD
	if cD != 0 {
		goto ez
	}
	n = D
	o = 0
	p = 564
	q = dP
	r = c
	s = aN
	goto b
ex:
	o4 = m.Env.PyObject_GetAttr(m, e, jd)
	a = m.M
	cD = o4
	goto ey
ez:
	o5 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	o6 = m.G22
	if o5 == o6 {
		goto eA
	}
	bd = D
	aO = 0
	jj = -2147483647
	jk = aq
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aO
	o7 = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[69])))
	if aP != 0 {
		goto eC
	}
	cP = bd
	cQ = aO
	cR = bZ
	cS = aN
	goto l
eA:
	dQ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(D)+12))
	jf = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < jf {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = jf + 1
eD:
	jg = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < jg {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = jg + 1
eE:
	jh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jh {
		goto bv
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ji
	if ji != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bv:
	bd = dQ
	aO = dR
	jj = 2
	jk = b + 16
	goto eB
eC:
	jl = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jl {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = jl + 1
eF:
	o8 = m.Env.PyObject_Vectorcall(m, bd, jk, jj, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o8
	if aO == 0 {
		goto T
	}
	jm = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jm {
		goto T
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jn
	if jn != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
T:
	jo = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jo {
		goto bw
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jp
	if jp != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bw:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	jq = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < jq {
		goto bx
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = jr
	if jr != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	js = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < js {
		goto by
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jt
	if jt != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
by:
	ju = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ju {
		goto bz
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = jv
	if jv != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bz:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b1 == 0 {
		lC = bZ
		goto ag
	}
	o9 = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[82])))
	pa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jx = *(*int32)(unsafe.Add(a, uint32(pa)+72))
	if jx == 0 {
		goto eG
	}
	pb = m.T0[jx].(func(*base.Module, int32, int32) int32)(m, d, jw)
	a = m.M
	aQ = pb
eH:
	if aQ == 0 {
		al = bZ
		goto e
	}
	jy = 0
	pd = m.Env.PyObject_SetItem(m, aQ, g, b1)
	a = m.M
	if jy <= pd {
		goto eI
	}
	L = aQ
	N = bZ
	O = jy
	P = c
	goto d
eG:
	pc = m.Env.PyObject_GetAttr(m, d, jw)
	a = m.M
	aQ = pc
	goto eH
eI:
	jz = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jz {
		goto bA
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jA
	if jA != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bA:
	jB = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < jB {
		l = c
		goto c
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = jC
	if jC == 0 {
		aZ = b1
		a0 = c
		goto g
	}
	l = c
	goto c
eo:
	po = m.Env.PyObject_GetAttr(m, aj, jK)
	a = m.M
	J = po
	goto ep
bq:
	i = f
	j = 566
	k = c
	goto a
el:
	jE = m.Env.PyErr_Occurred(m)
	a = m.M
	if jE == 0 {
		goto bB
	}
	pg = m.G17
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	pi = m.Env.PyErr_GivenExceptionMatches(m, jE, ph)
	a = m.M
	if pi != 0 {
		goto eJ
	}
	jF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jF
	i = jF
	j = 566
	k = c
	goto a
bB:
	dU = Fn1785(m, dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dU
	if dU == 0 {
		goto bq
	}
	b3 = dU
	goto en
eJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bB
er:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	jP = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jP {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = jP + 1
eK:
	jQ = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jQ {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = jQ + 1
eL:
	dV = 1
	dW = b + 16
	jR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < jR {
		aR = b5
		b7 = b6
		cE = dV
		cF = dW
		goto S
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = jS
	if jS != 0 {
		aR = b5
		b7 = b6
		cE = dV
		cF = dW
		goto S
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	aR = b5
	b7 = b6
	cE = dV
	cF = dW
	goto S
es:
	pr = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[68])))
	ps = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jX = *(*int32)(unsafe.Add(a, uint32(ps)+72))
	if jX == 0 {
		goto eM
	}
	pt = m.T0[jX].(func(*base.Module, int32, int32) int32)(m, e, jW)
	a = m.M
	aT = pt
eN:
	if aT != 0 {
		goto dq
	}
	jY = 568
	jZ = aS
	j0 = jV
	goto a1
eM:
	pu = m.Env.PyObject_GetAttr(m, e, jW)
	a = m.M
	aT = pu
	goto eN
dr:
	cG = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(J)+12))
	j2 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < j2 {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = j2 + 1
eO:
	j3 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < j3 {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = j3 + 1
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cG
	j4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < j4 {
		goto bC
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = j5
	if j5 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bC:
	b8 = cG
	cH = dX
	j6 = 2
	j7 = b + 16
	goto ds
dv:
	py = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[83])))
	pz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	km = *(*int32)(unsafe.Add(a, uint32(pz)+72))
	if km == 0 {
		goto eQ
	}
	pA = m.T0[km].(func(*base.Module, int32, int32) int32)(m, d, kl)
	a = m.M
	aV = pA
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aV
	if aV == 0 {
		al = b4
		goto e
	}
	kn = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	pC = m.Env.PyObject_SetItem(m, aV, g, cJ)
	a = m.M
	if pC < kn {
		lw = b4
		lx = kn
		goto ak
	}
	ko = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ko {
		goto bD
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = kp
	if kp != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	kq = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < kq {
		l = c
		goto c
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = kr
	if kr == 0 {
		aZ = cJ
		a0 = c
		goto g
	}
	l = c
	goto c
eQ:
	pB = m.Env.PyObject_GetAttr(m, d, kl)
	a = m.M
	aV = pB
	goto eR
eS:
	lc = 0
	p5 = m.Env.PyObject_SetItem(m, aY, g, cd)
	a = m.M
	if lc <= p5 {
		goto eT
	}
	d9 = 0
	ea = aY
	eb = b9
	ec = lc
	goto F
bE:
	k9 = k7
	la = k8
	lb = 0
	goto dp
dn:
	d3 = 0
	pL = m.G52
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	Fn1817(m, pM, d3, d3)
	a = m.M
	k7 = d3
	k8 = kz
	goto bE
do:
	pP = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[66])))
	pQ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	kB = *(*int32)(unsafe.Add(a, uint32(pQ)+72))
	if kB == 0 {
		goto eU
	}
	pR = m.T0[kB].(func(*base.Module, int32, int32) int32)(m, ak, kA)
	a = m.M
	K = pR
eV:
	if K != 0 {
		goto eW
	}
	kC = 0
	n = kC
	o = kC
	p = b9
	q = d4
	r = y
	s = ak
	goto b
eU:
	pS = m.Env.PyObject_GetAttr(m, ak, kA)
	a = m.M
	K = pS
	goto eV
eW:
	kD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < kD {
		goto bF
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = kE
	if kE != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bF:
	kF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < kF {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = kF + 1
eX:
	pT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pU = m.G22
	if pT == pU {
		goto eY
	}
	cc = 0
	aW = l1
	cK = -2147483648
	cL = ap
U:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cc
	be = Fn1776(m, aW, cL, cK)
	a = m.M
	Fn1760(m, cc)
	a = m.M
	kK = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < kK {
		goto bG
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = kL
	if kL != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bG:
	if be != 0 {
		goto eZ
	}
	kM = 0
	d9 = kM
	ea = K
	eb = 575
	ec = kM
	goto F
eY:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	kG = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < kG {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = kG + 1
e0:
	kH = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < kH {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = kH + 1
e1:
	d5 = 1
	d6 = b + 16
	kI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < kI {
		cc = cb
		aW = ca
		cK = d5
		cL = d6
		goto U
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = kJ
	if kJ != 0 {
		cc = cb
		aW = ca
		cK = d5
		cL = d6
		goto U
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	cc = cb
	aW = ca
	cK = d5
	cL = d6
	goto U
eZ:
	pV = *(*int32)(unsafe.Add(a, uint32(K)+4))
	pW = m.G22
	if pV == pW {
		goto e2
	}
	kR = -2147483647
	kS = 0
	bf = K
	kT = aq
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	pX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = pX
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = kS
	pY = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[69])))
	if aX == 0 {
		k2 = bf
		k3 = be
		goto e4
	}
	kU = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < kU {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = kU + 1
e5:
	pZ = m.Env.PyObject_Vectorcall(m, bf, kT, kR, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = pZ
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn1760(m, p0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	kV = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < kV {
		goto bH
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = kW
	if kW != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bH:
	kX = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < kX {
		goto bI
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = kY
	if kY != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bI:
	kZ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < kZ {
		goto bJ
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = k0
	if k0 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bJ:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cd != 0 {
		goto e6
	}
	k1 = 0
	k2 = k1
	k3 = k1
e4:
	k4 = 0
	n = k4
	o = k2
	p = b9
	q = k4
	r = y
	s = k3
	goto b
e2:
	cM = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cM
	d7 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	kN = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < kN {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = kN + 1
e7:
	kO = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < kO {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = kO + 1
e8:
	kP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kP {
		goto bK
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kQ
	if kQ != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bK:
	kR = 2
	kS = cM
	bf = d7
	kT = b + 16
	goto e3
e6:
	p1 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[84])))
	p2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k6 = *(*int32)(unsafe.Add(a, uint32(p2)+72))
	if k6 == 0 {
		goto e9
	}
	p3 = m.T0[k6].(func(*base.Module, int32, int32) int32)(m, d, k5)
	a = m.M
	aY = p3
fa:
	if aY != 0 {
		goto eS
	}
	k7 = 0
	k8 = b9
	goto bE
e9:
	p4 = m.Env.PyObject_GetAttr(m, d, k5)
	a = m.M
	aY = p4
	goto fa
eT:
	ld = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ld {
		goto bL
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = le
	if le != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bL:
	lf = *(*int32)(unsafe.Add(a, uint32(cd)))
	if !(lf <= 1073741823) {
		l = y
		goto c
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = lg
	if lg != 0 {
		l = y
		goto c
	}
	aZ = cd
	a0 = y
	goto g
aw:
	if lj == 0 {
		v = g
		w = e
		c = l
		x = h
		goto h
	}
	p6 = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[85])))
	p7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ll = *(*int32)(unsafe.Add(a, uint32(p7)+72))
	if ll == 0 {
		goto fb
	}
	p8 = m.T0[ll].(func(*base.Module, int32, int32) int32)(m, e, lk)
	a = m.M
	cN = p8
fc:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cN
	d8 = 578
	if cN == 0 {
		i = f
		j = d8
		k = l
		goto a
	}
	E = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if E == 0 {
		i = f
		j = d8
		k = l
		goto a
	}
	lm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < lm {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = lm + 1
fd:
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = cN
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	ln = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ln <= cO {
		goto bM
	}
	if cO <= ln>>1 {
		goto bM
	}
	lo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < lo {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = lo + 1
fe:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = cO + 1
	qa = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(qa+cO<<2))) = E
	goto au
fb:
	p9 = m.Env.PyObject_GetAttr(m, e, lk)
	a = m.M
	cN = p9
	goto fc
bM:
	qb = m.Env.PyList_Append(m, t, E)
	a = m.M
	if qb != -1 {
		goto au
	}
	lp = f
	lq = E
	lr = d8
	ls = l
	goto av
}
func Fn2883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var pC, b, hy, hz, pD, fL, pE, cr, hA, hB, pF, pG, pH, hC, ah, pI int32
	var pJ, fM, fN, hD, hE, hF, hG, cs, bA, hH, hI, hJ, e, hK, hL, hM int32
	var hN, ct, av, pK, pL, pM, pN, pO, hO, hP, hQ, pP, pQ, hR, pR, pS int32
	var pT, q, pU, cu, pV, pW, fO, pX, pY, pZ, hS, ai, p0, p1, p2, p3 int32
	var p4, fP, hT, hU, hV, p5, cv, hW, hX, hY, hZ, p6, fQ, p7, cw, h0 int32
	var h1, p8, p9, qa, h2, aj, qb, h3, qc, h4, qd, qe, ak, D, h5, h6 int32
	var qf, qg, fR, fS, h7, h8, h9, ia, cx, bB, ib, ic, id, cy, ie, ig int32
	var ih, ii, ij, qh, qi, bC, ik, il, im, in, io, qj, qk, ip, E, iq int32
	var ir, cz, is, it, ql, qm, qn, qo, iu, iv, iw, qp, qq, ix, qr, qs int32
	var qt, r, qu, cA, qv, qw, fT, qx, qy, qz, iy, al, qA, qB, qC, qD int32
	var qE, fU, iz, iA, iB, qF, cB, iC, iD, iE, iF, qG, qH, iG, s, iH int32
	var iI, cC, iJ, iK, iL, iM, qI, qJ, iN, F, iO, iP, cD, iQ, iR, qK int32
	var qL, qM, qN, iS, iT, iU, iV, qO, qP, qQ, aH, iW, i, dP, iX, qR int32
	var qS, fV, t, iY, iZ, dQ, qT, i0, dR, qU, qV, G, i1, i2, bD, i3 int32
	var qW, qX, qY, aw, i4, i5, i6, qZ, q0, bE, i7, i8, am, fW, i9, ja int32
	var q1, jb, q2, jc, q3, q4, H, jd, je, jf, q5, q6, jg, u, jh, fX int32
	var ji, jj, jk, cE, q7, dS, q8, q9, fY, jl, fZ, jm, jn, jo, jp, jq int32
	var ra, rb, jr, rc, rd, re, aI, rf, f0, js, jt, ju, jv, jw, jx, rg int32
	var rh, jy, ri, jz, jA, rj, jB, rk, rl, jC, rm, rn, ro, h, rp, jD int32
	var jE, rq, jF, rr, jG, rs, rt, jH, ru, jI, rv, rw, I, jJ, jK, rx int32
	var ry, jL, f, jM, f1, jN, jO, jP, cF, jQ, jR, jS, jT, dT, rz, rA int32
	var z, dU, dV, dW, dX, jU, jV, jW, jX, jY, jZ, j0, bF, rB, rC, rD int32
	var ax, j1, j2, j3, rE, rF, bG, j4, j5, j6, j7, j8, j9, ka, kb, cG int32
	var kc, kd, P, cH, ke, kf, rG, kg, rH, kh, rI, rJ, J, ki, kj, kk int32
	var kl, km, kn, ko, rK, rL, kp, l, kq, f2, kr, ks, kt, cI, rM, dY int32
	var rN, rO, ku, kv, f3, kw, rP, rQ, rR, kx, dZ, d0, ky, kz, rS, rT int32
	var rU, kA, ay, aJ, aK, aL, aM, rV, rW, az, bH, bI, bJ, bK, bL, bM int32
	var kB, rX, kC, rY, kD, rZ, r0, an, f4, kE, kF, r1, r2, f5, f6, kG int32
	var kH, kI, kJ, f7, kK, cJ, kL, aN, kM, kN, r3, kO, f8, kP, kQ, f9 int32
	var kR, kS, kT, kU, ga, gb, gc, gd, ge, gf, gg, gh, kV, kW, kX, kY int32
	var kZ, k0, k1, k2, k3, r4, r5, r6, d1, d2, d3, cK, aO, k4, k5, k6 int32
	var aA, cL, cM, cN, bN, cO, cP, cQ, cR, cS, cT, gi, Q, k7, k8, k9 int32
	var la, lb, lc, ld, le, lf, ao, lg, lh, r7, li, r8, r9, lj, A, lk int32
	var ll, lm, sa, sb, ln, lo, lp, lq, lr, d4, ls, sc, lt, sd, gj, d5 int32
	var d6, d7, lu, d8, cU, g, lv, lw, ap, c, d, se, sf, lx, sg, gk int32
	var ly, gl, lz, lA, gm, gn, lB, lC, sh, si, sj, lD, lE, sk, lF, sl int32
	var lG, sm, sn, K, gp, gq, so, sp, sq, sr, lH, lI, d9, lJ, lK, lL int32
	var ss, lM, st, lN, su, sv, L, lO, ea, sw, sx, bO, lP, gr, lQ, lR int32
	var lS, lT, lU, sy, sz, sA, sB, aB, sC, lV, sD, lW, sE, sF, R, lX int32
	var lY, lZ, sG, sH, bP, aq, sI, sJ, gs, gt, l4, l5, l6, l7, eb, bQ int32
	var l8, l9, ma, sK, aP, mb, ec, mc, md, me, mf, mg, mh, mi, mj, j int32
	var ed, mk, sL, sM, ml, mm, ee, mn, sN, mo, gu, mp, mq, cV, sO, sP int32
	var sQ, sR, gv, mr, ms, mt, sS, sT, sU, ef, mu, gw, mv, mw, mx, gx int32
	var cW, cX, my, mz, B, mA, mB, sV, gy, aC, cY, mC, sW, sX, mD, mE int32
	var mF, mG, mH, v, C, mI, mJ, mK, mL, mM, sY, gz, sZ, cZ, mN, mO int32
	var s0, s1, s2, mP, ar, s3, mQ, s4, mR, s5, s6, w, eg, mS, mT, s7 int32
	var mU, eh, s8, s9, ta, mV, S, tb, ei, mW, ej, tc, td, te, mX, as int32
	var tf, ek, tg, th, ti, mY, aD, el, tj, tk, tl, tm, mZ, m0, em, tn int32
	var to, tp, gA, gB, gC, m1, aQ, m2, m3, m4, m5, m6, m7, m8, tq, gD int32
	var tr, c0, m9, na, ts, tt, tu, nb, aR, tv, tw, gE, gF, nc, nd, ne int32
	var nf, bR, ng, nh, aS, tx, aT, ni, en, nj, nk, nl, nm, nn, no, np int32
	var nq, nr, ns, eo, nt, nu, nv, nw, nx, ny, n, o, ty, nz, tz, nA int32
	var tA, tB, x, nB, tC, tD, nC, nD, nE, nF, nG, ep, nH, nI, nJ, nK int32
	var nL, gG, tE, nM, aE, tF, eq, er, gH, es, nN, et, y, c1, k, at int32
	var N, tG, tH, nO, tI, gI, nP, gJ, nQ, nR, gK, gL, nS, nT, tJ, tK int32
	var tL, aF, nU, nV, tM, nW, tN, nX, tO, tP, bS, nY, nZ, tQ, n0, tR int32
	var n1, tS, n2, tT, tU, bT, bU, tV, tW, eu, n3, n4, n5, n6, n7, n8 int32
	var aU, n9, c2, oa, ob, c3, ev, bV, oc, od, oe, tX, tY, ew, of, og int32
	var aG, oh, oi, oj, ok, ol, om, on, oo, op, oq, or, gM, ex, ey, ez int32
	var eA, eB, eC, eD, eE, eF, eG, eH, eI, gN, os, ot, ou, ov, ow, ox int32
	var oy, oz, oA, oB, oC, oD, oE, oF, oG, oH, bW, bX, bY, bZ, b0, oI int32
	var eJ, eK, eL, eM, eN, eO, oJ, oK, oL, oM, c4, oN, oO, oP, tZ, oQ int32
	var oR, t0, t1, t2, oS, c5, O, c6, c7, c8, c9, da, db, dc, dd, gO int32
	var oT, oU, eP, eQ, eR, eS, eT, oV, eU, eV, b1, eW, eX, eY, eZ, oW int32
	var oX, oY, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr int32
	var ds, dt, du, dv, p, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ int32
	var g0, g1, g2, dw, g3, g4, oZ, o0, g5, g6, g7, g8, g9, ha, hb, hc int32
	var hd, he, hf, hg, hh, hi, hj, dx, o1, o2, e0, e1, e2, e3, e4, e5 int32
	var e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, o3, o4, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, o5, o6, dy int32
	var dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, fh, fi int32
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, o7, o8, fw int32
	var fx, fy, fz, fA, fB, fC, fD, fE, bb, fF, fG, fH, fI, o9, pa, dN int32
	var dO, ci, cj, ck, cl, cm, cn, co, cp, cq, pb, pc, au, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, pd, hk, hl, hm, hn, ho int32
	var hp, hq, hr, hs, ht, hu, hv, hw, hx, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, pe, pf, fJ, bp, bq, br, fK, bs, bt int32
	var bu, bv, bw, bx, by, bz, pg, ph, pi, pj, pk, pl, pm, pn, po, pp int32
	var pq, pr, ps, pt, pu, pv, pw, px, py, pz, pA, pB int32
	_, _, _ = sR, sU, t2
	pC = m.G0
	b = pC - 96
	m.G0 = b
	hy = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hy {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = hy + 1
cd:
	hz = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[86])))
	fL = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[87])))
	pE = *(*int32)(unsafe.Add(a, uint32(fL)+12))
	cr = m.Env.X_PyDict_GetItem_KnownHash(m, pD, fL, pE)
	a = m.M
	if cr == 0 {
		goto ce
	}
	hA = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < hA {
		ah = cr
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = hA + 1
	ah = cr
an:
	pI = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	pJ = m.G22
	if pI == pJ {
		goto cf
	}
	cs = ah
	bA = 0
	hH = b + 68
	hI = -2147483648
cg:
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hJ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bA
	e = Fn2447(m, cs, hH, hI)
	a = m.M
	if bA == hJ {
		goto D
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hK {
		goto D
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hL
	if hL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
D:
	hM = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < hM {
		goto ao
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = hN
	if hN != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
ao:
	ct = 0
	if e == ct {
		pc = ct
		goto ap
	}
	av = 0
	pK = m.Env.PyObject_IsInstance(m, l2, e)
	a = m.M
	switch pK + 1 {
	case 0:
		bc = b
		bd = l1
		be = av
		bf = av
		bg = av
		bh = e
		bi = ct
		bj = 2414
		bk = av
		bl = av
		bm = av
		bn = av
		bo = av
		goto c
	case 1:
		goto ch
	default:
	}
	pL = m.G12
	if l3 == pL {
		goto aq
	}
	pM = m.G11
	if l3 == pM {
		goto aq
	}
	pN = m.G5
	if l3 != pN {
		goto ci
	}
aq:
	pO = m.G12
	lg = base.B2i32(l3 == pO)
cj:
	lh = 0
	if lg != 0 {
		goto ck
	}
	n = lh
	o = 0
a:
	ty = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[88])))
	tz = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	nA = *(*int32)(unsafe.Add(a, uint32(tz)+72))
	if nA == 0 {
		goto cl
	}
	tA = m.T0[nA].(func(*base.Module, int32, int32) int32)(m, l2, nz)
	a = m.M
	x = tA
cm:
	if x != 0 {
		goto cn
	}
	bW = n
	bX = o
	bY = 0
	bZ = 2439
f:
	b0 = 0
	bc = b
	bd = l1
	be = b0
	bf = bW
	bg = bX
	bh = e
	bi = bY
	bj = bZ
	bk = b0
	bl = b0
	bm = b0
	bn = b0
	bo = b0
c:
	pd = m.G1
	Fn2460(m, pd+38170, bj, pd+2690)
	a = m.M
	hk = bc
	hl = bd
	hm = be
	hn = 0
	ho = bf
	hp = bg
	hq = bh
	hr = bi
	hs = bk
	ht = bl
	hu = bm
	hv = bn
	hw = bo
co:
	hx = 0
	if hq == hx {
		fJ = hk
		bp = hx
		bq = hl
		br = hm
		fK = hn
		bs = ho
		bt = hp
		bu = hr
		bv = hs
		bw = ht
		bx = hu
		by = hv
		bz = hw
		goto E
	}
	T = hk
	U = hx
	V = hl
	W = hm
	X = hn
	Y = ho
	Z = hp
	aa = hq
	ab = hr
	ac = hs
	ad = ht
	ae = hu
	af = hv
	ag = hw
b:
	pe = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < pe {
		fJ = T
		bp = U
		bq = V
		br = W
		fK = X
		bs = Y
		bt = Z
		bu = ab
		bv = ac
		bw = ad
		bx = ae
		by = af
		bz = ag
		goto E
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = pf
	if pf != 0 {
		fJ = T
		bp = U
		bq = V
		br = W
		fK = X
		bs = Y
		bt = Z
		bu = ab
		bv = ac
		bw = ad
		bx = ae
		by = af
		bz = ag
		goto E
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	fJ = T
	bp = U
	bq = V
	br = W
	fK = X
	bs = Y
	bt = Z
	bu = ab
	bv = ac
	bw = ad
	bx = ae
	by = af
	bz = ag
E:
	if bt == 0 {
		goto F
	}
	pg = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < pg {
		goto F
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ph
	if ph != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
F:
	if bs == 0 {
		goto G
	}
	pi = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < pi {
		goto G
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = pj
	if pj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
G:
	if br == 0 {
		goto H
	}
	pk = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < pk {
		goto H
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = pl
	if pl != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
H:
	if bz == 0 {
		goto I
	}
	pm = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < pm {
		goto I
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = pn
	if pn != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
I:
	if by == 0 {
		goto J
	}
	po = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < po {
		goto J
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = pp
	if pp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
J:
	if bx == 0 {
		goto K
	}
	pq = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < pq {
		goto K
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = pr
	if pr != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
K:
	if bw == 0 {
		goto L
	}
	ps = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ps {
		goto L
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = pt
	if pt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
L:
	if bp == 0 {
		goto M
	}
	pu = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < pu {
		goto M
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = pv
	if pv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
M:
	if bv == 0 {
		goto N
	}
	pw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < pw {
		goto N
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = px
	if px != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
N:
	if bu == 0 {
		goto O
	}
	py = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < py {
		goto O
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = pz
	if pz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
O:
	if bq == 0 {
		goto P
	}
	pA = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < pA {
		goto P
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = pB
	if pB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
P:
	m.G0 = fJ + 96
	return fK
ap:
	au = 0
	bc = b
	bd = l1
	be = au
	bf = au
	bg = au
	bh = au
	bi = pc
	bj = 2412
	bk = au
	bl = au
	bm = au
	bn = au
	bo = au
	goto c
ar:
	pc = 0
	goto ap
ce:
	hB = m.Env.PyErr_Occurred(m)
	a = m.M
	if hB == 0 {
		goto cp
	}
	pF = m.G17
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	pH = m.Env.PyErr_GivenExceptionMatches(m, hB, pG)
	a = m.M
	if pH == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cp:
	hC = Fn2463(m, fL)
	a = m.M
	if hC == 0 {
		goto ar
	}
	ah = hC
	goto an
cf:
	fM = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < hD {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(fN))) = hD + 1
cq:
	hE = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < hE {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(fM))) = hE + 1
cr:
	hF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hF {
		goto as
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hG
	if hG != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
as:
	cs = fM
	bA = fN
	hH = b + 64
	hI = 1
	goto cg
d:
	pb = 0
	bc = b
	bd = l1
	be = cj
	bf = pb
	bg = pb
	bh = e
	bi = ck
	bj = cl
	bk = cm
	bl = cn
	bm = co
	bn = cp
	bo = cq
	goto c
g:
	ci = 0
	cj = ci
	ck = dN
	cl = dO
	cm = ci
	cn = ci
	co = ci
	cp = ci
	cq = ci
	goto d
l:
	if bb == 0 {
		goto Q
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < o9 {
		goto Q
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = pa
	if pa != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
Q:
	bc = fz
	bd = fx
	be = fA
	bf = fG
	bg = fF
	bh = fB
	bi = fC
	bj = fD
	bk = fI
	bl = fH
	bm = fy
	bn = fE
	bo = fw
	goto c
at:
	o7 = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < o7 {
		fw = fh
		fx = fi
		fy = fj
		fz = fk
		fA = fl
		fB = fn
		fC = fo
		fD = fp
		fE = fq
		bb = fr
		fF = fs
		fG = ft
		fH = fu
		fI = fv
		goto l
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = o8
	if o8 != 0 {
		fw = fh
		fx = fi
		fy = fj
		fz = fk
		fA = fl
		fB = fn
		fC = fo
		fD = fp
		fE = fq
		bb = fr
		fF = fs
		fG = ft
		fH = fu
		fI = fv
		goto l
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
	fw = fh
	fx = fi
	fy = fj
	fz = fk
	fA = fl
	fB = fn
	fC = fo
	fD = fp
	fE = fq
	bb = fr
	fF = fs
	fG = ft
	fH = fu
	fI = fv
	goto l
m:
	if dD == 0 {
		fw = dy
		fx = dz
		fy = dA
		fz = dB
		fA = dC
		fB = dE
		fC = dF
		fD = dG
		fE = dH
		bb = dI
		fF = dJ
		fG = dK
		fH = dL
		fI = dM
		goto l
	}
	fh = dy
	fi = dz
	fj = dA
	fk = dB
	fl = dC
	fm = dD
	fn = dE
	fo = dF
	fp = dG
	fq = dH
	fr = dI
	fs = dJ
	ft = dK
	fu = dL
	fv = dM
	goto at
h:
	o5 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < o5 {
		dy = aV
		dz = aW
		dA = aX
		dB = aY
		dC = a0
		dD = a1
		dE = a2
		dF = a3
		dG = a4
		dH = a5
		dI = a6
		dJ = a7
		dK = a8
		dL = a9
		dM = ba
		goto m
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = o6
	if o6 != 0 {
		dy = aV
		dz = aW
		dA = aX
		dB = aY
		dC = a0
		dD = a1
		dE = a2
		dF = a3
		dG = a4
		dH = a5
		dI = a6
		dJ = a7
		dK = a8
		dL = a9
		dM = ba
		goto m
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	dy = aV
	dz = aW
	dA = aX
	dB = aY
	dC = a0
	dD = a1
	dE = a2
	dF = a3
	dG = a4
	dH = a5
	dI = a6
	dJ = a7
	dK = a8
	dL = a9
	dM = ba
	goto m
i:
	if b6 == 0 {
		dy = b2
		dz = b3
		dA = b4
		dB = b5
		dC = b7
		dD = b8
		dE = b9
		dF = ca
		dG = cb
		dH = cc
		dI = cd
		dJ = ce
		dK = cf
		dL = cg
		dM = ch
		goto m
	}
	aV = b2
	aW = b3
	aX = b4
	aY = b5
	aZ = b6
	a0 = b7
	a1 = b8
	a2 = b9
	a3 = ca
	a4 = cb
	a5 = cc
	a6 = cd
	a7 = ce
	a8 = cf
	a9 = cg
	ba = ch
	goto h
au:
	o3 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < o3 {
		b2 = e0
		b3 = e1
		b4 = e2
		b5 = e4
		b6 = e5
		b7 = e6
		b8 = e7
		b9 = e8
		ca = e9
		cb = fa
		cc = fb
		cd = fc
		ce = fd
		cf = fe
		cg = ff
		ch = fg
		goto i
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = o4
	if o4 != 0 {
		b2 = e0
		b3 = e1
		b4 = e2
		b5 = e4
		b6 = e5
		b7 = e6
		b8 = e7
		b9 = e8
		ca = e9
		cb = fa
		cc = fb
		cd = fc
		ce = fd
		cf = fe
		cg = ff
		ch = fg
		goto i
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
	b2 = e0
	b3 = e1
	b4 = e2
	b5 = e4
	b6 = e5
	b7 = e6
	b8 = e7
	b9 = e8
	ca = e9
	cb = fa
	cc = fb
	cd = fc
	ce = fd
	cf = fe
	cg = ff
	ch = fg
	goto i
av:
	if dx == 0 {
		goto R
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < o1 {
		goto R
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = o2
	if o2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
R:
	if g8 == 0 {
		b2 = g5
		b3 = g6
		b4 = g7
		b5 = b
		b6 = g9
		b7 = ha
		b8 = hb
		b9 = e
		ca = hc
		cb = hd
		cc = he
		cd = hf
		ce = hg
		cf = hh
		cg = hi
		ch = hj
		goto i
	}
	e0 = g5
	e1 = g6
	e2 = g7
	e3 = g8
	e4 = b
	e5 = g9
	e6 = ha
	e7 = hb
	e8 = e
	e9 = hc
	fa = hd
	fb = he
	fc = hf
	fd = hg
	fe = hh
	ff = hi
	fg = hj
	goto au
S:
	oZ = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < oZ {
		goto aw
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = o0
	if o0 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
aw:
	g5 = gZ
	g6 = gR
	g7 = gY
	g8 = gP
	g9 = gQ
	ha = gS
	hb = gT
	hc = g3
	hd = gV
	he = gU
	hf = g0
	hg = g1
	hh = g2
	hi = gX
	hj = gW
	dx = g4
	goto av
n:
	p = 0
	if du == p {
		g5 = p
		g6 = l1
		g7 = p
		g8 = dn
		g9 = do
		ha = p
		hb = dp
		hc = p
		hd = dq
		he = p
		hf = dr
		hg = ds
		hh = dt
		hi = p
		hj = p
		dx = dv
		goto av
	}
	gP = dn
	gQ = do
	gR = l1
	gS = p
	gT = dp
	gU = p
	gV = dq
	gW = p
	gX = p
	gY = p
	gZ = p
	g0 = dr
	g1 = ds
	g2 = dt
	dw = du
	g3 = p
	g4 = dv
	goto S
j:
	dn = de
	do = df
	dp = dg
	dq = dj
	dr = dk
	ds = di
	dt = dh
	du = dl
	dv = dm
	goto n
o:
	oW = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < oW {
		goto ax
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = oX
	if oX != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
ax:
	oY = 0
	de = eU
	df = eV
	dg = oY
	dh = eW
	di = eX
	dj = eY
	dk = 0
	dl = eZ
	dm = oY
	goto j
p:
	oV = 0
	eU = oV
	eV = oV
	b1 = eP
	eW = eQ
	eX = eR
	eY = eS
	eZ = eT
	goto o
T:
	gO = 0
	oT = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < oT {
		de = c6
		df = c7
		dg = c9
		dh = da
		di = db
		dj = dc
		dk = gO
		dl = g
		dm = dd
		goto j
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = oU
	if oU != 0 {
		de = c6
		df = c7
		dg = c9
		dh = da
		di = db
		dj = dc
		dk = gO
		dl = g
		dm = dd
		goto j
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	de = c6
	df = c7
	dg = c9
	dh = da
	di = db
	dj = dc
	dk = gO
	dl = g
	dm = dd
	goto j
ay:
	oO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < oO {
		goto az
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = oP
	if oP != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
az:
	tZ = Fn2678(m)
	a = m.M
	if tZ != 0 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = oN
	oQ = m.G1
	if aC != 0 {
		goto ct
	}
	oR = 21106
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = oQ + oR
	t0 = m.G26
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)))
	t2 = m.Env.PyErr_Format(m, t1, oQ+41674, b+32)
	a = m.M
cs:
	oS = 2421
	c5 = 0
	if aC != 0 {
		c6 = c5
		c7 = c5
		c8 = aC
		c9 = c5
		da = c
		db = d
		dc = oS
		dd = c5
		goto T
	}
	O = 0
	gP = O
	gQ = O
	gR = l1
	gS = O
	gT = c5
	gU = O
	gV = oS
	gW = O
	gX = O
	gY = O
	gZ = O
	g0 = O
	g1 = d
	g2 = c
	dw = g
	g3 = O
	g4 = O
	goto S
aA:
	c4 = 0
	dn = c4
	do = c4
	dp = c4
	dq = 2422
	dr = c4
	ds = v
	dt = C
	du = g
	dv = c4
	goto n
aB:
	oM = 0
	dn = w
	do = oM
	dp = oJ
	dq = oK
	dr = oL
	ds = v
	dt = C
	du = g
	dv = oM
	goto n
aC:
	oJ = 0
	oK = 2423
	oL = mU
	goto aB
q:
	c6 = eJ
	c7 = eK
	c8 = eL
	c9 = eM
	da = C
	db = v
	dc = eN
	dd = eO
	goto T
aD:
	oI = 0
	eJ = w
	eK = oI
	eL = S
	eM = oI
	eN = mW
	eO = ei
	goto q
aE:
	eJ = w
	eK = as
	eL = S
	eM = 0
	eN = 2424
	eO = ei
	goto q
aF:
	oJ = 0
	oK = 2428
	oL = aQ
	goto aB
aG:
	oH = 0
	gP = os
	gQ = ot
	gR = ou
	gS = ov
	gT = oH
	gU = ow
	gV = ox
	gW = oy
	gX = oz
	gY = oA
	gZ = oB
	g0 = oH
	g1 = oC
	g2 = oD
	dw = oE
	g3 = oF
	g4 = oG
	goto S
r:
	gN = 0
	os = gN
	ot = gN
	ou = ex
	ov = ey
	ow = ez
	ox = eA
	oy = eB
	oz = eC
	oA = eD
	oB = eE
	oC = eF
	oD = eG
	oE = eH
	oF = eI
	oG = gN
	goto aG
aH:
	gM = 0
	ex = oj
	ey = ok
	ez = ol
	eA = om
	eB = gM
	eC = gM
	eD = on
	eE = oo
	eF = op
	eG = oq
	eH = or
	eI = gM
	goto r
ch:
	hQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pP = m.G10
	pQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[89])))
	if hQ == pP {
		goto cv
	}
	pR = m.G38
	if hQ != pR {
		goto cw
	}
cv:
	pS = Fn2446(m, l1, hR)
	a = m.M
	q = pS
cx:
	if q != 0 {
		goto cy
	}
	dN = ct
	dO = 2446
	goto g
ci:
	hO = 0
	hP = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if hO <= hP {
		lg = hP
		goto cj
	}
	dN = hO
	dO = 2416
	goto g
cw:
	pT = m.Env.PyObject_GetItem(m, l1, hR)
	a = m.M
	q = pT
	goto cx
cy:
	pU = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[90])))
	pV = m.G5
	if cu != pV {
		goto cz
	}
	pW = m.G5
	if q != pW {
		goto s
	}
	cv = 1
t:
	hW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hW {
		goto aI
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hX
	if hX != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aI:
	if cv == 0 {
		goto cA
	}
	hY = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hY {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = hY + 1
cB:
	hZ = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[86])))
	fQ = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[91])))
	p7 = *(*int32)(unsafe.Add(a, uint32(fQ)+12))
	cw = m.Env.X_PyDict_GetItem_KnownHash(m, p6, fQ, p7)
	a = m.M
	if cw == 0 {
		goto cC
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < h0 {
		aj = cw
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = h0 + 1
	aj = cw
aJ:
	qb = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[92])))
	qc = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(qc)+72))
	if h4 == 0 {
		goto cD
	}
	qd = m.T0[h4].(func(*base.Module, int32, int32) int32)(m, aj, h3)
	a = m.M
	ak = qd
cE:
	if ak != 0 {
		goto cF
	}
	D = 0
	e0 = D
	e1 = l1
	e2 = D
	e3 = aj
	e4 = b
	e5 = D
	e6 = D
	e7 = l1
	e8 = e
	e9 = D
	fa = 2448
	fb = D
	fc = D
	fd = D
	fe = D
	ff = D
	fg = D
	goto au
aK:
	ao = 0
	aV = ao
	aW = l1
	aX = ao
	aY = b
	aZ = lc
	a0 = ao
	a1 = ld
	a2 = e
	a3 = ao
	a4 = le
	a5 = ao
	a6 = lf
	a7 = ao
	a8 = ao
	a9 = ao
	ba = ao
	goto h
aL:
	lc = k9
	ld = 0
	le = la
	lf = lb
	goto aK
aM:
	k9 = k7
	la = k8
	lb = 0
	goto aL
cG:
	p5 = m.Env.PyUnicode_Equal(m, q, cu)
	a = m.M
	cv = base.B2i32(p5 != 0)
	goto t
s:
	hS = 2446
	ai = m.Env.PyObject_RichCompare(m, q, cu, int32(2))
	a = m.M
	if ai == 0 {
		k7 = q
		k8 = hS
		goto aM
	}
	p0 = m.G12
	if ai == p0 {
		goto aN
	}
	p1 = m.G11
	if ai == p1 {
		goto aN
	}
	p2 = m.G5
	if ai != p2 {
		goto cH
	}
aN:
	p3 = m.G12
	fP = base.B2i32(ai == p3)
cI:
	hT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hT {
		goto aO
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hU
	if hU != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aO:
	hV = 0
	if hV <= fP {
		cv = fP
		goto t
	}
	k9 = q
	la = hS
	lb = hV
	goto aL
cz:
	fO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	pX = m.G23
	if fO == pX {
		goto s
	}
	pY = m.G24
	if fO != pY {
		goto cJ
	}
	if q != cu {
		goto s
	}
	cv = 1
	goto t
cJ:
	pZ = m.G25
	if fO != pZ {
		goto s
	}
	if q != cu {
		goto cG
	}
	cv = 1
	goto t
cH:
	p4 = m.Env.PyObject_IsTrue(m, ai)
	a = m.M
	fP = p4
	goto cI
U:
	Q = 0
	fh = Q
	fi = l1
	fj = Q
	fk = b
	fl = Q
	fm = l1
	fn = e
	fo = Q
	fp = 2448
	fq = Q
	fr = Q
	fs = Q
	ft = Q
	fu = Q
	fv = Q
	goto at
k:
	*(*int32)(unsafe.Add(a, uint32(bN))) = cN + 1
	gi = 0
	T = b
	U = cL
	V = cM
	W = gi
	X = bN
	Y = gi
	Z = gi
	aa = e
	ab = cO
	ac = cP
	ad = cQ
	ae = cR
	af = cS
	ag = cT
	goto b
aP:
	aA = 0
	T = b
	U = aA
	V = l1
	W = aA
	X = l1
	Y = aA
	Z = aA
	aa = e
	ab = aA
	ac = aA
	ad = aA
	ae = aA
	af = k5
	ag = k6
	goto b
aQ:
	aO = 0
	k4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k4 < 1073741824 {
		cL = aO
		cM = l1
		cN = k4
		bN = l1
		cO = aO
		cP = aO
		cQ = aO
		cR = aO
		cS = aO
		cT = E
		goto k
	}
	k5 = aO
	k6 = E
	goto aP
u:
	cK = 0
	cj = cK
	ck = d1
	cl = d2
	cm = cK
	cn = cK
	co = cK
	cp = cK
	cq = d3
	goto d
aR:
	if k2 == 0 {
		goto aQ
	}
	k3 = 0
	r4 = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[93])))
	r6 = m.Env.PyObject_SetItem(m, l1, r5, E)
	a = m.M
	if k3 <= r6 {
		goto aQ
	}
	d1 = k3
	d2 = 2451
	d3 = E
	goto u
cA:
	iw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	qp = m.G10
	qq = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[89])))
	if iw == qp {
		goto cK
	}
	qr = m.G38
	if iw != qr {
		goto cL
	}
cK:
	qs = Fn2446(m, l1, ix)
	a = m.M
	r = qs
cM:
	if r == 0 {
		k1 = ct
		goto aS
	}
	qu = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[94])))
	qv = m.G5
	if cA != qv {
		goto cN
	}
	qw = m.G5
	if r != qw {
		goto v
	}
	cB = 1
w:
	iC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iC {
		goto aT
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iD
	if iD != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aT:
	if cB != 0 {
		goto cO
	}
	i = 0
V:
	dP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < dP {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = dP + 1
	if dP == 1073741823 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = dP + 2
aU:
	iX = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qR
	qS = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1
	fV = 0
	t = m.Env.PyObject_VectorcallMethod(m, qS, b+64, int32(-2147483646), fV)
	a = m.M
	iY = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < iY {
		goto aV
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = iZ
	if iZ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aV:
	if t != 0 {
		goto cP
	}
	dQ = 0
	js = dQ
	jt = 2462
	ju = dQ
	jv = dQ
	jw = dQ
cQ:
	cj = fV
	ck = js
	cl = jt
	cm = ju
	cn = jv
	co = jw
	cp = l1
	cq = i
	goto d
cC:
	h1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h1 == 0 {
		goto cR
	}
	p8 = m.G17
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	qa = m.Env.PyErr_GivenExceptionMatches(m, h1, p9)
	a = m.M
	if qa == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cR:
	h2 = Fn2463(m, fQ)
	a = m.M
	if h2 == 0 {
		goto U
	}
	aj = h2
	goto aJ
cD:
	qe = m.Env.PyObject_GetAttr(m, aj, h3)
	a = m.M
	ak = qe
	goto cE
cF:
	h5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < h5 {
		goto aW
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = h6
	if h6 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aW:
	qf = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	qg = m.G22
	if qf == qg {
		goto cS
	}
	cx = ak
	bB = 0
	ib = b + 68
	ic = -2147483648
cT:
	id = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = id
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bB
	cy = Fn2447(m, cx, ib, ic)
	a = m.M
	if bB == id {
		goto W
	}
	ie = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ie {
		goto W
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ig
	if ig != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
W:
	ih = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < ih {
		goto aX
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = ii
	if ii != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
aX:
	if cy == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cy
	ij = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qh
	qi = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1
	bC = m.Env.PyObject_VectorcallMethod(m, qi, b+64, int32(-2147483645), int32(0))
	a = m.M
	ik = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ik {
		goto aY
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = il
	if il != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aY:
	im = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < im {
		goto aZ
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = in
	if in != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
aZ:
	if bC != 0 {
		goto cU
	}
	dN = 0
	dO = 2448
	goto g
cS:
	fR = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	fS = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	h7 = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < h7 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = h7 + 1
cV:
	h8 = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < h8 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(fR))) = h8 + 1
cW:
	h9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < h9 {
		goto a0
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ia
	if ia != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
a0:
	cx = fR
	bB = fS
	ib = b + 64
	ic = 1
	goto cT
cU:
	io = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < io {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = io + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bC
	qj = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0
	ip = 0
	E = m.Env.PyObject_VectorcallMethod(m, qk, b+64, int32(-2147483645), ip)
	a = m.M
	iq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iq {
		goto a1
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ir
	if ir != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
a1:
	if E == 0 {
		cz = 0
		cj = cz
		ck = ip
		cl = 2449
		cm = cz
		cn = cz
		co = cz
		cp = cz
		cq = bC
		goto d
	}
	is = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < is {
		goto a2
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = it
	if it != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
a2:
	ql = m.G12
	if E == ql {
		goto a3
	}
	qm = m.G11
	if E == qm {
		goto a3
	}
	qn = m.G5
	if E != qn {
		goto cY
	}
a3:
	qo = m.G12
	k2 = base.B2i32(E == qo)
	goto aR
cY:
	iu = 0
	iv = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if iu <= iv {
		k2 = iv
		goto aR
	}
	d1 = iu
	d2 = 2450
	d3 = E
	goto u
cL:
	qt = m.Env.PyObject_GetItem(m, l1, ix)
	a = m.M
	r = qt
	goto cM
aS:
	dN = k1
	dO = 2454
	goto g
cZ:
	qF = m.Env.PyUnicode_Equal(m, r, cA)
	a = m.M
	cB = base.B2i32(qF != 0)
	goto w
v:
	iy = 2454
	al = m.Env.PyObject_RichCompare(m, r, cA, int32(2))
	a = m.M
	if al == 0 {
		k7 = r
		k8 = iy
		goto aM
	}
	qA = m.G12
	if al == qA {
		goto a4
	}
	qB = m.G11
	if al == qB {
		goto a4
	}
	qC = m.G5
	if al != qC {
		goto c0
	}
a4:
	qD = m.G12
	fU = base.B2i32(al == qD)
c1:
	iz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iz {
		goto a5
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = iA
	if iA != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
a5:
	iB = 0
	if iB <= fU {
		cB = fU
		goto w
	}
	lc = r
	ld = iB
	le = iy
	lf = 0
	goto aK
cN:
	fT = *(*int32)(unsafe.Add(a, uint32(r)+4))
	qx = m.G23
	if fT == qx {
		goto v
	}
	qy = m.G24
	if fT != qy {
		goto c2
	}
	if r != cA {
		goto v
	}
	cB = 1
	goto w
c2:
	qz = m.G25
	if fT != qz {
		goto v
	}
	if r != cA {
		goto cZ
	}
	cB = 1
	goto w
c0:
	qE = m.Env.PyObject_IsTrue(m, al)
	a = m.M
	fU = qE
	goto c1
cO:
	iE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < iE {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = iE + 1
c3:
	iF = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qG
	qH = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1
	iG = 0
	s = m.Env.PyObject_VectorcallMethod(m, qH, b+64, int32(-2147483646), iG)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < iH {
		goto a6
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = iI
	if iI != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
a6:
	if s == 0 {
		k1 = iG
		goto aS
	}
	cC = *(*int32)(unsafe.Add(a, uint32(s)))
	if cC < 1073741824 {
		goto c4
	}
	iJ = m.G5
	if s == iJ {
		i = iJ
		goto V
	}
a7:
	iM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iM {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = iM + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	qI = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0
	iN = 0
	F = m.Env.PyObject_VectorcallMethod(m, qJ, b+64, int32(-2147483645), iN)
	a = m.M
	iO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iO {
		goto a8
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = iP
	if iP != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
a8:
	if F != 0 {
		goto c6
	}
	cD = 0
	cj = cD
	ck = iN
	cl = 2456
	cm = cD
	cn = cD
	co = cD
	cp = cD
	cq = s
	goto d
c4:
	*(*int32)(unsafe.Add(a, uint32(s))) = cC + 1
	if cC == 1073741823 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cC
	if cC != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	iK = m.G5
	if s == iK {
		i = iK
		goto V
	}
	goto a7
a9:
	iL = m.G5
	if s == iL {
		i = iL
		goto V
	}
	goto a7
c6:
	iQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iQ {
		goto ba
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iR
	if iR != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ba:
	qK = m.G12
	if F == qK {
		goto bb
	}
	qL = m.G11
	if F == qL {
		goto bb
	}
	qM = m.G5
	if F != qM {
		goto c7
	}
bb:
	qN = m.G12
	iU = base.B2i32(F == qN)
c8:
	if iU == 0 {
		goto bc
	}
	iV = 0
	qO = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[93])))
	qQ = m.Env.PyObject_SetItem(m, l1, qP, F)
	a = m.M
	if iV <= qQ {
		goto bc
	}
	d1 = iV
	d2 = 2458
	d3 = F
	goto u
c7:
	iS = 0
	iT = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if iS <= iT {
		iU = iT
		goto c8
	}
	d1 = iS
	d2 = 2457
	d3 = F
	goto u
bc:
	aH = 0
	iW = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= iW {
		k5 = aH
		k6 = F
		goto aP
	}
	cL = aH
	cM = l1
	cN = iW
	bN = l1
	cO = aH
	cP = aH
	cQ = aH
	cR = aH
	cS = aH
	cT = F
	goto k
bd:
	k0 = 0
	oj = kV
	ok = k0
	ol = l1
	om = kW
	on = kX
	oo = i
	op = kY
	oq = k0
	or = kZ
	goto aH
X:
	bc = b
	bd = ga
	be = gb
	bf = gc
	bg = 0
	bh = e
	bi = gd
	bj = ge
	bk = gf
	bl = gg
	bm = gh
	bn = l1
	bo = i
	goto c
be:
	ga = ay
	gb = kU
	gc = 0
	gd = aM
	ge = 2478
	gf = aJ
	gg = aK
	gh = aL
	goto X
c9:
	rX = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[98])))
	rY = *(*int32)(unsafe.Add(a, uint32(az)+4))
	kD = *(*int32)(unsafe.Add(a, uint32(rY)+72))
	if kD == 0 {
		goto da
	}
	rZ = m.T0[kD].(func(*base.Module, int32, int32) int32)(m, az, kC)
	a = m.M
	an = rZ
db:
	if an != 0 {
		goto dc
	}
	f4 = 0
	ex = ay
	ey = f4
	ez = l1
	eA = 2478
	eB = aJ
	eC = aK
	eD = aL
	eE = i
	eF = f4
	eG = f4
	eH = az
	eI = aM
	goto r
e:
	kB = 0
	ga = bH
	gb = kB
	gc = kB
	gd = bI
	ge = bJ
	gf = bK
	gg = bL
	gh = bM
	goto X
Y:
	rV = m.G1
	rW = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[99])))
	az = Fn2441(m, rW)
	a = m.M
	if az != 0 {
		goto c9
	}
	kU = fV
	goto be
Z:
	kz = 0
	rS = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[95])))
	rU = m.Env.PyObject_SetItem(m, G, rT, am)
	a = m.M
	kA = m.G5
	if rU < kz {
		goto dd
	}
	ay = G
	aJ = kA
	aK = am
	aL = t
	aM = 0
	goto Y
x:
	ky = 0
	ay = l1
	aJ = ky
	aK = ky
	aL = dZ
	aM = d0
	goto Y
de:
	ko = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ko {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ko + 1
df:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	rK = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	kp = 0
	l = m.Env.PyObject_VectorcallMethod(m, rL, b+64, int32(-2147483646), kp)
	a = m.M
	kq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kq {
		goto aa
	}
	f2 = kq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = f2
	if f2 != 0 {
		ks = f2
		goto dg
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	kr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kr {
		goto aa
	}
	ks = kr
dg:
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kt
	if kt != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aa:
	if l == 0 {
		bH = z
		bI = f
		bJ = ki
		bK = kp
		bL = P
		bM = h
		goto e
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l)))
	if cI < 1073741824 {
		goto dh
	}
	rM = m.G5
	if l == rM {
		goto ab
	}
	dY = 0
	T = b
	U = dY
	V = z
	W = dY
	X = l
	Y = dY
	Z = dY
	aa = e
	ab = f
	ac = l
	ad = P
	ae = h
	af = l1
	ag = i
	goto b
bf:
	bH = kj
	bI = kk
	bJ = kl
	bK = 0
	bL = km
	bM = kn
	goto e
di:
	kc = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < kc {
		goto bg
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = kd
	if kd != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bg:
	P = m.Env.PyNumber_Add(m, h, bG)
	a = m.M
	if P != 0 {
		goto dj
	}
	cH = 0
	ex = z
	ey = cH
	ez = l1
	eA = 2473
	eB = cH
	eC = cH
	eD = h
	eE = i
	eF = cH
	eG = cH
	eH = bG
	eI = f
	goto r
bh:
	cG = 0
	aV = i
	aW = j6
	aX = ka
	aY = b
	aZ = j5
	a0 = cG
	a1 = j7
	a2 = e
	a3 = j8
	a4 = j9
	a5 = l1
	a6 = kb
	a7 = cG
	a8 = cG
	a9 = cG
	ba = cG
	goto h
dk:
	jZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < jZ {
		goto bi
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = j0
	if j0 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
bi:
	bF = m.Env.PyObject_Repr(m, l2)
	a = m.M
	if bF != 0 {
		goto dl
	}
	bH = z
	bI = f
	bJ = 2473
	bK = dT
	bL = 0
	bM = h
	goto e
bj:
	cj = 0
	ck = jU
	cl = jV
	cm = jW
	cn = jX
	co = jY
	cp = l1
	cq = i
	goto d
y:
	jU = dU
	jV = dV
	jW = dW
	jX = 0
	jY = dX
	goto bj
dm:
	jx = 0
	rg = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[101])))
	jy = Fn2674(m, aI, rh)
	a = m.M
	ri = m.G5
	if jx <= jy {
		goto dn
	}
	kV = l1
	kW = 2469
	kX = ri
	kY = jx
	kZ = aI
	goto bd
cP:
	qT = m.G5
	if t == qT {
		goto do
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < i0 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i0 + 1
dp:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1
	qU = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[102])))
	G = m.Env.PyObject_VectorcallMethod(m, qV, b+64, int32(-2147483647), dR)
	a = m.M
	Fn2410(m, l1)
	a = m.M
	if G != 0 {
		goto dq
	}
	dU = dR
	dV = 2464
	dW = 0
	dX = t
	goto y
do:
	jq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ra = m.G10
	rb = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[89])))
	if jq == ra {
		goto dr
	}
	rc = m.G38
	if jq != rc {
		goto ds
	}
dr:
	rd = Fn2446(m, l1, jr)
	a = m.M
	aI = rd
dt:
	rf = m.G5
	if aI != 0 {
		goto dm
	}
	f0 = 0
	js = f0
	jt = 2469
	ju = f0
	jv = f0
	jw = rf
	goto cQ
dq:
	i1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < i1 {
		goto bk
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = i2
	if i2 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
bk:
	bD = m.Env.PyObject_Repr(m, l2)
	a = m.M
	if bD == 0 {
		i3 = 0
		bH = G
		bI = dR
		bJ = 2465
		bK = i3
		bL = i3
		bM = t
		goto e
	}
	qW = m.G5
	if bD != qW {
		aw = bD
		goto du
	}
	qX = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[103])))
	aw = qY
du:
	i4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < i4 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = i4 + 1
dv:
	i5 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < i5 {
		goto bl
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = i6
	if i6 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bl:
	qZ = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[104])))
	bE = m.Env.PyUnicode_Concat(m, q0, aw)
	a = m.M
	if bE == 0 {
		kV = G
		kW = 2465
		kX = t
		kY = 0
		kZ = aw
		goto bd
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < i7 {
		goto bm
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = i8
	if i8 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bm:
	am = m.Env.PyNumber_Add(m, t, bE)
	a = m.M
	if am == 0 {
		fW = 0
		j5 = bE
		j6 = G
		j7 = fW
		j8 = fW
		j9 = 2465
		ka = t
		kb = fW
		goto bh
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < i9 {
		goto bn
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = ja
	if ja != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bn:
	q1 = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[105])))
	q2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jc = *(*int32)(unsafe.Add(a, uint32(q2)+72))
	if jc == 0 {
		goto dw
	}
	q3 = m.T0[jc].(func(*base.Module, int32, int32) int32)(m, l0, jb)
	a = m.M
	H = q3
dx:
	jd = 2466
	if H != 0 {
		goto dy
	}
	je = 0
	bH = G
	bI = je
	bJ = jd
	bK = je
	bL = am
	bM = t
	goto e
dw:
	q4 = m.Env.PyObject_GetAttr(m, l0, jb)
	a = m.M
	H = q4
	goto dx
dy:
	jf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jf {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = jf + 1
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	q5 = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	jg = 0
	u = m.Env.PyObject_VectorcallMethod(m, q6, b+64, int32(-2147483646), jg)
	a = m.M
	jh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jh {
		goto ac
	}
	fX = jh + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fX
	if fX != 0 {
		jj = fX
		goto dA
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	ji = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ji {
		goto ac
	}
	jj = ji
dA:
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jk
	if jk != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ac:
	if u == 0 {
		kj = G
		kk = jg
		kl = jd
		km = am
		kn = t
		goto bf
	}
	cE = *(*int32)(unsafe.Add(a, uint32(u)))
	if cE < 1073741824 {
		goto dB
	}
	q7 = m.G5
	if u == q7 {
		goto Z
	}
	dS = 0
	jm = dS
	jn = dS
	jo = dS
	jp = dS
dC:
	T = b
	U = jm
	V = G
	W = jn
	X = u
	Y = jo
	Z = jp
	aa = e
	ab = 0
	ac = u
	ad = am
	ae = t
	af = l1
	ag = i
	goto b
dB:
	*(*int32)(unsafe.Add(a, uint32(u))) = cE + 1
	if cE == 1073741823 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cE
	if cE != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	q8 = m.G5
	if u == q8 {
		goto Z
	}
dD:
	fY = 0
	jl = *(*int32)(unsafe.Add(a, uint32(u)))
	if jl < 1073741824 {
		cL = fY
		cM = G
		cN = jl
		bN = u
		cO = fY
		cP = u
		cQ = am
		cR = t
		cS = l1
		cT = i
		goto k
	}
	fZ = 0
	jm = fY
	jn = fZ
	jo = fZ
	jp = fZ
	goto dC
bo:
	q9 = m.G5
	if u == q9 {
		goto Z
	}
	goto dD
ds:
	re = m.Env.PyObject_GetItem(m, l1, jr)
	a = m.M
	aI = re
	goto dt
dn:
	jz = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jz {
		goto bp
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jA
	if jA != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bp:
	rj = m.G5
	if jy == 0 {
		dZ = rj
		d0 = 0
		goto x
	}
	jB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	rk = m.G10
	rl = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[106])))
	if jB == rk {
		goto dE
	}
	rm = m.G38
	if jB != rm {
		goto dF
	}
dE:
	rn = Fn2446(m, l1, jC)
	a = m.M
	h = rn
dG:
	rp = m.G5
	jD = 0
	if h != 0 {
		goto dH
	}
	jE = 0
	jU = jD
	jV = 2470
	jW = jE
	jX = jE
	jY = rp
	goto bj
dF:
	ro = m.Env.PyObject_GetItem(m, l1, jC)
	a = m.M
	h = ro
	goto dG
dH:
	rq = m.G5
	jF = *(*int32)(unsafe.Add(a, uint32(rq)))
	if 1073741823 < jF {
		goto bq
	}
	rr = m.G5
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(rr))) = jG
	if jG != 0 {
		goto bq
	}
	rs = m.G5
	m.Env.X_Py_Dealloc(m, rs)
	a = m.M
bq:
	rt = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[105])))
	ru = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(ru)+72))
	if jI == 0 {
		goto dI
	}
	rv = m.T0[jI].(func(*base.Module, int32, int32) int32)(m, l0, jH)
	a = m.M
	I = rv
dJ:
	jJ = 2471
	if I != 0 {
		goto dK
	}
	dU = jD
	dV = jJ
	dW = 0
	dX = h
	goto y
dI:
	rw = m.Env.PyObject_GetAttr(m, l0, jH)
	a = m.M
	I = rw
	goto dJ
dK:
	jK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jK {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = jK + 1
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	rx = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(rx)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	jL = 0
	f = m.Env.PyObject_VectorcallMethod(m, ry, b+64, int32(-2147483646), jL)
	a = m.M
	jM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jM {
		goto ad
	}
	f1 = jM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = f1
	if f1 != 0 {
		jO = f1
		goto dM
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	jN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jN {
		goto ad
	}
	jO = jN
dM:
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jP
	if jP != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ad:
	if f == 0 {
		dU = 0
		dV = jJ
		dW = jL
		dX = h
		goto y
	}
	cF = *(*int32)(unsafe.Add(a, uint32(f)))
	if cF < 1073741824 {
		goto dN
	}
	jQ = m.G5
	if f == jQ {
		dZ = h
		d0 = jQ
		goto x
	}
br:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	rz = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[102])))
	z = m.Env.PyObject_VectorcallMethod(m, rA, b+64, int32(-2147483647), dT)
	a = m.M
	Fn2410(m, f)
	a = m.M
	if z != 0 {
		goto dk
	}
	dU = f
	dV = 2472
	dW = dT
	dX = h
	goto y
dN:
	*(*int32)(unsafe.Add(a, uint32(f))) = cF + 1
	if cF == 1073741823 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cF
	if cF != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	jR = m.G5
	if f == jR {
		dZ = h
		d0 = jR
		goto x
	}
dO:
	jT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jT {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = jT + 1
	goto br
bs:
	jS = m.G5
	if f == jS {
		dZ = h
		d0 = jS
		goto x
	}
	goto dO
dl:
	rB = m.G5
	if bF != rB {
		ax = bF
		goto dP
	}
	rC = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[103])))
	ax = rD
dP:
	j1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < j1 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = j1 + 1
dQ:
	j2 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < j2 {
		goto bt
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = j3
	if j3 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bt:
	rE = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[104])))
	bG = m.Env.PyUnicode_Concat(m, rF, ax)
	a = m.M
	if bG != 0 {
		goto di
	}
	j4 = 0
	j5 = ax
	j6 = z
	j7 = j4
	j8 = f
	j9 = 2473
	ka = h
	kb = j4
	goto bh
dj:
	ke = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ke {
		goto bu
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = kf
	if kf != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bu:
	rG = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[105])))
	rH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kh = *(*int32)(unsafe.Add(a, uint32(rH)+72))
	if kh == 0 {
		goto dR
	}
	rI = m.T0[kh].(func(*base.Module, int32, int32) int32)(m, l0, kg)
	a = m.M
	J = rI
dS:
	ki = 2474
	if J != 0 {
		goto de
	}
	kj = z
	kk = f
	kl = ki
	km = P
	kn = h
	goto bf
dR:
	rJ = m.Env.PyObject_GetAttr(m, l0, kg)
	a = m.M
	J = rJ
	goto dS
ab:
	kw = 0
	rP = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[95])))
	rR = m.Env.PyObject_SetItem(m, z, rQ, P)
	a = m.M
	kx = m.G5
	if rR < kw {
		goto dT
	}
	ay = z
	aJ = kx
	aK = P
	aL = h
	aM = f
	goto Y
dh:
	*(*int32)(unsafe.Add(a, uint32(l))) = cI + 1
	if cI == 1073741823 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cI
	if cI != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	rN = m.G5
	if l == rN {
		goto ab
	}
dU:
	ku = 0
	kv = *(*int32)(unsafe.Add(a, uint32(l)))
	if kv < 1073741824 {
		cL = ku
		cM = z
		cN = kv
		bN = l
		cO = f
		cP = l
		cQ = P
		cR = h
		cS = l1
		cT = i
		goto k
	}
	f3 = 0
	T = b
	U = ku
	V = z
	W = f3
	X = l
	Y = f3
	Z = f3
	aa = e
	ab = f
	ac = l
	ad = P
	ae = h
	af = l1
	ag = i
	goto b
bv:
	rO = m.G5
	if l == rO {
		goto ab
	}
	goto dU
dT:
	ga = z
	gb = 0
	gc = kw
	gd = f
	ge = 2476
	gf = kx
	gg = P
	gh = h
	goto X
dd:
	bH = G
	bI = kz
	bJ = 2468
	bK = kA
	bL = am
	bM = t
	goto e
da:
	r0 = m.Env.PyObject_GetAttr(m, az, kC)
	a = m.M
	an = r0
	goto db
dc:
	kE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kE {
		goto bw
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = kF
	if kF != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bw:
	r1 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	r2 = m.G22
	if r1 == r2 {
		goto dV
	}
	f7 = 0
	kK = b + 68
	cJ = an
	kL = -2147483646
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f7
	aN = Fn2447(m, cJ, kK, kL)
	a = m.M
	Fn2410(m, f7)
	a = m.M
	kM = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < kM {
		goto bx
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = kN
	if kN != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
bx:
	if aN != 0 {
		goto dX
	}
	kU = 0
	goto be
dV:
	f5 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	kG = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < kG {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(f6))) = kG + 1
dY:
	kH = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < kH {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(f5))) = kH + 1
dZ:
	kI = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < kI {
		goto by
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = kJ
	if kJ != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
by:
	f7 = f6
	kK = b + 64
	cJ = f5
	kL = 3
	goto dW
dX:
	r3 = m.G5
	if aN == r3 {
		goto d0
	}
	kO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741824 <= kO {
		goto d1
	}
	kR = aN
	kS = kO
	kT = aN
d2:
	cL = kR
	cM = ay
	cN = kS
	bN = kT
	cO = aM
	cP = aJ
	cQ = aK
	cR = aL
	cS = l1
	cT = i
	goto k
d0:
	kP = *(*int32)(unsafe.Add(a, uint32(l1)))
	kQ = m.G5
	if 1073741824 <= kP {
		goto d3
	}
	kR = kQ
	kS = kP
	kT = l1
	goto d2
d1:
	f8 = 0
	T = b
	U = aN
	V = ay
	W = f8
	X = aN
	Y = f8
	Z = f8
	aa = e
	ab = aM
	ac = aJ
	ad = aK
	ae = aL
	af = l1
	ag = i
	goto b
d3:
	f9 = 0
	T = b
	U = kQ
	V = ay
	W = f9
	X = l1
	Y = f9
	Z = f9
	aa = e
	ab = aM
	ac = aJ
	ad = aK
	ae = aL
	af = l1
	ag = i
	goto b
z:
	k = l1
	at = et
	N = 0
ae:
	if c1 != 0 {
		goto d4
	}
	tG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	tH = m.G37
	nO = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if tG != tH {
		goto d5
	}
	if nO <= at {
		goto A
	}
	tI = *(*int32)(unsafe.Add(a, uint32(y)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(tI+at<<2)))
	nP = *(*int32)(unsafe.Add(a, uint32(gI)))
	if nP < 1073741824 {
		nR = nP
		gK = gI
		goto bz
	}
	gL = gI
bA:
	ev = at + 1
	bV = gL
d6:
	if N == 0 {
		goto af
	}
	oc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < oc {
		goto af
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = od
	if od != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
af:
	oe = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < oe {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = oe + 1
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	tX = m.G1
	tY = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	ew = m.Env.PyObject_VectorcallMethod(m, tY, b+52, int32(-2147483645), int32(0))
	a = m.M
	of = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < of {
		goto bB
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = og
	if og != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bB:
	if ew != 0 {
		goto d8
	}
	aG = 0
	b2 = aG
	b3 = k
	b4 = aG
	b5 = b
	b6 = y
	b7 = bV
	b8 = aG
	b9 = e
	ca = aG
	cb = 2440
	cc = aG
	cd = aG
	ce = o
	cf = n
	cg = aG
	ch = aG
	goto i
bC:
	if 1073741823 < gH {
		et = eq
		y = er
		c1 = es
		goto z
	}
	nN = gH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = nN
	if nN != 0 {
		et = eq
		y = er
		c1 = es
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	et = eq
	y = er
	c1 = es
	goto z
d9:
	tE = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	nM = *(*int32)(unsafe.Add(a, uint32(tE)+112))
	if nM != 0 {
		goto ea
	}
	aE = 0
	os = aE
	ot = ep
	ou = l1
	ov = nG
	ow = aE
	ox = nF
	oy = aE
	oz = aE
	oA = aE
	oB = aE
	oC = o
	oD = n
	oE = x
	oF = aE
	oG = aE
	goto aG
bD:
	gG = 0
	oj = l1
	ok = nH
	ol = gG
	om = nK
	on = gG
	oo = gG
	op = nJ
	oq = nI
	or = nL
	goto aH
ck:
	r7 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if r7 != e {
		n = lh
		o = 0
		goto a
	}
	li = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < li {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = li + 1
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l2
	r8 = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0
	lj = 0
	A = m.Env.PyObject_VectorcallMethod(m, r9, b+64, int32(-2147483646), lj)
	a = m.M
	lk = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < lk {
		goto bE
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ll
	if ll != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bE:
	if A == 0 {
		dN = lj
		dO = 2421
		goto g
	}
	lm = *(*int32)(unsafe.Add(a, uint32(A)+4))
	sa = m.G37
	if lm == sa {
		goto ec
	}
	sb = m.G32
	if lm != sb {
		goto ed
	}
ec:
	ln = *(*int32)(unsafe.Add(a, uint32(A)))
	if ln <= 1073741823 {
		goto ee
	}
	d8 = 0
	cU = 0
	g = A
ag:
	lv = b + 56
	lw = 0
	ap = d8
	c = lw
	d = lw
ah:
	if cU != 0 {
		goto ef
	}
	se = *(*int32)(unsafe.Add(a, uint32(g)+4))
	sf = m.G37
	lx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if se != sf {
		goto eg
	}
	if lx <= ap {
		goto B
	}
	sg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	gk = *(*int32)(unsafe.Add(a, uint32(sg+ap<<2)))
	ly = *(*int32)(unsafe.Add(a, uint32(gk)))
	if ly < 1073741824 {
		lA = ly
		gm = gk
		goto bF
	}
	gn = gk
bG:
	j = gn
	ed = ap + 1
eh:
	mk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	sL = m.G32
	if mk == sL {
		goto ei
	}
	sM = m.G37
	if mk != sM {
		goto ej
	}
	ml = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ml != 2 {
		cV = ml
		goto bH
	}
	mm = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(mm)))
	mn = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < mn {
		mo = mm
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = mn + 1
	sN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	mo = sN
ek:
	gu = *(*int32)(unsafe.Add(a, uint32(mo)+4))
	mp = *(*int32)(unsafe.Add(a, uint32(gu)))
	if mp <= 1073741823 {
		mw = mp
		mx = ee
		gx = gu
		goto bI
	}
	cW = ee
	cX = gu
bJ:
	my = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < my {
		v = cW
		C = cX
		goto C
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = mz
	if mz == 0 {
		mF = j
		mG = cW
		mH = cX
		goto bK
	}
	v = cW
	C = cX
C:
	if d == 0 {
		goto ai
	}
	mI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < mI {
		goto ai
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = mJ
	if mJ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ai:
	if c == 0 {
		goto aj
	}
	mK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mK {
		goto aj
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = mL
	if mL != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	mM = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[86])))
	gz = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[108])))
	sZ = *(*int32)(unsafe.Add(a, uint32(gz)+12))
	cZ = m.Env.X_PyDict_GetItem_KnownHash(m, sY, gz, sZ)
	a = m.M
	if cZ == 0 {
		goto el
	}
	mN = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < mN {
		ar = cZ
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = mN + 1
	ar = cZ
bL:
	s3 = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[109])))
	s4 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	mR = *(*int32)(unsafe.Add(a, uint32(s4)+72))
	if mR == 0 {
		goto em
	}
	s5 = m.T0[mR].(func(*base.Module, int32, int32) int32)(m, ar, mQ)
	a = m.M
	w = s5
en:
	if w != 0 {
		goto eo
	}
	eg = 0
	eJ = eg
	eK = eg
	eL = ar
	eM = eg
	eN = 2422
	eO = eg
	goto q
bM:
	if 1073741823 < gj {
		d8 = d5
		cU = d6
		g = d7
		goto ag
	}
	lu = gj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = lu
	if lu != 0 {
		d8 = d5
		cU = d6
		g = d7
		goto ag
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	d8 = d5
	cU = d6
	g = d7
	goto ag
ed:
	lq = 2421
	lr = 0
	d4 = m.Env.PyObject_GetIter(m, A)
	a = m.M
	if d4 != 0 {
		goto ep
	}
	ls = 0
	eP = A
	eQ = ls
	eR = lr
	eS = lq
	eT = ls
	goto p
ee:
	lo = ln + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = lo
	lp = 0
	gj = lo
	d5 = lp
	d6 = lp
	d7 = A
	goto bM
ep:
	sc = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	lt = *(*int32)(unsafe.Add(a, uint32(sc)+112))
	if lt == 0 {
		eP = A
		eQ = 0
		eR = lr
		eS = lq
		eT = d4
		goto p
	}
	sd = *(*int32)(unsafe.Add(a, uint32(A)))
	gj = sd
	d5 = -1
	d6 = lt
	d7 = d4
	goto bM
B:
	lD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < lD {
		goto bN
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = lE
	if lE != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bN:
	sk = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[110])))
	sl = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	lG = *(*int32)(unsafe.Add(a, uint32(sl)+72))
	if lG == 0 {
		goto eq
	}
	sm = m.T0[lG].(func(*base.Module, int32, int32) int32)(m, l2, lF)
	a = m.M
	K = sm
er:
	gp = 0
	gq = 2432
	if K == gp {
		bW = c
		bX = d
		bY = gp
		bZ = gq
		goto f
	}
	so = m.G12
	if K == so {
		goto bO
	}
	sp = m.G11
	if K == sp {
		goto bO
	}
	sq = m.G5
	if K != sq {
		goto es
	}
bO:
	sr = m.G12
	lJ = base.B2i32(K == sr)
et:
	lK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < lK {
		goto bP
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = lL
	if lL != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bP:
	if lJ == 0 {
		n = c
		o = d
		goto a
	}
	ss = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[111])))
	st = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lN = *(*int32)(unsafe.Add(a, uint32(st)+72))
	if lN == 0 {
		goto eu
	}
	su = m.T0[lN].(func(*base.Module, int32, int32) int32)(m, l0, lM)
	a = m.M
	L = su
ev:
	if L == 0 {
		bW = c
		bX = d
		bY = gp
		bZ = gq
		goto f
	}
	lO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < lO {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = lO + 1
ew:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ea
	sw = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	bO = m.Env.PyObject_VectorcallMethod(m, sx, b+52, int32(-2147483647), ea)
	a = m.M
	lP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < lP {
		goto ak
	}
	gr = lP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gr
	if gr != 0 {
		lR = gr
		goto ex
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	lQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < lQ {
		goto ak
	}
	lR = lQ
ex:
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = lS
	if lS != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ak:
	if bO == 0 {
		bW = c
		bX = d
		bY = ea
		bZ = gq
		goto f
	}
	lT = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < lT {
		goto bQ
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = lU
	if lU != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	sy = m.G5
	if bO == sy {
		goto bR
	}
	n = c
	o = d
	goto a
ef:
	lB = m.T0[cU].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if lB != 0 {
		j = lB
		ed = ap
		goto eh
	}
	lC = m.Env.PyErr_Occurred(m)
	a = m.M
	if lC == 0 {
		goto B
	}
	sh = m.G27
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	sj = Fn2484(m, lC, si)
	a = m.M
	if sj != 0 {
		goto ey
	}
	nH = 0
	nI = c
	nJ = d
	nK = 2421
	nL = g
	goto bD
bF:
	*(*int32)(unsafe.Add(a, uint32(gm))) = lA + 1
	gn = gm
	goto bG
eg:
	if lx <= ap {
		goto B
	}
	gl = *(*int32)(unsafe.Add(a, uint32(g+16+ap<<2)))
	lz = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < lz {
		gn = gl
		goto bG
	}
	lA = lz
	gm = gl
	goto bF
ey:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
eq:
	sn = m.Env.PyObject_GetAttr(m, l2, lF)
	a = m.M
	K = sn
	goto er
es:
	lH = 0
	lI = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if lH <= lI {
		lJ = lI
		goto et
	}
	d9 = 0
	de = d9
	df = d9
	dg = d9
	dh = c
	di = d
	dj = 2432
	dk = lH
	dl = K
	dm = d9
	goto j
eu:
	sv = m.Env.PyObject_GetAttr(m, l0, lM)
	a = m.M
	L = sv
	goto ev
bR:
	sA = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[108])))
	aB = Fn2441(m, sB)
	a = m.M
	if aB != 0 {
		goto ez
	}
	bW = c
	bX = d
	bY = ea
	bZ = 2433
	goto f
bQ:
	sz = m.G5
	if bO != sz {
		n = c
		o = d
		goto a
	}
	goto bR
ez:
	sC = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[109])))
	sD = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	lW = *(*int32)(unsafe.Add(a, uint32(sD)+72))
	if lW == 0 {
		goto eA
	}
	sE = m.T0[lW].(func(*base.Module, int32, int32) int32)(m, aB, lV)
	a = m.M
	R = sE
eB:
	lX = 2433
	if R != 0 {
		goto eC
	}
	eP = aB
	eQ = c
	eR = d
	eS = lX
	eT = 0
	goto p
eA:
	sF = m.Env.PyObject_GetAttr(m, aB, lV)
	a = m.M
	R = sF
	goto eB
eC:
	lY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < lY {
		goto bS
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = lZ
	if lZ != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bS:
	sG = m.G1
	sH = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[112])))
	bP = Fn2441(m, sH)
	a = m.M
	if bP == 0 {
		aq = 0
		aV = aq
		aW = l1
		aX = aq
		aY = b
		aZ = R
		a0 = aq
		a1 = aq
		a2 = e
		a3 = aq
		a4 = 2436
		a5 = aq
		a6 = aq
		a7 = d
		a8 = c
		a9 = aq
		ba = aq
		goto h
	}
	sI = *(*int32)(unsafe.Add(a, uint32(R)+4))
	sJ = m.G22
	if sI == sJ {
		goto eD
	}
	eb = 0
	bQ = R
	l8 = -2147483647
	l9 = lv
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bP
	ma = m.G1
	sK = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sK
	aP = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[114])))
	if aP == 0 {
		goto eF
	}
	mb = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < mb {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = mb + 1
eG:
	ec = m.Env.PyObject_Vectorcall(m, bQ, l9, l8, aP)
	a = m.M
	Fn2410(m, eb)
	a = m.M
	mc = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < mc {
		goto bT
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = md
	if md != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bT:
	me = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < me {
		goto bU
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = mf
	if mf != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bU:
	mg = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < mg {
		goto bV
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = mh
	if mh != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
bV:
	if ec != 0 {
		goto eH
	}
	bW = c
	bX = d
	bY = 0
	bZ = 2433
	goto f
eD:
	gs = *(*int32)(unsafe.Add(a, uint32(R)+8))
	gt = *(*int32)(unsafe.Add(a, uint32(R)+12))
	l4 = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < l4 {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(gt))) = l4 + 1
eI:
	l5 = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < l5 {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(gs))) = l5 + 1
eJ:
	l6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < l6 {
		goto bW
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = l7
	if l7 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bW:
	eb = gt
	bQ = gs
	l8 = 2
	l9 = b + 52
	goto eE
eF:
	eU = eb
	eV = bQ
	b1 = bP
	eW = c
	eX = d
	eY = lX
	eZ = 0
	goto o
eH:
	mi = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < mi {
		n = c
		o = d
		goto a
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = mj
	if mj != 0 {
		n = c
		o = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
	n = c
	o = d
	goto a
bK:
	m.Env.X_Py_Dealloc(m, mF)
	a = m.M
	v = mG
	C = mH
	goto C
eK:
	mA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < mA {
		goto bX
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = mB
	if mB != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bX:
	sV = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(sV)+112))
	aC = m.T0[gy].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if aC != 0 {
		goto eL
	}
	oN = 0
	goto ay
bY:
	eP = j
	eQ = c
	eR = d
	eS = 2421
	eT = g
	goto p
ej:
	B = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if B != 0 {
		goto eK
	}
	goto bY
bI:
	*(*int32)(unsafe.Add(a, uint32(gx))) = mw + 1
	cW = mx
	cX = gx
	goto bJ
eM:
	ef = *(*int32)(unsafe.Add(a, uint32(j)+16))
	mu = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < mu {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = mu + 1
eN:
	gw = *(*int32)(unsafe.Add(a, uint32(j)+20))
	mv = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741824 <= mv {
		cW = ef
		cX = gw
		goto bJ
	}
	mw = mv
	mx = ef
	gx = gw
	goto bI
bH:
	if cV < 3 {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	sO = m.G1
	sP = m.G26
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)))
	sR = m.Env.PyErr_Format(m, sQ, sO+104471, b)
	a = m.M
	goto bY
ei:
	mq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if mq == 2 {
		goto eM
	}
	cV = mq
	goto bH
eO:
	gv = 0
	mr = 2421
	if !(gv <= cV) {
		eU = gv
		eV = 0
		b1 = j
		eW = c
		eX = d
		eY = mr
		eZ = g
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cV
	ms = m.G1
	if cV == 1 {
		goto eP
	}
	mt = 21106
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ms + mt
	sS = m.G26
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	sU = m.Env.PyErr_Format(m, sT, ms+41674, b+16)
	a = m.M
	eU = gv
	eV = 0
	b1 = j
	eW = c
	eX = d
	eY = mr
	eZ = g
	goto o
eP:
	mt = 104795
	goto eQ
eL:
	cY = m.T0[gy].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if cY == 0 {
		oN = 1
		goto ay
	}
	mC = 0
	sW = m.T0[gy].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	sX = Fn2681(m, sW, 2)
	a = m.M
	if !(mC <= sX) {
		c6 = B
		c7 = 0
		c8 = aC
		c9 = mC
		da = c
		db = d
		dc = 2421
		dd = cY
		goto T
	}
	mD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < mD {
		v = aC
		C = cY
		goto C
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = mE
	if mE != 0 {
		v = aC
		C = cY
		goto C
	}
	mF = B
	mG = aC
	mH = cY
	goto bK
el:
	mO = m.Env.PyErr_Occurred(m)
	a = m.M
	if mO == 0 {
		goto eR
	}
	s0 = m.G17
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)))
	s2 = m.Env.PyErr_GivenExceptionMatches(m, mO, s1)
	a = m.M
	if s2 == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eR:
	mP = Fn2463(m, gz)
	a = m.M
	if mP == 0 {
		goto aA
	}
	ar = mP
	goto bL
em:
	s6 = m.Env.PyObject_GetAttr(m, ar, mQ)
	a = m.M
	w = s6
	goto en
eo:
	mS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < mS {
		goto bZ
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = mT
	if mT != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bZ:
	s7 = m.G1
	mU = 0
	eh = m.Env.PyObject_Repr(m, v)
	a = m.M
	if eh == mU {
		goto aC
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[115])))
	s9 = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	ta = m.G25
	if s9 == ta {
		S = eh
		goto eS
	}
	mV = Fn2783(m, eh, s8)
	a = m.M
	if mV == 0 {
		goto aC
	}
	S = mV
eS:
	tb = m.G1
	ei = 0
	mW = 2423
	ej = m.Env.PyObject_Repr(m, C)
	a = m.M
	if ej == ei {
		goto aD
	}
	tc = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[115])))
	td = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	te = m.G25
	if td == te {
		as = ej
		goto eT
	}
	mX = Fn2783(m, ej, tc)
	a = m.M
	if mX == 0 {
		goto aD
	}
	as = mX
eT:
	tf = m.G1
	ek = m.Env.PyObject_Repr(m, v)
	a = m.M
	if ek == 0 {
		goto aE
	}
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[115])))
	th = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	ti = m.G25
	if th == ti {
		aD = ek
		goto eU
	}
	mY = Fn2783(m, ek, tg)
	a = m.M
	if mY == 0 {
		goto aE
	}
	aD = mY
eU:
	el = m.G1
	tj = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tj
	tk = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = tk
	tl = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = tl
	tm = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = tm
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	mZ = *(*int32)(unsafe.Add(a, uint32(S)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	m0 = *(*int32)(unsafe.Add(a, uint32(as)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	em = 7
	tn = *(*int32)(unsafe.Add(a, uint32(S)+8))
	to = *(*int32)(unsafe.Add(a, uint32(as)+8))
	tp = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	gA = 25
	gB = 31
	gC = 2
	m1 = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	aQ = Fn2671(m, b+64, em, tn+to+tp+402, m0<<(uint(gA)%32)>>(uint(gB)%32)+int32(uint32(m0)>>(uint(gC)%32))&em|(mZ<<(uint(gA)%32)>>(uint(gB)%32)+int32(uint32(mZ)>>(uint(gC)%32))&em)|(m1<<(uint(gA)%32)>>(uint(gB)%32)+int32(uint32(m1)>>(uint(gC)%32))&em))
	a = m.M
	if aQ == 0 {
		eJ = w
		eK = as
		eL = S
		eM = aD
		eN = mW
		eO = ei
		goto q
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < m2 {
		goto b0
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = m3
	if m3 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
b0:
	m4 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < m4 {
		goto b1
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = m5
	if m5 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
b1:
	m6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < m6 {
		goto b2
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = m7
	if m7 != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
b2:
	m8 = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[86])))
	gD = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[112])))
	tr = *(*int32)(unsafe.Add(a, uint32(gD)+12))
	c0 = m.Env.X_PyDict_GetItem_KnownHash(m, tq, gD, tr)
	a = m.M
	if c0 == 0 {
		goto eV
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < m9 {
		aR = c0
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = m9 + 1
	aR = c0
b3:
	tv = *(*int32)(unsafe.Add(a, uint32(w)+4))
	tw = m.G22
	if tv == tw {
		goto eW
	}
	bR = w
	ng = -2147483647
	nh = lv
	aS = 0
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS
	tx = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[114])))
	if aT == 0 {
		nt = bR
		nu = aR
		nv = aQ
		nw = aS
		goto eY
	}
	ni = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ni {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ni + 1
eZ:
	en = m.Env.PyObject_Vectorcall(m, bR, nh, ng, aT)
	a = m.M
	if aS == 0 {
		goto al
	}
	nj = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < nj {
		goto al
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = nk
	if nk != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
al:
	nl = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < nl {
		goto b4
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = nm
	if nm != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
b4:
	nn = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < nn {
		goto b5
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = no
	if no != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
b5:
	np = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < np {
		goto b6
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = nq
	if nq != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
b6:
	nr = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < nr {
		goto b7
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = ns
	if ns != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
b7:
	if en != 0 {
		goto e0
	}
	eo = 0
	nt = eo
	nu = eo
	nv = eo
	nw = eo
eY:
	dn = nt
	do = 0
	dp = nu
	dq = 2422
	dr = nv
	ds = v
	dt = C
	du = g
	dv = nw
	goto n
eV:
	na = m.Env.PyErr_Occurred(m)
	a = m.M
	if na == 0 {
		goto e1
	}
	ts = m.G17
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	tu = m.Env.PyErr_GivenExceptionMatches(m, na, tt)
	a = m.M
	if tu == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e1:
	nb = Fn2463(m, gD)
	a = m.M
	if nb == 0 {
		goto aF
	}
	aR = nb
	goto b3
eW:
	gE = *(*int32)(unsafe.Add(a, uint32(w)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(w)+12))
	nc = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < nc {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(gF))) = nc + 1
e2:
	nd = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < nd {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(gE))) = nd + 1
e3:
	ne = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ne {
		goto b8
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = nf
	if nf != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
b8:
	bR = gE
	ng = 2
	nh = b + 52
	aS = gF
	goto eX
e0:
	nx = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < nx {
		ap = ed
		c = C
		d = v
		goto ah
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = ny
	if ny != 0 {
		ap = ed
		c = C
		d = v
		goto ah
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
	ap = ed
	c = C
	d = v
	goto ah
cl:
	tB = m.Env.PyObject_GetAttr(m, l2, nz)
	a = m.M
	x = tB
	goto cm
cn:
	nB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	tC = m.G37
	if nB == tC {
		goto e4
	}
	tD = m.G32
	if nB != tD {
		goto e5
	}
e4:
	nC = *(*int32)(unsafe.Add(a, uint32(x)))
	if nC <= 1073741823 {
		goto e6
	}
	et = 0
	y = x
	c1 = 0
	goto z
e5:
	nF = 2439
	nG = 0
	ep = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if ep != 0 {
		goto d9
	}
	nH = nG
	nI = n
	nJ = o
	nK = nF
	nL = x
	goto bD
e6:
	nD = nC + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = nD
	nE = 0
	eq = nE
	er = x
	gH = nD
	es = nE
	goto bC
ea:
	tF = *(*int32)(unsafe.Add(a, uint32(x)))
	eq = -1
	er = ep
	gH = tF
	es = nM
	goto bC
A:
	nU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < nU {
		goto b9
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = nV
	if nV != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
b9:
	tM = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[120])))
	tN = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	nX = *(*int32)(unsafe.Add(a, uint32(tN)+72))
	if nX == 0 {
		goto e7
	}
	tO = m.T0[nX].(func(*base.Module, int32, int32) int32)(m, l2, nW)
	a = m.M
	bS = tO
e8:
	if bS != 0 {
		goto e9
	}
	oa = 0
	ob = 2442
fa:
	c3 = 0
	bc = b
	bd = k
	be = N
	bf = n
	bg = o
	bh = e
	bi = oa
	bj = ob
	bk = c3
	bl = c3
	bm = c3
	bn = c3
	bo = c3
	goto c
d4:
	nS = m.T0[c1].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if nS != 0 {
		ev = at
		bV = nS
		goto d6
	}
	nT = m.Env.PyErr_Occurred(m)
	a = m.M
	if nT == 0 {
		goto A
	}
	tJ = m.G27
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)))
	tL = Fn2484(m, nT, tK)
	a = m.M
	if tL != 0 {
		goto fb
	}
	aF = 0
	aV = aF
	aW = k
	aX = aF
	aY = b
	aZ = y
	a0 = N
	a1 = aF
	a2 = e
	a3 = aF
	a4 = 2439
	a5 = aF
	a6 = aF
	a7 = o
	a8 = n
	a9 = aF
	ba = aF
	goto h
bz:
	*(*int32)(unsafe.Add(a, uint32(gK))) = nR + 1
	gL = gK
	goto bA
d5:
	if nO <= at {
		goto A
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(y+16+at<<2)))
	nQ = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < nQ {
		gL = gJ
		goto bA
	}
	nR = nQ
	gK = gJ
	goto bz
fb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
e7:
	tP = m.Env.PyObject_GetAttr(m, l2, nW)
	a = m.M
	bS = tP
	goto e8
e9:
	nY = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < nY {
		goto ca
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = nZ
	if nZ != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ca:
	tQ = m.G5
	if bS != tQ {
		goto fc
	}
	aU = k
am:
	n9 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < n9 {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = n9 + 1
fd:
	c2 = 0
	hk = b
	hl = aU
	hm = N
	hn = aU
	ho = n
	hp = o
	hq = e
	hr = 0
	hs = c2
	ht = c2
	hu = c2
	hv = c2
	hw = c2
	goto co
fc:
	n0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < n0 {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n0 + 1
fe:
	tR = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[120])))
	tS = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	n2 = *(*int32)(unsafe.Add(a, uint32(tS)+72))
	if n2 == 0 {
		goto ff
	}
	tT = m.T0[n2].(func(*base.Module, int32, int32) int32)(m, l2, n1)
	a = m.M
	bT = tT
fg:
	if bT != 0 {
		goto fh
	}
	bU = 0
	ex = k
	ey = N
	ez = bU
	eA = 2443
	eB = bU
	eC = bU
	eD = bU
	eE = bU
	eF = o
	eG = n
	eH = l0
	eI = bU
	goto r
ff:
	tU = m.Env.PyObject_GetAttr(m, l2, n1)
	a = m.M
	bT = tU
	goto fg
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	tV = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	eu = m.Env.PyObject_VectorcallMethod(m, tW, b+52, int32(-2147483645), int32(0))
	a = m.M
	n3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < n3 {
		goto cb
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = n4
	if n4 != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
cb:
	n5 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < n5 {
		goto cc
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = n6
	if n6 != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
cc:
	if eu == 0 {
		oa = 0
		ob = 2443
		goto fa
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n7 {
		aU = eu
		goto am
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = n8
	if n8 != 0 {
		aU = eu
		goto am
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aU = eu
	goto am
d8:
	oh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < oh {
		k = ew
		at = ev
		N = bV
		goto ae
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = oi
	if oi != 0 {
		k = ew
		at = ev
		N = bV
		goto ae
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	k = ew
	at = ev
	N = bV
	goto ae
ct:
	oR = 104795
	goto cu
}
func Fn3459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bg, kI, b, cF, kJ, dY, kK, kL, aS, S, I, kM, kN, aG, cG, kO int32
	var dZ, cH, b2, d0, n, d1, d2, d3, d4, kP, cI, kQ, bh, d5, d6, kR int32
	var kS, kT, d7, cJ, ar, kU, kV, b3, cK, d8, d9, ea, eb, bi, aT, ec int32
	var ed, cL, s, ee, ef, eg, eh, ei, cM, U, cN, ej, kW, cO, kX, bj int32
	var ek, el, kY, kZ, k0, em, ag, k1, k2, b4, cP, en, eo, ep, eq, er int32
	var bk, es, et, cQ, k3, b5, eu, ev, aH, ew, ex, aU, i, ey, k4, b6 int32
	var k5, k6, k7, ez, k8, eA, eB, k9, la, lb, lc, eC, eD, ld, eE, eF int32
	var le, eG, lf, eH, lg, eI, lh, li, lj, lk, ll, lm, ln, lo, lp, lq int32
	var cR, lr, eJ, ls, eK, eL, eM, lt, eN, eO, lu, lv, eP, lw, eQ, eR int32
	var lx, ly, eS, lz, eT, eU, lA, lB, eV, eW, lC, eX, lD, eY, lE, eZ int32
	var lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, X, cS, e0, lP, cT, cU int32
	var b7, e1, o, e2, j, ah, e3, J, as, e4, t, aI, e5, N, aV, e6 int32
	var lQ, lR, e7, cV, lS, lT, ai, bl, lU, lV, b8, b9, e8, e9, fa, fb int32
	var bm, fc, fd, cW, lW, fe, lX, at, ff, bn, fg, fh, fi, fj, ca, cX int32
	var fk, fl, fm, lY, fn, lZ, l4, l5, fo, l6, l7, fp, l8, l9, fq, fr int32
	var cY, aJ, fs, ft, ma, mb, cZ, c0, fu, fv, mc, au, aW, Y, fw, c1 int32
	var c2, u, l, k, fx, md, me, c, fy, fz, fA, d, fB, fC, mf, bo int32
	var mg, mh, c3, mi, mj, mk, ml, fD, fE, mm, fF, av, cb, mn, fG, mo int32
	var c4, fH, fI, c5, mp, fJ, fK, fL, fM, mq, mr, aj, fN, fO, fP, ms int32
	var c6, mt, bp, fQ, fR, mu, mv, mw, aw, fS, mx, my, cc, cd, fT, fU int32
	var fV, fW, fX, c7, bq, fY, mz, ax, fZ, f0, f1, f2, f3, f4, f5, f6 int32
	var f7, f8, c8, c9, da, f9, ga, ak, mA, mB, mC, mD, mE, db, gb, gc int32
	var gd, ge, mF, br, mG, mH, dc, mI, mJ, mK, mL, gf, al, mM, mN, mO int32
	var mP, mQ, dd, gg, gh, gi, gj, gk, mR, mS, gl, gm, mT, mU, aK, de int32
	var gn, mV, mW, gp, mX, mY, mZ, aL, gq, gr, gs, gt, gu, gv, gw, aX int32
	var m0, m1, gx, gy, m2, gz, m3, gA, m4, m5, O, aY, gB, gC, m6, m7 int32
	var gD, m8, m9, na, P, df, nb, gE, nc, nd, ne, nf, ng, nh, ni, nj int32
	var nk, nl, nm, ce, gF, gG, nn, no, bs, dg, gH, gI, gJ, np, nq, Z int32
	var gK, gL, gM, gN, gO, gP, dh, nr, ns, nt, nu, gQ, gR, gS, gT, gU int32
	var bt, gV, nv, nw, gW, nx, gX, ny, nz, am, nA, gY, nB, gZ, nC, nD int32
	var T, g0, g1, nE, bu, nF, nG, di, nH, nI, nJ, an, nK, nL, nM, nN int32
	var nO, dj, g2, g3, g4, nP, bv, g5, g6, g7, nQ, g8, nR, g9, ha, nS int32
	var nT, aa, hb, hc, cf, hd, nU, nV, nW, nX, he, hf, hg, hh, hi, hj int32
	var bw, aZ, nY, nZ, V, n0, bx, dk, n1, n2, n3, dl, hk, n4, dm, n5 int32
	var by, hl, hm, n6, n7, n8, cg, dn, hn, bz, ho, n9, hp, oa, do, ob int32
	var bA, hq, hr, oc, od, oe, ch, dp, ci, of, og, dq, bB, hs, ht, dr int32
	var ds, dt, hu, hv, cj, ck, ay, oh, hw, ab, hx, hy, du, hz, hA, dv int32
	var oi, oj, ok, ol, hB, hC, hD, hE, hF, hG, hH, om, dw, on, oo, hI int32
	var a0, op, oq, or, os, hJ, hK, hL, bC, cl, hM, ot, dx, hN, ou, ov int32
	var a1, hO, hP, Q, a2, cm, ow, ox, W, oy, cn, oz, oA, oB, hQ, ao int32
	var oC, bD, oD, oE, oF, dy, hR, hS, oG, oH, ac, hT, hU, hV, oI, oJ int32
	var oK, oL, hW, hX, hY, hZ, h0, h1, oM, dz, oN, bE, h2, h3, oO, oP int32
	var oQ, h4, dA, h5, h6, az, oR, oS, co, dB, h7, h8, h9, ia, bF, a3 int32
	var ib, ic, id, ad, ie, ig, ih, ii, cp, ij, oT, oU, oV, oW, ik, il int32
	var im, in, io, ip, iq, cq, ir, oX, oY, dC, is, it, oZ, aM, dD, o0 int32
	var o1, o2, iu, o3, o4, iv, iw, ix, iy, iz, a4, iA, iB, iC, iD, o5 int32
	var o6, dE, bG, iE, iF, dF, dG, iG, iH, cr, aA, cs, o7, o8, o9, aB int32
	var iI, a5, pa, iJ, iK, iL, iM, iN, iO, iP, ct, iQ, iR, iS, aC, pb int32
	var pc, cu, dH, iT, iU, iV, iW, bH, a6, iX, iY, iZ, ae, i0, i1, i2 int32
	var i3, dI, i4, pd, pe, pf, pg, i5, i6, i7, i8, i9, ja, cv, a7, ph int32
	var pi, R, pj, pk, dJ, pl, bI, dK, pm, pn, po, dL, aN, dM, jb, jc int32
	var jd, pp, bJ, je, pq, pr, ps, dN, jf, jg, pt, cw, dO, pu, pv, pw int32
	var jh, px, py, ji, jj, jk, jl, jm, a8, jn, jo, jp, jq, dP, jr, js int32
	var pz, pA, a9, bK, jt, ju, dQ, dR, jv, jw, cx, bL, aD, cy, pB, pC int32
	var bM, jx, pD, jy, ba, jz, jA, dS, jB, jC, jD, jE, jF, bb, jG, jH int32
	var aO, jI, pE, pF, pG, jJ, jK, jL, jM, pH, pI, bc, bN, jN, jO, dT int32
	var dU, jP, jQ, cz, bO, aE, cA, pJ, pK, pL, aF, jR, jS, bd, dV, jT int32
	var jU, jV, jW, jX, jY, jZ, v, w, j0, be, j1, j2, aP, bf, j3, bP int32
	var bQ, j4, K, L, j5, e, f, g, h, ap, aq, bR, aQ, aR, af, p int32
	var x, y, q, r, z, A, B, C, D, E, F, G, H, cB, j6, j7 int32
	var j8, j9, cC, ka, kb, cD, kc, kd, ke, kf, cE, kg, kh, ki, kj, kk int32
	var kl, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, km, kn, ko, kp, kq int32
	var kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF int32
	var pM, pN, kG, dW, pO, kH, dX, pP float64
	_, _, _ = lp, lN, l5
	bg = 0
	kI = m.G0
	b = kI - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bg
	cF = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kJ
	dY = 420
	kK = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[123])))
	kL = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[124])))
	aS = Fn3292(m, kK, b+48, 1, kL, 2)
	a = m.M
	if aS != 0 {
		goto bF
	}
	S = 0
	p = bg
	x = S
	y = dY
	q = S
	r = S
	z = S
	A = S
	B = S
	C = S
	D = S
	E = S
	F = S
	G = S
	H = S
c:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cB == 0 {
		goto t
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < j6 {
		goto t
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = j7
	if j7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
t:
	if r == 0 {
		goto u
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < j8 {
		goto u
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = j9
	if j9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cC == 0 {
		goto v
	}
	ka = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ka {
		goto v
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = kb
	if kb != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
v:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cD == 0 {
		goto w
	}
	kc = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < kc {
		goto w
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = kd
	if kd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
w:
	if q == 0 {
		goto x
	}
	ke = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ke {
		goto x
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kf
	if kf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cE == 0 {
		goto y
	}
	kg = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < kg {
		goto y
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = kh
	if kh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
y:
	if p == 0 {
		goto z
	}
	ki = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ki {
		goto z
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = kj
	if kj != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	kk = m.G1
	Fn3304(m, kk+54452, y, kk+2006)
	a = m.M
	kl = 0
	bS = x
	bT = z
	bU = A
	bV = B
	bW = C
	bX = D
	bY = E
	bZ = F
	b0 = G
	b1 = H
bG:
	if b1 == 0 {
		goto A
	}
	km = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < km {
		goto A
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = kn
	if kn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
A:
	if b0 == 0 {
		goto B
	}
	ko = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ko {
		goto B
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = kp
	if kp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
B:
	if bZ == 0 {
		goto C
	}
	kq = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < kq {
		goto C
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = kr
	if kr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
C:
	if bY == 0 {
		goto D
	}
	ks = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ks {
		goto D
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = kt
	if kt != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
D:
	if bX == 0 {
		goto E
	}
	ku = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ku {
		goto E
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = kv
	if kv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
E:
	if bW == 0 {
		goto F
	}
	kw = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < kw {
		goto F
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = kx
	if kx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
F:
	if bV == 0 {
		goto G
	}
	ky = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ky {
		goto G
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = kz
	if kz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
G:
	if bS == 0 {
		goto H
	}
	kA = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < kA {
		goto H
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = kB
	if kB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
H:
	if bU == 0 {
		goto I
	}
	kC = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < kC {
		goto I
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = kD
	if kD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
I:
	if bT == 0 {
		goto J
	}
	kE = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < kE {
		goto J
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = kF
	if kF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
J:
	m.G0 = b + 128
	return kl
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aS
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	kM = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[122])))
	aG = Fn3293(m, aS, kN)
	a = m.M
	if aG == I {
		p = I
		x = I
		y = dY
		q = I
		r = I
		z = I
		A = I
		B = I
		C = I
		D = I
		E = I
		F = I
		G = I
		H = I
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aG)))
	kO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if kO != 0 {
		cH = cG
		b2 = 0
		goto ae
	}
	if cG <= 1073741823 {
		goto bH
	}
	n = aG
K:
	d1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < d1 {
		goto af
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = d2
	if d2 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
af:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d3
	d4 = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[125])))
	cI = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[126])))
	kQ = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, kP, cI, kQ)
	a = m.M
	if bh == d3 {
		goto bI
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < d5 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = d5 + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bh
	ar = bh
bK:
	kU = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	kV = m.G22
	if kU == kV {
		goto bL
	}
	bi = ar
	aT = 0
	ec = b + 52
	ed = -2147483648
bM:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aT
	s = Fn3295(m, bi, ec, ed, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = s
	if aT == cL {
		goto L
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ee {
		goto L
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ef
	if ef != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
L:
	eg = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eg {
		goto ag
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = eh
	if eh != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ag:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ei
	if s != 0 {
		goto bN
	}
	cM = ei
ah:
	U = 0
	p = cM
	x = U
	y = 422
	q = U
	r = U
	z = U
	A = U
	B = U
	C = U
	D = U
	E = U
	F = U
	G = U
	H = n
	goto c
ae:
	if 1073741823 < cH {
		n = b2
		goto K
	}
	d0 = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d0
	if d0 != 0 {
		n = b2
		goto K
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	n = b2
	goto K
bH:
	dZ = cG + 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dZ
	cH = dZ
	b2 = aG
	goto ae
bN:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cN
	ej = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[125])))
	cO = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[127])))
	kX = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, kW, cO, kX)
	a = m.M
	if bj == cN {
		goto bO
	}
	ek = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ek {
		ag = bj
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = ek + 1
	ag = bj
ai:
	k1 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	k2 = m.G22
	if k1 == k2 {
		goto bP
	}
	er = 0
	bk = ag
	es = b + 52
	et = -2147483648
bQ:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = er
	k3 = Fn3295(m, bk, es, et, cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k3
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if b5 == cQ {
		goto M
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < eu {
		goto M
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = ev
	if ev != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
M:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aH
	ew = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ew {
		goto aj
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = ex
	if ex != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aj:
	aU = 424
	i = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if i == 0 {
		aQ = aH
		aR = aU
		goto h
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k4 = m.G23
	if ey != k4 {
		goto bR
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k5 = m.G23
	if b6 != k5 {
		goto bS
	}
	pM = *(*float64)(unsafe.Add(a, uint32(i)+8))
	pN = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	k6 = m.Env.PyFloat_FromDouble(m, base.F64_add(pM, pN))
	a = m.M
	X = k6
f:
	if X == 0 {
		aQ = aH
		aR = aU
		goto h
	}
	e0 = X
bT:
	lP = *(*int32)(unsafe.Add(a, uint32(i)))
	cU = lP
	b7 = e0
bU:
	if 1073741823 < cU {
		o = b7
		goto m
	}
	e1 = cU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e1
	if e1 != 0 {
		o = b7
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	o = b7
m:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e2
	j = m.Env.PyDict_New(m)
	a = m.M
	if j != 0 {
		goto bV
	}
	ah = 0
	p = e2
	x = ah
	y = 426
	q = ah
	r = ah
	z = ah
	A = ah
	B = ah
	C = ah
	D = ah
	E = ah
	F = o
	G = s
	H = n
	goto c
bI:
	d6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d6 == 0 {
		goto ak
	}
	kR = m.G17
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = m.Env.PyErr_GivenExceptionMatches(m, d6, kS)
	a = m.M
	if kT != 0 {
		goto bW
	}
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d7
	cM = d7
	goto ah
ak:
	cJ = Fn3307(m, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cJ
	if cJ != 0 {
		ar = cJ
		goto bK
	}
	cM = 0
	goto ah
bW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
bL:
	b3 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < d8 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = d8 + 1
bX:
	d9 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < d9 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = d9 + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b3
	ea = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ea {
		goto al
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eb
	if eb != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
al:
	bi = b3
	aT = cK
	ec = b + 48
	ed = 1
	goto bM
h:
	af = 0
	p = aQ
	x = af
	y = aR
	q = af
	r = af
	z = af
	A = af
	B = af
	C = af
	D = af
	E = af
	F = af
	G = s
	H = n
	goto c
am:
	aQ = 0
	aR = 424
	goto h
bO:
	el = m.Env.PyErr_Occurred(m)
	a = m.M
	if el == 0 {
		goto bZ
	}
	kY = m.G17
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	k0 = m.Env.PyErr_GivenExceptionMatches(m, el, kZ)
	a = m.M
	if k0 == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bZ:
	em = Fn3307(m, cO)
	a = m.M
	if em == 0 {
		goto am
	}
	ag = em
	goto ai
bP:
	b4 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b4
	cP = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	en = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < en {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = en + 1
b0:
	eo = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < eo {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = eo + 1
b1:
	ep = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ep {
		goto an
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eq
	if eq != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
an:
	er = b4
	bk = cP
	es = b + 48
	et = 1
	goto bQ
ao:
	*(*int32)(unsafe.Add(a, uint32(i))) = cT
	cU = cT
	b7 = i
	goto bU
n:
	e0 = l1
	goto bT
N:
	*(*int32)(unsafe.Add(a, uint32(l1))) = cS + 1
	goto n
bR:
	lq = m.G24
	if ey != lq {
		goto b2
	}
	cR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lr = m.G24
	if cR != lr {
		goto b3
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(eJ) {
		goto b4
	}
	ls = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eK = ls * (1 - eJ&3)
	if eK != 0 {
		goto b5
	}
	eL = *(*int32)(unsafe.Add(a, uint32(i)))
	if eL <= 1073741823 {
		goto b6
	}
	o = i
	goto m
bS:
	k7 = m.G24
	if b6 != k7 {
		goto b7
	}
	ez = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 15 < uint32(ez) {
		goto b8
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eA = k8 * (1 - ez&3)
	if eA != 0 {
		goto b9
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eB < 1073741824 {
		cS = eB
		goto N
	}
	goto n
b7:
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+87)))
	if lb&1 == 0 {
		goto O
	}
	lc = m.G23
	eC = *(*int32)(unsafe.Add(a, uint32(lc)+48))
	if eC == 0 {
		goto O
	}
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	if eD == 0 {
		goto O
	}
	ld = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, l1, i)
	a = m.M
	X = ld
	goto f
P:
	pO = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	la = m.Env.PyFloat_FromDouble(m, base.F64_add(dW, pO))
	a = m.M
	X = la
	goto f
b9:
	dW = base.F64_convert_i32_s(eA)
	goto P
b8:
	kG = m.Env.PyLong_AsDouble(m, i)
	a = m.M
	if base.F64_ne(kG, float64(-1)) != 0 {
		dW = kG
		goto P
	}
	k9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k9 != 0 {
		aQ = aH
		aR = aU
		goto h
	}
	dW = float64(-1)
	goto P
O:
	eE = *(*int32)(unsafe.Add(a, uint32(b6)+48))
	if eE == 0 {
		goto o
	}
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	if eF == 0 {
		goto o
	}
	le = m.G34
	eG = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, l1, i)
	a = m.M
	if le != eG {
		X = eG
		goto f
	}
	lf = m.G34
	eH = *(*int32)(unsafe.Add(a, uint32(lf)))
	if 1073741823 < eH {
		goto o
	}
	lg = m.G34
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(lg))) = eI
	if eI != 0 {
		goto o
	}
	lh = m.G34
	m.Env.X_Py_Dealloc(m, lh)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 43
	li = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lj = *(*int32)(unsafe.Add(a, uint32(li)+12))
	lk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ll
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lj
	lm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 48
	ln = m.G13
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	lp = m.Env.PyErr_Format(m, lo, lm+104640, b+16)
	a = m.M
	aQ = aH
	aR = aU
	goto h
b2:
	lO = m.Env.PyNumber_Add(m, l1, i)
	a = m.M
	X = lO
	goto f
Q:
	eV = *(*int32)(unsafe.Add(a, uint32(cR)+48))
	if eV == 0 {
		goto p
	}
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	if eW == 0 {
		goto p
	}
	lC = m.G34
	eX = m.T0[eW].(func(*base.Module, int32, int32) int32)(m, l1, i)
	a = m.M
	if lC != eX {
		X = eX
		goto f
	}
	lD = m.G34
	eY = *(*int32)(unsafe.Add(a, uint32(lD)))
	if 1073741823 < eY {
		goto p
	}
	lE = m.G34
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(lE))) = eZ
	if eZ != 0 {
		goto p
	}
	lF = m.G34
	m.Env.X_Py_Dealloc(m, lF)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 43
	lG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+12))
	lI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = lJ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lH
	lK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 48
	lL = m.G13
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	lN = m.Env.PyErr_Format(m, lM, lK+104640, b+32)
	a = m.M
	aQ = aH
	aR = aU
	goto h
b3:
	ly = m.G23
	if cR != ly {
		goto Q
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(eS) {
		goto ca
	}
	lz = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eT = lz * (1 - eS&3)
	if eT != 0 {
		goto cb
	}
	eU = *(*int32)(unsafe.Add(a, uint32(i)))
	if eU <= 1073741823 {
		goto cc
	}
	o = i
	goto m
ap:
	lw = m.G24
	eQ = *(*int32)(unsafe.Add(a, uint32(lw)+48))
	if eQ == 0 {
		goto Q
	}
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if eR == 0 {
		goto Q
	}
	lx = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, l1, i)
	a = m.M
	X = lx
	goto f
b4:
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if lv&1 == 0 {
		goto ap
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eP < 1073741824 {
		cS = eP
		goto N
	}
	goto n
b5:
	eM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 15 < uint32(eM) {
		goto ap
	}
	lt = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eN = lt * (1 - eM&3)
	if eN != 0 {
		goto cd
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= eO {
		goto n
	}
	cS = eO
	goto N
b6:
	cT = eL + 1
	goto ao
cd:
	lu = m.Env.PyLong_FromSsize_t(m, eN+eK)
	a = m.M
	X = lu
	goto f
R:
	pP = *(*float64)(unsafe.Add(a, uint32(i)+8))
	lB = m.Env.PyFloat_FromDouble(m, base.F64_add(dX, pP))
	a = m.M
	X = lB
	goto f
cb:
	dX = base.F64_convert_i32_s(eT)
	goto R
ca:
	kH = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(kH, float64(-1)) != 0 {
		dX = kH
		goto R
	}
	lA = m.Env.PyErr_Occurred(m)
	a = m.M
	if lA != 0 {
		aQ = aH
		aR = aU
		goto h
	}
	dX = float64(-1)
	goto R
cc:
	cT = eU + 1
	goto ao
bV:
	e3 = 0
	J = m.Env.PySet_New(m, e3)
	a = m.M
	if J == 0 {
		as = 0
		p = e3
		x = as
		y = 427
		q = as
		r = as
		z = as
		A = as
		B = as
		C = as
		D = as
		E = j
		F = o
		G = s
		H = n
		goto c
	}
	e4 = 0
	t = m.Env.PyList_New(m, e4)
	a = m.M
	if t == 0 {
		aI = 0
		p = e4
		x = aI
		y = 428
		q = aI
		r = aI
		z = aI
		A = aI
		B = aI
		C = aI
		D = J
		E = j
		F = o
		G = s
		H = n
		goto c
	}
	e5 = 0
	N = m.Env.PyList_New(m, e5)
	a = m.M
	if N == 0 {
		aV = 0
		p = e5
		x = aV
		y = 429
		q = aV
		r = aV
		z = aV
		A = aV
		B = aV
		C = t
		D = J
		E = j
		F = o
		G = s
		H = n
		goto c
	}
	e6 = 0
	lQ = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[128])))
	e7 = m.Env.PySequence_Contains(m, l0, lR)
	a = m.M
	if e6 <= e7 {
		goto ce
	}
	ap = e6
	aq = 431
g:
	bR = 0
	p = ap
	x = bR
	y = aq
	q = bR
	r = bR
	z = bR
	A = bR
	B = N
	C = t
	D = J
	E = j
	F = o
	G = s
	H = n
	goto c
ce:
	if e7 != 1 {
		goto cf
	}
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cV
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[129])))
	ai = Fn3294(m, lT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
	bl = 433
	if ai == cV {
		ap = cV
		aq = bl
		goto g
	}
	lU = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	lV = m.G22
	if lU == lV {
		goto cg
	}
	bm = ai
	fc = -2147483647
	fd = b + 52
	cW = 0
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cW
	lW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lW
	fe = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lX
	at = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	if at == 0 {
		goto ci
	}
	ff = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ff {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = ff + 1
cj:
	bn = m.Env.PyObject_Vectorcall(m, bm, fd, fc, at)
	a = m.M
	Fn3280(m, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fg = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fg {
		goto aq
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fh
	if fh != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	fi = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fi {
		goto ar
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fj
	if fj != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ar:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ca
	if bn != 0 {
		goto ck
	}
ci:
	ap = 0
	aq = bl
	goto g
cf:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fm
	lY = m.G5
	if l0 != lY {
		goto cl
	}
	fn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = fn + 14935
	lZ = m.G4
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l5 = m.Env.PyErr_Format(m, l4, fn+104551, b)
	a = m.M
	ap = fm
	aq = 437
	goto g
cg:
	b8 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < e8 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = e8 + 1
cm:
	e9 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < e9 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = e9 + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
	fa = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fa {
		goto as
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fb
	if fb != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
as:
	bm = b9
	fc = 2
	fd = b + 48
	cW = b8
	goto ch
ck:
	cX = 0
	Fn3337(m, bn, cX, cX, cX)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fk {
		ap = ca
		aq = bl
		goto g
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fl
	if fl != 0 {
		ap = ca
		aq = bl
		goto g
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	ap = ca
	aq = bl
	goto g
cl:
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l6 = m.G10
	l7 = m.G1
	if fo == l6 {
		goto co
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[132])))
	l8 = m.G38
	if fo != l8 {
		goto cp
	}
co:
	l9 = m.Env.PyDict_Size(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l9
	fq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fq {
		au = l0
		aW = 1
		goto j
	}
	fr = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fq + fr
	au = l0
	aW = fr
j:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	if au != 0 {
		Y = au
		fw = aW
		goto at
	}
	ap = 0
	aq = 437
	goto g
at:
	c1 = b + 96
	c2 = b + 52
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	l = u
	k = u
d:
	fx = 0
	md = *(*int32)(unsafe.Add(a, uint32(b)+108))
	me = Fn3422(m, Y, md, b+120, b+116, b+112, fw)
	a = m.M
	switch me + 1 {
	case 0:
		p = u
		x = l
		y = 437
		q = fx
		r = Y
		z = fx
		A = k
		B = N
		C = t
		D = J
		E = j
		F = o
		G = s
		H = n
		goto c
	case 1:
		goto cq
	default:
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if l == 0 {
		goto S
	}
	fy = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fy {
		goto S
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fz
	if fz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fA
	d = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if k == fA {
		goto T
	}
	fB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fB {
		goto T
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fC
	if fC != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	mf = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[133])))
	mg = m.G5
	if bo != mg {
		goto cr
	}
	mh = m.G5
	if c == mh {
		l = c
		k = d
		goto d
	}
U:
	ga = 438
	ak = m.Env.PyObject_RichCompare(m, c, bo, int32(2))
	a = m.M
	if ak == 0 {
		K = u
		L = ga
		goto e
	}
	mA = m.G12
	if ak == mA {
		goto au
	}
	mB = m.G11
	if ak == mB {
		goto au
	}
	mC = m.G5
	if ak != mC {
		goto cs
	}
au:
	mD = m.G12
	db = base.B2i32(ak == mD)
ct:
	gb = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gb {
		goto av
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gc
	if gc != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
av:
	gd = 0
	if db < gd {
		v = ga
		w = gd
		goto b
	}
	ge = db
cu:
	if ge != 0 {
		l = c
		k = d
		goto d
	}
	mF = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[134])))
	mG = m.G5
	if br != mG {
		goto cv
	}
	mH = m.G5
	if c == mH {
		l = c
		k = d
		goto d
	}
V:
	gf = 438
	al = m.Env.PyObject_RichCompare(m, c, br, int32(2))
	a = m.M
	if al == 0 {
		K = u
		L = gf
		goto e
	}
	mM = m.G12
	if al == mM {
		goto aw
	}
	mN = m.G11
	if al == mN {
		goto aw
	}
	mO = m.G5
	if al != mO {
		goto cw
	}
aw:
	mP = m.G12
	dd = base.B2i32(al == mP)
cx:
	gg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gg {
		goto ax
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gh
	if gh != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ax:
	gi = 0
	if dd < gi {
		v = gf
		w = gi
		goto b
	}
	gj = dd
cy:
	if gj != 0 {
		l = c
		k = d
		goto d
	}
	gk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mR = *(*int32)(unsafe.Add(a, uint32(gk)+84))
	if -1 < mR {
		goto q
	}
	mS = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[135])))
	gm = *(*int32)(unsafe.Add(a, uint32(gk)+72))
	if gm == 0 {
		goto cz
	}
	mT = m.T0[gm].(func(*base.Module, int32, int32) int32)(m, d, gl)
	a = m.M
	aK = mT
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aK
	de = 442
	if aK == 0 {
		K = u
		L = de
		goto e
	}
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mV = m.G10
	mW = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[135])))
	if gn == mV {
		goto cB
	}
	mX = m.G38
	if gn != mX {
		goto cC
	}
cB:
	mY = Fn3457(m, l0, gp)
	a = m.M
	aL = mY
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	if aL == 0 {
		K = u
		L = de
		goto e
	}
	gq = 0
	gr = Fn3460(m, aK, aL)
	a = m.M
	if gr < gq {
		v = de
		w = gq
		goto b
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gs {
		goto ay
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gt
	if gt != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	gu = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gu {
		goto az
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gv
	if gv != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
az:
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gw
	if gr == gw {
		goto q
	}
	aX = 0
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[136])))
	gx = m.Env.PySequence_Contains(m, l0, m1)
	a = m.M
	if aX <= gx {
		goto cE
	}
	gy = 0
	e = gy
	f = 443
	g = gy
	h = aX
a:
	p = e
	x = c
	y = f
	q = g
	r = Y
	z = h
	A = d
	B = N
	C = t
	D = J
	E = j
	F = o
	G = s
	H = n
	goto c
aA:
	Y = aJ
	fw = 0
	goto at
cp:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cY
	if fp == cY {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	aJ = m.Env.PyObject_VectorcallMethod(m, fp, b+48, int32(-2147483647), int32(0))
	a = m.M
	if aJ != 0 {
		goto cG
	}
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fs
	ap = fs
	aq = 437
	goto g
cF:
	mc = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	au = mc
	aW = cY
	goto j
cG:
	ft = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	ma = m.G32
	if ft == ma {
		goto aA
	}
	mb = m.G37
	if ft == mb {
		goto aA
	}
	cZ = m.Env.PyObject_GetIter(m, aJ)
	a = m.M
	c0 = 0
	fu = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fu {
		au = cZ
		aW = c0
		goto j
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fv
	if fv != 0 {
		au = cZ
		aW = c0
		goto j
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	au = cZ
	aW = c0
	goto j
e:
	j5 = 0
	e = K
	f = L
	g = j5
	h = j5
	goto a
k:
	j4 = 0
	e = j4
	f = bP
	g = j4
	h = bQ
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aP
	j3 = 0
	e = aP
	f = bf
	g = j3
	h = j3
	goto a
cH:
	be = 0
	Fn3337(m, bd, be, be, be)
	a = m.M
	j1 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < j1 {
		aP = be
		bf = aZ
		goto i
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = j2
	if j2 != 0 {
		aP = be
		bf = aZ
		goto i
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	aP = be
	bf = aZ
	goto i
b:
	j0 = 0
	e = j0
	f = v
	g = w
	h = j0
	goto a
aB:
	jI = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pE
	pF = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pF
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aO
	pG = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	jJ = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	jK = Fn3406(m, b+48, 3, pG+89, jJ<<25>>31+int32(uint32(jJ)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jK
	if jK != 0 {
		goto cI
	}
	e = bw
	f = 454
	g = V
	h = 0
	goto a
aC:
	e = cv
	f = 461
	g = R
	h = 0
	goto a
cJ:
	dO = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pu
	pv = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pv
	pw = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pw
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	jh = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cw
	px = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	py = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	ji = *(*int32)(unsafe.Add(a, uint32(cw)+16))
	jj = 25
	jk = 31
	jl = 2
	jm = 7
	a8 = Fn3406(m, b+48, 5, px+py+87, ji<<(uint(jj)%32)>>(uint(jk)%32)+int32(uint32(ji)>>(uint(jl)%32))&jm|(jh<<(uint(jj)%32)>>(uint(jk)%32)+int32(uint32(jh)>>(uint(jl)%32))&jm))
	a = m.M
	if a8 != 0 {
		goto cK
	}
	jn = 0
	e = jn
	f = 460
	g = R
	h = jn
	goto a
cq:
	fD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fD {
		goto aD
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fE
	if fE != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	mm = m.Env.PyDict_Size(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = mm
	fF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fF {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fF + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	av = l
cM:
	cb = 0
	mn = *(*int32)(unsafe.Add(a, uint32(b)+120))
	fG = 1
	mo = Fn3422(m, j, mn, b+108, b+124, cb, fG)
	a = m.M
	switch mo + fG {
	case 0:
		p = cb
		x = av
		y = 485
		q = cb
		r = j
		z = cb
		A = k
		B = N
		C = t
		D = J
		E = j
		F = o
		G = s
		H = n
		goto c
	case 1:
		goto cN
	default:
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if av == 0 {
		goto W
	}
	fH = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fH {
		goto W
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fI
	if fI != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
W:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c5
	mp = m.Env.PyObject_DelItem(m, l0, c4)
	a = m.M
	if c5 <= mp {
		av = c4
		goto cM
	}
	fJ = 0
	p = c5
	x = c4
	y = 486
	q = fJ
	r = j
	z = fJ
	A = k
	B = N
	C = t
	D = J
	E = j
	F = o
	G = s
	H = n
	goto c
cr:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mi = m.G23
	if c3 == mi {
		goto U
	}
	mj = m.G24
	if c3 != mj {
		goto cO
	}
	if c == bo {
		l = c
		k = d
		goto d
	}
	goto U
cO:
	mk = m.G25
	if c3 != mk {
		goto U
	}
	if c == bo {
		l = c
		k = d
		goto d
	}
	ml = m.Env.PyUnicode_Equal(m, c, bo)
	a = m.M
	ge = base.B2i32(ml != 0)
	goto cu
cN:
	fK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fK {
		goto aE
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fL
	if fL != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aE:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fM
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[141])))
	aj = Fn3294(m, mr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aj
	fN = 488
	if aj != 0 {
		goto cP
	}
	c8 = fM
	c9 = fN
	da = 0
aF:
	f9 = 0
	p = c8
	x = av
	y = c9
	q = da
	r = f9
	z = f9
	A = k
	B = N
	C = t
	D = J
	E = j
	F = o
	G = s
	H = n
	goto c
cQ:
	kl = f0
	bS = av
	bT = 0
	bU = k
	bV = N
	bW = t
	bX = J
	bY = j
	bZ = o
	b0 = s
	b1 = n
	goto bG
cP:
	fO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fO {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fO + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	fP = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ms
	c6 = 0
	mt = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[142])))
	bp = m.Env.PyObject_VectorcallMethod(m, mt, b+48, int32(-2147483646), c6)
	a = m.M
	Fn3280(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c6
	if bp == 0 {
		c8 = c6
		c9 = 495
		da = 0
		goto aF
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fQ {
		goto aG
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fR
	if fR != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aG:
	mu = m.G5
	mv = m.G12
	mw = m.G11
	if bp == mu {
		goto cS
	}
	aw = mv
cT:
	fS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fS {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = fS + 1
cU:
	mx = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	my = m.G22
	if mx == my {
		goto cV
	}
	fX = -2147483648
	c7 = 0
	bq = aj
	fY = b + 48 | 4
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c7
	mz = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ax
	if ax == 0 {
		f8 = aw
		goto cX
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fZ {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = fZ + 1
cY:
	f0 = m.Env.PyObject_Vectorcall(m, bq, fY, fX, ax)
	a = m.M
	Fn3280(m, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	f1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < f1 {
		goto aH
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = f2
	if f2 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aH:
	f3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < f3 {
		goto aI
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = f4
	if f4 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aI:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < f6 {
		goto aJ
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = f7
	if f7 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	if f0 != 0 {
		goto cQ
	}
	f8 = f5
cX:
	c8 = 0
	c9 = fN
	da = f8
	goto aF
cS:
	aw = mw
	goto cT
cV:
	cc = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	fT = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < fT {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = fT + 1
cZ:
	fU = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < fU {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = fU + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cd
	fV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fV {
		goto aK
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fW
	if fW != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aK:
	fX = 1
	c7 = cc
	bq = cd
	fY = b + 48
	goto cW
cs:
	mE = m.Env.PyObject_IsTrue(m, ak)
	a = m.M
	db = mE
	goto ct
cv:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mI = m.G23
	if dc == mI {
		goto V
	}
	mJ = m.G24
	if dc != mJ {
		goto c1
	}
	if c == br {
		l = c
		k = d
		goto d
	}
	goto V
c1:
	mK = m.G25
	if dc != mK {
		goto V
	}
	if c == br {
		l = c
		k = d
		goto d
	}
	mL = m.Env.PyUnicode_Equal(m, c, br)
	a = m.M
	gj = base.B2i32(mL != 0)
	goto cy
cw:
	mQ = m.Env.PyObject_IsTrue(m, al)
	a = m.M
	dd = mQ
	goto cx
q:
	bt = 448
	gV = 0
	nv = m.Env.PyObject_IsInstance(m, d, o)
	a = m.M
	switch nv + 1 {
	case 0:
		p = u
		x = c
		y = bt
		q = gV
		r = Y
		z = gV
		A = d
		B = N
		C = t
		D = J
		E = j
		F = o
		G = s
		H = n
		goto c
	case 1:
		goto c2
	default:
	}
c3:
	nQ = m.Env.PySet_Add(m, J, c)
	a = m.M
	if nQ != -1 {
		l = c
		k = d
		goto d
	}
	K = u
	L = 449
	goto e
cz:
	mU = m.Env.PyObject_GetAttr(m, d, gl)
	a = m.M
	aK = mU
	goto cA
cC:
	mZ = m.Env.PyObject_GetItem(m, l0, gp)
	a = m.M
	aL = mZ
	goto cD
cE:
	if gx != 1 {
		goto q
	}
	m2 = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[136])))
	m3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(m3)+72))
	if gA == 0 {
		goto c4
	}
	m4 = m.T0[gA].(func(*base.Module, int32, int32) int32)(m, d, gz)
	a = m.M
	O = m4
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = O
	aY = 444
	if O == 0 {
		bP = aY
		bQ = aX
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	gB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gB {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = gB + 1
c6:
	gC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m6 = m.G10
	m7 = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[136])))
	if gC == m6 {
		goto c7
	}
	m8 = m.G38
	if gC != m8 {
		goto c8
	}
c7:
	m9 = Fn3457(m, l0, gD)
	a = m.M
	P = m9
c9:
	if P == 0 {
		bP = aY
		bQ = aX
		goto k
	}
	df = *(*int32)(unsafe.Add(a, uint32(P)+4))
	nb = m.G25
	if df != nb {
		goto da
	}
	gE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gE {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = gE + 1
db:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
dc:
	gF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gF {
		goto aL
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gG
	if gG != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aL:
	nn = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[138])))
	bs = Fn3424(m, b+104, no)
	a = m.M
	if bs == 0 {
		bP = aY
		bQ = aX
		goto k
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gH = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < gH {
		goto aM
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = gI
	if gI != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
aM:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gJ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bs
	np = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	Z = m.Env.PyObject_VectorcallMethod(m, nq, b+48, int32(-2147483646), gJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	gK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gK {
		goto aN
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gL
	if gL != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	gM = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gM {
		goto aO
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gN
	if gN != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aO:
	gO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gO {
		goto aP
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gP
	if gP != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aP:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dh
	if Z == dh {
		v = aY
		w = dh
		goto b
	}
	nr = m.G12
	if Z == nr {
		goto aQ
	}
	ns = m.G11
	if Z == ns {
		goto aQ
	}
	nt = m.G5
	if Z != nt {
		goto dd
	}
aQ:
	nu = m.G12
	gS = base.B2i32(Z == nu)
de:
	gT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gT {
		goto aR
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gU
	if gU != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if gS != 0 {
		l = c
		k = d
		goto d
	}
	goto q
c4:
	m5 = m.Env.PyObject_GetAttr(m, d, gz)
	a = m.M
	O = m5
	goto c5
c8:
	na = m.Env.PyObject_GetItem(m, l0, gD)
	a = m.M
	P = na
	goto c9
da:
	nc = m.G24
	if df != nc {
		goto df
	}
	nd = m.G24
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+44))
	nf = m.T0[ne].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	ce = nf
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ce
	if ce != 0 {
		goto dc
	}
	e = 0
	f = aY
	g = P
	h = aX
	goto a
df:
	ng = m.G23
	if df == ng {
		nh = m.G23
		ni = *(*int32)(unsafe.Add(a, uint32(nh)+44))
		nj = m.T0[ni].(func(*base.Module, int32) int32)(m, P)
		a = m.M
		ce = nj
		goto aS
	}
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[145])))
	nm = m.Env.PyObject_Format(m, P, nl)
	a = m.M
	ce = nm
	goto aS
dd:
	gQ = 0
	gR = m.Env.PyObject_IsTrue(m, Z)
	a = m.M
	if gR < gQ {
		v = aY
		w = gQ
		goto b
	}
	gS = gR
	goto de
dg:
	g8 = 0
	nR = m.Env.PyObject_IsInstance(m, d, n)
	a = m.M
	switch nR + 1 {
	case 0:
		p = u
		x = c
		y = 451
		q = g8
		r = Y
		z = g8
		A = d
		B = N
		C = t
		D = J
		E = j
		F = o
		G = s
		H = n
		goto c
	case 1:
		goto dh
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	g9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g9 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g9 + 1
di:
	ha = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nS
	nT = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	aa = m.Env.PyObject_VectorcallMethod(m, nT, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aa
	hb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hb {
		goto aT
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hc
	if hc != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aT:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cf
	hd = 452
	if aa == cf {
		v = hd
		w = cf
		goto b
	}
	nU = m.G12
	if aa == nU {
		goto aU
	}
	nV = m.G11
	if aa == nV {
		goto aU
	}
	nW = m.G5
	if aa != nW {
		goto dj
	}
aU:
	nX = m.G12
	hg = base.B2i32(aa == nX)
dk:
	hh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hh {
		goto aV
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hi
	if hi != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aV:
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hj
	if hg == hj {
		goto dl
	}
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bw
	aZ = 453
	nY = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[129])))
	V = Fn3294(m, nZ)
	a = m.M
	if V == bw {
		K = bw
		L = aZ
		goto e
	}
	n0 = m.G1
	bx = m.Env.PyObject_Repr(m, c)
	a = m.M
	if bx != 0 {
		goto dm
	}
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dk
	e = dk
	f = 455
	g = V
	h = dk
	goto a
c2:
	nw = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[147])))
	nx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(nx)+72))
	if gX == 0 {
		goto dn
	}
	ny = m.T0[gX].(func(*base.Module, int32, int32) int32)(m, d, gW)
	a = m.M
	am = ny
do:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	if am == 0 {
		K = u
		L = bt
		goto e
	}
	nA = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[135])))
	nB = *(*int32)(unsafe.Add(a, uint32(am)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(nB)+72))
	if gZ == 0 {
		goto dp
	}
	nC = m.T0[gZ].(func(*base.Module, int32, int32) int32)(m, am, gY)
	a = m.M
	T = nC
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = T
	if T == 0 {
		K = u
		L = bt
		goto e
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g0 {
		goto aW
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = g1
	if g1 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	nE = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[148])))
	nF = m.G5
	if bu != nF {
		goto dr
	}
	nG = m.G5
	if T != nG {
		goto r
	}
	bv = 1
s:
	g5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < g5 {
		goto aX
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = g6
	if g6 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aX:
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g7
	if bv == g7 {
		goto dg
	}
	goto c3
dn:
	nz = m.Env.PyObject_GetAttr(m, d, gW)
	a = m.M
	am = nz
	goto do
dp:
	nD = m.Env.PyObject_GetAttr(m, am, gY)
	a = m.M
	T = nD
	goto dq
ds:
	nP = m.Env.PyUnicode_Equal(m, T, bu)
	a = m.M
	bv = base.B2i32(nP != 0)
	goto s
r:
	an = m.Env.PyObject_RichCompare(m, T, bu, int32(2))
	a = m.M
	if an == 0 {
		K = u
		L = bt
		goto e
	}
	nK = m.G12
	if an == nK {
		goto aY
	}
	nL = m.G11
	if an == nL {
		goto aY
	}
	nM = m.G5
	if an != nM {
		goto dt
	}
aY:
	nN = m.G12
	dj = base.B2i32(an == nN)
du:
	g2 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < g2 {
		goto aZ
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = g3
	if g3 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aZ:
	g4 = 0
	if g4 <= dj {
		bv = dj
		goto s
	}
	v = bt
	w = g4
	goto b
dr:
	di = *(*int32)(unsafe.Add(a, uint32(T)+4))
	nH = m.G23
	if di == nH {
		goto r
	}
	nI = m.G24
	if di != nI {
		goto dv
	}
	if T != bu {
		goto r
	}
	bv = 1
	goto s
dv:
	nJ = m.G25
	if di != nJ {
		goto r
	}
	if T != bu {
		goto ds
	}
	bv = 1
	goto s
dt:
	nO = m.Env.PyObject_IsTrue(m, an)
	a = m.M
	dj = nO
	goto du
a0:
	pb = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	pc = m.G22
	if pb == pc {
		goto dw
	}
	bH = aC
	a6 = 0
	iX = c2
	iY = -2147483647
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6
	iZ = 0
	ae = Fn3295(m, bH, iX, iY, iZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ae
	if a6 == iZ {
		goto X
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < i0 {
		goto X
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = i1
	if i1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
X:
	i2 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < i2 {
		goto a1
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = i3
	if i3 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
a1:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dI
	i4 = 458
	if ae == dI {
		v = i4
		w = dI
		goto b
	}
	pd = m.G12
	if ae == pd {
		goto a2
	}
	pe = m.G11
	if ae == pe {
		goto a2
	}
	pf = m.G5
	if ae != pf {
		goto dy
	}
a2:
	pg = m.G12
	i7 = base.B2i32(ae == pg)
dz:
	i8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < i8 {
		goto a3
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = i9
	if i9 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a3:
	ja = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ja
	if i7 == ja {
		goto dA
	}
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cv
	a7 = 459
	ph = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[129])))
	R = Fn3294(m, pi)
	a = m.M
	if R == cv {
		K = cv
		L = a7
		goto e
	}
	pj = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[149])))
	dJ = m.Env.PyNumber_Add(m, pk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dJ
	if dJ == 0 {
		goto aC
	}
	pl = m.G1
	bI = m.Env.PyObject_Repr(m, dJ)
	a = m.M
	if bI != 0 {
		goto dB
	}
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dK
	e = dK
	f = 461
	g = R
	h = dK
	goto a
dh:
	bz = 465
	ho = 0
	n9 = m.Env.PyObject_IsInstance(m, d, s)
	a = m.M
	switch n9 + 1 {
	case 0:
		p = u
		x = c
		y = bz
		q = ho
		r = Y
		z = ho
		A = d
		B = N
		C = t
		D = J
		E = j
		F = o
		G = s
		H = n
		goto c
	case 1:
		goto a4
	default:
	}
	hp = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[125])))
	do = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[150])))
	ob = *(*int32)(unsafe.Add(a, uint32(do)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, oa, do, ob)
	a = m.M
	if bA == 0 {
		goto dC
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hq {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = hq + 1
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bA
	ci = bA
dE:
	of = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	og = m.G22
	if of == og {
		goto dF
	}
	cj = -2147483647
	ck = c2
	ay = 0
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	oh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hw = 0
	ab = Fn3295(m, oh, ck, cj, hw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ab
	if ay == hw {
		goto Z
	}
	hx = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hx {
		goto Z
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hy
	if hy != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
Z:
	du = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hz = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < hz {
		goto a5
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = hA
	if hA != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
a5:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dv
	if ab == dv {
		v = bz
		w = dv
		goto b
	}
	oi = m.G12
	if ab == oi {
		goto a6
	}
	oj = m.G11
	if ab == oj {
		goto a6
	}
	ok = m.G5
	if ab != ok {
		goto dG
	}
a6:
	ol = m.G12
	hD = base.B2i32(ab == ol)
dH:
	hE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hE {
		goto a7
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hF
	if hF != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if hD != 0 {
		goto a4
	}
	hG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hG {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hG + 1
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	hH = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = om
	dw = 0
	on = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[151])))
	oo = m.Env.PyObject_VectorcallMethod(m, on, b+48, int32(-2147483646), dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = oo
	Fn3280(m, c)
	a = m.M
	hI = 466
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a0 == dw {
		K = dw
		L = hI
		goto e
	}
	op = m.G12
	if a0 == op {
		goto a8
	}
	oq = m.G11
	if a0 == oq {
		goto a8
	}
	or = m.G5
	if a0 != or {
		goto dJ
	}
a8:
	os = m.G12
	hL = base.B2i32(a0 == os)
dK:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cl = *(*int32)(unsafe.Add(a, uint32(bC)))
	if hL != 0 {
		goto dL
	}
	if 1073741823 < cl {
		goto a9
	}
	hM = cl + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hM
	if hM != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	ot = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[152])))
	hN = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < hN {
		Q = dx
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = hN + 1
	ou = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[152])))
	Q = ov
l:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a2
	cm = 467
	ow = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[129])))
	W = Fn3294(m, ox)
	a = m.M
	if W != 0 {
		goto dM
	}
	e = a2
	f = cm
	g = 0
	h = Q
	goto a
dj:
	he = 0
	hf = m.Env.PyObject_IsTrue(m, aa)
	a = m.M
	if hf < he {
		bP = hd
		bQ = he
		goto k
	}
	hg = hf
	goto dk
dl:
	hk = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[125])))
	dm = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[150])))
	n5 = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	by = m.Env.X_PyDict_GetItem_KnownHash(m, n4, dm, n5)
	a = m.M
	if by == 0 {
		goto dN
	}
	hl = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hl {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = hl + 1
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = by
	aC = by
	goto a0
dm:
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[145])))
	n2 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	n3 = m.G25
	if n2 == n3 {
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = bx
		aO = bx
		goto aB
	}
	dl = Fn3461(m, bx, n1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dl
	if dl != 0 {
		aO = dl
		goto aB
	}
	e = bw
	f = 455
	g = V
	h = 0
	goto a
dN:
	hm = m.Env.PyErr_Occurred(m)
	a = m.M
	if hm == 0 {
		goto ba
	}
	n6 = m.G17
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	n8 = m.Env.PyErr_GivenExceptionMatches(m, hm, n7)
	a = m.M
	if n8 != 0 {
		goto dP
	}
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cg
	e = cg
	f = 458
	g = cg
	h = cg
	goto a
ba:
	dn = Fn3307(m, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dn
	if dn != 0 {
		aC = dn
		goto a0
	}
	hn = 0
	e = hn
	f = 458
	g = cf
	h = hn
	goto a
dP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ba
bb:
	e = a2
	f = 469
	g = W
	h = Q
	goto a
bc:
	dD = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o0
	o1 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o1
	o2 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	iu = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	o3 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	o4 = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	iv = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	iw = 25
	ix = 31
	iy = 2
	iz = 7
	a4 = Fn3406(m, b+48, 5, o3+o4+75, iv<<(uint(iw)%32)>>(uint(ix)%32)+int32(uint32(iv)>>(uint(iy)%32))&iz|(iu<<(uint(iw)%32)>>(uint(ix)%32)+int32(uint32(iu)>>(uint(iy)%32))&iz))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a4
	if a4 != 0 {
		goto dQ
	}
	e = ao
	f = 468
	g = W
	h = Q
	goto a
a4:
	hR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hR {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hR + 1
dR:
	hS = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oG
	oH = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	ac = m.Env.PyObject_VectorcallMethod(m, oH, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	hT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hT {
		goto bd
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hU
	if hU != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bd:
	hV = 472
	if ac == 0 {
		K = u
		L = hV
		goto e
	}
	oI = m.G12
	if ac == oI {
		goto be
	}
	oJ = m.G11
	if ac == oJ {
		goto be
	}
	oK = m.G5
	if ac != oK {
		goto dS
	}
be:
	oL = m.G12
	hY = base.B2i32(ac == oL)
dT:
	hZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hZ {
		goto bf
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = h0
	if h0 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if hY != 0 {
		l = c
		k = d
		goto d
	}
	h1 = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[125])))
	dz = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[154])))
	oN = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	bE = m.Env.X_PyDict_GetItem_KnownHash(m, oM, dz, oN)
	a = m.M
	if bE == 0 {
		goto dU
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < h2 {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = h2 + 1
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bE
	az = bE
dW:
	oR = *(*int32)(unsafe.Add(a, uint32(az)+4))
	oS = m.G22
	if oR == oS {
		goto dX
	}
	bF = az
	a3 = 0
	ib = c2
	ic = -2147483647
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3
	id = 0
	ad = Fn3295(m, bF, ib, ic, id)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ad
	if a3 == id {
		goto aa
	}
	ie = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ie {
		goto aa
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ig
	if ig != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aa:
	ih = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ih {
		goto bg
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = ii
	if ii != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bg:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cp
	ij = 474
	if ad == cp {
		v = ij
		w = cp
		goto b
	}
	oT = m.G12
	if ad == oT {
		goto bh
	}
	oU = m.G11
	if ad == oU {
		goto bh
	}
	oV = m.G5
	if ad != oV {
		goto dZ
	}
bh:
	oW = m.G12
	im = base.B2i32(ad == oW)
d0:
	in = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < in {
		goto bi
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = io
	if io != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bi:
	ip = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ip
	if im == ip {
		goto d1
	}
	iq = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if iq <= cq {
		goto bj
	}
	if cq <= iq>>1 {
		goto bj
	}
	ir = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ir {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ir + 1
d2:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = cq + 1
	oX = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(oX+cq<<2))) = c
	l = c
	k = d
	goto d
dC:
	hr = m.Env.PyErr_Occurred(m)
	a = m.M
	if hr == 0 {
		goto bk
	}
	oc = m.G17
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	oe = m.Env.PyErr_GivenExceptionMatches(m, hr, od)
	a = m.M
	if oe != 0 {
		goto d3
	}
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ch
	e = ch
	f = bz
	g = ch
	h = ch
	goto a
bk:
	dp = Fn3307(m, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dp
	if dp == 0 {
		K = u
		L = bz
		goto e
	}
	ci = dp
	goto dE
d3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bk
dF:
	dq = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	hs = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hs {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = hs + 1
d4:
	ht = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < ht {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = ht + 1
d5:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dq
	ds = 2
	dt = b + 48
	hu = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < hu {
		cj = ds
		ck = dt
		ay = bB
		goto Y
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = hv
	if hv != 0 {
		cj = ds
		ck = dt
		ay = bB
		goto Y
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
	cj = ds
	ck = dt
	ay = bB
	goto Y
dG:
	hB = 0
	hC = m.Env.PyObject_IsTrue(m, ab)
	a = m.M
	if hC < hB {
		v = bz
		w = hB
		goto b
	}
	hD = hC
	goto dH
dJ:
	hJ = 0
	hK = m.Env.PyObject_IsTrue(m, a0)
	a = m.M
	if hK < hJ {
		K = hJ
		L = hI
		goto e
	}
	hL = hK
	goto dK
dL:
	if 1073741823 < cl {
		Q = bC
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cl + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hO = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hO {
		Q = a1
		goto l
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hP
	if hP != 0 {
		Q = a1
		goto l
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	Q = a1
	goto l
dM:
	oy = m.G1
	cn = m.Env.PyObject_Repr(m, Q)
	a = m.M
	if cn == 0 {
		goto bb
	}
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[145])))
	oA = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	oB = m.G25
	if oA == oB {
		ao = cn
		goto d6
	}
	hQ = Fn3461(m, cn, oz)
	a = m.M
	if hQ == 0 {
		goto bb
	}
	ao = hQ
d6:
	oC = m.G1
	bD = m.Env.PyObject_Repr(m, c)
	a = m.M
	if bD != 0 {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
d8:
	e = ao
	f = 469
	g = W
	h = Q
	goto a
d7:
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[145])))
	oE = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	oF = m.G25
	if oE == oF {
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = bD
		aM = bD
		goto bc
	}
	dy = Fn3461(m, bD, oD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dy
	if dy != 0 {
		aM = dy
		goto bc
	}
	goto d8
dS:
	hW = 0
	hX = m.Env.PyObject_IsTrue(m, ac)
	a = m.M
	if hX < hW {
		v = hV
		w = hW
		goto b
	}
	hY = hX
	goto dT
dU:
	h3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h3 == 0 {
		goto bl
	}
	oO = m.G17
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	oQ = m.Env.PyErr_GivenExceptionMatches(m, h3, oP)
	a = m.M
	if oQ != 0 {
		goto d9
	}
	h4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h4
	h5 = h4
ea:
	h6 = 0
	e = h5
	f = 474
	g = h6
	h = h6
	goto a
bl:
	dA = Fn3307(m, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dA
	if dA != 0 {
		az = dA
		goto dW
	}
	h5 = u
	goto ea
d9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bl
dX:
	co = *(*int32)(unsafe.Add(a, uint32(az)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(az)+12))
	h7 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < h7 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = h7 + 1
eb:
	h8 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < h8 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = h8 + 1
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = co
	h9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < h9 {
		goto bm
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ia
	if ia != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bm:
	bF = co
	a3 = dB
	ib = b + 48
	ic = 2
	goto dY
dZ:
	ik = 0
	il = m.Env.PyObject_IsTrue(m, ad)
	a = m.M
	if il < ik {
		bP = ij
		bQ = ik
		goto k
	}
	im = il
	goto d0
d1:
	dC = 0
	is = m.Env.PySequence_Contains(m, l2, c)
	a = m.M
	if dC <= is {
		goto ed
	}
	it = 0
	e = it
	f = 478
	g = dC
	h = it
	goto a
bj:
	oY = m.Env.PyList_Append(m, t, c)
	a = m.M
	if oY != -1 {
		l = c
		k = d
		goto d
	}
	v = 477
	w = cp
	goto b
ed:
	if is == 1 {
		l = c
		k = d
		goto d
	}
	oZ = Fn3462(m, N, c)
	a = m.M
	if oZ != -1 {
		l = c
		k = d
		goto d
	}
	v = 483
	w = dC
	goto b
dQ:
	iA = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < iA {
		goto bn
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = iB
	if iB != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bn:
	iC = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < iC {
		goto bo
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = iD
	if iD != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bo:
	o5 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	o6 = m.G22
	if o5 == o6 {
		goto ee
	}
	cr = -2147483647
	aA = W
	cs = c1
ab:
	o7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o7
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a4
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o8
	o9 = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	if aB != 0 {
		goto ef
	}
	e = a2
	f = cm
	g = aA
	h = Q
	goto a
ee:
	dE = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dE
	bG = *(*int32)(unsafe.Add(a, uint32(W)+8))
	iE = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < iE {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = iE + 1
eg:
	iF = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < iF {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = iF + 1
eh:
	dF = 2
	dG = b + 92
	iG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iG {
		cr = dF
		aA = bG
		cs = dG
		goto ab
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iH
	if iH != 0 {
		cr = dF
		aA = bG
		cs = dG
		goto ab
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	cr = dF
	aA = bG
	cs = dG
	goto ab
ef:
	iI = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iI {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = iI + 1
ei:
	a5 = m.Env.PyObject_Vectorcall(m, aA, cs, cr, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	pa = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn3280(m, pa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	iJ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < iJ {
		goto bp
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = iK
	if iK != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	iL = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iL {
		goto bq
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = iM
	if iM != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bq:
	iN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < iO {
		goto br
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = iP
	if iP != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
br:
	if a5 == 0 {
		e = a2
		f = cm
		g = iN
		h = Q
		goto a
	}
	ct = 0
	Fn3337(m, a5, ct, ct, ct)
	a = m.M
	iQ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < iQ {
		goto bs
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = iR
	if iR != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bs:
	iS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = iS
	e = ct
	f = cm
	g = iS
	h = Q
	goto a
dw:
	cu = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	iT = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < iT {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = iT + 1
ej:
	iU = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < iU {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = iU + 1
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cu
	iV = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < iV {
		goto bt
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iW
	if iW != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bt:
	bH = cu
	a6 = dH
	iX = b + 48
	iY = 2
	goto dx
dy:
	i5 = 0
	i6 = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	if i6 < i5 {
		v = i4
		w = i5
		goto b
	}
	i7 = i6
	goto dz
bu:
	goto cJ
dA:
	jg = 0
	pt = m.Env.PyDict_SetItem(m, j, c, d)
	a = m.M
	if jg <= pt {
		l = c
		k = d
		goto d
	}
	v = 464
	w = jg
	goto b
dB:
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[145])))
	pn = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	po = m.G25
	if pn != po {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bI
	aN = bI
em:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	jb = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < jb {
		goto bv
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = jc
	if jc != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
bv:
	jd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jd
	pp = m.G1
	bJ = m.Env.PyObject_Repr(m, c)
	a = m.M
	if bJ != 0 {
		goto en
	}
	je = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = je
	e = jd
	f = 461
	g = R
	h = je
	goto a
el:
	dL = Fn3461(m, bI, pm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dL
	if dL == 0 {
		goto aC
	}
	aN = dL
	goto em
en:
	pq = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[145])))
	pr = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	ps = m.G25
	if pr == ps {
		*(*int32)(unsafe.Add(a, uint32(b)+104)) = bJ
		cw = bJ
		goto bu
	}
	dN = Fn3461(m, bJ, pq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dN
	if dN != 0 {
		cw = dN
		goto bu
	}
	jf = 0
	e = jf
	f = 461
	g = R
	h = jf
	goto a
cK:
	jo = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jo {
		goto bw
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jp
	if jp != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bw:
	jq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jq
	dP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	jr = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < jr {
		goto bx
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = js
	if js != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	pz = *(*int32)(unsafe.Add(a, uint32(R)+4))
	pA = m.G22
	if pz == pA {
		goto eo
	}
	cx = -2147483647
	bL = jq
	aD = R
	cy = c1
ac:
	pB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = pB
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bL
	pC = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bM
	if bM != 0 {
		goto ep
	}
	e = a8
	f = a7
	g = aD
	h = 0
	goto a
eo:
	a9 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a9
	bK = *(*int32)(unsafe.Add(a, uint32(R)+8))
	jt = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < jt {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = jt + 1
eq:
	ju = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ju {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = ju + 1
er:
	dQ = 2
	dR = b + 92
	jv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < jv {
		cx = dQ
		bL = a9
		aD = bK
		cy = dR
		goto ac
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = jw
	if jw != 0 {
		cx = dQ
		bL = a9
		aD = bK
		cy = dR
		goto ac
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	cx = dQ
	bL = a9
	aD = bK
	cy = dR
	goto ac
ep:
	jx = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < jx {
		jy = bM
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = jx + 1
	pD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	jy = pD
es:
	ba = m.Env.PyObject_Vectorcall(m, aD, cy, cx, jy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ba
	Fn3280(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	jz = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < jz {
		goto by
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = jA
	if jA != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
by:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	jB = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < jB {
		goto bz
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = jC
	if jC != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
bz:
	jD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jE {
		goto bA
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jF
	if jF != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bA:
	if ba == 0 {
		e = jD
		f = a7
		g = 0
		h = 0
		goto a
	}
	bb = 0
	Fn3337(m, ba, bb, bb, bb)
	a = m.M
	jG = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < jG {
		aP = bb
		bf = a7
		goto i
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = jH
	if jH != 0 {
		aP = bb
		bf = a7
		goto i
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	aP = bb
	bf = a7
	goto i
cI:
	jL = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jL {
		goto bB
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jM
	if jM != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bB:
	pH = *(*int32)(unsafe.Add(a, uint32(V)+4))
	pI = m.G22
	if pH == pI {
		goto et
	}
	cz = -2147483647
	bO = 0
	aE = V
	cA = c1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bO
	pJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = pJ
	pK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = pK
	pL = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aF
	if aF != 0 {
		goto eu
	}
	jR = 0
	e = jR
	f = aZ
	g = aE
	h = jR
	goto a
et:
	bc = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bc
	bN = *(*int32)(unsafe.Add(a, uint32(V)+8))
	jN = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < jN {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = jN + 1
ev:
	jO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < jO {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = jO + 1
ew:
	dT = 2
	dU = b + 92
	jP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jP {
		cz = dT
		bO = bc
		aE = bN
		cA = dU
		goto ad
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jQ
	if jQ != 0 {
		cz = dT
		bO = bc
		aE = bN
		cA = dU
		goto ad
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	cz = dT
	bO = bc
	aE = bN
	cA = dU
	goto ad
eu:
	jS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jS {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = jS + 1
ex:
	bd = m.Env.PyObject_Vectorcall(m, aE, cA, cz, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bd
	Fn3280(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	dV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	jT = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < jT {
		goto bC
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = jU
	if jU != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	jV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jV {
		goto bD
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jW
	if jW != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bD:
	jX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jY {
		goto bE
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jZ
	if jZ != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bE:
	if bd != 0 {
		goto cH
	}
	v = aZ
	w = jX
	goto b
}
func Fn5859(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, nq, b, au, ba, fS, nr, ns, nt, fT, fU, nu, nv, nw, fV, ev int32
	var cs, nx, ny, nz, nA, d, ct, bL, e, cu, nB, nC, P, fW, ew, bM int32
	var fX, fY, fZ, f0, f1, f2, ex, f3, nD, av, ey, f4, cv, j, f5, f6 int32
	var f7, f8, ez, f9, nE, ga, gb, ds, eA, gc, z, gd, ge, cw, nF, nG int32
	var nH, nI, gf, gg, gh, nJ, gi, nK, eB, nL, cx, gj, gk, nM, nN, nO int32
	var gl, aw, gm, V, cy, nP, eC, gn, nQ, nR, gp, nS, eD, gq, nT, nU int32
	var gr, gs, nV, gt, nW, nX, eE, gu, nY, nZ, n0, n1, eF, gv, D, gw int32
	var gx, gy, gz, eG, n2, gA, gB, n3, n4, n5, n6, n7, n8, n9, oa, ob int32
	var oc, od, dt, oe, eH, du, gC, W, gD, of, og, oh, gE, ax, bb, gF int32
	var gG, gH, dv, gI, oi, oj, ok, E, eI, ol, gJ, gK, om, on, oo, op int32
	var oq, or, os, ot, ou, ov, ow, dw, ox, dx, eJ, gL, X, gM, oy, oz int32
	var oA, gN, ay, gO, gP, gQ, dy, gR, oB, oC, eK, gS, gT, gU, dz, oD int32
	var dA, gV, oE, oF, cz, gW, gX, gY, gZ, g0, g1, C, g2, oG, oH, bN int32
	var eL, g3, g4, g5, oI, oJ, oK, oL, oM, oN, oO, oP, g6, g7, oQ, bO int32
	var bP, g8, oR, g9, oS, oT, eM, oU, oV, ha, oW, hb, oX, oY, oZ, o0 int32
	var aY, hc, hd, eN, eO, he, az, o1, hf, hg, hh, aZ, l, hi, o2, o3 int32
	var o4, hj, hk, hl, hm, hn, ho, o5, eP, o6, cA, hp, hq, o7, o8, o9 int32
	var hr, F, hs, pa, pb, ht, eQ, pc, hu, hv, pd, pe, pf, pg, ph, pi int32
	var pj, pk, hw, cB, hx, hy, hz, hA, hB, hC, hD, pl, hE, aA, cC, aB int32
	var hF, pm, pn, hG, eR, po, hH, hI, pp, pq, pr, ps, pt, pu, pv, pw int32
	var hJ, hK, px, a0, Q, py, eS, hL, pz, pA, hM, pB, hN, pC, pD, hO int32
	var pE, pF, pG, pH, eT, hP, G, hQ, hR, hS, hT, eU, pI, hU, hV, pJ int32
	var pK, pL, pM, pN, pO, pP, pQ, pR, pS, pT, dB, hW, pU, eV, dC, hX int32
	var O, bQ, H, hY, hZ, eW, pV, h0, h1, pW, pX, pY, pZ, p0, p1, p2 int32
	var p3, p4, p5, p6, dD, p7, dE, eX, h2, Y, eY, p8, p9, qa, h3, qb int32
	var qc, h4, h5, h6, h7, h8, bc, h9, ia, ib, ic, qd, eZ, qe, e0, id int32
	var ie, dF, ig, ih, ii, ij, e1, ik, il, im, bd, be, bf, bg, dG, dH int32
	var bR, dI, dJ, dK, in, io, ip, dL, dM, iq, ir, is, it, iu, iv, iw int32
	var ix, iy, qf, e2, qg, cD, iz, iA, qh, qi, qj, iB, R, iC, qk, ql int32
	var iD, e3, qm, iE, iF, qn, qo, qp, qq, qr, qs, qt, qu, qv, e4, iG int32
	var qw, qx, iH, iI, qy, a1, e5, iJ, iK, iL, iM, Z, cE, qz, e6, iN int32
	var qA, qB, iO, qC, e7, iP, qD, qE, iQ, qF, iR, qG, qH, e8, iS, qI int32
	var qJ, qK, qL, iT, iU, iV, I, iW, iX, iY, iZ, e9, qM, i0, i1, qN int32
	var qO, qP, qQ, qR, qS, qT, qU, qV, qW, qX, dN, bS, qY, fa, dO, i2 int32
	var aa, i3, qZ, q0, q1, i4, dP, cF, i5, i6, ab, q2, q3, q4, S, i7 int32
	var J, fb, q5, i8, i9, q6, q7, q8, q9, ra, rb, rc, rd, re, rf, rg int32
	var dQ, dR, rh, fc, dS, ja, ac, jb, ri, rj, jc, rk, rl, jd, je, jf int32
	var jg, jh, aC, ji, dT, jj, jk, jl, jm, jn, dU, jo, rm, rn, cG, jp int32
	var jq, g, h, i, c, jr, dV, ro, dW, js, rp, rq, rr, jt, dX, rs int32
	var dY, ju, rt, ru, rv, rw, rx, ry, jv, jw, jx, jy, fd, jz, bh, K int32
	var jA, jB, jC, rz, rA, jD, fe, rB, jE, jF, rC, rD, rE, rF, rG, rH int32
	var rI, rJ, jG, jH, rK, k, bT, jI, jJ, rL, aD, rM, jK, rN, ff, rO int32
	var jL, aE, rP, rQ, rR, rS, rT, dZ, jM, jN, rU, cH, fg, jO, fh, jP int32
	var jQ, jR, jS, cI, jT, fi, fj, fk, rV, rW, fl, jU, rX, rY, cJ, rZ int32
	var r0, cK, jV, d0, jW, jX, r1, fm, r2, cL, jY, jZ, r3, r4, r5, j0 int32
	var aF, r6, r7, fn, fo, j1, j2, j3, j4, j5, cM, bU, j6, L, j7, j8 int32
	var j9, ka, fp, r8, kb, kc, r9, sa, sb, sc, sd, se, sf, sg, sh, si int32
	var sj, d1, sk, fq, d2, kd, a2, sl, sm, aG, fr, ke, kf, kg, d3, kh int32
	var sn, so, ki, kj, kk, kl, sp, km, d4, sq, d5, kn, sr, ko, x, kp int32
	var ad, kq, kr, ks, d6, kt, ss, ku, kv, bV, st, kw, su, sv, kx, ky int32
	var kz, kA, bi, kB, sw, cN, sx, sy, sz, sA, sB, cO, kC, kD, kE, kF int32
	var sC, sD, y, kG, kH, cP, kI, kJ, kK, kL, A, kM, sE, sF, bW, fs int32
	var kN, kO, kP, sG, sH, sI, sJ, sK, sL, sM, sN, kQ, kR, sO, bX, bY int32
	var kS, sP, kT, sQ, sR, ft, sS, sT, kU, sU, kV, sV, sW, sX, sY, a3 int32
	var kW, kX, fu, kY, T, kZ, sZ, k0, k1, k2, k3, a4, B, k4, s0, s1 int32
	var s2, k5, k6, k7, k8, k9, la, lb, lc, ld, d7, bZ, le, N, lf, lg int32
	var fv, s3, lh, li, s4, s5, s6, s7, s8, s9, ta, tb, tc, td, te, d8 int32
	var lj, tf, d9, fw, lk, U, fx, tg, ll, th, ti, tj, tk, tl, tm, tn int32
	var to, tp, tq, tr, ea, eb, lm, aH, ln, ts, tt, lo, tu, tv, lp, lq int32
	var lr, ls, lt, bj, lu, lv, lw, lx, tw, fy, tx, fz, ly, lz, ec, lA int32
	var aI, aJ, aK, aL, lB, lC, lD, ed, a5, a6, ae, ty, tz, tA, tB, lE int32
	var lF, a7, tC, fA, lG, tD, tE, lH, lI, tF, fB, lJ, tG, tH, tI, lK int32
	var lL, ee, ef, lM, lN, lO, lP, bk, tJ, tK, a8, lQ, tL, tM, tN, lR int32
	var lS, lT, lU, fC, lV, lW, lX, lY, lZ, l3, l4, l5, l6, l7, l8, l9 int32
	var ma, mb, mc, md, me, mf, mg, mh, eg, eh, ei, ej, ek, el, em, en int32
	var eo, mi, fD, fE, fF, fG, fH, fI, fJ, fK, fL, bl, mj, cQ, cR, cS int32
	var mk, ml, mm, mn, ep, eq, er, es, et, mo, mp, mq, mr, ms, mt, cT int32
	var fM, fN, fO, fP, fQ, mu, mv, a9, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, mw, mx, my, eu, mz, mA, mB, mC, mD, mE, mF, mG int32
	var mH, mI, mJ, mK, mL, mM, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, mN, mO, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var mP, mQ, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, ce int32
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, mR, mS, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, mT, mU, mV, mW, n, o int32
	var p, q, r, s, t, u, v, w, mX, mY, mZ, dl, dm, dn, do, dp int32
	var dq, dr, m0, m1, m2, m3, m4, m5, m6, m7, m8, m9, na, nb, nc, nd int32
	var tO, tP, ne, nf, tQ, tR, ng, nh, tS, tT, ni, nj, tU, tV, nk, nl int64
	var tW, tX, nm, nn, fR, tY, tZ, no, np int64
	var t0, t1, t2, t3, t4, cr, t5 float64
	_ = st
	f = 0
	nq = m.G0
	b = nq - 80
	m.G0 = b
	au = m.Env.PyDict_New(m)
	a = m.M
	if au != 0 {
		goto ca
	}
	ba = 0
	n = b
	o = f
	p = 2925
	q = ba
	r = ba
	s = ba
	t = ba
	u = ba
	v = ba
	w = ba
a:
	mX = m.G1
	Fn5516(m, mX+36874, p, mX+2659)
	a = m.M
	mY = n
	mZ = o
	dl = q
	dm = r
	dn = s
	do = t
	dp = u
	dq = v
	dr = w
cb:
	if dr == 0 {
		goto y
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < m0 {
		goto y
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = m1
	if m1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
y:
	if dq == 0 {
		goto z
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < m2 {
		goto z
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = m3
	if m3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
z:
	if dp == 0 {
		goto A
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < m4 {
		goto A
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = m5
	if m5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
A:
	if do == 0 {
		goto B
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < m6 {
		goto B
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = m7
	if m7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
B:
	if dn == 0 {
		goto C
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < m8 {
		goto C
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = m9
	if m9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
C:
	if dm == 0 {
		goto D
	}
	na = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < na {
		goto D
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = nb
	if nb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
D:
	if dl == 0 {
		goto E
	}
	nc = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < nc {
		goto E
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = nd
	if nd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
E:
	m.G0 = mY + 80
	return mZ
ca:
	fS = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[155])))
	ns = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[156])))
	nt = m.Env.PyDict_SetItem(m, au, nr, ns)
	a = m.M
	if 0 <= nt {
		goto cc
	}
	fV = 0
cd:
	mu = 0
	mv = fV
ce:
	a9 = 0
	aM = au
	aN = a9
	aO = 2925
	aP = a9
	aQ = a9
	aR = mu
	aS = mv
	aT = a9
	aU = a9
	aV = a9
	aW = a9
	aX = a9
g:
	mw = *(*int32)(unsafe.Add(a, uint32(aM)))
	if mw <= 1073741823 {
		goto cf
	}
	mx = 0
	bm = aN
	bn = aO
	bo = mx
	bp = mx
	bq = aX
	br = aP
	bs = aQ
	bt = aR
	bu = aS
	bv = aT
	bw = aU
	bx = aV
	by = aW
i:
	if bm == 0 {
		cU = b
		cV = f
		cW = bn
		cX = bo
		cY = bp
		cZ = bq
		c0 = br
		c1 = bs
		c2 = bt
		c3 = bu
		c4 = bv
		c5 = bw
		c6 = bx
		c7 = by
		goto F
	}
	af = bm
	ag = b
	ah = f
	ai = bn
	aj = bo
	ak = bp
	al = bq
	am = br
	an = bs
	ao = bt
	ap = bu
	aq = bv
	ar = bw
	as = bx
	at = by
c:
	mN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < mN {
		cU = ag
		cV = ah
		cW = ai
		cX = aj
		cY = ak
		cZ = al
		c0 = am
		c1 = an
		c2 = ao
		c3 = ap
		c4 = aq
		c5 = ar
		c6 = as
		c7 = at
		goto F
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = mO
	if mO != 0 {
		cU = ag
		cV = ah
		cW = ai
		cX = aj
		cY = ak
		cZ = al
		c0 = am
		c1 = an
		c2 = ao
		c3 = ap
		c4 = aq
		c5 = ar
		c6 = as
		c7 = at
		goto F
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	cU = ag
	cV = ah
	cW = ai
	cX = aj
	cY = ak
	cZ = al
	c0 = am
	c1 = an
	c2 = ao
	c3 = ap
	c4 = aq
	c5 = ar
	c6 = as
	c7 = at
F:
	if c5 == 0 {
		c8 = cU
		c9 = cV
		da = cW
		db = cX
		dc = cY
		dd = cZ
		de = c0
		df = c1
		dg = c2
		dh = c3
		di = c4
		dj = c6
		dk = c7
		goto G
	}
	b0 = cU
	b1 = cV
	b2 = cW
	b3 = cX
	b4 = cY
	b5 = cZ
	b6 = c0
	b7 = c1
	b8 = c2
	b9 = c3
	ca = c4
	cb = c5
	cc = c6
	cd = c7
H:
	mP = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < mP {
		c8 = b0
		c9 = b1
		da = b2
		db = b3
		dc = b4
		dd = b5
		de = b6
		df = b7
		dg = b8
		dh = b9
		di = ca
		dj = cc
		dk = cd
		goto G
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = mQ
	if mQ != 0 {
		c8 = b0
		c9 = b1
		da = b2
		db = b3
		dc = b4
		dd = b5
		de = b6
		df = b7
		dg = b8
		dh = b9
		di = ca
		dj = cc
		dk = cd
		goto G
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	c8 = b0
	c9 = b1
	da = b2
	db = b3
	dc = b4
	dd = b5
	de = b6
	df = b7
	dg = b8
	dh = b9
	di = ca
	dj = cc
	dk = cd
G:
	if dk == 0 {
		bz = c8
		bA = c9
		bB = da
		bC = db
		bD = dc
		bE = dd
		bF = de
		bG = df
		bH = dg
		bI = dh
		bJ = di
		bK = dj
		goto I
	}
	ce = c8
	cf = c9
	cg = da
	ch = db
	ci = dc
	cj = dd
	ck = de
	cl = df
	cm = dg
	cn = dh
	co = di
	cp = dj
	cq = dk
J:
	mR = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < mR {
		bz = ce
		bA = cf
		bB = cg
		bC = ch
		bD = ci
		bE = cj
		bF = ck
		bG = cl
		bH = cm
		bI = cn
		bJ = co
		bK = cp
		goto I
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = mS
	if mS != 0 {
		bz = ce
		bA = cf
		bB = cg
		bC = ch
		bD = ci
		bE = cj
		bF = ck
		bG = cl
		bH = cm
		bI = cn
		bJ = co
		bK = cp
		goto I
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	bz = ce
	bA = cf
	bB = cg
	bC = ch
	bD = ci
	bE = cj
	bF = ck
	bG = cl
	bH = cm
	bI = cn
	bJ = co
	bK = cp
I:
	if bJ == 0 {
		goto K
	}
	mT = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < mT {
		goto K
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = mU
	if mU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
K:
	if bK == 0 {
		n = bz
		o = bA
		p = bB
		q = bC
		r = bD
		s = bE
		t = bF
		u = bG
		v = bH
		w = bI
		goto a
	}
	mV = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < mV {
		n = bz
		o = bA
		p = bB
		q = bC
		r = bD
		s = bE
		t = bF
		u = bG
		v = bH
		w = bI
		goto a
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = mW
	if mW != 0 {
		n = bz
		o = bA
		p = bB
		q = bC
		r = bD
		s = bE
		t = bF
		u = bG
		v = bH
		w = bI
		goto a
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	n = bz
	o = bA
	p = bB
	q = bC
	r = bD
	s = bE
	t = bF
	u = bG
	v = bH
	w = bI
	goto a
al:
	m.Env.X_Py_Dealloc(m, mz)
	a = m.M
	bm = mA
	bn = mB
	bo = mC
	bp = mD
	bq = mE
	br = mF
	bs = mG
	bt = mH
	bu = mI
	bv = mJ
	bw = mK
	bx = mL
	by = mM
	goto i
cg:
	ev = 0
	cs = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[157])))
	ny = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[158])))
	nz = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[159])))
	nA = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[160])))
	d = Fn5510(m, cs+727904, ev, nx, ev, ny, nz, nA)
	a = m.M
	if d != 0 {
		goto ch
	}
	mu = ev
	mv = 0
	goto ce
cc:
	fT = 0
	fU = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[161])))
	nv = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[162])))
	nw = m.Env.PyDict_SetItem(m, au, nu, nv)
	a = m.M
	if fT <= nw {
		goto cg
	}
	fV = fT
	goto cd
ch:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = au
	ct = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ct {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = ct + 1
	if ct == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = ct
	if ct != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
L:
	bL = 0
	e = m.Env.PyList_New(m, bL)
	a = m.M
	if e == 0 {
		cu = 0
		n = b
		o = f
		p = 2928
		q = bL
		r = cu
		s = cu
		t = cu
		u = cu
		v = cu
		w = d
		goto a
	}
	nB = m.G5
	if l0 == nB {
		goto am
	}
	nC = m.G5
	if l1 == nC {
		goto am
	}
	P = Fn5852(m, l0, l1)
	a = m.M
	if P != 0 {
		goto ci
	}
	fM = 2932
an:
	fN = fM
	fO = bL
	fP = 0
ao:
	fQ = 0
	n = b
	o = f
	p = fN
	q = fO
	r = fP
	s = fQ
	t = fQ
	u = fQ
	v = e
	w = d
	goto a
ap:
	cT = 0
	af = mo
	ag = b
	ah = f
	ai = mp
	aj = cT
	ak = cT
	al = cT
	am = cT
	an = cT
	ao = e
	ap = d
	aq = mq
	ar = mr
	as = ms
	at = mt
	goto c
r:
	mo = ep
	mp = eq
	mq = er
	mr = es
	ms = 0
	mt = et
	goto ap
aq:
	ep = mk
	eq = ml
	er = 0
	es = mm
	et = mn
	goto r
j:
	mk = cQ
	ml = cR
	mm = cS
	mn = 0
	goto aq
ar:
	cQ = P
	cR = fW
	cS = mj
	goto j
as:
	bl = 0
	if fE == bl {
		bm = fF
		bn = fG
		bo = bl
		bp = bl
		bq = bl
		br = bl
		bs = fH
		bt = e
		bu = d
		bv = fI
		bw = fJ
		bx = fK
		by = fL
		goto i
	}
	aM = fE
	aN = fF
	aO = fG
	aP = bl
	aQ = fH
	aR = e
	aS = d
	aT = fI
	aU = fJ
	aV = fK
	aW = fL
	aX = bl
	goto g
at:
	fD = 0
	n = b
	o = f
	p = 2934
	q = fD
	r = fD
	s = fD
	t = z
	u = j
	v = e
	w = d
	goto a
s:
	mi = 0
	b0 = b
	b1 = f
	b2 = eg
	b3 = eh
	b4 = ei
	b5 = ej
	b6 = ek
	b7 = el
	b8 = em
	b9 = d
	ca = mi
	cb = en
	cc = eo
	cd = mi
	goto H
au:
	mh = 0
	eg = ma
	eh = mh
	ei = mb
	ej = mc
	ek = md
	el = me
	em = mf
	en = mg
	eo = mh
	goto s
av:
	ma = l4
	mb = 0
	mc = l5
	md = l6
	me = l7
	mf = l8
	mg = l9
	goto au
aw:
	l3 = 0
	b0 = b
	b1 = f
	b2 = lW
	b3 = lX
	b4 = lY
	b5 = lZ
	b6 = z
	b7 = j
	b8 = e
	b9 = d
	ca = l3
	cb = R
	cc = l3
	cd = Z
	goto H
M:
	lV = 0
	lW = 2934
	lX = lV
	lY = lV
	lZ = fC
	goto aw
N:
	jr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ro = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[163])))
	if jr <= dV {
		goto ax
	}
	if dV <= jr>>1 {
		goto ax
	}
	js = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < js {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = js + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dV + 1
	rp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(rp+dV<<2))) = dW
ck:
	rr = m.G5
	if l0 != rr {
		goto cl
	}
	jt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	rs = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[164])))
	if jt <= dX {
		goto ay
	}
	if dX <= jt>>1 {
		goto ay
	}
	ju = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < ju {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = ju + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dX + 1
	rt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(rt+dX<<2))) = dY
cn:
	sp = m.G5
	if l1 != sp {
		x = 0
		goto b
	}
	km = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	sq = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[165])))
	if km <= d4 {
		goto az
	}
	if d4 <= km>>1 {
		goto az
	}
	kn = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < kn {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = kn + 1
co:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d4 + 1
	sr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(sr+d4<<2))) = d5
	ko = 0
	a5 = ko
	a6 = ko
	ae = c
aA:
	ty = m.G12
	if l2 == ty {
		goto aB
	}
	tz = m.G11
	if l2 == tz {
		goto aB
	}
	tA = m.G5
	if l2 != tA {
		goto cp
	}
aB:
	tB = m.G12
	lF = base.B2i32(l2 == tB)
cq:
	if lF != 0 {
		goto cr
	}
	bk = ae
O:
	tJ = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[166])))
	a8 = m.Env.PyUnicode_Join(m, tK, bk)
	a = m.M
	if a8 != 0 {
		goto cs
	}
	n = b
	o = f
	p = 2973
	q = a5
	r = a6
	s = g
	t = h
	u = i
	v = bk
	w = d
	goto a
k:
	q2 = m.G5
	if ab != q2 {
		S = ab
		goto ct
	}
	q3 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[167])))
	S = q4
ct:
	i7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < i7 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = i7 + 1
cu:
	J = Fn5860(m, z)
	a = m.M
	if J != 0 {
		goto cv
	}
	ji = 0
cw:
	dT = 0
	af = S
	ag = b
	ah = f
	ai = 2935
	aj = dT
	ak = dT
	al = ab
	am = z
	an = j
	ao = e
	ap = d
	aq = dT
	ar = 0
	as = dT
	at = ji
	goto c
cx:
	Z = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if Z != 0 {
		goto cy
	}
	cE = 0
	aM = a1
	aN = cE
	aO = e5
	aP = z
	aQ = j
	aR = e
	aS = d
	aT = cE
	aU = R
	aV = cE
	aW = cE
	aX = cE
	goto g
aC:
	l4 = iJ
	l5 = 0
	l6 = iK
	l7 = iL
	l8 = e
	l9 = iM
	goto av
aD:
	if ix == 0 {
		goto cz
	}
	iy = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[159])))
	e2 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[168])))
	qg = *(*int32)(unsafe.Add(a, uint32(e2)+12))
	cD = m.Env.X_PyDict_GetItem_KnownHash(m, qf, e2, qg)
	a = m.M
	if cD == 0 {
		goto cA
	}
	iz = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < iz {
		R = cD
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = iz + 1
	R = cD
aE:
	iC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	qk = m.G24
	ql = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[169])))
	if iC != qk {
		goto cB
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if e3&1 == 0 {
		goto cC
	}
	qm = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	a1 = qm
l:
	e5 = 2934
	if a1 != 0 {
		goto cx
	}
	iJ = e5
	iK = z
	iL = j
	iM = R
	goto aC
am:
	nJ = m.G5
	if l0 == nJ {
		goto cD
	}
	gi = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[159])))
	eB = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[168])))
	nL = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	cx = m.Env.X_PyDict_GetItem_KnownHash(m, nK, eB, nL)
	a = m.M
	if cx == 0 {
		goto cE
	}
	gj = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < gj {
		aw = cx
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = gj + 1
	aw = cx
aF:
	gm = 0
	V = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if V != 0 {
		goto cF
	}
	cy = 0
	iq = cy
	ir = gm
	is = cy
	it = cy
	iu = cy
	iv = cy
cG:
	iw = 0
	aM = aw
	aN = iw
	aO = 2939
	aP = iq
	aQ = ir
	aR = e
	aS = d
	aT = is
	aU = iw
	aV = it
	aW = iu
	aX = iv
	goto g
ci:
	fW = 2932
	ew = 0
	bM = m.Env.PyLong_FromLong(m, ew)
	a = m.M
	if bM == ew {
		mj = ew
		goto ar
	}
	fX = 0
	fY = Fn5751(m, P, bM)
	a = m.M
	if !(fX <= fY) {
		mk = P
		ml = fW
		mm = bM
		mn = fX
		goto aq
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fZ {
		goto aG
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = f0
	if f0 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aG:
	if fY == 0 {
		goto cH
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if f1 <= 1073741823 {
		goto cI
	}
	j = P
t:
	f5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < f5 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f5 + 1
cJ:
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < f6 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f6 + 1
cK:
	f7 = 0
	f8 = Fn5853(m, l1, l0)
	a = m.M
	if f7 <= f8 {
		goto cL
	}
	ez = 0
	fE = l0
	fF = l1
	fG = 2933
	fH = j
	fI = ez
	fJ = f7
	fK = ez
	fL = ez
	goto as
aH:
	if 1073741823 < ey {
		goto aI
	}
	f4 = ey + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f4
	if f4 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aI:
	cv = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cv {
		j = av
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cv + 1
	if cv == 1073741823 {
		j = av
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cv
	if cv != 0 {
		j = av
		goto t
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	j = av
	goto t
cH:
	ex = 0
	f3 = m.Env.PyLong_FromLong(m, ex)
	a = m.M
	if f3 == ex {
		mj = ex
		goto ar
	}
	nD = *(*int32)(unsafe.Add(a, uint32(P)))
	av = f3
	ey = nD
	goto aH
cI:
	f2 = f1 + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = f2
	av = P
	ey = f2
	goto aH
cL:
	if f8 == 0 {
		goto cM
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < f9 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f9 + 1
cN:
	nE = *(*int32)(unsafe.Add(a, uint32(l0)))
	ds = l1
	eA = nE
cO:
	if 1073741823 < eA {
		z = ds
		goto P
	}
	gc = eA + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = gc
	if gc != 0 {
		z = ds
		goto P
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
	z = ds
P:
	gd = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gd {
		goto aJ
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ge
	if ge != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aJ:
	cw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cw {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cw + 1
	if cw == 1073741823 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cw
	if cw != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	nF = m.G12
	if j == nF {
		goto aK
	}
	nG = m.G11
	if j == nG {
		goto aK
	}
	nH = m.G5
	if j != nH {
		goto cP
	}
aK:
	nI = m.G12
	ix = base.B2i32(j == nI)
	goto aD
cM:
	ga = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ga {
		z = l0
		goto P
	}
	gb = ga + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = gb
	ds = l0
	eA = gb
	goto cO
cP:
	gf = 0
	gg = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if gf <= gg {
		ix = gg
		goto aD
	}
	gh = 0
	n = b
	o = f
	p = 2934
	q = gh
	r = gf
	s = gh
	t = z
	u = j
	v = e
	w = d
	goto a
aL:
	fM = 2939
	goto an
u:
	dM = 0
	iq = dM
	ir = dL
	is = dM
	it = dM
	iu = V
	iv = dM
	goto cG
aM:
	gZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gZ {
		goto aN
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = g0
	if g0 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aN:
	g1 = 0
	C = m.Env.PyList_New(m, g1)
	a = m.M
	if C != 0 {
		goto cQ
	}
	fN = 2940
	fO = 0
	fP = g1
	goto ao
cD:
	ok = m.G5
	if l1 == ok {
		goto cR
	}
	E = Fn5860(m, l1)
	a = m.M
	if E != 0 {
		goto cS
	}
	fM = 2945
	goto an
cE:
	gk = m.Env.PyErr_Occurred(m)
	a = m.M
	if gk == 0 {
		goto cT
	}
	nM = m.G17
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	nO = m.Env.PyErr_GivenExceptionMatches(m, gk, nN)
	a = m.M
	if nO == 0 {
		goto aL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cT:
	gl = Fn5519(m, eB)
	a = m.M
	if gl == 0 {
		goto aL
	}
	aw = gl
	goto aF
cF:
	nP = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[170])))
	gn = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < gn {
		gp = eC
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = gn + 1
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[170])))
	gp = nR
cU:
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = gp
	nS = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[169])))
	gq = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < gq {
		gr = eD
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = gq + 1
	nT = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[169])))
	gr = nU
cV:
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gs {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gs + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = l0
	nV = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(nV)+64))
	if gt == 0 {
		goto cX
	}
	nW = m.G1
	nX = m.Env.Py_EnterRecursiveCall(m, nW+8445)
	a = m.M
	if nX != 0 {
		dL = gm
		goto u
	}
	eE = 0
	gu = m.T0[gt].(func(*base.Module, int32, int32, int32) int32)(m, aw, V, eE)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gu != 0 {
		D = gu
		goto aO
	}
	nY = m.Env.PyErr_Occurred(m)
	a = m.M
	if nY != 0 {
		dL = eE
		goto u
	}
	nZ = m.G1
	n0 = m.G18
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	m.Env.PyErr_SetString(m, n1, nZ+40250)
	a = m.M
	dL = eE
	goto u
aO:
	gw = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gw {
		goto aP
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gx
	if gx != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aP:
	gy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gy {
		goto aQ
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gz
	if gz != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aQ:
	eG = *(*int32)(unsafe.Add(a, uint32(D)+4))
	n2 = m.G25
	if eG != n2 {
		goto cY
	}
	gA = *(*int32)(unsafe.Add(a, uint32(D)))
	if gA <= 1073741823 {
		goto cZ
	}
	W = D
R:
	gD = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = of
	og = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = og
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	oh = *(*int32)(unsafe.Add(a, uint32(W)+8))
	gE = *(*int32)(unsafe.Add(a, uint32(W)+16))
	ax = Fn5688(m, b+68, 3, oh+10, gE<<25>>31+int32(uint32(gE)>>2)&7)
	a = m.M
	if ax != 0 {
		goto c0
	}
	bb = 0
	ce = b
	cf = f
	cg = 2939
	ch = bb
	ci = bb
	cj = bb
	ck = bb
	cl = bb
	cm = e
	cn = d
	co = bb
	cp = bb
	cq = W
	goto J
cX:
	eF = 0
	gv = m.Env.PyObject_Call(m, aw, V, eF)
	a = m.M
	if gv == eF {
		dL = eF
		goto u
	}
	D = gv
	goto aO
aR:
	if 1073741823 < eH {
		W = du
		goto R
	}
	gC = eH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gC
	if gC != 0 {
		W = du
		goto R
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	W = du
	goto R
cY:
	n3 = m.G24
	if eG != n3 {
		goto c1
	}
	n4 = m.G24
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+44))
	n6 = m.T0[n5].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	dt = n6
aS:
	if dt != 0 {
		goto c2
	}
	cQ = D
	cR = 2939
	cS = 0
	goto j
cZ:
	gB = gA + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = gB
	eH = gB
	du = D
	goto aR
c1:
	n7 = m.G23
	if eG == n7 {
		n8 = m.G23
		n9 = *(*int32)(unsafe.Add(a, uint32(n8)+44))
		oa = m.T0[n9].(func(*base.Module, int32) int32)(m, D)
		a = m.M
		dt = oa
		goto aS
	}
	ob = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[173])))
	od = m.Env.PyObject_Format(m, D, oc)
	a = m.M
	dt = od
	goto aS
c2:
	oe = *(*int32)(unsafe.Add(a, uint32(D)))
	eH = oe
	du = dt
	goto aR
c0:
	gF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gF {
		goto aT
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gG
	if gG != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aT:
	gH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gH <= dv {
		goto aU
	}
	if dv <= gH>>1 {
		goto aU
	}
	gI = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gI {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = gI + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dv + 1
	oi = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(oi+dv<<2))) = ax
	goto aM
aU:
	oj = m.Env.PyList_Append(m, e, ax)
	a = m.M
	if oj != -1 {
		goto aM
	}
	cQ = ax
	cR = 2939
	cS = 0
	goto j
aV:
	gY = 0
	iJ = 2945
	iK = gY
	iL = gY
	iM = gX
	goto aC
m:
	gW = 0
	g = cz
	h = gW
	i = gW
	c = e
	goto N
cR:
	gU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	oD = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[174])))
	if gU <= dz {
		goto aW
	}
	if dz <= gU>>1 {
		goto aW
	}
	gV = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < gV {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = gV + 1
c4:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dz + 1
	oE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(oE+dz<<2))) = dA
	cz = 0
	goto m
cS:
	eI = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ol = m.G25
	if eI != ol {
		goto c5
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if gJ <= 1073741823 {
		goto c6
	}
	X = E
S:
	gM = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oy
	oz = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = oz
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	oA = *(*int32)(unsafe.Add(a, uint32(X)+8))
	gN = *(*int32)(unsafe.Add(a, uint32(X)+16))
	ay = Fn5688(m, b+68, 3, oA+22, gN<<25>>31+int32(uint32(gN)>>2)&7)
	a = m.M
	if ay != 0 {
		goto c7
	}
	cQ = X
	cR = 2945
	cS = 0
	goto j
aX:
	if 1073741823 < eJ {
		X = dx
		goto S
	}
	gL = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gL
	if gL != 0 {
		X = dx
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	X = dx
	goto S
c5:
	om = m.G24
	if eI != om {
		goto c8
	}
	on = m.G24
	oo = *(*int32)(unsafe.Add(a, uint32(on)+44))
	op = m.T0[oo].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	dw = op
aY:
	if dw == 0 {
		gX = E
		goto aV
	}
	ox = *(*int32)(unsafe.Add(a, uint32(E)))
	dx = dw
	eJ = ox
	goto aX
c6:
	gK = gJ + 1
	*(*int32)(unsafe.Add(a, uint32(E))) = gK
	dx = E
	eJ = gK
	goto aX
c8:
	oq = m.G23
	if eI == oq {
		or = m.G23
		os = *(*int32)(unsafe.Add(a, uint32(or)+44))
		ot = m.T0[os].(func(*base.Module, int32) int32)(m, E)
		a = m.M
		dw = ot
		goto aY
	}
	ou = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[173])))
	ow = m.Env.PyObject_Format(m, E, ov)
	a = m.M
	dw = ow
	goto aY
c7:
	gO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gO {
		goto aZ
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gP
	if gP != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aZ:
	gQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gQ <= dy {
		goto a0
	}
	if dy <= gQ>>1 {
		goto a0
	}
	gR = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gR {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = gR + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dy + 1
	oB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(oB+dy<<2))) = ay
da:
	eK = 0
	gS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gS {
		cz = eK
		goto m
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gT
	if gT != 0 {
		cz = eK
		goto m
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	cz = eK
	goto m
a0:
	oC = m.Env.PyList_Append(m, e, ay)
	a = m.M
	if oC == -1 {
		gX = ay
		goto aV
	}
	goto da
aW:
	oF = m.Env.PyList_Append(m, e, dA)
	a = m.M
	if oF != -1 {
		cz = 0
		goto m
	}
	fN = 2947
	fO = 0
	fP = 0
	goto ao
cQ:
	g2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oG = m.G24
	oH = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[169])))
	if g2 != oG {
		goto db
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if eL&1 == 0 {
		goto dc
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < g3 {
		bP = bN
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = g3 + 1
	bP = bN
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bP
	g8 = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = oR
	g9 = b + 20
	oS = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[177])))
	oT = m.G33
	eM = *(*int32)(unsafe.Add(a, uint32(oT)+4))
	if oS != eM {
		goto dd
	}
	ha = 24
de:
	oW = m.G33
	hb = *(*int32)(unsafe.Add(a, uint32(oW+ha)))
	if hb == 0 {
		goto a2
	}
	oX = m.G33
	oY = m.T0[hb].(func(*base.Module, int32, int32, int32, int32) int32)(m, oX, g9, -2147483646, 0)
	a = m.M
	aY = oY
df:
	hc = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hc {
		goto a3
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hd
	if hd != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
a3:
	eN = 2942
	eO = 0
	if aY != 0 {
		goto dg
	}
	he = 0
	ep = C
	eq = eN
	er = eO
	es = he
	et = he
	goto r
a4:
	cQ = C
	cR = ip
	cS = 0
	goto j
n:
	if bO != 0 {
		bP = bO
		goto a1
	}
	ip = 2942
	goto a4
dh:
	g6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g4 != 0 {
		goto di
	}
	g7 = g6
dj:
	oQ = m.Env.PyLong_FromLong(m, g7+1)
	a = m.M
	bO = oQ
	goto n
db:
	oN = m.G23
	if g2 != oN {
		goto dk
	}
	t0 = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	oO = m.Env.PyFloat_FromDouble(m, base.F64_add(t0, float64(1)))
	a = m.M
	bO = oO
	goto n
dc:
	g4 = eL & 2
	g5 = int32(uint32(eL) >> 3)
	if g5 == 1 {
		goto dh
	}
	if g5 != 2 {
		goto dl
	}
	tO = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+16)))
	tP = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+12)))
	ne = tO<<30 | tP
	if g4 != 0 {
		goto dm
	}
	nf = ne
dn:
	oI = m.Env.PyLong_FromLongLong(m, nf+1)
	a = m.M
	bO = oI
	goto n
dl:
	oJ = m.G24
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)+48))
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	oM = m.T0[oL].(func(*base.Module, int32, int32) int32)(m, l0, bN)
	a = m.M
	bO = oM
	goto n
dm:
	nf = 0 - ne
	goto dn
dk:
	oP = m.Env.PyNumber_Add(m, l0, bN)
	a = m.M
	bO = oP
	goto n
di:
	g7 = 0 - g6
	goto dj
a2:
	oZ = m.G33
	o0 = m.Env.PyObject_VectorcallDict(m, oZ, g9, int32(-2147483646), int32(0))
	a = m.M
	aY = o0
	goto df
dd:
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(eM)+85)))
	if oU&8 == 0 {
		goto a2
	}
	oV = *(*int32)(unsafe.Add(a, uint32(eM)+28))
	ha = oV
	goto de
dg:
	az = m.Env.PyObject_GetIter(m, aY)
	a = m.M
	if az == 0 {
		ep = C
		eq = eN
		er = eO
		es = 0
		et = aY
		goto r
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(o1)+112))
	if hf == 0 {
		ep = C
		eq = eN
		er = eO
		es = az
		et = aY
		goto r
	}
	hg = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hg {
		goto a5
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hh
	if hh != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
a5:
	aZ = 0
do:
	l = m.T0[hf].(func(*base.Module, int32) int32)(m, az)
	a = m.M
	if l != 0 {
		goto dp
	}
	hi = m.Env.PyErr_Occurred(m)
	a = m.M
	if hi == 0 {
		goto dq
	}
	o2 = m.G27
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	o4 = Fn5540(m, hi, o3)
	a = m.M
	if o4 == 0 {
		goto dr
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dq:
	hj = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hj {
		goto a6
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hk
	if hk != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a6:
	Fn5484(m, aZ)
	a = m.M
	hl = m.Env.PyNumber_InPlaceAdd(m, e, C)
	a = m.M
	if hl != 0 {
		goto ds
	}
	ip = 2940
	goto a4
v:
	in = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < in {
		goto a7
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = io
	if io != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
a7:
	fE = dG
	fF = C
	fG = dH
	fH = 0
	fI = dI
	fJ = az
	fK = dJ
	fL = dK
	goto as
d:
	dG = 0
	dH = bd
	bR = l
	dI = be
	dJ = bf
	dK = bg
	goto v
a8:
	im = 0
	bd = ik
	be = im
	bf = il
	bg = im
	goto d
a9:
	ik = 2941
	il = 0
	goto a8
T:
	bd = aB
	be = e1
	bf = Q
	bg = F
	goto d
ba:
	bd = aB
	be = ij
	bf = O
	bg = 0
	goto d
bb:
	bd = ig
	be = 0
	bf = ih
	bg = ii
	goto d
dt:
	ig = 2940
	ih = 0
	ii = bc
	goto bb
h:
	cC = 0
	aB = 2941
	if aA != 0 {
		goto du
	}
	bd = aB
	be = cC
	bf = 0
	bg = F
	goto d
U:
	hE = 0
	g = 0
	h = hE
	i = hE
	c = hl
	goto N
dv:
	hC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if hu != 0 {
		goto dw
	}
	hD = hC
dx:
	pl = m.Env.PyLong_FromLong(m, hD+-1)
	a = m.M
	aA = pl
	goto h
ds:
	hy = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hy {
		goto bc
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hz
	if hz != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bc:
	hA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hA {
		goto U
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hB
	if hB != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto U
dr:
	hw = 2942
	cB = 0
	if aZ != 0 {
		dG = cB
		dH = hw
		bR = aZ
		dI = cB
		dJ = cB
		dK = cB
		goto v
	}
	hx = 0
	mo = C
	mp = hw
	mq = hx
	mr = az
	ms = cB
	mt = hx
	goto ap
dp:
	if aZ == 0 {
		goto V
	}
	hm = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hm {
		goto V
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hn
	if hn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
V:
	ho = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[159])))
	eP = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[168])))
	o6 = *(*int32)(unsafe.Add(a, uint32(eP)+12))
	cA = m.Env.X_PyDict_GetItem_KnownHash(m, o5, eP, o6)
	a = m.M
	if cA == 0 {
		goto dy
	}
	hp = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < hp {
		F = cA
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = hp + 1
	F = cA
bd:
	hs = *(*int32)(unsafe.Add(a, uint32(l)+4))
	pa = m.G24
	pb = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[169])))
	if hs != pa {
		goto dz
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if eQ&1 == 0 {
		goto dA
	}
	pc = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	aA = pc
	goto h
dy:
	hq = m.Env.PyErr_Occurred(m)
	a = m.M
	if hq == 0 {
		goto dB
	}
	o7 = m.G17
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	o9 = m.Env.PyErr_GivenExceptionMatches(m, hq, o8)
	a = m.M
	if o9 == 0 {
		goto a9
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dB:
	hr = Fn5519(m, eP)
	a = m.M
	if hr == 0 {
		goto a9
	}
	F = hr
	goto bd
dz:
	pi = m.G23
	if hs != pi {
		goto dC
	}
	t1 = *(*float64)(unsafe.Add(a, uint32(l)+8))
	pj = m.Env.PyFloat_FromDouble(m, base.F64_add(t1, float64(-1)))
	a = m.M
	aA = pj
	goto h
dA:
	hu = eQ & 2
	hv = int32(uint32(eQ) >> 3)
	if hv == 1 {
		goto dv
	}
	if hv != 2 {
		goto dD
	}
	tQ = int64(*(*uint32)(unsafe.Add(a, uint32(l)+16)))
	tR = int64(*(*uint32)(unsafe.Add(a, uint32(l)+12)))
	ng = tQ<<30 | tR
	if hu != 0 {
		goto dE
	}
	nh = ng
dF:
	pd = m.Env.PyLong_FromLongLong(m, nh+-1)
	a = m.M
	aA = pd
	goto h
dD:
	pe = m.G24
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+48))
	pg = *(*int32)(unsafe.Add(a, uint32(pf)+4))
	ph = m.T0[pg].(func(*base.Module, int32, int32) int32)(m, l, ht)
	a = m.M
	aA = ph
	goto h
dE:
	nh = 0 - ng
	goto dF
dC:
	pk = m.Env.PyNumber_Subtract(m, l, ht)
	a = m.M
	aA = pk
	goto h
dw:
	hD = 0 - hC
	goto dx
du:
	hF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	pm = m.G24
	pn = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[169])))
	if hF != pm {
		goto dG
	}
	eR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if eR&1 == 0 {
		goto dH
	}
	po = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	a0 = po
o:
	if a0 != 0 {
		goto dI
	}
	dG = aA
	dH = aB
	bR = l
	dI = cC
	dJ = 0
	dK = F
	goto v
dJ:
	hJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if hH != 0 {
		goto dK
	}
	hK = hJ
dL:
	px = m.Env.PyLong_FromLong(m, hK+-1)
	a = m.M
	a0 = px
	goto o
dG:
	pu = m.G23
	if hF != pu {
		goto dM
	}
	t2 = *(*float64)(unsafe.Add(a, uint32(l)+8))
	pv = m.Env.PyFloat_FromDouble(m, base.F64_add(t2, float64(-1)))
	a = m.M
	a0 = pv
	goto o
dH:
	hH = eR & 2
	hI = int32(uint32(eR) >> 3)
	if hI == 1 {
		goto dJ
	}
	if hI != 2 {
		goto dN
	}
	tS = int64(*(*uint32)(unsafe.Add(a, uint32(l)+16)))
	tT = int64(*(*uint32)(unsafe.Add(a, uint32(l)+12)))
	ni = tS<<30 | tT
	if hH != 0 {
		goto dO
	}
	nj = ni
dP:
	pp = m.Env.PyLong_FromLongLong(m, nj+-1)
	a = m.M
	a0 = pp
	goto o
dN:
	pq = m.G24
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+48))
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+4))
	pt = m.T0[ps].(func(*base.Module, int32, int32) int32)(m, l, hG)
	a = m.M
	a0 = pt
	goto o
dO:
	nj = 0 - ni
	goto dP
dM:
	pw = m.Env.PyNumber_Subtract(m, l, hG)
	a = m.M
	a0 = pw
	goto o
dK:
	hK = 0 - hJ
	goto dL
dI:
	Q = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if Q == 0 {
		dG = aA
		dH = aB
		bR = l
		dI = a0
		dJ = 0
		dK = F
		goto v
	}
	py = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[170])))
	hL = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < hL {
		hM = eS
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = hL + 1
	pz = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[170])))
	hM = pA
dQ:
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = a0
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = aA
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = hM
	pB = *(*int32)(unsafe.Add(a, uint32(F)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(pB)+64))
	if hN == 0 {
		goto dR
	}
	pC = m.G1
	pD = m.Env.Py_EnterRecursiveCall(m, pC+8445)
	a = m.M
	if pD != 0 {
		e1 = cC
		goto T
	}
	hO = m.T0[hN].(func(*base.Module, int32, int32, int32) int32)(m, F, Q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hO != 0 {
		G = hO
		goto be
	}
	pE = m.Env.PyErr_Occurred(m)
	a = m.M
	if pE != 0 {
		e1 = cC
		goto T
	}
	pF = m.G1
	pG = m.G18
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	m.Env.PyErr_SetString(m, pH, pF+40250)
	a = m.M
	bd = aB
	be = cC
	bf = Q
	bg = F
	goto d
be:
	hQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hQ {
		goto bf
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hR
	if hR != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bf:
	hS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hS {
		goto bg
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hT
	if hT != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bg:
	eU = *(*int32)(unsafe.Add(a, uint32(G)+4))
	pI = m.G25
	if eU != pI {
		goto dS
	}
	hU = *(*int32)(unsafe.Add(a, uint32(G)))
	if hU <= 1073741823 {
		goto dT
	}
	O = G
W:
	bQ = Fn5852(m, l0, l)
	a = m.M
	if bQ == 0 {
		ik = aB
		il = O
		goto a8
	}
	H = Fn5860(m, bQ)
	a = m.M
	if H == 0 {
		ij = bQ
		goto ba
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hY {
		goto bh
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hZ
	if hZ != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
bh:
	eW = *(*int32)(unsafe.Add(a, uint32(H)+4))
	pV = m.G25
	if eW != pV {
		goto dU
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if h0 <= 1073741823 {
		goto dV
	}
	Y = H
X:
	eY = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p8
	p9 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p9
	qa = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = qa
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	h3 = *(*int32)(unsafe.Add(a, uint32(O)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y
	qb = *(*int32)(unsafe.Add(a, uint32(O)+8))
	qc = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	h4 = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	h5 = 25
	h6 = 31
	h7 = 2
	h8 = 7
	bc = Fn5688(m, b+16, 5, qb+qc+10, h4<<(uint(h5)%32)>>(uint(h6)%32)+int32(uint32(h4)>>(uint(h7)%32))&h8|(h3<<(uint(h5)%32)>>(uint(h6)%32)+int32(uint32(h3)>>(uint(h7)%32))&h8))
	a = m.M
	if bc == 0 {
		ij = Y
		goto ba
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < h9 {
		goto bi
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ia
	if ia != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bi:
	ib = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ib {
		goto bj
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ic
	if ic != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bj:
	qd = *(*int32)(unsafe.Add(a, uint32(C)+16))
	eZ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if qd <= eZ {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = eZ + 1
	qe = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(qe+eZ<<2))) = bc
	dF = 0
Y:
	if dF == 0 {
		aZ = l
		goto do
	}
	goto dt
dR:
	eT = 0
	hP = m.Env.PyObject_Call(m, F, Q, eT)
	a = m.M
	if hP == eT {
		e1 = eT
		goto T
	}
	G = hP
	goto be
bk:
	if 1073741823 < eV {
		O = dC
		goto W
	}
	hX = eV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hX
	if hX != 0 {
		O = dC
		goto W
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	O = dC
	goto W
dS:
	pJ = m.G24
	if eU != pJ {
		goto dX
	}
	pK = m.G24
	pL = *(*int32)(unsafe.Add(a, uint32(pK)+44))
	pM = m.T0[pL].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	dB = pM
bl:
	if dB != 0 {
		goto dY
	}
	hW = 0
	bd = aB
	be = G
	bf = hW
	bg = hW
	goto d
dT:
	hV = hU + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = hV
	eV = hV
	dC = G
	goto bk
dX:
	pN = m.G23
	if eU == pN {
		pO = m.G23
		pP = *(*int32)(unsafe.Add(a, uint32(pO)+44))
		pQ = m.T0[pP].(func(*base.Module, int32) int32)(m, G)
		a = m.M
		dB = pQ
		goto bl
	}
	pR = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[173])))
	pT = m.Env.PyObject_Format(m, G, pS)
	a = m.M
	dB = pT
	goto bl
dY:
	pU = *(*int32)(unsafe.Add(a, uint32(G)))
	eV = pU
	dC = dB
	goto bk
bm:
	if 1073741823 < eX {
		Y = dE
		goto X
	}
	h2 = eX + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = h2
	if h2 != 0 {
		Y = dE
		goto X
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	Y = dE
	goto X
dU:
	pW = m.G24
	if eW != pW {
		goto dZ
	}
	pX = m.G24
	pY = *(*int32)(unsafe.Add(a, uint32(pX)+44))
	pZ = m.T0[pY].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	dD = pZ
bn:
	if dD == 0 {
		ig = aB
		ih = O
		ii = H
		goto bb
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(H)))
	dE = dD
	eX = p7
	goto bm
dV:
	h1 = h0 + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = h1
	dE = H
	eX = h1
	goto bm
dZ:
	p0 = m.G23
	if eW == p0 {
		p1 = m.G23
		p2 = *(*int32)(unsafe.Add(a, uint32(p1)+44))
		p3 = m.T0[p2].(func(*base.Module, int32) int32)(m, H)
		a = m.M
		dD = p3
		goto bn
	}
	p4 = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[173])))
	p6 = m.Env.PyObject_Format(m, H, p5)
	a = m.M
	dD = p6
	goto bn
dW:
	e0 = m.Env.PyList_Append(m, C, bc)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < id {
		dF = e0
		goto Y
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ie
	if ie != 0 {
		dF = e0
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	dF = e0
	goto Y
d0:
	iH = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if iE != 0 {
		goto d1
	}
	iI = iH
d2:
	qy = m.Env.PyLong_FromLong(m, iI+-1)
	a = m.M
	a1 = qy
	goto l
cz:
	qv = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[180])))
	iG = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < iG {
		ab = e4
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = iG + 1
	qw = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[180])))
	ab = qx
	goto k
cA:
	iA = m.Env.PyErr_Occurred(m)
	a = m.M
	if iA == 0 {
		goto d3
	}
	qh = m.G17
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	qj = m.Env.PyErr_GivenExceptionMatches(m, iA, qi)
	a = m.M
	if qj == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d3:
	iB = Fn5519(m, e2)
	a = m.M
	if iB == 0 {
		goto at
	}
	R = iB
	goto aE
cB:
	qs = m.G23
	if iC != qs {
		goto d4
	}
	t3 = *(*float64)(unsafe.Add(a, uint32(j)+8))
	qt = m.Env.PyFloat_FromDouble(m, base.F64_add(t3, float64(-1)))
	a = m.M
	a1 = qt
	goto l
cC:
	iE = e3 & 2
	iF = int32(uint32(e3) >> 3)
	if iF == 1 {
		goto d0
	}
	if iF != 2 {
		goto d5
	}
	tU = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	tV = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	nk = tU<<30 | tV
	if iE != 0 {
		goto d6
	}
	nl = nk
d7:
	qn = m.Env.PyLong_FromLongLong(m, nl+-1)
	a = m.M
	a1 = qn
	goto l
d5:
	qo = m.G24
	qp = *(*int32)(unsafe.Add(a, uint32(qo)+48))
	qq = *(*int32)(unsafe.Add(a, uint32(qp)+4))
	qr = m.T0[qq].(func(*base.Module, int32, int32) int32)(m, j, iD)
	a = m.M
	a1 = qr
	goto l
d6:
	nl = 0 - nk
	goto d7
d4:
	qu = m.Env.PyNumber_Subtract(m, j, iD)
	a = m.M
	a1 = qu
	goto l
d1:
	iI = 0 - iH
	goto d2
cy:
	qz = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[170])))
	iN = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < iN {
		iO = e6
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = iN + 1
	qA = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[170])))
	iO = qB
d8:
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = iO
	qC = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[181])))
	iP = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < iP {
		iQ = e7
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(e7))) = iP + 1
	qD = m.G1
	qE = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[181])))
	iQ = qE
d9:
	*(*int32)(unsafe.Add(a, uint32(Z)+24)) = a1
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = iQ
	qF = *(*int32)(unsafe.Add(a, uint32(R)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(qF)+64))
	if iR == 0 {
		goto ea
	}
	qG = m.G1
	qH = m.Env.Py_EnterRecursiveCall(m, qG+8445)
	a = m.M
	if qH == 0 {
		goto eb
	}
	fC = 0
	goto M
bo:
	iW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iW {
		goto bp
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iX
	if iX != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bp:
	iY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iY {
		goto bq
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iZ
	if iZ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bq:
	e9 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	qM = m.G25
	if e9 != qM {
		goto ec
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if i0 <= 1073741823 {
		goto ed
	}
	aa = I
Z:
	i3 = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qZ
	q0 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	q1 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	i4 = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	dP = Fn5688(m, b+68, 3, q1+11, i4<<25>>31+int32(uint32(i4)>>2)&7)
	a = m.M
	if dP != 0 {
		goto ee
	}
	cF = 0
	ce = b
	cf = f
	cg = 2934
	ch = cF
	ci = cF
	cj = cF
	ck = z
	cl = j
	cm = e
	cn = d
	co = cF
	cp = cF
	cq = aa
	goto J
ea:
	iT = 0
	iU = m.Env.PyObject_Call(m, R, Z, iT)
	a = m.M
	if iU != 0 {
		I = iU
		goto bo
	}
	iV = 0
	lW = 2934
	lX = iV
	lY = iV
	lZ = iT
	goto aw
eb:
	e8 = 0
	iS = m.T0[iR].(func(*base.Module, int32, int32, int32) int32)(m, R, Z, e8)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if iS != 0 {
		I = iS
		goto bo
	}
	qI = m.Env.PyErr_Occurred(m)
	a = m.M
	if qI != 0 {
		fC = e8
		goto M
	}
	qJ = m.G1
	qK = m.G18
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	m.Env.PyErr_SetString(m, qL, qJ+40250)
	a = m.M
	fC = e8
	goto M
br:
	if 1073741823 < fa {
		aa = dO
		goto Z
	}
	i2 = fa + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = i2
	if i2 != 0 {
		aa = dO
		goto Z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	aa = dO
	goto Z
ec:
	qN = m.G24
	if e9 != qN {
		goto ef
	}
	qO = m.G24
	qP = *(*int32)(unsafe.Add(a, uint32(qO)+44))
	qQ = m.T0[qP].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	dN = qQ
bs:
	if dN != 0 {
		goto eg
	}
	bS = 0
	aM = I
	aN = bS
	aO = e5
	aP = z
	aQ = j
	aR = e
	aS = d
	aT = bS
	aU = bS
	aV = bS
	aW = bS
	aX = bS
	goto g
ed:
	i1 = i0 + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = i1
	fa = i1
	dO = I
	goto br
ef:
	qR = m.G23
	if e9 == qR {
		qS = m.G23
		qT = *(*int32)(unsafe.Add(a, uint32(qS)+44))
		qU = m.T0[qT].(func(*base.Module, int32) int32)(m, I)
		a = m.M
		dN = qU
		goto bs
	}
	qV = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[173])))
	qX = m.Env.PyObject_Format(m, I, qW)
	a = m.M
	dN = qX
	goto bs
eg:
	qY = *(*int32)(unsafe.Add(a, uint32(I)))
	fa = qY
	dO = dN
	goto br
ee:
	i5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < i5 {
		ab = dP
		goto k
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = i6
	if i6 != 0 {
		ab = dP
		goto k
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	ab = dP
	goto k
eh:
	jj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jj {
		goto bt
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jk
	if jk != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bt:
	jl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jl {
		goto bu
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = jm
	if jm != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bu:
	jn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if jn <= dU {
		goto bv
	}
	if dU <= jn>>1 {
		goto bv
	}
	jo = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jo {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = jo + 1
ei:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dU + 1
	rm = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(rm+dU<<2))) = aC
ej:
	jp = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jp {
		goto bw
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jq
	if jq != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bw:
	g = ab
	h = z
	i = j
	c = e
	goto N
cv:
	fb = *(*int32)(unsafe.Add(a, uint32(J)+4))
	q5 = m.G25
	if fb != q5 {
		goto ek
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if i8 <= 1073741823 {
		goto el
	}
	ac = J
aa:
	jb = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ri
	rj = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = rj
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S
	jc = *(*int32)(unsafe.Add(a, uint32(S)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	rk = *(*int32)(unsafe.Add(a, uint32(S)+8))
	rl = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	jd = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	je = 25
	jf = 31
	jg = 2
	jh = 7
	aC = Fn5688(m, b+48, 4, rk+rl+5, jd<<(uint(je)%32)>>(uint(jf)%32)+int32(uint32(jd)>>(uint(jg)%32))&jh|(jc<<(uint(je)%32)>>(uint(jf)%32)+int32(uint32(jc)>>(uint(jg)%32))&jh))
	a = m.M
	if aC != 0 {
		goto eh
	}
	ji = ac
	goto cw
bx:
	if 1073741823 < fc {
		ac = dS
		goto aa
	}
	ja = fc + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ja
	if ja != 0 {
		ac = dS
		goto aa
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	ac = dS
	goto aa
ek:
	q6 = m.G24
	if fb != q6 {
		goto em
	}
	q7 = m.G24
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+44))
	q9 = m.T0[q8].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	dQ = q9
by:
	if dQ != 0 {
		goto en
	}
	dR = 0
	aM = J
	aN = S
	aO = 2935
	aP = z
	aQ = j
	aR = e
	aS = d
	aT = dR
	aU = dR
	aV = dR
	aW = dR
	aX = ab
	goto g
el:
	i9 = i8 + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = i9
	fc = i9
	dS = J
	goto bx
em:
	ra = m.G23
	if fb == ra {
		rb = m.G23
		rc = *(*int32)(unsafe.Add(a, uint32(rb)+44))
		rd = m.T0[rc].(func(*base.Module, int32) int32)(m, J)
		a = m.M
		dQ = rd
		goto by
	}
	re = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[173])))
	rg = m.Env.PyObject_Format(m, J, rf)
	a = m.M
	dQ = rg
	goto by
en:
	rh = *(*int32)(unsafe.Add(a, uint32(J)))
	fc = rh
	dS = dQ
	goto bx
bv:
	rn = m.Env.PyList_Append(m, e, aC)
	a = m.M
	if rn != -1 {
		goto ej
	}
	cG = 0
	aM = aC
	aN = cG
	aO = 2935
	aP = z
	aQ = j
	aR = e
	aS = d
	aT = cG
	aU = cG
	aV = cG
	aW = cG
	aX = ab
	goto g
ax:
	rq = m.Env.PyList_Append(m, c, dW)
	a = m.M
	if rq != -1 {
		goto ck
	}
	n = b
	o = f
	p = 2950
	q = bL
	r = 0
	s = g
	t = h
	u = i
	v = c
	w = d
	goto a
ab:
	ed = 0
	af = ad
	ag = b
	ah = f
	ai = kI
	aj = ed
	ak = x
	al = g
	am = h
	an = i
	ao = c
	ap = d
	aq = ed
	ar = 0
	as = ed
	at = ed
	goto c
eo:
	A = m.Env.PyList_New(m, int32(0))
	a = m.M
	if A != 0 {
		goto ep
	}
	n = b
	o = f
	p = 2967
	q = y
	r = x
	s = g
	t = h
	u = i
	v = c
	w = d
	goto a
ac:
	kI = 2966
	kJ = m.G1
	Fn5516(m, kJ+27240, kI, kJ+2659)
	a = m.M
	kK = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < kK {
		goto ab
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = kL
	if kL != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
	goto ab
bz:
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = ad
	kB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < kB {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = kB + 1
eq:
	sw = m.G2
	cN = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[184])))
	sy = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[185])))
	sz = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[186])))
	sA = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[187])))
	sB = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[158])))
	cO = Fn5656(m, sx, sw+2977, sy, bi, sz, sA, sB)
	a = m.M
	if cO == 0 {
		cP = bi
		goto ac
	}
	kC = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < kC {
		goto bA
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = kD
	if kD != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bA:
	kE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < kE {
		goto bB
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = kF
	if kF != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	sC = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cO
	y = Fn5509(m, sD, b+8, -2147483647)
	a = m.M
	kG = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < kG {
		goto bC
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = kH
	if kH != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
bC:
	if y != 0 {
		goto eo
	}
	n = b
	o = f
	p = kp
	q = 0
	r = x
	s = g
	t = h
	u = i
	v = c
	w = d
	goto a
bD:
	sv = *(*int32)(unsafe.Add(a, uint32(d6)+152))
	kx = m.T0[sv].(func(*base.Module, int32, int32) int32)(m, d6, 0)
	a = m.M
	if kx != 0 {
		bi = kx
		goto bz
	}
	ky = m.G5
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	if 1073741823 < kz {
		cP = ky
		goto ac
	}
	kA = m.G5
	*(*int32)(unsafe.Add(a, uint32(kA))) = kz + 1
	cP = kA
	goto ac
az:
	kw = 0
	su = m.Env.PyList_Append(m, c, d5)
	a = m.M
	if su == -1 {
		goto er
	}
	a5 = kw
	a6 = 0
	ae = c
	goto aA
b:
	kp = 2966
	ad = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ad == 0 {
		n = b
		o = f
		p = kp
		q = bL
		r = x
		s = g
		t = h
		u = i
		v = c
		w = d
		goto a
	}
	kq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kq {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kq + 1
es:
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = l0
	kr = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < kr {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = kr + 1
et:
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = l1
	ks = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[189])))
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[190])))
	if kt < 1 {
		goto bD
	}
	ss = *(*int32)(unsafe.Add(a, uint32(d6)+16))
	if ss != 24 {
		goto bD
	}
	ku = m.G1
	kv = kt + -1
	*(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[190]))) = kv
	bV = *(*int32)(unsafe.Add(a, uint32(ku+838996+kv<<2)+uint32(_consts[191])))
	fR = 0
	*(*int64)(unsafe.Add(a, uint32(bV)+16)) = fR
	*(*int64)(unsafe.Add(a, uint32(bV)+8)) = fR
	*(*int64)(unsafe.Add(a, uint32(bV))) = fR
	st = m.Env.PyObject_Init(m, bV, d6)
	a = m.M
	m.Env.PyObject_GC_Track(m, bV)
	a = m.M
	bi = bV
	goto bz
cl:
	rv = m.G12
	if l1 == rv {
		goto bE
	}
	rw = m.G11
	if l1 == rw {
		goto bE
	}
	rx = m.G5
	if l1 != rx {
		goto eu
	}
bE:
	ry = m.G12
	jx = base.B2i32(l1 == ry)
ev:
	if jx == 0 {
		goto ew
	}
	jy = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < jy {
		bh = l1
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = jy + 1
	bh = l1
bF:
	K = Fn5852(m, l0, bh)
	a = m.M
	if K != 0 {
		goto ex
	}
	l4 = 2957
	l5 = g
	l6 = h
	l7 = i
	l8 = c
	l9 = bh
	goto av
ay:
	ru = m.Env.PyList_Append(m, c, dY)
	a = m.M
	if ru != -1 {
		goto cn
	}
	n = b
	o = f
	p = 2955
	q = bL
	r = 0
	s = g
	t = h
	u = i
	v = c
	w = d
	goto a
bG:
	n = b
	o = f
	p = 2957
	q = 0
	r = kl
	s = g
	t = h
	u = i
	v = c
	w = d
	goto a
eu:
	jv = 0
	jw = m.Env.PyObject_IsTrue(m, l1)
	a = m.M
	if jw < jv {
		kl = jv
		goto bG
	}
	jx = jw
	goto ev
ew:
	fd = 0
	jz = m.Env.PyLong_FromLong(m, fd)
	a = m.M
	if jz == fd {
		kl = fd
		goto bG
	}
	bh = jz
	goto bF
ex:
	jA = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < jA {
		goto bH
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = jB
	if jB != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bH:
	jC = *(*int32)(unsafe.Add(a, uint32(K)+4))
	rz = m.G24
	rA = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[169])))
	if jC != rz {
		goto ey
	}
	fe = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if fe&1 == 0 {
		goto ez
	}
	rB = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	k = rB
p:
	if k != 0 {
		goto eA
	}
	bT = 0
	af = K
	ag = b
	ah = f
	ai = 2957
	aj = bT
	ak = bT
	al = g
	am = h
	an = i
	ao = c
	ap = d
	aq = bT
	ar = bT
	as = bT
	at = bT
	goto c
eB:
	jG = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if jE != 0 {
		goto eC
	}
	jH = jG
eD:
	rK = m.Env.PyLong_FromLong(m, jH+-1)
	a = m.M
	k = rK
	goto p
ey:
	rH = m.G23
	if jC != rH {
		goto eE
	}
	t4 = *(*float64)(unsafe.Add(a, uint32(K)+8))
	rI = m.Env.PyFloat_FromDouble(m, base.F64_add(t4, float64(-1)))
	a = m.M
	k = rI
	goto p
ez:
	jE = fe & 2
	jF = int32(uint32(fe) >> 3)
	if jF == 1 {
		goto eB
	}
	if jF != 2 {
		goto eF
	}
	tW = int64(*(*uint32)(unsafe.Add(a, uint32(K)+16)))
	tX = int64(*(*uint32)(unsafe.Add(a, uint32(K)+12)))
	nm = tW<<30 | tX
	if jE != 0 {
		goto eG
	}
	nn = nm
eH:
	rC = m.Env.PyLong_FromLongLong(m, nn+-1)
	a = m.M
	k = rC
	goto p
eF:
	rD = m.G24
	rE = *(*int32)(unsafe.Add(a, uint32(rD)+48))
	rF = *(*int32)(unsafe.Add(a, uint32(rE)+4))
	rG = m.T0[rF].(func(*base.Module, int32, int32) int32)(m, K, jD)
	a = m.M
	k = rG
	goto p
eG:
	nn = 0 - nm
	goto eH
eE:
	rJ = m.Env.PyNumber_Subtract(m, K, jD)
	a = m.M
	k = rJ
	goto p
eC:
	jH = 0 - jG
	goto eD
eA:
	jI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < jI {
		goto bI
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = jJ
	if jJ != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bI:
	rL = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[169])))
	rM = m.G5
	if aD == rM {
		goto bJ
	}
	if k == aD {
		goto e
	}
	jK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	rN = m.G23
	if jK != rN {
		goto eI
	}
	cr = *(*float64)(unsafe.Add(a, uint32(k)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if 15 < uint32(ff) {
		goto eJ
	}
	rO = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if base.F64_ge(cr, base.F64_convert_i32_s(rO*(1-ff&3))) == 0 {
		x = k
		goto b
	}
e:
	jX = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[159])))
	fm = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[192])))
	r2 = *(*int32)(unsafe.Add(a, uint32(fm)+12))
	cL = m.Env.X_PyDict_GetItem_KnownHash(m, r1, fm, r2)
	a = m.M
	if cL == 0 {
		goto eK
	}
	jY = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < jY {
		aF = cL
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = jY + 1
	aF = cL
bK:
	r6 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	r7 = m.G22
	if r6 == r7 {
		goto eL
	}
	j5 = -2147483647
	cM = aF
	bU = 0
	j6 = b + 8
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bU
	L = Fn5509(m, cM, j6, j5)
	a = m.M
	if bU == 0 {
		goto ad
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < j7 {
		goto ad
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = j8
	if j8 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ad:
	j9 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < j9 {
		goto bL
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = ka
	if ka != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
bL:
	if L == 0 {
		goto ae
	}
	fp = *(*int32)(unsafe.Add(a, uint32(L)+4))
	r8 = m.G25
	if fp != r8 {
		goto eN
	}
	kb = *(*int32)(unsafe.Add(a, uint32(L)))
	if kb <= 1073741823 {
		goto eO
	}
	a2 = L
af:
	sl = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[193])))
	aG = m.Env.PyUnicode_Concat(m, sm, a2)
	a = m.M
	if aG != 0 {
		goto eP
	}
	fr = 0
	ce = b
	cf = f
	cg = 2959
	ch = fr
	ci = k
	cj = g
	ck = h
	cl = i
	cm = c
	cn = d
	co = fr
	cp = fr
	cq = a2
	goto J
bM:
	if jW == 0 {
		x = k
		goto b
	}
	goto e
w:
	jW = int32(uint32(d0^-1) >> 31)
	goto bM
ag:
	if cK == 0 {
		goto e
	}
	if cH&2 != 0 {
		goto eQ
	}
	jV = cK
eR:
	d0 = jV
	goto w
eS:
	rZ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	r0 = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	cK = rZ - r0
	goto ag
x:
	if 0 <= cJ {
		jW = cJ
		goto bM
	}
	n = b
	o = f
	p = 2958
	q = 0
	r = k
	s = g
	t = h
	u = i
	v = c
	w = d
	goto a
bJ:
	rX = m.Env.PyObject_RichCompare(m, k, aD, int32(5))
	a = m.M
	rY = Fn5669(m, rX)
	a = m.M
	cJ = rY
	goto x
eI:
	rU = m.G24
	if jK != rU {
		goto bJ
	}
	cH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if cH != fg {
		goto eT
	}
	cI = int32(uint32(cH) >> 3)
eU:
	if cI == 0 {
		goto e
	}
	if cI == 1 {
		goto eS
	}
	jT = cI<<2 + 8
	fi = cI
	fj = k + jT
	fk = aD + jT
eV:
	rV = *(*int32)(unsafe.Add(a, uint32(fj)))
	rW = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = rV - rW
	if uint32(fi) < 2 {
		cK = fl
		goto ag
	}
	jU = -4
	if fl == 0 {
		fi = fi + -1
		fj = fj + jU
		fk = fk + jU
		goto eV
	}
	cK = fl
	goto ag
eJ:
	if uint64(base.I64_reinterpret_f64(cr)<<1) < 18437736874454810624 {
		goto eW
	}
	if base.F64_ge(cr, float64(0)) != 0 {
		goto e
	}
	x = k
	goto b
eW:
	jL = ff & 3
	if base.F64_ge(cr, float64(0)) == 0 {
		goto eX
	}
	if 1 < uint32(jL) {
		goto e
	}
	if base.F64_lt(cr, float64(1.073741824e+09)) != 0 {
		x = k
		goto b
	}
eY:
	aE = m.Env.PyObject_RichCompare(m, k, aD, int32(5))
	a = m.M
	if aE != 0 {
		goto eZ
	}
	n = b
	o = f
	p = 2958
	q = 0
	r = k
	s = g
	t = h
	u = i
	v = c
	w = d
	goto a
eX:
	if jL == 0 {
		x = k
		goto b
	}
	if base.F64_gt(cr, float64(-1.073741824e+09)) != 0 {
		goto e
	}
	goto eY
eZ:
	rP = m.G12
	if aE == rP {
		goto bN
	}
	rQ = m.G11
	if aE == rQ {
		goto bN
	}
	rR = m.G5
	if aE != rR {
		goto e0
	}
bN:
	rS = m.G12
	dZ = base.B2i32(aE == rS)
e1:
	jM = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jM {
		cJ = dZ
		goto x
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jN
	if jN != 0 {
		cJ = dZ
		goto x
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	cJ = dZ
	goto x
e0:
	rT = m.Env.PyObject_IsTrue(m, aE)
	a = m.M
	dZ = rT
	goto e1
eT:
	jO = 3
	fh = cH & jO
	jP = fg & jO
	if !(uint32(fh) <= uint32(jP)) {
		d0 = -1
		goto w
	}
	if !(uint32(jP) <= uint32(fh)) {
		d0 = 1
		goto w
	}
	jQ = 3
	jR = int32(uint32(cH) >> (uint(jQ) % 32))
	jS = (jR - int32(uint32(fg)>>(uint(jQ)%32))) * (1 - fh)
	if jS != 0 {
		d0 = jS
		goto w
	}
	cI = jR
	goto eU
eQ:
	jV = 0 - cK
	goto eR
ae:
	n = b
	o = f
	p = 2959
	q = 0
	r = k
	s = g
	t = h
	u = i
	v = c
	w = d
	goto a
eK:
	jZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jZ == 0 {
		goto e2
	}
	r3 = m.G17
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	r5 = m.Env.PyErr_GivenExceptionMatches(m, jZ, r4)
	a = m.M
	if r5 == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e2:
	j0 = Fn5519(m, fm)
	a = m.M
	if j0 == 0 {
		goto ae
	}
	aF = j0
	goto bK
eL:
	fn = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	j1 = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < j1 {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = j1 + 1
e3:
	j2 = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < j2 {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = j2 + 1
e4:
	j3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < j3 {
		goto bO
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = j4
	if j4 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bO:
	j5 = 2
	cM = fn
	bU = fo
	j6 = b + 4
	goto eM
bP:
	ma = 2959
	mb = k
	mc = g
	md = h
	me = i
	mf = c
	mg = kk
	goto au
bQ:
	if 1073741823 < fq {
		a2 = d2
		goto af
	}
	kd = fq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = kd
	if kd != 0 {
		a2 = d2
		goto af
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	a2 = d2
	goto af
eN:
	r9 = m.G24
	if fp != r9 {
		goto e5
	}
	sa = m.G24
	sb = *(*int32)(unsafe.Add(a, uint32(sa)+44))
	sc = m.T0[sb].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	d1 = sc
bR:
	if d1 == 0 {
		kk = L
		goto bP
	}
	sk = *(*int32)(unsafe.Add(a, uint32(L)))
	fq = sk
	d2 = d1
	goto bQ
eO:
	kc = kb + 1
	*(*int32)(unsafe.Add(a, uint32(L))) = kc
	fq = kc
	d2 = L
	goto bQ
e5:
	sd = m.G23
	if fp == sd {
		se = m.G23
		sf = *(*int32)(unsafe.Add(a, uint32(se)+44))
		sg = m.T0[sf].(func(*base.Module, int32) int32)(m, L)
		a = m.M
		d1 = sg
		goto bR
	}
	sh = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[173])))
	sj = m.Env.PyObject_Format(m, L, si)
	a = m.M
	d1 = sj
	goto bR
eP:
	ke = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ke {
		goto bS
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = kf
	if kf != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bS:
	kg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if kg <= d3 {
		goto bT
	}
	if d3 <= kg>>1 {
		goto bT
	}
	kh = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < kh {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = kh + 1
e6:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d3 + 1
	sn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(sn+d3<<2))) = aG
e7:
	ki = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ki {
		x = k
		goto b
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = kj
	if kj != 0 {
		x = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	x = k
	goto b
bT:
	so = m.Env.PyList_Append(m, c, aG)
	a = m.M
	if so == -1 {
		kk = aG
		goto bP
	}
	goto e7
er:
	n = b
	o = f
	p = 2964
	q = kw
	r = 0
	s = g
	t = h
	u = i
	v = c
	w = d
	goto a
ep:
	kM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	sE = m.G24
	sF = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[169])))
	if kM != sE {
		goto e8
	}
	fs = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if fs&1 == 0 {
		goto e9
	}
	kN = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < kN {
		bY = bW
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = kN + 1
	bY = bW
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bY
	kS = m.G1
	sP = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = sP
	kT = b + 8
	sQ = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[177])))
	sR = m.G33
	ft = *(*int32)(unsafe.Add(a, uint32(sR)+4))
	if sQ != ft {
		goto fa
	}
	kU = 24
fb:
	sU = m.G33
	kV = *(*int32)(unsafe.Add(a, uint32(sU+kU)))
	if kV == 0 {
		goto bV
	}
	sV = m.G33
	sW = m.T0[kV].(func(*base.Module, int32, int32, int32, int32) int32)(m, sV, kT, -2147483646, 0)
	a = m.M
	a3 = sW
fc:
	kW = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < kW {
		goto bW
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = kX
	if kX != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bW:
	fu = 0
	kY = 2967
	if a3 == fu {
		eg = kY
		eh = y
		ei = x
		ej = g
		ek = h
		el = i
		em = c
		en = A
		eo = fu
		goto s
	}
	T = m.Env.PyObject_GetIter(m, a3)
	a = m.M
	if T != 0 {
		goto fd
	}
	b0 = b
	b1 = f
	b2 = kY
	b3 = y
	b4 = x
	b5 = g
	b6 = h
	b7 = i
	b8 = c
	b9 = d
	ca = a3
	cb = A
	cc = fu
	cd = 0
	goto H
bX:
	eg = 2967
	eh = y
	ei = x
	ej = g
	ek = h
	el = i
	em = c
	en = A
	eo = 0
	goto s
q:
	if bX == 0 {
		goto bX
	}
	bY = bX
	goto bU
fe:
	kQ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if kO != 0 {
		goto ff
	}
	kR = kQ
fg:
	sO = m.Env.PyLong_FromLong(m, kR+1)
	a = m.M
	bX = sO
	goto q
e8:
	sL = m.G23
	if kM != sL {
		goto fh
	}
	t5 = *(*float64)(unsafe.Add(a, uint32(y)+8))
	sM = m.Env.PyFloat_FromDouble(m, base.F64_add(t5, float64(1)))
	a = m.M
	bX = sM
	goto q
e9:
	kO = fs & 2
	kP = int32(uint32(fs) >> 3)
	if kP == 1 {
		goto fe
	}
	if kP != 2 {
		goto fi
	}
	tY = int64(*(*uint32)(unsafe.Add(a, uint32(y)+16)))
	tZ = int64(*(*uint32)(unsafe.Add(a, uint32(y)+12)))
	no = tY<<30 | tZ
	if kO != 0 {
		goto fj
	}
	np = no
fk:
	sG = m.Env.PyLong_FromLongLong(m, np+1)
	a = m.M
	bX = sG
	goto q
fi:
	sH = m.G24
	sI = *(*int32)(unsafe.Add(a, uint32(sH)+48))
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	sK = m.T0[sJ].(func(*base.Module, int32, int32) int32)(m, y, bW)
	a = m.M
	bX = sK
	goto q
fj:
	np = 0 - no
	goto fk
fh:
	sN = m.Env.PyNumber_Add(m, y, bW)
	a = m.M
	bX = sN
	goto q
ff:
	kR = 0 - kQ
	goto fg
bV:
	sX = m.G33
	sY = m.Env.PyObject_VectorcallDict(m, sX, kT, int32(-2147483646), int32(0))
	a = m.M
	a3 = sY
	goto fc
fa:
	sS = int32(*(*uint8)(unsafe.Add(a, uint32(ft)+85)))
	if sS&8 == 0 {
		goto bV
	}
	sT = *(*int32)(unsafe.Add(a, uint32(ft)+28))
	kU = sT
	goto fb
fd:
	kZ = 2967
	sZ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	k0 = *(*int32)(unsafe.Add(a, uint32(sZ)+112))
	if k0 == 0 {
		k1 = 0
		af = T
		ag = b
		ah = f
		ai = kZ
		aj = y
		ak = x
		al = g
		am = h
		an = i
		ao = c
		ap = d
		aq = a3
		ar = A
		as = k1
		at = k1
		goto c
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < k2 {
		goto bY
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = k3
	if k3 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bY:
	a4 = 0
fl:
	B = m.T0[k0].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	if B != 0 {
		goto fm
	}
	k4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k4 == 0 {
		goto fn
	}
	s0 = m.G27
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)))
	s2 = Fn5540(m, k4, s1)
	a = m.M
	if s2 == 0 {
		goto fo
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fn:
	k5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < k5 {
		goto bZ
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = k6
	if k6 != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bZ:
	Fn5484(m, a4)
	a = m.M
	k7 = m.Env.PyNumber_InPlaceAdd(m, c, A)
	a = m.M
	if k7 == 0 {
		goto bX
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < k8 {
		goto b0
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = k9
	if k9 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
b0:
	la = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < la {
		goto b1
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = lb
	if lb != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b1:
	a5 = y
	a6 = x
	ae = k7
	goto aA
f:
	lB = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < lB {
		bm = T
		bn = 2967
		bo = y
		bp = x
		bq = g
		br = h
		bs = i
		bt = c
		bu = d
		bv = aJ
		bw = A
		bx = aK
		by = aL
		goto i
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = lC
	lD = 2967
	if lC == 0 {
		mz = aI
		mA = T
		mB = lD
		mC = y
		mD = x
		mE = g
		mF = h
		mG = i
		mH = c
		mI = d
		mJ = aJ
		mK = A
		mL = aK
		mM = aL
		goto al
	}
	bm = T
	bn = lD
	bo = y
	bp = x
	bq = g
	br = h
	bs = i
	bt = c
	bu = d
	bv = aJ
	bw = A
	bx = aK
	by = aL
	goto i
fp:
	aI = B
	aJ = lA
	aK = bj
	aL = d7
	goto f
ah:
	ln = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ts
	tt = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tt
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	lo = *(*int32)(unsafe.Add(a, uint32(U)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	tu = *(*int32)(unsafe.Add(a, uint32(U)+8))
	tv = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	lp = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	lq = 25
	lr = 31
	ls = 2
	lt = 7
	bj = Fn5688(m, b+48, 4, tu+tv+12, lp<<(uint(lq)%32)>>(uint(lr)%32)+int32(uint32(lp)>>(uint(ls)%32))&lt|(lo<<(uint(lq)%32)>>(uint(lr)%32)+int32(uint32(lo)>>(uint(ls)%32))&lt))
	a = m.M
	if bj != 0 {
		goto fq
	}
	aI = B
	aJ = U
	aK = 0
	aL = aH
	goto f
fo:
	eb = 0
	if a4 != 0 {
		aI = a4
		aJ = eb
		aK = eb
		aL = eb
		goto f
	}
	lm = 0
	af = T
	ag = b
	ah = f
	ai = kZ
	aj = y
	ak = x
	al = g
	am = h
	an = i
	ao = c
	ap = d
	aq = lm
	ar = A
	as = eb
	at = lm
	goto c
fm:
	if a4 == 0 {
		goto ai
	}
	lc = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < lc {
		goto ai
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ld
	if ld != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ai:
	d7 = 0
	bZ = Fn5852(m, y, B)
	a = m.M
	if bZ == 0 {
		le = 0
		aI = B
		aJ = le
		aK = le
		aL = d7
		goto f
	}
	N = Fn5860(m, bZ)
	a = m.M
	if N == 0 {
		aI = B
		aJ = bZ
		aK = 0
		aL = d7
		goto f
	}
	lf = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < lf {
		goto b2
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = lg
	if lg != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
b2:
	fv = *(*int32)(unsafe.Add(a, uint32(N)+4))
	s3 = m.G25
	if fv != s3 {
		goto fr
	}
	lh = *(*int32)(unsafe.Add(a, uint32(N)))
	if lh <= 1073741823 {
		goto fs
	}
	U = N
aj:
	fx = *(*int32)(unsafe.Add(a, uint32(B)+4))
	tg = m.G25
	if fx != tg {
		goto ft
	}
	ll = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ll {
		aH = B
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ll + 1
	aH = B
	goto ah
b3:
	if 1073741823 < fw {
		U = d9
		goto aj
	}
	lk = fw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = lk
	if lk != 0 {
		U = d9
		goto aj
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	U = d9
	goto aj
fr:
	s4 = m.G24
	if fv != s4 {
		goto fu
	}
	s5 = m.G24
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)+44))
	s7 = m.T0[s6].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	d8 = s7
b4:
	if d8 != 0 {
		goto fv
	}
	lj = 0
	aI = B
	aJ = lj
	aK = lj
	aL = N
	goto f
fs:
	li = lh + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = li
	d9 = N
	fw = li
	goto b3
fu:
	s8 = m.G23
	if fv == s8 {
		s9 = m.G23
		ta = *(*int32)(unsafe.Add(a, uint32(s9)+44))
		tb = m.T0[ta].(func(*base.Module, int32) int32)(m, N)
		a = m.M
		d8 = tb
		goto b4
	}
	tc = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[173])))
	te = m.Env.PyObject_Format(m, N, td)
	a = m.M
	d8 = te
	goto b4
fv:
	tf = *(*int32)(unsafe.Add(a, uint32(N)))
	d9 = d8
	fw = tf
	goto b3
ft:
	th = m.G24
	if fx != th {
		goto fw
	}
	ti = m.G24
	tj = *(*int32)(unsafe.Add(a, uint32(ti)+44))
	tk = m.T0[tj].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	ea = tk
b5:
	if ea != 0 {
		aH = ea
		goto ah
	}
	aI = B
	aJ = U
	aK = 0
	aL = d7
	goto f
fw:
	tl = m.G23
	if fx == tl {
		tm = m.G23
		tn = *(*int32)(unsafe.Add(a, uint32(tm)+44))
		to = m.T0[tn].(func(*base.Module, int32) int32)(m, B)
		a = m.M
		ea = to
		goto b5
	}
	tp = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[173])))
	tr = m.Env.PyObject_Format(m, B, tq)
	a = m.M
	ea = tr
	goto b5
fq:
	lu = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < lu {
		goto b6
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = lv
	if lv != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
b6:
	lw = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < lw {
		goto b7
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = lx
	if lx != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
b7:
	tw = *(*int32)(unsafe.Add(a, uint32(A)+16))
	fy = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if tw <= fy {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = fy + 1
	tx = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(tx+fy<<2))) = bj
	ec = 0
ak:
	lA = 0
	if ec == lA {
		a4 = B
		goto fl
	}
	goto fp
fx:
	fz = m.Env.PyList_Append(m, A, bj)
	a = m.M
	ly = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ly {
		ec = fz
		goto ak
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = lz
	if lz != 0 {
		ec = fz
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	ec = fz
	goto ak
cp:
	lE = m.Env.PyObject_IsTrue(m, l2)
	a = m.M
	if 0 <= lE {
		lF = lE
		goto cq
	}
	n = b
	o = f
	p = 2969
	q = a5
	r = a6
	s = g
	t = h
	u = i
	v = ae
	w = d
	goto a
cr:
	a7 = m.Env.PyList_New(m, int32(2))
	a = m.M
	if a7 == 0 {
		n = b
		o = f
		p = 2971
		q = a5
		r = a6
		s = g
		t = h
		u = i
		v = ae
		w = d
		goto a
	}
	tC = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[197])))
	lG = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < lG {
		lH = fA
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(fA))) = lG + 1
	tD = m.G1
	tE = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[197])))
	lH = tE
fy:
	lI = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	*(*int32)(unsafe.Add(a, uint32(lI))) = lH
	tF = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[198])))
	lJ = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < lJ {
		lK = fB
		lL = lI
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = lJ + 1
	tG = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[198])))
	tI = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	lK = tH
	lL = tI
fz:
	*(*int32)(unsafe.Add(a, uint32(lL)+4)) = lK
	ee = m.Env.PyNumber_InPlaceAdd(m, ae, a7)
	a = m.M
	if ee == 0 {
		ef = 0
		af = a7
		ag = b
		ah = f
		ai = 2971
		aj = a5
		ak = a6
		al = g
		am = h
		an = i
		ao = ae
		ap = d
		aq = ef
		ar = ef
		as = ef
		at = ef
		goto c
	}
	lM = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < lM {
		goto b8
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = lN
	if lN != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
b8:
	lO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < lO {
		bk = ee
		goto O
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = lP
	if lP != 0 {
		bk = ee
		goto O
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	bk = ee
	goto O
cs:
	lQ = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = tL
	tM = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = tM
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a8
	tN = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	lR = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	lS = Fn5688(m, b+68, 3, tN+8, lR<<25>>31+int32(uint32(lR)>>2)&7)
	a = m.M
	if lS == 0 {
		eg = 2973
		eh = a5
		ei = a6
		ej = g
		ek = h
		el = i
		em = bk
		en = a8
		eo = 0
		goto s
	}
	lT = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < lT {
		goto b9
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = lU
	if lU != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
b9:
	mY = b
	mZ = lS
	dl = a5
	dm = a6
	dn = g
	do = h
	dp = i
	dq = bk
	dr = d
	goto cb
cf:
	my = mw + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = my
	eu = 0
	if my != 0 {
		bm = aN
		bn = aO
		bo = eu
		bp = eu
		bq = aX
		br = aP
		bs = aQ
		bt = aR
		bu = aS
		bv = aT
		bw = aU
		bx = aV
		by = aW
		goto i
	}
	mz = aM
	mA = aN
	mB = aO
	mC = eu
	mD = eu
	mE = aX
	mF = aP
	mG = aQ
	mH = aR
	mI = aS
	mJ = aT
	mK = aU
	mL = aV
	mM = aW
	goto al
}
