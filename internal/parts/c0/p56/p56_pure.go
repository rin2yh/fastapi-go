//go:build !arm64 && !amd64

package p56

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p55"
	"unsafe"
)

func Fn4766(m *base.Module, l0 int32) int32 {
	a := m.M
	var ec, i, ed, bf, ee, ef, eg, bg, bh, as, aG, bi, bj, bk, bl, bm int32
	var bn, aH, eh, ei, ej, ek, aI, bo, aJ, bp, el, bq, aK, em, br, en int32
	var bs, bt, bu, bv, bw, bx, by, aL, k, Y, bz, bA, aM, eo, ep, N int32
	var at, I, eq, er, bB, bC, es, bD, bE, aN, Z, et, eu, aO, au, aP int32
	var aQ, av, aw, aR, ax, aS, aT, ev, ew, bF, bG, ay, ex, az, bH, bI int32
	var ey, bJ, bK, ez, C, bL, eA, bM, eB, bN, eC, bO, eD, bP, eE, bQ int32
	var eF, bR, eG, bS, bT, bU, aU, eH, eI, eJ, bV, eK, bW, aa, bX, bY int32
	var bZ, b0, eL, eM, aV, eN, eO, eP, b1, b2, b3, b4, b5, b6, b7, eQ int32
	var eR, eS, eT, eU, aW, eV, eW, eX, eY, aX, eZ, e0, b8, e1, e2, e3 int32
	var e4, e5, e6, e7, b9, O, e8, ca, n, cb, cc, aA, cd, P, ce, e9 int32
	var fa, fb, cf, cg, Q, ch, fc, fd, fe, ci, cj, ck, cl, aY, ff, fg int32
	var aZ, fh, o, cm, cn, aB, co, R, cp, fi, fj, fk, cq, cr, S, cs int32
	var fl, fm, fn, ct, cu, cv, cw, a0, fo, fp, cx, fq, J, cy, fr, cz int32
	var T, cA, fs, ft, fu, cB, cC, cD, cE, a1, fv, fw, fx, b, fy, fz int32
	var cF, cG, cH, fA, fB, cI, a2, K, j, cJ, cK, fC, fD, fE, cL, cM int32
	var fF, fG, fH, cN, cO, fI, fJ, fK, cP, cQ, fL, fM, fN, a3, ab, fO int32
	var fP, fQ, fR, p, fS, ac, fT, fU, fV, cR, fW, fX, cS, cT, cU, cV int32
	var ad, l, cW, cX, fY, fZ, f0, cY, cZ, f1, f2, f3, a4, ae, f4, f5 int32
	var f6, f7, q, f8, af, f9, ga, gb, c0, gc, gd, c1, c2, c3, c4, aC int32
	var r, c5, c6, ge, gf, gg, a5, ag, gh, gi, gj, gk, s, gl, ah, gm int32
	var gn, gp, c7, gq, gr, c8, c9, da, db, aD, t, dc, dd, gs, gt, gu int32
	var a6, ai, gv, gw, gx, gy, u, gz, aj, gA, gB, gC, de, gD, gE, df int32
	var dg, dh, di, aE, v, dj, dk, gF, gG, gH, a7, ak, gI, gJ, gK, gL int32
	var w, gM, al, gN, gO, gP, dl, gQ, gR, dm, dn, do, dp, dq, dr, gS int32
	var gT, L, gU, ds, dt, gV, gW, gX, du, dv, dw, dx, x, dy, dz, dA int32
	var gY, gZ, g0, dB, am, g1, g2, g3, g4, D, g5, an, dC, g6, g7, g8 int32
	var dD, dE, y, dF, dG, g9, ha, hb, ao, dH, hc, hd, he, hf, E, hg int32
	var ap, dI, dJ, hh, hi, hj, dK, dL, z, a8, dM, dN, hk, hl, hm, aq int32
	var hn, ho, hp, hq, F, hr, ar, dO, hs, ht, hu, dP, dQ, U, dR, hv int32
	var hw, hx, dS, dT, A, B, V, W, X, c, e, f, d, dU, dV, dW int32
	var dX, G, H, dY, dZ, d0, a9, ba, d1, d2, hy, hz, hA, bb, bc, d3 int32
	var d4, d5, d6, g, h, hB, d7, hC, hD, bd, d8, aF, hE, d9, ea, hF int32
	var hG, hH, hI, hJ, hK, eb, be int32
	var hL int64
	_, _, _, _, _, _, _, _, _, _ = el, fS, f8, gl, gz, gM, gU, g5, hg, hr
	ec = m.G0
	i = ec - 256
	m.G0 = i
	ed = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[0])))
	if bf == 0 {
		goto R
	}
	if bf != l0 {
		goto S
	}
	be = 0
s:
	m.G0 = i + 256
	return be
R:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bg {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bg + 1
T:
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[0]))) = l0
	as = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[1]))) = as
	aG = 0
	if as != 0 {
		goto U
	}
	g = aG
	h = 1
b:
	hB = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[0])))
	if d7 == 0 {
		goto V
	}
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[1])))
	if g^1|base.B2i32(hD == 0) != 0 {
		aF = d7
		goto W
	}
	bd = m.G1
	Fn4778(m, bd+61466, h, bd+2419)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[0])))
	if d8 == 0 {
		goto e
	}
	aF = d8
W:
	hE = m.G1
	*(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[0]))) = 0
	d9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d9 {
		goto e
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ea
	if ea != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
e:
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[0])))
	if hK != 0 {
		goto X
	}
	eb = -1
Y:
	be = eb
	goto s
S:
	ee = m.G1
	ef = m.G6
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	m.Env.PyErr_SetString(m, eg, ee+121191)
	a = m.M
	be = -1
	goto s
U:
	bi = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bi {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bi + 1
Z:
	bj = m.G1
	bk = m.Env.PyImport_AddModuleRef(m, bj+24444)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[2]))) = bk
	if bk == 0 {
		g = aG
		h = 1
		goto b
	}
	bl = m.G1
	bm = m.Env.PyImport_AddModuleRef(m, bl+78359)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[3]))) = bm
	if bm == 0 {
		g = aG
		h = 1
		goto b
	}
	bn = 0
	aH = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[0])))
	ei = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[2])))
	ej = m.Env.PyObject_SetAttrString(m, eh, aH+104043, ei)
	a = m.M
	if !(bn <= ej) {
		g = bn
		h = 1
		goto b
	}
	ek = m.G7
	aI = *(*int32)(unsafe.Add(a, uint32(ek)))
	if aI&-65536 == 51314688 {
		goto aa
	}
	bo = 16
	*(*int32)(unsafe.Add(a, uint32(i+32))) = int32(uint32(aI) >> 24)
	*(*int32)(unsafe.Add(a, uint32(i+36))) = int32(uint32(aI)>>(uint(bo)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 64424509443
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aJ + 61471
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = aJ + 60639
	bp = i + 48
	el = m.Env.PyOS_snprintf(m, bp, int32(200), aJ+90976, i+bo)
	a = m.M
	bq = 1
	aK = 0
	em = m.Env.PyErr_WarnEx(m, aK, bp, bq)
	a = m.M
	if em < aK {
		g = aK
		h = bq
		goto b
	}
aa:
	br = 0
	en = m.G1
	bs = m.Env.PyTuple_New(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[4]))) = bs
	if bs == 0 {
		g = br
		h = 1
		goto b
	}
	bt = 0
	bu = m.G1
	bv = m.Env.PyBytes_FromStringAndSize(m, bu+122975, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[5]))) = bv
	if bv == 0 {
		g = bt
		h = 1
		goto b
	}
	bw = 0
	bx = m.G1
	by = m.Env.PyUnicode_FromStringAndSize(m, bx+122975, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[6]))) = by
	if by == 0 {
		g = bw
		h = 1
		goto b
	}
	aL = 0
	k = m.Env.PyBytes_FromStringAndSize(m, aL, int32(1335))
	a = m.M
	if k == aL {
		g = aL
		h = 1
		goto b
	}
	Y = k + 16
	bz = 0
	bA = bz
	aM = bz
ab:
	eo = m.G1
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(eo+346736+aM))))
	N = bA
	at = ep | 65280
	I = aM + 1
ac:
	if at&1 == 0 {
		goto ad
	}
	eq = m.G1
	er = int32(*(*uint8)(unsafe.Add(a, uint32(eq+346736+I))))
	*(*uint8)(unsafe.Add(a, uint32(Y+N))) = uint8(er)
	bB = 1
	av = N + bB
	aw = I + bB
ae:
	if 1335 <= uint32(av) {
		goto af
	}
	if at&512 == 0 {
		bA = av
		aM = aw
		goto ab
	}
	N = av
	at = int32(uint32(at) >> 1)
	I = aw
	goto ac
af:
	if aw != 982 {
		goto ag
	}
	aR = 0
	ax = aR
	aS = aR
	aT = aR
ah:
	ev = m.G1
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(ev+346416+ax))))
	bF = ew & 511
	bG = 0
	ay = m.Env.PyUnicode_DecodeUTF8(m, Y+aS, bF, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = ay
	if ay == bG {
		az = ay
		goto t
	}
	if uint32(aT) < 16 {
		az = ay
		goto t
	}
	m.Env.PyUnicode_InternInPlace(m, i+48)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(i)+48))
	az = ex
t:
	if az != 0 {
		goto ai
	}
	bH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bH {
		goto i
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bI
	if bI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	g = 0
	h = 1
	goto b
ad:
	bC = I + 2
	es = m.G1
	bD = es + 346736 + I
	bE = int32(*(*int8)(unsafe.Add(a, uint32(bD))))
	aN = bE & 255
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(bD+1))))
	if bE <= -1 {
		goto aj
	}
	aO = bC
	au = Z
	aP = aN
u:
	aQ = au + 3
	if aQ == 0 {
		goto ak
	}
	base.MemoryCopy(m, Y+N, Y+(N-(aP+au))+-3, aQ)
ak:
	av = aQ + N
	aw = aO
	goto ae
aj:
	if !(base.I32_extend8_s(Z) < 0) {
		aO = bC
		au = Z & 31
		aP = Z<<2&384 + aN
		goto u
	}
	et = m.G1
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(et+346736+I+2))))
	aO = I + 3
	au = eu
	aP = Z<<7&16256 + aN
	goto u
v:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = d5
	h = d6
	goto b
ag:
	hy = m.G1
	hz = m.G6
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	m.Env.PyErr_SetString(m, hA, hy+89267)
	a = m.M
	bb = 1
	bc = 0
	d3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d3 {
		g = bc
		h = bb
		goto b
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d4
	if d4 != 0 {
		g = bc
		h = bb
		goto b
	}
	d5 = bc
	d6 = bb
	goto v
al:
	ez = m.G1
	C = Y + bJ
	bL = m.Env.PyBytes_FromStringAndSize(m, C, int32(69))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[7]))) = bL
	if bL == 0 {
		goto f
	}
	eA = m.G1
	bM = m.Env.PyBytes_FromStringAndSize(m, C+69, int32(20))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[8]))) = bM
	if bM == 0 {
		goto f
	}
	eB = m.G1
	bN = m.Env.PyBytes_FromStringAndSize(m, C+89, int32(27))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[9]))) = bN
	if bN == 0 {
		goto f
	}
	eC = m.G1
	bO = m.Env.PyBytes_FromStringAndSize(m, C+116, int32(30))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[10]))) = bO
	if bO == 0 {
		goto f
	}
	eD = m.G1
	bP = m.Env.PyBytes_FromStringAndSize(m, C+146, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[11]))) = bP
	if bP == 0 {
		goto f
	}
	eE = m.G1
	bQ = m.Env.PyBytes_FromStringAndSize(m, C+162, int32(36))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[12]))) = bQ
	if bQ == 0 {
		goto f
	}
	eF = m.G1
	bR = m.Env.PyBytes_FromStringAndSize(m, C+198, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[13]))) = bR
	if bR == 0 {
		goto f
	}
	eG = m.G1
	bS = m.Env.PyBytes_FromStringAndSize(m, C+210, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[14]))) = bS
	if bS == 0 {
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bT {
		goto w
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bU
	if bU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	aU = 128
am:
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH+923860+aU)))
	eJ = m.Env.PyObject_Hash(m, eI)
	a = m.M
	if eJ == -1 {
		goto i
	}
	bV = aU + 4
	if bV != 480 {
		aU = bV
		goto am
	}
	eK = m.G8
	*(*int32)(unsafe.Add(a, uint32(i))) = eK
	bW = 1
	aa = m.Env.PyTuple_Pack(m, bW, i)
	a = m.M
	if aa == 0 {
		goto an
	}
	bX = m.G1
	bY = Fn4767(m, 0, bX+722080, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[15]))) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bZ {
		aV = bY
		goto ao
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b0
	if b0 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ap:
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[15])))
	aV = eM
ao:
	if aV != 0 {
		b1 = aV
		goto x
	}
an:
	eN = m.Env.PyErr_Occurred(m)
	a = m.M
	if eN == 0 {
		goto aq
	}
	g = bW
	h = 1
	goto b
ai:
	ey = m.G1
	*(*int32)(unsafe.Add(a, uint32(ey+923860+ax+128))) = az
	bJ = aS + bF
	bK = aT + 1
	if bK != 80 {
		ax = ax + 4
		aS = bJ
		aT = bK
		goto ah
	}
	goto al
f:
	a9 = 1
	ba = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d1 {
		g = ba
		h = a9
		goto b
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d2
	if d2 == 0 {
		d5 = ba
		d6 = a9
		goto v
	}
	g = ba
	h = a9
	goto b
x:
	b2 = m.G1
	b3 = 0
	b4 = Fn4767(m, b1, b2+722168, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[16]))) = b4
	if b4 == b3 {
		goto ar
	}
	b5 = m.G1
	b6 = 0
	b7 = Fn4767(m, b6, b5+722188, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[17]))) = b7
	if b7 != 0 {
		goto as
	}
ar:
	eQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eQ != 0 {
		goto c
	}
as:
	eR = m.Env.PyErr_Occurred(m)
	a = m.M
	if eR != 0 {
		goto c
	}
	eS = m.Env.PyErr_Occurred(m)
	a = m.M
	if eS != 0 {
		goto c
	}
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[18])))
	if eU == 0 {
		goto at
	}
	aW = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[0])))
	eW = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[19])))
	eX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[20])))
	eY = m.Env.PyObject_SetAttr(m, eV, eW, eX)
	a = m.M
	if eY < 0 {
		goto c
	}
at:
	aX = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aX == 0 {
		goto c
	}
	eZ = m.G1
	e0 = m.Env.PyDict_GetItemString(m, aX, eZ+61471)
	a = m.M
	if e0 != 0 {
		goto au
	}
	b8 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[0])))
	e2 = m.Env.PyDict_SetItemString(m, aX, b8+61471, e1)
	a = m.M
	if e2 < 0 {
		goto c
	}
au:
	e3 = Fn4768(m)
	a = m.M
	if e3 < 0 {
		goto c
	}
	e4 = Fn4769(m)
	a = m.M
	if e4 < 0 {
		goto c
	}
	e5 = Fn4770(m)
	a = m.M
	if e5 < 0 {
		goto c
	}
	e6 = Fn4771(m)
	a = m.M
	if e6 < 0 {
		goto c
	}
	e7 = Fn4772(m)
	a = m.M
	if e7 < 0 {
		goto c
	}
	b9 = m.G1
	hL = *(*int64)(unsafe.Add(a, uint32(b9)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = hL
	O = 1
	e8 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[22])))
	ca = 0
	n = Fn4773(m, e8, i+48, 2, ca, ca)
	a = m.M
	if n != 0 {
		goto av
	}
	g = O
	h = 3
	goto b
aq:
	eO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[15])))
	b1 = eP
	goto x
c:
	d0 = 1
	g = d0
	h = d0
	goto b
av:
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[23])))
	aA = 3
	cd = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[21])))
	P = Fn4774(m, n, cd)
	a = m.M
	if P == 0 {
		A = aA
		B = n
		goto d
	}
	ce = 0
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[1])))
	fb = m.Env.PyDict_SetItem(m, fa, cd, P)
	a = m.M
	if fb < ce {
		c = P
		e = aA
		f = ce
		d = n
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cf {
		goto y
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cg
	if cg != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
y:
	Q = Fn4774(m, n, cc)
	a = m.M
	if Q == 0 {
		A = aA
		B = n
		goto d
	}
	ch = 0
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[1])))
	fe = m.Env.PyDict_SetItem(m, fd, cc, Q)
	a = m.M
	if fe < ch {
		c = Q
		e = aA
		f = ch
		d = n
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ci {
		goto z
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cj
	if cj != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	ck = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ck {
		goto A
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cl
	if cl != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	aY = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = fg
	aZ = 0
	fh = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[26])))
	o = Fn4773(m, fh, i+48, 2, aZ, aZ)
	a = m.M
	if o != 0 {
		goto aw
	}
	g = O
	h = 4
	goto b
g:
	dY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dY {
		g = O
		h = G
		goto b
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dZ
	if dZ != 0 {
		g = O
		h = G
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	g = O
	h = G
	goto b
a:
	dU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dU {
		goto B
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dV
	if dV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if c == 0 {
		goto j
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dW {
		goto j
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dX
	if dX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if f == 0 {
		g = O
		h = e
		goto b
	}
	G = e
	H = f
	goto g
h:
	c = 0
	e = V
	f = W
	d = X
	goto a
d:
	V = A
	W = 0
	X = B
	goto h
aw:
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[25])))
	aB = 4
	co = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[24])))
	R = Fn4774(m, o, co)
	a = m.M
	if R == 0 {
		V = aB
		W = aZ
		X = o
		goto h
	}
	cp = 0
	fi = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[1])))
	fk = m.Env.PyDict_SetItem(m, fj, co, R)
	a = m.M
	if fk < cp {
		c = R
		e = aB
		f = cp
		d = o
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cq {
		goto C
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cr
	if cr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
C:
	S = Fn4774(m, o, cn)
	a = m.M
	if S == 0 {
		A = aB
		B = o
		goto d
	}
	cs = 0
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[1])))
	fn = m.Env.PyDict_SetItem(m, fm, cn, S)
	a = m.M
	if fn < cs {
		c = S
		e = aB
		f = cs
		d = o
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ct {
		goto D
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cu
	if cu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
D:
	cv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cv {
		goto E
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cw
	if cw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	a0 = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[28])))
	cx = 1
	fq = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[29])))
	J = Fn4773(m, fp, i+48, cx, fq, cx)
	a = m.M
	if J == 0 {
		g = 1
		h = 6
		goto b
	}
	cy = 6
	fr = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[27])))
	T = Fn4774(m, J, cz)
	a = m.M
	if T == 0 {
		A = cy
		B = J
		goto d
	}
	cA = 0
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[1])))
	fu = m.Env.PyDict_SetItem(m, ft, cz, T)
	a = m.M
	if fu < cA {
		c = T
		e = cy
		f = cA
		d = J
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cB {
		goto F
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cC
	if cC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
F:
	cD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cD {
		goto G
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cE
	if cE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
G:
	a1 = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[30])))
	fw = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[31])))
	fx = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[32])))
	b = Fn4775(m, fv, fw, fx)
	a = m.M
	if b == 0 {
		g = 1
		h = 9
		goto b
	}
	fy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fz = m.G9
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[33])))
	cH = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[34])))
	if fy != fz {
		goto ax
	}
	fA = m.Env.PyDict_SetItem(m, b, cH, cG)
	a = m.M
	cI = fA
ay:
	a2 = 0
	if a2 <= cI {
		goto az
	}
	V = 20
	W = a2
	X = b
	goto h
ax:
	fB = m.Env.PyObject_SetItem(m, b, cH, cG)
	a = m.M
	cI = fB
	goto ay
az:
	K = 22
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		V = K
		W = a2
		X = b
		goto h
	}
	cJ = 0
	cK = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[35])))
	fD = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[36])))
	fE = m.Env.PyDict_SetItem(m, j, fC, fD)
	a = m.M
	if fE < cJ {
		c = j
		e = K
		f = cJ
		d = b
		goto a
	}
	cL = 0
	cM = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[37])))
	fG = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[38])))
	fH = m.Env.PyDict_SetItem(m, j, fF, fG)
	a = m.M
	if fH < cL {
		c = j
		e = K
		f = cL
		d = b
		goto a
	}
	cN = 0
	cO = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[39])))
	fJ = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[40])))
	fK = m.Env.PyDict_SetItem(m, j, fI, fJ)
	a = m.M
	if fK < cN {
		c = j
		e = K
		f = cN
		d = b
		goto a
	}
	cP = 0
	cQ = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[41])))
	fM = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[42])))
	fN = m.Env.PyDict_SetItem(m, j, fL, fM)
	a = m.M
	if fN < cP {
		c = j
		e = K
		f = cP
		d = b
		goto a
	}
	a3 = 0
	ab = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[43])))
	fP = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[31])))
	fQ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[1])))
	fR = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[44])))
	p = Fn4776(m, ab+721952, a3, fO, fP, fQ, fR)
	a = m.M
	if p == a3 {
		c = j
		e = K
		f = a3
		d = b
		goto a
	}
	fS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+76)) = j
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ac + 1
	if ac == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	fT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fU = m.G9
	fV = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[45])))
	if fT != fU {
		goto aA
	}
	fW = m.Env.PyDict_SetItem(m, b, cR, p)
	a = m.M
	cS = fW
aB:
	cT = 0
	if cT <= cS {
		goto aC
	}
	c = cT
	e = K
	f = p
	d = b
	goto a
aA:
	fX = m.Env.PyObject_SetItem(m, b, cR, p)
	a = m.M
	cS = fX
	goto aB
aC:
	cU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cU {
		goto H
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cV
	if cV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	ad = 36
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		A = ad
		B = b
		goto d
	}
	cW = 0
	cX = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[46])))
	fZ = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[47])))
	f0 = m.Env.PyDict_SetItem(m, l, fY, fZ)
	a = m.M
	if f0 < cW {
		c = cW
		e = ad
		f = l
		d = b
		goto a
	}
	cY = 0
	cZ = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[48])))
	f2 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[49])))
	f3 = m.Env.PyDict_SetItem(m, l, f1, f2)
	a = m.M
	if f3 < cY {
		c = cY
		e = ad
		f = l
		d = b
		goto a
	}
	a4 = 0
	ae = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[50])))
	f5 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[31])))
	f6 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[1])))
	f7 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[51])))
	q = Fn4776(m, ae+721968, a4, f4, f5, f6, f7)
	a = m.M
	if q == a4 {
		c = a4
		e = ad
		f = l
		d = b
		goto a
	}
	f8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+76)) = l
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = af + 1
	if af == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ga = m.G9
	gb = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[52])))
	if f9 != ga {
		goto aD
	}
	gc = m.Env.PyDict_SetItem(m, b, c0, q)
	a = m.M
	c1 = gc
aE:
	c2 = 0
	if c2 <= c1 {
		goto aF
	}
	c = q
	e = ad
	f = c2
	d = b
	goto a
aD:
	gd = m.Env.PyObject_SetItem(m, b, c0, q)
	a = m.M
	c1 = gd
	goto aE
aF:
	c3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c3 {
		goto I
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c4
	if c4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
I:
	aC = 42
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		A = aC
		B = b
		goto d
	}
	c5 = 0
	c6 = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[48])))
	gf = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[36])))
	gg = m.Env.PyDict_SetItem(m, r, ge, gf)
	a = m.M
	if gg < c5 {
		c = r
		e = aC
		f = c5
		d = b
		goto a
	}
	a5 = 0
	ag = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[53])))
	gi = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[31])))
	gj = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[1])))
	gk = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[54])))
	s = Fn4776(m, ag+721984, a5, gh, gi, gj, gk)
	a = m.M
	if s == a5 {
		c = r
		e = aC
		f = a5
		d = b
		goto a
	}
	gl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = r
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ah + 1
	if ah == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	gm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gn = m.G9
	gp = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[55])))
	if gm != gn {
		goto aG
	}
	gq = m.Env.PyDict_SetItem(m, b, c7, s)
	a = m.M
	c8 = gq
aH:
	c9 = 0
	if c9 <= c8 {
		goto aI
	}
	c = c9
	e = aC
	f = s
	d = b
	goto a
aG:
	gr = m.Env.PyObject_SetItem(m, b, c7, s)
	a = m.M
	c8 = gr
	goto aH
aI:
	da = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < da {
		goto J
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = db
	if db != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	aD = 45
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		A = aD
		B = b
		goto d
	}
	dc = 0
	dd = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[48])))
	gt = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[56])))
	gu = m.Env.PyDict_SetItem(m, t, gs, gt)
	a = m.M
	if gu < dc {
		c = dc
		e = aD
		f = t
		d = b
		goto a
	}
	a6 = 0
	ai = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[57])))
	gw = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[31])))
	gx = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[1])))
	gy = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[58])))
	u = Fn4776(m, ai+722000, a6, gv, gw, gx, gy)
	a = m.M
	if u == a6 {
		c = a6
		e = aD
		f = t
		d = b
		goto a
	}
	gz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+76)) = t
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aj + 1
	if aj == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if aj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	gA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gB = m.G9
	gC = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[59])))
	if gA != gB {
		goto aJ
	}
	gD = m.Env.PyDict_SetItem(m, b, de, u)
	a = m.M
	df = gD
aK:
	dg = 0
	if dg <= df {
		goto aL
	}
	c = u
	e = aD
	f = dg
	d = b
	goto a
aJ:
	gE = m.Env.PyObject_SetItem(m, b, de, u)
	a = m.M
	df = gE
	goto aK
aL:
	dh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dh {
		goto K
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = di
	if di != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	aE = 48
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		A = aE
		B = b
		goto d
	}
	dj = 0
	dk = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[48])))
	gG = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[49])))
	gH = m.Env.PyDict_SetItem(m, v, gF, gG)
	a = m.M
	if gH < dj {
		c = v
		e = aE
		f = dj
		d = b
		goto a
	}
	a7 = 0
	ak = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[60])))
	gJ = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[31])))
	gK = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[1])))
	gL = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[61])))
	w = Fn4776(m, ak+722016, a7, gI, gJ, gK, gL)
	a = m.M
	if w == a7 {
		c = v
		e = aE
		f = a7
		d = b
		goto a
	}
	gM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+76)) = v
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < al {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = al + 1
	if al == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	if al != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	gN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gO = m.G9
	gP = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[62])))
	if gN != gO {
		goto aM
	}
	gQ = m.Env.PyDict_SetItem(m, b, dl, w)
	a = m.M
	dm = gQ
aN:
	dn = 0
	if dn <= dm {
		goto aO
	}
	c = dn
	e = aE
	f = w
	d = b
	goto a
aM:
	gR = m.Env.PyObject_SetItem(m, b, dl, w)
	a = m.M
	dm = gR
	goto aN
aO:
	do = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < do {
		goto L
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dp
	if dp != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	dq = 9
	dr = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[30])))
	gT = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[4])))
	L = Fn4777(m, gS, gT, b)
	a = m.M
	if L == 0 {
		A = dq
		B = b
		goto d
	}
	gU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	ds = 0
	dt = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[1])))
	gW = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[30])))
	gX = m.Env.PyDict_SetItem(m, gV, gW, L)
	a = m.M
	if gX < ds {
		c = ds
		e = dq
		f = L
		d = b
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < du {
		goto M
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dv
	if dv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
M:
	dw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dw {
		goto N
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dx
	if dx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
N:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		g = 1
		h = 56
		goto b
	}
	dy = 0
	dz = 56
	dA = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[48])))
	gZ = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[30])))
	g0 = m.Env.PyDict_SetItem(m, x, gY, gZ)
	a = m.M
	if g0 < dy {
		V = dz
		W = dy
		X = x
		goto h
	}
	dB = 0
	am = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[63])))
	g2 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[31])))
	g3 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[1])))
	g4 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[64])))
	D = Fn4776(m, am+722032, dB, g1, g2, g3, g4)
	a = m.M
	if D == 0 {
		c = dB
		e = dz
		f = 0
		d = x
		goto a
	}
	g5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+76)) = x
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < an {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = an + 1
	if an == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	dC = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[1])))
	g7 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[63])))
	g8 = m.Env.PyDict_SetItem(m, g6, g7, D)
	a = m.M
	if !(0 <= g8) {
		G = 56
		H = D
		goto g
	}
	dD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dD {
		goto O
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dE
	if dE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		g = 1
		h = 68
		goto b
	}
	dF = 68
	dG = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[48])))
	ha = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[65])))
	hb = m.Env.PyDict_SetItem(m, y, g9, ha)
	a = m.M
	if hb < 0 {
		G = dF
		H = y
		goto g
	}
	ao = m.G1
	dH = 0
	hc = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[66])))
	hd = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[31])))
	he = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[1])))
	hf = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[67])))
	E = Fn4776(m, ao+722048, dH, hc, hd, he, hf)
	a = m.M
	if E == dH {
		G = dF
		H = y
		goto g
	}
	hg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+76)) = y
	ap = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ap {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ap + 1
	if ap == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
q:
	dI = 0
	dJ = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[1])))
	hi = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[66])))
	hj = m.Env.PyDict_SetItem(m, hh, hi, E)
	a = m.M
	if !(dI <= hj) {
		V = 68
		W = dI
		X = E
		goto h
	}
	dK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dK {
		goto P
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dL
	if dL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
P:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		g = 1
		h = 80
		goto b
	}
	a8 = 0
	dM = 80
	dN = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[48])))
	hl = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[68])))
	hm = m.Env.PyDict_SetItem(m, z, hk, hl)
	a = m.M
	if !(a8 <= hm) {
		c = a8
		e = dM
		f = 0
		d = z
		goto a
	}
	aq = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[69])))
	ho = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[31])))
	hp = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[1])))
	hq = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[70])))
	F = Fn4776(m, aq+722064, 8, hn, ho, hp, hq)
	a = m.M
	if F == 0 {
		c = a8
		e = dM
		f = 0
		d = z
		goto a
	}
	hr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+76)) = z
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ar {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ar + 1
	if ar == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
r:
	dO = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[1])))
	ht = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[69])))
	hu = m.Env.PyDict_SetItem(m, hs, ht, F)
	a = m.M
	if !(0 <= hu) {
		G = 80
		H = F
		goto g
	}
	dP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dP {
		goto Q
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dQ
	if dQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Q:
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		goto c
	}
	dR = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[1])))
	hw = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[71])))
	hx = m.Env.PyDict_SetItem(m, hv, hw, U)
	a = m.M
	if !(0 <= hx) {
		G = 1
		H = U
		goto g
	}
	dS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dS {
		goto e
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dT
	if dT != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto e
V:
	hF = m.Env.PyErr_Occurred(m)
	a = m.M
	if hF != 0 {
		goto e
	}
	hG = m.G1
	hH = m.G3
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	m.Env.PyErr_SetString(m, hI, hG+61466)
	a = m.M
	goto e
X:
	eb = 0
	goto Y
}
func Fn5685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bF, fa, b, fb, a9, ba, bG, fc, fd, S, aV, fe, ff, fg, aW, bH int32
	var aq, bI, aX, bJ, fh, bK, bL, ak, fi, aY, fj, fk, fl, bM, bN, fm int32
	var bO, bP, bQ, bR, bS, bT, c, bU, bb, fn, fo, fp, al, bc, fq, fr int32
	var T, bV, bW, bX, bY, bZ, b0, d, b1, fs, bd, ft, ar, b2, b3, fu int32
	var fv, fw, b4, k, fx, b5, fy, b6, fz, fA, H, b7, b8, b9, as, fB int32
	var fC, fD, fE, am, ca, fF, cb, cc, cd, ce, cf, fG, be, fH, at, cg int32
	var ch, fI, fJ, fK, ci, l, fL, cj, fM, ck, fN, fO, I, cl, cm, cn int32
	var bf, au, fP, fQ, fR, fS, an, co, fT, cp, cq, cr, cs, ct, fU, bg int32
	var fV, av, cu, cv, fW, fX, fY, cw, n, fZ, cx, f0, cy, f1, f2, J int32
	var cz, cA, cB, bh, aw, f3, f4, f5, f6, ao, cC, f7, cD, cE, cF, cG int32
	var U, f8, bi, V, f9, cH, bj, cI, bk, cJ, ga, W, i, o, bl, cK int32
	var gb, f, gc, cL, bm, gd, cM, ge, gf, g, cN, cO, gg, gh, ax, cP int32
	var bn, cQ, cR, cS, gi, gj, bo, bp, cT, cU, cV, cW, ap, ay, cX, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, az int32
	var gk, X, K, gl, de, gm, gn, gp, gq, gr, bq, df, br, dg, gs, dh int32
	var bs, di, gt, gu, bt, gv, aZ, dj, a0, dk, dl, gw, dm, gx, a1, gy int32
	var dn, do, dp, a2, dq, dr, ds, dt, du, dv, gz, gA, aA, gB, gC, gD int32
	var gE, L, dw, gF, bu, gG, aB, dx, dy, gH, gI, gJ, dz, p, gK, dA int32
	var gL, dB, gM, gN, Y, dC, dD, dE, dF, dG, gO, dH, dI, dJ, dK, gP int32
	var dL, bv, gQ, dM, gR, gS, q, gT, dN, gU, dO, gV, gW, e, dP, dQ int32
	var dR, dS, dT, dU, gX, bw, gY, aC, dV, dW, gZ, g0, g1, dX, r, g2 int32
	var dY, g3, dZ, g4, g5, Z, d0, d1, d2, d3, d4, g6, g7, N, g8, d5 int32
	var g9, d6, ha, hb, aa, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, aD int32
	var hc, hd, he, hf, s, eh, hg, bx, hh, aE, ei, ej, hi, hj, hk, ek int32
	var t, hl, el, hm, em, hn, ho, ab, en, eo, hp, ep, eq, er, es, et int32
	var hq, eu, aF, hr, hs, ht, hu, O, hv, hw, P, hx, ev, hy, ew, hz int32
	var hA, ac, ex, ey, ez, hB, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ int32
	var eK, eL, eM, eN, eO, eP, eQ, by, bz, bA, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, u, h, j, v, w, x, eR, eS, eT, eU, ad, ae, af, ag int32
	var ah, ai, eV, eW, aO, aP, aQ, aR, aS, y, z, A, B, C, eX, eY int32
	var D, E, F, Q, eZ, e0, e1, bB, hC, bC, a3, a4, a5, bD, e2, a6 int32
	var a7, e3, e4, e5, aj, R, G, e6, e7, a8, e8, e9, aT, aU int32
	var hD, bE int64
	_, _, _ = fg, fi, fl
	bF = 0
	fa = m.G0
	b = fa - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bF
	fb = m.G1
	hD = *(*int64)(unsafe.Add(a, uint32(fb)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hD
	if l3 == bF {
		goto E
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a9 < 0 {
		goto c
	}
	if a9 == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto aF
	default:
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aY + 27237
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY + 122975
	fj = m.G10
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_Format(m, fk, aY+122397, b)
	a = m.M
c:
	bT = m.G1
	Fn5495(m, bT+26912, 143, bT+1007)
	a = m.M
	aT = 0
	aU = b
j:
	m.G0 = aU + 64
	return aT
f:
	e6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e6 {
		goto G
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = e7
	if e7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
G:
	a8 = *(*int32)(unsafe.Add(a, uint32(G)+52))
	if a8 == 0 {
		aT = R
		aU = G
		goto j
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < e8 {
		aT = R
		aU = G
		goto j
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = e9
	if e9 != 0 {
		aT = R
		aU = G
		goto j
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	aT = R
	aU = G
	goto j
H:
	aj = e4
	R = 0
	G = e5
	goto f
k:
	e3 = m.G1
	Fn5495(m, e3+26912, a7, e3+1007)
	a = m.M
	e4 = a6
	e5 = b
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aq
	bU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bU {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bU + 1
aH:
	bb = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[74])))
	fp = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[75])))
	al = Fn5482(m, fo, b+56, 1, fp, 2)
	a = m.M
	if al != 0 {
		goto aI
	}
	a6 = c
	a7 = 145
	goto k
J:
	fm = *(*int32)(unsafe.Add(a, uint32(aX)+152))
	bO = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, aX, 0)
	a = m.M
	if bO != 0 {
		c = bO
		goto I
	}
	bP = 143
	bQ = m.G5
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < bR {
		a6 = bQ
		a7 = bP
		goto k
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = bR + 1
	a6 = bS
	a7 = bP
	goto k
aJ:
	if S == 0 {
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bM {
		goto c
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bN
	if bN != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto c
r:
	bI = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[76])))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[77])))
	if bJ < 1 {
		goto J
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	if fh != 24 {
		goto J
	}
	bK = m.G1
	bL = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[77]))) = bL
	ak = *(*int32)(unsafe.Add(a, uint32(bK+928276+bL<<2)+1220))
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = bE
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = bE
	*(*int64)(unsafe.Add(a, uint32(ak))) = bE
	fi = m.Env.PyObject_Init(m, ak, aX)
	a = m.M
	m.Env.PyObject_GC_Track(m, ak)
	a = m.M
	c = ak
	goto I
