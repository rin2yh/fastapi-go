//go:build !arm64 && !amd64

package p44

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p43"
	"unsafe"
)

func Fn246(m *base.Module, l0 int32) int32 {
	a := m.M
	var e9, c, fa, bz, fb, fc, fd, bA, bB, aF, aW, bC, bD, bE, bF, bG int32
	var bH, aX, fe, ff, fg, fh, aY, bI, aZ, bJ, fi, bK, a0, fj, bL, fk int32
	var bM, bN, bO, bP, bQ, bR, bS, a1, u, an, bT, bU, a2, fl, fm, Z int32
	var aG, N, fn, fo, bV, bW, fp, bX, bY, a3, ao, fq, fr, a4, aH, a5 int32
	var a6, aI, aJ, a7, a8, aK, a9, fs, ft, bZ, b0, aL, fu, aM, b1, b2 int32
	var fv, b3, b4, ba, aN, b5, fw, b6, b7, bb, bc, b8, b9, ca, cb, cc int32
	var bd, cd, ce, fx, fy, fz, cf, fA, cg, fB, ch, ap, ci, cj, ck, cl int32
	var fC, fD, cm, fE, fF, fG, fH, be, fI, fJ, fK, fL, bf, fM, fN, cn int32
	var fO, fP, y, bg, fQ, fR, fS, H, fT, aa, fU, fV, fW, fX, fY, fZ int32
	var ab, bh, co, f0, f1, f2, cp, cq, cr, f3, w, cs, ct, aO, cu, ac int32
	var cv, f4, f5, f6, cw, cx, ad, cy, f7, f8, f9, cz, cA, cB, cC, bi int32
	var ga, gb, gc, x, cD, cE, aP, cF, ae, cG, gd, ge, gf, cH, cI, af int32
	var cJ, gg, gh, gi, cK, cL, cM, cN, cO, gj, gk, O, cP, gl, cQ, ag int32
	var cR, gm, gn, gp, cS, cT, cU, cV, cW, bj, gq, cX, gr, j, aQ, aq int32
	var gs, gt, gu, gv, v, gw, bk, gx, gy, cY, gz, gA, cZ, gB, gC, gD int32
	var gE, gF, c0, gG, gH, c1, c2, c3, c4, c5, ar, gI, gJ, gK, gL, z int32
	var gM, gN, bl, c6, gO, gP, gQ, c7, gR, gS, c8, c9, da, db, dc, as int32
	var gT, gU, gV, gW, A, gX, gY, bm, dd, gZ, g0, g1, de, g2, g3, df int32
	var dg, dh, di, dj, g4, g5, dk, g6, P, g7, dl, dm, g8, g9, ha, dn int32
	var do, dp, dq, hb, hc, ah, bn, dr, o, ds, dt, du, p, dv, dw, s int32
	var aR, dx, dy, hd, l, he, hf, dz, dA, at, hg, hh, hi, hj, B, hk int32
	var hl, bo, dB, hm, hn, ho, dC, hp, hq, dD, dE, dF, au, hr, hs, ht int32
	var hu, C, hv, hw, bp, dG, hx, hy, hz, dH, hA, hB, dI, dJ, dK, hC int32
	var hD, Q, hE, dL, hF, hG, hH, dM, dN, dO, dP, dQ, dR, dS, dT, dU int32
	var bq, hI, dV, hJ, k, av, hK, hL, hM, hN, I, hO, hP, hQ, hR, dW int32
	var hS, hT, dX, dY, dZ, d0, aw, hU, hV, hW, hX, D, hY, hZ, br, d1 int32
	var h0, h1, h2, d2, h3, h4, d3, d4, d5, d6, ax, h5, h6, h7, h8, E int32
	var h9, ia, bs, d7, ib, ic, id, d8, ie, ig, d9, ea, eb, ec, ed, ih int32
	var ii, ij, R, ik, ee, ef, il, im, in, eg, eh, ei, ej, io, ip, ai int32
	var q, ek, el, em, aS, r, en, eo, ep, t, eq, er, iq, n, ir, is int32
	var es, et, ay, it, iu, iv, iw, F, ix, iy, bt, eu, iz, iA, iB, ev int32
	var iC, iD, ew, ex, ey, az, iE, iF, iG, iH, G, iI, iJ, bu, ez, iK int32
	var iL, iM, eA, iN, iO, eB, eC, eD, iP, iQ, S, iR, eE, iS, iT, iU int32
	var eF, eG, eH, eI, eJ, eK, eL, eM, aj, eN, iV, iW, iX, eO, eP, T int32
	var U, ak, al, am, eQ, b, d, e, f, g, eR, eS, V, W, X, Y int32
	var eT, eU, aA, aB, aC, J, K, L, eV, eW, aD, aE, aT, aU, eX, eY int32
	var eZ, iY, iZ, i0, bv, bw, e0, e1, e2, e3, h, i, i1, e4, i2, i3 int32
	var bx, e5, aV, i4, e6, e7, i5, i6, i7, i8, i9, ja, e8, by int32
	var jb int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fi, gw, gM, gX, g7, hk, hv, hE, hO, hY, h9, ik, ix, iI, iR
	e9 = m.G0
	c = e9 - 256
	m.G0 = c
	fa = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[0])))
	if bz == 0 {
		goto ad
	}
	if bz != l0 {
		goto ae
	}
	by = 0
k:
	m.G0 = c + 256
	return by
ad:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bA {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bA + 1
af:
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[0]))) = l0
	aF = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[1]))) = aF
	aW = 0
	if aF != 0 {
		goto ag
	}
	h = aW
	i = 1
a:
	i1 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[0])))
	if e4 == 0 {
		goto ah
	}
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[1])))
	if h^1|base.B2i32(i3 == 0) != 0 {
		aV = e4
		goto ai
	}
	bx = m.G1
	Fn262(m, bx+35725, i, bx+2556)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[0])))
	if e5 == 0 {
		goto c
	}
	aV = e5
ai:
	i4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[0]))) = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e6 {
		goto c
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = e7
	if e7 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
c:
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[0])))
	if ja != 0 {
		goto aj
	}
	e8 = -1
ak:
	by = e8
	goto k
ae:
	fb = m.G1
	fc = m.G6
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	m.Env.PyErr_SetString(m, fd, fb+91206)
	a = m.M
	by = -1
	goto k
ag:
	bC = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bC {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bC + 1
al:
	bD = m.G1
	bE = m.Env.PyImport_AddModuleRef(m, bD+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[2]))) = bE
	if bE == 0 {
		h = aW
		i = 1
		goto a
	}
	bF = m.G1
	bG = m.Env.PyImport_AddModuleRef(m, bF+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[3]))) = bG
	if bG == 0 {
		h = aW
		i = 1
		goto a
	}
	bH = 0
	aX = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[0])))
	ff = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[2])))
	fg = m.Env.PyObject_SetAttrString(m, fe, aX+76223, ff)
	a = m.M
	if !(bH <= fg) {
		h = bH
		i = 1
		goto a
	}
	fh = m.G7
	aY = *(*int32)(unsafe.Add(a, uint32(fh)))
	if aY&-65536 == 51314688 {
		goto am
	}
	bI = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(aY) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(aY)>>(uint(bI)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aZ + 35730
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aZ + 49329
	bJ = c + 48
	fi = m.Env.PyOS_snprintf(m, bJ, int32(200), aZ+66380, c+bI)
	a = m.M
	bK = 1
	a0 = 0
	fj = m.Env.PyErr_WarnEx(m, a0, bJ, bK)
	a = m.M
	if fj < a0 {
		h = a0
		i = bK
		goto a
	}
am:
	bL = 0
	fk = m.G1
	bM = m.Env.PyTuple_New(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[4]))) = bM
	if bM == 0 {
		h = bL
		i = 1
		goto a
	}
	bN = 0
	bO = m.G1
	bP = m.Env.PyBytes_FromStringAndSize(m, bO+95378, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[5]))) = bP
	if bP == 0 {
		h = bN
		i = 1
		goto a
	}
	bQ = 0
	bR = m.G1
	bS = m.Env.PyUnicode_FromStringAndSize(m, bR+95378, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[6]))) = bS
	if bS == 0 {
		h = bQ
		i = 1
		goto a
	}
	a1 = 0
	u = m.Env.PyBytes_FromStringAndSize(m, a1, int32(1075))
	a = m.M
	if u == a1 {
		h = a1
		i = 1
		goto a
	}
	an = u + 16
	bT = 0
	bU = bT
	a2 = bT
an:
	fl = m.G1
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(fl+95792+a2))))
	Z = bU
	aG = fm | 65280
	N = a2 + 1
ao:
	if aG&1 == 0 {
		goto ap
	}
	fn = m.G1
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(fn+95792+N))))
	*(*uint8)(unsafe.Add(a, uint32(an+Z))) = uint8(fo)
	bV = 1
	aI = Z + bV
	aJ = N + bV
aq:
	if 1075 <= uint32(aI) {
		goto ar
	}
	if aG&512 == 0 {
		bU = aI
		a2 = aJ
		goto an
	}
	Z = aI
	aG = int32(uint32(aG) >> 1)
	N = aJ
	goto ao
ar:
	if aJ != 783 {
		goto as
	}
	a7 = 0
	a8 = a7
	aK = a7
	a9 = a7
at:
	fs = m.G1
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(fs+95440+aK))))
	bZ = ft & 31
	b0 = 0
	aL = m.Env.PyUnicode_DecodeUTF8(m, an+a8, bZ, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aL
	if aL == b0 {
		aM = aL
		goto l
	}
	if uint32(a9) < 7 {
		aM = aL
		goto l
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aM = fu
l:
	if aM != 0 {
		goto au
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b1 {
		goto m
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b2
	if b2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	h = 0
	i = 1
	goto a
ap:
	bW = N + 2
	fp = m.G1
	bX = fp + 95792 + N
	bY = int32(*(*int8)(unsafe.Add(a, uint32(bX))))
	a3 = bY & 255
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(bX+1))))
	if bY <= -1 {
		goto av
	}
	a4 = bW
	aH = ao
	a5 = a3
n:
	a6 = aH + 3
	if a6 == 0 {
		goto aw
	}
	base.MemoryCopy(m, an+Z, an+(Z-(a5+aH))+-3, a6)
aw:
	aI = a6 + Z
	aJ = a4
	goto aq
av:
	if !(base.I32_extend8_s(ao) < 0) {
		a4 = bW
		aH = ao & 31
		a5 = ao<<2&384 + a3
		goto n
	}
	fq = m.G1
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(fq+95792+N+2))))
	a4 = N + 3
	aH = fr
	a5 = ao<<7&16256 + a3
	goto n
o:
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	h = e2
	i = e3
	goto a
as:
	iY = m.G1
	iZ = m.G6
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	m.Env.PyErr_SetString(m, i0, iY+64509)
	a = m.M
	bv = 0
	bw = 1
	e0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e0 {
		h = bv
		i = bw
		goto a
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e1
	if e1 != 0 {
		h = bv
		i = bw
		goto a
	}
	e2 = bv
	e3 = bw
	goto o
ax:
	ba = b3
	aN = -40
ay:
	b5 = m.G1
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(b5+95744+aN+40))))
	b6 = fw & 127
	b7 = m.Env.PyBytes_FromStringAndSize(m, an+ba, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5+814708+aN+504))) = b7
	if b7 != 0 {
		goto az
	}
	bb = 0
	bc = 1
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b8 {
		h = bb
		i = bc
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b9
	if b9 == 0 {
		e2 = bb
		e3 = bc
		goto o
	}
	h = bb
	i = bc
	goto a
au:
	fv = m.G1
	*(*int32)(unsafe.Add(a, uint32(fv+814708+aK+160))) = aM
	b3 = a8 + bZ
	b4 = a9 + 1
	if b4 != 76 {
		a8 = b3
		aK = aK + 4
		a9 = b4
		goto at
	}
	goto ax
aA:
	cb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cb {
		goto p
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cc
	if cc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	bd = 160
aB:
	cd = 0
	ce = 1
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx+814708+bd)))
	fz = m.Env.PyObject_Hash(m, fy)
	a = m.M
	if fz == -1 {
		h = cd
		i = ce
		goto a
	}
	cf = bd + 4
	if cf != 504 {
		bd = cf
		goto aB
	}
	fA = m.G1
	cg = m.Env.PyLong_FromLong(m, int32(8192))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[7]))) = cg
	if cg == 0 {
		h = cd
		i = ce
		goto a
	}
	fB = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = fB
	ch = 1
	ap = m.Env.PyTuple_Pack(m, ch, c)
	a = m.M
	if ap == 0 {
		goto aC
	}
	ci = m.G1
	cj = Fn247(m, 0, ci+632736, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[8]))) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ck {
		cm = cj
		goto aD
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cl
	if cl != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aE:
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[8])))
	cm = fD
aD:
	if cm != 0 {
		goto q
	}
aC:
	fE = m.Env.PyErr_Occurred(m)
	a = m.M
	if fE == 0 {
		goto q
	}
	h = 1
	i = ch
	goto a
az:
	ca = aN + 4
	if ca != 0 {
		ba = ba + b6
		aN = ca
		goto ay
	}
	goto aA
q:
	fF = m.Env.PyErr_Occurred(m)
	a = m.M
	if fF != 0 {
		goto d
	}
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[9])))
	if fH == 0 {
		goto aF
	}
	be = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[0])))
	fJ = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[10])))
	fK = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[11])))
	fL = m.Env.PyObject_SetAttr(m, fI, fJ, fK)
	a = m.M
	if fL < 0 {
		goto d
	}
aF:
	bf = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bf == 0 {
		goto d
	}
	fM = m.G1
	fN = m.Env.PyDict_GetItemString(m, bf, fM+35730)
	a = m.M
	if fN != 0 {
		goto aG
	}
	cn = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[0])))
	fP = m.Env.PyDict_SetItemString(m, bf, cn+35730, fO)
	a = m.M
	if fP < 0 {
		goto d
	}
aG:
	y = m.G1
	bg = m.G9
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[12]))) = bg
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[13]))) = bg
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[14]))) = bg
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[15]))) = y + 815168
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[16]))) = y + 815144
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[17]))) = y + 815116
	fQ = Fn248(m)
	a = m.M
	if fQ < 0 {
		goto d
	}
	fR = Fn249(m)
	a = m.M
	if fR < 0 {
		goto d
	}
	fS = Fn250(m)
	a = m.M
	if fS < 0 {
		goto d
	}
	H = 1
	fT = Fn251(m)
	a = m.M
	if 0 <= fT {
		goto aH
	}
	h = H
	i = 1
	goto a
d:
	eZ = 1
	h = eZ
	i = eZ
	goto a
aH:
	aa = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fZ
	ab = Fn252(m, c+48, 6)
	a = m.M
	if ab == 0 {
		h = H
		i = 7
		goto a
	}
	bh = 0
	co = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[1])))
	f1 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[24])))
	f2 = m.Env.PyDict_SetItem(m, f0, f1, ab)
	a = m.M
	if bh <= f2 {
		goto aI
	}
	ak = ab
	al = 7
	am = bh
f:
	eQ = 0
	b = ak
	d = al
	e = eQ
	f = am
	g = eQ
b:
	eR = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eR {
		goto r
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eS
	if eS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
r:
	if e == 0 {
		aA = d
		aB = f
		aC = g
		goto i
	}
	V = d
	W = e
	X = f
	Y = g
h:
	eT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eT {
		aA = V
		aB = X
		aC = Y
		goto i
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eU
	if eU != 0 {
		aA = V
		aB = X
		aC = Y
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	aA = V
	aB = X
	aC = Y
i:
	if aC == 0 {
		aD = aA
		aE = aB
		goto j
	}
	J = aA
	K = aB
	L = aC
g:
	eV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eV {
		aD = J
		aE = K
		goto j
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eW
	if eW != 0 {
		aD = J
		aE = K
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	aD = J
	aE = K
j:
	if aE == 0 {
		h = H
		i = aD
		goto a
	}
	aT = aD
	aU = aE
aJ:
	eX = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eX {
		h = H
		i = aT
		goto a
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eY
	if eY != 0 {
		h = H
		i = aT
		goto a
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	h = H
	i = aT
	goto a
aI:
	cp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cp {
		goto s
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cq
	if cq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
s:
	cr = m.G1
	jb = *(*int64)(unsafe.Add(a, uint32(cr)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = jb
	f3 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[26])))
	w = Fn253(m, f3, c+48, 2)
	a = m.M
	if w == 0 {
		h = H
		i = 10
		goto a
	}
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[27])))
	aO = 10
	cu = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[25])))
	ac = Fn254(m, w, cu)
	a = m.M
	if ac == 0 {
		ak = w
		al = aO
		am = bh
		goto f
	}
	cv = 0
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[1])))
	f6 = m.Env.PyDict_SetItem(m, f5, cu, ac)
	a = m.M
	if !(cv <= f6) {
		b = w
		d = aO
		e = ac
		f = cv
		g = 0
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cw {
		goto t
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cx
	if cx != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
t:
	ad = Fn254(m, w, ct)
	a = m.M
	if ad == 0 {
		T = w
		U = aO
		goto e
	}
	cy = 0
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[1])))
	f9 = m.Env.PyDict_SetItem(m, f8, ct, ad)
	a = m.M
	if cy <= f9 {
		goto aK
	}
	b = w
	d = aO
	e = ad
	f = cy
	g = 0
	goto b
e:
	ak = T
	al = U
	am = 0
	goto f
aK:
	cz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cz {
		goto u
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cA
	if cA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
u:
	cB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cB {
		goto v
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cC
	if cC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	bi = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[28])))
	x = Fn253(m, gc, c+48, 2)
	a = m.M
	if x == 0 {
		h = H
		i = 12
		goto a
	}
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[23])))
	aP = 12
	cF = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[22])))
	ae = Fn254(m, x, cF)
	a = m.M
	if ae == 0 {
		T = x
		U = aP
		goto e
	}
	cG = 0
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[1])))
	gf = m.Env.PyDict_SetItem(m, ge, cF, ae)
	a = m.M
	if !(cG <= gf) {
		b = x
		d = aP
		e = ae
		f = cG
		g = 0
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cH {
		goto w
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cI
	if cI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
w:
	af = Fn254(m, x, cE)
	a = m.M
	if af == 0 {
		T = x
		U = aP
		goto e
	}
	cJ = 0
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[1])))
	gi = m.Env.PyDict_SetItem(m, gh, cE, af)
	a = m.M
	if !(cJ <= gi) {
		b = x
		d = aP
		e = af
		f = cJ
		g = 0
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cK {
		goto x
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cL
	if cL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
x:
	cM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cM {
		goto y
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cN
	if cN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	cO = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[30])))
	O = Fn253(m, gk, c+48, 1)
	a = m.M
	if O == 0 {
		h = 1
		i = 13
		goto a
	}
	cP = 13
	gl = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[29])))
	ag = Fn254(m, O, cQ)
	a = m.M
	if ag == 0 {
		T = O
		U = cP
		goto e
	}
	cR = 0
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[1])))
	gp = m.Env.PyDict_SetItem(m, gn, cQ, ag)
	a = m.M
	if !(cR <= gp) {
		b = O
		d = cP
		e = ag
		f = cR
		g = 0
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cS {
		goto z
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cT
	if cT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
z:
	cU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cU {
		goto A
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cV
	if cV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
A:
	cW = 0
	bj = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[4])))
	cX = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[18])))
	gr = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[31])))
	j = Fn255(m, cW, gq, cX, cX, gr)
	a = m.M
	if j == 0 {
		h = 1
		i = 16
		goto a
	}
	aQ = 17
	aq = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[32])))
	gt = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[31])))
	gu = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[1])))
	gv = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[33])))
	v = Fn256(m, aq+632576, gs, gt, gu, gv)
	a = m.M
	if v == 0 {
		ak = j
		al = aQ
		am = cW
		goto f
	}
	gw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	bk = 0
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[34])))
	cY = m.Env.PyObject_CallObject(m, gy, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = cY
	if cY == 0 {
		b = j
		d = aQ
		e = v
		f = bk
		g = 0
		goto b
	}
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[29])))
	cZ = Fn257(m, gA)
	a = m.M
	if cZ == 0 {
		b = j
		d = aQ
		e = v
		f = bk
		g = 0
		goto b
	}
	gB = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(gB)+8)) = cZ
	gC = m.G2
	*(*int32)(unsafe.Add(a, uint32(v)+72)) = gC + 0
	gD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gE = m.G9
	gF = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[35])))
	if gD != gE {
		goto aL
	}
	gG = m.Env.PyDict_SetItem(m, j, c0, v)
	a = m.M
	c1 = gG
aM:
	c2 = 0
	if c2 <= c1 {
		goto aN
	}
	b = j
	d = aQ
	e = v
	f = c2
	g = 0
	goto b
aL:
	gH = m.Env.PyObject_SetItem(m, j, c0, v)
	a = m.M
	c1 = gH
	goto aM
aN:
	c3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c3 {
		goto B
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c4
	if c4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	c5 = 41
	ar = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[36])))
	gJ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[31])))
	gK = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[1])))
	gL = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[37])))
	z = Fn256(m, ar+632592, gI, gJ, gK, gL)
	a = m.M
	if z == 0 {
		T = j
		U = c5
		goto e
	}
	gM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	gN = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(z)+64)) = bl
	c6 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < c6 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = c6 + 1
aO:
	gO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gP = m.G9
	gQ = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[39])))
	if gO != gP {
		goto aP
	}
	gR = m.Env.PyDict_SetItem(m, j, c7, z)
	a = m.M
	c8 = gR
aQ:
	c9 = 0
	if c9 <= c8 {
		goto aR
	}
	b = j
	d = c5
	e = z
	f = c9
	g = 0
	goto b
aP:
	gS = m.Env.PyObject_SetItem(m, j, c7, z)
	a = m.M
	c8 = gS
	goto aQ
aR:
	da = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < da {
		goto C
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = db
	if db != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
C:
	dc = 56
	as = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[40])))
	gU = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[31])))
	gV = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[1])))
	gW = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[41])))
	A = Fn256(m, as+632608, gT, gU, gV, gW)
	a = m.M
	if A == 0 {
		T = j
		U = dc
		goto e
	}
	gX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	gY = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(A)+64)) = bm
	dd = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dd {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dd + 1
aS:
	gZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g0 = m.G9
	g1 = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[42])))
	if gZ != g0 {
		goto aT
	}
	g2 = m.Env.PyDict_SetItem(m, j, de, A)
	a = m.M
	df = g2
aU:
	dg = 0
	if dg <= df {
		goto aV
	}
	b = j
	d = dc
	e = A
	f = dg
	g = 0
	goto b
aT:
	g3 = m.Env.PyObject_SetItem(m, j, de, A)
	a = m.M
	df = g3
	goto aU
aV:
	dh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dh {
		goto D
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = di
	if di != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	dj = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[4])))
	g5 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[18])))
	dk = 16
	g6 = m.G8
	P = Fn259(m, g6, g5, g4, j)
	a = m.M
	if P == 0 {
		T = j
		U = dk
		goto e
	}
	g7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	dl = 0
	dm = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[1])))
	g9 = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[18])))
	ha = m.Env.PyDict_SetItem(m, g8, g9, P)
	a = m.M
	if !(dl <= ha) {
		b = j
		d = dk
		e = P
		f = dl
		g = 0
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dn {
		goto E
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = do
	if do != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
E:
	dp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dp {
		goto F
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dq
	if dq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[18])))
	ah = Fn257(m, hc)
	a = m.M
	if ah == 0 {
		h = 1
		i = 67
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ah
	bn = 0
	dr = 67
	o = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if o == bn {
		ak = ah
		al = dr
		am = bn
		goto f
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ds {
		goto G
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dt
	if dt != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
G:
	du = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < du {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = du + 1
aW:
	p = Fn260(m, o)
	a = m.M
	if p == 0 {
		b = o
		d = dr
		e = o
		f = bn
		g = 0
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dv {
		goto H
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dw
	if dw != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	s = Fn261(m, p)
	a = m.M
	if s == 0 {
		V = 67
		W = o
		X = 0
		Y = p
		goto h
	}
	aR = 67
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[19])))
	hd = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[31])))
	l = Fn255(m, s, p, dy, dy, hd)
	a = m.M
	if l == 0 {
		b = s
		d = aR
		e = o
		f = 0
		g = p
		goto b
	}
	if p == o {
		goto aX
	}
	he = m.G1
	hf = m.Env.PyDict_SetItemString(m, l, he+76538, o)
	a = m.M
	if hf < 0 {
		b = s
		d = aR
		e = o
		f = l
		g = p
		goto b
	}
aX:
	dz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dz {
		goto I
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dA
	if dA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	at = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[43])))
	hh = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[31])))
	hi = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[1])))
	hj = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[44])))
	B = Fn256(m, at+632624, hg, hh, hi, hj)
	a = m.M
	if B == 0 {
		b = s
		d = 68
		e = 0
		f = l
		g = p
		goto b
	}
	hk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	hl = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = bo
	dB = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dB {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dB + 1
aY:
	hm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hn = m.G9
	ho = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[39])))
	if hm != hn {
		goto aZ
	}
	hp = m.Env.PyDict_SetItem(m, l, dC, B)
	a = m.M
	dD = hp
a0:
	if 0 <= dD {
		goto a1
	}
	b = s
	d = 68
	e = B
	f = l
	g = p
	goto b
aZ:
	hq = m.Env.PyObject_SetItem(m, l, dC, B)
	a = m.M
	dD = hq
	goto a0
a1:
	dE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dE {
		goto J
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dF
	if dF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	au = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[46])))
	hs = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[31])))
	ht = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[1])))
	hu = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[47])))
	C = Fn256(m, au+632640, hr, hs, ht, hu)
	a = m.M
	if C == 0 {
		b = s
		d = 71
		e = 0
		f = l
		g = p
		goto b
	}
	hv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	hw = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(C)+64)) = bp
	dG = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dG {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = dG + 1
a2:
	hx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hy = m.G9
	hz = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[42])))
	if hx != hy {
		goto a3
	}
	hA = m.Env.PyDict_SetItem(m, l, dH, C)
	a = m.M
	dI = hA
a4:
	if 0 <= dI {
		goto a5
	}
	b = s
	d = 71
	e = C
	f = l
	g = p
	goto b
a3:
	hB = m.Env.PyObject_SetItem(m, l, dH, C)
	a = m.M
	dI = hB
	goto a4
a5:
	dJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dJ {
		goto K
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dK
	if dK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[19])))
	Q = Fn259(m, s, hD, p, l)
	a = m.M
	if Q == 0 {
		b = s
		d = aR
		e = 0
		f = l
		g = p
		goto b
	}
	hE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	dL = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[1])))
	hG = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[19])))
	hH = m.Env.PyDict_SetItem(m, hF, hG, Q)
	a = m.M
	if hH < 0 {
		b = s
		d = aR
		e = Q
		f = l
		g = p
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dM {
		goto L
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dN
	if dN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
L:
	dO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dO {
		goto M
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dP
	if dP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	dQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dQ {
		goto N
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dR
	if dR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	dS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dS {
		goto O
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dT
	if dT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	dU = 0
	bq = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[4])))
	dV = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[20])))
	hJ = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[31])))
	k = Fn255(m, dU, hI, dV, dV, hJ)
	a = m.M
	if k == 0 {
		h = 1
		i = 75
		goto a
	}
	av = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[48])))
	hL = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[31])))
	hM = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[1])))
	hN = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[49])))
	I = Fn256(m, av+632656, hK, hL, hM, hN)
	a = m.M
	if I == 0 {
		J = 77
		K = dU
		L = k
		goto g
	}
	hO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hQ = m.G9
	hR = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[35])))
	if hP != hQ {
		goto a6
	}
	hS = m.Env.PyDict_SetItem(m, k, dW, I)
	a = m.M
	dX = hS
a7:
	dY = 0
	if dY <= dX {
		goto a8
	}
	b = I
	d = 77
	e = 0
	f = dY
	g = k
	goto b
a6:
	hT = m.Env.PyObject_SetItem(m, k, dW, I)
	a = m.M
	dX = hT
	goto a7
a8:
	dZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dZ {
		goto P
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d0
	if d0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
P:
	aw = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[50])))
	hV = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[31])))
	hW = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[1])))
	hX = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[51])))
	D = Fn256(m, aw+632672, hU, hV, hW, hX)
	a = m.M
	if D == 0 {
		J = 95
		K = 0
		L = k
		goto g
	}
	hY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	hZ = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(D)+64)) = br
	d1 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < d1 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = d1 + 1
a9:
	h0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	h1 = m.G9
	h2 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[39])))
	if h0 != h1 {
		goto ba
	}
	h3 = m.Env.PyDict_SetItem(m, k, d2, D)
	a = m.M
	d3 = h3
bb:
	d4 = 0
	if d4 <= d3 {
		goto bc
	}
	b = D
	d = 95
	e = 0
	f = d4
	g = k
	goto b
ba:
	h4 = m.Env.PyObject_SetItem(m, k, d2, D)
	a = m.M
	d3 = h4
	goto bb
bc:
	d5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d5 {
		goto Q
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d6
	if d6 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	ax = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[52])))
	h6 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[31])))
	h7 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[1])))
	h8 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[53])))
	E = Fn256(m, ax+632688, h5, h6, h7, h8)
	a = m.M
	if E == 0 {
		J = 110
		K = 0
		L = k
		goto g
	}
	h9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	ia = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(E)+64)) = bs
	d7 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < d7 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = d7 + 1
bd:
	ib = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ic = m.G9
	id = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[54])))
	if ib != ic {
		goto be
	}
	ie = m.Env.PyDict_SetItem(m, k, d8, E)
	a = m.M
	d9 = ie
bf:
	ea = 0
	if ea <= d9 {
		goto bg
	}
	b = E
	d = 110
	e = 0
	f = ea
	g = k
	goto b
be:
	ig = m.Env.PyObject_SetItem(m, k, d8, E)
	a = m.M
	d9 = ig
	goto bf
bg:
	eb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eb {
		goto R
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ec
	if ec != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
R:
	ed = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[4])))
	ii = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[20])))
	ij = m.G8
	R = Fn259(m, ij, ii, ih, k)
	a = m.M
	if R == 0 {
		J = 75
		K = 0
		L = k
		goto g
	}
	ik = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	ee = 0
	ef = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[1])))
	im = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[20])))
	in = m.Env.PyDict_SetItem(m, il, im, R)
	a = m.M
	if !(ee <= in) {
		b = R
		d = 75
		e = 0
		f = ee
		g = k
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eg {
		goto S
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eh
	if eh != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
S:
	ei = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ei {
		goto T
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ej
	if ej != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[20])))
	ai = Fn257(m, ip)
	a = m.M
	if ai == 0 {
		h = 1
		i = 122
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ai
	q = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if q == 0 {
		J = 122
		K = 0
		L = ai
		goto g
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ek {
		goto U
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = el
	if el != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
U:
	em = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < em {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = em + 1
bh:
	aS = 122
	r = Fn260(m, q)
	a = m.M
	if r == 0 {
		en = 0
		b = q
		d = aS
		e = en
		f = en
		g = q
		goto b
	}
	eo = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eo {
		goto V
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ep
	if ep != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	t = Fn261(m, r)
	a = m.M
	if t == 0 {
		ak = q
		al = aS
		am = r
		goto f
	}
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[21])))
	iq = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[31])))
	n = Fn255(m, t, r, er, er, iq)
	a = m.M
	if n == 0 {
		b = q
		d = aS
		e = 0
		f = r
		g = t
		goto b
	}
	if r == q {
		goto bi
	}
	ir = m.G1
	is = m.Env.PyDict_SetItemString(m, n, ir+76538, q)
	a = m.M
	if is < 0 {
		b = q
		d = aS
		e = n
		f = r
		g = t
		goto b
	}
bi:
	es = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < es {
		goto W
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = et
	if et != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
W:
	ay = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[55])))
	iu = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[31])))
	iv = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[1])))
	iw = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[56])))
	F = Fn256(m, ay+632704, it, iu, iv, iw)
	a = m.M
	if F == 0 {
		V = 123
		W = n
		X = r
		Y = t
		goto h
	}
	ix = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	iy = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(F)+64)) = bt
	eu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eu {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = eu + 1
bj:
	iz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	iA = m.G9
	iB = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[39])))
	if iz != iA {
		goto bk
	}
	iC = m.Env.PyDict_SetItem(m, n, ev, F)
	a = m.M
	ew = iC
bl:
	if 0 <= ew {
		goto bm
	}
	b = F
	d = 123
	e = n
	f = r
	g = t
	goto b
bk:
	iD = m.Env.PyObject_SetItem(m, n, ev, F)
	a = m.M
	ew = iD
	goto bl
bm:
	ex = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ex {
		goto X
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ey
	if ey != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
X:
	az = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[57])))
	iF = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[31])))
	iG = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[1])))
	iH = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[58])))
	G = Fn256(m, az+632720, iE, iF, iG, iH)
	a = m.M
	if G == 0 {
		V = 126
		W = n
		X = r
		Y = t
		goto h
	}
	iI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	iJ = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(G)+64)) = bu
	ez = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ez {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ez + 1
bn:
	iK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	iL = m.G9
	iM = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[54])))
	if iK != iL {
		goto bo
	}
	iN = m.Env.PyDict_SetItem(m, n, eA, G)
	a = m.M
	eB = iN
bp:
	if 0 <= eB {
		goto bq
	}
	b = G
	d = 126
	e = n
	f = r
	g = t
	goto b
bo:
	iO = m.Env.PyObject_SetItem(m, n, eA, G)
	a = m.M
	eB = iO
	goto bp
