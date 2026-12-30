//go:build !arm64 && !amd64

package p56

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p55"
	"unsafe"
)

func Fn1186(m *base.Module, l0 int32) int32 {
	a := m.M
	var eg, b, eh, bc, ei, ej, ek, bd, be, al, aE, bf, bg, bh, bi, bj int32
	var bk, aF, el, em, en, eo, aG, bl, aH, bm, ep, bn, aI, eq, bo, er int32
	var bp, bq, br, bs, bt, bu, bv, aJ, s, ab, bw, bx, aK, es, et, Q int32
	var am, y, eu, ev, by, bz, ew, bA, bB, aL, ac, ex, ey, aM, an, aN int32
	var aO, ao, ap, aP, aq, aQ, aR, ez, eA, bC, bD, ar, eB, as, bE, bF int32
	var eC, bG, bH, eD, bI, bJ, eE, bK, bL, bM, aS, eF, eG, eH, bN, eI int32
	var bO, ad, bP, bQ, bR, bS, eJ, eK, aT, eL, eM, eN, bT, bU, bV, bW int32
	var bX, bY, bZ, eO, eP, eQ, eR, eS, aU, eT, eU, eV, eW, aV, eX, eY int32
	var b0, eZ, e0, e1, e2, e3, e4, e5, b1, e6, b2, e7, z, b3, e8, b4 int32
	var R, b5, e9, fa, fb, b6, b7, b8, b9, ca, cb, fc, t, cc, cd, at int32
	var ce, S, cf, fd, fe, ff, cg, ch, T, ci, fg, fh, fi, cj, ck, cl int32
	var cm, cn, fj, co, fk, A, cp, fl, cq, U, cr, fm, fn, fo, cs, ct int32
	var cu, cv, cw, fp, cx, fq, B, cy, fr, cz, V, cA, fs, ft, fu, cB int32
	var cC, cD, cE, cF, fv, cG, fw, C, cH, fx, fy, W, cI, cJ, fz, fA int32
	var fB, cK, cL, cM, cN, cO, fC, ae, fD, D, cP, fE, cQ, X, cR, fF int32
	var fG, fH, cS, cT, cU, cV, cW, fI, fJ, af, fK, fL, Y, cX, cY, au int32
	var cZ, fM, fN, fO, c0, c1, fP, fQ, Z, c2, q, c3, c4, c5, f, aW int32
	var c6, c7, g, ag, aX, c8, fR, fS, e, aY, c9, fT, fU, da, db, aZ int32
	var p, dc, r, dd, de, fV, fW, fX, df, dg, fY, fZ, f0, dh, di, f1 int32
	var f2, f3, dj, dk, f4, f5, f6, dl, ah, f7, f8, f9, ga, u, gb, gc int32
	var ai, gd, ge, gf, dm, gg, gh, dn, do, dp, dq, v, dr, a0, ds, gi int32
	var gj, gk, aj, gl, gm, gn, gp, w, gq, ak, gr, gs, gt, dt, gu, gv int32
	var du, dv, dw, dx, gw, gx, x, dy, gy, dz, dA, dB, dC, gz, gA, gB int32
	var dD, dE, dF, dG, dH, dI, dJ, dK, aa, dL, dM, gC, gD, gE, dN, dO int32
	var dP, dQ, dR, a1, E, F, G, H, a2, I, J, a3, a4, a5, av, i int32
	var j, h, k, l, n, o, dS, dT, aw, ax, ay, az, aA, aB, dU, dV int32
	var K, L, N, O, P, dW, dX, dY, dZ, d0, d1, aC, d2, d3, d4, a6 int32
	var a7, d5, d6, gF, gG, gH, a8, a9, d7, d8, d9, ea, c, d, gI, eb int32
	var gJ, gK, ba, ec, aD, gL, ed, ee, gM, gN, gO, gP, gQ, gR, ef, bb int32
	var gS int64
	_, _, _, _, _ = ep, gb, gc, gq, gy
	eg = m.G0
	b = eg - 256
	m.G0 = b
	eh = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[0])))
	if bc == 0 {
		goto W
	}
	if bc != l0 {
		goto X
	}
	bb = 0
o:
	m.G0 = b + 256
	return bb
W:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bd {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bd + 1
Y:
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[0]))) = l0
	al = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[1]))) = al
	aE = 0
	if al != 0 {
		goto Z
	}
	c = aE
	d = 1
a:
	gI = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[0])))
	if eb == 0 {
		goto aa
	}
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[1])))
	if c^1|base.B2i32(gK == 0) != 0 {
		aD = eb
		goto ab
	}
	ba = m.G1
	Fn1203(m, ba+62042, d, ba+3265)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[0])))
	if ec == 0 {
		goto d
	}
	aD = ec
ab:
	gL = m.G1
	*(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[0]))) = 0
	ed = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ed {
		goto d
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ee
	if ee != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
d:
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[0])))
	if gR != 0 {
		goto ac
	}
	ef = -1
ad:
	bb = ef
	goto o
X:
	ei = m.G1
	ej = m.G6
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	m.Env.PyErr_SetString(m, ek, ei+93765)
	a = m.M
	bb = -1
	goto o
Z:
	bf = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bf {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bf + 1
ae:
	bg = m.G1
	bh = m.Env.PyImport_AddModuleRef(m, bg+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[2]))) = bh
	if bh == 0 {
		c = aE
		d = 1
		goto a
	}
	bi = m.G1
	bj = m.Env.PyImport_AddModuleRef(m, bi+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[3]))) = bj
	if bj == 0 {
		c = aE
		d = 1
		goto a
	}
	bk = 0
	aF = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[0])))
	em = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[2])))
	en = m.Env.PyObject_SetAttrString(m, el, aF+76223, em)
	a = m.M
	if !(bk <= en) {
		c = bk
		d = 1
		goto a
	}
	eo = m.G7
	aG = *(*int32)(unsafe.Add(a, uint32(eo)))
	if aG&-65536 == 51314688 {
		goto af
	}
	bl = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(aG) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(aG)>>(uint(bl)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aH + 62047
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aH + 49329
	bm = b + 48
	ep = m.Env.PyOS_snprintf(m, bm, int32(200), aH+66380, b+bl)
	a = m.M
	bn = 1
	aI = 0
	eq = m.Env.PyErr_WarnEx(m, aI, bm, bn)
	a = m.M
	if eq < aI {
		c = aI
		d = bn
		goto a
	}
af:
	bo = 0
	er = m.G1
	bp = m.Env.PyTuple_New(m, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[4]))) = bp
	if bp == 0 {
		c = bo
		d = 1
		goto a
	}
	bq = 0
	br = m.G1
	bs = m.Env.PyBytes_FromStringAndSize(m, br+95378, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[5]))) = bs
	if bs == 0 {
		c = bq
		d = 1
		goto a
	}
	bt = 0
	bu = m.G1
	bv = m.Env.PyUnicode_FromStringAndSize(m, bu+95378, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[6]))) = bv
	if bv == 0 {
		c = bt
		d = 1
		goto a
	}
	aJ = 0
	s = m.Env.PyBytes_FromStringAndSize(m, aJ, int32(1723))
	a = m.M
	if s == aJ {
		c = aJ
		d = 1
		goto a
	}
	ab = s + 16
	bw = 0
	bx = bw
	aK = bw
ag:
	es = m.G1
	et = int32(*(*uint8)(unsafe.Add(a, uint32(es+126656+aK))))
	Q = bx
	am = et | 65280
	y = aK + 1
ah:
	if am&1 == 0 {
		goto ai
	}
	eu = m.G1
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu+126656+y))))
	*(*uint8)(unsafe.Add(a, uint32(ab+Q))) = uint8(ev)
	by = 1
	ao = Q + by
	ap = y + by
aj:
	if 1723 <= uint32(ao) {
		goto ak
	}
	if am&512 == 0 {
		bx = ao
		aK = ap
		goto ag
	}
	Q = ao
	am = int32(uint32(am) >> 1)
	y = ap
	goto ah
ak:
	if ap != 1150 {
		goto al
	}
	aP = 0
	aq = aP
	aQ = aP
	aR = aP
am:
	ez = m.G1
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(ez+126368+aq))))
	bC = eA & 1023
	bD = 0
	ar = m.Env.PyUnicode_DecodeUTF8(m, ab+aQ, bC, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	if ar == bD {
		as = ar
		goto p
	}
	if uint32(aR) < 11 {
		as = ar
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	as = eB
p:
	if as != 0 {
		goto an
	}
	bE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bE {
		goto h
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bF
	if bF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	c = 0
	d = 1
	goto a
ai:
	bz = y + 2
	ew = m.G1
	bA = ew + 126656 + y
	bB = int32(*(*int8)(unsafe.Add(a, uint32(bA))))
	aL = bB & 255
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(bA+1))))
	if bB <= -1 {
		goto ao
	}
	aM = bz
	an = ac
	aN = aL
q:
	aO = an + 3
	if aO == 0 {
		goto ap
	}
	base.MemoryCopy(m, ab+Q, ab+(Q-(aN+an))+-3, aO)
ap:
	ao = aO + Q
	ap = aM
	goto aj
ao:
	if !(base.I32_extend8_s(ac) < 0) {
		aM = bz
		an = ac & 31
		aN = ac<<2&384 + aL
		goto q
	}
	ex = m.G1
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ex+126656+y+2))))
	aM = y + 3
	an = ey
	aN = ac<<7&16256 + aL
	goto q
r:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = d9
	d = ea
	goto a
al:
	gF = m.G1
	gG = m.G6
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	m.Env.PyErr_SetString(m, gH, gF+64509)
	a = m.M
	a8 = 0
	a9 = 1
	d7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d7 {
		c = a8
		d = a9
		goto a
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d8
	if d8 != 0 {
		c = a8
		d = a9
		goto a
	}
	d9 = a8
	ea = a9
	goto r
aq:
	eD = m.G1
	bI = ab + bG
	bJ = m.Env.PyBytes_FromStringAndSize(m, bI, int32(29))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[7]))) = bJ
	if bJ == 0 {
		goto s
	}
	eE = m.G1
	bK = m.Env.PyBytes_FromStringAndSize(m, bI+29, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[8]))) = bK
	if bK == 0 {
		goto s
	}
	bL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bL {
		goto t
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bM
	if bM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	aS = 108
ar:
	eF = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(eF+822260+aS)))
	eH = m.Env.PyObject_Hash(m, eG)
	a = m.M
	if eH == -1 {
		goto h
	}
	bN = aS + 4
	if bN != 396 {
		aS = bN
		goto ar
	}
	eI = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = eI
	bO = 1
	ad = m.Env.PyTuple_Pack(m, bO, b)
	a = m.M
	if ad == 0 {
		goto as
	}
	bP = m.G1
	bQ = Fn1187(m, 0, bP+647440, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[9]))) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bR {
		aT = bQ
		goto at
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bS
	if bS != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
au:
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[9])))
	aT = eK
at:
	if aT != 0 {
		bT = aT
		goto u
	}
as:
	eL = m.Env.PyErr_Occurred(m)
	a = m.M
	if eL == 0 {
		goto av
	}
	c = 1
	d = bO
	goto a
an:
	eC = m.G1
	*(*int32)(unsafe.Add(a, uint32(eC+822260+aq+108))) = as
	bG = aQ + bC
	bH = aR + 1
	if bH != 70 {
		aq = aq + 4
		aQ = bG
		aR = bH
		goto am
	}
	goto aq
s:
	a6 = 0
	a7 = 1
	d5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d5 {
		c = a6
		d = a7
		goto a
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d6
	if d6 == 0 {
		d9 = a6
		ea = a7
		goto r
	}
	c = a6
	d = a7
	goto a
u:
	bU = m.G1
	bV = 0
	bW = Fn1187(m, bT, bU+647528, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[10]))) = bW
	if bW == bV {
		goto aw
	}
	bX = m.G1
	bY = 0
	bZ = Fn1187(m, bY, bX+647548, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[11]))) = bZ
	if bZ != 0 {
		goto ax
	}
aw:
	eO = m.Env.PyErr_Occurred(m)
	a = m.M
	if eO != 0 {
		goto c
	}
ax:
	eP = m.Env.PyErr_Occurred(m)
	a = m.M
	if eP != 0 {
		goto c
	}
	eQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eQ != 0 {
		goto c
	}
	eR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[12])))
	if eS == 0 {
		goto ay
	}
	aU = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[0])))
	eU = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[13])))
	eV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[14])))
	eW = m.Env.PyObject_SetAttr(m, eT, eU, eV)
	a = m.M
	if eW < 0 {
		goto c
	}
ay:
	aV = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aV == 0 {
		goto c
	}
	eX = m.G1
	eY = m.Env.PyDict_GetItemString(m, aV, eX+62047)
	a = m.M
	if eY != 0 {
		goto az
	}
	b0 = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[0])))
	e0 = m.Env.PyDict_SetItemString(m, aV, b0+62047, eZ)
	a = m.M
	if e0 < 0 {
		goto c
	}
az:
	e1 = Fn1188(m)
	a = m.M
	if e1 < 0 {
		goto c
	}
	e2 = Fn1189(m)
	a = m.M
	if e2 < 0 {
		goto c
	}
	e3 = Fn1190(m)
	a = m.M
	if e3 < 0 {
		goto c
	}
	e4 = Fn1191(m)
	a = m.M
	if e4 < 0 {
		goto c
	}
	e5 = Fn1192(m)
	a = m.M
	if e5 < 0 {
		goto c
	}
	b1 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e6
	b2 = 1
	e7 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[16])))
	z = Fn1193(m, e7, b+48, b2)
	a = m.M
	if z != 0 {
		goto aA
	}
	c = 1
	d = b2
	goto a
av:
	eM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[9])))
	bT = eN
	goto u
c:
	d4 = 1
	c = d4
	d = d4
	goto a
aA:
	b3 = 1
	e8 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[15])))
	R = Fn1194(m, z, b4)
	a = m.M
	if R == 0 {
		I = b3
		J = z
		goto e
	}
	b5 = 0
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[1])))
	fb = m.Env.PyDict_SetItem(m, fa, b4, R)
	a = m.M
	if fb < b5 {
		E = b3
		F = z
		G = b5
		H = R
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b6 {
		goto v
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b7
	if b7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
v:
	b8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b8 {
		goto w
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b9
	if b9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	ca = m.G1
	gS = *(*int64)(unsafe.Add(a, uint32(ca)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gS
	cb = 2
	fc = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[18])))
	t = Fn1193(m, fc, b+48, cb)
	a = m.M
	if t != 0 {
		goto aB
	}
	c = 1
	d = cb
	goto a
g:
	if K == 0 {
		goto i
	}
	dW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dW {
		goto i
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dX
	if dX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	if P == 0 {
		goto j
	}
	dY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dY {
		goto j
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dZ
	if dZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	if O == 0 {
		goto k
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d0 {
		goto k
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d1
	if d1 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
k:
	aC = 1
	if N == 0 {
		c = aC
		d = L
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d2 {
		c = aC
		d = L
		goto a
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d3
	if d3 != 0 {
		c = aC
		d = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	c = aC
	d = L
	goto a
x:
	dU = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dU {
		K = aw
		L = ax
		N = ay
		O = aA
		P = aB
		goto g
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dV
	if dV != 0 {
		K = aw
		L = ax
		N = ay
		O = aA
		P = aB
		goto g
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	K = aw
	L = ax
	N = ay
	O = aA
	P = aB
	goto g
b:
	dS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dS {
		goto y
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dT
	if dT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if l == 0 {
		K = i
		L = j
		N = k
		O = n
		P = o
		goto g
	}
	aw = i
	ax = j
	ay = k
	az = l
	aA = n
	aB = o
	goto x
l:
	av = 0
	i = av
	j = a3
	h = a4
	k = a5
	l = av
	n = av
	o = av
	goto b
e:
	a3 = I
	a4 = J
	a5 = 0
	goto l
f:
	a2 = 0
	i = a2
	j = E
	h = F
	k = G
	l = H
	n = a2
	o = a2
	goto b
aB:
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[19])))
	at = 2
	ce = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[17])))
	S = Fn1194(m, t, ce)
	a = m.M
	if S == 0 {
		I = at
		J = t
		goto e
	}
	cf = 0
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[1])))
	ff = m.Env.PyDict_SetItem(m, fe, ce, S)
	a = m.M
	if ff < cf {
		E = at
		F = t
		G = cf
		H = S
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cg {
		goto z
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ch
	if ch != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
z:
	T = Fn1194(m, t, cd)
	a = m.M
	if T == 0 {
		I = at
		J = t
		goto e
	}
	ci = 0
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[1])))
	fi = m.Env.PyDict_SetItem(m, fh, cd, T)
	a = m.M
	if fi < ci {
		E = at
		F = t
		G = ci
		H = T
		goto f
	}
	cj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cj {
		goto A
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ck
	if ck != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
A:
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cl {
		goto B
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cm
	if cm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	cn = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fj
	co = 1
	fk = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[21])))
	A = Fn1193(m, fk, b+48, co)
	a = m.M
	if A == 0 {
		c = co
		d = 4
		goto a
	}
	cp = 4
	fl = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[20])))
	U = Fn1194(m, A, cq)
	a = m.M
	if U == 0 {
		I = cp
		J = A
		goto e
	}
	cr = 0
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[1])))
	fo = m.Env.PyDict_SetItem(m, fn, cq, U)
	a = m.M
	if fo < cr {
		E = cp
		F = A
		G = cr
		H = U
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cs {
		goto C
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ct
	if ct != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
C:
	cu = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cu {
		goto D
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cv
	if cv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	cw = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fp
	cx = 1
	fq = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[23])))
	B = Fn1193(m, fq, b+48, cx)
	a = m.M
	if B == 0 {
		c = cx
		d = 5
		goto a
	}
	cy = 5
	fr = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[22])))
	V = Fn1194(m, B, cz)
	a = m.M
	if V == 0 {
		I = cy
		J = B
		goto e
	}
	cA = 0
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[1])))
	fu = m.Env.PyDict_SetItem(m, ft, cz, V)
	a = m.M
	if fu < cA {
		E = cy
		F = B
		G = cA
		H = V
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cB {
		goto E
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cC
	if cC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
E:
	cD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cD {
		goto F
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cE
	if cE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	cF = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fv
	cG = 1
	fw = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[25])))
	C = Fn1193(m, fw, b+48, cG)
	a = m.M
	if C == 0 {
		c = cG
		d = 6
		goto a
	}
	cH = 6
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[24])))
	W = Fn1194(m, C, fy)
	a = m.M
	if W == 0 {
		I = cH
		J = C
		goto e
	}
	cI = 0
	cJ = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[1])))
	fA = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[26])))
	fB = m.Env.PyDict_SetItem(m, fz, fA, W)
	a = m.M
	if fB < cI {
		E = cH
		F = C
		G = cI
		H = W
		goto f
	}
	cK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cK {
		goto G
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cL
	if cL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
G:
	cM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cM {
		goto H
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cN
	if cN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
H:
	cO = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fC
	ae = 1
	fD = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[28])))
	D = Fn1193(m, fD, b+48, ae)
	a = m.M
	if D == 0 {
		c = ae
		d = 7
		goto a
	}
	cP = 7
	fE = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[27])))
	X = Fn1194(m, D, cQ)
	a = m.M
	if X == 0 {
		I = cP
		J = D
		goto e
	}
	cR = 0
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[1])))
	fH = m.Env.PyDict_SetItem(m, fG, cQ, X)
	a = m.M
	if fH < cR {
		E = cP
		F = D
		G = cR
		H = X
		goto f
	}
	cS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cS {
		goto I
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cT
	if cT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
I:
	cU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cU {
		goto J
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cV
	if cV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	cW = 9
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[27])))
	af = Fn1195(m, fJ)
	a = m.M
	if af == 0 {
		c = ae
		d = cW
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fL
	Y = Fn1196(m, af, b+52, -2147483647)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cX {
		goto K
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cY
	if cY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
K:
	if Y == 0 {
		c = ae
		d = cW
		goto a
	}
	au = 0
	cZ = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[1])))
	fN = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[29])))
	fO = m.Env.PyDict_SetItem(m, fM, fN, Y)
	a = m.M
	if !(au <= fO) {
		a3 = 9
		a4 = Y
		a5 = au
		goto l
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c0 {
		goto L
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c1
	if c1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
L:
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[26])))
	Z = Fn1195(m, fQ)
	a = m.M
	if Z == 0 {
		c = ae
		d = 12
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	c2 = 12
	q = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if q == 0 {
		a3 = c2
		a4 = Z
		a5 = au
		goto l
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c3 {
		goto M
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c4
	if c4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
M:
	c5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c5 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = c5 + 1
aC:
	f = Fn1197(m, q)
	a = m.M
	if f == 0 {
		aW = 0
		i = q
		j = c2
		h = q
		k = au
		l = aW
		n = aW
		o = aW
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c6 {
		goto N
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c7
	if c7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	g = Fn1198(m, f)
	a = m.M
	if g != 0 {
		goto aD
	}
	dP = q
	dQ = 12
	dR = f
aE:
	a1 = 0
	aw = dP
	ax = dQ
	ay = a1
	az = dR
	aA = a1
	aB = a1
	goto x
aD:
	ag = 12
	aX = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[24])))
	fR = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[30])))
	fS = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[31])))
	e = Fn1199(m, g, f, c8, c8, fR, fS)
	a = m.M
	if e == 0 {
		aY = 0
		i = q
		j = ag
		h = g
		k = aY
		l = f
		n = aY
		o = aY
		goto b
	}
	if f == q {
		goto aF
	}
	c9 = 0
	fT = m.G1
	fU = m.Env.PyDict_SetItemString(m, e, fT+76538, q)
	a = m.M
	if !(c9 <= fU) {
		i = q
		j = ag
		h = g
		k = c9
		l = f
		n = 0
		o = e
		goto b
	}
aF:
	da = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < da {
		goto O
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = db
	if db != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	aZ = 0
	p = m.Env.PyList_New(m, aZ)
	a = m.M
	if p == 0 {
		dc = 0
		i = dc
		j = ag
		h = g
		k = aZ
		l = f
		n = dc
		o = e
		goto b
	}
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		i = p
		j = 41
		h = g
		k = aZ
		l = f
		n = 0
		o = e
		goto b
	}
	dd = 0
	de = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[32])))
	fW = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[33])))
	fX = m.Env.PyDict_SetItem(m, r, fV, fW)
	a = m.M
	if !(dd <= fX) {
		i = p
		j = 41
		h = g
		k = dd
		l = f
		n = r
		o = e
		goto b
	}
	df = 0
	dg = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[34])))
	fZ = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[35])))
	f0 = m.Env.PyDict_SetItem(m, r, fY, fZ)
	a = m.M
	if !(df <= f0) {
		i = p
		j = 41
		h = g
		k = df
		l = f
		n = r
		o = e
		goto b
	}
	dh = 0
	di = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[36])))
	f2 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[37])))
	f3 = m.Env.PyDict_SetItem(m, r, f1, f2)
	a = m.M
	if !(dh <= f3) {
		i = p
		j = 41
		h = g
		k = dh
		l = f
		n = r
		o = e
		goto b
	}
	dj = 0
	dk = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[38])))
	f5 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[39])))
	f6 = m.Env.PyDict_SetItem(m, r, f4, f5)
	a = m.M
	if !(dj <= f6) {
		i = p
		j = 41
		h = g
		k = dj
		l = f
		n = r
		o = e
		goto b
	}
	dl = 0
	ah = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[40])))
	f8 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[30])))
	f9 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[1])))
	ga = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[41])))
	u = Fn1200(m, ah+647408, dl, f7, f8, f9, ga)
	a = m.M
	if u == 0 {
		i = p
		j = 41
		h = g
		k = dl
		l = f
		n = r
		o = e
		goto b
	}
	gb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	gc = m.Env.PyList_Append(m, p, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+76)) = r
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ai + 1
	if ai == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	gd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ge = m.G9
	gf = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[42])))
	if gd != ge {
		goto aG
	}
	gg = m.Env.PyDict_SetItem(m, e, dm, u)
	a = m.M
	dn = gg
aH:
	do = 0
	if do <= dn {
		goto aI
	}
	i = p
	j = 41
	h = g
	k = u
	l = f
	n = do
	o = e
	goto b
aG:
	gh = m.Env.PyObject_SetItem(m, e, dm, u)
	a = m.M
	dn = gh
	goto aH
aI:
	dp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dp {
		goto P
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dq
	if dq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		dr = 0
		i = p
		j = 64
		h = g
		k = dr
		l = f
		n = dr
		o = e
		goto b
	}
	a0 = 0
	ds = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[38])))
	gj = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[39])))
	gk = m.Env.PyDict_SetItem(m, v, gi, gj)
	a = m.M
	if !(a0 <= gk) {
		i = p
		j = 64
		h = g
		k = v
		l = f
		n = a0
		o = e
		goto b
	}
	aj = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[43])))
	gm = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[30])))
	gn = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[1])))
	gp = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[44])))
	w = Fn1200(m, aj+647424, 8, gl, gm, gn, gp)
	a = m.M
	if w == 0 {
		i = p
		j = 64
		h = g
		k = v
		l = f
		n = a0
		o = e
		goto b
	}
	gq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+76)) = v
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ak {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ak + 1
	if ak == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	gr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gs = m.G9
	gt = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[45])))
	if gr != gs {
		goto aJ
	}
	gu = m.Env.PyDict_SetItem(m, e, dt, w)
	a = m.M
	du = gu
aK:
	dv = 0
	if dv <= du {
		goto aL
	}
	i = p
	j = 64
	h = g
	k = dv
	l = f
	n = w
	o = e
	goto b
aJ:
	gv = m.Env.PyObject_SetItem(m, e, dt, w)
	a = m.M
	du = gv
	goto aK