E:
	if l2 != 1 {
		goto aG
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bH {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bH + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW
	aq = aW
	goto r
F:
	fc = m.G1
	fd = Fn5665(m, l3, l1+l2<<2, b+56, b+52, l2, a9, fc+27237)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if fd < 0 {
		goto aJ
	}
	if l2 != 0 {
		aq = S
		goto r
	}
	if S != 0 {
		aq = S
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aV + 27237
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aV + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aV + 122975
	fe = m.G10
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_Format(m, ff, aV+122397, b+32)
	a = m.M
	goto c
aF:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bG {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bG + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ba
	goto F
aI:
	bc = 0
	fq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[73])))
	T = Fn5483(m, al, fr)
	a = m.M
	if T != 0 {
		goto aM
	}
	bV = 0
	aJ = bV
	aK = bV
	aL = al
	aM = bc
	aN = 145
l:
	u = aJ
	h = aK
	j = aL
	v = aM
	w = 0
	x = aN
a:
	eR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eR {
		goto K
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eS
	if eS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	if h == 0 {
		goto s
	}
	eT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eT {
		goto s
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eU
	if eU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	if u == 0 {
		aO = c
		aP = b
		aQ = v
		aR = w
		aS = x
		goto t
	}
	ad = u
	ae = c
	af = b
	ag = v
	ah = w
	ai = x
m:
	eV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eV {
		aO = ae
		aP = af
		aQ = ag
		aR = ah
		aS = ai
		goto t
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eW
	if eW != 0 {
		aO = ae
		aP = af
		aQ = ag
		aR = ah
		aS = ai
		goto t
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	aO = ae
	aP = af
	aQ = ag
	aR = ah
	aS = ai
t:
	if aQ == 0 {
		D = aO
		E = aP
		F = aR
		Q = aS
		goto b
	}
	y = aO
	z = aP
	A = aQ
	B = aR
	C = aS
d:
	eX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eX {
		D = y
		E = z
		F = B
		Q = C
		goto b
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eY
	if eY != 0 {
		D = y
		E = z
		F = B
		Q = C
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	D = y
	E = z
	F = B
	Q = C
b:
	eZ = m.G1
	Fn5495(m, eZ+26912, Q, eZ+1007)
	a = m.M
	if F == 0 {
		e4 = D
		e5 = E
		goto H
	}
	e0 = D
	e1 = E
	bB = F
aN:
	hC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = hC
	a3 = e0
	a4 = 0
	a5 = e1
	bD = bB
aO:
	if 1073741823 < bC {
		aj = a3
		R = a4
		G = a5
		goto f
	}
	e2 = bC + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = e2
	if e2 != 0 {
		aj = a3
		R = a4
		G = a5
		goto f
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	aj = a3
	R = a4
	G = a5
	goto f
aM:
	bW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bW {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bW + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	bX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bX {
		goto L
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bY
	if bY != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
L:
	bZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bZ {
		goto M
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = b0
	if b0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
M:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		a6 = c
		a7 = 148
		goto k
	}
	b1 = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[78])))
	bd = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[79])))
	ft = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, fs, bd, ft)
	a = m.M
	if ar == 0 {
		goto aQ
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b2 {
		k = ar
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = b2 + 1
	k = ar
N:
	fx = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[80])))
	fy = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(fy)+72))
	if b6 == 0 {
		goto aR
	}
	fz = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, k, b5)
	a = m.M
	H = fz
aS:
	if H != 0 {
		goto aT
	}
	aJ = 0
	aK = k
	aL = d
	aM = bc
	aN = 148
	goto l
g:
	aJ = aG
	aK = 0
	aL = d
	aM = aH
	aN = aI
	goto l
O:
	aG = 0
	aH = bc
	aI = 148
	goto g
aQ:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto aU
	}
	fu = m.G11
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_GivenExceptionMatches(m, b3, fv)
	a = m.M
	if fw == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	b4 = Fn5498(m, bd)
	a = m.M
	if b4 == 0 {
		goto O
	}
	k = b4
	goto N
aR:
	fA = m.Env.PyObject_GetAttr(m, k, b5)
	a = m.M
	H = fA
	goto aS
aT:
	b7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b7 {
		goto P
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b8
	if b8 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	b9 = 0
	as = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[81])))
	fC = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[82])))
	fD = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[78])))
	fE = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[83])))
	am = Fn5488(m, as+739672, b9, fB, c, fC, fD, fE)
	a = m.M
	if am == 0 {
		aG = H
		aH = b9
		aI = 148
		goto g
	}
	ca = 0
	fF = m.Env.PyDict_SetItem(m, d, H, am)
	a = m.M
	if fF < ca {
		by = H
		bz = am
		bA = ca
		goto u
	}
	cb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cb {
		goto Q
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cc
	if cc != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Q:
	cd = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cd {
		goto R
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ce
	if ce != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
R:
	cf = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[78])))
	be = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[79])))
	fH = *(*int32)(unsafe.Add(a, uint32(be)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, fG, be, fH)
	a = m.M
	if at == 0 {
		goto aV
	}
	cg = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cg {
		l = at
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cg + 1
	l = at
S:
	fL = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[84])))
	fM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(fM)+72))
	if ck == 0 {
		goto aW
	}
	fN = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, l, cj)
	a = m.M
	I = fN
aX:
	cl = 149
	if I == 0 {
		eM = l
		eN = cl
		goto T
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cm {
		goto U
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cn
	if cn != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	bf = 0
	au = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[81])))
	fQ = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[82])))
	fR = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[78])))
	fS = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[85])))
	an = Fn5488(m, au+739688, bf, fP, c, fQ, fR, fS)
	a = m.M
	if an == bf {
		aG = I
		aH = bf
		aI = cl
		goto g
	}
	co = 0
	fT = m.Env.PyDict_SetItem(m, d, I, an)
	a = m.M
	if fT < co {
		by = I
		bz = an
		bA = co
		goto u
	}
	cp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cp {
		goto V
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cq
	if cq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
V:
	cr = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cr {
		goto W
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cs
	if cs != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
W:
	ct = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[78])))
	bg = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[79])))
	fV = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, fU, bg, fV)
	a = m.M
	if av == 0 {
		goto aY
	}
	cu = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cu {
		n = av
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cu + 1
	n = av
X:
	fZ = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[86])))
	f0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(f0)+72))
	if cy == 0 {
		goto aZ
	}
	f1 = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, n, cx)
	a = m.M
	J = f1
a0:
	cz = 152
	if J == 0 {
		eM = n
		eN = cz
		goto T
	}
	cA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cA {
		goto Y
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cB
	if cB != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	bh = 0
	aw = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[81])))
	f4 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[82])))
	f5 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[78])))
	f6 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[87])))
	ao = Fn5488(m, aw+739704, bh, f3, c, f4, f5, f6)
	a = m.M
	if ao == bh {
		aG = J
		aH = bh
		aI = cz
		goto g
	}
	cC = 0
	f7 = m.Env.PyDict_SetItem(m, d, J, ao)
	a = m.M
	if f7 < cC {
		by = J
		bz = ao
		bA = cC
		goto u
	}
	cD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cD {
		goto Z
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cE
	if cE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Z:
	cF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cF {
		goto aa
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cG
	if cG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aa:
	U = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	f8 = *(*int32)(unsafe.Add(a, uint32(U)+92))
	bi = f8
a1:
	V = *(*int32)(unsafe.Add(a, uint32(bi)))
	if V == 0 {
		goto a2
	}
	f9 = m.G5
	if V != f9 {
		goto a3
	}
a2:
	cH = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if cH != 0 {
		bi = cH
		goto a1
	}
	bj = 0
	W = bj
	i = bj
	o = bj
a4:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cK {
		f = bl
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cK + 1
	gb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = gb
a5:
	gc = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[88])))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gd = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(gd)+72))
	if cM == 0 {
		goto a6
	}
	ge = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, bm, cL)
	a = m.M
	g = ge
a7:
	if g == 0 {
		goto ab
	}
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cN {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cN + 1
a8:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cO
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	ax = m.Env.PyObject_VectorcallMethod(m, gh, b+56, int32(-2147483647), cO)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cP {
		goto v
	}
	bn = cP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bn
	if bn != 0 {
		cR = bn
		goto a9
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cQ {
		goto v
	}
	cR = cQ
a9:
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cS
	if cS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	if ax == 0 {
		goto ab
	}
	gi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gj = m.G43
	if gi == gj {
		goto ba
	}
	ap = 0
	ay = f
	cX = b + 60
	cY = -2147483647
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	cZ = Fn5487(m, ay, cX, cY)
	a = m.M
	if ap == 0 {
		goto w
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c0 {
		goto w
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c1
	if c1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
w:
	c2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < c2 {
		goto ac
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = c3
	if c3 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ac:
	c4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c4 {
		goto ad
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c5
	if c5 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ad:
	if cZ == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cZ
	if i == 0 {
		goto x
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c6 {
		goto x
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c7
	if c7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if W == 0 {
		goto y
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c8 {
		goto y
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c9
	if c9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
y:
	if o == 0 {
		goto e
	}
	da = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < da {
		goto e
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = db
	if db == 0 {
		goto ae
	}
e:
	gz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gA = m.G5
	if gz == gA {
		goto n
	}
	aA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[81])))
	gC = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[82])))
	gD = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[78])))
	gE = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[90])))
	L = Fn5488(m, aA+739720, 0, gB, c, gC, gD, gE)
	a = m.M
	if L != 0 {
		goto bc
	}
	D = c
	E = b
	F = d
	Q = 161
	goto b
u:
	aJ = by
	aK = bz
	aL = d
	aM = bA
	aN = 148
	goto l
af:
	eQ = 0
	aG = eQ
	aH = eQ
	aI = eP
	goto g
ag:
	eP = 149
	goto af
aV:
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto bd
	}
	fI = m.G11
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = m.Env.PyErr_GivenExceptionMatches(m, ch, fJ)
	a = m.M
	if fK == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bd:
	ci = Fn5498(m, be)
	a = m.M
	if ci == 0 {
		goto ag
	}
	l = ci
	goto S
aW:
	fO = m.Env.PyObject_GetAttr(m, l, cj)
	a = m.M
	I = fO
	goto aX
T:
	eO = 0
	aJ = eO
	aK = eM
	aL = d
	aM = eO
	aN = eN
	goto l
ah:
	eP = 152
	goto af
aY:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto be
	}
	fW = m.G11
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_GivenExceptionMatches(m, cv, fX)
	a = m.M
	if fY == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	cw = Fn5498(m, bg)
	a = m.M
	if cw == 0 {
		goto ah
	}
	n = cw
	goto X
aZ:
	f2 = m.Env.PyObject_GetAttr(m, n, cx)
	a = m.M
	J = f2
	goto a0
a3:
	cI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cI {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cI + 1
bf:
	bk = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cJ {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cJ + 1
bg:
	ga = m.Env.PyException_GetTraceback(m, V)
	a = m.M
	W = V
	i = bk
	o = ga
	goto a4
a6:
	gf = m.Env.PyObject_GetAttr(m, bm, cL)
	a = m.M
	g = gf
	goto a7
ai:
	eL = 0
	u = eL
	h = eL
	j = eI
	v = eJ
	w = d
	x = eK
	goto a
aj:
	eI = L
	eJ = 0
	eK = 161
	goto ai
z:
	g2 = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[91])))
	g3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(g3)+72))
	if dZ == 0 {
		goto bh
	}
	g4 = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, r, dY)
	a = m.M
	Z = g4
bi:
	if Z != 0 {
		goto bj
	}
	u = 0
	h = dQ
	j = r
	v = e
	w = d
	x = dP
	goto a
o:
	Fn5680(m, U, i, W, o)
	a = m.M
	D = c
	E = b
	F = d
	Q = 155
	goto b
ae:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto e
h:
	az = *(*int32)(unsafe.Add(a, uint32(U)+88))
	gk = m.G67
	if az == 0 {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(az)+4))
	K = *(*int32)(unsafe.Add(a, uint32(gk)))
	if X != K {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(U)+88)) = 0
	a0 = az
bl:
	dk = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dk {
		goto A
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dl
	if dl != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
A:
	gw = m.G5
	dm = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < dm {
		goto bm
	}
	gx = m.G5
	*(*int32)(unsafe.Add(a, uint32(gx))) = dm + 1
bm:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gy = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = gy
	if a1 == 0 {
		goto B
	}
	dn = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dn {
		goto B
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = do
	if do != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
B:
	dp = *(*int32)(unsafe.Add(a, uint32(U)+92))
	a2 = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = W
	if a2 == 0 {
		goto C
	}
	dq = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dq {
		goto C
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = dr
	if dr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
C:
	if i == 0 {
		goto D
	}
	ds = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ds {
		goto D
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dt
	if dt != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	if o == 0 {
		goto e
	}
	du = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < du {
		goto e
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dv
	if dv != 0 {
		goto e
	}
	goto ae
ab:
	if f == 0 {
		goto h
	}
	dc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dc {
		goto h
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dd
	if dd != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto h
ba:
	bo = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cT {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cT + 1
bn:
	cU = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cU {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cU + 1
bo:
	cV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cV {
		goto ak
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cW
	if cW != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ak:
	ap = bp
	ay = bo
	cX = b + 56
	cY = 2
	goto bb
bk:
	gl = *(*int32)(unsafe.Add(a, uint32(K)+4))
	de = *(*int32)(unsafe.Add(a, uint32(gl)+84))
	if de&67108864 == 0 {
		goto bp
	}
	gm = Fn5670(m, X, K)
	a = m.M
	bt = gm
al:
	if bt == 0 {
		goto o
	}
	gv = *(*int32)(unsafe.Add(a, uint32(U)+88))
	aZ = gv
am:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(U)+88)) = dj
	if aZ == dj {
		goto A
	}
	a0 = aZ
	goto bl
bp:
	gn = *(*int32)(unsafe.Add(a, uint32(X)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+84))
	if -1 < gp {
		goto p
	}
	if -1 < de {
		goto p
	}
	gq = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if gq&1073741824 == 0 {
		goto p
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(K)+87)))
	if gr&64 == 0 {
		goto p
	}
	bq = *(*int32)(unsafe.Add(a, uint32(X)+172))
	if bq == 0 {
		goto bq
	}
	df = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if df < 1 {
		goto o
	}
	br = bq + 16
	dg = df
br:
	gs = *(*int32)(unsafe.Add(a, uint32(br)))
	if gs == K {
		aZ = az
		goto am
	}
	dh = dg + -1
	if dh == 0 {
		goto o
	}
	br = br + 4
	dg = dh
	goto br
p:
	gu = m.Env.PyErr_GivenExceptionMatches(m, X, K)
	a = m.M
	bt = gu
	goto al
bq:
	bs = X
bs:
	if bs == 0 {
		goto bt
	}
	di = *(*int32)(unsafe.Add(a, uint32(bs)+128))
	if di != K {
		bs = di
		goto bs
	}
	aZ = az
	goto am
bt:
	gt = m.G14
	bt = base.B2i32(K == gt)
	goto al
n:
	gP = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[88])))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gQ = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(gQ)+72))
	if dM == 0 {
		goto bu
	}
	gR = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, bv, dL)
	a = m.M
	q = gR
bv:
	if q != 0 {
		goto bw
	}
	D = c
	E = b
	F = d
	Q = 164
	goto b
bc:
	dw = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[78])))
	bu = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[79])))
	gG = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, gF, bu, gG)
	a = m.M
	if aB == 0 {
		goto bx
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dx {
		p = aB
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dx + 1
	p = aB
an:
	gK = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[92])))
	gL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(gL)+72))
	if dB == 0 {
		goto by
	}
	gM = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, p, dA)
	a = m.M
	Y = gM
bz:
	dC = 161
	if Y != 0 {
		goto bA
	}
	dD = 0
	u = p
	h = dD
	j = L
	v = dD
	w = d
	x = dC
	goto a
bx:
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		goto bB
	}
	gH = m.G11
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = m.Env.PyErr_GivenExceptionMatches(m, dy, gI)
	a = m.M
	if gJ == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bB:
	dz = Fn5498(m, bu)
	a = m.M
	if dz == 0 {
		goto aj
	}
	p = dz
	goto an
by:
	gN = m.Env.PyObject_GetAttr(m, p, dA)
	a = m.M
	Y = gN
	goto bz
bA:
	dE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dE {
		goto ao
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dF
	if dF != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ao:
	dG = 0
	gO = m.Env.PyDict_SetItem(m, d, Y, L)
	a = m.M
	if !(dG <= gO) {
		u = dG
		h = 0
		j = L
		v = Y
		w = d
		x = dC
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dH {
		goto ap
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dI
	if dI != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ap:
	dJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dJ {
		goto n
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dK
	if dK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto n
bu:
	gS = m.Env.PyObject_GetAttr(m, bv, dL)
	a = m.M
	q = gS
	goto bv
bw:
	gT = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[80])))
	gU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(gU)+72))
	if dO == 0 {
		goto bC
	}
	gV = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, q, dN)
	a = m.M
	e = gV
bD:
	dP = 164
	dQ = 0
	if e != 0 {
		goto bE
	}
	dR = 0
	u = dR
	h = dQ
	j = q
	v = dR
	w = d
	x = dP
	goto a
bC:
	gW = m.Env.PyObject_GetAttr(m, q, dN)
	a = m.M
	e = gW
	goto bD
bE:
	dS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dS {
		goto aq
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dT
	if dT != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aq:
	dU = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[78])))
	bw = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[93])))
	gY = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, gX, bw, gY)
	a = m.M
	if aC == 0 {
		goto bF
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dV {
		r = aC
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dV + 1
	r = aC
	goto z
bF:
	dW = m.Env.PyErr_Occurred(m)
	a = m.M
	if dW == 0 {
		goto ar
	}
	gZ = m.G11
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_GivenExceptionMatches(m, dW, g0)
	a = m.M
	if g1 != 0 {
		goto bG
	}
	y = c
	z = b
	A = e
	B = d
	C = 164
	goto d
ar:
	dX = Fn5498(m, bw)
	a = m.M
	if dX != 0 {
		r = dX
		goto z
	}
	y = c
	z = b
	A = e
	B = d
	C = 164
	goto d
bG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
bh:
	g5 = m.Env.PyObject_GetAttr(m, r, dY)
	a = m.M
	Z = g5
	goto bi
bj:
	d0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d0 {
		goto as
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d1
	if d1 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
as:
	d2 = Fn5672(m, e, Z)
	a = m.M
	if !(0 <= d2) {
		ad = Z
		ae = c
		af = b
		ag = e
		ah = d
		ai = 164
		goto m
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d3 {
		goto at
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d4
	if d4 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
at:
	if d2 != 0 {
		goto bH
	}
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[93])))
	N = Fn5484(m, g7)
	a = m.M
	if N != 0 {
		goto bI
	}
	y = c
	z = b
	A = e
	B = d
	C = 164
	goto d
au:
	eH = m.G1
	Fn5495(m, eH+26912, eG, eH+1007)
	a = m.M
	e0 = c
	e1 = b
	bB = d
	goto aN
i:
	eE = *(*int32)(unsafe.Add(a, uint32(d)))
	if eE <= 1073741823 {
		goto bJ
	}
	aj = c
	R = d
	G = b
	goto f
q:
	aD = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[81])))
	hd = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[82])))
	he = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[78])))
	hf = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[94])))
	s = Fn5488(m, aD+739736, 0, hc, c, hd, he, hf)
	a = m.M
	if s != 0 {
		goto bK
	}
	D = c
	E = b
	F = d
	Q = 165
	goto b
bH:
	ef = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ef {
		goto q
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eg
	if eg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto q
bI:
	g8 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[95])))
	g9 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(g9)+72))
	if d6 == 0 {
		goto bL
	}
	ha = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, N, d5)
	a = m.M
	aa = ha
bM:
	if aa != 0 {
		goto bN
	}
	ad = N
	ae = c
	af = b
	ag = e
	ah = d
	ai = 164
	goto m
bL:
	hb = m.Env.PyObject_GetAttr(m, N, d5)
	a = m.M
	aa = hb
	goto bM
bN:
	d7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d7 {
		goto av
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d8
	if d8 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
av:
	d9 = 0
	ea = Fn5672(m, e, aa)
	a = m.M
	if !(d9 <= ea) {
		u = d9
		h = 0
		j = aa
		v = e
		w = d
		x = 164
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eb {
		goto aw
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ec
	if ec != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aw:
	ed = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ed {
		goto ax
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ee
	if ee != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ax:
	if ea != 0 {
		goto q
	}
	goto i
bK:
	eh = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[78])))
	bx = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[79])))
	hh = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, hg, bx, hh)
	a = m.M
	if aE == 0 {
		goto bO
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ei {
		t = aE
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = ei + 1
	t = aE
ay:
	hl = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[96])))
	hm = *(*int32)(unsafe.Add(a, uint32(t)+4))
	em = *(*int32)(unsafe.Add(a, uint32(hm)+72))
	if em == 0 {
		goto bP
	}
	hn = m.T0[em].(func(*base.Module, int32, int32) int32)(m, t, el)
	a = m.M
	ab = hn
bQ:
	if ab != 0 {
		goto bR
	}
	eI = t
	eJ = s
	eK = 165
	goto ai
bO:
	ej = m.Env.PyErr_Occurred(m)
	a = m.M
	if ej == 0 {
		goto az
	}
	hi = m.G11
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = m.Env.PyErr_GivenExceptionMatches(m, ej, hj)
	a = m.M
	if hk != 0 {
		goto bS
	}
	y = c
	z = b
	A = s
	B = d
	C = 165
	goto d
az:
	ek = Fn5498(m, bx)
	a = m.M
	if ek != 0 {
		t = ek
		goto ay
	}
	y = c
	z = b
	A = s
	B = d
	C = 165
	goto d
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
bP:
	ho = m.Env.PyObject_GetAttr(m, t, el)
	a = m.M
	ab = ho
	goto bQ
bR:
	en = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < en {
		goto aA
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eo
	if eo != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aA:
	hp = m.Env.PyDict_SetItem(m, d, ab, s)
	a = m.M
	if !(0 <= hp) {
		ad = ab
		ae = c
		af = b
		ag = s
		ah = d
		ai = 165
		goto m
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ep {
		goto aB
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eq
	if eq != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aB:
	er = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < er {
		goto aC
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = es
	if es != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aC:
	et = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hq = m.G5
	if et == hq {
		goto i
	}
	eu = Fn5660(m, et, 1, 0)
	a = m.M
	if eu == 0 {
		eG = 169
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eu
	aF = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[81])))
	hs = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[82])))
	ht = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[78])))
	hu = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[97])))
	O = Fn5488(m, aF+739752, 0, hr, c, hs, ht, hu)
	a = m.M
	if O == 0 {
		eG = 170
		goto au
	}
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[79])))
	P = Fn5484(m, hw)
	a = m.M
	if P == 0 {
		y = c
		z = b
		A = O
		B = d
		C = 170
		goto d
	}
	hx = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[98])))
	hy = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(hy)+72))
	if ew == 0 {
		goto bT
	}
	hz = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, P, ev)
	a = m.M
	ac = hz
bU:
	if ac != 0 {
		goto bV
	}
	ad = P
	ae = c
	af = b
	ag = O
	ah = d
	ai = 170
	goto m
bT:
	hA = m.Env.PyObject_GetAttr(m, P, ev)
	a = m.M
	ac = hA
	goto bU
