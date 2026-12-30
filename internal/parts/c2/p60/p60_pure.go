//go:build !arm64 && !amd64

package p60

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p59"
	"unsafe"
)

func Fn1819(m *base.Module, l0 int32) int32 {
	a := m.M
	var fQ, b, fR, bT, fS, fT, fU, bU, bV, aQ, bc, bW, bX, bY, bZ, b0 int32
	var b1, bd, fV, fW, fX, fY, be, b2, bf, b3, fZ, b4, bg, f0, b5, f1 int32
	var b6, b7, b8, b9, ca, cb, cc, bh, s, cd, as, ce, cf, bi, f2, f3 int32
	var Z, aR, R, f4, f5, cg, ch, f6, ci, cj, bj, at, f7, f8, bk, aS int32
	var bl, bm, aT, aU, bn, aV, bo, bp, f9, ga, ck, cl, aW, gb, aX, cm int32
	var cn, gc, co, cp, gd, au, cq, ge, cr, gf, cs, gg, ct, gh, cu, cv int32
	var cw, bq, gi, gj, gk, cx, gl, cy, av, cz, cA, cB, cC, gm, gn, cD int32
	var gp, gq, gr, gs, br, gt, gu, gv, gw, bs, gx, gy, cE, gz, gA, z int32
	var bt, gB, gC, gD, gE, cF, gF, aa, gG, S, cG, gH, cH, ab, cI, gI int32
	var gJ, gK, cJ, cK, cL, cM, cN, gL, gM, T, cO, gN, cP, ac, cQ, gO int32
	var gP, gQ, cR, cS, cT, cU, cV, gR, gS, U, cW, gT, cX, ad, cY, gU int32
	var gV, gW, cZ, c0, c1, c2, c3, gX, gY, V, c4, gZ, c5, ae, c6, g0 int32
	var g1, g2, c7, c8, c9, da, bu, g3, g4, g5, y, db, dc, aY, dd, af int32
	var de, g6, g7, g8, df, dg, ag, dh, g9, ha, hb, di, dj, dk, dl, hc int32
	var hd, ah, he, hf, aw, ai, dm, dn, do, dp, dq, dr, hg, hh, hi, ds int32
	var dt, h, du, aj, dv, hj, hk, hl, dw, dx, hm, hn, ho, dy, dz, hp int32
	var hq, hr, bv, dA, hs, ht, hu, ax, hv, hw, hx, hy, q, hz, aZ, hA int32
	var hB, dB, dC, hC, hD, G, hE, dD, hF, dE, hG, hH, bw, dF, dG, hI int32
	var hJ, ay, dH, dI, hK, hL, hM, dJ, dK, i, dL, az, dM, hN, hO, hP int32
	var dN, dO, hQ, hR, hS, dP, dQ, hT, hU, hV, bx, dR, hW, hX, hY, aA int32
	var hZ, h0, h1, h2, r, h3, a0, h4, h5, dS, dT, h6, h7, H, h8, dU int32
	var h9, dV, ia, ib, by, dW, dX, ic, id, aB, dY, dZ, ie, ig, ih, d0 int32
	var d1, A, bz, d2, d3, ii, ij, ik, aC, il, im, in, io, I, ip, aD int32
	var d4, d5, iq, ir, is, d6, d7, d8, it, iu, aE, ak, d9, ea, eb, ec int32
	var iv, iw, ix, ed, ee, ef, al, eg, iy, iz, iA, eh, ei, iB, iC, J int32
	var iD, ej, iE, ek, iF, iG, W, el, em, iH, iI, aF, en, iJ, iK, am int32
	var eo, ep, eq, er, es, et, iL, iM, iN, eu, ev, iO, iP, K, iQ, ew int32
	var iR, ex, iS, iT, B, ey, ez, iU, iV, bA, bB, eA, eB, eC, eD, aG int32
	var bC, eE, eF, iW, iX, t, eG, eH, eI, iY, iZ, eJ, eK, eL, eM, a1 int32
	var i0, eN, i1, bD, a2, a3, a4, eO, aH, a5, j, C, i2, i3, eP, i4 int32
	var bE, eQ, bF, eR, eS, bG, bH, eT, eU, i5, i6, i7, eV, eW, D, eX int32
	var eY, i8, i9, ja, aI, jb, jc, jd, je, L, jf, aJ, eZ, e0, jg, jh int32
	var ji, e1, e2, x, e3, bI, e4, jj, jk, jl, e5, jm, jn, jo, aK, jp int32
	var jq, jr, js, N, jt, aL, e6, ju, jv, jw, e7, e8, an, e9, jx, jy int32
	var jz, fa, fb, ao, a6, fc, jA, jB, jC, fd, fe, jD, jE, O, jF, ff int32
	var jG, fg, jH, jI, E, fh, fi, fj, jJ, jK, bJ, bK, fk, fl, fm, fn int32
	var aM, bL, fo, fp, ap, fq, fr, fs, jL, jM, jN, ft, fu, aq, ar, u int32
	var v, w, fv, l, k, n, o, p, fw, fx, a7, a8, a9, ba, fy, fz int32
	var aN, aO, aP, e, f, g, fA, fB, X, Y, P, Q, fC, fD, fE, bM int32
	var bN, fF, fG, jO, jP, jQ, bO, bP, fH, fI, fJ, fK, c, d, jR, fL int32
	var jS, jT, bQ, fM, bb, jU, fN, fO, jV, jW, jX, jY, F, jZ, j0, fP int32
	var bR, bS int32
	_, _, _, _, _, _ = fZ, hz, h3, ip, jf, jt
	fQ = m.G0
	b = fQ - 256
	m.G0 = b
	fR = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[0])))
	if bT == 0 {
		goto ar
	}
	if bT != l0 {
		goto as
	}
	bR = 0
	bS = b
u:
	m.G0 = bS + 256
	return bR
ar:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bU {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bU + 1
at:
	bV = m.G1
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[0]))) = l0
	aQ = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[1]))) = aQ
	bc = 0
	if aQ != 0 {
		goto au
	}
	c = bc
	d = 1
a:
	jR = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[0])))
	if fL == 0 {
		goto av
	}
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[1])))
	if c^1|base.B2i32(jT == 0) != 0 {
		bb = fL
		goto aw
	}
	bQ = m.G1
	Fn1833(m, bQ+59981, d, bQ+4294)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[0])))
	if fM == 0 {
		F = b
		goto f
	}
	bb = fM
aw:
	jU = m.G1
	*(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[0]))) = 0
	fN = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fN {
		F = b
		goto f
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fO
	if fO != 0 {
		F = b
		goto f
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	F = b
f:
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[0])))
	if j0 != 0 {
		goto ax
	}
	fP = -1
ay:
	bR = fP
	bS = F
	goto u
as:
	fS = m.G1
	fT = m.G6
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	m.Env.PyErr_SetString(m, fU, fS+122848)
	a = m.M
	bR = -1
	bS = b
	goto u
au:
	bW = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bW {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bW + 1
az:
	bX = m.G1
	bY = m.Env.PyImport_AddModuleRef(m, bX+19590)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[2]))) = bY
	if bY == 0 {
		c = bc
		d = 1
		goto a
	}
	bZ = m.G1
	b0 = m.Env.PyImport_AddModuleRef(m, bZ+63221)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[3]))) = b0
	if b0 == 0 {
		c = bc
		d = 1
		goto a
	}
	b1 = 0
	bd = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[0])))
	fW = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[2])))
	fX = m.Env.PyObject_SetAttrString(m, fV, bd+95542, fW)
	a = m.M
	if !(b1 <= fX) {
		c = b1
		d = 1
		goto a
	}
	fY = m.G7
	be = *(*int32)(unsafe.Add(a, uint32(fY)))
	if be&-65536 == 51314688 {
		goto aA
	}
	b2 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(be) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(be)>>(uint(b2)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bf + 59986
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bf + 54148
	b3 = b + 48
	fZ = m.Env.PyOS_snprintf(m, b3, int32(200), bf+72410, b+b2)
	a = m.M
	b4 = 1
	bg = 0
	f0 = m.Env.PyErr_WarnEx(m, bg, b3, b4)
	a = m.M
	if f0 < bg {
		c = bg
		d = b4
		goto a
	}
aA:
	b5 = 0
	f1 = m.G1
	b6 = m.Env.PyTuple_New(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[4]))) = b6
	if b6 == 0 {
		c = b5
		d = 1
		goto a
	}
	b7 = 0
	b8 = m.G1
	b9 = m.Env.PyBytes_FromStringAndSize(m, b8+124857, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[5]))) = b9
	if b9 == 0 {
		c = b7
		d = 1
		goto a
	}
	ca = 0
	cb = m.G1
	cc = m.Env.PyUnicode_FromStringAndSize(m, cb+124857, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[6]))) = cc
	if cc == 0 {
		c = ca
		d = 1
		goto a
	}
	bh = 0
	s = m.Env.PyBytes_FromStringAndSize(m, bh, int32(1565))
	a = m.M
	if s == bh {
		c = bh
		d = 1
		goto a
	}
	cd = b + 52
	as = s + 16
	ce = 0
	cf = ce
	bi = ce
aB:
	f2 = m.G1
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(f2+222592+bi))))
	Z = cf
	aR = f3 | 65280
	R = bi + 1
aC:
	if aR&1 == 0 {
		goto aD
	}
	f4 = m.G1
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(f4+222592+R))))
	*(*uint8)(unsafe.Add(a, uint32(as+Z))) = uint8(f5)
	cg = 1
	aT = Z + cg
	aU = R + cg
aE:
	if 1565 <= uint32(aT) {
		goto aF
	}
	if aR&512 == 0 {
		cf = aT
		bi = aU
		goto aB
	}
	Z = aT
	aR = int32(uint32(aR) >> 1)
	R = aU
	goto aC
aF:
	if aU != 1078 {
		goto aG
	}
	bn = 0
	aV = bn
	bo = bn
	bp = bn
aH:
	f9 = m.G1
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(f9+222240+aV))))
	ck = ga & 127
	cl = 0
	aW = m.Env.PyUnicode_DecodeUTF8(m, as+bo, ck, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW
	if aW == cl {
		aX = aW
		goto v
	}
	if uint32(bp) < 18 {
		aX = aW
		goto v
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aX = gb
v:
	if aX != 0 {
		goto aI
	}
	cm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cm {
		goto l
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cn
	if cn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	c = 0
	d = 1
	goto a
aD:
	ch = R + 2
	f6 = m.G1
	ci = f6 + 222592 + R
	cj = int32(*(*int8)(unsafe.Add(a, uint32(ci))))
	bj = cj & 255
	at = int32(*(*uint8)(unsafe.Add(a, uint32(ci+1))))
	if cj <= -1 {
		goto aJ
	}
	bk = ch
	aS = at
	bl = bj
w:
	bm = aS + 3
	if bm == 0 {
		goto aK
	}
	base.MemoryCopy(m, as+Z, as+(Z-(bl+aS))+-3, bm)
aK:
	aT = bm + Z
	aU = bk
	goto aE
aJ:
	if !(base.I32_extend8_s(at) < 0) {
		bk = ch
		aS = at & 31
		bl = at<<2&384 + bj
		goto w
	}
	f7 = m.G1
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(f7+222592+R+2))))
	bk = R + 3
	aS = f8
	bl = at<<7&16256 + bj
	goto w
x:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = fJ
	d = fK
	goto a
aG:
	jO = m.G1
	jP = m.G6
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	m.Env.PyErr_SetString(m, jQ, jO+71391)
	a = m.M
	bO = 0
	bP = 1
	fH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fH {
		c = bO
		d = bP
		goto a
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fI
	if fI != 0 {
		c = bO
		d = bP
		goto a
	}
	fJ = bO
	fK = bP
	goto x
aL:
	gd = m.G1
	au = as + co
	cq = m.Env.PyBytes_FromStringAndSize(m, au, int32(41))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[7]))) = cq
	if cq == 0 {
		goto h
	}
	ge = m.G1
	cr = m.Env.PyBytes_FromStringAndSize(m, au+41, int32(42))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[8]))) = cr
	if cr == 0 {
		goto h
	}
	gf = m.G1
	cs = m.Env.PyBytes_FromStringAndSize(m, au+83, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[9]))) = cs
	if cs == 0 {
		goto h
	}
	gg = m.G1
	ct = m.Env.PyBytes_FromStringAndSize(m, au+99, int32(229))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[10]))) = ct
	if ct == 0 {
		goto h
	}
	gh = m.G1
	cu = m.Env.PyBytes_FromStringAndSize(m, au+328, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[11]))) = cu
	if cu == 0 {
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cv {
		goto y
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cw
	if cw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	bq = 124
aM:
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi+962116+bq)))
	gk = m.Env.PyObject_Hash(m, gj)
	a = m.M
	if gk == -1 {
		goto l
	}
	cx = bq + 4
	if cx != 488 {
		bq = cx
		goto aM
	}
	gl = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = gl
	cy = 1
	av = m.Env.PyTuple_Pack(m, cy, b)
	a = m.M
	if av == 0 {
		goto aN
	}
	cz = m.G1
	cA = Fn1820(m, 0, cz+791856, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[12]))) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cB {
		cD = cA
		goto aO
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cC
	if cC != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aP:
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[12])))
	cD = gn
aO:
	if cD != 0 {
		goto z
	}
aN:
	gp = m.Env.PyErr_Occurred(m)
	a = m.M
	if gp == 0 {
		goto z
	}
	c = 1
	d = cy
	goto a
aI:
	gc = m.G1
	*(*int32)(unsafe.Add(a, uint32(gc+962116+aV+124))) = aX
	co = bo + ck
	cp = bp + 1
	if cp != 86 {
		aV = aV + 4
		bo = co
		bp = cp
		goto aH
	}
	goto aL
h:
	bM = 0
	bN = 1
	fF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fF {
		c = bM
		d = bN
		goto a
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fG
	if fG == 0 {
		fJ = bM
		fK = bN
		goto x
	}
	c = bM
	d = bN
	goto a
z:
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq != 0 {
		goto e
	}
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[13])))
	if gs == 0 {
		goto aQ
	}
	br = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[0])))
	gu = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[14])))
	gv = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[15])))
	gw = m.Env.PyObject_SetAttr(m, gt, gu, gv)
	a = m.M
	if gw < 0 {
		goto e
	}
aQ:
	bs = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bs == 0 {
		goto e
	}
	gx = m.G1
	gy = m.Env.PyDict_GetItemString(m, bs, gx+59986)
	a = m.M
	if gy != 0 {
		goto aR
	}
	cE = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[0])))
	gA = m.Env.PyDict_SetItemString(m, bs, cE+59986, gz)
	a = m.M
	if gA < 0 {
		goto e
	}
aR:
	z = m.G1
	bt = m.G16
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[16]))) = bt
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[17]))) = bt
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[18]))) = bt
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[19]))) = z + 962580
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[20]))) = z + 962540
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[21]))) = z + 962472
	gB = Fn1821(m)
	a = m.M
	if gB < 0 {
		goto e
	}
	gC = Fn1822(m)
	a = m.M
	if gC < 0 {
		goto e
	}
	gD = Fn1823(m)
	a = m.M
	if gD < 0 {
		goto e
	}
	gE = Fn1824(m)
	a = m.M
	if gE < 0 {
		goto e
	}
	cF = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gF
	aa = 1
	gG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[23])))
	S = Fn1825(m, gG, b+48, aa)
	a = m.M
	if S != 0 {
		goto aS
	}
	c = aa
	d = 56
	goto a
e:
	fE = 1
	c = fE
	d = fE
	goto a
aS:
	cG = 56
	gH = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[22])))
	ab = Fn1826(m, S, cH)
	a = m.M
	if ab == 0 {
		aq = cG
		ar = S
		goto g
	}
	cI = 0
	gI = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[1])))
	gK = m.Env.PyDict_SetItem(m, gJ, cH, ab)
	a = m.M
	if cI <= gK {
		goto aT
	}
	l = cG
	k = S
	n = cI
	o = ab
	p = 0
c:
	fw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fw {
		goto A
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fx
	if fx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	if o == 0 {
		aN = l
		aO = n
		aP = p
		goto m
	}
	a7 = l
	a8 = n
	a9 = o
	ba = p
aU:
	fy = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fy {
		aN = a7
		aO = a8
		aP = ba
		goto m
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fz
	if fz != 0 {
		aN = a7
		aO = a8
		aP = ba
		goto m
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	aN = a7
	aO = a8
	aP = ba
m:
	if aO == 0 {
		X = aN
		Y = aP
		goto i
	}
	e = aN
	f = aO
	g = aP
b:
	fA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fA {
		X = e
		Y = g
		goto i
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fB
	if fB != 0 {
		X = e
		Y = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	X = e
	Y = g
i:
	if Y == 0 {
		c = aa
		d = X
		goto a
	}
	P = X
	Q = Y
j:
	fC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fC {
		c = aa
		d = P
		goto a
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fD
	if fD != 0 {
		c = aa
		d = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	c = aa
	d = P
	goto a
d:
	fv = 0
	l = u
	k = v
	n = fv
	o = w
	p = fv
	goto c
g:
	u = aq
	v = ar
	w = 0
	goto d
aT:
	cJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cJ {
		goto B
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cK
	if cK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
B:
	cL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cL {
		goto C
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cM
	if cM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
C:
	cN = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[25])))
	T = Fn1825(m, gM, b+48, 1)
	a = m.M
	if T == 0 {
		c = 1
		d = 57
		goto a
	}
	cO = 57
	gN = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[24])))
	ac = Fn1826(m, T, cP)
	a = m.M
	if ac == 0 {
		aq = cO
		ar = T
		goto g
	}
	cQ = 0
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[1])))
	gQ = m.Env.PyDict_SetItem(m, gP, cP, ac)
	a = m.M
	if !(cQ <= gQ) {
		l = cO
		k = T
		n = cQ
		o = ac
		p = 0
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cR {
		goto D
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cS
	if cS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
D:
	cT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cT {
		goto E
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cU
	if cU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
E:
	cV = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[27])))
	U = Fn1825(m, gS, b+48, 1)
	a = m.M
	if U == 0 {
		c = 1
		d = 59
		goto a
	}
	cW = 59
	gT = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[26])))
	ad = Fn1826(m, U, cX)
	a = m.M
	if ad == 0 {
		aq = cW
		ar = U
		goto g
	}
	cY = 0
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[1])))
	gW = m.Env.PyDict_SetItem(m, gV, cX, ad)
	a = m.M
	if !(cY <= gW) {
		l = cW
		k = U
		n = cY
		o = ad
		p = 0
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cZ {
		goto F
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c0
	if c0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
F:
	c1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c1 {
		goto G
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c2
	if c2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
G:
	c3 = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[29])))
	V = Fn1825(m, gY, b+48, 1)
	a = m.M
	if V == 0 {
		c = 1
		d = 60
		goto a
	}
	c4 = 60
	gZ = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[28])))
	ae = Fn1826(m, V, c5)
	a = m.M
	if ae == 0 {
		aq = c4
		ar = V
		goto g
	}
	c6 = 0
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[1])))
	g2 = m.Env.PyDict_SetItem(m, g1, c5, ae)
	a = m.M
	if !(c6 <= g2) {
		l = c4
		k = V
		n = c6
		o = ae
		p = 0
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c7 {
		goto H
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c8
	if c8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
H:
	c9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c9 {
		goto I
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = da
	if da != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
I:
	bu = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[32])))
	y = Fn1825(m, g5, b+48, 2)
	a = m.M
	if y == 0 {
		c = 1
		d = 61
		goto a
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[31])))
	aY = 61
	dd = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[30])))
	af = Fn1826(m, y, dd)
	a = m.M
	if af == 0 {
		aq = aY
		ar = y
		goto g
	}
	de = 0
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[1])))
	g8 = m.Env.PyDict_SetItem(m, g7, dd, af)
	a = m.M
	if !(de <= g8) {
		l = aY
		k = y
		n = de
		o = af
		p = 0
		goto c
	}
	df = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < df {
		goto J
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dg
	if dg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
J:
	ag = Fn1826(m, y, dc)
	a = m.M
	if ag == 0 {
		aq = aY
		ar = y
		goto g
	}
	dh = 0
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[1])))
	hb = m.Env.PyDict_SetItem(m, ha, dc, ag)
	a = m.M
	if !(dh <= hb) {
		l = aY
		k = y
		n = dh
		o = ag
		p = 0
		goto c
	}
	di = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < di {
		goto K
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dj
	if dj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
K:
	dk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dk {
		goto L
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dl
	if dl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[22])))
	ah = Fn1827(m, hd)
	a = m.M
	if ah == 0 {
		goto M
	}
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[14])))
	aw = Fn1827(m, hf)
	a = m.M
	if aw != 0 {
		goto aV
	}
	e = 63
	f = ah
	g = 0
	goto b
M:
	c = 1
	d = 63
	goto a
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	ai = Fn1828(m, ah, b+52, -2147483647)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dm {
		goto N
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dn
	if dn != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
N:
	do = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < do {
		goto O
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dp
	if dp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
O:
	if ai == 0 {
		goto M
	}
	dq = 0
	dr = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[1])))
	hh = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[33])))
	hi = m.Env.PyDict_SetItem(m, hg, hh, ai)
	a = m.M
	if !(dq <= hi) {
		u = 63
		v = ai
		w = dq
		goto d
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ds {
		goto P
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dt
	if dt != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
P:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		c = 1
		d = 66
		goto a
	}
	du = 0
	aj = 66
	dv = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[34])))
	hk = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[35])))
	hl = m.Env.PyDict_SetItem(m, h, hj, hk)
	a = m.M
	if hl < du {
		u = aj
		v = h
		w = du
		goto d
	}
	dw = 0
	dx = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[36])))
	hn = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[37])))
	ho = m.Env.PyDict_SetItem(m, h, hm, hn)
	a = m.M
	if ho < dw {
		u = aj
		v = h
		w = dw
		goto d
	}
	dy = 0
	dz = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[38])))
	hq = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[39])))
	hr = m.Env.PyDict_SetItem(m, h, hp, hq)
	a = m.M
	if hr < dy {
		u = aj
		v = h
		w = dy
		goto d
	}
	bv = 0
	dA = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[40])))
	ht = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[26])))
	hu = m.Env.PyDict_SetItem(m, h, hs, ht)
	a = m.M
	if hu < bv {
		u = aj
		v = h
		w = bv
		goto d
	}
	ax = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[41])))
	hw = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[42])))
	hx = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[1])))
	hy = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[43])))
	q = Fn1829(m, ax+791776, hv, hw, hx, hy)
	a = m.M
	if q == 0 {
		u = aj
		v = h
		w = bv
		goto d
	}
	hz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	aZ = 0
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[44])))
	dB = m.Env.PyObject_CallObject(m, hB, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = dB
	if dB == 0 {
		l = aj
		k = h
		n = q
		o = aZ
		p = 0
		goto c
	}
	dC = 69
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[31])))
	G = Fn1827(m, hD)
	a = m.M
	if G == 0 {
		l = dC
		k = h
		n = q
		o = aZ
		p = 0
		goto c
	}
	hE = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[45])))
	hF = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(hF)+72))
	if dE == 0 {
		goto aW
	}
	hG = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, G, dD)
	a = m.M
	bw = hG
aX:
	if bw == 0 {
		l = dC
		k = h
		n = q
		o = aZ
		p = G
		goto c
	}
	dF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dF {
		goto Q
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dG
	if dG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(q)+76)) = h
	hI = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(hI)+8)) = bw
	hJ = m.G2
	*(*int32)(unsafe.Add(a, uint32(q)+72)) = hJ + 879
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ay + 1
	if ay == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	dH = 0
	dI = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[1])))
	hL = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[41])))
	hM = m.Env.PyDict_SetItem(m, hK, hL, q)
	a = m.M
	if dH <= hM {
		goto aY
	}
	e = 66
	f = q
	g = dH
	goto b
aW:
	hH = m.Env.PyObject_GetAttr(m, G, dD)
	a = m.M
	bw = hH
	goto aX
aY:
	dJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dJ {
		goto R
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dK
	if dK != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		c = 1
		d = 87
		goto a
	}
	dL = 0
	az = 87
	dM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[34])))
	hO = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[35])))
	hP = m.Env.PyDict_SetItem(m, i, hN, hO)
	a = m.M
	if hP < dL {
		e = az
		f = i
		g = dL
		goto b
	}
	dN = 0
	dO = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[36])))
	hR = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[37])))
	hS = m.Env.PyDict_SetItem(m, i, hQ, hR)
	a = m.M
	if hS < dN {
		e = az
		f = i
		g = dN
		goto b
	}
	dP = 0
	dQ = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[46])))
	hU = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[47])))
	hV = m.Env.PyDict_SetItem(m, i, hT, hU)
	a = m.M
	if hV < dP {
		e = az
		f = i
		g = dP
		goto b
	}
	bx = 0
	dR = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[40])))
	hX = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[48])))
	hY = m.Env.PyDict_SetItem(m, i, hW, hX)
	a = m.M
	if hY < bx {
		e = az
		f = i
		g = bx
		goto b
	}
	aA = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[49])))
	h0 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[42])))
	h1 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[1])))
	h2 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[50])))
	r = Fn1829(m, aA+791792, hZ, h0, h1, h2)
	a = m.M
	if r == 0 {
		e = az
		f = i
		g = bx
		goto b
	}
	h3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r)
	a = m.M
	a0 = 0
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[44])))
	dS = m.Env.PyObject_CallObject(m, h5, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = dS
	dT = 87
	if dS == 0 {
		l = dT
		k = r
		n = i
		o = 0
		p = a0
		goto c
	}
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[31])))
	H = Fn1827(m, h7)
	a = m.M
	if H == 0 {
		l = 90
		k = r
		n = i
		o = 0
		p = a0
		goto c
	}
	h8 = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[51])))
	h9 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(h9)+72))
	if dV == 0 {
		goto aZ
	}
	ia = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, H, dU)
	a = m.M
	by = ia
a0:
	if by != 0 {
		goto a1
	}
	l = 90
	k = r
	n = i
	o = H
	p = a0
	goto c
aZ:
	ib = m.Env.PyObject_GetAttr(m, H, dU)
	a = m.M
	by = ib
	goto a0
a1:
	dW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dW {
		goto S
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dX
	if dX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(r)+76)) = i
	ic = *(*int32)(unsafe.Add(a, uint32(r)+56))
	*(*int32)(unsafe.Add(a, uint32(ic)+8)) = by
	id = m.G2
	*(*int32)(unsafe.Add(a, uint32(r)+72)) = id + 880
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aB + 1
	if aB == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	dY = 0
	dZ = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[1])))
	ig = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[49])))
	ih = m.Env.PyDict_SetItem(m, ie, ig, r)
	a = m.M
	if ih < dY {
		u = dT
		v = r
		w = dY
		goto d
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d0 {
		goto T
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d1
	if d1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		c = 1
		d = 107
		goto a
	}
	bz = 0
	d2 = 107
	d3 = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[40])))
	ij = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[52])))
	ik = m.Env.PyDict_SetItem(m, A, ii, ij)
	a = m.M
	if ik < bz {
		u = d2
		v = A
		w = bz
		goto d
	}
	aC = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[53])))
	im = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[42])))
	in = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[1])))
	io = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[54])))
	I = Fn1829(m, aC+791808, il, im, in, io)
	a = m.M
	if I == 0 {
		u = d2
		v = A
		w = bz
		goto d
	}
	ip = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+76)) = A
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aD {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aD + 1
	if aD == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aD
	if aD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	d4 = 0
	d5 = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[1])))
	ir = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[53])))
	is = m.Env.PyDict_SetItem(m, iq, ir, I)
	a = m.M
	if !(d4 <= is) {
		e = 107
		f = I
		g = d4
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d6 {
		goto U
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d7
	if d7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
U:
	d8 = 152
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[53])))
	aE = Fn1827(m, iu)
	a = m.M
	if aE == 0 {
		c = 1
		d = d8
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	ak = Fn1828(m, aE, b+52, -2147483648)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d9 {
		goto V
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ea
	if ea != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
V:
	if ak == 0 {
		c = 1
		d = d8
		goto a
	}
	eb = 0
	ec = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[1])))
	iw = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[55])))
	ix = m.Env.PyDict_SetItem(m, iv, iw, ak)
	a = m.M
	if !(eb <= ix) {
		e = 152
		f = ak
		g = eb
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ed {
		goto W
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ee
	if ee != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
W:
	ef = 0
	al = m.Env.PyList_New(m, ef)
	a = m.M
	if al == 0 {
		c = 1
		d = 155
		goto a
	}
	eg = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[1])))
	iz = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[56])))
	iA = m.Env.PyDict_SetItem(m, iy, iz, al)
	a = m.M
	if !(0 <= iA) {
		e = 155
		f = al
		g = ef
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eh {
		goto X
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ei
	if ei != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
X:
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[24])))
	J = Fn1827(m, iC)
	a = m.M
	if J == 0 {
		goto Y
	}
	iD = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[57])))
	iE = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(iE)+72))
	if ek == 0 {
		goto a2
	}
	iF = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, J, ej)
	a = m.M
	W = iF
a3:
	if W != 0 {
		goto a4
	}
	u = 157
	v = J
	w = 0
	goto d
Y:
	c = 1
	d = 157
	goto a
a2:
	iG = m.Env.PyObject_GetAttr(m, J, ej)
	a = m.M
	W = iG
	goto a3
a4:
	el = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < el {
		goto Z
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = em
	if em != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Z:
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[28])))
	aF = Fn1827(m, iI)
	a = m.M
	if aF == 0 {
		en = 0
		a7 = 157
		a8 = en
		a9 = W
		ba = en
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iK
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	am = Fn1828(m, W, b+52, -2147483646)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eo {
		goto aa
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ep
	if ep != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aa:
	eq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eq {
		goto ab
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = er
	if er != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ab:
	if am == 0 {
		goto Y
	}
	es = 0
	et = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[1])))
	iM = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[59])))
	iN = m.Env.PyDict_SetItem(m, iL, iM, am)
	a = m.M
	if !(es <= iN) {
		e = 157
		f = am
		g = es
		goto b
	}
	eu = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eu {
		goto ac
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ev
	if ev != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ac:
	iO = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[59])))
	K = Fn1827(m, iP)
	a = m.M
	if K == 0 {
		goto ad
	}
	iQ = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[60])))
	iR = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(iR)+72))
	if ex == 0 {
		goto a5
	}
	iS = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, K, ew)
	a = m.M
	B = iS
a6:
	if B != 0 {
		goto a7
	}
	u = 159
	v = K
	w = 0
	goto d
ad:
	c = 1
	d = 159
	goto a
a5:
	iT = m.Env.PyObject_GetAttr(m, K, ew)
	a = m.M
	B = iT
	goto a6
a7:
	ey = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ey {
		goto ae
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ez
	if ez != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ae:
	iU = *(*int32)(unsafe.Add(a, uint32(B)+4))
	iV = m.G12
	if iU == iV {
		goto a8
	}
	aG = B
	bC = 0
	eE = cd
	eF = -2147483647
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bC
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iX
	t = Fn1828(m, aG, eE, eF)
	a = m.M
	Fn1818(m, bC)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eG {
		goto af
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eH
	if eH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
af:
	if t == 0 {
		goto ad
	}
	eI = *(*int32)(unsafe.Add(a, uint32(t)+4))
	iY = m.G14
	if eI == iY {
		goto ba
	}
	iZ = m.G13
	if eI != iZ {
		goto bb
	}
ba:
	eJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if eJ <= 1073741823 {
		goto bc
	}
	aH = 0
	a5 = 0
	j = t
q:
	C = a5
r:
	if aH != 0 {
		goto bd
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	i3 = m.G14
	eP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if i2 != i3 {
		goto be
	}
	if eP <= C {
		goto k
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(i4+C<<2)))
	eQ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if eQ < 1073741824 {
		eS = eQ
		bG = bE
		goto ag
	}
	bH = bE
ah:
	ao = bH
	a6 = C + 1
bf:
	fc = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[1])))
	jB = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[62])))
	jC = m.Env.PyDict_SetItem(m, jA, jB, ao)
	a = m.M
	if 0 <= jC {
		goto bg
	}
	e = 159
	f = ao
	g = j
	goto b
a8:
	bA = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < eA {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = eA + 1
bh:
	eB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < eB {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = eB + 1
bi:
	eC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eC {
		goto ai
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eD
	if eD != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ai:
	aG = bA
	bC = bB
	eE = b + 48
	eF = 2
	goto a9
aj:
	if 1073741823 < bD {
		aH = a2
		a5 = a3
		j = a4
		goto q
	}
	eO = bD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eO
	if eO != 0 {
		aH = a2
		a5 = a3
		j = a4
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	aH = a2
	a5 = a3
	j = a4
	goto q
bb:
	eM = 159
	a1 = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if a1 != 0 {
		goto bj
	}
	e = eM
	f = t
	g = 0
	goto b
bc:
	eK = eJ + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = eK
	eL = 0
	bD = eK
	a2 = eL
	a3 = eL
	a4 = t
	goto aj
bj:
	i0 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(i0)+112))
	if eN == 0 {
		e = eM
		f = t
		g = a1
		goto b
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(t)))
	bD = i1
	a2 = eN
	a3 = -1
	a4 = a1
	goto aj
k:
	eV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eV {
		goto ak
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eW
	if eW != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ak:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D != 0 {
		goto bk
	}
	c = 1
	d = 163
	goto a
bd:
	eT = m.T0[aH].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if eT != 0 {
		ao = eT
		a6 = C
		goto bf
	}
	eU = m.Env.PyErr_Occurred(m)
	a = m.M
	if eU == 0 {
		goto k
	}
	i5 = m.G25
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = Fn1832(m, eU, i6)
	a = m.M
	if i7 != 0 {
		goto bl
	}
	P = 159
	Q = j
	goto j
ag:
	*(*int32)(unsafe.Add(a, uint32(bG))) = eS + 1
	bH = bG
	goto ah
be:
	if eP <= C {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(j+16+C<<2)))
	eR = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eR {
		bH = bF
		goto ah
	}
	eS = eR
	bG = bF
	goto ag
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
bk:
	eX = 163
	eY = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[40])))
	i9 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[52])))
	ja = m.Env.PyDict_SetItem(m, D, i8, i9)
	a = m.M
	if ja < 0 {
		P = eX
		Q = D
		goto j
	}
	aI = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[63])))
	jc = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[42])))
	jd = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[1])))
	je = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[64])))
	L = Fn1829(m, aI+791824, jb, jc, jd, je)
	a = m.M
	if L == 0 {
		P = eX
		Q = D
		goto j
	}
	jf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+76)) = D
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aJ {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aJ + 1
	if aJ == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aJ
	if aJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	eZ = 0
	e0 = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[1])))
	jh = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[63])))
	ji = m.Env.PyDict_SetItem(m, jg, jh, L)
	a = m.M
	if !(eZ <= ji) {
		e = 163
		f = L
		g = eZ
		goto b
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < e1 {
		goto al
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = e2
	if e2 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
al:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		c = 1
		d = 167
		goto a
	}
	e3 = 0
	bI = 167
	e4 = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[65])))
	jk = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[52])))
	jl = m.Env.PyDict_SetItem(m, x, jj, jk)
	a = m.M
	if jl < e3 {
		e = bI
		f = x
		g = e3
		goto b
	}
	e5 = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[40])))
	jn = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[48])))
	jo = m.Env.PyDict_SetItem(m, x, jm, jn)
	a = m.M
	if !(0 <= jo) {
		e = bI
		f = x
		g = 0
		goto b
	}
	aK = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[66])))
	jq = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[42])))
	jr = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[1])))
	js = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[67])))
	N = Fn1829(m, aK+791840, jp, jq, jr, js)
	a = m.M
	if N == 0 {
		e = bI
		f = x
		g = 0
		goto b
	}
	jt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+76)) = x
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aL + 1
	if aL == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aL
	if aL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	e6 = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[1])))
	jv = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[66])))
	jw = m.Env.PyDict_SetItem(m, ju, jv, N)
	a = m.M
	if !(0 <= jw) {
		P = 167
		Q = N
		goto j
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e7 {
		goto am
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e8
	if e8 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
am:
	an = m.Env.PyDict_New(m)
	a = m.M
	if an == 0 {
		goto e
	}
	e9 = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[1])))
	jy = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[68])))
	jz = m.Env.PyDict_SetItem(m, jx, jy, an)
	a = m.M
	if !(0 <= jz) {
		P = 1
		Q = an
		goto j
	}
	fa = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fa {
		F = b
		goto f
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fb
	if fb != 0 {
		F = b
		goto f
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	F = b
	goto f
bg:
	fd = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fd {
		goto an
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fe
	if fe != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
an:
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[62])))
	O = Fn1827(m, jE)
	a = m.M
	if O == 0 {
		X = 160
		Y = j
		goto i
	}
	jF = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[69])))
	jG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(jG)+72))
	if fg == 0 {
		goto bm
	}
	jH = m.T0[fg].(func(*base.Module, int32, int32) int32)(m, O, ff)
	a = m.M
	E = jH
