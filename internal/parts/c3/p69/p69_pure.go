//go:build !arm64 && !amd64

package p69

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p68"
	"unsafe"
)

func Fn232(m *base.Module) {
	var a int32
	a = m.G1
	base.MemoryFill(m, 872304+a, int32(0), int32(113700))
	return
}
func Fn2991(m *base.Module, l0 int32) int32 {
	a := m.M
	var f8, d, f9, b4, ga, gb, gc, b5, b6, aW, bt, b7, b8, b9, ca, cb int32
	var cc, bu, gd, ge, gf, gg, bv, cd, bw, ce, gh, cf, bx, gi, cg, gj int32
	var ch, ci, cj, ck, cl, cm, cn, by, t, az, co, cp, bz, gk, gl, as int32
	var aX, ad, gm, gn, cq, cr, gp, cs, ct, bA, aA, gq, gr, bB, aY, bC int32
	var bD, aZ, a0, bE, a1, bF, bG, gs, cu, cv, a2, gt, a3, cw, cx, gu int32
	var cy, cz, gv, cA, a4, bH, bI, cB, cC, bJ, cD, cE, gw, gx, gy, cF int32
	var gz, cG, gA, cH, aB, cI, cJ, cK, cL, gB, gC, cM, gD, gE, gF, gG int32
	var bK, gH, gI, gJ, gK, bL, gL, gM, cN, gN, gO, gP, gQ, gR, gS, gT int32
	var cO, e, cP, a5, o, cQ, cR, cS, C, cT, bM, cU, gU, gV, Q, cV int32
	var gW, gX, cW, cX, gY, gZ, ae, g0, cY, cZ, g1, g2, g3, c0, c1, c2 int32
	var c3, c4, c5, c6, c7, g4, g5, at, f, c8, c9, da, db, bN, g, dc int32
	var dd, de, df, n, bO, dg, g6, g7, l, a6, a7, a8, a9, ba, dh, di int32
	var g8, g9, dj, dk, bP, bQ, D, E, dl, dm, ha, hb, hc, A, dn, do int32
	var hd, he, hf, dp, dq, hg, hh, hi, bR, dr, hj, hk, hl, bb, hm, hn int32
	var ho, hp, B, hq, hr, ds, dt, du, dv, dw, dx, hs, ht, hu, dy, hv int32
	var hw, dz, dA, dB, dC, hx, hy, V, hz, dD, dE, dF, dG, hA, hB, hC int32
	var dH, dI, dJ, dK, dL, dM, dN, dO, hD, hE, au, h, dP, dQ, dR, p int32
	var bS, dS, dT, aC, bT, F, bU, dU, hF, hG, R, dV, hH, hI, dW, dX int32
	var hJ, hK, af, hL, dY, dZ, hM, hN, hO, d0, d1, d2, d3, d4, d5, d6 int32
	var d7, hP, hQ, av, d8, d9, i, ea, eb, ec, q, ed, ee, ef, G, bc int32
	var bV, eg, hR, hS, S, eh, hT, hU, ei, ej, hV, hW, ag, ek, hX, el int32
	var em, hY, hZ, h0, en, eo, ep, eq, er, es, et, eu, h1, h2, aw, j int32
	var ev, ew, ex, bd, r, aD, ey, ez, bW, H, bX, eA, h3, h4, T, eB int32
	var h5, h6, eC, eD, h7, h8, ah, eE, h9, eF, eG, ia, ib, ic, eH, eI int32
	var eJ, eK, eL, eM, eN, eO, id, ie, ax, ig, ih, eP, eQ, k, eR, eS int32
	var eT, eU, eV, eW, eX, eY, s, eZ, e0, e1, I, bY, e2, ii, ij, U int32
	var e3, e4, ik, il, e5, e6, e7, im, in, ai, e8, io, e9, fa, ip, iq int32
	var ir, fb, fc, fd, fe, ff, fg, fh, fi, ay, fj, fk, is, it, iu, fl int32
	var fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, be, bf int32
	var bg, bh, fA, u, v, w, x, y, z, fB, fC, fD, fE, fF, fG, bi int32
	var fH, fI, J, K, L, N, O, P, fJ, W, aj, ak, al, am, an, ao int32
	var ap, fK, fL, bj, bk, bl, bm, bn, bo, bp, fM, fN, aE, aF, aG, aH int32
	var aI, aJ, X, Y, Z, aa, ab, ac, fO, fP, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, fQ, fR, aU, aq, ar, aV, fS, fT, fU, fV, bq, br int32
	var bZ, fW, fX, fY, iv, iw, ix, b0, b1, fZ, f0, f1, f2, b, c, iy int32
	var f3, iz, iA, b2, f4, bs, iB, f5, f6, iC, iD, iE, iF, iG, iH, f7 int32
	var b3 int32
	_, _, _, _, _, _, _, _, _ = gh, g0, hq, hr, hz, hL, hX, h9, io
	f8 = m.G0
	d = f8 - 256
	m.G0 = d
	f9 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[0])))
	if b4 == 0 {
		goto az
	}
	if b4 != l0 {
		goto aA
	}
	b3 = 0
p:
	m.G0 = d + 256
	return b3
az:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b5 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b5 + 1
aB:
	b6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[0]))) = l0
	aW = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[1]))) = aW
	bt = 0
	if aW != 0 {
		goto aC
	}
	b = bt
	c = 1
a:
	iy = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[0])))
	if f3 == 0 {
		goto aD
	}
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[1])))
	if b^1|base.B2i32(iA == 0) != 0 {
		bs = f3
		goto aE
	}
	b2 = m.G1
	Fn3003(m, b2+15740, c, b2+1375)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[0])))
	if f4 == 0 {
		goto d
	}
	bs = f4
aE:
	iB = m.G1
	*(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[0]))) = 0
	f5 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < f5 {
		goto d
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = f6
	if f6 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
d:
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[0])))
	if iH != 0 {
		goto aF
	}
	f7 = -1
aG:
	b3 = f7
	goto p
aA:
	ga = m.G1
	gb = m.G6
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	m.Env.PyErr_SetString(m, gc, ga+100251)
	a = m.M
	b3 = -1
	goto p
aC:
	b7 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < b7 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = b7 + 1
aH:
	b8 = m.G1
	b9 = m.Env.PyImport_AddModuleRef(m, b8+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[2]))) = b9
	if b9 == 0 {
		b = bt
		c = 1
		goto a
	}
	ca = m.G1
	cb = m.Env.PyImport_AddModuleRef(m, ca+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[3]))) = cb
	if cb == 0 {
		b = bt
		c = 1
		goto a
	}
	cc = 0
	bu = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[0])))
	ge = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[2])))
	gf = m.Env.PyObject_SetAttrString(m, gd, bu+84169, ge)
	a = m.M
	if !(cc <= gf) {
		b = cc
		c = 1
		goto a
	}
	gg = m.G7
	bv = *(*int32)(unsafe.Add(a, uint32(gg)))
	if bv&-65536 == 51314688 {
		goto aI
	}
	cd = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(bv) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(bv)>>(uint(cd)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	bw = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bw + 15745
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bw + 46433
	ce = d + 48
	gh = m.Env.PyOS_snprintf(m, ce, int32(200), bw+68343, d+cd)
	a = m.M
	cf = 1
	bx = 0
	gi = m.Env.PyErr_WarnEx(m, bx, ce, cf)
	a = m.M
	if gi < bx {
		b = bx
		c = cf
		goto a
	}
aI:
	cg = 0
	gj = m.G1
	ch = m.Env.PyTuple_New(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[4]))) = ch
	if ch == 0 {
		b = cg
		c = 1
		goto a
	}
	ci = 0
	cj = m.G1
	ck = m.Env.PyBytes_FromStringAndSize(m, cj+104833, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[5]))) = ck
	if ck == 0 {
		b = ci
		c = 1
		goto a
	}
	cl = 0
	cm = m.G1
	cn = m.Env.PyUnicode_FromStringAndSize(m, cm+104833, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[6]))) = cn
	if cn == 0 {
		b = cl
		c = 1
		goto a
	}
	by = 0
	t = m.Env.PyBytes_FromStringAndSize(m, by, int32(972))
	a = m.M
	if t == by {
		b = by
		c = 1
		goto a
	}
	az = t + 16
	co = 0
	cp = co
	bz = co
aJ:
	gk = m.G1
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(gk+293760+bz))))
	as = cp
	aX = gl | 65280
	ad = bz + 1
aK:
	if aX&1 == 0 {
		goto aL
	}
	gm = m.G1
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(gm+293760+ad))))
	*(*uint8)(unsafe.Add(a, uint32(az+as))) = uint8(gn)
	cq = 1
	aZ = as + cq
	a0 = ad + cq
aM:
	if 972 <= uint32(aZ) {
		goto aN
	}
	if aX&512 == 0 {
		cp = aZ
		bz = a0
		goto aJ
	}
	as = aZ
	aX = int32(uint32(aX) >> 1)
	ad = a0
	goto aK
aN:
	if a0 != 621 {
		goto aO
	}
	bE = 0
	a1 = bE
	bF = bE
	bG = bE
aP:
	gs = m.G1
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(gs+293584+a1))))
	cv = 0
	a2 = m.Env.PyUnicode_DecodeUTF8(m, az+bF, cu, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = a2
	if a2 == cv {
		a3 = a2
		goto q
	}
	if uint32(bG) < 8 {
		a3 = a2
		goto q
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(d)+48))
	a3 = gt
q:
	if a3 != 0 {
		goto aQ
	}
	cw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cw {
		goto r
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cx
	if cx != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	b = 0
	c = 1
	goto a
aL:
	cr = ad + 2
	gp = m.G1
	cs = gp + 293760 + ad
	ct = int32(*(*int8)(unsafe.Add(a, uint32(cs))))
	bA = ct & 255
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(cs+1))))
	if ct <= -1 {
		goto aR
	}
	bB = cr
	aY = aA
	bC = bA
s:
	bD = aY + 3
	if bD == 0 {
		goto aS
	}
	base.MemoryCopy(m, az+as, az+(as-(bC+aY))+-3, bD)
aS:
	aZ = bD + as
	a0 = bB
	goto aM
aR:
	if !(base.I32_extend8_s(aA) < 0) {
		bB = cr
		aY = aA & 31
		bC = aA<<2&384 + bA
		goto s
	}
	gq = m.G1
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(gq+293760+ad+2))))
	bB = ad + 3
	aY = gr
	bC = aA<<7&16256 + bA
	goto s
t:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	b = f1
	c = f2
	goto a
aO:
	iv = m.G1
	iw = m.G6
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	m.Env.PyErr_SetString(m, ix, iv+67512)
	a = m.M
	b0 = 1
	b1 = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fZ {
		b = b1
		c = b0
		goto a
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f0
	if f0 != 0 {
		b = b1
		c = b0
		goto a
	}
	f1 = b1
	f2 = b0
	goto t
aT:
	gv = m.G1
	cA = m.Env.PyBytes_FromStringAndSize(m, az+cy, int32(29))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[7]))) = cA
	a4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if cA != 0 {
		goto aU
	}
	bH = 1
	bI = 0
	if 1073741823 < a4 {
		b = bI
		c = bH
		goto a
	}
	cB = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cB
	if cB == 0 {
		f1 = bI
		f2 = bH
		goto t
	}
	b = bI
	c = bH
	goto a
aQ:
	gu = m.G1
	*(*int32)(unsafe.Add(a, uint32(gu+901092+a1+88))) = a3
	cy = bF + cu
	cz = bG + 1
	if cz != 44 {
		a1 = a1 + 4
		bF = cy
		bG = cz
		goto aP
	}
	goto aT
aU:
	if 1073741823 < a4 {
		goto u
	}
	cC = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cC
	if cC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	bJ = 88
aV:
	cD = 1
	cE = 0
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw+901092+bJ)))
	gy = m.Env.PyObject_Hash(m, gx)
	a = m.M
	if gy == -1 {
		b = cE
		c = cD
		goto a
	}
	cF = bJ + 4
	if cF != 268 {
		bJ = cF
		goto aV
	}
	gz = m.G1
	cG = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[8]))) = cG
	if cG == 0 {
		b = cE
		c = cD
		goto a
	}
	gA = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = gA
	cH = 1
	aB = m.Env.PyTuple_Pack(m, cH, d)
	a = m.M
	if aB == 0 {
		goto aW
	}
	cI = m.G1
	cJ = Fn2992(m, 0, cI+723088, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[9]))) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cK {
		cM = cJ
		goto aX
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cL
	if cL != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aY:
	gB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[9])))
	cM = gC
aX:
	if cM != 0 {
		goto aZ
	}
aW:
	gD = m.Env.PyErr_Occurred(m)
	a = m.M
	if gD != 0 {
		b = cH
		c = 1
		goto a
	}
aZ:
	gE = m.Env.PyErr_Occurred(m)
	a = m.M
	if gE != 0 {
		goto e
	}
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[10])))
	if gG == 0 {
		goto a0
	}
	bK = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[0])))
	gI = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[11])))
	gJ = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[12])))
	gK = m.Env.PyObject_SetAttr(m, gH, gI, gJ)
	a = m.M
	if gK < 0 {
		goto e
	}
a0:
	bL = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bL == 0 {
		goto e
	}
	gL = m.G1
	gM = m.Env.PyDict_GetItemString(m, bL, gL+15745)
	a = m.M
	if gM != 0 {
		goto a1
	}
	cN = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[0])))
	gO = m.Env.PyDict_SetItemString(m, bL, cN+15745, gN)
	a = m.M
	if gO < 0 {
		goto e
	}
a1:
	gP = Fn2993(m)
	a = m.M
	if gP < 0 {
		goto e
	}
	gQ = Fn2994(m)
	a = m.M
	if gQ < 0 {
		goto e
	}
	gR = Fn2995(m)
	a = m.M
	if gR < 0 {
		goto e
	}
	gS = m.G22
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gT
	cO = 1
	e = m.Env.PyTuple_FromArray(m, d+48, cO)
	a = m.M
	if e != 0 {
		goto a2
	}
	b = cO
	c = 1
	goto a
e:
	fY = 1
	b = fY
	c = fY
	goto a
a2:
	cP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cP {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cP + 1
a3:
	a5 = 1
	o = Fn2996(m, e)
	a = m.M
	if o != 0 {
		goto a4
	}
	be = e
	bf = 0
	bg = a5
	bh = e
i:
	fA = 0
	J = be
	K = bf
	L = bg
	N = fA
	O = bh
	P = fA
c:
	fJ = 0
	W = J
	aj = K
	ak = L
	al = N
	am = fJ
	an = O
	ao = P
	ap = fJ
f:
	fK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fK {
		goto v
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fL
	if fL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
v:
	if an == 0 {
		aE = aj
		aF = ak
		aG = al
		aH = am
		aI = ao
		aJ = ap
		goto j
	}
	bj = aj
	bk = ak
	bl = al
	bm = am
	bn = an
	bo = ao
	bp = ap
a5:
	fM = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fM {
		aE = bj
		aF = bk
		aG = bl
		aH = bm
		aI = bo
		aJ = bp
		goto j
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fN
	if fN != 0 {
		aE = bj
		aF = bk
		aG = bl
		aH = bm
		aI = bo
		aJ = bp
		goto j
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	aE = bj
	aF = bk
	aG = bl
	aH = bm
	aI = bo
	aJ = bp
j:
	if aE == 0 {
		aK = aF
		aL = aG
		aM = aH
		aN = aI
		aO = aJ
		goto k
	}
	X = aE
	Y = aF
	Z = aG
	aa = aH
	ab = aI
	ac = aJ
g:
	fO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fO {
		aK = Y
		aL = Z
		aM = aa
		aN = ab
		aO = ac
		goto k
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fP
	if fP != 0 {
		aK = Y
		aL = Z
		aM = aa
		aN = ab
		aO = ac
		goto k
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	aK = Y
	aL = Z
	aM = aa
	aN = ab
	aO = ac
k:
	if aL == 0 {
		aU = aK
		aq = aM
		ar = aN
		aV = aO
		goto l
	}
	aP = aK
	aQ = aL
	aR = aM
	aS = aN
	aT = aO
w:
	fQ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fQ {
		aU = aP
		aq = aR
		ar = aS
		aV = aT
		goto l
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fR
	if fR != 0 {
		aU = aP
		aq = aR
		ar = aS
		aV = aT
		goto l
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	aU = aP
	aq = aR
	ar = aS
	aV = aT
l:
	if ar == 0 {
		goto m
	}
	fS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fS {
		goto m
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fT
	if fT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
m:
	if aq == 0 {
		goto n
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fU {
		goto n
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fV
	if fV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
n:
	if aV != 0 {
		bq = aU
		br = aV
		goto x
	}
	b = 1
	c = aU
	goto a
x:
	bZ = 1
	fW = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fW {
		b = bZ
		c = bq
		goto a
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fX
	if fX != 0 {
		b = bZ
		c = bq
		goto a
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	b = bZ
	c = bq
	goto a
y:
	W = l
	aj = n
	ak = 10
	al = g
	am = fH
	an = D
	ao = fI
	ap = 0
	goto f
z:
	fH = dl
	fI = E
	goto y
h:
	W = l
	aj = n
	ak = 10
	al = g
	am = A
	an = D
	ao = E
	ap = bi
	goto f
A:
	J = fC
	K = fD
	L = fE
	N = fF
	O = fG
	P = 0
	goto c
b:
	fB = 0
	W = u
	aj = v
	ak = w
	al = x
	am = fB
	an = y
	ao = fB
	ap = z
	goto f
a4:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cQ {
		goto B
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cR
	if cR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	cS = 0
	C = Fn2997(m, o)
	a = m.M
	if C == 0 {
		cT = 0
		J = e
		K = o
		L = a5
		N = cT
		O = cT
		P = cS
		goto c
	}
	bM = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[13])))
	gU = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[14])))
	gV = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[15])))
	Q = Fn2998(m, C, o, cU, cU, gU, gV)
	a = m.M
	if Q == 0 {
		J = e
		K = o
		L = a5
		N = 0
		O = C
		P = cS
		goto c
	}
	if o == e {
		goto a6
	}
	cV = 0
	gW = m.G1
	gX = m.Env.PyDict_SetItemString(m, Q, gW+84701, e)
	a = m.M
	if gX < cV {
		J = e
		K = o
		L = a5
		N = Q
		O = C
		P = cV
		goto c
	}
a6:
	cW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cW {
		goto C
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cX
	if cX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[13])))
	ae = Fn2999(m, C, gZ, o, Q)
	a = m.M
	if ae != 0 {
		goto a7
	}
	a6 = o
	a7 = 1
	a8 = Q
	a9 = C
	ba = 0
o:
	dh = 0
	bj = a6
	bk = a7
	bl = a8
	bm = dh
	bn = a9
	bo = ba
	bp = dh
	goto a5
D:
	fz = 0
	u = fv
	v = fz
	w = fw
	x = fx
	y = fz
	z = fy
	goto b
E:
	fu = 0
	aP = fr
	aQ = fs
	aR = fu
	aS = fu
	aT = ft
	goto w
a8:
	fp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fp {
		goto d
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fq
	if fq != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto d
F:
	fo = 0
	aP = fl
	aQ = fm
	aR = fo
	aS = fn
	aT = fo
	goto w
a9:
	eW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eW {
		goto G
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eX
	if eX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
G:
	eY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eY {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = eY + 1
ba:
	s = Fn2996(m, k)
	a = m.M
	if s != 0 {
		goto bb
	}
	eZ = 0
	X = k
	Y = eQ
	Z = eZ
	aa = eP
	ab = eZ
	ac = k
	goto g
H:
	eV = 0
	X = eR
	Y = eS
	Z = eV
	aa = eT
	ab = eV
	ac = eU
	goto g
bc:
	if g == f {
		goto I
	}
	di = 0
	g8 = m.G1
	g9 = m.Env.PyDict_SetItemString(m, l, g8+84701, f)
	a = m.M
	if di <= g9 {
		goto I
	}
	J = l
	K = n
	L = 5
	N = g
	O = f
	P = di
	goto c
a7:
	g0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	cY = 0
	cZ = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[1])))
	g2 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[13])))
	g3 = m.Env.PyDict_SetItem(m, g1, g2, ae)
	a = m.M
	if !(cY <= g3) {
		J = ae
		K = o
		L = 1
		N = Q
		O = C
		P = cY
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c0 {
		goto J
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c1
	if c1 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
J:
	c2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c2 {
		goto K
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c3
	if c3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
K:
	c4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c4 {
		goto L
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c5
	if c5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	c6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c6 {
		goto M
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c7
	if c7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	g4 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[13])))
	at = Fn3000(m, g5)
	a = m.M
	if at == 0 {
		b = 1
		c = 5
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = at
	f = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if f == 0 {
		c8 = 0
		eR = at
		eS = 5
		eT = c8
		eU = c8
		goto H
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c9 {
		goto N
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = da
	if da != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
N:
	db = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < db {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = db + 1
bd:
	bN = 5
	g = Fn2996(m, f)
	a = m.M
	if g == 0 {
		dc = 0
		a6 = f
		a7 = bN
		a8 = dc
		a9 = f
		ba = dc
		goto o
	}
	dd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dd {
		goto O
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = de
	if de != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	df = 0
	n = Fn2997(m, g)
	a = m.M
	if n == 0 {
		a6 = 0
		a7 = bN
		a8 = g
		a9 = f
		ba = df
		goto o
	}
	bO = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[16])))
	g6 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[14])))
	g7 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[17])))
	l = Fn2998(m, n, g, dg, dg, g6, g7)
	a = m.M
	if l != 0 {
		goto bc
	}
	a6 = n
	a7 = bN
	a8 = g
	a9 = f
	ba = df
	goto o
I:
	dj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dj {
		goto P
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dk
	if dk != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	bP = 5
	bQ = 0
	D = m.Env.PyList_New(m, bQ)
	a = m.M
	if D == 0 {
		J = l
		K = n
		L = bP
		N = g
		O = 0
		P = bQ
		goto c
	}
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		fH = 0
		fI = bQ
		goto y
	}
	dl = 0
	dm = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[18])))
	hb = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[8])))
	hc = m.Env.PyDict_SetItem(m, E, ha, hb)
	a = m.M
	if hc < dl {
		goto z
	}
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		goto z
	}
	dn = 0
	do = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[19])))
	he = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[20])))
	hf = m.Env.PyDict_SetItem(m, A, hd, he)
	a = m.M
	if hf < dn {
		bi = dn
		goto h
	}
	dp = 0
	dq = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[18])))
	hh = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[21])))
	hi = m.Env.PyDict_SetItem(m, A, hg, hh)
	a = m.M
	if hi < dp {
		bi = dp
		goto h
	}
	bR = 0
	dr = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[22])))
	hk = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[23])))
	hl = m.Env.PyDict_SetItem(m, A, hj, hk)
	a = m.M
	if hl < bR {
		bi = bR
		goto h
	}
	bb = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[24])))
	hn = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[14])))
	ho = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[1])))
	hp = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[25])))
	B = Fn3001(m, hm, hn, ho, hp)
	a = m.M
	if B == 0 {
		bi = bR
		goto h
	}
	hq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	hr = m.Env.PyList_Append(m, D, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+68)) = E
	ds = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ds {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ds + 1
be:
	*(*int32)(unsafe.Add(a, uint32(B)+76)) = A
	dt = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dt {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dt + 1
bf:
	du = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < du {
		goto Q
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dv
	if dv != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	dw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dw {
		goto R
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dx
	if dx != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
R:
	hs = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ht = m.G11
	hu = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[26])))
	if hs != ht {
		goto bg
	}
	hv = m.Env.PyDict_SetItem(m, l, dy, B)
	a = m.M
	dz = hv
bh:
	dA = 0
	if dA <= dz {
		goto bi
	}
	W = l
	aj = n
	ak = 10
	al = g
	am = 0
	an = D
	ao = dA
	ap = B
	goto f
bg:
	hw = m.Env.PyObject_SetItem(m, l, dy, B)
	a = m.M
	dz = hw
	goto bh
bi:
	dB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dB {
		goto S
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dC
	if dC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
S:
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[16])))
	V = Fn2999(m, n, hy, g, l)
	a = m.M
	if V == 0 {
		fC = l
		fD = n
		fE = bP
		fF = g
		fG = D
		goto A
	}
	hz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	Fn3002(m, D, V)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dD {
		goto T
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dE
	if dE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
T:
	dF = 0
	dG = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[1])))
	hB = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[16])))
	hC = m.Env.PyDict_SetItem(m, hA, hB, V)
	a = m.M
	if hC < dF {
		u = l
		v = n
		w = bP
		x = g
		y = dF
		z = V
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dH {
		goto U
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dI
	if dI != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
U:
	dJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dJ {
		goto V
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dK
	if dK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	dL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dL {
		goto W
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dM
	if dM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	dN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dN {
		goto X
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dO
	if dO != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
X:
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[16])))
	au = Fn3000(m, hE)
	a = m.M
	if au == 0 {
		b = 1
		c = 15
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = au
	h = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if h == 0 {
		fl = 15
		fm = au
		fn = 0
		goto F
	}
	dP = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dP {
		goto Y
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dQ
	if dQ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
Y:
	dR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dR {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dR + 1
bj:
	p = Fn2996(m, h)
	a = m.M
	if p == 0 {
		bS = 0
		X = h
		Y = 15
		Z = h
		aa = bS
		ab = bS
		ac = bS
		goto g
	}
	dS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dS {
		goto Z
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dT
	if dT != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	aC = 15
	bT = 0
	F = Fn2997(m, p)
	a = m.M
	if F == bT {
		be = p
		bf = h
		bg = aC
		bh = bT
		goto i
	}
	bU = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[27])))
	hF = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[14])))
	hG = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[28])))
	R = Fn2998(m, F, p, dU, dU, hF, hG)
	a = m.M
	if R == 0 {
		fC = p
		fD = h
		fE = aC
		fF = F
		fG = bT
		goto A
	}
	if p == h {
		goto bk
	}
	dV = 0
	hH = m.G1
	hI = m.Env.PyDict_SetItemString(m, R, hH+84701, h)
	a = m.M
	if hI < dV {
		u = p
		v = h
		w = aC
		x = F
		y = dV
		z = R
		goto b
	}
bk:
	dW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dW {
		goto aa
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dX
	if dX != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aa:
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[27])))
	af = Fn2999(m, F, hK, p, R)
	a = m.M
	if af == 0 {
		fv = p
		fw = aC
		fx = F
		fy = R
		goto D
	}
	hL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	dY = 0
	dZ = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[1])))
	hN = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[27])))
	hO = m.Env.PyDict_SetItem(m, hM, hN, af)
	a = m.M
	if hO < dY {
		u = p
		v = af
		w = aC
		x = F
		y = dY
		z = R
		goto b
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < d0 {
		goto ab
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = d1
	if d1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ab:
	d2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d2 {
		goto ac
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d3
	if d3 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ac:
	d4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d4 {
		goto ad
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d5
	if d5 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ad:
	d6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d6 {
		goto ae
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d7
	if d7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ae:
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[16])))
	av = Fn3000(m, hQ)
	a = m.M
	if av == 0 {
		b = 1
		c = 21
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = av
	d8 = 21
	d9 = 0
	i = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if i == 0 {
		be = av
		bf = 0
		bg = d8
		bh = d9
		goto i
	}
	ea = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ea {
		goto af
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eb
	if eb != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
af:
	ec = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ec {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ec + 1
bl:
	q = Fn2996(m, i)
	a = m.M
	if q == 0 {
		ed = 0
		J = i
		K = ed
		L = d8
		N = i
		O = d9
		P = ed
		goto c
	}
	ee = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ee {
		goto ag
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ef
	if ef != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	G = Fn2997(m, q)
	a = m.M
	if G == 0 {
		fr = 21
		fs = i
		ft = q
		goto E
	}
	bc = 21
	bV = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[29])))
	hR = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[14])))
	hS = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[30])))
	S = Fn2998(m, G, q, eg, eg, hR, hS)
	a = m.M
	if S == 0 {
		fv = G
		fw = bc
		fx = i
		fy = q
		goto D
	}
	if q == i {
		goto bm
	}
	eh = 0
	hT = m.G1
	hU = m.Env.PyDict_SetItemString(m, S, hT+84701, i)
	a = m.M
	if hU < eh {
		u = G
		v = S
		w = bc
		x = i
		y = eh
		z = q
		goto b
	}
bm:
	ei = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ei {
		goto ah
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ej
	if ej != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ah:
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[29])))
	ag = Fn2999(m, G, hW, q, S)
	a = m.M
	if ag == 0 {
		ek = 0
		u = G
		v = S
		w = bc
		x = ek
		y = ek
		z = q
		goto b
	}
	hX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	el = 0
	em = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[1])))
	hZ = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[29])))
	h0 = m.Env.PyDict_SetItem(m, hY, hZ, ag)
	a = m.M
	if h0 < el {
		u = G
		v = S
		w = bc
		x = ag
		y = el
		z = q
		goto b
	}
	en = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < en {
		goto ai
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eo
	if eo != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ai:
	ep = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ep {
		goto aj
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eq
	if eq != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aj:
	er = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < er {
		goto ak
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = es
	if es != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ak:
	et = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < et {
		goto al
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eu
	if eu != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
al:
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[16])))
	aw = Fn3000(m, h2)
	a = m.M
	if aw == 0 {
		b = 1
		c = 27
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aw
	j = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if j == 0 {
		bq = 27
		br = aw
		goto x
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ev {
		goto am
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ew
	if ew != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
am:
	ex = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ex {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ex + 1
bn:
	bd = 27
	r = Fn2996(m, j)
	a = m.M
	if r == 0 {
		aD = 0
		W = j
		aj = aD
		ak = bd
		al = aD
		am = aD
		an = aD
		ao = aD
		ap = j
		goto f
	}
	ey = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ey {
		goto an
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ez
	if ez != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
an:
	bW = 0
	H = Fn2997(m, r)
	a = m.M
	if H == bW {
		be = j
		bf = r
		bg = bd
		bh = bW
		goto i
	}
	bX = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[31])))
	h3 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[14])))
	h4 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[32])))
	T = Fn2998(m, H, r, eA, eA, h3, h4)
	a = m.M
	if T == 0 {
		u = j
		v = r
		w = bd
		x = 0
		y = bW
		z = H
		goto b
	}
	if r == j {
		goto bo
	}
	eB = 0
	h5 = m.G1
	h6 = m.Env.PyDict_SetItemString(m, T, h5+84701, j)
	a = m.M
	if h6 < eB {
		u = j
		v = r
		w = bd
		x = T
		y = eB
		z = H
		goto b
	}
bo:
	eC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eC {
		goto ao
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eD
	if eD != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ao:
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[31])))
	ah = Fn2999(m, H, h8, r, T)
	a = m.M
	if ah == 0 {
		eE = 0
		X = r
		Y = 27
		Z = T
		aa = eE
		ab = eE
		ac = H
		goto g
	}
	h9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	eF = 0
	eG = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[1])))
	ib = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[31])))
	ic = m.Env.PyDict_SetItem(m, ia, ib, ah)
	a = m.M
	if !(eF <= ic) {
		u = ah
		v = r
		w = 27
		x = T
		y = eF
		z = H
		goto b
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eH {
		goto ap
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eI
	if eI != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ap:
	eJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eJ {
		goto aq
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eK
	if eK != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aq:
	eL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eL {
		goto ar
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eM
	if eM != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ar:
	eN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eN {
		goto as
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eO
	if eO != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
as:
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[13])))
	ax = Fn3000(m, ie)
	a = m.M
	if ax == 0 {
		b = 1
		c = 33
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ax
	ig = m.G55
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ih
	eP = 0
	eQ = 33
	k = m.Env.PyTuple_FromArray(m, d+48, int32(2))
	a = m.M
	if k != 0 {
		goto a9
	}
	eR = ax
	eS = eQ
	eT = eP
	eU = 0
	goto H
bb:
	e0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e0 {
		goto at
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e1
	if e1 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
at:
	I = Fn2997(m, s)
	a = m.M
	if I == 0 {
		fr = 33
		fs = s
		ft = k
		goto E
	}
	bY = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[33])))
	ii = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[14])))
	ij = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[34])))
	U = Fn2998(m, I, s, e2, e2, ii, ij)
	a = m.M
	if U == 0 {
		e3 = 0
		X = I
		Y = 33
		Z = s
		aa = e3
		ab = e3
		ac = k
		goto g
	}
	if s == k {
		goto bp
	}
	e4 = 0
	ik = m.G1
	il = m.Env.PyDict_SetItemString(m, U, ik+84701, k)
	a = m.M
	if !(e4 <= il) {
		u = U
		v = I
		w = 33
		x = s
		y = e4
		z = k
		goto b
	}
bp:
	e5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e5 {
		goto au
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e6
	if e6 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
au:
	e7 = 33
	im = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[33])))
	ai = Fn2999(m, I, in, s, U)
	a = m.M
	if ai == 0 {
		e8 = 0
		J = U
		K = I
		L = e7
		N = s
		O = e8
		P = e8
		goto c
	}
	io = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	e9 = 0
	fa = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[1])))
	iq = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[33])))
	ir = m.Env.PyDict_SetItem(m, ip, iq, ai)
	a = m.M
	if ir < e9 {
		u = U
		v = I
		w = e7
		x = s
		y = e9
		z = ai
		goto b
	}
	fb = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fb {
		goto av
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fc
	if fc != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
av:
	fd = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fd {
		goto aw
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fe
	if fe != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aw:
	ff = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ff {
		goto ax
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fg
	if fg != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ax:
	fh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fh {
		goto ay
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fi
	if fi != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ay:
	ay = m.Env.PyDict_New(m)
	a = m.M
	if ay == 0 {
		goto e
	}
	fj = 0
	fk = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[1])))
	it = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[35])))
	iu = m.Env.PyDict_SetItem(m, is, it, ay)
	a = m.M
	if fj <= iu {
		goto a8
	}
	fl = 1
	fm = ay
	fn = fj
	goto F