bV:
	ex = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ex {
		goto aD
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ey
	if ey != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aD:
	ez = 0
	hB = m.Env.PyDict_SetItem(m, d, ac, O)
	a = m.M
	if !(ez <= hB) {
		u = ez
		h = 0
		j = ac
		v = O
		w = d
		x = 170
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eA {
		goto aE
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eB
	if eB != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aE:
	eC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eC {
		goto i
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eD
	if eD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto i
bJ:
	eF = eE + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = eF
	bC = eF
	a3 = c
	a4 = d
	a5 = b
	bD = d
	goto aO
}
func Fn9430(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, dO, b, c, dP, dQ, aC, a4, dR, dS, dT, a5, dU, aD, dV, K int32
	var aE, a6, a7, dW, dX, dY, a8, af, dZ, ag, L, a9, d0, ah, d1, d2 int32
	var d3, d4, N, aF, ba, bb, bc, bd, d5, aG, d6, O, be, bf, d7, d8 int32
	var d9, bg, aH, bh, ea, eb, r, ec, bi, ed, bj, ee, ef, s, bk, bl int32
	var bm, eg, bn, bo, bp, bq, eh, ei, ai, ej, ek, el, br, em, en, eo int32
	var ep, eq, bs, er, bt, h, bu, bv, aI, es, et, bw, bx, t, P, by int32
	var bz, eu, ev, Q, bA, ew, ex, ey, aJ, E, bB, aK, ez, eA, aL, bC int32
	var bD, bE, bF, eB, aM, eC, R, bG, bH, eD, eE, eF, bI, aN, u, eG int32
	var bJ, eH, bK, eI, eJ, i, bL, bM, eK, eL, aj, aO, bN, bO, bP, bQ int32
	var S, v, bR, bS, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, n, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, eW, w, b3, aP, eX, eY, T int32
	var b4, b5, b6, b7, U, eZ, e0, e1, e2, b8, b9, ca, aQ, e3, e4, cb int32
	var e5, o, e6, e7, p, cc, cd, ce, aR, cf, cg, e8, e9, fa, fb, fc int32
	var fd, fe, x, ff, fg, ch, fh, ci, fi, fj, k, fk, fl, fm, fn, cj int32
	var ck, cl, fo, cm, aS, fp, cn, fq, fr, j, co, cp, fs, aT, ft, fu int32
	var V, cq, cr, cs, ct, cu, ak, cv, al, fv, fw, W, cw, cx, y, cy int32
	var fx, fy, fz, cz, X, cA, cB, cC, cD, Y, cE, fA, cF, aU, fB, cG int32
	var fC, fD, z, cH, fE, fF, fG, aV, aW, cI, cJ, cK, Z, cL, fH, cM int32
	var aX, fI, cN, fJ, fK, A, cO, fL, fM, aY, aZ, cP, cQ, cR, fN, cS int32
	var a0, cT, cU, fO, aa, cV, cW, cX, am, cY, cZ, c0, an, c1, c2, c3 int32
	var fP, c4, a1, fQ, c5, fR, fS, ao, q, fT, fU, fV, c6, ap, c7, c8 int32
	var fW, fX, aq, c9, da, ar, db, dc, fY, fZ, as, dd, de, at, df, dg int32
	var f0, f1, au, dh, di, f2, dj, f3, a2, f4, dk, dl, f5, f6, f7, f8 int32
	var a3, ab, f9, ga, gb, gc, gd, ge, B, dm, gf, gg, gh, dn, ac, do int32
	var dp, F, gi, gj, G, dq, dr, ds, av, dt, du, H, gk, gl, I, dv int32
	var dw, ad, gm, gn, J, dx, dy, dz, dA, aw, dB, dC, d, e, ax, dD int32
	var dE, f, g, dF, ay, az, aA, dG, dH, C, D, dI, dJ, ae, aB, dK int32
	var dL, gp, dM, gq, dN int32
	l = 0
	dO = m.G0
	b = dO - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dP {
	case 0:
		goto af
	case 1:
		goto ag
	default:
		dN = l
	}
ah:
	m.G0 = b + 80
	return dN
n:
	gq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dN = gq
	goto ah
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8975(m, l0)
	a = m.M
	goto n
d:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aB == 0 {
		goto i
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dK {
		goto i
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dL
	if dL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
i:
	gp = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if gp == 0 {
		goto h
	}
	dM = m.G1
	Fn9279(m)
	a = m.M
	Fn8947(m, dM+25297, ae, dM+918)
	a = m.M
	goto h
e:
	if C == 0 {
		ae = D
		goto d
	}
	dI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dI {
		ae = D
		goto d
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dJ
	if dJ != 0 {
		ae = D
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	ae = D
	goto d
o:
	dG = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dG {
		C = az
		D = aA
		goto e
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dH
	if dH != 0 {
		C = az
		D = aA
		goto e
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	C = az
	D = aA
	goto e
b:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dF == 0 {
		C = f
		D = g
		goto e
	}
	ay = dF
	az = f
	aA = g
	goto o
a:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ax == 0 {
		f = d
		g = e
		goto b
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dD {
		f = d
		g = e
		goto b
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dE
	if dE != 0 {
		f = d
		g = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	f = d
	g = e
	goto b
p:
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[111])))
	I = m.Env.PyUnicode_Concat(m, gl, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	if I != 0 {
		goto ai
	}
	d = H
	e = 1341
	goto a
q:
	dm = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	gh = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(B)+16))
	ac = Fn9300(m, b, 3, gh+42, dn<<25>>31+int32(uint32(dn)>>2)&7)
	a = m.M
	if ac != 0 {
		goto aj
	}
	d = 0
	e = 1346
	goto a
ak:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ge
	Fn8985(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto n
al:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	goto h
r:
	q = 0
	Fn8899(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	Fn8899(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	Fn8899(m, q)
	a = m.M
	Fn8899(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	fT = m.G70
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = Fn8946(m, l1, fU)
	a = m.M
	if fV != 0 {
		goto am
	}
	ab = 1376
f:
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ga = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn8949(m, l1, f9, ga, gb)
	a = m.M
	d = q
	e = ab
	goto a
s:
	if aa == 0 {
		goto j
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cV {
		goto j
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cW
	if cW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
j:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cX
	am = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if am == cX {
		goto k
	}
	cY = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cY {
		goto k
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cZ
	if cZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
k:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c0
	an = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if an == c0 {
		goto l
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c1 {
		goto l
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c2
	if c2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
l:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c3
	fP = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[114])))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fQ = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(fQ)+72))
	if c5 == c3 {
		goto an
	}
	fR = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, a1, c4)
	a = m.M
	ao = fR
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	if ao != 0 {
		goto al
	}
	f = 0
	g = 1384
	goto b
t:
	ec = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[101])))
	ed = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if bj == 0 {
		goto ap
	}
	ee = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, r, bi)
	a = m.M
	s = ee
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	if s != 0 {
		goto ar
	}
	d = 0
	e = 1339
	goto a
ag:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
	ea = *(*int32)(unsafe.Add(a, uint32(c)+76))
	eb = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ea
	if l2 != 0 {
		aa = bh
		goto s
	}
	goto r
af:
	dQ = m.G5
	if l2 == dQ {
		goto as
	}
	aC = 0
	a4 = 1326
	if l2 == aC {
		d = aC
		e = a4
		goto a
	}
	dR = m.G1
	dS = m.G10
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	m.Env.PyErr_SetString(m, dT, dR+77816)
	a = m.M
	d = aC
	e = a4
	goto a
as:
	a5 = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[99])))
	aD = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[100])))
	dV = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dU, aD, dV)
	a = m.M
	if K == 0 {
		goto at
	}
	aE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aE {
		ag = aE
		L = K
		goto u
	}
	a6 = aE + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = a6
	ag = a6
	L = K
u:
	if 1073741823 < ag {
		goto v
	}
	a9 = ag + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a9
	if a9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
v:
	d0 = m.G5
	if L != d0 {
		goto au
	}
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d2
	d3 = m.G6
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	N = Fn8957(m, d4, b+4, -2147483647, ah)
	a = m.M
	Fn8899(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	if N != 0 {
		goto av
	}
	ae = 1337
	goto d
at:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto w
	}
	dW = m.G11
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_GivenExceptionMatches(m, a7, dX)
	a = m.M
	if dY != 0 {
		goto aw
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a8
	f = a8
	g = 1336
	goto b
w:
	af = Fn8967(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	if af != 0 {
		goto ax
	}
	f = 0
	g = 1336
	goto b
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
ax:
	dZ = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = dZ
	L = af
	goto u
au:
	bd = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[99])))
	aG = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[100])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aG, d6)
	a = m.M
	if O == 0 {
		goto ay
	}
	be = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < be {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = be + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	r = O
	goto t
av:
	aF = 0
	Fn8996(m, N, aF, aF, aF)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ba {
		goto x
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bb
	if bb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	f = bc
	g = 1337
	goto b
ay:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto y
	}
	d7 = m.G11
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, bf, d8)
	a = m.M
	if d9 != 0 {
		goto aA
	}
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bg
	f = bg
	g = 1339
	goto b
y:
	aH = Fn8967(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	if aH != 0 {
		r = aH
		goto t
	}
	f = 0
	g = 1339
	goto b
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
ap:
	ef = m.Env.PyObject_GetAttr(m, r, bi)
	a = m.M
	s = ef
	goto aq
ar:
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bk {
		goto z
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bl
	if bl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bm
	eg = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bn = m.Env.PyObject_IsInstance(m, eg, s)
	a = m.M
	if bn == -1 {
		f = bm
		g = 1339
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bo {
		goto A
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bp
	if bp != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	if bn != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ai = m.Env.PyObject_Repr(m, ei)
	a = m.M
	if ai != 0 {
		goto aC
	}
	f = bq
	g = 1342
	goto b
aB:
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(c)+60))
	eo = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[102])))
	ep = m.Env.PyObject_GetOptionalAttr(m, en, eo, b)
	a = m.M
	if ep != 0 {
		goto aD
	}
	eq = m.G30
	bs = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < bs {
		goto aE
	}
	er = m.G30
	*(*int32)(unsafe.Add(a, uint32(er))) = bs + 1
aE:
	bt = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bt
	t = bt
	P = 0
g:
	by = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < by {
		goto B
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bz
	if bz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if P != 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Q = m.Env.PyObject_Repr(m, ev)
	a = m.M
	if Q != 0 {
		goto aG
	}
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bA
	f = bA
	g = 1346
	goto b
aC:
	ej = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[116])))
	ek = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	el = m.G17
	if ek == el {
		H = ai
		goto p
	}
	br = Fn9299(m, ai, ej)
	a = m.M
	if br != 0 {
		H = br
		goto p
	}
	d = 0
	e = 1342
	goto a
aD:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	bu = 1344
	if h == 0 {
		d = 0
		e = bu
		goto a
	}
	bv = m.G31
	aI = base.B2i32(h == bv)
	if h == bv {
		t = h
		P = aI
		goto g
	}
	es = m.G30
	if h == es {
		t = h
		P = aI
		goto g
	}
	et = m.G5
	if h == et {
		t = h
		P = aI
		goto g
	}
	bw = 0
	bx = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bx < bw {
		d = bw
		e = bu
		goto a
	}
	t = h
	P = bx
	goto g
aF:
	E = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bB {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bB + 1
aH:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	aL = m.Env.PyObject_VectorcallMethod(m, eA, b, int32(-2147483647), aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	bC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bC {
		goto C
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bD
	if bD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	if aL != 0 {
		goto aI
	}
	d = aK
	e = 1348
	goto a
aG:
	ew = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[116])))
	ex = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ey = m.G17
	if ex == ey {
		*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
		B = Q
		goto q
	}
	aJ = Fn9299(m, Q, ew)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	if aJ != 0 {
		B = aJ
		goto q
	}
	f = 0
	g = 1346
	goto b
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aL
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bE
	bF = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[99])))
	aM = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[104])))
	eC = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eB, aM, eC)
	a = m.M
	if R == bE {
		goto aJ
	}
	bG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bG {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bG + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	u = R
aL:
	eG = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[105])))
	eH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if bK == 0 {
		goto aM
	}
	eI = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, u, bJ)
	a = m.M
	i = eI
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	if i != 0 {
		goto aO
	}
	f = 0
	g = 1349
	goto b
aJ:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto D
	}
	eD = m.G11
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_GivenExceptionMatches(m, bH, eE)
	a = m.M
	if eF != 0 {
		goto aP
	}
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bI
	d = bI
	e = 1349
	goto a
D:
	aN = Fn8967(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	if aN != 0 {
		u = aN
		goto aL
	}
	d = 0
	e = 1349
	goto a
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
aM:
	eJ = m.Env.PyObject_GetAttr(m, u, bJ)
	a = m.M
	i = eJ
	goto aN
aO:
	bL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bL {
		goto E
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bM
	if bM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	eK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eL = m.G43
	if eK == eL {
		goto aQ
	}
	S = i
	v = 0
	bR = b | 4
	bS = -2147483642
aR:
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	eM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eP = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	eR = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eM
	eT = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eU
	eV = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	if n == 0 {
		b2 = v
		goto aS
	}
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bT {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bT + 1
aT:
	bU = m.Env.PyObject_Vectorcall(m, S, bR, bS, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bU
	if v == 0 {
		goto m
	}
	bV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bV {
		goto m
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bW
	if bW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	bX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bX {
		goto F
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bY
	if bY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b0 {
		goto G
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b1
	if b1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if bU != 0 {
		goto aU
	}
	b2 = bZ
aS:
	d = b2
	e = 1349
	goto a
aQ:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bN {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bN + 1
aV:
	bO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bO {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bO + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	bP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bP {
		goto H
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bQ
	if bQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	S = aj
	v = aO
	bR = b
	bS = 7
	goto aR
aU:
	eW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = eW
	w = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	b3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b3 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = b3 + 1
aX:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	T = m.Env.PyObject_VectorcallMethod(m, eY, b, int32(-2147483647), aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	b4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b4 {
		goto I
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b5
	if b5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if T == 0 {
		f = aP
		g = 1358
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b6 {
		goto J
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b7
	if b7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(c)+36))
	eZ = m.G31
	if U == eZ {
		goto K
	}
	e0 = m.G30
	if U == e0 {
		goto K
	}
	e1 = m.G5
	if U != e1 {
		goto aY
	}
K:
	e2 = m.G31
	ca = base.B2i32(U == e2)
aZ:
	if ca == 0 {
		goto c
	}
	aQ = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[118])))
	cb = 1
	e5 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[119])))
	o = Fn8944(m, e4, b, cb, e5, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	if o != 0 {
		goto a0
	}
	d = 0
	e = 1362
	goto a
aY:
	b8 = 0
	b9 = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	if b8 <= b9 {
		ca = b9
		goto aZ
	}
	d = b8
	e = 1361
	goto a
c:
	y = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	cy = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cy {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cy + 1
a1:
	fx = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fx
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	cz = 0
	X = m.Env.PyObject_VectorcallMethod(m, fz, b, int32(-2147483646), cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	cA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cA {
		goto L
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cB
	if cB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if X != 0 {
		goto a2
	}
	d = cz
	e = 1371
	goto a
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[117])))
	p = Fn8950(m, o, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	if p == 0 {
		ay = o
		az = 0
		aA = 1362
		goto o
	}
	cc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cc {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cc + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	cd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cd {
		goto M
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ce
	if ce != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	cf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cf {
		goto N
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cg
	if cg != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fa = m.Env.PyObject_IsInstance(m, e8, e9)
	a = m.M
	switch fa + 1 {
	case 0:
		d = aR
		e = 1363
		goto a
	case 1:
		goto c
	default:
	}
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fd = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[120])))
	fe = m.G5
	x = Fn9251(m, fc, fd, fe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	if x == 0 {
		d = aR
		e = 1364
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	ff = m.G5
	if x == ff {
		goto c
	}
	fg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[121])))
	fh = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(fh)+72))
	if ci == 0 {
		goto a4
	}
	fi = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, x, ch)
	a = m.M
	k = fi
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	if k != 0 {
		goto a6
	}
	d = 0
	e = 1366
	goto a
a4:
	fj = m.Env.PyObject_GetAttr(m, x, ch)
	a = m.M
	k = fj
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	fk = m.G31
	if k == fk {
		goto O
	}
	fl = m.G30
	if k == fl {
		goto O
	}
	fm = m.G5
	if k != fm {
		goto a7
	}
O:
	fn = m.G31
	cl = base.B2i32(k == fn)
a8:
	if cl == 0 {
		goto c
	}
	fo = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[122])))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fp = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(fp)+72))
	if cn == 0 {
		goto a9
	}
	fq = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, aS, cm)
	a = m.M
	j = fq
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	co = 1368
	if j != 0 {
		goto bb
	}
	d = 0
	e = co
	goto a
a7:
	cj = 0
	ck = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if cj <= ck {
		cl = ck
		goto a8
	}
	d = cj
	e = 1367
	goto a
a9:
	fr = m.Env.PyObject_GetAttr(m, aS, cm)
	a = m.M
	j = fr
	goto ba
bb:
	cp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cp {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cp + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	fs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fs
	aT = 0
	ft = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[123])))
	V = m.Env.PyObject_VectorcallMethod(m, fu, b, int32(-2147483646), aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	Fn8899(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cq {
		goto P
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cr
	if cr != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cs
	if V == cs {
		d = aT
		e = co
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ct {
		goto Q
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cu
	if cu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cv {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cv + 1
bd:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[124])))
	W = m.Env.PyObject_VectorcallMethod(m, fw, b, int32(-2147483647), al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	Fn8899(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	if W == 0 {
		d = al
		e = 1369
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cw {
		goto c
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cx
	if cx != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto c
a2:
	cC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cC {
		goto R
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cD
	if cD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	cE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cE {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cE + 1
be:
	fA = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[109])))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fB = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(fB)+72))
	if cG == 0 {
		goto bf
	}
	fC = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, aU, cF)
	a = m.M
	z = fC
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	cH = 1372
	if z != 0 {
		goto bh
	}
	f = 0
	g = cH
	goto b
bf:
	fD = m.Env.PyObject_GetAttr(m, aU, cF)
	a = m.M
	z = fD
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	fE = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fE
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	aV = 0
	aW = m.Env.PyObject_VectorcallMethod(m, fG, b, int32(-2147483645), aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	Fn8899(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	cI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cI {
		goto S
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cJ
	if cJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
S:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cK
	if aW == cK {
		f = aV
		g = cH
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	cL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cL {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cL + 1
bi:
	fH = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[125])))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+60))
	fI = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(fI)+72))
	if cN == 0 {
		goto bj
	}
	fJ = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, aX, cM)
	a = m.M
	A = fJ
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	cO = 1373
	if A != 0 {
		goto bl
	}
	d = 0
	e = cO
	goto a
bj:
	fK = m.Env.PyObject_GetAttr(m, aX, cM)
	a = m.M
	A = fK
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	aY = 0
	aZ = m.Env.PyObject_VectorcallMethod(m, fM, b, int32(-2147483646), aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	Fn8899(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	cP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cP {
		goto T
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cQ
	if cQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
T:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cR
	if aZ == cR {
		d = aY
		e = cO
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	Fn8945(m, l1, b+60, b+56, b+52)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cS = Fn9287(m, l0, fN, b+76)
	a = m.M
	if cS == 1 {
		goto ak
	}
	if cS != 0 {
		goto r
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cT = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cT {
		goto U
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = cU
	if cU != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	fO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aa = fO
	goto s
an:
	fS = m.Env.PyObject_GetAttr(m, a1, c4)
	a = m.M
	ao = fS
	goto ao
am:
	c6 = m.G1
	Fn8947(m, c6+25263, 1376, c6+918)
	a = m.M
	Fn8948(m, l1, b+68, b+64, b+72)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)+60))
	c7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c7 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = c7 + 1
bm:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c8
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[126])))
	aq = m.Env.PyObject_VectorcallMethod(m, fX, b, int32(-2147483647), c8)
	a = m.M
	Fn8899(m, ap)
	a = m.M
	if aq == 0 {
		ab = 1378
		goto f
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c9 {
		goto V
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = da
	if da != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
V:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	db = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < db {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = db + 1
bn:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dc
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	fY = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[127])))
	as = m.Env.PyObject_VectorcallMethod(m, fZ, b, int32(-2147483647), dc)
	a = m.M
	Fn8899(m, ar)
	a = m.M
	if as == 0 {
		ab = 1379
		goto f
	}
	dd = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dd {
		goto W
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = de
	if de != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
W:
	at = *(*int32)(unsafe.Add(a, uint32(c)+24))
	df = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < df {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = df + 1
bo:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dg
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[127])))
	au = m.Env.PyObject_VectorcallMethod(m, f1, b, int32(-2147483647), dg)
	a = m.M
	Fn8899(m, at)
	a = m.M
	if au == 0 {
		ab = 1380
		goto f
	}
	dh = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dh {
		goto X
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = di
	if di != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
X:
	f2 = m.G5
	dj = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < dj {
		goto bp
	}
	f3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f3))) = dj + 1