bn:
	if E != 0 {
		goto bo
	}
	fh = 0
	l = 160
	k = O
	n = fh
	o = fh
	p = j
	goto c
bm:
	jI = m.Env.PyObject_GetAttr(m, O, ff)
	a = m.M
	E = jI
	goto bn
bo:
	fi = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fi {
		goto ao
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fj
	if fj != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ao:
	jJ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	jK = m.G12
	if jJ == jK {
		goto bp
	}
	aM = E
	bL = 0
	fo = -2147483648
	fp = cd
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bL
	ap = Fn1828(m, aM, fp, fo)
	a = m.M
	Fn1818(m, bL)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fq {
		goto ap
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fr
	if fr != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ap:
	if ap != 0 {
		goto br
	}
	X = 160
	Y = j
	goto i
bp:
	bJ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fk {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = fk + 1
bs:
	fl = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fl {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fl + 1
bt:
	fm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fm {
		goto aq
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fn
	if fn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aq:
	aM = bJ
	bL = bK
	fo = 1
	fp = b + 48
	goto bq
br:
	fs = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[1])))
	jM = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[62])))
	jN = m.Env.PyDict_SetItem(m, jL, jM, ap)
	a = m.M
	if !(0 <= jN) {
		e = 160
		f = ap
		g = j
		goto b
	}
	ft = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ft {
		C = a6
		goto r
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fu
	if fu != 0 {
		C = a6
		goto r
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	C = a6
	goto r
av:
	jV = m.Env.PyErr_Occurred(m)
	a = m.M
	if jV != 0 {
		F = b
		goto f
	}
	jW = m.G1
	jX = m.G3
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	m.Env.PyErr_SetString(m, jY, jW+59981)
	a = m.M
	F = b
	goto f
ax:
	fP = 0
	goto ay
}
func Fn2291(m *base.Module, l0 int32) int32 {
	a := m.M
	var gt, e, gu, ca, gv, gw, gx, cb, cc, a3, by, cd, ce, cf, cg, ch int32
	var ci, bz, gy, gz, gA, gB, bA, cj, bB, ck, gC, cl, bC, gD, cm, gE int32
	var cn, co, cp, cq, cr, cs, ct, bD, n, aF, cu, cv, bE, gF, gG, am int32
	var a4, T, gH, gI, cw, cx, gJ, cy, cz, bF, aG, gK, gL, bG, a5, bH int32
	var bI, a6, a7, bJ, a8, bK, bL, gM, gN, cA, cB, a9, gO, ba, cC, cD int32
	var gP, cE, cF, cG, gQ, bb, cH, gR, cI, gS, cJ, gT, cK, cL, cM, bM int32
	var I, gU, gV, gW, cN, J, gX, cO, gY, cP, gZ, cQ, g0, cR, g1, cS int32
	var g2, cT, g3, cU, g4, g5, cV, aH, cW, cX, cY, cZ, g6, g7, c0, g8 int32
	var g9, bN, ha, c1, hb, hc, hd, bO, he, hf, hg, hh, bP, hi, hj, c2 int32
	var hk, hl, hm, hn, ho, hp, hq, hr, an, bQ, hs, ht, ao, c3, hu, hv int32
	var hw, c4, c5, bc, hx, hy, ap, c6, hz, hA, hB, c7, c8, c9, hC, hD int32
	var U, da, hE, db, aq, dc, hF, hG, hH, dd, de, df, dg, dh, hI, hJ int32
	var V, di, hK, dj, ar, dk, hL, hM, hN, dl, dm, dn, do, dp, hO, hP int32
	var W, dq, hQ, dr, as, ds, hR, hS, hT, dt, du, dv, dw, dx, hU, D int32
	var dy, dz, bd, dA, at, dB, hV, hW, hX, dC, dD, au, dE, hY, hZ, h0 int32
	var dF, dG, dH, dI, dJ, h1, E, dK, dL, be, dM, av, dN, h2, h3, h4 int32
	var dO, dP, aw, dQ, h5, h6, h7, dR, dS, dT, dU, h8, h9, K, ia, dV int32
	var ib, dW, ic, id, X, dX, dY, ie, ig, aI, ax, dZ, d0, d1, d2, bR int32
	var d3, ih, ii, ij, d4, d5, ik, il, L, im, d6, in, d7, io, ip, Y int32
	var d8, d9, i, ea, eb, ec, bf, f, bS, ed, ee, ef, g, bg, bT, eg int32
	var iq, ir, b, bU, eh, is, it, ei, ej, iu, iv, ek, el, em, iw, ix int32
	var en, eo, iy, iz, ep, eq, er, iA, iB, es, et, iC, iD, eu, ev, ew int32
	var iE, iF, ex, aJ, bh, iG, iH, N, iI, ey, iJ, ez, iK, iL, Z, eA int32
	var eB, iM, iN, eC, iO, iP, eD, aK, aa, eE, eF, eG, eH, iQ, iR, iS int32
	var eI, iT, iU, eJ, eK, eL, eM, iV, iW, eN, eO, eP, iX, iY, eQ, bV int32
	var j, eR, aL, eS, iZ, i0, i1, eT, eU, i2, i3, i4, eV, eW, i5, i6 int32
	var i7, eX, eY, i8, i9, ja, aM, jb, jc, jd, je, k, jf, bi, jg, jh int32
	var eZ, e0, ji, jj, O, jk, e1, jl, e2, jm, jn, bW, e3, e4, jo, jp int32
	var aN, jq, jr, js, e5, jt, ju, e6, e7, e8, e9, ay, h, fa, fb, jv int32
	var jw, jx, fc, fd, jy, jz, jA, fe, ff, jB, jC, jD, bX, fg, jE, jF int32
	var jG, aO, jH, jI, jJ, jK, l, jL, bj, jM, jN, fh, fi, jO, jP, P int32
	var jQ, fj, jR, fk, jS, jT, bY, fl, fm, jU, jV, aP, jW, jX, jY, fn int32
	var jZ, j0, fo, fp, fq, fr, bk, F, bZ, fs, j1, j2, j3, aQ, j4, j5 int32
	var j6, j7, ab, j8, aR, ft, j9, ka, ac, fu, fv, kb, kc, kd, fw, ke int32
	var kf, fx, fy, fz, fA, kg, kh, ad, ki, fB, fC, kj, kk, kl, fD, fE int32
	var fF, fG, fH, fI, fJ, fK, az, fL, fM, km, kn, ko, fN, fO, fP, b0 int32
	var fQ, fR, fS, Q, R, S, fT, b1, G, H, fU, fV, fW, b2, ae, af int32
	var ag, ah, bl, aA, aB, aC, aD, aE, b3, fX, fY, fZ, f0, f1, f2, f3 int32
	var w, o, x, y, z, A, B, C, f4, f5, p, q, r, s, t, u int32
	var v, f6, f7, aS, aT, aU, aV, aW, aX, bm, bn, bo, bp, bq, br, f8 int32
	var f9, aY, aZ, a0, a1, a2, bs, bt, bu, bv, bw, ga, gb, ai, aj, ak int32
	var al, gc, gd, ge, gf, gg, gh, gi, b4, b5, gj, gk, kp, kq, kr, b6 int32
	var b7, gl, gm, c, d, ks, gn, kt, ku, b8, gp, bx, kv, gq, gr, kw int32
	var kx, ky, kz, kA, kB, gs, b9 int32
	var kC, kD int64
	_, _, _, _, _ = gC, jf, jL, j8, ki
	gt = m.G0
	e = gt - 256
	m.G0 = e
	gu = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[70])))
	if ca == 0 {
		goto ap
	}
	if ca != l0 {
		goto aq
	}
	b9 = 0
u:
	m.G0 = e + 256
	return b9
ap:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cb {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cb + 1
ar:
	cc = m.G1
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[70]))) = l0
	a3 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[71]))) = a3
	by = 0
	if a3 != 0 {
		goto as
	}
	c = 1
	d = by
a:
	ks = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[70])))
	if gn == 0 {
		goto at
	}
	kt = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[71])))
	if d^1|base.B2i32(ku == 0) != 0 {
		bx = gn
		goto au
	}
	b8 = m.G1
	Fn2310(m, b8+5984, c, b8+1281)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[70])))
	if gp == 0 {
		goto f
	}
	bx = gp
au:
	kv = m.G1
	*(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[70]))) = 0
	gq = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gq {
		goto f
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gr
	if gr != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
f:
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[70])))
	if kB != 0 {
		goto av
	}
	gs = -1
aw:
	b9 = gs
	goto u
aq:
	gv = m.G1
	gw = m.G6
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	m.Env.PyErr_SetString(m, gx, gv+117931)
	a = m.M
	b9 = -1
	goto u
as:
	cd = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cd {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cd + 1
ax:
	ce = m.G1
	cf = m.Env.PyImport_AddModuleRef(m, ce+19590)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[72]))) = cf
	if cf == 0 {
		c = 1
		d = by
		goto a
	}
	cg = m.G1
	ch = m.Env.PyImport_AddModuleRef(m, cg+63221)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[73]))) = ch
	if ch == 0 {
		c = 1
		d = by
		goto a
	}
	ci = 0
	bz = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[70])))
	gz = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[72])))
	gA = m.Env.PyObject_SetAttrString(m, gy, bz+95542, gz)
	a = m.M
	if !(ci <= gA) {
		c = 1
		d = ci
		goto a
	}
	gB = m.G7
	bA = *(*int32)(unsafe.Add(a, uint32(gB)))
	if bA&-65536 == 51314688 {
		goto ay
	}
	cj = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(bA) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(bA)>>(uint(cj)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bB + 5989
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bB + 54148
	ck = e + 48
	gC = m.Env.PyOS_snprintf(m, ck, int32(200), bB+72410, e+cj)
	a = m.M
	cl = 1
	bC = 0
	gD = m.Env.PyErr_WarnEx(m, bC, ck, cl)
	a = m.M
	if gD < bC {
		c = cl
		d = bC
		goto a
	}
ay:
	cm = 0
	gE = m.G1
	cn = m.Env.PyTuple_New(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[74]))) = cn
	if cn == 0 {
		c = 1
		d = cm
		goto a
	}
	co = 0
	cp = m.G1
	cq = m.Env.PyBytes_FromStringAndSize(m, cp+124857, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[75]))) = cq
	if cq == 0 {
		c = 1
		d = co
		goto a
	}
	cr = 0
	cs = m.G1
	ct = m.Env.PyUnicode_FromStringAndSize(m, cs+124857, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[76]))) = ct
	if ct == 0 {
		c = 1
		d = cr
		goto a
	}
	bD = 0
	n = m.Env.PyBytes_FromStringAndSize(m, bD, int32(2331))
	a = m.M
	if n == bD {
		c = 1
		d = bD
		goto a
	}
	aF = n + 16
	cu = 0
	cv = cu
	bE = cu
az:
	gF = m.G1
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(gF+247776+bE))))
	am = cv
	a4 = gG | 65280
	T = bE + 1
aA:
	if a4&1 == 0 {
		goto aB
	}
	gH = m.G1
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(gH+247776+T))))
	*(*uint8)(unsafe.Add(a, uint32(aF+am))) = uint8(gI)
	cw = 1
	a6 = am + cw
	a7 = T + cw
aC:
	if 2331 <= uint32(a6) {
		goto aD
	}
	if a4&512 == 0 {
		cv = a6
		bE = a7
		goto az
	}
	am = a6
	a4 = int32(uint32(a4) >> 1)
	T = a7
	goto aA
aD:
	if a7 != 1520 {
		goto aE
	}
	bJ = 0
	a8 = bJ
	bK = bJ
	bL = bJ
aF:
	gM = m.G1
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(gM+247296+a8))))
	cA = gN & 127
	cB = 0
	a9 = m.Env.PyUnicode_DecodeUTF8(m, aF+bK, cA, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = a9
	if a9 == cB {
		ba = a9
		goto v
	}
	if uint32(bL) < 22 {
		ba = a9
		goto v
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	gO = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ba = gO
v:
	if ba != 0 {
		goto aG
	}
	cC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cC {
		goto w
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cD
	if cD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	c = 1
	d = 0
	goto a
aB:
	cx = T + 2
	gJ = m.G1
	cy = gJ + 247776 + T
	cz = int32(*(*int8)(unsafe.Add(a, uint32(cy))))
	bF = cz & 255
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(cy+1))))
	if cz <= -1 {
		goto aH
	}
	bG = cx
	a5 = aG
	bH = bF
x:
	bI = a5 + 3
	if bI == 0 {
		goto aI
	}
	base.MemoryCopy(m, aF+am, aF+(am-(bH+a5))+-3, bI)
aI:
	a6 = bI + am
	a7 = bG
	goto aC
aH:
	if !(base.I32_extend8_s(aG) < 0) {
		bG = cx
		a5 = aG & 31
		bH = aG<<2&384 + bF
		goto x
	}
	gK = m.G1
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(gK+247776+T+2))))
	bG = T + 3
	a5 = gL
	bH = aG<<7&16256 + bF
	goto x
aE:
	kp = m.G1
	kq = m.G6
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	m.Env.PyErr_SetString(m, kr, kp+71391)
	a = m.M
	b6 = 1
	b7 = 0
	gl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gl {
		c = b6
		d = b7
		goto a
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gm
	if gm != 0 {
		c = b6
		d = b7
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = b6
	d = b7
	goto a
aJ:
	gQ = m.G1
	bb = aF + cF
	cH = m.Env.PyBytes_FromStringAndSize(m, bb, int32(19))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[77]))) = cH
	if cH == 0 {
		goto k
	}
	gR = m.G1
	cI = m.Env.PyBytes_FromStringAndSize(m, bb+19, int32(409))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[78]))) = cI
	if cI == 0 {
		goto k
	}
	gS = m.G1
	cJ = m.Env.PyBytes_FromStringAndSize(m, bb+428, int32(154))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[79]))) = cJ
	if cJ == 0 {
		goto k
	}
	gT = m.G1
	cK = m.Env.PyBytes_FromStringAndSize(m, bb+582, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[80]))) = cK
	if cK == 0 {
		goto k
	}
	cL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cL {
		goto y
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cM
	if cM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	bM = 120
aK:
	I = 0
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU+965428+bM)))
	gW = m.Env.PyObject_Hash(m, gV)
	a = m.M
	if gW == -1 {
		goto aL
	}
	cN = bM + 4
	if cN == 616 {
		goto aM
	}
	bM = cN
	goto aK
aG:
	gP = m.G1
	cE = 120
	*(*int32)(unsafe.Add(a, uint32(gP+965428+a8+cE))) = ba
	cF = bK + cA
	cG = bL + 1
	if cG != cE {
		a8 = a8 + 4
		bK = cF
		bL = cG
		goto aF
	}
	goto aJ
k:
	b4 = 1
	b5 = 0
	gj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gj {
		c = b4
		d = b5
		goto a
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gk
	if gk != 0 {
		c = b4
		d = b5
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = b4
	d = b5
	goto a
aM:
	J = 1
	gX = m.G1
	cO = m.Env.PyLong_FromLong(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[81]))) = cO
	if cO == 0 {
		c = J
		d = I
		goto a
	}
	gY = m.G1
	cP = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[82]))) = cP
	if cP == 0 {
		c = J
		d = I
		goto a
	}
	gZ = m.G1
	cQ = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[83]))) = cQ
	if cQ == 0 {
		c = J
		d = I
		goto a
	}
	g0 = m.G1
	cR = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[84]))) = cR
	if cR == 0 {
		c = J
		d = I
		goto a
	}
	g1 = m.G1
	cS = m.Env.PyLong_FromLong(m, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[85]))) = cS
	if cS == 0 {
		c = J
		d = I
		goto a
	}
	g2 = m.G1
	cT = m.Env.PyLong_FromLong(m, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[86]))) = cT
	if cT == 0 {
		c = J
		d = I
		goto a
	}
	g3 = m.G1
	cU = m.Env.PyLong_FromLong(m, int32(512))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[87]))) = cU
	if cU == 0 {
		c = J
		d = I
		goto a
	}
	g4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g4 != 0 {
		goto b
	}
	g5 = m.G8
	*(*int32)(unsafe.Add(a, uint32(e))) = g5
	cV = 1
	aH = m.Env.PyTuple_Pack(m, cV, e)
	a = m.M
	if aH == 0 {
		goto aN
	}
	cW = m.G1
	cX = Fn2292(m, 0, cW+799120, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[88]))) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cY {
		c0 = cX
		goto aO
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = cZ
	if cZ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aP:
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[88])))
	c0 = g7
aO:
	if c0 != 0 {
		goto z
	}
aN:
	g8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g8 == 0 {
		goto z
	}
	c = 1
	d = cV
	goto a
aL:
	c = 1
	d = I
	goto a
b:
	gi = 1
	c = gi
	d = gi
	goto a
z:
	g9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g9 != 0 {
		goto b
	}
	bN = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[88])))
	c1 = Fn2292(m, ha, bN+799208, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[89]))) = c1
	if c1 != 0 {
		goto aQ
	}
	hb = m.Env.PyErr_Occurred(m)
	a = m.M
	if hb != 0 {
		goto b
	}
aQ:
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[90])))
	if hd == 0 {
		goto aR
	}
	bO = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[70])))
	hf = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[91])))
	hg = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[92])))
	hh = m.Env.PyObject_SetAttr(m, he, hf, hg)
	a = m.M
	if hh < 0 {
		goto b
	}
aR:
	bP = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bP == 0 {
		goto b
	}
	hi = m.G1
	hj = m.Env.PyDict_GetItemString(m, bP, hi+5989)
	a = m.M
	if hj != 0 {
		goto aS
	}
	c2 = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[70])))
	hl = m.Env.PyDict_SetItemString(m, bP, c2+5989, hk)
	a = m.M
	if hl < 0 {
		goto b
	}
aS:
	hm = Fn2293(m)
	a = m.M
	if hm < 0 {
		goto b
	}
	hn = Fn2294(m)
	a = m.M
	if hn < 0 {
		goto b
	}
	ho = Fn2295(m)
	a = m.M
	if ho < 0 {
		goto b
	}
	hp = Fn2296(m)
	a = m.M
	if hp < 0 {
		goto b
	}
	hq = Fn2297(m)
	a = m.M
	if hq < 0 {
		goto b
	}
	hr = Fn2298(m)
	a = m.M
	if hr < 0 {
		goto b
	}
	an = 1
	bQ = 0
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[93])))
	ao = Fn2299(m, ht, bQ, bQ)
	a = m.M
	if ao == 0 {
		c = 4
		d = an
		goto a
	}
	c3 = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[71])))
	hv = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[93])))
	hw = m.Env.PyDict_SetItem(m, hu, hv, ao)
	a = m.M
	if 0 <= hw {
		goto aT
	}
	aC = 4
	aD = ao
	aE = bQ
j:
	b3 = 0
	fX = aC
	fY = aD
	fZ = b3
	f0 = b3
	f1 = aE
	f2 = b3
aU:
	f3 = 0
	w = fX
	o = fY
	x = fZ
	y = f3
	z = f0
	A = f1
	B = f2
	C = f3
c:
	f4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f4 {
		goto A
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = f5
	if f5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	if y == 0 {
		aS = w
		aT = x
		aU = z
		aV = A
		aW = B
		aX = C
		goto l
	}
	p = w
	q = x
	r = y
	s = z
	t = A
	u = B
	v = C
d:
	f6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < f6 {
		aS = p
		aT = q
		aU = s
		aV = t
		aW = u
		aX = v
		goto l
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = f7
	if f7 != 0 {
		aS = p
		aT = q
		aU = s
		aV = t
		aW = u
		aX = v
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	aS = p
	aT = q
	aU = s
	aV = t
	aW = u
	aX = v
l:
	if aX == 0 {
		aY = aS
		aZ = aT
		a0 = aU
		a1 = aV
		a2 = aW
		goto m
	}
	bm = aS
	bn = aT
	bo = aU
	bp = aV
	bq = aW
	br = aX
aV:
	f8 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < f8 {
		aY = bm
		aZ = bn
		a0 = bo
		a1 = bp
		a2 = bq
		goto m
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = f9
	if f9 != 0 {
		aY = bm
		aZ = bn
		a0 = bo
		a1 = bp
		a2 = bq
		goto m
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	aY = bm
	aZ = bn
	a0 = bo
	a1 = bp
	a2 = bq
m:
	if a2 == 0 {
		ai = aY
		aj = aZ
		ak = a0
		al = a1
		goto n
	}
	bs = aY
	bt = aZ
	bu = a0
	bv = a1
	bw = a2
aW:
	ga = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ga {
		ai = bs
		aj = bt
		ak = bu
		al = bv
		goto n
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gb
	if gb != 0 {
		ai = bs
		aj = bt
		ak = bu
		al = bv
		goto n
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	ai = bs
	aj = bt
	ak = bu
	al = bv
n:
	if ak == 0 {
		goto o
	}
	gc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gc {
		goto o
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gd
	if gd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
o:
	if aj == 0 {
		goto p
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ge {
		goto p
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gf
	if gf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
p:
	if al == 0 {
		c = ai
		d = an
		goto a
	}
	gg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gg {
		c = ai
		d = an
		goto a
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gh
	if gh != 0 {
		c = ai
		d = an
		goto a
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	c = ai
	d = an
	goto a
aT:
	c4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c4 {
		goto B
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c5
	if c5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
B:
	bc = 0
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[94])))
	ap = Fn2299(m, hy, bc, bc)
	a = m.M
	if ap == 0 {
		c = 5
		d = an
		goto a
	}
	c6 = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[71])))
	hA = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[94])))
	hB = m.Env.PyDict_SetItem(m, hz, hA, ap)
	a = m.M
	if !(0 <= hB) {
		aC = 5
		aD = ap
		aE = bc
		goto j
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c7 {
		goto C
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c8
	if c8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
C:
	c9 = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[96])))
	U = Fn2299(m, hD, e+48, 1)
	a = m.M
	if U == 0 {
		c = 7
		d = 1
		goto a
	}
	da = 7
	hE = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[95])))
	aq = Fn2300(m, U, db)
	a = m.M
	if aq == 0 {
		aC = da
		aD = U
		aE = bc
		goto j
	}
	dc = 0
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[71])))
	hH = m.Env.PyDict_SetItem(m, hG, db, aq)
	a = m.M
	if hH < dc {
		ae = da
		af = U
		ag = aq
		ah = dc
		goto h
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dd {
		goto D
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = de
	if de != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
D:
	df = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < df {
		goto E
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dg
	if dg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
E:
	dh = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[98])))
	V = Fn2299(m, hJ, e+48, 1)
	a = m.M
	if V != 0 {
		goto aX
	}
	c = 8
	d = 1
	goto a
i:
	aC = aA
	aD = aB
	aE = 0
	goto j
h:
	bl = 0
	w = ae
	o = af
	x = bl
	y = ag
	z = bl
	A = ah
	B = bl
	C = bl
	goto c
aX:
	di = 8
	hK = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[97])))
	ar = Fn2300(m, V, dj)
	a = m.M
	if ar == 0 {
		aA = di
		aB = V
		goto i
	}
	dk = 0
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[71])))
	hN = m.Env.PyDict_SetItem(m, hM, dj, ar)
	a = m.M
	if hN < dk {
		ae = di
		af = V
		ag = ar
		ah = dk
		goto h
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dl {
		goto F
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dm
	if dm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
F:
	dn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dn {
		goto G
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = do
	if do != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
G:
	dp = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[100])))
	W = Fn2299(m, hP, e+48, 1)
	a = m.M
	if W == 0 {
		c = 9
		d = 1
		goto a
	}
	dq = 9
	hQ = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[99])))
	as = Fn2300(m, W, dr)
	a = m.M
	if as == 0 {
		aA = dq
		aB = W
		goto i
	}
	ds = 0
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[71])))
	hT = m.Env.PyDict_SetItem(m, hS, dr, as)
	a = m.M
	if hT < ds {
		ae = dq
		af = W
		ag = as
		ah = ds
		goto h
	}
	dt = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dt {
		goto H
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = du
	if du != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
H:
	dv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dv {
		goto I
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dw
	if dw != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
I:
	dx = m.G1
	kC = *(*int64)(unsafe.Add(a, uint32(dx)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = kC
	hU = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[102])))
	D = Fn2299(m, hU, e+48, 2)
	a = m.M
	if D == 0 {
		c = 10
		d = 1
		goto a
	}
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[103])))
	bd = 10
	dA = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[101])))
	at = Fn2300(m, D, dA)
	a = m.M
	if at == 0 {
		aA = bd
		aB = D
		goto i
	}
	dB = 0
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[71])))
	hX = m.Env.PyDict_SetItem(m, hW, dA, at)
	a = m.M
	if hX < dB {
		ae = bd
		af = D
		ag = at
		ah = dB
		goto h
	}
	dC = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dC {
		goto J
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dD
	if dD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
J:
	au = Fn2300(m, D, dz)
	a = m.M
	if au == 0 {
		aA = bd
		aB = D
		goto i
	}
	dE = 0
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[71])))
	h0 = m.Env.PyDict_SetItem(m, hZ, dz, au)
	a = m.M
	if h0 < dE {
		ae = bd
		af = D
		ag = au
		ah = dE
		goto h
	}
	dF = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dF {
		goto K
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dG
	if dG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
K:
	dH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dH {
		goto L
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dI
	if dI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
L:
	dJ = m.G1
	kD = *(*int64)(unsafe.Add(a, uint32(dJ)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = base.I64_rotl(kD, int64(32))
	h1 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[105])))
	E = Fn2299(m, h1, e+48, 2)
	a = m.M
	if E == 0 {
		c = 11
		d = 1
		goto a
	}
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[104])))
	be = 11
	dM = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[106])))
	av = Fn2300(m, E, dM)
	a = m.M
	if av == 0 {
		aA = be
		aB = E
		goto i
	}
	dN = 0
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[71])))
	h4 = m.Env.PyDict_SetItem(m, h3, dM, av)
	a = m.M
	if h4 < dN {
		ae = be
		af = E
		ag = av
		ah = dN
		goto h
	}
	dO = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dO {
		goto M
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dP
	if dP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
M:
	aw = Fn2300(m, E, dL)
	a = m.M
	if aw == 0 {
		aA = be
		aB = E
		goto i
	}
	dQ = 0
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[71])))
	h7 = m.Env.PyDict_SetItem(m, h6, dL, aw)
	a = m.M
	if h7 < dQ {
		ae = be
		af = E
		ag = aw
		ah = dQ
		goto h
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dR {
		goto N
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dS
	if dS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
N:
	dT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dT {
		goto O
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dU
	if dU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
O:
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[93])))
	K = Fn2301(m, h9)
	a = m.M
	if K == 0 {
		goto P
	}
	ia = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[107])))
	ib = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(ib)+72))
	if dW == 0 {
		goto aY
	}
	ic = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, K, dV)
	a = m.M
	X = ic
aZ:
	if X != 0 {
		goto a0
	}
	fN = 16
	fO = 0
	fP = K
a1:
	b0 = 0
	bm = fN
	bn = b0
	bo = b0
	bp = fO
	bq = b0
	br = fP
	goto aV
P:
	c = 16
	d = 1
	goto a
aY:
	id = m.Env.PyObject_GetAttr(m, K, dV)
	a = m.M
	X = id
	goto aZ
Q:
	b2 = 0
	bs = fV
	bt = b2
	bu = b2
	bv = b2
	bw = fW
	goto aW
e:
	fU = 0
	p = G
	q = fU
	r = b
	s = H
	t = fU
	u = g
	v = f
	goto d
q:
	G = b1
	H = 0
	goto e
g:
	fT = 0
	w = Q
	o = R
	x = fT
	y = b
	z = fT
	A = S
	B = g
	C = f
	goto c
R:
	fS = 0
	w = aL
	o = j
	x = eX
	y = b
	z = fS
	A = fS
	B = g
	C = f
	goto c
a2:
	fQ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fQ {
		goto f
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fR
	if fR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto f
a0:
	dX = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dX {
		goto S
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dY
	if dY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
S:
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[91])))
	aI = Fn2301(m, ig)
	a = m.M
	if aI == 0 {
		fV = 16
		fW = X
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aI
	ax = Fn2302(m, X, e+52, -2147483647)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dZ {
		goto T
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d0
	if d0 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
T:
	d1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d1 {
		goto U
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d2
	if d2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
U:
	if ax == 0 {
		goto P
	}
	bR = 0
	d3 = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[71])))
	ii = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[108])))
	ij = m.Env.PyDict_SetItem(m, ih, ii, ax)
	a = m.M
	if !(bR <= ij) {
		aC = 16
		aD = ax
		aE = bR
		goto j
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d4 {
		goto V
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = d5
	if d5 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
V:
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[99])))
	L = Fn2301(m, il)
	a = m.M
	if L == 0 {
		c = 19
		d = 1
		goto a
	}
	im = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[109])))
	in = *(*int32)(unsafe.Add(a, uint32(L)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(in)+72))
	if d7 == 0 {
		goto a3
	}
	io = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, L, d6)
	a = m.M
	Y = io
a4:
	if Y != 0 {
		goto a5
	}
	aC = 19
	aD = L
	aE = bR
	goto j
a3:
	ip = m.Env.PyObject_GetAttr(m, L, d6)
	a = m.M
	Y = ip
	goto a4
a5:
	d8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d8 {
		goto W
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d9
	if d9 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = Y
	i = m.Env.PyTuple_FromArray(m, e+48, int32(1))
	a = m.M
	if i == 0 {
		fV = 19
		fW = Y
		goto Q
	}
	ea = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ea {
		goto X
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eb
	if eb != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
X:
	ec = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ec {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ec + 1
a6:
	bf = 19
	f = Fn2303(m, i)
	a = m.M
	if f == 0 {
		bS = 0
		fX = bf
		fY = i
		fZ = bS
		f0 = bS
		f1 = bS
		f2 = i
		goto aU
	}
	ed = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ed {
		goto Y
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ee
	if ee != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	ef = 0
	g = Fn2304(m, f)
	a = m.M
	if g == 0 {
		bg = 0
		w = bf
		o = i
		x = bg
		y = bg
		z = bg
		A = ef
		B = bg
		C = f
		goto c
	}
	bT = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[110])))
	iq = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[111])))
	ir = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[112])))
	b = Fn2305(m, g, f, eg, eg, iq, ir)
	a = m.M
	if b == 0 {
		bU = 0
		w = bf
		o = i
		x = bU
		y = bU
		z = bU
		A = ef
		B = g
		C = f
		goto c
	}
	if f == i {
		goto a7
	}
	eh = 0
	is = m.G1
	it = m.Env.PyDict_SetItemString(m, b, is+96495, i)
	a = m.M
	if it < eh {
		Q = bf
		R = i
		S = eh
		goto g
	}
a7:
	ei = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ei {
		goto Z
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ej
	if ej != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	iu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iv = m.G16
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[113])))
	em = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[114])))
	if iu != iv {
		goto a8
	}
	iw = m.Env.PyDict_SetItem(m, b, em, el)
	a = m.M
	en = iw
a9:
	eo = 0
	if eo <= en {
		goto ba
	}
	G = 22
	H = eo
	goto e
a8:
	ix = m.Env.PyObject_SetItem(m, b, em, el)
	a = m.M
	en = ix
	goto a9
ba:
	iy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iz = m.G16
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[115])))
	er = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[116])))
	if iy != iz {
		goto bb
	}
	iA = m.Env.PyDict_SetItem(m, b, er, eq)
	a = m.M
	es = iA
bc:
	et = 0
	if et <= es {
		goto bd
	}
	G = 23
	H = et
	goto e
bb:
	iB = m.Env.PyObject_SetItem(m, b, er, eq)
	a = m.M
	es = iB
	goto bc
bd:
	iC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iD = m.G16
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[117])))
	ew = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[118])))
	if iC != iD {
		goto be
	}
	iE = m.Env.PyDict_SetItem(m, b, ew, ev)
	a = m.M
	ex = iE
bf:
	aJ = 0
	if aJ <= ex {
		goto bg
	}
	G = 24
	H = aJ
	goto e
be:
	iF = m.Env.PyObject_SetItem(m, b, ew, ev)
	a = m.M
	ex = iF
	goto bf
bg:
	bh = 27
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[94])))
	N = Fn2301(m, iH)
	a = m.M
	if N == 0 {
		G = bh
		H = aJ
		goto e
	}
	iI = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[119])))
	iJ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(iJ)+72))
	if ez == 0 {
		goto bh
	}
	iK = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, N, ey)
	a = m.M
	Z = iK
bi:
	if Z != 0 {
		goto bj
	}
	p = bh
	q = N
	r = b
	s = aJ
	t = 0
	u = g
	v = f
	goto d
bh:
	iL = m.Env.PyObject_GetAttr(m, N, ey)
	a = m.M
	Z = iL
	goto bi
bj:
	eA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eA {
		goto aa
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eB
	if eB != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aa:
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[118])))
	eC = m.Env.PyObject_GetItem(m, b, iN)
	a = m.M
	if eC != 0 {
		aK = eC
		goto ab
	}
	iO = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[118])))
	eD = Fn2301(m, iP)
	a = m.M
	if eD != 0 {
		aK = eD
		goto ab
	}
	p = bh
	q = 0
	r = b
	s = aJ
	t = Z
	u = g
	v = f
	goto d
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aK
	aa = Fn2302(m, Z, e+52, -2147483647)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eE {
		goto ac
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eF
	if eF != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ac:
	eG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eG {
		goto ad
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eH
	if eH != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ad:
	if aa == 0 {
		b1 = bh
		goto q
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iR = m.G16
	iS = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[120])))
	if iQ != iR {
		goto bk
	}
	iT = m.Env.PyDict_SetItem(m, b, eI, aa)
	a = m.M
	eJ = iT
bl:
	eK = 0
	if eK <= eJ {
		goto bm
	}
	Q = 27
	R = aa
	S = eK
	goto g
bk:
	iU = m.Env.PyObject_SetItem(m, b, eI, aa)
	a = m.M
	eJ = iU
	goto bl
bm:
	eL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eL {
		goto ae
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eM
	if eM != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ae:
	iV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iW = m.G16
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[87])))
	eP = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[121])))
	if iV != iW {
		goto bn
	}
	iX = m.Env.PyDict_SetItem(m, b, eP, eO)
	a = m.M
	eQ = iX
bo:
	bV = 0
	if bV <= eQ {
		goto bp
	}
	G = 28
	H = bV
	goto e
bn:
	iY = m.Env.PyObject_SetItem(m, b, eP, eO)
	a = m.M
	eQ = iY
	goto bo