aD:
	iC = m.Env.PyErr_Occurred(m)
	a = m.M
	if iC != 0 {
		goto d
	}
	iD = m.G1
	iE = m.G3
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	m.Env.PyErr_SetString(m, iF, iD+15740)
	a = m.M
	goto d
aF:
	f7 = 0
	goto aG
}
func Fn3939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bG, eH, b, bH, as, bI, aZ, bJ, a0, bK, a1, bL, eI, eJ, a2, bM int32
	var a3, bN, a4, bO, at, eK, eL, eM, eN, eO, bP, bQ, a5, a6, eP, a7 int32
	var a8, K, L, eQ, eR, eS, eT, bR, eU, B, t, r, eV, bS, eW, bT int32
	var eX, eY, C, bU, bV, bW, eZ, e0, e1, a9, e2, e3, e4, e5, bX, bY int32
	var bZ, b0, e6, ba, b1, e7, e8, e9, b2, fa, b3, fb, fc, e, b4, bb int32
	var fd, fe, u, ff, fg, bc, fh, b5, bd, v, fi, fj, fk, fl, fm, au int32
	var b6, b7, fn, ad, be, b8, bf, b9, ca, cb, cc, ae, cd, bg, bh, bi int32
	var fo, fp, bj, ce, fq, fr, af, cf, fs, ft, ag, cg, av, ch, aw, fu int32
	var bk, ax, fv, fw, fx, ci, y, cj, fy, fz, fA, ck, N, cl, cm, bl int32
	var fB, fC, O, cn, co, cp, cq, cr, cs, ct, fD, fE, bm, cu, cv, c int32
	var ay, fF, bn, D, fG, cw, bo, cx, bp, cy, fH, P, Q, R, fI, cz int32
	var fJ, cA, fK, fL, z, cB, l, cC, cD, cE, fM, fN, S, bq, cF, cG int32
	var cH, fO, fP, fQ, fR, fS, fT, fU, fV, cI, cJ, fW, E, cK, d, cL int32
	var cM, cN, fX, az, fY, fZ, f0, cO, f1, f2, cP, f3, f4, cQ, cR, f5 int32
	var cS, cT, f6, cU, f7, cV, f8, cW, f9, ga, gb, gc, gd, ge, gf, gg int32
	var gh, gi, aA, gj, cX, gk, cY, cZ, c0, gl, c1, c2, gm, gn, c3, gp int32
	var c4, c5, gq, gr, c6, gs, gt, gu, c7, c8, gv, c9, gw, da, gx, db int32
	var gy, dc, br, dd, gz, gA, de, gB, df, gC, gD, gE, gF, n, aB, ah int32
	var T, gG, aC, dg, dh, di, gH, gI, f, bs, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, g, gJ, bt, dt, gK, gL, du, gM, dv, gN, bu, gO int32
	var gP, aD, dw, gQ, dx, gR, U, dy, dz, dA, gS, gT, dB, dC, dD, dE int32
	var dF, bv, aE, dG, dH, bw, dI, dJ, dK, F, ai, dL, bx, gU, aj, gV int32
	var ak, dM, dN, gW, by, dO, dP, dQ, dR, dS, dT, dU, gX, gY, gZ, g0 int32
	var g1, dV, V, bz, g2, g3, g4, g5, g6, dW, W, dX, G, bA, g7, dY int32
	var g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, al, X, hk, hl int32
	var am, dZ, d0, an, hm, hn, ao, d1, d2, aF, d3, d4, Y, Z, aG, aa int32
	var d5, d6, ho, hp, hq, hr, hs, ht, ab, d7, d8, h, i, j, k, d9 int32
	var aH, aI, aJ, aK, aL, ea, eb, ec, bB, bC, ed, w, p, q, x, A int32
	var aM, ee, ef, eg, eh, aN, ei, ej, ek, bD, aO, aP, aQ, aR, el, em int32
	var H, I, J, en, eo, s, o, aS, ep, eq, aT, er, es, aU, et, eu int32
	var ap, aV, hu, hv, hw, aW, ev, ew, aX, ex, ey, aY, ez, eA, eB, aq int32
	var ar int32
	var hx, hy, hz, hA, eC, eD int64
	var ac, hB, hC, hD, eE, bE, eF, eG, bF, hE float64
	_, _, _, _ = eM, gh, g1, hw
	bG = 0
	eH = m.G0
	b = eH - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	bH = m.G1
	hx = *(*int64)(unsafe.Add(a, uint32(bH)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(bH)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hy
	if l3 == bG {
		goto M
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto m
	}
	if as == 0 {
		goto M
	}
	bI = l1 + l2<<2
	switch l2 {
	case 0:
		goto ay
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto az
	default:
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 40699
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 21920
	eK = m.G12
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_Format(m, eL, at+104287, b+32)
	a = m.M
n:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aX == 0 {
		goto v
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ex {
		goto v
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ey
	if ey != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
v:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aY == 0 {
		goto w
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ez {
		goto w
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eA
	if eA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
w:
	eB = m.G1
	Fn3858(m, eB+40686, 93, eB+2595)
	a = m.M
	aq = 0
	ar = b
o:
	m.G0 = ar + 176
	return aq
m:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aW == 0 {
		goto n
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ev {
		goto n
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ew
	if ew != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	goto n
f:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	aV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV + 40699
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aV + 21920
	hu = m.G12
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.Env.PyErr_Format(m, hv, aV+104287, b+64)
	a = m.M
	goto m
aB:
	ap = L + 2
	goto f
aC:
	ap = L + 3
	goto f
aD:
	ap = l2 + a6
	goto f
p:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+128))
	B = *(*int32)(unsafe.Add(a, uint32(b)+124))
	t = *(*int32)(unsafe.Add(a, uint32(b)+120))
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = r
	eV = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[38])))
	eW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(eW)+72))
	if bT == r {
		goto aE
	}
	eX = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, t, bS)
	a = m.M
	C = eX
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = C
	if C != 0 {
		goto aG
	}
	ec = 94
aH:
	bB = 0
	bC = ec
P:
	ed = 0
	w = bB
	p = ed
	q = b
	x = ed
	A = bC
c:
	aM = *(*int32)(unsafe.Add(a, uint32(q)+168))
	if aM == 0 {
		goto x
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ee {
		goto x
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ef
	if ef != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
x:
	if p == 0 {
		goto y
	}
	eg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eg {
		goto y
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eh
	if eh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	aN = *(*int32)(unsafe.Add(a, uint32(q)+164))
	if aN == 0 {
		goto z
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ei {
		goto z
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ej
	if ej != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
z:
	ek = m.G1
	Fn3858(m, ek+40686, A, ek+2595)
	a = m.M
	bD = 0
	if w == bD {
		H = bD
		I = q
		J = x
		goto A
	}
	aO = bD
	aP = w
	aQ = q
	aR = x
aI:
	el = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < el {
		H = aO
		I = aQ
		J = aR
		goto A
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = em
	if em != 0 {
		H = aO
		I = aQ
		J = aR
		goto A
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	H = aO
	I = aQ
	J = aR
A:
	if J == 0 {
		s = H
		o = I
		goto e
	}
	en = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < en {
		s = H
		o = I
		goto e
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eo
	if eo != 0 {
		s = H
		o = I
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	s = H
	o = I
e:
	aS = *(*int32)(unsafe.Add(a, uint32(o)+120))
	if aS == 0 {
		goto B
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ep {
		goto B
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eq
	if eq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
B:
	aT = *(*int32)(unsafe.Add(a, uint32(o)+124))
	if aT == 0 {
		goto C
	}
	er = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < er {
		goto C
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = es
	if es != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
C:
	aU = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if aU == 0 {
		aq = s
		ar = o
		goto o
	}
	et = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < et {
		aq = s
		ar = o
		goto o
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eu
	if eu != 0 {
		aq = s
		ar = o
		goto o
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	aq = s
	ar = o
	goto o
Q:
	bP = 3
	bQ = l2 & bP
	if bQ == bP {
		a8 = l2
		goto aJ
	}
	a5 = b + 120 + l2<<2
	a6 = 0
aK:
	eP = *(*int32)(unsafe.Add(a, uint32(a5)))
	if eP == 0 {
		goto aD
	}
	a7 = a6 + 1
	if bQ^a7 != 3 {
		a5 = a5 + 4
		a6 = a7
		goto aK
	}
	a8 = l2 + a7
aJ:
	if uint32(l2) < 3 {
		goto p
	}
	K = b + 120 + a8<<2
	L = a8
aL:
	eQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if eQ == 0 {
		ap = L
		goto f
	}
	eR = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if eR != 0 {
		goto aM
	}
	ap = L + 1
	goto f
ay:
	eN = m.G1
	eO = Fn3913(m, l3, bI, b+96, b+120, l2, as, eN+40699)
	a = m.M
	if eO < 0 {
		goto m
	}
	goto Q
M:
	if l2 != 3 {
		goto aA
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bM {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bM + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bN {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bN + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bO {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bO + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a4
	goto p
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bL = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bL {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bL + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	eI = m.G1
	eJ = Fn3913(m, l3, bI, b+96, b+120, l2, as, eI+40699)
	a = m.M
	if eJ < 0 {
		goto m
	}
	if 2 < uint32(l2) {
		goto p
	}
	goto Q
O:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bK {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bK + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a0
	goto N
az:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bJ {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bJ + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aZ
	goto O
aM:
	eS = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if eS == 0 {
		goto aB
	}
	eT = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if eT == 0 {
		goto aC
	}
	bR = L + 4
	if bR != 3 {
		K = K + 16
		L = bR
		goto aL
	}
	goto p
aE:
	eY = m.Env.PyObject_GetAttr(m, t, bS)
	a = m.M
	C = eY
	goto aF
aG:
	bU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bU {
		goto R
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bV
	if bV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
R:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bW
	eZ = m.G5
	if C != eZ {
		goto aT
	}
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[39])))
	a9 = m.Env.PyUnicode_Join(m, e1, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a9
	if a9 != 0 {
		s = a9
		o = b
		goto e
	}
	bB = bW
	bC = 95
	goto P
aT:
	e2 = m.G9
	if B == e2 {
		goto S
	}
	e3 = m.G10
	if B == e3 {
		goto S
	}
	e4 = m.G5
	if B != e4 {
		goto aU
	}
S:
	e5 = m.G9
	b0 = base.B2i32(B == e5)
aV:
	if b0 != 0 {
		goto aW
	}
	e6 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[40])))
	b1 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < b1 {
		s = ba
		o = b
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = b1 + 1
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[40])))
	s = e8
	o = b
	goto e
T:
	ea = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ea {
		w = aI
		p = aJ
		q = b
		x = aK
		A = aL
		goto c
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eb
	if eb != 0 {
		w = aI
		p = aJ
		q = b
		x = aK
		A = aL
		goto c
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	w = aI
	p = aJ
	q = b
	x = aK
	A = aL
	goto c
a:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d9 == 0 {
		w = h
		p = i
		q = b
		x = j
		A = k
		goto c
	}
	aH = d9
	aI = h
	aJ = i
	aK = j
	aL = k
	goto T
aU:
	bX = 0
	bY = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if bX <= bY {
		b0 = bY
		goto aV
	}
	bZ = 0
	h = bZ
	i = bX
	j = bZ
	k = 96
	goto a
aW:
	e9 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[38])))
	fa = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(fa)+72))
	if b3 == 0 {
		goto aX
	}
	fb = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, t, b2)
	a = m.M
	e = fb
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
	if e != 0 {
		goto aZ
	}
	ec = 98
	goto aH
aX:
	fc = m.Env.PyObject_GetAttr(m, t, b2)
	a = m.M
	e = fc
	goto aY
aZ:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b4
	bb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+87)))
	if fd&1 == b4 {
		c = e
		goto U
	}
	fe = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[41])))
	ff = m.G5
	if u == ff {
		goto V
	}
	if e == u {
		goto d
	}
	fg = m.G29
	if bb != fg {
		goto a0
	}
	ac = *(*float64)(unsafe.Add(a, uint32(e)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 15 < uint32(bc) {
		goto a1
	}
	fh = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if base.F64_lt(ac, base.F64_convert_i32_s(fh*(1-bc&3))) != 0 {
		goto g
	}
d:
	fD = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[42])))
	bm = m.Env.PyNumber_InPlaceMultiply(m, e, fE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bm
	if bm != 0 {
		goto a2
	}
	bB = e
	bC = 104
	goto P
U:
	ay = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	bn = fF
a3:
	D = *(*int32)(unsafe.Add(a, uint32(bn)))
	if D == 0 {
		goto a4
	}
	fG = m.G5
	if D != fG {
		goto a5
	}
a4:
	cw = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if cw != 0 {
		bn = cw
		goto a3
	}
	bo = 0
	P = bo
	Q = bo
	R = bo
a6:
	fI = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[43])))
	fJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(fJ)+72))
	if cA == 0 {
		goto a7
	}
	fK = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, t, cz)
	a = m.M
	z = fK
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = z
	cB = 0
	if z == cB {
		V = cB
		goto h
	}
	l = Fn3943(m, z, eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l
	if l != 0 {
		goto a9
	}
	V = z
h:
	Fn3841(m, V)
	a = m.M
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bz
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn3841(m, g2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bz
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn3841(m, g3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bz
	g4 = m.G12
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = Fn3945(m, ay, g5)
	a = m.M
	if g6 != 0 {
		goto ba
	}
	d7 = 106
bb:
	Fn3923(m, ay, R, P, Q)
	a = m.M
	d8 = 0
	h = c
	i = d8
	j = d8
	k = d7
	goto a
W:
	h = e
	i = ct
	j = 0
	k = 100
	goto a
g:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aw
	fu = m.G1
	bk = 102
	ax = m.Env.PyObject_Repr(m, e)
	a = m.M
	if ax != 0 {
		goto bc
	}
	h = e
	i = 0
	j = aw
	k = bk
	goto a
X:
	if ch == 0 {
		goto d
	}
	goto g
q:
	ch = int32(uint32(av) >> 31)
	goto X
D:
	if ag == 0 {
		goto d
	}
	if ad&2 != 0 {
		goto bd
	}
	cg = ag
be:
	av = cg
	goto q
bf:
	fs = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ag = fs - ft
	goto D
r:
	cf = 0
	if af < cf {
		ct = cf
		goto W
	}
	ch = af
	goto X
V:
	fq = m.Env.PyObject_RichCompare(m, e, u, int32(0))
	a = m.M
	fr = Fn3938(m, fq)
	a = m.M
	af = fr
	goto r
a0:
	fn = m.G28
	if bb != fn {
		goto V
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	be = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if ad != be {
		goto bg
	}
	ae = int32(uint32(ad) >> 3)
bh:
	if ae == 0 {
		goto d
	}
	if ae == 1 {
		goto bf
	}
	cd = ae<<2 + 8
	bg = ae
	bh = e + cd
	bi = u + cd
bi:
	fo = *(*int32)(unsafe.Add(a, uint32(bh)))
	fp = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = fo - fp
	if uint32(bg) < 2 {
		ag = bj
		goto D
	}
	ce = -4
	if bj == 0 {
		bg = bg + -1
		bh = bh + ce
		bi = bi + ce
		goto bi
	}
	ag = bj
	goto D
a1:
	if uint64(base.I64_reinterpret_f64(ac)<<1) < 18437736874454810624 {
		goto bj
	}
	if base.F64_lt(ac, float64(0)) == 0 {
		goto d
	}
	goto g
bj:
	b5 = bc & 3
	if base.F64_ge(ac, float64(0)) == 0 {
		goto bk
	}
	if 1 < uint32(b5) {
		goto d
	}
	if base.F64_lt(ac, float64(1.073741824e+09)) != 0 {
		goto g
	}
bl:
	bd = 0
	v = m.Env.PyObject_RichCompare(m, e, u, bd)
	a = m.M
	if v == bd {
		ct = bd
		goto W
	}
	fi = m.G9
	if v == fi {
		goto Y
	}
	fj = m.G10
	if v == fj {
		goto Y
	}
	fk = m.G5
	if v != fk {
		goto bm
	}
Y:
	fl = m.G9
	au = base.B2i32(v == fl)
bn:
	b6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b6 {
		af = au
		goto r
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b7
	if b7 != 0 {
		af = au
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	af = au
	goto r
bk:
	if b5 == 0 {
		goto g
	}
	if base.F64_gt(ac, float64(-1.073741824e+09)) != 0 {
		goto d
	}
	goto bl
bm:
	fm = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	au = fm
	goto bn
bg:
	b8 = 3
	bf = ad & b8
	b9 = be & b8
	if !(uint32(bf) <= uint32(b9)) {
		av = -1
		goto q
	}
	if !(uint32(b9) <= uint32(bf)) {
		av = 1
		goto q
	}
	ca = 3
	cb = int32(uint32(ad) >> (uint(ca) % 32))
	cc = (cb - int32(uint32(be)>>(uint(ca)%32))) * (1 - bf)
	if cc != 0 {
		av = cc
		goto q
	}
	ae = cb
	goto bh
bd:
	cg = 0 - ag
	goto be
bc:
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[44])))
	fw = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	fx = m.G27
	if fw == fx {
		y = ax
		goto Z
	}
	ci = Fn3940(m, ax, fv)
	a = m.M
	if ci != 0 {
		y = ci
		goto Z
	}
	h = e
	i = 0
	j = aw
	k = bk
	goto a
Z:
	cj = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fz
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	fA = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(y)+16))
	N = Fn3941(m, b+96, 3, fA+41, ck<<25>>31+int32(uint32(ck)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = N
	if N == 0 {
		h = e
		i = y
		j = aw
		k = bk
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cl {
		goto aa
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cm
	if cm != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aa:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = N
	fB = m.G22
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	O = Fn3857(m, fC, b+136, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = O
	cn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cn {
		goto ab
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = co
	if co != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	if O == 0 {
		h = e
		i = bl
		j = 0
		k = 101
		goto a
	}
	cp = 0
	Fn3942(m, O, cp)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cq {
		goto ac
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cr
	if cr != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ac:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cs
	w = e
	p = cs
	q = b
	x = cp
	A = 101
	goto c
a2:
	cu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cu {
		goto ad
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cv
	if cv != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	c = bm
	goto U
a5:
	cx = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cx {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cx + 1
bo:
	bp = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cy {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cy + 1
bp:
	fH = m.Env.PyException_GetTraceback(m, D)
	a = m.M
	P = D
	Q = fH
	R = bp
	goto a6
a7:
	fL = m.Env.PyObject_GetAttr(m, t, cz)
	a = m.M
	z = fL
	goto a8
a9:
	cC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cC {
		goto ae
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cD
	if cD != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ae:
	cE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fM = m.G28
	fN = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[47])))
	if cE != fM {
		goto bq
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if bq&1 == 0 {
		goto br
	}
	cF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cF {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cF + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = S
	d = S
bt:
	cL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cL {
		goto af
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cM
	if cM != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	cN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fX = m.G29
	if cN != fX {
		goto bu
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fY = m.G29
	if az != fY {
		goto bv
	}
	hC = *(*float64)(unsafe.Add(a, uint32(c)+8))
	hD = *(*float64)(unsafe.Add(a, uint32(d)+8))
	fZ = m.Env.PyFloat_FromDouble(m, base.F64_mul(hC, hD))
	a = m.M
	n = fZ
b:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = n
	if n == 0 {
		V = d
		goto h
	}
	aC = d
	dg = n
bw:
	dh = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dh {
		goto ag
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = di
	if di != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ag:
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[48])))
	f = m.Env.PyNumber_Add(m, gI, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f
	if f != 0 {
		goto bx
	}
	V = 0
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = E
	cK = 0
	if E == cK {
		V = cK
		goto h
	}
	d = E
	goto bt
by:
	cI = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if cG != 0 {
		goto bz
	}
	cJ = cI
bA:
	fW = m.Env.PyLong_FromLong(m, cJ+1)
	a = m.M
	E = fW
	goto i
bq:
	fT = m.G29
	if cE != fT {
		goto bB
	}
	hB = *(*float64)(unsafe.Add(a, uint32(l)+8))
	fU = m.Env.PyFloat_FromDouble(m, base.F64_add(hB, float64(1)))
	a = m.M
	E = fU
	goto i
br:
	cG = bq & 2
	cH = int32(uint32(bq) >> 3)
	if cH == 1 {
		goto by
	}
	if cH != 2 {
		goto bC
	}
	hz = int64(*(*uint32)(unsafe.Add(a, uint32(l)+16)))
	hA = int64(*(*uint32)(unsafe.Add(a, uint32(l)+12)))
	eC = hz<<30 | hA
	if cG != 0 {
		goto bD
	}
	eD = eC
bE:
	fO = m.Env.PyLong_FromLongLong(m, eD+1)
	a = m.M
	E = fO
	goto i
bC:
	fP = m.G28
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+48))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, l, S)
	a = m.M
	E = fS
	goto i
bD:
	eD = 0 - eC
	goto bE
bB:
	fV = m.Env.PyNumber_Add(m, l, S)
	a = m.M
	E = fV
	goto i
bz:
	cJ = 0 - cI
	goto bA
j:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = T
	gG = *(*int32)(unsafe.Add(a, uint32(b)+172))
	aC = gG
	dg = T
	goto bw
s:
	*(*int32)(unsafe.Add(a, uint32(ah))) = aB + 1
	T = ah
	goto j
bF:
	gF = m.Env.PyFloat_FromDouble(m, base.F64_mul(bE, eF))
	a = m.M
	n = gF
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	V = d
	goto h
bu:
	gi = m.G28
	if cN != gi {
		goto bG
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gj = m.G28
	if aA != gj {
		goto bH
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(cX) {
		goto bI
	}
	gk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cY = gk * (1 - cX&3)
	if cY != 0 {
		goto bJ
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if cZ < 1073741824 {
		aB = cZ
		ah = d
		goto s
	}
	T = d
	goto j
bv:
	f0 = m.G28
	if az != f0 {
		goto bK
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(cO) {
		goto bL
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bE = base.F64_convert_i32_s(f1 * (1 - cO&3))
ah:
	eF = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_ne(eF, float64(0)) != 0 {
		goto bF
	}
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= cP {
		T = d
		goto j
	}
	aB = cP
	ah = d
	goto s
bK:
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(az)+87)))
	if f3&1 == 0 {
		goto E
	}
	f4 = m.G29
	cQ = *(*int32)(unsafe.Add(a, uint32(f4)+48))
	if cQ == 0 {
		goto E
	}
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	if cR == 0 {
		goto E
	}
	f5 = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	n = f5
	goto b
bL:
	eE = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(eE, float64(-1)) != 0 {
		bE = eE
		goto ah
	}
	f2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f2 != 0 {
		goto k
	}
	bE = float64(-1)
	goto ah
E:
	cS = *(*int32)(unsafe.Add(a, uint32(az)+48))
	if cS == 0 {
		goto t
	}
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	if cT == 0 {
		goto t
	}
	f6 = m.G37
	cU = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if f6 != cU {
		n = cU
		goto b
	}
	f7 = m.G37
	cV = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < cV {
		goto t
	}
	f8 = m.G37
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = cW
	if cW != 0 {
		goto t
	}
	f9 = m.G37
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 42
	ga = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+12))
	gc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gd
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gb
	ge = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 96
	gf = m.G12
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_Format(m, gg, ge+104678, b+16)
	a = m.M
	goto k
ai:
	gE = m.G1
	Fn3944(m, d, c, gE+104203)
	a = m.M
	goto k
bG:
	gD = m.Env.PyNumber_Multiply(m, d, c)
	a = m.M
	n = gD
	goto b
F:
	c7 = *(*int32)(unsafe.Add(a, uint32(aA)+48))
	if c7 == 0 {
		goto u
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	if c8 == 0 {
		goto u
	}
	gv = m.G37
	c9 = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if gv != c9 {
		n = c9
		goto b
	}
	gw = m.G37
	da = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < da {
		goto u
	}
	gx = m.G37
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = db
	if db != 0 {
		goto u
	}
	gy = m.G37
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
u:
	dc = *(*int32)(unsafe.Add(a, uint32(aA)+52))
	if dc == 0 {
		goto ai
	}
	br = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	if br == 0 {
		goto ai
	}
	dd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(dd) {
		goto bM
	}
	gz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gA = m.T0[br].(func(*base.Module, int32, int32) int32)(m, c, gz*(1-dd&3))
	a = m.M
	n = gA
	goto b
bH:
	gr = m.G29
	if aA != gr {
		goto F
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(c6) {
		goto bN
	}
	gs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bF = base.F64_convert_i32_s(gs * (1 - c6&3))
aj:
	hE = *(*float64)(unsafe.Add(a, uint32(c)+8))
	gu = m.Env.PyFloat_FromDouble(m, base.F64_mul(bF, hE))
	a = m.M
	n = gu
	goto b
ak:
	gp = m.G28
	c4 = *(*int32)(unsafe.Add(a, uint32(gp)+48))
	if c4 == 0 {
		goto F
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	if c5 == 0 {
		goto F
	}
	gq = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	n = gq
	goto b
bI:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if gn&1 == 0 {
		goto ak
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= c3 {
		T = c
		goto j
	}
	aB = c3
	ah = c
	goto s
bJ:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(c0) {
		goto ak
	}
	gl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c1 = gl * (1 - c0&3)
	if c1 != 0 {
		goto bO
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= c2 {
		T = c
		goto j
	}
	aB = c2
	ah = c
	goto s
bO:
	gm = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(c1)*base.I64_extend_i32_s(cY))
	a = m.M
	n = gm
	goto b
bN:
	eG = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(eG, float64(-1)) != 0 {
		bF = eG
		goto aj
	}
	gt = m.Env.PyErr_Occurred(m)
	a = m.M
	if gt != 0 {
		goto k
	}
	bF = float64(-1)
	goto aj
bM:
	de = m.Env.PyLong_AsSsize_t(m, d)
	a = m.M
	if de != -1 {
		df = de
		goto bP
	}
	gB = m.Env.PyErr_Occurred(m)
	a = m.M
	if gB != 0 {
		goto k
	}
	df = -1
bP:
	gC = m.T0[br].(func(*base.Module, int32, int32) int32)(m, c, df)
	a = m.M
	n = gC
	goto b
bx:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+164))
	dj = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dj {
		goto al
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = dk
	if dk != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
al:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dl
	if R == dl {
		goto G
	}
	dm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dm {
		goto G
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dn
	if dn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
G:
	if P == 0 {
		goto H
	}
	do = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < do {
		goto H
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dp
	if dp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
H:
	if Q == 0 {
		goto I
	}
	dq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dq {
		goto I
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dr
	if dr != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	ds = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ds {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ds + 1
bQ:
	g = m.Env.PyList_New(m, int32(1))
	a = m.M
	if g == 0 {
		h = c
		i = 0
		j = f
		k = 111
		goto a
	}
	gJ = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[40])))
	dt = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dt {
		du = bt
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dt + 1
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[40])))
	du = gL
bR:
	gM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(gM))) = du
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g
	dv = 0
	gN = m.Env.PyList_Extend(m, g, B)
	a = m.M
	if !(dv <= gN) {
		aH = g
		aI = c
		aJ = dv
		aK = f
		aL = 111
		goto T
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g)+8))
	gO = *(*int32)(unsafe.Add(a, uint32(g)+16))
	gP = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[40])))
	if gO <= bu {
		goto bS
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dw {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dw + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bu + 1
	gQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(gQ+bu<<2))) = aD
bU:
	U = m.Env.PyList_AsTuple(m, g)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dy {
		goto am
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dz
	if dz != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = U
	dA = 111
	if U != 0 {
		goto bV
	}
	w = c
	p = 0
	q = b
	x = f
	A = dA
	goto c
bS:
	dx = 0
	gR = m.Env.PyList_Append(m, g, aD)
	a = m.M
	if dx <= gR {
		goto bU
	}
	h = c
	i = dx
	j = f
	k = 111
	goto a
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	dB = m.Env.PyObject_VectorcallMethod(m, gT, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dC {
		goto an
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dD
	if dD != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	dE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dE {
		goto ao
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dF
	if dF != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ao:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bv
	if dB == bv {
		w = c
		p = bv
		q = b
		x = f
		A = dA
		goto c
	}
	aE = 111
	dG = 0
	dH = m.Env.PyObject_Size(m, c)
	a = m.M
	switch dH + 1 {
	case 0:
		h = c
		i = dG
		j = f
		k = aE
		goto a
	case 1:
		goto bW
	default:
	}
	bw = m.Env.PyLong_FromSsize_t(m, 0-dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bw
	if bw != 0 {
		F = bw
		goto J
	}
	h = c
	i = 0
	j = f
	k = aE
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = F
	ai = *(*int32)(unsafe.Add(a, uint32(b)+168))
	dL = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(dL)+56))
	if bx == 0 {
		goto ap
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if gU == 0 {
		goto ap
	}
	aj = m.Env.PyLong_FromSsize_t(m, int32(1))
	a = m.M
	if aj == 0 {
		goto K
	}
	gV = m.G5
	ak = m.Env.PySlice_New(m, aj, F, gV)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dM {
		goto aq
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dN
	if dN != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aq:
	if ak == 0 {
		goto K
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	by = m.T0[gW].(func(*base.Module, int32, int32) int32)(m, ai, ak)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dO {
		goto ar
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dP
	if dP != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = by
	if by == 0 {
		h = c
		i = dG
		j = f
		k = aE
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dQ {
		goto as
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dR
	if dR != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	dS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dS {
		goto at
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dT
	if dT != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
at:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dU
	aO = by
	aP = c
	aQ = b
	aR = f
	goto aI
bW:
	dI = m.G5
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < dJ {
		F = dI
		goto J
	}
	dK = m.G5
	*(*int32)(unsafe.Add(a, uint32(dK))) = dJ + 1
	F = dK
	goto J
K:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dV
	h = c
	i = dV
	j = f
	k = aE
	goto a
ap:
	gX = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = gX
	gY = m.G1
	gZ = m.G12
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_Format(m, g0, gY+61493, b)
	a = m.M
	goto K
ba:
	dW = m.G1
	Fn3858(m, dW+40686, 106, dW+2595)
	a = m.M
	Fn3922(m, ay, b+172, b+164, b+168)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+164))
	dX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dX {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = dX + 1
bX:
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(G)+4))
	g7 = m.G27
	if bA != g7 {
		goto bY
	}
	dY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dY {
		X = G
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dY + 1
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = g8
L:
	if al != 0 {
		X = al
		goto au
	}
	Y = 0
	Z = 109
l:
	aG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aa
	Fn3841(m, Y)
	a = m.M
	Fn3924(m, aG, b+148, b+144, b+140)
	a = m.M
	Fn3922(m, aG, b+160, b+156, b+152)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d5 {
		goto av
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d6
	if d6 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
av:
	ho = *(*int32)(unsafe.Add(a, uint32(b)+148))
	hp = *(*int32)(unsafe.Add(a, uint32(b)+144))
	hq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn3923(m, aG, ho, hp, hq)
	a = m.M
	hr = *(*int32)(unsafe.Add(a, uint32(b)+160))
	hs = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ht = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn3925(m, aG, hr, hs, ht)
	a = m.M
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ab
	d7 = Z
	goto bb
au:
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[50])))
	am = m.Env.PyUnicode_Concat(m, hl, X)
	a = m.M
	if am != 0 {
		goto bZ
	}
	Y = X
	Z = 109
	goto l
bY:
	g9 = m.G28
	if bA == g9 {
		ha = m.G28
		hb = *(*int32)(unsafe.Add(a, uint32(ha)+44))
		hc = m.T0[hb].(func(*base.Module, int32) int32)(m, G)
		a = m.M
		al = hc
		goto L
	}
	hd = m.G29
	if bA == hd {
		he = m.G29
		hf = *(*int32)(unsafe.Add(a, uint32(he)+44))
		hg = m.T0[hf].(func(*base.Module, int32) int32)(m, G)
		a = m.M
		al = hg
		goto L
	}
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[44])))
	hj = m.Env.PyObject_Format(m, G, hi)
	a = m.M
	al = hj
	goto L
bZ:
	dZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dZ {
		goto aw
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d0
	if d0 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aw:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am
	hm = m.G12
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ao = Fn3857(m, hn, b+100, -2147483647)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < d1 {
		goto ax
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = d2
	if d2 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ax:
	aF = 108
	if ao == 0 {
		Y = an
		Z = aF
		goto l
	}
	Fn3942(m, ao, W)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d3 {
		Y = an
		Z = aF
		goto l
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = d4
	if d4 != 0 {
		Y = an
		Z = aF
		goto l
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	Y = an
	Z = aF
	goto l
}
func Fn4148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hy, b, dh, hz, cc, cd, di, ce, dj, hA, hB, dk, hC, dl, hD, dm int32
	var cf, hE, bx, hF, hG, hH, by, dn, do, bz, dp, cg, ch, dq, hI, dr int32
	var hJ, ds, f, i, ci, dt, cj, hK, du, dv, dw, dx, aH, hL, dy, dz int32
	var dA, hM, hN, hO, bA, dB, dC, dD, ck, aI, dE, dF, dG, dH, cl, dI int32
	var hP, dJ, dK, cm, aJ, dL, aO, hQ, cn, bB, dM, h, dN, c, dO, aa int32
	var hR, co, ab, hS, dP, cp, dQ, cq, dR, hT, ac, u, v, dS, hU, dT int32
	var hV, dU, hW, hX, S, hY, dV, hZ, dW, h0, h1, ad, aP, h2, h3, g int32
	var dX, dY, dZ, d0, d1, d2, d3, d4, d5, h4, h5, d6, d7, bC, d8, h6 int32
	var cr, bD, d9, h7, ea, cs, eb, ec, aQ, h8, h9, ia, ib, ed, ee, ic int32
	var id, ie, bE, ef, bF, eg, ct, eh, ei, ej, cu, ek, aR, aS, aT, el int32
	var em, w, en, eo, ig, ih, bG, T, ep, ii, aK, ij, aU, ik, il, eq int32
	var er, es, et, eu, ev, r, k, s, ew, ex, ey, ez, eA, eB, im, in int32
	var eC, eD, eE, io, cv, eF, eG, p, ip, iq, eH, eI, eJ, ir, cw, bH int32
	var eK, l, eL, x, is, eM, it, eN, iu, iv, Q, iw, eO, ix, eP, iy int32
	var iz, e, bI, eQ, eR, j, aV, eS, cx, aL, cy, n, cz, aW, cA, q int32
	var cB, eT, eU, eV, iA, iB, aX, aY, eW, eX, cC, cD, eY, eZ, bJ, ae int32
	var U, bK, e0, d, e1, e2, e3, e4, e5, e6, e7, iC, iD, iE, iF, e8 int32
	var e9, fa, bL, cE, fb, fc, fd, fe, ff, iG, cF, iH, aZ, fg, fh, fi int32
	var iI, iJ, iK, cG, iL, aM, V, t, bM, fj, fk, fl, fm, fn, iM, cH int32
	var iN, a0, fo, fp, fq, iO, iP, iQ, cI, iR, W, aN, y, a1, fr, fs int32
	var ft, fu, fv, fw, iS, fx, iT, fy, iU, iV, af, fz, cJ, fA, fB, z int32
	var fC, fD, bN, fE, iW, iX, fF, fG, cK, fH, fI, fJ, cL, cM, cN, iY int32
	var fK, fL, fM, bO, bP, bQ, bR, bS, bT, fN, bU, fO, fP, fQ, fR, fS int32
	var fT, fU, bV, bW, bX, bY, bZ, b0, b1, fV, fW, b2, cO, cP, fX, fY int32
	var iZ, i0, i1, i2, i3, cQ, cR, cS, cT, fZ, f0, a2, a3, a4, f1, f2 int32
	var a5, a6, b3, b4, f3, f4, X, f5, f6, f7, f8, f9, a7, i4, ag, Y int32
	var i5, ga, i6, i7, i8, i9, ja, cU, gb, gc, cV, jb, gd, cW, ge, jc int32
	var jd, cX, je, b5, gf, b6, gg, gh, gi, gj, b7, gk, gl, gm, gn, gp int32
	var gq, gr, ah, gs, b8, gt, gu, gv, gw, gx, gy, gz, gA, o, cY, gB int32
	var gC, gD, gE, gF, cZ, c0, c1, c2, c3, c4, gG, gH, gI, gJ, gK, gL int32
	var gM, gN, gO, gP, gQ, R, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, gR, gS, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5 int32
	var g6, g7, g8, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, a8, a9 int32
	var ba, bb, bc, bd, b9, be, bf, bg, bh, bi, g9, dg, bj, bk, bl, bm int32
	var bn, bo, bp, bq, br, bs, bt, bu, ha, hb, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm int32
	var hn, ho, hp, hq, hr, Z, P, aG, hs, ht, ca, hu, hv, cb, hw, hx int32
	var bv, bw int32
	var jf int64
	_, _, _, _, _, _ = hH, hL, hO, ib, ie, i3
	hy = m.G0
	b = hy - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	dh = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hz
	jf = *(*int64)(unsafe.Add(a, uint32(dh)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jf
	if l3 == 0 {
		goto Y
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cc < 0 {
		goto r
	}
	if cc == 0 {
		goto Y
	}
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto aV
	default:
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aH + 10891
	hL = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aX
	}
	dy = aH + 5130
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dy
	if l2 < 1 {
		goto aZ
	}
	dz = 2
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dz
	if l2 < 1 {
		goto a1
	}
	dA = aH + 21920
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dA
	hM = m.G12
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_Format(m, hN, aH+104287, b)
	a = m.M
g:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bA == 0 {
		goto s
	}
	dB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dB {
		goto s
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = dC
	if dC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
s:
	dD = m.G1
	Fn4053(m, dD+10738, 310, dD+1180)
	a = m.M
	bv = 0
	bw = b
h:
	m.G0 = bw + 144
	return bv
e:
	hs = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hs {
		goto ab
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ht
	if ht != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ab:
	ca = *(*int32)(unsafe.Add(a, uint32(P)+104))
	if ca == 0 {
		goto t
	}
	hu = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < hu {
		goto t
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = hv
	if hv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
t:
	cb = *(*int32)(unsafe.Add(a, uint32(P)+108))
	if cb == 0 {
		bv = Z
		bw = P
		goto h
	}
	hw = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < hw {
		bv = Z
		bw = P
		goto h
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = hx
	if hx != 0 {
		bv = Z
		bw = P
		goto h
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	bv = Z
	bw = P
	goto h
i:
	if aD == 0 {
		goto u
	}
	hc = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hc {
		goto u
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hd
	if hd != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
u:
	if ay == 0 {
		goto v
	}
	he = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < he {
		goto v
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hf
	if hf != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
v:
	if az == 0 {
		goto w
	}
	hg = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hg {
		goto w
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hh
	if hh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
w:
	if aA == 0 {
		goto x
	}
	hi = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hi {
		goto x
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hj
	if hj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
x:
	if aw == 0 {
		goto y
	}
	hk = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hk {
		goto y
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hl
	if hl != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
y:
	if aE == 0 {
		goto z
	}
	hm = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hm {
		goto z
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hn
	if hn != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
z:
	if aC == 0 {
		goto A
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ho {
		goto A
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = hp
	if hp != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
A:
	if aF == 0 {
		Z = av
		P = ax
		aG = aB
		goto e
	}
	hq = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hq {
		Z = av
		P = ax
		aG = aB
		goto e
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = hr
	if hr != 0 {
		Z = av
		P = ax
		aG = aB
		goto e
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	Z = av
	P = ax
	aG = aB
	goto e
B:
	ha = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ha {
		av = bj
		aw = bk
		ax = bl
		ay = bm
		az = bn
		aA = bo
		aB = bp
		aC = br
		aD = bs
		aE = bt
		aF = bu
		goto i
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hb
	if hb != 0 {
		av = bj
		aw = bk
		ax = bl
		ay = bm
		az = bn
		aA = bo
		aB = bp
		aC = br
		aD = bs
		aE = bt
		aF = bu
		goto i
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	av = bj
	aw = bk
	ax = bl
	ay = bm
	az = bn
	aA = bo
	aB = bp
	aC = br
	aD = bs
	aE = bt
	aF = bu
	goto i
j:
	g9 = m.G1
	Fn4053(m, g9+10738, b9, g9+1180)
	a = m.M
	dg = 0
	if be == dg {
		av = dg
		aw = a8
		ax = a9
		ay = ba
		az = bb
		aA = bc
		aB = bd
		aC = bf
		aD = bg
		aE = bh
		aF = bi
		goto i
	}
	bj = dg
	bk = a8
	bl = a9
	bm = ba
	bn = bb
	bo = bc
	bp = bd
	bq = be
	br = bf
	bs = bg
	bt = bh
	bu = bi
	goto B
C:
	a8 = c5
	a9 = b
	ba = de
	bb = db
	bc = df
	bd = c8
	b9 = c9
	be = da
	bf = c6
	bg = dd
	bh = c7
	bi = dc
	goto j
ac:
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
	c5 = gX
	c6 = gY
	c7 = gZ
	c8 = g0
	c9 = g1
	da = g3
	db = g4
	dc = g5
	dd = g6
	de = g7
	df = g8
	goto C
k:
	if ak == 0 {
		goto D
	}
	gT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gT {
		goto D
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gU
	if gU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
D:
	if ao == 0 {
		c5 = ai
		c6 = aj
		c7 = al
		c8 = am
		c9 = an
		da = ap
		db = aq
		dc = ar
		dd = as
		de = at
		df = au
		goto C
	}
	gV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gV {
		c5 = ai
		c6 = aj
		c7 = al
		c8 = am
		c9 = an
		da = ap
		db = aq
		dc = ar
		dd = as
		de = at
		df = au
		goto C
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gW
	if gW != 0 {
		a8 = ai
		a9 = b
		ba = at
		bb = aq
		bc = au
		bd = am
		b9 = an
		be = ap
		bf = aj
		bg = as
		bh = al
		bi = ar
		goto j
	}
	gX = ai
	gY = aj
	gZ = al
	g0 = am
	g1 = an
	g2 = ao
	g3 = ap
	g4 = aq
	g5 = ar
	g6 = as
	g7 = at
	g8 = au
	goto ac
a:
	gR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gR {
		ai = A
		aj = B
		ak = C
		al = D
		am = F
		an = G
		ao = H
		ap = I
		aq = J
		ar = K
		as = L
		at = N
		au = O
		goto k
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gS
	if gS != 0 {
		ai = A
		aj = B
		ak = C
		al = D
		am = F
		an = G
		ao = H
		ap = I
		aq = J
		ar = K
		as = L
		at = N
		au = O
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	ai = A
	aj = B
	ak = C
	al = D
	am = F
	an = G
	ao = H
	ap = I
	aq = J
	ar = K
	as = L
	at = N
	au = O
	goto k
ad:
	R = 0
	A = R
	B = R
	C = gP
	D = R
	E = f
	F = f
	G = 311
	H = gQ
	I = R
	J = R
	K = R
	L = R
	N = R
	O = R
	goto a
ae:
	gP = 0
	gQ = gO
	goto ad
f:
	dN = 0
	c = m.Env.PyList_New(m, dN)
	a = m.M
	if c != 0 {
		goto a3
	}
	dO = m.G1
	Fn4053(m, dO+10738, 312, dO+1180)
	a = m.M
	Z = dN
	P = b
	aG = h
	goto e
af:
	if 1073741823 < cn {
		h = bB
		goto f
	}
	dM = cn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dM
	if dM != 0 {
		h = bB
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = bB
	goto f
a4:
	if 1073741823 < cj {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cj + 1
a5:
	ck = 0
	aI = m.Env.PyLong_FromLong(m, ck)
	a = m.M
	if aI == ck {
		gO = ck
		goto ae
	}
	dE = 0
	dF = Fn4149(m, aI, f)
	a = m.M
	if dF < dE {
		gP = aI
		gQ = dE
		goto ad
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dG {
		goto ag
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dH
	if dH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ag:
	if dF == 0 {
		goto a6
	}
	cl = 0
	dI = m.Env.PyLong_FromLong(m, cl)
	a = m.M
	if dI == cl {
		gO = cl
		goto ae
	}
	hP = *(*int32)(unsafe.Add(a, uint32(f)))
	cm = hP
	aJ = dI
a7:
	if 1073741823 < cm {
		goto ah
	}
	dL = cm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dL
	if dL != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ah:
	aO = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aO {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aO + 1
	if aO == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aO
	if aO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
E:
	hQ = *(*int32)(unsafe.Add(a, uint32(f)))
	cn = hQ
	bB = aJ
	goto af
l:
	i = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ci = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ci {
		cj = ci
		goto a8
	}
	dt = ci + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = dt
	cj = dt
a8:
	hK = m.G5
	if f != hK {
		goto a4
	}
	du = m.G5
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < dv {
		h = du
		goto f
	}
	dw = m.G5
	dx = dv + 1
	*(*int32)(unsafe.Add(a, uint32(dw))) = dx
	cn = dx
	bB = dw
	goto af
Y:
	switch l2 + -1 {
	case 0:
		cg = 0
		goto ai
	case 1:
		goto a9
	default:
		goto aW
	}
r:
	by = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if by == 0 {
		goto g
	}
	dn = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dn {
		goto g
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = do
	if do != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	goto g
Z:
	hA = m.G1
	hB = Fn4093(m, l3, l1+l2<<2, b+112, b+104, l2, cc, hA+10891)
	a = m.M
	if hB < 0 {
		goto r
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dk != 0 {
		cf = dk
		goto ba
	}
	hC = m.G5
	dl = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < dl {
		goto bb
	}
	hD = m.G5
	*(*int32)(unsafe.Add(a, uint32(hD))) = dl + 1
bb:
	dm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dm
	cf = dm
ba:
	if l2 != 0 {
		f = cf
		goto l
	}
	hE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if hE != 0 {
		f = cf
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bx + 10891
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bx + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bx + 104833
	hF = m.G12
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_Format(m, hG, bx+104287, b+80)
	a = m.M
	goto r
aa:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	dj = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dj {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = dj + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ce
	goto Z
aV:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	di = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < di {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = di + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cd
	goto aa
ai:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)))
	dq = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < dq {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = dq + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ch
	if cg != 0 {
		f = cg
		goto l
	}
	hI = m.G5
	dr = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < dr {
		goto bf
	}
	hJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(hJ))) = dr + 1
bf:
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ds
	f = ds
	goto l
a9:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dp {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dp + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bz
	cg = bz
	goto ai
aX:
	dy = aH + 5883
	goto aY
aZ:
	dz = 1
	goto a0
a1:
	dA = aH + 104833
	goto a2
a6:
	dJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(dJ <= 1073741823) {
		h = f
		goto f
	}
	dK = dJ + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = dK
	cm = dK
	aJ = f
	goto a7
a3:
	aa = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	co = hR
bh:
	ab = *(*int32)(unsafe.Add(a, uint32(co)))
	if ab == 0 {
		goto bi
	}
	hS = m.G5
	if ab != hS {
		goto bj
	}
bi:
	dP = *(*int32)(unsafe.Add(a, uint32(co)+4))
	if dP != 0 {
		co = dP
		goto bh
	}
	cp = 0
	ac = cp
	u = cp
	v = cp
bk:
	dS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dS {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dS + 1
bl:
	hU = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[53])))
	hV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(hV)+72))
	if dU == 0 {
		goto bm
	}
	hW = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, i, dT)
	a = m.M
	S = hW
bn:
	if S != 0 {
		goto bo
	}
	b3 = i
	b4 = 0
bp:
	f3 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < f3 {
		X = b4
		goto m
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = f4
	if f4 != 0 {
		X = b4
		goto m
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	X = b4
m:
	if X == 0 {
		goto b
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < f5 {
		goto b
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = f6
	if f6 == 0 {
		f9 = X
		goto aj
	}
b:
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	i4 = m.G61
	if a7 == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(i4)))
	if ag != Y {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+88)) = 0
	b6 = a7
br:
	gg = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gg {
		goto F
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = gh
	if gh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
F:
	gi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gi {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gi + 1
bs:
	gj = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	b7 = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = ac
	if b7 == 0 {
		goto G
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gk {
		goto G
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = gl
	if gl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
G:
	if u == 0 {
		goto H
	}
	gm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gm {
		goto H
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gn
	if gn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	gp = 0
	if v == gp {
		goto I
	}
	gq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gq {
		goto I
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gr
	if gr != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	ah = 0
	bj = c
	bk = ah
	bl = b
	bm = ah
	bn = ah
	bo = ah
	bp = h
	bq = c
	br = ah
	bs = gp
	bt = ah
	bu = ah
	goto B
bj:
	dQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dQ {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dQ + 1
bt:
	cq = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < dR {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = dR + 1
bu:
	hT = m.Env.PyException_GetTraceback(m, ab)
	a = m.M
	ac = ab
	u = cq
	v = hT
	goto bk
bm:
	hX = m.Env.PyObject_GetAttr(m, i, dT)
	a = m.M
	S = hX
	goto bn
ak:
	gN = 0
	a8 = gG
	a9 = b
	ba = gH
	bb = gI
	bc = gJ
	bd = h
	b9 = gK
	be = c
	bf = gN
	bg = gL
	bh = gM
	bi = gN
	goto j
J:
	gG = cZ
	gH = c0
	gI = c1
	gJ = c2
	gK = c3
	gL = c4
	gM = 0
	goto ak
al:
	cZ = 0
	c0 = gB
	c1 = gC
	c2 = gD
	c3 = gE
	c4 = gF
	goto J
aj:
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
	goto b
o:
	f7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f7 {
		goto b
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = f8
	if f8 != 0 {
		goto b
	}
	f9 = g
	goto aj
bo:
	hY = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[54])))
	hZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(hZ)+72))
	if dW == 0 {
		goto bv
	}
	h0 = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, i, dV)
	a = m.M
	ad = h0
bw:
	if ad != 0 {
		goto bx
	}
	a2 = i
	a3 = 0
	a4 = S
am:
	f1 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < f1 {
		a5 = a2
		a6 = a3
		goto K
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = f2
	if f2 != 0 {
		a5 = a2
		a6 = a3
		goto K
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	a5 = a2
	a6 = a3
K:
	if a5 == 0 {
		X = a6
		goto m
	}
	b3 = a5
	b4 = a6
	goto bp
bv:
	h1 = m.Env.PyObject_GetAttr(m, i, dV)
	a = m.M
	ad = h1
	goto bw
bx:
	aP = m.Env.PyList_New(m, int32(0))
	a = m.M
	if aP == 0 {
		a2 = i
		a3 = ad
		a4 = S
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = S
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	g = m.Env.PyObject_VectorcallMethod(m, h3, b+112, int32(-2147483643), int32(0))
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dX {
		goto an
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dY
	if dY != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
an:
	dZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dZ {
		goto ao
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d0
	if d0 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ao:
	d1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d1 {
		goto ap
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d2
	if d2 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ap:
	d3 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d3 {
		goto aq
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = d4
	if d4 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aq:
	if g == 0 {
		goto b
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h4 = m.G31
	if d5 == h4 {
		goto by
	}
	h5 = m.G32
	if d5 != h5 {
		goto bz
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d6 != 3 {
		aQ = d6
		goto ar
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < d8 {
		cr = d7
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = d8 + 1
	h6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cr = h6
bA:
	bD = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < d9 {
		ea = cr
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = d9 + 1
	h7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ea = h7
bB:
	cs = *(*int32)(unsafe.Add(a, uint32(ea)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(cs)))
	if eb <= 1073741823 {
		ei = bD
		ej = eb
		cu = cs
		ek = bC
		goto as
	}
	aR = bD
	aS = cs
	aT = bC
at:
	el = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < el {
		r = aR
		k = aS
		s = aT
		goto p
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = em
	if em == 0 {
		es = g
		et = aR
		eu = aS
		ev = aT
		goto au
	}
	r = aR
	k = aS
	s = aT
p:
	if u == 0 {
		goto L
	}
	ew = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ew {
		goto L
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ex
	if ex != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	if ac == 0 {
		goto M
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ey {
		goto M
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ez
	if ez != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
M:
	if v == 0 {
		goto N
	}
	eA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eA {
		goto N
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eB
	if eB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	im = *(*int32)(unsafe.Add(a, uint32(s)+4))
	in = m.G39
	if im != in {
		goto bC
	}
	eC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eC {
		p = s
		goto bD
	}
	eD = eC + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = eD
	cv = eD
	eF = s
bE:
	if 1073741823 < cv {
		goto av
	}
	eG = cv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eG
	if eG != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
av:
	p = eF
bD:
	ip = *(*int32)(unsafe.Add(a, uint32(r)+4))
	iq = m.G39
	if ip != iq {
		goto bF
	}
	eH = *(*int32)(unsafe.Add(a, uint32(r)))
	if eH <= 1073741823 {
		goto bG
	}
	l = r
O:
	eL = 0
	x = m.Env.PyNumber_Or(m, p, l)
	a = m.M
	if x != 0 {
		goto bH
	}
	cZ = eL
	c0 = l
	c1 = k
	c2 = 0
	c3 = 319
	c4 = p
	goto J
aw:
	fZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fZ {
		goto ax
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = f0
	if f0 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ax:
	if cT == 0 {
		a5 = cR
		a6 = cS
		goto K
	}
	a2 = cR
	a3 = cS
	a4 = cT
	goto am
P:
	fX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fX {
		goto ay
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fY
	if fY != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ay:
	iZ = Fn4128(m)
	a = m.M
	if iZ != 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cP
	i0 = m.G1
	i1 = m.G22
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = m.Env.PyErr_Format(m, i2, i0+45284, b+64)
	a = m.M
bI:
	cQ = 0
	if T == cQ {
		X = b2
		goto m
	}
	cR = cQ
	cS = b2
	cT = cQ
	goto aw
au:
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
	r = et
	k = eu
	s = ev
	goto p
bz:
	w = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if w == 0 {
		goto o
	}
	en = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < en {
		goto az
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eo
	if eo != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
az:
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(ih)+112))
	T = m.T0[bG].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if T != 0 {
		goto bJ
	}
	ep = 0
	b2 = ep
	cO = ep
	cP = ig + 21920
	goto P
as:
	*(*int32)(unsafe.Add(a, uint32(cu))) = ej + 1
	aR = ei
	aS = cu
	aT = ek
	goto at
bK:
	bE = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ef = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ef {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = ef + 1
bL:
	bF = *(*int32)(unsafe.Add(a, uint32(g)+20))
	eg = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eg {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = eg + 1
bM:
	ct = *(*int32)(unsafe.Add(a, uint32(g)+24))
	eh = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741824 <= eh {
		aR = bF
		aS = ct
		aT = bE
		goto at
	}
	ei = bF
	ej = eh
	cu = ct
	ek = bE
	goto as
ar:
	if aQ < 4 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	h8 = m.G1
	h9 = m.G22
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_Format(m, ia, h8+104371, b+32)
	a = m.M
	goto o
by:
	ec = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ec == 3 {
		goto bK
	}
	aQ = ec
	goto ar
bN:
	if aQ < 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ
	ed = m.G1
	if aQ == 1 {
		goto bO
	}
	ee = 21920
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ed + ee
	ic = m.G22
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_Format(m, id, ed+45284, b+48)
	a = m.M
	goto o
bO:
	ee = 104833
	goto bP
bJ:
	ii = m.G1
	aK = m.T0[bG].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if aK == 0 {
		b2 = 0
		cO = 1
		cP = ii + 104833
		goto P
	}
	ij = m.G1
	aU = m.T0[bG].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if aU == 0 {
		b2 = aK
		cO = 2
		cP = ij + 21920
		goto P
	}
	ik = m.T0[bG].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	il = Fn4130(m, ik, 3)
	a = m.M
	if !(0 <= il) {
		cR = w
		cS = aK
		cT = aU
		goto aw
	}
	eq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eq {
		r = aK
		k = aU
		s = T
		goto p
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = er
	if er != 0 {
		r = aK
		k = aU
		s = T
		goto p
	}
	es = w
	et = aK
	eu = aU
	ev = T
	goto au
aA:
	gB = r
	gC = k
	gD = 0
	gE = fV
	gF = fW
	goto al
bC:
	eE = m.Env.PyFrozenSet_New(m, s)
	a = m.M
	if eE == 0 {
		fV = 317
		fW = s
		goto aA
	}
	io = *(*int32)(unsafe.Add(a, uint32(s)))
	cv = io
	eF = eE
	goto bE
aB:
	if 1073741823 < cw {
		l = bH
		goto O
	}
	eK = cw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eK
	if eK != 0 {
		l = bH
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = bH
	goto O
bF:
	eJ = m.Env.PyFrozenSet_New(m, r)
	a = m.M
	if eJ != 0 {
		goto bQ
	}
	fV = 318
	fW = p
	goto aA
bG:
	eI = eH + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = eI
	cw = eI
	bH = r
	goto aB
bQ:
	ir = *(*int32)(unsafe.Add(a, uint32(r)))
	cw = ir
	bH = eJ
	goto aB
bH:
	is = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[56])))
	it = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(it)+72))
	if eN == 0 {
		goto bR
	}
	iu = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, i, eM)
	a = m.M
	Q = iu
bS:
	if Q != 0 {
		goto bT
	}
	cZ = eL
	c0 = l
	c1 = k
	c2 = x
	c3 = 320
	c4 = p
	goto J
bR:
	iv = m.Env.PyObject_GetAttr(m, i, eM)
	a = m.M
	Q = iv
	goto bS
bT:
	iw = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[57])))
	ix = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(ix)+72))
	if eP == 0 {
		goto bU
	}
	iy = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, Q, eO)
	a = m.M
	e = iy
bV:
	if e != 0 {
		goto bW
	}
	bI = 0
	bO = bI
	bP = Q
	bQ = bI
	bR = bI
	bS = 320
	bT = bI
Q:
	fN = bO
	bU = bP
	fO = bQ
	fP = bR
	fQ = bS
	fR = 0
	fS = bT
bX:
	fT = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fT {
		goto aC
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = fU
	if fU != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aC:
	bV = fN
	bW = 0
	bX = fO
	bY = fP
	bZ = fQ
	b0 = fR
	b1 = fS
aD:
	if bY == 0 {
		ai = e
		aj = bV
		ak = bW
		al = bX
		am = h
		an = bZ
		ao = b0
		ap = c
		aq = k
		ar = b1
		as = p
		at = l
		au = x
		goto k
	}
	A = e
	B = bV
	C = bW
	D = bX
	E = bY
	F = h
	G = bZ
	H = b0
	I = c
	J = k
	K = b1
	L = p
	N = l
	O = x
	goto a
bU:
	iz = m.Env.PyObject_GetAttr(m, Q, eO)
	a = m.M
	e = iz
	goto bV
bW:
	eQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eQ {
		goto aE
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eR
	if eR != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aE:
	j = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if j == 0 {
		gG = e
		gH = l
		gI = k
		gJ = x
		gK = 321
		gL = p
		gM = 0
		goto ak
	}
	aV = 0
	eS = m.Env.PyIter_Next(m, j)
	a = m.M
	if eS == aV {
		cL = aV
		cM = aV
		cN = aV
		goto aF
	}
	cx = 0
	cy = cx
	cz = eS
	cA = cx
	cB = cx
	aL = cy
	n = cz
	aW = cA
	q = cB
bY:
	if aW == 0 {
		goto R
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eT {
		goto R
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eU
	if eU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
R:
	eV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eV {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eV + 1
bZ:
	iA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iB = m.G21
	if iA == iB {
		goto b0
	}
	bJ = -2147483647
	ae = e
	U = 0
	bK = b + 116
S:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	e0 = 0
	d = Fn4046(m, ae, bK, bJ, e0)
	a = m.M
	if U == e0 {
		goto T
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e1 {
		goto T
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e2
	if e2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
T:
	e3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < e3 {
		goto aG
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = e4
	if e4 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aG:
	if d != 0 {
		goto b1
	}
	e5 = 0
	A = e
	B = aL
	C = e5
	D = n
	E = j
	F = h
	G = 322
	H = e5
	I = c
	J = k
	K = q
	L = p
	N = l
	O = x
	goto a
aF:
	iY = Fn4128(m)
	a = m.M
	if iY == 0 {
		goto b2
	}
	A = e
	B = cL
	C = 0
	D = cM
	E = j
	F = h
	G = 321
	H = aV
	I = c
	J = k
	K = cN
	L = p
	N = l
	O = x
	goto a
aH:
	bV = d
	bW = fJ
	bX = n
	bY = j
	bZ = fz
	b0 = 0
	b1 = a1
	goto aD
b3:
	fJ = fI
	goto aH
b0:
	aX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eW {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = eW + 1
b4:
	eX = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eX {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = eX + 1
b5:
	cC = 2
	cD = b + 112
	eY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eY {
		bJ = cC
		ae = aX
		U = aY
		bK = cD
		goto S
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eZ
	if eZ != 0 {
		bJ = cC
		ae = aX
		U = aY
		bK = cD
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	bJ = cC
	ae = aX
	U = aY
	bK = cD
	goto S
b1:
	if aL == 0 {
		goto U
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e6 {
		goto U
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = e7
	if e7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
U:
	iC = m.G9
	if d == iC {
		goto aI
	}
	iD = m.G10
	if d == iD {
		goto aI
	}
	iE = m.G5
	if d != iE {
		goto b6
	}
aI:
	iF = m.G9
	fa = base.B2i32(d == iF)
b7:
	if fa == 0 {
		cK = q
		goto aJ
	}
	bL = 0
	cE = 324
	fb = m.Env.PySequence_Contains(m, p, n)
	a = m.M
	if bL <= fb {
		goto b8
	}
	A = e
	B = d
	C = bL
	D = n
	E = j
	F = h
	G = cE
	H = 0
	I = c
	J = k
	K = q
	L = p
	N = l
	O = x
	goto a
b6:
	e8 = 0
	e9 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if e8 <= e9 {
		fa = e9
		goto b7
	}
	A = e
	B = d
	C = e8
	D = n
	E = j
	F = h
	G = 323
	H = 0
	I = c
	J = k
	K = q
	L = p
	N = l
	O = x
	goto a
aK:
	goto b3
aJ:
	fH = m.Env.PyIter_Next(m, j)
	a = m.M
	if fH != 0 {
		cy = d
		cz = fH
		cA = n
		cB = cK
		aL = cy
		n = cz
		aW = cA
		q = cB
		goto bY
	}
	cL = d
	cM = n
	cN = cK
	goto aF
b8:
	if fb == 1 {
		goto b9
	}
	fc = m.G10
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < fd {
		t = fc
		goto c
	}
	fe = m.G10
	*(*int32)(unsafe.Add(a, uint32(fe))) = fd + 1
	t = fe
c:
	bM = 325
	fj = m.Env.PySequence_Contains(m, l, n)
	a = m.M
	if fj < 0 {
		bO = d
		bP = t
		bQ = n
		bR = j
		bS = bM
		bT = q
		goto Q
	}
	if fj == 1 {
		goto ca
	}
	fk = m.G10
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < fl {
		y = fk
		goto d
	}
	fm = m.G10
	*(*int32)(unsafe.Add(a, uint32(fm))) = fl + 1
	y = fm
d:
	a1 = Fn4132(m, t, y)
	a = m.M
	if a1 != 0 {
		goto cb
	}
	fN = d
	bU = t
	fO = n
	fP = j
	fQ = bM
	fR = y
	fS = q
	goto bX
b9:
	ff = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[58])))
	cF = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[59])))
	iH = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, iG, cF, iH)
	a = m.M
	if aZ == 0 {
		goto cc
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fg {
		t = aZ
		goto c
	}
	fh = fg + 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fh
	aM = fh
	V = aZ
cd:
	if 1073741823 < aM {
		t = V
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aM + 1
	if aM == 1073741823 {
		t = V
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aM
	if aM != 0 {
		t = V
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	t = V
	goto c
cc:
	fi = m.Env.PyErr_Occurred(m)
	a = m.M
	if fi == 0 {
		goto aL
	}
	iI = m.G16
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = m.Env.PyErr_GivenExceptionMatches(m, fi, iJ)
	a = m.M
	if iK != 0 {
		goto ce
	}
	A = e
	B = d
	C = bL
	D = n
	E = j
	F = h
	G = cE
	H = 0
	I = c
	J = k
	K = q
	L = p
	N = l
	O = x
	goto a
aL:
	cG = Fn4059(m, cF)
	a = m.M
	if cG != 0 {
		goto cf
	}
	A = e
	B = d
	C = bL
	D = n
	E = j
	F = h
	G = cE
	H = 0
	I = c
	J = k
	K = q
	L = p
	N = l
	O = x
	goto a
ce:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aL
cf:
	iL = *(*int32)(unsafe.Add(a, uint32(cG)))
	aM = iL
	V = cG
	goto cd
ca:
	fn = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[58])))
	cH = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[60])))
	iN = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, iM, cH, iN)
	a = m.M
	if a0 == 0 {
		goto cg
	}
	fo = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fo {
		y = a0
		goto d
	}
	fp = fo + 1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fp
	W = a0
	aN = fp
ch:
	if 1073741823 < aN {
		y = W
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aN + 1
	if aN == 1073741823 {
		y = W
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aN
	if aN != 0 {
		y = W
		goto d
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	y = W
	goto d
cg:
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq == 0 {
		goto ci
	}
	iO = m.G16
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = m.Env.PyErr_GivenExceptionMatches(m, fq, iP)
	a = m.M
	if iQ == 0 {
		bO = d
		bP = t
		bQ = n
		bR = j
		bS = bM
		bT = q
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	cI = Fn4059(m, cH)
	a = m.M
	if cI == 0 {
		bO = d
		bP = t
		bQ = n
		bR = j
		bS = bM
		bT = q
		goto Q
	}
	iR = *(*int32)(unsafe.Add(a, uint32(cI)))
	W = cI
	aN = iR
	goto ch
cb:
	fr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fr {
		goto aM
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fs
	if fs != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aM:
	ft = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ft {
		goto aN
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fu
	if fu != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aN:
	if q == 0 {
		goto V
	}
	fv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fv {
		goto V
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fw
	if fw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	iS = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[61])))
	iT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(iT)+72))
	if fy == 0 {
		goto cj
	}
	iU = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, d, fx)
	a = m.M
	af = iU
ck:
	fz = 326
	if af != 0 {
		goto cl
	}
	fJ = 0
	goto aH
cj:
	iV = m.Env.PyObject_GetAttr(m, d, fx)
	a = m.M
	af = iV
	goto ck
cl:
	cJ = Fn4133(m, a1, af)
	a = m.M
	if cJ == 0 {
		fI = af
		goto aK
	}
	fA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fA {
		goto aO
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fB
	if fB != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aO:
	z = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if z == 0 {
		bV = d
		bW = 0
		bX = n
		bY = j
		bZ = fz
		b0 = cJ
		b1 = a1
		goto aD
	}
	fC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fC {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fC + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = cJ
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = d
	fD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fD <= bN {
		goto aP
	}
	if bN <= fD>>1 {
		goto aP
	}
	fE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fE {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = fE + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bN + 1
	iW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(iW+bN<<2))) = z
co:
	fF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fF {
		goto aQ
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fG
	if fG != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aQ:
	cK = a1
	goto aJ
aP:
	iX = m.Env.PyList_Append(m, c, z)
	a = m.M
	if iX == -1 {
		fI = z
		goto aK
	}
	goto co
b2:
	fK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fK {
		goto aR
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fL
	if fL != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aR:
	fM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fM {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fM + 1
cp:
	bj = c
	bk = e
	bl = b
	bm = l
	bn = k
	bo = x
	bp = h
	bq = c
	br = cL
	bs = p
	bt = cM
	bu = cN
	goto B
n:
	gs = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	b8 = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = ac
	if b8 == 0 {
		goto W
	}
	gt = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < gt {
		goto W
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = gu
	if gu != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
W:
	if u == 0 {
		goto X
	}
	gv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gv {
		goto X
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gw
	if gw != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	gx = 0
	if v == gx {
		goto aS
	}
	gy = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gy {
		goto aS
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gz
	gA = 314
	o = 0
	if gz == o {
		gX = o
		gY = o
		gZ = o
		g0 = h
		g1 = gA
		g2 = v
		g3 = c
		g4 = o
		g5 = o
		g6 = o
		g7 = o
		g8 = o
		goto ac
	}
	a8 = o
	a9 = b
	ba = o
	bb = o
	bc = o
	bd = h
	b9 = gA
	be = c
	bf = o
	bg = o
	bh = o
	bi = o
	goto j
bq:
	i5 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(i5)+84))
	if ga&67108864 == 0 {
		goto cq
	}
	i6 = Fn4094(m, ag, Y)
	a = m.M
	cX = i6
aT:
	if cX == 0 {
		goto n
	}
	je = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	b5 = je
aU:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+88)) = gf
	if b5 == gf {
		goto F
	}
	b6 = b5
	goto br
cq:
	i7 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+84))
	if -1 < i8 {
		goto q
	}
	if -1 < ga {
		goto q
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(ag)+84))
	if i9&1073741824 == 0 {
		goto q
	}
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+87)))
	if ja&64 == 0 {
		goto q
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ag)+172))
	if cU == 0 {
		goto cr
	}
	gb = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	if gb < 1 {
		goto n
	}
	gc = gb
	cV = cU + 16
cs:
	jb = *(*int32)(unsafe.Add(a, uint32(cV)))
	if jb == Y {
		b5 = a7
		goto aU
	}
	gd = gc + -1
	if gd == 0 {
		goto n
	}
	gc = gd
	cV = cV + 4
	goto cs
q:
	jd = m.Env.PyErr_GivenExceptionMatches(m, ag, Y)
	a = m.M
	cX = jd
	goto aT
cr:
	cW = ag
ct:
	if cW == 0 {
		goto cu
	}
	ge = *(*int32)(unsafe.Add(a, uint32(cW)+128))
	if ge != Y {
		cW = ge
		goto ct
	}
	b5 = a7
	goto aU
cu:
	jc = m.G18
	cX = base.B2i32(Y == jc)
	goto aT
aS:
	cY = 0
	gB = cY
	gC = cY
	gD = cY
	gE = 314
	gF = gx
	goto al
}
func Fn5142(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, fz, b, c, fA, fB, b0, fC, fD, fE, x, a8, b1, fF, fG, fH int32
	var b2, fI, fJ, fK, ai, fL, fM, fN, fO, aG, aj, fP, a9, P, fQ, b3 int32
	var ba, b4, bb, b5, fR, T, U, V, fS, aH, b6, fT, fU, fV, b7, fW int32
	var fX, y, fY, fZ, aI, aJ, b8, b9, ca, cb, ak, W, cc, cd, f0, f1 int32
	var f2, X, ce, cf, cg, ch, ci, cj, ck, cl, bc, cm, cn, aK, co, cp int32
	var cq, cr, cs, d, e, f, aL, ct, cu, cv, aM, cw, cx, bd, cy, f3 int32
	var cz, E, r, f4, cA, f5, f6, f7, f8, f9, cB, be, cC, bf, bg, cD int32
	var cE, bh, cF, ga, al, cG, gb, bi, cH, aN, cI, gc, cJ, gd, ge, F int32
	var cK, gf, gg, Y, gh, cL, cM, cN, gi, G, cO, gj, gk, gl, cP, gm int32
	var cQ, bj, gn, cR, gp, gq, Z, cS, gr, gs, bk, cT, cU, cV, cW, bl int32
	var cX, cY, gt, cZ, gu, bm, gv, gw, z, gx, gy, c0, gz, gA, gB, gC int32
	var gD, bn, bo, c1, c2, c3, c4, am, c5, bp, c6, gE, gF, gG, bq, c7 int32
	var c8, br, c9, da, gH, db, gI, aO, gJ, gK, bs, gL, gM, aP, gN, gO int32
	var an, ao, gP, dc, dd, bt, gQ, gR, H, gS, gT, bu, bv, de, df, dg int32
	var dh, bw, ap, di, dj, gU, s, dk, dl, aQ, gV, gW, gX, gY, dm, dn int32
	var gZ, g0, bx, by, bz, g1, do, g2, g3, bA, bB, bC, g4, dp, g5, g6 int32
	var dq, dr, ds, g7, dt, du, dv, bD, dw, g8, A, g9, ha, dx, hb, hc int32
	var hd, he, hf, bE, bF, dy, dz, dA, dB, bG, dC, aq, dD, hg, hh, hi int32
	var ar, dE, dF, bH, dG, dH, dI, dJ, hj, hk, hl, hm, aR, hn, ho, B int32
	var hp, hq, dK, hr, hs, ht, hu, hv, bI, bJ, dL, dM, dN, dO, as, dP int32
	var bK, dQ, hw, hx, hy, hz, at, dR, dS, bL, dT, dU, dV, hA, hB, hC int32
	var t, u, v, w, hD, dW, hE, I, hF, hG, bM, bN, dX, dY, dZ, d0 int32
	var au, aa, d1, d2, hH, hI, hJ, av, d3, d4, d5, d6, bO, d7, d8, d9 int32
	var ea, bP, eb, ec, aS, Q, R, aw, ed, hK, hL, ee, hM, aT, hN, ef int32
	var eg, hO, hP, hQ, hR, eh, ei, hS, hT, hU, hV, ej, bQ, ek, el, em int32
	var aU, en, eo, ep, aV, eq, er, es, aW, et, eu, ev, aX, ew, ex, ey int32
	var ez, eA, eB, eC, eD, eE, eF, g, h, i, j, k, eG, o, J, K int32
	var L, p, N, q, ab, aY, eH, eI, eJ, eK, eL, eM, eN, C, bR, hW int32
	var eO, eP, bS, eQ, ax, eR, bT, eS, ay, az, eT, bU, eU, eV, eW, eX int32
	var aZ, eY, eZ, e0, e1, e2, e3, ac, a0, a1, hX, hY, a2, e4, e5, e6 int32
	var e7, e8, e9, bV, S, bW, ad, ae, af, fa, a3, fb, fc, fd, fe, ff int32
	var fg, l, n, a4, fh, fi, ag, aA, O, aB, a5, fj, fk, a6, fl, fm int32
	var hZ, fn, aC, aD, aE, fo, fp, fq, fr, fs, ft, fu, fv, fw, h0, aF int32
	var a7, ah, h1, fx, fy int32
	var bX, bY, bZ int64
	_, _, _, _, _, _ = fV, gl, gB, hd, ht, hY
	D = 0
	fz = m.G0
	b = fz - 128
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fA {
	case 0:
		goto aA
	case 1:
		goto aB
	case 2:
		goto aC
	case 3:
		goto aD
	case 4:
		goto aE
	default:
		fx = b
		fy = D
	}
aF:
	m.G0 = fx + 128
	return fy
f:
	h1 = *(*int32)(unsafe.Add(a, uint32(ah)+124))
	fx = ah
	fy = h1
	goto aF
j:
	*(*int32)(unsafe.Add(a, uint32(aF)+56)) = -1
	Fn5035(m, aF)
	a = m.M
	ah = a7
	goto f
d:
	fv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < fw {
		aF = l0
		a7 = b
		goto j
	}
	h0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h0))) = fw + 1
	aF = l0
	a7 = b
	goto j
R:
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
	goto d
S:
	if aD == 0 {
		goto m
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fo {
		goto m
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fp
	if fp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
m:
	if aC == 0 {
		goto n
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fq {
		goto n
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fr
	if fr != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
n:
	if aE == 0 {
		goto d
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fs {
		goto d
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ft
	if ft != 0 {
		goto d
	}
	fu = aE
	goto R
g:
	a5 = *(*int32)(unsafe.Add(a, uint32(O)+116))
	if a5 == 0 {
		goto o
	}
	fj = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fj {
		goto o
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fk
	if fk != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
o:
	a6 = *(*int32)(unsafe.Add(a, uint32(O)+112))
	if a6 == 0 {
		goto p
	}
	fl = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fl {
		goto p
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fm
	if fm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
p:
	hZ = *(*int32)(unsafe.Add(a, uint32(aA)+88))
	if hZ == 0 {
		aF = ag
		a7 = O
		goto j
	}
	fn = m.G1
	Fn5145(m)
	a = m.M
	Fn5022(m, fn+34400, aB, fn+1866)
	a = m.M
	aF = ag
	a7 = O
	goto j
b:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a4 == 0 {
		ag = l0
		aA = l
		O = b
		aB = n
		goto g
	}
	fh = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fh {
		ag = l0
		aA = l
		O = b
		aB = n
		goto g
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fi
	if fi != 0 {
		ag = l0
		aA = l
		O = b
		aB = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	ag = l0
	aA = l
	O = b
	aB = n
	goto g
q:
	fa = *(*int32)(unsafe.Add(a, uint32(S)+92))
	a3 = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = bW
	if a3 == 0 {
		goto r
	}
	fb = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fb {
		goto r
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fc
	if fc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
r:
	if ae == 0 {
		goto s
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fd {
		goto s
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fe
	if fe != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
s:
	if af == 0 {
		l = S
		n = ad
		goto b
	}
	ff = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ff {
		l = S
		n = ad
		goto b
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fg
	if fg != 0 {
		l = S
		n = ad
		goto b
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	l = S
	n = ad
	goto b
c:
	ab = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aY
	if q == aY {
		goto t
	}
	eH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eH {
		goto t
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eI
	if eI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if p == 0 {
		goto u
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eJ {
		goto u
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eK
	if eK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	if o == 0 {
		goto v
	}
	eL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eL {
		goto v
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eM
	if eM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	eN = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	C = *(*int32)(unsafe.Add(a, uint32(eN)))
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(eN))) = bR
	if C == bR {
		goto aG
	}
	hW = m.G5
	if C != hW {
		goto aH
	}
aG:
	if C == 0 {
		goto w
	}
	eO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eO {
		goto w
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eP
	if eP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	eS = 0
	ay = eS
	az = eS
	eT = bR
aI:
	Fn5140(m, ab, b+108, b+104, b+100)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < eU {
		goto T
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = eV
	if eV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
T:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	aZ = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eT
	if aZ == eW {
		goto x
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eY {
		goto x
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eZ
	if eZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
x:
	if az == 0 {
		goto y
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e0 {
		goto y
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = e1
	if e1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
y:
	if ay == 0 {
		goto z
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < e2 {
		goto z
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = e3
	if e3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
z:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a1 == 0 {
		goto U
	}
	hX = *(*int32)(unsafe.Add(a, uint32(a1)+20))
	if hX == ac {
		goto U
	}
	hY = m.Env.PyException_SetTraceback(m, a1, ac)
	a = m.M
U:
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)+88))
	*(*int32)(unsafe.Add(a, uint32(ab)+88)) = a1
	if a2 == 0 {
		goto A
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < e4 {
		goto A
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = e5
	if e5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
A:
	if a0 == 0 {
		goto B
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e6 {
		goto B
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = e7
	if e7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
B:
	if ac == 0 {
		goto C
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < e8 {
		goto C
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = e9
	if e9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
C:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bV
	S = ab
	bW = J
	ad = K
	ae = L
	af = N
	goto q
a:
	eG = 0
	o = g
	J = h
	K = i
	L = j
	p = eG
	N = k
	q = eG
	goto c
V:
	g = 0
	h = d
	i = eF
	j = e
	k = f
	goto a
W:
	eE = 0
	o = eE
	J = d
	K = eD
	L = e
	p = eE
	N = f
	q = aQ
	goto c
h:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ek {
		goto X
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = el
	if el != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
X:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = em
	aU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aU == em {
		goto D
	}
	en = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < en {
		goto D
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eo
	if eo != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
D:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ep
	aV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aV == ep {
		goto E
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eq {
		goto E
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = er
	if er != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
E:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = es
	aW = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aW == es {
		goto F
	}
	et = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < et {
		goto F
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eu
	if eu != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
F:
	ev = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aX = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = aS
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ew
	if aX == ew {
		goto G
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ex {
		goto G
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ey
	if ey != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
G:
	if Q == 0 {
		goto H
	}
	ez = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ez {
		goto H
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eA
	if eA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
H:
	if R == 0 {
		goto d
	}
	eB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eB {
		goto d
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eC
	if eC == 0 {
		fu = R
		goto R
	}
	goto d
aJ:
	hR = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[62])))
	ei = *(*int32)(unsafe.Add(a, uint32(ed)+76))
	if ei == 0 {
		goto aK
	}
	hS = m.G5
	hT = m.T0[ei].(func(*base.Module, int32, int32, int32) int32)(m, aw, eh, hS)
	a = m.M
	ej = hT
aL:
	if ej != -1 {
		goto h
	}
	g = 0
	h = aS
	i = 65
	j = Q
	k = R
	goto a
aM:
	hO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = hO
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = v
	hP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = hQ
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	ah = b
	goto f
I:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	hK = m.G16
	if ed != hK {
		goto aJ
	}
	hL = m.G5
	ee = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < ee {
		goto aN
	}
	hM = m.G5
	*(*int32)(unsafe.Add(a, uint32(hM))) = ee + 1
aN:
	aT = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	hN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw)+20)) = hN
	if aT == 0 {
		goto h
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ef {
		goto h
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eg
	if eg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	hD = m.G5
	if t == hD {
		aS = u
		Q = v
		R = w
		goto I
	}
	dW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dW {
		I = t
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dW + 1
	hE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	I = hE
aO:
	hF = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hG = m.G21
	if hF == hG {
		goto aP
	}
	au = I
	aa = 0
	d1 = b + 80 | 4
	d2 = -2147483645
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
	hH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hJ
	av = Fn5051(m, au, d1, d2)
	a = m.M
	if aa == 0 {
		goto J
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d3 {
		goto J
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d4
	if d4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
J:
	d5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d5 {
		goto Y
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d6
	if d6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
Y:
	bO = 0
	d7 = 63
	if av == bO {
		g = bO
		h = u
		i = d7
		j = v
		k = w
		goto a
	}
	d8 = Fn5144(m, l0, av, b+124)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d9 {
		goto Z
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ea
	if ea != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
Z:
	if d8 == 1 {
		goto aM
	}
	if d8 != 0 {
		g = bO
		h = u
		i = d7
		j = v
		k = w
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eb = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < eb {
		goto aa
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ec
	if ec != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	aS = u
	Q = v
	R = w
	goto I
ab:
	du = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < du {
		goto ac
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dv
	if dv != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ac:
	if dt == 0 {
		goto aR
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dw {
		A = bD
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dw + 1
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = g8
aS:
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+12))
	if ha != 0 {
		goto aT
	}
	dx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dx + 40660
	hb = m.G13
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_Format(m, hc, dx+57119, b+32)
	a = m.M
	o = 0
	J = d
	K = 59
	L = e
	p = A
	N = f
	q = aQ
	goto c
aE:
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bZ
	dq = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bZ
	ds = *(*int32)(unsafe.Add(a, uint32(c)+60))
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g6
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g7
	if l2 != 0 {
		aS = dq
		Q = dr
		R = ds
		goto I
	}
	g = 0
	h = dq
	i = 63
	j = dr
	k = ds
	goto a
aD:
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bY
	bA = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bY
	bC = *(*int32)(unsafe.Add(a, uint32(c)+60))
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g3
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g2
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g4
	if l2 != 0 {
		goto aU
	}
	g = 0
	h = bA
	i = 61
	j = bB
	k = bC
	goto a
aC:
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bX
	bx = *(*int32)(unsafe.Add(a, uint32(c)+56))
	by = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bX
	bz = *(*int32)(unsafe.Add(a, uint32(c)+60))
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gZ
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g1
	if l2 != 0 {
		goto aV
	}
	g = 0
	h = bx
	i = 59
	j = by
	k = bz
	goto a
k:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aL == 0 {
		goto K
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ct {
		goto K
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cu
	if cu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
K:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cv
	aM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aM == cv {
		goto L
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cw {
		goto L
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = cx
	if cx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
L:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bd
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	f3 = m.G16
	cz = 42
	if cy == bd {
		S = l1
		bW = d
		ad = cz
		ae = e
		af = f
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	r = *(*int32)(unsafe.Add(a, uint32(f3)))
	if E == r {
		goto aW
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(f4)+84))
	if cA&67108864 == 0 {
		goto aX
	}
	f5 = Fn5139(m, E, r)
	a = m.M
	bi = f5
ad:
	if bi == 0 {
		S = l1
		bW = d
		ad = cz
		ae = e
		af = f
		goto q
	}
aW:
	cH = m.G1
	Fn5022(m, cH+34342, 42, cH+1866)
	a = m.M
	Fn5140(m, l1, b+116, b+112, b+120)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cI = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cI {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cI + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aN
	gc = m.G5
	cJ = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < cJ {
		goto aZ
	}
	gd = m.G5
	*(*int32)(unsafe.Add(a, uint32(gd))) = cJ + 1
aZ:
	ge = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ge
	F = 0
	cK = 46
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[63])))
	Y = Fn5019(m, gg)
	a = m.M
	if Y == F {
		g = F
		h = d
		i = cK
		j = e
		k = f
		goto a
	}
	gh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cL = m.Env.PyObject_IsInstance(m, gh, Y)
	a = m.M
	if cL != -1 {
		goto a0
	}
	o = F
	J = d
	K = cK
	L = e
	p = 0
	N = f
	q = Y
	goto c
aB:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 0
	cs = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	if l2 != 0 {
		aC = cq
		aD = cr
		aE = cs
		goto S
	}
	d = cq
	e = cr
	f = cs
	goto k
aA:
	fB = m.G5
	if l2 == fB {
		goto a1
	}
	b0 = 31
	if l2 == 0 {
		l = l1
		n = b0
		goto b
	}
	fC = m.G1
	fD = m.G12
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	m.Env.PyErr_SetString(m, fE, fC+57674)
	a = m.M
	l = l1
	n = b0
	goto b
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	x = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	if x == 0 {
		ag = l0
		aA = l1
		O = b
		aB = 34
		goto g
	}
	a8 = 34
	b1 = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[64])))
	fG = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[65])))
	fH = m.Env.PyDict_SetItem(m, x, fF, fG)
	a = m.M
	if fH < 0 {
		l = l1
		n = a8
		goto b
	}
	b2 = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[66])))
	fJ = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[67])))
	fK = m.Env.PyDict_SetItem(m, x, fI, fJ)
	a = m.M
	if fK < 0 {
		l = l1
		n = a8
		goto b
	}
	ai = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[68])))
	fM = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[69])))
	fN = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[70])))
	fO = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[71])))
	aG = Fn5021(m, ai+751536, 8, fL, c, fM, fN, fO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aG
	if aG == 0 {
		l = l1
		n = a8
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+76)) = x
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aj {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aj + 1
	if aj == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aj
	if aj != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	fP = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	a9 = fP
a2:
	P = *(*int32)(unsafe.Add(a, uint32(a9)))
	if P == 0 {
		goto a3
	}
	fQ = m.G5
	if P != fQ {
		goto a4
	}
a3:
	b3 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if b3 != 0 {
		a9 = b3
		goto a2
	}
	ba = 0
	T = ba
	U = ba
	V = ba
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(fS)+8))
	if aH != 0 {
		goto a6
	}
	b6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b6 + 34857
	fT = m.G13
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_Format(m, fU, b6+57119, b+64)
	a = m.M
	d = T
	e = U
	f = V
	goto k
a4:
	b4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b4 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = b4 + 1
a7:
	bb = *(*int32)(unsafe.Add(a, uint32(P)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < b5 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = b5 + 1
a8:
	fR = m.Env.PyException_GetTraceback(m, P)
	a = m.M
	T = P
	U = bb
	V = fR
	goto a5
a6:
	b7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < b7 {
		y = aH
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = b7 + 1
	fW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+8))
	y = fX
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	fY = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fZ = m.G21
	if fY == fZ {
		goto ba
	}
	ak = y
	W = 0
	cc = b + 80 | 4
	cd = -2147483645
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f2
	X = Fn5051(m, ak, cc, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	if W == 0 {
		goto N
	}
	ce = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ce {
		goto N
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cf
	if cf != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cg = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cg {
		goto ae
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ch
	if ch != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ae:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ci
	if X == ci {
		d = T
		e = U
		f = V
		goto k
	}
	cj = Fn5144(m, l0, X, b+124)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ck {
		goto af
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cl
	if cl != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if cj == 1 {
		goto bc
	}
	if cj != 0 {
		d = T
		e = U
		f = V
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cm = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cm {
		goto ag
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = cn
	if cn != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	aC = T
	aD = U
	aE = V
	goto S
ba:
	aI = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < b8 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = b8 + 1
bd:
	b9 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < b9 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b9 + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aJ
	ca = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ca {
		goto ah
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cb
	if cb != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ah:
	ak = aJ
	W = aI
	cc = b + 80
	cd = 4
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = U
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aK == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	co = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < co {
		goto O
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cp
	if cp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ah = b
	goto f
aX:
	f6 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+84))
	if -1 < f7 {
		goto l
	}
	if -1 < cA {
		goto l
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(E)+84))
	if f8&1073741824 == 0 {
		goto l
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if f9&64 == 0 {
		goto l
	}
	cB = 1
	if E == r {
		al = cB
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(E)+172))
	if be == 0 {
		goto bf
	}
	cC = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if 1 <= cC {
		goto bg
	}
	cG = 0
bh:
	bi = cG
	goto ad
l:
	gb = m.Env.PyErr_GivenExceptionMatches(m, E, r)
	a = m.M
	bi = gb
	goto ad
i:
	cG = al
	goto bh
bf:
	bh = E
bi:
	if bh == 0 {
		goto bj
	}
	cF = *(*int32)(unsafe.Add(a, uint32(bh)+128))
	if cF != r {
		bh = cF
		goto bi
	}
	al = cB
	goto i
bg:
	bf = be + 16
	bg = cC + -1
bk:
	cD = *(*int32)(unsafe.Add(a, uint32(bf)))
	cE = base.B2i32(cD == r)
	if cD == r {
		al = cE
		goto i
	}
	if bg != 0 {
		bf = bf + 4
		bg = bg + -1
		goto bk
	}
	al = cE
	goto i
bj:
	ga = m.G18
	al = base.B2i32(r == ga)
	goto i
a0:
	cM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cM {
		goto ai
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cN
	if cN != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ai:
	if cL == 0 {
		goto P
	}
	gi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(gi)+20))
	if G != 0 {
		goto bl
	}
	cO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cO + 14858
	gj = m.G13
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_Format(m, gk, cO+57119, b+48)
	a = m.M
	g = F
	h = d
	i = 47
	j = e
	k = f
	goto a
aj:
	gu = m.G5
	if cZ != gu {
		goto Q
	}
	bm = 50
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[72])))
	z = Fn5019(m, gw)
	a = m.M
	if z == 0 {
		g = F
		h = d
		i = bm
		j = e
		k = f
		goto a
	}
	gx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+16))
	if gy != 0 {
		goto bm
	}
	c0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c0 + 14874
	gz = m.G13
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = m.Env.PyErr_Format(m, gA, c0+57119, b)
	a = m.M
	o = F
	J = d
	K = bm
	L = e
	p = z
	N = f
	q = 0
	goto c
P:
	gt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cZ = gt
	goto aj
bl:
	cP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cP {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cP + 1
bn:
	gm = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[73])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gn = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if cR == 0 {
		goto bo
	}
	gp = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, bj, cQ)
	a = m.M
	Z = gp
bp:
	cS = 47
	if Z != 0 {
		goto bq
	}
	o = F
	J = d
	K = cS
	L = e
	p = G
	N = f
	q = 0
	goto c
bo:
	gq = m.Env.PyObject_GetAttr(m, bj, cQ)
	a = m.M
	Z = gq
	goto bp
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	bk = m.Env.PyObject_VectorcallMethod(m, gs, b+80, int32(-2147483646), int32(0))
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cT {
		goto ak
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cU
	if cU != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ak:
	cV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cV {
		goto al
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cW
	if cW != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
al:
	if bk == 0 {
		eF = cS
		goto V
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bk
	cX = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cX {
		cZ = bk
		goto aj
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = cY
	if cY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	goto P
am:
	gI = m.G5
	if db != gI {
		goto br
	}
	aO = 0
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn5057(m, gJ, aO, aO, aO)
	a = m.M
	g = aO
	h = d
	i = 53
	j = e
	k = f
	goto a
Q:
	gH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	db = gH
	goto am
bm:
	gC = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gD = m.G21
	if gC == gD {
		goto bs
	}
	am = z
	c5 = b + 84
	bp = 0
	c6 = -2147483646
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bp
	gE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gG
	bq = Fn5051(m, am, c5, c6)
	a = m.M
	Fn5009(m, bp)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c7 {
		goto an
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c8
	if c8 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
an:
	if bq == 0 {
		eF = bm
		goto V
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bq
	c9 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < c9 {
		db = bq
		goto am
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = da
	if da != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	goto Q
bs:
	bn = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(z)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < c1 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = c1 + 1
bu:
	c2 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < c2 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = c2 + 1
bv:
	c3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c3 {
		goto ao
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c4
	if c4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ao:
	am = bn
	c5 = b + 80
	bp = bo
	c6 = 3
	goto bt
br:
	gK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if gK == 0 {
		goto bw
	}
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gM
	aP = 56
	gN = m.G6
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	an = Fn5051(m, gO, b+84, -2147483647)
	a = m.M
	if an == bs {
		g = bs
		h = d
		i = aP
		j = e
		k = f
		goto a
	}
	ao = 0
	gP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn5057(m, an, ao, ao, gP)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dc {
		g = ao
		h = d
		i = aP
		j = e
		k = f
		goto a
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dd
	if dd != 0 {
		g = ao
		h = d
		i = aP
		j = e
		k = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	g = ao
	h = d
	i = aP
	j = e
	k = f
	goto a
bw:
	bt = 58
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[76])))
	H = Fn5019(m, gR)
	a = m.M
	if H == 0 {
		g = F
		h = d
		i = bt
		j = e
		k = f
		goto a
	}
	gS = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gT = m.G21
	if gS == gT {
		goto bx
	}
	bw = 0
	ap = H
	di = b + 84
	dj = -2147483647
by:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bw
	gU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gU
	s = Fn5051(m, ap, di, dj)
	a = m.M
	Fn5009(m, bw)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dk {
		goto ap
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dl
	if dl != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ap:
	aQ = 0
	if s == aQ {
		eD = bt
		goto W
	}
	gV = m.G9
	if s == gV {
		goto aq
	}
	gW = m.G10
	if s == gW {
		goto aq
	}
	gX = m.G5
	if s != gX {
		goto bz
	}
aq:
	gY = m.G9
	dt = base.B2i32(s == gY)
	goto ab
bx:
	bu = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(H)+12))
	de = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < de {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = de + 1
bA:
	df = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < df {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = df + 1
bB:
	dg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dg {
		goto ar
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dh
	if dh != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ar:
	bw = bv
	ap = bu
	di = b + 80
	dj = 2
	goto by
bz:
	dm = 0
	dn = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if dm <= dn {
		dt = dn
		goto ab
	}
	o = dm
	J = d
	K = bt
	L = e
	p = 0
	N = f
	q = s
	goto c
aV:
	do = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < do {
		t = l2
		u = bx
		v = by
		w = bz
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = do + 1
	t = l2
	u = bx
	v = by
	w = bz
	goto e
aU:
	dp = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dp {
		t = l2
		u = bA
		v = bB
		w = bC
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dp + 1
	t = l2
	u = bA
	v = bB
	w = bC
	goto e
aR:
	aR = 61
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[77])))
	B = Fn5019(m, ho)
	a = m.M
	if B == 0 {
		eD = aR
		goto W
	}
	hp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+12))
	if hq != 0 {
		goto bC
	}
	dK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dK + 40660
	hr = m.G13
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_Format(m, hs, dK+57119, b+16)
	a = m.M
	o = B
	J = d
	K = aR
	L = e
	p = 0
	N = f
	q = aQ
	goto c
aT:
	he = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hf = m.G21
	if he == hf {
		goto bD
	}
	bG = 0
	dC = b + 84
	aq = A
	dD = -2147483646
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bG
	hg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hi
	ar = Fn5051(m, aq, dC, dD)
	a = m.M
	Fn5009(m, bG)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dE {
		goto as
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dF
	if dF != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
as:
	bH = 0
	dG = 59
	if ar == bH {
		g = bH
		h = d
		i = dG
		j = e
		k = f
		goto a
	}
	dH = Fn5144(m, l0, ar, b+124)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dI {
		goto at
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dJ
	if dJ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
at:
	if dH == 1 {
		goto bF
	}
	if dH != 0 {
		g = bH
		h = d
		i = dG
		j = e
		k = f
		goto a
	}
	hj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	t = hj
	u = d
	v = e
	w = f
	goto e
bD:
	bE = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dy {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dy + 1
bG:
	dz = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dz {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dz + 1
bH:
	dA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dA {
		goto au
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dB
	if dB != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
au:
	bG = bF
	dC = b + 80
	aq = bE
	dD = 3
	goto bE
bF:
	hk = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = hk
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = e
	hl = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = hm
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	ah = b
	goto f
bC:
	hu = *(*int32)(unsafe.Add(a, uint32(B)+4))
	hv = m.G21
	if hu == hv {
		goto bI
	}
	as = B
	dP = b + 80 | 4
	bK = 0
	dQ = -2147483645
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bK
	hw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+12))
	hz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hz
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hy
	at = Fn5051(m, as, dP, dQ)
	a = m.M
	Fn5009(m, bK)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dR {
		goto av
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dS
	if dS != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
av:
	bL = 0
	if at == bL {
		g = bL
		h = d
		i = aR
		j = e
		k = f
		goto a
	}
	dT = Fn5144(m, l0, at, b+124)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dU {
		goto aw
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dV
	if dV != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aw:
	if dT == 1 {
		goto bK
	}
	if dT != 0 {
		g = bL
		h = d
		i = aR
		j = e
		k = f
		goto a
	}
	hA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	t = hA
	u = d
	v = e
	w = f
	goto e
bI:
	bI = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < dL {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dL + 1
bL:
	dM = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < dM {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = dM + 1
bM:
	dN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dN {
		goto ax
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dO
	if dO != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ax:
	as = bI
	dP = b + 80
	bK = bJ
	dQ = 4
	goto bJ
bK:
	hB = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = hB
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = e
	hC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hC
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	ah = b
	goto f
aP:
	bM = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(I)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < dX {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = dX + 1
bN:
	dY = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dY {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = dY + 1
bO:
	dZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dZ {
		goto ay
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d0
	if d0 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ay:
	au = bM
	aa = bN
	d1 = b + 80
	d2 = 4
	goto aQ
aK:
	hU = m.G5
	hV = m.Env.PyObject_SetAttr(m, aw, eh, hU)
	a = m.M
	ej = hV
	goto aL
aH:
	bS = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eQ {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = eQ + 1
bP:
	ax = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ax != 0 {
		goto bQ
	}
	bT = 0
az:
	ay = bT
	az = bS
	eT = C
	goto aI
bQ:
	eR = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eR {
		bT = ax
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = eR + 1
	bT = ax
	goto az
}
func Fn5606(m *base.Module, l0 int32) int32 {
	a := m.M
	var eO, d, eP, bq, eQ, eR, eS, br, bs, aD, aS, bt, bu, bv, bw, bx int32
	var by, aT, eT, eU, eV, eW, aU, bz, aV, bA, eX, bB, aW, eY, bC, eZ int32
	var bD, bE, bF, bG, bH, bI, bJ, aX, r, aj, bK, bL, aY, e0, e1, S int32
	var aE, N, e2, e3, bM, bN, e4, bO, bP, aZ, ak, e5, e6, a0, aF, a1 int32
	var a2, aG, aH, a3, aI, a4, a5, e7, e8, bQ, bR, aJ, e9, aK, bS, bT int32
	var fa, bU, bV, fb, al, bW, fc, bX, fd, bY, fe, bZ, ff, b0, b1, b2 int32
	var a6, fg, fh, fi, b3, fj, b4, am, b5, b6, b7, b8, fk, fl, a7, fm int32
	var fn, fo, b9, ca, cb, cc, cd, ce, cf, fp, fq, fr, fs, a8, ft, cg int32
	var ch, ci, a9, cj, ck, ba, cl, cm, cn, co, fu, fv, fw, bb, fx, fy int32
	var fz, fA, bc, fB, fC, cp, fD, fE, s, bd, fF, cq, fG, fH, fI, fJ int32
	var fK, A, fL, be, fM, fN, T, cr, fO, fP, fQ, cs, ct, aL, fR, fS int32
	var U, cu, fT, fU, fV, cv, cw, aM, fW, cx, fX, e, an, cy, cz, cA int32
	var cB, B, cC, V, cD, fY, fZ, f0, cE, cF, W, cG, f1, f2, f3, cH int32
	var cI, X, cJ, f4, f5, f6, cK, cL, Y, cM, f7, f8, f9, cN, cO, Z int32
	var cP, ga, gb, gc, cQ, cR, cS, cT, bf, gd, ge, gf, C, cU, cV, aN int32
	var cW, aa, cX, gg, gh, gi, cY, cZ, ab, c0, gj, gk, gl, c1, c2, c3 int32
	var c4, aO, gm, gn, ac, c5, gp, gq, gr, c6, c7, c8, gs, gt, O, c9 int32
	var gu, da, ad, db, gv, gw, gx, dc, dd, de, df, dg, gy, gz, ao, dh int32
	var gA, gB, ae, di, dj, dk, dl, gC, gD, gE, dm, dn, do, gF, gG, ap int32
	var dp, gH, gI, af, dq, dr, ds, dt, gJ, gK, gL, du, dv, x, dw, bg int32
	var dx, gM, gN, gO, dy, dz, gP, gQ, gR, bh, aq, gS, gT, gU, gV, E int32
	var gW, ar, dA, dB, gX, gY, gZ, dC, dD, g, dE, as, dF, g0, g1, g2 int32
	var dG, dH, g3, g4, g5, dI, dJ, g6, g7, g8, dK, dL, g9, ha, hb, dM int32
	var at, hc, hd, he, hf, F, hg, au, av, dN, hh, hi, hj, dO, dP, hk int32
	var hl, f, dQ, aP, t, dR, dS, D, dT, dU, hm, G, hn, ho, dV, dW int32
	var hp, hq, P, hr, dX, hs, ht, hu, dY, dZ, d0, d1, d2, d3, d4, d5 int32
	var d6, d7, y, d8, bi, d9, hv, hw, hx, ea, eb, hy, hz, hA, aQ, aw int32
	var hB, hC, hD, hE, H, hF, ax, ec, ed, hG, hH, hI, ee, ef, z, eg int32
	var bj, eh, hJ, hK, hL, ei, ej, hM, hN, hO, ek, ay, hP, hQ, hR, hS int32
	var I, hT, az, el, em, hU, hV, hW, en, eo, ag, ep, eq, hX, hY, hZ int32
	var er, es, ah, ai, u, v, w, et, i, h, j, k, l, eu, ev, n int32
	var o, p, q, ew, ex, aA, aB, aC, J, K, L, ey, ez, Q, R, eA int32
	var eB, eC, bk, bl, eD, eE, h0, h1, h2, bm, bn, eF, eG, eH, eI, b int32
	var c, h3, eJ, h4, h5, bo, eK, aR, h6, eL, eM, h7, h8, h9, ia, ib int32
	var ic, eN, bp int32
	var id, ie, ig int64
	_, _, _, _, _, _ = eX, gW, hg, hr, hF, hT
	eO = m.G0
	d = eO - 256
	m.G0 = d
	eP = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[78])))
	if bq == 0 {
		goto ab
	}
	if bq != l0 {
		goto ac
	}
	bp = 0
r:
	m.G0 = d + 256
	return bp
ab:
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < br {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = br + 1
ad:
	bs = m.G1
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[78]))) = l0
	aD = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[79]))) = aD
	aS = 0
	if aD != 0 {
		goto ae
	}
	b = aS
	c = 1
a:
	h3 = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[78])))
	if eJ == 0 {
		goto af
	}
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[79])))
	if b^1|base.B2i32(h5 == 0) != 0 {
		aR = eJ
		goto ag
	}
	bo = m.G1
	Fn5623(m, bo+3421, c, bo+752)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[78])))
	if eK == 0 {
		goto f
	}
	aR = eK
ag:
	h6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[78]))) = 0
	eL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eL {
		goto f
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eM
	if eM != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
f:
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[78])))
	if ic != 0 {
		goto ah
	}
	eN = -1
ai:
	bp = eN
	goto r
ac:
	eQ = m.G1
	eR = m.G6
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	m.Env.PyErr_SetString(m, eS, eQ+98528)
	a = m.M
	bp = -1
	goto r
ae:
	bt = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bt {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bt + 1
aj:
	bu = m.G1
	bv = m.Env.PyImport_AddModuleRef(m, bu+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[80]))) = bv
	if bv == 0 {
		b = aS
		c = 1
		goto a
	}
	bw = m.G1
	bx = m.Env.PyImport_AddModuleRef(m, bw+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[81]))) = bx
	if bx == 0 {
		b = aS
		c = 1
		goto a
	}
	by = 0
	aT = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[78])))
	eU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[80])))
	eV = m.Env.PyObject_SetAttrString(m, eT, aT+84169, eU)
	a = m.M
	if !(by <= eV) {
		b = by
		c = 1
		goto a
	}
	eW = m.G7
	aU = *(*int32)(unsafe.Add(a, uint32(eW)))
	if aU&-65536 == 51314688 {
		goto ak
	}
	bz = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(aU) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(aU)>>(uint(bz)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	aV = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aV + 3426
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aV + 46433
	bA = d + 48
	eX = m.Env.PyOS_snprintf(m, bA, int32(200), aV+68343, d+bz)
	a = m.M
	bB = 1
	aW = 0
	eY = m.Env.PyErr_WarnEx(m, aW, bA, bB)
	a = m.M
	if eY < aW {
		b = aW
		c = bB
		goto a
	}
ak:
	bC = 0
	eZ = m.G1
	bD = m.Env.PyTuple_New(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[82]))) = bD
	if bD == 0 {
		b = bC
		c = 1
		goto a
	}
	bE = 0
	bF = m.G1
	bG = m.Env.PyBytes_FromStringAndSize(m, bF+104833, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[83]))) = bG
	if bG == 0 {
		b = bE
		c = 1
		goto a
	}
	bH = 0
	bI = m.G1
	bJ = m.Env.PyUnicode_FromStringAndSize(m, bI+104833, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[84]))) = bJ
	if bJ == 0 {
		b = bH
		c = 1
		goto a
	}
	aX = 0
	r = m.Env.PyBytes_FromStringAndSize(m, aX, int32(998))
	a = m.M
	if r == aX {
		b = aX
		c = 1
		goto a
	}
	aj = r + 16
	bK = 0
	bL = bK
	aY = bK
al:
	e0 = m.G1
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(e0+425584+aY))))
	S = bL
	aE = e1 | 65280
	N = aY + 1
am:
	if aE&1 == 0 {
		goto an
	}
	e2 = m.G1
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(e2+425584+N))))
	*(*uint8)(unsafe.Add(a, uint32(aj+S))) = uint8(e3)
	bM = 1
	aG = S + bM
	aH = N + bM
ao:
	if 998 <= uint32(aG) {
		goto ap
	}
	if aE&512 == 0 {
		bL = aG
		aY = aH
		goto al
	}
	S = aG
	aE = int32(uint32(aE) >> 1)
	N = aH
	goto am
ap:
	if aH != 754 {
		goto aq
	}
	a3 = 0
	aI = a3
	a4 = a3
	a5 = a3
ar:
	e7 = m.G1
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(e7+425248+aI))))
	bQ = e8 & 127
	bR = 0
	aJ = m.Env.PyUnicode_DecodeUTF8(m, aj+a4, bQ, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aJ
	if aJ == bR {
		aK = aJ
		goto s
	}
	if uint32(a5) < 16 {
		aK = aJ
		goto s
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aK = e9
s:
	if aK != 0 {
		goto as
	}
	bS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bS {
		goto j
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bT
	if bT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	b = 0
	c = 1
	goto a
an:
	bN = N + 2
	e4 = m.G1
	bO = e4 + 425584 + N
	bP = int32(*(*int8)(unsafe.Add(a, uint32(bO))))
	aZ = bP & 255
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(bO+1))))
	if bP <= -1 {
		goto at
	}
	a0 = bN
	aF = ak
	a1 = aZ
t:
	a2 = aF + 3
	if a2 == 0 {
		goto au
	}
	base.MemoryCopy(m, aj+S, aj+(S-(a1+aF))+-3, a2)
au:
	aG = a2 + S
	aH = a0
	goto ao
at:
	if !(base.I32_extend8_s(ak) < 0) {
		a0 = bN
		aF = ak & 31
		a1 = ak<<2&384 + aZ
		goto t
	}
	e5 = m.G1
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(e5+425584+N+2))))
	a0 = N + 3
	aF = e6
	a1 = ak<<7&16256 + aZ
	goto t
u:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	b = eH
	c = eI
	goto a
aq:
	h0 = m.G1
	h1 = m.G6
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	m.Env.PyErr_SetString(m, h2, h0+67512)
	a = m.M
	bm = 0
	bn = 1
	eF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eF {
		b = bm
		c = bn
		goto a
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eG
	if eG != 0 {
		b = bm
		c = bn
		goto a
	}
	eH = bm
	eI = bn
	goto u
av:
	fb = m.G1
	al = aj + bU
	bW = m.Env.PyBytes_FromStringAndSize(m, al, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[85]))) = bW
	if bW == 0 {
		goto h
	}
	fc = m.G1
	bX = m.Env.PyBytes_FromStringAndSize(m, al+8, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[86]))) = bX
	if bX == 0 {
		goto h
	}
	fd = m.G1
	bY = m.Env.PyBytes_FromStringAndSize(m, al+15, int32(30))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[87]))) = bY
	if bY == 0 {
		goto h
	}
	fe = m.G1
	bZ = m.Env.PyBytes_FromStringAndSize(m, al+45, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[88]))) = bZ
	if bZ == 0 {
		goto h
	}
	ff = m.G1
	b0 = m.Env.PyBytes_FromStringAndSize(m, al+54, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[89]))) = b0
	if b0 == 0 {
		goto h
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b1 {
		goto v
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b2
	if b2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	a6 = 140
aw:
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg+923956+a6)))
	fi = m.Env.PyObject_Hash(m, fh)
	a = m.M
	if fi == -1 {
		goto j
	}
	b3 = a6 + 4
	if b3 != 496 {
		a6 = b3
		goto aw
	}
	fj = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = fj
	b4 = 1
	am = m.Env.PyTuple_Pack(m, b4, d)
	a = m.M
	if am == 0 {
		goto ax
	}
	b5 = m.G1
	b6 = Fn5607(m, 0, b5+759008, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[90]))) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b7 {
		a7 = b6
		goto ay
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = b8
	if b8 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
az:
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[90])))
	a7 = fl
ay:
	if a7 != 0 {
		b9 = a7
		goto w
	}
ax:
	fm = m.Env.PyErr_Occurred(m)
	a = m.M
	if fm == 0 {
		goto aA
	}
	b = 1
	c = b4
	goto a
as:
	fa = m.G1
	*(*int32)(unsafe.Add(a, uint32(fa+923956+aI+140))) = aK
	bU = a4 + bQ
	bV = a5 + 1
	if bV != 84 {
		aI = aI + 4
		a4 = bU
		a5 = bV
		goto ar
	}
	goto av
h:
	bk = 0
	bl = 1
	eD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eD {
		b = bk
		c = bl
		goto a
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eE
	if eE == 0 {
		eH = bk
		eI = bl
		goto u
	}
	b = bk
	c = bl
	goto a
w:
	ca = m.G1
	cb = 0
	cc = Fn5607(m, b9, ca+759096, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[91]))) = cc
	if cc == cb {
		goto aB
	}
	cd = m.G1
	ce = 0
	cf = Fn5607(m, ce, cd+759116, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[92]))) = cf
	if cf != 0 {
		goto aC
	}
aB:
	fp = m.Env.PyErr_Occurred(m)
	a = m.M
	if fp != 0 {
		goto b
	}
aC:
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq != 0 {
		goto b
	}
	fr = m.Env.PyErr_Occurred(m)
	a = m.M
	if fr != 0 {
		goto b
	}
	fs = m.Env.PyErr_Occurred(m)
	a = m.M
	if fs != 0 {
		goto b
	}
	a8 = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[90])))
	cg = 0
	ch = Fn5607(m, ft, a8+759696, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[93]))) = ch
	if ch == cg {
		goto k
	}
	ci = m.G1
	a9 = 0
	cj = Fn5607(m, a9, ci+759716, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[94]))) = cj
	if cj == a9 {
		goto k
	}
	ck = m.G1
	ba = 0
	cl = Fn5607(m, ba, ck+759736, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[95]))) = cl
	if cl == ba {
		goto k
	}
	cm = m.G1
	cn = 0
	co = Fn5607(m, cn, cm+759756, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[96]))) = co
	if co != 0 {
		goto aD
	}
k:
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu != 0 {
		goto b
	}
aD:
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[97])))
	if fw == 0 {
		goto aE
	}
	bb = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[78])))
	fy = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[98])))
	fz = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[99])))
	fA = m.Env.PyObject_SetAttr(m, fx, fy, fz)
	a = m.M
	if fA < 0 {
		goto b
	}