bp:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	f4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = f4
	dk = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dk {
		goto Y
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = dl
	if dl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
Y:
	f5 = m.Env.PyThreadState_Get(m)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn8992(m, f5, f6, f7, f8)
	a = m.M
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	ab = 1382
	goto f
aj:
	do = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < do {
		goto Z
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dp
	if dp != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Z:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	gi = m.G10
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	G = Fn8957(m, gj, b+48, -2147483647, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	Fn8899(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	dq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dq {
		goto aa
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dr
	if dr != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aa:
	ds = 1345
	if G == 0 {
		d = F
		e = ds
		goto a
	}
	av = 0
	Fn8996(m, G, av, av, av)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dt {
		goto ab
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = du
	if du != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	d = av
	e = ds
	goto a
ai:
	dv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dv {
		goto ac
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dw
	if dw != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ac:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	gm = m.G10
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	J = Fn8957(m, gn, b+4, -2147483647, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	Fn8899(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	dx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dx {
		goto ad
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dy
	if dy != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ad:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dz
	dA = 1340
	if J == dz {
		d = ad
		e = dA
		goto a
	}
	aw = 0
	Fn8996(m, J, aw, aw, aw)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dB {
		goto ae
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dC
	if dC != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	d = aw
	e = dA
	goto a
}
func Fn10987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ch, f2, b, ci, cj, t, by, f3, bz, bA, ck, bB, cl, bC, cm, cn int32
	var co, f4, f5, cp, f6, cq, f7, cr, aU, cs, ct, bD, bE, f8, bF, bG int32
	var H, I, f9, ga, gb, gc, cu, bH, cv, bI, cw, bJ, cx, gd, cy, ge int32
	var cz, aV, g, cA, gf, bK, cB, gg, gh, aW, cC, cD, aX, gi, gj, gk int32
	var cE, cF, cG, gl, bL, gm, ae, cH, cI, gn, gp, gq, cJ, p, gr, cK int32
	var gs, cL, gt, gu, q, v, cM, cN, gv, gw, bM, bN, cO, cP, cQ, cR int32
	var J, w, cS, cT, gx, x, cU, c, cV, cW, cX, cY, cZ, c0, c1, c2 int32
	var c3, y, gy, c4, gz, c5, gA, gB, n, bO, c6, c7, bP, gC, gD, o int32
	var c8, bQ, c9, da, db, dc, gE, gF, aY, h, dd, bR, de, df, dg, gG int32
	var gH, dh, gI, di, gJ, gK, d, gL, dj, dk, gM, bS, gN, af, dl, dm int32
	var gO, gP, gQ, gR, gS, dn, r, gT, do, gU, dp, gV, gW, z, gX, bT int32
	var dq, dr, gY, A, aZ, ds, gZ, dt, g0, g1, g2, g3, a0, du, dv, dw int32
	var dx, dy, dz, dA, dB, g4, bU, dC, dD, B, g5, dE, g6, dF, g7, g8 int32
	var i, g9, dG, ha, dH, hb, hc, e, K, dI, hd, he, dJ, dK, a1, dL int32
	var hf, dM, bV, dN, dO, ag, hg, hh, hi, hj, bW, dP, dQ, dR, hk, hl int32
	var hm, a2, dS, bX, dT, dU, bY, dV, ah, ai, dW, dX, l, dY, dZ, hn int32
	var bZ, u, aj, d0, ho, hp, d1, d2, d3, d4, d5, d6, k, f, hq, d7 int32
	var hr, d8, hs, ht, j, d9, ea, hu, b0, hv, ak, eb, ec, hw, hx, hy int32
	var ed, s, hz, ee, hA, ef, hB, hC, C, eg, eh, ei, L, ej, ek, D int32
	var el, em, hD, hE, a3, en, eo, ep, eq, er, es, et, eu, ev, ew, ex int32
	var ey, ez, hF, hG, a4, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, al, am, an, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX int32
	var hH, eY, eZ, hI, hJ, hK, ao, e0, b1, b2, e1, ap, aq, ar, as, at int32
	var au, av, E, e2, e3, e4, a5, e5, e6, N, O, P, e7, e8, e9, fa int32
	var fb, fc, fd, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, fe, ff, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, Q, R, S, T, U, V, W, X, Y, fg, fh, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, bg, bh, bi, bj, bk, bl, bm, bn, fi, fj, aN int32
	var aO, aP, aQ, bo, aR, F, fk, fl, fm, fn, cd, fo, fp, fq, hL, ce int32
	var fr, fs, cf, ft, fu, fv, fw, Z, aa, ab, ac, ad, fx, fy, fz, fA int32
	var fB, fC, fD, fE, cg, fF, G, bp, fG, fH, bq, fI, fJ, br, fK, fL int32
	var bs, fM, fN, fO, fP, aS, bt, hM, hN, hO, bu, fQ, fR, bv, fS, fT int32
	var bw, fU, fV, bx, fW, fX, fY, fZ, f0, aT int32
	var f1, hP, hQ int64
	_, _, _, _, _ = gk, hj, hm, hK, hO
	ch = 0
	f2 = m.G0
	b = f2 - 160
	m.G0 = b
	f1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f1
	ci = 3
	if ci < l2 {
		goto ay
	}
	cj = ci
az:
	t = m.Env.PyTuple_FromArray(m, l1+12, cj+-3)
	a = m.M
	if t == 0 {
		aT = ch
		goto d
	}
	by = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f3
	hP = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hQ
	if l3 == 0 {
		goto D
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bz < 0 {
		goto E
	}
	if bz == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto aA
	case 1:
		goto aB
	case 2:
		goto aC
	default:
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ck {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = ck + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bA
aC:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cl {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cl + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bB
aB:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	cm = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cm {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cm + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bC
aA:
	cn = 3
	if l2 < cn {
		goto aG
	}
	co = cn
aH:
	f4 = m.G1
	f5 = Fn10947(m, l3, l1+l2<<2, b+128, b+112, co, bz, f4+41317)
	a = m.M
	if f5 < 0 {
		goto E
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cp != 0 {
		aU = cp
		goto aI
	}
	f6 = m.G5
	cq = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < cq {
		goto aJ
	}
	f7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f7))) = cq + 1
aJ:
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cr
	aU = cr
aI:
	if 2 < l2 {
		aV = aU
		goto e
	}
	cs = 3
	ct = l2 & cs
	if ct == cs {
		bG = l2
		goto aK
	}
	bD = b + 112 + l2<<2
	bE = 0
aL:
	f8 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if f8 == 0 {
		goto aM
	}
	bF = bE + 1
	if ct^bF != 3 {
		bD = bD + 4
		bE = bF
		goto aL
	}
	bG = l2 + bF
aK:
	if uint32(l2) < 3 {
		aV = aU
		goto e
	}
	H = bG
	I = b + 112 + bG<<2
aN:
	f9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if f9 == 0 {
		aS = H
		goto f
	}
	ga = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if ga != 0 {
		goto aO
	}
	aS = H + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bt + 41317
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bt + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bt + 30144
	hM = m.G10
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_Format(m, hN, bt+122397, b+80)
	a = m.M
E:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bu == 0 {
		goto g
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fQ {
		goto g
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fR
	if fR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
g:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bv == 0 {
		goto j
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fS {
		goto j
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fT
	if fT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
j:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bw == 0 {
		goto k
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fU {
		goto k
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fV
	if fV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
k:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bx == 0 {
		goto l
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fW {
		goto l
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fX
	if fX != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
l:
	fY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741824 <= fY {
		goto F
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fZ
	if fZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	f0 = m.G1
	Fn10781(m, f0+41271, 281, f0+884)
	a = m.M
	aT = ch
d:
	m.G0 = b + 160
	return aT
ay:
	cj = l2
	goto az
aP:
	aS = H + 2
	goto f
aQ:
	aS = H + 3
	goto f
aM:
	aS = l2 + bE
	goto f
a:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bp == 0 {
		goto m
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fG {
		goto m
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fH
	if fH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
m:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bq == 0 {
		goto n
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fI {
		goto n
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fJ
	if fJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
n:
	br = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if br == 0 {
		goto o
	}
	fK = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fK {
		goto o
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fL
	if fL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
o:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bs == 0 {
		goto p
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fM {
		goto p
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fN
	if fN != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
p:
	fO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741824 <= fO {
		aT = G
		goto d
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fP
	if fP != 0 {
		aT = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	aT = G
	goto d
q:
	fF = m.G1
	Fn10781(m, fF+41271, cg, fF+884)
	a = m.M
	G = 0
	goto a
aR:
	cE = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cE {
		goto G
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = cF
	if cF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
G:
	cG = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[131])))
	bL = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[132])))
	gm = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, gl, bL, gm)
	a = m.M
	if ae == 0 {
		goto aS
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cH {
		p = ae
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cH + 1
	p = ae
H:
	gr = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[133])))
	gs = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if cL == 0 {
		goto aT
	}
	gt = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, p, cK)
	a = m.M
	q = gt
aU:
	if q != 0 {
		goto aV
	}
	v = 0
	Q = v
	R = v
	S = p
	T = v
	U = v
	V = v
	W = 283
	X = v
	Y = v
r:
	fg = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fg {
		aF = Q
		aG = R
		aH = T
		aI = U
		aJ = V
		aK = W
		aL = X
		aM = Y
		goto s
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fh
	if fh != 0 {
		aF = Q
		aG = R
		aH = T
		aI = U
		aJ = V
		aK = W
		aL = X
		aM = Y
		goto s
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	aF = Q
	aG = R
	aH = T
	aI = U
	aJ = V
	aK = W
	aL = X
	aM = Y
s:
	if aF == 0 {
		aN = aG
		aO = aH
		aP = aI
		aQ = aJ
		bo = aK
		aR = aL
		F = aM
		goto t
	}
	bg = aF
	bh = aG
	bi = aH
	bj = aI
	bk = aJ
	bl = aK
	bm = aL
	bn = aM
aW:
	fi = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fi {
		aN = bh
		aO = bi
		aP = bj
		aQ = bk
		bo = bl
		aR = bm
		F = bn
		goto t
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fj
	if fj != 0 {
		aN = bh
		aO = bi
		aP = bj
		aQ = bk
		bo = bl
		aR = bm
		F = bn
		goto t
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aN = bh
	aO = bi
	aP = bj
	aQ = bk
	bo = bl
	aR = bm
	F = bn
t:
	if F == 0 {
		goto u
	}
	fk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fk {
		goto u
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fl
	if fl != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
u:
	fm = m.G1
	Fn10781(m, fm+41271, bo, fm+884)
	a = m.M
	if aO == 0 {
		goto aX
	}
	fn = aQ
	cd = aO
	fo = aP
	fp = aN
	fq = aR
aY:
	hL = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = hL
	fr = 0
	fs = fn
	cf = cd
	ft = fo
	fu = fp
	fv = fq
aZ:
	if 1073741823 < ce {
		goto I
	}
	fw = ce + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = fw
	if fw != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
I:
	Z = fu
	aa = fr
	ab = ft
	ac = fs
	ad = fv
J:
	if ab == 0 {
		goto v
	}
	fx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fx {
		goto v
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fy
	if fy != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
v:
	if ac == 0 {
		goto w
	}
	fz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fz {
		goto w
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fA
	if fA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
w:
	if ad == 0 {
		goto x
	}
	fB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fB {
		goto x
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fC
	if fC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
x:
	if Z == 0 {
		G = aa
		goto a
	}
	fD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fD {
		G = aa
		goto a
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fE
	if fE != 0 {
		G = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	G = aa
	goto a
a0:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aX + 41317
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX + 30144
	gi = m.G10
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_Format(m, gj, aX+122397, b)
	a = m.M
	goto g
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cA {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cA + 1
a1:
	gf = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cB
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	aW = m.Env.PyObject_VectorcallMethod(m, gh, b+128, int32(-2147483647), cB)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cC {
		goto K
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cD
	if cD != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	if aW != 0 {
		goto aR
	}
	cg = 282
	goto q
D:
	if l2 < 3 {
		goto a0
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	cv = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cv {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cv + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cw {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cw + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cx {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cx + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bJ
	gd = m.G5
	cy = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < cy {
		goto a5
	}
	ge = m.G5
	*(*int32)(unsafe.Add(a, uint32(ge))) = cy + 1
a5:
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cz
	aV = cz
	goto e
aG:
	co = l2
	goto aH
aO:
	gb = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if gb == 0 {
		goto aP
	}
	gc = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if gc == 0 {
		goto aQ
	}
	cu = H + 4
	if cu != 3 {
		H = cu
		I = I + 16
		goto aN
	}
	aV = aU
	goto e
aS:
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		goto L
	}
	gn = m.G11
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_GivenExceptionMatches(m, cI, gp)
	a = m.M
	if gq != 0 {
		goto a6
	}
	cg = 283
	goto q
L:
	cJ = Fn10802(m, bL)
	a = m.M
	if cJ != 0 {
		p = cJ
		goto H
	}
	cg = 283
	goto q
a6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aT:
	gu = m.Env.PyObject_GetAttr(m, p, cK)
	a = m.M
	q = gu
	goto aU
aX:
	Z = aN
	aa = 0
	ab = aP
	ac = aQ
	ad = aR
	goto J
aV:
	cM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cM {
		goto M
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cN
	if cN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	gv = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gw = m.G43
	if gv == gw {
		goto a7
	}
	J = q
	w = 0
	cS = b + 128 | 4
	cT = -2147483645
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gf
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = w
	gx = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[135])))
	if x == 0 {
		c2 = J
		c3 = w
		goto a9
	}
	cU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cU {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cU + 1
ba:
	c = m.Env.PyObject_Vectorcall(m, J, cS, cT, x)
	a = m.M
	if w == 0 {
		goto y
	}
	cV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cV {
		goto y
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cW
	if cW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	cX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cX {
		goto N
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cY
	if cY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	cZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cZ {
		goto O
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c0
	if c0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
O:
	if c != 0 {
		goto bb
	}
	c1 = 0
	c2 = c1
	c3 = c1
a9:
	y = 0
	b3 = c2
	b4 = y
	b5 = y
	b6 = c3
	b7 = y
	b8 = y
	b9 = y
	ca = 283
	cb = y
	cc = y
bc:
	if b6 == 0 {
		aw = b3
		ax = b4
		ay = b5
		az = b7
		aA = b8
		aB = b9
		aC = ca
		aD = cb
		aE = cc
		goto z
	}
	a6 = b3
	a7 = b4
	a8 = b5
	a9 = b6
	ba = b7
	bb = b8
	bc = b9
	bd = ca
	be = cb
	bf = cc
bd:
	fe = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fe {
		aw = a6
		ax = a7
		ay = a8
		az = ba
		aA = bb
		aB = bc
		aC = bd
		aD = be
		aE = bf
		goto z
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ff
	if ff != 0 {
		aw = a6
		ax = a7
		ay = a8
		az = ba
		aA = bb
		aB = bc
		aC = bd
		aD = be
		aE = bf
		goto z
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	aw = a6
	ax = a7
	ay = a8
	az = ba
	aA = bb
	aB = bc
	aC = bd
	aD = be
	aE = bf
z:
	if ay == 0 {
		aF = aw
		aG = ax
		aH = az
		aI = aA
		aJ = aB
		aK = aC
		aL = aD
		aM = aE
		goto s
	}
	Q = aw
	R = ax
	S = ay
	T = az
	U = aA
	V = aB
	W = aC
	X = aD
	Y = aE
	goto r
a7:
	bM = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cO {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cO + 1
be:
	cP = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cP {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cP + 1
bf:
	cQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cQ {
		goto P
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cR
	if cR != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	J = bM
	w = bN
	cS = b + 128
	cT = 4
	goto a8
bb:
	gy = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[136])))
	gz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(gz)+72))
	if c5 == 0 {
		goto bg
	}
	gA = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, g, c4)
	a = m.M
	n = gA
bh:
	bO = 284
	if n != 0 {
		goto bi
	}
	c6 = 0
	N = c6
	O = c6
	P = bO
b:
	e7 = 0
	e8 = N
	e9 = O
	fa = P
	fb = e7
	fc = e7
bj:
	fd = m.G1
	Fn10781(m, fd+41271, fa, fd+884)
	a = m.M
	fn = e8
	cd = c
	fo = e9
	fp = fb
	fq = fc
	goto aY
bg:
	gB = m.Env.PyObject_GetAttr(m, g, c4)
	a = m.M
	n = gB
	goto bh
bi:
	c7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c7 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = c7 + 1
bk:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bP
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = n
	o = m.Env.PyObject_VectorcallMethod(m, gD, b+128, int32(-2147483647), bP)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c8 {
		goto A
	}
	bQ = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bQ
	if bQ != 0 {
		da = bQ
		goto bl
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c9 {
		goto A
	}
	da = c9
bl:
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = db
	if db != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	if o == 0 {
		N = 0
		O = bP
		P = bO
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dc {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dc + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	aY = 0
	h = m.Env.PyObject_VectorcallMethod(m, gF, b+128, int32(-2147483646), aY)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dd {
		goto B
	}
	bR = dd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bR
	if bR != 0 {
		df = bR
		goto bn
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < de {
		goto B
	}
	df = de
bn:
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dg
	if dg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	if h == 0 {
		N = aY
		O = 0
		P = bO
		goto b
	}
	gG = m.G5
	if h != gG {
		goto bo
	}
	gH = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[136])))
	gI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	di = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if di == 0 {
		goto bp
	}
	gJ = m.T0[di].(func(*base.Module, int32, int32) int32)(m, g, dh)
	a = m.M
	d = gJ
bq:
	gL = m.G5
	if d == 0 {
		e5 = aY
		e6 = gL
		goto Q
	}
	dj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dj {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dj + 1
br:
	dk = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[131])))
	bS = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[139])))
	gN = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, gM, bS, gN)
	a = m.M
	if af == 0 {
		goto bs
	}
	dl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dl {
		r = af
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dl + 1
	r = af
R:
	gT = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[140])))
	gU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(gU)+72))
	if dp == 0 {
		goto bt
	}
	gV = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, r, do)
	a = m.M
	z = gV
bu:
	gX = m.G5
	if z != 0 {
		goto bv
	}
	bT = 0
	Q = d
	R = bT
	S = d
	T = c
	U = gX
	V = bT
	W = 286
	X = bT
	Y = r
	goto r
Q:
	N = e5
	O = e6
	P = 286
	goto b
S:
	a5 = 0
	Q = d
	R = a5
	S = d
	T = c
	U = e4
	V = a5
	W = 286
	X = a5
	Y = a5
	goto r
c:
	e2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < e2 {
		goto T
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = e3
	if e3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	b3 = 0
	b4 = ap
	b5 = aq
	b6 = ar
	b7 = c
	b8 = h
	b9 = as
	ca = at
	cb = au
	cc = av
	goto bc
C:
	e1 = 0
	bg = e
	bh = e1
	bi = c
	bj = h
	bk = i
	bl = b1
	bm = e1
	bn = b2
	goto aW
U:
	eW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eW {
		goto V
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eX
	if eX != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	hH = Fn10962(m)
	a = m.M
	if hH != 0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eV
	eY = m.G1
	if u != 0 {
		goto bx
	}
	eZ = 30144
by:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eY + eZ
	hI = m.G25
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = m.Env.PyErr_Format(m, hJ, eY+59132, b+64)
	a = m.M
bw:
	ao = 0
	e0 = 289
	if u != 0 {
		ap = ao
		aq = ao
		ar = ao
		as = i
		at = e0
		au = ao
		av = ao
		E = u
		goto c
	}
	N = i
	O = h
	P = e0
	goto b
W:
	e8 = i
	e9 = h
	fa = eU
	fb = k
	fc = f
	goto bj
X:
	eU = 290
	goto W
Y:
	ap = k
	aq = eS
	ar = 0
	as = i
	at = eT
	au = f
	av = j
	E = j
	goto c
Z:
	eS = 0
	eT = 290
	goto Y
aa:
	ap = k
	aq = 0
	ar = eQ
	as = i
	at = eR
	au = f
	av = j
	E = j
	goto c
h:
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	if eO <= 1073741823 {
		goto bz
	}
	Z = an
	aa = c
	ab = h
	ac = al
	ad = am
	goto J
ab:
	al = eL
	am = eM
	an = eN
	goto h
ac:
	eL = eI
	eM = eK
	eN = eJ
	goto ab
ad:
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
	eI = eF
	eJ = eG
	eK = eH
	goto ac
bo:
	g5 = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[132])))
	g6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(g6)+72))
	if dF == 0 {
		goto bA
	}
	g7 = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, h, dE)
	a = m.M
	i = g7
bB:
	if i != 0 {
		goto bC
	}
	N = aY
	O = h
	P = 289
	goto b
bp:
	gK = m.Env.PyObject_GetAttr(m, g, dh)
	a = m.M
	d = gK
	goto bq
bs:
	dm = m.Env.PyErr_Occurred(m)
	a = m.M
	if dm == 0 {
		goto bD
	}
	gO = m.G11
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.G5
	gR = m.Env.PyErr_GivenExceptionMatches(m, dm, gP)
	a = m.M
	if gR == 0 {
		e4 = gQ
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	gS = m.G5
	dn = Fn10802(m, bS)
	a = m.M
	if dn == 0 {
		e4 = gS
		goto S
	}
	r = dn
	goto R
bt:
	gW = m.Env.PyObject_GetAttr(m, r, do)
	a = m.M
	z = gW
	goto bu
bv:
	dq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dq {
		goto ae
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dr
	if dr != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ae:
	gY = m.G5
	A = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if A == 0 {
		aZ = 0
		a6 = d
		a7 = aZ
		a8 = d
		a9 = z
		ba = c
		bb = gY
		bc = aZ
		bd = 287
		be = aZ
		bf = aZ
		goto bd
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ds {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ds + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = c
	gZ = m.G5
	dt = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < dt {
		goto bF
	}
	g0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g0))) = dt + 1
bF:
	g1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = g1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	a0 = m.Env.PyObject_VectorcallMethod(m, g3, b+128, int32(-2147483644), int32(0))
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < du {
		goto af
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dv
	if dv != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	dw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dw {
		goto ag
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dx
	if dx != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ag:
	dy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dy {
		goto ah
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dz
	if dz != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ah:
	dA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dA {
		goto ai
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dB
	if dB != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ai:
	g4 = m.G5
	if a0 == 0 {
		e5 = 0
		e6 = g4
		goto Q
	}
	bU = 0
	dC = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dC {
		al = bU
		am = bU
		an = bU
		goto h
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dD
	B = 0
	if dD == B {
		eE = a0
		eF = B
		eG = B
		eH = B
		goto ad
	}
	al = B
	am = B
	an = B
	goto h
bA:
	g8 = m.Env.PyObject_GetAttr(m, h, dE)
	a = m.M
	i = g8
	goto bB
bC:
	g9 = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[142])))
	ha = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(ha)+72))
	if dH == 0 {
		goto bG
	}
	hb = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, h, dG)
	a = m.M
	e = hb
bH:
	if e != 0 {
		goto bI
	}
	K = 0
	ap = K
	aq = K
	ar = K
	as = K
	at = 289
	au = K
	av = K
	E = i
	goto c
bG:
	hc = m.Env.PyObject_GetAttr(m, h, dG)
	a = m.M
	e = hc
	goto bH
bI:
	dI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hd = m.G21
	if dI == hd {
		goto bJ
	}
	he = m.G20
	if dI != he {
		goto bK
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dJ != 2 {
		ag = dJ
		goto aj
	}
	dK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dL {
		dM = dK
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dL + 1
	hf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dM = hf
bL:
	bV = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(bV)))
	if dN <= 1073741823 {
		dU = dN
		bY = bV
		dV = a1
		goto ak
	}
	ah = bV
	ai = a1
al:
	dW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dW {
		k = ah
		f = ai
		goto i
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dX
	if dX == 0 {
		d4 = e
		d5 = ah
		d6 = ai
		goto am
	}
	k = ah
	f = ai
i:
	hq = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[136])))
	hr = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(hr)+72))
	if d8 == 0 {
		goto bM
	}
	hs = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, g, d7)
	a = m.M
	j = hs
bN:
	if j == 0 {
		goto X
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d9 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = d9 + 1
bO:
	ea = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[131])))
	b0 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[139])))
	hv = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, hu, b0, hv)
	a = m.M
	if ak == 0 {
		goto bP
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eb {
		s = ak
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = eb + 1
	s = ak
an:
	hz = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[140])))
	hA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if ef == 0 {
		goto bQ
	}
	hB = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, s, ee)
	a = m.M
	C = hB
bR:
	eg = 290
	if C == 0 {
		eQ = s
		eR = eg
		goto aa
	}
	eh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eh {
		goto ao
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ei
	if ei != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ao:
	L = Fn10988(m, i, C)
	a = m.M
	if L != 0 {
		goto bS
	}
	eS = C
	eT = eg
	goto Y
am:
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
	k = d5
	f = d6
	goto i
bT:
	dY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dY {
		goto ap
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dZ
	if dZ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ap:
	hn = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(hn)+112))
	u = m.T0[bZ].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if u != 0 {
		goto bU
	}
	eV = 0
	goto U
aq:
	b1 = 289
	b2 = 0
	goto C
bK:
	l = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if l != 0 {
		goto bT
	}
	goto aq
ak:
	*(*int32)(unsafe.Add(a, uint32(bY))) = dU + 1
	ah = bY
	ai = dV
	goto al
bV:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dS = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dS {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dS + 1
bW:
	bX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dT = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741824 <= dT {
		ah = bX
		ai = a2
		goto al
	}
	dU = dT
	bY = bX
	dV = a2
	goto ak
aj:
	if ag < 3 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	hg = m.G1
	hh = m.G25
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.Env.PyErr_Format(m, hi, hg+122481, b+32)
	a = m.M
	goto aq
bJ:
	dO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dO == 2 {
		goto bV
	}
	ag = dO
	goto aj
bX:
	bW = 0
	dP = 289
	if ag < bW {
		b1 = dP
		b2 = bW
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	dQ = m.G1
	if ag == 1 {
		goto bY
	}
	dR = 30144
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dQ + dR
	hk = m.G25
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.Env.PyErr_Format(m, hl, dQ+59132, b+48)
	a = m.M
	b1 = dP
	b2 = bW
	goto C
bY:
	dR = 122975
	goto bZ
bU:
	aj = m.T0[bZ].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if aj == 0 {
		eV = 1
		goto U
	}
	d0 = 0
	ho = m.T0[bZ].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	hp = Fn10961(m, ho, 2)
	a = m.M
	if !(d0 <= hp) {
		d1 = 0
		ap = d1
		aq = d1
		ar = l
		as = i
		at = 289
		au = d0
		av = aj
		E = u
		goto c
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d2 {
		k = aj
		f = u
		goto i
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d3
	if d3 != 0 {
		k = aj
		f = u
		goto i
	}
	d4 = l
	d5 = aj
	d6 = u
	goto am
bM:
	ht = m.Env.PyObject_GetAttr(m, g, d7)
	a = m.M
	j = ht
	goto bN
bP:
	ec = m.Env.PyErr_Occurred(m)
	a = m.M
	if ec == 0 {
		goto b0
	}
	hw = m.G11
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_GivenExceptionMatches(m, ec, hx)
	a = m.M
	if hy == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	ed = Fn10802(m, b0)
	a = m.M
	if ed == 0 {
		goto Z
	}
	s = ed
	goto an
bQ:
	hC = m.Env.PyObject_GetAttr(m, s, ee)
	a = m.M
	C = hC
	goto bR
bS:
	ej = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ej {
		goto ar
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ek
	if ek != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ar:
	D = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if D == 0 {
		eQ = L
		eR = 291
		goto aa
	}
	el = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < el {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = el + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = c
	em = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < em {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = em + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	a3 = m.Env.PyObject_VectorcallMethod(m, hE, b+128, int32(-2147483644), int32(0))
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < en {
		goto as
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eo
	if eo != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
as:
	ep = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ep {
		goto at
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eq
	if eq != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
at:
	er = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < er {
		goto au
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = es
	if es != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
au:
	et = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < et {
		goto av
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eu
	if eu != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
av:
	if a3 == 0 {
		goto X
	}
	ev = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ev {
		goto aw
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ew
	if ew != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aw:
	ex = m.G5
	if f == ex {
		eL = i
		eM = ex
		eN = k
		goto ab
	}
	ey = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ey {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ey + 1
b3:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ez
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = f
	a4 = m.Env.PyObject_VectorcallMethod(m, hG, b+128, int32(-2147483647), ez)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eA {
		goto ax
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eB
	if eB != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ax:
	if a4 == 0 {
		eU = 293
		goto W
	}
	eC = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eC {
		eI = i
		eJ = k
		eK = f
		goto ac
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eD
	if eD != 0 {
		al = i
		am = f
		an = k
		goto h
	}
	eE = a4
	eF = i
	eG = k
	eH = f
	goto ad
bz:
	eP = eO + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = eP
	ce = eP
	fr = c
	fs = al
	cf = c
	ft = h
	fu = an
	fv = am
	goto aZ
bx:
	eZ = 122975
	goto by
}
func Fn10990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ck, fZ, b, cl, cm, t, by, f0, bz, bA, cn, bB, co, bC, cp, cq int32
	var cr, f1, f2, cs, f3, ct, f4, cu, aU, cv, cw, bD, bE, f5, bF, bG int32
	var H, I, f6, f7, f8, f9, cx, bH, cy, bI, cz, bJ, cA, ga, cB, gb int32
	var cC, aV, g, cD, gc, bK, cE, gd, ge, aW, cF, cG, aX, gf, gg, gh int32
	var cH, cI, cJ, gi, bL, gj, ae, cK, cL, gk, gl, gm, cM, p, gn, cN int32
	var gp, cO, gq, gr, q, v, cP, cQ, gs, gt, bM, bN, cR, cS, cT, cU int32
	var J, w, cV, cW, gu, x, cX, c, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, y, gv, c7, gw, c8, gx, gy, n, bO, c9, da, bP, gz, gA, o int32
	var db, bQ, dc, dd, de, df, gB, gC, aY, h, dg, bR, dh, di, dj, gD int32
	var gE, dk, gF, dl, gG, gH, d, gI, dm, dn, gJ, bS, gK, af, do, dp int32
	var gL, gM, gN, gO, gP, dq, r, gQ, dr, gR, ds, gS, gT, z, gU, bT int32
	var dt, du, gV, A, aZ, gW, dv, gX, gY, dw, gZ, g0, a0, dx, dy, dz int32
	var dA, dB, dC, dD, dE, g1, bU, dF, dG, B, g2, dH, g3, dI, g4, g5 int32
	var i, g6, dJ, g7, dK, g8, g9, e, K, dL, ha, hb, dM, dN, a1, dO int32
	var hc, dP, bV, dQ, dR, ag, hd, he, hf, hg, bW, dS, dT, dU, hh, hi int32
	var hj, a2, dV, bX, dW, dX, bY, dY, ah, ai, dZ, d0, l, d1, d2, hk int32
	var bZ, u, aj, d3, hl, hm, d4, d5, d6, d7, d8, d9, f, k, hn, ea int32
	var ho, eb, hp, hq, j, ec, ed, hr, b0, hs, ak, ee, ef, ht, hu, hv int32
	var eg, s, hw, eh, hx, ei, hy, hz, C, ej, ek, el, L, em, en, D int32
	var eo, ep, hA, hB, a3, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA int32
	var eB, eC, hC, hD, a4, eD, eE, eF, eG, eH, eI, eJ, eK, b1, b2, b3 int32
	var al, am, an, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, hE, eV, eW int32
	var hF, hG, hH, ao, eX, b4, b5, eY, ap, aq, ar, as, at, au, av, E int32
	var eZ, e0, e1, a5, e2, e3, N, O, P, e4, e5, e6, e7, e8, e9, fa int32
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, fb, fc, aw, ax, ay, az, aA, aB, aC, aD, aE, Q int32
	var R, S, T, U, V, W, X, Y, fd, fe, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, bg, bh, bi, bj, bk, bl, bm, bn, ff, fg, aN, aO, aP, aQ int32
	var bo, aR, F, fh, fi, fj, fk, cg, fl, fm, fn, hI, ch, fo, fp, ci int32
	var fq, fr, fs, ft, Z, aa, ab, ac, ad, fu, fv, fw, fx, fy, fz, fA int32
	var fB, cj, fC, G, bp, fD, fE, bq, fF, fG, br, fH, fI, bs, fJ, fK int32
	var fL, fM, aS, bt, hJ, hK, hL, bu, fN, fO, bv, fP, fQ, bw, fR, fS int32
	var bx, fT, fU, fV, fW, fX, aT int32
	var fY, hM, hN int64
	_, _, _, _, _ = gh, hg, hj, hH, hL
	ck = 0
	fZ = m.G0
	b = fZ - 160
	m.G0 = b
	fY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fY
	cl = 3
	if cl < l2 {
		goto ax
	}
	cm = cl
ay:
	t = m.Env.PyTuple_FromArray(m, l1+12, cm+-3)
	a = m.M
	if t == 0 {
		aT = ck
		goto d
	}
	by = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f0
	hM = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hN
	if l3 == 0 {
		goto E
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bz < 0 {
		goto F
	}
	if bz == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto az
	case 1:
		goto aA
	case 2:
		goto aB
	default:
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cn {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cn + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bA
aB:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	co = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < co {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = co + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bB
aA:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cp {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cp + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bC
az:
	cq = 3
	if l2 < cq {
		goto aF
	}
	cr = cq
aG:
	f1 = m.G1
	f2 = Fn10947(m, l3, l1+l2<<2, b+128, b+112, cr, bz, f1+36457)
	a = m.M
	if f2 < 0 {
		goto F
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cs != 0 {
		aU = cs
		goto aH
	}
	f3 = m.G5
	ct = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < ct {
		goto aI
	}
	f4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f4))) = ct + 1
aI:
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cu
	aU = cu
aH:
	if 2 < l2 {
		aV = aU
		goto e
	}
	cv = 3
	cw = l2 & cv
	if cw == cv {
		bG = l2
		goto aJ
	}
	bD = b + 112 + l2<<2
	bE = 0
aK:
	f5 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if f5 == 0 {
		goto aL
	}
	bF = bE + 1
	if cw^bF != 3 {
		bD = bD + 4
		bE = bF
		goto aK
	}
	bG = l2 + bF
aJ:
	if uint32(l2) < 3 {
		aV = aU
		goto e
	}
	H = bG
	I = b + 112 + bG<<2
aM:
	f6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if f6 == 0 {
		aS = H
		goto f
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if f7 != 0 {
		goto aN
	}
	aS = H + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bt + 36457
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bt + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bt + 30144
	hJ = m.G10
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = m.Env.PyErr_Format(m, hK, bt+122397, b+80)
	a = m.M
F:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bu == 0 {
		goto g
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fN {
		goto g
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fO
	if fO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
g:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bv == 0 {
		goto j
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fP {
		goto j
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fQ
	if fQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
j:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bw == 0 {
		goto k
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fR {
		goto k
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fS
	if fS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
k:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bx == 0 {
		goto l
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fT {
		goto l
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fU
	if fU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
l:
	fV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741824 <= fV {
		goto G
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fW
	if fW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	fX = m.G1
	Fn10781(m, fX+36411, 315, fX+884)
	a = m.M
	aT = ck
d:
	m.G0 = b + 160
	return aT
ax:
	cm = l2
	goto ay
aO:
	aS = H + 2
	goto f
aP:
	aS = H + 3
	goto f
aL:
	aS = l2 + bE
	goto f
a:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bp == 0 {
		goto m
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fD {
		goto m
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fE
	if fE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
m:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bq == 0 {
		goto n
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fF {
		goto n
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fG
	if fG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
n:
	br = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if br == 0 {
		goto o
	}
	fH = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fH {
		goto o
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fI
	if fI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
o:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bs == 0 {
		goto p
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fJ {
		goto p
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fK
	if fK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
p:
	fL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741824 <= fL {
		aT = G
		goto d
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fM
	if fM != 0 {
		aT = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	aT = G
	goto d
q:
	fC = m.G1
	Fn10781(m, fC+36411, cj, fC+884)
	a = m.M
	G = 0
	goto a
aQ:
	cH = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cH {
		goto H
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = cI
	if cI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
H:
	cJ = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[131])))
	bL = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[132])))
	gj = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, gi, bL, gj)
	a = m.M
	if ae == 0 {
		goto aR
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cK {
		p = ae
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cK + 1
	p = ae
I:
	gn = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[133])))
	gp = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(gp)+72))
	if cO == 0 {
		goto aS
	}
	gq = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, p, cN)
	a = m.M
	q = gq
aT:
	if q != 0 {
		goto aU
	}
	v = 0
	Q = v
	R = v
	S = p
	T = v
	U = v
	V = v
	W = 317
	X = v
	Y = v
r:
	fd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fd {
		aF = Q
		aG = R
		aH = T
		aI = U
		aJ = V
		aK = W
		aL = X
		aM = Y
		goto s
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fe
	if fe != 0 {
		aF = Q
		aG = R
		aH = T
		aI = U
		aJ = V
		aK = W
		aL = X
		aM = Y
		goto s
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	aF = Q
	aG = R
	aH = T
	aI = U
	aJ = V
	aK = W
	aL = X
	aM = Y
s:
	if aF == 0 {
		aN = aG
		aO = aH
		aP = aI
		aQ = aJ
		bo = aK
		aR = aL
		F = aM
		goto t
	}
	bg = aF
	bh = aG
	bi = aH
	bj = aI
	bk = aJ
	bl = aK
	bm = aL
	bn = aM
aV:
	ff = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ff {
		aN = bh
		aO = bi
		aP = bj
		aQ = bk
		bo = bl
		aR = bm
		F = bn
		goto t
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fg
	if fg != 0 {
		aN = bh
		aO = bi
		aP = bj
		aQ = bk
		bo = bl
		aR = bm
		F = bn
		goto t
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aN = bh
	aO = bi
	aP = bj
	aQ = bk
	bo = bl
	aR = bm
	F = bn
t:
	if F == 0 {
		goto u
	}
	fh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fh {
		goto u
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fi
	if fi != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
u:
	fj = m.G1
	Fn10781(m, fj+36411, bo, fj+884)
	a = m.M
	if aO == 0 {
		goto aW
	}
	fk = aQ
	cg = aO
	fl = aP
	fm = aN
	fn = aR
aX:
	hI = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = hI
	fo = 0
	fp = fk
	ci = cg
	fq = fl
	fr = fm
	fs = fn
aY:
	if 1073741823 < ch {
		goto J
	}
	ft = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = ft
	if ft != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
J:
	Z = fr
	aa = fo
	ab = fq
	ac = fp
	ad = fs
K:
	if ab == 0 {
		goto v
	}
	fu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fu {
		goto v
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fv
	if fv != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
v:
	if ac == 0 {
		goto w
	}
	fw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fw {
		goto w
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fx
	if fx != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
w:
	if ad == 0 {
		goto x
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fy {
		goto x
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fz
	if fz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
x:
	if Z == 0 {
		G = aa
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fA {
		G = aa
		goto a
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fB
	if fB != 0 {
		G = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	G = aa
	goto a
aZ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aX + 36457
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX + 30144
	gf = m.G10
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_Format(m, gg, aX+122397, b)
	a = m.M
	goto g
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cD {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cD + 1
a0:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cE
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	aW = m.Env.PyObject_VectorcallMethod(m, ge, b+128, int32(-2147483647), cE)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cF {
		goto L
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cG
	if cG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	if aW != 0 {
		goto aQ
	}
	cj = 316
	goto q
E:
	if l2 < 3 {
		goto aZ
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	cy = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cy {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cy + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cz {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cz + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cA {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cA + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bJ
	ga = m.G5
	cB = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < cB {
		goto a4
	}
	gb = m.G5
	*(*int32)(unsafe.Add(a, uint32(gb))) = cB + 1
a4:
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cC
	aV = cC
	goto e
aF:
	cr = l2
	goto aG
aN:
	f8 = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if f8 == 0 {
		goto aO
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if f9 == 0 {
		goto aP
	}
	cx = H + 4
	if cx != 3 {
		H = cx
		I = I + 16
		goto aM
	}
	aV = aU
	goto e
aR:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto M
	}
	gk = m.G11
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_GivenExceptionMatches(m, cL, gl)
	a = m.M
	if gm != 0 {
		goto a5
	}
	cj = 317
	goto q
M:
	cM = Fn10802(m, bL)
	a = m.M
	if cM != 0 {
		p = cM
		goto I
	}
	cj = 317
	goto q
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aS:
	gr = m.Env.PyObject_GetAttr(m, p, cN)
	a = m.M
	q = gr
	goto aT
aW:
	Z = aN
	aa = 0
	ab = aP
	ac = aQ
	ad = aR
	goto K
aU:
	cP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cP {
		goto N
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cQ
	if cQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
N:
	gs = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gt = m.G43
	if gs == gt {
		goto a6
	}
	J = q
	w = 0
	cV = b + 128 | 4
	cW = -2147483645
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gc
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = w
	gu = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[135])))
	if x == 0 {
		c5 = J
		c6 = w
		goto a8
	}
	cX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cX {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cX + 1
a9:
	c = m.Env.PyObject_Vectorcall(m, J, cV, cW, x)
	a = m.M
	if w == 0 {
		goto y
	}
	cY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cY {
		goto y
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cZ
	if cZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	c0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c0 {
		goto O
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c1
	if c1 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
O:
	c2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c2 {
		goto P
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c3
	if c3 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
P:
	if c != 0 {
		goto ba
	}
	c4 = 0
	c5 = c4
	c6 = c4
a8:
	y = 0
	b6 = c5
	b7 = y
	b8 = y
	b9 = c6
	ca = y
	cb = y
	cc = y
	cd = 317
	ce = y
	cf = y
bb:
	if b9 == 0 {
		aw = b6
		ax = b7
		ay = b8
		az = ca
		aA = cb
		aB = cc
		aC = cd
		aD = ce
		aE = cf
		goto z
	}
	a6 = b6
	a7 = b7
	a8 = b8
	a9 = b9
	ba = ca
	bb = cb
	bc = cc
	bd = cd
	be = ce
	bf = cf
bc:
	fb = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fb {
		aw = a6
		ax = a7
		ay = a8
		az = ba
		aA = bb
		aB = bc
		aC = bd
		aD = be
		aE = bf
		goto z
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fc
	if fc != 0 {
		aw = a6
		ax = a7
		ay = a8
		az = ba
		aA = bb
		aB = bc
		aC = bd
		aD = be
		aE = bf
		goto z
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	aw = a6
	ax = a7
	ay = a8
	az = ba
	aA = bb
	aB = bc
	aC = bd
	aD = be
	aE = bf
z:
	if ay == 0 {
		aF = aw
		aG = ax
		aH = az
		aI = aA
		aJ = aB
		aK = aC
		aL = aD
		aM = aE
		goto s
	}
	Q = aw
	R = ax
	S = ay
	T = az
	U = aA
	V = aB
	W = aC
	X = aD
	Y = aE
	goto r
a6:
	bM = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cR {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cR + 1
bd:
	cS = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cS {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cS + 1
be:
	cT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cT {
		goto Q
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cU
	if cU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	J = bM
	w = bN
	cV = b + 128
	cW = 4
	goto a7
ba:
	gv = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[136])))
	gw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(gw)+72))
	if c8 == 0 {
		goto bf
	}
	gx = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, g, c7)
	a = m.M
	n = gx
bg:
	bO = 318
	if n != 0 {
		goto bh
	}
	c9 = 0
	N = c9
	O = c9
	P = bO
b:
	e4 = 0
	e5 = N
	e6 = O
	e7 = P
	e8 = e4
	e9 = e4
bi:
	fa = m.G1
	Fn10781(m, fa+36411, e7, fa+884)
	a = m.M
	fk = e5
	cg = c
	fl = e6
	fm = e8
	fn = e9
	goto aX
bf:
	gy = m.Env.PyObject_GetAttr(m, g, c7)
	a = m.M
	n = gy
	goto bg
bh:
	da = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < da {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = da + 1
bj:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bP
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = n
	o = m.Env.PyObject_VectorcallMethod(m, gA, b+128, int32(-2147483647), bP)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < db {
		goto A
	}
	bQ = db + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bQ
	if bQ != 0 {
		dd = bQ
		goto bk
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dc {
		goto A
	}
	dd = dc
bk:
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = de
	if de != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	if o == 0 {
		N = 0
		O = bP
		P = bO
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < df {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = df + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	gB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	aY = 0
	h = m.Env.PyObject_VectorcallMethod(m, gC, b+128, int32(-2147483646), aY)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dg {
		goto B
	}
	bR = dg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bR
	if bR != 0 {
		di = bR
		goto bm
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dh {
		goto B
	}
	di = dh
bm:
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dj
	if dj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	if h == 0 {
		N = aY
		O = 0
		P = bO
		goto b
	}
	gD = m.G5
	if h != gD {
		goto bn
	}
	gE = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[136])))
	gF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(gF)+72))
	if dl == 0 {
		goto bo
	}
	gG = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, g, dk)
	a = m.M
	d = gG
bp:
	gI = m.G5
	if d == 0 {
		e2 = aY
		e3 = gI
		goto R
	}
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dm {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dm + 1
bq:
	dn = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[131])))
	bS = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[139])))
	gK = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, gJ, bS, gK)
	a = m.M
	if af == 0 {
		goto br
	}
	do = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < do {
		r = af
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = do + 1
	r = af
S:
	gQ = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[145])))
	gR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(gR)+72))
	if ds == 0 {
		goto bs
	}
	gS = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, r, dr)
	a = m.M
	z = gS
bt:
	gU = m.G5
	if z != 0 {
		goto bu
	}
	bT = 0
	Q = d
	R = bT
	S = d
	T = c
	U = gU
	V = bT
	W = 320
	X = bT
	Y = r
	goto r
R:
	N = e2
	O = e3
	P = 320
	goto b
T:
	a5 = 0
	Q = d
	R = a5
	S = d
	T = c
	U = e1
	V = a5
	W = 320
	X = a5
	Y = a5
	goto r
c:
	eZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eZ {
		goto U
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = e0
	if e0 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
U:
	b6 = 0
	b7 = ap
	b8 = aq
	b9 = ar
	ca = c
	cb = h
	cc = as
	cd = at
	ce = au
	cf = av
	goto bb
C:
	eY = 0
	bg = e
	bh = eY
	bi = c
	bj = h
	bk = i
	bl = b4
	bm = eY
	bn = b5
	goto aV
V:
	eT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eT {
		goto W
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eU
	if eU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	hE = Fn10962(m)
	a = m.M
	if hE != 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eS
	eV = m.G1
	if u != 0 {
		goto bw
	}
	eW = 30144
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eV + eW
	hF = m.G25
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_Format(m, hG, eV+59132, b+64)
	a = m.M
bv:
	ao = 0
	eX = 323
	if u != 0 {
		ap = ao
		aq = ao
		ar = ao
		as = i
		at = eX
		au = ao
		av = ao
		E = u
		goto c
	}
	N = i
	O = h
	P = eX
	goto b
X:
	e5 = i
	e6 = h
	e7 = eR
	e8 = f
	e9 = k
	goto bi
Y:
	eR = 324
	goto X
Z:
	ap = f
	aq = eP
	ar = 0
	as = i
	at = eQ
	au = k
	av = j
	E = j
	goto c
aa:
	eP = 0
	eQ = 324
	goto Z
ab:
	ap = f
	aq = 0
	ar = eN
	as = i
	at = eO
	au = k
	av = j
	E = j
	goto c
h:
	eL = *(*int32)(unsafe.Add(a, uint32(c)))
	if eL <= 1073741823 {
		goto by
	}
	Z = an
	aa = c
	ab = h
	ac = al
	ad = am
	goto K
D:
	al = b1
	am = b3
	an = b2
	goto h
ac:
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
	b1 = eI
	b2 = eJ
	b3 = eK
	goto D
bn:
	g2 = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[132])))
	g3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(g3)+72))
	if dI == 0 {
		goto bz
	}
	g4 = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, h, dH)
	a = m.M
	i = g4
bA:
	if i != 0 {
		goto bB
	}
	N = aY
	O = h
	P = 323
	goto b
bo:
	gH = m.Env.PyObject_GetAttr(m, g, dk)
	a = m.M
	d = gH
	goto bp
br:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto bC
	}
	gL = m.G11
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.G5
	gO = m.Env.PyErr_GivenExceptionMatches(m, dp, gM)
	a = m.M
	if gO == 0 {
		e1 = gN
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bC:
	gP = m.G5
	dq = Fn10802(m, bS)
	a = m.M
	if dq == 0 {
		e1 = gP
		goto T
	}
	r = dq
	goto S
bs:
	gT = m.Env.PyObject_GetAttr(m, r, dr)
	a = m.M
	z = gT
	goto bt
bu:
	dt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dt {
		goto ad
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = du
	if du != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	gV = m.G5
	A = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if A == 0 {
		aZ = 0
		a6 = d
		a7 = aZ
		a8 = d
		a9 = z
		ba = c
		bb = gV
		bc = aZ
		bd = 321
		be = aZ
		bf = aZ
		goto bc
	}
	gW = m.G5
	dv = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < dv {
		goto bD
	}
	gX = m.G5
	*(*int32)(unsafe.Add(a, uint32(gX))) = dv + 1
bD:
	gY = m.G5
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = gY
	dw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dw {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dw + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	a0 = m.Env.PyObject_VectorcallMethod(m, g0, b+128, int32(-2147483644), int32(0))
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dx {
		goto ae
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dy
	if dy != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	dz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dz {
		goto af
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dA
	if dA != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
af:
	dB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dB {
		goto ag
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dC
	if dC != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ag:
	dD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dD {
		goto ah
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dE
	if dE != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ah:
	g1 = m.G5
	if a0 == 0 {
		e2 = 0
		e3 = g1
		goto R
	}
	bU = 0
	dF = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dF {
		al = bU
		am = bU
		an = bU
		goto h
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dG
	B = 0
	if dG == B {
		eH = a0
		eI = B
		eJ = B
		eK = B
		goto ac
	}
	al = B
	am = B
	an = B
	goto h
bz:
	g5 = m.Env.PyObject_GetAttr(m, h, dH)
	a = m.M
	i = g5
	goto bA
bB:
	g6 = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[142])))
	g7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(g7)+72))
	if dK == 0 {
		goto bF
	}
	g8 = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, h, dJ)
	a = m.M
	e = g8
bG:
	if e != 0 {
		goto bH
	}
	K = 0
	ap = K
	aq = K
	ar = K
	as = K
	at = 323
	au = K
	av = K
	E = i
	goto c
bF:
	g9 = m.Env.PyObject_GetAttr(m, h, dJ)
	a = m.M
	e = g9
	goto bG
bH:
	dL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ha = m.G21
	if dL == ha {
		goto bI
	}
	hb = m.G20
	if dL != hb {
		goto bJ
	}
	dM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dM != 2 {
		ag = dM
		goto ai
	}
	dN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dO {
		dP = dN
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dO + 1
	hc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dP = hc
bK:
	bV = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if dQ <= 1073741823 {
		dX = dQ
		bY = bV
		dY = a1
		goto aj
	}
	ah = bV
	ai = a1
ak:
	dZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dZ {
		f = ah
		k = ai
		goto i
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d0
	if d0 == 0 {
		d7 = e
		d8 = ah
		d9 = ai
		goto al
	}
	f = ah
	k = ai
i:
	hn = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[136])))
	ho = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(ho)+72))
	if eb == 0 {
		goto bL
	}
	hp = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, g, ea)
	a = m.M
	j = hp
bM:
	if j == 0 {
		goto Y
	}
	ec = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ec {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ec + 1
bN:
	ed = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[131])))
	b0 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[139])))
	hs = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, hr, b0, hs)
	a = m.M
	if ak == 0 {
		goto bO
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ee {
		s = ak
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = ee + 1
	s = ak
am:
	hw = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[145])))
	hx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(hx)+72))
	if ei == 0 {
		goto bP
	}
	hy = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, s, eh)
	a = m.M
	C = hy
bQ:
	ej = 324
	if C == 0 {
		eN = s
		eO = ej
		goto ab
	}
	ek = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ek {
		goto an
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = el
	if el != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
an:
	L = Fn10988(m, i, C)
	a = m.M
	if L != 0 {
		goto bR
	}
	eP = C
	eQ = ej
	goto Z
al:
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
	f = d8
	k = d9
	goto i
bS:
	d1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d1 {
		goto ao
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d2
	if d2 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ao:
	hk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(hk)+112))
	u = m.T0[bZ].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if u != 0 {
		goto bT
	}
	eS = 0
	goto V
ap:
	b4 = 323
	b5 = 0
	goto C
bJ:
	l = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if l != 0 {
		goto bS
	}
	goto ap
aj:
	*(*int32)(unsafe.Add(a, uint32(bY))) = dX + 1
	ah = bY
	ai = dY
	goto ak
bU:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dV = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dV {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dV + 1
bV:
	bX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dW = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741824 <= dW {
		ah = bX
		ai = a2
		goto ak
	}
	dX = dW
	bY = bX
	dY = a2
	goto aj
ai:
	if ag < 3 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	hd = m.G1
	he = m.G25
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_Format(m, hf, hd+122481, b+32)
	a = m.M
	goto ap
bI:
	dR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dR == 2 {
		goto bU
	}
	ag = dR
	goto ai
bW:
	bW = 0
	dS = 323
	if ag < bW {
		b4 = dS
		b5 = bW
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	dT = m.G1
	if ag == 1 {
		goto bX
	}
	dU = 30144
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dT + dU
	hh = m.G25
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.Env.PyErr_Format(m, hi, dT+59132, b+48)
	a = m.M
	b4 = dS
	b5 = bW
	goto C
bX:
	dU = 122975
	goto bY
bT:
	aj = m.T0[bZ].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if aj == 0 {
		eS = 1
		goto V
	}
	d3 = 0
	hl = m.T0[bZ].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	hm = Fn10961(m, hl, 2)
	a = m.M
	if !(d3 <= hm) {
		d4 = 0
		ap = d4
		aq = d4
		ar = l
		as = i
		at = 323
		au = d3
		av = aj
		E = u
		goto c
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d5 {
		f = aj
		k = u
		goto i
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d6
	if d6 != 0 {
		f = aj
		k = u
		goto i
	}
	d7 = l
	d8 = aj
	d9 = u
	goto al
bL:
	hq = m.Env.PyObject_GetAttr(m, g, ea)
	a = m.M
	j = hq
	goto bM
bO:
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef == 0 {
		goto bZ
	}
	ht = m.G11
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_GivenExceptionMatches(m, ef, hu)
	a = m.M
	if hv == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bZ:
	eg = Fn10802(m, b0)
	a = m.M
	if eg == 0 {
		goto aa
	}
	s = eg
	goto am
bP:
	hz = m.Env.PyObject_GetAttr(m, s, eh)
	a = m.M
	C = hz
	goto bQ
bR:
	em = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < em {
		goto aq
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = en
	if en != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aq:
	D = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if D == 0 {
		eN = L
		eO = 325
		goto ab
	}
	eo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eo {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = eo + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = k
	ep = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ep {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ep + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	a3 = m.Env.PyObject_VectorcallMethod(m, hB, b+128, int32(-2147483644), int32(0))
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eq {
		goto ar
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = er
	if er != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ar:
	es = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < es {
		goto as
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = et
	if et != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
as:
	eu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eu {
		goto at
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ev
	if ev != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
at:
	ew = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ew {
		goto au
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ex
	if ex != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
au:
	if a3 == 0 {
		goto Y
	}
	ey = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ey {
		goto av
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ez
	if ez != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
av:
	eA = m.G5
	if f == eA {
		b1 = i
		b2 = eA
		b3 = k
		goto D
	}
	eB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eB {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eB + 1
b2:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eC
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = f
	a4 = m.Env.PyObject_VectorcallMethod(m, hD, b+128, int32(-2147483647), eC)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eD {
		goto aw
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eE
	if eE != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aw:
	if a4 == 0 {
		eR = 327
		goto X
	}
	eF = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eF {
		b1 = i
		b2 = f
		b3 = k
		goto D
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eG
	if eG != 0 {
		al = i
		am = k
		an = f
		goto h
	}
	eH = a4
	eI = i
	eJ = f
	eK = k
	goto ac
by:
	eM = eL + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = eM
	ch = eM
	fo = c
	fp = al
	ci = c
	fq = h
	fr = an
	fs = am
	goto aY
bw:
	eW = 122975
	goto bx
}
func Fn11051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ev, b, E, ew, aG, aH, a9, aI, ba, aJ, bb, aK, bc, aL, bd, aM int32
	var be, aN, bf, aO, bg, ex, ey, bh, ez, bi, eA, bj, u, bk, eB, bl int32
	var eC, bm, v, bn, eD, bo, eE, bp, w, bq, eF, br, eG, bs, x, eH int32
	var aP, eI, aQ, eJ, aR, eK, aS, bt, aT, bu, aU, bv, aV, bw, aW, bx int32
	var aX, by, aY, bz, aZ, bA, bB, eL, bC, eM, bD, a0, bE, eN, bF, eO int32
	var bG, a1, bH, eP, bI, eQ, bJ, a2, bK, eR, bL, eS, bM, F, eT, bN int32
	var bO, eU, eV, eW, p, q, j, r, eX, bP, eY, eZ, e0, c, e1, bQ int32
	var e2, e3, e4, e5, bR, bS, s, e6, e7, e8, bT, bU, bV, Z, a3, e9 int32
	var fa, fb, bW, bX, fc, fd, e, bY, bZ, b0, b1, fe, ff, aa, b2, a4 int32
	var b3, b4, b5, b6, b7, fg, b8, fh, b9, fi, fj, fk, fl, ca, fm, cb int32
	var fn, cc, fo, fp, fq, fr, cd, ce, fs, a5, ft, G, cf, cg, fu, fv int32
	var fw, ch, f, fx, fy, fz, fA, ci, cj, ck, cl, fB, ab, fC, cm, fD int32
	var fE, k, fF, cn, fG, co, fH, fI, cp, cq, cr, fJ, cs, fK, fL, l int32
	var fM, ct, fN, cu, fO, fP, cv, cw, cx, cy, cz, fQ, a6, fR, H, cA int32
	var cB, fS, fT, fU, cC, h, fV, cD, fW, cE, fX, fY, g, cF, cG, cH int32
	var fZ, cI, f0, cJ, f1, f2, y, f3, f4, a7, a8, cK, cL, cM, cN, I int32
	var z, cO, cP, ac, cQ, cR, cS, cT, cU, cV, cW, cX, cY, f5, cZ, f6 int32
	var c0, f7, f8, i, f9, c1, ga, c2, gb, gc, A, c3, c4, c5, gd, ge int32
	var ad, c6, c7, c8, c9, da, db, dc, gf, dd, gg, de, gh, gi, n, df int32
	var dg, gj, dh, gk, di, gl, gm, t, gn, dj, gp, dk, gq, gr, B, gs int32
	var gt, ae, dl, dm, dn, do, dp, dq, dr, ds, dt, du, gu, dv, gv, gw int32
	var o, gx, dw, gy, dx, gz, gA, C, dy, dz, gB, gC, gD, af, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, ag, ah, J, ai, aj int32
	var dN, dO, K, L, N, O, dP, dQ, P, Q, R, ak, al, am, dR, dS int32
	var S, T, U, V, dT, dU, W, X, dV, dW, d, dX, D, an, dY, dZ int32
	var ao, d0, d1, ap, d2, d3, aq, d4, d5, ar, d6, d7, as, d8, d9, at int32
	var ea, eb, au, ec, ed, av, aw, gE, gF, gG, ax, ee, ef, ay, eg, eh int32
	var az, ei, ej, aA, ek, el, aB, em, en, aC, eo, ep, aD, eq, er, aE int32
	var es, et, eu, Y int32
	var aF, gH, gI, gJ, gK int64
	_, _, _ = eT, eW, gG
	ev = m.G0
	b = ev - 144
	m.G0 = b
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aF
	E = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ew
	gH = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gK
	if l3 == 0 {
		goto B
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG < 0 {
		goto h
	}
	if aG == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	case 5:
		goto H
	case 6:
		goto I
	case 7:
		goto J
	case 8:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 30144
	eT = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto aw
	}
	bN = F + 6181
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bN
	if l2 < 4 {
		goto ay
	}
	bO = 8
az:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bO
	eU = m.G10
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, F+122397, b)
	a = m.M
d:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ay == 0 {
		goto i
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eg {
		goto i
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eh
	if eh != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
i:
	az = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if az == 0 {
		goto j
	}
	ei = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ei {
		goto j
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ej
	if ej != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
j:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aA == 0 {
		goto k
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ek {
		goto k
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = el
	if el != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
k:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aB == 0 {
		goto l
	}
	em = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < em {
		goto l
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = en
	if en != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
l:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aC == 0 {
		goto m
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eo {
		goto m
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ep
	if ep != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
m:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aD == 0 {
		goto n
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eq {
		goto n
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = er
	if er != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
n:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aE == 0 {
		goto o
	}
	es = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < es {
		goto o
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = et
	if et != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
o:
	eu = m.G1
	Fn10781(m, eu+98550, 944, eu+884)
	a = m.M
	Y = 0
e:
	m.G0 = b + 144
	return Y
h:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ax == 0 {
		goto d
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ee {
		goto d
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ef
	if ef != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aw + 30144
	gE = m.G10
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_Format(m, gF, aw+122397, b+32)
	a = m.M
	goto h
b:
	eX = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[151])))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(e1)+76))
	if bQ == 0 {
		goto aA
	}
	e2 = m.G5
	e3 = m.T0[bQ].(func(*base.Module, int32, int32, int32) int32)(m, c, bP, e2)
	a = m.M
	bR = e3
aB:
	bS = 0
	if bS <= bR {
		goto aC
	}
	d = 946
a:
	dX = m.G1
	Fn10781(m, dX+98550, d, dX+884)
	a = m.M
	D = bS
K:
	an = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if an == 0 {
		goto p
	}
	dY = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dY {
		goto p
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dZ
	if dZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
p:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ao == 0 {
		goto q
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d0 {
		goto q
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = d1
	if d1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
q:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ap == 0 {
		goto r
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d2 {
		goto r
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = d3
	if d3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
r:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aq == 0 {
		goto s
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < d4 {
		goto s
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = d5
	if d5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
s:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ar == 0 {
		goto t
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d6 {
		goto t
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = d7
	if d7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
t:
	as = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if as == 0 {
		goto u
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d8 {
		goto u
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = d9
	if d9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
u:
	at = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if at == 0 {
		goto v
	}
	ea = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ea {
		goto v
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eb
	if eb != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
v:
	au = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if au == 0 {
		Y = D
		goto e
	}
	ec = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ec {
		Y = D
		goto e
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ed
	if ed != 0 {
		Y = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	Y = D
	goto e
B:
	switch l2 + -4 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	case 4:
		goto aD
	default:
		goto av
	}
C:
	ex = m.G1
	ey = Fn10947(m, l3, l1+l2<<2, b+64, b+112, l2, aG, ex+102489)
	a = m.M
	if ey < 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bh != 0 {
		u = bh
		goto aE
	}
	ez = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < bi {
		goto aF
	}
	eA = m.G5
	*(*int32)(unsafe.Add(a, uint32(eA))) = bi + 1
aF:
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bj
	u = bj
aE:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bk != 0 {
		v = bk
		goto aG
	}
	eB = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < bl {
		goto aH
	}
	eC = m.G5
	*(*int32)(unsafe.Add(a, uint32(eC))) = bl + 1
aH:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bm
	v = bm
aG:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bn != 0 {
		w = bn
		goto aI
	}
	eD = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < bo {
		goto aJ
	}
	eE = m.G5
	*(*int32)(unsafe.Add(a, uint32(eE))) = bo + 1
aJ:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bp
	w = bp
aI:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bq != 0 {
		x = bq
		goto aK
	}
	eF = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < br {
		goto aL
	}
	eG = m.G5
	*(*int32)(unsafe.Add(a, uint32(eG))) = br + 1
aL:
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bs
	x = bs
aK:
	if 3 < uint32(l2) {
		p = v
		q = w
		j = u
		r = x
		goto b
	}
	eH = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if eH != 0 {
		goto aM
	}
	av = l2
	goto f
D:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bg {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bg + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aO
	goto C
E:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bf {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bf + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aN
	goto D
F:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	be = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < be {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = be + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aM
	goto E
G:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bd {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bd + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aL
	goto F
H:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bc {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bc + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aK
	goto G
I:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bb {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bb + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aJ
	goto H
J:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ba {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ba + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aI
	goto I
au:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < a9 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = a9 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aH
	goto J
aM:
	aP = l2 + 1
	if aP == 4 {
		p = v
		q = w
		j = u
		r = x
		goto b
	}
	eI = *(*int32)(unsafe.Add(a, uint32(b+112+aP<<2)))
	if eI == 0 {
		av = aP
		goto f
	}
	aQ = l2 + 2
	if aQ == 4 {
		p = v
		q = w
		j = u
		r = x
		goto b
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b+112+aQ<<2)))
	if eJ == 0 {
		av = aQ
		goto f
	}
	aR = l2 + 3
	if aR == 4 {
		p = v
		q = w
		j = u
		r = x
		goto b
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b+112+aR<<2)))
	if eK == 0 {
		av = aR
		goto f
	}
	p = v
	q = w
	j = u
	r = x
	goto b
L:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bx {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bx + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	by = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < by {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = by + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bz {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bz + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bA {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bA + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	bB = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bB != 0 {
		a0 = bB
		goto aZ
	}
	eL = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < bC {
		goto a0
	}
	eM = m.G5
	*(*int32)(unsafe.Add(a, uint32(eM))) = bC + 1
a0:
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bD
	a0 = bD
aZ:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bE != 0 {
		a1 = bE
		goto a1
	}
	eN = m.G5
	bF = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < bF {
		goto a2
	}
	eO = m.G5
	*(*int32)(unsafe.Add(a, uint32(eO))) = bF + 1
a2:
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bG
	a1 = bG
a1:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bH != 0 {
		a2 = bH
		goto a3
	}
	eP = m.G5
	bI = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < bI {
		goto a4
	}
	eQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(eQ))) = bI + 1
a4:
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bJ
	a2 = bJ
a3:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bK != 0 {
		p = a1
		q = a2
		j = a0
		r = bK
		goto b
	}
	eR = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < bL {
		goto a5
	}
	eS = m.G5
	*(*int32)(unsafe.Add(a, uint32(eS))) = bL + 1
a5:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bM
	p = a1
	q = a2
	j = a0
	r = bM
	goto b
M:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bw {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bw + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aV
	goto L
N:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bv {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bv + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aU
	goto M
O:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bu {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bu + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aT
	goto N
aD:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bt {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bt + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aS
	goto O
aw:
	bN = F + 7131
	goto ax
ay:
	bO = 4
	goto az
aA:
	e4 = m.G5
	e5 = m.Env.PyObject_SetAttr(m, c, bP, e4)
	a = m.M
	bR = e5
	goto aB
aC:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == 0 {
		e6 = m.G1
		e7 = m.G6
		e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
		m.Env.PyErr_SetString(m, e8, e6+54429)
		a = m.M
		d = 947
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bT {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bT + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bU = b + 68
	bV = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[152])))
	a3 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[153])))
	if a3 != e9 {
		goto bb
	}
	bW = 24
bc:
	bX = *(*int32)(unsafe.Add(a, uint32(Z+bW)))
	if bX == 0 {
		goto P
	}
	fc = m.T0[bX].(func(*base.Module, int32, int32, int32, int32) int32)(m, Z, bU, -2147483646, 0)
	a = m.M
	e = fc
bd:
	bY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bY {
		goto Q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bZ
	if bZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	b0 = 947
	if e == 0 {
		d = b0
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b1 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b1 + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eZ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e0
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aa = m.Env.PyObject_VectorcallMethod(m, ff, b+64, int32(-2147483641), int32(0))
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b2 {
		goto w
	}
	a4 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		b4 = a4
		goto bf
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b3 {
		goto w
	}
	b4 = b3
bf:
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b5
	if b5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if aa == 0 {
		d = b0
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b6 {
		goto R
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b7
	if b7 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
R:
	fg = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[155])))
	fh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(fh)+76))
	if b9 == 0 {
		goto bg
	}
	fi = m.G30
	fj = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, c, b8, fi)
	a = m.M
	ca = fj
bh:
	if 0 <= ca {
		goto bi
	}
	d = 948
	goto a
P:
	fd = m.Env.PyObject_VectorcallDict(m, Z, bU, int32(-2147483646), int32(0))
	a = m.M
	e = fd
	goto bd
bb:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+85)))
	if fa&8 == 0 {
		goto P
	}
	fb = *(*int32)(unsafe.Add(a, uint32(a3)+28))
	bW = fb
	goto bc
bg:
	fk = m.G30
	fl = m.Env.PyObject_SetAttr(m, c, b8, fk)
	a = m.M
	ca = fl
	goto bh
bi:
	fm = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[156])))
	fn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(fn)+76))
	if cc == 0 {
		goto bj
	}
	fo = m.G5
	fp = m.T0[cc].(func(*base.Module, int32, int32, int32) int32)(m, c, cb, fo)
	a = m.M
	cd = fp
bk:
	if 0 <= cd {
		goto bl
	}
	d = 949
	goto a
bj:
	fq = m.G5
	fr = m.Env.PyObject_SetAttr(m, c, cb, fq)
	a = m.M
	cd = fr
	goto bk
bl:
	ce = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[131])))
	a5 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[157])))
	ft = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, fs, a5, ft)
	a = m.M
	if G == 0 {
		goto bm
	}
	cf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cf {
		f = G
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cf + 1
	f = G
S:
	fx = m.G31
	if f == fx {
		goto T
	}
	fy = m.G30
	if f == fy {
		goto T
	}
	fz = m.G5
	if f != fz {
		goto bn
	}
T:
	fA = m.G31
	cj = base.B2i32(f == fA)
bo:
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ck {
		goto U
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cl
	if cl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	fB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(fB)+72))
	if cj == 0 {
		goto bp
	}
	fC = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[158])))
	if ab == 0 {
		goto bq
	}
	fD = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, cm)
	a = m.M
	k = fD
br:
	if k != 0 {
		goto bs
	}
	d = 951
	goto a
bm:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto V
	}
	fu = m.G11
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_GivenExceptionMatches(m, cg, fv)
	a = m.M
	if fw != 0 {
		goto bt
	}
	d = 950
	goto a
V:
	ch = Fn10802(m, a5)
	a = m.M
	if ch != 0 {
		f = ch
		goto S
	}
	d = 950
	goto a
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
x:
	dV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dV {
		d = W
		goto a
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dW
	if dW != 0 {
		d = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	d = W
	goto a
bn:
	ci = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= ci {
		cj = ci
		goto bo
	}
	W = 950
	X = f
	goto x
c:
	cz = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[131])))
	a6 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[159])))
	fR = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, fQ, a6, fR)
	a = m.M
	if H == 0 {
		goto bu
	}
	cA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cA {
		h = H
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cA + 1
	h = H
W:
	fV = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[160])))
	fW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if cE == 0 {
		goto bv
	}
	fX = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, h, cD)
	a = m.M
	g = fX
bw:
	if g != 0 {
		goto bx
	}
	cF = 0
	dJ = 957
	dK = h
	dL = cF
	dM = cF
by:
	ag = 0
	ah = dJ
	J = dK
	ai = dL
	aj = dM
X:
	dN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dN {
		goto Y
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dO
	if dO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Y:
	if ai == 0 {
		P = ag
		Q = ah
		R = aj
		goto y
	}
	K = ag
	L = ah
	N = ai
	O = aj
Z:
	dP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dP {
		P = K
		Q = L
		R = O
		goto y
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dQ
	if dQ != 0 {
		P = K
		Q = L
		R = O
		goto y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	P = K
	Q = L
	R = O
y:
	if R == 0 {
		S = P
		T = Q
		goto z
	}
	ak = P
	al = Q
	am = R
bz:
	dR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dR {
		S = ak
		T = al
		goto z
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dS
	if dS != 0 {
		S = ak
		T = al
		goto z
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	S = ak
	T = al
z:
	if S == 0 {
		d = T
		goto a
	}
	U = S
	V = T
aa:
	dT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dT {
		d = V
		goto a
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dU
	if dU != 0 {
		d = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	d = V
	goto a
ab:
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
	goto c
bp:
	fJ = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[161])))
	if ab == 0 {
		goto bA
	}
	fK = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, cs)
	a = m.M
	l = fK
bB:
	if l != 0 {
		goto bC
	}
	d = 953
	goto a
bq:
	fE = m.Env.PyObject_GetAttr(m, c, cm)
	a = m.M
	k = fE
	goto br
bs:
	fF = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[162])))
	fG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = *(*int32)(unsafe.Add(a, uint32(fG)+76))
	if co == 0 {
		goto bD
	}
	fH = m.T0[co].(func(*base.Module, int32, int32, int32) int32)(m, c, cn, k)
	a = m.M
	cp = fH
bE:
	if 0 <= cp {
		goto bF
	}
	W = 951
	X = k
	goto x
bD:
	fI = m.Env.PyObject_SetAttr(m, c, cn, k)
	a = m.M
	cp = fI
	goto bE
bF:
	cq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cq {
		goto c
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cr
	if cr == 0 {
		cy = k
		goto ab
	}
	goto c
bA:
	fL = m.Env.PyObject_GetAttr(m, c, cs)
	a = m.M
	l = fL
	goto bB
bC:
	fM = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[162])))
	fN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(fN)+76))
	if cu == 0 {
		goto bG
	}
	fO = m.T0[cu].(func(*base.Module, int32, int32, int32) int32)(m, c, ct, l)
	a = m.M
	cv = fO
bH:
	if 0 <= cv {
		goto bI
	}
	W = 953
	X = l
	goto x
bG:
	fP = m.Env.PyObject_SetAttr(m, c, ct, l)
	a = m.M
	cv = fP
	goto bH
bI:
	cw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cw {
		goto c
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cx
	if cx != 0 {
		goto c
	}
	cy = l
	goto ab
bu:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto ac
	}
	fS = m.G11
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_GivenExceptionMatches(m, cB, fT)
	a = m.M
	if fU != 0 {
		goto bJ
	}
	d = 957
	goto a
ac:
	cC = Fn10802(m, a6)
	a = m.M
	if cC != 0 {
		h = cC
		goto W
	}
	d = 957
	goto a
bJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
bv:
	fY = m.Env.PyObject_GetAttr(m, h, cD)
	a = m.M
	g = fY
	goto bw
bx:
	cG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cG {
		goto ad
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cH
	if cH != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ad:
	fZ = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[163])))
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(f0)+72))
	if cJ == 0 {
		goto bK
	}
	f1 = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, c, cI)
	a = m.M
	y = f1
bL:
	if y != 0 {
		goto bM
	}
	U = g
	V = 957
	goto aa
bK:
	f2 = m.Env.PyObject_GetAttr(m, c, cI)
	a = m.M
	y = f2
	goto bL
bM:
	f3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f4 = m.G43
	if f3 == f4 {
		goto bN
	}
	I = g
	z = 0
	cO = b + 68
	cP = -2147483647
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	ac = Fn10786(m, I, cO, cP)
	a = m.M
	if z == 0 {
		goto A
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cQ {
		goto A
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cR
	if cR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	cS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cS {
		goto ae
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cT
	if cT != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ae:
	cU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cU {
		goto af
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cV
	if cV != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
af:
	if ac != 0 {
		goto bP
	}
	d = 957
	goto a
bN:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cK {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cK + 1
bQ:
	cL = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cL {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cL + 1
bR:
	cM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cM {
		goto ag
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cN
	if cN != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ag:
	I = a7
	z = a8
	cO = b + 64
	cP = 2
	goto bO
bP:
	cW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cW {
		goto ah
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cX
	if cX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ah:
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cY {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cY + 1
bS:
	f5 = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[164])))
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if c0 == 0 {
		goto bT
	}
	f7 = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, c, cZ)
	a = m.M
	i = f7
bU:
	if i != 0 {
		goto bV
	}
	U = c
	V = 959
	goto aa
bT:
	f8 = m.Env.PyObject_GetAttr(m, c, cZ)
	a = m.M
	i = f8
	goto bU
bV:
	f9 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[165])))
	ga = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(ga)+72))
	if c2 == 0 {
		goto bW
	}
	gb = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, i, c1)
	a = m.M
	A = gb
bX:
	if A != 0 {
		goto bY
	}
	c3 = 0
	ag = c
	ah = 959
	J = i
	ai = c3
	aj = c3
	goto X
bW:
	gc = m.Env.PyObject_GetAttr(m, i, c1)
	a = m.M
	A = gc
	goto bX
bY:
	c4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c4 {
		goto ai
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c5
	if c5 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[166])))
	ad = m.Env.PyObject_VectorcallMethod(m, ge, b+64, int32(-2147483645), int32(0))
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c6 {
		goto aj
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c7
	if c7 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	c8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c8 {
		goto ak
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c9
	if c9 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ak:
	if ad == 0 {
		d = 959
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < da {
		goto al
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = db
	if db != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
al:
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dc {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dc + 1
bZ:
	gf = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[167])))
	gg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	de = *(*int32)(unsafe.Add(a, uint32(gg)+72))
	if de == 0 {
		goto b0
	}
	gh = m.T0[de].(func(*base.Module, int32, int32) int32)(m, c, dd)
	a = m.M
	n = gh
b1:
	df = 0
	dg = 961
	if n != 0 {
		goto b2
	}
	K = 0
	L = dg
	N = c
	O = df
	goto Z
b0:
	gi = m.Env.PyObject_GetAttr(m, c, dd)
	a = m.M
	n = gi
	goto b1
b2:
	gj = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[168])))
	gk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = *(*int32)(unsafe.Add(a, uint32(gk)+72))
	if di == 0 {
		goto b3
	}
	gl = m.T0[di].(func(*base.Module, int32, int32) int32)(m, c, dh)
	a = m.M
	t = gl
b4:
	if t != 0 {
		goto b5
	}
	K = n
	L = dg
	N = c
	O = df
	goto Z
b3:
	gm = m.Env.PyObject_GetAttr(m, c, dh)
	a = m.M
	t = gm
	goto b4
b5:
	gn = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[169])))
	gp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(gp)+72))
	if dk == 0 {
		goto b6
	}
	gq = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, c, dj)
	a = m.M
	B = gq
b7:
	if B != 0 {
		goto b8
	}
	ag = n
	ah = 961
	J = t
	ai = c
	aj = 0
	goto X
b6:
	gr = m.Env.PyObject_GetAttr(m, c, dj)
	a = m.M
	B = gr
	goto b7
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ae = m.Env.PyObject_VectorcallMethod(m, gt, b+64, int32(-2147483644), int32(0))
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dl {
		goto am
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dm
	if dm != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	dn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dn {
		goto an
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = do
	if do != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
an:
	dp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dp {
		goto ao
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dq
	if dq != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ao:
	dr = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dr {
		goto ap
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ds
	if ds != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ap:
	if ae == 0 {
		d = 961
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dt {
		goto aq
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = du
	if du != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aq:
	gu = m.G5
	if j == gu {
		goto g
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dv {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dv + 1
b9:
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[170])))
	o = Fn10785(m, gw)
	a = m.M
	if o != 0 {
		goto ca
	}
	ak = 0
	al = 964
	am = c
	goto bz
g:
	dG = m.G5
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < dH {
		D = dG
		goto K
	}
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(dI))) = dH + 1
	D = dI
	goto K
ca:
	gx = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[171])))
	gy = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(gy)+72))
	if dx == 0 {
		goto cb
	}
	gz = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, o, dw)
	a = m.M
	C = gz
cc:
	if C != 0 {
		goto cd
	}
	dJ = 964
	dK = o
	dL = 0
	dM = c
	goto by
cb:
	gA = m.Env.PyObject_GetAttr(m, o, dw)
	a = m.M
	C = gA
	goto cc
cd:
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
	gB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gB
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	af = m.Env.PyObject_VectorcallMethod(m, gD, b+64, int32(-2147483644), int32(0))
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dA {
		goto as
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dB
	if dB != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	dC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dC {
		goto at
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dD
	if dD != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
at:
	if af == 0 {
		d = 964
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dE {
		goto g
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dF
	if dF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto g
}
func Fn11074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eN, b, bi, eO, aA, bj, aQ, bk, aR, bl, eP, eQ, aS, bm, aT, bn int32
	var aB, eR, eS, eT, eU, eV, bo, aU, aV, bp, eW, bq, br, aW, W, X int32
	var eX, eY, eZ, e0, bs, e1, bt, u, c, e2, bu, e3, e4, p, d, e5 int32
	var e6, e7, e8, bv, bw, bx, by, bz, aX, e9, fa, bA, fb, fc, aj, aC int32
	var bB, bC, bD, bE, fd, bF, fe, bG, ff, fg, Y, bH, bI, fh, aY, fi int32
	var fj, bJ, fk, fl, ak, aD, bK, bL, aZ, bM, fm, fn, fo, fp, bN, bO int32
	var bP, bQ, bR, bS, fq, bT, fr, bU, fs, ft, q, fu, fv, fw, fx, bV int32
	var bW, bX, bY, bZ, fy, b0, fz, b1, fA, fB, x, b2, fC, a0, fD, al int32
	var b3, b4, fE, fF, fG, b5, y, fH, b6, fI, b7, fJ, fK, J, b8, b9 int32
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, fL, a1, fM, am, cj, ck, fN int32
	var fO, fP, cl, z, fQ, cm, fR, cn, fS, fT, A, a2, co, cp, fU, fV int32
	var a3, a4, cq, cr, cs, ct, Z, an, cu, cv, fW, fX, aE, cw, cx, cy int32
	var cz, cA, cB, fY, cC, fZ, cD, f0, f1, l, cE, f2, f3, aa, a5, cF int32
	var cG, cH, f4, f5, f6, f7, f8, f9, ga, gb, cI, gc, gd, cJ, cK, aF int32
	var ge, cL, cM, cN, gf, k, cO, a6, i, v, gg, gh, cP, gi, a7, cQ int32
	var a8, cR, a9, cS, ba, cT, cU, gj, gk, gl, cV, cW, gm, cX, gn, cY int32
	var gp, gq, r, gr, gs, gt, gu, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var gv, gw, aG, c8, c9, da, db, gx, dc, gy, dd, gz, gA, s, gB, gC int32
	var gD, gE, de, df, dg, dh, di, gF, dj, gG, dk, gH, gI, K, dl, dm int32
	var gJ, dn, gK, do, gL, gM, ab, gN, gO, aH, dp, dq, dr, ds, dt, du int32
	var dv, dw, dx, dy, gP, gQ, aI, dz, dA, dB, dC, dD, dE, dF, j, ao int32
	var dG, dH, gR, gS, gT, gU, dI, dJ, gV, dK, gW, dL, gX, gY, n, w int32
	var gZ, g0, dM, aJ, dN, g1, dO, g2, g3, g4, bb, aK, dP, dQ, dR, dS int32
	var dT, dU, g5, dV, g6, dW, g7, g8, E, dX, dY, ac, L, dZ, d0, d1 int32
	var d2, g9, d3, ha, d4, hb, hc, d5, d6, d7, d8, d9, ad, ea, F, eb int32
	var ec, hd, ed, he, ee, hf, hg, ef, eg, eh, ei, ej, ek, el, bc, bd int32
	var be, em, en, eo, ep, eq, N, ae, af, ag, ah, ai, er, es, O, P int32
	var Q, R, S, et, eu, ap, aq, ar, as, at, au, av, aw, ev, ew, T int32
	var U, V, B, C, D, ex, ey, bf, bg, bh, e, f, g, h, ez, G int32
	var H, I, eA, eB, o, t, aL, eC, eD, aM, eE, eF, ax, aN, hh, hi int32
	var hj, aO, eG, eH, aP, eI, eJ, eK, ay, az int32
	var hk, hl, hm, eL, eM int64
	var hn float64
	_, _ = eT, hj
	eN = m.G0
	b = eN - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bi = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eO
	hk = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hk
	if l3 == 0 {
		goto B
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aA < 0 {
		goto i
	}
	if aA == 0 {
		goto B
	}
	bj = l1 + l2<<2
	switch l2 {
	case 0:
		goto av
	case 1:
		goto C
	case 2:
		goto aw
	default:
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aB + 28336
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB + 30144
	eR = m.G10
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_Format(m, eS, aB+122397, b)
	a = m.M
j:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aP == 0 {
		goto t
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eI {
		goto t
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eJ
	if eJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
t:
	eK = m.G1
	Fn10781(m, eK+28097, 1189, eK+884)
	a = m.M
	ay = b
	az = 0
k:
	m.G0 = ay + 80
	return az
i:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aO == 0 {
		goto j
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eG {
		goto j
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eH
	if eH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN + 28336
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aN + 30144
	hh = m.G10
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.Env.PyErr_Format(m, hi, aN+122397, b+32)
	a = m.M
	goto i
ay:
	ax = W + 2
	goto e
az:
	ax = W + 3
	goto e
l:
	e1 = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[155])))
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(e2)+72))
	if bu == 0 {
		goto aA
	}
	e3 = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, c, bt)
	a = m.M
	p = e3
aB:
	d = 0
	if p != 0 {
		goto aC
	}
	e = b
	f = 0
	g = d
	h = 1190
a:
	ez = m.G1
	Fn10781(m, ez+28097, h, ez+884)
	a = m.M
	G = e
	H = f
	I = g
m:
	if H == 0 {
		o = G
		t = I
		goto b
	}
	eA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eA {
		o = G
		t = I
		goto b
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eB
	if eB != 0 {
		o = G
		t = I
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	o = G
	t = I
b:
	aL = *(*int32)(unsafe.Add(a, uint32(o)+56))
	if aL == 0 {
		goto u
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eC {
		goto u
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eD
	if eD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
u:
	aM = *(*int32)(unsafe.Add(a, uint32(o)+60))
	if aM == 0 {
		ay = o
		az = t
		goto k
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eE {
		ay = o
		az = t
		goto k
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eF
	if eF != 0 {
		ay = o
		az = t
		goto k
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	ay = o
	az = t
	goto k
D:
	bo = (2 - l2) & 3
	if bo == 0 {
		aW = l2
		goto aD
	}
	aU = l2
	aV = b + 56 + l2<<2
	bp = bo
aE:
	eW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if eW == 0 {
		ax = aU
		goto e
	}
	bq = aU + 1
	br = bp + -1
	if br != 0 {
		aU = bq
		aV = aV + 4
		bp = br
		goto aE
	}
	aW = bq
aD:
	if uint32(l2+1) < 3 {
		goto l
	}
	W = aW
	X = b + 56 + aW<<2
aF:
	eX = *(*int32)(unsafe.Add(a, uint32(X)))
	if eX == 0 {
		ax = W
		goto e
	}
	eY = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if eY != 0 {
		goto aG
	}
	ax = W + 1
	goto e
av:
	eU = m.G1
	eV = Fn10947(m, l3, bj, b+64, b+56, l2, aA, eU+28336)
	a = m.M
	if eV < 0 {
		goto i
	}
	goto D
B:
	if l2 != 2 {
		goto ax
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bm {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bm + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bn {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bn + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	goto l
C:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bl {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bl + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aR
	eP = m.G1
	eQ = Fn10947(m, l3, bj, b+64, b+56, l2, aA, eP+28336)
	a = m.M
	if eQ < 0 {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto D
aw:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bk {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bk + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	goto C
aG:
	eZ = *(*int32)(unsafe.Add(a, uint32(X+8)))
	if eZ == 0 {
		goto ay
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(X+12)))
	if e0 == 0 {
		goto az
	}
	bs = W + 4
	if bs != 2 {
		W = bs
		X = X + 16
		goto aF
	}
	goto l
aA:
	e4 = m.Env.PyObject_GetAttr(m, c, bt)
	a = m.M
	p = e4
	goto aB
aC:
	e5 = m.G31
	if p == e5 {
		goto E
	}
	e6 = m.G30
	if p == e6 {
		goto E
	}
	e7 = m.G5
	if p != e7 {
		goto aL
	}
E:
	e8 = m.G31
	bx = base.B2i32(p == e8)
aM:
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < by {
		goto F
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bz
	if bz != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	if bx == 0 {
		goto aN
	}
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fa
	bA = 1191
	fb = m.G6
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	aj = Fn10786(m, fc, b+68, -2147483647)
	a = m.M
	if aj == aX {
		e = b
		f = aX
		g = d
		h = bA
		goto a
	}
	aC = 0
	Fn10831(m, aj, aC, aC, aC)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bB {
		e = b
		f = aC
		g = d
		h = bA
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bC
	bD = 0
	bE = 1191
	if bC != 0 {
		e = b
		f = bD
		g = d
		h = bE
		goto a
	}
	bf = aj
	bg = bD
	bh = bE
G:
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	e = b
	f = bg
	g = d
	h = bh
	goto a
c:
	ex = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ex {
		e = b
		f = C
		g = d
		h = D
		goto a
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ey
	if ey != 0 {
		e = b
		f = C
		g = d
		h = D
		goto a
	}
	bf = B
	bg = C
	bh = D
	goto G
d:
	if T == 0 {
		e = b
		f = U
		g = d
		h = V
		goto a
	}
	B = T
	C = U
	D = V
	goto c
v:
	ev = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ev {
		T = au
		U = av
		V = aw
		goto d
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ew
	if ew != 0 {
		T = au
		U = av
		V = aw
		goto d
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	T = au
	U = av
	V = aw
	goto d
n:
	if ap == 0 {
		T = aq
		U = ar
		V = as
		goto d
	}
	at = ap
	au = aq
	av = ar
	aw = as
	goto v
f:
	et = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < et {
		ap = O
		aq = P
		ar = Q
		as = R
		goto n
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eu
	if eu != 0 {
		ap = O
		aq = P
		ar = Q
		as = R
		goto n
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	ap = O
	aq = P
	ar = Q
	as = R
	goto n
g:
	er = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < er {
		goto H
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = es
	if es != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
H:
	if ai == 0 {
		ap = ae
		aq = af
		ar = ag
		as = ah
		goto n
	}
	O = ae
	P = af
	Q = ag
	R = ah
	S = ai
	goto f
I:
	eq = 0
	N = em
	ae = eq
	af = eq
	ag = en
	ah = eo
	ai = ep
	goto g
w:
	em = bc
	en = bd
	eo = be
	ep = 0
	goto I
aL:
	bv = 0
	bw = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if bv <= bw {
		bx = bw
		goto aM
	}
	bc = p
	bd = bv
	be = 1190
	goto w
aN:
	fd = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[156])))
	fe = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(fe)+72))
	if bG == 0 {
		goto aO
	}
	ff = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, c, bF)
	a = m.M
	Y = ff
aP:
	if Y != 0 {
		goto aQ
	}
	e = b
	f = 0
	g = d
	h = 1192
	goto a
aO:
	fg = m.Env.PyObject_GetAttr(m, c, bF)
	a = m.M
	Y = fg
	goto aP
aQ:
	bH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bH {
		goto J
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bI
	if bI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
J:
	fh = m.G5
	if Y == fh {
		goto aR
	}
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	fi = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fj
	bJ = 1193
	fk = m.G6
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	ak = Fn10786(m, fl, b+68, -2147483647)
	a = m.M
	if ak == aY {
		e = b
		f = aY
		g = d
		h = bJ
		goto a
	}
	aD = 0
	Fn10831(m, ak, aD, aD, aD)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bK {
		e = b
		f = aD
		g = d
		h = bJ
		goto a
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bL
	aZ = 0
	bM = 1193
	if bL == aZ {
		bf = ak
		bg = aZ
		bh = bM
		goto G
	}
	e = b
	f = aZ
	g = d
	h = bM
	goto a
aR:
	fm = m.G31
	if u == fm {
		goto K
	}
	fn = m.G30
	if u == fn {
		goto K
	}
	fo = m.G5
	if u != fo {
		goto aS
	}
K:
	fp = m.G31
	bP = base.B2i32(u == fp)
aT:
	if bP != 0 {
		goto aU
	}
	bQ = m.G5
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < bR {
		o = b
		t = bQ
		goto b
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = bR + 1
	o = b
	t = bS
	goto b
aS:
	bN = 0
	bO = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if bN <= bO {
		bP = bO
		goto aT
	}
	e = b
	f = bN
	g = d
	h = 1194
	goto a
aU:
	fq = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[176])))
	fr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if bU == 0 {
		goto aV
	}
	fs = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, c, bT)
	a = m.M
	q = fs
aW:
	if q != 0 {
		goto aX
	}
	e = b
	f = 0
	g = d
	h = 1197
	goto a
aV:
	ft = m.Env.PyObject_GetAttr(m, c, bT)
	a = m.M
	q = ft
	goto aW
aX:
	fu = m.G31
	if q == fu {
		goto L
	}
	fv = m.G30
	if q == fv {
		goto L
	}
	fw = m.G5
	if q != fw {
		goto aY
	}
L:
	fx = m.G31
	bX = base.B2i32(q == fx)
aZ:
	bY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bY {
		goto M
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bZ
	if bZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	if bX == 0 {
		goto a0
	}
	fy = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[176])))
	fz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(fz)+72))
	if b1 == 0 {
		goto a1
	}
	fA = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, c, b0)
	a = m.M
	x = fA
a2:
	if x != 0 {
		goto a3
	}
	e = b
	f = 0
	g = d
	h = 1198
	goto a
aY:
	bV = 0
	bW = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if bV <= bW {
		bX = bW
		goto aZ
	}
	bc = q
	bd = bV
	be = 1197
	goto w
N:
	bc = x
	bd = 0
	be = 1198
	goto w
x:
	e = b
	f = 0
	g = d
	h = 1199
	goto a
y:
	eb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eb {
		goto O
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ec
	if ec != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	hd = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[176])))
	he = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(he)+76))
	if ee == 0 {
		goto a4
	}
	hf = m.T0[ee].(func(*base.Module, int32, int32, int32) int32)(m, c, ed, F)
	a = m.M
	ef = hf
a5:
	eg = 0
	if eg <= ef {
		goto a6
	}
	B = F
	C = eg
	D = 1200
	goto c
h:
	if ad != 0 {
		F = ad
		goto y
	}
	ea = 0
	at = l
	au = ea
	av = ea
	aw = 1200
	goto v
P:
	i = 0
	v = cO
o:
	if a6 != 0 {
		goto a7
	}
	gg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gh = m.G20
	cP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gg != gh {
		goto a8
	}
	if cP <= v {
		goto p
	}
	gi = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(gi+v<<2)))
	cQ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if cQ < 1073741824 {
		a9 = a7
		cS = cQ
		goto Q
	}
	ba = a7
R:
	j = ba
	ao = v + 1
a9:
	if i == 0 {
		goto z
	}
	dG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dG {
		goto z
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dH
	if dH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	gR = m.G31
	if j == gR {
		goto S
	}
	gS = m.G30
	if j == gS {
		goto S
	}
	gT = m.G5
	if j != gT {
		goto ba
	}
S:
	gU = m.G31
	dJ = base.B2i32(j == gU)
bb:
	if dJ == 0 {
		i = j
		v = ao
		goto o
	}
	gV = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[177])))
	gW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if dL == 0 {
		goto bc
	}
	gX = m.T0[dL].(func(*base.Module, int32, int32) int32)(m, c, dK)
	a = m.M
	n = gX
bd:
	if n != 0 {
		goto be
	}
	B = k
	C = j
	D = 1207
	goto c
bf:
	cM = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if cG != 0 {
		goto bg
	}
	cN = cM
bh:
	gf = m.Env.PyLong_FromLong(m, cN+1)
	a = m.M
	ad = gf
	goto h
a0:
	cI = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gc = m.G20
	if cI == gc {
		goto bi
	}
	gd = m.G21
	if cI != gd {
		goto bj
	}
bi:
	cJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cJ {
		cK = 0
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cJ + 1
	cK = 0
bk:
	k = u
	cO = 0
	a6 = cK
	goto P
a1:
	fB = m.Env.PyObject_GetAttr(m, c, b0)
	a = m.M
	x = fB
	goto a2
a3:
	b2 = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[131])))
	a0 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[178])))
	fD = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, fC, a0, fD)
	a = m.M
	if al == 0 {
		goto bl
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b3 {
		y = al
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = b3 + 1
	y = al
T:
	fH = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[179])))
	fI = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(fI)+72))
	if b7 == 0 {
		goto bm
	}
	fJ = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, y, b6)
	a = m.M
	J = fJ
bn:
	b8 = 1198
	if J != 0 {
		goto bo
	}
	em = x
	en = 0
	eo = b8
	ep = y
	goto I
bl:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto bp
	}
	fE = m.G11
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_GivenExceptionMatches(m, b4, fF)
	a = m.M
	if fG == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	b5 = Fn10802(m, a0)
	a = m.M
	if b5 == 0 {
		goto N
	}
	y = b5
	goto T
bm:
	fK = m.Env.PyObject_GetAttr(m, y, b6)
	a = m.M
	J = fK
	goto bn
bo:
	b9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b9 {
		goto U
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ca
	if ca != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	cb = 0
	cc = Fn11058(m, x, J)
	a = m.M
	if !(cb <= cc) {
		cd = 0
		N = x
		ae = J
		af = cd
		ag = cb
		ah = b8
		ai = cd
		goto g
	}
	ce = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ce {
		goto V
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cf
	if cf != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
V:
	cg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cg {
		goto W
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ch
	if ch != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
W:
	if cc == 0 {
		goto q
	}
	ci = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[131])))
	a1 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[180])))
	fM = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, fL, a1, fM)
	a = m.M
	if am == 0 {
		goto bq
	}
	cj = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cj {
		z = am
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cj + 1
	z = am
X:
	fQ = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[181])))
	fR = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(fR)+72))
	if cn == 0 {
		goto br
	}
	fS = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, z, cm)
	a = m.M
	A = fS
