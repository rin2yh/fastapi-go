//go:build !arm64 && !amd64

package p70

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p69"
	"unsafe"
)

func Fn1358(m *base.Module, l0 int32) int32 {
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
	bF = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[0])))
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
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[0]))) = l0
	aA = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[1]))) = aA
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
	bK = m.Env.PyImport_AddModuleRef(m, bJ+19590)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[2]))) = bK
	if bK == 0 {
		O = aB
		goto f
	}
	bL = m.G1
	bM = m.Env.PyImport_AddModuleRef(m, bL+63221)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[3]))) = bM
	if bM == 0 {
		O = aB
		goto f
	}
	bN = 0
	aX = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[0])))
	e4 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[2])))
	e5 = m.Env.PyObject_SetAttrString(m, e3, aX+95542, e4)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aZ + 21874
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aZ + 54148
	bP = b + 48
	e7 = m.Env.PyOS_snprintf(m, bP, int32(200), aZ+72410, b+bO)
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
	*(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[4]))) = bR
	if bR == a1 {
		O = a1
		goto f
	}
	a2 = 0
	bS = m.G1
	bT = m.Env.PyBytes_FromStringAndSize(m, bS+124857, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[5]))) = bT
	if bT == a2 {
		O = a2
		goto f
	}
	a3 = 0
	bU = m.G1
	bV = m.Env.PyUnicode_FromStringAndSize(m, bU+124857, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[6]))) = bV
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
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(bW+186864+aC))))
	bX = fa & 31
	bY = 0
	aD = m.Env.PyUnicode_DecodeUTF8(m, bW+186960+a5, bX, bY)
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
	*(*int32)(unsafe.Add(a, uint32(fc+957284+aC+24))) = aE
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
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[7])))
	ff = m.Env.PyObject_Hash(m, fe)
	a = m.M
	if ff == -1 {
		d = e
		c = f
		goto a
	}
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[8])))
	fi = m.Env.PyObject_Hash(m, fh)
	a = m.M
	if fi == -1 {
		d = e
		c = f
		goto a
	}
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[9])))
	fl = m.Env.PyObject_Hash(m, fk)
	a = m.M
	if fl == -1 {
		d = e
		c = f
		goto a
	}
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[10])))
	fo = m.Env.PyObject_Hash(m, fn)
	a = m.M
	if fo == -1 {
		d = e
		c = f
		goto a
	}
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[11])))
	fr = m.Env.PyObject_Hash(m, fq)
	a = m.M
	if fr == -1 {
		d = e
		c = f
		goto a
	}
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[12])))
	fu = m.Env.PyObject_Hash(m, ft)
	a = m.M
	if fu == -1 {
		d = e
		c = f
		goto a
	}
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[13])))
	fx = m.Env.PyObject_Hash(m, fw)
	a = m.M
	if fx == -1 {
		d = e
		c = f
		goto a
	}
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[14])))
	fA = m.Env.PyObject_Hash(m, fz)
	a = m.M
	if fA == -1 {
		d = e
		c = f
		goto a
	}
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[15])))
	fD = m.Env.PyObject_Hash(m, fC)
	a = m.M
	if fD == -1 {
		d = e
		c = f
		goto a
	}
	fE = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[16])))
	fG = m.Env.PyObject_Hash(m, fF)
	a = m.M
	if fG == -1 {
		d = e
		c = f
		goto a
	}
	fH = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[17])))
	fJ = m.Env.PyObject_Hash(m, fI)
	a = m.M
	if fJ == -1 {
		d = e
		c = f
		goto a
	}
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[18])))
	fM = m.Env.PyObject_Hash(m, fL)
	a = m.M
	if fM == -1 {
		d = e
		c = f
		goto a
	}
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[19])))
	fP = m.Env.PyObject_Hash(m, fO)
	a = m.M
	if fP == -1 {
		d = e
		c = f
		goto a
	}
	fQ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[20])))
	fS = m.Env.PyObject_Hash(m, fR)
	a = m.M
	if fS == -1 {
		d = e
		c = f
		goto a
	}
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[21])))
	fV = m.Env.PyObject_Hash(m, fU)
	a = m.M
	if fV == -1 {
		d = e
		c = f
		goto a
	}
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[22])))
	fY = m.Env.PyObject_Hash(m, fX)
	a = m.M
	if fY == -1 {
		d = e
		c = f
		goto a
	}
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[23])))
	f1 = m.Env.PyObject_Hash(m, f0)
	a = m.M
	if f1 == -1 {
		d = e
		c = f
		goto a
	}
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[24])))
	f4 = m.Env.PyObject_Hash(m, f3)
	a = m.M
	if f4 == -1 {
		d = e
		c = f
		goto a
	}
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[25])))
	f7 = m.Env.PyObject_Hash(m, f6)
	a = m.M
	if f7 == -1 {
		d = e
		c = f
		goto a
	}
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[26])))
	ga = m.Env.PyObject_Hash(m, f9)
	a = m.M
	if ga == -1 {
		d = e
		c = f
		goto a
	}
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[27])))
	gd = m.Env.PyObject_Hash(m, gc)
	a = m.M
	if gd == -1 {
		d = e
		c = f
		goto a
	}
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[28])))
	if gf == 0 {
		goto at
	}
	a7 = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[0])))
	gh = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[18])))
	gi = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[16])))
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
	gl = m.Env.PyDict_GetItemString(m, a8, gk+21874)
	a = m.M
	if gl != 0 {
		goto au
	}
	b0 = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[0])))
	gn = m.Env.PyDict_SetItemString(m, a8, b0+21874, gm)
	a = m.M
	if gn < 0 {
		goto n
	}
au:
	u = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b9
	gp = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[1])))
	ca = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[25])))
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
	hY = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hY
	gr = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gs
	hZ = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h0
	gt = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[26])))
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
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[7])))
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
	Fn1357(m, bg)
	a = m.M
	Fn1357(m, bf)
	a = m.M
	Fn1357(m, bh)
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
	gG = m.Env.PyErr_Format(m, gF, gD+109639, b)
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
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[0])))
	if hs == 0 {
		goto bf
	}
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[1])))
	if d^1|base.B2i32(hu == 0) != 0 {
		goto h
	}
	hv = m.G1
	av = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[29])))
	if aw == 0 {
		goto k
	}
	hw = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[30])))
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
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[1])))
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
	aW = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[0])))
	if aW == 0 {
		goto i
	}
	hV = m.G1
	*(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[0]))) = 0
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
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[0])))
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
	m.Env.PyErr_SetString(m, e2, e0+119776)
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
	al = Fn1359(m, b+48)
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
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[9])))
	i = Fn1360(m, gM)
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
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[1])))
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
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[10])))
	l = Fn1360(m, gO)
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
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[11])))
	n = Fn1360(m, gQ)
	a = m.M
	if n == 0 {
		dK = l
		dL = 40
		dM = i
		dN = L
		goto bd
	}
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[12])))
	v = Fn1360(m, gS)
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
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[13])))
	y = Fn1360(m, gU)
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
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[14])))
	E = Fn1360(m, gW)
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
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[23])))
	N = Fn1360(m, gY)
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
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[24])))
	S = Fn1360(m, g0)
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
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[26])))
	ae = Fn1360(m, g2)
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
	g3 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[1])))
	g4 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[21])))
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
	h1 = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h4
	hk = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hk
	af = Fn1359(m, b+48)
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
	g6 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[1])))
	bk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[18])))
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
	hb = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[1])))
	bl = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[21])))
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
	dr = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[17])))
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
	g8 = m.G22
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = m.Env.PyErr_GivenExceptionMatches(m, dl, g9)
	a = m.M
	if ha == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bA:
	dm = Fn1361(m, bk)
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
	hd = m.G22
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
	dq = Fn1361(m, bl)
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
	hl = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[1])))
	hm = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[15])))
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
	ho = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[1])))
	hp = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[20])))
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
	bt = m.Env.PyCode_NewEmpty(m, eg+3878, eg+21869, c)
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
	m.Env.PyErr_SetString(m, hB, hz+21869)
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
	X = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[29])))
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
	*(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[29]))) = aS
	*(*int64)(unsafe.Add(a, uint32(ew)+uint32(_consts[30]))) = 274877906945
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
	ep = m.Env.PyCode_NewEmpty(m, eo+3878, eo+21869, c)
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
	P = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[30])))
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
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[31])))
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
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[31]))) = eE
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[29]))) = bA
	hN = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[30])))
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
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[30])))
	eM = hP
bM:
	hQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[30]))) = eM + 1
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
func Fn3578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fw, b, b5, fx, az, b6, a6, b7, a7, b8, a8, fy, fz, a9, b9, ba int32
	var ca, aA, fA, fB, fC, bb, fD, fE, cb, bc, bd, cc, fF, cd, ce, be int32
	var P, Q, fG, fH, fI, fJ, cf, cg, aB, c, bf, ch, fK, ci, cj, Y int32
	var fL, fM, ck, fN, cl, fO, cm, cn, co, d, cp, bg, cq, bh, fP, fQ int32
	var H, cr, cs, ct, cu, Z, cv, fR, fS, j, cw, cx, cy, cz, fT, fU int32
	var cA, cB, cC, cD, fV, aC, bi, cE, i, fW, fX, cF, bj, fY, fZ, bk int32
	var f0, cG, f1, f2, f3, f4, cH, f5, cI, t, cJ, cK, cL, aD, cM, f6 int32
	var cN, cO, I, f7, f8, cP, cQ, cR, cS, J, cT, cU, cV, cW, g, f9 int32
	var aE, cX, ga, bl, cY, gb, cZ, c0, u, gc, gd, ge, gf, gg, aF, c1 int32
	var c2, gh, aa, bm, c3, bn, c4, c5, c6, c7, ab, c8, bo, bp, bq, gi int32
	var gj, br, c9, gk, gl, ac, gm, gn, ad, da, aG, q, db, dc, K, dd int32
	var de, df, dg, dh, R, di, dj, dk, bs, aH, gp, gq, ae, bt, dl, dm int32
	var gr, gs, dn, L, do, dp, dq, dr, e, ds, gt, gu, dt, gv, du, dv int32
	var gw, gx, gy, gz, dw, dx, gA, gB, dy, gC, dz, gD, dA, gE, gF, dB int32
	var gG, gH, dC, gI, dD, dE, dF, gJ, dG, dH, gK, gL, dI, gM, dJ, dK int32
	var gN, gO, dL, dM, gP, dN, gQ, dO, gR, dP, gS, gT, gU, gV, gW, gX int32
	var gY, gZ, g0, g1, v, bu, af, dQ, dR, dS, dT, N, g2, dU, bv, g3 int32
	var dV, g4, g5, f, dW, g6, dX, bw, g7, dY, g8, g9, k, dZ, aI, ha int32
	var d0, bx, hb, d1, hc, hd, r, by, he, d2, bz, hf, d3, hg, hh, s int32
	var aJ, d4, h, d5, hi, hj, d6, bA, hk, d7, d8, hl, hm, hn, ho, hp int32
	var hq, hr, hs, d9, ea, ht, l, ag, ah, ai, aj, ak, eb, ec, ed, bB int32
	var hu, ee, al, hv, am, ef, eg, eh, ei, ej, ek, hw, hx, el, em, en int32
	var eo, ep, eq, er, es, et, eu, ev, hy, hz, hA, hB, hC, bC, n, o int32
	var ew, aK, aL, ex, ey, ez, eA, B, eB, eC, hD, an, hE, hF, hG, hH int32
	var hI, p, eD, eE, eF, eG, hJ, hK, eH, ao, bD, eI, eJ, eK, eL, eM int32
	var eN, hL, aM, bE, eO, S, T, U, V, bF, eP, eQ, eR, eS, eT, eU int32
	var eV, eW, bG, aN, bH, bI, bJ, bK, bL, bM, bN, bO, bP, eX, eY, ap int32
	var aq, ar, aO, eZ, e0, aP, bQ, bR, bS, bT, aQ, bU, bV, bW, bX, bY int32
	var bZ, e1, e2, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, e3, e4, as int32
	var at, au, C, av, D, E, F, G, e5, e6, e7, e8, e9, fa, fb, fc int32
	var fd, fe, ff, b0, b1, b2, w, x, y, z, fg, fh, O, A, W, fi int32
	var fj, a1, fk, fl, a2, fm, fn, aw, a3, hM, hN, hO, a4, fo, fp, a5 int32
	var fq, fr, fs, ax, ay int32
	var hP, b3, hQ, hR, ft, fu int64
	var X, fv, b4, hS, hT float64
	_, _, _, _, _, _ = fC, fL, f7, g0, hC, hO
	fw = m.G0
	b = fw - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	b5 = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fx
	hP = *(*int64)(unsafe.Add(a, uint32(b5)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hP
	if l3 == 0 {
		goto L
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto i
	}
	if az == 0 {
		goto L
	}
	b6 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aG
	case 1:
		goto M
	case 2:
		goto aH
	default:
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA + 102027
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA + 27538
	fA = m.G15
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_Format(m, fB, aA+124398, b+32)
	a = m.M
j:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a5 == 0 {
		goto t
	}
	fq = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fq {
		goto t
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fr
	if fr != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
t:
	fs = m.G1
	Fn3445(m, fs+101709, 66, fs+4445)
	a = m.M
	ax = 0
	ay = b
k:
	m.G0 = ay + 112
	return ax
i:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a4 == 0 {
		goto j
	}
	fo = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fo {
		goto j
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fp
	if fp != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	a3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3 + 102027
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3 + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a3 + 27538
	hM = m.G15
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_Format(m, hN, a3+124398, b+64)
	a = m.M
	goto i
aJ:
	aw = P + 2
	goto f
aK:
	aw = P + 3
	goto f
l:
	cg = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[34])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[35])))
	if ch < 1 {
		goto N
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	if fK != 12 {
		goto N
	}
	ci = m.G1
	cj = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[35]))) = cj
	Y = *(*int32)(unsafe.Add(a, uint32(ci+972676+cj<<2)+3572))
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(Y))) = 0
	fL = m.Env.PyObject_Init(m, Y, aB)
	a = m.M
	m.Env.PyObject_GC_Track(m, Y)
	a = m.M
	d = Y
aL:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bf
	cp = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cp {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cp + 1
aM:
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		bh = bg
		goto aN
	}
	cq = bg + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cq
	bh = cq