bp:
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		G = 31
		H = bV
		goto e
	}
	eR = 0
	aL = 31
	eS = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[122])))
	i0 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[123])))
	i1 = m.Env.PyDict_SetItem(m, j, iZ, i0)
	a = m.M
	if i1 < eR {
		Q = aL
		R = j
		S = eR
		goto g
	}
	eT = 0
	eU = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[124])))
	i3 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[125])))
	i4 = m.Env.PyDict_SetItem(m, j, i2, i3)
	a = m.M
	if i4 < eT {
		Q = aL
		R = j
		S = eT
		goto g
	}
	eV = 0
	eW = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[126])))
	i6 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[127])))
	i7 = m.Env.PyDict_SetItem(m, j, i5, i6)
	a = m.M
	if i7 < eV {
		Q = aL
		R = j
		S = eV
		goto g
	}
	eX = 0
	eY = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[128])))
	i9 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[97])))
	ja = m.Env.PyDict_SetItem(m, j, i8, i9)
	a = m.M
	if ja < eX {
		goto R
	}
	aM = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[129])))
	jc = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[111])))
	jd = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[71])))
	je = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[130])))
	k = Fn2306(m, aM+799072, jb, jc, jd, je)
	a = m.M
	if k == 0 {
		goto R
	}
	jf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k)
	a = m.M
	bi = 0
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[131])))
	eZ = m.Env.PyObject_CallObject(m, jh, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = eZ
	if eZ == 0 {
		w = aL
		o = j
		x = 0
		y = b
		z = bi
		A = k
		B = g
		C = f
		goto c
	}
	e0 = 35
	ji = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[99])))
	O = Fn2301(m, jj)
	a = m.M
	if O == 0 {
		w = e0
		o = j
		x = 0
		y = b
		z = bi
		A = k
		B = g
		C = f
		goto c
	}
	jk = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[132])))
	jl = *(*int32)(unsafe.Add(a, uint32(O)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(jl)+72))
	if e2 == 0 {
		goto bq
	}
	jm = m.T0[e2].(func(*base.Module, int32, int32) int32)(m, O, e1)
	a = m.M
	bW = jm
br:
	if bW == 0 {
		w = e0
		o = j
		x = O
		y = b
		z = bi
		A = k
		B = g
		C = f
		goto c
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e3 {
		goto af
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e4
	if e4 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(k)+76)) = j
	jo = *(*int32)(unsafe.Add(a, uint32(k)+56))
	*(*int32)(unsafe.Add(a, uint32(jo)+8)) = bW
	jp = m.G2
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = jp + 1152
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aN + 1
	if aN == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	jq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jr = m.G16
	js = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[133])))
	if jq != jr {
		goto bs
	}
	jt = m.Env.PyDict_SetItem(m, b, e5, k)
	a = m.M
	e6 = jt
bt:
	e7 = 0
	if e7 <= e6 {
		goto bu
	}
	p = 31
	q = 0
	r = b
	s = e7
	t = k
	u = g
	v = f
	goto d
bq:
	jn = m.Env.PyObject_GetAttr(m, O, e1)
	a = m.M
	bW = jn
	goto br
bs:
	ju = m.Env.PyObject_SetItem(m, b, e5, k)
	a = m.M
	e6 = ju
	goto bt
bu:
	e8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e8 {
		goto ag
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e9
	if e9 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ag:
	ay = 99
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		b1 = ay
		goto q
	}
	fa = 0
	fb = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[122])))
	jw = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[123])))
	jx = m.Env.PyDict_SetItem(m, h, jv, jw)
	a = m.M
	if !(fa <= jx) {
		p = ay
		q = 0
		r = b
		s = fa
		t = h
		u = g
		v = f
		goto d
	}
	fc = 0
	fd = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[124])))
	jz = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[125])))
	jA = m.Env.PyDict_SetItem(m, h, jy, jz)
	a = m.M
	if !(fc <= jA) {
		p = ay
		q = 0
		r = b
		s = fc
		t = h
		u = g
		v = f
		goto d
	}
	fe = 0
	ff = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[134])))
	jC = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[135])))
	jD = m.Env.PyDict_SetItem(m, h, jB, jC)
	a = m.M
	if !(fe <= jD) {
		p = ay
		q = 0
		r = b
		s = fe
		t = h
		u = g
		v = f
		goto d
	}
	bX = 0
	fg = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[128])))
	jF = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[136])))
	jG = m.Env.PyDict_SetItem(m, h, jE, jF)
	a = m.M
	if !(bX <= jG) {
		p = ay
		q = 0
		r = b
		s = bX
		t = h
		u = g
		v = f
		goto d
	}
	aO = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[137])))
	jI = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[111])))
	jJ = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[71])))
	jK = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[138])))
	l = Fn2306(m, aO+799088, jH, jI, jJ, jK)
	a = m.M
	if l == 0 {
		p = ay
		q = 0
		r = b
		s = bX
		t = h
		u = g
		v = f
		goto d
	}
	jL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l)
	a = m.M
	bj = 0
	jM = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[131])))
	fh = m.Env.PyObject_CallObject(m, jN, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = fh
	fi = 99
	if fh == 0 {
		w = fi
		o = l
		x = bj
		y = b
		z = 0
		A = h
		B = g
		C = f
		goto c
	}
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[99])))
	P = Fn2301(m, jP)
	a = m.M
	if P == 0 {
		w = 103
		o = l
		x = bj
		y = b
		z = 0
		A = h
		B = g
		C = f
		goto c
	}
	jQ = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[139])))
	jR = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(jR)+72))
	if fk == 0 {
		goto bv
	}
	jS = m.T0[fk].(func(*base.Module, int32, int32) int32)(m, P, fj)
	a = m.M
	bY = jS
bw:
	if bY != 0 {
		goto bx
	}
	w = 103
	o = l
	x = bj
	y = b
	z = P
	A = h
	B = g
	C = f
	goto c
bv:
	jT = m.Env.PyObject_GetAttr(m, P, fj)
	a = m.M
	bY = jT
	goto bw
bx:
	fl = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fl {
		goto ah
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fm
	if fm != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(l)+76)) = h
	jU = *(*int32)(unsafe.Add(a, uint32(l)+56))
	*(*int32)(unsafe.Add(a, uint32(jU)+8)) = bY
	jV = m.G2
	*(*int32)(unsafe.Add(a, uint32(l)+72)) = jV + 1153
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aP + 1
	if aP == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	jW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jX = m.G16
	jY = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[140])))
	if jW != jX {
		goto by
	}
	jZ = m.Env.PyDict_SetItem(m, b, fn, l)
	a = m.M
	fo = jZ
bz:
	fp = 0
	if fo < fp {
		Q = fi
		R = l
		S = fp
		goto g
	}
	fq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fq {
		goto ai
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fr
	if fr != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ai:
	bk = 119
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		b1 = bk
		goto q
	}
	bZ = 0
	fs = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[128])))
	j2 = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[141])))
	j3 = m.Env.PyDict_SetItem(m, F, j1, j2)
	a = m.M
	if bZ <= j3 {
		goto bA
	}
	p = bk
	q = F
	r = b
	s = bZ
	t = 0
	u = g
	v = f
	goto d
by:
	j0 = m.Env.PyObject_SetItem(m, b, fn, l)
	a = m.M
	fo = j0
	goto bz
bA:
	aQ = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[142])))
	j5 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[111])))
	j6 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[71])))
	j7 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[143])))
	ab = Fn2306(m, aQ+799104, j4, j5, j6, j7)
	a = m.M
	if ab == 0 {
		p = bk
		q = F
		r = b
		s = bZ
		t = 0
		u = g
		v = f
		goto d
	}
	j8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+76)) = F
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aR {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aR + 1
	if aR == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aR
	if aR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
t:
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ft
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = ab
	ac = Fn2302(m, ka, e+52, -2147483647)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fu {
		goto aj
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fv
	if fv != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aj:
	if ac == 0 {
		G = bk
		H = ft
		goto e
	}
	kb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kc = m.G16
	kd = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[145])))
	if kb != kc {
		goto bB
	}
	ke = m.Env.PyDict_SetItem(m, b, fw, ac)
	a = m.M
	fx = ke
bC:
	fy = 0
	if fy <= fx {
		goto bD
	}
	Q = 119
	R = ac
	S = fy
	goto g
bB:
	kf = m.Env.PyObject_SetItem(m, b, fw, ac)
	a = m.M
	fx = kf
	goto bC
bD:
	fz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fz {
		goto ak
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fA
	if fA != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ak:
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[110])))
	ad = Fn2309(m, g, kh, f, b)
	a = m.M
	if ad == 0 {
		G = 19
		H = 0
		goto e
	}
	ki = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	fB = 0
	fC = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[71])))
	kk = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[110])))
	kl = m.Env.PyDict_SetItem(m, kj, kk, ad)
	a = m.M
	if !(fB <= kl) {
		Q = 19
		R = ad
		S = fB
		goto g
	}
	fD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fD {
		goto al
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fE
	if fE != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
al:
	fF = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fF {
		goto am
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fG
	if fG != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
am:
	fH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fH {
		goto an
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fI
	if fI != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
an:
	fJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fJ {
		goto ao
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fK
	if fK != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ao:
	az = m.Env.PyDict_New(m)
	a = m.M
	if az == 0 {
		goto b
	}
	fL = 0
	fM = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[71])))
	kn = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[146])))
	ko = m.Env.PyDict_SetItem(m, km, kn, az)
	a = m.M
	if fL <= ko {
		goto a2
	}
	fN = 1
	fO = fL
	fP = az
	goto a1
at:
	kw = m.Env.PyErr_Occurred(m)
	a = m.M
	if kw != 0 {
		goto f
	}
	kx = m.G1
	ky = m.G3
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	m.Env.PyErr_SetString(m, kz, kx+5984)
	a = m.M
	goto f
av:
	gs = 0
	goto aw
}
func Fn3645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, cd, b, ce, Z, aa, ax, ab, cf, cg, q, G, ch, ci, cj, H int32
	var ay, c, az, v, ck, ac, r, cl, aA, ad, I, cm, cn, co, aB, aC int32
	var aD, ae, aE, cp, J, s, t, cq, aF, cr, aG, cs, ct, w, af, cu int32
	var cv, cw, aH, K, aI, aJ, aK, aL, aM, aN, aO, aP, cx, aQ, cy, aR int32
	var cz, cA, x, p, ag, cB, cC, d, aS, aT, aU, aV, ah, aW, cD, cE int32
	var aX, aY, L, aZ, cF, ai, N, a0, cG, a1, aj, a2, a3, A, cH, cI int32
	var cJ, cK, ak, a4, a5, cL, cM, cN, O, a6, P, a7, al, a8, a9, am int32
	var ba, bb, B, C, D, bc, bd, e, be, bf, cO, cP, Q, y, bg, cQ int32
	var z, cR, E, bh, cS, cT, bi, bj, bk, bl, bm, bn, f, h, g, cU int32
	var bo, cV, bp, cW, cX, bq, br, bs, bt, cY, bu, cZ, bv, c0, c1, bw int32
	var bx, by, bz, bA, c2, bB, c3, bC, c4, c5, bD, bE, bF, bG, c6, bH int32
	var c7, bI, c8, c9, an, bJ, ao, bK, bL, ap, bM, bN, aq, bO, bP, R int32
	var S, T, ar, as, at, au, bQ, bR, da, db, dc, dd, de, bS, U, av int32
	var i, j, u, k, l, n, V, bT, bU, W, bV, bW, X, bX, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, o, Y, ca, cb, cc, F int32
	var df int64
	_, _, _, _, _ = cj, co, cK, cN, de
	aw = 0
	cd = m.G0
	b = cd - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aw
	ce = m.G1
	df = *(*int64)(unsafe.Add(a, uint32(ce)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = df
	if l3 == aw {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto a
	}
	if Z == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I + 58213
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I + 124857
	cm = m.G15
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, I+124398, b+48)
	a = m.M
a:
	cc = m.G1
	Fn3445(m, cc+58196, 344, cc+4445)
	a = m.M
	F = 0
d:
	m.G0 = b + 128
	return F
v:
	cq = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[148])))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aG == 0 {
		goto M
	}
	cs = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, c, aF)
	a = m.M
	w = cs