bs:
	if A != 0 {
		goto bt
	}
	a2 = 0
	O = a2
	P = a2
	Q = a2
	R = 1199
	S = z
	goto f
q:
	fY = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[176])))
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(fZ)+72))
	if cD == 0 {
		goto bu
	}
	f0 = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, c, cC)
	a = m.M
	l = f0
bv:
	if l != 0 {
		goto bw
	}
	e = b
	f = 0
	g = d
	h = 1200
	goto a
bq:
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto bx
	}
	fN = m.G11
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_GivenExceptionMatches(m, ck, fO)
	a = m.M
	if fP == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	cl = Fn10802(m, a1)
	a = m.M
	if cl == 0 {
		goto x
	}
	z = cl
	goto X
br:
	fT = m.Env.PyObject_GetAttr(m, z, cm)
	a = m.M
	A = fT
	goto bs
bt:
	co = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < co {
		goto Y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cp
	if cp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Y:
	fU = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fV = m.G43
	if fU == fV {
		goto by
	}
	Z = 0
	an = A
	cu = b + 68
	cv = -2147483647
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fX
	aE = Fn10786(m, an, cu, cv)
	a = m.M
	if Z == 0 {
		goto A
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cw {
		goto A
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cx
	if cx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
A:
	cy = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cy {
		goto Z
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cz
	if cz != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
Z:
	if aE == 0 {
		goto x
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cA {
		goto q
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cB
	if cB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto q
by:
	a3 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cq {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cq + 1
bA:
	cr = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cr {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cr + 1
bB:
	cs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cs {
		goto aa
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ct
	if ct != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aa:
	Z = a4
	an = a3
	cu = b + 64
	cv = 2
	goto bz
bu:
	f1 = m.Env.PyObject_GetAttr(m, c, cC)
	a = m.M
	l = f1
	goto bv
bw:
	cE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f2 = m.G36
	f3 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[183])))
	if cE != f2 {
		goto bC
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if a5&1 == 0 {
		goto bD
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cF {
		F = aa
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cF + 1
	F = aa
	goto y
bC:
	f9 = m.G35
	if cE != f9 {
		goto bE
	}
	hn = *(*float64)(unsafe.Add(a, uint32(l)+8))
	ga = m.Env.PyFloat_FromDouble(m, base.F64_add(hn, float64(1)))
	a = m.M
	ad = ga
	goto h
bD:
	cG = a5 & 2
	cH = int32(uint32(a5) >> 3)
	if cH == 1 {
		goto bf
	}
	if cH != 2 {
		goto bF
	}
	hl = int64(*(*uint32)(unsafe.Add(a, uint32(l)+16)))
	hm = int64(*(*uint32)(unsafe.Add(a, uint32(l)+12)))
	eL = hl<<30 | hm
	if cG != 0 {
		goto bG
	}
	eM = eL
bH:
	f4 = m.Env.PyLong_FromLongLong(m, eM+1)
	a = m.M
	ad = f4
	goto h
bF:
	f5 = m.G36
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+48))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, l, aa)
	a = m.M
	ad = f8
	goto h
bG:
	eM = 0 - eL
	goto bH
bE:
	gb = m.Env.PyNumber_InPlaceAdd(m, l, aa)
	a = m.M
	ad = gb
	goto h
bj:
	aF = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if aF == 0 {
		e = b
		f = 0
		g = d
		h = 1203
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(ge)+112))
	if cL != 0 {
		k = aF
		cO = -1
		a6 = cL
		goto P
	}
	B = aF
	C = 0
	D = 1203
	goto c
bg:
	cN = 0 - cM
	goto bh
ab:
	N = w
	ae = n
	af = k
	ag = j
	ah = 1207
	ai = d9
	goto g
bI:
	N = E
	ae = 0
	af = k
	ag = j
	ah = dX
	ai = 0
	goto g
p:
	cV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cV {
		goto ac
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cW
	if cW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ac:
	gm = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[177])))
	gn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if cY == 0 {
		goto bJ
	}
	gp = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, c, cX)
	a = m.M
	r = gp
bK:
	if r != 0 {
		goto bL
	}
	e = b
	f = i
	g = d
	h = 1209
	goto a
a7:
	cT = m.T0[a6].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if cT != 0 {
		j = cT
		ao = v
		goto a9
	}
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto p
	}
	gj = m.G22
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = Fn10832(m, cU, gk)
	a = m.M
	if gl != 0 {
		goto bM
	}
	B = k
	C = i
	D = 1203
	goto c
Q:
	*(*int32)(unsafe.Add(a, uint32(a9))) = cS + 1
	ba = a9
	goto R
a8:
	if cP <= v {
		goto p
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k+16+v<<2)))
	cR = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cR {
		ba = a8
		goto R
	}
	a9 = a8
	cS = cR
	goto Q
