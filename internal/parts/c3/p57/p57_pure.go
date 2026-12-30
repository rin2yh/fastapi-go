//go:build !arm64 && !amd64

package p57

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p56"
	"unsafe"
)

func Fn1003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn2125(m *base.Module, l0 int32) int32 {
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
	Fn2137(m, b2+13170, c, b2+1244)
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
	m.Env.PyErr_SetString(m, gc, ga+85327)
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
	b9 = m.Env.PyImport_AddModuleRef(m, b8+13360)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[2]))) = b9
	if b9 == 0 {
		b = bt
		c = 1
		goto a
	}
	ca = m.G1
	cb = m.Env.PyImport_AddModuleRef(m, ca+49106)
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
	gf = m.Env.PyObject_SetAttrString(m, gd, bu+71284, ge)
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
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bw + 13175
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bw + 38923
	ce = d + 48
	gh = m.Env.PyOS_snprintf(m, ce, int32(200), bw+58098, d+cd)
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
	ck = m.Env.PyBytes_FromStringAndSize(m, cj+89434, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[5]))) = ck
	if ck == 0 {
		b = ci
		c = 1
		goto a
	}
	cl = 0
	cm = m.G1
	cn = m.Env.PyUnicode_FromStringAndSize(m, cm+89434, cl)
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
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(gk+235056+bz))))
	as = cp
	aX = gl | 65280
	ad = bz + 1
aK:
	if aX&1 == 0 {
		goto aL
	}
	gm = m.G1
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(gm+235056+ad))))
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
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(gs+234880+a1))))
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
	cs = gp + 235056 + ad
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
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(gq+235056+ad+2))))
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
	m.Env.PyErr_SetString(m, ix, iv+57320)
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
	*(*int32)(unsafe.Add(a, uint32(gu+773172+a1+88))) = a3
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
	gx = *(*int32)(unsafe.Add(a, uint32(gw+773172+bJ)))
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
	cJ = Fn2126(m, 0, cI+628176, aB)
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
	gM = m.Env.PyDict_GetItemString(m, bL, gL+13175)
	a = m.M
	if gM != 0 {
		goto a1
	}
	cN = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[0])))
	gO = m.Env.PyDict_SetItemString(m, bL, cN+13175, gN)
	a = m.M
	if gO < 0 {
		goto e
	}
a1:
	gP = Fn2127(m)
	a = m.M
	if gP < 0 {
		goto e
	}
	gQ = Fn2128(m)
	a = m.M
	if gQ < 0 {
		goto e
	}
	gR = Fn2129(m)
	a = m.M
	if gR < 0 {
		goto e
	}
	gS = m.G38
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
	o = Fn2130(m, e)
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
	C = Fn2131(m, o)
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
	Q = Fn2132(m, C, o, cU, cU, gU, gV)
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
	gX = m.Env.PyDict_SetItemString(m, Q, gW+71720, e)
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
	ae = Fn2133(m, C, gZ, o, Q)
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
	s = Fn2130(m, k)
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
	g9 = m.Env.PyDict_SetItemString(m, l, g8+71720, f)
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
	at = Fn2134(m, g5)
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
	g = Fn2130(m, f)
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
	n = Fn2131(m, g)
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
	l = Fn2132(m, n, g, dg, dg, g6, g7)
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
	B = Fn2135(m, hm, hn, ho, hp)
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
	ht = m.G9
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
	V = Fn2133(m, n, hy, g, l)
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
	Fn2136(m, D, V)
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
	au = Fn2134(m, hE)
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
	p = Fn2130(m, h)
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
	F = Fn2131(m, p)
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
	R = Fn2132(m, F, p, dU, dU, hF, hG)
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
	hI = m.Env.PyDict_SetItemString(m, R, hH+71720, h)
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
	af = Fn2133(m, F, hK, p, R)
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
	av = Fn2134(m, hQ)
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
	q = Fn2130(m, i)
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
	G = Fn2131(m, q)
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
	S = Fn2132(m, G, q, eg, eg, hR, hS)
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
	hU = m.Env.PyDict_SetItemString(m, S, hT+71720, i)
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
	ag = Fn2133(m, G, hW, q, S)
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
	aw = Fn2134(m, h2)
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
	r = Fn2130(m, j)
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
	H = Fn2131(m, r)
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
	T = Fn2132(m, H, r, eA, eA, h3, h4)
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
	h6 = m.Env.PyDict_SetItemString(m, T, h5+71720, j)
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
	ah = Fn2133(m, H, h8, r, T)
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
	ax = Fn2134(m, ie)
	a = m.M
	if ax == 0 {
		b = 1
		c = 33
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ax
	ig = m.G54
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
	I = Fn2131(m, s)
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
	U = Fn2132(m, I, s, e2, e2, ii, ij)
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
	il = m.Env.PyDict_SetItemString(m, U, ik+71720, k)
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
	ai = Fn2133(m, I, in, s, U)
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
	m.Env.PyErr_SetString(m, iF, iD+13170)
	a = m.M
	goto d
aF:
	f7 = 0
	goto aG
}
func Fn4270(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4164(m, aF)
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
	Fn4273(m)
	a = m.M
	Fn4151(m, fn+29155, aB, fn+1647)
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
	Fn4268(m, ab, b+108, b+104, b+100)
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
	eh = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[36])))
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
	hK = m.G15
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
	hG = m.G28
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
	av = Fn4180(m, au, d1, d2)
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
	d8 = Fn4272(m, l0, av, b+124)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dx + 34448
	hb = m.G19
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_Format(m, hc, dx+48262, b+32)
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
	f3 = m.G15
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
	f5 = Fn4267(m, E, r)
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
	Fn4151(m, cH+29097, 42, cH+1647)
	a = m.M
	Fn4268(m, l1, b+116, b+112, b+120)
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
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[37])))
	Y = Fn4148(m, gg)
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
	fD = m.G13
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	m.Env.PyErr_SetString(m, fE, fC+48817)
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
	fF = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[38])))
	fG = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[39])))
	fH = m.Env.PyDict_SetItem(m, x, fF, fG)
	a = m.M
	if fH < 0 {
		l = l1
		n = a8
		goto b
	}
	b2 = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[40])))
	fJ = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[41])))
	fK = m.Env.PyDict_SetItem(m, x, fI, fJ)
	a = m.M
	if fK < 0 {
		l = l1
		n = a8
		goto b
	}
	ai = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[42])))
	fM = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[43])))
	fN = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[44])))
	fO = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[45])))
	aG = Fn4150(m, ai+656496, 8, fL, c, fM, fN, fO)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b6 + 29574
	fT = m.G19
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_Format(m, fU, b6+48262, b+64)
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
	fZ = m.G28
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
	X = Fn4180(m, ak, cc, cd)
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
	cj = Fn4272(m, l0, X, b+124)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cO + 12451
	gj = m.G19
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_Format(m, gk, cO+48262, b+48)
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
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[46])))
	z = Fn4148(m, gw)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = c0 + 12467
	gz = m.G19
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = m.Env.PyErr_Format(m, gA, c0+48262, b)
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
	cQ = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[47])))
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
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[48])))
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
	Fn4186(m, gJ, aO, aO, aO)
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
	gD = m.G28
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
	bq = Fn4180(m, am, c5, c6)
	a = m.M
	Fn4138(m, bp)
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
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gM
	aP = 56
	gN = m.G6
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	an = Fn4180(m, gO, b+84, -2147483647)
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
	Fn4186(m, an, ao, ao, gP)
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
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[50])))
	H = Fn4148(m, gR)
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
	gT = m.G28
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
	s = Fn4180(m, ap, di, dj)
	a = m.M
	Fn4138(m, bw)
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
	gV = m.G11
	if s == gV {
		goto aq
	}
	gW = m.G12
	if s == gW {
		goto aq
	}
	gX = m.G5
	if s != gX {
		goto bz
	}
aq:
	gY = m.G11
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
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[51])))
	B = Fn4148(m, ho)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dK + 34448
	hr = m.G19
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_Format(m, hs, dK+48262, b+16)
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
	hf = m.G28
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
	ar = Fn4180(m, aq, dC, dD)
	a = m.M
	Fn4138(m, bG)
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
	dH = Fn4272(m, l0, ar, b+124)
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
	hv = m.G28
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
	at = Fn4180(m, as, dP, dQ)
	a = m.M
	Fn4138(m, bK)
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
	dT = Fn4272(m, l0, at, b+124)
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
func Fn5680(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn5575(m, l0)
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
	Fn5688(m)
	a = m.M
	Fn5565(m, ej+79869, F, ej+1102)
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
	Fn5686(m, x, b+32, b+28, b+24)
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
	Fn5598(m, g4, bh, bh)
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
	g0 = m.G28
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
	ae = Fn5592(m, ad, dl, dm)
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
	ds = Fn5683(m, l0, ae, b+60)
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
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[53])))
	u = Fn5687(m, fW)
	a = m.M
	if u == 0 {
		aw = ap
		goto j
	}
	fX = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[54])))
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
	Fn5549(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ao
	Fn5549(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	fh = m.G15
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = Fn5685(m, l1, fi)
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
	ex = m.G13
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	m.Env.PyErr_SetString(m, ey, ew+48817)
	a = m.M
	d = l1
	e = bq
	goto a
aT:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	br = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	ez = m.G9
	eA = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[52])))
	if br == ez {
		goto aU
	}
	eB = m.G22
	if br != eB {
		goto aV
	}
aU:
	eC = Fn5682(m, aK, bs)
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
	P = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[55])))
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
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[56])))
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
	eK = m.G11
	if s == eK {
		goto U
	}
	eL = m.G12
	if s == eL {
		goto U
	}
	eM = m.G5
	if s != eM {
		goto a2
	}
U:
	eN = m.G11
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
	eH = m.G27
	if aL == eH {
		goto l
	}
	eI = m.G26
	if aL != eI {
		goto a4
	}
	if i != P {
		goto l
	}
	Q = 0
	goto m
a4:
	eJ = m.G10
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
	bB = Fn5683(m, l0, G, b+60)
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
	eW = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[57])))
	eX = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[58])))
	eY = m.Env.PyDict_SetItem(m, t, eW, eX)
	a = m.M
	if eY < 0 {
		d = l1
		e = aO
		goto a
	}
	bL = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[59])))
	e0 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[60])))
	e1 = m.Env.PyDict_SetItem(m, t, eZ, e0)
	a = m.M
	if e1 < 0 {
		d = l1
		e = aO
		goto a
	}
	R = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[61])))
	e3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[62])))
	e4 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[63])))
	e5 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[64])))
	an = Fn5563(m, R+678244, 8, e2, c, e3, e4, e5)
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
	Fn5684(m, l1, b+48, b+44, b+40)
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
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[56])))
	bN = 0
	U = m.Env.PyObject_VectorcallMethod(m, fa, b, int32(-2147483644), bN)
	a = m.M
	Fn5549(m, T)
	a = m.M
	if U == bN {
		goto G
	}
	bO = Fn5683(m, l0, U, b+60)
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
	Fn5585(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto d
aP:
	bU = m.G1
	Fn5565(m, bU+79630, 164, bU+1102)
	a = m.M
	Fn5686(m, l1, b+52, b+56, b+36)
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
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[65])))
	A = Fn5687(m, fl)
	a = m.M
	if A == 0 {
		g = 0
		h = bW
		goto b
	}
	fm = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fn = m.G28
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
	b3 = Fn5592(m, V, b1, b2)
	a = m.M
	Fn5549(m, aS)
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
	b6 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[66])))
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
	ft = m.G11
	if k == ft {
		goto aa
	}
	fu = m.G12
	if k == fu {
		goto aa
	}
	fv = m.G5
	if k != fv {
		goto bd
	}
aa:
	fw = m.G11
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
	cx = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[67])))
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
	f2 = m.G28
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
	Y = Fn5592(m, X, co, cp)
	a = m.M
	Fn5549(m, aX)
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
	cu = Fn5683(m, l0, Y, b+60)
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
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[68])))
	cD = m.Env.PyObject_VectorcallMethod(m, gj, b, int32(-2147483645), cC)
	a = m.M
	Fn5549(m, aq)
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
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[69])))
	v = Fn5687(m, gl)
	a = m.M
	if v == 0 {
		aw = ar
		goto j
	}
	gm = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[67])))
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
	gs = m.G28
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
	l = Fn5592(m, Z, cK, cL)
	a = m.M
	Fn5549(m, a4)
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
	gt = m.G11
	if l == gt {
		goto aj
	}
	gu = m.G12
	if l == gu {
		goto aj
	}
	gv = m.G5
	if l != gv {
		goto bu
	}