N:
	if w != 0 {
		goto O
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = af
	cu = m.G4
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = Fn3444(m, v, cv)
	a = m.M
	if cw != 0 {
		goto P
	}
	R = af
	S = 348
	T = 0
g:
	ar = 0
	i = ar
	j = R
	u = S
	k = T
	l = ar
	n = ar
b:
	Fn3447(m, v, s, J, t)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if V == 0 {
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bT {
		goto h
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bU
	if bU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if W == 0 {
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bV {
		goto i
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bW
	if bW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
i:
	X = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if X == 0 {
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bX {
		goto j
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bY
	if bY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
j:
	if i == 0 {
		goto k
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bZ {
		goto k
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b0
	if b0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if n == 0 {
		goto l
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b1 {
		goto l
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b2
	if b2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	if l == 0 {
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b3 {
		goto m
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b4
	if b4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if k == 0 {
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b5 {
		goto n
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b6
	if b6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if j == 0 {
		goto o
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b7 {
		goto o
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b8
	if b8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	b9 = m.G1
	Fn3445(m, b9+58196, u, b9+4445)
	a = m.M
	o = 0
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Y == 0 {
		F = o
		goto d
	}
	ca = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ca {
		F = o
		goto d
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cb
	if cb != 0 {
		F = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	F = o
	goto d
Q:
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aD + 1
R:
	ae = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aE {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aE + 1
S:
	cp = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	J = r
	s = ae
	t = cp
	goto v
T:
	if q == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
p:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(v)+92))
	ac = ck
U:
	r = *(*int32)(unsafe.Add(a, uint32(ac)))
	if r == 0 {
		goto V
	}
	cl = m.G5
	if r != cl {
		goto Q
	}
V:
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if aA != 0 {
		ac = aA
		goto U
	}
	ad = 0
	J = ad
	s = ad
	t = ad
	goto v
t:
	if l2 != 1 {
		goto L
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ay {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ay + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	c = H
	goto p
u:
	ab = 0
	cf = m.G1
	cg = Fn3571(m, l3, l1+l2<<2, b+104, ab, b+100, l2, Z, cf+58213, ab)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cg < ab {
		goto T
	}
	if l2 != 0 {
		c = q
		goto p
	}
	if q != 0 {
		c = q
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G + 58213
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G + 124857
	ch = m.G15
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, G+124398, b+80)
	a = m.M
	goto a
K:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ax {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ax + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	goto u
M:
	ct = m.Env.PyObject_GetAttr(m, c, aF)
	a = m.M
	w = ct
	goto N
e:
	av = 0
	i = d
	j = U
	u = p
	k = av
	l = av
	n = av
	goto b
q:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto w
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	da = Fn3640(m)
	a = m.M
	if da != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as
	db = m.G1
	dc = m.G9
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, db+52812, b+32)
	a = m.M
Y:
	bS = 0
	i = bS
	j = 0
	u = p
	k = bS
	l = y
	n = au
	goto b
P:
	aO = m.G1
	Fn3445(m, aO+58196, 348, aO+4445)
	a = m.M
	Fn3446(m, v, b+124, b+120, b+116)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aP + 1
Z:
	cx = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[149])))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if aR == 0 {
		goto aa
	}
	cz = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, c, aQ)
	a = m.M
	x = cz
ab:
	p = 350
	if x != 0 {
		goto ac
	}
	ag = 0
	i = ag
	j = af
	u = p
	k = ag
	l = ag
	n = c
	goto b
O:
	aH = *(*int32)(unsafe.Add(a, uint32(v)+92))
	K = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = J
	if K == 0 {
		goto r
	}
	aI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aI {
		goto r
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aJ
	if aJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
r:
	if s == 0 {
		goto s
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto s
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if t == 0 {
		o = w
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		o = w
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		o = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = w
	goto c
aa:
	cA = m.Env.PyObject_GetAttr(m, c, aQ)
	a = m.M
	x = cA
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	d = m.Env.PyObject_VectorcallMethod(m, cC, b+104, int32(-2147483646), int32(0))
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto x
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto y
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	ah = 0
	if d == 0 {
		R = ah
		S = p
		T = 0
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cD = m.G13
	if aW == cD {
		goto ad
	}
	cE = m.G14
	if aW != cE {
		goto ae
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aX != 3 {
		A = aX
		goto z
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aZ {
		ai = aY
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aZ + 1
	cF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = cF
af:
	N = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a0 {
		a1 = ai
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a0 + 1
	cG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a1 = cG
ag:
	aj = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if a2 <= 1073741823 {
		a9 = a2
		am = aj
		ba = L
		bb = N
		goto A
	}
	B = aj
	C = L
	D = N
B:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		f = B
		h = C
		g = D
		goto f
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd == 0 {
		bk = d
		bl = B
		bm = C
		bn = D
		goto C
	}
	f = B
	h = C
	g = D
f:
	cU = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[148])))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(cV)+76))
	if bp == 0 {
		goto ah
	}
	cW = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, c, bo, h)
	a = m.M
	bq = cW
ai:
	br = 0
	if br <= bq {
		goto aj
	}
	i = 0
	j = br
	u = p
	k = f
	l = h
	n = g
	goto b
C:
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	f = bl
	h = bm
	g = bn
	goto f
ae:
	e = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if e == 0 {
		U = ah
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto D
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(cP)+112))
	y = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if y != 0 {
		goto ak
	}
	bg = 0
	as = cO + 27538
	at = bg
	au = bg
	goto q
A:
	*(*int32)(unsafe.Add(a, uint32(am))) = a9 + 1
	B = am
	C = ba
	D = bb
	goto B
al:
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a6 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a6 + 1
am:
	P = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a7 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a7 + 1
an:
	al = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741824 <= a8 {
		B = al
		C = O
		D = P
		goto B
	}
	a9 = a8
	am = al
	ba = O
	bb = P
	goto A
z:
	if A < 4 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	cH = m.G1
	cI = m.G9
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, cH+124482, b)
	a = m.M
	U = ah
	goto e
ad:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a3 == 3 {
		goto al
	}
	A = a3
	goto z
ao:
	ak = 0
	if A < ak {
		U = ak
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	a4 = m.G1
	if A == 1 {
		goto ap
	}
	a5 = 27538
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a4 + a5
	cL = m.G9
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, a4+52812, b+16)
	a = m.M
	U = ak
	goto e
ap:
	a5 = 124857
	goto aq
ak:
	cQ = m.G1
	z = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if z == 0 {
		as = cQ + 124857
		at = 1
		au = 0
		goto q
	}
	cR = m.G1
	E = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if E == 0 {
		as = cR + 27538
		at = 2
		au = z
		goto q
	}
	bh = 0
	cS = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cT = Fn3639(m, cS, 3)
	a = m.M
	if !(bh <= cT) {
		i = bh
		j = e
		u = p
		k = E
		l = y
		n = z
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		f = E
		h = y
		g = z
		goto f
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj != 0 {
		f = E
		h = y
		g = z
		goto f
	}
	bk = e
	bl = E
	bm = y
	bn = z
	goto C
ah:
	cX = m.Env.PyObject_SetAttr(m, c, bo, h)
	a = m.M
	bq = cX
	goto ai
aj:
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto E
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	if bt != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	cY = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[151])))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(cZ)+76))
	if bv == 0 {
		goto ar
	}
	c0 = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, c, bu, g)
	a = m.M
	bw = c0
as:
	bx = 0
	if bx <= bw {
		goto at
	}
	by = 0
	i = by
	j = bx
	u = p
	k = f
	l = by
	n = g
	goto b
ar:
	c1 = m.Env.PyObject_SetAttr(m, c, bu, g)
	a = m.M
	bw = c1
	goto as
at:
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bz {
		goto F
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bA
	if bA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	c2 = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[152])))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(c3)+76))
	if bC == 0 {
		goto au
	}
	c4 = m.T0[bC].(func(*base.Module, int32, int32, int32) int32)(m, c, bB, f)
	a = m.M
	bD = c4
av:
	bE = 0
	if bD < bE {
		R = bE
		S = p
		T = f
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bF {
		goto G
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bG
	if bG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	c6 = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[148])))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if bI == 0 {
		goto aw
	}
	c8 = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, c, bH)
	a = m.M
	an = c8
ax:
	if an != 0 {
		goto ay
	}
	bJ = 0
	R = bJ
	S = 351
	T = bJ
	goto g
au:
	c5 = m.Env.PyObject_SetAttr(m, c, bB, f)
	a = m.M
	bD = c5
	goto av
aw:
	c9 = m.Env.PyObject_GetAttr(m, c, bH)
	a = m.M
	an = c9
	goto ax
ay:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bK {
		goto H
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bL
	if bL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
H:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bM {
		goto I
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bN
	if bN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
I:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bO {
		goto J
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bP
	if bP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
J:
	Fn3447(m, v, s, J, t)
	a = m.M
	o = an
	goto c
}
func Fn3746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a8, gd, b, bW, a9, ba, bX, bb, bY, bc, bZ, bd, ge, gf, b0, gg int32
	var b1, gh, b2, ay, gi, be, gj, az, b3, bf, bg, b4, bh, b5, gk, b6 int32
	var gl, b7, ah, gm, b8, b9, gn, gp, gq, u, ai, bi, bj, ca, gr, bk int32
	var gs, aj, cb, cc, gt, gu, gv, bl, bm, cd, w, gw, gx, aA, bn, ce int32
	var cf, cg, ch, P, ak, ci, cj, ck, al, cl, cm, cn, co, cp, cq, cr int32
	var bo, cs, gy, bp, gz, am, ct, cu, gA, gB, gC, cv, v, gD, gE, aB int32
	var bq, cw, cx, cy, cz, cA, an, cB, cC, gF, gG, cD, gH, aC, cE, cF int32
	var cG, cH, cI, x, gI, cJ, cK, C, gJ, cL, cM, gK, gL, cN, c, cO int32
	var gM, cP, cQ, D, cR, cS, cT, aD, gN, E, cU, gO, aE, aF, cV, cW int32
	var cX, cY, ao, Q, cZ, c0, br, h, c1, c2, c3, c4, c5, c6, c7, bs int32
	var aG, gP, bt, F, gQ, c8, bu, c9, bv, da, gR, G, i, j, bw, gS int32
	var db, aH, bx, gT, gU, gV, dc, dd, gW, gX, r, by, gY, de, df, H int32
	var gZ, dg, dh, di, d, g0, dj, dk, I, dl, dm, dn, aI, g1, J, do int32
	var g2, aJ, bz, dp, dq, dr, ds, ap, dt, R, du, bA, k, dv, dw, dx int32
	var dy, dz, dA, dB, aK, g3, bB, K, g4, dC, bC, dD, bD, dE, g5, L int32
	var s, t, bE, dF, g6, bF, g7, aq, dG, dH, g8, g9, ha, bG, y, hb int32
	var hc, S, T, dI, dJ, bH, bI, dK, dL, N, aL, z, aM, dM, ar, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, hd, d1, he int32
	var d2, hf, aN, d3, d4, aO, d5, d6, d7, bJ, bK, bL, U, hg, d8, hh int32
	var hi, hj, d9, hk, hl, hm, hn, o, ea, eb, ec, ed, ho, hp, hq, hr int32
	var hs, bM, ee, ef, ht, bN, eg, aP, eh, ei, ej, ek, el, em, hu, hv int32
	var en, hw, hx, hy, hz, V, eo, ep, eq, er, hA, hB, bO, es, et, bP int32
	var eu, ev, ew, ex, ey, ez, hC, eA, hD, eB, hE, hF, hG, l, aQ, eC int32
	var eD, n, aR, eE, eF, aS, eG, eH, eI, W, X, Y, Z, hH, eJ, hI int32
	var hJ, hK, eK, hL, hM, hN, hO, p, eL, eM, eN, eO, hP, hQ, hR, hS int32
	var hT, bQ, eP, eQ, hU, bR, eR, aT, eS, eT, eU, eV, aU, eW, eX, eY int32
	var eZ, e0, e1, e2, e3, e4, e5, e6, aV, e7, e8, e9, fa, fb, fc, fd int32
	var hV, hW, fe, hX, hY, hZ, h0, aa, ff, fg, fh, fi, fj, fk, h1, h2 int32
	var fl, fm, q, h3, h4, h5, h6, fn, fo, fp, fq, h7, bS, h8, as, fr int32
	var fs, h9, ia, ib, bT, A, ic, ft, id, fu, ie, ig, ab, fv, ih, ii int32
	var ac, ad, fw, fx, bU, bV, fy, fz, B, O, aW, aX, fA, at, fB, fC int32
	var fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, e, f, g, aY, fO int32
	var fP, au, av, aw, aZ, fQ, fR, a0, fS, fT, fU, ae, af, ag, fV, fW int32
	var fX, fY, a1, fZ, f0, a2, f1, f2, a3, f3, f4, f5, a4, ij, ik, il int32
	var a5, f6, f7, a6, f8, f9, a7, ga, gb, gc, ax int32
	var im, in int64
	_, _, _ = gm, gq, il
	a8 = 0
	gd = m.G0
	b = gd - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	bW = m.G1
	im = *(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = im
	in = *(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = in
	if l3 == a8 {
		goto Y
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a9 < 0 {
		goto k
	}
	if a9 == 0 {
		goto Y
	}
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		goto aX
	default:
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 65288
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah + 27538
	gm = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aZ
	}
	b8 = ah + 6718
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b8
	if l2 < 2 {
		goto a1
	}
	b9 = 3
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b9
	gn = m.G15
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_Format(m, gp, ah+124398, b)
	a = m.M
g:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a6 == 0 {
		goto l
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < f8 {
		goto l
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = f9
	if f9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
l:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a7 == 0 {
		goto m
	}
	ga = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ga {
		goto m
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gb
	if gb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
m:
	gc = m.G1
	Fn3445(m, gc+65275, 1337, gc+4445)
	a = m.M
	ax = 0
h:
	m.G0 = b + 112
	return ax
k:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a5 == 0 {
		goto g
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < f6 {
		goto g
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = f7
	if f7 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	goto g
ac:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4 + 65288
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a4 + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4 + 27538
	ij = m.G15
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = m.Env.PyErr_Format(m, ik, a4+124398, b+32)
	a = m.M
	goto k
e:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bj
	ca = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[155])))
	bk = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[156])))
	gs = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, gr, bk, gs)
	a = m.M
	if aj == bj {
		goto a3
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cb {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cb + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	w = aj
a5:
	gw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gx = m.G12
	if gw == gx {
		goto a6
	}
	P = 0
	ak = w
	ci = b + 68
	cj = -2147483646
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	ck = 0
	al = Fn3456(m, ak, ci, cj, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	if P == ck {
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cl {
		goto n
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cm
	if cm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	cn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cn {
		goto ad
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = co
	if co != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ad:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cp
	if al != 0 {
		goto a8
	}
	e = 1338
	f = cp
	g = 0
a:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aY == 0 {
		au = e
		av = f
		aw = g
		goto i
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fO {
		au = e
		av = f
		aw = g
		goto i
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fP
	if fP != 0 {
		au = e
		av = f
		aw = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	au = e
	av = f
	aw = g
i:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aZ == 0 {
		goto o
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fQ {
		goto o
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fR
	if fR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
o:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a0 == 0 {
		goto p
	}
	fS = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fS {
		goto p
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fT
	if fT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
p:
	fU = m.G1
	Fn3445(m, fU+65275, au, fU+4445)
	a = m.M
	ae = 0
	af = av
	ag = aw
ae:
	if ag == 0 {
		goto q
	}
	fV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fV {
		goto q
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fW
	if fW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
q:
	if af == 0 {
		goto r
	}
	fX = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fX {
		goto r
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fY
	if fY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a1 == 0 {
		goto s
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fZ {
		goto s
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = f0
	if f0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
s:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a2 == 0 {
		goto t
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < f1 {
		goto t
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = f2
	if f2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a3 == 0 {
		ax = ae
		goto h
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < f3 {
		ax = ae
		goto h
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = f4
	if f4 != 0 {
		ax = ae
		goto h
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	ax = ae
	goto h
Y:
	switch l2 + -2 {
	case 0:
		bf = a8
		goto af
	case 1:
		goto a9
	default:
		goto aY
	}
Z:
	bd = 0
	ge = m.G1
	gf = Fn3571(m, l3, l1+l2<<2, b+64, bd, b+88, l2, a9, ge+65288, bd)
	a = m.M
	if gf < bd {
		goto k
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if b0 != 0 {
		ay = b0
		goto ba
	}
	gg = m.G17
	b1 = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < b1 {
		goto bb
	}
	gh = m.G17
	*(*int32)(unsafe.Add(a, uint32(gh))) = b1 + 1
bb:
	b2 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b2
	ay = b2
ba:
	if 1 < uint32(l2) {
		u = ay
		goto e
	}
	gi = *(*int32)(unsafe.Add(a, uint32(b+88+l2<<2)))
	if gi == 0 {
		f5 = l2
		goto ac
	}
	be = l2 + 1
	if be == 2 {
		u = ay
		goto e
	}
	gj = *(*int32)(unsafe.Add(a, uint32(b+88+be<<2)))
	if gj == 0 {
		f5 = be
		goto ac
	}
	u = ay
	goto e
aa:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bZ {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bZ + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bc
	goto Z
ab:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bY {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bY + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bb
	goto aa
aX:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bX {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bX + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ba
	goto ab
af:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < b4 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = b4 + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < b5 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = b5 + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bh
	if bf != 0 {
		u = bf
		goto e
	}
	gk = m.G17
	b6 = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < b6 {
		goto bh
	}
	gl = m.G17
	*(*int32)(unsafe.Add(a, uint32(gl))) = b6 + 1
bh:
	b7 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b7
	u = b7
	goto e
a9:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < b3 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = b3 + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = az
	bf = az
	goto af
aZ:
	b8 = ah + 7192
	goto a0
a1:
	b9 = 2
	goto a2
a3:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto ag
	}
	gt = m.G22
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_GivenExceptionMatches(m, cc, gu)
	a = m.M
	if gv != 0 {
		goto bj
	}
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bl
	e = 1338
	f = bl
	g = bl
	goto a
ag:
	bm = Fn3464(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bm
	if bm != 0 {
		w = bm
		goto a5
	}
	cd = 0
	e = 1338
	f = cd
	g = cd
	goto a
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
a6:
	aA = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ce {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = ce + 1
bk:
	cf = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cf {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cf + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	cg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cg {
		goto ah
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ch
	if ch != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	P = bn
	ak = aA
	ci = b + 64
	cj = 3
	goto a7
a8:
	cq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cq {
		goto ai
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cr
	if cr != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ai:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bo
	cs = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[155])))
	bp = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[157])))
	gz = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, gy, bp, gz)
	a = m.M
	if am == bo {
		goto bm
	}
	ct = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ct {
		v = am
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ct + 1
	v = am
aj:
	gD = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gE = m.G12
	if gD == gE {
		goto bn
	}
	cA = 0
	an = v
	cB = b + 68
	cC = -2147483646
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cA
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gG
	cD = 0
	gH = Fn3456(m, an, cB, cC, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gH
	aC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aC == cD {
		goto u
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cE {
		goto u
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cF
	if cF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
u:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cH {
		goto ak
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cI
	if cI != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ak:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x != 0 {
		goto bp
	}
	au = 1339
	av = 0
	aw = cG
	goto i
j:
	fN = 0
	e = 1339
	f = fN
	g = fN
	goto a
bm:
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto bq
	}
	gA = m.G22
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_GivenExceptionMatches(m, cu, gB)
	a = m.M
	if gC == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	cv = Fn3464(m, bp)
	a = m.M
	if cv == 0 {
		goto j
	}
	v = cv
	goto aj
bn:
	aB = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	bq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cw {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cw + 1
br:
	cx = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cx {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cx + 1
bs:
	cy = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cy {
		goto al
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cz
	if cz != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
al:
	cA = aB
	an = bq
	cB = b + 64
	cC = 3
	goto bo
bp:
	gI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[159])))
	C = m.Env.X_PyType_Lookup(m, cJ, cK)
	a = m.M
	if C == 0 {
		goto bt
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(gJ)+136))
	if cL != 0 {
		goto bu
	}
	cM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cM {
		c = C
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cM + 1
	c = C
am:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cO
	gM = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[160])))
	D = m.Env.X_PyType_Lookup(m, cP, cQ)
	a = m.M
	if D == cO {
		goto bv
	}
	cR = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+136))
	if cS != 0 {
		goto bw
	}
	cT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cT {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cT + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	E = D
	cU = cR
by:
	gO = m.G12
	if cU == gO {
		goto bz
	}
	ao = E
	Q = 0
	cZ = b + 68
	c0 = -2147483648
bA:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	h = Fn3456(m, ao, cZ, c0, br)
	a = m.M
	if Q == br {
		goto v
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c1 {
		goto v
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c2
	if c2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c3 {
		goto an
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c4
	if c4 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
an:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c5
	if h == c5 {
		goto w
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c6 {
		goto ao
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c7
	if c7 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ao:
	bs = b + 68
	aG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gP = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	bt = gP
bB:
	F = *(*int32)(unsafe.Add(a, uint32(bt)))
	if F == 0 {
		goto bC
	}
	gQ = m.G5
	if F != gQ {
		goto bD
	}
bC:
	c8 = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if c8 != 0 {
		bt = c8
		goto bB
	}
	bu = 0
	G = bu
	i = bu
	j = bu
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bw = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gS
	db = b + 68
	aH = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[162])))
	bx = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[163])))
	if bx != gT {
		goto bF
	}
	dc = 24
bG:
	dd = *(*int32)(unsafe.Add(a, uint32(aH+dc)))
	if dd == 0 {
		goto ap
	}
	gW = m.T0[dd].(func(*base.Module, int32, int32, int32, int32) int32)(m, aH, db, -2147483646, 0)
	a = m.M
	r = gW
bH:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	if r == by {
		n = by
		goto f
	}
	gY = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(r)+4))
	df = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[159])))
	H = m.Env.X_PyType_Lookup(m, de, df)
	a = m.M
	if H == 0 {
		goto bI
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(gZ)+136))
	if dg != 0 {
		goto bJ
	}
	dh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dh {
		d = H
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dh + 1
	d = H
aq:
	g0 = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[160])))
	I = m.Env.X_PyType_Lookup(m, dj, dk)
	a = m.M
	if I == 0 {
		goto bK
	}
	dl = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+136))
	if dm != 0 {
		goto bL
	}
	dn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dn {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dn + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	J = I
	do = dl
bN:
	g2 = m.G12
	if do == g2 {
		goto bO
	}
	ap = J
	dt = bs
	R = 0
	du = -2147483648
bP:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	k = Fn3456(m, ap, dt, du, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	if R == bA {
		goto x
	}
	dv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dv {
		goto x
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dw
	if dw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
x:
	dx = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dx {
		goto ar
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dy
	if dy != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ar:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dz
	if k == dz {
		goto y
	}
	dA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dA {
		goto as
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dB
	if dB != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
as:
	aK = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g3 = *(*int32)(unsafe.Add(a, uint32(aK)+92))
	bB = g3
bQ:
	K = *(*int32)(unsafe.Add(a, uint32(bB)))
	if K == 0 {
		goto bR
	}
	g4 = m.G5
	if K != g4 {
		goto bS
	}
bR:
	dC = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if dC != 0 {
		bB = dC
		goto bQ
	}
	bC = 0
	L = bC
	s = bC
	t = bC
bT:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bE
	dF = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[155])))
	bF = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[164])))
	g7 = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, g6, bF, g7)
	a = m.M
	if aq == bE {
		goto bU
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dG {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dG + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq
	y = aq
bW:
	hb = *(*int32)(unsafe.Add(a, uint32(y)+4))
	hc = m.G12
	if hb == hc {
		goto bX
	}
	N = y
	aL = bs
	z = 0
	aM = -2147483646
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	dM = 0
	ar = Fn3456(m, N, aL, aM, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	if z == dM {
		goto A
	}
	dN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dN {
		goto A
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dO
	if dO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	dP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dP {
		goto at
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dQ
	if dQ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
at:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dR
	if ar == dR {
		goto bY
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dS {
		goto au
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dT
	if dT != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
au:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dU
	if s == dU {
		goto B
	}
	dV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dV {
		goto B
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dW
	if dW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	if L == 0 {
		goto C
	}
	dX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dX {
		goto C
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dY
	if dY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
C:
	if t == 0 {
		goto D
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dZ {
		goto D
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d0
	if d0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	hd = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[165])))
	he = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(he)+64))
	if d2 != 0 {
		goto bZ
	}
	hf = m.Env.PyObject_Call(m, d, d1, int32(0))
	a = m.M
	V = hf
av:
	eo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eo {
		goto aw
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ep
	if ep != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aw:
	if V == 0 {
		l = k
		goto b
	}
	eq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eq {
		goto E
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = er
	if er != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
E:
	if j == 0 {
		goto F
	}
	eu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eu {
		goto F
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ev
	if ev != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	if G == 0 {
		goto G
	}
	ew = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ew {
		goto G
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ex
	if ex != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
G:
	if i == 0 {
		goto H
	}
	ey = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ey {
		goto H
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ez
	if ez != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	hC = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[165])))
	hD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(hD)+64))
	if eB != 0 {
		goto b0
	}
	hE = m.Env.PyObject_Call(m, c, eA, int32(0))
	a = m.M
	aa = hE
ax:
	ff = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ff {
		goto ay
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fg
	if fg != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ay:
	if aa != 0 {
		goto b1
	}
	e = 1339
	f = k
	g = h
	goto a
bu:
	cN = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, C, x, cJ)
	a = m.M
	if cN == 0 {
		goto j
	}
	c = cN
	goto am
bt:
	gK = m.G4
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	m.Env.PyErr_SetObject(m, gL, cK)
	a = m.M
	goto j
c:
	h3 = m.G18
	if u == h3 {
		goto az
	}
	h4 = m.G17
	if u == h4 {
		goto az
	}
	h5 = m.G5
	if u != h5 {
		goto b2
	}
az:
	h6 = m.G18
	fo = base.B2i32(u == h6)
b3:
	if fo == 0 {
		goto b4
	}
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fp
	fq = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[155])))
	bS = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[166])))
	h8 = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, h7, bS, h8)
	a = m.M
	if as == fp {
		goto b5
	}
	fr = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fr {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = fr + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	A = as
b7:
	ic = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[167])))
	id = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(id)+72))
	if fu == 0 {
		goto b8
	}
	ie = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, ai, ft)
	a = m.M
	ab = ie
b9:
	fv = 1343
	if ab == 0 {
		e = fv
		f = q
		g = h
		goto a
	}
	ih = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ii = m.G12
	if ih == ii {
		goto ca
	}
	B = 0
	O = A
	aW = -2147483646
	aX = bs
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	fA = 0
	at = Fn3456(m, O, aX, aW, fA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	if B == fA {
		goto J
	}
	fB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fB {
		goto J
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fC
	if fC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	fD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fD {
		goto aA
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fE
	if fE != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aA:
	fF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fF {
		goto aB
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fG
	if fG != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aB:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fH
	if at == fH {
		e = fv
		f = q
		g = h
		goto a
	}
	fI = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fI {
		goto aC
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fJ
	if fJ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
b4:
	fK = m.G5
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < fL {
		ae = fK
		af = q
		ag = h
		goto ae
	}
	fM = m.G5
	*(*int32)(unsafe.Add(a, uint32(fM))) = fL + 1
	ae = fM
	af = q
	ag = h
	goto ae
w:
	fl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fl {
		goto aD
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fm
	if fm != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	e = 1339
	f = 0
	g = 0
	goto a
bv:
	h1 = m.G4
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	m.Env.PyErr_SetObject(m, h2, cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto w
bw:
	aD = m.T0[cS].(func(*base.Module, int32, int32, int32) int32)(m, D, x, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aD
	if aD == 0 {
		goto w
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	E = aD
	cU = gN
	goto by
bz:
	aE = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cV {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cV + 1
cb:
	cW = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cW {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cW + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aF
	cX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cX {
		goto aE
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cY
	if cY != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aE:
	ao = aF
	Q = aE
	cZ = b + 64
	c0 = 1
	goto bA
bD:
	c9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c9 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = c9 + 1
cd:
	bv = *(*int32)(unsafe.Add(a, uint32(F)+4))
	da = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < da {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = da + 1
ce:
	gR = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	G = F
	i = gR
	j = bv
	goto bE
ap:
	gX = m.Env.PyObject_VectorcallDict(m, aH, db, int32(-2147483646), int32(0))
	a = m.M
	r = gX
	goto bH
bF:
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+85)))
	if gU&8 == 0 {
		goto ap
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bx)+28))
	dc = gV
	goto bG
aF:
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
	q = fj
	goto c
b0:
	hV = m.G1
	hW = m.Env.Py_EnterRecursiveCall(m, hV+12755)
	a = m.M
	if hW != 0 {
		goto aG
	}
	fe = m.T0[eB].(func(*base.Module, int32, int32, int32) int32)(m, c, eA, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fe != 0 {
		aa = fe
		goto ax
	}
	hX = m.Env.PyErr_Occurred(m)
	a = m.M
	if hX != 0 {
		goto aG
	}
	hY = m.G1
	hZ = m.G20
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	m.Env.PyErr_SetString(m, h0, hY+51292)
	a = m.M
aG:
	aa = 0
	goto ax
f:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aR == 0 {
		goto K
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eE {
		goto K
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eF
	if eF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
K:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aS == 0 {
		goto L
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eG {
		goto L
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eH
	if eH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
L:
	eI = m.G1
	Fn3445(m, eI+65275, 1340, eI+4445)
	a = m.M
	Fn3446(m, aG, b+100, b+108, b+104)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	Z = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if Z == 0 {
		goto M
	}
	hH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(hH)+64))
	if eJ != 0 {
		goto cf
	}
	hI = m.Env.PyObject_Call(m, c, Z, int32(0))
	a = m.M
	p = hI
aH:
	eL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eL {
		goto aI
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eM
	if eM != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aI:
	eN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eN {
		goto aJ
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eO
	if eO != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aJ:
	if p == 0 {
		goto M
	}
	hP = m.G18
	if p == hP {
		goto aK
	}
	hQ = m.G17
	if p == hQ {
		goto aK
	}
	hR = m.G5
	if p != hR {
		goto cg
	}
aK:
	hS = m.G18
	bQ = base.B2i32(p == hS)
ch:
	eP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eP {
		goto aL
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eQ
	if eQ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aL:
	if bQ < 0 {
		goto M
	}
	if bQ != 0 {
		goto ci
	}
	hU = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3484(m, hU, W, X, Y)
	a = m.M
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bR
M:
	eR = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	aT = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = G
	if aT == 0 {
		goto N
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eS {
		goto N
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eT
	if eT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
N:
	if j == 0 {
		goto O
	}
	eU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eU {
		goto O
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eV
	if eV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	aU = 1339
	if i == 0 {
		e = aU
		f = n
		g = h
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eW {
		e = aU
		f = n
		g = h
		goto a
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eX
	if eX != 0 {
		e = aU
		f = n
		g = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = aU
	f = n
	g = h
	goto a
b:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aQ == 0 {
		n = l
		goto f
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eC {
		n = l
		goto f
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eD
	if eD != 0 {
		n = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	n = l
	goto f
aM:
	l = 0
	goto b
bI:
	hF = m.G4
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	m.Env.PyErr_SetObject(m, hG, df)
	a = m.M
	goto aM
bJ:
	di = m.T0[dg].(func(*base.Module, int32, int32, int32) int32)(m, H, r, de)
	a = m.M
	if di == 0 {
		goto aM
	}
	d = di
	goto aq
cj:
	Fn3426(m, bJ)
	a = m.M
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bP
	Fn3426(m, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bP
	Fn3426(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bP
	Fn3447(m, aK, s, L, t)
	a = m.M
	goto E
y:
	bO = 0
	es = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < es {
		l = bO
		goto b
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = et
	if et != 0 {
		l = bO
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = bO
	goto b
bK:
	hA = m.G4
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	m.Env.PyErr_SetObject(m, hB, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto y
bL:
	aI = m.T0[dm].(func(*base.Module, int32, int32, int32) int32)(m, I, r, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aI
	if aI == 0 {
		goto y
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	J = aI
	do = g1
	goto bN
bO:
	aJ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dp {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dp + 1
ck:
	dq = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dq {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dq + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aJ
	dr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dr {
		goto aN
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ds
	if ds != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aN:
	ap = aJ
	dt = b + 64
	R = bz
	du = 1
	goto bP
bS:
	dD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dD {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = dD + 1
cm:
	bD = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dE {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dE + 1
cn:
	g5 = m.Env.PyException_GetTraceback(m, K)
	a = m.M
	L = K
	s = bD
	t = g5
	goto bT
bZ:
	hu = m.G1
	hv = m.Env.Py_EnterRecursiveCall(m, hu+12755)
	a = m.M
	if hv != 0 {
		goto aO
	}
	en = m.T0[d2].(func(*base.Module, int32, int32, int32) int32)(m, d, d1, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if en != 0 {
		V = en
		goto av
	}
	hw = m.Env.PyErr_Occurred(m)
	a = m.M
	if hw != 0 {
		goto aO
	}
	hx = m.G1
	hy = m.G20
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	m.Env.PyErr_SetString(m, hz, hx+51292)
	a = m.M
aO:
	V = 0
	goto av
d:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aO == 0 {
		goto P
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d5 {
		goto P
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = d6
	if d6 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
P:
	d7 = m.G1
	Fn3445(m, d7+65275, 1341, d7+4445)
	a = m.M
	Fn3446(m, aK, b+104, b+108, b+100)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bL
	U = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if U == 0 {
		goto Q
	}
	hg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(hg)+64))
	if d8 != 0 {
		goto co
	}
	hh = m.Env.PyObject_Call(m, d, U, int32(0))
	a = m.M
	o = hh
aP:
	ea = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ea {
		goto aQ
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eb
	if eb != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aQ:
	ec = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ec {
		goto aR
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ed
	if ed != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aR:
	if o == 0 {
		goto Q
	}
	ho = m.G18
	if o == ho {
		goto aS
	}
	hp = m.G17
	if o == hp {
		goto aS
	}
	hq = m.G5
	if o != hq {
		goto cp
	}
aS:
	hr = m.G18
	bM = base.B2i32(o == hr)
cq:
	ee = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ee {
		goto aT
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ef
	if ef != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aT:
	if bM < 0 {
		goto Q
	}
	if bM != 0 {
		goto cj
	}
	ht = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3484(m, ht, bJ, bK, bL)
	a = m.M
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bN
Q:
	eg = *(*int32)(unsafe.Add(a, uint32(aK)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = L
	if aP == 0 {
		goto R
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eh {
		goto R
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ei
	if ei != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
R:
	if s == 0 {
		goto S
	}
	ej = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ej {
		goto S
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ek
	if ek != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
S:
	if t == 0 {
		l = k
		goto b
	}
	el = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < el {
		l = k
		goto b
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = em
	if em != 0 {
		l = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = k
	goto b
bU:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto cr
	}
	g8 = m.G22
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = m.Env.PyErr_GivenExceptionMatches(m, dH, g9)
	a = m.M
	if ha == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	bG = Fn3464(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bG
	if bG == 0 {
		goto d
	}
	y = bG
	goto bW
bX:
	S = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	T = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dI {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = dI + 1
cs:
	dJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dJ {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = dJ + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	bH = 3
	bI = b + 64
	dK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dK {
		N = T
		aL = bI
		z = S
		aM = bH
		goto z
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dL
	if dL != 0 {
		N = T
		aL = bI
		z = S
		aM = bH
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	N = T
	aL = bI
	z = S
	aM = bH
	goto z
bY:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aN == 0 {
		goto d
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d3 {
		goto d
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = d4
	if d4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto d
co:
	hi = m.G1
	hj = m.Env.Py_EnterRecursiveCall(m, hi+12755)
	a = m.M
	if hj != 0 {
		goto aU
	}
	d9 = m.T0[d8].(func(*base.Module, int32, int32, int32) int32)(m, d, U, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if d9 != 0 {
		o = d9
		goto aP
	}
	hk = m.Env.PyErr_Occurred(m)
	a = m.M
	if hk != 0 {
		goto aU
	}
	hl = m.G1
	hm = m.G20
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	m.Env.PyErr_SetString(m, hn, hl+51292)
	a = m.M
aU:
	o = 0
	goto aP
cp:
	hs = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	bM = hs
	goto cq
ci:
	if W == 0 {
		goto T
	}
	eY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eY {
		goto T
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eZ
	if eZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
T:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e0
	if X == e0 {
		goto U
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e1 {
		goto U
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e2
	if e2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
U:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e3
	if Y == e3 {
		goto V
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e4 {
		goto V
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e5
	if e5 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
V:
	e6 = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	aV = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = G
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e7
	if aV == e7 {
		goto W
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e8 {
		goto W
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = e9
	if e9 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
W:
	if j == 0 {
		goto X
	}
	fa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fa {
		goto X
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fb
	if fb != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
X:
	if i == 0 {
		q = n
		goto c
	}
	fc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fc {
		q = n
		goto c
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fd
	if fd == 0 {
		fj = n
		fk = i
		goto aF
	}
	q = n
	goto c
cf:
	hJ = m.G1
	hK = m.Env.Py_EnterRecursiveCall(m, hJ+12755)
	a = m.M
	if hK != 0 {
		goto aV
	}
	eK = m.T0[eJ].(func(*base.Module, int32, int32, int32) int32)(m, c, Z, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eK != 0 {
		p = eK
		goto aH
	}
	hL = m.Env.PyErr_Occurred(m)
	a = m.M
	if hL != 0 {
		goto aV
	}
	hM = m.G1
	hN = m.G20
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	m.Env.PyErr_SetString(m, hO, hM+51292)
	a = m.M
aV:
	p = 0
	goto aH
cg:
	hT = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	bQ = hT
	goto ch
b1:
	fh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fh {
		q = k
		goto c
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fi
	if fi != 0 {
		q = k
		goto c
	}
	fj = k
	fk = aa
	goto aF
b2:
	fn = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if 0 <= fn {
		fo = fn
		goto b3
	}
	e = 1342
	f = q
	g = h
	goto a
b5:
	fs = m.Env.PyErr_Occurred(m)
	a = m.M
	if fs == 0 {
		goto aW
	}
	h9 = m.G22
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_GivenExceptionMatches(m, fs, ia)
	a = m.M
	if ib != 0 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
cv:
	e = 1343
	f = q
	g = h
	goto a
aW:
	bT = Fn3464(m, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bT
	if bT != 0 {
		A = bT
		goto b7
	}
	goto cv
cu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aW
b8:
	ig = m.Env.PyObject_GetAttr(m, ai, ft)
	a = m.M
	ab = ig
	goto b9
ca:
	ac = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(A)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fw {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = fw + 1
cw:
	fx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fx {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = fx + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	bU = 3
	bV = b + 64
	fy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fy {
		B = ac
		O = ad
		aW = bU
		aX = bV
		goto I
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fz
	if fz != 0 {
		B = ac
		O = ad
		aW = bU
		aX = bV
		goto I
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	B = ac
	O = ad
	aW = bU
	aX = bV
	goto I
}
func Fn3765(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, fa, b, fb, bK, fc, fd, fe, bL, bM, Y, aw, bN, bO, bP, bQ int32
	var bR, bS, ax, ff, fg, fh, fi, ay, bT, az, bU, fj, bV, aA, fk, bW int32
	var fl, bX, bY, bZ, b0, b1, b2, b3, aB, f, C, b4, b5, aC, fm, fn int32
	var q, Z, k, fo, fp, b6, b7, fq, b8, b9, aD, D, fr, fs, aE, aa int32
	var aF, aG, ab, ac, aH, aI, ad, aJ, ft, fu, ca, cb, ae, fv, af, cc int32
	var cd, fw, ce, cf, aK, ag, cg, fx, ch, ci, aL, aM, cj, ck, cl, cm int32
	var cn, aN, r, s, fy, fz, fA, co, fB, cp, fC, cq, fD, cr, fE, cs int32
	var fF, ct, fG, fH, cu, E, cv, cw, cx, cy, fI, fJ, cz, fK, fL, aO int32
	var fM, cA, fN, fO, fP, aP, fQ, fR, fS, fT, aQ, fU, fV, cB, fW, fX int32
	var fY, fZ, f0, f1, f2, cC, f3, cD, f4, t, f5, cE, cF, cG, aR, f6 int32
	var f7, f8, l, cH, cI, f9, ga, aS, cJ, u, gb, gc, gd, cK, cL, cM int32
	var cN, ge, gf, cO, n, cP, gg, gh, gi, cQ, cR, gj, gk, cS, o, cT int32
	var gl, gm, gn, cU, cV, F, gp, gq, aT, v, cW, gr, gs, gt, cX, cY int32
	var ah, gu, gv, gw, aU, gx, gy, gz, ai, gA, gB, gC, gD, cZ, gE, gF int32
	var gG, gH, gI, c0, gJ, gK, gL, gM, G, gN, gO, aV, aW, c1, gP, gQ int32
	var gR, aX, c2, c3, aj, gS, gT, gU, H, gV, gW, gX, gY, ak, gZ, g0 int32
	var g1, g2, c4, g3, g4, g5, g6, c5, g7, g8, g9, ha, hb, I, hc, hd int32
	var aY, w, c6, he, hf, hg, c7, c8, al, hh, hi, hj, aZ, hk, hl, hm int32
	var hn, ho, am, hp, hq, hr, hs, c9, ht, hu, hv, hw, a0, hx, hy, hz int32
	var hA, hB, J, hC, hD, hE, hF, a1, e, da, hG, db, hH, hI, hJ, hK int32
	var a2, dc, dd, de, hL, hM, g, an, hN, hO, hP, hQ, df, hR, ao, dg int32
	var dh, di, hS, hT, a3, hU, hV, dj, a4, dk, dl, dm, K, hW, hX, hY int32
	var hZ, a5, dn, h0, do, h1, h2, h3, h4, a6, dp, dq, dr, h5, h6, h7 int32
	var h8, h9, ia, h, ap, ib, ic, id, ie, ds, ig, aq, dt, du, dv, ih int32
	var ii, a7, ij, ik, dw, a8, dx, dy, dz, L, il, im, in, io, a9, dA int32
	var ip, dB, iq, ir, is, it, ba, dC, dD, dE, iu, iv, iw, ix, iy, iz int32
	var bb, dF, iA, iB, dG, bc, dH, dI, dJ, N, iC, iD, iE, iF, bd, dK int32
	var iG, dL, iH, iI, iJ, iK, be, dM, dN, dO, iL, iM, iN, iO, iP, iQ int32
	var bf, dP, iR, iS, dQ, bg, dR, dS, dT, O, iT, iU, iV, iW, bh, dU int32
	var iX, dV, iY, iZ, i0, i1, bi, dW, dX, dY, i2, i3, i4, i5, i6, i7 int32
	var i, ar, i8, i9, ja, jb, dZ, jc, as, d0, d1, d2, jd, je, bj, jf int32
	var jg, d3, bk, d4, d5, d6, P, jh, ji, jj, jk, bl, d7, jl, d8, jm int32
	var jn, jo, jp, bm, d9, ea, eb, jq, jr, js, jt, Q, ju, jv, jw, jx int32
	var bn, ec, jy, ed, jz, jA, jB, jC, bo, ee, ef, eg, R, jD, jE, jF int32
	var jG, bp, eh, jH, ei, jI, jJ, jK, jL, bq, ej, ek, el, S, jM, jN int32
	var jO, jP, br, em, jQ, en, jR, jS, jT, jU, bs, eo, ep, eq, T, jV int32
	var jW, jX, jY, bt, er, jZ, es, j0, j1, j2, j3, bu, et, eu, ev, U int32
	var j4, j5, j6, j7, bv, ew, j8, j9, ex, bw, ey, ka, ez, eA, kb, kc int32
	var kd, bx, eB, eC, eD, V, ke, kf, kg, kh, by, eE, ki, eF, kj, kk int32
	var kl, km, bz, eG, eH, eI, W, kn, ko, kp, kq, bA, eJ, kr, eK, ks int32
	var kt, ku, kv, bB, eL, eM, eN, X, kw, kx, ky, kz, bC, eO, kA, eP int32
	var kB, kC, kD, kE, bD, eQ, eR, eS, bE, eT, kF, kG, kH, bF, eU, eV int32
	var p, kI, kJ, kK, bG, bH, eW, eX, c, d, eY, x, y, z, eZ, e0 int32
	var A, B, at, e1, e2, au, e3, e4, kL, e5, kM, kN, bI, e6, av, kO int32
	var e7, e8, kP, kQ, kR, kS, kT, kU, e9, bJ int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fj, hG, h0, ip, iG, iX, jl, jy, jH, jQ, jZ, j8, ki, kr, kA
	j = 0
	fa = m.G0
	b = fa - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	fb = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[168])))
	if bK == j {
		goto ac
	}
	if bK == l0 {
		bJ = j
		goto i
	}
	fc = m.G1
	fd = m.G6
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	m.Env.PyErr_SetString(m, fe, fc+119201)
	a = m.M
	bJ = -1
i:
	m.G0 = b + 272
	return bJ
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	bL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bL {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bL + 1
ad:
	bM = m.G1
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[168]))) = l0
	Y = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[169]))) = Y
	aw = 0
	if Y != 0 {
		goto ae
	}
	c = aw
	d = 1
a:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if eY == 0 {
		A = c
		B = d
		goto e
	}
	x = eY
	y = c
	z = d
f:
	eZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eZ {
		A = y
		B = z
		goto e
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e0
	if e0 != 0 {
		A = y
		B = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	A = y
	B = z
e:
	at = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if at == 0 {
		goto g
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < e1 {
		goto g
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = e2
	if e2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
g:
	au = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if au == 0 {
		goto h
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < e3 {
		goto h
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = e4
	if e4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
h:
	kL = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[168])))
	if e5 == 0 {
		goto af
	}
	kM = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[169])))
	if A^1|base.B2i32(kN == 0) != 0 {
		av = e5
		goto ag
	}
	bI = m.G1
	Fn3777(m, bI+18904, B, bI+1905)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[168])))
	if e6 == 0 {
		goto c
	}
	av = e6
ag:
	kO = m.G1
	*(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[168]))) = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e7 {
		goto c
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e8
	if e8 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
c:
	kT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[168])))
	if kU != 0 {
		goto ah
	}
	e9 = -1
ai:
	bJ = e9
	goto i
ae:
	bN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bN {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bN + 1
aj:
	bO = m.G1
	bP = m.Env.PyImport_AddModuleRef(m, bO+19590)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[170]))) = bP
	if bP == 0 {
		c = aw
		d = 1
		goto a
	}
	bQ = m.G1
	bR = m.Env.PyImport_AddModuleRef(m, bQ+63221)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[171]))) = bR
	if bR == 0 {
		c = aw
		d = 1
		goto a
	}
	bS = 0
	ax = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[168])))
	fg = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[170])))
	fh = m.Env.PyObject_SetAttrString(m, ff, ax+95542, fg)
	a = m.M
	if !(bS <= fh) {
		c = bS
		d = 1
		goto a
	}
	fi = m.G7
	ay = *(*int32)(unsafe.Add(a, uint32(fi)))
	if ay&-65536 == 51314688 {
		goto ak
	}
	bT = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(ay) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(ay)>>(uint(bT)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = az + 18909
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = az + 54148
	bU = b + 64
	fj = m.Env.PyOS_snprintf(m, bU, int32(200), az+72410, b+bT)
	a = m.M
	bV = 1
	aA = 0
	fk = m.Env.PyErr_WarnEx(m, aA, bU, bV)
	a = m.M
	if fk < aA {
		c = aA
		d = bV
		goto a
	}
ak:
	bW = 0
	fl = m.G1
	bX = m.Env.PyTuple_New(m, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[172]))) = bX
	if bX == 0 {
		c = bW
		d = 1
		goto a
	}
	bY = 0
	bZ = m.G1
	b0 = m.Env.PyBytes_FromStringAndSize(m, bZ+124857, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[173]))) = b0
	if b0 == 0 {
		c = bY
		d = 1
		goto a
	}
	b1 = 0
	b2 = m.G1
	b3 = m.Env.PyUnicode_FromStringAndSize(m, b2+124857, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[174]))) = b3
	if b3 == 0 {
		c = b1
		d = 1
		goto a
	}
	aB = 0
	f = m.Env.PyBytes_FromStringAndSize(m, aB, int32(2587))
	a = m.M
	if f == aB {
		c = aB
		d = 1
		goto a
	}
	C = f + 16
	b4 = 0
	b5 = b4
	aC = b4
al:
	fm = m.G1
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(fm+299584+aC))))
	q = b5
	Z = fn | 65280
	k = aC + 1
am:
	if Z&1 == 0 {
		goto an
	}
	fo = m.G1
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(fo+299584+k))))
	*(*uint8)(unsafe.Add(a, uint32(C+q))) = uint8(fp)
	b6 = 1
	ab = q + b6
	ac = k + b6
ao:
	if 2587 <= uint32(ab) {
		goto ap
	}
	if Z&512 == 0 {
		b5 = ab
		aC = ac
		goto al
	}
	q = ab
	Z = int32(uint32(Z) >> 1)
	k = ac
	goto am
ap:
	if ac != 1779 {
		goto aq
	}
	aH = 0
	aI = aH
	ad = aH
	aJ = aH
ar:
	ft = m.G1
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(ft+298960+ad))))
	ca = fu & 63
	cb = 0
	ae = m.Env.PyUnicode_DecodeUTF8(m, C+aI, ca, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	if ae == cb {
		af = ae
		goto j
	}
	if uint32(aJ) < 22 {
		af = ae
		goto j
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	af = fv
j:
	if af != 0 {
		goto as
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cc {
		goto k
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cd
	if cd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	c = 0
	d = 1
	goto a
an:
	b7 = k + 2
	fq = m.G1
	b8 = fq + 299584 + k
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(b8))))
	aD = b9 & 255
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b8+1))))
	if b9 <= -1 {
		goto at
	}
	aE = b7
	aa = D
	aF = aD
l:
	aG = aa + 3
	if aG == 0 {
		goto au
	}
	base.MemoryCopy(m, C+q, C+(q-(aF+aa))+-3, aG)
au:
	ab = aG + q
	ac = aE
	goto ao
at:
	if !(base.I32_extend8_s(D) < 0) {
		aE = b7
		aa = D & 31
		aF = D<<2&384 + aD
		goto l
	}
	fr = m.G1
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(fr+299584+k+2))))
	aE = k + 3
	aa = fs
	aF = D<<7&16256 + aD
	goto l
aq:
	kI = m.G1
	kJ = m.G6
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	m.Env.PyErr_SetString(m, kK, kI+71391)
	a = m.M
	bG = 0
	bH = 1
	eW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eW {
		c = bG
		d = bH
		goto a
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eX
	if eX != 0 {
		c = bG
		d = bH
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = bG
	d = bH
	goto a
av:
	aK = ce
	ag = -60
aw:
	cg = m.G1
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(cg+299520+ag+60))))
	ch = fx & 511
	ci = m.Env.PyBytes_FromStringAndSize(m, C+aK, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg+976580+ag+768))) = ci
	if ci != 0 {
		goto ax
	}
	aL = 0
	aM = 1
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cj {
		c = aL
		d = aM
		goto a
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ck
	if ck != 0 {
		c = aL
		d = aM
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = aL
	d = aM
	goto a
as:
	fw = m.G1
	*(*int32)(unsafe.Add(a, uint32(fw+976580+ad+160))) = af
	ce = aI + ca
	cf = aJ + 1
	if cf != 137 {
		aI = ce
		ad = ad + 4
		aJ = cf
		goto ar
	}
	goto av
ay:
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cm {
		goto m
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cn
	if cn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aN = 160
az:
	r = 0
	s = 1
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy+976580+aN)))
	fA = m.Env.PyObject_Hash(m, fz)
	a = m.M
	if fA == -1 {
		c = r
		d = s
		goto a
	}
	co = aN + 4
	if co != 768 {
		aN = co
		goto az
	}
	fB = m.G1
	cp = m.Env.PyLong_FromLongLong(m, int64(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[175]))) = cp
	if cp == 0 {
		c = r
		d = s
		goto a
	}
	fC = m.G1
	cq = m.Env.PyLong_FromLongLong(m, int64(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[176]))) = cq
	if cq == 0 {
		c = r
		d = s
		goto a
	}
	fD = m.G1
	cr = m.Env.PyLong_FromLongLong(m, int64(1048576))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[177]))) = cr
	if cr == 0 {
		c = r
		d = s
		goto a
	}
	fE = m.G1
	cs = m.Env.PyLong_FromLongLong(m, int64(134217728))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[178]))) = cs
	if cs == 0 {
		c = r
		d = s
		goto a
	}
	fF = m.G1
	ct = m.Env.PyLong_FromLongLong(m, int64(4294967296))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[179]))) = ct
	if ct == 0 {
		c = r
		d = s
		goto a
	}
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG != 0 {
		goto b
	}
	fH = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = fH
	cu = 1
	E = m.Env.PyTuple_Pack(m, cu, b)
	a = m.M
	if E == 0 {
		goto aA
	}
	cv = m.G1
	cw = Fn3766(m, 0, cv+820944, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[180]))) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cx {
		cz = cw
		goto aB
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cy
	if cy != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aC:
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[180])))
	cz = fJ
aB:
	if cz != 0 {
		goto aD
	}
aA:
	fK = m.Env.PyErr_Occurred(m)
	a = m.M
	if fK != 0 {
		p = cu
		goto d
	}
aD:
	fL = m.Env.PyErr_Occurred(m)
	a = m.M
	if fL != 0 {
		goto b
	}
	aO = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[180])))
	cA = Fn3766(m, fM, aO+821032, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[181]))) = cA
	if cA != 0 {
		goto aE
	}
	fN = m.Env.PyErr_Occurred(m)
	a = m.M
	if fN != 0 {
		goto b
	}
aE:
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[182])))
	if fP == 0 {
		goto aF
	}
	aP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[168])))
	fR = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[183])))
	fS = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[184])))
	fT = m.Env.PyObject_SetAttr(m, fQ, fR, fS)
	a = m.M
	if fT < 0 {
		goto b
	}
aF:
	aQ = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aQ == 0 {
		goto b
	}
	fU = m.G1
	fV = m.Env.PyDict_GetItemString(m, aQ, fU+18909)
	a = m.M
	if fV != 0 {
		goto aG
	}
	cB = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[168])))
	fX = m.Env.PyDict_SetItemString(m, aQ, cB+18909, fW)
	a = m.M
	if fX < 0 {
		goto b
	}
aG:
	fY = Fn3767(m)
	a = m.M
	if fY < 0 {
		goto b
	}
	fZ = Fn3768(m)
	a = m.M
	if fZ < 0 {
		goto b
	}
	f0 = Fn3769(m)
	a = m.M
	if f0 < 0 {
		goto b
	}
	f1 = Fn3770(m)
	a = m.M
	if f1 < 0 {
		goto b
	}
	f2 = Fn3771(m)
	a = m.M
	if f2 < 0 {
		goto b
	}
	cC = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f3
	cD = 1
	f4 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[186])))
	t = Fn3772(m, f4, b+64, cD)
	a = m.M
	if t != 0 {
		goto aH
	}
	c = cD
	d = 5
	goto a
ax:
	cl = ag + 4
	if cl != 0 {
		aK = aK + ch
		ag = cl
		goto aw
	}
	goto ay
d:
	c = 1
	d = p
	goto a
b:
	p = 1
	goto d
aH:
	f5 = Fn3773(m, t)
	a = m.M
	if !(0 <= f5) {
		x = t
		y = 1
		z = 5
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cE {
		goto n
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cF
	if cF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cG
	aR = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[189])))
	l = Fn3772(m, f8, b+64, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	cH = 6
	if l == cG {
		p = cH
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	cI = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[188])))
	ga = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[187])))
	aS = ga
	cJ = 1
aI:
	u = Fn3774(m, l, aS)
	a = m.M
	if u == 0 {
		goto o
	}
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[169])))
	gd = m.Env.PyDict_SetItem(m, gc, aS, u)
	a = m.M
	if gd < 0 {
		goto o
	}
	cK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cK {
		goto p
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cL
	if cL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	if cJ&1 != 0 {
		aS = f9
		cJ = 0
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	cM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cM {
		goto q
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cN
	if cN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[190])))
	cO = 0
	n = Fn3772(m, gf, cO, cO)
	a = m.M
	if n != 0 {
		goto aJ
	}
	A = 1
	B = 7
	goto e
r:
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[191])))
	h = Fn3781(m, ia)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	ap = 54
	if h == 0 {
		c = e
		d = ap
		goto a
	}
	ib = m.G18
	if h == ib {
		goto s
	}
	ic = m.G17
	if h == ic {
		goto s
	}
	id = m.G5
	if h != id {
		goto aK
	}
s:
	ie = m.G18
	aq = h
	dt = base.B2i32(h != ie)
