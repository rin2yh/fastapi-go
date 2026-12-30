//go:build !arm64 && !amd64

package p70

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p69"
	"unsafe"
)

func Fn1363(m *base.Module, l0 int32) int32 {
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
	bK = m.Env.PyImport_AddModuleRef(m, bJ+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[2]))) = bK
	if bK == 0 {
		O = aB
		goto f
	}
	bL = m.G1
	bM = m.Env.PyImport_AddModuleRef(m, bL+63466)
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
	e5 = m.Env.PyObject_SetAttrString(m, e3, aX+95811, e4)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aZ + 21965
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aZ + 54375
	bP = b + 48
	e7 = m.Env.PyOS_snprintf(m, bP, int32(200), aZ+72655, b+bO)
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
	bT = m.Env.PyBytes_FromStringAndSize(m, bS+125320, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[5]))) = bT
	if bT == a2 {
		O = a2
		goto f
	}
	a3 = 0
	bU = m.G1
	bV = m.Env.PyUnicode_FromStringAndSize(m, bU+125320, a3)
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
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(bW+187328+aC))))
	bX = fa & 31
	bY = 0
	aD = m.Env.PyUnicode_DecodeUTF8(m, bW+187424+a5, bX, bY)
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
	*(*int32)(unsafe.Add(a, uint32(fc+961924+aC+24))) = aE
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
	gl = m.Env.PyDict_GetItemString(m, a8, gk+21965)
	a = m.M
	if gl != 0 {
		goto au
	}
	b0 = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[0])))
	gn = m.Env.PyDict_SetItemString(m, a8, b0+21965, gm)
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
	Fn1362(m, bg)
	a = m.M
	Fn1362(m, bf)
	a = m.M
	Fn1362(m, bh)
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
	gG = m.Env.PyErr_Format(m, gF, gD+109908, b)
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
	m.Env.PyErr_SetString(m, e2, e0+120162)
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
	al = Fn1364(m, b+48)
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
	i = Fn1365(m, gM)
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
	l = Fn1365(m, gO)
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
	n = Fn1365(m, gQ)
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
	v = Fn1365(m, gS)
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
	y = Fn1365(m, gU)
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
	E = Fn1365(m, gW)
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
	N = Fn1365(m, gY)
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
	S = Fn1365(m, g0)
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
	ae = Fn1365(m, g2)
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
	af = Fn1364(m, b+48)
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
	dm = Fn1366(m, bk)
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
	dq = Fn1366(m, bl)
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
	bt = m.Env.PyCode_NewEmpty(m, eg+3905, eg+21960, c)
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
	m.Env.PyErr_SetString(m, hB, hz+21960)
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
	ep = m.Env.PyCode_NewEmpty(m, eo+3905, eo+21960, c)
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
func Fn3763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eQ = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eQ
	gx = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[33])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = at + 58341
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at + 27635
	eT = m.G15
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_Format(m, eU, at+124861, b)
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
	Fn3457(m, eO+58328, 1372, eO+4472)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aY + 58341
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aY + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aY + 27635
	gu = m.G15
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_Format(m, gv, aY+124861, b+32)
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
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[34])))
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
	e9 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[35])))
	bd = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[36])))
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
	af = Fn3468(m, L, ax, ay, cl)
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
	n = fv + 4472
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
	Fn3457(m, gs+58328, al, am)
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
	eX = Fn3584(m, l3, bB, b+64, a6, b+56, l2, as, eW+58341, a6)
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
	eS = Fn3584(m, l3, bB, b+64, a3, b+56, l2, as, eR+58341, a3)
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
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[37])))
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
	am = gr + 4472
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
	C = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[38])))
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
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[39])))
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
	G = gn + 4472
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
	n = fg + 4472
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
	n = fe + 4472
	goto a
af:
	be = Fn3476(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = be
	ff = m.G1
	if be != 0 {
		x = be
		goto aM
	}
	k = c
	l = 1382
	n = ff + 4472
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
	b1 = e8 + 4472
be:
	fi = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(fi)+84))
	if b2&67108864 == 0 {
		goto bf
	}
	fj = Fn3474(m, K, w)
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
	n = fo + 4472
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
	fz = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[35])))
	bo = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[40])))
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
	cA = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[41])))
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
	ah = Fn3468(m, O, aA, aB, cI)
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
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[42])))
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
	n = ge + 4472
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
	n = gf + 4472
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
	fO = Fn3474(m, P, A)
	a = m.M
	bu = fO
ar:
	if bu == 0 {
		t = aH
		goto e
	}
L:
	dr = m.G1
	Fn3457(m, dr+58328, 1384, dr+4472)
	a = m.M
	Fn3458(m, U, b+124, b+116, b+120)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ds = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ds {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ds + 1
bF:
	fW = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[43])))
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
	Fn3438(m, aI)
	a = m.M
	Fn3438(m, aK)
	a = m.M
	Fn3700(m, aL, b+100, b+96, b+92)
	a = m.M
	Fn3458(m, aL, b+112, b+108, b+104)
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
	Fn3459(m, aL, f8, f9, ga)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn3496(m, aL, gb, gc, gd)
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
	cz = Fn3476(m, bo)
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
	f0 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[35])))
	bw = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[44])))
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
	dA = Fn3699(m, B, Q)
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
	Fn3496(m, f5, f6, g, f7)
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
	dz = Fn3476(m, bw)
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
		n = gg + 4472
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	gh = m.G1
	k = c
	l = t
	n = gh + 4472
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
func Fn4089(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn3947(m, ao)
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
	Fn4044(m)
	a = m.M
	Fn3936(m, fi+52982, x, fi+2454)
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
	m.Env.PyErr_SetString(m, fo, fm+36591)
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
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[45])))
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
	Fn4045(m, z, b+16, b+12, b+8)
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
	gL = Fn4071(m, L, C)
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
	Fn3936(m, d6+52936, q, d6+2454)
	a = m.M
	Fn4045(m, l1, b+24, b+28, b+20)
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
	aP = Fn3935(m, N, aN, aO, ed)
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
	fE = Fn4090(m, P)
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
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[46])))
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
	dg = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[47])))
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
	f5 = Fn3958(m, cS, f4)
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
	dH = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[48])))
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
	J = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[49])))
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
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[50])))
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
	dy = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[48])))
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
	g5 = Fn4090(m, ak)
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
func Fn4651(m *base.Module, l0 int32) int32 {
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
	bC = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[51])))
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
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[51]))) = l0
	aN = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[52]))) = aN
	a4 = 0
	if aN != 0 {
		goto ah
	}
	d = a4
	e = 1
a:
	hX = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[51])))
	if eO == 0 {
		goto ai
	}
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[52])))
	if d^1|base.B2i32(hZ == 0) != 0 {
		a3 = eO
		goto aj
	}
	bA = m.G1
	Fn4666(m, bA+74110, e, bA+3647)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[51])))
	if eP == 0 {
		goto e
	}
	a3 = eP
aj:
	h0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[51]))) = 0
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
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[51])))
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
	m.Env.PyErr_SetString(m, eX, eV+124215)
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
	bH = m.Env.PyImport_AddModuleRef(m, bG+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[53]))) = bH
	if bH == 0 {
		d = a4
		e = 1
		goto a
	}
	bI = m.G1
	bJ = m.Env.PyImport_AddModuleRef(m, bI+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[54]))) = bJ
	if bJ == 0 {
		d = a4
		e = 1
		goto a
	}
	bK = 0
	a5 = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[51])))
	eZ = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[53])))
	e0 = m.Env.PyObject_SetAttrString(m, eY, a5+95811, eZ)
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
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a7 + 74115
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a7 + 54375
	bM = c + 48
	e2 = m.Env.PyOS_snprintf(m, bM, int32(200), a7+72655, c+bL)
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
	*(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[55]))) = bP
	if bP == 0 {
		d = bO
		e = 1
		goto a
	}
	bQ = 0
	bR = m.G1
	bS = m.Env.PyBytes_FromStringAndSize(m, bR+125320, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[56]))) = bS
	if bS == 0 {
		d = bQ
		e = 1
		goto a
	}
	bT = 0
	bU = m.G1
	bV = m.Env.PyUnicode_FromStringAndSize(m, bU+125320, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[57]))) = bV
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
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(e5+343888+ba))))
	U = bX
	aO = e6 | 65280
	H = ba + 1
ap:
	if aO&1 == 0 {
		goto aq
	}
	e7 = m.G1
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(e7+343888+H))))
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
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(fc+343552+aS))))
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
	b0 = e9 + 343888 + H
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
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(fa+343888+H+2))))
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
	m.Env.PyErr_SetString(m, hW, hU+71636)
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
	*(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[58]))) = b8
	if b8 == 0 {
		goto h
	}
	fg = m.G1
	b9 = m.Env.PyBytes_FromStringAndSize(m, aq+232, int32(21))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[59]))) = b9
	if b9 == 0 {
		goto h
	}
	fh = m.G1
	ca = m.Env.PyBytes_FromStringAndSize(m, aq+253, int32(37))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[60]))) = ca
	if ca == 0 {
		goto h
	}
	fi = m.G1
	cb = m.Env.PyBytes_FromStringAndSize(m, aq+290, int32(28))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[61]))) = cb
	if cb == 0 {
		goto h
	}
	fj = m.G1
	cc = m.Env.PyBytes_FromStringAndSize(m, aq+318, int32(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[62]))) = cc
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
	fl = *(*int32)(unsafe.Add(a, uint32(fk+990852+bi)))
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
	ci = Fn4652(m, 0, ch+835392, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[63]))) = ci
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
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[63])))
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
	*(*int32)(unsafe.Add(a, uint32(fe+990852+aS+116))) = aU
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
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[64])))
	if fu == 0 {
		goto aD
	}
	bj = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[51])))
	fw = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[65])))
	fx = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[66])))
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
	fA = m.Env.PyDict_GetItemString(m, bk, fz+74115)
	a = m.M
	if fA != 0 {
		goto aE
	}
	cm = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[51])))
	fC = m.Env.PyDict_SetItemString(m, bk, cm+74115, fB)
	a = m.M
	if fC < 0 {
		goto d
	}
aE:
	t = m.G1
	bl = m.G16
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[67]))) = bl
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[68]))) = bl
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[69]))) = bl
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[70]))) = t + 991292
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[71]))) = t + 991248
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[72]))) = t + 991240
	fD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fD
	cn = 1
	co = m.Env.PyTuple_FromArray(m, c+48, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[74]))) = co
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
	fE = Fn4653(m)
	a = m.M
	if fE < 0 {
		goto d
	}
	fF = Fn4654(m)
	a = m.M
	if fF < 0 {
		goto d
	}
	fG = Fn4655(m)
	a = m.M
	if fG < 0 {
		goto d
	}
	bm = m.G1
	h7 = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = h7
	fH = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fH
	as = 1
	fI = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[77])))
	r = Fn4656(m, fI, c+48, 3)
	a = m.M
	if r == 0 {
		d = as
		e = 5
		goto a
	}
	bn = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[76])))
	cq = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[78])))
	V = 5
	cr = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[75])))
	W = Fn4657(m, r, cr)
	a = m.M
	if W == 0 {
		F = V
		G = r
		goto f
	}
	cs = 0
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[52])))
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
	X = Fn4657(m, r, cq)
	a = m.M
	if X == 0 {
		F = V
		G = r
		goto f
	}
	cv = 0
	fM = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[52])))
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
	Y = Fn4657(m, r, cp)
	a = m.M
	if Y == 0 {
		F = V
		G = r
		goto f
	}
	cy = 0
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[52])))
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
	fS = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[80])))
	I = Fn4656(m, fT, c+48, 1)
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
	cF = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[79])))
	Z = Fn4657(m, I, cF)
	a = m.M
	if Z == 0 {
		F = cE
		G = I
		goto f
	}
	cG = 0
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[52])))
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
	fY = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[82])))
	J = Fn4656(m, fZ, c+48, 1)
	a = m.M
	if J == 0 {
		d = 1
		e = 7
		goto a
	}
	cM = 7
	f0 = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[81])))
	aa = Fn4657(m, J, cN)
	a = m.M
	if aa == 0 {
		F = cM
		G = J
		goto f
	}
	cO = 0
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[52])))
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
	f4 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[86])))
	s = Fn4656(m, f7, c+48, 3)
	a = m.M
	if s == 0 {
		d = 1
		e = 8
		goto a
	}
	bo = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[85])))
	cU = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[84])))
	ab = 8
	cV = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[83])))
	ac = Fn4657(m, s, cV)
	a = m.M
	if ac == 0 {
		F = ab
		G = s
		goto f
	}
	cW = 0
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[52])))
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
	ad = Fn4657(m, s, cU)
	a = m.M
	if ad == 0 {
		F = ab
		G = s
		goto f
	}
	cZ = 0
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[52])))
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
	ae = Fn4657(m, s, cT)
	a = m.M
	if ae == 0 {
		F = ab
		G = s
		goto f
	}
	c2 = 0
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[52])))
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
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[85])))
	at = Fn4658(m, gi)
	a = m.M
	if at == 0 {
		d = 1
		e = c7
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gk
	af = Fn4659(m, at, c+52, -2147483647)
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
	gl = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[52])))
	gm = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[87])))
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
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[84])))
	au = Fn4658(m, gq)
	a = m.M
	if au == 0 {
		d = 1
		e = de
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gs
	ag = Fn4659(m, au, c+52, -2147483647)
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
	gt = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[52])))
	gu = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[88])))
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
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[83])))
	K = Fn4658(m, gx)
	a = m.M
	if K == 0 {
		d = 1
		e = 14
		goto a
	}
	dk = 14
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[87])))
	ah = Fn4658(m, gz)
	a = m.M
	if ah == 0 {
		O = dk
		P = aW
		Q = K
		goto g
	}
	ai = Fn4660(m, K, ah)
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
	f = Fn4661(m, o)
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
	g = Fn4662(m, f)
	a = m.M
	if g == 0 {
		w = o
		x = 14
		y = dw
		z = f
		goto c
	}
	bp = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[89])))
	gA = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[90])))
	gB = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[91])))
	b = Fn4663(m, g, f, dx, dx, gA, gB)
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
	gD = m.Env.PyDict_SetItemString(m, b, gC+96764, o)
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
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[74])))
	dD = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[92])))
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
	gI = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[73])))
	gJ = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[93])))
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
	gL = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[94])))
	gM = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[95])))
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
	gO = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[96])))
	gP = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[90])))
	gQ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[52])))
	gR = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[97])))
	A = Fn4664(m, aw+835328, gO, br, gP, gQ, gR)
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
	dJ = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[98])))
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
	gY = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[94])))
	gZ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[87])))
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
	g1 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[99])))
	g2 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[90])))
	g3 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[52])))
	g4 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[100])))
	C = Fn4664(m, ay+835344, g1, bs, g2, g3, g4)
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
	dQ = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[101])))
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
	hb = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[102])))
	hc = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[103])))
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
	he = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[104])))
	hf = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[105])))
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
	hh = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[106])))
	hi = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[107])))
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
	hk = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[94])))
	hl = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[108])))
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
	hn = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[109])))
	ho = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[90])))
	hp = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[52])))
	hq = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[110])))
	D = Fn4664(m, aA+835360, hn, bt, ho, hp, hq)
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
	d3 = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[111])))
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
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[89])))
	N = Fn4665(m, g, hy, f, b)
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
	hA = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[52])))
	hB = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[89])))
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
	hD = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[112])))
	hE = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[113])))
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
	hG = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[94])))
	hH = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[114])))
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
	hJ = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[115])))
	hK = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[90])))
	hL = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[52])))
	hM = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[116])))
	E = Fn4664(m, aC+835376, hJ, bv, hK, hL, hM)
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
	hO = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[52])))
	hP = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[115])))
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
	hR = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[52])))
	hS = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[117])))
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
	m.Env.PyErr_SetString(m, h4, h2+74110)
	a = m.M
	goto e