bM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
bJ:
	gq = m.Env.PyObject_GetAttr(m, c, cX)
	a = m.M
	r = gq
	goto bK
bL:
	gr = m.G31
	if r == gr {
		goto ad
	}
	gs = m.G30
	if r == gs {
		goto ad
	}
	gt = m.G5
	if r != gt {
		goto bN
	}
ad:
	gu = m.G31
	c0 = base.B2i32(r == gu)
bO:
	c1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c1 {
		goto ae
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c2
	if c2 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ae:
	if c0 != 0 {
		goto bP
	}
	c3 = m.G5
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < c4 {
		G = b
		H = i
		I = c3
		goto m
	}
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c5))) = c4 + 1
	G = b
	H = i
	I = c5
	goto m
bN:
	cZ = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= cZ {
		c0 = cZ
		goto bO
	}
	T = r
	U = i
	V = 1209
	goto d
bP:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c6 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c6 + 1
bQ:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c7
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aG = m.Env.PyObject_VectorcallMethod(m, gw, b+64, int32(-2147483647), c7)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c8 {
		goto af
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c9
	if c9 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	if aG == 0 {
		e = b
		f = i
		g = d
		h = 1211
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < da {
		goto ag
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = db
	if db != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ag:
	gx = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[177])))
	gy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(gy)+72))
	if dd == 0 {
		goto bR
	}
	gz = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, c, dc)
	a = m.M
	s = gz
bS:
	if s != 0 {
		goto bT
	}
	e = b
	f = i
	g = d
	h = 1213
	goto a
bR:
	gA = m.Env.PyObject_GetAttr(m, c, dc)
	a = m.M
	s = gA
	goto bS
bT:
	gB = m.G31
	if s == gB {
		goto ah
	}
	gC = m.G30
	if s == gC {
		goto ah
	}
	gD = m.G5
	if s != gD {
		goto bU
	}
ah:
	gE = m.G31
	df = base.B2i32(s == gE)
bV:
	dg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dg {
		goto ai
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dh
	if dh != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ai:
	if df == 0 {
		goto r
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < di {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = di + 1
bW:
	gF = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[168])))
	gG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(gG)+72))
	if dk == 0 {
		goto bX
	}
	gH = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, c, dj)
	a = m.M
	K = gH
bY:
	dl = 0
	dm = 1214
	if K != 0 {
		goto bZ
	}
	O = 0
	P = dl
	Q = i
	R = dm
	S = c
	goto f
bU:
	de = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= de {
		df = de
		goto bV
	}
	T = s
	U = i
	V = 1213
	goto d
r:
	dD = m.G5
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < dE {
		G = b
		H = i
		I = dD
		goto m
	}
	dF = m.G5
	*(*int32)(unsafe.Add(a, uint32(dF))) = dE + 1
	G = b
	H = i
	I = dF
	goto m
bX:
	gI = m.Env.PyObject_GetAttr(m, c, dj)
	a = m.M
	K = gI
	goto bY
bZ:
	gJ = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[162])))
	gK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	do = *(*int32)(unsafe.Add(a, uint32(gK)+72))
	if do == 0 {
		goto b0
	}
	gL = m.T0[do].(func(*base.Module, int32, int32) int32)(m, c, dn)
	a = m.M
	ab = gL
b1:
	if ab != 0 {
		goto b2
	}
	O = K
	P = dl
	Q = i
	R = dm
	S = c
	goto f