aL:
	du = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < du {
		goto t
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dv
	if dv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if dt != 0 {
		goto u
	}
	ih = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[191])))
	a7 = Fn3781(m, ii)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a7
	if a7 == 0 {
		c = e
		d = ap
		goto a
	}
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[192])))
	dw = m.Env.PyObject_HasAttrWithError(m, a7, ik)
	a = m.M
	if dw == -1 {
		c = e
		d = ap
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dx = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dx {
		goto v
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = dy
	if dy != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
v:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dz
	if dw == dz {
		goto u
	}
	L = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[192])))
	im = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[193])))
	in = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[169])))
	io = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[194])))
	a9 = Fn3780(m, L+820752, il, im, in, io)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a9
	dA = 55
	if a9 == 0 {
		c = e
		d = dA
		goto a
	}
	ip = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a9)
	a = m.M
	dB = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[169])))
	ir = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[192])))
	is = *(*int32)(unsafe.Add(a, uint32(b)+40))
	it = m.Env.PyDict_SetItem(m, iq, ir, is)
	a = m.M
	if it < 0 {
		c = e
		d = dA
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dC = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dC {
		goto w
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dD
	if dD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
aM:
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[190])))
	bb = Fn3781(m, iz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bb
	dF = 65
	if bb == 0 {
		c = e
		d = dF
		goto a
	}
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[195])))
	dG = m.Env.PyObject_HasAttrWithError(m, bb, iB)
	a = m.M
	if dG == -1 {
		c = e
		d = dF
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dH = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dH {
		goto x
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dI
	if dI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
x:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dJ
	if dG == dJ {
		goto aN
	}
	N = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[196])))
	iD = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[193])))
	iE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[169])))
	iF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[197])))
	bd = Fn3780(m, N+820768, iC, iD, iE, iF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bd
	dK = 66
	if bd == 0 {
		c = e
		d = dK
		goto a
	}
	iG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	dL = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[169])))
	iI = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[196])))
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	iK = m.Env.PyDict_SetItem(m, iH, iI, iJ)
	a = m.M
	if iK < 0 {
		c = e
		d = dK
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dM = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dM {
		goto y
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = dN
	if dN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
aO:
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[190])))
	bf = Fn3781(m, iQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bf
	dP = 86
	if bf == 0 {
		c = e
		d = dP
		goto a
	}
	iR = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[198])))
	dQ = m.Env.PyObject_HasAttrWithError(m, bf, iS)
	a = m.M
	if dQ == -1 {
		c = e
		d = dP
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dR = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dR {
		goto z
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = dS
	if dS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
z:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dT
	if dQ == dT {
		goto aP
	}
	O = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[199])))
	iU = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[193])))
	iV = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[169])))
	iW = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[200])))
	bh = Fn3780(m, O+820784, iT, iU, iV, iW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bh
	dU = 87
	if bh == 0 {
		c = e
		d = dU
		goto a
	}
	iX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bh)
	a = m.M
	dV = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[169])))
	iZ = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[199])))
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	i1 = m.Env.PyDict_SetItem(m, iY, iZ, i0)
	a = m.M
	if i1 < 0 {
		c = e
		d = dU
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dW = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < dW {
		goto A
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = dX
	if dX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
aQ:
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[201])))
	i = Fn3781(m, i7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	ar = 103
	if i == 0 {
		c = e
		d = ar
		goto a
	}
	i8 = m.G18
	if i == i8 {
		goto B
	}
	i9 = m.G17
	if i == i9 {
		goto B
	}
	ja = m.G5
	if i != ja {
		goto aR
	}
B:
	jb = m.G18
	as = i
	d0 = base.B2i32(i != jb)
aS:
	d1 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d1 {
		goto C
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = d2
	if d2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if d0 != 0 {
		goto D
	}
	jd = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[201])))
	bj = Fn3781(m, je)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bj
	if bj == 0 {
		c = e
		d = ar
		goto a
	}
	jf = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[202])))
	d3 = m.Env.PyObject_HasAttrWithError(m, bj, jg)
	a = m.M
	if d3 == -1 {
		c = e
		d = ar
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d4 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < d4 {
		goto E
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = d5
	if d5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
E:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d6
	if d3 == d6 {
		goto D
	}
	P = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[203])))
	ji = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[193])))
	jj = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[169])))
	jk = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[204])))
	bl = Fn3780(m, P+820800, jh, ji, jj, jk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bl
	d7 = 104
	if bl == 0 {
		c = e
		d = d7
		goto a
	}
	jl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bl)
	a = m.M
	d8 = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[169])))
	jn = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[203])))
	jo = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jp = m.Env.PyDict_SetItem(m, jm, jn, jo)
	a = m.M
	if jp < 0 {
		c = e
		d = d7
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d9 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < d9 {
		goto F
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ea
	if ea != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
aT:
	Q = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[205])))
	jv = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[193])))
	jw = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[169])))
	jx = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[206])))
	bn = Fn3780(m, Q+820816, ju, jv, jw, jx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bn
	ec = 113
	if bn == 0 {
		c = e
		d = ec
		goto a
	}
	jy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bn)
	a = m.M
	ed = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[169])))
	jA = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[205])))
	jB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jC = m.Env.PyDict_SetItem(m, jz, jA, jB)
	a = m.M
	if jC < 0 {
		c = e
		d = ec
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ee = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ee {
		goto G
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ef
	if ef != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
G:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eg
	R = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[207])))
	jE = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[193])))
	jF = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[169])))
	jG = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[208])))
	bp = Fn3780(m, R+820832, jD, jE, jF, jG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bp
	eh = 168
	if bp == eg {
		c = e
		d = eh
		goto a
	}
	jH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bp)
	a = m.M
	ei = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[169])))
	jJ = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[207])))
	jK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jL = m.Env.PyDict_SetItem(m, jI, jJ, jK)
	a = m.M
	if jL < 0 {
		c = e
		d = eh
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ej = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ej {
		goto H
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = ek
	if ek != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
H:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = el
	S = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[209])))
	jN = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[193])))
	jO = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[169])))
	jP = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[210])))
	br = Fn3780(m, S+820848, jM, jN, jO, jP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = br
	em = 179
	if br == el {
		c = e
		d = em
		goto a
	}
	jQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, br)
	a = m.M
	en = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[169])))
	jS = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[209])))
	jT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jU = m.Env.PyDict_SetItem(m, jR, jS, jT)
	a = m.M
	if jU < 0 {
		c = e
		d = em
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eo = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < eo {
		goto I
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ep
	if ep != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
I:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eq
	T = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[211])))
	jW = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[193])))
	jX = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[169])))
	jY = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[212])))
	bt = Fn3780(m, T+820864, jV, jW, jX, jY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bt
	er = 190
	if bt == eq {
		c = e
		d = er
		goto a
	}
	jZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bt)
	a = m.M
	es = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[169])))
	j1 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[211])))
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j3 = m.Env.PyDict_SetItem(m, j0, j1, j2)
	a = m.M
	if j3 < 0 {
		c = e
		d = er
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	et = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < et {
		goto J
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = eu
	if eu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
J:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ev
	U = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[213])))
	j5 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[193])))
	j6 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[169])))
	j7 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[214])))
	bv = Fn3780(m, U+820880, j4, j5, j6, j7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bv
	ew = 201
	if bv == ev {
		c = e
		d = ew
		goto a
	}
	j8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bv)
	a = m.M
	j9 = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bw = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(ex)+64)) = bw
	ey = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ey {
		ez = ex
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ey + 1
	ka = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ez = ka
aU:
	eA = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[169])))
	kc = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[213])))
	kd = m.Env.PyDict_SetItem(m, kb, kc, ez)
	a = m.M
	if kd < 0 {
		c = e
		d = ew
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eB = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < eB {
		goto K
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = eC
	if eC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
K:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eD
	V = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[216])))
	kf = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[193])))
	kg = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[169])))
	kh = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[217])))
	by = Fn3780(m, V+820896, ke, kf, kg, kh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = by
	eE = 250
	if by == eD {
		c = e
		d = eE
		goto a
	}
	ki = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, by)
	a = m.M
	eF = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[169])))
	kk = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[216])))
	kl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	km = m.Env.PyDict_SetItem(m, kj, kk, kl)
	a = m.M
	if km < 0 {
		c = e
		d = eE
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eG = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < eG {
		goto L
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = eH
	if eH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
L:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eI
	W = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[218])))
	ko = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[193])))
	kp = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[169])))
	kq = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[219])))
	bA = Fn3780(m, W+820912, kn, ko, kp, kq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bA
	eJ = 264
	if bA == eI {
		c = e
		d = eJ
		goto a
	}
	kr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bA)
	a = m.M
	eK = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[169])))
	kt = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[218])))
	ku = *(*int32)(unsafe.Add(a, uint32(b)+40))
	kv = m.Env.PyDict_SetItem(m, ks, kt, ku)
	a = m.M
	if kv < 0 {
		c = e
		d = eJ
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eL = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < eL {
		goto M
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = eM
	if eM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
M:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eN
	X = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[220])))
	kx = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[193])))
	ky = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[169])))
	kz = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[221])))
	bC = Fn3780(m, X+820928, kw, kx, ky, kz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bC
	eO = 284
	if bC == eN {
		c = e
		d = eO
		goto a
	}
	kA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
	a = m.M
	eP = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[169])))
	kC = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[220])))
	kD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	kE = m.Env.PyDict_SetItem(m, kB, kC, kD)
	a = m.M
	if kE < 0 {
		c = e
		d = eO
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eQ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < eQ {
		goto N
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = eR
	if eR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
N:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eS
	bE = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bE
	if bE == eS {
		goto b
	}
	eT = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[169])))
	kG = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[222])))
	kH = m.Env.PyDict_SetItem(m, kF, kG, bE)
	a = m.M
	if kH < 0 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eU = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eU {
		goto c
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = eV
	if eV != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	p = cH
	goto d
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	cP = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[169])))
	gh = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[190])))
	gi = m.Env.PyDict_SetItem(m, gg, gh, n)
	a = m.M
	if !(0 <= gi) {
		x = n
		y = 1
		z = 7
		goto f
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cQ {
		goto O
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cR
	if cR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[223])))
	cS = 0
	o = Fn3772(m, gk, cS, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	if o == 0 {
		A = 1
		B = 8
		goto e
	}
	cT = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[169])))
	gm = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[223])))
	gn = m.Env.PyDict_SetItem(m, gl, gm, o)
	a = m.M
	if !(0 <= gn) {
		x = o
		y = 1
		z = 8
		goto f
	}
	cU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cU {
		goto P
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cV
	if cV != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn3775(m, F, b+60, b+48, b+44)
	a = m.M
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[224])))
	aT = 0
	v = Fn3772(m, gq, aT, aT)
	a = m.M
	if v == aT {
		goto Q
	}
	cW = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[169])))
	gs = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[224])))
	gt = m.Env.PyDict_SetItem(m, gr, gs, v)
	a = m.M
	if gt < 0 {
		goto Q
	}
	cX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cX {
		goto R
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cY
	if cY != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	gu = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3764(m, gu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	gv = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn3764(m, gv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	gw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3764(m, gw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah
aV:
	G = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn3775(m, G, b+44, b+48, b+60)
	a = m.M
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[191])))
	aV = 0
	aW = Fn3772(m, gO, aV, aV)
	a = m.M
	if aW == aV {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aW
	c1 = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[169])))
	gQ = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[191])))
	gR = m.Env.PyDict_SetItem(m, gP, gQ, aW)
	a = m.M
	if gR < 0 {
		goto S
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c2 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < c2 {
		goto T
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = c3
	if c3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
T:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aj
	gS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3764(m, gS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj
	gT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn3764(m, gT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	gU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3764(m, gU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
aW:
	I = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn3775(m, I, b+60, b+48, b+44)
	a = m.M
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[201])))
	aY = 0
	w = Fn3772(m, hd, aY, aY)
	a = m.M
	if w == aY {
		goto U
	}
	c6 = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[169])))
	hf = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[201])))
	hg = m.Env.PyDict_SetItem(m, he, hf, w)
	a = m.M
	if hg < 0 {
		goto U
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c7 {
		goto V
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c8
	if c8 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
V:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	hh = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3764(m, hh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	hi = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn3764(m, hi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	hj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3764(m, hj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al
aX:
	J = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[225])))
	hD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[193])))
	hE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[169])))
	hF = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[226])))
	a1 = Fn3780(m, J+820720, hC, hD, hE, hF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a1
	e = 1
	da = 23
	if a1 == 0 {
		c = e
		d = da
		goto a
	}
	hG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	db = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[169])))
	hI = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[225])))
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	hK = m.Env.PyDict_SetItem(m, hH, hI, hJ)
	a = m.M
	if hK < 0 {
		c = e
		d = da
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dc = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dc {
		goto W
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = dd
	if dd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
W:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = de
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[224])))
	g = Fn3781(m, hM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	an = 42
	if g == de {
		c = e
		d = an
		goto a
	}
	hN = m.G18
	if g == hN {
		goto X
	}
	hO = m.G17
	if g == hO {
		goto X
	}
	hP = m.G5
	if g != hP {
		goto aY
	}
X:
	hQ = m.G18
	ao = g
	dg = base.B2i32(g != hQ)
aZ:
	dh = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dh {
		goto Y
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = di
	if di != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if dg != 0 {
		goto Z
	}
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[224])))
	a3 = Fn3781(m, hT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a3
	if a3 == 0 {
		c = e
		d = an
		goto a
	}
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[227])))
	dj = m.Env.PyObject_HasAttrWithError(m, a3, hV)
	a = m.M
	if dj == -1 {
		c = e
		d = an
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dk = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dk {
		goto aa
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = dl
	if dl != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aa:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dm
	if dj == dm {
		goto Z
	}
	K = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[228])))
	hX = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[193])))
	hY = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[169])))
	hZ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[229])))
	a5 = Fn3780(m, K+820736, hW, hX, hY, hZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a5
	dn = 43
	if a5 == 0 {
		c = e
		d = dn
		goto a
	}
	h0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	do = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[169])))
	h2 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[228])))
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	h4 = m.Env.PyDict_SetItem(m, h1, h2, h3)
	a = m.M
	if h4 < 0 {
		c = e
		d = dn
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dp = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dp {
		goto ab
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dq
	if dq != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto r
Q:
	Fn3764(m, v)
	a = m.M
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aU
	Fn3764(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU
	gx = m.G3
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = Fn3776(m, F, gy)
	a = m.M
	if gz != 0 {
		goto a0
	}
	cZ = 10
a1:
	gE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3779(m, F, gE, gF, gG)
	a = m.M
	p = cZ
	goto d
a2:
	gH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3764(m, gH)
	a = m.M
	gI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3764(m, gI)
	a = m.M
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c0
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3764(m, gJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c0
	gK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3779(m, F, gK, gL, gM)
	a = m.M
	goto aV
a0:
	ai = m.G1
	Fn3777(m, ai+18909, 10, ai+1905)
	a = m.M
	Fn3778(m, F, b+56, b+52, b+40)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[169])))
	gB = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[224])))
	gC = m.G5
	gD = m.Env.PyDict_SetItem(m, gA, gB, gC)
	a = m.M
	if 0 <= gD {
		goto a2
	}
	cZ = 12
	goto a1
S:
	H = 0
	Fn3764(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	Fn3764(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	gV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3764(m, gV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	gW = m.G3
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = Fn3776(m, G, gX)
	a = m.M
	if gY != 0 {
		goto a3
	}
	c4 = 14
a4:
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3779(m, G, g3, g4, g5)
	a = m.M
	p = c4
	goto d
a5:
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3764(m, g6)
	a = m.M
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c5
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3764(m, g7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c5
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3764(m, g8)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ha = *(*int32)(unsafe.Add(a, uint32(b)+48))
	hb = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3779(m, G, g9, ha, hb)
	a = m.M
	goto aW
a3:
	ak = m.G1
	Fn3777(m, ak+18909, 14, ak+1905)
	a = m.M
	Fn3778(m, G, b+40, b+52, b+56)
	a = m.M
	gZ = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[169])))
	g0 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[191])))
	g1 = m.G5
	g2 = m.Env.PyDict_SetItem(m, gZ, g0, g1)
	a = m.M
	if 0 <= g2 {
		goto a5
	}
	c4 = 16
	goto a4
U:
	Fn3764(m, w)
	a = m.M
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aZ
	hk = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3764(m, hk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ
	hl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3764(m, hl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aZ
	hm = m.G3
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = Fn3776(m, I, hn)
	a = m.M
	if ho != 0 {
		goto a6
	}
	c9 = 18
a7:
	ht = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hu = *(*int32)(unsafe.Add(a, uint32(b)+48))
	hv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3779(m, I, ht, hu, hv)
	a = m.M
	p = c9
	goto d
a8:
	hw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3764(m, hw)
	a = m.M
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a0
	hx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3764(m, hx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a0
	hy = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3764(m, hy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a0
	hz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	hB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3779(m, I, hz, hA, hB)
	a = m.M
	goto aX
a6:
	am = m.G1
	Fn3777(m, am+18909, 18, am+1905)
	a = m.M
	Fn3778(m, I, b+56, b+52, b+40)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[169])))
	hq = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[201])))
	hr = m.G5
	hs = m.Env.PyDict_SetItem(m, hp, hq, hr)
	a = m.M
	if 0 <= hs {
		goto a8
	}
	c9 = 20
	goto a7
aY:
	df = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if df < 0 {
		c = e
		d = an
		goto a
	}
	hR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ao = hR
	dg = base.B2i32(df == 0)
	goto aZ
Z:
	dr = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[169])))
	h6 = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[228])))
	h7 = m.G5
	h8 = m.Env.PyDict_SetItem(m, h5, h6, h7)
	a = m.M
	if 0 <= h8 {
		goto r
	}
	c = e
	d = 51
	goto a
aK:
	ds = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if ds < 0 {
		c = e
		d = ap
		goto a
	}
	ig = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aq = ig
	dt = base.B2i32(ds == 0)
	goto aL
u:
	dE = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[169])))
	iv = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[192])))
	iw = m.G5
	ix = m.Env.PyDict_SetItem(m, iu, iv, iw)
	a = m.M
	if 0 <= ix {
		goto aM
	}
	c = e
	d = 62
	goto a
aN:
	dO = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[169])))
	iM = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[196])))
	iN = m.G5
	iO = m.Env.PyDict_SetItem(m, iL, iM, iN)
	a = m.M
	if 0 <= iO {
		goto aO
	}
	c = e
	d = 83
	goto a
aP:
	dY = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[169])))
	i3 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[199])))
	i4 = m.G5
	i5 = m.Env.PyDict_SetItem(m, i2, i3, i4)
	a = m.M
	if 0 <= i5 {
		goto aQ
	}
	c = e
	d = 100
	goto a
aR:
	dZ = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if dZ < 0 {
		c = e
		d = ar
		goto a
	}
	jc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	as = jc
	d0 = base.B2i32(dZ == 0)
	goto aS
D:
	eb = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[169])))
	jr = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[203])))
	js = m.G5
	jt = m.Env.PyDict_SetItem(m, jq, jr, js)
	a = m.M
	if 0 <= jt {
		goto aT
	}
	c = e
	d = 110
	goto a
af:
	kP = m.Env.PyErr_Occurred(m)
	a = m.M
	if kP != 0 {
		goto c
	}
	kQ = m.G1
	kR = m.G3
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	m.Env.PyErr_SetString(m, kS, kQ+18904)
	a = m.M
	goto c