aN:
	fP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fQ = m.G53
	if fP != fQ {
		goto aO
	}
	if 1073741823 < bh {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bh + 1
aP:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cr {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cr + 1
aQ:
	cs = m.Env.PyObject_Size(m, H)
	a = m.M
	if cs != -1 {
		goto aR
	}
	eZ = H
	e0 = 0
aS:
	aP = 0
	bQ = c
	bR = eZ
	bS = b
	bT = d
	aQ = c
	bU = aP
	bV = 68
	bW = e0
	bX = aP
	bY = aP
	bZ = aP
aT:
	e1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < e1 {
		goto O
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e2
	if e2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
O:
	if bR == 0 {
		as = bQ
		at = bS
		au = bT
		C = bU
		av = bV
		D = bW
		E = bX
		F = bY
		G = bZ
		goto m
	}
	aR = bQ
	aS = bR
	aT = bS
	aU = bT
	aV = bU
	aW = bV
	aX = bW
	aY = bX
	aZ = bY
	a0 = bZ
aU:
	e3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < e3 {
		as = aR
		at = aT
		au = aU
		C = aV
		av = aW
		D = aX
		E = aY
		F = aZ
		G = a0
		goto m
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = e4
	if e4 != 0 {
		as = aR
		at = aT
		au = aU
		C = aV
		av = aW
		D = aX
		E = aY
		F = aZ
		G = a0
		goto m
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	as = aR
	at = aT
	au = aU
	C = aV
	av = aW
	D = aX
	E = aY
	F = aZ
	G = a0
m:
	if F == 0 {
		goto u
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e5 {
		goto u
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e6
	if e6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
u:
	if G == 0 {
		goto v
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e7 {
		goto v
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e8
	if e8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	if E == 0 {
		goto w
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < e9 {
		goto w
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fa
	if fa != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
w:
	if C == 0 {
		goto x
	}
	fb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fb {
		goto x
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fc
	if fc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	if D == 0 {
		goto y
	}
	fd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fd {
		goto y
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fe
	if fe != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	ff = m.G1
	Fn3445(m, ff+101709, av, ff+4445)
	a = m.M
	b0 = as
	b1 = at
	b2 = au
P:
	w = b0
	x = 0
	y = b1
	z = b2
d:
	fg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fg {
		O = x
		A = y
		W = z
		goto z
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fh
	if fh != 0 {
		O = x
		A = y
		W = z
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	O = x
	A = y
	W = z
z:
	fi = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fi {
		goto Q
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fj
	if fj != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Q:
	a1 = *(*int32)(unsafe.Add(a, uint32(A)+88))
	if a1 == 0 {
		goto A
	}
	fk = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fk {
		goto A
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fl
	if fl != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
A:
	a2 = *(*int32)(unsafe.Add(a, uint32(A)+92))
	if a2 == 0 {
		ax = O
		ay = A
		goto k
	}
	fm = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fm {
		ax = O
		ay = A
		goto k
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fn
	if fn != 0 {
		ax = O
		ay = A
		goto k
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	ax = O
	ay = A
	goto k
R:
	cb = (2 - l2) & 3
	if cb == 0 {
		be = l2
		goto aV
	}
	bc = l2
	bd = b + 88 + l2<<2
	cc = cb
aW:
	fF = *(*int32)(unsafe.Add(a, uint32(bd)))
	if fF == 0 {
		aw = bc
		goto f
	}
	cd = bc + 1
	ce = cc + -1
	if ce != 0 {
		bc = cd
		bd = bd + 4
		cc = ce
		goto aW
	}
	be = cd
aV:
	if uint32(l2+1) < 3 {
		goto l
	}
	P = be
	Q = b + 88 + be<<2
aX:
	fG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if fG == 0 {
		aw = P
		goto f
	}
	fH = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if fH != 0 {
		goto aY
	}
	aw = P + 1
	goto f
aG:
	bb = 0
	fD = m.G1
	fE = Fn3571(m, l3, b6, b+96, bb, b+88, l2, az, fD+102027, bb)
	a = m.M
	if fE < bb {
		goto i
	}
	goto R
L:
	if l2 != 2 {
		goto aI
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b9 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < b9 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = b9 + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ca {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ca + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ba
	goto l
M:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < b8 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = b8 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a7
	a8 = 0
	fy = m.G1
	fz = Fn3571(m, l3, b6, b+96, a8, b+88, l2, az, fy+102027, a8)
	a = m.M
	if fz < a8 {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto R
aH:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < b7 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = b7 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a6
	goto M
aY:
	fI = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if fI == 0 {
		goto aJ
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	if fJ == 0 {
		goto aK
	}
	cf = P + 4
	if cf != 2 {
		P = cf
		Q = Q + 16
		goto aX
	}
	goto l
N:
	fM = *(*int32)(unsafe.Add(a, uint32(aB)+152))
	ck = m.T0[fM].(func(*base.Module, int32, int32) int32)(m, aB, 0)
	a = m.M
	if ck != 0 {
		d = ck
		goto aL
	}
	fN = m.G5
	cl = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < cl {
		goto a3
	}
	fO = m.G5
	*(*int32)(unsafe.Add(a, uint32(fO))) = cl + 1
a3:
	cm = m.G1
	Fn3445(m, cm+101709, 66, cm+4445)
	a = m.M
	cn = 0
	co = m.G5
	if c != 0 {
		w = c
		x = cn
		y = b
		z = co
		goto d
	}
	O = cn
	A = b
	W = co
	goto z
g:
	aO = 0
	aR = c
	aS = ap
	aT = b
	aU = d
	aV = aq
	aW = ar
	aX = aO
	aY = aO
	aZ = aO
	a0 = aO
	goto aU
S:
	eX = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eX {
		goto T
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eY
	if eY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
T:
	if bJ == 0 {
		as = bG
		at = bH
		au = bI
		C = bK
		av = bL
		D = bM
		E = bN
		F = bO
		G = bP
		goto m
	}
	bQ = bG
	bR = 0
	bS = bH
	bT = bI
	aQ = bJ
	bU = bK
	bV = bL
	bW = bM
	bX = bN
	bY = bO
	bZ = bP
	goto aT
U:
	bG = eP
	aN = eQ
	bH = b
	bI = d
	bJ = eR
	bK = eS
	bL = eT
	bM = 0
	bN = eU
	bO = eV
	bP = eW
	goto S
e:
	bF = 0
	eP = c
	eQ = S
	eR = bF
	eS = T
	eT = U
	eU = V
	eV = bF
	eW = bF
	goto U
V:
	S = t
	T = eJ
	U = bD
	V = 0
	goto e
W:
	if 1073741823 < bE {
		w = c
		x = aM
		y = b
		z = d
		goto d
	}
	eO = bE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eO
	if eO != 0 {
		w = c
		x = aM
		y = b
		z = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	w = c
	x = aM
	y = b
	z = d
	goto d
a4:
	eN = m.Env.PySequence_Tuple(m, p)
	a = m.M
	if eN != 0 {
		goto a5
	}
	ap = p
	aq = 0
	ar = 68
	goto g
a6:
	eM = eH + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = eM
	aM = p
	bE = eM
	goto W
B:
	bD = 68
	eI = m.G1
	Fn3445(m, eI+35667, bD, eI+4445)
	a = m.M
	eJ = 0
	eK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eK {
		goto V
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eL
	if eL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	S = t
	T = eJ
	U = bD
	V = 0
	goto e
X:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = d
	eB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eB {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eB + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = t
	eC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eC {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = eC + 1
a8:
	hD = m.G2
	an = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[36])))
	hF = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[37])))
	hG = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[38])))
	hH = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[39])))
	hI = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[40])))
	p = Fn3583(m, hE, hD+1804, hF, B, hG, hH, hI)
	a = m.M
	if p == 0 {
		ao = B
		goto B
	}
	eD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eD {
		goto Y
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eE
	if eE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Y:
	eF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eF {
		goto Z
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eG
	if eG != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Z:
	hJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hK = m.G13
	if hJ != hK {
		goto a4
	}
	eH = *(*int32)(unsafe.Add(a, uint32(p)))
	if eH <= 1073741823 {
		goto a6
	}
	w = c
	x = p
	y = b
	z = d
	goto d
aa:
	S = ez
	T = 0
	U = eA
	V = 0
	goto e
ab:
	ez = ey
	eA = 70
	goto aa
C:
	if aK != 0 {
		ez = aK
		eA = aL
		goto aa
	}
	ex = m.G1
	Fn3445(m, ex+101709, aL, ex+4445)
	a = m.M
	b0 = c
	b1 = b
	b2 = d
	goto P
a:
	ew = m.G1
	Fn3445(m, ew+101709, o, ew+4445)
	a = m.M
	b0 = n
	b1 = b
	b2 = d
	goto P
aO:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cT {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cT + 1
a9:
	cU = m.Env.PyObject_Size(m, J)
	a = m.M
	if cU == -1 {
		ey = J
		goto ab
	}
	cV = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cV {
		goto ac
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cW
	if cW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ac:
	g = m.Env.PyLong_FromSsize_t(m, cU)
	a = m.M
	if g != 0 {
		goto ba
	}
	n = c
	o = 70
	goto a
aR:
	ct = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ct {
		goto ad
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cu
	if cu != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ad:
	Z = m.Env.PyLong_FromSsize_t(m, cs)
	a = m.M
	if Z == 0 {
		cv = 0
		eZ = cv
		e0 = cv
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	j = m.Env.PyObject_VectorcallMethod(m, fS, b+96, int32(-2147483646), int32(0))
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cw {
		goto ae
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cx
	if cx != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	cy = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cy {
		goto af
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cz
	if cz != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
af:
	if j == 0 {
		n = c
		o = 68
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fU = m.G13
	if fT != fU {
		goto bb
	}
	cA = *(*int32)(unsafe.Add(a, uint32(j)))
	if cA <= 1073741823 {
		goto bc
	}
	i = j
D:
	fW = m.G46
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(fX)+64))
	if cF == 0 {
		goto bd
	}
	bj = 68
	fY = m.G1
	fZ = m.Env.Py_EnterRecursiveCall(m, fY+12755)
	a = m.M
	if fZ == 0 {
		goto be
	}
	ap = i
	aq = 0
	ar = bj
	goto g
ag:
	if 1073741823 < bi {
		i = aC
		goto D
	}
	cE = bi + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cE
	if cE != 0 {
		i = aC
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	i = aC
	goto D
bb:
	cC = m.Env.PySequence_Tuple(m, j)
	a = m.M
	if cC != 0 {
		goto bf
	}
	cD = 0
	S = j
	T = cD
	U = 68
	V = cD
	goto e
bc:
	cB = cA + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cB
	aC = j
	bi = cB
	goto ag
bf:
	fV = *(*int32)(unsafe.Add(a, uint32(j)))
	aC = cC
	bi = fV
	goto ag
ah:
	cJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cJ {
		goto ai
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cK
	if cK != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ai:
	cL = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[42])))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[43])))
	if cM < 1 {
		goto aj
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	if f6 != 28 {
		goto aj
	}
	cN = m.G1
	cO = cM + -1
	*(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[43]))) = cO
	I = *(*int32)(unsafe.Add(a, uint32(cN+972676+cO<<2)+3608))
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = 0
	b3 = 0
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = b3
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = b3
	*(*int64)(unsafe.Add(a, uint32(I))) = b3
	f7 = m.Env.PyObject_Init(m, I, aD)
	a = m.M
	m.Env.PyObject_GC_Track(m, I)
	a = m.M
	B = I
	goto X
bd:
	cH = 0
	f5 = m.G46
	cI = m.Env.PyObject_Call(m, f5, i, cH)
	a = m.M
	if cI != 0 {
		t = cI
		goto ah
	}
	ap = i
	aq = cH
	ar = 68
	goto g
be:
	bk = 0
	f0 = m.G46
	cG = m.T0[cF].(func(*base.Module, int32, int32, int32) int32)(m, f0, i, bk)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cG != 0 {
		t = cG
		goto ah
	}
	f1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f1 != 0 {
		ap = i
		aq = bk
		ar = bj
		goto g
	}
	f2 = m.G1
	f3 = m.G20
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	m.Env.PyErr_SetString(m, f4, f2+51292)
	a = m.M
	ap = i
	aq = bk
	ar = bj
	goto g
aj:
	f8 = *(*int32)(unsafe.Add(a, uint32(aD)+152))
	cP = m.T0[f8].(func(*base.Module, int32, int32) int32)(m, aD, 0)
	a = m.M
	if cP != 0 {
		B = cP
		goto X
	}
	cQ = m.G5
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < cR {
		ao = cQ
		goto B
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = cR + 1
	ao = cS
	goto B
ba:
	f9 = m.G5
	if g == f9 {
		goto ak
	}
	aE = 1
	if c == g {
		q = aE
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ga = m.G10
	if cX != ga {
		goto bg
	}
	X = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(bl) {
		goto bh
	}
	cY = 1
	gb = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if base.F64_ge(X, base.F64_convert_i32_s(gb*(cY-bl&3))) != 0 {
		q = cY
		goto b
	}
E:
	q = 0
b:
	db = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < db {
		goto al
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dc
	if dc != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
al:
	if q != 0 {
		goto am
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dd {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = dd + 1
bi:
	de = m.Env.PyObject_Size(m, K)
	a = m.M
	if de == -1 {
		ey = K
		goto ab
	}
	df = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < df {
		goto an
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dg
	if dg != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
an:
	dh = 0
	R = m.Env.PyLong_FromSsize_t(m, dh-de)
	a = m.M
	if R != 0 {
		goto bj
	}
	n = c
	o = 70
	goto a
ao:
	aK = g
	aL = 70
	goto C
n:
	q = int32(uint32(aG^-1) >> 31)
	goto b
F:
	if ad != 0 {
		goto bk
	}
	q = 1
	goto b
bl:
	gm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ad = gm - gn
	goto F
o:
	if ac < 0 {
		goto ao
	}
	q = ac
	goto b
ak:
	gk = m.Env.PyObject_RichCompare(m, c, g, int32(5))
	a = m.M
	gl = Fn3579(m, gk)
	a = m.M
	ac = gl
	goto o
bg:
	gh = m.G26
	if cX != gh {
		goto ak
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aa != bm {
		goto bm
	}
	ab = int32(uint32(aa) >> 3)
bn:
	if ab == 0 {
		q = aE
		goto b
	}
	if ab == 1 {
		goto bl
	}
	c8 = ab<<2 + 8
	bo = ab
	bp = c + c8
	bq = g + c8
bo:
	gi = *(*int32)(unsafe.Add(a, uint32(bp)))
	gj = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = gi - gj
	if uint32(bo) < 2 {
		ad = br
		goto F
	}
	c9 = -4
	if br == 0 {
		bo = bo + -1
		bp = bp + c9
		bq = bq + c9
		goto bo
	}
	ad = br
	goto F
bh:
	if uint64(base.I64_reinterpret_f64(X)<<1) < 18437736874454810624 {
		goto bp
	}
	if base.F64_ge(X, float64(0)) == 0 {
		goto E
	}
	q = aE
	goto b
bp:
	cZ = bl & 3
	if base.F64_ge(X, float64(0)) == 0 {
		goto bq
	}
	c0 = 1
	if uint32(c0) < uint32(cZ) {
		q = c0
		goto b
	}
	if base.F64_lt(X, float64(1.073741824e+09)) != 0 {
		goto E
	}
br:
	u = m.Env.PyObject_RichCompare(m, c, g, int32(5))
	a = m.M
	if u == 0 {
		goto ao
	}
	gc = m.G18
	if u == gc {
		goto ap
	}
	gd = m.G17
	if u == gd {
		goto ap
	}
	ge = m.G5
	if u != ge {
		goto bs
	}
ap:
	gf = m.G18
	aF = base.B2i32(u == gf)
bt:
	c1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c1 {
		ac = aF
		goto o
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c2
	if c2 != 0 {
		ac = aF
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	ac = aF
	goto o
bq:
	if cZ == 0 {
		goto E
	}
	if base.F64_gt(X, float64(-1.073741824e+09)) != 0 {
		q = aE
		goto b
	}
	goto br
bs:
	gg = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	aF = gg
	goto bt
bm:
	c3 = 3
	bn = aa & c3
	c4 = bm & c3
	if !(uint32(bn) <= uint32(c4)) {
		aG = -1
		goto n
	}
	if !(uint32(c4) <= uint32(bn)) {
		aG = 1
		goto n
	}
	c5 = 3
	c6 = int32(uint32(aa) >> (uint(c5) % 32))
	c7 = (c6 - int32(uint32(bm)>>(uint(c5)%32))) * (1 - bn)
	if c7 != 0 {
		aG = c7
		goto n
	}
	ab = c6
	goto bn
bk:
	if aa&2 != 0 {
		goto bu
	}
	da = ad
bv:
	aG = da
	goto n
bu:
	da = 0 - ad
	goto bv
bw:
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[44])))
	dn = Fn3580(m, c, gs)
	a = m.M
	if 0 <= dn {
		goto bx
	}
	n = c
	o = 72
	goto a
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bs
	aH = 71
	gp = m.G21
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	ae = Fn3456(m, gq, b+100, -2147483647, bs)
	a = m.M
	if ae == bs {
		n = c
		o = aH
		goto a
	}
	bt = 0
	Fn3493(m, ae, bt, bt, bt)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dl {
		n = c
		o = aH
		goto a
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dm
	if dm != 0 {
		n = c
		o = aH
		goto a
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	n = c
	o = aH
	goto a
bj:
	di = Fn3580(m, c, R)
	a = m.M
	if !(0 <= di) {
		S = R
		T = dh
		U = 70
		V = 0
		goto e
	}
	dj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dj {
		goto aq
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dk
	if dk != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aq:
	if di == 0 {
		goto bw
	}
	goto am
bx:
	if dn == 0 {
		N = c
		goto ar
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	do = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < do {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = do + 1
by:
	dp = m.Env.PyObject_Size(m, L)
	a = m.M
	if dp == -1 {
		bC = L
		goto G
	}
	dq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dq {
		goto as
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dr
	if dr != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
as:
	e = m.Env.PyLong_FromSsize_t(m, dp)
	a = m.M
	if e != 0 {
		goto bz
	}
	n = c
	o = 73
	goto a
G:
	S = bC
	T = 0
	U = 73
	V = 0
	goto e
ar:
	g2 = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[45])))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g3 = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(g3)+72))
	if dV == 0 {
		goto bA
	}
	g4 = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, bv, dU)
	a = m.M
	f = g4
bB:
	if f != 0 {
		goto bC
	}
	n = N
	o = 74
	goto a
bz:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gt = m.G10
	if ds != gt {
		goto bD
	}
	gu = m.G5
	if e == gu {
		goto bE
	}
	dt = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(dt) {
		goto bF
	}
	gv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	du = gv * (1 - dt&3)
	if du != 0 {
		goto bG
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	if dv < 1073741824 {
		bu = dv
		goto H
	}
	af = c
p:
	dQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dQ {
		goto at
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dR
	if dR != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
at:
	dS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dS {
		goto au
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dT
	if dT != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
au:
	N = af
	goto ar
H:
	*(*int32)(unsafe.Add(a, uint32(c))) = bu + 1
	af = c
	goto p
c:
	if v != 0 {
		af = v
		goto p
	}
	aK = e
	aL = 73
	goto C
bD:
	gG = m.G26
	if ds != gG {
		goto bH
	}
	gH = m.G5
	if e == gH {
		goto I
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(dC) {
		goto bI
	}
	gI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dD = gI * (1 - dC&3)
	if dD != 0 {
		goto bJ
	}
	dE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dE {
		v = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dE + 1
	v = e
	goto c
bE:
	gy = m.G5
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(gz)+48))
	if dw == 0 {
		goto q
	}
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	if dx == 0 {
		goto q
	}
	gA = m.G33
	gB = m.G5
	dy = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, c, gB)
	a = m.M
	if gA != dy {
		v = dy
		goto c
	}
	gC = m.G33
	dz = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < dz {
		goto q
	}
	gD = m.G33
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = dA
	if dA != 0 {
		goto q
	}
	gE = m.G33
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
q:
	gF = m.G1
	dB = m.G5
	Fn3581(m, c, dB, gF+124351, 1)
	a = m.M
	bC = dB
	goto G
J:
	hS = *(*float64)(unsafe.Add(a, uint32(c)+8))
	gx = m.Env.PyFloat_FromDouble(m, base.F64_add(b4, hS))
	a = m.M
	v = gx
	goto c
bG:
	b4 = base.F64_convert_i32_s(du)
	goto J
bF:
	fv = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(fv, float64(-1)) != 0 {
		b4 = fv
		goto J
	}
	gw = m.Env.PyErr_Occurred(m)
	a = m.M
	if gw == 0 {
		b4 = float64(-1)
		goto J
	}
	aK = e
	aL = 73
	goto C
bH:
	g1 = m.Env.PyNumber_InPlaceAdd(m, c, e)
	a = m.M
	v = g1
	goto c
I:
	gO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(gO)+48))
	if dL == 0 {
		goto r
	}
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	if dM == 0 {
		goto r
	}
	gP = m.G33
	dN = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if gP != dN {
		v = dN
		goto c
	}
	gQ = m.G33
	dO = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < dO {
		goto r
	}
	gR = m.G33
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = dP
	if dP != 0 {
		goto r
	}
	gS = m.G33
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 15659
	gT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+12))
	gV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gW
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gU
	gX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 96
	gY = m.G15
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = m.Env.PyErr_Format(m, gZ, gX+124702, b+16)
	a = m.M
	bC = e
	goto G
av:
	gM = m.G26
	dJ = *(*int32)(unsafe.Add(a, uint32(gM)+48))
	if dJ == 0 {
		goto I
	}
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if dK == 0 {
		goto I
	}
	gN = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	v = gN
	goto c
bI:
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if gL&1 == 0 {
		goto av
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	if dI < 1073741824 {
		bu = dI
		goto H
	}
	af = c
	goto p
bJ:
	dF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(dF) {
		goto av
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dG = gJ * (1 - dF&3)
	if dG != 0 {
		goto bK
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= dH {
		af = c
		goto p
	}
	bu = dH
	goto H
bK:
	gK = m.Env.PyLong_FromSsize_t(m, dG+dD)
	a = m.M
	v = gK
	goto c
bA:
	g5 = m.Env.PyObject_GetAttr(m, bv, dU)
	a = m.M
	f = g5
	goto bB
bC:
	dW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dW {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dW + 1
bL:
	g6 = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[46])))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(g7)+72))
	if dY == 0 {
		goto bM
	}
	g8 = m.T0[dY].(func(*base.Module, int32, int32) int32)(m, bw, dX)
	a = m.M
	k = g8
bN:
	dZ = 74
	if k != 0 {
		goto bO
	}
	aI = 0
	ag = aI
	ah = dZ
	ai = aI
	aj = aI
	ak = aI
s:
	eP = N
	eQ = f
	eR = f
	eS = ag
	eT = ah
	eU = ai
	eV = aj
	eW = ak
	goto U
bM:
	g9 = m.Env.PyObject_GetAttr(m, bw, dX)
	a = m.M
	k = g9
	goto bN
bP:
	eb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eb {
		goto aw
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ec
	if ec != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aw:
	ed = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(ed)+56))
	if bB == 0 {
		goto ax
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if hu == 0 {
		goto ax
	}
	ee = m.G5
	al = m.Env.PySlice_New(m, ee, l, ee)
	a = m.M
	if al == 0 {
		goto K
	}
	hv = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	am = m.T0[hv].(func(*base.Module, int32, int32) int32)(m, s, al)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ef {
		goto ay
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eg
	if eg != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ay:
	if am == 0 {
		goto K
	}
	eh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eh {
		goto az
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ei
	if ei != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
az:
	ej = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ej {
		goto aA
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ek
	if ek != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	el = m.Env.PyObject_VectorcallMethod(m, hx, b+96, int32(-2147483644), int32(0))
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < em {
		goto aB
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = en
	if en != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aB:
	eo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eo {
		goto aC
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ep
	if ep != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aC:
	eq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eq {
		goto aD
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = er
	if er != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aD:
	es = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < es {
		goto aE
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = et
	if et != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aE:
	eu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eu {
		goto aF
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ev
	if ev != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aF:
	if el != 0 {
		w = N
		x = el
		y = b
		z = d
		goto d
	}
	n = N
	o = 74
	goto a
bO:
	ha = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[48])))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hb = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(hb)+72))
	if d1 == 0 {
		goto bQ
	}
	hc = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, bx, d0)
	a = m.M
	r = hc
bR:
	if r != 0 {
		goto bS
	}
	by = 0
	ag = by
	ah = dZ
	ai = by
	aj = k
	ak = by
	goto s
bQ:
	hd = m.Env.PyObject_GetAttr(m, bx, d0)
	a = m.M
	r = hd
	goto bR
bS:
	he = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[49])))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hf = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(hf)+72))
	if d3 == 0 {
		goto bT
	}
	hg = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, bz, d2)
	a = m.M
	s = hg
bU:
	aJ = 75
	if s != 0 {
		goto bV
	}
	d4 = 0
	ag = d4
	ah = aJ
	ai = d4
	aj = k
	ak = r
	goto s
bT:
	hh = m.Env.PyObject_GetAttr(m, bz, d2)
	a = m.M
	s = hh
	goto bU
bV:
	h = m.Env.PyNumber_Negative(m, N)
	a = m.M
	if h == 0 {
		ag = 0
		ah = aJ
		ai = s
		aj = k
		ak = r
		goto s
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hi = m.G26
	hj = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[50])))
	if d5 != hi {
		goto bW
	}
	bA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bA&1 == 0 {
		goto bX
	}
	hk = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	l = hk
h:
	if l != 0 {
		goto bP
	}
	ag = h
	ah = aJ
	ai = s
	aj = k
	ak = r
	goto s
bY:
	d9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if d7 != 0 {
		goto bZ
	}
	ea = d9
b0:
	ht = m.Env.PyLong_FromLong(m, ea+-1)
	a = m.M
	l = ht
	goto h
bW:
	hq = m.G10
	if d5 != hq {
		goto b1
	}
	hT = *(*float64)(unsafe.Add(a, uint32(h)+8))
	hr = m.Env.PyFloat_FromDouble(m, base.F64_add(hT, float64(-1)))
	a = m.M
	l = hr
	goto h
bX:
	d7 = bA & 2
	d8 = int32(uint32(bA) >> 3)
	if d8 == 1 {
		goto bY
	}
	if d8 != 2 {
		goto b2
	}
	hQ = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	hR = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	ft = hQ<<30 | hR
	if d7 != 0 {
		goto b3
	}
	fu = ft
b4:
	hl = m.Env.PyLong_FromLongLong(m, fu+-1)
	a = m.M
	l = hl
	goto h
b2:
	hm = m.G26
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+48))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+4))
	hp = m.T0[ho].(func(*base.Module, int32, int32) int32)(m, h, d6)
	a = m.M
	l = hp
	goto h
b3:
	fu = 0 - ft
	goto b4
b1:
	hs = m.Env.PyNumber_Subtract(m, h, d6)
	a = m.M
	l = hs
	goto h
bZ:
	ea = 0 - d9
	goto b0
K:
	bG = N
	aN = f
	bH = b
	bI = d
	bJ = f
	bK = 0
	bL = aJ
	bM = l
	bN = s
	bO = k
	bP = r
	goto S
ax:
	hy = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = hy
	hz = m.G1
	hA = m.G15
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_Format(m, hB, hz+65605, b)
	a = m.M
	goto K
a5:
	hL = *(*int32)(unsafe.Add(a, uint32(p)))
	aM = eN
	bE = hL
	goto W
}
func Fn3675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fe, b, bF, ff, aR, aS, bG, aT, fg, fh, bH, fi, bI, fj, bJ, aU int32
	var fk, aj, fl, fm, fn, ak, bK, bL, aV, bM, fo, bN, fp, bO, x, c int32
	var al, fq, bP, fr, bQ, fs, am, ft, fu, fv, an, bR, bS, bT, fw, j int32
	var fx, fy, fz, fA, bU, bV, bW, bX, bY, fB, bZ, fC, b0, fD, fE, g int32
	var aW, b1, fF, y, b2, fG, fH, aX, b3, b4, b5, b6, b7, b8, b9, fI int32
	var fJ, fK, fL, ca, cb, fM, ao, fN, cc, fO, fP, k, fQ, fR, fS, fT int32
	var cd, fU, ce, fV, fW, l, cf, fX, fY, fZ, f0, cg, ch, ci, cj, ap int32
	var f1, aY, B, f2, ck, aZ, cl, a0, cm, f3, S, s, t, cn, co, f4 int32
	var a1, f5, ab, cp, cq, f6, f7, f8, a2, C, f9, cr, ga, cs, gb, gc int32
	var n, ct, cu, gd, cv, ge, cw, gf, gg, D, gh, gi, T, U, cx, cy int32
	var a3, a4, cz, cA, z, E, aq, ar, cB, F, cC, cD, cE, cF, cG, cH int32
	var cI, gj, cJ, gk, cK, gl, gm, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, gn, cV, gp, cW, gq, ac, as, cX, cY, r, cZ, at, c0, c1, c2 int32
	var c3, c4, a5, au, c5, c6, c7, c8, gr, e, gs, G, gt, o, gu, gv int32
	var gw, ad, a6, a7, c9, da, a8, a9, db, ba, gx, bb, dc, gy, dd, bc int32
	var de, bd, be, df, dg, bf, dh, gz, h, av, gA, gB, di, aw, gC, bg int32
	var gD, ae, dj, dk, gE, gF, gG, bh, gH, bi, V, gI, dl, gJ, dm, gK int32
	var gL, dn, do, dp, bj, gM, gN, gO, gP, dq, dr, H, ds, ax, dt, du int32
	var dv, dw, dx, dy, dz, dA, dB, ay, gQ, bk, I, gR, dC, bl, dD, bm int32
	var dE, gS, W, u, v, dF, dG, gT, bn, gU, af, dH, dI, gV, gW, gX int32
	var dJ, bo, J, gY, dK, gZ, dL, g0, g1, p, dM, dN, g2, dO, g3, dP int32
	var g4, g5, K, g6, g7, X, Y, dQ, dR, bp, bq, dS, dT, A, L, az int32
	var aA, dU, N, dV, dW, dX, dY, dZ, d0, br, g8, d1, g9, d2, ha, hb int32
	var d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, hc, ee, hd, ef, he int32
	var hf, aB, w, aC, eg, eh, ei, ej, ek, el, aD, em, en, bs, aE, eo int32
	var ep, eq, er, hg, f, hh, O, hi, q, hj, hk, hl, ag, bt, bu, es int32
	var et, bv, bw, eu, bx, hm, by, ev, hn, ew, bz, ex, bA, bB, ey, ez int32
	var bC, eA, ho, i, aF, hp, hq, eB, aG, hr, bD, hs, ah, eC, eD, ht int32
	var hu, hv, bE, Z, hw, eE, hx, eF, hy, hz, eG, eH, eI, eJ, eK, aa int32
	var aH, aI, hA, hB, aJ, eL, eM, eN, eO, eP, eQ, eR, eS, eT, P, eU int32
	var aK, eV, eW, eX, eY, eZ, e0, d, aL, e1, e2, Q, aM, e3, e4, aN int32
	var e5, e6, aO, e7, e8, e9, R, aP, fa, fb, aQ, fc, fd, ai int32
	var hC int64
	_, _, _ = fn, fv, hB
	fe = m.G0
	b = fe - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bF = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ff
	hC = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hC
	if l3 == 0 {
		goto V
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aR < 0 {
		goto n
	}
	if aR == 0 {
		goto V
	}
	switch l2 {
	case 0:
		goto W
	case 1:
		goto aD
	default:
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = am + 13325
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am + 124857
	ft = m.G15
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_Format(m, fu, am+124398, b)
	a = m.M
h:
	an = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an == 0 {
		goto o
	}
	bR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bR {
		goto o
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bS
	if bS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
o:
	bT = m.G1
	Fn3445(m, bT+13311, 634, bT+4445)
	a = m.M
	ai = 0
i:
	m.G0 = b + 96
	return ai
X:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	if j != 0 {
		goto aF
	}
	Q = 636
e:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aM == 0 {
		goto p
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < e3 {
		goto p
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = e4
	if e4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
p:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aN == 0 {
		goto q
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < e5 {
		goto q
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = e6
	if e6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
q:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aO == 0 {
		goto r
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < e7 {
		goto r
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = e8
	if e8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
r:
	e9 = m.G1
	Fn3445(m, e9+13311, Q, e9+4445)
	a = m.M
	R = 0
s:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aP == 0 {
		goto t
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fa {
		goto t
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fb
	if fb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
t:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aQ == 0 {
		ai = R
		goto i
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fc {
		ai = R
		goto i
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fd
	if fd != 0 {
		ai = R
		goto i
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	ai = R
	goto i
aG:
	fw = m.Env.PyObject_GetAttr(m, c, bP)
	a = m.M
	j = fw
	goto X
u:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	fq = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[53])))
	fr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if bQ == al {
		goto aG
	}
	fs = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, c, bP)
	a = m.M
	j = fs
	goto X
V:
	if l2 != 1 {
		goto aE
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bM {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bM + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV
	fo = m.G18
	bN = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < bN {
		goto aI
	}
	fp = m.G18
	*(*int32)(unsafe.Add(a, uint32(fp))) = bN + 1
aI:
	bO = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bO
	x = bO
	goto u
n:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ak == 0 {
		goto h
	}
	bK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bK {
		goto h
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bL
	if bL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto h
W:
	aT = 0
	fg = m.G1
	fh = Fn3571(m, l3, l1+l2<<2, b+56, aT, b+72, l2, aR, fg+13325, aT)
	a = m.M
	if fh < aT {
		goto n
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bH != 0 {
		aU = bH
		goto aJ
	}
	fi = m.G18
	bI = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < bI {
		goto aK
	}
	fj = m.G18
	*(*int32)(unsafe.Add(a, uint32(fj))) = bI + 1
aK:
	bJ = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bJ
	aU = bJ
aJ:
	if l2 != 0 {
		x = aU
		goto u
	}
	fk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if fk != 0 {
		x = aU
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + 13325
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj + 124857
	fl = m.G15
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = m.Env.PyErr_Format(m, fm, aj+124398, b+32)
	a = m.M
	goto n
aD:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bG {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bG + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	goto W
aF:
	fx = m.G18
	if j == fx {
		goto Y
	}
	fy = m.G17
	if j == fy {
		goto Y
	}
	fz = m.G5
	if j != fz {
		goto aM
	}
Y:
	fA = m.G18
	bV = base.B2i32(j == fA)
aN:
	bW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bW {
		goto Z
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bX
	if bX != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bY
	if bV == bY {
		goto aO
	}
	fB = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[53])))
	fC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(fC)+72))
	if b0 == 0 {
		goto aP
	}
	fD = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, c, bZ)
	a = m.M
	g = fD
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	aW = 637
	if g == 0 {
		d = aW
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b1 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b1 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	fF = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	if y == 0 {
		d = aW
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b2 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = b2 + 1
aS:
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[55])))
	aX = m.Env.PyObject_VectorcallMethod(m, fH, b+56, int32(-2147483647), y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aX
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b3 {
		goto aa
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b4
	if b4 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b5 {
		goto ab
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b6
	if b6 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b7 {
		goto ac
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b8
	if b8 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b9
	if aX == b9 {
		d = aW
		goto a
	}
	R = aX
	goto s
a:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aL == 0 {
		Q = d
		goto e
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e1 {
		Q = d
		goto e
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = e2
	if e2 != 0 {
		Q = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	Q = d
	goto e
aM:
	bU = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= bU {
		bV = bU
		goto aN
	}
	d = 636
	goto a
aO:
	fI = m.G18
	if x == fI {
		goto ad
	}
	fJ = m.G17
	if x == fJ {
		goto ad
	}
	fK = m.G5
	if x != fK {
		goto aT
	}
ad:
	fL = m.G18
	cb = base.B2i32(x == fL)
aU:
	fM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(fM)+72))
	if cb == 0 {
		goto aV
	}
	fN = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[56])))
	if ao == 0 {
		goto aW
	}
	fO = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, c, cc)
	a = m.M
	k = fO
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	if k != 0 {
		goto aY
	}
	Q = 639
	goto e
aP:
	fE = m.Env.PyObject_GetAttr(m, c, bZ)
	a = m.M
	g = fE
	goto aQ
aT:
	ca = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if 0 <= ca {
		cb = ca
		goto aU
	}
	d = 638
	goto a
ae:
	dA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dA {
		goto af
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dB
	if dB != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if dz != 0 {
		goto f
	}
	ay = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	bk = gQ
aZ:
	I = *(*int32)(unsafe.Add(a, uint32(bk)))
	if I == 0 {
		goto a0
	}
	gR = m.G5
	if I != gR {
		goto a1
	}
a0:
	dC = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if dC != 0 {
		bk = dC
		goto aZ
	}
	bl = 0
	W = bl
	u = bl
	v = bl
a2:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dF
	dG = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[57])))
	bn = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[58])))
	gU = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, gT, bn, gU)
	a = m.M
	if af == dF {
		goto a3
	}
	dH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dH {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dH + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	J = af
a5:
	gY = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[55])))
	gZ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(gZ)+72))
	if dL == 0 {
		goto a6
	}
	g0 = m.T0[dL].(func(*base.Module, int32, int32) int32)(m, J, dK)
	a = m.M
	p = g0
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	if p != 0 {
		goto a8
	}
	w = 0
g:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aC == 0 {
		goto v
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eg {
		goto v
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eh
	if eh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
v:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ei
	if w == ei {
		goto w
	}
	ej = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ej {
		goto w
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ek
	if ek != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = el
	aD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aD == el {
		goto x
	}
	em = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < em {
		goto x
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = en
	if en != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
x:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bs
	aE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aE == bs {
		goto y
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eo {
		goto y
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ep
	if ep != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
y:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(ay)+88))
	if er == eq {
		f = bs
		goto a9
	}
	hg = *(*int32)(unsafe.Add(a, uint32(er)+4))
	f = hg
a9:
	hh = m.G42
	O = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = m.G9
	if f == O {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(hi)))
	if f == q {
		goto j
	}
	hj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+84))
	if -1 < hk {
		goto ag
	}
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if hl&64 == 0 {
		goto ag
	}
	if O == 0 {
		goto ba
	}
	ag = 1
	if f == O {
		i = ag
		goto b
	}
	if f == q {
		i = ag
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if bt != 0 {
		goto bb
	}
	bu = f
bc:
	if bu == 0 {
		goto bd
	}
	es = *(*int32)(unsafe.Add(a, uint32(bu)+128))
	if es != O {
		bu = es
		goto bc
	}
	i = ag
b:
	aF = i
z:
	eB = aF
be:
	if eB != 0 {
		goto j
	}
	P = 641
A:
	eU = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = W
	if aK == 0 {
		goto B
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eV {
		goto B
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eW
	if eW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
B:
	if v == 0 {
		goto C
	}
	eX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eX {
		goto C
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eY
	if eY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	if u == 0 {
		d = P
		goto a
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eZ {
		d = P
		goto a
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e0
	if e0 != 0 {
		d = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	d = P
	goto a
aV:
	fU = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[59])))
	if ao == 0 {
		goto bf
	}
	fV = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, c, ce)
	a = m.M
	l = fV
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	cf = 647
	if l == 0 {
		d = cf
		goto a
	}
	fX = m.G18
	if l == fX {
		goto ah
	}
	fY = m.G17
	if l == fY {
		goto ah
	}
	fZ = m.G5
	if l != fZ {
		goto bh
	}
ah:
	f0 = m.G18
	ch = base.B2i32(l == f0)
bi:
	ci = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ci {
		goto ai
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cj
	if cj != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	if ch != 0 {
		goto k
	}
	ap = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	f1 = *(*int32)(unsafe.Add(a, uint32(ap)+92))
	aY = f1
bj:
	B = *(*int32)(unsafe.Add(a, uint32(aY)))
	if B == 0 {
		goto bk
	}
	f2 = m.G5
	if B != f2 {
		goto bl
	}
bk:
	ck = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if ck != 0 {
		aY = ck
		goto bj
	}
	aZ = 0
	S = aZ
	s = aZ
	t = aZ
bm:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cn
	co = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[57])))
	a1 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[58])))
	f5 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, f4, a1, f5)
	a = m.M
	if ab == cn {
		goto bn
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cp {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cp + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ab
	C = ab
bp:
	f9 = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[60])))
	ga = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(ga)+72))
	if cs == 0 {
		goto bq
	}
	gb = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, C, cr)
	a = m.M
	n = gb
br:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	if n == 0 {
		goto D
	}
	ct = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ct {
		goto aj
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cu
	if cu != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aj:
	gd = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[45])))
	ge = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(ge)+72))
	if cw == 0 {
		goto bs
	}
	gf = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, c, cv)
	a = m.M
	D = gf
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	if D == 0 {
		r = n
		goto d
	}
	gh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gi = m.G12
	if gh == gi {
		goto bu
	}
	z = 0
	E = n
	aq = b + 60
	ar = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	cB = 0
	F = Fn3456(m, E, aq, ar, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	if z == cB {
		goto F
	}
	cC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cC {
		goto F
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cD
	if cD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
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
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cG {
		goto al
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cH
	if cH != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
al:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cI
	if F == cI {
		goto D
	}
	gj = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[59])))
	gk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(gk)+76))
	if cK == 0 {
		goto bv
	}
	gl = m.T0[cK].(func(*base.Module, int32, int32, int32) int32)(m, c, cJ, F)
	a = m.M
	cL = gl
bw:
	if cL < 0 {
		goto D
	}
	cM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cM {
		goto am
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cN
	if cN != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
am:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cO
	if s == cO {
		goto G
	}
	cP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cP {
		goto G
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cQ
	if cQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
G:
	if S == 0 {
		goto H
	}
	cR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cR {
		goto H
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cS
	if cS != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
H:
	if t == 0 {
		goto k
	}
	cT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cT {
		goto k
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cU
	if cU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	gn = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[59])))
	gp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(gp)+72))
	if cW == 0 {
		goto bx
	}
	gq = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, c, cV)
	a = m.M
	bi = gq
by:
	if bi != 0 {
		R = bi
		goto s
	}
	Q = 653
	goto e
aW:
	fP = m.Env.PyObject_GetAttr(m, c, cc)
	a = m.M
	k = fP
	goto aX
aY:
	fQ = m.G18
	if k == fQ {
		goto an
	}
	fR = m.G17
	if k == fR {
		goto an
	}
	fS = m.G5
	if k != fS {
		goto bz
	}
an:
	fT = m.G18
	dz = base.B2i32(k == fT)
	goto ae
bz:
	cd = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= cd {
		dz = cd
		goto ae
	}
	d = 639
	goto a
bf:
	fW = m.Env.PyObject_GetAttr(m, c, ce)
	a = m.M
	l = fW
	goto bg
bh:
	cg = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if cg < 0 {
		d = cf
		goto a
	}
	ch = cg
	goto bi