aj:
	gw = m.G11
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
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[67])))
	aa = m.Env.PyObject_VectorcallMethod(m, gA, b, int32(-2147483645), au)
	a = m.M
	Fn5549(m, at)
	a = m.M
	cX = 176
	if aa == au {
		g = au
		h = cX
		goto b
	}
	cY = Fn5683(m, l0, aa, b+60)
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
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[53])))
	w = Fn5687(m, gI)
	a = m.M
	if w == 0 {
		g = as
		h = av
		goto b
	}
	gJ = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[67])))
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
	gO = m.G28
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
	ac = Fn5592(m, ab, c7, c8)
	a = m.M
	Fn5549(m, a9)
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
	dd = Fn5683(m, l0, ac, b+60)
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
func Fn6596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eJ, b, bU, eK, aQ, bV, bo, bW, bp, bX, bq, eL, eM, br, bY, bs int32
	var bZ, aR, eN, eO, eP, bt, eQ, eR, b0, bu, bv, b1, eS, b2, b3, bw int32
	var I, J, eT, eU, eV, eW, b4, p, n, b5, b6, eX, eY, b7, eZ, e0 int32
	var e1, j, e2, al, e3, e4, bx, e5, e6, e7, q, e8, e9, fa, fb, fc int32
	var by, b8, b9, ca, cb, cc, fd, am, cd, ce, cf, cg, ch, fe, bz, ff int32
	var an, ci, cj, fg, fh, fi, ck, bA, t, fj, fk, aS, aT, cl, cm, cn int32
	var co, K, ao, cp, cq, cr, e, cs, ct, bB, cu, cv, cw, cx, fl, cy int32
	var fm, cz, fn, fo, k, cA, fp, fq, c, cB, bC, cC, cD, cE, bD, fr int32
	var fs, ft, fu, cF, cG, cH, cI, bE, fv, fw, d, cJ, cK, cL, fx, cM int32
	var fy, fz, fA, fB, cN, fC, fD, cO, fE, cP, cQ, cR, cS, D, cT, cU int32
	var fF, fG, bF, bG, cV, cW, fH, aU, aV, ap, bH, bI, r, cX, cY, L int32
	var f, g, bJ, fI, u, cZ, c0, c1, aq, c2, c3, c4, fJ, c5, fK, c6 int32
	var fL, fM, o, bK, c7, c8, c9, da, fN, fO, fP, fQ, l, db, dc, dd int32
	var de, fR, fS, N, df, bL, dg, dh, di, dj, fT, dk, dl, dm, dn, do int32
	var dp, bM, ar, dq, fU, fV, as, dr, ds, dt, du, dv, aW, fW, h, dw int32
	var dx, dy, dz, fX, fY, bN, aX, dA, dB, dC, dD, i, fZ, dE, f0, dF int32
	var f1, f2, E, bO, dG, f3, f4, f5, dH, dI, dJ, f6, f7, f8, f9, ga int32
	var v, dK, dL, dM, dN, gb, dO, gc, dP, gd, ge, aY, dQ, dR, dS, aZ int32
	var dT, dU, O, P, dV, gf, bP, gg, at, dW, dX, gh, gi, gj, dY, s int32
	var gk, dZ, gl, d0, gm, gn, au, d1, d2, d3, d4, d5, a0, d6, d7, bQ int32
	var a1, av, a2, aw, Q, R, S, T, U, V, W, X, Y, d8, ax, F int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, d9, ea, eb, bR, Z, aa, ab int32
	var ac, a3, a4, a5, a6, a7, bS, ad, ae, af, ag, ah, ai, aj, ak, ec int32
	var aH, aI, aJ, aK, aL, aM, a8, aN, G, H, a9, ed, ee, ba, ef, eg int32
	var eh, ei, ej, ek, el, bT, bb, bc, bd, be, bf, bg, bh, bi, em, en int32
	var w, x, y, z, A, B, C, eo, ep, eq, er, es, et, eu, ev, ew int32
	var ex, ey, ez, bj, eA, eB, bk, eC, eD, aO, bl, gp, gq, gr, bm, eE int32
	var eF, bn, eG, eH, eI, aP int32
	var gs int64
	_, _, _ = eP, fA, gr
	eJ = m.G0
	b = eJ - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bU = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eK
	gs = *(*int64)(unsafe.Add(a, uint32(bU)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gs
	if l3 == 0 {
		goto G
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ < 0 {
		goto e
	}
	if aQ == 0 {
		goto G
	}
	bV = l1 + l2<<2
	switch l2 {
	case 0:
		goto am
	case 1:
		goto H
	case 2:
		goto an
	default:
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR + 17533
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aR + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aR + 18628
	eN = m.G13
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, aR+88888, b+16)
	a = m.M
f:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bn == 0 {
		goto n
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eG {
		goto n
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = eH
	if eH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
n:
	eI = m.G1
	Fn6328(m, eI+17432, 350, eI+2057)
	a = m.M
	aP = 0
g:
	m.G0 = b + 112
	return aP
e:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bm == 0 {
		goto f
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eE {
		goto f
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = eF
	if eF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	goto f
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bl + 17533
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bl + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl + 18628
	gp = m.G13
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_Format(m, gq, bl+88888, b+48)
	a = m.M
	goto e
ap:
	aO = I + 2
	goto a
aq:
	aO = I + 3
	goto a
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eX = m.G9
	eY = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[72])))
	if b6 == eX {
		goto ar
	}
	eZ = m.G22
	if b6 != eZ {
		goto as
	}
ar:
	e0 = Fn6569(m, n, b7)
	a = m.M
	j = e0
at:
	if j != 0 {
		goto au
	}
	eb = 352
av:
	bR = 0
	Z = bR
	aa = bR
	ab = eb
	ac = bR
b:
	a3 = Z
	a4 = aa
	a5 = 0
	a6 = ab
	a7 = ac
o:
	bS = 0
	ad = a3
	ae = a4
	af = a5
	ag = bS
	ah = bS
	ai = a6
	aj = a7
	ak = bS
c:
	ec = 0
	aH = ad
	aI = ec
	aJ = ae
	aK = af
	aL = ag
	aM = ah
	a8 = ai
	aN = aj
	G = ak
	H = ec
p:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a9 == 0 {
		goto q
	}
	ed = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ed {
		goto q
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ee
	if ee != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
q:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ba == 0 {
		goto r
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ef {
		goto r
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eg
	if eg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
r:
	if H == 0 {
		goto s
	}
	eh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eh {
		goto s
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ei
	if ei != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
s:
	if G == 0 {
		goto t
	}
	ej = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ej {
		goto t
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ek
	if ek != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	el = m.G1
	Fn6328(m, el+17432, a8, el+2057)
	a = m.M
	bT = 0
	if aN == bT {
		w = aH
		x = bT
		y = aI
		z = aJ
		A = aK
		B = aL
		C = aM
		goto i
	}
	bb = aH
	bc = bT
	bd = aI
	be = aJ
	bf = aK
	bg = aL
	bh = aM
	bi = aN
aw:
	em = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < em {
		w = bb
		x = bc
		y = bd
		z = be
		A = bf
		B = bg
		C = bh
		goto i
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = en
	if en != 0 {
		w = bb
		x = bc
		y = bd
		z = be
		A = bf
		B = bg
		C = bh
		goto i
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	w = bb
	x = bc
	y = bd
	z = be
	A = bf
	B = bg
	C = bh
i:
	if z == 0 {
		goto u
	}
	eo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eo {
		goto u
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ep
	if ep != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	if w == 0 {
		goto v
	}
	eq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eq {
		goto v
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = er
	if er != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	if A == 0 {
		goto w
	}
	es = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < es {
		goto w
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = et
	if et != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	if B == 0 {
		goto x
	}
	eu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eu {
		goto x
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ev
	if ev != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	if C == 0 {
		goto y
	}
	ew = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ew {
		goto y
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ex
	if ex != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	if y == 0 {
		goto z
	}
	ey = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ey {
		goto z
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ez
	if ez != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bj == 0 {
		goto A
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eA {
		goto A
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = eB
	if eB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
A:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bk == 0 {
		aP = x
		goto g
	}
	eC = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eC {
		aP = x
		goto g
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eD
	if eD != 0 {
		aP = x
		goto g
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	aP = x
	goto g
I:
	b0 = (2 - l2) & 3
	if b0 == 0 {
		bw = l2
		goto ax
	}
	bu = l2
	bv = b + 80 + l2<<2
	b1 = b0
ay:
	eS = *(*int32)(unsafe.Add(a, uint32(bv)))
	if eS == 0 {
		aO = bu
		goto a
	}
	b2 = bu + 1
	b3 = b1 + -1
	if b3 != 0 {
		bu = b2
		bv = bv + 4
		b1 = b3
		goto ay
	}
	bw = b2
ax:
	if uint32(l2+1) < 3 {
		goto h
	}
	I = bw
	J = b + 80 + bw<<2
az:
	eT = *(*int32)(unsafe.Add(a, uint32(J)))
	if eT == 0 {
		aO = I
		goto a
	}
	eU = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if eU != 0 {
		goto aA
	}
	aO = I + 1
	goto a
am:
	bt = 0
	eQ = m.G1
	eR = Fn6525(m, l3, bV, b+88, bt, b+80, l2, aQ, eQ+17533, bt)
	a = m.M
	if eR < bt {
		goto e
	}
	goto I
G:
	if l2 != 2 {
		goto ao
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < bY {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = bY + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < bZ {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = bZ + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bs
	goto h
H:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < bX {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = bX + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bp
	bq = 0
	eL = m.G1
	eM = Fn6525(m, l3, bV, b+88, bq, b+80, l2, aQ, eL+17533, bq)
	a = m.M
	if eM < bq {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto I
an:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bW {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = bW + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo
	goto H
aA:
	eV = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if eV == 0 {
		goto ap
	}
	eW = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if eW == 0 {
		goto aq
	}
	b4 = I + 4
	if b4 != 2 {
		I = b4
		J = J + 16
		goto az
	}
	goto h
as:
	e1 = m.Env.PyObject_GetItem(m, n, b7)
	a = m.M
	j = e1
	goto at
au:
	e2 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[73])))
	e3 = m.G5
	if al != e3 {
		goto aF
	}
	e4 = m.G5
	if j != e4 {
		goto j
	}
	am = 1
k:
	cd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cd {
		goto J
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ce
	if ce != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	if am != 0 {
		goto aG
	}
	cf = 0
	O = cf
	P = cf
aH:
	dV = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[74])))
	bP = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[75])))
	gg = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, gf, bP, gg)
	a = m.M
	if at == 0 {
		goto aI
	}
	dW = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dW {
		s = at
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dW + 1
	s = at
K:
	gk = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[76])))
	gl = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(gl)+72))
	if d0 == 0 {
		goto aJ
	}
	gm = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, s, dZ)
	a = m.M
	au = gm
aK:
	if au != 0 {
		goto aL
	}
	d1 = O
	d2 = s
	d3 = P
	d4 = 363
	d5 = 0
aM:
	a0 = 0
	Q = d1
	R = d2
	S = d3
	T = a0
	U = a0
	V = a0
	W = d4
	X = d5
	Y = a0
d:
	d8 = 0
	ax = Q
	F = R
	ay = S
	az = T
	aA = U
	aB = V
	aC = W
	aD = X
	aE = Y
	aF = d8
	aG = d8
l:
	d9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d9 {
		goto L
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ea
	if ea != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
L:
	aH = ax
	aI = aG
	aJ = ay
	aK = az
	aL = aA
	aM = aB
	a8 = aC
	aN = aD
	G = aE
	H = aF
	goto p
M:
	Z = O
	aa = P
	ab = 363
	ac = 0
	goto b
aL:
	d6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d6 {
		goto N
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d7
	if d7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	bQ = m.Env.PyDict_New(m)
	a = m.M
	if bQ != 0 {
		goto aN
	}
	a1 = 0
	ad = O
	ae = P
	af = a1
	ag = a1
	ah = a1
	ai = 363
	aj = a1
	ak = au
	goto c
aO:
	fd = m.Env.PyUnicode_Equal(m, j, al)
	a = m.M
	am = base.B2i32(fd != 0)
	goto k
j:
	q = m.Env.PyObject_RichCompare(m, j, al, int32(2))
	a = m.M
	if q != 0 {
		goto aP
	}
	cb = 0
aQ:
	cc = 0
	d1 = cc
	d2 = j
	d3 = cc
	d4 = 352
	d5 = cb
	goto aM
aF:
	bx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e5 = m.G27
	if bx == e5 {
		goto j
	}
	e6 = m.G26
	if bx != e6 {
		goto aR
	}
	if j != al {
		goto j
	}
	am = 1
	goto k
aR:
	e7 = m.G10
	if bx != e7 {
		goto j
	}
	if j != al {
		goto aO
	}
	am = 1
	goto k
aP:
	e8 = m.G11
	if q == e8 {
		goto O
	}
	e9 = m.G12
	if q == e9 {
		goto O
	}
	fa = m.G5
	if q != fa {
		goto aS
	}
O:
	fb = m.G11
	by = base.B2i32(q == fb)
aT:
	b8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b8 {
		goto P
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b9
	if b9 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	ca = 0
	if ca <= by {
		am = by
		goto k
	}
	cb = ca
	goto aQ
aS:
	fc = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	by = fc
	goto aT
aG:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cg
	ch = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[74])))
	bz = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[77])))
	ff = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, fe, bz, ff)
	a = m.M
	if an == cg {
		goto aU
	}
	ci = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ci {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = ci + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	t = an
aW:
	fj = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fk = m.G28
	if fj == fk {
		goto aX
	}
	K = 0
	ao = t
	cp = b + 92
	cq = -2147483647
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	cr = 0
	e = Fn6326(m, ao, cp, cq, cr)
	a = m.M
	if K == cr {
		goto B
	}
	cs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cs {
		goto B
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ct
	if ct != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
B:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bB
	cu = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cu {
		goto Q
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cv
	if cv != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if e != 0 {
		goto aZ
	}
	cw = bB
a0:
	cx = 0
	Z = cx
	aa = cx
	ab = 353
	ac = cw
	goto b
aZ:
	fl = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[78])))
	fm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(fm)+72))
	if cz == 0 {
		goto a1
	}
	fn = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, p, cy)
	a = m.M
	k = fn
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	if k == 0 {
		dU = bB
		goto R
	}
	cA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cA {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cA + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	c = m.Env.PyObject_VectorcallMethod(m, fq, b+88, int32(-2147483646), int32(0))
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(k)))
	if cB < 1073741824 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
C:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bD
	if c == bD {
		dU = bD
		goto R
	}
	fr = m.G11
	if c == fr {
		goto S
	}
	fs = m.G12
	if c == fs {
		goto S
	}
	ft = m.G5
	if c != ft {
		goto a5
	}
S:
	fu = m.G11
	cH = base.B2i32(c == fu)
a6:
	if cH == 0 {
		O = c
		P = e
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cI {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cI + 1
a7:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bE
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	d = m.Env.PyObject_VectorcallMethod(m, fw, b+88, int32(-2147483647), bE)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cJ {
		goto T
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cK
	if cK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if d != 0 {
		goto a8
	}
	Z = c
	aa = e
	ab = 356
	ac = bE
	goto b
aU:
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj == 0 {
		goto U
	}
	fg = m.G15
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_GivenExceptionMatches(m, cj, fh)
	a = m.M
	if fi != 0 {
		goto a9
	}
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ck
	cw = ck
	goto a0
U:
	bA = Fn6335(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bA
	if bA != 0 {
		t = bA
		goto aW
	}
	eb = 353
	goto av
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
aX:
	aS = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cl {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cl + 1
ba:
	cm = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cm {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cm + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aT
	cn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cn {
		goto V
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = co
	if co != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
V:
	K = aS
	ao = aT
	cp = b + 88
	cq = 2
	goto aY
a1:
	fo = m.Env.PyObject_GetAttr(m, p, cy)
	a = m.M
	k = fo
	goto a2
R:
	Z = 0
	aa = e
	ab = 354
	ac = dU
	goto b
a4:
	bC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bC
	if bC == 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cD = bC
bd:
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cE
	if cE != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto C
bc:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cC {
		goto C
	}
	cD = cC
	goto bd
a5:
	cF = 0
	cG = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if cF <= cG {
		cH = cG
		goto a6
	}
	Z = c
	aa = e
	ab = 355
	ac = cF
	goto b
a8:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cL
	fx = m.G5
	if d == fx {
		cM = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = cM + 13808
		fy = m.G4
		fz = *(*int32)(unsafe.Add(a, uint32(fy)))
		fA = m.Env.PyErr_Format(m, fz, cM+89139, b)
		a = m.M
		fB = m.G5
		a3 = c
		a4 = e
		a5 = fB
		a6 = 357
		a7 = cL
		goto o
	}
	cN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fC = m.G9
	fD = m.G1
	if cN == fC {
		goto be
	}
	cO = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[81])))
	fE = m.G22
	if cN != fE {
		goto bf
	}
be:
	cP = m.Env.PyDict_Size(m, d)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if cQ <= 1073741823 {
		goto bg
	}
	ap = d
	bH = cP
	bI = 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap
	if ap != 0 {
		r = ap
		cX = bH
		cY = bI
		goto X
	}
	a3 = c
	a4 = e
	a5 = d
	a6 = 357
	a7 = 0
	goto o
X:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	f = L
	g = L
bh:
	bJ = 0
	fI = Fn6572(m, r, cX, b+100, b+108, b+104, cY)
	a = m.M
	switch fI + 1 {
	case 0:
		ax = c
		F = r
		ay = e
		az = d
		aA = f
		aB = g
		aC = 357
		aD = L
		aE = bJ
		aF = bJ
		aG = bJ
		goto l
	case 1:
		goto bi
	default:
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if f == 0 {
		goto D
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cZ {
		goto D
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c0
	if c0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c1
	aq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if g == c1 {
		goto E
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c2 {
		goto E
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c3
	if c3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c4
	fJ = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[82])))
	fK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(fK)+72))
	if c6 == c4 {
		goto bj
	}
	fL = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, p, c5)
	a = m.M
	o = fL
bk:
	bK = 358
	if o == 0 {
		goto Y
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+52))
	c9 = *(*int32)(unsafe.Add(a, uint32(c7)+56))
	if c9 == 0 {
		goto Z
	}
	da = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	if da == 0 {
		goto Z
	}
	fN = m.T0[da].(func(*base.Module, int32, int32) int32)(m, o, u)
	a = m.M
	l = fN
aa:
	if l != 0 {
		goto bl
	}
	db = 0
	ax = c
	F = r
	ay = e
	az = d
	aA = u
	aB = aq
	aC = bK
	aD = L
	aE = db
	aF = o
	aG = db
	goto l
ab:
	r = D
	cX = 0
	cY = cS
	goto X
bf:
	if cO == 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	cS = 0
	D = m.Env.PyObject_VectorcallMethod(m, cO, b+88, int32(-2147483647), cS)
	a = m.M
	if D != 0 {
		goto bn
	}
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cT
	a3 = c
	a4 = e
	a5 = d
	a6 = 357
	a7 = cT
	goto o
bg:
	cR = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cQ + cR
	ap = d
	bH = cP
	bI = cR
	goto W
m:
	ap = aU
	bH = aV
	bI = 0
	goto W
bm:
	fH = m.Env.PyObject_GetIter(m, d)
	a = m.M
	aU = fH
	aV = 0
	goto m
bn:
	cU = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fF = m.G21
	if cU == fF {
		goto ab
	}
	fG = m.G20
	if cU == fG {
		goto ab
	}
	bF = m.Env.PyObject_GetIter(m, D)
	a = m.M
	bG = 0
	cV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cV {
		aU = bF
		aV = bG
		goto m
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cW
	if cW != 0 {
		aU = bF
		aV = bG
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	aU = bF
	aV = bG
	goto m
Y:
	Q = c
	R = r
	S = e
	T = d
	U = u
	V = aq
	W = bK
	X = L
	Y = 0
	goto d
bi:
	dm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dm {
		goto ac
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dn
	if dn != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ac:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	dp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dp {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dp + 1
bo:
	bM = 359
	ar = m.Env.PyDict_New(m)
	a = m.M
	if ar != 0 {
		goto bp
	}
	ad = c
	ae = e
	af = d
	ag = f
	ah = g
	ai = bM
	aj = do
	ak = 0
	goto c
bj:
	fM = m.Env.PyObject_GetAttr(m, p, c5)
	a = m.M
	o = fM
	goto bk
Z:
	if c8 == 0 {
		goto bq
	}
	fO = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	if fO != 0 {
		fP = Fn6336(m, o, u)
		a = m.M
		l = fP
		goto aa
	}
bq:
	fQ = Fn6337(m, o, u)
	a = m.M
	l = fQ
	goto aa
bl:
	dc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dc {
		goto ad
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dd
	if dd != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ad:
	de = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < de {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = de + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	N = m.Env.PyObject_VectorcallMethod(m, fS, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	df = *(*int32)(unsafe.Add(a, uint32(l)))
	if df < 1073741824 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
F:
	if N == 0 {
		goto Y
	}
	dj = 0
	fT = m.Env.PyObject_SetItem(m, d, u, N)
	a = m.M
	if dj <= fT {
		goto bt
	}
	Q = c
	R = r
	S = e
	T = d
	U = u
	V = aq
	W = bK
	X = 0
	Y = dj
	goto d
bs:
	bL = df + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL == 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dh = bL
bv:
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = di
	if di != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto F
bu:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dg {
		goto F
	}
	dh = dg
	goto bv
bt:
	dk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dk {
		goto ae
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dl
	if dl != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	f = u
	g = aq
	goto bh
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
	dq = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	as = m.Env.PyObject_VectorcallMethod(m, fV, b+88, int32(-2147483645), int32(0))
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dr {
		goto af
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ds
	if ds != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dt = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dt {
		goto ag
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = du
	if du != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ag:
	if as == 0 {
		dv = 0
		ad = c
		ae = e
		af = d
		ag = f
		ah = g
		ai = bM
		aj = dv
		ak = dv
		goto c
	}
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as
	fW = m.G9
	h = Fn6326(m, fW, b+92, -2147483647, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aW
	dw = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dw {
		goto ah
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dx
	if dx != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ah:
	if h != 0 {
		goto bw
	}
	dy = 0
	dK = aW
	dL = bM
	dM = dy
	dN = dy
bx:
	aH = c
	aI = dK
	aJ = e
	aK = d
	aL = f
	aM = g
	a8 = dL
	aN = dM
	G = dN
	H = 0
	goto p
by:
	gb = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[86])))
	gc = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if dP == 0 {
		goto bz
	}
	gd = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, v, dO)
	a = m.M
	aY = gd
bA:
	if aY != 0 {
		goto bB
	}
	dQ = 0
	ax = c
	F = v
	ay = e
	az = d
	aA = f
	aB = g
	aC = 362
	aD = h
	aE = dQ
	aF = dQ
	aG = i
	goto l
bw:
	dz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dz {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dz + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	fX = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	bN = 0
	aX = m.Env.PyObject_VectorcallMethod(m, fY, b+88, int32(-2147483646), bN)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dA {
		goto ai
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dB
	if dB != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ai:
	if aX == 0 {
		ad = c
		ae = e
		af = d
		ag = f
		ah = g
		ai = 360
		aj = h
		ak = bN
		goto c
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dC {
		goto aj
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dD
	if dD != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aj:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		ad = c
		ae = e
		af = d
		ag = f
		ah = g
		ai = 361
		aj = h
		ak = bN
		goto c
	}
	fZ = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[88])))
	f0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(f0)+72))
	if dF == 0 {
		goto bD
	}
	f1 = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, p, dE)
	a = m.M
	E = f1
bE:
	bO = 361
	if E != 0 {
		goto bF
	}
	Q = c
	R = i
	S = e
	T = d
	U = f
	V = g
	W = bO
	X = h
	Y = 0
	goto d
bD:
	f2 = m.Env.PyObject_GetAttr(m, p, dE)
	a = m.M
	E = f2
	goto bE
bF:
	dG = 0
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[88])))
	f5 = m.Env.PyDict_SetItem(m, i, f4, E)
	a = m.M
	if !(dG <= f5) {
		ax = c
		F = i
		ay = e
		az = d
		aA = f
		aB = g
		aC = bO
		aD = h
		aE = E
		aF = dG
		aG = 0
		goto l
	}
	dH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dH {
		goto ak
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dI
	if dI != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ak:
	dJ = 0
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[84])))
	f8 = m.Env.PyDict_SetItem(m, i, f7, h)
	a = m.M
	if f8 < dJ {
		Q = c
		R = i
		S = e
		T = d
		U = f
		V = g
		W = bO
		X = h
		Y = dJ
		goto d
	}
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[75])))
	v = Fn6325(m, ga)
	a = m.M
	if v != 0 {
		goto by
	}
	dK = i
	dL = 362
	dM = h
	dN = 0
	goto bx
bz:
	ge = m.Env.PyObject_GetAttr(m, v, dO)
	a = m.M
	aY = ge
	goto bA
bB:
	dR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dR {
		goto al
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dS
	if dS != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
al:
	aZ = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aZ == 0 {
		aH = c
		aI = i
		aJ = e
		aK = d
		aL = f
		aM = g
		a8 = 362
		aN = h
		G = aY
		H = 0
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+16)) = aY
	dT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dT {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dT + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(aZ)+20)) = i
	bb = c
	bc = aZ
	bd = i
	be = e
	bf = d
	bg = f
	bh = g
	bi = h
	goto aw
aI:
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto bH
	}
	gh = m.G15
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_GivenExceptionMatches(m, dX, gi)
	a = m.M
	if gj == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bH:
	dY = Fn6335(m, bP)
	a = m.M
	if dY == 0 {
		goto M
	}
	s = dY
	goto K
aJ:
	gn = m.Env.PyObject_GetAttr(m, s, dZ)
	a = m.M
	au = gn
	goto aK
aN:
	av = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = av
	if av == 0 {
		a2 = 0
		Q = O
		R = bQ
		S = P
		T = a2
		U = a2
		V = a2
		W = 363
		X = a2
		Y = au
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = bQ
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = au
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	w = O
	x = av
	y = aw
	z = P
	A = aw
	B = aw
	C = aw
	goto i
}
func Fn7401(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var gb, e, cd, gc, bs, gd, aC, ce, cf, ge, gf, gg, cg, w, gh, ch int32
	var gi, ci, gj, gk, x, cj, ck, gl, cl, gm, cm, gn, gp, k, a5, cn int32
	var co, gq, cp, gr, cq, bt, gs, gt, bu, cr, gu, gv, gw, gx, cs, ct int32
	var c, cu, cv, gy, gz, gA, gB, cw, cx, cy, cz, cA, cB, bv, cC, gC int32
	var bw, gD, aD, cD, cE, gE, gF, gG, cF, y, gH, cG, gI, cH, gJ, gK int32
	var g, cI, cJ, cK, cL, gL, bx, gM, aE, cM, cN, gN, gO, gP, cO, z int32
	var gQ, cP, gR, cQ, gS, gT, am, cR, cS, cT, gU, gV, p, cU, cV, cW int32
	var cX, cY, cZ, c0, c1, c2, gW, gX, c3, an, c4, by, c5, c6, c7, bz int32
	var bA, b, c8, c9, da, db, gY, aF, gZ, g0, bB, g1, g2, g3, g4, dc int32
	var A, g5, g6, g7, g8, g9, bC, dd, de, df, dg, ha, aG, hb, hc, bD int32
	var hd, he, hf, hg, dh, B, hh, hi, hj, hk, hl, bE, di, dj, dk, dl int32
	var hm, aH, hn, ho, bF, hp, hq, hr, hs, dm, C, ht, hu, hv, hw, hx int32
	var bG, dn, do, dp, dq, dr, bH, hy, hz, ds, dt, hA, hB, du, dv, hC int32
	var hD, dw, dx, dy, dz, aI, hE, hF, hG, hH, d, hI, hJ, E, hK, dA int32
	var hL, dB, hM, hN, S, dC, dD, dE, dF, hO, hP, dG, dH, dI, hQ, hR int32
	var F, hS, dJ, hT, dK, hU, hV, n, dL, dM, dN, dO, hW, hX, dP, f int32
	var dQ, bI, dR, dS, dT, hY, hZ, h0, h1, dU, dV, h2, h3, G, h4, dW int32
	var h5, dX, h6, h7, T, dY, dZ, d0, h8, h9, d1, d2, d3, ia, ib, H int32
	var ic, d4, id, d5, ie, ig, o, d6, d7, ih, ii, ij, ik, d8, d9, ea int32
	var eb, ec, il, im, I, in, ed, io, ee, ip, iq, D, ef, eg, eh, ir int32
	var is, J, it, ei, iu, ej, iv, iw, U, ek, el, a6, h, em, en, bJ int32
	var ix, eo, ep, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, a7, iJ int32
	var bK, a8, eq, i, iK, iL, K, iM, er, iN, es, iO, iP, V, et, eu int32
	var j, ev, ew, bL, iQ, ex, ey, iR, iS, iT, iU, iV, iW, iX, iY, iZ int32
	var i0, i1, a9, i2, ba, bM, ez, q, i3, i4, eA, i5, i6, eB, eC, eD int32
	var eE, eF, bN, eG, eH, eI, eJ, r, i7, bO, eK, i8, i9, eL, ja, bP int32
	var eM, jb, jc, eN, eO, bb, bQ, bR, bS, bT, bU, eP, eQ, bV, jd, je int32
	var eR, bc, bd, eS, eT, eU, eV, eW, eX, eY, eZ, W, e0, jf, bW, e1 int32
	var jg, jh, l, ji, jj, L, jk, jl, bX, bY, e2, e3, e4, e5, e6, e7 int32
	var aJ, bZ, b0, e8, e9, N, fa, fb, fc, fd, fe, ff, fg, fh, jm, be int32
	var bf, bg, b1, b2, b3, b4, b5, b6, fi, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, fj, fk, b7, X, Y, fl, fm, fn, fo, fp, fq, fr, jn, b8, fs int32
	var ft, bh, fu, fv, fw, fx, fy, fz, bi, fA, fB, fC, fD, fE, fF, fG int32
	var fH, jo, b9, ca, fI, s, t, u, v, fJ, jp, aS, aT, aU, bj, bk int32
	var bl, bm, bn, bo, bp, bq, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT int32
	var fU, Z, aa, ab, ac, ad, ae, af, ao, ap, aq, ar, as, at, au, fV int32
	var fW, aV, aW, aX, aY, aZ, a0, av, aw, ax, ay, az, aA, fX, fY, a1 int32
	var br, a2, a3, a4, fZ, cb, f0, cc, f1, f2, f3, jq, O, ag, ah, P int32
	var Q, R, f4, ai, aj, ak, al, f5, f6, f7, f8, f9, ga, aB int32
	gb = m.G0
	e = gb - 16
	m.G0 = e
	cd = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[89])))
	bs = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[90])))
	gd = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, gc, bs, gd)
	a = m.M
	if aC == 0 {
		goto aU
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ce {
		w = aC
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ce + 1
	w = aC
D:
	gh = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[91])))
	gi = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(gi)+72))
	if ci == 0 {
		goto aV
	}
	gj = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, w, ch)
	a = m.M
	x = gj
aW:
	if x != 0 {
		goto aX
	}
	aS = w
	aT = 115
	aU = 0
h:
	bj = 0
	bk = aS
	bl = bj
	bm = aT
	bn = aU
	bo = bj
	bp = bj
	bq = bj
aY:
	fK = *(*int32)(unsafe.Add(a, uint32(bk)))
	if fK <= 1073741823 {
		goto aZ
	}
	Z = bl
	aa = bm
	ab = bn
	ac = bo
	ad = bp
	ae = 0
	af = bq
d:
	if af == 0 {
		aV = Z
		aW = aa
		aX = ab
		aY = ac
		aZ = ad
		a0 = ae
		goto l
	}
	ao = Z
	ap = aa
	aq = ab
	ar = ac
	as = ad
	at = ae
	au = af