aL:
	dw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dw {
		goto Q
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dx
	if dx != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Q:
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[24])))
	x = Fn1201(m, g, gx, f, e)
	a = m.M
	if x == 0 {
		dy = 0
		i = p
		j = ag
		h = g
		k = dy
		l = f
		n = dy
		o = e
		goto b
	}
	gy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	Fn1202(m, p, x)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dz {
		goto R
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dA
	if dA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	dB = 0
	dC = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[1])))
	gA = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[24])))
	gB = m.Env.PyDict_SetItem(m, gz, gA, x)
	a = m.M
	if !(dB <= gB) {
		i = 0
		j = ag
		h = g
		k = dB
		l = f
		n = x
		o = e
		goto b
	}
	dD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dD {
		goto S
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dE
	if dE != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
S:
	dF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dF {
		goto T
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dG
	if dG != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	dH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dH {
		goto U
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dI
	if dI != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	dJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dJ {
		goto V
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dK
	if dK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		goto c
	}
	dL = 0
	dM = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[1])))
	gD = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[46])))
	gE = m.Env.PyDict_SetItem(m, gC, gD, aa)
	a = m.M
	if !(dL <= gE) {
		dP = dL
		dQ = 1
		dR = aa
		goto aE
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dN {
		goto d
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dO
	if dO != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto d
aa:
	gM = m.Env.PyErr_Occurred(m)
	a = m.M
	if gM != 0 {
		goto d
	}
	gN = m.G1
	gO = m.G3
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	m.Env.PyErr_SetString(m, gP, gN+62042)
	a = m.M
	goto d
ac:
	ef = 0
	goto ad
}
func Fn2102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bP, fh, b, fi, bn, bo, bQ, fj, fk, F, aK, fl, fm, fn, aL, bR int32
	var aM, bS, bT, fo, bp, fp, ap, bU, aN, fq, fr, fs, bV, bW, bX, ft int32
	var fu, fv, bY, n, fw, fx, aO, bq, bZ, b0, b1, b2, b3, b4, aq, b5 int32
	var b6, d, aP, b7, b8, aQ, b9, ca, cb, fy, br, fz, ar, cc, cd, fA int32
	var fB, fC, ce, bs, G, fD, cf, fE, cg, fF, fG, o, ch, ci, cj, fH int32
	var fI, bt, bu, ck, cl, cm, cn, co, X, as, cp, cq, g, cr, cs, ct int32
	var cu, aR, D, cv, cw, fJ, fK, fL, cx, cy, aS, h, cz, cA, cB, e int32
	var cC, fM, cD, fN, cE, fO, fP, f, aT, bv, cF, fQ, cG, fR, fS, fT int32
	var fU, cH, fV, fW, cI, fX, cJ, cK, cL, cM, H, cN, cO, fY, fZ, bw int32
	var bx, cP, cQ, f0, aU, aV, at, by, bz, p, cR, cS, cT, cU, cV, bA int32
	var I, cW, f1, c, cX, cY, cZ, c0, f2, bB, f3, au, c1, c2, f4, f5 int32
	var f6, c3, q, f7, c4, f8, c5, f9, ga, i, c6, c7, gb, c8, gc, c9 int32
	var gd, ge, j, aW, gf, da, gg, db, gh, gi, k, gj, dc, gk, dd, gl int32
	var gm, r, bC, de, gn, bD, gp, av, df, dg, gq, gr, gs, dh, l, gt int32
	var di, gu, dj, gv, gw, Y, dk, gx, gy, bE, bF, dl, dm, dn, do, Z int32
	var aw, dp, dq, dr, aa, ds, dt, du, dv, dw, dx, gz, gA, bG, bH, dy int32
	var dz, dA, dB, J, ab, dC, dD, gB, K, dE, gC, dF, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, dO, dP, dQ, dR, dS, ac, ad, dT, dU, dV, dW, dX int32
	var dY, gD, bI, gE, bJ, dZ, d0, aX, L, d1, d2, gF, gG, E, d3, d4 int32
	var gH, d5, gI, d6, gJ, gK, s, d7, d8, gL, gM, ax, ay, d9, ea, bK int32
	var bL, eb, ec, aY, N, az, aZ, a0, ed, ee, ef, eg, eh, ei, ej, ek int32
	var a1, el, em, bM, bN, bO, O, en, eo, ep, eq, er, es, aA, t, u int32
	var v, w, x, y, z, A, B, et, eu, ae, af, ag, ah, ai, aj, ak int32
	var al, am, an, ao, ev, ew, ex, aB, aC, aD, ey, ez, eA, eB, eC, eD int32
	var a2, a3, a4, a5, a6, a7, eE, eF, eG, eH, eI, eJ, eK, a8, a9, ba int32
	var bb, bc, bd, be, bf, aE, bg, bh, P, Q, R, S, T, bi, U, bj int32
	var bk, V, W, bl, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW int32
	var eX, eY, eZ, e0, e1, e2, e3, aF, aG, C, aH, aI, e4, e5, e6, e7 int32
	var e8, e9, fa, fb, fc, fd, bm, fe, ff, fg, aJ int32
	var gN int64
	_, _, _ = fn, fs, fT
	bP = 0
	fh = m.G0
	b = fh - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bP
	fi = m.G1
	gN = *(*int64)(unsafe.Add(a, uint32(fi)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gN
	if l3 == bP {
		goto G
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bn < 0 {
		goto b
	}
	if bn == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto at
	default:
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN + 54807
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aN + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aN + 95378
	fq = m.G10
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_Format(m, fr, aN+94797, b+16)
	a = m.M
b:
	fg = m.G1
	Fn1806(m, fg+54780, 281, fg+2056)
	a = m.M
	aJ = 0
d:
	m.G0 = b + 112
	return aJ
I:
	if aG == 0 {
		goto j
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < e4 {
		goto j
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = e5
	if e5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
j:
	if aF == 0 {
		goto k
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < e6 {
		goto k
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = e7
	if e7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
k:
	if aI == 0 {
		goto l
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e8 {
		goto l
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = e9
	if e9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
l:
	if aH == 0 {
		goto m
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fa {
		goto m
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fb
	if fb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
m:
	if C == 0 {
		goto n
	}
	fc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fc {
		goto n
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fd
	if fd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bm == 0 {
		aJ = C
		goto d
	}
	fe = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fe {
		aJ = C
		goto d
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ff
	if ff != 0 {
		aJ = C
		goto d
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	aJ = C
	goto d
e:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bl == 0 {
		goto o
	}
	eL = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eL {
		goto o
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eM
	if eM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
o:
	if P == 0 {
		goto p
	}
	eN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eN {
		goto p
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eO
	if eO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
p:
	if S == 0 {
		goto q
	}
	eP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eP {
		goto q
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eQ
	if eQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
q:
	if V == 0 {
		goto r
	}
	eR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eR {
		goto r
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eS
	if eS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
r:
	if R == 0 {
		goto s
	}
	eT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eT {
		goto s
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eU
	if eU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
s:
	if U == 0 {
		goto t
	}
	eV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eV {
		goto t
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eW
	if eW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
t:
	if W == 0 {
		goto u
	}
	eX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eX {
		goto u
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eY
	if eY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
u:
	if T == 0 {
		goto v
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eZ {
		goto v
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e0
	if e0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
v:
	if Q == 0 {
		goto w
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e1 {
		goto w
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e2
	if e2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	e3 = m.G1
	Fn1806(m, e3+54780, bi, e3+2056)
	a = m.M
	aF = bg
	aG = bh
	C = 0
	aH = bj
	aI = bk
	goto I
f:
	aE = 0
	bg = a8
	bh = a9
	P = ba
	Q = aE
	R = aE
	S = bb
	T = aE
	bi = bc
	U = aE
	bj = bd
	bk = be
	V = bf
	W = aE
	goto e
J:
	a8 = eE
	a9 = eF
	ba = eG
	bb = eH
	bc = eI
	bd = eJ
	be = eK
	bf = 0
	goto f
g:
	eE = a2
	eF = a3
	eG = a4
	eH = 0
	eI = a5
	eJ = a6
	eK = a7
	goto J
K:
	a2 = ez
	a3 = eA
	a4 = 0
	a5 = eB
	a6 = eC
	a7 = eD
	goto g
c:
	ey = 0
	ez = aB
	eA = aC
	eB = aD
	eC = ey
	eD = ey
	goto K
L:
	ex = 0
	aB = ex
	aC = ex
	aD = 282
	goto c
x:
	fw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fx = m.G21
	if fw == fx {
		goto av
	}
	b3 = b + 84
	b4 = 0
	aq = n
	b5 = -2147483647
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b4
	b6 = 0
	d = Fn1802(m, aq, b3, b5, b6)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aP == b6 {
		goto y
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b7 {
		goto y
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = b8
	if b8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
y:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ
	b9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < b9 {
		goto M
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ca
	if ca != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
M:
	if d != 0 {
		goto ax
	}
	aB = aQ
	aC = 0
	aD = 282
	goto c
ay:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto az
	}
	ft = m.G15
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_GivenExceptionMatches(m, bX, fu)
	a = m.M
	if fv == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	bY = Fn1813(m, bp)
	a = m.M
	if bY == 0 {
		goto L
	}
	n = bY
	goto x
aA:
	if F == 0 {
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bV {
		goto b
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bW
	if bW != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto b
z:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bS
	bT = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[48])))
	bp = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[49])))
	fp = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, fo, bp, fp)
	a = m.M
	if ap == bS {
		goto ay
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bU {
		n = ap
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bU + 1
	n = ap
	goto x
G:
	if l2 != 1 {
		goto au
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bR {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bR + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
	aM = aL
	goto z
H:
	fj = m.G1
	fk = Fn2072(m, l3, l1+l2<<2, b+80, b+76, l2, bn, fj+54807)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if fk < 0 {
		goto aA
	}
	if l2 != 0 {
		aM = F
		goto z
	}
	if F != 0 {
		aM = F
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aK + 54807
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK + 95378
	fl = m.G10
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = m.Env.PyErr_Format(m, fm, aK+94797, b+48)
	a = m.M
	goto b
at:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bQ {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = bQ + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bo
	goto H
av:
	aO = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aO
	bq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bZ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bZ + 1
aD:
	b0 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < b0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = b0 + 1
aE:
	b1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b1 {
		goto N
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b2
	if b2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	b3 = b + 80
	b4 = aO
	aq = bq
	b5 = 2
	goto aw
ax:
	cb = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[48])))
	br = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[50])))
	fz = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, fy, br, fz)
	a = m.M
	if ar == 0 {
		goto aF
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cc {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cc + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar
	G = ar
aH:
	fD = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[51])))
	fE = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(fE)+72))
	if cg == 0 {
		goto aI
	}
	fF = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, G, cf)
	a = m.M
	o = fF
aJ:
	ch = 283
	if o == 0 {
		aB = aQ
		aC = d
		aD = ch
		goto c
	}
	ci = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ci {
		goto O
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cj
	if cj != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	fH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fI = m.G21
	if fH == fI {
		goto aK
	}
	co = b + 84
	X = 0
	as = o
	cp = -2147483647
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	cq = 0
	g = Fn1802(m, as, co, cp, cq)
	a = m.M
	if X == cq {
		goto A
	}
	cr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cr {
		goto A
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cs
	if cs != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
A:
	ct = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ct {
		goto P
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cu
	if cu != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
P:
	aR = 0
	if g != 0 {
		goto aM
	}
	cv = 0
	cw = ch
aN:
	ez = cv
	eA = d
	eB = cw
	eC = aR
	eD = 0
	goto K
aF:
	cd = m.Env.PyErr_Occurred(m)
	a = m.M
	if cd == 0 {
		goto Q
	}
	fA = m.G15
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_GivenExceptionMatches(m, cd, fB)
	a = m.M
	if fC != 0 {
		goto aO
	}
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ce
	aB = ce
	aC = d
	aD = 283
	goto c
Q:
	bs = Fn1813(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bs
	if bs != 0 {
		G = bs
		goto aH
	}
	aB = aQ
	aC = d
	aD = 283
	goto c
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aI:
	fG = m.Env.PyObject_GetAttr(m, G, cf)
	a = m.M
	o = fG
	goto aJ
aK:
	bt = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ck {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ck + 1
aP:
	cl = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cl {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cl + 1
aQ:
	cm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cm {
		goto R
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cn
	if cn != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	co = b + 80
	X = bu
	as = bt
	cp = 2
	goto aL
aR:
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[52])))
	fL = m.Env.PyObject_GetOptionalAttr(m, g, fK, b+80)
	a = m.M
	if fL != 0 {
		goto aS
	}
	cx = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cx {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cx + 1
aT:
	h = D
aU:
	cz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cz {
		goto S
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cA
	if cA != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
S:
	cB = 0
	e = m.Env.PyList_New(m, cB)
	a = m.M
	if e != 0 {
		goto aV
	}
	a2 = g
	a3 = d
	a4 = cB
	a5 = 285
	a6 = 0
	a7 = h
	goto g
aM:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D != 0 {
		goto aR
	}
	cv = g
	cw = 284
	goto aN
h:
	ev = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ev {
		bg = g
		bh = d
		P = ae
		Q = af
		R = ag
		S = ah
		T = ai
		bi = aj
		U = ak
		bj = aR
		bk = am
		V = an
		W = ao
		goto e
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ew
	if ew != 0 {
		bg = g
		bh = d
		P = ae
		Q = af
		R = ag
		S = ah
		T = ai
		bi = aj
		U = ak
		bj = aR
		bk = am
		V = an
		W = ao
		goto e
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	bg = g
	bh = d
	P = ae
	Q = af
	R = ag
	S = ah
	T = ai
	bi = aj
	U = ak
	bj = aR
	bk = am
	V = an
	W = ao
	goto e
a:
	et = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < et {
		ae = t
		af = u
		ag = v
		ah = e
		ai = w
		aj = x
		ak = y
		al = p
		am = h
		an = z
		ao = B
		goto h
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eu
	if eu != 0 {
		ae = t
		af = u
		ag = v
		ah = e
		ai = w
		aj = x
		ak = y
		al = p
		am = h
		an = z
		ao = B
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	ae = t
	af = u
	ag = v
	ah = e
	ai = w
	aj = x
	ak = y
	al = p
	am = h
	an = z
	ao = B
	goto h
T:
	aA = 0
	ae = en
	af = aA
	ag = aA
	ah = eo
	ai = aA
	aj = ep
	ak = aA
	al = eq
	am = er
	an = es
	ao = aA
	goto h
aS:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cy != 0 {
		h = cy
		goto aU
	}
	aS = 0
	en = aS
	eo = aS
	ep = 284
	eq = D
	er = aS
	es = aS
	goto T
aV:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cC
	fM = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[53])))
	fN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(fN)+72))
	if cE == cC {
		goto aW
	}
	fO = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, d, cD)
	a = m.M
	f = fO
aX:
	aT = 292
	bv = 0
	if f != 0 {
		goto aY
	}
	cF = 0
	a8 = g
	a9 = d
	ba = cF
	bb = e
	bc = aT
	bd = cF
	be = h
	bf = bv
	goto f
aW:
	fP = m.Env.PyObject_GetAttr(m, d, cD)
	a = m.M
	f = fP
	goto aX
aY:
	fQ = m.G5
	if f == fQ {
		cG = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = cG + 20412
		fR = m.G4
		fS = *(*int32)(unsafe.Add(a, uint32(fR)))
		fT = m.Env.PyErr_Format(m, fS, cG+95018, b)
		a = m.M
		fU = m.G5
		a8 = g
		a9 = d
		ba = fU
		bb = e
		bc = aT
		bd = 0
		be = h
		bf = bv
		goto f
	}
	cH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fV = m.G9
	fW = m.G1
	if cH == fV {
		goto aZ
	}
	cI = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[54])))
	fX = m.G32
	if cH != fX {
		goto a0
	}
aZ:
	cJ = m.Env.PyDict_Size(m, f)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(f)))
	if cK <= 1073741823 {
		goto a1
	}
	at = f
	by = cJ
	bz = 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	if at != 0 {
		p = at
		cR = by
		cS = bz
		goto V
	}
	a8 = g
	a9 = d
	ba = f
	bb = e
	bc = aT
	bd = 0
	be = h
	bf = bv
	goto f
V:
	cT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cT {
		goto W
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cU
	if cU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	cV = b + 84
	bA = 0
	I = bA
a2:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cW
	f1 = Fn2103(m, p, cR, b+104, cW, b+108, cS)
	a = m.M
	switch f1 + 1 {
	case 0:
		bM = 292
		bN = bA
		bO = I
		goto a3
	case 1:
		goto a4
	default:
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		goto B
	}
	cX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cX {
		goto B
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cY
	if cY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cZ
	c0 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[48])))
	bB = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[50])))
	f3 = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, f2, bB, f3)
	a = m.M
	if au == cZ {
		goto a5
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c1 {
		q = au
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = c1 + 1
	q = au
X:
	f7 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[55])))
	f8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(f8)+72))
	if c5 == 0 {
		goto a6
	}
	f9 = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, q, c4)
	a = m.M
	i = f9
a7:
	if i != 0 {
		goto a8
	}
	el = 286
	em = q
a9:
	bM = el
	bN = em
	bO = c
a3:
	O = 0
	if bO != 0 {
		t = O
		u = O
		v = O
		w = O
		x = bM
		y = O
		z = bN
		A = bO
		B = O
		goto a
	}
	en = O
	eo = e
	ep = bM
	eq = p
	er = h
	es = bN
	goto T
Y:
	p = H
	cR = 0
	cS = cM
	goto V
a0:
	if cI == 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	cM = 0
	H = m.Env.PyObject_VectorcallMethod(m, cI, b+80, int32(-2147483647), cM)
	a = m.M
	if H != 0 {
		goto bb
	}
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cN
	eE = g
	eF = d
	eG = f
	eH = e
	eI = aT
	eJ = cN
	eK = h
	goto J
a1:
	cL = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cK + cL
	at = f
	by = cJ
	bz = cL
	goto U
i:
	at = aU
	by = aV
	bz = 0
	goto U
ba:
	f0 = m.Env.PyObject_GetIter(m, f)
	a = m.M
	aU = f0
	aV = 0
	goto i
bb:
	cO = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fY = m.G31
	if cO == fY {
		goto Y
	}
	fZ = m.G30
	if cO == fZ {
		goto Y
	}
	bw = m.Env.PyObject_GetIter(m, H)
	a = m.M
	bx = 0
	cP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cP {
		aU = bw
		aV = bx
		goto i
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cQ
	if cQ != 0 {
		aU = bw
		aV = bx
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	aU = bw
	aV = bx
	goto i
Z:
	el = 286
	em = bA
	goto a9
aa:
	a1 = 0
	t = aW
	u = a1
	v = i
	w = a1
	x = ej
	y = a1
	z = ek
	A = c
	B = a1
	goto a
ab:
	ei = 0
	t = eg
	u = ei
	v = i
	w = ei
	x = eh
	y = k
	z = j
	A = c
	B = r
	goto a
ac:
	eg = aW
	eh = 290
	goto ab
a4:
	d1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d1 {
		goto ad
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d2
	if d2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ad:
	Fn1763(m, I)
	a = m.M
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[50])))
	E = Fn1801(m, gG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	d3 = 294
	d4 = 0
	if E == d4 {
		goto ae
	}
	gH = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[56])))
	gI = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if d6 == 0 {
		goto bc
	}
	gJ = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, E, d5)
	a = m.M
	s = gJ
bd:
	if s == 0 {
		goto ae
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d7 {
		goto af
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d8
	if d8 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	gL = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gM = m.G21
	if gL == gM {
		goto be
	}
	aY = -2147483647
	N = s
	az = 0
	aZ = cV
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az
	a0 = Fn1802(m, N, aZ, aY, 0)
	a = m.M
	Fn1763(m, az)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ed {
		goto ag
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ee
	if ee != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ag:
	if a0 != 0 {
		goto bf
	}
	a2 = g
	a3 = d
	a4 = 0
	a5 = d3
	a6 = e
	a7 = h
	goto g
bg:
	L = 0
	t = L
	u = L
	v = L
	w = L
	x = 285
	y = L
	z = L
	A = c
	B = L
	goto a
a5:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto bh
	}
	f4 = m.G15
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_GivenExceptionMatches(m, c2, f5)
	a = m.M
	if f6 == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	c3 = Fn1813(m, bB)
	a = m.M
	if c3 == 0 {
		goto Z
	}
	q = c3
	goto X
a6:
	ga = m.Env.PyObject_GetAttr(m, q, c4)
	a = m.M
	i = ga
	goto a7
a8:
	c6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c6 {
		goto ah
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c7
	if c7 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ah:
	gb = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[57])))
	gc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if c9 == 0 {
		goto bi
	}
	gd = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, c, c8)
	a = m.M
	j = gd
bj:
	aW = 0
	if j != 0 {
		goto bk
	}
	ej = 287
	ek = 0
	goto aa
bi:
	ge = m.Env.PyObject_GetAttr(m, c, c8)
	a = m.M
	j = ge
	goto bj
bk:
	gf = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[58])))
	gg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	db = *(*int32)(unsafe.Add(a, uint32(gg)+72))
	if db == 0 {
		goto bl
	}
	gh = m.T0[db].(func(*base.Module, int32, int32) int32)(m, c, da)
	a = m.M
	k = gh
bm:
	if k != 0 {
		goto bn
	}
	ej = 288
	ek = j
	goto aa
bl:
	gi = m.Env.PyObject_GetAttr(m, c, da)
	a = m.M
	k = gi
	goto bm
bn:
	gj = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[59])))
	gk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(gk)+72))
	if dd == 0 {
		goto bo
	}
	gl = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, c, dc)
	a = m.M
	r = gl
bp:
	if r != 0 {
		goto bq
	}
	bC = 0
	t = aW
	u = bC
	v = i
	w = bC
	x = 289
	y = k
	z = j
	A = c
	B = bC
	goto a
bo:
	gm = m.Env.PyObject_GetAttr(m, c, dc)
	a = m.M
	r = gm
	goto bp
bq:
	de = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[48])))
	bD = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[60])))
	gp = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, gn, bD, gp)
	a = m.M
	if av == 0 {
		goto br
	}
	df = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < df {
		l = av
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = df + 1
	l = av
ai:
	gt = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[61])))
	gu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(gu)+72))
	if dj == 0 {
		goto bs
	}
	gv = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, c, di)
	a = m.M
	Y = gv
bt:
	dk = 290
	if Y != 0 {
		goto bu
	}
	t = aW
	u = l
	v = i
	w = 0
	x = dk
	y = k
	z = j
	A = c
	B = r
	goto a
br:
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg == 0 {
		goto bv
	}
	gq = m.G15
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = m.Env.PyErr_GivenExceptionMatches(m, dg, gr)
	a = m.M
	if gs == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	dh = Fn1813(m, bD)
	a = m.M
	if dh == 0 {
		goto ac
	}
	l = dh
	goto ai
bs:
	gw = m.Env.PyObject_GetAttr(m, c, di)
	a = m.M
	Y = gw
	goto bt
bu:
	gx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gy = m.G21
	if gx == gy {
		goto bw
	}
	Z = 0
	aw = l
	dp = -2147483646
	dq = cV
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	dr = 0
	aa = Fn1802(m, aw, dq, dp, dr)
	a = m.M
	if Z == dr {
		goto D
	}
	ds = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ds {
		goto D
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dt
	if dt != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
D:
	du = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < du {
		goto aj
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dv
	if dv != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aj:
	dw = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dw {
		goto ak
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dx
	if dx != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ak:
	if aa != 0 {
		goto by
	}
	eg = 0
	eh = dk
	goto ab
bw:
	bE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dl {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dl + 1
bz:
	dm = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dm {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dm + 1
bA:
	dn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dn {
		goto al
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = do
	if do != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
al:
	Z = bF
	aw = bE
	dp = 3
	dq = b + 80
	goto bx
by:
	gz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gA = m.G21
	if gz == gA {
		goto bB
	}
	J = 0
	ab = i
	dC = -2147483648
	dD = b + 80 | 4
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	gB = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[62])))
	if K != 0 {
		goto bD
	}
	dT = J
	dU = ab
	dV = aa
	dW = k
	dX = j
	dY = r
bE:
	t = dT
	u = 0
	v = dU
	w = dV
	x = 286
	y = dW
	z = dX
	A = c
	B = dY
	goto a
bB:
	bG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dy {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dy + 1
bF:
	dz = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dz {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dz + 1
bG:
	dA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dA {
		goto am
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dB
	if dB != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
am:
	J = bH
	ab = bG
	dC = 1
	dD = b + 80
	goto bC
bH:
	gD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gD <= bI {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bI + 1
	gE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(gE+bI<<2))) = ac
	aX = 0
E:
	if aX == 0 {
		I = c
		goto a2
	}
	goto bg
bD:
	dE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dE {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = dE + 1
bJ:
	gC = m.Env.PyObject_Vectorcall(m, ab, dD, dC, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gC
	if J == 0 {
		goto F
	}
	dF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dF {
		goto F
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dG
	if dG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	dH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dH {
		goto an
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dI
	if dI != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
an:
	dJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dJ {
		goto ao
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dK
	if dK != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ao:
	dL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dL {
		goto ap
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dM
	if dM != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ap:
	dN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dN {
		goto aq
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dO
	if dO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aq:
	dP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dP {
		goto ar
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dQ
	if dQ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ar:
	dR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dR {
		goto as
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dS
	if dS != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
as:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ac != 0 {
		goto bH
	}
	ad = 0
	dT = ad
	dU = ad
	dV = ad
	dW = ad
	dX = ad
	dY = ad
	goto bE
bI:
	bJ = m.Env.PyList_Append(m, e, ac)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dZ {
		aX = bJ
		goto E
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = d0
	if d0 != 0 {
		aX = bJ
		goto E
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	aX = bJ
	goto E
ae:
	a2 = g
	a3 = d
	a4 = d4
	a5 = d3
	a6 = e
	a7 = h
	goto g
bc:
	gK = m.Env.PyObject_GetAttr(m, E, d5)
	a = m.M
	s = gK
	goto bd
be:
	ax = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(s)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d9 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = d9 + 1
bK:
	ea = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ea {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ea + 1
bL:
	bK = 2
	bL = b + 80
	eb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eb {
		aY = bK
		N = ax
		az = ay
		aZ = bL
		goto C
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ec
	if ec != 0 {
		aY = bK
		N = ax
		az = ay
		aZ = bL
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	aY = bK
	N = ax
	az = ay
	aZ = bL
	goto C
bf:
	ef = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ef {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = ef + 1
bM:
	aF = g
	aG = d
	C = a0
	aH = e
	aI = h
	goto I
}
func Fn3204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, co, b, cp, c, y, z, ax, A, ay, cq, cr, cs, ct, az, cu int32
	var cv, cw, B, aA, cx, cy, aB, cz, cA, cB, C, aC, cC, D, aD, cD int32
	var E, aE, cE, F, aF, cF, G, aG, cG, H, aH, cH, cI, aI, cJ, cK int32
	var cL, cM, aJ, cN, cO, cP, cQ, aK, cR, cS, cT, cU, aL, cV, cW, cX int32
	var cY, aM, cZ, c0, c1, c2, aN, c3, c4, c5, c6, aO, c7, c8, c9, da int32
	var aP, db, dc, dd, I, aQ, de, J, aR, df, K, aS, dg, L, aT, dh int32
	var N, aU, di, O, aV, dj, P, aW, dk, Q, aX, dl, R, aY, dm, S int32
	var aZ, dn, T, a0, do, dp, a1, dq, dr, ds, U, a2, dt, du, a3, dv int32
	var dw, a4, l, a5, V, dx, n, dy, dz, dA, o, a6, a7, W, a8, dB int32
	var a9, dC, ba, dD, dE, dF, X, bb, dG, dH, bc, dI, dJ, dK, Y, bd int32
	var dL, Z, be, dM, aa, bf, dN, ab, bg, dO, ac, bh, dP, ad, bi, dQ int32
	var dR, bj, dS, dT, dU, dV, bk, dW, dX, dY, dZ, bl, d0, d1, d2, d3 int32
	var bm, d4, d5, d6, d7, bn, d8, d9, ea, eb, bo, ec, ed, ee, ef, bp int32
	var eg, eh, ei, ej, bq, ek, el, em, ae, br, en, af, bs, eo, ag, bt int32
	var ep, ah, bu, eq, ai, bv, er, aj, bw, es, ak, bx, et, al, by, eu int32
	var am, bz, ev, an, bA, ew, ao, bB, ex, ey, bC, ez, eA, eB, ap, bD int32
	var eC, eD, bE, eE, eF, bF, p, bG, q, eG, eH, eI, eJ, eK, eL, eM int32
	var eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2 int32
	var e3, e4, e5, e6, e7, e8, e9, fa, bH, g, fb, fc, fd, fe, ff, fg int32
	var j, fh, bI, bJ, bK, fi, fj, fk, aq, r, bL, bM, bN, bO, fl, bP int32
	var fm, bQ, fn, fo, f, s, fp, bR, fq, bS, fr, fs, bT, t, bU, h int32
	var ft, fu, fv, bV, bW, bX, u, ar, fw, fx, fy, bY, bZ, fz, fA, d int32
	var b0, b1, k, as, b2, at, fB, i, b3, fC, fD, v, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, ce, cf, au, cg, ch, ci, e, cj, av, aw int32
	var w, ck, cl, cm, cn int32
	_, _, _ = dA, fh, fk
	x = 0
	co = m.G0
	b = co - 352
	m.G0 = b
	base.MemoryFill(m, b+208, x, int32(132))
	cp = m.G1
	base.MemoryCopy(m, b+64, cp+681248, int32(136))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == x {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto c
	}
	if y == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 74495
	fh = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto u
	}
	bI = j + 7248
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bI
	if l2 < 1 {
		goto w
	}
	bJ = 2
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bJ
	if l2 < 1 {
		goto y
	}
	bK = j + 24961
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bK
	fi = m.G10
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_Format(m, fj, j+94797, b)
	a = m.M
c:
	aq = 0
A:
	r = *(*int32)(unsafe.Add(a, uint32(b+208+aq)))
	if r == 0 {
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bL {
		goto d
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bM
	if bM != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
d:
	bN = aq + 4
	if bN != 132 {
		aq = bN
		goto A
	}
	bO = m.G1
	Fn3123(m, bO+73141, 146, bO+1898)
	a = m.M
	cn = 0
B:
	m.G0 = b + 352
	return cn
e:
	aw = 0
C:
	w = *(*int32)(unsafe.Add(a, uint32(b+208+aw)))
	if w == 0 {
		goto f
	}
	ck = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ck {
		goto f
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cl
	if cl != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	cm = aw + 4
	if cm != 132 {
		aw = cm
		goto C
	}
	cn = av
	goto B
a:
	cj = m.G1
	Fn3123(m, cj+73141, e, cj+1898)
	a = m.M
	av = 0
	goto e
j:
	fl = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[64])))
	fm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(fm)+72))
	if bQ == 0 {
		goto D
	}
	fn = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, g, bP)
	a = m.M
	f = fn
E:
	s = 196
	if f == 0 {
		e = s
		goto a
	}
	fp = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[64])))
	fq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(fq)+76))
	if bS == 0 {
		goto F
	}
	fr = m.T0[bS].(func(*base.Module, int32, int32, int32) int32)(m, g, bR, f)
	a = m.M
	bT = fr
G:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if bT < 0 {
		goto H
	}
	if 1073741823 < t {
		goto k
	}
	bU = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bU
	if bU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto I
	}
	ft = m.G1
	fu = m.G6
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	m.Env.PyErr_SetString(m, fv, ft+45664)
	a = m.M
	e = 197
	goto a
b:
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(b)+332))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+328))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+324))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+320))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+316))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+312))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+308))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+304))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+300))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+292))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+288))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+284))
	eU = *(*int32)(unsafe.Add(a, uint32(b)+280))
	eV = *(*int32)(unsafe.Add(a, uint32(b)+276))
	eW = *(*int32)(unsafe.Add(a, uint32(b)+272))
	eX = *(*int32)(unsafe.Add(a, uint32(b)+268))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+264))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+260))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	fa = *(*int32)(unsafe.Add(a, uint32(b)+216))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+212))
	g = *(*int32)(unsafe.Add(a, uint32(b)+208))
	fb = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[63])))
	if fb == 0 {
		goto j
	}
	fc = m.G50
	if bH == fc {
		goto j
	}
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[65])))
	ff = m.G51
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	Fn3205(m, fg, fe)
	a = m.M
	e = 195
	goto a
g:
	switch l2 + -1 {
	case 0:
		a7 = x
		goto l
	case 1:
		goto J
	default:
		goto t
	}