b0:
	gM = m.Env.PyObject_GetAttr(m, c, dn)
	a = m.M
	ab = gM
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aH = m.Env.PyObject_VectorcallMethod(m, gO, b+64, int32(-2147483645), int32(0))
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dp {
		goto aj
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dq
	if dq != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	dr = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dr {
		goto ak
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ds
	if ds != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ak:
	dt = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dt {
		goto al
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = du
	if du != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
al:
	if aH == 0 {
		e = b
		f = i
		g = d
		h = 1214
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dv {
		goto am
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dw
	if dw != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
am:
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dx {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dx + 1
b3:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dy
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aI = m.Env.PyObject_VectorcallMethod(m, gQ, b+64, int32(-2147483647), dy)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dz {
		goto an
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dA
	if dA != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	if aI == 0 {
		e = b
		f = i
		g = d
		h = 1215
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dB {
		goto r
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dC
	if dC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto r
ba:
	dI = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= dI {
		dJ = dI
		goto bb
	}
	B = k
	C = j
	D = 1205
	goto c
bc:
	gY = m.Env.PyObject_GetAttr(m, c, dK)
	a = m.M
	n = gY
	goto bd
be:
	w = m.Env.PyMemoryView_FromObject(m, j)
	a = m.M
	if w == 0 {
		at = n
		au = k
		av = j
		aw = 1207
		goto v
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g0 = m.G20
	if gZ != g0 {
		goto b4
	}
	dM = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dM <= aJ {
		goto ao
	}
	if aJ <= dM>>1 {
		goto ao
	}
	dN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dN {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = dN + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aJ + 1
	g1 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(g1+aJ<<2))) = w
s:
	dR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dR {
		goto ap
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dS
	if dS != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ap:
	dT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dT {
		goto aq
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dU
	if dU != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aq:
	g5 = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[186])))
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(g6)+72))
	if dW == 0 {
		goto b6
	}
	g7 = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, c, dV)
	a = m.M
	E = g7
b7:
	if E != 0 {
		goto b8
	}
	B = k
	C = j
	D = 1208
	goto c
b4:
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	bb = 0
	aK = m.Env.PyObject_VectorcallMethod(m, g4, b+64, int32(-2147483646), bb)
	a = m.M
	if aK == bb {
		d9 = bb
		goto ab
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dP {
		goto s
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dQ
	if dQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto s
ao:
	dO = 0
	g2 = m.Env.PyList_Append(m, n, w)
	a = m.M
	if dO <= g2 {
		goto s
	}
	d9 = dO
	goto ab
b6:
	g8 = m.Env.PyObject_GetAttr(m, c, dV)
	a = m.M
	E = g8
	goto b7
b8:
	dX = 1208
	dY = m.Env.PyObject_Size(m, j)
	a = m.M
	if dY == -1 {
		goto ar
	}
	ac = m.Env.PyLong_FromSsize_t(m, dY)
	a = m.M
	if ac == 0 {
		goto ar
	}
	L = Fn11060(m, E, ac)
	a = m.M
	if L != 0 {
		goto b9
	}
	N = E
	ae = ac
	af = k
	ag = j
	ah = dX
	ai = 0
	goto g
ar:
	goto bI
b9:
	dZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dZ {
		goto as
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d0
	if d0 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
as:
	d1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < d1 {
		goto at
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = d2
	if d2 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
at:
	g9 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[186])))
	ha = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(ha)+76))
	if d4 == 0 {
		goto ca
	}
	hb = m.T0[d4].(func(*base.Module, int32, int32, int32) int32)(m, c, d3, L)
	a = m.M
	d5 = hb
cb:
	d6 = 0
	if d6 <= d5 {
		goto cc
	}
	O = d6
	P = k
	Q = j
	R = 1208
	S = L
	goto f
ca:
	hc = m.Env.PyObject_SetAttr(m, c, d3, L)
	a = m.M
	d5 = hc
	goto cb
cc:
	d7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d7 {
		i = j
		v = ao
		goto o
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d8
	if d8 != 0 {
		i = j
		v = ao
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	i = j
	v = ao
	goto o
a4:
	hg = m.Env.PyObject_SetAttr(m, c, ed, F)
	a = m.M
	ef = hg
	goto a5
a6:
	eh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eh {
		goto au
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ei
	if ei != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
au:
	ej = m.G5
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < ek {
		o = b
		t = ej
		goto b
	}
	el = m.G5
	*(*int32)(unsafe.Add(a, uint32(el))) = ek + 1
	o = b
	t = el
	goto b
}
func Fn11902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eW, b, bh, eX, aI, aJ, bi, aK, bj, aL, eY, eZ, bk, e0, bl, e1 int32
	var bm, aM, e2, ae, e3, e4, e5, af, bn, bo, ag, bp, aN, aO, bq, e6 int32
	var br, e7, bs, g, c, aP, aQ, bt, bu, bv, e8, aR, bw, e9, fa, n int32
	var bx, by, A, fb, bz, bA, bB, fc, fd, fe, ah, bC, bD, bE, ff, fg int32
	var fh, fi, bF, bG, bH, bI, fj, fk, u, fl, bJ, fm, bK, fn, fo, i int32
	var bL, bM, fp, aS, bN, ai, fq, fr, fs, bO, o, ft, aT, aU, aj, fu int32
	var fv, fw, bP, v, bQ, fx, fy, bR, fz, fA, bS, bT, bU, bV, bW, P int32
	var bX, bY, bZ, b0, fB, fC, aV, aW, b1, b2, b3, b4, aX, Q, b5, b6 int32
	var R, b7, b8, b9, ca, ak, aY, cb, cc, fD, cd, fE, ce, fF, fG, l int32
	var fH, fI, fJ, fK, cf, cg, ch, ci, cj, fL, aZ, fM, S, ck, cl, fN int32
	var fO, fP, cm, q, fQ, cn, fR, co, fS, fT, w, cp, cq, cr, cs, ct int32
	var cu, cv, fU, fV, al, cw, cx, cy, cz, T, fW, cA, fX, cB, fY, fZ int32
	var f0, f1, cC, h, f2, cD, f3, cE, f4, f5, f6, f7, cF, cG, f8, a0 int32
	var f9, U, cH, cI, ga, gb, gc, cJ, j, gd, cK, ge, cL, gf, gg, B int32
	var gh, gi, a1, a2, cM, cN, cO, cP, V, C, cQ, cR, cS, am, cT, cU int32
	var cV, cW, cX, cY, cZ, c0, c1, gj, gk, an, c2, c3, c4, c5, c6, gl int32
	var a3, gm, W, c7, c8, gn, gp, gq, c9, D, da, r, a4, gr, db, dc int32
	var a5, dd, X, de, a6, df, dg, dh, di, s, t, a7, dj, gs, a8, gt int32
	var Y, dk, dl, gu, gv, gw, dm, p, gx, dn, gy, do, gz, gA, E, gB int32
	var gC, a9, ba, dp, dq, dr, ds, Z, F, dt, du, dv, ao, dw, dx, dy int32
	var dz, dA, dB, dC, dD, gD, dE, gE, dF, dG, dH, ap, dI, dJ, dK, dL int32
	var dM, dN, G, aq, ar, gF, gG, as, dO, dP, dQ, dR, dS, dT, bb, gH int32
	var dU, dV, at, dW, dX, dY, dZ, d0, d1, au, d2, d3, d4, av, d5, d6 int32
	var d7, aw, d8, d9, ax, ay, az, aA, aB, aC, ea, eb, k, gI, ec, gJ int32
	var ed, gK, gL, H, gM, gN, bc, bd, ee, ef, eg, eh, aa, I, ei, ej int32
	var ek, aD, el, em, en, eo, ep, eq, er, es, gO, et, gP, eu, ev, ew int32
	var ex, be, ey, ez, eA, eB, eC, eD, eE, ab, ac, J, eF, eG, K, L int32
	var N, eH, eI, x, y, eJ, eK, eL, eM, eN, e, d, f, eO, gQ, bf int32
	var bg, aE, aF, eP, z, O, eQ, eR, aG, eS, eT, aH, eU, eV, ad int32
	var gR int64
	_, _, _, _ = e5, fb, fe, gG
	eW = m.G0
	b = eW - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bh = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eX
	gR = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gR
	if l3 == 0 {
		goto G
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI < 0 {
		goto j
	}
	if aI == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto aE
	default:
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 43792
	fb = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aG
	}
	bz = A + 6181
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	if l2 < 1 {
		goto aI
	}
	bA = 2
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bA
	if l2 < 1 {
		goto aK
	}
	bB = A + 30144
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bB
	fc = m.G10
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_Format(m, fd, A+122397, b)
	a = m.M
b:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ah == 0 {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bC {
		goto k
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bD
	if bD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
k:
	bE = m.G1
	Fn11698(m, bE+43773, 275, bE+1643)
	a = m.M
	ad = 0
c:
	m.G0 = b + 112
	return ad
d:
	eQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eQ {
		goto J
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eR
	if eR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
J:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aG == 0 {
		goto l
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eS {
		goto l
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eT
	if eT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
l:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aH == 0 {
		ad = z
		goto c
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eU {
		ad = z
		goto c
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eV
	if eV != 0 {
		ad = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	ad = z
	goto c
K:
	if 1073741823 < bf {
		z = aE
		O = aF
		goto d
	}
	eP = bf + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eP
	if eP != 0 {
		z = aE
		O = aF
		goto d
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	z = aE
	O = aF
	goto d
a:
	eO = m.G1
	Fn11698(m, eO+43773, e, eO+1643)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(d)))
	bf = gQ
	bg = d
	aE = 0
	aF = f
	goto K
aM:
	ff = m.G31
	if n == ff {
		goto L
	}
	fg = m.G30
	if n == fg {
		goto L
	}
	fh = m.G5
	if n != fh {
		goto aN
	}
L:
	fi = m.G31
	bG = base.B2i32(n == fi)
aO:
	bH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bH {
		goto M
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bI
	if bI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	if bG == 0 {
		goto aP
	}
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[197])))
	u = Fn11685(m, fk)
	a = m.M
	if u != 0 {
		goto aQ
	}
	e = 277
	d = c
	f = g
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		bu = aQ
		goto aR
	}
	bt = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	bu = bt
aR:
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bv {
		aR = bu
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bv + 1
	e8 = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = e8
aS:
	if 1073741823 < aR {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aR + 1
aT:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bw
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	n = m.Env.PyObject_VectorcallMethod(m, fa, b+96, int32(-2147483647), bw)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto N
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if n != 0 {
		goto aM
	}
	e = 276
	d = c
	f = g
	goto a
G:
	switch l2 + -1 {
	case 0:
		aN = 0
		goto O
	case 1:
		goto aU
	default:
		goto aF
	}
j:
	af = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if af == 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bn {
		goto b
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bo
	if bo != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto b
H:
	aL = 0
	eY = m.G1
	eZ = Fn11866(m, l3, l1+l2<<2, b+96, aL, b+64, l2, aI, eY+43792, aL)
	a = m.M
	if eZ < aL {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bk != 0 {
		aM = bk
		goto aV
	}
	e0 = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < bl {
		goto aW
	}
	e1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e1))) = bl + 1
aW:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bm
	aM = bm
aV:
	if l2 != 0 {
		g = aM
		goto e
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if e2 != 0 {
		g = aM
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + 43792
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae + 122975
	e3 = m.G10
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_Format(m, e4, ae+122397, b+32)
	a = m.M
	goto j
I:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bj {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bj + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	goto H
aE:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bi {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bi + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	goto I
O:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bq {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bq + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	if aN != 0 {
		g = aN
		goto e
	}
	e6 = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < br {
		goto a0
	}
	e7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e7))) = br + 1
a0:
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	g = bs
	goto e
aU:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bp {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bp + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	aN = ag
	goto O
aG:
	bz = A + 7131
	goto aH
aI:
	bA = 1
	goto aJ
aK:
	bB = A + 122975
	goto aL
P:
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
	e = eL
	d = c
	f = eN
	goto a
f:
	if y == 0 {
		e = x
		d = c
		f = g
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eJ {
		e = x
		d = c
		f = g
		goto a
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eK
	if eK != 0 {
		e = x
		d = c
		f = g
		goto a
	}
	eL = x
	eM = y
	eN = g
	goto P
g:
	eH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eH {
		x = K
		y = L
		goto f
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eI
	if eI != 0 {
		x = K
		y = L
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	x = K
	y = L
	goto f
h:
	eF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eF {
		goto Q
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eG
	if eG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Q:
	if i == 0 {
		x = ab
		y = ac
		goto f
	}
	K = ab
	L = ac
	N = i
	goto g
R:
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
	e = eC
	d = c
	f = eE
	goto a
m:
	gI = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[195])))
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(gJ)+72))
	if ed == 0 {
		goto a2
	}
	gK = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, c, ec)
	a = m.M
	H = gK
a3:
	if H == 0 {
		goto a4
	}
	gM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gN = m.G43
	if gM == gN {
		goto a5
	}
	aa = k
	I = 0
	ei = b + 100
	ej = -2147483646
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	ek = 0
	aD = Fn11686(m, aa, ei, ej, ek)
	a = m.M
	if I == ek {
		goto n
	}
	el = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < el {
		goto n
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = em
	if em != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	en = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < en {
		goto S
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eo
	if eo != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
S:
	ep = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ep {
		goto T
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eq
	if eq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
T:
	if aD != 0 {
		goto a7
	}
	e = 289
	d = c
	f = h
	goto a
U:
	ea = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ea {
		e = aA
		d = c
		f = aC
		goto a
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eb
	if eb == 0 {
		eC = aA
		eD = aB
		eE = aC
		goto R
	}
	e = aA
	d = c
	f = aC
	goto a
o:
	if ay == 0 {
		e = ax
		d = c
		f = az
		goto a
	}
	aA = ax
	aB = ay
	aC = az
	goto U
aN:
	bF = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= bF {
		bG = bF
		goto aO
	}
	ax = 276
	ay = n
	az = g
	goto o
aP:
	fD = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[191])))
	fE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(fE)+72))
	if ce == 0 {
		goto a8
	}
	fF = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, c, cd)
	a = m.M
	l = fF
a9:
	if l != 0 {
		goto ba
	}
	e = 279
	d = c
	f = g
	goto a
aQ:
	fl = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[198])))
	fm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(fm)+72))
	if bK == 0 {
		goto bb
	}
	fn = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, u, bJ)
	a = m.M
	i = fn
bc:
	if i != 0 {
		goto bd
	}
	ab = 277
	ac = 0
	J = u
	goto h
bb:
	fo = m.Env.PyObject_GetAttr(m, u, bJ)
	a = m.M
	i = fo
	goto bc
bd:
	bL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bL {
		goto V
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bM
	if bM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
V:
	fp = m.G1
	aS = 0
	bN = 278
	ai = m.Env.PyObject_Repr(m, c)
	a = m.M
	if ai == aS {
		K = bN
		L = aS
		N = i
		goto g
	}
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[199])))
	fr = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	fs = m.G17
	if fr == fs {
		o = ai
		goto be
	}
	bO = Fn11876(m, ai, fq)
	a = m.M
	if bO == 0 {
		K = bN
		L = aS
		N = i
		goto g
	}
	o = bO
be:
	ft = m.G1
	aT = 0
	aU = 278
	aj = m.Env.PyObject_Repr(m, g)
	a = m.M
	if aj == aT {
		ab = aU
		ac = aT
		J = o
		goto h
	}
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[199])))
	fv = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	fw = m.G17
	if fv == fw {
		v = aj
		goto bf
	}
	bP = Fn11876(m, aj, fu)
	a = m.M
	if bP == 0 {
		ab = aU
		ac = aT
		J = o
		goto h
	}
	v = bP
bf:
	bQ = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fy
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	bR = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	fz = *(*int32)(unsafe.Add(a, uint32(o)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bT = 25
	bU = 31
	bV = 2
	bW = 7
	P = Fn11903(m, b+96, 4, fz+fA+26, bS<<(uint(bT)%32)>>(uint(bU)%32)+int32(uint32(bS)>>(uint(bV)%32))&bW|(bR<<(uint(bT)%32)>>(uint(bU)%32)+int32(uint32(bR)>>(uint(bV)%32))&bW))
	a = m.M
	if P == 0 {
		ab = aU
		ac = v
		J = o
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bX {
		goto W
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bY
	if bY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	bZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bZ {
		goto X
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b0
	if b0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
X:
	fB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fC = m.G43
	if fB == fC {
		goto bg
	}
	aX = 0
	Q = i
	b5 = b + 80
	b6 = -2147483647
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	R = Fn11686(m, Q, b5, b6, 0)
	a = m.M
	Fn11661(m, aX)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b7 {
		goto Y
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b8
	if b8 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Y:
	b9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b9 {
		goto Z
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ca
	if ca != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Z:
	ak = 277
	if R == 0 {
		e = ak
		d = c
		f = g
		goto a
	}
	aY = 0
	Fn11732(m, R, aY, aY, aY)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cb {
		e = ak
		d = c
		f = g
		goto a
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cc
	if cc != 0 {
		e = ak
		d = c
		f = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	e = ak
	d = c
	f = g
	goto a
bg:
	aV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < b1 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = b1 + 1
bi:
	b2 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < b2 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = b2 + 1
bj:
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b3 {
		goto aa
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b4
	if b4 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	aX = aW
	Q = aV
	b5 = b + 76
	b6 = 2
	goto bh
a8:
	fG = m.Env.PyObject_GetAttr(m, c, cd)
	a = m.M
	l = fG
	goto a9
ba:
	fH = m.G31
	if l == fH {
		goto ab
	}
	fI = m.G30
	if l == fI {
		goto ab
	}
	fJ = m.G5
	if l != fJ {
		goto bk
	}
ab:
	fK = m.G31
	cg = base.B2i32(l == fK)
bl:
	ch = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ch {
		goto ac
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ci
	if ci != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ac:
	if cg == 0 {
		h = g
		goto ad
	}
	cj = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[193])))
	aZ = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[197])))
	fM = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, fL, aZ, fM)
	a = m.M
	if S == 0 {
		goto bm
	}
	ck = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ck {
		q = S
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ck + 1
	q = S
ae:
	fQ = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[202])))
	fR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	co = *(*int32)(unsafe.Add(a, uint32(fR)+72))
	if co == 0 {
		goto bn
	}
	fS = m.T0[co].(func(*base.Module, int32, int32) int32)(m, q, cn)
	a = m.M
	w = fS
bo:
	if w != 0 {
		goto bp
	}
	aA = 280
	aB = q
	aC = g
	goto U
bk:
	cf = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= cf {
		cg = cf
		goto bl
	}
	ax = 279
	ay = l
	az = g
	goto o
p:
	gd = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[195])))
	ge = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(ge)+72))
	if cL == 0 {
		goto bq
	}
	gf = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, c, cK)
	a = m.M
	B = gf
br:
	if B == 0 {
		goto bs
	}
	gh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gi = m.G43
	if gh == gi {
		goto bt
	}
	V = j
	C = 0
	cQ = b + 100
	cR = -2147483646
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	cS = 0
	am = Fn11686(m, V, cQ, cR, cS)
	a = m.M
	if C == cS {
		goto q
	}
	cT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cT {
		goto q
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cU
	if cU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	cV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cV {
		goto af
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cW
	if cW != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
af:
	cX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cX {
		goto ag
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cY
	if cY != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ag:
	if am != 0 {
		goto bv
	}
	e = 285
	d = c
	f = h
	goto a
bw:
	e = 282
	d = c
	f = T
	goto a
ad:
	f2 = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[192])))
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(f3)+76))
	if cE == 0 {
		goto bx
	}
	f4 = m.G5
	f5 = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, c, cD, f4)
	a = m.M
	cF = f5
by:
	if 0 <= cF {
		goto bz
	}
	e = 283
	d = c
	f = h
	goto a
bm:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto ah
	}
	fN = m.G11
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_GivenExceptionMatches(m, cl, fO)
	a = m.M
	if fP != 0 {
		goto bA
	}
	e = 280
	d = c
	f = g
	goto a
ah:
	cm = Fn11701(m, aZ)
	a = m.M
	if cm != 0 {
		q = cm
		goto ae
	}
	e = 280
	d = c
	f = g
	goto a
bA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
bn:
	fT = m.Env.PyObject_GetAttr(m, q, cn)
	a = m.M
	w = fT
	goto bo
bp:
	cp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cp {
		goto ai
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cq
	if cq != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ai:
	cr = m.Env.PyObject_IsInstance(m, g, w)
	a = m.M
	if cr == -1 {
		K = 280
		L = 0
		N = w
		goto g
	}
	cs = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cs {
		goto aj
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ct
	if ct != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aj:
	if cr == 0 {
		goto bB
	}
	T = g
r:
	fW = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[191])))
	fX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(fX)+76))
	if cB == 0 {
		goto bC
	}
	fY = m.G30
	fZ = m.T0[cB].(func(*base.Module, int32, int32, int32) int32)(m, c, cA, fY)
	a = m.M
	cC = fZ
bD:
	if cC < 0 {
		goto bw
	}
	h = T
	goto ad
bB:
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cu + 1
bE:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cv
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	al = m.Env.PyObject_VectorcallMethod(m, fV, b+96, int32(-2147483647), cv)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cw {
		goto ak
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cx
	if cx != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	if al == 0 {
		e = 281
		d = c
		f = g
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cy {
		T = al
		goto r
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cz
	if cz != 0 {
		T = al
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	T = al
	goto r
bC:
	f0 = m.G30
	f1 = m.Env.PyObject_SetAttr(m, c, cA, f0)
	a = m.M
	cC = f1
	goto bD
bx:
	f6 = m.G5
	f7 = m.Env.PyObject_SetAttr(m, c, cD, f6)
	a = m.M
	cF = f7
	goto by
bz:
	cG = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[193])))
	a0 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[194])))
	f9 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, f8, a0, f9)
	a = m.M
	if U == 0 {
		goto bF
	}
	cH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cH {
		j = U
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cH + 1
	j = U
	goto p
bF:
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		goto al
	}
	ga = m.G11
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_GivenExceptionMatches(m, cI, gb)
	a = m.M
	if gc != 0 {
		goto bG
	}
	e = 285
	d = c
	f = h
	goto a
al:
	cJ = Fn11701(m, a0)
	a = m.M
	if cJ != 0 {
		j = cJ
		goto p
	}
	e = 285
	d = c
	f = h
	goto a
bG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
bq:
	gg = m.Env.PyObject_GetAttr(m, c, cK)
	a = m.M
	B = gg
	goto br
am:
	Fn11877(m, D, b+92, b+88, b+84)
	a = m.M
	dj = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[193])))
	a8 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[204])))
	gt = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, gs, a8, gt)
	a = m.M
	if Y == 0 {
		goto bH
	}
	dk = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dk {
		p = Y
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dk + 1
	p = Y
an:
	gx = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[195])))
	gy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	do = *(*int32)(unsafe.Add(a, uint32(gy)+72))
	if do == 0 {
		goto bI
	}
	gz = m.T0[do].(func(*base.Module, int32, int32) int32)(m, c, dn)
	a = m.M
	E = gz