aE:
	bc = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bc == 0 {
		goto b
	}
	fB = m.G1
	fC = m.Env.PyDict_GetItemString(m, bc, fB+3426)
	a = m.M
	if fC != 0 {
		goto aF
	}
	cp = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[78])))
	fE = m.Env.PyDict_SetItemString(m, bc, cp+3426, fD)
	a = m.M
	if fE < 0 {
		goto b
	}
aF:
	s = m.G1
	bd = m.G11
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[100]))) = bd
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[101]))) = bd
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[102]))) = bd
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[103]))) = s + 924420
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[104]))) = s + 924352
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[105]))) = s + 924328
	fF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = fF
	id = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = id
	cq = m.Env.PyTuple_FromArray(m, d+48, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[108]))) = cq
	if cq == 0 {
		goto b
	}
	fG = Fn5608(m)
	a = m.M
	if fG < 0 {
		goto b
	}
	fH = Fn5609(m)
	a = m.M
	if fH < 0 {
		goto b
	}
	fI = Fn5610(m)
	a = m.M
	if fI < 0 {
		goto b
	}
	fJ = Fn5611(m)
	a = m.M
	if fJ < 0 {
		goto b
	}
	fK = Fn5612(m)
	a = m.M
	if fK < 0 {
		goto b
	}
	A = 1
	fL = Fn5613(m)
	a = m.M
	if 0 <= fL {
		goto aG
	}
	b = A
	c = 1
	goto a