h:
	cq = m.G1
	cr = Fn3180(m, l3, l1+l2<<2, b+64, b+208, l2, y, cq+74495)
	a = m.M
	if cr < 0 {
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cs != 0 {
		goto K
	}
	ct = m.G50
	az = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < az {
		goto L
	}
	cu = m.G50
	*(*int32)(unsafe.Add(a, uint32(cu))) = az + 1
L:
	cv = m.G50
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cv
K:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cw != 0 {
		goto M
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aA {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aA + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = B
M:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cx != 0 {
		goto O
	}
	cy = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aB {
		goto P
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = aB + 1
P:
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cA
O:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cB != 0 {
		goto Q
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aC {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aC + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = C
Q:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cC != 0 {
		goto S
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aD {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aD + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = D
S:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if cD != 0 {
		goto U
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aE {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aE + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = E
U:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cE != 0 {
		goto W
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aF {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aF + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = F
W:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cF != 0 {
		goto Y
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aG {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aG + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = G
Y:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cG != 0 {
		goto aa
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aH {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aH + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = H
aa:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cH != 0 {
		goto ac
	}
	cI = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < aI {
		goto ad
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aI + 1
ad:
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cK
ac:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if cL != 0 {
		goto ae
	}
	cM = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < aJ {
		goto af
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = aJ + 1
af:
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cO
ae:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cP != 0 {
		goto ag
	}
	cQ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < aK {
		goto ah
	}
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(cR))) = aK + 1
ah:
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cS
ag:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cT != 0 {
		goto ai
	}
	cU = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < aL {
		goto aj
	}
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(cV))) = aL + 1
aj:
	cW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cW
ai:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cX != 0 {
		goto ak
	}
	cY = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < aM {
		goto al
	}
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cZ))) = aM + 1
al:
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c0
ak:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if c1 != 0 {
		goto am
	}
	c2 = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < aN {
		goto an
	}
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c3))) = aN + 1
an:
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = c4
am:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if c5 != 0 {
		goto ao
	}
	c6 = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < aO {
		goto ap
	}
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c7))) = aO + 1
ap:
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = c8
ao:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if c9 != 0 {
		goto aq
	}
	da = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < aP {
		goto ar
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = aP + 1
ar:
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dc
aq:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if dd != 0 {
		goto as
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aQ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aQ + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = I
as:
	de = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if de != 0 {
		goto au
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aR = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aR {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aR + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = J
au:
	df = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if df != 0 {
		goto aw
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aS {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aS + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = K
aw:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if dg != 0 {
		goto ay
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aT {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aT + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = L
ay:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if dh != 0 {
		goto aA
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aU {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aU + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = N
aA:
	di = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if di != 0 {
		goto aC
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aV {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aV + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = O
aC:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if dj != 0 {
		goto aE
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aW {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aW + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = P
aE:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if dk != 0 {
		goto aG
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aX {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aX + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = Q
aG:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if dl != 0 {
		goto aI
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aY {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aY + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = R
aI:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if dm != 0 {
		goto aK
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aZ {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aZ + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = S
aK:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if dn != 0 {
		goto aM
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+76))
	a0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a0 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = T
aM:
	do = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if do != 0 {
		goto aO
	}
	dp = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < a1 {
		goto aP
	}
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(dq))) = a1 + 1
aP:
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = dr
aO:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if ds != 0 {
		goto aQ
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+80))
	a2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a2 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a2 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = U
aQ:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if dt != 0 {
		goto aS
	}
	du = m.G12
	a3 = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < a3 {
		goto aT
	}
	dv = m.G12
	*(*int32)(unsafe.Add(a, uint32(dv))) = a3 + 1
aT:
	dw = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = dw
aS:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if a4 != 0 {
		V = a4
		goto aU
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+84))
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a5 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l
	V = l
aU:
	if l2 != 0 {
		q = V
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if dx != 0 {
		q = V
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 95378
	dy = m.G10
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, n+94797, b+32)
	a = m.M
	goto c
i:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ay {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ay + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = A
	goto h
s:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ax {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ax + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = z
	goto i
l:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a8 {
		a9 = a7
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a8 + 1
	dB = *(*int32)(unsafe.Add(a, uint32(b)+212))
	a9 = dB
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = W
	if a9 != 0 {
		goto aZ
	}
	dC = m.G50
	ba = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < ba {
		goto a0
	}
	dD = m.G50
	*(*int32)(unsafe.Add(a, uint32(dD))) = ba + 1
a0:
	dE = m.G50
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dE
aZ:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dF != 0 {
		goto a1
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bb {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bb + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = X
a1:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if dG != 0 {
		goto a3
	}
	dH = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < bc {
		goto a4
	}
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(dI))) = bc + 1
a4:
	dJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dJ
a3:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if dK != 0 {
		goto a5
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bd {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bd + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = Y
a5:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dL != 0 {
		goto a7
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	be = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < be {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = be + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Z
a7:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dM != 0 {
		goto a9
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bf {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bf + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aa
a9:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dN != 0 {
		goto bb
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bg = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bg {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bg + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ab
bb:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dO != 0 {
		goto bd
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bh = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bh {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bh + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ac
bd:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dP != 0 {
		goto bf
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bi {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bi + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ad
bf:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dQ != 0 {
		goto bh
	}
	dR = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < bj {
		goto bi
	}
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(dS))) = bj + 1
bi:
	dT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dT
bh:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dU != 0 {
		goto bj
	}
	dV = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < bk {
		goto bk
	}
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(dW))) = bk + 1
bk:
	dX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dX
bj:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dY != 0 {
		goto bl
	}
	dZ = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < bl {
		goto bm
	}
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d0))) = bl + 1
bm:
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d1
bl:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if d2 != 0 {
		goto bn
	}
	d3 = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < bm {
		goto bo
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = bm + 1
bo:
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = d5
bn:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if d6 != 0 {
		goto bp
	}
	d7 = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < bn {
		goto bq
	}
	d8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d8))) = bn + 1
bq:
	d9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d9
bp:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if ea != 0 {
		goto br
	}
	eb = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < bo {
		goto bs
	}
	ec = m.G5
	*(*int32)(unsafe.Add(a, uint32(ec))) = bo + 1
bs:
	ed = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ed
br:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if ee != 0 {
		goto bt
	}
	ef = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < bp {
		goto bu
	}
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(eg))) = bp + 1
bu:
	eh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eh
bt:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if ei != 0 {
		goto bv
	}
	ej = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < bq {
		goto bw
	}
	ek = m.G5
	*(*int32)(unsafe.Add(a, uint32(ek))) = bq + 1
bw:
	el = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = el
bv:
	em = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if em != 0 {
		goto bx
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+36))
	br = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < br {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = br + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ae
bx:
	en = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if en != 0 {
		goto bz
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bs = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bs {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bs + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = af
bz:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if eo != 0 {
		goto bB
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bt = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bt {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bt + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ag
bB:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if ep != 0 {
		goto bD
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bu = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bu {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bu + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ah
bD:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if eq != 0 {
		goto bF
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bv {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bv + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ai
bF:
	er = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if er != 0 {
		goto bH
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bw {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bw + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aj
bH:
	es = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if es != 0 {
		goto bJ
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bx {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bx + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ak
bJ:
	et = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if et != 0 {
		goto bL
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+64))
	by = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < by {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = by + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = al
bL:
	eu = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if eu != 0 {
		goto bN
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bz = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bz {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bz + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = am
bN:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if ev != 0 {
		goto bP
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bA = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bA {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bA + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = an
bP:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if ew != 0 {
		goto bR
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bB {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bB + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ao
bR:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if ex != 0 {
		goto bT
	}
	ey = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < bC {
		goto bU
	}
	ez = m.G5
	*(*int32)(unsafe.Add(a, uint32(ez))) = bC + 1
bU:
	eA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = eA
bT:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if eB != 0 {
		goto bV
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bD {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bD + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ap
bV:
	eC = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if eC != 0 {
		goto bX
	}
	eD = m.G12
	bE = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < bE {
		goto bY
	}
	eE = m.G12
	*(*int32)(unsafe.Add(a, uint32(eE))) = bE + 1
bY:
	eF = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = eF
bX:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if bF != 0 {
		q = bF
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bG {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bG + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = p
	q = p
	goto b
J:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a6 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a6 + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = o
	a7 = o
	goto l
u:
	bI = j + 7675
	goto v
w:
	bJ = 1
	goto x
y:
	bK = j + 95378
	goto z
D:
	fo = m.Env.PyObject_GetAttr(m, g, bP)
	a = m.M
	f = fo
	goto E
F:
	fs = m.Env.PyObject_SetAttr(m, g, bR, f)
	a = m.M
	bT = fs
	goto G
b1:
	if 1073741823 < at {
		e = k
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		ch = au
		goto b2
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		e = k
		goto a
	}
	ch = cg
b2:
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ci
	if ci != 0 {
		e = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = k
	goto a
H:
	if 1073741823 < t {
		e = s
		goto a
	}
	cf = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	if cf != 0 {
		e = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = s
	goto a
I:
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bV {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bV + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bW = b + 68
	bX = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[66])))
	ar = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[67])))
	if ar != fw {
		goto b4
	}
	bY = 24
b5:
	bZ = *(*int32)(unsafe.Add(a, uint32(u+bY)))
	if bZ == 0 {
		goto m
	}
	fz = m.T0[bZ].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, bW, -2147483646, 0)
	a = m.M
	d = fz
b6:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b0 {
		goto n
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b1
	if b1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	k = 197
	if d == 0 {
		e = k
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		at = as
		goto b7
	}
	b2 = as + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = b2
	at = b2
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eZ
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e4
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e6
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e7
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e8
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e9
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fa
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	fB = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[68])))
	if i == 0 {
		goto b1
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b3 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b3 + 1
b8:
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[69])))
	v = m.Env.PyObject_VectorcallMethod(m, fD, b+64, int32(-2147483647), i)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto o
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b5
	if b5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	b6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b6 {
		goto p
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b7
	if b7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		goto q
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b9
	if b9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if v == 0 {
		e = k
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ca {
		goto r
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cb
	if cb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	cc = m.G5
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < cd {
		av = cc
		goto e
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = cd + 1
	av = ce
	goto e
m:
	fA = m.Env.PyObject_VectorcallDict(m, u, bW, int32(-2147483646), int32(0))
	a = m.M
	d = fA
	goto b6
b4:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+85)))
	if fx&8 == 0 {
		goto m
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ar)+28))
	bY = fy
	goto b5
}
func Fn4706(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, er, b, es, et, f, a7, O, eu, ev, ah, a8, a9, ba, bb, bc int32
	var ew, aH, ex, P, bd, be, ey, ez, eA, bf, bg, g, bh, eB, aI, eC int32
	var Q, bi, bj, eD, eE, eF, bk, n, eG, bl, eH, bm, eI, eJ, A, bn int32
	var bo, eK, eL, aJ, aK, bp, bq, br, bs, B, bt, R, bu, bv, c, bw int32
	var bx, by, bz, bA, bB, bC, eM, aL, eN, S, bD, bE, eO, eP, eQ, bF int32
	var l, eR, bG, eS, bH, eT, eU, o, ai, bI, eV, eW, aM, aN, bJ, bK int32
	var bL, bM, C, T, bN, bO, bP, aj, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var eX, aO, eY, U, bY, bZ, eZ, e0, e1, b0, p, e2, b1, e3, b2, e4 int32
	var e5, q, b3, b4, e6, e7, aP, aQ, b5, b6, b7, b8, D, V, b9, ca int32
	var aR, W, cb, cc, cd, ce, e8, e9, ak, cf, cg, ch, ci, cj, ck, cl int32
	var cm, fa, aS, fb, X, cn, co, fc, fd, fe, cp, cq, cr, r, ff, cs int32
	var fg, ct, fh, fi, h, cu, cv, cw, cx, fj, fk, al, cy, aT, cz, cA int32
	var cB, cC, cD, cE, fl, aU, fm, Y, cF, cG, fn, fo, fp, cH, s, fq int32
	var cI, fr, cJ, fs, ft, i, cK, cL, cM, cN, fu, fv, am, cO, aV, cP int32
	var cQ, cR, cS, cT, cU, cV, cW, cX, Z, aa, E, an, cY, cZ, c0, c1 int32
	var c2, t, aW, fw, c3, c4, aX, c5, ab, c6, aY, c7, u, v, aZ, c8 int32
	var fx, a0, fy, ac, c9, da, fz, fA, fB, db, w, fC, dc, fD, dd, fE int32
	var fF, j, de, df, dg, dh, ad, fG, fH, ao, di, a1, dj, dk, dl, dm int32
	var dn, do, fI, a2, fJ, ae, dp, dq, fK, fL, fM, dr, x, fN, ds, fO int32
	var dt, fP, fQ, k, du, dv, dw, dx, a3, fR, fS, ap, dy, a4, dz, dA int32
	var dB, dC, dD, dE, dF, aq, dG, dH, dI, dJ, dK, dL, F, ar, as, fT int32
	var fU, at, dM, dN, dO, dP, dQ, dR, a5, d, e, dS, au, av, aw, ax int32
	var ay, dT, az, dU, dV, dW, dX, dY, dZ, aA, d0, d1, d2, aB, d3, d4 int32
	var d5, aC, d6, d7, d8, aD, aE, aF, d9, ea, y, aG, eb, ec, ed, ee int32
	var G, H, af, I, ef, eg, eh, ei, ej, ek, el, J, K, em, a6, L int32
	var N, en, eo, ep, eq, ag int32
	_ = fU
	z = 0
	er = m.G0
	b = er - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[70])))
	f = Fn4460(m, et, z, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f == z {
		goto aC
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a7 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a7 + 1
aD:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	ah = m.Env.PyObject_VectorcallMethod(m, ev, b+12, int32(-2147483647), O)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto H
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	if ah != 0 {
		goto aE
	}
	d = O
	e = 384
a:
	dS = m.G1
	Fn4470(m, dS+51586, e, dS+1187)
	a = m.M
	a6 = d
I:
	L = 0
	N = a6
J:
	en = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < en {
		goto K
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eo
	if eo != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	if N == 0 {
		ag = L
		goto c
	}
	ep = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ep {
		ag = L
		goto c
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eq
	if eq != 0 {
		ag = L
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	ag = L
c:
	m.G0 = b + 32
	return ag
b:
	em = m.G1
	Fn4470(m, em+51586, K, em+1187)
	a = m.M
	a6 = J
	goto I
L:
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
	J = ek
	K = el
	goto b
f:
	ef = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ef {
		goto M
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eg
	if eg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
M:
	if G == 0 {
		J = H
		K = I
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eh {
		J = H
		K = I
		goto b
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ei
	if ei != 0 {
		J = H
		K = I
		goto b
	}
	ej = G
	ek = H
	el = I
	goto L
N:
	ee = 0
	G = ee
	H = ee
	af = g
	I = 385
	goto f
d:
	if y == 0 {
		goto g
	}
	eb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eb {
		goto g
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ec
	if ec != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	ed = m.G1
	Fn4470(m, ed+51586, aG, ed+1187)
	a = m.M
	a6 = c
	goto I
O:
	d9 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d9 {
		y = aE
		aG = aF
		goto d
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ea
	if ea != 0 {
		y = aE
		aG = aF
		goto d
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	y = aE
	aG = aF
	goto d
h:
	dT = *(*int32)(unsafe.Add(a, uint32(E)+92))
	az = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = aZ
	if az == 0 {
		goto i
	}
	dU = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dU {
		goto i
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dV
	if dV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
i:
	if v == 0 {
		goto j
	}
	dW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dW {
		goto j
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dX
	if dX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if u == 0 {
		goto k
	}
	dY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dY {
		goto k
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dZ
	if dZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aA == 0 {
		goto l
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d0 {
		goto l
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d1
	if d1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
l:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d2
	aB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aB == d2 {
		goto m
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d3 {
		goto m
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d4
	if d4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
m:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d5
	aC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aC == d5 {
		goto n
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d6 {
		goto n
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = d7
	if d7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
n:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d8
	if aw == d8 {
		y = ax
		aG = ay
		goto d
	}
	aD = aw
	aE = ax
	aF = ay
	goto O
e:
	aw = 0
	ax = au
	ay = av
	goto h
P:
	au = 0
	av = 390
	goto e
Q:
	au = ad
	av = 391
	goto e
o:
	bh = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[72])))
	aI = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[74])))
	eC = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, eB, aI, eC)
	a = m.M
	if Q == 0 {
		goto aF
	}
	bi = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bi {
		n = Q
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bi + 1
	n = Q
R:
	eG = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[75])))
	eH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if bm == 0 {
		goto aG
	}
	eI = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, n, bl)
	a = m.M
	A = eI
aH:
	if A != 0 {
		goto aI
	}
	G = n
	H = 0
	af = g
	I = 385
	goto f
aC:
	bg = m.G1
	Fn4470(m, bg+51586, 382, bg+1187)
	a = m.M
	ag = z
	goto c
aE:
	ba = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ba {
		goto S
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bb
	if bb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
S:
	bc = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[72])))
	aH = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[73])))
	ex = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, ew, aH, ex)
	a = m.M
	if P == 0 {
		goto aJ
	}
	bd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bd {
		g = P
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bd + 1
	g = P
	goto o
aJ:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto T
	}
	ey = m.G15
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_GivenExceptionMatches(m, be, ez)
	a = m.M
	if eA != 0 {
		goto aK
	}
	d = O
	e = 385
	goto a
T:
	bf = Fn4473(m, aH)
	a = m.M
	if bf != 0 {
		g = bf
		goto o
	}
	d = O
	e = 385
	goto a
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aF:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto aL
	}
	eD = m.G15
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_GivenExceptionMatches(m, bj, eE)
	a = m.M
	if eF == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	bk = Fn4473(m, aI)
	a = m.M
	if bk == 0 {
		goto N
	}
	n = bk
	goto R
aG:
	eJ = m.Env.PyObject_GetAttr(m, n, bl)
	a = m.M
	A = eJ
	goto aH
aI:
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bn {
		goto U
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bo
	if bo != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
U:
	eK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eL = m.G21
	if eK == eL {
		goto aM
	}
	B = 0
	bt = b + 16
	R = g
	bu = -2147483647
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	bv = 0
	c = Fn4463(m, R, bt, bu, bv)
	a = m.M
	if B == bv {
		goto p
	}
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bw {
		goto p
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bx
	if bx != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	by = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < by {
		goto V
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bz
	if bz != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
V:
	bA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bA {
		goto W
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bB
	if bB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
W:
	if c != 0 {
		goto aO
	}
	d = 0
	e = 385
	goto a
aM:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bp {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bp + 1
aP:
	bq = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bq {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bq + 1
aQ:
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto X
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bs
	if bs != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
X:
	B = aK
	bt = b + 12
	R = aJ
	bu = 2
	goto aN
aO:
	bC = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[72])))
	aL = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[76])))
	eN = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eM, aL, eN)
	a = m.M
	if S == 0 {
		goto aR
	}
	bD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bD {
		l = S
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bD + 1
	l = S
Y:
	eR = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[77])))
	eS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if bH == 0 {
		goto aS
	}
	eT = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, l, bG)
	a = m.M
	o = eT
aT:
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if o == 0 {
		goto aU
	}
	if 1073741823 < ai {
		goto Z
	}
	bI = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bI
	if bI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	eV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eW = m.G21
	if eV == eW {
		goto aV
	}
	C = 0
	T = o
	bN = b + 16
	bO = -2147483647
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	bP = 0
	aj = Fn4463(m, T, bN, bO, bP)
	a = m.M
	if C == bP {
		goto q
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bQ {
		goto q
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bR
	if bR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	bS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bS {
		goto aa
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bT
	if bT != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aa:
	if aj != 0 {
		goto aX
	}
	d = c
	e = 386
	goto a
aR:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto ab
	}
	eO = m.G15
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_GivenExceptionMatches(m, bE, eP)
	a = m.M
	if eQ != 0 {
		goto aY
	}
	d = c
	e = 386
	goto a
ab:
	bF = Fn4473(m, aL)
	a = m.M
	if bF != 0 {
		l = bF
		goto Y
	}
	d = c
	e = 386
	goto a
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
aS:
	eU = m.Env.PyObject_GetAttr(m, l, bG)
	a = m.M
	o = eU
	goto aT
ac:
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an
	if aa == an {
		goto r
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cY {
		goto r
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cZ
	if cZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
r:
	if Z == 0 {
		goto s
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c0 {
		goto s
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c1
	if c1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
s:
	c2 = *(*int32)(unsafe.Add(a, uint32(E)+92))
	t = *(*int32)(unsafe.Add(a, uint32(c2)))
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(c2))) = aW
	if t == aW {
		goto aZ
	}
	fw = m.G5
	if t != fw {
		goto a0
	}
aZ:
	if t == 0 {
		goto t
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c3 {
		goto t
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c4
	if c4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	c7 = 0
	u = c7
	v = c7
	aZ = aW
a1:
	Fn4633(m, E, b+28, b+24, b+20)
	a = m.M
	c8 = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[72])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[78])))
	fy = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, fx, a0, fy)
	a = m.M
	if ac == 0 {
		goto a2
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c9 {
		w = ac
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = c9 + 1
	w = ac
ad:
	fC = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[79])))
	fD = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(fD)+72))
	if dd == 0 {
		goto a3
	}
	fE = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, w, dc)
	a = m.M
	j = fE
a4:
	de = 390
	if j == 0 {
		au = w
		av = de
		goto e
	}
	df = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < df {
		goto ae
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dg
	if dg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ae:
	dh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dh {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dh + 1
a5:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	ao = m.Env.PyObject_VectorcallMethod(m, fH, b+12, int32(-2147483647), ad)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < di {
		goto u
	}
	a1 = di + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	if a1 != 0 {
		dk = a1
		goto a6
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dj {
		goto u
	}
	dk = dj
a6:
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dl
	if dl != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	if ao == 0 {
		au = ad
		av = de
		goto e
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dm {
		goto af
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dn
	if dn != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
af:
	do = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[72])))
	a2 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[78])))
	fJ = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fI, a2, fJ)
	a = m.M
	if ae == 0 {
		goto a7
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dp {
		x = ae
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dp + 1
	x = ae
ag:
	fN = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[81])))
	fO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(fO)+72))
	if dt == 0 {
		goto a8
	}
	fP = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, x, ds)
	a = m.M
	k = fP
a9:
	du = 391
	if k == 0 {
		aw = x
		ax = ad
		ay = du
		goto h
	}
	dv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dv {
		goto ah
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dw
	if dw != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ah:
	dx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dx {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dx + 1
ba:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a3
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	ap = m.Env.PyObject_VectorcallMethod(m, fS, b+12, int32(-2147483647), a3)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dy {
		goto v
	}
	a4 = dy + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		dA = a4
		goto bb
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dz {
		goto v
	}
	dA = dz
bb:
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dB
	if dB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	dC = 0
	if ap == dC {
		aw = dC
		ax = a3
		ay = du
		goto h
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dD {
		goto ai
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dE
	if dE != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ai:
	dF = *(*int32)(unsafe.Add(a, uint32(E)+92))
	aq = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = aZ
	if aq == 0 {
		goto w
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dG {
		goto w
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dH
	if dH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
w:
	if v == 0 {
		goto x
	}
	dI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dI {
		goto x
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dJ
	if dJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	if u == 0 {
		goto y
	}
	dK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dK {
		goto y
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dL
	if dL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+28))
	as = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if as == 0 {
		goto aj
	}
	fT = *(*int32)(unsafe.Add(a, uint32(as)+20))
	if fT == F {
		goto aj
	}
	fU = m.Env.PyException_SetTraceback(m, as, F)
	a = m.M
aj:
	at = *(*int32)(unsafe.Add(a, uint32(E)+88))
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = as
	if at == 0 {
		goto z
	}
	dM = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dM {
		goto z
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dN
	if dN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
z:
	if ar == 0 {
		goto A
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dO {
		goto A
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dP
	if dP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
A:
	if F == 0 {
		goto B
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dQ {
		goto B
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dR
	if dR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
B:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a5
	d = c
	e = 388
	goto a
ak:
	Z = cX
	aa = c
	goto ac
C:
	cX = 0
	goto ak
D:
	ff = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[79])))
	fg = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if ct == 0 {
		goto bc
	}
	fh = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, r, cs)
	a = m.M
	h = fh
bd:
	if h != 0 {
		goto be
	}
	aD = r
	aE = 0
	aF = 390
	goto O
aU:
	if 1073741823 < ai {
		J = c
		K = 386
		goto b
	}
	cq = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cq
	cr = 386
	if cq != 0 {
		J = c
		K = cr
		goto b
	}
	ej = l
	ek = c
	el = cr
	goto L
aV:
	aM = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bJ {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bJ + 1
bf:
	bK = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bK {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bK + 1
bg:
	bL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bL {
		goto al
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bM
	if bM != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
al:
	C = aN
	T = aM
	bN = b + 12
	bO = 2
	goto aW
aX:
	bU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bU {
		goto am
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bV
	if bV != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
am:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bW + 1
bh:
	bX = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[72])))
	aO = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[74])))
	eY = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, eX, aO, eY)
	a = m.M
	if U == 0 {
		goto bi
	}
	bY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bY {
		p = U
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bY + 1
	p = U
an:
	e2 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[82])))
	e3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if b2 == 0 {
		goto bj
	}
	e4 = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, p, b1)
	a = m.M
	q = e4
bk:
	if q == 0 {
		cX = p
		goto ak
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b3 {
		goto ao
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b4
	if b4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ao:
	e6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e7 = m.G21
	if e6 == e7 {
		goto bl
	}
	D = 0
	V = q
	b9 = b + 16
	ca = -2147483648
bm:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	W = Fn4463(m, V, b9, ca, aR)
	a = m.M
	if D == aR {
		goto E
	}
	cb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cb {
		goto E
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cc
	if cc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
E:
	cd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cd {
		goto ap
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ce
	if ce != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ap:
	if W == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	ak = m.Env.PyObject_VectorcallMethod(m, e9, b+12, int32(-2147483646), int32(0))
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cf {
		goto aq
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	if cg != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	ch = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ch {
		goto ar
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ci
	if ci != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ar:
	if ak != 0 {
		goto bn
	}
	cj = 0
	Z = cj
	aa = cj
	goto ac
bi:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto bo
	}
	eZ = m.G15
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_GivenExceptionMatches(m, bZ, e0)
	a = m.M
	if e1 == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	b0 = Fn4473(m, aO)
	a = m.M
	if b0 == 0 {
		goto C
	}
	p = b0
	goto an
bj:
	e5 = m.Env.PyObject_GetAttr(m, p, b1)
	a = m.M
	q = e5
	goto bk
bl:
	aP = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < b5 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b5 + 1
bp:
	b6 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b6 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = b6 + 1
bq:
	b7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b7 {
		goto as
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b8
	if b8 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
as:
	D = aQ
	V = aP
	b9 = b + 12
	ca = 1
	goto bm
bn:
	ck = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ck {
		goto at
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cl
	if cl != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
at:
	cm = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[72])))
	aS = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[78])))
	fb = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, fa, aS, fb)
	a = m.M
	if X == 0 {
		goto br
	}
	cn = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cn {
		r = X
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cn + 1
	r = X
	goto D
br:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto au
	}
	fc = m.G15
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_GivenExceptionMatches(m, co, fd)
	a = m.M
	if fe != 0 {
		goto bs
	}
	d = c
	e = 390
	goto a
au:
	cp = Fn4473(m, aS)
	a = m.M
	if cp != 0 {
		r = cp
		goto D
	}
	d = c
	e = 390
	goto a
bs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
bc:
	fi = m.Env.PyObject_GetAttr(m, r, cs)
	a = m.M
	h = fi
	goto bd
be:
	cu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cu {
		goto av
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cv
	if cv != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
av:
	cw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cw {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cw + 1
bt:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cx
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	al = m.Env.PyObject_VectorcallMethod(m, fk, b+12, int32(-2147483647), cx)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cy {
		goto F
	}
	aT = cy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		cA = aT
		goto bu
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cz {
		goto F
	}
	cA = cz
bu:
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cB
	if cB != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	if al == 0 {
		d = c
		e = 390
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cC {
		goto aw
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cD
	if cD != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aw:
	cE = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[72])))
	aU = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[78])))
	fm = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fl, aU, fm)
	a = m.M
	if Y == 0 {
		goto bv
	}
	cF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cF {
		s = Y
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cF + 1
	s = Y
ax:
	fq = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[81])))
	fr = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if cJ == 0 {
		goto bw
	}
	fs = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, s, cI)
	a = m.M
	i = fs
bx:
	if i != 0 {
		goto by
	}
	G = 0
	H = c
	af = s
	I = 391
	goto f
bv:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto ay
	}
	fn = m.G15
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_GivenExceptionMatches(m, cG, fo)
	a = m.M
	if fp != 0 {
		goto bz
	}
	d = c
	e = 391
	goto a
ay:
	cH = Fn4473(m, aU)
	a = m.M
	if cH != 0 {
		s = cH
		goto ax
	}
	d = c
	e = 391
	goto a
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bw:
	ft = m.Env.PyObject_GetAttr(m, s, cI)
	a = m.M
	i = ft
	goto bx
by:
	cK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cK {
		goto az
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cL
	if cL != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
az:
	cM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cM {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cM + 1
bA:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cN
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	am = m.Env.PyObject_VectorcallMethod(m, fv, b+12, int32(-2147483647), cN)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cO {
		goto G
	}
	aV = cO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		cQ = aV
		goto bB
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cP {
		goto G
	}
	cQ = cP
bB:
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cR
	if cR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	if am == 0 {
		d = c
		e = 391
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cS {
		goto aA
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cT
	if cT != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aA:
	cU = m.G5
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < cV {
		L = cU
		N = c
		goto J
	}
	cW = m.G5
	*(*int32)(unsafe.Add(a, uint32(cW))) = cV + 1
	L = cW
	N = c
	goto J
a0:
	aX = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < c5 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = c5 + 1
bC:
	ab = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if ab != 0 {
		goto bD
	}
	aY = 0
aB:
	u = aY
	v = aX
	aZ = t
	goto a1
bD:
	c6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c6 {
		aY = ab
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = c6 + 1
	aY = ab
	goto aB
a2:
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		goto bE
	}
	fz = m.G15
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_GivenExceptionMatches(m, da, fA)
	a = m.M
	if fB == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	db = Fn4473(m, a0)
	a = m.M
	if db == 0 {
		goto P
	}
	w = db
	goto ad
a3:
	fF = m.Env.PyObject_GetAttr(m, w, dc)
	a = m.M
	j = fF
	goto a4
a7:
	dq = m.Env.PyErr_Occurred(m)
	a = m.M
	if dq == 0 {
		goto bF
	}
	fK = m.G15
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_GivenExceptionMatches(m, dq, fL)
	a = m.M
	if fM == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	dr = Fn4473(m, a2)
	a = m.M
	if dr == 0 {
		goto Q
	}
	x = dr
	goto ag
a8:
	fQ = m.Env.PyObject_GetAttr(m, x, ds)
	a = m.M
	k = fQ
	goto a9
}
func Fn5071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dA, c, aX, dB, ao, aY, aB, aZ, aC, a0, dC, dD, aD, a1, aE, a2 int32
	var ap, dE, dF, dG, dH, dI, a3, aF, aG, a4, dJ, a5, a6, aH, L, N int32
	var dK, dL, dM, dN, a7, b, a8, i, dO, dP, dQ, a9, dR, ba, dS, dT int32
	var E, j, bb, bc, dU, dV, dW, dX, bd, be, dY, aI, dZ, U, bf, bg int32
	var d0, d1, d2, bh, v, d3, bi, d4, bj, d5, d6, F, aJ, bk, bl, bm int32
	var bn, bo, d7, bp, d8, bq, d9, ea, C, eb, br, ec, bs, ed, ee, G int32
	var bt, k, bu, bv, bw, bx, ef, eg, eh, ei, by, bz, ej, aK, ek, V int32
	var bA, bB, el, em, en, bC, w, eo, bD, ep, bE, eq, er, H, bF, bG int32
	var bH, bI, bJ, es, bK, et, bL, eu, ev, o, ew, bM, bN, ex, ey, ez int32
	var bO, eA, bP, aq, bQ, bR, eB, bS, eC, bT, eD, eE, aL, bU, bV, d int32
	var bW, eF, eG, eH, bX, eI, aM, eJ, W, bY, bZ, eK, eL, eM, b0, eN int32
	var ar, b1, x, eO, b2, eP, b3, eQ, eR, y, b4, b5, eS, eT, aN, aO int32
	var b6, b7, b8, b9, ca, O, X, cb, p, cc, cd, ce, cf, aP, eU, eV int32
	var eW, eX, cg, ch, ci, cj, ck, cl, eY, aQ, eZ, Y, cm, cn, e0, e1 int32
	var e2, co, z, e3, cp, e4, cq, e5, e6, A, cr, cs, e7, e8, aR, aS int32
	var ct, cu, cv, cw, cx, Z, P, cy, q, cz, cA, cB, cC, e9, fa, fb int32
	var fc, cD, cE, cF, cG, cH, cI, fd, fe, Q, cJ, cK, as, cL, cM, ff int32
	var aT, fg, cN, fh, fi, aU, fj, fk, fl, cO, fm, fn, fo, fp, aV, cP int32
	var I, cQ, fq, cR, fr, cS, fs, ft, D, fu, cT, fv, cU, fw, fx, J int32
	var B, cV, cW, cX, cY, aa, r, s, t, u, cZ, c0, ab, ac, ad, c1 int32
	var K, c2, fy, c3, fz, c4, fA, fB, l, fC, c5, fD, c6, fE, fF, fG int32
	var fH, fI, fJ, c7, fK, fL, fM, c8, c9, da, db, dc, ae, af, ag, ah int32
	var dd, de, ai, aj, ak, at, au, av, df, dg, n, dh, di, al, R, S int32
	var T, dj, dk, dl, dm, dn, g, h, do, e, f, dp, dq, aw, dr, ds int32
	var ax, dt, du, am, ay, fN, fO, fP, az, dv, dw, aA, dx, dy, dz, an int32
	var fQ int64
	var fR, fS, aW, fT float64
	_, _ = dG, fP
	dA = m.G0
	c = dA - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	aX = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dB
	fQ = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fQ
	if l3 == 0 {
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto f
	}
	if ao == 0 {
		goto t
	}
	aY = l1 + l2<<2
	switch l2 {
	case 0:
		goto an
	case 1:
		goto u
	case 2:
		goto ao
	default:
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 79267
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ap + 4379
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ap + 24961
	dE = m.G10
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, ap+94797, c)
	a = m.M
g:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if aA == 0 {
		goto m
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dx {
		goto m
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dy
	if dy != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
m:
	dz = m.G1
	Fn4859(m, dz+78993, 1000, dz+1878)
	a = m.M
	an = 0
h:
	m.G0 = c + 80
	return an
f:
	az = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if az == 0 {
		goto g
	}
	dv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dv {
		goto g
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dw
	if dw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = am
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ay + 79267
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ay + 4379
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ay + 24961
	fN = m.G10
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_Format(m, fO, ay+94797, c+32)
	a = m.M
	goto f
aq:
	am = L + 2
	goto d
ar:
	am = L + 3
	goto d
i:
	b = *(*int32)(unsafe.Add(a, uint32(c)+76))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a8 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = a8 + 1
as:
	i = *(*int32)(unsafe.Add(a, uint32(c)+72))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dP = m.G34
	if dO != dP {
		goto at
	}
	dQ = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[86])))
	dR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(dR)+72))
	if ba == 0 {
		goto au
	}
	dS = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, i, a9)
	a = m.M
	E = dS
av:
	if E != 0 {
		goto aw
	}
	g = b
	h = 1003
a:
	do = m.G1
	Fn4859(m, do+78993, h, do+1878)
	a = m.M
	e = 0
	f = g
b:
	dp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dp {
		goto v
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dq
	if dq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if aw == 0 {
		goto n
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dr {
		goto n
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ds
	if ds != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
n:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ax == 0 {
		an = e
		goto h
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dt {
		an = e
		goto h
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = du
	if du != 0 {
		an = e
		goto h
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	an = e
	goto h
w:
	a3 = (2 - l2) & 3
	if a3 == 0 {
		aH = l2
		goto ax
	}
	aF = l2
	aG = c + 72 + l2<<2
	a4 = a3
ay:
	dJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if dJ == 0 {
		am = aF
		goto d
	}
	a5 = aF + 1
	a6 = a4 + -1
	if a6 != 0 {
		aF = a5
		aG = aG + 4
		a4 = a6
		goto ay
	}
	aH = a5
ax:
	if uint32(l2+1) < 3 {
		goto i
	}
	L = aH
	N = c + 72 + aH<<2
az:
	dK = *(*int32)(unsafe.Add(a, uint32(N)))
	if dK == 0 {
		am = L
		goto d
	}
	dL = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if dL != 0 {
		goto aA
	}
	am = L + 1
	goto d
an:
	dH = m.G1
	dI = Fn4959(m, l3, aY, c+56, c+72, l2, ao, dH+79267)
	a = m.M
	if dI < 0 {
		goto f
	}
	goto w
t:
	if l2 != 2 {
		goto ap
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a1 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a1 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a2 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a2 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aE
	goto i
u:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a0 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aC
	dC = m.G1
	dD = Fn4959(m, l3, aY, c+56, c+72, l2, ao, dC+79267)
	a = m.M
	if dD < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto w
ao:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aZ {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = aZ + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aB
	goto u
aA:
	dM = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if dM == 0 {
		goto aq
	}
	dN = *(*int32)(unsafe.Add(a, uint32(N+12)))
	if dN == 0 {
		goto ar
	}
	a7 = L + 4
	if a7 != 2 {
		L = a7
		N = N + 16
		goto az
	}
	goto i
x:
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
	g = dm
	h = dn
	goto a
j:
	dj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dj {
		g = S
		h = T
		goto a
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dk
	if dk != 0 {
		g = S
		h = T
		goto a
	}
	dl = R
	dm = S
	dn = T
	goto x
e:
	dh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dh {
		goto y
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = di
	if di != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		e = n
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = al + 1
	if al == 1073741823 {
		e = n
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		e = n
		f = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	e = n
	f = b
	goto b
z:
	df = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < df {
		g = au
		h = av
		goto a
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dg
	if dg != 0 {
		g = au
		h = av
		goto a
	}
	dl = at
	dm = au
	dn = av
	goto x
k:
	if ai == 0 {
		g = aj
		h = ak
		goto a
	}
	at = ai
	au = aj
	av = ak
	goto z
o:
	dd = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dd {
		ai = af
		aj = ag
		ak = ah
		goto k
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = de
	if de != 0 {
		ai = af
		aj = ag
		ak = ah
		goto k
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	ai = af
	aj = ag
	ak = ah
	goto k
A:
	ae = da
	af = 0
	ag = db
	ah = dc
	goto o
B:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if c1 == 0 {
		goto aF
	}
	if 1073741823 < K {
		goto C
	}
	c2 = K + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c2
	if c2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	fy = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[87])))
	fz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(fz)+72))
	if c4 == 0 {
		goto aG
	}
	fA = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, i, c3)
	a = m.M
	l = fA
aH:
	if l != 0 {
		goto aI
	}
	g = b
	h = 1003
	goto a
l:
	if ab == 0 {
		g = ac
		h = ad
		goto a
	}
	ae = ab
	af = 0
	ag = ac
	ah = ad
	goto o
at:
	be = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[88])))
	aI = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[89])))
	dZ = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, dY, aI, dZ)
	a = m.M
	if U == 0 {
		goto aJ
	}
	bf = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bf {
		v = U
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bf + 1
	v = U
D:
	d3 = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[90])))
	d4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if bj == 0 {
		goto aK
	}
	d5 = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, v, bi)
	a = m.M
	F = d5
aL:
	aJ = 0
	if F != 0 {
		goto aM
	}
	r = v
	s = aJ
	t = b
	u = 1004
c:
	cZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cZ {
		ab = s
		ac = t
		ad = u
		goto l
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c0
	if c0 != 0 {
		ab = s
		ac = t
		ad = u
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	ab = s
	ac = t
	ad = u
	goto l
au:
	dT = m.Env.PyObject_GetAttr(m, i, a9)
	a = m.M
	E = dT
	goto av
aw:
	j = Fn5072(m, E, b)
	a = m.M
	if j == 0 {
		R = E
		S = b
		T = 1003
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bb {
		goto E
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bc
	if bc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
E:
	dU = m.G12
	if j == dU {
		goto F
	}
	dV = m.G11
	if j == dV {
		goto F
	}
	dW = m.G5
	if j != dW {
		goto aN
	}
F:
	dX = m.G12
	c1 = base.B2i32(j == dX)
	goto B
aN:
	bd = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= bd {
		c1 = bd
		goto B
	}
	ab = j
	ac = b
	ad = 1003
	goto l
aJ:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto G
	}
	d0 = m.G15
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_GivenExceptionMatches(m, bg, d1)
	a = m.M
	if d2 != 0 {
		goto aO
	}
	g = b
	h = 1004
	goto a
G:
	bh = Fn4855(m, aI)
	a = m.M
	if bh != 0 {
		v = bh
		goto D
	}
	g = b
	h = 1004
	goto a
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
aK:
	d6 = m.Env.PyObject_GetAttr(m, v, bi)
	a = m.M
	F = d6
	goto aL
aM:
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bk {
		goto H
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bl
	if bl != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	bm = m.Env.PyObject_IsInstance(m, b, F)
	a = m.M
	if bm == -1 {
		R = F
		S = b
		T = 1004
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bn {
		goto I
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bo
	if bo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
I:
	if bm == 0 {
		goto aP
	}
	d7 = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[86])))
	d8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(d8)+72))
	if bq == 0 {
		goto aQ
	}
	d9 = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, i, bp)
	a = m.M
	C = d9
aR:
	if C != 0 {
		goto aS
	}
	g = b
	h = 1005
	goto a
J:
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if cP == 0 {
		goto aT
	}
	if 1073741823 < I {
		goto K
	}
	cQ = I + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cQ
	if cQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	fq = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[87])))
	fr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if cS == 0 {
		goto aU
	}
	fs = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, i, cR)
	a = m.M
	D = fs
aV:
	if D != 0 {
		goto aW
	}
	g = b
	h = 1006
	goto a
aP:
	bz = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[88])))
	aK = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[89])))
	ek = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, ej, aK, ek)
	a = m.M
	if V == 0 {
		goto aX
	}
	bA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bA {
		w = V
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bA + 1
	w = V
L:
	eo = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[91])))
	ep = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if bE == 0 {
		goto aY
	}
	eq = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, w, bD)
	a = m.M
	H = eq
aZ:
	if H != 0 {
		goto a0
	}
	R = w
	S = b
	T = 1007
	goto j
aQ:
	ea = m.Env.PyObject_GetAttr(m, i, bp)
	a = m.M
	C = ea
	goto aR
aS:
	eb = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[92])))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(ec)+72))
	if bs == 0 {
		goto a1
	}
	ed = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, b, br)
	a = m.M
	G = ed