l:
	ds = *(*int32)(unsafe.Add(a, uint32(ap)+92))
	ax = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = S
	if ax == 0 {
		goto I
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dt {
		goto I
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = du
	if du != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
I:
	if s == 0 {
		goto J
	}
	dv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dv {
		goto J
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dw
	if dw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	if t == 0 {
		d = H
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dx {
		d = H
		goto a
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dy
	if dy != 0 {
		d = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	d = H
	goto a
ao:
	*(*int32)(unsafe.Add(a, uint32(dq))) = 0
	H = dr
	goto l
ap:
	gI = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[59])))
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(gJ)+76))
	if dm == 0 {
		goto bA
	}
	gK = m.T0[dm].(func(*base.Module, int32, int32, int32) int32)(m, c, dl, V)
	a = m.M
	dn = gK
bB:
	if 0 <= dn {
		goto bC
	}
	H = 651
	goto l
bx:
	gH = m.Env.PyObject_GetAttr(m, c, cV)
	a = m.M
	bi = gH
	goto by
d:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cZ
	at = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if at == cZ {
		goto K
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c0 {
		goto K
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c1
	if c1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
K:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c2
	if r == c2 {
		goto L
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c3 {
		goto L
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c4
	if c4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a5
	au = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if au == a5 {
		goto M
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c5 {
		goto M
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c6
	if c6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
M:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(ap)+88))
	if c8 == c7 {
		e = a5
		goto bD
	}
	gr = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	e = gr
bD:
	gs = m.G42
	G = *(*int32)(unsafe.Add(a, uint32(gs)))
	gt = m.G9
	if e == G {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(gt)))
	if e == o {
		goto m
	}
	gu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+84))
	if -1 < gv {
		goto aq
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if gw&64 == 0 {
		goto aq
	}
	if G == 0 {
		goto bE
	}
	ad = 1
	if e == G {
		h = ad
		goto c
	}
	if e == o {
		h = ad
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if a6 != 0 {
		goto bF
	}
	a7 = e
bG:
	if a7 == 0 {
		goto bH
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(a7)+128))
	if c9 != G {
		a7 = c9
		goto bG
	}
	h = ad
c:
	av = h
N:
	di = av
bI:
	if di != 0 {
		goto m
	}
	H = 649
	goto l
D:
	ac = 0
	as = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if as == ac {
		r = ac
		goto d
	}
	cX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cX {
		r = ac
		goto d
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cY
	if cY != 0 {
		r = ac
		goto d
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	r = ac
	goto d
bl:
	cl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cl {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cl + 1
bJ:
	a0 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cm {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cm + 1
bK:
	f3 = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	S = B
	s = a0
	t = f3
	goto bm
bn:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto ar
	}
	f6 = m.G22
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_GivenExceptionMatches(m, cq, f7)
	a = m.M
	if f8 != 0 {
		goto bL
	}
	r = 0
	goto d
ar:
	a2 = Fn3464(m, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a2
	if a2 != 0 {
		C = a2
		goto bp
	}
	r = 0
	goto d
bL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
bq:
	gc = m.Env.PyObject_GetAttr(m, C, cr)
	a = m.M
	n = gc
	goto br
bs:
	gg = m.Env.PyObject_GetAttr(m, c, cv)
	a = m.M
	D = gg
	goto bt
bu:
	T = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	U = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cx {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cx + 1
bM:
	cy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cy {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cy + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = U
	a3 = 2
	a4 = b + 56
	cz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cz {
		z = T
		E = U
		aq = a4
		ar = a3
		goto E
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cA
	if cA != 0 {
		z = T
		E = U
		aq = a4
		ar = a3
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	z = T
	E = U
	aq = a4
	ar = a3
	goto E
bv:
	gm = m.Env.PyObject_SetAttr(m, c, cJ, F)
	a = m.M
	cL = gm
	goto bw
m:
	aw = m.G1
	Fn3445(m, aw+13311, 649, aw+4445)
	a = m.M
	Fn3446(m, ap, b+80, b+84, b+92)
	a = m.M
	gC = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[57])))
	bg = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[61])))
	gD = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, gC, bg, gD)
	a = m.M
	if ae == 0 {
		goto bO
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dj {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dj + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	V = ae
	goto ap
aq:
	gA = m.Env.PyErr_GivenExceptionMatches(m, e, G)
	a = m.M
	if gA != 0 {
		goto m
	}
	gB = m.Env.PyErr_GivenExceptionMatches(m, e, o)
	a = m.M
	di = gB
	goto bI
bE:
	dd = 1
	if e == o {
		h = dd
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if bc == 0 {
		goto bQ
	}
	de = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if 1 <= de {
		goto bR
	}
	av = 0
	goto N
bH:
	gx = m.G24
	if G == gx {
		h = ad
		goto c
	}
	bb = e
bS:
	if bb == 0 {
		goto bT
	}
	dc = *(*int32)(unsafe.Add(a, uint32(bb)+128))
	if dc != o {
		bb = dc
		goto bS
	}
	h = ad
	goto c
bF:
	da = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if !(1 <= da) {
		av = 0
		goto N
	}
	a8 = a6 + 16
	a9 = da + -1
bU:
	db = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = base.B2i32(db == G) | base.B2i32(db == o)
	if ba != 0 {
		h = ba
		goto c
	}
	if a9 != 0 {
		a8 = a8 + 4
		a9 = a9 + -1
		goto bU
	}
	h = ba
	goto c
bT:
	gy = m.G24
	av = base.B2i32(o == gy)
	goto N
bQ:
	bf = e
bV:
	if bf == 0 {
		goto bW
	}
	dh = *(*int32)(unsafe.Add(a, uint32(bf)+128))
	if dh != o {
		bf = dh
		goto bV
	}
	h = dd
	goto c
bR:
	bd = bc + 16
	be = de + -1
bX:
	df = *(*int32)(unsafe.Add(a, uint32(bd)))
	dg = base.B2i32(df == o)
	if df == o {
		h = dg
		goto c
	}
	if be != 0 {
		bd = bd + 4
		be = be + -1
		goto bX
	}
	h = dg
	goto c
bW:
	gz = m.G24
	h = base.B2i32(o == gz)
	goto c
bO:
	dk = m.Env.PyErr_Occurred(m)
	a = m.M
	if dk == 0 {
		goto as
	}
	gE = m.G22
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_GivenExceptionMatches(m, dk, gF)
	a = m.M
	if gG != 0 {
		goto bY
	}
	dq = b + 88
	dr = 651
	goto ao
as:
	bh = Fn3464(m, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bh
	if bh != 0 {
		V = bh
		goto ap
	}
	H = 651
	goto l
bY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
bA:
	gL = m.Env.PyObject_SetAttr(m, c, dl, V)
	a = m.M
	dn = gL
	goto bB
bC:
	do = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < do {
		goto at
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dp
	if dp != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
at:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	gM = m.Env.PyThreadState_Get(m)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	gP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn3484(m, gM, gN, gO, gP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bj
	dq = b + 92
	dr = 652
	goto ao
f:
	hc = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[56])))
	hd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(hd)+72))
	if ef == 0 {
		goto bZ
	}
	he = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, c, ee)
	a = m.M
	aB = he
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	if aB != 0 {
		R = aB
		goto s
	}
	d = 645
	goto a
a1:
	dD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dD {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dD + 1
b1:
	bm = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dE {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dE + 1
b2:
	gS = m.Env.PyException_GetTraceback(m, I)
	a = m.M
	W = I
	u = gS
	v = bm
	goto a2
a3:
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI == 0 {
		goto au
	}
	gV = m.G22
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_GivenExceptionMatches(m, dI, gW)
	a = m.M
	if gX != 0 {
		goto b3
	}
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dJ
	w = dJ
	goto g
au:
	bo = Fn3464(m, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bo
	if bo != 0 {
		J = bo
		goto a5
	}
	w = 0
	goto g
b3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
a6:
	g1 = m.Env.PyObject_GetAttr(m, J, dK)
	a = m.M
	p = g1
	goto a7
a8:
	dM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dM {
		goto av
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dN
	if dN != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
av:
	g2 = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[45])))
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(g3)+72))
	if dP == 0 {
		goto b4
	}
	g4 = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, c, dO)
	a = m.M
	K = g4
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	if K == 0 {
		w = p
		goto g
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g7 = m.G12
	if g6 == g7 {
		goto b6
	}
	A = 0
	L = p
	az = b + 60
	aA = -2147483647
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	dU = 0
	N = Fn3456(m, L, az, aA, dU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	if A == dU {
		goto P
	}
	dV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dV {
		goto P
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dW
	if dW != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	dX = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dX {
		goto aw
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dY
	if dY != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dZ {
		goto ax
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d0
	if d0 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ax:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = br
	if N == br {
		w = br
		goto g
	}
	g8 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[56])))
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(g9)+76))
	if d2 == 0 {
		goto b7
	}
	ha = m.T0[d2].(func(*base.Module, int32, int32, int32) int32)(m, c, d1, N)
	a = m.M
	d3 = ha
b8:
	d4 = 0
	if d3 < d4 {
		w = d4
		goto g
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d5 {
		goto ay
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d6
	if d6 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ay:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d7
	if v == d7 {
		goto Q
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d8 {
		goto Q
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d9
	if d9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	if W == 0 {
		goto R
	}
	ea = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ea {
		goto R
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eb
	if eb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
R:
	if u == 0 {
		goto f
	}
	ec = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ec {
		goto f
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ed
	if ed != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto f
b4:
	g5 = m.Env.PyObject_GetAttr(m, c, dO)
	a = m.M
	K = g5
	goto b5
b6:
	X = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dQ {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dQ + 1
b9:
	dR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dR {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dR + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	bp = 2
	bq = b + 56
	dS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dS {
		A = X
		L = Y
		az = bq
		aA = bp
		goto O
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dT
	if dT != 0 {
		A = X
		L = Y
		az = bq
		aA = bp
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	A = X
	L = Y
	az = bq
	aA = bp
	goto O
b7:
	hb = m.Env.PyObject_SetAttr(m, c, d1, N)
	a = m.M
	d3 = hb
	goto b8
bZ:
	hf = m.Env.PyObject_GetAttr(m, c, ee)
	a = m.M
	aB = hf
	goto b0
j:
	aG = m.G1
	Fn3445(m, aG+13311, 641, aG+4445)
	a = m.M
	Fn3446(m, ay, b+92, b+88, b+80)
	a = m.M
	hr = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[57])))
	bD = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[61])))
	hs = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, hr, bD, hs)
	a = m.M
	if ah == 0 {
		goto cb
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eC {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = eC + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	Z = ah
cd:
	hw = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[56])))
	hx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(hx)+76))
	if eF == 0 {
		goto ce
	}
	hy = m.T0[eF].(func(*base.Module, int32, int32, int32) int32)(m, c, eE, Z)
	a = m.M
	eG = hy
cf:
	if 0 <= eG {
		goto cg
	}
	P = 643
	goto A
ag:
	hp = m.Env.PyErr_GivenExceptionMatches(m, f, O)
	a = m.M
	if hp != 0 {
		goto j
	}
	hq = m.Env.PyErr_GivenExceptionMatches(m, f, q)
	a = m.M
	eB = hq
	goto be
ba:
	ew = 1
	if f == q {
		i = ew
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if bz == 0 {
		goto ch
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	if 1 <= ex {
		goto ci
	}
	aF = 0
	goto z
bd:
	hm = m.G24
	if O == hm {
		i = ag
		goto b
	}
	by = f
cj:
	if by == 0 {
		goto ck
	}
	ev = *(*int32)(unsafe.Add(a, uint32(by)+128))
	if ev != q {
		by = ev
		goto cj
	}
	i = ag
	goto b
bb:
	et = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if !(1 <= et) {
		aF = 0
		goto z
	}
	bv = bt + 16
	bw = et + -1
cl:
	eu = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = base.B2i32(eu == O) | base.B2i32(eu == q)
	if bx != 0 {
		i = bx
		goto b
	}
	if bw != 0 {
		bv = bv + 4
		bw = bw + -1
		goto cl
	}
	i = bx
	goto b
ck:
	hn = m.G24
	aF = base.B2i32(q == hn)
	goto z
ch:
	bC = f
cm:
	if bC == 0 {
		goto cn
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bC)+128))
	if eA != q {
		bC = eA
		goto cm
	}
	i = ew
	goto b
ci:
	bA = bz + 16
	bB = ex + -1
co:
	ey = *(*int32)(unsafe.Add(a, uint32(bA)))
	ez = base.B2i32(ey == q)
	if ey == q {
		i = ez
		goto b
	}
	if bB != 0 {
		bA = bA + 4
		bB = bB + -1
		goto co
	}
	i = ez
	goto b
cn:
	ho = m.G24
	i = base.B2i32(q == ho)
	goto b
az:
	*(*int32)(unsafe.Add(a, uint32(eS))) = 0
	P = eT
	goto A
cb:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto aA
	}
	ht = m.G22
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_GivenExceptionMatches(m, eD, hu)
	a = m.M
	if hv != 0 {
		goto cp
	}
	eS = b + 84
	eT = 643
	goto az
aA:
	bE = Fn3464(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bE
	if bE != 0 {
		Z = bE
		goto cd
	}
	P = 643
	goto A
cp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
ce:
	hz = m.Env.PyObject_SetAttr(m, c, eE, Z)
	a = m.M
	eG = hz
	goto cf
cg:
	eH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eH {
		goto aB
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eI
	if eI != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aB:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eJ
	eK = m.Env.PyThreadState_Get(m)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aI == eJ {
		goto aC
	}
	hA = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	if hA == aa {
		goto aC
	}
	hB = m.Env.PyException_SetTraceback(m, aI, aa)
	a = m.M
aC:
	aJ = *(*int32)(unsafe.Add(a, uint32(eK)+88))
	*(*int32)(unsafe.Add(a, uint32(eK)+88)) = aI
	if aJ == 0 {
		goto S
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eL {
		goto S
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eM
	if eM != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
S:
	if aH == 0 {
		goto T
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eN {
		goto T
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eO
	if eO != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
T:
	if aa == 0 {
		goto U
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eP {
		goto U
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eQ
	if eQ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
U:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eR
	eS = b + 80
	eT = 644
	goto az
}
func Fn3750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eP, b, bA, eQ, as, bB, a1, bC, a2, bD, a3, eR, eS, a4, bE, a5 int32
	var bF, at, eT, eU, eV, a6, eW, eX, bG, a7, a8, bH, eY, bI, bJ, a9 int32
	var R, S, eZ, e0, e1, e2, bK, d, h, s, bL, bM, u, e3, ba, J int32
	var e4, bN, bb, bO, bc, bP, e5, v, e, f, bQ, e6, e7, c, bR, bS int32
	var e8, bT, bU, bV, bW, e9, bd, fa, ac, bX, bY, fb, fc, fd, fe, be int32
	var ff, bZ, fg, ad, fh, K, w, b0, b1, fi, b2, fj, fk, fl, fm, fn int32
	var bf, fo, b3, bg, b4, fp, b5, bh, b6, fq, fr, bi, fs, au, b7, av int32
	var b8, b9, ca, aw, cb, cc, cd, ce, cf, cg, x, ft, fu, T, ae, ch int32
	var ci, bj, bk, cj, ck, y, L, ax, ay, cl, af, cm, cn, co, cp, fv int32
	var cq, cr, U, fw, bl, N, fx, cs, bm, ct, bn, cu, fy, az, i, j int32
	var cv, cw, fz, bo, fA, ag, cx, cy, fB, fC, fD, cz, o, fE, cA, fF int32
	var cB, fG, fH, q, cC, cD, fI, fJ, V, W, cE, cF, bp, bq, cG, cH int32
	var z, O, aA, aB, cI, ah, cJ, cK, cL, cM, cN, cO, cP, cQ, fK, fL int32
	var X, cR, cS, cT, aC, cU, cV, cW, cX, cY, cZ, c0, c1, aD, c2, c3 int32
	var c4, c5, c6, c7, aE, c8, c9, da, db, aF, dc, dd, de, aG, df, dg int32
	var dh, di, dj, dk, dl, fM, aH, P, A, fN, dm, fO, fP, fQ, fR, fS int32
	var br, dn, bs, do, fT, dp, bt, dq, fU, fV, bu, dr, g, ds, fW, dt int32
	var fX, du, fY, fZ, B, bv, dv, dw, f0, bw, f1, ai, dx, dy, f2, f3 int32
	var f4, dz, Q, dA, dB, dC, dD, dE, f5, f6, f7, aj, aI, aJ, aK, aL int32
	var Y, dF, dG, f8, f9, ga, gb, gc, gd, Z, t, dH, aM, dI, dJ, dK int32
	var dL, ge, dM, dN, aN, dO, dP, dQ, dR, dS, aO, dT, dU, dV, aP, dW int32
	var dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, gf, d9, ea, gg int32
	var gh, k, l, n, eb, aQ, ec, ed, ee, ef, eg, eh, ei, p, ej, gi int32
	var gj, gk, C, ek, gl, gm, D, el, em, en, eo, gn, E, F, G, aR int32
	var ep, eq, er, es, et, eu, gp, gq, ak, ev, ew, gr, ex, ey, ez, eA int32
	var H, aa, al, am, aS, eB, eC, aT, eD, eE, gs, bx, an, ao, ab, gt int32
	var by, aU, aV, bz, eF, I, r, aW, eG, eH, aX, eI, eJ, ap, aY, gu int32
	var gv, gw, aZ, eK, eL, a0, eM, eN, eO, aq, ar int32
	var gx int64
	_, _ = eV, gw
	eP = m.G0
	b = eP - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bA = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eQ
	gx = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gx
	if l3 == 0 {
		goto U
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto f
	}
	if as == 0 {
		goto U
	}
	bB = l1 + l2<<2
	switch l2 {
	case 0:
		goto ay
	case 1:
		goto V
	case 2:
		goto az
	default:
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = at + 58114
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at + 27538
	eT = m.G15
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_Format(m, eU, at+124398, b)
	a = m.M
g:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a0 == 0 {
		goto p
	}
	eM = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eM {
		goto p
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eN
	if eN != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
p:
	eO = m.G1
	Fn3445(m, eO+58101, 1372, eO+4445)
	a = m.M
	aq = 0
	ar = b
h:
	m.G0 = ar + 128
	return aq
f:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aZ == 0 {
		goto g
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eK {
		goto g
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eL
	if eL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aY + 58114
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aY + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aY + 27538
	gu = m.G15
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_Format(m, gv, aY+124398, b+32)
	a = m.M
	goto f
aB:
	ap = R + 2
	goto d
aC:
	ap = R + 3
	goto d
i:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bL {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bL + 1
aD:
	bM = b + 68
	u = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(u)+92))
	ba = e3
aE:
	J = *(*int32)(unsafe.Add(a, uint32(ba)))
	if J == 0 {
		goto aF
	}
	e4 = m.G5
	if J != e4 {
		goto aG
	}
aF:
	bN = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if bN != 0 {
		ba = bN
		goto aE
	}
	bb = 0
	v = bb
	e = bb
	f = bb
aH:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bQ {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c = m.Env.PyObject_VectorcallMethod(m, e7, b+64, int32(-2147483646), int32(0))
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		goto W
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	if bS != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	e8 = m.G1
	if c == 0 {
		goto aJ
	}
	bT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bT {
		goto X
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bU
	if bU != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
X:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bV
	bW = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[57])))
	bd = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[65])))
	fa = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, e9, bd, fa)
	a = m.M
	if ac == bV {
		goto aK
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bX {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bX + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	x = ac
aM:
	ft = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fu = m.G12
	if ft == fu {
		goto aN
	}
	y = 0
	L = x
	ax = bM
	ay = -2147483646
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	cl = 0
	af = Fn3456(m, L, ax, ay, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = af
	if y == cl {
		goto r
	}
	cm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cm {
		goto r
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cn
	if cn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	co = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < co {
		goto Y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cp
	if cp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fv = m.G1
	if af != 0 {
		goto aO
	}
	k = c
	l = 1382
	n = fv + 4445
a:
	eb = *(*int32)(unsafe.Add(a, uint32(u)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = v
	if aQ == 0 {
		goto s
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ec {
		goto s
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ed
	if ed != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
s:
	if e == 0 {
		goto t
	}
	ee = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ee {
		goto t
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ef
	if ef != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if f == 0 {
		E = k
		F = l
		G = n
		goto j
	}
	eg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eg {
		E = k
		F = l
		G = n
		goto j
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eh
	if eh != 0 {
		E = k
		F = l
		G = n
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	E = k
	F = l
	G = n
j:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aR == 0 {
		H = b
		aa = E
		al = F
		am = G
		goto k
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ep {
		H = b
		aa = E
		al = F
		am = G
		goto k
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eq
	if eq != 0 {
		H = b
		aa = E
		al = F
		am = G
		goto k
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	H = b
	aa = E
	al = F
	am = G
k:
	aS = *(*int32)(unsafe.Add(a, uint32(H)+120))
	if aS == 0 {
		goto u
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eB {
		goto u
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eC
	if eC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
u:
	aT = *(*int32)(unsafe.Add(a, uint32(H)+116))
	if aT == 0 {
		goto v
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eD {
		goto v
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eE
	if eE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
v:
	gs = m.G1
	Fn3445(m, gs+58101, al, am)
	a = m.M
	bx = 0
	if aa == bx {
		I = bx
		r = H
		goto l
	}
	an = bx
	ao = H
	ab = aa
m:
	gt = *(*int32)(unsafe.Add(a, uint32(ab)))
	by = gt
	aU = an
	aV = ao
	bz = ab
aP:
	if 1073741823 < by {
		I = aU
		r = aV
		goto l
	}
	eF = by + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = eF
	if eF != 0 {
		I = aU
		r = aV
		goto l
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	I = aU
	r = aV
l:
	aW = *(*int32)(unsafe.Add(a, uint32(r)+56))
	if aW == 0 {
		goto w
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eG {
		goto w
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eH
	if eH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
w:
	aX = *(*int32)(unsafe.Add(a, uint32(r)+60))
	if aX == 0 {
		aq = I
		ar = r
		goto h
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eI {
		aq = I
		ar = r
		goto h
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eJ
	if eJ != 0 {
		aq = I
		ar = r
		goto h
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	aq = I
	ar = r
	goto h
Z:
	bG = (2 - l2) & 3
	if bG == 0 {
		a9 = l2
		goto aQ
	}
	a7 = l2
	a8 = b + 56 + l2<<2
	bH = bG
aR:
	eY = *(*int32)(unsafe.Add(a, uint32(a8)))
	if eY == 0 {
		ap = a7
		goto d
	}
	bI = a7 + 1
	bJ = bH + -1
	if bJ != 0 {
		a7 = bI
		a8 = a8 + 4
		bH = bJ
		goto aR
	}
	a9 = bI
aQ:
	if uint32(l2+1) < 3 {
		goto i
	}
	R = a9
	S = b + 56 + a9<<2
aS:
	eZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if eZ == 0 {
		ap = R
		goto d
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if e0 != 0 {
		goto aT
	}
	ap = R + 1
	goto d
ay:
	a6 = 0
	eW = m.G1
	eX = Fn3571(m, l3, bB, b+64, a6, b+56, l2, as, eW+58114, a6)
	a = m.M
	if eX < a6 {
		goto f
	}
	goto Z
U:
	if l2 != 2 {
		goto aA
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bE = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bE {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bE + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bF {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bF + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	goto i
V:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bD {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bD + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a2
	a3 = 0
	eR = m.G1
	eS = Fn3571(m, l3, bB, b+64, a3, b+56, l2, as, eR+58114, a3)
	a = m.M
	if eS < a3 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto Z
az:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bC {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bC + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	goto V
aT:
	e1 = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if e1 == 0 {
		goto aB
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if e2 == 0 {
		goto aC
	}
	bK = R + 4
	if bK != 2 {
		R = bK
		S = S + 16
		goto aS
	}
	goto i
aG:
	bO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bO {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bO + 1
aY:
	bc = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bP {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bP + 1
aZ:
	e5 = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	v = J
	e = bc
	f = e5
	goto aH
a0:
	er = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < er {
		goto aa
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = es
	if es != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	et = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < et {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = et + 1
a1:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eu
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ak = m.Env.PyObject_VectorcallMethod(m, gq, b+64, int32(-2147483647), eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ak
	ev = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ev {
		goto ab
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ew
	if ew != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	gr = m.G1
	if ak != 0 {
		goto a2
	}
	H = b
	aa = D
	al = 1392
	am = gr + 4445
	goto k
c:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	ej = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ej {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ej + 1
a3:
	gi = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gi
	gj = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gj
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	gk = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	if C == 0 {
		goto a4
	}
	ek = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ek {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ek + 1
a5:
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[68])))
	D = m.Env.PyObject_VectorcallMethod(m, gm, b+64, int32(-2147483646), C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	el = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < el {
		goto ac
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = em
	if em != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	en = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < en {
		goto ad
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eo
	if eo != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if D != 0 {
		goto a0
	}
a4:
	gn = m.G1
	E = p
	F = 1391
	G = gn + 4445
	goto j
ae:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = ei
	goto c
aJ:
	bZ = 1378
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fg = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(u)+88))
	fh = m.G15
	if ad != 0 {
		goto a6
	}
	k = h
	l = bZ
	n = fg + 4445
	goto a
aK:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY == 0 {
		goto af
	}
	fb = m.G22
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_GivenExceptionMatches(m, bY, fc)
	a = m.M
	if fd != 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fe = m.G1
	k = c
	l = 1382
	n = fe + 4445
	goto a
af:
	be = Fn3464(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = be
	ff = m.G1
	if be != 0 {
		x = be
		goto aM
	}
	k = c
	l = 1382
	n = ff + 4445
	goto a
a7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
a6:
	K = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	w = *(*int32)(unsafe.Add(a, uint32(fh)))
	if K != w {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = 0
	av = ad
a9:
	b8 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b8 {
		goto x
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = b9
	if b9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
x:
	ca = *(*int32)(unsafe.Add(a, uint32(u)+92))
	aw = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = v
	if aw == 0 {
		goto y
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cb {
		goto y
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cc
	if cc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
y:
	if e == 0 {
		goto z
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		goto z
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ce
	if ce != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if f != 0 {
		goto ba
	}
	p = h
	goto c
ag:
	k = h
	l = b0
	n = b1
	goto a
a8:
	if c != 0 {
		goto bb
	}
	b0 = 1378
bc:
	if c != 0 {
		goto bd
	}
	b1 = e8 + 4445
be:
	fi = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(fi)+84))
	if b2&67108864 == 0 {
		goto bf
	}
	fj = Fn3462(m, K, w)
	a = m.M
	bi = fj
ah:
	if bi == 0 {
		goto ag
	}
	fs = *(*int32)(unsafe.Add(a, uint32(u)+88))
	au = fs
ai:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = b7
	if au == b7 {
		goto x
	}
	av = au
	goto a9
bb:
	b0 = 0
	goto bc
bd:
	b1 = 0
	goto be
bf:
	fk = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+84))
	if -1 < fl {
		goto n
	}
	if -1 < b2 {
		goto n
	}
	fm = *(*int32)(unsafe.Add(a, uint32(K)+84))
	if fm&1073741824 == 0 {
		goto n
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if fn&64 == 0 {
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(K)+172))
	if bf == 0 {
		goto bg
	}
	fo = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if 1 <= b3 {
		goto bh
	}
	k = h
	l = bZ
	n = fo + 4445
	goto a
n:
	fr = m.Env.PyErr_GivenExceptionMatches(m, K, w)
	a = m.M
	bi = fr
	goto ah
bg:
	bh = K
bi:
	if bh == 0 {
		goto bj
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(bh)+128))
	if b6 != w {
		bh = b6
		goto bi
	}
	au = ad
	goto ai
bh:
	bg = bf + 16
	b4 = b3
bk:
	fp = *(*int32)(unsafe.Add(a, uint32(bg)))
	if fp == w {
		au = ad
		goto ai
	}
	b5 = b4 + -1
	if b5 != 0 {
		bg = bg + 4
		b4 = b5
		goto bk
	}
	goto ag
bj:
	fq = m.G24
	bi = base.B2i32(w == fq)
	goto ah
ba:
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(cf <= 1073741823) {
		p = h
		goto c
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cg
	if cg != 0 {
		p = h
		goto c
	}
	ei = h
	goto ae
aN:
	T = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ch {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ch + 1
bl:
	ci = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ci {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ci + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	bj = 3
	bk = b + 64
	cj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cj {
		y = ae
		L = T
		ax = bk
		ay = bj
		goto q
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ck
	if ck != 0 {
		y = ae
		L = T
		ax = bk
		ay = bj
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	y = ae
	L = T
	ax = bk
	ay = bj
	goto q
aO:
	cq = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cq {
		goto aj
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cr
	if cr != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	U = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(U)+92))
	bl = fw
bn:
	N = *(*int32)(unsafe.Add(a, uint32(bl)))
	if N == 0 {
		goto bo
	}
	fx = m.G5
	if N != fx {
		goto bp
	}
bo:
	cs = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if cs != 0 {
		bl = cs
		goto bn
	}
	bm = 0
	az = bm
	i = bm
	j = bm
bq:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cv
	cw = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[57])))
	bo = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[58])))
	fA = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fz, bo, fA)
	a = m.M
	if ag == cv {
		goto br
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cx {
		o = ag
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cx + 1
	o = ag
ak:
	fE = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[69])))
	fF = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(fF)+72))
	if cB == 0 {
		goto bs
	}
	fG = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, o, cA)
	a = m.M
	q = fG
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	if q == 0 {
		goto bu
	}
	cC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cC {
		goto al
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cD
	if cD != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
al:
	fI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fJ = m.G12
	if fI == fJ {
		goto bv
	}
	z = 0
	O = q
	aA = bM
	aB = -2147483646
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	cI = 0
	ah = Fn3456(m, O, aA, aB, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ah
	if z == cI {
		goto B
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cJ {
		goto B
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cK
	if cK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cL {
		goto am
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cM
	if cM != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
am:
	if ah == 0 {
		goto bw
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cN {
		goto an
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cO
	if cO != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cP {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cP + 1
bx:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cQ
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	X = m.Env.PyObject_VectorcallMethod(m, fL, b+64, int32(-2147483647), cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cR {
		goto ao
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cS
	if cS != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if X != 0 {
		goto by
	}
	t = 1389
e:
	dH = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = az
	if aM == 0 {
		goto C
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dI {
		goto C
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dJ
	if dJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
C:
	if i == 0 {
		goto D
	}
	dK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dK {
		goto D
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dL
	if dL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	ge = m.G1
	if j != 0 {
		goto bz
	}
	k = c
	l = t
	n = ge + 4445
	goto a
bp:
	ct = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ct {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ct + 1
bA:
	bn = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cu {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cu + 1
bB:
	fy = m.Env.PyException_GetTraceback(m, N)
	a = m.M
	az = N
	i = bn
	j = fy
	goto bq
bz:
	gf = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if d9 <= 1073741823 {
		goto bC
	}
	k = c
	l = t
	n = gf + 4445
	goto a
bD:
	dM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dM {
		goto ap
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dN
	if dN != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ap:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aN == 0 {
		goto E
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dO {
		goto E
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dP
	if dP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dQ {
		goto aq
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dR
	if dR != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aq:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dS
	aO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aO == dS {
		goto F
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dT {
		goto F
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dU
	if dU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
F:
	dV = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = az
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dW
	if aP == dW {
		goto G
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dX {
		goto G
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dY
	if dY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
G:
	if i == 0 {
		goto H
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dZ {
		goto H
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d0
	if d0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	if j == 0 {
		goto I
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d1 {
		goto I
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d2
	if d2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	if e == 0 {
		goto J
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d3 {
		goto J
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d4
	if d4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	if v == 0 {
		goto K
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d5 {
		goto K
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d6
	if d6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	if f == 0 {
		p = c
		goto c
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d7 {
		p = c
		goto c
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d8
	if d8 == 0 {
		ei = c
		goto ae
	}
	p = c
	goto c
b:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(U)+88))
	fM = m.G42
	aH = 1384
	if dl == dk {
		t = aH
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	A = *(*int32)(unsafe.Add(a, uint32(fM)))
	if P == A {
		goto L
	}
	fN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(fN)+84))
	if dm&67108864 == 0 {
		goto bE
	}
	fO = Fn3462(m, P, A)
	a = m.M
	bu = fO
ar:
	if bu == 0 {
		t = aH
		goto e
	}
L:
	dr = m.G1
	Fn3445(m, dr+58101, 1384, dr+4445)
	a = m.M
	Fn3446(m, U, b+124, b+116, b+120)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ds = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ds {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ds + 1
bF:
	fW = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[71])))
	fX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	du = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if du == 0 {
		goto bG
	}
	fY = m.T0[du].(func(*base.Module, int32, int32) int32)(m, g, dt)
	a = m.M
	B = fY
bH:
	bv = 1386
	if B != 0 {
		goto bI
	}
	dv = 0
	aI = dv
	aJ = bv
	aK = dv
M:
	aL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	Fn3426(m, aI)
	a = m.M
	Fn3426(m, aK)
	a = m.M
	Fn3687(m, aL, b+100, b+96, b+92)
	a = m.M
	Fn3446(m, aL, b+112, b+108, b+104)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dF {
		goto as
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dG
	if dG != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
as:
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ga = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn3447(m, aL, f8, f9, ga)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn3484(m, aL, gb, gc, gd)
	a = m.M
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	t = aJ
	goto e
bu:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < di {
		goto b
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dj
	if dj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
bw:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = db
	aF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aF == db {
		goto N
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dc {
		goto N
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dd
	if dd != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
N:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = de
	aG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aG == de {
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < df {
		goto b
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dg
	if dg != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto b
at:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aE == 0 {
		goto O
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c8 {
		goto O
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = c9
	if c9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
O:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = da
	goto b
br:
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy == 0 {
		goto bJ
	}
	fB = m.G22
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_GivenExceptionMatches(m, cy, fC)
	a = m.M
	if fD == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	cz = Fn3464(m, bo)
	a = m.M
	if cz == 0 {
		goto at
	}
	o = cz
	goto ak
bs:
	fH = m.Env.PyObject_GetAttr(m, o, cA)
	a = m.M
	q = fH
	goto bt
bv:
	V = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	W = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cE {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cE + 1
bK:
	cF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cF {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cF + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	bp = 3
	bq = b + 64
	cG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cG {
		z = V
		O = W
		aA = bq
		aB = bp
		goto A
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cH
	if cH != 0 {
		z = V
		O = W
		aA = bq
		aB = bp
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	z = V
	O = W
	aA = bq
	aB = bp
	goto A
by:
	cT = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = az
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cU
	if aC == cU {
		goto P
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cV {
		goto P
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cW
	if cW != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
P:
	if i == 0 {
		goto Q
	}
	cX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cX {
		goto Q
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cY
	if cY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Q:
	if j == 0 {
		goto R
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cZ {
		goto R
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c0
	if c0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	c1 = *(*int32)(unsafe.Add(a, uint32(u)+92))
	aD = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = v
	if aD == 0 {
		goto S
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < c2 {
		goto S
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = c3
	if c3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
S:
	if e == 0 {
		goto T
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c4 {
		goto T
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c5
	if c5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	if f == 0 {
		an = X
		ao = b
		ab = c
		goto m
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c6 {
		an = X
		ao = b
		ab = c
		goto m
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c7
	if c7 != 0 {
		an = X
		ao = b
		ab = c
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	an = X
	ao = b
	ab = c
	goto m
bE:
	fP = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+84))
	if -1 < fQ {
		goto o
	}
	if -1 < dm {
		goto o
	}
	fR = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if fR&1073741824 == 0 {
		goto o
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(A)+87)))
	if fS&64 == 0 {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(P)+172))
	if br == 0 {
		goto bM
	}
	dn = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if dn < 1 {
		t = aH
		goto e
	}
	bs = br + 16
	do = dn
bN:
	fT = *(*int32)(unsafe.Add(a, uint32(bs)))
	if fT == A {
		goto L
	}
	dp = do + -1
	if dp == 0 {
		t = aH
		goto e
	}
	bs = bs + 4
	do = dp
	goto bN
o:
	fV = m.Env.PyErr_GivenExceptionMatches(m, P, A)
	a = m.M
	bu = fV
	goto ar
bM:
	bt = P
bO:
	if bt == 0 {
		goto bP
	}
	dq = *(*int32)(unsafe.Add(a, uint32(bt)+128))
	if dq != A {
		bt = dq
		goto bO
	}
	goto L
bP:
	fU = m.G24
	bu = base.B2i32(A == fU)
	goto ar
bG:
	fZ = m.Env.PyObject_GetAttr(m, g, dt)
	a = m.M
	B = fZ
	goto bH
bI:
	dw = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[57])))
	bw = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[72])))
	f1 = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, f0, bw, f1)
	a = m.M
	if ai == 0 {
		goto bQ
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dx {
		Q = ai
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dx + 1
	Q = ai
au:
	dA = Fn3686(m, B, Q)
	a = m.M
	if dA < 0 {
		aI = Q
		aJ = bv
		aK = B
		goto M
	}
	dB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dB {
		goto av
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dC
	if dC != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
av:
	dD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dD {
		goto aw
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dE
	if dE != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aw:
	if dA == 0 {
		goto bD
	}
	f5 = m.Env.PyThreadState_Get(m)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn3484(m, f5, f6, g, f7)
	a = m.M
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
	aI = aj
	aJ = 1387
	aK = aj
	goto M
bQ:
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		goto bR
	}
	f2 = m.G22
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_GivenExceptionMatches(m, dy, f3)
	a = m.M
	if f4 == 0 {
		goto bS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	dz = Fn3464(m, bw)
	a = m.M
	if dz != 0 {
		Q = dz
		goto au
	}
bS:
	aI = 0
	aJ = bv
	aK = B
	goto M
bC:
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ea
	gg = m.G1
	if ea != 0 {
		k = c
		l = t
		n = gg + 4445
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	gh = m.G1
	k = c
	l = t
	n = gh + 4445
	goto a
a2:
	ex = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ex {
		goto ax
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ey
	if ey != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ez = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ez {
		I = D
		r = b
		goto l
	}
	eA = ez + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = eA
	by = eA
	aU = D
	aV = b
	bz = D
	goto aP
}
func Fn4074(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, fj, b, c, fk, fl, bL, fm, fn, fo, W, a4, bM, fp, bN, fq int32
	var bO, n, bP, y, a5, bQ, bR, a6, ap, a7, fr, fs, a8, bS, aq, bT int32
	var bU, O, bV, ft, fu, fv, F, bW, bX, fw, a9, fx, fy, bY, bZ, fz int32
	var ba, b0, fA, b1, b2, b3, bb, b4, b5, b6, b7, bc, P, bd, fB, b8 int32
	var fC, fD, fE, be, ar, b9, ca, cb, as, fF, fG, cc, fH, cd, at, ce int32
	var cf, cg, au, ch, ci, cj, av, ck, cl, X, fI, fJ, fK, fL, cm, cn int32
	var k, bf, co, fM, cp, bg, cq, fN, cr, bh, cs, fO, ct, Y, cu, aw int32
	var cv, fP, fQ, cw, cx, fR, bi, G, fS, cy, bj, cz, bk, cA, fT, H int32
	var h, i, I, cB, cC, fU, fV, g, cD, cE, cF, cG, fW, fX, cH, cI int32
	var cJ, ax, cK, fY, cL, fZ, bl, ay, az, aA, cM, aB, o, Z, p, f0 int32
	var f1, cN, f2, bm, cO, bn, cP, bo, cQ, bp, cR, bq, cS, f3, f4, f5 int32
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, aa, f6, f7, f8, f9, c3 int32
	var c4, Q, br, c5, ga, c6, bs, c7, gb, c8, bt, c9, gc, da, aC, db int32
	var dc, dd, R, aD, de, df, gd, dg, bu, ge, dh, gf, gg, f, di, gh int32
	var gi, J, dj, gj, gk, t, dk, dl, dm, dn, do, dp, gl, gm, gn, gp int32
	var dq, dr, ds, dt, du, dv, dw, ab, gq, gr, gs, gt, dx, gu, dy, bv int32
	var gv, dz, gw, gx, u, ac, dA, aE, dB, gy, gz, dC, dD, dE, aF, ad int32
	var dF, aG, dG, gA, gB, bw, gC, dH, bx, gD, dI, gE, gF, v, dJ, ae int32
	var dK, aH, dL, gG, gH, aI, by, dM, dN, dO, dP, dQ, dR, gI, af, ag int32
	var dS, dT, aJ, K, aK, dU, dV, q, dW, aL, dX, dY, dZ, d0, gJ, L int32
	var C, gK, d1, gL, gM, gN, gO, gP, bz, d2, d3, bA, gQ, d4, bB, d5 int32
	var gR, gS, bC, d6, S, d7, aM, gT, d8, gU, D, gV, gW, ah, ai, d9 int32
	var ea, bD, eb, ec, E, aN, N, aO, gX, ed, aP, ee, ef, eg, eh, ei int32
	var ej, aj, gY, gZ, g0, g1, ek, el, ak, em, g2, en, g3, g4, g5, T int32
	var g6, g7, eo, ep, bE, eq, er, bF, es, et, eu, ev, ew, aQ, ex, ey int32
	var ez, aR, eA, eB, eC, eD, eE, eF, eG, g8, eH, U, z, eI, A, bG int32
	var g9, eJ, eK, bH, eL, al, eM, bI, eN, am, an, eO, bJ, eP, eQ, eR int32
	var eS, aS, eT, eU, eV, eW, eX, eY, V, aT, aU, ha, hb, aV, eZ, e0 int32
	var e1, e2, e3, e4, l, r, e5, aW, e6, e7, e8, e9, fa, fb, d, e int32
	var aX, fc, fd, s, w, j, x, aY, fe, ff, aZ, fg, fh, bK, hc, fi int32
	var ao, a0, a1, a2, a3 int32
	_ = hb
	B = 0
	fj = m.G0
	b = fj - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fk {
	case 0:
		goto aN
	case 1:
		goto aO
	case 2:
		goto aP
	default:
		a2 = b
		a3 = B
	}
m:
	m.G0 = a2 + 32
	return a3
f:
	*(*int32)(unsafe.Add(a, uint32(ao)+56)) = -1
	Fn3933(m, ao)
	a = m.M
	a2 = a0
	a3 = a1
	goto m
b:
	aY = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if aY == 0 {
		goto n
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fe {
		goto n
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ff
	if ff != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
n:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if aZ == 0 {
		goto o
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fg {
		goto o
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fh
	if fh != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
o:
	bK = 0
	hc = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if hc == bK {
		ao = s
		a0 = j
		a1 = bK
		goto f
	}
	fi = m.G1
	Fn4029(m)
	a = m.M
	Fn3922(m, fi+52755, x, fi+2454)
	a = m.M
	ao = s
	a0 = j
	a1 = bK
	goto f
a:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aX == 0 {
		s = l0
		w = d
		j = b
		x = e
		goto b
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fc {
		s = l0
		w = d
		j = b
		x = e
		goto b
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fd
	if fd != 0 {
		s = l0
		w = d
		j = b
		x = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	s = l0
	w = d
	j = b
	x = e
	goto b
U:
	bc = b6
	P = b7
V:
	switch bc {
	case 0:
		goto aQ
	default:
	}
	gI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	eH = gI
aR:
	bc = 0
	P = eH
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	d = l1
	e = bP
	goto a
X:
	b6 = 1
	b7 = B
	goto U
aP:
	if l2 != 0 {
		goto aS
	}
	d = l1
	e = 371
	goto a
aO:
	if l2 != 0 {
		goto X
	}
	d = l1
	e = 349
	goto a
aN:
	fl = m.G5
	if l2 == fl {
		goto aT
	}
	bL = 343
	if l2 == 0 {
		d = l1
		e = bL
		goto a
	}
	fm = m.G1
	fn = m.G15
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	m.Env.PyErr_SetString(m, fo, fm+36494)
	a = m.M
	d = l1
	e = bL
	goto a
aT:
	W = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	if W == 0 {
		s = l0
		w = l1
		j = b
		x = 345
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bM = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bM {
		bN = a4
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bM + 1
	fp = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bN = fp
aU:
	fq = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(fq))) = bN
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = W
	b6 = 0
	b7 = W
	goto U
aS:
	bO = 0
	n = m.Env.PyList_New(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	bP = 372
	if n == bO {
		d = l1
		e = bP
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		bR = a5
		goto aV
	}
	bQ = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = bQ
	bR = bQ
aV:
	a6 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if a6 < 1 {
		ba = bR
		goto aW
	}
	ap = a6
	a7 = a6<<2 + -4
aX:
	fr = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if fr < ap {
		goto aY
	}
	fs = *(*int32)(unsafe.Add(a, uint32(y)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(fs+a7)))
	bS = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bS {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bS + 1
aZ:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a8
	if aq == 0 {
		goto p
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bT {
		goto p
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bU
	if bU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
p:
	O = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bV {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bV + 1
a0:
	ft = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ft
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	F = m.Env.PyObject_VectorcallMethod(m, fv, b, int32(-2147483646), int32(0))
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bW {
		goto Y
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bX
	if bX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Y:
	if F == 0 {
		goto W
	}
	fw = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fw <= a9 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = a9 + 1
	fx = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(fx+a9<<2))) = F
a2:
	if 1 < uint32(ap) {
		ap = ap + -1
		a7 = a7 + -4
		goto aX
	}
aY:
	fz = *(*int32)(unsafe.Add(a, uint32(y)))
	ba = fz
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if 1073741823 < ba {
		goto Z
	}
	b0 = ba + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b0
	if b0 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Z:
	fA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	b1 = m.Env.PyNumber_InPlaceAdd(m, fA, n)
	a = m.M
	if b1 != 0 {
		goto a3
	}
	s = l0
	w = l1
	j = b
	x = 372
	goto b
a1:
	fy = m.Env.PyList_Append(m, n, F)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bY {
		goto aa
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bZ
	if bZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aa:
	if fy != 0 {
		goto W
	}
	goto a2
a3:
	b2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b2 {
		goto ab
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b3
	if b3 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ab:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < b4 {
		goto ac
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = b5
	if b5 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto X
c:
	e5 = *(*int32)(unsafe.Add(a, uint32(l)+92))
	aW = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = H
	if aW == 0 {
		goto q
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < e6 {
		goto q
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = e7
	if e7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
q:
	if h == 0 {
		goto r
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e8 {
		goto r
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = e9
	if e9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if i == 0 {
		d = l
		e = r
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fa {
		d = l
		e = r
		goto a
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fb
	if fb != 0 {
		d = l
		e = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = l
	e = r
	goto a
s:
	z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(z)+92))
	A = *(*int32)(unsafe.Add(a, uint32(eI)))
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(eI))) = bG
	if A == bG {
		goto a4
	}
	g9 = m.G5
	if A != g9 {
		goto a5
	}
a4:
	if A == 0 {
		goto t
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eJ {
		goto t
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eK
	if eK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	eN = 0
	am = eN
	an = eN
	eO = bG
a6:
	Fn4030(m, z, b+16, b+12, b+8)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eP = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eP {
		goto ad
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eQ
	if eQ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
ad:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(z)+92))
	aS = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eO
	if aS == eR {
		goto u
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eT {
		goto u
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eU
	if eU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
u:
	if an == 0 {
		goto v
	}
	eV = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eV {
		goto v
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eW
	if eW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
v:
	if am == 0 {
		goto w
	}
	eX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eX {
		goto w
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eY
	if eY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
w:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aU == 0 {
		goto ae
	}
	ha = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	if ha == V {
		goto ae
	}
	hb = m.Env.PyException_SetTraceback(m, aU, V)
	a = m.M
ae:
	aV = *(*int32)(unsafe.Add(a, uint32(z)+88))
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = aU
	if aV == 0 {
		goto x
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eZ {
		goto x
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = e0
	if e0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
x:
	if aT == 0 {
		goto y
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < e1 {
		goto y
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = e2
	if e2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
y:
	if V == 0 {
		l = z
		r = U
		goto c
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < e3 {
		l = z
		r = U
		goto c
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = e4
	if e4 != 0 {
		l = z
		r = U
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	l = z
	r = U
	goto c
a7:
	U = 366
	goto s
g:
	bc = 1
	goto V
d:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dW
	aL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aL == dW {
		goto z
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dX {
		goto z
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dY
	if dY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
z:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	gJ = m.G42
	if d0 == dZ {
		l = l1
		r = q
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if L == C {
		goto A
	}
	gK = *(*int32)(unsafe.Add(a, uint32(C)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(gK)+84))
	if d1&67108864 == 0 {
		goto a8
	}
	gL = Fn4056(m, L, C)
	a = m.M
	bC = gL
af:
	if bC == 0 {
		l = l1
		r = q
		goto c
	}
A:
	d6 = m.G1
	Fn3922(m, d6+52709, q, d6+2454)
	a = m.M
	Fn4030(m, l1, b+24, b+28, b+20)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d7 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = d7 + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = S
	aM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gT = m.G5
	if aM == gT {
		goto h
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d8 {
		D = aM
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = d8 + 1
	gU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	D = gU
ba:
	gV = *(*int32)(unsafe.Add(a, uint32(D)+4))
	gW = m.G12
	if gV == gW {
		goto bb
	}
	E = 0
	aN = b + 4
	N = D
	aO = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	gX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gX
	ed = 0
	aP = Fn3921(m, N, aN, aO, ed)
	a = m.M
	if E == ed {
		goto C
	}
	ee = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ee {
		goto C
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ef
	if ef != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	eg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eg {
		goto ag
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eh
	if eh != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ag:
	if aP != 0 {
		goto bc
	}
	U = 365
	goto s
i:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aK == 0 {
		q = K
		goto d
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dU {
		q = K
		goto d
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dV
	if dV != 0 {
		q = K
		goto d
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	q = K
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	K = aJ
	goto i
D:
	dS = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dS {
		aJ = ag
		goto j
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dT
	if dT != 0 {
		aJ = ag
		goto j
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	aJ = ag
	goto j
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	K = 356
	goto i
aQ:
	bd = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if bd == 0 {
		goto bd
	}
	fB = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if bd <= fB>>1 {
		goto be
	}
	b8 = bd + -1
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = b8
	fC = *(*int32)(unsafe.Add(a, uint32(P)+12))
	fD = *(*int32)(unsafe.Add(a, uint32(fC+b8<<2)))
	be = fD
bf:
	if be != 0 {
		goto bg
	}
	s = l0
	w = l1
	j = b
	x = 347
	goto b
bd:
	dP = m.G5
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < dQ {
		ao = l0
		a0 = b
		a1 = dP
		goto f
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(dR))) = dQ + 1
	ao = l0
	a0 = b
	a1 = dR
	goto f
be:
	fE = Fn4075(m, P)
	a = m.M
	be = fE
	goto bf
bg:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = be
	if ar == 0 {
		goto E
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b9 {
		goto E
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ca
	if ca != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
E:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cb
	as = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fF = *(*int32)(unsafe.Add(a, uint32(as)+4))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(fF)+87)))
	if fG&4 == cb {
		goto bh
	}
	cc = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cc {
		cd = as
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cc + 1
	fH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cd = fH
bi:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if at == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ce {
		goto F
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cf
	if cf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	a2 = b
	a3 = cd
	goto m
bh:
	cg = m.Env.PyList_New(m, int32(0))
	a = m.M
	if cg == 0 {
		s = l0
		w = l1
		j = b
		x = 351
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cg
	if au == 0 {
		goto G
	}
	ch = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ch {
		goto G
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ci
	if ci != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
G:
	cj = m.Env.PyList_New(m, int32(0))
	a = m.M
	if cj == 0 {
		s = l0
		w = l1
		j = b
		x = 352
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cj
	if av == 0 {
		goto H
	}
	ck = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ck {
		goto H
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cl
	if cl != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fI = m.G18
	if X == fI {
		goto ai
	}
	fJ = m.G17
	if X == fJ {
		goto ai
	}
	fK = m.G5
	if X != fK {
		goto bj
	}
ai:
	fL = m.G18
	cn = base.B2i32(X == fL)
bk:
	if cn != 0 {
		goto k
	}
	k = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k != 0 {
		goto bl
	}
	s = l0
	w = l1
	j = b
	x = 354
	goto b
aj:
	I = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	cB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cB {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cB + 1
bm:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cC
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	g = m.Env.PyObject_VectorcallMethod(m, fV, b, int32(-2147483647), cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	cD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cD {
		goto ak
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cE
	if cE != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ak:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cF
	if g == cF {
		goto ah
	}
	cG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fW = m.G14
	if cG == fW {
		goto bn
	}
	fX = m.G13
	if cG != fX {
		goto bo
	}
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if cH <= 1073741823 {
		goto bp
	}
	aB = 0
	o = g
	Z = 0
I:
	p = aB
e:
	if Z != 0 {
		goto bq
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f1 = m.G14
	cN = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if f0 != f1 {
		goto br
	}
	if cN <= p {
		goto al
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(f2+p<<2)))
	cO = *(*int32)(unsafe.Add(a, uint32(bm)))
	if cO < 1073741824 {
		bo = bm
		cQ = cO
		goto am
	}
	bp = bm
an:
	dd = bp
	R = p + 1
bs:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dd
	if aD == 0 {
		goto J
	}
	de = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < de {
		goto J
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = df
	if df != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
J:
	gd = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[75])))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(ge)+72))
	if dh == 0 {
		goto bt
	}
	gf = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, bu, dg)
	a = m.M
	f = gf
bu:
	if f != 0 {
		goto bv
	}
	bw = 357
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	aJ = bw
	goto j
bw:
	cz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cz {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cz + 1
bx:
	bk = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cA {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cA + 1
by:
	fT = m.Env.PyException_GetTraceback(m, G)
	a = m.M
	H = G
	h = bk
	i = fT
	goto aj
bz:
	d = l1
	e = 354
	goto a
k:
	fR = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bi = fR
bA:
	G = *(*int32)(unsafe.Add(a, uint32(bi)))
	if G == 0 {
		goto bB
	}
	fS = m.G5
	if G != fS {
		goto bw
	}
bB:
	cy = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if cy != 0 {
		bi = cy
		goto bA
	}
	bj = 0
	H = bj
	h = bj
	i = bj
	goto aj
bl:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+36))
	co = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < co {
		cp = bf
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = co + 1
	fM = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cp = fM
bC:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cp
	bg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cq {
		cr = bg
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cq + 1
	fN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cr = fN
bD:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = cr
	bh = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cs {
		ct = bh
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cs + 1
	fO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ct = fO
bE:
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ct
	Y = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cu = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if cu <= aw {
		goto ap
	}
	if aw <= cu>>1 {
		goto ap
	}
	cv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cv {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cv + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = aw + 1
	fP = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(fP+aw<<2))) = k
bG:
	cw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cw {
		goto k
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cx
	if cx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto k
bH:
	d = l1
	e = 353
	goto a
bj:
	cm = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	if cm < 0 {
		goto bH
	}
	cn = cm
	goto bk
ap:
	fQ = m.Env.PyList_Append(m, Y, k)
	a = m.M
	if fQ == -1 {
		goto bz
	}
	goto bG
aq:
	if 1073741823 < bl {
		aB = ay
		o = az
		Z = aA
		goto I
	}
	cM = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cM
	if cM != 0 {
		aB = ay
		o = az
		Z = aA
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aB = ay
	o = az
	Z = aA
	goto I
bo:
	ax = m.Env.PyObject_GetIter(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax
	cK = 356
	if ax == 0 {
		af = g
		ag = cK
		goto D
	}
	fY = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(fY)+112))
	if cL == 0 {
		af = g
		ag = cK
		goto D
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(g)))
	bl = fZ
	ay = -1
	az = ax
	aA = cL
	goto aq
bp:
	cI = cH + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cI
	cJ = 0
	bl = cI
	ay = cJ
	az = g
	aA = cJ
	goto aq
K:
	cU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cU {
		goto ar
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cV
	if cV != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ar:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cW
	if h == cW {
		goto L
	}
	cX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cX {
		goto L
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cY
	if cY != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	if H == 0 {
		goto M
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cZ {
		goto M
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c0
	if c0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	if i == 0 {
		goto N
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c1 {
		goto N
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c2
	if c2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+48))
	f6 = m.G18
	if aa == f6 {
		goto as
	}
	f7 = m.G17
	if aa == f7 {
		goto as
	}
	f8 = m.G5
	if aa != f8 {
		goto bI
	}
as:
	f9 = m.G18
	c4 = base.B2i32(aa == f9)
bJ:
	if c4 == 0 {
		goto g
	}
	Q = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	if Q != 0 {
		goto bK
	}
	d = l1
	e = 371
	goto a
al:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cT
	goto K
bq:
	cR = m.T0[Z].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if cR != 0 {
		dd = cR
		R = p
		goto bs
	}
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bq
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == bq {
		goto K
	}
	f3 = m.G25
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = Fn3944(m, cS, f4)
	a = m.M
	if f5 == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
am:
	*(*int32)(unsafe.Add(a, uint32(bo))) = cQ + 1
	bp = bo
	goto an
br:
	if cN <= p {
		goto al
	}
	bn = *(*int32)(unsafe.Add(a, uint32(o+16+p<<2)))
	cP = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cP {
		bp = bn
		goto an
	}
	bo = bn
	cQ = cP
	goto am
bK:
	br = *(*int32)(unsafe.Add(a, uint32(c)+36))
	c5 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < c5 {
		c6 = br
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = c5 + 1
	ga = *(*int32)(unsafe.Add(a, uint32(c)+36))
	c6 = ga
bL:
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = c6
	bs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < c7 {
		c8 = bs
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = c7 + 1
	gb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c8 = gb
bM:
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = c8
	bt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	c9 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < c9 {
		da = bt
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = c9 + 1
	gc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	da = gc
bN:
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = da
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aC == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	db = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < db {
		goto O
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dc
	if dc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	a2 = b
	a3 = Q
	goto m
bO:
	d = l1
	e = 370
	goto a
bI:
	c3 = m.Env.PyObject_IsTrue(m, aa)
	a = m.M
	if c3 < 0 {
		goto bO
	}
	c4 = c3
	goto bJ
bt:
	gg = m.Env.PyObject_GetAttr(m, bu, dg)
	a = m.M
	f = gg
	goto bu
at:
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
	p = R
	goto e
au:
	dM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dM {
		p = R
		goto e
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dN
	if dN != 0 {
		p = R
		goto e
	}
	dO = v
	goto at
P:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aI
	af = aI
	ag = by
	goto D
bP:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if dK <= aH {
		goto av
	}
	if aH <= dK>>1 {
		goto av
	}
	dL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dL {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dL + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aH + 1
	gG = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(gG+aH<<2))) = v
	goto au
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	q = dJ
	goto d
Q:
	gC = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[76])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gD = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(gD)+72))
	if dI == 0 {
		goto bR
	}
	gE = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, bx, dH)
	a = m.M
	v = gE
bS:
	if v != 0 {
		goto bP
	}
	dJ = 360
	goto aw
bv:
	di = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < di {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = di + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	gh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gh
	gi = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[77])))
	if J == 0 {
		goto bU
	}
	dj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dj {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = dj + 1
bV:
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[78])))
	t = m.Env.PyObject_VectorcallMethod(m, gk, b, int32(-2147483647), J)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dk {
		goto ax
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dl
	if dl != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ax:
	dm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dm {
		goto ay
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dn
	if dn != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ay:
	do = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < do {
		goto az
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dp
	if dp != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
az:
	if t != 0 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	q = 357
	goto d
aA:
	dv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dv {
		goto aB
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dw
	if dw != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aB:
	if du == 0 {
		goto bX
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gq = m.G18
	if ab == gq {
		goto aC
	}
	gr = m.G17
	if ab == gr {
		goto aC
	}
	gs = m.G5
	if ab != gs {
		goto bY
	}
aC:
	gt = m.G18
	dE = base.B2i32(ab == gt)
bZ:
	if dE != 0 {
		goto Q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dF = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if dF <= aG {
		goto aD
	}
	if aG <= dF>>1 {
		goto aD
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dG {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dG + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aG + 1
	gA = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(gA+aG<<2))) = aF
	goto Q
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	dr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dr {
		q = 357
		goto d
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ds
	dt = 357
	if ds != 0 {
		K = dt
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = dt
	goto i
bW:
	gl = m.G18
	if t == gl {
		goto aE
	}
	gm = m.G17
	if t == gm {
		goto aE
	}
	gn = m.G5
	if t != gn {
		goto b1
	}
aE:
	gp = m.G18
	du = base.B2i32(t == gp)
	goto aA
b1:
	dq = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= dq {
		du = dq
		goto aA
	}
	aI = t
	by = 357
	goto P
bX:
	gu = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[76])))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(gv)+72))
	if dz == 0 {
		goto b2
	}
	gw = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, bv, dy)
	a = m.M
	u = gw
b3:
	if u != 0 {
		goto b4
	}
	dJ = 362
	goto aw
bY:
	dx = m.Env.PyObject_IsTrue(m, ab)
	a = m.M
	if 0 <= dx {
		dE = dx
		goto bZ
	}
	bw = 358
	goto ao
b2:
	gx = m.Env.PyObject_GetAttr(m, bv, dy)
	a = m.M
	u = gx
	goto b3
b4:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dA = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if dA <= aE {
		goto aF
	}
	if aE <= dA>>1 {
		goto aF
	}
	dB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dB {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dB + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aE + 1
	gy = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(gy+aE<<2))) = u
b6:
	dC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dC {
		p = R
		goto e
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dD
	if dD != 0 {
		p = R
		goto e
	}
	dO = u
	goto at
aF:
	gz = m.Env.PyList_Append(m, ac, u)
	a = m.M
	if gz != -1 {
		goto b6
	}
	aI = u
	by = 362
	goto P
aD:
	gB = m.Env.PyList_Append(m, ad, aF)
	a = m.M
	if gB != -1 {
		goto Q
	}
	bw = 359
	goto ao
bR:
	gF = m.Env.PyObject_GetAttr(m, bx, dH)
	a = m.M
	v = gF
	goto bS
av:
	gH = m.Env.PyList_Append(m, ae, v)
	a = m.M
	if gH != -1 {
		goto au
	}
	aI = v
	by = 360
	goto P
a8:
	gM = *(*int32)(unsafe.Add(a, uint32(L)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+84))
	if -1 < gN {
		goto l
	}
	if -1 < d1 {
		goto l
	}
	gO = *(*int32)(unsafe.Add(a, uint32(L)+84))
	if gO&1073741824 == 0 {
		goto l
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(C)+87)))
	if gP&64 == 0 {
		goto l
	}
	bz = *(*int32)(unsafe.Add(a, uint32(L)+172))
	if bz == 0 {
		goto b7
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	if d2 < 1 {
		l = l1
		r = q
		goto c
	}
	d3 = d2
	bA = bz + 16
b8:
	gQ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if gQ == C {
		goto A
	}
	d4 = d3 + -1
	if d4 == 0 {
		l = l1
		r = q
		goto c
	}
	d3 = d4
	bA = bA + 4
	goto b8
l:
	gS = m.Env.PyErr_GivenExceptionMatches(m, L, C)
	a = m.M
	bC = gS
	goto af
b7:
	bB = L
b9:
	if bB == 0 {
		goto ca
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bB)+128))
	if d5 != C {
		bB = d5
		goto b9
	}
	goto A
ca:
	gR = m.G24
	bC = base.B2i32(C == gR)
	goto af
h:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gY = m.G18
	if aj == gY {
		goto aG
	}
	gZ = m.G17
	if aj == gZ {
		goto aG
	}
	g0 = m.G5
	if aj != g0 {
		goto cb
	}
aG:
	g1 = m.G18
	el = base.B2i32(aj == g1)
cc:
	if el != 0 {
		goto aH
	}
cd:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+40))
	em = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	g2 = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if em <= g2>>1 {
		goto ce
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = en
	g3 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3+en<<2)))
	T = g4
cf:
	if T != 0 {
		goto cg
	}
	U = 367
	goto s
bb:
	ah = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(D)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d9 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = d9 + 1
ch:
	ea = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ea {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ea + 1
ci:
	bD = 2
	eb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eb {
		E = ai
		aN = b
		N = ah
		aO = bD
		goto B
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ec
	if ec != 0 {
		E = ai
		aN = b
		N = ah
		aO = bD
		goto B
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	E = ai
	aN = b
	N = ah
	aO = bD
	goto B
bc:
	ei = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ei {
		goto h
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ej
	if ej != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	goto h
cb:
	ek = m.Env.PyObject_IsTrue(m, aj)
	a = m.M
	if ek < 0 {
		goto a7
	}
	el = ek
	goto cc
aH:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eq = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eq {
		goto aI
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = er
	if er != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	bF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	es = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < es {
		goto aJ
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = et
	if et != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	eu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eu {
		goto aK
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ev
	if ev != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aK:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ew
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aQ == ew {
		goto R
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ex {
		goto R
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ey
	if ey != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
R:
	ez = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aR = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = H
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eA
	if aR == eA {
		goto S
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eB {
		goto S
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eC
	if eC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
S:
	if h == 0 {
		goto T
	}
	eD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eD {
		goto T
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eE
	if eE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
T:
	if i == 0 {
		goto g
	}
	eF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eF {
		goto g
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eG
	if eG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	eH = g8
	goto aR
ce:
	g5 = Fn4075(m, ak)
	a = m.M
	T = g5
	goto cf
cg:
	g6 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+84))
	eo = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eo {
		goto aL
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ep
	if ep != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aL:
	if g7&67108864 == 0 {
		goto cd
	}
	goto aH
a5:
	bH = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eL {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eL + 1
cj:
	al = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if al != 0 {
		goto ck
	}
	bI = 0
aM:
	am = bI
	an = bH
	eO = A
	goto a6
ck:
	eM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eM {
		bI = al
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = eM + 1
	bI = al
	goto aM
}
func Fn4634(m *base.Module, l0 int32) int32 {
	a := m.M
	var eT, c, eU, bC, eV, eW, eX, bD, bE, aN, a4, bF, bG, bH, bI, bJ int32
	var bK, a5, eY, eZ, e0, e1, a6, bL, a7, bM, e2, bN, a8, e3, bO, e4 int32
	var bP, bQ, bR, bS, bT, bU, bV, a9, q, ao, bW, bX, ba, e5, e6, U int32
	var aO, H, e7, e8, bY, bZ, e9, b0, b1, bb, ap, fa, fb, bc, aP, bd int32
	var be, aQ, aR, bf, aS, bg, bh, fc, b2, b3, aT, fd, aU, b4, b5, fe int32
	var b6, b7, ff, aq, b8, fg, b9, fh, ca, fi, cb, fj, cc, cd, ce, bi int32
	var fk, fl, fm, cf, fn, cg, ar, ch, ci, cj, ck, fo, fp, cl, fq, fr int32
	var fs, ft, fu, bj, fv, fw, fx, fy, bk, fz, fA, cm, fB, fC, t, bl int32
	var fD, cn, co, fE, fF, fG, bm, fH, as, fI, r, bn, cp, cq, V, cr int32
	var W, cs, fJ, fK, fL, ct, cu, X, cv, fM, fN, fO, cw, cx, Y, cy int32
	var fP, fQ, fR, cz, cA, cB, cC, cD, fS, fT, I, cE, fU, cF, Z, cG int32
	var fV, fW, fX, cH, cI, cJ, cK, cL, fY, fZ, J, cM, f0, cN, aa, cO int32
	var f1, f2, f3, cP, cQ, cR, cS, aV, f4, f5, f6, f7, s, bo, cT, cU int32
	var ab, cV, ac, cW, f8, f9, ga, cX, cY, ad, cZ, gb, gc, gd, c0, c1 int32
	var ae, c2, ge, gf, gg, c3, c4, c5, c6, c7, gh, gi, at, gj, gk, af int32
	var c8, c9, da, db, gl, gm, gn, dc, dd, de, gp, gq, au, gr, gs, ag int32
	var df, dg, aW, dh, gt, gu, gv, di, dj, gw, gx, K, dk, gy, gz, ah int32
	var ai, dl, dm, dn, do, o, dp, dq, dr, ds, f, dt, du, dv, dw, g int32
	var bp, dx, gA, gB, b, dy, gC, gD, dz, dA, gE, gF, dB, dC, dD, gG int32
	var gH, dE, bq, av, u, dF, dG, gI, gJ, gK, dH, dI, gL, gM, gN, br int32
	var aw, gO, gP, gQ, gR, A, gS, ax, gT, gU, gV, dJ, gW, gX, dK, dL int32
	var dM, dN, aX, B, dO, dP, gY, gZ, g0, bs, ay, g1, g2, g3, g4, C int32
	var g5, az, g6, g7, g8, dQ, g9, ha, dR, dS, dT, dU, L, p, dV, dW int32
	var hb, hc, hd, dX, dY, he, hf, hg, dZ, d0, hh, hi, hj, d1, d2, hk int32
	var hl, hm, bt, aA, hn, ho, hp, hq, D, hr, aB, hs, ht, hu, d3, hv int32
	var hw, d4, d5, d6, d7, hx, hy, N, hz, d8, d9, hA, hB, hC, ea, eb int32
	var ec, ed, ee, ef, eg, eh, v, ei, bu, ej, hD, hE, hF, ek, el, hG int32
	var hH, hI, bv, aC, hJ, hK, hL, hM, E, hN, aD, em, en, hO, hP, hQ int32
	var eo, ep, aj, eq, er, hR, hS, hT, es, et, eu, w, x, y, z, ev int32
	var F, G, O, P, Q, ew, aE, aF, aG, aH, aI, i, j, k, h, l int32
	var n, ex, ey, aY, aZ, a0, a1, a2, ez, eA, aJ, aK, aL, aM, ak, al int32
	var am, an, eB, eC, R, S, T, eD, eE, eF, eG, eH, bw, bx, eI, eJ int32
	var hU, hV, hW, by, bz, eK, eL, eM, eN, d, e, hX, eO, hY, hZ, bA int32
	var eP, a3, h0, eQ, eR, h1, h2, h3, h4, h5, h6, eS, bB int32
	var h7 int64
	_, _, _, _, _, _ = e2, gS, g5, hr, hz, hN
	eT = m.G0
	c = eT - 256
	m.G0 = c
	eU = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[79])))
	if bC == 0 {
		goto ae
	}
	if bC != l0 {
		goto af
	}
	bB = 0
s:
	m.G0 = c + 256
	return bB
ae:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bD + 1
ag:
	bE = m.G1
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[79]))) = l0
	aN = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[80]))) = aN
	a4 = 0
	if aN != 0 {
		goto ah
	}
	d = a4
	e = 1
a:
	hX = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[79])))
	if eO == 0 {
		goto ai
	}
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[80])))
	if d^1|base.B2i32(hZ == 0) != 0 {
		a3 = eO
		goto aj
	}
	bA = m.G1
	Fn4649(m, bA+73865, e, bA+3620)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[79])))
	if eP == 0 {
		goto e
	}
	a3 = eP
aj:
	h0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[79]))) = 0
	eQ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eQ {
		goto e
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eR
	if eR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
e:
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[79])))
	if h6 != 0 {
		goto ak
	}
	eS = -1
al:
	bB = eS
	goto s
af:
	eV = m.G1
	eW = m.G6
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	m.Env.PyErr_SetString(m, eX, eV+123752)
	a = m.M
	bB = -1
	goto s
ah:
	bF = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bF {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bF + 1
am:
	bG = m.G1
	bH = m.Env.PyImport_AddModuleRef(m, bG+19590)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[81]))) = bH
	if bH == 0 {
		d = a4
		e = 1
		goto a
	}
	bI = m.G1
	bJ = m.Env.PyImport_AddModuleRef(m, bI+63221)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[82]))) = bJ
	if bJ == 0 {
		d = a4
		e = 1
		goto a
	}
	bK = 0
	a5 = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[79])))
	eZ = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[81])))
	e0 = m.Env.PyObject_SetAttrString(m, eY, a5+95542, eZ)
	a = m.M
	if !(bK <= e0) {
		d = bK
		e = 1
		goto a
	}
	e1 = m.G7
	a6 = *(*int32)(unsafe.Add(a, uint32(e1)))
	if a6&-65536 == 51314688 {
		goto an
	}
	bL = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(a6) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(a6)>>(uint(bL)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a7 + 73870
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a7 + 54148
	bM = c + 48
	e2 = m.Env.PyOS_snprintf(m, bM, int32(200), a7+72410, c+bL)
	a = m.M
	bN = 1
	a8 = 0
	e3 = m.Env.PyErr_WarnEx(m, a8, bM, bN)
	a = m.M
	if e3 < a8 {
		d = a8
		e = bN
		goto a
	}
an:
	bO = 0
	e4 = m.G1
	bP = m.Env.PyTuple_New(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[83]))) = bP
	if bP == 0 {
		d = bO
		e = 1
		goto a
	}
	bQ = 0
	bR = m.G1
	bS = m.Env.PyBytes_FromStringAndSize(m, bR+124857, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[84]))) = bS
	if bS == 0 {
		d = bQ
		e = 1
		goto a
	}
	bT = 0
	bU = m.G1
	bV = m.Env.PyUnicode_FromStringAndSize(m, bU+124857, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[85]))) = bV
	if bV == 0 {
		d = bT
		e = 1
		goto a
	}
	a9 = 0
	q = m.Env.PyBytes_FromStringAndSize(m, a9, int32(1569))
	a = m.M
	if q == a9 {
		d = a9
		e = 1
		goto a
	}
	ao = q + 16
	bW = 0
	bX = bW
	ba = bW
ao:
	e5 = m.G1
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(e5+343424+ba))))
	U = bX
	aO = e6 | 65280
	H = ba + 1
ap:
	if aO&1 == 0 {
		goto aq
	}
	e7 = m.G1
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(e7+343424+H))))
	*(*uint8)(unsafe.Add(a, uint32(ao+U))) = uint8(e8)
	bY = 1
	aQ = U + bY
	aR = H + bY
ar:
	if 1569 <= uint32(aQ) {
		goto as
	}
	if aO&512 == 0 {
		bX = aQ
		ba = aR
		goto ao
	}
	U = aQ
	aO = int32(uint32(aO) >> 1)
	H = aR
	goto ap
as:
	if aR != 1133 {
		goto at
	}
	bf = 0
	aS = bf
	bg = bf
	bh = bf
au:
	fc = m.G1
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(fc+343088+aS))))
	b3 = 0
	aT = m.Env.PyUnicode_DecodeUTF8(m, ao+bg, b2, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aT
	if aT == b3 {
		aU = aT
		goto t
	}
	if uint32(bh) < 21 {
		aU = aT
		goto t
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aU = fd
t:
	if aU != 0 {
		goto av
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b4 {
		goto m
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b5
	if b5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	d = 0
	e = 1
	goto a
aq:
	bZ = H + 2
	e9 = m.G1
	b0 = e9 + 343424 + H
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(b0))))
	bb = b1 & 255
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b0+1))))
	if b1 <= -1 {
		goto aw
	}
	bc = bZ
	aP = ap
	bd = bb
u:
	be = aP + 3
	if be == 0 {
		goto ax
	}
	base.MemoryCopy(m, ao+U, ao+(U-(bd+aP))+-3, be)
ax:
	aQ = be + U
	aR = bc
	goto ar
aw:
	if !(base.I32_extend8_s(ap) < 0) {
		bc = bZ
		aP = ap & 31
		bd = ap<<2&384 + bb
		goto u
	}
	fa = m.G1
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(fa+343424+H+2))))
	bc = H + 3
	aP = fb
	bd = ap<<7&16256 + bb
	goto u
v:
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = eM
	e = eN
	goto a
at:
	hU = m.G1
	hV = m.G6
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	m.Env.PyErr_SetString(m, hW, hU+71391)
	a = m.M
	by = 1
	bz = 0
	eK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eK {
		d = bz
		e = by
		goto a
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eL
	if eL != 0 {
		d = bz
		e = by
		goto a
	}
	eM = bz
	eN = by
	goto v
ay:
	ff = m.G1
	aq = ao + b6
	b8 = m.Env.PyBytes_FromStringAndSize(m, aq, int32(232))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[86]))) = b8
	if b8 == 0 {
		goto h
	}
	fg = m.G1
	b9 = m.Env.PyBytes_FromStringAndSize(m, aq+232, int32(21))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[87]))) = b9
	if b9 == 0 {
		goto h
	}
	fh = m.G1
	ca = m.Env.PyBytes_FromStringAndSize(m, aq+253, int32(37))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[88]))) = ca
	if ca == 0 {
		goto h
	}
	fi = m.G1
	cb = m.Env.PyBytes_FromStringAndSize(m, aq+290, int32(28))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[89]))) = cb
	if cb == 0 {
		goto h
	}
	fj = m.G1
	cc = m.Env.PyBytes_FromStringAndSize(m, aq+318, int32(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[90]))) = cc
	if cc == 0 {
		goto h
	}
	cd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cd {
		goto w
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ce
	if ce != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	bi = 116
az:
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk+986212+bi)))
	fm = m.Env.PyObject_Hash(m, fl)
	a = m.M
	if fm == -1 {
		goto m
	}
	cf = bi + 4
	if cf != 468 {
		bi = cf
		goto az
	}
	fn = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = fn
	cg = 1
	ar = m.Env.PyTuple_Pack(m, cg, c)
	a = m.M
	if ar == 0 {
		goto aA
	}
	ch = m.G1
	ci = Fn4635(m, 0, ch+832144, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[91]))) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cj {
		cl = ci
		goto aB
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ck
	if ck != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aC:
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[91])))
	cl = fp
aB:
	if cl != 0 {
		goto x
	}
aA:
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq == 0 {
		goto x
	}
	d = cg
	e = 1
	goto a
av:
	fe = m.G1
	*(*int32)(unsafe.Add(a, uint32(fe+986212+aS+116))) = aU
	b6 = bg + b2
	b7 = bh + 1
	if b7 != 83 {
		aS = aS + 4
		bg = b6
		bh = b7
		goto au
	}
	goto ay
h:
	bw = 1
	bx = 0
	eI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eI {
		d = bx
		e = bw
		goto a
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eJ
	if eJ == 0 {
		eM = bx
		eN = bw
		goto v
	}
	d = bx
	e = bw
	goto a
x:
	fr = m.Env.PyErr_Occurred(m)
	a = m.M
	if fr != 0 {
		goto d
	}
	fs = m.Env.PyErr_Occurred(m)
	a = m.M
	if fs != 0 {
		goto d
	}
	ft = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[92])))
	if fu == 0 {
		goto aD
	}
	bj = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[79])))
	fw = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[93])))
	fx = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[94])))
	fy = m.Env.PyObject_SetAttr(m, fv, fw, fx)
	a = m.M
	if fy < 0 {
		goto d
	}
aD:
	bk = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bk == 0 {
		goto d
	}
	fz = m.G1
	fA = m.Env.PyDict_GetItemString(m, bk, fz+73870)
	a = m.M
	if fA != 0 {
		goto aE
	}
	cm = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[79])))
	fC = m.Env.PyDict_SetItemString(m, bk, cm+73870, fB)
	a = m.M
	if fC < 0 {
		goto d
	}
aE:
	t = m.G1
	bl = m.G16
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[95]))) = bl
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[96]))) = bl
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[97]))) = bl
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[98]))) = t + 986652
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[99]))) = t + 986608
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[100]))) = t + 986600
	fD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fD
	cn = 1
	co = m.Env.PyTuple_FromArray(m, c+48, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[102]))) = co
	if co != 0 {
		goto aF
	}
	d = cn
	e = 1
	goto a
d:
	eH = 1
	d = eH
	e = eH
	goto a
aF:
	fE = Fn4636(m)
	a = m.M
	if fE < 0 {
		goto d
	}
	fF = Fn4637(m)
	a = m.M
	if fF < 0 {
		goto d
	}
	fG = Fn4638(m)
	a = m.M
	if fG < 0 {
		goto d
	}
	bm = m.G1
	h7 = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = h7
	fH = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fH
	as = 1
	fI = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[105])))
	r = Fn4639(m, fI, c+48, 3)
	a = m.M
	if r == 0 {
		d = as
		e = 5
		goto a
	}
	bn = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[104])))
	cq = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[106])))
	V = 5
	cr = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[103])))
	W = Fn4640(m, r, cr)
	a = m.M
	if W == 0 {
		F = V
		G = r
		goto f
	}
	cs = 0
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[80])))
	fL = m.Env.PyDict_SetItem(m, fK, cr, W)
	a = m.M
	if fL < cs {
		w = W
		x = V
		y = cs
		z = r
		goto c
	}
	ct = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ct {
		goto y
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cu
	if cu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
y:
	X = Fn4640(m, r, cq)
	a = m.M
	if X == 0 {
		F = V
		G = r
		goto f
	}
	cv = 0
	fM = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[80])))
	fO = m.Env.PyDict_SetItem(m, fN, cq, X)
	a = m.M
	if fO < cv {
		w = X
		x = V
		y = cv
		z = r
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cw {
		goto z
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cx
	if cx != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
z:
	Y = Fn4640(m, r, cp)
	a = m.M
	if Y == 0 {
		F = V
		G = r
		goto f
	}
	cy = 0
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[80])))
	fR = m.Env.PyDict_SetItem(m, fQ, cp, Y)
	a = m.M
	if fR < cy {
		w = Y
		x = V
		y = cy
		z = r
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cz {
		goto A
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cA
	if cA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
A:
	cB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cB {
		goto B
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cC
	if cC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	cD = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[108])))
	I = Fn4639(m, fT, c+48, 1)
	a = m.M
	if I != 0 {
		goto aG
	}
	d = 1
	e = 6
	goto a
j:
	if T == 0 {
		goto n
	}
	eD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eD {
		goto n
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eE
	if eE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	if S == 0 {
		d = as
		e = R
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eF {
		d = as
		e = R
		goto a
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eG
	if eG != 0 {
		d = as
		e = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	d = as
	e = R
	goto a
k:
	eB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eB {
		R = ak
		S = al
		T = an
		goto j
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eC
	if eC != 0 {
		R = ak
		S = al
		T = an
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	R = ak
	S = al
	T = an
	goto j
l:
	if aL == 0 {
		R = aJ
		S = aK
		T = aM
		goto j
	}
	ak = aJ
	al = aK
	am = aL
	an = aM
	goto k
C:
	ez = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ez {
		aJ = aZ
		aK = a0
		aL = a1
		aM = a2
		goto l
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eA
	if eA != 0 {
		aJ = aZ
		aK = a0
		aL = a1
		aM = a2
		goto l
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	aJ = aZ
	aK = a0
	aL = a1
	aM = a2
	goto l
b:
	ex = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ex {
		goto D
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ey
	if ey != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	if i == 0 {
		aJ = j
		aK = k
		aL = l
		aM = n
		goto l
	}
	aY = i
	aZ = j
	a0 = k
	a1 = l
	a2 = n
	goto C
i:
	i = 0
	j = aE
	k = aF
	h = aG
	l = aH
	n = aI
	goto b
g:
	ew = 0
	aE = O
	aF = P
	aG = Q
	aH = ew
	aI = ew
	goto i
f:
	O = F
	P = 0
	Q = G
	goto g
c:
	ev = 0
	i = w
	j = x
	k = y
	h = z
	l = ev
	n = ev
	goto b
aG:
	cE = 6
	fU = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[107])))
	Z = Fn4640(m, I, cF)
	a = m.M
	if Z == 0 {
		F = cE
		G = I
		goto f
	}
	cG = 0
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[80])))
	fX = m.Env.PyDict_SetItem(m, fW, cF, Z)
	a = m.M
	if fX < cG {
		w = Z
		x = cE
		y = cG
		z = I
		goto c
	}
	cH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cH {
		goto E
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cI
	if cI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
E:
	cJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cJ {
		goto F
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cK
	if cK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
F:
	cL = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[110])))
	J = Fn4639(m, fZ, c+48, 1)
	a = m.M
	if J == 0 {
		d = 1
		e = 7
		goto a
	}
	cM = 7
	f0 = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[109])))
	aa = Fn4640(m, J, cN)
	a = m.M
	if aa == 0 {
		F = cM
		G = J
		goto f
	}
	cO = 0
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[80])))
	f3 = m.Env.PyDict_SetItem(m, f2, cN, aa)
	a = m.M
	if f3 < cO {
		w = aa
		x = cM
		y = cO
		z = J
		goto c
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cP {
		goto G
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cQ
	if cQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
G:
	cR = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cR {
		goto H
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cS
	if cS != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
H:
	aV = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[114])))
	s = Fn4639(m, f7, c+48, 3)
	a = m.M
	if s == 0 {
		d = 1
		e = 8
		goto a
	}
	bo = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[113])))
	cU = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[112])))
	ab = 8
	cV = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[111])))
	ac = Fn4640(m, s, cV)
	a = m.M
	if ac == 0 {
		F = ab
		G = s
		goto f
	}
	cW = 0
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[80])))
	ga = m.Env.PyDict_SetItem(m, f9, cV, ac)
	a = m.M
	if ga < cW {
		w = ac
		x = ab
		y = cW
		z = s
		goto c
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cX {
		goto I
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cY
	if cY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
I:
	ad = Fn4640(m, s, cU)
	a = m.M
	if ad == 0 {
		F = ab
		G = s
		goto f
	}
	cZ = 0
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[80])))
	gd = m.Env.PyDict_SetItem(m, gc, cU, ad)
	a = m.M
	if gd < cZ {
		w = ad
		x = ab
		y = cZ
		z = s
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c0 {
		goto J
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c1
	if c1 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
J:
	ae = Fn4640(m, s, cT)
	a = m.M
	if ae == 0 {
		F = ab
		G = s
		goto f
	}
	c2 = 0
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[80])))
	gg = m.Env.PyDict_SetItem(m, gf, cT, ae)
	a = m.M
	if gg < c2 {
		w = ae
		x = ab
		y = c2
		z = s
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c3 {
		goto K
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c4
	if c4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
K:
	c5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c5 {
		goto L
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c6
	if c6 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
L:
	c7 = 10
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[113])))
	at = Fn4641(m, gi)
	a = m.M
	if at == 0 {
		d = 1
		e = c7
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gk
	af = Fn4642(m, at, c+52, -2147483647)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c8 {
		goto M
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c9
	if c9 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
M:
	if af == 0 {
		d = 1
		e = c7
		goto a
	}
	da = 0
	db = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[80])))
	gm = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[115])))
	gn = m.Env.PyDict_SetItem(m, gl, gm, af)
	a = m.M
	if !(da <= gn) {
		O = 10
		P = da
		Q = af
		goto g
	}
	dc = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dc {
		goto N
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dd
	if dd != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
N:
	de = 11
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[112])))
	au = Fn4641(m, gq)
	a = m.M
	if au == 0 {
		d = 1
		e = de
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gs
	ag = Fn4642(m, au, c+52, -2147483647)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < df {
		goto O
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dg
	if dg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
O:
	if ag == 0 {
		d = 1
		e = de
		goto a
	}
	aW = 0
	dh = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[80])))
	gu = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[116])))
	gv = m.Env.PyDict_SetItem(m, gt, gu, ag)
	a = m.M
	if !(aW <= gv) {
		O = 11
		P = aW
		Q = ag
		goto g
	}
	di = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < di {
		goto P
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dj
	if dj != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
P:
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[111])))
	K = Fn4641(m, gx)
	a = m.M
	if K == 0 {
		d = 1
		e = 14
		goto a
	}
	dk = 14
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[115])))
	ah = Fn4641(m, gz)
	a = m.M
	if ah == 0 {
		O = dk
		P = aW
		Q = K
		goto g
	}
	ai = Fn4643(m, K, ah)
	a = m.M
	if ai == 0 {
		w = ah
		x = dk
		y = aW
		z = K
		goto c
	}
	dl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dl {
		goto Q
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dm
	if dm != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Q:
	dn = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dn {
		goto R
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = do
	if do != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ai
	o = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if o == 0 {
		dp = 0
		ak = 14
		al = dp
		am = ai
		an = dp
		goto k
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dq {
		goto S
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dr
	if dr != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
S:
	ds = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ds {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ds + 1
aH:
	f = Fn4644(m, o)
	a = m.M
	if f == 0 {
		dt = 0
		aY = o
		aZ = 14
		a0 = dt
		a1 = o
		a2 = dt
		goto C
	}
	du = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < du {
		goto T
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dv
	if dv != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	dw = 0
	g = Fn4645(m, f)
	a = m.M
	if g == 0 {
		w = o
		x = 14
		y = dw
		z = f
		goto c
	}
	bp = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[117])))
	gA = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[118])))
	gB = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[119])))
	b = Fn4646(m, g, f, dx, dx, gA, gB)
	a = m.M
	if b == 0 {
		i = o
		j = 14
		k = dw
		h = f
		l = g
		n = 0
		goto b
	}
	if f == o {
		goto aI
	}
	dy = 0
	gC = m.G1
	gD = m.Env.PyDict_SetItemString(m, b, gC+96495, o)
	a = m.M
	if !(dy <= gD) {
		i = o
		j = 14
		k = dy
		h = f
		l = g
		n = b
		goto b
	}