m:
	fV = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fV {
		aV = ao
		aW = ap
		aX = aq
		aY = ar
		aZ = as
		a0 = at
		goto l
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fW
	if fW != 0 {
		aV = ao
		aW = ap
		aX = aq
		aY = ar
		aZ = as
		a0 = at
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	aV = ao
	aW = ap
	aX = aq
	aY = ar
	aZ = as
	a0 = at
l:
	if aX == 0 {
		a1 = aV
		br = aW
		a2 = aY
		a3 = aZ
		a4 = a0
		goto n
	}
	av = aV
	aw = aW
	ax = aX
	ay = aY
	az = aZ
	aA = a0
o:
	fX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fX {
		a1 = av
		br = aw
		a2 = ay
		a3 = az
		a4 = aA
		goto n
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fY
	if fY != 0 {
		a1 = av
		br = aw
		a2 = ay
		a3 = az
		a4 = aA
		goto n
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	a1 = av
	br = aw
	a2 = ay
	a3 = az
	a4 = aA
n:
	fZ = m.G1
	Fn7350(m, fZ+46860, br, fZ+2462)
	a = m.M
	cb = 0
	if a1 == cb {
		ai = cb
		aj = a2
		ak = a3
		al = a4
		goto p
	}
	f0 = cb
	cc = a1
	f1 = a2
	f2 = a3
	f3 = a4
a0:
	jq = *(*int32)(unsafe.Add(a, uint32(cc)))
	O = f0
	ag = cc
	ah = jq
	P = f1
	Q = f2
	R = f3
e:
	if 1073741823 < ah {
		ai = O
		aj = P
		ak = Q
		al = R
		goto p
	}
	f4 = ah + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = f4
	if f4 != 0 {
		ai = O
		aj = P
		ak = Q
		al = R
		goto p
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	ai = O
	aj = P
	ak = Q
	al = R
p:
	if aj == 0 {
		goto q
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < f5 {
		goto q
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = f6
	if f6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	if ak == 0 {
		goto r
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < f7 {
		goto r
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = f8
	if f8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
r:
	if al == 0 {
		aB = ai
		goto f
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < f9 {
		aB = ai
		goto f
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ga
	if ga != 0 {
		aB = ai
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	aB = ai
f:
	m.G0 = e + 16
	return aB
E:
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
	Z = fO
	aa = fP
	ab = fQ
	ac = fR
	ad = fS
	ae = fT
	af = fU
	goto d
b:
	fJ = m.G1
	Fn7350(m, fJ+46860, s, fJ+2462)
	a = m.M
	jp = *(*int32)(unsafe.Add(a, uint32(c)))
	O = 0
	ag = c
	ah = jp
	P = t
	Q = u
	R = v
	goto e
s:
	fI = 0
	s = b9
	t = ca
	u = fI
	v = fI
	goto b
F:
	b9 = 121
	ca = 0
	goto s
G:
	fH = 0
	jo = *(*int32)(unsafe.Add(a, uint32(c)))
	O = fH
	ag = c
	ah = jo
	P = fF
	Q = fG
	R = fH
	goto e
H:
	fC = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fC {
		goto I
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fD
	if fD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
I:
	fE = m.G1
	Fn7350(m, fE+46860, fz, fE+2462)
	a = m.M
	fF = fA
	fG = fB
	goto G
J:
	fy = 0
	fz = 121
	bi = g
	fA = fy
	fB = fy
	goto H
K:
	fu = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fu {
		goto L
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fv
	if fv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
L:
	if g != 0 {
		goto J
	}
	fw = m.G1
	Fn7350(m, fw+46860, 121, fw+2462)
	a = m.M
	fx = 0
	fF = fx
	fG = fx
	goto G
M:
	fs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fs {
		goto N
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ft
	if ft != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	if b8 == 0 {
		goto J
	}
	bh = b8
	goto K
O:
	b8 = 0
	goto M
i:
	fo = m.G5
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < fp {
		fr = fo
		goto a1
	}
	fq = m.G5
	*(*int32)(unsafe.Add(a, uint32(fq))) = fp + 1
	fr = fq
a1:
	jn = *(*int32)(unsafe.Add(a, uint32(c)))
	O = fr
	ag = c
	ah = jn
	P = b
	Q = 0
	R = 0
	goto e
a:
	fm = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fm {
		goto i
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fn
	if fn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto i
c:
	fl = 0
	ao = c
	ap = X
	aq = fl
	ar = b
	as = Y
	at = fl
	au = b
	goto m
t:
	X = b7
	Y = 0
	goto c
u:
	fj = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fj {
		Z = aL
		aa = aM
		ab = aN
		ac = aO
		ad = aP
		ae = aQ
		af = aR
		goto d
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fk
	if fk == 0 {
		fN = aK
		fO = aL
		fP = aM
		fQ = aN
		fR = aO
		fS = aP
		fT = aQ
		fU = aR
		goto E
	}
	Z = aL
	aa = aM
	ab = aN
	ac = aO
	ad = aP
	ae = aQ
	af = aR
	goto d
v:
	fi = 0
	aK = b1
	aL = b2
	aM = b3
	aN = fi
	aO = b4
	aP = b5
	aQ = b6
	aR = fi
	goto u
P:
	if cz == 0 {
		goto a2
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	if cA <= 1073741823 {
		goto a3
	}
	aB = c
	goto f
Q:
	cy = m.G1
	Fn7350(m, cy+46860, 115, cy+2462)
	a = m.M
	aB = 0
	goto f
aU:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto a4
	}
	ge = m.G15
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_GivenExceptionMatches(m, cf, gf)
	a = m.M
	if gg == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a4:
	cg = Fn7352(m, bs)
	a = m.M
	if cg == 0 {
		goto Q
	}
	w = cg
	goto D
aV:
	gk = m.Env.PyObject_GetAttr(m, w, ch)
	a = m.M
	x = gk
	goto aW
aX:
	cj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cj {
		goto R
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ck
	if ck != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
R:
	gl = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[92])))
	gm = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if cm == 0 {
		goto a5
	}
	gn = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, x, cl)
	a = m.M
	k = gn
a6:
	if k != 0 {
		goto a7
	}
	a5 = 0
	b1 = x
	b2 = a5
	b3 = 115
	b4 = a5
	b5 = a5
	b6 = a5
	goto v
a5:
	gp = m.Env.PyObject_GetAttr(m, x, cl)
	a = m.M
	k = gp
	goto a6
a7:
	cn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cn {
		goto S
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = co
	if co != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
S:
	gq = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[93])))
	gr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(gr)+64))
	if cq == 0 {
		goto a8
	}
	bt = 115
	gs = m.G1
	gt = m.Env.Py_EnterRecursiveCall(m, gs+9520)
	a = m.M
	if gt == 0 {
		goto a9
	}
	aS = k
	aT = bt
	aU = 0
	goto h
T:
	cu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cu {
		goto U
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cv
	if cv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	gy = m.G11
	if c == gy {
		goto V
	}
	gz = m.G12
	if c == gz {
		goto V
	}
	gA = m.G5
	if c != gA {
		goto ba
	}
V:
	gB = m.G11
	cz = base.B2i32(c == gB)
	goto P
a8:
	cs = 0
	ct = m.Env.PyObject_Call(m, k, cp, cs)
	a = m.M
	if ct != 0 {
		c = ct
		goto T
	}
	aS = k
	aT = 115
	aU = cs
	goto h
a9:
	bu = 0
	cr = m.T0[cq].(func(*base.Module, int32, int32, int32) int32)(m, k, cp, bu)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cr != 0 {
		c = cr
		goto T
	}
	gu = m.Env.PyErr_Occurred(m)
	a = m.M
	if gu != 0 {
		aS = k
		aT = bt
		aU = bu
		goto h
	}
	gv = m.G1
	gw = m.G16
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	m.Env.PyErr_SetString(m, gx, gv+36487)
	a = m.M
	aS = k
	aT = bt
	aU = bu
	goto h
ba:
	cw = 0
	cx = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if cw <= cx {
		cz = cx
		goto P
	}
	b9 = 116
	ca = cw
	goto s
a2:
	cC = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[89])))
	bw = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[90])))
	gD = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, gC, bw, gD)
	a = m.M
	if aD == 0 {
		goto bb
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cD {
		y = aD
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cD + 1
	y = aD
W:
	gH = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[91])))
	gI = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if cH == 0 {
		goto bc
	}
	gJ = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, y, cG)
	a = m.M
	g = gJ
bd:
	if g == 0 {
		bh = y
		goto K
	}
	cI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cI {
		goto X
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cJ
	if cJ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
X:
	cK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cK {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cK + 1
be:
	cL = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[89])))
	bx = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[94])))
	gM = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, gL, bx, gM)
	a = m.M
	if aE == 0 {
		goto bf
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cM {
		z = aE
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cM + 1
	z = aE
Y:
	gQ = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[95])))
	gR = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(gR)+72))
	if cQ == 0 {
		goto bg
	}
	gS = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, z, cP)
	a = m.M
	am = gS
bh:
	if am == 0 {
		b8 = z
		goto M
	}
	cR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cR {
		goto Z
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cS
	if cS != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = am
	cT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	p = m.Env.PyObject_VectorcallMethod(m, gV, e+4, int32(-2147483645), int32(0))
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cU {
		goto aa
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cV
	if cV != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aa:
	cW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cW {
		goto ab
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cX
	if cX != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ab:
	cY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cY {
		goto ac
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cZ
	if cZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	c0 = 121
	if p != 0 {
		goto bi
	}
	b9 = c0
	ca = 0
	goto s
a3:
	cB = cA + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cB
	bv = 0
	O = c
	ag = c
	ah = cB
	P = bv
	Q = bv
	R = bv
	goto e
bb:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto bj
	}
	gE = m.G15
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_GivenExceptionMatches(m, cE, gF)
	a = m.M
	if gG == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	cF = Fn7352(m, bw)
	a = m.M
	if cF == 0 {
		goto F
	}
	y = cF
	goto W
bc:
	gK = m.Env.PyObject_GetAttr(m, y, cG)
	a = m.M
	g = gK
	goto bd
bf:
	cN = m.Env.PyErr_Occurred(m)
	a = m.M
	if cN == 0 {
		goto bk
	}
	gN = m.G15
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.Env.PyErr_GivenExceptionMatches(m, cN, gO)
	a = m.M
	if gP == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	cO = Fn7352(m, bx)
	a = m.M
	if cO == 0 {
		goto O
	}
	z = cO
	goto Y
bg:
	gT = m.Env.PyObject_GetAttr(m, z, cP)
	a = m.M
	am = gT
	goto bh
bi:
	c1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c1 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = c1 + 1
bl:
	c2 = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	c3 = 0
	an = m.Env.PyObject_VectorcallMethod(m, gX, e+4, int32(-2147483646), c3)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c4 {
		goto w
	}
	by = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = by
	if by != 0 {
		c6 = by
		goto bm
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c5 {
		goto w
	}
	c6 = c5
bm:
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c7
	if c7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	bz = 0
	if an == bz {
		s = c0
		t = c3
		u = bz
		v = bz
		goto b
	}
	bA = 0
	b = Fn7343(m, an, bA, bA)
	a = m.M
	if b == 0 {
		c8 = 0
		b1 = an
		b2 = c
		b3 = 121
		b4 = bA
		b5 = c8
		b6 = c8
		goto v
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c9 {
		goto ad
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = da
	if da != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ad:
	db = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < db {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = db + 1
bn:
	gY = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[99])))
	gZ = m.G5
	if aF != gZ {
		goto bo
	}
	g0 = m.G5
	if b != g0 {
		goto j
	}
	goto a
ae:
	if dg != 0 {
		goto a
	}
	ha = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[100])))
	hb = m.G5
	if aG != hb {
		goto bp
	}
	hc = m.G5
	if b == hc {
		goto a
	}
x:
	dh = 122
	B = m.Env.PyObject_RichCompare(m, b, aG, int32(2))
	a = m.M
	if B == 0 {
		b7 = dh
		goto t
	}
	hh = m.G11
	if B == hh {
		goto af
	}
	hi = m.G12
	if B == hi {
		goto af
	}
	hj = m.G5
	if B != hj {
		goto bq
	}
af:
	hk = m.G11
	bE = base.B2i32(B == hk)
br:
	di = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < di {
		goto ag
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dj
	if dj != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ag:
	dk = 0
	if bE < dk {
		X = dh
		Y = dk
		goto c
	}
	dl = bE
bs:
	if dl != 0 {
		goto a
	}
	hm = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[101])))
	hn = m.G5
	if aH != hn {
		goto bt
	}
	ho = m.G5
	if b == ho {
		goto a
	}
y:
	dm = 122
	C = m.Env.PyObject_RichCompare(m, b, aH, int32(2))
	a = m.M
	if C == 0 {
		b7 = dm
		goto t
	}
	ht = m.G11
	if C == ht {
		goto ah
	}
	hu = m.G12
	if C == hu {
		goto ah
	}
	hv = m.G5
	if C != hv {
		goto bu
	}
ah:
	hw = m.G11
	bG = base.B2i32(C == hw)
bv:
	dn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dn {
		goto ai
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = do
	if do != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ai:
	dp = 0
	if bG < dp {
		X = dm
		Y = dp
		goto c
	}
	dq = bG
bw:
	if dq != 0 {
		goto a
	}
	dr = 0
	bH = 122
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[102])))
	ds = Fn7339(m, b, hz)
	a = m.M
	if ds < dr {
		X = bH
		Y = dr
		goto c
	}
	if ds != 0 {
		goto a
	}
	dt = 0
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[103])))
	du = Fn7339(m, b, hB)
	a = m.M
	if du < dt {
		X = bH
		Y = dt
		goto c
	}
	if du != 0 {
		goto a
	}
	dv = 0
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[104])))
	dw = Fn7339(m, b, hD)
	a = m.M
	if dw < dv {
		X = bH
		Y = dv
		goto c
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dx {
		goto aj
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dy
	if dy != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aj:
	if dw != 0 {
		goto i
	}
	dz = 0
	aI = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[105])))
	hF = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[106])))
	hG = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[89])))
	hH = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[107])))
	d = Fn7341(m, aI+707852, hE, hF, hG, hH)
	a = m.M
	if d != 0 {
		goto bx
	}
	s = 125
	t = b
	u = 0
	v = dz
	goto b
j:
	dc = 122
	A = m.Env.PyObject_RichCompare(m, b, aF, int32(2))
	a = m.M
	if A == 0 {
		b7 = dc
		goto t
	}
	g5 = m.G11
	if A == g5 {
		goto ak
	}
	g6 = m.G12
	if A == g6 {
		goto ak
	}
	g7 = m.G5
	if A != g7 {
		goto by
	}
ak:
	g8 = m.G11
	bC = base.B2i32(A == g8)
bz:
	dd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dd {
		goto al
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = de
	if de != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
al:
	df = 0
	if bC < df {
		X = dc
		Y = df
		goto c
	}
	dg = bC
	goto ae
bo:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g1 = m.G27
	if bB == g1 {
		goto j
	}
	g2 = m.G26
	if bB != g2 {
		goto bA
	}
	if b == aF {
		goto a
	}
	goto j
bA:
	g3 = m.G10
	if bB != g3 {
		goto j
	}
	if b == aF {
		goto a
	}
	g4 = m.Env.PyUnicode_Equal(m, b, aF)
	a = m.M
	dg = base.B2i32(g4 != 0)
	goto ae
by:
	g9 = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	bC = g9
	goto bz
bp:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hd = m.G27
	if bD == hd {
		goto x
	}
	he = m.G26
	if bD != he {
		goto bB
	}
	if b == aG {
		goto a
	}
	goto x
bB:
	hf = m.G10
	if bD != hf {
		goto x
	}
	if b == aG {
		goto a
	}
	hg = m.Env.PyUnicode_Equal(m, b, aG)
	a = m.M
	dl = base.B2i32(hg != 0)
	goto bs
bq:
	hl = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	bE = hl
	goto br
bt:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hp = m.G27
	if bF == hp {
		goto y
	}
	hq = m.G26
	if bF != hq {
		goto bC
	}
	if b == aH {
		goto a
	}
	goto y
bC:
	hr = m.G10
	if bF != hr {
		goto y
	}
	if b == aH {
		goto a
	}
	hs = m.Env.PyUnicode_Equal(m, b, aH)
	a = m.M
	dq = base.B2i32(hs != 0)
	goto bw
bu:
	hx = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	bG = hx
	goto bv
bx:
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[90])))
	E = Fn7338(m, hJ)
	a = m.M
	if E == 0 {
		s = 128
		t = b
		u = d
		v = dz
		goto b
	}
	hK = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[108])))
	hL = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(hL)+72))
	if dB == 0 {
		goto bD
	}
	hM = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, E, dA)
	a = m.M
	S = hM
bE:
	if S != 0 {
		goto bF
	}
	dC = 0
	ao = c
	ap = 128
	aq = dC
	ar = b
	as = d
	at = dC
	au = E
	goto m
bD:
	hN = m.Env.PyObject_GetAttr(m, E, dA)
	a = m.M
	S = hN
	goto bE
bF:
	dD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dD {
		goto am
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dE
	if dE != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
am:
	dF = 0
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[109])))
	dG = Fn7339(m, S, hP)
	a = m.M
	if dF <= dG {
		goto bG
	}
	be = S
	bf = 128
	bg = dF
z:
	b1 = be
	b2 = c
	b3 = bf
	b4 = b
	b5 = d
	b6 = bg
	goto v
bG:
	dH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dH {
		goto an
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dI
	if dI != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
an:
	if dG == 0 {
		goto bH
	}
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[90])))
	F = Fn7338(m, hR)
	a = m.M
	if F != 0 {
		goto bI
	}
	s = 129
	t = b
	u = d
	v = 0
	goto b
ao:
	s = 130
	t = b
	u = d
	v = l
	goto b
bJ:
	fe = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fe {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fe + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = b0
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = l
	ff = Fn7402(m, d, N, 0)
	a = m.M
	if ff != 0 {
		goto bL
	}
	av = c
	aw = 130
	ax = N
	ay = b
	az = d
	aA = l
	goto o
ap:
	aK = fa
	aL = c
	aM = fb
	aN = fc
	aO = b
	aP = d
	aQ = fd
	aR = 0
	goto u
aq:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if eZ != 0 {
		goto bM
	}
	if 1073741823 < W {
		goto ar
	}
	e0 = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = e0
	if e0 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ar:
	jf = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[110])))
	e1 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < e1 {
		l = bW
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = e1 + 1
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[110])))
	l = jh
g:
	ji = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[111])))
	L = Fn7338(m, jj)
	a = m.M
	if L == 0 {
		goto ao
	}
	jk = *(*int32)(unsafe.Add(a, uint32(L)+4))
	jl = m.G28
	if jk == jl {
		goto bN
	}
	e6 = e + 8
	e7 = -2147483648
	aJ = L
	bZ = 0
bO:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bZ
	b0 = Fn7342(m, aJ, e6, e7)
	a = m.M
	Fn7327(m, bZ)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e8 {
		goto as
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e9
	if e9 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
as:
	if b0 == 0 {
		goto ao
	}
	N = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if N != 0 {
		goto bJ
	}
	fa = b0
	fb = 130
	fc = 0
	fd = l
	goto ap
bH:
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[94])))
	G = Fn7338(m, h3)
	a = m.M
	if G == 0 {
		goto at
	}
	h4 = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[95])))
	h5 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(h5)+72))
	if dX == 0 {
		goto bP
	}
	h6 = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, G, dW)
	a = m.M
	T = h6
bQ:
	if T != 0 {
		goto bR
	}
	be = G
	bf = 132
	bg = 0
	goto z
bI:
	hS = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[91])))
	hT = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(hT)+72))
	if dK == 0 {
		goto bS
	}
	hU = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, F, dJ)
	a = m.M
	n = hU
bT:
	if n != 0 {
		goto bU
	}
	fz = 129
	bi = F
	fA = b
	fB = d
	goto H
bS:
	hV = m.Env.PyObject_GetAttr(m, F, dJ)
	a = m.M
	n = hV
	goto bT
bU:
	dL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dL {
		goto au
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dM
	if dM != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
au:
	dN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dN {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dN + 1
bV:
	dO = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	dP = 0
	f = m.Env.PyObject_VectorcallMethod(m, hX, e+4, int32(-2147483646), dP)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dQ {
		goto A
	}
	bI = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bI
	if bI != 0 {
		dS = bI
		goto bW
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dR {
		goto A
	}
	dS = dR
bW:
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dT
	if dT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	if f == 0 {
		s = 129
		t = b
		u = d
		v = dP
		goto b
	}
	hY = m.G11
	if f == hY {
		goto av
	}
	hZ = m.G12
	if f == hZ {
		goto av
	}
	h0 = m.G5
	if f != h0 {
		goto bX
	}
av:
	h1 = m.G11
	eZ = base.B2i32(f == h1)
	goto aq
bX:
	dU = 0
	dV = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if dU <= dV {
		eZ = dV
		goto aq
	}
	Z = c
	aa = 129
	ab = dU
	ac = b
	ad = d
	ae = 0
	af = f
	goto d
at:
	s = 132
	t = b
	u = d
	v = 0
	goto b
bP:
	h7 = m.Env.PyObject_GetAttr(m, G, dW)
	a = m.M
	T = h7
	goto bQ
bR:
	dY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dY {
		goto aw
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dZ
	if dZ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aw:
	d0 = 0
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[113])))
	d1 = Fn7339(m, T, h9)
	a = m.M
	if !(d0 <= d1) {
		av = c
		aw = 132
		ax = T
		ay = b
		az = d
		aA = d0
		goto o
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d2 {
		goto ax
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d3
	if d3 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ax:
	if d1 == 0 {
		goto ay
	}
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[94])))
	H = Fn7338(m, ib)
	a = m.M
	if H == 0 {
		goto at
	}
	ic = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[114])))
	id = *(*int32)(unsafe.Add(a, uint32(H)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(id)+72))
	if d5 == 0 {
		goto bY
	}
	ie = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, H, d4)
	a = m.M
	o = ie
bZ:
	if o != 0 {
		goto b0
	}
	eX = 132
	eY = H
b1:
	av = c
	aw = eX
	ax = eY
	ay = b
	az = d
	aA = 0
	goto o
az:
	fa = eV
	fb = eW
	fc = D
	fd = 0
	goto ap
aA:
	eV = eU
	eW = 134
	goto az
aB:
	ao = c
	ap = 134
	aq = D
	ar = b
	as = d
	at = a6
	au = eT
	goto m
aC:
	aK = eS
	aL = c
	aM = 134
	aN = D
	aO = b
	aP = d
	aQ = 0
	aR = i
	goto u
k:
	f0 = bc
	cc = c
	f1 = b
	f2 = d
	f3 = bd
	goto a0
ay:
	bV = 0
	jd = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[115])))
	eR = Fn7402(m, d, je, bV)
	a = m.M
	if eR != 0 {
		bc = eR
		bd = bV
		goto k
	}
	s = 136
	t = b
	u = d
	v = bV
	goto b
bY:
	ig = m.Env.PyObject_GetAttr(m, H, d4)
	a = m.M
	o = ig
	goto bZ