a2:
	bt = 1005
	if G == 0 {
		r = C
		s = aJ
		t = b
		u = bt
		goto c
	}
	k = Fn5072(m, C, G)
	a = m.M
	if k != 0 {
		goto a3
	}
	r = C
	s = G
	t = b
	u = bt
	goto c
a1:
	ee = m.Env.PyObject_GetAttr(m, b, br)
	a = m.M
	G = ee
	goto a2
a3:
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bu {
		goto M
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bv
	if bv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
M:
	bw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bw {
		goto N
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bx
	if bx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
N:
	ef = m.G12
	if k == ef {
		goto O
	}
	eg = m.G11
	if k == eg {
		goto O
	}
	eh = m.G5
	if k != eh {
		goto a4
	}
O:
	ei = m.G12
	cP = base.B2i32(k == ei)
	goto J
a4:
	by = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= by {
		cP = by
		goto J
	}
	ai = k
	aj = b
	ak = 1005
	goto k
aX:
	bB = m.Env.PyErr_Occurred(m)
	a = m.M
	if bB == 0 {
		goto P
	}
	el = m.G15
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_GivenExceptionMatches(m, bB, em)
	a = m.M
	if en != 0 {
		goto a5
	}
	g = b
	h = 1007
	goto a
P:
	bC = Fn4855(m, aK)
	a = m.M
	if bC != 0 {
		w = bC
		goto L
	}
	g = b
	h = 1007
	goto a
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aY:
	er = m.Env.PyObject_GetAttr(m, w, bD)
	a = m.M
	H = er
	goto aZ
a0:
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bF {
		goto Q
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bG
	if bG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Q:
	bH = m.Env.PyObject_IsInstance(m, b, H)
	a = m.M
	if bH == -1 {
		r = H
		s = aJ
		t = b
		u = 1007
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bI {
		goto R
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bJ
	if bJ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
R:
	if bH == 0 {
		d = b
		goto p
	}
	es = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[93])))
	et = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(et)+72))
	if bL == 0 {
		goto a6
	}
	eu = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, b, bK)
	a = m.M
	o = eu
a7:
	if o != 0 {
		goto a8
	}
	g = b
	h = 1007
	goto a
p:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eF = m.G33
	if bW == eF {
		goto a9
	}
	eG = m.G33
	eH = m.Env.PyType_IsSubtype(m, bW, eG)
	a = m.M
	if eH == 0 {
		goto ba
	}
a9:
	bX = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[88])))
	aM = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[94])))
	eJ = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eI, aM, eJ)
	a = m.M
	if W == 0 {
		goto bb
	}
	bY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bY {
		x = W
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bY + 1
	x = W
S:
	eO = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[95])))
	eP = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(eP)+72))
	if b3 == 0 {
		goto bc
	}
	eQ = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, x, b2)
	a = m.M
	y = eQ
bd:
	if y != 0 {
		goto be
	}
	da = x
	db = d
	dc = 1010
	goto A
a6:
	ev = m.Env.PyObject_GetAttr(m, b, bK)
	a = m.M
	o = ev
	goto a7
a8:
	ew = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[96])))
	if o != bM {
		goto bf
	}
	aq = 1
q:
	bQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bQ {
		goto T
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bR
	if bR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	if aq == 0 {
		d = b
		goto p
	}
	eB = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[97])))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(eC)+72))
	if bT == 0 {
		goto bg
	}
	eD = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, b, bS)
	a = m.M
	aL = eD
bh:
	if aL != 0 {
		goto bi
	}
	g = b
	h = 1008
	goto a
bf:
	bN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ex = m.G34
	if bN == ex {
		ey = *(*int32)(unsafe.Add(a, uint32(o)+8))
		aq = ey & 1
		goto q
	}
	ez = m.G33
	if bN == ez {
		fR = *(*float64)(unsafe.Add(a, uint32(o)+8))
		aq = base.F64_eq(fR, float64(0))
		goto q
	}
	bO = 0
	eA = m.Env.PyObject_RichCompare(m, o, bM, int32(2))
	a = m.M
	bP = Fn4966(m, eA)
	a = m.M
	if bO <= bP {
		aq = bP
		goto q
	}
	r = o
	s = bO
	t = b
	u = 1007
	goto c
bg:
	eE = m.Env.PyObject_GetAttr(m, b, bS)
	a = m.M
	aL = eE
	goto bh
bi:
	bU = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bU {
		goto U
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bV
	if bV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
U:
	d = aL
	goto p
ba:
	eN = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[98])))
	b1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b1 {
		e = ar
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = b1 + 1
	e = ar
	f = d
	goto b
bb:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto V
	}
	eK = m.G15
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_GivenExceptionMatches(m, bZ, eL)
	a = m.M
	if eM != 0 {
		goto bj
	}
	g = d
	h = 1010
	goto a
V:
	b0 = Fn4855(m, aM)
	a = m.M
	if b0 != 0 {
		x = b0
		goto S
	}
	g = d
	h = 1010
	goto a
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
bc:
	eR = m.Env.PyObject_GetAttr(m, x, b2)
	a = m.M
	y = eR
	goto bd
be:
	b4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b4 {
		goto W
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b5
	if b5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
W:
	eS = *(*int32)(unsafe.Add(a, uint32(y)+4))
	eT = m.G21
	if eS == eT {
		goto bk
	}
	ca = c + 60
	O = 0
	X = y
	cb = -2147483647
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = O
	p = Fn4845(m, X, ca, cb)
	a = m.M
	if O == 0 {
		goto r
	}
	cc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cc {
		goto r
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cd
	if cd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
r:
	ce = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ce {
		goto X
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cf
	if cf != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
X:
	aP = 1010
	if p == 0 {
		g = d
		h = aP
		goto a
	}
	eU = m.G12
	if p == eU {
		goto Y
	}
	eV = m.G11
	if p == eV {
		goto Y
	}
	eW = m.G5
	if p != eW {
		goto bm
	}
Y:
	eX = m.G12
	ci = base.B2i32(p == eX)
bn:
	cj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cj {
		goto Z
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ck
	if ck != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	if ci != 0 {
		goto aa
	}
	cl = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[88])))
	aQ = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[94])))
	eZ = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, eY, aQ, eZ)
	a = m.M
	if Y == 0 {
		goto bo
	}
	cm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cm {
		z = Y
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cm + 1
	z = Y
ab:
	e3 = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[99])))
	e4 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(e4)+72))
	if cq == 0 {
		goto bp
	}
	e5 = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, z, cp)
	a = m.M
	A = e5
bq:
	if A != 0 {
		goto br
	}
	R = z
	S = d
	T = 1010
	goto j
bk:
	aN = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < b6 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = b6 + 1
bs:
	b7 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < b7 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = b7 + 1