ak:
	eS = 0
	goto al
}
func Fn8470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fG, b, b1, fH, b2, be, bf, b3, bg, fI, fJ, b4, aC, b5, bh, fK int32
	var aD, fL, fM, fN, aE, b6, b7, bi, b8, aF, b9, bj, ca, ac, cb, I int32
	var fO, bk, J, fP, cc, bl, aG, fQ, fR, fS, aH, cd, ce, cf, cg, bm int32
	var ch, fT, W, x, y, ci, fU, bn, fV, ad, cj, ck, fW, fX, fY, bo int32
	var B, fZ, f0, aI, bp, cl, cm, cn, co, s, C, cp, cq, cr, f1, D int32
	var cs, ct, cu, cv, cw, cx, cy, cz, c, cA, cB, cC, cD, cE, cF, cG int32
	var f2, cH, f3, cI, f4, cJ, cK, cL, cM, cN, cO, cP, aJ, cQ, cR, E int32
	var bq, cS, X, cT, Y, cU, z, d, cV, f5, br, f6, ae, cW, cX, f7 int32
	var f8, f9, cY, ga, K, aK, bs, cZ, gb, bt, gc, af, c0, c1, gd, ge int32
	var gf, bu, ag, c2, c3, c4, c5, c6, gg, bv, gh, ah, c7, c8, gi, gj int32
	var gk, gl, gm, c9, gn, da, gp, gq, ai, f, db, gr, dc, gs, dd, gt int32
	var gu, L, aL, gv, gw, bw, de, aM, df, dg, gx, gy, j, dh, gz, di int32
	var gA, dj, gB, gC, i, bx, by, dk, gD, gE, gF, t, dl, gG, gH, dm int32
	var gI, dn, do, gJ, bz, gK, aj, dp, dq, gL, gM, gN, dr, bA, N, gO int32
	var ds, gP, dt, gQ, gR, u, bB, du, dv, dw, bC, gS, gT, aN, bD, dx int32
	var dy, dz, dA, ak, dB, dC, dD, gU, aO, dE, dF, bE, dG, dH, dI, dJ int32
	var bF, g, gV, dK, gW, dL, gX, gY, F, dM, gZ, dN, g0, dO, g1, g2 int32
	var dP, dQ, dR, dS, dT, g3, dU, g4, dV, g5, g6, g7, g8, dW, dX, dY int32
	var bG, bH, dZ, d0, d1, e, g9, ha, hb, hc, d2, hd, d3, bI, d4, bJ int32
	var bK, d5, d6, bL, d7, he, al, d8, bM, bN, d9, hf, ea, bO, Z, hg int32
	var hh, hi, aP, bP, eb, bQ, ec, hj, ed, bR, ee, hk, ef, am, bS, hl int32
	var aQ, eg, eh, hm, hn, aR, ei, ej, ek, el, em, en, bT, eo, G, ep int32
	var eq, ho, bU, hp, an, er, es, hq, hr, hs, et, v, ht, eu, hu, ev int32
	var hv, hw, aa, hx, hy, ao, ap, ew, ex, bV, bW, ey, ez, H, aS, aT int32
	var O, eA, aq, eB, eC, eD, eE, eF, eG, ar, eH, eI, eJ, w, as, aU int32
	var eK, eL, eM, A, eN, hz, eO, eP, eQ, bX, eR, at, eS, bY, eT, au int32
	var av, eU, eV, eW, eX, aV, eY, eZ, e0, e1, e2, e3, ab, aW, aX, hA int32
	var hB, aY, e4, e5, e6, e7, e8, e9, bZ, P, fa, aZ, fb, fc, fd, fe int32
	var aw, ff, fg, a0, a1, ax, ay, az, aA, k, l, h, n, o, r, p int32
	var q, a2, fh, fi, fj, fk, a3, fl, fm, a4, fn, fo, fp, b0, a5, a6 int32
	var a7, a8, a9, ba, bb, fq, fr, Q, R, S, T, U, V, fs, ft, fu int32
	var fv, fw, fx, fy, fz, fA, fB, bc, fC, fD, bd, fE, fF, aB int32
	var hC int64
	_, _, _, _ = fN, fS, hn, hB
	fG = m.G0
	b = fG - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	b1 = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fH
	hC = *(*int64)(unsafe.Add(a, uint32(b1)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hC
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto ab
	}
	be = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if be < 0 {
		goto l
	}
	if be == 0 {
		goto ab
	}
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto aH
	default:
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aG + 48411
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aG + 125320
	fQ = m.G15
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.Env.PyErr_Format(m, fR, aG+124861, b)
	a = m.M
h:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aH == 0 {
		goto m
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cd {
		goto m
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ce
	if ce != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
m:
	cf = m.G1
	Fn8325(m, cf+48385, 490, cf+2515)
	a = m.M
	aB = 0
i:
	m.G0 = b + 112
	return aB
ad:
	ci = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[120])))
	bn = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[121])))
	fV = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fU, bn, fV)
	a = m.M
	if ad == 0 {
		goto aJ
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cj {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cj + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	B = ad
aL:
	fZ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	f0 = m.G12
	if fZ == f0 {
		goto aM
	}
	s = 0
	C = B
	cp = b + 64 | 4
	cq = -2147483647
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	cr = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f1
	D = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	if D == 0 {
		goto aO
	}
	cs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cs {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cs + 1
aP:
	ct = m.Env.PyObject_Vectorcall(m, C, cp, cq, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ct
	if s == 0 {
		goto n
	}
	cu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cu {
		goto n
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cv
	if cv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	cw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cw {
		goto ae
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cx
	if cx != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cy {
		goto af
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cz
	if cz != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
af:
	c = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ct == 0 {
		goto aQ
	}
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cA
	if x == cA {
		goto o
	}
	cB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cB {
		goto o
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cC
	if cC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	if W == 0 {
		goto p
	}
	cD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cD {
		goto p
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cE
	if cE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
p:
	if y == 0 {
		goto q
	}
	cF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cF {
		goto q
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cG
	if cG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
q:
	f2 = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[124])))
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if cI == 0 {
		goto aR
	}
	f4 = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, c, cH)
	a = m.M
	K = f4
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	aK = 538
	bs = 0
	if K == bs {
		ax = bs
		ay = c
		az = aK
		goto d
	}
	cZ = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[120])))
	bt = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[125])))
	gc = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, gb, bt, gc)
	a = m.M
	if af == 0 {
		goto aT
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = c0 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	ag = af
aV:
	c2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c2 {
		goto ag
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c3
	if c3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c4 {
		goto ah
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c5
	if c5 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ah:
	if K != ag {
		goto aW
	}
	c6 = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[120])))
	bv = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[126])))
	gh = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gg, bv, gh)
	a = m.M
	if ah == 0 {
		goto aX
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c7 {
		f = ah
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = c7 + 1
	f = ah
ai:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = db
	gr = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[127])))
	gs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if dd == db {
		goto aY
	}
	gt = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, c, dc)
	a = m.M
	L = gt
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	if L != 0 {
		goto a0
	}
	de = 0
a1:
	aM = 0
	k = aM
	l = f
	h = de
	n = c
	o = aM
	r = 539
	p = aM
	q = aM
a:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a2 == 0 {
		goto r
	}
	fh = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fh {
		goto r
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fi
	if fi != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
r:
	if h == 0 {
		goto s
	}
	fj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fj {
		goto s
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fk
	if fk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a3 == 0 {
		goto t
	}
	fl = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fl {
		goto t
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fm
	if fm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
t:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a4 == 0 {
		goto u
	}
	fn = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fn {
		goto u
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fo
	if fo != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
u:
	fp = m.G1
	Fn8325(m, fp+48385, r, fp+2515)
	a = m.M
	b0 = 0
	if n == b0 {
		Q = k
		R = l
		S = b0
		T = o
		U = p
		V = q
		goto v
	}
	a5 = k
	a6 = l
	a7 = b0
	a8 = n
	a9 = o
	ba = p
	bb = q
a2:
	fq = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fq {
		Q = a5
		R = a6
		S = a7
		T = a9
		U = ba
		V = bb
		goto v
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fr
	if fr != 0 {
		Q = a5
		R = a6
		S = a7
		T = a9
		U = ba
		V = bb
		goto v
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	Q = a5
	R = a6
	S = a7
	T = a9
	U = ba
	V = bb
v:
	if R == 0 {
		goto w
	}
	fs = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fs {
		goto w
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ft
	if ft != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
w:
	if V == 0 {
		goto x
	}
	fu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fu {
		goto x
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fv
	if fv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
x:
	if Q == 0 {
		goto y
	}
	fw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fw {
		goto y
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fx
	if fx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
y:
	if U == 0 {
		goto z
	}
	fy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fy {
		goto z
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fz
	if fz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
z:
	if T == 0 {
		goto A
	}
	fA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fA {
		goto A
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fB
	if fB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
A:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bc == 0 {
		goto B
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fC {
		goto B
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fD
	if fD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
B:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bd == 0 {
		aB = S
		goto i
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fE {
		aB = S
		goto i
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fF
	if fF != 0 {
		aB = S
		goto i
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	aB = S
	goto i
a3:
	cg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cg {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cg + 1
a4:
	bm = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ch {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = ch + 1
a5:
	fT = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	W = J
	x = bm
	y = fT
	goto ad
C:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	cb = b + 68
	I = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(I)+92))
	bk = fO
a6:
	J = *(*int32)(unsafe.Add(a, uint32(bk)))
	if J == 0 {
		goto a7
	}
	fP = m.G5
	if J != fP {
		goto a3
	}
a7:
	cc = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if cc != 0 {
		bk = cc
		goto a6
	}
	bl = 0
	W = bl
	x = bl
	y = bl
	goto ad
ab:
	if l2 != 1 {
		goto aI
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	b8 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < b8 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = b8 + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bi
	aF = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < b9 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = b9 + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	bj = aF
	goto C
l:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aE == 0 {
		goto h
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b6 {
		goto h
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = b7
	if b7 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto h
ac:
	bg = 0
	fI = m.G1
	fJ = Fn8451(m, l3, l1+l2<<2, b+64, bg, b+56, l2, be, fI+48411, bg)
	a = m.M
	if fJ < bg {
		goto l
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b4 != 0 {
		bh = b4
		goto ba
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b5 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = b5 + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC
	bh = aC
ba:
	if l2 != 0 {
		bj = bh
		goto C
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if fK != 0 {
		bj = bh
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD + 48411
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aD + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD + 125320
	fL = m.G15
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_Format(m, fM, aD+124861, b+32)
	a = m.M
	goto l
aH:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < b3 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = b3 + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bf
	goto ac
d:
	aA = 0
	k = aA
	l = aA
	h = ax
	n = ay
	o = aA
	r = az
	p = aA
	q = aA
	goto a
j:
	ax = 0
	ay = a0
	az = a1
	goto d
k:
	fa = *(*int32)(unsafe.Add(a, uint32(I)+92))
	aZ = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = W
	if aZ == 0 {
		goto D
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fb {
		goto D
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fc
	if fc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
D:
	if x == 0 {
		goto E
	}
	fd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fd {
		goto E
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fe
	if fe != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	aw = 0
	if y == aw {
		a0 = aw
		a1 = P
		goto j
	}
	ff = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ff {
		a0 = aw
		a1 = P
		goto j
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fg
	if fg != 0 {
		a0 = aw
		a1 = P
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	ax = 0
	ay = aw
	az = P
	goto d
F:
	if d == e {
		aQ = 1
		goto G
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+84))
	if -1 < ha {
		goto H
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if hb&64 == 0 {
		goto H
	}
	hc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(hc)+84))
	if -1 < d2 {
		goto aj
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if hd&64 == 0 {
		goto aj
	}
	d3 = 1
	if d == e {
		al = d3
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bI == 0 {
		goto bd
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if 1 <= d4 {
		goto be
	}
	d8 = 0
bf:
	aQ = d8
G:
	eg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eg {
		goto ak
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eh
	if eh != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	if E == 0 {
		goto al
	}
	hm = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if hm == z {
		goto al
	}
	hn = m.Env.PyException_SetTraceback(m, E, z)
	a = m.M
al:
	aR = *(*int32)(unsafe.Add(a, uint32(I)+88))
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = E
	if aR == 0 {
		goto I
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ei {
		goto I
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ej
	if ej != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
I:
	if d == 0 {
		goto J
	}
	ek = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ek {
		goto J
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = el
	if el != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	if z == 0 {
		goto K
	}
	em = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < em {
		goto K
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = en
	if en != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bT
	if aQ != 0 {
		goto bg
	}
	P = 525
	goto k
aR:
	ga = m.Env.PyObject_GetAttr(m, c, cH)
	a = m.M
	K = ga
	goto aS
b:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aJ == 0 {
		goto L
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cQ {
		goto L
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cR
	if cR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
L:
	E = *(*int32)(unsafe.Add(a, uint32(I)+88))
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	if E != 0 {
		goto bh
	}
	cS = 0
	z = cS
	d = cS
M:
	cV = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[120])))
	br = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[128])))
	f6 = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, f5, br, f6)
	a = m.M
	if ae == 0 {
		goto bi
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cW {
		e = ae
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cW + 1
	e = ae
	goto F
aJ:
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto bj
	}
	fW = m.G22
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_GivenExceptionMatches(m, ck, fX)
	a = m.M
	if fY == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	bo = Fn8328(m, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bo
	if bo == 0 {
		goto b
	}
	B = bo
	goto aL
aM:
	aI = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cl {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cl + 1
bk:
	cm = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cm {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cm + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aI
	cn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cn {
		goto am
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = co
	if co != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
am:
	s = bp
	C = aI
	cp = b + 64
	cq = 2
	goto aN
an:
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
	goto b
aO:
	if s == 0 {
		goto N
	}
	cL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cL {
		goto N
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cM
	if cM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	cN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cN {
		goto b
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cO
	if cO != 0 {
		goto b
	}
	cP = C
	goto an
aQ:
	if c == 0 {
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cJ {
		goto b
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cK
	if cK == 0 {
		cP = c
		goto an
	}
	goto b
bh:
	X = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	cT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cT {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cT + 1
bm:
	Y = *(*int32)(unsafe.Add(a, uint32(E)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	if Y == 0 {
		z = 0
		d = X
		goto M
	}
	cU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cU {
		z = Y
		d = X
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cU + 1
	z = Y
	d = X
	goto M
bi:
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
		goto bn
	}
	P = 530
	goto k
ao:
	cY = Fn8328(m, br)
	a = m.M
	if cY != 0 {
		e = cY
		goto F
	}
	P = 530
	goto k
bn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
ap:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d1
	ax = d1
	ay = c
	az = aK
	goto d
aT:
	c1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c1 == 0 {
		goto bo
	}
	gd = m.G22
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_GivenExceptionMatches(m, c1, ge)
	a = m.M
	if gf == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	bu = Fn8328(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bu
	if bu == 0 {
		ax = bs
		ay = c
		az = aK
		goto d
	}
	ag = bu
	goto aV
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	if ai == 0 {
		a0 = c
		a1 = aK
		goto j
	}
	f = ai
	goto ai
aW:
	gm = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[124])))
	gn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	da = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if da == 0 {
		goto bp
	}
	gp = m.T0[da].(func(*base.Module, int32, int32) int32)(m, c, c9)
	a = m.M
	ai = gp
	goto O
aX:
	c8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c8 == 0 {
		goto bq
	}
	gi = m.G22
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_GivenExceptionMatches(m, c8, gj)
	a = m.M
	if gk == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	gl = Fn8328(m, bv)
	a = m.M
	ai = gl
	goto O
bp:
	gq = m.Env.PyObject_GetAttr(m, c, c9)
	a = m.M
	ai = gq
	goto O
aY:
	gu = m.Env.PyObject_GetAttr(m, c, dc)
	a = m.M
	L = gu
	goto aZ
br:
	df = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < df {
		goto aq
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dg
	if dg != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aq:
	gx = m.G17
	gy = m.G18
	if bw == 1 {
		goto bs
	}
	j = gx
bt:
	dh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dh {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dh + 1
bu:
	gz = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[129])))
	gA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(gA)+72))
	if dj == 0 {
		goto bv
	}
	gB = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, c, di)
	a = m.M
	i = gB
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	if i != 0 {
		goto bx
	}
	bx = 0
	k = bx
	l = f
	h = aL
	n = c
	o = bx
	r = 540
	p = bx
	q = j
	goto a
a0:
	aL = 0
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[130])))
	bw = m.Env.PySequence_Contains(m, L, gw)
	a = m.M
	if aL <= bw {
		goto br
	}
	de = aL
	goto a1
bs:
	j = gy
	goto bt
bv:
	gC = m.Env.PyObject_GetAttr(m, c, di)
	a = m.M
	i = gC
	goto bw
bx:
	by = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = by
	if by == 0 {
		dZ = aL
		goto ar
	}
	dk = 0
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[131])))
	gF = m.Env.PyDict_SetItem(m, by, gE, f)
	a = m.M
	if gF < dk {
		dZ = dk
		goto ar
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dl
	if bw != 1 {
		goto as
	}
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[132])))
	dm = m.G18
	gI = m.Env.PyDict_SetItem(m, t, gH, dm)
	a = m.M
	if 0 <= gI {
		goto as
	}
	k = i
	l = f
	h = dl
	n = c
	o = 0
	r = 544
	p = t
	q = dm
	goto a
ar:
	d0 = 0
	k = i
	l = f
	h = dZ
	n = c
	o = d0
	r = 542
	p = d0
	q = j
	goto a
as:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dn
	do = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[120])))
	bz = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[133])))
	gK = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, gJ, bz, gK)
	a = m.M
	if aj == dn {
		goto by
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dp {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dp + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	N = aj
bA:
	gO = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[134])))
	gP = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(gP)+72))
	if dt == 0 {
		goto bB
	}
	gQ = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, N, ds)
	a = m.M
	u = gQ
bC:
	bB = 545
	du = 0
	if u != 0 {
		goto bD
	}
	k = i
	l = f
	h = 0
	n = c
	o = du
	r = bB
	p = t
	q = j
	goto a
P:
	k = i
	l = f
	h = bG
	n = c
	o = 0
	r = bH
	p = t
	q = j
	goto a
by:
	dq = m.Env.PyErr_Occurred(m)
	a = m.M
	if dq == 0 {
		goto at
	}
	gL = m.G22
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_GivenExceptionMatches(m, dq, gM)
	a = m.M
	if gN != 0 {
		goto bE
	}
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dr
	bG = dr
	bH = 545
	goto P
at:
	bA = Fn8328(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bA
	if bA != 0 {
		N = bA
		goto bA
	}
	bG = 0
	bH = 545
	goto P
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bB:
	gR = m.Env.PyObject_GetAttr(m, N, ds)
	a = m.M
	u = gR
	goto bC
bD:
	dv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dv {
		goto au
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dw
	if dw != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
au:
	bC = m.Env.PyDict_Copy(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bC
	if bC == 0 {
		k = i
		l = f
		h = u
		n = c
		o = du
		r = bB
		p = t
		q = j
		goto a
	}
	gS = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gT = m.G12
	if gS == gT {
		goto bF
	}
	ak = u
	dB = 0
	dC = cb
	dD = -2147483647
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dB
	gU = m.Env.PyObject_VectorcallDict(m, ak, dC, dD, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gU
	aO = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aO == 0 {
		goto Q
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dE {
		goto Q
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dF
	if dF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dG = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dG {
		goto av
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = dH
	if dH != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dI {
		goto aw
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dJ
	if dJ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aw:
	bF = 0
	g = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if g == bF {
		bG = bF
		bH = bB
		goto P
	}
	gV = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[127])))
	gW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if dL == 0 {
		goto bH
	}
	gX = m.T0[dL].(func(*base.Module, int32, int32) int32)(m, c, dK)
	a = m.M
	F = gX
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	dM = 546
	if F == 0 {
		k = i
		l = f
		h = bF
		n = c
		o = g
		r = dM
		p = t
		q = j
		goto a
	}
	gZ = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[135])))
	g0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(g0)+76))
	if dO == 0 {
		goto bJ
	}
	g1 = m.T0[dO].(func(*base.Module, int32, int32, int32) int32)(m, g, dN, F)
	a = m.M
	dP = g1
bK:
	dQ = 0
	if dP < dQ {
		k = i
		l = f
		h = dQ
		n = c
		o = g
		r = dM
		p = t
		q = j
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dR {
		goto ax
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dS
	if dS != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ax:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dT
	g3 = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[136])))
	g4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(g4)+76))
	if dV == dT {
		goto bL
	}
	g5 = m.G18
	g6 = m.T0[dV].(func(*base.Module, int32, int32, int32) int32)(m, g, dU, g5)
	a = m.M
	dW = g6
bM:
	dX = 0
	if dX <= dW {
		goto bN
	}
	k = i
	l = f
	h = dX
	n = c
	o = g
	r = 547
	p = t
	q = j
	goto a
bF:
	aN = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aN
	bD = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dx {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dx + 1
bO:
	dy = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dy {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dy + 1
bP:
	dz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dz {
		goto ay
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dA
	if dA != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ay:
	ak = bD
	dB = aN
	dC = b + 64
	dD = 2
	goto bG
bH:
	gY = m.Env.PyObject_GetAttr(m, c, dK)
	a = m.M
	F = gY
	goto bI
bJ:
	g2 = m.Env.PyObject_SetAttr(m, g, dN, F)
	a = m.M
	dP = g2
	goto bK
bL:
	g7 = m.G18
	g8 = m.Env.PyObject_SetAttr(m, g, dU, g7)
	a = m.M
	dW = g8
	goto bM
bN:
	dY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dY {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dY + 1
bQ:
	a5 = i
	a6 = f
	a7 = g
	a8 = c
	a9 = g
	ba = t
	bb = j
	goto a2
H:
	hl = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	aQ = hl
	goto G
aj:
	if d2&67108864 == 0 {
		goto H
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= bM {
		goto bR
	}
	bS = 0
az:
	aQ = bS
	goto G
e:
	d8 = al
	goto bf
bd:
	bL = d
bS:
	if bL == 0 {
		goto bT
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bL)+128))
	if d7 != e {
		bL = d7
		goto bS
	}
	al = d3
	goto e
be:
	bJ = bI + 16
	bK = d4 + -1
bU:
	d5 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	d6 = base.B2i32(d5 == e)
	if d5 == e {
		al = d6
		goto e
	}
	if bK != 0 {
		bJ = bJ + 4
		bK = bK + -1
		goto bU
	}
	al = d6
	goto e
bT:
	he = m.G24
	al = base.B2i32(e == he)
	goto e
bR:
	bN = e + 16
	d9 = bM
bV:
	hf = *(*int32)(unsafe.Add(a, uint32(bN)))
	if d == hf {
		goto bW
	}
	ea = d9 + -1
	if ea != 0 {
		bN = bN + 4
		d9 = ea
		goto bV
	}
	bO = 0
bX:
	Z = *(*int32)(unsafe.Add(a, uint32(e+16+bO<<2)))
	hg = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+84))
	if -1 < hh {
		goto f
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+87)))
	if hi&64 == 0 {
		goto f
	}
	aP = 1
	if d == Z {
		am = aP
		goto g
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bP == 0 {
		goto bY
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	if eb < 1 {
		goto f
	}
	bQ = bP + 16
	ec = eb
bZ:
	hj = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if hj == Z {
		am = aP
		goto g
	}
	ed = ec + -1
	if ed == 0 {
		goto f
	}
	bQ = bQ + 4
	ec = ed
	goto bZ
bW:
	bS = 1
	goto az
g:
	bS = am
	goto az
b0:
	am = 0
	goto g
f:
	ef = bO + 1
	if ef != bM {
		bO = ef
		goto bX
	}
	goto b0
bY:
	bR = d
b1:
	if bR == 0 {
		goto b2
	}
	ee = *(*int32)(unsafe.Add(a, uint32(bR)+128))
	if ee != Z {
		bR = ee
		goto b1
	}
	am = aP
	goto g
b2:
	hk = m.G24
	if Z == hk {
		am = aP
		goto g
	}
	goto f
bg:
	eo = m.G1
	Fn8325(m, eo+48385, 525, eo+2515)
	a = m.M
	Fn8471(m, I, b+100, b+104, b+108)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ep = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ep {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ep + 1
b3:
	eq = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[120])))
	bU = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[137])))
	hp = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, ho, bU, hp)
	a = m.M
	if an == 0 {
		goto b4
	}
	er = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < er {
		v = an
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = er + 1
	v = an
aA:
	ht = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[138])))
	hu = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(hu)+72))
	if ev == 0 {
		goto b5
	}
	hv = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, G, eu)
	a = m.M
	aa = hv
b6:
	if aa == 0 {
		w = v
		goto c
	}
	hx = *(*int32)(unsafe.Add(a, uint32(v)+4))
	hy = m.G12
	if hx == hy {
		goto b7
	}
	H = 0
	aS = cb
	aT = -2147483646
	O = v
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	eA = 0
	aq = Fn8310(m, O, aS, aT, eA)
	a = m.M
	if H == eA {
		goto S
	}
	eB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eB {
		goto S
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eC
	if eC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
S:
	eD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eD {
		goto aB
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eE
	if eE != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aB:
	eF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eF {
		goto aC
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eG
	if eG != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aC:
	ar = 0
	if aq == ar {
		w = ar
		goto c
	}
	eH = 0
	Fn8359(m, aq, eH, eH)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eI {
		w = ar
		goto c
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eJ
	if eJ != 0 {
		w = ar
		goto c
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	w = ar
c:
	as = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	if w == aU {
		goto T
	}
	eK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eK {
		goto T
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eL
	if eL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
T:
	eM = *(*int32)(unsafe.Add(a, uint32(as)+92))
	A = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(eM))) = eN
	if A == eN {
		goto b8
	}
	hz = m.G5
	if A != hz {
		goto b9
	}
b8:
	eO = 0
	if A == eO {
		goto U
	}
	eP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eP {
		goto U
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eQ
	if eQ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
U:
	eT = 0
	au = eT
	av = eT
	eU = eO
ca:
	Fn8471(m, as, b+96, b+92, b+88)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eV {
		goto aD
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eW
	if eW != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aD:
	eX = *(*int32)(unsafe.Add(a, uint32(as)+92))
	aV = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eU
	if aV == 0 {
		goto V
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eY {
		goto V
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eZ
	if eZ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
V:
	if av == 0 {
		goto W
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e0 {
		goto W
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e1
	if e1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
W:
	if au == 0 {
		goto X
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < e2 {
		goto X
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = e3
	if e3 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
X:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aX == 0 {
		goto aE
	}
	hA = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	if hA == ab {
		goto aE
	}
	hB = m.Env.PyException_SetTraceback(m, aX, ab)
	a = m.M
aE:
	aY = *(*int32)(unsafe.Add(a, uint32(as)+88))
	*(*int32)(unsafe.Add(a, uint32(as)+88)) = aX
	if aY == 0 {
		goto Y
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e4 {
		goto Y
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e5
	if e5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
Y:
	if aW == 0 {
		goto Z
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < e6 {
		goto Z
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = e7
	if e7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
Z:
	if ab == 0 {
		goto aa
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < e8 {
		goto aa
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = e9
	if e9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aa:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bZ
	P = 531
	goto k
b4:
	es = m.Env.PyErr_Occurred(m)
	a = m.M
	if es == 0 {
		goto aF
	}
	hq = m.G22
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_GivenExceptionMatches(m, es, hr)
	a = m.M
	if hs != 0 {
		goto cb
	}
	w = 0
	goto c
aF:
	et = Fn8328(m, bU)
	a = m.M
	if et != 0 {
		v = et
		goto aA
	}
	w = 0
	goto c
cb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
b5:
	hw = m.Env.PyObject_GetAttr(m, G, eu)
	a = m.M
	aa = hw
	goto b6
b7:
	ao = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ew {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = ew + 1
cc:
	ex = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ex {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = ex + 1
cd:
	bV = 3
	bW = b + 64
	ey = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ey {
		H = ap
		aS = bW
		aT = bV
		O = ao
		goto R
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ez
	if ez != 0 {
		H = ap
		aS = bW
		aT = bV
		O = ao
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	H = ap
	aS = bW
	aT = bV
	O = ao
	goto R
b9:
	bX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < eR {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = eR + 1
ce:
	at = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if at != 0 {
		goto cf
	}
	bY = 0
aG:
	au = bY
	av = bX
	eU = A
	goto ca
cf:
	eS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eS {
		bY = at
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = eS + 1
	bY = at
	goto aG
}
func Fn8488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ap, c, aq, x, y, E, z, ar, as, j, p, at, au, av, q int32
	var F, b, aw, G, ax, H, ay, r, az, aA, aB, I, J, aC, k, K int32
	var L, aD, N, O, P, aE, Q, aF, R, aG, aH, l, aI, S, T, aJ int32
	var aK, s, aL, t, aM, aN, e, U, aO, aP, aQ, aR, V, W, X, Y int32
	var aS, A, Z, aT, aU, aa, ab, ac, aV, aW, n, u, aX, aY, ad, ae int32
	var aZ, v, a0, w, a1, a2, B, a3, a4, g, a5, af, a6, ag, a7, a8 int32
	var o, ah, ai, h, i, aj, ak, al, d, f, am, an, ao, C int32
	var a9 int64
	_, _ = av, aB
	D = 0
	ap = m.G0
	c = ap - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = D
	aq = m.G1
	a9 = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = a9
	if l3 == D {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto c
	}
	if x == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 66732
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r + 125320
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, r+124861, c)
	a = m.M
c:
	ao = m.G1
	Fn8325(m, ao+66706, 875, ao+2515)
	a = m.M
	C = 0
g:
	m.G0 = c + 80
	return C
h:
	if k != 0 {
		goto q
	}
	h = 0
	i = 878
b:
	Fn8281(m, h)
	a = m.M
	aj = m.G1
	Fn8325(m, aj+66706, i, aj+2515)
	a = m.M
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if al == ak {
		C = 0
		goto g
	}
	d = al
	f = ak
a:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	C = f
	goto g
r:
	aC = m.Env.PyObject_GetAttr(m, b, G)
	a = m.M
	k = aC
	goto h
s:
	if j == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
d:
	aw = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[140])))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if H == 0 {
		goto r
	}
	ay = m.T0[H].(func(*base.Module, int32, int32) int32)(m, b, G)
	a = m.M
	k = ay
	goto h
e:
	if l2 != 1 {
		goto p
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
t:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = q
	b = q
	goto d
f:
	z = 0
	ar = m.G1
	as = Fn8451(m, l3, l1+l2<<2, c+64, z, c+76, l2, x, ar+66732, z)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if as < z {
		goto s
	}
	if l2 != 0 {
		b = j
		goto d
	}
	if j != 0 {
		b = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p + 66732
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = p + 125320
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, p+124861, c+32)
	a = m.M
	goto c
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < E {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = E + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = y
	goto f
q:
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	aD = m.G5
	if k != aD {
		goto v
	}
	N = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		d = b
		f = N
		goto a
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	d = b
	f = P
	goto a
v:
	aE = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[140])))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if R == 0 {
		goto w
	}
	aG = m.T0[R].(func(*base.Module, int32, int32) int32)(m, b, Q)
	a = m.M
	l = aG
x:
	if l != 0 {
		goto y
	}
	h = 0
	i = 880
	goto b
w:
	aH = m.Env.PyObject_GetAttr(m, b, Q)
	a = m.M
	l = aH
	goto x
y:
	aI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	aJ = m.G47
	aK = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[140])))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if aI != aJ {
		goto z
	}
	if t == 0 {
		goto A
	}
	aM = m.T0[t].(func(*base.Module, int32, int32) int32)(m, b, s)
	a = m.M
	e = aM
B:
	U = 881
	if e != 0 {
		goto C
	}
	h = 0
	i = U
	goto b
z:
	if t == 0 {
		goto D
	}
	aV = m.T0[t].(func(*base.Module, int32, int32) int32)(m, b, s)
	a = m.M
	n = aV
E:
	u = 882
	if n != 0 {
		goto F
	}
	h = 0
	i = u
	goto b
A:
	aN = m.Env.PyObject_GetAttr(m, b, s)
	a = m.M
	e = aN
	goto B
C:
	aO = m.G18
	if e == aO {
		goto l
	}
	aP = m.G17
	if e == aP {
		goto l
	}
	aQ = m.G5
	if e != aQ {
		goto G
	}
l:
	aR = m.G18
	W = base.B2i32(e == aR)
H:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if W == 0 {
		goto I
	}
	aS = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[140])))
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Z {
		d = b
		f = A
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Z + 1
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[140])))
	d = b
	f = aU
	goto a
G:
	V = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if V < 0 {
		h = e
		i = U
		goto b
	}
	W = V
	goto H
I:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		d = b
		f = aa
		goto a
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	d = b
	f = ac
	goto a
D:
	aW = m.Env.PyObject_GetAttr(m, b, s)
	a = m.M
	n = aW
	goto E
F:
	aX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+84))
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	aZ = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[140])))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if aY&268435456 == 0 {
		goto J
	}
	if w == 0 {
		goto K
	}
	a1 = m.T0[w].(func(*base.Module, int32, int32) int32)(m, b, v)
	a = m.M
	B = a1
L:
	if B != 0 {
		d = b
		f = B
		goto a
	}
	h = 0
	i = u
	goto b
J:
	if w == 0 {
		goto M
	}
	a3 = m.T0[w].(func(*base.Module, int32, int32) int32)(m, b, v)
	a = m.M
	g = a3
N:
	if g != 0 {
		goto O
	}
	h = 0
	i = u
	goto b
K:
	a2 = m.Env.PyObject_GetAttr(m, b, v)
	a = m.M
	B = a2
	goto L
M:
	a4 = m.Env.PyObject_GetAttr(m, b, v)
	a = m.M
	g = a4
	goto N
O:
	a5 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[141])))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ag == 0 {
		goto P
	}
	a7 = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, g, af)
	a = m.M
	o = a7
Q:
	if o == 0 {
		h = g
		i = u
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		d = b
		f = o
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		d = b
		f = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = b
	f = o
	goto a
P:
	a8 = m.Env.PyObject_GetAttr(m, g, af)
	a = m.M
	o = a8
	goto Q
}
func Fn9070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ei, b, a5, ej, al, a6, aC, a7, aD, a8, ek, el, aE, a9, aF, ba int32
	var am, em, en, eo, ep, eq, bb, aG, aH, bc, er, bd, be, aI, H, I int32
	var es, et, eu, ev, bf, bg, c, d, ew, aJ, ex, U, bh, bi, ey, ez int32
	var eA, bj, r, eB, bk, eC, bl, eD, eE, s, bm, bn, eF, eG, aK, aL int32
	var bo, bp, bq, br, V, J, bs, bt, l, bu, bv, bw, bx, K, eH, eI int32
	var eJ, eK, by, bz, bA, bB, bC, eL, eM, bD, eN, eO, eP, i, eQ, W int32
	var eR, eS, aM, eT, eU, eV, bE, t, eW, eX, eY, eZ, e0, aN, bF, bG int32
	var e1, X, bH, bI, bJ, e2, e3, bK, e4, bL, e5, e6, aO, e7, bM, e8 int32
	var e9, aP, Y, bN, fa, fb, an, bO, bP, bQ, bR, bS, bT, fc, aQ, fd int32
	var Z, bU, bV, fe, ff, fg, bW, u, fh, bX, fi, bY, fj, fk, v, bZ int32
	var b0, fl, fm, aR, aS, b1, b2, b3, b4, aa, L, b5, b6, n, b7, b8 int32
	var b9, ca, cb, fn, fo, fp, fq, cc, cd, ce, cf, cg, ch, fr, fs, aT int32
	var o, ci, cj, ft, fu, fv, fw, ck, fx, fy, p, aU, fz, cl, fA, fB int32
	var fC, fD, fE, fF, fG, fH, fI, fJ, fK, ao, A, fL, fM, ab, cm, cn int32
	var fN, fO, aV, aW, co, cp, cq, cr, aX, ac, cs, ct, ad, cu, cv, cw int32
	var cx, ap, ae, aY, cy, cz, cA, cB, cC, cD, cE, cF, cG, fP, fQ, cH int32
	var fR, fS, fT, g, fU, af, fV, fW, aZ, fX, fY, fZ, f0, cI, w, f1 int32
	var f2, f3, f4, f5, a0, cJ, cK, cL, cM, cN, cO, f6, f7, cP, cQ, f8 int32
	var f9, cR, cS, cT, cU, ga, gb, cV, gc, gd, ge, B, cW, gf, gg, cX int32
	var cY, cZ, c0, c1, gh, gi, c2, k, c3, c4, ag, c5, c6, c7, c8, gj int32
	var gk, c9, da, db, h, gl, gm, z, gn, dc, gp, dd, gq, gr, x, de int32
	var df, gs, gt, a1, a2, dg, dh, di, dj, ah, dk, a3, dl, q, dm, dn int32
	var gu, gv, gw, gx, do, dp, dq, dr, ds, dt, gy, gz, du, gA, gB, gC int32
	var N, gD, gE, dv, dw, dx, dy, dz, dA, gF, gG, dB, gH, gI, gJ, C int32
	var gK, gL, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, gM int32
	var gN, dP, gO, gP, gQ, O, gR, gS, dQ, dR, dS, dT, dU, dV, dW, dX int32
	var aq, ai, ar, as, dY, dZ, P, Q, R, d0, d1, at, au, d2, S, T int32
	var D, y, E, d3, d4, d5, e, f, d6, a4, F, G, av, aw, d7, d8 int32
	var j, ax, d9, ea, ay, eb, ec, aj, az, gT, gU, gV, aA, ed, ee, aB int32
	var ef, eg, eh, ak int32
	var gW int64
	_, _ = eo, gV
	ei = m.G0
	b = ei - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	a5 = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ej
	gW = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gW
	if l3 == 0 {
		goto w
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto g
	}
	if al == 0 {
		goto w
	}
	a6 = l1 + l2<<2
	switch l2 {
	case 0:
		goto az
	case 1:
		goto x
	case 2:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = am + 11168
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am + 27635
	em = m.G15
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, am+124861, b)
	a = m.M
h:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aB == 0 {
		goto o
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ef {
		goto o
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eg
	if eg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
o:
	eh = m.G1
	Fn8765(m, eh+11128, 2378, eh+3787)
	a = m.M
	ak = 0
i:
	m.G0 = b + 80
	return ak
g:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aA == 0 {
		goto h
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ed {
		goto h
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ee
	if ee != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az + 11168
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az + 27635
	gT = m.G15
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_Format(m, gU, az+124861, b+32)
	a = m.M
	goto g
aC:
	aj = H + 2
	goto e
aD:
	aj = H + 3
	goto e
j:
	bg = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ew = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[144])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[145])))
	ex = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, ew, aJ, ex)
	a = m.M
	if U == 0 {
		goto aE
	}
	bh = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bh {
		r = U
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bh + 1
	r = U
y:
	eB = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[146])))
	eC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(eC)+72))
	if bl == 0 {
		goto aF
	}
	eD = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, r, bk)
	a = m.M
	s = eD