aA:
	fn = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[90])))
	b9 = fo
	goto w
b:
	eC = 1
	b = eC
	c = eC
	goto a
aG:
	be = 0
	fM = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[109])))
	T = Fn5614(m, fN, be, be)
	a = m.M
	if T == 0 {
		b = A
		c = 3
		goto a
	}
	cr = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[79])))
	fP = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[109])))
	fQ = m.Env.PyDict_SetItem(m, fO, fP, T)
	a = m.M
	if 0 <= fQ {
		goto aH
	}
	u = 3
	v = T
	w = be
d:
	et = 0
	i = u
	h = v
	j = w
	k = et
	l = et
c:
	eu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eu {
		goto x
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ev
	if ev != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if k == 0 {
		aA = i
		aB = j
		aC = l
		goto l
	}
	n = i
	o = j
	p = k
	q = l
e:
	ew = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ew {
		aA = n
		aB = o
		aC = q
		goto l
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ex
	if ex != 0 {
		aA = n
		aB = o
		aC = q
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	aA = n
	aB = o
	aC = q
l:
	if aC == 0 {
		Q = aA
		R = aB
		goto m
	}
	J = aA
	K = aB
	L = aC
i:
	ey = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ey {
		Q = J
		R = K
		goto m
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ez
	if ez != 0 {
		Q = J
		R = K
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	Q = J
	R = K
m:
	if R == 0 {
		b = A
		c = Q
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eA {
		b = A
		c = Q
		goto a
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eB
	if eB != 0 {
		b = A
		c = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	b = A
	c = Q
	goto a
aH:
	cs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cs {
		goto y
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ct
	if ct != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
y:
	aL = 0
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[110])))
	U = Fn5614(m, fS, aL, aL)
	a = m.M
	if U == 0 {
		b = A
		c = 4
		goto a
	}
	cu = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[79])))
	fU = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[110])))
	fV = m.Env.PyDict_SetItem(m, fT, fU, U)
	a = m.M
	if !(0 <= fV) {
		u = 4
		v = U
		w = aL
		goto d
	}
	cv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cv {
		goto z
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cw
	if cw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
z:
	aM = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = fW
	ie = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = ig
	cx = 5
	fX = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[114])))
	e = Fn5614(m, fX, d+48, cx)
	a = m.M
	if e == 0 {
		b = A
		c = cx
		goto a
	}
	an = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[115])))
	cz = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[113])))
	cA = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[116])))
	cB = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[112])))
	B = 5
	cC = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[111])))
	V = Fn5615(m, e, cC)
	a = m.M
	if V == 0 {
		u = B
		v = e
		w = aL
		goto d
	}
	cD = 0
	fY = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[79])))
	f0 = m.Env.PyDict_SetItem(m, fZ, cC, V)
	a = m.M
	if !(cD <= f0) {
		i = B
		h = e
		j = cD
		k = V
		l = 0
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cE {
		goto A
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cF
	if cF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
A:
	W = Fn5615(m, e, cB)
	a = m.M
	if W == 0 {
		ah = B
		ai = e
		goto g
	}
	cG = 0
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[79])))
	f3 = m.Env.PyDict_SetItem(m, f2, cB, W)
	a = m.M
	if cG <= f3 {
		goto aI
	}
	i = B
	h = e
	j = cG
	k = W
	l = 0
	goto c