ah:
	e9 = 0
	goto ai
}
func Fn7565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cU, gZ, b, g0, bR, bS, cV, g1, g2, Q, bi, g3, g4, g5, bj, cW int32
	var q, B, bT, g6, g7, an, bk, g8, g9, ha, cX, cY, cZ, hb, c, aC int32
	var c0, c1, c2, bU, hc, hd, C, c3, c4, he, c5, c6, c7, hf, hg, e int32
	var c8, bV, c9, da, db, hh, bW, aD, hi, dc, hj, aE, dd, hk, hl, hm int32
	var hn, bX, ho, de, df, hp, dg, hq, hr, hs, dh, R, di, bY, ht, hu int32
	var hv, dj, hw, dk, hx, g, bZ, d, hy, hz, hA, hB, hC, hD, dl, dm int32
	var dn, bl, do, aF, bm, hE, hF, hG, hH, dp, ao, dq, hI, ap, dr, ds int32
	var dt, b0, hJ, hK, aq, du, dv, hL, bn, dw, dx, hM, dy, aG, hN, b1 int32
	var S, hO, dz, b2, dA, b3, dB, hP, T, D, E, dC, hQ, hR, ar, as int32
	var dD, dE, b4, b5, dF, dG, J, U, bo, bp, o, dH, dI, dJ, dK, b6 int32
	var hS, dL, dM, dN, dO, dP, dQ, hT, aH, hU, b7, V, hV, dR, b8, bq int32
	var hW, dS, hX, b9, ca, W, K, hY, dT, hZ, h0, h1, h2, h3, cb, h4 int32
	var dU, cc, dV, h5, dW, cd, dX, h6, h7, ce, h8, cf, h9, dY, dZ, ia int32
	var d0, d1, ib, d2, ic, d3, id, ie, X, ig, L, br, d4, ih, f, d5 int32
	var d6, d7, d8, ii, ij, d9, ea, bs, eb, ik, ec, cg, ed, ee, aI, ef int32
	var il, im, in, io, ch, ci, eg, ip, iq, ir, bt, eh, cj, ei, ck, ej int32
	var ek, aJ, aK, el, em, is, p, en, eo, it, cl, Y, aL, iu, iv, iw int32
	var ep, eq, er, es, et, h, i, Z, cm, ix, iy, r, cn, iz, eu, iA int32
	var iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, bu, ev, co, ew, iL, cp int32
	var at, au, iM, iN, iO, ex, iP, iQ, cq, bv, iR, iS, iT, ey, av, ez int32
	var iU, cr, bw, iV, iW, iX, cs, eA, H, iY, bx, iZ, i0, i1, eB, N int32
	var eC, i2, i3, eD, i4, i5, ct, eE, eF, eG, eH, aM, eI, eJ, eK, eL int32
	var eM, i6, i7, aN, eN, eO, eP, cu, eQ, eR, eS, by, eT, eU, eV, eW int32
	var eX, eY, eZ, e0, e1, i8, i9, e2, aw, ax, bz, ay, e3, e4, ja, jb int32
	var jc, jd, je, jf, az, e5, jg, aO, F, cv, jh, e6, ji, jj, jk, jl int32
	var jm, jn, jo, jp, jq, jr, js, bA, I, jt, ju, e7, jv, jw, e8, e9 int32
	var fa, fb, fc, aP, fd, fe, ff, fg, jx, jy, cw, cx, fh, fi, fj, fk int32
	var fl, aQ, cy, fm, fn, fo, fp, fq, fr, fs, ft, fu, bB, bC, bD, jz int32
	var jA, jB, bE, fv, fw, fx, jC, jD, jE, cz, cA, jF, jG, jH, jI, cB int32
	var jJ, cC, fy, fz, cD, fA, fB, cE, fC, fD, fE, jK, jL, jM, jN, jO int32
	var jP, jQ, jR, fF, fG, fH, fI, fJ, cF, fK, fL, fM, jS, fN, jT, cG int32
	var fO, jU, jV, jW, fP, fQ, fR, fS, aa, ab, ac, ad, fT, fU, fV, fW int32
	var fX, bF, bG, bH, bI, bJ, bK, fY, aR, aS, aT, aU, aV, aW, aX, aY int32
	var fZ, bL, f0, f1, f2, f3, aZ, f4, f5, a0, a1, a2, cH, f6, f7, f8 int32
	var f9, ga, gb, cI, gc, gd, ge, gf, ae, a3, gg, jX, aA, cJ, gh, gi int32
	var cK, jY, jZ, aB, gj, gk, j0, bM, gl, gm, j1, a4, a5, a6, O, gn int32
	var gp, gq, gr, gs, af, gt, gu, G, s, t, u, j, v, w, k, l int32
	var x, n, y, z, A, bN, gv, gw, bO, gx, gy, gz, gA, bP, gB, gC int32
	var gD, gE, gF, gG, gH, gI, j2, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, gJ, gK, ag, P, ah, ai, aj int32
	var ak, al, am, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, bQ int32
	var gX, gY, bg, bh int32
	var j3 int64
	_, _, _, _, _ = g5, ha, in, ir, jW
	cU = 0
	gZ = m.G0
	b = gZ - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cU
	g0 = m.G1
	j3 = *(*int64)(unsafe.Add(a, uint32(g0)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j3
	if l3 == cU {
		goto R
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bR < 0 {
		goto c
	}
	if bR == 0 {
		goto R
	}
	switch l2 {
	case 0:
		goto S
	case 1:
		goto aP
	default:
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	bk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bk + 73519
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bk + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bk + 124857
	g8 = m.G15
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = m.Env.PyErr_Format(m, g9, bk+124398, b+48)
	a = m.M
c:
	gt = m.G1
	Fn7462(m, gt+73488, 81, gt+1676)
	a = m.M
	bg = 0
	bh = b
e:
	m.G0 = bh + 176
	return bg
f:
	if ah == 0 {
		goto m
	}
	gL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gL {
		goto m
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gM
	if gM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
m:
	if aj == 0 {
		goto n
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gN {
		goto n
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gO
	if gO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
n:
	if ai == 0 {
		goto o
	}
	gP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gP {
		goto o
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gQ
	if gQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
o:
	if am == 0 {
		goto p
	}
	gR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gR {
		goto p
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gS
	if gS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
p:
	if al == 0 {
		goto q
	}
	gT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gT {
		goto q
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gU
	if gU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
q:
	if ak == 0 {
		goto r
	}
	gV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gV {
		goto r
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gW
	if gW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
r:
	bQ = *(*int32)(unsafe.Add(a, uint32(P)+104))
	if bQ == 0 {
		bg = ag
		bh = P
		goto e
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gX {
		bg = ag
		bh = P
		goto e
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gY
	if gY != 0 {
		bg = ag
		bh = P
		goto e
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	bg = ag
	bh = P
	goto e
s:
	gJ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gJ {
		ag = a8
		P = a9
		ah = ba
		ai = bb
		aj = bc
		ak = bd
		al = be
		am = bf
		goto f
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gK
	if gK != 0 {
		ag = a8
		P = a9
		ah = ba
		ai = bb
		aj = bc
		ak = bd
		al = be
		am = bf
		goto f
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	ag = a8
	P = a9
	ah = ba
	ai = bb
	aj = bc
	ak = bd
	al = be
	am = bf
	goto f
T:
	if cL == 0 {
		ag = cM
		P = cN
		ah = cO
		ai = cP
		aj = cQ
		ak = cR
		al = cS
		am = cT
		goto f
	}
	a7 = cL
	a8 = cM
	a9 = cN
	ba = cO
	bb = cP
	bc = cQ
	bd = cR
	be = cS
	bf = cT
	goto s
a:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bN == 0 {
		goto t
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gv {
		goto t
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = gw
	if gw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
t:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bO == 0 {
		goto u
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gx {
		goto u
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gy
	if gy != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
u:
	if n == 0 {
		goto v
	}
	gz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gz {
		goto v
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gA
	if gA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bP == 0 {
		goto w
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gB {
		goto w
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gC
	if gC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
w:
	if j == 0 {
		goto x
	}
	gD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gD {
		goto x
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gE
	if gE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	if k == 0 {
		goto y
	}
	gF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gF {
		goto y
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gG
	if gG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	if l == 0 {
		goto z
	}
	gH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gH {
		goto z
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gI
	if gI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	j2 = m.G1
	Fn7462(m, j2+73488, v, w)
	a = m.M
	cL = s
	cM = 0
	cN = b
	cO = t
	cP = u
	cQ = x
	cR = y
	cS = z
	cT = A
	goto T
U:
	G = 0
	s = G
	t = G
	u = G
	j = B
	v = 99
	w = gu
	k = G
	l = G
	x = G
	n = G
	y = G
	z = G
	A = G
	goto a
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = an
	cZ = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[231])))
	c = Fn7456(m, an, hb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	if c != 0 {
		goto aS
	}
	gu = cZ + 1676
	goto U
aT:
	if Q == 0 {
		goto c
	}
	cX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cX {
		goto c
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cY
	if cY != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto c
A:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	bT = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[232])))
	an = Fn7455(m, g7, b+128, 1)
	a = m.M
	if an != 0 {
		goto aR
	}
	gu = bT + 1676
	goto U
R:
	if l2 != 1 {
		goto aQ
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	cW = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cW {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cW + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bj
	q = bj
	goto A
S:
	g1 = m.G1
	g2 = Fn7553(m, l3, l1+l2<<2, b+128, b+104, l2, bR, g1+73519)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if g2 < 0 {
		goto aT
	}
	if l2 != 0 {
		q = Q
		goto A
	}
	if Q != 0 {
		q = Q
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bi + 73519
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bi + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi + 124857
	g3 = m.G15
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_Format(m, g4, bi+124398, b+80)
	a = m.M
	goto c
aP:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)))
	cV = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cV {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cV + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bS
	goto S
aS:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
	if aC == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	c0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c0 {
		goto V
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c1
	if c1 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = q
	c2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c2 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = c2 + 1
aW:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bU
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = q
	C = m.Env.PyObject_VectorcallMethod(m, hd, b+128, int32(-2147483647), bU)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c3 {
		goto W
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c4
	if c4 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	he = m.G1
	if C != 0 {
		goto aX
	}
	c5 = 0
	gn = bU
	gp = 101
	gq = he + 1676
	gr = c5
	gs = c5
aY:
	af = 0
	s = c
	t = af
	u = af
	j = gn
	v = gp
	w = gq
	k = gr
	l = gs
	x = af
	n = af
	y = af
	z = af
	A = af
	goto a
aX:
	c6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c6 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = c6 + 1
aZ:
	c7 = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = C
	e = m.Env.PyObject_VectorcallMethod(m, hg, b+128, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
	c8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if c8 < 1073741824 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
C:
	hh = m.G1
	if e != 0 {
		goto a1
	}
	bW = 0
	gn = bW
	gp = 101
	gq = hh + 1676
	gr = bW
	gs = bW
	goto aY
a0:
	bV = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bV
	if bV == 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	da = bV
a3:
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = db
	if db != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto C
a2:
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c9 {
		goto C
	}
	da = c9
	goto a3
a1:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aD
	hi = m.G1
	dc = m.Env.PyObject_Size(m, e)
	a = m.M
	if dc != -1 {
		goto a4
	}
	a4 = aD
	a5 = 102
	a6 = hi + 1676
g:
	O = 0
	s = c
	t = e
	u = O
	j = a4
	v = a5
	w = a6
	k = O
	l = O
	x = O
	n = O
	y = O
	z = O
	A = O
	goto a
a4:
	if dc < 3 {
		goto a5
	}
	hj = m.G1
	aE = m.Env.PyObject_Repr(m, q)
	a = m.M
	if aE != 0 {
		goto a6
	}
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dd
	hk = m.G1
	de = dd
	df = hk + 1676
a7:
	a4 = de
	a5 = 103
	a6 = df
	goto g
X:
	gg = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[236])))
	aA = m.Env.PyUnicode_Concat(m, jX, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aA
	cJ = 103
	if aA != 0 {
		goto a8
	}
	a4 = aD
	a5 = cJ
	a6 = gg + 1676
	goto g
a5:
	hp = m.G5
	dg = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < dg {
		goto a9
	}
	hq = m.G5
	*(*int32)(unsafe.Add(a, uint32(hq))) = dg + 1
a9:
	hr = m.Env.PyObject_Size(m, e)
	a = m.M
	hs = m.G1
	dh = m.G5
	R = 0
	switch hr + 1 {
	case 0:
		s = c
		t = e
		u = R
		j = aD
		v = 105
		w = hs + 1676
		k = R
		l = R
		x = dh
		n = R
		y = R
		z = R
		A = R
		goto a
	default:
		g = dh
	case 3:
		goto ba
	}
bb:
	bZ = 0
	d = Fn7567(m, e, bZ, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	hy = m.G1
	if d != 0 {
		goto bc
	}
	gc = bZ
	gd = 107
	ge = hy + 1676
	gf = g
bd:
	ae = 0
	s = c
	t = e
	u = ae
	j = gc
	v = gd
	w = ge
	k = ae
	l = ae
	x = gf
	n = ae
	y = ae
	z = ae
	A = ae
	goto a
a6:
	hl = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[237])))
	hm = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	hn = m.G27
	if hm == hn {
		*(*int32)(unsafe.Add(a, uint32(b)+168)) = aE
		a3 = aE
		goto X
	}
	bX = Fn7566(m, aE, hl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bX
	ho = m.G1
	if bX != 0 {
		a3 = bX
		goto X
	}
	de = aD
	df = ho + 1676
	goto a7
ba:
	di = 0
	bY = Fn7567(m, e, 1, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bY
	ht = m.G1
	hu = m.G5
	if bY == 0 {
		gc = di
		gd = 106
		ge = ht + 1676
		gf = hu
		goto bd
	}
	hv = m.G5
	dj = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < dj {
		goto Y
	}
	hw = m.G5
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(hw))) = dk
	if dk != 0 {
		goto Y
	}
	hx = m.G5
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
Y:
	g = bY
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	hz = m.G18
	if d == hz {
		goto Z
	}
	hA = m.G17
	if d == hA {
		goto Z
	}
	hB = m.G5
	if d != hB {
		goto be
	}
Z:
	hC = m.G18
	dn = base.B2i32(d == hC)
bf:
	if dn != 0 {
		goto bg
	}
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bl
	do = m.G1
	aF = 109
	bm = m.Env.PyObject_Repr(m, q)
	a = m.M
	if bm != 0 {
		goto bh
	}
	a0 = bl
	a1 = aF
	a2 = do + 1676
h:
	cH = 0
	f6 = a0
	f7 = a1
	f8 = a2
	f9 = cH
	ga = cH
	gb = cH
bi:
	cI = 0
	s = c
	t = e
	u = d
	j = f6
	v = f7
	w = f8
	k = f9
	l = ga
	x = g
	n = gb
	y = cI
	z = cI
	A = cI
	goto a
be:
	hD = m.G1
	dl = 0
	dm = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if dl <= dm {
		dn = dm
		goto bf
	}
	a0 = dl
	a1 = 108
	a2 = hD + 1676
	goto h
bg:
	if e != 0 {
		goto bj
	}
	dy = 101
bk:
	aG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hN = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	b1 = hN
bl:
	S = *(*int32)(unsafe.Add(a, uint32(b1)))
	if S == 0 {
		goto bm
	}
	hO = m.G5
	if S != hO {
		goto bn
	}
bm:
	dz = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if dz != 0 {
		b1 = dz
		goto bl
	}
	b2 = 0
	T = b2
	D = b2
	E = b2
bo:
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dC {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dC + 1
bp:
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hR = m.G12
	if hQ == hR {
		goto bq
	}
	J = 0
	U = c
	bo = -2147483647
	bp = b + 132
D:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = J
	o = Fn7459(m, U, bp, bo)
	a = m.M
	if J == 0 {
		goto E
	}
	dH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dH {
		goto E
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dI
	if dI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dJ {
		goto aa
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dK
	if dK != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aa:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b6
	hS = m.G1
	if o == b6 {
		goto br
	}
	if D == 0 {
		goto F
	}
	dL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dL {
		goto F
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dM
	if dM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	if T == 0 {
		goto G
	}
	dN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dN {
		goto G
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dO
	if dO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
G:
	if E == 0 {
		goto H
	}
	dP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dP {
		goto H
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dQ
	if dQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	hT = m.G5
	if g == hT {
		goto bs
	}
	aH = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hU = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	b7 = hU
bt:
	V = *(*int32)(unsafe.Add(a, uint32(b7)))
	if V == 0 {
		goto bu
	}
	hV = m.G5
	if V != hV {
		goto bv
	}
bu:
	dR = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if dR != 0 {
		b7 = dR
		goto bt
	}
	b8 = 0
	cp = b8
	at = b8
	au = b8
bw:
	iM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(iM)+87)))
	if iN&16 == 0 {
		goto ab
	}
	iO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(iO)+72))
	if ex == 0 {
		goto ab
	}
	iP = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, o, g)
	a = m.M
	cq = iP
bx:
	if cq != 0 {
		goto by
	}
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bv
	iR = m.G4
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = Fn7562(m, aH, iS)
	a = m.M
	if iT != 0 {
		goto bz
	}
	e5 = 126
bA:
	Fn7564(m, aH, au, cp, at)
	a = m.M
	jg = m.G1
	aO = 0
	s = c
	t = e
	u = d
	j = bv
	v = e5
	w = jg + 1676
	k = aO
	l = aO
	x = g
	n = aO
	y = aO
	z = aO
	A = o
	goto a
bh:
	hE = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[237])))
	hF = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	hG = m.G27
	if hF == hG {
		ao = bm
		goto ac
	}
	hH = m.G1
	dp = Fn7566(m, bm, hE)
	a = m.M
	if dp != 0 {
		ao = dp
		goto ac
	}
	a0 = bl
	a1 = aF
	a2 = hH + 1676
	goto h
ac:
	dq = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[238])))
	ap = m.Env.PyUnicode_Concat(m, hI, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ap
	if ap == 0 {
		dr = 0
		f6 = bl
		f7 = aF
		f8 = dq + 1676
		f9 = dr
		ga = dr
		gb = ao
		goto bi
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ds {
		goto ad
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dt
	if dt != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ad:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ap
	hJ = m.G3
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	aq = Fn7459(m, hK, b+132, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aq
	du = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < du {
		goto ae
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dv
	if dv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	hL = m.G1
	if aq == 0 {
		a0 = b0
		a1 = aF
		a2 = hL + 1676
		goto h
	}
	bn = 0
	Fn7495(m, aq, bn, bn, bn)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dw {
		goto af
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dx
	if dx != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	hM = m.G1
	a0 = bn
	a1 = aF
	a2 = hM + 1676
	goto h
bj:
	dy = 0
	goto bk
bn:
	dA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dA {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = dA + 1
bB:
	b3 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < dB {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = dB + 1
bC:
	hP = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	T = S
	D = b3
	E = hP
	goto bo
bq:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dD {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dD + 1
bD:
	dE = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dE {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dE + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = as
	b4 = 2
	b5 = b + 128
	dF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dF {
		J = ar
		U = as
		bo = b4
		bp = b5
		goto D
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dG
	if dG != 0 {
		J = ar
		U = as
		bo = b4
		bp = b5
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	J = ar
	U = as
	bo = b4
	bp = b5
	goto D
ag:
	fZ = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	bL = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = T
	if bL == 0 {
		goto I
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < f0 {
		goto I
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = f1
	if f1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
I:
	if D == 0 {
		goto J
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < f2 {
		goto J
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = f3
	if f3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	aZ = 0
	if E == aZ {
		s = c
		t = e
		u = d
		j = aR
		v = aS
		w = aT
		k = aU
		l = aV
		x = g
		n = aW
		y = aX
		z = aY
		A = aZ
		goto a
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < f4 {
		s = c
		t = e
		u = d
		j = aR
		v = aS
		w = aT
		k = aU
		l = aV
		x = g
		n = aW
		y = aX
		z = aY
		A = aZ
		goto a
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = f5
	if f5 != 0 {
		s = c
		t = e
		u = d
		j = aR
		v = aS
		w = aT
		k = aU
		l = aV
		x = g
		n = aW
		y = aX
		z = aY
		A = aZ
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	s = c
	t = e
	u = d
	j = aR
	v = aS
	w = aT
	k = aU
	l = aV
	x = g
	n = aW
	y = aX
	z = aY
	A = aZ
	goto a
i:
	fY = 0
	aR = bF
	aS = bG
	aT = bH
	aU = bI
	aV = bJ
	aW = bK
	aX = fY
	aY = fY
	goto ag
ah:
	bF = fT
	bG = fU
	bH = fV
	bI = fW
	bJ = fX
	bK = 0
	goto i
b:
	fT = aa
	fU = ab
	fV = ac
	fW = ad
	fX = 0
	goto ah
ai:
	aa = bq
	ab = 112
	ac = fS
	ad = 0
	goto b
aj:
	fR = 0
	fT = bq
	fU = b9
	fV = ca
	fW = fR
	fX = fR
	goto ah
ak:
	fL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fL {
		goto al
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fM
	if fM != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
al:
	jS = m.G1
	fN = 0
	jT = Fn7570(m)
	a = m.M
	if jT == fN {
		goto bF
	}
	fP = jS + 1676
bG:
	fQ = 0
	bF = fN
	bG = L
	bH = fP
	bI = fQ
	bJ = fQ
	bK = Y
	goto i
am:
	cF = 0
	aR = fF
	aS = fG
	aT = fH
	aU = cF
	aV = cF
	aW = cF
	aX = fI
	aY = fJ
	goto ag
bH:
	jO = *(*int32)(unsafe.Add(a, uint32(b)+160))
	jP = *(*int32)(unsafe.Add(a, uint32(b)+156))
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn7564(m, Z, jO, jP, jQ)
	a = m.M
	jR = m.G1
	fF = 0
	fG = 119
	fH = jR + 1676
	fI = h
	fJ = i
	goto am
bI:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+172))
	fy = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fy {
		goto an
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = fz
	if fz != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	cD = *(*int32)(unsafe.Add(a, uint32(b)+168))
	fA = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < fA {
		goto ao
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = fB
	if fB != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	cE = *(*int32)(unsafe.Add(a, uint32(b)+164))
	fC = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < fC {
		goto ap
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = fD
	if fD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
ap:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fE
	jK = *(*int32)(unsafe.Add(a, uint32(b)+160))
	jL = *(*int32)(unsafe.Add(a, uint32(b)+156))
	jM = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn7564(m, Z, jK, jL, jM)
	a = m.M
	Fn7564(m, aG, D, T, E)
	a = m.M
	jN = m.G5
	cL = c
	cM = fn
	cN = b
	cO = e
	cP = d
	cQ = jN
	cR = h
	cS = i
	cT = fE
	goto T
K:
	jF = m.Env.PyThreadState_Get(m)
	a = m.M
	jG = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jH = *(*int32)(unsafe.Add(a, uint32(b)+164))
	jI = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn7485(m, jF, jG, jH, jI)
	a = m.M
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cB
	jJ = m.G1
	fF = cf
	fG = 122
	fH = jJ + 1676
	fI = cz
	fJ = cA
	goto am
j:
	Fn7445(m, bB)
	a = m.M
	Fn7445(m, bC)
	a = m.M
	Fn7445(m, bD)
	a = m.M
	jz = m.G3
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	jB = Fn7562(m, Z, jA)
	a = m.M
	if jB == 0 {
		goto bH
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Z)+88))
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+88)) = fv
	if bE == fv {
		goto L
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fw {
		goto L
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = fx
	if fx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
L:
	jC = *(*int32)(unsafe.Add(a, uint32(b)+160))
	jD = *(*int32)(unsafe.Add(a, uint32(b)+156))
	jE = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn7564(m, Z, jC, jD, jE)
	a = m.M
	cz = h
	cA = i
	goto K
aq:
	bB = ft
	bC = fu
	bD = 0
	goto j
M:
	cv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jh = m.G27
	if cv != jh {
		goto bJ
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e6 {
		I = h
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = e6 + 1
	I = h
ar:
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ju
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = F
	e7 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = I
	jv = *(*int32)(unsafe.Add(a, uint32(F)+8))
	jw = *(*int32)(unsafe.Add(a, uint32(I)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	e9 = 25
	fa = 31
	fb = 2
	fc = 7
	aP = Fn7569(m, b+128, 3, jv+jw+1, e8<<(uint(e9)%32)>>(uint(fa)%32)+int32(uint32(e8)>>(uint(fb)%32))&fc|(e7<<(uint(e9)%32)>>(uint(fa)%32)+int32(uint32(e7)>>(uint(fb)%32))&fc))
	a = m.M
	if aP != 0 {
		goto bK
	}
	bB = F
	bC = I
	bD = r
	goto j
d:
	bz = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ay
	Fn7445(m, aw)
	a = m.M
	Fn7445(m, ax)
	a = m.M
	Fn7563(m, bz, b+124, b+120, b+116)
	a = m.M
	Fn7560(m, bz, b+152, b+156, b+160)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e3 {
		goto as
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e4
	if e4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
as:
	ja = *(*int32)(unsafe.Add(a, uint32(b)+124))
	jb = *(*int32)(unsafe.Add(a, uint32(b)+120))
	jc = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn7564(m, bz, ja, jb, jc)
	a = m.M
	jd = *(*int32)(unsafe.Add(a, uint32(b)+152))
	je = *(*int32)(unsafe.Add(a, uint32(b)+156))
	jf = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn7485(m, bz, jd, je, jf)
	a = m.M
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	e5 = 128
	goto bA
at:
	aw = 0
	ax = H
	goto d
bs:
	e1 = *(*int32)(unsafe.Add(a, uint32(o)))
	i8 = m.G5
	if 1073741823 < e1 {
		e2 = i8
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = e1 + 1
	i9 = m.G5
	e2 = i9
bL:
	a7 = c
	a8 = o
	a9 = b
	ba = e
	bb = d
	bc = e2
	bd = 0
	be = 0
	bf = o
	goto s
bv:
	ev = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ev {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ev + 1
bM:
	co = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ew {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = ew + 1
bN:
	iL = m.Env.PyException_GetTraceback(m, V)
	a = m.M
	cp = V
	at = iL
	au = co
	goto bw
br:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bq
	hW = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(aG)+88))
	hX = m.G67
	if dS == 0 {
		fS = hW + 1676
		goto ai
	}
	if o != 0 {
		goto bO
	}
	b9 = 112
bP:
	if o != 0 {
		goto bQ
	}
	ca = hS + 1676
bR:
	W = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	K = *(*int32)(unsafe.Add(a, uint32(hX)))
	if W == K {
		goto N
	}
	hY = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(hY)+84))
	if dT&67108864 == 0 {
		goto bS
	}
	hZ = Fn7559(m, W, K)
	a = m.M
	ce = hZ
au:
	if ce == 0 {
		goto aj
	}
N:
	h8 = m.G1
	Fn7462(m, h8+73488, b9, ca)
	a = m.M
	Fn7560(m, aG, b+172, b+164, b+168)
	a = m.M
	cf = 0
	h9 = m.G5
	if g != h9 {
		cz = cf
		cA = cf
		goto K
	}
	dY = 0
	dZ = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[239])))
	d0 = m.Env.PySequence_Contains(m, d, ia)
	a = m.M
	if dY <= d0 {
		goto bT
	}
	aa = 0
	ab = 114
	ac = dZ + 1676
	ad = dY
	goto b
bO:
	b9 = dy
	goto bP
bQ:
	ca = 0
	goto bR
bS:
	h0 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+84))
	if -1 < h1 {
		goto k
	}
	if -1 < dT {
		goto k
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if h2&1073741824 == 0 {
		goto k
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+87)))
	if h3&64 == 0 {
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(W)+172))
	if cb == 0 {
		goto bU
	}
	h4 = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	if 1 <= dU {
		goto bV
	}
	fS = h4 + 1676
	goto ai
k:
	h7 = m.Env.PyErr_GivenExceptionMatches(m, W, K)
	a = m.M
	ce = h7
	goto au
bU:
	cd = W
bW:
	if cd == 0 {
		goto bX
	}
	dX = *(*int32)(unsafe.Add(a, uint32(cd)+128))
	if dX != K {
		cd = dX
		goto bW
	}
	goto N
bV:
	cc = cb + 16
	dV = dU
bY:
	h5 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if h5 == K {
		goto N
	}
	dW = dV + -1
	if dW != 0 {
		cc = cc + 4
		dV = dW
		goto bY
	}
	goto aj
bX:
	h6 = m.G24
	ce = base.B2i32(K == h6)
	goto au
bT:
	d1 = 0
	if d0 != 1 {
		cz = d1
		cA = d1
		goto K
	}
	ib = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[240])))
	ic = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(ic)+72))
	if d3 == 0 {
		goto bZ
	}
	id = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, d, d2)
	a = m.M
	X = id
b0:
	ig = m.G1
	L = 116
	br = 0
	if X != 0 {
		goto b1
	}
	aa = 0
	ab = L
	ac = ig + 1676
	ad = br
	goto b
bZ:
	ie = m.Env.PyObject_GetAttr(m, d, d2)
	a = m.M
	X = ie
	goto b0
b1:
	d4 = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[241])))
	f = Fn7496(m, X, ih)
	a = m.M
	if f == 0 {
		d5 = 0
		bF = d5
		bG = L
		bH = d4 + 1676
		bI = br
		bJ = d5
		bK = X
		goto i
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d6 {
		goto av
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d7
	if d7 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
av:
	d8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ii = m.G13
	if d8 == ii {
		goto b2
	}
	ij = m.G14
	if d8 != ij {
		goto b3
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if d9 != 2 {
		aI = d9
		goto aw
	}
	ea = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < eb {
		ec = ea
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = eb + 1
	ik = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ec = ik
b4:
	cg = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(cg)))
	if ed <= 1073741823 {
		ck = cg
		ej = bs
		ek = ed
		goto ax
	}
	aJ = cg
	aK = bs
ay:
	el = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < el {
		h = aJ
		i = aK
		goto l
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = em
	if em == 0 {
		er = f
		es = aJ
		et = aK
		goto az
	}
	h = aJ
	i = aK
l:
	Z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn7561(m, Z, b+160, b+156, b+152)
	a = m.M
	cm = 0
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[242])))
	r = Fn7458(m, iy)
	a = m.M
	if r != 0 {
		goto b5
	}
	ft = 0
	fu = cm
	goto aq
az:
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
	h = es
	i = et
	goto l
b3:
	is = m.G1
	p = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if p != 0 {
		goto b6
	}
	aa = f
	ab = L
	ac = is + 1676
	ad = br
	goto b
ax:
	*(*int32)(unsafe.Add(a, uint32(ck))) = ek + 1
	aJ = ck
	aK = ej
	goto ay
b7:
	bt = *(*int32)(unsafe.Add(a, uint32(f)+16))
	eh = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eh {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = eh + 1
b8:
	cj = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ei = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741824 <= ei {
		aJ = cj
		aK = bt
		goto ay
	}
	ck = cj
	ej = bt
	ek = ei
	goto ax
aw:
	if aI < 3 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	ef = m.G1
	il = m.G9
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_Format(m, im, ef+124482, b)
	a = m.M
	aa = f
	ab = L
	ac = ef + 1676
	ad = br
	goto b
b2:
	ee = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ee == 2 {
		goto b7
	}
	aI = ee
	goto aw
b9:
	io = m.G1
	ch = 0
	if !(ch <= aI) {
		aa = f
		ab = L
		ac = io + 1676
		ad = ch
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI
	ci = m.G1
	if aI != 0 {
		goto ca
	}
	eg = 27538
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ci + eg
	ip = m.G9
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_Format(m, iq, ci+52812, b+16)
	a = m.M
	aa = f
	ab = L
	ac = ci + 1676
	ad = ch
	goto b
ca:
	eg = 124857
	goto cb
b6:
	en = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < en {
		goto aA
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eo
	if eo != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aA:
	it = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(it)+112))
	Y = m.T0[cl].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if Y == 0 {
		fK = 0
		goto ak
	}
	aL = m.T0[cl].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if aL == 0 {
		fK = 1
		goto ak
	}
	iu = m.G1
	iv = m.T0[cl].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	iw = Fn7568(m, iv)
	a = m.M
	if !(0 <= iw) {
		bF = 0
		bG = L
		bH = iu + 1676
		bI = aL
		bJ = p
		bK = Y
		goto i
	}
	ep = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ep {
		h = aL
		i = Y
		goto l
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eq
	if eq != 0 {
		h = aL
		i = Y
		goto l
	}
	er = p
	es = aL
	et = Y
	goto az
b5:
	cn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	iz = m.G27
	if cn != iz {
		goto cc
	}
	eu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eu {
		F = i
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eu + 1
	F = i
	goto M
cc:
	iA = m.G26
	if cn != iA {
		goto cd
	}
	iB = m.G26
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+44))
	iD = m.T0[iC].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	bu = iD
aB:
	if bu != 0 {
		F = bu
		goto M
	}
	bB = 0
	bC = cm
	bD = r
	goto j
cd:
	iE = m.G10
	if cn == iE {
		iF = m.G10
		iG = *(*int32)(unsafe.Add(a, uint32(iF)+44))
		iH = m.T0[iG].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		bu = iH
		goto aB
	}
	iI = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[237])))
	iK = m.Env.PyObject_Format(m, i, iJ)
	a = m.M
	bu = iK
	goto aB
ab:
	iQ = m.Env.PyObject_GetAttr(m, o, g)
	a = m.M
	cq = iQ
	goto bx
by:
	eS = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	by = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = cp
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eT
	if by == eT {
		goto O
	}
	eU = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < eU {
		goto O
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = eV
	if eV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
O:
	if au == 0 {
		goto P
	}
	eW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eW {
		goto P
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eX
	if eX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
P:
	eY = 0
	if at == eY {
		goto Q
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eZ {
		goto Q
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = e0
	if e0 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
Q:
	a7 = c
	a8 = cq
	a9 = b
	ba = e
	bb = d
	bc = g
	bd = 0
	be = eY
	bf = o
	goto s
bz:
	ey = m.G1
	Fn7462(m, ey+73488, 126, ey+1676)
	a = m.M
	Fn7560(m, aH, b+168, b+164, b+172)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ez = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ez {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = ez + 1
ce:
	iU = m.G1
	cr = 0
	bw = m.Env.PyObject_Repr(m, g)
	a = m.M
	if bw == cr {
		aw = cr
		ax = cr
		goto d
	}
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[237])))
	iW = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	iX = m.G27
	if iW == iX {
		H = bw
		goto cf
	}
	cs = 0
	eA = Fn7566(m, bw, iV)
	a = m.M
	if eA == cs {
		aw = cs
		ax = cs
		goto d
	}
	H = eA
cf:
	iY = m.G1
	bx = m.Env.PyObject_Repr(m, d)
	a = m.M
	if bx == 0 {
		goto at
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[237])))
	i0 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	i1 = m.G27
	if i0 == i1 {
		N = bx
		goto cg
	}
	eB = Fn7566(m, bx, iZ)
	a = m.M
	if eB == 0 {
		goto at
	}
	N = eB
cg:
	eC = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = i3
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = H
	eD = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = N
	i4 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	i5 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ct = 25
	eE = *(*int32)(unsafe.Add(a, uint32(N)+16))
	eF = 31
	eG = 2
	eH = 7
	aM = Fn7569(m, b+128, 4, i4+i5+ct, eE<<(uint(ct)%32)>>(uint(eF)%32)+int32(uint32(eE)>>(uint(eG)%32))&eH|(eD<<(uint(ct)%32)>>(uint(eF)%32)+int32(uint32(eD)>>(uint(eG)%32))&eH))
	a = m.M
	if aM == 0 {
		aw = N
		ax = H
		goto d
	}
	eI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eI {
		goto aC
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eJ
	if eJ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aC:
	eK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eK {
		goto aD
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eL
	if eL != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aD:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aM
	i6 = m.G3
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	aN = Fn7459(m, i7, b+112, -2147483647)
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eN {
		goto aE
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eO
	if eO != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aE:
	eP = 0
	if aN == eP {
		aw = eM
		ax = eP
		goto d
	}
	cu = 0
	Fn7495(m, aN, cu, cu, av)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eQ {
		goto aF
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eR
	if eR != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aF:
	aw = cu
	ax = 0
	goto d
bJ:
	ji = m.G26
	if cv != ji {
		goto ch
	}
	jj = m.G26
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+44))
	jl = m.T0[jk].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	bA = jl
aG:
	if bA == 0 {
		bB = F
		bC = cm
		bD = r
		goto j
	}
	I = bA
	goto ar
ch:
	jm = m.G10
	if cv == jm {
		jn = m.G10
		jo = *(*int32)(unsafe.Add(a, uint32(jn)+44))
		jp = m.T0[jo].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		bA = jp
		goto aG
	}
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[237])))
	js = m.Env.PyObject_Format(m, h, jr)
	a = m.M
	bA = js
	goto aG
bK:
	fd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fd {
		goto aH
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fe
	if fe != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aH:
	ff = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ff {
		goto aI
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fg
	if fg != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aI:
	jx = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jy = m.G12
	if jx == jy {
		goto ci
	}
	fl = -2147483647
	aQ = r
	cy = 0
	fm = b + 112
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aP
	fn = Fn7459(m, aQ, fm, fl)
	a = m.M
	Fn7445(m, cy)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fo {
		goto aJ
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fp
	if fp != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aJ:
	fq = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fq {
		goto aK
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fr
	if fr != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aK:
	if fn != 0 {
		goto bI
	}
	fs = 0
	ft = fs
	fu = fs
	goto aq
ci:
	cw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fh {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fh + 1
ck:
	fi = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < fi {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = fi + 1
cl:
	fj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fj {
		goto aL
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fk
	if fk != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aL:
	fl = 2
	aQ = cw
	cy = cx
	fm = b + 108
	goto cj
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fK
	cG = m.G1
	if Y != 0 {
		goto cm
	}
	fO = 27538
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cG + fO
	jU = m.G9
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = m.Env.PyErr_Format(m, jV, cG+52812, b+32)
	a = m.M
	fP = cG + 1676
	goto bG
cm:
	fO = 124857
	goto cn
a8:
	gh = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gh {
		goto aM
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gi
	if gi != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aM:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aA
	jY = m.G3
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	aB = Fn7459(m, jZ, b+132, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aB
	gj = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gj {
		goto aN
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gk
	if gk != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	j0 = m.G1
	if aB == 0 {
		a4 = cK
		a5 = cJ
		a6 = j0 + 1676
		goto g
	}
	bM = 0
	Fn7495(m, aB, bM, bM, bM)
	a = m.M
	gl = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gl {
		goto aO
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gm
	if gm != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	j1 = m.G1
	a4 = bM
	a5 = cJ
	a6 = j1 + 1676
	goto g
}
func Fn9061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dE, iR, b, by, bz, cE, cF, dF, iS, iT, dG, iU, dH, iV, dI, cG int32
	var dJ, iW, dK, iX, dL, cH, dM, iY, dN, iZ, dO, cI, dP, bA, dQ, cJ int32
	var dR, i0, bB, dS, cK, dT, bC, dU, cL, i1, bD, i2, i3, i4, bE, dV int32
	var dW, cM, dX, i5, aq, i6, dY, i7, dZ, i8, i9, bF, d0, ja, bG, d1 int32
	var bH, d2, cN, cO, P, Q, cP, cQ, v, w, d3, jb, jc, d4, d5, d6 int32
	var bI, jd, je, jf, bJ, d7, d8, bK, d9, ea, bL, eb, ec, bM, ed, ee int32
	var bN, ef, eg, bO, eh, ei, ej, bP, ae, jg, ek, el, o, bQ, cR, em int32
	var c, d, J, jh, ji, en, jj, cS, eo, cT, ep, eq, cU, cV, er, es int32
	var jk, jl, jm, et, eu, ev, jn, jo, cW, cX, ew, ex, ey, ez, eA, af int32
	var ar, eB, jp, ag, eC, e, eD, eE, eF, eG, eH, eI, eJ, eK, eL, bR int32
	var eM, f, cY, eN, jq, jr, eO, eP, eQ, cZ, bS, js, eR, eS, c0, p int32
	var eT, eU, x, y, ah, jt, ju, eV, jv, c1, eW, c2, eX, eY, c3, c4 int32
	var eZ, e0, jw, jx, jy, c5, e1, e2, e3, e4, e5, e6, e7, jz, jA, h int32
	var e8, e9, fa, jB, jC, fb, fc, bT, fd, jD, fe, c6, ff, fg, at, jE int32
	var jF, jG, jH, c7, fh, fi, fj, jI, jJ, jK, bU, fk, c8, fl, fm, c9 int32
	var fn, au, av, fo, fp, r, fq, fr, jL, da, ai, aw, fs, jM, jN, ft int32
	var fu, fv, fw, fx, g, i, l, jO, jP, jQ, jR, fy, fz, jS, jT, jU int32
	var jV, jW, jX, jY, fA, fB, jZ, j0, j1, j2, j3, j4, j5, fC, fD, j6 int32
	var j7, j8, bV, fE, fF, fG, fH, fI, j9, fJ, fK, ka, kb, kc, db, dc int32
	var j, fL, fM, kd, ke, fN, fO, bW, fP, kf, fQ, dd, fR, fS, ax, kg int32
	var kh, ki, kj, de, fT, fU, kk, kl, km, bX, fV, df, fW, dg, fX, fY int32
	var ay, az, fZ, f0, s, f1, f2, kn, dh, R, aA, f3, ko, kp, f4, f5 int32
	var f6, f7, f8, K, q, f9, ga, gb, gc, kq, gd, kr, ge, ks, kt, bY int32
	var gf, L, gg, gh, gi, gj, ku, di, kv, dj, gk, gl, bZ, gm, gn, gp int32
	var gq, dk, kw, gr, gs, kx, ky, kz, b0, gt, dl, dm, dn, b1, b2, b3 int32
	var b4, gu, aB, aC, aD, aE, aF, aG, aH, gv, gw, aj, ak, al, am, an int32
	var ao, gx, gy, k, aI, gz, kA, kB, gA, gB, b5, gC, kC, gD, do, gE int32
	var gF, aJ, kD, kE, kF, kG, dp, gG, gH, gI, kH, kI, kJ, b6, gJ, dq int32
	var gK, gL, gM, dr, aK, aL, gN, gO, gP, t, gQ, gR, kK, ds, as, aM int32
	var gS, kL, kM, gT, gU, gV, gW, gX, n, N, gY, gZ, g0, g1, kN, g2 int32
	var kO, g3, kP, kQ, S, dt, g4, g5, kR, du, kS, aN, g6, g7, kT, kU int32
	var kV, g8, O, kW, g9, kX, ha, kY, kZ, ap, hb, hc, hd, he, hf, hg int32
	var hh, hi, k0, hj, k1, hk, k2, k3, z, hl, hm, hn, k4, k5, b7, ho int32
	var dv, hp, hq, hr, hs, ht, hu, hv, hw, dw, b8, dx, dy, dz, dA, dB int32
	var hx, hy, hz, k6, hA, hB, k7, k8, k9, hC, hD, hE, hF, hG, b9, ca int32
	var cb, T, U, V, W, X, Y, Z, aa, ab, ac, dC, hH, hI, hJ, hK int32
	var hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0 int32
	var h1, h2, h3, h4, h5, h6, h7, h8, h9, cc, cd, ce, cf, cg, ch, ci int32
	var cj, ck, cl, cm, ia, ib, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var cn, co, cp, cq, cr, cs, ct, cu, cv, cw, ic, id, aY, aZ, ad, a0 int32
	var a1, a2, a3, a4, a5, a6, ie, ig, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, ih, ii, ij, ik, bg, il, im, bh, bi, bj, bk, bl, bm, bn, in int32
	var A, B, C, D, E, F, G, H, I, io, bo, bp, bq, u, br, bs int32
	var bt, bu, bv, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB int32
	var iC, cx, iD, iE, cy, iF, iG, cz, iH, iI, cA, iJ, iK, cB, iL, iM int32
	var cC, iN, iO, cD, iP, iQ, bw, bx int32
	var dD, la, lb, lc, ld int64
	_, _, _, _, _, _, _, _, _, _, _ = i4, jf, jH, jK, kc, kj, km, kz, kG, kJ, k9
	dE = 0
	iR = m.G0
	b = iR - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dE
	dD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dD
	by = m.G1
	la = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ld
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == dE {
		goto ac
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cE < 0 {
		goto p
	}
	if cE == 0 {
		goto ac
	}
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto a7
	default:
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	bI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bI + 79219
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bI + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bI + 124857
	jd = m.G15
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_Format(m, je, bI+124398, b+144)
	a = m.M
e:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if bJ == 0 {
		goto q
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < d7 {
		goto q
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = d8
	if d8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
q:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bK == 0 {
		goto r
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < d9 {
		goto r
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ea
	if ea != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
r:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if bL == 0 {
		goto s
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < eb {
		goto s
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = ec
	if ec != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
s:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bM == 0 {
		goto t
	}
	ed = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ed {
		goto t
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = ee
	if ee != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
t:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if bN == 0 {
		goto u
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ef {
		goto u
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = eg
	if eg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
u:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if bO == 0 {
		goto v
	}
	eh = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eh {
		goto v
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ei
	if ei != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
v:
	ej = m.G1
	Fn8736(m, ej+79198, 2776, ej+3760)
	a = m.M
	bw = 0
	bx = b
f:
	m.G0 = bx + 272
	return bw
ae:
	if bt == 0 {
		goto w
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ip {
		goto w
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = iq
	if iq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
w:
	if bo == 0 {
		goto x
	}
	ir = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ir {
		goto x
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = is
	if is != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
x:
	if bu == 0 {
		goto y
	}
	it = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < it {
		goto y
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = iu
	if iu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
y:
	if bp == 0 {
		goto z
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < iv {
		goto z
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = iw
	if iw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
z:
	if bv == 0 {
		goto A
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ix {
		goto A
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = iy
	if iy != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
A:
	if bs == 0 {
		goto B
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < iz {
		goto B
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = iA
	if iA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
B:
	if br == 0 {
		goto C
	}
	iB = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < iB {
		goto C
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = iC
	if iC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
C:
	cx = *(*int32)(unsafe.Add(a, uint32(u)+240))
	if cx == 0 {
		goto D
	}
	iD = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < iD {
		goto D
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = iE
	if iE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
D:
	cy = *(*int32)(unsafe.Add(a, uint32(u)+244))
	if cy == 0 {
		goto E
	}
	iF = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < iF {
		goto E
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = iG
	if iG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
E:
	cz = *(*int32)(unsafe.Add(a, uint32(u)+248))
	if cz == 0 {
		goto F
	}
	iH = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < iH {
		goto F
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = iI
	if iI != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
F:
	cA = *(*int32)(unsafe.Add(a, uint32(u)+252))
	if cA == 0 {
		goto G
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < iJ {
		goto G
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = iK
	if iK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
G:
	cB = *(*int32)(unsafe.Add(a, uint32(u)+256))
	if cB == 0 {
		goto H
	}
	iL = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < iL {
		goto H
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = iM
	if iM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
H:
	cC = *(*int32)(unsafe.Add(a, uint32(u)+260))
	if cC == 0 {
		goto I
	}
	iN = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < iN {
		goto I
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = iO
	if iO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
I:
	cD = *(*int32)(unsafe.Add(a, uint32(u)+264))
	if cD == 0 {
		bw = bq
		bx = u
		goto f
	}
	iP = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < iP {
		bw = bq
		bx = u
		goto f
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = iQ
	if iQ != 0 {
		bw = bq
		bx = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	bw = bq
	bx = u
	goto f
a:
	io = m.G1
	Fn8736(m, io+79198, I, io+3760)
	a = m.M
	bo = A
	bp = B
	bq = 0
	u = C
	br = D
	bs = E
	bt = F
	bu = G
	bv = H
	goto ae
c:
	in = 0
	A = bh
	B = bi
	C = bj
	D = bk
	E = in
	F = bl
	G = bm
	H = in
	I = bn
	goto a
af:
	if bd == 0 {
		goto J
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ih {
		goto J
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ii
	if ii != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
J:
	if ba == 0 {
		goto K
	}
	ij = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ij {
		goto K
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ik
	if ik != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
K:
	bg = 0
	if bf == bg {
		bh = a7
		bi = a8
		bj = a9
		bk = bg
		bl = bb
		bm = bc
		bn = be
		goto c
	}
	il = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < il {
		bh = a7
		bi = a8
		bj = a9
		bk = bg
		bl = bb
		bm = bc
		bn = be
		goto c
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = im
	if im != 0 {
		bh = a7
		bi = a8
		bj = a9
		bk = bg
		bl = bb
		bm = bc
		bn = be
		goto c
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	bh = a7
	bi = a8
	bj = a9
	bk = bg
	bl = bb
	bm = bc
	bn = be
	goto c
d:
	if ad == 0 {
		goto L
	}
	ie = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ie {
		goto L
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ig
	if ig != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
L:
	a7 = aY
	a8 = aZ
	a9 = a0
	ba = a1
	bb = a2
	bc = a3
	bd = a4
	be = a5
	bf = a6
	goto af
ag:
	ic = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ic {
		aY = cn
		aZ = co
		ad = cp
		a0 = b
		a1 = cr
		a2 = cs
		a3 = ct
		a4 = cu
		a5 = cv
		a6 = cw
		goto d
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = id
	if id != 0 {
		aY = cn
		aZ = co
		ad = cp
		a0 = b
		a1 = cr
		a2 = cs
		a3 = ct
		a4 = cu
		a5 = cv
		a6 = cw
		goto d
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	aY = cn
	aZ = co
	ad = cp
	a0 = b
	a1 = cr
	a2 = cs
	a3 = ct
	a4 = cu
	a5 = cv
	a6 = cw
	goto d
g:
	if aR == 0 {
		aY = aO
		aZ = aP
		ad = aQ
		a0 = b
		a1 = aS
		a2 = aT
		a3 = aU
		a4 = aV
		a5 = aW
		a6 = aX
		goto d
	}
	cn = aO
	co = aP
	cp = aQ
	cq = aR
	cr = aS
	cs = aT
	ct = aU
	cu = aV
	cv = aW
	cw = aX
	goto ag
ah:
	ia = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ia {
		aO = cc
		aP = cd
		aQ = cf
		aR = cg
		aS = ch
		aT = ci
		aU = cj
		aV = ck
		aW = cl
		aX = cm
		goto g
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = ib
	if ib != 0 {
		aO = cc
		aP = cd
		aQ = cf
		aR = cg
		aS = ch
		aT = ci
		aU = cj
		aV = ck
		aW = cl
		aX = cm
		goto g
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	aO = cc
	aP = cd
	aQ = cf
	aR = cg
	aS = ch
	aT = ci
	aU = cj
	aV = ck
	aW = cl
	aX = cm
	goto g
ai:
	h9 = 0
	cc = h0
	cd = h1
	ce = h2
	cf = h3
	cg = h4
	ch = h9
	ci = h5
	cj = h6
	ck = h7
	cl = h8
	cm = h9
	goto ah
aj:
	hZ = 0
	h0 = hS
	h1 = hT
	h2 = hU
	h3 = hZ
	h4 = hV
	h5 = hW
	h6 = hX
	h7 = hZ
	h8 = hY
	goto ai
ak:
	hS = hM
	hT = hN
	hU = hO
	hV = 0
	hW = hP
	hX = hQ
	hY = hR
	goto aj
al:
	hL = 0
	hM = hH
	hN = hL
	hO = hI
	hP = hJ
	hQ = hL
	hR = hK
	goto ak
M:
	em = 0
	c = em
	d = em
	J = cR
h:
	if bQ != 0 {
		goto a9
	}
	jh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ji = m.G14
	en = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if jh != ji {
		goto ba
	}
	if en <= J {
		goto i
	}
	jj = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(jj+J<<2)))
	eo = *(*int32)(unsafe.Add(a, uint32(cS)))
	if eo < 1073741824 {
		eq = eo
		cU = cS
		goto am
	}
	cV = cS
an:
	k = cV
	aI = J + 1
bb:
	gz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	kA = m.G13
	if gz == kA {
		goto bc
	}
	kB = m.G14
	if gz != kB {
		goto bd
	}
	gA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gA != 2 {
		aJ = gA
		goto ao
	}
	gB = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(gB)))
	gC = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gC {
		gD = gB
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = gC + 1
	kC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gD = kC
be:
	do = *(*int32)(unsafe.Add(a, uint32(gD)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(do)))
	if gE <= 1073741823 {
		gL = b5
		gM = gE
		dr = do
		goto ap
	}
	aK = b5
	aL = do
aq:
	gN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gN {
		n = aK
		N = aL
		goto j
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gO
	if gO == 0 {
		gV = aK
		gW = k
		gX = aL
		goto ar
	}
	n = aK
	N = aL
j:
	if d == 0 {
		goto N
	}
	gY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gY {
		goto N
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gZ
	if gZ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	if c == 0 {
		goto O
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g0 {
		goto O
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g1
	if g1 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	kN = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[249])))
	kO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(kO)+72))
	if g3 == 0 {
		goto bf
	}
	kP = m.T0[g3].(func(*base.Module, int32, int32) int32)(m, n, g2)
	a = m.M
	S = kP
bg:
	dt = 2815
	g4 = 0
	if S == g4 {
		dw = dt
		goto P
	}
	g5 = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[250])))
	du = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[251])))
	kS = *(*int32)(unsafe.Add(a, uint32(du)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, kR, du, kS)
	a = m.M
	if aN == 0 {
		goto bh
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < g6 {
		O = aN
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = g6 + 1
	O = aN
as:
	kW = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[252])))
	kX = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(kX)+72))
	if ha == 0 {
		goto bi
	}
	kY = m.T0[ha].(func(*base.Module, int32, int32) int32)(m, O, g9)
	a = m.M
	ap = kY
bj:
	if ap != 0 {
		goto bk
	}
	hv = 0
	hw = O
bl:
	dx = 0
	dy = S
	dz = hv
	dA = hw
	dB = dt
at:
	T = N
	U = o
	V = dx
	W = dy
	X = dz
	Y = n
	Z = 0
	aa = dA
	ab = dB
	ac = g4
b:
	dC = 0
	if U == dC {
		aO = T
		aP = dC
		aQ = V
		aR = W
		aS = X
		aT = Y
		aU = Z
		aV = aa
		aW = ab
		aX = ac
		goto g
	}
	cc = T
	cd = dC
	ce = U
	cf = V
	cg = W
	ch = X
	ci = Y
	cj = Z
	ck = aa
	cl = ab
	cm = ac
	goto ah
bm:
	bP = m.Env.PyObject_GetIter(m, w)
	a = m.M
	if bP != 0 {
		goto bn
	}
	ae = 0
	A = ae
	B = ae
	C = b
	D = ae
	E = ae
	F = ae
	G = ae
	H = ae
	I = 2814
	goto a
Q:
	w = *(*int32)(unsafe.Add(a, uint32(b)+240))
	d3 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jb = m.G14
	if d3 == jb {
		goto bo
	}
	jc = m.G13
	if d3 != jc {
		goto bm
	}
bo:
	d4 = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d5 {
		o = w
		bQ = d4
		cR = d4
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = d5 + 1
	d6 = 0
	o = w
	bQ = d6
	cR = d6
	goto M
ac:
	if l2 != 1 {
		goto a8
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l1)))
	dX = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < dX {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = dX + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cM
	i5 = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(i5)))
	if aq < 1073741824 {
		goto bq
	}
	i6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = i6
br:
	i7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = i7
au:
	i9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = i9
	bF = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < d0 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = d0 + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bF
	ja = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[253])))
	d1 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < d1 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = d1 + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < d2 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = d2 + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bH
	cN = m.G5
	cO = cN
	P = cN
	Q = cN
	cP = bF
	cQ = bG
	v = bH
	goto Q
p:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if bE == 0 {
		goto e
	}
	dV = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dV {
		goto e
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = dW
	if dW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	goto e
ad:
	iS = m.G1
	iT = Fn8873(m, l3, l1+l2<<2, b+208, b+240, l2, cE, iS+79219)
	a = m.M
	if iT < 0 {
		goto p
	}
	dG = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dG != 0 {
		cG = dG
		goto bv
	}
	iU = m.G5
	dH = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < dH {
		goto bw
	}
	iV = m.G5
	*(*int32)(unsafe.Add(a, uint32(iV))) = dH + 1
bw:
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dI
	cG = dI
bv:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dJ != 0 {
		cH = dJ
		goto bx
	}
	iW = m.G5
	dK = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < dK {
		goto by
	}
	iX = m.G5
	*(*int32)(unsafe.Add(a, uint32(iX))) = dK + 1
by:
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dL
	cH = dL
bx:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dM != 0 {
		cI = dM
		goto bz
	}
	iY = m.G5
	dN = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < dN {
		goto bA
	}
	iZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(iZ))) = dN + 1
bA:
	dO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dO
	cI = dO
bz:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dP != 0 {
		cJ = dP
		goto bB
	}
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dQ {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dQ + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bA
	cJ = bA
bB:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dR != 0 {
		cK = dR
		goto bD
	}
	i0 = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[253])))
	dS = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dS {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = dS + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bB
	cK = bB
bD:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dT != 0 {
		cL = dT
		goto bF
	}
	bC = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dU {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dU + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bC
	cL = bC
bF:
	if l2 != 0 {
		cO = cG
		P = cH
		Q = cI
		cP = cJ
		cQ = cK
		v = cL
		goto Q
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if i1 != 0 {
		cO = cG
		P = cH
		Q = cI
		cP = cJ
		cQ = cK
		v = cL
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b+192))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	bD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bD + 79219
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bD + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bD + 124857
	i2 = m.G15
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i4 = m.Env.PyErr_Format(m, i3, bD+124398, b+176)
	a = m.M
	goto p
a7:
	cF = *(*int32)(unsafe.Add(a, uint32(l1)))
	dF = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < dF {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = dF + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cF
	goto ad
bI:
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = aq + 2
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dZ
	if 1073741821 < aq {
		goto au
	}
	i8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(i8))) = aq + 3
	goto au
bq:
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(dY))) = aq + 1
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dY
	if aq != 1073741823 {
		goto bI
	}
	goto br
bn:
	jg = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(jg)+112))
	if ek != 0 {
		o = bP
		bQ = ek
		cR = -1
		goto M
	}
	el = 0
	hH = el
	hI = bP
	hJ = el
	hK = 2814
	goto al
k:
	cb = 0
	T = c
	U = o
	V = cb
	W = k
	X = cb
	Y = d
	Z = cb
	aa = cb
	ab = b9
	ac = ca
	goto b
av:
	hG = 0
	T = c
	U = o
	V = as
	W = hG
	X = hD
	Y = d
	Z = hG
	aa = hE
	ab = gP
	ac = hF
	goto b
aw:
	hy = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hy {
		goto ax
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hz
	if hz != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ax:
	k6 = Fn8896(m)
	a = m.M
	if k6 != 0 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hx
	hA = m.G1
	if as != 0 {
		goto bK
	}
	hB = 27538
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hA + hB
	k7 = m.G9
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_Format(m, k8, hA+52812, b+32)
	a = m.M
bJ:
	hC = 0
	hD = hC
	hE = hC
	hF = 0
	goto av
P:
	b8 = 0
	dx = b8
	dy = b8
	dz = b8
	dA = b8
	dB = dw
	goto at
bM:
	hu = 0
	hv = hu
	hw = hu
	goto bl
i:
	et = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < et {
		goto ay
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eu
	if eu != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ay:
	ev = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ev {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ev + 1
bN:
	jn = *(*int32)(unsafe.Add(a, uint32(v)+4))
	jo = m.G12
	if jn == jo {
		goto bO
	}
	eA = -2147483648
	af = 0
	ar = v
	eB = b + 208 | 4
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = af
	jp = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[254])))
	if ag != 0 {
		goto bQ
	}
	eK = af
	eL = ar
bR:
	bR = 0
	aY = c
	aZ = bR
	ad = eK
	a0 = b
	a1 = bR
	a2 = d
	a3 = bR
	a4 = eL
	a5 = 2818
	a6 = bR
	goto d
a9:
	er = m.T0[bQ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if er != 0 {
		k = er
		aI = J
		goto bb
	}
	es = m.Env.PyErr_Occurred(m)
	a = m.M
	if es == 0 {
		goto i
	}
	jk = m.G25
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = Fn8760(m, es, jl)
	a = m.M
	if jm != 0 {
		goto bS
	}
	hH = c
	hI = o
	hJ = d
	hK = 2814
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(cU))) = eq + 1
	cV = cU
	goto an
ba:
	if en <= J {
		goto i
	}
	cT = *(*int32)(unsafe.Add(a, uint32(o+16+J<<2)))
	ep = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ep {
		cV = cT
		goto an
	}
	eq = ep
	cU = cT
	goto am
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
bO:
	cW = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < ew {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = ew + 1
bT:
	ex = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < ex {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = ex + 1
bU:
	ey = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ey {
		goto az
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ez
	if ez != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
az:
	eA = 1
	af = cX
	ar = cW
	eB = b + 208
	goto bP
bV:
	eM = 0
	f = m.Env.PyList_New(m, eM)
	a = m.M
	if f != 0 {
		goto bW
	}
	cY = 0
	A = c
	B = cY
	C = b
	D = eM
	E = cY
	F = d
	G = e
	H = cY
	I = 2819
	goto a
bQ:
	eC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eC {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = eC + 1
bX:
	e = m.Env.PyObject_Vectorcall(m, ar, eB, eA, ag)
	a = m.M
	if af == 0 {
		goto R
	}
	eD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eD {
		goto R
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eE
	if eE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
R:
	eF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eF {
		goto aA
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eG
	if eG != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aA:
	eH = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eH {
		goto aB
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eI
	if eI != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aB:
	if e != 0 {
		goto bV
	}
	eJ = 0
	eK = eJ
	eL = eJ
	goto bR
bW:
	eN = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jq = m.G14
	if eN == jq {
		goto bY
	}
	jr = m.G13
	if eN != jr {
		goto bZ
	}
bY:
	eO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eO {
		eP = 0
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = eO + 1
	eP = 0
b0:
	c0 = eP
	p = w
	eT = 0
b1:
	eU = 0
	x = eU
	y = eU
	ah = eT
b2:
	if c0 != 0 {
		goto b3
	}
	jt = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ju = m.G14
	eV = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if jt != ju {
		goto b4
	}
	if eV <= ah {
		goto l
	}
	jv = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(jv+ah<<2)))
	eW = *(*int32)(unsafe.Add(a, uint32(c1)))
	if eW < 1073741824 {
		eY = eW
		c3 = c1
		goto aC
	}
	c4 = c1
aD:
	j = c4
	fL = ah + 1
b5:
	fM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kd = m.G13
	if fM == kd {
		goto b6
	}
	ke = m.G14
	if fM != ke {
		goto b7
	}
	fN = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if fN != 2 {
		ax = fN
		goto aE
	}
	fO = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(fO)))
	fP = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fP {
		fQ = fO
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = fP + 1
	kf = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fQ = kf
b8:
	dd = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(dd)))
	if fR <= 1073741823 {
		dg = dd
		fX = bW
		fY = fR
		goto aF
	}
	ay = dd
	az = bW
aG:
	fZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fZ {
		K = ay
		q = az
		goto m
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = f0
	if f0 == 0 {
		f6 = ay
		f7 = az
		f8 = j
		goto aH
	}
	K = ay
	q = az
m:
	if y == 0 {
		goto S
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < f9 {
		goto S
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ga
	if ga != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
S:
	if x == 0 {
		goto T
	}
	gb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gb {
		goto T
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gc
	if gc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
T:
	kq = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[249])))
	kr = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(kr)+72))
	if ge == 0 {
		goto b9
	}
	ks = m.T0[ge].(func(*base.Module, int32, int32) int32)(m, q, gd)
	a = m.M
	bY = ks
ca:
	gf = 0
	if bY != 0 {
		goto cb
	}
	gg = 0
cc:
	gh = 0
	aB = gh
	aC = gg
	aD = gh
	aE = q
	aF = 2820
	aG = gf
	aH = K
aI:
	gv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gv {
		aj = aB
		ak = aC
		al = aD
		am = aF
		an = aG
		ao = aH
		goto U
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gw
	if gw != 0 {
		aj = aB
		ak = aC
		al = aD
		am = aF
		an = aG
		ao = aH
		goto U
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	aj = aB
	ak = aC
	al = aD
	am = aF
	an = aG
	ao = aH
U:
	if ao == 0 {
		T = c
		U = f
		V = aj
		W = ak
		X = al
		Y = d
		Z = e
		aa = p
		ab = am
		ac = an
		goto b
	}
	gx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gx {
		T = c
		U = f
		V = aj
		W = ak
		X = al
		Y = d
		Z = e
		aa = p
		ab = am
		ac = an
		goto b
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gy
	if gy != 0 {
		T = c
		U = f
		V = aj
		W = ak
		X = al
		Y = d
		Z = e
		aa = p
		ab = am
		ac = an
		goto b
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	T = c
	U = f
	V = aj
	W = ak
	X = al
	Y = d
	Z = e
	aa = p
	ab = am
	ac = an
	goto b
bZ:
	eQ = 2820
	cZ = 0
	bS = m.Env.PyObject_GetIter(m, w)
	a = m.M
	if bS == cZ {
		hM = c
		hN = cZ
		hO = f
		hP = d
		hQ = e
		hR = eQ
		goto ak
	}
	js = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(js)+112))
	if eR != 0 {
		c0 = eR
		p = bS
		eT = -1
		goto b1
	}
	eS = 0
	h0 = c
	h1 = cZ
	h2 = f
	h3 = eS
	h4 = eS
	h5 = d
	h6 = e
	h7 = bS
	h8 = eQ
	goto ai
V:
	gu = 2820
	if y == 0 {
		aj = b1
		ak = b2
		al = b3
		am = gu
		an = b4
		ao = x
		goto U
	}
	aB = b1
	aC = b2
	aD = b3
	aE = y
	aF = gu
	aG = b4
	aH = x
	goto aI
W:
	b1 = dl
	b2 = 0
	b3 = dm
	b4 = dn
	goto V
n:
	gt = 0
	b1 = gt
	b2 = j
	b3 = gt
	b4 = b0
	goto V
aJ:
	gp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gp {
		goto aK
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gq
	if gq != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aK:
	dk = 0
	kw = Fn8896(m)
	a = m.M
	if kw == dk {
		goto cd
	}
	dl = R
	dm = 0
	dn = dk
	goto W
ce:
	gm = 0
	aB = gm
	aC = gm
	aD = L
	aE = q
	aF = 2819
	aG = gf
	aH = K
	goto aI
l:
	e1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e1 {
		goto aL
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e2
	if e2 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aL:
	if y == 0 {
		goto X
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < e3 {
		goto X
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = e4
	if e4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
X:
	if x == 0 {
		goto Y
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e5 {
		goto Y
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e6
	if e6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	e7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e7 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = e7 + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	h = m.Env.PyObject_VectorcallMethod(m, jA, b+208, int32(-2147483646), int32(0))
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e8 {
		goto aM
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e9
	if e9 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aM:
	if h != 0 {
		goto cg
	}
	bh = c
	bi = f
	bj = b
	bk = 0
	bl = d
	bm = e
	bn = 2822
	goto c
b3:
	eZ = m.T0[c0].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if eZ != 0 {
		j = eZ
		fL = ah
		goto b5
	}
	e0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e0 == 0 {
		goto l
	}
	jw = m.G25
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = Fn8760(m, e0, jx)
	a = m.M
	if jy != 0 {
		goto ch
	}
	c5 = 0
	dl = c5
	dm = c5
	dn = c5
	goto W
aC:
	*(*int32)(unsafe.Add(a, uint32(c3))) = eY + 1
	c4 = c3
	goto aD
b4:
	if eV <= ah {
		goto l
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(p+16+ah<<2)))
	eX = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < eX {
		c4 = c2
		goto aD
	}
	eY = eX
	c3 = c2
	goto aC
ch:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
cg:
	fa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jB = m.G13
	if fa == jB {
		goto ci
	}
	jC = m.G14
	if fa != jC {
		goto cj
	}
	fb = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fb != 2 {
		at = fb
		goto aN
	}
	fc = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < fd {
		fe = fc
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = fd + 1
	jD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fe = jD
ck:
	c6 = *(*int32)(unsafe.Add(a, uint32(fe)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(c6)))
	if ff <= 1073741823 {
		fm = ff
		c9 = c6
		fn = bT
		goto aO
	}
	au = c6
	av = bT
aP:
	fo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fo {
		g = au
		i = av
		goto o
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fp
	if fp == 0 {
		fv = h
		fw = au
		fx = av
		goto aQ
	}
	g = au
	i = av
o:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l != 0 {
		goto cl
	}
	A = c
	B = f
	C = b
	D = 0
	E = g
	F = d
	G = e
	H = i
	I = 2824
	goto a
Z:
	hS = c
	hT = f
	hU = h
	hV = db
	hW = d
	hX = e
	hY = dc
	goto aj
aR:
	fH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fH {
		goto aS
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fI
	if fI != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aS:
	j9 = Fn8896(m)
	a = m.M
	if j9 != 0 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fG
	fJ = m.G1
	if ai != 0 {
		goto cn
	}
	fK = 27538
co:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fJ + fK
	ka = m.G9
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = m.Env.PyErr_Format(m, kb, fJ+52812, b+128)
	a = m.M
cm:
	a7 = c
	a8 = f
	a9 = b
	ba = 0
	bb = d
	bc = e
	bd = ai
	be = 2822
	bf = 0
	goto af
aQ:
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
	g = fw
	i = fx
	goto o
cp:
	fq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fq {
		goto aT
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fr
	if fr != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aT:
	jL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	da = *(*int32)(unsafe.Add(a, uint32(jL)+112))
	ai = m.T0[da].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if ai != 0 {
		goto cq
	}
	fG = 0
	goto aR
aU:
	db = 0
	dc = 2822
	goto Z
cj:
	r = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if r != 0 {
		goto cp
	}
	goto aU
aO:
	*(*int32)(unsafe.Add(a, uint32(c9))) = fm + 1
	au = c9
	av = fn
	goto aP
cr:
	bU = *(*int32)(unsafe.Add(a, uint32(h)+16))
	fk = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fk {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = fk + 1
cs:
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	fl = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741824 <= fl {
		au = c8
		av = bU
		goto aP
	}
	fm = fl
	c9 = c8
	fn = bU
	goto aO
aN:
	if at < 3 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	jE = m.G1
	jF = m.G9
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = m.Env.PyErr_Format(m, jG, jE+124482, b+96)
	a = m.M
	goto aU
ci:
	fg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fg == 2 {
		goto cr
	}
	at = fg
	goto aN
ct:
	c7 = 0
	fh = 2822
	if at < c7 {
		db = c7
		dc = fh
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	fi = m.G1
	if at == 1 {
		goto cu
	}
	fj = 27538
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fi + fj
	jI = m.G9
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = m.Env.PyErr_Format(m, jJ, fi+52812, b+112)
	a = m.M
	db = c7
	dc = fh
	goto Z
cu:
	fj = 124857
	goto cv
cq:
	aw = m.T0[da].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if aw == 0 {
		fG = 1
		goto aR
	}
	fs = 0
	jM = m.T0[da].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	jN = Fn8900(m, jM, 2)
	a = m.M
	if !(fs <= jN) {
		cn = c
		co = f
		cp = 0
		cq = r
		cr = aw
		cs = d
		ct = e
		cu = ai
		cv = 2822
		cw = fs
		goto ag
	}
	ft = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ft {
		g = aw
		i = ai
		goto o
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fu
	if fu != 0 {
		g = aw
		i = ai
		goto o
	}
	fv = r
	fw = aw
	fx = ai
	goto aQ
cl:
	jO = m.G18
	if g == jO {
		goto aV
	}
	jP = m.G17
	if g == jP {
		goto aV
	}
	jQ = m.G5
	if g != jQ {
		goto cw
	}
aV:
	jR = m.G18
	fz = base.B2i32(g == jR)
cx:
	if fz == 0 {
		goto aW
	}
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[256])))
	jU = m.Env.PyDict_SetItem(m, l, jT, g)
	a = m.M
	if 0 <= jU {
		goto aW
	}
	A = c
	B = f
	C = b
	D = l
	E = g
	F = d
	G = e
	H = i
	I = 2826
	goto a
cw:
	fy = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= fy {
		fz = fy
		goto cx
	}
	A = c
	B = f
	C = b
	D = l
	E = g
	F = d
	G = e
	H = i
	I = 2825
	goto a
aW:
	jV = m.G18
	if P == jV {
		goto aX
	}
	jW = m.G17
	if P == jW {
		goto aX
	}
	jX = m.G5
	if P != jX {
		goto cy
	}
aX:
	jY = m.G18
	fB = base.B2i32(P == jY)
cz:
	if fB == 0 {
		goto aY
	}
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[257])))
	j1 = m.Env.PyDict_SetItem(m, l, j0, P)
	a = m.M
	if 0 <= j1 {
		goto aY
	}
	A = c
	B = f
	C = b
	D = l
	E = g
	F = d
	G = e
	H = i
	I = 2828
	goto a
cy:
	fA = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if 0 <= fA {
		fB = fA
		goto cz
	}
	A = c
	B = f
	C = b
	D = l
	E = g
	F = d
	G = e
	H = i
	I = 2827
	goto a
aY:
	j2 = m.G18
	if Q == j2 {
		goto aZ
	}
	j3 = m.G17
	if Q == j3 {
		goto aZ
	}
	j4 = m.G5
	if Q != j4 {
		goto cA
	}
aZ:
	j5 = m.G18
	fD = base.B2i32(Q == j5)
cB:
	if fD == 0 {
		goto a0
	}
	j6 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[258])))
	j8 = m.Env.PyDict_SetItem(m, l, j7, Q)
	a = m.M
	if 0 <= j8 {
		goto a0
	}
	A = c
	B = f
	C = b
	D = l
	E = g
	F = d
	G = e
	H = i
	I = 2830
	goto a
cA:
	fC = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if 0 <= fC {
		fD = fC
		goto cB
	}
	A = c
	B = f
	C = b
	D = l
	E = g
	F = d
	G = e
	H = i
	I = 2829
	goto a
a0:
	bV = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bV == 0 {
		A = c
		B = f
		C = b
		D = l
		E = g
		F = d
		G = e
		H = i
		I = 2832
		goto a
	}
	fE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fE {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = fE + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(bV)+16)) = i
	fF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fF {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fF + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(bV)+20)) = l
	bo = c
	bp = f
	bq = bV
	u = b
	br = l
	bs = g
	bt = d
	bu = e
	bv = i
	goto ae
cn:
	fK = 124857
	goto co
aH:
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
	K = f6
	q = f7
	goto m
b7:
	s = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if s != 0 {
		goto cE
	}
	b0 = 0
	goto n
aF:
	*(*int32)(unsafe.Add(a, uint32(dg))) = fY + 1
	ay = dg
	az = fX
	goto aG
cF:
	bX = *(*int32)(unsafe.Add(a, uint32(j)+16))
	fV = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < fV {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = fV + 1
cG:
	df = *(*int32)(unsafe.Add(a, uint32(j)+20))
	fW = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741824 <= fW {
		ay = df
		az = bX
		goto aG
	}
	dg = df
	fX = bX
	fY = fW
	goto aF
aE:
	if ax < 3 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	kg = m.G1
	kh = m.G9
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = m.Env.PyErr_Format(m, ki, kg+124482, b+48)
	a = m.M
	b0 = 0
	goto n
b6:
	fS = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if fS == 2 {
		goto cF
	}
	ax = fS
	goto aE
cH:
	de = 0
	if ax < de {
		b0 = de
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	fT = m.G1
	if ax == 1 {
		goto cI
	}
	fU = 27538
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fT + fU
	kk = m.G9
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_Format(m, kl, fT+52812, b+64)
	a = m.M
	b0 = de
	goto n
cI:
	fU = 124857
	goto cJ
cE:
	f1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < f1 {
		goto a1
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = f2
	if f2 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a1:
	kn = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(kn)+112))
	R = m.T0[dh].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if R == 0 {
		gn = 0
		goto aJ
	}
	aA = m.T0[dh].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aA == 0 {
		gn = 1
		goto aJ
	}
	f3 = 0
	ko = m.T0[dh].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	kp = Fn8900(m, ko, 2)
	a = m.M
	if !(f3 <= kp) {
		b1 = R
		b2 = f3
		b3 = aA
		b4 = s
		goto V
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f4 {
		K = aA
		q = R
		goto m
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = f5
	if f5 != 0 {
		K = aA
		q = R
		goto m
	}
	f6 = aA
	f7 = R
	f8 = s
	goto aH
b9:
	kt = m.Env.PyObject_GetAttr(m, q, gd)
	a = m.M
	bY = kt
	goto ca
cK:
	gi = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gi {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = gi + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = q
	gj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gj {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = gj + 1
cM:
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = bY
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = K
	ku = *(*int32)(unsafe.Add(a, uint32(f)+16))
	di = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ku <= di {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = di + 1
	kv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(kv+di<<2))) = L
	bZ = 0
aa:
	if bZ == 0 {
		x = K
		y = q
		ah = fL
		goto b2
	}
	goto ce
cb:
	L = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if L != 0 {
		goto cK
	}
	gg = bY
	goto cc
cN:
	dj = m.Env.PyList_Append(m, f, L)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gk {
		bZ = dj
		goto aa
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gl
	if gl != 0 {
		bZ = dj
		goto aa
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	bZ = dj
	goto aa
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gn
	gr = m.G1
	if R != 0 {
		goto cO
	}
	gs = 27538
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gr + gs
	kx = m.G9
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = m.Env.PyErr_Format(m, ky, gr+52812, b+80)
	a = m.M
	dl = R
	dm = 0
	dn = dk
	goto W
cO:
	gs = 124857
	goto cP
ar:
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
	n = gV
	N = gX
	goto j
bd:
	gP = 2814
	t = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if t != 0 {
		goto cQ
	}
	b9 = gP
	ca = 0
	goto k
ap:
	*(*int32)(unsafe.Add(a, uint32(dr))) = gM + 1
	aK = gL
	aL = dr
	goto aq
cR:
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	gJ = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gJ {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = gJ + 1
cS:
	dq = *(*int32)(unsafe.Add(a, uint32(k)+20))
	gK = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741824 <= gK {
		aK = b6
		aL = dq
		goto aq
	}
	gL = b6
	gM = gK
	dr = dq
	goto ap
ao:
	if aJ < 3 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	kD = m.G1
	kE = m.G9
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = m.Env.PyErr_Format(m, kF, kD+124482, b)
	a = m.M
	b9 = 2814
	ca = 0
	goto k
bc:
	gF = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gF == 2 {
		goto cR
	}
	aJ = gF
	goto ao
cT:
	dp = 0
	gG = 2814
	if aJ < dp {
		b9 = gG
		ca = dp
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ
	gH = m.G1
	if aJ == 1 {
		goto cU
	}
	gI = 27538
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gH + gI
	kH = m.G9
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = m.Env.PyErr_Format(m, kI, gH+52812, b+16)
	a = m.M
	b9 = gG
	ca = dp
	goto k
cU:
	gI = 124857
	goto cV
cQ:
	gQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gQ {
		goto a2
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gR
	if gR != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a2:
	kK = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(kK)+112))
	as = m.T0[ds].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if as == 0 {
		hx = 0
		goto aw
	}
	aM = m.T0[ds].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if aM == 0 {
		hx = 1
		goto aw
	}
	gS = 0
	kL = m.T0[ds].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	kM = Fn8900(m, kL, 2)
	a = m.M
	if !(gS <= kM) {
		hD = t
		hE = aM
		hF = gS
		goto av
	}
	gT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gT {
		n = as
		N = aM
		goto j
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gU
	if gU != 0 {
		n = as
		N = aM
		goto j
	}
	gV = as
	gW = t
	gX = aM
	goto ar
bf:
	kQ = m.Env.PyObject_GetAttr(m, n, g2)
	a = m.M
	S = kQ
	goto bg
a3:
	goto bM
bh:
	g7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g7 == 0 {
		goto cW
	}
	kT = m.G22
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = m.Env.PyErr_GivenExceptionMatches(m, g7, kU)
	a = m.M
	if kV == 0 {
		goto a3
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cW:
	g8 = Fn8739(m, du)
	a = m.M
	if g8 == 0 {
		goto a3
	}
	O = g8
	goto as
bi:
	kZ = m.Env.PyObject_GetAttr(m, O, g9)
	a = m.M
	ap = kZ
	goto bj
bk:
	hb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hb {
		goto a4
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hc
	if hc != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a4:
	hd = m.Env.PyObject_IsInstance(m, S, ap)
	a = m.M
	if hd == -1 {
		he = 0
		dx = ap
		dy = S
		dz = he
		dA = he
		dB = dt
		goto at
	}
	hf = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hf {
		goto a5
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hg
	if hg != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a5:
	hh = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hh {
		goto a6
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hi
	if hi != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
a6:
	if hd == 0 {
		c = N
		d = n
		J = aI
		goto h
	}
	k0 = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[249])))
	k1 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(k1)+72))
	if hk == 0 {
		goto cX
	}
	k2 = m.T0[hk].(func(*base.Module, int32, int32) int32)(m, n, hj)
	a = m.M
	z = k2
cY:
	hl = 2816
	if z == 0 {
		dw = hl
		goto P
	}
	hm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hm {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = hm + 1
cZ:
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = hn
	k4 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = z
	b7 = m.Env.PyObject_VectorcallMethod(m, k5, b+208, int32(-2147483647), hn)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ho {
		goto ab
	}
	dv = ho + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dv
	if dv != 0 {
		hq = dv
		goto c0
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hp {
		goto ab
	}
	hq = hp
c0:
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hr
	if hr != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ab:
	if b7 == 0 {
		dw = hl
		goto P
	}
	hs = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hs {
		c = N
		d = n
		J = aI
		goto h
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = ht
	if ht != 0 {
		c = N
		d = n
		J = aI
		goto h
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	c = N
	d = n
	J = aI
	goto h
cX:
	k3 = m.Env.PyObject_GetAttr(m, n, hj)
	a = m.M
	z = k3
	goto cY
bK:
	hB = 124857
	goto bL
}
func Fn10726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bw, iH, b, dt, du, b5, b6, dv, b7, dw, b8, dx, b9, iI, iJ, dy int32
	var bx, dz, ca, dA, iK, dB, iL, dC, cb, iM, by, iN, iO, iP, bz, dD int32
	var dE, bA, dF, dG, bB, dH, cc, cd, ce, dI, bC, dJ, cf, iQ, dK, iR int32
	var dL, J, bD, n, v, dM, ah, iS, dN, dO, dP, iT, iU, iV, bE, dQ int32
	var dR, bF, dS, dT, dU, dV, iW, cg, iX, aN, dW, dX, iY, iZ, i0, dY int32
	var A, i1, dZ, i2, d0, i3, i4, B, ai, d1, d2, i5, i6, ch, ci, d3 int32
	var d4, d5, d6, d7, aj, d8, aO, d9, t, ea, eb, ec, ed, ee, i7, i8 int32
	var ef, eg, eh, ei, ej, bG, ak, i9, ek, cj, ja, ck, bH, bI, bJ, el int32
	var e, bK, aP, em, bL, i, g, h, c, C, jb, jc, en, jd, cl, eo int32
	var cm, ep, cn, eq, co, er, es, je, jf, jg, aQ, et, eu, ev, jh, cp int32
	var ji, aR, ew, ex, jj, jk, jl, ey, D, jm, jn, aS, aT, ez, eA, cq int32
	var cr, eB, eC, ab, K, bM, bN, eD, u, eE, eF, eG, eH, cs, eI, jo int32
	var ct, jp, aU, eJ, eK, jq, jr, js, eL, w, jt, eM, ju, eN, jv, jw int32
	var ac, aV, p, eO, cu, jx, jy, jz, jA, eP, jB, eQ, jC, jD, ad, eR int32
	var jE, jF, jG, eS, eT, cv, jH, jI, jJ, L, eU, jK, jL, jM, jN, eV int32
	var jO, jP, jQ, eW, eX, eY, jR, jS, jT, cw, cx, eZ, e0, e1, e2, aW int32
	var cy, e3, e4, q, e5, e6, e7, e8, e9, fa, jU, fb, jV, fc, jW, fd int32
	var jX, jY, j, jZ, j0, j1, j2, fe, ff, fg, ae, fh, j3, cz, fi, j4 int32
	var j5, r, j6, fj, j7, fk, j8, j9, fl, fm, fn, fo, fp, fq, cA, cB int32
	var cC, bO, bP, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, d int32
	var bQ, fD, fE, fF, ka, cD, kb, aX, fG, fH, kc, kd, ke, fI, k, fJ int32
	var fK, kf, fL, kg, fM, fN, kh, fO, ki, fP, kj, kk, N, kl, aY, fQ int32
	var km, cE, kn, aZ, fR, fS, ko, kp, kq, kr, ks, fT, E, kt, fU, ku int32
	var fV, kv, kw, al, kx, fW, fX, fY, fZ, f0, f1, ky, bR, kz, f2, kA int32
	var kB, a0, kC, f3, kD, f4, f5, kE, f6, kF, kG, O, kH, f7, kI, cF int32
	var kJ, a1, f8, f9, kK, kL, kM, kN, kO, ga, F, kP, gb, kQ, gc, kR int32
	var kS, am, kT, gd, ge, gf, gg, gh, gi, kU, gj, kV, gk, kW, kX, a2 int32
	var kY, kZ, gl, gm, gn, gp, k0, cG, k1, a3, gq, gr, k2, k3, k4, k5 int32
	var k6, gs, a4, gt, k7, gu, gv, cH, cI, cJ, l, f, gw, k8, cK, k9 int32
	var a5, gx, gy, la, lb, lc, gz, af, gA, gB, gC, gD, gE, gF, ld, gG int32
	var le, gH, lf, lg, lh, li, gI, gJ, gK, lj, cL, lk, a6, gL, gM, ll int32
	var lm, ln, gN, s, o, lo, lp, lq, lr, ls, lt, lu, gO, lv, gP, lw int32
	var lx, z, gQ, ly, lz, lA, lB, lC, cM, lD, lE, lF, lG, lH, lI, gR int32
	var gS, gT, lJ, gU, lK, gV, cN, lL, lM, gW, lN, lO, lP, lQ, gX, gY int32
	var gZ, g0, g1, g2, g3, g4, x, lR, g5, lS, g6, lT, lU, bS, G, g7 int32
	var g8, lV, g9, lW, ha, lX, lY, ag, hb, hc, hd, he, hf, hg, hh, hi int32
	var hj, lZ, hk, hl, hm, hn, cO, cP, cQ, cR, cS, bT, ho, hp, hq, cT int32
	var hr, hs, ht, hu, hv, hw, cU, cV, hx, hy, cW, cX, cY, cZ, c0, c1 int32
	var c2, c3, c4, c5, c6, bU, bV, bW, bX, bY, bZ, hz, hA, hB, hC, hD int32
	var hE, hF, hG, hH, P, Q, H, R, S, T, U, V, W, hI, hJ, I int32
	var c7, c8, a7, c9, da, db, dc, dd, de, df, dg, dh, hK, hL, di, dj int32
	var dk, dl, dm, dn, do, dp, dq, dr, ds, b0, hM, hN, hO, hP, hQ, hR int32
	var hS, hT, hU, hV, hW, hX, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, an, ao, ap, aq, ar, as, at, au, av, aw, ax, hY, hZ, bk int32
	var bl, X, bm, bn, bo, Y, bp, bq, br, bs, Z, h0, h1, h2, h3, h4 int32
	var h5, h6, b1, h7, h8, h9, ia, ib, ic, ay, az, aA, aB, aC, aD, aE int32
	var id, ie, ig, ih, ii, ij, ik, il, im, aF, aG, aH, aI, aJ, aK, bt int32
	var aL, aM, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA int32
	var aa, y, b2, iB, iC, b3, iD, iE, b4, iF, iG, bu, bv int32
	var l4, l5 int64
	_, _, _ = iP, iS, iV
	bw = 0
	iH = m.G0
	b = iH - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	dt = m.G1
	l4 = *(*int64)(unsafe.Add(a, uint32(dt)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l4
	l5 = *(*int64)(unsafe.Add(a, uint32(dt)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l5
	du = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == bw {
		goto S
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b5 < 0 {
		goto m
	}
	if b5 == 0 {
		goto S
	}
	switch l2 {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto a9
	default:
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 16260
	iS = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto bb
	}
	dN = ah + 6718
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dN
	if l2 < 1 {
		goto bd
	}
	dO = 3
be:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dO
	if l2 < 1 {
		goto bf
	}
	dP = ah + 27538
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dP
	iT = m.G15
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = m.Env.PyErr_Format(m, iU, ah+124398, b)
	a = m.M
f:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bE == 0 {
		goto n
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dQ {
		goto n
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = dR
	if dR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
n:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bF == 0 {
		goto o
	}
	dS = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dS {
		goto o
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = dT
	if dT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
o:
	dU = m.G1
	Fn10566(m, dU+16236, 383, dU+2275)
	a = m.M
	bu = 0
	bv = b
g:
	m.G0 = bv + 96
	return bu
e:
	b2 = *(*int32)(unsafe.Add(a, uint32(y)+80))
	if b2 == 0 {
		goto p
	}
	iB = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iB {
		goto p
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = iC
	if iC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
p:
	b3 = *(*int32)(unsafe.Add(a, uint32(y)+84))
	if b3 == 0 {
		goto q
	}
	iD = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < iD {
		goto q
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = iE
	if iE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
q:
	b4 = *(*int32)(unsafe.Add(a, uint32(y)+88))
	if b4 == 0 {
		bu = aa
		bv = y
		goto g
	}
	iF = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < iF {
		bu = aa
		bv = y
		goto g
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = iG
	if iG != 0 {
		bu = aa
		bv = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	bu = aa
	bv = y
	goto g
bh:
	dV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[262])))
	cg = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[263])))
	iX = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, iW, cg, iX)
	a = m.M
	if aN == 0 {
		goto bi
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dW {
		A = aN
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dW + 1
	A = aN
W:
	i1 = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[264])))
	i2 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(i2)+72))
	if d0 == 0 {
		goto bj
	}
	i3 = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, A, dZ)
	a = m.M
	B = i3
bk:
	if B != 0 {
		goto bl
	}
	ai = 0
	cW = A
	cX = ai
	cY = ai
	cZ = ai
	c0 = 389
	c1 = ai
	c2 = ai
	c3 = ai
X:
	c4 = 0
	b0 = cW
	hM = cX
	hN = c4
	hO = cY
	hP = cZ
	hQ = c4
	hR = c0
	hS = c1
	hT = c2
	hU = c3
	hV = c4
bm:
	hW = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hW {
		goto Y
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = hX
	if hX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
Y:
	a8 = hM
	a9 = hN
	ba = hO
	bb = hS
	bc = hP
	bd = hQ
	be = hR
	bf = hT
	bg = hU
	bh = 0
	bi = hV
r:
	if bg == 0 {
		bk = a8
		bl = b
		X = a9
		bm = ba
		bn = bb
		bo = bc
		Y = bd
		bp = v
		bq = be
		br = bf
		bs = bh
		Z = bi
		goto h
	}
	an = a8
	ao = a9
	ap = ba
	aq = bb
	ar = bc
	as = bd
	at = be
	au = bf
	av = bg
	aw = bh
	ax = bi
s:
	hY = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hY {
		bk = an
		bl = b
		X = ao
		bm = ap
		bn = aq
		bo = ar
		Y = as
		bp = v
		bq = at
		br = au
		bs = aw
		Z = ax
		goto h
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hZ
	if hZ != 0 {
		bk = an
		bl = b
		X = ao
		bm = ap
		bn = aq
		bo = ar
		Y = as
		bp = v
		bq = at
		br = au
		bs = aw
		Z = ax
		goto h
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	bk = an
	bl = b
	X = ao
	bm = ap
	bn = aq
	bo = ar
	Y = as
	bp = v
	bq = at
	br = au
	bs = aw
	Z = ax
h:
	if X == 0 {
		goto t
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < h0 {
		goto t
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = h1
	if h1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
t:
	if Y == 0 {
		goto u
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < h2 {
		goto u
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = h3
	if h3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
u:
	if Z == 0 {
		goto v
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < h4 {
		goto v
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = h5
	if h5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
v:
	h6 = m.G1
	Fn10566(m, h6+16236, bq, h6+2275)
	a = m.M
	ie = bk
	ig = bl
	ih = bm
	ii = bn
	ij = bo
	ik = bp
	il = br
	im = bs
bn:
	aF = ie
	aG = 0
	aH = ig
	aI = ih
	aJ = ii
	aK = ij
	bt = ik
	aL = il
	aM = im
Z:
	in = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < in {
		goto aa
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = io
	if io != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aa:
	if aF == 0 {
		goto w
	}
	ip = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ip {
		goto w
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iq
	if iq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
w:
	if aJ == 0 {
		goto x
	}
	ir = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ir {
		goto x
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = is
	if is != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
x:
	if aI == 0 {
		goto y
	}
	it = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < it {
		goto y
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iu
	if iu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
y:
	if aK == 0 {
		goto z
	}
	iv = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < iv {
		goto z
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = iw
	if iw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
z:
	if aL == 0 {
		goto A
	}
	ix = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ix {
		goto A
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = iy
	if iy != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
A:
	if aM == 0 {
		aa = aG
		y = aH
		goto e
	}
	iz = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < iz {
		aa = aG
		y = aH
		goto e
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = iA
	if iA != 0 {
		aa = aG
		y = aH
		goto e
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	aa = aG
	y = aH
	goto e
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	v = m.Env.PyDict_New(m)
	a = m.M
	if v != 0 {
		goto bh
	}
	dM = m.G1
	Fn10566(m, dM+16236, 388, dM+2275)
	a = m.M
	aa = 0
	y = b
	goto e
S:
	switch l2 + -1 {
	case 0:
		cc = bw
		cd = 0
		goto ab
	case 1:
		dG = bw
		goto ac
	case 2:
		goto bo
	default:
		goto ba
	}
m:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bz == 0 {
		goto f
	}
	dD = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dD {
		goto f
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = dE
	if dE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	goto f
T:
	b9 = 0
	iI = m.G1
	iJ = Fn10684(m, l3, l1+l2<<2, b+64, b9, b+80, l2, b5, iI+16260, b9)
	a = m.M
	if iJ < b9 {
		goto m
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dy != 0 {
		ca = dy
		goto bp
	}
	bx = *(*int32)(unsafe.Add(a, uint32(du)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dz {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dz + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bx
	ca = bx
bp:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dA != 0 {
		cb = dA
		goto br
	}
	iK = m.G5
	dB = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < dB {
		goto bs
	}
	iL = m.G5
	*(*int32)(unsafe.Add(a, uint32(iL))) = dB + 1
bs:
	dC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dC
	cb = dC
br:
	if l2 != 0 {
		J = cb
		bD = ca
		goto i
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if iM != 0 {
		J = cb
		bD = ca
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	by = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = by + 16260
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = by + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = by + 124857
	iN = m.G15
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	iP = m.Env.PyErr_Format(m, iO, by+124398, b+32)
	a = m.M
	goto m
U:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dx = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dx {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dx + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b8
	goto T
V:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dw {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dw + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b7
	goto U
a9:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < dv {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = dv + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b6
	goto V
ab:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	dI = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dI {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = dI + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ce
	if cd != 0 {
		cf = cd
		goto bx
	}
	bC = *(*int32)(unsafe.Add(a, uint32(du)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dJ {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dJ + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bC
	cf = bC
bx:
	if cc != 0 {
		J = cc
		bD = cf
		goto i
	}
	iQ = m.G5
	dK = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < dK {
		goto bz
	}
	iR = m.G5
	*(*int32)(unsafe.Add(a, uint32(iR))) = dK + 1
bz:
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dL
	J = dL
	bD = cf
	goto i
ac:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dH {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = dH + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bB
	cc = dG
	cd = bB
	goto ab
bo:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dF {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dF + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bA
	dG = bA
	goto ac
bb:
	dN = ah + 7192
	goto bc
bd:
	dO = 1
	goto be
bf:
	dP = ah + 124857
	goto bg
d:
	id = m.G1
	Fn10566(m, id+16236, az, id+2275)
	a = m.M
	ie = ay
	ig = b
	ih = aA
	ii = aB
	ij = aC
	ik = v
	il = aD
	im = aE
	goto bn
ad:
	ic = 0
	ay = h7
	az = h8
	aA = h9
	aB = ia
	aC = ib
	aD = ic
	aE = ic
	goto d
B:
	b1 = 0
	h7 = b1
	h8 = 389
	h9 = b1
	ia = b1
	ib = b1
	goto ad
bi:
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto bC
	}
	iY = m.G22
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.Env.PyErr_GivenExceptionMatches(m, dX, iZ)
	a = m.M
	if i0 == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bC:
	dY = Fn10572(m, cg)
	a = m.M
	if dY == 0 {
		goto B
	}
	A = dY
	goto W
bj:
	i4 = m.Env.PyObject_GetAttr(m, A, dZ)
	a = m.M
	B = i4
	goto bk
ae:
	bj = 0
	an = d
	ao = bj
	ap = g
	aq = h
	ar = c
	as = bj
	at = 390
	au = bj
	av = e
	aw = bj
	ax = bj
	goto s
bD:
	a8 = dj
	a9 = dk
	ba = dl
	bb = dq
	bc = dm
	bd = do
	be = dp
	bf = dn
	bg = dr
	bh = 0
	bi = ds
	goto r
af:
	if di == 0 {
		goto bD
	}
	b0 = di
	hM = dj
	hN = dk
	hO = dl
	hP = dm
	hQ = do
	hR = dp
	hS = dq
	hT = dn
	hU = dr
	hV = ds
	goto bm
C:
	hK = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hK {
		goto ag
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hL
	if hL != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ag:
	di = c7
	dj = c8
	dk = dg
	dl = c9
	dm = da
	dn = dd
	do = df
	dp = db
	dq = dc
	dr = de
	ds = dh
	goto af
a:
	hI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hI {
		goto ah
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hJ
	if hJ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ah:
	I = 0
	if R == I {
		di = P
		dj = Q
		dk = I
		dl = S
		dm = T
		dn = I
		do = I
		dp = U
		dq = V
		dr = W
		ds = I
		goto af
	}
	c7 = P
	c8 = Q
	a7 = R
	c9 = S
	da = T
	db = U
	dc = V
	dd = I
	de = W
	df = I
	dg = I
	dh = I
	goto C
ai:
	hH = 0
	P = hH
	Q = hA
	H = hB
	R = hH
	S = hC
	T = hD
	U = hE
	V = hF
	W = hG
	goto a
aj:
	hA = d
	hB = N
	hC = hz
	hD = c
	hE = 394
	hF = k
	hG = e
	goto ai
j:
	bZ = 0
	a8 = d
	a9 = bZ
	ba = bU
	bb = bV
	bc = bW
	bd = bZ
	be = bX
	bf = bY
	bg = e
	bh = bZ
	bi = bZ
	goto r
D:
	bU = c5
	bV = k
	bW = c
	bX = c6
	bY = 0
	goto j
bl:
	d1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d1 {
		goto ak
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d2
	if d2 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ak:
	i5 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	i6 = m.G12
	if i5 == i6 {
		goto bE
	}
	d7 = -2147483647
	aj = 0
	d8 = b + 68
	aO = B
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	d9 = 0
	t = Fn10563(m, aO, d8, d7, d9)
	a = m.M
	if aj == d9 {
		goto E
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ea {
		goto E
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eb
	if eb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
E:
	ec = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ec {
		goto al
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ed
	if ed != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
al:
	if t == 0 {
		goto B
	}
	ee = *(*int32)(unsafe.Add(a, uint32(t)+4))
	i7 = m.G14
	if ee == i7 {
		goto bG
	}
	i8 = m.G13
	if ee != i8 {
		goto bH
	}
bG:
	ef = *(*int32)(unsafe.Add(a, uint32(t)))
	if ef <= 1073741823 {
		goto bI
	}
	e = t
	bK = 0
	aP = 0
F:
	em = b + 68
	bL = 0
	i = bL
	g = bL
	h = bL
	c = bL
	C = bK
G:
	if aP != 0 {
		goto bJ
	}
	jb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jc = m.G14
	en = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if jb != jc {
		goto bK
	}
	if en <= C {
		goto k
	}
	jd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(jd+C<<2)))
	eo = *(*int32)(unsafe.Add(a, uint32(cl)))
	if eo < 1073741824 {
		cn = cl
		eq = eo
		goto am
	}
	co = cl
an:
	d = co
	bQ = C + 1
bL:
	if i == 0 {
		goto H
	}
	fD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fD {
		goto H
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fE
	if fE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	fF = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[262])))
	cD = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[265])))
	kb = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, ka, cD, kb)
	a = m.M
	if aX == 0 {
		goto bM
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fG {
		k = aX
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fG + 1
	k = aX
ao:
	if h == 0 {
		goto I
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fJ {
		goto I
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fK
	if fK != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	kf = m.G5
	fL = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < fL {
		goto bN
	}
	kg = m.G5
	*(*int32)(unsafe.Add(a, uint32(kg))) = fL + 1
bN:
	if g == 0 {
		goto J
	}
	fM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fM {
		goto J
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fN
	if fN != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	kh = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[266])))
	ki = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(ki)+72))
	if fP == 0 {
		goto bO
	}
	kj = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, d, fO)
	a = m.M
	N = kj
bP:
	kl = m.G5
	if N != 0 {
		goto bQ
	}
	aY = 0
	an = d
	ao = aY
	ap = kl
	aq = k
	ar = c
	as = aY
	at = 394
	au = aY
	av = e
	aw = aY
	ax = aY
	goto s
bE:
	ch = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(B)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < d3 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = d3 + 1
bR:
	d4 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < d4 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = d4 + 1
bS:
	d5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d5 {
		goto ap
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d6
	if d6 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ap:
	d7 = 2
	aj = ci
	d8 = b + 64
	aO = ch
	goto bF
aq:
	if 1073741823 < ck {
		e = bH
		bK = bI
		aP = bJ
		goto F
	}
	el = ck + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = el
	if el != 0 {
		e = bH
		bK = bI
		aP = bJ
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	e = bH
	bK = bI
	aP = bJ
	goto F
bH:
	ei = 389
	ej = 0
	bG = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if bG != 0 {
		goto bT
	}
	ak = 0
	P = ak
	Q = ej
	H = t
	R = ak
	S = ak
	T = ak
	U = ei
	V = ak
	W = ak
	goto a
bI:
	eg = ef + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = eg
	eh = 0
	ck = eg
	bH = t
	bI = eh
	bJ = eh
	goto aq
bT:
	i9 = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(i9)+112))
	if ek == 0 {
		cj = 0
		hA = ej
		hB = t
		hC = cj
		hD = cj
		hE = ei
		hF = cj
		hG = bG
		goto ai
	}
	ja = *(*int32)(unsafe.Add(a, uint32(t)))
	ck = ja
	bH = bG
	bI = -1
	bJ = ek
	goto aq
ar:
	cW = O
	cX = d
	cY = hy
	cZ = c
	c0 = 396
	c1 = k
	c2 = 0
	c3 = e
	goto X
as:
	c5 = hx
	c6 = 399
	goto D
K:
	bU = l
	bV = f
	bW = cU
	bX = cV
	bY = 0
	goto j
at:
	cU = c
	cV = 401
	goto K
au:
	c7 = hr
	c8 = d
	a7 = hs
	c9 = l
	da = c
	db = ht
	dc = f
	dd = 0
	de = e
	df = hu
	dg = hv
	dh = hw
	goto C
av:
	cT = 0
	hr = cT
	hs = hp
	ht = hq
	hu = cT
	hv = cT
	hw = 0
	goto au
aw:
	cU = c
	cV = 405
	goto K
ax:
	P = 0
	Q = d
	H = o
	R = s
	S = l
	T = c
	U = 405
	V = f
	W = e
	goto a
l:
	ho = 0
	hr = o
	hs = s
	ht = bT
	hu = ho
	hv = ho
	hw = gQ
	goto au
ay:
	bT = 405
	goto l
L:
	P = cO
	Q = d
	H = cP
	R = cQ
	S = l
	T = cR
	U = cS
	V = f
	W = e
	goto a
bU:
	hj = 0
	lZ = m.Env.PyDict_SetItem(m, v, ag, G)
	a = m.M
	if hj <= lZ {
		goto bV
	}
	cO = G
	cP = ag
	cQ = hj
	cR = x
	cS = 407
	goto L
az:
	cW = hb
	cX = hc
	cY = hd
	cZ = hf
	c0 = hg
	c1 = he
	c2 = hh
	c3 = hi
	goto X
k:
	et = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < et {
		goto aA
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eu
	if eu != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aA:
	ev = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[262])))
	cp = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[267])))
	ji = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, jh, cp, ji)
	a = m.M
	if aR == 0 {
		goto bW
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ew {
		D = aR
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ew + 1
	D = aR
aB:
	jm = *(*int32)(unsafe.Add(a, uint32(D)+4))
	jn = m.G12
	if jm == jn {
		goto bX
	}
	ab = D
	K = 0
	bM = -2147483647
	bN = em
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	eD = 0
	u = Fn10563(m, ab, bN, bM, eD)
	a = m.M
	if K == eD {
		goto N
	}
	eE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eE {
		goto N
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eF
	if eF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
N:
	eG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eG {
		goto aC
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eH
	if eH != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aC:
	cs = 0
	if u != 0 {
		goto bY
	}
	ay = i
	az = 409
	aA = g
	aB = h
	aC = c
	aD = 0
	aE = cs
	goto d
bJ:
	er = m.T0[aP].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if er != 0 {
		d = er
		bQ = C
		goto bL
	}
	es = m.Env.PyErr_Occurred(m)
	a = m.M
	if es == 0 {
		goto k
	}
	je = m.G25
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = Fn10594(m, es, jf)
	a = m.M
	if jg != 0 {
		goto bZ
	}
	aQ = 0
	an = i
	ao = aQ
	ap = g
	aq = h
	ar = c
	as = aQ
	at = 389
	au = aQ
	av = e
	aw = aQ
	ax = aQ
	goto s
am:
	*(*int32)(unsafe.Add(a, uint32(cn))) = eq + 1
	co = cn
	goto an
bK:
	if en <= C {
		goto k
	}
	cm = *(*int32)(unsafe.Add(a, uint32(e+16+C<<2)))
	ep = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ep {
		co = cm
		goto an
	}
	cn = cm
	eq = ep
	goto am
bZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
aD:
	h7 = i
	h8 = 409
	h9 = g
	ia = h
	ib = c
	goto ad
bW:
	ex = m.Env.PyErr_Occurred(m)
	a = m.M
	if ex == 0 {
		goto b0
	}
	jj = m.G22
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = m.Env.PyErr_GivenExceptionMatches(m, ex, jk)
	a = m.M
	if jl == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	ey = Fn10572(m, cp)
	a = m.M
	if ey == 0 {
		goto aD
	}
	D = ey
	goto aB
bX:
	aS = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ez {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ez + 1
b1:
	eA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eA {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = eA + 1
b2:
	cq = 2
	cr = b + 64
	eB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eB {
		ab = aS
		K = aT
		bM = cq
		bN = cr
		goto M
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eC
	if eC != 0 {
		ab = aS
		K = aT
		bM = cq
		bN = cr
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	ab = aS
	K = aT
	bM = cq
	bN = cr
	goto M
bY:
	eI = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[262])))
	ct = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[268])))
	jp = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, jo, ct, jp)
	a = m.M
	if aU == 0 {
		goto b3
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eJ {
		w = aU
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = eJ + 1
	w = aU
aE:
	jt = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[269])))
	ju = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(ju)+72))
	if eN == 0 {
		goto b4
	}
	jv = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, n, eM)
	a = m.M
	ac = jv
b5:
	if ac != 0 {
		goto b6
	}
	hb = w
	hc = i
	hd = g
	he = h
	hf = c
	hg = 411
	hh = u
	hi = 0
	goto az
b3:
	eK = m.Env.PyErr_Occurred(m)
	a = m.M
	if eK == 0 {
		goto aF
	}
	jq = m.G22
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = m.Env.PyErr_GivenExceptionMatches(m, eK, jr)
	a = m.M
	if js != 0 {
		goto b7
	}
	ay = i
	az = 410
	aA = g
	aB = h
	aC = c
	aD = u
	aE = cs
	goto d
aF:
	eL = Fn10572(m, ct)
	a = m.M
	if eL != 0 {
		w = eL
		goto aE
	}
	ay = i
	az = 410
	aA = g
	aB = h
	aC = c
	aD = u
	aE = cs
	goto d
b7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
b4:
	jw = m.Env.PyObject_GetAttr(m, n, eM)
	a = m.M
	ac = jw
	goto b5
b6:
	aV = 412
	p = m.Env.PyDict_New(m)
	a = m.M
	if p != 0 {
		goto b8
	}
	eO = 0
	fr = aV
	fs = eO
	ft = eO
b9:
	fu = fr
	fv = fs
	fw = 0
	fx = ft
ca:
	fy = fu
	fz = 0
	fA = fv
	fB = fw
	fC = fx
cb:
	c7 = w
	c8 = i
	a7 = ac
	c9 = g
	da = c
	db = fy
	dc = h
	dd = u
	de = fz
	df = fA
	dg = fB
	dh = fC
	goto C
b8:
	cu = 0
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[270])))
	jz = m.Env.PyDict_SetItem(m, p, jy, bD)
	a = m.M
	if jz < cu {
		bO = aV
		bP = cu
		goto O
	}
	jA = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[271])))
	jB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(jB)+72))
	if eQ == 0 {
		goto cc
	}
	jC = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, n, eP)
	a = m.M
	ad = jC
cd:
	if ad != 0 {
		goto ce
	}
	bO = 413
	bP = cu
O:
	fr = bO
	fs = p
	ft = bP
	goto b9
cc:
	jD = m.Env.PyObject_GetAttr(m, n, eP)
	a = m.M
	ad = jD
	goto cd
ce:
	eR = 0
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[271])))
	jG = m.Env.PyDict_SetItem(m, p, jF, ad)
	a = m.M
	if eR <= jG {
		goto cf
	}
	cA = aV
	cB = eR
	cC = ad
aG:
	fy = cA
	fz = cB
	fA = p
	fB = 0
	fC = cC
	goto cb
cf:
	eS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eS {
		goto aH
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eT
	if eT != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aH:
	cv = 0
	jH = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[272])))
	jJ = m.Env.PyDict_SetItem(m, p, jI, u)
	a = m.M
	if jJ < cv {
		bO = aV
		bP = cv
		goto O
	}
	L = m.Env.PyDict_New(m)
	a = m.M
	if L == 0 {
		bO = 415
		bP = cv
		goto O
	}
	eU = 0
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[273])))
	jM = m.G17
	jN = m.Env.PyDict_SetItem(m, L, jL, jM)
	a = m.M
	if !(eU <= jN) {
		cA = 415
		cB = eU
		cC = L
		goto aG
	}
	eV = 0
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[274])))
	jQ = m.Env.PyDict_SetItem(m, p, jP, L)
	a = m.M
	if !(eV <= jQ) {
		cA = aV
		cB = eV
		cC = L
		goto aG
	}
	eW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eW {
		goto aI
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eX
	if eX != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aI:
	eY = 0
	jR = Fn10727(m, p, v)
	a = m.M
	if !(eY <= jR) {
		fu = 416
		fv = 0
		fw = p
		fx = eY
		goto ca
	}
	jS = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jT = m.G12
	if jS == jT {
		goto cg
	}
	aW = w
	cy = 0
	e3 = -2147483647
	e4 = em
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	q = Fn10563(m, aW, e4, e3, p)
	a = m.M
	Fn10537(m, cy)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < e5 {
		goto aJ
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = e6
	if e6 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aJ:
	e7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e7 {
		goto aK
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e8
	if e8 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aK:
	e9 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < e9 {
		goto aL
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fa
	if fa != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aL:
	if q != 0 {
		goto ci
	}
	ay = i
	az = 410
	aA = g
	aB = h
	aC = c
	aD = u
	aE = 0
	goto d
cg:
	cw = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < eZ {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = eZ + 1
cj:
	e0 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < e0 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = e0 + 1
ck:
	e1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e1 {
		goto aM
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e2
	if e2 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aM:
	aW = cw
	cy = cx
	e3 = 2
	e4 = b + 64
	goto ch
ci:
	jU = m.G5
	if J == jU {
		goto cl
	}
	fb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fb {
		r = J
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = fb + 1
	r = J
b:
	j6 = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[275])))
	j7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(j7)+76))
	if fk == 0 {
		goto cm
	}
	j8 = m.T0[fk].(func(*base.Module, int32, int32, int32) int32)(m, q, fj, r)
	a = m.M
	fl = j8
cn:
	fm = 0
	if fm <= fl {
		goto co
	}
	fn = 0
	a8 = i
	a9 = fn
	ba = g
	bb = h
	bc = c
	bd = fm
	be = 418
	bf = u
	bg = r
	bh = q
	bi = fn
	goto r
cl:
	jV = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[275])))
	jW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(jW)+72))
	if fd == 0 {
		goto cp
	}
	jX = m.T0[fd].(func(*base.Module, int32, int32) int32)(m, n, fc)
	a = m.M
	j = jX
cq:
	if j != 0 {
		goto cr
	}
	ay = i
	az = 418
	aA = g
	aB = h
	aC = c
	aD = u
	aE = q
	goto d
cp:
	jY = m.Env.PyObject_GetAttr(m, n, fc)
	a = m.M
	j = jY
	goto cq
cr:
	jZ = m.G18
	if j == jZ {
		goto aN
	}
	j0 = m.G17
	if j == j0 {
		goto aN
	}
	j1 = m.G5
	if j != j1 {
		goto cs
	}
aN:
	j2 = m.G18
	fg = base.B2i32(j == j2)
ct:
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if fg != 0 {
		goto cu
	}
	if 1073741823 < ae {
		goto aO
	}
	fh = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fh
	if fh != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aO:
	j3 = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[276])))
	fi = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fi {
		r = cz
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fi + 1
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[276])))
	r = j5
	goto b
cs:
	fe = 0
	ff = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if fe <= ff {
		fg = ff
		goto ct
	}
	bk = i
	bl = b
	X = j
	bm = g
	bn = h
	bo = c
	Y = 0
	bp = v
	bq = 418
	br = u
	bs = q
	Z = fe
	goto h
cu:
	if 1073741823 < ae {
		r = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ae + 1
	if ae == 1073741823 {
		r = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		r = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	r = j
	goto b
cm:
	j9 = m.Env.PyObject_SetAttr(m, q, fj, r)
	a = m.M
	fl = j9
	goto cn
co:
	fo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fo {
		goto aP
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fp
	if fp != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aP:
	fq = *(*int32)(unsafe.Add(a, uint32(q)))
	if !(fq <= 1073741823) {
		aF = i
		aG = q
		aH = b
		aI = g
		aJ = h
		aK = c
		bt = v
		aL = u
		aM = q
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = fq + 1
	aF = i
	aG = q
	aH = b
	aI = g
	aJ = h
	aK = c
	bt = v
	aL = u
	aM = q
	goto Z
bM:
	fH = m.Env.PyErr_Occurred(m)
	a = m.M
	if fH == 0 {
		goto cv
	}
	kc = m.G22
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	ke = m.Env.PyErr_GivenExceptionMatches(m, fH, kd)
	a = m.M
	if ke == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	fI = Fn10572(m, cD)
	a = m.M
	if fI == 0 {
		goto ae
	}
	k = fI
	goto ao
bO:
	kk = m.Env.PyObject_GetAttr(m, d, fO)
	a = m.M
	N = kk
	goto bP
bQ:
	fQ = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[262])))
	cE = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[263])))
	kn = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, km, cE, kn)
	a = m.M
	if aZ == 0 {
		goto cw
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fR {
		E = aZ
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fR + 1
	E = aZ
aQ:
	kt = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[277])))
	ku = *(*int32)(unsafe.Add(a, uint32(E)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(ku)+72))
	if fV == 0 {
		goto cx
	}
	kv = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, E, fU)
	a = m.M
	al = kv
cy:
	kx = m.G5
	if al != 0 {
		goto cz
	}
	P = 0
	Q = d
	H = N
	R = E
	S = kx
	T = c
	U = 394
	V = k
	W = e
	goto a
cw:
	fS = m.Env.PyErr_Occurred(m)
	a = m.M
	if fS == 0 {
		goto cA
	}
	ko = m.G22
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = m.G5
	kr = m.Env.PyErr_GivenExceptionMatches(m, fS, kp)
	a = m.M
	if kr == 0 {
		hz = kq
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cA:
	ks = m.G5
	fT = Fn10572(m, cE)
	a = m.M
	if fT == 0 {
		hz = ks
		goto aj
	}
	E = fT
	goto aQ
cx:
	kw = m.Env.PyObject_GetAttr(m, E, fU)
	a = m.M
	al = kw
	goto cy
cz:
	fW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fW {
		goto aR
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fX
	if fX != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aR:
	fY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fY {
		goto aS
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fZ
	if fZ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aS:
	f0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < f0 {
		goto aT
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = f1
	if f1 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aT:
	ky = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(ky)+72))
	if N == al {
		goto cB
	}
	kz = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[266])))
	if bR == 0 {
		goto cC
	}
	kA = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, d, f2)
	a = m.M
	a0 = kA
cD:
	kC = m.G5
	if a0 != 0 {
		goto cE
	}
	c5 = kC
	c6 = 395
	goto D
c:
	gw = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[262])))
	cK = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[278])))
	k9 = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, k8, cK, k9)
	a = m.M
	if a5 == 0 {
		goto cF
	}
	gx = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gx {
		af = a5
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = gx + 1
	af = a5
aU:
	gA = m.Env.PyObject_IsInstance(m, f, af)
	a = m.M
	if gA != -1 {
		goto cG
	}
	hp = af
	hq = 401
	goto av
P:
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	l = cI
	f = cJ
	goto c
cB:
	kE = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[279])))
	if bR == 0 {
		goto cH
	}
	kF = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, d, f6)
	a = m.M
	O = kF
cI:
	kH = m.G5
	if O != 0 {
		goto cJ
	}
	c5 = kH
	c6 = 396
	goto D
cC:
	kB = m.Env.PyObject_GetAttr(m, d, f2)
	a = m.M
	a0 = kB
	goto cD
cE:
	f3 = *(*int32)(unsafe.Add(a, uint32(k)))
	kD = m.G5
	if 1073741823 < f3 {
		l = kD
		f = a0
		goto c
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = f4
	f5 = m.G5
	if f4 == 0 {
		cH = k
		cI = f5
		cJ = a0
		goto P
	}
	l = f5
	f = a0
	goto c
cH:
	kG = m.Env.PyObject_GetAttr(m, d, f6)
	a = m.M
	O = kG
	goto cI
cJ:
	f7 = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[262])))
	cF = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[263])))
	kJ = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, kI, cF, kJ)
	a = m.M
	if a1 == 0 {
		goto cK
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < f8 {
		F = a1
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = f8 + 1
	F = a1
aV:
	kP = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[277])))
	kQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(kQ)+72))
	if gc == 0 {
		goto cL
	}
	kR = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, F, gb)
	a = m.M
	am = kR
cM:
	kT = m.G5
	if am != 0 {
		goto cN
	}
	P = O
	Q = d
	H = F
	R = 0
	S = kT
	T = c
	U = 396
	V = k
	W = e
	goto a
cK:
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 == 0 {
		goto cO
	}
	kK = m.G22
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = m.G5
	kN = m.Env.PyErr_GivenExceptionMatches(m, f9, kL)
	a = m.M
	if kN == 0 {
		hy = kM
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cO:
	kO = m.G5
	ga = Fn10572(m, cF)
	a = m.M
	if ga == 0 {
		hy = kO
		goto ar
	}
	F = ga
	goto aV
cL:
	kS = m.Env.PyObject_GetAttr(m, F, gb)
	a = m.M
	am = kS
	goto cM
cN:
	gd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gd {
		goto aW
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ge
	if ge != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aW:
	gf = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gf {
		goto aX
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gg
	if gg != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aX:
	gh = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gh {
		goto aY
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gi
	if gi != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aY:
	if O == am {
		goto cP
	}
	kU = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[279])))
	kV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(kV)+72))
	if gk == 0 {
		goto cQ
	}
	kW = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, d, gj)
	a = m.M
	a2 = kW
cR:
	kY = m.G5
	if a2 != 0 {
		goto cS
	}
	bU = kY
	bV = k
	bW = c
	bX = 397
	bY = 0
	goto j
cP:
	gp = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[262])))
	cG = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[280])))
	k1 = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, k0, cG, k1)
	a = m.M
	if a3 == 0 {
		goto cT
	}
	gq = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gq {
		a4 = a3
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = gq + 1
	a4 = a3
aZ:
	gt = *(*int32)(unsafe.Add(a, uint32(k)))
	k7 = m.G5
	if 1073741823 < gt {
		l = k7
		f = a4
		goto c
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gu
	gv = m.G5
	if gu != 0 {
		l = gv
		f = a4
		goto c
	}
	cH = k
	cI = gv
	cJ = a4
	goto P
cQ:
	kX = m.Env.PyObject_GetAttr(m, d, gj)
	a = m.M
	a2 = kX
	goto cR
cS:
	kZ = m.G5
	gl = *(*int32)(unsafe.Add(a, uint32(kZ)))
	if !(gl <= 1073741823) {
		l = a2
		f = k
		goto c
	}
	gm = m.G5
	gn = gl + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = gn
	if gn == 0 {
		cH = gm
		cI = a2
		cJ = k
		goto P
	}
	l = a2
	f = k
	goto c
cT:
	gr = m.Env.PyErr_Occurred(m)
	a = m.M
	if gr == 0 {
		goto cU
	}
	k2 = m.G22
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = m.G5
	k5 = m.Env.PyErr_GivenExceptionMatches(m, gr, k3)
	a = m.M
	if k5 == 0 {
		hx = k4
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cU:
	k6 = m.G5
	gs = Fn10572(m, cG)
	a = m.M
	if gs == 0 {
		hx = k6
		goto as
	}
	a4 = gs
	goto aZ
cF:
	gy = m.Env.PyErr_Occurred(m)
	a = m.M
	if gy == 0 {
		goto cV
	}
	la = m.G22
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = m.Env.PyErr_GivenExceptionMatches(m, gy, lb)
	a = m.M
	if lc == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cV:
	gz = Fn10572(m, cK)
	a = m.M
	if gz == 0 {
		goto at
	}
	af = gz
	goto aU
cG:
	gB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gB {
		goto a0
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gC
	if gC != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a0:
	if gA == 0 {
		goto cW
	}
	gD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gD {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gD + 1
cX:
	if c == 0 {
		goto Q
	}
	gE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gE {
		goto Q
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gF
	if gF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	ld = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[281])))
	le = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(le)+76))
	if gH == 0 {
		goto cY
	}
	lf = m.G18
	lg = m.T0[gH].(func(*base.Module, int32, int32, int32) int32)(m, n, gG, lf)
	a = m.M
	gI = lg
cZ:
	gJ = 0
	if gJ <= gI {
		x = f
		goto a1
	}
	bU = l
	bV = f
	bW = f
	bX = 403
	bY = gJ
	goto j
a1:
	lR = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[282])))
	lS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(lS)+72))
	if g6 == 0 {
		goto c0
	}
	lT = m.T0[g6].(func(*base.Module, int32, int32) int32)(m, d, g5)
	a = m.M
	bS = lT
c1:
	if bS != 0 {
		goto c2
	}
	cU = x
	cV = 407
	goto K
cW:
	gK = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[262])))
	cL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[283])))
	lk = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, lj, cL, lk)
	a = m.M
	if a6 == 0 {
		goto c3
	}
	gL = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gL {
		s = a6
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = gL + 1
	s = a6
a2:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o != 0 {
		goto c4
	}
	hp = s
	hq = 405
	goto av
cY:
	lh = m.G18
	li = m.Env.PyObject_SetAttr(m, n, gG, lh)
	a = m.M
	gI = li
	goto cZ
c3:
	gM = m.Env.PyErr_Occurred(m)
	a = m.M
	if gM == 0 {
		goto c5
	}
	ll = m.G22
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	ln = m.Env.PyErr_GivenExceptionMatches(m, gM, lm)
	a = m.M
	if ln == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c5:
	gN = Fn10572(m, cL)
	a = m.M
	if gN == 0 {
		goto aw
	}
	s = gN
	goto a2
c4:
	lo = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[266])))
	lq = m.Env.PyDict_SetItem(m, o, lp, f)
	a = m.M
	if lq < 0 {
		goto ax
	}
	lr = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[279])))
	lt = m.Env.PyDict_SetItem(m, o, ls, l)
	a = m.M
	if lt < 0 {
		goto ax
	}
	lu = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[284])))
	lv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(lv)+72))
	if gP == 0 {
		goto c6
	}
	lw = m.T0[gP].(func(*base.Module, int32, int32) int32)(m, d, gO)
	a = m.M
	z = lw
