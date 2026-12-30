//go:build !arm64 && !amd64

package p48

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p47"
	"unsafe"
)

func Fn627(m *base.Module, l0 int32) int32 {
	a := m.M
	var eP, b, eQ, bu, eR, eS, eT, bv, bw, at, aG, bx, by, bz, bA, bB int32
	var bC, aH, eU, eV, eW, eX, aI, bD, aJ, bE, eY, bF, aK, eZ, bG, e0 int32
	var bH, bI, bJ, bK, aL, bL, bM, aM, au, aN, aO, bN, e1, bO, bP, av int32
	var e2, aw, e3, bQ, aP, e4, e5, e6, bR, e7, e8, aQ, e9, fa, fb, fc int32
	var q, aR, fd, fe, bS, ff, fg, aS, fh, fi, fj, fk, bT, fl, fm, bU int32
	var r, bV, fn, bW, R, fo, fp, fq, bX, bY, bZ, b0, aT, fr, fs, ft int32
	var s, b1, fu, b2, S, fv, fw, fx, b3, b4, b5, b6, aU, fy, fz, fA int32
	var t, b7, fB, b8, T, fC, fD, fE, b9, ca, cb, cc, aV, fF, fG, fH int32
	var u, cd, fI, ce, U, fJ, fK, fL, cf, cg, ch, ci, aW, fM, fN, fO int32
	var v, cj, fP, ck, V, fQ, fR, fS, cl, cm, cn, co, aX, fT, fU, fV int32
	var w, cp, fW, cq, W, fX, fY, fZ, cr, cs, ct, cu, aY, f0, f1, f2 int32
	var x, cv, f3, cw, X, f4, f5, f6, cx, cy, cz, cA, aZ, f7, f8, f9 int32
	var y, cB, ga, cC, Y, gb, gc, gd, cD, cE, cF, cG, a0, ge, gf, gg int32
	var z, cH, gh, cI, Z, gi, gj, gk, cJ, cK, cL, cM, a1, gl, gm, gn int32
	var A, cN, gp, cO, aa, gq, gr, gs, cP, cQ, cR, cS, a2, gt, gu, gv int32
	var B, cT, gw, cU, ab, gx, gy, gz, cV, cW, cX, cY, a3, gA, gB, gC int32
	var C, cZ, gD, c0, ac, gE, gF, gG, c1, c2, c3, c4, a4, gH, gI, gJ int32
	var D, c5, gK, c6, ad, gL, gM, gN, c7, c8, c9, da, a5, gO, gP, gQ int32
	var E, db, gR, dc, ae, gS, gT, gU, dd, de, df, dg, a6, gV, gW, gX int32
	var F, dh, gY, di, af, gZ, g0, g1, dj, dk, dl, dm, a7, g2, g3, g4 int32
	var G, dn, g5, do, ag, g6, g7, g8, dp, dq, dr, ds, a8, g9, ha, hb int32
	var H, dt, hc, du, ah, hd, he, hf, dv, dw, dx, dy, a9, hg, hh, hi int32
	var I, dz, hj, dA, ai, hk, hl, hm, dB, dC, dD, dE, ba, hn, ho, hp int32
	var J, dF, hq, dG, aj, hr, hs, ht, dH, dI, dJ, dK, bb, hu, hv, hw int32
	var K, dL, hx, dM, ak, hy, hz, hA, dN, dO, dP, dQ, al, dR, dS, hB int32
	var hC, hD, dT, dU, h, i, e, g, f, dV, dW, dX, dY, dZ, d, c int32
	var hE, hF, hG, hH, hI, ao, ap, hJ, ax, d0, hK, ay, bc, aq, bd, be int32
	var bf, hL, hM, hN, hO, hP, d1, d2, bg, d3, hQ, az, d4, n, bh, L int32
	var d5, l, d6, d7, bi, d8, d9, ea, eb, ec, ed, hR, hS, ee, ef, eg int32
	var am, j, an, aA, eh, ei, ej, ek, el, em, hT, N, aB, en, eo, hU int32
	var o, ep, hV, aC, bj, ar, bk, bl, bm, hW, eq, er, as, bn, hX, bo int32
	var es, et, eu, O, hY, hZ, ev, bp, bq, h0, p, aD, br, aE, ew, ex int32
	var bs, P, ey, ez, eA, eB, eC, h1, h2, eD, h3, eE, eF, k, h4, h5 int32
	var eG, Q, h6, eH, eI, eJ, eK, eL, h7, aF, h8, eM, eN, h9, ia, eO int32
	var bt int32
	var ib, ic, id, ie, ig int64
	_, _, _ = eY, hS, h6
	eP = m.G0
	b = eP - 240
	m.G0 = b
	eQ = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[0])))
	if bu == 0 {
		goto al
	}
	if bu != l0 {
		goto am
	}
	bt = 0
n:
	m.G0 = b + 240
	return bt
al:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bv {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bv + 1
an:
	bw = m.G1
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[0]))) = l0
	at = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[1]))) = at
	aG = 0
	if at != 0 {
		goto ao
	}
	d = aG
	c = 1
a:
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[0])))
	if hF == 0 {
		goto ap
	}
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[1])))
	if d^1|base.B2i32(hH == 0) != 0 {
		goto e
	}
	hI = m.G1
	ao = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[2])))
	if ap == 0 {
		goto g
	}
	hJ = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[3])))
	if ax < 1 {
		goto o
	}
	d0 = ax + -1
	hK = *(*int32)(unsafe.Add(a, uint32(ap+d0<<3)+4))
	if hK < c {
		goto g
	}
	if ax == 1 {
		goto o
	}
	ay = 0
	bc = d0
aq:
	aq = int32(uint32(bc-ay)>>1) + ay
	bd = *(*int32)(unsafe.Add(a, uint32(ap+aq<<3)+4))
	if c < bd {
		be = ay
		bf = aq
		goto ar
	}
	if c <= bd {
		bg = aq
		goto as
	}
	be = aq + 1
	bf = bc
ar:
	if be < bf {
		ay = be
		bc = bf
		goto aq
	}
	d1 = aq
	d2 = bd
at:
	bg = d1 + base.B2i32(d2 < c)
as:
	if ax <= bg {
		goto g
	}
	d3 = ap + bg<<3
	hQ = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	if hQ != c {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d4 {
		k = az
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = d4 + 1
	k = az
d:
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[1])))
	eG = 0
	Q = m.Env.PyFrame_New(m, ao, k, h5, eG)
	a = m.M
	if Q == eG {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = c
	h6 = m.Env.PyTraceBack_Here(m, Q)
	a = m.M
au:
	eH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eH {
		goto p
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eI
	if eI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if Q == 0 {
		goto e
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eJ {
		goto e
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eK
	if eK != 0 {
		goto e
	}
	eL = Q
av:
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
e:
	h7 = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[0])))
	if aF == 0 {
		goto f
	}
	h8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[0]))) = 0
	eM = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eM {
		goto f
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eN
	if eN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
f:
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[0])))
	if ia != 0 {
		goto aw
	}
	eO = -1
ax:
	bt = eO
	goto n
am:
	eR = m.G1
	eS = m.G6
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	m.Env.PyErr_SetString(m, eT, eR+92496)
	a = m.M
	bt = -1
	goto n
ao:
	bx = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bx {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bx + 1
ay:
	by = m.G1
	bz = m.Env.PyImport_AddModuleRef(m, by+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[4]))) = bz
	if bz == 0 {
		d = aG
		c = 1
		goto a
	}
	bA = m.G1
	bB = m.Env.PyImport_AddModuleRef(m, bA+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[5]))) = bB
	if bB == 0 {
		d = aG
		c = 1
		goto a
	}
	bC = 0
	aH = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[0])))
	eV = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[4])))
	eW = m.Env.PyObject_SetAttrString(m, eU, aH+76223, eV)
	a = m.M
	if !(bC <= eW) {
		d = bC
		c = 1
		goto a
	}
	eX = m.G7
	aI = *(*int32)(unsafe.Add(a, uint32(eX)))
	if aI&-65536 == 51314688 {
		goto az
	}
	bD = 16
	*(*int32)(unsafe.Add(a, uint32(b+bD))) = int32(uint32(aI) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+20))) = int32(uint32(aI)>>(uint(bD)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b))) = 64424509443
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aJ + 48274
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aJ + 49329
	bE = b + 32
	eY = m.Env.PyOS_snprintf(m, bE, int32(200), aJ+66380, b)
	a = m.M
	bF = 1
	aK = 0
	eZ = m.Env.PyErr_WarnEx(m, aK, bE, bF)
	a = m.M
	if eZ < aK {
		d = aK
		c = bF
		goto a
	}
az:
	bG = 0
	e0 = m.G1
	bH = m.Env.PyTuple_New(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[6]))) = bH
	if bH == 0 {
		d = bG
		c = 1
		goto a
	}
	bI = 0
	bJ = m.G1
	bK = m.Env.PyBytes_FromStringAndSize(m, bJ+95378, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[7]))) = bK
	if bK == 0 {
		d = bI
		c = 1
		goto a
	}
	aL = 0
	bL = m.G1
	bM = m.Env.PyUnicode_FromStringAndSize(m, bL+95378, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[8]))) = bM
	if bM == aL {
		d = aL
		c = 1
		goto a
	}
	aM = 0
	au = aM
	aN = aM
	aO = aM
aA:
	bN = m.G1
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(bN+114080+au))))
	bO = e1 & 31
	bP = 0
	av = m.Env.PyUnicode_DecodeUTF8(m, bN+114288+aN, bO, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av
	if av == bP {
		aw = av
		goto q
	}
	if uint32(aO) < 12 {
		aw = av
		goto q
	}
	m.Env.PyUnicode_InternInPlace(m, b+32)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aw = e2
q:
	if aw == 0 {
		goto r
	}
	e3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(e3+817636+au+24))) = aw
	bQ = aO + 1
	if bQ != 50 {
		au = au + 4
		aN = aN + bO
		aO = bQ
		goto aA
	}
	aP = 24
aB:
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4+817636+aP)))
	e6 = m.Env.PyObject_Hash(m, e5)
	a = m.M
	if e6 == -1 {
		goto r
	}
	bR = aP + 4
	if bR != 224 {
		aP = bR
		goto aB
	}
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[9])))
	if e8 == 0 {
		goto aC
	}
	aQ = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[0])))
	fa = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[10])))
	fb = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[11])))
	fc = m.Env.PyObject_SetAttr(m, e9, fa, fb)
	a = m.M
	if fc < 0 {
		goto h
	}
aC:
	q = 1
	aR = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aR != 0 {
		goto aD
	}
	d = q
	c = 1
	goto a
r:
	d = 0
	c = 1
	goto a
h:
	dZ = 1
	d = dZ
	c = dZ
	goto a
aD:
	fd = m.G1
	fe = m.Env.PyDict_GetItemString(m, aR, fd+48274)
	a = m.M
	if fe != 0 {
		goto aE
	}
	bS = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[0])))
	fg = m.Env.PyDict_SetItemString(m, aR, bS+48274, ff)
	a = m.M
	if fg < 0 {
		goto h
	}
aE:
	aS = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[1])))
	fi = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[12])))
	fj = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[13])))
	fk = m.Env.PyDict_SetItem(m, fh, fi, fj)
	a = m.M
	if !(0 <= fk) {
		d = q
		c = 3
		goto a
	}
	bT = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[15])))
	bU = 0
	r = Fn628(m, fm, b+32, bU, bU)
	a = m.M
	if r == 0 {
		d = q
		c = 5
		goto a
	}
	bV = 5
	fn = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[14])))
	R = Fn629(m, r, bW)
	a = m.M
	if R == 0 {
		h = bV
		i = r
		goto c
	}
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[1])))
	fq = m.Env.PyDict_SetItem(m, fp, bW, R)
	a = m.M
	if fq < 0 {
		e = bV
		g = r
		f = R
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bX {
		goto s
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bY
	if bY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
s:
	bZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bZ {
		goto t
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b0
	if b0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	aT = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[17])))
	ft = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[18])))
	s = Fn628(m, fs, b+32, ft, 1)
	a = m.M
	if s != 0 {
		goto aF
	}
	d = 1
	c = 7
	goto a
b:
	dV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dV {
		goto u
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dW
	if dW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if f == 0 {
		d = q
		c = e
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dX {
		d = q
		c = e
		goto a
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dY
	if dY != 0 {
		d = q
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = q
	c = e
	goto a
c:
	e = h
	g = i
	f = 0
	goto b
aF:
	b1 = 7
	fu = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[16])))
	S = Fn629(m, s, b2)
	a = m.M
	if S == 0 {
		h = b1
		i = s
		goto c
	}
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[1])))
	fx = m.Env.PyDict_SetItem(m, fw, b2, S)
	a = m.M
	if fx < 0 {
		e = b1
		g = s
		f = S
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b3 {
		goto v
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b4
	if b4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
v:
	b5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b5 {
		goto w
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b6
	if b6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	aU = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[20])))
	fA = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[21])))
	t = Fn628(m, fz, b+32, fA, 1)
	a = m.M
	if t == 0 {
		d = 1
		c = 8
		goto a
	}
	b7 = 8
	fB = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[19])))
	T = Fn629(m, t, b8)
	a = m.M
	if T == 0 {
		h = b7
		i = t
		goto c
	}
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[1])))
	fE = m.Env.PyDict_SetItem(m, fD, b8, T)
	a = m.M
	if fE < 0 {
		e = b7
		g = t
		f = T
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b9 {
		goto x
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ca
	if ca != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
x:
	cb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cb {
		goto y
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cc
	if cc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	aV = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[23])))
	fH = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[24])))
	u = Fn628(m, fG, b+32, fH, 1)
	a = m.M
	if u == 0 {
		d = 1
		c = 9
		goto a
	}
	cd = 9
	fI = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[22])))
	U = Fn629(m, u, ce)
	a = m.M
	if U == 0 {
		h = cd
		i = u
		goto c
	}
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[1])))
	fL = m.Env.PyDict_SetItem(m, fK, ce, U)
	a = m.M
	if fL < 0 {
		e = cd
		g = u
		f = U
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cf {
		goto z
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cg
	if cg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
z:
	ch = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ch {
		goto A
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ci
	if ci != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	aW = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[26])))
	fO = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[27])))
	v = Fn628(m, fN, b+32, fO, 1)
	a = m.M
	if v == 0 {
		d = 1
		c = 10
		goto a
	}
	cj = 10
	fP = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[25])))
	V = Fn629(m, v, ck)
	a = m.M
	if V == 0 {
		h = cj
		i = v
		goto c
	}
	fQ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[1])))
	fS = m.Env.PyDict_SetItem(m, fR, ck, V)
	a = m.M
	if fS < 0 {
		e = cj
		g = v
		f = V
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cl {
		goto B
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cm
	if cm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
B:
	cn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cn {
		goto C
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = co
	if co != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	aX = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[26])))
	fV = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[27])))
	w = Fn628(m, fU, b+32, fV, 1)
	a = m.M
	if w == 0 {
		d = 1
		c = 11
		goto a
	}
	cp = 11
	fW = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[28])))
	W = Fn629(m, w, cq)
	a = m.M
	if W == 0 {
		h = cp
		i = w
		goto c
	}
	fX = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[1])))
	fZ = m.Env.PyDict_SetItem(m, fY, cq, W)
	a = m.M
	if fZ < 0 {
		e = cp
		g = w
		f = W
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cr {
		goto D
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cs
	if cs != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
D:
	ct = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ct {
		goto E
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cu
	if cu != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	aY = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[30])))
	f2 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[31])))
	x = Fn628(m, f1, b+32, f2, 1)
	a = m.M
	if x == 0 {
		d = 1
		c = 12
		goto a
	}
	cv = 12
	f3 = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[29])))
	X = Fn629(m, x, cw)
	a = m.M
	if X == 0 {
		h = cv
		i = x
		goto c
	}
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[1])))
	f6 = m.Env.PyDict_SetItem(m, f5, cw, X)
	a = m.M
	if f6 < 0 {
		e = cv
		g = x
		f = X
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cx {
		goto F
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cy
	if cy != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
F:
	cz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cz {
		goto G
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cA
	if cA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
G:
	aZ = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[30])))
	f9 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[31])))
	y = Fn628(m, f8, b+32, f9, 1)
	a = m.M
	if y == 0 {
		d = 1
		c = 13
		goto a
	}
	cB = 13
	ga = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[32])))
	Y = Fn629(m, y, cC)
	a = m.M
	if Y == 0 {
		h = cB
		i = y
		goto c
	}
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[1])))
	gd = m.Env.PyDict_SetItem(m, gc, cC, Y)
	a = m.M
	if gd < 0 {
		e = cB
		g = y
		f = Y
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cD {
		goto H
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cE
	if cE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
H:
	cF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cF {
		goto I
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cG
	if cG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	a0 = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[30])))
	gg = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[31])))
	z = Fn628(m, gf, b+32, gg, 1)
	a = m.M
	if z == 0 {
		d = 1
		c = 14
		goto a
	}
	cH = 14
	gh = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[33])))
	Z = Fn629(m, z, cI)
	a = m.M
	if Z == 0 {
		h = cH
		i = z
		goto c
	}
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[1])))
	gk = m.Env.PyDict_SetItem(m, gj, cI, Z)
	a = m.M
	if gk < 0 {
		e = cH
		g = z
		f = Z
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cJ {
		goto J
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cK
	if cK != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
J:
	cL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cL {
		goto K
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cM
	if cM != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	a1 = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[30])))
	gn = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[31])))
	A = Fn628(m, gm, b+32, gn, 1)
	a = m.M
	if A == 0 {
		d = 1
		c = 15
		goto a
	}
	cN = 15
	gp = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[34])))
	aa = Fn629(m, A, cO)
	a = m.M
	if aa == 0 {
		h = cN
		i = A
		goto c
	}
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[1])))
	gs = m.Env.PyDict_SetItem(m, gr, cO, aa)
	a = m.M
	if gs < 0 {
		e = cN
		g = A
		f = aa
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cP {
		goto L
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cQ
	if cQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
L:
	cR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cR {
		goto M
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cS
	if cS != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
M:
	a2 = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[30])))
	gv = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[31])))
	B = Fn628(m, gu, b+32, gv, 1)
	a = m.M
	if B == 0 {
		d = 1
		c = 16
		goto a
	}
	cT = 16
	gw = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[35])))
	ab = Fn629(m, B, cU)
	a = m.M
	if ab == 0 {
		h = cT
		i = B
		goto c
	}
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[1])))
	gz = m.Env.PyDict_SetItem(m, gy, cU, ab)
	a = m.M
	if gz < 0 {
		e = cT
		g = B
		f = ab
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cV {
		goto N
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cW
	if cW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
N:
	cX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cX {
		goto O
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cY
	if cY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
O:
	a3 = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[30])))
	gC = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[31])))
	C = Fn628(m, gB, b+32, gC, 1)
	a = m.M
	if C == 0 {
		d = 1
		c = 17
		goto a
	}
	cZ = 17
	gD = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[36])))
	ac = Fn629(m, C, c0)
	a = m.M
	if ac == 0 {
		h = cZ
		i = C
		goto c
	}
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[1])))
	gG = m.Env.PyDict_SetItem(m, gF, c0, ac)
	a = m.M
	if gG < 0 {
		e = cZ
		g = C
		f = ac
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c1 {
		goto P
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c2
	if c2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
P:
	c3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c3 {
		goto Q
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c4
	if c4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Q:
	a4 = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[30])))
	gJ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[31])))
	D = Fn628(m, gI, b+32, gJ, 1)
	a = m.M
	if D == 0 {
		d = 1
		c = 18
		goto a
	}
	c5 = 18
	gK = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[37])))
	ad = Fn629(m, D, c6)
	a = m.M
	if ad == 0 {
		h = c5
		i = D
		goto c
	}
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[1])))
	gN = m.Env.PyDict_SetItem(m, gM, c6, ad)
	a = m.M
	if gN < 0 {
		e = c5
		g = D
		f = ad
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c7 {
		goto R
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c8
	if c8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
R:
	c9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c9 {
		goto S
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = da
	if da != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
S:
	a5 = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[30])))
	gQ = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[31])))
	E = Fn628(m, gP, b+32, gQ, 1)
	a = m.M
	if E == 0 {
		d = 1
		c = 19
		goto a
	}
	db = 19
	gR = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[38])))
	ae = Fn629(m, E, dc)
	a = m.M
	if ae == 0 {
		h = db
		i = E
		goto c
	}
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[1])))
	gU = m.Env.PyDict_SetItem(m, gT, dc, ae)
	a = m.M
	if gU < 0 {
		e = db
		g = E
		f = ae
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dd {
		goto T
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = de
	if de != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
T:
	df = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < df {
		goto U
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dg
	if dg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
U:
	a6 = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[30])))
	gX = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[31])))
	F = Fn628(m, gW, b+32, gX, 1)
	a = m.M
	if F == 0 {
		d = 1
		c = 20
		goto a
	}
	dh = 20
	gY = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[39])))
	af = Fn629(m, F, di)
	a = m.M
	if af == 0 {
		h = dh
		i = F
		goto c
	}
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[1])))
	g1 = m.Env.PyDict_SetItem(m, g0, di, af)
	a = m.M
	if g1 < 0 {
		e = dh
		g = F
		f = af
		goto b
	}
	dj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dj {
		goto V
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dk
	if dk != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
V:
	dl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dl {
		goto W
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dm
	if dm != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
W:
	a7 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[41])))
	g4 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[42])))
	G = Fn628(m, g3, b+32, g4, 1)
	a = m.M
	if G == 0 {
		d = 1
		c = 21
		goto a
	}
	dn = 21
	g5 = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[40])))
	ag = Fn629(m, G, do)
	a = m.M
	if ag == 0 {
		h = dn
		i = G
		goto c
	}
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[1])))
	g8 = m.Env.PyDict_SetItem(m, g7, do, ag)
	a = m.M
	if g8 < 0 {
		e = dn
		g = G
		f = ag
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dp {
		goto X
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dq
	if dq != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
X:
	dr = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dr {
		goto Y
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ds
	if ds != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Y:
	a8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[44])))
	hb = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[45])))
	H = Fn628(m, ha, b+32, hb, 1)
	a = m.M
	if H == 0 {
		d = 1
		c = 22
		goto a
	}
	dt = 22
	hc = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[43])))
	ah = Fn629(m, H, du)
	a = m.M
	if ah == 0 {
		h = dt
		i = H
		goto c
	}
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[1])))
	hf = m.Env.PyDict_SetItem(m, he, du, ah)
	a = m.M
	if hf < 0 {
		e = dt
		g = H
		f = ah
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dv {
		goto Z
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dw
	if dw != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
Z:
	dx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dx {
		goto aa
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dy
	if dy != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aa:
	a9 = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[47])))
	hi = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[48])))
	I = Fn628(m, hh, b+32, hi, 1)
	a = m.M
	if I == 0 {
		d = 1
		c = 23
		goto a
	}
	dz = 23
	hj = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[46])))
	ai = Fn629(m, I, dA)
	a = m.M
	if ai == 0 {
		h = dz
		i = I
		goto c
	}
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[1])))
	hm = m.Env.PyDict_SetItem(m, hl, dA, ai)
	a = m.M
	if hm < 0 {
		e = dz
		g = I
		f = ai
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dB {
		goto ab
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dC
	if dC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ab:
	dD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dD {
		goto ac
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dE
	if dE != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ac:
	ba = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[50])))
	hp = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[51])))
	J = Fn628(m, ho, b+32, hp, 1)
	a = m.M
	if J == 0 {
		d = 1
		c = 24
		goto a
	}
	dF = 24
	hq = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[49])))
	aj = Fn629(m, J, dG)
	a = m.M
	if aj == 0 {
		h = dF
		i = J
		goto c
	}
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[1])))
	ht = m.Env.PyDict_SetItem(m, hs, dG, aj)
	a = m.M
	if ht < 0 {
		e = dF
		g = J
		f = aj
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dH {
		goto ad
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dI
	if dI != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ad:
	dJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dJ {
		goto ae
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dK
	if dK != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ae:
	bb = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[50])))
	hw = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[51])))
	K = Fn628(m, hv, b+32, hw, 1)
	a = m.M
	if K == 0 {
		d = 1
		c = 25
		goto a
	}
	dL = 25
	hx = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[52])))
	ak = Fn629(m, K, dM)
	a = m.M
	if ak == 0 {
		h = dL
		i = K
		goto c
	}
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[1])))
	hA = m.Env.PyDict_SetItem(m, hz, dM, ak)
	a = m.M
	if hA < 0 {
		e = dL
		g = K
		f = ak
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dN {
		goto af
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dO
	if dO != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
af:
	dP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dP {
		goto ag
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dQ
	if dQ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ag:
	al = m.Env.PyDict_New(m)
	a = m.M
	if al == 0 {
		goto h
	}
	dR = 0
	dS = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[1])))
	hC = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[53])))
	hD = m.Env.PyDict_SetItem(m, hB, hC, al)
	a = m.M
	if !(dR <= hD) {
		e = 1
		g = al
		f = dR
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dT {
		goto f
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dU
	if dU != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto f
g:
	n = *(*int32)(unsafe.Add(a, uint32(ao)+88))
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(ao)+88)) = bh
	if n == bh {
		goto aG
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d5 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = d5 + 1
aH:
	l = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if l == 0 {
		goto ah
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d6 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = d6 + 1
ah:
	d7 = m.G1
	bi = m.Env.PyCode_NewEmpty(m, d7+4061, d7+48269, c)
	a = m.M
	if bi != 0 {
		goto aI
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d8 {
		goto ai
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d9
	if d9 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ai:
	ea = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ea {
		goto aj
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eb
	if eb != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aj:
	if l == 0 {
		goto e
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ec {
		goto e
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ed
	if ed == 0 {
		eL = l
		goto av
	}
	goto e
o:
	hP = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	d1 = 0
	d2 = hP
	goto at
ap:
	hL = m.Env.PyErr_Occurred(m)
	a = m.M
	if hL != 0 {
		goto f
	}
	hM = m.G1
	hN = m.G3
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	m.Env.PyErr_SetString(m, hO, hM+48269)
	a = m.M
	goto f
i:
	aA = *(*int32)(unsafe.Add(a, uint32(ao)+88))
	*(*int32)(unsafe.Add(a, uint32(ao)+88)) = n
	if aA == 0 {
		goto j
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eh {
		goto j
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ei
	if ei != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
j:
	if an == 0 {
		goto k
	}
	ej = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ej {
		goto k
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ek
	if ek != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
k:
	if am == 0 {
		goto l
	}
	el = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < el {
		goto l
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = em
	if em != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
l:
	hT = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[2])))
	if N != 0 {
		goto aJ
	}
	aB = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if aB == 0 {
		k = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aB))) = j
	en = m.G1
	*(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[2]))) = aB
	*(*int64)(unsafe.Add(a, uint32(en)+uint32(_consts[3]))) = 274877906945
	eo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eo {
		k = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eo + 1
	k = j
	goto d
aG:
	ee = 0
	ef = m.G1
	eg = m.Env.PyCode_NewEmpty(m, ef+4061, ef+48269, c)
	a = m.M
	if eg == ee {
		goto e
	}
	am = ee
	j = eg
	an = bh
	goto i
aI:
	hR = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if hR == l {
		am = l
		j = bi
		an = L
		goto i
	}
	hS = m.Env.PyException_SetTraceback(m, n, l)
	a = m.M
	am = l
	j = bi
	an = L
	goto i
aJ:
	hU = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[3])))
	if o < 1 {
		goto ak
	}
	ep = o + -1
	hV = *(*int32)(unsafe.Add(a, uint32(N+ep<<3)+4))
	if hV < c {
		O = o
		goto m
	}
	if o == 1 {
		goto ak
	}
	aC = 0
	bj = ep
aK:
	ar = int32(uint32(bj-aC)>>1) + aC
	bk = *(*int32)(unsafe.Add(a, uint32(N+ar<<3)+4))
	if c < bk {
		bl = aC
		bm = ar
		goto aL
	}
	if c <= bk {
		as = ar
		goto aM
	}
	bl = ar + 1
	bm = bj
aL:
	if bl < bm {
		aC = bl
		bj = bm
		goto aK
	}
	eq = ar
	er = bk
aN:
	as = eq + base.B2i32(er < c)
aM:
	if o <= as {
		O = as
		goto m
	}
	bn = N + as<<3
	hX = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if hX != c {
		O = as
		goto m
	}
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = j
	es = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < es {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = es + 1
aO:
	et = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < et {
		k = j
		goto d
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = eu
	if eu != 0 {
		k = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	k = j
	goto d
m:
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[54])))
	if o != hZ {
		p = o
		aD = N
		goto aP
	}
	ev = o + 64
	bp = m.Env.PyMem_Realloc(m, N, ev<<3)
	a = m.M
	if bp == 0 {
		k = j
		goto d
	}
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[54]))) = ev
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[2]))) = bp
	h0 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[3])))
	p = h0
	aD = bp
aP:
	if p <= O {
		eD = p
		goto aQ
	}
	br = (p - O) & 3
	if br == 0 {
		bs = p
		goto aR
	}
	aE = p<<3 + aD + -8
	ew = br
aS:
	ib = *(*int64)(unsafe.Add(a, uint32(aE)))
	*(*int64)(unsafe.Add(a, uint32(aE+8))) = ib
	ex = ew + -1
	if ex != 0 {
		aE = aE + -8
		ew = ex
		goto aS
	}
	bs = p - br
aR:
	if 4294967292 < uint32(O-p) {
		goto aT
	}
	P = bs<<3 + aD + -32
	ey = bs
aU:
	ez = P + 24
	ic = *(*int64)(unsafe.Add(a, uint32(ez)))
	*(*int64)(unsafe.Add(a, uint32(P+32))) = ic
	eA = P + 16
	id = *(*int64)(unsafe.Add(a, uint32(eA)))
	eB = P + 8
	ie = *(*int64)(unsafe.Add(a, uint32(eB)))
	*(*int64)(unsafe.Add(a, uint32(eA))) = ie
	*(*int64)(unsafe.Add(a, uint32(ez))) = id
	ig = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(eB))) = ig
	eC = ey + -4
	if O < eC {
		P = P + -32
		ey = eC
		goto aU
	}
aT:
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[3])))
	eD = h2