g:
	u = ah
	v = ai
	w = 0
	goto d
aI:
	cH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cH {
		goto B
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cI
	if cI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
B:
	X = Fn5615(m, e, cA)
	a = m.M
	if X == 0 {
		ah = B
		ai = e
		goto g
	}
	cJ = 0
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[79])))
	f6 = m.Env.PyDict_SetItem(m, f5, cA, X)
	a = m.M
	if !(cJ <= f6) {
		i = B
		h = e
		j = cJ
		k = X
		l = 0
		goto c
	}
	cK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cK {
		goto C
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cL
	if cL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
C:
	Y = Fn5615(m, e, cz)
	a = m.M
	if Y == 0 {
		ah = B
		ai = e
		goto g
	}
	cM = 0
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[79])))
	f9 = m.Env.PyDict_SetItem(m, f8, cz, Y)
	a = m.M
	if !(cM <= f9) {
		i = B
		h = e
		j = cM
		k = Y
		l = 0
		goto c
	}
	cN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cN {
		goto D
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cO
	if cO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
D:
	Z = Fn5615(m, e, cy)
	a = m.M
	if Z == 0 {
		ah = B
		ai = e
		goto g
	}
	cP = 0
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[79])))
	gc = m.Env.PyDict_SetItem(m, gb, cy, Z)
	a = m.M
	if !(cP <= gc) {
		i = B
		h = e
		j = cP
		k = Z
		l = 0
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cQ {
		goto E
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cR
	if cR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
E:
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cS {
		goto F
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cT
	if cT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	bf = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[119])))
	C = Fn5614(m, gf, d+48, 2)
	a = m.M
	if C == 0 {
		b = A
		c = 6
		goto a
	}
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[118])))
	aN = 6
	cW = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[117])))
	aa = Fn5615(m, C, cW)
	a = m.M
	if aa == 0 {
		ah = aN
		ai = C
		goto g
	}
	cX = 0
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[79])))
	gi = m.Env.PyDict_SetItem(m, gh, cW, aa)
	a = m.M
	if !(cX <= gi) {
		i = aN
		h = C
		j = cX
		k = aa
		l = 0
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cY {
		goto G
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cZ
	if cZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
G:
	ab = Fn5615(m, C, cV)
	a = m.M
	if ab == 0 {
		ah = aN
		ai = C
		goto g
	}
	c0 = 0
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[79])))
	gl = m.Env.PyDict_SetItem(m, gk, cV, ab)
	a = m.M
	if !(c0 <= gl) {
		i = aN
		h = C
		j = c0
		k = ab
		l = 0
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c1 {
		goto H
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c2
	if c2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
H:
	c3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c3 {
		goto I
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c4
	if c4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
I:
	aO = 0
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[120])))
	ac = Fn5614(m, gn, aO, aO)
	a = m.M
	if ac == 0 {
		b = A
		c = 8
		goto a
	}
	c5 = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[79])))
	gq = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[121])))
	gr = m.Env.PyDict_SetItem(m, gp, gq, ac)
	a = m.M
	if !(0 <= gr) {
		u = 8
		v = ac
		w = aO
		goto d
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c6 {
		goto J
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c7
	if c7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
J:
	c8 = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[123])))
	O = Fn5614(m, gt, d+48, 1)
	a = m.M
	if O == 0 {
		b = 1
		c = 10
		goto a
	}
	c9 = 10
	gu = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[122])))
	ad = Fn5615(m, O, da)
	a = m.M
	if ad == 0 {
		u = c9
		v = O
		w = aO
		goto d
	}
	db = 0
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[79])))
	gx = m.Env.PyDict_SetItem(m, gw, da, ad)
	a = m.M
	if !(db <= gx) {
		i = c9
		h = O
		j = db
		k = ad
		l = 0
		goto c
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dc {
		goto K
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dd
	if dd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
K:
	de = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < de {
		goto L
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = df
	if df != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
L:
	dg = 12
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[117])))
	ao = Fn5616(m, gz)
	a = m.M
	if ao == 0 {
		b = 1
		c = dg
		goto a
	}
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dh
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = gB
	ae = Fn5617(m, ao, d+52, -2147483647, dh)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < di {
		goto M
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dj
	if dj != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
M:
	if ae == 0 {
		b = 1
		c = dg
		goto a
	}
	dk = 0
	dl = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[79])))
	gD = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[124])))
	gE = m.Env.PyDict_SetItem(m, gC, gD, ae)
	a = m.M
	if !(dk <= gE) {
		u = 12
		v = ae
		w = dk
		goto d
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dm {
		goto N
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dn
	if dn != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
N:
	do = 13
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[118])))
	ap = Fn5616(m, gG)
	a = m.M
	if ap == 0 {
		b = 1
		c = do
		goto a
	}
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dp
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = gI
	af = Fn5617(m, ap, d+52, -2147483647, dp)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dq {
		goto O
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dr
	if dr != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
O:
	if af == 0 {
		b = 1
		c = do
		goto a
	}
	ds = 0
	dt = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[79])))
	gK = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[125])))
	gL = m.Env.PyDict_SetItem(m, gJ, gK, af)
	a = m.M
	if !(ds <= gL) {
		u = 13
		v = af
		w = ds
		goto d
	}
	du = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < du {
		goto P
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dv
	if dv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
P:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		b = 1
		c = 16
		goto a
	}
	dw = 0
	bg = 16
	dx = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[126])))
	gN = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[127])))
	gO = m.Env.PyDict_SetItem(m, x, gM, gN)
	a = m.M
	if gO < dw {
		u = bg
		v = x
		w = dw
		goto d
	}
	dy = 0
	dz = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[128])))
	gQ = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[129])))
	gR = m.Env.PyDict_SetItem(m, x, gP, gQ)
	a = m.M
	if gR < dy {
		u = bg
		v = x
		w = dy
		goto d
	}
	bh = 0
	aq = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[130])))
	gT = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[131])))
	gU = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[79])))
	gV = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[132])))
	E = Fn5618(m, aq+758944, 8, gS, bh, gT, gU, gV)
	a = m.M
	if E == bh {
		u = bg
		v = x
		w = bh
		goto d
	}
	gW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+76)) = x
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ar {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ar + 1
	if ar == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ar
	if ar != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	dA = 0
	dB = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[79])))
	gY = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[130])))
	gZ = m.Env.PyDict_SetItem(m, gX, gY, E)
	a = m.M
	if !(dA <= gZ) {
		n = 16
		o = 0
		p = E
		q = dA
		goto e
	}
	dC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dC {
		goto Q
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dD
	if dD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		b = 1
		c = 32
		goto a
	}
	dE = 0
	as = 32
	dF = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[133])))
	g1 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[134])))
	g2 = m.Env.PyDict_SetItem(m, g, g0, g1)
	a = m.M
	if !(dE <= g2) {
		n = as
		o = 0
		p = g
		q = dE
		goto e
	}
	dG = 0
	dH = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[126])))
	g4 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[135])))
	g5 = m.Env.PyDict_SetItem(m, g, g3, g4)
	a = m.M
	if !(dG <= g5) {
		n = as
		o = 0
		p = g
		q = dG
		goto e
	}
	dI = 0
	dJ = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[136])))
	g7 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[137])))
	g8 = m.Env.PyDict_SetItem(m, g, g6, g7)
	a = m.M
	if !(dI <= g8) {
		n = as
		o = 0
		p = g
		q = dI
		goto e
	}
	dK = 0
	dL = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[128])))
	ha = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[125])))
	hb = m.Env.PyDict_SetItem(m, g, g9, ha)
	a = m.M
	if !(dK <= hb) {
		n = as
		o = 0
		p = g
		q = dK
		goto e
	}
	dM = 0
	at = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[138])))
	hd = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[131])))
	he = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[79])))
	hf = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[139])))
	F = Fn5618(m, at+758960, 8, hc, dM, hd, he, hf)
	a = m.M
	if F == 0 {
		n = as
		o = 0
		p = g
		q = dM
		goto e
	}
	hg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+76)) = g
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = au + 1
	if au == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	av = 0
	dN = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[79])))
	hi = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[138])))
	hj = m.Env.PyDict_SetItem(m, hh, hi, F)
	a = m.M
	if !(av <= hj) {
		u = 32
		v = F
		w = av
		goto d
	}
	dO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dO {
		goto R
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dP
	if dP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	hk = m.G16
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hl
	f = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if f == 0 {
		b = 1
		c = 37
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dQ {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dQ + 1
aJ:
	aP = 37
	t = Fn5619(m, f)
	a = m.M
	if t == 0 {
		i = aP
		h = f
		j = av
		k = f
		l = 0
		goto c
	}
	dR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dR {
		goto S
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dS
	if dS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	D = Fn5620(m, t)
	a = m.M
	if D == 0 {
		i = aP
		h = f
		j = av
		k = 0
		l = t
		goto c
	}
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[140])))
	hm = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[131])))
	G = Fn5621(m, D, t, dU, dU, hm)
	a = m.M
	if G == 0 {
		i = aP
		h = f
		j = av
		k = D
		l = t
		goto c
	}
	if t == f {
		goto aK
	}
	hn = m.G1
	ho = m.Env.PyDict_SetItemString(m, G, hn+84701, f)
	a = m.M
	if ho < 0 {
		dY = aP
		dZ = f
		goto T
	}
aK:
	dV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dV {
		goto U
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dW
	if dW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	hp = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[140])))
	P = Fn5622(m, D, hq, t, G)
	a = m.M
	if P != 0 {
		goto aL
	}
	n = 37
	o = G
	p = D
	q = t
	goto e
aM:
	d0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d0 {
		goto V
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d1
	if d1 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
V:
	d2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d2 {
		goto W
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d3
	if d3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
W:
	d4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d4 {
		goto X
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d5
	if d5 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
X:
	d6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d6 {
		goto Y
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d7
	if d7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Y:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y != 0 {
		goto aN
	}
	b = 1
	c = 41
	goto a
T:
	i = dY
	h = dZ
	j = G
	k = D
	l = t
	goto c
aL:
	hr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	dX = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[79])))
	ht = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[140])))
	hu = m.Env.PyDict_SetItem(m, hs, ht, P)
	a = m.M
	if 0 <= hu {
		goto aM
	}
	dY = 37
	dZ = P
	goto T
aN:
	d8 = 0
	bi = 41
	d9 = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[141])))
	hw = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[142])))
	hx = m.Env.PyDict_SetItem(m, y, hv, hw)
	a = m.M
	if hx < d8 {
		J = bi
		K = d8
		L = y
		goto i
	}
	ea = 0
	eb = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[128])))
	hz = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[125])))
	hA = m.Env.PyDict_SetItem(m, y, hy, hz)
	a = m.M
	if hA < ea {
		J = bi
		K = ea
		L = y
		goto i
	}
	aQ = 0
	aw = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[143])))
	hC = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[131])))
	hD = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[79])))
	hE = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[144])))
	H = Fn5618(m, aw+758976, aQ, hB, aQ, hC, hD, hE)
	a = m.M
	if H == aQ {
		J = bi
		K = aQ
		L = y
		goto i
	}
	hF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+76)) = y
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ax + 1
	if ax == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ax
	if ax != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	ec = 0
	ed = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[79])))
	hH = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[143])))
	hI = m.Env.PyDict_SetItem(m, hG, hH, H)
	a = m.M
	if !(ec <= hI) {
		n = 41
		o = 0
		p = H
		q = ec
		goto e
	}
	ee = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ee {
		goto Z
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ef
	if ef != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Z:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		b = 1
		c = 51
		goto a
	}
	eg = 0
	bj = 51
	eh = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[141])))
	hK = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[145])))
	hL = m.Env.PyDict_SetItem(m, z, hJ, hK)
	a = m.M
	if !(eg <= hL) {
		n = bj
		o = 0
		p = z
		q = eg
		goto e
	}
	ei = 0
	ej = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[128])))
	hN = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[146])))
	hO = m.Env.PyDict_SetItem(m, z, hM, hN)
	a = m.M
	if !(ei <= hO) {
		n = bj
		o = 0
		p = z
		q = ei
		goto e
	}
	ek = 0
	ay = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[147])))
	hQ = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[131])))
	hR = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[79])))
	hS = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[148])))
	I = Fn5618(m, ay+758992, 8, hP, ek, hQ, hR, hS)
	a = m.M
	if I == 0 {
		n = bj
		o = ek
		p = z
		q = 0
		goto e
	}
	hT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+76)) = z
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = az + 1
	if az == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = az
	if az != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	el = 0
	em = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[79])))
	hV = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[147])))
	hW = m.Env.PyDict_SetItem(m, hU, hV, I)
	a = m.M
	if !(el <= hW) {
		J = 51
		K = el
		L = I
		goto i
	}
	en = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < en {
		goto aa
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eo
	if eo != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aa:
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag == 0 {
		goto b
	}
	ep = 0
	eq = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[79])))
	hY = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[149])))
	hZ = m.Env.PyDict_SetItem(m, hX, hY, ag)
	a = m.M
	if !(ep <= hZ) {
		J = 1
		K = ep
		L = ag
		goto i
	}
	er = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < er {
		goto f
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = es
	if es != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto f
af:
	h7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h7 != 0 {
		goto f
	}
	h8 = m.G1
	h9 = m.G3
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	m.Env.PyErr_SetString(m, ia, h8+3421)
	a = m.M
	goto f
ah:
	eN = 0
	goto ai
}
func Fn6714(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ak, eB, b, c, eC, eD, a8, bL, eE, eF, eG, G, a9, bM, bN, eH int32
	var eI, eJ, al, eK, eL, eM, eN, aK, bO, am, ba, A, bb, bP, bQ, eO int32
	var eP, eQ, bc, bR, eR, eS, eT, an, eU, eV, eW, eX, aL, ao, bS, H int32
	var bd, bT, bU, eY, eZ, e0, ap, e1, e2, e3, e4, aq, bV, ar, be, e5 int32
	var I, bW, e6, e7, e8, bX, e9, bY, fa, fb, bZ, as, b0, b1, b2, b3 int32
	var fc, bf, T, fd, b4, bg, b5, bh, b6, fe, b7, b8, b9, ff, ca, fg int32
	var fh, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, g, h int32
	var i, co, bi, fi, J, cp, fj, fk, fl, cq, bj, fm, fn, aa, cr, cs int32
	var ct, cu, cv, cw, cx, cy, fo, aM, cz, cA, fp, bk, cB, fq, fr, cC int32
	var fs, ft, fu, s, bl, aN, fv, at, fw, fx, bm, fy, fz, fA, B, fB int32
	var fC, fD, fE, fF, fG, bn, cD, cE, au, cF, cG, av, cH, fH, fI, cI int32
	var fJ, cJ, fK, fL, aO, bo, cK, cL, cM, fM, cN, fN, fO, t, bp, fP int32
	var aw, fQ, fR, bq, fS, fT, fU, C, fV, fW, fX, fY, fZ, f0, br, cO int32
	var cP, ax, cQ, cR, cS, f1, aP, cT, f2, f3, f4, cU, f5, f6, D, f7 int32
	var f8, ab, ac, cV, cW, bs, bt, cX, cY, aQ, K, U, aR, f9, ad, cZ int32
	var c0, c1, c2, ga, c3, c4, c5, c6, aS, c7, c8, bu, c9, da, db, dc int32
	var dd, ay, gb, gc, aT, de, gd, ge, gf, df, dg, gg, gh, dh, gi, gj int32
	var gk, V, bv, di, gl, gm, dj, dk, dl, dm, gn, gp, aU, L, bw, bx int32
	var dn, gq, gr, gs, az, gt, gu, gv, gw, aV, do, aA, by, gx, gy, E int32
	var aW, dp, gz, gA, gB, dq, dr, gC, gD, ds, gE, gF, gG, N, aX, gH int32
	var ae, gI, gJ, aY, aZ, dt, du, dv, dw, aB, dx, dy, bz, gK, gL, W int32
	var dz, bA, dA, dB, dC, dD, dE, dF, dG, dH, a0, dI, af, dJ, gM, gN int32
	var gO, dK, bB, bC, aC, dL, gP, gQ, bD, X, dM, dN, gR, dO, bE, gS int32
	var dP, gT, gU, dQ, bF, dR, dS, gV, bG, dT, gW, dU, bH, dV, l, n int32
	var o, p, k, gX, O, gY, aD, ag, dW, ah, dX, aE, a1, dY, gZ, g0 int32
	var P, g1, dZ, g2, d0, g3, g4, ai, d1, d2, g5, d3, d4, Q, d5, d6 int32
	var aF, d7, g6, g7, g8, g9, ha, d8, hb, d9, hc, hd, j, Y, he, hf int32
	var hg, hh, ea, bI, hi, hj, a2, hk, hl, aG, aj, eb, ec, ed, Z, ee int32
	var hm, a3, ef, hn, ho, hp, hq, eg, hr, eh, hs, ht, F, aH, bJ, u int32
	var aI, hu, hv, ei, ej, q, r, ek, el, em, en, v, w, d, e, f int32
	var a4, eo, ep, x, y, z, a5, eq, er, R, aJ, S, a6, es, et, eu int32
	var ev, ew, ex, hw, ey, bK, a7, hx, ez, eA int32
	_, _, _, _, _, _, _, _ = e8, fl, f4, gf, gB, gO, g8, hp
	ak = 0
	eB = m.G0
	b = eB - 160
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ak
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch eC {
	case 0:
		goto ah
	case 1:
		goto ai
	case 2:
		goto aj
	default:
		ez = b
		eA = ak
	}
ak:
	m.G0 = ez + 160
	return eA
m:
	hx = *(*int32)(unsafe.Add(a, uint32(a7)+156))
	ez = a7
	eA = hx
	goto ak
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6535(m, l0)
	a = m.M
	a7 = bK
	goto m
g:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if a6 == 0 {
		goto o
	}
	es = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < es {
		goto o
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = et
	if et != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
o:
	if S == 0 {
		goto p
	}
	eu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eu {
		goto p
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ev
	if ev != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
p:
	if R == 0 {
		goto q
	}
	ew = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ew {
		goto q
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ex
	if ex != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
q:
	hw = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if hw == 0 {
		bK = b
		goto n
	}
	Fn6705(m, 0)
	a = m.M
	ey = m.G1
	Fn6522(m, ey+4901, aJ, ey+2465)
	a = m.M
	bK = b
	goto n
e:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if a5 == 0 {
		R = x
		aJ = y
		S = z
		goto g
	}
	eq = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eq {
		R = x
		aJ = y
		S = z
		goto g
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = er
	if er != 0 {
		R = x
		aJ = y
		S = z
		goto g
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	R = x
	aJ = y
	S = z
	goto g
a:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if a4 == 0 {
		x = d
		y = e
		z = f
		goto e
	}
	eo = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eo {
		x = d
		y = e
		z = f
		goto e
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ep
	if ep != 0 {
		x = d
		y = e
		z = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	x = d
	y = e
	z = f
	goto e
d:
	d = v
	e = w
	f = 0
	goto a
B:
	en = 0
	x = en
	y = em
	z = en
	goto e
C:
	d = 0
	e = ek
	f = el
	goto a
b:
	gX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn6492(m, gX)
	a = m.M
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = O
	Fn6492(m, l)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn6492(m, gY)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aD
	if aD == O {
		aE = O
		a1 = O
		goto r
	}
	ag = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ag
	dW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dW + 1
al:
	ah = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ah
	if ah != 0 {
		goto am
	}
	aE = ag
	a1 = 0
r:
	dY = 166
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[150])))
	P = Fn6511(m, g0)
	a = m.M
	if P == 0 {
		q = dY
		r = O
		goto c
	}
	g1 = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[151])))
	g2 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(g2)+72))
	if d0 == 0 {
		goto an
	}
	g3 = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, P, dZ)
	a = m.M
	ai = g3