c7:
	gQ = 0
	if z == gQ {
		goto ay
	}
	ly = m.G5
	if z != ly {
		goto c8
	}
	lz = m.G1
	lA = m.G15
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	m.Env.PyErr_SetString(m, lB, lz+62359)
	a = m.M
	lC = m.G5
	cO = o
	cP = lC
	cQ = s
	cR = c
	cS = 405
	goto L
c6:
	lx = m.Env.PyObject_GetAttr(m, d, gO)
	a = m.M
	z = lx
	goto c7
c8:
	cM = *(*int32)(unsafe.Add(a, uint32(z)+4))
	lD = *(*int32)(unsafe.Add(a, uint32(cM)+84))
	lE = m.G35
	if cM == lE {
		goto a3
	}
	if lD&536870912 != 0 {
		goto a3
	}
	lF = m.G35
	lG = m.Env.PyType_IsSubtype(m, cM, lF)
	a = m.M
	if lG == 0 {
		goto c9
	}
a3:
	lH = Fn10728(m, o, z)
	a = m.M
	gR = lH
da:
	if 0 <= gR {
		goto db
	}
	cO = o
	cP = z
	cQ = s
	cR = c
	cS = 405
	goto L
c9:
	lI = Fn10729(m, o, z)
	a = m.M
	gR = lI
	goto da