aG:
	if s != 0 {
		goto aH
	}
	P = 0
	Q = r
	R = 2390
p:
	d0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d0 {
		at = P
		au = R
		goto q
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d1
	if d1 != 0 {
		at = P
		au = R
		goto q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	at = P
	au = R
q:
	d2 = m.G1
	Fn8765(m, d2+11128, au, d2+3787)
	a = m.M
	a4 = at
z:
	F = a4
	G = 0
f:
	if F == 0 {
		j = G
		goto b
	}
	av = F
	aw = G
aI:
	d7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d7 {
		j = aw
		goto b
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = d8
	if d8 != 0 {
		j = aw
		goto b
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	j = aw
b:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ax == 0 {
		goto r
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d9 {
		goto r
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ea
	if ea != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
r:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ay == 0 {
		ak = j
		goto i
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eb {
		ak = j
		goto i
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ec
	if ec != 0 {
		ak = j
		goto i
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	ak = j
	goto i
A:
	bb = (2 - l2) & 3
	if bb == 0 {
		aI = l2
		goto aJ
	}
	aG = l2
	aH = b + 72 + l2<<2
	bc = bb
aK:
	er = *(*int32)(unsafe.Add(a, uint32(aH)))
	if er == 0 {
		aj = aG
		goto e
	}
	bd = aG + 1
	be = bc + -1
	if be != 0 {
		aG = bd
		aH = aH + 4
		bc = be
		goto aK
	}
	aI = bd
aJ:
	if uint32(l2+1) < 3 {
		goto j
	}
	H = aI
	I = b + 72 + aI<<2
aL:
	es = *(*int32)(unsafe.Add(a, uint32(I)))
	if es == 0 {
		aj = H
		goto e
	}
	et = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if et != 0 {
		goto aM
	}
	aj = H + 1
	goto e
az:
	ep = m.G1
	eq = Fn8903(m, l3, a6, b+56, b+72, l2, al, ep+11168)
	a = m.M
	if eq < 0 {
		goto g
	}
	goto A
w:
	if l2 != 2 {
		goto aB
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a9 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a9 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ba {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ba + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	goto j
x:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a8 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a8 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aD
	ek = m.G1
	el = Fn8903(m, l3, a6, b+56, b+72, l2, al, ek+11168)
	a = m.M
	if el < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto A
aA:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a7 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a7 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aC
	goto x
aM:
	eu = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if eu == 0 {
		goto aC
	}
	ev = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if ev == 0 {
		goto aD
	}
	bf = H + 4
	if bf != 2 {
		H = bf
		I = I + 16
		goto aL
	}
	goto j
a:
	d6 = m.G1
	Fn8765(m, d6+11128, f, d6+3787)
	a = m.M
	a4 = e
	goto z
B:
	e = 0
	f = 2390
	goto a
aE:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto aR
	}
	ey = m.G22
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_GivenExceptionMatches(m, bi, ez)
	a = m.M
	if eA == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	bj = Fn8768(m, aJ)
	a = m.M
	if bj == 0 {
		goto B
	}
	r = bj
	goto y
aF:
	eE = m.Env.PyObject_GetAttr(m, r, bk)
	a = m.M
	s = eE
	goto aG
c:
	d3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d3 {
		goto C
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d4
	if d4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	d5 = m.G1
	Fn8765(m, d5+11128, E, d5+3787)
	a = m.M
	a4 = D
	goto z
d:
	D = 0
	y = S
	E = T
	goto c
aH:
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bm {
		goto D
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bn
	if bn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	eF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eG = m.G12
	if eF == eG {
		goto aS
	}
	V = s
	J = 0
	bs = b + 60
	bt = -2147483647
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	l = Fn8758(m, V, bs, bt)
	a = m.M
	if J == 0 {
		goto s
	}
	bu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bu {
		goto s
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bv
	if bv != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	bw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bw {
		goto E
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bx
	if bx != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
E:
	K = 0
	if l != 0 {
		goto aU
	}
	e = K
	f = 2390
	goto a
aS:
	aK = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bo {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bo + 1
aV:
	bp = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bp {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bp + 1
aW:
	bq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bq {
		goto F
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = br
	if br != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	V = aK
	J = aL
	bs = b + 56
	bt = 2
	goto aT
aU:
	eH = m.G18
	if l == eH {
		goto G
	}
	eI = m.G17
	if l == eI {
		goto G
	}
	eJ = m.G5
	if l != eJ {
		goto aX
	}
G:
	eK = m.G18
	bz = base.B2i32(l == eK)
aY:
	bA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bA {
		goto H
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bB
	if bB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	if bz == 0 {
		goto aZ
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eL = m.G16
	eM = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[147])))
	if bC == eL {
		goto a0
	}
	eN = m.G35
	if bC != eN {
		goto a1
	}
a0:
	eO = Fn8924(m, c, bD)
	a = m.M
	i = eO
a2:
	if i != 0 {
		goto a3
	}
	e = K
	f = 2391
	goto a
aX:
	by = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= by {
		bz = by
		goto aY
	}
	S = l
	T = 2390
	goto d
aZ:
	bT = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[144])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[145])))
	fd = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fc, aQ, fd)
	a = m.M
	if Z == 0 {
		goto a4
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bU {
		u = Z
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bU + 1
	u = Z
I:
	fh = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[148])))
	fi = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(fi)+72))
	if bY == 0 {
		goto a5
	}
	fj = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, u, bX)
	a = m.M
	v = fj
a6:
	if v != 0 {
		goto a7
	}
	dV = u
	dW = 0
	dX = 2397
a8:
	aq = 0
	ai = dV
	ar = dW
	as = dX
J:
	dY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dY {
		goto K
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dZ
	if dZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
K:
	if ar == 0 {
		at = aq
		au = as
		goto q
	}
	P = aq
	Q = ar
	R = as
	goto p
a1:
	eP = m.Env.PyObject_GetItem(m, c, bD)
	a = m.M
	i = eP
	goto a2
a3:
	eQ = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[149])))
	eR = m.G5
	if W != eR {
		goto a9
	}
	eS = m.G5
	if i != eS {
		goto k
	}
	X = 1
l:
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bH {
		goto L
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bI
	if bI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e2 = m.G35
	e3 = m.G16
	bK = base.B2i32(bJ == e3) | base.B2i32(bJ == e2)
	if X == 0 {
		goto ba
	}
	e4 = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[150])))
	if bK == 0 {
		goto bb
	}
	e5 = Fn8924(m, c, bL)
	a = m.M
	aO = e5
bc:
	if aO != 0 {
		Y = aO
		goto M
	}
	e = K
	f = 2392
	goto a
bd:
	e1 = m.Env.PyUnicode_Equal(m, i, W)
	a = m.M
	X = base.B2i32(e1 != 0)
	goto l
k:
	bE = 2391
	t = m.Env.PyObject_RichCompare(m, i, W, int32(2))
	a = m.M
	if t == 0 {
		S = i
		T = bE
		goto d
	}
	eW = m.G18
	if t == eW {
		goto N
	}
	eX = m.G17
	if t == eX {
		goto N
	}
	eY = m.G5
	if t != eY {
		goto be
	}
N:
	eZ = m.G18
	aN = base.B2i32(t == eZ)
bf:
	bF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bF {
		goto O
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bG
	if bG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	if aN < 0 {
		S = i
		T = bE
		goto d
	}
	X = aN
	goto l
a9:
	aM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eT = m.G10
	if aM == eT {
		goto k
	}
	eU = m.G26
	if aM != eU {
		goto bg
	}
	if i != W {
		goto k
	}
	X = 1
	goto l
bg:
	eV = m.G27
	if aM != eV {
		goto k
	}
	if i != W {
		goto bd
	}
	X = 1
	goto l
be:
	e0 = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	aN = e0
	goto bf
M:
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bN {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bN + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	an = m.Env.PyObject_VectorcallMethod(m, fb, b+56, int32(-2147483646), int32(0))
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bO {
		goto P
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bP
	if bP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	if an != 0 {
		goto bi
	}
	bQ = m.G1
	Fn8765(m, bQ+11128, 2395, bQ+3787)
	a = m.M
bi:
	bR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bR {
		j = an
		goto b
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bS
	if bS != 0 {
		j = an
		goto b
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	j = an
	goto b
ba:
	e7 = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[152])))
	if bK == 0 {
		goto bj
	}
	e8 = Fn8924(m, c, bM)
	a = m.M
	aP = e8
bk:
	if aP != 0 {
		Y = aP
		goto M
	}
	e = K
	f = 2394
	goto a
bb:
	e6 = m.Env.PyObject_GetItem(m, c, bL)
	a = m.M
	aO = e6
	goto bc
bj:
	e9 = m.Env.PyObject_GetItem(m, c, bM)
	a = m.M
	aP = e9
	goto bk
a4:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto Q
	}
	fe = m.G22
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_GivenExceptionMatches(m, bV, ff)
	a = m.M
	if fg != 0 {
		goto bl
	}
	e = K
	f = 2397
	goto a
Q:
	bW = Fn8768(m, aQ)
	a = m.M
	if bW != 0 {
		u = bW
		goto I
	}
	e = K
	f = 2397
	goto a
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
a5:
	fk = m.Env.PyObject_GetAttr(m, u, bX)
	a = m.M
	v = fk
	goto a6
a7:
	bZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bZ {
		goto R
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b0
	if b0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
R:
	fl = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fm = m.G12
	if fl == fm {
		goto bm
	}
	aa = v
	L = 0
	b5 = b + 60
	b6 = -2147483647
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	n = Fn8758(m, aa, b5, b6)
	a = m.M
	if L == 0 {
		goto t
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b7 {
		goto t
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b8
	if b8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
t:
	b9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b9 {
		goto S
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ca
	if ca != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
S:
	cb = 0
	if n != 0 {
		goto bo
	}
	e = cb
	f = 2397
	goto a
bm:
	aR = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < b1 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = b1 + 1
bp:
	b2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < b2 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = b2 + 1
bq:
	b3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b3 {
		goto T
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b4
	if b4 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
T:
	aa = aR
	L = aS
	b5 = b + 56
	b6 = 2
	goto bn
bo:
	fn = m.G18
	if n == fn {
		goto U
	}
	fo = m.G17
	if n == fo {
		goto U
	}
	fp = m.G5
	if n != fp {
		goto br
	}
U:
	fq = m.G18
	cd = base.B2i32(n == fq)
bs:
	ce = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ce {
		goto V
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cf
	if cf != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	if cd == 0 {
		goto bt
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cg + 1
bu:
	ch = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aT = 0
	o = m.Env.PyObject_VectorcallMethod(m, fs, b+56, int32(-2147483646), aT)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto W
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cj
	if cj != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	if o != 0 {
		goto bv
	}
	e = aT
	f = 2398
	goto a
br:
	cc = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= cc {
		cd = cc
		goto bs
	}
	S = n
	T = 2397
	goto d
X:
	cB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cB {
		goto Y
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cC
	if cC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	if cA == 0 {
		goto bw
	}
	cD = m.G17
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < cE {
		j = cD
		goto b
	}
	cF = m.G17
	*(*int32)(unsafe.Add(a, uint32(cF))) = cE + 1
	j = cF
	goto b
bt:
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[155])))
	p = Fn8752(m, fy)
	a = m.M
	if p != 0 {
		goto bx
	}
	e = cb
	f = 2413
	goto a
bv:
	ft = m.G18
	if o == ft {
		goto Z
	}
	fu = m.G17
	if o == fu {
		goto Z
	}
	fv = m.G5
	if o != fv {
		goto by
	}
Z:
	fw = m.G18
	cA = base.B2i32(o == fw)
	goto X
by:
	ck = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= ck {
		cA = ck
		goto X
	}
	S = o
	T = 2398
	goto d
bx:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fz = m.G27
	if aU != fz {
		goto bz
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		A = c
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cl + 1
	A = c
aa:
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[156])))
	ab = m.Env.PyUnicode_Concat(m, fM, A)
	a = m.M
	if ab != 0 {
		goto bA
	}
	aq = 0
	ai = p
	ar = A
	as = 2413
	goto J
bz:
	fA = m.G26
	if aU != fA {
		goto bB
	}
	fB = m.G26
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+44))
	fD = m.T0[fC].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ao = fD
ab:
	if ao != 0 {
		A = ao
		goto aa
	}
	dV = p
	dW = 0
	dX = 2413
	goto a8
bB:
	fE = m.G10
	if aU == fE {
		fF = m.G10
		fG = *(*int32)(unsafe.Add(a, uint32(fF)+44))
		fH = m.T0[fG].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		ao = fH
		goto ab
	}
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[157])))
	fK = m.Env.PyObject_Format(m, c, fJ)
	a = m.M
	ao = fK
	goto ab
bA:
	cm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cm {
		goto ac
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cn
	if cn != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ac:
	fN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fO = m.G12
	if fN == fO {
		goto bC
	}
	aX = 0
	ac = p
	cs = b + 60
	ct = -2147483647
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	ad = Fn8758(m, ac, cs, ct)
	a = m.M
	Fn8733(m, aX)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cu {
		goto ad
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cv
	if cv != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ad:
	cw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cw {
		goto ae
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cx
	if cx != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ae:
	ap = 2413
	ae = 0
	if ad == ae {
		e = ae
		f = ap
		goto a
	}
	aY = 0
	Fn8800(m, ad, aY, aY, aY)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cy {
		e = ae
		f = ap
		goto a
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cz
	if cz != 0 {
		e = ae
		f = ap
		goto a
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	e = ae
	f = ap
	goto a
bC:
	aV = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(p)+12))
	co = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < co {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = co + 1
bE:
	cp = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cp {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cp + 1
bF:
	cq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cq {
		goto af
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cr
	if cr != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
af:
	aX = aW
	ac = aV
	cs = b + 56
	ct = 2
	goto bD
bw:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fP = m.G16
	fQ = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[147])))
	if cG == fP {
		goto bG
	}
	fR = m.G35
	if cG != fR {
		goto bH
	}
bG:
	fS = Fn8924(m, c, cH)
	a = m.M
	g = fS
bI:
	if g != 0 {
		goto bJ
	}
	e = aT
	f = 2400
	goto a
bH:
	fT = m.Env.PyObject_GetItem(m, c, cH)
	a = m.M
	g = fT
	goto bI
bJ:
	fU = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[158])))
	fV = m.G5
	if af != fV {
		goto bK
	}
	fW = m.G5
	if g != fW {
		goto m
	}
n:
	dL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dL {
		goto u
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dM
	if dM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	dN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dN {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dN + 1
bL:
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gM = m.G16
	gN = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[152])))
	if dO == gM {
		goto bM
	}
	gO = m.G35
	if dO != gO {
		goto bN
	}
bM:
	gP = Fn8924(m, c, dP)
	a = m.M
	O = gP
bO:
	if O != 0 {
		goto bP
	}
	P = 0
	Q = d
	R = 2401
	goto p
ag:
	if cM != 0 {
		goto n
	}
	cN = 0
	cO = 2400
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[159])))
	cP = Fn8929(m, g, f7)
	a = m.M
	if cP < cN {
		D = cN
		y = g
		E = cO
		goto c
	}
	if cP != 0 {
		goto n
	}
	cQ = 0
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[160])))
	cR = Fn8929(m, g, f9)
	a = m.M
	if cR < cQ {
		D = cQ
		y = g
		E = cO
		goto c
	}
	cS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cS {
		goto ah
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cT
	if cT != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ah:
	if cR != 0 {
		goto u
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ga = m.G16
	gb = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[147])))
	if cU == ga {
		goto bQ
	}
	gc = m.G35
	if cU != gc {
		goto bR
	}