ao:
	if ai != 0 {
		goto ap
	}
	q = dY
	r = P
c:
	Fn6707(m, l1, o, n, p)
	a = m.M
	ek = q
	el = r
	goto C
D:
	co = l2
	bi = cn
E:
	switch bi {
	case 0:
		goto aq
	default:
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = co
	Fn6492(m, fp)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cB = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	fq = m.G11
	fr = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[152])))
	if cB == fq {
		goto ar
	}
	fs = m.G33
	if cB != fs {
		goto as
	}
ar:
	ft = Fn6704(m, bk, cC)
	a = m.M
	s = ft
at:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = s
	bl = 159
	aN = 0
	if s == aN {
		l = aN
		n = g
		o = h
		p = i
		k = bl
		goto b
	}
	fv = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[153])))
	fw = m.G5
	if at != fw {
		goto au
	}
	fx = m.G5
	if s != fx {
		goto i
	}
	au = 1
j:
	cF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cF {
		goto F
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cG
	if cG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	av = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cH = *(*int32)(unsafe.Add(a, uint32(av)+4))
	fH = m.G33
	fI = m.G11
	cI = base.B2i32(cH == fI) | base.B2i32(cH == fH)
	if au == 0 {
		goto av
	}
	fJ = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[154])))
	if cI == 0 {
		goto aw
	}
	fK = Fn6704(m, av, cJ)
	a = m.M
	aO = fK
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aO
	if aO != 0 {
		goto ay
	}
	l = aN
	n = g
	o = h
	p = i
	k = 160
	goto b
G:
	cn = 0
	g = ck
	h = cl
	i = cm
	goto D
aj:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 0
	ci = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cj
	if l2 != 0 {
		ck = cg
		cl = ch
		cm = ci
		goto G
	}
	l = cj
	n = cg
	o = ch
	p = ci
	k = 163
	goto b
ai:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 0
	cd = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ce
	if l2 != 0 {
		goto az
	}
	l = ce
	n = cb
	o = cc
	p = cd
	k = 158
	goto b
ah:
	eD = m.G5
	if l2 == eD {
		goto aA
	}
	a8 = 0
	bL = 112
	if l2 == a8 {
		v = a8
		w = bL
		goto d
	}
	eE = m.G1
	eF = m.G12
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	m.Env.PyErr_SetString(m, eG, eE+57674)
	a = m.M
	v = a8
	w = bL
	goto d
aA:
	G = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = G
	if G == 0 {
		em = 113
		goto B
	}
	a9 = 0
	bM = 113
	bN = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[155])))
	eI = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[156])))
	eJ = m.Env.PyDict_SetItem(m, G, eH, eI)
	a = m.M
	if eJ < a9 {
		v = a9
		w = bM
		goto d
	}
	al = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[157])))
	eL = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[158])))
	eM = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[159])))
	eN = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[160])))
	aK = Fn6519(m, al+776616, 8, eK, c, eL, eM, eN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aK
	bO = 0
	if aK == bO {
		d = a9
		e = bM
		f = bO
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+76)) = G
	am = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < am {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = am + 1
	if am == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aK
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ba
	A = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = A
	bb = 132
	if A == ba {
		v = ba
		w = bb
		goto d
	}
	bP = 0
	bQ = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[161])))
	eP = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[156])))
	eQ = m.Env.PyDict_SetItem(m, A, eO, eP)
	a = m.M
	if eQ < bP {
		v = bP
		w = bb
		goto d
	}
	bc = 0
	bR = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[155])))
	eS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[162])))
	eT = m.Env.PyDict_SetItem(m, A, eR, eS)
	a = m.M
	if eT < bc {
		d = bc
		e = bb
		f = bc
		goto a
	}
	an = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[163])))
	eV = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[158])))
	eW = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[159])))
	eX = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[164])))
	aL = Fn6519(m, an+776632, 8, eU, c, eV, eW, eX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aL
	if aL == 0 {
		em = 132
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+76)) = A
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ao {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ao + 1
	if ao == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aL
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bS
	H = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = H
	if H == 0 {
		x = 0
		y = 144
		z = bS
		goto e
	}
	bd = 0
	bT = 144
	bU = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[155])))
	eZ = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[162])))
	e0 = m.Env.PyDict_SetItem(m, H, eY, eZ)
	a = m.M
	if e0 < bd {
		v = bd
		w = bT
		goto d
	}
	ap = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[165])))
	e2 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[158])))
	e3 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[159])))
	e4 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[166])))
	aq = Fn6519(m, ap+776648, 8, e1, c, e2, e3, e4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aq
	bV = 0
	if aq == bV {
		d = bd
		e = bT
		f = bV
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+76)) = H
	ar = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ar {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ar + 1
	if ar == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aq
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = be
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e5)+56))
	if I == 0 {
		bW = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = bW + 34070
		e6 = m.G13
		e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
		e8 = m.Env.PyErr_Format(m, e7, bW+57119, b)
		a = m.M
		d = be
		e = 153
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = I
	bX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bX {
		bY = aq
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bX + 1
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bY = e9
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bY
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = I
	bZ = 0
	as = m.Env.PyObject_VectorcallMethod(m, fb, b+128, int32(-2147483646), bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = as
	b0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b0 {
		goto H
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b1
	if b1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if as == 0 {
		x = 0
		y = 153
		z = bZ
		goto e
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < b2 {
		goto I
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = b3
	if b3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	fc = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bf = fc
aC:
	T = *(*int32)(unsafe.Add(a, uint32(bf)))
	if T == 0 {
		goto aD
	}
	fd = m.G5
	if T != fd {
		goto aE
	}
aD:
	b4 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if b4 != 0 {
		bf = b4
		goto aC
	}
	bg = 0
	b7 = bg
	b8 = bg
	b9 = bg
aF:
	ff = m.G5
	ca = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < ca {
		goto aG
	}
	fg = m.G5
	*(*int32)(unsafe.Add(a, uint32(fg))) = ca + 1
aG:
	fh = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fh
	ck = b7
	cl = b8
	cm = b9
	goto G
aE:
	b5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b5 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = b5 + 1
aH:
	bh = *(*int32)(unsafe.Add(a, uint32(T)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < b6 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = b6 + 1
aI:
	fe = m.Env.PyException_GetTraceback(m, T)
	a = m.M
	b7 = T
	b8 = bh
	b9 = fe
	goto aF
az:
	cf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cf {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cf + 1
aJ:
	cn = 1
	g = cb
	h = cc
	i = cd
	goto D
v:
	dV = 0
	d = dV
	e = bH
	f = dV
	goto a
J:
	L = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = L
	bw = 184
	if L == 0 {
		bH = bw
		goto v
	}
	bx = 0
	dn = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[155])))
	gr = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[168])))
	gs = m.Env.PyDict_SetItem(m, L, gq, gr)
	a = m.M
	if gs < bx {
		v = bx
		w = bw
		goto d
	}
	az = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[169])))
	gu = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[158])))
	gv = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[159])))
	gw = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[170])))
	aV = Fn6519(m, az+776664, 8, gt, c, gu, gv, gw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aV
	do = 0
	if aV == do {
		d = bx
		e = bw
		f = do
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+76)) = L
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aA {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aA + 1
	if aA == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aA
	if aA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aV
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = by
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[171])))
	E = Fn6511(m, gy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = E
	if E != 0 {
		goto aK
	}
	R = by
	aJ = 196
	S = 0
	goto g
aL:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aT != 0 {
		goto aM
	}
	de = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = de + 62189
	gd = m.G38
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_Format(m, ge, de+7505, b+96)
	a = m.M
	df = 0
	d = df
	e = 182
	f = df
	goto a
aN:
	co = fo
	bi = 1
	goto E
aq:
	fi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(fi)+24))
	if J == 0 {
		cp = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = cp + 42198
		fj = m.G13
		fk = *(*int32)(unsafe.Add(a, uint32(fj)))
		fl = m.Env.PyErr_Format(m, fk, cp+57119, b+48)
		a = m.M
		l = 0
		n = g
		o = h
		p = i
		k = 158
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = J
	cq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cq {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cq + 1
aO:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bj
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = J
	aa = m.Env.PyObject_VectorcallMethod(m, fn, b+128, int32(-2147483647), bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aa
	cr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cr {
		goto K
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cs
	if cs != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
K:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ct
	cu = 158
	if aa == ct {
		l = bj
		n = g
		o = h
		p = i
		k = cu
		goto b
	}
	cv = Fn6702(m, l0, aa, b+156)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cw {
		goto L
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cx
	if cx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
L:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cy
	if cv == 1 {
		goto aP
	}
	if cv != 0 {
		l = cy
		n = g
		o = h
		p = i
		k = cu
		goto b
	}
	fo = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	goto aN
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = h
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aM == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cz = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cz {
		goto x
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = cA
	if cA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	a7 = b
	goto m
as:
	fu = m.Env.PyObject_GetItem(m, bk, cC)
	a = m.M
	s = fu
	goto at
aQ:
	bi = 0
	goto E
aR:
	Fn6492(m, h)
	a = m.M
	Fn6492(m, g)
	a = m.M
	Fn6492(m, i)
	a = m.M
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[173])))
	if gc != 0 {
		goto aL
	}
	goto J
h:
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	goto aQ
M:
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
	ay = dc
	goto h
av:
	fM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[152])))
	if cI == 0 {
		goto aS
	}
	fN = Fn6704(m, av, cN)
	a = m.M
	t = fN
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = t
	bp = 162
	if t == 0 {
		l = aN
		n = g
		o = h
		p = i
		k = bp
		goto b
	}
	fP = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[174])))
	fQ = m.G5
	if aw != fQ {
		goto aU
	}
	fR = m.G5
	if t != fR {
		goto k
	}
	ax = 1
l:
	cQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cQ {
		goto N
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cR
	if cR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cS
	if ax == cS {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(f1)+48))
	if aP != 0 {
		goto aV
	}
	cT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cT + 65224
	f2 = m.G13
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_Format(m, f3, cT+57119, b+112)
	a = m.M
	l = 0
	n = g
	o = h
	p = i
	k = 163
	goto b
aw:
	fL = m.Env.PyObject_GetItem(m, av, cJ)
	a = m.M
	aO = fL
	goto ax
aW:
	l = s
	n = g
	o = h
	p = i
	k = bl
	goto b
aX:
	fC = m.G9
	if B == fC {
		goto O
	}
	fD = m.G10
	if B == fD {
		goto O
	}
	fE = m.G5
	if B != fE {
		goto aY
	}
O:
	fF = m.G9
	bn = base.B2i32(B == fF)