db:
	gS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gS {
		goto a4
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gT
	if gT != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a4:
	lJ = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[285])))
	lK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(lK)+64))
	if gV == 0 {
		goto dc
	}
	cN = 405
	lL = m.G1
	lM = m.Env.Py_EnterRecursiveCall(m, lL+12755)
	a = m.M
	if lM != 0 {
		bT = cN
		goto l
	}
	gW = m.T0[gV].(func(*base.Module, int32, int32, int32) int32)(m, s, gU, o)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gW != 0 {
		gY = gW
		goto a5
	}
	lN = m.Env.PyErr_Occurred(m)
	a = m.M
	if lN != 0 {
		bT = cN
		goto l
	}
	lO = m.G1
	lP = m.G20
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	m.Env.PyErr_SetString(m, lQ, lO+51292)
	a = m.M
	bT = cN
	goto l
a5:
	gZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gZ {
		goto a6
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = g0
	if g0 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a6:
	g1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < g1 {
		goto a7
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = g2
	if g2 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a7:
	if c == 0 {
		goto R
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g3 {
		goto R
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g4
	if g4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	x = gY
	goto a1
dc:
	gX = m.Env.PyObject_Call(m, s, gU, o)
	a = m.M
	if gX == 0 {
		goto ay
	}
	gY = gX
	goto a5
c0:
	lU = m.Env.PyObject_GetAttr(m, d, g5)
	a = m.M
	bS = lU
	goto c1
c2:
	G = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if G == 0 {
		g7 = 0
		P = g7
		Q = d
		H = bS
		R = g7
		S = l
		T = x
		U = 407
		V = f
		W = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = bS
	g8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g8 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = g8 + 1
dd:
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = x
	lV = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[286])))
	lW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(lW)+72))
	if ha == 0 {
		goto de
	}
	lX = m.T0[ha].(func(*base.Module, int32, int32) int32)(m, d, g9)
	a = m.M
	ag = lX
df:
	if ag != 0 {
		goto bU
	}
	hb = G
	hc = d
	hd = l
	he = f
	hf = x
	hg = 407
	hh = 0
	hi = e
	goto az
de:
	lY = m.Env.PyObject_GetAttr(m, d, g9)
	a = m.M
	ag = lY
	goto df
bV:
	hk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hk {
		goto a8
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hl
	if hl != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a8:
	hm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hm {
		i = d
		g = l
		h = f
		c = x
		C = bQ
		goto G
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hn
	if hn != 0 {
		i = d
		g = l
		h = f
		c = x
		C = bQ
		goto G
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	i = d
	g = l
	h = f
	c = x
	C = bQ
	goto G
}