bq:
	eC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eC {
		goto Y
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eD
	if eD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Y:
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[21])))
	S = Fn259(m, t, iQ, r, n)
	a = m.M
	if S == 0 {
		V = 122
		W = n
		X = r
		Y = t
		goto h
	}
	iR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	eE = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[1])))
	iT = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[21])))
	iU = m.Env.PyDict_SetItem(m, iS, iT, S)
	a = m.M
	if !(0 <= iU) {
		b = S
		d = 122
		e = n
		f = r
		g = t
		goto b
	}
	eF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eF {
		goto Z
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eG
	if eG != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Z:
	eH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eH {
		goto aa
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eI
	if eI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aa:
	eJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eJ {
		goto ab
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eK
	if eK != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ab:
	eL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eL {
		goto ac
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eM
	if eM != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ac:
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		goto d
	}
	eN = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[1])))
	iW = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[59])))
	iX = m.Env.PyDict_SetItem(m, iV, iW, aj)
	a = m.M
	if !(0 <= iX) {
		aT = 1
		aU = aj
		goto aJ
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eO {
		goto c
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eP
	if eP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto c
ah:
	i5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i5 != 0 {
		goto c
	}
	i6 = m.G1
	i7 = m.G3
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	m.Env.PyErr_SetString(m, i8, i6+35725)
	a = m.M
	goto c
aj:
	e8 = 0
	goto ak
}
func Fn2167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c4, hO, b, hP, b3, b4, c5, hQ, hR, I, a5, hS, hT, hU, a6, c6 int32
	var b5, c7, h, c8, a7, hV, hW, hX, c9, da, db, hY, b6, hZ, aw, dc int32
	var dd, h0, h1, h2, de, B, h3, h4, b7, b8, df, dg, dh, di, U, ax int32
	var dj, dk, dl, p, dm, dn, do, dp, dq, h5, h6, dr, ds, dt, a8, h7 int32
	var du, dv, a9, h8, ba, b9, bb, bc, dw, bd, d, ay, V, az, q, j int32
	var e, f, k, l, h9, ia, dx, ib, ca, dy, cb, dz, cc, dA, cd, dB int32
	var dC, ic, id, ie, dD, dE, dF, ig, ce, ih, aA, dG, dH, ii, ij, ik int32
	var dI, r, E, dJ, dK, dL, dM, il, im, in, io, be, aB, dN, dO, dP int32
	var dQ, dR, dS, W, c, dT, dU, ip, iq, dV, bf, dW, ir, is, dX, dY int32
	var dZ, it, cf, d0, iu, iv, n, d1, d2, d3, iw, cg, ix, aC, d4, d5 int32
	var iy, iz, iA, d6, C, iB, iC, ch, ci, d7, d8, d9, ea, eb, aD, X int32
	var ec, ed, Y, ee, ef, eg, eh, cj, ei, iD, ck, iE, aE, ej, ek, iF int32
	var iG, iH, el, Z, em, en, eo, ep, eq, iI, cl, iJ, aF, er, es, iK int32
	var iL, iM, et, D, iN, iO, cm, cn, eu, ev, ew, ex, aG, ey, aa, ez int32
	var eA, ab, eB, eC, eD, eE, co, cp, s, eF, eG, iP, iQ, aH, bg, eH int32
	var eI, cq, eJ, eK, iR, iS, iT, bh, eL, eM, eN, eO, eP, iU, iV, iW int32
	var eQ, eR, eS, eT, eU, eV, g, i, eW, iX, cr, iY, aI, eX, eY, iZ int32
	var i0, i1, eZ, w, e0, i2, cs, i3, aJ, e1, e2, i4, i5, i6, e3, x int32
	var e4, i7, ct, i8, aK, e5, e6, i9, ja, jb, e7, J, jc, jd, cu, cv int32
	var e8, e9, fa, fb, fc, fd, ac, K, je, L, fe, aL, ff, fg, fh, fi int32
	var fj, fk, fl, fm, cw, fn, fo, fp, jf, jg, cx, cy, fq, fr, fs, ft int32
	var ad, aM, fu, fv, fw, o, fx, fy, fz, fA, fB, fC, fD, fE, bi, jh int32
	var ji, F, fF, bj, fG, jj, fH, fI, N, jk, jl, fJ, fK, fL, fM, O int32
	var fN, jm, aN, jn, jo, jp, jq, jr, G, fO, fP, fQ, fR, fS, js, cz int32
	var jt, aO, fT, aP, fU, fV, fW, fX, fY, ju, jv, jw, fZ, y, jx, f0 int32
	var jy, f1, jz, jA, ae, f2, cA, jB, jC, cB, cC, f3, f4, f5, f6, af int32
	var f7, f8, aQ, f9, ag, ga, gb, gc, gd, ge, gf, cD, gg, gh, gi, gj int32
	var z, gk, gl, gm, gn, gp, gq, gr, jD, cE, jE, aR, gs, gt, jF, jG int32
	var jH, gu, A, t, cF, gv, gw, gx, gy, gz, gA, gB, jI, jJ, jK, jL int32
	var u, gC, gD, gE, gF, gG, gH, gI, gJ, gK, bk, gL, jM, jN, aS, jO int32
	var jP, jQ, jR, jS, gM, gN, cG, gO, gP, cH, gQ, gR, gS, gT, gU, cI int32
	var cJ, cK, cL, cM, cN, cO, cP, gV, gW, gX, gY, gZ, g0, g1, g2, g3 int32
	var g4, g5, g6, g7, cQ, bl, cR, cS, cT, cU, cV, aT, g8, g9, v, bm int32
	var bn, ah, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, ha, hb, by, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, hc, hd, he, cW, cX, cY int32
	var cZ, c0, c1, ai, aj, ak, al, am, an, ao, ap, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, c2, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, hf, hg, P, bW, Q, R, bX, bY, bZ, b0, b1, S, T, hh, hi int32
	var hj, hk, hl, hm, hn, ho, hp, hq, hr, a3, hs, ht, hu, hv, hw, hx int32
	var hy, aq, ar, as, at, au, av, hz, hA, hB, hC, hD, hE, hF, hG, hH int32
	var hI, hJ, hK, H, b2, hL, hM, hN, a4 int32
	var jT, c3 int64
	_, _, _, _, _ = hU, hX, iW, jk, jS
	c4 = 0
	hO = m.G0
	b = hO - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c4
	hP = m.G1
	jT = *(*int64)(unsafe.Add(a, uint32(hP)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jT
	if l3 == c4 {
		goto O
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b3 < 0 {
		goto a
	}
	if b3 == 0 {
		goto O
	}
	switch l2 {
	case 0:
		goto P
	case 1:
		goto be
	default:
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a7 + 16218
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a7 + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a7 + 95378
	hV = m.G10
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = m.Env.PyErr_Format(m, hW, a7+94797, b+32)
	a = m.M
a:
	hN = m.G1
	Fn1806(m, hN+16191, 1123, hN+2056)
	a = m.M
	a4 = 0
g:
	m.G0 = b + 112
	return a4
c:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if b2 == 0 {
		a4 = H
		goto g
	}
	hL = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hL {
		a4 = H
		goto g
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hM
	if hM != 0 {
		a4 = H
		goto g
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	a4 = H
	goto g
bg:
	db = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[61])))
	b6 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[62])))
	hZ = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, hY, b6, hZ)
	a = m.M
	if aw == 0 {
		goto bh
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dc {
		B = aw
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dc + 1
	B = aw
Q:
	h3 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	h4 = m.G21
	if h3 == h4 {
		goto bi
	}
	U = 0
	ax = B
	dj = b + 100
	dk = -2147483647
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	dl = 0
	p = Fn1802(m, ax, dj, dk, dl)
	a = m.M
	if U == dl {
		goto k
	}
	dm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dm {
		goto k
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dn
	if dn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
k:
	do = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < do {
		goto R
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dp
	if dp != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
R:
	if p == 0 {
		goto l
	}
	dq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h5 = m.G30
	if dq == h5 {
		goto bk
	}
	h6 = m.G31
	if dq != h6 {
		goto bl
	}
bk:
	dr = *(*int32)(unsafe.Add(a, uint32(p)))
	if dr <= 1073741823 {
		goto bm
	}
	bd = 0
	d = p
	ay = 0
m:
	V = b + 100
	az = 0
	q = bd
	j = az
	e = az
	f = az
	k = az
	l = az
d:
	if ay != 0 {
		goto bn
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ia = m.G30
	dx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h9 != ia {
		goto bo
	}
	if dx <= q {
		goto h
	}
	ib = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(ib+q<<2)))
	dy = *(*int32)(unsafe.Add(a, uint32(ca)))
	if dy < 1073741824 {
		cc = ca
		dA = dy
		goto S
	}
	cd = ca
T:
	W = q + 1
	c = cd
bp:
	if j == 0 {
		goto n
	}
	dT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dT {
		goto n
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dU
	if dU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	ip = m.G5
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+4))
	if c != iq {
		goto bq
	}
	dV = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dV <= bf {
		goto U
	}
	if bf <= dV>>1 {
		goto U
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dW {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dW + 1
br:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bf + 1
	ir = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(ir+bf<<2))) = c
	q = W
	j = c
	goto d
bs:
	if I == 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c9 {
		goto a
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = da
	if da != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto a
o:
	c7 = 0
	h = m.Env.PyList_New(m, c7)
	a = m.M
	if h != 0 {
		goto bg
	}
	c8 = m.G1
	Fn1806(m, c8+16191, 1124, c8+2056)
	a = m.M
	H = c7
	goto c
O:
	if l2 != 1 {
		goto bf
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c6 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < c6 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = c6 + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a6
	b5 = a6
	goto o
P:
	hQ = m.G1
	hR = Fn2072(m, l3, l1+l2<<2, b+96, b+92, l2, b3, hQ+16218)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if hR < 0 {
		goto bs
	}
	if l2 != 0 {
		b5 = I
		goto o
	}
	if I != 0 {
		b5 = I
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5 + 16218
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5 + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a5 + 95378
	hS = m.G10
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = m.Env.PyErr_Format(m, hT, a5+94797, b+64)
	a = m.M
	goto a
be:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < c5 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = c5 + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b4
	goto P
p:
	hz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hz {
		goto V
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hA
	if hA != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	if ar == 0 {
		goto q
	}
	hB = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hB {
		goto q
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hC
	if hC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
q:
	if av == 0 {
		goto r
	}
	hD = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hD {
		goto r
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hE
	if hE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
r:
	if au == 0 {
		goto s
	}
	hF = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hF {
		goto s
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hG
	if hG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
s:
	if at == 0 {
		goto t
	}
	hH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hH {
		goto t
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hI
	if hI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
t:
	if as == 0 {
		H = aq
		goto c
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hJ {
		H = aq
		goto c
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hK
	if hK != 0 {
		H = aq
		goto c
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	H = aq
	goto c
W:
	hy = m.G1
	Fn1806(m, hy+16191, hs, hy+2056)
	a = m.M
	aq = 0
	ar = ht
	as = hu
	at = hv
	au = hw
	av = hx
	goto p
l:
	a3 = 0
	hs = 1125
	ht = a3
	hu = a3
	hv = a3
	hw = a3
	hx = a3
	goto W
bh:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto bv
	}
	h0 = m.G15
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = m.Env.PyErr_GivenExceptionMatches(m, dd, h1)
	a = m.M
	if h2 == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	de = Fn1813(m, b6)
	a = m.M
	if de == 0 {
		goto l
	}
	B = de
	goto Q
bi:
	b7 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	df = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < df {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = df + 1
bw:
	dg = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dg {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dg + 1
bx:
	dh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dh {
		goto X
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = di
	if di != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
X:
	U = b8
	ax = b7
	dj = b + 96
	dk = 2
	goto bj
i:
	if R == 0 {
		goto u
	}
	hh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hh {
		goto u
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hi
	if hi != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
u:
	if T == 0 {
		goto v
	}
	hj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hj {
		goto v
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hk
	if hk != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
v:
	if P == 0 {
		goto w
	}
	hl = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hl {
		goto w
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hm
	if hm != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
w:
	if Q == 0 {
		goto x
	}
	hn = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hn {
		goto x
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ho
	if ho != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
x:
	if S == 0 {
		goto y
	}
	hp = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hp {
		goto y
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hq
	if hq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
y:
	hr = m.G1
	Fn1806(m, hr+16191, bX, hr+2056)
	a = m.M
	aq = 0
	ar = bW
	as = bY
	at = bZ
	au = b0
	av = b1
	goto p
Y:
	hf = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hf {
		P = bK
		bW = bL
		Q = bN
		R = bO
		bX = bP
		bY = bQ
		bZ = bR
		b0 = bS
		b1 = bT
		S = bU
		T = bV
		goto i
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hg
	if hg != 0 {
		P = bK
		bW = bL
		Q = bN
		R = bO
		bX = bP
		bY = bQ
		bZ = bR
		b0 = bS
		b1 = bT
		S = bU
		T = bV
		goto i
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	P = bK
	bW = bL
	Q = bN
	R = bO
	bX = bP
	bY = bQ
	bZ = bR
	b0 = bS
	b1 = bT
	S = bU
	T = bV
	goto i
e:
	c2 = 0
	bK = c2
	bL = aU
	bM = aV
	bN = c2
	bO = aW
	bP = aX
	bQ = aY
	bR = aZ
	bS = a0
	bT = a1
	bU = c2
	bV = a2
	goto Y
b:
	aU = ai
	aV = aj
	aW = ak
	aX = al
	aY = am
	aZ = an
	a0 = ao
	a1 = ap
	a2 = 0
	goto e
z:
	ai = cW
	aj = cX
	ak = cY
	al = cZ
	am = e
	an = f
	ao = c1
	ap = c0
	goto b
Z:
	cW = c
	cX = d
	cY = 0
	cZ = hc
	c0 = hd
	c1 = he
	goto z
aa:
	ai = c
	aj = d
	ak = 0
	al = 1131
	am = e
	an = f
	ao = n
	ap = c
	goto b
A:
	if bA == 0 {
		P = by
		bW = bz
		Q = bB
		R = bC
		bX = bD
		bY = bE
		bZ = bF
		b0 = bG
		b1 = bH
		S = bI
		T = bJ
		goto i
	}
	bK = by
	bL = bz
	bM = bA
	bN = bB
	bO = bC
	bP = bD
	bQ = bE
	bR = bF
	bS = bG
	bT = bH
	bU = bI
	bV = bJ
	goto Y
j:
	ha = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ha {
		goto ab
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hb
	if hb != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ab:
	by = bv
	bz = bm
	bA = bn
	bB = bu
	bC = bx
	bD = bo
	bE = bp
	bF = bq
	bG = br
	bH = bs
	bI = bt
	bJ = bw
	goto A
ac:
	g8 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < g8 {
		goto ad
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = g9
	if g9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
ad:
	v = 0
	if cR == v {
		by = v
		bz = aT
		bA = cQ
		bB = v
		bC = v
		bD = cS
		bE = cT
		bF = cU
		bG = cV
		bH = aT
		bI = v
		bJ = v
		goto A
	}
	bm = aT
	bn = cQ
	ah = cR
	bo = cS
	bp = cT
	bq = cU
	br = cV
	bs = aT
	bt = v
	bu = v
	bv = v
	bw = v
	bx = v
	goto j
ae:
	if 1073741823 < b9 {
		bd = ba
		d = bb
		ay = bc
		goto m
	}
	dw = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dw
	if dw != 0 {
		bd = ba
		d = bb
		ay = bc
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bd = ba
	d = bb
	ay = bc
	goto m
bl:
	a8 = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if a8 != 0 {
		goto by
	}
	dv = 0
bz:
	a9 = 0
	cQ = dv
	bl = p
	cR = 0
	cS = 1125
	cT = a9
	cU = a9
	cV = a9
	aT = a9
	goto ac
bm:
	ds = dr + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = ds
	dt = 0
	ba = dt
	b9 = ds
	bb = p
	bc = dt
	goto ae
bA:
	h8 = *(*int32)(unsafe.Add(a, uint32(p)))
	ba = -1
	b9 = h8
	bb = a8
	bc = du
	goto ae
by:
	h7 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	du = *(*int32)(unsafe.Add(a, uint32(h7)+112))
	if du != 0 {
		goto bA
	}
	dv = a8
	goto bz
af:
	cQ = d
	bl = g5
	cR = g6
	cS = g7
	cT = e
	cU = f
	cV = n
	aT = c
	goto ac
ag:
	g5 = Y
	g6 = 0
	g7 = 1131
	goto af
ah:
	ai = c
	aj = d
	ak = cj
	al = 1132
	am = e
	an = f
	ao = n
	ap = c
	goto b
ai:
	aU = c
	aV = d
	aW = 0
	aX = co
	aY = e
	aZ = f
	a0 = n
	a1 = c
	a2 = cp
	goto e
aj:
	cW = c
	cX = d
	cY = cj
	cZ = 1133
	c0 = g
	c1 = i
	goto z
ak:
	bm = c
	bn = d
	ah = w
	bo = g0
	bp = e
	bq = f
	br = i
	bs = g
	bt = g1
	bu = g2
	bv = g3
	bw = g4
	bx = 0
	goto j
al:
	gZ = 0
	g0 = gW
	g1 = gX
	g2 = gY
	g3 = gZ
	g4 = gZ
	goto ak
am:
	gV = 0
	gW = 1133
	gX = gV
	gY = gV
	goto al
an:
	gW = 1133
	gX = 0
	gY = x
	goto al
B:
	aU = c
	aV = d
	aW = F
	aX = fU
	aY = e
	aZ = o
	a0 = i
	a1 = g
	a2 = bi
	goto e
C:
	bm = c
	bn = d
	ah = cI
	bo = cJ
	bp = cK
	bq = o
	br = i
	bs = g
	bt = cL
	bu = cM
	bv = cN
	bw = cO
	bx = cP
	goto j
ao:
	cI = G
	cJ = gQ
	cK = e
	cL = gR
	cM = gS
	cN = gT
	cO = gU
	cP = 0
	goto C
ap:
	cH = 0
	gQ = gO
	gR = gP
	gS = cH
	gT = cH
	gU = cH
	goto ao
aq:
	gO = 1137
	gP = 0
	goto ap
ar:
	cG = 0
	cI = G
	cJ = 1135
	cK = e
	cL = cD
	cM = cG
	cN = cG
	cO = cG
	cP = ag
	goto C
bB:
	ai = c
	aj = d
	ak = 0
	al = 1139
	am = z
	an = o
	ao = i
	ap = g
	goto b
as:
	cW = j
	cX = dR
	cY = 0
	cZ = dS
	c0 = k
	c1 = l
	goto z
h:
	dD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dD {
		goto at
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dE
	if dE != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
at:
	dF = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[61])))
	ce = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[63])))
	ih = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, ig, ce, ih)
	a = m.M
	if aA == 0 {
		goto bC
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dG {
		r = aA
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dG + 1
	r = aA
au:
	E = m.Env.PyList_AsTuple(m, h)
	a = m.M
	if E != 0 {
		goto bD
	}
	dR = r
	dS = 1140
	goto as
bn:
	dB = m.T0[ay].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if dB != 0 {
		W = q
		c = dB
		goto bp
	}
	dC = m.Env.PyErr_Occurred(m)
	a = m.M
	if dC == 0 {
		goto h
	}
	ic = m.G25
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = Fn1841(m, dC, id)
	a = m.M
	if ie != 0 {
		goto bE
	}
	dR = d
	dS = 1125
	goto as
S:
	*(*int32)(unsafe.Add(a, uint32(cc))) = dA + 1
	cd = cc
	goto T
bo:
	if dx <= q {
		goto h
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d+16+q<<2)))
	dz = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < dz {
		cd = cb
		goto T
	}
	cc = cb
	dA = dz
	goto S
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
av:
	hs = 1140
	ht = j
	hu = e
	hv = f
	hw = l
	hx = k
	goto W
bC:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto bF
	}
	ii = m.G15
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = m.Env.PyErr_GivenExceptionMatches(m, dH, ij)
	a = m.M
	if ik == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	dI = Fn1813(m, ce)
	a = m.M
	if dI == 0 {
		goto av
	}
	r = dI
	goto au
bD:
	dJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+52))
	dL = *(*int32)(unsafe.Add(a, uint32(dJ)+56))
	if dL == 0 {
		goto aw
	}
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	if dM == 0 {
		goto aw
	}
	il = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, r, E)
	a = m.M
	be = il
ax:
	if be != 0 {
		goto bG
	}
	aB = 0
	bm = j
	bn = r
	ah = E
	bo = 1140
	bp = e
	bq = f
	br = l
	bs = k
	bt = aB
	bu = aB
	bv = aB
	bw = aB
	bx = aB
	goto j
aw:
	if dK == 0 {
		goto bH
	}
	im = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	if im != 0 {
		in = Fn2119(m, r, E)
		a = m.M
		be = in
		goto ax
	}
bH:
	io = Fn2120(m, r, E)
	a = m.M
	be = io
	goto ax
bG:
	dN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dN {
		goto ay
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dO
	if dO != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ay:
	dP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dP {
		goto az
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dQ
	if dQ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
az:
	aq = be
	ar = j
	as = e
	at = f
	au = l
	av = k
	goto p
bq:
	dX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dX {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dX + 1
bI:
	if k == 0 {
		goto D
	}
	dY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dY {
		goto D
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dZ
	if dZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	it = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[64])))
	d0 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < d0 {
		n = cf
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = d0 + 1
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[64])))
	n = iv
bJ:
	if l == 0 {
		goto E
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d1 {
		goto E
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d2
	if d2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	d3 = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[61])))
	cg = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[65])))
	ix = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, iw, cg, ix)
	a = m.M
	if aC == 0 {
		goto bK
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d4 {
		C = aC
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = d4 + 1
	C = aC
aA:
	iB = *(*int32)(unsafe.Add(a, uint32(C)+4))
	iC = m.G21
	if iB == iC {
		goto bL
	}
	eb = -2147483647
	aD = C
	X = 0
	ec = V
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	ed = 0
	Y = Fn1802(m, aD, ec, eb, ed)
	a = m.M
	if X == ed {
		goto F
	}
	ee = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ee {
		goto F
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ef
	if ef != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
F:
	eg = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eg {
		goto aB
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eh
	if eh != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aB:
	cj = 0
	if Y != 0 {
		goto bN
	}
	ai = c
	aj = d
	ak = cj
	al = 1131
	am = e
	an = f
	ao = n
	ap = c
	goto b
U:
	is = m.Env.PyList_Append(m, h, c)
	a = m.M
	if is != -1 {
		q = W
		j = c
		goto d
	}
	hc = 1127
	hd = k
	he = l
	goto Z
bK:
	d5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d5 == 0 {
		goto bO
	}
	iy = m.G15
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = m.Env.PyErr_GivenExceptionMatches(m, d5, iz)
	a = m.M
	if iA == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	d6 = Fn1813(m, cg)
	a = m.M
	if d6 == 0 {
		goto aa
	}
	C = d6
	goto aA
bL:
	ch = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(C)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < d7 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = d7 + 1
bP:
	d8 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < d8 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = d8 + 1
bQ:
	d9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d9 {
		goto aC
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ea
	if ea != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aC:
	eb = 2
	aD = ch
	X = ci
	ec = b + 96
	goto bM
bN:
	ei = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[61])))
	ck = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[66])))
	iE = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, iD, ck, iE)
	a = m.M
	if aE == 0 {
		goto bR
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ej {
		Z = aE
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = ej + 1
	Z = aE
aD:
	em = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < em {
		goto aE
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = en
	if en != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aE:
	eo = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eo {
		goto aF
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ep
	if ep != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aF:
	if Y == Z {
		goto bS
	}
	g = c
	i = n
G:
	eW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[61])))
	cr = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[67])))
	iY = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, iX, cr, iY)
	a = m.M
	if aI == 0 {
		goto bT
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eX {
		w = aI
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = eX + 1
	w = aI
aG:
	e0 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[61])))
	cs = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[68])))
	i3 = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, i2, cs, i3)
	a = m.M
	if aJ == 0 {
		goto bU
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e1 {
		x = aJ
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e1 + 1
	x = aJ
aH:
	e4 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[61])))
	ct = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[69])))
	i8 = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, i7, ct, i8)
	a = m.M
	if aK == 0 {
		goto bV
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < e5 {
		J = aK
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = e5 + 1
	J = aK
aI:
	jc = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jd = m.G21
	if jc == jd {
		goto bW
	}
	fc = -2147483647
	fd = V
	ac = x
	K = 0
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	je = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[70])))
	if L == 0 {
		fn = J
		fo = ac
		fp = K
		goto bY
	}
	fe = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fe {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = fe + 1
bZ:
	aL = m.Env.PyObject_Vectorcall(m, ac, fd, fc, L)
	a = m.M
	if K == 0 {
		goto H
	}
	ff = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ff {
		goto H
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fg
	if fg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	fh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fh {
		goto aJ
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fi
	if fi != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aJ:
	fj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fj {
		goto aK
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fk
	if fk != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aK:
	fl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fl {
		goto aL
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fm
	if fm != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aL:
	if aL != 0 {
		goto b0
	}
	cw = 0
	fn = cw
	fo = cw
	fp = cw
bY:
	g0 = 1133
	g1 = fn
	g2 = fo
	g3 = fp
	g4 = 0
	goto ak
bR:
	ek = m.Env.PyErr_Occurred(m)
	a = m.M
	if ek == 0 {
		goto b1
	}
	iF = m.G15
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_GivenExceptionMatches(m, ek, iG)
	a = m.M
	if iH == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b1:
	el = Fn1813(m, ck)
	a = m.M
	if el == 0 {
		goto ag
	}
	Z = el
	goto aD
bS:
	eq = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[61])))
	cl = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[62])))
	iJ = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, iI, cl, iJ)
	a = m.M
	if aF == 0 {
		goto b2
	}
	er = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < er {
		D = aF
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = er + 1
	D = aF
aM:
	iN = *(*int32)(unsafe.Add(a, uint32(D)+4))
	iO = m.G21
	if iN == iO {
		goto b3
	}
	aG = D
	ey = -2147483647
	aa = 0
	ez = V
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	eA = 0
	ab = Fn1802(m, aG, ez, ey, eA)
	a = m.M
	if aa == eA {
		goto I
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eB {
		goto I
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eC
	if eC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
I:
	eD = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eD {
		goto aN
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eE
	if eE != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aN:
	co = 1132
	cp = 0
	if ab == cp {
		goto ai
	}
	s = m.Env.PyObject_GetIter(m, ab)
	a = m.M
	if s != 0 {
		goto b5
	}
	aU = c
	aV = d
	aW = ab
	aX = co
	aY = e
	aZ = f
	a0 = n
	a1 = c
	a2 = cp
	goto e
b2:
	es = m.Env.PyErr_Occurred(m)
	a = m.M
	if es == 0 {
		goto b6
	}
	iK = m.G15
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = m.Env.PyErr_GivenExceptionMatches(m, es, iL)
	a = m.M
	if iM == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b6:
	et = Fn1813(m, cl)
	a = m.M
	if et == 0 {
		goto ah
	}
	D = et
	goto aM
b3:
	cm = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < eu {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = eu + 1
b7:
	ev = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ev {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = ev + 1
b8:
	ew = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ew {
		goto aO
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ex
	if ex != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aO:
	aG = cm
	ey = 2
	aa = cn
	ez = b + 96
	goto b4
b5:
	eF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eF {
		goto aP
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eG
	if eG != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aP:
	iP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+112))
	aH = m.T0[iQ].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aH == 0 {
		goto b9
	}
	bg = m.Env.PySequence_List(m, s)
	a = m.M
	if bg == 0 {
		g5 = s
		g6 = aH
		g7 = 1132
		goto af
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eQ {
		goto aQ
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eR
	if eR != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aQ:
	eS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eS {
		goto aR
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eT
	if eT != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aR:
	eU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eU {
		g = aH
		i = bg
		goto G
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eV
	if eV != 0 {
		g = aH
		i = bg
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = aH
	i = bg
	goto G
b9:
	eH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eH {
		goto aS
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eI
	if eI != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aS:
	cq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(cq)+88))
	if eJ == 0 {
		goto f
	}
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	if eK == 0 {
		goto f
	}
	iR = m.G25
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = Fn1841(m, eK, iS)
	a = m.M
	if iT == 0 {
		goto ai
	}
	bh = *(*int32)(unsafe.Add(a, uint32(cq)+88))
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(cq)+88)) = eL
	if bh == eL {
		goto f
	}
	eM = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eM {
		goto f
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = eN
	if eN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
f:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = eO
	eP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eP + 24961
	iU = m.G24
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = m.Env.PyErr_Format(m, iV, eP+48057, b)
	a = m.M
	ai = c
	aj = d
	ak = eO
	al = co
	am = e
	an = f
	ao = n
	ap = c
	goto b
bT:
	eY = m.Env.PyErr_Occurred(m)
	a = m.M
	if eY == 0 {
		goto ca
	}
	iZ = m.G15
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = m.Env.PyErr_GivenExceptionMatches(m, eY, i0)
	a = m.M
	if i1 == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ca:
	eZ = Fn1813(m, cr)
	a = m.M
	if eZ == 0 {
		goto aj
	}
	w = eZ
	goto aG
bU:
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 == 0 {
		goto cb
	}
	i4 = m.G15
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = m.Env.PyErr_GivenExceptionMatches(m, e2, i5)
	a = m.M
	if i6 == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cb:
	e3 = Fn1813(m, cs)
	a = m.M
	if e3 == 0 {
		goto am
	}
	x = e3
	goto aH
bV:
	e6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e6 == 0 {
		goto cc
	}
	i9 = m.G15
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = m.Env.PyErr_GivenExceptionMatches(m, e6, ja)
	a = m.M
	if jb == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	e7 = Fn1813(m, ct)
	a = m.M
	if e7 == 0 {
		goto an
	}
	J = e7
	goto aI
bW:
	cu = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(x)+12))
	e8 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < e8 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = e8 + 1
cd:
	e9 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < e9 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = e9 + 1
ce:
	fa = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fa {
		goto aT
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fb
	if fb != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aT:
	fc = 2
	fd = b + 96
	ac = cu
	K = cv
	goto bX
b0:
	jf = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jg = m.G21
	if jf == jg {
		goto cf
	}
	ad = 0
	aM = w
	fu = -2147483647
	fv = V
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	fw = 0
	o = Fn1802(m, aM, fv, fu, fw)
	a = m.M
	if ad == fw {
		goto J
	}
	fx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fx {
		goto J
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fy
	if fy != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
J:
	fz = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fz {
		goto aU
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fA
	if fA != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aU:
	fB = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fB {
		goto aV
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fC
	if fC != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aV:
	if o != 0 {
		goto ch
	}
	hc = 1133
	hd = g
	he = i
	goto Z
cf:
	cx = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(w)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fq {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fq + 1
ci:
	fr = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fr {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fr + 1
cj:
	fs = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fs {
		goto aW
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ft
	if ft != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aW:
	ad = cy
	aM = cx
	fu = 2
	fv = b + 96
	goto cg
ch:
	if f == 0 {
		goto K
	}
	fD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fD {
		goto K
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fE
	if fE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bi
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[71])))
	F = Fn1802(m, ji, V, -2147483647, bi)
	a = m.M
	if F == 0 {
		aU = c
		aV = d
		aW = 0
		aX = 1136
		aY = e
		aZ = o
		a0 = i
		a1 = g
		a2 = bi
		goto e
	}
	fF = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[72])))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[73])))
	if fG < 1 {
		goto aX
	}
	jj = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	if jj != 28 {
		goto aX
	}
	fH = m.G1
	fI = fG + -1
	*(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[73]))) = fI
	N = *(*int32)(unsafe.Add(a, uint32(fH+826084+fI<<2)+3932))
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = 0
	c3 = 0
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = c3
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = c3
	*(*int64)(unsafe.Add(a, uint32(N))) = c3
	jk = m.Env.PyObject_Init(m, N, bj)
	a = m.M
	m.Env.PyObject_GC_Track(m, N)
	a = m.M
	O = N
ck:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = F
	fN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fN {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = fN + 1
cl:
	jm = m.G2
	aN = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[74])))
	jo = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[75])))
	jp = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[76])))
	jq = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[77])))
	jr = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[78])))
	G = Fn2089(m, jn, jm+931, jo, O, jp, jq, jr)
	a = m.M
	if G == 0 {
		aP = O
		goto L
	}
	fO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fO {
		goto aY
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fP
	if fP != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aY:
	fQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fQ {
		goto aZ
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fR
	if fR != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aZ:
	fS = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[61])))
	cz = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[79])))
	jt = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, js, cz, jt)
	a = m.M
	if aO == 0 {
		goto cm
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fT {
		y = aO
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = fT + 1
	y = aO
a0:
	jx = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[80])))
	jy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(jy)+72))
	if f1 == 0 {
		goto cn
	}
	jz = m.T0[f1].(func(*base.Module, int32, int32) int32)(m, g, f0)
	a = m.M
	ae = jz
co:
	f2 = 1137
	if ae != 0 {
		goto cp
	}
	cA = 0
	gQ = f2
	gR = cA
	gS = cA
	gT = cA
	gU = y
	goto ao
cm:
	fY = m.Env.PyErr_Occurred(m)
	a = m.M
	if fY == 0 {
		goto cq
	}
	ju = m.G15
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_GivenExceptionMatches(m, fY, jv)
	a = m.M
	if jw == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cq:
	fZ = Fn1813(m, cz)
	a = m.M
	if fZ == 0 {
		goto aq
	}
	y = fZ
	goto a0
L:
	fU = 1136
	fV = m.G1
	Fn1806(m, fV+29368, fU, fV+2056)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fW {
		goto B
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fX
	if fX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	goto B
aX:
	jl = *(*int32)(unsafe.Add(a, uint32(bj)+152))
	fJ = m.T0[jl].(func(*base.Module, int32, int32) int32)(m, bj, 0)
	a = m.M
	if fJ != 0 {
		O = fJ
		goto ck
	}
	fK = m.G5
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < fL {
		aP = fK
		goto L
	}
	fM = m.G5
	*(*int32)(unsafe.Add(a, uint32(fM))) = fL + 1
	aP = fM
	goto L
cn:
	jA = m.Env.PyObject_GetAttr(m, g, f0)
	a = m.M
	ae = jA
	goto co
cp:
	jB = *(*int32)(unsafe.Add(a, uint32(y)+4))
	jC = m.G21
	if jB == jC {
		goto cr
	}
	af = 0
	f7 = -2147483647
	f8 = V
	aQ = y
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af
	f9 = 0
	ag = Fn1802(m, aQ, f8, f7, f9)
	a = m.M
	if af == f9 {
		goto M
	}
	ga = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ga {
		goto M
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gb
	if gb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
M:
	gc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gc {
		goto a1
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gd
	if gd != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a1:
	ge = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ge {
		goto a2
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gf
	if gf != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a2:
	cD = 0
	if ag == cD {
		gO = f2
		gP = cD
		goto ap
	}
	gg = *(*int32)(unsafe.Add(a, uint32(G)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+112))
	if gh == 0 {
		goto ct
	}
	gi = m.T0[gh].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if gi != 0 {
		z = gi
		goto cu
	}
	gj = Fn2090(m, ag)
	a = m.M
	if gj == 0 {
		goto ar
	}
	z = gj
cu:
	gk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gk {
		goto a3
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gl
	if gl != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a3:
	gm = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gm {
		goto a4
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gn
	if gn != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a4:
	if e == 0 {
		goto N
	}
	gp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gp {
		goto N
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gq
	if gq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	gr = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[61])))
	cE = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[66])))
	jE = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, jD, cE, jE)
	a = m.M
	if aR == 0 {
		goto cv
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gs {
		A = aR
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = gs + 1
	A = aR
a5:
	t = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if t != 0 {
		goto cw
	}
	cF = 0
	gD = cF
	gE = cF
	gF = cF
cx:
	by = gD
	bz = c
	bA = d
	bB = gE
	bC = gF
	bD = 1139
	bE = z
	bF = o
	bG = i
	bH = g
	bI = 0
	bJ = A
	goto A
cr:
	cB = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(y)+12))
	f3 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < f3 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = f3 + 1
cy:
	f4 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < f4 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = f4 + 1