aZ:
	cD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cD {
		goto P
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cE
	if cE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
P:
	if bn < 0 {
		goto aW
	}
	au = bn
	goto j
a0:
	if s == at {
		au = 1
		goto j
	}
	fB = m.Env.PyUnicode_Equal(m, s, at)
	a = m.M
	au = base.B2i32(fB != 0)
	goto j
i:
	B = m.Env.PyObject_RichCompare(m, s, at, int32(2))
	a = m.M
	if B != 0 {
		goto aX
	}
	l = s
	n = g
	o = h
	p = i
	k = bl
	goto b
au:
	bm = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fy = m.G29
	if bm == fy {
		goto i
	}
	fz = m.G28
	if bm != fz {
		goto a1
	}
	if s == at {
		au = 1
		goto j
	}
	goto i
a1:
	fA = m.G27
	if bm == fA {
		goto a0
	}
	goto i
aY:
	fG = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	bn = fG
	goto aZ
ay:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aO
	cK = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cK {
		ay = b + 148
		goto h
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = cL
	cM = b + 148
	if cL == 0 {
		dc = cM
		dd = bo
		goto M
	}
	ay = cM
	goto h
aS:
	fO = m.Env.PyObject_GetItem(m, av, cN)
	a = m.M
	t = fO
	goto aT
aV:
	cU = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cU {
		D = aP
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cU + 1
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+48))
	D = f6
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = D
	f7 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	f8 = m.G21
	if f7 == f8 {
		goto a3
	}
	aQ = -2147483647
	K = 0
	U = D
	aR = b + 132
y:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f9
	ad = Fn6515(m, U, aR, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ad
	if K == 0 {
		goto z
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cZ {
		goto z
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c0
	if c0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c1 {
		goto Q
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c2
	if c2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	if ad != 0 {
		goto a4
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b)+148))
	l = ga
	n = g
	o = h
	p = i
	k = 163
	goto b
a5:
	l = t
	n = g
	o = h
	p = i
	k = bp
	goto b
a6:
	fW = m.G9
	if C == fW {
		goto R
	}
	fX = m.G10
	if C == fX {
		goto R
	}
	fY = m.G5
	if C != fY {
		goto a7
	}
R:
	fZ = m.G9
	br = base.B2i32(C == fZ)
a8:
	cO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cO {
		goto S
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cP
	if cP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
S:
	if br < 0 {
		goto a5
	}
	ax = br
	goto l
a9:
	if t == aw {
		ax = 1
		goto l
	}
	fV = m.Env.PyUnicode_Equal(m, t, aw)
	a = m.M
	ax = base.B2i32(fV != 0)
	goto l
k:
	C = m.Env.PyObject_RichCompare(m, t, aw, int32(2))
	a = m.M
	if C != 0 {
		goto a6
	}
	l = t
	n = g
	o = h
	p = i
	k = bp
	goto b
aU:
	bq = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fS = m.G29
	if bq == fS {
		goto k
	}
	fT = m.G28
	if bq != fT {
		goto ba
	}
	if t == aw {
		ax = 1
		goto l
	}
	goto k
ba:
	fU = m.G27
	if bq == fU {
		goto a9
	}
	goto k
a7:
	f0 = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	br = f0
	goto a8
a3:
	ab = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cV {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cV + 1
bb:
	cW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cW {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cW + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ac
	bs = 2
	bt = b + 128
	cX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cX {
		aQ = bs
		K = ab
		U = ac
		aR = bt
		goto y
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cY
	if cY != 0 {
		aQ = bs
		K = ab
		U = ac
		aR = bt
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	aQ = bs
	K = ab
	U = ac
	aR = bt
	goto y
a4:
	c3 = Fn6702(m, l0, ad, b+156)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c4 {
		goto T
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c5
	if c5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
T:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c6
	if c3 == 1 {
		goto bd
	}
	if c3 != 0 {
		l = c6
		n = g
		o = h
		p = i
		k = 163
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+156))
	c9 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < c9 {
		ay = b + 156
		goto h
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = da
	db = b + 156
	if da != 0 {
		ay = db
		goto h
	}
	dc = db
	dd = bu
	goto M
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = h
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aS == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < c7 {
		goto A
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = c8
	if c8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	a7 = b
	goto m
aM:
	dg = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	gg = m.G11
	gh = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[152])))
	if dg == gg {
		goto be
	}
	gi = m.G33
	if dg != gi {
		goto bf
	}
be:
	gj = Fn6704(m, aT, dh)
	a = m.M
	V = gj
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = V
	bv = 182
	if V == 0 {
		bH = bv
		goto v
	}
	di = 0
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[175])))
	dj = Fn6715(m, V, gm)
	a = m.M
	if dj < di {
		v = di
		w = bv
		goto d
	}
	dk = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dk {
		goto U
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dl
	if dl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
U:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dm
	if dj != 0 {
		goto J
	}
	gn = m.G40
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	aU = 0
	Fn6558(m, gp, aU, aU, aU)
	a = m.M
	d = dm
	e = bv
	f = aU
	goto a
bf:
	gk = m.Env.PyObject_GetItem(m, aT, dh)
	a = m.M
	V = gk
	goto bg
aK:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aW == 0 {
		dp = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = dp + 62189
		gz = m.G38
		gA = *(*int32)(unsafe.Add(a, uint32(gz)))
		gB = m.Env.PyErr_Format(m, gA, dp+7505, b+64)
		a = m.M
		dq = 0
		d = dq
		e = 196
		f = dq
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	gC = m.G11
	gD = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[176])))
	if dr == gC {
		goto bh
	}
	gE = m.G33
	if dr != gE {
		goto bi
	}
bh:
	gF = Fn6704(m, aW, ds)
	a = m.M
	N = gF
bj:
	aX = 196
	if N == 0 {
		bH = aX
		goto v
	}
	gH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = Fn6716(m, gH)
	a = m.M
	if ae == 0 {
		v = N
		w = aX
		goto d
	}
	gI = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gJ = m.G21
	if gI == gJ {
		goto bk
	}
	aB = E
	dx = -2147483648
	dy = b + 128 | 4
	bz = 0
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bz
	gK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gK
	gL = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[177])))
	if W == 0 {
		d = N
		e = aX
		f = ae
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dz {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = dz + 1
bm:
	bA = m.Env.PyObject_Vectorcall(m, aB, dy, dx, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bA
	Fn6492(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	dA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dA {
		goto V
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dB
	if dB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
V:
	dC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dC {
		goto W
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dD
	if dD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
W:
	dE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dE {
		goto X
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dF
	if dF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
X:
	dG = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dG {
		goto Y
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dH
	if dH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
Y:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a0
	if bA == a0 {
		d = a0
		e = aX
		f = a0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bA
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dI
	af = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if af != 0 {
		goto bn
	}
	dJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dJ + 62189
	gM = m.G38
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = m.Env.PyErr_Format(m, gN, dJ+7505, b+80)
	a = m.M
	d = dI
	e = 197
	f = 0
	goto a
bi:
	gG = m.Env.PyObject_GetItem(m, aW, ds)
	a = m.M
	N = gG
	goto bj
bk:
	aY = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dt {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = dt + 1
bo:
	du = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < du {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = du + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aZ
	dv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dv {
		goto Z
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dw
	if dw != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Z:
	aB = aZ
	dx = 1
	dy = b + 128
	bz = aY
	goto bl
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = af
	dK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dK {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dK + 1
bq:
	bB = 0
	bC = 197
	aC = m.Env.PyList_New(m, bB)
	a = m.M
	if aC == bB {
		v = bB
		w = bC
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = af
	dL = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aC
	bD = 0
	X = m.Env.PyObject_VectorcallMethod(m, gQ, b+128, int32(-2147483645), bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = X
	Fn6492(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bD
	dM = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dM {
		goto aa
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dN
	if dN != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aa:
	if X == 0 {
		ek = bC
		el = bD
		goto C
	}
	gR = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[180])))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gS = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(gS)+76))
	if dP == 0 {
		goto br
	}
	gT = m.T0[dP].(func(*base.Module, int32, int32, int32) int32)(m, bE, dO, X)
	a = m.M
	dQ = gT
bs:
	bF = 0
	if dQ < bF {
		d = bF
		e = bC
		f = bF
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dR {
		goto ab
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dS
	if dS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ab:
	gV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dT = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dT {
		dU = bG
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dT + 1
	gW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dU = gW
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dU
	Fn6492(m, gV)
	a = m.M
	bK = b
	goto n
br:
	gU = m.Env.PyObject_SetAttr(m, bE, dO, X)
	a = m.M
	dQ = gU
	goto bs
am:
	dX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dX {
		aE = ag
		a1 = ah
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dX + 1
	aE = ag
	a1 = ah
	goto r
an:
	g4 = m.Env.PyObject_GetAttr(m, P, dZ)
	a = m.M
	ai = g4
	goto ao
ap:
	d1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d1 {
		goto ac
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d2
	if d2 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ac:
	g5 = Fn6559(m, aE, ai)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d3 {
		goto ad
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = d4
	if d4 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ad:
	Fn6553(m, l1, aE, aD, a1)
	a = m.M
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Q
	if g5 == 0 {
		q = k
		r = Q
		goto c
	}
	d5 = m.G1
	Fn6522(m, d5+4847, k, d5+2465)
	a = m.M
	Fn6703(m, l1, b+152, b+144, b+148)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(d6)+8))
	if aF == 0 {
		d7 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = d7 + 68490
		g6 = m.G13
		g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
		g8 = m.Env.PyErr_Format(m, g7, d7+57119, b+16)
		a = m.M
		q = 167
		r = Q
		goto c
	}
	g9 = m.G5
	if aF == g9 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(d6)+16)) = 1
	ha = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[181])))
	hb = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(hb)+72))
	if d9 == 0 {
		goto bv
	}
	hc = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, aF, d8)
	a = m.M
	j = hc
bw:
	Y = 179
	if j == 0 {
		q = Y
		r = Q
		goto c
	}
	he = m.G9
	if j == he {
		goto ae
	}
	hf = m.G10
	if j == hf {
		goto ae
	}
	hg = m.G5
	if j != hg {
		goto bx
	}
ae:
	hh = m.G9
	ed = base.B2i32(j == hh)
by:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if ed != 0 {
		goto bz
	}
	if 1073741823 < Z {
		goto af
	}
	ee = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ee
	if ee != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	hm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(hm)+8))
	if a3 != 0 {
		goto bA
	}
	ef = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ef + 68490
	hn = m.G13
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = m.Env.PyErr_Format(m, ho, ef+57119, b+32)
	a = m.M
	q = Y
	r = Q
	goto c
bu:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bI
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hj
	a2 = 180
	hk = m.G6
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	aG = Fn6515(m, hl, b+132, -2147483647)
	a = m.M
	if aG == bI {
		q = a2
		r = bI
		goto c
	}
	aj = 0
	Fn6558(m, aG, aj, aj, aj)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eb {
		q = a2
		r = aj
		goto c
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ec
	if ec != 0 {
		q = a2
		r = aj
		goto c
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	q = a2
	r = aj
	goto c
bv:
	hd = m.Env.PyObject_GetAttr(m, aF, d8)
	a = m.M
	j = hd
	goto bw
bx:
	ea = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= ea {
		ed = ea
		goto by
	}
	q = Y
	r = j
	goto c
f:
	aI = 0
	hu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+8))
	Fn6558(m, hv, aI, aI, u)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ei {
		q = Y
		r = aI
		goto c
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ej
	if ej != 0 {
		q = Y
		r = aI
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	q = Y
	r = aI
	goto c
ag:
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	u = bJ
	goto f
bA:
	hq = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[183])))
	hr = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(hr)+72))
	if eh == 0 {
		goto bB
	}
	hs = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, a3, eg)
	a = m.M
	F = hs
bC:
	if F == 0 {
		q = Y
		r = Q
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aH {
		u = F
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aH + 1
	if aH == 1073741823 {
		u = F
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aH
	if aH != 0 {
		u = F
		goto f
	}
	bJ = F
	goto ag
bz:
	if 1073741823 < Z {
		u = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Z + 1
	if Z == 1073741823 {
		u = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z == 0 {
		bJ = j
		goto ag
	}
	u = j
	goto f
bB:
	ht = m.Env.PyObject_GetAttr(m, a3, eg)
	a = m.M
	F = ht
	goto bC
}
func Fn7180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, et, b, c, eu, ev, bq, ew, ex, ey, aK, br, ez, eA, bs, eB int32
	var eC, eD, i, eE, P, eF, eG, aL, eH, eI, eJ, bt, s, eK, eL, eM int32
	var eN, eO, aM, bu, bv, eP, Q, bw, bx, D, by, eQ, eR, eS, eT, eU int32
	var G, bz, bA, bB, bC, bD, am, bE, bF, aN, bG, bH, bI, bJ, eV, t int32
	var aO, bK, eW, eX, eY, bL, eZ, e0, e1, R, e2, e3, e4, e5, an, S int32
	var T, bM, e6, e7, e8, e9, fa, bN, U, bO, bP, bQ, aP, bR, bS, fb int32
	var fc, fd, fe, bT, ff, fg, ao, fh, fi, fj, bU, H, bV, bW, fk, fl int32
	var A, fm, fn, aQ, aR, bX, bY, bZ, b0, V, aS, b1, b2, fo, b3, b4 int32
	var b5, W, fp, b6, aT, fq, b7, fr, fs, k, b8, ft, fu, fv, fw, b9 int32
	var ca, cb, fx, fy, fz, fA, fB, fC, cc, fD, fE, fF, fG, fH, fI, cd int32
	var fJ, fK, fL, fM, fN, fO, ce, fP, fQ, fR, fS, fT, fU, cf, cg, ch int32
	var ap, fV, fW, u, fX, ci, aU, fY, cj, fZ, f0, I, f1, f2, aV, aW int32
	var ck, cl, cm, cn, co, aX, X, cp, f3, f4, Y, cq, cr, cs, ct, aY int32
	var cu, cv, cw, aZ, f5, f6, f7, f8, f9, ga, gb, cx, a0, gc, cy, gd int32
	var ge, J, cz, cA, gf, aq, cB, gg, gh, cC, gi, gj, cD, ar, gk, gl int32
	var v, gm, cE, a1, gn, cF, gp, gq, K, gr, gs, a2, a3, cG, cH, cI int32
	var cJ, cK, Z, a4, cL, l, cM, cN, cO, cP, as, gt, gu, gv, gw, cQ int32
	var cR, cS, cT, cU, cV, at, cW, gx, gy, au, gz, gA, aa, cX, cY, cZ int32
	var c0, a5, gB, gC, gD, gE, gF, gG, av, gH, gI, w, gJ, c1, a6, gK int32
	var c2, gL, gM, L, gN, gO, a7, a8, c3, c4, c5, c6, c7, a9, c8, ab int32
	var gP, gQ, ac, c9, da, db, dc, ba, dd, de, df, bb, gR, gS, gT, gU int32
	var gV, gW, f, gX, dg, gY, B, gZ, g0, bc, bd, dh, di, dj, dk, N int32
	var ad, dl, dm, g1, g2, g3, ae, dn, do, dp, dq, be, dr, ds, dt, du int32
	var bf, bg, dv, dw, bh, g4, g5, g6, g7, g8, g9, ha, g, h, aw, af int32
	var ag, ah, dx, dy, dz, dA, n, o, p, q, r, x, ax, dB, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, y, bi, hb, dK, dL, bj, dM, ai, dN, bk int32
	var dO, aj, ak, dP, bl, dQ, dR, dS, dT, ay, dU, dV, dW, dX, dY, dZ int32
	var O, az, aA, hc, hd, aB, d0, d1, d2, d3, d4, d5, z, C, d6, aC int32
	var he, aD, aE, d7, d8, d9, ea, eb, ec, d, e, aF, ed, ee, E, F int32
	var aG, ef, eg, aH, eh, ei, hf, ej, al, ek, el, aI, em, en, aJ, eo int32
	var ep, eq, er, hg, hh, es int32
	var bm, bn, bo, bp int64
	_ = hd
	j = 0
	et = m.G0
	b = et - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch eu {
	case 0:
		goto at
	case 1:
		goto au
	case 2:
		goto av
	case 3:
		goto aw
	case 4:
		goto ax
	case 5:
		goto ay
	case 6:
		goto az
	default:
		es = j
	}
aA:
	m.G0 = b + 64
	return es
d:
	hh = *(*int32)(unsafe.Add(a, uint32(b)+60))
	es = hh
	goto aA
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7074(m, l0)
	a = m.M
	goto d
J:
	if al == 0 {
		goto n
	}
	ek = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ek {
		goto n
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = el
	if el != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
n:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aI == 0 {
		goto o
	}
	em = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < em {
		goto o
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = en
	if en != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aJ == 0 {
		goto p
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eo {
		goto p
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ep
	if ep != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
p:
	eq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < er {
		goto g
	}
	hg = m.G5
	*(*int32)(unsafe.Add(a, uint32(hg))) = er + 1
	goto g
e:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aG == 0 {
		goto q
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ef {
		goto q
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eg
	if eg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
q:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aH == 0 {
		goto r
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eh {
		goto r
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ei
	if ei != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
r:
	hf = *(*int32)(unsafe.Add(a, uint32(E)+88))
	if hf == 0 {
		goto g
	}
	ej = m.G1
	Fn7188(m)
	a = m.M
	Fn7064(m, ej+93909, F, ej+1233)
	a = m.M
	goto g
a:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aF == 0 {
		E = d
		F = e
		goto e
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ed {
		E = d
		F = e
		goto e
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ee
	if ee != 0 {
		E = d
		F = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	E = d
	F = e
	goto e
h:
	d6 = *(*int32)(unsafe.Add(a, uint32(z)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(d6)))
	he = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(d6))) = he
	aD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aC == 0 {
		goto s
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d7 {
		goto s
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = d8
	if d8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
s:
	if aE == 0 {
		goto t
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d9 {
		goto t
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ea
	if ea != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
t:
	if aD == 0 {
		d = z
		e = C
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eb {
		d = z
		e = C
		goto a
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ec
	if ec != 0 {
		d = z
		e = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	d = z
	e = C
	goto a
f:
	x = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax
	if n == ax {
		goto u
	}
	dB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dB {
		goto u
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dC
	if dC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if q == 0 {
		goto v
	}
	dD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dD {
		goto v
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dE
	if dE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	if r == 0 {
		goto w
	}
	dF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dF {
		goto w
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dG
	if dG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	if o == 0 {
		goto x
	}
	dH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dH {
		goto x
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dI
	if dI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	dJ = *(*int32)(unsafe.Add(a, uint32(x)+92))
	y = *(*int32)(unsafe.Add(a, uint32(dJ)))
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(dJ))) = bi
	if y == bi {
		goto aB
	}
	hb = m.G5
	if y != hb {
		goto aC
	}
aB:
	if y == 0 {
		goto y
	}
	dK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dK {
		goto y
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dL
	if dL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	dO = 0
	aj = dO
	ak = dO
	dP = bi
aD:
	Fn7186(m, x, b+32, b+28, b+24)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dQ {
		goto K
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = dR
	if dR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
K:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(x)+92))
	ay = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dP
	if ay == dS {
		goto z
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dU {
		goto z
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dV
	if dV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
z:
	if ak == 0 {
		goto A
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dW {
		goto A
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dX
	if dX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
A:
	if aj == 0 {
		goto B
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dY {
		goto B
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dZ
	if dZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
B:
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	az = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aA == 0 {
		goto L
	}
	hc = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if hc == O {
		goto L
	}
	hd = m.Env.PyException_SetTraceback(m, aA, O)
	a = m.M
L:
	aB = *(*int32)(unsafe.Add(a, uint32(x)+88))
	*(*int32)(unsafe.Add(a, uint32(x)+88)) = aA
	if aB == 0 {
		goto C
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d0 {
		goto C
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d1
	if d1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
C:
	if az == 0 {
		goto D
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d2 {
		goto D
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = d3
	if d3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
D:
	if O == 0 {
		z = x
		C = p
		goto h
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d4 {
		z = x
		C = p
		goto h
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d5
	if d5 != 0 {
		z = x
		C = p
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	z = x
	C = p
	goto h
M:
	n = 0
	o = dx
	p = dy
	q = dz
	r = dA
	goto f
i:
	dx = af
	dy = ag
	dz = 0
	dA = ah
	goto M
j:
	af = 0
	ag = aw
	ah = W
	goto i
b:
	af = g
	ag = h
	ah = 0
	goto i
aE:
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ha
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	goto d
E:
	bh = 0
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn7097(m, g4, bh, bh)
	a = m.M
	g = bh
	h = 186
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	gX = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if gX != 0 {
		goto E
	}
	dg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dg {
		B = f
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dg + 1
	gY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	B = gY
aF:
	gZ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	g0 = m.G21
	if gZ == g0 {
		goto aG
	}
	N = 0
	ad = B
	dl = b | 4
	dm = -2147483645
aH:
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g3
	ae = Fn7091(m, ad, dl, dm)
	a = m.M
	if N == 0 {
		goto F
	}
	dn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dn {
		goto F
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = do
	if do != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
F:
	dp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dp {
		goto N
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dq
	if dq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
N:
	be = 0
	dr = 181
	if ae == be {
		g = be
		h = dr
		goto b
	}
	ds = Fn7183(m, l0, ae, b+60)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dt {
		goto O
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = du
	if du != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
O:
	if ds == 1 {
		goto aE
	}
	bf = 0
	if ds != 0 {
		n = bf
		o = be
		p = dr
		q = bf
		r = bf
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dv = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dv {
		goto P
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = dw
	if dw != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	goto E
Q:
	cg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cg {
		goto R
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ch
	if ch != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	if cf == 0 {
		goto aI
	}
	ap = 169
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[185])))
	u = Fn7187(m, fW)
	a = m.M
	if u == 0 {
		aw = ap
		goto j
	}
	fX = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[186])))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fY = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(fY)+72))
	if cj == 0 {
		goto aJ
	}
	fZ = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, aU, ci)
	a = m.M
	I = fZ
aK:
	if I != 0 {
		goto aL
	}
	dx = 0
	dy = ap
	dz = u
	dA = W
	goto M
az:
	fP = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bp
	fR = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fS = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bp
	fT = *(*int32)(unsafe.Add(a, uint32(c)+64))
	fU = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fQ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fP
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fS
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fR
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fU
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fT
	if l2 != 0 {
		goto E
	}
	g = 0
	h = 181
	goto b
ay:
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fK = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bo
	fL = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fM = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bo
	fN = *(*int32)(unsafe.Add(a, uint32(c)+64))
	fO = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fK
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fJ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fL
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fO
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fN
	if l2 != 0 {
		goto aM
	}
	g = 0
	h = 178
	goto b
ax:
	fD = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fE = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bn
	fF = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fG = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bn
	fH = *(*int32)(unsafe.Add(a, uint32(c)+64))
	fI = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fE
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fD
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fG
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fF
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fI
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fH
	if l2 != 0 {
		goto aN
	}
	g = 0
	h = 176
	goto b
aw:
	fx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fy = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bm
	fz = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fA = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bm
	fB = *(*int32)(unsafe.Add(a, uint32(c)+64))
	fC = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fy
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fx
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fA
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fz
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fC
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fB
	if l2 != 0 {
		goto aO
	}
	g = 0
	h = 169
	goto b
G:
	ao = 0
	Fn7048(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ao
	Fn7048(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	fh = m.G16
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = Fn7185(m, l1, fi)
	a = m.M
	if fj != 0 {
		goto aP
	}
	z = l1
	C = 164
	goto h
av:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	ff = *(*int32)(unsafe.Add(a, uint32(c)+52))
	fg = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fg
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ff
	if l2 != 0 {
		al = bT
		goto J
	}
	goto G
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	t = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	if t != 0 {
		goto aR
	}
	E = l1
	F = 156
	goto e
k:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < bJ {
		goto g
	}
	eV = m.G5
	*(*int32)(unsafe.Add(a, uint32(eV))) = bJ + 1
	goto g
aS:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bG = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bG {
		goto k
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = bH
	if bH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto k
au:
	if l2 != 0 {
		goto k
	}
	d = l1
	e = 151
	goto a
at:
	ev = m.G5
	if l2 == ev {
		goto aT
	}
	bq = 149
	if l2 == 0 {
		d = l1
		e = bq
		goto a
	}
	ew = m.G1
	ex = m.G12
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	m.Env.PyErr_SetString(m, ey, ew+57674)
	a = m.M
	d = l1
	e = bq
	goto a
aT:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	br = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	ez = m.G11
	eA = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[184])))
	if br == ez {
		goto aU
	}
	eB = m.G33
	if br != eB {
		goto aV
	}
aU:
	eC = Fn7182(m, aK, bs)
	a = m.M
	i = eC
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	if i != 0 {
		goto aX
	}
	E = l1
	F = 150
	goto e
aV:
	eD = m.Env.PyObject_GetItem(m, aK, bs)
	a = m.M
	i = eD
	goto aW
aX:
	eE = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[187])))
	eF = m.G5
	if P != eF {
		goto aY
	}
	eG = m.G5
	if i != eG {
		goto l
	}
	Q = 0
m:
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bw {
		goto S
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	if bx != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	if Q == 0 {
		goto aQ
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	by = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < by {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = by + 1
aZ:
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eS
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	G = m.Env.PyObject_VectorcallMethod(m, eU, b, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		goto T
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	if bA != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if G != 0 {
		goto a0
	}
	d = l1
	e = 151
	goto a
a1:
	eP = m.Env.PyUnicode_Equal(m, i, P)
	a = m.M
	Q = base.B2i32(eP == 0)
	goto m
l:
	bt = 150
	s = m.Env.PyObject_RichCompare(m, i, P, int32(3))
	a = m.M
	if s == 0 {
		d = l1
		e = bt
		goto a
	}
	eK = m.G9
	if s == eK {
		goto U
	}
	eL = m.G10
	if s == eL {
		goto U
	}
	eM = m.G5
	if s != eM {
		goto a2
	}
U:
	eN = m.G9
	aM = base.B2i32(s == eN)
a3:
	bu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bu {
		goto V
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bv
	if bv != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
V:
	if 0 <= aM {
		Q = aM
		goto m
	}
	d = l1
	e = bt
	goto a
aY:
	aL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eH = m.G29
	if aL == eH {
		goto l
	}
	eI = m.G28
	if aL != eI {
		goto a4
	}
	if i != P {
		goto l
	}
	Q = 0
	goto m
a4:
	eJ = m.G27
	if aL != eJ {
		goto l
	}
	if i != P {
		goto a1
	}
	Q = 0
	goto m
a2:
	eO = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	aM = eO
	goto a3
a0:
	bB = Fn7183(m, l0, G, b+60)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bC {
		goto W
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bD
	if bD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
W:
	if bB == 1 {
		goto a5
	}
	if bB == 0 {
		goto aS
	}
	E = l1
	F = 151
	goto e
a5:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bE {
		goto H
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bF
	if bF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto d
aR:
	aO = 156
	bK = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[189])))
	eX = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[190])))
	eY = m.Env.PyDict_SetItem(m, t, eW, eX)
	a = m.M
	if eY < 0 {
		d = l1
		e = aO
		goto a
	}
	bL = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[191])))
	e0 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[192])))
	e1 = m.Env.PyDict_SetItem(m, t, eZ, e0)
	a = m.M
	if e1 < 0 {
		d = l1
		e = aO
		goto a
	}
	R = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[193])))
	e3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[194])))
	e4 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[195])))
	e5 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[196])))
	an = Fn7062(m, R+784468, 8, e2, c, e3, e4, e5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	if an == 0 {
		d = l1
		e = aO
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(an)+76)) = t
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = S + 1
	if S == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = S
	if S != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	Fn7184(m, l1, b+48, b+44, b+40)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	bM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bM {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bM + 1
a6:
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e6
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e8
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[188])))
	bN = 0
	U = m.Env.PyObject_VectorcallMethod(m, fa, b, int32(-2147483644), bN)
	a = m.M
	Fn7048(m, T)
	a = m.M
	if U == bN {
		goto G
	}
	bO = Fn7183(m, l0, U, b+60)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bP {
		goto X
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bQ
	if bQ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
X:
	if bO == 1 {
		goto a7
	}
	if bO != 0 {
		goto G
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bR = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bR {
		goto Y
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = bS
	if bS != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	fb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	al = fb
	goto J
a7:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fe
	Fn7084(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto d
aP:
	bU = m.G1
	Fn7064(m, bU+93616, 164, bU+1233)
	a = m.M
	Fn7186(m, l1, b+52, b+56, b+36)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bV {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bV + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	bW = 166
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[197])))
	A = Fn7187(m, fl)
	a = m.M
	if A == 0 {
		g = 0
		h = bW
		goto b
	}
	fm = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fn = m.G21
	if fm == fn {
		goto a9
	}
	V = A
	aS = 0
	b1 = b + 4
	b2 = -2147483647
ba:
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	fo = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fo
	b3 = Fn7091(m, V, b1, b2)
	a = m.M
	Fn7048(m, aS)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b4 {
		goto Z
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b5
	if b5 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Z:
	W = 0
	if b3 == W {
		aw = bW
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b3
	fp = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[198])))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fq = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	if b7 == 0 {
		goto bb
	}
	fr = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, aT, b6)
	a = m.M
	k = fr
bc:
	b8 = 167
	if k == 0 {
		aw = b8
		goto j
	}
	ft = m.G9
	if k == ft {
		goto aa
	}
	fu = m.G10
	if k == fu {
		goto aa
	}
	fv = m.G5
	if k != fv {
		goto bd
	}
aa:
	fw = m.G9
	cf = base.B2i32(k == fw)
	goto Q
a9:
	aQ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bX {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bX + 1
be:
	bY = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bY {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bY + 1
bf:
	bZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bZ {
		goto ab
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b0
	if b0 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ab:
	V = aQ
	aS = aR
	b1 = b
	b2 = 2
	goto ba
bb:
	fs = m.Env.PyObject_GetAttr(m, aT, b6)
	a = m.M
	k = fs
	goto bc
bd:
	b9 = 0
	ca = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if b9 <= ca {
		cf = ca
		goto Q
	}
	cb = 0
	n = k
	o = b9
	p = b8
	q = cb
	r = cb
	goto f
aO:
	cc = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cc {
		f = l2
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cc + 1
	f = l2
	goto c
aN:
	cd = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cd {
		f = l2
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cd + 1
	f = l2
	goto c
aM:
	ce = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ce {
		f = l2
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ce + 1
	f = l2
	goto c
aI:
	gb = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[199])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gc = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if cy == 0 {
		goto bg
	}
	gd = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, a0, cx)
	a = m.M
	J = gd
bh:
	if J != 0 {
		goto bi
	}
	af = 0
	ag = 170
	ah = W
	goto i
aJ:
	f0 = m.Env.PyObject_GetAttr(m, aU, ci)
	a = m.M
	I = f0
	goto aK
aL:
	f1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f2 = m.G21
	if f1 == f2 {
		goto bj
	}
	co = b | 4
	aX = 0
	X = u
	cp = -2147483645
bk:
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	Y = Fn7091(m, X, co, cp)
	a = m.M
	Fn7048(m, aX)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cq {
		goto ac
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cr
	if cr != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ac:
	cs = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cs {
		goto ad
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ct
	if ct != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ad:
	aY = 0
	if Y == aY {
		g = aY
		h = ap
		goto b
	}
	cu = Fn7183(m, l0, Y, b+60)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cv {
		goto ae
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cw
	if cw != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ae:
	if cu == 1 {
		goto bl
	}
	aZ = 0
	if cu != 0 {
		n = aZ
		o = aY
		p = ap
		q = aZ
		r = aZ
		goto f
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	f = f5
	goto c
bj:
	aV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ck {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = ck + 1
bm:
	cl = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cl {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cl + 1
bn:
	cm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cm {
		goto af
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cn
	if cn != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	co = b
	aX = aW
	X = aV
	cp = 4
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = H
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ga
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto d
bg:
	ge = m.Env.PyObject_GetAttr(m, a0, cx)
	a = m.M
	J = ge
	goto bh
bi:
	cz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cz {
		goto ag
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cA
	if cA != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ag:
	gf = m.G5
	if J != gf {
		goto bo
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cB {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cB + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	gg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gh
	cC = 0
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[200])))
	cD = m.Env.PyObject_VectorcallMethod(m, gj, b, int32(-2147483645), cC)
	a = m.M
	Fn7048(m, aq)
	a = m.M
	if cD != 0 {
		f = cD
		goto c
	}
	g = cC
	h = 172
	goto b
bo:
	ar = 175
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[201])))
	v = Fn7187(m, gl)
	a = m.M
	if v == 0 {
		aw = ar
		goto j
	}
	gm = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[199])))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gn = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if cF == 0 {
		goto bq
	}
	gp = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, a1, cE)
	a = m.M
	K = gp
br:
	if K == 0 {
		af = v
		ag = ar
		ah = W
		goto i
	}
	gr = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gs = m.G21
	if gr == gs {
		goto bs
	}
	cK = b + 4
	Z = v
	a4 = 0
	cL = -2147483647
bt:
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	l = Fn7091(m, Z, cK, cL)
	a = m.M
	Fn7048(m, a4)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cM {
		goto ah
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cN
	if cN != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ah:
	cO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cO {
		goto ai
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cP
	if cP != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ai:
	as = 0
	if l == as {
		g = as
		h = ar
		goto b
	}
	gt = m.G9
	if l == gt {
		goto aj
	}
	gu = m.G10
	if l == gu {
		goto aj
	}
	gv = m.G5
	if l != gv {
		goto bu
	}
aj:
	gw = m.G9
	cT = base.B2i32(l == gw)
bv:
	cU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cU {
		goto ak
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cV
	if cV != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ak:
	if cT == 0 {
		goto bw
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cW = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cW {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cW + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	gx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gy
	au = 0
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[199])))
	aa = m.Env.PyObject_VectorcallMethod(m, gA, b, int32(-2147483645), au)
	a = m.M
	Fn7048(m, at)
	a = m.M
	cX = 176
	if aa == au {
		g = au
		h = cX
		goto b
	}
	cY = Fn7183(m, l0, aa, b+60)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cZ {
		goto al
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c0
	if c0 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
al:
	if cY == 1 {
		goto by
	}
	a5 = 0
	if cY != 0 {
		n = a5
		o = au
		p = cX
		q = a5
		r = a5
		goto f
	}
	gB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	f = gB
	goto c
bq:
	gq = m.Env.PyObject_GetAttr(m, a1, cE)
	a = m.M
	K = gq
	goto br
bs:
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cG {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cG + 1
bz:
	cH = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cH {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cH + 1
bA:
	cI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cI {
		goto am
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cJ
	if cJ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
am:
	cK = b
	Z = a2
	a4 = a3
	cL = 2
	goto bt
bu:
	cQ = 0
	cR = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if cQ <= cR {
		cT = cR
		goto bv
	}
	cS = 0
	n = l
	o = cS
	p = ar
	q = cS
	r = cQ
	goto f
bw:
	av = 178
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[185])))
	w = Fn7187(m, gI)
	a = m.M
	if w == 0 {
		g = as
		h = av
		goto b
	}
	gJ = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[199])))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gK = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(gK)+72))
	if c2 == 0 {
		goto bB
	}
	gL = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, a6, c1)
	a = m.M
	L = gL
bC:
	if L == 0 {
		af = as
		ag = av
		ah = w
		goto i
	}
	gN = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gO = m.G21
	if gN == gO {
		goto bD
	}
	c7 = b | 4
	a9 = 0
	c8 = -2147483645
	ab = w
bE:
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	gP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gQ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	ac = Fn7091(m, ab, c7, c8)
	a = m.M
	Fn7048(m, a9)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c9 {
		goto an
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = da
	if da != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
an:
	db = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < db {
		goto ao
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dc
	if dc != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ao:
	ba = 0
	if ac == ba {
		g = ba
		h = av
		goto b
	}
	dd = Fn7183(m, l0, ac, b+60)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < de {
		goto ap
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = df
	if df != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ap:
	if dd == 1 {
		goto bF
	}
	bb = 0
	if dd != 0 {
		n = bb
		o = ba
		p = av
		q = bb
		r = bb
		goto f
	}
	gR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	f = gR
	goto c
by:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = H
	gC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = gG
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	goto d
bB:
	gM = m.Env.PyObject_GetAttr(m, a6, c1)
	a = m.M
	L = gM
	goto bC
bD:
	a7 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < c3 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = c3 + 1
bG:
	c4 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < c4 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = c4 + 1
bH:
	c5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c5 {
		goto aq
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c6
	if c6 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aq:
	c7 = b
	a9 = a8
	c8 = 4
	ab = a7
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = H
	gS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = gW
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	goto d
aG:
	bc = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dh {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = dh + 1
bI:
	di = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < di {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = di + 1
bJ:
	dj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dj {
		goto ar
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dk
	if dk != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ar:
	N = bd
	ad = bc
	dl = b
	dm = 4
	goto aH
aC:
	bj = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dM {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dM + 1
bK:
	ai = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if ai != 0 {
		goto bL
	}
	bk = 0
as:
	aj = bk
	ak = bj
	dP = y
	goto aD
bL:
	dN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dN {
		bk = ai
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dN + 1
	bk = ai
	goto as
}
func Fn10997(m *base.Module) int32 {
	a := m.M
	var bA, b, as, c, G, bB, bC, bD, bE, bF, at, H, bG, bH, bI, bJ int32
	var bK, au, I, bL, bM, bN, bO, bP, av, J, bQ, bR, bS, bT, bU, aw int32
	var K, bV, bW, bX, bY, bZ, ax, L, b0, b1, b2, b3, b4, ay, N, b5 int32
	var b6, b7, b8, b9, az, O, ca, cb, cc, cd, ce, aA, P, cf, cg, ch int32
	var ci, cj, aB, d, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, cA, aC, r, cB, cC, cD, cE, cF, cG, cH, aD, w int32
	var cI, cJ, cK, cL, cM, cN, aE, x, cO, cP, cQ, cR, cS, cT, aF, y int32
	var cU, cV, cW, cX, cY, cZ, aG, z, c0, c1, c2, c3, c4, c5, aH, A int32
	var c6, c7, c8, c9, da, db, aI, B, dc, dd, de, df, dg, dh, aJ, C int32
	var di, dj, dk, dl, dm, dn, aK, Q, do, dp, dq, dr, ds, aL, R, dt int32
	var du, dv, dw, dx, aM, S, dy, dz, dA, dB, dC, aN, s, dD, dE, dF int32
	var dG, dH, dI, dJ, aO, D, dK, dL, dM, dN, dO, dP, aP, T, dQ, dR int32
	var dS, dT, dU, aQ, E, dV, dW, dX, dY, dZ, d0, aR, U, d1, d2, d3 int32
	var d4, d5, aS, V, d6, d7, d8, d9, ea, aT, W, eb, ec, ed, ee, ef int32
	var aU, X, eg, eh, ei, ej, ek, aV, Y, el, em, en, eo, ep, aW, Z int32
	var eq, er, es, et, eu, aX, t, ev, ew, ex, ey, ez, eA, eB, aY, aa int32
	var eC, eD, eE, eF, eG, aZ, ab, eH, eI, eJ, eK, eL, a0, ac, eM, eN int32
	var eO, eP, eQ, a1, ad, eR, eS, eT, eU, eV, a2, ae, eW, eX, eY, eZ int32
	var e0, a3, af, e1, e2, e3, e4, e5, a4, f, e6, e7, e8, e9, fa, fb int32
	var fc, fd, fe, ff, fg, fh, fi, fj, a5, ag, fk, fl, fm, fn, fo, a6 int32
	var g, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD int32
	var a7, p, fE, fF, fG, ap, fH, fI, fJ, fK, a8, h, fL, fM, fN, fO int32
	var fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, a9, u, f0, f1, f2 int32
	var f3, f4, f5, f6, ba, ah, f7, f8, f9, ga, gb, bb, q, gc, gd, ge int32
	var gf, gg, gh, gi, gj, bc, bd, am, gk, gl, gm, gn, be, bf, an, gp int32
	var gq, gr, gs, bg, F, gt, gu, gv, gw, gx, gy, bh, ai, gz, gA, gB int32
	var gC, gD, bi, bj, ao, gE, gF, gG, gH, bk, aj, gI, gJ, gK, gL, gM int32
	var bl, e, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0 int32
	var g1, bm, l, g2, g3, g4, g5, g6, g7, g8, g9, ha, bn, ak, hb, hc int32
	var hd, he, hf, bo, n, hg, hh, hi, hj, hk, hl, hm, hn, ho, bp, i int32
	var hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, bq, v int32
	var hD, hE, hF, hG, hH, hI, hJ, br, j, hK, hL, hM, hN, hO, hP, hQ int32
	var hR, hS, hT, hU, hV, bs, o, hW, hX, hY, hZ, h0, h1, h2, h3, h4 int32
	var bt, k, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, bu, bv, bw int32
	var aq, bx, ar, by, bz, al int32
	var ih, ii, ij, ik, il, im int64
	bA = m.G0
	b = bA - 320
	m.G0 = b
	as = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		al = as
		goto b
	}
	G = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[204])))
	bE = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[205])))
	bF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[206])))
	at = Fn11021(m, b+252, b+256, bD, bE, bF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[207]))) = at
	if at == 0 {
		goto a
	}
	H = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[204])))
	bJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[205])))
	bK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[209])))
	au = Fn11021(m, b+248, b+256, bI, bJ, bK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[210]))) = au
	if au == 0 {
		goto a
	}
	I = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[204])))
	bO = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[205])))
	bP = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[212])))
	av = Fn11021(m, b+244, b+256, bN, bO, bP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[213]))) = av
	if av == 0 {
		goto a
	}
	J = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[204])))
	bT = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[216])))
	bU = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[217])))
	aw = Fn11021(m, b+240, b+256, bS, bT, bU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[218]))) = aw
	if aw == 0 {
		goto a
	}
	K = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[204])))
	bY = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[216])))
	bZ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[220])))
	ax = Fn11021(m, b+236, b+256, bX, bY, bZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[221]))) = ax
	if ax == 0 {
		goto a
	}
	L = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[204])))
	b3 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[216])))
	b4 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[223])))
	ay = Fn11021(m, b+232, b+256, b2, b3, b4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[224]))) = ay
	if ay == 0 {
		goto a
	}
	N = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[204])))
	b8 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[216])))
	b9 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[226])))
	az = Fn11021(m, b+228, b+256, b7, b8, b9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[227]))) = az
	if az == 0 {
		goto a
	}
	O = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[204])))
	cd = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[216])))
	ce = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[229])))
	aA = Fn11021(m, b+224, b+256, cc, cd, ce, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[230]))) = aA
	if aA == 0 {
		goto a
	}
	P = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[204])))
	ci = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[216])))
	cj = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[232])))
	aB = Fn11021(m, b+220, b+256, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[233]))) = aB
	if aB == 0 {
		goto a
	}
	d = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cu
	ih = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = ih
	cv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[204])))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[249])))
	cA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[250])))
	aC = Fn11021(m, b+216, b+256, cy, cz, cA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[251]))) = aC
	if aC == 0 {
		goto a
	}
	r = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[204])))
	cG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[255])))
	cH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[256])))
	aD = Fn11021(m, b+212, b+256, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[257]))) = aD
	if aD == 0 {
		goto a
	}
	w = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[204])))
	cM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[260])))
	cN = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[261])))
	aE = Fn11021(m, b+208, b+256, cL, cM, cN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[262]))) = aE
	if aE == 0 {
		goto a
	}
	x = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[204])))
	cS = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[265])))
	cT = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[266])))
	aF = Fn11021(m, b+204, b+256, cR, cS, cT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[267]))) = aF
	if aF == 0 {
		goto a
	}
	y = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[204])))
	cY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[270])))
	cZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[271])))
	aG = Fn11021(m, b+200, b+256, cX, cY, cZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[272]))) = aG
	if aG == 0 {
		goto a
	}
	z = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[204])))
	c4 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[274])))
	c5 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[275])))
	aH = Fn11021(m, b+196, b+256, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[276]))) = aH
	if aH == 0 {
		goto a
	}
	A = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[204])))
	da = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[278])))
	db = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[275])))
	aI = Fn11021(m, b+192, b+256, c9, da, db, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[279]))) = aI
	if aI == 0 {
		goto a
	}
	B = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = de
	df = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[204])))
	dg = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[281])))
	dh = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[271])))
	aJ = Fn11021(m, b+188, b+256, df, dg, dh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[282]))) = aJ
	if aJ == 0 {
		goto a
	}
	C = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[204])))
	dm = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[284])))
	dn = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[271])))
	aK = Fn11021(m, b+184, b+256, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[285]))) = aK
	if aK == 0 {
		goto a
	}
	Q = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[204])))
	dr = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[287])))
	ds = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[288])))
	aL = Fn11021(m, b+180, b+256, dq, dr, ds, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[289]))) = aL
	if aL == 0 {
		goto a
	}
	R = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[204])))
	dw = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[291])))
	dx = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[292])))
	aM = Fn11021(m, b+176, b+256, dv, dw, dx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[293]))) = aM
	if aM == 0 {
		goto a
	}
	S = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[204])))
	dB = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[295])))
	dC = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[296])))
	aN = Fn11021(m, b+172, b+256, dA, dB, dC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[297]))) = aN
	if aN == 0 {
		goto a
	}
	s = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[204])))
	dI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[300])))
	dJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[301])))
	aO = Fn11021(m, b+168, b+256, dH, dI, dJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[302]))) = aO
	if aO == 0 {
		goto a
	}
	D = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[204])))
	dO = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[305])))
	dP = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[306])))
	aP = Fn11021(m, b+164, b+256, dN, dO, dP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[307]))) = aP
	if aP == 0 {
		goto a
	}
	T = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[204])))
	dT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[236])))
	dU = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[309])))
	aQ = Fn11021(m, b+160, b+256, dS, dT, dU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[310]))) = aQ
	if aQ == 0 {
		goto a
	}
	E = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[204])))
	dZ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[237])))
	d0 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[312])))
	aR = Fn11021(m, b+156, b+256, dY, dZ, d0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[313]))) = aR
	if aR == 0 {
		goto a
	}
	U = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[204])))
	d4 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[238])))
	d5 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[315])))
	aS = Fn11021(m, b+152, b+256, d3, d4, d5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[316]))) = aS
	if aS == 0 {
		goto a
	}
	V = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[204])))
	d9 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[242])))
	ea = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[318])))
	aT = Fn11021(m, b+148, b+256, d8, d9, ea, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[319]))) = aT
	if aT == 0 {
		goto a
	}
	W = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[204])))
	ee = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[243])))
	ef = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[321])))
	aU = Fn11021(m, b+144, b+256, ed, ee, ef, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[322]))) = aU
	if aU == 0 {
		goto a
	}
	X = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[204])))
	ej = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[244])))
	ek = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[321])))
	aV = Fn11021(m, b+140, b+256, ei, ej, ek, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[324]))) = aV
	if aV == 0 {
		goto a
	}
	Y = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = el
	em = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = em
	en = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[204])))
	eo = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[245])))
	ep = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[321])))
	aW = Fn11021(m, b+136, b+256, en, eo, ep, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[326]))) = aW
	if aW == 0 {
		goto a
	}
	Z = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = er
	es = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[204])))
	et = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[328])))
	eu = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[321])))
	aX = Fn11021(m, b+132, b+256, es, et, eu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[329]))) = aX
	if aX == 0 {
		goto a
	}
	t = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[204])))
	eA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[333])))
	eB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[334])))
	aY = Fn11021(m, b+128, b+256, ez, eA, eB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[335]))) = aY
	if aY == 0 {
		goto a
	}
	aa = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[204])))
	eF = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[247])))
	eG = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[337])))
	aZ = Fn11021(m, b+124, b+256, eE, eF, eG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[338]))) = aZ
	if aZ == 0 {
		goto a
	}
	ab = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[204])))
	eK = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[246])))
	eL = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[340])))
	a0 = Fn11021(m, b+120, b+256, eJ, eK, eL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[341]))) = a0
	if a0 == 0 {
		goto a
	}
	ac = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[204])))
	eP = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[235])))
	eQ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[343])))
	a1 = Fn11021(m, b+116, b+256, eO, eP, eQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[344]))) = a1
	if a1 == 0 {
		goto a
	}
	ad = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[204])))
	eU = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[346])))
	eV = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[347])))
	a2 = Fn11021(m, b+112, b+256, eT, eU, eV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[348]))) = a2
	if a2 == 0 {
		goto a
	}
	ae = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[204])))
	eZ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[350])))
	e0 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[351])))
	a3 = Fn11021(m, b+108, b+256, eY, eZ, e0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[352]))) = a3
	if a3 == 0 {
		goto a
	}
	af = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[204])))
	e4 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[240])))
	e5 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[354])))
	a4 = Fn11021(m, b+104, b+256, e3, e4, e5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[355]))) = a4
	if a4 == 0 {
		goto a
	}
	f = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fg
	ii = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[367])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_rotl(ii, int64(32))
	fh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[204])))
	fi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[368])))
	fj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[369])))
	a5 = Fn11021(m, b+100, b+256, fh, fi, fj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[370]))) = a5
	if a5 == 0 {
		goto a
	}
	ag = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[204])))
	fn = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[373])))
	fo = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[374])))
	a6 = Fn11021(m, b+96, b+256, fm, fn, fo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[375]))) = a6
	if a6 == 0 {
		goto a
	}
	g = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[204])))
	fC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[384])))
	fD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[385])))
	a7 = Fn11021(m, b+92, b+256, fB, fC, fD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[386]))) = a7
	if a7 == 0 {
		goto a
	}
	p = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fG
	ap = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ap
	fH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[204])))
	fJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[390])))
	fK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[391])))
	a8 = Fn11021(m, b+88, b+256, fI, fJ, fK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[392]))) = a8
	if a8 == 0 {
		goto a
	}
	h = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[204])))
	fY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[396])))
	fZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[397])))
	a9 = Fn11021(m, b+84, b+256, fX, fY, fZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[398]))) = a9
	if a9 == 0 {
		goto a
	}
	u = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[204])))
	f5 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[400])))
	f6 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[401])))
	ba = Fn11021(m, b+80, b+256, f4, f5, f6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[402]))) = ba
	if ba == 0 {
		goto a
	}
	ah = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[204])))
	ga = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[404])))
	gb = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[405])))
	bb = Fn11021(m, b+76, b+256, f9, ga, gb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[406]))) = bb
	if bb == 0 {
		goto a
	}
	q = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[204])))
	gi = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[410])))
	gj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[411])))
	bc = Fn11021(m, b+72, b+256, gh, gi, gj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[412]))) = bc
	if bc == 0 {
		goto a
	}
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bd
	am = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[204])))
	gm = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[414])))
	gn = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[415])))
	be = Fn11021(m, b+68, b+256, gl, gm, gn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[416]))) = be
	if be == bd {
		goto a
	}
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bf
	an = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[204])))
	gr = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[418])))
	gs = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[419])))
	bg = Fn11021(m, b+64, b+256, gq, gr, gs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[420]))) = bg
	if bg == bf {
		goto a
	}
	F = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[204])))
	gx = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[424])))
	gy = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[425])))
	bh = Fn11021(m, b+60, b+256, gw, gx, gy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[426]))) = bh
	if bh == 0 {
		goto a
	}
	ai = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[204])))
	gC = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[429])))
	gD = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[430])))
	bi = Fn11021(m, b+56, b+256, gB, gC, gD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[431]))) = bi
	if bi == 0 {
		goto a
	}
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bj
	ao = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[204])))
	gG = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[433])))
	gH = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[434])))
	bk = Fn11021(m, b+52, b+256, gF, gG, gH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[435]))) = bk
	if bk == bj {
		goto a
	}
	aj = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[204])))
	gL = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[438])))
	gM = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[439])))
	bl = Fn11021(m, b+48, b+256, gK, gL, gM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[440]))) = bl
	if bl == 0 {
		goto a
	}
	e = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gY
	ij = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = base.I64_rotl(ij, int64(32))
	gZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[204])))
	g0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[446])))
	g1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[447])))
	bm = Fn11021(m, b+44, b+256, gZ, g0, g1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[448]))) = bm
	if bm == 0 {
		goto a
	}
	l = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[204])))
	g9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[454])))
	ha = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[455])))
	bn = Fn11021(m, b+40, b+256, g8, g9, ha, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[456]))) = bn
	if bn == 0 {
		goto a
	}
	ak = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[457])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[204])))
	he = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[459])))
	hf = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[460])))
	bo = Fn11021(m, b+36, b+256, hd, he, hf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[461]))) = bo
	if bo == 0 {
		goto a
	}
	n = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[462])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[204])))
	hn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[464])))
	ho = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[465])))
	bp = Fn11021(m, b+32, b+256, hm, hn, ho, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[466]))) = bp
	if bp == 0 {
		goto a
	}
	i = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[468])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[204])))
	hB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[471])))
	hC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[472])))
	bq = Fn11021(m, b+28, b+256, hA, hB, hC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[473]))) = bq
	if bq == 0 {
		goto a
	}
	v = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[474])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[475])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[476])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[204])))
	hI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[478])))
	hJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[479])))
	br = Fn11021(m, b+24, b+256, hH, hI, hJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[480]))) = br
	if br == 0 {
		goto a
	}
	j = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[475])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[476])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[482])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[483])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hP
	ik = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[484])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ik
	hQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[485])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[486])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[487])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[204])))
	hU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[488])))
	hV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[489])))
	bs = Fn11021(m, b+20, b+256, hT, hU, hV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[490]))) = bs
	if bs == 0 {
		goto a
	}
	o = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[491])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[492])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[493])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[494])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[495])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[204])))
	h3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[496])))
	h4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[497])))
	bt = Fn11021(m, b+16, b+256, h2, h3, h4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[498]))) = bt
	if bt == 0 {
		goto a
	}
	k = m.G1
	il = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = il
	h5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[500])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[501])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[502])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[504])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ia
	im = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = base.I64_rotl(im, int64(32))
	ib = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[505])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[204])))
	ie = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[506])))
	ig = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[507])))
	bu = Fn11021(m, b+12, b+256, id, ie, ig, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[508]))) = bu
	if bu == 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		al = 0
		goto b
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	aq = 0
	if bw == aq {
		bz = aq
		goto c
	}
	al = aq