aQ:
	h3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[3]))) = eD + 1
	eE = aD + O<<3
	*(*int32)(unsafe.Add(a, uint32(eE))) = j
	*(*int32)(unsafe.Add(a, uint32(eE)+4)) = c
	eF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eF {
		k = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eF + 1
	k = j
	goto d
ak:
	hW = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eq = 0
	er = hW
	goto aN
aw:
	eO = 0
	goto ax
}
func Fn2115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cB, gy, b, gz, bC, bD, cC, gA, gB, O, a8, gC, gD, gE, a9, cD int32
	var i, cE, cF, gF, bE, gG, am, cG, ba, gH, gI, gJ, cH, cI, cJ, gK int32
	var gL, gM, cK, u, gN, cL, gO, cM, gP, gQ, n, bb, cN, cO, bF, an int32
	var gR, gS, gT, gU, aa, cP, gV, gW, bG, bH, cQ, cR, cS, cT, ab, cU int32
	var P, cV, gX, Q, cW, c, cX, cY, cZ, c0, c1, c2, c3, c4, bI, c5 int32
	var c6, c7, bJ, c8, c9, da, gY, bK, gZ, ao, db, dc, g0, g1, g2, dd int32
	var v, g3, de, g4, df, g5, g6, w, dg, dh, g7, g8, bL, bM, di, dj int32
	var dk, dl, dm, ac, ap, dn, do, o, dp, dq, dr, ds, bc, g9, ha, hb int32
	var hc, dt, du, dv, dw, dx, hd, dy, he, dz, hf, hg, bN, hh, hi, hj int32
	var hk, bO, hl, dA, dB, hm, bP, hn, bQ, bd, dC, ho, dD, dE, hp, bR int32
	var hq, aq, dF, dG, hr, hs, ht, dH, R, dI, dJ, dK, dL, hu, bS, hv int32
	var ar, dM, dN, hw, hx, hy, dO, p, hz, dP, hA, dQ, hB, hC, ad, hD int32
	var hE, bT, bU, dR, dS, dT, dU, ae, dV, as, dW, dX, dY, dZ, d0, d1 int32
	var d2, d3, d4, hF, hG, E, hH, d5, hI, d6, hJ, hK, x, d7, d8, hL int32
	var hM, bV, bW, d9, ea, eb, ec, ed, bX, at, ee, q, ef, eg, eh, hN int32
	var hO, hP, hQ, ei, ej, ek, el, em, en, hR, hS, F, hT, eo, hU, ep int32
	var hV, hW, y, eq, er, hX, hY, bY, bZ, es, et, eu, ev, ew, b0, au int32
	var ex, r, ey, ez, hZ, h0, h1, h2, eA, eB, eC, eD, eE, h3, eF, b1 int32
	var h4, eG, h5, h6, S, h7, eH, h8, h9, eI, ia, ib, ic, id, af, eJ int32
	var eK, eL, eM, ie, eN, ig, eO, ih, ii, g, eP, ij, ik, eQ, eR, eS int32
	var be, il, eT, eU, im, bf, b2, bg, bh, eV, d, bi, av, b3, eW, G int32
	var z, A, in, io, eX, ip, b4, eY, b5, eZ, e0, b6, b7, e1, e2, iq int32
	var ir, is, e3, e4, f, bj, it, e, e5, h, e6, e7, iu, iv, b8, bk int32
	var iw, ix, ag, e8, e9, fa, fb, j, fc, fd, iy, iz, fe, ff, b9, iA int32
	var iB, ah, fg, fh, fi, fj, ai, ca, cb, iC, iD, B, aw, iE, iF, ax int32
	var ay, fk, fl, cc, cd, fm, fn, T, az, bl, bm, fo, fp, fq, fr, fs int32
	var ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI int32
	var iG, iH, iI, iJ, fJ, fK, fL, fM, aj, ak, iK, iL, C, iM, fN, ce int32
	var iN, fO, iO, iP, al, fP, iQ, iR, cf, cg, fQ, fR, fS, fT, ch, aA int32
	var fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, ci, aB, aC, aD, f5 int32
	var f6, f7, f8, f9, ga, gb, s, H, I, J, K, L, N, gc, gd, cj int32
	var ck, ge, k, l, cl, cm, cn, co, aE, cp, cq, cr, gf, gg, aF, aG int32
	var aH, aI, aJ, aK, aL, gh, gi, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, gj, gk, aY, aZ, a0, a1, a2, bn, bo, bp, bq, br, bs int32
	var gl, gm, gn, U, V, W, X, Y, gp, cs, ct, cu, cv, cw, bt, bu int32
	var bv, bw, bx, gq, gr, a3, a4, a5, Z, gs, gt, by, cx, cy, iS, cz int32
	var cA, bz, bA, gu, t, D, bB, gv, gw, gx, a6, a7 int32
	var iT int64
	_, _, _ = gE, gJ, iJ
	cB = 0
	gy = m.G0
	b = gy - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cB
	gz = m.G1
	iT = *(*int64)(unsafe.Add(a, uint32(gz)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iT
	if l3 == cB {
		goto y
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bC < 0 {
		goto d
	}
	if bC == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto aJ
	default:
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ba + 36531
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ba + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ba + 95378
	gH = m.G10
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = m.Env.PyErr_Format(m, gI, ba+94797, b+16)
	a = m.M
d:
	gx = m.G1
	Fn1806(m, gx+36504, 348, gx+2056)
	a = m.M
	a6 = b
	a7 = 0
g:
	m.G0 = a6 + 96
	return a7
e:
	bB = *(*int32)(unsafe.Add(a, uint32(t)+76))
	if bB == 0 {
		a6 = t
		a7 = D
		goto g
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gv {
		a6 = t
		a7 = D
		goto g
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gw
	if gw != 0 {
		a6 = t
		a7 = D
		goto g
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	a6 = t
	a7 = D
	goto g
A:
	if 1073741823 < cA {
		t = bz
		D = bA
		goto e
	}
	gu = cA + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = gu
	if gu != 0 {
		t = bz
		D = bA
		goto e
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	t = bz
	D = bA
	goto e
k:
	iS = *(*int32)(unsafe.Add(a, uint32(by)))
	cz = by
	cA = iS
	bz = cx
	bA = cy
	goto A
h:
	if Z == 0 {
		goto l
	}
	gs = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gs {
		goto l
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gt
	if gt != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
l:
	if a3 == 0 {
		t = a4
		D = a5
		goto e
	}
	by = a3
	cx = a4
	cy = a5
	goto k
B:
	gq = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gq {
		a3 = bt
		a4 = bu
		a5 = bv
		Z = bx
		goto h
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gr
	if gr != 0 {
		a3 = bt
		a4 = bu
		a5 = bv
		Z = bx
		goto h
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	a3 = bt
	a4 = bu
	a5 = bv
	Z = bx
	goto h
C:
	if cv == 0 {
		a3 = cs
		a4 = ct
		a5 = cu
		Z = cw
		goto h
	}
	bt = cs
	bu = ct
	bv = cu
	bw = cv
	bx = cw
	goto B
c:
	gp = m.G1
	Fn1806(m, gp+36504, W, gp+2056)
	a = m.M
	cs = U
	ct = V
	cu = 0
	cv = X
	cw = Y
	goto C
D:
	gn = 0
	U = i
	V = b
	W = 350
	X = gn
	Y = gn
	goto c
m:
	gN = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[56])))
	gO = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(gO)+72))
	if cM == 0 {
		goto aL
	}
	gP = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, u, cL)
	a = m.M
	n = gP
aM:
	if n != 0 {
		goto aN
	}
	bb = 0
	aF = i
	aG = bb
	aH = u
	aI = bb
	aJ = 350
	aK = bb
	aL = bb
E:
	gh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gh {
		aM = aF
		aN = aG
		aO = aI
		aP = aJ
		aQ = aK
		aR = aL
		goto n
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gi
	if gi != 0 {
		aM = aF
		aN = aG
		aO = aI
		aP = aJ
		aQ = aK
		aR = aL
		goto n
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	aM = aF
	aN = aG
	aO = aI
	aP = aJ
	aQ = aK
	aR = aL
n:
	if aO == 0 {
		aY = aM
		aZ = aN
		a0 = aP
		a1 = aQ
		a2 = aR
		goto o
	}
	aS = aM
	aT = aN
	aU = aO
	aV = aP
	aW = aQ
	aX = aR
F:
	gj = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gj {
		aY = aS
		aZ = aT
		a0 = aV
		a1 = aW
		a2 = aX
		goto o
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gk
	if gk != 0 {
		aY = aS
		aZ = aT
		a0 = aV
		a1 = aW
		a2 = aX
		goto o
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	aY = aS
	aZ = aT
	a0 = aV
	a1 = aW
	a2 = aX
o:
	if aZ == 0 {
		U = aY
		V = b
		W = a0
		X = a1
		Y = a2
		goto c
	}
	bn = aY
	bo = aZ
	bp = b
	bq = a0
	br = a1
	bs = a2
aO:
	gl = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gl {
		U = bn
		V = bp
		W = bq
		X = br
		Y = bs
		goto c
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gm
	if gm != 0 {
		U = bn
		V = bp
		W = bq
		X = br
		Y = bs
		goto c
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	U = bn
	V = bp
	W = bq
	X = br
	Y = bs
	goto c
aP:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto aQ
	}
	gK = m.G15
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_GivenExceptionMatches(m, cJ, gL)
	a = m.M
	if gM == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	cK = Fn1813(m, bE)
	a = m.M
	if cK == 0 {
		goto D
	}
	u = cK
	goto m
aR:
	if O == 0 {
		goto d
	}
	cH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cH {
		goto d
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cI
	if cI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto d
p:
	cE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cE {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cE + 1
aS:
	cF = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[57])))
	bE = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[58])))
	gG = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, gF, bE, gG)
	a = m.M
	if am == 0 {
		goto aP
	}
	cG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cG {
		u = am
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cG + 1
	u = am
	goto m
y:
	if l2 != 1 {
		goto aK
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cD = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cD {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cD + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	i = a9
	goto p
z:
	gA = m.G1
	gB = Fn2072(m, l3, l1+l2<<2, b+80, b+76, l2, bC, gA+36531)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if gB < 0 {
		goto aR
	}
	if l2 != 0 {
		i = O
		goto p
	}
	if O != 0 {
		i = O
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a8 + 36531
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a8 + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8 + 95378
	gC = m.G10
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, a8+94797, b+48)
	a = m.M
	goto d
aJ:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	cC = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cC {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cC + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bD
	goto z
aL:
	gQ = m.Env.PyObject_GetAttr(m, u, cL)
	a = m.M
	n = gQ
	goto aM
aN:
	cN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cN {
		goto G
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cO
	if cO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	bF = 0
	an = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[59])))
	gS = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[60])))
	gT = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[57])))
	gU = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[61])))
	aa = Fn1800(m, an+665720, bF, gR, bF, gS, gT, gU)
	a = m.M
	if aa == 0 {
		cP = 0
		aS = i
		aT = bF
		aU = n
		aV = 350
		aW = cP
		aX = cP
		goto F
	}
	gV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gW = m.G21
	if gV == gW {
		goto aV
	}
	ab = n
	cU = b + 84
	P = 0
	cV = -2147483647
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	gX = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[62])))
	if Q == 0 {
		c5 = aa
		c6 = ab
		c7 = P
		goto aX
	}
	cW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cW {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cW + 1
aY:
	c = m.Env.PyObject_Vectorcall(m, ab, cU, cV, Q)
	a = m.M
	if P == 0 {
		goto q
	}
	cX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cX {
		goto q
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cY
	if cY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
q:
	cZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cZ {
		goto H
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c0
	if c0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
H:
	c1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c1 {
		goto I
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c2
	if c2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
I:
	c3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c3 {
		goto J
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c4
	if c4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
J:
	if c != 0 {
		goto aZ
	}
	bI = 0
	c5 = bI
	c6 = bI
	c7 = bI
aX:
	bJ = 0
	cl = i
	cm = bJ
	cn = c5
	co = c6
	aE = c7
	cp = 350
	cq = bJ
	cr = bJ
a0:
	if aE == 0 {
		goto r
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gf {
		goto r
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gg
	if gg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
r:
	if cn == 0 {
		aM = cl
		aN = cm
		aO = co
		aP = cp
		aQ = cq
		aR = cr
		goto n
	}
	aF = cl
	aG = cm
	aH = cn
	aI = co
	aJ = cp
	aK = cq
	aL = cr
	goto E
aV:
	bG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cQ {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cQ + 1
a1:
	cR = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cR {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cR + 1
a2:
	cS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cS {
		goto K
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cT
	if cT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	ab = bG
	cU = b + 80
	P = bH
	cV = 2
	goto aW
aZ:
	c8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c8 {
		goto L
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c9
	if c9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	da = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[57])))
	bK = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[58])))
	gZ = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, gY, bK, gZ)
	a = m.M
	if ao == 0 {
		goto a3
	}
	db = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < db {
		v = ao
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = db + 1
	v = ao
M:
	g3 = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[63])))
	g4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	df = *(*int32)(unsafe.Add(a, uint32(g4)+72))
	if df == 0 {
		goto a4
	}
	g5 = m.T0[df].(func(*base.Module, int32, int32) int32)(m, v, de)
	a = m.M
	w = g5
a5:
	if w != 0 {
		goto a6
	}
	cj = v
	ck = 351
N:
	ge = 0
	bn = c
	bo = cj
	bp = b
	bq = ck
	br = ge
	bs = ge
	goto aO
a:
	U = c
	V = b
	W = k
	X = l
	Y = 0
	goto c
O:
	k = 351
	l = 0
	goto a
a3:
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		goto a7
	}
	g0 = m.G15
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = m.Env.PyErr_GivenExceptionMatches(m, dc, g1)
	a = m.M
	if g2 == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	dd = Fn1813(m, bK)
	a = m.M
	if dd == 0 {
		goto O
	}
	v = dd
	goto M
a4:
	g6 = m.Env.PyObject_GetAttr(m, v, de)
	a = m.M
	w = g6
	goto a5
a6:
	dg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dg {
		goto P
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dh
	if dh != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
P:
	g7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	g8 = m.G21
	if g7 == g8 {
		goto a8
	}
	dm = b + 84
	ac = 0
	ap = w
	dn = -2147483647
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	do = 0
	o = Fn1802(m, ap, dm, dn, do)
	a = m.M
	if ac == do {
		goto s
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dp {
		goto s
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dq
	if dq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
s:
	dr = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dr {
		goto Q
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ds
	if ds != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
Q:
	bc = 0
	if o != 0 {
		goto ba
	}
	k = 351
	l = bc
	goto a
a8:
	bL = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(w)+12))
	di = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < di {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = di + 1
bb:
	dj = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < dj {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = dj + 1
bc:
	dk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dk {
		goto R
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dl
	if dl != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
R:
	dm = b + 80
	ac = bM
	ap = bL
	dn = 2
	goto a9
ba:
	g9 = m.G12
	if o == g9 {
		goto S
	}
	ha = m.G11
	if o == ha {
		goto S
	}
	hb = m.G5
	if o != hb {
		goto bd
	}
S:
	hc = m.G12
	dv = base.B2i32(o == hc)
be:
	dw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dw {
		goto T
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dx
	if dx != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	if dv == 0 {
		goto bf
	}
	hd = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[64])))
	he = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(he)+72))
	if dz == 0 {
		goto bg
	}
	hf = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, c, dy)
	a = m.M
	bN = hf
bh:
	if bN == 0 {
		goto bi
	}
	by = c
	cx = b
	cy = bN
	goto k
b:
	gc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gc {
		goto U
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gd
	if gd != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	cl = c
	cm = H
	cn = I
	co = 0
	aE = J
	cp = K
	cq = N
	cr = L
	goto a0
V:
	gb = 0
	s = f6
	H = gb
	I = gb
	J = f7
	K = f8
	L = f9
	N = ga
	goto b
f:
	f5 = 0
	f6 = aB
	f7 = f5
	f8 = aC
	f9 = f5
	ga = aD
	goto V
bd:
	dt = 0
	du = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if dt <= du {
		dv = du
		goto be
	}
	aB = o
	aC = 351
	aD = dt
	goto f
bf:
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[65])))
	hj = m.Env.PyObject_GetOptionalAttr(m, c, hi, b+80)
	a = m.M
	if hj != 0 {
		goto bj
	}
	hk = m.G5
	bO = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < bO {
		dB = bO
		goto bk
	}
	hl = m.G5
	dA = bO + 1
	*(*int32)(unsafe.Add(a, uint32(hl))) = dA
	dB = dA
bk:
	hm = m.G5
	bQ = dB
	bd = hm
bl:
	if 1073741823 < bQ {
		goto W
	}
	dC = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = dC
	if dC != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
W:
	ho = m.G5
	if bd == ho {
		goto bm
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)))
	if dD <= 1073741823 {
		goto bn
	}
	t = b
	D = c
	goto e
bg:
	hg = m.Env.PyObject_GetAttr(m, c, dy)
	a = m.M
	bN = hg
	goto bh
bi:
	k = 352
	l = bc
	goto a
bj:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bP == 0 {
		k = 353
		l = bc
		goto a
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = hn
	bd = bP
	goto bl
X:
	*(*int32)(unsafe.Add(a, uint32(c))) = ci
	cz = c
	cA = ci
	bz = b
	bA = c
	goto A
bm:
	dE = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[57])))
	bR = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[66])))
	hq = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, hp, bR, hq)
	a = m.M
	if aq == 0 {
		goto bo
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dF {
		R = aq
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dF + 1
	R = aq
Y:
	dI = m.Env.PyObject_IsInstance(m, c, R)
	a = m.M
	if dI != -1 {
		goto bp
	}
	aB = R
	aC = 355
	aD = 0
	goto f
bn:
	ci = dD + 1
	goto X
Z:
	k = 355
	l = bc
	goto a
bo:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		goto bq
	}
	hr = m.G15
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_GivenExceptionMatches(m, dG, hs)
	a = m.M
	if ht == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	dH = Fn1813(m, bR)
	a = m.M
	if dH == 0 {
		goto Z
	}
	R = dH
	goto Y
bp:
	dJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dJ {
		goto aa
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dK
	if dK != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aa:
	if dI == 0 {
		goto br
	}
	dL = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[57])))
	bS = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[67])))
	hv = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, hu, bS, hv)
	a = m.M
	if ar == 0 {
		goto bs
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dM {
		p = ar
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dM + 1
	p = ar
ab:
	hz = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[68])))
	hA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if dQ == 0 {
		goto bt
	}
	hB = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, c, dP)
	a = m.M
	ad = hB
bu:
	if ad != 0 {
		goto bv
	}
	f1 = 0
	f2 = p
	f3 = 356
bw:
	f4 = 0
	aS = c
	aT = f1
	aU = f2
	aV = f3
	aW = f4
	aX = f4
	goto F
t:
	k = 356
	l = 0
	goto a
br:
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[58])))
	E = Fn1801(m, hG)
	a = m.M
	if E != 0 {
		goto bx
	}
	k = 357
	l = 0
	goto a
bs:
	dN = m.Env.PyErr_Occurred(m)
	a = m.M
	if dN == 0 {
		goto by
	}
	hw = m.G15
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_GivenExceptionMatches(m, dN, hx)
	a = m.M
	if hy == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	dO = Fn1813(m, bS)
	a = m.M
	if dO == 0 {
		goto t
	}
	p = dO
	goto ab
bt:
	hC = m.Env.PyObject_GetAttr(m, c, dP)
	a = m.M
	ad = hC
	goto bu
bv:
	hD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hE = m.G21
	if hD == hE {
		goto bz
	}
	ae = 0
	dV = b + 84
	as = p
	dW = -2147483647
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae
	dX = 0
	dY = Fn1802(m, as, dV, dW, dX)
	a = m.M
	if ae == dX {
		goto u
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dZ {
		goto u
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = d0
	if d0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
u:
	d1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d1 {
		goto ac
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d2
	if d2 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ac:
	d3 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d3 {
		goto ad
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = d4
	if d4 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ad:
	if dY == 0 {
		goto t
	}
	by = c
	cx = b
	cy = dY
	goto k
bz:
	bT = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < dR {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = dR + 1
bB:
	dS = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dS {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = dS + 1
bC:
	dT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dT {
		goto ae
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dU
	if dU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ae:
	ae = bU
	dV = b + 80
	as = bT
	dW = 2
	goto bA
bx:
	hH = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[69])))
	hI = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if d6 == 0 {
		goto bD
	}
	hJ = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, E, d5)
	a = m.M
	x = hJ
bE:
	if x != 0 {
		goto bF
	}
	cj = E
	ck = 357
	goto N
bD:
	hK = m.Env.PyObject_GetAttr(m, E, d5)
	a = m.M
	x = hK
	goto bE
bF:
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
	hL = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hM = m.G21
	if hL == hM {
		goto bG
	}
	ed = b + 84
	bX = 0
	at = x
	ee = -2147483647
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bX
	q = Fn1802(m, at, ed, ee, 0)
	a = m.M
	Fn1763(m, bX)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ef {
		goto ag
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eg
	if eg != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ag:
	eh = 0
	if q != 0 {
		goto bI
	}
	k = 357
	l = eh
	goto a
bG:
	bV = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(x)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < d9 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = d9 + 1
bJ:
	ea = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ea {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = ea + 1
bK:
	eb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eb {
		goto ah
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ec
	if ec != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ah:
	ed = b + 80
	bX = bW
	at = bV
	ee = 2
	goto bH
bI:
	hN = m.G12
	if q == hN {
		goto ai
	}
	hO = m.G11
	if q == hO {
		goto ai
	}
	hP = m.G5
	if q != hP {
		goto bL
	}
ai:
	hQ = m.G12
	ek = base.B2i32(q == hQ)
bM:
	el = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < el {
		goto aj
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = em
	if em != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	if ek == 0 {
		goto bN
	}
	en = *(*int32)(unsafe.Add(a, uint32(c)))
	if en <= 1073741823 {
		goto bO
	}
	t = b
	D = c
	goto e
bL:
	ei = 0
	ej = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if ei <= ej {
		ek = ej
		goto bM
	}
	aB = q
	aC = 357
	aD = ei
	goto f
bN:
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[58])))
	F = Fn1801(m, hS)
	a = m.M
	if F != 0 {
		goto bP
	}
	k = 359
	l = eh
	goto a
bO:
	ci = en + 1
	goto X
bP:
	hT = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[70])))
	hU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if ep == 0 {
		goto bQ
	}
	hV = m.T0[ep].(func(*base.Module, int32, int32) int32)(m, F, eo)
	a = m.M
	y = hV
bR:
	if y != 0 {
		goto bS
	}
	f1 = 0
	f2 = F
	f3 = 359
	goto bw
bQ:
	hW = m.Env.PyObject_GetAttr(m, F, eo)
	a = m.M
	y = hW
	goto bR
bS:
	eq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eq {
		goto ak
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = er
	if er != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ak:
	hX = *(*int32)(unsafe.Add(a, uint32(y)+4))
	hY = m.G21
	if hX == hY {
		goto bT
	}
	ew = b + 84
	b0 = 0
	au = y
	ex = -2147483647
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b0
	r = Fn1802(m, au, ew, ex, 0)
	a = m.M
	Fn1763(m, b0)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ey {
		goto al
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ez
	if ez != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
al:
	if r == 0 {
		goto am
	}
	hZ = m.G12
	if r == hZ {
		goto an
	}
	h0 = m.G11
	if r == h0 {
		goto an
	}
	h1 = m.G5
	if r != h1 {
		goto bV
	}
an:
	h2 = m.G12
	eC = base.B2i32(r == h2)
bW:
	eD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eD {
		goto ao
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eE
	if eE != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ao:
	if eC == 0 {
		goto ap
	}
	h3 = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[71])))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(h4)+72))
	if eG == 0 {
		goto bX
	}
	h5 = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, b1, eF)
	a = m.M
	S = h5
bY:
	if S == 0 {
		goto am
	}
	h7 = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[71])))
	h8 = m.G8
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(h9)+72))
	if eI == 0 {
		goto bZ
	}
	ia = m.G8
	ib = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, ia, eH)
	a = m.M
	af = ib
b0:
	if af != 0 {
		goto b1
	}
	aB = S
	aC = 359
	aD = 0
	goto f
bT:
	bY = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	es = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < es {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = es + 1
b2:
	et = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < et {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = et + 1
b3:
	eu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eu {
		goto aq
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ev
	if ev != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aq:
	ew = b + 80
	b0 = bZ
	au = bY
	ex = 2
	goto bU
am:
	k = 359
	l = 0
	goto a
bV:
	eA = 0
	eB = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if eA <= eB {
		eC = eB
		goto bW
	}
	aB = r
	aC = 359
	aD = eA
	goto f
i:
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[67])))
	C = Fn1801(m, iL)
	a = m.M
	if C == 0 {
		goto ar
	}
	iM = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[71])))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(iN)+72))
	if fO == 0 {
		goto b4
	}
	iO = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, ce, fN)
	a = m.M
	al = iO
b5:
	if al != 0 {
		goto b6
	}
	fP = 0
	aF = c
	aG = fP
	aH = C
	aI = fP
	aJ = 365
	aK = aj
	aL = ak
	goto E
ap:
	fM = 0
	aj = fM
	ak = fM
	goto i
bX:
	h6 = m.Env.PyObject_GetAttr(m, b1, eF)
	a = m.M
	S = h6
	goto bY
bZ:
	ic = m.G8
	id = m.Env.PyObject_GetAttr(m, ic, eH)
	a = m.M
	af = id
	goto b0
b1:
	eJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eJ {
		goto as
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eK
	if eK != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
as:
	eL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eL {
		goto at
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eM
	if eM != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
at:
	if S != af {
		goto ap
	}
	ie = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[72])))
	ig = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(ig)+72))
	if eO == 0 {
		goto b7
	}
	ih = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, c, eN)
	a = m.M
	g = ih
b8:
	if g != 0 {
		goto b9
	}
	k = 361
	l = 0
	goto a
b7:
	ii = m.Env.PyObject_GetAttr(m, c, eN)
	a = m.M
	g = ii
	goto b8
b9:
	eP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ij = m.G30
	if eP == ij {
		goto ca
	}
	ik = m.G31
	if eP != ik {
		goto cb
	}
ca:
	eQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if eQ <= 1073741823 {
		goto cc
	}
	d = g
	bi = 0
	av = 0
v:
	b3 = b + 84
	eW = 0
	G = eW
	z = eW
	A = bi
w:
	if av != 0 {
		goto cd
	}
	in = *(*int32)(unsafe.Add(a, uint32(d)+4))
	io = m.G30
	eX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if in != io {
		goto ce
	}
	if eX <= A {
		goto j
	}
	ip = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(ip+A<<2)))
	eY = *(*int32)(unsafe.Add(a, uint32(b4)))
	if eY < 1073741824 {
		e0 = eY
		b6 = b4
		goto au
	}
	b7 = b4
av:
	f = b7
	bj = A + 1
cf:
	Fn1763(m, G)
	a = m.M
	it = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[73])))
	e5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e5 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = e5 + 1
cg:
	h = *(*int32)(unsafe.Add(a, uint32(e)+16))
	e6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e6 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = e6 + 1
ch:
	e7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iu = m.G20
	if e7 == iu {
		goto aw
	}
	iv = m.G5
	if h == iv {
		goto aw
	}
	fF = h
	fG = e7
	fH = z
ci:
	fI = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(fG)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = fI + 25192
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iG
	iH = m.G10
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	iJ = m.Env.PyErr_Format(m, iI, fI+24732, b)
	a = m.M
	fJ = fF
	fK = 362
	fL = fH
cj:
	s = d
	H = e
	I = fJ
	J = 0
	K = fK
	L = fL
	N = f
	goto b
ax:
	fE = 0
	s = fz
	H = fA
	I = fE
	J = fE
	K = fB
	L = fC
	N = fD
	goto b