cz:
	f5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < f5 {
		goto a6
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = f6
	if f6 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a6:
	af = cC
	f7 = 2
	f8 = b + 96
	aQ = cB
	goto cs
a7:
	goto bB
a8:
	gM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gM {
		q = W
		j = c
		e = z
		f = o
		k = g
		l = i
		goto d
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gN
	if gN != 0 {
		q = W
		j = c
		e = z
		f = o
		k = g
		l = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	q = W
	j = c
	e = z
	f = o
	k = g
	l = i
	goto d
ct:
	jO = *(*int32)(unsafe.Add(a, uint32(gg)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jO
	jP = m.G1
	jQ = m.G10
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = m.Env.PyErr_Format(m, jR, jP+32630, b+16)
	a = m.M
	goto ar
cv:
	gt = m.Env.PyErr_Occurred(m)
	a = m.M
	if gt == 0 {
		goto cA
	}
	jF = m.G15
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = m.Env.PyErr_GivenExceptionMatches(m, gt, jG)
	a = m.M
	if jH == 0 {
		goto a7
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cA:
	gu = Fn1813(m, cE)
	a = m.M
	if gu == 0 {
		goto a7
	}
	A = gu
	goto a5
cB:
	gG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gG {
		goto a9
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gH
	if gH != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a9:
	gI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gI {
		goto ba
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gJ
	if gJ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ba:
	gK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gK <= bk {
		goto bb
	}
	if bk <= gK>>1 {
		goto bb
	}
	gL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gL {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = gL + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bk + 1
	jM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(jM+bk<<2))) = u
	goto a8
cw:
	gv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gv {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gv + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = c
	gw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gw {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = gw + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = o
	gx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gx {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = gx + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = z
	gy = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+52))
	gA = *(*int32)(unsafe.Add(a, uint32(gy)+56))
	if gA == 0 {
		goto bc
	}
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+4))
	if gB == 0 {
		goto bc
	}
	jI = m.T0[gB].(func(*base.Module, int32, int32) int32)(m, A, t)
	a = m.M
	u = jI
bd:
	if u != 0 {
		goto cB
	}
	gC = 0
	gD = gC
	gE = gC
	gF = t
	goto cx
bc:
	if gz == 0 {
		goto cG
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(gz)+12))
	if jJ != 0 {
		jK = Fn2119(m, A, t)
		a = m.M
		u = jK
		goto bd
	}
cG:
	jL = Fn2120(m, A, t)
	a = m.M
	u = jL
	goto bd
bb:
	jN = m.Env.PyList_Append(m, h, u)
	a = m.M
	if jN != -1 {
		goto a8
	}
	aS = 0
	cI = u
	cJ = 1139
	cK = z
	cL = aS
	cM = aS
	cN = aS
	cO = aS
	cP = aS
	goto C
}
func Fn4629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gv, b, cB, gw, bp, bq, cC, br, cD, gx, gy, cE, gz, cF, gA, cG int32
	var bs, gB, aN, gC, gD, gE, aO, cH, cI, aP, cJ, bt, bu, cK, gF, cL int32
	var gG, gH, gI, aQ, bv, U, gJ, cM, cN, cO, gK, gL, gM, aR, cP, cQ int32
	var cR, f, cS, aS, V, gN, bw, bx, by, bz, gO, bA, cT, gP, cU, gQ int32
	var gR, gS, cV, gT, gU, cW, bB, cX, cY, cZ, gV, gW, gX, gY, gZ, g0 int32
	var g1, g2, W, o, c0, g3, g4, g5, g6, bC, g7, g8, c1, g9, ha, i int32
	var bD, X, c2, c3, hb, hc, bE, c4, c5, bF, hd, bG, g, c6, aT, k int32
	var he, hf, bH, ak, bI, c7, bJ, c8, c9, da, db, al, dc, bK, bL, bM int32
	var hg, hh, bN, dd, de, hi, df, hj, hk, am, dg, aU, an, dh, di, bO int32
	var dj, dk, aV, hl, hm, Y, hn, ho, dl, dm, dn, Z, ao, do, c, bP int32
	var B, bQ, bR, bS, p, hp, dp, hq, dq, hr, hs, l, ht, hu, hv, hw int32
	var dr, ds, dt, du, dv, bT, dw, dx, hx, bU, hy, ap, dy, dz, hz, hA int32
	var hB, dA, bV, d, aq, hC, bW, G, hD, dB, bX, dC, bY, dD, hE, H int32
	var h, j, dE, dF, hF, bZ, hG, ar, dG, dH, hH, hI, hJ, b0, I, hK int32
	var dI, hL, dJ, hM, hN, q, dK, dL, hO, hP, aa, ab, dM, dN, b1, b2 int32
	var dO, dP, C, J, aW, aX, dQ, aY, dR, dS, dT, dU, dV, hQ, dW, dX int32
	var dY, r, as, dZ, aZ, d0, hR, hS, d1, hT, b3, hU, at, d2, d3, hV int32
	var hW, hX, d4, d5, u, hY, d6, hZ, d7, h0, h1, v, d8, d9, ea, h2 int32
	var h3, b4, b5, eb, ec, ed, ee, ac, au, ef, eg, h4, h5, eh, b6, ei int32
	var ej, ek, el, em, en, eo, a0, h6, ep, eq, b7, er, es, et, eu, h7 int32
	var ev, h8, ew, ex, ey, a1, ez, eA, h9, a2, a3, av, ad, ae, af, eB int32
	var eC, eD, w, x, b8, a4, eE, eF, eG, eH, ia, K, D, ib, eI, ic int32
	var id, ie, ig, ih, b9, eJ, ca, eK, ii, eL, cb, eM, ij, ik, cc, cd int32
	var eN, il, eO, im, in, io, ip, eP, eQ, a5, iq, eR, ir, is, it, iu int32
	var iv, ag, eS, a6, eT, eU, eV, eW, eX, eY, eZ, a7, e0, e1, e2, a8 int32
	var e3, e4, e5, a9, e6, e7, e8, ba, e9, fa, fb, fc, fd, fe, ff, fg int32
	var E, fh, L, iw, fi, ix, fj, iy, iz, s, bb, fk, fl, fm, iA, ce int32
	var fn, iB, iC, cf, fo, fp, e, iD, cg, fq, iE, ch, fr, iF, fs, ft int32
	var iG, aw, ci, fu, cj, fv, fw, fx, fy, ax, fz, ck, cl, cm, iH, iI int32
	var cn, fA, iJ, iK, iL, iM, ay, fB, bc, y, iN, iO, iP, iQ, iR, bd int32
	var fC, fD, az, fE, co, cp, t, fF, fG, fH, fI, fJ, fK, iS, n, cq int32
	var fL, aA, z, iT, iU, ah, ai, fM, fN, cr, cs, fO, fP, F, N, be int32
	var bf, fQ, aB, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, ct, cu, cv int32
	var cw, cx, bg, bh, cy, cz, cA, f1, O, P, bi, aC, aD, aE, aF, aG int32
	var aH, bj, f2, f3, f4, f5, aI, f6, f7, aJ, bk, f8, f9, bl, ga, gb int32
	var bm, gc, gd, ge, gf, gg, gh, gi, Q, R, S, A, T, gj, gk, gl int32
	var gm, gn, gp, bn, gq, gr, bo, gs, gt, aK, aL int32
	var iV int64
	var iW, iX, gu, aM, aj float64
	_, _, _ = gE, gJ, gM
	gv = m.G0
	b = gv - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	cB = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gw
	iV = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iV
	if l3 == 0 {
		goto ae
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bp < 0 {
		goto u
	}
	if bp == 0 {
		goto ae
	}
	switch l2 {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
		goto aS
	default:
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 12240
	gJ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aU
	}
	cM = U + 7248
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cM
	if l2 < 1 {
		goto aW
	}
	cN = 2
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cN
	if l2 < 1 {
		goto aY
	}
	cO = U + 24961
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cO
	gK = m.G10
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_Format(m, gL, U+94797, b)
	a = m.M
i:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aR == 0 {
		goto v
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cP {
		goto v
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = cQ
	if cQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
v:
	cR = m.G1
	Fn4470(m, cR+12210, 44, cR+1187)
	a = m.M
	aK = 0
	aL = b
j:
	m.G0 = aL + 96
	return aK
k:
	if T == 0 {
		goto w
	}
	gj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gj {
		goto w
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gk
	if gk != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
w:
	if R == 0 {
		goto x
	}
	gl = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gl {
		goto x
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gm
	if gm != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
x:
	if S == 0 {
		goto y
	}
	gn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gn {
		goto y
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gp
	if gp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
y:
	bn = *(*int32)(unsafe.Add(a, uint32(A)+72))
	if bn == 0 {
		goto z
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gq {
		goto z
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gr
	if gr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
z:
	bo = *(*int32)(unsafe.Add(a, uint32(A)+76))
	if bo == 0 {
		aK = Q
		aL = A
		goto j
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gs {
		aK = Q
		aL = A
		goto j
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gt
	if gt != 0 {
		aK = Q
		aL = A
		goto j
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	aK = Q
	aL = A
	goto j
ah:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bk == 0 {
		goto A
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < f8 {
		goto A
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = f9
	if f9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
A:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bl == 0 {
		goto B
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ga {
		goto B
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gb
	if gb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
B:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bm == 0 {
		goto C
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gc {
		goto C
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gd
	if gd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
C:
	if aJ == 0 {
		goto D
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ge {
		goto D
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gf
	if gf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
D:
	if aI == 0 {
		goto E
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gg {
		goto E
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gh
	if gh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
E:
	gi = m.G1
	Fn4470(m, gi+12210, f7, gi+1187)
	a = m.M
	Q = 0
	R = f4
	S = f5
	A = b
	T = f6
	goto k
d:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bj == 0 {
		goto F
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < f2 {
		goto F
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = f3
	if f3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
F:
	f4 = aC
	f5 = aD
	aI = aE
	f6 = aF
	f7 = aG
	aJ = aH
	goto ah
b:
	bi = 0
	aC = bi
	aD = bi
	aE = O
	aF = bi
	aG = P
	aH = bi
	goto d
G:
	hp = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[83])))
	hq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(hq)+72))
	if dq == 0 {
		goto a0
	}
	hr = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, B, dp)
	a = m.M
	l = hr
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	if l != 0 {
		goto a2
	}
	cu = 0
	cv = 46
ai:
	cw = 0
	f4 = cu
	f5 = cw
	aI = cw
	f6 = p
	f7 = cv
	aJ = cw
	goto ah
a3:
	cV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gT = m.G34
	gU = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[84])))
	if cV != gT {
		goto a4
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bB&1 == 0 {
		goto a5
	}
	cX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cX {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cX + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	o = f
a7:
	c0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g3 = m.G33
	g4 = m.G1
	if c0 != g3 {
		goto a8
	}
	iX = *(*float64)(unsafe.Add(a, uint32(o)+8))
	aM = iX
l:
	ha = m.Env.PyFloat_FromDouble(m, base.F64_add(aM, float64(0.999)))
	a = m.M
	i = ha
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	bD = 0
	X = 45
	if i == bD {
		O = bD
		P = X
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c2 {
		goto aj
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c3
	if c3 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aj:
	hb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hc = m.G34
	if hb != hc {
		goto ba
	}
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bE {
		c5 = bE
		goto bb
	}
	c4 = bE + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = c4
	c5 = c4
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	bG = c5
	g = i
bc:
	if 1073741823 < bG {
		goto ak
	}
	c6 = bG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c6
	if c6 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ak:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aT
	k = m.Env.PyLong_FromLong(m, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	if k == aT {
		O = aT
		P = X
		goto b
	}
	he = m.G5
	if g == he {
		goto al
	}
	hf = m.G5
	if k == hf {
		goto al
	}
	bH = 0
	if g == k {
		an = bH
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ak != bI {
		goto bd
	}
	al = int32(uint32(ak) >> 3)
be:
	if al == 0 {
		an = bH
		goto m
	}
	if al == 1 {
		goto bf
	}
	dc = al<<2 + 8
	bK = k + dc
	bL = al
	bM = g + dc
bg:
	hg = *(*int32)(unsafe.Add(a, uint32(bM)))
	hh = *(*int32)(unsafe.Add(a, uint32(bK)))
	bN = hg - hh
	if uint32(bL) < 2 {
		am = bN
		goto am
	}
	dd = -4
	if bN == 0 {
		bK = bK + dd
		bL = bL + -1
		bM = bM + dd
		goto bg
	}
	am = bN
am:
	if am == 0 {
		an = bH
		goto m
	}
	if ak&2 != 0 {
		goto bh
	}
	dg = am
bi:
	aU = dg
H:
	an = base.B2i32(0 < aU)
m:
	dh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dh {
		goto an
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = di
	if di != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
an:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bO
	if an == bO {
		goto bj
	}
	dj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dj {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dj + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
bl:
	dm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dm {
		goto ao
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dn
	if dn != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ao = *(*int32)(unsafe.Add(a, uint32(Z)))
	if ao < 1073741824 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
I:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = do
	c = f
	bP = do
	B = cS
	bQ = V
	bR = V
	bS = V
	p = Z
	goto G
ap:
	gO = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[85])))
	cT = *(*int32)(unsafe.Add(a, uint32(bA)))
	gP = m.G5
	if 1073741823 < cT {
		c = gP
		bP = 1
		B = bw
		bQ = bx
		bR = by
		bS = bz
		p = bA
		goto G
	}
	cU = 1
	*(*int32)(unsafe.Add(a, uint32(bA))) = cT + cU
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[85])))
	gS = m.G5
	c = gS
	bP = cU
	B = bw
	bQ = bx
	bR = by
	bS = bz
	p = gR
	goto G
J:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aS
	V = b + 60
	gN = m.G5
	if f != gN {
		goto a3
	}
	bw = cS
	bx = V
	by = V
	bz = V
	goto ap
ae:
	switch l2 + -1 {
	case 0:
		bt = 0
		goto aq
	case 1:
		goto bn
	default:
		goto aT
	}
u:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aO == 0 {
		goto i
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cH {
		goto i
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = cI
	if cI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	goto i
af:
	gx = m.G1
	gy = Fn4623(m, l3, l1+l2<<2, b+56, b+72, l2, bp, gx+12240)
	a = m.M
	if gy < 0 {
		goto u
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cE != 0 {
		bs = cE
		goto bo
	}
	gz = m.G5
	cF = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < cF {
		goto bp
	}
	gA = m.G5
	*(*int32)(unsafe.Add(a, uint32(gA))) = cF + 1
bp:
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cG
	bs = cG
bo:
	if l2 != 0 {
		f = bs
		goto J
	}
	gB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if gB != 0 {
		f = bs
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN + 12240
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aN + 95378
	gC = m.G10
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, aN+94797, b+32)
	a = m.M
	goto u
ag:
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	cD = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cD {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cD + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	goto af
aS:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cC {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cC + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bq
	goto ag
aq:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	cK = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cK {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cK + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	if bt != 0 {
		f = bt
		goto J
	}
	gF = m.G5
	cL = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < cL {
		goto bt
	}
	gG = m.G5
	*(*int32)(unsafe.Add(a, uint32(gG))) = cL + 1
bt:
	gH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aQ
	bv = b + 60
	bw = gI
	bx = bv
	by = bv
	bz = bv
	goto ap
bn:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cJ {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cJ + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aP
	bt = aP
	goto aq
aU:
	cM = U + 7675
	goto aV
aW:
	cN = 1
	goto aX
aY:
	cO = U + 95378
	goto aZ
n:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	if W != 0 {
		o = W
		goto a7
	}
	O = 0
	P = 45
	goto b
bv:
	gZ = m.G34
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+48))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+8))
	g2 = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, f, cW)
	a = m.M
	W = g2
	goto n
a4:
	gW = m.G33
	if cV != gW {
		goto bw
	}
	iW = *(*float64)(unsafe.Add(a, uint32(f)+8))
	gX = m.Env.PyFloat_FromDouble(m, base.F64_mul(iW, float64(1000)))
	a = m.M
	W = gX
	goto n
a5:
	if bB&-8 != 8 {
		goto bv
	}
	cY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bB&2 != 0 {
		goto bx
	}
	cZ = cY
by:
	gV = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(cZ)*1000)
	a = m.M
	W = gV
	goto n
bx:
	cZ = 0 - cY
	goto by
bw:
	gY = m.Env.PyNumber_Multiply(m, f, cW)
	a = m.M
	W = gY
	goto n
a8:
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[86])))
	g6 = m.G34
	if c0 != g6 {
		goto bz
	}
	bC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if bC&1 != 0 {
		aM = float64(0)
		goto l
	}
	if 15 < uint32(bC) {
		goto bA
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aM = base.F64_convert_i32_s(g7 * (1 - bC&2))
	goto l
bz:
	g9 = m.Env.PyNumber_Add(m, o, g5)
	a = m.M
	i = g9
	goto a9
bA:
	gu = m.Env.PyLong_AsDouble(m, o)
	a = m.M
	if base.F64_ne(gu, float64(-1)) != 0 {
		aM = gu
		goto l
	}
	g8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g8 == 0 {
		aM = float64(-1)
		goto l
	}
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c1
	O = c1
	P = 45
	goto b
ba:
	bF = m.Env.PyNumber_Long(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bF
	if bF == 0 {
		O = bD
		P = X
		goto b
	}
	hd = *(*int32)(unsafe.Add(a, uint32(i)))
	bG = hd
	g = bF
	goto bc
bf:
	hj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	hk = *(*int32)(unsafe.Add(a, uint32(k)+12))
	am = hj - hk
	goto am
al:
	de = 0
	hi = m.Env.PyObject_RichCompare(m, g, k, int32(4))
	a = m.M
	df = Fn4630(m, hi)
	a = m.M
	if df < de {
		O = de
		P = X
		goto b
	}
	an = df
	goto m
bd:
	c7 = 3
	bJ = ak & c7
	c8 = bI & c7
	if !(uint32(bJ) <= uint32(c8)) {
		aU = -1
		goto H
	}
	if !(uint32(c8) <= uint32(bJ)) {
		aU = 1
		goto H
	}
	c9 = 3
	da = int32(uint32(ak) >> (uint(c9) % 32))
	db = (da - int32(uint32(bI)>>(uint(c9)%32))) * (1 - bJ)
	if db != 0 {
		aU = db
		goto H
	}
	al = da
	goto be
bh:
	dg = 0 - am
	goto bi
bj:
	dk = 0
	aV = m.Env.PyLong_FromLong(m, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	if aV == dk {
		O = bO
		P = X
		goto b
	}
	hl = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	hm = m.G34
	if hl == hm {
		dl = aV
		goto bB
	}
	Y = 0
	hn = Fn4631(m, b+80)
	a = m.M
	if hn < Y {
		aC = Y
		aD = Y
		aE = Y
		aF = Y
		aG = X
		aH = Y
		goto d
	}
	ho = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dl = ho
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dl
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(Z))) = ao + 1
	if ao == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ao
	if ao != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto I
a0:
	hs = m.Env.PyObject_GetAttr(m, B, dp)
	a = m.M
	l = hs
	goto a1
K:
	f1 = 0
	aC = f1
	aD = f1
	aE = cy
	aF = p
	aG = cz
	aH = cA
	goto d
o:
	cy = bg
	cz = bh
	cA = 0
	goto K
bC:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cx
	Q = ct
	R = cx
	S = cx
	A = b
	T = p
	goto k
a2:
	ht = m.G12
	if l == ht {
		goto ar
	}
	hu = m.G11
	if l == hu {
		goto ar
	}
	hv = m.G5
	if l != hv {
		goto bD
	}
ar:
	hw = m.G12
	dt = base.B2i32(l == hw)
bE:
	du = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < du {
		goto as
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dv
	if dv != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
as:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bT
	if dt == bT {
		goto bF
	}
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dw
	dx = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[87])))
	bU = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[88])))
	hy = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, hx, bU, hy)
	a = m.M
	if ap == dw {
		goto bG
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dy {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dy + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	L = ap
bI:
	iw = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[89])))
	ix = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(ix)+72))
	if fj == 0 {
		goto bJ
	}
	iy = m.T0[fj].(func(*base.Module, int32, int32) int32)(m, L, fi)
	a = m.M
	s = iy
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	bb = 47
	if s != 0 {
		goto bL
	}
	bg = 0
	bh = bb
	goto o
bD:
	dr = 0
	ds = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if dr <= ds {
		dt = ds
		goto bE
	}
	bg = dr
	bh = 46
	goto o
bF:
	d = m.Env.PyList_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	if d != 0 {
		goto bM
	}
	cu = bT
	cv = 49
	goto ai
bG:
	dz = m.Env.PyErr_Occurred(m)
	a = m.M
	if dz == 0 {
		goto at
	}
	hz = m.G15
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_GivenExceptionMatches(m, dz, hA)
	a = m.M
	if hB != 0 {
		goto bN
	}
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dA
	bg = dA
	bh = 47
	goto o
at:
	bV = Fn4473(m, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bV
	if bV != 0 {
		L = bV
		goto bI
	}
	bg = 0
	bh = 47
	goto o
bN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hC = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	bW = hC
bO:
	G = *(*int32)(unsafe.Add(a, uint32(bW)))
	if G == 0 {
		goto bP
	}
	hD = m.G5
	if G != hD {
		goto bQ
	}
bP:
	dB = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	if dB != 0 {
		bW = dB
		goto bO
	}
	bX = 0
	H = bX
	h = bX
	j = bX
bR:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dE
	dF = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[87])))
	bZ = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[90])))
	hG = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, hF, bZ, hG)
	a = m.M
	if ar == dE {
		goto bS
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dG {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dG + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	I = ar
bU:
	hK = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[91])))
	hL = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(hL)+72))
	if dJ == 0 {
		goto bV
	}
	hM = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, I, dI)
	a = m.M
	q = hM
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	if q == 0 {
		goto e
	}
	dK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dK {
		goto au
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dL
	if dL != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	hO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hP = m.G21
	if hO == hP {
		goto bX
	}
	C = 0
	J = q
	aW = -2147483647
	aX = bR
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	dQ = 0
	aY = Fn4463(m, J, aX, aW, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY
	if C == dQ {
		goto M
	}
	dR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dR {
		goto M
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dS
	if dS != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	dT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dT {
		goto av
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dU
	if dU != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
av:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dV
	if aY == dV {
		goto bY
	}
	hQ = m.G5
	dW = *(*int32)(unsafe.Add(a, uint32(b)+88))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aY != hQ {
		goto bZ
	}
	ep = dW
	eq = dX
b0:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ep
	if h == b7 {
		goto N
	}
	er = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < er {
		goto N
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = es
	if es != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	if H == 0 {
		goto O
	}
	et = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < et {
		goto O
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eu
	if eu != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	h7 = m.G5
	if j == 0 {
		E = h7
		goto c
	}
	ev = *(*int32)(unsafe.Add(a, uint32(j)))
	h8 = m.G5
	if 1073741823 < ev {
		E = h8
		goto c
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ew
	ex = m.G5
	if ew != 0 {
		E = ex
		goto c
	}
	fg = ex
b1:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	E = fg
c:
	fh = *(*int32)(unsafe.Add(a, uint32(d)))
	if fh <= 1073741823 {
		goto b2
	}
	Q = d
	R = d
	S = E
	A = b
	T = p
	goto k
bQ:
	dC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dC {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dC + 1
b3:
	bY = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < dD {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = dD + 1
b4:
	hE = m.Env.PyException_GetTraceback(m, G)
	a = m.M
	H = G
	h = bY
	j = hE
	goto bR
f:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b8
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a4 == b8 {
		goto P
	}
	eE = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eE {
		goto P
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eF
	if eF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
P:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(aq)+88))
	ia = m.G61
	if eH == eG {
		ag = x
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	D = *(*int32)(unsafe.Add(a, uint32(ia)))
	if K == D {
		goto Q
	}
	ib = *(*int32)(unsafe.Add(a, uint32(D)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(ib)+84))
	if eI&67108864 == 0 {
		goto b5
	}
	ic = Fn4632(m, K, D)
	a = m.M
	cc = ic
aw:
	if cc == 0 {
		ag = x
		goto g
	}
Q:
	cd = m.G1
	Fn4470(m, cd+12210, x, cd+1187)
	a = m.M
	Fn4633(m, aq, b+92, b+88, b+84)
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[83])))
	il = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(il)+76))
	if eO == 0 {
		goto b6
	}
	im = m.G12
	in = m.T0[eO].(func(*base.Module, int32, int32, int32) int32)(m, B, eN, im)
	a = m.M
	eP = in
b7:
	if 0 <= eP {
		goto b8
	}
	ag = 56
g:
	eS = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	a6 = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = H
	if a6 == 0 {
		goto R
	}
	eT = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eT {
		goto R
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eU
	if eU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
R:
	if h == 0 {
		goto S
	}
	eV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eV {
		goto S
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eW
	if eW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	eX = 0
	if j == eX {
		goto T
	}
	eY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eY {
		goto T
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eZ
	if eZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	aC = d
	aD = w
	aE = eX
	aF = p
	aG = ag
	aH = 0
	goto d
U:
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eB
	if af == eB {
		w = ad
		x = ae
		goto f
	}
	eC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eC {
		w = ad
		x = ae
		goto f
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eD
	if eD != 0 {
		w = ad
		x = ae
		goto f
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	w = ad
	x = ae
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	ad = r
	ae = a3
	af = av
	goto U
e:
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ad = 0
	ae = 51
	af = h9
	goto U
bY:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a1 == 0 {
		goto e
	}
	ez = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ez {
		goto e
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eA
	if eA != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	goto e
ax:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ey
	w = ey
	x = 51
	goto f
bS:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto b9
	}
	hH = m.G15
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_GivenExceptionMatches(m, dH, hI)
	a = m.M
	if hJ == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	b0 = Fn4473(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b0
	if b0 == 0 {
		goto ax
	}
	I = b0
	goto bU
bV:
	hN = m.Env.PyObject_GetAttr(m, I, dI)
	a = m.M
	q = hN
	goto bW
bX:
	aa = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dM {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dM + 1
ca:
	dN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dN {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dN + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	b1 = 2
	b2 = b + 56
	dO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dO {
		C = aa
		J = ab
		aW = b1
		aX = b2
		goto L
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dP
	if dP != 0 {
		C = aa
		J = ab
		aW = b1
		aX = b2
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	C = aa
	J = ab
	aW = b1
	aX = b2
	goto L
bZ:
	dY = dX
	r = aY
	as = dW
cc:
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dZ <= aZ {
		goto ay
	}
	if aZ <= dZ>>1 {
		goto ay
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = d0 + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aZ + 1
	hR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(hR+aZ<<2))) = r
ce:
	d1 = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[87])))
	b3 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[90])))
	hU = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, hT, b3, hU)
	a = m.M
	if at == 0 {
		goto cf
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d2 {
		u = at
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = d2 + 1
	u = at
az:
	hY = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[91])))
	hZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(hZ)+72))
	if d7 == 0 {
		goto cg
	}
	h0 = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, u, d6)
	a = m.M
	v = h0
ch:
	d8 = 54
	if v != 0 {
		goto ci
	}
	a2 = u
	a3 = d8
	av = 0
	goto p
cj:
	ep = a0
	eq = a0
	goto b0
ay:
	hS = m.Env.PyList_Append(m, d, r)
	a = m.M
	if hS != -1 {
		goto ce
	}
	a2 = dY
	a3 = 53
	av = as
	goto p
cf:
	d3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d3 == 0 {
		goto aA
	}
	hV = m.G15
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = m.Env.PyErr_GivenExceptionMatches(m, d3, hW)
	a = m.M
	if hX != 0 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d4
	ad = r
	ae = 54
	af = as
	goto U
aA:
	d5 = Fn4473(m, b3)
	a = m.M
	if d5 != 0 {
		u = d5
		goto az
	}
	a2 = 0
	a3 = 54
	av = as
	goto p
ck:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
cg:
	h1 = m.Env.PyObject_GetAttr(m, u, d6)
	a = m.M
	v = h1
	goto ch
ci:
	d9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d9 {
		goto aB
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ea
	if ea != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aB:
	h2 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	h3 = m.G21
	if h2 == h3 {
		goto cl
	}
	ac = 0
	au = v
	ef = -2147483647
	eg = bS
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h5
	eh = 0
	b6 = Fn4463(m, au, eg, ef, eh)
	a = m.M
	if ac == eh {
		goto V
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ei {
		goto V
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ej
	if ej != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
V:
	ek = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ek {
		goto aC
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = el
	if el != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aC:
	if b6 != 0 {
		goto cn
	}
	em = 0
	a2 = em
	a3 = d8
	av = em
	goto p
cl:
	b4 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < eb {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = eb + 1
co:
	ec = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ec {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = ec + 1
cp:
	ed = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ed {
		goto aD
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ee
	if ee != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aD:
	ac = b5
	au = b4
	ef = 2
	eg = b + 56
	goto cm
cn:
	en = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < en {
		goto aE
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eo
	if eo != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aE:
	a0 = 0
	h6 = m.G5
	if b6 != h6 {
		dY = a0
		r = b6
		as = a0
		goto cc
	}
	goto cj
aF:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a7 == 0 {
		goto W
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < e0 {
		goto W
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = e1
	if e1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
W:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e2
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a8 == e2 {
		goto X
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < e3 {
		goto X
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = e4
	if e4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
X:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e5
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a9 == e5 {
		goto Y
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e6 {
		goto Y
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = e7
	if e7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
Y:
	e8 = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	ba = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = H
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e9
	if ba == e9 {
		goto Z
	}
	fa = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fa {
		goto Z
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fb
	if fb != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
Z:
	if h == 0 {
		goto aa
	}
	fc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fc {
		goto aa
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fd
	if fd != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aa:
	if j == 0 {
		E = w
		goto c
	}
	fe = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fe {
		E = w
		goto c
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ff
	if ff != 0 {
		E = w
		goto c
	}
	fg = w
	goto b1
b5:
	id = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(id)+84))
	if -1 < ie {
		goto q
	}
	if -1 < eI {
		goto q
	}
	ig = *(*int32)(unsafe.Add(a, uint32(K)+84))
	if ig&1073741824 == 0 {
		goto q
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if ih&64 == 0 {
		goto q
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(K)+172))
	if b9 == 0 {
		goto cq
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	if eJ < 1 {
		ag = x
		goto g
	}
	ca = b9 + 16
	eK = eJ
cr:
	ii = *(*int32)(unsafe.Add(a, uint32(ca)))
	if ii == D {
		goto Q
	}
	eL = eK + -1
	if eL == 0 {
		ag = x
		goto g
	}
	ca = ca + 4
	eK = eL
	goto cr
q:
	ik = m.Env.PyErr_GivenExceptionMatches(m, K, D)
	a = m.M
	cc = ik
	goto aw
cq:
	cb = K
cs:
	if cb == 0 {
		goto ct
	}
	eM = *(*int32)(unsafe.Add(a, uint32(cb)+128))
	if eM != D {
		cb = eM
		goto cs
	}
	goto Q
ct:
	ij = m.G18
	cc = base.B2i32(D == ij)
	goto aw
b6:
	io = m.G12
	ip = m.Env.PyObject_SetAttr(m, B, eN, io)
	a = m.M
	eP = ip
	goto b7
b8:
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eQ <= a5 {
		goto aG
	}
	if a5 <= eQ>>1 {
		goto aG
	}
	iq = m.G5
	eR = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < eR {
		goto cu
	}
	ir = m.G5
	*(*int32)(unsafe.Add(a, uint32(ir))) = eR + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a5 + 1
	is = *(*int32)(unsafe.Add(a, uint32(d)+12))
	it = m.G5
	*(*int32)(unsafe.Add(a, uint32(is+a5<<2))) = it
	goto aF
aG:
	iu = m.G5
	iv = m.Env.PyList_Append(m, d, iu)
	a = m.M
	if iv != -1 {
		goto aF
	}
	ag = 57
	goto g
b2:
	*(*int32)(unsafe.Add(a, uint32(d))) = fh + 1
	Q = d
	R = d
	S = E
	A = b
	T = p
	goto k
bJ:
	iz = m.Env.PyObject_GetAttr(m, L, fi)
	a = m.M
	s = iz
	goto bK
bL:
	fk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fk {
		goto aH
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fl
	if fl != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aH:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fm
	if bP == fm {
		goto cv
	}
	iA = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[93])))
	fn = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < fn {
		cf = ce
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = fn + 1
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[93])))
	cf = iC
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cf
	z = cf
h:
	iT = *(*int32)(unsafe.Add(a, uint32(s)+4))
	iU = m.G21
	if iT == iU {
		goto cx
	}
	F = 0
	N = s
	be = -2147483647
	bf = bQ
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	fQ = 0
	aB = Fn4463(m, N, bf, be, fQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	if F == fQ {
		goto ac
	}
	fR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fR {
		goto ac
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fS
	if fS != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	fT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fT {
		goto aI
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fU
	if fU != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	fV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fV {
		goto aJ
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fW
	if fW != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aJ:
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fX
	if aB != 0 {
		goto cy
	}
	cy = 0
	cz = bb
	cA = fX
	goto K
cv:
	fo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fo {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fo + 1
cz:
	fp = 0
	e = m.Env.PyLong_FromLong(m, fp)
	a = m.M
	if e != 0 {
		goto cA
	}
	co = fp
	cp = 0
aK:
	aC = 0
	aD = co
	aE = cp
	aF = p
	aG = bb
	aH = c
	goto d
a:
	fF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fF {
		goto aL
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fG
	if fG != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aL:
	if t == 0 {
		goto cB
	}
	fH = *(*int32)(unsafe.Add(a, uint32(c)))
	if fH <= 1073741823 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	z = c
	goto h
r:
	t = 0
	goto a
cA:
	iD = m.G5
	if e == iD {
		goto aM
	}
	cg = 0
	if c == e {
		t = cg
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iE = m.G33
	if fq != iE {
		goto cD
	}
	aj = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(ch) {
		goto cE
	}
	fr = 1
	iF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if base.F64_gt(aj, base.F64_convert_i32_s(iF*(fr-ch&3))) != 0 {
		t = fr
		goto a
	}
	goto r
s:
	fE = 0
	if fE <= az {
		t = az
		goto a
	}
	co = fE
	cp = e
	goto aK
aN:
	y = m.Env.PyObject_RichCompare(m, c, e, int32(4))
	a = m.M
	if y != 0 {
		goto cF
	}
	co = 0
	cp = e
	goto aK
t:
	t = base.B2i32(0 < bc)
	goto a
ad:
	if ay == 0 {
		t = cg
		goto a
	}
	if aw&2 != 0 {
		goto cG
	}
	fB = ay
cH:
	bc = fB
	goto t
cI:
	iL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ay = iL - iM
	goto ad
aM:
	iJ = m.Env.PyObject_RichCompare(m, c, e, int32(4))
	a = m.M
	iK = Fn4630(m, iJ)
	a = m.M
	az = iK
	goto s
cD:
	iG = m.G34
	if fq != iG {
		goto aM
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aw != ci {
		goto cJ
	}
	ax = int32(uint32(aw) >> 3)
cK:
	if ax == 0 {
		t = cg
		goto a
	}
	if ax == 1 {
		goto cI
	}
	fz = ax<<2 + 8
	ck = ax
	cl = c + fz
	cm = e + fz
cL:
	iH = *(*int32)(unsafe.Add(a, uint32(cl)))
	iI = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = iH - iI
	if uint32(ck) < 2 {
		ay = cn
		goto ad
	}
	fA = -4
	if cn == 0 {
		ck = ck + -1
		cl = cl + fA
		cm = cm + fA
		goto cL
	}
	ay = cn
	goto ad
cE:
	if uint64(base.I64_reinterpret_f64(aj)<<1) < 18437736874454810624 {
		goto cM
	}
	if base.F64_gt(aj, float64(0)) == 0 {
		goto r
	}
	t = 1
	goto a
cM:
	fs = ch & 3
	if base.F64_ge(aj, float64(0)) == 0 {
		goto cN
	}
	ft = 1
	if uint32(ft) < uint32(fs) {
		t = ft
		goto a
	}
	if base.F64_lt(aj, float64(1.073741824e+09)) != 0 {
		goto r
	}
	goto aN
cN:
	if fs == 0 {
		goto r
	}
	if base.F64_gt(aj, float64(-1.073741824e+09)) == 0 {
		goto aN
	}
	t = 1
	goto a
cJ:
	fu = 3
	cj = aw & fu
	fv = ci & fu
	if !(uint32(cj) <= uint32(fv)) {
		bc = -1
		goto t
	}
	if !(uint32(fv) <= uint32(cj)) {
		bc = 1
		goto t
	}
	fw = 3
	fx = int32(uint32(aw) >> (uint(fw) % 32))
	fy = (fx - int32(uint32(ci)>>(uint(fw)%32))) * (1 - cj)
	if fy != 0 {
		bc = fy
		goto t
	}
	ax = fx
	goto cK
cG:
	fB = 0 - ay
	goto cH
cF:
	iN = m.G12
	if y == iN {
		goto aO
	}
	iO = m.G11
	if y == iO {
		goto aO
	}
	iP = m.G5
	if y != iP {
		goto cO
	}
aO:
	iQ = m.G12
	bd = base.B2i32(y == iQ)
cP:
	fC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fC {
		az = bd
		goto s
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fD
	if fD != 0 {
		az = bd
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	az = bd
	goto s
cO:
	iR = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	bd = iR
	goto cP
aP:
	if 1073741823 < cq {
		goto aQ
	}
	fL = cq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fL
	if fL != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aQ:
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	if aA < 1073741824 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	z = n
	goto h
cB:
	fJ = 0
	fK = m.Env.PyLong_FromLong(m, fJ)
	a = m.M
	if fK != 0 {
		goto cR
	}
	cy = fJ
	cz = bb
	cA = c
	goto K
cC:
	fI = fH + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = fI
	n = c
	cq = fI
	goto aP
cR:
	iS = *(*int32)(unsafe.Add(a, uint32(c)))
	n = fK
	cq = iS
	goto aP
cQ:
	*(*int32)(unsafe.Add(a, uint32(n))) = aA + 1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	if aA == 1073741823 {
		z = n
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		z = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	z = n
	goto h
cx:
	ah = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(s)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fM {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = fM + 1
cS:
	fN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fN {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = fN + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	cr = 2
	cs = b + 56
	fO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fO {
		F = ah
		N = ai
		be = cr
		bf = cs
		goto ab
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fP
	if fP != 0 {
		F = ah
		N = ai
		be = cr
		bf = cs
		goto ab
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	F = ah
	N = ai
	be = cr
	bf = cs
	goto ab
cy:
	fY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fY {
		goto aR
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fZ
	if fZ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aR:
	f0 = 0
	ct = m.Env.PyList_New(m, f0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ct
	if ct != 0 {
		goto bC
	}
	cu = f0
	cv = 48
	goto ai
}
func Fn4668(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, fv, b, c, fw, fx, by, fy, fz, fA, fB, a2, y, fC, bz, U int32
	var bA, aj, bB, fD, bC, a3, a4, fE, p, bD, fF, fG, fH, bE, l, bF int32
	var fI, fJ, fK, F, bG, fL, fM, fN, fO, fP, fQ, bH, bI, fR, fS, ak int32
	var fT, bJ, fU, bK, fV, fW, G, fX, fY, fZ, bL, bM, f0, f1, al, f2 int32
	var bN, f3, bO, f4, f5, H, f6, f7, bP, f8, f9, P, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, a5, b0, b1, am, b2, b3, b4, ga, gb, V int32
	var b5, b6, an, b7, b8, ao, b9, ca, a6, gc, gd, ge, gf, cb, cc, cd int32
	var ce, cf, ap, cg, ch, ci, cj, gg, aq, I, z, gh, ck, gi, gj, gk int32
	var gl, gm, a7, cl, cm, a8, gn, cn, a9, co, gp, gq, ba, cp, bb, cq int32
	var gr, J, cr, gs, gt, gu, cs, ar, gv, gw, q, ct, cu, W, gx, gy int32
	var gz, gA, cv, cw, cx, cy, gB, K, cz, gC, gD, gE, cA, cB, gF, gG int32
	var r, cC, cD, gH, gI, gJ, gK, cE, cF, cG, cH, cI, gL, cJ, gM, bc int32
	var gN, cK, gO, gP, f, L, bd, gQ, cL, cM, gR, gS, gT, gU, gV, gW int32
	var gX, gY, gZ, g0, g1, as, g2, be, at, cN, d, N, bf, g3, cO, g4 int32
	var g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, X, e, cP, cQ, cR int32
	var Y, hg, hh, bg, cS, cT, cU, cV, cW, cX, bh, hi, n, O, cY, cZ int32
	var hj, au, av, bi, s, bj, c0, hk, c1, c2, bk, hl, Z, bl, c3, hm int32
	var c4, c5, hn, c6, aw, ax, bm, c7, ho, c8, c9, hp, da, hq, hr, hs int32
	var db, dc, dd, de, df, dg, dh, ay, di, dj, bn, dk, g, o, h, Q int32
	var az, dl, dm, dn, do, dp, t, bo, ht, dq, dr, bp, ds, aa, dt, bq int32
	var du, ab, ac, dv, br, dw, dx, dy, dz, aA, dA, dB, dC, dD, dE, dF int32
	var R, aB, aC, hu, hv, aD, dG, dH, dI, dJ, dK, dL, bs, ad, A, dM int32
	var aE, hw, aF, aG, dN, dO, dP, dQ, dR, dS, i, aH, aI, dT, dU, dV int32
	var aJ, dW, dX, dY, aK, dZ, d0, d1, u, bt, hx, d2, d3, d4, bu, d5 int32
	var ae, d6, bv, d7, v, bw, w, hy, hz, B, d8, d9, hA, hB, af, ea int32
	var eb, ec, ed, hC, hD, C, ee, ef, hE, hF, ag, eg, eh, ei, ej, ek int32
	var aL, el, em, en, eo, ep, eq, er, S, aM, aN, hG, hH, aO, es, et int32
	var eu, ev, ew, ex, ey, ez, hI, hJ, hK, hL, T, eA, aP, eB, eC, eD int32
	var eE, eF, eG, aQ, eH, eI, aR, eJ, eK, aS, eL, eM, bx, eN, eO, eP int32
	var aT, eQ, eR, eS, aU, eT, eU, eV, aV, eW, eX, eY, aW, hM, eZ, aX int32
	var aY, e0, e1, e2, e3, e4, e5, e6, hN, D, e7, hO, hP, hQ, e8, e9 int32
	var hR, hS, ah, fa, fb, fc, fd, hT, E, fe, hU, hV, hW, ff, fg, hX int32
	var hY, ai, fh, fi, fj, fk, fl, fm, hZ, j, k, aZ, fn, fo, a0, fp int32
	var fq, a1, fr, fs, h0, ft, h1, fu int32
	_, _, _, _, _, _, _, _, _ = fH, gf, gu, gE, hv, hH, hL, hQ, hW
	x = 0
	fv = m.G0
	b = fv - 176
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = x
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fw {
	case 0:
		goto aT
	case 1:
		goto aU
	default:
		fu = x
	}
aV:
	m.G0 = b + 176
	return fu
af:
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	fu = h1
	goto aV
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4481(m, l0)
	a = m.M
	goto af
a:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aZ == 0 {
		goto l
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fn {
		goto l
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fo
	if fo != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
l:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if a0 == 0 {
		goto m
	}
	fp = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fp {
		goto m
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fq
	if fq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if a1 == 0 {
		goto n
	}
	fr = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fr {
		goto n
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fs
	if fs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
n:
	h0 = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if h0 == 0 {
		goto g
	}
	ft = m.G1
	Fn4648(m)
	a = m.M
	Fn4470(m, ft+43567, k, ft+1187)
	a = m.M
	goto g
d:
	hN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(hN)+24))
	if D != 0 {
		goto aW
	}
	e7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e7 + 5178
	hO = m.G16
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_Format(m, hP, e7+55760, b+32)
	a = m.M
	j = l1
	k = 212
	goto a
ag:
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
	goto d
e:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cf
	ap = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ap == cf {
		goto o
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cg {
		goto o
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ch
	if ch != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
o:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	gg = m.G15
	aq = 207
	if cj == ci {
		ad = l1
		A = aq
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	z = *(*int32)(unsafe.Add(a, uint32(gg)))
	if I == z {
		goto p
	}
	gh = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(gh)+84))
	if ck&67108864 == 0 {
		goto aX
	}
	gi = Fn4632(m, I, z)
	a = m.M
	ba = gi
ah:
	if ba == 0 {
		ad = l1
		A = aq
		goto h
	}
p:
	cp = m.G1
	Fn4470(m, cp+43535, 207, cp+1187)
	a = m.M
	Fn4633(m, l1, b+156, b+148, b+152)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(b)+148))
	cq = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cq {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cq + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bb
	gr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(gr)+16))
	if J != 0 {
		goto aZ
	}
	cr = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cr + 5339
	gs = m.G16
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, cr+55760, b+16)
	a = m.M
	bn = 209
ai:
	dk = 0
	g = dk
	o = bn
	h = dk
b:
	Q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = az
	if h == az {
		goto q
	}
	dl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dl {
		goto q
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dm
	if dm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if g == 0 {
		goto r
	}
	dn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dn {
		goto r
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = do
	if do != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	dp = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	t = *(*int32)(unsafe.Add(a, uint32(dp)))
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(dp))) = bo
	if t == bo {
		goto a0
	}
	ht = m.G5
	if t != ht {
		goto a1
	}
a0:
	if t == 0 {
		goto s
	}
	dq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dq {
		goto s
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dr
	if dr != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	du = 0
	ab = du
	ac = du
	dv = bo
a2:
	Fn4633(m, Q, b+144, b+140, b+136)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dw {
		goto aj
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = dx
	if dx != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aj:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	aA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dv
	if aA == dy {
		goto t
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dA {
		goto t
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dB
	if dB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
t:
	if ac == 0 {
		goto u
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dC {
		goto u
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dD
	if dD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
u:
	if ab == 0 {
		goto v
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dE {
		goto v
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dF
	if dF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
v:
	R = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aC == 0 {
		goto ak
	}
	hu = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	if hu == R {
		goto ak
	}
	hv = m.Env.PyException_SetTraceback(m, aC, R)
	a = m.M
ak:
	aD = *(*int32)(unsafe.Add(a, uint32(Q)+88))
	*(*int32)(unsafe.Add(a, uint32(Q)+88)) = aC
	if aD == 0 {
		goto w
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dG {
		goto w
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dH
	if dH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
w:
	if aB == 0 {
		goto x
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dI {
		goto x
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dJ
	if dJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
x:
	if R == 0 {
		goto y
	}
	dK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dK {
		goto y
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dL
	if dL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
y:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bs
	ad = Q
	A = o
h:
	dM = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(dM)))
	hw = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(dM))) = hw
	aF = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aE == 0 {
		goto z
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dN {
		goto z
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dO
	if dO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
z:
	if aG == 0 {
		goto A
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dP {
		goto A
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dQ
	if dQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
A:
	if aF == 0 {
		goto B
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dR {
		goto B
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dS
	if dS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
B:
	i = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aI == aH {
		goto C
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dT {
		goto C
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dU
	if dU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
C:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dV
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aJ == dV {
		goto D
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dW {
		goto D
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dX
	if dX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
D:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dY
	aK = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aK == dY {
		goto E
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dZ {
		goto E
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d0
	if d0 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
E:
	d1 = *(*int32)(unsafe.Add(a, uint32(i)+92))
	u = *(*int32)(unsafe.Add(a, uint32(d1)))
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(d1))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bt
	if u == bt {
		goto a3
	}
	hx = m.G5
	if u != hx {
		goto a4
	}
a3:
	d2 = 0
	if u == d2 {
		goto F
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d3 {
		goto F
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d4
	if d4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	d7 = 0
	v = d7
	bw = d2
	w = d7
a5:
	Fn4633(m, i, b+160, b+164, b+168)
	a = m.M
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(hz)+24))
	if B != 0 {
		goto a6
	}
	ey = hy + 5178
	ez = 212
a7:
	*(*int32)(unsafe.Add(a, uint32(b))) = ey
	hI = m.G1
	hJ = m.G16
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = m.Env.PyErr_Format(m, hK, hI+55760, b)
	a = m.M
	T = ez
al:
	eA = *(*int32)(unsafe.Add(a, uint32(i)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = bw
	if aP == 0 {
		goto G
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eB {
		goto G
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eC
	if eC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
G:
	if w == 0 {
		goto H
	}
	eD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eD {
		goto H
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eE
	if eE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	if v == 0 {
		goto I
	}
	eF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eF {
		goto I
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eG
	if eG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aQ == 0 {
		goto J
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eH {
		goto J
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eI
	if eI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
J:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aR == 0 {
		goto K
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eJ {
		goto K
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eK
	if eK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
K:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aS == 0 {
		j = i
		k = T
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eL {
		j = i
		k = T
		goto a
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eM
	if eM != 0 {
		j = i
		k = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	j = i
	k = T
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	cb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cb {
		goto am
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cc
	if cc != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
am:
	if l == 0 {
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cd {
		goto e
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ce
	if ce != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto e
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a6
	gc = m.G1
	gd = m.G16
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_Format(m, ge, gc+55760, b+96)
	a = m.M
	goto c
an:
	if V == 0 {
		goto M
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b5 {
		goto M
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b6
	if b6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
M:
	an = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if an == 0 {
		goto N
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < b7 {
		goto N
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = b8
	if b8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
N:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ao == 0 {
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < b9 {
		goto d
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ca
	if ca != 0 {
		goto d
	}
	e6 = ao
	goto ag
O:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	goto e
aU:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	ga = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gb
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ga
	if l2 != 0 {
		V = b4
		goto an
	}
	goto O
aT:
	fx = m.G5
	if l2 == fx {
		goto a8
	}
	by = 204
	if l2 == 0 {
		j = l1
		k = by
		goto a
	}
	fy = m.G1
	fz = m.G10
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	m.Env.PyErr_SetString(m, fA, fy+56311)
	a = m.M
	j = l1
	k = by
	goto a
a8:
	fB = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	a2 = fB
a9:
	y = *(*int32)(unsafe.Add(a, uint32(a2)))
	if y == 0 {
		goto ba
	}
	fC = m.G5
	if y != fC {
		goto bb
	}
ba:
	bz = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if bz != 0 {
		a2 = bz
		goto a9
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = U
	bC = U
	a3 = U
	a4 = U
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a4
	fE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(fE)+28))
	if p != 0 {
		goto bd
	}
	bD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bD + 51033
	fF = m.G16
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_Format(m, fG, bD+55760, b+80)
	a = m.M
	goto O
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = y
	bA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bA {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bA + 1
be:
	aj = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aj
	bB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bB {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bB + 1
bf:
	fD = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	bC = y
	a3 = aj
	a4 = fD
	goto bc
bd:
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bE + 1
bg:
	l = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l
	if l == 0 {
		goto c
	}
	bF = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[94])))
	fJ = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[95])))
	fK = m.Env.PyDict_SetItem(m, l, fI, fJ)
	a = m.M
	if fK < 0 {
		goto c
	}
	F = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = F
	if F == 0 {
		goto c
	}
	bG = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[96])))
	fM = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[97])))
	fN = m.Env.PyDict_SetItem(m, F, fL, fM)
	a = m.M
	if fN < 0 {
		goto c
	}
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[98])))
	fQ = m.Env.PyDict_SetItem(m, l, fP, F)
	a = m.M
	if fQ < 0 {
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bH {
		goto ao
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bI
	if bI != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(fS)+28))
	if ak == 0 {
		a6 = fR + 51033
		goto L
	}
	fT = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[99])))
	fU = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(fU)+72))
	if bK == 0 {
		goto bh
	}
	fV = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, ak, bJ)
	a = m.M
	G = fV
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = G
	if G == 0 {
		goto c
	}
	fX = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[99])))
	fZ = m.Env.PyDict_SetItem(m, l, fY, G)
	a = m.M
	if fZ < 0 {
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bL {
		goto ap
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bM
	if bM != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = *(*int32)(unsafe.Add(a, uint32(f1)+16))
	if al != 0 {
		goto bj
	}
	a6 = f0 + 5339
	goto L
bh:
	fW = m.Env.PyObject_GetAttr(m, ak, bJ)
	a = m.M
	G = fW
	goto bi
bj:
	f2 = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[100])))
	f3 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if bO == 0 {
		goto bk
	}
	f4 = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, al, bN)
	a = m.M
	H = f4
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = H
	if H == 0 {
		goto c
	}
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(f7)+32))
	if bP != 0 {
		goto bm
	}
	a6 = f6 + 62405
	goto L
bk:
	f5 = m.Env.PyObject_GetAttr(m, al, bN)
	a = m.M
	H = f5
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	P = m.Env.PyObject_VectorcallMethod(m, f9, b+112, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = P
	bQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bQ {
		goto aq
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bR
	if bR != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aq:
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bS {
		goto ar
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bT
	if bT != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	bU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bU {
		goto as
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bV
	if bV != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
as:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bW
	if P == bW {
		goto O
	}
	bX = Fn4647(m, l0, P, b+172)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bY {
		goto at
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bZ
	if bZ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if bX == 1 {
		goto bn
	}
	if bX != 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	b0 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < b0 {
		goto au
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = b1
	if b1 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	V = a3
	goto an
bn:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a4
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bC
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a3
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b2 {
		goto P
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = b3
	if b3 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto af
f:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < eN {
		goto av
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = eO
	if eO != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
av:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eP
	aT = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aT == eP {
		goto Q
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eQ {
		goto Q
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eR
	if eR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
Q:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eS
	aU = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aU == eS {
		goto R
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eT {
		goto R
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eU
	if eU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
R:
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eV
	aV = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aV == eV {
		goto S
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eW {
		goto S
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eX
	if eX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
S:
	eY = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aW = *(*int32)(unsafe.Add(a, uint32(eY)))
	hM = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(eY))) = hM
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eZ
	aX = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aW == eZ {
		goto T
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < e0 {
		goto T
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = e1
	if e1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
T:
	if aY == 0 {
		goto U
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e2 {
		goto U
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e3
	if e3 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
U:
	if aX == 0 {
		goto d
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e4 {
		goto d
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e5
	if e5 != 0 {
		goto d
	}
	e6 = aX
	goto ag
aX:
	gj = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+84))
	if -1 < gk {
		goto i
	}
	if -1 < ck {
		goto i
	}
	gl = *(*int32)(unsafe.Add(a, uint32(I)+84))
	if gl&1073741824 == 0 {
		goto i
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if gm&64 == 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(I)+172))
	if a7 == 0 {
		goto bo
	}
	cl = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if cl < 1 {
		ad = l1
		A = aq
		goto h
	}
	cm = cl
	a8 = a7 + 16
bp:
	gn = *(*int32)(unsafe.Add(a, uint32(a8)))
	if gn == z {
		goto p
	}
	cn = cm + -1
	if cn == 0 {
		ad = l1
		A = aq
		goto h
	}
	cm = cn
	a8 = a8 + 4
	goto bp
i:
	gq = m.Env.PyErr_GivenExceptionMatches(m, I, z)
	a = m.M
	ba = gq
	goto ah
bo:
	a9 = I
bq:
	if a9 == 0 {
		goto br
	}
	co = *(*int32)(unsafe.Add(a, uint32(a9)+128))
	if co != z {
		a9 = co
		goto bq
	}
	goto p
br:
	gp = m.G18
	ba = base.B2i32(z == gp)
	goto ah
aZ:
	cs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cs {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cs + 1
bs:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ar
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	q = m.Env.PyObject_VectorcallMethod(m, gw, b+112, int32(-2147483647), ar)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ct {
		goto aw
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cu
	if cu != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aw:
	W = 209
	if q == 0 {
		g = 0
		o = W
		h = ar
		goto b
	}
	gx = m.G12
	if q == gx {
		goto ax
	}
	gy = m.G11
	if q == gy {
		goto ax
	}
	gz = m.G5
	if q != gz {
		goto bt
	}
ax:
	gA = m.G12
	cw = base.B2i32(q == gA)
bu:
	cx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cx {
		goto ay
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cy
	if cy != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ay:
	if cw == 0 {
		goto f
	}
	gB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(gB)+24))
	if K != 0 {
		goto bv
	}
	cz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cz + 5178
	gC = m.G16
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, cz+55760, b+64)
	a = m.M
	g = 0
	o = W
	h = ar
	goto b
bt:
	cv = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= cv {
		cw = cv
		goto bu
	}
	g = q
	o = W
	h = 0
	goto b
bv:
	cA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cA {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cA + 1
bw:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cB
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	r = m.Env.PyObject_VectorcallMethod(m, gG, b+112, int32(-2147483647), cB)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cC {
		goto az
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cD
	if cD != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
az:
	if r == 0 {
		bn = W
		goto ai
	}
	gH = m.G12
	if r == gH {
		goto aA
	}
	gI = m.G11
	if r == gI {
		goto aA
	}
	gJ = m.G5
	if r != gJ {
		goto bx
	}
aA:
	gK = m.G12
	cG = base.B2i32(r == gK)
by:
	cH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cH {
		goto aB
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cI
	if cI != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aB:
	if cG != 0 {
		goto f
	}
	gL = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[104])))
	gM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(gM)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(gN)+72))
	if cK == 0 {
		goto bz
	}
	gO = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, bc, cJ)
	a = m.M
	f = gO
bA:
	L = 210
	if f == 0 {
		bn = L
		goto ai
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gQ = m.G20
	if bd != gQ {
		goto bB
	}
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	if cL <= 1073741823 {
		goto bC
	}
	d = f
V:
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(N)+4))
	g3 = m.G20
	if bf != g3 {
		goto bD
	}
	cO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cO {
		e = N
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cO + 1
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = g4
W:
	if X != 0 {
		e = X
		goto aC
	}
	g = 0
	o = L
	h = d
	goto b
bx:
	cE = 0
	cF = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if cF < cE {
		g = r
		o = W
		h = cE
		goto b
	}
	cG = cF
	goto by
bz:
	gP = m.Env.PyObject_GetAttr(m, bc, cJ)
	a = m.M
	f = gP
	goto bA
aD:
	if 1073741823 < be {
		d = at
		goto V
	}
	cN = be + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cN
	if cN != 0 {
		d = at
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = at
	goto V
bB:
	gR = m.G34
	if bd != gR {
		goto bE
	}
	gS = m.G34
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+44))
	gU = m.T0[gT].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	as = gU
aE:
	if as != 0 {
		goto bF
	}
	g = f
	o = L
	h = 0
	goto b
bC:
	cM = cL + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cM
	be = cM
	at = f
	goto aD
bE:
	gV = m.G33
	if bd == gV {
		gW = m.G33
		gX = *(*int32)(unsafe.Add(a, uint32(gW)+44))
		gY = m.T0[gX].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		as = gY
		goto aE
	}
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[105])))
	g1 = m.Env.PyObject_Format(m, f, g0)
	a = m.M
	as = g1
	goto aE
bF:
	g2 = *(*int32)(unsafe.Add(a, uint32(f)))
	be = g2
	at = as
	goto aD
aC:
	cP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cR = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[106])))
	hg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bg = 2
	cS = hg + hh + bg
	cT = 25
	cU = 31
	cV = 7
	cW = cQ<<(uint(cT)%32)>>(uint(cU)%32) + int32(uint32(cQ)>>(uint(bg)%32))&cV | (cP<<(uint(cT)%32)>>(uint(cU)%32) + int32(uint32(cP)>>(uint(bg)%32))&cV)
	cX = 4
	if cW < cX {
		goto bG
	}
	bh = cX
bH:
	hi = *(*int32)(unsafe.Add(a, uint32(cR+232464+bh<<2)))
	n = m.Env.PyUnicode_New(m, cS, hi)
	a = m.M
	if n == 0 {
		g = e
		o = L
		h = d
		goto b
	}
	O = bh >> 1
	cY = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if cY&32 == 0 {
		goto bI
	}
	if cY&64 != 0 {
		goto bJ
	}
	cZ = 28
bK:
	au = n + cZ
bL:
	av = int32(base.Ui32(int32(2147483647)) >> (uint(O) % 32))
	if av < cS {
		goto j
	}
	bi = int32(1) << (uint(O) % 32)
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s == 0 {
		goto X
	}
	if av < s {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bj&32 == 0 {
		goto bM
	}
	if bj&64 != 0 {
		goto bN
	}
	c0 = 28
bO:
	c1 = d + c0
bP:
	if int32(uint32(bj)>>2)&7 != bi {
		goto bQ
	}
	c2 = s << (uint(O) % 32)
	if c2 == 0 {
		goto X
	}
	base.MemoryCopy(m, au, c1, c2)
X:
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if Z == 0 {
		aw = s
		goto aF
	}
	if av-Z < s {
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if bl&32 == 0 {
		goto bR
	}
	if bl&64 != 0 {
		goto bS
	}
	c3 = 28
bT:
	c4 = Y + c3
bU:
	if int32(uint32(bl)>>2)&7 == bi {
		goto bV
	}
	c5 = 0
	hn = m.Env.PyUnicode_CopyCharacters(m, n, s, Y, c5, Z)
	a = m.M
	if c5 <= hn {
		goto Y
	}
Z:
	db = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < db {
		g = e
		o = L
		h = d
		goto b
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dc
	if dc != 0 {
		g = e
		o = L
		h = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = e
	o = L
	h = d
	goto b
bD:
	g5 = m.G34
	if bf == g5 {
		g6 = m.G34
		g7 = *(*int32)(unsafe.Add(a, uint32(g6)+44))
		g8 = m.T0[g7].(func(*base.Module, int32) int32)(m, N)
		a = m.M
		X = g8
		goto W
	}
	g9 = m.G33
	if bf == g9 {
		ha = m.G33
		hb = *(*int32)(unsafe.Add(a, uint32(ha)+44))
		hc = m.T0[hb].(func(*base.Module, int32) int32)(m, N)
		a = m.M
		X = hc
		goto W
	}
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[105])))
	hf = m.Env.PyObject_Format(m, N, he)
	a = m.M
	X = hf
	goto W
bG:
	bh = cW
	goto bH
bI:
	hj = *(*int32)(unsafe.Add(a, uint32(n)+28))
	au = hj
	goto bL
bJ:
	cZ = 20
	goto bK
k:
	dd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dd {
		goto aG
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = de
	if de != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aG:
	df = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < df {
		goto aH
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dg
	if dg != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aH:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	*(*int32)(unsafe.Add(a, uint32(dh)+12)) = n
	if ay == 0 {
		goto f
	}
	di = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < di {
		goto f
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dj
	if dj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto f
j:
	hq = m.G1
	hr = m.G28
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	m.Env.PyErr_SetString(m, hs, hq+50295)
	a = m.M
	goto Z
bM:
	hk = *(*int32)(unsafe.Add(a, uint32(d)+28))
	c1 = hk
	goto bP
bN:
	c0 = 20
	goto bO
bQ:
	bk = 0
	hl = m.Env.PyUnicode_CopyCharacters(m, n, bk, d, bk, s)
	a = m.M
	if hl < bk {
		goto Z
	}
	goto X
aF:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ax == 0 {
		goto k
	}
	if av-ax < aw {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bm&32 == 0 {
		goto bW
	}
	if bm&64 != 0 {
		goto bX
	}
	c7 = 28
bY:
	c8 = e + c7
bZ:
	if int32(uint32(bm)>>2)&7 == bi {
		goto b0
	}
	c9 = 0
	hp = m.Env.PyUnicode_CopyCharacters(m, n, aw, e, c9, ax)
	a = m.M
	if hp < c9 {
		goto Z
	}
	goto k
bR:
	hm = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	c4 = hm
	goto bU
bS:
	c3 = 20
	goto bT
Y:
	aw = Z + s
	goto aF
bV:
	c6 = Z << (uint(O) % 32)
	if c6 == 0 {
		goto Y
	}
	base.MemoryCopy(m, int32(int64(au)+int64(s<<(uint(O)%32))), c4, c6)
	goto Y
bW:
	ho = *(*int32)(unsafe.Add(a, uint32(e)+28))
	c8 = ho
	goto bZ
bX:
	c7 = 20
	goto bY
b0:
	da = ax << (uint(O) % 32)
	if da == 0 {
		goto k
	}
	base.MemoryCopy(m, int32(int64(au)+int64(aw<<(uint(O)%32))), c8, da)
	goto k
a1:
	bp = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ds {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ds + 1
b1:
	aa = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if aa != 0 {
		goto b2
	}
	bq = 0
aI:
	ab = bq
	ac = bp
	dv = t
	goto a2
b2:
	dt = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dt {
		bq = aa
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dt + 1
	bq = aa
	goto aI
a4:
	bu = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < d5 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = d5 + 1
b3:
	ae = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if ae != 0 {
		goto b4
	}
	bv = 0
aJ:
	v = bv
	bw = u
	w = bu
	goto a5
b4:
	d6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < d6 {
		bv = ae
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = d6 + 1
	bv = ae
	goto aJ
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = B
	d8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d8 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = d8 + 1
b5:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d9
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	af = m.Env.PyObject_VectorcallMethod(m, hB, b+112, int32(-2147483647), d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = af
	ea = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ea {
		goto aK
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eb
	if eb != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if af == 0 {
		T = 212
		goto al
	}
	ec = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ec {
		goto aL
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ed
	if ed != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(hD)+8))
	if C == 0 {
		ey = hC + 65511
		ez = 213
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = C
	ee = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ee {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ee + 1
b6:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ef
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	ag = m.Env.PyObject_VectorcallMethod(m, hF, b+112, int32(-2147483647), ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ag
	eg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eg {
		goto aM
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eh
	if eh != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if ag == 0 {
		T = 213
		goto al
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ei {
		goto aN
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ej
	if ej != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aN:
	ek = *(*int32)(unsafe.Add(a, uint32(i)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = bw
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = el
	if aL == el {
		goto aa
	}
	em = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < em {
		goto aa
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = en
	if en != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aa:
	if w == 0 {
		goto ab
	}
	eo = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eo {
		goto ab
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ep
	if ep != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ab:
	if v == 0 {
		goto ac
	}
	eq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eq {
		goto ac
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = er
	if er != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ac:
	S = *(*int32)(unsafe.Add(a, uint32(b)+168))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aN == 0 {
		goto aO
	}
	hG = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	if hG == S {
		goto aO
	}
	hH = m.Env.PyException_SetTraceback(m, aN, S)
	a = m.M
aO:
	aO = *(*int32)(unsafe.Add(a, uint32(i)+88))
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = aN
	if aO == 0 {
		goto ad
	}
	es = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < es {
		goto ad
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = et
	if et != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ad:
	if aM == 0 {
		goto ae
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eu {
		goto ae
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ev
	if ev != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ae:
	if S == 0 {
		j = i
		k = A
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ew {
		j = i
		k = A
		goto a
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ex
	if ex != 0 {
		j = i
		k = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	j = i
	k = A
	goto a
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = D
	e8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < e8 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = e8 + 1
b7:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e9
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	ah = m.Env.PyObject_VectorcallMethod(m, hS, b+112, int32(-2147483647), e9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ah
	fa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fa {
		goto aP
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fb
	if fb != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if ah == 0 {
		j = l1
		k = 212
		goto a
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fc {
		goto aQ
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fd
	if fd != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	hT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(hT)+8))
	if E == 0 {
		fe = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = fe + 65511
		hU = m.G16
		hV = *(*int32)(unsafe.Add(a, uint32(hU)))
		hW = m.Env.PyErr_Format(m, hV, fe+55760, b+48)
		a = m.M
		j = l1
		k = 213
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = E
	ff = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ff {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ff + 1
b8:
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fg
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	ai = m.Env.PyObject_VectorcallMethod(m, hY, b+112, int32(-2147483647), fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ai
	fh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fh {
		goto aR
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fi
	if fi != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if ai == 0 {
		j = l1
		k = 213
		goto a
	}
	fj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fj {
		goto aS
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fk
	if fk != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aS:
	fl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < fm {
		goto g
	}
	hZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(hZ))) = fm + 1
	goto g
}
func Fn5018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gU, l, c1, gV, bo, c2, b1, c3, b2, c4, gW, gX, b3, c5, b4, c6 int32
	var bp, gY, gZ, g0, g1, g2, c7, b5, b6, c8, g3, c9, da, b7, aE, aF int32
	var g4, g5, g6, g7, db, aG, n, dc, g8, g9, dd, ha, hb, hc, N, b8 int32
	var hd, he, hf, hg, de, df, dg, aw, dh, hh, b9, di, hi, hj, e, dj int32
	var hk, hl, dk, hm, hn, ho, O, dl, hp, hq, hr, hs, dm, dn, do, dp int32
	var dq, dr, ds, ax, dt, ht, ca, du, hu, hv, b, dv, hw, hx, dw, hy int32
	var hz, hA, o, hB, dx, cb, hC, hD, hE, hF, a4, cc, dy, dz, hG, dA int32
	var hH, hI, hJ, hK, hL, dB, hM, dC, hN, a5, dD, hO, dE, a6, dF, dG int32
	var hP, cd, dH, hQ, hR, dI, hS, hT, dJ, hU, hV, hW, ce, g, dK, hX int32
	var hY, dL, hZ, h0, h1, R, h2, h3, h4, h5, dM, dN, dO, dP, dQ, dR int32
	var h6, h7, dS, h8, h9, ia, p, ib, ic, id, ie, dT, dU, dV, ay, dW int32
	var ig, cf, dX, ih, ii, P, ij, ik, dY, dZ, d0, il, cg, bq, d1, f int32
	var d2, im, in, d3, io, ip, iq, Q, ir, is, it, iu, d4, d5, d6, az int32
	var d7, iv, ch, d8, iw, ix, c, iy, d9, iz, ea, iA, iB, d, iC, eb int32
	var iD, ec, iE, iF, h, aH, br, iG, iH, ed, ee, iI, iJ, ef, iK, iL int32
	var ci, iM, iN, eg, iO, iP, cj, at, ck, iQ, eh, iR, iS, iT, iU, iV int32
	var iW, iX, iY, iZ, i0, i1, bs, bt, aA, bu, ei, ej, ek, el, au, cl int32
	var i2, em, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, bv, aB, T int32
	var en, eo, ep, eq, cm, je, er, jf, jg, jh, ji, jj, jk, jl, jm, jn int32
	var jo, jp, bw, cn, aC, av, co, es, et, jq, jr, eu, js, jt, ev, ew int32
	var ex, ey, ez, bx, eA, eB, eC, eD, eE, eF, i, by, ju, jv, eG, jw int32
	var cp, eH, jx, jy, eI, j, eJ, eK, aI, aJ, eL, eM, eN, aK, aL, eO int32
	var eP, eQ, eR, eS, k, eT, eU, jz, eV, jA, jB, jC, jD, a7, cq, eW int32
	var eX, jE, eY, jF, jG, jH, jI, jJ, eZ, jK, e0, jL, a8, jM, e1, aM int32
	var bz, e2, e3, jN, jO, jP, jQ, jR, jS, jT, e4, jU, jV, jW, a9, cr int32
	var e5, e6, jX, e7, jY, jZ, j0, j1, j2, e8, j3, e9, j4, ba, j5, fa int32
	var aN, bA, fb, fc, j6, fd, j7, j8, j9, bb, cs, fe, ff, ka, fg, kb int32
	var kc, kd, ke, kf, fh, kg, fi, kh, bc, ki, fj, ct, fk, cu, cv, cw int32
	var kj, cx, fl, bd, fm, be, fn, fo, kk, aO, fp, fq, aP, fr, fs, S int32
	var ft, fu, cy, cz, kl, cA, bf, fv, bg, fw, fx, km, aQ, fy, fz, bB int32
	var fA, fB, fC, fD, bC, bD, kn, ko, kp, kq, kr, aR, bE, fE, fF, fG int32
	var fH, fI, fJ, fK, fL, fM, fN, fO, cB, fP, fQ, fR, fS, fT, fU, fV int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, cC, cD, cE, bh, cF, cG, cH, cI int32
	var cJ, cK, cL, cM, fW, fX, bi, bj, bk, bl, fY, fZ, f0, f1, f2, f3 int32
	var f4, f5, f6, f7, f8, cN, bN, bO, bP, bQ, bR, bS, bT, bU, bV, f9 int32
	var ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, aD, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, gl, gm, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var gn, gp, q, r, s, t, u, v, w, x, y, z, A, gq, B, C int32
	var D, E, F, G, H, I, J, K, L, gr, gs, gt, gu, gv, gw, gx int32
	var gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, bW, gL, gM int32
	var bX, gN, gO, bm, bY, ks, kt, ku, bZ, gP, gQ, b0, gR, gS, gT, bn int32
	var kv int64
	_, _, _ = g0, kr, ku
	gU = m.G0
	l = gU - 96
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+72)) = 0
	c1 = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = gV
	kv = *(*int64)(unsafe.Add(a, uint32(c1)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(l)+80)) = kv
	if l3 == 0 {
		goto R
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bo < 0 {
		goto i
	}
	if bo == 0 {
		goto R
	}
	c2 = l1 + l2<<2
	switch l2 {
	case 0:
		goto a0
	case 1:
		goto S
	case 2:
		goto a1
	default:
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(l+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 2
	bp = m.G1
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bp + 46439
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = bp + 4379
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = bp + 24961
	gY = m.G10
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = m.Env.PyErr_Format(m, gZ, bp+94797, l+16)
	a = m.M
j:
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+76))
	if b0 == 0 {
		goto w
	}
	gR = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gR {
		goto w
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = gS
	if gS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
w:
	gT = m.G1
	Fn4859(m, gT+46420, 461, gT+1878)
	a = m.M
	bn = 0
k:
	m.G0 = l + 96
	return bn
i:
	bZ = *(*int32)(unsafe.Add(a, uint32(l)+72))
	if bZ == 0 {
		goto j
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gP {
		goto j
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gQ
	if gQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(l+64))) = bm
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = 2
	bY = m.G1
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = bY + 46439
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = bY + 4379
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = bY + 24961
	ks = m.G10
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	ku = m.Env.PyErr_Format(m, kt, bY+94797, l+48)
	a = m.M
	goto i
a3:
	bm = aE + 2
	goto e
a4:
	bm = aE + 3
	goto e
l:
	aG = *(*int32)(unsafe.Add(a, uint32(l)+72))
	n = *(*int32)(unsafe.Add(a, uint32(l)+76))
	dc = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g8 = m.G9
	g9 = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[110])))
	if dc == g8 {
		goto a5
	}
	ha = m.G32
	if dc != ha {
		goto a6
	}
a5:
	hb = Fn5019(m, n, dd)
	a = m.M
	N = hb
a7:
	if N != 0 {
		goto a8
	}
	b8 = 0
	bi = b8
	bj = 468
	bk = b8
	bl = b8
m:
	fY = bi
	fZ = bj
	f0 = bk
	f1 = bl
	f2 = 0
a9:
	f3 = 0
	f4 = fY
	f5 = fZ
	f6 = f0
	f7 = f1
	f8 = f2
ba:
	cN = 0
	bN = cN
	bO = f3
	bP = f4
	bQ = cN
	bR = f5
	bS = f6
	bT = f7
	bU = cN
	bV = f8
x:
	f9 = 0
	q = bN
	r = bO
	s = bP
	t = bQ
	u = f9
	v = bR
	w = bS
	x = bT
	y = bU
	z = bV
	A = f9
a:
	gq = m.G1
	Fn4859(m, gq+46420, v, gq+1878)
	a = m.M
	B = q
	C = r
	D = s
	E = t
	F = u
	G = 0
	H = w
	I = x
	J = y
	K = z
	L = A
b:
	if H == 0 {
		goto y
	}
	gr = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gr {
		goto y
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gs
	if gs != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
y:
	if D == 0 {
		goto z
	}
	gt = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gt {
		goto z
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gu
	if gu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	if I == 0 {
		goto A
	}
	gv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gv {
		goto A
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gw
	if gw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
A:
	if K == 0 {
		goto B
	}
	gx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gx {
		goto B
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gy
	if gy != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
B:
	if C == 0 {
		goto C
	}
	gz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gz {
		goto C
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gA
	if gA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
C:
	if B == 0 {
		goto D
	}
	gB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gB {
		goto D
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gC
	if gC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	if J == 0 {
		goto E
	}
	gD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gD {
		goto E
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gE
	if gE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
E:
	if E == 0 {
		goto F
	}
	gF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gF {
		goto F
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gG
	if gG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
F:
	if F == 0 {
		goto G
	}
	gH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gH {
		goto G
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gI
	if gI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
G:
	if L == 0 {
		goto H
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gJ {
		goto H
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gK
	if gK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
H:
	bW = *(*int32)(unsafe.Add(a, uint32(l)+72))
	if bW == 0 {
		goto I
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gL {
		goto I
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = gM
	if gM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
I:
	bX = *(*int32)(unsafe.Add(a, uint32(l)+76))
	if bX == 0 {
		bn = G
		goto k
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gN {
		bn = G
		goto k
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = gO
	if gO != 0 {
		bn = G
		goto k
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	bn = G
	goto k
T:
	c7 = (2 - l2) & 3
	if c7 == 0 {
		b7 = l2
		goto bb
	}
	b5 = l2
	b6 = l + 72 + l2<<2
	c8 = c7
bc:
	g3 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if g3 == 0 {
		bm = b5
		goto e
	}
	c9 = b5 + 1
	da = c8 + -1
	if da != 0 {
		b5 = c9
		b6 = b6 + 4
		c8 = da
		goto bc
	}
	b7 = c9
bb:
	if uint32(l2+1) < 3 {
		goto l
	}
	aE = b7
	aF = l + 72 + b7<<2
bd:
	g4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if g4 == 0 {
		bm = aE
		goto e
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	if g5 != 0 {
		goto be
	}
	bm = aE + 1
	goto e
a0:
	g1 = m.G1
	g2 = Fn4959(m, l3, c2, l+80, l+72, l2, bo, g1+46439)
	a = m.M
	if g2 < 0 {
		goto i
	}
	goto T
R:
	if l2 != 2 {
		goto a2
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c5 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < c5 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = c5 + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(l)+72)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < c6 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = c6 + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(l)+76)) = b4
	goto l
S:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c4 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < c4 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = c4 + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(l)+72)) = b2
	gW = m.G1
	gX = Fn4959(m, l3, c2, l+80, l+72, l2, bo, gW+46439)
	a = m.M
	if gX < 0 {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto T
a1:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < c3 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = c3 + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(l)+76)) = b1
	goto S
be:
	g6 = *(*int32)(unsafe.Add(a, uint32(aF+8)))
	if g6 == 0 {
		goto a3
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	if g7 == 0 {
		goto a4
	}
	db = aE + 4
	if db != 2 {
		aE = db
		aF = aF + 16
		goto bd
	}
	goto l
a6:
	hc = m.Env.PyObject_GetItem(m, n, dd)
	a = m.M
	N = hc
	goto a7
c:
	gn = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gn {
		q = ai
		r = aj
		s = ak
		t = al
		u = am
		v = an
		w = ao
		x = ap
		y = aq
		z = ar
		A = as
		goto a
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gp
	if gp != 0 {
		q = ai
		r = aj
		s = ak
		t = al
		u = am
		v = an
		w = ao
		x = ap
		y = aq
		z = ar
		A = as
		goto a
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	q = ai
	r = aj
	s = ak
	t = al
	u = am
	v = an
	w = ao
	x = ap
	y = aq
	z = ar
	A = as
	goto a
f:
	if aS == 0 {
		q = aT
		r = aU
		s = aV
		t = aW
		u = aX
		v = aY
		w = aZ
		x = a0
		y = a1
		z = a2
		A = a3
		goto a
	}
	ah = aS
	ai = aT
	aj = aU
	ak = aV
	al = aW
	am = aX
	an = aY
	ao = aZ
	ap = a0
	aq = a1
	ar = a2
	as = a3
	goto c
d:
	gl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gl {
		aS = U
		aT = V
		aU = X
		aV = Y
		aW = Z
		aX = aa
		aY = ab
		aZ = ac
		a0 = ad
		a1 = ae
		a2 = af
		a3 = ag
		goto f
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gm
	if gm != 0 {
		aS = U
		aT = V
		aU = X
		aV = Y
		aW = Z
		aX = aa
		aY = ab
		aZ = ac
		a0 = ad
		a1 = ae
		a2 = af
		a3 = ag
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	aS = U
	aT = V
	aU = X
	aV = Y
	aW = Z
	aX = aa
	aY = ab
	aZ = ac
	a0 = ad
	a1 = ae
	a2 = af
	a3 = ag
	goto f
U:
	if cQ == 0 {
		aS = cO
		aT = cP
		aU = cR
		aV = cS
		aW = cT
		aX = cU
		aY = cV
		aZ = cW
		a0 = cX
		a1 = cY
		a2 = cZ
		a3 = c0
		goto f
	}
	U = cO
	V = cP
	W = cQ
	X = cR
	Y = cS
	Z = cT
	aa = cU
	ab = cV
	ac = cW
	ad = cX
	ae = cY
	af = cZ
	ag = c0
	goto d
V:
	aD = 0
	cO = aD
	cP = aD
	cQ = gf
	cR = aD
	cS = gg
	cT = aD
	cU = aD
	cV = gh
	cW = gi
	cX = gj
	cY = aD
	cZ = gk
	c0 = aD
	goto U
W:
	gf = ga
	gg = gb
	gh = gc
	gi = gd
	gj = ge
	gk = 0
	goto V
a8:
	hd = m.G12
	if N == hd {
		goto X
	}
	he = m.G11
	if N == he {
		goto X
	}
	hf = m.G5
	if N != hf {
		goto bj
	}
X:
	hg = m.G12
	dg = base.B2i32(N == hg)
bk:
	aw = *(*int32)(unsafe.Add(a, uint32(N)))
	if dg != 0 {
		goto bl
	}
	if 1073741823 < aw {
		goto Y
	}
	dh = aw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dh
	if dh != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Y:
	hh = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[111])))
	di = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < di {
		e = b9
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = di + 1
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[111])))
	e = hj
Z:
	dj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hk = m.G9
	hl = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[112])))
	if dj == hk {
		goto bm
	}
	hm = m.G32
	if dj != hm {
		goto bn
	}
bm:
	hn = Fn5019(m, n, dk)
	a = m.M
	O = hn
bo:
	if O != 0 {
		goto bp
	}
	dl = 0
	bi = dl
	bj = 469
	bk = e
	bl = dl
	goto m
aa:
	ax = *(*int32)(unsafe.Add(a, uint32(O)))
	if ds != 0 {
		goto bq
	}
	if 1073741823 < ax {
		goto ab
	}
	dt = ax + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dt
	if dt != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ab:
	ht = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[113])))
	du = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < du {
		b = ca
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = du + 1
	hu = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[113])))
	b = hv
ac:
	dv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hw = m.G9
	hx = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[114])))
	if dv == hw {
		goto br
	}
	hy = m.G32
	if dv != hy {
		goto bs
	}
br:
	hz = Fn5019(m, n, dw)
	a = m.M
	o = hz
bt:
	if o == 0 {
		goto ad
	}
	hB = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[115])))
	if o == dx {
		goto ae
	}
	cb = 0
	hC = m.G5
	if o == hC {
		a6 = cb
		goto n
	}
	hD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hE = m.G20
	if hD != hE {
		goto bu
	}
	hF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if hF != 1 {
		a6 = cb
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cc = a4 & 32
	dy = int32(uint32(a4)>>2) & 7
	if dy == 1 {
		goto bv
	}
	if dy != 2 {
		goto bw
	}
	if cc == 0 {
		goto bx
	}
	if a4&64 != 0 {
		goto by
	}
	dz = 28
bz:
	hG = int32(*(*uint16)(unsafe.Add(a, uint32(o+dz))))
	a5 = hG
o:
	if a5 == 45 {
		goto ae
	}
	a6 = cb
n:
	dF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dF {
		goto af
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dG
	if dG != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
af:
	if a6 == 0 {
		goto bA
	}
	hP = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[116])))
	dH = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dH {
		g = cd
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dH + 1
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[116])))
	g = hR
ag:
	dK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hX = m.G9
	hY = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[117])))
	if dK == hX {
		goto bB
	}
	hZ = m.G32
	if dK != hZ {
		goto bC
	}
bB:
	h0 = Fn5019(m, n, dL)
	a = m.M
	R = h0
bD:
	if R != 0 {
		goto bE
	}
	bi = b
	bj = 471
	bk = e
	bl = g
	goto m
ah:
	ga = do
	gb = dp
	gc = dq
	gd = dr
	ge = 0
	goto W
bj:
	de = 0
	df = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if de <= df {
		dg = df
		goto bk
	}
	do = N
	dp = 0
	dq = 468
	dr = de
	goto ah
bl:
	if 1073741823 < aw {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aw + 1
	if aw == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aw
	if aw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
J:
	e = N
	goto Z
bn:
	ho = m.Env.PyObject_GetItem(m, n, dk)
	a = m.M
	O = ho
	goto bo
bp:
	hp = m.G12
	if O == hp {
		goto ai
	}
	hq = m.G11
	if O == hq {
		goto ai
	}
	hr = m.G5
	if O != hr {
		goto bF
	}
ai:
	hs = m.G12
	ds = base.B2i32(O == hs)
	goto aa
bF:
	dm = 0
	dn = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if dm <= dn {
		ds = dn
		goto aa
	}
	do = O
	dp = dm
	dq = 469
	dr = e
	goto ah
bq:
	if 1073741823 < ax {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ax + 1
	if ax == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ax
	if ax != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
K:
	b = O
	goto ac
bs:
	hA = m.Env.PyObject_GetItem(m, n, dw)
	a = m.M
	o = hA
	goto bt
ad:
	bi = b
	bj = 470
	bk = e
	bl = 0
	goto m
ae:
	a6 = 1
	goto n
bu:
	dD = 0
	hO = m.Env.PyObject_RichCompare(m, o, dx, int32(2))
	a = m.M
	dE = Fn4966(m, hO)
	a = m.M
	if dD <= dE {
		a6 = dE
		goto n
	}
	ga = o
	gb = b
	gc = 470
	gd = e
	ge = dD
	goto W
bw:
	if cc == 0 {
		goto bG
	}
	if a4&64 != 0 {
		goto bH
	}
	dB = 28
bI:
	dC = o + dB
bJ:
	hN = *(*int32)(unsafe.Add(a, uint32(dC)))
	a5 = hN
	goto o
bx:
	hK = *(*int32)(unsafe.Add(a, uint32(o)+28))
	hL = int32(*(*uint16)(unsafe.Add(a, uint32(hK))))
	a5 = hL
	goto o
bv:
	if cc == 0 {
		goto bK
	}
	if a4&64 != 0 {
		goto bL
	}
	dA = 28
bM:
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(o+dA))))
	a5 = hH
	goto o
by:
	dz = 20
	goto bz
bK:
	hI = *(*int32)(unsafe.Add(a, uint32(o)+28))
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(hI))))
	a5 = hJ
	goto o
bL:
	dA = 20
	goto bM
bG:
	hM = *(*int32)(unsafe.Add(a, uint32(o)+28))
	dC = hM
	goto bJ
bH:
	dB = 20
	goto bI
bA:
	dI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hS = m.G9
	hT = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[114])))
	if dI == hS {
		goto bN
	}
	hU = m.G32
	if dI != hU {
		goto bO
	}
bN:
	hV = Fn5019(m, n, dJ)
	a = m.M
	ce = hV
bP:
	if ce == 0 {
		goto ad
	}
	g = ce
	goto ag
bO:
	hW = m.Env.PyObject_GetItem(m, n, dJ)
	a = m.M
	ce = hW
	goto bP
bC:
	h1 = m.Env.PyObject_GetItem(m, n, dL)
	a = m.M
	R = h1
	goto bD
bE:
	h2 = m.G12
	if R == h2 {
		goto aj
	}
	h3 = m.G11
	if R == h3 {
		goto aj
	}
	h4 = m.G5
	if R != h4 {
		goto bQ
	}
aj:
	h5 = m.G12
	dO = base.B2i32(R == h5)
bR:
	dP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dP {
		goto ak
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dQ
	if dQ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ak:
	dR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	h6 = m.G9
	h7 = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[118])))
	if dR == h6 {
		goto bS
	}
	h8 = m.G32
	if dR != h8 {
		goto bT
	}
bS:
	h9 = Fn5019(m, n, dS)
	a = m.M
	p = h9
bU:
	if p != 0 {
		goto bV
	}
	bi = b
	bj = 472
	bk = e
	bl = g
	goto m
L:
	fW = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fW {
		goto al
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fX
	if fX != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
al:
	cO = cD
	cP = cE
	cQ = cM
	cR = cF
	cS = b
	cT = cG
	cU = cH
	cV = cI
	cW = e
	cX = g
	cY = cJ
	cZ = cK
	c0 = cL
	goto U
p:
	cC = 0
	cD = bF
	cE = bG
	bh = bH
	cF = bI
	cG = cC
	cH = cC
	cI = bJ
	cJ = bK
	cK = bL
	cL = cC
	cM = bM
	goto L
am:
	bF = fP
	bG = fQ
	bH = fR
	bI = fS
	bJ = fT
	bK = fU
	bL = fV
	bM = 0
	goto p
an:
	cB = 0
	fP = cB
	fQ = cB
	fR = fL
	fS = fM
	fT = fN
	fU = cB
	fV = fO
	goto am
ao:
	fL = fI
	fM = 0
	fN = fJ
	fO = fK
	goto an
bQ:
	dM = 0
	dN = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if dM <= dN {
		dO = dN
		goto bR
	}
	fI = R
	fJ = 471
	fK = dM
	goto ao
bT:
	ia = m.Env.PyObject_GetItem(m, n, dS)
	a = m.M
	p = ia
	goto bU
bV:
	ib = m.G12
	if p == ib {
		goto ap
	}
	ic = m.G11
	if p == ic {
		goto ap
	}
	id = m.G5
	if p != id {
		goto bW
	}
ap:
	ie = m.G12
	dV = base.B2i32(p == ie)
bX:
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if dV != 0 {
		goto bY
	}
	if 1073741823 < ay {
		goto aq
	}
	dW = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dW
	if dW != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aq:
	ig = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[119])))
	dX = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < dX {
		P = cf
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = dX + 1
	ih = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[119])))
	P = ii
g:
	ij = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ik = m.G34
	if ij != ik {
		goto bZ
	}
	dY = *(*int32)(unsafe.Add(a, uint32(P)))
	if dY <= 1073741823 {
		goto b0
	}
	f = P
M:
	d2 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	im = m.G9
	in = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[120])))
	if d2 == im {
		goto b1
	}
	io = m.G32
	if d2 != io {
		goto b2
	}
b1:
	ip = Fn5019(m, n, d3)
	a = m.M
	Q = ip
b3:
	if Q != 0 {
		goto b4
	}
	fY = b
	fZ = 473
	f0 = e
	f1 = g
	f2 = f
	goto a9
bW:
	dT = 0
	dU = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if dT <= dU {
		dV = dU
		goto bX
	}
	gf = p
	gg = b
	gh = 472
	gi = e
	gj = g
	gk = dT
	goto V
bY:
	if 1073741823 < ay {
		P = p
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ay + 1
	if ay == 1073741823 {
		P = p
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		P = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	P = p
	goto g
ar:
	if 1073741823 < cg {
		f = bq
		goto M
	}
	d1 = cg + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d1
	if d1 != 0 {
		f = bq
		goto M
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	f = bq
	goto M
bZ:
	d0 = m.Env.PyNumber_Long(m, P)
	a = m.M
	if d0 != 0 {
		goto b5
	}
	fI = P
	fJ = 472
	fK = 0
	goto ao
b0:
	dZ = dY + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = dZ
	cg = dZ
	bq = P
	goto ar
b5:
	il = *(*int32)(unsafe.Add(a, uint32(P)))
	cg = il
	bq = d0
	goto ar
b2:
	iq = m.Env.PyObject_GetItem(m, n, d3)
	a = m.M
	Q = iq
	goto b3
b4:
	ir = m.G12
	if Q == ir {
		goto as
	}
	is = m.G11
	if Q == is {
		goto as
	}
	it = m.G5
	if Q != it {
		goto b6
	}
as:
	iu = m.G12
	d6 = base.B2i32(Q == iu)
b7:
	az = *(*int32)(unsafe.Add(a, uint32(Q)))
	if d6 != 0 {
		goto b8
	}
	if 1073741823 < az {
		goto at
	}
	d7 = az + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d7
	if d7 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
at:
	iv = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[116])))
	d8 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < d8 {
		c = ch
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = d8 + 1
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[116])))
	c = ix
au:
	iy = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[121])))
	iz = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(iz)+72))
	if ea == 0 {
		goto b9
	}
	iA = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, aG, d9)
	a = m.M
	d = iA
ca:
	if d != 0 {
		goto cb
	}
	f3 = c
	f4 = b
	f5 = 476
	f6 = e
	f7 = g
	f8 = f
	goto ba
b6:
	d4 = 0
	d5 = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if d4 <= d5 {
		d6 = d5
		goto b7
	}
	fL = Q
	fM = d4
	fN = 473
	fO = f
	goto an
b8:
	if 1073741823 < az {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = az + 1
	if az == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = az
	if az != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
N:
	c = Q
	goto au
b9:
	iB = m.Env.PyObject_GetAttr(m, aG, d9)
	a = m.M
	d = iB
	goto ca
cb:
	iC = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[122])))
	iD = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(iD)+72))
	if ec == 0 {
		goto cc
	}
	iE = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, aG, eb)
	a = m.M
	h = iE
cd:
	if h != 0 {
		goto ce
	}
	aH = 0
	U = aH
	V = aH
	W = d
	X = c
	Y = b
	Z = aH
	aa = aH
	ab = 476
	ac = e
	ad = g
	ae = aH
	af = f
	ag = aH
	goto d
cc:
	iF = m.Env.PyObject_GetAttr(m, aG, eb)
	a = m.M
	h = iF
	goto cd
ce:
	br = 0
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[123])))
	ed = Fn5020(m, h, iH)
	a = m.M
	if !(br <= ed) {
		bN = d
		bO = c
		bP = b
		bQ = br
		bR = 477
		bS = e
		bT = g
		bU = h
		bV = f
		goto x
	}
	ee = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ed|dO == 0 {
		goto cf
	}
	iI = m.G34
	if ee != iI {
		goto cg
	}
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if iJ&2 != 0 {
		goto ch
	}
	ef = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ef {
		au = d
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ef + 1
	au = d
av:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i2 = m.G20
	if cl != i2 {
		goto ci
	}
	em = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < em {
		aB = c
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = em + 1
	aB = c
aw:
	T = m.Env.PyObject_Format(m, au, aB)
	a = m.M
	if T != 0 {
		goto cj
	}
	bF = 0
	bG = d
	bH = au
	bI = c
	bJ = 478
	bK = h
	bL = f
	bM = aB
	goto p
h:
	by = 0
	ju = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[124])))
	eG = Fn4989(m, d, jv)
	a = m.M
	if by <= eG {
		goto ck
	}
	q = d
	r = c
	s = b
	t = i
	u = 0
	v = 481
	w = e
	x = g
	y = h
	z = f
	A = by
	goto a
ax:
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
	i = eE
	goto h
cf:
	iM = m.G34
	if ee != iM {
		goto cl
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if iN&2 != 0 {
		goto cm
	}
	eg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eg {
		at = d
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eg + 1
	at = d
ay:
	ck = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iQ = m.G20
	if ck != iQ {
		goto cn
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eh {
		aA = c
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eh + 1
	aA = c
az:
	bu = m.Env.PyObject_Format(m, at, aA)
	a = m.M
	if bu != 0 {
		goto co
	}
	bF = 0
	bG = d
	bH = aA
	bI = c
	bJ = 480
	bK = h
	bL = f
	bM = at
	goto p
aA:
	if ci != 0 {
		au = ci
		goto av
	}
	bN = d
	bO = c
	bP = b
	bQ = br
	bR = 478
	bS = e
	bT = g
	bU = h
	bV = f
	goto x
cg:
	iL = m.Env.PyNumber_Absolute(m, d)
	a = m.M
	ci = iL
	goto aA
ch:
	iK = Fn4961(m, d)
	a = m.M
	ci = iK
	goto aA
aB:
	if cj != 0 {
		at = cj
		goto ay
	}
	bN = d
	bO = c
	bP = b
	bQ = br
	bR = 480
	bS = e
	bT = g
	bU = h
	bV = f
	goto x
cl:
	iP = m.Env.PyNumber_Absolute(m, d)
	a = m.M
	cj = iP
	goto aB
cm:
	iO = Fn4961(m, d)
	a = m.M
	cj = iO
	goto aB
cn:
	iR = m.G34
	if ck != iR {
		goto cp
	}
	iS = m.G34
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+44))
	iU = m.T0[iT].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	bs = iU
aC:
	if bs != 0 {
		aA = bs
		goto az
	}
	bt = 0
	U = bt
	V = d
	W = at
	X = c
	Y = b
	Z = bt
	aa = bt
	ab = 480
	ac = e
	ad = g
	ae = h
	af = f
	ag = bt
	goto d
cp:
	iV = m.G33
	if ck == iV {
		iW = m.G33
		iX = *(*int32)(unsafe.Add(a, uint32(iW)+44))
		iY = m.T0[iX].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		bs = iY
		goto aC
	}
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[125])))
	i1 = m.Env.PyObject_Format(m, c, i0)
	a = m.M
	bs = i1
	goto aC
co:
	ei = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ei {
		goto aD
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ej
	if ej != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aD:
	ek = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ek {
		i = bu
		goto h
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = el
	if el != 0 {
		i = bu
		goto h
	}
	eE = bu
	eF = aA
	goto ax
ci:
	i3 = m.G34
	if cl != i3 {
		goto cq
	}
	i4 = m.G34
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+44))
	i6 = m.T0[i5].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	bv = i6
aE:
	if bv != 0 {
		aB = bv
		goto aw
	}
	fP = 0
	fQ = d
	fR = au
	fS = c
	fT = 478
	fU = h
	fV = f
	goto am
cq:
	i7 = m.G33
	if cl == i7 {
		i8 = m.G33
		i9 = *(*int32)(unsafe.Add(a, uint32(i8)+44))
		ja = m.T0[i9].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		bv = ja
		goto aE
	}
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[125])))
	jd = m.Env.PyObject_Format(m, c, jc)
	a = m.M
	bv = jd
	goto aE
cj:
	en = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < en {
		goto aF
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eo
	if eo != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aF:
	ep = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ep {
		goto aG
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eq
	if eq != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aG:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	je = m.G20
	if cm != je {
		goto cr
	}
	er = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < er {
		aC = c
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = er + 1
	aC = c
aH:
	av = m.Env.PyObject_Format(m, h, aC)
	a = m.M
	if av != 0 {
		goto cs
	}
	co = 0
	U = T
	V = d
	W = aC
	X = c
	Y = b
	Z = co
	aa = co
	ab = 478
	ac = e
	ad = g
	ae = h
	af = f
	ag = co
	goto d
cr:
	jf = m.G34
	if cm != jf {
		goto ct
	}
	jg = m.G34
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+44))
	ji = m.T0[jh].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	bw = ji
aI:
	if bw != 0 {
		aC = bw
		goto aH
	}
	cn = 0
	ah = T
	ai = d
	aj = c
	ak = b
	al = cn
	am = cn
	an = 478
	ao = e
	ap = g
	aq = h
	ar = f
	as = cn
	goto c
ct:
	jj = m.G33
	if cm == jj {
		jk = m.G33
		jl = *(*int32)(unsafe.Add(a, uint32(jk)+44))
		jm = m.T0[jl].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		bw = jm
		goto aI
	}
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[125])))
	jp = m.Env.PyObject_Format(m, c, jo)
	a = m.M
	bw = jp
	goto aI
cs:
	es = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < es {
		goto aJ
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = et
	if et != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aJ:
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(l)+84)) = jr
	*(*int32)(unsafe.Add(a, uint32(l)+80)) = T
	eu = *(*int32)(unsafe.Add(a, uint32(T)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = av
	js = *(*int32)(unsafe.Add(a, uint32(T)+8))
	jt = *(*int32)(unsafe.Add(a, uint32(av)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(av)+16))
	ew = 25
	ex = 31
	ey = 2
	ez = 7
	bx = Fn4996(m, l+80, 3, js+jt+1, ev<<(uint(ew)%32)>>(uint(ex)%32)+int32(uint32(ev)>>(uint(ey)%32))&ez|(eu<<(uint(ew)%32)>>(uint(ex)%32)+int32(uint32(eu)>>(uint(ey)%32))&ez))
	a = m.M
	if bx == 0 {
		bF = T
		bG = d
		bH = av
		bI = c
		bJ = 478
		bK = h
		bL = f
		bM = 0
		goto p
	}
	eA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eA {
		goto aK
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eB
	if eB != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aK:
	eC = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eC {
		i = bx
		goto h
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eD
	if eD != 0 {
		i = bx
		goto h
	}
	eE = bx
	eF = av
	goto ax
ck:
	if eG == 0 {
		goto cu
	}
	jw = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[115])))
	eH = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < eH {
		j = cp
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = eH + 1
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[115])))
	j = jy
O:
	eJ = 484
	eK = m.Env.PyObject_Size(m, j)
	a = m.M
	if eK == -1 {
		q = d
		r = c
		s = b
		t = i
		u = j
		v = eJ
		w = e
		x = g
		y = h
		z = f
		A = by
		goto a
	}
	aI = m.Env.PyLong_FromSsize_t(m, eK)
	a = m.M
	if aI == 0 {
		q = d
		r = c
		s = b
		t = i
		u = j
		v = eJ
		w = e
		x = g
		y = h
		z = f
		A = by
		goto a
	}
	aJ = Fn5021(m, f, aI)
	a = m.M
	if aJ != 0 {
		goto cv
	}
	ah = aI
	ai = d
	aj = c
	ak = b
	al = i
	am = j
	an = 484
	ao = e
	ap = g
	aq = h
	ar = f
	as = 0
	goto c
cu:
	eI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eI {
		j = g
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eI + 1
	j = g
	goto O
cv:
	eL = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eL {
		goto aL
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eM
	if eM != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aL:
	eN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eN == -1 {
		goto aM
	}
	aK = m.Env.PyLong_FromSsize_t(m, eN)
	a = m.M
	if aK == 0 {
		goto aM
	}
	aL = Fn5021(m, aJ, aK)
	a = m.M
	if aL == 0 {
		fH = aK
		goto aN
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eO {
		goto aO
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eP
	if eP != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aO:
	eQ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eQ {
		goto aP
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eR
	if eR != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aP:
	eS = 0
	k = Fn5022(m, e, aL)
	a = m.M
	if k != 0 {
		goto cw
	}
	U = eS
	V = d
	W = aL
	X = c
	Y = b
	Z = i
	aa = j
	ab = 484
	ac = e
	ad = g
	ae = h
	af = f
	ag = 0
	goto d
aN:
	cD = fH
	cE = d
	bh = aJ
	cF = c
	cG = i
	cH = j
	cI = 484
	cJ = h
	cK = f
	cL = 0
	cM = 0
	goto L
aM:
	fH = 0
	goto aN
cw:
	eT = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eT {
		goto aQ
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eU
	if eU != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aQ:
	jz = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[113])))
	if b == eV {
		goto P
	}
	jA = m.G5
	if b == jA {
		goto cx
	}
	jB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jC = m.G20
	if jB != jC {
		goto cy
	}
	jD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if jD != 1 {
		goto aR
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cq = a7 & 32
	eW = int32(uint32(a7)>>2) & 7
	if eW == 1 {
		goto cz
	}
	if eW != 2 {
		goto cA
	}
	if cq == 0 {
		goto cB
	}
	if a7&64 != 0 {
		goto cC
	}
	eX = 28
cD:
	jE = int32(*(*uint16)(unsafe.Add(a, uint32(b+eX))))
	a8 = jE
q:
	if a8 == 62 {
		goto P
	}
aR:
	jT = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[127])))
	if b == e4 {
		goto r
	}
	jU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jV = m.G20
	if jU != jV {
		goto cE
	}
	jW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if jW != 1 {
		goto aS
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cr = a9 & 32
	e5 = int32(uint32(a9)>>2) & 7
	if e5 == 1 {
		goto cF
	}
	if e5 != 2 {
		goto cG
	}
	if cr == 0 {
		goto cH
	}
	if a9&64 != 0 {
		goto cI
	}
	e6 = 28
cJ:
	jX = int32(*(*uint16)(unsafe.Add(a, uint32(b+e6))))
	ba = jX
s:
	if ba == 60 {
		goto r
	}
aS:
	j6 = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[128])))
	if b == fd {
		goto t
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j8 = m.G20
	if j7 != j8 {
		goto cK
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j9 != 1 {
		goto Q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cs = bb & 32
	fe = int32(uint32(bb)>>2) & 7
	if fe == 1 {
		goto cL
	}
	if fe != 2 {
		goto cM
	}
	if cs == 0 {
		goto cN
	}
	if bb&64 != 0 {
		goto cO
	}
	ff = 28
cP:
	ka = int32(*(*uint16)(unsafe.Add(a, uint32(b+ff))))
	bc = ka
u:
	if bc == 94 {
		goto t
	}
Q:
	aR = Fn4976(m, j, k)
	a = m.M
	if aR != 0 {
		goto cQ
	}
	q = d
	r = c
	s = b
	t = i
	u = j
	v = 493
	w = e
	x = g
	y = h
	z = f
	A = k
	goto a
t:
	ct = m.Env.PyObject_Size(m, k)
	a = m.M
	if ct != -1 {
		goto cR
	}
	q = d
	r = c
	s = b
	t = i
	u = j
	v = 490
	w = e
	x = g
	y = h
	z = f
	A = k
	goto a
r:
	aN = m.Env.PyNumber_Add(m, j, i)
	a = m.M
	if aN != 0 {
		goto cS
	}
	q = d
	r = c
	s = b
	t = i
	u = j
	v = 488
	w = e
	x = g
	y = h
	z = f
	A = k
	goto a
cx:
	jN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[127])))
	jP = m.G5
	if jO == jP {
		goto r
	}
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[128])))
	jS = m.G5
	if jR != jS {
		goto Q
	}
	goto t
P:
	aM = Fn4976(m, k, j)
	a = m.M
	if aM != 0 {
		goto cT
	}
	q = d
	r = c
	s = b
	t = i
	u = j
	v = 486
	w = e
	x = g
	y = h
	z = f
	A = k
	goto a
cy:
	jM = m.Env.PyObject_RichCompare(m, b, eV, int32(2))
	a = m.M
	e1 = Fn4966(m, jM)
	a = m.M
	if 0 <= e1 {
		goto cU
	}
	q = d
	r = c
	s = b
	t = i
	u = j
	v = 485
	w = e
	x = g
	y = h
	z = f
	A = k
	goto a
cA:
	if cq == 0 {
		goto cV
	}
	if a7&64 != 0 {
		goto cW
	}
	eZ = 28
cX:
	e0 = b + eZ
cY:
	jL = *(*int32)(unsafe.Add(a, uint32(e0)))
	a8 = jL
	goto q
cB:
	jI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	jJ = int32(*(*uint16)(unsafe.Add(a, uint32(jI))))
	a8 = jJ
	goto q
cz:
	if cq == 0 {
		goto cZ
	}
	if a7&64 != 0 {
		goto c0
	}
	eY = 28
c1:
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(b+eY))))
	a8 = jF
	goto q
cC:
	eX = 20
	goto cD
cZ:
	jG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(jG))))
	a8 = jH
	goto q
c0:
	eY = 20
	goto c1
cV:
	jK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e0 = jK
	goto cY
cW:
	eZ = 20
	goto cX
cU:
	if e1 == 0 {
		goto aR
	}
	goto P
cT:
	bz = m.Env.PyNumber_Add(m, aM, i)
	a = m.M
	if bz == 0 {
		ah = aM
		ai = d
		aj = c
		ak = b
		al = i
		am = j
		an = 486
		ao = e
		ap = g
		aq = h
		ar = f
		as = k
		goto c
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if !(e2 <= 1073741823) {
		B = d
		C = c
		D = b
		E = i
		F = j
		G = bz
		H = e
		I = g
		J = h
		K = f
		L = k
		goto b
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = e3
	if e3 != 0 {
		B = d
		C = c
		D = b
		E = i
		F = j
		G = bz
		H = e
		I = g
		J = h
		K = f
		L = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	B = d
	C = c
	D = b
	E = i
	F = j
	G = bz
	H = e
	I = g
	J = h
	K = f
	L = k
	goto b
cE:
	j5 = m.Env.PyObject_RichCompare(m, b, e4, int32(2))
	a = m.M
	fa = Fn4966(m, j5)
	a = m.M
	if 0 <= fa {
		goto c2
	}
	q = d
	r = c
	s = b
	t = i
	u = j
	v = 487
	w = e
	x = g
	y = h
	z = f
	A = k
	goto a
cG:
	if cr == 0 {
		goto c3
	}
	if a9&64 != 0 {
		goto c4
	}
	e8 = 28
c5:
	e9 = b + e8
c6:
	j4 = *(*int32)(unsafe.Add(a, uint32(e9)))
	ba = j4
	goto s
cH:
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	j2 = int32(*(*uint16)(unsafe.Add(a, uint32(j1))))
	ba = j2
	goto s
cF:
	if cr == 0 {
		goto c7
	}
	if a9&64 != 0 {
		goto c8
	}
	e7 = 28
c9:
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(b+e7))))
	ba = jY
	goto s
cI:
	e6 = 20
	goto cJ
c7:
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(jZ))))
	ba = j0
	goto s
c8:
	e7 = 20
	goto c9
c3:
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e9 = j3
	goto c6
c4:
	e8 = 20
	goto c5
c2:
	if fa == 0 {
		goto aS
	}
	goto r
cS:
	bA = Fn4976(m, aN, k)
	a = m.M
	if bA == 0 {
		U = eS
		V = d
		W = aN
		X = c
		Y = b
		Z = i
		aa = j
		ab = 488
		ac = e
		ad = g
		ae = h
		af = f
		ag = k
		goto d
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aN)))
	if !(fb <= 1073741823) {
		B = d
		C = c
		D = b
		E = i
		F = j
		G = bA
		H = e
		I = g
		J = h
		K = f
		L = k
		goto b
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fc
	if fc != 0 {
		B = d
		C = c
		D = b
		E = i
		F = j
		G = bA
		H = e
		I = g
		J = h
		K = f
		L = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	B = d
	C = c
	D = b
	E = i
	F = j
	G = bA
	H = e
	I = g
	J = h
	K = f
	L = k
	goto b
cK:
	ki = m.Env.PyObject_RichCompare(m, b, fd, int32(2))
	a = m.M
	fj = Fn4966(m, ki)
	a = m.M
	if 0 <= fj {
		goto da
	}
	q = d
	r = c
	s = b
	t = i
	u = j
	v = 489
	w = e
	x = g
	y = h
	z = f
	A = k
	goto a
cM:
	if cs == 0 {
		goto db
	}
	if bb&64 != 0 {
		goto dc
	}
	fh = 28
dd:
	fi = b + fh
de:
	kh = *(*int32)(unsafe.Add(a, uint32(fi)))
	bc = kh
	goto u
cN:
	ke = *(*int32)(unsafe.Add(a, uint32(b)+28))
	kf = int32(*(*uint16)(unsafe.Add(a, uint32(ke))))
	bc = kf
	goto u
cL:
	if cs == 0 {
		goto df
	}
	if bb&64 != 0 {
		goto dg
	}
	fg = 28
dh:
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(b+fg))))
	bc = kb
	goto u
cO:
	ff = 20
	goto cP
df:
	kc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(kc))))
	bc = kd
	goto u
dg:
	fg = 20
	goto dh
db:
	kg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fi = kg
	goto de
dc:
	fh = 20
	goto dd
da:
	if fj == 0 {
		goto Q
	}
	goto t
cR:
	fk = base.I32_div_s(ct, int32(2))
	cu = 0
	cv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+56))
	if cw == cu {
		bC = cu
		bD = cv
		goto v
	}
	kj = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	if kj == 0 {
		bC = cu
		bD = cv
		goto v
	}
	cx = 491
	fl = fk - base.B2i32(ct < fk<<1)
	bd = m.Env.PyLong_FromSsize_t(m, fl)
	a = m.M
	if bd == 0 {
		q = d
		r = c
		s = b
		t = i
		u = j
		v = cx
		w = e
		x = g
		y = h
		z = f
		A = k
		goto a
	}
	fm = m.G5
	be = m.Env.PySlice_New(m, fm, bd, fm)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fn {
		goto aT
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fo
	if fo != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aT:
	if be == 0 {
		q = d
		r = c
		s = b
		t = i
		u = j
		v = cx
		w = e
		x = g
		y = h
		z = f
		A = k
		goto a
	}
	kk = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	aO = m.T0[kk].(func(*base.Module, int32, int32) int32)(m, k, be)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fp {
		goto aU
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fq
	if fq != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aU:
	if aO == 0 {
		q = d
		r = c
		s = b
		t = i
		u = j
		v = cx
		w = e
		x = g
		y = h
		z = f
		A = k
		goto a
	}
	aP = Fn4976(m, aO, j)
	a = m.M
	if aP != 0 {
		goto di
	}
	ah = aO
	ai = d
	aj = c
	ak = b
	al = i
	am = j
	an = 491
	ao = e
	ap = g
	aq = h
	ar = f
	as = k
	goto c
v:
	kn = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	*(*int32)(unsafe.Add(a, uint32(l))) = kn
	ko = m.G1
	kp = m.G10
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = m.Env.PyErr_Format(m, kq, ko+58379, l)
	a = m.M
	aS = bC
	aT = d
	aU = c
	aV = b
	aW = i
	aX = j
	aY = 491
	aZ = e
	a0 = g
	a1 = h
	a2 = f
	a3 = k
	goto f
di:
	fr = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fr {
		goto aV
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fs
	if fs != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aV:
	S = m.Env.PyNumber_Add(m, aP, i)
	a = m.M
	if S == 0 {
		U = 0
		V = d
		W = aP
		X = c
		Y = b
		Z = i
		aa = j
		ab = 491
		ac = e
		ad = g
		ae = h
		af = f
		ag = k
		goto d
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ft {
		goto aW
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fu
	if fu != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aW:
	cy = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+56))
	if cz == 0 {
		bC = S
		bD = cy
		goto v
	}
	kl = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	if kl == 0 {
		bC = S
		bD = cy
		goto v
	}
	cA = 491
	bf = m.Env.PyLong_FromSsize_t(m, fl)
	a = m.M
	if bf == 0 {
		ah = S
		ai = d
		aj = c
		ak = b
		al = i
		am = j
		an = cA
		ao = e
		ap = g
		aq = h
		ar = f
		as = k
		goto c
	}
	fv = m.G5
	bg = m.Env.PySlice_New(m, bf, fv, fv)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fw {
		goto aX
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fx
	if fx != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aX:
	if bg == 0 {
		ah = S
		ai = d
		aj = c
		ak = b
		al = i
		am = j
		an = cA
		ao = e
		ap = g
		aq = h
		ar = f
		as = k
		goto c
	}
	km = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	aQ = m.T0[km].(func(*base.Module, int32, int32) int32)(m, k, bg)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fy {
		goto aY
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fz
	if fz != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aY:
	if aQ == 0 {
		ah = S
		ai = d
		aj = c
		ak = b
		al = i
		am = j
		an = cA
		ao = e
		ap = g
		aq = h
		ar = f
		as = k
		goto c
	}
	bB = Fn4976(m, S, aQ)
	a = m.M
	if bB == 0 {
		U = S
		V = d
		W = aQ
		X = c
		Y = b
		Z = i
		aa = j
		ab = 491
		ac = e
		ad = g
		ae = h
		af = f
		ag = k
		goto d
	}
	fA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fA {
		goto aZ
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fB
	if fB != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aZ:
	fC = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if !(fC <= 1073741823) {
		B = d
		C = c
		D = b
		E = i
		F = j
		G = bB
		H = e
		I = g
		J = h
		K = f
		L = k
		goto b
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fD
	if fD != 0 {
		B = d
		C = c
		D = b
		E = i
		F = j
		G = bB
		H = e
		I = g
		J = h
		K = f
		L = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	B = d
	C = c
	D = b
	E = i
	F = j
	G = bB
	H = e
	I = g
	J = h
	K = f
	L = k
	goto b
cQ:
	bE = m.Env.PyNumber_Add(m, aR, i)
	a = m.M
	if bE == 0 {
		fE = 0
		cD = fE
		cE = d
		bh = aR
		cF = c
		cG = i
		cH = j
		cI = 493
		cJ = h
		cK = f
		cL = k
		cM = fE
		goto L
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aR)))
	if !(fF <= 1073741823) {
		B = d
		C = c
		D = b
		E = i
		F = j
		G = bE
		H = e
		I = g
		J = h
		K = f
		L = k
		goto b
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fG
	if fG != 0 {
		B = d
		C = c
		D = b
		E = i
		F = j
		G = bE
		H = e
		I = g
		J = h
		K = f
		L = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	B = d
	C = c
	D = b
	E = i
	F = j
	G = bE
	H = e
	I = g
	J = h
	K = f
	L = k
	goto b
}
func Fn8975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var be, gR, b, cg, bA, bB, ch, bC, ci, bD, cj, gS, gT, ck, gU, cl int32
	var gV, cm, bE, cn, gW, co, gX, cp, bF, gY, bf, gZ, g0, g1, bg, cq int32
	var cr, bh, cs, ct, bi, cu, bG, bH, bI, cv, g2, cw, g3, cx, bJ, g4 int32
	var cy, g5, cz, l, n, d, cA, cB, g6, g7, cC, cD, ai, g8, cE, cF int32
	var cG, g9, ha, hb, bj, cH, cI, bk, cJ, cK, cL, hc, ar, bl, hd, he int32
	var e, cM, cN, hf, hg, as, c, cO, cP, hh, hi, hj, hk, cQ, hl, hm int32
	var k, hn, ho, hp, hq, cR, cS, cT, cU, hr, bK, hs, at, cV, cW, ht int32
	var hu, hv, cX, A, hw, hx, bm, au, cY, cZ, c0, c1, hy, c2, bL, hz int32
	var c3, c4, c5, T, av, aw, c6, h, c7, c8, c9, da, db, dc, dd, hA int32
	var hB, de, df, bn, dg, hC, dh, bM, di, dj, ax, hD, hE, hF, hG, bN int32
	var dk, dl, dm, hH, hI, hJ, bo, dn, bO, do, dp, dq, bP, ay, az, dr int32
	var ds, o, dt, du, hK, bQ, U, aA, dv, hL, hM, dw, dx, dy, dz, dA int32
	var aB, aC, dB, dC, dD, dE, V, p, hN, hO, hP, hQ, dF, dG, bR, dH int32
	var dI, dJ, hR, bS, hS, aD, dK, dL, hT, hU, hV, dM, H, hW, hX, bT int32
	var bU, dN, dO, dP, dQ, dR, dS, aE, aj, bp, dT, dU, dV, dW, dX, dY int32
	var dZ, bq, d0, d1, d2, d3, d4, hY, d5, d6, hZ, h0, h1, d7, d8, h2 int32
	var bV, h3, aF, d9, ea, h4, h5, h6, eb, x, bW, br, L, h7, h8, bs int32
	var W, ec, ed, ee, ef, h9, eg, bX, ia, eh, ei, ej, aG, aH, X, ek int32
	var i, el, em, en, eo, ep, eq, er, es, et, ib, ic, eu, ev, bt, ew int32
	var id, ex, bY, ey, ez, aI, ie, ig, ih, ii, bZ, eA, eB, eC, ij, ik int32
	var il, bu, eD, b0, eE, eF, b1, eG, aJ, aK, eH, eI, q, eJ, eK, im int32
	var b2, N, aL, in, io, eL, eM, eN, eO, eP, f, y, ak, ip, iq, eQ int32
	var eR, b3, eS, eT, ir, is, it, iu, eU, aM, b4, eV, eW, iv, eX, eY int32
	var eZ, e0, aN, b5, e1, e2, e3, e4, iw, e5, e6, ix, e7, aO, b6, e8 int32
	var e9, z, fa, fb, fc, fd, fe, ff, fg, g, fh, iy, b7, iz, aP, fi int32
	var fj, iA, iB, iC, fk, I, iD, iE, b8, b9, fl, fm, fn, fo, aQ, al int32
	var fp, fq, fr, B, fs, ft, fu, fv, iF, iG, iH, iI, fw, fx, fy, iJ int32
	var aR, iK, iL, iM, iN, fz, fA, fB, fC, ca, fD, fE, cb, fF, fG, fH int32
	var fI, iO, J, fJ, fK, fL, fM, iP, iQ, iR, iS, j, fN, fO, fP, fQ int32
	var fR, iT, iU, Y, fS, fT, fU, fV, iV, iW, iX, iY, fW, fX, fY, iZ int32
	var cc, i0, aS, fZ, f0, i1, i2, i3, f1, K, i4, i5, cd, ce, f2, f3 int32
	var f4, f5, f6, am, aT, f7, bv, f8, f9, ga, gb, gc, gd, ge, gf, gg int32
	var gh, gi, C, Z, aa, ab, gj, gk, gl, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, gm, gn, gp, gq, gr, gs, gt, i6, gu, gv, i7, i8 int32
	var i9, ac, ad, ae, af, ag, cf, r, s, t, u, v, w, gw, gx, a5 int32
	var a6, a7, a8, ah, gy, gz, an, ao, ap, aq, gA, gB, D, E, F, G int32
	var O, P, Q, R, S, gC, bw, a9, ba, bb, bc, gD, gE, gF, gG, gH int32
	var gI, gJ, gK, bx, gL, gM, by, gN, gO, bz, gP, gQ, bd int32
	var ja, jb int64
	_, _, _, _, _, _, _, _, _ = g1, g8, hb, hG, hJ, h1, ii, il, i9
	be = 0
	gR = m.G0
	b = gR - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 0
	cg = m.G1
	ja = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jb
	if l3 == be {
		goto K
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bA < 0 {
		goto q
	}
	if bA == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto a1
	default:
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 51441
	g8 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto a3
	}
	cE = ai + 7248
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cE
	if l2 < 1 {
		goto a5
	}
	cF = 3
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cF
	if l2 < 1 {
		goto a7
	}
	cG = ai + 24961
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cG
	g9 = m.G10
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_Format(m, ha, ai+94797, b)
	a = m.M
h:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bj == 0 {
		goto r
	}
	cH = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cH {
		goto r
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = cI
	if cI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
r:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bk == 0 {
		goto s
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cJ {
		goto s
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = cK
	if cK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
s:
	cL = m.G1
	Fn8838(m, cL+51434, 191, cL+3178)
	a = m.M
	bd = 0
i:
	m.G0 = b + 192
	return bd
O:
	if a9 == 0 {
		goto t
	}
	gD = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gD {
		goto t
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gE
	if gE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
t:
	if ba == 0 {
		goto u
	}
	gF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gF {
		goto u
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gG
	if gG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
u:
	if bc == 0 {
		goto v
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gH {
		goto v
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gI
	if gI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
v:
	gJ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gJ {
		goto P
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gK
	if gK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
P:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bx == 0 {
		goto w
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gL {
		goto w
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gM
	if gM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
w:
	by = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if by == 0 {
		goto x
	}
	gN = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gN {
		goto x
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gO
	if gO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
x:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bz == 0 {
		bd = bb
		goto i
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gP {
		bd = bb
		goto i
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gQ
	if gQ != 0 {
		bd = bb
		goto i
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	bd = bb
	goto i
d:
	gC = m.G1
	Fn8838(m, gC+51434, R, gC+3178)
	a = m.M
	bw = O
	a9 = P
	ba = Q
	bb = cB
	bc = S
	goto O
b:
	O = D
	P = E
	Q = F
	R = G
	S = 0
	goto d
a9:
	hc = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[132])))
	bl = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cC != 1 {
		goto ba
	}
	if 1073741823 < bl {
		e = ar
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bl + 1
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[132])))
	e = he
bb:
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cM {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cM + 1
bc:
	cN = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	as = 0
	c = m.Env.PyObject_VectorcallMethod(m, hg, b+160, int32(-2147483646), as)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cO {
		goto Q
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cP
	if cP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	if c != 0 {
		goto bd
	}
	O = d
	P = e
	Q = 0
	R = 195
	S = as
	goto d
j:
	d = *(*int32)(unsafe.Add(a, uint32(b)+176))
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cA {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cA + 1
be:
	cB = 0
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[131])))
	cC = m.Env.PySequence_Contains(m, d, g7)
	a = m.M
	if cB <= cC {
		goto a9
	}
	cD = 0
	D = d
	E = cD
	F = cD
	G = 193
	goto b
K:
	switch l2 + -1 {
	case 0:
		bG = 0
		bH = be
		goto R
	case 1:
		ct = be
		goto S
	case 2:
		goto bf
	default:
		goto a2
	}
q:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bg == 0 {
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cq {
		goto h
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = cr
	if cr != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	goto h
L:
	gS = m.G1
	gT = Fn8934(m, l3, l1+l2<<2, b+160, b+176, l2, bA, gS+51441)
	a = m.M
	if gT < 0 {
		goto q
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if ck != 0 {
		bE = ck
		goto bg
	}
	gU = m.G11
	cl = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < cl {
		goto bh
	}
	gV = m.G11
	*(*int32)(unsafe.Add(a, uint32(gV))) = cl + 1
bh:
	cm = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cm
	bE = cm
bg:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cn != 0 {
		bF = cn
		goto bi
	}
	gW = m.G11
	co = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < co {
		goto bj
	}
	gX = m.G11
	*(*int32)(unsafe.Add(a, uint32(gX))) = co + 1
bj:
	cp = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cp
	bF = cp
bi:
	if l2 != 0 {
		l = bE
		n = bF
		goto j
	}
	gY = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if gY != 0 {
		l = bE
		n = bF
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bf + 51441
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bf + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bf + 95378
	gZ = m.G10
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_Format(m, g0, bf+94797, b+128)
	a = m.M
	goto q
M:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cj {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cj + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bD
	goto L
N:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ci {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = ci + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bC
	goto M
a1:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ch {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = ch + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bB
	goto N
R:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	cv = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cv {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cv + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bI
	if bG != 0 {
		bJ = bG
		goto bo
	}
	g2 = m.G11
	cw = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < cw {
		goto bp
	}
	g3 = m.G11
	*(*int32)(unsafe.Add(a, uint32(g3))) = cw + 1
bp:
	cx = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cx
	bJ = cx
bo:
	if bH != 0 {
		l = bJ
		n = bH
		goto j
	}
	g4 = m.G11
	cy = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < cy {
		goto bq
	}
	g5 = m.G11
	*(*int32)(unsafe.Add(a, uint32(g5))) = cy + 1
bq:
	cz = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cz
	l = bJ
	n = cz
	goto j
S:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cu {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cu + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bi
	bG = bi
	bH = ct
	goto R
bf:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cs {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cs + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bh
	ct = bh
	goto S
a3:
	cE = ai + 7675
	goto a4
a5:
	cF = 1
	goto a6
a7:
	cG = ai + 95378
	goto a8
k:
	gA = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gA {
		D = d
		E = ao
		F = ap
		G = aq
		goto b
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gB
	if gB != 0 {
		D = d
		E = ao
		F = ap
		G = aq
		goto b
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	D = d
	E = ao
	F = ap
	G = aq
	goto b
l:
	if ah == 0 {
		goto y
	}
	gy = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gy {
		goto y
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gz
	if gz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
y:
	if a5 == 0 {
		D = d
		E = a6
		F = a7
		G = a8
		goto b
	}
	an = a5
	ao = a6
	ap = a7
	aq = a8
	goto k
c:
	gw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gw {
		a5 = s
		a6 = t
		a7 = u
		a8 = v
		ah = w
		goto l
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gx
	if gx != 0 {
		a5 = s
		a6 = t
		a7 = u
		a8 = v
		ah = w
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	a5 = s
	a6 = t
	a7 = u
	a8 = v
	ah = w
	goto l
f:
	cf = 0
	if ac == cf {
		a5 = cf
		a6 = ad
		a7 = ae
		a8 = af
		ah = ag
		goto l
	}
	r = ac
	s = cf
	t = ad
	u = ae
	v = af
	w = ag
	goto c
T:
	gq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gq {
		goto U
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gr
	if gr != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	gs = 0
	gt = 197
	i6 = Fn8845(m)
	a = m.M
	if i6 != 0 {
		ac = N
		ad = e
		ae = c
		af = gt
		ag = gs
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gp
	gu = m.G1
	if N != 0 {
		goto bt
	}
	gv = 24961
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gu + gv
	i7 = m.G24
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = m.Env.PyErr_Format(m, i8, gu+48057, b+64)
	a = m.M
	ac = N
	ad = e
	ae = c
	af = gt
	ag = gs
	goto f
V:
	O = d
	P = g
	Q = c
	R = 198
	S = as
	goto d
z:
	gm = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gm {
		ac = aZ
		ad = a0
		ae = a1
		af = a2
		ag = a4
		goto f
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gn
	if gn != 0 {
		ac = aZ
		ad = a0
		ae = a1
		af = a2
		ag = a4
		goto f
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	ac = aZ
	ad = a0
	ae = a1
	af = a2
	ag = a4
	goto f
g:
	aZ = aU
	a0 = aV
	a1 = aW
	a2 = aX
	a3 = aY
	a4 = 0
	goto z
W:
	aU = gl
	aV = g
	aW = c
	aX = 198
	aY = B
	goto g
X:
	O = Y
	P = g
	Q = c
	R = gk
	S = j
	goto d
A:
	gk = 202
	goto X
e:
	gj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gj {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = gj + 1
bv:
	bw = C
	a9 = Z
	ba = aa
	bb = C
	bc = ab
	goto O
Y:
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
	C = gf
	Z = gg
	aa = gh
	ab = gi
	goto e
Z:
	if d7 != 0 {
		goto bw
	}
	g = e
B:
	fh = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[133])))
	b7 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[137])))
	iz = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, iy, b7, iz)
	a = m.M
	if aP == 0 {
		goto bx
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fi {
		I = aP
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = fi + 1
	I = aP
aa:
	iD = *(*int32)(unsafe.Add(a, uint32(I)+4))
	iE = m.G21
	if iD == iE {
		goto by
	}
	aQ = I
	al = 0
	fp = b + 164
	fq = -2147483648
bz:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fr
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = al
	B = Fn8842(m, aQ, fp, fq)
	a = m.M
	if al == fr {
		goto C
	}
	fs = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fs {
		goto C
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ft
	if ft != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
C:
	fu = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fu {
		goto ab
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fv
	if fv != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ab:
	if B != 0 {
		goto bA
	}
	O = d
	P = g
	Q = c
	R = 198
	S = 0
	goto d
ba:
	if 1073741823 < bl {
		k = ar
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bl + 1
	hl = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[132])))
	k = hm
bB:
	hn = m.G12
	if l == hn {
		goto ac
	}
	ho = m.G11
	if l == ho {
		goto ac
	}
	hp = m.G5
	if l != hp {
		goto bC
	}
ac:
	hq = m.G12
	cT = base.B2i32(l == hq)
bD:
	if cT != 0 {
		goto bE
	}
	V = d
	p = k
bF:
	hN = m.G12
	if p == hN {
		goto ad
	}
	hO = m.G11
	if p == hO {
		goto ad
	}
	hP = m.G5
	if p != hP {
		goto bG
	}
ad:
	hQ = m.G12
	dH = base.B2i32(p == hQ)
bH:
	if dH != 0 {
		goto bI
	}
	dI = 0
	C = V
	Z = p
	aa = dI
	ab = dI
	goto e
bd:
	hh = m.G12
	if l == hh {
		goto ae
	}
	hi = m.G11
	if l == hi {
		goto ae
	}
	hj = m.G5
	if l != hj {
		goto bJ
	}
ae:
	hk = m.G12
	d7 = base.B2i32(l == hk)
	goto Z
bJ:
	cQ = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= cQ {
		d7 = cQ
		goto Z
	}
	D = d
	E = e
	F = c
	G = 196
	goto b
bC:
	cR = 0
	cS = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if cR <= cS {
		cT = cS
		goto bD
	}
	D = d
	E = k
	F = cR
	G = 205
	goto b
D:
	D = d
	E = k
	F = 0
	G = 206
	goto b
af:
	d3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d3 {
		goto ag
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d4
	if d4 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ag:
	hY = Fn8845(m)
	a = m.M
	if hY != 0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d2
	d5 = m.G1
	if U != 0 {
		goto bL
	}
	d6 = 24961
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d5 + d6
	hZ = m.G24
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = m.Env.PyErr_Format(m, h0, d5+48057, b+112)
	a = m.M
bK:
	ac = U
	ad = k
	ae = 0
	af = 206
	ag = 0
	goto f
ah:
	D = V
	E = p
	F = d0
	G = d1
	goto b
bN:
	bR = 0
	r = A
	s = bR
	t = k
	u = bR
	v = 206
	w = bR
	goto c
bO:
	aU = bm
	aV = k
	aW = 0
	aX = 206
	aY = au
	goto g
bE:
	cU = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[133])))
	bK = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[134])))
	hs = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, hr, bK, hs)
	a = m.M
	if at == 0 {
		goto bP
	}
	cV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cV {
		A = at
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cV + 1
	A = at
ai:
	hw = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hx = m.G21
	if hw != hx {
		goto bQ
	}
	bm = *(*int32)(unsafe.Add(a, uint32(A)+8))
	au = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cY {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cY + 1
bR:
	cZ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cZ {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cZ + 1
bS:
	c0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c0 {
		goto aj
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c1
	if c1 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = au
	hy = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[135])))
	if c2 == 0 {
		goto bO
	}
	c4 = b + 160
	c5 = 2
	T = c2
	av = bm
	aw = au
bT:
	c6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c6 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = c6 + 1
bU:
	h = m.Env.PyObject_Vectorcall(m, av, c4, c5, T)
	a = m.M
	if aw == 0 {
		goto E
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c7 {
		goto E
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = c8
	if c8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
E:
	c9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c9 {
		goto ak
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = da
	if da != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ak:
	db = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < db {
		goto al
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dc
	if dc != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
al:
	if h == 0 {
		goto D
	}
	dd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hA = m.G31
	if dd == hA {
		goto bV
	}
	hB = m.G30
	if dd != hB {
		goto bW
	}
	de = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if de != 2 {
		ax = de
		goto am
	}
	df = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dg {
		dh = df
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dg + 1
	hC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dh = hC
bX:
	bM = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	di = *(*int32)(unsafe.Add(a, uint32(bM)))
	if di <= 1073741823 {
		dp = bn
		dq = di
		bP = bM
		goto an
	}
	ay = bn
	az = bM
ao:
	dr = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dr {
		aB = ay
		aC = az
		goto m
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ds
	if ds == 0 {
		dy = ay
		dz = h
		dA = az
		goto ap
	}
	aB = ay
	aC = az
m:
	dB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dB {
		goto aq
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dC
	if dC != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aq:
	dD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dD {
		goto ar
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dE
	if dE != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ar:
	V = aB
	p = aC
	goto bF
bP:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto bY
	}
	ht = m.G15
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_GivenExceptionMatches(m, cW, hu)
	a = m.M
	if hv == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bY:
	cX = Fn8858(m, bK)
	a = m.M
	if cX == 0 {
		goto D
	}
	A = cX
	goto ai
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bL
	hz = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[135])))
	if c3 == bL {
		goto bN
	}
	c4 = b + 164
	c5 = -2147483647
	T = c3
	av = A
	aw = bL
	goto bT
ap:
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	aB = dy
	aC = dA
	goto m
bZ:
	dt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dt {
		goto as
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = du
	if du != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
as:
	hK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(hK)+112))
	U = m.T0[bQ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if U != 0 {
		goto b0
	}
	d2 = 0
	goto af
at:
	an = h
	ao = k
	ap = 0
	aq = 206
	goto k
bW:
	o = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if o != 0 {
		goto bZ
	}
	goto at
an:
	*(*int32)(unsafe.Add(a, uint32(bP))) = dq + 1
	ay = dp
	az = bP
	goto ao
b1:
	bo = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dn = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dn {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dn + 1
b2:
	bO = *(*int32)(unsafe.Add(a, uint32(h)+20))
	do = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741824 <= do {
		ay = bo
		az = bO
		goto ao
	}
	dp = bo
	dq = do
	bP = bO
	goto an
am:
	if ax < 3 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	hD = m.G1
	hE = m.G24
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_Format(m, hF, hD+94881, b+80)
	a = m.M
	goto at
bV:
	dj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dj == 2 {
		goto b1
	}
	ax = dj
	goto am
b3:
	bN = 0
	dk = 206
	if ax < bN {
		an = h
		ao = k
		ap = bN
		aq = dk
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ax
	dl = m.G1
	if ax == 1 {
		goto b4
	}
	dm = 24961
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dl + dm
	hH = m.G24
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_Format(m, hI, dl+48057, b+96)
	a = m.M
	an = h
	ao = k
	ap = bN
	aq = dk
	goto k
b4:
	dm = 95378
	goto b5
b0:
	aA = m.T0[bQ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aA == 0 {
		d2 = 1
		goto af
	}
	dv = 0
	hL = m.T0[bQ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	hM = Fn8846(m, hL, 2)
	a = m.M
	if !(dv <= hM) {
		aZ = U
		a0 = k
		a1 = dv
		a2 = 206
		a3 = o
		a4 = aA
		goto z
	}
	dw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dw {
		aB = U
		aC = aA
		goto m
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dx
	if dx != 0 {
		aB = U
		aC = aA
		goto m
	}
	dy = U
	dz = o
	dA = aA
	goto ap
bG:
	dF = 0
	dG = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if dF <= dG {
		dH = dG
		goto bH
	}
	d0 = dF
	d1 = 207
	goto ah
bI:
	dJ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[133])))
	bS = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[138])))
	hS = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, hR, bS, hS)
	a = m.M
	if aD == 0 {
		goto b6
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dK {
		H = aD
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dK + 1
	H = aD
au:
	hW = *(*int32)(unsafe.Add(a, uint32(H)+4))
	hX = m.G21
	if hW == hX {
		goto b7
	}
	dR = b + 164
	dS = -2147483646
	aE = H
	aj = 0
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aj
	bp = Fn8842(m, aE, dR, dS)
	a = m.M
	if aj == 0 {
		goto F
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dT {
		goto F
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dU
	if dU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
F:
	dV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dV {
		goto av
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dW
	if dW != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
av:
	if bp == 0 {
		goto G
	}
	dX = *(*int32)(unsafe.Add(a, uint32(V)))
	if dX <= 1073741823 {
		goto b9
	}
	dY = 0
	C = bp
	Z = p
	aa = dY
	ab = dY
	goto e
G:
	d0 = 0
	d1 = 208
	goto ah
b6:
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL == 0 {
		goto ca
	}
	hT = m.G15
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_GivenExceptionMatches(m, dL, hU)
	a = m.M
	if hV == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ca:
	dM = Fn8858(m, bS)
	a = m.M
	if dM == 0 {
		goto G
	}
	H = dM
	goto au
b7:
	bT = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < dN {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = dN + 1
cb:
	dO = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dO {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = dO + 1
cc:
	dP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dP {
		goto aw
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dQ
	if dQ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aw:
	dR = b + 160
	dS = 3
	aE = bT
	aj = bU
	goto b8
b9:
	dZ = dX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dZ
	bq = 0
	if dZ != 0 {
		C = bp
		Z = p
		aa = bq
		ab = bq
		goto e
	}
	ge = V
	gf = bp
	gg = p
	gh = bq
	gi = bq
	goto Y
bL:
	d6 = 95378
	goto bM
bw:
	d8 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[133])))
	bV = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[134])))
	h3 = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, h2, bV, h3)
	a = m.M
	if aF == 0 {
		goto cd
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d9 {
		x = aF
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = d9 + 1
	x = aF
ax:
	bW = 197
	br = 0
	L = Fn8966(m, c, br, br)
	a = m.M
	if L != 0 {
		goto ce
	}
	r = x
	s = br
	t = e
	u = c
	v = bW
	w = 0
	goto c
cd:
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea == 0 {
		goto ay
	}
	h4 = m.G15
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = m.Env.PyErr_GivenExceptionMatches(m, ea, h5)
	a = m.M
	if h6 != 0 {
		goto cf
	}
	O = d
	P = e
	Q = c
	R = 197
	S = as
	goto d
ay:
	eb = Fn8858(m, bV)
	a = m.M
	if eb != 0 {
		x = eb
		goto ax
	}
	O = d
	P = e
	Q = c
	R = 197
	S = as
	goto d
cf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
ce:
	h7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	h8 = m.G21
	if h7 != h8 {
		goto cg
	}
	bs = *(*int32)(unsafe.Add(a, uint32(x)+8))
	W = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ec {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ec + 1
ch:
	ed = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ed {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = ed + 1
ci:
	ee = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ee {
		goto az
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ef
	if ef != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = W
	h9 = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[135])))
	if eg == 0 {
		goto cj
	}
	ei = b + 160
	ej = 2
	aG = bs
	aH = W
	X = eg
ck:
	ek = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ek {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ek + 1
cl:
	i = m.Env.PyObject_Vectorcall(m, aG, ei, ej, X)
	a = m.M
	if aH == 0 {
		goto H
	}
	el = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < el {
		goto H
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = em
	if em != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
H:
	en = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < en {
		goto aA
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eo
	if eo != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aA:
	ep = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ep {
		goto aB
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eq
	if eq != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aB:
	er = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < er {
		goto aC
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = es
	if es != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aC:
	if i != 0 {
		goto cm
	}
	D = d
	E = e
	F = c
	G = 197
	goto b
n:
	fd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fd {
		goto aD
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fe
	if fe != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aD:
	ff = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ff {
		g = y
		goto B
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fg
	if fg != 0 {
		g = y
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = y
	goto B
cn:
	r = x
	s = 0
	t = e
	u = c
	v = bW
	w = L
	goto c
cj:
	fb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fb {
		goto aE
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fc
	if fc != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aE:
	r = bs
	s = br
	t = e
	u = c
	v = bW
	w = L
	goto c
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = L
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bX
	ia = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[135])))
	if eh == bX {
		goto cn
	}
	ei = b + 164
	ej = -2147483647
	aG = x
	aH = bX
	X = eh
	goto ck
cm:
	et = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ib = m.G31
	if et == ib {
		goto co
	}
	ic = m.G30
	if et != ic {
		goto cp
	}
	eu = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eu != 2 {
		aI = eu
		goto aF
	}
	ev = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ew {
		ex = ev
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = ew + 1
	id = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ex = id
cq:
	bY = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(bY)))
	if ey <= 1073741823 {
		eF = bt
		b1 = bY
		eG = ey
		goto aG
	}
	aJ = bt
	aK = bY
aH:
	eH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eH {
		f = aJ
		y = aK
		goto o
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eI
	if eI == 0 {
		eN = aJ
		eO = aK
		eP = i
		goto aI
	}
	f = aJ
	y = aK
o:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ip = m.G30
	if ak != ip {
		goto cr
	}
	iq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if iq == 0 {
		goto p
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eQ {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eQ + 1
cs:
	eR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = f
	eS = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < eS {
		goto n
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = eT
	if eT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	goto n
aI:
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
	f = eN
	y = eO
	goto o
ct:
	eJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eJ {
		goto aJ
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eK
	if eK != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aJ:
	im = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(im)+112))
	N = m.T0[b2].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if N != 0 {
		goto cu
	}
	gp = 0
	goto T
aK:
	aU = 0
	aV = e
	aW = c
	aX = 197
	aY = i
	goto g
cp:
	q = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if q != 0 {
		goto ct
	}
	goto aK
aG:
	*(*int32)(unsafe.Add(a, uint32(b1))) = eG + 1
	aJ = eF
	aK = b1
	goto aH
cv:
	bu = *(*int32)(unsafe.Add(a, uint32(i)+16))
	eD = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < eD {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = eD + 1
cw:
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	eE = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741824 <= eE {
		aJ = bu
		aK = b0
		goto aH
	}
	eF = bu
	b1 = b0
	eG = eE
	goto aG
aF:
	if aI < 3 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	ie = m.G1
	ig = m.G24
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_Format(m, ih, ie+94881, b+32)
	a = m.M
	goto aK
co:
	ez = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ez == 2 {
		goto cv
	}
	aI = ez
	goto aF
cx:
	bZ = 0
	eA = 197
	if aI < bZ {
		aU = bZ
		aV = e
		aW = c
		aX = eA
		aY = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI
	eB = m.G1
	if aI == 1 {
		goto cy
	}
	eC = 24961
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eB + eC
	ij = m.G24
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = m.Env.PyErr_Format(m, ik, eB+48057, b+48)
	a = m.M
	aU = bZ
	aV = e
	aW = c
	aX = eA
	aY = i
	goto g
cy:
	eC = 95378
	goto cz
cu:
	aL = m.T0[b2].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aL == 0 {
		gp = 1
		goto T
	}
	in = m.T0[b2].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	io = Fn8846(m, in, 2)
	a = m.M
	if !(0 <= io) {
		r = N
		s = aL
		t = e
		u = c
		v = 197
		w = q
		goto c
	}
	eL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eL {
		f = N
		y = aL
		goto o
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eM
	if eM != 0 {
		f = N
		y = aL
		goto o
	}
	eN = N
	eO = aL
	eP = q
	goto aI
a:
	fa = 0
	if fa <= z {
		goto n
	}
	r = f
	s = y
	t = e
	u = c
	v = 197
	w = fa
	goto c
p:
	e7 = 0
	aO = m.Env.PyLong_FromSsize_t(m, e7)
	a = m.M
	if aO != 0 {
		goto cA
	}
	r = f
	s = y
	t = e
	u = c
	v = 197
	w = e7
	goto c
cr:
	ir = m.G9
	if ak != ir {
		goto cB
	}
	is = m.G9
	it = *(*int32)(unsafe.Add(a, uint32(is)+56))
	iu = *(*int32)(unsafe.Add(a, uint32(it)+8))
	eU = 0
	aM = m.Env.PyLong_FromSsize_t(m, eU)
	a = m.M
	if aM != 0 {
		goto cC
	}
	r = f
	s = y
	t = e
	u = c
	v = 197
	w = eU
	goto c
cB:
	iv = *(*int32)(unsafe.Add(a, uint32(ak)+84))
	eX = iv & 96
	if eX == 32 {
		goto I
	}
	eY = *(*int32)(unsafe.Add(a, uint32(ak)+56))
	if eY == 0 {
		goto I
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+8))
	if eZ == 0 {
		goto I
	}
	e0 = 0
	aN = m.Env.PyLong_FromSsize_t(m, e0)
	a = m.M
	if aN != 0 {
		goto cD
	}
	r = f
	s = y
	t = e
	u = c
	v = 197
	w = e0
	goto c
cC:
	b4 = m.T0[iu].(func(*base.Module, int32, int32, int32) int32)(m, c, aM, f)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eV {
		z = b4
		goto a
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eW
	if eW != 0 {
		z = b4
		goto a
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	z = b4
	goto a
I:
	e3 = *(*int32)(unsafe.Add(a, uint32(ak)+52))
	if e3 == 0 {
		goto aL
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+20))
	if e4 == 0 {
		goto aL
	}
	iw = m.T0[e4].(func(*base.Module, int32, int32, int32) int32)(m, c, 0, f)
	a = m.M
	z = iw
	goto a
cD:
	b5 = m.T0[eZ].(func(*base.Module, int32, int32, int32) int32)(m, c, aN, f)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < e1 {
		z = b5
		goto a
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = e2
	if e2 != 0 {
		z = b5
		goto a
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	z = b5
	goto a
aL:
	if eX != 32 {
		goto p
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ak)+56))
	if e5 == 0 {
		goto p
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+8))
	if e6 == 0 {
		goto p
	}
	ix = Fn8976(m, c, e6, 0, f)
	a = m.M
	z = ix
	goto a
cA:
	b6 = m.Env.PyObject_SetItem(m, c, aO, f)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < e8 {
		z = b6
		goto a
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = e9
	if e9 != 0 {
		z = b6
		goto a
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	z = b6
	goto a
bx:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto cE
	}
	iA = m.G15
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_GivenExceptionMatches(m, fj, iB)
	a = m.M
	if iC == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	fk = Fn8858(m, b7)
	a = m.M
	if fk == 0 {
		goto V
	}
	I = fk
	goto aa
by:
	b8 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fl {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = fl + 1
cF:
	fm = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < fm {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = fm + 1
cG:
	fn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fn {
		goto aM
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fo
	if fo != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aM:
	aQ = b8
	al = b9
	fp = b + 160
	fq = 1
	goto bz
bA:
	iF = m.G12
	if n == iF {
		goto aN
	}
	iG = m.G11
	if n == iG {
		goto aN
	}
	iH = m.G5
	if n != iH {
		goto cH
	}
aN:
	iI = m.G12
	fy = base.B2i32(n == iI)
cI:
	if fy == 0 {
		goto aO
	}
	iJ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[139])))
	iK = m.G12
	if aR == iK {
		goto aP
	}
	iL = m.G11
	if aR == iL {
		goto aP
	}
	iM = m.G5
	if aR != iM {
		goto cJ
	}
aP:
	iN = m.G12
	fB = base.B2i32(aR == iN)
cK:
	if fB == 0 {
		goto aO
	}
	fC = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[139])))
	fD = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741824 <= fD {
		J = ca
		goto aQ
	}
	fG = ca
	fH = fC + 909624
	fI = fD
cL:
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 1
	iO = *(*int32)(unsafe.Add(a, uint32(fH)))
	J = iO
aQ:
	fJ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+52))
	fL = *(*int32)(unsafe.Add(a, uint32(fJ)+56))
	if fL == 0 {
		goto aR
	}
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	if fM == 0 {
		goto aR
	}
	iP = m.T0[fM].(func(*base.Module, int32, int32) int32)(m, B, J)
	a = m.M
	j = iP
aS:
	if j != 0 {
		goto cM
	}
	aZ = J
	a0 = g
	a1 = c
	a2 = 198
	a3 = B
	a4 = 0
	goto z
cH:
	fw = 0
	fx = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if fx < fw {
		gl = fw
		goto W
	}
	fy = fx
	goto cI
aO:
	fE = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[140])))
	fF = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < fF {
		J = cb
		goto aQ
	}
	fG = cb
	fH = fE + 907912
	fI = fF
	goto cL
cJ:
	fz = 0
	fA = m.Env.PyObject_IsTrue(m, aR)
	a = m.M
	if fA < fz {
		gl = fz
		goto W
	}
	fB = fA
	goto cK
aR:
	if fK == 0 {
		goto cN
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(fK)+12))
	if iQ != 0 {
		iR = Fn8964(m, B, J)
		a = m.M
		j = iR
		goto aS
	}
cN:
	iS = Fn8965(m, B, J)
	a = m.M
	j = iS
	goto aS
cM:
	fN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fN {
		goto aT
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fO
	if fO != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aT:
	fP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fP {
		goto aU
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fQ
	if fQ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aU:
	fR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fR {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fR + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c
	iT = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = j
	Y = m.Env.PyObject_VectorcallMethod(m, iU, b+160, int32(-2147483646), int32(0))
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fS {
		goto aV
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fT
	if fT != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aV:
	if Y == 0 {
		O = d
		P = g
		Q = c
		R = 200
		S = j
		goto d
	}
	fU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fU {
		goto aW
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fV
	if fV != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aW:
	iV = m.G12
	if g == iV {
		goto aX
	}
	iW = m.G11
	if g == iW {
		goto aX
	}
	iX = m.G5
	if g != iX {
		goto cP
	}
aX:
	iY = m.G12
	fX = base.B2i32(g == iY)
cQ:
	if fX != 0 {
		goto cR
	}
	C = Y
	Z = g
	aa = c
	ab = j
	goto e
cP:
	fW = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= fW {
		fX = fW
		goto cQ
	}
	gk = 201
	goto X
cR:
	fY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[133])))
	cc = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[138])))
	i0 = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, iZ, cc, i0)
	a = m.M
	if aS == 0 {
		goto cS
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fZ {
		K = aS
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = fZ + 1
	K = aS
aY:
	i4 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	i5 = m.G21
	if i4 == i5 {
		goto cT
	}
	f6 = b + 164
	am = 0
	aT = K
	f7 = -2147483646
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = am
	bv = Fn8842(m, aT, f6, f7)
	a = m.M
	if am == 0 {
		goto J
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f8 {
		goto J
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f9
	if f9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
J:
	ga = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ga {
		goto aZ
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gb
	if gb != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aZ:
	if bv == 0 {
		goto A
	}
	gc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gc {
		C = bv
		Z = g
		aa = c
		ab = j
		goto e
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gd
	if gd != 0 {
		C = bv
		Z = g
		aa = c
		ab = j
		goto e
	}
	ge = Y
	gf = bv
	gg = g
	gh = c
	gi = j
	goto Y
cS:
	f0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f0 == 0 {
		goto cV
	}
	i1 = m.G15
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = m.Env.PyErr_GivenExceptionMatches(m, f0, i2)
	a = m.M
	if i3 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cV:
	f1 = Fn8858(m, cc)
	a = m.M
	if f1 == 0 {
		goto A
	}
	K = f1
	goto aY
cT:
	cd = *(*int32)(unsafe.Add(a, uint32(K)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(K)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < f2 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = f2 + 1
cW:
	f3 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < f3 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = f3 + 1
cX:
	f4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < f4 {
		goto a0
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = f5
	if f5 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a0:
	f6 = b + 160
	am = ce
	aT = cd
	f7 = 3
	goto cU
bt:
	gv = 95378
	goto bu
}
func Fn9948(m *base.Module, l0 int32) int32 {
	a := m.M
	var eY, b, eZ, bF, e0, e1, e2, bG, bH, aA, aB, bI, bJ, bK, bL, bM int32
	var bN, aX, e3, e4, e5, e6, aY, bO, aZ, bP, e7, bQ, a0, e8, a1, e9 int32
	var bR, a2, bS, bT, a3, bU, bV, a4, aC, a5, a6, bW, fa, bX, bY, aD int32
	var fb, aE, fc, bZ, e, f, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm int32
	var fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC int32
	var fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS int32
	var fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8 int32
	var f9, ga, gb, gc, gd, ge, gf, a7, gg, gh, gi, gj, K, a8, gk, gl int32
	var b0, gm, gn, u, b1, b2, b3, b4, b5, b6, b7, b8, b9, gp, ca, h int32
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, gq int32
	var a9, ak, al, ba, cG, cH, ab, cI, cJ, cK, cL, aF, D, ac, gr, gs int32
	var gt, bb, cM, aG, gu, cN, gv, gw, bc, gx, gy, gz, bd, cO, am, gA int32
	var gB, aH, be, gC, cP, cQ, aI, bf, bg, bh, gD, gE, gF, gG, ad, gH int32
	var gI, gJ, gK, cR, cS, cT, cU, cV, gL, gM, i, L, gN, gO, l, R int32
	var gP, gQ, n, gR, gS, v, an, gT, gU, y, aJ, gV, gW, E, bi, gX int32
	var gY, N, cW, gZ, g0, S, g1, g2, ae, j, cX, cY, cZ, c0, c1, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, ao, bj, T, df int32
	var dg, g3, g4, g5, dh, di, dj, g6, bk, g7, ap, dk, dl, g8, g9, ha int32
	var dm, z, dn, hb, bl, hc, aq, do, dp, hd, he, hf, dq, F, hg, dr int32
	var hh, ds, hi, hj, dt, du, dv, dw, dx, dy, dz, dA, ar, hk, af, dB int32
	var dC, hl, hm, hn, dD, dE, ag, dF, dG, ho, hp, hq, dH, dI, O, dJ int32
	var dK, dL, dM, dN, ah, o, A, w, B, p, q, r, s, C, t, dO int32
	var dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, bm, aK, aL int32
	var aM, aN, d2, d3, as, at, au, G, H, I, d4, d5, U, V, d6, d7 int32
	var d8, d, c, hr, hs, ht, hu, hv, av, aw, hw, aO, d9, hx, aP, bn int32
	var ax, bo, bp, bq, hy, hz, hA, hB, hC, ea, eb, br, ec, hD, aQ, ed int32
	var J, bs, W, ee, x, ef, eg, bt, eh, ei, ej, ek, el, em, hE, hF int32
	var en, eo, ep, ai, g, aj, aR, eq, er, es, et, eu, ev, hG, X, aS int32
	var ew, ex, hH, P, ey, hI, aT, bu, ay, bv, bw, bx, hJ, ez, eA, az int32
	var by, hK, bz, eB, eC, eD, Y, hL, hM, eE, bA, bB, hN, aU, Q, bC int32
	var aV, eF, eG, bD, Z, eH, eI, eJ, eK, eL, hO, hP, eM, hQ, eN, eO int32
	var k, hR, hS, eP, aa, hT, eQ, eR, eS, eT, eU, hU, aW, hV, eV, eW int32
	var hW, hX, eX, bE int32
	var hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9 int64
	_, _, _, _ = e7, gG, hF, hT
	eY = m.G0
	b = eY - 256
	m.G0 = b
	eZ = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[142])))
	if bF == 0 {
		goto am
	}
	if bF != l0 {
		goto an
	}
	bE = 0
E:
	m.G0 = b + 256
	return bE
am:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bG {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bG + 1
ao:
	bH = m.G1
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[142]))) = l0
	aA = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[143]))) = aA
	aB = 0
	if aA == aB {
		O = aB
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bI {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bI + 1
ap:
	bJ = m.G1
	bK = m.Env.PyImport_AddModuleRef(m, bJ+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[144]))) = bK
	if bK == 0 {
		O = aB
		goto f
	}
	bL = m.G1
	bM = m.Env.PyImport_AddModuleRef(m, bL+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[145]))) = bM
	if bM == 0 {
		O = aB
		goto f
	}
	bN = 0
	aX = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[142])))
	e4 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[144])))
	e5 = m.Env.PyObject_SetAttrString(m, e3, aX+76223, e4)
	a = m.M
	if e5 < bN {
		O = bN
		goto f
	}
	e6 = m.G7
	aY = *(*int32)(unsafe.Add(a, uint32(e6)))
	if aY&-65536 == 51314688 {
		goto aq
	}
	bO = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(aY) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(aY)>>(uint(bO)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aZ + 20162
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aZ + 49329
	bP = b + 48
	e7 = m.Env.PyOS_snprintf(m, bP, int32(200), aZ+66380, b+bO)
	a = m.M
	bQ = 1
	a0 = 0
	e8 = m.Env.PyErr_WarnEx(m, a0, bP, bQ)
	a = m.M
	if e8 < a0 {
		d = a0
		c = bQ
		goto a
	}
aq:
	a1 = 0
	e9 = m.G1
	bR = m.Env.PyTuple_New(m, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[146]))) = bR
	if bR == a1 {
		O = a1
		goto f
	}
	a2 = 0
	bS = m.G1
	bT = m.Env.PyBytes_FromStringAndSize(m, bS+95378, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[147]))) = bT
	if bT == a2 {
		O = a2
		goto f
	}
	a3 = 0
	bU = m.G1
	bV = m.Env.PyUnicode_FromStringAndSize(m, bU+95378, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[148]))) = bV
	if bV == a3 {
		d = a3
		c = 1
		goto a
	}
	a4 = 0
	aC = a4
	a5 = a4
	a6 = a4
ar:
	bW = m.G1
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(bW+543040+aC))))
	bX = fa & 31
	bY = 0
	aD = m.Env.PyUnicode_DecodeUTF8(m, bW+543136+a5, bX, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD
	if aD == bY {
		aE = aD
		goto F
	}
	if uint32(a6) < 2 {
		aE = aD
		goto F
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	fb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aE = fb
F:
	if aE == 0 {
		goto as
	}
	fc = m.G1
	*(*int32)(unsafe.Add(a, uint32(fc+921796+aC+24))) = aE
	bZ = a6 + 1
	if bZ != 21 {
		aC = aC + 4
		a5 = a5 + bX
		a6 = bZ
		goto ar
	}
	e = 0
	f = 1
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[149])))
	ff = m.Env.PyObject_Hash(m, fe)
	a = m.M
	if ff == -1 {
		d = e
		c = f
		goto a
	}
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[150])))
	fi = m.Env.PyObject_Hash(m, fh)
	a = m.M
	if fi == -1 {
		d = e
		c = f
		goto a
	}
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[151])))
	fl = m.Env.PyObject_Hash(m, fk)
	a = m.M
	if fl == -1 {
		d = e
		c = f
		goto a
	}
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[152])))
	fo = m.Env.PyObject_Hash(m, fn)
	a = m.M
	if fo == -1 {
		d = e
		c = f
		goto a
	}
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[153])))
	fr = m.Env.PyObject_Hash(m, fq)
	a = m.M
	if fr == -1 {
		d = e
		c = f
		goto a
	}
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[154])))
	fu = m.Env.PyObject_Hash(m, ft)
	a = m.M
	if fu == -1 {
		d = e
		c = f
		goto a
	}
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[155])))
	fx = m.Env.PyObject_Hash(m, fw)
	a = m.M
	if fx == -1 {
		d = e
		c = f
		goto a
	}
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[156])))
	fA = m.Env.PyObject_Hash(m, fz)
	a = m.M
	if fA == -1 {
		d = e
		c = f
		goto a
	}
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[157])))
	fD = m.Env.PyObject_Hash(m, fC)
	a = m.M
	if fD == -1 {
		d = e
		c = f
		goto a
	}
	fE = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[158])))
	fG = m.Env.PyObject_Hash(m, fF)
	a = m.M
	if fG == -1 {
		d = e
		c = f
		goto a
	}
	fH = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[159])))
	fJ = m.Env.PyObject_Hash(m, fI)
	a = m.M
	if fJ == -1 {
		d = e
		c = f
		goto a
	}
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[160])))
	fM = m.Env.PyObject_Hash(m, fL)
	a = m.M
	if fM == -1 {
		d = e
		c = f
		goto a
	}
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[161])))
	fP = m.Env.PyObject_Hash(m, fO)
	a = m.M
	if fP == -1 {
		d = e
		c = f
		goto a
	}
	fQ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[162])))
	fS = m.Env.PyObject_Hash(m, fR)
	a = m.M
	if fS == -1 {
		d = e
		c = f
		goto a
	}
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[163])))
	fV = m.Env.PyObject_Hash(m, fU)
	a = m.M
	if fV == -1 {
		d = e
		c = f
		goto a
	}
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[164])))
	fY = m.Env.PyObject_Hash(m, fX)
	a = m.M
	if fY == -1 {
		d = e
		c = f
		goto a
	}
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[165])))
	f1 = m.Env.PyObject_Hash(m, f0)
	a = m.M
	if f1 == -1 {
		d = e
		c = f
		goto a
	}
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[166])))
	f4 = m.Env.PyObject_Hash(m, f3)
	a = m.M
	if f4 == -1 {
		d = e
		c = f
		goto a
	}
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[167])))
	f7 = m.Env.PyObject_Hash(m, f6)
	a = m.M
	if f7 == -1 {
		d = e
		c = f
		goto a
	}
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[168])))
	ga = m.Env.PyObject_Hash(m, f9)
	a = m.M
	if ga == -1 {
		d = e
		c = f
		goto a
	}
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[169])))
	gd = m.Env.PyObject_Hash(m, gc)
	a = m.M
	if gd == -1 {
		d = e
		c = f
		goto a
	}
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[170])))
	if gf == 0 {
		goto at
	}
	a7 = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[142])))
	gh = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[160])))
	gi = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[158])))
	gj = m.Env.PyObject_SetAttr(m, gg, gh, gi)
	a = m.M
	if gj < 0 {
		goto n
	}