aI:
	dz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dz {
		goto U
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dA
	if dA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	gE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gF = m.G16
	dB = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[102])))
	dD = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[120])))
	if gE != gF {
		goto aJ
	}
	gG = m.Env.PyDict_SetItem(m, b, dD, dC)
	a = m.M
	dE = gG
aK:
	bq = 0
	if bq <= dE {
		goto aL
	}
	aE = 21
	aF = bq
	aG = f
	aH = g
	aI = b
	goto i
aJ:
	gH = m.Env.PyObject_SetItem(m, b, dD, dC)
	a = m.M
	dE = gH
	goto aK
aL:
	av = 23
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		aE = av
		aF = bq
		aG = f
		aH = g
		aI = b
		goto i
	}
	dF = 0
	dG = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[101])))
	gJ = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[121])))
	gK = m.Env.PyDict_SetItem(m, u, gI, gJ)
	a = m.M
	if gK < dF {
		i = u
		j = av
		k = dF
		h = f
		l = g
		n = b
		goto b
	}
	dH = 0
	dI = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[122])))
	gM = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[123])))
	gN = m.Env.PyDict_SetItem(m, u, gL, gM)
	a = m.M
	if gN < dH {
		i = u
		j = av
		k = dH
		h = f
		l = g
		n = b
		goto b
	}
	br = 0
	aw = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[124])))
	gP = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[118])))
	gQ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[80])))
	gR = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[125])))
	A = Fn4647(m, aw+832080, gO, br, gP, gQ, gR)
	a = m.M
	if A == br {
		i = u
		j = av
		k = br
		h = f
		l = g
		n = b
		goto b
	}
	gS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+76)) = u
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ax + 1
	if ax == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	gT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gU = m.G16
	gV = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[126])))
	if gT != gU {
		goto aM
	}
	gW = m.Env.PyDict_SetItem(m, b, dJ, A)
	a = m.M
	dK = gW