bJ:
	if E == 0 {
		dU = p
		goto ao
	}
	gB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gC = m.G43
	if gB == gC {
		goto bK
	}
	Z = p
	F = 0
	dt = b + 100
	du = -2147483646
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	dv = 0
	ao = Fn11686(m, Z, dt, du, dv)
	a = m.M
	if F == dv {
		goto s
	}
	dw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dw {
		goto s
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dx
	if dx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	dy = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dy {
		goto ap
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dz
	if dz != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ap:
	dA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dA {
		goto aq
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dB
	if dB != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aq:
	if ao == 0 {
		goto t
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dC {
		goto ar
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dD
	if dD != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ar:
	gD = m.G5
	dE = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < dE {
		goto bM
	}
	gE = m.G5
	*(*int32)(unsafe.Add(a, uint32(gE))) = dE + 1
bM:
	dF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dF {
		goto as
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dG
	if dG != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	dH = *(*int32)(unsafe.Add(a, uint32(D)+92))
	ap = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = a7
	if ap == 0 {
		goto u
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dI {
		goto u
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dJ
	if dJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
u:
	if t == 0 {
		goto v
	}
	dK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dK {
		goto v
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dL
	if dL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	if s == 0 {
		goto w
	}
	dM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dM {
		goto w
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dN
	if dN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	G = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ar == 0 {
		goto at
	}
	gF = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	if gF == G {
		goto at
	}
	gG = m.Env.PyException_SetTraceback(m, ar, G)
	a = m.M
at:
	as = *(*int32)(unsafe.Add(a, uint32(D)+88))
	*(*int32)(unsafe.Add(a, uint32(D)+88)) = ar
	if as == 0 {
		goto x
	}
	dO = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dO {
		goto x
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dP
	if dP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
x:
	if aq == 0 {
		goto y
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dQ {
		goto y
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dR
	if dR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
y:
	if G == 0 {
		goto z
	}
	dS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dS {
		goto z
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dT
	if dT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
z:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bb
	gH = m.G5
	e = 287
	d = gH
	f = h
	goto a
i:
	di = 0
	s = di
	t = di
	a7 = a4
	goto am
bs:
	df = *(*int32)(unsafe.Add(a, uint32(j)))
	if df <= 1073741823 {
		goto bN
	}
	e = 285
	d = c
	f = h
	goto a
bt:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cM {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cM + 1
bO:
	cN = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cN {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cN + 1
bP:
	cO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cO {
		goto au
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cP
	if cP != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
au:
	V = a1
	C = a2
	cQ = b + 96
	cR = 3
	goto bu
bv:
	cZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cZ {
		goto av
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c0
	if c0 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
av:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c1 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c1 + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	an = m.Env.PyObject_VectorcallMethod(m, gk, b+96, int32(-2147483646), int32(0))
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c2 {
		goto aw
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c3
	if c3 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aw:
	if an == 0 {
		goto bR
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c4 {
		goto ax
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c5
	if c5 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ax:
	c6 = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[193])))
	a3 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[204])))
	gm = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, gl, a3, gm)
	a = m.M
	if W == 0 {
		goto bS
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c7 {
		k = W
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = c7 + 1
	k = W
	goto m
bR:
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(D)+92))
	r = *(*int32)(unsafe.Add(a, uint32(da)))
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(da))) = a4
	if r == a4 {
		goto bT
	}
	gr = m.G5
	if r != gr {
		goto bU
	}
bT:
	if r == 0 {
		goto i
	}
	db = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < db {
		goto i
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dc
	if dc != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto i
bS:
	c8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c8 == 0 {
		goto ay
	}
	gn = m.G11
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_GivenExceptionMatches(m, c8, gp)
	a = m.M
	if gq != 0 {
		goto bV
	}
	e = 289
	d = c
	f = h
	goto a
ay:
	c9 = Fn11701(m, a3)
	a = m.M
	if c9 != 0 {
		k = c9
		goto m
	}
	e = 289
	d = c
	f = h
	goto a
bV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bU:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dd {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dd + 1
bW:
	X = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if X != 0 {
		goto bX
	}
	a6 = 0
az:
	s = a6
	t = a5
	a7 = r
	goto am
bX:
	de = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < de {
		a6 = X
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = de + 1
	a6 = X
	goto az
bN:
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dg
	dh = 285
	if dg != 0 {
		e = dh
		d = c
		f = h
		goto a
	}
	eL = dh
	eM = j
	eN = h
	goto P
ao:
	dV = *(*int32)(unsafe.Add(a, uint32(D)+92))
	at = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = a7
	if at == 0 {
		goto A
	}
	dW = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dW {
		goto A
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dX
	if dX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
A:
	if t == 0 {
		goto B
	}
	dY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dY {
		goto B
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dZ
	if dZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	if s == 0 {
		goto C
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d0 {
		goto C
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d1
	if d1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	au = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if au == 0 {
		goto D
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d2 {
		goto D
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d3
	if d3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
D:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d4
	av = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if av == d4 {
		goto E
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d5 {
		goto E
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = d6
	if d6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
E:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d7
	aw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aw == d7 {
		goto F
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d8 {
		goto F
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d9
	if d9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ax = 289
	ay = dU
	az = h
	goto o
t:
	dU = 0
	goto ao
bH:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto bY
	}
	gu = m.G11
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_GivenExceptionMatches(m, dl, gv)
	a = m.M
	if gw == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bY:
	dm = Fn11701(m, a8)
	a = m.M
	if dm == 0 {
		goto t
	}
	p = dm
	goto an
bI:
	gA = m.Env.PyObject_GetAttr(m, c, dn)
	a = m.M
	E = gA
	goto bJ
bK:
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dp {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dp + 1
bZ:
	dq = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dq {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = dq + 1
b0:
	dr = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dr {
		goto aA
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ds
	if ds != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aA:
	Z = a9
	F = ba
	dt = b + 96
	du = 3
	goto bL
a2:
	gL = m.Env.PyObject_GetAttr(m, c, ec)
	a = m.M
	H = gL
	goto a3
a4:
	ez = *(*int32)(unsafe.Add(a, uint32(k)))
	if ez <= 1073741823 {
		goto b1
	}
	e = 289
	d = c
	f = h
	goto a
a5:
	bc = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ee {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = ee + 1
b2:
	ef = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ef {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ef + 1
b3:
	eg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eg {
		goto aB
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eh
	if eh != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aB:
	aa = bc
	I = bd
	ei = b + 96
	ej = 3
	goto a6
a7:
	er = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < er {
		goto aC
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = es
	if es != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aC:
	gO = m.G5
	et = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < et {
		goto b4
	}
	gP = m.G5
	*(*int32)(unsafe.Add(a, uint32(gP))) = et + 1
b4:
	eu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eu {
		goto aD
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ev
	if ev != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	ew = m.G5
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < ex {
		z = ew
		O = h
		goto d
	}
	be = m.G5
	ey = ex + 1
	*(*int32)(unsafe.Add(a, uint32(be))) = ey
	bf = ey
	bg = be
	aE = be
	aF = h
	goto K
b1:
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eA
	eB = 289
	if eA != 0 {
		e = eB
		d = c
		f = h
		goto a
	}
	eC = eB
	eD = k
	eE = h
	goto R
}
func Fn12793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, cG, b, aD, am, an, aE, ao, aF, cH, cI, aG, cJ, aH, cK, aI int32
	var ap, aJ, cL, O, aK, aq, cM, P, cN, cO, cP, Q, aL, aM, R, aN int32
	var ar, as, aO, cQ, aP, cR, aQ, aR, cS, S, aS, r, h, l, aT, aU int32
	var cT, cU, cV, cW, v, cX, aV, aW, aX, cY, cZ, c0, T, aY, aZ, U int32
	var a0, a1, a2, a3, a4, a5, c1, at, c2, z, a6, a7, c3, c4, c5, a8 int32
	var n, c6, c7, au, av, a9, ba, bb, bc, bd, w, A, be, c, bf, bg int32
	var bh, bi, bj, bk, c8, c9, bl, B, da, bm, bn, bo, bp, bq, g, aw int32
	var ax, db, br, x, bs, bt, bu, y, bv, bw, bx, dc, dd, q, de, by int32
	var df, bz, dg, dh, o, bA, bB, di, dj, ay, az, bC, bD, bE, bF, C int32
	var aA, bG, bH, dk, dl, D, bI, bJ, bK, bL, bM, bN, bO, bP, dm, bQ int32
	var dn, s, bR, do, dp, V, bS, bT, bU, bV, bW, bX, i, j, bY, dq int32
	var aB, dr, E, bZ, b0, ds, dt, du, b1, p, dv, b2, dw, b3, dx, dy int32
	var k, b4, b5, dz, dA, W, t, b6, b7, b8, b9, dB, ca, aC, dC, cb int32
	var F, u, G, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, X, cm, cn int32
	var co, cp, cq, Y, Z, aa, ab, cr, cs, H, I, J, K, ct, cu, ac int32
	var ad, ae, af, d, e, f, cv, ag, ah, L, cw, cx, cy, cz, ai, cA int32
	var cB, aj, cC, cD, ak, cE, cF, N int32
	var dD, dE int64
	_, _, _ = cP, cX, c0
	al = 0
	cG = m.G0
	b = cG - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aD = m.G1
	dD = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dE
	if l3 == al {
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto f
	}
	if am == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 82420
	cX = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto X
	}
	aV = v + 6181
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	if l2 < 1 {
		goto Z
	}
	aW = 2
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	if l2 < 1 {
		goto ab
	}
	aX = v + 30144
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX
	cY = m.G10
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, v+122397, b)
	a = m.M
b:
	T = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if T == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aY {
		goto g
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aZ
	if aZ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
g:
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if U == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
h:
	a2 = m.G1
	Fn12714(m, a2+82413, 287, a2+2921)
	a = m.M
	N = 0
c:
	m.G0 = b + 96
	return N
t:
	cw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cw {
		goto u
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cx
	if cx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
u:
	cy = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cy {
		goto v
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cz
	if cz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
v:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ai == 0 {
		goto i
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cA {
		goto i
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cB
	if cB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
i:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aj == 0 {
		goto j
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cC {
		goto j
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cD
	if cD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
j:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ak == 0 {
		N = L
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cE {
		N = L
		goto c
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cF
	if cF != 0 {
		N = L
		goto c
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	N = L
	goto c
a:
	cv = m.G1
	Fn12714(m, cv+82413, f, cv+2921)
	a = m.M
	ag = d
	ah = e
	L = 0
	goto t
w:
	if a4 != 0 {
		i = l
		j = h
		goto d
	}
	a5 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[207])))
	at = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[208])))
	c2 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, c1, at, c2)
	a = m.M
	if z == 0 {
		goto ad
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a6 {
		n = z
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a6 + 1
	n = z
x:
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c7 = m.G43
	if c6 == c7 {
		goto ae
	}
	bd = b + 68
	w = 0
	A = n
	be = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	c = Fn12713(m, A, bd, be)
	a = m.M
	if w == 0 {
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bf {
		goto k
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bg
	if bg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	bh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bh {
		goto y
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bi
	if bi != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
y:
	if c == 0 {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bj {
		goto z
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bk
	if bk != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+87)))
	if c9&8 != 0 {
		g = h
		goto ag
	}
	bl = 303
	B = m.Env.PyMemoryView_FromObject(m, h)
	a = m.M
	if B == 0 {
		d = c
		e = h
		f = bl
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	da = m.G37
	bm = Fn12713(m, da, b+68, -2147483647)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bn {
		goto A
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bo
	if bo != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	if bm == 0 {
		d = c
		e = h
		f = bl
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto B
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	g = bm
ag:
	aw = -6
ah:
	ax = 305
	db = m.G1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(db+585520+aw+6))))
	x = m.Env.PyLong_FromLong(m, br)
	a = m.M
	if x == 0 {
		d = c
		e = g
		f = ax
		goto a
	}
	bs = m.Env.PySequence_Contains(m, c, x)
	a = m.M
	if bs < 0 {
		X = x
		goto C
	}
	bt = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bt {
		goto D
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bu
	if bu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
D:
	if bs != 1 {
		goto E
	}
	y = m.Env.PyLong_FromLong(m, br)
	a = m.M
	if y == 0 {
		d = c
		e = g
		f = ax
		goto a
	}
	bv = m.Env.PySequence_Contains(m, g, y)
	a = m.M
	if bv < 0 {
		X = y
		goto C
	}
	bw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bw {
		goto F
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bx
	if bx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	if bv != 0 {
		goto E
	}
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[209])))
	q = Fn12707(m, dd)
	a = m.M
	if q != 0 {
		goto ai
	}
	d = c
	e = g
	f = 306
	goto a
aj:
	a3 = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= a3 {
		a4 = a3
		goto w
	}
	d = l
	e = h
	f = 300
	goto a
m:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aT + 1
ak:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aU + 1
al:
	cT = m.G31
	if r == cT {
		goto G
	}
	cU = m.G30
	if r == cU {
		goto G
	}
	cV = m.G5
	if r != cV {
		goto aj
	}
G:
	cW = m.G31
	a4 = base.B2i32(r == cW)
	goto w
q:
	switch l2 + -1 {
	case 0:
		ar = al
		goto H
	case 1:
		goto am
	default:
		goto W
	}
f:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Q == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aM
	if aM != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto b
r:
	cH = m.G1
	cI = Fn12760(m, l3, l1+l2<<2, b+64, b+80, l2, am, cH+82420)
	a = m.M
	if cI < 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aG != 0 {
		ap = aG
		goto an
	}
	cJ = m.G30
	aH = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aH {
		goto ao
	}
	cK = m.G30
	*(*int32)(unsafe.Add(a, uint32(cK))) = aH + 1
ao:
	aI = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aI
	ap = aI
an:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aJ != 0 {
		aq = aJ
		goto ap
	}
	cL = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[210])))
	aK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aK {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aK + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	aq = O
ap:
	if l2 != 0 {
		r = ap
		h = aq
		goto m
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cM != 0 {
		r = ap
		h = aq
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 82420
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 122975
	cN = m.G10
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, P+122397, b+32)
	a = m.M
	goto f
s:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aF {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aF + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	goto r
V:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aE {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aE + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	goto s
H:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aO {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aO + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	if ar != 0 {
		aR = ar
		goto au
	}
	cQ = m.G30
	aP = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < aP {
		goto av
	}
	cR = m.G30
	*(*int32)(unsafe.Add(a, uint32(cR))) = aP + 1
av:
	aQ = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	aR = aQ
au:
	cS = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[210])))
	aS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aS {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aS + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	r = aR
	h = S
	goto m
am:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aN {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aN + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	ar = R
	goto H
X:
	aV = v + 7131
	goto Y
Z:
	aW = 1
	goto aa
ab:
	aX = v + 122975
	goto ac
l:
	d = l
	e = h
	f = 301
	goto a
n:
	d = i
	e = j
	f = 308
	goto a
e:
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	d = ac
	e = ae
	f = af
	goto a
o:
	ct = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ct {
		d = H
		e = J
		f = K
		goto a
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cu
	if cu != 0 {
		d = H
		e = J
		f = K
		goto a
	}
	ac = H
	ad = I
	ae = J
	af = K
	goto e
ay:
	H = i
	I = k
	J = j
	K = 308
	goto o
I:
	cr = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cr {
		d = Y
		e = aa
		f = ab
		goto a
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cs
	if cs != 0 {
		d = Y
		e = aa
		f = ab
		goto a
	}
	ac = Y
	ad = Z
	ae = aa
	af = ab
	goto e
az:
	Y = c
	Z = c
	aa = g
	ab = 307
	goto I
aA:
	cp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cp {
		goto J
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cq
	if cq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
J:
	H = i
	I = W
	J = j
	K = 308
	goto o
C:
	cm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cm {
		d = c
		e = g
		f = ax
		goto a
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cn
	co = 305
	if cn == 0 {
		ac = c
		ad = X
		ae = g
		af = co
		goto e
	}
	d = c
	e = g
	f = co
	goto a
d:
	bY = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[207])))
	aB = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[209])))
	dr = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, dq, aB, dr)
	a = m.M
	if E == 0 {
		goto aB
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bZ {
		p = E
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bZ + 1
	p = E
K:
	dv = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[211])))
	dw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(dw)+72))
	if b3 == 0 {
		goto aC
	}
	dx = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, p, b2)
	a = m.M
	k = dx
aD:
	if k != 0 {
		goto aE
	}
	Y = i
	Z = p
	aa = j
	ab = 308
	goto I
ad:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto aF
	}
	c3 = m.G11
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_GivenExceptionMatches(m, a7, c4)
	a = m.M
	if c5 == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	a8 = Fn12720(m, at)
	a = m.M
	if a8 == 0 {
		goto l
	}
	n = a8
	goto x
ae:
	au = *(*int32)(unsafe.Add(a, uint32(n)+8))
	av = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a9 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a9 + 1
aG:
	ba = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ba {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = ba + 1
aH:
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bb {
		goto L
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bc
	if bc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	bd = b + 64
	w = av
	A = au
	be = 2
	goto af
aI:
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bP + 1
aJ:
	dm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bQ = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dn
	s = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[213])))
	if s == 0 {
		goto az
	}
	bR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bR {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bR + 1
aK:
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[214])))
	V = m.Env.PyObject_VectorcallMethod(m, dp, b+64, int32(-2147483646), s)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		goto M
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bT
	if bT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	bU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bU {
		goto N
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bV
	if bV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	if V != 0 {
		goto aL
	}
	d = c
	e = g
	f = 307
	goto a
E:
	bO = aw + 1
	if bO != 0 {
		aw = bO
		goto ah
	}
	goto aI
ai:
	de = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[215])))
	df = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if bz == 0 {
		goto aM
	}
	dg = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, q, by)
	a = m.M
	o = dg
aN:
	if o != 0 {
		goto aO
	}
	H = c
	I = q
	J = g
	K = 306
	goto o
aM:
	dh = m.Env.PyObject_GetAttr(m, q, by)
	a = m.M
	o = dh
	goto aN
aO:
	bA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bA {
		goto O
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bB
	if bB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	di = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dj = m.G43
	if di == dj {
		goto aP
	}
	C = o
	aA = 0
	bG = -2147483647
	bH = b + 68
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dl
	D = Fn12713(m, C, bH, bG)
	a = m.M
	Fn12696(m, aA)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bI {
		goto P
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bJ
	if bJ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
P:
	bK = 306
	if D == 0 {
		d = c
		e = g
		f = bK
		goto a
	}
	Fn12763(m, D, 0)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bL {
		d = c
		e = g
		f = bK
		goto a
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bM
	bN = 306
	if bM == 0 {
		ac = c
		ad = D
		ae = g
		af = bN
		goto e
	}
	d = c
	e = g
	f = bN
	goto a
aP:
	ay = *(*int32)(unsafe.Add(a, uint32(o)+8))
	az = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bC {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bC + 1
aR:
	bD = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bD {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bD + 1
aS:
	bE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bE {
		goto Q
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bF
	if bF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	C = ay
	aA = az
	bG = 2
	bH = b + 64
	goto aQ
aL:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		i = V
		j = g
		goto d
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if bX != 0 {
		i = V
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = V
	j = g
	goto d
aB:
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto aT
	}
	ds = m.G11
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_GivenExceptionMatches(m, b0, dt)
	a = m.M
	if du == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	b1 = Fn12720(m, aB)
	a = m.M
	if b1 == 0 {
		goto n
	}
	p = b1
	goto K
aC:
	dy = m.Env.PyObject_GetAttr(m, p, b2)
	a = m.M
	k = dy
	goto aD
aE:
	b4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b4 {
		goto R
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b5
	if b5 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	dz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dA = m.G43
	if dz != dA {
		goto aU
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)+8))
	t = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b6 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = b6 + 1
aV:
	b7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b7 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b7 + 1
aW:
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b8 {
		goto S
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b9
	if b9 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	dB = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[217])))
	if ca == 0 {
		goto aA
	}
	F = t
	u = ca
	G = W
	cc = 2
	cd = b + 64
aX:
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ce {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ce + 1
aY:
	cf = m.Env.PyObject_Vectorcall(m, G, cd, cc, u)
	a = m.M
	if F == 0 {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cg {
		goto p
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ch
	if ch != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	ci = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ci {
		goto T
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cj
	if cj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	ck = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ck {
		goto U
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cl
	if cl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
U:
	if cf == 0 {
		goto n
	}
	ag = i
	ah = j
	L = cf
	goto t
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	dC = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[217])))
	if cb == aC {
		goto ay
	}
	F = aC
	u = cb
	G = k
	cc = -2147483647
	cd = b + 68
	goto aX
}
func Fn13409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, eU, b, eV, aT, aU, bs, eW, bt, eX, G, aq, eY, eZ, e0, ar int32
	var bu, c, as, e1, bv, e2, bw, e3, at, e4, e5, e6, bx, by, e7, j int32
	var aV, e8, bz, bA, H, e9, bB, bC, bD, d, bE, fa, bF, bG, I, aW int32
	var bH, bI, aX, fb, aY, C, fc, au, aZ, bJ, bK, bL, bM, bN, ab, bO int32
	var bP, bQ, fd, av, bR, bS, bT, bU, aw, bV, bW, bX, bY, ac, fe, a0 int32
	var J, ff, bZ, a1, b0, a2, b1, fg, ax, g, h, fh, b2, fi, b3, fj int32
	var fk, v, b4, fl, a3, fm, ad, b5, b6, fn, fo, fp, a4, fq, fr, b7 int32
	var b8, fs, ft, b9, ca, cb, ae, cc, cd, ce, cf, cg, ch, ci, cj, fu int32
	var a5, fv, af, ck, cl, fw, fx, fy, cm, a6, fz, cn, fA, co, fB, fC int32
	var w, cp, fD, a7, fE, ag, cq, cr, fF, fG, fH, a8, ah, cs, ct, cu int32
	var cv, cw, cx, ay, cy, fI, a9, fJ, ai, cz, cA, fK, fL, fM, cB, ba int32
	var bb, fN, fO, D, fP, cC, fQ, cD, fR, fS, p, cE, cF, bc, fT, fU int32
	var R, fV, cG, fW, cH, fX, fY, K, fZ, f0, az, bd, cI, cJ, cK, cL int32
	var be, aj, cM, cN, f1, f2, ak, cO, cP, cQ, cR, cS, cT, cU, bf, cV int32
	var cW, aA, f3, f4, f5, f6, S, cX, bg, cY, cZ, T, f7, c0, f8, c1 int32
	var f9, ga, c2, c3, c4, c5, bh, bi, c6, U, gb, c7, gc, c8, gd, ge int32
	var c9, aB, da, db, gf, dc, gg, dd, gh, gi, k, de, df, gj, gk, dg int32
	var dh, di, dj, aC, gl, dk, gm, bj, aD, aE, aF, dl, i, aG, al, q int32
	var x, gn, gp, dm, gq, bk, dn, bl, do, bm, dp, aH, bn, dq, gr, gs int32
	var gt, dr, ds, bo, dt, l, aI, du, dv, dw, gu, gv, am, dx, dy, dz int32
	var dA, dB, bp, dC, V, an, dD, aJ, dE, dF, dG, dH, dI, dJ, gw, dK int32
	var gx, dL, gy, gz, gA, dM, gB, gC, gD, gE, W, dN, dO, gF, dP, dQ int32
	var dR, dS, dT, r, s, t, dU, dV, e, f, L, N, O, aK, dW, dX int32
	var n, y, X, dY, aL, dZ, d0, d1, aM, d2, d3, d4, d5, d6, d7, z int32
	var Y, Z, aa, gG, d8, gH, gI, gJ, d9, gK, gL, gM, gN, o, ea, eb int32
	var ec, ed, gO, gP, gQ, gR, gS, bq, ee, ef, gT, aN, P, eg, aO, eh int32
	var ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, aP, ew int32
	var ex, ey, ez, eA, eB, eC, eD, eE, eF, E, F, eG, eH, eI, eJ, Q int32
	var aQ, eK, eL, aR, eM, eN, eO, A, B, u, eP, eQ, aS, eR, eS, eT int32
	var ao, ap int32
	var gU int64
	_, _ = e0, e6
	br = 0
	eU = m.G0
	b = eU - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = br
	eV = m.G1
	gU = *(*int64)(unsafe.Add(a, uint32(eV)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gU
	if l3 == br {
		goto K
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aT < 0 {
		goto c
	}
	if aT == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto aB
	default:
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = at + 55577
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at + 122975
	e4 = m.G10
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_Format(m, e5, at+122397, b)
	a = m.M
c:
	eT = m.G1
	Fn13203(m, eT+55545, 495, eT+2479)
	a = m.M
	ao = 0
	ap = b
h:
	m.G0 = ap + 96
	return ao
M:
	aV = 0
	if j == aV {
		Q = aV
		goto d
	}
	e8 = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[219])))
	H = m.Env.X_PyType_Lookup(m, bz, bA)
	a = m.M
	if H == 0 {
		goto aD
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(e9)+136))
	if bB != 0 {
		goto aE
	}
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bC {
		d = H
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bC + 1
	d = H
N:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bE
	fa = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[220])))
	I = m.Env.X_PyType_Lookup(m, bF, bG)
	a = m.M
	if I == bE {
		goto aF
	}
	aW = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(aW)+136))
	if bH != 0 {
		goto aG
	}
	bI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bI {
		aY = aW
		C = I
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bI + 1
	aY = aW
	C = I
O:
	fc = m.G43
	if aY == fc {
		goto aH
	}
	bN = 0
	ab = C
	bO = b + 68
	bP = -2147483648
aI:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bN
	fd = Fn13193(m, ab, bO, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fd
	av = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if av == bQ {
		goto k
	}
	bR = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bR {
		goto k
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = bS
	if bS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bT {
		goto P
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bU
	if bU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
P:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aw == 0 {
		goto l
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bV {
		goto Q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bW
	if bW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bX {
		goto R
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bY
	if bY != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	ac = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	a0 = fe
aJ:
	J = *(*int32)(unsafe.Add(a, uint32(a0)))
	if J == 0 {
		goto aK
	}
	ff = m.G5
	if J != ff {
		goto aL
	}
aK:
	bZ = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if bZ != 0 {
		a0 = bZ
		goto aJ
	}
	a1 = 0
	ax = a1
	g = a1
	h = a1
aM:
	fh = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[221])))
	fi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(fi)+72))
	if b3 == 0 {
		goto aN
	}
	fj = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, c, b2)
	a = m.M
	v = fj
aO:
	if v != 0 {
		goto aP
	}
	e = 0
	f = 520
a:
	L = e
	N = 0
	O = f
m:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aK == 0 {
		n = L
		y = N
		X = O
		goto e
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dW {
		n = L
		y = N
		X = O
		goto e
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dX
	if dX != 0 {
		n = L
		y = N
		X = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	n = L
	y = N
	X = O
e:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dY
	aL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aL == dY {
		goto n
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dZ {
		goto n
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d0
	if d0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
n:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d1
	aM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aM == d1 {
		goto o
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d2 {
		goto o
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d3
	if d3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
o:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d4
	if y == d4 {
		goto p
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d5 {
		goto p
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d6
	if d6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	d7 = m.G1
	Fn13203(m, d7+55545, X, d7+2479)
	a = m.M
	Fn13334(m, ac, b+92, b+88, b+84)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if aa == 0 {
		P = z
		goto q
	}
	gG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(gG)+64))
	if d8 != 0 {
		goto aQ
	}
	gH = m.Env.PyObject_Call(m, d, aa, int32(0))
	a = m.M
	o = gH
S:
	ea = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ea {
		goto T
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eb
	if eb != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	ec = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ec {
		goto U
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ed
	if ed != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
U:
	if o == 0 {
		P = z
		goto q
	}
	gO = m.G31
	if o == gO {
		goto V
	}
	gP = m.G30
	if o == gP {
		goto V
	}
	gQ = m.G5
	if o != gQ {
		goto aR
	}
V:
	gR = m.G31
	bq = base.B2i32(o == gR)
aS:
	ee = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ee {
		goto W
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ef
	if ef != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	if bq < 0 {
		P = z
		goto q
	}
	if bq != 0 {
		goto aT
	}
	gT = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn13227(m, gT, z, Y, Z)
	a = m.M
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	P = aN
q:
	eg = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	aO = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ax
	if aO == 0 {
		goto r
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eh {
		goto r
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ei
	if ei != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
r:
	if g == 0 {
		goto s
	}
	ej = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ej {
		goto s
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ek
	if ek != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if h == 0 {
		E = n
		F = P
		goto i
	}
	el = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < el {
		E = n
		F = P
		goto i
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = em
	if em != 0 {
		E = n
		F = P
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	E = n
	F = P
i:
	if F == 0 {
		Q = E
		goto d
	}
	eG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eG {
		Q = E
		goto d
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eH
	if eH != 0 {
		Q = E
		goto d
	}
	eI = E
	eJ = F
aU:
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
	Q = eI
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aQ == 0 {
		goto t
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eK {
		goto t
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eL
	if eL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
t:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aR == 0 {
		goto u
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eM {
		goto u
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eN
	if eN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
u:
	eO = m.G1
	Fn13203(m, eO+55545, 519, eO+2479)
	a = m.M
	A = Q
	B = 0
	u = b
f:
	if A == 0 {
		goto v
	}
	eP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eP {
		goto v
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eQ
	if eQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	aS = *(*int32)(unsafe.Add(a, uint32(u)+60))
	if aS == 0 {
		ao = B
		ap = u
		goto h
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eR {
		ao = B
		ap = u
		goto h
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eS
	if eS != 0 {
		ao = B
		ap = u
		goto h
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	ao = B
	ap = u
	goto h
aV:
	e7 = m.Env.PyObject_GetAttr(m, c, bv)
	a = m.M
	j = e7
	goto M
aW:
	if G == 0 {
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bx {
		goto c
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = by
	if by != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
w:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	e1 = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[222])))
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(e2)+72))
	if bw == as {
		goto aV
	}
	e3 = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, c, bv)
	a = m.M
	j = e3
	goto M
K:
	if l2 != 1 {
		goto aC
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bu {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bu + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	c = ar
	goto w
L:
	eW = m.G1
	bt = 0
	eX = Fn13324(m, l3, l1+l2<<2, b+64, b+60, l2, aT, eW+55577, bt)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if eX < bt {
		goto aW
	}
	if l2 != 0 {
		c = G
		goto w
	}
	if G != 0 {
		c = G
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq + 55577
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq + 122975
	eY = m.G10
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_Format(m, eZ, aq+122397, b+32)
	a = m.M
	goto c
aB:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bs {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bs + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	goto L
b:
	dU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dU {
		e = r
		f = t
		goto a
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dV
	if dV != 0 {
		e = r
		f = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	e = r
	f = t
	goto a
X:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dT
	r = dT
	s = dR
	t = dS
	goto b
Y:
	cc = 0
	cd = Fn13350(m, v, ae)
	a = m.M
	if cc <= cd {
		goto aZ
	}
	r = cc
	s = v
	t = 520
	goto b
g:
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b9 {
		Q = aV
		goto d
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ca
	cb = 0
	if ca != 0 {
		Q = cb
		goto d
	}
	eI = cb
	eJ = j
	goto aU
aD:
	fs = m.G4
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	m.Env.PyErr_SetObject(m, ft, bA)
	a = m.M
	goto g
aE:
	bD = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, H, j, bz)
	a = m.M
	if bD == 0 {
		goto g
	}
	d = bD
	goto N
l:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b7 {
		goto g
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b8
	if b8 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto g
aF:
	fq = m.G4
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	m.Env.PyErr_SetObject(m, fr, bG)
	a = m.M
	goto l
aG:
	aX = m.T0[bH].(func(*base.Module, int32, int32, int32) int32)(m, I, j, bF)
	a = m.M
	if aX == 0 {
		goto l
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	aY = fb
	C = aX
	goto O
aH:
	au = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	aZ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bJ {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bJ + 1
a0:
	bK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bK {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bK + 1
a1:
	bL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bL {
		goto Z
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bM
	if bM != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Z:
	bN = au
	ab = aZ
	bO = b + 64
	bP = 1
	goto aI
aL:
	b0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = b0 + 1
a2:
	a2 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < b1 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = b1 + 1
a3:
	fg = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	ax = J
	g = a2
	h = fg
	goto aM
aN:
	fk = m.Env.PyObject_GetAttr(m, c, b2)
	a = m.M
	v = fk
	goto aO
aP:
	b4 = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[223])))
	a3 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[224])))
	fm = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fl, a3, fm)
	a = m.M
	if ad == 0 {
		goto a4
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b5 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = b5 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	ae = ad
	goto Y
a4:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto aa
	}
	fn = m.G11
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_GivenExceptionMatches(m, b6, fo)
	a = m.M
	if fp != 0 {
		goto a6
	}
	dR = v
	dS = 520
	goto X
aa:
	a4 = Fn13206(m, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a4
	if a4 != 0 {
		ae = a4
		goto Y
	}
	r = 0
	s = v
	t = 520
	goto b
a6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
aZ:
	ce = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ce {
		goto ab
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cf
	if cf != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ab:
	cg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cg {
		goto ac
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ch
	if ch != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ac:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ci
	if cd == ci {
		goto a7
	}
	cj = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[223])))
	a5 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[225])))
	fv = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fu, a5, fv)
	a = m.M
	if af == 0 {
		goto a8
	}
	ck = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ck {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ck + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af
	U = af
ba:
	gb = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[221])))
	gc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(gc)+76))
	if c8 == 0 {
		goto bb
	}
	gd = m.T0[c8].(func(*base.Module, int32, int32, int32) int32)(m, c, c7, U)
	a = m.M
	c9 = gd
bc:
	aB = 0
	if aB <= c9 {
		goto bd
	}
	e = aB
	f = 521
	goto a
x:
	dD = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	aJ = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = ax
	if aJ == 0 {
		goto y
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dE {
		goto y
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dF
	if dF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
y:
	if g == 0 {
		goto z
	}
	dG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dG {
		goto z
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dH
	if dH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	if h == 0 {
		goto A
	}
	dI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dI {
		goto A
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dJ
	if dJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	gw = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[226])))
	gx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(gx)+64))
	if dL != 0 {
		goto be
	}
	gy = m.Env.PyObject_Call(m, d, dK, int32(0))
	a = m.M
	W = gy
ad:
	dN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dN {
		goto ae
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dO
	if dO != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	if W != 0 {
		goto bf
	}
	gF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	E = V
	F = gF
	goto i
af:
	*(*int32)(unsafe.Add(a, uint32(bp))) = dC + 1
	V = dB
	an = bp
	goto x
a7:
	fz = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[221])))
	fA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = *(*int32)(unsafe.Add(a, uint32(fA)+72))
	if co == 0 {
		goto bg
	}
	fB = m.T0[co].(func(*base.Module, int32, int32) int32)(m, c, cn)
	a = m.M
	w = fB
bh:
	if w != 0 {
		goto bi
	}
	e = 0
	f = 527
	goto a
a8:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto ag
	}
	fw = m.G11
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_GivenExceptionMatches(m, cl, fx)
	a = m.M
	if fy != 0 {
		goto bj
	}
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cm
	e = cm
	f = 521
	goto a
ag:
	a6 = Fn13206(m, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a6
	if a6 != 0 {
		U = a6
		goto ba
	}
	e = 0
	f = 521
	goto a
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bg:
	fC = m.Env.PyObject_GetAttr(m, c, cn)
	a = m.M
	w = fC
	goto bh
bi:
	cp = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[223])))
	a7 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[227])))
	fE = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fD, a7, fE)
	a = m.M
	if ag == 0 {
		goto bk
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cq {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cq + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag
	ah = ag
bm:
	cs = 0
	ct = Fn13350(m, w, ah)
	a = m.M
	if cs <= ct {
		goto bn
	}
	r = cs
	s = w
	t = 527
	goto b
bk:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto ah
	}
	fF = m.G11
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_GivenExceptionMatches(m, cr, fG)
	a = m.M
	if fH != 0 {
		goto bo
	}
	dR = w
	dS = 527
	goto X
ah:
	a8 = Fn13206(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a8
	if a8 != 0 {
		ah = a8
		goto bm
	}
	r = 0
	s = w
	t = 527
	goto b
bo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
bn:
	cu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cu {
		goto ai
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cv
	if cv != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ai:
	cw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cw {
		goto aj
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cx
	if cx != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aj:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	if ct == ay {
		goto bp
	}
	cy = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[223])))
	a9 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[228])))
	fJ = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, fI, a9, fJ)
	a = m.M
	if ai == 0 {
		goto bq
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cz {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cz + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	T = ai
bs:
	f7 = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[221])))
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(f8)+76))
	if c1 == 0 {
		goto bt
	}
	f9 = m.T0[c1].(func(*base.Module, int32, int32, int32) int32)(m, c, c0, T)
	a = m.M
	c2 = f9
bu:
	c3 = 0
	if c3 <= c2 {
		goto bv
	}
	e = c3
	f = 528
	goto a
bp:
	bb = 531
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[229])))
	D = Fn13192(m, fO)
	a = m.M
	if D == 0 {
		e = ay
		f = bb
		goto a
	}
	fP = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[230])))
	fQ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(fQ)+72))
	if cD == 0 {
		goto bw
	}
	fR = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, D, cC)
	a = m.M
	p = fR
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	if p == 0 {
		L = ay
		N = D
		O = bb
		goto m
	}
	cE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cE {
		goto ak
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cF
	if cF != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[231])))
	R = Fn13193(m, fU, b+68, -2147483647)
	a = m.M
	if R != 0 {
		goto by
	}
	n = bc
	y = 0
	X = 532
	goto e
bq:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto al
	}
	fK = m.G11
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_GivenExceptionMatches(m, cA, fL)
	a = m.M
	if fM != 0 {
		goto bz
	}
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cB
	e = cB
	f = 528
	goto a
al:
	ba = Fn13206(m, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ba
	if ba != 0 {
		T = ba
		goto bs
	}
	e = 0
	f = 528
	goto a
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
bw:
	fS = m.Env.PyObject_GetAttr(m, D, cC)
	a = m.M
	p = fS
	goto bx
by:
	fV = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[221])))
	fW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if cH == 0 {
		goto bA
	}
	fX = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, c, cG)
	a = m.M
	K = fX
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	if K != 0 {
		goto bC
	}
	n = bc
	y = R
	X = 533
	goto e
bA:
	fY = m.Env.PyObject_GetAttr(m, c, cG)
	a = m.M
	K = fY
	goto bB
bC:
	fZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f0 = m.G43
	if fZ == f0 {
		goto bD
	}
	be = 0
	aj = p
	cM = -2147483645
	cN = b + 64 | 4
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	ak = Fn13193(m, aj, cN, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	Fn13174(m, be)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cO {
		goto am
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cP
	if cP != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
am:
	cQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cQ {
		goto an
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cR
	if cR != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
an:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cT {
		goto ao
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cU
	if cU != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ao:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bf
	if ak == bf {
		L = cS
		N = bf
		O = bb
		goto m
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cV {
		goto ap
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cW
	if cW != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ap:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f4
	f5 = m.G6
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	S = Fn13193(m, f6, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	cX = 534
	if S == aA {
		e = aA
		f = cX
		goto a
	}
	bg = 0
	Fn13237(m, S, bg, bg)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cY {
		goto aq
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cZ
	if cZ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	e = bg
	f = cX
	goto a
bD:
	az = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cI {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cI + 1
bF:
	cJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cJ {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cJ + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = az
	cK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cK {
		goto ar
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cL
	if cL != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ar:
	be = bd
	aj = az
	cM = 4
	cN = b + 64
	goto bE
bt:
	ga = m.Env.PyObject_SetAttr(m, c, c0, T)
	a = m.M
	c2 = ga
	goto bu
bv:
	c4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c4 {
		goto as
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c5
	if c5 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
as:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh
	bi = m.G31
	c6 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if c6 < 1073741824 {
		dB = bh
		bp = bi
		dC = c6
		goto af
	}
	V = bh
	an = bi
	goto x
bb:
	ge = m.Env.PyObject_SetAttr(m, c, c7, U)
	a = m.M
	c9 = ge
	goto bc
bd:
	da = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < da {
		goto at
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = db
	if db != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
at:
	gf = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[234])))
	gg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(gg)+72))
	if dd == 0 {
		goto bH
	}
	gh = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, c, dc)
	a = m.M
	k = gh
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	de = 522
	if k == 0 {
		e = aB
		f = de
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gj = m.G20
	if df == gj {
		goto bJ
	}
	gk = m.G21
	if df != gk {
		goto bK
	}
bJ:
	dg = *(*int32)(unsafe.Add(a, uint32(k)))
	if dg <= 1073741823 {
		goto bL
	}
	i = k
	aG = 0
	al = 0
B:
	q = 0
	x = aG
C:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if al != 0 {
		goto bM
	}
	gn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gp = m.G20
	dm = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if gn != gp {
		goto bN
	}
	if dm <= x {
		goto j
	}
	gq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(gq+x<<2)))
	dn = *(*int32)(unsafe.Add(a, uint32(bk)))
	if dn < 1073741824 {
		bm = bk
		dp = dn
		goto au
	}
	aH = bk
av:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aH
	l = aH
	aI = x + 1
bO:
	if q == 0 {
		goto D
	}
	du = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < du {
		goto D
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dv
	if dv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	dw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dw {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dw + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	am = m.Env.PyObject_VectorcallMethod(m, gv, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	dx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dx {
		goto aw
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dy
	if dy != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aw:
	if am != 0 {
		goto bQ
	}
	r = l
	s = i
	t = 523
	goto b
bH:
	gi = m.Env.PyObject_GetAttr(m, c, dc)
	a = m.M
	k = gi
	goto bI
ax:
	if 1073741823 < bj {
		i = aD
		aG = aE
		al = aF
		goto B
	}
	dl = bj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dl
	if dl != 0 {
		i = aD
		aG = aE
		al = aF
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	i = aD
	aG = aE
	al = aF
	goto B
bK:
	dj = 0
	aC = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if aC == dj {
		L = aB
		N = dj
		O = de
		goto m
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(gl)+112))
	if dk != 0 {
		goto bR
	}
	r = 0
	s = aC
	t = 522
	goto b
bL:
	dh = dg + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = dh
	di = 0
	bj = dh
	aD = k
	aE = di
	aF = di
	goto ax
bR:
	gm = *(*int32)(unsafe.Add(a, uint32(k)))
	bj = gm
	aD = aC
	aE = -1
	aF = dk
	goto ax
j:
	dr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dr {
		goto ay
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ds
	if ds != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ay:
	bo = m.G30
	dt = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741824 <= dt {
		V = q
		an = bo
		goto x
	}
	dB = q
	bp = bo
	dC = dt
	goto af
bM:
	bn = m.T0[al].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bn
	if bn != 0 {
		l = bn
		aI = x
		goto bO
	}
	dq = m.Env.PyErr_Occurred(m)
	a = m.M
	if dq == 0 {
		goto j
	}
	gr = m.G22
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = Fn13226(m, dq, gs)
	a = m.M
	if gt != 0 {
		goto bS
	}
	r = q
	s = i
	t = 522
	goto b
au:
	*(*int32)(unsafe.Add(a, uint32(bm))) = dp + 1
	aH = bm
	goto av
bN:
	if dm <= x {
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(i+16+x<<2)))
	do = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < do {
		aH = bl
		goto av
	}
	bm = bl
	dp = do
	goto au
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
bQ:
	dz = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dz {
		q = l
		x = aI
		goto C
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dA
	if dA != 0 {
		q = l
		x = aI
		goto C
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	q = l
	x = aI
	goto C
be:
	gz = m.G1
	gA = m.Env.Py_EnterRecursiveCall(m, gz+19140)
	a = m.M
	if gA != 0 {
		goto az
	}
	dM = m.T0[dL].(func(*base.Module, int32, int32, int32) int32)(m, d, dK, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dM != 0 {
		W = dM
		goto ad
	}
	gB = m.Env.PyErr_Occurred(m)
	a = m.M
	if gB != 0 {
		goto az
	}
	gC = m.G1
	gD = m.G12
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	m.Env.PyErr_SetString(m, gE, gC+55227)
	a = m.M
az:
	W = 0
	goto ad
bf:
	dP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dP {
		A = V
		B = an
		u = b
		goto f
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dQ
	if dQ != 0 {
		A = V
		B = an
		u = b
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	A = V
	B = an
	u = b
	goto f
aT:
	if z == 0 {
		goto E
	}
	en = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < en {
		goto E
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eo
	if eo != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ep
	if Y == ep {
		goto F
	}
	eq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eq {
		goto F
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = er
	if er != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
F:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = es
	if Z == es {
		goto G
	}
	et = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < et {
		goto G
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eu
	if eu != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
G:
	ev = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ax
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ew
	if aP == ew {
		goto H
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ex {
		goto H
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ey
	if ey != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
H:
	if g == 0 {
		goto I
	}
	ez = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ez {
		goto I
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eA
	if eA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	if h == 0 {
		goto J
	}
	eB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eB {
		goto J
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eC
	if eC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	eD = m.G5
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < eE {
		A = n
		B = eD
		u = b
		goto f
	}
	eF = m.G5
	*(*int32)(unsafe.Add(a, uint32(eF))) = eE + 1
	A = n
	B = eF
	u = b
	goto f
aQ:
	gI = m.G1
	gJ = m.Env.Py_EnterRecursiveCall(m, gI+19140)
	a = m.M
	if gJ != 0 {
		goto aA
	}
	d9 = m.T0[d8].(func(*base.Module, int32, int32, int32) int32)(m, d, aa, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if d9 != 0 {
		o = d9
		goto S
	}
	gK = m.Env.PyErr_Occurred(m)
	a = m.M
	if gK != 0 {
		goto aA
	}
	gL = m.G1
	gM = m.G12
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	m.Env.PyErr_SetString(m, gN, gL+55227)
	a = m.M
aA:
	o = 0
	goto S
aR:
	gS = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	bq = gS
	goto aS
}