at:
	K = 1
	a8 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if a8 == 0 {
		O = K
		goto f
	}
	gk = m.G1
	gl = m.Env.PyDict_GetItemString(m, a8, gk+20162)
	a = m.M
	if gl != 0 {
		goto au
	}
	b0 = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[142])))
	gn = m.Env.PyDict_SetItemString(m, a8, b0+20162, gm)
	a = m.M
	if gn < 0 {
		goto n
	}
au:
	u = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b9
	gp = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[143])))
	ca = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[167])))
	h = m.Env.PyImport_GetModule(m, ca)
	a = m.M
	if h == 0 {
		goto av
	}
	cb = m.Env.PyObject_HasAttrWithError(m, h, b1)
	a = m.M
	if cb != 0 {
		goto aw
	}
	cc = 6
ax:
	if cb == -1 {
		goto ay
	}
	cd = cc
az:
	switch cd {
	default:
	case 1, 2, 3, 4:
		goto c
	case 5:
		goto d
	case 6:
		goto e
	}
	ce = m.Env.PyObject_HasAttrWithError(m, h, b2)
	a = m.M
	if ce != 0 {
		goto aA
	}
	cf = 6
aB:
	if ce == -1 {
		goto aC
	}
	cg = cf
aD:
	switch cg {
	default:
	case 1, 2, 3, 4:
		goto c
	case 5:
		goto d
	case 6:
		goto e
	}
	ch = m.Env.PyObject_HasAttrWithError(m, h, b3)
	a = m.M
	if ch != 0 {
		goto aE
	}
	ci = 6