aN:
	dL = 0
	if dL <= dK {
		goto aO
	}
	i = dL
	j = av
	k = A
	h = f
	l = g
	n = b
	goto b
aM:
	gX = m.Env.PyObject_SetItem(m, b, dJ, A)
	a = m.M
	dK = gX
	goto aN
aO:
	dM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dM {
		goto V
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dN
	if dN != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
V:
	aX = 26
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		eu = aX
		goto W
	}
	dO = 0
	dP = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[122])))
	gZ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[115])))
	g0 = m.Env.PyDict_SetItem(m, B, gY, gZ)
	a = m.M
	if g0 < dO {
		i = dO
		j = aX
		k = B
		h = f
		l = g
		n = b
		goto b
	}
	bs = 0
	ay = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[127])))
	g2 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[118])))
	g3 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[80])))
	g4 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[128])))
	C = Fn4647(m, ay+832096, g1, bs, g2, g3, g4)
	a = m.M
	if C == bs {
		i = bs
		j = aX
		k = B
		h = f
		l = g
		n = b
		goto b
	}
	g5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+76)) = B
	az = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < az {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = az + 1
	if az == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = az
	if az != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g7 = m.G16
	g8 = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[129])))
	if g6 != g7 {
		goto aP
	}
	g9 = m.Env.PyDict_SetItem(m, b, dQ, C)
	a = m.M
	dR = g9
aQ:
	dS = 0
	if dS <= dR {
		goto aR
	}
	i = C
	j = aX
	k = dS
	h = f
	l = g
	n = b
	goto b
W:
	aE = eu
	aF = 0
	aG = f
	aH = g
	aI = b
	goto i
aP:
	ha = m.Env.PyObject_SetItem(m, b, dQ, C)
	a = m.M
	dR = ha
	goto aQ
aR:
	dT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dT {
		goto X
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dU
	if dU != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
X:
	L = 32
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		eu = L
		goto W
	}
	dV = 0
	dW = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[130])))
	hc = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[131])))
	hd = m.Env.PyDict_SetItem(m, p, hb, hc)
	a = m.M
	if hd < dV {
		i = p
		j = L
		k = dV
		h = f
		l = g
		n = b
		goto b
	}
	dX = 0
	dY = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[132])))
	hf = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[133])))
	hg = m.Env.PyDict_SetItem(m, p, he, hf)
	a = m.M
	if hg < dX {
		i = p
		j = L
		k = dX
		h = f
		l = g
		n = b
		goto b
	}
	dZ = 0
	d0 = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[134])))
	hi = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[135])))
	hj = m.Env.PyDict_SetItem(m, p, hh, hi)
	a = m.M
	if hj < dZ {
		i = p
		j = L
		k = dZ
		h = f
		l = g
		n = b
		goto b
	}
	d1 = 0
	d2 = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[122])))
	hl = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[136])))
	hm = m.Env.PyDict_SetItem(m, p, hk, hl)
	a = m.M
	if hm < d1 {
		i = p
		j = L
		k = d1
		h = f
		l = g
		n = b
		goto b
	}
	bt = 0
	aA = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[137])))
	ho = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[118])))
	hp = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[80])))
	hq = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[138])))
	D = Fn4647(m, aA+832112, hn, bt, ho, hp, hq)
	a = m.M
	if D == bt {
		i = p
		j = L
		k = bt
		h = f
		l = g
		n = b
		goto b
	}
	hr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+76)) = p
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aB + 1
	if aB == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	hs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ht = m.G16
	hu = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[139])))
	if hs != ht {
		goto aS
	}
	hv = m.Env.PyDict_SetItem(m, b, d3, D)
	a = m.M
	d4 = hv
aT:
	d5 = 0
	if d5 <= d4 {
		goto aU
	}
	i = d5
	j = L
	k = D
	h = f
	l = g
	n = b
	goto b
aS:
	hw = m.Env.PyObject_SetItem(m, b, d3, D)
	a = m.M
	d4 = hw
	goto aT