bt:
	b8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b8 {
		goto ac
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b9
	if b9 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ac:
	ca = c + 56
	O = aO
	X = aN
	cb = 2
	goto bl
bm:
	cg = 0
	ch = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if cg <= ch {
		ci = ch
		goto bn
	}
	r = p
	s = cg
	t = d
	u = 1010
	goto c
aa:
	ff = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[100])))
	fg = m.G12
	if aT == d {
		e = fg
		f = d
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fh = m.G33
	if cN != fh {
		goto bu
	}
	fS = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aW = fS
ad:
	fk = m.G11
	fl = m.G12
	if base.F64_eq(aW, float64(0)) != 0 {
		goto bv
	}
	cO = fk
bw:
	e = cO
	f = d
	goto b
bo:
	cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cn == 0 {
		goto bx
	}
	e0 = m.G15
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_GivenExceptionMatches(m, cn, e1)
	a = m.M
	if e2 == 0 {
		g = d
		h = aP
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	co = Fn4855(m, aQ)
	a = m.M
	if co == 0 {
		g = d
		h = aP
		goto a
	}
	z = co
	goto ab
bp:
	e6 = m.Env.PyObject_GetAttr(m, z, cp)
	a = m.M
	A = e6
	goto bq
br:
	cr = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cr {
		goto ae
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cs
	if cs != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ae:
	e7 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	e8 = m.G21
	if e7 == e8 {
		goto by
	}
	cx = c + 60
	Z = A
	P = 0
	cy = -2147483647
bz:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = P
	q = Fn4845(m, Z, cx, cy)
	a = m.M
	if P == 0 {
		goto s
	}
	cz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cz {
		goto s
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cA
	if cA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
s:
	cB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cB {
		goto af
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cC
	if cC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
af:
	if q != 0 {
		goto bA
	}
	g = d
	h = 1010
	goto a
by:
	aR = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ct {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ct + 1
bB:
	cu = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cu {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cu + 1
bC:
	cv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cv {
		goto ag
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cw
	if cw != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ag:
	cx = c + 56
	Z = aR
	P = aS
	cy = 2
	goto bz
bA:
	e9 = m.G12
	if q == e9 {
		goto ah
	}
	fa = m.G11
	if q == fa {
		goto ah
	}
	fb = m.G5
	if q != fb {
		goto bD
	}
ah:
	fc = m.G12
	cF = base.B2i32(q == fc)
bE:
	cG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cG {
		goto ai
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cH
	if cH != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ai:
	if cF != 0 {
		goto aa
	}
	cI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cI {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cI + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i
	Q = m.Env.PyObject_VectorcallMethod(m, fe, c+56, int32(-2147483646), int32(0))
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cJ {
		goto aj
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cK
	if cK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aj:
	if Q != 0 {
		goto bG
	}
	g = d
	h = 1015
	goto a
bD:
	cD = 0
	cE = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if cD <= cE {
		cF = cE
		goto bE
	}
	r = q
	s = cD
	t = d
	u = 1010
	goto c
bG:
	as = Fn5072(m, i, Q)
	a = m.M
	if as == 0 {
		r = Q
		s = 0
		t = d
		u = 1015
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cL {
		e = as
		f = d
		goto b
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cM
	if cM != 0 {
		e = as
		f = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	e = as
	f = d
	goto b
ak:
	if aV != 0 {
		e = aV
		f = d
		goto b
	}
	g = d
	h = 1013
	goto a
bH:
	fp = m.Env.PyObject_RichCompare(m, aT, d, int32(2))
	a = m.M
	aV = fp
	goto ak
bI:
	fm = m.G33
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+100))
	fo = m.T0[fn].(func(*base.Module, int32, int32, int32) int32)(m, aT, d, 2)
	a = m.M
	aV = fo
	goto ak
bu:
	fi = m.G34
	if cN != fi {
		goto bH
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aU&1 != 0 {
		aW = float64(0)
		goto ad
	}
	if 15 < uint32(aU) {
		goto bI
	}
	fj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aW = base.F64_convert_i32_s(fj * (1 - aU&2))
	goto ad
bv:
	cO = fl
	goto bw
aW:
	fu = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[102])))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(fv)+72))
	if cU == 0 {
		goto bJ
	}
	fw = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, b, cT)
	a = m.M
	J = fw
bK:
	if J != 0 {
		goto bL
	}
	at = D
	au = b
	av = 1006
	goto z
aT:
	if I <= 1073741823 {
		goto bM
	}
	e = k
	f = b
	goto b
aU:
	ft = m.Env.PyObject_GetAttr(m, i, cR)
	a = m.M
	D = ft
	goto aV
bM:
	*(*int32)(unsafe.Add(a, uint32(k))) = I + 1
	if I == 1073741823 {
		e = k
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	if I != 0 {
		e = k
		f = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = k
	f = b
	goto b
bJ:
	fx = m.Env.PyObject_GetAttr(m, b, cT)
	a = m.M
	J = fx
	goto bK
bL:
	B = Fn5072(m, D, J)
	a = m.M
	if B == 0 {
		ae = J
		af = D
		ag = b
		ah = 1006
		goto o
	}
	cV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cV {
		goto al
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cW
	if cW != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
al:
	cX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cX {
		goto am
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cY
	if cY != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
am:
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aa {
		e = B
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aa + 1
	if aa == 1073741823 {
		e = B
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aa
	if aa != 0 {
		e = B
		f = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	e = B
	f = b
	goto b
aI:
	fC = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[103])))
	fD = m.G12
	if l == c5 {
		n = fD
		goto e
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fE = m.G34
	if c6 != fE {
		goto bN
	}
	fF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	fG = m.G11
	if fF&-6 != 8 {
		n = fG
		goto e
	}
	fH = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fI = m.G11
	fJ = m.G12
	if fH == 1 {
		goto bO
	}
	c7 = fI
bP:
	n = c7
	goto e
aF:
	if 1073741823 < K {
		e = j
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
	if K == 1073741823 {
		e = j
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
		e = j
		f = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = j
	f = b
	goto b
aG:
	fB = m.Env.PyObject_GetAttr(m, i, c3)
	a = m.M
	l = fB
	goto aH
bN:
	fK = m.G33
	if c6 != fK {
		goto bQ
	}
	fT = *(*float64)(unsafe.Add(a, uint32(l)+8))
	fL = m.G11
	fM = m.G12
	if base.F64_eq(fT, float64(1)) != 0 {
		goto bR
	}
	c8 = fL
bS:
	n = c8
	goto e
bO:
	c7 = fJ
	goto bP
bQ:
	c9 = m.Env.PyObject_RichCompare(m, l, c5, int32(2))
	a = m.M
	if c9 != 0 {
		n = c9
		goto e
	}
	da = l
	db = b
	dc = 1003
	goto A
bR:
	c8 = fM
	goto bS
}
func Fn6466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ez, b, bz, eA, aV, aW, bA, aX, bB, aY, eB, eC, bC, eD, bD, eE int32
	var bE, aZ, eF, av, eG, eH, eI, aw, bF, bG, ax, bH, a0, a1, bI, eJ int32
	var bJ, eK, bK, i, c, L, bL, eL, eM, N, eN, bM, bN, bO, eO, eP int32
	var eQ, ay, bP, bQ, bR, eR, bS, eS, bT, eT, eU, x, bU, eV, eW, O int32
	var a2, bV, bW, bX, bY, bZ, b0, X, eX, eY, b1, b2, eZ, e0, b3, e1 int32
	var b4, e2, b5, e3, b6, e4, e5, P, b7, e, s, e6, a3, y, e7, b8 int32
	var a4, b9, a5, ca, e8, a6, l, n, d, Q, cb, cc, e9, fa, f, cd int32
	var ce, cf, cg, ch, ci, cj, fb, fc, fd, ck, a7, fe, ff, o, cl, cm int32
	var cn, az, co, fg, fh, cp, cq, a8, z, cr, fi, cs, fj, ct, fk, fl int32
	var cu, cv, cw, fm, fn, R, cx, aA, cy, cz, cA, cB, cC, cD, cE, a9 int32
	var fo, fp, p, cF, cG, cH, aB, cI, fq, fr, cJ, cK, cL, ba, cM, cN int32
	var bb, cO, cP, cQ, fs, cR, ft, fu, cS, t, u, aC, cT, cU, A, B int32
	var Y, aD, cV, cW, v, bc, cX, S, cY, T, cZ, q, g, c0, fv, bd int32
	var fw, Z, c1, c2, fx, fy, fz, c3, h, fA, fB, fC, fD, c4, fE, c5 int32
	var be, c6, bf, bg, c7, c8, bh, c9, fF, aa, da, bi, bj, db, fG, dc int32
	var bk, U, fH, fI, fJ, aE, bl, dd, bm, de, fK, df, bn, dg, fL, dh int32
	var ab, bo, fM, aF, di, dj, fN, fO, aG, dk, dl, dm, dn, do, dp, aH int32
	var dq, V, dr, ds, fP, bp, fQ, ac, dt, du, fR, fS, fT, dv, j, fU int32
	var fV, ad, fW, fX, ae, af, dw, dx, bq, br, dy, dz, w, aI, C, aJ int32
	var dA, ag, dB, dC, dD, dE, dF, dG, ah, dH, dI, dJ, k, ai, aK, dK int32
	var dL, dM, r, dN, fY, dO, dP, dQ, bs, dR, aj, dS, bt, dT, ak, al int32
	var dU, dV, dW, dX, aL, dY, dZ, d0, d1, d2, d3, W, aM, aN, fZ, f0 int32
	var aO, d4, d5, d6, d7, d8, d9, bu, D, ea, aP, eb, ec, ed, ee, ef int32
	var eg, am, an, ao, ap, aq, ar, as, at, aQ, eh, ei, bv, bw, bx, ej int32
	var aR, ek, el, aS, em, en, eo, by, E, F, G, H, ep, eq, I, J int32
	var K, er, es, et, eu, aT, ev, ew, aU, ex, ey, au int32
	var f1 int64
	_, _, _, _, _ = eI, eN, eQ, fO, f0
	ez = m.G0
	b = ez - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bz = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eA
	f1 = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f1
	if l3 == 0 {
		goto V
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aV < 0 {
		goto o
	}
	if aV == 0 {
		goto V
	}
	switch l2 {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 64843
	eN = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aC
	}
	bM = N + 7248
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bM
	if l2 < 1 {
		goto aE
	}
	bN = 2
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bN
	if l2 < 1 {
		goto aG
	}
	bO = N + 24961
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bO
	eO = m.G10
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, N+94797, b)
	a = m.M
i:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ay == 0 {
		goto p
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bP {
		goto p
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bQ
	if bQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
p:
	bR = m.G1
	Fn6298(m, bR+64818, 626, bR+1266)
	a = m.M
	au = 0
j:
	m.G0 = b + 112
	return au
k:
	if J == 0 {
		goto q
	}
	er = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < er {
		goto q
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = es
	if es != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	if K == 0 {
		goto r
	}
	et = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < et {
		goto r
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eu
	if eu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
r:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aT == 0 {
		goto s
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ev {
		goto s
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ew
	if ew != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
s:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aU == 0 {
		au = I
		goto j
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ex {
		au = I
		goto j
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ey
	if ey != 0 {
		au = I
		goto j
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	au = I
	goto j
c:
	ep = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ep {
		I = E
		J = F
		K = G
		goto k
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eq
	if eq != 0 {
		I = E
		J = F
		K = G
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	I = E
	J = F
	K = G
	goto k
Y:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aR == 0 {
		goto t
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ek {
		goto t
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = el
	if el != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
t:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aS == 0 {
		goto u
	}
	em = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < em {
		goto u
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = en
	if en != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
u:
	eo = m.G1
	Fn6298(m, eo+64818, ej, eo+1266)
	a = m.M
	by = 0
	if bx == by {
		I = by
		J = bv
		K = bw
		goto k
	}
	E = by
	F = bv
	G = bw
	H = bx
	goto c
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aQ == 0 {
		goto v
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eh {
		goto v
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ei
	if ei != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
v:
	bv = aq
	bw = ar
	bx = as
	ej = at
	goto Y
Z:
	b1 = m.G5
	if i == b1 {
		P = b1
		goto e
	}
	b2 = 0
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[106])))
	b3 = Fn6429(m, i, e0)
	a = m.M
	if b2 <= b3 {
		goto aI
	}
	aq = b2
	ar = i
	as = 0
	at = 628
	goto d
aJ:
	eR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[107])))
	eS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if bT == 0 {
		goto aK
	}
	eT = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, c, bS)
	a = m.M
	x = eT
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	if x != 0 {
		goto aM
	}
	bU = 0
	bv = bU
	bw = i
	bx = bU
	ej = 627
	goto Y
l:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	bL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bL {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bL + 1
aN:
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[108])))
	if eM != 0 {
		goto aJ
	}
	goto Z
V:
	switch l2 + -1 {
	case 0:
		a0 = 0
		goto aa
	case 1:
		goto aO
	default:
		goto aB
	}
o:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aw == 0 {
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bF {
		goto i
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bG
	if bG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto i
W:
	aY = 0
	eB = m.G1
	eC = Fn6398(m, l3, l1+l2<<2, b+64, aY, b+80, l2, aV, eB+64843, aY)
	a = m.M
	if eC < aY {
		goto o
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bC != 0 {
		aZ = bC
		goto aP
	}
	eD = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < bD {
		goto aQ
	}
	eE = m.G5
	*(*int32)(unsafe.Add(a, uint32(eE))) = bD + 1
aQ:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bE
	aZ = bE
aP:
	if l2 != 0 {
		i = aZ
		goto l
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if eF != 0 {
		i = aZ
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av + 64843
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av + 95378
	eG = m.G10
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_Format(m, eH, av+94797, b+32)
	a = m.M
	goto o
X:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bB {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bB + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aX
	goto W
aA:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bA {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bA + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aW
	goto X
aa:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bI {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bI + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1
	if a0 != 0 {
		i = a0
		goto l
	}
	eJ = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < bJ {
		goto aU
	}
	eK = m.G5
	*(*int32)(unsafe.Add(a, uint32(eK))) = bJ + 1
aU:
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bK
	i = bK
	goto l
aO:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bH {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bH + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	a0 = ax
	goto aa
aC:
	bM = N + 7675
	goto aD
aE:
	bN = 1
	goto aF
aG:
	bO = N + 95378
	goto aH
aK:
	eU = m.Env.PyObject_GetAttr(m, c, bS)
	a = m.M
	x = eU
	goto aL
aM:
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[109])))
	O = Fn6279(m, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	a2 = 627
	bV = 0
	if O == 0 {
		aq = bV
		ar = i
		as = 0
		at = a2
		goto d
	}
	bW = Fn6434(m, x, O)
	a = m.M
	if !(0 <= bW) {
		aq = bV
		ar = i
		as = 0
		at = a2
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bX {
		goto ab
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bY
	if bY != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bZ {
		goto ac
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b0
	if b0 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if bW != 0 {
		goto Z
	}
	X = 0
	eX = m.G51
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	Fn6335(m, eY, X, X, X)
	a = m.M
	aq = X
	ar = i
	as = X
	at = a2
	goto d
e:
	b7 = 0
	e = m.Env.PyList_New(m, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	if e != 0 {
		goto aW
	}
	am = P
	an = b7
	ao = 0
	ap = 630
m:
	aq = an
	ar = am
	as = ao
	at = ap
	goto d
aI:
	if b3 == 0 {
		P = i
		goto e
	}
	e1 = m.G5
	b4 = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < b4 {
		goto aX
	}
	e2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e2))) = b4 + 1
aX:
	b5 = *(*int32)(unsafe.Add(a, uint32(i)))
	e3 = m.G5
	if 1073741823 < b5 {
		P = e3
		goto e
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b6
	e4 = m.G5
	if b6 != 0 {
		P = e4
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e5 = m.G5
	P = e5
	goto e
aW:
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(s)+92))
	a3 = e6
aY:
	y = *(*int32)(unsafe.Add(a, uint32(a3)))
	if y == 0 {
		goto aZ
	}
	e7 = m.G5
	if y != e7 {
		goto a0
	}
aZ:
	b8 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if b8 != 0 {
		a3 = b8
		goto aY
	}
	a4 = 0
	a6 = a4
	l = a4
	n = a4
a1:
	d = P
	Q = 0
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cb + 1
a3:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cc
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	f = m.Env.PyObject_VectorcallMethod(m, fa, b+64, int32(-2147483647), cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		goto ad
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ce
	if ce != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if f != 0 {
		goto a4
	}
	A = d
	B = Q
	Y = 632
w:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aD == 0 {
		goto x
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cV {
		goto x
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cW
	if cW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
x:
	v = *(*int32)(unsafe.Add(a, uint32(s)+88))
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	if v != 0 {
		goto a5
	}
	cX = 0
	q = cX
	g = cX
y:
	c0 = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[111])))
	bd = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[112])))
	fw = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fv, bd, fw)
	a = m.M
	if Z == 0 {
		goto a6
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c1 {
		h = Z
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = c1 + 1
	h = Z
ae:
	if g == h {
		aF = 1
		goto z
	}
	fA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+84))
	if -1 < fB {
		goto A
	}
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if fC&64 == 0 {
		goto A
	}
	fD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(fD)+84))
	if -1 < c4 {
		goto af
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if fE&64 == 0 {
		goto af
	}
	c5 = 1
	if g == h {
		aa = c5
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if be == 0 {
		goto a7
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if 1 <= c6 {
		goto a8
	}
	da = 0
a9:
	aF = da
z:
	di = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < di {
		goto ag
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dj
	if dj != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ag:
	if v == 0 {
		goto ah
	}
	fN = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if fN == q {
		goto ah
	}
	fO = m.Env.PyException_SetTraceback(m, v, q)
	a = m.M
ah:
	aG = *(*int32)(unsafe.Add(a, uint32(s)+88))
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = v
	if aG == 0 {
		goto B
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dk {
		goto B
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dl
	if dl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
B:
	if g == 0 {
		goto C
	}
	dm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dm {
		goto C
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dn
	if dn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	if q == 0 {
		goto D
	}
	do = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < do {
		goto D
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dp
	if dp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	if aF == aH {
		D = Y
		goto E
	}
	dq = m.G1
	Fn6298(m, dq+64818, Y, dq+1266)
	a = m.M
	Fn6399(m, s, b+100, b+108, b+104)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dr = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dr {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = dr + 1
ba:
	ds = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[111])))
	bp = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[112])))
	fQ = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, fP, bp, fQ)
	a = m.M
	if ac == 0 {
		goto bb
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dt {
		j = ac
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dt + 1
	j = ac
ai:
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[113])))
	ad = m.Env.PyBytes_Join(m, fV, e)
	a = m.M
	if ad == 0 {
		k = j
		goto b
	}
	fW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fX = m.G21
	if fW == fX {
		goto bc
	}
	w = 0
	aI = b + 68
	C = j
	aJ = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	dA = 0
	ag = Fn6282(m, C, aI, aJ, dA)
	a = m.M
	if w == dA {
		goto G
	}
	dB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dB {
		goto G
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dC
	if dC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
G:
	dD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dD {
		goto aj
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dE
	if dE != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aj:
	dF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dF {
		goto ak
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dG
	if dG != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ak:
	ah = 0
	if ag == ah {
		k = ah
		goto b
	}
	dH = 0
	Fn6335(m, ag, dH, dH, V)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dI {
		k = ah
		goto b
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dJ
	if dJ != 0 {
		k = ah
		goto b
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	k = ah
b:
	ai = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aK
	if k == aK {
		goto H
	}
	dK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dK {
		goto H
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dL
	if dL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	dM = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	r = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(dM))) = dN
	if r == dN {
		goto bd
	}
	fY = m.G5
	if r != fY {
		goto be
	}
bd:
	dO = 0
	if r == dO {
		goto I
	}
	dP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dP {
		goto I
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dQ
	if dQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	dT = 0
	ak = dT
	al = dT
	dU = dO
bf:
	Fn6399(m, ai, b+96, b+92, b+88)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dV {
		goto al
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dW
	if dW != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
al:
	dX = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dU
	if aL == 0 {
		goto J
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dY {
		goto J
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dZ
	if dZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
J:
	if ak == 0 {
		goto K
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < d0 {
		goto K
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = d1
	if d1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
K:
	if al == 0 {
		goto L
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < d2 {
		goto L
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = d3
	if d3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
L:
	W = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aN == 0 {
		goto am
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	if fZ == W {
		goto am
	}
	f0 = m.Env.PyException_SetTraceback(m, aN, W)
	a = m.M
am:
	aO = *(*int32)(unsafe.Add(a, uint32(ai)+88))
	*(*int32)(unsafe.Add(a, uint32(ai)+88)) = aN
	if aO == 0 {
		goto M
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d4 {
		goto M
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = d5
	if d5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
M:
	if aM == 0 {
		goto N
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d6 {
		goto N
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d7
	if d7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
N:
	if W == 0 {
		goto O
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d8 {
		goto O
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d9
	if d9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
O:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bu
	D = 644
E:
	ea = *(*int32)(unsafe.Add(a, uint32(s)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = a6
	if aP == 0 {
		goto P
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eb {
		goto P
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ec
	if ec != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
P:
	if l == 0 {
		goto Q
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ed {
		goto Q
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ee
	if ee != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	if n == 0 {
		am = A
		an = B
		ao = e
		ap = D
		goto m
	}
	ef = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ef {
		am = A
		an = B
		ao = e
		ap = D
		goto m
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eg
	if eg != 0 {
		am = A
		an = B
		ao = e
		ap = D
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	am = A
	an = B
	ao = e
	ap = D
	goto m
a0:
	b9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b9 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = b9 + 1
bg:
	a5 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ca {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ca + 1
bh:
	e8 = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	a6 = y
	l = a5
	n = e8
	goto a1
a:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aC == 0 {
		goto R
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cT {
		goto R
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cU
	if cU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
R:
	A = t
	B = f
	Y = u
	goto w
bi:
	t = bb
	u = 641
	goto a
a4:
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cf {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cf + 1
bj:
	if Q == 0 {
		goto S
	}
	cg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cg {
		goto S
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ch
	if ch != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
S:
	ci = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ci {
		goto an
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cj
	if cj != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fb = m.G5
	if f == fb {
		goto n
	}
	fc = m.G5
	if d != fc {
		goto bk
	}
	fd = *(*int32)(unsafe.Add(a, uint32(c)))
	a9 = fd
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	if 1073741823 < a9 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a9 + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	p = m.Env.PyObject_VectorcallMethod(m, fp, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cF {
		goto ao
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cG
	if cG != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if p != 0 {
		goto bn
	}
	A = d
	B = f
	Y = 638
	goto w
n:
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[113])))
	R = m.Env.PyBytes_Join(m, fn, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	if R != 0 {
		goto bo
	}
	t = d
	u = 642
	goto a
bk:
	ck = Fn6467(m, d, f)
	a = m.M
	if !(0 <= ck) {
		t = d
		u = 633
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if ck == 0 {
		a9 = a7
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	if 1073741823 < a7 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a7 + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	o = m.Env.PyObject_VectorcallMethod(m, ff, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		goto ap
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	if cm != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if o == 0 {
		A = d
		B = f
		Y = 634
		goto w
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	az = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cn <= az {
		goto aq
	}
	if az <= cn>>1 {
		goto aq
	}
	co = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < co {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = co + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = az + 1
	fg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(fg+az<<2))) = o
br:
	cp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cp {
		goto ar
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cq
	if cq != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ar:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a8
	z = Fn6461(m, f, d, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	cr = 635
	if z == a8 {
		t = d
		u = cr
		goto a
	}
	fi = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[115])))
	fj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(fj)+76))
	if ct == 0 {
		goto bs
	}
	fk = m.T0[ct].(func(*base.Module, int32, int32, int32) int32)(m, c, cs, z)
	a = m.M
	cu = fk
bt:
	if cu < 0 {
		t = d
		u = cr
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cv {
		goto n
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cw
	if cw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto n
aq:
	fh = m.Env.PyList_Append(m, e, o)
	a = m.M
	if fh != -1 {
		goto br
	}
	t = d
	u = 634
	goto a
bs:
	fl = m.Env.PyObject_SetAttr(m, c, cs, z)
	a = m.M
	cu = fl
	goto bt
bo:
	cx = *(*int32)(unsafe.Add(a, uint32(s)+92))
	aA = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = a6
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cy
	if aA == cy {
		goto T
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cz {
		goto T
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cA
	if cA != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
T:
	if l == 0 {
		goto U
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cB {
		goto U
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cC
	if cC != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	if n == 0 {
		E = R
		F = f
		G = d
		H = e
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(cD <= 1073741823) {
		E = R
		F = f
		G = d
		H = e
		goto c
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cE
	if cE != 0 {
		E = R
		F = f
		G = d
		H = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	E = R
	F = f
	G = d
	H = e
	goto c
bn:
	cH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cH <= aB {
		goto as
	}
	if aB <= cH>>1 {
		goto as
	}
	cI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cI {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cI + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aB + 1
	fq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(fq+aB<<2))) = p
bv:
	cJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cJ {
		goto at
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cK
	if cK != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cL = m.G5
	if d == cL {
		bb = cL
		goto au
	}
	ba = Fn6461(m, d, f, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	if ba != 0 {
		goto bw
	}
	t = d
	u = 640
	goto a
as:
	fr = m.Env.PyList_Append(m, e, p)
	a = m.M
	if fr != -1 {
		goto bv
	}
	t = d
	u = 638
	goto a
au:
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[106])))
	cQ = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[115])))
	fs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(fs)+76))
	if cR == 0 {
		goto bx
	}
	ft = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, c, cQ, cP)
	a = m.M
	cS = ft
by:
	if 0 <= cS {
		d = bb
		Q = f
		goto a2
	}
	goto bi
bw:
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cM {
		goto av
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cN
	if cN != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bb = ba
	goto au
bx:
	fu = m.Env.PyObject_SetAttr(m, c, cQ, cP)
	a = m.M
	cS = fu
	goto by
a5:
	S = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	cY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cY {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cY + 1
bz:
	T = *(*int32)(unsafe.Add(a, uint32(v)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	if T == 0 {
		q = 0
		g = S
		goto y
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cZ {
		q = T
		g = S
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cZ + 1
	q = T
	g = S
	goto y
a6:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto aw
	}
	fx = m.G15
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_GivenExceptionMatches(m, c2, fy)
	a = m.M
	if fz != 0 {
		goto bA
	}
	D = 643
	goto E
aw:
	c3 = Fn6301(m, bd)
	a = m.M
	if c3 != 0 {
		h = c3
		goto ae
	}
	D = 643
	goto E
bA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
A:
	fM = m.Env.PyErr_GivenExceptionMatches(m, g, h)
	a = m.M
	aF = fM
	goto z
af:
	if c4&67108864 == 0 {
		goto A
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= bi {
		goto bB
	}
	bo = 0
ax:
	aF = bo
	goto z
f:
	da = aa
	goto a9
a7:
	bh = g
bC:
	if bh == 0 {
		goto bD
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(bh)+128))
	if c9 != h {
		bh = c9
		goto bC
	}
	aa = c5
	goto f
a8:
	bf = be + 16
	bg = c6 + -1
bE:
	c7 = *(*int32)(unsafe.Add(a, uint32(bf)))
	c8 = base.B2i32(c7 == h)
	if c7 == h {
		aa = c8
		goto f
	}
	if bg != 0 {
		bf = bf + 4
		bg = bg + -1
		goto bE
	}
	aa = c8
	goto f
bD:
	fF = m.G18
	aa = base.B2i32(h == fF)
	goto f
bB:
	bj = h + 16
	db = bi
bF:
	fG = *(*int32)(unsafe.Add(a, uint32(bj)))
	if g == fG {
		goto bG
	}
	dc = db + -1
	if dc != 0 {
		bj = bj + 4
		db = dc
		goto bF
	}
	bk = 0
bH:
	U = *(*int32)(unsafe.Add(a, uint32(h+16+bk<<2)))
	fH = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+84))
	if -1 < fI {
		goto g
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(U)+87)))
	if fJ&64 == 0 {
		goto g
	}
	aE = 1
	if g == U {
		ab = aE
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if bl == 0 {
		goto bI
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if dd < 1 {
		goto g
	}
	bm = bl + 16
	de = dd
bJ:
	fK = *(*int32)(unsafe.Add(a, uint32(bm)))
	if fK == U {
		ab = aE
		goto h
	}
	df = de + -1
	if df == 0 {
		goto g
	}
	bm = bm + 4
	de = df
	goto bJ
bG:
	bo = 1
	goto ax
h:
	bo = ab
	goto ax
bK:
	ab = 0
	goto h
g:
	dh = bk + 1
	if dh != bi {
		bk = dh
		goto bH
	}
	goto bK
bI:
	bn = g
bL:
	if bn == 0 {
		goto bM
	}
	dg = *(*int32)(unsafe.Add(a, uint32(bn)+128))
	if dg != U {
		bn = dg
		goto bL
	}
	ab = aE
	goto h
bM:
	fL = m.G18
	if U == fL {
		ab = aE
		goto h
	}
	goto g
bb:
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto ay
	}
	fR = m.G15
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_GivenExceptionMatches(m, du, fS)
	a = m.M
	if fT != 0 {
		goto bN
	}
	k = 0
	goto b
ay:
	dv = Fn6301(m, bp)
	a = m.M
	if dv != 0 {
		j = dv
		goto ai
	}
	k = 0
	goto b
bN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bc:
	ae = *(*int32)(unsafe.Add(a, uint32(j)+8))
	af = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dw {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dw + 1
bO:
	dx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dx {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dx + 1
bP:
	bq = 2
	br = b + 64
	dy = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dy {
		w = af
		aI = br
		C = ae
		aJ = bq
		goto F
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dz
	if dz != 0 {
		w = af
		aI = br
		C = ae
		aJ = bq
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	w = af
	aI = br
	C = ae
	aJ = bq
	goto F
be:
	bs = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dR {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dR + 1
bQ:
	aj = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if aj != 0 {
		goto bR
	}
	bt = 0
az:
	ak = bs
	al = bt
	dU = r
	goto bf
bR:
	dS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dS {
		bt = aj
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dS + 1
	bt = aj
	goto az
}
func Fn6472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eT, b, bJ, eU, aA, bK, a1, bL, a2, bM, a3, eV, eW, a4, bN, a5 int32
	var bO, aB, eX, eY, eZ, a6, e0, e1, bP, a7, a8, bQ, e2, bR, bS, a9 int32
	var J, K, e3, e4, e5, e6, bT, ba, d, aC, e7, e8, e9, bU, fa, bV int32
	var fb, fc, F, aD, bb, fd, fe, L, bW, bX, bY, bZ, b0, b1, aE, ff int32
	var fg, fh, bc, b2, fi, fj, bd, be, U, V, W, z, fk, bf, G, fl int32
	var b3, bg, b4, bh, b5, fm, bi, w, x, bj, f, e, h, p, N, b6 int32
	var b7, fn, fo, c, b8, b9, ca, cb, fp, cc, cd, ce, cf, O, cg, ch int32
	var ci, cj, fq, fr, v, ck, cl, cm, cn, A, fs, co, ft, cp, fu, fv int32
	var cq, cr, cs, bk, ct, cu, cv, cw, aF, cx, cy, cz, cA, cB, cC, cD int32
	var fw, fx, cE, cF, cG, cH, fy, X, bl, cI, cJ, P, fz, bm, cK, cL int32
	var H, cM, cN, cO, fA, fB, i, cP, cQ, cR, cS, cT, fC, fD, fE, cU int32
	var cV, cW, cX, fF, Y, bn, cY, cZ, Q, fG, aG, c0, c1, bo, c2, c3 int32
	var bp, c4, c5, c6, c7, c8, fH, c9, fI, fJ, da, db, aH, dc, dd, de int32
	var df, dg, dh, di, bq, dj, dk, dl, aI, aJ, aK, aL, dm, dn, do, dp int32
	var dq, dr, j, k, g, l, r, n, B, br, ds, R, dt, S, du, o int32
	var y, dv, fK, bs, fL, Z, dw, dx, fM, fN, fO, dy, q, fP, fQ, fR int32
	var fS, dz, fT, dA, bt, dB, bu, bv, dC, dD, bw, dE, fU, aa, dF, bx int32
	var by, dG, fV, dH, bz, T, fW, fX, fY, aM, bA, dI, bB, dJ, fZ, dK int32
	var bC, dL, f0, dM, ab, bD, f1, aN, dN, dO, f2, f3, aO, dP, dQ, dR int32
	var dS, dT, dU, ac, aP, f4, bE, f5, ad, dV, dW, f6, f7, f8, dX, u int32
	var dY, bF, f9, C, dZ, ae, ga, af, d0, d1, gb, ag, d2, d3, d4, gc int32
	var ah, d5, d6, gd, ge, ai, aj, d7, d8, bG, bH, d9, ea, D, aQ, I int32
	var aR, eb, ak, ec, ed, ee, ef, eg, eh, al, bI, ei, ej, gf, gg, gh int32
	var gi, gj, s, t, ek, aS, el, em, en, eo, ep, eq, am, an, E, ao int32
	var ap, aq, ar, aT, er, es, aU, et, eu, aV, ev, ew, ex, ey, ez, as int32
	var at, au, av, aw, ax, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, aW int32
	var eK, eL, aX, eM, eN, ay, aY, gk, gl, gm, aZ, eO, eP, a0, eQ, eR int32
	var eS, az int32
	var gn int64
	_, _, _, _ = eZ, f3, gj, gm
	eT = m.G0
	b = eT - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	bJ = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eU
	gn = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gn
	if l3 == 0 {
		goto S
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aA < 0 {
		goto g
	}
	if aA == 0 {
		goto S
	}
	bK = l1 + l2<<2
	switch l2 {
	case 0:
		goto aA
	case 1:
		goto T
	case 2:
		goto aB
	default:
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aB + 64761
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aB + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aB + 24961
	eX = m.G10
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_Format(m, eY, aB+94797, b+16)
	a = m.M
h:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a0 == 0 {
		goto o
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eQ {
		goto o
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eR
	if eR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
o:
	eS = m.G1
	Fn6298(m, eS+64736, 646, eS+1266)
	a = m.M
	az = 0
i:
	m.G0 = b + 112
	return az
g:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aZ == 0 {
		goto h
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eO {
		goto h
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eP
	if eP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aY + 64761
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY + 24961
	gk = m.G10
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_Format(m, gl, aY+94797, b+48)
	a = m.M
	goto g
aD:
	ay = J + 2
	goto c
aE:
	ay = J + 3
	goto c
j:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aC
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[108])))
	if e8 == aC {
		goto U
	}
	e9 = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[107])))
	fa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(fa)+72))
	if bV == 0 {
		goto aF
	}
	fb = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, d, bU)
	a = m.M
	F = fb
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	aD = 647
	bb = 0
	if F == bb {
		U = bb
		V = aD
		goto k
	}
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[109])))
	L = Fn6279(m, fe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	if L == 0 {
		U = bb
		V = aD
		goto k
	}
	bW = 0
	bX = Fn6434(m, F, L)
	a = m.M
	if bX < bW {
		U = bW
		V = aD
		goto k
	}
	bY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bY {
		goto V
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bZ
	if bZ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b0 {
		goto W
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b1
	if b1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if bX != 0 {
		goto U
	}
	aE = 0
	ff = m.G51
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	Fn6335(m, fg, aE, aE, aE)
	a = m.M
	U = aE
	V = aD
k:
	W = 0
	am = W
	an = W
	E = W
	ao = U
	ap = W
	aq = V
	ar = W
l:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aT == 0 {
		goto p
	}
	er = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < er {
		goto p
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = es
	if es != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
p:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aU == 0 {
		goto q
	}
	et = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < et {
		goto q
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eu
	if eu != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
q:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aV == 0 {
		goto r
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ev {
		goto r
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ew
	if ew != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
r:
	if E == 0 {
		goto s
	}
	ex = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ex {
		goto s
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ey
	if ey != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
s:
	ez = m.G1
	Fn6298(m, ez+64736, aq, ez+1266)
	a = m.M
	as = am
	at = an
	au = 0
	av = ao
	aw = ap
	ax = ar
aH:
	if av == 0 {
		goto t
	}
	eA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eA {
		goto t
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eB
	if eB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
t:
	if at == 0 {
		goto u
	}
	eC = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eC {
		goto u
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eD
	if eD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
u:
	if as == 0 {
		goto v
	}
	eE = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eE {
		goto v
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eF
	if eF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
v:
	if ax == 0 {
		goto w
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eG {
		goto w
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eH
	if eH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
w:
	if aw == 0 {
		goto x
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eI {
		goto x
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eJ
	if eJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
x:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aW == 0 {
		goto y
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eK {
		goto y
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eL
	if eL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
y:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aX == 0 {
		az = au
		goto i
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eM {
		az = au
		goto i
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eN
	if eN != 0 {
		az = au
		goto i
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	az = au
	goto i
X:
	bP = (2 - l2) & 3
	if bP == 0 {
		a9 = l2
		goto aI
	}
	a7 = l2
	a8 = b + 88 + l2<<2
	bQ = bP
aJ:
	e2 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if e2 == 0 {
		ay = a7
		goto c
	}
	bR = a7 + 1
	bS = bQ + -1
	if bS != 0 {
		a7 = bR
		a8 = a8 + 4
		bQ = bS
		goto aJ
	}
	a9 = bR
aI:
	if uint32(l2+1) < 3 {
		goto j
	}
	J = a9
	K = b + 88 + a9<<2
aK:
	e3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if e3 == 0 {
		ay = J
		goto c
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if e4 != 0 {
		goto aL
	}
	ay = J + 1
	goto c
aA:
	a6 = 0
	e0 = m.G1
	e1 = Fn6398(m, l3, bK, b+72, a6, b+88, l2, aA, e0+64761, a6)
	a = m.M
	if e1 < a6 {
		goto g
	}
	goto X
S:
	if l2 != 2 {
		goto aC
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bN {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bN + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bO {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bO + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a5
	goto j
T:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bM {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bM + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a2
	a3 = 0
	eV = m.G1
	eW = Fn6398(m, l3, bK, b+72, a3, b+88, l2, aA, eV+64761, a3)
	a = m.M
	if eW < a3 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto X
aB:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bL {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bL + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a1
	goto T
aL:
	e5 = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if e5 == 0 {
		goto aD
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if e6 == 0 {
		goto aE
	}
	bT = J + 4
	if bT != 2 {
		J = bT
		K = K + 16
		goto aK
	}
	goto j
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(z)+92))
	bf = fk
aR:
	G = *(*int32)(unsafe.Add(a, uint32(bf)))
	if G == 0 {
		goto aS
	}
	fl = m.G5
	if G != fl {
		goto aT
	}
aS:
	b3 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if b3 != 0 {
		bf = b3
		goto aR
	}
	bg = 0
	bi = bg
	w = bg
	x = bg
aU:
	bj = 0
	f = be
	e = bd
	h = bj
	p = bj
	N = bj
aV:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b6 + 1
aW:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b7
	fn = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	c = m.Env.PyObject_VectorcallMethod(m, fo, b+72, int32(-2147483647), b7)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		goto Y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b9
	if b9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Y:
	if c != 0 {
		goto aX
	}
	j = N
	k = f
	g = e
	l = h
	r = 652
	n = p
a:
	B = *(*int32)(unsafe.Add(a, uint32(z)+88))
	br = 0
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	if B != 0 {
		goto aY
	}
	ds = 0
	o = ds
	y = ds
z:
	dv = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[111])))
	bs = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[112])))
	fL = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fK, bs, fL)
	a = m.M
	if Z == 0 {
		goto aZ
	}
	dw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dw {
		q = Z
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dw + 1
	q = Z
Z:
	if o == q {
		aN = 1
		goto A
	}
	fP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+84))
	if -1 < fQ {
		goto B
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if fR&64 == 0 {
		goto B
	}
	fS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(fS)+84))
	if -1 < dz {
		goto aa
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if fT&64 == 0 {
		goto aa
	}
	dA = 1
	if o == q {
		aa = dA
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if bt == 0 {
		goto a0
	}
	dB = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if 1 <= dB {
		goto a1
	}
	dF = 0
a2:
	aN = dF
A:
	dN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dN {
		goto ab
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dO
	if dO != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ab:
	if B == 0 {
		goto ac
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if f2 == y {
		goto ac
	}
	f3 = m.Env.PyException_SetTraceback(m, B, y)
	a = m.M
ac:
	aO = *(*int32)(unsafe.Add(a, uint32(z)+88))
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = B
	if aO == 0 {
		goto C
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dP {
		goto C
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dQ
	if dQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
C:
	if o == 0 {
		goto D
	}
	dR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dR {
		goto D
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dS
	if dS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	if y == 0 {
		goto E
	}
	dT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dT {
		goto E
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dU
	if dU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
E:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	if aN == ac {
		s = ac
		t = r
		goto b
	}
	aP = m.G1
	Fn6298(m, aP+64736, r, aP+1266)
	a = m.M
	Fn6399(m, z, b+100, b+108, b+104)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[111])))
	bE = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[112])))
	f5 = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, f4, bE, f5)
	a = m.M
	if ad == 0 {
		goto a3
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dV {
		u = ad
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dV + 1
	u = ad
ad:
	dY = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dY)+56))
	if bF == 0 {
		goto ae
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	if f9 == 0 {
		goto ae
	}
	C = 668
	dZ = 0
	ae = m.Env.PyLong_FromSsize_t(m, dZ)
	a = m.M
	if ae == dZ {
		s = u
		t = C
		goto b
	}
	ga = m.G5
	af = m.Env.PySlice_New(m, ae, g, ga)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < d0 {
		goto af
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = d1
	if d1 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
af:
	if af == 0 {
		s = u
		t = C
		goto b
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	ag = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, ba, af)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < d2 {
		goto ag
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = d3
	if d3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ag:
	if ag == 0 {
		s = u
		t = C
		goto b
	}
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	gc = m.G35
	ah = Fn6282(m, gc, b+76, -2147483647, d4)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d5 {
		goto ah
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = d6
	if d6 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ah:
	if ah == 0 {
		s = u
		t = C
		goto b
	}
	gd = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ge = m.G21
	if gd == ge {
		goto a4
	}
	D = 0
	aQ = b + 76
	I = u
	aR = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	eb = 0
	ak = Fn6282(m, I, aQ, aR, eb)
	a = m.M
	if D == eb {
		goto G
	}
	ec = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ec {
		goto G
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ed
	if ed != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	ee = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ee {
		goto ai
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ef
	if ef != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ai:
	eg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eg {
		goto aj
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eh
	if eh != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aj:
	al = 0
	if ak == al {
		s = al
		t = C
		goto b
	}
	bI = 0
	Fn6335(m, ak, bI, bI, bI)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ei {
		s = al
		t = C
		goto b
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ej
	if ej != 0 {
		s = al
		t = C
		goto b
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	s = al
	t = C
b:
	ek = *(*int32)(unsafe.Add(a, uint32(z)+92))
	aS = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = bi
	if aS == 0 {
		goto H
	}
	el = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < el {
		goto H
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = em
	if em != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
H:
	if w == 0 {
		goto I
	}
	en = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < en {
		goto I
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eo
	if eo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	if x == 0 {
		am = j
		an = k
		E = s
		ao = g
		ap = l
		aq = t
		ar = n
		goto l
	}
	ep = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ep {
		am = j
		an = k
		E = s
		ao = g
		ap = l
		aq = t
		ar = n
		goto l
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eq
	if eq != 0 {
		am = j
		an = k
		E = s
		ao = g
		ap = l
		aq = t
		ar = n
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	am = j
	an = k
	E = s
	ao = g
	ap = l
	aq = t
	ar = n
	goto l
U:
	fh = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[106])))
	b2 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < b2 {
		bd = bc
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = b2 + 1
	fi = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[106])))
	bd = fj
a5:
	be = m.Env.PyMemoryView_FromObject(m, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = be
	if be != 0 {
		goto aQ
	}
	U = bd
	V = 649
	goto k
aF:
	fc = m.Env.PyObject_GetAttr(m, d, bU)
	a = m.M
	F = fc
	goto aG
aT:
	b4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b4 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = b4 + 1
a6:
	bh = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < b5 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = b5 + 1
a7:
	fm = m.Env.PyException_GetTraceback(m, G)
	a = m.M
	bi = G
	w = bh
	x = fm
	goto aU
ak:
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	j = c
	k = f
	g = e
	l = dp
	r = dq
	n = dr
	goto a
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dm {
		j = c
		k = f
		g = e
		l = aJ
		r = aK
		n = aL
		goto a
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dn
	if dn != 0 {
		j = c
		k = f
		g = e
		l = aJ
		r = aK
		n = aL
		goto a
	}
	do = aI
	dp = aJ
	dq = aK
	dr = aL
	goto ak
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bq
	aI = bq
	aJ = dj
	aK = dk
	aL = dl
	goto al
an:
	bq = dh
	dj = h
	dk = di
	dl = p
	goto am
ao:
	j = c
	k = bo
	g = df
	l = H
	r = dg
	n = i
	goto a
a8:
	db = 659
	aH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aH == 0 {
		j = c
		k = f
		g = e
		l = h
		r = db
		n = v
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dc {
		j = c
		k = f
		g = e
		l = h
		r = db
		n = v
		goto a
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dd
	de = 659
	if dd != 0 {
		j = c
		k = f
		g = e
		l = h
		r = de
		n = v
		goto a
	}
	do = aH
	dp = h
	dq = de
	dr = v
	goto ak
a9:
	df = bp
	dg = 665
	goto ao
aX:
	if N == 0 {
		goto J
	}
	ca = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ca {
		goto J
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cb
	if cb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
J:
	fp = m.G5
	if c != fp {
		goto ba
	}
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cd + 1
bb:
	cu = e
	cv = p
bc:
	cw = *(*int32)(unsafe.Add(a, uint32(z)+92))
	aF = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = bi
	if aF == 0 {
		goto K
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cx {
		goto K
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cy
	if cy != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
K:
	if w == 0 {
		goto L
	}
	cz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cz {
		goto L
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cA
	if cA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	if x == 0 {
		goto M
	}
	cB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cB {
		goto M
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cC
	if cC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	as = c
	at = f
	au = cu
	av = e
	aw = h
	ax = cv
	goto aH
bd:
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cD + 1
be:
	fw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(fw)+87)))
	if fx&1 == 0 {
		goto bf
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cF = int32(uint32(cE) >> 3)
	switch cF {
	case 0:
		bm = cF
		goto N
	case 1:
		goto bg
	default:
	}
	fy = m.Env.PyLong_AsSsize_t(m, c)
	a = m.M
	P = fy
m:
	if P != -1 {
		bm = P
		goto N
	}
bh:
	fz = m.Env.PyErr_Occurred(m)
	a = m.M
	if fz == 0 {
		bm = -1
		goto N
	}
	dh = c
	di = 661
	goto an
ba:
	ce = 656
	cf = m.Env.PyObject_Size(m, f)
	a = m.M
	if cf == -1 {
		j = c
		k = f
		g = e
		l = h
		r = ce
		n = p
		goto a
	}
	O = m.Env.PyLong_FromSsize_t(m, cf)
	a = m.M
	if O == 0 {
		j = c
		k = f
		g = e
		l = h
		r = ce
		n = p
		goto a
	}
	cg = Fn6436(m, O, c)
	a = m.M
	if !(0 <= cg) {
		dh = O
		di = 656
		goto an
	}
	ch = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ch {
		goto ap
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ci
	if ci != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ap:
	if cg == 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cj + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	fq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	v = m.Env.PyObject_VectorcallMethod(m, fr, b+72, int32(-2147483646), int32(0))
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ck {
		goto aq
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cl
	if cl != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if v == 0 {
		j = c
		k = f
		g = e
		l = h
		r = 657
		n = p
		goto a
	}
	if p == 0 {
		goto O
	}
	cm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cm {
		goto O
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cn
	if cn != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	A = Fn6461(m, c, v, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	if A == 0 {
		j = c
		k = f
		g = e
		l = h
		r = 658
		n = v
		goto a
	}
	fs = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[115])))
	ft = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(ft)+76))
	if cp == 0 {
		goto bj
	}
	fu = m.T0[cp].(func(*base.Module, int32, int32, int32) int32)(m, d, co, A)
	a = m.M
	cq = fu
bk:
	if 0 <= cq {
		goto bl
	}
	aI = A
	aJ = h
	aK = 658
	aL = v
	goto al
bj:
	fv = m.Env.PyObject_SetAttr(m, d, co, A)
	a = m.M
	cq = fv
	goto bk
bl:
	cr = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cr {
		goto ar
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cs
	if cs != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ar:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bk
	ct = Fn6473(m, e, v, bk)
	a = m.M
	if ct == bk {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cu = ct
	cv = v
	goto bc
N:
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cK {
		goto as
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cL
	if cL != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	H = m.Env.PySequence_GetSlice(m, f, int32(0), bm)
	a = m.M
	if H != 0 {
		goto bm
	}
	j = c
	k = f
	g = e
	l = h
	r = 661
	n = p
	goto a
bf:
	X = m.Env.PyNumber_Index(m, c)
	a = m.M
	if X == 0 {
		goto bh
	}
	bl = Fn6460(m, X)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cI {
		P = bl
		goto m
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cJ
	if cJ != 0 {
		P = bl
		goto m
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	P = bl
	goto m
bg:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cE&2 != 0 {
		goto bn
	}
	cH = cG
bo:
	P = cH
	goto m
bn:
	cH = 0 - cG
	goto bo
bm:
	if h == 0 {
		goto P
	}
	cM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cM {
		goto P
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cN
	if cN != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cO {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cO + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	i = m.Env.PyObject_VectorcallMethod(m, fB, b+72, int32(-2147483646), int32(0))
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cP {
		goto at
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cQ
	if cQ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
at:
	if i == 0 {
		j = c
		k = f
		g = e
		l = H
		r = 662
		n = p
		goto a
	}
	if p == 0 {
		goto Q
	}
	cR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cR {
		goto Q
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cS
	if cS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	cT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cT {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cT + 1
bq:
	fC = m.G5
	if i != fC {
		goto br
	}
	aG = 0
R:
	c0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c0 {
		goto au
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c1
	if c1 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
au:
	bo = m.Env.PySequence_GetSlice(m, f, aG, int32(2147483647))
	a = m.M
	if bo != 0 {
		goto bs
	}
	j = c
	k = f
	g = e
	l = H
	r = 663
	n = i
	goto a
br:
	fD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(fD)+87)))
	if fE&1 == 0 {
		goto bt
	}
	cU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cV = int32(uint32(cU) >> 3)
	switch cV {
	case 0:
		aG = cV
		goto R
	case 1:
		goto bu
	default:
	}
	fF = m.Env.PyLong_AsSsize_t(m, i)
	a = m.M
	Q = fF
n:
	if Q != -1 {
		aG = Q
		goto R
	}
bv:
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG == 0 {
		goto bw
	}
	bq = i
	dj = H
	dk = 663
	dl = i
	goto am
bt:
	Y = m.Env.PyNumber_Index(m, i)
	a = m.M
	if Y == 0 {
		goto bv
	}
	bn = Fn6460(m, Y)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cY {
		Q = bn
		goto n
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cZ
	if cZ != 0 {
		Q = bn
		goto n
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	Q = bn
	goto n
bu:
	cW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if cU&2 != 0 {
		goto bx
	}
	cX = cW
by:
	Q = cX
	goto n
bx:
	cX = 0 - cW
	goto by
bw:
	aG = -1
	goto R
bs:
	c2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c2 {
		goto av
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c3
	if c3 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
av:
	bp = Fn6473(m, e, i, 1)
	a = m.M
	if bp == 0 {
		df = e
		dg = 664
		goto ao
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c4 {
		goto aw
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c5
	if c5 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aw:
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[106])))
	c8 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[115])))
	fH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(fH)+76))
	if c9 == 0 {
		goto bz
	}
	fI = m.T0[c9].(func(*base.Module, int32, int32, int32) int32)(m, d, c8, c7)
	a = m.M
	da = fI
bA:
	if 0 <= da {
		f = bo
		e = bp
		h = H
		p = i
		N = c
		goto aV
	}
	goto a9
bz:
	fJ = m.Env.PyObject_SetAttr(m, d, c8, c7)
	a = m.M
	da = fJ
	goto bA
aY:
	R = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	dt = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dt {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = dt + 1
bB:
	S = *(*int32)(unsafe.Add(a, uint32(B)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	if S == 0 {
		o = R
		y = 0
		goto z
	}
	du = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < du {
		o = R
		y = S
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = du + 1
	o = R
	y = S
	goto z
ax:
	s = 0
	t = 667
	goto b
aZ:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto bC
	}
	fM = m.G15
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = m.Env.PyErr_GivenExceptionMatches(m, dx, fN)
	a = m.M
	if fO == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bC:
	dy = Fn6301(m, bs)
	a = m.M
	if dy == 0 {
		goto ax
	}
	q = dy
	goto Z
B:
	f1 = m.Env.PyErr_GivenExceptionMatches(m, o, q)
	a = m.M
	aN = f1
	goto A
aa:
	if dz&67108864 == 0 {
		goto B
	}
	bx = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 1 <= bx {
		goto bD
	}
	bD = 0
ay:
	aN = bD
	goto A
d:
	dF = aa
	goto a2
a0:
	bw = o
bE:
	if bw == 0 {
		goto bF
	}
	dE = *(*int32)(unsafe.Add(a, uint32(bw)+128))
	if dE != q {
		bw = dE
		goto bE
	}
	aa = dA
	goto d
a1:
	bu = bt + 16
	bv = dB + -1
bG:
	dC = *(*int32)(unsafe.Add(a, uint32(bu)))
	dD = base.B2i32(dC == q)
	if dC == q {
		aa = dD
		goto d
	}
	if bv != 0 {
		bu = bu + 4
		bv = bv + -1
		goto bG
	}
	aa = dD
	goto d
bF:
	fU = m.G18
	aa = base.B2i32(q == fU)
	goto d
bD:
	by = q + 16
	dG = bx
bH:
	fV = *(*int32)(unsafe.Add(a, uint32(by)))
	if o == fV {
		goto bI
	}
	dH = dG + -1
	if dH != 0 {
		by = by + 4
		dG = dH
		goto bH
	}
	bz = 0
bJ:
	T = *(*int32)(unsafe.Add(a, uint32(q+16+bz<<2)))
	fW = *(*int32)(unsafe.Add(a, uint32(T)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+84))
	if -1 < fX {
		goto e
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(T)+87)))
	if fY&64 == 0 {
		goto e
	}
	aM = 1
	if o == T {
		ab = aM
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if bA == 0 {
		goto bK
	}
	dI = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if dI < 1 {
		goto e
	}
	bB = bA + 16
	dJ = dI
bL:
	fZ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if fZ == T {
		ab = aM
		goto f
	}
	dK = dJ + -1
	if dK == 0 {
		goto e
	}
	bB = bB + 4
	dJ = dK
	goto bL
bI:
	bD = 1
	goto ay
f:
	bD = ab
	goto ay
bM:
	ab = 0
	goto f
e:
	dM = bz + 1
	if dM != bx {
		bz = dM
		goto bJ
	}
	goto bM
bK:
	bC = o
bN:
	if bC == 0 {
		goto bO
	}
	dL = *(*int32)(unsafe.Add(a, uint32(bC)+128))
	if dL != T {
		bC = dL
		goto bN
	}
	ab = aM
	goto f
bO:
	f0 = m.G18
	if T == f0 {
		ab = aM
		goto f
	}
	goto e
az:
	s = 0
	t = 668
	goto b
a3:
	dW = m.Env.PyErr_Occurred(m)
	a = m.M
	if dW == 0 {
		goto bP
	}
	f6 = m.G15
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_GivenExceptionMatches(m, dW, f7)
	a = m.M
	if f8 == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bP:
	dX = Fn6301(m, bE)
	a = m.M
	if dX == 0 {
		goto az
	}
	u = dX
	goto ad
ae:
	gf = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = gf
	gg = m.G1
	gh = m.G10
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_Format(m, gi, gg+58379, b)
	a = m.M
	s = u
	t = 668
	goto b
a4:
	ai = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(u)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d7 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = d7 + 1
bQ:
	d8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d8 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = d8 + 1
bR:
	bG = 2
	bH = b + 72
	d9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d9 {
		D = aj
		aQ = bH
		I = ai
		aR = bG
		goto F
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ea
	if ea != 0 {
		D = aj
		aQ = bH
		I = ai
		aR = bG
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	D = aj
	aQ = bH
	I = ai
	aR = bG
	goto F
}
func Fn6504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, ea, b, Q, aT, ax, ay, aU, az, aV, aA, aW, aB, aX, aC, aY int32
	var aD, aZ, aE, eb, ec, a0, ed, a1, ee, a2, R, a3, S, a4, T, a5 int32
	var ef, a6, eg, a7, U, a8, eh, V, a9, W, ba, ei, bb, ej, bc, X int32
	var ek, aF, el, u, Y, bd, be, Z, bf, bg, bh, aa, bi, bj, bk, bl int32
	var ab, bm, aG, aH, aI, aJ, aK, bn, aL, bo, em, bp, en, bq, br, ac int32
	var bs, bt, eo, bu, ep, bv, bw, eq, ad, bx, by, er, bz, es, bA, y int32
	var et, bB, bC, eu, ev, ew, z, ae, A, B, C, ex, bD, ey, c, ez int32
	var bE, eA, eB, bF, bG, eC, bH, eD, bI, eE, eF, bJ, eG, bK, eH, bL int32
	var eI, eJ, bM, eK, bN, eL, bO, eM, eN, eO, eP, bP, p, eQ, bQ, eR int32
	var bR, eS, eT, bS, bT, bU, eU, bV, eV, bW, eW, eX, eY, eZ, bX, bY int32
	var e0, aM, e1, D, bZ, b0, e2, e3, e4, b1, k, e5, b2, e6, b3, e7 int32
	var e8, b4, b5, b6, e9, b7, fa, b8, fb, fc, fd, fe, b9, ff, ca, fg int32
	var cb, fh, fi, fj, fk, cc, fl, cd, fm, ce, fn, fo, fp, fq, cf, q int32
	var fr, cg, fs, ch, ft, fu, ci, cj, ck, fv, cl, fw, cm, fx, fy, fz int32
	var fA, cn, fB, co, fC, cp, fD, fE, cq, cr, fF, fG, e, cs, ct, cu int32
	var fH, fI, cv, cw, af, cx, fJ, cy, aN, cz, cA, E, fK, fL, fM, fN int32
	var cB, cC, cD, fO, fP, fQ, ag, cE, aO, cF, aP, cG, cH, F, G, cI int32
	var cJ, f, cK, cL, fR, aQ, l, H, fS, fT, cM, cN, cO, cP, cQ, g int32
	var h, fU, cR, fV, cS, fW, fX, cT, cU, cV, cW, fY, cX, fZ, cY, f0 int32
	var f1, cZ, aR, c0, c1, c2, f2, c3, f3, c4, f4, f5, v, f6, f7, ah int32
	var c5, c6, c7, c8, c9, da, f8, f9, n, ga, db, gb, dc, gc, gd, o int32
	var dd, de, ge, df, gf, dg, gg, gh, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, gi, dr, ds, gj, gk, gl, dt, du, I, J, w, K, dv, dw int32
	var L, N, O, dx, dy, r, s, dz, dA, i, j, dB, dC, dD, dE, d int32
	var dF, x, ai, dG, dH, aj, dI, dJ, ak, dK, dL, al, dM, dN, am, dO int32
	var dP, an, dQ, dR, ao, dS, dT, dU, ap, gm, gn, gp, aq, dV, dW, ar int32
	var dX, dY, as, dZ, d0, at, d1, d2, au, d3, d4, av, d5, d6, aw, d7 int32
	var d8, d9, P int32
	var aS, gq, gr, gs, gt int64
	_, _, _, _, _, _ = et, ew, fN, fQ, gl, gp
	t = 0
	ea = m.G0
	b = ea - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = t
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aS
	Q = m.G1
	gq = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gt
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == t {
		goto v
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax < 0 {
		goto g
	}
	if ax == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	case 6:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 24961
	et = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ag
	}
	bB = y + 7248
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB
	if l2 < 2 {
		goto ai
	}
	bC = 6
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bC
	eu = m.G10
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_Format(m, ev, y+94797, b)
	a = m.M
c:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ar == 0 {
		goto h
	}
	dX = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dX {
		goto h
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dY
	if dY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
h:
	as = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if as == 0 {
		goto i
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dZ {
		goto i
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = d0
	if d0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if at == 0 {
		goto j
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d1 {
		goto j
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d2
	if d2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
j:
	au = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if au == 0 {
		goto k
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d3 {
		goto k
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d4
	if d4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
k:
	av = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if av == 0 {
		goto l
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d5 {
		goto l
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = d6
	if d6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
l:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aw == 0 {
		goto m
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d7 {
		goto m
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d8
	if d8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
m:
	d9 = m.G1
	Fn6298(m, d9+72476, 917, d9+1266)
	a = m.M
	P = 0
d:
	m.G0 = b + 176
	return P
g:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aq == 0 {
		goto c
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dV {
		goto c
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dW
	if dW != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap + 24961
	gm = m.G10
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_Format(m, gn, ap+94797, b+80)
	a = m.M
	goto g
e:
	ex = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[124])))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+148))
	c = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(ez)+76))
	if bE == 0 {
		goto ak
	}
	eA = m.T0[bE].(func(*base.Module, int32, int32, int32) int32)(m, c, bD, B)
	a = m.M
	bF = eA
al:
	bG = 0
	if bG <= bF {
		goto am
	}
	d = 919
a:
	dF = m.G1
	Fn6298(m, dF+72476, d, dF+1266)
	a = m.M
	x = bG
D:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ai == 0 {
		goto n
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dG {
		goto n
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dH
	if dH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
n:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aj == 0 {
		goto o
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dI {
		goto o
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dJ
	if dJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
o:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ak == 0 {
		goto p
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dK {
		goto p
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dL
	if dL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
p:
	al = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if al == 0 {
		goto q
	}
	dM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dM {
		goto q
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dN
	if dN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
q:
	am = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if am == 0 {
		goto r
	}
	dO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dO {
		goto r
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dP
	if dP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
r:
	an = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if an == 0 {
		goto s
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dQ {
		goto s
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dR
	if dR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
s:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ao == 0 {
		P = x
		goto d
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dS {
		P = x
		goto d
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dT
	if dT != 0 {
		P = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	P = x
	goto d
v:
	u = 0
	switch l2 + -2 {
	case 0:
		aG = u
		aH = u
		aI = t
		aJ = u
		goto E
	case 1:
		bj = t
		bk = u
		bl = u
		goto F
	case 2:
		bg = t
		bh = u
		goto G
	case 3:
		be = t
		goto H
	case 4:
		goto an
	default:
		goto af
	}
w:
	aE = 0
	eb = m.G1
	ec = Fn6398(m, l3, l1+l2<<2, b+112, aE, b+144, l2, ax, eb+74495, aE)
	a = m.M
	if ec < aE {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if a0 != 0 {
		R = a0
		goto ao
	}
	ed = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < a1 {
		goto ap
	}
	ee = m.G5
	*(*int32)(unsafe.Add(a, uint32(ee))) = a1 + 1
ap:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a2
	R = a2
ao:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a3 != 0 {
		T = a3
		goto aq
	}
	S = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a4 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a4 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = S
	T = S
aq:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if a5 != 0 {
		U = a5
		goto as
	}
	ef = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < a6 {
		goto at
	}
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(eg))) = a6 + 1
at:
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a7
	U = a7
as:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if a8 != 0 {
		W = a8
		goto au
	}
	eh = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[123])))
	a9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a9 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = a9 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = V
	W = V
au:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ba != 0 {
		X = ba
		goto aw
	}
	ei = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < bb {
		goto ax
	}
	ej = m.G5
	*(*int32)(unsafe.Add(a, uint32(ej))) = bb + 1
ax:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bc
	X = bc
aw:
	if 1 < uint32(l2) {
		z = U
		ae = R
		A = W
		B = T
		C = X
		goto e
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if ek == 0 {
		dU = l2
		goto C
	}
	aF = l2 + 1
	if aF == 2 {
		z = U
		ae = R
		A = W
		B = T
		C = X
		goto e
	}
	el = *(*int32)(unsafe.Add(a, uint32(b+144+aF<<2)))
	if el == 0 {
		dU = aF
		goto C
	}
	z = U
	ae = R
	A = W
	B = T
	C = X
	goto e
x:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aZ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = aZ + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aD
	goto w
y:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aY {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = aY + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aC
	goto x
z:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aX {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = aX + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aB
	goto y
A:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aW {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = aW + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aA
	goto z
B:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aV {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = aV + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = az
	goto A
ae:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aU {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aU + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ay
	goto B
E:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bn {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bn + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bo {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bo + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aL
	if aH != 0 {
		br = aH
		goto aG
	}
	em = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < bp {
		goto aH
	}
	en = m.G5
	*(*int32)(unsafe.Add(a, uint32(en))) = bp + 1
aH:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bq
	br = bq
aG:
	if aJ != 0 {
		bt = aJ
		goto aI
	}
	ac = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bs {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bs + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ac
	bt = ac
aI:
	if aG != 0 {
		bw = aG
		goto aK
	}
	eo = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < bu {
		goto aL
	}
	ep = m.G5
	*(*int32)(unsafe.Add(a, uint32(ep))) = bu + 1
aL:
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bv
	bw = bv
aK:
	if aI != 0 {
		by = aI
		goto aM
	}
	eq = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[123])))
	bx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bx {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bx + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ad
	by = ad
aM:
	er = m.G5
	bz = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < bz {
		goto aO
	}
	es = m.G5
	*(*int32)(unsafe.Add(a, uint32(es))) = bz + 1
aO:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bA
	z = bw
	ae = br
	A = by
	B = bt
	C = bA
	goto e
F:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bm {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bm + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ab
	aG = bk
	aH = ab
	aI = bj
	aJ = bl
	goto E
G:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bi {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bi + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aa
	bj = bg
	bk = bh
	bl = aa
	goto F
H:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bf {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bf + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = Z
	bg = be
	bh = Z
	goto G
an:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bd {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bd + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Y
	be = Y
	goto H
ag:
	bB = y + 7675
	goto ah
ai:
	bC = 2
	goto aj
ak:
	eB = m.Env.PyObject_SetAttr(m, c, bD, B)
	a = m.M
	bF = eB
	goto al
am:
	eC = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[125])))
	eD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(eD)+76))
	if bI == 0 {
		goto aT
	}
	eE = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, c, bH, z)
	a = m.M
	bJ = eE
aU:
	if 0 <= bJ {
		goto aV
	}
	d = 920
	goto a
aT:
	eF = m.Env.PyObject_SetAttr(m, c, bH, z)
	a = m.M
	bJ = eF
	goto aU
aV:
	eG = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[126])))
	eH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(eH)+76))
	if bL == 0 {
		goto aW
	}
	eI = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, c, bK, A)
	a = m.M
	bM = eI
aX:
	if 0 <= bM {
		goto aY
	}
	d = 921
	goto a
aW:
	eJ = m.Env.PyObject_SetAttr(m, c, bK, A)
	a = m.M
	bM = eJ
	goto aX
aY:
	eK = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[127])))
	eL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(eL)+76))
	if bO == 0 {
		goto aZ
	}
	eM = m.G5
	eN = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, c, bN, eM)
	a = m.M
	bP = eN
a0:
	if 0 <= bP {
		goto a1
	}
	d = 922
	goto a
aZ:
	eO = m.G5
	eP = m.Env.PyObject_SetAttr(m, c, bN, eO)
	a = m.M
	bP = eP
	goto a0
a1:
	p = m.Env.PyList_New(m, int32(0))
	a = m.M
	if p == 0 {
		d = 923
		goto a
	}
	eQ = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[128])))
	eR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(eR)+76))
	if bR == 0 {
		goto a2
	}
	eS = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, c, bQ, p)
	a = m.M
	bS = eS
a3:
	if 0 <= bS {
		goto a4
	}
	i = 923
	j = p
b:
	dB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dB {
		d = i
		goto a
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dC
	if dC != 0 {
		d = i
		goto a
	}
	dD = i
	dE = j
a5:
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
	d = dD
	goto a
a2:
	eT = m.Env.PyObject_SetAttr(m, c, bQ, p)
	a = m.M
	bS = eT
	goto a3
a4:
	bT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bT {
		goto I
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bU
	if bU != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	eU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[129])))
	eV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(eV)+76))
	if bW == 0 {
		goto a6
	}
	eW = m.G5
	eX = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, c, bV, eW)
	a = m.M
	bX = eX
a7:
	if 0 <= bX {
		goto a8
	}
	d = 924
	goto a
a6:
	eY = m.G5
	eZ = m.Env.PyObject_SetAttr(m, c, bV, eY)
	a = m.M
	bX = eZ
	goto a7
a8:
	bY = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[111])))
	aM = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[130])))
	e1 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, e0, aM, e1)
	a = m.M
	if D == 0 {
		goto a9
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bZ {
		k = D
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bZ + 1
	k = D
J:
	e5 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[131])))
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(e6)+76))
	if b3 == 0 {
		goto ba
	}
	e7 = m.T0[b3].(func(*base.Module, int32, int32, int32) int32)(m, c, b2, k)
	a = m.M
	b4 = e7
bb:
	if 0 <= b4 {
		goto bc
	}
	i = 925
	j = k
	goto b
a9:
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto K
	}
	e2 = m.G15
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_GivenExceptionMatches(m, b0, e3)
	a = m.M
	if e4 != 0 {
		goto bd
	}
	d = 925
	goto a
K:
	b1 = Fn6301(m, aM)
	a = m.M
	if b1 != 0 {
		k = b1
		goto J
	}
	d = 925
	goto a
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
ba:
	e8 = m.Env.PyObject_SetAttr(m, c, b2, k)
	a = m.M
	b4 = e8
	goto bb
bc:
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b5 {
		goto L
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b6
	if b6 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	e9 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[132])))
	fa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(fa)+76))
	if b8 == 0 {
		goto be
	}
	fb = m.G5
	fc = m.T0[b8].(func(*base.Module, int32, int32, int32) int32)(m, c, b7, fb)
	a = m.M
	b9 = fc
bf:
	if 0 <= b9 {
		goto bg
	}
	d = 926
	goto a
be:
	fd = m.G5
	fe = m.Env.PyObject_SetAttr(m, c, b7, fd)
	a = m.M
	b9 = fe
	goto bf
bg:
	ff = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[133])))
	fg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(fg)+76))
	if cb == 0 {
		goto bh
	}
	fh = m.G5
	fi = m.T0[cb].(func(*base.Module, int32, int32, int32) int32)(m, c, ca, fh)
	a = m.M
	cc = fi
bi:
	if 0 <= cc {
		goto bj
	}
	d = 927
	goto a
bh:
	fj = m.G5
	fk = m.Env.PyObject_SetAttr(m, c, ca, fj)
	a = m.M
	cc = fk
	goto bi
bj:
	fl = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[134])))
	fm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(fm)+76))
	if ce == 0 {
		goto bk
	}
	fn = m.G5
	fo = m.T0[ce].(func(*base.Module, int32, int32, int32) int32)(m, c, cd, fn)
	a = m.M
	cf = fo
bl:
	if 0 <= cf {
		goto bm
	}
	d = 928
	goto a
bk:
	fp = m.G5
	fq = m.Env.PyObject_SetAttr(m, c, cd, fp)
	a = m.M
	cf = fq
	goto bl
bm:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		d = 929
		goto a
	}
	fr = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[135])))
	fs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fs)+76))
	if ch == 0 {
		goto bn
	}
	ft = m.T0[ch].(func(*base.Module, int32, int32, int32) int32)(m, c, cg, q)
	a = m.M
	ci = ft
bo:
	if 0 <= ci {
		goto bp
	}
	i = 929
	j = q
	goto b
bn:
	fu = m.Env.PyObject_SetAttr(m, c, cg, q)
	a = m.M
	ci = fu
	goto bo
bp:
	cj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cj {
		goto M
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ck
	if ck != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	fv = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[136])))
	fw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(fw)+76))
	if cm == 0 {
		goto bq
	}
	fx = m.G5
	fy = m.T0[cm].(func(*base.Module, int32, int32, int32) int32)(m, c, cl, fx)
	a = m.M
	cn = fy
br:
	if 0 <= cn {
		goto bs
	}
	d = 930
	goto a
bq:
	fz = m.G5
	fA = m.Env.PyObject_SetAttr(m, c, cl, fz)
	a = m.M
	cn = fA
	goto br
bs:
	fB = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[137])))
	fC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(fC)+76))
	if cp == 0 {
		goto bt
	}
	fD = m.T0[cp].(func(*base.Module, int32, int32, int32) int32)(m, c, co, C)
	a = m.M
	cq = fD
bu:
	if 0 <= cq {
		goto bv
	}
	d = 931
	goto a
bt:
	fE = m.Env.PyObject_SetAttr(m, c, co, C)
	a = m.M
	cq = fE
	goto bu
bv:
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cr {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cr + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ey
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	e = m.Env.PyObject_VectorcallMethod(m, fG, b+112, int32(-2147483645), int32(0))
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cs {
		goto N
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ct
	if ct != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if e == 0 {
		d = 933
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fH = m.G31
	if cu == fH {
		goto bx
	}
	fI = m.G30
	if cu != fI {
		goto by
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cv != 2 {
		E = cv
		goto O
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	af = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cx {
		cy = cw
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cx + 1
	fJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cy = fJ
bz:
	aN = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(aN)))
	if cz <= 1073741823 {
		aP = aN
		cG = cz
		cH = af
		goto P
	}
	F = aN
	G = af
Q:
	cI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cI {
		g = F
		h = G
		goto f
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cJ
	if cJ == 0 {
		cO = F
		cP = G
		cQ = e
		goto R
	}
	g = F
	h = G
f:
	fU = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[139])))
	fV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(fV)+76))
	if cS == 0 {
		goto bA
	}
	fW = m.T0[cS].(func(*base.Module, int32, int32, int32) int32)(m, c, cR, h)
	a = m.M
	cT = fW
bB:
	cU = 0
	if cU <= cT {
		goto bC
	}
	I = g
	J = 933
	w = h
	K = cU
t:
	dv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dv {
		goto S
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dw
	if dw != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	if I == 0 {
		r = J
		s = K
		goto u
	}
	L = I
	N = J
	O = K
T:
	dx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dx {
		r = N
		s = O
		goto u
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dy
	if dy != 0 {
		r = N
		s = O
		goto u
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	r = N
	s = O
u:
	if s == 0 {
		d = r
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dz {
		d = r
		goto a
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dA
	if dA != 0 {
		d = r
		goto a
	}
	dD = r
	dE = s
	goto a5
U:
	dp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dp {
		goto V
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dq
	if dq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	gi = Fn6302(m)
	a = m.M
	if gi != 0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = do
	dr = m.G1
	if l != 0 {
		goto bE
	}
	ds = 24961
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dr + ds
	gj = m.G24
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_Format(m, gk, dr+48057, b+64)
	a = m.M
bD:
	dt = 933
	if l == 0 {
		d = dt
		goto a
	}
	du = 0
	I = du
	J = dt
	w = l
	K = du
	goto t
R:
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
	g = cO
	h = cP
	goto f
by:
	f = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if f != 0 {
		goto bG
	}
	i = 933
	j = e
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(aP))) = cG + 1
	F = aP
	G = cH
	goto Q
bH:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cE {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cE + 1
bI:
	aO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cF = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741824 <= cF {
		F = aO
		G = ag
		goto Q
	}
	aP = aO
	cG = cF
	cH = ag
	goto P
O:
	if E < 3 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	fK = m.G1
	fL = m.G24
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_Format(m, fM, fK+94881, b+32)
	a = m.M
	i = 933
	j = e
	goto b
bx:
	cA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cA == 2 {
		goto bH
	}
	E = cA
	goto O
bJ:
	cB = 933
	if E < 0 {
		i = cB
		j = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	cC = m.G1
	if E == 1 {
		goto bK
	}
	cD = 24961
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cC + cD
	fO = m.G24
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_Format(m, fP, cC+48057, b+48)
	a = m.M
	i = cB
	j = e
	goto b
bK:
	cD = 95378
	goto bL
bG:
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cK {
		goto W
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cL
	if cL != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	fR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(fR)+112))
	l = m.T0[aQ].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if l == 0 {
		do = 0
		goto U
	}
	H = m.T0[aQ].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if H == 0 {
		do = 1
		goto U
	}
	fS = m.T0[aQ].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	fT = Fn6396(m, fS, 2)
	a = m.M
	if !(0 <= fT) {
		I = H
		J = 933
		w = l
		K = f
		goto t
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cM {
		g = H
		h = l
		goto f
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cN
	if cN != 0 {
		g = H
		h = l
		goto f
	}
	cO = H
	cP = l
	cQ = f
	goto R
bA:
	fX = m.Env.PyObject_SetAttr(m, c, cR, h)
	a = m.M
	cT = fX
	goto bB
bC:
	cV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cV {
		goto X
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cW
	if cW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
X:
	fY = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[140])))
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(fZ)+76))
	if cY == 0 {
		goto bM
	}
	f0 = m.T0[cY].(func(*base.Module, int32, int32, int32) int32)(m, c, cX, g)
	a = m.M
	cZ = f0
bN:
	aR = 0
	if aR <= cZ {
		goto bO
	}
	L = g
	N = 933
	O = aR
	goto T
bM:
	f1 = m.Env.PyObject_SetAttr(m, c, cX, g)
	a = m.M
	cZ = f1
	goto bN
bO:
	c0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c0 {
		goto Y
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c1
	if c1 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c2 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c2 + 1
bP:
	f2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[139])))
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if c4 == 0 {
		goto bQ
	}
	f4 = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, c, c3)
	a = m.M
	v = f4
bR:
	if v != 0 {
		goto bS
	}
	L = c
	N = 935
	O = aR
	goto T
bQ:
	f5 = m.Env.PyObject_GetAttr(m, c, c3)
	a = m.M
	v = f5
	goto bR
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	ah = m.Env.PyObject_VectorcallMethod(m, f7, b+112, int32(-2147483646), int32(0))
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c5 {
		goto Z
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c6
	if c6 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	c7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c7 {
		goto aa
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c8
	if c8 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aa:
	if ah == 0 {
		d = 935
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c9 {
		goto ab
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = da
	if da != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ab:
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[142])))
	n = Fn6279(m, f9)
	a = m.M
	if n == 0 {
		d = 939
		goto a
	}
	ga = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[143])))
	gb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(gb)+72))
	if dc == 0 {
		goto bT
	}
	gc = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, n, db)
	a = m.M
	o = gc
bU:
	if o != 0 {
		goto bV
	}
	i = 939
	j = n
	goto b
bT:
	gd = m.Env.PyObject_GetAttr(m, n, db)
	a = m.M
	o = gd
	goto bU
bV:
	dd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dd {
		goto ac
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = de
	if de != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	ge = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[144])))
	gf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(gf)+76))
	if dg == 0 {
		goto bW
	}
	gg = m.T0[dg].(func(*base.Module, int32, int32, int32) int32)(m, c, df, o)
	a = m.M
	dh = gg
bX:
	di = 0
	if di <= dh {
		goto bY
	}
	I = di
	J = 939
	w = o
	K = 0
	goto t
bW:
	gh = m.Env.PyObject_SetAttr(m, c, df, o)
	a = m.M
	dh = gh
	goto bX
bY:
	dj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dj {
		goto ad
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dk
	if dk != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ad:
	dl = m.G5
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < dm {
		x = dl
		goto D
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = dm + 1
	x = dn
	goto D
bE:
	ds = 95378
	goto bF
}
func Fn7708(m *base.Module, l0 int32) int32 {
	a := m.M
	var cR, e, cS, aG, cT, cU, cV, aH, aI, Q, ac, aJ, aK, aL, aM, aN int32
	var aO, ad, cW, cX, cY, cZ, ae, aP, af, aQ, c0, aR, ag, c1, aS, c2 int32
	var aT, aU, aV, aW, aX, aY, aZ, ah, i, E, a0, a1, ai, c3, c4, A int32
	var R, w, c5, c6, a2, a3, c7, a4, a5, aj, F, c8, c9, ak, S, al int32
	var am, T, U, an, V, ao, ap, da, db, a6, a7, W, dc, X, a8, a9 int32
	var dd, ba, bb, de, x, bc, df, bd, dg, be, dh, bf, di, bg, dj, bh int32
	var dk, bi, bj, bk, aq, dl, dm, dn, bl, do, bm, G, bn, bo, bp, bq int32
	var dp, dq, br, dr, ds, dt, ar, du, bs, dv, dw, dx, as, dy, dz, dA int32
	var dB, at, dC, dD, bt, dE, dF, k, au, dG, bu, bv, dH, dI, dJ, dK int32
	var dL, dM, bw, dN, l, bx, by, Y, bz, B, dO, dP, dQ, bA, bB, C int32
	var dR, dS, dT, bC, bD, bE, bF, bG, dU, H, dV, y, bH, dW, bI, D int32
	var dX, dY, dZ, bJ, bK, bL, bM, I, d0, d1, d2, d3, o, d4, d5, av int32
	var bN, bO, bP, d6, d7, d8, bQ, bR, J, d9, ea, eb, ec, j, ed, Z int32
	var ee, ef, bS, aw, eg, bT, eh, ei, ax, bU, ej, ek, el, bV, bW, ay int32
	var em, en, eo, b, bX, K, ep, eq, er, es, n, et, eu, az, bY, ev int32
	var ew, ex, bZ, ey, ez, b0, b1, b2, b3, L, eA, eB, eC, eD, p, eE int32
	var eF, eG, eH, b4, eI, eJ, b5, b6, b7, b8, N, eK, eL, eM, eN, q int32
	var eO, eP, eQ, eR, b9, eS, eT, ca, cb, cc, cd, O, eU, eV, eW, eX int32
	var r, eY, eZ, e0, e1, ce, e2, e3, cf, cg, ch, ci, P, e4, e5, e6 int32
	var e7, s, e8, e9, fa, fb, cj, fc, fd, ck, cl, cm, cn, co, fe, ff int32
	var z, fg, cp, fh, fi, fj, cq, cr, cs, ct, t, cu, cv, cw, fk, fl int32
	var fm, cx, cy, fn, fo, fp, cz, cA, u, v, f, g, h, cB, cC, aa int32
	var cD, cE, cF, aA, aB, cG, cH, fq, fr, fs, aC, aD, cI, cJ, cK, cL int32
	var c, d, ft, cM, fu, fv, aE, cN, ab, fw, cO, cP, fx, fy, fz, fA int32
	var fB, fC, cQ, aF int32
	var fD, fE int64
	_, _, _, _, _, _, _, _, _ = c0, d4, ed, et, eE, eO, eY, e8, fg
	cR = m.G0
	e = cR - 256
	m.G0 = e
	cS = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[145])))
	if aG == 0 {
		goto C
	}
	if aG != l0 {
		goto D
	}
	aF = 0
h:
	m.G0 = e + 256
	return aF
C:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aH {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aH + 1
E:
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[145]))) = l0
	Q = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[146]))) = Q
	ac = 0
	if Q != 0 {
		goto F
	}
	c = ac
	d = 1
a:
	ft = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[145])))
	if cM == 0 {
		goto G
	}
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[146])))
	if c^1|base.B2i32(fv == 0) != 0 {
		ab = cM
		goto H
	}
	aE = m.G1
	Fn7722(m, aE+18607, d, aE+1923)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[145])))
	if cN == 0 {
		goto d
	}
	ab = cN
H:
	fw = m.G1
	*(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[145]))) = 0
	cO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cO {
		goto d
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cP
	if cP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
d:
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[145])))
	if fC != 0 {
		goto I
	}
	cQ = -1
J:
	aF = cQ
	goto h
D:
	cT = m.G1
	cU = m.G6
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	m.Env.PyErr_SetString(m, cV, cT+89656)
	a = m.M
	aF = -1
	goto h
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aJ {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aJ + 1
K:
	aK = m.G1
	aL = m.Env.PyImport_AddModuleRef(m, aK+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[147]))) = aL
	if aL == 0 {
		c = ac
		d = 1
		goto a
	}
	aM = m.G1
	aN = m.Env.PyImport_AddModuleRef(m, aM+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[148]))) = aN
	if aN == 0 {
		c = ac
		d = 1
		goto a
	}
	aO = 0
	ad = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[145])))
	cX = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[147])))
	cY = m.Env.PyObject_SetAttrString(m, cW, ad+76223, cX)
	a = m.M
	if !(aO <= cY) {
		c = aO
		d = 1
		goto a
	}
	cZ = m.G7
	ae = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if ae&-65536 == 51314688 {
		goto L
	}
	aP = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(ae) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(ae)>>(uint(aP)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = af + 18612
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = af + 49329
	aQ = e + 48
	c0 = m.Env.PyOS_snprintf(m, aQ, int32(200), af+66380, e+aP)
	a = m.M
	aR = 1
	ag = 0
	c1 = m.Env.PyErr_WarnEx(m, ag, aQ, aR)
	a = m.M
	if c1 < ag {
		c = ag
		d = aR
		goto a
	}
L:
	aS = 0
	c2 = m.G1
	aT = m.Env.PyTuple_New(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[149]))) = aT
	if aT == 0 {
		c = aS
		d = 1
		goto a
	}
	aU = 0
	aV = m.G1
	aW = m.Env.PyBytes_FromStringAndSize(m, aV+95378, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[150]))) = aW
	if aW == 0 {
		c = aU
		d = 1
		goto a
	}
	aX = 0
	aY = m.G1
	aZ = m.Env.PyUnicode_FromStringAndSize(m, aY+95378, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[151]))) = aZ
	if aZ == 0 {
		c = aX
		d = 1
		goto a
	}
	ah = 0
	i = m.Env.PyBytes_FromStringAndSize(m, ah, int32(3361))
	a = m.M
	if i == ah {
		c = ah
		d = 1
		goto a
	}
	E = i + 16
	a0 = 0
	a1 = a0
	ai = a0
M:
	c3 = m.G1
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3+411808+ai))))
	A = a1
	R = c4 | 65280
	w = ai + 1
N:
	if R&1 == 0 {
		goto O
	}
	c5 = m.G1
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c5+411808+w))))
	*(*uint8)(unsafe.Add(a, uint32(E+A))) = uint8(c6)
	a2 = 1
	T = A + a2
	U = w + a2
P:
	if 3361 <= uint32(T) {
		goto Q
	}
	if R&512 == 0 {
		a1 = T
		ai = U
		goto M
	}
	A = T
	R = int32(uint32(R) >> 1)
	w = U
	goto N
Q:
	if U != 1960 {
		goto R
	}
	an = 0
	V = an
	ao = an
	ap = an
S:
	da = m.G1
	db = int32(*(*uint16)(unsafe.Add(a, uint32(da+411488+V))))
	a6 = db & 2047
	a7 = 0
	W = m.Env.PyUnicode_DecodeUTF8(m, E+ao, a6, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = W
	if W == a7 {
		X = W
		goto i
	}
	if uint32(ap) < 10 {
		X = W
		goto i
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(e)+48))
	X = dc
i:
	if X != 0 {
		goto T
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		goto g
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	c = 0
	d = 1
	goto a
O:
	a3 = w + 2
	c7 = m.G1
	a4 = c7 + 411808 + w
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(a4))))
	aj = a5 & 255
	F = int32(*(*uint8)(unsafe.Add(a, uint32(a4+1))))
	if a5 <= -1 {
		goto U
	}
	ak = a3
	S = F
	al = aj
j:
	am = S + 3
	if am == 0 {
		goto V
	}
	base.MemoryCopy(m, E+A, E+(A-(al+S))+-3, am)
V:
	T = am + A
	U = ak
	goto P
U:
	if !(base.I32_extend8_s(F) < 0) {
		ak = a3
		S = F & 31
		al = F<<2&384 + aj
		goto j
	}
	c8 = m.G1
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c8+411808+w+2))))
	ak = w + 3
	S = c9
	al = F<<7&16256 + aj
	goto j
k:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	c = cK
	d = cL
	goto a
R:
	fq = m.G1
	fr = m.G6
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	m.Env.PyErr_SetString(m, fs, fq+64509)
	a = m.M
	aC = 0
	aD = 1
	cI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cI {
		c = aC
		d = aD
		goto a
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cJ
	if cJ != 0 {
		c = aC
		d = aD
		goto a
	}
	cK = aC
	cL = aD
	goto k
W:
	de = m.G1
	x = E + ba
	bc = m.Env.PyBytes_FromStringAndSize(m, x, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[152]))) = bc
	if bc == 0 {
		goto f
	}
	df = m.G1
	bd = m.Env.PyBytes_FromStringAndSize(m, x+2, int32(64))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[153]))) = bd
	if bd == 0 {
		goto f
	}
	dg = m.G1
	be = m.Env.PyBytes_FromStringAndSize(m, x+66, int32(35))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[154]))) = be
	if be == 0 {
		goto f
	}
	dh = m.G1
	bf = m.Env.PyBytes_FromStringAndSize(m, x+101, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[155]))) = bf
	if bf == 0 {
		goto f
	}
	di = m.G1
	bg = m.Env.PyBytes_FromStringAndSize(m, x+105, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[156]))) = bg
	if bg == 0 {
		goto f
	}
	dj = m.G1
	bh = m.Env.PyBytes_FromStringAndSize(m, x+110, int32(80))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[157]))) = bh
	if bh == 0 {
		goto f
	}
	dk = m.G1
	bi = m.Env.PyBytes_FromStringAndSize(m, x+190, int32(45))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[158]))) = bi
	if bi == 0 {
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bj {
		goto l
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bk
	if bk != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	aq = 152
X:
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl+895716+aq)))
	dn = m.Env.PyObject_Hash(m, dm)
	a = m.M
	if dn == -1 {
		goto g
	}
	bl = aq + 4
	if bl != 488 {
		aq = bl
		goto X
	}
	do = m.G8
	*(*int32)(unsafe.Add(a, uint32(e))) = do
	bm = 1
	G = m.Env.PyTuple_Pack(m, bm, e)
	a = m.M
	if G == 0 {
		goto Y
	}
	bn = m.G1
	bo = Fn7709(m, 0, bn+751816, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[159]))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bp {
		br = bo
		goto Z
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bq
	if bq != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aa:
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[159])))
	br = dq