aF:
	if ch == -1 {
		goto aG
	}
	cj = ci
aH:
	switch cj {
	default:
	case 1, 2, 3, 4:
		goto c
	case 5:
		goto d
	case 6:
		goto e
	}
	ck = m.Env.PyObject_HasAttrWithError(m, h, b4)
	a = m.M
	if ck != 0 {
		goto aI
	}
	cl = 6
aJ:
	if ck == -1 {
		goto aK
	}
	cm = cl
aL:
	switch cm {
	default:
	case 1, 2, 3, 4:
		goto c
	case 5:
		goto d
	case 6:
		goto e
	}
	cn = m.Env.PyObject_HasAttrWithError(m, h, b5)
	a = m.M
	if cn != 0 {
		goto aM
	}
	co = 6
aN:
	if cn == -1 {
		goto aO
	}
	cp = co
aP:
	switch cp {
	default:
	case 1, 2, 3, 4:
		goto c
	case 5:
		goto d
	case 6:
		goto e
	}
	cq = m.Env.PyObject_HasAttrWithError(m, h, b6)
	a = m.M
	if cq != 0 {
		goto aQ
	}
	cr = 6
aR:
	if cq == -1 {
		goto aS
	}
	cs = cr
aT:
	switch cs {
	default:
	case 1, 2, 3, 4:
		goto c
	case 5:
		goto d
	case 6:
		goto e
	}
	ct = m.Env.PyObject_HasAttrWithError(m, h, b7)
	a = m.M
	if ct != 0 {
		goto aU
	}
	cu = 6