aU:
	d6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d6 {
		goto Y
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d7
	if d7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Y:
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[117])))
	N = Fn4648(m, g, hy, f, b)
	a = m.M
	if N == 0 {
		aE = 14
		aF = 0
		aG = f
		aH = g
		aI = b
		goto i
	}
	hz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	d8 = 0
	d9 = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[80])))
	hB = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[117])))
	hC = m.Env.PyDict_SetItem(m, hA, hB, N)
	a = m.M
	if !(d8 <= hC) {
		i = d8
		j = 14
		k = N
		h = f
		l = g
		n = b
		goto b
	}
	ea = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ea {
		goto Z
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eb
	if eb != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Z:
	ec = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ec {
		goto aa
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ed
	if ed != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aa:
	ee = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ee {
		goto ab
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ef
	if ef != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	eg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eg {
		goto ac
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eh
	if eh != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ac:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		d = 1
		e = 77
		goto a
	}
	ei = 0
	bu = 77
	ej = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[140])))
	hE = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[141])))
	hF = m.Env.PyDict_SetItem(m, v, hD, hE)
	a = m.M
	if hF < ei {
		O = bu
		P = ei
		Q = v
		goto g
	}
	ek = 0
	el = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[122])))
	hH = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[142])))
	hI = m.Env.PyDict_SetItem(m, v, hG, hH)
	a = m.M
	if hI < ek {
		O = bu
		P = ek
		Q = v
		goto g
	}
	bv = 0
	aC = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[143])))
	hK = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[118])))
	hL = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[80])))
	hM = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[144])))
	E = Fn4647(m, aC+832128, hJ, bv, hK, hL, hM)
	a = m.M
	if E == bv {
		O = bu
		P = bv
		Q = v
		goto g
	}
	hN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+76)) = v
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aD + 1
	if aD == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	em = 0
	en = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[80])))
	hP = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[143])))
	hQ = m.Env.PyDict_SetItem(m, hO, hP, E)
	a = m.M
	if !(em <= hQ) {
		ak = 77
		al = em
		am = E
		an = 0
		goto k
	}
	eo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eo {
		goto ad
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ep
	if ep != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ad:
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		goto d
	}
	eq = 0
	er = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[80])))
	hS = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[145])))
	hT = m.Env.PyDict_SetItem(m, hR, hS, aj)
	a = m.M
	if !(eq <= hT) {
		ak = 1
		al = eq
		am = aj
		an = 0
		goto k
	}
	es = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < es {
		goto e
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = et
	if et != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto e
ai:
	h1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h1 != 0 {
		goto e
	}
	h2 = m.G1
	h3 = m.G3
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	m.Env.PyErr_SetString(m, h4, h2+73865)
	a = m.M
	goto e
ak:
	eS = 0
	goto al
}
func Fn9041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, b, K, aN, p, L, z, N, A, O, aO, aP, B, P, C, Q int32
	var q, aQ, aR, aS, aT, aU, R, D, E, S, aV, T, U, F, h, i int32
	var aW, aX, aY, aZ, V, W, a0, a1, G, a2, k, X, Y, a3, a4, a5 int32
	var Z, d, a6, aa, a7, ab, a8, a9, e, r, ac, ba, bb, H, I, ad int32
	var ae, af, ag, l, ah, j, ai, aj, bc, bd, f, ak, al, am, an, be int32
	var ao, bf, ap, bg, bh, c, s, aq, bi, ar, bj, as, bk, bl, at, bm int32
	var bn, bo, bp, au, av, t, aw, ax, ay, az, aA, aB, J, aC, g, u int32
	var aD, aE, v, aF, aG, n, w, bq, br, bs, x, aH, aI, y, aJ, aK int32
	var aL, o int32
	var bt int64
	_, _ = aS, bs
	aM = m.G0
	b = aM - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aN
	bt = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	if l3 == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto l
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto m
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 64045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27538
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, q+124398, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aL = m.G1
	Fn8736(m, aL+64005, 2415, aL+3760)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 64045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27538
	bq = m.G15
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, w+124398, b+32)
	a = m.M
	goto c
y:
	n = h + 2
	goto b
z:
	n = h + 3
	goto b
f:
	W = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a1 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[148])))
	G = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[149])))
	a2 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a1, G, a2)
	a = m.M
	if k == 0 {
		goto A
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		d = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = X + 1
	d = k
n:
	a6 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[150])))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if ab == 0 {
		goto B
	}
	a8 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, d, aa)
	a = m.M
	e = a8
C:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto D
	}
	if 1073741823 < r {
		goto o
	}
	ac = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	ba = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bb = m.G12
	if ba == bb {
		goto E
	}
	l = e
	ah = b + 64 | 4
	j = 0
	ai = -2147483645
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a0
	aj = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bd
	f = Fn8729(m, l, ah, ai)
	a = m.M
	if j == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if f == 0 {
		goto a
	}
	be = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[153])))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if ap == 0 {
		goto G
	}
	bg = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, f, ao)
	a = m.M
	c = bg
H:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		goto I
	}
	if 1073741823 < s {
		goto q
	}
	aq = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	bi = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[154])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bj)+64))
	if as == 0 {
		goto J
	}
	bk = m.G1
	bl = m.Env.Py_EnterRecursiveCall(m, bk+12755)
	a = m.M
	if bl != 0 {
		goto i
	}
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, c, ar, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if at != 0 {
		t = at
		goto r
	}
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm != 0 {
		goto i
	}
	bn = m.G1
	bo = m.G20
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	m.Env.PyErr_SetString(m, bp, bn+51292)
	a = m.M
i:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto a
	}
	J = c
s:
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a:
	aC = m.G1
	Fn8736(m, aC+64005, 2424, aC+3760)
	a = m.M
	g = 0
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		o = g
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		o = g
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		o = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = g
	goto e
t:
	R = (2 - l2) & 3
	if R == 0 {
		F = l2
		goto K
	}
	D = l2
	E = b + 56 + l2<<2
	S = R
L:
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	if aV == 0 {
		n = D
		goto b
	}
	T = D + 1
	U = S + -1
	if U != 0 {
		D = T
		E = E + 4
		S = U
		goto L
	}
	F = T
K:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = F
	i = b + 56 + F<<2
M:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if aW == 0 {
		n = h
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aX != 0 {
		goto N
	}
	n = h + 1
	goto b
v:
	aT = m.G1
	aU = Fn8873(m, l3, L, b+64, b+56, l2, p, aT+64045)
	a = m.M
	if aU < 0 {
		goto c
	}
	goto t
l:
	if l2 != 2 {
		goto x
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto f
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	aO = m.G1
	aP = Fn8873(m, l3, L, b+64, b+56, l2, p, aO+64045)
	a = m.M
	if aP < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto t
w:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto m
N:
	aY = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aY == 0 {
		goto y
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aZ == 0 {
		goto z
	}
	V = h + 4
	if V != 2 {
		h = V
		i = i + 16
		goto M
	}
	goto f
A:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto S
	}
	a3 = m.G22
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, Y, a4)
	a = m.M
	if a5 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	Z = Fn8739(m, G)
	a = m.M
	if Z == 0 {
		goto a
	}
	d = Z
	goto n
B:
	a9 = m.Env.PyObject_GetAttr(m, d, aa)
	a = m.M
	e = a9
	goto C
D:
	if 1073741823 < r {
		goto a
	}
	az = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto a
	}
	J = d
	goto s
E:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ad + 1
T:
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
U:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto u
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	l = H
	ah = b + 64
	j = I
	ai = 4
	goto F
G:
	bh = m.Env.PyObject_GetAttr(m, f, ao)
	a = m.M
	c = bh
	goto H
I:
	if 1073741823 < s {
		goto a
	}
	ay = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay == 0 {
		J = f
		goto s
	}
	goto a
r:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		g = t
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		g = t
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = t
	goto j