Z:
	if br != 0 {
		goto m
	}
Y:
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto m
	}
	c = 1
	d = bm
	goto a
T:
	dd = m.G1
	*(*int32)(unsafe.Add(a, uint32(dd+895716+V+152))) = X
	ba = ao + a6
	bb = ap + 1
	if bb != 77 {
		V = V + 4
		ao = ba
		ap = bb
		goto S
	}
	goto W
f:
	aA = 0
	aB = 1
	cG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cG {
		c = aA
		d = aB
		goto a
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cH
	if cH == 0 {
		cK = aA
		cL = aB
		goto k
	}
	c = aA
	d = aB
	goto a
m:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds != 0 {
		goto c
	}
	dt = m.Env.PyErr_Occurred(m)
	a = m.M
	if dt != 0 {
		goto c
	}
	ar = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[159])))
	bs = Fn7709(m, du, ar+751896, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[160]))) = bs
	if bs != 0 {
		goto ab
	}
	dv = m.Env.PyErr_Occurred(m)
	a = m.M
	if dv != 0 {
		goto c
	}
ab:
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[161])))
	if dx == 0 {
		goto ac
	}
	as = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[145])))
	dz = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[162])))
	dA = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[163])))
	dB = m.Env.PyObject_SetAttr(m, dy, dz, dA)
	a = m.M
	if dB < 0 {
		goto c
	}
ac:
	at = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if at == 0 {
		goto c
	}
	dC = m.G1
	dD = m.Env.PyDict_GetItemString(m, at, dC+18612)
	a = m.M
	if dD != 0 {
		goto ad
	}
	bt = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[145])))
	dF = m.Env.PyDict_SetItemString(m, at, bt+18612, dE)
	a = m.M
	if dF < 0 {
		goto c
	}
ad:
	k = m.G1
	au = m.G9
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[164]))) = au
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[165]))) = au
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[166]))) = au
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[167]))) = k + 896168
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[168]))) = k + 896124
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[169]))) = k + 896092
	dG = m.G5
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = dG
	bu = 1
	bv = m.Env.PyTuple_FromArray(m, e+48, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[170]))) = bv
	if bv != 0 {
		goto ae
	}
	c = 1
	d = bu
	goto a
c:
	cF = 1
	c = cF
	d = cF
	goto a
ae:
	dH = Fn7710(m)
	a = m.M
	if dH < 0 {
		goto c
	}
	dI = Fn7711(m)
	a = m.M
	if dI < 0 {
		goto c
	}
	dJ = Fn7712(m)
	a = m.M
	if dJ < 0 {
		goto c
	}
	dK = Fn7713(m)
	a = m.M
	if dK < 0 {
		goto c
	}
	dL = Fn7714(m)
	a = m.M
	if dL < 0 {
		goto c
	}
	dM = Fn7715(m)
	a = m.M
	if dM < 0 {
		goto c
	}
	bw = m.G1
	fD = *(*int64)(unsafe.Add(a, uint32(bw)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = fD
	dN = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[172])))
	l = Fn7716(m, dN, e+48, 2)
	a = m.M
	if l == 0 {
		goto c
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[173])))
	Y = 1
	bz = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[171])))
	B = Fn7717(m, l, bz)
	a = m.M
	if B == 0 {
		u = Y
		v = l
		goto e
	}
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[146])))
	dQ = m.Env.PyDict_SetItem(m, dP, bz, B)
	a = m.M
	if dQ < 0 {
		f = Y
		g = B
		h = l
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bA {
		goto n
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bB
	if bB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	C = Fn7717(m, l, by)
	a = m.M
	if C == 0 {
		u = Y
		v = l
		goto e
	}
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[146])))
	dT = m.Env.PyDict_SetItem(m, dS, by, C)
	a = m.M
	if dT < 0 {
		f = Y
		g = C
		h = l
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bC {
		goto o
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bD
	if bD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bE {
		goto p
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bF
	if bF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	bG = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = dU
	H = 1
	dV = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[175])))
	y = Fn7716(m, dV, e+48, H)
	a = m.M
	if y != 0 {
		goto af
	}
	c = H
	d = 2
	goto a
b:
	cB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cB {
		goto q
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cC
	if cC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	aa = 1
	if g == 0 {
		c = aa
		d = f
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cD {
		c = aa
		d = f
		goto a
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cE
	if cE != 0 {
		c = aa
		d = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = aa
	d = f
	goto a
e:
	f = u
	g = 0
	h = v
	goto b
af:
	bH = 2
	dW = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[174])))
	D = Fn7717(m, y, bI)
	a = m.M
	if D == 0 {
		u = bH
		v = y
		goto e
	}
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[146])))
	dZ = m.Env.PyDict_SetItem(m, dY, bI, D)
	a = m.M
	if dZ < 0 {
		f = bH
		g = D
		h = y
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bJ {
		goto r
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bK
	if bK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	bL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bL {
		goto s
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bM
	if bM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	I = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[176])))
	d1 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[177])))
	d2 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[146])))
	d3 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[178])))
	o = Fn7718(m, I+751696, d0, d1, d2, d3)
	a = m.M
	if o == 0 {
		c = H
		d = 5
		goto a
	}
	d4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, o)
	a = m.M
	d5 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = av
	bN = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bN {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bN + 1
ag:
	bO = 0
	bP = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[146])))
	d7 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[176])))
	d8 = m.Env.PyDict_SetItem(m, d6, d7, o)
	a = m.M
	if !(bO <= d8) {
		f = 5
		g = bO
		h = o
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bQ {
		goto t
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bR
	if bR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	J = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[179])))
	ea = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[177])))
	eb = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[146])))
	ec = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[180])))
	j = Fn7718(m, J+751712, d9, ea, eb, ec)
	a = m.M
	if j == 0 {
		c = H
		d = 24
		goto a
	}
	ed = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j)
	a = m.M
	Z = 0
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[181])))
	bS = m.Env.PyObject_CallObject(m, ef, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = bS
	aw = 24
	if bS == Z {
		f = aw
		g = Z
		h = j
		goto b
	}
	eg = m.G1
	fE = *(*int64)(unsafe.Add(a, uint32(eg)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = fE
	bT = m.Env.PyTuple_FromArray(m, e+48, int32(2))
	a = m.M
	if bT == 0 {
		f = aw
		g = Z
		h = j
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(j)+56))
	*(*int32)(unsafe.Add(a, uint32(eh)+8)) = bT
	ei = m.G2
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = ei + 4227
	ax = 0
	bU = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[146])))
	ek = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[179])))
	el = m.Env.PyDict_SetItem(m, ej, ek, j)
	a = m.M
	if el < ax {
		f = aw
		g = ax
		h = j
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bV {
		goto u
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bW
	if bW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	ay = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[183])))
	en = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[177])))
	eo = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[184])))
	b = Fn7720(m, em, en, eo)
	a = m.M
	if b == 0 {
		c = H
		d = 78
		goto a
	}
	bX = 114
	K = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[185])))
	eq = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[177])))
	er = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[146])))
	es = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[186])))
	n = Fn7718(m, K+751736, ep, eq, er, es)
	a = m.M
	if n == 0 {
		f = bX
		g = ax
		h = b
		goto b
	}
	et = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n)
	a = m.M
	eu = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = az
	bY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bY {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bY + 1
ah:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ew = m.G9
	ex = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[187])))
	if ev != ew {
		goto ai
	}
	ey = m.Env.PyDict_SetItem(m, b, bZ, n)
	a = m.M
	b0 = ey
aj:
	if 0 <= b0 {
		goto ak
	}
	f = bX
	g = n
	h = b
	goto b
ai:
	ez = m.Env.PyObject_SetItem(m, b, bZ, n)
	a = m.M
	b0 = ez
	goto aj
ak:
	b1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b1 {
		goto v
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b2
	if b2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	b3 = 120
	L = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[188])))
	eB = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[177])))
	eC = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[146])))
	eD = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[189])))
	p = Fn7718(m, L+751752, eA, eB, eC, eD)
	a = m.M
	if p == 0 {
		u = b3
		v = b
		goto e
	}
	eE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eG = m.G9
	eH = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[190])))
	if eF != eG {
		goto al
	}
	eI = m.Env.PyDict_SetItem(m, b, b4, p)
	a = m.M
	b5 = eI
am:
	if b5 < 0 {
		f = b3
		g = p
		h = b
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b6 {
		goto w
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b7
	if b7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	b8 = 133
	N = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[191])))
	eL = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[177])))
	eM = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[146])))
	eN = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[192])))
	q = Fn7718(m, N+751768, eK, eL, eM, eN)
	a = m.M
	if q == 0 {
		u = b8
		v = b
		goto e
	}
	eO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eQ = m.G9
	eR = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[193])))
	if eP != eQ {
		goto an
	}
	eS = m.Env.PyDict_SetItem(m, b, b9, q)
	a = m.M
	ca = eS
ao:
	if ca < 0 {
		f = b8
		g = q
		h = b
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cb {
		goto x
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cc
	if cc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	cd = 159
	O = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[194])))
	eV = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[177])))
	eW = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[146])))
	eX = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[195])))
	r = Fn7718(m, O+751784, eU, eV, eW, eX)
	a = m.M
	if r == 0 {
		u = cd
		v = b
		goto e
	}
	eY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e0 = m.G9
	e1 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[196])))
	if eZ != e0 {
		goto ap
	}
	e2 = m.Env.PyDict_SetItem(m, b, ce, r)
	a = m.M
	cf = e2
aq:
	if cf < 0 {
		f = cd
		g = r
		h = b
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cg {
		goto y
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ch
	if ch != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	ci = 167
	P = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[197])))
	e5 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[177])))
	e6 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[146])))
	e7 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[198])))
	s = Fn7718(m, P+751800, e4, e5, e6, e7)
	a = m.M
	if s == 0 {
		u = ci
		v = b
		goto e
	}
	e8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fa = m.G9
	fb = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[199])))
	if e9 != fa {
		goto ar
	}
	fc = m.Env.PyDict_SetItem(m, b, cj, s)
	a = m.M
	ck = fc