b0:
	d6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d6 {
		goto aD
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d7
	if d7 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aD:
	ih = m.G11
	if o == ih {
		goto aE
	}
	ii = m.G12
	if o == ii {
		goto aE
	}
	ij = m.G5
	if o != ij {
		goto b2
	}
aE:
	ik = m.G11
	ea = base.B2i32(o == ik)
b3:
	eb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eb {
		goto aF
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ec
	if ec != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aF:
	if ea == 0 {
		goto ay
	}
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[94])))
	I = Fn7338(m, im)
	a = m.M
	if I != 0 {
		goto b4
	}
	s = 133
	t = b
	u = d
	v = 0
	goto b
b2:
	d8 = 0
	d9 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if d8 <= d9 {
		ea = d9
		goto b3
	}
	be = o
	bf = 132
	bg = d8
	goto z
b4:
	in = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[114])))
	io = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(io)+72))
	if ee == 0 {
		goto b5
	}
	ip = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, I, ed)
	a = m.M
	D = ip
b6:
	ef = 133
	if D != 0 {
		goto b7
	}
	be = I
	bf = ef
	bg = 0
	goto z
b5:
	iq = m.Env.PyObject_GetAttr(m, I, ed)
	a = m.M
	D = iq
	goto b6
b7:
	eg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eg {
		goto aG
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eh
	if eh != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aG:
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[94])))
	J = Fn7338(m, is)
	a = m.M
	if J == 0 {
		eX = 134
		eY = D
		goto b1
	}
	it = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[116])))
	iu = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(iu)+72))
	if ej == 0 {
		goto b8
	}
	iv = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, J, ei)
	a = m.M
	U = iv
b9:
	if U == 0 {
		eU = J
		goto aA
	}
	ek = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ek {
		goto aH
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = el
	if el != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aH:
	a6 = 0
	h = Fn7343(m, U, a6, a6)
	a = m.M
	if h == a6 {
		eT = U
		goto aB
	}
	em = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < em {
		goto aI
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = en
	if en != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aI:
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ix = m.G10
	if bJ != ix {
		goto ca
	}
	eo = *(*int32)(unsafe.Add(a, uint32(h)))
	if eo <= 1073741823 {
		goto cb
	}
	i = h
B:
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[94])))
	K = Fn7338(m, iL)
	a = m.M
	if K == 0 {
		eT = i
		goto aB
	}
	iM = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[116])))
	iN = *(*int32)(unsafe.Add(a, uint32(K)+4))
	es = *(*int32)(unsafe.Add(a, uint32(iN)+72))
	if es == 0 {
		goto cc
	}
	iO = m.T0[es].(func(*base.Module, int32, int32) int32)(m, K, er)
	a = m.M
	V = iO
cd:
	if V == 0 {
		eS = K
		goto aC
	}
	et = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < et {
		goto aJ
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eu
	if eu != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aJ:
	j = Fn7343(m, V, 1, 0)
	a = m.M
	if j != 0 {
		goto ce
	}
	bQ = V
	bR = 134
	bS = D
	bT = i
aK:
	bk = bQ
	bl = c
	bm = bR
	bn = bS
	bo = b
	bp = d
	bq = bT
	goto aY
b8:
	iw = m.Env.PyObject_GetAttr(m, J, ei)
	a = m.M
	U = iw
	goto b9
aL:
	if 1073741823 < bK {
		i = a8
		goto B
	}
	eq = bK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eq
	if eq != 0 {
		i = a8
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = a8
	goto B
ca:
	iy = m.G26
	if bJ != iy {
		goto cf
	}
	iz = m.G26
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+44))
	iB = m.T0[iA].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	a7 = iB
aM:
	if a7 == 0 {
		eU = h
		goto aA
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(h)))
	bK = iJ
	a8 = a7
	goto aL
cb:
	ep = eo + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ep
	bK = ep
	a8 = h
	goto aL
cf:
	iC = m.G27
	if bJ == iC {
		iD = m.G27
		iE = *(*int32)(unsafe.Add(a, uint32(iD)+44))
		iF = m.T0[iE].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		a7 = iF
		goto aM
	}
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[117])))
	iI = m.Env.PyObject_Format(m, h, iH)
	a = m.M
	a7 = iI
	goto aM
cc:
	iP = m.Env.PyObject_GetAttr(m, K, er)
	a = m.M
	V = iP
	goto cd
cg:
	bU = 0
	eP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eP {
		bc = bb
		bd = bU
		goto k
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eQ
	if eQ != 0 {
		bc = bb
		bd = bU
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	bc = bb
	bd = bU
	goto k
ce:
	ev = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ev {
		goto aN
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ew
	if ew != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aN:
	bL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iQ = m.G10
	if bL != iQ {
		goto ch
	}
	ex = *(*int32)(unsafe.Add(a, uint32(j)))
	if ex <= 1073741823 {
		goto ci
	}
	q = j
C:
	i3 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i4
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	eA = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	i5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	i6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(q)+16))
	eC = 25
	eD = 31
	eE = 2
	eF = 7
	bN = Fn7344(m, e+4, 3, i5+i6+1, eB<<(uint(eC)%32)>>(uint(eD)%32)+int32(uint32(eB)>>(uint(eE)%32))&eF|(eA<<(uint(eC)%32)>>(uint(eD)%32)+int32(uint32(eA)>>(uint(eE)%32))&eF))
	a = m.M
	if bN != 0 {
		goto cj
	}
	bQ = q
	bR = 134
	bS = D
	bT = i
	goto aK
aO:
	if 1073741823 < bM {
		q = ba
		goto C
	}
	ez = bM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ez
	if ez != 0 {
		q = ba
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	q = ba
	goto C
ch:
	iR = m.G26
	if bL != iR {
		goto ck
	}
	iS = m.G26
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+44))
	iU = m.T0[iT].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	a9 = iU
aP:
	if a9 == 0 {
		eS = j
		goto aC
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(j)))
	ba = a9
	bM = i2
	goto aO
ci:
	ey = ex + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ey
	ba = j
	bM = ey
	goto aO
ck:
	iV = m.G27
	if bL == iV {
		iW = m.G27
		iX = *(*int32)(unsafe.Add(a, uint32(iW)+44))
		iY = m.T0[iX].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		a9 = iY
		goto aP
	}
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[117])))
	i1 = m.Env.PyObject_Format(m, j, i0)
	a = m.M
	a9 = i1
	goto aP
cj:
	eG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eG {
		goto aQ
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eH
	if eH != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aQ:
	eI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eI {
		goto aR
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eJ
	if eJ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aR:
	r = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if r == 0 {
		eV = bN
		eW = ef
		goto az
	}
	i7 = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[110])))
	eK = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eK {
		eL = bO
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = eK + 1
	i8 = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[110])))
	eL = i9
cl:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = eL
	ja = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[119])))
	eM = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < eM {
		eN = bP
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = eM + 1
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[119])))
	eN = jc
cm:
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = bN
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = eN
	eO = 0
	bb = Fn7402(m, d, r, eO)
	a = m.M
	if bb != 0 {
		goto cg
	}
	bQ = r
	bR = 133
	bS = eO
	bT = 0
	goto aK