bQ:
	gd = Fn8924(m, c, cV)
	a = m.M
	B = gd
bS:
	if B != 0 {
		goto bT
	}
	e = 0
	f = 2402
	goto a
m:
	cI = 2400
	w = m.Env.PyObject_RichCompare(m, g, af, int32(2))
	a = m.M
	if w == 0 {
		S = g
		T = cI
		goto d
	}
	f1 = m.G18
	if w == f1 {
		goto ai
	}
	f2 = m.G17
	if w == f2 {
		goto ai
	}
	f3 = m.G5
	if w != f3 {
		goto bU
	}
ai:
	f4 = m.G18
	a0 = base.B2i32(w == f4)
bV:
	cJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cJ {
		goto aj
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cK
	if cK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aj:
	cL = 0
	if a0 < cL {
		D = cL
		y = g
		E = cI
		goto c
	}
	cM = a0
	goto ag
bK:
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fX = m.G10
	if aZ == fX {
		goto m
	}
	fY = m.G26
	if aZ != fY {
		goto bW
	}
	if g == af {
		goto n
	}
	goto m
bW:
	fZ = m.G27
	if aZ != fZ {
		goto m
	}
	if g == af {
		goto n
	}
	f0 = m.Env.PyUnicode_Equal(m, g, af)
	a = m.M
	cM = base.B2i32(f0 != 0)
	goto ag
bU:
	f5 = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	a0 = f5
	goto bV
bR:
	ge = m.Env.PyObject_GetItem(m, c, cV)
	a = m.M
	B = ge
	goto bS
bT:
	cW = 0
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[161])))
	cX = Fn8929(m, B, gg)
	a = m.M
	if !(cW <= cX) {
		D = cW
		y = B
		E = 2402
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cY {
		goto ak
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cZ
	if cZ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ak:
	if cX != 0 {
		goto bX
	}
	h = 0
v:
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[145])))
	z = Fn8752(m, gm)
	a = m.M
	if z != 0 {
		goto bY
	}
	e = h
	f = 2404
	goto a