ay:
	if 1073741823 < b2 {
		d = bf
		bi = bg
		av = bh
		goto v
	}
	eV = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eV
	if eV != 0 {
		d = bf
		bi = bg
		av = bh
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = bf
	bi = bg
	av = bh
	goto v
cb:
	be = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if be != 0 {
		goto ck
	}
	cj = g
	ck = 361
	goto N
cc:
	eR = eQ + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = eR
	eS = 0
	bf = g
	b2 = eR
	bg = eS
	bh = eS
	goto ay
ck:
	il = *(*int32)(unsafe.Add(a, uint32(be)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(il)+112))
	if eT == 0 {
		eU = 0
		fz = be
		fA = g
		fB = 361
		fC = eU
		fD = eU
		goto ax
	}
	im = *(*int32)(unsafe.Add(a, uint32(g)))
	bf = be
	b2 = im
	bg = -1
	bh = eT
	goto ay
cl:
	bt = c
	bu = b
	bv = fo
	bw = f
	bx = ai
	goto B
j:
	e3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e3 {
		aj = G
		ak = z
		goto i
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e4
	if e4 != 0 {
		aj = G
		ak = z
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aj = G
	ak = z
	goto i
cd:
	e1 = m.T0[av].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if e1 != 0 {
		f = e1
		bj = A
		goto cf
	}
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 == 0 {
		goto j
	}
	iq = m.G25
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = Fn1841(m, e2, ir)
	a = m.M
	if is != 0 {
		goto cm
	}
	f6 = d
	f7 = 0
	f8 = 361
	f9 = z
	ga = G
	goto V
au:
	*(*int32)(unsafe.Add(a, uint32(b6))) = e0 + 1
	b7 = b6
	goto av
ce:
	if eX <= A {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d+16+A<<2)))
	eZ = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < eZ {
		b7 = b5
		goto av
	}
	e0 = eZ
	b6 = b5
	goto au
cm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
aw:
	Fn1763(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b8
	bk = 363
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[74])))
	ag = Fn1802(m, ix, b3, -2147483647, b8)
	a = m.M
	if ag == 0 {
		s = d
		H = e
		I = 0
		J = b8
		K = bk
		L = h
		N = f
		goto b
	}
	e8 = 0
	e9 = m.Env.PySequence_Contains(m, ag, h)
	a = m.M
	if !(e8 <= e9) {
		s = d
		H = e
		I = ag
		J = e8
		K = bk
		L = h
		N = f
		goto b
	}
	fa = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fa {
		goto az
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fb
	if fb != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
az:
	if e9 != 1 {
		goto cn
	}
	ai = h
co:
	ca = 364
	cb = 0
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[67])))
	B = Fn1801(m, iD)
	a = m.M
	if B == cb {
		fJ = cb
		fK = ca
		fL = ai
		goto cj
	}
	aw = Fn2116(m, f, ai)
	a = m.M
	if aw == 0 {
		s = d
		H = e
		I = cb
		J = B
		K = ca
		L = ai
		N = f
		goto b
	}
	iE = *(*int32)(unsafe.Add(a, uint32(B)+4))
	iF = m.G21
	if iE == iF {
		goto cp
	}
	T = B
	az = 0
	bl = -2147483647
	bm = b3
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	fo = Fn1802(m, T, bm, bl, 0)
	a = m.M
	Fn1763(m, az)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fp {
		goto aA
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fq
	if fq != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aA:
	fr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fr {
		goto aB
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fs
	if fs != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aB:
	if fo == 0 {
		fz = d
		fA = e
		fB = ca
		fC = ai
		fD = f
		goto ax
	}
	ft = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ft {
		goto aC
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fu
	if fu != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aC:
	fv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fv {
		goto aD
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fw
	if fw != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aD:
	goto cl
cq:
	fx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fx {
		G = f
		z = j
		A = bj
		goto w
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fy
	if fy != 0 {
		G = f
		z = j
		A = bj
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	G = f
	z = j
	A = bj
	goto w
cn:
	j = *(*int32)(unsafe.Add(a, uint32(e)+20))
	fc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fc {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fc + 1
cr:
	fd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iy = m.G20
	if fd == iy {
		goto cs
	}
	iz = m.G5
	if j != iz {
		fF = j
		fG = fd
		fH = h
		goto ci
	}
cs:
	fe = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fe {
		goto aE
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ff
	if ff != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b9
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[74])))
	ah = Fn1802(m, iB, b3, -2147483647, b9)
	a = m.M
	if ah == 0 {
		s = d
		H = e
		I = 0
		J = b9
		K = bk
		L = j
		N = f
		goto b
	}
	fg = 0
	fh = m.Env.PySequence_Contains(m, ah, j)
	a = m.M
	if fh < fg {
		s = d
		H = e
		I = ah
		J = fg
		K = bk
		L = j
		N = f
		goto b
	}
	fi = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fi {
		goto aF
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fj
	if fj != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aF:
	if fh != 1 {
		goto cq
	}
	ai = j
	goto co
cp:
	ax = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fk {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = fk + 1
ct:
	fl = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fl {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = fl + 1
cu:
	cc = 2
	cd = b + 80
	fm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fm {
		T = ax
		az = ay
		bl = cc
		bm = cd
		goto x
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fn
	if fn != 0 {
		T = ax
		az = ay
		bl = cc
		bm = cd
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	T = ax
	az = ay
	bl = cc
	bm = cd
	goto x
ar:
	U = c
	V = b
	W = 365
	X = aj
	Y = ak
	goto c
b4:
	iP = m.Env.PyObject_GetAttr(m, ce, fN)
	a = m.M
	al = iP
	goto b5
b6:
	iQ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	iR = m.G21
	if iQ == iR {
		goto cv
	}
	ch = 0
	aA = C
	fU = b + 84
	fV = -2147483647
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	fW = Fn1802(m, aA, fU, fV, 0)
	a = m.M
	Fn1763(m, ch)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fX {
		goto aG
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fY
	if fY != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aG:
	fZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fZ {
		goto aH
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = f0
	if f0 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aH:
	if fW == 0 {
		goto ar
	}
	cs = c
	ct = b
	cu = fW
	cv = aj
	cw = ak
	goto C
cv:
	cf = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fQ {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = fQ + 1
cx:
	fR = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < fR {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = fR + 1
cy:
	fS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fS {
		goto aI
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fT
	if fT != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aI:
	ch = cg
	aA = cf
	fU = b + 80
	fV = 2
	goto cw
}
func Fn4705(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var af, ga, b, ag, b3, ah, gb, bj, J, gc, b4, bk, b5, bl, b6, gd int32
	var K, e, g, b7, ge, bm, gf, ai, b8, b9, gg, gh, gi, ca, bn, L int32
	var gj, cb, gk, cc, gl, gm, k, cd, ce, cf, gn, gp, V, aj, cg, ch int32
	var bo, bp, ci, cj, aM, y, N, aN, gq, gr, ck, f, cl, cm, cn, co int32
	var aO, bq, cp, gs, br, gt, ak, cq, cr, gu, gv, gw, cs, c, ct, gx int32
	var bs, gy, al, cu, cv, gz, gA, gB, cw, h, cx, gC, bt, gD, am, cy int32
	var cz, gE, gF, gG, cA, s, gH, cB, gI, cC, gJ, gK, i, cD, cE, cF int32
	var cG, cH, gL, gM, gN, gO, gP, gQ, gR, an, gS, gT, ao, ap, cI, cJ int32
	var bu, bv, cK, cL, aP, z, O, aQ, cM, aq, cN, cO, cP, cQ, cR, cS int32
	var gU, gV, ar, as, cT, cU, bw, bx, cV, cW, aR, aS, A, P, cX, l int32
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, gW, gX, by, c7, bz, c8, c9 int32
	var da, gY, gZ, g0, aT, bA, db, dc, dd, de, df, at, dg, dh, di, g1 int32
	var aU, dj, dk, bB, dl, dm, dn, do, au, dp, dq, g2, g3, g4, dr, ds int32
	var dt, du, g5, bC, g6, av, dv, dw, g7, g8, g9, dx, bD, B, Q, bE int32
	var dy, ha, hb, hc, hd, he, hf, W, aw, dz, dA, bF, bG, dB, dC, aV int32
	var C, R, aW, dD, hg, hh, dE, ax, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var dN, dO, dP, dQ, dR, dS, dT, dU, dV, bH, ay, az, dW, dX, dY, dZ int32
	var aX, d0, d1, D, E, bI, bJ, bK, bL, t, X, Y, aY, d2, d3, d4 int32
	var d5, d6, Z, aa, aZ, d7, d8, d9, a0, ea, eb, ec, ed, hi, S, F int32
	var hj, ee, hk, hl, hm, hn, ho, bM, ef, bN, eg, hp, eh, bO, ei, hq int32
	var hr, bP, ej, u, ek, el, hs, bQ, ht, aA, em, en, hu, hv, hw, eo int32
	var d, bR, j, bS, ep, hx, bT, hy, aB, eq, er, hz, hA, hB, es, v int32
	var hC, et, hD, eu, hE, hF, w, ev, ew, hG, hH, aC, aD, ex, ey, bU int32
	var bV, ez, eA, a1, G, T, a2, eB, ab, eC, eD, eE, eF, eG, eH, hI int32
	var hJ, ac, eI, eJ, eK, hK, hL, hM, eL, eM, hN, hO, aE, aF, eN, eO int32
	var bW, bX, eP, eQ, a3, H, U, a4, eR, hP, hQ, eS, a5, eT, eU, eV int32
	var eW, eX, eY, eZ, e0, e1, e2, a6, e3, e4, e5, a7, e6, e7, e8, a8 int32
	var e9, fa, fb, a9, fc, fd, fe, ff, fg, fh, fi, fj, aG, n, o, p int32
	var q, r, aH, ba, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, x int32
	var bY, hR, fv, fw, bZ, fx, aI, fy, b0, fz, aJ, fA, aK, fB, fC, fD int32
	var bb, fE, fF, fG, fH, fI, fJ, ad, bc, bd, hS, hT, be, fK, fL, fM int32
	var fN, fO, fP, b1, aL, fQ, bf, fR, fS, fT, fU, fV, fW, bg, fX, fY int32
	var bh, fZ, f0, bi, f1, f2, f3, f4, I, f5, f6, f7, ae, b2, f8, f9 int32
	_, _ = gP, hT
	af = 0
	ga = m.G0
	b = ga - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = af
	ag = b + 20
	b3 = b + 16 | 4
	ah = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(ah)+92))
	bj = gb
aS:
	J = *(*int32)(unsafe.Add(a, uint32(bj)))
	if J == 0 {
		goto aT
	}
	gc = m.G5
	if J != gc {
		goto aU
	}
aT:
	b4 = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if b4 != 0 {
		bj = b4
		goto aS
	}
	bk = 0
	K = bk
	e = bk
	g = bk
aV:
	b7 = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[75])))
	bm = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[76])))
	gf = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, ge, bm, gf)
	a = m.M
	if ai == 0 {
		goto aW
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b8 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = b8 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	L = ai
aY:
	gj = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[77])))
	gk = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(gk)+72))
	if cc == 0 {
		goto aZ
	}
	gl = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, L, cb)
	a = m.M
	k = gl
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	cd = 374
	if k != 0 {
		goto a1
	}
	bK = 0
	bL = cd
af:
	t = 0
	X = bK
	Y = bL
d:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aY == 0 {
		goto g
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < d2 {
		goto g
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = d3
	if d3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
g:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d4
	if t == d4 {
		goto h
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d5 {
		goto h
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d6
	if d6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	Z = X
	aa = Y
a2:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aZ == 0 {
		goto i
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < d7 {
		goto i
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = d8
	if d8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
i:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d9
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a0 == d9 {
		goto j
	}
	ea = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ea {
		goto j
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eb
	if eb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
j:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(ah)+88))
	hi = m.G15
	if ed == ec {
		aL = aa
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	F = *(*int32)(unsafe.Add(a, uint32(hi)))
	if S == F {
		goto k
	}
	hj = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(hj)+84))
	if ee&67108864 == 0 {
		goto a3
	}
	hk = Fn4632(m, S, F)
	a = m.M
	bP = hk
ag:
	if bP == 0 {
		aL = aa
		goto e
	}
k:
	ej = m.G1
	Fn4470(m, ej+62668, aa, ej+1187)
	a = m.M
	Fn4633(m, ah, b+60, b+56, b+52)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ek = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ek {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ek + 1
a4:
	el = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[75])))
	bQ = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[78])))
	ht = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, hs, bQ, ht)
	a = m.M
	if aA == 0 {
		goto a5
	}
	em = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < em {
		d = aA
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = em + 1
	d = aA
ah:
	bR = 0
	j = m.Env.PyDict_New(m)
	a = m.M
	if j != 0 {
		goto a6
	}
	bS = 0
	n = bS
	o = bS
	p = bR
	q = d
	r = bS
c:
	aH = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ba
	if r == ba {
		goto l
	}
	fk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fk {
		goto l
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fl
	if fl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	if o == 0 {
		goto m
	}
	fm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fm {
		goto m
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fn
	if fn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if p == 0 {
		goto n
	}
	fo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fo {
		goto n
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fp
	if fp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	if n == 0 {
		goto o
	}
	fq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fq {
		goto o
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fr
	if fr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if q == 0 {
		goto p
	}
	fs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fs {
		goto p
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ft
	if ft != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	fu = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	x = *(*int32)(unsafe.Add(a, uint32(fu)))
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(fu))) = bY
	if x == bY {
		goto a7
	}
	hR = m.G5
	if x != hR {
		goto a8
	}
a7:
	if x == 0 {
		goto q
	}
	fv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fv {
		goto q
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fw
	if fw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	fz = 0
	aJ = fz
	fA = bY
	aK = fz
a9:
	Fn4633(m, aH, b+48, b+44, b+40)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fB {
		goto ai
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fC
	if fC != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ai:
	fD = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	bb = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fA
	if bb == 0 {
		goto r
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fE {
		goto r
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fF
	if fF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
r:
	if aK == 0 {
		goto s
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fG {
		goto s
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fH
	if fH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
s:
	if aJ == 0 {
		goto t
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fI {
		goto t
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fJ
	if fJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
t:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bd == 0 {
		goto aj
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	if hS == ad {
		goto aj
	}
	hT = m.Env.PyException_SetTraceback(m, bd, ad)
	a = m.M
aj:
	be = *(*int32)(unsafe.Add(a, uint32(aH)+88))
	*(*int32)(unsafe.Add(a, uint32(aH)+88)) = bd
	if be == 0 {
		goto u
	}
	fK = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fK {
		goto u
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fL
	if fL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
u:
	if bc == 0 {
		goto v
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fM {
		goto v
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fN
	if fN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
v:
	if ad == 0 {
		goto w
	}
	fO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fO {
		goto w
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fP
	if fP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
w:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b1
	aL = 378
e:
	fQ = *(*int32)(unsafe.Add(a, uint32(ah)+92))
	bf = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = K
	if bf == 0 {
		goto x
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fR {
		goto x
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fS
	if fS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
x:
	if e == 0 {
		goto y
	}
	fT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fT {
		goto y
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fU
	if fU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	if g == 0 {
		goto z
	}
	fV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fV {
		goto z
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fW
	if fW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bg == 0 {
		goto A
	}
	fX = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fX {
		goto A
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fY
	if fY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
A:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bh == 0 {
		goto B
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fZ {
		goto B
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = f0
	if f0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
B:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bi == 0 {
		goto C
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < f1 {
		goto C
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = f2
	if f2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
C:
	f3 = m.G1
	Fn4470(m, f3+62668, aL, f3+1187)
	a = m.M
	ae = Z
	b2 = 0
ak:
	if ae == 0 {
		goto D
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < f8 {
		goto D
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = f9
	if f9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
D:
	m.G0 = b + 64
	return b2
aU:
	b5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b5 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = b5 + 1
ba:
	bl = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < b6 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = b6 + 1
bb:
	gd = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	K = J
	e = bl
	g = gd
	goto aV
a:
	f5 = m.G5
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < f6 {
		ae = I
		b2 = f5
		goto ak
	}
	f7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f7))) = f6 + 1
	ae = I
	b2 = f7
	goto ak
al:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	I = f4
	goto a
aW:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto am
	}
	gg = m.G15
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = m.Env.PyErr_GivenExceptionMatches(m, b9, gh)
	a = m.M
	if gi != 0 {
		goto bc
	}
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ca
	bK = ca
	bL = 374
	goto af
am:
	bn = Fn4473(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bn
	if bn != 0 {
		L = bn
		goto aY
	}
	bK = 0
	bL = 374
	goto af
bc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
aZ:
	gm = m.Env.PyObject_GetAttr(m, L, cb)
	a = m.M
	k = gm
	goto a0
a1:
	ce = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ce {
		goto an
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cf
	if cf != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	gn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gp = m.G21
	if gn == gp {
		goto bd
	}
	aM = ag
	y = 0
	N = k
	aN = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gr
	ck = 0
	f = Fn4463(m, N, aM, aN, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	if y == ck {
		goto F
	}
	cl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cl {
		goto F
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cm
	if cm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	cn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cn {
		goto ao
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = co
	if co != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ao:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aO
	if f == aO {
		t = aO
		X = aO
		Y = cd
		goto d
	}
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bq
	cp = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[75])))
	br = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[80])))
	gt = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, gs, br, gt)
	a = m.M
	if ak == bq {
		goto be
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cq {
		c = ak
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cq + 1
	c = ak
ap:
	ct = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[75])))
	bs = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[81])))
	gy = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, gx, bs, gy)
	a = m.M
	if al == 0 {
		goto bf
	}
	cu = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cu {
		h = al
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cu + 1
	h = al
aq:
	cx = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[75])))
	bt = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[82])))
	gD = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, gC, bt, gD)
	a = m.M
	if am == 0 {
		goto bg
	}
	cy = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cy {
		s = am
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cy + 1
	s = am
ar:
	gH = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[83])))
	gI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if cC == 0 {
		goto bh
	}
	gJ = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, s, cB)
	a = m.M
	i = gJ
bi:
	if i != 0 {
		goto bj
	}
	ay = s
	az = 0
bk:
	dW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dW {
		goto as
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dX
	if dX != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
as:
	if ay == 0 {
		goto G
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dY {
		goto G
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dZ
	if dZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
G:
	aX = 375
	if az == 0 {
		D = c
		E = aX
		goto b
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d0 {
		D = c
		E = aX
		goto b
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = d1
	if d1 != 0 {
		D = c
		E = aX
		goto b
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	D = c
	E = aX
b:
	t = D
	X = f
	Y = E
	goto d
bd:
	V = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cg {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cg + 1
bl:
	ch = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ch {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ch + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	bo = 2
	bp = b + 16
	ci = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ci {
		aM = bp
		y = aj
		N = V
		aN = bo
		goto E
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cj
	if cj != 0 {
		aM = bp
		y = aj
		N = V
		aN = bo
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aM = bp
	y = aj
	N = V
	aN = bo
	goto E
H:
	t = 0
	X = f
	Y = bJ
	goto d
at:
	bJ = 375
	goto H
be:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto bn
	}
	gu = m.G15
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_GivenExceptionMatches(m, cr, gv)
	a = m.M
	if gw == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	cs = Fn4473(m, br)
	a = m.M
	if cs == 0 {
		goto at
	}
	c = cs
	goto ap
I:
	t = bI
	X = f
	Y = 375
	goto d
bf:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto bo
	}
	gz = m.G15
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = m.Env.PyErr_GivenExceptionMatches(m, cv, gA)
	a = m.M
	if gB == 0 {
		bI = c
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	cw = Fn4473(m, bs)
	a = m.M
	if cw == 0 {
		bI = c
		goto I
	}
	h = cw
	goto aq
J:
	ay = 0
	az = bH
	goto bk
K:
	bH = 0
	goto J
bg:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto bp
	}
	gE = m.G15
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_GivenExceptionMatches(m, cz, gF)
	a = m.M
	if gG == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	cA = Fn4473(m, bt)
	a = m.M
	if cA == 0 {
		goto K
	}
	s = cA
	goto ar
bh:
	gK = m.Env.PyObject_GetAttr(m, s, cB)
	a = m.M
	i = gK
	goto bi
bj:
	cD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cD {
		goto au
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cE
	if cE != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
au:
	cF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+56))
	if cG == 0 {
		goto bq
	}
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	if cH != 0 {
		goto br
	}
bq:
	gL = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = gL
	gM = m.G1
	gN = m.G10
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.Env.PyErr_Format(m, gO, gM+58379, b)
	a = m.M
	bH = i
	goto J
br:
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[84])))
	an = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, f, gR)
	a = m.M
	if an == 0 {
		bH = i
		goto J
	}
	gS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gT = m.G21
	if gS == gT {
		goto bs
	}
	aP = ag
	z = 0
	O = i
	aQ = -2147483647
L:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	cM = 0
	aq = Fn4463(m, O, aP, aQ, cM)
	a = m.M
	if z == cM {
		goto M
	}
	cN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cN {
		goto M
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cO
	if cO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
M:
	cP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cP {
		goto av
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cQ
	if cQ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
av:
	cR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cR {
		goto aw
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cS
	if cS != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aw:
	if aq == 0 {
		goto K
	}
	gU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gV = m.G21
	if gU == gV {
		goto bt
	}
	aR = ag
	aS = -2147483647
	A = 0
	P = h
N:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	cX = 0
	l = Fn4463(m, P, aR, aS, cX)
	a = m.M
	if A == cX {
		goto O
	}
	cY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cY {
		goto O
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cZ
	if cZ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	c0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c0 {
		goto ax
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c1
	if c1 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ax:
	c2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c2 {
		goto ay
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c3
	if c3 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ay:
	c4 = 375
	if l == 0 {
		D = c
		E = c4
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c5 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = c5 + 1
bu:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c6
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	by = m.Env.PyObject_VectorcallMethod(m, gX, b+16, int32(-2147483647), c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = by
	c7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c7 {
		goto P
	}
	bz = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bz
	if bz != 0 {
		c9 = bz
		goto bv
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c8 {
		goto P
	}
	c9 = c8
bv:
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = da
	if da != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	if by == 0 {
		D = c
		E = c4
		goto b
	}
	gY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gZ = m.G21
	if gY == gZ {
		goto bw
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	df = ag
	at = c
	dg = g0
	dh = -2147483647
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dg
	di = 0
	g1 = Fn4463(m, at, df, dh, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g1
	aU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aU == di {
		goto Q
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dj {
		goto Q
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dk
	if dk != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	bB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dl = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dl {
		goto az
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = dm
	if dm != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	dn = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dn {
		goto aA
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = do
	if do != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aA:
	au = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if au != 0 {
		goto by
	}
	Z = f
	aa = 375
	goto a2
bs:
	ao = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cI {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cI + 1
bz:
	cJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cJ {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cJ + 1
bA:
	bu = 2
	bv = b + 16
	cK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cK {
		aP = bv
		z = ap
		O = ao
		aQ = bu
		goto L
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cL
	if cL != 0 {
		aP = bv
		z = ap
		O = ao
		aQ = bu
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aP = bv
	z = ap
	O = ao
	aQ = bu
	goto L
bt:
	ar = *(*int32)(unsafe.Add(a, uint32(h)+8))
	as = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cT {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cT + 1
bB:
	cU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cU {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cU + 1
bC:
	bw = 2
	bx = b + 16
	cV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cV {
		aR = bx
		aS = bw
		A = as
		P = ar
		goto N
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cW
	if cW != 0 {
		aR = bx
		aS = bw
		A = as
		P = ar
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aR = bx
	aS = bw
	A = as
	P = ar
	goto N
bw:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aT
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	db = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < db {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = db + 1
bD:
	dc = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dc {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dc + 1
bE:
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dd {
		goto aB
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = de
	if de != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aB:
	df = b + 16
	at = bA
	dg = aT
	dh = 2
	goto bx
by:
	dp = 0
	dq = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[75])))
	g3 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[86])))
	g4 = m.Env.PyDict_SetItem(m, g2, g3, au)
	a = m.M
	if g4 < dp {
		bI = dp
		goto I
	}
	dr = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dr {
		goto aC
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ds
	if ds != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aC:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dt
	du = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[75])))
	bC = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[78])))
	g6 = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, g5, bC, g6)
	a = m.M
	if av == dt {
		goto bF
	}
	dv = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dv {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dv + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	B = av
bH:
	Q = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	bE = 376
	if Q == 0 {
		bJ = bE
		goto H
	}
	dy = 0
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[87])))
	hc = m.G5
	hd = m.Env.PyDict_SetItem(m, Q, hb, hc)
	a = m.M
	if hd < dy {
		D = dy
		E = bE
		goto b
	}
	he = *(*int32)(unsafe.Add(a, uint32(B)+4))
	hf = m.G21
	if he == hf {
		goto bI
	}
	aV = b3
	C = 0
	R = B
	aW = -2147483645
R:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	dD = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hh
	dE = 0
	ax = Fn4463(m, R, aV, aW, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	if C == dE {
		goto S
	}
	dF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dF {
		goto S
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dG
	if dG != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
S:
	dH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dH {
		goto aD
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dI
	if dI != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aD:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dK {
		goto aE
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dL
	if dL != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aE:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dM
	if ax == dM {
		D = dJ
		E = bE
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dN {
		goto aF
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dO
	if dO != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aF:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dP
	if e == dP {
		goto T
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dQ {
		goto T
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dR
	if dR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	if K == 0 {
		goto U
	}
	dS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dS {
		goto U
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dT
	if dT != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
U:
	if g == 0 {
		I = f
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dU {
		I = f
		goto a
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dV
	if dV != 0 {
		I = f
		goto a
	}
	f4 = f
	goto al
bF:
	dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if dw == 0 {
		goto aG
	}
	g7 = m.G15
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_GivenExceptionMatches(m, dw, g8)
	a = m.M
	if g9 != 0 {
		goto bJ
	}
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dx
	t = dx
	X = f
	Y = 376
	goto d
aG:
	bD = Fn4473(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bD
	if bD != 0 {
		B = bD
		goto bH
	}
	bJ = 376
	goto H
bJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aG
bI:
	W = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dz {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dz + 1
bK:
	dA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dA {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = dA + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	bF = 4
	bG = b + 16
	dB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dB {
		aV = bG
		C = aw
		R = W
		aW = bF
		goto R
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dC
	if dC != 0 {
		aV = bG
		C = aw
		R = W
		aW = bF
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	aV = bG
	C = aw
	R = W
	aW = bF
	goto R
a3:
	hl = *(*int32)(unsafe.Add(a, uint32(S)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+84))
	if -1 < hm {
		goto f
	}
	if -1 < ee {
		goto f
	}
	hn = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if hn&1073741824 == 0 {
		goto f
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(F)+87)))
	if ho&64 == 0 {
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(S)+172))
	if bM == 0 {
		goto bM
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	if ef < 1 {
		aL = aa
		goto e
	}
	bN = bM + 16
	eg = ef
bN:
	hp = *(*int32)(unsafe.Add(a, uint32(bN)))
	if hp == F {
		goto k
	}
	eh = eg + -1
	if eh == 0 {
		aL = aa
		goto e
	}
	bN = bN + 4
	eg = eh
	goto bN
f:
	hr = m.Env.PyErr_GivenExceptionMatches(m, S, F)
	a = m.M
	bP = hr
	goto ag
bM:
	bO = S
bO:
	if bO == 0 {
		goto bP
	}
	ei = *(*int32)(unsafe.Add(a, uint32(bO)+128))
	if ei != F {
		bO = ei
		goto bO
	}
	goto k
bP:
	hq = m.G18
	bP = base.B2i32(F == hq)
	goto ag
V:
	aG = 0
	n = aG
	o = aG
	p = aG
	q = aG
	r = aG
	goto c
a5:
	en = m.Env.PyErr_Occurred(m)
	a = m.M
	if en == 0 {
		goto bQ
	}
	hu = m.G15
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.Env.PyErr_GivenExceptionMatches(m, en, hv)
	a = m.M
	if hw == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	eo = Fn4473(m, bQ)
	a = m.M
	if eo == 0 {
		goto V
	}
	d = eo
	goto ah
a6:
	ep = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[75])))
	bT = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[90])))
	hy = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, hx, bT, hy)
	a = m.M
	if aB == 0 {
		goto bR
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eq {
		v = aB
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = eq + 1
	v = aB
aH:
	hC = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[91])))
	hD = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(hD)+72))
	if eu == 0 {
		goto bS
	}
	hE = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, v, et)
	a = m.M
	w = hE
bT:
	if w != 0 {
		goto bU
	}
	n = v
	o = 0
	p = bR
	q = d
	r = j
	goto c
aI:
	fj = 0
	n = fj
	o = fj
	p = bR
	q = d
	r = j
	goto c
bR:
	er = m.Env.PyErr_Occurred(m)
	a = m.M
	if er == 0 {
		goto bV
	}
	hz = m.G15
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_GivenExceptionMatches(m, er, hA)
	a = m.M
	if hB == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bV:
	es = Fn4473(m, bT)
	a = m.M
	if es == 0 {
		goto aI
	}
	v = es
	goto aH
bS:
	hF = m.Env.PyObject_GetAttr(m, v, et)
	a = m.M
	w = hF
	goto bT
bU:
	ev = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ev {
		goto aJ
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ew
	if ew != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aJ:
	hG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hH = m.G21
	if hG == hH {
		goto bW
	}
	a1 = ag
	G = 0
	T = w
	a2 = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	eB = 0
	ab = Fn4463(m, T, a1, a2, eB)
	a = m.M
	if G == eB {
		goto X
	}
	eC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eC {
		goto X
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eD
	if eD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
X:
	eE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eE {
		goto aK
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eF
	if eF != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aK:
	eG = 0
	if ab != 0 {
		goto bX
	}
	eH = 0
	n = eG
	o = eH
	p = eH
	q = d
	r = j
	goto c
bW:
	aC = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ex {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ex + 1
bY:
	ey = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ey {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ey + 1
bZ:
	bU = 2
	bV = b + 16
	ez = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ez {
		a1 = bV
		G = aD
		T = aC
		a2 = bU
		goto W
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eA
	if eA != 0 {
		a1 = bV
		G = aD
		T = aC
		a2 = bU
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	a1 = bV
	G = aD
	T = aC
	a2 = bU
	goto W
bX:
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[92])))
	ac = m.Env.PyUnicode_Join(m, hJ, ab)
	a = m.M
	if ac == 0 {
		n = eG
		o = ab
		p = 0
		q = d
		r = j
		goto c
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eI {
		goto aL
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eJ
	if eJ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aL:
	eK = 0
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[87])))
	hM = m.Env.PyDict_SetItem(m, j, hL, ac)
	a = m.M
	if !(eK <= hM) {
		n = eK
		o = 0
		p = ac
		q = d
		r = j
		goto c
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eL {
		goto aM
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eM
	if eM != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aM:
	hN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hO = m.G21
	if hN == hO {
		goto b0
	}
	a3 = b3
	H = 0
	U = d
	a4 = -2147483645
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	eR = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hQ
	eS = 0
	a5 = Fn4463(m, U, a3, a4, eS)
	a = m.M
	if H == eS {
		goto Z
	}
	eT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eT {
		goto Z
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eU
	if eU != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Z:
	eV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eV {
		goto aN
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eW
	if eW != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aN:
	eX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eX {
		goto aO
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eY
	if eY != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aO:
	if a5 == 0 {
		goto V
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eZ {
		goto aP
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = e0
	if e0 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aP:
	e1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e1 {
		goto aQ
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e2
	if e2 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aQ:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a6 == 0 {
		goto aa
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < e3 {
		goto aa
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = e4
	if e4 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aa:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e5
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a7 == e5 {
		goto ab
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < e6 {
		goto ab
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = e7
	if e7 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ab:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e8
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a8 == e8 {
		goto ac
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < e9 {
		goto ac
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fa
	if fa != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
ac:
	fb = *(*int32)(unsafe.Add(a, uint32(ah)+92))
	a9 = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = K
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fc
	if a9 == fc {
		goto ad
	}
	fd = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fd {
		goto ad
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fe
	if fe != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ad:
	if e == 0 {
		goto ae
	}
	ff = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ff {
		goto ae
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fg
	if fg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ae:
	if g == 0 {
		I = Z
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fh {
		I = Z
		goto a
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fi
	if fi == 0 {
		f4 = Z
		goto al
	}
	I = Z
	goto a
b0:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eN {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = eN + 1
b1:
	eO = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eO {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = eO + 1
b2:
	bW = 4
	bX = b + 16
	eP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eP {
		a3 = bX
		H = aF
		U = aE
		a4 = bW
		goto Y
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eQ
	if eQ != 0 {
		a3 = bX
		H = aF
		U = aE
		a4 = bW
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	a3 = bX
	H = aF
	U = aE
	a4 = bW
	goto Y
a8:
	bZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fx {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fx + 1
b3:
	aI = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if aI != 0 {
		goto b4
	}
	b0 = 0
aR:
	aJ = b0
	fA = x
	aK = bZ
	goto a9
b4:
	fy = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fy {
		b0 = aI
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = fy + 1
	b0 = aI
	goto aR
}
func Fn5704(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cn, gI, j, k, co, gJ, gK, cp, gL, gM, gN, ae, gO, gP, cq, gQ int32
	var cr, gR, gS, gT, gU, aW, gV, bs, af, gW, cs, bt, ct, bu, cu, gX int32
	var ay, S, T, gY, ag, cv, gZ, g0, g1, cw, g2, g3, g4, U, cx, cy int32
	var cz, g5, g6, cA, cB, bv, cC, aX, az, g7, cD, bw, bx, by, cE, cF int32
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, g8, g9, cQ, cR, cS, cT int32
	var cU, cV, cW, d, f, b, c, bz, ha, hb, g, h, i, e, aY, cX int32
	var ah, hc, hd, cY, he, bA, cZ, bB, c0, c1, bC, bD, c2, c3, hf, hg int32
	var hh, c4, c5, c6, c7, c8, c9, da, db, l, aA, dc, hi, hj, dd, de int32
	var aZ, df, hk, bE, a0, dg, hl, dh, bF, di, dj, aB, hm, hn, ho, hp int32
	var bG, dk, dl, dm, hq, hr, hs, a1, dn, a2, do, bH, dp, bI, dq, dr int32
	var ds, aC, aD, aE, dt, du, bJ, w, dv, dw, ht, dx, hu, a3, at, hv int32
	var au, hw, aF, dy, hx, hy, dz, dA, dB, dC, dD, dE, aG, aH, aI, a4 int32
	var dF, dG, a5, dH, dI, a6, dJ, dK, hz, bK, ai, hA, dL, bL, dM, bM int32
	var dN, hB, aj, x, y, C, dO, hC, dP, dQ, hD, hE, hF, hG, ak, dR int32
	var hH, hI, z, dS, dT, dU, dV, hJ, hK, hL, hM, dW, dX, dY, dZ, d0 int32
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, bN, hN, al, V, hO, eb int32
	var hP, hQ, hR, hS, hT, bO, ec, bP, ed, hU, ee, bQ, ef, hV, hW, bR int32
	var eg, eh, a7, ei, ej, ek, a8, el, em, en, eo, ep, eq, er, a9, es int32
	var et, eu, ev, aJ, ba, ew, ex, ey, hX, hY, am, ez, hZ, h0, h1, eA int32
	var h2, h3, h4, av, eB, eC, eD, bb, eE, eF, eG, h5, D, eH, h6, h7 int32
	var h8, eI, h9, eJ, eK, ia, ib, ic, bc, id, eL, ie, eM, ig, ih, aw int32
	var eN, eO, ii, ij, ik, eP, eQ, eR, eS, eT, bS, eU, eV, eW, aK, eX int32
	var il, im, in, io, eY, ip, iq, W, ir, is, aL, aM, eZ, e0, bT, bU int32
	var e1, e2, X, bd, an, be, it, iu, A, e3, e4, e5, e6, e7, iv, iw int32
	var ix, iy, e8, e9, fa, fb, fc, iz, bV, iA, bf, fd, iB, iC, iD, fe int32
	var iE, iF, Y, iG, iH, aN, aO, ff, fg, bW, bX, fh, fi, Z, E, bg int32
	var bh, iI, iJ, iK, ao, fj, aP, fk, fl, fm, fn, fo, fp, fq, fr, fs int32
	var ft, fu, fv, bi, fw, fx, bY, fy, fz, bZ, fA, iL, fB, iM, ap, iN int32
	var iO, aQ, fC, bj, fD, iP, fE, iQ, iR, iS, b0, bk, fF, fG, fH, fI int32
	var fJ, fK, fL, fM, fN, fO, fP, n, o, p, q, r, s, t, u, v int32
	var fQ, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, fR, cc, cd, ce int32
	var fS, fT, iT, iU, iV, iW, iX, fU, bl, bm, fV, fW, fX, fY, fZ, cf int32
	var iY, aR, bn, aq, aa, iZ, f0, i0, i1, i2, i3, i4, cg, f1, f2, ch int32
	var i5, f3, ci, f4, i6, i7, cj, f5, f6, bo, f7, f8, f9, bp, ga, gb int32
	var gc, gd, ge, gf, gg, gh, gi, ab, F, gj, gk, i8, aS, aT, aU, G int32
	var B, H, I, J, K, ax, L, N, O, P, Q, R, gl, bq, gm, gn int32
	var gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE int32
	var ac, ar, ad, as, i9, gF, aV, br, ck, ja, cl, cm int32
	var gG, gH int64
	_, _, _, _, _, _, _, _, _, _ = g1, hp, hs, hF, h1, h8, ic, in, iD, iX
	cn = 0
	gI = m.G0
	j = gI - 176
	m.G0 = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+172)) = cn
	co = j + 164
	gJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch gJ {
	case 0:
		goto aO
	case 1:
		goto aP
	case 2:
		goto aQ
	default:
		cl = j
		cm = cn
	}
V:
	m.G0 = cl + 176
	return cm
W:
	ja = *(*int32)(unsafe.Add(a, uint32(ck)+172))
	cl = ck
	cm = ja
	goto V
i:
	*(*int32)(unsafe.Add(a, uint32(aV)+56)) = -1
	Fn5488(m, aV)
	a = m.M
	ck = br
	goto W
b:
	i9 = *(*int32)(unsafe.Add(a, uint32(ar)+88))
	if i9 == 0 {
		aV = ac
		br = ad
		goto i
	}
	gF = m.G1
	Fn5644(m)
	a = m.M
	Fn5477(m, gF+40170, as, gF+3391)
	a = m.M
	aV = ac
	br = ad
	goto i
d:
	gl = *(*int32)(unsafe.Add(a, uint32(B)+92))
	bq = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = ax
	if bq == 0 {
		goto q
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gm {
		goto q
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gn
	if gn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
q:
	if L == 0 {
		goto r
	}
	gp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gp {
		goto r
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gq
	if gq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
r:
	if N == 0 {
		goto s
	}
	gr = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gr {
		goto s
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gs
	if gs != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
s:
	if O == 0 {
		goto t
	}
	gt = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gt {
		goto t
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gu
	if gu != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
t:
	if J == 0 {
		goto u
	}
	gv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gv {
		goto u
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gw
	if gw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
u:
	if R == 0 {
		goto v
	}
	gx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gx {
		goto v
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gy
	if gy != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
v:
	if Q == 0 {
		goto w
	}
	gz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gz {
		goto w
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gA
	if gA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	if H == 0 {
		goto x
	}
	gB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gB {
		goto x
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gC
	if gC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	if P == 0 {
		ac = G
		ar = B
		ad = I
		as = K
		goto b
	}
	gD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gD {
		ac = G
		ar = B
		ad = I
		as = K
		goto b
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gE
	if gE != 0 {
		ac = G
		ar = B
		ad = I
		as = K
		goto b
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	ac = G
	ar = B
	ad = I
	as = K
	goto b
f:
	aU = 0
	G = l0
	B = l1
	H = aU
	I = j
	J = aU
	K = aS
	ax = ay
	L = S
	N = T
	O = aU
	P = aT
	Q = aU
	R = aU
	goto d
c:
	gj = m.G5
	*(*int32)(unsafe.Add(a, uint32(F)+172)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < gk {
		aV = ab
		br = F
		goto i
	}
	i8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(i8))) = gk + 1
	aV = ab
	br = F
	goto i
X:
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
	ab = gg
	F = gh
	goto c
Y:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	iY = m.G67
	aR = 0
	bn = 498
	if cf == aR {
		aS = bn
		aT = aR
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(iY)))
	if aq != aa {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = 0
	bo = cf
aS:
	f7 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < f7 {
		goto y
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = f8
	if f8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
y:
	f9 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bp = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = ay
	if bp == 0 {
		goto z
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ga {
		goto z
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gb
	if gb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
z:
	if S == 0 {
		goto A
	}
	gc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gc {
		goto A
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gd
	if gd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	if T == 0 {
		ab = l0
		F = j
		goto c
	}
	ge = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ge {
		ab = l0
		F = j
		goto c
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gf
	if gf != 0 {
		ab = l0
		F = j
		goto c
	}
	gg = l0
	gh = j
	gi = T
	goto X
Z:
	fZ = 0
	G = d
	B = f
	H = fV
	I = b
	J = fW
	K = fX
	ax = g
	L = h
	N = i
	O = e
	P = fY
	Q = fZ
	R = fZ
	goto d
j:
	fV = 0
	fW = l
	fX = bl
	fY = bm
	goto Z
B:
	fS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fS {
		goto aa
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fT
	if fT != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aa:
	iT = Fn5643(m)
	a = m.M
	if iT != 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cc
	iU = m.G1
	iV = m.G24
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = m.Env.PyErr_Format(m, iW, iU+48057, b+144)
	a = m.M
aT:
	fU = 0
	G = d
	B = f
	H = fU
	I = b
	J = fU
	K = bJ
	ax = g
	L = h
	N = i
	O = e
	P = 0
	Q = ce
	R = at
	goto d
C:
	fR = 0
	G = b1
	B = b2
	H = b3
	I = b4
	J = fR
	K = b5
	ax = b6
	L = b7
	N = b8
	O = b9
	P = ca
	Q = cb
	R = fR
	goto d
a:
	fQ = 0
	b1 = n
	b2 = o
	b3 = fQ
	b4 = p
	b5 = q
	b6 = r
	b7 = s
	b8 = t
	b9 = u
	ca = v
	cb = fQ
	goto C
ab:
	n = d
	o = f
	p = b
	q = fP
	r = g
	s = h
	t = i
	u = e
	v = 0
	goto a
ac:
	n = fI
	o = fJ
	p = fK
	q = 516
	r = fL
	s = fM
	t = fN
	u = fO
	v = 0
	goto a
ad:
	d = l0
	f = l1
	b = j
	c = k
	bz = cQ
	ha = co
	hb = co
	g = cR
	h = cS
	i = cT
	e = cU
	aY = cV
	cX = cW
ae:
	switch bz {
	case 0:
		goto aU
	default:
	}
	iM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if iM == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+44))
	iN = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	iO = m.G30
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if iN != iO {
		goto aV
	}
	fC = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if fC <= bj {
		goto af
	}
	if bj <= fC>>1 {
		goto af
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fD {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fD + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = bj + 1
	iP = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	*(*int32)(unsafe.Add(a, uint32(iP+bj<<2))) = aQ
g:
	bz = 0
	goto ae
ag:
	g8 = *(*int32)(unsafe.Add(a, uint32(k)+68))
	g9 = *(*int32)(unsafe.Add(a, uint32(k)+64))
	cQ = 1
	cR = cM
	cS = cN
	cT = cO
	cU = cP
	cV = g8
	cW = g9
	goto ad
aQ:
	cI = *(*int32)(unsafe.Add(a, uint32(k)+52))
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+48))
	gH = 0
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = gH
	cK = *(*int32)(unsafe.Add(a, uint32(k)+60))
	cL = *(*int32)(unsafe.Add(a, uint32(k)+56))
	*(*int64)(unsafe.Add(a, uint32(k)+56)) = gH
	if l2 != 0 {
		cM = cL
		cN = cI
		cO = cK
		cP = cJ
		goto ag
	}
	n = l0
	o = l1
	p = j
	q = 520
	r = cL
	s = cI
	t = cK
	u = cJ
	v = 0
	goto a
aP:
	cE = *(*int32)(unsafe.Add(a, uint32(k)+52))
	cF = *(*int32)(unsafe.Add(a, uint32(k)+48))
	gG = 0
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = gG
	cG = *(*int32)(unsafe.Add(a, uint32(k)+60))
	cH = *(*int32)(unsafe.Add(a, uint32(k)+56))
	*(*int64)(unsafe.Add(a, uint32(k)+56)) = gG
	if l2 == 0 {
		fI = l0
		fJ = l1
		fK = j
		fL = cH
		fM = cE
		fN = cG
		fO = cF
		goto ac
	}
	cM = cH
	cN = cE
	cO = cG
	cP = cF
	goto ag
aO:
	gK = m.G5
	if l2 == gK {
		goto aX
	}
	cp = 495
	if l2 == 0 {
		ac = l0
		ar = l1
		ad = j
		as = cp
		goto b
	}
	gL = m.G1
	gM = m.G10
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	m.Env.PyErr_SetString(m, gN, gL+32934)
	a = m.M
	ac = l0
	ar = l1
	ad = j
	as = cp
	goto b
aX:
	ae = *(*int32)(unsafe.Add(a, uint32(k)+44))
	gO = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	gP = m.G30
	if gO != gP {
		goto aY
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	gQ = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	if cq <= gQ>>1 {
		goto aZ
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = cr
	gR = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	gS = *(*int32)(unsafe.Add(a, uint32(gR+cr<<2)))
	aW = gS
ah:
	if aW != 0 {
		goto a0
	}
	ac = l0
	ar = l1
	ad = j
	as = 496
	goto b
aY:
	gU = Fn5689(m, ae)
	a = m.M
	aW = gU
	goto ah
aZ:
	gT = Fn5688(m, ae)
	a = m.M
	aW = gT
	goto ah
a0:
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = aW
	gV = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bs = gV
a1:
	af = *(*int32)(unsafe.Add(a, uint32(bs)))
	if af == 0 {
		goto a2
	}
	gW = m.G5
	if af != gW {
		goto a3
	}
a2:
	cs = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if cs != 0 {
		bs = cs
		goto a1
	}
	bt = 0
	ay = bt
	S = bt
	T = bt
a4:
	gY = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(gY)+28))
	if ag != 0 {
		goto a5
	}
	cv = m.G1
	*(*int32)(unsafe.Add(a, uint32(j))) = cv + 51033
	gZ = m.G16
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_Format(m, g0, cv+55760, j)
	a = m.M
	goto Y
a3:
	ct = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ct {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ct + 1
a6:
	bu = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cu {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cu + 1
a7:
	gX = m.Env.PyException_GetTraceback(m, af)
	a = m.M
	ay = af
	S = bu
	T = gX
	goto a4
a5:
	cw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cw {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cw + 1
a8:
	g2 = *(*int32)(unsafe.Add(a, uint32(k)+40))
	*(*int32)(unsafe.Add(a, uint32(j)+164)) = g2
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = ag
	U = m.Env.PyObject_VectorcallMethod(m, g4, j+160, int32(-2147483646), int32(0))
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cx {
		goto ai
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cy
	if cy != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ai:
	if U == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = U
	cz = *(*int32)(unsafe.Add(a, uint32(U)+4))
	g5 = m.G30
	if cz == g5 {
		goto a9
	}
	g6 = m.G31
	if cz != g6 {
		goto ba
	}
a9:
	cA = *(*int32)(unsafe.Add(a, uint32(U)))
	if cA <= 1073741823 {
		goto bb
	}
	bw = U
	bx = 0
	by = 0
aj:
	cQ = 0
	cR = ay
	cS = S
	cT = T
	cU = bw
	cV = bx
	cW = by
	goto ad
ba:
	bv = 0
	cC = 502
	aX = m.Env.PyObject_GetIter(m, U)
	a = m.M
	if aX == bv {
		aS = cC
		aT = bv
		goto f
	}
	az = 0
	g7 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(g7)+112))
	if cD == az {
		G = l0
		B = l1
		H = az
		I = j
		J = az
		K = cC
		ax = ay
		L = S
		N = T
		O = aX
		P = bv
		Q = az
		R = az
		goto d
	}
	bw = aX
	bx = cD
	by = -1
	goto aj
bb:
	*(*int32)(unsafe.Add(a, uint32(U))) = cA + 1
	cB = 0
	bw = U
	bx = cB
	by = cB
	goto aj
bc:
	n = d
	o = f
	p = b
	q = 522
	r = g
	s = h
	t = i
	u = e
	v = fH
	goto a
aU:
	ah = cX
bd:
	if aY != 0 {
		goto be
	}
	hc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hd = m.G30
	cY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if hc != hd {
		goto bf
	}
	if cY <= ah {
		goto k
	}
	he = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(he+ah<<2)))
	cZ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if cZ < 1073741824 {
		c1 = cZ
		bC = bA
		goto ak
	}
	bD = bA
al:
	l = bD
	aA = ah + 1
bg:
	dc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hi = m.G31
	if dc == hi {
		goto bh
	}
	hj = m.G30
	if dc != hj {
		goto bi
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if dd != 3 {
		aB = dd
		goto am
	}
	de = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < df {
		bE = de
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = df + 1
	hk = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bE = hk
bj:
	a0 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dg {
		dh = bE
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dg + 1
	hl = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dh = hl
bk:
	bF = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	di = *(*int32)(unsafe.Add(a, uint32(bF)))
	if di <= 1073741823 {
		bI = bF
		dq = di
		dr = aZ
		ds = a0
		goto an
	}
	aC = bF
	aD = aZ
	aE = a0
ao:
	dt = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dt {
		aG = aC
		aH = aD
		aI = aE
		goto l
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = du
	if du == 0 {
		dB = aC
		dC = l
		dD = aD
		dE = aE
		goto ap
	}
	aG = aC
	aH = aD
	aI = aE
l:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aH
	if a4 == 0 {
		goto D
	}
	dF = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dF {
		goto D
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = dG
	if dG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aI
	if a5 == 0 {
		goto E
	}
	dH = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dH {
		goto E
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = dI
	if dI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aG
	if a6 == 0 {
		goto F
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dJ {
		goto F
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dK
	if dK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	hz = *(*int32)(unsafe.Add(a, uint32(f)+92))
	bK = hz
bl:
	ai = *(*int32)(unsafe.Add(a, uint32(bK)))
	if ai == 0 {
		goto bm
	}
	hA = m.G5
	if ai != hA {
		goto bn
	}
bm:
	dL = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if dL != 0 {
		bK = dL
		goto bl
	}
	bL = 0
	aj = bL
	x = bL
	y = bL
bo:
	C = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dO {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = dO + 1
bp:
	hC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(hC)+12))
	if dP != 0 {
		goto bq
	}
	dQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dQ + 19344
	hD = m.G16
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = m.Env.PyErr_Format(m, hE, dQ+55760, b+96)
	a = m.M
br:
	d8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d8 {
		goto h
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d9
	if d9 != 0 {
		goto h
	}
	ea = C
bs:
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
h:
	bN = *(*int32)(unsafe.Add(a, uint32(f)+88))
	hN = m.G67
	if bN == 0 {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	V = *(*int32)(unsafe.Add(a, uint32(hN)))
	if al != V {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = 0
	a7 = bN
bu:
	ei = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ei {
		goto G
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ej
	if ej != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
G:
	ek = *(*int32)(unsafe.Add(a, uint32(f)+92))
	a8 = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = aj
	if a8 == 0 {
		goto H
	}
	el = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < el {
		goto H
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = em
	if em != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
H:
	if x == 0 {
		goto I
	}
	en = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < en {
		goto I
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eo
	if eo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	if y == 0 {
		goto e
	}
	ep = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ep {
		goto e
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eq
	if eq == 0 {
		goto aq
	}
e:
	ey = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if hX != 0 {
		goto bv
	}
	hY = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	if hY != 0 {
		ah = aA
		goto bd
	}
bv:
	am = *(*int32)(unsafe.Add(a, uint32(ey)+28))
	if am != 0 {
		goto bw
	}
	ez = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ez + 51033
	hZ = m.G16
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = m.Env.PyErr_Format(m, h0, ez+55760, b+16)
	a = m.M
	n = d
	o = f
	p = b
	q = 511
	r = g
	s = h
	t = i
	u = e
	v = 0
	goto a
k:
	c4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c4 {
		goto ar
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c5
	if c5 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ar:
	if h == 0 {
		goto J
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c6 {
		goto J
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c7
	if c7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	if g == 0 {
		goto K
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c8 {
		goto K
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c9
	if c9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	if i == 0 {
		ab = d
		F = b
		goto c
	}
	da = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < da {
		ab = d
		F = b
		goto c
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = db
	if db == 0 {
		gg = d
		gh = b
		gi = i
		goto X
	}
	ab = d
	F = b
	goto c
be:
	c2 = m.T0[aY].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if c2 != 0 {
		l = c2
		aA = ah
		goto bg
	}
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto k
	}
	hf = m.G25
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = Fn5501(m, c3, hg)
	a = m.M
	if hh != 0 {
		goto bx
	}
	n = d
	o = f
	p = b
	q = 502
	r = g
	s = h
	t = i
	u = e
	v = 0
	goto a
ak:
	*(*int32)(unsafe.Add(a, uint32(bC))) = c1 + 1
	bD = bC
	goto al
bf:
	if cY <= ah {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e+16+ah<<2)))
	c0 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < c0 {
		bD = bB
		goto al
	}
	c1 = c0
	bC = bB
	goto ak
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
ap:
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
	aG = dB
	aH = dD
	aI = dE
	goto l
bi:
	bJ = 502
	w = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if w != 0 {
		goto by
	}
	bl = bJ
	bm = 0
	goto j
an:
	*(*int32)(unsafe.Add(a, uint32(bI))) = dq + 1
	aC = bI
	aD = dr
	aE = ds
	goto ao
bz:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	dn = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dn {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dn + 1
bA:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	do = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < do {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = do + 1
bB:
	bH = *(*int32)(unsafe.Add(a, uint32(l)+24))
	dp = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741824 <= dp {
		aC = bH
		aD = a1
		aE = a2
		goto ao
	}
	bI = bH
	dq = dp
	dr = a1
	ds = a2
	goto an
am:
	if aB < 4 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 3
	hm = m.G1
	hn = m.G24
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = m.Env.PyErr_Format(m, ho, hm+94881, b+112)
	a = m.M
	bl = 502
	bm = 0
	goto j
bh:
	dj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if dj == 3 {
		goto bz
	}
	aB = dj
	goto am
bC:
	bG = 0
	dk = 502
	if aB < bG {
		bl = dk
		bm = bG
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aB
	dl = m.G1
	if aB == 1 {
		goto bD
	}
	dm = 24961
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dl + dm
	hq = m.G24
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_Format(m, hr, dl+48057, b+128)
	a = m.M
	bl = dk
	bm = bG
	goto j
bD:
	dm = 95378
	goto bE
by:
	dv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dv {
		goto as
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dw
	if dw != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
as:
	ht = m.G1
	dx = 0
	hu = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(hu)+112))
	at = m.T0[a3].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if at == 0 {
		cc = ht + 24961
		cd = 0
		ce = dx
		goto B
	}
	hv = m.G1
	au = m.T0[a3].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if au == 0 {
		cc = hv + 95378
		cd = 1
		ce = dx
		goto B
	}
	hw = m.G1
	aF = m.T0[a3].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if aF == 0 {
		cc = hw + 24961
		cd = 2
		ce = au
		goto B
	}
	dy = 0
	hx = m.T0[a3].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	hy = Fn5640(m, hx, 3)
	a = m.M
	if !(dy <= hy) {
		G = d
		B = f
		H = aF
		I = b
		J = dy
		K = bJ
		ax = g
		L = h
		N = i
		O = e
		P = w
		Q = au
		R = at
		goto d
	}
	dz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dz {
		aG = aF
		aH = at
		aI = au
		goto l
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dA
	if dA != 0 {
		aG = aF
		aH = at
		aI = au
		goto l
	}
	dB = aF
	dC = w
	dD = at
	dE = au
	goto ap
bn:
	dM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dM {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dM + 1
bF:
	bM = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dN {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = dN + 1
bG:
	hB = m.Env.PyException_GetTraceback(m, ai)
	a = m.M
	aj = ai
	x = bM
	y = hB
	goto bo
aq:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto e
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = C
	hG = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[94])))
	if ak == 0 {
		goto br
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dR {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dR + 1
bH:
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[95])))
	z = m.Env.PyObject_VectorcallMethod(m, hI, b+160, int32(-2147483647), ak)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dS {
		goto at
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dT
	if dT != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
at:
	dU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dU {
		goto au
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dV
	if dV != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
au:
	if z == 0 {
		goto h
	}
	hJ = m.G12
	if z == hJ {
		goto av
	}
	hK = m.G11
	if z == hK {
		goto av
	}
	hL = m.G5
	if z != hL {
		goto bI
	}
av:
	hM = m.G12
	dX = base.B2i32(z == hM)
bJ:
	dY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dY {
		goto aw
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dZ
	if dZ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aw:
	if dX == 0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 1
bK:
	if x == 0 {
		goto L
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d0 {
		goto L
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d1
	if d1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
L:
	if aj == 0 {
		goto M
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d2 {
		goto M
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d3
	if d3 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
M:
	if y == 0 {
		goto e
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d4 {
		goto e
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d5
	if d5 != 0 {
		goto e
	}
	goto aq
bL:
	d6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d6 {
		goto h
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d7
	if d7 != 0 {
		goto h
	}
	ea = z
	goto bs
bI:
	dW = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if dW < 0 {
		goto bL
	}
	dX = dW
	goto bJ
m:
	er = *(*int32)(unsafe.Add(a, uint32(f)+92))
	a9 = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(er))) = aj
	if a9 == 0 {
		goto N
	}
	es = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < es {
		goto N
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = et
	if et != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
N:
	if x == 0 {
		goto O
	}
	eu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eu {
		goto O
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ev
	if ev != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
O:
	aJ = 0
	ba = 505
	if y == aJ {
		n = d
		o = f
		p = b
		q = ba
		r = g
		s = h
		t = i
		u = e
		v = aJ
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ew {
		n = d
		o = f
		p = b
		q = ba
		r = g
		s = h
		t = i
		u = e
		v = aJ
		goto a
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ex
	if ex != 0 {
		n = d
		o = f
		p = b
		q = ba
		r = g
		s = h
		t = i
		u = e
		v = aJ
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	n = d
	o = f
	p = b
	q = ba
	r = g
	s = h
	t = i
	u = e
	v = aJ
	goto a
bt:
	hO = *(*int32)(unsafe.Add(a, uint32(V)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(hO)+84))
	if eb&67108864 == 0 {
		goto bM
	}
	hP = Fn5636(m, al, V)
	a = m.M
	bR = hP
ax:
	if bR == 0 {
		goto m
	}
ay:
	eg = *(*int32)(unsafe.Add(a, uint32(f)+88))
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = eh
	if eg == eh {
		goto G
	}
	a7 = eg
	goto bu
bM:
	hQ = *(*int32)(unsafe.Add(a, uint32(al)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+84))
	if -1 < hR {
		goto n
	}
	if -1 < eb {
		goto n
	}
	hS = *(*int32)(unsafe.Add(a, uint32(al)+84))
	if hS&1073741824 == 0 {
		goto n
	}
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(V)+87)))
	if hT&64 == 0 {
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(al)+172))
	if bO == 0 {
		goto bN
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	if ec < 1 {
		goto m
	}
	bP = bO + 16
	ed = ec
bO:
	hU = *(*int32)(unsafe.Add(a, uint32(bP)))
	if hU == V {
		goto ay
	}
	ee = ed + -1
	if ee == 0 {
		goto m
	}
	bP = bP + 4
	ed = ee
	goto bO
n:
	hW = m.Env.PyErr_GivenExceptionMatches(m, al, V)
	a = m.M
	bR = hW
	goto ax
bN:
	bQ = al
bP:
	if bQ == 0 {
		goto bQ
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bQ)+128))
	if ef != V {
		bQ = ef
		goto bP
	}
	goto ay
bQ:
	hV = m.G18
	bR = base.B2i32(V == hV)
	goto ax
bw:
	eA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eA {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = eA + 1
bR:
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = h2
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = am
	av = 0
	eB = m.Env.PyObject_VectorcallMethod(m, h4, b+160, int32(-2147483646), av)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eC {
		goto az
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eD
	if eD != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
az:
	if eB == 0 {
		n = d
		o = f
		p = b
		q = 511
		r = g
		s = h
		t = i
		u = e
		v = av
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eB
	if bb == 0 {
		goto P
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eE {
		goto P
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eF
	if eF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
P:
	eG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(eG)+8))
	if h5 == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(eG)+28))
	if D != 0 {
		goto bS
	}
	eH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eH + 51033
	h6 = m.G16
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = m.Env.PyErr_Format(m, h7, eH+55760, b+64)
	a = m.M
	n = d
	o = f
	p = b
	q = 513
	r = g
	s = h
	t = i
	u = e
	v = av
	goto a
o:
	eW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(eW)+16))
	if aK != 0 {
		goto bT
	}
	eX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eX + 49338
	il = m.G16
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_Format(m, im, eX+55760, b+32)
	a = m.M
	n = d
	o = f
	p = b
	q = 514
	r = g
	s = h
	t = i
	u = e
	v = av
	goto a
bS:
	eI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eI {
		bc = D
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = eI + 1
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(h9)+28))
	if eJ != 0 {
		bc = eJ
		goto aA
	}
	eK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eK + 51033
	ia = m.G16
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_Format(m, ib, eK+55760, b+80)
	a = m.M
	eO = 513
bU:
	b1 = d
	b2 = f
	b3 = 0
	b4 = b
	b5 = eO
	b6 = g
	b7 = h
	b8 = i
	b9 = e
	ca = av
	cb = D
	goto C
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aw
	ii = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ii
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = D
	eP = m.Env.PyObject_VectorcallMethod(m, ik, b+160, int32(-2147483645), int32(0))
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eQ {
		goto aB
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eR
	if eR != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aB:
	eS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eS {
		goto aC
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eT
	if eT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aC:
	if eP == 0 {
		fP = eN
		goto ab
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eP
	eU = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eU {
		goto o
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = eV
	if eV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	goto o
aA:
	id = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[98])))
	ie = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(ie)+72))
	if eM == 0 {
		goto bW
	}
	ig = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, bc, eL)
	a = m.M
	aw = ig
bX:
	eN = 513
	if aw != 0 {
		goto bV
	}
	eO = eN
	goto bU
bW:
	ih = m.Env.PyObject_GetAttr(m, bc, eL)
	a = m.M
	aw = ih
	goto bX
bT:
	io = m.G5
	if aK == io {
		bV = eW
		goto bY
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eY {
		W = aK
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = eY + 1
	ip = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+16))
	W = iq
bZ:
	ir = *(*int32)(unsafe.Add(a, uint32(W)+4))
	is = m.G21
	if ir == is {
		goto b0
	}
	X = 0
	bd = ha
	an = W
	be = -2147483646
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = X
	it = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iu
	A = Fn5470(m, an, bd, be)
	a = m.M
	if X == 0 {
		goto R
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e3 {
		goto R
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e4
	if e4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
R:
	e5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e5 {
		goto aD
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = e6
	if e6 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aD:
	e7 = 514
	if A == 0 {
		fP = e7
		goto ab
	}
	iv = m.G12
	if A == iv {
		goto aE
	}
	iw = m.G11
	if A == iw {
		goto aE
	}
	ix = m.G5
	if A != ix {
		goto b1
	}
aE:
	iy = m.G12
	fa = base.B2i32(A == iy)
b2:
	fb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fb {
		goto aF
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fc
	if fc != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aF:
	if fa == 0 {
		goto aG
	}
	iz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bV = iz
bY:
	iA = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	if iA == 0 {
		goto b3
	}
	bf = *(*int32)(unsafe.Add(a, uint32(bV)+20))
	if bf != 0 {
		goto b4
	}
	fd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fd + 6932
	iB = m.G16
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = m.Env.PyErr_Format(m, iC, fd+55760, b+48)
	a = m.M
	n = d
	o = f
	p = b
	q = 516
	r = g
	s = h
	t = i
	u = e
	v = av
	goto a
b3:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fA = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fA {
		fB = bZ
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fA + 1
	iL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fB = iL
b5:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	Fn5499(m, d+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 2
	cl = b
	cm = fB
	goto V
aG:
	bz = 1
	cX = aA
	goto ae
b4:
	fe = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fe {
		Y = bf
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = fe + 1
	iE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+20))
	Y = iF
b6:
	iG = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	iH = m.G21
	if iG == iH {
		goto b7
	}
	Z = Y
	E = 0
	bg = -2147483647
	bh = hb
S:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = E
	iI = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iJ
	iK = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[99])))
	if ao == 0 {
		fr = Z
		fs = E
		goto b8
	}
	fj = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fj {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = fj + 1
b9:
	aP = m.Env.PyObject_Vectorcall(m, Z, bh, bg, ao)
	a = m.M
	if E == 0 {
		goto T
	}
	fk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fk {
		goto T
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fl
	if fl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	fm = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fm {
		goto aH
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fn
	if fn != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aH:
	fo = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fo {
		goto aI
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fp
	if fp != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aI:
	if aP != 0 {
		goto ca
	}
	fq = 0
	fr = fq
	fs = fq
b8:
	b1 = d
	b2 = f
	b3 = fr
	b4 = b
	b5 = 516
	b6 = g
	b7 = h
	b8 = i
	b9 = e
	ca = 0
	cb = fs
	goto C
cb:
	fV = e8
	fW = A
	fX = e7
	fY = 0
	goto Z
b0:
	aL = *(*int32)(unsafe.Add(a, uint32(W)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(W)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eZ {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = eZ + 1
cc:
	e0 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = e0 + 1
cd:
	bT = 3
	bU = b + 160
	e1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < e1 {
		X = aM
		bd = bU
		an = aL
		be = bT
		goto Q
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = e2
	if e2 != 0 {
		X = aM
		bd = bU
		an = aL
		be = bT
		goto Q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	X = aM
	bd = bU
	an = aL
	be = bT
	goto Q
b1:
	e8 = 0
	e9 = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if e9 < e8 {
		goto cb
	}
	fa = e9
	goto b2
b7:
	aN = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ff {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = ff + 1
ce:
	fg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fg {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = fg + 1
cf:
	bW = 2
	bX = b + 160
	fh = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fh {
		Z = aN
		E = aO
		bg = bW
		bh = bX
		goto S
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fi
	if fi != 0 {
		Z = aN
		E = aO
		bg = bW
		bh = bX
		goto S
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	Z = aN
	E = aO
	bg = bW
	bh = bX
	goto S
ca:
	ft = Fn5642(m, d, aP, b+172)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fu {
		goto aJ
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fv
	if fv != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aJ:
	if ft == 1 {
		goto cg
	}
	if ft != 0 {
		fI = d
		fJ = f
		fK = b
		fL = g
		fM = h
		fN = i
		fO = e
		goto ac
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+172))
	fy = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < fy {
		goto aK
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = fz
	if fz != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	goto aG
cg:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aA
	bi = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bi == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	fw = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fw {
		goto U
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fx
	if fx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 1
	ck = b
	goto W
aL:
	goto bc
aV:
	iR = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ap
	b0 = 0
	bk = m.Env.PyObject_VectorcallMethod(m, iS, b+160, int32(-2147483646), b0)
	a = m.M
	if bk == b0 {
		fH = b0
		goto aL
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fF {
		goto g
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fG
	if fG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	goto g
af:
	fE = 0
	iQ = m.Env.PyList_Append(m, ap, aQ)
	a = m.M
	if fE <= iQ {
		goto g
	}
	fH = fE
	goto aL
aR:
	iZ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(iZ)+84))
	if f0&67108864 == 0 {
		goto ch
	}
	i0 = Fn5636(m, aq, aa)
	a = m.M
	cj = i0
aM:
	if cj == 0 {
		aS = bn
		aT = aR
		goto f
	}
aN:
	f5 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = f6
	if f5 == f6 {
		goto y
	}
	bo = f5
	goto aS
ch:
	i1 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+84))
	if -1 < i2 {
		goto p
	}
	if -1 < f0 {
		goto p
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if i3&1073741824 == 0 {
		goto p
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if i4&64 == 0 {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aq)+172))
	if cg == 0 {
		goto ci
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	if f1 < 1 {
		aS = bn
		aT = aR
		goto f
	}
	f2 = f1
	ch = cg + 16
cj:
	i5 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if i5 == aa {
		goto aN
	}
	f3 = f2 + -1
	if f3 == 0 {
		aS = bn
		aT = aR
		goto f
	}
	f2 = f3
	ch = ch + 4
	goto cj
p:
	i7 = m.Env.PyErr_GivenExceptionMatches(m, aq, aa)
	a = m.M
	cj = i7
	goto aM
ci:
	ci = aq
ck:
	if ci == 0 {
		goto cl
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ci)+128))
	if f4 != aa {
		ci = f4
		goto ck
	}
	goto aN
cl:
	i6 = m.G18
	cj = base.B2i32(aa == i6)
	goto aM
}
func Fn6724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dU, b, aI, dV, aJ, aK, bj, aL, bk, aM, bl, aN, bm, dW, dX, bn int32
	var dY, bo, dZ, bp, aO, bq, d0, ac, br, aP, bs, d1, ad, bt, aQ, d2 int32
	var ae, d3, d4, d5, af, bu, bv, C, ag, bw, bx, ah, by, bz, bA, ai int32
	var bB, aR, aS, aT, aU, bC, d6, bD, d7, bE, aV, d8, aj, bF, aW, d9 int32
	var ak, bG, al, am, n, D, bH, h, bI, E, ea, bJ, bK, bL, eb, ec int32
	var ed, an, bM, bN, ao, bO, bP, ap, bQ, bR, bS, bT, aX, ee, ef, F int32
	var bU, bV, aY, d, aZ, bW, bX, bY, eg, G, a0, bZ, b0, eh, a1, b1 int32
	var J, i, j, a2, g, b2, ei, c, b3, b4, ej, ek, b5, b6, aq, b7 int32
	var el, b8, a3, b9, ca, K, em, en, eo, ep, cb, cc, cd, eq, er, es int32
	var ar, ce, a4, cf, a5, cg, ch, L, N, ci, cj, f, ck, cl, et, a6 int32
	var H, O, eu, ev, cm, cn, co, cp, cq, e, p, cr, cs, ct, cu, cv int32
	var ew, ex, k, cw, cx, a7, cy, cz, cA, cB, ey, a8, ez, P, cC, cD int32
	var eA, eB, eC, cE, o, eD, eE, a9, ba, cF, cG, cH, cI, cJ, Q, I int32
	var cK, l, cL, cM, cN, cO, as, eF, eG, eH, eI, cP, cQ, cR, cS, R int32
	var eJ, eK, q, eL, eM, bb, bc, cT, cU, cV, cW, S, cX, bd, cY, eN int32
	var eO, T, cZ, c0, U, c1, c2, c3, c4, at, c5, eP, eQ, c6, eR, eS int32
	var be, bf, bg, bh, c7, c8, eT, eU, c9, da, db, bi, t, u, dc, dd int32
	var de, df, dg, dh, di, dj, dk, eV, dl, dm, eW, eX, eY, dn, do, dp int32
	var r, v, w, x, y, dq, dr, V, z, au, av, aw, A, ax, ay, B int32
	var ds, dt, du, dv, dw, dx, dy, dz, az, aA, aB, aC, aD, dA, W, X int32
	var Y, Z, aa, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, s, aE, dL int32
	var dM, aF, dN, dO, aG, dP, dQ, aH, dR, dS, ab int32
	var dT, eZ, e0 int64
	_, _, _, _, _, _ = d5, ea, ed, ep, es, eY
	dU = m.G0
	b = dU - 160
	m.G0 = b
	dT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dT
	aI = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dV
	eZ = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e0
	if l3 == 0 {
		goto B
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aJ < 0 {
		goto h
	}
	if aJ == 0 {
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
		goto ai
	default:
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 7165
	ea = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ak
	}
	bJ = E + 7248
al:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bJ
	if l2 < 1 {
		goto am
	}
	bK = 4
an:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bK
	if l2 < 1 {
		goto ao
	}
	bL = E + 24961
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bL
	eb = m.G10
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_Format(m, ec, E+94797, b)
	a = m.M
d:
	an = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if an == 0 {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bM {
		goto i
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bN
	if bN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
i:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ao == 0 {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bO {
		goto j
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bP
	if bP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
j:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ap == 0 {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bQ {
		goto k
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bR
	if bR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
k:
	bS = m.G1
	Fn6578(m, bS+7141, 532, bS+2443)
	a = m.M
	ab = 0
e:
	m.G0 = b + 160
	return ab
b:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aE == 0 {
		goto l
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dL {
		goto l
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dM
	if dM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
l:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aF == 0 {
		goto m
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dN {
		goto m
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dO
	if dO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
m:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aG == 0 {
		goto n
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dP {
		goto n
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dQ
	if dQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
n:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aH == 0 {
		ab = s
		goto e
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dR {
		ab = s
		goto e
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dS
	if dS != 0 {
		ab = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	ab = s
	goto e
aq:
	bT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bT {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bT + 1
ar:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aX
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	F = m.Env.PyObject_VectorcallMethod(m, ef, b+112, int32(-2147483647), aX)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bU {
		goto G
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bV
	if bV != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	if F != 0 {
		goto as
	}
	aY = 0
	az = aY
	aA = aY
	aB = aX
	aC = 535
	aD = aY
o:
	dA = m.G1
	Fn6578(m, dA+7141, aC, dA+2443)
	a = m.M
	W = 0
	X = az
	Y = aA
	Z = aB
	aa = aD
at:
	dB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dB {
		goto H
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dC
	if dC != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	if Z == 0 {
		goto p
	}
	dD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dD {
		goto p
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dE
	if dE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
p:
	if X == 0 {
		goto q
	}
	dF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dF {
		goto q
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dG
	if dG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
q:
	if Y == 0 {
		goto r
	}
	dH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dH {
		goto r
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dI
	if dI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	if aa == 0 {
		s = W
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dJ {
		s = W
		goto b
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dK
	if dK != 0 {
		s = W
		goto b
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	s = W
	goto b
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bH = 0
	h = m.Env.PyList_New(m, bH)
	a = m.M
	if h != 0 {
		goto aq
	}
	bI = m.G1
	Fn6578(m, bI+7141, 534, bI+2443)
	a = m.M
	s = bH
	goto b
B:
	C = 0
	switch l2 + -1 {
	case 0:
		aR = C
		aS = C
		aT = C
		goto I
	case 1:
		bz = C
		bA = C
		goto J
	case 2:
		bx = C
		goto K
	case 3:
		goto au
	default:
		goto aj
	}
h:
	af = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if af == 0 {
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bu {
		goto d
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bv
	if bv != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto d
C:
	dW = m.G1
	dX = Fn6669(m, l3, l1+l2<<2, b+112, b+144, l2, aJ, dW+7165)
	a = m.M
	if dX < 0 {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bn != 0 {
		aO = bn
		goto av
	}
	dY = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < bo {
		goto aw
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bo + 1
aw:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bp
	aO = bp
av:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bq != 0 {
		aP = bq
		goto ax
	}
	d0 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[105])))
	br = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < br {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = br + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ac
	aP = ac
ax:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bs != 0 {
		aQ = bs
		goto az
	}
	d1 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[106])))
	bt = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bt {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bt + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ad
	aQ = ad
az:
	if l2 != 0 {
		al = aO
		am = aP
		n = aQ
		goto f
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if d2 != 0 {
		al = aO
		am = aP
		n = aQ
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae + 7165
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae + 95378
	d3 = m.G10
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, ae+94797, b+80)
	a = m.M
	goto h
D:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bm {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bm + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aN
	goto C
E:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bl {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bl + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aM
	goto D
F:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bk {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bk + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aL
	goto E
ai:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bj {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bj + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aK
	goto F
I:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bC {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bC + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aU
	if aR != 0 {
		aV = aR
		goto aG
	}
	d6 = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < bD {
		goto aH
	}
	d7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d7))) = bD + 1
aH:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bE
	aV = bE
aG:
	if aS != 0 {
		aW = aS
		goto aI
	}
	d8 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[105])))
	bF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bF {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bF + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aj
	aW = aj
aI:
	if aT != 0 {
		al = aV
		am = aW
		n = aT
		goto f
	}
	d9 = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[106])))
	bG = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bG {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bG + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ak
	al = aV
	am = aW
	n = ak
	goto f
J:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bB {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bB + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ai
	aR = ai
	aS = bz
	aT = bA
	goto I
K:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	by = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < by {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = by + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ah
	bz = ah
	bA = bx
	goto J
au:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bw {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bw + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ag
	bx = ag
	goto K
ak:
	bJ = E + 7675
	goto al
am:
	bK = 1
	goto an
ao:
	bL = E + 95378
	goto ap
as:
	d = m.Env.PySequence_List(m, F)
	a = m.M
	if d != 0 {
		goto aO
	}
	aZ = 0
	r = F
	v = aZ
	w = aZ
	x = 535
	y = aZ
c:
	dq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dq {
		goto L
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dr
	if dr != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	V = 0
	if d == V {
		az = v
		aA = w
		aB = V
		aC = x
		aD = y
		goto o
	}
	z = V
	au = d
	av = v
	aw = w
	A = V
	ax = x
	ay = y
	B = V
s:
	ds = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ds {
		goto M
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dt
	if dt != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	if B == 0 {
		goto t
	}
	du = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < du {
		goto t
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dv
	if dv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	if z == 0 {
		goto u
	}
	dw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dw {
		goto u
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dx
	if dx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	if A == 0 {
		goto v
	}
	dy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dy {
		goto v
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dz
	if dz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	az = av
	aA = aw
	aB = au
	aC = ax
	aD = ay
	goto o
aO:
	bW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bW {
		goto N
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bX
	if bX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
N:
	bY = 0
	eg = m.Env.PyList_Sort(m, d)
	a = m.M
	if !(bY <= eg) {
		G = 0
		z = G
		au = G
		av = G
		aw = G
		A = bY
		ax = 535
		ay = G
		B = G
		goto s
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		b0 = a0
		goto aP
	}
	bZ = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	b0 = bZ
aP:
	eh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= eh {
		goto aQ
	}
	a1 = 0
	be = b0
	bf = a1
	bg = a1
	bh = a1
aR:
	if 1073741823 < be {
		goto O
	}
	c7 = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c7
	if c7 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	c8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c8 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = c8 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	c9 = m.Env.PyObject_VectorcallMethod(m, eU, b+112, int32(-2147483646), int32(0))
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < da {
		goto P
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = db
	if db != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	if c9 == 0 {
		goto aT
	}
	W = c9
	X = bh
	Y = bf
	Z = d
	aa = bg
	goto at
Q:
	z = dn
	au = d
	av = i
	aw = j
	A = do
	ax = dp
	ay = g
	B = H
	goto s
R:
	dj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dj {
		goto S
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dk
	if dk != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	eV = Fn6689(m)
	a = m.M
	if eV != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = di
	dl = m.G1
	if H != 0 {
		goto aV
	}
	dm = 24961
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dl + dm
	eW = m.G24
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, dl+48057, b+64)
	a = m.M
aU:
	dn = 0
	do = 0
	dp = 536
	goto Q
T:
	z = dd
	au = d
	av = p
	aw = e
	A = de
	ax = df
	ay = dg
	B = dh
	goto s
a:
	dc = 0
	dd = dc
	de = t
	df = u
	dg = k
	dh = dc
	goto T
w:
	t = bi
	u = 538
	goto a
aQ:
	b1 = b + 116
	J = 0
	i = J
	j = J
	a2 = J
	g = J
	b2 = J
aX:
	ei = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = *(*int32)(unsafe.Add(a, uint32(ei+a2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b3 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b3 + 1
aY:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ej = m.G31
	if b4 == ej {
		goto aZ
	}
	ek = m.G30
	if b4 != ek {
		goto a0
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b5 != 2 {
		K = b5
		goto U
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < b7 {
		b8 = b6
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = b7 + 1
	el = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b8 = el
a1:
	a3 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if b9 <= 1073741823 {
		a5 = a3
		cg = b9
		ch = aq
		goto V
	}
	L = a3
	N = aq
W:
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		e = L
		p = N
		goto g
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cj
	if cj == 0 {
		co = c
		cp = L
		cq = N
		goto X
	}
	e = L
	p = N
g:
	if i == 0 {
		goto x
	}
	cr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cr {
		goto x
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cs
	if cs != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if j == 0 {
		goto y
	}
	ct = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ct {
		goto y
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cu
	if cu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cv + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	k = m.Env.PyObject_VectorcallMethod(m, ex, b+112, int32(-2147483645), int32(0))
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cw {
		goto Y
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cx
	if cx != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Y:
	a7 = 0
	if k != 0 {
		goto a3
	}
	cy = 0
	dd = cy
	de = a7
	df = 537
	dg = g
	dh = cy
	goto T
a4:
	eS = *(*int32)(unsafe.Add(a, uint32(d)))
	be = eS
	bf = e
	bg = k
	bh = p
	goto aR
X:
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	e = cp
	p = cq
	goto g
a0:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f != 0 {
		goto a5
	}
	r = c
	v = i
	w = j
	x = 536
	y = g
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(a5))) = cg + 1
	L = a5
	N = ch
	goto W
a6:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ce {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ce + 1
a7:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741824 <= cf {
		L = a4
		N = ar
		goto W
	}
	a5 = a4
	cg = cf
	ch = ar
	goto V
U:
	if K < 3 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	em = m.G1
	en = m.G24
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_Format(m, eo, em+94881, b+32)
	a = m.M
	r = c
	v = i
	w = j
	x = 536
	y = g
	goto c
aZ:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ca == 2 {
		goto a6
	}
	K = ca
	goto U
a8:
	cb = 536
	if K < 0 {
		r = c
		v = i
		w = j
		x = cb
		y = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	cc = m.G1
	if K == 1 {
		goto a9
	}
	cd = 24961
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cc + cd
	eq = m.G24
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_Format(m, er, cc+48057, b+48)
	a = m.M
	r = c
	v = i
	w = j
	x = cb
	y = g
	goto c
a9:
	cd = 95378
	goto ba
a5:
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		goto Z
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	if cl != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	et = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(et)+112))
	H = m.T0[a6].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if H == 0 {
		di = 0
		goto R
	}
	O = m.T0[a6].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if O == 0 {
		di = 1
		goto R
	}
	eu = m.T0[a6].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ev = Fn6684(m, eu, 2)
	a = m.M
	if !(0 <= ev) {
		dn = O
		do = f
		dp = 536
		goto Q
	}
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cm {
		e = O
		p = H
		goto g
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cn
	if cn != 0 {
		e = O
		p = H
		goto g
	}
	co = f
	cp = O
	cq = H
	goto X
a3:
	if g == 0 {
		goto z
	}
	cz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cz {
		goto z
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cA
	if cA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	cB = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[109])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[110])))
	ez = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, ey, a8, ez)
	a = m.M
	if P == 0 {
		goto bb
	}
	cC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cC {
		o = P
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cC + 1
	o = P
aa:
	eD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eE = m.G21
	if eD == eE {
		goto bc
	}
	cJ = -2147483647
	Q = o
	I = 0
	cK = b1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	l = Fn6570(m, Q, cK, cJ)
	a = m.M
	if I == 0 {
		goto A
	}
	cL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cL {
		goto A
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cM
	if cM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
A:
	cN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cN {
		goto ab
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cO
	if cO != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ab:
	as = 0
	if l == as {
		bi = as
		goto w
	}
	eF = m.G12
	if l == eF {
		goto ac
	}
	eG = m.G11
	if l == eG {
		goto ac
	}
	eH = m.G5
	if l != eH {
		goto be
	}
ac:
	eI = m.G12
	cQ = base.B2i32(l == eI)
bf:
	cR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cR {
		goto ad
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cS
	if cS != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ad:
	if cQ == 0 {
		goto bg
	}
	R = 539
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[111])))
	q = Fn6568(m, eK)
	a = m.M
	if q == 0 {
		t = as
		u = R
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eM = m.G21
	if eL == eM {
		goto bh
	}
	S = q
	cX = -2147483647
	bd = 0
	cY = b1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bd
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eO
	T = Fn6570(m, S, cY, cX)
	a = m.M
	Fn6552(m, bd)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cZ {
		goto ae
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c0
	if c0 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ae:
	U = 0
	if T == U {
		t = U
		u = R
		goto a
	}
	c1 = 0
	Fn6609(m, T, c1, c1)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c2 {
		t = U
		u = R
		goto a
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c3
	if c3 != 0 {
		t = U
		u = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	t = U
	u = R
	goto a
bb:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto bj
	}
	eA = m.G15
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_GivenExceptionMatches(m, cD, eB)
	a = m.M
	if eC == 0 {
		bi = a7
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	cE = Fn6571(m, a8)
	a = m.M
	if cE == 0 {
		bi = a7
		goto w
	}
	o = cE
	goto aa
bc:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cF {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cF + 1
bk:
	cG = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cG {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cG + 1
bl:
	cH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cH {
		goto af
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cI
	if cI != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
af:
	cJ = 2
	Q = a9
	I = ba
	cK = b + 112
	goto bd
be:
	cP = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= cP {
		cQ = cP
		goto bf
	}
	r = l
	v = p
	w = e
	x = 538
	y = k
	goto c
bg:
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	at = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if c4 <= at {
		goto ag
	}
	if at <= c4>>1 {
		goto ag
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c5 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = c5 + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = at + 1
	eP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(eP+at<<2))) = k
bn:
	c6 = b2 + 1
	eR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c6 < eR {
		i = p
		j = e
		a2 = a2 + 4
		g = k
		b2 = c6
		goto aX
	}
	goto a4
bh:
	bb = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cT {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cT + 1
bo:
	cU = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cU {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cU + 1
bp:
	cV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cV {
		goto ah
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cW
	if cW != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ah:
	S = bb
	cX = 2
	bd = bc
	cY = b + 112
	goto bi
ag:
	eQ = m.Env.PyList_Append(m, h, k)
	a = m.M
	if eQ != -1 {
		goto bn
	}
	t = as
	u = 540
	goto a
aT:
	az = bh
	aA = bf
	aB = d
	aC = 541
	aD = bg
	goto o
aV:
	dm = 95378
	goto aW
}
func Fn8455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bv, gC, b, cg, bw, bx, ch, by, ci, bz, cj, gD, gE, ck, gF, cl int32
	var gG, cm, aU, gH, bA, gI, aV, cn, bB, bC, co, bD, cp, gJ, cq, gK int32
	var cr, am, gL, cs, ct, gM, gN, gO, E, cu, aW, gP, c, cv, gQ, cw int32
	var cx, an, gR, gS, cy, cz, cA, cB, cC, F, cD, gT, gU, f, cE, cF int32
	var bE, bF, cG, cH, gV, gW, cI, cJ, aX, cK, gX, cL, bG, cM, cN, ao int32
	var gY, gZ, g0, g1, bH, cO, bI, cP, cQ, g2, g3, g4, bJ, aY, cR, bK int32
	var cS, cT, cU, bL, ap, aq, cV, cW, h, aZ, cX, cY, g5, bM, J, ar int32
	var g6, g7, cZ, c0, c1, c2, c3, as, e, c4, g8, bN, g9, at, c5, c6 int32
	var ha, hb, hc, c7, G, hd, he, bO, bP, c8, c9, da, db, dc, au, aa int32
	var dd, hf, R, de, df, dg, dh, hg, di, hh, dj, hi, hj, dk, dl, dm int32
	var dn, do, dp, hk, hl, dq, g, dr, ds, dt, hm, hn, du, dv, a0, dw int32
	var ho, dx, bQ, dy, dz, av, hp, hq, hr, hs, bR, dA, dB, dC, dD, ht int32
	var hu, hv, dE, a1, dF, bS, dG, dH, bT, dI, aw, ax, dJ, dK, i, bU int32
	var dL, dM, hw, bV, K, ay, hx, hy, dN, dO, dP, dQ, dR, t, v, hz int32
	var dS, hA, dT, hB, hC, dU, dV, dW, dX, hD, dY, hE, dZ, hF, hG, d0 int32
	var d1, d2, d3, d4, hH, d5, hI, d6, hJ, hK, j, hL, hM, d7, d8, d9 int32
	var bW, hN, bX, a2, ea, d, hO, eb, hP, ec, hQ, hR, k, hS, hT, ed int32
	var ee, ef, eg, hU, a3, bY, eh, L, a4, H, ei, ej, hV, hW, ek, hX int32
	var a5, bZ, el, em, en, eo, ep, az, eq, b0, b1, b2, hY, hZ, b3, er int32
	var a6, h0, h1, b4, b5, es, et, h2, h3, h4, h5, eu, ev, h6, b6, h7 int32
	var ew, h8, h9, ia, ib, ab, ic, id, aA, ex, ey, b7, ez, eA, ie, ig int32
	var u, ih, eB, ii, eC, ij, ik, l, eD, il, im, eE, eF, eG, in, a7 int32
	var b8, eH, N, aB, eI, eJ, io, ip, b9, ca, eK, eL, eM, eN, aC, cb int32
	var eO, eP, S, eQ, eR, eS, eT, iq, eU, ir, eV, is, it, eW, eX, eY int32
	var eZ, iu, e0, iv, e1, iw, ix, I, iy, e2, iz, e3, iA, iB, T, e4 int32
	var e5, iC, iD, ac, e6, e7, e8, e9, fa, fb, fc, fd, iE, a8, iF, fe int32
	var iG, iH, O, iI, ff, iJ, fg, iK, iL, fh, fi, fj, fk, iM, fl, iN int32
	var iO, P, iP, fm, iQ, fn, iR, iS, U, fo, fp, fq, fr, fs, ft, aD int32
	var iT, iU, iV, iW, V, iX, fu, iY, fv, iZ, i0, fw, fx, fy, fz, fA int32
	var fB, fC, fD, n, o, p, q, r, s, a9, ba, bb, bc, bd, be, bf int32
	var fE, fF, fG, fH, fI, fJ, fK, fL, fM, i1, fN, w, x, fO, fP, fQ int32
	var fR, cc, fS, i2, fT, fU, fV, fW, fX, fY, fZ, i3, i4, i5, bg, bh int32
	var bi, bj, aE, aF, aG, aH, aI, f0, f1, bk, f2, f3, f4, f5, f6, f7 int32
	var f8, ad, ae, af, ag, ah, ai, y, z, A, B, C, D, f9, ga, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, gb, gc, W, bl, bm, bn, gd int32
	var ge, cd, ce, gf, gg, cf, aj, ak, al, gh, gi, X, Y, gj, gk, Q int32
	var Z, gl, gm, bo, gn, gp, bp, gq, gr, bq, gs, gt, gu, br, i6, i7 int32
	var i8, bs, gv, gw, bt, gx, gy, bu, gz, gA, gB, aT int32
	var i9, ja int64
	_, _, _, _, _, _, _, _, _ = gL, gO, gR, g1, g4, hs, hv, i5, i8
	bv = 0
	gC = m.G0
	b = gC - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	cg = m.G1
	i9 = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ja
	if l3 == bv {
		goto H
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bw < 0 {
		goto o
	}
	if bw == 0 {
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
		goto aN
	default:
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = am + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am + 24961
	gL = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aP
	}
	cs = am + 7248
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cs
	if l2 < 2 {
		goto aR
	}
	ct = 3
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ct
	gM = m.G10
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = m.Env.PyErr_Format(m, gN, am+94797, b)
	a = m.M
f:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bt == 0 {
		goto p
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gx {
		goto p
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gy
	if gy != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
p:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bu == 0 {
		goto q
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gz {
		goto q
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gA
	if gA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
q:
	gB = m.G1
	Fn8063(m, gB+73039, 1499, gB+1558)
	a = m.M
	aT = 0
g:
	m.G0 = b + 176
	return aT
o:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bs == 0 {
		goto f
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gv {
		goto f
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gw
	if gw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = gu
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2
	br = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = br + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = br + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = br + 24961
	i6 = m.G10
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = m.Env.PyErr_Format(m, i7, br+94797, b+112)
	a = m.M
	goto o
e:
	cu = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[115])))
	gP = *(*int32)(unsafe.Add(a, uint32(b)+164))
	c = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[116])))
	if cv < 1 {
		goto M
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	if gQ != 12 {
		goto M
	}
	cw = m.G1
	cx = cv + -1
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[116]))) = cx
	an = *(*int32)(unsafe.Add(a, uint32(cw+897540+cx<<2)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(an))) = 0
	gR = m.Env.PyObject_Init(m, an, aW)
	a = m.M
	m.Env.PyObject_GC_Track(m, an)
	a = m.M
	F = an
aT:
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cD + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gP
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	f = m.Env.PyObject_VectorcallMethod(m, gU, b+144, int32(-2147483646), int32(0))
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cE {
		goto N
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cF
	if cF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if f != 0 {
		goto aV
	}
	bE = 1534
	bF = F
O:
	cG = m.G1
	Fn8063(m, cG+73039, bE, cG+1558)
	a = m.M
	Q = 0
	Z = bF
h:
	gl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gl {
		goto P
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gm
	if gm != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
P:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bo == 0 {
		goto r
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gn {
		goto r
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gp
	if gp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
r:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bp == 0 {
		goto s
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gq {
		goto s
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gr
	if gr != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
s:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bq == 0 {
		aT = Q
		goto g
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gs {
		aT = Q
		goto g
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gt
	if gt != 0 {
		aT = Q
		goto g
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	aT = Q
	goto g
H:
	switch l2 + -2 {
	case 0:
		bB = bv
		goto Q
	case 1:
		goto aW
	default:
		goto aO
	}
I:
	gD = m.G1
	gE = Fn8248(m, l3, l1+l2<<2, b+144, b+160, l2, bw, gD+74495)
	a = m.M
	if gE < 0 {
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ck != 0 {
		aU = ck
		goto aX
	}
	gF = m.G12
	cl = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < cl {
		goto aY
	}
	gG = m.G12
	*(*int32)(unsafe.Add(a, uint32(gG))) = cl + 1
aY:
	cm = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cm
	aU = cm
aX:
	if 1 < uint32(l2) {
		E = aU
		goto e
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b+160+l2<<2)))
	if gH == 0 {
		gu = l2
		goto L
	}
	bA = l2 + 1
	if bA == 2 {
		E = aU
		goto e
	}
	gI = *(*int32)(unsafe.Add(a, uint32(b+160+bA<<2)))
	if gI == 0 {
		gu = bA
		goto L
	}
	E = aU
	goto e
J:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cj {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cj + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bz
	goto I
K:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ci {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ci + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = by
	goto J
aN:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ch {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ch + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bx
	goto K
Q:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	co = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < co {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = co + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cp {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cp + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bD
	if bB != 0 {
		E = bB
		goto e
	}
	gJ = m.G12
	cq = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < cq {
		goto a4
	}
	gK = m.G12
	*(*int32)(unsafe.Add(a, uint32(gK))) = cq + 1
a4:
	cr = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cr
	E = cr
	goto e
aW:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cn {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cn + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aV
	bB = aV
	goto Q
aP:
	cs = am + 7675
	goto aQ
aR:
	ct = 2
	goto aS
aV:
	cH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gV = m.G31
	if cH == gV {
		goto a6
	}
	gW = m.G30
	if cH != gW {
		goto a7
	}
	cI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cI != 2 {
		ao = cI
		goto R
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cK {
		cL = cJ
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cK + 1
	gX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cL = gX
a8:
	bG = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(bG)))
	if cM <= 1073741823 {
		cT = cM
		cU = aX
		bL = bG
		goto S
	}
	ap = aX
	aq = bG
T:
	cV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cV {
		as = ap
		e = aq
		goto i
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cW
	if cW == 0 {
		c1 = f
		c2 = ap
		c3 = aq
		goto U
	}
	as = ap
	e = aq
i:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = as
	c4 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[119])))
	bN = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[120])))
	g9 = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, g8, bN, g9)
	a = m.M
	if at == 0 {
		goto a9
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c5 {
		G = at
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = c5 + 1
	G = at
V:
	hd = *(*int32)(unsafe.Add(a, uint32(G)+4))
	he = m.G21
	if hd == he {
		goto ba
	}
	dc = b + 148
	au = G
	aa = 0
	dd = -2147483647
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aa
	hf = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hf
	R = Fn8056(m, au, dc, dd)
	a = m.M
	if aa == 0 {
		goto t
	}
	de = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < de {
		goto t
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = df
	if df != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
t:
	dg = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dg {
		goto W
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dh
	if dh != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
W:
	if R == 0 {
		goto u
	}
	hg = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[121])))
	hh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(hh)+76))
	if dj == 0 {
		goto bc
	}
	hi = m.T0[dj].(func(*base.Module, int32, int32, int32) int32)(m, c, di, R)
	a = m.M
	dk = hi
bd:
	dl = 0
	if dl <= dk {
		goto be
	}
	dm = 0
	n = R
	o = dm
	p = dm
	q = dl
	r = e
	s = 1536
a:
	a9 = n
	ba = o
	bb = 0
	bc = p
	bd = q
	be = r
	bf = s
bf:
	fE = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fE {
		ad = ba
		ae = bb
		af = bc
		ag = bd
		ah = be
		ai = bf
		goto j
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fF
	if fF == 0 {
		f2 = a9
		f3 = ba
		f4 = bb
		f5 = bc
		f6 = bd
		f7 = be
		f8 = bf
		goto X
	}
	ad = ba
	ae = bb
	af = bc
	ag = bd
	ah = be
	ai = bf
j:
	if af == 0 {
		aJ = ad
		aK = ae
		aL = ag
		aM = ah
		aN = ai
		goto v
	}
	y = ad
	z = ae
	A = af
	B = ag
	C = ah
	D = ai
c:
	f9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < f9 {
		aJ = y
		aK = z
		aL = B
		aM = C
		aN = D
		goto v
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ga
	if ga != 0 {
		aJ = y
		aK = z
		aL = B
		aM = C
		aN = D
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	aJ = y
	aK = z
	aL = B
	aM = C
	aN = D
v:
	if aK == 0 {
		W = aJ
		bl = aL
		bm = aM
		bn = aN
		goto w
	}
	aO = aJ
	aP = aK
	aQ = aL
	aR = aM
	aS = aN
Y:
	gb = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gb {
		W = aO
		bl = aQ
		bm = aR
		bn = aS
		goto w
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gc
	if gc != 0 {
		W = aO
		bl = aQ
		bm = aR
		bn = aS
		goto w
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	W = aO
	bl = aQ
	bm = aR
	bn = aS
w:
	if W == 0 {
		goto x
	}
	gd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gd {
		goto x
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ge
	if ge != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
x:
	cd = bl
	ce = bm
	gf = bn
bg:
	gg = m.G1
	Fn8063(m, gg+73039, gf, gg+1558)
	a = m.M
	cf = 0
	if ce == cf {
		X = cf
		Y = cd
		goto y
	}
	aj = cf
	ak = cd
	al = ce
z:
	gh = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gh {
		X = aj
		Y = ak
		goto y
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gi
	if gi != 0 {
		X = aj
		Y = ak
		goto y
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	X = aj
	Y = ak
y:
	if Y == 0 {
		Q = X
		Z = F
		goto h
	}
	gj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gj {
		Q = X
		Z = F
		goto h
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gk
	if gk != 0 {
		Q = X
		Z = F
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	Q = X
	Z = F
	goto h
M:
	gS = *(*int32)(unsafe.Add(a, uint32(aW)+152))
	cy = m.T0[gS].(func(*base.Module, int32, int32) int32)(m, aW, 0)
	a = m.M
	if cy != 0 {
		F = cy
		goto aT
	}
	cz = 1499
	cA = m.G5
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < cB {
		bE = cz
		bF = cA
		goto O
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = cB + 1
	bE = cz
	bF = cC
	goto O
X:
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
	ad = f3
	ae = f4
	af = f5
	ag = f6
	ah = f7
	ai = f8
	goto j
A:
	f0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if f0 <= 1073741823 {
		goto bh
	}
	ad = 0
	ae = aF
	af = aG
	ag = 0
	ah = aH
	ai = aI
	goto j
B:
	bj = 0
	if bg == bj {
		cd = bj
		ce = bh
		gf = bi
		goto bg
	}
	aE = bg
	aF = bj
	aG = bj
	aH = bh
	aI = bi
	goto A
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fT
	fY = m.G1
	if fV != 0 {
		goto bi
	}
	fZ = 95378
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fY + fZ
	i3 = m.G24
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = m.Env.PyErr_Format(m, i4, fY+48057, b+64)
	a = m.M
	bg = fU
	bh = fW
	bi = fX
	goto B
aa:
	fQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fQ {
		goto ab
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fR
	if fR != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	cc = 0
	fS = 1534
	i2 = Fn8323(m)
	a = m.M
	if i2 == cc {
		goto bk
	}
	bg = J
	bh = cc
	bi = fS
	goto B
b:
	fO = m.G1
	Fn8063(m, fO+73039, w, fO+1558)
	a = m.M
	aj = 0
	ak = x
	al = e
	goto z
ac:
	w = fN
	x = 0
	goto b
u:
	fN = 1536
	goto ac
ad:
	fK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fK {
		goto ae
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fL
	if fL != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ae:
	fM = 1537
	i1 = Fn8323(m)
	a = m.M
	if i1 == 0 {
		goto bl
	}
	bg = K
	bh = e
	bi = fM
	goto B
af:
	aE = fI
	aF = fG
	aG = fH
	aH = e
	aI = 1537
	goto A
ag:
	w = 1543
	x = d
	goto b
U:
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	as = c2
	e = c3
	goto i
bm:
	cX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cX {
		goto ah
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cY
	if cY != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ah:
	g5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(g5)+112))
	J = m.T0[bM].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if J != 0 {
		goto bn
	}
	fP = 0
	goto aa
ai:
	aZ = 0
	n = f
	o = aZ
	p = aZ
	q = aZ
	r = aZ
	s = 1534
	goto a
a7:
	h = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if h != 0 {
		goto bm
	}
	goto ai
S:
	*(*int32)(unsafe.Add(a, uint32(bL))) = cT + 1
	ap = cU
	aq = bL
	goto T
bo:
	aY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cR {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cR + 1
bp:
	bK = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cS = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741824 <= cS {
		ap = aY
		aq = bK
		goto T
	}
	cT = cS
	cU = aY
	bL = bK
	goto S
R:
	if ao < 3 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	gY = m.G1
	gZ = m.G24
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_Format(m, g0, gY+94881, b+80)
	a = m.M
	goto ai
a6:
	cN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cN == 2 {
		goto bo
	}
	ao = cN
	goto R
bq:
	bH = 0
	cO = 1534
	if !(bH <= ao) {
		bI = 0
		n = f
		o = bI
		p = bI
		q = bI
		r = bH
		s = cO
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	cP = m.G1
	if ao == 1 {
		goto br
	}
	cQ = 24961
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cP + cQ
	g2 = m.G24
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, cP+48057, b+96)
	a = m.M
	bJ = 0
	n = f
	o = bJ
	p = bJ
	q = bJ
	r = bH
	s = cO
	goto a
br:
	cQ = 95378
	goto bs
bn:
	ar = m.T0[bM].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if ar == 0 {
		fP = 1
		goto aa
	}
	g6 = m.T0[bM].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	g7 = Fn8324(m, g6, 2)
	a = m.M
	if !(0 <= g7) {
		aE = J
		aF = h
		aG = ar
		aH = 0
		aI = 1534
		goto A
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cZ {
		as = J
		e = ar
		goto i
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c0
	if c0 != 0 {
		as = J
		e = ar
		goto i
	}
	c1 = h
	c2 = J
	c3 = ar
	goto U
a9:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto bt
	}
	ha = m.G15
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_GivenExceptionMatches(m, c6, hb)
	a = m.M
	if hc == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bt:
	c7 = Fn8070(m, bN)
	a = m.M
	if c7 == 0 {
		goto u
	}
	G = c7
	goto V
ba:
	bO = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(G)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < c8 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = c8 + 1
bu:
	c9 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < c9 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = c9 + 1
bv:
	da = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < da {
		goto aj
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = db
	if db != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aj:
	dc = b + 144
	au = bO
	aa = bP
	dd = 2
	goto bb
bc:
	hj = m.Env.PyObject_SetAttr(m, c, di, R)
	a = m.M
	dk = hj
	goto bd
be:
	dn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dn {
		goto ak
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = do
	if do != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ak:
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dp {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dp + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	dq = 0
	g = m.Env.PyObject_VectorcallMethod(m, hl, b+144, int32(-2147483646), dq)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dr {
		goto al
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ds
	if ds != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	if g == 0 {
		w = 1537
		x = dq
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hm = m.G31
	if dt == hm {
		goto bx
	}
	hn = m.G30
	if dt != hn {
		goto by
	}
	du = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if du != 2 {
		av = du
		goto am
	}
	dv = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dw {
		dx = dv
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dw + 1
	ho = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dx = ho
bz:
	bQ = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if dy <= 1073741823 {
		dH = dy
		bT = bQ
		dI = a0
		goto an
	}
	aw = bQ
	ax = a0
ao:
	dJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dJ {
		t = aw
		v = ax
		goto k
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dK
	if dK == 0 {
		dP = g
		dQ = aw
		dR = ax
		goto ap
	}
	t = aw
	v = ax
k:
	hz = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[123])))
	hA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(hA)+76))
	if dT == 0 {
		goto bA
	}
	hB = m.T0[dT].(func(*base.Module, int32, int32, int32) int32)(m, c, dS, v)
	a = m.M
	dU = hB
bB:
	dV = 0
	if dU < dV {
		fG = dV
		fH = t
		fI = v
		goto af
	}
	dW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dW {
		goto aq
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dX
	if dX != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aq:
	hD = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[124])))
	hE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(hE)+76))
	if dZ == 0 {
		goto bC
	}
	hF = m.T0[dZ].(func(*base.Module, int32, int32, int32) int32)(m, c, dY, t)
	a = m.M
	d0 = hF
bD:
	d1 = 0
	if d1 <= d0 {
		goto bE
	}
	d2 = 0
	y = d2
	z = d2
	A = t
	B = d1
	C = e
	D = 1537
	goto c
ap:
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
	t = dQ
	v = dR
	goto k
bF:
	dL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dL {
		goto ar
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dM
	if dM != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ar:
	hw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(hw)+112))
	K = m.T0[bV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if K != 0 {
		goto bG
	}
	fJ = 0
	goto ad
as:
	bU = 0
	n = g
	o = bU
	p = bU
	q = bU
	r = e
	s = 1537
	goto a
by:
	i = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if i != 0 {
		goto bF
	}
	goto as
an:
	*(*int32)(unsafe.Add(a, uint32(bT))) = dH + 1
	aw = bT
	ax = dI
	goto ao
bH:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dF {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dF + 1
bI:
	bS = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dG = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741824 <= dG {
		aw = bS
		ax = a1
		goto ao
	}
	dH = dG
	bT = bS
	dI = a1
	goto an
am:
	if av < 3 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	hp = m.G1
	hq = m.G24
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_Format(m, hr, hp+94881, b+32)
	a = m.M
	goto as
bx:
	dz = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dz == 2 {
		goto bH
	}
	av = dz
	goto am
bJ:
	bR = 0
	dA = 1537
	if !(bR <= av) {
		dB = 0
		n = g
		o = dB
		p = dB
		q = bR
		r = e
		s = dA
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	dC = m.G1
	if av == 1 {
		goto bK
	}
	dD = 24961
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dC + dD
	ht = m.G24
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_Format(m, hu, dC+48057, b+48)
	a = m.M
	dE = 0
	n = g
	o = dE
	p = dE
	q = bR
	r = e
	s = dA
	goto a
bK:
	dD = 95378
	goto bL
bG:
	ay = m.T0[bV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ay == 0 {
		fJ = 1
		goto ad
	}
	hx = m.T0[bV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	hy = Fn8324(m, hx, 2)
	a = m.M
	if hy < 0 {
		fG = i
		fH = ay
		fI = K
		goto af
	}
	dN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dN {
		t = ay
		v = K
		goto k
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dO
	if dO != 0 {
		t = ay
		v = K
		goto k
	}
	dP = i
	dQ = ay
	dR = K
	goto ap
bA:
	hC = m.Env.PyObject_SetAttr(m, c, dS, v)
	a = m.M
	dU = hC
	goto bB
bC:
	hG = m.Env.PyObject_SetAttr(m, c, dY, t)
	a = m.M
	d0 = hG
	goto bD
bE:
	d3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d3 {
		goto at
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d4
	if d4 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
at:
	hH = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[121])))
	hI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if d6 == 0 {
		goto bM
	}
	hJ = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, c, d5)
	a = m.M
	j = hJ
bN:
	if j != 0 {
		goto bO
	}
	fN = 1538
	goto ac
bM:
	hK = m.Env.PyObject_GetAttr(m, c, d5)
	a = m.M
	j = hK
	goto bN
bO:
	hL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hM = m.G34
	if hL != hM {
		goto bP
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if d7 <= 1073741823 {
		goto bQ
	}
	d = j
C:
	hO = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[123])))
	hP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(hP)+72))
	if ec == 0 {
		goto bR
	}
	hQ = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, c, eb)
	a = m.M
	k = hQ
bS:
	if k != 0 {
		goto bT
	}
	w = 1539
	x = d
	goto b
au:
	if 1073741823 < bX {
		d = a2
		goto C
	}
	ea = bX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ea
	if ea != 0 {
		d = a2
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	d = a2
	goto C
bP:
	d9 = m.Env.PyNumber_Long(m, j)
	a = m.M
	if d9 != 0 {
		goto bU
	}
	bW = 0
	n = j
	o = bW
	p = bW
	q = bW
	r = e
	s = 1538
	goto a
bQ:
	d8 = d7 + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = d8
	bX = d8
	a2 = j
	goto au
bU:
	hN = *(*int32)(unsafe.Add(a, uint32(j)))
	bX = hN
	a2 = d9
	goto au
bR:
	hR = m.Env.PyObject_GetAttr(m, c, eb)
	a = m.M
	k = hR
	goto bS
bT:
	hS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hT = m.G34
	if hS != hT {
		goto bV
	}
	ed = *(*int32)(unsafe.Add(a, uint32(k)))
	if ed <= 1073741823 {
		goto bW
	}
	L = k
D:
	a4 = 0
	H = Fn8456(m, d, L)
	a = m.M
	if H != 0 {
		goto bX
	}
	n = L
	o = 0
	p = a4
	q = d
	r = e
	s = 1539
	goto a
av:
	if 1073741823 < bY {
		L = a3
		goto D
	}
	eh = bY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eh
	if eh != 0 {
		L = a3
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	L = a3
	goto D
bV:
	ef = m.Env.PyNumber_Long(m, k)
	a = m.M
	if ef != 0 {
		goto bY
	}
	eg = 0
	y = eg
	z = eg
	A = k
	B = d
	C = e
	D = 1539
	goto c
bW:
	ee = ed + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ee
	a3 = k
	bY = ee
	goto av
bY:
	hU = *(*int32)(unsafe.Add(a, uint32(k)))
	a3 = ef
	bY = hU
	goto av
bX:
	ei = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ei {
		goto aw
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ej
	if ej != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aw:
	hV = m.G5
	if H != hV {
		goto bZ
	}
	hW = m.G5
	if d == hW {
		goto E
	}
	b5 = 1
ax:
	es = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < es {
		goto ay
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = et
	if et != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ay:
	if b5 == 0 {
		goto l
	}
	h2 = m.G12
	if E == h2 {
		goto az
	}
	h3 = m.G11
	if E == h3 {
		goto az
	}
	h4 = m.G5
	if E != h4 {
		goto b0
	}
az:
	h5 = m.G12
	ev = base.B2i32(E == h5)
b1:
	if ev == 0 {
		goto b2
	}
	h6 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[125])))
	h7 = m.G5
	if b6 == h7 {
		goto b3
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(ew)+84))
	h9 = m.G20
	if ew == h9 {
		goto aA
	}
	if h8&268435456 == 0 {
		goto aA
	}
b3:
	ia = m.Env.PyNumber_Remainder(m, b6, c)
	a = m.M
	ab = ia
b4:
	if ab == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ab
	ic = m.G24
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	aA = Fn8056(m, id, b+148, -2147483647)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ex {
		goto aB
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ey
	if ey != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aB:
	if aA == 0 {
		goto m
	}
	b7 = 0
	Fn8097(m, aA, b7, b7, b7)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ez {
		goto m
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eA
	if eA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
m:
	w = 1541
	x = d
	goto b
F:
	b5 = base.B2i32(b4 != 0)
	goto ax
b5:
	h0 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b4 = h0 - h1
	goto F
n:
	b5 = a6
	goto ax
E:
	a6 = 0
	goto n
bZ:
	ek = 1
	hX = m.G5
	if d == hX {
		a6 = ek
		goto n
	}
	if H == d {
		goto E
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a5 != bZ {
		goto b6
	}
	az = int32(uint32(a5) >> 3)
b7:
	if az == 0 {
		goto E
	}
	if az == 1 {
		goto b5
	}
	eq = az<<2 + 8
	b0 = H + eq
	b1 = d + eq
	b2 = az
b8:
	hY = *(*int32)(unsafe.Add(a, uint32(b0)))
	hZ = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = hY - hZ
	if uint32(b2) < 2 {
		b4 = b3
		goto F
	}
	er = -4
	if b3 == 0 {
		b0 = b0 + er
		b1 = b1 + er
		b2 = b2 + -1
		goto b8
	}
	b4 = b3
	goto F
b6:
	el = 3
	em = a5 & el
	if em != bZ&el {
		a6 = ek
		goto n
	}
	en = 1
	eo = 3
	ep = int32(uint32(a5) >> (uint(eo) % 32))
	if base.B2i32(ep-int32(uint32(bZ)>>(uint(eo)%32)) != 0)&base.B2i32(em != en) != 0 {
		a6 = en
		goto n
	}
	az = ep
	goto b7
l:
	iu = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[124])))
	iv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(iv)+72))
	if e1 == 0 {
		goto b9
	}
	iw = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, c, e0)
	a = m.M
	I = iw
ca:
	if I != 0 {
		goto cb
	}
	w = 1546
	x = d
	goto b
b0:
	eu = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if 0 <= eu {
		ev = eu
		goto b1
	}
	w = 1540
	x = d
	goto b
b2:
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[120])))
	u = Fn8058(m, ig)
	a = m.M
	if u == 0 {
		goto ag
	}
	ih = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[123])))
	ii = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(ii)+72))
	if eC == 0 {
		goto cc
	}
	ij = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, c, eB)
	a = m.M
	l = ij
cd:
	eD = 1544
	if l != 0 {
		goto ce
	}
	n = u
	o = 0
	p = a4
	q = d
	r = e
	s = eD
	goto a
aA:
	ib = m.Env.PyUnicode_Format(m, b6, c)
	a = m.M
	ab = ib
	goto b4
cc:
	ik = m.Env.PyObject_GetAttr(m, c, eB)
	a = m.M
	l = ik
	goto cd
ce:
	il = *(*int32)(unsafe.Add(a, uint32(l)+4))
	im = m.G34
	if il != im {
		goto cf
	}
	eE = *(*int32)(unsafe.Add(a, uint32(l)))
	if eE <= 1073741823 {
		goto cg
	}
	N = l
G:
	aB = Fn8456(m, d, N)
	a = m.M
	if aB != 0 {
		goto ch
	}
	n = u
	o = N
	p = a4
	q = d
	r = e
	s = 1543
	goto a
aC:
	if 1073741823 < b8 {
		N = a7
		goto G
	}
	eH = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eH
	if eH != 0 {
		N = a7
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	N = a7
	goto G
cf:
	eG = m.Env.PyNumber_Long(m, l)
	a = m.M
	if eG != 0 {
		goto ci
	}
	a9 = u
	ba = 0
	bb = l
	bc = a4
	bd = d
	be = e
	bf = eD
	goto bf
cg:
	eF = eE + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = eF
	a7 = l
	b8 = eF
	goto aC
ci:
	in = *(*int32)(unsafe.Add(a, uint32(l)))
	a7 = eG
	b8 = in
	goto aC
ch:
	eI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eI {
		goto aD
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eJ
	if eJ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aD:
	io = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ip = m.G21
	if io == ip {
		goto cj
	}
	aC = u
	cb = 0
	eO = b + 148
	eP = -2147483647
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aB
	S = Fn8056(m, aC, eO, eP)
	a = m.M
	Fn8022(m, cb)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eQ {
		goto aE
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eR
	if eR != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aE:
	eS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eS {
		goto aF
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eT
	if eT != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aF:
	if S == 0 {
		goto ag
	}
	iq = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[121])))
	ir = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(ir)+76))
	if eV == 0 {
		goto cl
	}
	is = m.T0[eV].(func(*base.Module, int32, int32, int32) int32)(m, c, eU, S)
	a = m.M
	eW = is
cm:
	eX = 0
	if eX <= eW {
		goto cn
	}
	y = eX
	z = 0
	A = S
	B = d
	C = e
	D = 1543
	goto c
cj:
	b9 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < eK {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = eK + 1
co:
	eL = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < eL {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = eL + 1
cp:
	eM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eM {
		goto aG
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eN
	if eN != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aG:
	aC = b9
	cb = ca
	eO = b + 144
	eP = 2
	goto ck
cl:
	it = m.Env.PyObject_SetAttr(m, c, eU, S)
	a = m.M
	eW = it
	goto cm
cn:
	eY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eY {
		goto l
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eZ
	if eZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto l
b9:
	ix = m.Env.PyObject_GetAttr(m, c, e0)
	a = m.M
	I = ix
	goto ca
cb:
	iy = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[126])))
	iz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(iz)+72))
	if e3 == 0 {
		goto cq
	}
	iA = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, c, e2)
	a = m.M
	T = iA
cr:
	if T != 0 {
		goto cs
	}
	e4 = 0
	y = e4
	z = e4
	A = I
	B = d
	C = e
	D = 1546
	goto c
cq:
	iB = m.Env.PyObject_GetAttr(m, c, e2)
	a = m.M
	T = iB
	goto cr
cs:
	e5 = 0
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[127])))
	ac = Fn8061(m, T, iD, e5)
	a = m.M
	if ac == 0 {
		n = T
		o = e5
		p = I
		q = d
		r = e
		s = 1546
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e6 {
		goto aH
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e7
	if e7 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aH:
	e8 = 0
	e9 = Fn8291(m, I, ac)
	a = m.M
	if !(e8 <= e9) {
		y = e8
		z = ac
		A = I
		B = d
		C = e
		D = 1546
		goto c
	}
	fa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fa {
		goto aI
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fb
	if fb != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aI:
	fc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fc {
		goto aJ
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fd
	if fd != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aJ:
	iE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(iE)+72))
	if e9 == 0 {
		goto ct
	}
	iF = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[128])))
	if a8 == 0 {
		goto cu
	}
	iG = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, c, fe)
	a = m.M
	O = iG
cv:
	if O != 0 {
		goto cw
	}
	w = 1547
	x = d
	goto b
d:
	fB = m.G5
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	if fC <= 1073741823 {
		goto cx
	}
	aj = fB
	ak = d
	al = e
	goto z
aK:
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
	goto d
ct:
	iM = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[124])))
	if a8 == 0 {
		goto cy
	}
	iN = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, c, fl)
	a = m.M
	P = iN
cz:
	if P != 0 {
		goto cA
	}
	w = 1548
	x = d
	goto b
cu:
	iH = m.Env.PyObject_GetAttr(m, c, fe)
	a = m.M
	O = iH
	goto cv
cw:
	iI = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[129])))
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(iJ)+76))
	if fg == 0 {
		goto cB
	}
	iK = m.T0[fg].(func(*base.Module, int32, int32, int32) int32)(m, c, ff, O)
	a = m.M
	fh = iK
cC:
	fi = 0
	if fi <= fh {
		goto cD
	}
	aO = fi
	aP = O
	aQ = d
	aR = e
	aS = 1547
	goto Y
cB:
	iL = m.Env.PyObject_SetAttr(m, c, ff, O)
	a = m.M
	fh = iL
	goto cC
cD:
	fj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fj {
		goto d
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fk
	if fk == 0 {
		fA = O
		goto aK
	}
	goto d
cy:
	iO = m.Env.PyObject_GetAttr(m, c, fl)
	a = m.M
	P = iO
	goto cz
cA:
	iP = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[126])))
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(iQ)+72))
	if fn == 0 {
		goto cE
	}
	iR = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, c, fm)
	a = m.M
	U = iR
cF:
	if U != 0 {
		goto cG
	}
	aO = 0
	aP = P
	aQ = d
	aR = e
	aS = 1548
	goto Y
cE:
	iS = m.Env.PyObject_GetAttr(m, c, fm)
	a = m.M
	U = iS
	goto cF
cG:
	fo = 0
	fp = Fn8291(m, P, U)
	a = m.M
	if !(fo <= fp) {
		y = fo
		z = P
		A = U
		B = d
		C = e
		D = 1548
		goto c
	}
	fq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fq {
		goto aL
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fr
	if fr != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aL:
	fs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fs {
		goto aM
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ft
	if ft != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aM:
	if fp == 0 {
		goto d
	}
	aD = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[130])))
	iU = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[131])))
	iV = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[119])))
	iW = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[132])))
	V = Fn8055(m, aD+764216, 0, iT, F, iU, iV, iW)
	a = m.M
	if V == 0 {
		w = 1549
		x = d
		goto b
	}
	iX = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[129])))
	iY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(iY)+76))
	if fv == 0 {
		goto cH
	}
	iZ = m.T0[fv].(func(*base.Module, int32, int32, int32) int32)(m, c, fu, V)
	a = m.M
	fw = iZ
cI:
	fx = 0
	if fx <= fw {
		goto cJ
	}
	y = fx
	z = 0
	A = V
	B = d
	C = e
	D = 1549
	goto c
cH:
	i0 = m.Env.PyObject_SetAttr(m, c, fu, V)
	a = m.M
	fw = i0
	goto cI
cJ:
	fy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fy {
		goto d
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fz
	if fz != 0 {
		goto d
	}
	fA = V
	goto aK
cx:
	fD = m.G5
	*(*int32)(unsafe.Add(a, uint32(fD))) = fC + 1
	aj = fD
	ak = d
	al = e
	goto z
bl:
	fT = fJ
	fU = K
	fV = base.B2i32(K == 0)
	fW = e
	fX = fM
	goto Z
bk:
	fT = fP
	fU = J
	fV = base.B2i32(J == 0)
	fW = cc
	fX = fS
	goto Z
bi:
	fZ = 24961
	goto bj
bh:
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = f1
	bk = 0
	if f1 != 0 {
		ad = bk
		ae = aF
		af = aG
		ag = bk
		ah = aH
		ai = aI
		goto j
	}
	f2 = aE
	f3 = bk
	f4 = aF
	f5 = aG
	f6 = bk
	f7 = aH
	f8 = aI
	goto X
}
func Fn8510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bv, gC, b, cg, bw, bx, ch, by, ci, bz, cj, gD, gE, ck, gF, cl int32
	var gG, cm, aU, gH, bA, gI, aV, cn, bB, bC, co, bD, cp, gJ, cq, gK int32
	var cr, am, gL, cs, ct, gM, gN, gO, E, cu, aW, gP, c, cv, gQ, cw int32
	var cx, an, gR, gS, cy, cz, cA, cB, cC, F, cD, gT, gU, f, cE, cF int32
	var bE, bF, cG, cH, gV, gW, cI, cJ, aX, cK, gX, cL, bG, cM, cN, ao int32
	var gY, gZ, g0, g1, bH, cO, bI, cP, cQ, g2, g3, g4, bJ, aY, cR, bK int32
	var cS, cT, cU, bL, ap, aq, cV, cW, h, aZ, cX, cY, g5, bM, J, ar int32
	var g6, g7, cZ, c0, c1, c2, c3, as, e, c4, g8, bN, g9, at, c5, c6 int32
	var ha, hb, hc, c7, G, hd, he, bO, bP, c8, c9, da, db, dc, au, aa int32
	var dd, hf, R, de, df, dg, dh, hg, di, hh, dj, hi, hj, dk, dl, dm int32
	var dn, do, dp, hk, hl, dq, g, dr, ds, dt, hm, hn, du, dv, a0, dw int32
	var ho, dx, bQ, dy, dz, av, hp, hq, hr, hs, bR, dA, dB, dC, dD, ht int32
	var hu, hv, dE, a1, dF, bS, dG, dH, bT, dI, aw, ax, dJ, dK, i, bU int32
	var dL, dM, hw, bV, K, ay, hx, hy, dN, dO, dP, dQ, dR, t, v, hz int32
	var dS, hA, dT, hB, hC, dU, dV, dW, dX, hD, dY, hE, dZ, hF, hG, d0 int32
	var d1, d2, d3, d4, hH, d5, hI, d6, hJ, hK, j, hL, hM, d7, d8, d9 int32
	var bW, hN, bX, a2, ea, d, hO, eb, hP, ec, hQ, hR, k, hS, hT, ed int32
	var ee, ef, eg, hU, a3, bY, eh, L, a4, H, ei, ej, hV, hW, ek, hX int32
	var a5, bZ, el, em, en, eo, ep, az, eq, b0, b1, b2, hY, hZ, b3, er int32
	var a6, h0, h1, b4, b5, es, et, h2, h3, h4, h5, eu, ev, h6, b6, h7 int32
	var ew, h8, h9, ia, ib, ab, ic, id, aA, ex, ey, b7, ez, eA, ie, ig int32
	var u, ih, eB, ii, eC, ij, ik, l, eD, il, im, eE, eF, eG, in, a7 int32
	var b8, eH, N, aB, eI, eJ, io, ip, b9, ca, eK, eL, eM, eN, aC, cb int32
	var eO, eP, S, eQ, eR, eS, eT, iq, eU, ir, eV, is, it, eW, eX, eY int32
	var eZ, iu, e0, iv, e1, iw, ix, I, iy, e2, iz, e3, iA, iB, T, e4 int32
	var e5, iC, iD, ac, e6, e7, e8, e9, fa, fb, fc, fd, iE, a8, iF, fe int32
	var iG, iH, O, iI, ff, iJ, fg, iK, iL, fh, fi, fj, fk, iM, fl, iN int32
	var iO, P, iP, fm, iQ, fn, iR, iS, U, fo, fp, fq, fr, fs, ft, aD int32
	var iT, iU, iV, iW, V, iX, fu, iY, fv, iZ, i0, fw, fx, fy, fz, fA int32
	var fB, fC, fD, n, o, p, q, r, s, a9, ba, bb, bc, bd, be, bf int32
	var fE, fF, fG, fH, fI, fJ, fK, fL, fM, i1, fN, w, x, fO, fP, fQ int32
	var fR, cc, fS, i2, fT, fU, fV, fW, fX, fY, fZ, i3, i4, i5, bg, bh int32
	var bi, bj, aE, aF, aG, aH, aI, f0, f1, bk, f2, f3, f4, f5, f6, f7 int32
	var f8, ad, ae, af, ag, ah, ai, y, z, A, B, C, D, f9, ga, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, gb, gc, W, bl, bm, bn, gd int32
	var ge, cd, ce, gf, gg, cf, aj, ak, al, gh, gi, X, Y, gj, gk, Q int32
	var Z, gl, gm, bo, gn, gp, bp, gq, gr, bq, gs, gt, gu, br, i6, i7 int32
	var i8, bs, gv, gw, bt, gx, gy, bu, gz, gA, gB, aT int32
	var i9, ja int64
	_, _, _, _, _, _, _, _, _ = gL, gO, gR, g1, g4, hs, hv, i5, i8
	bv = 0
	gC = m.G0
	b = gC - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	cg = m.G1
	i9 = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ja
	if l3 == bv {
		goto H
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bw < 0 {
		goto o
	}
	if bw == 0 {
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
		goto aN
	default:
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = am + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am + 24961
	gL = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aP
	}
	cs = am + 7248
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cs
	if l2 < 2 {
		goto aR
	}
	ct = 3
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ct
	gM = m.G10
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = m.Env.PyErr_Format(m, gN, am+94797, b)
	a = m.M
f:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bt == 0 {
		goto p
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gx {
		goto p
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gy
	if gy != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
p:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bu == 0 {
		goto q
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gz {
		goto q
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gA
	if gA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
q:
	gB = m.G1
	Fn8063(m, gB+73008, 2298, gB+1558)
	a = m.M
	aT = 0
g:
	m.G0 = b + 176
	return aT
o:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bs == 0 {
		goto f
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gv {
		goto f
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gw
	if gw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = gu
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2
	br = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = br + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = br + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = br + 24961
	i6 = m.G10
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = m.Env.PyErr_Format(m, i7, br+94797, b+112)
	a = m.M
	goto o
e:
	cu = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[133])))
	gP = *(*int32)(unsafe.Add(a, uint32(b)+164))
	c = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[134])))
	if cv < 1 {
		goto M
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	if gQ != 12 {
		goto M
	}
	cw = m.G1
	cx = cv + -1
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[134]))) = cx
	an = *(*int32)(unsafe.Add(a, uint32(cw+897540+cx<<2)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(an))) = 0
	gR = m.Env.PyObject_Init(m, an, aW)
	a = m.M
	m.Env.PyObject_GC_Track(m, an)
	a = m.M
	F = an
aT:
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cD + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gP
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	f = m.Env.PyObject_VectorcallMethod(m, gU, b+144, int32(-2147483646), int32(0))
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cE {
		goto N
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cF
	if cF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if f != 0 {
		goto aV
	}
	bE = 2329
	bF = F
O:
	cG = m.G1
	Fn8063(m, cG+73008, bE, cG+1558)
	a = m.M
	Q = 0
	Z = bF
h:
	gl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gl {
		goto P
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gm
	if gm != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
P:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bo == 0 {
		goto r
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gn {
		goto r
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gp
	if gp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
r:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bp == 0 {
		goto s
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gq {
		goto s
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gr
	if gr != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
s:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bq == 0 {
		aT = Q
		goto g
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gs {
		aT = Q
		goto g
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gt
	if gt != 0 {
		aT = Q
		goto g
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	aT = Q
	goto g
H:
	switch l2 + -2 {
	case 0:
		bB = bv
		goto Q
	case 1:
		goto aW
	default:
		goto aO
	}
I:
	gD = m.G1
	gE = Fn8248(m, l3, l1+l2<<2, b+144, b+160, l2, bw, gD+74495)
	a = m.M
	if gE < 0 {
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ck != 0 {
		aU = ck
		goto aX
	}
	gF = m.G12
	cl = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < cl {
		goto aY
	}
	gG = m.G12
	*(*int32)(unsafe.Add(a, uint32(gG))) = cl + 1
aY:
	cm = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cm
	aU = cm
aX:
	if 1 < uint32(l2) {
		E = aU
		goto e
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b+160+l2<<2)))
	if gH == 0 {
		gu = l2
		goto L
	}
	bA = l2 + 1
	if bA == 2 {
		E = aU
		goto e
	}
	gI = *(*int32)(unsafe.Add(a, uint32(b+160+bA<<2)))
	if gI == 0 {
		gu = bA
		goto L
	}
	E = aU
	goto e
J:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cj {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cj + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bz
	goto I
K:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ci {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ci + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = by
	goto J
aN:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ch {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ch + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bx
	goto K
Q:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	co = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < co {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = co + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cp {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cp + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bD
	if bB != 0 {
		E = bB
		goto e
	}
	gJ = m.G12
	cq = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < cq {
		goto a4
	}
	gK = m.G12
	*(*int32)(unsafe.Add(a, uint32(gK))) = cq + 1
a4:
	cr = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cr
	E = cr
	goto e
aW:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cn {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cn + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aV
	bB = aV
	goto Q
aP:
	cs = am + 7675
	goto aQ
aR:
	ct = 2
	goto aS
aV:
	cH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gV = m.G31
	if cH == gV {
		goto a6
	}
	gW = m.G30
	if cH != gW {
		goto a7
	}
	cI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cI != 2 {
		ao = cI
		goto R
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cK {
		cL = cJ
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cK + 1
	gX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cL = gX
a8:
	bG = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(bG)))
	if cM <= 1073741823 {
		cT = cM
		cU = aX
		bL = bG
		goto S
	}
	ap = aX
	aq = bG
T:
	cV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cV {
		as = ap
		e = aq
		goto i
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cW
	if cW == 0 {
		c1 = f
		c2 = ap
		c3 = aq
		goto U
	}
	as = ap
	e = aq
i:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = as
	c4 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[119])))
	bN = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[136])))
	g9 = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, g8, bN, g9)
	a = m.M
	if at == 0 {
		goto a9
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c5 {
		G = at
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = c5 + 1
	G = at
V:
	hd = *(*int32)(unsafe.Add(a, uint32(G)+4))
	he = m.G21
	if hd == he {
		goto ba
	}
	dc = b + 148
	au = G
	aa = 0
	dd = -2147483647
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aa
	hf = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hf
	R = Fn8056(m, au, dc, dd)
	a = m.M
	if aa == 0 {
		goto t
	}
	de = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < de {
		goto t
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = df
	if df != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
t:
	dg = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dg {
		goto W
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dh
	if dh != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
W:
	if R == 0 {
		goto u
	}
	hg = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[121])))
	hh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(hh)+76))
	if dj == 0 {
		goto bc
	}
	hi = m.T0[dj].(func(*base.Module, int32, int32, int32) int32)(m, c, di, R)
	a = m.M
	dk = hi
bd:
	dl = 0
	if dl <= dk {
		goto be
	}
	dm = 0
	n = R
	o = dm
	p = dm
	q = dl
	r = e
	s = 2331
a:
	a9 = n
	ba = o
	bb = 0
	bc = p
	bd = q
	be = r
	bf = s
bf:
	fE = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fE {
		ad = ba
		ae = bb
		af = bc
		ag = bd
		ah = be
		ai = bf
		goto j
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fF
	if fF == 0 {
		f2 = a9
		f3 = ba
		f4 = bb
		f5 = bc
		f6 = bd
		f7 = be
		f8 = bf
		goto X
	}
	ad = ba
	ae = bb
	af = bc
	ag = bd
	ah = be
	ai = bf
j:
	if af == 0 {
		aJ = ad
		aK = ae
		aL = ag
		aM = ah
		aN = ai
		goto v
	}
	y = ad
	z = ae
	A = af
	B = ag
	C = ah
	D = ai
c:
	f9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < f9 {
		aJ = y
		aK = z
		aL = B
		aM = C
		aN = D
		goto v
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ga
	if ga != 0 {
		aJ = y
		aK = z
		aL = B
		aM = C
		aN = D
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	aJ = y
	aK = z
	aL = B
	aM = C
	aN = D
v:
	if aK == 0 {
		W = aJ
		bl = aL
		bm = aM
		bn = aN
		goto w
	}
	aO = aJ
	aP = aK
	aQ = aL
	aR = aM
	aS = aN
Y:
	gb = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gb {
		W = aO
		bl = aQ
		bm = aR
		bn = aS
		goto w
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gc
	if gc != 0 {
		W = aO
		bl = aQ
		bm = aR
		bn = aS
		goto w
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	W = aO
	bl = aQ
	bm = aR
	bn = aS
w:
	if W == 0 {
		goto x
	}
	gd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gd {
		goto x
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ge
	if ge != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
x:
	cd = bl
	ce = bm
	gf = bn
bg:
	gg = m.G1
	Fn8063(m, gg+73008, gf, gg+1558)
	a = m.M
	cf = 0
	if ce == cf {
		X = cf
		Y = cd
		goto y
	}
	aj = cf
	ak = cd
	al = ce
z:
	gh = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gh {
		X = aj
		Y = ak
		goto y
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gi
	if gi != 0 {
		X = aj
		Y = ak
		goto y
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	X = aj
	Y = ak
y:
	if Y == 0 {
		Q = X
		Z = F
		goto h
	}
	gj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gj {
		Q = X
		Z = F
		goto h
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gk
	if gk != 0 {
		Q = X
		Z = F
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	Q = X
	Z = F
	goto h
M:
	gS = *(*int32)(unsafe.Add(a, uint32(aW)+152))
	cy = m.T0[gS].(func(*base.Module, int32, int32) int32)(m, aW, 0)
	a = m.M
	if cy != 0 {
		F = cy
		goto aT
	}
	cz = 2298
	cA = m.G5
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < cB {
		bE = cz
		bF = cA
		goto O
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = cB + 1
	bE = cz
	bF = cC
	goto O
X:
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
	ad = f3
	ae = f4
	af = f5
	ag = f6
	ah = f7
	ai = f8
	goto j
A:
	f0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if f0 <= 1073741823 {
		goto bh
	}
	ad = 0
	ae = aF
	af = aG
	ag = 0
	ah = aH
	ai = aI
	goto j
B:
	bj = 0
	if bg == bj {
		cd = bj
		ce = bh
		gf = bi
		goto bg
	}
	aE = bg
	aF = bj
	aG = bj
	aH = bh
	aI = bi
	goto A
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fT
	fY = m.G1
	if fV != 0 {
		goto bi
	}
	fZ = 95378
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fY + fZ
	i3 = m.G24
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = m.Env.PyErr_Format(m, i4, fY+48057, b+64)
	a = m.M
	bg = fU
	bh = fW
	bi = fX
	goto B
aa:
	fQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fQ {
		goto ab
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fR
	if fR != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	cc = 0
	fS = 2329
	i2 = Fn8323(m)
	a = m.M
	if i2 == cc {
		goto bk
	}
	bg = J
	bh = cc
	bi = fS
	goto B
b:
	fO = m.G1
	Fn8063(m, fO+73008, w, fO+1558)
	a = m.M
	aj = 0
	ak = x
	al = e
	goto z
ac:
	w = fN
	x = 0
	goto b
u:
	fN = 2331
	goto ac
ad:
	fK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fK {
		goto ae
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fL
	if fL != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ae:
	fM = 2332
	i1 = Fn8323(m)
	a = m.M
	if i1 == 0 {
		goto bl
	}
	bg = K
	bh = e
	bi = fM
	goto B
af:
	aE = fI
	aF = fG
	aG = fH
	aH = e
	aI = 2332
	goto A
ag:
	w = 2338
	x = d
	goto b
U:
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	as = c2
	e = c3
	goto i
bm:
	cX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cX {
		goto ah
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cY
	if cY != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ah:
	g5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(g5)+112))
	J = m.T0[bM].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if J != 0 {
		goto bn
	}
	fP = 0
	goto aa
ai:
	aZ = 0
	n = f
	o = aZ
	p = aZ
	q = aZ
	r = aZ
	s = 2329
	goto a
a7:
	h = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if h != 0 {
		goto bm
	}
	goto ai
S:
	*(*int32)(unsafe.Add(a, uint32(bL))) = cT + 1
	ap = cU
	aq = bL
	goto T
bo:
	aY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cR {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cR + 1
bp:
	bK = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cS = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741824 <= cS {
		ap = aY
		aq = bK
		goto T
	}
	cT = cS
	cU = aY
	bL = bK
	goto S
R:
	if ao < 3 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	gY = m.G1
	gZ = m.G24
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_Format(m, g0, gY+94881, b+80)
	a = m.M
	goto ai
a6:
	cN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cN == 2 {
		goto bo
	}
	ao = cN
	goto R
bq:
	bH = 0
	cO = 2329
	if !(bH <= ao) {
		bI = 0
		n = f
		o = bI
		p = bI
		q = bI
		r = bH
		s = cO
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	cP = m.G1
	if ao == 1 {
		goto br
	}
	cQ = 24961
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cP + cQ
	g2 = m.G24
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, cP+48057, b+96)
	a = m.M
	bJ = 0
	n = f
	o = bJ
	p = bJ
	q = bJ
	r = bH
	s = cO
	goto a
br:
	cQ = 95378
	goto bs
bn:
	ar = m.T0[bM].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if ar == 0 {
		fP = 1
		goto aa
	}
	g6 = m.T0[bM].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	g7 = Fn8324(m, g6, 2)
	a = m.M
	if !(0 <= g7) {
		aE = J
		aF = h
		aG = ar
		aH = 0
		aI = 2329
		goto A
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cZ {
		as = J
		e = ar
		goto i
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c0
	if c0 != 0 {
		as = J
		e = ar
		goto i
	}
	c1 = h
	c2 = J
	c3 = ar
	goto U
a9:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto bt
	}
	ha = m.G15
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_GivenExceptionMatches(m, c6, hb)
	a = m.M
	if hc == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bt:
	c7 = Fn8070(m, bN)
	a = m.M
	if c7 == 0 {
		goto u
	}
	G = c7
	goto V
ba:
	bO = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(G)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < c8 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = c8 + 1
bu:
	c9 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < c9 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = c9 + 1
bv:
	da = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < da {
		goto aj
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = db
	if db != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aj:
	dc = b + 144
	au = bO
	aa = bP
	dd = 2
	goto bb
bc:
	hj = m.Env.PyObject_SetAttr(m, c, di, R)
	a = m.M
	dk = hj
	goto bd
be:
	dn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dn {
		goto ak
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = do
	if do != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ak:
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dp {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dp + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	dq = 0
	g = m.Env.PyObject_VectorcallMethod(m, hl, b+144, int32(-2147483646), dq)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dr {
		goto al
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ds
	if ds != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	if g == 0 {
		w = 2332
		x = dq
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hm = m.G31
	if dt == hm {
		goto bx
	}
	hn = m.G30
	if dt != hn {
		goto by
	}
	du = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if du != 2 {
		av = du
		goto am
	}
	dv = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dw {
		dx = dv
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dw + 1
	ho = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dx = ho
bz:
	bQ = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if dy <= 1073741823 {
		dH = dy
		bT = bQ
		dI = a0
		goto an
	}
	aw = bQ
	ax = a0
ao:
	dJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dJ {
		t = aw
		v = ax
		goto k
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dK
	if dK == 0 {
		dP = g
		dQ = aw
		dR = ax
		goto ap
	}
	t = aw
	v = ax
k:
	hz = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[123])))
	hA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(hA)+76))
	if dT == 0 {
		goto bA
	}
	hB = m.T0[dT].(func(*base.Module, int32, int32, int32) int32)(m, c, dS, v)
	a = m.M
	dU = hB
bB:
	dV = 0
	if dU < dV {
		fG = dV
		fH = t
		fI = v
		goto af
	}
	dW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dW {
		goto aq
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dX
	if dX != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aq:
	hD = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[124])))
	hE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(hE)+76))
	if dZ == 0 {
		goto bC
	}
	hF = m.T0[dZ].(func(*base.Module, int32, int32, int32) int32)(m, c, dY, t)
	a = m.M
	d0 = hF
bD:
	d1 = 0
	if d1 <= d0 {
		goto bE
	}
	d2 = 0
	y = d2
	z = d2
	A = t
	B = d1
	C = e
	D = 2332
	goto c
ap:
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
	t = dQ
	v = dR
	goto k
bF:
	dL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dL {
		goto ar
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dM
	if dM != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ar:
	hw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(hw)+112))
	K = m.T0[bV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if K != 0 {
		goto bG
	}
	fJ = 0
	goto ad
as:
	bU = 0
	n = g
	o = bU
	p = bU
	q = bU
	r = e
	s = 2332
	goto a
by:
	i = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if i != 0 {
		goto bF
	}
	goto as
an:
	*(*int32)(unsafe.Add(a, uint32(bT))) = dH + 1
	aw = bT
	ax = dI
	goto ao
bH:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dF {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dF + 1
bI:
	bS = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dG = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741824 <= dG {
		aw = bS
		ax = a1
		goto ao
	}
	dH = dG
	bT = bS
	dI = a1
	goto an
am:
	if av < 3 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	hp = m.G1
	hq = m.G24
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_Format(m, hr, hp+94881, b+32)
	a = m.M
	goto as
bx:
	dz = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dz == 2 {
		goto bH
	}
	av = dz
	goto am
bJ:
	bR = 0
	dA = 2332
	if !(bR <= av) {
		dB = 0
		n = g
		o = dB
		p = dB
		q = bR
		r = e
		s = dA
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	dC = m.G1
	if av == 1 {
		goto bK
	}
	dD = 24961
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dC + dD
	ht = m.G24
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_Format(m, hu, dC+48057, b+48)
	a = m.M
	dE = 0
	n = g
	o = dE
	p = dE
	q = bR
	r = e
	s = dA
	goto a
bK:
	dD = 95378
	goto bL
bG:
	ay = m.T0[bV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ay == 0 {
		fJ = 1
		goto ad
	}
	hx = m.T0[bV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	hy = Fn8324(m, hx, 2)
	a = m.M
	if hy < 0 {
		fG = i
		fH = ay
		fI = K
		goto af
	}
	dN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dN {
		t = ay
		v = K
		goto k
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dO
	if dO != 0 {
		t = ay
		v = K
		goto k
	}
	dP = i
	dQ = ay
	dR = K
	goto ap
bA:
	hC = m.Env.PyObject_SetAttr(m, c, dS, v)
	a = m.M
	dU = hC
	goto bB
bC:
	hG = m.Env.PyObject_SetAttr(m, c, dY, t)
	a = m.M
	d0 = hG
	goto bD
bE:
	d3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d3 {
		goto at
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d4
	if d4 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
at:
	hH = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[121])))
	hI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if d6 == 0 {
		goto bM
	}
	hJ = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, c, d5)
	a = m.M
	j = hJ
bN:
	if j != 0 {
		goto bO
	}
	fN = 2333
	goto ac
bM:
	hK = m.Env.PyObject_GetAttr(m, c, d5)
	a = m.M
	j = hK
	goto bN
bO:
	hL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hM = m.G34
	if hL != hM {
		goto bP
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if d7 <= 1073741823 {
		goto bQ
	}
	d = j
C:
	hO = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[123])))
	hP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(hP)+72))
	if ec == 0 {
		goto bR
	}
	hQ = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, c, eb)
	a = m.M
	k = hQ
bS:
	if k != 0 {
		goto bT
	}
	w = 2334
	x = d
	goto b
au:
	if 1073741823 < bX {
		d = a2
		goto C
	}
	ea = bX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ea
	if ea != 0 {
		d = a2
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	d = a2
	goto C
bP:
	d9 = m.Env.PyNumber_Long(m, j)
	a = m.M
	if d9 != 0 {
		goto bU
	}
	bW = 0
	n = j
	o = bW
	p = bW
	q = bW
	r = e
	s = 2333
	goto a
bQ:
	d8 = d7 + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = d8
	bX = d8
	a2 = j
	goto au
bU:
	hN = *(*int32)(unsafe.Add(a, uint32(j)))
	bX = hN
	a2 = d9
	goto au
bR:
	hR = m.Env.PyObject_GetAttr(m, c, eb)
	a = m.M
	k = hR
	goto bS
bT:
	hS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hT = m.G34
	if hS != hT {
		goto bV
	}
	ed = *(*int32)(unsafe.Add(a, uint32(k)))
	if ed <= 1073741823 {
		goto bW
	}
	L = k
D:
	a4 = 0
	H = Fn8456(m, d, L)
	a = m.M
	if H != 0 {
		goto bX
	}
	n = L
	o = 0
	p = a4
	q = d
	r = e
	s = 2334
	goto a
av:
	if 1073741823 < bY {
		L = a3
		goto D
	}
	eh = bY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eh
	if eh != 0 {
		L = a3
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	L = a3
	goto D
bV:
	ef = m.Env.PyNumber_Long(m, k)
	a = m.M
	if ef != 0 {
		goto bY
	}
	eg = 0
	y = eg
	z = eg
	A = k
	B = d
	C = e
	D = 2334
	goto c
bW:
	ee = ed + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ee
	a3 = k
	bY = ee
	goto av
bY:
	hU = *(*int32)(unsafe.Add(a, uint32(k)))
	a3 = ef
	bY = hU
	goto av
bX:
	ei = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ei {
		goto aw
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ej
	if ej != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aw:
	hV = m.G5
	if H != hV {
		goto bZ
	}
	hW = m.G5
	if d == hW {
		goto E
	}
	b5 = 1
ax:
	es = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < es {
		goto ay
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = et
	if et != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ay:
	if b5 == 0 {
		goto l
	}
	h2 = m.G12
	if E == h2 {
		goto az
	}
	h3 = m.G11
	if E == h3 {
		goto az
	}
	h4 = m.G5
	if E != h4 {
		goto b0
	}
az:
	h5 = m.G12
	ev = base.B2i32(E == h5)
b1:
	if ev == 0 {
		goto b2
	}
	h6 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[125])))
	h7 = m.G5
	if b6 == h7 {
		goto b3
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(ew)+84))
	h9 = m.G20
	if ew == h9 {
		goto aA
	}
	if h8&268435456 == 0 {
		goto aA
	}
b3:
	ia = m.Env.PyNumber_Remainder(m, b6, c)
	a = m.M
	ab = ia
b4:
	if ab == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ab
	ic = m.G24
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	aA = Fn8056(m, id, b+148, -2147483647)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ex {
		goto aB
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ey
	if ey != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aB:
	if aA == 0 {
		goto m
	}
	b7 = 0
	Fn8097(m, aA, b7, b7, b7)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ez {
		goto m
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eA
	if eA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
m:
	w = 2336
	x = d
	goto b
F:
	b5 = base.B2i32(b4 != 0)
	goto ax
b5:
	h0 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b4 = h0 - h1
	goto F
n:
	b5 = a6
	goto ax
E:
	a6 = 0
	goto n
bZ:
	ek = 1
	hX = m.G5
	if d == hX {
		a6 = ek
		goto n
	}
	if H == d {
		goto E
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a5 != bZ {
		goto b6
	}
	az = int32(uint32(a5) >> 3)
b7:
	if az == 0 {
		goto E
	}
	if az == 1 {
		goto b5
	}
	eq = az<<2 + 8
	b0 = H + eq
	b1 = d + eq
	b2 = az
b8:
	hY = *(*int32)(unsafe.Add(a, uint32(b0)))
	hZ = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = hY - hZ
	if uint32(b2) < 2 {
		b4 = b3
		goto F
	}
	er = -4
	if b3 == 0 {
		b0 = b0 + er
		b1 = b1 + er
		b2 = b2 + -1
		goto b8
	}
	b4 = b3
	goto F
b6:
	el = 3
	em = a5 & el
	if em != bZ&el {
		a6 = ek
		goto n
	}
	en = 1
	eo = 3
	ep = int32(uint32(a5) >> (uint(eo) % 32))
	if base.B2i32(ep-int32(uint32(bZ)>>(uint(eo)%32)) != 0)&base.B2i32(em != en) != 0 {
		a6 = en
		goto n
	}
	az = ep
	goto b7
l:
	iu = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[124])))
	iv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(iv)+72))
	if e1 == 0 {
		goto b9
	}
	iw = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, c, e0)
	a = m.M
	I = iw
ca:
	if I != 0 {
		goto cb
	}
	w = 2341
	x = d
	goto b
b0:
	eu = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if 0 <= eu {
		ev = eu
		goto b1
	}
	w = 2335
	x = d
	goto b
b2:
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[136])))
	u = Fn8058(m, ig)
	a = m.M
	if u == 0 {
		goto ag
	}
	ih = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[123])))
	ii = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(ii)+72))
	if eC == 0 {
		goto cc
	}
	ij = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, c, eB)
	a = m.M
	l = ij
cd:
	eD = 2339
	if l != 0 {
		goto ce
	}
	n = u
	o = 0
	p = a4
	q = d
	r = e
	s = eD
	goto a
aA:
	ib = m.Env.PyUnicode_Format(m, b6, c)
	a = m.M
	ab = ib
	goto b4
cc:
	ik = m.Env.PyObject_GetAttr(m, c, eB)
	a = m.M
	l = ik
	goto cd
ce:
	il = *(*int32)(unsafe.Add(a, uint32(l)+4))
	im = m.G34
	if il != im {
		goto cf
	}
	eE = *(*int32)(unsafe.Add(a, uint32(l)))
	if eE <= 1073741823 {
		goto cg
	}
	N = l
G:
	aB = Fn8456(m, d, N)
	a = m.M
	if aB != 0 {
		goto ch
	}
	n = u
	o = N
	p = a4
	q = d
	r = e
	s = 2338
	goto a
aC:
	if 1073741823 < b8 {
		N = a7
		goto G
	}
	eH = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eH
	if eH != 0 {
		N = a7
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	N = a7
	goto G
cf:
	eG = m.Env.PyNumber_Long(m, l)
	a = m.M
	if eG != 0 {
		goto ci
	}
	a9 = u
	ba = 0
	bb = l
	bc = a4
	bd = d
	be = e
	bf = eD
	goto bf
cg:
	eF = eE + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = eF
	a7 = l
	b8 = eF
	goto aC
ci:
	in = *(*int32)(unsafe.Add(a, uint32(l)))
	a7 = eG
	b8 = in
	goto aC
ch:
	eI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eI {
		goto aD
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eJ
	if eJ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aD:
	io = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ip = m.G21
	if io == ip {
		goto cj
	}
	aC = u
	cb = 0
	eO = b + 148
	eP = -2147483647
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aB
	S = Fn8056(m, aC, eO, eP)
	a = m.M
	Fn8022(m, cb)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eQ {
		goto aE
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eR
	if eR != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aE:
	eS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eS {
		goto aF
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eT
	if eT != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aF:
	if S == 0 {
		goto ag
	}
	iq = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[121])))
	ir = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(ir)+76))
	if eV == 0 {
		goto cl
	}
	is = m.T0[eV].(func(*base.Module, int32, int32, int32) int32)(m, c, eU, S)
	a = m.M
	eW = is
cm:
	eX = 0
	if eX <= eW {
		goto cn
	}
	y = eX
	z = 0
	A = S
	B = d
	C = e
	D = 2338
	goto c
cj:
	b9 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < eK {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = eK + 1
co:
	eL = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < eL {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = eL + 1
cp:
	eM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eM {
		goto aG
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eN
	if eN != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aG:
	aC = b9
	cb = ca
	eO = b + 144
	eP = 2
	goto ck
cl:
	it = m.Env.PyObject_SetAttr(m, c, eU, S)
	a = m.M
	eW = it
	goto cm
cn:
	eY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eY {
		goto l
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eZ
	if eZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto l
b9:
	ix = m.Env.PyObject_GetAttr(m, c, e0)
	a = m.M
	I = ix
	goto ca
cb:
	iy = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[126])))
	iz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(iz)+72))
	if e3 == 0 {
		goto cq
	}
	iA = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, c, e2)
	a = m.M
	T = iA
cr:
	if T != 0 {
		goto cs
	}
	e4 = 0
	y = e4
	z = e4
	A = I
	B = d
	C = e
	D = 2341
	goto c
cq:
	iB = m.Env.PyObject_GetAttr(m, c, e2)
	a = m.M
	T = iB
	goto cr
cs:
	e5 = 0
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[127])))
	ac = Fn8061(m, T, iD, e5)
	a = m.M
	if ac == 0 {
		n = T
		o = e5
		p = I
		q = d
		r = e
		s = 2341
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e6 {
		goto aH
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e7
	if e7 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aH:
	e8 = 0
	e9 = Fn8291(m, I, ac)
	a = m.M
	if !(e8 <= e9) {
		y = e8
		z = ac
		A = I
		B = d
		C = e
		D = 2341
		goto c
	}
	fa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fa {
		goto aI
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fb
	if fb != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aI:
	fc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fc {
		goto aJ
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fd
	if fd != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aJ:
	iE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(iE)+72))
	if e9 == 0 {
		goto ct
	}
	iF = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[128])))
	if a8 == 0 {
		goto cu
	}
	iG = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, c, fe)
	a = m.M
	O = iG
cv:
	if O != 0 {
		goto cw
	}
	w = 2342
	x = d
	goto b
d:
	fB = m.G5
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	if fC <= 1073741823 {
		goto cx
	}
	aj = fB
	ak = d
	al = e
	goto z
aK:
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
	goto d
ct:
	iM = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[124])))
	if a8 == 0 {
		goto cy
	}
	iN = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, c, fl)
	a = m.M
	P = iN
cz:
	if P != 0 {
		goto cA
	}
	w = 2343
	x = d
	goto b
cu:
	iH = m.Env.PyObject_GetAttr(m, c, fe)
	a = m.M
	O = iH
	goto cv
cw:
	iI = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[129])))
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(iJ)+76))
	if fg == 0 {
		goto cB
	}
	iK = m.T0[fg].(func(*base.Module, int32, int32, int32) int32)(m, c, ff, O)
	a = m.M
	fh = iK
cC:
	fi = 0
	if fi <= fh {
		goto cD
	}
	aO = fi
	aP = O
	aQ = d
	aR = e
	aS = 2342
	goto Y
cB:
	iL = m.Env.PyObject_SetAttr(m, c, ff, O)
	a = m.M
	fh = iL
	goto cC
cD:
	fj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fj {
		goto d
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fk
	if fk == 0 {
		fA = O
		goto aK
	}
	goto d
cy:
	iO = m.Env.PyObject_GetAttr(m, c, fl)
	a = m.M
	P = iO
	goto cz
cA:
	iP = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[126])))
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(iQ)+72))
	if fn == 0 {
		goto cE
	}
	iR = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, c, fm)
	a = m.M
	U = iR
cF:
	if U != 0 {
		goto cG
	}
	aO = 0
	aP = P
	aQ = d
	aR = e
	aS = 2343
	goto Y
cE:
	iS = m.Env.PyObject_GetAttr(m, c, fm)
	a = m.M
	U = iS
	goto cF
cG:
	fo = 0
	fp = Fn8291(m, P, U)
	a = m.M
	if !(fo <= fp) {
		y = fo
		z = P
		A = U
		B = d
		C = e
		D = 2343
		goto c
	}
	fq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fq {
		goto aL
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fr
	if fr != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aL:
	fs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fs {
		goto aM
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ft
	if ft != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aM:
	if fp == 0 {
		goto d
	}
	aD = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[137])))
	iU = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[131])))
	iV = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[119])))
	iW = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[138])))
	V = Fn8055(m, aD+764352, 0, iT, F, iU, iV, iW)
	a = m.M
	if V == 0 {
		w = 2344
		x = d
		goto b
	}
	iX = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[129])))
	iY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(iY)+76))
	if fv == 0 {
		goto cH
	}
	iZ = m.T0[fv].(func(*base.Module, int32, int32, int32) int32)(m, c, fu, V)
	a = m.M
	fw = iZ
cI:
	fx = 0
	if fx <= fw {
		goto cJ
	}
	y = fx
	z = 0
	A = V
	B = d
	C = e
	D = 2344
	goto c
cH:
	i0 = m.Env.PyObject_SetAttr(m, c, fu, V)
	a = m.M
	fw = i0
	goto cI
cJ:
	fy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fy {
		goto d
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fz
	if fz != 0 {
		goto d
	}
	fA = V
	goto aK
cx:
	fD = m.G5
	*(*int32)(unsafe.Add(a, uint32(fD))) = fC + 1
	aj = fD
	ak = d
	al = e
	goto z
bl:
	fT = fJ
	fU = K
	fV = base.B2i32(K == 0)
	fW = e
	fX = fM
	goto Z
bk:
	fT = fP
	fU = J
	fV = base.B2i32(J == 0)
	fW = cc
	fX = fS
	goto Z
bi:
	fZ = 24961
	goto bj
bh:
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = f1
	bk = 0
	if f1 != 0 {
		ad = bk
		ae = aF
		af = aG
		ag = bk
		ah = aH
		ai = aI
		goto j
	}
	f2 = aE
	f3 = bk
	f4 = aF
	f5 = aG
	f6 = bk
	f7 = aH
	f8 = aI
	goto X
}
func Fn11417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, fr, b, q, fs, a9, ba, bI, ft, fu, N, az, fv, fw, fx, aA int32
	var bJ, r, bb, B, fy, fz, fA, aB, fB, fC, fD, bK, bL, bM, bN, bO int32
	var aC, bc, fE, fF, fG, bP, bQ, fH, fI, s, bR, bS, t, O, fJ, bT int32
	var fK, bU, fL, fM, u, bV, bW, P, fN, bX, fO, bY, fP, fQ, bZ, fR int32
	var fS, fT, fU, C, b0, aD, b1, b2, b3, b4, b5, b6, b7, bd, fV, fW int32
	var j, af, b8, b9, fX, fY, h, ca, be, cb, cc, cd, aE, fZ, f0, f1 int32
	var ce, cf, bf, bg, f2, bh, v, cg, ag, g, aF, f3, ch, aG, e, Q int32
	var R, bi, f4, c, ci, cj, f5, f6, ck, cl, aH, cm, f7, cn, bj, co int32
	var cp, ah, f8, f9, ga, gb, bk, cq, cr, gc, gd, ge, ai, cs, bl, ct int32
	var bm, cu, cv, i, cw, cx, bn, gf, bo, X, cy, cz, cA, cB, bp, gg int32
	var cC, gh, gi, cD, cE, cF, w, cG, cH, aj, cI, cJ, cK, Y, gj, bq int32
	var S, gk, cL, br, cM, bs, cN, gl, D, d, f, cO, cP, gm, bt, gn int32
	var ak, cQ, cR, gp, gq, gr, bu, cS, cT, gs, gt, gu, E, gv, gw, aI int32
	var aJ, cU, cV, cW, cX, Z, al, cY, cZ, o, c0, c1, c2, c3, gx, gy int32
	var gz, gA, c4, c5, c6, c7, c8, c9, da, gB, bv, gC, am, db, dc, gD int32
	var gE, gF, bw, dd, aK, de, df, dg, dh, di, dj, F, gG, gH, aL, aM int32
	var dk, dl, dm, dn, do, an, aa, dp, x, dq, dr, ds, dt, du, dv, dw int32
	var gI, gJ, dx, dy, dz, dA, dB, dC, ab, ac, aN, dD, dE, k, l, dF int32
	var aO, dG, dH, dI, aP, dJ, dK, aQ, dL, gK, T, G, gL, dM, gM, gN int32
	var gO, gP, gQ, bx, dN, by, dO, gR, dP, bz, dQ, gS, gT, bA, aR, gU int32
	var bB, gV, ao, dR, dS, gW, gX, gY, dT, y, gZ, dU, g0, dV, g1, g2 int32
	var p, aS, dW, dX, g3, dY, g4, dZ, g5, g6, U, g7, g8, bC, bD, d0 int32
	var d1, d2, d3, ad, V, d4, d5, g9, d6, ha, W, d7, aT, d8, d9, ea int32
	var eb, ec, ed, ee, ef, bE, eg, eh, aU, ei, ej, ek, aV, el, em, en int32
	var aW, eo, ep, eq, aX, er, es, et, eu, ev, ew, ex, bF, n, hb, ey int32
	var ez, eA, eB, eC, eD, eE, eF, eG, ap, eH, eI, aY, aZ, a0, a1, eJ int32
	var a2, eK, eL, eM, eN, eO, eP, eQ, ae, bG, z, A, a3, eR, eS, eT int32
	var eU, eV, eW, bH, aq, ar, H, I, J, K, as, at, L, a4, eX, eY int32
	var eZ, e0, a5, e1, e2, a6, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc int32
	var fd, au, av, a7, aw, fe, ff, fg, fh, fi, fj, a8, fk, fl, fm, fn int32
	var fo, fp, fq, ax int32
	var hc int64
	_, _, _, _, _ = fx, fD, gb, ge, gu
	ay = 0
	fr = m.G0
	b = fr - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == ay {
		ax = ay
		goto h
	}
	fs = m.G1
	hc = *(*int64)(unsafe.Add(a, uint32(fs)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hc
	if l3 == 0 {
		goto X
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a9 < 0 {
		goto c
	}
	if a9 == 0 {
		goto X
	}
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto aN
	default:
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB + 76025
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB + 95378
	fB = m.G10
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_Format(m, fC, aB+94797, b+48)
	a = m.M
c:
	fo = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fo {
		goto Z
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fp
	if fp != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	fq = m.G1
	Fn11305(m, fq+75979, 127, fq+1361)
	a = m.M
	ax = ay
h:
	m.G0 = b + 144
	return ax
aa:
	if au == 0 {
		goto k
	}
	fe = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fe {
		goto k
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ff
	if ff != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
k:
	if av == 0 {
		goto l
	}
	fg = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fg {
		goto l
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fh
	if fh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
l:
	if aw == 0 {
		goto m
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fi {
		goto m
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fj
	if fj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
m:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a8 == 0 {
		goto n
	}
	fk = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fk {
		goto n
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fl
	if fl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
n:
	fm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fm {
		ax = a7
		goto h
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fn
	if fn != 0 {
		ax = a7
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	ax = a7
	goto h
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if a4 == 0 {
		goto o
	}
	eX = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eX {
		goto o
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eY
	if eY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
o:
	if J == 0 {
		goto p
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eZ {
		goto p
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e0
	if e0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a5 == 0 {
		goto q
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < e1 {
		goto q
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = e2
	if e2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
q:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a6 == 0 {
		goto r
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < e3 {
		goto r
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = e4
	if e4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
r:
	if L == 0 {
		goto s
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < e5 {
		goto s
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = e6
	if e6 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
s:
	if K == 0 {
		goto t
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e7 {
		goto t
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e8
	if e8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
t:
	if I == 0 {
		goto u
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e9 {
		goto u
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fa
	if fa != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	if H == 0 {
		goto v
	}
	fb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fb {
		goto v
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fc
	if fc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
v:
	fd = m.G1
	Fn11305(m, fd+75979, at, fd+1361)
	a = m.M
	au = aq
	av = ar
	a7 = 0
	aw = as
	goto aa
ab:
	bH = 0
	aq = bH
	ar = bH
	H = eR
	I = eS
	J = eT
	K = eU
	as = bH
	at = eV
	L = eW
	goto f
b:
	a3 = 0
	eR = z
	eS = a3
	eT = a3
	eU = a3
	eV = A
	eW = a3
	goto ab
aP:
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bM {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bM + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	bN = b + 116
	bO = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[140])))
	bc = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[141])))
	if bc != fE {
		goto aR
	}
	bP = 24
aS:
	bQ = *(*int32)(unsafe.Add(a, uint32(aC+bP)))
	if bQ == 0 {
		goto ac
	}
	fH = m.T0[bQ].(func(*base.Module, int32, int32, int32, int32) int32)(m, aC, bN, -2147483646, 0)
	a = m.M
	s = fH
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = s
	bR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bR {
		goto ad
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bS
	if bS != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ad:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = t
	O = 128
	if s == t {
		z = t
		A = O
		goto b
	}
	fJ = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[142])))
	fK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(fK)+72))
	if bU == 0 {
		goto aU
	}
	fL = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, s, bT)
	a = m.M
	u = fL
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = u
	if u == 0 {
		z = t
		A = O
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bV {
		goto ae
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bW
	if bW != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	P = m.Env.PyDict_Copy(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = P
	if P == 0 {
		z = t
		A = O
		goto b
	}
	fN = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[143])))
	fO = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(fO)+64))
	if bY == 0 {
		goto aW
	}
	fP = m.G1
	fQ = m.Env.Py_EnterRecursiveCall(m, fP+12646)
	a = m.M
	if fQ != 0 {
		z = t
		A = O
		goto b
	}
	bZ = m.T0[bY].(func(*base.Module, int32, int32, int32) int32)(m, u, bX, P)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bZ != 0 {
		aD = bZ
		goto af
	}
	fR = m.Env.PyErr_Occurred(m)
	a = m.M
	if fR != 0 {
		z = t
		A = O
		goto b
	}
	fS = m.G1
	fT = m.G14
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	m.Env.PyErr_SetString(m, fU, fS+45831)
	a = m.M
	z = t
	A = O
	goto b
aX:
	if N == 0 {
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bK {
		goto c
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bL
	if bL != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto c
w:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bb
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = B
	if B != 0 {
		goto aP
	}
	fy = m.G1
	fz = m.G6
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	m.Env.PyErr_SetString(m, fA, fy+45664)
	a = m.M
	z = bb
	A = 128
	goto b
X:
	if l2 != 1 {
		goto aO
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bJ {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bJ + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	r = aA
	goto w
Y:
	ft = m.G1
	fu = Fn11393(m, l3, l1+l2<<2, b+112, q, b+108, l2, a9, ft+76025, 1)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if fu < 0 {
		goto aX
	}
	if l2 != 0 {
		r = N
		goto w
	}
	if N != 0 {
		r = N
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az + 76025
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az + 95378
	fv = m.G10
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_Format(m, fw, az+94797, b+80)
	a = m.M
	goto c
aN:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bI {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bI + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ba
	goto Y
ac:
	fI = m.Env.PyObject_VectorcallDict(m, aC, bN, int32(-2147483646), int32(0))
	a = m.M
	s = fI
	goto aT
aR:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+85)))
	if fF&8 == 0 {
		goto ac
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bc)+28))
	bP = fG
	goto aS
aU:
	fM = m.Env.PyObject_GetAttr(m, s, bT)
	a = m.M
	u = fM
	goto aV
af:
	b1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b1 {
		goto ag
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b2
	if b2 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ag:
	b3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b3 {
		goto ah
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b4
	if b4 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ah:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b6 {
		goto ai
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = b7
	if b7 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bd
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[144])))
	j = Fn11296(m, fW, b+116, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = j
	af = 130
	if j == bd {
		z = b5
		A = af
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b8 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = b8 + 1
a0:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
	fX = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	h = m.Env.PyObject_VectorcallMethod(m, fY, b+112, int32(-2147483647), b9)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(j)))
	if ca < 1073741824 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
x:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aE
	if h == aE {
		z = aE
		A = af
		goto b
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f0 = m.G30
	if fZ != f0 {
		goto aj
	}
	f1 = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, h)
	a = m.M
	if f1 == 0 {
		goto aj
	}
	ce = *(*int32)(unsafe.Add(a, uint32(h)))
	if ce <= 1073741823 {
		goto a2
	}
	g = h
i:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aF
	f3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if f3 < 1 {
		ey = aF
		ez = aF
		eA = aF
		goto ak
	}
	ch = b + 112 | 4
	aG = 0
	e = aG
	Q = aG
	R = aG
	bi = aG
a3:
	f4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c = *(*int32)(unsafe.Add(a, uint32(f4+bi<<2)))
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ci + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f5 = m.G31
	if cj == f5 {
		goto a5
	}
	f6 = m.G30
	if cj != f6 {
		goto a6
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ck != 2 {
		ah = ck
		goto al
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cm {
		cn = cl
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cm + 1
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cn = f7
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aH
	bj = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	co = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < co {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = co + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bj
	bm = aH
am:
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		goto an
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cv
	if cv != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	w = bm
y:
	if Q == 0 {
		goto z
	}
	cG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cG {
		goto z
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cH
	if cH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if R == 0 {
		goto A
	}
	cI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cI {
		goto A
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cJ
	if cJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
A:
	cK = bi + 1
	Y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	bq = gj
a9:
	S = *(*int32)(unsafe.Add(a, uint32(bq)))
	if S == 0 {
		goto ba
	}
	gk = m.G5
	if S != gk {
		goto bb
	}
ba:
	cL = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if cL != 0 {
		bq = cL
		goto a9
	}
	br = 0
	D = br
	d = br
	f = br
bc:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cO
	cP = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[146])))
	bt = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[147])))
	gn = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, gm, bt, gn)
	a = m.M
	if ak == cO {
		goto bd
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cQ {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cQ + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ak
	E = ak
bf:
	gv = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gw = m.G21
	if gv == gw {
		goto bg
	}
	Z = 0
	al = E
	cY = -2147483645
	cZ = ch
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	o = Fn11296(m, al, cZ, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	if Z == 0 {
		goto B
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c0 {
		goto B
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c1
	if c1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c2 {
		goto ao
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c3
	if c3 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if o != 0 {
		goto bi
	}
	k = e
	l = 132
d:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dF
	aO = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aO == dF {
		goto C
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dG {
		goto C
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dH
	if dH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
C:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dI
	aP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aP == dI {
		goto D
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dJ {
		goto D
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dK
	if dK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
D:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aQ
	dL = *(*int32)(unsafe.Add(a, uint32(Y)+88))
	gK = m.G15
	if dL == aQ {
		ap = l
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	G = *(*int32)(unsafe.Add(a, uint32(gK)))
	if T == G {
		goto E
	}
	gL = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(gL)+84))
	if dM&67108864 == 0 {
		goto bj
	}
	gM = Fn11418(m, T, G)
	a = m.M
	bA = gM
ap:
	if bA == 0 {
		ap = l
		goto g
	}
E:
	aR = m.G1
	Fn11305(m, aR+75979, l, aR+1361)
	a = m.M
	Fn11413(m, Y, b+136, b+132, b+140)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[146])))
	bB = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[148])))
	gV = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, gU, bB, gV)
	a = m.M
	if ao == 0 {
		goto bk
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dR {
		y = ao
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dR + 1
	y = ao
aq:
	gZ = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[149])))
	g0 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(g0)+72))
	if dV == 0 {
		goto bl
	}
	g1 = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, y, dU)
	a = m.M
	p = g1
bm:
	aS = 139
	if p != 0 {
		goto bn
	}
	aY = 0
	aZ = y
	a0 = aQ
	a1 = aS
F:
	eJ = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	a2 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = D
	if a2 == 0 {
		goto G
	}
	eK = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eK {
		goto G
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eL
	if eL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
G:
	if d == 0 {
		goto H
	}
	eM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eM {
		goto H
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eN
	if eN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	eO = 0
	if f == eO {
		goto I
	}
	eP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eP {
		goto I
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eQ
	if eQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	aq = w
	ar = aj
	H = aY
	I = aZ
	J = g
	K = a0
	as = k
	at = a1
	L = eO
	goto f
aW:
	C = 0
	b0 = m.Env.PyObject_Call(m, u, bX, P)
	a = m.M
	if b0 == C {
		aq = C
		ar = C
		H = t
		I = C
		J = C
		K = C
		as = C
		at = O
		L = C
		goto f
	}
	aD = b0
	goto af
a1:
	be = ca + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = be
	if be == 0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	cc = be
bp:
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cd
	if cd != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto x
bo:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	cb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cb {
		goto x
	}
	cc = cb
	goto bp
ar:
	if 1073741823 < bh {
		goto as
	}
	cg = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cg
	if cg != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
as:
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		g = v
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ag + 1
	if ag == 1073741823 {
		g = v
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ag
	if ag != 0 {
		g = v
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	g = v
	goto i
aj:
	bf = m.Env.PySequence_List(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bf
	if bf != 0 {
		goto bq
	}
	bg = 0
	eR = aE
	eS = bg
	eT = h
	eU = bg
	eV = af
	eW = bg
	goto ab
a2:
	cf = ce + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cf
	bh = cf
	v = h
	goto ar
bq:
	f2 = *(*int32)(unsafe.Add(a, uint32(h)))
	bh = f2
	v = bf
	goto ar
e:
	bG = 0
	aq = Q
	ar = R
	H = ae
	I = bG
	J = g
	K = bG
	as = e
	at = af
	L = bG
	goto f
at:
	aY = eH
	aZ = 0
	a0 = aQ
	a1 = eI
	goto F
g:
	eH = 0
	eI = ap
	goto at
au:
	ap = 139
	goto g
ak:
	eB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eB {
		goto av
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eC
	if eC != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
av:
	eD = m.G5
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < eE {
		eG = eD
		goto br
	}
	eF = m.G5
	*(*int32)(unsafe.Add(a, uint32(eF))) = eE + 1
	eG = eF
br:
	au = ez
	av = eA
	a7 = eG
	aw = ey
	goto aa
bs:
	ey = n
	ez = w
	eA = aj
	goto ak
a:
	hb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cK < hb {
		e = n
		Q = w
		R = aj
		bi = cK
		goto a3
	}
	goto bs
J:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = bF
	goto a
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cz
	cS = m.G1
	if X != 0 {
		goto bu
	}
	cT = 24961
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cS + cT
	gs = m.G24
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, cS+48057, b+32)
	a = m.M
	ae = bp
	goto e
a6:
	i = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if i != 0 {
		goto bw
	}
	ae = 0
	goto e
bx:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ai
	cs = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cs {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cs + 1
by:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bl
	ct = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ct {
		bm = ai
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ct + 1
	bm = ai
	goto am
al:
	if ah < 3 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	f8 = m.G1
	f9 = m.G24
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_Format(m, ga, f8+94881, b)
	a = m.M
	ae = 0
	goto e
a5:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cp == 2 {
		goto bx
	}
	ah = cp
	goto al
bz:
	bk = 0
	if ah < bk {
		ae = bk
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah
	cq = m.G1
	if ah == 1 {
		goto bA
	}
	cr = 24961
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cq + cr
	gc = m.G24
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_Format(m, gd, cq+48057, b+16)
	a = m.M
	ae = bk
	goto e
bA:
	cr = 95378
	goto bB
bw:
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cw {
		goto aw
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cx
	if cx != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aw:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bn
	gf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(gf)+112))
	X = m.T0[bo].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = X
	if X == bn {
		cz = bn
		goto bC
	}
	cy = m.T0[bo].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cy
	if cy != 0 {
		goto bD
	}
	cz = 1
bC:
	cA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cA {
		goto ax
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cB
	if cB != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ax:
	bp = 0
	gg = Fn11409(m)
	a = m.M
	if gg == bp {
		goto bt
	}
	ae = bp
	goto e
bD:
	cC = 0
	gh = m.T0[bo].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	gi = Fn11414(m, gh)
	a = m.M
	if !(cC <= gi) {
		cD = 0
		aq = Q
		ar = R
		H = cC
		I = cD
		J = g
		K = cD
		as = e
		at = af
		L = i
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cE {
		w = X
		goto y
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cF
	if cF != 0 {
		w = X
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	w = X
	goto y
bb:
	cM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cM {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cM + 1
bE:
	bs = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cN {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cN + 1
bF:
	gl = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	D = S
	d = bs
	f = gl
	goto bc
bd:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto ay
	}
	gp = m.G15
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_GivenExceptionMatches(m, cR, gq)
	a = m.M
	if gr != 0 {
		goto bG
	}
	k = e
	l = 132
	goto d
ay:
	bu = Fn11308(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bu
	if bu != 0 {
		E = bu
		goto bf
	}
	k = e
	l = 132
	goto d
bG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bu:
	cT = 95378
	goto bv
bg:
	aI = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cU {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cU + 1
bH:
	cV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cV {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cV + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aJ
	cW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cW {
		goto az
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cX
	if cX != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
az:
	Z = aI
	al = aJ
	cY = 4
	cZ = b + 112
	goto bh
bi:
	gx = m.G12
	if o == gx {
		goto aA
	}
	gy = m.G11
	if o == gy {
		goto aA
	}
	gz = m.G5
	if o != gz {
		goto bJ
	}
aA:
	gA = m.G12
	c5 = base.B2i32(o == gA)
bK:
	c6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c6 {
		goto aB
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c7
	if c7 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aB:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c8
	if c5 == c8 {
		goto bL
	}
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c9
	da = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[146])))
	bv = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[150])))
	gC = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, gB, bv, gC)
	a = m.M
	if am == c9 {
		goto bM
	}
	db = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < db {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = db + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = am
	F = am
bO:
	gG = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gH = m.G21
	if gG == gH {
		goto bP
	}
	do = -2147483647
	an = F
	aa = 0
	dp = b + 116
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	x = Fn11296(m, an, dp, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = x
	if aa == 0 {
		goto K
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dq {
		goto K
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dr
	if dr != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	ds = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ds {
		goto aC
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dt
	if dt != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aC:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = du
	if x == du {
		goto L
	}
	if e == 0 {
		goto M
	}
	dv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dv {
		goto M
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dw
	if dw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	gI = m.G5
	if x == gI {
		goto aD
	}
	gJ = m.Env.PyObject_SetAttr(m, r, w, x)
	a = m.M
	if gJ != -1 {
		goto aD
	}
	ab = x
	ac = 136
aE:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aN == 0 {
		k = ab
		l = ac
		goto d
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dD {
		k = ab
		l = ac
		goto d
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dE
	if dE != 0 {
		k = ab
		l = ac
		goto d
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	k = ab
	l = ac
	goto d
bJ:
	c4 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= c4 {
		c5 = c4
		goto bK
	}
	ab = e
	ac = 132
	goto aE
L:
	ab = e
	ac = 134
	goto aE
bL:
	dd = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = D
	if aK == 0 {
		goto N
	}
	de = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < de {
		goto N
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = df
	if df != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
N:
	if d == 0 {
		goto O
	}
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dg {
		goto O
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dh
	if dh != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	if f == 0 {
		n = e
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < di {
		n = e
		goto a
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dj
	if dj != 0 {
		n = e
		goto a
	}
	bF = e
	goto J
bM:
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		goto aF
	}
	gD = m.G15
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = m.Env.PyErr_GivenExceptionMatches(m, dc, gE)
	a = m.M
	if gF != 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	goto L
aF:
	bw = Fn11308(m, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bw
	if bw != 0 {
		F = bw
		goto bO
	}
	goto L
bR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
bP:
	aL = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dk {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = dk + 1
bS:
	dl = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dl {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = dl + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aM
	dm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dm {
		goto aG
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dn
	if dn != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aG:
	do = 2
	an = aM
	aa = aL
	dp = b + 112
	goto bQ
aD:
	if d == 0 {
		goto P
	}
	dx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dx {
		goto P
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dy
	if dy != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	if D == 0 {
		goto Q
	}
	dz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dz {
		goto Q
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dA
	if dA != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	if f == 0 {
		n = x
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(dB <= 1073741823) {
		n = x
		goto a
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dC
	if dC == 0 {
		bF = x
		goto J
	}
	n = x
	goto a
bj:
	gN = *(*int32)(unsafe.Add(a, uint32(T)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+84))
	if -1 < gO {
		goto j
	}
	if -1 < dM {
		goto j
	}
	gP = *(*int32)(unsafe.Add(a, uint32(T)+84))
	if gP&1073741824 == 0 {
		goto j
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(G)+87)))
	if gQ&64 == 0 {
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(T)+172))
	if bx == 0 {
		goto bU
	}
	dN = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if dN < 1 {
		ap = l
		goto g
	}
	by = bx + 16
	dO = dN
bV:
	gR = *(*int32)(unsafe.Add(a, uint32(by)))
	if gR == G {
		goto E
	}
	dP = dO + -1
	if dP == 0 {
		ap = l
		goto g
	}
	by = by + 4
	dO = dP
	goto bV
j:
	gT = m.Env.PyErr_GivenExceptionMatches(m, T, G)
	a = m.M
	bA = gT
	goto ap
bU:
	bz = T
bW:
	if bz == 0 {
		goto bX
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bz)+128))
	if dQ != G {
		bz = dQ
		goto bW
	}
	goto E
bX:
	gS = m.G18
	bA = base.B2i32(G == gS)
	goto ap
bk:
	dS = m.Env.PyErr_Occurred(m)
	a = m.M
	if dS == 0 {
		goto bY
	}
	gW = m.G15
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_GivenExceptionMatches(m, dS, gX)
	a = m.M
	if gY == 0 {
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bY:
	dT = Fn11308(m, bB)
	a = m.M
	if dT == 0 {
		goto au
	}
	y = dT
	goto aq
bl:
	g2 = m.Env.PyObject_GetAttr(m, y, dU)
	a = m.M
	p = g2
	goto bm
bn:
	dW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dW {
		goto aH
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dX
	if dX != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aH:
	g3 = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[151])))
	g4 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(g4)+72))
	if dZ == 0 {
		goto bZ
	}
	g5 = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, r, dY)
	a = m.M
	U = g5
b0:
	if U == 0 {
		eH = p
		eI = aS
		goto at
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g8 = m.G21
	if g7 == g8 {
		goto b1
	}
	ad = p
	V = 0
	d4 = -2147483645
	d5 = ch
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	g9 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g9
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = U
	d6 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ha
	W = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[153])))
	if W == 0 {
		aY = ad
		aZ = U
		a0 = V
		a1 = aS
		goto F
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d7 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = d7 + 1
b3:
	aT = m.Env.PyObject_Vectorcall(m, ad, d5, d4, W)
	a = m.M
	if V == 0 {
		goto R
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d8 {
		goto R
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = d9
	if d9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
R:
	ea = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ea {
		goto aI
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eb
	if eb != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aI:
	ec = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ec {
		goto aJ
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ed
	if ed != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aJ:
	ee = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ee {
		goto aK
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ef
	if ef != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aK:
	if aT != 0 {
		goto b4
	}
	bE = 0
	aY = bE
	aZ = bE
	a0 = bE
	a1 = aS
	goto F
bZ:
	g6 = m.Env.PyObject_GetAttr(m, r, dY)
	a = m.M
	U = g6
	goto b0
b1:
	bC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(p)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < d0 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = d0 + 1
b5:
	d1 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < d1 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = d1 + 1
b6:
	d2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d2 {
		goto aL
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d3
	if d3 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aL:
	ad = bC
	V = bD
	d4 = 4
	d5 = b + 112
	goto b2
b4:
	eg = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eg {
		goto aM
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eh
	if eh != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aM:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aU == 0 {
		goto S
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ei {
		goto S
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ej
	if ej != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
S:
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ek
	aV = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aV == ek {
		goto T
	}
	el = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < el {
		goto T
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = em
	if em != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
T:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = en
	aW = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aW == en {
		goto U
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eo {
		goto U
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ep
	if ep != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
U:
	eq = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	aX = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = D
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = er
	if aX == er {
		goto V
	}
	es = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < es {
		goto V
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = et
	if et != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
V:
	if d == 0 {
		goto W
	}
	eu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eu {
		goto W
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ev
	if ev != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	if f == 0 {
		n = k
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ew {
		n = k
		goto a
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ex
	if ex != 0 {
		n = k
		goto a
	}
	bF = k
	goto J
}
func Fn11738(m *base.Module, l0 int32) int32 {
	a := m.M
	var e7, c, e8, bP, e9, fa, fb, bQ, bR, aS, aT, bS, bT, bU, bV, bW int32
	var bX, bg, fc, fd, fe, ff, bh, bY, bi, bZ, fg, b0, bj, fh, bk, fi int32
	var b1, bl, b2, b3, bm, b4, b5, bn, aU, bo, bp, b6, fj, b7, b8, aV int32
	var fk, aW, fl, b9, f, g, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv int32
	var fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL int32
	var fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1 int32
	var f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh int32
	var gi, gj, bq, gk, gl, gm, gn, V, br, gp, gq, ca, gr, gs, cb, gt int32
	var p, cc, cd, aX, ce, W, cf, gu, gv, gw, cg, ch, X, ci, gx, gy int32
	var gz, cj, ck, cl, cm, cn, gA, gB, L, co, gC, cp, Y, cq, gD, gE int32
	var gF, cr, cs, ct, cu, gG, gH, Z, gI, aa, cv, cw, gJ, ab, cx, cy int32
	var gK, x, cz, cA, gL, gM, y, cB, gN, gO, cC, gP, gQ, gR, N, aY int32
	var aZ, a0, a1, cD, cE, q, cF, cG, cH, cI, a2, gS, gT, O, gU, gV int32
	var gW, ac, ad, cJ, cK, cL, cM, ae, cN, cO, cP, cQ, gX, af, cR, cS int32
	var cT, gY, gZ, g0, cU, cV, g1, g2, ag, cW, g3, g4, g5, cX, cY, g6 int32
	var g7, z, g8, g9, ah, ha, ai, cZ, c0, aj, c1, c2, c3, c4, c5, hb int32
	var ak, c6, c7, bs, c8, hc, hd, he, c9, da, hf, hg, al, hh, am, db int32
	var dc, hi, r, dd, de, aH, a3, hj, hk, an, hl, ao, df, dg, hm, ap int32
	var dh, di, A, dj, dk, dl, dm, hn, ho, aq, hp, ar, dn, do, hq, as int32
	var dp, dq, dr, s, ds, dt, du, dv, aI, a4, hr, hs, at, ht, au, dw int32
	var dx, hu, av, dy, dz, B, dA, dB, dC, dD, hv, hw, aw, hx, ax, dE int32
	var dF, hy, ay, dG, dH, dI, az, dJ, dK, dL, dM, hz, aA, dN, dO, hA int32
	var aB, dP, dQ, hB, aC, dR, dS, hC, aD, dT, dU, dV, dW, hD, hE, hF int32
	var dX, dY, aE, dZ, d0, hG, hH, hI, d1, d2, C, d3, d4, bt, bu, bv int32
	var d5, bw, aJ, aK, d6, d7, a5, a6, t, u, v, d8, i, j, h, k int32
	var l, d9, ea, D, E, F, G, eb, ec, aL, aM, P, ed, ee, H, I int32
	var ef, eg, eh, d, b, hJ, hK, hL, hM, hN, aN, aO, hO, a7, ei, hP int32
	var a8, bx, aP, by, bz, bA, hQ, hR, hS, hT, hU, ej, ek, bB, el, hV int32
	var a9, em, w, bC, Q, en, o, eo, ep, bD, eq, er, es, et, eu, ev int32
	var hW, hX, ew, ex, ey, aF, e, aG, ba, ez, eA, eB, eC, eD, eE, hY int32
	var R, bb, eF, eG, hZ, J, eH, h0, bc, bE, aQ, bF, bG, bH, h1, eI int32
	var eJ, aR, bI, h2, bJ, eK, eL, eM, S, h3, h4, eN, bK, bL, h5, K int32
	var bd, bM, be, eO, eP, bN, T, eQ, eR, eS, eT, eU, h6, h7, eV, h8 int32
	var eW, eX, n, h9, ia, eY, U, ib, eZ, e0, e1, e2, e3, ic, bf, id int32
	var e4, e5, ie, ig, e6, bO int32
	var ih, ii, ij, ik, il, im int64
	_, _, _ = fg, hX, ib
	e7 = m.G0
	c = e7 - 240
	m.G0 = c
	e8 = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[154])))
	if bP == 0 {
		goto aD
	}
	if bP != l0 {
		goto aE
	}
	bO = 0
x:
	m.G0 = c + 240
	return bO
aD:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bQ {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bQ + 1
aF:
	bR = m.G1
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[154]))) = l0
	aS = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[155]))) = aS
	aT = 0
	if aS == aT {
		C = aT
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bS {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bS + 1
aG:
	bT = m.G1
	bU = m.Env.PyImport_AddModuleRef(m, bT+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[156]))) = bU
	if bU == 0 {
		C = aT
		goto e
	}
	bV = m.G1
	bW = m.Env.PyImport_AddModuleRef(m, bV+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[157]))) = bW
	if bW == 0 {
		C = aT
		goto e
	}
	bX = 0
	bg = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[154])))
	fd = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[156])))
	fe = m.Env.PyObject_SetAttrString(m, fc, bg+76223, fd)
	a = m.M
	if fe < bX {
		C = bX
		goto e
	}
	ff = m.G7
	bh = *(*int32)(unsafe.Add(a, uint32(ff)))
	if bh&-65536 == 51314688 {
		goto aH
	}
	bY = 16
	*(*int32)(unsafe.Add(a, uint32(c+bY))) = int32(uint32(bh) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+20))) = int32(uint32(bh)>>(uint(bY)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c))) = 64424509443
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bi + 21846
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bi + 49329
	bZ = c + 32
	fg = m.Env.PyOS_snprintf(m, bZ, int32(200), bi+66380, c)
	a = m.M
	b0 = 1
	bj = 0
	fh = m.Env.PyErr_WarnEx(m, bj, bZ, b0)
	a = m.M
	if fh < bj {
		d = bj
		b = b0
		goto a
	}
aH:
	bk = 0
	fi = m.G1
	b1 = m.Env.PyTuple_New(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[158]))) = b1
	if b1 == bk {
		C = bk
		goto e
	}
	bl = 0
	b2 = m.G1
	b3 = m.Env.PyBytes_FromStringAndSize(m, b2+95378, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[159]))) = b3
	if b3 == bl {
		C = bl
		goto e
	}
	bm = 0
	b4 = m.G1
	b5 = m.Env.PyUnicode_FromStringAndSize(m, b4+95378, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[160]))) = b5
	if b5 == bm {
		d = bm
		b = 1
		goto a
	}
	bn = 0
	aU = bn
	bo = bn
	bp = bn
aI:
	b6 = m.G1
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(b6+626848+aU))))
	b7 = fj & 31
	b8 = 0
	aV = m.Env.PyUnicode_DecodeUTF8(m, b6+626928+bo, b7, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aV
	if aV == b8 {
		aW = aV
		goto y
	}
	if uint32(bp) < 2 {
		aW = aV
		goto y
	}
	m.Env.PyUnicode_InternInPlace(m, c+32)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aW = fk
y:
	if aW == 0 {
		goto aJ
	}
	fl = m.G1
	*(*int32)(unsafe.Add(a, uint32(fl+935268+aU+24))) = aW
	b9 = bp + 1
	if b9 != 19 {
		aU = aU + 4
		bo = bo + b7
		bp = b9
		goto aI
	}
	f = 0
	g = 1
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[161])))
	fo = m.Env.PyObject_Hash(m, fn)
	a = m.M
	if fo == -1 {
		d = f
		b = g
		goto a
	}
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[162])))
	fr = m.Env.PyObject_Hash(m, fq)
	a = m.M
	if fr == -1 {
		d = f
		b = g
		goto a
	}
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[163])))
	fu = m.Env.PyObject_Hash(m, ft)
	a = m.M
	if fu == -1 {
		d = f
		b = g
		goto a
	}
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[164])))
	fx = m.Env.PyObject_Hash(m, fw)
	a = m.M
	if fx == -1 {
		d = f
		b = g
		goto a
	}
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[165])))
	fA = m.Env.PyObject_Hash(m, fz)
	a = m.M
	if fA == -1 {
		d = f
		b = g
		goto a
	}
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[166])))
	fD = m.Env.PyObject_Hash(m, fC)
	a = m.M
	if fD == -1 {
		d = f
		b = g
		goto a
	}
	fE = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[167])))
	fG = m.Env.PyObject_Hash(m, fF)
	a = m.M
	if fG == -1 {
		d = f
		b = g
		goto a
	}
	fH = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[168])))
	fJ = m.Env.PyObject_Hash(m, fI)
	a = m.M
	if fJ == -1 {
		d = f
		b = g
		goto a
	}
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[169])))
	fM = m.Env.PyObject_Hash(m, fL)
	a = m.M
	if fM == -1 {
		d = f
		b = g
		goto a
	}
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[170])))
	fP = m.Env.PyObject_Hash(m, fO)
	a = m.M
	if fP == -1 {
		d = f
		b = g
		goto a
	}
	fQ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[171])))
	fS = m.Env.PyObject_Hash(m, fR)
	a = m.M
	if fS == -1 {
		d = f
		b = g
		goto a
	}
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[172])))
	fV = m.Env.PyObject_Hash(m, fU)
	a = m.M
	if fV == -1 {
		d = f
		b = g
		goto a
	}
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[173])))
	fY = m.Env.PyObject_Hash(m, fX)
	a = m.M
	if fY == -1 {
		d = f
		b = g
		goto a
	}
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[174])))
	f1 = m.Env.PyObject_Hash(m, f0)
	a = m.M
	if f1 == -1 {
		d = f
		b = g
		goto a
	}
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[175])))
	f4 = m.Env.PyObject_Hash(m, f3)
	a = m.M
	if f4 == -1 {
		d = f
		b = g
		goto a
	}
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[176])))
	f7 = m.Env.PyObject_Hash(m, f6)
	a = m.M
	if f7 == -1 {
		d = f
		b = g
		goto a
	}
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[177])))
	ga = m.Env.PyObject_Hash(m, f9)
	a = m.M
	if ga == -1 {
		d = f
		b = g
		goto a
	}
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[178])))
	gd = m.Env.PyObject_Hash(m, gc)
	a = m.M
	if gd == -1 {
		d = f
		b = g
		goto a
	}
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[179])))
	gg = m.Env.PyObject_Hash(m, gf)
	a = m.M
	if gg == -1 {
		d = f
		b = g
		goto a
	}
	gh = m.Env.PyErr_Occurred(m)
	a = m.M
	if gh != 0 {
		goto k
	}
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[180])))
	if gj == 0 {
		goto aK
	}
	bq = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[154])))
	gl = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[173])))
	gm = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[171])))
	gn = m.Env.PyObject_SetAttr(m, gk, gl, gm)
	a = m.M
	if gn < 0 {
		goto k
	}
aK:
	V = 1
	br = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if br == 0 {
		C = V
		goto e
	}
	gp = m.G1
	gq = m.Env.PyDict_GetItemString(m, br, gp+21846)
	a = m.M
	if gq != 0 {
		goto aL
	}
	ca = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[154])))
	gs = m.Env.PyDict_SetItemString(m, br, ca+21846, gr)
	a = m.M
	if gs < 0 {
		goto k
	}
aL:
	cb = m.G1
	ih = *(*int64)(unsafe.Add(a, uint32(cb)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ih
	gt = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[177])))
	p = Fn11739(m, gt, c+32, 2)
	a = m.M
	if p != 0 {
		goto aM
	}
	d = V
	b = 4
a:
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[154])))
	if hK == 0 {
		goto aN
	}
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[155])))
	if d^1|base.B2i32(hM == 0) != 0 {
		goto f
	}
	hN = m.G1
	aN = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[181])))
	if aO == 0 {
		goto l
	}
	hO = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[182])))
	if a7 < 1 {
		goto z
	}
	ei = a7 + -1
	hP = *(*int32)(unsafe.Add(a, uint32(aO+ei<<3)+4))
	if hP < b {
		goto l
	}
	if a7 == 1 {
		goto z
	}
	a8 = 0
	bx = ei
aO:
	aP = int32(uint32(bx-a8)>>1) + a8
	by = *(*int32)(unsafe.Add(a, uint32(aO+aP<<3)+4))
	if b < by {
		bz = a8
		bA = aP
		goto aP
	}
	if b <= by {
		bB = aP
		goto aQ
	}
	bz = aP + 1
	bA = bx
aP:
	if bz < bA {
		a8 = bz
		bx = bA
		goto aO
	}
	ej = aP
	ek = by
aR:
	bB = ej + base.B2i32(ek < b)
aQ:
	if a7 <= bB {
		goto l
	}
	el = aO + bB<<3
	hV = *(*int32)(unsafe.Add(a, uint32(el)+4))
	if hV != b {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < em {
		n = a9
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = em + 1
	n = a9
c:
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[155])))
	eY = 0
	U = m.Env.PyFrame_New(m, aN, n, ia, eY)
	a = m.M
	if U == eY {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = b
	ib = m.Env.PyTraceBack_Here(m, U)
	a = m.M
aS:
	eZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eZ {
		goto A
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e0
	if e0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	if U == 0 {
		goto f
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e1 {
		goto f
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e2
	if e2 != 0 {
		goto f
	}
	e3 = U
aT:
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
f:
	ic = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[154])))
	if bf == 0 {
		goto g
	}
	id = m.G1
	*(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[154]))) = 0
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
g:
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[154])))
	if ig != 0 {
		goto aU
	}
	e6 = -1
aV:
	bO = e6
	goto x
aE:
	e9 = m.G1
	fa = m.G6
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	m.Env.PyErr_SetString(m, fb, e9+90552)
	a = m.M
	bO = -1
	goto x
k:
	eh = 1
	d = eh
	b = eh
	goto a
h:
	ef = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ef {
		d = V
		b = H
		goto a
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eg
	if eg != 0 {
		d = V
		b = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	d = V
	b = H
	goto a
m:
	if P == 0 {
		goto p
	}
	ed = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ed {
		goto p
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ee
	if ee != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
p:
	if aM == 0 {
		d = V
		b = aL
		goto a
	}
	H = aL
	I = aM
	goto h
i:
	eb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eb {
		aL = D
		aM = F
		P = G
		goto m
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ec
	if ec != 0 {
		aL = D
		aM = F
		P = G
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	aL = D
	aM = F
	P = G
	goto m
b:
	d9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d9 {
		goto B
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ea
	if ea != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	if j == 0 {
		aL = i
		aM = k
		P = l
		goto m
	}
	D = i
	E = j
	F = k
	G = l
	goto i
d:
	d8 = 0
	i = t
	j = d8
	h = u
	k = v
	l = d8
	goto b
n:
	t = a5
	u = a6
	v = 0
	goto d
C:
	t = 10
	u = d7
	v = 0
	goto d
j:
	d6 = 0
	D = aJ
	E = aK
	F = d6
	G = d6
	goto i
q:
	aJ = 10
	aK = bw
	goto j
r:
	d5 = 0
	i = bt
	j = d5
	h = bu
	k = d5
	l = bv
	goto b
D:
	D = 23
	E = d4
	F = A
	G = 0
	goto i
E:
	D = 25
	E = d3
	F = B
	G = 0
	goto i
e:
	d = C
	b = 1
	goto a
aJ:
	C = 0
	goto e
aM:
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[168])))
	aX = 4
	ce = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[167])))
	W = Fn11740(m, p, ce)
	a = m.M
	if W == 0 {
		a5 = aX
		a6 = p
		goto n
	}
	cf = 0
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[155])))
	gw = m.Env.PyDict_SetItem(m, gv, ce, W)
	a = m.M
	if gw < cf {
		aY = aX
		aZ = W
		a0 = p
		a1 = cf
		goto o
	}
	cg = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cg {
		goto F
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ch
	if ch != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
F:
	X = Fn11740(m, p, cd)
	a = m.M
	if X == 0 {
		a5 = aX
		a6 = p
		goto n
	}
	ci = 0
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[155])))
	gz = m.Env.PyDict_SetItem(m, gy, cd, X)
	a = m.M
	if gz < ci {
		aY = aX
		aZ = X
		a0 = p
		a1 = ci
		goto o
	}
	cj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cj {
		goto G
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ck
	if ck != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
G:
	cl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cl {
		goto H
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cm
	if cm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	cn = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[179])))
	L = Fn11739(m, gB, c+32, 1)
	a = m.M
	if L != 0 {
		goto aW
	}
	d = 1
	b = 5
	goto a
aX:
	cD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cD {
		goto I
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cE
	if cE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	q = Fn11743(m, x, N)
	a = m.M
	if q != 0 {
		goto aY
	}
	D = 10
	E = x
	F = 0
	G = N
	goto i
o:
	i = aY
	j = aZ
	h = a0
	k = a1
	l = 0
	goto b
aW:
	co = 5
	gC = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[169])))
	Y = Fn11740(m, L, cp)
	a = m.M
	if Y == 0 {
		a5 = co
		a6 = L
		goto n
	}
	cq = 0
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[155])))
	gF = m.Env.PyDict_SetItem(m, gE, cp, Y)
	a = m.M
	if gF < cq {
		aY = co
		aZ = Y
		a0 = L
		a1 = cq
		goto o
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cr {
		goto J
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cs
	if cs != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
J:
	ct = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ct {
		goto K
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cu
	if cu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	gG = m.G43
	gH = m.G20
	Z = m.Env.PyNumber_Or(m, gH, gG)
	a = m.M
	if Z == 0 {
		d = 1
		b = 10
		goto a
	}
	gI = m.G34
	aa = m.Env.PyNumber_Or(m, Z, gI)
	a = m.M
	if aa == 0 {
		d7 = Z
		goto C
	}
	cv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cv {
		goto L
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cw
	if cw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
L:
	gJ = m.G33
	ab = m.Env.PyNumber_Or(m, aa, gJ)
	a = m.M
	if ab == 0 {
		bw = aa
		goto q
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cx {
		goto M
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cy
	if cy != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
M:
	gK = m.G35
	x = m.Env.PyNumber_Or(m, ab, gK)
	a = m.M
	if x == 0 {
		d7 = ab
		goto C
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cz {
		goto N
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cA
	if cA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
N:
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[168])))
	y = Fn11741(m, gM)
	a = m.M
	if y == 0 {
		bw = x
		goto q
	}
	cB = *(*int32)(unsafe.Add(a, uint32(y)+4))
	gN = m.G9
	gO = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[163])))
	if cB == gN {
		goto aZ
	}
	gP = m.G32
	if cB != gP {
		goto a0
	}
aZ:
	gQ = Fn11742(m, y, cC)
	a = m.M
	N = gQ
a1:
	if N != 0 {
		goto aX
	}
	aY = 10
	aZ = x
	a0 = y
	a1 = 0
	goto o
a0:
	gR = m.Env.PyObject_GetItem(m, y, cC)
	a = m.M
	N = gR
	goto a1
aY:
	cF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cF {
		goto O
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cG
	if cG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
O:
	cH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cH {
		goto P
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cI
	if cI != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
P:
	a2 = 10
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[167])))
	O = Fn11741(m, gT)
	a = m.M
	if O == 0 {
		a5 = a2
		a6 = q
		goto n
	}
	gU = m.G20
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gU
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = gW
	ac = m.Env.PyTuple_FromArray(m, c+32, int32(2))
	a = m.M
	if ac == 0 {
		bt = a2
		bu = q
		bv = O
		goto r
	}
	ad = Fn11744(m, O, ac)
	a = m.M
	if ad == 0 {
		i = a2
		j = ac
		h = q
		k = 0
		l = O
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cJ {
		goto Q
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cK
	if cK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Q:
	cL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cL {
		goto R
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cM
	if cM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
R:
	ae = Fn11743(m, q, ad)
	a = m.M
	if ae == 0 {
		t = a2
		u = q
		v = ad
		goto d
	}
	cN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cN {
		goto S
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cO
	if cO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	cP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cP {
		goto T
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cQ
	if cQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
T:
	gX = m.G5
	af = Fn11743(m, ae, gX)
	a = m.M
	if af == 0 {
		bw = ae
		goto q
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cR {
		goto U
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cS
	if cS != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
U:
	cT = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[155])))
	gZ = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[163])))
	g0 = m.Env.PyDict_SetItem(m, gY, gZ, af)
	a = m.M
	if !(0 <= g0) {
		H = 10
		I = af
		goto h
	}
	cU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cU {
		goto V
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cV
	if cV != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
V:
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[163])))
	ag = Fn11741(m, g2)
	a = m.M
	if ag == 0 {
		d = 1
		b = 11
		goto a
	}
	cW = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[155])))
	g4 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[164])))
	g5 = m.Env.PyDict_SetItem(m, g3, g4, ag)
	a = m.M
	if !(0 <= g5) {
		H = 11
		I = ag
		goto h
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cX {
		goto W
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cY
	if cY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
W:
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[167])))
	z = Fn11741(m, g7)
	a = m.M
	if z == 0 {
		d = 1
		b = 12
		goto a
	}
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[163])))
	ah = Fn11741(m, g9)
	a = m.M
	if ah == 0 {
		H = 12
		I = z
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ah
	ha = m.G20
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ha
	ai = m.Env.PyTuple_FromArray(m, c+32, int32(2))
	a = m.M
	if ai == 0 {
		D = 12
		E = ah
		F = z
		G = 0
		goto i
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cZ {
		goto X
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c0
	if c0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
X:
	aj = Fn11744(m, z, ai)
	a = m.M
	if aj == 0 {
		c1 = 0
		i = 12
		j = c1
		h = ai
		k = z
		l = c1
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c2 {
		goto Y
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c3
	if c3 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Y:
	c4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c4 {
		goto Z
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c5
	if c5 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Z:
	hb = m.G5
	ak = Fn11743(m, aj, hb)
	a = m.M
	if ak == 0 {
		aJ = 12
		aK = aj
		goto j
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c6 {
		goto aa
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c7
	if c7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aa:
	bs = 0
	c8 = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[155])))
	hd = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[165])))
	he = m.Env.PyDict_SetItem(m, hc, hd, ak)
	a = m.M
	if !(bs <= he) {
		t = 12
		u = ak
		v = bs
		goto d
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c9 {
		goto ab
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = da
	if da != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ab:
	hf = m.G43
	hg = m.G20
	al = m.Env.PyNumber_Or(m, hg, hf)
	a = m.M
	if al == 0 {
		d = 1
		b = 19
		goto a
	}
	hh = m.G34
	am = m.Env.PyNumber_Or(m, al, hh)
	a = m.M
	if am == 0 {
		t = 20
		u = al
		v = bs
		goto d
	}
	db = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < db {
		goto ac
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dc
	if dc != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ac:
	hi = m.G33
	r = m.Env.PyNumber_Or(m, am, hi)
	a = m.M
	if r == 0 {
		aJ = 21
		aK = am
		goto j
	}
	dd = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dd {
		goto ad
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = de
	if de != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ad:
	aH = 0
	a3 = 22
	hj = m.G5
	hk = m.G20
	an = m.Env.PyNumber_Or(m, hk, hj)
	a = m.M
	if an == aH {
		bt = a3
		bu = r
		bv = aH
		goto r
	}
	hl = m.G50
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = hl
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = an
	ao = m.Env.PyTuple_FromArray(m, c+32, int32(2))
	a = m.M
	if ao == 0 {
		i = a3
		j = an
		h = r
		k = 0
		l = aH
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < df {
		goto ae
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dg
	if dg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ae:
	hm = m.G31
	ap = Fn11744(m, hm, ao)
	a = m.M
	if ap == 0 {
		i = a3
		j = 0
		h = r
		k = ao
		l = aH
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dh {
		goto af
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = di
	if di != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
af:
	A = Fn11743(m, r, ap)
	a = m.M
	if A == 0 {
		i = a3
		j = ap
		h = r
		k = 0
		l = aH
		goto b
	}
	dj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dj {
		goto ag
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dk
	if dk != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ag:
	dl = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dl {
		goto ah
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dm
	if dm != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ah:
	hn = m.G5
	ho = m.G43
	aq = m.Env.PyNumber_Or(m, ho, hn)
	a = m.M
	if aq == 0 {
		H = 23
		I = A
		goto h
	}
	hp = m.G50
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = hp
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aq
	ar = m.Env.PyTuple_FromArray(m, c+32, int32(2))
	a = m.M
	if ar == 0 {
		d4 = aq
		goto D
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dn {
		goto ai
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = do
	if do != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ai:
	hq = m.G31
	as = Fn11744(m, hq, ar)
	a = m.M
	if as == 0 {
		dp = 0
		i = 23
		j = dp
		h = ar
		k = A
		l = dp
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dq {
		goto aj
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dr
	if dr != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aj:
	s = Fn11743(m, A, as)
	a = m.M
	if s == 0 {
		d4 = as
		goto D
	}
	ds = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ds {
		goto ak
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dt
	if dt != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ak:
	du = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < du {
		goto al
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dv
	if dv != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
al:
	aI = 0
	a4 = 24
	hr = m.G5
	hs = m.G34
	at = m.Env.PyNumber_Or(m, hs, hr)
	a = m.M
	if at == aI {
		bt = a4
		bu = s
		bv = aI
		goto r
	}
	ht = m.G50
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ht
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = at
	au = m.Env.PyTuple_FromArray(m, c+32, int32(2))
	a = m.M
	if au == 0 {
		i = a4
		j = at
		h = s
		k = 0
		l = aI
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dw {
		goto am
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dx
	if dx != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
am:
	hu = m.G31
	av = Fn11744(m, hu, au)
	a = m.M
	if av == 0 {
		i = a4
		j = 0
		h = s
		k = au
		l = aI
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dy {
		goto an
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dz
	if dz != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
an:
	B = Fn11743(m, s, av)
	a = m.M
	if B == 0 {
		i = a4
		j = av
		h = s
		k = 0
		l = aI
		goto b
	}
	dA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dA {
		goto ao
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dB
	if dB != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ao:
	dC = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dC {
		goto ap
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dD
	if dD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ap:
	hv = m.G5
	hw = m.G33
	aw = m.Env.PyNumber_Or(m, hw, hv)
	a = m.M
	if aw == 0 {
		H = 25
		I = B
		goto h
	}
	hx = m.G50
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = hx
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aw
	ax = m.Env.PyTuple_FromArray(m, c+32, int32(2))
	a = m.M
	if ax == 0 {
		d3 = aw
		goto E
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dE {
		goto aq
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dF
	if dF != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aq:
	hy = m.G31
	ay = Fn11744(m, hy, ax)
	a = m.M
	if ay == 0 {
		dG = 0
		i = 25
		j = dG
		h = ax
		k = B
		l = dG
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dH {
		goto ar
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dI
	if dI != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ar:
	az = Fn11743(m, B, ay)
	a = m.M
	if az == 0 {
		d3 = ay
		goto E
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dJ {
		goto as
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dK
	if dK != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
as:
	dL = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dL {
		goto at
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dM
	if dM != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = az
	hz = m.G20
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = hz
	aA = m.Env.PyTuple_FromArray(m, c+32, int32(2))
	a = m.M
	if aA == 0 {
		t = 16
		u = az
		v = 0
		goto d
	}
	dN = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dN {
		goto au
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dO
	if dO != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
au:
	hA = m.G31
	aB = Fn11744(m, hA, aA)
	a = m.M
	if aB == 0 {
		aJ = 16
		aK = aA
		goto j
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dP {
		goto av
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dQ
	if dQ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
av:
	hB = m.G50
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = hB
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aB
	aC = m.Env.PyTuple_FromArray(m, c+32, int32(2))
	a = m.M
	if aC == 0 {
		t = 15
		u = aB
		v = 0
		goto d
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dR {
		goto aw
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dS
	if dS != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aw:
	hC = m.G31
	aD = Fn11744(m, hC, aC)
	a = m.M
	if aD == 0 {
		aJ = 15
		aK = aC
		goto j
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dT {
		goto ax
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dU
	if dU != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ax:
	dV = 0
	dW = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[155])))
	hE = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[166])))
	hF = m.Env.PyDict_SetItem(m, hD, hE, aD)
	a = m.M
	if !(dV <= hF) {
		t = 15
		u = aD
		v = dV
		goto d
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dX {
		goto ay
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dY
	if dY != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ay:
	aE = m.Env.PyDict_New(m)
	a = m.M
	if aE == 0 {
		goto k
	}
	dZ = 0
	d0 = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[155])))
	hH = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[175])))
	hI = m.Env.PyDict_SetItem(m, hG, hH, aE)
	a = m.M
	if !(dZ <= hI) {
		t = 1
		u = aE
		v = dZ
		goto d
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d1 {
		goto g
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d2
	if d2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto g
l:
	w = *(*int32)(unsafe.Add(a, uint32(aN)+88))
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(aN)+88)) = bC
	if w == bC {
		goto a2
	}
	Q = *(*int32)(unsafe.Add(a, uint32(w)+4))
	en = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < en {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = en + 1
a3:
	o = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if o == 0 {
		goto az
	}
	eo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eo {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = eo + 1
az:
	ep = m.G1
	bD = m.Env.PyCode_NewEmpty(m, ep+2360, ep+21841, b)
	a = m.M
	if bD != 0 {
		goto a4
	}
	eq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eq {
		goto aA
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = er
	if er != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aA:
	es = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < es {
		goto aB
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = et
	if et != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aB:
	if o == 0 {
		goto f
	}
	eu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eu {
		goto f
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ev
	if ev == 0 {
		e3 = o
		goto aT
	}
	goto f
z:
	hU = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	ej = 0
	ek = hU
	goto aR
aN:
	hQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hQ != 0 {
		goto g
	}
	hR = m.G1
	hS = m.G3
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	m.Env.PyErr_SetString(m, hT, hR+21841)
	a = m.M
	goto g
s:
	ba = *(*int32)(unsafe.Add(a, uint32(aN)+88))
	*(*int32)(unsafe.Add(a, uint32(aN)+88)) = w
	if ba == 0 {
		goto t
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ez {
		goto t
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eA
	if eA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
t:
	if aG == 0 {
		goto u
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eB {
		goto u
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eC
	if eC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
u:
	if aF == 0 {
		goto v
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eD {
		goto v
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eE
	if eE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
v:
	hY = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[181])))
	if R != 0 {
		goto a5
	}
	bb = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if bb == 0 {
		n = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(bb))) = e
	eF = m.G1
	*(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[181]))) = bb
	*(*int64)(unsafe.Add(a, uint32(eF)+uint32(_consts[182]))) = 274877906945
	eG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eG {
		n = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eG + 1
	n = e
	goto c
a2:
	ew = 0
	ex = m.G1
	ey = m.Env.PyCode_NewEmpty(m, ex+2360, ex+21841, b)
	a = m.M
	if ey == ew {
		goto f
	}
	aF = ew
	e = ey
	aG = bC
	goto s
a4:
	hW = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if hW == o {
		aF = o
		e = bD
		aG = Q
		goto s
	}
	hX = m.Env.PyException_SetTraceback(m, w, o)
	a = m.M
	aF = o
	e = bD
	aG = Q
	goto s
a5:
	hZ = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[182])))
	if J < 1 {
		goto aC
	}
	eH = J + -1
	h0 = *(*int32)(unsafe.Add(a, uint32(R+eH<<3)+4))
	if h0 < b {
		S = J
		goto w
	}
	if J == 1 {
		goto aC
	}
	bc = 0
	bE = eH
a6:
	aQ = int32(uint32(bE-bc)>>1) + bc
	bF = *(*int32)(unsafe.Add(a, uint32(R+aQ<<3)+4))
	if b < bF {
		bG = bc
		bH = aQ
		goto a7
	}
	if b <= bF {
		aR = aQ
		goto a8
	}
	bG = aQ + 1
	bH = bE
a7:
	if bG < bH {
		bc = bG
		bE = bH
		goto a6
	}
	eI = aQ
	eJ = bF
a9:
	aR = eI + base.B2i32(eJ < b)
a8:
	if J <= aR {
		S = aR
		goto w
	}
	bI = R + aR<<3
	h2 = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if h2 != b {
		S = aR
		goto w
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = e
	eK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eK {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eK + 1
ba:
	eL = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eL {
		n = e
		goto c
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eM
	if eM != 0 {
		n = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	n = e
	goto c
w:
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[183])))
	if J != h4 {
		K = J
		bd = R
		goto bb
	}
	eN = J + 64
	bK = m.Env.PyMem_Realloc(m, R, eN<<3)
	a = m.M
	if bK == 0 {
		n = e
		goto c
	}
	bL = m.G1
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[183]))) = eN
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[181]))) = bK
	h5 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[182])))
	K = h5
	bd = bK
bb:
	if K <= S {
		eV = K
		goto bc
	}
	bM = (K - S) & 3
	if bM == 0 {
		bN = K
		goto bd
	}
	be = K<<3 + bd + -8
	eO = bM
be:
	ii = *(*int64)(unsafe.Add(a, uint32(be)))
	*(*int64)(unsafe.Add(a, uint32(be+8))) = ii
	eP = eO + -1
	if eP != 0 {
		be = be + -8
		eO = eP
		goto be
	}
	bN = K - bM
bd:
	if 4294967292 < uint32(S-K) {
		goto bf
	}
	T = bN<<3 + bd + -32
	eQ = bN
bg:
	eR = T + 24
	ij = *(*int64)(unsafe.Add(a, uint32(eR)))
	*(*int64)(unsafe.Add(a, uint32(T+32))) = ij
	eS = T + 16
	ik = *(*int64)(unsafe.Add(a, uint32(eS)))
	eT = T + 8
	il = *(*int64)(unsafe.Add(a, uint32(eT)))
	*(*int64)(unsafe.Add(a, uint32(eS))) = il
	*(*int64)(unsafe.Add(a, uint32(eR))) = ik
	im = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(eT))) = im
	eU = eQ + -4
	if S < eU {
		T = T + -32
		eQ = eU
		goto bg
	}
bf:
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[182])))
	eV = h7
bc:
	h8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[182]))) = eV + 1
	eW = bd + S<<3
	*(*int32)(unsafe.Add(a, uint32(eW))) = e
	*(*int32)(unsafe.Add(a, uint32(eW)+4)) = b
	eX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eX {
		n = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eX + 1
	n = e
	goto c
aC:
	h1 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	eI = 0
	eJ = h1
	goto a9
aU:
	e6 = 0
	goto aV
}