bM:
	if 1073741823 < W {
		l = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = W + 1
	if W == 1073741823 {
		l = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		l = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = f
	goto g
bN:
	bX = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(L)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < e2 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = e2 + 1
cn:
	e3 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < e3 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = e3 + 1
co:
	e4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < e4 {
		goto aS
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = e5
	if e5 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aS:
	e6 = e + 4
	e7 = 1
	aJ = bX
	bZ = bY
	goto bO
bL:
	fg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fg {
		goto aT
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fh
	if fh != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aT:
	jm = *(*int32)(unsafe.Add(a, uint32(c)))
	O = ff
	ag = c
	ah = jm
	P = b
	Q = d
	R = l
	goto e
aZ:
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fL
	fM = 0
	if fL != 0 {
		Z = bl
		aa = bm
		ab = bn
		ac = bo
		ad = bp
		ae = fM
		af = bq
		goto d
	}
	fN = bk
	fO = bl
	fP = bm
	fQ = bn
	fR = bo
	fS = bp
	fT = fM
	fU = bq
	goto E
}
func Fn7858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, eY, b, aR, aq, bs, aS, bt, aT, bu, aU, bv, aV, bw, aW, bx int32
	var aX, eZ, e0, aY, by, aZ, bz, a0, bA, a1, bB, a2, bC, ar, e1, e2 int32
	var e3, a3, e4, e5, bD, a4, bE, a5, e6, bF, bG, a6, L, N, e7, e8 int32
	var e9, fa, bH, fb, r, fc, d, j, h, y, O, bI, fd, a7, fe, bJ int32
	var a8, z, ff, fg, fh, fi, fj, as, bK, bL, fk, ad, a9, bM, ba, bN int32
	var bO, bP, bQ, ae, bR, bb, bc, bd, fl, fm, be, bS, fn, fo, af, bT int32
	var fp, fq, ag, bU, at, bV, fr, fs, J, bW, ft, fu, bX, bY, fv, au int32
	var fw, fx, fy, bZ, fz, b0, b1, fA, fB, fC, fD, b2, b3, fE, b4, b5 int32
	var fF, b6, fG, b7, fH, b8, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR int32
	var bf, fS, b9, ca, fT, cb, cc, fU, fV, fW, cd, fX, ce, cf, fY, fZ int32
	var cg, f0, f1, f2, ch, ci, f3, cj, f4, ck, f5, cl, f6, f7, f8, f9 int32
	var ga, gb, gc, gd, ge, gf, v, c, gg, cm, gh, cn, gi, gj, t, co int32
	var gk, gl, gm, gn, cp, cq, cr, cs, ct, av, gp, gq, cu, cv, cw, e int32
	var gr, cx, gs, cy, gt, gu, u, bg, gv, gw, gx, gy, cz, cA, gz, gA int32
	var gB, gC, cB, cC, cD, gD, gE, cE, gF, cF, gG, gH, gI, gJ, s, gK int32
	var gL, cG, aw, cH, gM, cI, gN, gO, gP, bh, ax, cJ, cK, cL, cM, P int32
	var cN, bi, cO, cP, cQ, cR, cS, Q, cT, cU, cV, cW, cX, bj, gQ, gR int32
	var gS, f, cY, cZ, K, gT, gU, c0, c1, bk, gV, c2, ah, gW, D, c3 int32
	var c4, c5, ay, c6, gX, c7, c8, ai, gY, gZ, c9, da, db, dc, g0, g1 int32
	var g2, g3, g4, A, dd, aj, az, aA, aB, aC, g5, g, g6, de, aD, df int32
	var dg, dh, di, dj, dk, dl, dm, g7, g8, dn, g9, ha, hb, ak, do, dp int32
	var dq, dr, hc, hd, ds, w, dt, du, he, hf, hg, hh, dv, dw, dx, dy int32
	var dz, hi, hj, R, bl, dA, dB, dC, hk, hl, hm, hn, ho, hp, hq, hr int32
	var dD, dE, hs, S, al, dF, dG, dH, dI, B, C, dJ, dK, q, i, dL int32
	var bm, ht, dM, dN, am, hu, x, dO, dP, hv, hw, dQ, aE, dR, hx, hy int32
	var hz, hA, hB, hC, hD, hE, hF, dS, aF, dT, dU, dV, dW, dX, bn, hG int32
	var dY, dZ, an, hH, T, d0, d1, hI, d2, d3, d4, d5, d6, d7, U, V int32
	var W, d8, d9, ea, hJ, hK, hL, hM, hN, eb, ec, ed, ee, E, F, G int32
	var H, I, ef, eg, eh, ei, ej, ek, el, em, bo, k, l, n, o, p int32
	var en, X, Y, Z, aa, ab, eo, ep, eq, er, es, et, eu, ev, aG, ew int32
	var ex, aH, ey, ez, aI, eA, eB, aJ, eC, eD, aK, eE, eF, ao, aL, hO int32
	var hP, hQ, aM, eG, eH, aN, eI, eJ, aO, eK, eL, aP, eM, eN, aQ, eO int32
	var eP, eQ, ap int32
	var eR, hR, hS, hT, eS, eT, hU, hV, eU, eV int64
	var ac, hW, hX, eW, bp, hY, eX, bq, hZ, h0 float64
	_, _, _, _, _, _, _, _, _ = e3, fQ, ge, gY, g4, hd, hC, hN, hQ
	br = 0
	eR = 0
	eY = m.G0
	b = eY - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eR
	aR = m.G1
	hR = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hT
	if l3 == br {
		goto O
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto l
	}
	if aq == 0 {
		goto O
	}
	bs = l1 + l2<<2
	switch l2 {
	case 0:
		goto aP
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto R
	case 4:
		goto S
	case 5:
		goto aQ
	default:
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 5
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar + 54370
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ar + 18628
	e1 = m.G13
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_Format(m, e2, ar+88888, b+80)
	a = m.M
m:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if aN == 0 {
		goto x
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eI {
		goto x
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eJ
	if eJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
x:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if aO == 0 {
		goto y
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eK {
		goto y
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eL
	if eL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
y:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if aP == 0 {
		goto z
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eM {
		goto z
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eN
	if eN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if aQ == 0 {
		goto A
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eO {
		goto A
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eP
	if eP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
A:
	eQ = m.G1
	Fn7766(m, eQ+54349, 197, eQ+1722)
	a = m.M
	ap = 0
n:
	m.G0 = b + 208
	return ap
l:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aM == 0 {
		goto m
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eG {
		goto m
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eH
	if eH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	goto m
h:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 5
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aL + 54370
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aL + 18628
	hO = m.G13
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_Format(m, hP, aL+88888, b+112)
	a = m.M
	goto l
aS:
	ao = N + 2
	goto h
aT:
	ao = N + 3
	goto h
o:
	fb = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[123])))
	fc = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(b)+192))
	j = *(*int32)(unsafe.Add(a, uint32(b)+188))
	h = *(*int32)(unsafe.Add(a, uint32(b)+184))
	y = *(*int32)(unsafe.Add(a, uint32(b)+180))
	O = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if r == fc {
		goto T
	}
	if d == r {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fd = m.G27
	if bI != fd {
		goto aU
	}
	ac = *(*float64)(unsafe.Add(a, uint32(d)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 15 < uint32(a7) {
		goto aV
	}
	fe = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if base.F64_lt(ac, base.F64_convert_i32_s(fe*(1-a7&3))) != 0 {
		J = r
		goto i
	}
d:
	bY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fv = m.G27
	if bY != fv {
		goto aW
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fw = m.G27
	if au != fw {
		goto aX
	}
	hW = *(*float64)(unsafe.Add(a, uint32(d)+8))
	hX = *(*float64)(unsafe.Add(a, uint32(j)+8))
	fx = m.Env.PyFloat_FromDouble(m, base.F64_sub(hW, hX))
	a = m.M
	v = fx
c:
	if v != 0 {
		c = v
		goto e
	}
p:
	el = 0
	em = 210
aY:
	bo = 0
	k = bo
	l = bo
	n = bo
	o = el
	p = em
a:
	en = m.G1
	Fn7766(m, en+54349, p, en+1722)
	a = m.M
	X = 0
	Y = k
	Z = l
	aa = n
	ab = o
U:
	if aa == 0 {
		goto B
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eo {
		goto B
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ep
	if ep != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
B:
	if ab == 0 {
		goto C
	}
	eq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eq {
		goto C
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = er
	if er != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
C:
	if Z == 0 {
		goto D
	}
	es = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < es {
		goto D
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = et
	if et != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
D:
	if Y == 0 {
		goto E
	}
	eu = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eu {
		goto E
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ev
	if ev != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
E:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aG == 0 {
		goto F
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ew {
		goto F
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ex
	if ex != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
F:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if aH == 0 {
		goto G
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ey {
		goto G
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ez
	if ez != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
G:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if aI == 0 {
		goto H
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eA {
		goto H
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eB
	if eB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
H:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if aJ == 0 {
		goto I
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eC {
		goto I
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eD
	if eD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
I:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if aK == 0 {
		ap = X
		goto n
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eE {
		ap = X
		goto n
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eF
	if eF != 0 {
		ap = X
		goto n
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	ap = X
	goto n
V:
	bD = (1 - l2) & 3
	if bD == 0 {
		a6 = l2
		goto aZ
	}
	a4 = b + 176 + l2<<2
	bE = bD
	a5 = l2
a0:
	e6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if e6 == 0 {
		ao = a5
		goto h
	}
	bF = a5 + 1
	bG = bE + -1
	if bG != 0 {
		a4 = a4 + 4
		bE = bG
		a5 = bF
		goto a0
	}
	a6 = bF
aZ:
	if uint32(l2+-2) < 3 {
		goto o
	}
	L = b + 176 + a6<<2
	N = a6
a1:
	e7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if e7 == 0 {
		ao = N
		goto h
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if e8 != 0 {
		goto a2
	}
	ao = N + 1
	goto h
aP:
	a3 = 0
	e4 = m.G1
	e5 = Fn7840(m, l3, bs, b+144, a3, b+176, l2, aq, e4+54370, a3)
	a = m.M
	if e5 < a3 {
		goto l
	}
	goto V
O:
	if l2 != 5 {
		goto aR
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < by {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = by + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bz {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bz + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bA {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bA + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bB {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bB + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bC {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bC + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a2
	goto o
P:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bx {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bx + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aW
	aX = 0
	eZ = m.G1
	e0 = Fn7840(m, l3, bs, b+144, aX, b+176, l2, aq, eZ+54370, aX)
	a = m.M
	if e0 < aX {
		goto l
	}
	if 4 < uint32(l2) {
		goto o
	}
	goto V
Q:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bw {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bw + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aV
	goto P
R:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bv {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bv + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aU
	goto Q
S:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bu {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bu + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aT
	goto R
aQ:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bt {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bt + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aS
	goto S
a2:
	e9 = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if e9 == 0 {
		goto aS
	}
	fa = *(*int32)(unsafe.Add(a, uint32(L+12)))
	if fa == 0 {
		goto aT
	}
	bH = N + 4
	if bH != 5 {
		L = L + 16
		N = bH
		goto a1
	}
	goto o
e:
	gg = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[124])))
	gh = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(gh)+72))
	if cn == 0 {
		goto bd
	}
	gi = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, O, cm)
	a = m.M
	t = gi
be:
	co = 214
	if t == 0 {
		eh = co
		goto W
	}
	gk = m.G11
	if t == gk {
		goto X
	}
	gl = m.G12
	if t == gl {
		goto X
	}
	gm = m.G5
	if t != gm {
		goto bf
	}
X:
	gn = m.G11
	cr = base.B2i32(t == gn)
bg:
	cs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cs {
		goto Y
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ct
	if ct != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Y:
	if cr == 0 {
		goto Z
	}
	av = 0
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[125])))
	cu = Fn7859(m, c, gq)
	a = m.M
	if av <= cu {
		goto bh
	}
	cv = 0
	k = av
	l = cv
	n = c
	o = cv
	p = co
	goto a
aa:
	el = bX
	em = 207
	goto aY
i:
	bW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bW {
		c = J
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bW + 1
	ft = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[123])))
	c = fu
	goto e
ab:
	if bV == 0 {
		goto d
	}
	fr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[123])))
	J = fs
	goto i
q:
	bV = int32(uint32(at) >> 31)
	goto ab
J:
	if ag == 0 {
		goto d
	}
	if ad&2 != 0 {
		goto bi
	}
	bU = ag
bj:
	at = bU
	goto q
bk:
	fp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ag = fp - fq
	goto J
r:
	bT = 0
	if af < bT {
		bX = bT
		goto aa
	}
	bV = af
	goto ab
T:
	fn = m.Env.PyObject_RichCompare(m, d, r, int32(0))
	a = m.M
	fo = Fn7849(m, fn)
	a = m.M
	af = fo
	goto r
aU:
	fk = m.G26
	if bI != fk {
		goto T
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if ad != a9 {
		goto bl
	}
	ae = int32(uint32(ad) >> 3)
bm:
	if ae == 0 {
		goto d
	}
	if ae == 1 {
		goto bk
	}
	bR = ae<<2 + 8
	bb = ae
	bc = d + bR
	bd = r + bR
bn:
	fl = *(*int32)(unsafe.Add(a, uint32(bc)))
	fm = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = fl - fm
	if uint32(bb) < 2 {
		ag = be
		goto J
	}
	bS = -4
	if be == 0 {
		bb = bb + -1
		bc = bc + bS
		bd = bd + bS
		goto bn
	}
	ag = be
	goto J
aV:
	if uint64(base.I64_reinterpret_f64(ac)<<1) < 18437736874454810624 {
		goto bo
	}
	if base.F64_lt(ac, float64(0)) == 0 {
		goto d
	}
	J = r
	goto i
bo:
	bJ = a7 & 3
	if base.F64_ge(ac, float64(0)) == 0 {
		goto bp
	}
	if 1 < uint32(bJ) {
		goto d
	}
	if base.F64_lt(ac, float64(1.073741824e+09)) != 0 {
		J = r
		goto i
	}
bq:
	a8 = 0
	z = m.Env.PyObject_RichCompare(m, d, r, a8)
	a = m.M
	if z == a8 {
		bX = a8
		goto aa
	}
	ff = m.G11
	if z == ff {
		goto ac
	}
	fg = m.G12
	if z == fg {
		goto ac
	}
	fh = m.G5
	if z != fh {
		goto br
	}
ac:
	fi = m.G11
	as = base.B2i32(z == fi)
bs:
	bK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bK {
		af = as
		goto r
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bL
	if bL != 0 {
		af = as
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	af = as
	goto r
bp:
	if bJ == 0 {
		J = r
		goto i
	}
	if base.F64_gt(ac, float64(-1.073741824e+09)) != 0 {
		goto d
	}
	goto bq
br:
	fj = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	as = fj
	goto bs
bl:
	bM = 3
	ba = ad & bM
	bN = a9 & bM
	if !(uint32(ba) <= uint32(bN)) {
		at = -1
		goto q
	}
	if !(uint32(bN) <= uint32(ba)) {
		at = 1
		goto q
	}
	bO = 3
	bP = int32(uint32(ad) >> (uint(bO) % 32))
	bQ = (bP - int32(uint32(a9)>>(uint(bO)%32))) * (1 - ba)
	if bQ != 0 {
		at = bQ
		goto q
	}
	ae = bP
	goto bm
bi:
	bU = 0 - ag
	goto bj
s:
	c = d
	goto e
aW:
	fR = m.G26
	if bY != fR {
		goto bt
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fS = m.G26
	if bf != fS {
		goto bu
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(b9) {
		goto bv
	}
	ca = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 15 < uint32(ca) {
		goto ad
	}
	fT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cb = fT * (1 - ca&3)
	if cb != 0 {
		goto bw
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cc + 1
	c = d
	goto e
aX:
	fy = m.G26
	if au != fy {
		goto bx
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 15 < uint32(bZ) {
		goto by
	}
	fz = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b0 = fz * (1 - bZ&3)
	if b0 != 0 {
		goto bz
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b1 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b1 + 1
	goto s
bx:
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(au)+87)))
	if fC&1 == 0 {
		goto K
	}
	fD = m.G27
	b2 = *(*int32)(unsafe.Add(a, uint32(fD)+48))
	if b2 == 0 {
		goto K
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	if b3 == 0 {
		goto K
	}
	fE = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, d, j)
	a = m.M
	v = fE
	goto c
L:
	hY = *(*float64)(unsafe.Add(a, uint32(d)+8))
	fB = m.Env.PyFloat_FromDouble(m, base.F64_sub(hY, bp))
	a = m.M
	v = fB
	goto c
bz:
	bp = base.F64_convert_i32_s(b0)
	goto L
by:
	eW = m.Env.PyLong_AsDouble(m, j)
	a = m.M
	if base.F64_ne(eW, float64(-1)) != 0 {
		bp = eW
		goto L
	}
	fA = m.Env.PyErr_Occurred(m)
	a = m.M
	if fA == 0 {
		bp = float64(-1)
		goto L
	}
	goto p
K:
	b4 = *(*int32)(unsafe.Add(a, uint32(au)+48))
	if b4 == 0 {
		goto t
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	if b5 == 0 {
		goto t
	}
	fF = m.G43
	b6 = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, d, j)
	a = m.M
	if fF != b6 {
		v = b6
		goto c
	}
	fG = m.G43
	b7 = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < b7 {
		goto t
	}
	fH = m.G43
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = b8
	if b8 != 0 {
		goto t
	}
	fI = m.G43
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 45
	fJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fK
	fN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 144
	fO = m.G13
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_Format(m, fP, fN+89279, b+48)
	a = m.M
	goto p
bt:
	gf = m.Env.PyNumber_Subtract(m, d, j)
	a = m.M
	v = gf
	goto c
M:
	ch = *(*int32)(unsafe.Add(a, uint32(bf)+48))
	if ch == 0 {
		goto u
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	if ci == 0 {
		goto u
	}
	f3 = m.G43
	cj = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, d, j)
	a = m.M
	if f3 != cj {
		v = cj
		goto c
	}
	f4 = m.G43
	ck = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < ck {
		goto u
	}
	f5 = m.G43
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = cl
	if cl != 0 {
		goto u
	}
	f6 = m.G43
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 45
	f7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ga
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f8
	gb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 144
	gc = m.G13
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_Format(m, gd, gb+89279, b+64)
	a = m.M
	goto p
bu:
	fZ = m.G27
	if bf != fZ {
		goto M
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(cg) {
		goto bA
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bq = base.F64_convert_i32_s(f0 * (1 - cg&3))
ae:
	hZ = *(*float64)(unsafe.Add(a, uint32(j)+8))
	f2 = m.Env.PyFloat_FromDouble(m, base.F64_sub(bq, hZ))
	a = m.M
	v = f2
	goto c
ad:
	fX = m.G26
	ce = *(*int32)(unsafe.Add(a, uint32(fX)+48))
	if ce == 0 {
		goto M
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	if cf == 0 {
		goto M
	}
	fY = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, d, j)
	a = m.M
	v = fY
	goto c
bv:
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if fW&1 == 0 {
		goto ad
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cd {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cd + 1
	c = d
	goto e
bw:
	fU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fV = m.Env.PyLong_FromSsize_t(m, fU*(1-b9&3)-cb)
	a = m.M
	v = fV
	goto c
bA:
	eX = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(eX, float64(-1)) != 0 {
		bq = eX
		goto ae
	}
	f1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f1 != 0 {
		goto p
	}
	bq = float64(-1)
	goto ae
bd:
	gj = m.Env.PyObject_GetAttr(m, O, cm)
	a = m.M
	t = gj
	goto be
af:
	ek = 0
	k = ek
	l = ek
	n = c
	o = ei
	p = ej
	goto a
W:
	ei = 0
	ej = eh
	goto af
f:
	ef = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ef {
		k = F
		l = G
		n = c
		o = H
		p = I
		goto a
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eg
	if eg != 0 {
		k = F
		l = G
		n = c
		o = H
		p = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	k = F
	l = G
	n = c
	o = H
	p = I
	goto a
ag:
	ee = 0
	E = eb
	F = ee
	G = ec
	H = ee
	I = ed
	goto f
bf:
	cp = 0
	cq = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if cp <= cq {
		cr = cq
		goto bg
	}
	eb = t
	ec = cp
	ed = 214
	goto ag
ah:
	E = x
	F = q
	G = e
	H = i
	I = 223
	goto f
ai:
	hJ = *(*int32)(unsafe.Add(a, uint32(dX)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hJ
	hK = m.G1
	hL = m.G13
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.Env.PyErr_Format(m, hM, hK+52105, b+16)
	a = m.M
	k = q
	l = e
	n = c
	o = i
	p = 224
	goto a
j:
	d8 = m.G5
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < d9 {
		X = d8
		Y = U
		Z = V
		aa = c
		ab = W
		goto U
	}
	ea = m.G5
	*(*int32)(unsafe.Add(a, uint32(ea))) = d9 + 1
	X = ea
	Y = U
	Z = V
	aa = c
	ab = W
	goto U
aj:
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
	U = d5
	V = d6
	W = d7
	goto j
g:
	dL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dL)+56))
	if bm == 0 {
		goto ak
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if ht == 0 {
		goto ak
	}
	dM = 223
	dN = m.G5
	am = m.Env.PySlice_New(m, dN, i, dN)
	a = m.M
	if am == 0 {
		k = q
		l = e
		n = c
		o = i
		p = dM
		goto a
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	x = m.T0[hu].(func(*base.Module, int32, int32) int32)(m, e, am)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dO {
		goto al
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dP
	if dP != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
al:
	if x == 0 {
		k = q
		l = e
		n = c
		o = i
		p = dM
		goto a
	}
	hv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hw = m.G20
	if hv != hw {
		goto bB
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dQ <= aE {
		goto am
	}
	if aE <= dQ>>1 {
		goto am
	}
	dR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dR {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dR + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aE + 1
	hx = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(hx+aE<<2))) = x
v:
	dV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dV {
		goto an
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dW
	if dW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
an:
	dX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dX)+56))
	if bn == 0 {
		goto ai
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if hG == 0 {
		goto ai
	}
	dY = 224
	dZ = m.G5
	an = m.Env.PySlice_New(m, i, dZ, dZ)
	a = m.M
	if an == 0 {
		k = q
		l = e
		n = c
		o = i
		p = dY
		goto a
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	T = m.T0[hH].(func(*base.Module, int32, int32) int32)(m, e, an)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d0 {
		goto ao
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = d1
	if d1 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ao:
	if T == 0 {
		k = q
		l = e
		n = c
		o = i
		p = dY
		goto a
	}
	hI = Fn7864(m, y, T)
	a = m.M
	if 0 <= hI {
		goto bD
	}
	E = T
	F = q
	G = e
	H = i
	I = 224
	goto f
ap:
	q = 0
	i = c
	goto g
aq:
	E = dJ
	F = dK
	G = e
	H = c
	I = 217
	goto f
b:
	k = B
	l = e
	n = c
	o = c
	p = C
	goto a
ar:
	cP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cP {
		goto as
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cQ
	if cQ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
as:
	if cO == 0 {
		goto ap
	}
	cR = 0
	cS = m.Env.PyObject_Size(m, e)
	a = m.M
	if cS == -1 {
		B = cR
		C = bg
		goto b
	}
	Q = m.Env.PyLong_FromSsize_t(m, cS)
	a = m.M
	if Q == 0 {
		B = cR
		C = bg
		goto b
	}
	cT = 0
	cU = Fn7862(m, Q, c)
	a = m.M
	if cU < cT {
		dJ = Q
		dK = cT
		goto aq
	}
	cV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cV {
		goto at
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cW
	if cW != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
at:
	if cU == 0 {
		goto ap
	}
	cX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cX {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cX + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c
	bj = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	f = m.Env.PyObject_VectorcallMethod(m, gS, b+144, int32(-2147483644), int32(0))
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cY {
		goto au
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cZ
	if cZ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
au:
	if f != 0 {
		goto bF
	}
	k = 0
	l = e
	n = c
	o = c
	p = 220
	goto a
Z:
	gz = m.G11
	if h == gz {
		goto av
	}
	gA = m.G12
	if h == gA {
		goto av
	}
	gB = m.G5
	if h != gB {
		goto bG
	}
av:
	gC = m.G11
	cD = base.B2i32(h == gC)
bH:
	if cD != 0 {
		goto aw
	}
	gD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	gE = m.G20
	if gD != gE {
		goto bI
	}
	cE = *(*int32)(unsafe.Add(a, uint32(y)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if cE <= gF>>1 {
		goto bJ
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = cF
	gG = *(*int32)(unsafe.Add(a, uint32(y)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(gG+cF<<2)))
	s = gH
ax:
	if s != 0 {
		goto bK
	}
	eh = 230
	goto W
bh:
	if cu == 0 {
		goto Z
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cw {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cw + 1
bL:
	e = Fn7853(m, y, -1, 1)
	a = m.M
	if e == 0 {
		k = av
		l = 0
		n = c
		o = c
		p = 216
		goto a
	}
	gr = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[128])))
	gs = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if cy == 0 {
		goto bM
	}
	gt = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, O, cx)
	a = m.M
	u = gt
bN:
	bg = 217
	if u == 0 {
		B = av
		C = bg
		goto b
	}
	gv = m.G11
	if u == gv {
		goto ay
	}
	gw = m.G12
	if u == gw {
		goto ay
	}
	gx = m.G5
	if u != gx {
		goto bO
	}
ay:
	gy = m.G11
	cO = base.B2i32(u == gy)
	goto ar
bM:
	gu = m.Env.PyObject_GetAttr(m, O, cx)
	a = m.M
	u = gu
	goto bN
bO:
	cz = 0
	cA = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if cz <= cA {
		cO = cA
		goto ar
	}
	dJ = u
	dK = cz
	goto aq
bG:
	cB = 0
	cC = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if cB <= cC {
		cD = cC
		goto bH
	}
	ei = cB
	ej = 229
	goto af
aw:
	bi = 0
	U = bi
	V = bi
	W = bi
	goto j
bI:
	gJ = Fn7861(m, y)
	a = m.M
	s = gJ
	goto ax
bJ:
	gI = Fn7860(m, y)
	a = m.M
	s = gI
	goto ax
bK:
	gK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gL = m.G20
	if gK != gL {
		goto bP
	}
	cG = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cG <= aw {
		goto az
	}
	if aw <= cG>>1 {
		goto az
	}
	cH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cH {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cH + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aw + 1
	gM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(gM+aw<<2))) = s
w:
	cL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cL {
		goto aw
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cM
	P = 0
	if cM != 0 {
		U = P
		V = P
		W = P
		goto j
	}
	d4 = s
	d5 = P
	d6 = P
	d7 = P
	goto aj
aA:
	eb = s
	ec = cN
	ed = 230
	goto ag
bP:
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = h
	bh = 0
	ax = m.Env.PyObject_VectorcallMethod(m, gP, b+144, int32(-2147483646), bh)
	a = m.M
	if ax == bh {
		cN = bh
		goto aA
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cJ {
		goto w
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cK
	if cK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto w
az:
	cI = 0
	gN = m.Env.PyList_Append(m, h, s)
	a = m.M
	if cI <= gN {
		goto w
	}
	cN = cI
	goto aA
bF:
	K = 221
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[125])))
	c0 = Fn7859(m, f, gU)
	a = m.M
	if c0 < 0 {
		B = f
		C = K
		goto b
	}
	if c0 == 0 {
		q = f
		i = c
		goto g
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(c1)+56))
	if bk == 0 {
		goto aB
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if gV == 0 {
		goto aB
	}
	c2 = m.G5
	ah = m.Env.PySlice_New(m, c2, f, c2)
	a = m.M
	if ah == 0 {
		B = f
		C = K
		goto b
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	D = m.T0[gW].(func(*base.Module, int32, int32) int32)(m, e, ah)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c3 {
		goto aC
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c4
	if c4 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aC:
	if D == 0 {
		B = f
		C = K
		goto b
	}
	c5 = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[130])))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[131])))
	if c6 < 1 {
		goto aD
	}
	gX = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	if gX != 16 {
		goto aD
	}
	c7 = m.G1
	c8 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[131]))) = c8
	ai = *(*int32)(unsafe.Add(a, uint32(c7+819956+c8<<2)+900))
	eS = 0
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = eS
	*(*int64)(unsafe.Add(a, uint32(ai))) = eS
	gY = m.Env.PyObject_Init(m, ai, ay)
	a = m.M
	m.Env.PyObject_GC_Track(m, ai)
	a = m.M
	A = ai
bR:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = D
	dd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dd {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = dd + 1
bS:
	aj = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[132])))
	aA = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[133])))
	aB = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[134])))
	aC = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[135])))
	g5 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[136])))
	g = m.Env.X_PyObject_GC_New(m, g5)
	a = m.M
	if g == 0 {
		ak = A
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	g6 = m.G2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g6 + 4271
	de = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < de {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = de + 1
bT:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = aD
	*(*uint8)(unsafe.Add(a, uint32(g)+60)) = uint8(aD)
	eT = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = eT
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = eT
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aD
	if aA == aD {
		goto aE
	}
	df = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < df {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = df + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = aA
	if aB == 0 {
		goto aF
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dg {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dg + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = aB
	if az == 0 {
		goto aG
	}
	dh = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dh {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = dh + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = az
	if aC == 0 {
		goto aH
	}
	di = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < di {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = di + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = aC
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dj {
		goto aI
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dk
	if dk != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aI:
	dl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dl {
		goto aJ
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dm
	if dm != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aJ:
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+60)))
	g8 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+60)) = uint8(g8)
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dn
	if g7 == dn {
		goto bU
	}
	g9 = m.G1
	ha = m.G38
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	m.Env.PyErr_SetString(m, hb, g9+39158)
	a = m.M
bV:
	dH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dH {
		B = f
		C = K
		goto b
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dI
	if dI != 0 {
		B = f
		C = K
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	B = f
	C = K
	goto b
bU:
	hc = m.G5
	hd = Fn7780(m, g, hc, b+144)
	a = m.M
	ds = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+60)) = uint8(ds)
	w = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if w == ds {
		goto bV
	}
	dt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dt {
		goto aK
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = du
	if du != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aK:
	he = m.G11
	if w == he {
		goto aL
	}
	hf = m.G12
	if w == hf {
		goto aL
	}
	hg = m.G5
	if w != hg {
		goto bW
	}
aL:
	hh = m.G11
	dw = base.B2i32(w == hh)
bX:
	dx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dx {
		goto aM
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dy
	if dy != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aM:
	if dw != 0 {
		goto bY
	}
	q = f
	i = c
	goto g
N:
	do = 221
	dp = m.G1
	Fn7766(m, dp+21697, do, dp+1722)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dq {
		goto aN
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dr
	if dr != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aN:
	E = D
	F = f
	G = e
	H = c
	I = do
	goto f
aB:
	g0 = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g0
	g1 = m.G1
	g2 = m.G13
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, g1+52105, b+32)
	a = m.M
	k = f
	l = e
	n = c
	o = c
	p = K
	goto a
aD:
	gZ = *(*int32)(unsafe.Add(a, uint32(ay)+152))
	c9 = m.T0[gZ].(func(*base.Module, int32, int32) int32)(m, ay, 0)
	a = m.M
	if c9 != 0 {
		A = c9
		goto bR
	}
	da = m.G5
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < db {
		ak = da
		goto N
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = db + 1
	ak = dc
	goto N
bW:
	dv = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if 0 <= dv {
		dw = dv
		goto bX
	}
	E = w
	F = f
	G = e
	H = c
	I = 221
	goto f
bY:
	dz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hi = m.G26
	hj = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[123])))
	if dz != hi {
		goto bZ
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bl&1 == 0 {
		goto b0
	}
	dA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dA {
		al = R
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = dA + 1
	al = R
aO:
	dF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dF {
		q = f
		i = al
		goto g
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dG
	if dG != 0 {
		q = f
		i = al
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = f
	i = al
	goto g
k:
	if S != 0 {
		al = S
		goto aO
	}
	k = f
	l = e
	n = c
	o = c
	p = 222
	goto a
b1:
	dD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if dB != 0 {
		goto b2
	}
	dE = dD
b3:
	hs = m.Env.PyLong_FromLong(m, dE+1)
	a = m.M
	S = hs
	goto k
bZ:
	hp = m.G27
	if dz != hp {
		goto b4
	}
	h0 = *(*float64)(unsafe.Add(a, uint32(f)+8))
	hq = m.Env.PyFloat_FromDouble(m, base.F64_add(h0, float64(1)))
	a = m.M
	S = hq
	goto k
b0:
	dB = bl & 2
	dC = int32(uint32(bl) >> 3)
	if dC == 1 {
		goto b1
	}
	if dC != 2 {
		goto b5
	}
	hU = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	hV = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	eU = hU<<30 | hV
	if dB != 0 {
		goto b6
	}
	eV = eU
b7:
	hk = m.Env.PyLong_FromLongLong(m, eV+1)
	a = m.M
	S = hk
	goto k
b5:
	hl = m.G26
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+48))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = m.T0[hn].(func(*base.Module, int32, int32) int32)(m, f, R)
	a = m.M
	S = ho
	goto k
b6:
	eV = 0 - eU
	goto b7
b4:
	hr = m.Env.PyNumber_Add(m, f, R)
	a = m.M
	S = hr
	goto k
b2:
	dE = 0 - dD
	goto b3
bB:
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = h
	dS = 0
	aF = m.Env.PyObject_VectorcallMethod(m, hF, b+144, int32(-2147483646), dS)
	a = m.M
	if aF == dS {
		goto ah
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dT {
		goto v
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dU
	if dU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto v
am:
	hD = m.Env.PyList_Append(m, h, x)
	a = m.M
	if 0 <= hD {
		goto v
	}
	goto ah
ak:
	hy = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = hy
	hz = m.G1
	hA = m.G13
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_Format(m, hB, hz+52105, b)
	a = m.M
	k = q
	l = e
	n = c
	o = i
	p = 223
	goto a
bD:
	d2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d2 {
		U = q
		V = e
		W = i
		goto j
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d3
	if d3 != 0 {
		U = q
		V = e
		W = i
		goto j
	}
	d4 = T
	d5 = q
	d6 = e
	d7 = i
	goto aj
}
func Fn8091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, e9, b, bu, aX, aY, bv, aZ, bw, a0, bx, a1, fa, fb, by, fc int32
	var bz, fd, bA, a2, bB, fe, bC, ff, bD, a3, fg, au, fh, fi, fj, av int32
	var bE, bF, aw, bG, bH, ax, bI, a4, a5, a6, bJ, fk, bK, fl, bL, a7 int32
	var fm, bM, fn, bN, f, x, g, a8, bO, fo, fp, fq, bP, fr, O, fs int32
	var bQ, bR, bS, ft, fu, fv, ay, bT, bU, az, bV, bW, bX, bY, bZ, b0 int32
	var fw, a9, fx, fy, fz, fA, P, b1, b2, b3, fB, b4, fC, fD, b5, fE int32
	var b6, fF, fG, y, fH, fI, b7, b8, H, fJ, b9, ca, fK, cb, e, fL int32
	var cc, cd, I, ce, cf, cg, aA, fM, J, ch, fN, aB, ba, ci, cj, ck int32
	var cl, ab, Q, cm, cn, co, ac, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, aC, fO, bb, K, fP, cz, bc, cA, bd, cB, fQ, L, i, j, fR int32
	var fS, c, d, fT, cC, fU, cD, fV, fW, v, fX, cE, cF, fY, fZ, f0 int32
	var f1, cG, ad, cH, cI, cJ, cK, cL, cM, f2, cN, cO, f3, be, f4, ae int32
	var cP, cQ, f5, f6, f7, f8, bf, f9, cR, cS, ga, bg, gb, af, cT, cU int32
	var gc, gd, ge, bh, gf, cV, gg, cW, gh, gi, h, cX, gj, gk, cY, bi int32
	var gl, cZ, c0, gm, gn, gp, gq, gr, gs, gt, gu, c1, c2, gv, k, c3 int32
	var c4, c5, gw, c6, gx, c7, gy, gz, c8, c9, da, F, gA, gB, aD, aE int32
	var db, dc, dd, de, ag, R, df, dg, dh, bj, di, dj, dk, dl, dm, dn int32
	var S, bk, do, dp, dq, dr, gC, gD, ds, dt, aF, du, dv, dw, dx, dy int32
	var dz, gE, dA, gF, dB, gG, gH, gI, dC, gJ, gK, gL, gM, T, dD, dE int32
	var dF, dG, gN, gO, dH, G, gP, gQ, aG, aH, dI, dJ, dK, dL, ah, U int32
	var dM, dN, dO, bl, dP, dQ, dR, dS, dT, gR, dU, bm, gS, bn, dV, dW int32
	var gT, dX, gU, dY, gV, V, ai, gW, dZ, gX, d0, gY, gZ, o, d1, d2 int32
	var g0, g1, aj, d3, bo, d4, d5, d6, d7, d8, d9, g2, g3, g4, bp, bq int32
	var g5, g6, ea, g7, br, eb, g8, g9, z, A, B, ec, aI, aJ, aK, aL int32
	var ed, ee, p, q, r, aM, ef, eg, l, n, W, aN, eh, ei, ej, X int32
	var Y, Z, aa, ha, ek, hb, hc, hd, el, he, hf, hg, hh, w, em, en int32
	var eo, ep, hi, hj, hk, hl, hm, bs, eq, er, hn, bt, es, et, eu, ev int32
	var ew, ex, ey, ez, eA, aO, eB, eC, eD, eE, eF, ho, eG, hp, eH, hq int32
	var hr, N, ak, al, eI, eJ, aP, eK, eL, eM, eN, aQ, eO, eP, s, t int32
	var u, aR, eQ, eR, C, D, E, aS, eS, eT, am, an, ao, aT, eU, eV int32
	var eW, ap, aq, ar, eX, eY, eZ, e0, aU, e1, e2, aV, e3, e4, aW, e5 int32
	var e6, as int32
	var hs, ht, hu, hv, e7, e8 int64
	var hw, hx float64
	_, _, _ = fj, fs, fv
	at = 0
	e9 = m.G0
	b = e9 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	bu = m.G1
	hs = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ht
	if l3 == at {
		goto O
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aX < 0 {
		goto l
	}
	if aX == 0 {
		goto O
	}
	switch l2 {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto aF
	default:
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 47183
	fs = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aH
	}
	bQ = O + 4318
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bQ
	if l2 < 1 {
		goto aJ
	}
	bR = 3
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bR
	if l2 < 1 {
		goto aL
	}
	bS = O + 18628
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bS
	ft = m.G13
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_Format(m, fu, O+88888, b)
	a = m.M
i:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ay == 0 {
		goto m
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bT {
		goto m
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bU
	if bU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
m:
	az = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if az == 0 {
		goto n
	}
	bV = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bV {
		goto n
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bW
	if bW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
n:
	bX = m.G1
	Fn7925(m, bX+47163, 477, bX+2114)
	a = m.M
	as = 0
j:
	m.G0 = b + 112
	return as
S:
	if ar == 0 {
		goto o
	}
	eX = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eX {
		goto o
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eY
	if eY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
o:
	if aq == 0 {
		goto p
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eZ {
		goto p
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = e0
	if e0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
p:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aU == 0 {
		goto q
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < e1 {
		goto q
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = e2
	if e2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
q:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aV == 0 {
		goto r
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e3 {
		goto r
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = e4
	if e4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
r:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aW == 0 {
		as = ap
		goto j
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < e5 {
		as = ap
		goto j
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = e6
	if e6 != 0 {
		as = ap
		goto j
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	as = ap
	goto j
e:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aT == 0 {
		goto s
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eU {
		goto s
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eV
	if eV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
s:
	eW = m.G1
	Fn7925(m, eW+47163, am, eW+2114)
	a = m.M
	ap = 0
	aq = an
	ar = ao
	goto S
d:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aS == 0 {
		am = C
		an = D
		ao = E
		goto e
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eS {
		am = C
		an = D
		ao = E
		goto e
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eT
	if eT != 0 {
		am = C
		an = D
		ao = E
		goto e
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	am = C
	an = D
	ao = E
	goto e
a:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aR == 0 {
		C = s
		D = t
		E = u
		goto d
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eQ {
		C = s
		D = t
		E = u
		goto d
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eR
	if eR != 0 {
		C = s
		D = t
		E = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	C = s
	D = t
	E = u
	goto d
T:
	fw = m.G5
	if f == fw {
		goto U
	}
	if b0 != 0 {
		goto U
	}
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fy
	fz = m.G38
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	P = Fn7937(m, fA, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	if P != 0 {
		goto aN
	}
	am = 502
	an = f
	ao = a9
	goto e
aO:
	bY = 0
	bZ = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if bY <= bZ {
		b0 = bZ
		goto T
	}
	s = 501
	t = f
	u = bY
	goto a
k:
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a8
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bO {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bO + 1
aP:
	fo = m.G5
	fp = m.G12
	fq = m.G11
	bP = base.B2i32(x == fq) | (base.B2i32(x == fp) | base.B2i32(x == fo))
	if bP != 1 {
		goto aO
	}
	fr = m.G11
	b0 = base.B2i32(x == fr)
	goto T
O:
	switch l2 + -1 {
	case 0:
		a4 = at
		a5 = 0
		goto V
	case 1:
		bH = at
		goto W
	case 2:
		goto aQ
	default:
		goto aG
	}
l:
	av = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if av == 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bE {
		goto i
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = bF
	if bF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto i
P:
	a1 = 0
	fa = m.G1
	fb = Fn8017(m, l3, l1+l2<<2, b+64, a1, b+88, l2, aX, fa+47183, a1)
	a = m.M
	if fb < a1 {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if by != 0 {
		a2 = by
		goto aR
	}
	fc = m.G11
	bz = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < bz {
		goto aS
	}
	fd = m.G11
	*(*int32)(unsafe.Add(a, uint32(fd))) = bz + 1
aS:
	bA = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bA
	a2 = bA
aR:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bB != 0 {
		a3 = bB
		goto aT
	}
	fe = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < bC {
		goto aU
	}
	ff = m.G5
	*(*int32)(unsafe.Add(a, uint32(ff))) = bC + 1
aU:
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bD
	a3 = bD
aT:
	if l2 != 0 {
		f = a3
		x = a2
		goto k
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if fg != 0 {
		f = a3
		x = a2
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au + 47183
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au + 89434
	fh = m.G13
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = m.Env.PyErr_Format(m, fi, au+88888, b+32)
	a = m.M
	goto l
Q:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bx {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bx + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a0
	goto P
R:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bw {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bw + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aZ
	goto Q
aF:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bv {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bv + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aY
	goto R
V:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bJ {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bJ + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	if a5 != 0 {
		a7 = a5
		goto aZ
	}
	fk = m.G11
	bK = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < bK {
		goto a0
	}
	fl = m.G11
	*(*int32)(unsafe.Add(a, uint32(fl))) = bK + 1
a0:
	bL = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bL
	a7 = bL
aZ:
	if a4 != 0 {
		f = a4
		x = a7
		goto k
	}
	fm = m.G5
	bM = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < bM {
		goto a1
	}
	fn = m.G5
	*(*int32)(unsafe.Add(a, uint32(fn))) = bM + 1
a1:
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bN
	f = bN
	x = a7
	goto k
W:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bI {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bI + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	a4 = bH
	a5 = ax
	goto V
aQ:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bG {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bG + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aw
	bH = aw
	goto W
aH:
	bQ = O + 5029
	goto aI
aJ:
	bR = 1
	goto aK
aL:
	bS = O + 89434
	goto aM
U:
	fB = m.G5
	b4 = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < b4 {
		goto a4
	}
	fC = m.G5
	*(*int32)(unsafe.Add(a, uint32(fC))) = b4 + 1
a4:
	fD = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[140])))
	fE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(fE)+72))
	if b6 == 0 {
		goto a5
	}
	fF = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, g, b5)
	a = m.M
	y = fF
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	fH = m.G5
	if y != 0 {
		goto a7
	}
	C = 505
	D = f
	E = fH
	goto d
aN:
	b1 = 0
	Fn8051(m, P, b1)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b2 {
		goto X
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b3
	if b3 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	C = 502
	D = f
	E = b1
	goto d
a5:
	fG = m.Env.PyObject_GetAttr(m, g, b5)
	a = m.M
	y = fG
	goto a6
a7:
	fI = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[141])))
	H = m.Env.X_PyType_Lookup(m, b7, b8)
	a = m.M
	if H == 0 {
		goto a8
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(fJ)+136))
	if b9 != 0 {
		goto a9
	}
	ca = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ca {
		e = H
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ca + 1
	e = H
Y:
	fL = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[142])))
	I = m.Env.X_PyType_Lookup(m, cc, cd)
	a = m.M
	if I == 0 {
		goto ba
	}
	ce = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+136))
	if cf != 0 {
		goto bb
	}
	cg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cg {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cg + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	J = I
	ch = ce
bd:
	fN = m.G28
	if ch == fN {
		goto be
	}
	ab = J
	Q = 0
	cm = b + 68
	cn = -2147483648
bf:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	ac = Fn7937(m, ab, cm, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	if Q == co {
		goto t
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cp {
		goto t
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cq
	if cq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
t:
	cr = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cr {
		goto Z
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cs
	if cs != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Z:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ct
	if ac == ct {
		goto u
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cu {
		goto aa
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cv
	if cv != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cw {
		goto ab
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cx
	if cx != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	cy = b + 68
	aC = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(aC)+92))
	bb = fO
bg:
	K = *(*int32)(unsafe.Add(a, uint32(bb)))
	if K == 0 {
		goto bh
	}
	fP = m.G5
	if K != fP {
		goto bi
	}
bh:
	cz = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if cz != 0 {
		bb = cz
		goto bg
	}
	bc = 0
	L = bc
	i = bc
	j = bc
bj:
	fR = m.G11
	fS = m.G5
	c = f
	d = fS
bk:
	fT = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[143])))
	fU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(fU)+72))
	if cD == 0 {
		goto bl
	}
	fV = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, g, cC)
	a = m.M
	v = fV
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	if v != 0 {
		goto bn
	}
	p = c
	q = d
	r = 506
c:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aM == 0 {
		l = p
		n = q
		W = r
		goto f
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ef {
		l = p
		n = q
		W = r
		goto f
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eg
	if eg != 0 {
		l = p
		n = q
		W = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	l = p
	n = q
	W = r
f:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aN == 0 {
		goto v
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eh {
		goto v
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ei
	if ei != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
v:
	ej = m.G1
	Fn7925(m, ej+47163, W, ej+2114)
	a = m.M
	Fn7926(m, aC, b+108, b+104, b+100)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if aa == 0 {
		goto w
	}
	ha = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(ha)+64))
	if ek != 0 {
		goto bo
	}
	hb = m.Env.PyObject_Call(m, e, aa, int32(0))
	a = m.M
	w = hb
ac:
	em = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < em {
		goto ad
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = en
	if en != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	eo = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eo {
		goto ae
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ep
	if ep != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ae:
	if w == 0 {
		goto w
	}
	hi = m.G11
	if w == hi {
		goto af
	}
	hj = m.G12
	if w == hj {
		goto af
	}
	hk = m.G5
	if w != hk {
		goto bp
	}
af:
	hl = m.G11
	bs = base.B2i32(w == hl)
bq:
	eq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eq {
		goto ag
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = er
	if er != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ag:
	if bs < 0 {
		goto w
	}
	if bs != 0 {
		goto br
	}
	hn = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn8015(m, hn, X, Y, Z)
	a = m.M
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bt
w:
	eJ = *(*int32)(unsafe.Add(a, uint32(aC)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = L
	if aP == 0 {
		goto x
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eK {
		goto x
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eL
	if eL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
x:
	if i == 0 {
		goto y
	}
	eM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eM {
		goto y
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eN
	if eN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	aQ = 505
	if j == 0 {
		s = aQ
		t = l
		u = n
		goto a
	}
	eO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eO {
		s = aQ
		t = l
		u = n
		goto a
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eP
	if eP != 0 {
		s = aQ
		t = l
		u = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	s = aQ
	t = l
	u = n
	goto a
g:
	eI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eI {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = eI + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ap = N
	aq = ak
	ar = al
	goto S
ah:
	ed = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ed {
		p = aI
		q = aJ
		r = aL
		goto c
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ee
	if ee != 0 {
		p = aI
		q = aJ
		r = aL
		goto c
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	p = aI
	q = aJ
	r = aL
	goto c
b:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ec == 0 {
		p = z
		q = A
		r = B
		goto c
	}
	aI = z
	aJ = A
	aK = ec
	aL = B
	goto ah
u:
	ea = *(*int32)(unsafe.Add(a, uint32(e)))
	g7 = m.G5
	br = 505
	if 1073741823 < ea {
		s = br
		t = f
		u = g7
		goto a
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eb
	g8 = m.G5
	if eb != 0 {
		s = br
		t = f
		u = g8
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g9 = m.G5
	s = br
	t = f
	u = g9
	goto a
ba:
	g5 = m.G4
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	m.Env.PyErr_SetObject(m, g6, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto u
z:
	s = 505
	t = bp
	u = bq
	goto a
a8:
	g2 = m.G4
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	m.Env.PyErr_SetObject(m, g3, b8)
	a = m.M
	g4 = m.G5
	bp = f
	bq = g4
	goto z
a9:
	fK = m.G5
	cb = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, H, y, b7)
	a = m.M
	if cb == 0 {
		bp = f
		bq = fK
		goto z
	}
	e = cb
	goto Y
bb:
	aA = m.T0[cf].(func(*base.Module, int32, int32, int32) int32)(m, I, y, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	if aA == 0 {
		goto u
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	J = aA
	ch = fM
	goto bd
be:
	aB = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ci {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ci + 1
bt:
	cj = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cj {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cj + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aB
	ck = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ck {
		goto ai
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cl
	if cl != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ai:
	ab = aB
	Q = ba
	cm = b + 64
	cn = 1
	goto bf
bi:
	cA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cA {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cA + 1
bv:
	bd = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cB {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cB + 1
bw:
	fQ = m.Env.PyException_GetTraceback(m, K)
	a = m.M
	L = K
	i = bd
	j = fQ
	goto bj
bl:
	fW = m.Env.PyObject_GetAttr(m, g, cC)
	a = m.M
	v = fW
	goto bm
bn:
	fX = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[144])))
	if v != cE {
		goto bx
	}
	ad = 1
A:
	cH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cH {
		goto aj
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cI
	if cI != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aj:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cJ
	if ad == cJ {
		goto by
	}
	if bP != 0 {
		cL = base.B2i32(x == fR)
		goto ak
	}
	cK = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if 0 <= cK {
		cL = cK
		goto ak
	}
	z = c
	A = d
	B = 507
	goto b
bx:
	cF = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fY = m.G26
	if cF == fY {
		fZ = *(*int32)(unsafe.Add(a, uint32(v)+8))
		ad = fZ & 1
		goto A
	}
	f0 = m.G27
	if cF == f0 {
		hw = *(*float64)(unsafe.Add(a, uint32(v)+8))
		ad = base.F64_eq(hw, float64(0))
		goto A
	}
	f1 = m.Env.PyObject_RichCompare(m, v, cE, int32(2))
	a = m.M
	cG = Fn8048(m, f1)
	a = m.M
	if 0 <= cG {
		ad = cG
		goto A
	}
	z = c
	A = d
	B = 506
	goto b
B:
	gW = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[140])))
	gX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(gX)+72))
	if d0 == 0 {
		goto bz
	}
	gY = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, g, dZ)
	a = m.M
	o = gY
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	d1 = 516
	if o == 0 {
		p = V
		q = ai
		r = d1
		goto c
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d2 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = d2 + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	aj = m.Env.PyObject_VectorcallMethod(m, g1, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	d3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if d3 < 1073741824 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
C:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d7
	if aj == d7 {
		p = V
		q = ai
		r = d1
		goto c
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d8 {
		goto al
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d9
	if d9 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	c = V
	d = ai
	goto bk
am:
	gP = *(*int32)(unsafe.Add(a, uint32(G)+4))
	gQ = m.G28
	if gP == gQ {
		goto bD
	}
	ah = G
	U = 0
	dM = -2147483648
	dN = cy
bE:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dO
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	bl = Fn7937(m, ah, dN, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl
	if U == dO {
		goto D
	}
	dP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dP {
		goto D
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dQ
	if dQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dR {
		goto an
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dS
	if dS != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
an:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dT
	gR = m.G5
	dU = 511
	if bl == dT {
		z = c
		A = gR
		B = dU
		goto b
	}
	bm = Fn8082(m, bl, c, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bm
	gS = m.G5
	if bm != 0 {
		goto bF
	}
	z = c
	A = gS
	B = dU
	goto b
E:
	if i == 0 {
		goto F
	}
	du = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < du {
		goto F
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dv
	if dv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	if L == 0 {
		goto G
	}
	dw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dw {
		goto G
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dx
	if dx != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
G:
	if j == 0 {
		goto H
	}
	dy = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dy {
		goto H
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dz
	if dz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	gE = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[146])))
	gF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(gF)+64))
	if dB != 0 {
		goto bG
	}
	gG = m.Env.PyObject_Call(m, e, dA, int32(0))
	a = m.M
	T = gG
ao:
	dD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dD {
		goto ap
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dE
	if dE != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ap:
	if T == 0 {
		bp = aF
		bq = d
		goto z
	}
	dF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dF {
		goto aq
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dG
	if dG != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aq:
	gN = m.G11
	gO = m.G12
	if ad != 0 {
		goto bH
	}
	dH = gN
bI:
	N = dH
	ak = aF
	al = d
	goto g
ar:
	gA = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gB = m.G28
	if gA == gB {
		goto bJ
	}
	ag = F
	R = 0
	df = -2147483648
	dg = cy
bK:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	bj = Fn7937(m, ag, dg, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bj
	if R == dh {
		goto I
	}
	di = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < di {
		goto I
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dj
	if dj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dk {
		goto as
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dl
	if dl != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
as:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dm
	dn = 513
	if bj == dm {
		z = c
		A = d
		B = dn
		goto b
	}
	S = Fn8081(m, d, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	if S == 0 {
		z = c
		A = d
		B = dn
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+100))
	do = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < do {
		goto at
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = dp
	if dp != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dq {
		goto au
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dr
	if dr != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
au:
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[144])))
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ds
	dt = Fn8078(m, S, gD)
	a = m.M
	if ds <= dt {
		goto bL
	}
	z = S
	A = d
	B = 514
	goto b
by:
	gf = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[143])))
	gg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(gg)+72))
	if cW == 0 {
		goto bM
	}
	gh = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, g, cV)
	a = m.M
	h = gh
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	if h != 0 {
		goto bO
	}
	l = c
	n = d
	W = 518
	goto f
ak:
	if cL == 0 {
		aF = c
		goto E
	}
	cM = m.G5
	if c == cM {
		V = cM
		ai = d
		goto B
	}
	f2 = m.G5
	if d != f2 {
		goto bP
	}
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cN
	cO = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[147])))
	be = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[148])))
	f4 = *(*int32)(unsafe.Add(a, uint32(be)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, f3, be, f4)
	a = m.M
	if ae == cN {
		goto bQ
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cP {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cP + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	G = ae
	goto am
bP:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cR
	cS = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[147])))
	bg = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[148])))
	gb = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, ga, bg, gb)
	a = m.M
	if af == cR {
		goto bS
	}
	cT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cT {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cT + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
	F = af
	goto ar
bQ:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto av
	}
	f5 = m.G15
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = m.Env.PyErr_GivenExceptionMatches(m, cQ, f6)
	a = m.M
	if f7 != 0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	f8 = m.G5
	p = c
	q = f8
	r = 511
	goto c
av:
	bf = Fn7944(m, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf
	f9 = m.G5
	if bf != 0 {
		G = bf
		goto am
	}
	z = c
	A = f9
	B = 511
	goto b
bU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto av
bS:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto aw
	}
	gc = m.G15
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_GivenExceptionMatches(m, cU, gd)
	a = m.M
	if ge != 0 {
		goto bV
	}
	l = c
	n = d
	W = 513
	goto f
aw:
	bh = Fn7944(m, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bh
	if bh != 0 {
		F = bh
		goto ar
	}
	z = c
	A = d
	B = 513
	goto b
bV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
bM:
	gi = m.Env.PyObject_GetAttr(m, g, cV)
	a = m.M
	h = gi
	goto bN
bO:
	cX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gj = m.G26
	gk = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[149])))
	if cX != gj {
		goto bW
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bi&1 == 0 {
		goto bX
	}
	gl = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	k = gl
h:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	if k != 0 {
		goto bY
	}
	p = c
	q = d
	r = 518
	goto c
bZ:
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if cZ != 0 {
		goto b0
	}
	c2 = c1
b1:
	gv = m.Env.PyLong_FromLong(m, c2+-1)
	a = m.M
	k = gv
	goto h
bW:
	gs = m.G27
	if cX != gs {
		goto b2
	}
	hx = *(*float64)(unsafe.Add(a, uint32(h)+8))
	gt = m.Env.PyFloat_FromDouble(m, base.F64_add(hx, float64(-1)))
	a = m.M
	k = gt
	goto h
bX:
	cZ = bi & 2
	c0 = int32(uint32(bi) >> 3)
	if c0 == 1 {
		goto bZ
	}
	if c0 != 2 {
		goto b3
	}
	hu = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	hv = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	e7 = hu<<30 | hv
	if cZ != 0 {
		goto b4
	}
	e8 = e7
b5:
	gm = m.Env.PyLong_FromLongLong(m, e8+-1)
	a = m.M
	k = gm
	goto h
b3:
	gn = m.G26
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+48))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+4))
	gr = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, h, cY)
	a = m.M
	k = gr
	goto h
b4:
	e8 = 0 - e7
	goto b5
b2:
	gu = m.Env.PyNumber_InPlaceSubtract(m, h, cY)
	a = m.M
	k = gu
	goto h
b0:
	c2 = 0 - c1
	goto b1
bY:
	c3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c3 {
		goto ax
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c4
	if c4 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ax:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c5
	gw = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[143])))
	gx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(gx)+76))
	if c7 == c5 {
		goto b6
	}
	gy = m.T0[c7].(func(*base.Module, int32, int32, int32) int32)(m, g, c6, k)
	a = m.M
	c8 = gy
b7:
	if 0 <= c8 {
		goto b8
	}
	aI = c
	aJ = d
	aK = k
	aL = 518
	goto ah
b6:
	gz = m.Env.PyObject_SetAttr(m, g, c6, k)
	a = m.M
	c8 = gz
	goto b7
b8:
	c9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c9 {
		goto ay
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = da
	if da != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	aF = c
	goto E
bJ:
	aD = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(F)+8))
	db = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < db {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = db + 1
b9:
	dc = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dc {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dc + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	dd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dd {
		goto az
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = de
	if de != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
az:
	ag = aE
	R = aD
	df = 1
	dg = b + 64
	goto bK
bL:
	if dt != 0 {
		aF = S
		goto E
	}
	V = S
	ai = d
	goto B
bG:
	gH = m.G1
	gI = m.Env.Py_EnterRecursiveCall(m, gH+9520)
	a = m.M
	if gI != 0 {
		goto aA
	}
	dC = m.T0[dB].(func(*base.Module, int32, int32, int32) int32)(m, e, dA, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dC != 0 {
		T = dC
		goto ao
	}
	gJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gJ != 0 {
		goto aA
	}
	gK = m.G1
	gL = m.G16
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	m.Env.PyErr_SetString(m, gM, gK+36487)
	a = m.M
aA:
	T = 0
	goto ao
bH:
	dH = gO
	goto bI
bD:
	aG = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dI {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = dI + 1
cb:
	dJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dJ {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dJ + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	dK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dK {
		goto aB
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dL
	if dL != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aB:
	ah = aH
	U = aG
	dM = 1
	dN = b + 64
	goto bE
bF:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dV = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dV {
		goto aC
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = dW
	if dW != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aC:
	gT = m.G5
	dX = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < dX {
		goto aD
	}
	gU = m.G5
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = dY
	if dY != 0 {
		goto aD
	}
	gV = m.G5
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	V = c
	ai = bm
	goto B
bz:
	gZ = m.Env.PyObject_GetAttr(m, g, dZ)
	a = m.M
	o = gZ
	goto bA
bC:
	bo = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bo
	if bo == 0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	d5 = bo
ce:
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d6
	if d6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto C
cd:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	d4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d4 {
		goto C
	}
	d5 = d4
	goto ce
bo:
	hc = m.G1
	hd = m.Env.Py_EnterRecursiveCall(m, hc+9520)
	a = m.M
	if hd != 0 {
		goto aE
	}
	el = m.T0[ek].(func(*base.Module, int32, int32, int32) int32)(m, e, aa, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if el != 0 {
		w = el
		goto ac
	}
	he = m.Env.PyErr_Occurred(m)
	a = m.M
	if he != 0 {
		goto aE
	}
	hf = m.G1
	hg = m.G16
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	m.Env.PyErr_SetString(m, hh, hf+36487)
	a = m.M
aE:
	w = 0
	goto ac
bp:
	hm = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	bs = hm
	goto bq
br:
	if X == 0 {
		goto J
	}
	es = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < es {
		goto J
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = et
	if et != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
J:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eu
	if Y == eu {
		goto K
	}
	ev = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ev {
		goto K
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ew
	if ew != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
K:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ex
	if Z == ex {
		goto L
	}
	ey = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ey {
		goto L
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ez
	if ez != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
L:
	eA = *(*int32)(unsafe.Add(a, uint32(aC)+92))
	aO = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = L
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eB
	if aO == eB {
		goto M
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eC {
		goto M
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eD
	if eD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
M:
	if i == 0 {
		goto N
	}
	eE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eE {
		goto N
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eF
	if eF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	ho = m.G12
	if j == 0 {
		N = ho
		ak = l
		al = n
		goto g
	}
	eG = *(*int32)(unsafe.Add(a, uint32(j)))
	hp = m.G12
	if 1073741823 < eG {
		N = hp
		ak = l
		al = n
		goto g
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eH
	hq = m.G12
	if eH != 0 {
		N = hq
		ak = l
		al = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	hr = m.G12
	N = hr
	ak = l
	al = n
	goto g
}
func Fn8756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gJ, b, bE, gK, cO, bF, bG, cP, bH, cQ, bI, cR, bJ, gL, gM, cS int32
	var gN, cT, gO, cU, bK, cV, gP, cW, gQ, cX, bL, cY, aV, cZ, bM, gR int32
	var aW, gS, gT, gU, aX, c0, c1, bN, aY, c2, c3, aZ, c4, bO, bP, bQ int32
	var c5, gV, c6, gW, c7, c8, gX, c9, gY, da, db, a0, dc, g, l, bR int32
	var j, dd, de, df, gZ, bS, g0, aj, dg, O, g1, dh, di, dj, g2, g3 int32
	var g4, a1, dk, dl, a2, dm, dn, a3, do, dp, dq, dr, g5, g6, g7, ds int32
	var n, g8, g9, bT, bU, dt, du, dv, dw, P, dx, ak, dy, d, dz, dA int32
	var dB, dC, dD, ha, hb, dE, dF, a4, dG, hc, bV, a5, dH, hd, dI, bW int32
	var dJ, dK, al, he, hf, hg, hh, bX, dL, dM, dN, hi, hj, hk, a6, dO int32
	var a7, dP, bY, dQ, dR, dS, bZ, dT, am, an, ao, dU, dV, h, dW, dX int32
	var hl, hm, a8, Q, dY, hn, R, ho, ap, dZ, hp, hq, d0, d1, d2, d3 int32
	var d4, d5, d6, S, e, i, d7, d8, d9, ea, hr, hs, b0, eb, ht, hu int32
	var a9, hv, ec, hw, ed, hx, k, ee, hy, b1, hz, aq, ef, eg, hA, hB int32
	var hC, eh, o, hD, hE, b2, b3, ei, ej, ek, el, em, en, T, ar, c int32
	var eo, ep, eq, er, es, b4, et, hF, hG, eu, ev, ba, ew, hH, b5, bb int32
	var ex, hI, b6, bc, ey, hJ, b7, bd, ez, hK, eA, b8, eB, eC, as, hL int32
	var hM, hN, hO, eD, eE, eF, hP, hQ, hR, be, eG, bf, eH, bg, eI, bh int32
	var eJ, b9, eK, eL, eM, eN, ca, eO, eP, at, au, av, aw, ax, eQ, eR int32
	var f, eS, eT, hS, hT, U, V, bi, hU, cb, s, eU, hV, C, hW, W int32
	var hX, ay, hY, hZ, eV, eW, eX, eY, eZ, e0, e1, e2, t, u, v, p int32
	var w, e3, e4, e5, e6, h0, h1, h2, h3, e7, e8, e9, h4, h5, cc, fa int32
	var h6, h7, bj, h8, fb, h9, fc, ia, D, ib, ic, cd, fd, id, ie, bk int32
	var ig, fe, ih, ff, ii, E, ij, ik, ce, fg, il, im, bl, in, fh, io int32
	var fi, ip, F, iq, ir, cf, fj, is, it, bm, iu, fk, iv, fl, iw, x int32
	var y, z, A, fm, ix, cg, iy, az, fn, fo, iz, iA, iB, fp, q, iC int32
	var iD, ch, ci, fq, fr, fs, ft, fu, fv, aA, X, Y, fw, fx, fy, fz int32
	var fA, iE, iF, aB, aC, fB, fC, cj, ck, fD, fE, bn, G, bo, B, r int32
	var fF, fG, fH, fI, fJ, fK, iG, fL, iH, fM, iI, iJ, fN, fO, cl, cm int32
	var aD, aE, aF, aG, aH, fP, fQ, iK, iL, iM, iN, iO, bp, cn, fR, fS int32
	var fT, fU, fV, fW, bq, br, bs, bt, bu, bv, bw, fX, co, cp, cq, fY int32
	var fZ, iP, iQ, iR, iS, iT, f0, cr, cs, ct, cu, cv, cw, cx, cy, aI int32
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, aJ, f1, f2, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, Z int32
	var aa, ab, ac, ad, gd, ge, gf, gg, gh, gi, gj, H, I, ae, J, gk int32
	var K, cI, cJ, af, cK, ag, aT, ah, ai, gl, gm, gn, gp, gq, gr, gs int32
	var gt, gu, gv, cL, cM, cN, bx, by, bz, gw, gx, L, N, gy, gz, bA int32
	var gA, gB, bB, gC, gD, bC, gE, gF, bD, gG, gH, aU int32
	var gI, iU, iV int64
	_, _, _, _, _, _, _, _, _ = gU, g1, g4, hh, hk, hO, hR, iO, iT
	gJ = m.G0
	b = gJ - 208
	m.G0 = b
	gI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gI
	bE = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gK
	iU = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iV
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto Q
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bF < 0 {
		goto l
	}
	if bF == 0 {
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
		goto aK
	default:
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 7822
	g1 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aM
	}
	dh = O + 4318
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dh
	if l2 < 1 {
		goto aO
	}
	di = 3
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = di
	if l2 < 1 {
		goto aQ
	}
	dj = O + 18628
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dj
	g2 = m.G13
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, O+88888, b)
	a = m.M
c:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if a1 == 0 {
		goto m
	}
	dk = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dk {
		goto m
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dl
	if dl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
m:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if a2 == 0 {
		goto n
	}
	dm = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dm {
		goto n
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = dn
	if dn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
n:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if a3 == 0 {
		goto o
	}
	do = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < do {
		goto o
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dp
	if dp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
o:
	dq = m.G1
	Fn8555(m, dq+7809, 557, dq+2168)
	a = m.M
	aU = 0
d:
	m.G0 = b + 208
	return aU
e:
	if N == 0 {
		goto p
	}
	gy = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gy {
		goto p
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gz
	if gz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
p:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bA == 0 {
		goto q
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gA {
		goto q
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gB
	if gB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
q:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bB == 0 {
		goto r
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gC {
		goto r
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gD
	if gD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
r:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bC == 0 {
		goto s
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gE {
		goto s
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gF
	if gF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
s:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bD == 0 {
		aU = L
		goto d
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gG {
		aU = L
		goto d
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gH
	if gH != 0 {
		aU = L
		goto d
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	aU = L
	goto d
U:
	gw = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gw {
		L = by
		N = bz
		goto e
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gx
	if gx != 0 {
		L = by
		N = bz
		goto e
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	L = by
	N = bz
	goto e
V:
	if cL == 0 {
		L = cM
		N = cN
		goto e
	}
	bx = cL
	by = cM
	bz = cN
	goto U
t:
	gl = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gl {
		goto W
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gm
	if gm != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
W:
	if af == 0 {
		goto u
	}
	gn = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gn {
		goto u
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gp
	if gp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
u:
	if ah == 0 {
		goto v
	}
	gq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gq {
		goto v
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gr
	if gr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
v:
	if ai == 0 {
		goto w
	}
	gs = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gs {
		goto w
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gt
	if gt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
w:
	if ag == 0 {
		goto x
	}
	gu = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gu {
		goto x
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gv
	if gv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
x:
	cL = cI
	cM = cJ
	cN = cK
	goto V
a:
	gk = m.G1
	Fn8555(m, gk+7809, ae, gk+2168)
	a = m.M
	K = 0
	if J == K {
		cL = H
		cM = K
		cN = I
		goto V
	}
	cI = H
	cJ = K
	af = K
	cK = I
	ag = K
	aT = J
	ah = K
	ai = K
	goto t
X:
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
	H = gf
	I = gh
	ae = gi
	J = gj
	goto a
f:
	gd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gd {
		H = Z
		I = ab
		ae = ac
		J = ad
		goto a
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ge
	if ge != 0 {
		H = Z
		I = ab
		ae = ac
		J = ad
		goto a
	}
	gf = Z
	gg = aa
	gh = ab
	gi = ac
	gj = ad
	goto X
Y:
	if aS == 0 {
		goto y
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < f3 {
		goto y
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = f4
	if f4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
y:
	if aN == 0 {
		goto z
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < f5 {
		goto z
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = f6
	if f6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
z:
	if aR == 0 {
		goto A
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < f7 {
		goto A
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = f8
	if f8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
A:
	if aK == 0 {
		goto B
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < f9 {
		goto B
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ga
	if ga != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
B:
	if aM != 0 {
		goto aS
	}
	H = aL
	I = aO
	ae = aP
	J = aQ
	goto a
C:
	f1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < f1 {
		goto Z
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = f2
	if f2 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
Z:
	aK = cG
	aL = cz
	aM = cA
	aN = cB
	aO = cC
	aP = cD
	aQ = cE
	aR = cF
	aS = cH
	goto Y
aa:
	aI = 0
	if cy == aI {
		aK = aI
		aL = cr
		aM = aI
		aN = cs
		aO = ct
		aP = cu
		aQ = cv
		aR = cw
		aS = cx
		goto Y
	}
	cz = cr
	cA = aI
	cB = cs
	cC = ct
	cD = cu
	cE = cv
	cF = cw
	cG = aI
	cH = cx
	aJ = cy
	goto C
D:
	fY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fY {
		goto ab
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fZ
	if fZ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	iP = Fn8717(m)
	a = m.M
	if iP != 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = co
	iQ = m.G1
	iR = m.G38
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = m.Env.PyErr_Format(m, iS, iQ+37992, b+112)
	a = m.M
aT:
	f0 = 0
	cr = j
	cs = 0
	ct = g
	cu = 579
	cv = f0
	cw = f0
	cx = Q
	cy = cq
	goto aa
g:
	fX = m.G1
	Fn8555(m, fX+7809, bt, fX+2168)
	a = m.M
	cI = bq
	cJ = 0
	af = br
	cK = bs
	ag = bu
	aT = e
	ah = bv
	ai = bw
	goto t
ac:
	bq = fR
	br = fS
	bs = fT
	bt = fU
	bu = 0
	bv = fV
	bw = fW
	goto g
ad:
	cn = 0
	fR = k
	fS = cn
	fT = i
	fU = 582
	fV = cn
	fW = cn
	goto ac
h:
	Z = k
	aa = c
	ab = i
	ac = bp
	ad = e
	goto f
b:
	fP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fP {
		goto ae
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fQ
	if fQ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ae:
	iK = Fn8717(m)
	a = m.M
	if iK != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	iL = m.G1
	iM = m.G38
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = m.Env.PyErr_Format(m, iN, iL+37992, b+64)
	a = m.M
aU:
	cr = k
	cs = aE
	ct = i
	cu = 582
	cv = e
	cw = aD
	cx = aH
	cy = V
	goto aa
af:
	if e9 != 0 {
		x = t
		y = u
		z = v
		A = w
		goto i
	}
	h4 = m.G5
	if w != h4 {
		D = w
		goto E
	}
	h5 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[155])))
	fa = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < fa {
		bj = cc
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = fa + 1
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[155])))
	bj = h7
aV:
	h8 = m.G5
	fb = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < fb {
		D = bj
		goto E
	}
	h9 = m.G5
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(h9))) = fc
	if fc != 0 {
		D = bj
		goto E
	}
	ia = m.G5
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
	D = bj
E:
	ib = m.G5
	if t != ib {
		E = t
		goto F
	}
	ic = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[155])))
	fd = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < fd {
		bk = cd
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = fd + 1
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[155])))
	bk = ie
aW:
	ig = m.G5
	fe = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < fe {
		E = bk
		goto F
	}
	ih = m.G5
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ih))) = ff
	if ff != 0 {
		E = bk
		goto F
	}
	ii = m.G5
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
	E = bk
F:
	ij = m.G5
	if u != ij {
		F = u
		goto G
	}
	ik = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[155])))
	fg = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < fg {
		bl = ce
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = fg + 1
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[155])))
	bl = im
aX:
	in = m.G5
	fh = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < fh {
		F = bl
		goto G
	}
	io = m.G5
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(io))) = fi
	if fi != 0 {
		F = bl
		goto G
	}
	ip = m.G5
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
	F = bl
G:
	iq = m.G5
	if v != iq {
		x = E
		y = F
		z = v
		A = D
		goto i
	}
	ir = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[155])))
	fj = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < fj {
		bm = cf
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = fj + 1
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[155])))
	bm = it
aY:
	iu = m.G5
	fk = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < fk {
		x = E
		y = F
		z = bm
		A = D
		goto i
	}
	iv = m.G5
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(iv))) = fl
	if fl != 0 {
		x = E
		y = F
		z = bm
		A = D
		goto i
	}
	iw = m.G5
	m.Env.X_Py_Dealloc(m, iw)
	a = m.M
	x = E
	y = F
	z = bm
	A = D
i:
	fm = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[153])))
	cg = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[156])))
	iy = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, ix, cg, iy)
	a = m.M
	if az == 0 {
		goto aZ
	}
	fn = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fn {
		q = az
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = fn + 1
	q = az
ag:
	iC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	iD = m.G28
	if iC == iD {
		goto a0
	}
	fu = -2147483643
	fv = b + 176 | 4
	aA = q
	X = 0
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = X
	Y = Fn8545(m, aA, fv, fu)
	a = m.M
	if X == 0 {
		goto H
	}
	fw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fw {
		goto H
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fx
	if fx != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
H:
	fy = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fy {
		goto ah
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fz
	if fz != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ah:
	if Y != 0 {
		goto a2
	}
	cl = 588
	cm = 0
ai:
	bq = p
	br = x
	bs = A
	bt = cl
	bu = cm
	bv = y
	bw = z
	goto g
I:
	e8 = m.G1
	Fn8555(m, e8+7809, 579, e8+2168)
	a = m.M
	bx = j
	by = 0
	bz = g
	goto U
J:
	g8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g9 = m.G28
	if g8 == g9 {
		goto a3
	}
	P = 0
	dx = b + 180
	ak = n
	dy = -2147483646
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = P
	d = Fn8545(m, ak, dx, dy)
	a = m.M
	if P == 0 {
		goto K
	}
	dz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dz {
		goto K
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dA
	if dA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
K:
	dB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dB {
		goto aj
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dC
	if dC != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aj:
	if d == 0 {
		goto I
	}
	dD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ha = m.G21
	if dD == ha {
		goto a5
	}
	hb = m.G20
	if dD != hb {
		goto a6
	}
	dE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dE != 3 {
		al = dE
		goto ak
	}
	dF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dG {
		bV = dF
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dG + 1
	hc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bV = hc
a7:
	a5 = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dH {
		dI = bV
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dH + 1
	hd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dI = hd
a8:
	bW = *(*int32)(unsafe.Add(a, uint32(dI)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if dJ <= 1073741823 {
		dR = a4
		dS = dJ
		bZ = bW
		dT = a5
		goto al
	}
	am = a4
	an = bW
	ao = a5
am:
	dU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dU {
		S = am
		e = an
		i = ao
		goto j
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dV
	if dV == 0 {
		d3 = am
		d4 = d
		d5 = an
		d6 = ao
		goto an
	}
	S = am
	e = an
	i = ao
j:
	d7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d7 {
		goto ao
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d8
	if d8 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ao:
	d9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d9 {
		goto ap
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ea
	if ea != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ap:
	hr = m.G5
	if S != hr {
		k = S
		goto L
	}
	hs = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[155])))
	eb = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < eb {
		a9 = b0
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = eb + 1
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[155])))
	a9 = hu
a9:
	hv = m.G5
	ec = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < ec {
		k = a9
		goto L
	}
	hw = m.G5
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(hw))) = ed
	if ed != 0 {
		k = a9
		goto L
	}
	hx = m.G5
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
	k = a9
L:
	ee = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[153])))
	b1 = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[157])))
	hz = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, hy, b1, hz)
	a = m.M
	if aq == 0 {
		goto ba
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ef {
		o = aq
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = ef + 1
	o = aq
aq:
	hD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hE = m.G28
	if hD == hE {
		goto bb
	}
	em = -2147483645
	en = b + 176 | 4
	T = 0
	ar = o
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = T
	c = Fn8545(m, ar, en, em)
	a = m.M
	if T == 0 {
		goto M
	}
	eo = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eo {
		goto M
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ep
	if ep != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
M:
	eq = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eq {
		goto ar
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = er
	if er != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ar:
	es = 0
	if c != 0 {
		goto bd
	}
	b4 = 0
	bq = k
	br = b4
	bs = i
	bt = 582
	bu = es
	bv = b4
	bw = b4
	goto g
be:
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto bf
	}
	g5 = m.G15
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_GivenExceptionMatches(m, dr, g6)
	a = m.M
	if g7 == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	ds = Fn8562(m, bS)
	a = m.M
	if ds == 0 {
		goto I
	}
	n = ds
	goto J
N:
	j = *(*int32)(unsafe.Add(a, uint32(b)+160))
	dd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dd {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dd + 1
bg:
	de = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < de {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = de + 1
bh:
	df = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[153])))
	bS = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[154])))
	g0 = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, gZ, bS, g0)
	a = m.M
	if aj == 0 {
		goto be
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dg {
		n = aj
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dg + 1
	n = aj
	goto J
Q:
	bN = 0
	switch l2 + -1 {
	case 0:
		bO = bN
		bP = bN
		goto as
	case 1:
		c3 = bN
		goto at
	case 2:
		goto bi
	default:
		goto aL
	}
l:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aX == 0 {
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < c0 {
		goto c
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = c1
	if c1 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto c
R:
	bJ = 0
	gL = m.G1
	gM = Fn8685(m, l3, l1+l2<<2, b+176, bJ, b+160, l2, bF, gL+7822, bJ)
	a = m.M
	if gM < bJ {
		goto l
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cS != 0 {
		bK = cS
		goto bj
	}
	gN = m.G5
	cT = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < cT {
		goto bk
	}
	gO = m.G5
	*(*int32)(unsafe.Add(a, uint32(gO))) = cT + 1
bk:
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cU
	bK = cU
bj:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cV != 0 {
		bL = cV
		goto bl
	}
	gP = m.G11
	cW = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < cW {
		goto bm
	}
	gQ = m.G11
	*(*int32)(unsafe.Add(a, uint32(gQ))) = cW + 1
bm:
	cX = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cX
	bL = cX
bl:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cY != 0 {
		bM = cY
		goto bn
	}
	aV = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cZ {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cZ + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aV
	bM = aV
bn:
	if l2 != 0 {
		g = bK
		l = bM
		bR = bL
		goto N
	}
	gR = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if gR != 0 {
		g = bK
		l = bM
		bR = bL
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aW + 7822
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aW + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aW + 89434
	gS = m.G13
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, aW+88888, b+128)
	a = m.M
	goto l
S:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	cR = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cR {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cR + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bI
	goto R
T:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cQ {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cQ + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bH
	goto S
aK:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cP {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cP + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bG
	goto T
as:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	c5 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < c5 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = c5 + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bQ
	if bO != 0 {
		c8 = bO
		goto bt
	}
	gV = m.G5
	c6 = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < c6 {
		goto bu
	}
	gW = m.G5
	*(*int32)(unsafe.Add(a, uint32(gW))) = c6 + 1
bu:
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c7
	c8 = c7
bt:
	if bP != 0 {
		db = bP
		goto bv
	}
	gX = m.G11
	c9 = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < c9 {
		goto bw
	}
	gY = m.G11
	*(*int32)(unsafe.Add(a, uint32(gY))) = c9 + 1
bw:
	da = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = da
	db = da
bv:
	a0 = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dc {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dc + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a0
	g = c8
	l = a0
	bR = db
	goto N
at:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < c4 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = c4 + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aZ
	bO = aZ
	bP = c3
	goto as
bi:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < c2 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = c2 + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aY
	c3 = aY
	goto at
aM:
	dh = O + 5029
	goto aN
aO:
	di = 1
	goto aP
aQ:
	dj = O + 89434
	goto aR
a3:
	bT = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < dt {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = dt + 1
bA:
	du = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < du {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = du + 1
bB:
	dv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dv {
		goto au
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dw
	if dw != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
au:
	P = bU
	dx = b + 176
	ak = bT
	dy = 3
	goto a4
an:
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
	S = d3
	e = d5
	i = d6
	goto j
bC:
	dW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dW {
		goto av
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dX
	if dX != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
av:
	hl = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(hm)+112))
	Q = m.T0[a8].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if Q != 0 {
		goto bD
	}
	dY = 0
	co = hl + 18628
	cp = dY
	cq = dY
	goto D
aw:
	Z = j
	aa = d
	ab = g
	ac = 579
	ad = 0
	goto f
a6:
	h = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if h != 0 {
		goto bC
	}
	goto aw
al:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dS + 1
	am = dR
	an = bZ
	ao = dT
	goto am
bE:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dO = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dO {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = dO + 1
bF:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dP = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dP {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = dP + 1
bG:
	bY = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dQ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741824 <= dQ {
		am = a6
		an = bY
		ao = a7
		goto am
	}
	dR = a6
	dS = dQ
	bZ = bY
	dT = a7
	goto al
ak:
	if al < 4 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 3
	he = m.G1
	hf = m.G38
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = m.Env.PyErr_Format(m, hg, he+88972, b+80)
	a = m.M
	goto aw
a5:
	dK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dK == 3 {
		goto bE
	}
	al = dK
	goto ak
bH:
	bX = 0
	dL = 579
	if al < bX {
		Z = j
		aa = d
		ab = g
		ac = dL
		ad = bX
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	dM = m.G1
	if al == 1 {
		goto bI
	}
	dN = 18628
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dM + dN
	hi = m.G38
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = m.Env.PyErr_Format(m, hj, dM+37992, b+96)
	a = m.M
	Z = j
	aa = d
	ab = g
	ac = dL
	ad = bX
	goto f
bI:
	dN = 89434
	goto bJ
bD:
	hn = m.G1
	R = m.T0[a8].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if R == 0 {
		co = hn + 89434
		cp = 1
		cq = 0
		goto D
	}
	ho = m.G1
	ap = m.T0[a8].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if ap == 0 {
		co = ho + 18628
		cp = 2
		cq = R
		goto D
	}
	dZ = 0
	hp = m.T0[a8].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	hq = Fn8715(m, hp, 3)
	a = m.M
	if !(dZ <= hq) {
		d0 = 0
		cz = j
		cA = dZ
		cB = ap
		cC = g
		cD = 579
		cE = d0
		cF = h
		cG = d0
		cH = Q
		aJ = R
		goto C
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d1 {
		S = Q
		e = ap
		i = R
		goto j
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d2
	if d2 != 0 {
		S = Q
		e = ap
		i = R
		goto j
	}
	d3 = Q
	d4 = h
	d5 = ap
	d6 = R
	goto an
ba:
	eg = m.Env.PyErr_Occurred(m)
	a = m.M
	if eg == 0 {
		goto bK
	}
	hA = m.G15
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_GivenExceptionMatches(m, eg, hB)
	a = m.M
	if hC == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	eh = Fn8562(m, b1)
	a = m.M
	if eh == 0 {
		goto ad
	}
	o = eh
	goto aq
bb:
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ei {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = ei + 1
bL:
	ej = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ej {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = ej + 1
bM:
	ek = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ek {
		goto ax
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = el
	if el != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ax:
	em = 4
	en = b + 176
	T = b3
	ar = b2
	goto bc
bd:
	et = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hF = m.G21
	if et == hF {
		goto bN
	}
	hG = m.G20
	if et != hG {
		goto bO
	}
	eu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eu != 5 {
		as = eu
		goto ay
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ew {
		b5 = ev
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ew + 1
	hH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b5 = hH
bP:
	bb = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ex {
		b6 = b5
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = ex + 1
	hI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b6 = hI
bQ:
	bc = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ey {
		b7 = b6
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ey + 1
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b7 = hJ
bR:
	bd = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ez {
		eA = b7
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = ez + 1
	hK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eA = hK
bS:
	b8 = *(*int32)(unsafe.Add(a, uint32(eA)+16))
	eB = *(*int32)(unsafe.Add(a, uint32(b8)))
	if eB <= 1073741823 {
		eL = bb
		eM = eB
		eN = bd
		ca = b8
		eO = bc
		eP = ba
		goto az
	}
	at = bb
	au = bd
	av = b8
	aw = bc
	ax = ba
aA:
	eQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eQ {
		t = at
		u = au
		v = av
		p = aw
		w = ax
		goto k
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eR
	if eR == 0 {
		eX = c
		eY = at
		eZ = au
		e0 = av
		e1 = aw
		e2 = ax
		goto aB
	}
	t = at
	u = au
	v = av
	p = aw
	w = ax
k:
	e3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e3 {
		goto aC
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e4
	if e4 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aC:
	e5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e5 {
		goto aD
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e6
	if e6 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aD:
	h0 = m.G11
	if l == h0 {
		goto aE
	}
	h1 = m.G12
	if l == h1 {
		goto aE
	}
	h2 = m.G5
	if l != h2 {
		goto bT
	}
aE:
	h3 = m.G11
	e9 = base.B2i32(l == h3)
	goto af
aB:
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
	t = eY
	u = eZ
	v = e0
	p = e1
	w = e2
	goto k
bO:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f != 0 {
		goto bU
	}
	bp = 582
	goto h
az:
	*(*int32)(unsafe.Add(a, uint32(ca))) = eM + 1
	at = eL
	au = eN
	av = ca
	aw = eO
	ax = eP
	goto aA
bV:
	be = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eG = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eG {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = eG + 1
bW:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eH = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eH {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = eH + 1
bX:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eI = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eI {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = eI + 1
bY:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eJ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eJ {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = eJ + 1
bZ:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eK = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741824 <= eK {
		at = bf
		au = bh
		av = b9
		aw = bg
		ax = be
		goto aA
	}
	eL = bf
	eM = eK
	eN = bh
	ca = b9
	eO = bg
	eP = be
	goto az
ay:
	if as < 6 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 5
	hL = m.G1
	hM = m.G38
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_Format(m, hN, hL+88972, b+32)
	a = m.M
	bp = 582
	goto h
bN:
	eC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eC == 5 {
		goto bV
	}
	as = eC
	goto ay
b0:
	eD = 582
	if as < 0 {
		bp = eD
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	eE = m.G1
	if as == 1 {
		goto b1
	}
	eF = 18628
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eE + eF
	hP = m.G38
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = m.Env.PyErr_Format(m, hQ, eE+37992, b+48)
	a = m.M
	bp = eD
	goto h
b1:
	eF = 89434
	goto b2
bU:
	eS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eS {
		goto aF
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eT
	if eT != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aF:
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(hT)+112))
	V = m.T0[U].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if V == 0 {
		bi = 0
		aD = bi
		aE = bi
		aF = hS + 18628
		aG = bi
		aH = bi
		goto b
	}
	hU = m.G1
	cb = 0
	s = m.T0[U].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if s == 0 {
		eU = 0
		aD = cb
		aE = eU
		aF = hU + 89434
		aG = 1
		aH = eU
		goto b
	}
	hV = m.G1
	C = m.T0[U].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if C == 0 {
		aD = cb
		aE = s
		aF = hV + 18628
		aG = 2
		aH = 0
		goto b
	}
	hW = m.G1
	W = m.T0[U].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if W == 0 {
		aD = cb
		aE = s
		aF = hW + 18628
		aG = 3
		aH = C
		goto b
	}
	hX = m.G1
	ay = m.T0[U].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if ay == 0 {
		aD = W
		aE = s
		aF = hX + 18628
		aG = 4
		aH = C
		goto b
	}
	hY = m.T0[U].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	hZ = Fn8715(m, hY, 5)
	a = m.M
	if !(0 <= hZ) {
		cz = k
		cA = f
		cB = s
		cC = i
		cD = 582
		cE = e
		cF = W
		cG = ay
		cH = C
		aJ = V
		goto C
	}
	eV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eV {
		t = s
		u = W
		v = ay
		p = C
		w = V
		goto k
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eW
	if eW != 0 {
		t = s
		u = W
		v = ay
		p = C
		w = V
		goto k
	}
	eX = f
	eY = s
	eZ = W
	e0 = ay
	e1 = C
	e2 = V
	goto aB
bT:
	e7 = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= e7 {
		e9 = e7
		goto af
	}
	fR = p
	fS = t
	fT = w
	fU = 583
	fV = u
	fW = v
	goto ac
aG:
	cl = 588
	cm = es
	goto ai
aZ:
	fo = m.Env.PyErr_Occurred(m)
	a = m.M
	if fo == 0 {
		goto b3
	}
	iz = m.G15
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = m.Env.PyErr_GivenExceptionMatches(m, fo, iA)
	a = m.M
	if iB == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	fp = Fn8562(m, cg)
	a = m.M
	if fp == 0 {
		goto aG
	}
	q = fp
	goto ag
a0:
	ch = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(q)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < fq {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = fq + 1
b4:
	fr = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < fr {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = fr + 1
b5:
	fs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fs {
		goto aH
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ft
	if ft != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aH:
	fu = 6
	fv = b + 176
	aA = ch
	X = ci
	goto a1
a2:
	fA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fA {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fA + 1
b6:
	iE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iF = m.G28
	if iE == iF {
		goto b7
	}
	bn = -2147483647
	G = e
	bo = b + 180
	B = 0
O:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = B
	r = Fn8545(m, G, bo, bn)
	a = m.M
	if B == 0 {
		goto P
	}
	fF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fF {
		goto P
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fG
	if fG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
P:
	fH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fH {
		goto aI
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fI
	if fI != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aI:
	if r != 0 {
		goto b8
	}
	cl = 589
	cm = Y
	goto ai
b7:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fB {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = fB + 1
b9:
	fC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fC {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = fC + 1
ca:
	cj = 2
	ck = b + 176
	fD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fD {
		bn = cj
		G = aB
		bo = ck
		B = aC
		goto O
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fE
	if fE != 0 {
		bn = cj
		G = aB
		bo = ck
		B = aC
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	bn = cj
	G = aB
	bo = ck
	B = aC
	goto O
b8:
	fJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fJ {
		goto aJ
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fK
	if fK != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aJ:
	iG = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[158])))
	iH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(iH)+76))
	if fM == 0 {
		goto cb
	}
	iI = m.T0[fM].(func(*base.Module, int32, int32, int32) int32)(m, r, fL, l)
	a = m.M
	fN = iI
cc:
	if 0 <= fN {
		goto cd
	}
	bq = p
	br = x
	bs = A
	bt = 590
	bu = r
	bv = y
	bw = z
	goto g
cb:
	iJ = m.Env.PyObject_SetAttr(m, r, fL, l)
	a = m.M
	fN = iJ
	goto cc
cd:
	fO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fO {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = fO + 1
ce:
	cI = p
	cJ = r
	af = x
	cK = A
	ag = r
	aT = e
	ah = y
	ai = z
	goto t
aS:
	gb = *(*int32)(unsafe.Add(a, uint32(aM)))
	if !(gb <= 1073741823) {
		H = aL
		I = aO
		ae = aP
		J = aQ
		goto a
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gc
	if gc != 0 {
		H = aL
		I = aO
		ae = aP
		J = aQ
		goto a
	}
	gf = aL
	gg = aM
	gh = aO
	gi = aP
	gj = aQ
	goto X
}
func Fn8840(m *base.Module) int32 {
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
	bB = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[161])))
	bE = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[162])))
	bF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[163])))
	at = Fn8864(m, b+252, b+256, bD, bE, bF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[164]))) = at
	if at == 0 {
		goto a
	}
	H = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[161])))
	bJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[162])))
	bK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[166])))
	au = Fn8864(m, b+248, b+256, bI, bJ, bK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[167]))) = au
	if au == 0 {
		goto a
	}
	I = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[161])))
	bO = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[162])))
	bP = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[169])))
	av = Fn8864(m, b+244, b+256, bN, bO, bP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[170]))) = av
	if av == 0 {
		goto a
	}
	J = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[161])))
	bT = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[173])))
	bU = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[174])))
	aw = Fn8864(m, b+240, b+256, bS, bT, bU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[175]))) = aw
	if aw == 0 {
		goto a
	}
	K = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[161])))
	bY = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[173])))
	bZ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[177])))
	ax = Fn8864(m, b+236, b+256, bX, bY, bZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[178]))) = ax
	if ax == 0 {
		goto a
	}
	L = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[161])))
	b3 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[173])))
	b4 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[180])))
	ay = Fn8864(m, b+232, b+256, b2, b3, b4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[181]))) = ay
	if ay == 0 {
		goto a
	}
	N = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[161])))
	b8 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[173])))
	b9 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[183])))
	az = Fn8864(m, b+228, b+256, b7, b8, b9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[184]))) = az
	if az == 0 {
		goto a
	}
	O = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[161])))
	cd = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[173])))
	ce = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[186])))
	aA = Fn8864(m, b+224, b+256, cc, cd, ce, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[187]))) = aA
	if aA == 0 {
		goto a
	}
	P = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[161])))
	ci = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[173])))
	cj = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[189])))
	aB = Fn8864(m, b+220, b+256, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[190]))) = aB
	if aB == 0 {
		goto a
	}
	d = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cu
	ih = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = ih
	cv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[161])))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[206])))
	cA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[207])))
	aC = Fn8864(m, b+216, b+256, cy, cz, cA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[208]))) = aC
	if aC == 0 {
		goto a
	}
	r = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[161])))
	cG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[212])))
	cH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[213])))
	aD = Fn8864(m, b+212, b+256, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[214]))) = aD
	if aD == 0 {
		goto a
	}
	w = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[161])))
	cM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[217])))
	cN = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[218])))
	aE = Fn8864(m, b+208, b+256, cL, cM, cN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[219]))) = aE
	if aE == 0 {
		goto a
	}
	x = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[161])))
	cS = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[222])))
	cT = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[223])))
	aF = Fn8864(m, b+204, b+256, cR, cS, cT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[224]))) = aF
	if aF == 0 {
		goto a
	}
	y = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[161])))
	cY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[227])))
	cZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[228])))
	aG = Fn8864(m, b+200, b+256, cX, cY, cZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[229]))) = aG
	if aG == 0 {
		goto a
	}
	z = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[161])))
	c4 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[231])))
	c5 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[232])))
	aH = Fn8864(m, b+196, b+256, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[233]))) = aH
	if aH == 0 {
		goto a
	}
	A = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[161])))
	da = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[235])))
	db = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[232])))
	aI = Fn8864(m, b+192, b+256, c9, da, db, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[236]))) = aI
	if aI == 0 {
		goto a
	}
	B = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = de
	df = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[161])))
	dg = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[238])))
	dh = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[228])))
	aJ = Fn8864(m, b+188, b+256, df, dg, dh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[239]))) = aJ
	if aJ == 0 {
		goto a
	}
	C = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[161])))
	dm = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[241])))
	dn = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[228])))
	aK = Fn8864(m, b+184, b+256, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[242]))) = aK
	if aK == 0 {
		goto a
	}
	Q = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[161])))
	dr = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[244])))
	ds = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[245])))
	aL = Fn8864(m, b+180, b+256, dq, dr, ds, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[246]))) = aL
	if aL == 0 {
		goto a
	}
	R = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[161])))
	dw = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[248])))
	dx = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[249])))
	aM = Fn8864(m, b+176, b+256, dv, dw, dx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[250]))) = aM
	if aM == 0 {
		goto a
	}
	S = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[161])))
	dB = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[252])))
	dC = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[253])))
	aN = Fn8864(m, b+172, b+256, dA, dB, dC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[254]))) = aN
	if aN == 0 {
		goto a
	}
	s = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[161])))
	dI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[257])))
	dJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[258])))
	aO = Fn8864(m, b+168, b+256, dH, dI, dJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[259]))) = aO
	if aO == 0 {
		goto a
	}
	D = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[161])))
	dO = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[262])))
	dP = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[263])))
	aP = Fn8864(m, b+164, b+256, dN, dO, dP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[264]))) = aP
	if aP == 0 {
		goto a
	}
	T = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[161])))
	dT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[193])))
	dU = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[266])))
	aQ = Fn8864(m, b+160, b+256, dS, dT, dU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[267]))) = aQ
	if aQ == 0 {
		goto a
	}
	E = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[161])))
	dZ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[194])))
	d0 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[269])))
	aR = Fn8864(m, b+156, b+256, dY, dZ, d0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[270]))) = aR
	if aR == 0 {
		goto a
	}
	U = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[161])))
	d4 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[195])))
	d5 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[272])))
	aS = Fn8864(m, b+152, b+256, d3, d4, d5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[273]))) = aS
	if aS == 0 {
		goto a
	}
	V = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[161])))
	d9 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[199])))
	ea = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[275])))
	aT = Fn8864(m, b+148, b+256, d8, d9, ea, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[276]))) = aT
	if aT == 0 {
		goto a
	}
	W = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[161])))
	ee = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[200])))
	ef = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[278])))
	aU = Fn8864(m, b+144, b+256, ed, ee, ef, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[279]))) = aU
	if aU == 0 {
		goto a
	}
	X = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[161])))
	ej = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[201])))
	ek = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[278])))
	aV = Fn8864(m, b+140, b+256, ei, ej, ek, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[281]))) = aV
	if aV == 0 {
		goto a
	}
	Y = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = el
	em = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = em
	en = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[161])))
	eo = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[202])))
	ep = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[278])))
	aW = Fn8864(m, b+136, b+256, en, eo, ep, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[283]))) = aW
	if aW == 0 {
		goto a
	}
	Z = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = er
	es = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[161])))
	et = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[285])))
	eu = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[278])))
	aX = Fn8864(m, b+132, b+256, es, et, eu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[286]))) = aX
	if aX == 0 {
		goto a
	}
	t = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[161])))
	eA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[290])))
	eB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[291])))
	aY = Fn8864(m, b+128, b+256, ez, eA, eB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[292]))) = aY
	if aY == 0 {
		goto a
	}
	aa = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[161])))
	eF = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[204])))
	eG = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[294])))
	aZ = Fn8864(m, b+124, b+256, eE, eF, eG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[295]))) = aZ
	if aZ == 0 {
		goto a
	}
	ab = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[161])))
	eK = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[203])))
	eL = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[297])))
	a0 = Fn8864(m, b+120, b+256, eJ, eK, eL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[298]))) = a0
	if a0 == 0 {
		goto a
	}
	ac = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[161])))
	eP = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[192])))
	eQ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[300])))
	a1 = Fn8864(m, b+116, b+256, eO, eP, eQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[301]))) = a1
	if a1 == 0 {
		goto a
	}
	ad = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[161])))
	eU = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[303])))
	eV = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[304])))
	a2 = Fn8864(m, b+112, b+256, eT, eU, eV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[305]))) = a2
	if a2 == 0 {
		goto a
	}
	ae = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[161])))
	eZ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[307])))
	e0 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[308])))
	a3 = Fn8864(m, b+108, b+256, eY, eZ, e0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[309]))) = a3
	if a3 == 0 {
		goto a
	}
	af = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[161])))
	e4 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[197])))
	e5 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[311])))
	a4 = Fn8864(m, b+104, b+256, e3, e4, e5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[312]))) = a4
	if a4 == 0 {
		goto a
	}
	f = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fg
	ii = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[324])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_rotl(ii, int64(32))
	fh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[161])))
	fi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[325])))
	fj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[326])))
	a5 = Fn8864(m, b+100, b+256, fh, fi, fj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[327]))) = a5
	if a5 == 0 {
		goto a
	}
	ag = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[161])))
	fn = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[330])))
	fo = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[331])))
	a6 = Fn8864(m, b+96, b+256, fm, fn, fo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[332]))) = a6
	if a6 == 0 {
		goto a
	}
	g = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[161])))
	fC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[341])))
	fD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[342])))
	a7 = Fn8864(m, b+92, b+256, fB, fC, fD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[343]))) = a7
	if a7 == 0 {
		goto a
	}
	p = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fG
	ap = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ap
	fH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[161])))
	fJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[347])))
	fK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[348])))
	a8 = Fn8864(m, b+88, b+256, fI, fJ, fK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[349]))) = a8
	if a8 == 0 {
		goto a
	}
	h = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[161])))
	fY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[353])))
	fZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[354])))
	a9 = Fn8864(m, b+84, b+256, fX, fY, fZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[355]))) = a9
	if a9 == 0 {
		goto a
	}
	u = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[161])))
	f5 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[357])))
	f6 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[358])))
	ba = Fn8864(m, b+80, b+256, f4, f5, f6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[359]))) = ba
	if ba == 0 {
		goto a
	}
	ah = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[161])))
	ga = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[361])))
	gb = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[362])))
	bb = Fn8864(m, b+76, b+256, f9, ga, gb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[363]))) = bb
	if bb == 0 {
		goto a
	}
	q = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[161])))
	gi = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[367])))
	gj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[368])))
	bc = Fn8864(m, b+72, b+256, gh, gi, gj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[369]))) = bc
	if bc == 0 {
		goto a
	}
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bd
	am = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[161])))
	gm = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[371])))
	gn = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[372])))
	be = Fn8864(m, b+68, b+256, gl, gm, gn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[373]))) = be
	if be == bd {
		goto a
	}
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bf
	an = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[161])))
	gr = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[375])))
	gs = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[376])))
	bg = Fn8864(m, b+64, b+256, gq, gr, gs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[377]))) = bg
	if bg == bf {
		goto a
	}
	F = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[161])))
	gx = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[381])))
	gy = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[382])))
	bh = Fn8864(m, b+60, b+256, gw, gx, gy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[383]))) = bh
	if bh == 0 {
		goto a
	}
	ai = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[161])))
	gC = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[386])))
	gD = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[387])))
	bi = Fn8864(m, b+56, b+256, gB, gC, gD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[388]))) = bi
	if bi == 0 {
		goto a
	}
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bj
	ao = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[161])))
	gG = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[390])))
	gH = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[391])))
	bk = Fn8864(m, b+52, b+256, gF, gG, gH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[392]))) = bk
	if bk == bj {
		goto a
	}
	aj = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[161])))
	gL = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[395])))
	gM = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[396])))
	bl = Fn8864(m, b+48, b+256, gK, gL, gM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[397]))) = bl
	if bl == 0 {
		goto a
	}
	e = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gY
	ij = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = base.I64_rotl(ij, int64(32))
	gZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[161])))
	g0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[403])))
	g1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[404])))
	bm = Fn8864(m, b+44, b+256, gZ, g0, g1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[405]))) = bm
	if bm == 0 {
		goto a
	}
	l = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[161])))
	g9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[411])))
	ha = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[412])))
	bn = Fn8864(m, b+40, b+256, g8, g9, ha, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[413]))) = bn
	if bn == 0 {
		goto a
	}
	ak = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[161])))
	he = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[416])))
	hf = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[417])))
	bo = Fn8864(m, b+36, b+256, hd, he, hf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[418]))) = bo
	if bo == 0 {
		goto a
	}
	n = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[161])))
	hn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[421])))
	ho = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[422])))
	bp = Fn8864(m, b+32, b+256, hm, hn, ho, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[423]))) = bp
	if bp == 0 {
		goto a
	}
	i = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[161])))
	hB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[428])))
	hC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[429])))
	bq = Fn8864(m, b+28, b+256, hA, hB, hC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[430]))) = bq
	if bq == 0 {
		goto a
	}
	v = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[161])))
	hI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[435])))
	hJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[436])))
	br = Fn8864(m, b+24, b+256, hH, hI, hJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[437]))) = br
	if br == 0 {
		goto a
	}
	j = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hP
	ik = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[441])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ik
	hQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[161])))
	hU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[445])))
	hV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[446])))
	bs = Fn8864(m, b+20, b+256, hT, hU, hV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[447]))) = bs
	if bs == 0 {
		goto a
	}
	o = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[161])))
	h3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[453])))
	h4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[454])))
	bt = Fn8864(m, b+16, b+256, h2, h3, h4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[455]))) = bt
	if bt == 0 {
		goto a
	}
	k = m.G1
	il = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[456])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = il
	h5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[457])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[460])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ia
	im = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = base.I64_rotl(im, int64(32))
	ib = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[462])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[161])))
	ie = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[463])))
	ig = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[464])))
	bu = Fn8864(m, b+12, b+256, id, ie, ig, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[465]))) = bu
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