aV:
	if ct == -1 {
		goto aW
	}
	cv = cu
aX:
	switch cv {
	default:
	case 1, 2, 3, 4:
		goto c
	case 5:
		goto d
	case 6:
		goto e
	}
	cw = m.Env.PyObject_HasAttrWithError(m, h, b8)
	a = m.M
	if cw != 0 {
		goto aY
	}
	cx = 6
aZ:
	if cw == -1 {
		goto a0
	}
	cy = cx
a1:
	switch cy {
	default:
	case 1, 2, 3, 4:
		goto c
	case 5:
		goto d
	case 6:
		goto e
	}
	cz = m.Env.PyObject_HasAttrWithError(m, h, b9)
	a = m.M
	if cz != 0 {
		goto a2
	}
	cA = 6
a3:
	if cz == -1 {
		goto a4
	}
	cB = cA
a5:
	switch cB {
	default:
		D = h
	case 1, 2, 3, 4:
		goto c
	case 5:
		goto d
	case 6:
		goto e
	}
a6:
	ac = m.G1
	hY = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hY
	gr = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gs
	hZ = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h0
	gt = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gt
	bb = 0
a7:
	cM = b + 48 + bb
	aG = *(*int32)(unsafe.Add(a, uint32(cM)))
	gu = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(gu)+72))
	if cN == 0 {
		goto a8
	}
	gv = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, D, aG)
	a = m.M
	bc = gv