J:
	au = 0
	av = m.Env.PyObject_Call(m, c, ar, au)
	a = m.M
	if av == au {
		goto i
	}
	t = av
	goto r
}
func Fn9057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e2, b, bn, e3, ap, bo, aS, bp, aT, bq, e4, e5, aU, br, aV, bs int32
	var aq, e6, e7, e8, e9, fa, bt, aW, aX, bu, fb, bv, bw, aY, S, T int32
	var fc, fd, fe, ff, bx, fg, p, ae, q, by, aZ, bz, fh, a0, fi, af int32
	var bA, bB, fj, fk, fl, bC, a1, C, fm, fn, ar, as, bD, bE, bF, bG int32
	var U, ag, bH, bI, c, bJ, bK, bL, bM, bN, a2, bO, a3, fo, fp, fq int32
	var bP, e, d, bQ, bR, fr, fs, bS, ft, bT, fu, fv, fw, fx, fy, g int32
	var bU, bV, V, fz, a4, H, fA, bW, a5, bX, a6, bY, fB, D, h, i int32
	var fC, bZ, fD, b0, fE, fF, w, b1, b2, b3, b4, fG, fH, fI, fJ, f int32
	var at, b5, b6, b7, b8, b9, ca, cb, cc, fK, cd, ce, fL, a7, fM, ah int32
	var cf, cg, fN, fO, fP, ch, a8, ci, cj, au, ck, cl, cm, cn, co, cp int32
	var cq, cr, fQ, cs, fR, ct, fS, fT, j, z, fU, cu, fV, fW, fX, cv int32
	var fY, fZ, cw, f0, cx, cy, cz, cA, I, cB, f1, f2, a9, ba, cC, cD int32
	var f3, av, aw, ai, bb, bc, bd, cE, cF, cG, cH, cI, ax, cJ, cK, be int32
	var r, s, f4, J, cL, cM, cN, aj, cO, cP, cQ, cR, cS, f5, f6, W int32
	var X, cT, cU, cV, cW, bf, cX, cY, cZ, c0, c1, c2, c3, f7, c4, ak int32
	var f8, c5, f9, ga, c6, c7, c8, c9, da, db, E, gb, dc, gc, dd, gd int32
	var ge, x, ay, de, df, dg, dh, gf, gg, gh, gi, K, di, dj, gj, gk int32
	var az, bg, dk, dl, dm, dn, al, Y, do, dp, Z, dq, dr, ds, dt, du int32
	var dv, dw, gl, gm, am, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, t, u, v, aA, dL, dM, A, F, B, dN, aB, dO, dP int32
	var dQ, dR, dS, aC, dT, dU, dV, aD, dW, dX, dY, dZ, gn, L, G, gp int32
	var d0, gq, gr, gs, gt, gu, bh, d1, bi, d2, gv, d3, bj, d4, gw, gx int32
	var bk, d5, d6, d7, gy, gz, y, d8, d9, ea, gA, gB, gC, gD, eb, ec int32
	var ed, ee, gE, gF, gG, gH, bl, N, ef, aE, eg, eh, ei, ej, ek, el int32
	var aF, em, en, eo, aG, ep, eq, er, aH, es, et, eu, aI, ev, ew, ex int32
	var ey, ez, eA, eB, bm, k, l, n, o, aJ, eC, eD, O, P, Q, R int32
	var aK, eE, eF, aL, eG, eH, aM, eI, eJ, eK, aa, ab, ac, ad, eL, eM int32
	var eN, eO, eP, eQ, eR, eS, aN, eT, eU, aO, eV, eW, an, aP, gI, gJ int32
	var gK, aQ, eX, eY, aR, eZ, e0, e1, ao int32
	var gL int64
	_, _, _ = e8, fX, gK
	e2 = m.G0
	b = e2 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	bn = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e3
	gL = *(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gL
	if l3 == 0 {
		goto Y
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap < 0 {
		goto h
	}
	if ap == 0 {
		goto Y
	}
	bo = l1 + l2<<2
	switch l2 {
	case 0:
		goto aJ
	case 1:
		goto Z
	case 2:
		goto aK
	default:
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq + 18975
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aq + 27538
	e6 = m.G15
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_Format(m, e7, aq+124398, b+16)
	a = m.M
i:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aR == 0 {
		goto n
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eZ {
		goto n
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e0
	if e0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
n:
	e1 = m.G1
	Fn8736(m, e1+18935, 2706, e1+3760)
	a = m.M
	ao = 0
j:
	m.G0 = b + 128
	return ao
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aQ == 0 {
		goto i
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eX {
		goto i
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eY
	if eY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto i
f:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aP + 18975
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP + 27538
	gI = m.G15
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = m.Env.PyErr_Format(m, gJ, aP+124398, b+48)
	a = m.M
	goto h
aM:
	an = S + 2
	goto f
aN:
	an = S + 3
	goto f
k:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+100))
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
	q = m.Env.PySet_New(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
	if q != 0 {
		goto aO
	}
	by = 0
	O = by
	P = ae
	Q = by
	R = 2707
d:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aK == 0 {
		goto o
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eE {
		goto o
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eF
	if eF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
o:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aL == 0 {
		goto p
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eG {
		goto p
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eH
	if eH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
p:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aM == 0 {
		goto q
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eI {
		goto q
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eJ
	if eJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
q:
	eK = m.G1
	Fn8736(m, eK+18935, R, eK+3760)
	a = m.M
	aa = 0
	ab = O
	ac = P
	ad = Q
aa:
	if q == 0 {
		goto r
	}
	eL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eL {
		goto r
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eM
	if eM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	if ac == 0 {
		goto s
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eN {
		goto s
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eO
	if eO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
s:
	if ab == 0 {
		goto t
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eP {
		goto t
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eQ
	if eQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
t:
	if ad == 0 {
		goto u
	}
	eR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eR {
		goto u
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eS
	if eS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
u:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aN == 0 {
		goto v
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eT {
		goto v
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eU
	if eU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
v:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aO == 0 {
		ao = aa
		goto j
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eV {
		ao = aa
		goto j
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eW
	if eW != 0 {
		ao = aa
		goto j
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	ao = aa
	goto j
ab:
	bt = (2 - l2) & 3
	if bt == 0 {
		aY = l2
		goto aP
	}
	aW = l2
	aX = b + 96 + l2<<2
	bu = bt
aQ:
	fb = *(*int32)(unsafe.Add(a, uint32(aX)))
	if fb == 0 {
		an = aW
		goto f
	}
	bv = aW + 1
	bw = bu + -1
	if bw != 0 {
		aW = bv
		aX = aX + 4
		bu = bw
		goto aQ
	}
	aY = bv
aP:
	if uint32(l2+1) < 3 {
		goto k
	}
	S = aY
	T = b + 96 + aY<<2
aR:
	fc = *(*int32)(unsafe.Add(a, uint32(T)))
	if fc == 0 {
		an = S
		goto f
	}
	fd = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if fd != 0 {
		goto aS
	}
	an = S + 1
	goto f
aJ:
	e9 = m.G1
	fa = Fn8873(m, l3, bo, b+80, b+96, l2, ap, e9+18975)
	a = m.M
	if fa < 0 {
		goto h
	}
	goto ab
Y:
	if l2 != 2 {
		goto aL
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < br {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = br + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bs {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bs + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	goto k
Z:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bq {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bq + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aT
	e4 = m.G1
	e5 = Fn8873(m, l3, bo, b+80, b+96, l2, ap, e4+18975)
	a = m.M
	if e5 < 0 {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto ab
aK:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bp {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bp + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aS
	goto Z
aS:
	fe = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if fe == 0 {
		goto aM
	}
	ff = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if ff == 0 {
		goto aN
	}
	bx = S + 4
	if bx != 2 {
		S = bx
		T = T + 16
		goto aR
	}
	goto k
aO:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aZ
	bz = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[148])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[157])))
	fi = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fh, a0, fi)
	a = m.M
	if af == aZ {
		goto aX
	}
	bA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bA {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bA + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	C = af
aZ:
	fm = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fn = m.G12
	if fm == fn {
		goto a0
	}
	U = 0
	ag = C
	bH = b + 84
	bI = -2147483647
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fg
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	c = Fn8729(m, ag, bH, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	if U == 0 {
		goto w
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bJ {
		goto w
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bK
	if bK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
w:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bM {
		goto ac
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bN
	if bN != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if c != 0 {
		goto a2
	}
	a2 = bL
ad:
	bO = 0
	k = bO
	l = bO
	n = a2
	o = 2708
a:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aJ == 0 {
		O = k
		P = l
		Q = n
		R = o
		goto d
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eC {
		O = k
		P = l
		Q = n
		R = o
		goto d
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eD
	if eD != 0 {
		O = k
		P = l
		Q = n
		R = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	O = k
	P = l
	Q = n
	R = o
	goto d
a2:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a3
	fo = m.G5
	fp = m.G17
	fq = m.G18
	bP = base.B2i32(c == fq)
	e = a3
	d = a3
b:
	if bP|(base.B2i32(c == fp)|base.B2i32(c == fo)) != 0 {
		bR = bP
		goto ae
	}
	bQ = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bQ {
		bR = bQ
		goto ae
	}
	k = e
	l = c
	n = d
	o = 2709
	goto a
aX:
	bB = m.Env.PyErr_Occurred(m)
	a = m.M
	if bB == 0 {
		goto af
	}
	fj = m.G22
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_GivenExceptionMatches(m, bB, fk)
	a = m.M
	if fl != 0 {
		goto a3
	}
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bC
	a2 = bC
	goto ad
af:
	a1 = Fn8739(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	if a1 != 0 {
		C = a1
		goto aZ
	}
	a2 = 0
	goto ad
a3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
a0:
	ar = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bD {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bD + 1
a4:
	bE = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bE {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bE + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	bF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bF {
		goto ag
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bG
	if bG != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ag:
	U = ar
	ag = as
	bH = b + 80
	bI = 2
	goto a1
ae:
	if bR == 0 {
		goto a6
	}
	fr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fs = m.G14
	if fr != fs {
		goto a7
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bS <= ft>>1 {
		goto a8
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bT
	fu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fv = *(*int32)(unsafe.Add(a, uint32(fu+bT<<2)))
	g = fv
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	if g != 0 {
		goto a9
	}
	O = e
	P = c
	Q = d
	R = 2710
	goto d
x:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = g
	d = bm
	goto b
g:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dN
	aB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aB == dN {
		goto y
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dO {
		goto y
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dP
	if dP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
y:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dQ
	if F == dQ {
		goto z
	}
	dR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dR {
		goto z
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dS
	if dS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
z:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aC == 0 {
		goto A
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dT {
		goto A
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dU
	if dU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
A:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dV
	aD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aD == dV {
		goto B
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dW {
		goto B
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dX
	if dX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
B:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(V)+88))
	gn = m.G36
	if dZ == dY {
		N = B
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	G = *(*int32)(unsafe.Add(a, uint32(gn)))
	if L == G {
		goto C
	}
	gp = *(*int32)(unsafe.Add(a, uint32(G)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(gp)+84))
	if d0&67108864 == 0 {
		goto ba
	}
	gq = Fn8912(m, L, G)
	a = m.M
	bk = gq
ai:
	if bk == 0 {
		N = B
		goto e
	}
C:
	d5 = m.G1
	Fn8736(m, d5+18935, B, d5+3760)
	a = m.M
	Fn8888(m, V, b+116, b+120, b+124)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d6 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = d6 + 1
bb:
	d7 = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	y = m.Env.PyObject_VectorcallMethod(m, gz, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	d8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d8 {
		goto aj
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d9
	if d9 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aj:
	ea = 2718
	if y == 0 {
		N = ea
		goto e
	}
	gA = m.G18
	if y == gA {
		goto ak
	}
	gB = m.G17
	if y == gB {
		goto ak
	}
	gC = m.G5
	if y != gC {
		goto bc
	}
ak:
	gD = m.G18
	ec = base.B2i32(y == gD)
bd:
	ed = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ed {
		goto al
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ee
	if ee != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	if ec != 0 {
		goto be
	}
	gE = m.Env.PyThreadState_Get(m)
	a = m.M
	gF = *(*int32)(unsafe.Add(a, uint32(b)+116))
	gG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	gH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn8761(m, gE, gF, gG, gH)
	a = m.M
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bl
	N = 2719
e:
	ef = *(*int32)(unsafe.Add(a, uint32(V)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = D
	if aE == 0 {
		goto D
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eg {
		goto D
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eh
	if eh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
D:
	if h == 0 {
		goto E
	}
	ei = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ei {
		goto E
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ej
	if ej != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	if i == 0 {
		goto F
	}
	ek = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ek {
		goto F
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = el
	if el != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	k = g
	l = c
	n = A
	o = N
	goto a
c:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aA == 0 {
		A = t
		F = u
		B = v
		goto g
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dL {
		A = t
		F = u
		B = v
		goto g
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dM
	if dM != 0 {
		A = t
		F = u
		B = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	A = t
	F = u
	B = v
	goto g
am:
	gb = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[160])))
	gc = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if dd == 0 {
		goto bf
	}
	gd = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, p, dc)
	a = m.M
	x = gd
bg:
	ay = 2716
	if x != 0 {
		goto bh
	}
	t = f
	u = at
	v = ay
	goto c
a6:
	cq = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cq
	if cq != 0 {
		goto bi
	}
	O = e
	P = c
	Q = d
	R = 2721
	goto d
a7:
	fy = Fn9058(m, c)
	a = m.M
	g = fy
	goto ah
a8:
	fw = m.G1
	fx = Fn8996(m, fw+1028668, c)
	a = m.M
	g = fx
	goto ah
a9:
	if e == 0 {
		goto G
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bU {
		goto G
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bV
	if bV != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	V = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(V)+92))
	a4 = fz
bj:
	H = *(*int32)(unsafe.Add(a, uint32(a4)))
	if H == 0 {
		goto bk
	}
	fA = m.G5
	if H != fA {
		goto bl
	}
bk:
	bW = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if bW != 0 {
		a4 = bW
		goto bj
	}
	a5 = 0
	D = a5
	h = a5
	i = a5
bm:
	fC = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[161])))
	fD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(fD)+72))
	if b0 == 0 {
		goto bn
	}
	fE = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, p, bZ)
	a = m.M
	w = fE
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = w
	if w != 0 {
		goto bp
	}
	A = d
	F = 0
	B = 2712
	goto g
bl:
	bX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bX {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bX + 1
bq:
	a6 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bY {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bY + 1
br:
	fB = m.Env.PyException_GetTraceback(m, H)
	a = m.M
	D = H
	h = a6
	i = fB
	goto bm
bn:
	fF = m.Env.PyObject_GetAttr(m, p, bZ)
	a = m.M
	w = fF
	goto bo
bp:
	b1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+52))
	b3 = *(*int32)(unsafe.Add(a, uint32(b1)+56))
	if b3 == 0 {
		goto an
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if b4 == 0 {
		goto an
	}
	fG = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, w, g)
	a = m.M
	f = fG
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	at = 0
	if f != 0 {
		goto bs
	}
	t = d
	u = at
	v = 2712
	goto c
an:
	if b2 == 0 {
		goto bt
	}
	fH = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	if fH != 0 {
		fI = Fn8740(m, w, g)
		a = m.M
		f = fI
		goto ao
	}
bt:
	fJ = Fn8741(m, w, g)
	a = m.M
	f = fJ
	goto ao
bs:
	b5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b5 {
		goto ap
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b6
	if b6 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ap:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b7
	if d == b7 {
		goto H
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		goto H
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b9
	if b9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ca = m.Env.PySet_Contains(m, q, f)
	a = m.M
	if -1 < ca {
		cc = ca
		goto aq
	}
	cb = Fn9059(m, q, f)
	a = m.M
	if 0 <= cb {
		cc = cb
		goto aq
	}
	t = f
	u = 0
	v = 2713
	goto c
aq:
	if cc == 1 {
		goto bu
	}
	fK = m.Env.PySet_Add(m, q, f)
	a = m.M
	if fK != -1 {
		goto bv
	}
	t = f
	u = at
	v = 2715
	goto c
bu:
	cj = *(*int32)(unsafe.Add(a, uint32(V)+92))
	au = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = D
	if au == 0 {
		goto I
	}
	ck = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ck {
		goto I
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cl
	if cl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
I:
	if h == 0 {
		goto J
	}
	cm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cm {
		goto J
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cn
	if cn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	if i == 0 {
		e = g
		d = f
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < co {
		e = g
		d = f
		goto b
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cp
	if cp != 0 {
		e = g
		d = f
		goto b
	}
	bm = f
	goto x
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cd + 1
bw:
	ce = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[148])))
	a7 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[157])))
	fM = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, fL, a7, fM)
	a = m.M
	if ah == 0 {
		goto bx
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cf {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cf + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah
	E = ah
	goto am
bx:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto ar
	}
	fN = m.G22
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_GivenExceptionMatches(m, cg, fO)
	a = m.M
	if fP != 0 {
		goto bz
	}
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ch
	ci = ch
bA:
	t = f
	u = ci
	v = 2716
	goto c
ar:
	a8 = Fn8739(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a8
	if a8 != 0 {
		E = a8
		goto am
	}
	ci = at
	goto bA
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
bi:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cr
	fQ = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[160])))
	fR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(fR)+72))
	if ct == cr {
		goto bB
	}
	fS = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, p, cs)
	a = m.M
	j = fS
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	z = 2721
	if j == 0 {
		k = e
		l = c
		n = d
		o = z
		goto a
	}
	fU = m.G5
	if j != fU {
		goto bD
	}
	cu = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cu + 20011
	fV = m.G4
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_Format(m, fW, cu+124562, b)
	a = m.M
	k = e
	l = c
	n = d
	o = z
	goto a
bB:
	fT = m.Env.PyObject_GetAttr(m, p, cs)
	a = m.M
	j = fT
	goto bC
bD:
	cv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fY = m.G16
	fZ = m.G1
	if cv == fY {
		goto bE
	}
	cw = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[162])))
	f0 = m.G35
	if cv != f0 {
		goto bF
	}
bE:
	cx = m.Env.PyDict_Size(m, j)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(j)))
	if cy <= 1073741823 {
		goto bG
	}
	ai = j
	bb = 1
	bc = cx
as:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai
	if ai == 0 {
		k = e
		l = c
		n = d
		o = z
		goto a
	}
	bd = ai
	cE = bb
	cF = bc
bH:
	cG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cG {
		goto at
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cH
	if cH != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
at:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cI
	ax = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ax == cI {
		goto K
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cJ {
		goto K
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cK
	if cK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
K:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bd
	r = be
	s = be
au:
	f4 = Fn8893(m, bd, cF, b+108, b+112, b+116, cE)
	a = m.M
	switch f4 + 1 {
	case 0:
		W = r
		X = s
		goto av
	case 1:
		goto bI
	default:
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if s == 0 {
		goto L
	}
	cL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cL {
		goto L
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cM
	if cM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
L:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cN
	aj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if r == cN {
		goto M
	}
	cO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cO {
		goto M
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cP
	if cP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	cQ = m.Env.PySet_Contains(m, q, J)
	a = m.M
	if -1 < cQ {
		cS = cQ
		goto aw
	}
	cR = Fn9059(m, q, J)
	a = m.M
	if 0 <= cR {
		cS = cR
		goto aw
	}
	W = aj
	X = J
av:
	if X == 0 {
		goto N
	}
	cT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cT {
		goto N
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cU
	if cU != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
N:
	if W == 0 {
		k = e
		l = c
		n = d
		o = z
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cV {
		k = e
		l = c
		n = d
		o = z
		goto a
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cW
	if cW != 0 {
		k = e
		l = c
		n = d
		o = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	k = e
	l = c
	n = d
	o = z
	goto a
ax:
	bd = I
	cE = 0
	cF = cA
	goto bH
bF:
	if cw == 0 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	cA = 0
	I = m.Env.PyObject_VectorcallMethod(m, cw, b+80, int32(-2147483647), cA)
	a = m.M
	if I != 0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	k = e
	l = c
	n = d
	o = z
	goto a
bG:
	cz = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cy + cz
	ai = j
	bb = cz
	bc = cx
	goto as
l:
	ai = av
	bb = aw
	bc = 0
	goto as
bJ:
	f3 = m.Env.PyObject_GetIter(m, j)
	a = m.M
	av = f3
	aw = 0
	goto l
bK:
	cB = *(*int32)(unsafe.Add(a, uint32(I)+4))
	f1 = m.G13
	if cB == f1 {
		goto ax
	}
	f2 = m.G14
	if cB == f2 {
		goto ax
	}
	a9 = m.Env.PyObject_GetIter(m, I)
	a = m.M
	ba = 0
	cC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cC {
		av = a9
		aw = ba
		goto l
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cD
	if cD != 0 {
		av = a9
		aw = ba
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	av = a9
	aw = ba
	goto l
bI:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cX = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cX {
		goto ay
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = cY
	if cY != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ay:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cZ
	if s == cZ {
		goto O
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c0 {
		goto O
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c1
	if c1 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	if r == 0 {
		goto P
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c2 {
		goto P
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c3
	if c3 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	f7 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[160])))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+124))
	f8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(f8)+76))
	if c5 == 0 {
		goto bL
	}
	f9 = m.T0[c5].(func(*base.Module, int32, int32, int32) int32)(m, p, c4, ak)
	a = m.M
	c6 = f9
bM:
	if c6 < 0 {
		k = e
		l = c
		n = d
		o = z
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c7 {
		goto az
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c8
	if c8 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	c9 = m.G5
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < da {
		aa = c9
		ab = e
		ac = c
		ad = d
		goto aa
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = da + 1
	aa = db
	ab = e
	ac = c
	ad = d
	goto aa
bN:
	W = aj
	X = J
	goto av
aw:
	if cS != 1 {
		r = aj
		s = J
		goto au
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	f6 = m.Env.PyDict_SetItem(m, f5, J, aj)
	a = m.M
	if f6 == 0 {
		r = aj
		s = J
		goto au
	}
	goto bN
bL:
	ga = m.Env.PyObject_SetAttr(m, p, c4, ak)
	a = m.M
	c6 = ga
	goto bM
bf:
	ge = m.Env.PyObject_GetAttr(m, p, dc)
	a = m.M
	x = ge
	goto bg
bh:
	de = *(*int32)(unsafe.Add(a, uint32(x)+4))
	df = *(*int32)(unsafe.Add(a, uint32(de)+52))
	dg = *(*int32)(unsafe.Add(a, uint32(de)+56))
	if dg == 0 {
		goto aA
	}
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	if dh == 0 {
		goto aA
	}
	gf = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, x, f)
	a = m.M
	K = gf
aB:
	if K != 0 {
		goto bO
	}
	t = f
	u = x
	v = ay
	goto c
aA:
	if df == 0 {
		goto bP
	}
	gg = *(*int32)(unsafe.Add(a, uint32(df)+12))
	if gg != 0 {
		gh = Fn8740(m, x, f)
		a = m.M
		K = gh
		goto aB
	}
bP:
	gi = Fn8741(m, x, f)
	a = m.M
	K = gi
	goto aB
bO:
	di = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < di {
		goto aC
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dj
	if dj != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aC:
	gj = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gk = m.G12
	if gj == gk {
		goto bQ
	}
	al = E
	Y = 0
	do = -2147483647
	dp = b + 84
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = Fn8729(m, al, dp, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Z
	if Y == 0 {
		goto Q
	}
	dq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dq {
		goto Q
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dr
	if dr != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
Q:
	ds = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ds {
		goto aD
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dt
	if dt != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aD:
	du = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < du {
		goto aE
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dv
	if dv != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aE:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dw
	if Z != 0 {
		goto bS
	}
	t = f
	u = dw
	v = ay
	goto c
bQ:
	az = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(E)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dk {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = dk + 1
bT:
	dl = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dl {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = dl + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = az
	dm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dm {
		goto aF
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dn
	if dn != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aF:
	al = az
	Y = bg
	do = 2
	dp = b + 80
	goto bR
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	am = m.Env.PyObject_VectorcallMethod(m, gm, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dx {
		goto aG
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dy
	if dy != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dz {
		goto aH
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dA
	if dA != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aH:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dB
	if am == 0 {
		t = f
		u = dB
		v = ay
		goto c
	}
	dC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dC {
		goto aI
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dD
	if dD != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aI:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dE
	if h == dE {
		goto R
	}
	dF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dF {
		goto R
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dG
	if dG != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	if D == 0 {
		goto S
	}
	dH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dH {
		goto S
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dI
	if dI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
S:
	if i == 0 {
		e = g
		d = f
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dJ {
		e = g
		d = f
		goto b
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dK
	if dK != 0 {
		e = g
		d = f
		goto b
	}
	bm = f
	goto x
be:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aF == 0 {
		goto T
	}
	em = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < em {
		goto T
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = en
	if en != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
T:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eo
	aG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aG == eo {
		goto U
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ep {
		goto U
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eq
	if eq != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
U:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = er
	aH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aH == er {
		goto V
	}
	es = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < es {
		goto V
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = et
	if et != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
V:
	eu = *(*int32)(unsafe.Add(a, uint32(V)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = D
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ev
	if aI == ev {
		goto W
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ew {
		goto W
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ex
	if ex != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
W:
	if h == 0 {
		goto X
	}
	ey = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ey {
		goto X
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ez
	if ez != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
X:
	if i == 0 {
		e = g
		d = A
		goto b
	}
	eA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eA {
		e = g
		d = A
		goto b
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eB
	if eB != 0 {
		e = g
		d = A
		goto b
	}
	bm = A
	goto x
ba:
	gr = *(*int32)(unsafe.Add(a, uint32(L)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+84))
	if -1 < gs {
		goto m
	}
	if -1 < d0 {
		goto m
	}
	gt = *(*int32)(unsafe.Add(a, uint32(L)+84))
	if gt&1073741824 == 0 {
		goto m
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(G)+87)))
	if gu&64 == 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(L)+172))
	if bh == 0 {
		goto bV
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	if d1 < 1 {
		N = B
		goto e
	}
	bi = bh + 16
	d2 = d1
bW:
	gv = *(*int32)(unsafe.Add(a, uint32(bi)))
	if gv == G {
		goto C
	}
	d3 = d2 + -1
	if d3 == 0 {
		N = B
		goto e
	}
	bi = bi + 4
	d2 = d3
	goto bW
m:
	gx = m.Env.PyErr_GivenExceptionMatches(m, L, G)
	a = m.M
	bk = gx
	goto ai
bV:
	bj = L
bX:
	if bj == 0 {
		goto bY
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bj)+128))
	if d4 != G {
		bj = d4
		goto bX
	}
	goto C
bY:
	gw = m.G24
	bk = base.B2i32(G == gw)
	goto ai
bc:
	eb = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if eb < 0 {
		N = ea
		goto e
	}
	ec = eb
	goto bd
}
func Fn10710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, fb, b, c, bB, bC, k, bD, bE, fc, aY, aZ, bF, bG, bH, fd int32
	var fe, x, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, aF, bS, aG, ff int32
	var fg, fh, d, a0, A, aH, bT, fi, fj, fk, fl, bU, fm, bV, fn, fo int32
	var l, bW, fp, a1, fq, am, bX, bY, fr, fs, ft, a2, K, fu, bZ, fv int32
	var b0, fw, fx, L, b1, b2, b3, a3, b4, b5, b6, b7, b8, b9, fy, ca int32
	var fz, fA, fB, N, cb, a4, cc, an, g, cd, ce, a5, n, ao, cf, cg int32
	var ch, fC, ci, y, z, fD, a6, cj, fE, B, a7, ck, fF, O, cl, cm int32
	var cn, co, fG, cp, fH, cq, fI, fJ, P, a8, cr, cs, ct, fK, fL, fM int32
	var cu, cv, fN, fO, fP, aI, Q, R, cw, cx, cy, cz, cA, cB, cC, cD int32
	var fQ, cE, cF, a9, cG, cH, ae, ba, fR, cI, fS, fT, bb, fU, fV, fW int32
	var fX, cJ, bc, aJ, cK, cL, cM, cN, cO, cP, cQ, cR, aK, cS, fY, fZ int32
	var f0, f1, cT, f2, cU, f3, f4, S, ap, cV, f5, bd, f6, aq, cW, cX int32
	var f7, f8, f9, cY, be, T, ga, cZ, gb, c0, gc, gd, U, c1, c2, bf int32
	var c3, c4, c5, c6, c7, c8, c9, da, db, ge, dc, e, f, gf, bg, dd int32
	var gg, h, bh, de, gh, ar, df, dg, dh, di, dj, dk, gi, gj, o, dl int32
	var dm, dn, do, gk, gl, gm, gn, dp, dq, dr, ds, gp, dt, gq, du, gr int32
	var gs, i, dv, dw, gt, gu, aL, dx, bi, dy, dz, dA, dB, dC, gv, gw int32
	var dD, dE, bj, gx, gy, gz, dF, dG, dH, gA, dI, gB, gC, gD, V, bk int32
	var dJ, af, dK, dL, as, p, dM, gE, dN, dO, gF, gG, dP, ag, ah, gH int32
	var bl, dQ, gI, C, bm, dR, gJ, W, dS, dT, dU, dV, gK, dW, gL, dX int32
	var gM, gN, X, bn, dY, dZ, d0, gO, gP, gQ, d1, d2, gR, gS, gT, at int32
	var au, av, d3, d4, d5, gU, aM, d6, d7, D, gV, aN, d8, d9, ea, eb int32
	var ec, ed, gW, ee, gX, gY, gZ, ef, bo, Y, eg, j, bp, eh, ei, ej int32
	var bq, q, br, g0, ek, bs, bt, g1, g2, bu, g3, g4, g5, g6, aO, aP int32
	var aQ, aR, el, bv, em, en, eo, ep, eq, aS, er, es, et, eu, ev, ew int32
	var bw, ai, aj, ex, ey, ez, eA, eB, bx, eC, eD, eE, eF, eG, eH, E int32
	var F, aT, by, bz, Z, aa, ab, bA, aw, ax, ay, az, aA, ac, eI, eJ int32
	var r, s, t, u, v, w, aU, eK, eL, G, aB, aC, H, I, aD, aV int32
	var eM, eN, eO, eP, eQ, eR, eS, eT, eU, ak, al, aE, eV, eW, eX, eY int32
	var aW, eZ, e0, e1, e2, e3, e4, e5, aX, g7, g8, g9, e6, e7, e8, e9 int32
	var fa, ad int32
	var ha int64
	_, _, _, _, _, _, _ = fh, fk, fB, f0, gD, gZ, g9
	J = 0
	fb = m.G0
	b = fb - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = J
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == J {
		ad = J
		goto d
	}
	bB = 1
	if bB < l2 {
		goto aC
	}
	bC = bB
aD:
	k = m.Env.PyTuple_FromArray(m, l1+4, bC+-1)
	a = m.M
	if k != 0 {
		goto aE
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		ad = J
		goto d
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE == 0 {
		e5 = J
		goto K
	}
	ad = J
d:
	m.G0 = b + 176
	return ad
a:
	e6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e6 {
		goto L
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e7
	if e7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	e8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e8 {
		goto M
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e9
	if e9 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	fa = m.G1
	Fn10566(m, fa+10410, 291, fa+2275)
	a = m.M
	ad = J
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aX + 10470
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aX + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aX + 124857
	g7 = m.G15
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_Format(m, g8, aX+124398, b+112)
	a = m.M
	goto a
K:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = e5
	goto d
aE:
	fc = m.G1
	ha = *(*int64)(unsafe.Add(a, uint32(fc)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ha
	if l3 == 0 {
		goto O
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aY < 0 {
		goto a
	}
	if aY == 0 {
		goto O
	}
	if l2 == 0 {
		goto aF
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bF = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bF {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bF + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aZ
aF:
	bG = 1
	if l2 < bG {
		goto aH
	}
	bH = bG
aI:
	fd = m.G1
	fe = Fn10684(m, l3, l1+l2<<2, b+144, c, b+140, bH, aY, fd+10470, 1)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if fe < 0 {
		goto aJ
	}
	if 0 < l2 {
		d = x
		goto l
	}
	bI = (1 - l2) & 7
	if bI == 0 {
		bN = l2
		goto aK
	}
	bJ = l2
	bK = bI
aL:
	if x == 0 {
		goto N
	}
	bL = bJ + 1
	bM = bK + -1
	if bM != 0 {
		bJ = bL
		bK = bM
		goto aL
	}
	bN = bL
aK:
	if uint32(l2+6) < 7 {
		d = x
		goto l
	}
	bO = bN + -1
aM:
	if x == 0 {
		goto N
	}
	bP = bO + 8
	if bP != 0 {
		bO = bP
		goto aM
	}
	d = x
l:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aH = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if aH != 0 {
		goto aN
	}
	bT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bT + 56629
	fi = m.G11
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_Format(m, fj, bT+62460, b+32)
	a = m.M
	E = a0
	F = 293
b:
	aT = 0
	r = aT
	s = aT
	t = aT
	u = E
	v = aT
	w = F
e:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aU == 0 {
		G = r
		aB = s
		aC = t
		H = u
		I = v
		aD = w
		goto h
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eK {
		G = r
		aB = s
		aC = t
		H = u
		I = v
		aD = w
		goto h
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eL
	if eL != 0 {
		G = r
		aB = s
		aC = t
		H = u
		I = v
		aD = w
		goto h
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	G = r
	aB = s
	aC = t
	H = u
	I = v
	aD = w
h:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aV == 0 {
		goto m
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eM {
		goto m
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eN
	if eN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
m:
	if I == 0 {
		goto n
	}
	eO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eO {
		goto n
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eP
	if eP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	if H == 0 {
		goto o
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eQ {
		goto o
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eR
	if eR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
o:
	if G == 0 {
		goto p
	}
	eS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eS {
		goto p
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eT
	if eT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	eU = m.G1
	Fn10566(m, eU+10410, aD, eU+2275)
	a = m.M
	ak = aB
	al = aC
	aE = 0
P:
	if ak == 0 {
		goto q
	}
	eV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eV {
		goto q
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eW
	if eW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
q:
	if al == 0 {
		goto r
	}
	eX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eX {
		goto r
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eY
	if eY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
r:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aW == 0 {
		goto s
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eZ {
		goto s
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = e0
	if e0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
s:
	e1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e1 {
		goto Q
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e2
	if e2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	e3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e3 {
		ad = aE
		goto d
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e4
	if e4 != 0 {
		ad = aE
		goto d
	}
	e5 = aE
	goto K
aC:
	bC = l2
	goto aD
O:
	if l2 < 1 {
		goto aO
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bS {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bS + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aF
	d = aF
	goto l
aH:
	bH = l2
	goto aI
aJ:
	if x == 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bQ {
		goto a
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bR
	if bR != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto a
aO:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aG + 10470
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aG + 124857
	ff = m.G15
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_Format(m, fg, aG+124398, b)
	a = m.M
	goto a
f:
	eI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eI {
		goto R
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eJ
	if eJ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
R:
	r = aw
	s = ax
	t = ay
	u = 0
	v = az
	w = aA
	goto e
c:
	bA = 0
	aw = Z
	ax = bA
	ay = bA
	az = bA
	aA = aa
	ac = ab
	goto f
t:
	Z = 0
	aa = by
	ab = bz
	goto c
aN:
	fl = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[165])))
	fm = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(fm)+72))
	if bV == 0 {
		goto aQ
	}
	fn = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, aH, bU)
	a = m.M
	l = fn
aR:
	if l != 0 {
		goto aS
	}
	E = 0
	F = 293
	goto b
aQ:
	fo = m.Env.PyObject_GetAttr(m, aH, bU)
	a = m.M
	l = fo
	goto aR
aS:
	bW = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[166])))
	a1 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[167])))
	fq = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, fp, a1, fq)
	a = m.M
	if am == 0 {
		goto aT
	}
	bX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bX {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bX + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = am
	K = am
aV:
	fu = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[168])))
	fv = *(*int32)(unsafe.Add(a, uint32(K)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(fv)+72))
	if b0 == 0 {
		goto aW
	}
	fw = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, K, bZ)
	a = m.M
	L = fw
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = L
	b1 = 293
	if L == 0 {
		by = b1
		bz = l
		goto t
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b2 {
		goto S
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b3
	if b3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
S:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a3
	b4 = Fn10711(m, l, L)
	a = m.M
	if b4 < a3 {
		Z = a3
		aa = b1
		ab = l
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b5 {
		goto T
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b6
	if b6 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
T:
	b7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b7 {
		goto U
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b8
	if b8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
U:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b9
	if b4 == b9 {
		goto aY
	}
	fy = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if fy != 0 {
		goto aZ
	}
	ca = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ca + 10498
	fz = m.G11
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_Format(m, fA, ca+62460, b+96)
	a = m.M
	E = 0
	F = 294
	goto b
i:
	aw = aI
	ax = 0
	ay = 0
	az = c
	aA = ao
	ac = g
	goto f
u:
	E = 0
	F = 296
	goto b
V:
	aw = eE
	ax = eF
	ay = eG
	az = 0
	aA = eH
	ac = c
	goto f
W:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	eE = do
	eF = h
	eG = ar
	eH = eD
	goto V
v:
	eC = 0
	eD = bx
	goto W
X:
	eB = 0
	aw = eB
	ax = e
	ay = f
	az = eB
	aA = 301
	ac = eA
	goto f
g:
	ex = m.G5
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < ey {
		ak = ai
		al = aj
		aE = ex
		goto P
	}
	ez = m.G5
	*(*int32)(unsafe.Add(a, uint32(ez))) = ey + 1
	ak = ai
	al = aj
	aE = ez
	goto P
Y:
	er = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < er {
		goto Z
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = es
	if es != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	et = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < et {
		goto aa
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eu
	if eu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aa:
	ev = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ev {
		goto ab
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ew
	if ew != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ab:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bw
	ai = bw
	aj = bw
	goto g
ac:
	eq = 0
	aw = em
	ax = eq
	ay = eq
	az = en
	aA = eo
	ac = ep
	goto f
a0:
	bv = m.Env.PyObject_Call(m, br, j, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bv
	if bv != 0 {
		aS = bv
		goto Y
	}
	em = bq
	en = q
	eo = ej
	ep = j
	goto ac
j:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(aO))) = el
	em = el
	en = aP
	eo = aQ
	ep = aR
	goto ac
aT:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY == 0 {
		goto ad
	}
	fr = m.G22
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.Env.PyErr_GivenExceptionMatches(m, bY, fs)
	a = m.M
	if ft != 0 {
		goto a1
	}
	aO = b + 168
	aP = 0
	aQ = 293
	aR = l
	goto j
ad:
	a2 = Fn10572(m, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a2
	if a2 != 0 {
		K = a2
		goto aV
	}
	Z = 0
	aa = 293
	ab = l
	goto c
a1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
aW:
	fx = m.Env.PyObject_GetAttr(m, K, bZ)
	a = m.M
	L = fx
	goto aX
aY:
	aK = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if aK != 0 {
		goto a2
	}
	cS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cS + 56629
	fY = m.G11
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = m.Env.PyErr_Format(m, fZ, cS+62460, b+48)
	a = m.M
	goto u
aZ:
	N = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = N
	cb = 294
	a4 = 0
	if N == a4 {
		E = a4
		F = cb
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cc + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = d
	an = 0
	g = m.Env.PyNumber_Add(m, N, k)
	a = m.M
	if g == an {
		r = an
		s = an
		t = an
		u = a4
		v = an
		w = cb
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cd {
		goto ae
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ce
	if ce != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ae:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a5
	n = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = n
	ao = 294
	if n == a5 {
		Z = a5
		aa = ao
		ab = g
		goto c
	}
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cf
	cg = m.Env.PyDict_Size(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ch + 1
a4:
	fC = m.Env.PyDict_Size(m, c)
	a = m.M
	if cg != fC {
		cu = 0
		cv = cf
		goto af
	}
	ci = 0
	y = ci
	z = ci
a5:
	fD = m.Env.PyDict_Next(m, c, b+160, b+144, b+172)
	a = m.M
	if fD == 0 {
		goto a6
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cj = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cj {
		B = a6
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cj + 1
	fE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	B = fE
a7:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ck = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ck {
		O = a7
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = ck + 1
	fF = *(*int32)(unsafe.Add(a, uint32(b)+172))
	O = fF
a8:
	if y == 0 {
		goto w
	}
	cl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cl {
		goto w
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cm
	if cm != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	if z == 0 {
		goto x
	}
	cn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cn {
		goto x
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = co
	if co != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
x:
	fG = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[169])))
	fH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(fH)+72))
	if cq == 0 {
		goto a9
	}
	fI = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, d, cp)
	a = m.M
	P = fI
ba:
	a8 = 0
	if P == a8 {
		aI = a8
		Q = B
		R = O
		goto y
	}
	cr = m.Env.PySequence_Contains(m, P, B)
	a = m.M
	if 0 <= cr {
		goto bb
	}
	aI = P
	Q = B
	R = O
y:
	if Q == 0 {
		goto z
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cw {
		goto z
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cx
	if cx != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	if R != 0 {
		goto bc
	}
	goto i
ag:
	ba = *(*int32)(unsafe.Add(a, uint32(A)+16))
	fR = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(fR)+64))
	if cI == 0 {
		goto bd
	}
	fS = m.G1
	fT = m.Env.Py_EnterRecursiveCall(m, fS+12755)
	a = m.M
	if fT != 0 {
		goto A
	}
	bb = m.T0[cI].(func(*base.Module, int32, int32, int32) int32)(m, ba, g, ae)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bb == 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bb
	aJ = bb
bf:
	cK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cK {
		goto ah
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cL
	if cL != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ah:
	cM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cM {
		goto ai
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cN
	if cN != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ai:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cP {
		goto aj
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cQ
	if cQ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aj:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cR
	ai = cR
	aj = cO
	goto g
bg:
	a9 = m.Env.PyDict_Copy(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a9
	if a9 == 0 {
		by = ao
		bz = g
		goto t
	}
	cG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cG {
		goto ak
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cH
	if cH != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ak:
	ae = a9
	goto ag
bc:
	cE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cE {
		goto i
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cF
	if cF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto i
a6:
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cy {
		goto al
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cz
	if cz != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	if y == 0 {
		goto B
	}
	cA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cA {
		goto B
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cB
	if cB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	if z == 0 {
		goto C
	}
	cC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cC {
		goto C
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cD
	if cD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
C:
	fQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if fQ != 1 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = n
	ae = n
	goto ag
af:
	fN = m.G1
	fO = m.G6
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	m.Env.PyErr_SetString(m, fP, fN+48484)
	a = m.M
	aI = 0
	Q = cu
	R = cv
	goto y
bh:
	cu = B
	cv = O
	goto af
a9:
	fJ = m.Env.PyObject_GetAttr(m, d, cp)
	a = m.M
	P = fJ
	goto ba
bb:
	cs = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cs {
		goto am
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ct
	if ct != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
am:
	if cr != 1 {
		goto bi
	}
	fK = m.Env.PyDict_SetItem(m, n, B, O)
	a = m.M
	if fK != 0 {
		aI = a8
		Q = B
		R = O
		goto y
	}
bi:
	fL = *(*int32)(unsafe.Add(a, uint32(b)+156))
	fM = m.Env.PyDict_Size(m, c)
	a = m.M
	if fL == fM {
		y = B
		z = O
		goto a5
	}
	goto bh
bd:
	bc = m.Env.PyObject_Call(m, ba, g, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bc
	if bc == 0 {
		by = ao
		bz = g
		goto t
	}
	aJ = bc
	goto bf
A:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cJ
	Z = cJ
	aa = ao
	ab = g
	goto c
be:
	fU = m.Env.PyErr_Occurred(m)
	a = m.M
	if fU != 0 {
		goto A
	}
	fV = m.G1
	fW = m.G20
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	m.Env.PyErr_SetString(m, fX, fV+51292)
	a = m.M
	goto A
a2:
	f1 = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[165])))
	f2 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(f2)+72))
	if cU == 0 {
		goto bj
	}
	f3 = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, aK, cT)
	a = m.M
	S = f3
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = S
	if S != 0 {
		goto bl
	}
	ap = 0
	G = ap
	aB = ap
	aC = ap
	H = ap
	I = ap
	aD = 296
	goto h
bj:
	f4 = m.Env.PyObject_GetAttr(m, aK, cT)
	a = m.M
	S = f4
	goto bk
bl:
	cV = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[166])))
	bd = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[167])))
	f6 = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, f5, bd, f6)
	a = m.M
	if aq == 0 {
		goto bm
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cW {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cW + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aq
	T = aq
bo:
	ga = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[170])))
	gb = *(*int32)(unsafe.Add(a, uint32(T)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(gb)+72))
	if c0 == 0 {
		goto bp
	}
	gc = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, T, cZ)
	a = m.M
	U = gc
bq:
	if U == 0 {
		goto u
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c1 {
		goto an
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c2
	if c2 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
an:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bf
	c3 = Fn10711(m, S, U)
	a = m.M
	if bf <= c3 {
		goto br
	}
	Z = bf
	aa = 296
	ab = U
	goto c
bm:
	cX = m.Env.PyErr_Occurred(m)
	a = m.M
	if cX == 0 {
		goto ao
	}
	f7 = m.G22
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_GivenExceptionMatches(m, cX, f8)
	a = m.M
	if f9 != 0 {
		goto bs
	}
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cY
	E = cY
	F = 296
	goto b
ao:
	be = Fn10572(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = be
	if be == 0 {
		goto u
	}
	T = be
	goto bo
bs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
bp:
	gd = m.Env.PyObject_GetAttr(m, T, cZ)
	a = m.M
	U = gd
	goto bq
br:
	c4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c4 {
		goto ap
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c5
	if c5 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c6 {
		goto aq
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c7
	if c7 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aq:
	if c3 == 0 {
		goto bt
	}
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c8
	c9 = m.Env.PyDict_Size(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < da {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = da + 1
bu:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = db
	ge = m.Env.PyDict_Size(m, c)
	a = m.M
	if c9 != ge {
		dD = db
		dE = c8
		goto bv
	}
	dc = 0
	e = dc
	f = dc
bw:
	gf = m.Env.PyDict_Next(m, c, b+156, b+144, b+172)
	a = m.M
	if gf == 0 {
		goto bx
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+144))
	dd = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dd {
		h = bg
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = dd + 1
	gg = *(*int32)(unsafe.Add(a, uint32(b)+144))
	h = gg
by:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+172))
	de = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < de {
		ar = bh
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = de + 1
	gh = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ar = gh
bz:
	if e == 0 {
		goto D
	}
	df = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < df {
		goto D
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dg
	if dg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	if f == 0 {
		goto E
	}
	dh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dh {
		goto E
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = di
	if di != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	dj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dj {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dj + 1
bA:
	dk = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = h
	o = m.Env.PyObject_VectorcallMethod(m, gj, b+144, int32(-2147483646), int32(0))
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dl {
		goto ar
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dm
	if dm != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ar:
	dn = 299
	do = 0
	if o == do {
		bx = dn
		goto v
	}
	gk = m.G18
	if o == gk {
		goto as
	}
	gl = m.G17
	if o == gl {
		goto as
	}
	gm = m.G5
	if o != gm {
		goto bB
	}
as:
	gn = m.G18
	dq = base.B2i32(o == gn)
bC:
	dr = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dr {
		goto at
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ds
	if ds != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
at:
	if dq != 0 {
		goto F
	}
	gp = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[173])))
	gq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	du = *(*int32)(unsafe.Add(a, uint32(gq)+72))
	if du == 0 {
		goto bD
	}
	gr = m.T0[du].(func(*base.Module, int32, int32) int32)(m, d, dt)
	a = m.M
	i = gr
bE:
	dv = 300
	if i == 0 {
		bx = dv
		goto v
	}
	dw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dw {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dw + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	aL = m.Env.PyObject_VectorcallMethod(m, gu, b+144, int32(-2147483645), int32(0))
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dx {
		goto G
	}
	bi = dx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bi
	if bi != 0 {
		dz = bi
		goto bG
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dy {
		goto G
	}
	dz = dy
bG:
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dA
	if dA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	if aL == 0 {
		bx = dv
		goto v
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dB {
		goto F
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dC
	if dC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
F:
	gv = *(*int32)(unsafe.Add(a, uint32(b)+160))
	gw = m.Env.PyDict_Size(m, c)
	a = m.M
	if gv == gw {
		e = h
		f = ar
		goto bw
	}
	dD = h
	dE = ar
bv:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bj
	gx = m.G1
	gy = m.G6
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	m.Env.PyErr_SetString(m, gz, gx+48484)
	a = m.M
	eE = bj
	eF = dD
	eG = dE
	eH = 297
	goto V
bt:
	gW = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if gW != 0 {
		goto bH
	}
	ee = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ee + 10498
	gX = m.G11
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_Format(m, gY, ee+62460, b+64)
	a = m.M
	E = 0
	F = 304
	goto b
bx:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dG {
		goto au
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dH
	if dH != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
au:
	gA = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if gA != 0 {
		goto bI
	}
	dI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dI + 10498
	gB = m.G11
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.Env.PyErr_Format(m, gC, dI+62460, b+80)
	a = m.M
bJ:
	bk = 0
	r = bk
	s = e
	t = f
	u = bk
	v = bk
	w = 301
	goto e
bB:
	dp = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if dp < 0 {
		eC = o
		eD = dn
		goto W
	}
	dq = dp
	goto bC
bD:
	gs = m.Env.PyObject_GetAttr(m, d, dt)
	a = m.M
	i = gs
	goto bE
bK:
	dJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dJ {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dJ + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = d
	af = m.Env.PyNumber_Add(m, V, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = af
	if af == 0 {
		eA = V
		goto X
	}
	dK = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dK {
		goto av
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dL
	if dL != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
av:
	as = 0
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == as {
		at = as
		au = as
		av = as
		goto k
	}
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dM
	gE = m.Env.PyDict_Size(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gE
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dN {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dN + 1
bM:
	dO = 0
	Fn10537(m, dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	gF = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gG = m.Env.PyDict_Size(m, c)
	a = m.M
	if gF != gG {
		d1 = dO
		d2 = dM
		goto aw
	}
	dP = 0
	ag = dP
	ah = dP
bN:
	gH = m.Env.PyDict_Next(m, c, b+160, b+144, b+172)
	a = m.M
	if gH == 0 {
		goto bO
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+144))
	dQ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dQ {
		C = bl
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dQ + 1
	gI = *(*int32)(unsafe.Add(a, uint32(b)+144))
	C = gI
bP:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+172))
	dR = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dR {
		W = bm
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dR + 1
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	W = gJ
bQ:
	if ag == 0 {
		goto H
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dS {
		goto H
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dT
	if dT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
H:
	if ah == 0 {
		goto I
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dU {
		goto I
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dV
	if dV != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
I:
	gK = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[169])))
	gL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(gL)+72))
	if dX == 0 {
		goto bR
	}
	gM = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, d, dW)
	a = m.M
	X = gM
bS:
	bn = 0
	if X == bn {
		at = C
		au = bn
		av = W
		goto k
	}
	dY = m.Env.PySequence_Contains(m, X, C)
	a = m.M
	if 0 <= dY {
		goto bT
	}
	at = C
	au = X
	av = W
k:
	Fn10537(m, at)
	a = m.M
	Fn10537(m, av)
	a = m.M
	r = as
	s = e
	t = f
	u = au
	v = p
	w = 301
	goto e
bI:
	V = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if V != 0 {
		goto bK
	}
	goto bJ
bO:
	d3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d3 {
		goto ax
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d4
	if d4 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ax:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d5
	Fn10537(m, ag)
	a = m.M
	Fn10537(m, ah)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(p)))
	if gU != 1 {
		goto bU
	}
	D = p
J:
	gV = *(*int32)(unsafe.Add(a, uint32(A)+16))
	aN = Fn10604(m, gV, af, D)
	a = m.M
	if aN == 0 {
		eA = D
		goto X
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < d8 {
		goto ay
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = d9
	if d9 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	ea = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ea {
		goto az
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eb
	if eb != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
az:
	ec = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ec {
		ai = e
		aj = f
		goto g
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ed
	if ed != 0 {
		ai = e
		aj = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	ai = e
	aj = f
	goto g
aw:
	gR = m.G1
	gS = m.G6
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	m.Env.PyErr_SetString(m, gT, gR+48484)
	a = m.M
	at = d1
	au = 0
	av = d2
	goto k
bV:
	d1 = C
	d2 = W
	goto aw
bR:
	gN = m.Env.PyObject_GetAttr(m, d, dW)
	a = m.M
	X = gN
	goto bS
bT:
	dZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dZ {
		goto aA
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d0
	if d0 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aA:
	if dY != 1 {
		goto bW
	}
	gO = m.Env.PyDict_SetItem(m, p, C, W)
	a = m.M
	if gO != 0 {
		at = C
		au = bn
		av = W
		goto k
	}
bW:
	gP = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gQ = m.Env.PyDict_Size(m, c)
	a = m.M
	if gP == gQ {
		ag = C
		ah = W
		goto bN
	}
	goto bV
bU:
	aM = m.Env.PyDict_Copy(m, p)
	a = m.M
	if aM == 0 {
		r = 0
		s = e
		t = f
		u = d5
		v = p
		w = 301
		goto e
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d6 {
		D = aM
		goto J
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d7
	if d7 != 0 {
		D = aM
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	D = aM
	goto J
bH:
	ef = 304
	bo = 0
	Y = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if Y == bo {
		E = bo
		F = ef
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eg {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eg + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = d
	j = m.Env.PyNumber_Add(m, Y, k)
	a = m.M
	if j == 0 {
		bp = 0
		r = bp
		s = bp
		t = bp
		u = bo
		v = Y
		w = ef
		goto e
	}
	eh = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eh {
		goto aB
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ei
	if ei != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aB:
	ej = 304
	bq = 0
	q = m.Env.PyDict_Copy(m, c)
	a = m.M
	if q == bq {
		Z = bq
		aa = ej
		ab = j
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(A)+16))
	g0 = *(*int32)(unsafe.Add(a, uint32(br)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(g0)+64))
	if ek == 0 {
		goto a0
	}
	bs = 304
	bt = b + 164
	g1 = m.G1
	g2 = m.Env.Py_EnterRecursiveCall(m, g1+12755)
	a = m.M
	if g2 != 0 {
		aO = bt
		aP = q
		aQ = bs
		aR = j
		goto j
	}
	bu = m.T0[ek].(func(*base.Module, int32, int32, int32) int32)(m, br, j, q)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bu != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+164)) = bu
		aS = bu
		goto Y
	}
	g3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g3 != 0 {
		aO = bt
		aP = q
		aQ = bs
		aR = j
		goto j
	}
	g4 = m.G1
	g5 = m.G20
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	m.Env.PyErr_SetString(m, g6, g4+51292)
	a = m.M
	aO = bt
	aP = q
	aQ = bs
	aR = j
	goto j
}
func Fn10722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, fN, b, p, bH, bI, q, bJ, bK, fO, ba, bb, bL, bM, bN, fP int32
	var fQ, E, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, aN, bY, aO, fR int32
	var fS, fT, e, az, bZ, fU, b0, fV, fW, fX, X, b1, Y, b2, b3, v int32
	var bc, fY, b4, bd, be, fZ, f0, b5, f1, f2, f3, f4, b6, aP, b7, b8 int32
	var b9, ca, cb, cc, f5, cd, f6, ce, f7, f8, F, cf, bf, f9, cg, ga int32
	var ch, gb, gc, t, aA, ci, cj, gd, ge, gf, gg, ck, cl, an, cm, cn int32
	var co, cp, bg, gh, gi, aQ, cq, cr, cs, ct, u, gj, gk, gl, k, gm int32
	var bh, cu, gn, gp, bi, cv, gq, cw, gr, cx, gs, gt, G, cy, bj, gu int32
	var cz, gv, cA, gw, gx, l, cB, cC, cD, gy, cE, gz, gA, gB, cF, gC int32
	var gD, cG, gE, cH, cI, cJ, cK, Z, cL, cM, gF, gG, bk, bl, cN, cO int32
	var gH, aR, aS, aB, bm, bn, r, cP, cQ, cR, cS, aT, c, f, g, h int32
	var i, j, gI, d, cT, cU, cV, cW, cX, cY, gJ, gK, ao, bo, cZ, c0 int32
	var c1, gL, gM, gN, gO, gP, gQ, gR, gS, c2, c3, gT, aa, bp, c4, c5 int32
	var c6, c7, gU, c8, gV, c9, gW, gX, H, bq, br, ap, gY, gZ, aC, da int32
	var db, dc, dd, de, df, bs, n, dg, dh, g0, di, g1, dj, g2, g3, ab int32
	var aU, dk, g4, bt, g5, aD, dl, dm, g6, g7, g8, dn, bu, ac, g9, do int32
	var ha, dp, hb, hc, ad, dq, dr, ds, dt, du, dv, I, hd, bv, ae, he int32
	var dw, bw, dx, bx, dy, hf, w, o, s, dz, dA, dB, dC, hg, hh, hi int32
	var hj, x, hk, dD, hl, dE, hm, hn, y, ho, dF, dG, dH, dI, dJ, dK int32
	var dL, dM, dN, dO, dP, hp, dQ, dR, af, dS, dT, dU, dV, aV, dW, dX int32
	var aE, dY, hq, J, z, hr, dZ, hs, ht, hu, hv, hw, d0, by, d1, bz int32
	var bA, d2, d3, bB, d4, hx, aF, d5, hy, bC, bD, d6, hz, d7, hA, hB int32
	var K, hC, d8, hD, d9, hE, hF, ag, ea, eb, hG, L, ec, ed, ee, ef int32
	var eg, hH, eh, hI, ei, hJ, hK, ah, ej, ek, hL, el, em, en, eo, ep int32
	var eq, aW, er, es, et, aX, eu, ev, ew, aY, ex, ey, ez, aZ, eA, eB int32
	var eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, a0, eP, eQ int32
	var eR, eS, eT, eU, eV, aG, aH, N, O, P, Q, R, S, T, U, V int32
	var aI, aJ, eW, eX, eY, eZ, e0, e1, e2, e3, e4, bE, e5, a1, a2, a3 int32
	var bF, e6, e7, e8, e9, fa, fb, bG, aq, ar, as, at, au, av, aw, ax int32
	var ay, fc, fd, ai, A, B, aj, ak, al, C, D, a4, fe, ff, fg, fh int32
	var a5, fi, fj, a6, fk, fl, fm, fn, fo, fp, fq, fr, fs, aK, a7, aL int32
	var aM, ft, fu, fv, fw, fx, fy, a8, fz, fA, fB, fC, fD, fE, fF, a9 int32
	var hM, hN, hO, fG, fH, fI, fJ, fK, am int32
	var hP, hQ, hR, fL, fM int64
	var hS float64
	_, _, _, _ = fT, fX, gB, hO
	W = 0
	fN = m.G0
	b = fN - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == W {
		am = W
		goto d
	}
	bH = 1
	if bH < l2 {
		goto aH
	}
	bI = bH
aI:
	q = m.Env.PyTuple_FromArray(m, l1+4, bI+-1)
	a = m.M
	if q != 0 {
		goto aJ
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bJ {
		am = W
		goto d
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bK
	if bK == 0 {
		fF = W
		goto N
	}
	am = W
d:
	m.G0 = b + 112
	return am
b:
	fG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fG {
		goto O
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fH
	if fH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	fI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fI {
		goto P
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fJ
	if fJ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
P:
	fK = m.G1
	Fn10566(m, fK+10080, 330, fK+2275)
	a = m.M
	am = W
	goto d
Q:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	a9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9 + 10140
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9 + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9 + 124857
	hM = m.G15
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_Format(m, hN, a9+124398, b+64)
	a = m.M
	goto b
N:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	am = fF
	goto d
aJ:
	fO = m.G1
	hP = *(*int64)(unsafe.Add(a, uint32(fO)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hP
	if l3 == 0 {
		goto R
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ba < 0 {
		goto b
	}
	if ba == 0 {
		goto R
	}
	if l2 == 0 {
		goto aK
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	bL = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bL {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bL + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bb
aK:
	bM = 1
	if l2 < bM {
		goto aM
	}
	bN = bM
aN:
	fP = m.G1
	fQ = Fn10684(m, l3, l1+l2<<2, b+88, p, b+84, bN, ba, fP+10140, 1)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if fQ < 0 {
		goto aO
	}
	if 0 < l2 {
		e = E
		goto q
	}
	bO = (1 - l2) & 7
	if bO == 0 {
		bT = l2
		goto aP
	}
	bP = l2
	bQ = bO
aQ:
	if E == 0 {
		goto Q
	}
	bR = bP + 1
	bS = bQ + -1
	if bS != 0 {
		bP = bR
		bQ = bS
		goto aQ
	}
	bT = bR
aP:
	if uint32(l2+6) < 7 {
		e = E
		goto q
	}
	bU = bT + -1
aR:
	if E == 0 {
		goto Q
	}
	bV = bU + 8
	if bV != 0 {
		bU = bV
		goto aR
	}
	e = E
q:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = az
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	fU = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	if fU != 0 {
		goto aS
	}
	b0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b0 + 10470
	fV = m.G11
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_Format(m, fW, b0+62460, b+32)
	a = m.M
	aI = az
	aJ = 332
i:
	eW = 0
	eX = aI
	eY = aJ
aT:
	eZ = 0
	e0 = eW
	e1 = eZ
	e2 = eX
	e3 = eZ
	e4 = eY
aU:
	bE = 0
	ai = e0
	A = bE
	B = e1
	aj = e2
	ak = e3
	al = e4
	C = bE
	D = bE
e:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a4 == 0 {
		goto r
	}
	fe = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fe {
		goto r
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ff
	if ff != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
r:
	if A == 0 {
		goto s
	}
	fg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fg {
		goto s
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fh
	if fh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a5 == 0 {
		goto t
	}
	fi = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fi {
		goto t
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fj
	if fj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
t:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a6 == 0 {
		goto u
	}
	fk = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fk {
		goto u
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fl
	if fl != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
u:
	if D == 0 {
		goto v
	}
	fm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fm {
		goto v
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fn
	if fn != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
v:
	if C == 0 {
		goto w
	}
	fo = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fo {
		goto w
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fp
	if fp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	if B == 0 {
		goto x
	}
	fq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fq {
		goto x
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fr
	if fr != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	fs = m.G1
	Fn10566(m, fs+10080, al, fs+2275)
	a = m.M
	aK = ai
	a7 = 0
	aL = aj
	aM = ak
aV:
	if aL == 0 {
		goto y
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ft {
		goto y
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fu
	if fu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
y:
	if aK == 0 {
		goto z
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fv {
		goto z
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fw
	if fw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
z:
	if aM == 0 {
		goto A
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fx {
		goto A
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fy
	if fy != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
A:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a8 == 0 {
		goto B
	}
	fz = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fz {
		goto B
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fA
	if fA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
B:
	fB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fB {
		goto S
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fC
	if fC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	fD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fD {
		am = a7
		goto d
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fE
	if fE != 0 {
		am = a7
		goto d
	}
	fF = a7
	goto N
aH:
	bI = l2
	goto aI
R:
	if l2 < 1 {
		goto aW
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bY {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bY + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	e = aN
	goto q
aM:
	bN = l2
	goto aN
aO:
	if E == 0 {
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bW {
		goto b
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bX
	if bX != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto b
aW:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aO + 10140
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aO + 124857
	fR = m.G15
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_Format(m, fS, aO+124398, b)
	a = m.M
	goto b
j:
	fc = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fc {
		ai = aq
		A = as
		B = at
		aj = au
		ak = av
		al = aw
		C = ax
		D = ay
		goto e
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fd
	if fd != 0 {
		ai = aq
		A = as
		B = at
		aj = au
		ak = av
		al = aw
		C = ax
		D = ay
		goto e
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	ai = aq
	A = as
	B = at
	aj = au
	ak = av
	al = aw
	C = ax
	D = ay
	goto e
T:
	bG = 0
	aq = e6
	ar = e7
	as = bG
	at = e8
	au = e9
	av = fa
	aw = fb
	ax = bG
	ay = bG
	goto j
k:
	bF = 0
	e6 = bF
	e7 = a1
	e8 = bF
	e9 = a2
	fa = bF
	fb = a3
	goto T
U:
	a1 = e5
	a2 = 0
	a3 = 332
	goto k
aS:
	X = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if X == 0 {
		aI = az
		aJ = 332
		goto i
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b1 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b1 + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = e
	Y = m.Env.PyNumber_Add(m, X, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	if Y == 0 {
		e5 = X
		goto U
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b2 {
		goto V
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b3
	if b3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
V:
	v = m.Env.PyDict_Copy(m, p)
	a = m.M
	if v == 0 {
		aI = 0
		aJ = 332
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(fY)+64))
	if b4 == 0 {
		goto aZ
	}
	bd = 332
	be = 0
	fZ = m.G1
	f0 = m.Env.Py_EnterRecursiveCall(m, fZ+12755)
	a = m.M
	if f0 != 0 {
		a1 = v
		a2 = be
		a3 = bd
		goto k
	}
	b5 = m.T0[b4].(func(*base.Module, int32, int32, int32) int32)(m, bc, Y, v)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b5 != 0 {
		aP = b5
		goto W
	}
	f1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f1 != 0 {
		a1 = v
		a2 = be
		a3 = bd
		goto k
	}
	f2 = m.G1
	f3 = m.G20
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	m.Env.PyErr_SetString(m, f4, f2+51292)
	a = m.M
	a1 = v
	a2 = be
	a3 = bd
	goto k
W:
	b7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b7 {
		goto X
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b8
	if b8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b9 {
		goto Y
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ca
	if ca != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Y:
	cb = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cb {
		goto Z
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cc
	if cc != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
Z:
	f5 = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[175])))
	f6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if ce == 0 {
		goto a0
	}
	f7 = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, e, cd)
	a = m.M
	F = f7
a1:
	cf = 334
	bf = 0
	if F == bf {
		aI = bf
		aJ = cf
		goto i
	}
	f9 = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[176])))
	ga = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(ga)+72))
	if ch == 0 {
		goto a2
	}
	gb = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, F, cg)
	a = m.M
	t = gb
a3:
	if t != 0 {
		goto a4
	}
	aA = 0
	ai = aA
	A = F
	B = aA
	aj = bf
	ak = aA
	al = cf
	C = aA
	D = aA
	goto e
aZ:
	b6 = m.Env.PyObject_Call(m, bc, Y, v)
	a = m.M
	if b6 == 0 {
		e5 = v
		goto U
	}
	aP = b6
	goto W
a0:
	f8 = m.Env.PyObject_GetAttr(m, e, cd)
	a = m.M
	F = f8
	goto a1
a2:
	gc = m.Env.PyObject_GetAttr(m, F, cg)
	a = m.M
	t = gc
	goto a3
a4:
	ci = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ci {
		goto aa
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cj
	if cj != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aa:
	gd = m.G18
	if t == gd {
		goto ab
	}
	ge = m.G17
	if t == ge {
		goto ab
	}
	gf = m.G5
	if t != gf {
		goto a5
	}
ab:
	gg = m.G18
	cm = base.B2i32(t == gg)
a6:
	cn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cn {
		goto ac
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = co
	if co != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ac:
	if cm == 0 {
		goto l
	}
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cp {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cp + 1
a7:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bg
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	aQ = m.Env.PyObject_VectorcallMethod(m, gi, b+88, int32(-2147483647), bg)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cq {
		goto ad
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cr
	if cr != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	if aQ != 0 {
		goto a8
	}
	aI = bg
	aJ = 335
	goto i
c:
	if O == 0 {
		ai = N
		A = P
		B = Q
		aj = R
		ak = S
		al = T
		C = U
		D = V
		goto e
	}
	aq = N
	ar = O
	as = P
	at = Q
	au = R
	av = S
	aw = T
	ax = U
	ay = V
	goto j
a5:
	ck = 0
	cl = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if ck <= cl {
		cm = cl
		goto a6
	}
	an = 0
	N = an
	O = t
	P = ck
	Q = an
	R = an
	S = an
	T = 334
	U = an
	V = an
	goto c
l:
	u = 0
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[178])))
	gl = m.Env.PyObject_HasAttrWithError(m, e, gk)
	a = m.M
	switch gl + 1 {
	case 0:
		ai = u
		A = u
		B = u
		aj = u
		ak = u
		al = 337
		C = u
		D = u
		goto e
	case 1:
		eH = u
		eI = u
		eJ = u
		goto ae
	default:
	}
	k = m.Env.PyDict_New(m)
	a = m.M
	if k != 0 {
		goto a9
	}
	eW = u
	eX = 0
	eY = 342
	goto aT
a8:
	cs = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cs {
		goto l
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ct
	if ct != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto l
f:
	aH = 0
	N = aH
	O = bi
	P = aG
	Q = aH
	R = k
	S = aH
	T = cy
	U = aH
	V = aH
	goto c
af:
	eV = 0
	aq = eP
	ar = eQ
	as = eR
	at = eS
	au = k
	av = eT
	aw = eU
	ax = eV
	ay = eV
	goto j
m:
	eP = c
	eQ = n
	eR = r
	eS = a0
	eT = d
	eU = 344
	goto af
ag:
	eO = 0
	Fn10554(m, I, o, w, s)
	a = m.M
	N = c
	O = n
	P = r
	Q = aE
	R = k
	S = d
	T = 347
	U = eO
	V = eO
	goto c
ae:
	eK = m.G5
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < eL {
		eN = eK
		goto ba
	}
	eM = m.G5
	*(*int32)(unsafe.Add(a, uint32(eM))) = eL + 1
	eN = eM
ba:
	aK = eJ
	a7 = eN
	aL = eI
	aM = eH
	goto aV
a9:
	gm = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[179])))
	cu = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cu {
		bi = bh
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cu + 1
	gn = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[179])))
	bi = gp
bb:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cv
	gq = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[175])))
	gr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(gr)+72))
	if cx == cv {
		goto bc
	}
	gs = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, e, cw)
	a = m.M
	G = gs
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	cy = 343
	bj = 0
	if G == bj {
		aG = bj
		goto f
	}
	gu = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[169])))
	gv = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(gv)+72))
	if cA == 0 {
		goto be
	}
	gw = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, G, cz)
	a = m.M
	l = gw
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	if l == 0 {
		aG = bj
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cB {
		goto ah
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cC
	if cC != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ah:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cD
	gy = m.G5
	if l != gy {
		goto bg
	}
	cE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cE + 22916
	gz = m.G4
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = m.Env.PyErr_Format(m, gA, cE+124562, b+48)
	a = m.M
	aG = cD
	goto f
bc:
	gt = m.Env.PyObject_GetAttr(m, e, cw)
	a = m.M
	G = gt
	goto bd
be:
	gx = m.Env.PyObject_GetAttr(m, G, cz)
	a = m.M
	l = gx
	goto bf
bg:
	cF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gC = m.G16
	gD = m.G1
	if cF == gC {
		goto bh
	}
	cG = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[180])))
	gE = m.G35
	if cF != gE {
		goto bi
	}
bh:
	cH = m.Env.PyDict_Size(m, l)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(l)))
	if cI <= 1073741823 {
		goto bj
	}
	aB = l
	bm = cH
	bn = 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	if aB != 0 {
		r = aB
		cP = bm
		cQ = bn
		goto aj
	}
	aG = 0
	goto f
aj:
	cR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cR {
		goto ak
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cS
	if cS != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ak:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aT
	f = bi
	h = aT
	j = aT
	c = f
	g = h
	i = j
a:
	gI = Fn10716(m, r, cP, b+104, 0, b+108, cQ)
	a = m.M
	switch gI + 1 {
	case 0:
		goto bk
	case 1:
		goto bl
	default:
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if i == 0 {
		goto C
	}
	cT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cT {
		goto C
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cU
	if cU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cV {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cV + 1
bm:
	if g == 0 {
		goto D
	}
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cW {
		goto D
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cX
	if cX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gJ = m.G26
	gK = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[181])))
	if cY != gJ {
		goto bn
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bo&1 == 0 {
		goto bo
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cZ {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cZ + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	n = ao
bq:
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dg {
		goto al
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dh
	if dh != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	g0 = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[182])))
	g1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(g1)+72))
	if dj == 0 {
		goto br
	}
	g2 = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, d, di)
	a = m.M
	ab = g2
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	aU = 0
	if ab == aU {
		a0 = aU
		goto m
	}
	dk = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[166])))
	bt = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[183])))
	g5 = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, g4, bt, g5)
	a = m.M
	if aD == 0 {
		goto bt
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dl {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dl + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aD
	ac = aD
bv:
	g9 = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[184])))
	ha = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(ha)+72))
	if dp == 0 {
		goto bw
	}
	hb = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, ac, do)
	a = m.M
	ad = hb
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	if ad == 0 {
		a0 = aU
		goto m
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dq {
		goto am
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dr
	if dr != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ds = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ds {
		goto an
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dt
	if dt != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	du = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < du {
		goto ao
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dv
	if dv != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	if ab != ad {
		f = n
		h = c
		j = d
		c = f
		g = h
		i = j
		goto a
	}
	I = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hd = *(*int32)(unsafe.Add(a, uint32(I)+92))
	bv = hd
by:
	ae = *(*int32)(unsafe.Add(a, uint32(bv)))
	if ae == 0 {
		goto bz
	}
	he = m.G5
	if ae != he {
		goto bA
	}
bz:
	dw = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if dw != 0 {
		bv = dw
		goto by
	}
	bw = 0
	w = bw
	o = bw
	s = bw
bB:
	dz = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+52))
	dB = *(*int32)(unsafe.Add(a, uint32(dz)+56))
	if dB == 0 {
		goto ap
	}
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	if dC == 0 {
		goto ap
	}
	hg = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, q, c)
	a = m.M
	x = hg
aq:
	if x == 0 {
		goto bC
	}
	hk = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[185])))
	hl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(hl)+72))
	if dE == 0 {
		goto bD
	}
	hm = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, d, dD)
	a = m.M
	y = hm
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	if y == 0 {
		goto ar
	}
	ho = m.Env.PyDict_SetItem(m, k, y, x)
	a = m.M
	if ho < 0 {
		goto ar
	}
	dF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dF {
		goto as
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dG
	if dG != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dH {
		goto at
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dI
	if dI != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
at:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dJ
	if o == dJ {
		goto E
	}
	dK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dK {
		goto E
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dL
	if dL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	if w == 0 {
		goto F
	}
	dM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dM {
		goto F
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dN
	if dN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	if s == 0 {
		f = n
		h = c
		j = d
		c = f
		g = h
		i = j
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dO {
		f = n
		h = c
		j = d
		c = f
		g = h
		i = j
		goto a
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dP
	if dP != 0 {
		f = n
		h = c
		j = d
		c = f
		g = h
		i = j
		goto a
	}
bF:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	f = n
	h = c
	j = d
	c = f
	g = h
	i = j
	goto a
au:
	r = Z
	cP = 0
	cQ = cK
	goto aj
bi:
	if cG == 0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	cK = 0
	Z = m.Env.PyObject_VectorcallMethod(m, cG, b+88, int32(-2147483647), cK)
	a = m.M
	if Z != 0 {
		goto bH
	}
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cL
	aG = cL
	goto f
bj:
	cJ = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = cI + cJ
	aB = l
	bm = cH
	bn = cJ
	goto ai
n:
	aB = aR
	bm = aS
	bn = 0
	goto ai
bG:
	gH = m.Env.PyObject_GetIter(m, l)
	a = m.M
	aR = gH
	aS = 0
	goto n
bH:
	cM = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	gF = m.G13
	if cM == gF {
		goto au
	}
	gG = m.G14
	if cM == gG {
		goto au
	}
	bk = m.Env.PyObject_GetIter(m, Z)
	a = m.M
	bl = 0
	cN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cN {
		aR = bk
		aS = bl
		goto n
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cO
	if cO != 0 {
		aR = bk
		aS = bl
		goto n
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	aR = bk
	aS = bl
	goto n
bk:
	bs = 0
	N = g
	O = c
	P = r
	Q = bs
	R = k
	S = i
	T = cy
	U = bs
	V = bs
	goto c
bl:
	c4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c4 {
		goto av
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c5
	if c5 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
av:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c6 {
		goto aw
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c7
	if c7 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aw:
	gU = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[178])))
	gV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(gV)+72))
	if c9 == 0 {
		goto bI
	}
	gW = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, e, c8)
	a = m.M
	H = gW
bJ:
	bq = 0
	br = 351
	if H != 0 {
		goto bK
	}
	e0 = g
	e1 = bq
	e2 = k
	e3 = i
	e4 = br
	goto aU
g:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	if aa != 0 {
		n = aa
		goto bq
	}
	bp = 0
	aq = c
	ar = c
	as = r
	at = bp
	au = k
	av = d
	aw = 343
	ax = bp
	ay = bp
	goto j
bL:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if c0 != 0 {
		goto bM
	}
	c3 = c2
bN:
	gT = m.Env.PyLong_FromLong(m, c3+1)
	a = m.M
	aa = gT
	goto g
bn:
	gQ = m.G10
	if cY != gQ {
		goto bO
	}
	hS = *(*float64)(unsafe.Add(a, uint32(c)+8))
	gR = m.Env.PyFloat_FromDouble(m, base.F64_add(hS, float64(1)))
	a = m.M
	aa = gR
	goto g
bo:
	c0 = bo & 2
	c1 = int32(uint32(bo) >> 3)
	if c1 == 1 {
		goto bL
	}
	if c1 != 2 {
		goto bP
	}
	hQ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	hR = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	fL = hQ<<30 | hR
	if c0 != 0 {
		goto bQ
	}
	fM = fL
bR:
	gL = m.Env.PyLong_FromLongLong(m, fM+1)
	a = m.M
	aa = gL
	goto g
bP:
	gM = m.G26
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+48))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, c, ao)
	a = m.M
	aa = gP
	goto g
bQ:
	fM = 0 - fL
	goto bR
bO:
	gS = m.Env.PyNumber_Add(m, c, ao)
	a = m.M
	aa = gS
	goto g
bM:
	c3 = 0 - c2
	goto bN
bI:
	gX = m.Env.PyObject_GetAttr(m, e, c8)
	a = m.M
	H = gX
	goto bJ
bK:
	ap = m.Env.PyDict_Copy(m, k)
	a = m.M
	if ap == 0 {
		e6 = g
		e7 = H
		e8 = bq
		e9 = k
		fa = i
		fb = br
		goto T
	}
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[186])))
	aC = Fn10604(m, H, gZ, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aC
	if aC == 0 {
		eP = g
		eQ = H
		eR = ap
		eS = bq
		eT = i
		eU = br
		goto af
	}
	da = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < da {
		goto ax
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = db
	if db != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ax:
	dc = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dc {
		goto ay
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dd
	if dd != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ay:
	de = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < de {
		goto az
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = df
	if df != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	eH = i
	eI = k
	eJ = g
	goto ae
br:
	g3 = m.Env.PyObject_GetAttr(m, d, di)
	a = m.M
	ab = g3
	goto bs
bt:
	dm = m.Env.PyErr_Occurred(m)
	a = m.M
	if dm == 0 {
		goto aA
	}
	g6 = m.G22
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = m.Env.PyErr_GivenExceptionMatches(m, dm, g7)
	a = m.M
	if g8 != 0 {
		goto bS
	}
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dn
	a0 = dn
	goto m
aA:
	bu = Fn10572(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bu
	if bu == 0 {
		a0 = aU
		goto m
	}
	ac = bu
	goto bv
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
bw:
	hc = m.Env.PyObject_GetAttr(m, ac, do)
	a = m.M
	ad = hc
	goto bx
bA:
	dx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dx {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dx + 1
bT:
	bx = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dy {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dy + 1
bU:
	hf = m.Env.PyException_GetTraceback(m, ae)
	a = m.M
	w = ae
	o = bx
	s = hf
	goto bB
ap:
	if dA == 0 {
		goto bV
	}
	hh = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	if hh != 0 {
		hi = Fn10573(m, q, c)
		a = m.M
		x = hi
		goto aq
	}
bV:
	hj = Fn10574(m, q, c)
	a = m.M
	x = hj
	goto aq
o:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dS
	if af == dS {
		goto G
	}
	dT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dT {
		goto G
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dU
	if dU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
G:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dV
	aV = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aV == dV {
		goto H
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dW {
		goto H
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dX
	if dX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
H:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aE
	dY = *(*int32)(unsafe.Add(a, uint32(I)+88))
	hq = m.G21
	if dY == aE {
		goto ag
	}
	J = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	z = *(*int32)(unsafe.Add(a, uint32(hq)))
	if J == z {
		goto bW
	}
	hr = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(hr)+84))
	if dZ&67108864 == 0 {
		goto bX
	}
	hs = Fn10569(m, J, z)
	a = m.M
	bC = hs
aB:
	if bC == 0 {
		goto ag
	}
bW:
	bD = m.G1
	Fn10566(m, bD+10080, 347, bD+2275)
	a = m.M
	Fn10700(m, I, b+96, b+108, b+100)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[185])))
	hz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(hz)+72))
	if d7 == 0 {
		goto bY
	}
	hA = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, d, d6)
	a = m.M
	K = hA
bZ:
	if K != 0 {
		goto b0
	}
	ea = 0
b1:
	Fn10554(m, I, o, w, s)
	a = m.M
	N = c
	O = n
	P = r
	Q = aE
	R = k
	S = d
	T = 349
	U = 0
	V = ea
	goto c
ar:
	dQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dQ {
		af = y
		goto o
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dR
	if dR != 0 {
		af = y
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	af = y
	goto o
bC:
	hp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	af = hp
	goto o
bD:
	hn = m.Env.PyObject_GetAttr(m, d, dD)
	a = m.M
	y = hn
	goto bE
bX:
	ht = *(*int32)(unsafe.Add(a, uint32(J)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+84))
	if -1 < hu {
		goto p
	}
	if -1 < dZ {
		goto p
	}
	hv = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if hv&1073741824 == 0 {
		goto p
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if hw&64 == 0 {
		goto p
	}
	d0 = 1
	if J == z {
		aF = d0
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(J)+172))
	if by == 0 {
		goto b2
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(by)+8))
	if 1 <= d1 {
		goto b3
	}
	d5 = 0
b4:
	bC = d5
	goto aB
p:
	hy = m.Env.PyErr_GivenExceptionMatches(m, J, z)
	a = m.M
	bC = hy
	goto aB
h:
	d5 = aF
	goto b4
b2:
	bB = J
b5:
	if bB == 0 {
		goto b6
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bB)+128))
	if d4 != z {
		bB = d4
		goto b5
	}
	aF = d0
	goto h
b3:
	bz = by + 16
	bA = d1 + -1
b7:
	d2 = *(*int32)(unsafe.Add(a, uint32(bz)))
	d3 = base.B2i32(d2 == z)
	if d2 == z {
		aF = d3
		goto h
	}
	if bA != 0 {
		bz = bz + 4
		bA = bA + -1
		goto b7
	}
	aF = d3
	goto h
b6:
	hx = m.G24
	aF = base.B2i32(z == hx)
	goto h
bY:
	hB = m.Env.PyObject_GetAttr(m, d, d6)
	a = m.M
	K = hB
	goto bZ
b8:
	eb = m.Env.PyDict_GetItemWithError(m, p, K)
	a = m.M
	if eb != 0 {
		L = eb
		goto aC
	}
	hG = m.Env.PyErr_Occurred(m)
	a = m.M
	if hG == 0 {
		L = ag
		goto aC
	}
	Fn10554(m, I, o, w, s)
	a = m.M
	N = c
	O = n
	P = r
	Q = aE
	R = k
	S = d
	T = 349
	U = ag
	V = K
	goto c
b0:
	hC = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[187])))
	hD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(hD)+72))
	if d9 == 0 {
		goto b9
	}
	hE = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, d, d8)
	a = m.M
	ag = hE
ca:
	if ag != 0 {
		goto b8
	}
	ea = K
	goto b1
b9:
	hF = m.Env.PyObject_GetAttr(m, d, d8)
	a = m.M
	ag = hF
	goto ca
aC:
	ec = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ec {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ec + 1
cb:
	ed = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ed {
		goto aD
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ee
	if ee != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aD:
	ef = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ef {
		goto aE
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eg
	if eg != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aE:
	hH = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[185])))
	hI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if ei == 0 {
		goto cc
	}
	hJ = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, d, eh)
	a = m.M
	ah = hJ
cd:
	if ah != 0 {
		goto ce
	}
	ej = 0
	el = ej
	em = ej
cf:
	Fn10554(m, I, o, w, s)
	a = m.M
	N = c
	O = n
	P = r
	Q = L
	R = k
	S = d
	T = 349
	U = el
	V = em
	goto c
cc:
	hK = m.Env.PyObject_GetAttr(m, d, eh)
	a = m.M
	ah = hK
	goto cd
cg:
	en = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < en {
		goto aF
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eo
	if eo != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aF:
	ep = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ep {
		goto aG
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eq
	if eq != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aG:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aW == 0 {
		goto I
	}
	er = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < er {
		goto I
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = es
	if es != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
I:
	et = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = et
	aX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aX == et {
		goto J
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eu {
		goto J
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ev
	if ev != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
J:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ew
	aY = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aY == ew {
		goto K
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ex {
		goto K
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ey
	if ey != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
K:
	ez = *(*int32)(unsafe.Add(a, uint32(I)+92))
	aZ = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = w
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eA
	if aZ == eA {
		goto L
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eB {
		goto L
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eC
	if eC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
L:
	if o == 0 {
		goto M
	}
	eD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eD {
		goto M
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eE
	if eE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	if s == 0 {
		f = n
		h = c
		j = d
		c = f
		g = h
		i = j
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eF {
		f = n
		h = c
		j = d
		c = f
		g = h
		i = j
		goto a
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eG
	if eG != 0 {
		f = n
		h = c
		j = d
		c = f
		g = h
		i = j
		goto a
	}
	goto bF
ce:
	ek = 0
	hL = m.Env.PyDict_SetItem(m, k, ah, L)
	a = m.M
	if ek <= hL {
		goto cg
	}
	el = ah
	em = ek
	goto cf
}