bX:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c0 + 1
bZ:
	c1 = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	c2 = 0
	k = m.Env.PyObject_VectorcallMethod(m, gi, b+56, int32(-2147483646), c2)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c3 {
		goto al
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c4
	if c4 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	if k == 0 {
		e = c2
		f = 2402
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if ag < 1073741824 {
		goto b0
	}
	c5 = m.G5
	if k == c5 {
		h = c5
		goto v
	}
am:
	c8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c8 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c8 + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	c9 = m.Env.PyObject_VectorcallMethod(m, gk, b+56, int32(-2147483646), int32(0))
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < da {
		goto an
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = db
	if db != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
an:
	if c9 == 0 {
		goto b2
	}
	av = k
	aw = c9
	goto aI
b0:
	*(*int32)(unsafe.Add(a, uint32(k))) = ag + 1
	if ag == 1073741823 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	c6 = m.G5
	if k == c6 {
		h = c6
		goto v
	}
	goto am
ao:
	c7 = m.G5
	if k == c7 {
		h = c7
		goto v
	}
	goto am
b2:
	e = k
	f = 2403
	goto a
bY:
	gn = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[162])))
	gp = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(gp)+72))
	if dd == 0 {
		goto b3
	}
	gq = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, z, dc)
	a = m.M
	x = gq
b4:
	if x != 0 {
		goto b5
	}
	P = h
	Q = z
	R = 2404
	goto p
b3:
	gr = m.Env.PyObject_GetAttr(m, z, dc)
	a = m.M
	x = gr
	goto b4
b5:
	de = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < de {
		goto ap
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = df
	if df != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ap:
	gs = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gt = m.G12
	if gs == gt {
		goto b6
	}
	ah = x
	dk = b + 60
	a3 = 0
	dl = -2147483647
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a3
	q = Fn8758(m, ah, dk, dl)
	a = m.M
	Fn8733(m, a3)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dm {
		goto aq
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dn
	if dn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aq:
	if q != 0 {
		goto b8
	}
	e = h
	f = 2404
	goto a
b6:
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dg {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dg + 1
b9:
	dh = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dh {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dh + 1
ca:
	di = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < di {
		goto ar
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dj
	if dj != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ar:
	ah = a1
	dk = b + 56
	a3 = a2
	dl = 2
	goto b7
b8:
	gu = m.G18
	if q == gu {
		goto as
	}
	gv = m.G17
	if q == gv {
		goto as
	}
	gw = m.G5
	if q != gw {
		goto cb
	}
as:
	gx = m.G18
	dp = base.B2i32(q == gx)
cc:
	dq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dq {
		goto at
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dr
	if dr != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
at:
	if dp == 0 {
		goto cd
	}
	ds = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ds {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ds + 1
ce:
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gy = m.G16
	gz = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[152])))
	if dt == gy {
		goto cf
	}
	gA = m.G35
	if dt != gA {
		goto cg
	}
cf:
	gB = Fn8924(m, c, du)
	a = m.M
	N = gB
ch:
	if N != 0 {
		goto ci
	}
	aq = h
	ai = d
	ar = 0
	as = 2405
	goto J
cb:
	do = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= do {
		dp = do
		goto cc
	}
	D = h
	y = q
	E = 2404
	goto c
cd:
	dA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gF = m.G16
	gG = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[147])))
	if dA == gF {
		goto cj
	}
	gH = m.G35
	if dA != gH {
		goto ck
	}
cj:
	gI = Fn8924(m, c, dB)
	a = m.M
	C = gI
cl:
	if C != 0 {
		goto cm
	}
	e = h
	f = 2406
	goto a
cg:
	gC = m.Env.PyObject_GetItem(m, c, du)
	a = m.M
	N = gC
	goto ch
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	dv = m.Env.PyObject_VectorcallMethod(m, gE, b+56, int32(-2147483646), int32(0))
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dw {
		goto au
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dx
	if dx != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
au:
	dy = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dy {
		goto av
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dz
	if dz != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
av:
	if dv != 0 {
		F = h
		G = dv
		goto f
	}
	e = h
	f = 2405
	goto a
ck:
	gJ = m.Env.PyObject_GetItem(m, c, dB)
	a = m.M
	C = gJ
	goto cl
cm:
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[163])))
	dC = Fn8929(m, C, gL)
	a = m.M
	if !(0 <= dC) {
		D = h
		y = C
		E = 2406
		goto c
	}
	dD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dD {
		goto aw
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dE
	if dE != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aw:
	if dC == 0 {
		goto cn
	}
	dF = m.G17
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < dG {
		F = h
		G = dF
		goto f
	}
	dH = m.G17
	*(*int32)(unsafe.Add(a, uint32(dH))) = dG + 1
	F = h
	G = dH
	goto f
cn:
	dI = m.G18
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < dJ {
		F = h
		G = dI
		goto f
	}
	dK = m.G18
	*(*int32)(unsafe.Add(a, uint32(dK))) = dJ + 1
	F = h
	G = dK
	goto f
bN:
	gQ = m.Env.PyObject_GetItem(m, c, dP)
	a = m.M
	O = gQ
	goto bO
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	dQ = m.Env.PyObject_VectorcallMethod(m, gS, b+56, int32(-2147483646), int32(0))
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dR {
		goto ax
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dS
	if dS != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ax:
	dT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dT {
		goto ay
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dU
	if dU != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ay:
	if dQ != 0 {
		j = dQ
		goto b
	}
	e = 0
	f = 2401
	goto a
}
func Fn9081(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, fR, b, k, aB, cf, fS, fT, cg, bi, ch, fU, bj, fV, al, ci int32
	var cj, fW, fX, fY, bk, bl, ck, ae, fZ, f0, cl, cm, cn, f1, co, cp int32
	var q, cq, cr, af, f2, bm, bn, cs, bo, ct, cu, f3, bp, cv, bq, cw int32
	var cx, br, bs, z, cy, cz, cA, cB, cC, cD, cE, cF, cG, aC, cH, cI int32
	var bt, bu, cJ, bv, cK, bw, cL, bx, aD, A, by, am, t, u, f4, f5 int32
	var cM, f6, bz, cN, bA, cO, bB, cP, bC, cQ, v, aE, cR, cS, cT, aF int32
	var cU, cV, aG, bD, cW, f7, f8, f9, cX, cY, cZ, ga, gb, gc, c0, c1 int32
	var c2, c3, bE, bF, bG, c4, c5, bH, w, c6, gd, ge, c7, gf, gg, gh int32
	var B, c8, c9, gi, gj, aH, bI, da, db, dc, dd, an, de, df, ag, d int32
	var dg, dh, di, dj, dk, dl, dm, C, bJ, gk, gl, dn, do, dp, dq, gm int32
	var gn, gp, ao, bK, dr, aI, gq, gr, ah, ds, dt, ap, du, gs, gt, gu int32
	var dv, dw, dx, dy, gv, gw, gx, gy, e, aJ, dz, gz, gA, ai, bL, dA int32
	var dB, dC, gB, gC, gD, gE, gF, gG, gH, gI, dD, dE, gJ, D, aq, dF int32
	var dG, bM, dH, dI, gK, gL, gM, gN, dJ, dK, dL, dM, dN, dO, dP, dQ int32
	var dR, dS, dT, dU, dV, dW, dX, dY, dZ, ar, gO, bN, E, gP, d0, bO int32
	var d1, bP, d2, gQ, F, G, H, aK, d3, gR, gS, gT, gU, d4, gV, d5 int32
	var gW, gX, i, d6, d7, d8, d9, ea, eb, ec, gY, gZ, g0, g1, c, ed int32
	var ee, bQ, aL, ef, g2, g3, g4, g5, eg, g6, eh, g7, g8, I, ei, bR int32
	var ej, ek, el, x, em, g9, ha, hb, hc, en, hd, eo, he, hf, J, bS int32
	var bT, aj, ep, eq, as, er, es, et, hg, hh, hi, hj, eu, hk, ev, hl int32
	var hm, j, aM, ew, ex, ey, ez, hn, ho, hp, hq, y, eA, eB, bU, eC int32
	var eD, hr, hs, ht, at, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO int32
	var K, L, N, aN, h, f, g, aO, hu, hv, hw, hx, hy, eP, eQ, eR int32
	var hz, bV, hA, l, eS, hB, hC, hD, hE, eT, eU, eV, eW, hF, hG, hH int32
	var hI, aP, aQ, aR, hJ, bW, hK, hL, au, O, P, Q, hM, eX, hN, hO int32
	var hP, eY, hQ, hR, eZ, hS, e0, e1, e2, e3, R, e4, e5, hT, hU, bX int32
	var bY, e6, e7, hV, aS, aT, av, bZ, b0, e8, e9, ak, fa, fb, aU, fc int32
	var fd, S, n, o, hW, r, fe, ff, fg, aw, fh, fi, hX, ax, hY, hZ int32
	var b1, h0, h1, h2, h3, fj, fk, fl, s, h4, h5, h6, h7, h8, b2, fm int32
	var fn, fo, h9, ia, fp, fq, ib, ic, id, ay, fr, fs, aV, aW, aX, aY int32
	var aZ, b3, b4, b5, b6, b7, ft, fu, fv, a0, a1, az, aA, b8, b9, ca int32
	var cb, cc, cd, ce, T, p, U, V, W, X, Y, a2, fw, fx, fy, fz int32
	var a3, fA, fB, a4, fC, fD, fE, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, fF, fG, Z, aa, ab, ac, bh, fH, fI, fJ, fK, fL, fM int32
	var fN, fO int32
	var ie, ig, fP, fQ int64
	var ih float64
	_, _, _, _, _, _, _, _, _, _, _ = gc, gp, gu, gM, gT, g4, hb, hi, ht, hP, id
	ad = 0
	fR = m.G0
	b = fR - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ad
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(aB)+84))
	if cf&536870912 == ad {
		goto aD
	}
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[164])))
	cg = m.Env.PySequence_Contains(m, l1, fT)
	a = m.M
	if 0 <= cg {
		goto aE
	}
	K = ad
	L = 2635
	N = 0
b:
	aN = 0
	T = aN
	p = K
	U = L
	V = N
	W = aN
	X = aN
	Y = aN
c:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if a2 == 0 {
		goto k
	}
	fw = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fw {
		goto k
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fx
	if fx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
k:
	if p == 0 {
		goto l
	}
	fy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fy {
		goto l
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fz
	if fz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if a3 == 0 {
		goto m
	}
	fA = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fA {
		goto m
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fB
	if fB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if a4 == 0 {
		goto n
	}
	fC = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fC {
		goto n
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fD
	if fD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
n:
	fE = m.G1
	Fn8765(m, fE+22220, U, fE+3787)
	a = m.M
	a5 = T
	a6 = V
	a7 = W
	a8 = X
	a9 = Y
	ba = 0
F:
	if a9 == 0 {
		Z = a5
		aa = a6
		ab = a7
		ac = a8
		bh = ba
		goto o
	}
	bb = a5
	bc = a6
	bd = a7
	be = a8
	bf = a9
	bg = ba
aF:
	fF = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fF {
		Z = bb
		aa = bc
		ab = bd
		ac = be
		bh = bg
		goto o
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fG
	if fG != 0 {
		Z = bb
		aa = bc
		ab = bd
		ac = be
		bh = bg
		goto o
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	Z = bb
	aa = bc
	ab = bd
	ac = be
	bh = bg
o:
	if ac == 0 {
		goto p
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fH {
		goto p
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fI
	if fI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
p:
	if ab == 0 {
		goto q
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fJ {
		goto q
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fK
	if fK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
q:
	if Z == 0 {
		goto r
	}
	fL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fL {
		goto r
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fM
	if fM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
r:
	if aa == 0 {
		goto s
	}
	fN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fN {
		goto s
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fO
	if fO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
s:
	m.G0 = b + 192
	return bh
t:
	T = b9
	p = ca
	U = cb
	V = cc
	W = cd
	X = ce
	Y = d
	goto c
d:
	b8 = 0
	b9 = b8
	ca = az
	cb = aA
	cc = b8
	cd = b8
	ce = ah
	goto t
g:
	T = r
	p = a0
	U = a1
	V = aw
	W = O
	X = P
	Y = Q
	goto c
G:
	ft = m.G5
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < fu {
		a5 = b3
		a6 = b4
		a7 = b5
		a8 = b6
		a9 = b7
		ba = ft
		goto F
	}
	fv = m.G5
	*(*int32)(unsafe.Add(a, uint32(fv))) = fu + 1
	a5 = b3
	a6 = b4
	a7 = b5
	a8 = b6
	a9 = b7
	ba = fv
	goto F
h:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	b3 = aV
	b4 = aW
	b5 = aX
	b6 = aY
	b7 = aZ
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	hM = m.G5
	if l1 != hM {
		goto aG
	}
	eX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eX + 20102
	hN = m.G4
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = m.Env.PyErr_Format(m, hO, eX+125025, b+64)
	a = m.M
aH:
	e8 = 0
aI:
	e9 = 0
	T = e9
	p = e8
	U = 2652
	V = e9
	W = O
	X = P
	Y = Q
	goto c
e:
	O = au
	P = ah
	Q = d
	goto H
a:
	Fn8733(m, h)
	a = m.M
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aO
	hu = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn8733(m, hu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aO
	hv = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn8733(m, hv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aO
	hw = m.G36
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = Fn8936(m, ar, hx)
	a = m.M
	if hy != 0 {
		goto aJ
	}
	aQ = 0
	aR = f
u:
	Fn8939(m, ar, F, H, G)
	a = m.M
	b9 = 0
	ca = aQ
	cb = aR
	cc = aO
	cd = g
	ce = ah
	goto t
I:
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gd = m.G16
	ge = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[164])))
	if c6 == gd {
		goto aK
	}
	gf = m.G35
	if c6 != gf {
		goto aL
	}
aK:
	gg = Fn8924(m, l1, c7)
	a = m.M
	B = gg
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = B
	c8 = 2636
	if B != 0 {
		goto aN
	}
	c9 = 0
	K = c9
	L = c8
	N = c9
	goto b
aD:
	ae = 0
	if cf&33554432 == ae {
		b3 = ae
		b4 = ae
		b5 = ae
		b6 = ae
		b7 = ae
		goto G
	}
	fZ = m.G14
	if aB == fZ {
		goto aO
	}
	f0 = m.G13
	if aB != f0 {
		goto aP
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = l1
	cl = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < cl {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = cl + 1
aQ:
	cm = l1 + 12
	cn = l1 + 16
	f1 = m.G14
	co = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aB == f1 {
		goto aR
	}
	cp = 1
	if cp <= co {
		goto aS
	}
aT:
	bE = 0
J:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	bF = bE
K:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+184))
	c4 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < c4 {
		goto L
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = c5
	if c5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
L:
	bH = 0
	aV = 0
	aW = bF
	aX = bH
	aY = bH
	aZ = bH
	goto h
aE:
	bi = 0
	if cg != 1 {
		O = bi
		P = bi
		Q = bi
		goto H
	}
	ch = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[144])))
	bj = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[165])))
	fV = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, fU, bj, fV)
	a = m.M
	if al == 0 {
		goto aU
	}
	ci = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ci {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ci + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = al
	w = al
	goto I
aU:
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj == 0 {
		goto M
	}
	fW = m.G22
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_GivenExceptionMatches(m, cj, fX)
	a = m.M
	if fY != 0 {
		goto aW
	}
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bk
	K = bk
	L = 2636
	N = bk
	goto b
M:
	bl = Fn8768(m, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bl
	if bl != 0 {
		w = bl
		goto I
	}
	ck = 0
	K = ck
	L = 2636
	N = ck
	goto b
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
N:
	K = c2
	L = 2660
	N = c3
	goto b
O:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c1
	c2 = c1
	c3 = c0
	goto N
P:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cY
	cZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cZ + 22280
	ga = m.G11
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_Format(m, gb, cZ+62705, b)
	a = m.M
	c2 = cY
	c3 = cX
	goto N
Q:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bD
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == bD {
		bF = aG
		goto K
	}
	f7 = m.G25
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = Fn8789(m, cW, f8)
	a = m.M
	if f9 != 0 {
		goto aX
	}
	K = bD
	L = 2659
	N = aG
	goto b
R:
	cG = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cG == 0 {
		cX = z
		goto P
	}
	aC = Fn9081(m, cG, z)
	a = m.M
	if aC == 0 {
		c0 = z
		goto O
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cH {
		goto aY
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cI
	if cI != 0 {
		goto aZ
	}
	bt = 0
	bu = z
S:
	bv = z
	bw = cE
	bx = aC
	A = bt
	am = bu
	cJ = bv
	cK = bw
	cL = bx
	aD = A
	by = am
v:
	switch aD {
	case 0:
		goto a0
	case 1:
		goto a1
	default:
	}
	t = cK
	u = by
T:
	if cD == 0 {
		goto a2
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(cC)))
	f5 = m.G14
	cM = *(*int32)(unsafe.Add(a, uint32(cB)))
	if f4 != f5 {
		goto a3
	}
	if t < cM {
		goto a4
	}
	bE = u
	goto J
w:
	z = br
	cy = l1
	cz = cm
	cA = 0
	cB = l1 + 8
	cC = l1 + 4
	cD = bs
	cE = 1
	cF = cn
	goto R
U:
	cx = 1
	*(*int32)(unsafe.Add(a, uint32(bq))) = cw + cx
	br = bq
	bs = cx
	goto w
aR:
	cu = 1
	if co < cu {
		goto aT
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(cm)))
	bp = *(*int32)(unsafe.Add(a, uint32(f3)))
	cv = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cv {
		br = bp
		bs = cu
		goto w
	}
	bq = bp
	cw = cv
	goto U
aS:
	bo = *(*int32)(unsafe.Add(a, uint32(cn)))
	ct = *(*int32)(unsafe.Add(a, uint32(bo)))
	if ct < 1073741824 {
		bq = bo
		cw = ct
		goto U
	}
	br = bo
	bs = cp
	goto w
aP:
	q = m.Env.PyObject_GetIter(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = q
	cq = 0
	cr = 2659
	if q == 0 {
		K = cq
		L = cr
		N = 0
		goto b
	}
	af = 0
	f2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(f2)+112))
	if bm == af {
		T = af
		p = cq
		U = cr
		V = af
		W = af
		X = af
		Y = af
		goto c
	}
	bn = 0
	cs = m.T0[bm].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if cs == bn {
		aG = bn
		goto Q
	}
	z = cs
	cy = q
	cz = q + 12
	cA = bm
	cB = q + 8
	cC = q + 4
	cD = bn
	cE = -1
	cF = q + 16
	goto R
aY:
	bt = 1
	bu = ad
	goto S
aZ:
	bt = 2
	bu = z
	goto S
a1:
	A = 2
	am = cJ
	aD = A
	by = am
	goto v
a0:
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	A = 1
	aD = A
	goto v
a5:
	bv = v
	bw = aE
	bx = aF
	A = 0
	am = v
	cJ = bv
	cK = bw
	cL = bx
	aD = A
	by = am
	goto v
V:
	cR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cR {
		goto W
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cS
	if cS != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
W:
	cT = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cT == 0 {
		cX = v
		goto P
	}
	aF = Fn9081(m, cT, v)
	a = m.M
	if aF == 0 {
		c0 = v
		goto O
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cU {
		t = aE
		u = v
		goto T
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cV
	if cV != 0 {
		t = aE
		u = v
		goto T
	}
	goto a5
a2:
	cQ = m.T0[cA].(func(*base.Module, int32) int32)(m, cy)
	a = m.M
	if cQ != 0 {
		v = cQ
		aE = t
		goto V
	}
	aG = u
	goto Q
x:
	v = bC
	aE = t + 1
	goto V
X:
	*(*int32)(unsafe.Add(a, uint32(bB))) = cP + 1
	bC = bB
	goto x
a3:
	if t < cM {
		goto a6
	}
	bE = u
	goto J
a4:
	f6 = *(*int32)(unsafe.Add(a, uint32(cz)))
	bz = *(*int32)(unsafe.Add(a, uint32(f6+t<<2)))
	cN = *(*int32)(unsafe.Add(a, uint32(bz)))
	if cN < 1073741824 {
		bB = bz
		cP = cN
		goto X
	}
	bC = bz
	goto x
a6:
	bA = *(*int32)(unsafe.Add(a, uint32(cF+t<<2)))
	cO = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cO {
		bC = bA
		goto x
	}
	bB = bA
	cP = cO
	goto X
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	bF = aG
	goto K
aL:
	gh = m.Env.PyObject_GetItem(m, l1, c7)
	a = m.M
	B = gh
	goto aM
aN:
	gi = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gj = m.G12
	if gi == gj {
		goto a7
	}
	an = w
	de = b + 172
	df = -2147483647
	ag = 0
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ag
	d = Fn8758(m, an, de, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	if ag == 0 {
		goto y
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dg {
		goto y
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dh
	if dh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
y:
	di = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < di {
		goto Y
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dj
	if dj != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Y:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dl {
		goto Z
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dm
	if dm != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
Z:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = C
	if d == C {
		T = C
		p = dk
		U = c8
		V = C
		W = C
		X = C
		Y = C
		goto c
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bJ
	gk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(gk)+87)))
	if gl&16 != 0 {
		goto a9
	}
	dn = m.G5
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	if do < 1073741824 {
		dQ = do
		dR = bJ
		goto aa
	}
	dW = 0
	dX = bJ
	dY = dn
ba:
	dZ = 0
	bb = dZ
	bc = dZ
	bd = dW
	be = dX
	bf = d
	bg = dY
	goto aF
a7:
	aH = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(w)+12))
	da = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < da {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = da + 1
bb:
	db = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < db {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = db + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aH
	dc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dc {
		goto ab
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dd
	if dd != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ab:
	an = aH
	de = b + 168
	df = 2
	ag = bI
	goto a8
bd:
	ar = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gO = *(*int32)(unsafe.Add(a, uint32(ar)+92))
	bN = gO
be:
	E = *(*int32)(unsafe.Add(a, uint32(bN)))
	if E == 0 {
		goto bf
	}
	gP = m.G5
	if E != gP {
		goto bg
	}
bf:
	d0 = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if d0 != 0 {
		bN = d0
		goto be
	}
	bO = 0
	F = bO
	G = bO
	H = bO
bh:
	aK = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aK != 0 {
		goto bi
	}
	d3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d3 + 57040
	gR = m.G11
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = m.Env.PyErr_Format(m, gS, d3+62705, b+96)
	a = m.M
	d7 = 2644
bj:
	d8 = 0
	h = d8
	f = d7
	g = d8
	goto a
ac:
	dW = dT
	dX = dU
	dY = dV
	goto ba
aa:
	dS = m.G5
	*(*int32)(unsafe.Add(a, uint32(dS))) = dQ + 1
	dT = 0
	dU = dR
	dV = dS
	goto ac
a9:
	dp = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if dp != 0 {
		goto bk
	}
	dq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dq + 22285
	gm = m.G11
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_Format(m, gn, dq+62705, b+16)
	a = m.M
	dr = 0
bl:
	aI = 0
	b9 = aI
	ca = dr
	cb = 2639
	cc = aI
	cd = aI
	ce = aI
	goto t
bm:
	gq = m.G17
	gr = m.G18
	if bK == 1 {
		goto bn
	}
	ah = gq
bo:
	ds = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ds {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ds + 1
bp:
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dt {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dt + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	ap = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ap != 0 {
		goto br
	}
	du = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = du + 22285
	gs = m.G11
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, du+62705, b+32)
	a = m.M
	az = ao
	aA = 2640
	goto d
bk:
	ao = 0
	bK = m.Env.PySequence_Contains(m, dp, d)
	a = m.M
	if ao <= bK {
		goto bm
	}
	dr = ao
	goto bl
bn:
	ah = gr
	goto bo
br:
	dv = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+52))
	dx = *(*int32)(unsafe.Add(a, uint32(dv)+56))
	if dx == 0 {
		goto ad
	}
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	if dy == 0 {
		goto ad
	}
	gv = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, ap, d)
	a = m.M
	e = gv
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e
	aJ = 2640
	if e == 0 {
		az = ao
		aA = aJ
		goto d
	}
	dz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gz = m.G26
	gA = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[166])))
	if dz != gz {
		goto bs
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bL&1 == 0 {
		goto bt
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dA {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dA + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ai
	aq = ai
bv:
	dF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dF {
		goto af
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dG
	if dG != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bM
	dH = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if dH != 0 {
		goto bw
	}
	dI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dI + 22285
	gK = m.G11
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_Format(m, gL, dI+62705, b+48)
	a = m.M
	az = bM
	aA = aJ
	goto d
ad:
	if dw == 0 {
		goto bx
	}
	gw = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	if gw != 0 {
		gx = Fn8769(m, ap, d)
		a = m.M
		e = gx
		goto ae
	}
bx:
	gy = Fn8770(m, ap, d)
	a = m.M
	e = gy
	goto ae
f:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = D
	if D == 0 {
		az = ao
		aA = aJ
		goto d
	}
	aq = D
	goto bv
by:
	dD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dB != 0 {
		goto bz
	}
	dE = dD
bA:
	gJ = m.Env.PyLong_FromLong(m, dE+1)
	a = m.M
	D = gJ
	goto f
bs:
	gG = m.G10
	if dz != gG {
		goto bB
	}
	ih = *(*float64)(unsafe.Add(a, uint32(e)+8))
	gH = m.Env.PyFloat_FromDouble(m, base.F64_add(ih, float64(1)))
	a = m.M
	D = gH
	goto f
bt:
	dB = bL & 2
	dC = int32(uint32(bL) >> 3)
	if dC == 1 {
		goto by
	}
	if dC != 2 {
		goto bC
	}
	ie = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	ig = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	fP = ie<<30 | ig
	if dB != 0 {
		goto bD
	}
	fQ = fP
bE:
	gB = m.Env.PyLong_FromLongLong(m, fQ+1)
	a = m.M
	D = gB
	goto f
bC:
	gC = m.G26
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+48))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = m.T0[gE].(func(*base.Module, int32, int32) int32)(m, e, ai)
	a = m.M
	D = gF
	goto f
bD:
	fQ = 0 - fP
	goto bE
bB:
	gI = m.Env.PyNumber_InPlaceAdd(m, e, ai)
	a = m.M
	D = gI
	goto f
bz:
	dE = 0 - dD
	goto bA
bw:
	gN = m.Env.PyObject_SetItem(m, dH, d, aq)
	a = m.M
	if gN < 0 {
		az = bM
		aA = aJ
		goto d
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dJ {
		goto ag
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dK
	if dK != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dL {
		goto ah
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dM
	if dM != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	if bK != 1 {
		goto bd
	}
	dN = m.G5
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.G18
	if 1073741824 <= dO {
		dT = 0
		dU = dP
		dV = dN
		goto ac
	}
	dQ = dO
	dR = dP
	goto aa
bg:
	d1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d1 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = d1 + 1
bF:
	bP = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < d2 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = d2 + 1
bG:
	gQ = m.Env.PyException_GetTraceback(m, E)
	a = m.M
	F = bP
	G = gQ
	H = E
	goto bh
bH:
	d9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+52))
	eb = *(*int32)(unsafe.Add(a, uint32(d9)+56))
	if eb == 0 {
		goto ai
	}
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	if ec == 0 {
		goto ai
	}
	gY = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, i, d)
	a = m.M
	c = gY
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c
	if c != 0 {
		goto bI
	}
	h = i
	f = d6
	g = 0
	goto a
bi:
	gU = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[167])))
	gV = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(gV)+72))
	if d5 == 0 {
		goto bJ
	}
	gW = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, aK, d4)
	a = m.M
	i = gW
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = i
	d6 = 2644
	if i != 0 {
		goto bH
	}
	d7 = d6
	goto bj
bJ:
	gX = m.Env.PyObject_GetAttr(m, aK, d4)
	a = m.M
	i = gX
	goto bK
ai:
	if ea == 0 {
		goto bL
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	if gZ != 0 {
		g0 = Fn8769(m, i, d)
		a = m.M
		c = g0
		goto aj
	}
bL:
	g1 = Fn8770(m, i, d)
	a = m.M
	c = g1
	goto aj
bI:
	ed = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ed {
		goto ak
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ee
	if ee != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ak:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bQ
	aL = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aL == 0 {
		ef = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = ef + 57040
		g2 = m.G11
		g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
		g4 = m.Env.PyErr_Format(m, g3, ef+62705, b+112)
		a = m.M
		h = bQ
		f = 2645
		g = c
		goto a
	}
	g5 = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[168])))
	g6 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(g6)+72))
	if eh == 0 {
		goto bM
	}
	g7 = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, aL, eg)
	a = m.M
	I = g7
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = I
	ei = 2645
	bR = 0
	if I == bR {
		h = bR
		f = ei
		g = c
		goto a
	}
	ej = m.Env.PySequence_Contains(m, I, c)
	a = m.M
	if ej < 0 {
		h = bR
		f = ei
		g = c
		goto a
	}
	ek = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ek {
		goto al
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = el
	if el != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if ej != 1 {
		goto bO
	}
	if x != 0 {
		goto bP
	}
	em = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = em + 57040
	g9 = m.G11
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_Format(m, ha, em+62705, b+128)
	a = m.M
	h = 0
	f = 2646
	g = c
	goto a
bM:
	g8 = m.Env.PyObject_GetAttr(m, aL, eg)
	a = m.M
	I = g8
	goto bN
bO:
	if x != 0 {
		goto bQ
	}
	et = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = et + 57040
	hg = m.G11
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = m.Env.PyErr_Format(m, hh, et+62705, b+144)
	a = m.M
	h = 0
	f = 2647
	g = c
	goto a
bP:
	hc = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[168])))
	hd = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(hd)+72))
	if eo == 0 {
		goto bR
	}
	he = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, x, en)
	a = m.M
	J = he
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = J
	bS = 2646
	bT = 0
	if J == bT {
		h = bT
		f = bS
		g = c
		goto a
	}
	aj = Fn8753(m, J, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aj
	if aj == 0 {
		h = bT
		f = bS
		g = c
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ep {
		goto am
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eq
	if eq != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
am:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = as
	Fn8800(m, aj, as, as, as)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < er {
		goto an
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = es
	if es != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	h = as
	f = bS
	g = c
	goto a
bR:
	hf = m.Env.PyObject_GetAttr(m, x, en)
	a = m.M
	J = hf
	goto bS
bQ:
	hj = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[160])))
	hk = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(hk)+72))
	if ev == 0 {
		goto bT
	}
	hl = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, x, eu)
	a = m.M
	j = hl
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = j
	aM = 2647
	if j != 0 {
		goto bV
	}
	h = 0
	f = aM
	g = c
	goto a