a9:
	if bc != 0 {
		ad = bc
		goto G
	}
	gx = m.G4
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_ExceptionMatches(m, gy)
	a = m.M
	if gz == 0 {
		goto ba
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	bd = 0
	cO = m.Env.PyModule_GetName(m, D)
	a = m.M
	if cO == bd {
		goto H
	}
	am = m.Env.PyUnicode_FromString(m, cO)
	a = m.M
	if am == 0 {
		goto H
	}
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[149])))
	aH = m.Env.PyUnicode_Concat(m, am, gB)
	a = m.M
	if aH == 0 {
		cP = am
		goto I
	}
	be = m.Env.PyUnicode_Concat(m, aH, aG)
	a = m.M
	if be != 0 {
		goto bb
	}
	aI = bd
	bf = aH
	bg = 0
	bh = am
J:
	Fn9947(m, bg)
	a = m.M
	Fn9947(m, bf)
	a = m.M
	Fn9947(m, bh)
	a = m.M
	if aI != 0 {
		ad = aI
		goto G
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	gD = m.G1
	gE = m.G3
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_Format(m, gF, gD+84550, b)
	a = m.M
	dJ = 0
bc:
	dK = dJ
	dL = 25
	dM = D
	dN = 0
bd:
	ah = 0
	o = dK
	A = dL
	w = dM
	B = ah
	p = ah
	q = ah
	r = ah
	s = ah
	C = dN
	t = ah
g:
	dO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dO {
		goto K
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dP
	if dP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
K:
	if o == 0 {
		goto o
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dQ {
		goto o
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dR
	if dR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if t == 0 {
		goto p
	}
	dS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dS {
		goto p
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dT
	if dT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	if s == 0 {
		goto q
	}
	dU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dU {
		goto q
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dV
	if dV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	if r == 0 {
		goto r
	}
	dW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dW {
		goto r
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dX
	if dX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	if q == 0 {
		goto s
	}
	dY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dY {
		goto s
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dZ
	if dZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	if p == 0 {
		goto t
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d0 {
		goto t
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d1
	if d1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	bm = 0
	if B == bm {
		as = bm
		at = A
		au = C
		goto u
	}
	aK = bm
	aL = A
	aM = B
	aN = C
be:
	d2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d2 {
		as = aK
		at = aL
		au = aN
		goto u
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d3
	if d3 != 0 {
		as = aK
		at = aL
		au = aN
		goto u
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	as = aK
	at = aL
	au = aN
u:
	if au == 0 {
		U = as
		V = at
		goto v
	}
	G = as
	H = at
	I = au
j:
	d4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d4 {
		U = G
		V = H
		goto v
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d5
	if d5 != 0 {
		U = G
		V = H
		goto v
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	U = G
	V = H
v:
	if U == 0 {
		d = K
		c = V
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d6 {
		d = K
		c = V
		goto a
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d7
	if d7 != 0 {
		d = K
		c = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	d = K
	c = V
a:
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[142])))
	if hs == 0 {
		goto bf
	}
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[143])))
	if d^1|base.B2i32(hu == 0) != 0 {
		goto h
	}
	hv = m.G1
	av = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[171])))
	if aw == 0 {
		goto k
	}
	hw = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[172])))
	if aO < 1 {
		goto L
	}
	d9 = aO + -1
	hx = *(*int32)(unsafe.Add(a, uint32(aw+d9<<3)+4))
	if hx < c {
		goto k
	}
	if aO == 1 {
		goto L
	}
	aP = 0
	bn = d9
bg:
	ax = int32(uint32(bn-aP)>>1) + aP
	bo = *(*int32)(unsafe.Add(a, uint32(aw+ax<<3)+4))
	if c < bo {
		bp = aP
		bq = ax
		goto bh
	}
	if c <= bo {
		br = ax
		goto bi
	}
	bp = ax + 1
	bq = bn
bh:
	if bp < bq {
		aP = bp
		bn = bq
		goto bg
	}
	ea = ax
	eb = bo
bj:
	br = ea + base.B2i32(eb < c)
bi:
	if aO <= br {
		goto k
	}
	ec = aw + br<<3
	hD = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	if hD != c {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ed {
		k = aQ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ed + 1
	k = aQ
b:
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[143])))
	eP = 0
	aa = m.Env.PyFrame_New(m, av, k, hS, eP)
	a = m.M
	if aa == eP {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = c
	hT = m.Env.PyTraceBack_Here(m, aa)
	a = m.M
bk:
	eQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eQ {
		goto M
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eR
	if eR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	if aa == 0 {
		goto h
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eS {
		goto h
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eT
	if eT != 0 {
		goto h
	}
	eU = aa
bl:
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
h:
	hU = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[142])))
	if aW == 0 {
		goto i
	}
	hV = m.G1
	*(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[142]))) = 0
	eV = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eV {
		goto i
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eW
	if eW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
i:
	hW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[142])))
	if hX != 0 {
		goto bm
	}
	eX = -1
bn:
	bE = eX
	goto E
an:
	e0 = m.G1
	e1 = m.G6
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	m.Env.PyErr_SetString(m, e2, e0+90141)
	a = m.M
	bE = -1
	goto E
n:
	d8 = 1
	d = d8
	c = d8
	goto a
N:
	G = 0
	H = 48
	I = j
	goto j
f:
	d = O
	c = 1
	goto a
as:
	O = 0
	goto f
l:
	d = K
	c = 25
	goto a
w:
	if aF != 0 {
		D = aF
		goto a6
	}
	d = K
	c = 25
	goto a
O:
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
	aF = cL
	goto w
m:
	a9 = 0
	ak = m.Env.PyFrozenDict_New(m, a9)
	a = m.M
	if ak == a9 {
		goto l
	}
	al = Fn9949(m, b+48)
	a = m.M
	if al == 0 {
		ab = a9
		goto x
	}
	ba = m.Env.PyImport_ImportModuleLevelObject(m, ca, gp, ak, al, int32(0))
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cG {
		ab = ba
		goto x
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cH
	if cH != 0 {
		ab = ba
		goto x
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	ab = ba
x:
	cI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cI {
		aF = ab
		goto w
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cJ
	if cJ != 0 {
		aF = ab
		goto w
	}
	cK = ak
	cL = ab
	goto O
av:
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq != 0 {
		goto l
	}
	goto m
c:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cE {
		goto m
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cF
	if cF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto m
d:
	cC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cC {
		goto l
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cD
	if cD != 0 {
		goto l
	}
	cK = h
	cL = 0
	goto O
aw:
	cc = 0
	goto ax
ay:
	cd = 5
	goto az
aA:
	cf = 0
	goto aB
aC:
	cg = 5
	goto aD
aE:
	ci = 0
	goto aF
aG:
	cj = 5
	goto aH
aI:
	cl = 0
	goto aJ
aK:
	cm = 5
	goto aL
aM:
	co = 0
	goto aN
aO:
	cp = 5
	goto aP
aQ:
	cr = 0
	goto aR
aS:
	cs = 5
	goto aT
aU:
	cu = 0
	goto aV
aW:
	cv = 5
	goto aX
aY:
	cx = 0
	goto aZ
a0:
	cy = 5
	goto a1
a2:
	cA = 0
	goto a3
a4:
	cB = 5
	goto a5
bo:
	cU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cU {
		goto P
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cV
	if cV != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[151])))
	i = Fn9950(m, gM)
	a = m.M
	if i != 0 {
		goto bp
	}
	d = K
	c = 38
	goto a
a8:
	gw = m.Env.PyObject_GetAttr(m, D, aG)
	a = m.M
	bc = gw
	goto a9
G:
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[143])))
	gJ = *(*int32)(unsafe.Add(a, uint32(cM)))
	gK = m.Env.PyDict_SetItem(m, gI, gJ, ad)
	a = m.M
	if gK < 0 {
		dJ = ad
		goto bc
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cR {
		goto Q
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cS
	if cS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
Q:
	cT = bb + 4
	if cT != 36 {
		bb = cT
		goto a7
	}
	goto bo
I:
	cQ = 0
	aI = bd
	bf = cQ
	bg = cQ
	bh = cP
	goto J
H:
	cP = 0
	goto I
bb:
	gC = m.Env.PyImport_GetModule(m, be)
	a = m.M
	aI = gC
	bf = aH
	bg = be
	bh = am
	goto J
bp:
	L = 0
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[152])))
	l = Fn9950(m, gO)
	a = m.M
	if l == 0 {
		R = 0
		o = R
		A = 39
		w = i
		B = R
		p = R
		q = R
		r = R
		s = R
		C = L
		t = R
		goto g
	}
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[153])))
	n = Fn9950(m, gQ)
	a = m.M
	if n == 0 {
		dK = l
		dL = 40
		dM = i
		dN = L
		goto bd
	}
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[154])))
	v = Fn9950(m, gS)
	a = m.M
	if v == 0 {
		an = 0
		o = l
		A = 41
		w = i
		B = an
		p = an
		q = an
		r = an
		s = an
		C = L
		t = n
		goto g
	}
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[155])))
	y = Fn9950(m, gU)
	a = m.M
	if y == 0 {
		aJ = 0
		o = l
		A = 42
		w = i
		B = aJ
		p = aJ
		q = aJ
		r = aJ
		s = v
		C = L
		t = n
		goto g
	}
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[156])))
	E = Fn9950(m, gW)
	a = m.M
	if E == 0 {
		bi = 0
		o = l
		A = 43
		w = i
		B = bi
		p = bi
		q = bi
		r = y
		s = v
		C = L
		t = n
		goto g
	}
	gX = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[165])))
	N = Fn9950(m, gY)
	a = m.M
	if N == 0 {
		cW = 0
		o = l
		A = 44
		w = i
		B = cW
		p = cW
		q = E
		r = y
		s = v
		C = L
		t = n
		goto g
	}
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[166])))
	S = Fn9950(m, g0)
	a = m.M
	if S == 0 {
		o = l
		A = 45
		w = i
		B = 0
		p = N
		q = E
		r = y
		s = v
		C = L
		t = n
		goto g
	}
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[168])))
	ae = Fn9950(m, g2)
	a = m.M
	if ae == 0 {
		o = l
		A = 46
		w = i
		B = S
		p = N
		q = E
		r = y
		s = v
		C = L
		t = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	j = m.Env.PyTuple_FromArray(m, b+48, int32(9))
	a = m.M
	if j == 0 {
		o = l
		A = 37
		w = i
		B = S
		p = N
		q = E
		r = y
		s = v
		C = ae
		t = n
		goto g
	}
	cX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cX {
		goto R
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cY
	if cY != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
R:
	cZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cZ {
		goto S
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c0
	if c0 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	c1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c1 {
		goto T
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c2
	if c2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
T:
	c3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c3 {
		goto U
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c4
	if c4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	c5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c5 {
		goto V
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c6
	if c6 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
V:
	c7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c7 {
		goto W
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c8
	if c8 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	c9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c9 {
		goto X
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = da
	if da != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
X:
	db = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < db {
		goto Y
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dc
	if dc != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Y:
	dd = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dd {
		goto Z
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = de
	if de != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
Z:
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ao + 1
	if ao == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	bj = 16
bq:
	T = *(*int32)(unsafe.Add(a, uint32(j+bj)))
	df = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < df {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = df + 1
br:
	dg = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[143])))
	g4 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[163])))
	g5 = m.Env.PyDict_SetItem(m, g3, g4, T)
	a = m.M
	if 0 <= g5 {
		goto bs
	}
	G = T
	H = 37
	I = j
	goto j
bt:
	dz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dz {
		goto aa
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dA
	if dA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aa:
	ar = m.G1
	h1 = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h4
	hk = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hk
	af = Fn9949(m, b+48)
	a = m.M
	if af != 0 {
		goto bu
	}
	d = 1
	c = 50
	goto a
bs:
	dh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dh {
		goto ab
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = di
	if di != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ab:
	dj = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[143])))
	bk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[160])))
	g7 = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, g6, bk, g7)
	a = m.M
	if ap == 0 {
		goto bv
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dk {
		z = ap
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dk + 1
	z = ap
ac:
	dn = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[143])))
	bl = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[163])))
	hc = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, hb, bl, hc)
	a = m.M
	if aq == 0 {
		goto bw
	}
	do = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < do {
		F = aq
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = do + 1
	F = aq
ad:
	hg = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[159])))
	hh = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(hh)+76))
	if ds == 0 {
		goto bx
	}
	hi = m.T0[ds].(func(*base.Module, int32, int32, int32) int32)(m, F, dr, z)
	a = m.M
	dt = hi
by:
	if 0 <= dt {
		goto bz
	}
	aK = z
	aL = 48
	aM = F
	aN = j
	goto be
bv:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto bA
	}
	g8 = m.G15
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = m.Env.PyErr_GivenExceptionMatches(m, dl, g9)
	a = m.M
	if ha == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bA:
	dm = Fn9951(m, bk)
	a = m.M
	if dm == 0 {
		goto N
	}
	z = dm
	goto ac
bw:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto ae
	}
	hd = m.G15
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = m.Env.PyErr_GivenExceptionMatches(m, dp, he)
	a = m.M
	if hf != 0 {
		goto bB
	}
	G = z
	H = 48
	I = j
	goto j
ae:
	dq = Fn9951(m, bl)
	a = m.M
	if dq != 0 {
		F = dq
		goto ad
	}
	G = z
	H = 48
	I = j
	goto j
bB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
bx:
	hj = m.Env.PyObject_SetAttr(m, F, dr, z)
	a = m.M
	dt = hj
	goto by