b:
	m.G0 = b + 320
	return al
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	al = bz
	goto b
a:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		al = as
		goto b
	}
	ar = -1
	by = bx + ar
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		al = ar
		goto b
	}
	bz = ar
	goto c
}
func Fn11925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e1, c, bN, e2, a0, bO, bg, bP, bh, bQ, e3, e4, bi, bR, bj, bS int32
	var a1, e5, e6, e7, e8, e9, bT, bk, bl, bU, fa, bV, bW, bm, ag, ah int32
	var fb, fc, fd, fe, bX, b, d, bY, ff, bn, fg, fh, bZ, fi, b0, fj int32
	var b1, fk, fl, t, fm, b2, fn, b3, fo, fp, I, aK, b4, b5, bo, fq int32
	var b6, b7, aL, fr, i, b8, b9, ca, cb, cc, cd, ce, cf, cg, fs, ch int32
	var ft, fu, ci, cj, ck, cl, cm, fv, cn, fw, fx, co, cp, u, fy, cq int32
	var fz, cr, fA, fB, k, fC, fD, fE, fF, cs, ct, cu, cv, cw, cx, fG int32
	var cy, fH, cz, fI, fJ, ai, cA, fK, fL, j, cB, cC, cD, cE, cF, cG int32
	var fM, fN, fO, fP, cH, cI, cJ, a2, cK, cL, J, aM, cM, cN, fQ, cO int32
	var fR, cP, fS, fT, N, cQ, e, cR, cS, cT, fU, cU, fV, cV, fW, fX int32
	var O, cW, cX, cY, aj, bp, cZ, c0, c1, fY, a3, fZ, a4, f0, f1, l int32
	var f2, c2, f3, c3, f4, f5, w, bq, c4, br, bs, f6, c5, f7, aN, f8 int32
	var P, c6, c7, c8, c9, da, db, f9, dc, ga, dd, gb, gc, de, df, dg int32
	var dh, gd, ge, Q, di, dj, dk, ak, dl, g, dm, dn, do, dp, dq, dr int32
	var ds, dt, gf, du, gg, dv, gh, gi, x, gj, dw, gk, dx, gl, gm, R int32
	var dy, dz, bt, gn, bu, dA, dB, aO, gp, h, dC, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, gq, dL, gr, gs, dM, dN, dO, dP, dQ, gt, dR, gu, gv int32
	var dS, dT, dU, gw, gx, dV, y, gy, dW, gz, dX, gA, gB, n, gC, gD int32
	var gE, gF, dY, dZ, d0, d1, d2, d3, gG, gH, f, d4, d5, d6, d7, d8 int32
	var d9, al, ea, eb, ec, ed, gI, ee, gJ, ef, gK, gL, eg, gM, eh, gN int32
	var ei, gO, gP, ej, am, an, a5, ek, el, em, en, gQ, gR, gS, gT, eo int32
	var ep, a6, eq, er, es, o, K, et, eu, gU, gV, gW, gX, gY, ao, bv int32
	var bw, bx, by, bz, bA, ev, bB, bC, bD, bE, ew, ex, S, T, U, V int32
	var W, ey, bF, bG, bH, bI, bJ, bK, bL, gZ, g0, g1, g2, g3, ez, X int32
	var L, Y, Z, aa, ab, ac, ad, eA, eB, ap, aq, ar, as, at, au, av int32
	var eC, eD, aw, ax, ay, az, aA, aB, aP, aQ, aR, aS, aT, aU, eE, eF int32
	var p, q, r, v, s, eG, eH, eI, eJ, bM, g4, aV, aC, aD, aE, aF int32
	var aW, eK, z, A, B, C, D, eL, eM, E, F, G, eN, aG, aH, aI int32
	var aJ, a7, a8, a9, ba, eO, eP, ae, H, af, eQ, eR, bb, eS, eT, bc int32
	var eU, eV, aX, bd, g5, g6, g7, be, eW, eX, bf, eY, eZ, e0, aY, aZ int32
	var g8 int64
	_, _, _, _ = e7, gY, g3, g7
	e1 = m.G0
	c = e1 - 128
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 0
	bN = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[509])))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = e2
	g8 = *(*int64)(unsafe.Add(a, uint32(bN)+uint32(_consts[510])))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = g8
	if l3 == 0 {
		goto B
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a0 < 0 {
		goto j
	}
	if a0 == 0 {
		goto B
	}
	bO = l1 + l2<<2
	switch l2 {
	case 0:
		goto ao
	case 1:
		goto C
	case 2:
		goto ap
	default:
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a1 + 97280
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = a1 + 3020
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = a1 + 21920
	e5 = m.G12
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, a1+104287, c+32)
	a = m.M
k:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if bf == 0 {
		goto r
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eY {
		goto r
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eZ
	if eZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
r:
	e0 = m.G1
	Fn11626(m, e0+97261, 1134, e0+2932)
	a = m.M
	aY = 0
	aZ = c
l:
	m.G0 = aZ + 128
	return aY
j:
	be = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if be == 0 {
		goto k
	}
	eW = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eW {
		goto k
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = eX
	if eX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	goto k
h:
	*(*int32)(unsafe.Add(a, uint32(c+80))) = aX
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 2
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bd + 97280
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bd + 3020
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bd + 21920
	g5 = m.G12
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_Format(m, g6, bd+104287, c+64)
	a = m.M
	goto j
ar:
	aX = ag + 2
	goto h
as:
	aX = ag + 3
	goto h
m:
	b = *(*int32)(unsafe.Add(a, uint32(c)+112))
	d = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = d
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bY + 1
at:
	ff = m.G5
	if d == ff {
		goto D
	}
	bn = 0
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[511])))
	bZ = Fn11833(m, d, fh)
	a = m.M
	if bn <= bZ {
		goto au
	}
	E = 1137
	F = bn
	G = d
b:
	eN = m.G1
	Fn11626(m, eN+97261, E, eN+2932)
	a = m.M
	aG = 0
	aH = c
	aI = F
	aJ = G
n:
	if aI == 0 {
		ae = aG
		H = aH
		af = aJ
		goto s
	}
	a7 = aG
	a8 = aH
	a9 = aI
	ba = aJ
av:
	eO = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eO {
		ae = a7
		H = a8
		af = ba
		goto s
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eP
	if eP != 0 {
		ae = a7
		H = a8
		af = ba
		goto s
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	ae = a7
	H = a8
	af = ba
s:
	if af == 0 {
		goto t
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eQ {
		goto t
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eR
	if eR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
t:
	bb = *(*int32)(unsafe.Add(a, uint32(H)+112))
	if bb == 0 {
		goto u
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eS {
		goto u
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eT
	if eT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
u:
	bc = *(*int32)(unsafe.Add(a, uint32(H)+116))
	if bc == 0 {
		aY = ae
		aZ = H
		goto l
	}
	eU = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eU {
		aY = ae
		aZ = H
		goto l
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eV
	if eV != 0 {
		aY = ae
		aZ = H
		goto l
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	aY = ae
	aZ = H
	goto l
E:
	bT = (2 - l2) & 3
	if bT == 0 {
		bm = l2
		goto aw
	}
	bk = l2
	bl = c + 112 + l2<<2
	bU = bT
ax:
	fa = *(*int32)(unsafe.Add(a, uint32(bl)))
	if fa == 0 {
		aX = bk
		goto h
	}
	bV = bk + 1
	bW = bU + -1
	if bW != 0 {
		bk = bV
		bl = bl + 4
		bU = bW
		goto ax
	}
	bm = bV
aw:
	if uint32(l2+1) < 3 {
		goto m
	}
	ag = bm
	ah = c + 112 + bm<<2
ay:
	fb = *(*int32)(unsafe.Add(a, uint32(ah)))
	if fb == 0 {
		aX = ag
		goto h
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if fc != 0 {
		goto az
	}
	aX = ag + 1
	goto h
ao:
	e8 = m.G1
	e9 = Fn11780(m, l3, bO, c+96, c+112, l2, a0, e8+97280)
	a = m.M
	if e9 < 0 {
		goto j
	}
	goto E
B:
	if l2 != 2 {
		goto aq
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bR {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = bR + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bS {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = bS + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = bj
	goto m
C:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bQ {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = bQ + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = bh
	e3 = m.G1
	e4 = Fn11780(m, l3, bO, c+96, c+112, l2, a0, e3+97280)
	a = m.M
	if e4 < 0 {
		goto j
	}
	if 1 < uint32(l2) {
		goto m
	}
	goto E
ap:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bP {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = bP + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = bg
	goto C
az:
	fd = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	if fd == 0 {
		goto ar
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	if fe == 0 {
		goto as
	}
	bX = ag + 4
	if bX != 2 {
		ag = bX
		ah = ah + 16
		goto ay
	}
	goto m
d:
	if B == 0 {
		aG = z
		aH = A
		aI = C
		aJ = D
		goto n
	}
	eL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eL {
		aG = z
		aH = A
		aI = C
		aJ = D
		goto n
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eM
	if eM != 0 {
		aG = z
		aH = A
		aI = C
		aJ = D
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	aG = z
	aH = A
	aI = C
	aJ = D
	goto n
aE:
	z = 0
	A = c
	B = p
	C = q
	D = r
	goto d
o:
	if 1073741823 < aV {
		z = aC
		A = c
		B = aD
		C = aE
		D = aF
		goto d
	}
	eK = aV + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eK
	if eK != 0 {
		z = aC
		A = c
		B = aD
		C = aE
		D = aF
		goto d
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	z = aC
	A = c
	B = aD
	C = aE
	D = aF
	goto d
F:
	g4 = *(*int32)(unsafe.Add(a, uint32(bM)))
	aV = g4
	aC = 0
	aD = eH
	aE = eI
	aF = eJ
	aW = bM
	goto o
a:
	eG = m.G1
	Fn11626(m, eG+97261, v, eG+2932)
	a = m.M
	if s == 0 {
		goto aE
	}
	eH = p
	eI = q
	eJ = r
	bM = s
	goto F
v:
	eE = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eE {
		p = aQ
		q = aR
		r = aS
		v = aT
		s = aU
		goto a
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eF
	if eF != 0 {
		p = aQ
		q = aR
		r = aS
		v = aT
		s = aU
		goto a
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	p = aQ
	q = aR
	r = aS
	v = aT
	s = aU
	goto a
i:
	if aw == 0 {
		p = ax
		q = ay
		r = az
		v = aA
		s = aB
		goto a
	}
	aP = aw
	aQ = ax
	aR = ay
	aS = az
	aT = aA
	aU = aB
	goto v
p:
	eC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eC {
		aw = ap
		ax = ar
		ay = as
		az = at
		aA = au
		aB = av
		goto i
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eD
	if eD != 0 {
		aw = ap
		ax = ar
		ay = as
		az = at
		aA = au
		aB = av
		goto i
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	aw = ap
	ax = ar
	ay = as
	az = at
	aA = au
	aB = av
	goto i
e:
	eA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eA {
		goto G
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eB
	if eB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
G:
	if Y == 0 {
		aw = X
		ax = Z
		ay = aa
		az = ab
		aA = ac
		aB = ad
		goto i
	}
	ap = X
	aq = Y
	ar = Z
	as = aa
	at = ab
	au = ac
	av = ad
	goto p
w:
	gZ = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = gZ
	g0 = m.G1
	g1 = m.G12
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, g0+61493, c)
	a = m.M
	ez = 0
	X = bG
	L = bH
	Y = bI
	Z = ez
	aa = bK
	ab = d
	ac = bL
	ad = ez
	goto e
H:
	bG = b4
	bH = t
	bI = I
	bJ = b5
	bK = 0
	bL = 1138
	goto w
I:
	bF = 0
	X = bF
	L = t
	Y = I
	Z = b6
	aa = bF
	ab = d
	ac = 1138
	ad = bF
	goto e
c:
	ey = m.G1
	Fn11626(m, ey+97261, S, ey+2932)
	a = m.M
	eH = T
	eI = U
	eJ = V
	bM = W
	goto F
J:
	S = ew
	T = 0
	U = ex
	V = d
	W = i
	goto c
aF:
	fQ = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[512])))
	fR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(fR)+72))
	if cP == 0 {
		goto aG
	}
	fS = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, b, cO)
	a = m.M
	N = fS
aH:
	if N != 0 {
		goto aI
	}
	E = 1148
	F = bn
	G = d
	goto b
D:
	fi = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[513])))
	fj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(fj)+72))
	if b1 == 0 {
		goto aJ
	}
	fk = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, b, b0)
	a = m.M
	t = fk
aK:
	if t != 0 {
		goto aL
	}
	E = 1138
	F = 0
	G = d
	goto b
au:
	if bZ == 0 {
		goto aF
	}
	goto D
aJ:
	fl = m.Env.PyObject_GetAttr(m, b, b0)
	a = m.M
	t = fl
	goto aK
aL:
	fm = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[512])))
	fn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(fn)+72))
	if b3 == 0 {
		goto aM
	}
	fo = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, b, b2)
	a = m.M
	I = fo
aN:
	if I != 0 {
		goto aO
	}
	aK = 0
	X = aK
	L = t
	Y = aK
	Z = aK
	aa = aK
	ab = d
	ac = 1138
	ad = aK
	goto e
aM:
	fp = m.Env.PyObject_GetAttr(m, b, b2)
	a = m.M
	I = fp
	goto aN
aO:
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(b5)+56))
	if bo == b4 {
		goto H
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if fq == 0 {
		goto H
	}
	b6 = 0
	b7 = m.G5
	aL = m.Env.PySlice_New(m, I, b7, b7)
	a = m.M
	if aL == b6 {
		goto I
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	i = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, t, aL)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < b8 {
		goto K
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = b9
	if b9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
K:
	if i == 0 {
		goto I
	}
	ca = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ca {
		goto L
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cb
	if cb != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	cc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cc {
		goto M
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cd
	if cd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
M:
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[514])))
	cg = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[513])))
	fs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fs)+76))
	if ch == 0 {
		goto aP
	}
	ft = m.T0[ch].(func(*base.Module, int32, int32, int32) int32)(m, b, cg, cf)
	a = m.M
	ci = ft
aQ:
	cj = 0
	if cj <= ci {
		goto aR
	}
	ew = 1139
	ex = cj
	goto J
aP:
	fu = m.Env.PyObject_SetAttr(m, b, cg, cf)
	a = m.M
	ci = fu
	goto aQ
aR:
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[511])))
	cm = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[512])))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(fv)+76))
	if cn == 0 {
		goto aS
	}
	fw = m.T0[cn].(func(*base.Module, int32, int32, int32) int32)(m, b, cm, cl)
	a = m.M
	co = fw
aT:
	cp = 0
	if cp <= co {
		goto aU
	}
	ew = 1140
	ex = cp
	goto J
aS:
	fx = m.Env.PyObject_SetAttr(m, b, cm, cl)
	a = m.M
	co = fx
	goto aT
aU:
	u = 0
aV:
	fy = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[515])))
	fz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(fz)+72))
	if cr == 0 {
		goto aW
	}
	fA = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, b, cq)
	a = m.M
	k = fA
aX:
	if k != 0 {
		goto aY
	}
	p = u
	q = 0
	r = d
	v = 1141
	s = i
	goto a
q:
	cM = *(*int32)(unsafe.Add(a, uint32(J)))
	if cM <= 1073741823 {
		goto aZ
	}
	z = J
	A = c
	B = aM
	C = 0
	D = d
	goto d
a0:
	a2 = Fn11827(m, i, j, 1)
	a = m.M
	if a2 != 0 {
		goto a1
	}
	S = 1144
	T = j
	U = 0
	V = d
	W = i
	goto c
aW:
	fB = m.Env.PyObject_GetAttr(m, b, cq)
	a = m.M
	k = fB
	goto aX
aY:
	fC = m.G9
	if k == fC {
		goto N
	}
	fD = m.G10
	if k == fD {
		goto N
	}
	fE = m.G5
	if k != fE {
		goto a2
	}
N:
	fF = m.G9
	cu = base.B2i32(k == fF)
a3:
	cv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cv {
		goto O
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cw
	if cw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	if cu == 0 {
		goto a4
	}
	J = i
	aM = u
	goto q
a2:
	cs = 0
	ct = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if cs <= ct {
		cu = ct
		goto a3
	}
	aw = k
	ax = u
	ay = cs
	az = d
	aA = 1141
	aB = i
	goto i
a4:
	cx = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cx {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cx + 1
a5:
	fG = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[516])))
	fH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(fH)+72))
	if cz == 0 {
		goto a6
	}
	fI = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, b, cy)
	a = m.M
	ai = fI
a7:
	if ai != 0 {
		goto a8
	}
	cA = 0
	ap = cA
	aq = b
	ar = u
	as = cA
	at = d
	au = 1142
	av = i
	goto p
a6:
	fJ = m.Env.PyObject_GetAttr(m, b, cy)
	a = m.M
	ai = fJ
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = ai
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[517])))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = b
	j = m.Env.PyObject_VectorcallMethod(m, fL, c+96, int32(-2147483646), int32(0))
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cB {
		goto P
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cC
	if cC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
P:
	cD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cD {
		goto Q
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cE
	if cE != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Q:
	if j == 0 {
		p = u
		q = 0
		r = d
		v = 1142
		s = i
		goto a
	}
	if u == 0 {
		goto x
	}
	cF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cF {
		goto x
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cG
	if cG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	fM = m.G9
	if j == fM {
		goto R
	}
	fN = m.G10
	if j == fN {
		goto R
	}
	fO = m.G5
	if j != fO {
		goto a9
	}
R:
	fP = m.G9
	cJ = base.B2i32(j == fP)
ba:
	if cJ == 0 {
		u = j
		goto aV
	}
	goto a0
a9:
	cH = 0
	cI = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if cH <= cI {
		cJ = cI
		goto ba
	}
	p = j
	q = cH
	r = d
	v = 1143
	s = i
	goto a
a1:
	cK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cK {
		J = a2
		aM = j
		goto q
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cL
	if cL != 0 {
		J = a2
		aM = j
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	J = a2
	aM = j
	goto q
aZ:
	cN = cM + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = cN
	aV = cN
	aC = J
	aD = aM
	aE = 0
	aF = d
	aW = J
	goto o
aG:
	fT = m.Env.PyObject_GetAttr(m, b, cO)
	a = m.M
	N = fT
	goto aH
aI:
	cQ = 0
	e = Fn11827(m, d, N, cQ)
	a = m.M
	if e == 0 {
		cR = 0
		aP = N
		aQ = cR
		aR = cR
		aS = d
		aT = 1148
		aU = cQ
		goto v
	}
	cS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cS {
		goto S
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cT
	if cT != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
S:
	fU = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[513])))
	fV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(fV)+72))
	if cV == 0 {
		goto bb
	}
	fW = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, b, cU)
	a = m.M
	O = fW
bc:
	if O != 0 {
		goto bd
	}
	E = 1149
	F = e
	G = d
	goto b
bb:
	fX = m.Env.PyObject_GetAttr(m, b, cU)
	a = m.M
	O = fX
	goto bc
bd:
	cW = m.Env.PyObject_Size(m, O)
	a = m.M
	if cW != -1 {
		goto be
	}
	bB = O
	bC = 1149
	bD = 0
T:
	bE = 0
	X = bE
	L = bB
	Y = bE
	Z = bE
	aa = e
	ab = d
	ac = bC
	ad = bD
	goto e
be:
	cX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cX {
		goto U
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cY
	if cY != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
U:
	aj = m.Env.PyLong_FromSsize_t(m, cW)
	a = m.M
	if aj == 0 {
		E = 1149
		F = e
		G = d
		goto b
	}
	bp = 0
	cZ = Fn11833(m, e, aj)
	a = m.M
	if !(bp <= cZ) {
		bB = aj
		bC = 1149
		bD = bp
		goto T
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c0 {
		goto V
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c1
	if c1 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
V:
	fY = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[513])))
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(fZ)+72))
	if cZ == 0 {
		goto bf
	}
	if a4 == 0 {
		goto bg
	}
	f0 = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, b, a3)
	a = m.M
	l = f0
bh:
	if l != 0 {
		goto bi
	}
	E = 1150
	F = e
	G = d
	goto b
W:
	ev = 0
	X = w
	L = l
	Y = ev
	Z = c5
	aa = e
	ab = d
	ac = 1150
	ad = ev
	goto e
bf:
	if a4 == 0 {
		goto bj
	}
	gd = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, b, a3)
	a = m.M
	Q = gd
bk:
	if Q != 0 {
		goto bl
	}
	E = 1154
	F = e
	G = d
	goto b
bg:
	f1 = m.Env.PyObject_GetAttr(m, b, a3)
	a = m.M
	l = f1
	goto bh
bi:
	f2 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[512])))
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if c3 == 0 {
		goto bm
	}
	f4 = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, b, c2)
	a = m.M
	w = f4
bn:
	if w != 0 {
		goto bo
	}
	bB = l
	bC = 1150
	bD = bp
	goto T
bm:
	f5 = m.Env.PyObject_GetAttr(m, b, c2)
	a = m.M
	w = f5
	goto bn
bo:
	bq = 0
	c4 = 1150
	br = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+56))
	if bs == bq {
		bG = w
		bH = l
		bI = bq
		bJ = br
		bK = e
		bL = c4
		goto w
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if f6 == 0 {
		bG = w
		bH = l
		bI = bq
		bJ = br
		bK = e
		bL = c4
		goto w
	}
	c5 = 0
	f7 = m.G5
	aN = m.Env.PySlice_New(m, w, e, f7)
	a = m.M
	if aN == c5 {
		goto W
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	P = m.T0[f8].(func(*base.Module, int32, int32) int32)(m, l, aN)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < c6 {
		goto X
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = c7
	if c7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
X:
	if P == 0 {
		goto W
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c8 {
		goto Y
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c9
	if c9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	da = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < da {
		goto Z
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = db
	if db != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Z:
	f9 = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[512])))
	ga = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(ga)+76))
	if dd == 0 {
		goto bp
	}
	gb = m.T0[dd].(func(*base.Module, int32, int32, int32) int32)(m, b, dc, e)
	a = m.M
	de = gb
bq:
	df = 0
	if df <= de {
		goto br
	}
	S = 1151
	T = df
	U = e
	V = d
	W = P
	goto c
bp:
	gc = m.Env.PyObject_SetAttr(m, b, dc, e)
	a = m.M
	de = gc
	goto bq
br:
	dg = *(*int32)(unsafe.Add(a, uint32(P)))
	if !(dg <= 1073741823) {
		a7 = P
		a8 = c
		a9 = e
		ba = d
		goto av
	}
	dh = dg + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = dh
	aV = dh
	aC = P
	aD = 0
	aE = e
	aF = d
	aW = P
	goto o
bj:
	ge = m.Env.PyObject_GetAttr(m, b, a3)
	a = m.M
	Q = ge
	goto bk
bl:
	di = m.Env.PyObject_Size(m, Q)
	a = m.M
	if di != -1 {
		goto bs
	}
	dm = 0
	dn = Q
	do = 1154
bt:
	dp = 0
	ap = dm
	aq = dn
	ar = dp
	as = e
	at = d
	au = do
	av = dp
	goto p
bu:
	dq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dq {
		goto aa
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dr
	if dr != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = g
	ds = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ds {
		goto ab
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dt
	if dt != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	gf = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[513])))
	gg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(gg)+72))
	if dv == 0 {
		goto bv
	}
	gh = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, b, du)
	a = m.M
	x = gh
bw:
	if x != 0 {
		goto bx
	}
	E = 1155
	F = e
	G = g
	goto b
bs:
	dj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dj {
		goto ac
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dk
	if dk != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ac:
	ak = m.Env.PyLong_FromSsize_t(m, di)
	a = m.M
	if ak == 0 {
		E = 1154
		F = e
		G = d
		goto b
	}
	dl = 0
	g = Fn11921(m, e, ak, dl)
	a = m.M
	if g != 0 {
		goto bu
	}
	dm = dl
	dn = ak
	do = 1154
	goto bt
bv:
	gi = m.Env.PyObject_GetAttr(m, b, du)
	a = m.M
	x = gi
	goto bw
bx:
	gj = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[512])))
	gk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(gk)+72))
	if dx == 0 {
		goto by
	}
	gl = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, b, dw)
	a = m.M
	R = gl
bz:
	if R != 0 {
		goto bA
	}
	dy = 0
	aP = x
	aQ = dy
	aR = e
	aS = g
	aT = 1155
	aU = dy
	goto v
by:
	gm = m.Env.PyObject_GetAttr(m, b, dw)
	a = m.M
	R = gm
	goto bz
bA:
	dz = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(dz)+56))
	if bt == 0 {
		goto ad
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if gn == 0 {
		goto ad
	}
	bu = 0
	dA = 1155
	dB = m.G5
	aO = m.Env.PySlice_New(m, R, dB, dB)
	a = m.M
	if aO == bu {
		bz = bu
		bA = dA
		goto y
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	h = m.T0[gp].(func(*base.Module, int32, int32) int32)(m, x, aO)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dC {
		goto ae
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dD
	if dD != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ae:
	if h == 0 {
		bz = bu
		bA = dA
		goto y
	}
	dE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dE {
		goto af
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dF
	if dF != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
af:
	dG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dG {
		goto ag
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dH
	if dH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ag:
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[514])))
	dK = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[513])))
	gq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(gq)+76))
	if dL == 0 {
		goto bB
	}
	gr = m.T0[dL].(func(*base.Module, int32, int32, int32) int32)(m, b, dK, dJ)
	a = m.M
	dM = gr
bC:
	dN = 0
	if dN <= dM {
		goto bD
	}
	S = 1156
	T = dN
	U = e
	V = g
	W = h
	goto c
y:
	ap = x
	aq = R
	ar = bz
	as = e
	at = g
	au = bA
	av = 0
	goto p
z:
	X = bv
	L = bw
	Y = 0
	Z = bx
	aa = e
	ab = g
	ac = by
	ad = h
	goto e
f:
	p = f
	q = e
	r = g
	v = ao
	s = h
	goto a
ad:
	gU = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gU
	gV = m.G1
	gW = m.G12
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_Format(m, gX, gV+61493, c+16)
	a = m.M
	bz = 0
	bA = 1155
	goto y
bB:
	gs = m.Env.PyObject_SetAttr(m, b, dK, dJ)
	a = m.M
	dM = gs
	goto bC
bD:
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[511])))
	dQ = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[512])))
	gt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(gt)+76))
	if dR == 0 {
		goto bE
	}
	gu = m.T0[dR].(func(*base.Module, int32, int32, int32) int32)(m, b, dQ, dP)
	a = m.M
	dS = gu
bF:
	dT = 0
	if dT <= dS {
		goto bG
	}
	S = 1157
	T = dT
	U = e
	V = g
	W = h
	goto c
bE:
	gv = m.Env.PyObject_SetAttr(m, b, dQ, dP)
	a = m.M
	dS = gv
	goto bF
bG:
	dU = 0
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[511])))
	dV = Fn11826(m, g, gx)
	a = m.M
	if !(dU <= dV) {
		S = 1158
		T = dU
		U = e
		V = g
		W = h
		goto c
	}
	if dV != 0 {
		goto bH
	}
	o = h
	K = 0
g:
	et = *(*int32)(unsafe.Add(a, uint32(o)))
	if et <= 1073741823 {
		goto bI
	}
	z = o
	A = c
	B = K
	C = e
	D = g
	goto d
bH:
	y = 0
bJ:
	gy = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[515])))
	gz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(gz)+72))
	if dX == 0 {
		goto bK
	}
	gA = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, b, dW)
	a = m.M
	n = gA
bL:
	if n != 0 {
		goto bM
	}
	p = y
	q = e
	r = g
	v = 1159
	s = h
	goto a
ah:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	o = es
	K = f
	goto g
bN:
	a6 = Fn11827(m, h, f, 1)
	a = m.M
	if a6 != 0 {
		goto bO
	}
	S = 1167
	T = f
	U = e
	V = g
	W = h
	goto c
bK:
	gB = m.Env.PyObject_GetAttr(m, b, dW)
	a = m.M
	n = gB
	goto bL
bM:
	gC = m.G9
	if n == gC {
		goto ai
	}
	gD = m.G10
	if n == gD {
		goto ai
	}
	gE = m.G5
	if n != gE {
		goto bP
	}
ai:
	gF = m.G9
	d0 = base.B2i32(n == gF)
bQ:
	d1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d1 {
		goto aj
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d2
	if d2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aj:
	if d0 == 0 {
		goto bR
	}
	o = h
	K = y
	goto g
bP:
	dY = 0
	dZ = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if dY <= dZ {
		d0 = dZ
		goto bQ
	}
	bv = dY
	bw = n
	bx = y
	by = 1159
	goto z
bR:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d3 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d3 + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = g
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[517])))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = b
	f = m.Env.PyObject_VectorcallMethod(m, gH, c+96, int32(-2147483646), int32(0))
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d4 {
		goto ak
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = d5
	if d5 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ak:
	if f == 0 {
		p = y
		q = e
		r = g
		v = 1160
		s = h
		goto a
	}
	if y == 0 {
		goto A
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d6 {
		goto A
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d7
	if d7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	d8 = 1161
	d9 = m.Env.PyObject_Size(m, f)
	a = m.M
	if d9 == -1 {
		ao = d8
		goto f
	}
	al = m.Env.PyLong_FromSsize_t(m, d9)
	a = m.M
	if al == 0 {
		ao = d8
		goto f
	}
	ea = 0
	eb = Fn11833(m, g, al)
	a = m.M
	if !(ea <= eb) {
		bv = ea
		bw = al
		bx = f
		by = 1161
		goto z
	}
	ec = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ec {
		goto al
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ed
	if ed != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
al:
	if eb == 0 {
		goto bT
	}
	gI = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[513])))
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(gJ)+76))
	if ef == 0 {
		goto bU
	}
	gK = m.T0[ef].(func(*base.Module, int32, int32, int32) int32)(m, b, ee, f)
	a = m.M
	eg = gK
bV:
	if 0 <= eg {
		goto bW
	}
	ao = 1162
	goto f
bT:
	gQ = m.G9
	if f == gQ {
		goto am
	}
	gR = m.G10
	if f == gR {
		goto am
	}
	gS = m.G5
	if f != gS {
		goto bX
	}
am:
	gT = m.G9
	ep = base.B2i32(f == gT)
bY:
	if ep == 0 {
		y = f
		goto bJ
	}
	goto bN
bU:
	gL = m.Env.PyObject_SetAttr(m, b, ee, f)
	a = m.M
	eg = gL
	goto bV
bW:
	gM = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[512])))
	gN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(gN)+76))
	if ei == 0 {
		goto bZ
	}
	gO = m.T0[ei].(func(*base.Module, int32, int32, int32) int32)(m, b, eh, g)
	a = m.M
	ej = gO
b0:
	if 0 <= ej {
		goto b1
	}
	ao = 1163
	goto f
bZ:
	gP = m.Env.PyObject_SetAttr(m, b, eh, g)
	a = m.M
	ej = gP
	goto b0
b1:
	am = 0
	an = Fn11789(m, f, am, am, am, c+124, am, am, am)
	a = m.M
	if an == 0 {
		ao = 1164
		goto f
	}
	a5 = Fn11827(m, h, an, 1)
	a = m.M
	if a5 == 0 {
		bv = 0
		bw = an
		bx = f
		by = 1164
		goto z
	}
	ek = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ek {
		goto an
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = el
	if el != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
an:
	em = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < em {
		o = a5
		K = f
		goto g
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = en
	if en == 0 {
		es = a5
		goto ah
	}
	o = a5
	K = f
	goto g
bX:
	eo = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= eo {
		ep = eo
		goto bY
	}
	ao = 1166
	goto f
bO:
	eq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eq {
		o = a6
		K = f
		goto g
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = er
	if er != 0 {
		o = a6
		K = f
		goto g
	}
	es = a6
	goto ah
bI:
	eu = et + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = eu
	aV = eu
	aC = o
	aD = K
	aE = e
	aF = g
	aW = o
	goto o
}
