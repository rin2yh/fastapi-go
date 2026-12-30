//go:build !arm64 && !amd64

package p11

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p10"
	"unsafe"
)

func Fn282(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)+8))
	if a == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, a, l2)
	d = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	c = 0
b:
	return c
}
func Fn4572(m *base.Module, l0 int32) int32 {
	a := m.M
	var gc, e, gd, cb, ge, gf, gg, cc, cd, aZ, bw, ce, cf, cg, ch, ci int32
	var cj, bx, gh, gi, gj, gk, by, ck, bz, cl, gl, cm, bA, gm, cn, gn int32
	var co, cp, cq, cr, cs, ct, cu, bB, p, ax, cv, cw, bC, gp, gq, am int32
	var a0, X, gr, gs, cx, cy, gt, cz, cA, bD, ay, gu, gv, bE, a1, bF int32
	var bG, a2, a3, bH, a4, bI, bJ, gw, cB, cC, a5, gx, a6, cD, cE, gy int32
	var cF, cG, gz, Y, cH, gA, cI, gB, cJ, gC, cK, gD, cL, gE, cM, gF int32
	var cN, cO, cP, bK, gG, gH, gI, cQ, gJ, cR, az, cS, cT, cU, cV, gK int32
	var gL, cW, gM, gN, gO, gP, bL, gQ, gR, gS, gT, bM, gU, gV, cX, gW int32
	var gX, gY, gZ, g0, g1, a7, g2, g3, g4, bN, aA, g5, q, bO, cY, cZ int32
	var an, c0, ao, c1, g6, g7, g8, c2, c3, ap, c4, g9, ha, hb, c5, c6 int32
	var aq, c7, hc, hd, he, c8, c9, da, db, dc, hf, bP, hg, Z, dd, hh int32
	var de, ar, df, hi, hj, hk, dg, dh, di, dj, hl, hm, A, hn, ho, hp int32
	var hq, dk, dl, dm, dn, do, bQ, hr, hs, dp, ht, aa, dq, hu, dr, as int32
	var ds, hv, hw, hx, dt, du, dv, dw, bR, hy, hz, B, dx, dy, a8, dz int32
	var at, dA, hA, hB, hC, dB, dC, au, dD, hD, hE, hF, dE, dF, dG, dH int32
	var hG, hH, P, hI, dI, hJ, dJ, hK, hL, C, dK, dL, dM, hM, hN, Q int32
	var hO, dN, hP, dO, hQ, hR, ab, dP, dQ, R, dR, dS, dT, dU, a9, bS int32
	var hS, hT, S, hU, dV, hV, dW, hW, hX, ac, dX, dY, T, dZ, d0, d1 int32
	var d2, hY, hZ, U, d3, h0, d4, h1, d5, h2, h3, ad, d6, d7, V, d8 int32
	var d9, ea, eb, h4, h5, W, h6, ec, h7, ed, h8, h9, ae, ee, ef, av int32
	var eg, eh, ei, ej, ek, el, ia, ib, ic, em, en, bT, id, ie, ig, ih int32
	var bU, ii, ij, ik, f, aB, D, eo, ep, il, im, in, io, ip, iq, eq int32
	var ir, is, er, es, et, eu, E, ev, ew, ex, it, iu, iv, bV, ey, iw int32
	var ix, iy, aC, iz, iA, iB, iC, F, iD, aD, iE, iF, iG, ez, iH, iI int32
	var eA, eB, eC, eD, G, eE, eF, eG, iJ, iK, iL, bW, eH, iM, iN, iO int32
	var aE, iP, iQ, iR, iS, H, iT, aF, iU, iV, iW, eI, iX, iY, eJ, eK int32
	var eL, eM, eN, iZ, i0, af, i1, eO, eP, i2, i3, i4, eQ, eR, eS, eT int32
	var bX, i5, i6, i7, b, aG, x, eU, eV, i8, i9, ja, bY, eW, jb, jc int32
	var jd, aH, je, jf, jg, jh, I, ji, aI, jj, jk, jl, eX, jm, jn, eY int32
	var eZ, e0, e1, aJ, y, e2, e3, jo, jp, jq, bZ, e4, jr, js, jt, aK int32
	var ju, jv, jw, jx, J, jy, aL, jz, jA, jB, e5, jC, jD, e6, e7, e8 int32
	var e9, aM, z, fa, fb, jE, jF, jG, b0, fc, jH, jI, jJ, aN, jK, jL int32
	var jM, jN, K, jO, aO, jP, jQ, jR, fd, jS, jT, fe, ff, fg, fh, aP int32
	var L, b1, fi, jU, jV, jW, aQ, jX, jY, jZ, j0, ag, j1, aR, fj, j2 int32
	var j3, ah, fk, fl, j4, j5, j6, fm, j7, j8, fn, fo, fp, fq, ba, N int32
	var b2, fr, j9, ka, kb, aS, kc, kd, ke, kf, O, kg, aT, kh, ki, kj int32
	var fs, kk, kl, ft, fu, fv, fw, fx, fy, km, kn, ai, ko, fz, fA, kp int32
	var kq, kr, fB, fC, fD, fE, aw, fF, fG, ks, kt, ku, fH, fI, b3, b4 int32
	var k, l, n, o, fJ, fK, fL, bb, bc, bd, fM, r, s, fN, g, h int32
	var i, j, fO, be, bf, bg, t, u, v, w, fP, bh, bi, bj, aU, bk int32
	var bl, fQ, fR, bm, bn, bo, bp, bq, fS, fT, aV, aW, aX, aY, br, bs int32
	var bt, bu, fU, fV, aj, ak, al, fW, fX, fY, fZ, f0, b5, b6, f1, f2 int32
	var kv, kw, kx, b7, b8, f3, f4, f5, f6, c, d, ky, f7, kz, kA, b9 int32
	var f8, bv, kB, f9, ga, kC, kD, kE, kF, kG, kH, gb, ca int32
	var kI int64
	_, _, _, _, _, _, _, _, _, _ = gl, iD, iT, i1, ji, jy, jO, j1, kg, ko
	gc = m.G0
	e = gc - 256
	m.G0 = e
	gd = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[0])))
	if cb == 0 {
		goto aw
	}
	if cb != l0 {
		goto ax
	}
	ca = 0
z:
	m.G0 = e + 256
	return ca
aw:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cc {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cc + 1
ay:
	cd = m.G1
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[0]))) = l0
	aZ = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[1]))) = aZ
	bw = 0
	if aZ != 0 {
		goto az
	}
	c = bw
	d = 1
a:
	ky = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[0])))
	if f7 == 0 {
		goto aA
	}
	kz = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[1])))
	if c^1|base.B2i32(kA == 0) != 0 {
		bv = f7
		goto aB
	}
	b9 = m.G1
	Fn4586(m, b9+13553, d, b9+1052)
	a = m.M
	f8 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[0])))
	if f8 == 0 {
		goto g
	}
	bv = f8
aB:
	kB = m.G1
	*(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[0]))) = 0
	f9 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < f9 {
		goto g
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ga
	if ga != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
g:
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[0])))
	if kH != 0 {
		goto aC
	}
	gb = -1
aD:
	ca = gb
	goto z
ax:
	ge = m.G1
	gf = m.G6
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	m.Env.PyErr_SetString(m, gg, ge+100413)
	a = m.M
	ca = -1
	goto z
az:
	ce = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ce {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ce + 1
aE:
	cf = m.G1
	cg = m.Env.PyImport_AddModuleRef(m, cf+14628)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[2]))) = cg
	if cg == 0 {
		c = bw
		d = 1
		goto a
	}
	ch = m.G1
	ci = m.Env.PyImport_AddModuleRef(m, ch+50455)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[3]))) = ci
	if ci == 0 {
		c = bw
		d = 1
		goto a
	}
	cj = 0
	bx = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[0])))
	gi = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[2])))
	gj = m.Env.PyObject_SetAttrString(m, gh, bx+79008, gi)
	a = m.M
	if !(cj <= gj) {
		c = cj
		d = 1
		goto a
	}
	gk = m.G7
	by = *(*int32)(unsafe.Add(a, uint32(gk)))
	if by&-65536 == 51314688 {
		goto aF
	}
	ck = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(by) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(by)>>(uint(ck)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	bz = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bz + 13558
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bz + 43003
	cl = e + 48
	gl = m.Env.PyOS_snprintf(m, cl, int32(200), bz+57353, e+ck)
	a = m.M
	cm = 1
	bA = 0
	gm = m.Env.PyErr_WarnEx(m, bA, cl, cm)
	a = m.M
	if gm < bA {
		c = bA
		d = cm
		goto a
	}
aF:
	cn = 0
	gn = m.G1
	co = m.Env.PyTuple_New(m, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[4]))) = co
	if co == 0 {
		c = cn
		d = 1
		goto a
	}
	cp = 0
	cq = m.G1
	cr = m.Env.PyBytes_FromStringAndSize(m, cq+104795, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[5]))) = cr
	if cr == 0 {
		c = cp
		d = 1
		goto a
	}
	cs = 0
	ct = m.G1
	cu = m.Env.PyUnicode_FromStringAndSize(m, ct+104795, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[6]))) = cu
	if cu == 0 {
		c = cs
		d = 1
		goto a
	}
	bB = 0
	p = m.Env.PyBytes_FromStringAndSize(m, bB, int32(1322))
	a = m.M
	if p == bB {
		c = bB
		d = 1
		goto a
	}
	ax = p + 16
	cv = 0
	cw = cv
	bC = cv
aG:
	gp = m.G1
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(gp+335776+bC))))
	am = cw
	a0 = gq | 65280
	X = bC + 1
aH:
	if a0&1 == 0 {
		goto aI
	}
	gr = m.G1
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(gr+335776+X))))
	*(*uint8)(unsafe.Add(a, uint32(ax+am))) = uint8(gs)
	cx = 1
	a2 = am + cx
	a3 = X + cx
aJ:
	if 1322 <= uint32(a2) {
		goto aK
	}
	if a0&512 == 0 {
		cw = a2
		bC = a3
		goto aG
	}
	am = a2
	a0 = int32(uint32(a0) >> 1)
	X = a3
	goto aH
aK:
	if a3 != 749 {
		goto aL
	}
	bH = 0
	a4 = bH
	bI = bH
	bJ = bH
aM:
	gw = m.G1
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(gw+335504+a4))))
	cC = 0
	a5 = m.Env.PyUnicode_DecodeUTF8(m, ax+bI, cB, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = a5
	if a5 == cC {
		a6 = a5
		goto A
	}
	if uint32(bJ) < 9 {
		a6 = a5
		goto A
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	gx = *(*int32)(unsafe.Add(a, uint32(e)+48))
	a6 = gx
A:
	if a6 != 0 {
		goto aN
	}
	cD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cD {
		goto n
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cE
	if cE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	c = 0
	d = 1
	goto a
aI:
	cy = X + 2
	gt = m.G1
	cz = gt + 335776 + X
	cA = int32(*(*int8)(unsafe.Add(a, uint32(cz))))
	bD = cA & 255
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(cz+1))))
	if cA <= -1 {
		goto aO
	}
	bE = cy
	a1 = ay
	bF = bD
B:
	bG = a1 + 3
	if bG == 0 {
		goto aP
	}
	base.MemoryCopy(m, ax+am, ax+(am-(bF+a1))+-3, bG)
aP:
	a2 = bG + am
	a3 = bE
	goto aJ
aO:
	if !(base.I32_extend8_s(ay) < 0) {
		bE = cy
		a1 = ay & 31
		bF = ay<<2&384 + bD
		goto B
	}
	gu = m.G1
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(gu+335776+X+2))))
	bE = X + 3
	a1 = gv
	bF = ay<<7&16256 + bD
	goto B
C:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = f5
	d = f6
	goto a
aL:
	kv = m.G1
	kw = m.G6
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	m.Env.PyErr_SetString(m, kx, kv+56996)
	a = m.M
	b7 = 1
	b8 = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f3 {
		c = b8
		d = b7
		goto a
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f4
	if f4 != 0 {
		c = b8
		d = b7
		goto a
	}
	f5 = b8
	f6 = b7
	goto C
aQ:
	gz = m.G1
	Y = ax + cF
	cH = m.Env.PyBytes_FromStringAndSize(m, Y, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[7]))) = cH
	if cH == 0 {
		goto h
	}
	gA = m.G1
	cI = m.Env.PyBytes_FromStringAndSize(m, Y+10, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[8]))) = cI
	if cI == 0 {
		goto h
	}
	gB = m.G1
	cJ = m.Env.PyBytes_FromStringAndSize(m, Y+24, int32(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[9]))) = cJ
	if cJ == 0 {
		goto h
	}
	gC = m.G1
	cK = m.Env.PyBytes_FromStringAndSize(m, Y+39, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[10]))) = cK
	if cK == 0 {
		goto h
	}
	gD = m.G1
	cL = m.Env.PyBytes_FromStringAndSize(m, Y+49, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[11]))) = cL
	if cL == 0 {
		goto h
	}
	gE = m.G1
	cM = m.Env.PyBytes_FromStringAndSize(m, Y+63, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[12]))) = cM
	if cM == 0 {
		goto h
	}
	gF = m.G1
	cN = m.Env.PyBytes_FromStringAndSize(m, Y+79, int32(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[13]))) = cN
	if cN == 0 {
		goto h
	}
	cO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cO {
		goto D
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cP
	if cP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	bK = 116
aR:
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG+828644+bK)))
	gI = m.Env.PyObject_Hash(m, gH)
	a = m.M
	if gI == -1 {
		goto n
	}
	cQ = bK + 4
	if cQ != 416 {
		bK = cQ
		goto aR
	}
	gJ = m.G8
	*(*int32)(unsafe.Add(a, uint32(e))) = gJ
	cR = 1
	az = m.Env.PyTuple_Pack(m, cR, e)
	a = m.M
	if az == 0 {
		goto aS
	}
	cS = m.G1
	cT = Fn4573(m, 0, cS+706656, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[14]))) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cU {
		cW = cT
		goto aT
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cV
	if cV != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aU:
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[14])))
	cW = gL
aT:
	if cW != 0 {
		goto E
	}
aS:
	gM = m.Env.PyErr_Occurred(m)
	a = m.M
	if gM == 0 {
		goto E
	}
	c = cR
	d = 1
	goto a
aN:
	gy = m.G1
	*(*int32)(unsafe.Add(a, uint32(gy+828644+a4+116))) = a6
	cF = bI + cB
	cG = bJ + 1
	if cG != 68 {
		a4 = a4 + 4
		bI = cF
		bJ = cG
		goto aM
	}
	goto aQ
h:
	b5 = 1
	b6 = 0
	f1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f1 {
		c = b6
		d = b5
		goto a
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f2
	if f2 == 0 {
		f5 = b6
		f6 = b5
		goto C
	}
	c = b6
	d = b5
	goto a
E:
	gN = m.Env.PyErr_Occurred(m)
	a = m.M
	if gN != 0 {
		goto f
	}
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[15])))
	if gP == 0 {
		goto aV
	}
	bL = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[0])))
	gR = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[16])))
	gS = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[17])))
	gT = m.Env.PyObject_SetAttr(m, gQ, gR, gS)
	a = m.M
	if gT < 0 {
		goto f
	}
aV:
	bM = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bM == 0 {
		goto f
	}
	gU = m.G1
	gV = m.Env.PyDict_GetItemString(m, bM, gU+13558)
	a = m.M
	if gV != 0 {
		goto aW
	}
	cX = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[0])))
	gX = m.Env.PyDict_SetItemString(m, bM, cX+13558, gW)
	a = m.M
	if gX < 0 {
		goto f
	}
aW:
	gY = Fn4574(m)
	a = m.M
	if gY < 0 {
		goto f
	}
	gZ = Fn4575(m)
	a = m.M
	if gZ < 0 {
		goto f
	}
	g0 = Fn4576(m)
	a = m.M
	if g0 < 0 {
		goto f
	}
	g1 = Fn4577(m)
	a = m.M
	if g1 < 0 {
		goto f
	}
	a7 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = g4
	bN = 0
	aA = 1
	g5 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[21])))
	q = Fn4578(m, g5, e+48, 3, bN, bN)
	a = m.M
	if q != 0 {
		goto aX
	}
	c = aA
	d = 5
	goto a
f:
	f0 = 1
	c = f0
	d = f0
	goto a
aX:
	bO = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[20])))
	cZ = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[19])))
	an = 5
	c0 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[18])))
	ao = Fn4579(m, q, c0)
	a = m.M
	if ao == 0 {
		be = an
		bf = bN
		bg = q
		goto i
	}
	c1 = 0
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[1])))
	g8 = m.Env.PyDict_SetItem(m, g7, c0, ao)
	a = m.M
	if g8 < c1 {
		g = ao
		h = an
		i = c1
		j = q
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c2 {
		goto F
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c3
	if c3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
F:
	ap = Fn4579(m, q, cZ)
	a = m.M
	if ap == 0 {
		r = an
		s = q
		goto d
	}
	c4 = 0
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[1])))
	hb = m.Env.PyDict_SetItem(m, ha, cZ, ap)
	a = m.M
	if hb < c4 {
		g = ap
		h = an
		i = c4
		j = q
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c5 {
		goto G
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c6
	if c6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
G:
	aq = Fn4579(m, q, cY)
	a = m.M
	if aq == 0 {
		r = an
		s = q
		goto d
	}
	c7 = 0
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[1])))
	he = m.Env.PyDict_SetItem(m, hd, cY, aq)
	a = m.M
	if he < c7 {
		g = aq
		h = an
		i = c7
		j = q
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c8 {
		goto H
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c9
	if c9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
H:
	da = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < da {
		goto I
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = db
	if db != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
I:
	dc = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = hf
	bP = 0
	hg = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[23])))
	Z = Fn4578(m, hg, e+48, 1, bP, bP)
	a = m.M
	if Z != 0 {
		goto aY
	}
	c = 1
	d = 7
	goto a
j:
	if al == 0 {
		goto o
	}
	fW = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fW {
		goto o
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fX
	if fX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
o:
	if ak == 0 {
		c = aA
		d = aj
		goto a
	}
	fY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fY {
		c = aA
		d = aj
		goto a
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fZ
	if fZ != 0 {
		c = aA
		d = aj
		goto a
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	c = aA
	d = aj
	goto a
J:
	fU = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fU {
		aj = br
		ak = bs
		al = bu
		goto j
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fV
	if fV != 0 {
		aj = br
		ak = bs
		al = bu
		goto j
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	aj = br
	ak = bs
	al = bu
	goto j
k:
	if aX == 0 {
		aj = aV
		ak = aW
		al = aY
		goto j
	}
	br = aV
	bs = aW
	bt = aX
	bu = aY
	goto J
K:
	fS = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fS {
		aV = bn
		aW = bo
		aX = bp
		aY = bq
		goto k
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fT
	if fT != 0 {
		aV = bn
		aW = bo
		aX = bp
		aY = bq
		goto k
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	aV = bn
	aW = bo
	aX = bp
	aY = bq
	goto k
p:
	fQ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fQ {
		goto L
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fR
	if fR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
L:
	if bh == 0 {
		aV = bi
		aW = bj
		aX = bk
		aY = bl
		goto k
	}
	bm = bh
	bn = bi
	bo = bj
	bp = bk
	bq = bl
	goto K
e:
	fP = 0
	bh = fP
	bi = t
	bj = u
	aU = v
	bk = fP
	bl = w
	goto p
i:
	t = be
	u = bf
	v = bg
	w = 0
	goto e
b:
	fO = 0
	bh = g
	bi = h
	bj = i
	aU = j
	bk = fO
	bl = fO
	goto p
d:
	fN = 0
	t = r
	u = fN
	v = s
	w = fN
	goto e
aY:
	dd = 7
	hh = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[22])))
	ar = Fn4579(m, Z, de)
	a = m.M
	if ar == 0 {
		be = dd
		bf = bP
		bg = Z
		goto i
	}
	df = 0
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[1])))
	hk = m.Env.PyDict_SetItem(m, hj, de, ar)
	a = m.M
	if hk < df {
		g = ar
		h = dd
		i = df
		j = Z
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dg {
		goto M
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dh
	if dh != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
M:
	di = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < di {
		goto N
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dj
	if dj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
N:
	hl = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[18])))
	A = Fn4580(m, hm)
	a = m.M
	if A == 0 {
		c = 1
		d = 9
		goto a
	}
	hn = m.G12
	if A == hn {
		goto O
	}
	ho = m.G11
	if A == ho {
		goto O
	}
	hp = m.G5
	if A != hp {
		goto aZ
	}
O:
	hq = m.G12
	dm = base.B2i32(A == hq)
a0:
	dn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dn {
		goto P
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = do
	if do != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
P:
	if dm == 0 {
		goto l
	}
	bQ = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[25])))
	dp = 1
	ht = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[26])))
	aa = Fn4578(m, hs, e+48, dp, ht, dp)
	a = m.M
	if aa != 0 {
		goto a1
	}
	c = 1
	d = 10
	goto a
aZ:
	dk = 0
	dl = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if dk <= dl {
		dm = dl
		goto a0
	}
	t = 9
	u = dk
	v = A
	w = 0
	goto e
m:
	fM = 0
	bm = bb
	bn = bc
	bo = fM
	bp = bd
	bq = fM
	goto K
Q:
	bb = fK
	bc = fL
	bd = 0
	goto m
c:
	fJ = 0
	bh = fJ
	bi = k
	bj = l
	aU = n
	bk = o
	bl = fJ
	goto p
l:
	bT = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[1])))
	ie = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[27])))
	ig = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[28])))
	ih = m.Env.PyDict_SetItem(m, id, ie, ig)
	a = m.M
	if 0 <= ih {
		goto a2
	}
	c = 1
	d = 22
	goto a
a1:
	dq = 10
	hu = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[24])))
	as = Fn4579(m, aa, dr)
	a = m.M
	if as == 0 {
		r = dq
		s = aa
		goto d
	}
	ds = 0
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[1])))
	hx = m.Env.PyDict_SetItem(m, hw, dr, as)
	a = m.M
	if hx < ds {
		g = as
		h = dq
		i = ds
		j = aa
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dt {
		goto R
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = du
	if du != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
R:
	dv = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dv {
		goto S
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dw
	if dw != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
S:
	bR = m.G1
	kI = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = kI
	hy = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[30])))
	hz = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[31])))
	B = Fn4578(m, hy, e+48, 2, hz, 1)
	a = m.M
	if B == 0 {
		c = 1
		d = 11
		goto a
	}
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[32])))
	a8 = 11
	dz = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[29])))
	at = Fn4579(m, B, dz)
	a = m.M
	if at == 0 {
		r = a8
		s = B
		goto d
	}
	dA = 0
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[1])))
	hC = m.Env.PyDict_SetItem(m, hB, dz, at)
	a = m.M
	if hC < dA {
		g = at
		h = a8
		i = dA
		j = B
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dB {
		goto T
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dC
	if dC != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
T:
	au = Fn4579(m, B, dy)
	a = m.M
	if au == 0 {
		r = a8
		s = B
		goto d
	}
	dD = 0
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[1])))
	hF = m.Env.PyDict_SetItem(m, hE, dy, au)
	a = m.M
	if hF < dD {
		g = au
		h = a8
		i = dD
		j = B
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dE {
		goto U
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dF
	if dF != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
U:
	dG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dG {
		goto V
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dH
	if dH != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[22])))
	P = Fn4580(m, hH)
	a = m.M
	if P == 0 {
		c = 1
		d = 14
		goto a
	}
	hI = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[33])))
	hJ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(hJ)+72))
	if dJ == 0 {
		goto a3
	}
	hK = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, P, dI)
	a = m.M
	C = hK
a4:
	if C != 0 {
		goto a5
	}
	dK = 0
	t = 14
	u = dK
	v = P
	w = dK
	goto e
a3:
	hL = m.Env.PyObject_GetAttr(m, P, dI)
	a = m.M
	C = hL
	goto a4
a5:
	dL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dL {
		goto W
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dM
	if dM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
W:
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[22])))
	Q = Fn4580(m, hN)
	a = m.M
	if Q == 0 {
		fK = C
		fL = 15
		goto Q
	}
	hO = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[34])))
	hP = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(hP)+72))
	if dO == 0 {
		goto a6
	}
	hQ = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, Q, dN)
	a = m.M
	ab = hQ
a7:
	if ab != 0 {
		goto a8
	}
	g = C
	h = 15
	i = 0
	j = Q
	goto b
a6:
	hR = m.Env.PyObject_GetAttr(m, Q, dN)
	a = m.M
	ab = hR
	goto a7
a8:
	dP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dP {
		goto X
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dQ
	if dQ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
X:
	R = Fn4581(m, C, ab)
	a = m.M
	if R == 0 {
		bb = C
		bc = 15
		bd = ab
		goto m
	}
	dR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dR {
		goto Y
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dS
	if dS != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Y:
	dT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dT {
		goto Z
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dU
	if dU != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Z:
	a9 = 0
	bS = 16
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[22])))
	S = Fn4580(m, hT)
	a = m.M
	if S == a9 {
		be = bS
		bf = a9
		bg = R
		goto i
	}
	hU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[35])))
	hV = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(hV)+72))
	if dW == 0 {
		goto a9
	}
	hW = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, S, dV)
	a = m.M
	ac = hW
ba:
	if ac == 0 {
		k = bS
		l = a9
		n = R
		o = S
		goto c
	}
	dX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dX {
		goto aa
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dY
	if dY != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aa:
	T = Fn4581(m, R, ac)
	a = m.M
	if T == 0 {
		g = ac
		h = bS
		i = a9
		j = R
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dZ {
		goto ab
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d0
	if d0 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ab:
	d1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < d1 {
		goto ac
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = d2
	if d2 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ac:
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[22])))
	U = Fn4580(m, hZ)
	a = m.M
	if U != 0 {
		goto bb
	}
	d3 = 0
	br = 17
	bs = d3
	bt = T
	bu = d3
	goto J
a9:
	hX = m.Env.PyObject_GetAttr(m, S, dV)
	a = m.M
	ac = hX
	goto ba
bb:
	h0 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[36])))
	h1 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(h1)+72))
	if d5 == 0 {
		goto bc
	}
	h2 = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, U, d4)
	a = m.M
	ad = h2
bd:
	if ad != 0 {
		goto be
	}
	bb = U
	bc = 17
	bd = T
	goto m
bc:
	h3 = m.Env.PyObject_GetAttr(m, U, d4)
	a = m.M
	ad = h3
	goto bd
be:
	d6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d6 {
		goto ad
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d7
	if d7 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ad:
	V = Fn4581(m, T, ad)
	a = m.M
	if V == 0 {
		k = 17
		l = 0
		n = ad
		o = T
		goto c
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d8 {
		goto ae
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d9
	if d9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ae:
	ea = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ea {
		goto af
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eb
	if eb != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
af:
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[22])))
	W = Fn4580(m, h5)
	a = m.M
	if W == 0 {
		fK = V
		fL = 18
		goto Q
	}
	h6 = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[37])))
	h7 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(h7)+72))
	if ed == 0 {
		goto bf
	}
	h8 = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, W, ec)
	a = m.M
	ae = h8
bg:
	if ae != 0 {
		goto bh
	}
	g = V
	h = 18
	i = 0
	j = W
	goto b
bf:
	h9 = m.Env.PyObject_GetAttr(m, W, ec)
	a = m.M
	ae = h9
	goto bg
bh:
	ee = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ee {
		goto ag
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ef
	if ef != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ag:
	av = Fn4581(m, V, ae)
	a = m.M
	if av == 0 {
		bb = V
		bc = 18
		bd = ae
		goto m
	}
	eg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eg {
		goto ah
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eh
	if eh != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ah:
	ei = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ei {
		goto ai
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ej
	if ej != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ai:
	ek = 0
	el = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[1])))
	ib = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[38])))
	ic = m.Env.PyDict_SetItem(m, ia, ib, av)
	a = m.M
	if !(ek <= ic) {
		t = 13
		u = ek
		v = av
		w = 0
		goto e
	}
	em = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < em {
		goto l
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = en
	if en != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto l
a2:
	bU = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[39])))
	ij = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[40])))
	ik = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[41])))
	f = Fn4582(m, ii, ij, ik)
	a = m.M
	if f == 0 {
		c = 1
		d = 25
		goto a
	}
	aB = 25
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		r = aB
		s = f
		goto d
	}
	eo = 0
	ep = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[42])))
	im = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[29])))
	in = m.Env.PyDict_SetItem(m, D, il, im)
	a = m.M
	if in < eo {
		k = aB
		l = eo
		n = f
		o = D
		goto c
	}
	io = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ip = m.G10
	iq = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[43])))
	if io != ip {
		goto bi
	}
	ir = m.Env.PyDict_SetItem(m, f, eq, D)
	a = m.M
	er = ir
bj:
	es = 0
	if er < es {
		k = aB
		l = es
		n = f
		o = D
		goto c
	}
	et = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < et {
		goto aj
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eu
	if eu != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aj:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E != 0 {
		goto bk
	}
	ev = 0
	t = 34
	u = ev
	v = f
	w = ev
	goto e
bi:
	is = m.Env.PyObject_SetItem(m, f, eq, D)
	a = m.M
	er = is
	goto bj
bk:
	ew = 0
	ex = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[22])))
	iu = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[38])))
	iv = m.Env.PyDict_SetItem(m, E, it, iu)
	a = m.M
	if iv < ew {
		b4 = ew
		goto q
	}
	bV = 0
	ey = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[44])))
	ix = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[32])))
	iy = m.Env.PyDict_SetItem(m, E, iw, ix)
	a = m.M
	if iy < bV {
		b4 = bV
		goto q
	}
	aC = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[45])))
	iA = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[40])))
	iB = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[1])))
	iC = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[46])))
	F = Fn4583(m, aC+706544, iz, iA, iB, iC)
	a = m.M
	if F == 0 {
		b4 = bV
		goto q
	}
	iD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+76)) = E
	aD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aD {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aD + 1
	if aD == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	iE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iF = m.G10
	iG = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[47])))
	if iE != iF {
		goto bl
	}
	iH = m.Env.PyDict_SetItem(m, f, ez, F)
	a = m.M
	eA = iH
bm:
	eB = 0
	if eB <= eA {
		goto bn
	}
	g = F
	h = 34
	i = eB
	j = f
	goto b
q:
	k = 34
	l = b4
	n = f
	o = E
	goto c
bl:
	iI = m.Env.PyObject_SetItem(m, f, ez, F)
	a = m.M
	eA = iI
	goto bm
bn:
	eC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eC {
		goto ak
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eD
	if eD != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ak:
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		eE = 0
		t = 50
		u = eE
		v = f
		w = eE
		goto e
	}
	eF = 0
	eG = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[48])))
	iK = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[32])))
	iL = m.Env.PyDict_SetItem(m, G, iJ, iK)
	a = m.M
	if iL < eF {
		b3 = eF
		goto s
	}
	bW = 0
	eH = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[44])))
	iN = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[32])))
	iO = m.Env.PyDict_SetItem(m, G, iM, iN)
	a = m.M
	if iO < bW {
		b3 = bW
		goto s
	}
	aE = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[49])))
	iQ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[40])))
	iR = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[1])))
	iS = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[50])))
	H = Fn4583(m, aE+706560, iP, iQ, iR, iS)
	a = m.M
	if H == 0 {
		b3 = bW
		goto s
	}
	iT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+76)) = G
	aF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aF {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aF + 1
	if aF == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	iU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iV = m.G10
	iW = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[51])))
	if iU != iV {
		goto bo
	}
	iX = m.Env.PyDict_SetItem(m, f, eI, H)
	a = m.M
	eJ = iX
bp:
	eK = 0
	if eK <= eJ {
		goto bq
	}
	k = 50
	l = eK
	n = f
	o = H
	goto c
s:
	g = G
	h = 50
	i = b3
	j = f
	goto b
bo:
	iY = m.Env.PyObject_SetItem(m, f, eI, H)
	a = m.M
	eJ = iY
	goto bp
bq:
	eL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eL {
		goto al
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eM
	if eM != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
al:
	eN = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[39])))
	i0 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[4])))
	af = Fn4584(m, iZ, i0, f)
	a = m.M
	if af == 0 {
		r = aB
		s = f
		goto d
	}
	i1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	eO = 0
	eP = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[1])))
	i3 = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[39])))
	i4 = m.Env.PyDict_SetItem(m, i2, i3, af)
	a = m.M
	if i4 < eO {
		k = aB
		l = eO
		n = f
		o = af
		goto c
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eQ {
		goto am
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eR
	if eR != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
am:
	eS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eS {
		goto an
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eT
	if eT != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
an:
	bX = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[52])))
	i6 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[40])))
	i7 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[53])))
	b = Fn4582(m, i5, i6, i7)
	a = m.M
	if b == 0 {
		c = 1
		d = 67
		goto a
	}
	aG = 70
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		r = aG
		s = b
		goto d
	}
	eU = 0
	eV = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[54])))
	i9 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[19])))
	ja = m.Env.PyDict_SetItem(m, x, i8, i9)
	a = m.M
	if ja < eU {
		k = aG
		l = eU
		n = b
		o = x
		goto c
	}
	bY = 0
	eW = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[44])))
	jc = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[55])))
	jd = m.Env.PyDict_SetItem(m, x, jb, jc)
	a = m.M
	if jd < bY {
		k = aG
		l = bY
		n = b
		o = x
		goto c
	}
	aH = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[56])))
	jf = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[40])))
	jg = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[1])))
	jh = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[57])))
	I = Fn4583(m, aH+706576, je, jf, jg, jh)
	a = m.M
	if I == 0 {
		k = aG
		l = bY
		n = b
		o = x
		goto c
	}
	ji = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+76)) = x
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aI + 1
	if aI == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	jj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jk = m.G10
	jl = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[47])))
	if jj != jk {
		goto br
	}
	jm = m.Env.PyDict_SetItem(m, b, eX, I)
	a = m.M
	eY = jm
bs:
	eZ = 0
	if eY < eZ {
		g = I
		h = aG
		i = eZ
		j = b
		goto b
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e0 {
		goto ao
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e1
	if e1 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ao:
	aJ = 85
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		r = aJ
		s = b
		goto d
	}
	e2 = 0
	e3 = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[54])))
	jp = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[19])))
	jq = m.Env.PyDict_SetItem(m, y, jo, jp)
	a = m.M
	if jq < e2 {
		g = y
		h = aJ
		i = e2
		j = b
		goto b
	}
	bZ = 0
	e4 = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[44])))
	js = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[55])))
	jt = m.Env.PyDict_SetItem(m, y, jr, js)
	a = m.M
	if jt < bZ {
		g = y
		h = aJ
		i = bZ
		j = b
		goto b
	}
	aK = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[58])))
	jv = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[40])))
	jw = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[1])))
	jx = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[59])))
	J = Fn4583(m, aK+706592, ju, jv, jw, jx)
	a = m.M
	if J == 0 {
		g = y
		h = aJ
		i = bZ
		j = b
		goto b
	}
	jy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+76)) = y
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aL + 1
	if aL == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	jz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jA = m.G10
	jB = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[60])))
	if jz != jA {
		goto bt
	}
	jC = m.Env.PyDict_SetItem(m, b, e5, J)
	a = m.M
	e6 = jC
bu:
	e7 = 0
	if e6 < e7 {
		k = aJ
		l = e7
		n = b
		o = J
		goto c
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e8 {
		goto ap
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e9
	if e9 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ap:
	aM = 100
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		r = aM
		s = b
		goto d
	}
	fa = 0
	fb = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[61])))
	jF = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[55])))
	jG = m.Env.PyDict_SetItem(m, z, jE, jF)
	a = m.M
	if jG < fa {
		k = aM
		l = fa
		n = b
		o = z
		goto c
	}
	b0 = 0
	fc = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[44])))
	jI = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[55])))
	jJ = m.Env.PyDict_SetItem(m, z, jH, jI)
	a = m.M
	if jJ < b0 {
		k = aM
		l = b0
		n = b
		o = z
		goto c
	}
	aN = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[62])))
	jL = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[40])))
	jM = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[1])))
	jN = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[63])))
	K = Fn4583(m, aN+706608, jK, jL, jM, jN)
	a = m.M
	if K == 0 {
		k = aM
		l = b0
		n = b
		o = z
		goto c
	}
	jO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+76)) = z
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aO + 1
	if aO == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	jP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jQ = m.G10
	jR = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[51])))
	if jP != jQ {
		goto bv
	}
	jS = m.Env.PyDict_SetItem(m, b, fd, K)
	a = m.M
	fe = jS
bw:
	ff = 0
	if fe < ff {
		g = K
		h = aM
		i = ff
		j = b
		goto b
	}
	fg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fg {
		goto aq
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fh
	if fh != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aq:
	aP = 116
	L = m.Env.PyDict_New(m)
	a = m.M
	if L == 0 {
		r = aP
		s = b
		goto d
	}
	b1 = 0
	fi = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[44])))
	jV = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[64])))
	jW = m.Env.PyDict_SetItem(m, L, jU, jV)
	a = m.M
	if jW < b1 {
		t = aP
		u = b1
		v = b
		w = L
		goto e
	}
	aQ = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[65])))
	jY = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[40])))
	jZ = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[1])))
	j0 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[66])))
	ag = Fn4583(m, aQ+706624, jX, jY, jZ, j0)
	a = m.M
	if ag == 0 {
		t = aP
		u = b1
		v = b
		w = L
		goto e
	}
	j1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = L
	aR = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aR {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aR + 1
	if aR == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aR
	if aR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = fj
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = ag
	ah = Fn4585(m, j3, e+52, -2147483647)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fk {
		goto ar
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fl
	if fl != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ar:
	if ah == 0 {
		be = aP
		bf = fj
		bg = b
		goto i
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j5 = m.G10
	j6 = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[68])))
	if j4 != j5 {
		goto bx
	}
	j7 = m.Env.PyDict_SetItem(m, b, fm, ah)
	a = m.M
	fn = j7
by:
	fo = 0
	if fn < fo {
		g = ah
		h = aP
		i = fo
		j = b
		goto b
	}
	fp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fp {
		goto as
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fq
	if fq != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
as:
	ba = 121
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		r = ba
		s = b
		goto d
	}
	b2 = 0
	fr = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[44])))
	ka = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[24])))
	kb = m.Env.PyDict_SetItem(m, N, j9, ka)
	a = m.M
	if kb < b2 {
		g = N
		h = ba
		i = b2
		j = b
		goto b
	}
	aS = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[69])))
	kd = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[40])))
	ke = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[1])))
	kf = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[70])))
	O = Fn4583(m, aS+706640, kc, kd, ke, kf)
	a = m.M
	if O == 0 {
		g = N
		h = ba
		i = b2
		j = b
		goto b
	}
	kg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+76)) = N
	aT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aT {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aT + 1
	if aT == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aT
	if aT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
y:
	kh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ki = m.G10
	kj = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[71])))
	if kh != ki {
		goto bz
	}
	kk = m.Env.PyDict_SetItem(m, b, fs, O)
	a = m.M
	ft = kk
bA:
	fu = 0
	if fu <= ft {
		goto bB
	}
	t = ba
	u = O
	v = b
	w = fu
	goto e
br:
	jn = m.Env.PyObject_SetItem(m, b, eX, I)
	a = m.M
	eY = jn
	goto bs
bt:
	jD = m.Env.PyObject_SetItem(m, b, e5, J)
	a = m.M
	e6 = jD
	goto bu
bv:
	jT = m.Env.PyObject_SetItem(m, b, fd, K)
	a = m.M
	fe = jT
	goto bw
bx:
	j8 = m.Env.PyObject_SetItem(m, b, fm, ah)
	a = m.M
	fn = j8
	goto by
bz:
	kl = m.Env.PyObject_SetItem(m, b, fs, O)
	a = m.M
	ft = kl
	goto bA
bB:
	fv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fv {
		goto at
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fw
	if fw != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
at:
	fx = 67
	fy = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[52])))
	kn = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[4])))
	ai = Fn4584(m, km, kn, b)
	a = m.M
	if ai == 0 {
		r = fx
		s = b
		goto d
	}
	ko = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	fz = 0
	fA = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[1])))
	kq = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[52])))
	kr = m.Env.PyDict_SetItem(m, kp, kq, ai)
	a = m.M
	if kr < fz {
		t = fx
		u = ai
		v = b
		w = fz
		goto e
	}
	fB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fB {
		goto au
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fC
	if fC != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
au:
	fD = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fD {
		goto av
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fE
	if fE != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
av:
	aw = m.Env.PyDict_New(m)
	a = m.M
	if aw == 0 {
		goto f
	}
	fF = 0
	fG = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[1])))
	kt = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[72])))
	ku = m.Env.PyDict_SetItem(m, ks, kt, aw)
	a = m.M
	if !(fF <= ku) {
		t = 1
		u = fF
		v = aw
		w = 0
		goto e
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fH {
		goto g
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fI
	if fI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto g
aA:
	kC = m.Env.PyErr_Occurred(m)
	a = m.M
	if kC != 0 {
		goto g
	}
	kD = m.G1
	kE = m.G3
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	m.Env.PyErr_SetString(m, kF, kD+13553)
	a = m.M
	goto g
aC:
	gb = 0
	goto aD
}
func Fn8778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var dT, Ui, b, u1, hV, u2, Uj, u3, u4, fx, Uk, Ul, u5, u6, u7, u8 int32
	var u9, va, e, vb, c, l9, ma, mb, ao, vc, vd, Um, mc, Un, fy, ve int32
	var vf, Uo, Up, Uq, vg, md, vh, ap, bE, bL, aq, vi, b4, vj, at, vk int32
	var b5, au, hW, f, ax, ab, ay, Ur, vl, Us, vm, Ut, Uu, cn, Uv, vn int32
	var Uw, vo, Ux, Uy, vp, vq, Uz, UA, UB, UC, me, vr, vs, bX, vt, vu int32
	var do, mf, UD, UE, vv, hX, vw, vx, UF, az, mg, ag, vy, vz, vA, ac int32
	var aA, UG, vB, UH, hY, UI, UJ, vC, hZ, vD, vE, UK, dU, mh, UL, vF int32
	var vG, UM, UN, vH, vI, mi, UO, UP, vJ, UQ, mj, mk, vK, vL, aB, h0 int32
	var vM, UR, vN, an, ah, ai, bz, bY, ad, fz, US, UT, vO, h1, UU, ml int32
	var vP, mm, vQ, mn, vR, h2, UV, mo, vS, UW, UX, UY, h3, mp, vT, vU int32
	var vV, UZ, U0, U1, U2, vW, U3, U4, mq, mr, af, eP, vX, dV, ms, vY int32
	var U5, U6, vZ, v0, mt, U7, v1, aL, mu, mv, v2, v3, v4, bM, fA, U8 int32
	var U9, v5, h4, Va, mw, v6, mx, v7, my, v8, h5, Vb, mz, v9, Vc, Vd int32
	var Ve, mA, wa, wb, fB, wc, wd, al, we, wf, Vf, eQ, Vg, mB, wg, Vh int32
	var wh, Vi, mC, Vj, Vk, Vl, Vm, Vn, Vo, Vp, Vq, fC, Vr, wi, wj, Vs int32
	var Vt, Vu, Vv, wk, wl, Vw, wm, dp, wn, mD, wo, wp, fD, wq, Vx, Vy int32
	var wr, ws, mE, mF, Vz, wt, mG, mH, wu, wv, bN, fE, VA, VB, ww, h6 int32
	var VC, mI, wx, mJ, wy, mK, wz, h7, VD, mL, wA, VE, VF, VG, mM, wB int32
	var wC, wD, wE, wF, am, wG, wH, VH, mN, VI, wI, h8, wJ, wK, VJ, aj int32
	var aP, wL, VK, VL, VM, VN, VO, wM, wN, wO, fF, VP, VQ, VR, VS, VT int32
	var VU, wP, wQ, dW, h9, mO, wR, wS, fG, wT, wU, VV, mP, VW, ia, wV int32
	var wW, VX, VY, VZ, wX, wY, wZ, w0, mQ, V0, V1, mR, mS, w1, w2, mT int32
	var mU, mV, w3, w4, ib, ic, V2, V3, V4, V5, id, w5, w6, mW, w7, w8 int32
	var mX, w9, xa, xb, d, aR, xc, xd, mY, xe, V6, mZ, V7, ie, xf, xg int32
	var V8, V9, Wa, dX, xh, xi, xj, Wb, m0, Wc, fH, xk, xl, Wd, We, Wf int32
	var xm, co, Wg, Wh, eR, fI, xn, xo, m1, m2, xp, xq, dY, ig, ih, ii int32
	var xr, Wi, ij, xs, xt, xu, xv, xw, xx, Wj, dZ, m3, Wk, Wl, m4, m5 int32
	var xy, xz, m6, m7, m8, xA, xB, ik, il, Wm, Wn, Wo, xC, Wp, im, xD int32
	var xE, m9, xF, xG, xH, na, xI, xJ, ar, aS, xK, xL, nb, Wq, Wr, fJ int32
	var xM, aT, Ws, Wt, nc, nd, xN, xO, ne, nf, ng, xP, xQ, in, io, Wu int32
	var nh, Wv, Ww, Wx, ni, xR, xS, ae, aU, xT, Wy, xU, Wz, xV, nj, as int32
	var av, xW, aV, WA, xX, WB, bi, xY, xZ, x0, WC, x1, WD, WE, x2, x3 int32
	var ip, x4, x5, WF, fK, nk, aW, x6, x7, x8, WG, x9, WH, ya, WI, WJ int32
	var iq, cp, WK, WL, WM, yb, WN, ir, yc, yd, nl, ye, yf, nm, cq, cr int32
	var yg, yh, WO, WP, WQ, WR, yi, yj, nn, yk, yl, is, WS, WT, fL, ym int32
	var WU, WV, no, np, yn, yo, nq, nr, ns, yp, yq, it, iu, WW, nt, WX int32
	var WY, WZ, nu, yr, ys, yt, iv, yu, yv, yw, W0, W1, nv, d0, nw, nx int32
	var iw, yx, yy, W2, W3, W4, yz, yA, W5, W6, W7, W8, ny, fM, W9, Xa int32
	var Xb, Xc, nz, nA, yB, nB, yC, yD, aD, yE, yF, yG, Xd, Xe, nC, Xf int32
	var Xg, yH, Xh, yI, yJ, Xi, fN, Xj, Xk, Xl, Xm, fO, Xn, Xo, ix, Xp int32
	var Xq, Xr, yK, nD, yL, yM, bw, Xs, Xt, fP, yN, yO, Xu, yP, Xv, yQ int32
	var Xw, Xx, nE, nF, yR, yS, nG, Xy, Xz, XA, XB, yT, nH, yU, yV, fQ int32
	var XC, XD, yW, yX, XE, XF, yY, XG, XH, XI, iy, yZ, iz, iA, XJ, XK int32
	var XL, y0, XM, y1, fR, nI, XN, XO, XP, y2, d1, d2, d3, XQ, XR, bO int32
	var y3, y4, y5, y6, y7, y8, y9, eS, iB, iC, iD, za, zb, XS, iE, iF int32
	var iG, iH, zc, zd, ze, fS, XT, zf, XU, XV, iI, XW, XX, zg, zh, nJ int32
	var zi, bj, bZ, dq, dr, nK, zj, zk, zl, zm, XY, XZ, nL, nM, zn, zo int32
	var nN, nO, nP, zp, zq, iJ, iK, X0, nQ, X1, X2, X3, nR, zr, zs, fT int32
	var zt, zu, zv, zw, zx, a1, zy, X4, zz, X5, zA, X6, zB, X7, X8, nS int32
	var zC, nT, X9, Ya, nU, nV, zD, zE, nW, nX, nY, zF, zG, iL, iM, Yb int32
	var Yc, Yd, d4, zH, Ye, Yf, Yg, nZ, zI, zJ, zK, zL, n0, zM, zN, zO int32
	var eT, n1, zP, eU, zQ, zR, zS, zT, zU, zV, zW, zX, zY, bP, iN, iO int32
	var d5, bF, bG, bH, bI, bA, iP, Yh, Yi, zZ, z0, Yj, z1, Yk, z2, Yl int32
	var Ym, iQ, n2, Yn, Yo, z3, n3, z4, z5, z6, n4, Yp, Yq, n5, fU, z7 int32
	var z8, n6, n7, n8, z9, Aa, iR, fV, iS, Yr, Ys, Yt, n9, Ab, Ac, Ad int32
	var oa, Ae, Af, bx, bp, ob, Yu, Ag, Yv, Yw, Yx, Yy, Yz, YA, Ah, Ai int32
	var Aj, Ak, bs, YB, Al, eV, oc, bk, by, cs, ct, bQ, YC, YD, YE, bB int32
	var ds, bR, YF, YG, dt, YH, YI, od, fW, Am, An, oe, of, Ao, Ap, d6 int32
	var iT, iU, YJ, Aq, YK, YL, Ar, As, d7, YM, YN, YO, YP, At, Au, YQ int32
	var iV, Av, Aw, Ax, YR, YS, YT, Ay, Az, YU, YV, og, YW, YX, AA, YY int32
	var oh, AB, AC, AD, YZ, oi, Y0, Y1, oj, fX, AE, AF, ok, ol, om, AG int32
	var AH, iW, fY, iX, Y2, Y3, Y4, on, AI, AJ, oo, AK, AL, iY, d8, Y5 int32
	var Y6, Y7, Y8, AM, AN, Y9, iZ, AO, AP, AQ, Za, op, Zb, Zc, fZ, Zd int32
	var Ze, oq, or, AR, AS, os, ot, ou, AT, AU, i0, i1, Zf, Zg, AV, Zh int32
	var Zi, ov, AW, AX, ow, d9, Zj, Zk, Zl, Zm, AY, AZ, Zn, A0, i2, A1 int32
	var A2, ox, Zo, Zp, f0, Zq, Zr, oy, oz, A3, A4, oA, oB, oC, A5, A6 int32
	var i3, i4, Zs, Zt, A7, Zu, Zv, oD, A8, A9, i5, i6, Ba, Bb, Bc, Zw int32
	var Zx, oE, Zy, Zz, ZA, Bd, ZB, ZC, oF, Be, Bf, Bg, b6, i7, ZD, ZE int32
	var cu, oG, ZF, ZG, cv, ZH, ZI, i8, oH, Bh, Bi, Bj, Bk, oI, f1, Bl int32
	var Bm, Bn, ZJ, Bo, Bp, oJ, ZK, ZL, ZM, oK, f2, Bq, Br, oL, oM, Bs int32
	var Bt, i9, ea, ja, ZN, ZO, Bu, ZP, ZQ, oN, Bv, Bw, Bx, By, jb, eb int32
	var ZR, ZS, ZT, ZU, Bz, BA, cw, ZV, BB, jc, BC, BD, ZW, ZX, f3, ZY int32
	var ZZ, oO, f4, BE, BF, oP, oQ, oR, BG, BH, jd, f5, je, Z0, Z1, oS int32
	var BI, BJ, BK, BL, b7, oT, BM, Z2, oU, cx, jf, du, Z3, Z4, Z5, Z6 int32
	var BN, BO, Z7, jg, BP, BQ, BR, Z8, Z9, oV, oW, BS, oX, BT, BU, BV int32
	var oY, BW, oZ, BX, BY, aaa, eW, aab, aac, aad, BZ, B0, aae, jh, B1, B2 int32
	var B3, B4, aaf, o0, aag, aah, f6, aai, B5, aaj, B6, aak, aal, b8, o1, B7 int32
	var B8, B9, aam, Ca, o2, aan, aao, aap, aaq, aar, aas, aat, o3, f7, Cb, Cc int32
	var o4, o5, Cd, Ce, dv, ji, jj, aau, aav, aaw, f8, Cf, aax, Cg, aay, aaz int32
	var o6, Ch, Ci, o7, Cj, Ck, Cl, Cm, Cn, Co, Cp, Cq, b0, Cr, aaA, o8 int32
	var Cs, Ct, o9, Cu, aaB, Cv, aaC, Cw, aaD, aaE, cy, aaF, aaG, aaH, aaI, Cx int32
	var Cy, aaJ, Cz, jk, CA, CB, aaK, aaL, f9, aaM, aaN, pa, ga, CC, CD, pb int32
	var pc, pd, CE, CF, jl, gb, jm, CG, aaO, aaP, pe, CH, CI, pf, CJ, CK int32
	var aaQ, pg, CL, CM, CN, CO, CP, CQ, CR, jn, jo, gc, gd, aaR, ph, CS int32
	var CT, pi, aaS, aaT, CU, CV, aaU, CW, aaV, CX, aaW, aaX, jp, CY, aaY, CZ int32
	var bS, pj, C0, C1, pk, C2, C3, pl, aaZ, C4, C5, pm, aa0, C6, aa1, aa2 int32
	var aa3, aa4, aa5, C7, C8, C9, dw, aa6, Da, ge, jq, bC, jr, Db, eX, cz int32
	var aa7, aa8, aa9, ak, js, ec, Dc, pn, Dd, dx, aba, abb, abc, abd, De, b9 int32
	var abe, jt, Df, Dg, Dh, abf, abg, ju, Di, Dj, po, bJ, gf, abh, abi, pp int32
	var Dk, dy, pq, Dl, Dm, Dn, eY, abj, abk, dz, abl, abm, pr, gg, Do, Dp int32
	var ps, pt, Dq, Dr, jv, ed, jw, abn, Ds, abo, abp, Dt, Du, ee, abq, abr int32
	var abs, abt, Dv, abu, jx, Dw, Dx, Dy, Dz, pu, abv, DA, abw, abx, aby, abz int32
	var abA, abB, abC, abD, abE, abF, abG, jy, pv, abH, DB, abI, abJ, abK, abL, abM int32
	var abN, abO, abP, abQ, abR, abS, jz, DC, pw, abT, DD, abU, abV, abW, abX, abY int32
	var abZ, ab0, ab1, ab2, ab3, ab4, gh, eZ, DE, ab5, ab6, DF, ab7, DG, ab8, ab9 int32
	var cA, aca, acb, acc, acd, DH, DI, ace, jA, DJ, DK, DL, px, acf, acg, dA int32
	var ach, aci, py, pz, DM, DN, DO, DP, gi, pA, DQ, DR, DS, acj, DT, DU int32
	var pB, ef, ack, acl, acm, acn, DV, DW, cB, aco, jB, DX, DY, DZ, acp, acq int32
	var acr, D0, pC, D1, D2, D3, acs, act, cC, acu, acv, jC, pD, D4, D5, D6 int32
	var D7, gj, D8, D9, jD, acw, gk, Ea, acx, Eb, acy, pE, Ec, Ed, Ee, Ef int32
	var Eg, Eh, Ei, acz, pF, Ej, Ek, pG, acA, acB, gl, acC, acD, pH, gm, El int32
	var Em, pI, pJ, pK, En, Eo, gn, jE, jF, acE, Ep, acF, pL, Eq, Er, pM int32
	var eg, acG, acH, acI, acJ, Es, Et, acK, jG, Eu, Ev, Ew, Ex, Ey, acL, acM int32
	var acN, Ez, EA, EB, acO, acP, cD, acQ, acR, pN, e0, EC, ED, pO, pP, EE int32
	var EF, eh, jH, jI, acS, EG, acT, acU, EH, EI, jJ, EJ, EK, gp, acV, acW int32
	var gq, acX, EL, acY, EM, acZ, ac0, bT, pQ, EN, EO, EP, ac1, ac2, pR, ac3 int32
	var ac4, ac5, EQ, ac6, ac7, pS, ER, ES, ET, ac8, dB, EU, ac9, EV, pT, ada int32
	var adb, adc, add, ade, adf, adg, jK, pU, EW, EX, EY, EZ, E0, e1, E1, E2 int32
	var adh, adi, adj, gr, E3, adk, E4, adl, adm, pV, E5, E6, pW, E7, E8, pX int32
	var E9, Fa, Fb, Fc, ca, Fd, ei, Fe, adn, ado, Ff, adp, Fg, adq, Fh, adr int32
	var ads, pY, gs, adt, Fi, adu, Fj, adv, adw, ej, pZ, Fk, Fl, Fm, p0, adx int32
	var ady, p1, gt, Fn, Fo, p2, p3, p4, Fp, Fq, gu, jL, jM, adz, adA, adB int32
	var p5, Fr, Fs, Ft, Fu, p6, Fv, Fw, gv, ek, adC, adD, adE, adF, Fx, adG int32
	var jN, Fy, Fz, FA, gw, adH, FB, adI, FC, adJ, adK, p7, p8, FD, FE, FF int32
	var adL, FG, FH, adM, FI, adN, adO, FJ, p9, FK, FL, FM, adP, qa, adQ, FN int32
	var adR, adS, adT, adU, adV, adW, adX, adY, adZ, ad0, ad1, gx, el, qb, ad2, FO int32
	var ad3, ad4, ad5, ad6, ad7, ad8, ad9, aea, aeb, aec, aed, gy, jO, qc, aee, aef int32
	var aeg, FP, aeh, aei, FQ, FR, FS, FT, FU, gz, FV, FW, qd, FX, FY, qe int32
	var aej, aek, ael, aem, aen, FZ, F0, F1, F2, jP, qf, F3, F4, em, F5, en int32
	var jQ, eo, ep, e2, qg, qh, qi, qj, qk, ql, qm, qn, qo, jR, e3, aeo int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, aep, aeq, qp int32
	var qq, qr, F6, F7, aer, aes, bf, F8, aet, aeu, aev, F9, dC, cE, aew, aex int32
	var qs, gA, Ga, Gb, qt, qu, Gc, Gd, eq, jS, jT, aey, Ge, aez, aeA, Gf int32
	var Gg, jU, aeB, cF, Gh, Gi, Gj, qv, aeC, aeD, aeE, jV, Gk, Gl, Gm, aeF int32
	var Gn, aeG, Go, aeH, aeI, cG, Gp, aeJ, aeK, aeL, aeM, Gq, aeN, Gr, jW, Gs int32
	var Gt, qw, aeO, aeP, Gu, Gv, aeQ, aeR, Gw, aeS, Gx, aeT, Gy, aeU, aeV, qx int32
	var qy, aeW, aeX, qz, gB, Gz, GA, qA, qB, qC, GB, GC, jX, gC, jY, aeY int32
	var aeZ, ae0, ae1, qD, GD, GE, qE, GF, GG, qF, GH, GI, GJ, GK, ae2, ae3 int32
	var qG, bt, qH, ae4, ae5, gD, qI, ae6, ae7, qJ, qK, GL, GM, qL, qM, qN int32
	var GN, GO, jZ, j0, ae8, gE, ae9, afa, afb, qO, GP, GQ, GR, cH, GS, afc int32
	var afd, GT, GU, qP, GV, afe, GW, qQ, GX, GY, gF, aff, afg, afh, afi, qR int32
	var GZ, G2, afj, afk, afl, qS, G3, qT, G7, qU, G8, G9, qV, Ha, Hb, qW int32
	var Hc, afm, qX, qY, afn, Hd, He, qZ, Hf, Hg, q0, afo, Hh, Hi, afp, afq int32
	var afr, afs, aft, afu, q1, Hj, Hk, Hl, Hm, Hn, Ho, Hp, gG, q2, bU, bV int32
	var afv, afw, afx, Hq, afy, q3, afz, Hr, afA, Hs, afB, afC, q4, afD, q5, afE int32
	var afF, q6, q7, Ht, Hu, q8, q9, ra, Hv, Hw, j1, j2, afG, afH, afI, Hx int32
	var afJ, afK, rb, Hy, Hz, rc, HA, HB, HC, afL, e4, afM, HD, afN, HE, afO int32
	var bu, rd, gH, HF, re, HG, HH, rf, rg, afP, afQ, afR, afS, afT, HI, rh int32
	var HJ, HK, ri, HL, HM, rj, cb, rk, afU, afV, afW, afX, afY, afZ, af0, HN int32
	var rl, af1, HO, HP, j3, j4, j5, j6, j7, HQ, af2, HR, af3, e5, rm, b1 int32
	var af4, HS, af5, HT, af6, af7, e6, af8, HU, af9, HV, aga, agb, er, rn, HW int32
	var HX, HY, HZ, agc, agd, H0, age, H1, agf, agg, cI, agh, H2, agi, H3, agj int32
	var agk, ro, H4, H5, agl, agm, agn, rp, rq, H6, H7, H8, H9, ago, gI, agp int32
	var agq, agr, Ia, Ib, Ic, gJ, j8, Id, ags, Ie, agt, If, agu, gK, Ig, Ih int32
	var agv, Ii, agw, agx, agy, agz, rr, Ij, Ik, Il, Im, rs, agA, In, Io, j9 int32
	var ka, kb, kc, kd, Ip, agB, Iq, agC, e7, Ir, b2, agD, Is, agE, It, agF int32
	var agG, cJ, agH, Iu, agI, Iv, agJ, agK, ke, Iw, Ix, agL, gL, Iy, Iz, agM int32
	var agN, IA, agO, IB, agP, agQ, e8, agR, IC, agS, ID, agT, agU, es, rt, IE int32
	var IF, agV, agW, ru, IG, IH, II, IJ, agX, gM, agY, agZ, ag0, IK, IL, IM int32
	var gN, kf, IN, ag1, IO, ag2, IP, ag3, gO, IQ, IR, ag4, IS, ag5, ag6, ag7 int32
	var ag8, rv, IT, IU, IV, ag9, IW, aha, IX, ahb, ahc, kg, IY, ahd, ahe, ahf int32
	var ahg, rw, IZ, I0, rx, ry, ahh, ahi, cc, e9, gP, gQ, ahj, ahk, ahl, ahm int32
	var I1, ahn, aho, rz, gR, I2, I3, rA, rB, I4, I5, kh, dD, ki, ahp, ahq int32
	var ahr, dE, I6, ahs, aht, I7, I8, rC, I9, Ja, Jb, Jc, Jd, Je, Jf, ahu int32
	var ahv, ahw, ahx, rD, Jg, Jh, Ji, ahy, ahz, Jj, rE, Jk, Jl, gS, Jm, ahA int32
	var ahB, ahC, ahD, fa, Jn, et, ahE, ahF, kj, rF, Jo, Jp, Jq, Jr, kk, gT int32
	var Js, Jt, ahG, ahH, gU, Ju, ahI, Jv, ahJ, rG, Jw, Jx, Jy, Jz, rH, JA int32
	var JB, JC, JD, JE, JF, ahK, ahL, ahM, ahN, rI, JG, JH, rJ, JI, ahO, ahP int32
	var ahQ, ahR, rK, JJ, JK, gV, ahS, ahT, ahU, JL, JM, ahV, ahW, ahX, ahY, rL int32
	var JN, JO, JP, ahZ, ah0, ah1, ah2, rM, rN, ah3, ah4, ah5, ah6, ah7, ah8, ah9 int32
	var aia, aib, aic, JQ, aid, aie, aif, aig, aih, rO, JR, JS, JT, rP, JU, fb int32
	var rQ, JV, JW, JX, aii, aij, aik, ail, JY, JZ, J0, aim, ain, aio, aip, aiq int32
	var air, ais, ait, aiu, gW, J1, rR, aiv, J2, aiw, aix, aiy, rS, aiz, aiA, J3 int32
	var aiB, gX, rT, aiC, gY, gZ, aiD, aiE, fc, rU, g0, J4, aiF, aiG, fd, fe int32
	var J5, J6, J7, aiH, aiI, aiJ, J8, aiK, aiL, aiM, aiN, aiO, aiP, aiQ, aiR, aiS int32
	var aiT, J9, rV, Ka, Kb, kl, cK, g1, aiU, aiV, aiW, km, Kc, aiX, aiY, Kd int32
	var Ke, aiZ, ai0, Kf, dF, ai1, rW, Kg, Kh, Ki, ai2, Kj, ai3, Kk, ai4, ai5 int32
	var rX, Kl, Km, ff, rY, ai6, ai7, rZ, r0, Kn, Ko, r1, r2, r3, Kp, Kq int32
	var kn, ko, ai8, ai9, aja, ajb, Kr, Ks, r4, Kt, Ku, Kv, aZ, r5, ajc, ajd int32
	var cL, fg, Kw, aje, ajf, cM, ajg, Kx, ajh, Ky, aji, ajj, r6, ajk, ajl, r7 int32
	var fh, Kz, KA, r8, r9, KB, KC, kp, eu, kq, ajm, ajn, KD, ajo, ajp, sa int32
	var KE, KF, KG, KH, KI, ajq, ajr, ajs, sb, fi, KJ, KK, sc, sd, KL, KM int32
	var ev, kr, ks, ajt, aju, ajv, ajw, KN, ajx, ajy, se, KO, KP, KQ, KR, KS int32
	var sf, ajz, KT, ajA, KU, ajB, ajC, KV, sg, KW, KX, KY, ajD, ajE, dG, KZ int32
	var ajF, ajG, ajH, ajI, K0, ajJ, kt, K1, K2, K3, K4, sh, si, ajK, ajL, K5 int32
	var sj, K6, K7, ku, K8, sk, ajM, ajN, ajO, sl, K9, La, Lb, kv, Lc, Ld int32
	var ajP, ajQ, ajR, ajS, Le, Lf, Lg, ajT, Lh, sm, ajU, ajV, ajW, ajX, kw, Li int32
	var sn, Lj, Lk, so, ajY, ajZ, Ll, Lm, aj0, Ln, kx, fj, Lo, fk, ky, aj1 int32
	var aj2, aj3, kz, Lp, Lq, sp, sq, Lr, aj4, aj5, aj6, b3, Ls, Lt, aj7, Lu int32
	var aj8, sr, ss, Lv, Lw, st, su, sv, Lx, Ly, kA, kB, aj9, aka, Lz, g2 int32
	var akb, sw, LA, LB, LC, LD, sx, akc, sy, LE, LF, LG, LH, LI, LJ, LK int32
	var bW, sz, kC, sA, sB, sC, sD, sE, sF, sG, sH, bl, bm, bn, sI, dH int32
	var g3, ew, ex, fl, sJ, ey, kD, ez, dI, fm, LL, eA, sK, sL, fn, sM int32
	var sN, sO, sP, sQ, sR, sS, sT, LM, cd, kE, kF, kG, akd, ake, sU, sV int32
	var akf, akg, LN, LO, kH, akh, aki, akj, sW, sX, sY, LP, fo, sZ, LQ, LR int32
	var s0, LS, LT, s1, LU, LV, kI, akk, akl, LW, LX, LY, akm, s2, LZ, eB int32
	var eC, L0, L7, L8, eD, kJ, s3, L9, Ma, Mb, g4, Mc, kK, kL, kM, g5 int32
	var kN, kO, Md, Me, Mf, g6, s4, s5, s6, s7, s8, s9, ta, tb, Mg, tc int32
	var td, te, tf, tg, th, ti, tj, tk, tl, kP, kQ, kR, kS, kT, kU, kV int32
	var kW, kX, kY, kZ, k0, cN, tm, tn, to, tp, tq, tr, ts, tt, tu, tv int32
	var tw, tx, ty, dJ, Mh, Mi, Mj, Mk, Ml, Mm, Mn, Mo, Mp, Mq, k1, Mr int32
	var Ms, Mt, cO, Mu, tz, tA, ce, k2, k3, cf, Mv, Mw, Mx, My, Mz, MA int32
	var MB, MC, MD, ME, MF, MG, MH, MI, k4, MJ, MK, ML, dK, MM, MN, MO int32
	var MP, MQ, MR, MS, MT, MU, MV, MW, MX, MY, MZ, M0, M1, M2, M3, M4 int32
	var M5, M6, M7, M8, M9, Na, Nb, k5, k6, dL, tB, fp, fq, cg, k7, k8 int32
	var dM, Nc, Nd, Ne, Nf, Ng, Nh, Ni, Nj, Nk, Nl, Nm, Nn, No, Np, Nq int32
	var Nr, Ns, Nt, Nu, Nv, Nw, Nx, Ny, Nz, NA, NB, NC, ND, NE, NF, NG int32
	var NH, NI, NJ, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll int32
	var lm, ln, lo, tC, bq, dN, NK, NL, bo, tD, eE, NM, NN, NO, NP, NQ int32
	var NR, NS, NT, NU, NV, NW, NX, NY, NZ, N0, N1, N2, N3, N4, ch, tE int32
	var tF, tG, tH, tI, tJ, tK, tL, tM, tN, tO, tP, tQ, tR, tS, tT, tU int32
	var tV, tW, tX, lp, N5, N6, aX, lq, lr, eF, N7, N8, N9, Oa, Ob, Oc int32
	var Od, Oe, Of, bv, Og, akn, Oh, ako, Oi, akp, akq, eG, Oj, ci, Ok, akr int32
	var Ol, aks, akt, Om, aku, ls, On, Oo, tY, Op, Oq, Or, lt, cj, Os, Ot int32
	var Ou, akv, Ov, tZ, akw, akx, Ow, lu, Ox, Oy, aky, g7, Oz, OA, OB, akz int32
	var OC, OD, ck, t0, t1, t2, t3, t4, t5, t6, t7, t8, t9, ua, ub, bK int32
	var OE, OF, OG, OH, OI, OJ, OK, OL, OM, ON, bD, fr, OO, OP, OQ, OR int32
	var OS, OT, OU, OV, OW, OX, OY, OZ, O0, O1, O2, O3, O4, bg, lv, lw int32
	var lx, O5, O6, O7, O8, O9, Pa, uc, Pb, Pc, Pd, Pe, Pf, Pg, Ph, Pi int32
	var Pj, bh, cl, Pk, Pl, akA, akB, akC, ud, akD, akE, ue, Pm, Pn, cP, aM int32
	var br, Po, Pp, Pq, akF, Pr, Ps, akG, akH, Pt, Pu, ly, Pv, Pw, akI, dO int32
	var Px, lz, akJ, akK, akL, akM, Py, akN, lA, Pz, PA, PB, PC, akO, PD, PE int32
	var akP, akQ, PF, PG, lB, PH, PI, akR, dP, PJ, akS, akT, akU, akV, PK, akW int32
	var lC, PL, PM, PN, PO, akX, akY, dQ, eH, PP, PQ, PR, aN, g8, g9, aO int32
	var PS, PT, PU, PV, PW, aQ, aw, PX, PY, PZ, P0, akZ, uf, ak0, ha, P1 int32
	var P2, ak1, ak2, ak3, ug, eI, ak4, ak5, ak6, ak7, P3, P4, ak8, lD, P5, P6 int32
	var P7, P8, ak9, uh, ala, hb, P9, Qa, alb, alc, ald, ui, Qb, Qc, uj, Qd int32
	var Qe, Qf, Qg, ale, uk, alf, hc, Qh, Qi, alg, alh, ali, ul, Qj, lE, Qk int32
	var um, Ql, Qm, Qn, Qo, Qp, alj, un, alk, lF, Qq, Qr, all, alm, aln, Qs int32
	var Qt, alo, Qu, alp, Qv, alq, alr, eJ, uo, als, alt, up, uq, Qw, Qx, ur int32
	var us, ut, Qy, Qz, lG, lH, alu, alv, QA, alw, lI, QB, QC, QD, QE, uu int32
	var QF, QG, fs, QH, alx, QI, uv, QJ, QK, uw, QL, QM, ux, QN, aly, uy int32
	var alz, hd, QO, QP, alA, alB, alC, QQ, uz, eK, alD, QR, alE, QS, alF, alG int32
	var uA, alH, alI, alJ, uB, ft, QT, QU, uC, uD, QV, QW, eL, lJ, lK, alK int32
	var alL, QX, alM, lL, QY, QZ, uE, Q0, Q1, Q2, Q3, he, dR, Q4, Q5, uF int32
	var Q6, alN, uG, alO, lM, Q7, Q8, alP, alQ, alR, Q9, Ra, Rb, aF, alS, Rc int32
	var alT, Rd, alU, alV, uH, uI, alW, alX, alY, fu, uJ, Re, Rf, uK, uL, uM int32
	var Rg, Rh, dS, lN, lO, alZ, al0, Ri, al1, Rj, Rk, uN, Rl, Rm, uO, Rn int32
	var Ro, eM, fv, Rp, Rq, Rr, al2, Rs, al3, Rt, al4, al5, lP, Ru, uP, Rv int32
	var Rw, lQ, Rx, Ry, Rz, al6, RA, al7, RB, al8, al9, lR, RC, uQ, RD, RE int32
	var uR, RF, RG, RH, ama, RI, amb, RJ, amc, amd, lS, ame, RK, uS, RL, RM int32
	var uT, RN, RO, RP, amf, RQ, amg, RR, amh, ami, lT, amj, RS, uU, RT, RU int32
	var uV, RV, RW, RX, amk, RY, aml, RZ, amm, amn, lU, aG, R0, R1, R2, aH int32
	var aI, aJ, R3, aK, R4, uW, eN, eO, uX, cQ, R5, uY, uZ, R6, R7, R8 int32
	var R9, Sa, fw, Sb, Sc, Sd, Se, Sf, Sg, Sh, Si, Sj, Sk, Sl, a0, cR int32
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn int32
	var u0, aE, Sm, aC, Sn, So, cm, Sp, Sq, Sr, Ss, St, Su, Sv, Sw, Sx int32
	var Sy, Sz, SA, aY, h, i, j, k, g, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, lV, SB, SC, lW, SD, SE, lX, SF, SG, lY, SH, SI, lZ, SJ, SK int32
	var SL, SM, l6, SN, SO, l7, SP, SQ, SR, hf, SS, hg, hh, l8, hi, hj int32
	var hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz int32
	var hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP int32
	var hQ, hR, hS, hT, hU, ST, SU, SV, SW, SX, SY, SZ, S0, S1, S2, S3 int32
	var S4, S5, S6, S7, S8, S9, Ta, Tb, Tc, Td, Te, Tf, Tg, Th, Ti, Tj int32
	var Tk, Tl, Tm, Tn, To, Tp, Tq, Tr, Ts, Tt, Tu, Tv, Tw, Tx, Ty, Tz int32
	var TA, TB, TC, TD, TE, TF, TG, TH, TI, TJ, TK, TL, TM, TN, TO, TP int32
	var TQ, TR, TS, TT, TU, TV, TW, TX, TY, TZ, T1, T2, T3, T4, T5, T6 int32
	var T7, T8, T9, Ua, Ub, Uc, Ud, Ue, Uf, Ug, Uh int32
	_, _, _, _, _, _, _, _, _ = Uk, Yx, aa3, afi, afl, afr, aic, aiy, aiT
	dT = 0
	Ui = m.G0
	b = Ui - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dT
	u1 = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[73])))
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[74])))
	if u2 < 1 {
		goto b0
	}
	Uj = *(*int32)(unsafe.Add(a, uint32(hV)+16))
	if Uj != 12 {
		goto b0
	}
	u3 = m.G1
	u4 = u2 + -1
	*(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[74]))) = u4
	fx = *(*int32)(unsafe.Add(a, uint32(u3+873060+u4<<2)+2808))
	*(*int32)(unsafe.Add(a, uint32(fx)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(fx))) = 0
	Uk = m.Env.PyObject_Init(m, fx, hV)
	a = m.M
	m.Env.PyObject_GC_Track(m, fx)
	a = m.M
	e = fx
hp:
	vb = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < vb {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = vb + 1
hq:
	c = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	if c != 0 {
		goto hr
	}
	l9 = e
	ma = 0
	mb = 125
b1:
	ao = 0
	h = l2
	i = ao
	j = ao
	k = l9
	g = ma
	l = mb
	n = ao
	o = ao
	p = ao
	q = ao
	r = ao
	s = ao
	t = ao
	u = ao
	v = ao
	w = ao
	x = ao
	y = ao
	z = ao
	A = ao
	B = ao
	C = ao
	D = ao
	E = ao
	F = ao
	G = ao
	H = ao
	I = ao
	J = ao
	K = ao
	L = ao
	N = ao
	O = ao
	P = ao
	Q = ao
	R = ao
	S = ao
	T = ao
	U = ao
	V = ao
	W = ao
	X = ao
	Y = ao
	Z = ao
	aa = ao
a:
	lV = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if lV == 0 {
		goto Q
	}
	SB = *(*int32)(unsafe.Add(a, uint32(lV)))
	if 1073741823 < SB {
		goto Q
	}
	SC = SB + -1
	*(*int32)(unsafe.Add(a, uint32(lV))) = SC
	if SC != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, lV)
	a = m.M
Q:
	lW = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if lW == 0 {
		goto R
	}
	SD = *(*int32)(unsafe.Add(a, uint32(lW)))
	if 1073741823 < SD {
		goto R
	}
	SE = SD + -1
	*(*int32)(unsafe.Add(a, uint32(lW))) = SE
	if SE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, lW)
	a = m.M
R:
	lX = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if lX == 0 {
		goto S
	}
	SF = *(*int32)(unsafe.Add(a, uint32(lX)))
	if 1073741823 < SF {
		goto S
	}
	SG = SF + -1
	*(*int32)(unsafe.Add(a, uint32(lX))) = SG
	if SG != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, lX)
	a = m.M
S:
	lY = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if lY == 0 {
		goto T
	}
	SH = *(*int32)(unsafe.Add(a, uint32(lY)))
	if 1073741823 < SH {
		goto T
	}
	SI = SH + -1
	*(*int32)(unsafe.Add(a, uint32(lY))) = SI
	if SI != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, lY)
	a = m.M
T:
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if lZ == 0 {
		goto U
	}
	SJ = *(*int32)(unsafe.Add(a, uint32(lZ)))
	if 1073741823 < SJ {
		goto U
	}
	SK = SJ + -1
	*(*int32)(unsafe.Add(a, uint32(lZ))) = SK
	if SK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, lZ)
	a = m.M
U:
	if g == 0 {
		goto V
	}
	SL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < SL {
		goto V
	}
	SM = SL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = SM
	if SM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if l6 == 0 {
		goto W
	}
	SN = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < SN {
		goto W
	}
	SO = SN + -1
	*(*int32)(unsafe.Add(a, uint32(l6))) = SO
	if SO != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l6)
	a = m.M
W:
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if l7 == 0 {
		goto X
	}
	SP = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < SP {
		goto X
	}
	SQ = SP + -1
	*(*int32)(unsafe.Add(a, uint32(l7))) = SQ
	if SQ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, l7)
	a = m.M
X:
	SR = m.G1
	Fn8637(m, SR+71870, l, SR+2181)
	a = m.M
	hf = h
	SS = 0
	hg = i
	hh = j
	l8 = k
	hi = n
	hj = o
	hk = p
	hl = q
	hm = r
	hn = s
	ho = t
	hp = u
	hq = v
	hr = w
	hs = x
	ht = y
	hu = z
	hv = A
	hw = B
	hx = C
	hy = D
	hz = E
	hA = F
	hB = G
	hC = H
	hD = I
	hE = J
	hF = K
	hG = L
	hH = N
	hI = O
	hJ = P
	hK = Q
	hL = R
	hM = S
	hN = T
	hO = U
	hP = V
	hQ = W
	hR = X
	hS = Y
	hT = Z
	hU = aa
hs:
	if hi == 0 {
		goto Y
	}
	ST = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < ST {
		goto Y
	}
	SU = ST + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = SU
	if SU != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
Y:
	if hU == 0 {
		goto Z
	}
	SV = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < SV {
		goto Z
	}
	SW = SV + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = SW
	if SW != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, hU)
	a = m.M
Z:
	if hT == 0 {
		goto aa
	}
	SX = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < SX {
		goto aa
	}
	SY = SX + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = SY
	if SY != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
aa:
	if hS == 0 {
		goto ab
	}
	SZ = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < SZ {
		goto ab
	}
	S0 = SZ + -1
	*(*int32)(unsafe.Add(a, uint32(hS))) = S0
	if S0 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, hS)
	a = m.M
ab:
	if hR == 0 {
		goto ac
	}
	S1 = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < S1 {
		goto ac
	}
	S2 = S1 + -1
	*(*int32)(unsafe.Add(a, uint32(hR))) = S2
	if S2 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, hR)
	a = m.M
ac:
	if hQ == 0 {
		goto ad
	}
	S3 = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < S3 {
		goto ad
	}
	S4 = S3 + -1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = S4
	if S4 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
ad:
	if hP == 0 {
		goto ae
	}
	S5 = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < S5 {
		goto ae
	}
	S6 = S5 + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = S6
	if S6 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
ae:
	if hO == 0 {
		goto af
	}
	S7 = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < S7 {
		goto af
	}
	S8 = S7 + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = S8
	if S8 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
af:
	if hN == 0 {
		goto ag
	}
	S9 = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < S9 {
		goto ag
	}
	Ta = S9 + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = Ta
	if Ta != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
ag:
	if hM == 0 {
		goto ah
	}
	Tb = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < Tb {
		goto ah
	}
	Tc = Tb + -1
	*(*int32)(unsafe.Add(a, uint32(hM))) = Tc
	if Tc != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
ah:
	if hh == 0 {
		goto ai
	}
	Td = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < Td {
		goto ai
	}
	Te = Td + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = Te
	if Te != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
ai:
	if hL == 0 {
		goto aj
	}
	Tf = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < Tf {
		goto aj
	}
	Tg = Tf + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = Tg
	if Tg != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
aj:
	if hK == 0 {
		goto ak
	}
	Th = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < Th {
		goto ak
	}
	Ti = Th + -1
	*(*int32)(unsafe.Add(a, uint32(hK))) = Ti
	if Ti != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, hK)
	a = m.M
ak:
	if hJ == 0 {
		goto al
	}
	Tj = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < Tj {
		goto al
	}
	Tk = Tj + -1
	*(*int32)(unsafe.Add(a, uint32(hJ))) = Tk
	if Tk != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, hJ)
	a = m.M
al:
	if hI == 0 {
		goto am
	}
	Tl = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < Tl {
		goto am
	}
	Tm = Tl + -1
	*(*int32)(unsafe.Add(a, uint32(hI))) = Tm
	if Tm != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
am:
	if hH == 0 {
		goto an
	}
	Tn = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < Tn {
		goto an
	}
	To = Tn + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = To
	if To != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
an:
	if hG == 0 {
		goto ao
	}
	Tp = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < Tp {
		goto ao
	}
	Tq = Tp + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = Tq
	if Tq != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, hG)
	a = m.M
ao:
	if hF == 0 {
		goto ap
	}
	Tr = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < Tr {
		goto ap
	}
	Ts = Tr + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = Ts
	if Ts != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
ap:
	if hE == 0 {
		goto aq
	}
	Tt = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < Tt {
		goto aq
	}
	Tu = Tt + -1
	*(*int32)(unsafe.Add(a, uint32(hE))) = Tu
	if Tu != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
aq:
	if hD == 0 {
		goto ar
	}
	Tv = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < Tv {
		goto ar
	}
	Tw = Tv + -1
	*(*int32)(unsafe.Add(a, uint32(hD))) = Tw
	if Tw != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, hD)
	a = m.M
ar:
	if hC == 0 {
		goto as
	}
	Tx = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < Tx {
		goto as
	}
	Ty = Tx + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = Ty
	if Ty != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
as:
	if hB == 0 {
		goto at
	}
	Tz = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < Tz {
		goto at
	}
	TA = Tz + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = TA
	if TA != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
at:
	if hA == 0 {
		goto au
	}
	TB = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < TB {
		goto au
	}
	TC = TB + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = TC
	if TC != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
au:
	if hz == 0 {
		goto av
	}
	TD = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < TD {
		goto av
	}
	TE = TD + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = TE
	if TE != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, hz)
	a = m.M
av:
	if hy == 0 {
		goto aw
	}
	TF = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < TF {
		goto aw
	}
	TG = TF + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = TG
	if TG != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
aw:
	if hx == 0 {
		goto ax
	}
	TH = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < TH {
		goto ax
	}
	TI = TH + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = TI
	if TI != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
ax:
	if hw == 0 {
		goto ay
	}
	TJ = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < TJ {
		goto ay
	}
	TK = TJ + -1
	*(*int32)(unsafe.Add(a, uint32(hw))) = TK
	if TK != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, hw)
	a = m.M
ay:
	if hv == 0 {
		goto az
	}
	TL = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < TL {
		goto az
	}
	TM = TL + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = TM
	if TM != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
az:
	if hu == 0 {
		goto aA
	}
	TN = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < TN {
		goto aA
	}
	TO = TN + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = TO
	if TO != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
aA:
	if ht == 0 {
		goto aB
	}
	TP = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < TP {
		goto aB
	}
	TQ = TP + -1
	*(*int32)(unsafe.Add(a, uint32(ht))) = TQ
	if TQ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ht)
	a = m.M
aB:
	if hs == 0 {
		goto aC
	}
	TR = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < TR {
		goto aC
	}
	TS = TR + -1
	*(*int32)(unsafe.Add(a, uint32(hs))) = TS
	if TS != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
aC:
	if hr == 0 {
		goto aD
	}
	TT = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < TT {
		goto aD
	}
	TU = TT + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = TU
	if TU != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
aD:
	if hq == 0 {
		goto aE
	}
	TV = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < TV {
		goto aE
	}
	TW = TV + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = TW
	if TW != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
aE:
	if hp == 0 {
		goto aF
	}
	TX = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < TX {
		goto aF
	}
	TY = TX + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = TY
	if TY != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
aF:
	if ho == 0 {
		goto aG
	}
	TZ = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < TZ {
		goto aG
	}
	T1 = TZ + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = T1
	if T1 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
aG:
	if hg == 0 {
		goto aH
	}
	T2 = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < T2 {
		goto aH
	}
	T3 = T2 + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = T3
	if T3 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
aH:
	if hn == 0 {
		goto aI
	}
	T4 = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < T4 {
		goto aI
	}
	T5 = T4 + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = T5
	if T5 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
aI:
	if hm == 0 {
		goto aJ
	}
	T6 = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < T6 {
		goto aJ
	}
	T7 = T6 + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = T7
	if T7 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
aJ:
	if hl == 0 {
		goto aK
	}
	T8 = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < T8 {
		goto aK
	}
	T9 = T8 + -1
	*(*int32)(unsafe.Add(a, uint32(hl))) = T9
	if T9 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
aK:
	if hk == 0 {
		goto aL
	}
	Ua = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < Ua {
		goto aL
	}
	Ub = Ua + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = Ub
	if Ub != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
aL:
	if hj == 0 {
		goto aM
	}
	Uc = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < Uc {
		goto aM
	}
	Ud = Uc + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = Ud
	if Ud != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
aM:
	if hf == 0 {
		goto aN
	}
	Ue = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < Ue {
		goto aN
	}
	Uf = Ue + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = Uf
	if Uf != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
aN:
	Ug = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 1073741823 < Ug {
		goto b2
	}
	Uh = Ug + -1
	*(*int32)(unsafe.Add(a, uint32(l8))) = Uh
	if Uh != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, l8)
	a = m.M
b2:
	m.G0 = b + 208
	return SS
hr:
	vc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = vc
	vd = m.G1
	Um = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[75])))
	mc = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[76])))
	Un = *(*int32)(unsafe.Add(a, uint32(mc)+12))
	fy = m.Env.X_PyDict_GetItem_KnownHash(m, Um, mc, Un)
	a = m.M
	if fy == vc {
		goto ht
	}
	ve = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < ve {
		bE = fy
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(fy))) = ve + 1
	bE = fy
b3:
	bL = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bL
	if bL != 0 {
		goto hu
	}
	aq = 0
	h = l2
	i = aq
	j = aq
	k = e
	g = aq
	l = 127
	n = c
	o = aq
	p = aq
	q = aq
	r = aq
	s = aq
	t = aq
	u = aq
	v = aq
	w = aq
	x = aq
	y = aq
	z = aq
	A = aq
	B = aq
	C = aq
	D = aq
	E = aq
	F = aq
	G = aq
	H = aq
	I = aq
	J = aq
	K = aq
	L = aq
	N = aq
	O = aq
	P = aq
	Q = aq
	R = aq
	S = aq
	T = aq
	U = aq
	V = aq
	W = aq
	X = aq
	Y = aq
	Z = aq
	aa = bE
	goto a
b0:
	Ul = *(*int32)(unsafe.Add(a, uint32(hV)+152))
	u5 = m.T0[Ul].(func(*base.Module, int32, int32) int32)(m, hV, 0)
	a = m.M
	if u5 != 0 {
		e = u5
		goto hp
	}
	u6 = 0
	u7 = 123
	u8 = m.G5
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)))
	if 1073741823 < u9 {
		l9 = u8
		ma = u6
		mb = u7
		goto b1
	}
	va = m.G5
	*(*int32)(unsafe.Add(a, uint32(va))) = u9 + 1
	l9 = va
	ma = u6
	mb = u7
	goto b1
ht:
	vf = m.Env.PyErr_Occurred(m)
	a = m.M
	if vf == 0 {
		goto b4
	}
	Uo = m.G17
	Up = *(*int32)(unsafe.Add(a, uint32(Uo)))
	Uq = m.Env.PyErr_GivenExceptionMatches(m, vf, Up)
	a = m.M
	if Uq != 0 {
		goto hv
	}
	vg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = vg
	vh = vg
hw:
	ap = 0
	h = l2
	i = ap
	j = ap
	k = e
	g = ap
	l = 126
	n = c
	o = vh
	p = ap
	q = ap
	r = ap
	s = ap
	t = ap
	u = ap
	v = ap
	w = ap
	x = ap
	y = ap
	z = ap
	A = ap
	B = ap
	C = ap
	D = ap
	E = ap
	F = ap
	G = ap
	H = ap
	I = ap
	J = ap
	K = ap
	L = ap
	N = ap
	O = ap
	P = ap
	Q = ap
	R = ap
	S = ap
	T = ap
	U = ap
	V = ap
	W = ap
	X = ap
	Y = ap
	Z = ap
	aa = ap
	goto a
b4:
	md = Fn8640(m, mc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = md
	if md != 0 {
		bE = md
		goto b3
	}
	vh = 0
	goto hw
hv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b4
hu:
	vi = 0
	b4 = m.Env.PyList_New(m, vi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b4
	vj = 129
	if b4 == 0 {
		at = 0
		h = l2
		i = vi
		j = at
		k = e
		g = at
		l = vj
		n = c
		o = at
		p = at
		q = at
		r = at
		s = at
		t = at
		u = at
		v = at
		w = at
		x = at
		y = at
		z = at
		A = at
		B = at
		C = at
		D = at
		E = at
		F = at
		G = at
		H = at
		I = at
		J = at
		K = at
		L = at
		N = at
		O = at
		P = at
		Q = at
		R = at
		S = at
		T = at
		U = at
		V = at
		W = at
		X = at
		Y = at
		Z = bL
		aa = bE
		goto a
	}
	vk = 0
	b5 = m.Env.PyList_New(m, vk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b5
	if b5 == 0 {
		au = 0
		h = l2
		i = au
		j = au
		k = e
		g = au
		l = vj
		n = c
		o = au
		p = au
		q = au
		r = au
		s = au
		t = au
		u = au
		v = au
		w = au
		x = vk
		y = au
		z = au
		A = au
		B = au
		C = au
		D = au
		E = au
		F = au
		G = au
		H = au
		I = au
		J = au
		K = au
		L = au
		N = au
		O = au
		P = au
		Q = au
		R = au
		S = au
		T = au
		U = au
		V = au
		W = au
		X = au
		Y = au
		Z = bL
		aa = bE
		goto a
	}
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = hW
	f = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f
	if f == 0 {
		ax = 0
		h = l2
		i = ax
		j = ax
		k = e
		g = ax
		l = 130
		n = c
		o = hW
		p = ax
		q = ax
		r = ax
		s = ax
		t = ax
		u = ax
		v = ax
		w = ax
		x = ax
		y = ax
		z = ax
		A = ax
		B = ax
		C = ax
		D = ax
		E = ax
		F = ax
		G = ax
		H = ax
		I = ax
		J = ax
		K = ax
		L = ax
		N = ax
		O = ax
		P = ax
		Q = ax
		R = ax
		S = ax
		T = ax
		U = ax
		V = ax
		W = ax
		X = b5
		Y = b4
		Z = bL
		aa = bE
		goto a
	}
	ab = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ab
	if ab == 0 {
		ay = 0
		h = l2
		i = ay
		j = ay
		k = e
		g = ay
		l = 131
		n = c
		o = hW
		p = ay
		q = ay
		r = ay
		s = ay
		t = ay
		u = ay
		v = ay
		w = ay
		x = ay
		y = ay
		z = ay
		A = ay
		B = ay
		C = ay
		D = ay
		E = ay
		F = ay
		G = ay
		H = ay
		I = ay
		J = ay
		K = ay
		L = ay
		N = ay
		O = ay
		P = ay
		Q = ay
		R = ay
		S = ay
		T = ay
		U = ay
		V = ay
		W = f
		X = b5
		Y = b4
		Z = bL
		aa = bE
		goto a
	}
	Ur = m.G1
	vl = *(*int32)(unsafe.Add(a, uint32(Ur)+uint32(_consts[77])))
	Us = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	vm = *(*int32)(unsafe.Add(a, uint32(Us)+72))
	if vm == 0 {
		goto hx
	}
	Ut = m.T0[vm].(func(*base.Module, int32, int32) int32)(m, l4, vl)
	a = m.M
	cn = Ut
hy:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cn
	if cn != 0 {
		goto hz
	}
	Sn = 0
	So = hW
hA:
	cm = 0
	Sp = cm
	Sq = Sn
	Sr = So
	Ss = cm
	St = cm
	Su = cm
	Sv = cm
	Sw = cm
	Sx = cm
	Sy = cm
	Sz = cm
	SA = cm
hB:
	aY = 0
	h = l2
	i = Sp
	j = aY
	k = e
	g = Sq
	l = 132
	n = c
	o = Sr
	p = Ss
	q = St
	r = Su
	s = Sv
	t = Sw
	u = Sx
	v = Sy
	w = Sz
	x = SA
	y = aY
	z = aY
	A = aY
	B = aY
	C = aY
	D = aY
	E = aY
	F = aY
	G = aY
	H = aY
	I = aY
	J = aY
	K = aY
	L = aY
	N = aY
	O = aY
	P = aY
	Q = aY
	R = aY
	S = aY
	T = aY
	U = aY
	V = ab
	W = f
	X = b5
	Y = b4
	Z = bL
	aa = bE
	goto a
hx:
	Uu = m.Env.PyObject_GetAttr(m, l4, vl)
	a = m.M
	cn = Uu
	goto hy
hz:
	Uv = m.G1
	vn = *(*int32)(unsafe.Add(a, uint32(Uv)+uint32(_consts[78])))
	Uw = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	vo = *(*int32)(unsafe.Add(a, uint32(Uw)+64))
	if vo == 0 {
		goto hC
	}
	Ux = m.G1
	Uy = m.Env.Py_EnterRecursiveCall(m, Ux+8445)
	a = m.M
	if Uy != 0 {
		goto aO
	}
	vp = 0
	vq = m.T0[vo].(func(*base.Module, int32, int32, int32) int32)(m, cn, vn, vp)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if vq == vp {
		goto hD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = vq
hE:
	vt = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < vt {
		goto b5
	}
	vu = vt + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = vu
	if vu != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
b5:
	do = *(*int32)(unsafe.Add(a, uint32(b)+204))
	mf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = mf
	UD = *(*int32)(unsafe.Add(a, uint32(do)+4))
	UE = int32(*(*uint8)(unsafe.Add(a, uint32(UD)+87)))
	if UE&16 == mf {
		goto hF
	}
	vv = 0
	hX = m.Env.PySet_New(m, vv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = hX
	vw = 133
	if hX == vv {
		Sm = vw
		goto b6
	}
	vx = 0
	UF = m.Env.PySet_Add(m, hX, do)
	a = m.M
	if vx <= UF {
		ag = hX
		goto b7
	}
	az = 0
	h = l2
	i = az
	j = az
	k = e
	g = az
	l = vw
	n = c
	o = az
	p = az
	q = az
	r = az
	s = az
	t = az
	u = az
	v = az
	w = az
	x = vx
	y = az
	z = az
	A = az
	B = az
	C = az
	D = az
	E = az
	F = az
	G = az
	H = az
	I = az
	J = az
	K = az
	L = az
	N = az
	O = az
	P = az
	Q = az
	R = az
	S = az
	T = az
	U = do
	V = ab
	W = f
	X = b5
	Y = b4
	Z = bL
	aa = bE
	goto a
hC:
	vr = 0
	vs = m.Env.PyObject_Call(m, cn, vn, vr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = vs
	if vs != 0 {
		goto hE
	}
	bX = 0
	Sp = bX
	Sq = bX
	Sr = bX
	Ss = bX
	St = bX
	Su = bX
	Sv = bX
	Sw = bX
	Sx = bX
	Sy = bX
	Sz = bX
	SA = vr
	goto hB
aO:
	me = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = me
	Sn = me
	So = me
	goto hA
hD:
	Uz = m.Env.PyErr_Occurred(m)
	a = m.M
	if Uz != 0 {
		goto aO
	}
	UA = m.G1
	UB = m.G18
	UC = *(*int32)(unsafe.Add(a, uint32(UB)))
	m.Env.PyErr_SetString(m, UC, UA+40250)
	a = m.M
	goto aO
b6:
	aC = 0
	h = l2
	i = aC
	j = aC
	k = e
	g = aC
	l = Sm
	n = c
	o = mf
	p = aC
	q = aC
	r = aC
	s = aC
	t = aC
	u = aC
	v = aC
	w = aC
	x = aC
	y = aC
	z = aC
	A = aC
	B = aC
	C = aC
	D = aC
	E = aC
	F = aC
	G = aC
	H = aC
	I = aC
	J = aC
	K = aC
	L = aC
	N = aC
	O = aC
	P = aC
	Q = aC
	R = aC
	S = aC
	T = aC
	U = do
	V = ab
	W = f
	X = b5
	Y = b4
	Z = bL
	aa = bE
	goto a
b7:
	vy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = vy
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ag
	vz = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < vz {
		goto b8
	}
	vA = vz + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = vA
	if vA != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
b8:
	ac = m.Env.PySet_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ac
	if ac != 0 {
		goto hG
	}
	aA = 0
	h = l2
	i = aA
	j = aA
	k = e
	g = aA
	l = 134
	n = c
	o = aA
	p = vy
	q = aA
	r = aA
	s = aA
	t = aA
	u = aA
	v = aA
	w = aA
	x = aA
	y = aA
	z = aA
	A = aA
	B = aA
	C = aA
	D = aA
	E = aA
	F = aA
	G = aA
	H = aA
	I = aA
	J = aA
	K = aA
	L = aA
	N = aA
	O = aA
	P = aA
	Q = aA
	R = aA
	S = aA
	T = aA
	U = ag
	V = ab
	W = f
	X = b5
	Y = b4
	Z = bL
	aa = bE
	goto a
hF:
	mg = m.Env.PySet_New(m, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mg
	if mg != 0 {
		ag = mg
		goto b7
	}
	Sm = 133
	goto b6
hG:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	UG = m.G5
	vB = *(*int32)(unsafe.Add(a, uint32(UG)))
	if 1073741823 < vB {
		goto hH
	}
	UH = m.G5
	*(*int32)(unsafe.Add(a, uint32(UH))) = vB + 1
hH:
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = hY
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hY
	UI = m.G1
	UJ = *(*int32)(unsafe.Add(a, uint32(UI)+uint32(_consts[79])))
	vC = Fn8623(m, UJ, b+132, -2147483647, hY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = vC
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if hZ == hY {
		dU = vC
		goto hI
	}
	vD = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < vD {
		goto b9
	}
	vE = vD + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = vE
	if vE != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, hZ)
	a = m.M
b9:
	UK = *(*int32)(unsafe.Add(a, uint32(b)+204))
	dU = UK
hI:
	mh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mh
	UL = m.G5
	vF = 137
	if dU == mh {
		u0 = UL
		goto aP
	}
	vG = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	UM = m.G37
	if vG == UM {
		goto hJ
	}
	UN = m.G32
	if vG != UN {
		goto hK
	}
hJ:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dU
	vH = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < vH {
		goto hL
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = vH + 1
hL:
	vI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = vI
	mj = vI
hM:
	mk = *(*int32)(unsafe.Add(a, uint32(b)+204))
	vK = *(*int32)(unsafe.Add(a, uint32(mk)))
	if 1073741823 < vK {
		goto ca
	}
	vL = vK + -1
	*(*int32)(unsafe.Add(a, uint32(mk))) = vL
	if vL != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, mk)
	a = m.M
ca:
	aB = b + 132
	h0 = b + 128 | 4
	vM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = vM
	UR = m.G5
	vN = vM
	an = UR
	ah = b5
	ai = b4
	bz = bL
	bY = bE
hN:
	ad = vN
aQ:
	fz = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if mj != 0 {
		goto hO
	}
	US = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	UT = m.G37
	vO = *(*int32)(unsafe.Add(a, uint32(fz)+8))
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if US != UT {
		goto hP
	}
	if vO <= h1 {
		goto u
	}
	UU = *(*int32)(unsafe.Add(a, uint32(fz)+12))
	ml = *(*int32)(unsafe.Add(a, uint32(UU+h1<<2)))
	vP = *(*int32)(unsafe.Add(a, uint32(ml)))
	if vP < 1073741824 {
		mn = ml
		vR = vP
		goto cb
	}
	h2 = ml
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = h2
	UV = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = UV + 1
	aw = h2
hQ:
	if ad == 0 {
		goto aR
	}
	PX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < PX {
		goto aR
	}
	PY = PX + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = PY
	if PY != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aR:
	PZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = PZ
	P0 = m.G1
	akZ = *(*int32)(unsafe.Add(a, uint32(P0)+uint32(_consts[75])))
	uf = *(*int32)(unsafe.Add(a, uint32(P0)+uint32(_consts[80])))
	ak0 = *(*int32)(unsafe.Add(a, uint32(uf)+12))
	ha = m.Env.X_PyDict_GetItem_KnownHash(m, akZ, uf, ak0)
	a = m.M
	if ha == PZ {
		goto hR
	}
	P1 = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < P1 {
		goto hS
	}
	*(*int32)(unsafe.Add(a, uint32(ha))) = P1 + 1
hS:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ha
	eI = ha
hT:
	ak4 = m.G12
	if eI == ak4 {
		goto cd
	}
	ak5 = m.G11
	if eI == ak5 {
		goto cd
	}
	ak6 = m.G5
	if eI != ak6 {
		goto hU
	}
cd:
	ak7 = m.G12
	lD = eI
	P5 = base.B2i32(eI != ak7)
hV:
	P6 = *(*int32)(unsafe.Add(a, uint32(lD)))
	if 1073741823 < P6 {
		goto ce
	}
	P7 = P6 + -1
	*(*int32)(unsafe.Add(a, uint32(lD))) = P7
	if P7 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, lD)
	a = m.M
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	if P5 != 0 {
		ad = aw
		goto aQ
	}
	P8 = m.G1
	ak9 = *(*int32)(unsafe.Add(a, uint32(P8)+uint32(_consts[75])))
	uh = *(*int32)(unsafe.Add(a, uint32(P8)+uint32(_consts[81])))
	ala = *(*int32)(unsafe.Add(a, uint32(uh)+12))
	hb = m.Env.X_PyDict_GetItem_KnownHash(m, ak9, uh, ala)
	a = m.M
	if hb == 0 {
		goto hW
	}
	P9 = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < P9 {
		goto hX
	}
	*(*int32)(unsafe.Add(a, uint32(hb))) = P9 + 1
hX:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = hb
	Qb = hb
hY:
	Qc = m.Env.PyObject_IsSubclass(m, aw, Qb)
	a = m.M
	if Qc == -1 {
		goto cf
	}
	uj = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Qd = *(*int32)(unsafe.Add(a, uint32(uj)))
	if 1073741823 < Qd {
		goto cg
	}
	Qe = Qd + -1
	*(*int32)(unsafe.Add(a, uint32(uj))) = Qe
	if Qe != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, uj)
	a = m.M
cg:
	Qf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Qf
	if Qc == Qf {
		ad = aw
		goto aQ
	}
	Qg = m.G1
	ale = *(*int32)(unsafe.Add(a, uint32(Qg)+uint32(_consts[75])))
	uk = *(*int32)(unsafe.Add(a, uint32(Qg)+uint32(_consts[81])))
	alf = *(*int32)(unsafe.Add(a, uint32(uk)+12))
	hc = m.Env.X_PyDict_GetItem_KnownHash(m, ale, uk, alf)
	a = m.M
	if hc == 0 {
		goto hZ
	}
	Qh = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < Qh {
		goto h0
	}
	*(*int32)(unsafe.Add(a, uint32(hc))) = Qh + 1
h0:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = hc
	Qj = hc
h1:
	lE = 0
	Qk = Fn8785(m, aw, Qj)
	a = m.M
	if lE <= Qk {
		goto h2
	}
	eN = 138
	eO = lE
j:
	uX = 0
	R6 = uX
	R7 = eN
	R8 = uX
	R9 = uX
	Sa = eO
h3:
	fw = 0
	Sb = fw
	Sc = R6
	Sd = R7
	Se = R8
	Sf = R9
	Sg = Sa
	Sh = fw
	Si = fw
	Sj = fw
	Sk = fw
	Sl = fw
h4:
	a0 = 0
	cR = Sb
	cS = aw
	cT = Sc
	cU = Sd
	cV = Se
	cW = Sf
	cX = Sg
	cY = Sh
	cZ = Si
	c0 = Sj
	c1 = Sk
	c2 = Sl
	c3 = a0
	c4 = a0
	c5 = a0
	c6 = a0
	c7 = a0
	c8 = a0
	c9 = a0
	da = a0
	db = a0
	dc = a0
	dd = a0
	de = a0
	df = a0
	dg = a0
	dh = a0
	di = a0
	dj = a0
	dk = a0
	dl = a0
	dm = a0
	dn = a0
f:
	h = l2
	i = cR
	j = cS
	k = e
	g = cT
	l = cU
	n = c
	o = cV
	p = cW
	q = cX
	r = cY
	s = cZ
	t = c0
	u = c1
	v = c2
	w = c3
	x = c4
	y = c5
	z = c6
	A = c7
	B = c8
	C = c9
	D = da
	E = db
	F = dc
	G = dd
	H = de
	I = df
	J = dg
	K = dh
	L = di
	N = dj
	O = dk
	P = dl
	Q = dm
	R = dn
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = bz
	aa = bY
	goto a
aP:
	aE = 0
	h = l2
	i = mh
	j = aE
	k = e
	g = aE
	l = vF
	n = c
	o = aE
	p = aE
	q = aE
	r = aE
	s = aE
	t = aE
	u = aE
	v = aE
	w = aE
	x = aE
	y = aE
	z = aE
	A = aE
	B = aE
	C = aE
	D = aE
	E = aE
	F = aE
	G = aE
	H = aE
	I = aE
	J = aE
	K = aE
	L = aE
	N = aE
	O = aE
	P = aE
	Q = aE
	R = aE
	S = u0
	T = ac
	U = ag
	V = ab
	W = f
	X = b5
	Y = b4
	Z = bL
	aa = bE
	goto a
hK:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = -1
	mi = m.Env.PyObject_GetIter(m, dU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mi
	UO = m.G5
	if mi == 0 {
		u0 = UO
		goto aP
	}
	UP = *(*int32)(unsafe.Add(a, uint32(mi)+4))
	vJ = *(*int32)(unsafe.Add(a, uint32(UP)+112))
	UQ = m.G5
	if vJ == 0 {
		u0 = UQ
		goto aP
	}
	mj = vJ
	goto hM
aS:
	uZ = 0
	R6 = uZ
	R7 = 138
	R8 = uZ
	R9 = uY
	Sa = uZ
	goto h3
aT:
	R5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = R5
	uY = R5
	goto aS
ch:
	uY = 0
	goto aS
cf:
	cQ = 0
	Sb = cQ
	Sc = cQ
	Sd = 138
	Se = cQ
	Sf = cQ
	Sg = cQ
	Sh = cQ
	Si = cQ
	Sj = cQ
	Sk = cQ
	Sl = 0
	goto h4
aU:
	eN = 139
	eO = uW
	goto j
ci:
	eN = 140
	eO = R4
	goto j
cj:
	aK = 0
	h = l2
	i = aK
	j = aw
	k = e
	g = aK
	l = 141
	n = c
	o = aK
	p = aK
	q = R3
	r = aK
	s = aK
	t = aK
	u = aK
	v = aK
	w = aK
	x = aK
	y = aK
	z = aK
	A = aK
	B = aK
	C = aK
	D = aK
	E = aK
	F = aK
	G = aK
	H = aK
	I = aK
	J = aK
	K = aK
	L = aK
	N = aK
	O = aK
	P = aK
	Q = aK
	R = aK
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = bz
	aa = dR
	goto a
ck:
	aJ = 0
	h = l2
	i = aJ
	j = aw
	k = e
	g = aJ
	l = 142
	n = c
	o = aJ
	p = aJ
	q = eM
	r = aJ
	s = aJ
	t = aJ
	u = aJ
	v = aJ
	w = aJ
	x = aJ
	y = aJ
	z = aJ
	A = aJ
	B = aJ
	C = aJ
	D = aJ
	E = aJ
	F = aJ
	G = aJ
	H = aJ
	I = aJ
	J = aJ
	K = aJ
	L = aJ
	N = aJ
	O = aJ
	P = aJ
	Q = aJ
	R = aJ
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = fv
	aa = dR
	goto a
cl:
	aI = 0
	h = l2
	i = aI
	j = aw
	k = e
	g = aI
	l = 143
	n = c
	o = aI
	p = aI
	q = eM
	r = aI
	s = aI
	t = aI
	u = aI
	v = aI
	w = aI
	x = aI
	y = aI
	z = aI
	A = aI
	B = aI
	C = aI
	D = aI
	E = aI
	F = aI
	G = aI
	H = aI
	I = aI
	J = aI
	K = aI
	L = aI
	N = aI
	O = aI
	P = aI
	Q = aI
	R = aI
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = lQ
	Z = fv
	aa = dR
	goto a
cm:
	aH = 0
	h = l2
	i = aH
	j = aw
	k = e
	g = aH
	l = R2
	n = c
	o = aH
	p = aH
	q = eM
	r = aH
	s = aH
	t = aH
	u = aH
	v = aH
	w = aH
	x = aH
	y = aH
	z = aH
	A = aH
	B = aH
	C = aH
	D = aH
	E = aH
	F = aH
	G = aH
	H = aH
	I = aH
	J = aH
	K = aH
	L = aH
	N = aH
	O = aH
	P = aH
	Q = aH
	R = aH
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = uR
	Y = lQ
	Z = fv
	aa = dR
	goto a
cn:
	R2 = 144
	goto cm
h5:
	R2 = 145
	goto cm
h6:
	Qo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Qo
	Qp = m.G1
	alj = *(*int32)(unsafe.Add(a, uint32(Qp)+uint32(_consts[75])))
	un = *(*int32)(unsafe.Add(a, uint32(Qp)+uint32(_consts[82])))
	alk = *(*int32)(unsafe.Add(a, uint32(un)+12))
	lF = m.Env.X_PyDict_GetItem_KnownHash(m, alj, un, alk)
	a = m.M
	if lF == Qo {
		goto h7
	}
	Qq = *(*int32)(unsafe.Add(a, uint32(lF)))
	if 1073741823 < Qq {
		goto h8
	}
	*(*int32)(unsafe.Add(a, uint32(lF))) = Qq + 1
h8:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = lF
h9:
	alo = m.G1
	Qu = *(*int32)(unsafe.Add(a, uint32(alo)+uint32(_consts[83])))
	alp = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	Qv = *(*int32)(unsafe.Add(a, uint32(alp)+72))
	if Qv == 0 {
		goto ia
	}
	alq = m.T0[Qv].(func(*base.Module, int32, int32) int32)(m, aw, Qu)
	a = m.M
	eJ = alq
ib:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eJ
	if eJ == 0 {
		uW = lE
		goto aU
	}
	uo = *(*int32)(unsafe.Add(a, uint32(b)+188))
	als = *(*int32)(unsafe.Add(a, uint32(uo)+4))
	alt = m.G22
	if als != alt {
		lG = -2147483647
		lH = aB
		goto aV
	}
	up = *(*int32)(unsafe.Add(a, uint32(uo)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = up
	uq = *(*int32)(unsafe.Add(a, uint32(uo)+8))
	Qw = *(*int32)(unsafe.Add(a, uint32(up)))
	if 1073741823 < Qw {
		goto ic
	}
	*(*int32)(unsafe.Add(a, uint32(up))) = Qw + 1
ic:
	Qx = *(*int32)(unsafe.Add(a, uint32(uq)))
	if 1073741823 < Qx {
		goto id
	}
	*(*int32)(unsafe.Add(a, uint32(uq))) = Qx + 1
id:
	ur = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = uq
	us = 2
	ut = b + 128
	Qy = *(*int32)(unsafe.Add(a, uint32(ur)))
	if 1073741823 < Qy {
		lG = us
		lH = ut
		goto aV
	}
	Qz = Qy + -1
	*(*int32)(unsafe.Add(a, uint32(ur))) = Qz
	if Qz != 0 {
		lG = us
		lH = ut
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ur)
	a = m.M
	lG = us
	lH = ut
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eJ
	alu = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = alu
	alv = *(*int32)(unsafe.Add(a, uint32(b)+188))
	QA = 0
	alw = Fn8623(m, alv, lH, lG, QA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = alw
	lI = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if lI == QA {
		goto aW
	}
	QB = *(*int32)(unsafe.Add(a, uint32(lI)))
	if 1073741823 < QB {
		goto aW
	}
	QC = QB + -1
	*(*int32)(unsafe.Add(a, uint32(lI))) = QC
	if QC != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, lI)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	QD = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < QD {
		goto co
	}
	QE = QD + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = QE
	if QE != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
co:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	uu = *(*int32)(unsafe.Add(a, uint32(b)+188))
	QF = *(*int32)(unsafe.Add(a, uint32(uu)))
	if 1073741823 < QF {
		goto cp
	}
	QG = QF + -1
	*(*int32)(unsafe.Add(a, uint32(uu))) = QG
	if QG != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, uu)
	a = m.M
cp:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fs
	QH = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if QH == fs {
		uW = fs
		goto aU
	}
	alx = m.G1
	QI = Fn8795(m, alx+873244, c, QH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = QI
	if QI == 0 {
		uW = fs
		goto aU
	}
	uv = *(*int32)(unsafe.Add(a, uint32(b)+204))
	QJ = *(*int32)(unsafe.Add(a, uint32(uv)))
	if 1073741823 < QJ {
		goto cq
	}
	QK = QJ + -1
	*(*int32)(unsafe.Add(a, uint32(uv))) = QK
	if QK != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, uv)
	a = m.M
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	uw = *(*int32)(unsafe.Add(a, uint32(b)+188))
	QL = *(*int32)(unsafe.Add(a, uint32(uw)))
	if 1073741823 < QL {
		goto cr
	}
	QM = QL + -1
	*(*int32)(unsafe.Add(a, uint32(uw))) = QM
	if QM != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, uw)
	a = m.M
cr:
	ux = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ux
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ux
	QN = m.G1
	aly = *(*int32)(unsafe.Add(a, uint32(QN)+uint32(_consts[75])))
	uy = *(*int32)(unsafe.Add(a, uint32(QN)+uint32(_consts[84])))
	alz = *(*int32)(unsafe.Add(a, uint32(uy)+12))
	hd = m.Env.X_PyDict_GetItem_KnownHash(m, aly, uy, alz)
	a = m.M
	if hd == ux {
		goto ie
	}
	QO = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < QO {
		goto ig
	}
	*(*int32)(unsafe.Add(a, uint32(hd))) = QO + 1
ig:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hd
	eK = hd
ih:
	alD = m.G1
	QR = *(*int32)(unsafe.Add(a, uint32(alD)+uint32(_consts[85])))
	alE = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	QS = *(*int32)(unsafe.Add(a, uint32(alE)+72))
	if QS == 0 {
		goto ii
	}
	alF = m.T0[QS].(func(*base.Module, int32, int32) int32)(m, aw, QR)
	a = m.M
	uA = alF
ij:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = uA
	if uA == 0 {
		R4 = fs
		goto ci
	}
	alH = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	alI = m.G22
	if alH == alI {
		goto ik
	}
	alJ = *(*int32)(unsafe.Add(a, uint32(b)+184))
	eL = alJ
	lJ = -2147483646
	lK = aB
aX:
	alK = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = alK
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bY
	alL = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = alL
	QX = 0
	alM = Fn8623(m, eL, lK, lJ, QX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = alM
	lL = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if lL == QX {
		goto aY
	}
	QY = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < QY {
		goto aY
	}
	QZ = QY + -1
	*(*int32)(unsafe.Add(a, uint32(lL))) = QZ
	if QZ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, lL)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	uE = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Q0 = *(*int32)(unsafe.Add(a, uint32(uE)))
	if 1073741823 < Q0 {
		goto cs
	}
	Q1 = Q0 + -1
	*(*int32)(unsafe.Add(a, uint32(uE))) = Q1
	if Q1 != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, uE)
	a = m.M
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	Q2 = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < Q2 {
		goto ct
	}
	Q3 = Q2 + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = Q3
	if Q3 != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
ct:
	he = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = he
	dR = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if dR == he {
		R4 = he
		goto ci
	}
	Q4 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < Q4 {
		goto cu
	}
	Q5 = Q4 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = Q5
	if Q5 != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
cu:
	uF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = uF
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = uF
	Q6 = m.G1
	alN = *(*int32)(unsafe.Add(a, uint32(Q6)+uint32(_consts[75])))
	uG = *(*int32)(unsafe.Add(a, uint32(Q6)+uint32(_consts[86])))
	alO = *(*int32)(unsafe.Add(a, uint32(uG)+12))
	lM = m.Env.X_PyDict_GetItem_KnownHash(m, alN, uG, alO)
	a = m.M
	if lM == uF {
		goto il
	}
	Q7 = *(*int32)(unsafe.Add(a, uint32(lM)))
	if 1073741823 < Q7 {
		goto im
	}
	*(*int32)(unsafe.Add(a, uint32(lM))) = Q7 + 1
im:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = lM
in:
	alS = m.G1
	Rc = *(*int32)(unsafe.Add(a, uint32(alS)+uint32(_consts[87])))
	alT = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	Rd = *(*int32)(unsafe.Add(a, uint32(alT)+72))
	if Rd == 0 {
		goto io
	}
	alU = m.T0[Rd].(func(*base.Module, int32, int32) int32)(m, aw, Rc)
	a = m.M
	uH = alU
ip:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = uH
	if uH == 0 {
		R3 = he
		goto cj
	}
	uI = *(*int32)(unsafe.Add(a, uint32(b)+192))
	alW = *(*int32)(unsafe.Add(a, uint32(uI)+4))
	alX = m.G22
	if alW == alX {
		goto iq
	}
	alY = *(*int32)(unsafe.Add(a, uint32(b)+184))
	dS = alY
	lN = -2147483646
	lO = aB
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bz
	alZ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = alZ
	al0 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Ri = 0
	al1 = Fn8623(m, al0, lO, lN, Ri)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = al1
	if dS == Ri {
		goto a0
	}
	Rj = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < Rj {
		goto a0
	}
	Rk = Rj + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = Rk
	if Rk != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	uN = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Rl = *(*int32)(unsafe.Add(a, uint32(uN)))
	if 1073741823 < Rl {
		goto cv
	}
	Rm = Rl + -1
	*(*int32)(unsafe.Add(a, uint32(uN))) = Rm
	if Rm != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, uN)
	a = m.M
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	uO = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Rn = *(*int32)(unsafe.Add(a, uint32(uO)))
	if 1073741823 < Rn {
		goto cw
	}
	Ro = Rn + -1
	*(*int32)(unsafe.Add(a, uint32(uO))) = Ro
	if Ro != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, uO)
	a = m.M
cw:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eM
	fv = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if fv == eM {
		R3 = eM
		goto cj
	}
	Rp = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < Rp {
		goto cx
	}
	Rq = Rp + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = Rq
	if Rq != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
cx:
	Rr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Rr
	al2 = m.G1
	Rs = *(*int32)(unsafe.Add(a, uint32(al2)+uint32(_consts[88])))
	al3 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	Rt = *(*int32)(unsafe.Add(a, uint32(al3)+72))
	if Rt == Rr {
		goto ir
	}
	al4 = m.T0[Rt].(func(*base.Module, int32, int32) int32)(m, aw, Rs)
	a = m.M
	lP = al4
is:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = lP
	if lP == 0 {
		goto ck
	}
	Ru = Fn8788(m, ai, lP, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Ru
	if Ru == 0 {
		goto ck
	}
	uP = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Rv = *(*int32)(unsafe.Add(a, uint32(uP)))
	if 1073741823 < Rv {
		goto cy
	}
	Rw = Rv + -1
	*(*int32)(unsafe.Add(a, uint32(uP))) = Rw
	if Rw != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, uP)
	a = m.M
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Rx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < Rx {
		goto cz
	}
	Ry = Rx + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = Ry
	if Ry != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
cz:
	Rz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Rz
	al6 = m.G1
	RA = *(*int32)(unsafe.Add(a, uint32(al6)+uint32(_consts[89])))
	al7 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	RB = *(*int32)(unsafe.Add(a, uint32(al7)+72))
	if RB == Rz {
		goto it
	}
	al8 = m.T0[RB].(func(*base.Module, int32, int32) int32)(m, aw, RA)
	a = m.M
	lR = al8
iu:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = lR
	if lR == 0 {
		goto cl
	}
	RC = Fn8788(m, ah, lR, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = RC
	if RC == 0 {
		goto cl
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	RD = *(*int32)(unsafe.Add(a, uint32(uQ)))
	if 1073741823 < RD {
		goto cA
	}
	RE = RD + -1
	*(*int32)(unsafe.Add(a, uint32(uQ))) = RE
	if RE != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, uQ)
	a = m.M
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	uR = *(*int32)(unsafe.Add(a, uint32(b)+188))
	RF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < RF {
		goto cB
	}
	RG = RF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = RG
	if RG != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
cB:
	RH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = RH
	ama = m.G1
	RI = *(*int32)(unsafe.Add(a, uint32(ama)+uint32(_consts[90])))
	amb = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	RJ = *(*int32)(unsafe.Add(a, uint32(amb)+72))
	if RJ == RH {
		goto iv
	}
	amc = m.T0[RJ].(func(*base.Module, int32, int32) int32)(m, aw, RI)
	a = m.M
	lS = amc
iw:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = lS
	if lS == 0 {
		goto cn
	}
	ame = m.G1
	RK = Fn8795(m, ame+873244, ab, lS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = RK
	if RK == 0 {
		goto cn
	}
	uS = *(*int32)(unsafe.Add(a, uint32(b)+188))
	RL = *(*int32)(unsafe.Add(a, uint32(uS)))
	if 1073741823 < RL {
		goto cC
	}
	RM = RL + -1
	*(*int32)(unsafe.Add(a, uint32(uS))) = RM
	if RM != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, uS)
	a = m.M
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	uT = *(*int32)(unsafe.Add(a, uint32(b)+192))
	RN = *(*int32)(unsafe.Add(a, uint32(uT)))
	if 1073741823 < RN {
		goto cD
	}
	RO = RN + -1
	*(*int32)(unsafe.Add(a, uint32(uT))) = RO
	if RO != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, uT)
	a = m.M
cD:
	RP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = RP
	amf = m.G1
	RQ = *(*int32)(unsafe.Add(a, uint32(amf)+uint32(_consts[91])))
	amg = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	RR = *(*int32)(unsafe.Add(a, uint32(amg)+72))
	if RR == RP {
		goto ix
	}
	amh = m.T0[RR].(func(*base.Module, int32, int32) int32)(m, aw, RQ)
	a = m.M
	lT = amh
iy:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = lT
	if lT == 0 {
		goto cE
	}
	amj = m.G1
	RS = Fn8795(m, amj+873264, ac, lT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = RS
	if RS == 0 {
		goto cE
	}
	uU = *(*int32)(unsafe.Add(a, uint32(b)+192))
	RT = *(*int32)(unsafe.Add(a, uint32(uU)))
	if 1073741823 < RT {
		goto cF
	}
	RU = RT + -1
	*(*int32)(unsafe.Add(a, uint32(uU))) = RU
	if RU != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, uU)
	a = m.M
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	uV = *(*int32)(unsafe.Add(a, uint32(b)+188))
	RV = *(*int32)(unsafe.Add(a, uint32(uV)))
	if 1073741823 < RV {
		goto cG
	}
	RW = RV + -1
	*(*int32)(unsafe.Add(a, uint32(uV))) = RW
	if RW != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, uV)
	a = m.M
cG:
	RX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = RX
	amk = m.G1
	RY = *(*int32)(unsafe.Add(a, uint32(amk)+uint32(_consts[92])))
	aml = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	RZ = *(*int32)(unsafe.Add(a, uint32(aml)+72))
	if RZ == RX {
		goto iz
	}
	amm = m.T0[RZ].(func(*base.Module, int32, int32) int32)(m, aw, RY)
	a = m.M
	lU = amm
iA:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = lU
	if lU != 0 {
		goto iB
	}
	aG = 0
	h = l2
	i = aG
	j = aw
	k = e
	g = aG
	l = 146
	n = c
	o = aG
	p = aG
	q = eM
	r = aG
	s = aG
	t = aG
	u = aG
	v = aG
	w = aG
	x = aG
	y = aG
	z = aG
	A = aG
	B = aG
	C = aG
	D = aG
	E = aG
	F = aG
	G = aG
	H = aG
	I = aG
	J = aG
	K = aG
	L = aG
	N = aG
	O = aG
	P = aG
	Q = aG
	R = aG
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = uR
	Y = lQ
	Z = fv
	aa = dR
	goto a
cH:
	aQ = 0
	cR = aQ
	cS = ad
	cT = PS
	cU = PT
	cV = PU
	cW = PV
	cX = PW
	cY = aQ
	cZ = aQ
	c0 = aQ
	c1 = aQ
	c2 = aQ
	c3 = aQ
	c4 = aQ
	c5 = aQ
	c6 = aQ
	c7 = aQ
	c8 = aQ
	c9 = aQ
	da = aQ
	db = aQ
	dc = aQ
	dd = aQ
	de = aQ
	df = aQ
	dg = aQ
	dh = aQ
	di = aQ
	dj = aQ
	dk = aQ
	dl = aQ
	dm = aQ
	dn = aQ
	goto f
u:
	mp = *(*int32)(unsafe.Add(a, uint32(b)+200))
	vT = *(*int32)(unsafe.Add(a, uint32(mp)))
	if 1073741823 < vT {
		goto cI
	}
	vU = vT + -1
	*(*int32)(unsafe.Add(a, uint32(mp))) = vU
	if vU != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, mp)
	a = m.M
cI:
	vV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = vV
	UZ = m.G1
	U0 = *(*int32)(unsafe.Add(a, uint32(UZ)+uint32(_consts[93])))
	U1 = m.Env.PyDict_Pop(m, l5, U0, b+128)
	a = m.M
	if U1 != 0 {
		goto iC
	}
	U2 = m.G12
	vW = *(*int32)(unsafe.Add(a, uint32(U2)))
	if 1073741823 < vW {
		goto iD
	}
	U3 = m.G12
	*(*int32)(unsafe.Add(a, uint32(U3))) = vW + 1
iD:
	U4 = m.G12
	af = U4
iE:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eP
	vX = m.Env.PySet_New(m, eP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = vX
	if vX != 0 {
		goto iF
	}
	g8 = 149
	g9 = eP
v:
	aO = 0
	cR = aO
	cS = ad
	cT = aO
	cU = g8
	cV = aO
	cW = aO
	cX = aO
	cY = g9
	cZ = aO
	c0 = aO
	c1 = aO
	c2 = aO
	c3 = aO
	c4 = aO
	c5 = aO
	c6 = aO
	c7 = aO
	c8 = aO
	c9 = aO
	da = aO
	db = aO
	dc = aO
	dd = aO
	de = aO
	df = aO
	dg = aO
	dh = aO
	di = aO
	dj = aO
	dk = aO
	dl = aO
	dm = aO
	dn = af
	goto f
hO:
	mo = m.T0[mj].(func(*base.Module, int32) int32)(m, fz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = mo
	if mo != 0 {
		aw = mo
		goto hQ
	}
	vS = m.Env.PyErr_Occurred(m)
	a = m.M
	if vS == 0 {
		goto u
	}
	UW = m.G27
	UX = *(*int32)(unsafe.Add(a, uint32(UW)))
	UY = Fn8661(m, vS, UX)
	a = m.M
	if UY != 0 {
		goto iG
	}
	h3 = 0
	PS = h3
	PT = vF
	PU = h3
	PV = h3
	PW = h3
	goto cH
cb:
	*(*int32)(unsafe.Add(a, uint32(mn))) = vR + 1
	h2 = mn
	goto cc
hP:
	if vO <= h1 {
		goto u
	}
	mm = *(*int32)(unsafe.Add(a, uint32(fz+h1<<2+16)))
	vQ = *(*int32)(unsafe.Add(a, uint32(mm)))
	if 1073741823 < vQ {
		h2 = mm
		goto cc
	}
	mn = mm
	vR = vQ
	goto cb
iG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
iC:
	mq = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mq
	if mq != 0 {
		af = mq
		goto iE
	}
	mr = 0
	PS = mr
	PT = 148
	PU = mr
	PV = mr
	PW = vV
	goto cH
iF:
	dV = m.Env.PyObject_Dir(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dV
	ms = 151
	if dV == 0 {
		g8 = ms
		g9 = eP
		goto v
	}
	vY = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	U5 = m.G37
	if vY == U5 {
		goto iH
	}
	U6 = m.G32
	if vY != U6 {
		goto iI
	}
iH:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dV
	vZ = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < vZ {
		goto iJ
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = vZ + 1
iJ:
	v0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = v0
	mu = v0
iK:
	mv = *(*int32)(unsafe.Add(a, uint32(b)+188))
	v2 = *(*int32)(unsafe.Add(a, uint32(mv)))
	if 1073741823 < v2 {
		goto cJ
	}
	v3 = v2 + -1
	*(*int32)(unsafe.Add(a, uint32(mv))) = v3
	if v3 != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, mv)
	a = m.M
cJ:
	v4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = v4
	bM = v4
cK:
	fA = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if mu != 0 {
		goto iL
	}
	U8 = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	U9 = m.G37
	v5 = *(*int32)(unsafe.Add(a, uint32(fA)+8))
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if U8 != U9 {
		goto iM
	}
	if v5 <= h4 {
		goto w
	}
	Va = *(*int32)(unsafe.Add(a, uint32(fA)+12))
	mw = *(*int32)(unsafe.Add(a, uint32(Va+h4<<2)))
	v6 = *(*int32)(unsafe.Add(a, uint32(mw)))
	if v6 < 1073741824 {
		my = mw
		v8 = v6
		goto cL
	}
	h5 = mw
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = h5
	Vb = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = Vb + 1
	br = h5
iN:
	if bM == 0 {
		goto a1
	}
	Po = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < Po {
		goto a1
	}
	Pp = Po + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = Pp
	if Pp != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = br
	Pq = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < Pq {
		Pr = br
		goto iO
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = Pq + 1
	akF = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Pr = akF
iO:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Pr
	Ps = m.G1
	akG = *(*int32)(unsafe.Add(a, uint32(Ps)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = akG
	akH = *(*int32)(unsafe.Add(a, uint32(Ps)+uint32(_consts[95])))
	Pt = 0
	Pu = m.Env.PyObject_VectorcallMethod(m, akH, b+128, int32(-2147483646), Pt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Pu
	ly = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if ly == Pt {
		dO = Pu
		goto iP
	}
	Pv = *(*int32)(unsafe.Add(a, uint32(ly)))
	if 1073741823 < Pv {
		goto cN
	}
	Pw = Pv + -1
	*(*int32)(unsafe.Add(a, uint32(ly))) = Pw
	if Pw != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, ly)
	a = m.M
cN:
	akI = *(*int32)(unsafe.Add(a, uint32(b)+188))
	dO = akI
iP:
	Px = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Px
	lz = 152
	if dO == Px {
		dQ = br
		eH = lz
		goto o
	}
	akJ = m.G12
	if dO == akJ {
		goto cO
	}
	akK = m.G11
	if dO == akK {
		goto cO
	}
	akL = m.G5
	if dO != akL {
		goto iQ
	}
cO:
	akM = m.G12
	lA = dO
	Pz = base.B2i32(dO != akM)
iR:
	PA = *(*int32)(unsafe.Add(a, uint32(lA)))
	if 1073741823 < PA {
		goto cP
	}
	PB = PA + -1
	*(*int32)(unsafe.Add(a, uint32(lA))) = PB
	if PB != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, lA)
	a = m.M
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	if Pz != 0 {
		goto iS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = br
	PC = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < PC {
		PD = br
		goto iT
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = PC + 1
	akO = *(*int32)(unsafe.Add(a, uint32(b)+204))
	PD = akO
iT:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = PD
	PE = m.G1
	akP = *(*int32)(unsafe.Add(a, uint32(PE)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = akP
	akQ = *(*int32)(unsafe.Add(a, uint32(PE)+uint32(_consts[96])))
	PF = 0
	PG = m.Env.PyObject_VectorcallMethod(m, akQ, b+128, int32(-2147483646), PF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = PG
	lB = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if lB == PF {
		dP = PG
		goto iU
	}
	PH = *(*int32)(unsafe.Add(a, uint32(lB)))
	if 1073741823 < PH {
		goto cQ
	}
	PI = PH + -1
	*(*int32)(unsafe.Add(a, uint32(lB))) = PI
	if PI != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, lB)
	a = m.M
cQ:
	akR = *(*int32)(unsafe.Add(a, uint32(b)+188))
	dP = akR
iU:
	PJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = PJ
	if dP == PJ {
		dQ = br
		eH = lz
		goto o
	}
	akS = m.G12
	if dP == akS {
		goto cR
	}
	akT = m.G11
	if dP == akT {
		goto cR
	}
	akU = m.G5
	if dP != akU {
		goto iV
	}
cR:
	akV = m.G12
	lC = dP
	PL = base.B2i32(dP != akV)
iW:
	PM = *(*int32)(unsafe.Add(a, uint32(lC)))
	if 1073741823 < PM {
		goto cS
	}
	PN = PM + -1
	*(*int32)(unsafe.Add(a, uint32(lC))) = PN
	if PN != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, lC)
	a = m.M
cS:
	PO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = PO
	if PL == PO {
		bM = br
		goto cK
	}
iS:
	akX = *(*int32)(unsafe.Add(a, uint32(b)+200))
	akY = m.Env.PySet_Add(m, akX, br)
	a = m.M
	if akY == 0 {
		bM = br
		goto cK
	}
	dQ = br
	eH = 150
o:
	PP = 0
	PQ = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < PQ {
		goto cT
	}
	PR = PQ + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = PR
	if PR != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
	g8 = eH
	g9 = PP
	goto v
iI:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = -1
	mt = m.Env.PyObject_GetIter(m, dV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mt
	if mt == 0 {
		g8 = ms
		g9 = eP
		goto v
	}
	U7 = *(*int32)(unsafe.Add(a, uint32(mt)+4))
	v1 = *(*int32)(unsafe.Add(a, uint32(U7)+112))
	if v1 != 0 {
		mu = v1
		goto iK
	}
	aL = 0
	cR = aL
	cS = ad
	cT = aL
	cU = ms
	cV = aL
	cW = aL
	cX = aL
	cY = eP
	cZ = aL
	c0 = aL
	c1 = aL
	c2 = aL
	c3 = aL
	c4 = aL
	c5 = aL
	c6 = aL
	c7 = aL
	c8 = aL
	c9 = aL
	da = aL
	db = aL
	dc = aL
	dd = aL
	de = aL
	df = aL
	dg = aL
	dh = aL
	di = aL
	dj = aL
	dk = aL
	dl = aL
	dm = aL
	dn = af
	goto f
e:
	Fn8603(m, cP)
	a = m.M
	aM = 0
	cR = aM
	cS = ad
	cT = aM
	cU = 154
	cV = aM
	cW = aM
	cX = aM
	cY = aM
	cZ = aM
	c0 = aM
	c1 = aM
	c2 = aM
	c3 = aM
	c4 = aM
	c5 = aM
	c6 = aM
	c7 = aM
	c8 = aM
	c9 = aM
	da = aM
	db = aM
	dc = aM
	dd = aM
	de = aM
	df = aM
	dg = aM
	dh = aM
	di = aM
	dj = aM
	dk = aM
	dl = aM
	dm = al
	dn = af
	goto f
iX:
	g8 = wg
	g9 = 0
	goto v
k:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dp
	if dp == 0 {
		cP = fB
		goto e
	}
	wn = m.Env.PyNumber_And(m, dp, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = wn
	if wn == 0 {
		cP = fB
		goto e
	}
	mD = *(*int32)(unsafe.Add(a, uint32(b)+192))
	wo = *(*int32)(unsafe.Add(a, uint32(mD)))
	if 1073741823 < wo {
		goto cU
	}
	wp = wo + -1
	*(*int32)(unsafe.Add(a, uint32(mD))) = wp
	if wp != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, mD)
	a = m.M
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	fD = *(*int32)(unsafe.Add(a, uint32(b)+188))
	wq = *(*int32)(unsafe.Add(a, uint32(fD)+4))
	Vx = m.G37
	if wq == Vx {
		goto iY
	}
	Vy = m.G32
	if wq != Vy {
		goto iZ
	}
iY:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fD
	wr = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < wr {
		goto i0
	}
	*(*int32)(unsafe.Add(a, uint32(fD))) = wr + 1
i0:
	ws = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ws
	mG = ws
i1:
	mH = *(*int32)(unsafe.Add(a, uint32(b)+188))
	wu = *(*int32)(unsafe.Add(a, uint32(mH)))
	if 1073741823 < wu {
		goto cV
	}
	wv = wu + -1
	*(*int32)(unsafe.Add(a, uint32(mH))) = wv
	if wv != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, mH)
	a = m.M
cV:
	bN = 0
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	fE = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if mG != 0 {
		goto i2
	}
	VA = *(*int32)(unsafe.Add(a, uint32(fE)+4))
	VB = m.G37
	ww = *(*int32)(unsafe.Add(a, uint32(fE)+8))
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if VA != VB {
		goto i3
	}
	if ww <= h6 {
		goto x
	}
	VC = *(*int32)(unsafe.Add(a, uint32(fE)+12))
	mI = *(*int32)(unsafe.Add(a, uint32(VC+h6<<2)))
	wx = *(*int32)(unsafe.Add(a, uint32(mI)))
	if wx < 1073741824 {
		mK = mI
		wz = wx
		goto cW
	}
	h7 = mI
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = h7
	VD = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = VD + 1
	cl = h7
i4:
	if bN == 0 {
		goto a3
	}
	Pk = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < Pk {
		goto a3
	}
	Pl = Pk + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = Pl
	if Pl != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	akA = m.Env.PyDict_Pop(m, l5, cl, b+128)
	a = m.M
	if akA != 0 {
		goto i5
	}
	akB = m.G51
	akC = *(*int32)(unsafe.Add(a, uint32(akB)))
	m.Env.PyErr_SetObject(m, akC, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	cP = cl
	goto e
a4:
	Vq = m.G0
	fC = Vq - 16
	m.G0 = fC
	Vr = m.G1
	wi = *(*int32)(unsafe.Add(a, uint32(Vr)+uint32(_consts[97])))
	if wi != 0 {
		wk = wi
		goto i6
	}
	wj = 0
	Vs = m.G1
	Vt = Fn8800(m, Vs+873184)
	a = m.M
	if Vt < wj {
		wm = wj
		goto i7
	}
	Vu = m.G1
	Vv = *(*int32)(unsafe.Add(a, uint32(Vu)+uint32(_consts[97])))
	wk = Vv
i6:
	*(*int32)(unsafe.Add(a, uint32(fC)+12)) = l5
	wl = 0
	*(*int32)(unsafe.Add(a, uint32(fC)+8)) = wl
	Vw = Fn8623(m, wk, fC+12, -2147483647, wl)
	a = m.M
	wm = Vw
i7:
	m.G0 = fC + 16
	dp = wm
	goto k
i8:
	Vn = m.G1
	Vo = *(*int32)(unsafe.Add(a, uint32(Vn)+uint32(_consts[98])))
	Vp = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, l5, Vo)
	a = m.M
	dp = Vp
	goto k
i9:
	Vk = m.G1
	Vl = *(*int32)(unsafe.Add(a, uint32(Vk)+uint32(_consts[98])))
	Vm = m.T0[eQ].(func(*base.Module, int32, int32, int32) int32)(m, l5, Vl, 0)
	a = m.M
	dp = Vm
	goto k
ja:
	mC = 0
	Vj = m.T0[eQ].(func(*base.Module, int32, int32, int32, int32) int32)(m, l5, mC, mC, mC)
	a = m.M
	dp = Vj
	goto k
jb:
	wh = 0
	Vi = m.T0[eQ].(func(*base.Module, int32, int32, int32) int32)(m, l5, wh, wh)
	a = m.M
	dp = Vi
	goto k
jc:
	Vh = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, l5, 0)
	a = m.M
	dp = Vh
	goto k
jd:
	switch mB + -1 {
	case 0:
		goto i8
	default:
		goto a4
	case 2:
		goto i9
	}
je:
	wg = 151
	if bM == 0 {
		goto iX
	}
	dQ = bM
	eH = wg
	goto o
w:
	mA = *(*int32)(unsafe.Add(a, uint32(b)+192))
	wa = *(*int32)(unsafe.Add(a, uint32(mA)))
	if 1073741823 < wa {
		goto cY
	}
	wb = wa + -1
	*(*int32)(unsafe.Add(a, uint32(mA))) = wb
	if wb != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, mA)
	a = m.M
cY:
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fB
	if bM == fB {
		goto a5
	}
	wc = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < wc {
		goto a5
	}
	wd = wc + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = wd
	if wd != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
a5:
	al = *(*int32)(unsafe.Add(a, uint32(b)+200))
	we = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = we
	wf = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = wf
	if wf == we {
		cP = fB
		goto e
	}
	Vf = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(Vf)+uint32(_consts[99])))
	if eQ == 0 {
		goto a4
	}
	Vg = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(Vg)+uint32(_consts[100])))
	if mB == 4 {
		goto jc
	}
	switch mB + -128 {
	case 0:
		goto jb
	case 1:
		goto a4
	case 2:
		goto ja
	default:
		goto jd
	}
iL:
	mz = m.T0[mu].(func(*base.Module, int32) int32)(m, fA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = mz
	if mz != 0 {
		br = mz
		goto iN
	}
	v9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if v9 == 0 {
		goto w
	}
	Vc = m.G27
	Vd = *(*int32)(unsafe.Add(a, uint32(Vc)))
	Ve = Fn8661(m, v9, Vd)
	a = m.M
	if Ve == 0 {
		goto je
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
cL:
	*(*int32)(unsafe.Add(a, uint32(my))) = v8 + 1
	h5 = my
	goto cM
iM:
	if v5 <= h4 {
		goto w
	}
	mx = *(*int32)(unsafe.Add(a, uint32(fA+h4<<2+16)))
	v7 = *(*int32)(unsafe.Add(a, uint32(mx)))
	if 1073741823 < v7 {
		h5 = mx
		goto cM
	}
	my = mx
	v8 = v7
	goto cL
iZ:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = -1
	mE = m.Env.PyObject_GetIter(m, fD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mE
	mF = 0
	if mE == mF {
		cP = mF
		goto e
	}
	Vz = *(*int32)(unsafe.Add(a, uint32(mE)+4))
	wt = *(*int32)(unsafe.Add(a, uint32(Vz)+112))
	if wt == 0 {
		cP = mF
		goto e
	}
	mG = wt
	goto i1
x:
	mM = *(*int32)(unsafe.Add(a, uint32(b)+192))
	wB = *(*int32)(unsafe.Add(a, uint32(mM)))
	if 1073741823 < wB {
		goto cZ
	}
	wC = wB + -1
	*(*int32)(unsafe.Add(a, uint32(mM))) = wC
	if wC != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, mM)
	a = m.M
cZ:
	wD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = wD
	if bN == wD {
		goto a6
	}
	wE = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < wE {
		goto a6
	}
	wF = wE + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = wF
	if wF != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
a6:
	am = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l4
	wG = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < wG {
		goto jf
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = wG + 1
jf:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l4
	wH = m.G1
	VH = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = VH
	mN = 0
	VI = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[77])))
	wI = m.Env.PyObject_VectorcallMethod(m, VI, b+128, int32(-2147483646), mN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = wI
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if h8 == mN {
		aj = wI
		goto jg
	}
	wJ = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < wJ {
		goto c0
	}
	wK = wJ + -1
	*(*int32)(unsafe.Add(a, uint32(h8))) = wK
	if wK != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, h8)
	a = m.M
c0:
	VJ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	aj = VJ
jg:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	if aj != 0 {
		goto jh
	}
	aP = 0
	cR = aP
	cS = ad
	cT = aP
	cU = 155
	cV = aP
	cW = aP
	cX = aP
	cY = mN
	cZ = aP
	c0 = aP
	c1 = aP
	c2 = aP
	c3 = aP
	c4 = aP
	c5 = aP
	c6 = aP
	c7 = aP
	c8 = aP
	c9 = aP
	da = aP
	db = aP
	dc = aP
	dd = aP
	de = aP
	df = aP
	dg = aP
	dh = aP
	di = aP
	dj = aP
	dk = aP
	dl = am
	dm = al
	dn = af
	goto f
i2:
	mL = m.T0[mG].(func(*base.Module, int32) int32)(m, fE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = mL
	if mL != 0 {
		cl = mL
		goto i4
	}
	wA = m.Env.PyErr_Occurred(m)
	a = m.M
	if wA == 0 {
		goto x
	}
	VE = m.G27
	VF = *(*int32)(unsafe.Add(a, uint32(VE)))
	VG = Fn8661(m, wA, VF)
	a = m.M
	if VG != 0 {
		goto ji
	}
	cP = bN
	goto e
cW:
	*(*int32)(unsafe.Add(a, uint32(mK))) = wz + 1
	h7 = mK
	goto cX
i3:
	if ww <= h6 {
		goto x
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(fE+h6<<2+16)))
	wy = *(*int32)(unsafe.Add(a, uint32(mJ)))
	if 1073741823 < wy {
		h7 = mJ
		goto cX
	}
	mK = mJ
	wz = wy
	goto cW
ji:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
jh:
	wL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = wL
	VK = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if VK == wL {
		goto c1
	}
	VL = m.G12
	if aj == VL {
		goto c2
	}
	VM = m.G11
	if aj == VM {
		goto c2
	}
	VN = m.G5
	if aj != VN {
		goto jj
	}
c2:
	VO = m.G12
	wO = base.B2i32(aj == VO)
jk:
	if wO == 0 {
		goto c1
	}
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fF
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fF
	VP = m.G1
	VQ = *(*int32)(unsafe.Add(a, uint32(VP)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = VQ
	VR = m.G13
	VS = *(*int32)(unsafe.Add(a, uint32(VR)))
	VT = Fn8623(m, VS, b+132, -2147483647, fF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = VT
	VU = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn8603(m, VU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fF
	wP = 157
	wQ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if wQ != 0 {
		goto jl
	}
	dW = 0
	Pb = dW
	Pc = dW
	Pd = wP
	Pe = dW
	Pf = dW
	Pg = dW
	Ph = dW
	Pi = dW
	Pj = fF
jm:
	bh = 0
	cR = Pb
	cS = ad
	cT = Pc
	cU = Pd
	cV = Pe
	cW = Pf
	cX = Pg
	cY = Ph
	cZ = Pi
	c0 = Pj
	c1 = bh
	c2 = bh
	c3 = bh
	c4 = bh
	c5 = bh
	c6 = bh
	c7 = bh
	c8 = bh
	c9 = bh
	da = bh
	db = bh
	dc = bh
	dd = bh
	de = bh
	df = bh
	dg = bh
	dh = bh
	di = bh
	dj = bh
	dk = aj
	dl = am
	dm = al
	dn = af
	goto f
c3:
	uc = 0
	Pb = uc
	Pc = O5
	Pd = O6
	Pe = O7
	Pf = O8
	Pg = O9
	Ph = Pa
	Pi = uc
	Pj = uc
	goto jm
y:
	lx = 0
	O5 = lx
	O6 = lv
	O7 = lx
	O8 = lx
	O9 = lx
	Pa = lw
	goto c3
c1:
	wT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = wT
	wU = m.G1
	VV = *(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[75])))
	mP = *(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[84])))
	VW = *(*int32)(unsafe.Add(a, uint32(mP)+12))
	ia = m.Env.X_PyDict_GetItem_KnownHash(m, VV, mP, VW)
	a = m.M
	if ia == wT {
		goto jn
	}
	wV = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < wV {
		goto jo
	}
	*(*int32)(unsafe.Add(a, uint32(ia))) = wV + 1
jo:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ia
jp:
	wZ = m.Env.PyDict_Copy(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = wZ
	w0 = 158
	if wZ != 0 {
		goto jq
	}
	lv = w0
	lw = 0
	goto y
jj:
	wM = 0
	wN = m.Env.PyObject_IsTrue(m, aj)
	a = m.M
	if wM <= wN {
		wO = wN
		goto jk
	}
	lv = 156
	lw = wM
	goto y
jl:
	h9 = 0
	Fn8672(m, wQ, h9, h9, h9)
	a = m.M
	mO = *(*int32)(unsafe.Add(a, uint32(b)+200))
	wR = *(*int32)(unsafe.Add(a, uint32(mO)))
	if 1073741823 < wR {
		goto c4
	}
	wS = wR + -1
	*(*int32)(unsafe.Add(a, uint32(mO))) = wS
	if wS != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, mO)
	a = m.M
c4:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fG
	O5 = h9
	O6 = wP
	O7 = fG
	O8 = fG
	O9 = fG
	Pa = fG
	goto c3
jn:
	wW = m.Env.PyErr_Occurred(m)
	a = m.M
	if wW == 0 {
		goto c5
	}
	VX = m.G17
	VY = *(*int32)(unsafe.Add(a, uint32(VX)))
	VZ = m.Env.PyErr_GivenExceptionMatches(m, wW, VY)
	a = m.M
	if VZ != 0 {
		goto jr
	}
	wX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = wX
	lv = 158
	lw = wX
	goto y
c5:
	wY = Fn8640(m, mP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = wY
	if wY != 0 {
		goto jp
	}
	lv = 158
	lw = 0
	goto y
jr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c5
jq:
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	V0 = *(*int32)(unsafe.Add(a, uint32(mQ)+4))
	V1 = m.G22
	if V0 != V1 {
		ib = -2147483646
		ic = aB
		goto a7
	}
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mR
	mS = *(*int32)(unsafe.Add(a, uint32(mQ)+8))
	w1 = *(*int32)(unsafe.Add(a, uint32(mR)))
	if 1073741823 < w1 {
		goto js
	}
	*(*int32)(unsafe.Add(a, uint32(mR))) = w1 + 1
js:
	w2 = *(*int32)(unsafe.Add(a, uint32(mS)))
	if 1073741823 < w2 {
		goto jt
	}
	*(*int32)(unsafe.Add(a, uint32(mS))) = w2 + 1
jt:
	mT = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = mS
	mU = 3
	mV = b + 128
	w3 = *(*int32)(unsafe.Add(a, uint32(mT)))
	if 1073741823 < w3 {
		ib = mU
		ic = mV
		goto a7
	}
	w4 = w3 + -1
	*(*int32)(unsafe.Add(a, uint32(mT))) = w4
	if w4 != 0 {
		ib = mU
		ic = mV
		goto a7
	}
	m.Env.X_Py_Dealloc(m, mT)
	a = m.M
	ib = mU
	ic = mV
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aj
	V2 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = V2
	V3 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	V4 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	V5 = Fn8623(m, V3, ic, ib, V4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = V5
	id = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if id == 0 {
		goto a8
	}
	w5 = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < w5 {
		goto a8
	}
	w6 = w5 + -1
	*(*int32)(unsafe.Add(a, uint32(id))) = w6
	if w6 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, id)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	mW = *(*int32)(unsafe.Add(a, uint32(b)+204))
	w7 = *(*int32)(unsafe.Add(a, uint32(mW)))
	if 1073741823 < w7 {
		goto c6
	}
	w8 = w7 + -1
	*(*int32)(unsafe.Add(a, uint32(mW))) = w8
	if w8 != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, mW)
	a = m.M
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	mX = *(*int32)(unsafe.Add(a, uint32(b)+188))
	w9 = *(*int32)(unsafe.Add(a, uint32(mX)))
	if 1073741823 < w9 {
		goto c7
	}
	xa = w9 + -1
	*(*int32)(unsafe.Add(a, uint32(mX))) = xa
	if xa != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, mX)
	a = m.M
c7:
	xb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = xb
	d = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if d == 0 {
		aR = 0
		cR = aR
		cS = ad
		cT = aR
		cU = w0
		cV = aR
		cW = aR
		cX = aR
		cY = aR
		cZ = aR
		c0 = aR
		c1 = aR
		c2 = aR
		c3 = xb
		c4 = aR
		c5 = aR
		c6 = aR
		c7 = aR
		c8 = aR
		c9 = aR
		da = aR
		db = aR
		dc = aR
		dd = aR
		de = aR
		df = aR
		dg = aR
		dh = aR
		di = aR
		dj = aR
		dk = aj
		dl = am
		dm = al
		dn = af
		goto f
	}
	xc = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < xc {
		goto c8
	}
	xd = xc + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = xd
	if xd != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
c8:
	mY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = mY
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mY
	xe = m.G1
	V6 = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[75])))
	mZ = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[86])))
	V7 = *(*int32)(unsafe.Add(a, uint32(mZ)+12))
	ie = m.Env.X_PyDict_GetItem_KnownHash(m, V6, mZ, V7)
	a = m.M
	if ie == mY {
		goto ju
	}
	xf = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < xf {
		goto jv
	}
	*(*int32)(unsafe.Add(a, uint32(ie))) = xf + 1
jv:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ie
jw:
	xi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = xi
	xj = m.G1
	Wb = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[75])))
	m0 = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[103])))
	Wc = *(*int32)(unsafe.Add(a, uint32(m0)+12))
	fH = m.Env.X_PyDict_GetItem_KnownHash(m, Wb, m0, Wc)
	a = m.M
	if fH == xi {
		goto jx
	}
	xk = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < xk {
		co = fH
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(fH))) = xk + 1
	co = fH
c9:
	Wg = *(*int32)(unsafe.Add(a, uint32(co)+4))
	Wh = m.G22
	if Wg == Wh {
		goto jy
	}
	dY = co
	ig = 0
	ih = aB
	ii = -2147483647
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ig
	xr = 0
	Wi = Fn8623(m, dY, ih, ii, xr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Wi
	ij = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if ij == xr {
		goto ba
	}
	xs = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < xs {
		goto ba
	}
	xt = xs + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = xt
	if xt != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
ba:
	xu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = xu
	xv = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < xv {
		goto da
	}
	xw = xv + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = xw
	if xw != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
da:
	xx = 160
	Wj = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if Wj != 0 {
		goto jz
	}
	dZ = 0
	OW = dZ
	OX = dZ
	OY = xx
	OZ = dZ
	O0 = dZ
	O1 = dZ
	O2 = dZ
	O3 = dZ
	O4 = xu
jA:
	bg = 0
	h = l2
	i = OW
	j = ad
	k = e
	g = OX
	l = OY
	n = c
	o = OZ
	p = O0
	q = O1
	r = O2
	s = O3
	t = O4
	u = bg
	v = bg
	w = bg
	x = bg
	y = bg
	z = bg
	A = bg
	B = bg
	C = bg
	D = bg
	E = bg
	F = bg
	G = bg
	H = bg
	I = bg
	J = bg
	K = bg
	L = bg
	N = bg
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = bz
	aa = d
	goto a
db:
	OV = 0
	OW = OV
	OX = OO
	OY = OP
	OZ = OQ
	O0 = OR
	O1 = OS
	O2 = OT
	O3 = OU
	O4 = OV
	goto jA
bb:
	fr = 0
	OO = fr
	OP = 160
	OQ = fr
	OR = fr
	OS = fr
	OT = fr
	OU = fr
	goto db
ju:
	xg = m.Env.PyErr_Occurred(m)
	a = m.M
	if xg == 0 {
		goto dc
	}
	V8 = m.G17
	V9 = *(*int32)(unsafe.Add(a, uint32(V8)))
	Wa = m.Env.PyErr_GivenExceptionMatches(m, xg, V9)
	a = m.M
	if Wa != 0 {
		goto jB
	}
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dX
	OO = dX
	OP = 160
	OQ = dX
	OR = dX
	OS = dX
	OT = dX
	OU = dX
	goto db
dc:
	xh = Fn8640(m, mZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = xh
	if xh == 0 {
		goto bb
	}
	goto jw
jB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dc
jx:
	xl = m.Env.PyErr_Occurred(m)
	a = m.M
	if xl == 0 {
		goto jC
	}
	Wd = m.G17
	We = *(*int32)(unsafe.Add(a, uint32(Wd)))
	Wf = m.Env.PyErr_GivenExceptionMatches(m, xl, We)
	a = m.M
	if Wf == 0 {
		goto bb
	}
	m.Env.PyErr_Clear(m)
	a = m.M
jC:
	xm = Fn8640(m, m0)
	a = m.M
	if xm == 0 {
		goto bb
	}
	co = xm
	goto c9
jy:
	eR = *(*int32)(unsafe.Add(a, uint32(co)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eR
	fI = *(*int32)(unsafe.Add(a, uint32(co)+8))
	xn = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < xn {
		goto jD
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = xn + 1
jD:
	xo = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < xo {
		goto jE
	}
	*(*int32)(unsafe.Add(a, uint32(fI))) = xo + 1
jE:
	m1 = 2
	m2 = b + 128
	xp = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < xp {
		dY = fI
		ig = eR
		ih = m2
		ii = m1
		goto a9
	}
	xq = xp + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = xq
	if xq != 0 {
		dY = fI
		ig = eR
		ih = m2
		ii = m1
		goto a9
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	dY = fI
	ig = eR
	ih = m2
	ii = m1
	goto a9
jz:
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Wk = *(*int32)(unsafe.Add(a, uint32(m3)+4))
	Wl = m.G22
	if Wk != Wl {
		ik = -2147483646
		il = aB
		goto bc
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = m4
	m5 = *(*int32)(unsafe.Add(a, uint32(m3)+8))
	xy = *(*int32)(unsafe.Add(a, uint32(m4)))
	if 1073741823 < xy {
		goto jF
	}
	*(*int32)(unsafe.Add(a, uint32(m4))) = xy + 1
jF:
	xz = *(*int32)(unsafe.Add(a, uint32(m5)))
	if 1073741823 < xz {
		goto jG
	}
	*(*int32)(unsafe.Add(a, uint32(m5))) = xz + 1
jG:
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = m5
	m7 = 3
	m8 = b + 128
	xA = *(*int32)(unsafe.Add(a, uint32(m6)))
	if 1073741823 < xA {
		ik = m7
		il = m8
		goto bc
	}
	xB = xA + -1
	*(*int32)(unsafe.Add(a, uint32(m6))) = xB
	if xB != 0 {
		ik = m7
		il = m8
		goto bc
	}
	m.Env.X_Py_Dealloc(m, m6)
	a = m.M
	ik = m7
	il = m8
bc:
	Wm = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Wm
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bz
	Wn = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Wn
	Wo = *(*int32)(unsafe.Add(a, uint32(b)+204))
	xC = 0
	Wp = Fn8623(m, Wo, il, ik, xC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Wp
	im = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if im == xC {
		goto bd
	}
	xD = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < xD {
		goto bd
	}
	xE = xD + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = xE
	if xE != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	xF = *(*int32)(unsafe.Add(a, uint32(m9)))
	if 1073741823 < xF {
		goto dd
	}
	xG = xF + -1
	*(*int32)(unsafe.Add(a, uint32(m9))) = xG
	if xG != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, m9)
	a = m.M
dd:
	xH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = xH
	na = *(*int32)(unsafe.Add(a, uint32(b)+204))
	xI = *(*int32)(unsafe.Add(a, uint32(na)))
	if 1073741823 < xI {
		goto de
	}
	xJ = xI + -1
	*(*int32)(unsafe.Add(a, uint32(na))) = xJ
	if xJ != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, na)
	a = m.M
de:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ar == 0 {
		aS = 0
		h = l2
		i = aS
		j = ad
		k = e
		g = aS
		l = xx
		n = c
		o = aS
		p = aS
		q = aS
		r = aS
		s = aS
		t = aS
		u = aS
		v = aS
		w = xH
		x = aS
		y = aS
		z = aS
		A = aS
		B = aS
		C = aS
		D = aS
		E = aS
		F = aS
		G = aS
		H = aS
		I = aS
		J = aS
		K = aS
		L = aS
		N = aS
		O = aj
		P = am
		Q = al
		R = af
		S = an
		T = ac
		U = ag
		V = ab
		W = f
		X = ah
		Y = ai
		Z = bz
		aa = d
		goto a
	}
	xK = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < xK {
		goto df
	}
	xL = xK + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = xL
	if xL != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
df:
	nb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = nb
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = nb
	Wq = m.G1
	Wr = *(*int32)(unsafe.Add(a, uint32(Wq)+uint32(_consts[104])))
	fJ = Fn8622(m, Wr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fJ
	xM = 161
	if fJ == 0 {
		aT = 0
		h = l2
		i = aT
		j = ad
		k = e
		g = aT
		l = xM
		n = c
		o = aT
		p = aT
		q = aT
		r = aT
		s = aT
		t = nb
		u = aT
		v = aT
		w = aT
		x = aT
		y = aT
		z = aT
		A = aT
		B = aT
		C = aT
		D = aT
		E = aT
		F = aT
		G = aT
		H = aT
		I = aT
		J = aT
		K = aT
		L = aT
		N = aT
		O = aj
		P = am
		Q = al
		R = af
		S = an
		T = ac
		U = ag
		V = ab
		W = f
		X = ah
		Y = ai
		Z = ar
		aa = d
		goto a
	}
	Ws = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	Wt = m.G22
	if Ws != Wt {
		in = -2147483647
		io = aB
		goto be
	}
	nc = *(*int32)(unsafe.Add(a, uint32(fJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = nc
	nd = *(*int32)(unsafe.Add(a, uint32(fJ)+8))
	xN = *(*int32)(unsafe.Add(a, uint32(nc)))
	if 1073741823 < xN {
		goto jH
	}
	*(*int32)(unsafe.Add(a, uint32(nc))) = xN + 1
jH:
	xO = *(*int32)(unsafe.Add(a, uint32(nd)))
	if 1073741823 < xO {
		goto jI
	}
	*(*int32)(unsafe.Add(a, uint32(nd))) = xO + 1
jI:
	ne = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = nd
	nf = 2
	ng = b + 128
	xP = *(*int32)(unsafe.Add(a, uint32(ne)))
	if 1073741823 < xP {
		in = nf
		io = ng
		goto be
	}
	xQ = xP + -1
	*(*int32)(unsafe.Add(a, uint32(ne))) = xQ
	if xQ != 0 {
		in = nf
		io = ng
		goto be
	}
	m.Env.X_Py_Dealloc(m, ne)
	a = m.M
	in = nf
	io = ng
be:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ar
	Wu = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Wu
	nh = 0
	Wv = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Ww = Fn8623(m, Wv, io, in, nh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Ww
	Wx = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn8603(m, Wx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = nh
	ni = *(*int32)(unsafe.Add(a, uint32(b)+192))
	xR = *(*int32)(unsafe.Add(a, uint32(ni)))
	if 1073741823 < xR {
		goto dg
	}
	xS = xR + -1
	*(*int32)(unsafe.Add(a, uint32(ni))) = xS
	if xS != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, ni)
	a = m.M
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ae == 0 {
		aU = 0
		h = l2
		i = aU
		j = ad
		k = e
		g = aU
		l = xM
		n = c
		o = aU
		p = aU
		q = aU
		r = aU
		s = aU
		t = aU
		u = aU
		v = aU
		w = aU
		x = nh
		y = aU
		z = aU
		A = aU
		B = aU
		C = aU
		D = aU
		E = aU
		F = aU
		G = aU
		H = aU
		I = aU
		J = aU
		K = aU
		L = aU
		N = aU
		O = aj
		P = am
		Q = al
		R = af
		S = an
		T = ac
		U = ag
		V = ab
		W = f
		X = ah
		Y = ai
		Z = ar
		aa = d
		goto a
	}
	xT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = xT
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = xT
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 1
	Wy = m.Env.PyDict_Size(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Wy
	xU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < xU {
		goto jJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = xU + 1
jJ:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c
	Wz = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn8603(m, Wz)
	a = m.M
	xV = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = xV
	nj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = nj
	as = nj
	av = nj
	xW = xV
jK:
	aV = 0
	WA = *(*int32)(unsafe.Add(a, uint32(b)+180))
	xX = 1
	WB = Fn8780(m, xW, WA, b+196, aV, b+192, xX)
	a = m.M
	switch WB + xX {
	case 0:
		h = l2
		i = aV
		j = ad
		k = e
		g = aV
		l = 163
		n = c
		o = aV
		p = aV
		q = aV
		r = aV
		s = aV
		t = aV
		u = aV
		v = aV
		w = aV
		x = aV
		y = aV
		z = aV
		A = aV
		B = aV
		C = aV
		D = aV
		E = aV
		F = aV
		G = aV
		H = aV
		I = aV
		J = aV
		K = as
		L = av
		N = ae
		O = aj
		P = am
		Q = al
		R = af
		S = an
		T = ac
		U = ag
		V = ab
		W = f
		X = ah
		Y = ai
		Z = ar
		aa = d
		goto a
	case 1:
		goto jL
	default:
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if av == 0 {
		goto bf
	}
	xY = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < xY {
		goto bf
	}
	xZ = xY + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = xZ
	if xZ != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bi
	x0 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < x0 {
		x1 = bi
		goto jM
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = x0 + 1
	WC = *(*int32)(unsafe.Add(a, uint32(b)+204))
	x1 = WC
jM:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = x1
	WD = m.G1
	WE = *(*int32)(unsafe.Add(a, uint32(WD)+uint32(_consts[105])))
	x2 = 0
	x3 = m.Env.PyObject_VectorcallMethod(m, WE, b+128, int32(-2147483646), x2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = x3
	ip = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if ip == x2 {
		fK = x3
		goto jN
	}
	x4 = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < x4 {
		goto dh
	}
	x5 = x4 + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = x5
	if x5 != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
dh:
	WF = *(*int32)(unsafe.Add(a, uint32(b)+192))
	fK = WF
jN:
	nk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = nk
	if fK != 0 {
		goto jO
	}
	aW = 0
	h = l2
	i = aW
	j = ad
	k = e
	g = aW
	l = 164
	n = c
	o = aW
	p = aW
	q = aW
	r = aW
	s = nk
	t = aW
	u = aW
	v = aW
	w = aW
	x = aW
	y = aW
	z = aW
	A = aW
	B = aW
	C = aW
	D = aW
	E = aW
	F = aW
	G = aW
	H = aW
	I = aW
	J = aW
	K = as
	L = bi
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
di:
	bD = 0
	h = l2
	i = OE
	j = ad
	k = e
	g = OF
	l = 165
	n = c
	o = OG
	p = OH
	q = OI
	r = OJ
	s = OK
	t = OL
	u = OM
	v = ON
	w = bD
	x = bD
	y = bD
	z = bD
	A = bD
	B = bD
	C = bD
	D = bD
	E = bD
	F = bD
	G = bD
	H = bD
	I = bD
	J = bD
	K = as
	L = bi
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
bg:
	bK = 0
	h = l2
	i = t0
	j = ad
	k = e
	g = t1
	l = t2
	n = c
	o = t3
	p = t4
	q = t5
	r = t6
	s = t7
	t = t8
	u = t9
	v = ua
	w = ub
	x = bK
	y = bK
	z = bK
	A = bK
	B = bK
	C = bK
	D = bK
	E = bK
	F = bK
	G = bK
	H = bK
	I = bK
	J = bK
	K = cq
	L = bi
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
dj:
	ck = 0
	t0 = ck
	t1 = ck
	t2 = OC
	t3 = ck
	t4 = ck
	t5 = ck
	t6 = ck
	t7 = OD
	t8 = ck
	t9 = ck
	ua = ck
	ub = ck
	goto bg
dk:
	if Og == 0 {
		goto dl
	}
	akn = m.G1
	Oh = *(*int32)(unsafe.Add(a, uint32(akn)+uint32(_consts[106])))
	ako = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	Oi = *(*int32)(unsafe.Add(a, uint32(ako)+72))
	if Oi == 0 {
		goto jP
	}
	akp = m.T0[Oi].(func(*base.Module, int32, int32) int32)(m, bi, Oh)
	a = m.M
	eG = akp
jQ:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eG
	Oj = 167
	if eG != 0 {
		goto jR
	}
	ci = 0
	t0 = ci
	t1 = ci
	t2 = Oj
	t3 = ci
	t4 = ci
	t5 = ci
	t6 = ci
	t7 = ci
	t8 = ci
	t9 = ci
	ua = nm
	ub = ci
	goto bg
jL:
	nn = *(*int32)(unsafe.Add(a, uint32(b)+200))
	yk = *(*int32)(unsafe.Add(a, uint32(nn)))
	if 1073741823 < yk {
		goto dm
	}
	yl = yk + -1
	*(*int32)(unsafe.Add(a, uint32(nn))) = yl
	if yl != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, nn)
	a = m.M
dm:
	is = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = is
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = is
	WS = m.G1
	WT = *(*int32)(unsafe.Add(a, uint32(WS)+uint32(_consts[107])))
	fL = Fn8622(m, WT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fL
	ym = 171
	if fL == is {
		lq = ym
		lr = is
		goto z
	}
	WU = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	WV = m.G22
	if WU != WV {
		it = -2147483646
		iu = aB
		goto bh
	}
	no = *(*int32)(unsafe.Add(a, uint32(fL)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = no
	np = *(*int32)(unsafe.Add(a, uint32(fL)+8))
	yn = *(*int32)(unsafe.Add(a, uint32(no)))
	if 1073741823 < yn {
		goto jS
	}
	*(*int32)(unsafe.Add(a, uint32(no))) = yn + 1
jS:
	yo = *(*int32)(unsafe.Add(a, uint32(np)))
	if 1073741823 < yo {
		goto jT
	}
	*(*int32)(unsafe.Add(a, uint32(np))) = yo + 1
jT:
	nq = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = np
	nr = 3
	ns = b + 128
	yp = *(*int32)(unsafe.Add(a, uint32(nq)))
	if 1073741823 < yp {
		it = nr
		iu = ns
		goto bh
	}
	yq = yp + -1
	*(*int32)(unsafe.Add(a, uint32(nq))) = yq
	if yq != 0 {
		it = nr
		iu = ns
		goto bh
	}
	m.Env.X_Py_Dealloc(m, nq)
	a = m.M
	it = nr
	iu = ns
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	WW = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = WW
	nt = 0
	WX = *(*int32)(unsafe.Add(a, uint32(b)+204))
	WY = Fn8623(m, WX, iu, it, nt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = WY
	WZ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn8603(m, WZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = nt
	nu = *(*int32)(unsafe.Add(a, uint32(b)+204))
	yr = *(*int32)(unsafe.Add(a, uint32(nu)))
	if 1073741823 < yr {
		goto dn
	}
	ys = yr + -1
	*(*int32)(unsafe.Add(a, uint32(nu))) = ys
	if ys != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, nu)
	a = m.M
dn:
	yt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = yt
	iv = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if iv == yt {
		N5 = ym
		N6 = nt
		goto do
	}
	yu = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < yu {
		goto dp
	}
	yv = yu + -1
	*(*int32)(unsafe.Add(a, uint32(iv))) = yv
	if yv != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, iv)
	a = m.M
dp:
	yw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = yw
	W0 = m.G1
	W1 = *(*int32)(unsafe.Add(a, uint32(W0)+uint32(_consts[108])))
	nv = Fn8622(m, W1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = nv
	if nv != 0 {
		goto jU
	}
	d0 = 0
	N7 = d0
	N8 = d0
	N9 = 173
	Oa = d0
	Ob = d0
	Oc = d0
	Od = d0
	Oe = yw
	Of = d0
jV:
	bv = 0
	h = l2
	i = N7
	j = ad
	k = e
	g = N8
	l = N9
	n = c
	o = Oa
	p = Ob
	q = Oc
	r = Od
	s = Oe
	t = Of
	u = bv
	v = bv
	w = bv
	x = bv
	y = bv
	z = bv
	A = bv
	B = bv
	C = bv
	D = bv
	E = bv
	F = bv
	G = bv
	H = bv
	I = bv
	J = bv
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
jO:
	x6 = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < x6 {
		goto dq
	}
	x7 = x6 + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = x7
	if x7 != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ae
	x8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < x8 {
		goto jW
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = x8 + 1
jW:
	WG = m.G1
	x9 = *(*int32)(unsafe.Add(a, uint32(WG)+uint32(_consts[109])))
	WH = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	ya = *(*int32)(unsafe.Add(a, uint32(WH)+72))
	if ya == 0 {
		goto jX
	}
	WI = m.T0[ya].(func(*base.Module, int32, int32) int32)(m, bi, x9)
	a = m.M
	iq = WI
jY:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = iq
	if iq != 0 {
		goto jZ
	}
	cp = 0
	OE = cp
	OF = cp
	OG = cp
	OH = cp
	OI = cp
	OJ = cp
	OK = nk
	OL = cp
	OM = cp
	ON = cp
	goto di
jX:
	WJ = m.Env.PyObject_GetAttr(m, bi, x9)
	a = m.M
	iq = WJ
	goto jY
jZ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = iq
	WK = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = WK
	WL = m.G1
	WM = *(*int32)(unsafe.Add(a, uint32(WL)+uint32(_consts[110])))
	yb = 0
	WN = m.Env.PyObject_VectorcallMethod(m, WM, b+128, int32(-2147483646), yb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = WN
	ir = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if ir == yb {
		goto bi
	}
	yc = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < yc {
		goto bi
	}
	yd = yc + -1
	*(*int32)(unsafe.Add(a, uint32(ir))) = yd
	if yd != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ir)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	nl = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ye = *(*int32)(unsafe.Add(a, uint32(nl)))
	if 1073741823 < ye {
		goto dr
	}
	yf = ye + -1
	*(*int32)(unsafe.Add(a, uint32(nl))) = yf
	if yf != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, nl)
	a = m.M
dr:
	nm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = nm
	cq = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cq == 0 {
		cr = 0
		OE = cr
		OF = cr
		OG = cr
		OH = cr
		OI = cr
		OJ = cr
		OK = cr
		OL = cr
		OM = cr
		ON = nm
		goto di
	}
	if as == 0 {
		goto bj
	}
	yg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < yg {
		goto bj
	}
	yh = yg + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = yh
	if yh != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	WO = m.G12
	if cq == WO {
		goto ds
	}
	WP = m.G11
	if cq == WP {
		goto ds
	}
	WQ = m.G5
	if cq != WQ {
		goto j0
	}
ds:
	WR = m.G12
	Og = base.B2i32(cq == WR)
	goto dk
j0:
	yi = 0
	yj = m.Env.PyObject_IsTrue(m, cq)
	a = m.M
	if yi <= yj {
		Og = yj
		goto dk
	}
	OC = 166
	OD = yi
	goto dj
z:
	eF = 0
	N7 = eF
	N8 = eF
	N9 = lq
	Oa = eF
	Ob = eF
	Oc = eF
	Od = eF
	Oe = eF
	Of = lr
	goto jV
do:
	aX = 0
	h = l2
	i = aX
	j = ad
	k = e
	g = aX
	l = N5
	n = c
	o = aX
	p = aX
	q = aX
	r = aX
	s = aX
	t = aX
	u = aX
	v = aX
	w = N6
	x = aX
	y = aX
	z = aX
	A = aX
	B = aX
	C = aX
	D = aX
	E = aX
	F = aX
	G = aX
	H = aX
	I = aX
	J = aX
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
jU:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = nv
	nw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = nw
	nx = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = nx
	iw = 175
	if nx == nw {
		lq = iw
		lr = nw
		goto z
	}
	yx = 0
	yy = m.G1
	W2 = *(*int32)(unsafe.Add(a, uint32(yy)+uint32(_consts[111])))
	W3 = *(*int32)(unsafe.Add(a, uint32(yy)+uint32(_consts[112])))
	W4 = m.Env.PyDict_SetItem(m, nx, W2, W3)
	a = m.M
	if W4 < yx {
		lq = iw
		lr = yx
		goto z
	}
	yz = m.G1
	yA = 0
	W5 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	W6 = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[113])))
	W7 = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[114])))
	W8 = m.Env.PyDict_SetItem(m, W5, W6, W7)
	a = m.M
	if W8 < yA {
		lq = iw
		lr = yA
		goto z
	}
	ny = 0
	fM = m.G1
	W9 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[115])))
	Xa = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[116])))
	Xb = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[75])))
	Xc = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[117])))
	nz = Fn8624(m, fM+772852, ny, W9, e, Xa, Xb, Xc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = nz
	if nz == ny {
		N5 = iw
		N6 = ny
		goto do
	}
	nA = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(nz)+76)) = nA
	yB = *(*int32)(unsafe.Add(a, uint32(nA)))
	if 1073741823 < yB {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(nA))) = yB + 1
	nB = *(*int32)(unsafe.Add(a, uint32(b)+200))
	yC = *(*int32)(unsafe.Add(a, uint32(nB)))
	if 1073741823 < yC {
		goto bk
	}
	yD = yC + -1
	*(*int32)(unsafe.Add(a, uint32(nB))) = yD
	if yD != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, nB)
	a = m.M
bk:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+204))
	yE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = yE
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l4
	yF = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < yF {
		goto j1
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = yF + 1
j1:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l4
	yG = m.G1
	Xd = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Xd
	Xe = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[77])))
	nC = 0
	Xf = m.Env.PyObject_VectorcallMethod(m, Xe, b+128, int32(-2147483646), nC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Xf
	Xg = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn8603(m, Xg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = nC
	yH = 178
	Xh = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if Xh == nC {
		tD = yE
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l4
	yI = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < yI {
		goto j2
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = yI + 1
j2:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l4
	yJ = m.G1
	Xi = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Xi
	fN = 0
	Xj = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[77])))
	Xk = m.Env.PyObject_VectorcallMethod(m, Xj, b+128, int32(-2147483646), fN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Xk
	Xl = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn8603(m, Xl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fN
	Xm = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if Xm == fN {
		tD = fN
		goto bl
	}
	fO = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fO
	if fO == 0 {
		tD = fN
		goto bl
	}
	Xn = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(fO)+16)) = Xn
	Xo = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(fO)+20)) = Xo
	ix = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ix
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ix
	Xp = m.G1
	Xq = *(*int32)(unsafe.Add(a, uint32(Xp)+uint32(_consts[120])))
	Xr = m.Env.PyObject_RichCompare(m, fO, Xq, int32(3))
	a = m.M
	yK = Fn8781(m, Xr)
	a = m.M
	if yK < ix {
		NK = yH
		NL = ix
		goto dt
	}
	nD = *(*int32)(unsafe.Add(a, uint32(b)+192))
	yL = *(*int32)(unsafe.Add(a, uint32(nD)))
	if 1073741823 < yL {
		goto du
	}
	yM = yL + -1
	*(*int32)(unsafe.Add(a, uint32(nD))) = yM
	if yM != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, nD)
	a = m.M
du:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bw
	if yK == bw {
		a2 = bw
		a3 = bw
		a4 = bw
		a5 = bw
		a6 = bw
		a7 = bw
		a8 = bw
		a9 = bw
		ba = bw
		bb = bw
		bc = bw
		bd = bw
		be = bw
		goto dv
	}
	Xs = m.G1
	Xt = *(*int32)(unsafe.Add(a, uint32(Xs)+uint32(_consts[121])))
	fP = Fn8622(m, Xt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fP
	yN = 0
	yO = 179
	if fP == yN {
		goto dw
	}
	Xu = m.G1
	yP = *(*int32)(unsafe.Add(a, uint32(Xu)+uint32(_consts[122])))
	Xv = *(*int32)(unsafe.Add(a, uint32(fP)+4))
	yQ = *(*int32)(unsafe.Add(a, uint32(Xv)+72))
	if yQ == 0 {
		goto j3
	}
	Xw = m.T0[yQ].(func(*base.Module, int32, int32) int32)(m, fP, yP)
	a = m.M
	nE = Xw
j4:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = nE
	if nE == 0 {
		goto dw
	}
	nF = *(*int32)(unsafe.Add(a, uint32(b)+192))
	yR = *(*int32)(unsafe.Add(a, uint32(nF)))
	if 1073741823 < yR {
		goto dx
	}
	yS = yR + -1
	*(*int32)(unsafe.Add(a, uint32(nF))) = yS
	if yS != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, nF)
	a = m.M
dx:
	nG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = nG
	Xy = m.G1
	Xz = *(*int32)(unsafe.Add(a, uint32(b)+200))
	XA = *(*int32)(unsafe.Add(a, uint32(Xy)+uint32(_consts[123])))
	XB = m.Env.PyObject_RichCompare(m, Xz, XA, int32(5))
	a = m.M
	yT = Fn8781(m, XB)
	a = m.M
	if yT < nG {
		NK = yO
		NL = nG
		goto dt
	}
	nH = *(*int32)(unsafe.Add(a, uint32(b)+200))
	yU = *(*int32)(unsafe.Add(a, uint32(nH)))
	if 1073741823 < yU {
		goto dy
	}
	yV = yU + -1
	*(*int32)(unsafe.Add(a, uint32(nH))) = yV
	if yV != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, nH)
	a = m.M
dy:
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fQ
	if yT == fQ {
		goto j5
	}
	XC = m.G1
	XD = *(*int32)(unsafe.Add(a, uint32(XC)+uint32(_consts[124])))
	yW = m.Env.PySequence_Contains(m, l4, XD)
	a = m.M
	if 0 <= yW {
		goto j6
	}
	iN = 180
	iO = fQ
bm:
	d5 = 0
	NM = d5
	NN = d5
	NO = iN
	NP = d5
	NQ = d5
	NR = d5
	NS = d5
	NT = iO
	NU = d5
j7:
	NV = NM
	NW = NN
	NX = NO
	NY = NP
	NZ = NQ
	N0 = NR
	N1 = NS
	N2 = NT
	N3 = NU
	N4 = 0
j8:
	ch = 0
	tE = NV
	tF = NW
	tG = NX
	tH = NY
	tI = NZ
	tJ = N0
	tK = N1
	tL = N2
	tM = N3
	tN = N4
	tO = ch
	tP = ch
	tQ = ch
	tR = ch
	tS = ch
	tT = ch
	tU = ch
	tV = ch
	tW = ch
	tX = ch
dz:
	lp = 0
	h = l2
	i = tE
	j = ad
	k = e
	g = tF
	l = tG
	n = c
	o = tH
	p = tI
	q = tJ
	r = tK
	s = tL
	t = tM
	u = tN
	v = tO
	w = tP
	x = tQ
	y = tR
	z = tS
	A = tT
	B = tU
	C = tV
	D = tW
	E = tX
	F = lp
	G = lp
	H = lp
	I = lp
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
bl:
	eE = 0
	NM = eE
	NN = eE
	NO = yH
	NP = eE
	NQ = eE
	NR = eE
	NS = eE
	NT = eE
	NU = tD
	goto j7
dt:
	bo = 0
	tE = bo
	tF = bo
	tG = NK
	tH = bo
	tI = bo
	tJ = bo
	tK = bo
	tL = bo
	tM = bo
	tN = bo
	tO = bo
	tP = NL
	tQ = bo
	tR = bo
	tS = bo
	tT = bo
	tU = bo
	tV = bo
	tW = bo
	tX = bo
	goto dz
dw:
	dN = 0
	NV = dN
	NW = dN
	NX = yO
	NY = dN
	NZ = dN
	N0 = dN
	N1 = dN
	N2 = dN
	N3 = dN
	N4 = yN
	goto j8
bn:
	bq = 0
	h = l2
	i = bq
	j = ad
	k = e
	g = bq
	l = z0
	n = c
	o = bq
	p = bq
	q = bq
	r = bq
	s = bq
	t = bq
	u = tC
	v = bq
	w = bq
	x = bq
	y = bq
	z = bq
	A = bq
	B = bq
	C = bq
	D = bq
	E = bF
	F = bG
	G = bH
	H = bI
	I = bA
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
A:
	h = l2
	i = k9
	j = ad
	k = e
	g = la
	l = lb
	n = c
	o = lc
	p = ld
	q = le
	r = lf
	s = lg
	t = lh
	u = li
	v = lj
	w = lk
	x = ll
	y = lm
	z = ln
	A = lo
	B = bR
	C = bB
	D = bx
	E = bF
	F = bG
	G = bH
	H = bI
	I = bA
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
dA:
	NJ = 0
	k9 = Nx
	la = Ny
	lb = Nz
	lc = NA
	ld = NB
	le = NC
	lf = ND
	lg = NE
	lh = NF
	li = NG
	lj = NH
	lk = NI
	ll = NJ
	lm = NJ
	ln = bk
	lo = by
	goto A
dB:
	Nx = Nm
	Ny = Nn
	Nz = No
	NA = Np
	NB = Nq
	NC = Nr
	ND = Ns
	NE = Nt
	NF = Nu
	NG = Nv
	NH = Nw
	NI = 0
	goto dA
dC:
	Nm = Nc
	Nn = Nd
	No = Ne
	Np = Nf
	Nq = Ng
	Nr = Nh
	Ns = Ni
	Nt = Nj
	Nu = Nk
	Nv = Nl
	Nw = 0
	goto dB
B:
	dM = 0
	Nc = k7
	Nd = dM
	Ne = k8
	Nf = dM
	Ng = dM
	Nh = dM
	Ni = dM
	Nj = dM
	Nk = dM
	Nl = dM
	goto dC
dD:
	k7 = ds
	k8 = 198
	goto B
l:
	cg = 0
	Nx = cg
	Ny = cg
	Nz = fp
	NA = cg
	NB = cg
	NC = cg
	ND = cg
	NE = cg
	NF = cg
	NG = cg
	NH = cg
	NI = fq
	goto dA
bo:
	k7 = tB
	k8 = 200
	goto B
C:
	dL = 0
	Nc = dL
	Nd = dL
	Ne = k5
	Nf = dL
	Ng = dL
	Nh = dL
	Ni = dL
	Nj = dL
	Nk = dL
	Nl = k6
	goto dC
dE:
	k5 = 202
	k6 = Nb
	goto C
dF:
	k5 = 203
	k6 = Na
	goto C
dG:
	M9 = 0
	k9 = MX
	la = MY
	lb = MZ
	lc = M0
	ld = M1
	le = M2
	lf = M3
	lg = M4
	lh = M5
	li = M6
	lj = M7
	lk = M8
	ll = M9
	lm = M9
	ln = bk
	lo = b6
	goto A
dH:
	MX = MM
	MY = MN
	MZ = MO
	M0 = MP
	M1 = MQ
	M2 = MR
	M3 = MS
	M4 = MT
	M5 = MU
	M6 = MV
	M7 = MW
	M8 = 0
	goto dG
dI:
	dK = 0
	MM = dK
	MN = MJ
	MO = MK
	MP = dK
	MQ = dK
	MR = dK
	MS = dK
	MT = dK
	MU = dK
	MV = ML
	MW = dK
	goto dH
D:
	MJ = 0
	MK = 205
	ML = k4
	goto dI
dJ:
	MJ = cu
	MK = 205
	ML = MI
	goto dI
dK:
	MH = 0
	k9 = Mv
	la = Mw
	lb = Mx
	lc = My
	ld = Mz
	le = MA
	lf = MB
	lg = MC
	lh = MD
	li = ME
	lj = MF
	lk = MG
	ll = MH
	lm = MH
	ln = cx
	lo = b6
	goto A
E:
	cf = 0
	Mv = cf
	Mw = cf
	Mx = k2
	My = cf
	Mz = cf
	MA = cf
	MB = cf
	MC = cf
	MD = cf
	ME = cf
	MF = k3
	MG = cf
	goto dK
bp:
	ce = 0
	Mv = ce
	Mw = ce
	Mx = tz
	My = ce
	Mz = ce
	MA = ce
	MB = ce
	MC = ce
	MD = ce
	ME = ce
	MF = ce
	MG = tA
	goto dK
dL:
	k2 = 208
	k3 = Mu
	goto E
dM:
	k2 = 210
	k3 = oW
	goto E
dN:
	k2 = 214
	k3 = o0
	goto E
dO:
	cO = 0
	Nm = cO
	Nn = cO
	No = Ms
	Np = cO
	Nq = cO
	Nr = cO
	Ns = cO
	Nt = cO
	Nu = cO
	Nv = cO
	Nw = Mt
	goto dB
dP:
	Ms = 221
	Mt = o9
	goto dO
dQ:
	Ms = 222
	Mt = Mr
	goto dO
dR:
	k1 = 0
	h = l2
	i = Mh
	j = ad
	k = e
	g = Mi
	l = Mj
	n = c
	o = Mk
	p = Ml
	q = Mm
	r = Mn
	s = Mo
	t = Mp
	u = Mq
	v = k1
	w = k1
	x = k1
	y = k1
	z = bk
	A = by
	B = ct
	C = cs
	D = bx
	E = bF
	F = bG
	G = bH
	H = bI
	I = bA
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
dS:
	dJ = 0
	Mh = dJ
	Mi = dJ
	Mj = CV
	Mk = dJ
	Ml = dJ
	Mm = dJ
	Mn = dJ
	Mo = dJ
	Mp = dJ
	Mq = pi
	goto dR
bq:
	h = l2
	i = tm
	j = ad
	k = e
	g = tn
	l = to
	n = c
	o = tp
	p = tq
	q = tr
	r = ts
	s = tt
	t = tu
	u = tv
	v = tw
	w = tx
	x = ty
	y = ak
	z = bk
	A = ec
	B = ct
	C = cs
	D = bx
	E = bF
	F = bG
	G = bH
	H = bI
	I = bA
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
dT:
	cN = 0
	tm = cN
	tn = cN
	to = 226
	tp = cN
	tq = cN
	tr = cN
	ts = cN
	tt = cN
	tu = cN
	tv = js
	tw = cN
	tx = bC
	ty = eX
	goto bq
F:
	tm = kP
	tn = kQ
	to = kR
	tp = kS
	tq = kT
	tr = kU
	ts = kV
	tt = kW
	tu = kX
	tv = kY
	tw = kZ
	tx = k0
	ty = bJ
	goto bq
br:
	kP = tc
	kQ = td
	kR = te
	kS = tf
	kT = tg
	kU = th
	kV = ti
	kW = tj
	kX = tk
	kY = tl
	kZ = 0
	k0 = bC
	goto F
bs:
	Mg = 0
	tc = s4
	td = s5
	te = s6
	tf = s7
	tg = s8
	th = s9
	ti = ta
	tj = tb
	tk = Mg
	tl = Mg
	goto br
dU:
	g6 = 0
	s4 = Md
	s5 = Me
	s6 = Mf
	s7 = g6
	s8 = g6
	s9 = g6
	ta = g6
	tb = g6
	goto bs
G:
	Md = kN
	Me = 0
	Mf = kO
	goto dU
dV:
	kN = eY
	kO = 228
	goto G
H:
	g5 = 0
	s4 = g5
	s5 = kK
	s6 = kL
	s7 = kM
	s8 = g5
	s9 = g5
	ta = g5
	tb = g5
	goto bs
p:
	Mc = 0
	kK = Mc
	kL = g4
	kM = Mc
	goto H
dW:
	kN = eY
	kO = 230
	goto G
j9:
	kJ = 0
	Fn8672(m, s2, kJ, kJ, kJ)
	a = m.M
	s3 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	L9 = *(*int32)(unsafe.Add(a, uint32(s3)))
	if 1073741823 < L9 {
		goto dX
	}
	Ma = L9 + -1
	*(*int32)(unsafe.Add(a, uint32(s3))) = Ma
	if Ma != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, s3)
	a = m.M
dX:
	Mb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Mb
	kK = kJ
	kL = LZ
	kM = Mb
	goto H
dY:
	eD = 0
	tc = eD
	td = L0
	te = L7
	tf = eD
	tg = eD
	th = eD
	ti = eD
	tj = eD
	tk = eD
	tl = L8
	goto br
h:
	L0 = 0
	L7 = eB
	L8 = eC
	goto dY
dZ:
	kG = m.G1
	akd = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = akd
	ake = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ake
	sU = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = sU
	sV = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = sV
	akf = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = akf
	akg = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = akg
	LN = *(*int32)(unsafe.Add(a, uint32(sU)+16))
	LO = *(*int32)(unsafe.Add(a, uint32(sV)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kF
	kH = 7
	akh = *(*int32)(unsafe.Add(a, uint32(sU)+8))
	aki = *(*int32)(unsafe.Add(a, uint32(sV)+8))
	akj = *(*int32)(unsafe.Add(a, uint32(kF)+8))
	sW = 25
	sX = 31
	sY = 2
	LP = *(*int32)(unsafe.Add(a, uint32(kF)+16))
	fo = Fn8790(m, b+128, kH, akh+aki+akj+101, LO<<(uint(sW)%32)>>(uint(sX)%32)+int32(uint32(LO)>>(uint(sY)%32))&kH|(LN<<(uint(sW)%32)>>(uint(sX)%32)+int32(uint32(LN)>>(uint(sY)%32))&kH)|(LP<<(uint(sW)%32)>>(uint(sX)%32)+int32(uint32(LP)>>(uint(sY)%32))&kH))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fo
	if fo == 0 {
		goto dW
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	LQ = *(*int32)(unsafe.Add(a, uint32(sZ)))
	if 1073741823 < LQ {
		goto d0
	}
	LR = LQ + -1
	*(*int32)(unsafe.Add(a, uint32(sZ))) = LR
	if LR != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, sZ)
	a = m.M
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	s0 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	LS = *(*int32)(unsafe.Add(a, uint32(s0)))
	if 1073741823 < LS {
		goto d1
	}
	LT = LS + -1
	*(*int32)(unsafe.Add(a, uint32(s0))) = LT
	if LT != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, s0)
	a = m.M
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	s1 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	LU = *(*int32)(unsafe.Add(a, uint32(s1)))
	if 1073741823 < LU {
		goto d2
	}
	LV = LU + -1
	*(*int32)(unsafe.Add(a, uint32(s1))) = LV
	if LV != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, s1)
	a = m.M
d2:
	kI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = kI
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = kI
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fo
	akk = m.G14
	akl = *(*int32)(unsafe.Add(a, uint32(akk)))
	LW = Fn8623(m, akl, b+124, -2147483647, kI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = LW
	LX = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < LX {
		s2 = LW
		goto ka
	}
	LY = LX + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = LY
	if LY != 0 {
		goto kb
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
kb:
	akm = *(*int32)(unsafe.Add(a, uint32(b)+200))
	s2 = akm
ka:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	LZ = 229
	if s2 != 0 {
		goto j9
	}
	eB = LZ
	eC = kI
	goto h
I:
	eB = 234
	eC = kE
	goto h
dv:
	aep = m.G1
	aeq = *(*int32)(unsafe.Add(a, uint32(aep)+uint32(_consts[129])))
	qp = Fn8622(m, aeq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = qp
	if qp == 0 {
		goto d3
	}
	qq = m.Env.PyDict_Contains(m, c, qp)
	a = m.M
	if qq < 0 {
		goto d3
	}
	qr = *(*int32)(unsafe.Add(a, uint32(b)+192))
	F6 = *(*int32)(unsafe.Add(a, uint32(qr)))
	if 1073741823 < F6 {
		goto d4
	}
	F7 = F6 + -1
	*(*int32)(unsafe.Add(a, uint32(qr))) = F7
	if F7 != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, qr)
	a = m.M
d4:
	aer = m.G11
	aes = m.G12
	if qq == 1 {
		goto kc
	}
	bf = aer
kd:
	F8 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < F8 {
		goto ke
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = F8 + 1
ke:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	if qq != 1 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	aet = m.G1
	aeu = *(*int32)(unsafe.Add(a, uint32(aet)+uint32(_consts[130])))
	aev = m.G12
	F9 = 257
	dC = Fn8622(m, aeu)
	a = m.M
	if dC != 0 {
		goto kf
	}
	cE = 0
	h = l2
	i = cE
	j = ad
	k = e
	g = cE
	l = F9
	n = c
	o = cE
	p = cE
	q = cE
	r = cE
	s = cE
	t = cE
	u = cE
	v = aev
	w = a2
	x = a3
	y = a4
	z = a5
	A = a6
	B = a7
	C = a8
	D = a9
	E = ba
	F = bb
	G = bc
	H = bd
	I = be
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
j3:
	Xx = m.Env.PyObject_GetAttr(m, fP, yP)
	a = m.M
	nE = Xx
	goto j4
J:
	iP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = iP
	Yh = m.G1
	Yi = *(*int32)(unsafe.Add(a, uint32(Yh)+uint32(_consts[131])))
	zZ = Fn8622(m, Yi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = zZ
	z0 = 195
	if zZ == iP {
		tC = iP
		goto bn
	}
	Yj = m.G1
	z1 = *(*int32)(unsafe.Add(a, uint32(Yj)+uint32(_consts[77])))
	Yk = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	z2 = *(*int32)(unsafe.Add(a, uint32(Yk)+72))
	if z2 == 0 {
		goto kg
	}
	Yl = m.T0[z2].(func(*base.Module, int32, int32) int32)(m, l4, z1)
	a = m.M
	iQ = Yl
kh:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = iQ
	if iQ == 0 {
		tC = iP
		goto bn
	}
	n2 = 0
	Yn = m.G1
	Yo = *(*int32)(unsafe.Add(a, uint32(Yn)+uint32(_consts[132])))
	z3 = Fn8673(m, iQ, Yo, n2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = z3
	if z3 == n2 {
		tC = n2
		goto bn
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	z4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	if 1073741823 < z4 {
		goto d6
	}
	z5 = z4 + -1
	*(*int32)(unsafe.Add(a, uint32(n3))) = z5
	if z5 != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, n3)
	a = m.M
d6:
	z6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = z6
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Yp = *(*int32)(unsafe.Add(a, uint32(n4)+4))
	Yq = m.G22
	if Yp != Yq {
		iR = -2147483646
		fV = z6
		iS = aB
		goto bt
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+8))
	fU = *(*int32)(unsafe.Add(a, uint32(n4)+12))
	z7 = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < z7 {
		goto ki
	}
	*(*int32)(unsafe.Add(a, uint32(fU))) = z7 + 1
ki:
	z8 = *(*int32)(unsafe.Add(a, uint32(n5)))
	if 1073741823 < z8 {
		goto kj
	}
	*(*int32)(unsafe.Add(a, uint32(n5))) = z8 + 1
kj:
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = n5
	n7 = 3
	n8 = b + 128
	z9 = *(*int32)(unsafe.Add(a, uint32(n6)))
	if 1073741823 < z9 {
		iR = n7
		fV = fU
		iS = n8
		goto bt
	}
	Aa = z9 + -1
	*(*int32)(unsafe.Add(a, uint32(n6))) = Aa
	if Aa != 0 {
		iR = n7
		fV = fU
		iS = n8
		goto bt
	}
	m.Env.X_Py_Dealloc(m, n6)
	a = m.M
	iR = n7
	fV = fU
	iS = n8
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fV
	Yr = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Yr
	Ys = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Yt = Fn8623(m, Ys, iS, iR, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Yt
	Fn8603(m, fV)
	a = m.M
	n9 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Ab = *(*int32)(unsafe.Add(a, uint32(n9)))
	if 1073741823 < Ab {
		goto d7
	}
	Ac = Ab + -1
	*(*int32)(unsafe.Add(a, uint32(n9))) = Ac
	if Ac != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, n9)
	a = m.M
d7:
	Ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Ad
	oa = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Ae = *(*int32)(unsafe.Add(a, uint32(oa)))
	if 1073741823 < Ae {
		goto d8
	}
	Af = Ae + -1
	*(*int32)(unsafe.Add(a, uint32(oa))) = Af
	if Af != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, oa)
	a = m.M
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bx != 0 {
		goto kk
	}
	bp = 0
	h = l2
	i = bp
	j = ad
	k = e
	g = bp
	l = z0
	n = c
	o = bp
	p = bp
	q = bp
	r = bp
	s = bp
	t = bp
	u = bp
	v = bp
	w = Ad
	x = bp
	y = bp
	z = bp
	A = bp
	B = bp
	C = bp
	D = bp
	E = bF
	F = bG
	G = bH
	H = bI
	I = bA
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
kl:
	zy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = zy
	X4 = m.G5
	if fT == X4 {
		goto km
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	zz = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < zz {
		goto kn
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = zz + 1
kn:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dq
	X5 = m.G1
	zA = *(*int32)(unsafe.Add(a, uint32(X5)+uint32(_consts[133])))
	X6 = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	zB = *(*int32)(unsafe.Add(a, uint32(X6)+72))
	if zB == 0 {
		goto ko
	}
	X7 = m.T0[zB].(func(*base.Module, int32, int32) int32)(m, dr, zA)
	a = m.M
	nS = X7
kp:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = nS
	zC = 0
	if nS == zC {
		goto d9
	}
	nT = *(*int32)(unsafe.Add(a, uint32(b)+192))
	X9 = *(*int32)(unsafe.Add(a, uint32(nT)+4))
	Ya = m.G22
	if X9 != Ya {
		iL = -2147483647
		iM = aB
		goto bu
	}
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = nU
	nV = *(*int32)(unsafe.Add(a, uint32(nT)+8))
	zD = *(*int32)(unsafe.Add(a, uint32(nU)))
	if 1073741823 < zD {
		goto kq
	}
	*(*int32)(unsafe.Add(a, uint32(nU))) = zD + 1
kq:
	zE = *(*int32)(unsafe.Add(a, uint32(nV)))
	if 1073741823 < zE {
		goto kr
	}
	*(*int32)(unsafe.Add(a, uint32(nV))) = zE + 1
kr:
	nW = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = nV
	nX = 2
	nY = b + 128
	zF = *(*int32)(unsafe.Add(a, uint32(nW)))
	if 1073741823 < zF {
		iL = nX
		iM = nY
		goto bu
	}
	zG = zF + -1
	*(*int32)(unsafe.Add(a, uint32(nW))) = zG
	if zG != 0 {
		iL = nX
		iM = nY
		goto bu
	}
	m.Env.X_Py_Dealloc(m, nW)
	a = m.M
	iL = nX
	iM = nY
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fT
	Yb = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Yb
	Yc = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Yc
	Yd = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(Yd)+uint32(_consts[134])))
	if d4 == 0 {
		goto d9
	}
	zH = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < zH {
		goto ks
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = zH + 1
ks:
	Ye = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Yf = m.Env.PyObject_Vectorcall(m, Ye, iM, iL, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Yf
	Yg = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn8603(m, Yg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	nZ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	zI = *(*int32)(unsafe.Add(a, uint32(nZ)))
	if 1073741823 < zI {
		goto ea
	}
	zJ = zI + -1
	*(*int32)(unsafe.Add(a, uint32(nZ))) = zJ
	if zJ != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, nZ)
	a = m.M
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	zK = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < zK {
		goto eb
	}
	zL = zK + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = zL
	if zL != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
eb:
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	zM = *(*int32)(unsafe.Add(a, uint32(n0)))
	if 1073741823 < zM {
		goto ec
	}
	zN = zM + -1
	*(*int32)(unsafe.Add(a, uint32(n0))) = zN
	if zN != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, n0)
	a = m.M
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	zO = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if zO != 0 {
		bF = fT
		bG = bZ
		bH = dq
		bI = dr
		bA = zO
		goto J
	}
d9:
	eT = 0
	zQ = eT
	zR = zC
	zS = 189
	zT = eT
	zU = eT
	zV = eT
	zW = eT
	zX = eT
	zY = fT
kt:
	bP = 0
	h = l2
	i = zQ
	j = ad
	k = e
	g = zR
	l = zS
	n = c
	o = zT
	p = zU
	q = zV
	r = zW
	s = zX
	t = bP
	u = bP
	v = bP
	w = bP
	x = bP
	y = bP
	z = bP
	A = bP
	B = bP
	C = bP
	D = bP
	E = zY
	F = bZ
	G = dq
	H = dr
	I = bP
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
ed:
	a1 = 0
	h = l2
	i = a1
	j = ad
	k = e
	g = a1
	l = zt
	n = c
	o = a1
	p = a1
	q = a1
	r = a1
	s = zu
	t = a1
	u = a1
	v = a1
	w = a1
	x = a1
	y = a1
	z = a1
	A = a1
	B = a1
	C = a1
	D = a1
	E = a1
	F = zv
	G = zw
	H = zx
	I = a1
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
ee:
	nK = *(*int32)(unsafe.Add(a, uint32(b)+200))
	zj = *(*int32)(unsafe.Add(a, uint32(nK)))
	if 1073741823 < zj {
		goto ef
	}
	zk = zj + -1
	*(*int32)(unsafe.Add(a, uint32(nK))) = zk
	if zk != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, nK)
	a = m.M
ef:
	zl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = zl
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = zl
	zm = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < zm {
		goto ku
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = zm + 1
ku:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bZ
	XY = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	XZ = m.G22
	if XY != XZ {
		iJ = -2147483647
		iK = aB
		goto bv
	}
	nL = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = nL
	nM = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	zn = *(*int32)(unsafe.Add(a, uint32(nL)))
	if 1073741823 < zn {
		goto kv
	}
	*(*int32)(unsafe.Add(a, uint32(nL))) = zn + 1
kv:
	zo = *(*int32)(unsafe.Add(a, uint32(nM)))
	if 1073741823 < zo {
		goto kw
	}
	*(*int32)(unsafe.Add(a, uint32(nM))) = zo + 1
kw:
	nN = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = nM
	nO = 2
	nP = b + 128
	zp = *(*int32)(unsafe.Add(a, uint32(nN)))
	if 1073741823 < zp {
		iJ = nO
		iK = nP
		goto bv
	}
	zq = zp + -1
	*(*int32)(unsafe.Add(a, uint32(nN))) = zq
	if zq != 0 {
		iJ = nO
		iK = nP
		goto bv
	}
	m.Env.X_Py_Dealloc(m, nN)
	a = m.M
	iJ = nO
	iK = nP
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l4
	X0 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = X0
	nQ = 0
	X1 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	X2 = Fn8623(m, X1, iK, iJ, nQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = X2
	X3 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn8603(m, X3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = nQ
	nR = *(*int32)(unsafe.Add(a, uint32(b)+204))
	zr = *(*int32)(unsafe.Add(a, uint32(nR)))
	if 1073741823 < zr {
		goto eg
	}
	zs = zr + -1
	*(*int32)(unsafe.Add(a, uint32(nR))) = zs
	if zs != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, nR)
	a = m.M
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	fT = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if fT != 0 {
		goto kl
	}
	zt = 187
	zu = nQ
	zv = bZ
	zw = dq
	zx = dr
	goto ed
j5:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l4
	zd = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < zd {
		goto kx
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = zd + 1
kx:
	ze = 193
	fS = m.Env.PyDict_New(m)
	a = m.M
	if fS == 0 {
		iN = ze
		iO = fQ
		goto bm
	}
	XT = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = XT
	zf = m.G1
	XU = *(*int32)(unsafe.Add(a, uint32(zf)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = XU
	XV = *(*int32)(unsafe.Add(a, uint32(zf)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fS
	iI = 0
	XW = m.Env.PyObject_VectorcallMethod(m, XV, b+128, int32(-2147483645), iI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = XW
	XX = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn8603(m, XX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = iI
	zg = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < zg {
		goto eh
	}
	zh = zg + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = zh
	if zh != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
eh:
	nJ = 0
	zi = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if zi != 0 {
		bF = iI
		bG = nJ
		bH = nJ
		bI = nJ
		bA = zi
		goto J
	}
	bj = 0
	tE = bj
	tF = bj
	tG = ze
	tH = bj
	tI = bj
	tJ = bj
	tK = bj
	tL = bj
	tM = bj
	tN = bj
	tO = bj
	tP = bj
	tQ = bj
	tR = bj
	tS = bj
	tT = bj
	tU = bj
	tV = bj
	tW = bj
	tX = iI
	goto dz
j6:
	if yW != 1 {
		goto ky
	}
	yX = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	XE = m.G10
	XF = m.G1
	yY = *(*int32)(unsafe.Add(a, uint32(XF)+uint32(_consts[124])))
	if yX == XE {
		goto kz
	}
	XG = m.G38
	if yX != XG {
		goto kA
	}
kz:
	XH = Fn8782(m, l4, yY)
	a = m.M
	iy = XH
kB:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = iy
	yZ = 0
	if iy == yZ {
		goto kC
	}
	iz = 0
	bF = iz
	bG = iz
	bH = iz
	bI = iz
	bA = iy
	goto J
ky:
	iA = m.G1
	XJ = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = XJ
	XK = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = XK
	XL = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = XL
	y0 = 185
	XM = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[138])))
	y1 = Fn8620(m, XM, b+128, 3)
	a = m.M
	if y1 == 0 {
		iN = y0
		iO = fQ
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = y1
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fR
	nI = m.G1
	XN = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = XN
	XO = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = XO
	XP = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = XP
	y2 = fR
	d1 = fR
	d2 = fR
	d3 = fR
kD:
	XQ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	XR = *(*int32)(unsafe.Add(a, uint32(b+128+y2<<2)))
	bO = Fn8621(m, XQ, XR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bO
	if bO == 0 {
		goto kE
	}
	y3 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	switch y3 {
	case 0:
		goto kF
	case 1:
		goto kG
	case 2:
		goto kH
	default:
		eS = bO
		iB = d1
		iC = d2
		iD = d3
	}
bw:
	za = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < za {
		goto ei
	}
	zb = za + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = zb
	if zb != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
ei:
	XS = *(*int32)(unsafe.Add(a, uint32(b)+180))
	iE = XS
	iF = iB
	iG = iC
	iH = iD
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	zc = iE + 1
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = zc
	if iE < 2 {
		y2 = zc
		d1 = iF
		d2 = iG
		d3 = iH
		goto kD
	}
	bZ = iF
	dq = iG
	dr = iH
	goto ee
kA:
	XI = m.Env.PyObject_GetItem(m, l4, yY)
	a = m.M
	iy = XI
	goto kB
kC:
	iN = 182
	iO = yZ
	goto bm
kE:
	zt = y0
	zu = 0
	zv = d1
	zw = d2
	zx = d3
	goto ed
kH:
	y8 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if y8 < 1073741824 {
		goto kI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = y3 + 1
	bZ = bO
	dq = d2
	dr = d3
	goto ee
kG:
	y6 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if y6 <= 1073741823 {
		goto kJ
	}
	iE = 1
	iF = d1
	iG = bO
	iH = d3
	goto ej
kF:
	y4 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if !(y4 <= 1073741823) {
		iE = 0
		iF = d1
		iG = d2
		iH = bO
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = y4 + 1
	y5 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	eS = y5
	iB = d1
	iC = d2
	iD = y5
	goto bw
kJ:
	*(*int32)(unsafe.Add(a, uint32(bO))) = y6 + 1
	y7 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	eS = y7
	iB = d1
	iC = y7
	iD = d3
	goto bw
kI:
	*(*int32)(unsafe.Add(a, uint32(bO))) = y8 + 1
	y9 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	eS = y9
	iB = y9
	iC = d2
	iD = d3
	goto bw
km:
	n1 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = n1
	zP = m.G5
	if n1 != 0 {
		bF = zP
		bG = bZ
		bH = dq
		bI = dr
		bA = n1
		goto J
	}
	eU = 0
	zQ = zy
	zR = eU
	zS = 191
	zT = eU
	zU = eU
	zV = eU
	zW = eU
	zX = eU
	zY = zP
	goto kt
ko:
	X8 = m.Env.PyObject_GetAttr(m, dr, zA)
	a = m.M
	nS = X8
	goto kp
kg:
	Ym = m.Env.PyObject_GetAttr(m, l4, z1)
	a = m.M
	iQ = Ym
	goto kh
kk:
	ob = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ob
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ob
	Yu = m.G5
	if bx != Yu {
		goto kK
	}
	Ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Ag + 14935
	Yv = m.G4
	Yw = *(*int32)(unsafe.Add(a, uint32(Yv)))
	Yx = m.Env.PyErr_Format(m, Yw, Ag+104551, b+96)
	a = m.M
	Yy = m.G5
	Aj = 197
	Ak = Yy
kL:
	bs = 0
	h = l2
	i = ob
	j = ad
	k = e
	g = bs
	l = Aj
	n = c
	o = bs
	p = bs
	q = bs
	r = bs
	s = bs
	t = bs
	u = bs
	v = bs
	w = bs
	x = bs
	y = bs
	z = bs
	A = bs
	B = bs
	C = bs
	D = Ak
	E = bF
	F = bG
	G = bH
	H = bI
	I = bA
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
kM:
	YB = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn8603(m, YB)
	a = m.M
	Al = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Al
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eV
	oc = Al
	bk = eV
	by = eV
	cs = eV
	ct = eV
ek:
	bQ = 0
	YC = *(*int32)(unsafe.Add(a, uint32(b)+196))
	YD = *(*int32)(unsafe.Add(a, uint32(b)+176))
	YE = Fn8780(m, oc, YC, b+180, b+192, b+204, YD)
	a = m.M
	switch YE + 1 {
	case 0:
		h = l2
		i = bQ
		j = ad
		k = e
		g = eV
		l = Ai
		n = c
		o = bQ
		p = bQ
		q = bQ
		r = bQ
		s = bQ
		t = bQ
		u = bQ
		v = bQ
		w = bQ
		x = bQ
		y = bQ
		z = bk
		A = by
		B = ct
		C = cs
		D = bx
		E = bF
		F = bG
		G = bH
		H = bI
		I = bA
		J = aD
		K = as
		L = av
		N = ae
		O = aj
		P = am
		Q = al
		R = af
		S = an
		T = ac
		U = ag
		V = ab
		W = f
		X = ah
		Y = ai
		Z = ar
		aa = d
		goto a
	case 1:
		goto kN
	default:
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn8603(m, cs)
	a = m.M
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ds
	bR = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn8603(m, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ds
	YF = m.G1
	YG = *(*int32)(unsafe.Add(a, uint32(YF)+uint32(_consts[139])))
	dt = Fn8622(m, YG)
	a = m.M
	if dt == ds {
		goto dD
	}
	YH = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	YI = m.G22
	if YH == YI {
		goto kO
	}
	d6 = dt
	iT = aB
	iU = -2147483647
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bR
	YJ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = YJ
	Aq = 0
	YK = Fn8623(m, d6, iT, iU, Aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = YK
	YL = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn8603(m, YL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Aq
	Ar = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < Ar {
		goto el
	}
	As = Ar + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = As
	if As != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
el:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if d7 == 0 {
		goto dD
	}
	YM = m.G12
	if d7 == YM {
		goto em
	}
	YN = m.G11
	if d7 == YN {
		goto em
	}
	YO = m.G5
	if d7 != YO {
		goto kP
	}
em:
	YP = m.G12
	iV = d7
	Av = base.B2i32(d7 != YP)
kQ:
	Aw = *(*int32)(unsafe.Add(a, uint32(iV)))
	if 1073741823 < Aw {
		goto en
	}
	Ax = Aw + -1
	*(*int32)(unsafe.Add(a, uint32(iV))) = Ax
	if Ax != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, iV)
	a = m.M
en:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	if Av != 0 {
		goto kR
	}
	YR = m.Env.PySet_Add(m, ac, bB)
	a = m.M
	if YR != -1 {
		gc = bk
		gd = by
		goto q
	}
	k7 = ds
	k8 = 199
	goto B
kK:
	Yz = m.G1
	YA = *(*int32)(unsafe.Add(a, uint32(Yz)+uint32(_consts[140])))
	Ah = Fn8783(m, bx, 0, YA, b+196, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Ah
	Ai = 197
	if Ah != 0 {
		goto kM
	}
	Aj = Ai
	Ak = bx
	goto kL
kN:
	ph = *(*int32)(unsafe.Add(a, uint32(b)+200))
	CS = *(*int32)(unsafe.Add(a, uint32(ph)))
	if 1073741823 < CS {
		goto eo
	}
	CT = CS + -1
	*(*int32)(unsafe.Add(a, uint32(ph))) = CT
	if CT != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, ph)
	a = m.M
eo:
	pi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = pi
	aaS = m.G1
	aaT = *(*int32)(unsafe.Add(a, uint32(aaS)+uint32(_consts[141])))
	CU = Fn8622(m, aaT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = CU
	CV = 224
	if CU == pi {
		goto dS
	}
	aaU = m.G1
	CW = *(*int32)(unsafe.Add(a, uint32(aaU)+uint32(_consts[142])))
	aaV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	CX = *(*int32)(unsafe.Add(a, uint32(aaV)+72))
	if CX == 0 {
		goto kS
	}
	aaW = m.T0[CX].(func(*base.Module, int32, int32) int32)(m, d, CW)
	a = m.M
	jp = aaW
kT:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = jp
	if jp == 0 {
		goto dS
	}
	CY = 0
	aaY = *(*int32)(unsafe.Add(a, uint32(b)+200))
	CZ = Fn8788(m, aaY, jp, CY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = CZ
	if CZ != 0 {
		goto kU
	}
	bS = 0
	h = l2
	i = bS
	j = ad
	k = e
	g = bS
	l = CV
	n = c
	o = bS
	p = bS
	q = bS
	r = bS
	s = bS
	t = bS
	u = bS
	v = bS
	w = CY
	x = bS
	y = bS
	z = bk
	A = by
	B = ct
	C = cs
	D = bx
	E = bF
	F = bG
	G = bH
	H = bI
	I = bA
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
kO:
	od = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = od
	fW = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	Am = *(*int32)(unsafe.Add(a, uint32(od)))
	if 1073741823 < Am {
		goto kV
	}
	*(*int32)(unsafe.Add(a, uint32(od))) = Am + 1
kV:
	An = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < An {
		goto kW
	}
	*(*int32)(unsafe.Add(a, uint32(fW))) = An + 1
kW:
	oe = 2
	of = b + 128
	Ao = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < Ao {
		d6 = fW
		iT = of
		iU = oe
		goto bx
	}
	Ap = Ao + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = Ap
	if Ap != 0 {
		d6 = fW
		iT = of
		iU = oe
		goto bx
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
	d6 = fW
	iT = of
	iU = oe
	goto bx
kP:
	At = 0
	Au = m.Env.PyObject_IsTrue(m, d7)
	a = m.M
	if !(At <= Au) {
		fp = 198
		fq = At
		goto l
	}
	YQ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	iV = YQ
	Av = base.B2i32(Au == 0)
	goto kQ
q:
	aaR = *(*int32)(unsafe.Add(a, uint32(b)+200))
	oc = aaR
	bk = gc
	by = gd
	cs = bB
	ct = bR
	goto ek
kR:
	YS = m.G1
	YT = *(*int32)(unsafe.Add(a, uint32(YS)+uint32(_consts[143])))
	Ay = Fn8622(m, YT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Ay
	if Ay == 0 {
		tB = ds
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = l4
	Az = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < Az {
		goto kX
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = Az + 1
kX:
	YU = m.G1
	YV = *(*int32)(unsafe.Add(a, uint32(YU)+uint32(_consts[144])))
	og = Fn8622(m, YV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = og
	if og == 0 {
		tB = ds
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = og
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l4
	YW = m.G1
	YX = *(*int32)(unsafe.Add(a, uint32(YW)+uint32(_consts[77])))
	AA = 0
	YY = m.Env.PyObject_VectorcallMethod(m, YX, b+128, int32(-2147483645), AA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = YY
	Fn8603(m, l4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = AA
	oh = *(*int32)(unsafe.Add(a, uint32(b)+172))
	AB = *(*int32)(unsafe.Add(a, uint32(oh)))
	if 1073741823 < AB {
		goto ep
	}
	AC = AB + -1
	*(*int32)(unsafe.Add(a, uint32(oh))) = AC
	if AC != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, oh)
	a = m.M
ep:
	AD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = AD
	YZ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if YZ == 0 {
		k5 = 200
		k6 = AD
		goto C
	}
	oi = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Y0 = *(*int32)(unsafe.Add(a, uint32(oi)+4))
	Y1 = m.G22
	if Y0 == Y1 {
		goto kY
	}
	iW = -2147483646
	fY = 0
	iX = aB
by:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fY
	Y2 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Y2
	Y3 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Y4 = Fn8623(m, Y3, iX, iW, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Y4
	Fn8603(m, fY)
	a = m.M
	on = *(*int32)(unsafe.Add(a, uint32(b)+188))
	AI = *(*int32)(unsafe.Add(a, uint32(on)))
	if 1073741823 < AI {
		goto eq
	}
	AJ = AI + -1
	*(*int32)(unsafe.Add(a, uint32(on))) = AJ
	if AJ != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, on)
	a = m.M
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	oo = *(*int32)(unsafe.Add(a, uint32(b)+192))
	AK = *(*int32)(unsafe.Add(a, uint32(oo)))
	if 1073741823 < AK {
		goto er
	}
	AL = AK + -1
	*(*int32)(unsafe.Add(a, uint32(oo))) = AL
	if AL != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, oo)
	a = m.M
er:
	iY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = iY
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if d8 == iY {
		tB = iY
		goto bo
	}
	Y5 = m.G12
	if d8 == Y5 {
		goto es
	}
	Y6 = m.G11
	if d8 == Y6 {
		goto es
	}
	Y7 = m.G5
	if d8 != Y7 {
		goto kZ
	}
es:
	Y8 = m.G12
	iZ = d8
	AO = base.B2i32(d8 != Y8)
k0:
	AP = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < AP {
		goto et
	}
	AQ = AP + -1
	*(*int32)(unsafe.Add(a, uint32(iZ))) = AQ
	if AQ != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
et:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	if AO != 0 {
		goto k1
	}
	Za = m.Env.PySet_Add(m, ac, bB)
	a = m.M
	if Za != -1 {
		gc = bk
		gd = by
		goto q
	}
	k7 = iY
	k8 = 201
	goto B
kY:
	oj = *(*int32)(unsafe.Add(a, uint32(oi)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(oi)+12))
	AE = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < AE {
		goto k2
	}
	*(*int32)(unsafe.Add(a, uint32(fX))) = AE + 1
k2:
	AF = *(*int32)(unsafe.Add(a, uint32(oj)))
	if 1073741823 < AF {
		goto k3
	}
	*(*int32)(unsafe.Add(a, uint32(oj))) = AF + 1
k3:
	ok = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = oj
	ol = 3
	om = b + 128
	AG = *(*int32)(unsafe.Add(a, uint32(ok)))
	if 1073741823 < AG {
		iW = ol
		fY = fX
		iX = om
		goto by
	}
	AH = AG + -1
	*(*int32)(unsafe.Add(a, uint32(ok))) = AH
	if AH != 0 {
		iW = ol
		fY = fX
		iX = om
		goto by
	}
	m.Env.X_Py_Dealloc(m, ok)
	a = m.M
	iW = ol
	fY = fX
	iX = om
	goto by
kZ:
	AM = 0
	AN = m.Env.PyObject_IsTrue(m, d8)
	a = m.M
	if !(AM <= AN) {
		fp = 200
		fq = AM
		goto l
	}
	Y9 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	iZ = Y9
	AO = base.B2i32(AN == 0)
	goto k0
k1:
	op = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = op
	Zb = m.G1
	Zc = *(*int32)(unsafe.Add(a, uint32(Zb)+uint32(_consts[145])))
	fZ = Fn8622(m, Zc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fZ
	if fZ == op {
		Nb = op
		goto dE
	}
	Zd = *(*int32)(unsafe.Add(a, uint32(fZ)+4))
	Ze = m.G22
	if Zd != Ze {
		i0 = -2147483647
		i1 = aB
		goto bz
	}
	oq = *(*int32)(unsafe.Add(a, uint32(fZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = oq
	or = *(*int32)(unsafe.Add(a, uint32(fZ)+8))
	AR = *(*int32)(unsafe.Add(a, uint32(oq)))
	if 1073741823 < AR {
		goto k4
	}
	*(*int32)(unsafe.Add(a, uint32(oq))) = AR + 1
k4:
	AS = *(*int32)(unsafe.Add(a, uint32(or)))
	if 1073741823 < AS {
		goto k5
	}
	*(*int32)(unsafe.Add(a, uint32(or))) = AS + 1
k5:
	os = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = or
	ot = 2
	ou = b + 128
	AT = *(*int32)(unsafe.Add(a, uint32(os)))
	if 1073741823 < AT {
		i0 = ot
		i1 = ou
		goto bz
	}
	AU = AT + -1
	*(*int32)(unsafe.Add(a, uint32(os))) = AU
	if AU != 0 {
		i0 = ot
		i1 = ou
		goto bz
	}
	m.Env.X_Py_Dealloc(m, os)
	a = m.M
	i0 = ot
	i1 = ou
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bB
	Zf = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Zf
	Zg = *(*int32)(unsafe.Add(a, uint32(b)+188))
	AV = 0
	Zh = Fn8623(m, Zg, i1, i0, AV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Zh
	Zi = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn8603(m, Zi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = AV
	ov = *(*int32)(unsafe.Add(a, uint32(b)+188))
	AW = *(*int32)(unsafe.Add(a, uint32(ov)))
	if 1073741823 < AW {
		goto eu
	}
	AX = AW + -1
	*(*int32)(unsafe.Add(a, uint32(ov))) = AX
	if AX != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, ov)
	a = m.M
eu:
	ow = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ow
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if d9 == ow {
		Nb = ow
		goto dE
	}
	Zj = m.G12
	if d9 == Zj {
		goto ev
	}
	Zk = m.G11
	if d9 == Zk {
		goto ev
	}
	Zl = m.G5
	if d9 != Zl {
		goto k6
	}
ev:
	Zm = m.G12
	A0 = base.B2i32(d9 != Zm)
	i2 = d9
k7:
	A1 = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < A1 {
		goto ew
	}
	A2 = A1 + -1
	*(*int32)(unsafe.Add(a, uint32(i2))) = A2
	if A2 != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	if A0 != 0 {
		goto k8
	}
	ox = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ox
	Zo = m.G1
	Zp = *(*int32)(unsafe.Add(a, uint32(Zo)+uint32(_consts[146])))
	f0 = Fn8622(m, Zp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = f0
	if f0 == ox {
		Na = ox
		goto dF
	}
	Zq = *(*int32)(unsafe.Add(a, uint32(f0)+4))
	Zr = m.G22
	if Zq != Zr {
		i3 = -2147483646
		i4 = aB
		goto bA
	}
	oy = *(*int32)(unsafe.Add(a, uint32(f0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = oy
	oz = *(*int32)(unsafe.Add(a, uint32(f0)+8))
	A3 = *(*int32)(unsafe.Add(a, uint32(oy)))
	if 1073741823 < A3 {
		goto k9
	}
	*(*int32)(unsafe.Add(a, uint32(oy))) = A3 + 1
k9:
	A4 = *(*int32)(unsafe.Add(a, uint32(oz)))
	if 1073741823 < A4 {
		goto la
	}
	*(*int32)(unsafe.Add(a, uint32(oz))) = A4 + 1
la:
	oA = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = oz
	oB = 3
	oC = b + 128
	A5 = *(*int32)(unsafe.Add(a, uint32(oA)))
	if 1073741823 < A5 {
		i3 = oB
		i4 = oC
		goto bA
	}
	A6 = A5 + -1
	*(*int32)(unsafe.Add(a, uint32(oA))) = A6
	if A6 != 0 {
		i3 = oB
		i4 = oC
		goto bA
	}
	m.Env.X_Py_Dealloc(m, oA)
	a = m.M
	i3 = oB
	i4 = oC
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l3
	Zs = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Zs
	Zt = *(*int32)(unsafe.Add(a, uint32(b)+192))
	A7 = 0
	Zu = Fn8623(m, Zt, i4, i3, A7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Zu
	Zv = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn8603(m, Zv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = A7
	oD = *(*int32)(unsafe.Add(a, uint32(b)+192))
	A8 = *(*int32)(unsafe.Add(a, uint32(oD)))
	if 1073741823 < A8 {
		goto ex
	}
	A9 = A8 + -1
	*(*int32)(unsafe.Add(a, uint32(oD))) = A9
	if A9 != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, oD)
	a = m.M
ex:
	i5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if i6 == i5 {
		Na = i5
		goto dF
	}
	Ba = *(*int32)(unsafe.Add(a, uint32(i6)))
	if 1073741823 < Ba {
		goto ey
	}
	Bb = Ba + -1
	*(*int32)(unsafe.Add(a, uint32(i6))) = Bb
	if Bb != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, i6)
	a = m.M
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l4
	Bc = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < Bc {
		goto lb
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = Bc + 1
lb:
	Zw = m.G1
	Zx = *(*int32)(unsafe.Add(a, uint32(Zw)+uint32(_consts[144])))
	oE = Fn8622(m, Zx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = oE
	if oE != 0 {
		goto lc
	}
	k5 = 204
	k6 = i5
	goto C
k6:
	AY = 0
	AZ = m.Env.PyObject_IsTrue(m, d9)
	a = m.M
	if !(AY <= AZ) {
		fp = 202
		fq = AY
		goto l
	}
	Zn = *(*int32)(unsafe.Add(a, uint32(b)+204))
	A0 = base.B2i32(AZ == 0)
	i2 = Zn
	goto k7
K:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	gc = jn
	gd = jo
	goto q
ez:
	jn = CQ
	jo = CR
	goto K
eA:
	m.Env.X_Py_Dealloc(m, CO)
	a = m.M
	CQ = CN
	CR = CP
	goto ez
k8:
	o9 = 0
	Cu = m.Env.PySequence_Contains(m, l4, bB)
	a = m.M
	if Cu < o9 {
		goto dP
	}
	if Cu != 0 {
		gc = bk
		gd = by
		goto q
	}
	aaB = m.G1
	Cv = *(*int32)(unsafe.Add(a, uint32(aaB)+uint32(_consts[147])))
	aaC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Cw = *(*int32)(unsafe.Add(a, uint32(aaC)+72))
	if Cw == 0 {
		goto ld
	}
	aaD = m.T0[Cw].(func(*base.Module, int32, int32) int32)(m, d, Cv)
	a = m.M
	cy = aaD
le:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cy
	if cy == 0 {
		goto dP
	}
	aaF = m.G12
	if cy == aaF {
		goto eB
	}
	aaG = m.G11
	if cy == aaG {
		goto eB
	}
	aaH = m.G5
	if cy != aaH {
		goto lf
	}
eB:
	aaI = m.G12
	Cz = base.B2i32(cy != aaI)
	jk = cy
lg:
	CA = *(*int32)(unsafe.Add(a, uint32(jk)))
	if 1073741823 < CA {
		goto eC
	}
	CB = CA + -1
	*(*int32)(unsafe.Add(a, uint32(jk))) = CB
	if CB != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, jk)
	a = m.M
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	if Cz != 0 {
		gc = bk
		gd = by
		goto q
	}
	aaK = m.G1
	aaL = *(*int32)(unsafe.Add(a, uint32(aaK)+uint32(_consts[148])))
	f9 = Fn8622(m, aaL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = f9
	if f9 == 0 {
		Mr = o9
		goto dQ
	}
	aaM = *(*int32)(unsafe.Add(a, uint32(f9)+4))
	aaN = m.G22
	if aaM == aaN {
		goto lh
	}
	jl = -2147483648
	gb = 0
	jm = aB
bB:
	CG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = CG
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gb
	aaO = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aaP = Fn8623(m, aaO, jm, jl, CG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aaP
	Fn8603(m, gb)
	a = m.M
	pe = *(*int32)(unsafe.Add(a, uint32(b)+192))
	CH = *(*int32)(unsafe.Add(a, uint32(pe)))
	if 1073741823 < CH {
		goto eD
	}
	CI = CH + -1
	*(*int32)(unsafe.Add(a, uint32(pe))) = CI
	if CI != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, pe)
	a = m.M
eD:
	pf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = pf
	CJ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if CJ == pf {
		Mr = pf
		goto dQ
	}
	CK = 0
	aaQ = m.Env.PyDict_SetItem(m, f, bB, CJ)
	a = m.M
	if CK <= aaQ {
		goto li
	}
	fp = 222
	fq = CK
	goto l
lc:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = oE
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bB
	Zy = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Zy
	Zz = m.G1
	ZA = *(*int32)(unsafe.Add(a, uint32(Zz)+uint32(_consts[77])))
	Bd = 0
	ZB = m.Env.PyObject_VectorcallMethod(m, ZA, b+128, int32(-2147483645), Bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ZB
	ZC = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn8603(m, ZC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Bd
	oF = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Be = *(*int32)(unsafe.Add(a, uint32(oF)))
	if 1073741823 < Be {
		goto eE
	}
	Bf = Be + -1
	*(*int32)(unsafe.Add(a, uint32(oF))) = Bf
	if Bf != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, oF)
	a = m.M
eE:
	Bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Bg
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if b6 == 0 {
		fp = 204
		fq = Bg
		goto l
	}
	Fn8603(m, by)
	a = m.M
	i7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = i7
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i7
	ZD = m.G1
	ZE = *(*int32)(unsafe.Add(a, uint32(ZD)+uint32(_consts[149])))
	cu = Fn8622(m, ZE)
	a = m.M
	if cu == i7 {
		k4 = i7
		goto D
	}
	oG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = oG
	ZF = m.G1
	ZG = *(*int32)(unsafe.Add(a, uint32(ZF)+uint32(_consts[150])))
	cv = Fn8622(m, ZG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cv
	if cv == oG {
		MI = oG
		goto dJ
	}
	ZH = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	ZI = m.G22
	if ZH == ZI {
		goto lj
	}
	oI = 0
	f1 = cv
	Bl = aB
	Bm = -2147483647
lk:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = oI
	Bn = 0
	ZJ = Fn8623(m, f1, Bl, Bm, Bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ZJ
	Fn8603(m, oI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = Bn
	Bo = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < Bo {
		goto eF
	}
	Bp = Bo + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = Bp
	if Bp != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
eF:
	oJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = oJ
	ZK = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ZK == oJ {
		MI = oJ
		goto dJ
	}
	ZL = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	ZM = m.G22
	if ZL == ZM {
		goto ll
	}
	i9 = -2147483647
	ea = cu
	ja = aB
bC:
	ZN = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ZN
	ZO = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ZO
	Bu = 0
	ZP = Fn8623(m, ea, ja, i9, Bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ZP
	ZQ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn8603(m, ZQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Bu
	oN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Bv = *(*int32)(unsafe.Add(a, uint32(oN)))
	if 1073741823 < Bv {
		goto eG
	}
	Bw = Bv + -1
	*(*int32)(unsafe.Add(a, uint32(oN))) = Bw
	if Bw != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, oN)
	a = m.M
eG:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	Bx = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < Bx {
		goto eH
	}
	By = Bx + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = By
	if By != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
eH:
	jb = 0
	eb = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if eb == jb {
		k4 = jb
		goto D
	}
	ZR = m.G12
	if eb == ZR {
		goto eI
	}
	ZS = m.G11
	if eb == ZS {
		goto eI
	}
	ZT = m.G5
	if eb != ZT {
		goto lm
	}
eI:
	ZU = m.G12
	BB = base.B2i32(eb != ZU)
	jc = eb
ln:
	BC = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < BC {
		goto eJ
	}
	BD = BC + -1
	*(*int32)(unsafe.Add(a, uint32(jc))) = BD
	if BD != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, jc)
	a = m.M
eJ:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	if BB != 0 {
		goto lo
	}
	ZW = m.G1
	ZX = *(*int32)(unsafe.Add(a, uint32(ZW)+uint32(_consts[151])))
	f3 = Fn8622(m, ZX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f3
	if f3 == 0 {
		k4 = jb
		goto D
	}
	ZY = *(*int32)(unsafe.Add(a, uint32(f3)+4))
	ZZ = m.G22
	if ZY == ZZ {
		goto lp
	}
	jd = -2147483647
	f5 = 0
	je = aB
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = f5
	Z0 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Z1 = Fn8623(m, Z0, je, jd, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Z1
	Fn8603(m, f5)
	a = m.M
	oS = *(*int32)(unsafe.Add(a, uint32(b)+172))
	BI = *(*int32)(unsafe.Add(a, uint32(oS)))
	if 1073741823 < BI {
		goto eK
	}
	BJ = BI + -1
	*(*int32)(unsafe.Add(a, uint32(oS))) = BJ
	if BJ != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, oS)
	a = m.M
eK:
	BK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = BK
	BL = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if BL != 0 {
		cx = BL
		goto eL
	}
	b7 = 0
	MX = b7
	MY = b7
	MZ = 205
	M0 = b7
	M1 = b7
	M2 = b7
	M3 = b7
	M4 = b7
	M5 = b7
	M6 = b7
	M7 = b7
	M8 = BK
	goto dG
lj:
	i8 = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	oH = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	Bh = *(*int32)(unsafe.Add(a, uint32(oH)))
	if 1073741823 < Bh {
		goto lq
	}
	*(*int32)(unsafe.Add(a, uint32(oH))) = Bh + 1
lq:
	Bi = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < Bi {
		goto lr
	}
	*(*int32)(unsafe.Add(a, uint32(i8))) = Bi + 1
lr:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = i8
	Bj = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < Bj {
		goto eM
	}
	Bk = Bj + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = Bk
	if Bk != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
eM:
	oI = oH
	f1 = i8
	Bl = b + 128
	Bm = 2
	goto lk
ll:
	oK = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = oK
	f2 = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	Bq = *(*int32)(unsafe.Add(a, uint32(oK)))
	if 1073741823 < Bq {
		goto ls
	}
	*(*int32)(unsafe.Add(a, uint32(oK))) = Bq + 1
ls:
	Br = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < Br {
		goto lt
	}
	*(*int32)(unsafe.Add(a, uint32(f2))) = Br + 1
lt:
	oL = 2
	oM = b + 128
	Bs = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < Bs {
		i9 = oL
		ea = f2
		ja = oM
		goto bC
	}
	Bt = Bs + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = Bt
	if Bt != 0 {
		i9 = oL
		ea = f2
		ja = oM
		goto bC
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	i9 = oL
	ea = f2
	ja = oM
	goto bC
lm:
	Bz = 0
	BA = m.Env.PyObject_IsTrue(m, eb)
	a = m.M
	if !(Bz <= BA) {
		cw = 0
		MM = cw
		MN = cw
		MO = 205
		MP = cw
		MQ = cw
		MR = cw
		MS = cw
		MT = cw
		MU = cw
		MV = cw
		MW = Bz
		goto dH
	}
	ZV = *(*int32)(unsafe.Add(a, uint32(b)+188))
	BB = base.B2i32(BA == 0)
	jc = ZV
	goto ln
eL:
	jf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = jf
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cx
	Fn8603(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = jf
	du = Fn8784(m, aD, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = du
	if du != 0 {
		goto lu
	}
	k2 = 207
	k3 = jf
	goto E
lo:
	oT = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = oT
	if oT == 0 {
		k4 = jb
		goto D
	}
	BM = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < BM {
		oU = oT
		goto lv
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = BM + 1
	Z2 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	oU = Z2
lv:
	*(*int32)(unsafe.Add(a, uint32(oU)+16)) = bR
	cx = oU
	goto eL
lp:
	oO = *(*int32)(unsafe.Add(a, uint32(f3)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+12))
	BE = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < BE {
		goto lw
	}
	*(*int32)(unsafe.Add(a, uint32(f4))) = BE + 1
lw:
	BF = *(*int32)(unsafe.Add(a, uint32(oO)))
	if 1073741823 < BF {
		goto lx
	}
	*(*int32)(unsafe.Add(a, uint32(oO))) = BF + 1
lx:
	oP = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = oO
	oQ = 2
	oR = b + 128
	BG = *(*int32)(unsafe.Add(a, uint32(oP)))
	if 1073741823 < BG {
		jd = oQ
		f5 = f4
		je = oR
		goto bD
	}
	BH = BG + -1
	*(*int32)(unsafe.Add(a, uint32(oP))) = BH
	if BH != 0 {
		jd = oQ
		f5 = f4
		je = oR
		goto bD
	}
	m.Env.X_Py_Dealloc(m, oP)
	a = m.M
	jd = oQ
	f5 = f4
	je = oR
	goto bD
lu:
	Z3 = m.G12
	if du == Z3 {
		goto eN
	}
	Z4 = m.G11
	if du == Z4 {
		goto eN
	}
	Z5 = m.G5
	if du != Z5 {
		goto ly
	}
eN:
	Z6 = m.G12
	jg = du
	BP = base.B2i32(du != Z6)
lz:
	BQ = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < BQ {
		goto eO
	}
	BR = BQ + -1
	*(*int32)(unsafe.Add(a, uint32(jg))) = BR
	if BR != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, jg)
	a = m.M
eO:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	if BP != 0 {
		goto bE
	}
	Z8 = m.G1
	Z9 = *(*int32)(unsafe.Add(a, uint32(Z8)+uint32(_consts[152])))
	oV = Fn8622(m, Z9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = oV
	if oV == 0 {
		Mu = jf
		goto dL
	}
	oW = 0
	BS = Fn8785(m, bR, oV)
	a = m.M
	if BS < oW {
		Mu = oW
		goto dL
	}
	oX = *(*int32)(unsafe.Add(a, uint32(b)+204))
	BT = *(*int32)(unsafe.Add(a, uint32(oX)))
	if 1073741823 < BT {
		goto eP
	}
	BU = BT + -1
	*(*int32)(unsafe.Add(a, uint32(oX))) = BU
	if BU != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, oX)
	a = m.M
eP:
	BV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = BV
	if BS == BV {
		goto bE
	}
	oY = Fn8786(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = oY
	if oY == 0 {
		goto dM
	}
	BW = Fn8787(m, oY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = BW
	if BW == 0 {
		goto dM
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	BX = *(*int32)(unsafe.Add(a, uint32(oZ)))
	if 1073741823 < BX {
		goto eQ
	}
	BY = BX + -1
	*(*int32)(unsafe.Add(a, uint32(oZ))) = BY
	if BY != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, oZ)
	a = m.M
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	aaa = m.G12
	eW = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if aaa == eW {
		goto eR
	}
	aab = m.G11
	if eW == aab {
		goto eR
	}
	aac = m.G5
	if eW != aac {
		goto lA
	}
eR:
	aad = m.G12
	jh = eW
	B1 = base.B2i32(eW != aad)
lB:
	B2 = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < B2 {
		goto eS
	}
	B3 = B2 + -1
	*(*int32)(unsafe.Add(a, uint32(jh))) = B3
	if B3 != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, jh)
	a = m.M
eS:
	B4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = B4
	if B1 == B4 {
		goto bE
	}
	aaf = *(*int32)(unsafe.Add(a, uint32(b)+200))
	oc = aaf
	bk = cx
	by = b6
	cs = bB
	ct = bR
	goto ek
ly:
	BN = 0
	BO = m.Env.PyObject_IsTrue(m, du)
	a = m.M
	if !(BN <= BO) {
		tz = 207
		tA = BN
		goto bp
	}
	Z7 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	jg = Z7
	BP = base.B2i32(BO == 0)
	goto lz
bE:
	o0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = o0
	aag = m.G1
	aah = *(*int32)(unsafe.Add(a, uint32(aag)+uint32(_consts[153])))
	f6 = Fn8622(m, aah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f6
	if f6 == o0 {
		goto dN
	}
	aai = m.G1
	B5 = *(*int32)(unsafe.Add(a, uint32(aai)+uint32(_consts[154])))
	aaj = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	B6 = *(*int32)(unsafe.Add(a, uint32(aaj)+72))
	if B6 == 0 {
		goto lC
	}
	aak = m.T0[B6].(func(*base.Module, int32, int32) int32)(m, f6, B5)
	a = m.M
	b8 = aak
lD:
	if b8 == 0 {
		goto dN
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	B7 = *(*int32)(unsafe.Add(a, uint32(o1)))
	if 1073741823 < B7 {
		goto eT
	}
	B8 = B7 + -1
	*(*int32)(unsafe.Add(a, uint32(o1))) = B8
	if B8 != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, o1)
	a = m.M
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ae
	B9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < B9 {
		Ca = ae
		goto lE
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = B9 + 1
	aam = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Ca = aam
lE:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Ca
	o2 = 0
	aan = m.G1
	aao = *(*int32)(unsafe.Add(a, uint32(aan)+uint32(_consts[110])))
	aap = m.Env.PyObject_VectorcallMethod(m, aao, b+128, int32(-2147483646), o2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aap
	aaq = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn8603(m, aaq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = o2
	aar = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aar != 0 {
		goto lF
	}
	Cp = b8
	Cq = 218
lG:
	b0 = 0
	k9 = b0
	la = Cp
	lb = Cq
	lc = o2
	ld = b0
	le = b0
	lf = b0
	lg = b0
	lh = b0
	li = b0
	lj = b0
	lk = b0
	ll = b0
	lm = b0
	ln = cx
	lo = b6
	goto A
lA:
	BZ = 0
	B0 = m.Env.PyObject_IsTrue(m, eW)
	a = m.M
	if !(BZ <= B0) {
		tz = 210
		tA = BZ
		goto bp
	}
	aae = *(*int32)(unsafe.Add(a, uint32(b)+188))
	jh = aae
	B1 = base.B2i32(B0 == 0)
	goto lB
lC:
	aal = m.Env.PyObject_GetAttr(m, f6, B5)
	a = m.M
	b8 = aal
	goto lD
lH:
	Cr = 0
	aaA = m.Env.PyDict_SetItem(m, c, bB, Cn)
	a = m.M
	if Cr <= aaA {
		goto lI
	}
	tz = 214
	tA = Cr
	goto bp
lF:
	aas = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	aat = m.G22
	if aas == aat {
		goto lJ
	}
	dv = b8
	ji = h0
	jj = -2147483648
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bB
	aau = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aau
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d
	aav = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aav
	aaw = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(aaw)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = f8
	if f8 != 0 {
		goto lK
	}
	Co = dv
lL:
	Cp = Co
	Cq = 214
	goto lG
lJ:
	o3 = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = o3
	f7 = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	Cb = *(*int32)(unsafe.Add(a, uint32(o3)))
	if 1073741823 < Cb {
		goto lM
	}
	*(*int32)(unsafe.Add(a, uint32(o3))) = Cb + 1
lM:
	Cc = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < Cc {
		goto lN
	}
	*(*int32)(unsafe.Add(a, uint32(f7))) = Cc + 1
lN:
	o4 = 1
	o5 = b + 128
	Cd = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < Cd {
		dv = f7
		ji = o5
		jj = o4
		goto bF
	}
	Ce = Cd + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = Ce
	if Ce != 0 {
		dv = f7
		ji = o5
		jj = o4
		goto bF
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	dv = f7
	ji = o5
	jj = o4
	goto bF
lK:
	Cf = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < Cf {
		Cg = f8
		goto lO
	}
	*(*int32)(unsafe.Add(a, uint32(f8))) = Cf + 1
	aax = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Cg = aax
lO:
	aay = m.Env.PyObject_Vectorcall(m, dv, ji, jj, Cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aay
	aaz = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn8603(m, aaz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	o6 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Ch = *(*int32)(unsafe.Add(a, uint32(o6)))
	if 1073741823 < Ch {
		goto eU
	}
	Ci = Ch + -1
	*(*int32)(unsafe.Add(a, uint32(o6))) = Ci
	if Ci != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, o6)
	a = m.M
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	o7 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Cj = *(*int32)(unsafe.Add(a, uint32(o7)))
	if 1073741823 < Cj {
		goto eV
	}
	Ck = Cj + -1
	*(*int32)(unsafe.Add(a, uint32(o7))) = Ck
	if Ck != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, o7)
	a = m.M
eV:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	Cl = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < Cl {
		goto eW
	}
	Cm = Cl + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = Cm
	if Cm != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
eW:
	Cn = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if Cn != 0 {
		goto lH
	}
	Co = 0
	goto lL
lI:
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Cs = *(*int32)(unsafe.Add(a, uint32(o8)))
	if 1073741823 < Cs {
		CQ = cx
		CR = b6
		goto ez
	}
	Ct = Cs + -1
	*(*int32)(unsafe.Add(a, uint32(o8))) = Ct
	if Ct == 0 {
		CN = cx
		CO = o8
		CP = b6
		goto eA
	}
	jn = cx
	jo = b6
	goto K
ld:
	aaE = m.Env.PyObject_GetAttr(m, d, Cv)
	a = m.M
	cy = aaE
	goto le
lf:
	Cx = 0
	Cy = m.Env.PyObject_IsTrue(m, cy)
	a = m.M
	if !(Cx <= Cy) {
		fp = 221
		fq = Cx
		goto l
	}
	aaJ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Cz = base.B2i32(Cy == 0)
	jk = aaJ
	goto lg
lh:
	pa = *(*int32)(unsafe.Add(a, uint32(f9)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	CC = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < CC {
		goto lP
	}
	*(*int32)(unsafe.Add(a, uint32(ga))) = CC + 1
lP:
	CD = *(*int32)(unsafe.Add(a, uint32(pa)))
	if 1073741823 < CD {
		goto lQ
	}
	*(*int32)(unsafe.Add(a, uint32(pa))) = CD + 1
lQ:
	pb = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = pa
	pc = 1
	pd = b + 128
	CE = *(*int32)(unsafe.Add(a, uint32(pb)))
	if 1073741823 < CE {
		jl = pc
		gb = ga
		jm = pd
		goto bB
	}
	CF = CE + -1
	*(*int32)(unsafe.Add(a, uint32(pb))) = CF
	if CF != 0 {
		jl = pc
		gb = ga
		jm = pd
		goto bB
	}
	m.Env.X_Py_Dealloc(m, pb)
	a = m.M
	jl = pc
	gb = ga
	jm = pd
	goto bB
li:
	pg = *(*int32)(unsafe.Add(a, uint32(b)+188))
	CL = *(*int32)(unsafe.Add(a, uint32(pg)))
	if 1073741823 < CL {
		jn = bk
		jo = by
		goto K
	}
	CM = CL + -1
	*(*int32)(unsafe.Add(a, uint32(pg))) = CM
	if CM != 0 {
		jn = bk
		jo = by
		goto K
	}
	CN = bk
	CO = pg
	CP = by
	goto eA
kS:
	aaX = m.Env.PyObject_GetAttr(m, d, CW)
	a = m.M
	jp = aaX
	goto kT
kU:
	pj = *(*int32)(unsafe.Add(a, uint32(b)+200))
	C0 = *(*int32)(unsafe.Add(a, uint32(pj)))
	if 1073741823 < C0 {
		goto eX
	}
	C1 = C0 + -1
	*(*int32)(unsafe.Add(a, uint32(pj))) = C1
	if C1 != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, pj)
	a = m.M
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	pk = *(*int32)(unsafe.Add(a, uint32(b)+188))
	C2 = *(*int32)(unsafe.Add(a, uint32(pk)))
	if 1073741823 < C2 {
		goto eY
	}
	C3 = C2 + -1
	*(*int32)(unsafe.Add(a, uint32(pk))) = C3
	if C3 != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, pk)
	a = m.M
eY:
	pl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aaZ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aaZ
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	C4 = *(*int32)(unsafe.Add(a, uint32(pl)))
	if 1073741823 < C4 {
		goto eZ
	}
	C5 = C4 + -1
	*(*int32)(unsafe.Add(a, uint32(pl))) = C5
	if C5 != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, pl)
	a = m.M
eZ:
	pm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = pm
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = pm
	aa0 = m.G5
	if l4 != aa0 {
		goto lR
	}
	C6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C6 + 14935
	aa1 = m.G4
	aa2 = *(*int32)(unsafe.Add(a, uint32(aa1)))
	aa3 = m.Env.PyErr_Format(m, aa2, C6+104551, b+112)
	a = m.M
	C9 = 225
lS:
	dw = 0
	Mh = pm
	Mi = dw
	Mj = C9
	Mk = dw
	Ml = dw
	Mm = dw
	Mn = dw
	Mo = dw
	Mp = dw
	Mq = dw
	goto dR
lT:
	aa6 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn8603(m, aa6)
	a = m.M
	Da = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Da
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ge
	jq = ge
	bC = ge
	jr = by
	Db = Da
	eX = ge
lU:
	cz = 0
	aa7 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aa8 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	aa9 = Fn8780(m, Db, aa7, b+196, b+188, b+200, aa8)
	a = m.M
	switch aa9 + 1 {
	case 0:
		h = l2
		i = cz
		j = ad
		k = e
		g = ge
		l = C8
		n = c
		o = cz
		p = cz
		q = cz
		r = cz
		s = cz
		t = cz
		u = cz
		v = cz
		w = bC
		x = eX
		y = jq
		z = bk
		A = jr
		B = ct
		C = cs
		D = bx
		E = bF
		F = bG
		G = bH
		H = bI
		I = bA
		J = aD
		K = as
		L = av
		N = ae
		O = aj
		P = am
		Q = al
		R = af
		S = an
		T = ac
		U = ag
		V = ab
		W = f
		X = ah
		Y = ai
		Z = ar
		aa = d
		goto a
	case 1:
		goto lV
	default:
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn8603(m, jq)
	a = m.M
	js = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = js
	ec = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn8603(m, jr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = js
	Dc = Fn8789(m, ak, ac)
	a = m.M
	if Dc < js {
		goto dT
	}
	if Dc != 0 {
		goto lW
	}
	pn = m.G11
	Dd = *(*int32)(unsafe.Add(a, uint32(pn)))
	if Dd < 1073741824 {
		Dj = Dd
		po = pn
		goto e0
	}
	bJ = pn
e1:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gf
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bJ
	Fn8603(m, eX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gf
	abh = m.G1
	abi = *(*int32)(unsafe.Add(a, uint32(abh)+uint32(_consts[156])))
	pp = Fn8622(m, abi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = pp
	if pp != 0 {
		goto lX
	}
	eB = 227
	eC = gf
	goto h
lR:
	aa4 = m.G1
	aa5 = *(*int32)(unsafe.Add(a, uint32(aa4)+uint32(_consts[140])))
	C7 = Fn8783(m, l4, 0, aa5, b+180, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = C7
	C8 = 225
	if C7 != 0 {
		goto lT
	}
	C9 = C8
	goto lS
m:
	aeo = *(*int32)(unsafe.Add(a, uint32(b)+192))
	jq = ak
	bC = e3
	jr = ec
	Db = aeo
	eX = bJ
	goto lU
bG:
	pG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = pG
	acA = m.G1
	acB = *(*int32)(unsafe.Add(a, uint32(acA)+uint32(_consts[145])))
	gl = Fn8622(m, acB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gl
	if gl == pG {
		jR = pG
		goto L
	}
	acC = *(*int32)(unsafe.Add(a, uint32(gl)+4))
	acD = m.G22
	if acC == acD {
		goto lY
	}
	gn = 0
	jE = -2147483647
	jF = aB
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gn
	acE = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Ep = 0
	acF = Fn8623(m, acE, jF, jE, Ep)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = acF
	Fn8603(m, gn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Ep
	pL = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Eq = *(*int32)(unsafe.Add(a, uint32(pL)))
	if 1073741823 < Eq {
		goto e2
	}
	Er = Eq + -1
	*(*int32)(unsafe.Add(a, uint32(pL))) = Er
	if Er != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, pL)
	a = m.M
e2:
	pM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = pM
	eg = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if eg == pM {
		jR = pM
		goto L
	}
	acG = m.G12
	if eg == acG {
		goto e3
	}
	acH = m.G11
	if eg == acH {
		goto e3
	}
	acI = m.G5
	if eg != acI {
		goto lZ
	}
e3:
	acJ = m.G12
	jG = eg
	Eu = base.B2i32(eg != acJ)
l0:
	Ev = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < Ev {
		goto e4
	}
	Ew = Ev + -1
	*(*int32)(unsafe.Add(a, uint32(jG))) = Ew
	if Ew != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, jG)
	a = m.M
e4:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	if Eu != 0 {
		e3 = bC
		goto m
	}
	Ex = 0
	Ey = m.Env.PySequence_Contains(m, bx, ak)
	a = m.M
	if Ey < Ex {
		jR = Ex
		goto L
	}
	if Ey != 0 {
		e3 = bC
		goto m
	}
	acL = m.G12
	if bJ == acL {
		goto l1
	}
	acM = m.G11
	if bJ != acM {
		goto l2
	}
l1:
	acN = m.G12
	EA = base.B2i32(bJ == acN)
l3:
	if EA == 0 {
		e3 = bC
		goto m
	}
	EB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = EB
	acO = m.G1
	acP = *(*int32)(unsafe.Add(a, uint32(acO)+uint32(_consts[146])))
	cD = Fn8622(m, acP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cD
	if cD != 0 {
		goto l4
	}
	eB = 237
	eC = EB
	goto h
e5:
	if D3 == 0 {
		goto bG
	}
	acs = m.G1
	act = *(*int32)(unsafe.Add(a, uint32(acs)+uint32(_consts[148])))
	cC = Fn8622(m, act)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cC
	if cC != 0 {
		goto l5
	}
	eB = 235
	eC = pB
	goto h
lV:
	pC = *(*int32)(unsafe.Add(a, uint32(b)+192))
	D1 = *(*int32)(unsafe.Add(a, uint32(pC)))
	if 1073741823 < D1 {
		goto e6
	}
	D2 = D1 + -1
	*(*int32)(unsafe.Add(a, uint32(pC))) = D2
	if D2 != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, pC)
	a = m.M
e6:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	a2 = bC
	a3 = eX
	a4 = jq
	a5 = bk
	a6 = jr
	a7 = ct
	a8 = cs
	a9 = bx
	ba = bF
	bb = bG
	bc = bH
	bd = bI
	be = bA
	goto dv
e0:
	*(*int32)(unsafe.Add(a, uint32(po))) = Dj + 1
	bJ = po
	goto e1
lW:
	dx = Fn8784(m, aD, ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dx
	if dx == 0 {
		goto dT
	}
	aba = m.G12
	if dx == aba {
		goto e7
	}
	abb = m.G11
	if dx == abb {
		goto e7
	}
	abc = m.G5
	if dx != abc {
		goto l6
	}
e7:
	abd = m.G12
	jt = dx
	Df = base.B2i32(dx != abd)
l7:
	Dg = *(*int32)(unsafe.Add(a, uint32(jt)))
	if 1073741823 < Dg {
		goto e8
	}
	Dh = Dg + -1
	*(*int32)(unsafe.Add(a, uint32(jt))) = Dh
	if Dh != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, jt)
	a = m.M
e8:
	abf = m.G11
	abg = m.G12
	if Df != 0 {
		goto l8
	}
	ju = abf
l9:
	Di = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < Di {
		bJ = ju
		goto e1
	}
	Dj = Di
	po = ju
	goto e0
l6:
	De = m.Env.PyObject_IsTrue(m, dx)
	a = m.M
	if !(0 <= De) {
		b9 = 0
		tm = b9
		tn = b9
		to = 226
		tp = b9
		tq = b9
		tr = b9
		ts = b9
		tt = b9
		tu = b9
		tv = b9
		tw = b9
		tx = bC
		ty = eX
		goto bq
	}
	abe = *(*int32)(unsafe.Add(a, uint32(b)+188))
	jt = abe
	Df = base.B2i32(De == 0)
	goto l7
l8:
	ju = abg
	goto l9
lX:
	Dk = m.Env.PyObject_IsInstance(m, ec, pp)
	a = m.M
	if Dk == -1 {
		dy = 0
		tc = dy
		td = dy
		te = 227
		tf = dy
		tg = dy
		th = dy
		ti = dy
		tj = dy
		tk = dy
		tl = gf
		goto br
	}
	pq = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Dl = *(*int32)(unsafe.Add(a, uint32(pq)))
	if 1073741823 < Dl {
		goto e9
	}
	Dm = Dl + -1
	*(*int32)(unsafe.Add(a, uint32(pq))) = Dm
	if Dm != 0 {
		goto e9
	}
	m.Env.X_Py_Dealloc(m, pq)
	a = m.M
e9:
	Dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Dn
	if Dk == Dn {
		goto ma
	}
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eY
	abj = m.G1
	abk = *(*int32)(unsafe.Add(a, uint32(abj)+uint32(_consts[157])))
	dz = Fn8622(m, abk)
	a = m.M
	if dz == eY {
		goto dV
	}
	abl = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	abm = m.G22
	if abl == abm {
		goto mb
	}
	jv = aB
	ed = dz
	jw = -2147483647
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ak
	abn = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = abn
	Ds = 0
	abo = Fn8623(m, ed, jv, jw, Ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = abo
	abp = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn8603(m, abp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Ds
	Dt = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < Dt {
		goto fa
	}
	Du = Dt + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = Du
	if Du != 0 {
		goto fa
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
fa:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ee == 0 {
		goto dV
	}
	abq = m.G12
	if ee == abq {
		goto fb
	}
	abr = m.G11
	if ee == abr {
		goto fb
	}
	abs = m.G5
	if ee != abs {
		goto mc
	}
fb:
	abt = m.G12
	jx = ee
	Dw = base.B2i32(ee != abt)
md:
	Dx = *(*int32)(unsafe.Add(a, uint32(jx)))
	if 1073741823 < Dx {
		goto fc
	}
	Dy = Dx + -1
	*(*int32)(unsafe.Add(a, uint32(jx))) = Dy
	if Dy != 0 {
		goto fc
	}
	m.Env.X_Py_Dealloc(m, jx)
	a = m.M
fc:
	Dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Dz
	if Dw == Dz {
		goto me
	}
	pu = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	abv = m.G25
	if pu != abv {
		goto mf
	}
	DA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < DA {
		goto mg
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = DA + 1
mg:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ak
mh:
	DB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < DB {
		goto mi
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = DB + 1
mi:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ak
mj:
	DD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < DD {
		goto mk
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = DD + 1
mk:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ak
	kF = ak
	goto dZ
ma:
	ab6 = m.G1
	DF = *(*int32)(unsafe.Add(a, uint32(ab6)+uint32(_consts[147])))
	ab7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	DG = *(*int32)(unsafe.Add(a, uint32(ab7)+72))
	if DG == 0 {
		goto ml
	}
	ab8 = m.T0[DG].(func(*base.Module, int32, int32) int32)(m, d, DF)
	a = m.M
	cA = ab8
mm:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cA
	if cA == 0 {
		kE = gf
		goto I
	}
	aca = m.G12
	if cA == aca {
		goto fd
	}
	acb = m.G11
	if cA == acb {
		goto fd
	}
	acc = m.G5
	if cA != acc {
		goto mn
	}
fd:
	acd = m.G12
	jA = cA
	DJ = base.B2i32(cA != acd)
mo:
	DK = *(*int32)(unsafe.Add(a, uint32(jA)))
	if 1073741823 < DK {
		goto fe
	}
	DL = DK + -1
	*(*int32)(unsafe.Add(a, uint32(jA))) = DL
	if DL != 0 {
		goto fe
	}
	m.Env.X_Py_Dealloc(m, jA)
	a = m.M
fe:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	if DJ != 0 {
		goto bG
	}
	px = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = px
	acf = m.G1
	acg = *(*int32)(unsafe.Add(a, uint32(acf)+uint32(_consts[157])))
	dA = Fn8622(m, acg)
	a = m.M
	if dA == px {
		kE = px
		goto I
	}
	ach = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	aci = m.G22
	if ach == aci {
		goto mp
	}
	gi = dA
	pA = 0
	DQ = aB
	DR = -2147483647
mq:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = pA
	DS = 0
	acj = Fn8623(m, gi, DQ, DR, DS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = acj
	Fn8603(m, pA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = DS
	DT = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < DT {
		goto ff
	}
	DU = DT + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = DU
	if DU != 0 {
		goto ff
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
ff:
	pB = 0
	ef = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ef == pB {
		kE = pB
		goto I
	}
	ack = m.G12
	if ef == ack {
		goto fg
	}
	acl = m.G11
	if ef == acl {
		goto fg
	}
	acm = m.G5
	if ef != acm {
		goto mr
	}
fg:
	acn = m.G12
	jB = ef
	DX = base.B2i32(ef != acn)
ms:
	DY = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < DY {
		goto fh
	}
	DZ = DY + -1
	*(*int32)(unsafe.Add(a, uint32(jB))) = DZ
	if DZ != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, jB)
	a = m.M
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	if DX != 0 {
		goto bG
	}
	acp = m.G12
	if bJ == acp {
		goto mt
	}
	acq = m.G11
	if bJ != acq {
		goto mu
	}
mt:
	acr = m.G12
	D3 = base.B2i32(bJ == acr)
	goto e5
mb:
	pr = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = pr
	gg = *(*int32)(unsafe.Add(a, uint32(dz)+8))
	Do = *(*int32)(unsafe.Add(a, uint32(pr)))
	if 1073741823 < Do {
		goto mv
	}
	*(*int32)(unsafe.Add(a, uint32(pr))) = Do + 1
mv:
	Dp = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < Dp {
		goto mw
	}
	*(*int32)(unsafe.Add(a, uint32(gg))) = Dp + 1
mw:
	ps = 2
	pt = b + 128
	Dq = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < Dq {
		jv = pt
		ed = gg
		jw = ps
		goto bI
	}
	Dr = Dq + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = Dr
	if Dr != 0 {
		jv = pt
		ed = gg
		jw = ps
		goto bI
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	jv = pt
	ed = gg
	jw = ps
	goto bI
mc:
	Dv = m.Env.PyObject_IsTrue(m, ee)
	a = m.M
	if !(0 <= Dv) {
		g4 = 228
		goto p
	}
	abu = *(*int32)(unsafe.Add(a, uint32(b)+200))
	jx = abu
	Dw = base.B2i32(Dv == 0)
	goto md
me:
	DE = 0
	ab5 = m.Env.PyDict_SetItem(m, f, ak, ec)
	a = m.M
	if DE <= ab5 {
		e3 = bC
		goto m
	}
	kN = DE
	kO = 233
	goto G
mx:
	abU = m.G24
	if pw != abU {
		goto my
	}
	abV = m.G24
	abW = *(*int32)(unsafe.Add(a, uint32(abV)+44))
	abX = m.T0[abW].(func(*base.Module, int32) int32)(m, ak)
	a = m.M
	gh = abX
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gh
	if gh != 0 {
		kF = gh
		goto dZ
	}
	eZ = 0
	s4 = eY
	s5 = eZ
	s6 = DC
	s7 = eZ
	s8 = eZ
	s9 = eZ
	ta = eZ
	tb = eZ
	goto bs
mz:
	abI = m.G24
	if pv != abI {
		goto mA
	}
	abJ = m.G24
	abK = *(*int32)(unsafe.Add(a, uint32(abJ)+44))
	abL = m.T0[abK].(func(*base.Module, int32) int32)(m, ak)
	a = m.M
	jz = abL
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jz
	DC = 231
	if jz == 0 {
		kN = eY
		kO = DC
		goto G
	}
	pw = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	abT = m.G25
	if pw != abT {
		goto mx
	}
	goto mj
mf:
	abw = m.G24
	if pu != abw {
		goto mB
	}
	abx = m.G24
	aby = *(*int32)(unsafe.Add(a, uint32(abx)+44))
	abz = m.T0[aby].(func(*base.Module, int32) int32)(m, ak)
	a = m.M
	jy = abz
fk:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = jy
	if jy == 0 {
		goto dW
	}
	pv = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	abH = m.G25
	if pv != abH {
		goto mz
	}
	goto mh
mB:
	abA = m.G23
	if pu == abA {
		abB = m.G23
		abC = *(*int32)(unsafe.Add(a, uint32(abB)+44))
		abD = m.T0[abC].(func(*base.Module, int32) int32)(m, ak)
		a = m.M
		jy = abD
		goto fk
	}
	abE = m.G1
	abF = *(*int32)(unsafe.Add(a, uint32(abE)+uint32(_consts[158])))
	abG = m.Env.PyObject_Format(m, ak, abF)
	a = m.M
	jy = abG
	goto fk
mA:
	abM = m.G23
	if pv == abM {
		abN = m.G23
		abO = *(*int32)(unsafe.Add(a, uint32(abN)+44))
		abP = m.T0[abO].(func(*base.Module, int32) int32)(m, ak)
		a = m.M
		jz = abP
		goto fj
	}
	abQ = m.G1
	abR = *(*int32)(unsafe.Add(a, uint32(abQ)+uint32(_consts[158])))
	abS = m.Env.PyObject_Format(m, ak, abR)
	a = m.M
	jz = abS
	goto fj
my:
	abY = m.G23
	if pw == abY {
		abZ = m.G23
		ab0 = *(*int32)(unsafe.Add(a, uint32(abZ)+44))
		ab1 = m.T0[ab0].(func(*base.Module, int32) int32)(m, ak)
		a = m.M
		gh = ab1
		goto fi
	}
	ab2 = m.G1
	ab3 = *(*int32)(unsafe.Add(a, uint32(ab2)+uint32(_consts[158])))
	ab4 = m.Env.PyObject_Format(m, ak, ab3)
	a = m.M
	gh = ab4
	goto fi
ml:
	ab9 = m.Env.PyObject_GetAttr(m, d, DF)
	a = m.M
	cA = ab9
	goto mm
mn:
	DH = 0
	DI = m.Env.PyObject_IsTrue(m, cA)
	a = m.M
	if DI < DH {
		kE = DH
		goto I
	}
	ace = *(*int32)(unsafe.Add(a, uint32(b)+200))
	jA = ace
	DJ = base.B2i32(DI == 0)
	goto mo
mp:
	py = *(*int32)(unsafe.Add(a, uint32(dA)+8))
	pz = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	DM = *(*int32)(unsafe.Add(a, uint32(pz)))
	if 1073741823 < DM {
		goto mC
	}
	*(*int32)(unsafe.Add(a, uint32(pz))) = DM + 1
mC:
	DN = *(*int32)(unsafe.Add(a, uint32(py)))
	if 1073741823 < DN {
		goto mD
	}
	*(*int32)(unsafe.Add(a, uint32(py))) = DN + 1
mD:
	DO = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < DO {
		goto fl
	}
	DP = DO + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = DP
	if DP != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
fl:
	gi = py
	pA = pz
	DQ = b + 128
	DR = 2
	goto mq
mr:
	DV = 0
	DW = m.Env.PyObject_IsTrue(m, ef)
	a = m.M
	if !(DV <= DW) {
		cB = 0
		kP = cB
		kQ = cB
		kR = 234
		kS = cB
		kT = cB
		kU = cB
		kV = cB
		kW = cB
		kX = cB
		kY = cB
		kZ = DV
		k0 = bC
		goto F
	}
	aco = *(*int32)(unsafe.Add(a, uint32(b)+200))
	jB = aco
	DX = base.B2i32(DW == 0)
	goto ms
mu:
	D0 = m.Env.PyObject_IsTrue(m, bJ)
	a = m.M
	if 0 <= D0 {
		D3 = D0
		goto e5
	}
	g4 = 234
	goto p
l5:
	acu = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	acv = m.G22
	if acu == acv {
		goto mE
	}
	gj = cC
	D8 = aB
	D9 = -2147483648
	jD = 0
mF:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = jD
	acw = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(acw)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gk
	if gk == 0 {
		Ei = jD
		goto mG
	}
	Ea = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < Ea {
		Eb = gk
		goto mH
	}
	*(*int32)(unsafe.Add(a, uint32(gk))) = Ea + 1
	acx = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Eb = acx
mH:
	acy = m.Env.PyObject_Vectorcall(m, gj, D8, D9, Eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = acy
	Fn8603(m, jD)
	a = m.M
	pE = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Ec = *(*int32)(unsafe.Add(a, uint32(pE)))
	if 1073741823 < Ec {
		goto fm
	}
	Ed = Ec + -1
	*(*int32)(unsafe.Add(a, uint32(pE))) = Ed
	if Ed != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, pE)
	a = m.M
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	Ee = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < Ee {
		goto fn
	}
	Ef = Ee + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = Ef
	if Ef != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
fn:
	Eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Eg
	Eh = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if Eh != 0 {
		goto mI
	}
	Ei = Eg
mG:
	kK = Ei
	kL = 235
	kM = 0
	goto H
mE:
	jC = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	pD = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	D4 = *(*int32)(unsafe.Add(a, uint32(pD)))
	if 1073741823 < D4 {
		goto mJ
	}
	*(*int32)(unsafe.Add(a, uint32(pD))) = D4 + 1
mJ:
	D5 = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < D5 {
		goto mK
	}
	*(*int32)(unsafe.Add(a, uint32(jC))) = D5 + 1
mK:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jC
	D6 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < D6 {
		goto fo
	}
	D7 = D6 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = D7
	if D7 != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
fo:
	gj = jC
	D8 = b + 128
	D9 = 1
	jD = pD
	goto mF
mI:
	acz = m.Env.PyDict_SetItem(m, f, ak, Eh)
	a = m.M
	if !(0 <= acz) {
		g4 = 235
		goto p
	}
	pF = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Ej = *(*int32)(unsafe.Add(a, uint32(pF)))
	if 1073741823 < Ej {
		goto fp
	}
	Ek = Ej + -1
	*(*int32)(unsafe.Add(a, uint32(pF))) = Ek
	if Ek != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, pF)
	a = m.M
fp:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	e3 = bC
	goto m
L:
	eB = 236
	eC = jR
	goto h
lY:
	pH = *(*int32)(unsafe.Add(a, uint32(gl)+8))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+12))
	El = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < El {
		goto mL
	}
	*(*int32)(unsafe.Add(a, uint32(gm))) = El + 1
mL:
	Em = *(*int32)(unsafe.Add(a, uint32(pH)))
	if 1073741823 < Em {
		goto mM
	}
	*(*int32)(unsafe.Add(a, uint32(pH))) = Em + 1
mM:
	pI = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = pH
	pJ = 2
	pK = b + 128
	En = *(*int32)(unsafe.Add(a, uint32(pI)))
	if 1073741823 < En {
		gn = gm
		jE = pJ
		jF = pK
		goto bH
	}
	Eo = En + -1
	*(*int32)(unsafe.Add(a, uint32(pI))) = Eo
	if Eo != 0 {
		gn = gm
		jE = pJ
		jF = pK
		goto bH
	}
	m.Env.X_Py_Dealloc(m, pI)
	a = m.M
	gn = gm
	jE = pJ
	jF = pK
	goto bH
lZ:
	Es = 0
	Et = m.Env.PyObject_IsTrue(m, eg)
	a = m.M
	if Et < Es {
		jR = Es
		goto L
	}
	acK = *(*int32)(unsafe.Add(a, uint32(b)+200))
	jG = acK
	Eu = base.B2i32(Et == 0)
	goto l0
l2:
	Ez = m.Env.PyObject_IsTrue(m, bJ)
	a = m.M
	if 0 <= Ez {
		EA = Ez
		goto l3
	}
	g4 = 236
	goto p
l4:
	acQ = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	acR = m.G22
	if acQ == acR {
		goto mN
	}
	eh = cD
	jH = aB
	jI = -2147483646
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l3
	acS = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = acS
	EG = 0
	acT = Fn8623(m, eh, jH, jI, EG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = acT
	acU = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn8603(m, acU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = EG
	EH = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < EH {
		goto fq
	}
	EI = EH + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = EI
	if EI != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if jJ != 0 {
		goto mO
	}
	g4 = 237
	goto p
mN:
	pN = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = pN
	e0 = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	EC = *(*int32)(unsafe.Add(a, uint32(pN)))
	if 1073741823 < EC {
		goto mP
	}
	*(*int32)(unsafe.Add(a, uint32(pN))) = EC + 1
mP:
	ED = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < ED {
		goto mQ
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = ED + 1
mQ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e0
	pO = 3
	pP = b + 128
	EE = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < EE {
		eh = e0
		jH = pP
		jI = pO
		goto bJ
	}
	EF = EE + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = EF
	if EF != 0 {
		eh = e0
		jH = pP
		jI = pO
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	eh = e0
	jH = pP
	jI = pO
	goto bJ
mO:
	EJ = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < EJ {
		goto fr
	}
	EK = EJ + -1
	*(*int32)(unsafe.Add(a, uint32(jJ))) = EK
	if EK != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, jJ)
	a = m.M
fr:
	gp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gp
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gp
	acV = m.G1
	acW = *(*int32)(unsafe.Add(a, uint32(acV)+uint32(_consts[153])))
	gq = Fn8622(m, acW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gq
	if gq == gp {
		goto fs
	}
	acX = m.G1
	EL = *(*int32)(unsafe.Add(a, uint32(acX)+uint32(_consts[154])))
	acY = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	EM = *(*int32)(unsafe.Add(a, uint32(acY)+72))
	if EM == 0 {
		goto mR
	}
	acZ = m.T0[EM].(func(*base.Module, int32, int32) int32)(m, gq, EL)
	a = m.M
	bT = acZ
mS:
	if bT == 0 {
		goto fs
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	EN = *(*int32)(unsafe.Add(a, uint32(pQ)))
	if 1073741823 < EN {
		goto ft
	}
	EO = EN + -1
	*(*int32)(unsafe.Add(a, uint32(pQ))) = EO
	if EO != 0 {
		goto ft
	}
	m.Env.X_Py_Dealloc(m, pQ)
	a = m.M
ft:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bx
	EP = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < EP {
		goto mT
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = EP + 1
mT:
	ac1 = m.G1
	ac2 = *(*int32)(unsafe.Add(a, uint32(ac1)+uint32(_consts[144])))
	pR = Fn8622(m, ac2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = pR
	if pR != 0 {
		goto mU
	}
	L0 = bT
	L7 = 241
	L8 = gp
	goto dY
fs:
	eB = 238
	eC = gp
	goto h
mR:
	ac0 = m.Env.PyObject_GetAttr(m, gq, EL)
	a = m.M
	bT = ac0
	goto mS
mU:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = pR
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ak
	ac3 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ac3
	ac4 = m.G1
	ac5 = *(*int32)(unsafe.Add(a, uint32(ac4)+uint32(_consts[77])))
	EQ = 0
	ac6 = m.Env.PyObject_VectorcallMethod(m, ac5, b+128, int32(-2147483645), EQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ac6
	ac7 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn8603(m, ac7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = EQ
	pS = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ER = *(*int32)(unsafe.Add(a, uint32(pS)))
	if 1073741823 < ER {
		goto fu
	}
	ES = ER + -1
	*(*int32)(unsafe.Add(a, uint32(pS))) = ES
	if ES != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, pS)
	a = m.M
fu:
	ET = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ET
	ac8 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if ac8 == 0 {
		dB = 0
		kP = dB
		kQ = bT
		kR = 241
		kS = dB
		kT = dB
		kU = dB
		kV = dB
		kW = dB
		kX = dB
		kY = dB
		kZ = ET
		k0 = bC
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ae
	EU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < EU {
		EV = ae
		goto mV
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = EU + 1
	ac9 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	EV = ac9
mV:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = EV
	pT = 0
	ada = m.G1
	adb = *(*int32)(unsafe.Add(a, uint32(ada)+uint32(_consts[110])))
	adc = m.Env.PyObject_VectorcallMethod(m, adb, b+128, int32(-2147483646), pT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = adc
	add = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn8603(m, add)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = pT
	ade = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if ade == 0 {
		Md = pT
		Me = bT
		Mf = 242
		goto dU
	}
	adf = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	adg = m.G22
	if adf == adg {
		goto mW
	}
	E0 = 0
	e1 = bT
	E1 = h0
	E2 = -2147483648
mX:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E0
	adh = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = adh
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d
	adi = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = adi
	adj = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(adj)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gr
	if gr != 0 {
		goto mY
	}
	Fd = e1
mZ:
	kK = Fd
	kL = 238
	kM = 0
	goto H
mW:
	jK = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jK
	pU = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	EW = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < EW {
		goto m0
	}
	*(*int32)(unsafe.Add(a, uint32(jK))) = EW + 1
m0:
	EX = *(*int32)(unsafe.Add(a, uint32(pU)))
	if 1073741823 < EX {
		goto m1
	}
	*(*int32)(unsafe.Add(a, uint32(pU))) = EX + 1
m1:
	EY = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < EY {
		goto fv
	}
	EZ = EY + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = EZ
	if EZ != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
fv:
	E0 = jK
	e1 = pU
	E1 = b + 128
	E2 = 1
	goto mX
m2:
	Fn8603(m, bC)
	a = m.M
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ei
	Fe = m.Env.PyDict_Contains(m, c, ak)
	a = m.M
	if ei <= Fe {
		goto m3
	}
	eo = ei
	ep = 245
n:
	e2 = 0
	qg = eo
	qh = e2
	qi = ep
	qj = e2
	qk = e2
	ql = e2
	qm = e2
	qn = e2
fw:
	qo = 0
	kP = qg
	kQ = qh
	kR = qi
	kS = qj
	kT = qk
	kU = ql
	kV = qm
	kW = qn
	kX = qo
	kY = qo
	kZ = qo
	k0 = ca
	goto F
mY:
	E3 = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < E3 {
		E4 = gr
		goto m4
	}
	*(*int32)(unsafe.Add(a, uint32(gr))) = E3 + 1
	adk = *(*int32)(unsafe.Add(a, uint32(b)+172))
	E4 = adk
m4:
	adl = m.Env.PyObject_Vectorcall(m, e1, E1, E2, E4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = adl
	adm = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn8603(m, adm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	pV = *(*int32)(unsafe.Add(a, uint32(b)+204))
	E5 = *(*int32)(unsafe.Add(a, uint32(pV)))
	if 1073741823 < E5 {
		goto fx
	}
	E6 = E5 + -1
	*(*int32)(unsafe.Add(a, uint32(pV))) = E6
	if E6 != 0 {
		goto fx
	}
	m.Env.X_Py_Dealloc(m, pV)
	a = m.M
fx:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	pW = *(*int32)(unsafe.Add(a, uint32(b)+188))
	E7 = *(*int32)(unsafe.Add(a, uint32(pW)))
	if 1073741823 < E7 {
		goto fy
	}
	E8 = E7 + -1
	*(*int32)(unsafe.Add(a, uint32(pW))) = E8
	if E8 != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, pW)
	a = m.M
fy:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	pX = *(*int32)(unsafe.Add(a, uint32(b)+172))
	E9 = *(*int32)(unsafe.Add(a, uint32(pX)))
	if 1073741823 < E9 {
		goto fz
	}
	Fa = E9 + -1
	*(*int32)(unsafe.Add(a, uint32(pX))) = Fa
	if Fa != 0 {
		goto fz
	}
	m.Env.X_Py_Dealloc(m, pX)
	a = m.M
fz:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	Fb = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < Fb {
		goto fA
	}
	Fc = Fb + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = Fc
	if Fc != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
fA:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ca != 0 {
		goto m2
	}
	Fd = 0
	goto mZ
m3:
	if Fe != 1 {
		goto fB
	}
	adn = m.G1
	ado = *(*int32)(unsafe.Add(a, uint32(adn)+uint32(_consts[160])))
	Ff = Fn8622(m, ado)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Ff
	if Ff != 0 {
		goto m5
	}
	eo = ei
	ep = 246
	goto n
M:
	eo = jQ
	ep = 246
	goto n
fC:
	en = 0
	qg = en
	qh = en
	qi = F5
	qj = en
	qk = en
	ql = en
	qm = en
	qn = en
	goto fw
fD:
	eo = gv
	ep = 247
	goto n
bK:
	eo = gv
	ep = 250
	goto n
fE:
	qb = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	ad2 = m.G25
	if qb != ad2 {
		goto m6
	}
	FO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < FO {
		goto m7
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = FO + 1
m7:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ak
	jO = ak
m8:
	qc = m.G1
	aee = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aee
	aef = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aef
	aeg = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aeg
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = el
	FP = *(*int32)(unsafe.Add(a, uint32(el)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = jO
	aeh = *(*int32)(unsafe.Add(a, uint32(el)+8))
	aei = *(*int32)(unsafe.Add(a, uint32(jO)+8))
	FQ = *(*int32)(unsafe.Add(a, uint32(jO)+16))
	FR = 25
	FS = 31
	FT = 2
	FU = 7
	gz = Fn8790(m, b+128, 5, aeh+aei+124, FQ<<(uint(FR)%32)>>(uint(FS)%32)+int32(uint32(FQ)>>(uint(FT)%32))&FU|(FP<<(uint(FR)%32)>>(uint(FS)%32)+int32(uint32(FP)>>(uint(FT)%32))&FU))
	a = m.M
	if gz == 0 {
		goto bK
	}
	FV = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < FV {
		goto fF
	}
	FW = FV + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = FW
	if FW != 0 {
		goto fF
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
fF:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	qd = *(*int32)(unsafe.Add(a, uint32(b)+188))
	FX = *(*int32)(unsafe.Add(a, uint32(qd)))
	if 1073741823 < FX {
		goto fG
	}
	FY = FX + -1
	*(*int32)(unsafe.Add(a, uint32(qd))) = FY
	if FY != 0 {
		goto fG
	}
	m.Env.X_Py_Dealloc(m, qd)
	a = m.M
fG:
	qe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = qe
	aej = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aej
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gz
	aek = m.G13
	ael = *(*int32)(unsafe.Add(a, uint32(aek)))
	aem = Fn8623(m, ael, b+124, -2147483647, qe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aem
	aen = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn8603(m, aen)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = qe
	FZ = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < FZ {
		goto fH
	}
	F0 = FZ + -1
	*(*int32)(unsafe.Add(a, uint32(gz))) = F0
	if F0 != 0 {
		goto fH
	}
	m.Env.X_Py_Dealloc(m, gz)
	a = m.M
fH:
	F1 = 249
	F2 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if F2 != 0 {
		goto m9
	}
	eo = 0
	ep = F1
	goto n
na:
	eo = FM
	ep = 253
	goto n
nb:
	qa = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	adQ = m.G25
	if qa != adQ {
		goto nc
	}
	FN = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < FN {
		goto nd
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = FN + 1
nd:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = l2
	el = l2
	goto fE
fB:
	FM = 0
	adP = m.Env.PyDict_SetItem(m, c, ak, ca)
	a = m.M
	if adP < FM {
		goto na
	}
	e3 = ca
	goto m
m5:
	adp = m.G1
	Fg = *(*int32)(unsafe.Add(a, uint32(adp)+uint32(_consts[164])))
	adq = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	Fh = *(*int32)(unsafe.Add(a, uint32(adq)+72))
	if Fh == 0 {
		goto ne
	}
	adr = m.T0[Fh].(func(*base.Module, int32, int32) int32)(m, ca, Fg)
	a = m.M
	pY = adr
nf:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = pY
	if pY == 0 {
		jQ = ei
		goto M
	}
	gs = Fn8782(m, c, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gs
	if gs == 0 {
		jQ = ei
		goto M
	}
	adt = m.G1
	Fi = *(*int32)(unsafe.Add(a, uint32(adt)+uint32(_consts[164])))
	adu = *(*int32)(unsafe.Add(a, uint32(gs)+4))
	Fj = *(*int32)(unsafe.Add(a, uint32(adu)+72))
	if Fj == 0 {
		goto ng
	}
	adv = m.T0[Fj].(func(*base.Module, int32, int32) int32)(m, gs, Fi)
	a = m.M
	ej = adv
nh:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ej
	if ej == 0 {
		jQ = ei
		goto M
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fk = *(*int32)(unsafe.Add(a, uint32(pZ)))
	if 1073741823 < Fk {
		goto fI
	}
	Fl = Fk + -1
	*(*int32)(unsafe.Add(a, uint32(pZ))) = Fl
	if Fl != 0 {
		goto fI
	}
	m.Env.X_Py_Dealloc(m, pZ)
	a = m.M
fI:
	Fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Fm
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	adx = *(*int32)(unsafe.Add(a, uint32(p0)+4))
	ady = m.G22
	if adx != ady {
		gu = Fm
		jL = aB
		jM = -2147483646
		goto bL
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)+8))
	gt = *(*int32)(unsafe.Add(a, uint32(p0)+12))
	Fn = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < Fn {
		goto ni
	}
	*(*int32)(unsafe.Add(a, uint32(gt))) = Fn + 1
ni:
	Fo = *(*int32)(unsafe.Add(a, uint32(p1)))
	if 1073741823 < Fo {
		goto nj
	}
	*(*int32)(unsafe.Add(a, uint32(p1))) = Fo + 1
nj:
	p2 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = p1
	p3 = 3
	p4 = b + 128
	Fp = *(*int32)(unsafe.Add(a, uint32(p2)))
	if 1073741823 < Fp {
		gu = gt
		jL = p4
		jM = p3
		goto bL
	}
	Fq = Fp + -1
	*(*int32)(unsafe.Add(a, uint32(p2))) = Fq
	if Fq != 0 {
		gu = gt
		jL = p4
		jM = p3
		goto bL
	}
	m.Env.X_Py_Dealloc(m, p2)
	a = m.M
	gu = gt
	jL = p4
	jM = p3
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gu
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ej
	adz = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = adz
	adA = *(*int32)(unsafe.Add(a, uint32(b)+172))
	adB = Fn8623(m, adA, jL, jM, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = adB
	Fn8603(m, gu)
	a = m.M
	p5 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fr = *(*int32)(unsafe.Add(a, uint32(p5)))
	if 1073741823 < Fr {
		goto fJ
	}
	Fs = Fr + -1
	*(*int32)(unsafe.Add(a, uint32(p5))) = Fs
	if Fs != 0 {
		goto fJ
	}
	m.Env.X_Py_Dealloc(m, p5)
	a = m.M
fJ:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	Ft = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < Ft {
		goto fK
	}
	Fu = Ft + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = Fu
	if Fu != 0 {
		goto fK
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
fK:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	p6 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fv = *(*int32)(unsafe.Add(a, uint32(p6)))
	if 1073741823 < Fv {
		goto fL
	}
	Fw = Fv + -1
	*(*int32)(unsafe.Add(a, uint32(p6))) = Fw
	if Fw != 0 {
		goto fL
	}
	m.Env.X_Py_Dealloc(m, p6)
	a = m.M
fL:
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gv
	ek = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ek == gv {
		jQ = gv
		goto M
	}
	adC = m.G12
	if ek == adC {
		goto fM
	}
	adD = m.G11
	if ek == adD {
		goto fM
	}
	adE = m.G5
	if ek != adE {
		goto nk
	}
fM:
	adF = m.G12
	jN = ek
	Fy = base.B2i32(ek != adF)
nl:
	Fz = *(*int32)(unsafe.Add(a, uint32(jN)))
	if 1073741823 < Fz {
		goto fN
	}
	FA = Fz + -1
	*(*int32)(unsafe.Add(a, uint32(jN))) = FA
	if FA != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, jN)
	a = m.M
fN:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	if Fy != 0 {
		goto nb
	}
	gw = Fn8782(m, c, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gw
	if gw == 0 {
		goto fD
	}
	adH = m.G1
	FB = *(*int32)(unsafe.Add(a, uint32(adH)+uint32(_consts[164])))
	adI = *(*int32)(unsafe.Add(a, uint32(gw)+4))
	FC = *(*int32)(unsafe.Add(a, uint32(adI)+72))
	if FC == 0 {
		goto nm
	}
	adJ = m.T0[FC].(func(*base.Module, int32, int32) int32)(m, gw, FB)
	a = m.M
	p7 = adJ
nn:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = p7
	if p7 == 0 {
		goto fD
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	FD = *(*int32)(unsafe.Add(a, uint32(p8)))
	if 1073741823 < FD {
		goto fO
	}
	FE = FD + -1
	*(*int32)(unsafe.Add(a, uint32(p8))) = FE
	if FE != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, p8)
	a = m.M
fO:
	FF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = FF
	adL = m.G1
	FG = *(*int32)(unsafe.Add(a, uint32(adL)+uint32(_consts[164])))
	FH = *(*int32)(unsafe.Add(a, uint32(b)+172))
	adM = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	FI = *(*int32)(unsafe.Add(a, uint32(adM)+76))
	if FI == FF {
		goto no
	}
	adN = m.T0[FI].(func(*base.Module, int32, int32, int32) int32)(m, ca, FG, FH)
	a = m.M
	FJ = adN
np:
	if 0 <= FJ {
		goto nq
	}
	F5 = 247
	goto fC
ne:
	ads = m.Env.PyObject_GetAttr(m, ca, Fg)
	a = m.M
	pY = ads
	goto nf
ng:
	adw = m.Env.PyObject_GetAttr(m, gs, Fi)
	a = m.M
	ej = adw
	goto nh
nk:
	Fx = m.Env.PyObject_IsTrue(m, ek)
	a = m.M
	if !(0 <= Fx) {
		F5 = 246
		goto fC
	}
	adG = *(*int32)(unsafe.Add(a, uint32(b)+200))
	jN = adG
	Fy = base.B2i32(Fx == 0)
	goto nl
nm:
	adK = m.Env.PyObject_GetAttr(m, gw, FB)
	a = m.M
	p7 = adK
	goto nn
no:
	adO = m.Env.PyObject_SetAttr(m, ca, FG, FH)
	a = m.M
	FJ = adO
	goto np
nq:
	p9 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	FK = *(*int32)(unsafe.Add(a, uint32(p9)))
	if 1073741823 < FK {
		goto fP
	}
	FL = FK + -1
	*(*int32)(unsafe.Add(a, uint32(p9))) = FL
	if FL != 0 {
		goto fP
	}
	m.Env.X_Py_Dealloc(m, p9)
	a = m.M
fP:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	goto fB
nc:
	adR = m.G24
	if qa != adR {
		goto nr
	}
	adS = m.G24
	adT = *(*int32)(unsafe.Add(a, uint32(adS)+44))
	adU = m.T0[adT].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	gx = adU
fQ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gx
	if gx != 0 {
		el = gx
		goto fE
	}
	goto bK
nr:
	adV = m.G23
	if qa == adV {
		adW = m.G23
		adX = *(*int32)(unsafe.Add(a, uint32(adW)+44))
		adY = m.T0[adX].(func(*base.Module, int32) int32)(m, l2)
		a = m.M
		gx = adY
		goto fQ
	}
	adZ = m.G1
	ad0 = *(*int32)(unsafe.Add(a, uint32(adZ)+uint32(_consts[158])))
	ad1 = m.Env.PyObject_Format(m, l2, ad0)
	a = m.M
	gx = ad1
	goto fQ
m6:
	ad3 = m.G24
	if qb != ad3 {
		goto ns
	}
	ad4 = m.G24
	ad5 = *(*int32)(unsafe.Add(a, uint32(ad4)+44))
	ad6 = m.T0[ad5].(func(*base.Module, int32) int32)(m, ak)
	a = m.M
	gy = ad6
fR:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gy
	if gy == 0 {
		goto bK
	}
	jO = gy
	goto m8
ns:
	ad7 = m.G23
	if qb == ad7 {
		ad8 = m.G23
		ad9 = *(*int32)(unsafe.Add(a, uint32(ad8)+44))
		aea = m.T0[ad9].(func(*base.Module, int32) int32)(m, ak)
		a = m.M
		gy = aea
		goto fR
	}
	aeb = m.G1
	aec = *(*int32)(unsafe.Add(a, uint32(aeb)+uint32(_consts[158])))
	aed = m.Env.PyObject_Format(m, ak, aec)
	a = m.M
	gy = aed
	goto fR
m9:
	jP = 0
	Fn8672(m, F2, jP, jP, jP)
	a = m.M
	qf = *(*int32)(unsafe.Add(a, uint32(b)+172))
	F3 = *(*int32)(unsafe.Add(a, uint32(qf)))
	if 1073741823 < F3 {
		goto fS
	}
	F4 = F3 + -1
	*(*int32)(unsafe.Add(a, uint32(qf))) = F4
	if F4 != 0 {
		goto fS
	}
	m.Env.X_Py_Dealloc(m, qf)
	a = m.M
fS:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = em
	qg = em
	qh = jP
	qi = F1
	qj = em
	qk = em
	ql = em
	qm = em
	qn = em
	goto fw
d3:
	cd = 0
	h = l2
	i = cd
	j = ad
	k = e
	g = cd
	l = 255
	n = c
	o = cd
	p = cd
	q = cd
	r = cd
	s = cd
	t = cd
	u = cd
	v = cd
	w = a2
	x = a3
	y = a4
	z = a5
	A = a6
	B = a7
	C = a8
	D = a9
	E = ba
	F = bb
	G = bc
	H = bd
	I = be
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
kc:
	bf = aes
	goto kd
d5:
	Gj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < Gj {
		goto nt
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = Gj + 1
nt:
	qv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = qv
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ae
	aeC = m.G1
	aeD = *(*int32)(unsafe.Add(a, uint32(aeC)+uint32(_consts[165])))
	aeE = m.Env.PyObject_VectorcallMethod(m, aeD, b+128, int32(-2147483647), qv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aeE
	Fn8603(m, ae)
	a = m.M
	jV = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if jV != 0 {
		goto nu
	}
	sK = qv
	sL = 258
fT:
	fn = 0
	sM = sK
	sN = fn
	sO = sL
	sP = fn
	sQ = fn
	sR = fn
	sS = fn
	sT = fn
fU:
	LM = 0
	h = l2
	i = sM
	j = ad
	k = e
	g = sN
	l = sO
	n = c
	o = sP
	p = sQ
	q = sR
	r = sS
	s = sT
	t = LM
	u = LM
	v = bf
	w = a2
	x = a3
	y = a4
	z = a5
	A = a6
	B = a7
	C = a8
	D = a9
	E = ba
	F = bb
	G = bc
	H = bd
	I = be
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
kf:
	aew = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	aex = m.G22
	if aew == aex {
		goto nv
	}
	eq = dC
	jS = -2147483647
	jT = aB
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	aey = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aey
	Ge = 0
	aez = Fn8623(m, eq, jT, jS, Ge)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aez
	aeA = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn8603(m, aeA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Ge
	Gf = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < Gf {
		goto fV
	}
	Gg = Gf + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = Gg
	if Gg != 0 {
		goto fV
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
fV:
	jU = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aeB = m.G12
	if jU != 0 {
		goto nw
	}
	cF = 0
	h = l2
	i = cF
	j = ad
	k = e
	g = cF
	l = F9
	n = c
	o = cF
	p = cF
	q = cF
	r = cF
	s = cF
	t = cF
	u = cF
	v = aeB
	w = a2
	x = a3
	y = a4
	z = a5
	A = a6
	B = a7
	C = a8
	D = a9
	E = ba
	F = bb
	G = bc
	H = bd
	I = be
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
nv:
	qs = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = qs
	gA = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	Ga = *(*int32)(unsafe.Add(a, uint32(qs)))
	if 1073741823 < Ga {
		goto nx
	}
	*(*int32)(unsafe.Add(a, uint32(qs))) = Ga + 1
nx:
	Gb = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < Gb {
		goto ny
	}
	*(*int32)(unsafe.Add(a, uint32(gA))) = Gb + 1
ny:
	qt = 2
	qu = b + 128
	Gc = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < Gc {
		eq = gA
		jS = qt
		jT = qu
		goto bM
	}
	Gd = Gc + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = Gd
	if Gd != 0 {
		eq = gA
		jS = qt
		jT = qu
		goto bM
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
	eq = gA
	jS = qt
	jT = qu
	goto bM
nw:
	Gh = *(*int32)(unsafe.Add(a, uint32(jU)))
	if 1073741823 < Gh {
		goto fW
	}
	Gi = Gh + -1
	*(*int32)(unsafe.Add(a, uint32(jU))) = Gi
	if Gi != 0 {
		goto fW
	}
	m.Env.X_Py_Dealloc(m, jU)
	a = m.M
fW:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	goto d5
nu:
	Gk = *(*int32)(unsafe.Add(a, uint32(jV)))
	if 1073741823 < Gk {
		goto fX
	}
	Gl = Gk + -1
	*(*int32)(unsafe.Add(a, uint32(jV))) = Gl
	if Gl != 0 {
		goto fX
	}
	m.Env.X_Py_Dealloc(m, jV)
	a = m.M
fX:
	Gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Gm
	aeF = m.G1
	Gn = *(*int32)(unsafe.Add(a, uint32(aeF)+uint32(_consts[166])))
	aeG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Go = *(*int32)(unsafe.Add(a, uint32(aeG)+72))
	if Go == Gm {
		goto nz
	}
	aeH = m.T0[Go].(func(*base.Module, int32, int32) int32)(m, d, Gn)
	a = m.M
	cG = aeH
nA:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cG
	Gp = 259
	if cG != 0 {
		goto nB
	}
	sK = 0
	sL = Gp
	goto fT
nz:
	aeI = m.Env.PyObject_GetAttr(m, d, Gn)
	a = m.M
	cG = aeI
	goto nA
nB:
	aeJ = m.G12
	if cG == aeJ {
		goto fY
	}
	aeK = m.G11
	if cG == aeK {
		goto fY
	}
	aeL = m.G5
	if cG != aeL {
		goto nC
	}
fY:
	aeM = m.G12
	Gr = base.B2i32(cG != aeM)
	jW = cG
nD:
	Gs = *(*int32)(unsafe.Add(a, uint32(jW)))
	if 1073741823 < Gs {
		goto fZ
	}
	Gt = Gs + -1
	*(*int32)(unsafe.Add(a, uint32(jW))) = Gt
	if Gt != 0 {
		goto fZ
	}
	m.Env.X_Py_Dealloc(m, jW)
	a = m.M
fZ:
	qw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = qw
	if Gr != 0 {
		goto nE
	}
	aeO = m.G1
	aeP = *(*int32)(unsafe.Add(a, uint32(aeO)+uint32(_consts[167])))
	Gu = Fn8622(m, aeP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Gu
	Gv = 260
	if Gu == 0 {
		goto bN
	}
	aeQ = m.G1
	aeR = *(*int32)(unsafe.Add(a, uint32(aeQ)+uint32(_consts[168])))
	Gw = Fn8622(m, aeR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Gw
	if Gw == 0 {
		goto bN
	}
	aeS = m.G1
	Gx = *(*int32)(unsafe.Add(a, uint32(aeS)+uint32(_consts[166])))
	aeT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Gy = *(*int32)(unsafe.Add(a, uint32(aeT)+72))
	if Gy == 0 {
		goto nF
	}
	aeU = m.T0[Gy].(func(*base.Module, int32, int32) int32)(m, d, Gx)
	a = m.M
	qx = aeU
nG:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = qx
	if qx == 0 {
		goto bN
	}
	qy = *(*int32)(unsafe.Add(a, uint32(b)+172))
	aeW = *(*int32)(unsafe.Add(a, uint32(qy)+4))
	aeX = m.G22
	if aeW != aeX {
		jX = -2147483646
		gC = 0
		jY = aB
		goto bO
	}
	qz = *(*int32)(unsafe.Add(a, uint32(qy)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(qy)+12))
	Gz = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < Gz {
		goto nH
	}
	*(*int32)(unsafe.Add(a, uint32(gB))) = Gz + 1
nH:
	GA = *(*int32)(unsafe.Add(a, uint32(qz)))
	if 1073741823 < GA {
		goto nI
	}
	*(*int32)(unsafe.Add(a, uint32(qz))) = GA + 1
nI:
	qA = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = qz
	qB = 3
	qC = b + 128
	GB = *(*int32)(unsafe.Add(a, uint32(qA)))
	if 1073741823 < GB {
		jX = qB
		gC = gB
		jY = qC
		goto bO
	}
	GC = GB + -1
	*(*int32)(unsafe.Add(a, uint32(qA))) = GC
	if GC != 0 {
		jX = qB
		gC = gB
		jY = qC
		goto bO
	}
	m.Env.X_Py_Dealloc(m, qA)
	a = m.M
	jX = qB
	gC = gB
	jY = qC
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gC
	aeY = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aeY
	aeZ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aeZ
	ae0 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ae1 = Fn8623(m, ae0, jY, jX, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ae1
	Fn8603(m, gC)
	a = m.M
	qD = *(*int32)(unsafe.Add(a, uint32(b)+200))
	GD = *(*int32)(unsafe.Add(a, uint32(qD)))
	if 1073741823 < GD {
		goto f0
	}
	GE = GD + -1
	*(*int32)(unsafe.Add(a, uint32(qD))) = GE
	if GE != 0 {
		goto f0
	}
	m.Env.X_Py_Dealloc(m, qD)
	a = m.M
f0:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	qE = *(*int32)(unsafe.Add(a, uint32(b)+188))
	GF = *(*int32)(unsafe.Add(a, uint32(qE)))
	if 1073741823 < GF {
		goto f1
	}
	GG = GF + -1
	*(*int32)(unsafe.Add(a, uint32(qE))) = GG
	if GG != 0 {
		goto f1
	}
	m.Env.X_Py_Dealloc(m, qE)
	a = m.M
f1:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	qF = *(*int32)(unsafe.Add(a, uint32(b)+172))
	GH = *(*int32)(unsafe.Add(a, uint32(qF)))
	if 1073741823 < GH {
		goto f2
	}
	GI = GH + -1
	*(*int32)(unsafe.Add(a, uint32(qF))) = GI
	if GI != 0 {
		goto f2
	}
	m.Env.X_Py_Dealloc(m, qF)
	a = m.M
f2:
	GJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = GJ
	GK = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if GK == GJ {
		LL = Gv
		goto f3
	}
	bt = GK
nJ:
	qH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = qH
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = qH
	ae4 = m.G1
	ae5 = *(*int32)(unsafe.Add(a, uint32(ae4)+uint32(_consts[169])))
	gD = Fn8622(m, ae5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gD
	qI = 263
	if gD == qH {
		goto f4
	}
	ae6 = *(*int32)(unsafe.Add(a, uint32(gD)+4))
	ae7 = m.G22
	if ae6 != ae7 {
		jZ = -2147483647
		j0 = aB
		goto bP
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(gD)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = qJ
	qK = *(*int32)(unsafe.Add(a, uint32(gD)+8))
	GL = *(*int32)(unsafe.Add(a, uint32(qJ)))
	if 1073741823 < GL {
		goto nK
	}
	*(*int32)(unsafe.Add(a, uint32(qJ))) = GL + 1
nK:
	GM = *(*int32)(unsafe.Add(a, uint32(qK)))
	if 1073741823 < GM {
		goto nL
	}
	*(*int32)(unsafe.Add(a, uint32(qK))) = GM + 1
nL:
	qL = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = qK
	qM = 2
	qN = b + 128
	GN = *(*int32)(unsafe.Add(a, uint32(qL)))
	if 1073741823 < GN {
		jZ = qM
		j0 = qN
		goto bP
	}
	GO = GN + -1
	*(*int32)(unsafe.Add(a, uint32(qL))) = GO
	if GO != 0 {
		jZ = qM
		j0 = qN
		goto bP
	}
	m.Env.X_Py_Dealloc(m, qL)
	a = m.M
	jZ = qM
	j0 = qN
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l4
	ae8 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ae8
	gE = 0
	ae9 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	afa = Fn8623(m, ae9, j0, jZ, gE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = afa
	afb = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn8603(m, afb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gE
	qO = *(*int32)(unsafe.Add(a, uint32(b)+188))
	GP = *(*int32)(unsafe.Add(a, uint32(qO)))
	if 1073741823 < GP {
		goto f5
	}
	GQ = GP + -1
	*(*int32)(unsafe.Add(a, uint32(qO))) = GQ
	if GQ != 0 {
		goto f5
	}
	m.Env.X_Py_Dealloc(m, qO)
	a = m.M
f5:
	GR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = GR
	cH = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cH == GR {
		kD = gE
		goto N
	}
	GS = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	afc = m.G32
	if GS == afc {
		goto nM
	}
	afd = m.G37
	if GS != afd {
		goto nN
	}
	GT = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	if GT != 2 {
		gF = GT
		goto f6
	}
	GU = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	qP = *(*int32)(unsafe.Add(a, uint32(GU)))
	GV = *(*int32)(unsafe.Add(a, uint32(qP)))
	if 1073741823 < GV {
		GW = GU
		goto nO
	}
	*(*int32)(unsafe.Add(a, uint32(qP))) = GV + 1
	afe = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	GW = afe
nO:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = qP
	qQ = *(*int32)(unsafe.Add(a, uint32(GW)+4))
	GX = *(*int32)(unsafe.Add(a, uint32(qQ)))
	if 1073741823 < GX {
		goto nP
	}
	*(*int32)(unsafe.Add(a, uint32(qQ))) = GX + 1
nP:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = qQ
f7:
	qU = *(*int32)(unsafe.Add(a, uint32(b)+192))
	G8 = *(*int32)(unsafe.Add(a, uint32(qU)))
	if G8 <= 1073741823 {
		goto nQ
	}
	gG = b + 192
O:
	q2 = 0
	*(*int32)(unsafe.Add(a, uint32(gG))) = q2
	bU = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = q2
	bV = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = q2
	afv = m.G5
	if an != afv {
		bu = an
		goto f8
	}
	afw = m.G1
	afx = *(*int32)(unsafe.Add(a, uint32(afw)+uint32(_consts[170])))
	Hq = Fn8622(m, afx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Hq
	afy = m.G5
	q3 = 266
	if Hq == 0 {
		ew = q3
		ex = afy
		goto i
	}
	afz = m.G1
	Hr = *(*int32)(unsafe.Add(a, uint32(afz)+uint32(_consts[171])))
	afA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Hs = *(*int32)(unsafe.Add(a, uint32(afA)+72))
	if Hs == 0 {
		goto nR
	}
	afB = m.T0[Hs].(func(*base.Module, int32, int32) int32)(m, d, Hr)
	a = m.M
	q4 = afB
nS:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = q4
	afD = m.G5
	if q4 == 0 {
		ew = q3
		ex = afD
		goto i
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	afE = *(*int32)(unsafe.Add(a, uint32(q5)+4))
	afF = m.G22
	if afE != afF {
		j1 = -2147483647
		j2 = aB
		goto bQ
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = q6
	q7 = *(*int32)(unsafe.Add(a, uint32(q5)+8))
	Ht = *(*int32)(unsafe.Add(a, uint32(q6)))
	if 1073741823 < Ht {
		goto nT
	}
	*(*int32)(unsafe.Add(a, uint32(q6))) = Ht + 1
nT:
	Hu = *(*int32)(unsafe.Add(a, uint32(q7)))
	if 1073741823 < Hu {
		goto nU
	}
	*(*int32)(unsafe.Add(a, uint32(q7))) = Hu + 1
nU:
	q8 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = q7
	q9 = 2
	ra = b + 128
	Hv = *(*int32)(unsafe.Add(a, uint32(q8)))
	if 1073741823 < Hv {
		j1 = q9
		j2 = ra
		goto bQ
	}
	Hw = Hv + -1
	*(*int32)(unsafe.Add(a, uint32(q8))) = Hw
	if Hw != 0 {
		j1 = q9
		j2 = ra
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, q8)
	a = m.M
	j1 = q9
	j2 = ra
bQ:
	afG = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = afG
	afH = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = afH
	afI = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Hx = 0
	afJ = Fn8623(m, afI, j2, j1, Hx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = afJ
	afK = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn8603(m, afK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Hx
	rb = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Hy = *(*int32)(unsafe.Add(a, uint32(rb)))
	if 1073741823 < Hy {
		goto f9
	}
	Hz = Hy + -1
	*(*int32)(unsafe.Add(a, uint32(rb))) = Hz
	if Hz != 0 {
		goto f9
	}
	m.Env.X_Py_Dealloc(m, rb)
	a = m.M
f9:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	rc = *(*int32)(unsafe.Add(a, uint32(b)+188))
	HA = *(*int32)(unsafe.Add(a, uint32(rc)))
	if 1073741823 < HA {
		goto ga
	}
	HB = HA + -1
	*(*int32)(unsafe.Add(a, uint32(rc))) = HB
	if HB != 0 {
		goto ga
	}
	m.Env.X_Py_Dealloc(m, rc)
	a = m.M
ga:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	HC = *(*int32)(unsafe.Add(a, uint32(b)+192))
	afL = m.G5
	if HC != 0 {
		goto nV
	}
	e4 = 0
	h = l2
	i = bV
	j = ad
	k = e
	g = e4
	l = q3
	n = c
	o = e4
	p = e4
	q = e4
	r = e4
	s = e4
	t = bU
	u = bt
	v = bf
	w = a2
	x = a3
	y = a4
	z = a5
	A = a6
	B = a7
	C = a8
	D = a9
	E = ba
	F = bb
	G = bc
	H = bd
	I = be
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = afL
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
f3:
	eA = 0
	sM = eA
	sN = eA
	sO = LL
	sP = eA
	sQ = eA
	sR = eA
	sS = eA
	sT = eA
	goto fU
nC:
	Gq = m.Env.PyObject_IsTrue(m, cG)
	a = m.M
	if Gq < 0 {
		LL = Gp
		goto f3
	}
	aeN = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Gr = base.B2i32(Gq == 0)
	jW = aeN
	goto nD
bN:
	fm = 0
	sM = qw
	sN = fm
	sO = Gv
	sP = fm
	sQ = fm
	sR = fm
	sS = fm
	sT = fm
	goto fU
nE:
	ae2 = m.G1
	ae3 = *(*int32)(unsafe.Add(a, uint32(ae2)+uint32(_consts[172])))
	qG = Fn8622(m, ae3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = qG
	if qG != 0 {
		bt = qG
		goto nJ
	}
	sK = qw
	sL = 262
	goto fT
nF:
	aeV = m.Env.PyObject_GetAttr(m, d, Gx)
	a = m.M
	qx = aeV
	goto nG
f4:
	dI = 0
	h = l2
	i = dI
	j = ad
	k = e
	g = dI
	l = qI
	n = c
	o = dI
	p = dI
	q = dI
	r = dI
	s = dI
	t = dI
	u = bt
	v = bf
	w = a2
	x = a3
	y = a4
	z = a5
	A = a6
	B = a7
	C = a8
	D = a9
	E = ba
	F = bb
	G = bc
	H = bd
	I = be
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
N:
	ez = 0
	h = l2
	i = kD
	j = ad
	k = e
	g = ez
	l = qI
	n = c
	o = ez
	p = ez
	q = ez
	r = ez
	s = ez
	t = ez
	u = bt
	v = bf
	w = a2
	x = a3
	y = a4
	z = a5
	A = a6
	B = a7
	C = a8
	D = a9
	E = ba
	F = bb
	G = bc
	H = bd
	I = be
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
bR:
	ey = 0
	h = l2
	i = sJ
	j = ad
	k = e
	g = ey
	l = qI
	n = c
	o = ey
	p = ey
	q = ey
	r = ey
	s = ey
	t = ey
	u = bt
	v = bf
	w = a2
	x = a3
	y = a4
	z = a5
	A = a6
	B = a7
	C = a8
	D = a9
	E = ba
	F = bb
	G = bc
	H = bd
	I = be
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
gb:
	m.Env.X_Py_Dealloc(m, Ho)
	a = m.M
	gG = Hp
	goto O
nQ:
	Hm = G8 + -1
	*(*int32)(unsafe.Add(a, uint32(qU))) = Hm
	Hn = b + 192
	if Hm != 0 {
		gG = Hn
		goto O
	}
	Ho = qU
	Hp = Hn
	goto gb
nN:
	G9 = m.Env.PyObject_GetIter(m, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = G9
	if G9 == 0 {
		kD = gE
		goto N
	}
	qV = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Ha = *(*int32)(unsafe.Add(a, uint32(qV)))
	if 1073741823 < Ha {
		goto gc
	}
	Hb = Ha + -1
	*(*int32)(unsafe.Add(a, uint32(qV))) = Hb
	if Hb != 0 {
		goto gc
	}
	m.Env.X_Py_Dealloc(m, qV)
	a = m.M
gc:
	qW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = qW
	Hc = *(*int32)(unsafe.Add(a, uint32(b)+200))
	afm = *(*int32)(unsafe.Add(a, uint32(Hc)+4))
	qX = *(*int32)(unsafe.Add(a, uint32(afm)+112))
	qY = m.T0[qX].(func(*base.Module, int32) int32)(m, Hc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = qY
	if qY == qW {
		He = qW
		goto nW
	}
	afn = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Hd = m.T0[qX].(func(*base.Module, int32) int32)(m, afn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Hd
	if Hd != 0 {
		goto nX
	}
	He = 1
nW:
	qZ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Hf = *(*int32)(unsafe.Add(a, uint32(qZ)))
	if 1073741823 < Hf {
		goto gd
	}
	Hg = Hf + -1
	*(*int32)(unsafe.Add(a, uint32(qZ))) = Hg
	if Hg != 0 {
		goto gd
	}
	m.Env.X_Py_Dealloc(m, qZ)
	a = m.M
gd:
	q0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = q0
	afo = Fn8791(m)
	a = m.M
	if afo != 0 {
		kD = q0
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = He
	Hh = m.G1
	if qY != 0 {
		goto nY
	}
	Hi = 21106
nZ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Hh + Hi
	afp = m.G26
	afq = *(*int32)(unsafe.Add(a, uint32(afp)))
	afr = m.Env.PyErr_Format(m, afq, Hh+41674, b+80)
	a = m.M
	sJ = q0
	goto bR
n0:
	qS = *(*int32)(unsafe.Add(a, uint32(cH)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = qS
	G3 = *(*int32)(unsafe.Add(a, uint32(qS)))
	if 1073741823 < G3 {
		goto n1
	}
	*(*int32)(unsafe.Add(a, uint32(qS))) = G3 + 1
n1:
	qT = *(*int32)(unsafe.Add(a, uint32(cH)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = qT
	G7 = *(*int32)(unsafe.Add(a, uint32(qT)))
	if 1073741823 < G7 {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(qT))) = G7 + 1
	goto f7
f6:
	if gF < 3 {
		goto n2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	aff = m.G1
	afg = m.G26
	afh = *(*int32)(unsafe.Add(a, uint32(afg)))
	afi = m.Env.PyErr_Format(m, afh, aff+104471, b+48)
	a = m.M
	sJ = gE
	goto bR
nM:
	GY = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	if GY == 2 {
		goto n0
	}
	gF = GY
	goto f6
n2:
	qR = 0
	if gF < qR {
		kD = qR
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gF
	GZ = m.G1
	if gF == 1 {
		goto n3
	}
	G2 = 21106
n4:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = GZ + G2
	afj = m.G26
	afk = *(*int32)(unsafe.Add(a, uint32(afj)))
	afl = m.Env.PyErr_Format(m, afk, GZ+41674, b+64)
	a = m.M
	sJ = qR
	goto bR
n3:
	G2 = 104795
	goto n4
nX:
	afs = *(*int32)(unsafe.Add(a, uint32(b)+200))
	aft = m.T0[qX].(func(*base.Module, int32) int32)(m, afs)
	a = m.M
	afu = Fn8792(m, aft, 2)
	a = m.M
	if afu < 0 {
		goto f4
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Hj = *(*int32)(unsafe.Add(a, uint32(q1)))
	if Hj <= 1073741823 {
		goto n5
	}
	gG = b + 200
	goto O
nY:
	Hi = 104795
	goto nZ
n5:
	Hk = Hj + -1
	*(*int32)(unsafe.Add(a, uint32(q1))) = Hk
	Hl = b + 200
	if Hk == 0 {
		Ho = q1
		Hp = Hl
		goto gb
	}
	gG = Hl
	goto O
i:
	fl = 0
	h = l2
	i = bV
	j = ad
	k = e
	g = fl
	l = ew
	n = c
	o = fl
	p = fl
	q = fl
	r = fl
	s = fl
	t = bU
	u = bt
	v = bf
	w = a2
	x = a3
	y = a4
	z = a5
	A = a6
	B = a7
	C = a8
	D = a9
	E = ba
	F = bb
	G = bc
	H = bd
	I = be
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = ex
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
f8:
	rd = Fn8793(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = rd
	gH = 268
	if rd == 0 {
		ew = gH
		ex = bu
		goto i
	}
	HF = m.Env.PyNumber_Or(m, c, rd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = HF
	if HF == 0 {
		ew = gH
		ex = bu
		goto i
	}
	re = *(*int32)(unsafe.Add(a, uint32(b)+192))
	HG = *(*int32)(unsafe.Add(a, uint32(re)))
	if 1073741823 < HG {
		goto ge
	}
	HH = HG + -1
	*(*int32)(unsafe.Add(a, uint32(re))) = HH
	if HH != 0 {
		goto ge
	}
	m.Env.X_Py_Dealloc(m, re)
	a = m.M
ge:
	rf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = rf
	rg = m.Env.PySet_New(m, rf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = rg
	if rg == rf {
		ew = gH
		ex = bu
		goto i
	}
	afP = m.G1
	afQ = *(*int32)(unsafe.Add(a, uint32(afP)+uint32(_consts[173])))
	afR = m.Env.PySet_Add(m, rg, afQ)
	a = m.M
	if afR < 0 {
		ew = gH
		ex = bu
		goto i
	}
	afS = *(*int32)(unsafe.Add(a, uint32(b)+188))
	afT = *(*int32)(unsafe.Add(a, uint32(b)+192))
	HI = m.Env.PyNumber_Or(m, afS, afT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = HI
	if HI == 0 {
		ew = gH
		ex = bu
		goto i
	}
	rh = *(*int32)(unsafe.Add(a, uint32(b)+188))
	HJ = *(*int32)(unsafe.Add(a, uint32(rh)))
	if 1073741823 < HJ {
		goto gf
	}
	HK = HJ + -1
	*(*int32)(unsafe.Add(a, uint32(rh))) = HK
	if HK != 0 {
		goto gf
	}
	m.Env.X_Py_Dealloc(m, rh)
	a = m.M
gf:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	ri = *(*int32)(unsafe.Add(a, uint32(b)+192))
	HL = *(*int32)(unsafe.Add(a, uint32(ri)))
	if 1073741823 < HL {
		goto gg
	}
	HM = HL + -1
	*(*int32)(unsafe.Add(a, uint32(ri))) = HM
	if HM != 0 {
		goto gg
	}
	m.Env.X_Py_Dealloc(m, ri)
	a = m.M
gg:
	rj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = rj
	cb = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = rj
	rk = m.Env.X_PyDict_NewPresized(m, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = rk
	if rk == rj {
		goto c
	}
	afU = m.G1
	afV = *(*int32)(unsafe.Add(a, uint32(afU)+uint32(_consts[85])))
	afW = m.Env.PyDict_SetItem(m, rk, afV, d)
	a = m.M
	if afW < 0 {
		goto c
	}
	afX = m.G1
	afY = *(*int32)(unsafe.Add(a, uint32(b)+192))
	afZ = *(*int32)(unsafe.Add(a, uint32(afX)+uint32(_consts[83])))
	af0 = m.Env.PyDict_SetItem(m, afY, afZ, c)
	a = m.M
	if af0 < 0 {
		goto c
	}
	HN = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = HN
	if HN != 0 {
		goto n6
	}
	rl = 0
	sE = rl
	sF = 272
	sG = rl
	sH = rl
gh:
	Fn8603(m, sG)
	a = m.M
	Fn8603(m, sH)
	a = m.M
	bl = sE
	bm = sF
	bn = 0
b:
	sI = 0
	h = l2
	i = bV
	j = ad
	k = e
	g = bl
	l = bm
	n = c
	o = bn
	p = sI
	q = sI
	r = sI
	s = cb
	t = bU
	u = bt
	v = bf
	w = a2
	x = a3
	y = a4
	z = a5
	A = a6
	B = a7
	C = a8
	D = a9
	E = ba
	F = bb
	G = bc
	H = bd
	I = be
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = bu
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
nR:
	afC = m.Env.PyObject_GetAttr(m, d, Hr)
	a = m.M
	q4 = afC
	goto nS
nV:
	afM = m.G5
	HD = *(*int32)(unsafe.Add(a, uint32(afM)))
	if 1073741823 < HD {
		goto gi
	}
	afN = m.G5
	HE = HD + -1
	*(*int32)(unsafe.Add(a, uint32(afN))) = HE
	if HE != 0 {
		goto gi
	}
	afO = m.G5
	m.Env.X_Py_Dealloc(m, afO)
	a = m.M
gi:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	bu = HC
	goto f8
g:
	g3 = 0
	h = l2
	i = bV
	j = ad
	k = e
	g = g3
	l = dH
	n = c
	o = g3
	p = g3
	q = g3
	r = g3
	s = cb
	t = bU
	u = bt
	v = bf
	w = a2
	x = a3
	y = a4
	z = a5
	A = a6
	B = a7
	C = a8
	D = a9
	E = ba
	F = bb
	G = bc
	H = bd
	I = be
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = bu
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
c:
	dH = 270
	goto g
n6:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	af1 = m.Env.PyDict_Size(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = af1
	HO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < HO {
		goto n7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = HO + 1
n7:
	HP = 0
	j3 = b + 168
	j4 = HP
	j5 = HP
bS:
	*(*int32)(unsafe.Add(a, uint32(j3))) = 0
	j6 = j4
	j7 = j5
n8:
	HQ = 273
	af2 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	HR = 1
	af3 = Fn8780(m, c, af2, b+180, b+168, b+204, HR)
	a = m.M
	switch af3 + HR {
	case 0:
		sE = c
		sF = HQ
		sG = j6
		sH = j7
		goto gh
	case 1:
		goto n9
	default:
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn8603(m, j7)
	a = m.M
	rm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = rm
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn8603(m, j6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = rm
	af4 = m.G1
	HS = *(*int32)(unsafe.Add(a, uint32(af4)+uint32(_consts[174])))
	af5 = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	HT = *(*int32)(unsafe.Add(a, uint32(af5)+72))
	if HT == rm {
		goto oa
	}
	af6 = m.T0[HT].(func(*base.Module, int32, int32) int32)(m, b1, HS)
	a = m.M
	e6 = af6
ob:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e6
	if e6 == 0 {
		goto r
	}
	af8 = m.G1
	HU = *(*int32)(unsafe.Add(a, uint32(af8)+uint32(_consts[175])))
	af9 = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	HV = *(*int32)(unsafe.Add(a, uint32(af9)+72))
	if HV == 0 {
		goto oc
	}
	aga = m.T0[HV].(func(*base.Module, int32, int32) int32)(m, e6, HU)
	a = m.M
	er = aga
od:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = er
	if er == 0 {
		goto r
	}
	rn = *(*int32)(unsafe.Add(a, uint32(b)+204))
	HW = *(*int32)(unsafe.Add(a, uint32(rn)))
	if 1073741823 < HW {
		goto gj
	}
	HX = HW + -1
	*(*int32)(unsafe.Add(a, uint32(rn))) = HX
	if HX != 0 {
		goto gj
	}
	m.Env.X_Py_Dealloc(m, rn)
	a = m.M
gj:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	HY = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < HY {
		goto gk
	}
	HZ = HY + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = HZ
	if HZ != 0 {
		goto gk
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
gk:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	agc = m.G5
	if er == agc {
		j6 = b1
		j7 = e5
		goto n8
	}
	agd = m.G1
	H0 = *(*int32)(unsafe.Add(a, uint32(agd)+uint32(_consts[174])))
	age = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	H1 = *(*int32)(unsafe.Add(a, uint32(age)+72))
	if H1 == 0 {
		goto oe
	}
	agf = m.T0[H1].(func(*base.Module, int32, int32) int32)(m, b1, H0)
	a = m.M
	cI = agf
of:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cI
	if cI == 0 {
		goto r
	}
	agh = m.G1
	H2 = *(*int32)(unsafe.Add(a, uint32(agh)+uint32(_consts[175])))
	agi = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	H3 = *(*int32)(unsafe.Add(a, uint32(agi)+72))
	if H3 == 0 {
		goto og
	}
	agj = m.T0[H3].(func(*base.Module, int32, int32) int32)(m, cI, H2)
	a = m.M
	ro = agj
oh:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ro
	if ro == 0 {
		goto r
	}
	H4 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < H4 {
		goto gl
	}
	H5 = H4 + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = H5
	if H5 != 0 {
		goto gl
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
gl:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	agl = *(*int32)(unsafe.Add(a, uint32(b)+172))
	agm = *(*int32)(unsafe.Add(a, uint32(b)+204))
	agn = m.Env.PyDict_SetItem(m, agl, e5, agm)
	a = m.M
	if agn != 0 {
		goto r
	}
	rp = b + 204
	rq = *(*int32)(unsafe.Add(a, uint32(b)+204))
	H6 = *(*int32)(unsafe.Add(a, uint32(rq)))
	if 1073741823 < H6 {
		j3 = rp
		j4 = b1
		j5 = e5
		goto bS
	}
	H7 = H6 + -1
	*(*int32)(unsafe.Add(a, uint32(rq))) = H7
	if H7 != 0 {
		j3 = rp
		j4 = b1
		j5 = e5
		goto bS
	}
	m.Env.X_Py_Dealloc(m, rq)
	a = m.M
	j3 = rp
	j4 = b1
	j5 = e5
	goto bS
r:
	sE = c
	sF = HQ
	sG = b1
	sH = e5
	goto gh
n9:
	H8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H8 {
		goto gm
	}
	H9 = H8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H9
	if H9 != 0 {
		goto gm
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
gm:
	Fn8603(m, j6)
	a = m.M
	Fn8603(m, j7)
	a = m.M
	ago = m.G12
	gI = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ago == gI {
		goto gn
	}
	agp = m.G11
	if gI == agp {
		goto gn
	}
	agq = m.G5
	if gI != agq {
		goto oi
	}
gn:
	agr = m.G12
	Ic = base.B2i32(gI == agr)
oj:
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	j8 = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if Ic != 0 {
		goto ok
	}
	if 1073741823 < j8 {
		goto gp
	}
	Id = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = Id
	if Id != 0 {
		goto gp
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
gp:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ags = m.G5
	Ie = *(*int32)(unsafe.Add(a, uint32(ags)))
	if 1073741823 < Ie {
		goto ol
	}
	agt = m.G5
	*(*int32)(unsafe.Add(a, uint32(agt))) = Ie + 1
ol:
	If = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = If
	Ii = If
om:
	agw = m.G1
	agx = *(*int32)(unsafe.Add(a, uint32(b)+192))
	agy = *(*int32)(unsafe.Add(a, uint32(agw)+uint32(_consts[176])))
	agz = m.Env.PyDict_SetItem(m, agx, agy, Ii)
	a = m.M
	if agz < 0 {
		goto c
	}
	rr = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Ij = *(*int32)(unsafe.Add(a, uint32(rr)))
	if 1073741823 < Ij {
		goto gq
	}
	Ik = Ij + -1
	*(*int32)(unsafe.Add(a, uint32(rr))) = Ik
	if Ik != 0 {
		goto gq
	}
	m.Env.X_Py_Dealloc(m, rr)
	a = m.M
gq:
	Il = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Il
	Im = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Im
	if Im != 0 {
		goto on
	}
	rs = 0
	sA = rs
	sB = rs
	sC = 276
	sD = rs
gr:
	Fn8603(m, sA)
	a = m.M
	Fn8603(m, sD)
	a = m.M
	bl = sB
	bm = sC
	bn = Il
	goto b
oa:
	af7 = m.Env.PyObject_GetAttr(m, b1, HS)
	a = m.M
	e6 = af7
	goto ob
oc:
	agb = m.Env.PyObject_GetAttr(m, e6, HU)
	a = m.M
	er = agb
	goto od
oe:
	agg = m.Env.PyObject_GetAttr(m, b1, H0)
	a = m.M
	cI = agg
	goto of
og:
	agk = m.Env.PyObject_GetAttr(m, cI, H2)
	a = m.M
	ro = agk
	goto oh
oi:
	Ia = m.Env.PyObject_IsTrue(m, gI)
	a = m.M
	if 0 <= Ia {
		Ic = Ia
		goto oj
	}
	Ib = 0
	bl = Ib
	bm = 272
	bn = Ib
	goto b
ok:
	if 1073741823 < j8 {
		gK = gJ
		goto oo
	}
	*(*int32)(unsafe.Add(a, uint32(gJ))) = j8 + 1
	agu = *(*int32)(unsafe.Add(a, uint32(b)+172))
	gK = agu
oo:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gK
	Ig = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < Ig {
		goto gs
	}
	Ih = Ig + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = Ih
	if Ih != 0 {
		goto gs
	}
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
gs:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	agv = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Ii = agv
	goto om
on:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	agA = m.Env.PyDict_Size(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = agA
	In = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < In {
		goto op
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = In + 1
op:
	Io = 0
	j9 = Io
	ka = b + 204
	kb = Io
bT:
	*(*int32)(unsafe.Add(a, uint32(ka))) = 0
	kc = j9
	kd = kb
oq:
	Ip = 277
	agB = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Iq = 1
	agC = Fn8780(m, c, agB, b+196, b+204, b+168, Iq)
	a = m.M
	switch agC + Iq {
	case 0:
		sA = kc
		sB = c
		sC = Ip
		sD = kd
		goto gr
	case 1:
		goto or
	default:
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn8603(m, kd)
	a = m.M
	Ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Ir
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn8603(m, kc)
	a = m.M
	agD = m.G1
	Is = *(*int32)(unsafe.Add(a, uint32(agD)+uint32(_consts[174])))
	agE = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	It = *(*int32)(unsafe.Add(a, uint32(agE)+72))
	if It == Ir {
		goto os
	}
	agF = m.T0[It].(func(*base.Module, int32, int32) int32)(m, b2, Is)
	a = m.M
	cJ = agF
ot:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cJ
	if cJ == 0 {
		goto s
	}
	agH = m.G1
	Iu = *(*int32)(unsafe.Add(a, uint32(agH)+uint32(_consts[177])))
	agI = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	Iv = *(*int32)(unsafe.Add(a, uint32(agI)+72))
	if Iv == 0 {
		goto ou
	}
	agJ = m.T0[Iv].(func(*base.Module, int32, int32) int32)(m, cJ, Iu)
	a = m.M
	ke = agJ
ov:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ke
	if ke == 0 {
		goto s
	}
	Iw = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < Iw {
		gL = ke
		goto ow
	}
	Ix = Iw + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = Ix
	if Ix != 0 {
		goto ox
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
ox:
	agL = *(*int32)(unsafe.Add(a, uint32(b)+204))
	gL = agL
ow:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	Iy = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < Iy {
		goto gt
	}
	Iz = Iy + -1
	*(*int32)(unsafe.Add(a, uint32(gL))) = Iz
	if Iz != 0 {
		goto gt
	}
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
gt:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	agM = m.G5
	if gL == agM {
		kc = b2
		kd = e7
		goto oq
	}
	agN = m.G1
	IA = *(*int32)(unsafe.Add(a, uint32(agN)+uint32(_consts[174])))
	agO = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	IB = *(*int32)(unsafe.Add(a, uint32(agO)+72))
	if IB == 0 {
		goto oy
	}
	agP = m.T0[IB].(func(*base.Module, int32, int32) int32)(m, b2, IA)
	a = m.M
	e8 = agP
oz:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e8
	if e8 == 0 {
		goto s
	}
	agR = m.G1
	IC = *(*int32)(unsafe.Add(a, uint32(agR)+uint32(_consts[177])))
	agS = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	ID = *(*int32)(unsafe.Add(a, uint32(agS)+72))
	if ID == 0 {
		goto oA
	}
	agT = m.T0[ID].(func(*base.Module, int32, int32) int32)(m, e8, IC)
	a = m.M
	es = agT
oB:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = es
	if es == 0 {
		goto s
	}
	rt = *(*int32)(unsafe.Add(a, uint32(b)+204))
	IE = *(*int32)(unsafe.Add(a, uint32(rt)))
	if 1073741823 < IE {
		goto gu
	}
	IF = IE + -1
	*(*int32)(unsafe.Add(a, uint32(rt))) = IF
	if IF != 0 {
		goto gu
	}
	m.Env.X_Py_Dealloc(m, rt)
	a = m.M
gu:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	agV = *(*int32)(unsafe.Add(a, uint32(b)+172))
	agW = m.Env.PyDict_SetItem(m, agV, e7, es)
	a = m.M
	if agW != 0 {
		goto s
	}
	ru = b + 168
	IG = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < IG {
		j9 = b2
		ka = ru
		kb = e7
		goto bT
	}
	IH = IG + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = IH
	if IH != 0 {
		j9 = b2
		ka = ru
		kb = e7
		goto bT
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
	j9 = b2
	ka = ru
	kb = e7
	goto bT
s:
	sA = b2
	sB = c
	sC = Ip
	sD = e7
	goto gr
or:
	II = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < II {
		goto gv
	}
	IJ = II + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = IJ
	if IJ != 0 {
		goto gv
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
gv:
	Fn8603(m, kc)
	a = m.M
	Fn8603(m, kd)
	a = m.M
	agX = m.G12
	gM = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if agX == gM {
		goto gw
	}
	agY = m.G11
	if gM == agY {
		goto gw
	}
	agZ = m.G5
	if gM != agZ {
		goto oC
	}
gw:
	ag0 = m.G12
	IM = base.B2i32(gM == ag0)
oD:
	gN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	kf = *(*int32)(unsafe.Add(a, uint32(gN)))
	if IM != 0 {
		goto oE
	}
	if 1073741823 < kf {
		goto gx
	}
	IN = kf + -1
	*(*int32)(unsafe.Add(a, uint32(gN))) = IN
	if IN != 0 {
		goto gx
	}
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
gx:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ag1 = m.G5
	IO = *(*int32)(unsafe.Add(a, uint32(ag1)))
	if 1073741823 < IO {
		goto oF
	}
	ag2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag2))) = IO + 1
oF:
	IP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = IP
	IS = IP
oG:
	ag5 = m.G1
	ag6 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	ag7 = *(*int32)(unsafe.Add(a, uint32(ag5)+uint32(_consts[178])))
	ag8 = m.Env.PyDict_SetItem(m, ag6, ag7, IS)
	a = m.M
	if ag8 < 0 {
		goto c
	}
	rv = *(*int32)(unsafe.Add(a, uint32(b)+188))
	IT = *(*int32)(unsafe.Add(a, uint32(rv)))
	if 1073741823 < IT {
		goto gy
	}
	IU = IT + -1
	*(*int32)(unsafe.Add(a, uint32(rv))) = IU
	if IU != 0 {
		goto gy
	}
	m.Env.X_Py_Dealloc(m, rv)
	a = m.M
gy:
	IV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = IV
	ag9 = m.G1
	IW = *(*int32)(unsafe.Add(a, uint32(ag9)+uint32(_consts[179])))
	aha = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	IX = *(*int32)(unsafe.Add(a, uint32(aha)+72))
	if IX == IV {
		goto oH
	}
	ahb = m.T0[IX].(func(*base.Module, int32, int32) int32)(m, ae, IW)
	a = m.M
	kg = ahb
oI:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = kg
	if kg != 0 {
		goto oJ
	}
	IY = 0
	bl = IY
	bm = 280
	bn = IY
	goto b
os:
	agG = m.Env.PyObject_GetAttr(m, b2, Is)
	a = m.M
	cJ = agG
	goto ot
ou:
	agK = m.Env.PyObject_GetAttr(m, cJ, Iu)
	a = m.M
	ke = agK
	goto ov
oy:
	agQ = m.Env.PyObject_GetAttr(m, b2, IA)
	a = m.M
	e8 = agQ
	goto oz
oA:
	agU = m.Env.PyObject_GetAttr(m, e8, IC)
	a = m.M
	es = agU
	goto oB
oC:
	IK = m.Env.PyObject_IsTrue(m, gM)
	a = m.M
	if 0 <= IK {
		IM = IK
		goto oD
	}
	IL = 0
	bl = IL
	bm = 276
	bn = IL
	goto b
oE:
	if 1073741823 < kf {
		gO = gN
		goto oK
	}
	*(*int32)(unsafe.Add(a, uint32(gN))) = kf + 1
	ag3 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	gO = ag3
oK:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gO
	IQ = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < IQ {
		goto gz
	}
	IR = IQ + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = IR
	if IR != 0 {
		goto gz
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
gz:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ag4 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	IS = ag4
	goto oG
oH:
	ahc = m.Env.PyObject_GetAttr(m, ae, IW)
	a = m.M
	kg = ahc
	goto oI
oJ:
	ahd = m.G1
	ahe = *(*int32)(unsafe.Add(a, uint32(b)+192))
	ahf = *(*int32)(unsafe.Add(a, uint32(ahd)+uint32(_consts[87])))
	ahg = m.Env.PyDict_SetItem(m, ahe, ahf, kg)
	a = m.M
	if ahg < 0 {
		goto c
	}
	rw = *(*int32)(unsafe.Add(a, uint32(b)+188))
	IZ = *(*int32)(unsafe.Add(a, uint32(rw)))
	if 1073741823 < IZ {
		goto gA
	}
	I0 = IZ + -1
	*(*int32)(unsafe.Add(a, uint32(rw))) = I0
	if I0 != 0 {
		goto gA
	}
	m.Env.X_Py_Dealloc(m, rw)
	a = m.M
gA:
	rx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = rx
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = rx
	ry = 281
	ahh = m.G1
	ahi = *(*int32)(unsafe.Add(a, uint32(ahh)+uint32(_consts[180])))
	cc = Fn8622(m, ahi)
	a = m.M
	if cc == rx {
		dH = ry
		goto g
	}
	e9 = Fn8788(m, ai, bU, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e9
	if e9 == 0 {
		bl = cc
		bm = 282
		bn = 0
		goto b
	}
	gP = 0
	gQ = m.G1
	ahj = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[181])))
	ahk = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[116])))
	ahl = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[75])))
	ahm = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[182])))
	I1 = Fn8624(m, gQ+772868, gP, ahj, gP, ahk, ahl, ahm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = I1
	if I1 == 0 {
		bl = cc
		bm = 283
		bn = gP
		goto b
	}
	ahn = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	aho = m.G22
	if ahn == aho {
		goto oL
	}
	kh = -2147483647
	dD = cc
	ki = aB
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e9
	ahp = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ahp
	ahq = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ahq
	ahr = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(ahr)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dE
	if dE != 0 {
		goto oM
	}
	bl = dD
	bm = ry
	bn = gP
	goto b
oL:
	rz = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = rz
	gR = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	I2 = *(*int32)(unsafe.Add(a, uint32(rz)))
	if 1073741823 < I2 {
		goto oN
	}
	*(*int32)(unsafe.Add(a, uint32(rz))) = I2 + 1
oN:
	I3 = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < I3 {
		goto oO
	}
	*(*int32)(unsafe.Add(a, uint32(gR))) = I3 + 1
oO:
	rA = 2
	rB = b + 128
	I4 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < I4 {
		kh = rA
		dD = gR
		ki = rB
		goto bU
	}
	I5 = I4 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = I5
	if I5 != 0 {
		kh = rA
		dD = gR
		ki = rB
		goto bU
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	kh = rA
	dD = gR
	ki = rB
	goto bU
oM:
	I6 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < I6 {
		goto oP
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = I6 + 1
oP:
	ahs = m.Env.PyObject_Vectorcall(m, dD, ki, kh, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ahs
	aht = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn8603(m, aht)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	I7 = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < I7 {
		goto gB
	}
	I8 = I7 + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = I8
	if I8 != 0 {
		goto gB
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
gB:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	rC = *(*int32)(unsafe.Add(a, uint32(b)+204))
	I9 = *(*int32)(unsafe.Add(a, uint32(rC)))
	if 1073741823 < I9 {
		goto gC
	}
	Ja = I9 + -1
	*(*int32)(unsafe.Add(a, uint32(rC))) = Ja
	if Ja != 0 {
		goto gC
	}
	m.Env.X_Py_Dealloc(m, rC)
	a = m.M
gC:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	Jb = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < Jb {
		goto gD
	}
	Jc = Jb + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = Jc
	if Jc != 0 {
		goto gD
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
gD:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	Jd = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < Jd {
		goto gE
	}
	Je = Jd + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = Je
	if Je != 0 {
		goto gE
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
gE:
	Jf = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if Jf == 0 {
		bl = 0
		bm = ry
		bn = gP
		goto b
	}
	ahu = m.G1
	ahv = *(*int32)(unsafe.Add(a, uint32(b)+192))
	ahw = *(*int32)(unsafe.Add(a, uint32(ahu)+uint32(_consts[88])))
	ahx = m.Env.PyDict_SetItem(m, ahv, ahw, Jf)
	a = m.M
	if ahx < 0 {
		goto c
	}
	rD = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Jg = *(*int32)(unsafe.Add(a, uint32(rD)))
	if 1073741823 < Jg {
		goto gF
	}
	Jh = Jg + -1
	*(*int32)(unsafe.Add(a, uint32(rD))) = Jh
	if Jh != 0 {
		goto gF
	}
	m.Env.X_Py_Dealloc(m, rD)
	a = m.M
gF:
	Ji = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Ji
	ahy = m.G1
	ahz = *(*int32)(unsafe.Add(a, uint32(ahy)+uint32(_consts[180])))
	Jj = Fn8622(m, ahz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = Jj
	rE = 285
	if Jj == Ji {
		dH = rE
		goto g
	}
	Jk = Fn8788(m, ah, bV, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Jk
	if Jk == 0 {
		Jl = 0
		bl = Jl
		bm = 286
		bn = Jl
		goto b
	}
	gS = m.G1
	Jm = 0
	ahA = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[181])))
	ahB = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[116])))
	ahC = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[75])))
	ahD = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[184])))
	fa = Fn8624(m, gS+772884, Jm, ahA, Jm, ahB, ahC, ahD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fa
	if fa == 0 {
		Jn = 0
		bl = Jn
		bm = 287
		bn = Jn
		goto b
	}
	et = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ahE = *(*int32)(unsafe.Add(a, uint32(et)+4))
	ahF = m.G22
	if ahE == ahF {
		goto oQ
	}
	kk = 0
	gT = et
	Js = -2147483647
	Jt = aB
oR:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = kk
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fa
	ahG = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ahG
	ahH = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(ahH)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gU
	if gU != 0 {
		goto oS
	}
	bl = kk
	bm = rE
	bn = 0
	goto b
oQ:
	kj = *(*int32)(unsafe.Add(a, uint32(et)+8))
	rF = *(*int32)(unsafe.Add(a, uint32(et)+12))
	Jo = *(*int32)(unsafe.Add(a, uint32(rF)))
	if 1073741823 < Jo {
		goto oT
	}
	*(*int32)(unsafe.Add(a, uint32(rF))) = Jo + 1
oT:
	Jp = *(*int32)(unsafe.Add(a, uint32(kj)))
	if 1073741823 < Jp {
		goto oU
	}
	*(*int32)(unsafe.Add(a, uint32(kj))) = Jp + 1
oU:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = kj
	Jq = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < Jq {
		goto gG
	}
	Jr = Jq + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = Jr
	if Jr != 0 {
		goto gG
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
gG:
	kk = rF
	gT = kj
	Js = 2
	Jt = b + 128
	goto oR
oS:
	Ju = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < Ju {
		Jv = gU
		goto oV
	}
	*(*int32)(unsafe.Add(a, uint32(gU))) = Ju + 1
	ahI = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Jv = ahI
oV:
	ahJ = m.Env.PyObject_Vectorcall(m, gT, Jt, Js, Jv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ahJ
	Fn8603(m, kk)
	a = m.M
	rG = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Jw = *(*int32)(unsafe.Add(a, uint32(rG)))
	if 1073741823 < Jw {
		goto gH
	}
	Jx = Jw + -1
	*(*int32)(unsafe.Add(a, uint32(rG))) = Jx
	if Jx != 0 {
		goto gH
	}
	m.Env.X_Py_Dealloc(m, rG)
	a = m.M
gH:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	Jy = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < Jy {
		goto gI
	}
	Jz = Jy + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = Jz
	if Jz != 0 {
		goto gI
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
gI:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	rH = *(*int32)(unsafe.Add(a, uint32(b)+172))
	JA = *(*int32)(unsafe.Add(a, uint32(rH)))
	if 1073741823 < JA {
		goto gJ
	}
	JB = JA + -1
	*(*int32)(unsafe.Add(a, uint32(rH))) = JB
	if JB != 0 {
		goto gJ
	}
	m.Env.X_Py_Dealloc(m, rH)
	a = m.M
gJ:
	JC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = JC
	JD = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < JD {
		goto gK
	}
	JE = JD + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = JE
	if JE != 0 {
		goto gK
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
gK:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	JF = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if JF == 0 {
		bl = JC
		bm = rE
		bn = 0
		goto b
	}
	ahK = m.G1
	ahL = *(*int32)(unsafe.Add(a, uint32(b)+192))
	ahM = *(*int32)(unsafe.Add(a, uint32(ahK)+uint32(_consts[89])))
	ahN = m.Env.PyDict_SetItem(m, ahL, ahM, JF)
	a = m.M
	if ahN < 0 {
		goto c
	}
	rI = *(*int32)(unsafe.Add(a, uint32(b)+188))
	JG = *(*int32)(unsafe.Add(a, uint32(rI)))
	if 1073741823 < JG {
		goto gL
	}
	JH = JG + -1
	*(*int32)(unsafe.Add(a, uint32(rI))) = JH
	if JH != 0 {
		goto gL
	}
	m.Env.X_Py_Dealloc(m, rI)
	a = m.M
gL:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	rJ = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = rJ
	if rJ == 0 {
		JI = 0
		bl = JI
		bm = 289
		bn = JI
		goto b
	}
	ahO = m.G1
	ahP = *(*int32)(unsafe.Add(a, uint32(b)+192))
	ahQ = *(*int32)(unsafe.Add(a, uint32(ahO)+uint32(_consts[185])))
	ahR = m.Env.PyDict_SetItem(m, ahP, ahQ, rJ)
	a = m.M
	if ahR < 0 {
		goto c
	}
	rK = *(*int32)(unsafe.Add(a, uint32(b)+188))
	JJ = *(*int32)(unsafe.Add(a, uint32(rK)))
	if 1073741823 < JJ {
		goto gM
	}
	JK = JJ + -1
	*(*int32)(unsafe.Add(a, uint32(rK))) = JK
	if JK != 0 {
		goto gM
	}
	m.Env.X_Py_Dealloc(m, rK)
	a = m.M
gM:
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gV
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gV
	ahS = m.G1
	ahT = *(*int32)(unsafe.Add(a, uint32(ahS)+uint32(_consts[186])))
	ahU = Fn8623(m, ahT, b+132, -2147483647, gV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ahU
	Fn8603(m, gV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gV
	JL = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if JL == 0 {
		JM = 0
		bl = JM
		bm = 290
		bn = JM
		goto b
	}
	ahV = m.G1
	ahW = *(*int32)(unsafe.Add(a, uint32(b)+192))
	ahX = *(*int32)(unsafe.Add(a, uint32(ahV)+uint32(_consts[187])))
	ahY = m.Env.PyDict_SetItem(m, ahW, ahX, JL)
	a = m.M
	if ahY < 0 {
		goto c
	}
	rL = *(*int32)(unsafe.Add(a, uint32(b)+188))
	JN = *(*int32)(unsafe.Add(a, uint32(rL)))
	if 1073741823 < JN {
		goto gN
	}
	JO = JN + -1
	*(*int32)(unsafe.Add(a, uint32(rL))) = JO
	if JO != 0 {
		goto gN
	}
	m.Env.X_Py_Dealloc(m, rL)
	a = m.M
gN:
	JP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = JP
	ahZ = m.G1
	ah0 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	ah1 = *(*int32)(unsafe.Add(a, uint32(ahZ)+uint32(_consts[188])))
	ah2 = m.Env.PyDict_SetItem(m, ah0, ah1, bf)
	a = m.M
	if ah2 < JP {
		goto c
	}
	rM = m.Env.PyDict_Copy(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = rM
	rN = 292
	if rM == 0 {
		dH = rN
		goto g
	}
	ah3 = m.Env.PyDict_Update(m, rM, f)
	a = m.M
	if -1 < ah3 {
		goto oW
	}
	ah4 = m.G4
	ah5 = *(*int32)(unsafe.Add(a, uint32(ah4)))
	ah6 = m.Env.PyErr_ExceptionMatches(m, ah5)
	a = m.M
	if ah6 == 0 {
		dH = rN
		goto g
	}
	ah7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah8 = *(*int32)(unsafe.Add(a, uint32(ah7)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah8
	ah9 = m.G1
	aia = m.G13
	aib = *(*int32)(unsafe.Add(a, uint32(aia)))
	aic = m.Env.PyErr_Format(m, aib, ah9+43708, b)
	a = m.M
	JQ = 0
	bl = JQ
	bm = rN
	bn = JQ
	goto b
oW:
	aid = m.G1
	aie = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aif = *(*int32)(unsafe.Add(a, uint32(aid)+uint32(_consts[90])))
	aig = *(*int32)(unsafe.Add(a, uint32(b)+188))
	aih = m.Env.PyDict_SetItem(m, aie, aif, aig)
	a = m.M
	if aih < 0 {
		goto c
	}
	rO = *(*int32)(unsafe.Add(a, uint32(b)+188))
	JR = *(*int32)(unsafe.Add(a, uint32(rO)))
	if 1073741823 < JR {
		goto gO
	}
	JS = JR + -1
	*(*int32)(unsafe.Add(a, uint32(rO))) = JS
	if JS != 0 {
		goto gO
	}
	m.Env.X_Py_Dealloc(m, rO)
	a = m.M
gO:
	JT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = JT
	rP = Fn8793(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = rP
	JU = 293
	if rP == JT {
		dH = JU
		goto g
	}
	fb = m.Env.PyNumber_Or(m, ag, rP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fb
	if fb == 0 {
		dH = JU
		goto g
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	JV = *(*int32)(unsafe.Add(a, uint32(rQ)))
	if 1073741823 < JV {
		goto gP
	}
	JW = JV + -1
	*(*int32)(unsafe.Add(a, uint32(rQ))) = JW
	if JW != 0 {
		goto gP
	}
	m.Env.X_Py_Dealloc(m, rQ)
	a = m.M
gP:
	JX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = JX
	aii = m.G1
	aij = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aik = *(*int32)(unsafe.Add(a, uint32(aii)+uint32(_consts[173])))
	ail = m.Env.PyDict_SetItem(m, aij, aik, fb)
	a = m.M
	if ail < JX {
		goto c
	}
	JY = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < JY {
		goto gQ
	}
	JZ = JY + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = JZ
	if JZ != 0 {
		goto gQ
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
gQ:
	J0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = J0
	aim = m.G1
	ain = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aio = *(*int32)(unsafe.Add(a, uint32(aim)+uint32(_consts[92])))
	aip = m.Env.PyDict_SetItem(m, ain, aio, bu)
	a = m.M
	if aip < J0 {
		goto c
	}
	aiq = m.G1
	air = *(*int32)(unsafe.Add(a, uint32(b)+192))
	ais = *(*int32)(unsafe.Add(a, uint32(aiq)+uint32(_consts[91])))
	ait = m.Env.PyDict_SetItem(m, air, ais, ac)
	a = m.M
	if ait < 0 {
		goto c
	}
	aiu = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aiu
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gW
	J1 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = J1
	if J1 == gW {
		fd = gW
		fe = gW
		goto t
	}
	rR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = rR
	aiv = m.G5
	if l4 != aiv {
		goto oX
	}
	J2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J2 + 14935
	aiw = m.G4
	aix = *(*int32)(unsafe.Add(a, uint32(aiw)))
	aiy = m.Env.PyErr_Format(m, aix, J2+104551, b+16)
	a = m.M
	fd = rR
	fe = 0
t:
	Fn8603(m, fe)
	a = m.M
	Fn8603(m, fd)
	a = m.M
	bl = gW
	bm = 296
	bn = 0
	goto b
oY:
	J5 = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < J5 {
		goto gR
	}
	J6 = J5 + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = J6
	if J6 != 0 {
		goto gR
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
gR:
	J7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = J7
	Fn8603(m, gZ)
	a = m.M
	Fn8603(m, gY)
	a = m.M
	aiH = *(*int32)(unsafe.Add(a, uint32(b)+200))
	aiI = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aiJ = m.Env.PyDict_Update(m, aiH, aiI)
	a = m.M
	if J7 <= aiJ {
		goto oZ
	}
	J8 = 296
	aiK = m.G4
	aiL = *(*int32)(unsafe.Add(a, uint32(aiK)))
	aiM = m.Env.PyErr_ExceptionMatches(m, aiL)
	a = m.M
	if aiM == 0 {
		dH = J8
		goto g
	}
	aiN = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aiO = *(*int32)(unsafe.Add(a, uint32(aiN)+4))
	aiP = *(*int32)(unsafe.Add(a, uint32(aiO)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aiP
	aiQ = m.G1
	aiR = m.G13
	aiS = *(*int32)(unsafe.Add(a, uint32(aiR)))
	aiT = m.Env.PyErr_Format(m, aiS, aiQ+43708, b+32)
	a = m.M
	J9 = 0
	bl = J9
	bm = J8
	bn = J9
	goto b
oX:
	rS = 0
	aiz = m.G1
	aiA = *(*int32)(unsafe.Add(a, uint32(aiz)+uint32(_consts[140])))
	J3 = Fn8783(m, l4, rS, aiA, b+196, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = J3
	if J3 == rS {
		fd = rR
		fe = rS
		goto t
	}
	aiB = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn8603(m, aiB)
	a = m.M
	gX = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gX
	rT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = rT
	aiC = *(*int32)(unsafe.Add(a, uint32(b)+176))
	gY = rT
	gZ = rT
gS:
	aiD = *(*int32)(unsafe.Add(a, uint32(b)+196))
	aiE = Fn8780(m, gX, aiD, b+180, b+188, b+172, aiC)
	a = m.M
	switch aiE + 1 {
	case 0:
		fd = gY
		fe = gZ
		goto t
	case 1:
		goto oY
	default:
	}
	fc = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn8603(m, gZ)
	a = m.M
	rU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = rU
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn8603(m, gY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = rU
	J4 = m.Env.PySequence_Contains(m, cb, fc)
	a = m.M
	if rU <= J4 {
		goto o0
	}
	fd = g0
	fe = fc
	goto t
o1:
	fd = g0
	fe = fc
	goto t
o0:
	if J4 != 0 {
		gY = g0
		gZ = fc
		goto gS
	}
	aiF = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aiG = m.Env.PyDict_SetItem(m, aiF, fc, g0)
	a = m.M
	if aiG == 0 {
		gY = g0
		gZ = fc
		goto gS
	}
	goto o1
oZ:
	rV = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Ka = *(*int32)(unsafe.Add(a, uint32(rV)))
	if 1073741823 < Ka {
		goto gT
	}
	Kb = Ka + -1
	*(*int32)(unsafe.Add(a, uint32(rV))) = Kb
	if Kb != 0 {
		goto gT
	}
	m.Env.X_Py_Dealloc(m, rV)
	a = m.M
gT:
	kl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = kl
	cK = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = kl
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = kl
	g1 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = g1
	if g1 == 0 {
		aiU = m.G1
		aiV = m.G6
		aiW = *(*int32)(unsafe.Add(a, uint32(aiV)))
		m.Env.PyErr_SetString(m, aiW, aiU+40175)
		a = m.M
		km = 0
		h = l2
		i = bV
		j = ad
		k = e
		g = km
		l = 299
		n = c
		o = km
		p = km
		q = km
		r = cK
		s = cb
		t = bU
		u = bt
		v = bf
		w = a2
		x = a3
		y = a4
		z = a5
		A = a6
		B = a7
		C = a8
		D = a9
		E = ba
		F = bb
		G = bc
		H = bd
		I = be
		J = aD
		K = as
		L = av
		N = ae
		O = aj
		P = am
		Q = al
		R = af
		S = bu
		T = ac
		U = ag
		V = ab
		W = f
		X = ah
		Y = ai
		Z = ar
		aa = d
		goto a
	}
	Kc = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < Kc {
		Kd = g1
		Ke = kl
		goto o2
	}
	*(*int32)(unsafe.Add(a, uint32(g1))) = Kc + 1
	aiX = *(*int32)(unsafe.Add(a, uint32(b)+188))
	aiY = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Kd = aiX
	Ke = aiY
o2:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Kd
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Ke
	aiZ = m.G1
	ai0 = *(*int32)(unsafe.Add(a, uint32(aiZ)+uint32(_consts[189])))
	Kf = 0
	dF = Fn8623(m, ai0, b+132, -2147483646, Kf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dF
	ai1 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn8603(m, ai1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Kf
	rW = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Kg = *(*int32)(unsafe.Add(a, uint32(rW)))
	if 1073741823 < Kg {
		goto gU
	}
	Kh = Kg + -1
	*(*int32)(unsafe.Add(a, uint32(rW))) = Kh
	if Kh != 0 {
		goto gU
	}
	m.Env.X_Py_Dealloc(m, rW)
	a = m.M
gU:
	Ki = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Ki
	if dF == Ki {
		goto P
	}
	ai2 = m.G1
	Kj = *(*int32)(unsafe.Add(a, uint32(ai2)+uint32(_consts[190])))
	ai3 = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	Kk = *(*int32)(unsafe.Add(a, uint32(ai3)+72))
	if Kk == 0 {
		goto o3
	}
	ai4 = m.T0[Kk].(func(*base.Module, int32, int32) int32)(m, dF, Kj)
	a = m.M
	rX = ai4
o4:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = rX
	if rX == 0 {
		goto P
	}
	Kl = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < Kl {
		goto gV
	}
	Km = Kl + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = Km
	if Km != 0 {
		goto gV
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
gV:
	ff = m.Env.PyDict_Copy(m, l5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ff
	if ff == 0 {
		goto P
	}
	rY = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ai6 = *(*int32)(unsafe.Add(a, uint32(rY)+4))
	ai7 = m.G22
	if ai6 == ai7 {
		goto o5
	}
	kn = -2147483644
	ko = h0
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l1
	ai8 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ai8
	ai9 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	aja = Fn8623(m, ai9, ko, kn, ff)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aja
	ajb = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn8603(m, ajb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	Kr = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < Kr {
		goto gW
	}
	Ks = Kr + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = Ks
	if Ks != 0 {
		goto gW
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
gW:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	r4 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Kt = *(*int32)(unsafe.Add(a, uint32(r4)))
	if 1073741823 < Kt {
		goto gX
	}
	Ku = Kt + -1
	*(*int32)(unsafe.Add(a, uint32(r4))) = Ku
	if Ku != 0 {
		goto gX
	}
	m.Env.X_Py_Dealloc(m, r4)
	a = m.M
gX:
	Kv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Kv
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if aZ == Kv {
		goto P
	}
	r5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = r5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = r5
	ajc = m.G1
	ajd = *(*int32)(unsafe.Add(a, uint32(ajc)+uint32(_consts[191])))
	cL = Fn8622(m, ajd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cL
	fg = 301
	if cL == r5 {
		bW = fg
		goto d
	}
	Kw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Kw
	aje = m.G1
	ajf = *(*int32)(unsafe.Add(a, uint32(aje)+uint32(_consts[192])))
	cM = Fn8622(m, ajf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cM
	if cM == Kw {
		bW = fg
		goto d
	}
	ajg = m.G1
	Kx = *(*int32)(unsafe.Add(a, uint32(ajg)+uint32(_consts[193])))
	ajh = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	Ky = *(*int32)(unsafe.Add(a, uint32(ajh)+72))
	if Ky == 0 {
		goto o6
	}
	aji = m.T0[Ky].(func(*base.Module, int32, int32) int32)(m, aZ, Kx)
	a = m.M
	r6 = aji
o7:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = r6
	if r6 == 0 {
		bW = fg
		goto d
	}
	ajk = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	ajl = m.G22
	if ajk == ajl {
		goto o8
	}
	kp = -2147483645
	eu = cM
	kq = h0
bW:
	ajm = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ajm
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	ajn = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ajn
	KD = 0
	ajo = Fn8623(m, eu, kq, kp, KD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ajo
	ajp = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn8603(m, ajp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = KD
	sa = *(*int32)(unsafe.Add(a, uint32(b)+204))
	KE = *(*int32)(unsafe.Add(a, uint32(sa)))
	if 1073741823 < KE {
		goto gY
	}
	KF = KE + -1
	*(*int32)(unsafe.Add(a, uint32(sa))) = KF
	if KF != 0 {
		goto gY
	}
	m.Env.X_Py_Dealloc(m, sa)
	a = m.M
gY:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	KG = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < KG {
		goto gZ
	}
	KH = KG + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = KH
	if KH != 0 {
		goto gZ
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
gZ:
	KI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = KI
	ajq = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if ajq == KI {
		bW = fg
		goto d
	}
	ajr = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	ajs = m.G22
	if ajr == ajs {
		goto o9
	}
	ev = cL
	kr = -2147483646
	ks = aB
bX:
	ajt = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ajt
	aju = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aju
	ajv = m.G1
	ajw = *(*int32)(unsafe.Add(a, uint32(ajv)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ajw
	KN = 0
	ajx = Fn8623(m, ev, ks, kr, KN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ajx
	ajy = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn8603(m, ajy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = KN
	se = *(*int32)(unsafe.Add(a, uint32(b)+192))
	KO = *(*int32)(unsafe.Add(a, uint32(se)))
	if 1073741823 < KO {
		goto g0
	}
	KP = KO + -1
	*(*int32)(unsafe.Add(a, uint32(se))) = KP
	if KP != 0 {
		goto g0
	}
	m.Env.X_Py_Dealloc(m, se)
	a = m.M
g0:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	KQ = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < KQ {
		goto g1
	}
	KR = KQ + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = KR
	if KR != 0 {
		goto g1
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
g1:
	KS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = KS
	sf = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if sf == KS {
		bW = fg
		goto d
	}
	ajz = m.G1
	KT = *(*int32)(unsafe.Add(a, uint32(ajz)+uint32(_consts[194])))
	ajA = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	KU = *(*int32)(unsafe.Add(a, uint32(ajA)+76))
	if KU == 0 {
		goto pa
	}
	ajB = m.T0[KU].(func(*base.Module, int32, int32, int32) int32)(m, aZ, KT, sf)
	a = m.M
	KV = ajB
pb:
	if KV < 0 {
		bW = fg
		goto d
	}
	sg = *(*int32)(unsafe.Add(a, uint32(b)+200))
	KW = *(*int32)(unsafe.Add(a, uint32(sg)))
	if 1073741823 < KW {
		goto g2
	}
	KX = KW + -1
	*(*int32)(unsafe.Add(a, uint32(sg))) = KX
	if KX != 0 {
		goto g2
	}
	m.Env.X_Py_Dealloc(m, sg)
	a = m.M
g2:
	KY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = KY
	ajD = m.G1
	ajE = *(*int32)(unsafe.Add(a, uint32(ajD)+uint32(_consts[80])))
	dG = Fn8622(m, ajE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dG
	KZ = 303
	if dG == KY {
		bW = KZ
		goto d
	}
	ajF = m.G12
	if dG == ajF {
		goto g3
	}
	ajG = m.G11
	if dG == ajG {
		goto g3
	}
	ajH = m.G5
	if dG != ajH {
		goto pc
	}
g3:
	ajI = m.G12
	kt = dG
	K1 = base.B2i32(dG != ajI)
pd:
	K2 = *(*int32)(unsafe.Add(a, uint32(kt)))
	if 1073741823 < K2 {
		goto g4
	}
	K3 = K2 + -1
	*(*int32)(unsafe.Add(a, uint32(kt))) = K3
	if K3 != 0 {
		goto g4
	}
	m.Env.X_Py_Dealloc(m, kt)
	a = m.M
g4:
	K4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = K4
	if K1 == K4 {
		goto pe
	}
	sh = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = sh
	si = 306
	if sh == 0 {
		bW = si
		goto d
	}
	ajK = m.G1
	ajL = *(*int32)(unsafe.Add(a, uint32(ajK)+uint32(_consts[124])))
	K5 = Fn8794(m, aZ, ajL, sh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = K5
	if K5 == 0 {
		bW = si
		goto d
	}
	sj = *(*int32)(unsafe.Add(a, uint32(b)+192))
	K6 = *(*int32)(unsafe.Add(a, uint32(sj)))
	if 1073741823 < K6 {
		goto g5
	}
	K7 = K6 + -1
	*(*int32)(unsafe.Add(a, uint32(sj))) = K7
	if K7 != 0 {
		goto g5
	}
	m.Env.X_Py_Dealloc(m, sj)
	a = m.M
g5:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	ku = *(*int32)(unsafe.Add(a, uint32(b)+188))
	K8 = *(*int32)(unsafe.Add(a, uint32(ku)))
	if 1073741823 < K8 {
		goto pf
	}
	*(*int32)(unsafe.Add(a, uint32(ku))) = K8 + 1
pf:
	sk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = sk
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ku
	ajM = m.G1
	ajN = *(*int32)(unsafe.Add(a, uint32(ajM)+uint32(_consts[195])))
	ajO = m.Env.PyObject_VectorcallMethod(m, ajN, b+128, int32(-2147483647), sk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ajO
	Fn8603(m, ku)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = sk
	sl = *(*int32)(unsafe.Add(a, uint32(b)+188))
	K9 = *(*int32)(unsafe.Add(a, uint32(sl)))
	if 1073741823 < K9 {
		goto g6
	}
	La = K9 + -1
	*(*int32)(unsafe.Add(a, uint32(sl))) = La
	if La != 0 {
		goto g6
	}
	m.Env.X_Py_Dealloc(m, sl)
	a = m.M
g6:
	Lb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Lb
	kv = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if kv == Lb {
		bW = si
		goto d
	}
	Lc = *(*int32)(unsafe.Add(a, uint32(kv)))
	if 1073741823 < Lc {
		goto g7
	}
	Ld = Lc + -1
	*(*int32)(unsafe.Add(a, uint32(kv))) = Ld
	if Ld != 0 {
		goto g7
	}
	m.Env.X_Py_Dealloc(m, kv)
	a = m.M
g7:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
pe:
	ajP = m.G12
	if af == ajP {
		goto g8
	}
	ajQ = m.G11
	if af == ajQ {
		goto g8
	}
	ajR = m.G5
	if af != ajR {
		goto pg
	}
g8:
	ajS = m.G12
	Lf = base.B2i32(af == ajS)
ph:
	if Lf == 0 {
		goto g9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aZ
	Lg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < Lg {
		Lh = aZ
		goto pi
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = Lg + 1
	ajT = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Lh = ajT
pi:
	sm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = sm
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Lh
	ajU = m.G1
	ajV = *(*int32)(unsafe.Add(a, uint32(ajU)+uint32(_consts[196])))
	ajW = m.Env.PyObject_VectorcallMethod(m, ajV, b+128, int32(-2147483647), sm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ajW
	ajX = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn8603(m, ajX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = sm
	kw = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if kw != 0 {
		goto pj
	}
	Li = 309
pk:
	sn = 0
	h = l2
	i = bV
	j = ad
	k = e
	g = sn
	l = Li
	n = c
	o = sn
	p = sn
	q = aZ
	r = cK
	s = cb
	t = bU
	u = bt
	v = bf
	w = a2
	x = a3
	y = a4
	z = a5
	A = a6
	B = a7
	C = a8
	D = a9
	E = ba
	F = bb
	G = bc
	H = bd
	I = be
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = bu
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
P:
	kC = 0
	h = l2
	i = bV
	j = ad
	k = e
	g = kC
	l = 299
	n = c
	o = kC
	p = kC
	q = kC
	r = cK
	s = cb
	t = bU
	u = bt
	v = bf
	w = a2
	x = a3
	y = a4
	z = a5
	A = a6
	B = a7
	C = a8
	D = a9
	E = ba
	F = bb
	G = bc
	H = bd
	I = be
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = bu
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
o3:
	ai5 = m.Env.PyObject_GetAttr(m, dF, Kj)
	a = m.M
	rX = ai5
	goto o4
o5:
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = rZ
	r0 = *(*int32)(unsafe.Add(a, uint32(rY)+8))
	Kn = *(*int32)(unsafe.Add(a, uint32(rZ)))
	if 1073741823 < Kn {
		goto pl
	}
	*(*int32)(unsafe.Add(a, uint32(rZ))) = Kn + 1
pl:
	Ko = *(*int32)(unsafe.Add(a, uint32(r0)))
	if 1073741823 < Ko {
		goto pm
	}
	*(*int32)(unsafe.Add(a, uint32(r0))) = Ko + 1
pm:
	r1 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = r0
	r2 = 5
	r3 = b + 128
	Kp = *(*int32)(unsafe.Add(a, uint32(r1)))
	if 1073741823 < Kp {
		kn = r2
		ko = r3
		goto bV
	}
	Kq = Kp + -1
	*(*int32)(unsafe.Add(a, uint32(r1))) = Kq
	if Kq != 0 {
		kn = r2
		ko = r3
		goto bV
	}
	m.Env.X_Py_Dealloc(m, r1)
	a = m.M
	kn = r2
	ko = r3
	goto bV
d:
	sz = 0
	h = l2
	i = bV
	j = ad
	k = e
	g = sz
	l = bW
	n = c
	o = sz
	p = sz
	q = aZ
	r = cK
	s = cb
	t = bU
	u = bt
	v = bf
	w = a2
	x = a3
	y = a4
	z = a5
	A = a6
	B = a7
	C = a8
	D = a9
	E = ba
	F = bb
	G = bc
	H = bd
	I = be
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = bu
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
o6:
	ajj = m.Env.PyObject_GetAttr(m, aZ, Kx)
	a = m.M
	r6 = ajj
	goto o7
o8:
	r7 = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = r7
	fh = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	Kz = *(*int32)(unsafe.Add(a, uint32(r7)))
	if 1073741823 < Kz {
		goto pn
	}
	*(*int32)(unsafe.Add(a, uint32(r7))) = Kz + 1
pn:
	KA = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < KA {
		goto po
	}
	*(*int32)(unsafe.Add(a, uint32(fh))) = KA + 1
po:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fh
	r8 = 4
	r9 = b + 128
	KB = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < KB {
		kp = r8
		eu = fh
		kq = r9
		goto bW
	}
	KC = KB + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = KC
	if KC != 0 {
		kp = r8
		eu = fh
		kq = r9
		goto bW
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
	kp = r8
	eu = fh
	kq = r9
	goto bW
o9:
	sb = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = sb
	fi = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	KJ = *(*int32)(unsafe.Add(a, uint32(sb)))
	if 1073741823 < KJ {
		goto pp
	}
	*(*int32)(unsafe.Add(a, uint32(sb))) = KJ + 1
pp:
	KK = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < KK {
		goto pq
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = KK + 1
pq:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fi
	sc = 3
	sd = b + 128
	KL = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < KL {
		ev = fi
		kr = sc
		ks = sd
		goto bX
	}
	KM = KL + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = KM
	if KM != 0 {
		ev = fi
		kr = sc
		ks = sd
		goto bX
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	ev = fi
	kr = sc
	ks = sd
	goto bX
pa:
	ajC = m.Env.PyObject_SetAttr(m, aZ, KT, sf)
	a = m.M
	KV = ajC
	goto pb
pc:
	K0 = m.Env.PyObject_IsTrue(m, dG)
	a = m.M
	if K0 < 0 {
		bW = KZ
		goto d
	}
	ajJ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	kt = ajJ
	K1 = base.B2i32(K0 == 0)
	goto pd
g9:
	so = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = so
	ajY = m.G1
	ajZ = *(*int32)(unsafe.Add(a, uint32(ajY)+uint32(_consts[140])))
	Ll = Fn8783(m, l4, so, ajZ, b+180, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Ll
	Lm = 313
	if Ll == so {
		bW = Lm
		goto d
	}
	aj0 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn8603(m, aj0)
	a = m.M
	Ln = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Ln
	kx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = kx
	fj = l2
	Lo = Ln
	fk = kx
	ky = kx
pr:
	aj1 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aj2 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	aj3 = Fn8780(m, Lo, aj1, b+196, b+188, b+184, aj2)
	a = m.M
	switch aj3 + 1 {
	case 0:
		h = fj
		i = bV
		j = ad
		k = e
		g = kx
		l = Lm
		n = c
		o = fk
		p = ky
		q = aZ
		r = cK
		s = cb
		t = bU
		u = bt
		v = bf
		w = a2
		x = a3
		y = a4
		z = a5
		A = a6
		B = a7
		C = a8
		D = a9
		E = ba
		F = bb
		G = bc
		H = bd
		I = be
		J = aD
		K = as
		L = av
		N = ae
		O = aj
		P = am
		Q = al
		R = af
		S = bu
		T = ac
		U = ag
		V = ab
		W = f
		X = ah
		Y = ai
		Z = ar
		aa = d
		goto a
	case 1:
		goto ps
	default:
	}
	kz = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Lp = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < Lp {
		goto ha
	}
	Lq = Lp + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = Lq
	if Lq != 0 {
		goto ha
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
ha:
	sp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = sp
	sq = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn8603(m, ky)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = sp
	Lr = m.Env.PyDict_Contains(m, cK, kz)
	a = m.M
	if sp <= Lr {
		goto pt
	}
	LH = 314
pu:
	LI = 0
	LJ = LH
	LK = fk
pv:
	h = kz
	i = bV
	j = ad
	k = e
	g = LI
	l = LJ
	n = c
	o = LK
	p = sq
	q = aZ
	r = cK
	s = cb
	t = bU
	u = bt
	v = bf
	w = a2
	x = a3
	y = a4
	z = a5
	A = a6
	B = a7
	C = a8
	D = a9
	E = ba
	F = bb
	G = bc
	H = bd
	I = be
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = bu
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
pj:
	Lj = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < Lj {
		goto hb
	}
	Lk = Lj + -1
	*(*int32)(unsafe.Add(a, uint32(kw))) = Lk
	if Lk != 0 {
		goto hb
	}
	m.Env.X_Py_Dealloc(m, kw)
	a = m.M
hb:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	goto g9
pg:
	Le = m.Env.PyObject_IsTrue(m, af)
	a = m.M
	if 0 <= Le {
		Lf = Le
		goto ph
	}
	Li = 308
	goto pk
ps:
	sy = *(*int32)(unsafe.Add(a, uint32(b)+200))
	LE = *(*int32)(unsafe.Add(a, uint32(sy)))
	if 1073741823 < LE {
		goto hc
	}
	LF = LE + -1
	*(*int32)(unsafe.Add(a, uint32(sy))) = LF
	if LF != 0 {
		goto hc
	}
	m.Env.X_Py_Dealloc(m, sy)
	a = m.M
hc:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	LG = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < LG {
		goto pw
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = LG + 1
pw:
	hf = fj
	SS = aZ
	hg = bV
	hh = ad
	l8 = e
	hi = c
	hj = fk
	hk = ky
	hl = aZ
	hm = cK
	hn = cb
	ho = bU
	hp = bt
	hq = bf
	hr = a2
	hs = a3
	ht = a4
	hu = a5
	hv = a6
	hw = a7
	hx = a8
	hy = a9
	hz = ba
	hA = bb
	hB = bc
	hC = bd
	hD = be
	hE = aD
	hF = as
	hG = av
	hH = ae
	hI = aj
	hJ = am
	hK = al
	hL = af
	hM = bu
	hN = ac
	hO = ag
	hP = ab
	hQ = f
	hR = ah
	hS = ai
	hT = ar
	hU = d
	goto hs
pt:
	if Lr == 0 {
		goto px
	}
	sx = fk
hd:
	akc = *(*int32)(unsafe.Add(a, uint32(b)+200))
	fj = kz
	Lo = akc
	fk = sx
	ky = sq
	goto pr
px:
	aj4 = m.G1
	aj5 = *(*int32)(unsafe.Add(a, uint32(aj4)+uint32(_consts[197])))
	aj6 = m.G5
	b3 = Fn8794(m, sq, aj5, aj6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b3
	if b3 == 0 {
		LH = 315
		goto pu
	}
	Fn8603(m, fk)
	a = m.M
	Ls = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = Ls
	Lt = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	aj7 = *(*int32)(unsafe.Add(a, uint32(Lt)+64))
	if aj7 == Ls {
		sx = b3
		goto hd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	Lu = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < Lu {
		goto py
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = Lu + 1
py:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b3
	aj8 = m.G22
	if Lt != aj8 {
		kA = aB
		kB = -2147483646
		goto bY
	}
	sr = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = sr
	ss = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	Lv = *(*int32)(unsafe.Add(a, uint32(sr)))
	if 1073741823 < Lv {
		goto pz
	}
	*(*int32)(unsafe.Add(a, uint32(sr))) = Lv + 1
pz:
	Lw = *(*int32)(unsafe.Add(a, uint32(ss)))
	if 1073741823 < Lw {
		goto pA
	}
	*(*int32)(unsafe.Add(a, uint32(ss))) = Lw + 1
pA:
	st = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ss
	su = 3
	sv = b + 128
	Lx = *(*int32)(unsafe.Add(a, uint32(st)))
	if 1073741823 < Lx {
		kA = sv
		kB = su
		goto bY
	}
	Ly = Lx + -1
	*(*int32)(unsafe.Add(a, uint32(st))) = Ly
	if Ly != 0 {
		kA = sv
		kB = su
		goto bY
	}
	m.Env.X_Py_Dealloc(m, st)
	a = m.M
	kA = sv
	kB = su
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = kz
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aZ
	aj9 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aj9
	aka = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Lz = 0
	g2 = Fn8623(m, aka, kA, kB, Lz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g2
	akb = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn8603(m, akb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Lz
	sw = *(*int32)(unsafe.Add(a, uint32(b)+192))
	LA = *(*int32)(unsafe.Add(a, uint32(sw)))
	if 1073741823 < LA {
		goto he
	}
	LB = LA + -1
	*(*int32)(unsafe.Add(a, uint32(sw))) = LB
	if LB != 0 {
		goto he
	}
	m.Env.X_Py_Dealloc(m, sw)
	a = m.M
he:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	if g2 == 0 {
		LI = 0
		LJ = 317
		LK = b3
		goto pv
	}
	LC = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < LC {
		goto hf
	}
	LD = LC + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = LD
	if LD != 0 {
		goto hf
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
hf:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	sx = b3
	goto hd
dl:
	akz = *(*int32)(unsafe.Add(a, uint32(b)+200))
	as = cq
	av = bi
	xW = akz
	goto jK
jP:
	akq = m.Env.PyObject_GetAttr(m, bi, Oh)
	a = m.M
	eG = akq
	goto jQ
jR:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eG
	Ok = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < Ok {
		Ol = eG
		goto pB
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = Ok + 1
	akr = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Ol = akr
pB:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Ol
	aks = m.G1
	akt = *(*int32)(unsafe.Add(a, uint32(aks)+uint32(_consts[198])))
	Om = 0
	aku = m.Env.PyObject_VectorcallMethod(m, akt, b+128, int32(-2147483646), Om)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aku
	ls = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if ls == Om {
		goto bZ
	}
	On = *(*int32)(unsafe.Add(a, uint32(ls)))
	if 1073741823 < On {
		goto bZ
	}
	Oo = On + -1
	*(*int32)(unsafe.Add(a, uint32(ls))) = Oo
	if Oo != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, ls)
	a = m.M
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	tY = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Op = *(*int32)(unsafe.Add(a, uint32(tY)))
	if 1073741823 < Op {
		goto hg
	}
	Oq = Op + -1
	*(*int32)(unsafe.Add(a, uint32(tY))) = Oq
	if Oq != 0 {
		goto hg
	}
	m.Env.X_Py_Dealloc(m, tY)
	a = m.M
hg:
	Or = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Or
	lt = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if lt == 0 {
		cj = 0
		t0 = cj
		t1 = cj
		t2 = Oj
		t3 = cj
		t4 = cj
		t5 = cj
		t6 = cj
		t7 = cj
		t8 = cj
		t9 = cj
		ua = cj
		ub = Or
		goto bg
	}
	Os = *(*int32)(unsafe.Add(a, uint32(lt)))
	if 1073741823 < Os {
		goto hh
	}
	Ot = Os + -1
	*(*int32)(unsafe.Add(a, uint32(lt))) = Ot
	if Ot != 0 {
		goto hh
	}
	m.Env.X_Py_Dealloc(m, lt)
	a = m.M
hh:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bi
	Ou = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < Ou {
		Ov = bi
		goto pC
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = Ou + 1
	akv = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Ov = akv
pC:
	tZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = tZ
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Ov
	akw = m.G1
	akx = *(*int32)(unsafe.Add(a, uint32(akw)+uint32(_consts[199])))
	Ow = m.Env.PyObject_VectorcallMethod(m, akx, b+128, int32(-2147483647), tZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Ow
	lu = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if lu == tZ {
		g7 = Ow
		goto pD
	}
	Ox = *(*int32)(unsafe.Add(a, uint32(lu)))
	if 1073741823 < Ox {
		goto hi
	}
	Oy = Ox + -1
	*(*int32)(unsafe.Add(a, uint32(lu))) = Oy
	if Oy != 0 {
		goto hi
	}
	m.Env.X_Py_Dealloc(m, lu)
	a = m.M
hi:
	aky = *(*int32)(unsafe.Add(a, uint32(b)+192))
	g7 = aky
pD:
	Oz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Oz
	if g7 == 0 {
		OC = 169
		OD = Oz
		goto dj
	}
	OA = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < OA {
		goto hj
	}
	OB = OA + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = OB
	if OB != 0 {
		goto hj
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
hj:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	goto dl
i5:
	ud = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ud
	if ud == 0 {
		cP = cl
		goto e
	}
	akD = *(*int32)(unsafe.Add(a, uint32(b)+200))
	akE = m.Env.PyDict_SetItem(m, akD, cl, ud)
	a = m.M
	if akE != 0 {
		cP = cl
		goto e
	}
	ue = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Pm = *(*int32)(unsafe.Add(a, uint32(ue)))
	if 1073741823 < Pm {
		bN = cl
		goto a2
	}
	Pn = Pm + -1
	*(*int32)(unsafe.Add(a, uint32(ue))) = Pn
	if Pn != 0 {
		bN = cl
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ue)
	a = m.M
	bN = cl
	goto a2
iQ:
	Py = m.Env.PyObject_IsTrue(m, dO)
	a = m.M
	if Py < 0 {
		dQ = br
		eH = lz
		goto o
	}
	akN = *(*int32)(unsafe.Add(a, uint32(b)+188))
	lA = akN
	Pz = base.B2i32(Py == 0)
	goto iR
iV:
	PK = m.Env.PyObject_IsTrue(m, dP)
	a = m.M
	if PK < 0 {
		dQ = br
		eH = lz
		goto o
	}
	akW = *(*int32)(unsafe.Add(a, uint32(b)+188))
	lC = akW
	PL = base.B2i32(PK == 0)
	goto iW
cT:
	aN = 0
	cR = aN
	cS = ad
	cT = aN
	cU = eH
	cV = aN
	cW = aN
	cX = aN
	cY = PP
	cZ = aN
	c0 = aN
	c1 = aN
	c2 = aN
	c3 = aN
	c4 = aN
	c5 = aN
	c6 = aN
	c7 = aN
	c8 = aN
	c9 = aN
	da = aN
	db = aN
	dc = aN
	dd = aN
	de = aN
	df = aN
	dg = aN
	dh = aN
	di = aN
	dj = aN
	dk = aN
	dl = aN
	dm = aN
	dn = af
	goto f
hR:
	P2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if P2 == 0 {
		goto pE
	}
	ak1 = m.G17
	ak2 = *(*int32)(unsafe.Add(a, uint32(ak1)))
	ak3 = m.Env.PyErr_GivenExceptionMatches(m, P2, ak2)
	a = m.M
	if ak3 == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
pE:
	ug = Fn8640(m, uf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ug
	if ug == 0 {
		goto ch
	}
	eI = ug
	goto hT
hU:
	P3 = 0
	P4 = m.Env.PyObject_IsTrue(m, eI)
	a = m.M
	if P4 < P3 {
		uY = P3
		goto aS
	}
	ak8 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	lD = ak8
	P5 = base.B2i32(P4 == 0)
	goto hV
hW:
	Qa = m.Env.PyErr_Occurred(m)
	a = m.M
	if Qa == 0 {
		goto pF
	}
	alb = m.G17
	alc = *(*int32)(unsafe.Add(a, uint32(alb)))
	ald = m.Env.PyErr_GivenExceptionMatches(m, Qa, alc)
	a = m.M
	if ald == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
pF:
	ui = Fn8640(m, uh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ui
	if ui == 0 {
		goto ch
	}
	Qb = ui
	goto hY
hZ:
	Qi = m.Env.PyErr_Occurred(m)
	a = m.M
	if Qi == 0 {
		goto pG
	}
	alg = m.G17
	alh = *(*int32)(unsafe.Add(a, uint32(alg)))
	ali = m.Env.PyErr_GivenExceptionMatches(m, Qi, alh)
	a = m.M
	if ali == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
pG:
	ul = Fn8640(m, uk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ul
	if ul == 0 {
		goto cf
	}
	Qj = ul
	goto h1
h2:
	um = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Ql = *(*int32)(unsafe.Add(a, uint32(um)))
	if 1073741823 < Ql {
		goto hk
	}
	Qm = Ql + -1
	*(*int32)(unsafe.Add(a, uint32(um))) = Qm
	if Qm != 0 {
		goto hk
	}
	m.Env.X_Py_Dealloc(m, um)
	a = m.M
hk:
	Qn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Qn
	if Qk == Qn {
		ad = aw
		goto aQ
	}
	goto h6
h7:
	Qr = m.Env.PyErr_Occurred(m)
	a = m.M
	if Qr == 0 {
		goto hl
	}
	all = m.G17
	alm = *(*int32)(unsafe.Add(a, uint32(all)))
	aln = m.Env.PyErr_GivenExceptionMatches(m, Qr, alm)
	a = m.M
	if aln != 0 {
		goto pH
	}
	Qs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Qs
	eN = 139
	eO = Qs
	goto j
hl:
	Qt = Fn8640(m, un)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Qt
	if Qt != 0 {
		goto h9
	}
	eN = 139
	eO = lE
	goto j
pH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto hl
ia:
	alr = m.Env.PyObject_GetAttr(m, aw, Qu)
	a = m.M
	eJ = alr
	goto ib
ie:
	QP = m.Env.PyErr_Occurred(m)
	a = m.M
	if QP == 0 {
		goto hm
	}
	alA = m.G17
	alB = *(*int32)(unsafe.Add(a, uint32(alA)))
	alC = m.Env.PyErr_GivenExceptionMatches(m, QP, alB)
	a = m.M
	if alC != 0 {
		goto pI
	}
	QQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = QQ
	eN = 140
	eO = QQ
	goto j
hm:
	uz = Fn8640(m, uy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = uz
	if uz != 0 {
		eK = uz
		goto ih
	}
	eN = 140
	eO = fs
	goto j
pI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto hm
ii:
	alG = m.Env.PyObject_GetAttr(m, aw, QR)
	a = m.M
	uA = alG
	goto ij
ik:
	uB = *(*int32)(unsafe.Add(a, uint32(eK)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = uB
	ft = *(*int32)(unsafe.Add(a, uint32(eK)+8))
	QT = *(*int32)(unsafe.Add(a, uint32(uB)))
	if 1073741823 < QT {
		goto pJ
	}
	*(*int32)(unsafe.Add(a, uint32(uB))) = QT + 1
pJ:
	QU = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < QU {
		goto pK
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = QU + 1
pK:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ft
	uC = 3
	uD = b + 128
	QV = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < QV {
		eL = ft
		lJ = uC
		lK = uD
		goto aX
	}
	QW = QV + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = QW
	if QW != 0 {
		eL = ft
		lJ = uC
		lK = uD
		goto aX
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
	eL = ft
	lJ = uC
	lK = uD
	goto aX
il:
	Q8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q8 == 0 {
		goto hn
	}
	alP = m.G17
	alQ = *(*int32)(unsafe.Add(a, uint32(alP)))
	alR = m.Env.PyErr_GivenExceptionMatches(m, Q8, alQ)
	a = m.M
	if alR != 0 {
		goto pL
	}
	Q9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Q9
	Rb = Q9
pM:
	aF = 0
	h = l2
	i = aF
	j = aw
	k = e
	g = aF
	l = 141
	n = c
	o = aF
	p = aF
	q = Rb
	r = aF
	s = aF
	t = aF
	u = aF
	v = aF
	w = aF
	x = aF
	y = aF
	z = aF
	A = aF
	B = aF
	C = aF
	D = aF
	E = aF
	F = aF
	G = aF
	H = aF
	I = aF
	J = aF
	K = aF
	L = aF
	N = aF
	O = aF
	P = aF
	Q = aF
	R = aF
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = bz
	aa = dR
	goto a
hn:
	Ra = Fn8640(m, uG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Ra
	if Ra != 0 {
		goto in
	}
	Rb = he
	goto pM
pL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto hn
io:
	alV = m.Env.PyObject_GetAttr(m, aw, Rc)
	a = m.M
	uH = alV
	goto ip
iq:
	fu = *(*int32)(unsafe.Add(a, uint32(uI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fu
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)+8))
	Re = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < Re {
		goto pN
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = Re + 1
pN:
	Rf = *(*int32)(unsafe.Add(a, uint32(uJ)))
	if 1073741823 < Rf {
		goto pO
	}
	*(*int32)(unsafe.Add(a, uint32(uJ))) = Rf + 1
pO:
	uK = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = uJ
	uL = 3
	uM = b + 128
	Rg = *(*int32)(unsafe.Add(a, uint32(uK)))
	if 1073741823 < Rg {
		dS = fu
		lN = uL
		lO = uM
		goto aZ
	}
	Rh = Rg + -1
	*(*int32)(unsafe.Add(a, uint32(uK))) = Rh
	if Rh != 0 {
		dS = fu
		lN = uL
		lO = uM
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, uK)
	a = m.M
	dS = fu
	lN = uL
	lO = uM
	goto aZ
ir:
	al5 = m.Env.PyObject_GetAttr(m, aw, Rs)
	a = m.M
	lP = al5
	goto is
it:
	al9 = m.Env.PyObject_GetAttr(m, aw, RA)
	a = m.M
	lR = al9
	goto iu
iv:
	amd = m.Env.PyObject_GetAttr(m, aw, RI)
	a = m.M
	lS = amd
	goto iw
ix:
	ami = m.Env.PyObject_GetAttr(m, aw, RQ)
	a = m.M
	lT = ami
	goto iy
cE:
	goto h5
iz:
	amn = m.Env.PyObject_GetAttr(m, aw, RY)
	a = m.M
	lU = amn
	goto iA
iB:
	R0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < R0 {
		goto ho
	}
	R1 = R0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = R1
	if R1 != 0 {
		goto ho
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ho:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	vN = aw
	an = lU
	ah = uR
	ai = lQ
	bz = fv
	bY = dR
	goto hN
}