bz:
	du = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < du {
		goto af
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dv
	if dv != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
af:
	dw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dw {
		goto ag
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dx
	if dx != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ag:
	dy = bj + 4
	if dy != 52 {
		bj = dy
		goto bq
	}
	goto bt
bu:
	dB = 0
	dC = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[143])))
	hm = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[157])))
	hn = m.Env.PyDict_SetItem(m, hl, hm, af)
	a = m.M
	if !(dB <= hn) {
		G = dB
		H = 50
		I = af
		goto j
	}
	dD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dD {
		goto ah
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dE
	if dE != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ah:
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag == 0 {
		goto n
	}
	dF = 0
	dG = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[143])))
	hp = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[162])))
	hq = m.Env.PyDict_SetItem(m, ho, hp, ag)
	a = m.M
	if !(dF <= hq) {
		G = dF
		H = 1
		I = ag
		goto j
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dH {
		goto i
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dI
	if dI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(av)+88))
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(av)+88)) = bs
	if J == bs {
		goto bC
	}
	W = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ee {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ee + 1
bD:
	x = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if x == 0 {
		goto ai
	}
	ef = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ef {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ef + 1
ai:
	eg = m.G1
	bt = m.Env.PyCode_NewEmpty(m, eg+3608, eg+20157, c)
	a = m.M
	if bt != 0 {
		goto bE
	}
	eh = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eh {
		goto aj
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ei
	if ei != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aj:
	ej = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ej {
		goto ak
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ek
	if ek != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ak:
	if x == 0 {
		goto h
	}
	el = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < el {
		goto h
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = em
	if em == 0 {
		eU = x
		goto bl
	}
	goto h
L:
	hC = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ea = 0
	eb = hC
	goto bj
bf:
	hy = m.Env.PyErr_Occurred(m)
	a = m.M
	if hy != 0 {
		goto i
	}
	hz = m.G1
	hA = m.G3
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	m.Env.PyErr_SetString(m, hB, hz+20157)
	a = m.M
	goto i
z:
	aR = *(*int32)(unsafe.Add(a, uint32(av)+88))
	*(*int32)(unsafe.Add(a, uint32(av)+88)) = J
	if aR == 0 {
		goto A
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eq {
		goto A
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = er
	if er != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
A:
	if aj == 0 {
		goto B
	}
	es = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < es {
		goto B
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = et
	if et != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
B:
	if ai == 0 {
		goto C
	}
	eu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eu {
		goto C
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ev
	if ev != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
C:
	hG = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[171])))
	if X != 0 {
		goto bF
	}
	aS = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if aS == 0 {
		k = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aS))) = g
	ew = m.G1
	*(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[171]))) = aS
	*(*int64)(unsafe.Add(a, uint32(ew)+uint32(_consts[172]))) = 274877906945
	ex = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ex {
		k = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ex + 1
	k = g
	goto b
bC:
	en = 0
	eo = m.G1
	ep = m.Env.PyCode_NewEmpty(m, eo+3608, eo+20157, c)
	a = m.M
	if ep == en {
		goto h
	}
	ai = en
	g = ep
	aj = bs
	goto z
bE:
	hE = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if hE == x {
		ai = x
		g = bt
		aj = W
		goto z
	}
	hF = m.Env.PyException_SetTraceback(m, J, x)
	a = m.M
	ai = x
	g = bt
	aj = W
	goto z
bF:
	hH = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[172])))
	if P < 1 {
		goto al
	}
	ey = P + -1
	hI = *(*int32)(unsafe.Add(a, uint32(X+ey<<3)+4))
	if hI < c {
		Y = P
		goto D
	}
	if P == 1 {
		goto al
	}
	aT = 0
	bu = ey
bG:
	ay = int32(uint32(bu-aT)>>1) + aT
	bv = *(*int32)(unsafe.Add(a, uint32(X+ay<<3)+4))
	if c < bv {
		bw = aT
		bx = ay
		goto bH
	}
	if c <= bv {
		az = ay
		goto bI
	}
	bw = ay + 1
	bx = bu
bH:
	if bw < bx {
		aT = bw
		bu = bx
		goto bG
	}
	ez = ay
	eA = bv
bJ:
	az = ez + base.B2i32(eA < c)
bI:
	if P <= az {
		Y = az
		goto D
	}
	by = X + az<<3
	hK = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if hK != c {
		Y = az
		goto D
	}
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = g
	eB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eB {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eB + 1
bK:
	eC = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < eC {
		k = g
		goto b
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = eD
	if eD != 0 {
		k = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	k = g
	goto b
D:
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[173])))
	if P != hM {
		aU = X
		Q = P
		goto bL
	}
	eE = P + 64
	bA = m.Env.PyMem_Realloc(m, X, eE<<3)
	a = m.M
	if bA == 0 {
		k = g
		goto b
	}
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[173]))) = eE
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[171]))) = bA
	hN = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[172])))
	aU = bA
	Q = hN
bL:
	if Q <= Y {
		eM = Q
		goto bM
	}
	bC = (Q - Y) & 3
	if bC == 0 {
		bD = Q
		goto bN
	}
	aV = Q<<3 + aU + -8
	eF = bC
bO:
	h5 = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(aV+8))) = h5
	eG = eF + -1
	if eG != 0 {
		aV = aV + -8
		eF = eG
		goto bO
	}
	bD = Q - bC
bN:
	if 4294967292 < uint32(Y-Q) {
		goto bP
	}
	Z = bD<<3 + aU + -32
	eH = bD
bQ:
	eI = Z + 24
	h6 = *(*int64)(unsafe.Add(a, uint32(eI)))
	*(*int64)(unsafe.Add(a, uint32(Z+32))) = h6
	eJ = Z + 16
	h7 = *(*int64)(unsafe.Add(a, uint32(eJ)))
	eK = Z + 8
	h8 = *(*int64)(unsafe.Add(a, uint32(eK)))
	*(*int64)(unsafe.Add(a, uint32(eJ))) = h8
	*(*int64)(unsafe.Add(a, uint32(eI))) = h7
	h9 = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(eK))) = h9
	eL = eH + -4
	if Y < eL {
		Z = Z + -32
		eH = eL
		goto bQ
	}
bP:
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[172])))
	eM = hP
bM:
	hQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[172]))) = eM + 1
	eN = aU + Y<<3
	*(*int32)(unsafe.Add(a, uint32(eN))) = g
	*(*int32)(unsafe.Add(a, uint32(eN)+4)) = c
	eO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eO {
		k = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eO + 1
	k = g
	goto b
al:
	hJ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ez = 0
	eA = hJ
	goto bJ
bm:
	eX = 0
	goto bn
}
func Fn10160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gg, b, aq, gh, ar, a7, bT, a8, bU, a9, bV, ba, bW, gi, gj, bb int32
	var bX, bc, bd, be, bY, bZ, bf, bg, b0, gk, b1, b2, gl, gm, bh, b3 int32
	var bi, b4, gn, b5, gp, gq, b6, gr, as, b7, at, b8, gs, au, b9, av int32
	var ca, gt, cb, gu, cc, aw, cd, gv, ce, gw, cf, ax, cg, bj, ch, bk int32
	var gx, ci, cj, bl, D, E, gy, gz, gA, gB, ck, bm, ay, cl, cm, az int32
	var cn, bn, bo, bp, co, bq, cp, gC, aA, cq, cr, gD, aB, cs, ct, gE int32
	var aC, gF, cu, gG, br, O, P, Q, R, cv, j, bs, gH, cw, gI, cx int32
	var gJ, S, gK, cy, cz, gL, gM, gN, gO, n, gP, cA, cB, v, gQ, cC int32
	var cD, cE, c, gR, cF, cG, w, cH, cI, cJ, aD, gS, x, cK, gT, aE int32
	var bt, cL, cM, cN, cO, T, cP, cQ, F, bu, U, cR, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, V, gU, bv, y, gV, c1, bw, c2, bx, c3, gW int32
	var aF, e, f, gX, c4, gY, c5, gZ, g0, k, g1, g2, g3, g4, c6, c7 int32
	var g5, g6, by, c8, c9, g7, g8, da, db, dc, dd, de, g9, df, ha, dg int32
	var hb, hc, o, bz, bA, hd, dh, he, di, hf, hg, g, dj, dk, dl, dm int32
	var hh, bB, hi, W, dn, do, hj, hk, hl, dp, p, hm, hn, bC, bD, dq int32
	var dr, ds, dt, du, G, z, dv, ho, A, dw, d, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, hp, hq, hr, hs, ht, hu, hv, hw, X, dG, dH, dI int32
	var dJ, bE, hx, bF, dK, dL, Y, hy, hz, hA, aG, bG, dM, dN, dO, dP int32
	var Z, dQ, dR, dS, hB, aH, dT, dU, bH, dV, dW, dX, dY, dZ, d0, hC int32
	var bI, hD, aa, d1, d2, hE, hF, hG, d3, bJ, d4, t, hH, hI, aI, bK int32
	var d5, d6, d7, d8, B, ab, d9, ea, hJ, u, eb, ec, ed, ee, ef, eg int32
	var eh, ei, ej, ek, hK, el, h, hL, em, hM, hN, i, hO, hP, en, aJ int32
	var eo, hQ, ep, hR, hS, hT, bL, aK, eq, er, es, et, eu, H, ac, ev int32
	var aL, ew, ex, ey, ez, eA, eB, hU, eC, hV, eD, hW, hX, hY, eE, hZ int32
	var h0, h1, h2, I, eF, eG, eH, eI, eJ, bM, eK, eL, eM, eN, ad, ae int32
	var bN, af, ag, ah, ai, aj, eO, ak, al, eP, am, eQ, aM, eR, eS, eT int32
	var eU, eV, eW, eX, eY, eZ, bO, bP, C, an, e0, aN, e1, e2, e3, e4 int32
	var e5, aO, e6, e7, e8, J, K, L, N, h3, e9, h4, h5, h6, fa, h7 int32
	var h8, h9, ia, l, fb, fc, fd, fe, ib, ic, id, ie, ig, bQ, ff, fg int32
	var ih, bR, fh, fi, fj, fk, fl, fm, fn, fo, fp, aP, fq, fr, fs, ft int32
	var fu, fv, fw, fx, fy, fz, fA, aQ, fB, fC, fD, fE, fF, fG, q, aR int32
	var fH, fI, fJ, aS, fK, fL, aT, fM, fN, fO, r, s, fP, fQ, aU, fR int32
	var fS, aV, fT, fU, aW, fV, fW, aX, fX, fY, aY, fZ, f0, aZ, f1, f2 int32
	var ao, a0, ii, ij, ik, a1, f3, f4, a2, f5, f6, a3, f7, f8, a4, f9 int32
	var ga, a5, gb, gc, a6, gd, ge, gf, ap int32
	var bS, il, im, in int64
	_, _, _ = gK, gN, ik
	gg = m.G0
	b = gg - 144
	m.G0 = b
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bS
	aq = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gh
	il = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = il
	im = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = im
	in = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = in
	if l3 == 0 {
		goto Y
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar < 0 {
		goto g
	}
	if ar == 0 {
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
		goto ac
	case 4:
		goto aV
	default:
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 45041
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 24961
	gK = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aX
	}
	cy = S + 7248
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cy
	if l2 < 2 {
		goto aZ
	}
	cz = 4
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cz
	gL = m.G10
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_Format(m, gM, S+94797, b)
	a = m.M
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a2 == 0 {
		goto l
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < f5 {
		goto l
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = f6
	if f6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
l:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a3 == 0 {
		goto m
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < f7 {
		goto m
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = f8
	if f8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a4 == 0 {
		goto n
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < f9 {
		goto n
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ga
	if ga != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
n:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a5 == 0 {
		goto o
	}
	gb = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gb {
		goto o
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gc
	if gc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
o:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a6 == 0 {
		goto p
	}
	gd = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gd {
		goto p
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ge
	if ge != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
p:
	gf = m.G1
	Fn10076(m, gf+44883, 658, gf+4010)
	a = m.M
	ap = 0
i:
	m.G0 = b + 144
	return ap
g:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a1 == 0 {
		goto h
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < f3 {
		goto h
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = f4
	if f4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a0 + 45041
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a0 + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a0 + 24961
	ii = m.G10
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = m.Env.PyErr_Format(m, ij, a0+94797, b+32)
	a = m.M
	goto g
a1:
	ao = D + 2
	goto b
a2:
	ao = D + 3
	goto b
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	if n != 0 {
		goto a3
	}
	fJ = 0
a4:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aS == 0 {
		goto q
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fK {
		goto q
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fL
	if fL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
q:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aT == 0 {
		goto r
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fM {
		goto r
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fN
	if fN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
r:
	fO = m.G1
	Fn10076(m, fO+44883, 668, fO+4010)
	a = m.M
	r = 0
	s = fJ
c:
	if s == 0 {
		goto s
	}
	fP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fP {
		goto s
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fQ
	if fQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aU == 0 {
		goto t
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fR {
		goto t
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fS
	if fS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
t:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aV == 0 {
		goto u
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fT {
		goto u
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fU
	if fU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
u:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aW == 0 {
		goto v
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fV {
		goto v
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fW
	if fW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
v:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aX == 0 {
		goto w
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fX {
		goto w
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fY
	if fY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
w:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aY == 0 {
		goto x
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fZ {
		goto x
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = f0
	if f0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
x:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aZ == 0 {
		ap = r
		goto i
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < f1 {
		ap = r
		goto i
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = f2
	if f2 != 0 {
		ap = r
		goto i
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	ap = r
	goto i
a5:
	gO = m.Env.PyObject_GetAttr(m, j, cw)
	a = m.M
	n = gO
	goto ad
j:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+100))
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bs
	gH = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[178])))
	gI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if cx == bs {
		goto a5
	}
	gJ = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, j, cw)
	a = m.M
	n = gJ
	goto ad
Y:
	bm = 0
	switch l2 + -2 {
	case 0:
		bn = bm
		bo = bm
		goto ae
	case 1:
		cm = bm
		goto af
	case 2:
		goto a6
	default:
		goto aW
	}
Z:
	gi = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(gi)+87)))
	if gj&4 == 0 {
		goto a7
	}
	bb = l2 << 2
	bX = l1 + bb
	bc = b + 64 + bb
	bd = 0
a8:
	be = bd << 2
	bY = *(*int32)(unsafe.Add(a, uint32(l3+16+be)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if bZ == 0 {
		goto a9
	}
	bf = bc + 4
	bg = b + 96 + bb
	b0 = bZ
ba:
	gk = *(*int32)(unsafe.Add(a, uint32(b0)))
	if gk == bY {
		goto bb
	}
	b1 = 4
	b2 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if b2 != 0 {
		bf = bf + b1
		bg = bg + b1
		b0 = b2
		goto ba
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	gl = m.G1
	gm = Fn10123(m, bY, b+64, bc, b+140, gl+45041)
	a = m.M
	switch gm + 1 {
	case 0:
		goto g
	default:
	case 2:
		goto bc
	}
ag:
	b5 = bd + 1
	if b5 != ar {
		bd = b5
		goto a8
	}
bd:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b6 != 0 {
		at = b6
		goto be
	}
	gr = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[179])))
	b7 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < b7 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = b7 + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = as
	at = as
be:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if b8 != 0 {
		av = b8
		goto bg
	}
	gs = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[179])))
	b9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < b9 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = b9 + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
	av = au
bg:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ca != 0 {
		aw = ca
		goto bi
	}
	gt = m.G5
	cb = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < cb {
		goto bj
	}
	gu = m.G5
	*(*int32)(unsafe.Add(a, uint32(gu))) = cb + 1
bj:
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cc
	aw = cc
bi:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cd != 0 {
		ax = cd
		goto bk
	}
	gv = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < ce {
		goto bl
	}
	gw = m.G5
	*(*int32)(unsafe.Add(a, uint32(gw))) = ce + 1
bl:
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cf
	ax = cf
bk:
	if 1 < l2 {
		O = av
		P = ax
		Q = at
		R = aw
		goto j
	}
	cg = (2 - l2) & 3
	if cg == 0 {
		bl = l2
		goto bm
	}
	bj = l2
	ch = cg
	bk = b + 96 + l2<<2
bn:
	gx = *(*int32)(unsafe.Add(a, uint32(bk)))
	if gx == 0 {
		ao = bj
		goto b
	}
	ci = bj + 1
	cj = ch + -1
	if cj != 0 {
		bj = ci
		ch = cj
		bk = bk + 4
		goto bn
	}
	bl = ci
bm:
	if uint32(l2+1) < 3 {
		O = av
		P = ax
		Q = at
		R = aw
		goto j
	}
	D = bl
	E = b + 96 + bl<<2
bo:
	gy = *(*int32)(unsafe.Add(a, uint32(E)))
	if gy == 0 {
		ao = D
		goto b
	}
	gz = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if gz != 0 {
		goto bp
	}
	ao = D + 1
	goto b
aa:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bW = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bW {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bW + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ba
	goto Z
ab:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bV {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bV + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a9
	goto aa
ac:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bU {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bU + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a8
	goto ab
aV:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bT {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bT + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a7
	goto ac
a7:
	gp = m.G1
	gq = Fn10124(m, l3, b+64, b+96, l2, ar, gp+45041, 1)
	a = m.M
	if gq < 0 {
		goto g
	}
	goto bd
bc:
	bi = *(*int32)(unsafe.Add(a, uint32(bX+be)))
	b4 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < b4 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = b4 + 1
bu:
	gn = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b+96+gn<<2))) = bi
	goto ag
bb:
	bh = *(*int32)(unsafe.Add(a, uint32(bX+be)))
	b3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < b3 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = b3 + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	goto ag
bp:
	gA = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if gA == 0 {
		goto a1
	}
	gB = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if gB == 0 {
		goto a2
	}
	ck = D + 4
	if ck != 2 {
		D = ck
		E = E + 16
		goto bo
	}
	O = av
	P = ax
	Q = at
	R = aw
	goto j
ae:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	co = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < co {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = co + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cp {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cp + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bq
	if bo != 0 {
		cr = bo
		goto by
	}
	gC = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[179])))
	cq = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cq {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cq + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	cr = aA
by:
	if bn != 0 {
		ct = bn
		goto bA
	}
	gD = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[179])))
	cs = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cs {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cs + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	ct = aB
bA:
	gE = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(gE)))
	if aC < 1073741824 {
		goto bC
	}
	gF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gF
ah:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = br
	O = ct
	P = br
	Q = cr
	R = br
	goto j
af:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cn {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cn + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	bn = cm
	bo = az
	goto ae
a6:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cl {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cl + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	cm = ay
	goto af
bC:
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = aC + 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cu
	if aC == 1073741823 {
		goto ah
	}
	gG = m.G5
	*(*int32)(unsafe.Add(a, uint32(gG))) = aC + 2
	goto ah
aX:
	cy = S + 7675
	goto aY
aZ:
	cz = 2
	goto a0
a3:
	gP = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[180])))
	v = m.Env.X_PyType_Lookup(m, cA, cB)
	a = m.M
	if v == 0 {
		goto bF
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(gQ)+136))
	if cC != 0 {
		goto bG
	}
	cD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cD {
		c = v
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cD + 1
	c = v
ai:
	gR = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[181])))
	w = m.Env.X_PyType_Lookup(m, cF, cG)
	a = m.M
	if w == 0 {
		goto bH
	}
	cH = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+136))
	if cI != 0 {
		goto bI
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cJ {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cJ + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = w
	x = w
	cK = cH
bK:
	gT = m.G21
	if cK == gT {
		goto bL
	}
	T = x
	cP = b + 68
	cQ = -2147483648
	F = 0
bM:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	U = Fn10068(m, T, cP, cQ, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
	if F == bu {
		goto y
	}
	cR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cR {
		goto y
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cS
	if cS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
y:
	cT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cT {
		goto aj
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cU
	if cU != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aj:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cV
	if U == cV {
		goto z
	}
	cW = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cW {
		goto ak
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cX
	if cX != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	cY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cY {
		goto al
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cZ
	if cZ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
al:
	c0 = b + 64 | 4
	V = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(V)+92))
	bv = gU
bN:
	y = *(*int32)(unsafe.Add(a, uint32(bv)))
	if y == 0 {
		goto bO
	}
	gV = m.G5
	if y != gV {
		goto bP
	}
bO:
	c1 = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if c1 != 0 {
		bv = c1
		goto bN
	}
	bw = 0
	aF = bw
	e = bw
	f = bw
bQ:
	gX = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[182])))
	gY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(gY)+72))
	if c5 == 0 {
		goto bR
	}
	gZ = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, j, c4)
	a = m.M
	k = gZ
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k
	if k != 0 {
		goto bT
	}
	bO = 0
	bP = 669
am:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	C = bO
	an = 0
	e0 = bP
bU:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aN == 0 {
		goto A
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < e1 {
		goto A
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = e2
	if e2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
A:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e3
	if an == e3 {
		goto B
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e4 {
		goto B
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = e5
	if e5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
B:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aO == 0 {
		goto C
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < e6 {
		goto C
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = e7
	if e7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
C:
	e8 = m.G1
	Fn10076(m, e8+44883, e0, e8+4010)
	a = m.M
	Fn10131(m, V, b+140, b+132, b+136)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	N = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if N == 0 {
		goto D
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(h3)+64))
	if e9 != 0 {
		goto bV
	}
	h4 = m.Env.PyObject_Call(m, c, N, int32(0))
	a = m.M
	l = h4
an:
	fb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fb {
		goto ao
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fc
	if fc != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	fd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fd {
		goto ap
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fe
	if fe != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ap:
	if l == 0 {
		goto D
	}
	ib = m.G12
	if l == ib {
		goto aq
	}
	ic = m.G11
	if l == ic {
		goto aq
	}
	id = m.G5
	if l != id {
		goto bW
	}
aq:
	ie = m.G12
	bQ = base.B2i32(l == ie)
bX:
	ff = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ff {
		goto ar
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fg
	if fg != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ar:
	if bQ < 0 {
		goto D
	}
	if bQ != 0 {
		goto bY
	}
	ih = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn10132(m, ih, J, K, L)
	a = m.M
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bR
D:
	fA = *(*int32)(unsafe.Add(a, uint32(V)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = aF
	if aQ == 0 {
		goto E
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fB {
		goto E
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fC
	if fC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
E:
	if e == 0 {
		goto F
	}
	fD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fD {
		goto F
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fE
	if fE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	if f == 0 {
		q = C
		goto a
	}
	fF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fF {
		q = C
		goto a
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fG
	if fG != 0 {
		q = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = C
a:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aR == 0 {
		goto G
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fH {
		goto G
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fI
	if fI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
G:
	fJ = q
	goto a4
as:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aM == 0 {
		goto H
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eR {
		goto H
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eS
	if eS != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
H:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eT
	if ak == eT {
		goto I
	}
	eU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eU {
		goto I
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eV
	if eV != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
I:
	if am == 0 {
		goto J
	}
	eW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eW {
		goto J
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eX
	if eX != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
J:
	if al == 0 {
		goto K
	}
	eY = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eY {
		goto K
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eZ
	if eZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
K:
	C = eP
	an = eO
	e0 = eQ
	goto bU
d:
	eO = af
	ak = ag
	al = ah
	eP = 0
	am = ai
	eQ = aj
	goto as
e:
	bN = 0
	af = bN
	ag = bN
	ah = ad
	ai = bN
	aj = ae
	goto d
at:
	db = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < db {
		goto au
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dc
	if dc != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
au:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dd
	if da == dd {
		goto bZ
	}
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = de
	g9 = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[182])))
	ha = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(ha)+72))
	if dg == de {
		goto b0
	}
	hb = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, j, df)
	a = m.M
	o = hb
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o
	bz = 0
	bA = 670
	if o == bz {
		ad = bz
		ae = bA
		goto e
	}
	hd = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[183])))
	he = *(*int32)(unsafe.Add(a, uint32(o)+4))
	di = *(*int32)(unsafe.Add(a, uint32(he)+72))
	if di == 0 {
		goto b2
	}
	hf = m.T0[di].(func(*base.Module, int32, int32) int32)(m, o, dh)
	a = m.M
	g = hf
b3:
	if g == 0 {
		ad = bz
		ae = bA
		goto e
	}
	dj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dj {
		goto av
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dk
	if dk != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
av:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dl
	dm = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[184])))
	bB = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[185])))
	hi = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, hh, bB, hi)
	a = m.M
	if W == dl {
		goto b4
	}
	dn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dn {
		p = W
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = dn + 1
	p = W
aw:
	hm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hn = m.G21
	if hm == hn {
		goto b5
	}
	du = -2147483648
	G = p
	z = 0
	dv = b + 68
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	ho = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[186])))
	if A == 0 {
		dE = G
		dF = z
		goto b7
	}
	dw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dw {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dw + 1
b8:
	d = m.Env.PyObject_Vectorcall(m, G, dv, du, A)
	a = m.M
	if z == 0 {
		goto L
	}
	dx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dx {
		goto L
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dy
	if dy != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	dz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dz {
		goto ax
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dA
	if dA != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ax:
	dB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dB {
		goto ay
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dC
	if dC != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ay:
	if d != 0 {
		goto b9
	}
	dD = 0
	dE = dD
	dF = dD
b7:
	af = g
	ag = 0
	ah = dE
	ai = dF
	aj = 674
	goto d
az:
	q = 0
	goto a
bF:
	g7 = m.G4
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	m.Env.PyErr_SetObject(m, g8, cB)
	a = m.M
	goto az
bG:
	cE = m.T0[cC].(func(*base.Module, int32, int32, int32) int32)(m, v, n, cA)
	a = m.M
	if cE == 0 {
		goto az
	}
	c = cE
	goto ai
z:
	by = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c8 {
		q = by
		goto a
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c9
	if c9 != 0 {
		q = by
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = by
	goto a
bH:
	g5 = m.G4
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	m.Env.PyErr_SetObject(m, g6, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	goto z
bI:
	aD = m.T0[cI].(func(*base.Module, int32, int32, int32) int32)(m, w, n, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aD
	if aD == 0 {
		goto z
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	x = aD
	cK = gS
	goto bK
bL:
	aE = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cL {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cL + 1
ca:
	cM = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cM {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cM + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aE
	cN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cN {
		goto aA
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cO
	if cO != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aA:
	T = aE
	cP = b + 64
	cQ = 1
	F = bt
	goto bM
bP:
	c2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c2 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = c2 + 1
cc:
	bx = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < c3 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = c3 + 1
cd:
	gW = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	aF = y
	e = bx
	f = gW
	goto bQ
bR:
	g0 = m.Env.PyObject_GetAttr(m, j, c4)
	a = m.M
	k = g0
	goto bS
bT:
	g1 = m.G12
	if k == g1 {
		goto aB
	}
	g2 = m.G11
	if k == g2 {
		goto aB
	}
	g3 = m.G5
	if k != g3 {
		goto ce
	}
aB:
	g4 = m.G12
	da = base.B2i32(k == g4)
	goto at
ce:
	c6 = 0
	c7 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if c6 <= c7 {
		da = c7
		goto at
	}
	ad = c6
	ae = 669
	goto e
aC:
	eN = 0
	af = eK
	ag = eN
	ah = eL
	ai = eN
	aj = eM
	goto d
aD:
	eK = g
	eL = 0
	eM = 674
	goto aC
aE:
	bM = 0
	eO = bM
	ak = bM
	al = eJ
	eP = h
	am = bM
	eQ = 682
	goto as
M:
	ev = *(*int32)(unsafe.Add(a, uint32(V)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = aF
	if aL == 0 {
		goto N
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ew {
		goto N
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ex
	if ex != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
N:
	if e == 0 {
		goto O
	}
	ey = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ey {
		goto O
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ez
	if ez != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	if f == 0 {
		goto P
	}
	eA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eA {
		goto P
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eB
	if eB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	hU = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[187])))
	hV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(hV)+64))
	if eD != 0 {
		goto cf
	}
	hW = m.Env.PyObject_Call(m, c, eC, int32(0))
	a = m.M
	I = hW
aF:
	eF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eF {
		goto aG
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eG
	if eG != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aG:
	if I != 0 {
		goto cg
	}
	q = H
	goto a
aH:
	hH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hI = m.G21
	if hH == hI {
		goto ch
	}
	B = 0
	ab = t
	d9 = c0
	ea = -2147483644
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	hJ = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = u
	if u == 0 {
		ek = B
		goto cj
	}
	eb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eb {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = eb + 1
ck:
	ec = m.Env.PyObject_Vectorcall(m, ab, d9, ea, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ec
	if B == 0 {
		goto Q
	}
	ed = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ed {
		goto Q
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ee
	if ee != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Q:
	ef = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ef {
		goto aI
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eg
	if eg != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aI:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ei {
		goto aJ
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ej
	if ej != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if ec != 0 {
		goto cl
	}
	ek = eh
cj:
	eK = ek
	eL = 0
	eM = 679
	goto aC
cm:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d4
	H = d4
	ac = dZ
	goto M
bZ:
	d0 = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[184])))
	bI = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[189])))
	hD = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, hC, bI, hD)
	a = m.M
	if aa == 0 {
		goto cn
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d1 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = d1 + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aa
	t = aa
	goto aH
b0:
	hc = m.Env.PyObject_GetAttr(m, j, df)
	a = m.M
	o = hc
	goto b1
b2:
	hg = m.Env.PyObject_GetAttr(m, o, dh)
	a = m.M
	g = hg
	goto b3
b4:
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		goto cp
	}
	hj = m.G15
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = m.Env.PyErr_GivenExceptionMatches(m, do, hk)
	a = m.M
	if hl == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cp:
	dp = Fn10078(m, bB)
	a = m.M
	if dp == 0 {
		goto aD
	}
	p = dp
	goto aw
b5:
	bC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dq {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dq + 1
cq:
	dr = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dr {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dr + 1
cr:
	ds = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ds {
		goto aK
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dt
	if dt != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aK:
	du = 1
	G = bC
	z = bD
	dv = b + 64
	goto b6
b9:
	hp = m.G5
	if d != hp {
		goto cs
	}
	hq = m.G1
	hr = m.G10
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	m.Env.PyErr_SetString(m, hs, hq+55662)
	a = m.M
	ht = m.G5
	dG = ht
ct:
	dH = 0
	af = g
	ag = dG
	ah = dH
	ai = dH
	aj = 674
	goto d
f:
	hy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hz = m.G21
	if hy == hz {
		goto cu
	}
	hA = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Z = g
	dQ = -2147483645
	dR = hA
	dS = c0
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dR
	hB = m.Env.PyObject_VectorcallDict(m, Z, dS, dQ, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hB
	aH = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aH == 0 {
		goto R
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dT {
		goto R
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dU
	if dU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(b)+132))
	dV = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dV {
		goto aL
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = dW
	if dW != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	dX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dX {
		goto aM
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dY
	if dY != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aM:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if dZ != 0 {
		goto cm
	}
	bO = 0
	bP = 670
	goto am
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bE
	hx = m.G9
	bF = Fn10068(m, hx, b+68, -2147483647, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bF
	if bF != 0 {
		goto cx
	}
	af = g
	ag = d
	ah = bE
	ai = 0
	aj = bA
	goto d
cy:
	dI = *(*int32)(unsafe.Add(a, uint32(d)))
	if dI <= 1073741823 {
		goto cz
	}
	Y = X
	goto f
cs:
	hu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hv = m.G9
	if hu != hv {
		goto cw
	}
	hw = *(*int32)(unsafe.Add(a, uint32(d)))
	if hw == 1 {
		*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
		Y = d
		goto f
	}
	X = m.Env.PyDict_Copy(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = X
	if X != 0 {
		goto cy
	}
	dG = d
	goto ct
cz:
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dJ
	if dJ != 0 {
		Y = X
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Y = X
	goto f
cx:
	dK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dK {
		goto aN
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dL
	if dL != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aN:
	Y = bF
	goto f
cu:
	aG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aG
	bG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dM {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = dM + 1
cA:
	dN = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dN {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dN + 1
cB:
	dO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dO {
		goto aO
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dP
	if dP != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aO:
	Z = bG
	dQ = 4
	dR = aG
	dS = b + 64
	goto cv
cn:
	d2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d2 == 0 {
		goto aP
	}
	hE = m.G15
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_GivenExceptionMatches(m, d2, hF)
	a = m.M
	if hG != 0 {
		goto cC
	}
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d3
	ad = d3
	ae = 679
	goto e
aP:
	bJ = Fn10078(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bJ
	if bJ != 0 {
		t = bJ
		goto aH
	}
	ad = 0
	ae = 679
	goto e
cC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aP
ch:
	aI = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(t)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < d5 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = d5 + 1
cD:
	d6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d6 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = d6 + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aI
	d7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d7 {
		goto aQ
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d8
	if d8 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aQ:
	B = bK
	ab = aI
	d9 = b + 64
	ea = 5
	goto ci
cl:
	hK = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[190])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+140))
	hL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	em = *(*int32)(unsafe.Add(a, uint32(hL)+72))
	if em == 0 {
		goto cF
	}
	hM = m.T0[em].(func(*base.Module, int32, int32) int32)(m, j, el)
	a = m.M
	i = hM
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	if i != 0 {
		goto cH
	}
	bO = h
	bP = 682
	goto am
cF:
	hN = m.Env.PyObject_GetAttr(m, j, el)
	a = m.M
	i = hN
	goto cG
cH:
	hO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hP = m.G30
	if hO != hP {
		goto cI
	}
	en = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if en <= aJ {
		goto aR
	}
	if aJ <= en>>1 {
		goto aR
	}
	eo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eo {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eo + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aJ + 1
	hQ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(hQ+aJ<<2))) = h
k:
	es = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < es {
		goto aS
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = et
	if et != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	eu = *(*int32)(unsafe.Add(a, uint32(h)))
	if eu <= 1073741823 {
		goto cK
	}
	H = h
	ac = h
	goto M
cI:
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	bL = 0
	aK = m.Env.PyObject_VectorcallMethod(m, hT, b+64, int32(-2147483646), bL)
	a = m.M
	if aK == bL {
		eJ = bL
		goto aE
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eq {
		goto k
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = er
	if er != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto k
aR:
	ep = 0
	hR = m.Env.PyList_Append(m, i, h)
	a = m.M
	if ep <= hR {
		goto k
	}
	eJ = ep
	goto aE
cK:
	*(*int32)(unsafe.Add(a, uint32(h))) = eu + 1
	H = h
	ac = h
	goto M
cf:
	hX = m.G1
	hY = m.Env.Py_EnterRecursiveCall(m, hX+12646)
	a = m.M
	if hY != 0 {
		goto aT
	}
	eE = m.T0[eD].(func(*base.Module, int32, int32, int32) int32)(m, c, eC, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eE != 0 {
		I = eE
		goto aF
	}
	hZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hZ != 0 {
		goto aT
	}
	h0 = m.G1
	h1 = m.G14
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	m.Env.PyErr_SetString(m, h2, h0+45831)
	a = m.M
aT:
	I = 0
	goto aF
cg:
	eH = *(*int32)(unsafe.Add(a, uint32(I)))
	if !(eH <= 1073741823) {
		r = ac
		s = H
		goto c
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eI
	if eI != 0 {
		r = ac
		s = H
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	r = ac
	s = H
	goto c
bV:
	h5 = m.G1
	h6 = m.Env.Py_EnterRecursiveCall(m, h5+12646)
	a = m.M
	if h6 != 0 {
		goto aU
	}
	fa = m.T0[e9].(func(*base.Module, int32, int32, int32) int32)(m, c, N, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fa != 0 {
		l = fa
		goto an
	}
	h7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h7 != 0 {
		goto aU
	}
	h8 = m.G1
	h9 = m.G14
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	m.Env.PyErr_SetString(m, ia, h8+45831)
	a = m.M
aU:
	l = 0
	goto an
bW:
	ig = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	bQ = ig
	goto bX
bY:
	if J == 0 {
		goto S
	}
	fh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fh {
		goto S
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fi
	if fi != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
S:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fj
	if K == fj {
		goto T
	}
	fk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fk {
		goto T
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fl
	if fl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
T:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fm
	if L == fm {
		goto U
	}
	fn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fn {
		goto U
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fo
	if fo != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
U:
	fp = *(*int32)(unsafe.Add(a, uint32(V)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = aF
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fq
	if aP == fq {
		goto V
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fr {
		goto V
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fs
	if fs != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
V:
	if e == 0 {
		goto W
	}
	ft = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ft {
		goto W
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fu
	if fu != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	if f == 0 {
		goto X
	}
	fv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fv {
		goto X
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fw
	if fw != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	fx = m.G5
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	if !(fy <= 1073741823) {
		r = fx
		s = C
		goto c
	}
	fz = m.G5
	*(*int32)(unsafe.Add(a, uint32(fz))) = fy + 1
	r = fz
	s = C
	goto c
}