as:
	if ck < 0 {
		f = ci
		g = s
		h = b
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cl {
		goto z
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cm
	if cm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	cn = 78
	co = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[183])))
	ff = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[149])))
	z = Fn7721(m, fe, ff, b)
	a = m.M
	if z == 0 {
		u = cn
		v = b
		goto e
	}
	fg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	cp = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[146])))
	fi = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[183])))
	fj = m.Env.PyDict_SetItem(m, fh, fi, z)
	a = m.M
	if fj < 0 {
		f = cn
		g = z
		h = b
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cq {
		goto A
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cr
	if cr != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	cs = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cs {
		goto B
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ct
	if ct != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
B:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		goto c
	}
	cu = 0
	cv = 1
	cw = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[200])))
	fl = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[201])))
	fm = m.Env.PyDict_SetItem(m, t, fk, fl)
	a = m.M
	if fm < cu {
		f = cv
		g = cu
		h = t
		goto b
	}
	cx = 0
	cy = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[146])))
	fo = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[202])))
	fp = m.Env.PyDict_SetItem(m, fn, fo, t)
	a = m.M
	if fp < cx {
		f = cv
		g = cx
		h = t
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cz {
		goto d
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cA
	if cA != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
al:
	eJ = m.Env.PyObject_SetItem(m, b, b4, p)
	a = m.M
	b5 = eJ
	goto am
an:
	eT = m.Env.PyObject_SetItem(m, b, b9, q)
	a = m.M
	ca = eT
	goto ao
ap:
	e3 = m.Env.PyObject_SetItem(m, b, ce, r)
	a = m.M
	cf = e3
	goto aq
ar:
	fd = m.Env.PyObject_SetItem(m, b, cj, s)
	a = m.M
	ck = fd
	goto as
G:
	fx = m.Env.PyErr_Occurred(m)
	a = m.M
	if fx != 0 {
		goto d
	}
	fy = m.G1
	fz = m.G3
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	m.Env.PyErr_SetString(m, fA, fy+18607)
	a = m.M
	goto d
I:
	cQ = 0
	goto J
}
func Fn8342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var er, b, bs, es, ae, bt, aK, bu, aL, bv, et, eu, aM, bw, aN, bx int32
	var af, ev, ew, ex, ey, ez, by, aO, aP, bz, eA, bA, bB, aQ, H, I int32
	var eB, eC, eD, eE, bC, aR, c, bD, r, eF, aS, w, eG, bE, aT, bF int32
	var aU, bG, eH, x, g, l, bH, eI, eJ, d, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, s, aV, bR, J, bS, K, bT, p, e, bU, eK, aW, eL int32
	var R, bV, bW, eM, eN, eO, bX, f, eP, eQ, eR, eS, bY, eT, bZ, aX int32
	var b0, aY, aZ, b1, b2, a0, b3, eU, S, b4, a1, a2, b5, eV, b6, a3 int32
	var L, eW, eX, eY, ag, a4, b7, a5, b8, eZ, b9, a6, ca, e0, cb, T int32
	var a7, e1, ah, cc, cd, e2, e3, ai, ce, cf, cg, ch, ci, cj, a8, ck int32
	var cl, e4, e5, aj, cm, cn, co, cp, ak, cq, cr, cs, al, ct, cu, cv int32
	var am, cw, cx, cy, an, cz, cA, cB, cC, cD, cE, cF, t, e6, a9, y int32
	var e7, cG, ba, cH, bb, cI, e8, ao, h, i, cJ, e9, fa, U, cK, cL int32
	var bc, cM, ap, cN, cO, cP, cQ, cR, cS, cT, fb, fc, fd, cU, cV, bd int32
	var V, fe, z, u, ff, cW, fg, fh, fi, fj, fk, be, cX, bf, cY, fl int32
	var cZ, bg, c0, fm, fn, bh, fo, aq, c1, ar, c2, c3, c4, as, c5, c6 int32
	var c7, c8, c9, da, db, fp, fq, fr, dc, at, dd, de, df, dg, au, dh int32
	var di, fs, dj, ft, dk, fu, fv, A, W, dl, dm, dn, do, N, fw, bi int32
	var B, fx, dp, bj, dq, bk, dr, fy, av, n, o, ds, fz, fA, O, dt int32
	var du, dv, dw, aw, dx, dy, dz, dA, dB, dC, dD, dE, ax, dF, fB, ay int32
	var C, v, fC, dG, fD, fE, fF, fG, fH, bl, dH, dI, bm, fI, dJ, bn int32
	var dK, fJ, fK, bo, dL, dM, fL, fM, az, dN, dO, X, dP, aA, dQ, dR int32
	var dS, dT, dU, dV, dW, dX, fN, bp, fO, fP, dY, dZ, d0, P, d1, Q int32
	var d2, aB, d3, d4, d5, d6, Y, d7, d8, j, k, aC, d9, ea, Z, aa int32
	var aD, eb, ec, aE, ed, ee, ef, bq, br, D, E, F, eg, eh, G, q int32
	var aF, ei, ej, aG, ek, el, ab, aH, fQ, fR, fS, aI, em, en, aJ, eo int32
	var ep, eq, ac, ad int32
	var fT int64
	_, _, _, _, _ = ex, e3, fd, fr, fS
	er = m.G0
	b = er - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	bs = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = es
	fT = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fT
	if l3 == 0 {
		goto ab
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae < 0 {
		goto i
	}
	if ae == 0 {
		goto ab
	}
	bt = l1 + l2<<2
	switch l2 {
	case 0:
		goto ax
	case 1:
		goto ac
	case 2:
		goto ay
	default:
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 50012
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 24961
	ev = m.G10
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, af+94797, b+32)
	a = m.M
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aJ == 0 {
		goto t
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eo {
		goto t
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ep
	if ep != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
t:
	eq = m.G1
	Fn8063(m, eq+49987, 491, eq+1558)
	a = m.M
	ac = 0
	ad = b
k:
	m.G0 = ad + 128
	return ac
i:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aI == 0 {
		goto j
	}
	em = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < em {
		goto j
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = en
	if en != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto j
c:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH + 50012
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH + 24961
	fQ = m.G10
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.Env.PyErr_Format(m, fR, aH+94797, b+64)
	a = m.M
	goto i
aA:
	ab = H + 2
	goto c
aB:
	ab = H + 3
	goto c
l:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bD
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(r)+92))
	aS = eF
aC:
	w = *(*int32)(unsafe.Add(a, uint32(aS)))
	if w == 0 {
		goto aD
	}
	eG = m.G5
	if w != eG {
		goto aE
	}
aD:
	bE = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if bE != 0 {
		aS = bE
		goto aC
	}
	aT = 0
	x = aT
	g = aT
	l = aT
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bH + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aR
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	d = m.Env.PyObject_VectorcallMethod(m, eJ, b+88, int32(-2147483646), int32(0))
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		goto ad
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ
	if bJ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	if d == 0 {
		goto aH
	}
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bK
	if g == bK {
		goto u
	}
	bL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bL {
		goto u
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bM
	if bM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if x == 0 {
		goto v
	}
	bN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bN {
		goto v
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bO
	if bO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	if l == 0 {
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bP {
		goto b
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bQ
	if bQ == 0 {
		goto ae
	}
b:
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(t)+92))
	a9 = e6
aI:
	y = *(*int32)(unsafe.Add(a, uint32(a9)))
	if y == 0 {
		goto aJ
	}
	e7 = m.G5
	if y != e7 {
		goto aK
	}
aJ:
	cG = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if cG != 0 {
		a9 = cG
		goto aI
	}
	ba = 0
	ao = ba
	h = ba
	i = ba
aL:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cJ {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cJ + 1
aM:
	if d == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	U = m.Env.PyObject_VectorcallMethod(m, fa, b+88, int32(-2147483646), int32(0))
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cK {
		goto af
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cL
	if cL != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bc
	if U == bc {
		goto m
	}
	cM = *(*int32)(unsafe.Add(a, uint32(t)+92))
	ap = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = ao
	if ap == 0 {
		goto w
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cN {
		goto w
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cO
	if cO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
w:
	if h == 0 {
		goto x
	}
	cP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cP {
		goto x
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cQ
	if cQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if i == 0 {
		D = d
		E = U
		F = b
		goto n
	}
	cR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cR {
		D = d
		E = U
		F = b
		goto n
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cS
	if cS != 0 {
		D = d
		E = U
		F = b
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	D = d
	E = U
	F = b
n:
	eg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eg {
		G = E
		q = F
		goto y
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eh
	if eh != 0 {
		G = E
		q = F
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	G = E
	q = F
y:
	aF = *(*int32)(unsafe.Add(a, uint32(q)+104))
	if aF == 0 {
		goto z
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ei {
		goto z
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ej
	if ej != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
z:
	aG = *(*int32)(unsafe.Add(a, uint32(q)+108))
	if aG == 0 {
		ac = G
		ad = q
		goto k
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ek {
		ac = G
		ad = q
		goto k
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = el
	if el != 0 {
		ac = G
		ad = q
		goto k
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	ac = G
	ad = q
	goto k
ag:
	by = (2 - l2) & 3
	if by == 0 {
		aQ = l2
		goto aO
	}
	aO = l2
	aP = b + 104 + l2<<2
	bz = by
aP:
	eA = *(*int32)(unsafe.Add(a, uint32(aP)))
	if eA == 0 {
		ab = aO
		goto c
	}
	bA = aO + 1
	bB = bz + -1
	if bB != 0 {
		aO = bA
		aP = aP + 4
		bz = bB
		goto aP
	}
	aQ = bA
aO:
	if uint32(l2+1) < 3 {
		goto l
	}
	H = aQ
	I = b + 104 + aQ<<2
aQ:
	eB = *(*int32)(unsafe.Add(a, uint32(I)))
	if eB == 0 {
		ab = H
		goto c
	}
	eC = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if eC != 0 {
		goto aR
	}
	ab = H + 1
	goto c
ax:
	ey = m.G1
	ez = Fn8248(m, l3, bt, b+88, b+104, l2, ae, ey+50012)
	a = m.M
	if ez < 0 {
		goto i
	}
	goto ag
ab:
	if l2 != 2 {
		goto az
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bw {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bw + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bx {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bx + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN
	goto l
ac:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bv {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bv + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	et = m.G1
	eu = Fn8248(m, l3, bt, b+88, b+104, l2, ae, et+50012)
	a = m.M
	if eu < 0 {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto ag
ay:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bu {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bu + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aK
	goto ac
aR:
	eD = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if eD == 0 {
		goto aA
	}
	eE = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if eE == 0 {
		goto aB
	}
	bC = H + 4
	if bC != 2 {
		H = bC
		I = I + 16
		goto aQ
	}
	goto l
aE:
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bF {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bF + 1
aW:
	aU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bG {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bG + 1
aX:
	eH = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	x = w
	g = aU
	l = eH
	goto aF
ah:
	if bq == 0 {
		G = br
		q = b
		goto y
	}
	D = bq
	E = br
	F = b
	goto n
d:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aD == 0 {
		goto A
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eb {
		goto A
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ec
	if ec != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
A:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aE == 0 {
		goto B
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ed {
		goto B
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ee
	if ee != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
B:
	ef = m.G1
	Fn8063(m, ef+49987, aa, ef+1558)
	a = m.M
	bq = Z
	br = 0
	goto ah
a:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aC == 0 {
		Z = j
		aa = k
		goto d
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d9 {
		Z = j
		aa = k
		goto d
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ea
	if ea != 0 {
		Z = j
		aa = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	Z = j
	aa = k
	goto d
C:
	d2 = *(*int32)(unsafe.Add(a, uint32(r)+92))
	aB = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = x
	if aB == 0 {
		goto D
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d3 {
		goto D
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d4
	if d4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
D:
	if g == 0 {
		goto E
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d5 {
		goto E
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d6
	if d6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	Y = 0
	if l == Y {
		j = Y
		k = Q
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d7 {
		j = Y
		k = Q
		goto a
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d8
	if d8 != 0 {
		j = Y
		k = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	j = Y
	k = Q
	goto a
ae:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
aH:
	s = *(*int32)(unsafe.Add(a, uint32(r)+88))
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = s
	if s != 0 {
		goto aY
	}
	bR = 0
	p = bR
	e = bR
F:
	bU = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[207])))
	aW = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[208])))
	eL = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eK, aW, eL)
	a = m.M
	if R == 0 {
		goto aZ
	}
	bV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bV {
		f = R
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bV + 1
	f = R
ai:
	if e == f {
		ah = 1
		goto G
	}
	eP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+84))
	if -1 < eQ {
		goto H
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if eR&64 == 0 {
		goto H
	}
	eS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(eS)+84))
	if -1 < bY {
		goto aj
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if eT&64 == 0 {
		goto aj
	}
	bZ = 1
	if e == f {
		S = bZ
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if aX == 0 {
		goto a0
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if 1 <= b0 {
		goto a1
	}
	b4 = 0
a2:
	ah = b4
G:
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cc {
		goto ak
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cd
	if cd != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ak:
	if s == 0 {
		goto al
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if e2 == p {
		goto al
	}
	e3 = m.Env.PyException_SetTraceback(m, s, p)
	a = m.M
al:
	ai = *(*int32)(unsafe.Add(a, uint32(r)+88))
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = s
	if ai == 0 {
		goto I
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ce {
		goto I
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cf
	if cf != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
I:
	if e == 0 {
		goto J
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cg {
		goto J
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ch
	if ch != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	if p == 0 {
		goto K
	}
	ci = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ci {
		goto K
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cj
	if cj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a8
	if ah != 0 {
		goto a3
	}
	Q = 506
	goto C
aY:
	J = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	bS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bS {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bS + 1
a4:
	K = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	if K == 0 {
		p = 0
		e = J
		goto F
	}
	bT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bT {
		p = K
		e = J
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bT + 1
	p = K
	e = J
	goto F
aZ:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto a5
	}
	eM = m.G15
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_GivenExceptionMatches(m, bW, eN)
	a = m.M
	if eO == 0 {
		goto a6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	bX = Fn8070(m, aW)
	a = m.M
	if bX != 0 {
		f = bX
		goto ai
	}
a6:
	Q = 507
	goto C
H:
	e1 = m.Env.PyErr_GivenExceptionMatches(m, e, f)
	a = m.M
	ah = e1
	goto G
aj:
	if bY&67108864 == 0 {
		goto H
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= a1 {
		goto a7
	}
	a7 = 0
am:
	ah = a7
	goto G
e:
	b4 = S
	goto a2
a0:
	a0 = e
a8:
	if a0 == 0 {
		goto a9
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(a0)+128))
	if b3 != f {
		a0 = b3
		goto a8
	}
	S = bZ
	goto e
a1:
	aY = aX + 16
	aZ = b0 + -1
ba:
	b1 = *(*int32)(unsafe.Add(a, uint32(aY)))
	b2 = base.B2i32(b1 == f)
	if b1 == f {
		S = b2
		goto e
	}
	if aZ != 0 {
		aY = aY + 4
		aZ = aZ + -1
		goto ba
	}
	S = b2
	goto e
a9:
	eU = m.G18
	S = base.B2i32(f == eU)
	goto e
a7:
	a2 = f + 16
	b5 = a1
bb:
	eV = *(*int32)(unsafe.Add(a, uint32(a2)))
	if e == eV {
		goto bc
	}
	b6 = b5 + -1
	if b6 != 0 {
		a2 = a2 + 4
		b5 = b6
		goto bb
	}
	a3 = 0
bd:
	L = *(*int32)(unsafe.Add(a, uint32(f+16+a3<<2)))
	eW = *(*int32)(unsafe.Add(a, uint32(L)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+84))
	if -1 < eX {
		goto f
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(L)+87)))
	if eY&64 == 0 {
		goto f
	}
	ag = 1
	if e == L {
		T = ag
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if a4 == 0 {
		goto be
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if b7 < 1 {
		goto f
	}
	a5 = a4 + 16
	b8 = b7
bf:
	eZ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if eZ == L {
		T = ag
		goto g
	}
	b9 = b8 + -1
	if b9 == 0 {
		goto f
	}
	a5 = a5 + 4
	b8 = b9
	goto bf
bc:
	a7 = 1
	goto am
g:
	a7 = T
	goto am
bg:
	T = 0
	goto g
f:
	cb = a3 + 1
	if cb != a1 {
		a3 = cb
		goto bd
	}
	goto bg
be:
	a6 = e
bh:
	if a6 == 0 {
		goto bi
	}
	ca = *(*int32)(unsafe.Add(a, uint32(a6)+128))
	if ca != L {
		a6 = ca
		goto bh
	}
	T = ag
	goto g
bi:
	e0 = m.G18
	if L == e0 {
		T = ag
		goto g
	}
	goto f
a3:
	ck = m.G1
	Fn8063(m, ck+49987, 506, ck+1558)
	a = m.M
	Fn8261(m, r, b+116, b+120, b+124)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cl + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aR
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	aj = m.Env.PyObject_VectorcallMethod(m, e5, b+88, int32(-2147483646), int32(0))
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cm {
		goto an
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cn
	if cn != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	if aj == 0 {
		Q = 508
		goto C
	}
	co = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < co {
		goto ao
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cp
	if cp != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ao:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ak == 0 {
		goto L
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cq {
		goto L
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cr
	if cr != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
L:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cs
	al = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if al == cs {
		goto M
	}
	ct = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ct {
		goto M
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cu
	if cu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
M:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cv
	am = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if am == cv {
		goto N
	}
	cw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cw {
		goto N
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cx
	if cx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
N:
	cy = *(*int32)(unsafe.Add(a, uint32(r)+92))
	an = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = x
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cz
	if an == cz {
		goto O
	}
	cA = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cA {
		goto O
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cB
	if cB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
O:
	if g == 0 {
		goto P
	}
	cC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cC {
		goto P
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cD
	if cD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
P:
	if l == 0 {
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cE {
		goto b
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cF
	if cF != 0 {
		goto b
	}
	goto ae
aK:
	cH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cH {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cH + 1
bk:
	bb = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cI {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cI + 1
bl:
	e8 = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	ao = y
	h = bb
	i = e8
	goto aL
m:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bd
	V = *(*int32)(unsafe.Add(a, uint32(t)+88))
	fe = m.G24
	if V == bd {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(V)+4))
	u = *(*int32)(unsafe.Add(a, uint32(fe)))
	if z != u {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = 0
	ar = V
bn:
	c2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c2 {
		goto Q
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c3
	if c3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
Q:
	c4 = *(*int32)(unsafe.Add(a, uint32(t)+92))
	as = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = ao
	if as == 0 {
		goto R
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c5 {
		goto R
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c6
	if c6 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
R:
	if h == 0 {
		goto S
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c7 {
		goto S
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c8
	if c8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	if i == 0 {
		goto T
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c9 {
		goto T
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = da
	if da != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	if d != 0 {
		goto bo
	}
	db = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = db + 8081
	fp = m.G37
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_Format(m, fq, db+9457, b)
	a = m.M
	d1 = 0
bp:
	j = d1
	k = 519
	goto a
aN:
	cT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cT + 8081
	fb = m.G37
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_Format(m, fc, cT+9457, b+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cU {
		goto m
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cV
	if cV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto m
bo:
	fs = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[210])))
	ft = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(ft)+72))
	if dk == 0 {
		goto bq
	}
	fu = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, c, dj)
	a = m.M
	A = fu
br:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = A
	if A != 0 {
		goto bs
	}
	Z = d
	aa = 519
	goto d
o:
	dc = *(*int32)(unsafe.Add(a, uint32(t)+92))
	at = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = ao
	if at == 0 {
		goto U
	}
	dd = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dd {
		goto U
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = de
	if de != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
U:
	if h == 0 {
		goto V
	}
	df = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < df {
		goto V
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dg
	if dg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	au = 514
	if i == 0 {
		j = d
		k = au
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dh {
		j = d
		k = au
		goto a
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = di
	if di != 0 {
		j = d
		k = au
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = d
	k = au
	goto a
bm:
	ff = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(ff)+84))
	if cW&67108864 == 0 {
		goto bt
	}
	fg = Fn8260(m, z, u)
	a = m.M
	bh = fg
ap:
	if bh == 0 {
		goto o
	}
	fo = *(*int32)(unsafe.Add(a, uint32(t)+88))
	aq = fo
aq:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = c1
	if aq == c1 {
		goto Q
	}
	ar = aq
	goto bn
bt:
	fh = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+84))
	if -1 < fi {
		goto p
	}
	if -1 < cW {
		goto p
	}
	fj = *(*int32)(unsafe.Add(a, uint32(z)+84))
	if fj&1073741824 == 0 {
		goto p
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if fk&64 == 0 {
		goto p
	}
	be = *(*int32)(unsafe.Add(a, uint32(z)+172))
	if be == 0 {
		goto bu
	}
	cX = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if cX < 1 {
		goto o
	}
	bf = be + 16
	cY = cX
bv:
	fl = *(*int32)(unsafe.Add(a, uint32(bf)))
	if fl == u {
		aq = V
		goto aq
	}
	cZ = cY + -1
	if cZ == 0 {
		goto o
	}
	bf = bf + 4
	cY = cZ
	goto bv
p:
	fn = m.Env.PyErr_GivenExceptionMatches(m, z, u)
	a = m.M
	bh = fn
	goto ap
bu:
	bg = z
bw:
	if bg == 0 {
		goto bx
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(bg)+128))
	if c0 != u {
		bg = c0
		goto bw
	}
	aq = V
	goto aq
bx:
	fm = m.G18
	bh = base.B2i32(u == fm)
	goto ap
bq:
	fv = m.Env.PyObject_GetAttr(m, c, dj)
	a = m.M
	A = fv
	goto br
bs:
	W = Fn8336(m, d, A, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = W
	if W == 0 {
		d1 = d
		goto bp
	}
	dl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dl {
		goto ar
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dm
	if dm != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ar:
	dn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dn {
		goto as
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = do
	if do != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	N = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(N)+92))
	bi = fw
by:
	B = *(*int32)(unsafe.Add(a, uint32(bi)))
	if B == 0 {
		goto bz
	}
	fx = m.G5
	if B != fx {
		goto bA
	}
bz:
	dp = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if dp != 0 {
		bi = dp
		goto by
	}
	bj = 0
	av = bj
	n = bj
	o = bj
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	ds = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ds {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ds + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = W
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	O = m.Env.PyObject_VectorcallMethod(m, fA, b+88, int32(-2147483646), int32(0))
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dt {
		goto at
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = du
	if du != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
at:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dv
	if O == dv {
		goto bD
	}
	dw = *(*int32)(unsafe.Add(a, uint32(N)+92))
	aw = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = av
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dx
	if aw == dx {
		goto W
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dy {
		goto W
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dz
	if dz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
W:
	if o == 0 {
		goto X
	}
	dA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dA {
		goto X
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dB
	if dB != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
X:
	if n == 0 {
		P = O
		goto h
	}
	dC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dC {
		P = O
		goto h
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dD
	if dD != 0 {
		P = O
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	P = O
h:
	bq = W
	br = P
	goto ah
bA:
	dq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dq {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = dq + 1
bE:
	bk = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dr {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dr + 1
bF:
	fy = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	av = B
	n = fy
	o = bk
	goto bB
bD:
	dE = 521
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ax
	dF = *(*int32)(unsafe.Add(a, uint32(N)+88))
	fB = m.G24
	if dF == ax {
		X = dE
		goto q
	}
	if O != 0 {
		goto bG
	}
	ay = 521
bH:
	C = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	v = *(*int32)(unsafe.Add(a, uint32(fB)))
	if C == v {
		goto r
	}
	fC = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(fC)+84))
	if dG&67108864 == 0 {
		goto bI
	}
	fD = Fn8260(m, C, v)
	a = m.M
	bo = fD
au:
	if bo != 0 {
		goto r
	}
	X = ay
q:
	dP = *(*int32)(unsafe.Add(a, uint32(N)+92))
	aA = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = av
	if aA == 0 {
		goto Y
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dQ {
		goto Y
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dR
	if dR != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
Y:
	if o == 0 {
		goto Z
	}
	dS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dS {
		goto Z
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dT
	if dT != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Z:
	if n == 0 {
		goto aa
	}
	dU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dU {
		goto aa
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dV
	if dV != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aa:
	j = W
	k = X
	goto a
bJ:
	dW = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dW {
		goto av
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dX
	if dX != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
av:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn8022(m, fN)
	a = m.M
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bp
	fO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn8022(m, fO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bp
	fP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn8022(m, fP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bp
	Fn8256(m, N, o, av, n)
	a = m.M
	dY = m.G5
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < dZ {
		P = dY
		goto h
	}
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d0))) = dZ + 1
	P = d0
	goto h
bG:
	ay = 514
	goto bH
r:
	dL = m.G1
	Fn8063(m, dL+49987, ay, dL+1558)
	a = m.M
	Fn8261(m, N, b+120, b+124, b+116)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dM {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dM + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aR
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	az = m.Env.PyObject_VectorcallMethod(m, fM, b+88, int32(-2147483646), int32(0))
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dN {
		goto aw
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dO
	if dO != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aw:
	if az != 0 {
		goto bJ
	}
	X = 523
	goto q
bI:
	fE = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+84))
	if -1 < fF {
		goto s
	}
	if -1 < dG {
		goto s
	}
	fG = *(*int32)(unsafe.Add(a, uint32(C)+84))
	if fG&1073741824 == 0 {
		goto s
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if fH&64 == 0 {
		goto s
	}
	bl = *(*int32)(unsafe.Add(a, uint32(C)+172))
	if bl == 0 {
		goto bL
	}
	dH = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if dH < 1 {
		X = dE
		goto q
	}
	dI = dH
	bm = bl + 16
bM:
	fI = *(*int32)(unsafe.Add(a, uint32(bm)))
	if fI == v {
		goto r
	}
	dJ = dI + -1
	if dJ != 0 {
		dI = dJ
		bm = bm + 4
		goto bM
	}
	X = ay
	goto q
s:
	fK = m.Env.PyErr_GivenExceptionMatches(m, C, v)
	a = m.M
	bo = fK
	goto au
bL:
	bn = C
bN:
	if bn == 0 {
		goto bO
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bn)+128))
	if dK != v {
		bn = dK
		goto bN
	}
	goto r
bO:
	fJ = m.G18
	bo = base.B2i32(v == fJ)
	goto au
}
func Fn8687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bk, d7, d8, d9, ea, bl, bm int64
	var eb, b, aV, ec, as, bn, aW, bo, aX, bp, aY, bq, aZ, br, ed, ee int32
	var a0, bs, a1, bt, a2, bu, a3, bv, at, ef, eg, eh, ei, ej, bw, bx int32
	var a4, by, a5, ek, bz, bA, a6, S, T, el, em, en, eo, bB, bC, c int32
	var j, bD, a7, i, a8, ep, eq, er, k, bE, bF, bG, bH, es, et, U int32
	var a9, bI, bJ, bK, eu, ev, ew, ex, ey, ez, eA, eB, bL, bM, eC, V int32
	var ba, e, bN, bO, bP, bb, eD, eE, eF, au, f, bQ, bR, bS, eG, av int32
	var eH, eI, eJ, bT, eK, bU, bV, eL, eM, eN, eO, bW, bX, eP, bY, bZ int32
	var eQ, b0, eR, b1, eS, b2, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2 int32
	var bc, e3, b3, b4, e4, b5, b6, e5, e6, e7, b7, e8, b8, b9, e9, fa int32
	var ca, fb, fc, fd, cb, cc, fe, cd, ff, ce, fg, cf, fh, fi, fj, fk int32
	var fl, fm, fn, fo, fp, fq, p, bd, d, cg, ch, fr, ci, aw, fs, ft int32
	var fu, cj, g, ck, fv, cl, cm, cn, ax, fw, fx, co, cp, cq, fy, fz int32
	var fA, fB, D, fC, fD, l, cr, cs, E, F, ct, fE, cu, ad, ae, af int32
	var ag, ah, cv, cw, cx, ay, fF, fG, cy, fH, fI, fJ, fK, G, fL, fM int32
	var n, cz, cA, cB, fN, cC, cD, cE, az, fO, fP, cF, fQ, fR, fS, fT int32
	var H, fU, fV, u, cG, cH, ai, fW, fX, fY, fZ, cI, cJ, cK, f0, f1 int32
	var f2, f3, cL, aA, aB, aC, aD, cM, cN, cO, be, f4, h, aE, cP, cQ int32
	var f5, cR, cS, cT, bf, W, aj, ak, bg, cU, f6, cV, cW, cX, f7, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, f8, X, c8, f9, ga, aF, c9 int32
	var da, gb, gc, gd, db, dc, v, q, w, x, y, z, A, dd, de, df int32
	var dg, ge, dh, gf, di, gg, gh, dj, gi, dk, gj, dl, gk, gl, dm, gm int32
	var dn, gn, do, gp, gq, dp, gr, dq, gs, dr, gt, gu, ds, gv, dt, gw int32
	var du, gx, gy, dv, dw, dx, dy, bh, aG, aH, aI, aJ, aK, aL, dz, dA int32
	var I, J, K, L, N, dB, dC, al, dD, dE, r, B, s, t, dF, dG int32
	var am, an, ao, dH, Y, Z, aa, ab, ac, dI, dJ, O, P, Q, R, dK int32
	var dL, dM, dN, C, o, aM, dO, dP, aN, dQ, dR, aO, dS, dT, aP, dU int32
	var dV, ap, aQ, gz, gA, gB, aR, dW, dX, aS, dY, dZ, aT, d0, d1, aU int32
	var d2, d3, d4, aq, ar int32
	var gC, gD, gE, d5, bi, gF, d6, bj, gG float64
	_, _, _, _ = eh, e1, fp, gB
	bk = 0
	eb = m.G0
	b = eb - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bk
	aV = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ec
	d7 = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d8
	if l3 == 0 {
		goto N
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto h
	}
	if as == 0 {
		goto N
	}
	bn = l1 + l2<<2
	switch l2 {
	case 0:
		goto an
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	case 4:
		goto ao
	default:
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 24961
	ef = m.G10
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_Format(m, eg, at+94797, b+32)
	a = m.M
i:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aS == 0 {
		goto v
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dY {
		goto v
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dZ
	if dZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
v:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aT == 0 {
		goto w
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d0 {
		goto w
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = d1
	if d1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
w:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aU == 0 {
		goto x
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < d2 {
		goto x
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = d3
	if d3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
x:
	d4 = m.G1
	Fn8610(m, d4+70974, 31, d4+2627)
	a = m.M
	aq = 0
	ar = b
j:
	m.G0 = ar + 160
	return aq
h:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aR == 0 {
		goto i
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dW {
		goto i
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dX
	if dX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 4
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ + 24961
	gz = m.G10
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = m.Env.PyErr_Format(m, gA, aQ+94797, b+64)
	a = m.M
	goto h
aq:
	ap = T + 2
	goto d
ar:
	ap = T + 3
	goto d
k:
	c = *(*int32)(unsafe.Add(a, uint32(b)+108))
	j = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bD + 1
as:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	a8 = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	k = m.Env.PyObject_VectorcallMethod(m, er, b+128, int32(-2147483644), int32(0))
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		goto R
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bF
	if bF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	if k != 0 {
		goto at
	}
	bG = m.G1
	Fn8610(m, bG+70974, 32, bG+2627)
	a = m.M
	C = 0
	o = b
l:
	aM = *(*int32)(unsafe.Add(a, uint32(o)+96))
	if aM == 0 {
		goto y
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dO {
		goto y
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dP
	if dP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
y:
	aN = *(*int32)(unsafe.Add(a, uint32(o)+100))
	if aN == 0 {
		goto z
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dQ {
		goto z
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dR
	if dR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
z:
	aO = *(*int32)(unsafe.Add(a, uint32(o)+104))
	if aO == 0 {
		goto A
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dS {
		goto A
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dT
	if dT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
A:
	aP = *(*int32)(unsafe.Add(a, uint32(o)+108))
	if aP == 0 {
		aq = C
		ar = o
		goto j
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dU {
		aq = C
		ar = o
		goto j
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dV
	if dV != 0 {
		aq = C
		ar = o
		goto j
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	aq = C
	ar = o
	goto j
S:
	bw = 0
	bx = (bw - l2) & 3
	if bx == bw {
		a6 = l2
		goto au
	}
	a4 = b + 96 + l2<<2
	by = bx
	a5 = l2
av:
	ek = *(*int32)(unsafe.Add(a, uint32(a4)))
	if ek == 0 {
		ap = a5
		goto d
	}
	bz = a5 + 1
	bA = by + -1
	if bA != 0 {
		a4 = a4 + 4
		by = bA
		a5 = bz
		goto av
	}
	a6 = bz
au:
	if uint32(l2+-1) < 3 {
		goto k
	}
	S = b + 96 + a6<<2
	T = a6
aw:
	el = *(*int32)(unsafe.Add(a, uint32(S)))
	if el == 0 {
		ap = T
		goto d
	}
	em = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if em != 0 {
		goto ax
	}
	ap = T + 1
	goto d
an:
	ei = m.G1
	ej = Fn8688(m, l3, bn, b+128, b+96, l2, as, ei+74495)
	a = m.M
	if ej < 0 {
		goto h
	}
	goto S
N:
	if l2 != 4 {
		goto ap
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bs {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bs + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bt {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bt + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bu {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bu + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bv {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bv + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	goto k
O:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < br {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = br + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	ed = m.G1
	ee = Fn8688(m, l3, bn, b+128, b+96, l2, as, ed+74495)
	a = m.M
	if ee < 0 {
		goto h
	}
	if 3 < uint32(l2) {
		goto k
	}
	goto S
P:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bq {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bq + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aY
	goto O
Q:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bp {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bp + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aX
	goto P
ao:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bo {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bo + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW
	goto Q
ax:
	en = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if en == 0 {
		goto aq
	}
	eo = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if eo == 0 {
		goto ar
	}
	bB = 4
	bC = T + bB
	if bC != bB {
		S = S + 16
		T = bC
		goto aw
	}
	goto k
at:
	bH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	es = m.G34
	et = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[217])))
	if bH != es {
		goto aG
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if a9&1 == 0 {
		goto aH
	}
	bI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bI {
		e = U
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bI + 1
	e = U
T:
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bN {
		goto U
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bO
	if bO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bP {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bP + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	bb = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	au = 0
	f = m.Env.PyObject_VectorcallMethod(m, eF, b+128, int32(-2147483644), au)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		goto V
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bR
	if bR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	if f != 0 {
		goto aJ
	}
	am = 33
	an = 0
	ao = au
m:
	dH = m.G1
	Fn8610(m, dH+70974, am, dH+2627)
	a = m.M
	Y = 0
	Z = b
	aa = e
	ab = an
	ac = ao
B:
	dI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dI {
		O = Y
		P = Z
		Q = ab
		R = ac
		goto C
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dJ
	if dJ != 0 {
		O = Y
		P = Z
		Q = ab
		R = ac
		goto C
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	O = Y
	P = Z
	Q = ab
	R = ac
C:
	if Q == 0 {
		goto D
	}
	dK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dK {
		goto D
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dL
	if dL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
D:
	if R == 0 {
		C = O
		o = P
		goto l
	}
	dM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dM {
		C = O
		o = P
		goto l
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dN
	if dN != 0 {
		C = O
		o = P
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	C = O
	o = P
	goto l
a:
	dF = m.G1
	Fn8610(m, dF+70974, B, dF+2627)
	a = m.M
	dG = 0
	if r != 0 {
		Y = dG
		Z = b
		aa = r
		ab = s
		ac = t
		goto B
	}
	O = dG
	P = b
	Q = s
	R = t
	goto C
n:
	if N == 0 {
		goto E
	}
	dB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dB {
		goto E
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dC
	if dC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
E:
	al = 0
	if I == al {
		r = J
		B = K
		s = L
		t = al
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dD {
		r = J
		B = K
		s = L
		t = al
		goto a
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dE
	if dE != 0 {
		r = J
		B = K
		s = L
		t = al
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	r = J
	B = K
	s = L
	t = al
	goto a
W:
	dz = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dz {
		I = aG
		J = aH
		K = aI
		L = aJ
		N = aL
		goto n
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dA
	if dA != 0 {
		I = aG
		J = aH
		K = aI
		L = aJ
		N = aL
		goto n
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	I = aG
	J = aH
	K = aI
	L = aJ
	N = aL
	goto n
e:
	bh = 0
	aG = bh
	aH = e
	aI = 33
	aJ = bh
	aK = f
	aL = bh
	goto W
aK:
	df = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < df {
		goto X
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dg
	if dg != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
X:
	ge = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[219])))
	gf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	di = *(*int32)(unsafe.Add(a, uint32(gf)+76))
	if di == 0 {
		goto aL
	}
	gg = m.T0[di].(func(*base.Module, int32, int32, int32) int32)(m, i, dh, a7)
	a = m.M
	dj = gg
aM:
	if 0 <= dj {
		goto aN
	}
	r = e
	B = 36
	s = d
	t = h
	goto a
c:
	dd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dd {
		goto Y
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = de
	if de != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	if z == 0 {
		I = v
		J = w
		K = x
		L = y
		N = A
		goto n
	}
	aG = v
	aH = w
	aI = x
	aJ = y
	aK = z
	aL = A
	goto W
o:
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[220])))
	u = m.Env.PyObject_Format(m, H, fV)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cG {
		goto Z
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cH
	if cH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Z:
	if u == 0 {
		v = E
		q = g
		w = e
		x = F
		y = d
		z = l
		A = n
		goto c
	}
	ai = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fZ
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	cI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = n
	cK = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = u
	f0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	f3 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cL = f0 + f1 + f2 + f3 + 23
	aA = 25
	aB = 31
	aC = 2
	aD = 7
	cM = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cN = cJ<<(uint(aA)%32)>>(uint(aB)%32) + int32(uint32(cJ)>>(uint(aC)%32))&aD | (cI<<(uint(aA)%32)>>(uint(aB)%32) + int32(uint32(cI)>>(uint(aC)%32))&aD) | (cK<<(uint(aA)%32)>>(uint(aB)%32) + int32(uint32(cK)>>(uint(aC)%32))&aD) | (cM<<(uint(aA)%32)>>(uint(aB)%32) + int32(uint32(cM)>>(uint(aC)%32))&aD)
	cO = 4
	if cN < cO {
		goto aO
	}
	be = cO
aP:
	f4 = *(*int32)(unsafe.Add(a, uint32(ai+475712+be<<2)))
	h = m.Env.PyUnicode_New(m, cL, f4)
	a = m.M
	if h == 0 {
		goto p
	}
	aE = be >> 1
	cP = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if cP&32 == 0 {
		goto aQ
	}
	if cP&64 != 0 {
		goto aR
	}
	cQ = 28
aS:
	cR = h + cQ
aT:
	cS = int32(base.Ui32(int32(2147483647)) >> (uint(aE) % 32))
	if cS < cL {
		goto aa
	}
	cT = 0
	bf = cT
	W = cT
aU:
	aj = *(*int32)(unsafe.Add(a, uint32(b+128+bf)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if ak == 0 {
		cY = W
		goto aV
	}
	if cS-ak < W {
		goto aa
	}
	bg = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if bg&32 == 0 {
		goto aW
	}
	if bg&64 != 0 {
		goto aX
	}
	cU = 28
aY:
	cV = aj + cU
aZ:
	if int32(uint32(bg)>>2)&7 != int32(1)<<(uint(aE)%32) {
		goto a0
	}
	cW = ak << (uint(aE) % 32)
	if cW == 0 {
		goto ab
	}
	base.MemoryCopy(m, int32(int64(cR)+int64(W<<(uint(aE)%32))), cV, cW)
ab:
	cY = ak + W
aV:
	cZ = bf + 4
	if cZ != 32 {
		bf = cZ
		W = cY
		goto aU
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c0 {
		goto ac
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c1
	if c1 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	c2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c2 {
		goto ad
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c3
	if c3 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ad:
	c4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c4 {
		goto ae
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c5
	if c5 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ae:
	c6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c6 {
		goto af
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c7
	if c7 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	f8 = m.G24
	X = *(*int32)(unsafe.Add(a, uint32(f8)))
	c8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c8 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = c8 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	aF = m.Env.PyObject_VectorcallMethod(m, ga, b+116, int32(-2147483645), int32(0))
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c9 {
		goto ag
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = da
	if da != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ag:
	if aF != 0 {
		goto aK
	}
	r = e
	B = 35
	s = d
	t = h
	goto a
a2:
	cD = *(*int32)(unsafe.Add(a, uint32(cB)+48))
	if cD == 0 {
		goto F
	}
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+64))
	if cE == 0 {
		goto F
	}
	az = m.T0[cE].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if az == 0 {
		goto F
	}
	fO = *(*int32)(unsafe.Add(a, uint32(az)+4))
	fP = m.G34
	if fO == fP {
		H = az
		goto o
	}
	cF = Fn8690(m, az)
	a = m.M
	if cF != 0 {
		H = cF
		goto o
	}
	v = E
	q = g
	w = e
	x = F
	y = d
	z = l
	A = n
	goto c
q:
	v = E
	q = g
	w = e
	x = F
	y = d
	z = l
	A = 0
	goto c
r:
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[220])))
	n = m.Env.PyObject_Format(m, G, fM)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cz {
		goto ah
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cA
	if cA != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ah:
	if n == 0 {
		goto q
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+87)))
	if fN&1 == 0 {
		goto a2
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cC {
		H = c
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cC + 1
	H = c
	goto o
a3:
	cw = *(*int32)(unsafe.Add(a, uint32(ct)+48))
	if cw == 0 {
		goto G
	}
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+64))
	if cx == 0 {
		goto G
	}
	ay = m.T0[cx].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ay == 0 {
		goto G
	}
	fF = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	fG = m.G34
	if fF == fG {
		G = ay
		goto r
	}
	cy = Fn8690(m, ay)
	a = m.M
	if cy != 0 {
		G = cy
		goto r
	}
	goto q
f:
	cv = 0
	v = ad
	q = ae
	w = af
	x = ag
	y = ah
	z = cv
	A = cv
	goto c
g:
	if V != 0 {
		e = V
		goto T
	}
	ba = 0
	ad = ba
	ae = k
	af = ba
	ag = 32
	ah = ba
	goto f
a4:
	bL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bJ != 0 {
		goto a5
	}
	bM = bL
a6:
	eC = m.Env.PyLong_FromLong(m, bM+1)
	a = m.M
	V = eC
	goto g
aG:
	ez = m.G33
	if bH != ez {
		goto a7
	}
	gC = *(*float64)(unsafe.Add(a, uint32(k)+8))
	eA = m.Env.PyFloat_FromDouble(m, base.F64_add(gC, float64(1)))
	a = m.M
	V = eA
	goto g
aH:
	bJ = a9 & 2
	bK = int32(uint32(a9) >> 3)
	if bK == 1 {
		goto a4
	}
	if bK != 2 {
		goto a8
	}
	d9 = int64(*(*uint32)(unsafe.Add(a, uint32(k)+16)))
	ea = int64(*(*uint32)(unsafe.Add(a, uint32(k)+12)))
	bl = d9<<30 | ea
	if bJ != 0 {
		goto a9
	}
	bm = bl
ba:
	eu = m.Env.PyLong_FromLongLong(m, bm+1)
	a = m.M
	V = eu
	goto g
a8:
	ev = m.G34
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+48))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, k, U)
	a = m.M
	V = ey
	goto g
a9:
	bm = 0 - bl
	goto ba
a7:
	eB = m.Env.PyNumber_Add(m, k, U)
	a = m.M
	V = eB
	goto g
a5:
	bM = 0 - bL
	goto a6
aJ:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eG = m.G33
	if bS != eG {
		goto bb
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eH = m.G33
	if av != eH {
		goto bc
	}
	gD = *(*float64)(unsafe.Add(a, uint32(c)+8))
	gE = *(*float64)(unsafe.Add(a, uint32(f)+8))
	eI = m.Env.PyFloat_FromDouble(m, base.F64_sub(gD, gE))
	a = m.M
	p = eI
b:
	if p == 0 {
		goto e
	}
	d = p
s:
	cg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cg {
		goto ai
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ch
	if ch != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ai:
	fr = m.G1
	ci = 34
	aw = m.Env.PyObject_Str(m, a7)
	a = m.M
	if aw == 0 {
		am = ci
		an = d
		ao = au
		goto m
	}
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[226])))
	ft = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	fu = m.G20
	if ft == fu {
		g = aw
		goto bd
	}
	cj = Fn8689(m, aw, fs)
	a = m.M
	if cj == 0 {
		am = ci
		an = d
		ao = au
		goto m
	}
	g = cj
bd:
	ck = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+87)))
	if fv&1 == 0 {
		goto be
	}
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cl {
		D = e
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cl + 1
	D = e
H:
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[220])))
	l = m.Env.PyObject_Format(m, D, fD)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cr {
		goto aj
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cs
	if cs != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aj:
	E = 0
	F = 34
	if l == E {
		ad = E
		ae = g
		af = e
		ag = F
		ah = d
		goto f
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+87)))
	if fE&1 == 0 {
		goto a3
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cu {
		G = d
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cu + 1
	G = d
	goto r
I:
	*(*int32)(unsafe.Add(a, uint32(c))) = bd + 1
	d = c
	goto s
bb:
	e2 = m.G34
	if bS != e2 {
		goto bf
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e3 = m.G34
	if bc != e3 {
		goto bg
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(b3) {
		goto bh
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(b4) {
		goto ak
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b5 = e4 * (1 - b4&3)
	if b5 != 0 {
		goto bi
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= b6 {
		d = c
		goto s
	}
	bd = b6
	goto I
bc:
	eJ = m.G34
	if av != eJ {
		goto bj
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(bT) {
		goto bk
	}
	eK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bU = eK * (1 - bT&3)
	if bU != 0 {
		goto bl
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if bV < 1073741824 {
		bd = bV
		goto I
	}
	d = c
	goto s
bj:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(av)+87)))
	if eN&1 == 0 {
		goto J
	}
	eO = m.G33
	bW = *(*int32)(unsafe.Add(a, uint32(eO)+48))
	if bW == 0 {
		goto J
	}
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	if bX == 0 {
		goto J
	}
	eP = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	p = eP
	goto b
K:
	gF = *(*float64)(unsafe.Add(a, uint32(c)+8))
	eM = m.Env.PyFloat_FromDouble(m, base.F64_sub(gF, bi))
	a = m.M
	p = eM
	goto b
bl:
	bi = base.F64_convert_i32_s(bU)
	goto K
bk:
	d5 = m.Env.PyLong_AsDouble(m, f)
	a = m.M
	if base.F64_ne(d5, float64(-1)) != 0 {
		bi = d5
		goto K
	}
	eL = m.Env.PyErr_Occurred(m)
	a = m.M
	if eL == 0 {
		bi = float64(-1)
		goto K
	}
	goto e
J:
	bY = *(*int32)(unsafe.Add(a, uint32(av)+48))
	if bY == 0 {
		goto t
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if bZ == 0 {
		goto t
	}
	eQ = m.G38
	b0 = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	if eQ != b0 {
		p = b0
		goto b
	}
	eR = m.G38
	b1 = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < b1 {
		goto t
	}
	eS = m.G38
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = b2
	if b2 != 0 {
		goto t
	}
	eT = m.G38
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 45
	eU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eV
	eY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 128
	eZ = m.G10
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_Format(m, e0, eY+95158, b)
	a = m.M
	goto e
bf:
	fq = m.Env.PyNumber_Subtract(m, c, f)
	a = m.M
	p = fq
	goto b
L:
	cb = *(*int32)(unsafe.Add(a, uint32(bc)+48))
	if cb == 0 {
		goto u
	}
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	if cc == 0 {
		goto u
	}
	fe = m.G38
	cd = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	if fe != cd {
		p = cd
		goto b
	}
	ff = m.G38
	ce = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < ce {
		goto u
	}
	fg = m.G38
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = cf
	if cf != 0 {
		goto u
	}
	fh = m.G38
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 45
	fi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fl
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fj
	fm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 128
	fn = m.G10
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_Format(m, fo, fm+95158, b+16)
	a = m.M
	goto e
bg:
	fa = m.G33
	if bc != fa {
		goto L
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(ca) {
		goto bm
	}
	fb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bj = base.F64_convert_i32_s(fb * (1 - ca&3))
al:
	gG = *(*float64)(unsafe.Add(a, uint32(f)+8))
	fd = m.Env.PyFloat_FromDouble(m, base.F64_sub(bj, gG))
	a = m.M
	p = fd
	goto b
ak:
	e8 = m.G34
	b8 = *(*int32)(unsafe.Add(a, uint32(e8)+48))
	if b8 == 0 {
		goto L
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	if b9 == 0 {
		goto L
	}
	e9 = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	p = e9
	goto b
bh:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if e7&1 == 0 {
		goto ak
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b7 < 1073741824 {
		bd = b7
		goto I
	}
	d = c
	goto s
bi:
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e6 = m.Env.PyLong_FromSsize_t(m, e5*(1-b3&3)-b5)
	a = m.M
	p = e6
	goto b
bm:
	d6 = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(d6, float64(-1)) != 0 {
		bj = d6
		goto al
	}
	fc = m.Env.PyErr_Occurred(m)
	a = m.M
	if fc != 0 {
		goto e
	}
	bj = float64(-1)
	goto al
be:
	cm = *(*int32)(unsafe.Add(a, uint32(ck)+48))
	if cm == 0 {
		goto M
	}
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+64))
	if cn == 0 {
		goto M
	}
	ax = m.T0[cn].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if ax == 0 {
		goto M
	}
	fw = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	fx = m.G34
	if fw == fx {
		D = ax
		goto H
	}
	co = Fn8690(m, ax)
	a = m.M
	if co != 0 {
		D = co
		goto H
	}
	ad = 0
	ae = g
	af = e
	ag = 34
	ah = d
	goto f
M:
	cp = 0
	cq = 34
	fy = m.Env.PyErr_Occurred(m)
	a = m.M
	if fy != 0 {
		ad = cp
		ae = g
		af = e
		ag = cq
		ah = d
		goto f
	}
	fz = m.G1
	fA = m.G10
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	m.Env.PyErr_SetString(m, fB, fz+64035)
	a = m.M
	ad = cp
	ae = g
	af = e
	ag = cq
	ah = d
	goto f
G:
	fH = m.Env.PyErr_Occurred(m)
	a = m.M
	if fH != 0 {
		goto q
	}
	fI = m.G1
	fJ = m.G10
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	m.Env.PyErr_SetString(m, fK, fI+64035)
	a = m.M
	goto q
F:
	fQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fQ != 0 {
		v = E
		q = g
		w = e
		x = F
		y = d
		z = l
		A = n
		goto c
	}
	fR = m.G1
	fS = m.G10
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	m.Env.PyErr_SetString(m, fT, fR+64035)
	a = m.M
	v = E
	q = g
	w = e
	x = F
	y = d
	z = l
	A = n
	goto c
p:
	v = u
	q = g
	w = e
	x = F
	y = d
	z = l
	A = n
	goto c
aO:
	be = cN
	goto aP
aQ:
	f5 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cR = f5
	goto aT
aR:
	cQ = 20
	goto aS
am:
	db = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < db {
		goto p
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dc
	if dc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto p
aa:
	gb = m.G1
	gc = m.G28
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	m.Env.PyErr_SetString(m, gd, gb+50295)
	a = m.M
	goto am
aW:
	f6 = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	cV = f6
	goto aZ
aX:
	cU = 20
	goto aY
a0:
	cX = 0
	f7 = m.Env.PyUnicode_CopyCharacters(m, h, W, aj, cX, ak)
	a = m.M
	if f7 < cX {
		goto am
	}
	goto ab
aL:
	gh = m.Env.PyObject_SetAttr(m, i, dh, a7)
	a = m.M
	dj = gh
	goto aM
aN:
	gi = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[227])))
	gj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(gj)+76))
	if dl == 0 {
		goto bn
	}
	gk = m.T0[dl].(func(*base.Module, int32, int32, int32) int32)(m, i, dk, j)
	a = m.M
	dm = gk
bo:
	if 0 <= dm {
		goto bp
	}
	r = e
	B = 37
	s = d
	t = h
	goto a
bn:
	gl = m.Env.PyObject_SetAttr(m, i, dk, j)
	a = m.M
	dm = gl
	goto bo
bp:
	gm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[228])))
	gn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	do = *(*int32)(unsafe.Add(a, uint32(gn)+76))
	if do == 0 {
		goto bq
	}
	gp = m.T0[do].(func(*base.Module, int32, int32, int32) int32)(m, i, dn, c)
	a = m.M
	dp = gp
br:
	if 0 <= dp {
		goto bs
	}
	r = e
	B = 38
	s = d
	t = h
	goto a
bq:
	gq = m.Env.PyObject_SetAttr(m, i, dn, c)
	a = m.M
	dp = gq
	goto br
bs:
	gr = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[229])))
	gs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(gs)+76))
	if dr == 0 {
		goto bt
	}
	gt = m.T0[dr].(func(*base.Module, int32, int32, int32) int32)(m, i, dq, e)
	a = m.M
	ds = gt
bu:
	if 0 <= ds {
		goto bv
	}
	am = 39
	an = d
	ao = h
	goto m
bt:
	gu = m.Env.PyObject_SetAttr(m, i, dq, e)
	a = m.M
	ds = gu
	goto bu
bv:
	gv = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[230])))
	gw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	du = *(*int32)(unsafe.Add(a, uint32(gw)+76))
	if du == 0 {
		goto bw
	}
	gx = m.T0[du].(func(*base.Module, int32, int32, int32) int32)(m, i, dt, d)
	a = m.M
	dv = gx
bx:
	if 0 <= dv {
		goto by
	}
	am = 40
	an = d
	ao = h
	goto m
bw:
	gy = m.Env.PyObject_SetAttr(m, i, dt, d)
	a = m.M
	dv = gy
	goto bx
by:
	dw = m.G5
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < dx {
		Y = dw
		Z = b
		aa = e
		ab = d
		ac = h
		goto B
	}
	dy = m.G5
	*(*int32)(unsafe.Add(a, uint32(dy))) = dx + 1
	Y = dy
	Z = b
	aa = e
	ab = d
	ac = h
	goto B
}