bT:
	hm = m.Env.PyObject_GetAttr(m, x, eu)
	a = m.M
	j = hm
	goto bU
bV:
	ew = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+52))
	ey = *(*int32)(unsafe.Add(a, uint32(ew)+56))
	if ey == 0 {
		goto ao
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	if ez == 0 {
		goto ao
	}
	hn = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, j, c)
	a = m.M
	y = hn
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = y
	if y == 0 {
		h = j
		f = aM
		g = c
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eA {
		goto aq
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eB
	if eB != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aq:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bU
	eC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if eC != 0 {
		goto bW
	}
	eD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eD + 22280
	hr = m.G11
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_Format(m, hs, eD+62705, b+160)
	a = m.M
	h = bU
	f = aM
	g = c
	goto a
ao:
	if ex == 0 {
		goto bX
	}
	ho = *(*int32)(unsafe.Add(a, uint32(ex)+12))
	if ho != 0 {
		hp = Fn8769(m, j, c)
		a = m.M
		y = hp
		goto ap
	}
bX:
	hq = Fn8770(m, j, c)
	a = m.M
	y = hq
	goto ap
bW:
	at = Fn9081(m, eC, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = at
	if at == 0 {
		h = bU
		f = aM
		g = c
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eE {
		goto ar
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eF
	if eF != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	eG = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eG {
		goto as
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eH
	if eH != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
as:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eI
	if F == eI {
		goto z
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eJ {
		goto z
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eK
	if eK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
z:
	if H == 0 {
		goto A
	}
	eL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eL {
		goto A
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eM
	if eM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
A:
	if G == 0 {
		au = c
		goto e
	}
	eN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eN {
		au = c
		goto e
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eO
	if eO != 0 {
		au = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	au = c
	goto e
bY:
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn8733(m, hJ)
	a = m.M
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bW
	hK = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn8733(m, hK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bW
	hL = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn8733(m, hL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bW
	Fn8939(m, ar, F, H, G)
	a = m.M
	au = g
	goto e
aJ:
	eP = m.G1
	Fn8765(m, eP+22220, f, eP+3787)
	a = m.M
	Fn8918(m, ar, b+188, b+180, b+184)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eQ {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eQ + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d
	eR = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hz
	bV = 0
	hA = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[170])))
	l = m.Env.PyObject_VectorcallMethod(m, hA, b+168, int32(-2147483646), bV)
	a = m.M
	Fn8733(m, d)
	a = m.M
	eS = 2649
	if l == bV {
		aQ = bV
		aR = eS
		goto u
	}
	hB = m.G18
	if l == hB {
		goto at
	}
	hC = m.G17
	if l == hC {
		goto at
	}
	hD = m.G5
	if l != hD {
		goto b0
	}
at:
	hE = m.G18
	eU = base.B2i32(l == hE)
b1:
	eV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eV {
		goto au
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eW
	if eW != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
au:
	if eU != 0 {
		goto bY
	}
	hF = m.Env.PyThreadState_Get(m)
	a = m.M
	hG = *(*int32)(unsafe.Add(a, uint32(b)+188))
	hH = *(*int32)(unsafe.Add(a, uint32(b)+180))
	hI = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn8790(m, hF, hG, hH, hI)
	a = m.M
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aP
	aQ = aP
	aR = 2650
	goto u
b0:
	eT = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= eT {
		eU = eT
		goto b1
	}
	aQ = l
	aR = eS
	goto u
av:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if aU == 0 {
		goto B
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fc {
		goto B
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fd
	if fd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
B:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ak
	n = S
	o = S
aw:
	hW = Fn8923(m, ak, fb, b+176, b+180, b+188, fa)
	a = m.M
	switch hW + 1 {
	case 0:
		T = n
		p = S
		U = 2652
		V = o
		W = O
		X = P
		Y = Q
		goto c
	case 1:
		goto b2
	default:
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if n == 0 {
		goto C
	}
	fe = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fe {
		goto C
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ff
	if ff != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fg
	aw = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if o == fg {
		goto D
	}
	fh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fh {
		goto D
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fi
	if fi != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	hX = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[171])))
	hY = m.G5
	if ax != hY {
		goto b3
	}
	hZ = m.G5
	if r != hZ {
		goto i
	}
E:
	h9 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(h9)+87)))
	if ia&2 != 0 {
		n = r
		o = aw
		goto aw
	}
b4:
	fp = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fp != 0 {
		goto b5
	}
	fq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fq + 22280
	ib = m.G11
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = m.Env.PyErr_Format(m, ic, fq+62705, b+80)
	a = m.M
	a0 = S
	a1 = 2657
	goto g
ax:
	ak = R
	fa = 0
	fb = e3
	goto av
aG:
	eY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hQ = m.G16
	hR = m.G1
	if eY == hQ {
		goto b6
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[172])))
	hS = m.G35
	if eY != hS {
		goto b7
	}
b6:
	e0 = m.Env.PyDict_Size(m, l1)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < e1 {
		av = l1
		bZ = 1
		b0 = e0
		goto ay
	}
	e2 = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e1 + e2
	av = l1
	bZ = e2
	b0 = e0
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = av
	if av != 0 {
		ak = av
		fa = bZ
		fb = b0
		goto av
	}
	goto aH
b7:
	if eZ == 0 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = l1
	e3 = 0
	R = m.Env.PyObject_VectorcallMethod(m, eZ, b+168, int32(-2147483647), e3)
	a = m.M
	if R != 0 {
		goto b9
	}
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e4
	e8 = e4
	goto aI
j:
	av = aS
	bZ = aT
	b0 = 0
	goto ay
b8:
	hV = m.Env.PyObject_GetIter(m, l1)
	a = m.M
	aS = hV
	aT = 0
	goto j
b9:
	e5 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	hT = m.G13
	if e5 == hT {
		goto ax
	}
	hU = m.G14
	if e5 == hU {
		goto ax
	}
	bX = m.Env.PyObject_GetIter(m, R)
	a = m.M
	bY = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < e6 {
		aS = bX
		aT = bY
		goto j
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = e7
	if e7 != 0 {
		aS = bX
		aT = bY
		goto j
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	aS = bX
	aT = bY
	goto j
az:
	if fo == 0 {
		goto b4
	}
	goto E
i:
	fl = 2653
	s = m.Env.PyObject_RichCompare(m, r, ax, int32(2))
	a = m.M
	if s == 0 {
		a0 = S
		a1 = fl
		goto g
	}
	h4 = m.G18
	if s == h4 {
		goto aA
	}
	h5 = m.G17
	if s == h5 {
		goto aA
	}
	h6 = m.G5
	if s != h6 {
		goto ca
	}
aA:
	h7 = m.G18
	b2 = base.B2i32(s == h7)
cb:
	fm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fm {
		goto aB
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fn
	if fn != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aB:
	if 0 <= b2 {
		fo = b2
		goto az
	}
	a0 = 0
	a1 = fl
	goto g
b2:
	fj = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fj {
		aV = n
		aW = o
		aX = O
		aY = P
		aZ = Q
		goto h
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fk
	if fk != 0 {
		aV = n
		aW = o
		aX = O
		aY = P
		aZ = Q
		goto h
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	aV = n
	aW = o
	aX = O
	aY = P
	aZ = Q
	goto h
b3:
	b1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h0 = m.G10
	if b1 == h0 {
		goto i
	}
	h1 = m.G26
	if b1 != h1 {
		goto cc
	}
	if r == ax {
		goto E
	}
	goto i
cc:
	h2 = m.G27
	if b1 != h2 {
		goto i
	}
	if r == ax {
		goto E
	}
	h3 = m.Env.PyUnicode_Equal(m, r, ax)
	a = m.M
	fo = base.B2i32(h3 != 0)
	goto az
ca:
	h8 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	b2 = h8
	goto cb
b5:
	ay = Fn9081(m, fp, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ay
	if ay == 0 {
		a0 = S
		a1 = 2657
		goto g
	}
	fr = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fr {
		goto aC
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fs
	if fs != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	n = r
	o = aw
	goto aw
}
func Fn9087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e3 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e3
	gL = *(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[143])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq + 19066
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aq + 27635
	e6 = m.G15
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_Format(m, e7, aq+124861, b+16)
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
	Fn8765(m, e1+19026, 2706, e1+3787)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aP + 19066
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP + 27635
	gI = m.G15
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = m.Env.PyErr_Format(m, gJ, aP+124861, b+48)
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
	Fn8765(m, eK+19026, R, eK+3787)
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
	fa = Fn8903(m, l3, bo, b+80, b+96, l2, ap, e9+19066)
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
	e5 = Fn8903(m, l3, bo, b+80, b+96, l2, ap, e4+19066)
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
	fh = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[144])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[173])))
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
	c = Fn8758(m, ag, bH, bI)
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
	a1 = Fn8768(m, a0)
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
	gq = Fn8942(m, L, G)
	a = m.M
	bk = gq
ai:
	if bk == 0 {
		N = B
		goto e
	}
C:
	d5 = m.G1
	Fn8765(m, d5+19026, B, d5+3787)
	a = m.M
	Fn8918(m, V, b+116, b+120, b+124)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d6 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = d6 + 1
bb:
	d7 = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[170])))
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
	Fn8790(m, gE, gF, gG, gH)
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
	fy = Fn9088(m, c)
	a = m.M
	g = fy
	goto ah
a8:
	fw = m.G1
	fx = Fn9026(m, fw+1033308, c)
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
	bZ = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[167])))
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
		fI = Fn8769(m, w, g)
		a = m.M
		f = fI
		goto ao
	}
bt:
	fJ = Fn8770(m, w, g)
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
	cb = Fn9089(m, q, f)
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
	fL = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[144])))
	a7 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[173])))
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
	a8 = Fn8768(m, a7)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = cu + 20102
	fV = m.G4
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_Format(m, fW, cu+125025, b)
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
	cw = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[172])))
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
	f4 = Fn8923(m, bd, cF, b+108, b+112, b+116, cE)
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
	cR = Fn9089(m, q, J)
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
		gh = Fn8769(m, x, f)
		a = m.M
		K = gh
		goto aB
	}
bP:
	gi = Fn8770(m, x, f)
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
	Z = Fn8758(m, al, dp, do)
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
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[174])))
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
func Fn10758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn10601(m, fK+10107, 330, fK+2275)
	a = m.M
	am = W
	goto d
Q:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	a9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9 + 10167
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9 + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9 + 125320
	hM = m.G15
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_Format(m, hN, a9+124861, b+64)
	a = m.M
	goto b
N:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	am = fF
	goto d
aJ:
	fO = m.G1
	hP = *(*int64)(unsafe.Add(a, uint32(fO)+uint32(_consts[175])))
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
	fQ = Fn10720(m, l3, l1+l2<<2, b+88, p, b+84, bN, ba, fP+10167, 1)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b0 + 10497
	fV = m.G11
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_Format(m, fW, b0+62705, b+32)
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
	Fn10601(m, fs+10107, al, fs+2275)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aO + 10167
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aO + 125320
	fR = m.G15
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_Format(m, fS, aO+124861, b)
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
	f0 = m.Env.Py_EnterRecursiveCall(m, fZ+12782)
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
	m.Env.PyErr_SetString(m, f4, f2+51519)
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
	cd = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[176])))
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
	cg = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[177])))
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
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[178])))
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
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[179])))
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
	Fn10589(m, I, o, w, s)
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
	bh = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[180])))
	cu = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cu {
		bi = bh
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cu + 1
	gn = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[180])))
	bi = gp
bb:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cv
	gq = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[176])))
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
	cz = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[181])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cE + 23007
	gz = m.G4
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = m.Env.PyErr_Format(m, gA, cE+125025, b+48)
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
	cG = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[182])))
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
	gI = Fn10752(m, r, cP, b+104, 0, b+108, cQ)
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
	ao = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[183])))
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
	di = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[184])))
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
	g4 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[185])))
	bt = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[186])))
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
	do = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[187])))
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
	dD = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[188])))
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
	c8 = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[179])))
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
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[189])))
	aC = Fn10639(m, H, gZ, ap)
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
	bu = Fn10607(m, bt)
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
		hi = Fn10608(m, q, c)
		a = m.M
		x = hi
		goto aq
	}
bV:
	hj = Fn10609(m, q, c)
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
	hs = Fn10604(m, J, z)
	a = m.M
	bC = hs
aB:
	if bC == 0 {
		goto ag
	}
bW:
	bD = m.G1
	Fn10601(m, bD+10107, 347, bD+2275)
	a = m.M
	Fn10736(m, I, b+96, b+108, b+100)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[188])))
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
	Fn10589(m, I, o, w, s)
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
	Fn10589(m, I, o, w, s)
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
	d8 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[190])))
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
	eh = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[188])))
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
	Fn10589(m, I, o, w, s)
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
