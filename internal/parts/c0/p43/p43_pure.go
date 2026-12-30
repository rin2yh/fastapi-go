//go:build !arm64 && !amd64

package p43

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p42"
	"unsafe"
)

func Fn6223(m *base.Module, l0 int32) int32 {
	a := m.M
	var gK, b, gL, cv, gM, gN, gO, cw, cx, bk, bN, cy, cz, cA, cB, cC int32
	var cD, bO, gP, gQ, gR, gS, bP, cE, bQ, cF, gT, cG, bR, gU, cH, gV int32
	var cI, cJ, cK, cL, cM, cN, cO, bS, n, aY, cP, cQ, bT, gW, gX, av int32
	var bl, N, gY, gZ, cR, cS, g0, cT, cU, bU, aZ, g1, g2, bV, bm, bW int32
	var bX, bn, bo, bY, bp, bZ, b0, g3, g4, cV, cW, bq, g5, br, cX, cY int32
	var g6, cZ, c0, g7, a0, c1, g8, c2, g9, c3, ha, c4, hb, c5, c6, c7 int32
	var b1, b2, b3, hc, hd, he, c8, hf, c9, hg, da, hh, db, a1, dc, dd int32
	var de, df, hi, hj, dg, hk, hl, hm, hn, b4, ho, hp, hq, hr, b5, hs int32
	var ht, dh, hu, hv, C, b6, hw, hx, l, hy, hz, hA, di, aw, dj, dk int32
	var hB, hC, hD, dl, dm, bs, hE, hF, ax, dn, hG, hH, hI, do, dp, b7 int32
	var hJ, hK, hL, s, dq, dr, bt, ds, ay, dt, hM, hN, hO, du, dv, az int32
	var dw, hP, hQ, hR, dx, dy, dz, dA, b8, hS, f, bu, dB, dC, dD, H int32
	var dE, aA, dF, hT, hU, hV, dG, dH, aB, dI, hW, hX, hY, dJ, dK, aC int32
	var dL, hZ, h0, h1, dM, dN, aD, dO, h2, h3, h4, dP, dQ, dR, dS, b9 int32
	var h5, h6, h7, t, dT, dU, bv, dV, aE, dW, h8, h9, ia, dX, dY, aF int32
	var dZ, ib, ic, id, d0, d1, d2, d3, ie, ig, I, ih, d4, ii, d5, ij int32
	var ik, O, d6, d7, bw, il, im, in, d8, d9, ea, eb, io, ip, P, iq int32
	var ec, aG, ed, ir, is, it, ee, ef, eg, eh, ei, iu, iv, Q, iw, ej int32
	var aH, ek, ix, iy, iz, el, em, en, eo, ep, eq, iA, iB, a2, er, iC int32
	var iD, aI, es, et, bx, eu, iE, iF, iG, ev, ew, q, ex, iH, iI, u int32
	var by, iJ, ey, iK, iL, e, bz, D, ca, ez, iM, iN, iO, a3, iP, iQ int32
	var iR, iS, E, iT, a4, iU, iV, iW, eA, iX, iY, eB, eC, eD, eE, cb int32
	var F, iZ, i0, r, k, eF, eG, i1, i2, i3, eH, eI, i4, i5, i6, eJ int32
	var eK, i7, i8, i9, cc, eL, ja, jb, jc, a5, jd, je, jf, jg, R, jh int32
	var a6, eM, S, eN, eO, eP, eQ, ji, jj, jk, eR, jl, jm, eS, eT, eU int32
	var eV, eW, J, jn, jo, v, eX, o, eY, eZ, jp, jq, jr, e0, e1, js int32
	var jt, ju, cd, e2, jv, jw, jx, a7, jy, jz, jA, jB, T, jC, a8, e3 int32
	var U, e4, e5, e6, e7, jD, jE, jF, e8, jG, jH, e9, fa, fb, fc, ce int32
	var K, jI, jJ, w, p, fd, fe, jK, jL, jM, ff, fg, jN, jO, jP, cf int32
	var fh, jQ, jR, jS, a9, jT, jU, jV, jW, V, jX, ba, fi, W, fj, fk int32
	var fl, fm, jY, jZ, j0, fn, j1, j2, fo, fp, fq, fr, cg, bb, j3, j4 int32
	var X, x, fs, ft, j5, j6, j7, fu, fv, j8, j9, ka, ch, fw, kb, kc int32
	var kd, bc, ke, kf, kg, kh, Y, ki, bd, fx, Z, fy, fz, fA, fB, kj int32
	var kk, kl, fC, km, kn, fD, fE, fF, fG, ci, aJ, ko, kp, L, G, cj int32
	var fH, kq, kr, ks, be, kt, ku, kv, kw, aa, kx, bf, fI, ab, fJ, fK int32
	var fL, fM, ky, kz, kA, fN, kB, kC, fO, fP, fQ, fR, fS, fT, kD, kE int32
	var ac, kF, fU, fV, kG, kH, kI, fW, fX, fY, fZ, f0, f1, f2, f3, aK int32
	var f4, f5, kJ, kK, kL, f6, f7, bA, f8, f9, ga, gb, gc, gd, bB, bC int32
	var ge, ad, ae, af, ck, cl, cm, cn, aL, aM, aN, aO, gf, ag, co, g int32
	var h, i, j, gg, ah, ai, aj, ak, bD, al, am, y, z, A, B, bg int32
	var bh, bi, bj, aP, an, aQ, aR, aS, aT, aU, aV, aW, aX, gh, gi, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, gj, gk, ao, ap, aq, ar, as, at, au int32
	var gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, cp, cq, gz int32
	var gA, kM, kN, kO, cr, cs, gB, gC, gD, gE, c, d, kP, gF, kQ, kR int32
	var ct, gG, bM, kS, gH, gI, kT, kU, kV, kW, kX, kY, gJ, cu int32
	var kZ, k0 int64
	_, _, _, _, _, _, _, _ = gT, iT, jh, jC, jX, ki, kx, kF
	gK = m.G0
	b = gK - 256
	m.G0 = b
	gL = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[0])))
	if cv == 0 {
		goto aB
	}
	if cv != l0 {
		goto aC
	}
	cu = 0
D:
	m.G0 = b + 256
	return cu
aB:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cw {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cw + 1
aD:
	cx = m.G1
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[0]))) = l0
	bk = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[1]))) = bk
	bN = 0
	if bk != 0 {
		goto aE
	}
	c = bN
	d = 1
a:
	kP = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[0])))
	if gF == 0 {
		goto aF
	}
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[1])))
	if c^1|base.B2i32(kR == 0) != 0 {
		bM = gF
		goto aG
	}
	ct = m.G1
	Fn6236(m, ct+61914, d, ct+2521)
	a = m.M
	gG = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[0])))
	if gG == 0 {
		goto d
	}
	bM = gG
aG:
	kS = m.G1
	*(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[0]))) = 0
	gH = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gH {
		goto d
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gI
	if gI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
d:
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[0])))
	if kY != 0 {
		goto aH
	}
	gJ = -1
aI:
	cu = gJ
	goto D
aC:
	gM = m.G1
	gN = m.G6
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	m.Env.PyErr_SetString(m, gO, gM+121978)
	a = m.M
	cu = -1
	goto D
aE:
	cy = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cy {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cy + 1
aJ:
	cz = m.G1
	cA = m.Env.PyImport_AddModuleRef(m, cz+24715)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[2]))) = cA
	if cA == 0 {
		c = bN
		d = 1
		goto a
	}
	cB = m.G1
	cC = m.Env.PyImport_AddModuleRef(m, cB+78811)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[3]))) = cC
	if cC == 0 {
		c = bN
		d = 1
		goto a
	}
	cD = 0
	bO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[0])))
	gQ = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[2])))
	gR = m.Env.PyObject_SetAttrString(m, gP, bO+104650, gQ)
	a = m.M
	if !(cD <= gR) {
		c = cD
		d = 1
		goto a
	}
	gS = m.G7
	bP = *(*int32)(unsafe.Add(a, uint32(gS)))
	if bP&-65536 == 51314688 {
		goto aK
	}
	cE = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bP) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bP)>>(uint(cE)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bQ + 61919
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bQ + 61061
	cF = b + 48
	gT = m.Env.PyOS_snprintf(m, cF, int32(200), bQ+91543, b+cE)
	a = m.M
	cG = 1
	bR = 0
	gU = m.Env.PyErr_WarnEx(m, bR, cF, cG)
	a = m.M
	if gU < bR {
		c = bR
		d = cG
		goto a
	}
aK:
	cH = 0
	gV = m.G1
	cI = m.Env.PyTuple_New(m, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[4]))) = cI
	if cI == 0 {
		c = cH
		d = 1
		goto a
	}
	cJ = 0
	cK = m.G1
	cL = m.Env.PyBytes_FromStringAndSize(m, cK+123923, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[5]))) = cL
	if cL == 0 {
		c = cJ
		d = 1
		goto a
	}
	cM = 0
	cN = m.G1
	cO = m.Env.PyUnicode_FromStringAndSize(m, cN+123923, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[6]))) = cO
	if cO == 0 {
		c = cM
		d = 1
		goto a
	}
	bS = 0
	n = m.Env.PyBytes_FromStringAndSize(m, bS, int32(1041))
	a = m.M
	if n == bS {
		c = bS
		d = 1
		goto a
	}
	aY = n + 16
	cP = 0
	cQ = cP
	bT = cP
aL:
	gW = m.G1
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(gW+377280+bT))))
	av = cQ
	bl = gX | 65280
	N = bT + 1
aM:
	if bl&1 == 0 {
		goto aN
	}
	gY = m.G1
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(gY+377280+N))))
	*(*uint8)(unsafe.Add(a, uint32(aY+av))) = uint8(gZ)
	cR = 1
	bn = av + cR
	bo = N + cR
aO:
	if 1041 <= uint32(bn) {
		goto aP
	}
	if bl&512 == 0 {
		cQ = bn
		bT = bo
		goto aL
	}
	av = bn
	bl = int32(uint32(bl) >> 1)
	N = bo
	goto aM
aP:
	if bo != 709 {
		goto aQ
	}
	bY = 0
	bp = bY
	bZ = bY
	b0 = bY
aR:
	g3 = m.G1
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(g3+376992+bp))))
	cV = g4 & 127
	cW = 0
	bq = m.Env.PyUnicode_DecodeUTF8(m, aY+bZ, cV, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bq
	if bq == cW {
		br = bq
		goto E
	}
	if uint32(b0) < 13 {
		br = bq
		goto E
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	br = g5
E:
	if br != 0 {
		goto aS
	}
	cX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cX {
		goto F
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cY
	if cY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	c = 0
	d = 1
	goto a
aN:
	cS = N + 2
	g0 = m.G1
	cT = g0 + 377280 + N
	cU = int32(*(*int8)(unsafe.Add(a, uint32(cT))))
	bU = cU & 255
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(cT+1))))
	if cU <= -1 {
		goto aT
	}
	bV = cS
	bm = aZ
	bW = bU
G:
	bX = bm + 3
	if bX == 0 {
		goto aU
	}
	base.MemoryCopy(m, aY+av, aY+(av-(bW+bm))+-3, bX)
aU:
	bn = bX + av
	bo = bV
	goto aO
aT:
	if !(base.I32_extend8_s(aZ) < 0) {
		bV = cS
		bm = aZ & 31
		bW = aZ<<2&384 + bU
		goto G
	}
	g1 = m.G1
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(g1+377280+N+2))))
	bV = N + 3
	bm = g2
	bW = aZ<<7&16256 + bU
	goto G
H:
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = gD
	d = gE
	goto a
aQ:
	kM = m.G1
	kN = m.G6
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	m.Env.PyErr_SetString(m, kO, kM+89834)
	a = m.M
	cr = 0
	cs = 1
	gB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gB {
		c = cr
		d = cs
		goto a
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gC
	if gC != 0 {
		c = cr
		d = cs
		goto a
	}
	gD = cr
	gE = cs
	goto H
aV:
	g7 = m.G1
	a0 = aY + cZ
	c1 = m.Env.PyBytes_FromStringAndSize(m, a0, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[7]))) = c1
	if c1 == 0 {
		goto k
	}
	g8 = m.G1
	c2 = m.Env.PyBytes_FromStringAndSize(m, a0+5, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[8]))) = c2
	if c2 == 0 {
		goto k
	}
	g9 = m.G1
	c3 = m.Env.PyBytes_FromStringAndSize(m, a0+15, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[9]))) = c3
	if c3 == 0 {
		goto k
	}
	ha = m.G1
	c4 = m.Env.PyBytes_FromStringAndSize(m, a0+31, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[10]))) = c4
	if c4 == 0 {
		goto k
	}
	hb = m.G1
	c5 = m.Env.PyBytes_FromStringAndSize(m, a0+44, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[11]))) = c5
	if c5 == 0 {
		goto k
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c6 {
		goto I
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c7
	if c7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	b1 = 112
aW:
	b2 = 0
	b3 = 1
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc+944772+b1)))
	he = m.Env.PyObject_Hash(m, hd)
	a = m.M
	if he == -1 {
		c = b2
		d = b3
		goto a
	}
	c8 = b1 + 4
	if c8 != 420 {
		b1 = c8
		goto aW
	}
	hf = m.G1
	c9 = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[12]))) = c9
	if c9 == 0 {
		c = b2
		d = b3
		goto a
	}
	hg = m.G1
	da = m.Env.PyLong_FromLong(m, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[13]))) = da
	if da == 0 {
		c = b2
		d = b3
		goto a
	}
	hh = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = hh
	db = 1
	a1 = m.Env.PyTuple_Pack(m, db, b)
	a = m.M
	if a1 == 0 {
		goto aX
	}
	dc = m.G1
	dd = Fn6224(m, 0, dc+758000, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[14]))) = dd
	de = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < de {
		dg = dd
		goto aY
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = df
	if df != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aZ:
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[14])))
	dg = hj
aY:
	if dg != 0 {
		goto J
	}
aX:
	hk = m.Env.PyErr_Occurred(m)
	a = m.M
	if hk == 0 {
		goto J
	}
	c = 1
	d = db
	goto a
aS:
	g6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(g6+944772+bp+112))) = br
	cZ = bZ + cV
	c0 = b0 + 1
	if c0 != 72 {
		bp = bp + 4
		bZ = cZ
		b0 = c0
		goto aR
	}
	goto aV
k:
	cp = 0
	cq = 1
	gz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gz {
		c = cp
		d = cq
		goto a
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gA
	if gA == 0 {
		gD = cp
		gE = cq
		goto H
	}
	c = cp
	d = cq
	goto a
J:
	hl = m.Env.PyErr_Occurred(m)
	a = m.M
	if hl != 0 {
		goto e
	}
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[15])))
	if hn == 0 {
		goto a0
	}
	b4 = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[0])))
	hp = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[16])))
	hq = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[17])))
	hr = m.Env.PyObject_SetAttr(m, ho, hp, hq)
	a = m.M
	if hr < 0 {
		goto e
	}
a0:
	b5 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if b5 == 0 {
		goto e
	}
	hs = m.G1
	ht = m.Env.PyDict_GetItemString(m, b5, hs+61919)
	a = m.M
	if ht != 0 {
		goto a1
	}
	dh = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[0])))
	hv = m.Env.PyDict_SetItemString(m, b5, dh+61919, hu)
	a = m.M
	if hv < 0 {
		goto e
	}
a1:
	C = m.G1
	b6 = m.G9
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[18]))) = b6
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[19]))) = b6
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[20]))) = b6
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[21]))) = C + 945164
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[22]))) = C + 945116
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[23]))) = C + 945108
	hw = Fn6225(m)
	a = m.M
	if hw < 0 {
		goto e
	}
	hx = Fn6226(m)
	a = m.M
	if hx < 0 {
		goto e
	}
	l = 1
	hy = Fn6227(m)
	a = m.M
	if 0 <= hy {
		goto a2
	}
	c = l
	d = 1
	goto a
e:
	gy = 1
	c = gy
	d = gy
	goto a
a2:
	hz = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[24])))
	di = 0
	aw = Fn6228(m, hA, di, di)
	a = m.M
	if aw == 0 {
		c = l
		d = 3
		goto a
	}
	dj = 0
	dk = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[1])))
	hC = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[24])))
	hD = m.Env.PyDict_SetItem(m, hB, hC, aw)
	a = m.M
	if dj <= hD {
		goto a3
	}
	bh = aw
	bi = 3
	bj = dj
m:
	aP = 0
	an = bh
	aQ = bi
	aR = aP
	aS = bj
	aT = aP
	aU = aP
	aV = aP
	aW = aP
	aX = aP
n:
	gh = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gh {
		goto K
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gi
	if gi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
K:
	if aU == 0 {
		ao = aQ
		ap = aR
		aq = aS
		ar = aT
		as = aV
		at = aW
		au = aX
		goto q
	}
	bE = aQ
	bF = aR
	bG = aS
	bH = aT
	bI = aU
	bJ = aV
	bK = aW
	bL = aX
a4:
	gj = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gj {
		ao = bE
		ap = bF
		aq = bG
		ar = bH
		as = bJ
		at = bK
		au = bL
		goto q
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gk
	if gk != 0 {
		ao = bE
		ap = bF
		aq = bG
		ar = bH
		as = bJ
		at = bK
		au = bL
		goto q
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	ao = bE
	ap = bF
	aq = bG
	ar = bH
	as = bJ
	at = bK
	au = bL
q:
	if as == 0 {
		goto r
	}
	gl = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gl {
		goto r
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gm
	if gm != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
r:
	if at == 0 {
		goto s
	}
	gn = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gn {
		goto s
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gp
	if gp != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
s:
	if ar == 0 {
		goto t
	}
	gq = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gq {
		goto t
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gr
	if gr != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
t:
	if au == 0 {
		goto u
	}
	gs = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gs {
		goto u
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gt
	if gt != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
u:
	if ap == 0 {
		goto v
	}
	gu = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gu {
		goto v
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gv
	if gv != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
v:
	if aq == 0 {
		c = l
		d = ao
		goto a
	}
	gw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gw {
		c = l
		d = ao
		goto a
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gx
	if gx != 0 {
		c = l
		d = ao
		goto a
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	c = l
	d = ao
	goto a
a3:
	dl = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dl {
		goto L
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dm
	if dm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
L:
	bs = 0
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[25])))
	ax = Fn6228(m, hF, bs, bs)
	a = m.M
	if ax == 0 {
		c = l
		d = 4
		goto a
	}
	dn = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[1])))
	hH = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[25])))
	hI = m.Env.PyDict_SetItem(m, hG, hH, ax)
	a = m.M
	if !(0 <= hI) {
		bh = ax
		bi = 4
		bj = bs
		goto m
	}
	do = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < do {
		goto M
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dp
	if dp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
M:
	b7 = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[28])))
	s = Fn6228(m, hL, b+48, 2)
	a = m.M
	if s == 0 {
		c = l
		d = 5
		goto a
	}
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[27])))
	bt = 5
	ds = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[26])))
	ay = Fn6229(m, s, ds)
	a = m.M
	if ay == 0 {
		bh = s
		bi = bt
		bj = bs
		goto m
	}
	dt = 0
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[1])))
	hO = m.Env.PyDict_SetItem(m, hN, ds, ay)
	a = m.M
	if hO < dt {
		y = s
		z = bt
		A = dt
		B = ay
		goto c
	}
	du = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < du {
		goto N
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dv
	if dv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
N:
	az = Fn6229(m, s, dr)
	a = m.M
	if az == 0 {
		al = s
		am = bt
		goto f
	}
	dw = 0
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[1])))
	hR = m.Env.PyDict_SetItem(m, hQ, dr, az)
	a = m.M
	if hR < dw {
		y = s
		z = bt
		A = dw
		B = az
		goto c
	}
	dx = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dx {
		goto O
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dy
	if dy != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
O:
	dz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dz {
		goto P
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dA
	if dA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	b8 = m.G1
	kZ = *(*int64)(unsafe.Add(a, uint32(b8)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b8)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k0
	hS = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[31])))
	f = Fn6228(m, hS, b+48, 4)
	a = m.M
	if f != 0 {
		goto a5
	}
	c = l
	d = 6
	goto a
c:
	bg = 0
	an = y
	aQ = z
	aR = bg
	aS = A
	aT = bg
	aU = B
	aV = bg
	aW = bg
	aX = bg
	goto n
f:
	bh = al
	bi = am
	bj = 0
	goto m
a5:
	bu = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[32])))
	dC = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[30])))
	dD = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[33])))
	H = 6
	dE = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[29])))
	aA = Fn6229(m, f, dE)
	a = m.M
	if aA == 0 {
		al = f
		am = H
		goto f
	}
	dF = 0
	hT = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[1])))
	hV = m.Env.PyDict_SetItem(m, hU, dE, aA)
	a = m.M
	if hV < dF {
		y = f
		z = H
		A = dF
		B = aA
		goto c
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dG {
		goto Q
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dH
	if dH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
Q:
	aB = Fn6229(m, f, dD)
	a = m.M
	if aB == 0 {
		al = f
		am = H
		goto f
	}
	dI = 0
	hW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[1])))
	hY = m.Env.PyDict_SetItem(m, hX, dD, aB)
	a = m.M
	if hY < dI {
		y = f
		z = H
		A = dI
		B = aB
		goto c
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dJ {
		goto R
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dK
	if dK != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
R:
	aC = Fn6229(m, f, dC)
	a = m.M
	if aC == 0 {
		al = f
		am = H
		goto f
	}
	dL = 0
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[1])))
	h1 = m.Env.PyDict_SetItem(m, h0, dC, aC)
	a = m.M
	if h1 < dL {
		y = f
		z = H
		A = dL
		B = aC
		goto c
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dM {
		goto S
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dN
	if dN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
S:
	aD = Fn6229(m, f, dB)
	a = m.M
	if aD == 0 {
		al = f
		am = H
		goto f
	}
	dO = 0
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[1])))
	h4 = m.Env.PyDict_SetItem(m, h3, dB, aD)
	a = m.M
	if h4 < dO {
		y = f
		z = H
		A = dO
		B = aD
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dP {
		goto T
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dQ
	if dQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
T:
	dR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dR {
		goto U
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dS
	if dS != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	b9 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[36])))
	t = Fn6228(m, h7, b+48, 2)
	a = m.M
	if t == 0 {
		c = l
		d = 7
		goto a
	}
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[35])))
	bv = 7
	dV = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[34])))
	aE = Fn6229(m, t, dV)
	a = m.M
	if aE == 0 {
		al = t
		am = bv
		goto f
	}
	dW = 0
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[1])))
	ia = m.Env.PyDict_SetItem(m, h9, dV, aE)
	a = m.M
	if ia < dW {
		y = t
		z = bv
		A = dW
		B = aE
		goto c
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dX {
		goto V
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dY
	if dY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
V:
	aF = Fn6229(m, t, dU)
	a = m.M
	if aF == 0 {
		al = t
		am = bv
		goto f
	}
	dZ = 0
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[1])))
	id = m.Env.PyDict_SetItem(m, ic, dU, aF)
	a = m.M
	if id < dZ {
		y = t
		z = bv
		A = dZ
		B = aF
		goto c
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d0 {
		goto W
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d1
	if d1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
W:
	d2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d2 {
		goto X
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d3
	if d3 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[24])))
	I = Fn6230(m, ig)
	a = m.M
	if I == 0 {
		c = l
		d = 9
		goto a
	}
	ih = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[37])))
	ii = *(*int32)(unsafe.Add(a, uint32(I)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(ii)+72))
	if d5 == 0 {
		goto a6
	}
	ij = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, I, d4)
	a = m.M
	O = ij
a7:
	if O != 0 {
		goto a8
	}
	bh = I
	bi = 9
	bj = 0
	goto m
a6:
	ik = m.Env.PyObject_GetAttr(m, I, d4)
	a = m.M
	O = ik
	goto a7
a8:
	d6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d6 {
		goto Y
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d7
	if d7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Y:
	bw = 0
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[38])))
	in = m.Env.PyObject_RichCompare(m, O, im, int32(5))
	a = m.M
	d8 = Fn6231(m, in)
	a = m.M
	if bw <= d8 {
		goto a9
	}
	ah = 9
	ai = O
	aj = bw
	ak = 0
i:
	bD = 0
	bE = ah
	bF = bD
	bG = bD
	bH = bD
	bI = ai
	bJ = aj
	bK = ak
	bL = bD
	goto a4
a9:
	d9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d9 {
		goto Z
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ea
	if ea != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Z:
	if d8 == 0 {
		goto ba
	}
	eb = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[36])))
	P = Fn6228(m, ip, b+48, 1)
	a = m.M
	if P != 0 {
		goto bb
	}
	c = 1
	d = 10
	goto a
l:
	eq = 14
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[35])))
	a2 = Fn6230(m, iB)
	a = m.M
	if a2 == 0 {
		c = l
		d = eq
		goto a
	}
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = er
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iD
	aI = Fn6232(m, a2, b+52, -2147483647, er)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < es {
		goto aa
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = et
	if et != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aa:
	if aI == 0 {
		c = l
		d = eq
		goto a
	}
	bx = 0
	eu = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[1])))
	iF = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[40])))
	iG = m.Env.PyDict_SetItem(m, iE, iF, aI)
	a = m.M
	if bx <= iG {
		goto bc
	}
	ah = 14
	ai = aI
	aj = 0
	ak = bx
	goto i
ab:
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
	goto l
ba:
	ei = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[41])))
	Q = Fn6228(m, iv, b+48, 1)
	a = m.M
	if Q != 0 {
		goto bd
	}
	c = 1
	d = 12
	goto a
bb:
	iq = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[39])))
	aG = Fn6229(m, P, ec)
	a = m.M
	if aG == 0 {
		ah = 10
		ai = P
		aj = bw
		ak = 0
		goto i
	}
	ed = 0
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[1])))
	it = m.Env.PyDict_SetItem(m, is, ec, aG)
	a = m.M
	if !(ed <= it) {
		y = aG
		z = 10
		A = ed
		B = P
		goto c
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ee {
		goto ac
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ef
	if ef != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ac:
	eg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eg {
		goto l
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eh
	if eh == 0 {
		ep = P
		goto ab
	}
	goto l
bd:
	iw = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[39])))
	aH = Fn6229(m, Q, ej)
	a = m.M
	if aH == 0 {
		ah = 12
		ai = Q
		aj = bw
		ak = 0
		goto i
	}
	ek = 0
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[1])))
	iz = m.Env.PyDict_SetItem(m, iy, ej, aH)
	a = m.M
	if !(ek <= iz) {
		y = aH
		z = 12
		A = ek
		B = Q
		goto c
	}
	el = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < el {
		goto ad
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = em
	if em != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ad:
	en = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < en {
		goto l
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eo
	if eo != 0 {
		goto l
	}
	ep = Q
	goto ab
bc:
	ev = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ev {
		goto ae
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ew
	if ew != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ae:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		c = l
		d = 17
		goto a
	}
	ex = 17
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[26])))
	u = Fn6230(m, iI)
	a = m.M
	if u == 0 {
		ah = ex
		ai = q
		aj = 0
		ak = bx
		goto i
	}
	by = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[4])))
	ey = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[42])))
	iK = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[43])))
	iL = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[44])))
	e = Fn6233(m, u, iJ, ey, ey, q, iK, iL)
	a = m.M
	if e == 0 {
		ah = ex
		ai = q
		aj = u
		ak = bx
		goto i
	}
	bz = 23
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		ag = bz
		goto g
	}
	ca = 0
	ez = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[45])))
	iN = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[39])))
	iO = m.Env.PyDict_SetItem(m, D, iM, iN)
	a = m.M
	if iO < ca {
		cl = bz
		cm = ca
		cn = D
		goto w
	}
	a3 = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[46])))
	iQ = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[43])))
	iR = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[1])))
	iS = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[47])))
	E = Fn6234(m, a3+757904, iP, iQ, iR, iS)
	a = m.M
	if E == 0 {
		cl = bz
		cm = ca
		cn = D
		goto w
	}
	iT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+76)) = D
	a4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a4 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a4 + 1
	if a4 == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a4
	if a4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
x:
	iU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iV = m.G9
	iW = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[48])))
	if iU != iV {
		goto be
	}
	iX = m.Env.PyDict_SetItem(m, e, eA, E)
	a = m.M
	eB = iX
bf:
	eC = 0
	if eB < eC {
		ad = bz
		ae = eC
		af = E
		goto h
	}
	eD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eD {
		goto af
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eE
	if eE != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
af:
	cb = 0
	F = 26
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[27])))
	r = Fn6230(m, i0)
	a = m.M
	if r == cb {
		bB = F
		bC = cb
		goto o
	}
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		gb = F
		gc = cb
		gd = r
		goto ag
	}
	eF = 0
	eG = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[49])))
	i2 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[50])))
	i3 = m.Env.PyDict_SetItem(m, k, i1, i2)
	a = m.M
	if i3 < eF {
		g = F
		h = k
		i = eF
		j = r
		goto b
	}
	eH = 0
	eI = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[51])))
	i5 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[52])))
	i6 = m.Env.PyDict_SetItem(m, k, i4, i5)
	a = m.M
	if i6 < eH {
		g = F
		h = k
		i = eH
		j = r
		goto b
	}
	eJ = 0
	eK = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[53])))
	i8 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[54])))
	i9 = m.Env.PyDict_SetItem(m, k, i7, i8)
	a = m.M
	if i9 < eJ {
		g = F
		h = k
		i = eJ
		j = r
		goto b
	}
	cc = 0
	eL = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[45])))
	jb = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[55])))
	jc = m.Env.PyDict_SetItem(m, k, ja, jb)
	a = m.M
	if jc < cc {
		g = F
		h = k
		i = cc
		j = r
		goto b
	}
	a5 = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[56])))
	je = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[43])))
	jf = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[1])))
	jg = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[57])))
	R = Fn6234(m, a5+757920, jd, je, jf, jg)
	a = m.M
	if R == 0 {
		g = F
		h = k
		i = cc
		j = r
		goto b
	}
	jh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+76)) = k
	a6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a6 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a6 + 1
	if a6 == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	S = Fn6232(m, r, b+52, -2147483647, eM)
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eN {
		goto ah
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eO
	if eO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ah:
	eP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eP {
		goto ai
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eQ
	if eQ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ai:
	if S == 0 {
		ag = F
		goto g
	}
	ji = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jj = m.G9
	jk = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[58])))
	if ji != jj {
		goto bg
	}
	jl = m.Env.PyDict_SetItem(m, e, eR, S)
	a = m.M
	eS = jl
bh:
	eT = 0
	if eS < eT {
		ad = F
		ae = eT
		af = S
		goto h
	}
	eU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eU {
		goto aj
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eV
	if eV != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aj:
	eW = 0
	J = 34
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[27])))
	v = Fn6230(m, jo)
	a = m.M
	if v != 0 {
		goto bi
	}
	eX = 0
	g = J
	h = eW
	i = eX
	j = eX
b:
	gg = 0
	an = e
	aQ = g
	aR = h
	aS = i
	aT = gg
	aU = q
	aV = u
	aW = gg
	aX = j
	goto n
g:
	co = 0
	g = ag
	h = co
	i = co
	j = co
	goto b
j:
	gf = 0
	an = e
	aQ = aL
	aR = aM
	aS = aN
	aT = gf
	aU = q
	aV = u
	aW = aO
	aX = gf
	goto n
w:
	aL = cl
	aM = 0
	aN = cm
	aO = cn
	goto j
be:
	iY = m.Env.PyObject_SetItem(m, e, eA, E)
	a = m.M
	eB = iY
	goto bf
h:
	ck = 0
	an = e
	aQ = ad
	aR = ck
	aS = ae
	aT = af
	aU = q
	aV = u
	aW = ck
	aX = ck
	goto n
o:
	ge = 0
	g = bB
	h = ge
	i = bC
	j = ge
	goto b
ag:
	g = gb
	h = 0
	i = gc
	j = gd
	goto b
bg:
	jm = m.Env.PyObject_SetItem(m, e, eR, S)
	a = m.M
	eS = jm
	goto bh
bi:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		f8 = J
		f9 = eW
		ga = v
		goto ak
	}
	eY = 0
	eZ = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[59])))
	jq = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[60])))
	jr = m.Env.PyDict_SetItem(m, o, jp, jq)
	a = m.M
	if jr < eY {
		aL = J
		aM = eY
		aN = v
		aO = o
		goto j
	}
	e0 = 0
	e1 = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[61])))
	jt = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[62])))
	ju = m.Env.PyDict_SetItem(m, o, js, jt)
	a = m.M
	if ju < e0 {
		aL = J
		aM = e0
		aN = v
		aO = o
		goto j
	}
	cd = 0
	e2 = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[45])))
	jw = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[63])))
	jx = m.Env.PyDict_SetItem(m, o, jv, jw)
	a = m.M
	if jx < cd {
		aL = J
		aM = cd
		aN = v
		aO = o
		goto j
	}
	a7 = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[64])))
	jz = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[43])))
	jA = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[1])))
	jB = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[65])))
	T = Fn6234(m, a7+757936, jy, jz, jA, jB)
	a = m.M
	if T == 0 {
		aL = J
		aM = cd
		aN = v
		aO = o
		goto j
	}
	jC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+76)) = o
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a8 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a8 + 1
	if a8 == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	if a8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	U = Fn6232(m, v, b+52, -2147483647, e3)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e4 {
		goto al
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e5
	if e5 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
al:
	e6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e6 {
		goto am
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e7
	if e7 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
am:
	if U == 0 {
		ag = J
		goto g
	}
	jD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jE = m.G9
	jF = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[66])))
	if jD != jE {
		goto bj
	}
	jG = m.Env.PyDict_SetItem(m, e, e8, U)
	a = m.M
	e9 = jG
bk:
	fa = 0
	if e9 < fa {
		ad = J
		ae = fa
		af = U
		goto h
	}
	fb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fb {
		goto an
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fc
	if fc != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
an:
	ce = 0
	K = 48
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[27])))
	w = Fn6230(m, jJ)
	a = m.M
	if w == ce {
		bB = K
		bC = ce
		goto o
	}
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		f8 = K
		f9 = w
		ga = ce
		goto ak
	}
	fd = 0
	fe = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[59])))
	jL = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[67])))
	jM = m.Env.PyDict_SetItem(m, p, jK, jL)
	a = m.M
	if jM < fd {
		g = K
		h = w
		i = fd
		j = p
		goto b
	}
	ff = 0
	fg = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[61])))
	jO = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[62])))
	jP = m.Env.PyDict_SetItem(m, p, jN, jO)
	a = m.M
	if jP < ff {
		g = K
		h = w
		i = ff
		j = p
		goto b
	}
	cf = 0
	fh = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[45])))
	jR = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[40])))
	jS = m.Env.PyDict_SetItem(m, p, jQ, jR)
	a = m.M
	if jS < cf {
		g = K
		h = w
		i = cf
		j = p
		goto b
	}
	a9 = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[68])))
	jU = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[43])))
	jV = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[1])))
	jW = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[69])))
	V = Fn6234(m, a9+757952, jT, jU, jV, jW)
	a = m.M
	if V == 0 {
		g = K
		h = w
		i = cf
		j = p
		goto b
	}
	jX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+76)) = p
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ba {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ba + 1
	if ba == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ba
	if ba != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fi
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	W = Fn6232(m, w, b+52, -2147483647, fi)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fj {
		goto ao
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fk
	if fk != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ao:
	fl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fl {
		goto ap
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fm
	if fm != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ap:
	if W == 0 {
		ag = K
		goto g
	}
	jY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jZ = m.G9
	j0 = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[70])))
	if jY != jZ {
		goto bl
	}
	j1 = m.Env.PyDict_SetItem(m, e, fn, W)
	a = m.M
	fo = j1
bm:
	fp = 0
	if fo < fp {
		ad = K
		ae = fp
		af = W
		goto h
	}
	fq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fq {
		goto aq
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fr
	if fr != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aq:
	cg = 0
	bb = 62
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[27])))
	X = Fn6230(m, j4)
	a = m.M
	if X == cg {
		bB = bb
		bC = cg
		goto o
	}
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		cl = bb
		cm = cg
		cn = X
		goto w
	}
	fs = 0
	ft = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[71])))
	j6 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[72])))
	j7 = m.Env.PyDict_SetItem(m, x, j5, j6)
	a = m.M
	if j7 < fs {
		bA = fs
		goto p
	}
	fu = 0
	fv = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[61])))
	j9 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[62])))
	ka = m.Env.PyDict_SetItem(m, x, j8, j9)
	a = m.M
	if ka < fu {
		bA = fu
		goto p
	}
	ch = 0
	fw = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[45])))
	kc = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[73])))
	kd = m.Env.PyDict_SetItem(m, x, kb, kc)
	a = m.M
	if kd < ch {
		bA = ch
		goto p
	}
	bc = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[74])))
	kf = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[43])))
	kg = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[1])))
	kh = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[75])))
	Y = Fn6234(m, bc+757968, ke, kf, kg, kh)
	a = m.M
	if Y == 0 {
		bA = ch
		goto p
	}
	ki = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+76)) = x
	bd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bd {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bd + 1
	if bd == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bd
	if bd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fx
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	Z = Fn6232(m, X, b+52, -2147483647, fx)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fy {
		goto ar
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fz
	if fz != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ar:
	fA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fA {
		goto as
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fB
	if fB != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
as:
	if Z == 0 {
		ag = bb
		goto g
	}
	kj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kk = m.G9
	kl = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[76])))
	if kj != kk {
		goto bn
	}
	km = m.Env.PyDict_SetItem(m, e, fC, Z)
	a = m.M
	fD = km
bo:
	fE = 0
	if fD < fE {
		ad = bb
		ae = fE
		af = Z
		goto h
	}
	fF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fF {
		goto at
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fG
	if fG != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
at:
	ci = 0
	aJ = 73
	ko = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[27])))
	L = Fn6230(m, kp)
	a = m.M
	if L == ci {
		bB = aJ
		bC = ci
		goto o
	}
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		gb = aJ
		gc = ci
		gd = L
		goto ag
	}
	cj = 0
	fH = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[45])))
	kr = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[77])))
	ks = m.Env.PyDict_SetItem(m, G, kq, kr)
	a = m.M
	if ks < cj {
		g = aJ
		h = G
		i = cj
		j = L
		goto b
	}
	be = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[78])))
	ku = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[43])))
	kv = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[1])))
	kw = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[79])))
	aa = Fn6234(m, be+757984, kt, ku, kv, kw)
	a = m.M
	if aa == 0 {
		g = aJ
		h = G
		i = cj
		j = L
		goto b
	}
	kx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+76)) = G
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bf + 1
	if bf == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bf
	if bf != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
C:
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fI
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	ab = Fn6232(m, L, b+52, -2147483647, fI)
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fJ {
		goto au
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fK
	if fK != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
au:
	fL = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fL {
		goto av
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fM
	if fM != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
av:
	if ab == 0 {
		ag = aJ
		goto g
	}
	ky = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kz = m.G9
	kA = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[80])))
	if ky != kz {
		goto bp
	}
	kB = m.Env.PyDict_SetItem(m, e, fN, ab)
	a = m.M
	fO = kB
bq:
	fP = 0
	if fO < fP {
		ad = aJ
		ae = fP
		af = ab
		goto h
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fQ {
		goto aw
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fR
	if fR != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aw:
	fS = 17
	fT = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[42])))
	kE = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[4])))
	ac = Fn6235(m, u, kD, kE, e, q)
	a = m.M
	if ac == 0 {
		ag = fS
		goto g
	}
	kF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	fU = 0
	fV = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[1])))
	kH = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[42])))
	kI = m.Env.PyDict_SetItem(m, kG, kH, ac)
	a = m.M
	if kI < fU {
		ad = fS
		ae = fU
		af = ac
		goto h
	}
	fW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fW {
		goto ax
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fX
	if fX != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ax:
	fY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fY {
		goto ay
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fZ
	if fZ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ay:
	f0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < f0 {
		goto az
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = f1
	if f1 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
az:
	f2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < f2 {
		goto aA
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = f3
	if f3 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aA:
	aK = m.Env.PyDict_New(m)
	a = m.M
	if aK == 0 {
		goto e
	}
	f4 = 0
	f5 = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[1])))
	kK = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[81])))
	kL = m.Env.PyDict_SetItem(m, kJ, kK, aK)
	a = m.M
	if f4 <= kL {
		goto br
	}
	ah = 1
	ai = aK
	aj = f4
	ak = 0
	goto i
ak:
	g = f8
	h = f9
	i = ga
	j = 0
	goto b
bj:
	jH = m.Env.PyObject_SetItem(m, e, e8, U)
	a = m.M
	e9 = jH
	goto bk
bl:
	j2 = m.Env.PyObject_SetItem(m, e, fn, W)
	a = m.M
	fo = j2
	goto bm
p:
	aL = bb
	aM = bA
	aN = x
	aO = X
	goto j
bn:
	kn = m.Env.PyObject_SetItem(m, e, fC, Z)
	a = m.M
	fD = kn
	goto bo
bp:
	kC = m.Env.PyObject_SetItem(m, e, fN, ab)
	a = m.M
	fO = kC
	goto bq
br:
	f6 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < f6 {
		goto d
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = f7
	if f7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto d
aF:
	kT = m.Env.PyErr_Occurred(m)
	a = m.M
	if kT != 0 {
		goto d
	}
	kU = m.G1
	kV = m.G3
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	m.Env.PyErr_SetString(m, kW, kU+61914)
	a = m.M
	goto d
aH:
	gJ = 0
	goto aI
}
func Fn6530(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, fH, b, c, fI, fJ, bP, fK, fL, fM, A, bQ, bR, fN, fO, T int32
	var bS, bT, bU, bV, bc, bW, fP, bd, fQ, U, bX, bY, fR, fS, fT, be int32
	var bZ, fU, fV, fW, fX, fY, fZ, f0, f1, b0, az, b1, f2, f3, s, f4 int32
	var f5, aA, aB, b2, b3, b4, b5, I, V, b6, b7, b8, bf, b9, ca, cb int32
	var cc, bg, cd, f6, bh, f7, W, ce, cf, f8, f9, ga, bi, t, gb, gc int32
	var aC, aD, cg, ch, ci, cj, J, X, ck, cl, cm, bj, cn, co, cp, cq int32
	var bk, cr, gd, bl, ge, Y, cs, ct, gf, gg, gh, bm, u, gi, gj, aE int32
	var aF, cu, cv, cw, cx, K, Z, cy, cz, cA, bn, cB, cC, cD, cE, bo int32
	var cF, gk, bp, gl, aa, cG, cH, gm, gn, gp, bq, v, gq, gr, aG, aH int32
	var cI, cJ, cK, cL, L, ab, cM, cN, cO, br, cP, cQ, cR, cS, w, cT int32
	var cU, gs, gt, gu, ac, gv, gw, gx, gy, aI, ad, cV, k, bs, cW, gz int32
	var gA, gB, cX, gC, gD, gE, ae, gF, gG, gH, gI, bt, af, x, cY, cZ int32
	var gJ, gK, gL, ag, c0, gM, gN, gO, gP, aJ, ah, aK, c1, gQ, gR, gS int32
	var c2, aL, c3, c4, c5, gT, c6, bu, gU, c7, gV, gW, l, c8, gX, c9 int32
	var gY, da, gZ, g0, h, db, dc, dd, g1, de, bv, g2, df, g3, g4, n int32
	var dg, g5, dh, g6, di, g7, g8, B, dj, dk, bw, dl, g9, ha, hb, ai int32
	var dm, dn, do, dp, dq, dr, ds, aj, dt, bx, hc, hd, ak, du, dv, dw int32
	var by, dx, dy, he, al, dz, dA, aM, dB, dC, aN, dD, dE, C, dF, dG int32
	var hf, hg, bz, dH, dI, hh, hi, hj, g, am, N, dJ, O, dK, an, aO int32
	var dL, hk, hl, o, dM, hm, hn, aP, bA, dN, dO, dP, dQ, ao, dR, bB int32
	var dS, dT, P, dU, dV, dW, ho, dX, dY, aQ, dZ, aR, d0, bC, hp, hq int32
	var ap, d1, d2, aq, hr, hs, ht, hu, d3, d4, bD, hv, hw, p, D, hx int32
	var hy, aS, aT, d5, d6, d7, d8, ar, d9, bE, ea, hz, hA, E, eb, F int32
	var ec, ed, ee, ef, eg, hB, hC, y, hD, hE, q, hF, hG, aU, bF, eh int32
	var ei, ej, ek, as, bG, el, em, at, en, eo, ep, eq, er, es, et, aV int32
	var eu, aW, hH, hI, au, ev, ew, ex, bH, ey, ez, hJ, av, z, eA, eB int32
	var eC, aX, eD, eE, eF, aY, eG, eH, eI, hK, eJ, hL, eK, hM, hN, hO int32
	var hP, hQ, hR, hS, hT, hU, hV, Q, aZ, eL, bI, bJ, bK, aw, r, eM int32
	var eN, eO, eP, hW, hX, hY, hZ, h0, bL, eQ, eR, h1, bM, h2, h3, h4 int32
	var h5, h6, eS, h7, h8, h9, ia, R, eT, eU, eV, eW, eX, eY, ib, ic int32
	var id, G, eZ, e0, ie, ig, i, e1, e2, e3, e4, ih, ii, ij, ik, e5 int32
	var e6, e7, e8, H, e9, fa, il, im, ax, fb, fc, fd, fe, ff, S, a0 int32
	var a1, in, io, a2, fg, fh, fi, fj, fk, fl, bN, e, fm, a3, ip, a4 int32
	var a5, fn, fo, fp, fq, fr, fs, d, a6, ft, fu, j, a7, fv, fw, ay int32
	var a8, fx, fy, a9, fz, fA, ba, fB, fC, bb, fD, fE, iq, fF, ir, fG int32
	var bO int64
	_ = io
	f = 0
	fH = m.G0
	b = fH - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fI {
	case 0:
		goto aL
	case 1:
		goto aM
	case 2:
		goto aN
	default:
		fG = f
	}
aO:
	m.G0 = b + 80
	return fG
f:
	ir = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fG = ir
	goto aO
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6332(m, l0)
	a = m.M
	goto f
d:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a8 == 0 {
		goto h
	}
	fx = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fx {
		goto h
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fy
	if fy != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
h:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a9 == 0 {
		goto i
	}
	fz = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fz {
		goto i
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fA
	if fA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
i:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ba == 0 {
		goto j
	}
	fB = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fB {
		goto j
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fC
	if fC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
j:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bb == 0 {
		goto k
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fD {
		goto k
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fE
	if fE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
k:
	iq = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if iq == 0 {
		goto g
	}
	fF = m.G1
	Fn6495(m)
	a = m.M
	Fn6319(m, fF+91902, ay, fF+2770)
	a = m.M
	goto g
c:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a7 == 0 {
		ay = j
		goto d
	}
	fv = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fv {
		ay = j
		goto d
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fw
	if fw != 0 {
		ay = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	ay = j
	goto d
a:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a6 == 0 {
		j = d
		goto c
	}
	ft = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ft {
		j = d
		goto c
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fu
	if fu != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	j = d
	goto c
b:
	fm = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	a3 = *(*int32)(unsafe.Add(a, uint32(fm)))
	ip = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(fm))) = ip
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a3 == 0 {
		goto l
	}
	fn = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fn {
		goto l
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fo
	if fo != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
l:
	if a5 == 0 {
		goto m
	}
	fp = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fp {
		goto m
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fq
	if fq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
m:
	if a4 == 0 {
		d = e
		goto a
	}
	fr = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fr {
		d = e
		goto a
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fs
	if fs != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	d = e
	goto a
n:
	ff = m.Env.PyThreadState_Get(m)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a1 == 0 {
		goto J
	}
	in = *(*int32)(unsafe.Add(a, uint32(a1)+20))
	if in == S {
		goto J
	}
	io = m.Env.PyException_SetTraceback(m, a1, S)
	a = m.M
J:
	a2 = *(*int32)(unsafe.Add(a, uint32(ff)+88))
	*(*int32)(unsafe.Add(a, uint32(ff)+88)) = a1
	if a2 == 0 {
		goto o
	}
	fg = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fg {
		goto o
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fh
	if fh != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
o:
	if a0 == 0 {
		goto p
	}
	fi = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fi {
		goto p
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fj
	if fj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
p:
	if S == 0 {
		goto q
	}
	fk = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fk {
		goto q
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fl
	if fl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
q:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	e = 439
	goto b
e:
	G = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	eZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eZ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = eZ + 1
aP:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e0
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	i = m.Env.PyObject_VectorcallMethod(m, ig, b, int32(-2147483647), e0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	e1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e1 {
		goto K
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e2
	if e2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
K:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e3
	e4 = 436
	if i == e3 {
		e = e4
		goto b
	}
	ih = m.G31
	if i == ih {
		goto L
	}
	ii = m.G30
	if i == ii {
		goto L
	}
	ij = m.G5
	if i != ij {
		goto aQ
	}
L:
	ik = m.G31
	e6 = base.B2i32(i == ik)
aR:
	e7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e7 {
		goto M
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e8
	if e8 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if e6 != 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	e9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e9 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = e9 + 1
aS:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fa
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	ax = m.Env.PyObject_VectorcallMethod(m, im, b, int32(-2147483647), fa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ax
	fb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fb {
		goto N
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fc
	if fc != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if ax != 0 {
		goto aT
	}
	e = 437
	goto b
aU:
	Fn6288(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	Fn6288(m, bJ)
	a = m.M
	Fn6288(m, bK)
	a = m.M
	ib = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ic = *(*int32)(unsafe.Add(a, uint32(b)+32))
	id = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn6477(m, l1, ib, ic, id)
	a = m.M
	goto e
O:
	eX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eX {
		e = D
		goto b
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eY
	if eY != 0 {
		e = D
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	e = D
	goto b
r:
	eT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eT {
		goto P
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eU
	if eU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
P:
	if R != 0 {
		goto aV
	}
	e = 433
	goto b
aW:
	h5 = m.G1
	h6 = m.Env.Py_EnterRecursiveCall(m, h5+19374)
	a = m.M
	if h6 != 0 {
		goto Q
	}
	eS = m.T0[eK].(func(*base.Module, int32, int32, int32) int32)(m, z, eJ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eS != 0 {
		R = eS
		goto r
	}
	h7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h7 != 0 {
		goto Q
	}
	h8 = m.G1
	h9 = m.G12
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	m.Env.PyErr_SetString(m, ia, h8+55649)
	a = m.M
Q:
	R = 0
	goto r
s:
	aZ = 0
	Fn6288(m, aZ)
	a = m.M
	Fn6288(m, aZ)
	a = m.M
	Fn6288(m, aZ)
	a = m.M
	eL = m.G1
	Fn6319(m, eL+91869, 434, eL+2770)
	a = m.M
	Fn6478(m, l1, b+72, b+64, b+40)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b))) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bK
	aw = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	if aw == aZ {
		goto t
	}
	r = Fn6356(m, Q, aw, 0)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eM {
		goto R
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eN
	if eN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
R:
	eO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eO {
		goto S
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eP
	if eP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
S:
	if r == 0 {
		goto t
	}
	hW = m.G31
	if r == hW {
		goto T
	}
	hX = m.G30
	if r == hX {
		goto T
	}
	hY = m.G5
	if r != hY {
		goto aX
	}
T:
	hZ = m.G31
	bL = base.B2i32(r == hZ)
aY:
	eQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eQ {
		goto U
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eR
	if eR != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	if bL < 0 {
		goto t
	}
	if bL != 0 {
		goto aU
	}
	h1 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn6349(m, h1, bI, bJ, bK)
	a = m.M
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bM
t:
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn6477(m, l1, h2, h3, h4)
	a = m.M
	e = 433
	goto b
aZ:
	hN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = hR
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = y
	hS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = hV
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto f
V:
	if av == 0 {
		goto u
	}
	eA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eA {
		goto u
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eB
	if eB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
u:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eC
	aX = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aX == eC {
		goto v
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eD {
		goto v
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eE
	if eE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
v:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eF
	aY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aY == eF {
		goto w
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eG {
		goto w
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eH
	if eH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
w:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eI
	if z == eI {
		goto e
	}
	hK = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[94])))
	hL = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(hL)+64))
	if eK != 0 {
		goto aW
	}
	hM = m.Env.PyObject_Call(m, z, eJ, int32(0))
	a = m.M
	R = hM
	goto r
W:
	if d4 != 0 {
		goto n
	}
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bD
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[95])))
	p = Fn6310(m, hw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	D = 433
	if p == bD {
		e = D
		goto b
	}
	hx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hy = m.G43
	if hx == hy {
		goto a0
	}
	ar = p
	d9 = b + 4
	bE = bD
	ea = -2147483648
a1:
	hz = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hz
	*(*int32)(unsafe.Add(a, uint32(b))) = bE
	hA = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[96])))
	if E == 0 {
		e = D
		goto b
	}
	eb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eb {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = eb + 1
a2:
	F = m.Env.PyObject_Vectorcall(m, ar, d9, ea, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	Fn6288(m, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ec = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ec {
		goto X
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ed
	if ed != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
X:
	ee = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ee {
		goto Y
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ef
	if ef != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
Y:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eg
	if F == eg {
		e = D
		goto b
	}
	hB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[97])))
	y = Fn6519(m, F, hC)
	a = m.M
	if y == 0 {
		e = D
		goto b
	}
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[98])))
	q = Fn6519(m, F, hE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	if q == 0 {
		goto O
	}
	hF = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hG = m.G43
	if hF == hG {
		goto a3
	}
	as = q
	bG = 0
	el = b + 4
	em = -2147483648
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bG
	at = Fn6312(m, as, el, em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	Fn6288(m, bG)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < en {
		goto Z
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eo
	if eo != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
Z:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ep
	if at == ep {
		goto O
	}
	eq = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eq {
		goto aa
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = er
	if er != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aa:
	es = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < es {
		goto ab
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = et
	if et != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	Fn6483(m, l1, b+36, b+32, b+28)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eu = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eu {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = eu + 1
a5:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[99])))
	au = m.Env.PyObject_VectorcallMethod(m, hI, b, int32(-2147483647), aW)
	a = m.M
	Fn6288(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	if au == aW {
		Q = y
		goto s
	}
	ev = Fn6494(m, l0, au, b+76)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ew {
		goto ac
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ex
	if ex != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if ev == 1 {
		goto aZ
	}
	if ev != 0 {
		Q = y
		goto s
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ey = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ey {
		goto ad
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ez
	if ez != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	av = hJ
	z = y
	goto V
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bz
	goto g
x:
	g = 0
	Fn6288(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	Fn6288(m, g)
	a = m.M
	Fn6288(m, g)
	a = m.M
	Fn6288(m, g)
	a = m.M
	Fn6288(m, g)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	if am == g {
		an = g
		aO = g
		goto y
	}
	N = *(*int32)(unsafe.Add(a, uint32(am)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	dJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dJ {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = dJ + 1
a7:
	O = *(*int32)(unsafe.Add(a, uint32(am)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	if O != 0 {
		goto a8
	}
	an = N
	aO = 0
y:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dL
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[100])))
	o = Fn6310(m, hl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	dM = 430
	if o == dL {
		e = dM
		goto b
	}
	hm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hn = m.G43
	if hm == hn {
		goto a9
	}
	ao = o
	dR = b + 4
	bB = 0
	dS = -2147483648
ba:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dT
	*(*int32)(unsafe.Add(a, uint32(b))) = bB
	P = Fn6312(m, ao, dR, dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Fn6288(m, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dU {
		goto ae
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dV
	if dV != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ae:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dW
	if P == dW {
		e = dM
		goto b
	}
	ho = Fn6355(m, an, P)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dX {
		goto af
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dY
	if dY != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
af:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aQ
	Fn6349(m, l1, an, am, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aQ
	if ho != 0 {
		goto bb
	}
	e = 429
	goto b
bc:
	hh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hj
	Fn6342(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto f
ag:
	if al == 0 {
		goto z
	}
	dz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dz {
		goto z
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dA
	if dA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
z:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aM == 0 {
		goto A
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dB {
		goto A
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dC
	if dC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
A:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aN == 0 {
		goto B
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dD {
		goto B
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dE
	if dE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
B:
	C = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	dF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dF {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = dF + 1
bd:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dG
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	bz = m.Env.PyObject_VectorcallMethod(m, hg, b, int32(-2147483647), dG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bz
	dH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dH {
		goto ah
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dI
	if dI != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	if bz != 0 {
		goto a6
	}
	d = 441
	goto a
ai:
	f4 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	f5 = m.G43
	if f4 == f5 {
		goto be
	}
	I = 0
	V = s
	b6 = b + 4
	b7 = -2147483648
bf:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	bf = Fn6312(m, V, b6, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bf
	if I == b8 {
		goto C
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b9 {
		goto C
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ca
	if ca != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	cb = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cb {
		goto aj
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cc
	if cc != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if bf != 0 {
		goto bg
	}
	d = 388
	goto a
aN:
	fW = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fX = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bO
	fY = *(*int32)(unsafe.Add(a, uint32(c)+64))
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bO
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fX
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fW
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fZ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f0
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	az = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = az
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b1
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f3
	if l2 != 0 {
		av = b1
		z = b0
		goto V
	}
	Q = b0
	goto s
aM:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	fU = *(*int32)(unsafe.Add(a, uint32(c)+60))
	fV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fV
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fU
	if l2 != 0 {
		al = bZ
		goto ag
	}
	goto x
aL:
	fJ = m.G5
	if l2 == fJ {
		goto bh
	}
	bP = 365
	if l2 == 0 {
		d = bP
		goto a
	}
	fK = m.G1
	fL = m.G10
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	m.Env.PyErr_SetString(m, fM, fK+78268)
	a = m.M
	d = bP
	goto a
bh:
	A = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	bQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bQ {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bQ + 1
bi:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bR
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	T = m.Env.PyObject_VectorcallMethod(m, fO, b, int32(-2147483647), bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	bS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bS {
		goto ak
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bT
	if bT != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if T == 0 {
		d = 387
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bU {
		goto al
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bV
	if bV != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
al:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	bW = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[83])))
	bd = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[84])))
	fQ = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, fP, bd, fQ)
	a = m.M
	if U == bc {
		goto bj
	}
	bX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bX {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bX + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	s = U
	goto ai
bj:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY == 0 {
		goto am
	}
	fR = m.G11
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_GivenExceptionMatches(m, bY, fS)
	a = m.M
	if fT != 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	d = 388
	goto a
am:
	be = Fn6322(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = be
	if be != 0 {
		s = be
		goto ai
	}
	d = 388
	goto a
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
be:
	aA = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b2 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b2 + 1
bm:
	b3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b3 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b3 + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	b4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b4 {
		goto an
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b5
	if b5 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
an:
	I = aA
	V = aB
	b6 = b
	b7 = 1
	goto bf
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bf
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bg
	cd = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[83])))
	bh = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[85])))
	f7 = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, f6, bh, f7)
	a = m.M
	if W == bg {
		goto bo
	}
	ce = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ce {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ce + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	t = W
bq:
	gb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gc = m.G43
	if gb == gc {
		goto br
	}
	J = 0
	X = t
	ck = b + 4
	cl = -2147483648
bs:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	bj = Fn6312(m, X, ck, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	if J == cm {
		goto D
	}
	cn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cn {
		goto D
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = co
	if co != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cp = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cp {
		goto ao
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cq
	if cq != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if bj != 0 {
		goto bt
	}
	d = 389
	goto a
bo:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto ap
	}
	f8 = m.G11
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = m.Env.PyErr_GivenExceptionMatches(m, cf, f9)
	a = m.M
	if ga != 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	d = 389
	goto a
ap:
	bi = Fn6322(m, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	if bi != 0 {
		t = bi
		goto bq
	}
	d = 389
	goto a
bu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
br:
	aC = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cg {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cg + 1
bv:
	ch = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ch {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ch + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	ci = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ci {
		goto aq
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cj
	if cj != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aq:
	J = aC
	X = aD
	ck = b
	cl = 1
	goto bs
bt:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bj
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	cr = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[83])))
	bl = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[86])))
	ge = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, gd, bl, ge)
	a = m.M
	if Y == bk {
		goto bx
	}
	cs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cs {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cs + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	u = Y
bz:
	gi = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gj = m.G43
	if gi == gj {
		goto bA
	}
	K = 0
	Z = u
	cy = b + 4
	cz = -2147483648
bB:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	bn = Fn6312(m, Z, cy, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bn
	if K == cA {
		goto E
	}
	cB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cB {
		goto E
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cC
	if cC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	cD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cD {
		goto ar
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cE
	if cE != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if bn != 0 {
		goto bC
	}
	d = 390
	goto a
bx:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto as
	}
	gf = m.G11
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_GivenExceptionMatches(m, ct, gg)
	a = m.M
	if gh != 0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	d = 390
	goto a
as:
	bm = Fn6322(m, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bm
	if bm != 0 {
		u = bm
		goto bz
	}
	d = 390
	goto a
bD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
bA:
	aE = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cu {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cu + 1
bE:
	cv = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cv {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cv + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	cw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cw {
		goto at
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cx
	if cx != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
at:
	K = aE
	Z = aF
	cy = b
	cz = 1
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bn
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bo
	cF = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[83])))
	bp = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[86])))
	gl = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, gk, bp, gl)
	a = m.M
	if aa == bo {
		goto bG
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cG {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cG + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	v = aa
bI:
	gq = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gr = m.G43
	if gq == gr {
		goto bJ
	}
	L = 0
	ab = v
	cM = b + 4
	cN = -2147483648
bK:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	br = Fn6312(m, ab, cM, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	if L == cO {
		goto F
	}
	cP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cP {
		goto F
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cQ
	if cQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cR {
		goto au
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cS
	if cS != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if br != 0 {
		goto bL
	}
	d = 391
	goto a
bG:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto av
	}
	gm = m.G11
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_GivenExceptionMatches(m, cH, gn)
	a = m.M
	if gp != 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	d = 391
	goto a
av:
	bq = Fn6322(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	if bq != 0 {
		v = bq
		goto bI
	}
	d = 391
	goto a
bM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto av
bJ:
	aG = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cI {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cI + 1
bN:
	cJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cJ {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cJ + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	cK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cK {
		goto aw
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cL
	if cL != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aw:
	L = aG
	ab = aH
	cM = b
	cN = 1
	goto bK
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = br
	w = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	if w == 0 {
		j = 393
		goto c
	}
	cT = 393
	cU = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[87])))
	gt = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[88])))
	gu = m.Env.PyDict_SetItem(m, w, gs, gt)
	a = m.M
	if gu < 0 {
		d = cT
		goto a
	}
	ac = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[89])))
	gw = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[90])))
	gx = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[83])))
	gy = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[91])))
	aI = Fn6313(m, ac+764048, 8, gv, c, gw, gx, gy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	if aI == 0 {
		d = cT
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+76)) = w
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ad {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ad + 1
	if ad == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ad
	if ad != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aI
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cV
	k = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	bs = 409
	if k == cV {
		d = bs
		goto a
	}
	cW = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[101])))
	gA = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[102])))
	gB = m.Env.PyDict_SetItem(m, k, gz, gA)
	a = m.M
	if gB < 0 {
		d = bs
		goto a
	}
	cX = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[87])))
	gD = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[88])))
	gE = m.Env.PyDict_SetItem(m, k, gC, gD)
	a = m.M
	if gE < 0 {
		d = bs
		goto a
	}
	ae = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[103])))
	gG = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[90])))
	gH = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[83])))
	gI = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[104])))
	bt = Fn6313(m, ae+764064, 0, gF, c, gG, gH, gI)
	a = m.M
	if bt == 0 {
		j = 409
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bt)+76)) = k
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = af + 1
	if af == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	if af != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	x = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	if x == 0 {
		j = 417
		goto c
	}
	cY = 417
	cZ = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[87])))
	gK = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[88])))
	gL = m.Env.PyDict_SetItem(m, x, gJ, gK)
	a = m.M
	if gL < 0 {
		d = cY
		goto a
	}
	ag = m.G1
	c0 = 0
	gM = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[105])))
	gN = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[90])))
	gO = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[83])))
	gP = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[106])))
	aJ = Fn6313(m, ag+764080, c0, gM, c, gN, gO, gP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	if aJ == c0 {
		d = cY
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+76)) = x
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ah {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ah + 1
	if ah == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ah
	if ah != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	c1 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < c1 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = c1 + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gQ
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[107])))
	c2 = 0
	aL = m.Env.PyObject_VectorcallMethod(m, gS, b, int32(-2147483646), c2)
	a = m.M
	Fn6288(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c2
	if aL == 0 {
		ay = 424
		goto d
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < c3 {
		goto ax
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = c4
	if c4 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ax:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c5
	gT = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[108])))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gU = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(gU)+72))
	if c7 == c5 {
		goto bQ
	}
	gV = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, bu, c6)
	a = m.M
	l = gV
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	c8 = 425
	if l == 0 {
		d = c8
		goto a
	}
	gX = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[109])))
	gY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	da = *(*int32)(unsafe.Add(a, uint32(gY)+72))
	if da == 0 {
		goto bS
	}
	gZ = m.T0[da].(func(*base.Module, int32, int32) int32)(m, l, c9)
	a = m.M
	h = gZ
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	if h == 0 {
		d = c8
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < db {
		goto ay
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dc
	if dc != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	dd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dd {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dd + 1
bU:
	g1 = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[108])))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+40))
	g2 = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	df = *(*int32)(unsafe.Add(a, uint32(g2)+72))
	if df == 0 {
		goto bV
	}
	g3 = m.T0[df].(func(*base.Module, int32, int32) int32)(m, bv, de)
	a = m.M
	n = g3
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	dg = 426
	if n == 0 {
		d = dg
		goto a
	}
	g5 = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[110])))
	g6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	di = *(*int32)(unsafe.Add(a, uint32(g6)+72))
	if di == 0 {
		goto bX
	}
	g7 = m.T0[di].(func(*base.Module, int32, int32) int32)(m, n, dh)
	a = m.M
	B = g7
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	if B == 0 {
		d = dg
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dj {
		goto az
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dk
	if dk != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
az:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bw
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	dl = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	ai = m.Env.PyObject_VectorcallMethod(m, hb, b, int32(-2147483644), bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	Fn6288(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bw
	dm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dm {
		goto aA
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dn
	if dn != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	do = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < do {
		goto aB
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dp
	if dp != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aB:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dq
	if ai == dq {
		d = 425
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dr {
		goto aC
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ds
	if ds != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	Fn6483(m, l1, b+52, b+48, b+44)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	dt = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dt {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dt + 1
bZ:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[99])))
	ak = m.Env.PyObject_VectorcallMethod(m, hd, b, int32(-2147483647), bx)
	a = m.M
	Fn6288(m, aj)
	a = m.M
	if ak == bx {
		goto x
	}
	du = Fn6494(m, l0, ak, b+76)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dv {
		goto aD
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dw
	if dw != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aD:
	if du == 1 {
		goto bc
	}
	if du != 0 {
		goto x
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dx = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dx {
		goto aE
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = dy
	if dy != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	he = *(*int32)(unsafe.Add(a, uint32(b)+52))
	al = he
	goto ag
bQ:
	gW = m.Env.PyObject_GetAttr(m, bu, c6)
	a = m.M
	l = gW
	goto bR
bS:
	g0 = m.Env.PyObject_GetAttr(m, l, c9)
	a = m.M
	h = g0
	goto bT
bV:
	g4 = m.Env.PyObject_GetAttr(m, bv, de)
	a = m.M
	n = g4
	goto bW
bX:
	g8 = m.Env.PyObject_GetAttr(m, n, dh)
	a = m.M
	B = g8
	goto bY
a8:
	dK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dK {
		an = N
		aO = O
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = dK + 1
	an = N
	aO = O
	goto y
a9:
	aP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dN {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dN + 1
b0:
	dO = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dO {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = dO + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aP
	dP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dP {
		goto aF
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dQ
	if dQ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aF:
	ao = aP
	dR = b
	bB = bA
	dS = 1
	goto ba
bb:
	dZ = m.G1
	Fn6319(m, dZ+91869, 429, dZ+2770)
	a = m.M
	Fn6478(m, l1, b+56, b+60, b+68)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d0 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d0 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = d0 + 1
b2:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	hp = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[113])))
	ap = m.Env.PyObject_VectorcallMethod(m, hq, b, int32(-2147483647), bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	Fn6288(m, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bC
	if ap == 0 {
		e = 431
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d1 {
		goto aG
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = d2
	if d2 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hr = m.G31
	if aq == hr {
		goto aH
	}
	hs = m.G30
	if aq == hs {
		goto aH
	}
	ht = m.G5
	if aq != ht {
		goto b3
	}
aH:
	hu = m.G31
	d4 = base.B2i32(aq == hu)
	goto W
b3:
	d3 = m.Env.PyObject_IsTrue(m, aq)
	a = m.M
	if 0 <= d3 {
		d4 = d3
		goto W
	}
	e = 432
	goto b
a0:
	aS = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(p)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < d5 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = d5 + 1
b4:
	d6 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d6 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = d6 + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	d7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d7 {
		goto aI
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d8
	if d8 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aI:
	ar = aT
	d9 = b
	bE = aS
	ea = 1
	goto a1
a3:
	aU = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eh {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = eh + 1
b6:
	ei = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ei {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ei + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aU
	ej = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ej {
		goto aJ
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ek
	if ek != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aJ:
	as = aU
	bG = bF
	el = b
	em = 1
	goto a4
aX:
	h0 = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	bL = h0
	goto aY
aV:
	eV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eV {
		goto e
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eW
	if eW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto e
aQ:
	e5 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if e5 < 0 {
		e = e4
		goto b
	}
	e6 = e5
	goto aR
aT:
	fd = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fd {
		goto aK
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fe
	if fe != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto n
}
func Fn8303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dm, iC, b, dn, bB, do, cj, dp, ck, dq, cl, dr, iD, iE, cm, ds int32
	var cn, dt, co, du, bC, iF, iG, iH, iI, iJ, dv, dw, cp, cq, iK, cr int32
	var cs, T, U, iL, iM, iN, iO, dx, iP, ct, cu, w, V, iQ, g, dy int32
	var dz, D, aS, dA, dB, iR, dC, iS, dD, iT, iU, W, X, iV, iW, i int32
	var dE, dF, dG, dH, dI, dJ, dK, iX, cv, iY, aT, dL, dM, iZ, i0, i1 int32
	var dN, x, i2, dO, i3, dP, i4, i5, l, bD, dQ, dR, i6, dS, i7, dT int32
	var i8, i9, bE, cw, dU, t, dV, dW, ja, cx, jb, aU, dX, dY, jc, jd int32
	var je, dZ, n, jf, jg, d0, d1, d2, jh, bF, cy, d3, E, N, bG, d4 int32
	var d5, d6, d7, ji, d8, cz, jj, jk, cA, d9, jl, jm, jn, jo, ea, eb int32
	var bH, ec, ed, ee, ef, eg, eh, ei, jp, cB, jq, aV, ej, ek, jr, js int32
	var jt, el, y, ju, em, jv, en, jw, jx, r, eo, ep, jy, eq, jz, er int32
	var jA, jB, O, es, cC, et, jC, cD, jD, aW, eu, ev, jE, jF, jG, ew int32
	var Y, jH, jI, cE, cF, ex, ey, ez, eA, aX, eB, Z, eC, e, eD, eE int32
	var eF, eG, eH, eI, eJ, eK, cG, eL, jJ, jK, jL, jM, eM, eN, eO, eP int32
	var cH, jN, jO, F, jP, jQ, cI, cJ, eQ, eR, eS, eT, aY, eU, cK, eV int32
	var aZ, eW, eX, aa, eY, eZ, e0, jR, cL, jS, a0, e1, e2, jT, jU, jV int32
	var e3, z, jW, e4, jX, e5, jY, jZ, u, e6, e7, j0, e8, j1, e9, j2 int32
	var j3, ab, a1, j4, j5, cM, cN, fa, fb, fc, fd, ac, a2, fe, ff, j int32
	var fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, j6, j7, j8, j9, ka, kb int32
	var kc, k, fq, kd, ke, fr, fs, bI, ft, kf, fu, cO, fv, fw, a3, kg int32
	var kh, ki, kj, cP, fx, fy, fz, kk, kl, km, bJ, fA, cQ, fB, cR, fC int32
	var fD, a4, a5, fE, fF, o, fG, fH, kn, cS, P, a6, fI, ko, kp, fJ int32
	var fK, fL, fM, fN, fO, c, f, fP, kq, kr, fQ, fR, bK, fS, ks, fT int32
	var cT, fU, fV, a7, kt, ku, kv, kw, cU, fW, fX, fY, kx, ky, kz, bL int32
	var fZ, cV, f0, cW, f1, f2, a8, a9, f3, f4, f5, p, f6, f7, kA, cX int32
	var Q, ba, f8, kB, kC, f9, ga, gb, gc, gd, q, s, ge, gf, gg, kD int32
	var cY, kE, bb, gh, gi, kF, kG, kH, gj, d, bc, kI, gk, kJ, kK, cZ int32
	var gl, kL, gm, A, kM, kN, kO, kP, kQ, bM, gn, gp, kR, gq, kS, bN int32
	var c0, gr, gs, gt, gu, gv, bd, gw, c1, c2, c3, kT, kU, gx, gy, kV int32
	var c4, gz, kW, gA, B, kX, kY, kZ, k0, k1, bO, gB, gC, k2, k3, k4 int32
	var k5, k6, gD, k7, k8, k9, la, lb, gE, lc, ld, le, lf, C, lg, lh int32
	var li, lj, lk, bP, gF, gG, c5, c6, G, gH, ll, lm, h, gI, gJ, gK int32
	var ln, lo, bQ, gL, gM, gN, gO, v, lp, lq, lr, ls, gP, gQ, c7, gR int32
	var gS, gT, gU, c8, c9, gV, gW, gX, lt, gY, gZ, lu, lv, lw, da, g0 int32
	var g1, g2, lx, g3, g4, ly, lz, lA, db, dc, dd, g5, g6, g7, g8, g9 int32
	var ha, hb, hc, de, hd, he, hf, hg, bR, bS, bT, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, hh, hi, hj, bU, df, am, an, ao, ap, aq, ar, hk int32
	var hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, dg, dh, di, dj, dk int32
	var dl, hw, bV, bW, bX, bY, bZ, b0, b1, b2, hx, hy, b3, hz, hA, hB int32
	var hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR int32
	var hS, hT, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, hU, hV, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, hW, hX, aL, bo, bp, bq, br, bs, bt, bu, bv, bw, hY, hZ, b4 int32
	var b5, b6, R, b7, b8, b9, S, h0, h1, h2, h3, h4, ca, cb, h5, H int32
	var I, J, K, h6, h7, h8, h9, ia, ib, aM, aN, aO, aP, aQ, aR, ic int32
	var id, ie, ig, ih, ii, ij, ik, il, im, in, io, L, cc, ip, iq, cd int32
	var ir, is, ce, it, iu, bx, cf, lB, lC, lD, cg, iv, iw, ch, ix, iy int32
	var ci, iz, iA, iB, by int32
	var lE, lF int64
	var lG, lH, bz, bA float64
	_, _, _, _, _, _, _, _, _ = iH, ka, kj, km, kw, kz, lw, lA, lD
	dm = 0
	iC = m.G0
	b = iC - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 0
	dn = m.G1
	lE = *(*int64)(unsafe.Add(a, uint32(dn)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(dn)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = lF
	if l3 == dm {
		goto O
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bB < 0 {
		goto h
	}
	if bB == 0 {
		goto O
	}
	do = l1 + l2<<2
	switch l2 {
	case 0:
		goto bb
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto bc
	default:
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 3
	bC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bC + 55451
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bC + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bC + 30434
	iF = m.G10
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_Format(m, iG, bC+123345, b+112)
	a = m.M
i:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if ch == 0 {
		goto r
	}
	ix = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ix {
		goto r
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = iy
	if iy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
r:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ci == 0 {
		goto s
	}
	iz = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < iz {
		goto s
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = iA
	if iA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
s:
	iB = m.G1
	Fn8197(m, iB+55384, 114, iB+2113)
	a = m.M
	by = 0
j:
	m.G0 = b + 208
	return by
h:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cg == 0 {
		goto i
	}
	iv = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < iv {
		goto i
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = iw
	if iw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(b+160))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 3
	cf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cf + 55451
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cf + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cf + 30434
	lB = m.G10
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	lD = m.Env.PyErr_Format(m, lC, cf+123345, b+144)
	a = m.M
	goto h
be:
	bx = U + 2
	goto g
bf:
	bx = U + 3
	goto g
bg:
	bx = l2 + cq
	goto g
k:
	iP = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(b)+200))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+196))
	w = *(*int32)(unsafe.Add(a, uint32(b)+192))
	V = 0
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[116])))
	g = Fn8187(m, iQ, V, V, V, V)
	a = m.M
	if g == V {
		goto bh
	}
	dy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dy {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dy + 1
bi:
	dz = 121
	D = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if D != 0 {
		goto bj
	}
	aS = 0
	g5 = g
	g6 = aS
	g7 = aS
	g8 = aS
	g9 = aS
	ha = dz
	hb = aS
bk:
	hc = 0
	ad = hc
	ae = g5
	af = hc
	ag = g6
	ah = g7
	ai = g8
	aj = g9
	ak = ha
	al = hb
t:
	hh = *(*int32)(unsafe.Add(a, uint32(ae)))
	if hh <= 1073741823 {
		goto bl
	}
	hi = 0
	hK = ad
	hL = af
	hM = ag
	hN = ah
	hO = ai
	hP = hi
	hQ = aj
	hR = ak
	hS = al
	hT = hi
bm:
	be = hK
	bf = hL
	bg = hM
	bh = hN
	bi = hO
	bj = hP
	bk = hR
	bl = hS
	bm = hQ
	bn = hT
u:
	if be == 0 {
		aC = bf
		aD = bg
		aE = bh
		aF = bi
		aG = bj
		aH = bk
		aI = bl
		aJ = bm
		aK = bn
		goto l
	}
	as = be
	at = bf
	au = bg
	av = bh
	aw = bi
	ax = bj
	ay = bk
	az = bl
	aA = bm
	aB = bn
v:
	hU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hU {
		aC = at
		aD = au
		aE = av
		aF = aw
		aG = ax
		aH = ay
		aI = az
		aJ = aA
		aK = aB
		goto l
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hV
	if hV != 0 {
		aC = at
		aD = au
		aE = av
		aF = aw
		aG = ax
		aH = ay
		aI = az
		aJ = aA
		aK = aB
		goto l
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	aC = at
	aD = au
	aE = av
	aF = aw
	aG = ax
	aH = ay
	aI = az
	aJ = aA
	aK = aB
l:
	if aC == 0 {
		b4 = aD
		b5 = aE
		b6 = aF
		R = aG
		b7 = aH
		b8 = aI
		b9 = aJ
		S = aK
		goto w
	}
	bo = aC
	bp = aD
	bq = aE
	br = aF
	bs = aG
	bt = aH
	bu = aI
	bv = aJ
	bw = aK
R:
	hY = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hY {
		b4 = bp
		b5 = bq
		b6 = br
		R = bs
		b7 = bt
		b8 = bu
		b9 = bv
		S = bw
		goto w
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hZ
	if hZ != 0 {
		b4 = bp
		b5 = bq
		b6 = br
		R = bs
		b7 = bt
		b8 = bu
		b9 = bv
		S = bw
		goto w
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	b4 = bp
	b5 = bq
	b6 = br
	R = bs
	b7 = bt
	b8 = bu
	b9 = bv
	S = bw
w:
	if S == 0 {
		goto x
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < h0 {
		goto x
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = h1
	if h1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
x:
	if R == 0 {
		goto y
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h2 {
		goto y
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = h3
	if h3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
y:
	h4 = m.G1
	Fn8197(m, h4+55384, b7, h4+2113)
	a = m.M
	aM = b4
	aN = b5
	aO = b6
	aP = 0
	aQ = b8
	aR = b9
S:
	ic = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ic {
		goto T
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = id
	if id != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
T:
	if aO == 0 {
		goto z
	}
	ie = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ie {
		goto z
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ig
	if ig != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
z:
	if aM == 0 {
		goto A
	}
	ih = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ih {
		goto A
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ii
	if ii != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
A:
	if aN == 0 {
		goto B
	}
	ij = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ij {
		goto B
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ik
	if ik != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
B:
	if aR == 0 {
		goto C
	}
	il = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < il {
		goto C
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = im
	if im != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
C:
	if aQ == 0 {
		L = aP
		goto m
	}
	in = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < in {
		L = aP
		goto m
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = io
	if io != 0 {
		L = aP
		goto m
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	L = aP
m:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cc == 0 {
		goto D
	}
	ip = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ip {
		goto D
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = iq
	if iq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
D:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cd == 0 {
		goto E
	}
	ir = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ir {
		goto E
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = is
	if is != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
E:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ce == 0 {
		by = L
		goto j
	}
	it = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < it {
		by = L
		goto j
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = iu
	if iu != 0 {
		by = L
		goto j
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	by = L
	goto j
U:
	dv = 3
	dw = l2 & dv
	if dw == dv {
		cs = l2
		goto bn
	}
	cp = b + 192 + l2<<2
	cq = 0
bo:
	iK = *(*int32)(unsafe.Add(a, uint32(cp)))
	if iK == 0 {
		goto bg
	}
	cr = cq + 1
	if dw^cr != 3 {
		cp = cp + 4
		cq = cr
		goto bo
	}
	cs = l2 + cr
bn:
	if uint32(l2) < 3 {
		goto k
	}
	T = b + 192 + cs<<2
	U = cs
bp:
	iL = *(*int32)(unsafe.Add(a, uint32(T)))
	if iL == 0 {
		bx = U
		goto g
	}
	iM = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if iM != 0 {
		goto bq
	}
	bx = U + 1
	goto g
bb:
	iI = m.G1
	iJ = Fn8286(m, l3, do, b+176, b+192, l2, bB, iI+55451)
	a = m.M
	if iJ < 0 {
		goto h
	}
	goto U
O:
	if l2 != 3 {
		goto bd
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l1)))
	ds = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ds {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = ds + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dt {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = dt + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	du = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < du {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = du + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = co
	goto k
P:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)))
	dr = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < dr {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = dr + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cl
	iD = m.G1
	iE = Fn8286(m, l3, do, b+176, b+192, l2, bB, iD+55451)
	a = m.M
	if iE < 0 {
		goto h
	}
	if 2 < uint32(l2) {
		goto k
	}
	goto U
Q:
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < dq {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = dq + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ck
	goto P
bc:
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < dp {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = dp + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cj
	goto Q
bq:
	iN = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if iN == 0 {
		goto be
	}
	iO = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if iO == 0 {
		goto bf
	}
	dx = U + 4
	if dx != 3 {
		T = T + 16
		U = dx
		goto bp
	}
	goto k
V:
	ib = m.G1
	Fn8197(m, ib+55384, h6, ib+2113)
	a = m.M
	aM = h7
	aN = h8
	aO = i
	aP = 0
	aQ = h9
	aR = ia
	goto S
c:
	h6 = H
	h7 = I
	h8 = J
	h9 = 0
	ia = K
	goto V
n:
	h5 = 0
	H = ca
	I = cb
	J = h5
	K = h5
	goto c
W:
	ca = 122
	cb = 0
	goto n
X:
	aL = 0
	bo = hW
	bp = aL
	bq = aL
	br = i
	bs = aL
	bt = hX
	bu = aL
	bv = aL
	bw = aL
	goto R
Y:
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
	hK = hz
	hL = hB
	hM = hC
	hN = hD
	hO = hE
	hP = hF
	hQ = hG
	hR = hH
	hS = hI
	hT = hJ
	goto bm
Z:
	hx = *(*int32)(unsafe.Add(a, uint32(bW)))
	if hx <= 1073741823 {
		goto bx
	}
	be = bV
	bf = bX
	bg = bY
	bh = bZ
	bi = i
	bj = b0
	bk = b1
	bl = 0
	bm = 0
	bn = b2
	goto u
F:
	hw = 0
	bV = dg
	bW = dh
	bX = di
	bY = dj
	bZ = dk
	b0 = hw
	b1 = dl
	b2 = hw
	goto Z
aa:
	dg = 0
	dh = hs
	di = l
	dj = ht
	dk = hu
	dl = hv
	goto F
ab:
	hr = 0
	as = hk
	at = hl
	au = hm
	av = hn
	aw = i
	ax = hr
	ay = ho
	az = hp
	aA = hq
	aB = hr
	goto v
e:
	hk = am
	hl = an
	hm = ao
	hn = ap
	ho = aq
	hp = 0
	hq = ar
	goto ab
ac:
	df = 0
	am = t
	an = l
	ao = df
	ap = df
	aq = 122
	ar = df
	goto e
o:
	hs = N
	ht = bS
	hu = 0
	hv = bT
	goto aa
ad:
	ca = 123
	cb = 0
	goto n
ae:
	bR = 0
	hk = he
	hl = bR
	hm = hf
	hn = bR
	ho = hg
	hp = bR
	hq = bR
	goto ab
af:
	hd = 0
	am = r
	an = O
	ao = cC
	ap = hd
	aq = es
	ar = hd
	goto e
G:
	H = cH
	I = e
	J = de
	K = 0
	goto c
ag:
	H = 127
	I = e
	J = cG
	K = 0
	goto c
ah:
	if eP == 0 {
		goto by
	}
	cH = 125
	jN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[117])))
	F = Fn8189(m, jO)
	a = m.M
	if F == 0 {
		de = cG
		goto G
	}
	jP = *(*int32)(unsafe.Add(a, uint32(F)+4))
	jQ = m.G43
	if jP == jQ {
		goto bz
	}
	aY = F
	eU = b + 180
	cK = 0
	eV = -2147483647
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cK
	aZ = Fn8195(m, aY, eU, eV)
	a = m.M
	Fn8179(m, cK)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eW {
		goto ai
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eX
	if eX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ai:
	if aZ == 0 {
		ca = cH
		cb = e
		goto n
	}
	aa = 0
	Fn8230(m, aZ, aa, aa, aa)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eY {
		de = aa
		goto G
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eZ
	if eZ != 0 {
		de = aa
		goto G
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	H = cH
	I = e
	J = aa
	K = 0
	goto c
bh:
	eO = m.G1
	Fn8197(m, eO+55384, 119, eO+2113)
	a = m.M
	L = V
	goto m
bj:
	dA = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < dA {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = dA + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = cu
	dB = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < dB {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = dB + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = ct
	iR = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[118])))
	iS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(iS)+72))
	if dD == 0 {
		goto bD
	}
	iT = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, g, dC)
	a = m.M
	W = iT
bE:
	if W != 0 {
		goto bF
	}
	X = 0
	ad = D
	ae = g
	af = X
	ag = X
	ah = X
	ai = X
	aj = X
	ak = dz
	al = X
	goto t
bD:
	iU = m.Env.PyObject_GetAttr(m, g, dC)
	a = m.M
	W = iU
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = D
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = g
	i = m.Env.PyObject_VectorcallMethod(m, iW, b+176, int32(-2147483645), int32(0))
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dE {
		goto aj
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dF
	if dF != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aj:
	dG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dG {
		goto ak
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dH
	if dH != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ak:
	dI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dI {
		goto al
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dJ
	if dJ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
al:
	if i == 0 {
		ca = 121
		cb = 0
		goto n
	}
	dK = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[120])))
	cv = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[121])))
	iY = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, iX, cv, iY)
	a = m.M
	if aT == 0 {
		goto bG
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dL {
		x = aT
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dL + 1
	x = aT
am:
	i2 = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[122])))
	i3 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(i3)+72))
	if dP == 0 {
		goto bH
	}
	i4 = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, x, dO)
	a = m.M
	l = i4
bI:
	if l != 0 {
		goto bJ
	}
	bD = 0
	dg = bD
	dh = x
	di = bD
	dj = bD
	dk = bD
	dl = 122
	goto F
bG:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto bK
	}
	iZ = m.G11
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = m.Env.PyErr_GivenExceptionMatches(m, dM, i0)
	a = m.M
	if i1 == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	dN = Fn8199(m, cv)
	a = m.M
	if dN == 0 {
		goto W
	}
	x = dN
	goto am
bH:
	i5 = m.Env.PyObject_GetAttr(m, x, dO)
	a = m.M
	l = i5
	goto bI
bJ:
	dQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dQ {
		goto an
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dR
	if dR != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
an:
	i6 = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[123])))
	i7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if dT == 0 {
		goto bL
	}
	i8 = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, w, dS)
	a = m.M
	bE = i8
bM:
	cw = 122
	if bE == 0 {
		hW = l
		hX = cw
		goto X
	}
	dU = 0
	t = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if t != 0 {
		goto bN
	}
	hs = bE
	ht = dU
	hu = 0
	hv = cw
	goto aa
bL:
	i9 = m.Env.PyObject_GetAttr(m, w, dS)
	a = m.M
	bE = i9
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bE
	dV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dV {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dV + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = i
	dW = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[120])))
	cx = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[124])))
	jb = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, ja, cx, jb)
	a = m.M
	if aU == 0 {
		goto bP
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dX {
		n = aU
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dX + 1
	n = aU
ao:
	jf = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jg = m.G21
	if jf != jg {
		goto bQ
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if d0 <= 1073741823 {
		goto bR
	}
	E = n
H:
	N = m.Env.PyNumber_Add(m, t, E)
	a = m.M
	if N != 0 {
		goto bS
	}
	bG = 0
	ad = t
	ae = E
	af = l
	ag = bG
	ah = bG
	ai = i
	aj = bG
	ak = 122
	al = bG
	goto t
bP:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto bT
	}
	jc = m.G11
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = m.Env.PyErr_GivenExceptionMatches(m, dY, jd)
	a = m.M
	if je == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bT:
	dZ = Fn8199(m, cx)
	a = m.M
	if dZ == 0 {
		goto ac
	}
	n = dZ
	goto ao
ap:
	if 1073741823 < cy {
		E = bF
		goto H
	}
	d3 = cy + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d3
	if d3 != 0 {
		E = bF
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	E = bF
	goto H
bQ:
	d2 = m.Env.PySequence_Tuple(m, n)
	a = m.M
	if d2 != 0 {
		goto bU
	}
	dg = t
	dh = n
	di = l
	dj = dU
	dk = 0
	dl = cw
	goto F
bR:
	d1 = d0 + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = d1
	bF = n
	cy = d1
	goto ap
bU:
	jh = *(*int32)(unsafe.Add(a, uint32(n)))
	bF = d2
	cy = jh
	goto ap
bS:
	d4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d4 {
		goto aq
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d5
	if d5 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aq:
	d6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d6 {
		goto ar
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d7
	if d7 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ar:
	ji = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(ji)+64))
	if d8 == 0 {
		goto bV
	}
	cz = 122
	jj = m.G1
	jk = m.Env.Py_EnterRecursiveCall(m, jj+19374)
	a = m.M
	if jk == 0 {
		goto bW
	}
	bS = 0
	bT = cz
	goto o
as:
	ec = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ec {
		goto at
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ed
	if ed != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
at:
	ee = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ee {
		goto au
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ef
	if ef != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
au:
	eg = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eg {
		goto av
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = eh
	if eh != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
av:
	ei = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[120])))
	cB = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[125])))
	jq = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, jp, cB, jq)
	a = m.M
	if aV == 0 {
		goto bX
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ej {
		y = aV
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = ej + 1
	y = aV
aw:
	ju = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[126])))
	jv = *(*int32)(unsafe.Add(a, uint32(y)+4))
	en = *(*int32)(unsafe.Add(a, uint32(jv)+72))
	if en == 0 {
		goto bY
	}
	jw = m.T0[en].(func(*base.Module, int32, int32) int32)(m, y, em)
	a = m.M
	r = jw
bZ:
	if r != 0 {
		goto b0
	}
	hW = y
	hX = 123
	goto X
bV:
	ea = 0
	eb = m.Env.PyObject_Call(m, l, N, ea)
	a = m.M
	if eb != 0 {
		bH = eb
		goto as
	}
	bS = ea
	bT = 122
	goto o
bW:
	cA = 0
	d9 = m.T0[d8].(func(*base.Module, int32, int32, int32) int32)(m, l, N, cA)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if d9 != 0 {
		bH = d9
		goto as
	}
	jl = m.Env.PyErr_Occurred(m)
	a = m.M
	if jl != 0 {
		bS = cA
		bT = cz
		goto o
	}
	jm = m.G1
	jn = m.G12
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	m.Env.PyErr_SetString(m, jo, jm+55649)
	a = m.M
	bS = cA
	bT = cz
	goto o
bX:
	ek = m.Env.PyErr_Occurred(m)
	a = m.M
	if ek == 0 {
		goto b1
	}
	jr = m.G11
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	jt = m.Env.PyErr_GivenExceptionMatches(m, ek, js)
	a = m.M
	if jt == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b1:
	el = Fn8199(m, cB)
	a = m.M
	if el == 0 {
		goto ad
	}
	y = el
	goto aw
bY:
	jx = m.Env.PyObject_GetAttr(m, y, em)
	a = m.M
	r = jx
	goto bZ
b0:
	eo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eo {
		goto ax
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ep
	if ep != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ax:
	jy = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[127])))
	jz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	er = *(*int32)(unsafe.Add(a, uint32(jz)+72))
	if er == 0 {
		goto b2
	}
	jA = m.T0[er].(func(*base.Module, int32, int32) int32)(m, w, eq)
	a = m.M
	O = jA
b3:
	es = 123
	cC = 0
	if O == cC {
		he = r
		hf = cC
		hg = es
		goto ae
	}
	et = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[120])))
	cD = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[128])))
	jD = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, jC, cD, jD)
	a = m.M
	if aW == 0 {
		goto b4
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eu {
		Y = aW
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = eu + 1
	Y = aW
ay:
	jH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jI = m.G43
	if jH == jI {
		goto b5
	}
	aX = r
	eB = b + 180
	Z = 0
	eC = -2147483646
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Z
	e = Fn8195(m, aX, eB, eC)
	a = m.M
	if Z == 0 {
		goto I
	}
	eD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eD {
		goto I
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eE
	if eE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
I:
	eF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eF {
		goto az
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eG
	if eG != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
az:
	eH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eH {
		goto aA
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eI
	if eI != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aA:
	eJ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eJ {
		goto aB
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eK
	if eK != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aB:
	cG = 0
	if e != 0 {
		goto b7
	}
	eL = 0
	H = 123
	I = eL
	J = cG
	K = eL
	goto c
b2:
	jB = m.Env.PyObject_GetAttr(m, w, eq)
	a = m.M
	O = jB
	goto b3
b4:
	ev = m.Env.PyErr_Occurred(m)
	a = m.M
	if ev == 0 {
		goto b8
	}
	jE = m.G11
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = m.Env.PyErr_GivenExceptionMatches(m, ev, jF)
	a = m.M
	if jG == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	ew = Fn8199(m, cD)
	a = m.M
	if ew == 0 {
		goto af
	}
	Y = ew
	goto ay
b5:
	cE = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ex {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = ex + 1
b9:
	ey = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ey {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = ey + 1
ca:
	ez = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ez {
		goto aC
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eA
	if eA != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aC:
	aX = cE
	eB = b + 176
	Z = cF
	eC = 3
	goto b6
b7:
	jJ = m.G31
	if e == jJ {
		goto aD
	}
	jK = m.G30
	if e == jK {
		goto aD
	}
	jL = m.G5
	if e != jL {
		goto cb
	}
aD:
	jM = m.G31
	eP = base.B2i32(e == jM)
	goto ah
cb:
	eM = 0
	eN = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if eM <= eN {
		eP = eN
		goto ah
	}
	H = 124
	I = e
	J = 0
	K = eM
	goto c
by:
	e0 = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[120])))
	cL = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[121])))
	jS = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, jR, cL, jS)
	a = m.M
	if a0 == 0 {
		goto cc
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e1 {
		z = a0
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = e1 + 1
	z = a0
aE:
	jW = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[129])))
	jX = *(*int32)(unsafe.Add(a, uint32(z)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(jX)+72))
	if e5 == 0 {
		goto cd
	}
	jY = m.T0[e5].(func(*base.Module, int32, int32) int32)(m, z, e4)
	a = m.M
	u = jY
ce:
	if u != 0 {
		goto cf
	}
	he = z
	hf = e
	hg = 127
	goto ae
bz:
	cI = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < eQ {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = eQ + 1
cg:
	eR = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < eR {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = eR + 1
ch:
	eS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eS {
		goto aF
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eT
	if eT != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aF:
	aY = cI
	eU = b + 176
	cK = cJ
	eV = 2
	goto bA
cc:
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 == 0 {
		goto ci
	}
	jT = m.G11
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = m.Env.PyErr_GivenExceptionMatches(m, e2, jU)
	a = m.M
	if jV == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	e3 = Fn8199(m, cL)
	a = m.M
	if e3 == 0 {
		goto ag
	}
	z = e3
	goto aE
cd:
	jZ = m.Env.PyObject_GetAttr(m, z, e4)
	a = m.M
	u = jZ
	goto ce
cf:
	e6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < e6 {
		goto aG
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = e7
	if e7 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aG:
	j0 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[123])))
	j1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(j1)+72))
	if e9 == 0 {
		goto cj
	}
	j2 = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, w, e8)
	a = m.M
	ab = j2
ck:
	if ab != 0 {
		goto cl
	}
	a1 = 0
	bo = u
	bp = e
	bq = a1
	br = i
	bs = a1
	bt = 127
	bu = a1
	bv = a1
	bw = a1
	goto R
cj:
	j3 = m.Env.PyObject_GetAttr(m, w, e8)
	a = m.M
	ab = j3
	goto ck
cl:
	j4 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	j5 = m.G43
	if j4 == j5 {
		goto cm
	}
	ac = 0
	a2 = u
	fe = b + 180
	ff = -2147483647
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ac
	j = Fn8195(m, a2, fe, ff)
	a = m.M
	if ac == 0 {
		goto J
	}
	fg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fg {
		goto J
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fh
	if fh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
J:
	fi = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fi {
		goto aH
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fj
	if fj != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aH:
	fk = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fk {
		goto aI
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fl
	if fl != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aI:
	fm = 0
	if j != 0 {
		goto co
	}
	H = 127
	I = e
	J = 0
	K = fm
	goto c
cm:
	cM = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < fa {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = fa + 1
cp:
	fb = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < fb {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = fb + 1
cq:
	fc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fc {
		goto aJ
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fd
	if fd != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aJ:
	ac = cN
	a2 = cM
	fe = b + 176
	ff = 2
	goto cn
co:
	fn = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+56))
	if fo == 0 {
		goto cr
	}
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	if fp != 0 {
		goto cs
	}
cr:
	j6 = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = j6
	j7 = m.G1
	j8 = m.G10
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = m.Env.PyErr_Format(m, j9, j7+81690, b)
	a = m.M
ct:
	H = 128
	I = e
	J = j
	K = fm
	goto c
cu:
	fq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	kd = m.G21
	if fq == kd {
		goto cv
	}
	ke = m.G20
	if fq != ke {
		goto cw
	}
	fr = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fr != 2 {
		a3 = fr
		goto aK
	}
	fs = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ft {
		fu = fs
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = ft + 1
	kf = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fu = kf
cx:
	cO = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(cO)))
	if fv <= 1073741823 {
		cR = cO
		fC = bI
		fD = fv
		goto aL
	}
	a4 = cO
	a5 = bI
aM:
	fE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fE {
		c = a4
		f = a5
		goto p
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fF
	if fF == 0 {
		fM = a4
		fN = k
		fO = a5
		goto aN
	}
	c = a4
	f = a5
p:
	fP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kq = m.G21
	if fP == kq {
		goto cy
	}
	kr = m.G20
	if fP != kr {
		goto cz
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fQ != 2 {
		a7 = fQ
		goto aO
	}
	fR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fS {
		fT = fR
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = fS + 1
	ks = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fT = ks
cA:
	cT = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(cT)))
	if fU <= 1073741823 {
		cW = cT
		f1 = fU
		f2 = bK
		goto aP
	}
	a8 = cT
	a9 = bK
aQ:
	f3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f3 {
		q = a8
		s = a9
		goto q
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f4
	if f4 == 0 {
		gb = a8
		gc = f
		gd = a9
		goto aR
	}
	q = a8
	s = a9
q:
	ge = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ge {
		goto aS
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gf
	if gf != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aS:
	gg = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[120])))
	cY = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[130])))
	kE = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, kD, cY, kE)
	a = m.M
	if bb == 0 {
		goto cB
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gh {
		d = bb
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = gh + 1
	d = bb
aT:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kI = m.G35
	if bc != kI {
		goto cC
	}
	gk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kJ = m.G35
	if gk != kJ {
		goto cD
	}
	lG = *(*float64)(unsafe.Add(a, uint32(c)+8))
	lH = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_ne(lG, lH) != 0 {
		goto b
	}
	h = 1
a:
	gI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gI {
		goto aU
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gJ
	if gJ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aU:
	if h != 0 {
		goto cE
	}
	v = s
K:
	lp = m.G31
	if q == lp {
		goto aV
	}
	lq = m.G30
	if q == lq {
		goto aV
	}
	lr = m.G5
	if q != lr {
		goto cF
	}
aV:
	ls = m.G31
	gQ = base.B2i32(q == ls)
cG:
	if gQ == 0 {
		goto cH
	}
	c7 = 0
	Fn8230(m, v, c7, c7, c7)
	a = m.M
	c8 = 133
	c9 = v
aW:
	h6 = c8
	h7 = e
	h8 = c9
	h9 = c
	ia = q
	goto V
cs:
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[131])))
	k = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, j, kc)
	a = m.M
	if k != 0 {
		goto cu
	}
	goto ct
L:
	g5 = k
	g6 = e
	g7 = j
	g8 = i
	g9 = dc
	ha = dd
	hb = 0
	goto bk
aX:
	g1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < g1 {
		goto aY
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = g2
	if g2 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aY:
	lx = Fn8299(m)
	a = m.M
	if lx != 0 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g0
	g3 = m.G1
	if P != 0 {
		goto cJ
	}
	g4 = 30434
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g3 + g4
	ly = m.G25
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = m.Env.PyErr_Format(m, lz, g3+59554, b+96)
	a = m.M
cI:
	db = 0
	aC = P
	aD = e
	aE = j
	aF = i
	aG = db
	aH = 128
	aI = db
	aJ = 0
	aK = db
	goto l
aN:
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
	c = fM
	f = fO
	goto p
cL:
	fG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fG {
		goto aZ
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fH
	if fH != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aZ:
	kn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(kn)+112))
	P = m.T0[cS].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if P != 0 {
		goto cM
	}
	g0 = 0
	goto aX
a0:
	dc = 0
	dd = 128
	goto L
cw:
	o = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if o != 0 {
		goto cL
	}
	goto a0
aL:
	*(*int32)(unsafe.Add(a, uint32(cR))) = fD + 1
	a4 = cR
	a5 = fC
	goto aM
cN:
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	fA = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fA {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fA + 1
cO:
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	fB = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741824 <= fB {
		a4 = cQ
		a5 = bJ
		goto aM
	}
	cR = cQ
	fC = bJ
	fD = fB
	goto aL
aK:
	if a3 < 3 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	kg = m.G1
	kh = m.G25
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = m.Env.PyErr_Format(m, ki, kg+123429, b+64)
	a = m.M
	goto a0
cv:
	fw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fw == 2 {
		goto cN
	}
	a3 = fw
	goto aK
cP:
	cP = 0
	fx = 128
	if a3 < cP {
		dc = cP
		dd = fx
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a3
	fy = m.G1
	if a3 != 0 {
		goto cQ
	}
	fz = 30434
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fy + fz
	kk = m.G25
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_Format(m, kl, fy+59554, b+80)
	a = m.M
	dc = cP
	dd = fx
	goto L
cQ:
	fz = 123923
	goto cR
cM:
	a6 = m.T0[cS].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if a6 == 0 {
		g0 = 1
		goto aX
	}
	fI = 0
	ko = m.T0[cS].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	kp = Fn8300(m, ko)
	a = m.M
	if !(fI <= kp) {
		fJ = 0
		as = a6
		at = P
		au = e
		av = j
		aw = i
		ax = fJ
		ay = 128
		az = fJ
		aA = fI
		aB = o
		goto v
	}
	fK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fK {
		c = a6
		f = P
		goto p
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fL
	if fL != 0 {
		c = a6
		f = P
		goto p
	}
	fM = a6
	fN = o
	fO = P
	goto aN
a1:
	gW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gW {
		goto a2
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gX
	if gX != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a2:
	lt = Fn8299(m)
	a = m.M
	if lt != 0 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gV
	gY = m.G1
	if Q != 0 {
		goto cT
	}
	gZ = 30434
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gY + gZ
	lu = m.G25
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	lw = m.Env.PyErr_Format(m, lv, gY+59554, b+48)
	a = m.M
cS:
	da = 0
	as = c
	at = da
	au = e
	av = j
	aw = i
	ax = da
	ay = f5
	az = da
	aA = 0
	aB = Q
	goto v
aR:
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
	q = gb
	s = gd
	goto q
cz:
	f5 = 128
	p = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if p != 0 {
		goto cV
	}
	am = c
	an = f
	ao = e
	ap = j
	aq = f5
	ar = 0
	goto e
aP:
	*(*int32)(unsafe.Add(a, uint32(cW))) = f1 + 1
	a8 = cW
	a9 = f2
	goto aQ
cW:
	bL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fZ = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fZ {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = fZ + 1
cX:
	cV = *(*int32)(unsafe.Add(a, uint32(f)+20))
	f0 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741824 <= f0 {
		a8 = cV
		a9 = bL
		goto aQ
	}
	cW = cV
	f1 = f0
	f2 = bL
	goto aP
aO:
	if a7 < 3 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	kt = m.G1
	ku = m.G25
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = m.Env.PyErr_Format(m, kv, kt+123429, b+16)
	a = m.M
	am = c
	an = f
	ao = e
	ap = j
	aq = 128
	ar = 0
	goto e
cy:
	fV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fV == 2 {
		goto cW
	}
	a7 = fV
	goto aO
cY:
	cU = 0
	fW = 128
	if a7 < cU {
		am = c
		an = f
		ao = e
		ap = j
		aq = fW
		ar = cU
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a7
	fX = m.G1
	if a7 != 0 {
		goto cZ
	}
	fY = 30434
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fX + fY
	kx = m.G25
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = m.Env.PyErr_Format(m, ky, fX+59554, b+32)
	a = m.M
	am = c
	an = f
	ao = e
	ap = j
	aq = fW
	ar = cU
	goto e
cZ:
	fY = 123923
	goto c0
cV:
	f6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f6 {
		goto a3
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f7
	if f7 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a3:
	kA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(kA)+112))
	Q = m.T0[cX].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if Q == 0 {
		gV = 0
		goto a1
	}
	ba = m.T0[cX].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if ba == 0 {
		gV = 1
		goto a1
	}
	f8 = 0
	kB = m.T0[cX].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	kC = Fn8300(m, kB)
	a = m.M
	if !(f8 <= kC) {
		bV = c
		bW = ba
		bX = f8
		bY = e
		bZ = j
		b0 = p
		b1 = 128
		b2 = Q
		goto Z
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f9 {
		q = ba
		s = Q
		goto q
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ga
	if ga != 0 {
		q = ba
		s = Q
		goto q
	}
	gb = ba
	gc = p
	gd = Q
	goto aR
a4:
	c8 = gU
	c9 = s
	goto aW
a5:
	gU = 129
	goto a4
cB:
	gi = m.Env.PyErr_Occurred(m)
	a = m.M
	if gi == 0 {
		goto c1
	}
	kF = m.G11
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = m.Env.PyErr_GivenExceptionMatches(m, gi, kG)
	a = m.M
	if kH == 0 {
		goto a5
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c1:
	gj = Fn8199(m, cY)
	a = m.M
	if gj == 0 {
		goto a5
	}
	d = gj
	goto aT
a6:
	ad = 0
	ae = d
	af = gS
	ag = e
	ah = s
	ai = i
	aj = q
	ak = gT
	al = c
	goto t
M:
	gS = 0
	gT = 129
	goto a6
b:
	h = 0
	goto a
c2:
	ll = *(*int32)(unsafe.Add(a, uint32(c)+12))
	lm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = base.B2i32(ll-lm == 0)
	goto a
d:
	gH = 0
	if gH <= G {
		h = G
		goto a
	}
	gS = gH
	gT = 129
	goto a6
N:
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
	G = c6
	goto d
f:
	C = m.Env.PyObject_RichCompare(m, c, d, int32(2))
	a = m.M
	if C == 0 {
		goto M
	}
	lg = m.G31
	if C == lg {
		goto a7
	}
	lh = m.G30
	if C == lh {
		goto a7
	}
	li = m.G5
	if C != li {
		goto c3
	}
a7:
	lj = m.G31
	bP = base.B2i32(C == lj)
c4:
	gF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gF {
		G = bP
		goto d
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gG
	if gG != 0 {
		G = bP
		goto d
	}
	c5 = C
	c6 = bP
	goto N
cC:
	kR = m.G36
	if bc != kR {
		goto c5
	}
	if c == d {
		h = 1
		goto a
	}
	gq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kS = m.G36
	if gq != kS {
		goto c6
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bN != c0 {
		goto c7
	}
	bd = int32(uint32(bN) >> 3)
c8:
	if bd == 0 {
		h = 1
		goto a
	}
	if bd == 1 {
		goto c2
	}
	gw = bd<<2 + 8
	c1 = bd
	c2 = c + gw
	c3 = d + gw
c9:
	kT = *(*int32)(unsafe.Add(a, uint32(c2)))
	kU = *(*int32)(unsafe.Add(a, uint32(c3)))
	gx = kT - kU
	if uint32(c1) < 2 {
		goto da
	}
	gy = -4
	if gx == 0 {
		c1 = c1 + -1
		c2 = c2 + gy
		c3 = c3 + gy
		goto c9
	}
da:
	h = base.B2i32(gx == 0)
	goto a
cD:
	kK = m.G36
	if gk != kK {
		goto f
	}
	bz = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(cZ) {
		goto db
	}
	gl = 1
	kL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_ne(bz, base.F64_convert_i32_s(kL*(gl-cZ&3))) != 0 {
		goto b
	}
	h = gl
	goto a
db:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(bz)<<1) {
		goto b
	}
	gm = cZ & 3
	if base.F64_ge(bz, float64(0)) == 0 {
		goto dc
	}
	if 1 < uint32(gm) {
		goto b
	}
	if base.F64_lt(bz, float64(1.073741824e+09)) != 0 {
		goto b
	}
dd:
	A = m.Env.PyObject_RichCompare(m, c, d, int32(2))
	a = m.M
	if A == 0 {
		goto M
	}
	kM = m.G31
	if A == kM {
		goto a8
	}
	kN = m.G30
	if A == kN {
		goto a8
	}
	kO = m.G5
	if A != kO {
		goto de
	}
a8:
	kP = m.G31
	bM = base.B2i32(A == kP)
df:
	gn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gn {
		G = bM
		goto d
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gp
	if gp == 0 {
		c5 = A
		c6 = bM
		goto N
	}
	G = bM
	goto d
dc:
	if gm == 0 {
		goto b
	}
	if base.F64_gt(bz, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto dd
de:
	kQ = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	bM = kQ
	goto df
c5:
	k2 = m.G17
	if bc != k2 {
		goto dg
	}
	if c != d {
		goto dh
	}
	h = 1
	goto a
c6:
	kV = m.G35
	if gq != kV {
		goto f
	}
	bA = *(*float64)(unsafe.Add(a, uint32(d)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(c4) {
		goto di
	}
	gz = 1
	kW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_eq(bA, base.F64_convert_i32_s(kW*(gz-c4&3))) != 0 {
		h = gz
		goto a
	}
	goto b
c7:
	gr = 3
	gs = bN & gr
	if gs != c0&gr {
		h = 0
		goto a
	}
	gt = 0
	gu = 3
	gv = int32(uint32(bN) >> (uint(gu) % 32))
	if base.B2i32(gv-int32(uint32(c0)>>(uint(gu)%32)) != gt)&base.B2i32(gs != 1) != 0 {
		h = gt
		goto a
	}
	bd = gv
	goto c8
di:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(bA)<<1) {
		goto b
	}
	gA = c4 & 3
	if base.F64_ge(bA, float64(0)) == 0 {
		goto dj
	}
	if 1 < uint32(gA) {
		goto b
	}
	if base.F64_lt(bA, float64(1.073741824e+09)) != 0 {
		goto b
	}
dk:
	B = m.Env.PyObject_RichCompare(m, c, d, int32(2))
	a = m.M
	if B == 0 {
		goto M
	}
	kX = m.G31
	if B == kX {
		goto a9
	}
	kY = m.G30
	if B == kY {
		goto a9
	}
	kZ = m.G5
	if B != kZ {
		goto dl
	}
a9:
	k0 = m.G31
	bO = base.B2i32(B == k0)
dm:
	gB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gB {
		G = bO
		goto d
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gC
	if gC == 0 {
		c5 = B
		c6 = bO
		goto N
	}
	G = bO
	goto d
dj:
	if gA == 0 {
		goto b
	}
	if base.F64_gt(bA, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto dk
dl:
	k1 = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	bO = k1
	goto dm
dg:
	k6 = m.G37
	if bc != k6 {
		goto dn
	}
	if c != d {
		goto do
	}
	h = 1
	goto a
dh:
	k3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k4 = m.G17
	if k3 != k4 {
		goto f
	}
	k5 = m.Env.PyUnicode_Equal(m, c, d)
	a = m.M
	h = base.B2i32(k5 != 0)
	goto a
dn:
	lb = m.G38
	if bc != lb {
		goto f
	}
	if c != d {
		goto dp
	}
	h = 1
	goto a
do:
	gD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k7 = m.G37
	if gD == k7 {
		k8 = Fn8304(m, c, d)
		a = m.M
		h = k8
		goto a
	}
	k9 = m.G38
	if gD != k9 {
		goto f
	}
	la = Fn8305(m, c, d)
	a = m.M
	h = la
	goto a
dp:
	gE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lc = m.G38
	if gE == lc {
		ld = Fn8306(m, c, d)
		a = m.M
		h = ld
		goto a
	}
	le = m.G37
	if gE != le {
		goto f
	}
	lf = Fn8307(m, c, d)
	a = m.M
	h = lf
	goto a
c3:
	lk = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	bP = lk
	goto c4
cE:
	gK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gK {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gK + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = s
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = g
	bQ = m.Env.PyObject_VectorcallMethod(m, lo, b+176, int32(-2147483646), int32(0))
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gL {
		goto ba
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gM
	if gM != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ba:
	if bQ == 0 {
		gU = 130
		goto a4
	}
	gN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gN {
		v = bQ
		goto K
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gO
	if gO != 0 {
		v = bQ
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	v = bQ
	goto K
cF:
	gP = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= gP {
		gQ = gP
		goto cG
	}
	c8 = 132
	c9 = v
	goto aW
cH:
	gR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gR {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = gR + 1
dr:
	aM = e
	aN = v
	aO = i
	aP = v
	aQ = c
	aR = q
	goto S
cT:
	gZ = 123923
	goto cU
cJ:
	g4 = 123923
	goto cK
bl:
	hj = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hj
	bU = 0
	if hj != 0 {
		be = ad
		bf = af
		bg = ag
		bh = ah
		bi = ai
		bj = bU
		bk = ak
		bl = al
		bm = aj
		bn = bU
		goto u
	}
	hz = ad
	hA = ae
	hB = af
	hC = ag
	hD = ah
	hE = ai
	hF = bU
	hG = aj
	hH = ak
	hI = al
	hJ = bU
	goto Y
bx:
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hy
	b3 = 0
	if hy != 0 {
		be = bV
		bf = bX
		bg = bY
		bh = bZ
		bi = i
		bj = b0
		bk = b1
		bl = b3
		bm = b3
		bn = b2
		goto u
	}
	hz = bV
	hA = bW
	hB = bX
	hC = bY
	hD = bZ
	hE = i
	hF = b0
	hG = b3
	hH = b1
	hI = b3
	hJ = b2
	goto Y
}
func Fn9377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c1, hq, b, aW, aX, c2, bW, c3, bX, c4, bY, c5, bZ, c6, b0, c7 int32
	var b1, c8, b2, c9, b3, hr, hs, b4, da, b5, db, b6, dc, b7, dd, b8 int32
	var de, b9, df, ca, dg, aY, ht, hu, hv, cb, hw, hx, dh, di, cc, cd int32
	var hy, ce, cf, aa, ab, hz, hA, hB, hC, dj, N, O, P, Q, dk, h int32
	var s, cg, hD, dl, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, aZ int32
	var dm, t, hP, dn, a0, hQ, hR, hS, do, I, hT, hU, dp, hV, hW, dq int32
	var dr, ds, dt, du, ch, dv, dw, dx, dy, c, hX, hY, hZ, h0, h1, dz int32
	var dA, dB, h2, ci, dC, a1, h3, h4, h5, dD, ac, h6, h7, n, dE, dF int32
	var h8, h9, dG, a2, dH, ia, dI, ib, ic, id, cj, a3, dJ, dK, dL, dM int32
	var ie, ig, ih, ii, dN, dO, dP, ij, ck, dQ, a4, ik, il, im, dR, ad int32
	var in, io, o, dS, dT, ip, iq, dU, a5, dV, ir, dW, is, it, iu, cl int32
	var a6, dX, dY, dZ, d0, iv, iw, ix, iy, d1, d2, d3, iz, cm, d4, a7 int32
	var iA, iB, iC, d5, ae, iD, iE, p, d6, d7, iF, iG, d8, a8, d9, iH int32
	var ea, iI, iJ, iK, cn, a9, eb, ec, ed, ee, iL, iM, iN, iO, ef, eg int32
	var eh, iP, co, ei, ba, iQ, iR, iS, ej, af, iT, iU, q, ek, el, iV int32
	var iW, em, bb, en, iX, eo, iY, iZ, i0, cp, bc, ep, eq, er, es, cq int32
	var i1, i2, g, et, eu, ev, i3, cr, i4, aA, ew, ex, i5, i6, i7, ey int32
	var u, i8, ez, i9, eA, ja, jb, v, aB, eB, eC, jc, jd, cs, ct, eD int32
	var eE, eF, eG, aC, eH, eI, ag, je, jf, eJ, bd, eK, eL, eM, eN, eO int32
	var eP, eQ, aD, jg, jh, f, eR, eS, eT, ji, cu, jj, aE, eU, eV, jk int32
	var jl, jm, eW, w, jn, eX, jo, eY, jp, jq, x, eZ, e0, jr, js, cv int32
	var cw, e1, e2, e3, e4, aF, e5, e6, ah, e7, d, e8, e9, fa, fb, fc int32
	var cx, jt, ju, ai, fd, fe, e, ff, fg, fh, cy, jv, fi, jw, jx, jy int32
	var jz, jA, jB, jC, jD, jE, jF, jG, be, j, fj, jH, jI, bf, jJ, jK int32
	var jL, jM, jN, jO, y, aG, cz, jP, jQ, r, fk, fl, jR, bg, jS, jT int32
	var jU, fm, J, cA, jV, jW, jX, fn, jY, jZ, j0, bh, cB, cC, cD, fo int32
	var fp, i, fq, fr, fs, ft, fu, fv, fw, fx, j1, fy, j2, fz, j3, j4 int32
	var R, fA, fB, fC, fD, j5, bi, j6, z, fE, fF, j7, j8, j9, fG, fH int32
	var fI, ka, kb, kc, fJ, K, kd, fK, ke, fL, kf, kg, A, fM, fN, kh int32
	var ki, cE, cF, fO, fP, fQ, fR, aj, aH, fS, fT, fU, bj, fV, fW, fX int32
	var fY, fZ, f0, B, kj, f1, kk, f2, kl, km, C, f3, f4, kn, ko, cG int32
	var cH, f5, f6, f7, f8, aI, ak, f9, ga, gb, bk, gc, gd, ge, gf, gg int32
	var gh, gi, gj, cI, al, am, an, ao, ap, aq, ar, cJ, gk, gl, gm, bl int32
	var bm, bn, bo, gn, gp, gq, cK, cL, cM, gr, gs, bp, bq, br, bs, bt int32
	var bu, bv, bw, bx, by, bz, gt, gu, k, l, gv, D, E, F, G, H int32
	var gw, gx, gy, cN, cO, cP, cQ, gz, gA, gB, cR, cS, cT, bA, cU, cV int32
	var cW, cX, cY, gC, gD, as, at, au, av, aw, ax, ay, gE, gF, aJ, aK int32
	var aL, aM, aN, aO, bB, bC, bD, bE, bF, bG, gG, gH, gI, gJ, gK, gL int32
	var gM, gN, S, T, U, az, V, gO, cZ, aP, aQ, aR, aS, aT, gP, gQ int32
	var W, X, Y, Z, gR, gS, gT, gU, gV, gW, L, bH, gX, gY, bI, gZ int32
	var g0, bJ, g1, g2, bK, g3, g4, bL, g5, g6, bM, g7, g8, bN, g9, ha int32
	var aU, bO, kp, kq, kr, bP, hb, hc, bQ, hd, he, bR, hf, hg, bS, hh int32
	var hi, bT, hj, hk, bU, hl, hm, bV, hn, ho, hp, aV int32
	var c0, ks, kt, ku, kv int64
	var kw, kx float64
	_, _ = hv, kr
	c1 = 0
	hq = m.G0
	b = hq - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c1
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c0
	aW = m.G1
	ks = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kv
	if l3 == c1 {
		goto U
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aX < 0 {
		goto g
	}
	if aX == 0 {
		goto U
	}
	c2 = l1 + l2<<2
	switch l2 {
	case 0:
		goto a7
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto X
	case 4:
		goto Y
	case 5:
		goto Z
	case 6:
		goto aa
	case 7:
		goto a8
	default:
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 7
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aY + 61268
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY + 30434
	ht = m.G10
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_Format(m, hu, aY+123345, b)
	a = m.M
h:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bQ == 0 {
		goto u
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hd {
		goto u
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = he
	if he != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
u:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bR == 0 {
		goto v
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hf {
		goto v
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hg
	if hg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
v:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bS == 0 {
		goto w
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hh {
		goto w
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hi
	if hi != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
w:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bT == 0 {
		goto x
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hj {
		goto x
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hk
	if hk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
x:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bU == 0 {
		goto y
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hl {
		goto y
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hm
	if hm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
y:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bV == 0 {
		goto z
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hn {
		goto z
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = ho
	if ho != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
z:
	hp = m.G1
	Fn8947(m, hp+61234, 910, hp+967)
	a = m.M
	aV = 0
i:
	m.G0 = b + 144
	return aV
g:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bP == 0 {
		goto h
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hb {
		goto h
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hc
	if hc != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 7
	bO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bO + 61268
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bO + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bO + 30434
	kp = m.G10
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = m.Env.PyErr_Format(m, kq, bO+123345, b+32)
	a = m.M
	goto g
ba:
	aU = ab + 2
	goto c
bb:
	aU = ab + 3
	goto c
bc:
	aU = l2 + cd
	goto c
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+120))
	O = *(*int32)(unsafe.Add(a, uint32(b)+116))
	P = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = *(*int32)(unsafe.Add(a, uint32(b)+96))
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hD = m.G17
	if cg != hD {
		goto bd
	}
	dl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dl {
		t = s
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dl + 1
	t = s
ab:
	hP = m.G1
	dn = 0
	a0 = m.Env.PyObject_Repr(m, dk)
	a = m.M
	if a0 == dn {
		goto ac
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[137])))
	hR = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	hS = m.G17
	if hR == hS {
		I = a0
		goto be
	}
	do = Fn9299(m, a0, hQ)
	a = m.M
	if do == 0 {
		goto ac
	}
	I = do
be:
	hT = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hU
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = t
	dp = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = I
	hV = *(*int32)(unsafe.Add(a, uint32(t)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(I)+16))
	dr = 25
	ds = 31
	dt = 2
	du = 7
	ch = Fn9300(m, b+132, 3, hV+hW+1, dq<<(uint(dr)%32)>>(uint(ds)%32)+int32(uint32(dq)>>(uint(dt)%32))&du|(dp<<(uint(dr)%32)>>(uint(ds)%32)+int32(uint32(dp)>>(uint(dt)%32))&du))
	a = m.M
	if ch != 0 {
		goto bf
	}
	gA = I
	gB = 0
bg:
	cR = 0
	cS = gA
	cT = cR
	bA = t
	cU = gB
	cV = dn
	cW = cR
	cX = 911
	cY = cR
bh:
	gC = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gC {
		goto ad
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gD
	if gD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
ad:
	if cS == 0 {
		aJ = cT
		aK = cU
		aL = cV
		aM = cW
		aN = cX
		aO = cY
		goto A
	}
	as = cS
	at = cT
	au = cU
	av = cV
	aw = cW
	ax = cX
	ay = cY
B:
	gE = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gE {
		aJ = at
		aK = au
		aL = av
		aM = aw
		aN = ax
		aO = ay
		goto A
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gF
	if gF != 0 {
		aJ = at
		aK = au
		aL = av
		aM = aw
		aN = ax
		aO = ay
		goto A
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	aJ = at
	aK = au
	aL = av
	aM = aw
	aN = ax
	aO = ay
A:
	if aK == 0 {
		S = aJ
		T = aL
		U = aM
		az = aN
		V = aO
		goto d
	}
	bB = aJ
	bC = aK
	bD = aL
	bE = aM
	bF = aN
	bG = aO
bi:
	gG = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gG {
		S = bB
		T = bD
		U = bE
		az = bF
		V = bG
		goto d
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gH
	if gH != 0 {
		S = bB
		T = bD
		U = bE
		az = bF
		V = bG
		goto d
	}
	gI = bB
	gJ = bC
	gK = bD
	gL = bE
	gM = bF
	gN = bG
bj:
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
	S = gI
	T = gK
	U = gL
	az = gM
	V = gN
d:
	gO = m.G1
	Fn8947(m, gO+61234, az, gO+967)
	a = m.M
	cZ = 0
	if S == cZ {
		W = cZ
		X = T
		Y = U
		Z = V
		goto C
	}
	aP = cZ
	aQ = S
	aR = T
	aS = U
	aT = V
ae:
	gP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gP {
		W = aP
		X = aR
		Y = aS
		Z = aT
		goto C
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gQ
	if gQ != 0 {
		W = aP
		X = aR
		Y = aS
		Z = aT
		goto C
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	W = aP
	X = aR
	Y = aS
	Z = aT
C:
	if Z == 0 {
		goto D
	}
	gR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gR {
		goto D
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gS
	if gS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
D:
	if Y == 0 {
		goto E
	}
	gT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gT {
		goto E
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gU
	if gU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
E:
	if X == 0 {
		L = W
		goto k
	}
	gV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gV {
		L = W
		goto k
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gW
	if gW != 0 {
		L = W
		goto k
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	L = W
k:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bH == 0 {
		goto F
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gX {
		goto F
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gY
	if gY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
F:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bI == 0 {
		goto G
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gZ {
		goto G
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = g0
	if g0 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
G:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bJ == 0 {
		goto H
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < g1 {
		goto H
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = g2
	if g2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
H:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bK == 0 {
		goto I
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < g3 {
		goto I
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = g4
	if g4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
I:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bL == 0 {
		goto J
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < g5 {
		goto J
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = g6
	if g6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
J:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bM == 0 {
		goto K
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < g7 {
		goto K
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = g8
	if g8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
K:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bN == 0 {
		aV = L
		goto i
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < g9 {
		aV = L
		goto i
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = ha
	if ha != 0 {
		aV = L
		goto i
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	aV = L
	goto i
af:
	dh = 3
	di = l2 & dh
	if di == dh {
		cf = l2
		goto bk
	}
	cc = b + 96 + l2<<2
	cd = 0
bl:
	hy = *(*int32)(unsafe.Add(a, uint32(cc)))
	if hy == 0 {
		goto bc
	}
	ce = cd + 1
	if di^ce != 3 {
		cc = cc + 4
		cd = ce
		goto bl
	}
	cf = l2 + ce
bk:
	if uint32(l2+-4) < 3 {
		goto j
	}
	aa = b + 96 + cf<<2
	ab = cf
bm:
	hz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if hz == 0 {
		aU = ab
		goto c
	}
	hA = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if hA != 0 {
		goto bn
	}
	aU = ab + 1
	goto c
a7:
	cb = 0
	hw = m.G1
	hx = Fn9245(m, l3, c2, b+64, cb, b+96, l2, aX, hw+61268, cb)
	a = m.M
	if hx < cb {
		goto g
	}
	goto af
U:
	if l2 != 7 {
		goto a9
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	da = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < da {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = da + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	db = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < db {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = db + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < dc {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = dc + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dd {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dd + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	de = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < de {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = de + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	df = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < df {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = df + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	dg = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < dg {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = dg + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ca
	goto j
V:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c9 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < c9 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = c9 + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b2
	b3 = 0
	hr = m.G1
	hs = Fn9245(m, l3, c2, b+64, b3, b+96, l2, aX, hr+61268, b3)
	a = m.M
	if hs < b3 {
		goto g
	}
	if 6 < uint32(l2) {
		goto j
	}
	goto af
W:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < c8 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = c8 + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b1
	goto V
X:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < c7 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = c7 + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b0
	goto W
Y:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < c6 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = c6 + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bZ
	goto X
Z:
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < c5 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = c5 + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bY
	goto Y
aa:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c4 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < c4 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = c4 + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bX
	goto Z
a8:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	c3 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < c3 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = c3 + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bW
	goto aa
bn:
	hB = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	if hB == 0 {
		goto ba
	}
	hC = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	if hC == 0 {
		goto bb
	}
	dj = ab + 4
	if dj != 7 {
		aa = aa + 16
		ab = dj
		goto bm
	}
	goto j
bd:
	hE = m.G36
	if cg != hE {
		goto bC
	}
	hF = m.G36
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+44))
	hH = m.T0[hG].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	aZ = hH
ag:
	if aZ != 0 {
		t = aZ
		goto ab
	}
	dm = m.G1
	Fn8947(m, dm+61234, 911, dm+967)
	a = m.M
	L = 0
	goto k
bC:
	hI = m.G35
	if cg == hI {
		hJ = m.G35
		hK = *(*int32)(unsafe.Add(a, uint32(hJ)+44))
		hL = m.T0[hK].(func(*base.Module, int32) int32)(m, s)
		a = m.M
		aZ = hL
		goto ag
	}
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[137])))
	hO = m.Env.PyObject_Format(m, s, hN)
	a = m.M
	aZ = hO
	goto ag
ac:
	gz = 0
	gA = gz
	gB = gz
	goto bg
bf:
	dv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dv {
		goto ah
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dw
	if dw != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ah:
	dx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dx {
		goto ai
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dy
	if dy != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ai:
	c = m.Env.PyList_New(m, int32(1))
	a = m.M
	if c != 0 {
		goto bD
	}
	cK = 0
	cL = ch
	cM = 911
aj:
	gr = 0
	bp = cK
	bq = cL
	br = gr
	bs = cM
	bt = gr
L:
	bu = bp
	bv = bq
	bw = 0
	bx = br
	by = bs
	bz = bt
bE:
	gt = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gt {
		S = bu
		T = bw
		U = bx
		az = by
		V = bz
		goto d
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gu
	if gu != 0 {
		S = bu
		T = bw
		U = bx
		az = by
		V = bz
		goto d
	}
	gI = bu
	gJ = bv
	gK = bw
	gL = bx
	gM = by
	gN = bz
	goto bj
M:
	cQ = 0
	as = cN
	at = c
	au = cO
	av = cQ
	aw = cQ
	ax = cP
	ay = cQ
	goto B
ak:
	cN = gx
	cO = 0
	cP = gy
	goto M
b:
	gw = m.G1
	Fn8947(m, gw+61234, E, gw+967)
	a = m.M
	aP = 0
	aQ = D
	aR = F
	aS = G
	aT = H
	goto ae
a:
	gv = 0
	D = c
	E = k
	F = l
	G = gv
	H = gv
	goto b
al:
	bp = c
	bq = n
	br = 0
	bs = 913
	bt = gs
	goto L
bD:
	hX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(hX))) = ch
	hY = m.G31
	if Q == hY {
		goto am
	}
	hZ = m.G30
	if Q == hZ {
		goto am
	}
	h0 = m.G5
	if Q != h0 {
		goto bF
	}
am:
	h1 = m.G31
	dB = base.B2i32(Q == h1)
bG:
	if dB == 0 {
		goto l
	}
	h2 = m.G1
	ci = 0
	dC = 913
	a1 = m.Env.PyObject_Repr(m, Q)
	a = m.M
	if a1 == ci {
		k = dC
		l = ci
		goto a
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[137])))
	h4 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	h5 = m.G17
	if h4 == h5 {
		ac = a1
		goto bH
	}
	dD = Fn9299(m, a1, h3)
	a = m.M
	if dD == 0 {
		k = dC
		l = ci
		goto a
	}
	ac = dD
bH:
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[139])))
	n = m.Env.PyUnicode_Concat(m, h7, ac)
	a = m.M
	if n != 0 {
		goto bI
	}
	gx = ac
	gy = 913
	goto ak
bF:
	dz = 0
	dA = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if dz <= dA {
		dB = dA
		goto bG
	}
	k = 912
	l = dz
	goto a
l:
	ie = m.G31
	if P == ie {
		goto an
	}
	ig = m.G30
	if P == ig {
		goto an
	}
	ih = m.G5
	if P != ih {
		goto bJ
	}
an:
	ii = m.G31
	dP = base.B2i32(P == ii)
bK:
	if dP == 0 {
		goto m
	}
	ij = m.G1
	ck = 0
	dQ = 915
	a4 = m.Env.PyObject_Repr(m, P)
	a = m.M
	if a4 == ck {
		k = dQ
		l = ck
		goto a
	}
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[137])))
	il = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	im = m.G17
	if il == im {
		ad = a4
		goto bL
	}
	dR = Fn9299(m, a4, ik)
	a = m.M
	if dR == 0 {
		k = dQ
		l = ck
		goto a
	}
	ad = dR
bL:
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[140])))
	o = m.Env.PyUnicode_Concat(m, io, ad)
	a = m.M
	if o != 0 {
		goto bM
	}
	cK = c
	cL = ad
	cM = 915
	goto aj
bI:
	dE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dE {
		goto ao
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dF
	if dF != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ao:
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h9 = m.G20
	if h8 != h9 {
		goto bN
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dG <= a2 {
		goto ap
	}
	if a2 <= dG>>1 {
		goto ap
	}
	dH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dH {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dH + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a2 + 1
	ia = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ia+a2<<2))) = n
n:
	dL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dL {
		goto l
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dM
	if dM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto l
bN:
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cj = 0
	a3 = m.Env.PyObject_VectorcallMethod(m, id, b+64, int32(-2147483646), cj)
	a = m.M
	if a3 == cj {
		gs = cj
		goto al
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dJ {
		goto n
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dK
	if dK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	goto n
ap:
	dI = 0
	ib = m.Env.PyList_Append(m, c, n)
	a = m.M
	if dI <= ib {
		goto n
	}
	gs = dI
	goto al
bJ:
	dN = 0
	dO = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if dN <= dO {
		dP = dO
		goto bK
	}
	k = 914
	l = dN
	goto a
aq:
	cN = o
	cO = gq
	cP = 915
	goto M
m:
	iv = m.G31
	if O == iv {
		goto ar
	}
	iw = m.G30
	if O == iw {
		goto ar
	}
	ix = m.G5
	if O != ix {
		goto bP
	}
ar:
	iy = m.G31
	d3 = base.B2i32(O == iy)
bQ:
	if d3 == 0 {
		goto o
	}
	iz = m.G1
	cm = 0
	d4 = 917
	a7 = m.Env.PyObject_Repr(m, O)
	a = m.M
	if a7 == cm {
		k = d4
		l = cm
		goto a
	}
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[137])))
	iB = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	iC = m.G17
	if iB == iC {
		ae = a7
		goto bR
	}
	d5 = Fn9299(m, a7, iA)
	a = m.M
	if d5 == 0 {
		k = d4
		l = cm
		goto a
	}
	ae = d5
bR:
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[142])))
	p = m.Env.PyUnicode_Concat(m, iE, ae)
	a = m.M
	if p != 0 {
		goto bS
	}
	gx = ae
	gy = 917
	goto ak
bM:
	dS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dS {
		goto as
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dT
	if dT != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
as:
	ip = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iq = m.G20
	if ip != iq {
		goto bT
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dU <= a5 {
		goto at
	}
	if a5 <= dU>>1 {
		goto at
	}
	dV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dV {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dV + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a5 + 1
	ir = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ir+a5<<2))) = o
p:
	dZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dZ {
		goto m
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d0
	if d0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto m
bT:
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cl = 0
	a6 = m.Env.PyObject_VectorcallMethod(m, iu, b+64, int32(-2147483646), cl)
	a = m.M
	if a6 == cl {
		gq = cl
		goto aq
	}
	dX = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dX {
		goto p
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dY
	if dY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	goto p
at:
	dW = 0
	is = m.Env.PyList_Append(m, c, o)
	a = m.M
	if dW <= is {
		goto p
	}
	gq = dW
	goto aq
bP:
	d1 = 0
	d2 = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if d1 <= d2 {
		d3 = d2
		goto bQ
	}
	k = 916
	l = d1
	goto a
au:
	bp = c
	bq = p
	br = 0
	bs = 917
	bt = gp
	goto L
o:
	iL = m.G31
	if N == iL {
		goto av
	}
	iM = m.G30
	if N == iM {
		goto av
	}
	iN = m.G5
	if N != iN {
		goto bV
	}
av:
	iO = m.G31
	eh = base.B2i32(N == iO)
bW:
	if eh == 0 {
		goto q
	}
	iP = m.G1
	co = 0
	ei = 919
	ba = m.Env.PyObject_Repr(m, N)
	a = m.M
	if ba == co {
		k = ei
		l = co
		goto a
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[137])))
	iR = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	iS = m.G17
	if iR == iS {
		af = ba
		goto bX
	}
	ej = Fn9299(m, ba, iQ)
	a = m.M
	if ej == 0 {
		k = ei
		l = co
		goto a
	}
	af = ej
bX:
	iT = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[143])))
	q = m.Env.PyUnicode_Concat(m, iU, af)
	a = m.M
	if q != 0 {
		goto bY
	}
	cK = c
	cL = af
	cM = 919
	goto aj
bS:
	d6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < d6 {
		goto aw
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = d7
	if d7 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aw:
	iF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iG = m.G20
	if iF != iG {
		goto bZ
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d8 <= a8 {
		goto ax
	}
	if a8 <= d8>>1 {
		goto ax
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d9 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = d9 + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a8 + 1
	iH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(iH+a8<<2))) = p
r:
	ed = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ed {
		goto o
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ee
	if ee != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto o
bZ:
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cn = 0
	a9 = m.Env.PyObject_VectorcallMethod(m, iK, b+64, int32(-2147483646), cn)
	a = m.M
	if a9 == cn {
		gp = cn
		goto au
	}
	eb = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eb {
		goto r
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ec
	if ec != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	goto r
ax:
	ea = 0
	iI = m.Env.PyList_Append(m, c, p)
	a = m.M
	if ea <= iI {
		goto r
	}
	gp = ea
	goto au
bV:
	ef = 0
	eg = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if ef <= eg {
		eh = eg
		goto bW
	}
	k = 918
	l = ef
	goto a
ay:
	cN = q
	cO = gn
	cP = 919
	goto M
q:
	cq = 0
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[144])))
	g = m.Env.PyUnicode_Join(m, i2, c)
	a = m.M
	if g != 0 {
		goto b1
	}
	k = 920
	l = cq
	goto a
bY:
	ek = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ek {
		goto az
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = el
	if el != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
az:
	iV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iW = m.G20
	if iV != iW {
		goto b2
	}
	em = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if em <= bb {
		goto aA
	}
	if bb <= em>>1 {
		goto aA
	}
	en = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < en {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = en + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bb + 1
	iX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(iX+bb<<2))) = q
s:
	er = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < er {
		goto q
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = es
	if es != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto q
b2:
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cp = 0
	bc = m.Env.PyObject_VectorcallMethod(m, i0, b+64, int32(-2147483646), cp)
	a = m.M
	if bc == cp {
		gn = cp
		goto ay
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ep {
		goto s
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eq
	if eq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	goto s
aA:
	eo = 0
	iY = m.Env.PyList_Append(m, c, q)
	a = m.M
	if eo <= iY {
		goto s
	}
	gn = eo
	goto ay
b1:
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < et {
		goto aB
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eu
	if eu != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aB:
	ev = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[145])))
	cr = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[146])))
	i4 = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, i3, cr, i4)
	a = m.M
	if aA == 0 {
		goto b4
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ew {
		u = aA
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ew + 1
	u = aA
aC:
	i8 = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[147])))
	i9 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(i9)+72))
	if eA == 0 {
		goto b5
	}
	ja = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, u, ez)
	a = m.M
	v = ja
b6:
	if v != 0 {
		goto b7
	}
	aB = 0
	al = aB
	am = u
	an = aB
	ao = aB
	ap = aB
	aq = 921
	ar = aB
e:
	cS = al
	cT = g
	bA = am
	cU = an
	cV = ao
	cW = ap
	cX = aq
	cY = ar
	goto bh
t:
	D = g
	E = bl
	F = bm
	G = bn
	H = bo
	goto b
aD:
	gm = 0
	bl = gk
	bm = gl
	bn = gm
	bo = gm
	goto t
N:
	gk = 921
	gl = cJ
	goto aD
b4:
	ex = m.Env.PyErr_Occurred(m)
	a = m.M
	if ex == 0 {
		goto b8
	}
	i5 = m.G11
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = m.Env.PyErr_GivenExceptionMatches(m, ex, i6)
	a = m.M
	if i7 == 0 {
		cJ = cq
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	ey = Fn8967(m, cr)
	a = m.M
	if ey == 0 {
		cJ = cq
		goto N
	}
	u = ey
	goto aC
b5:
	jb = m.Env.PyObject_GetAttr(m, u, ez)
	a = m.M
	v = jb
	goto b6
b7:
	eB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eB {
		goto aE
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eC
	if eC != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aE:
	jc = *(*int32)(unsafe.Add(a, uint32(v)+4))
	jd = m.G43
	if jc == jd {
		goto b9
	}
	aC = v
	eH = b + 68
	eI = -2147483646
	ag = 0
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jf
	eJ = 0
	bd = Fn8957(m, aC, eH, eI, eJ)
	a = m.M
	if ag == eJ {
		goto O
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eK {
		goto O
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eL
	if eL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
O:
	eM = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eM {
		goto aF
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eN
	if eN != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aF:
	if bd != 0 {
		goto cb
	}
	cJ = 0
	goto N
b9:
	cs = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(v)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < eD {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = eD + 1
cc:
	eE = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < eE {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = eE + 1
cd:
	eF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eF {
		goto aG
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eG
	if eG != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aG:
	aC = cs
	eH = b + 64
	eI = 3
	ag = ct
	goto ca
cb:
	eO = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eO {
		goto aH
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eP
	if eP != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aH:
	eQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eQ {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eQ + 1
ce:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	f = m.Env.PyObject_VectorcallMethod(m, jh, b+64, int32(-2147483647), aD)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eR {
		goto aI
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eS
	if eS != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aI:
	if f == 0 {
		gk = 923
		gl = aD
		goto aD
	}
	eT = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[145])))
	cu = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[150])))
	jj = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, ji, cu, jj)
	a = m.M
	if aE == 0 {
		goto cf
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eU {
		w = aE
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = eU + 1
	w = aE
aJ:
	jn = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[151])))
	jo = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(jo)+72))
	if eY == 0 {
		goto cg
	}
	jp = m.T0[eY].(func(*base.Module, int32, int32) int32)(m, w, eX)
	a = m.M
	x = jp
ch:
	if x != 0 {
		goto ci
	}
	bp = g
	bq = w
	br = 0
	bs = 924
	bt = f
	goto L
P:
	bl = 924
	bm = cI
	bn = 0
	bo = f
	goto t
cf:
	eV = m.Env.PyErr_Occurred(m)
	a = m.M
	if eV == 0 {
		goto cj
	}
	jk = m.G11
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = m.Env.PyErr_GivenExceptionMatches(m, eV, jl)
	a = m.M
	if jm == 0 {
		cI = aD
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cj:
	eW = Fn8967(m, cu)
	a = m.M
	if eW == 0 {
		cI = aD
		goto P
	}
	w = eW
	goto aJ
cg:
	jq = m.Env.PyObject_GetAttr(m, w, eX)
	a = m.M
	x = jq
	goto ch
ci:
	eZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eZ {
		goto aK
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e0
	if e0 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aK:
	jr = *(*int32)(unsafe.Add(a, uint32(x)+4))
	js = m.G43
	if jr == js {
		goto ck
	}
	aF = x
	e5 = b + 64 | 4
	e6 = -2147483642
	ah = 0
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	e7 = 0
	d = Fn8957(m, aF, e5, e6, e7)
	a = m.M
	if ah == e7 {
		goto Q
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < e8 {
		goto Q
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = e9
	if e9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
Q:
	fa = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fa {
		goto aL
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fb
	if fb != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aL:
	if d != 0 {
		goto cm
	}
	cI = 0
	goto P
ck:
	cv = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(x)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < e1 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = e1 + 1
cn:
	e2 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < e2 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = e2 + 1
co:
	e3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e3 {
		goto aM
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e4
	if e4 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aM:
	aF = cv
	e5 = b + 64
	e6 = 7
	ah = cw
	goto cl
cm:
	fc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fc {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fc + 1
cp:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cx
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	ai = m.Env.PyObject_VectorcallMethod(m, ju, b+64, int32(-2147483647), cx)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fd {
		goto aN
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fe
	if fe != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aN:
	if ai == 0 {
		bl = 925
		bm = cx
		bn = d
		bo = f
		goto t
	}
	e = Fn9378(m, ai, f)
	a = m.M
	if e == 0 {
		ff = 0
		as = ai
		at = g
		au = ff
		av = ff
		aw = d
		ax = 925
		ay = f
		goto B
	}
	fg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fg {
		goto aO
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fh
	if fh != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aO:
	cy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jv = m.G17
	if cy != jv {
		goto cq
	}
	fi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fi {
		j = g
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fi + 1
	j = g
aP:
	fj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jH = m.G35
	jI = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[152])))
	if fj != jH {
		goto cr
	}
	jJ = m.G5
	if bf == jJ {
		goto cs
	}
	kw = *(*float64)(unsafe.Add(a, uint32(bf)+8))
	kx = *(*float64)(unsafe.Add(a, uint32(e)+8))
	jK = m.Env.PyFloat_FromDouble(m, base.F64_mul(kw, kx))
	a = m.M
	y = jK
R:
	aG = 927
	cz = 0
	if y != 0 {
		goto ct
	}
	al = cz
	am = j
	an = 0
	ao = e
	ap = d
	aq = aG
	ar = f
	goto e
cq:
	jw = m.G36
	if cy != jw {
		goto cu
	}
	jx = m.G36
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+44))
	jz = m.T0[jy].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	be = jz
aQ:
	if be != 0 {
		j = be
		goto aP
	}
	bl = 927
	bm = e
	bn = d
	bo = f
	goto t
cu:
	jA = m.G35
	if cy == jA {
		jB = m.G35
		jC = *(*int32)(unsafe.Add(a, uint32(jB)+44))
		jD = m.T0[jC].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		be = jD
		goto aQ
	}
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[137])))
	jG = m.Env.PyObject_Format(m, g, jF)
	a = m.M
	be = jG
	goto aQ
cr:
	jM = m.G36
	if fj != jM {
		goto cv
	}
	jN = Fn9380(m, e, bf)
	a = m.M
	y = jN
	goto R
cs:
	jL = Fn9379(m, e)
	a = m.M
	y = jL
	goto R
cv:
	jO = m.Env.PyNumber_Multiply(m, e, bf)
	a = m.M
	y = jO
	goto R
ct:
	jP = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[153])))
	r = m.Env.PyObject_Format(m, y, jQ)
	a = m.M
	if r == 0 {
		al = y
		am = j
		an = 0
		ao = e
		ap = d
		aq = aG
		ar = f
		goto e
	}
	fk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fk {
		goto aR
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fl
	if fl != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aR:
	jR = m.G1
	bg = m.Env.PyObject_Repr(m, d)
	a = m.M
	if bg == 0 {
		al = cz
		am = j
		an = r
		ao = e
		ap = d
		aq = aG
		ar = f
		goto e
	}
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[137])))
	jT = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	jU = m.G17
	if jT == jU {
		J = bg
		goto cw
	}
	fm = Fn9299(m, bg, jS)
	a = m.M
	if fm == 0 {
		al = cz
		am = j
		an = r
		ao = e
		ap = d
		aq = aG
		ar = f
		goto e
	}
	J = fm
cw:
	cA = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jX
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	fn = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	jY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	jZ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	j0 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bh = 31
	cB = 25
	cC = 2
	cD = 7
	fo = *(*int32)(unsafe.Add(a, uint32(j)+16))
	fp = *(*int32)(unsafe.Add(a, uint32(J)+16))
	i = Fn9300(m, b+64, 6, jY+jZ+j0+bh, fn<<(uint(cB)%32)>>(uint(bh)%32)+int32(uint32(fn)>>(uint(cC)%32))&cD|(fo<<(uint(cB)%32)>>(uint(bh)%32)+int32(uint32(fo)>>(uint(cC)%32))&cD)|(fp<<(uint(cB)%32)>>(uint(bh)%32)+int32(uint32(fp)>>(uint(cC)%32))&cD))
	a = m.M
	if i == 0 {
		al = J
		am = j
		an = r
		ao = e
		ap = d
		aq = aG
		ar = f
		goto e
	}
	fq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fq {
		goto aS
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fr
	if fr != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aS:
	fs = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fs {
		goto aT
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ft
	if ft != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aT:
	fu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fu {
		goto aU
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fv
	if fv != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aU:
	fw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fw {
		goto aV
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fx
	if fx != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aV:
	j1 = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[157])))
	j2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(j2)+72))
	if fz == 0 {
		goto cx
	}
	j3 = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, h, fy)
	a = m.M
	R = j3
cy:
	if R != 0 {
		goto cz
	}
	D = i
	E = 928
	F = e
	G = d
	H = f
	goto b
cx:
	j4 = m.Env.PyObject_GetAttr(m, h, fy)
	a = m.M
	R = j4
	goto cy
cz:
	fA = Fn9381(m, e, R)
	a = m.M
	if !(0 <= fA) {
		bu = i
		bv = R
		bw = e
		bx = d
		by = 928
		bz = f
		goto bE
	}
	fB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fB {
		goto aW
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fC
	if fC != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aW:
	fD = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[145])))
	bi = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[146])))
	j6 = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, j5, bi, j6)
	a = m.M
	if fA == 0 {
		goto cA
	}
	if z == 0 {
		goto cB
	}
	fE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fE {
		B = z
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = fE + 1
	B = z
aX:
	kj = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[158])))
	kk = *(*int32)(unsafe.Add(a, uint32(B)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(kk)+72))
	if f2 == 0 {
		goto cC
	}
	kl = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, B, f1)
	a = m.M
	C = kl
cD:
	if C != 0 {
		goto cE
	}
	bB = i
	bC = B
	bD = e
	bE = d
	bF = 929
	bG = f
	goto bi
f:
	gj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gj {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gj + 1
cF:
	aP = d
	aQ = i
	aR = e
	aS = d
	aT = f
	goto ae
aY:
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
	goto f
cA:
	if z == 0 {
		goto cG
	}
	fH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fH {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = fH + 1
cH:
	K = z
cI:
	kd = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[147])))
	ke = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(ke)+72))
	if fL == 0 {
		goto cJ
	}
	kf = m.T0[fL].(func(*base.Module, int32, int32) int32)(m, K, fK)
	a = m.M
	A = kf
cK:
	if A != 0 {
		goto cL
	}
	as = K
	at = i
	au = 0
	av = e
	aw = d
	ax = 931
	ay = f
	goto B
cB:
	fF = m.Env.PyErr_Occurred(m)
	a = m.M
	if fF == 0 {
		goto aZ
	}
	j7 = m.G11
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = m.Env.PyErr_GivenExceptionMatches(m, fF, j8)
	a = m.M
	if j9 != 0 {
		goto cM
	}
	D = i
	E = 929
	F = e
	G = d
	H = f
	goto b
aZ:
	fG = Fn8967(m, bi)
	a = m.M
	if fG != 0 {
		B = fG
		goto aX
	}
	D = i
	E = 929
	F = e
	G = d
	H = f
	goto b
cM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aZ
cG:
	fI = m.Env.PyErr_Occurred(m)
	a = m.M
	if fI == 0 {
		goto a0
	}
	ka = m.G11
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = m.Env.PyErr_GivenExceptionMatches(m, fI, kb)
	a = m.M
	if kc != 0 {
		goto cN
	}
	D = i
	E = 931
	F = e
	G = d
	H = f
	goto b
a0:
	fJ = Fn8967(m, bi)
	a = m.M
	if fJ != 0 {
		K = fJ
		goto cI
	}
	D = i
	E = 931
	F = e
	G = d
	H = f
	goto b
cN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a0
cJ:
	kg = m.Env.PyObject_GetAttr(m, K, fK)
	a = m.M
	A = kg
	goto cK
cL:
	fM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fM {
		goto a1
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fN
	if fN != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a1:
	kh = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ki = m.G43
	if kh == ki {
		goto cO
	}
	aj = 0
	aH = A
	fS = b + 128
	fT = -2147483647
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aj
	fU = 0
	bj = Fn8957(m, aH, fS, fT, fU)
	a = m.M
	if aj == fU {
		goto S
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fV {
		goto S
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fW
	if fW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
S:
	fX = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fX {
		goto a2
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fY
	if fY != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a2:
	if bj != 0 {
		goto cQ
	}
	D = i
	E = 931
	F = e
	G = d
	H = f
	goto b
cO:
	cE = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < fO {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = fO + 1
cR:
	fP = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < fP {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = fP + 1
cS:
	fQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fQ {
		goto a3
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fR
	if fR != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a3:
	aj = cF
	aH = cE
	fS = b + 124
	fT = 2
	goto cP
cQ:
	fZ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fZ {
		goto f
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = f0
	if f0 != 0 {
		goto f
	}
	gi = bj
	goto aY
cC:
	km = m.Env.PyObject_GetAttr(m, B, f1)
	a = m.M
	C = km
	goto cD
cE:
	f3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < f3 {
		goto a4
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = f4
	if f4 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a4:
	kn = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ko = m.G43
	if kn == ko {
		goto cT
	}
	aI = C
	ak = 0
	f9 = b + 128
	ga = -2147483647
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
	gb = 0
	bk = Fn8957(m, aI, f9, ga, gb)
	a = m.M
	if ak == gb {
		goto T
	}
	gc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gc {
		goto T
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gd
	if gd != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
T:
	ge = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ge {
		goto a5
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gf
	if gf != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
a5:
	if bk != 0 {
		goto cV
	}
	D = i
	E = 929
	F = e
	G = d
	H = f
	goto b
cT:
	cG = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(C)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < f5 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = f5 + 1
cW:
	f6 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < f6 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = f6 + 1
cX:
	f7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f7 {
		goto a6
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = f8
	if f8 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a6:
	aI = cG
	ak = cH
	f9 = b + 124
	ga = 2
	goto cU
cV:
	gg = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gg {
		goto f
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gh
	if gh != 0 {
		goto f
	}
	gi = bk
	goto aY
}
func Fn12591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gC, b, ci, gD, aS, cj, bu, ck, bv, cl, bw, gE, gF, bx, cm, by int32
	var cn, aT, gG, gH, gI, bz, gJ, gK, co, bA, bB, cp, gL, cq, cr, bC int32
	var ae, af, gM, gN, gO, gP, cs, g, f, r, ct, gQ, gR, aA, cu, cv int32
	var cw, cx, cy, bD, ag, gS, bE, N, gT, cz, bF, cA, bG, cB, gU, O int32
	var P, Q, gV, cC, gW, cD, gX, gY, R, gZ, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, g0, bH, g1, aB, cN, aU, g2, g3, g4, aV, cO, cP, cQ int32
	var g5, cR, g6, g7, cS, g8, g9, ha, cT, bI, S, hb, cU, hc, cV, hd int32
	var he, T, cW, cX, bJ, cY, cZ, c0, c1, c2, hf, aW, hg, l, c3, c4 int32
	var hh, hi, hj, c5, bK, c6, c7, hk, hl, hm, c8, bL, U, hn, c9, ho int32
	var da, hp, hq, ah, db, dc, V, hr, dd, hs, de, ht, hu, ai, df, dg int32
	var dh, di, e, aX, hv, bM, W, hw, dj, bN, dk, bO, dl, hx, aj, s int32
	var t, dm, dn, hy, bP, hz, aC, do, dp, hA, hB, hC, dq, u, hD, dr int32
	var hE, ds, hF, hG, n, dt, du, hH, hI, ak, al, dv, dw, bQ, bR, dx int32
	var dy, C, X, aY, aZ, dz, aD, dA, dB, dC, dD, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, dN, hJ, dO, hK, dP, hL, aE, a0, dQ, dR, o, bS int32
	var a1, dS, dT, dU, dV, dW, dX, hM, a2, Y, D, hN, dY, hO, hP, hQ int32
	var hR, hS, bT, dZ, bU, d0, hT, d1, bV, d2, hU, hV, bW, d3, h, d4 int32
	var hW, d5, hX, d6, hY, hZ, p, aF, d7, h0, bX, h1, aG, d8, d9, h2 int32
	var h3, h4, ea, h5, i, h6, h7, h8, h9, eb, ec, ed, ee, am, ia, bY int32
	var Z, ib, ef, bZ, eg, b0, eh, ic, E, F, G, ei, ej, id, b1, ie int32
	var aH, ek, el, ig, ih, ii, em, b2, H, ij, en, ik, eo, il, im, q int32
	var b3, ep, eq, er, in, io, an, ao, es, et, b4, b5, eu, ev, I, aa int32
	var a3, a4, ip, iq, ew, aI, ex, ey, ez, eA, ir, is, it, eB, eC, eD int32
	var ap, iu, eE, iv, eF, iw, ix, iy, iz, iA, eG, eH, eI, eJ, eK, eL int32
	var eM, eN, eO, eP, v, eQ, eR, iB, iC, J, iD, eS, iE, eT, iF, iG int32
	var w, eU, eV, iH, iI, aJ, aK, eW, eX, b6, b7, eY, eZ, ab, aL, a5 int32
	var a6, iJ, iK, e0, e1, e2, iL, aM, b8, a7, e3, e4, e5, iM, iN, iO int32
	var iP, iQ, iR, aq, e6, e7, e8, e9, iS, b9, iT, iU, fa, fb, fc, x int32
	var iV, fd, iW, fe, iX, iY, ac, ff, fg, fh, fi, fj, fk, fl, fm, ca int32
	var iZ, fn, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, a8, fo, a9 int32
	var jb, ar, jc, ba, fp, fq, fr, fs, ft, fu, fv, y, fw, jd, je, fx int32
	var jf, fy, aN, fz, fA, cb, jg, jh, as, fB, fC, fD, cc, cd, ce, fE int32
	var fF, bb, bc, fG, bd, be, z, A, at, aO, ad, fH, fI, bf, fJ, fK int32
	var fL, fM, fN, fO, B, ji, jj, fP, fQ, fR, cf, fS, aP, fT, cg, fU int32
	var au, av, ch, fV, fW, fX, bg, fY, fZ, f0, f1, f2, f3, aw, bh, bi int32
	var jk, jl, bj, f4, f5, f6, f7, f8, f9, ax, K, ga, bk, gb, gc, gd int32
	var ge, gf, gg, c, d, bl, gh, gi, j, k, bm, gj, gk, bn, gl, gm int32
	var bo, gn, gp, gq, ay, az, gr, gs, L, bp, gt, gu, bq, gv, gw, aQ int32
	var br, jm, jn, jo, bs, gx, gy, bt, gz, gA, gB, aR int32
	var jp int64
	_, _, _, _ = gI, jc, jl, jo
	gC = m.G0
	b = gC - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ci = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gD
	jp = *(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jp
	if l3 == 0 {
		goto ac
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aS < 0 {
		goto i
	}
	if aS == 0 {
		goto ac
	}
	cj = l1 + l2<<2
	switch l2 {
	case 0:
		goto aT
	case 1:
		goto ad
	case 2:
		goto aU
	default:
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT + 39897
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aT + 30434
	gG = m.G10
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = m.Env.PyErr_Format(m, gH, aT+123345, b)
	a = m.M
j:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bt == 0 {
		goto p
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gz {
		goto p
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gA
	if gA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
p:
	gB = m.G1
	Fn12445(m, gB+39854, 146, gB+903)
	a = m.M
	aR = 0
k:
	m.G0 = b + 128
	return aR
i:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bs == 0 {
		goto j
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gx {
		goto j
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gy
	if gy != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	br = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = br + 39897
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = br + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = br + 30434
	jm = m.G10
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = m.Env.PyErr_Format(m, jn, br+123345, b+32)
	a = m.M
	goto i
aW:
	aQ = ae + 2
	goto f
aX:
	aQ = ae + 3
	goto f
l:
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	ct = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ct {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ct + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	aA = m.Env.PyObject_VectorcallMethod(m, gR, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aA
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cu {
		goto ae
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cv
	if cv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ae:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cw
	if aA != 0 {
		goto aZ
	}
	c = cw
	d = 151
a:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bl == 0 {
		j = c
		k = d
		goto b
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gh {
		j = c
		k = d
		goto b
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gi
	if gi != 0 {
		j = c
		k = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	j = c
	k = d
b:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bm == 0 {
		goto q
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gj {
		goto q
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gk
	if gk != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
q:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bn == 0 {
		goto r
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gl {
		goto r
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gm
	if gm != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
r:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bo == 0 {
		goto s
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gn {
		goto s
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gp
	if gp != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
s:
	gq = m.G1
	Fn12445(m, gq+39854, k, gq+903)
	a = m.M
	ay = j
	az = 0
af:
	if ay == 0 {
		L = az
		goto m
	}
	gr = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gr {
		L = az
		goto m
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gs
	if gs != 0 {
		L = az
		goto m
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	L = az
m:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bp == 0 {
		goto t
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gt {
		goto t
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gu
	if gu != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
t:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bq == 0 {
		aR = L
		goto k
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gv {
		aR = L
		goto k
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gw
	if gw != 0 {
		aR = L
		goto k
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	aR = L
	goto k
ag:
	co = (2 - l2) & 3
	if co == 0 {
		bC = l2
		goto a0
	}
	bA = l2
	bB = b + 56 + l2<<2
	cp = co
a1:
	gL = *(*int32)(unsafe.Add(a, uint32(bB)))
	if gL == 0 {
		aQ = bA
		goto f
	}
	cq = bA + 1
	cr = cp + -1
	if cr != 0 {
		bA = cq
		bB = bB + 4
		cp = cr
		goto a1
	}
	bC = cq
a0:
	if uint32(l2+1) < 3 {
		goto l
	}
	ae = bC
	af = b + 56 + bC<<2
a2:
	gM = *(*int32)(unsafe.Add(a, uint32(af)))
	if gM == 0 {
		aQ = ae
		goto f
	}
	gN = *(*int32)(unsafe.Add(a, uint32(af+4)))
	if gN != 0 {
		goto a3
	}
	aQ = ae + 1
	goto f
aT:
	bz = 0
	gJ = m.G1
	gK = Fn12564(m, l3, cj, b+96, bz, b+56, l2, aS, gJ+39897, bz)
	a = m.M
	if gK < bz {
		goto i
	}
	goto ag
ac:
	if l2 != 2 {
		goto aV
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	cm = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cm {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cm + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cn {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cn + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = by
	goto l
ad:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cl {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cl + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bv
	bw = 0
	gE = m.G1
	gF = Fn12564(m, l3, cj, b+96, bw, b+56, l2, aS, gE+39897, bw)
	a = m.M
	if gF < bw {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto ag
aU:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ck {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ck + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bu
	goto ad
a3:
	gO = *(*int32)(unsafe.Add(a, uint32(af+8)))
	if gO == 0 {
		goto aW
	}
	gP = *(*int32)(unsafe.Add(a, uint32(af+12)))
	if gP == 0 {
		goto aX
	}
	cs = ae + 4
	if cs != 2 {
		ae = cs
		af = af + 16
		goto a2
	}
	goto l
aZ:
	cx = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cx {
		goto ah
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cy
	if cy != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ah:
	bD = b + 100
	ag = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gS = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	bE = gS
a8:
	N = *(*int32)(unsafe.Add(a, uint32(bE)))
	if N == 0 {
		goto a9
	}
	gT = m.G5
	if N != gT {
		goto ba
	}
a9:
	cz = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	if cz != 0 {
		bE = cz
		goto a8
	}
	bF = 0
	O = bF
	P = bF
	Q = bF
bb:
	gV = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[162])))
	gW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if cD == 0 {
		goto bc
	}
	gX = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, f, cC)
	a = m.M
	R = gX
bd:
	if R == 0 {
		goto ai
	}
	gZ = m.Env.PyObject_DelItem(m, R, g)
	a = m.M
	if gZ < 0 {
		goto ai
	}
	cE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cE {
		goto aj
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cF
	if cF != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aj:
	if P == 0 {
		goto u
	}
	cG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cG {
		goto u
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cH
	if cH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
u:
	if O == 0 {
		goto v
	}
	cI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cI {
		goto v
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cJ
	if cJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
v:
	if Q == 0 {
		goto w
	}
	cK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cK {
		goto w
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cL
	if cL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	cM = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[163])))
	bH = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[164])))
	g1 = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, g0, bH, g1)
	a = m.M
	if aB == 0 {
		goto be
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cN {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cN + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aB
	S = aB
bg:
	hb = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[165])))
	hc = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(hc)+72))
	if cV == 0 {
		goto bh
	}
	hd = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, S, cU)
	a = m.M
	T = hd
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	if T != 0 {
		goto bj
	}
	c = 0
	d = 157
	goto a
ba:
	cA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cA {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cA + 1
bk:
	bG = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cB {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cB + 1
bl:
	gU = m.Env.PyException_GetTraceback(m, N)
	a = m.M
	O = N
	P = bG
	Q = gU
	goto bb
bc:
	gY = m.Env.PyObject_GetAttr(m, f, cC)
	a = m.M
	R = gY
	goto bd
bm:
	Fn12574(m, ag, P, O, Q)
	a = m.M
	c = aU
	d = 153
	goto a
be:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto ak
	}
	g8 = m.G11
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = m.Env.PyErr_GivenExceptionMatches(m, cS, g9)
	a = m.M
	if ha != 0 {
		goto bn
	}
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cT
	j = cT
	k = 157
	goto b
ai:
	Fn12417(m, R)
	a = m.M
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aU
	g2 = m.G54
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = Fn12573(m, ag, g3)
	a = m.M
	if g4 == aU {
		goto bm
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+88)) = cO
	if aV == cO {
		goto x
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cP {
		goto x
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = cQ
	if cQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
x:
	g5 = m.G30
	cR = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < cR {
		goto bo
	}
	g6 = m.G30
	*(*int32)(unsafe.Add(a, uint32(g6))) = cR + 1
bo:
	Fn12574(m, ag, P, O, Q)
	a = m.M
	g7 = m.G30
	L = g7
	goto m
ak:
	bI = Fn12448(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bI
	if bI != 0 {
		S = bI
		goto bg
	}
	j = 0
	k = 157
	goto b
bn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
bh:
	he = m.Env.PyObject_GetAttr(m, S, cU)
	a = m.M
	T = he
	goto bi
bj:
	cW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cW {
		goto al
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cX
	if cX != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
al:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bJ
	cY = Fn12584(m, g, T)
	a = m.M
	if !(bJ <= cY) {
		j = bJ
		k = 157
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cZ {
		goto am
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c0
	if c0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
am:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c1
	c2 = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[163])))
	aW = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[164])))
	hg = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, hf, aW, hg)
	a = m.M
	if cY == c1 {
		goto bp
	}
	if l == 0 {
		goto bq
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c3 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = c3 + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	V = l
bs:
	hr = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[166])))
	hs = *(*int32)(unsafe.Add(a, uint32(V)+4))
	de = *(*int32)(unsafe.Add(a, uint32(hs)+72))
	if de == 0 {
		goto bt
	}
	ht = m.T0[de].(func(*base.Module, int32, int32) int32)(m, V, dd)
	a = m.M
	ai = ht
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	if ai != 0 {
		goto bv
	}
	j = 0
	k = 158
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	aX = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hv = *(*int32)(unsafe.Add(a, uint32(aX)+92))
	bM = hv
bw:
	W = *(*int32)(unsafe.Add(a, uint32(bM)))
	if W == 0 {
		goto bx
	}
	hw = m.G5
	if W != hw {
		goto by
	}
bx:
	dj = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if dj != 0 {
		bM = dj
		goto bw
	}
	bN = 0
	aj = bN
	s = bN
	t = bN
bz:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dm
	dn = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[163])))
	bP = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[164])))
	hz = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, hy, bP, hz)
	a = m.M
	if aC == dm {
		goto bA
	}
	do = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < do {
		u = aC
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = do + 1
	u = aC
an:
	hD = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[164])))
	hE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(hE)+72))
	if ds == 0 {
		goto bB
	}
	hF = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, u, dr)
	a = m.M
	n = hF
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	if n == 0 {
		o = u
		goto c
	}
	dt = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dt {
		goto ao
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = du
	if du != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ao:
	hH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hI = m.G43
	if hH == hI {
		goto bD
	}
	C = 0
	X = n
	aY = bD
	aZ = -2147483646
y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	dz = 0
	aD = Fn12434(m, X, aY, aZ, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	if C == dz {
		goto z
	}
	dA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dA {
		goto z
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dB
	if dB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dC {
		goto ap
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dD
	if dD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ap:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dE
	if aD == dE {
		goto bE
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dF {
		goto aq
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dG
	if dG != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aq:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dH
	if s == dH {
		goto A
	}
	dI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dI {
		goto A
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dJ
	if dJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	if aj == 0 {
		goto B
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dK {
		goto B
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dL
	if dL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
B:
	if t == 0 {
		goto C
	}
	dM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dM {
		goto C
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dN
	if dN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	hJ = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[162])))
	hK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(hK)+72))
	if dP == 0 {
		goto bF
	}
	hL = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, f, dO)
	a = m.M
	i = hL
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	if i != 0 {
		goto bH
	}
	j = e
	k = 170
	goto b
ar:
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
	e = dh
	goto g
bp:
	if l == 0 {
		goto bI
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c6 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = c6 + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	U = l
bK:
	hn = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[167])))
	ho = *(*int32)(unsafe.Add(a, uint32(U)+4))
	da = *(*int32)(unsafe.Add(a, uint32(ho)+72))
	if da == 0 {
		goto bL
	}
	hp = m.T0[da].(func(*base.Module, int32, int32) int32)(m, U, c9)
	a = m.M
	ah = hp
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ah
	if ah != 0 {
		goto bN
	}
	c = 0
	d = 160
	goto a
bq:
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto as
	}
	hh = m.G11
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.Env.PyErr_GivenExceptionMatches(m, c4, hi)
	a = m.M
	if hj != 0 {
		goto bO
	}
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c5
	c = c5
	d = 158
	goto a
as:
	bK = Fn12448(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bK
	if bK != 0 {
		V = bK
		goto bs
	}
	c = 0
	d = 158
	goto a
bO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
bI:
	c7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c7 == 0 {
		goto at
	}
	hk = m.G11
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.Env.PyErr_GivenExceptionMatches(m, c7, hl)
	a = m.M
	if hm != 0 {
		goto bP
	}
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c8
	j = c8
	k = 160
	goto b
at:
	bL = Fn12448(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bL
	if bL != 0 {
		U = bL
		goto bK
	}
	j = 0
	k = 160
	goto b
bP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bL:
	hq = m.Env.PyObject_GetAttr(m, U, c9)
	a = m.M
	ah = hq
	goto bM
bN:
	db = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < db {
		e = ah
		goto g
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dc
	if dc != 0 {
		e = ah
		goto g
	}
	dh = ah
	di = U
	goto ar
bt:
	hu = m.Env.PyObject_GetAttr(m, V, dd)
	a = m.M
	ai = hu
	goto bu
bv:
	df = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < df {
		e = ai
		goto g
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dg
	if dg != 0 {
		e = ai
		goto g
	}
	dh = ai
	di = V
	goto ar
by:
	dk = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dk {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = dk + 1
bQ:
	bO = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < dl {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = dl + 1
bR:
	hx = m.Env.PyException_GetTraceback(m, W)
	a = m.M
	aj = W
	s = bO
	t = hx
	goto bz
h:
	ga = *(*int32)(unsafe.Add(a, uint32(aX)+92))
	bk = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = aj
	if bk == 0 {
		goto D
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gb {
		goto D
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gc
	if gc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
D:
	if s == 0 {
		goto E
	}
	gd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gd {
		goto E
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ge
	if ge != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	if t == 0 {
		c = e
		d = K
		goto a
	}
	gf = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gf {
		c = e
		d = K
		goto a
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gg
	if gg != 0 {
		c = e
		d = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	c = e
	d = K
	goto a
d:
	aO = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	if A == ad {
		goto F
	}
	fH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fH {
		goto F
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fI
	if fI != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bf == 0 {
		goto G
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fJ {
		goto G
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fK
	if fK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
G:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fL
	if z == fL {
		goto H
	}
	fM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fM {
		goto H
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fN
	if fN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	fO = *(*int32)(unsafe.Add(a, uint32(aO)+92))
	B = *(*int32)(unsafe.Add(a, uint32(fO)))
	ji = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(fO))) = ji
	if B == 0 {
		goto bS
	}
	jj = m.G5
	if B != jj {
		goto bT
	}
bS:
	fP = 0
	if B == fP {
		goto I
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fQ {
		goto I
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fR
	if fR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	fU = 0
	au = fU
	av = fU
	ch = fP
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	Fn12582(m, aO, b+92, b+88, b+84)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fV {
		goto au
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fW
	if fW != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
au:
	fX = *(*int32)(unsafe.Add(a, uint32(aO)+92))
	bg = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = ch
	if bg == 0 {
		goto J
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fY {
		goto J
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fZ
	if fZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
J:
	if av == 0 {
		goto K
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < f0 {
		goto K
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = f1
	if f1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
K:
	if au == 0 {
		goto L
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < f2 {
		goto L
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = f3
	if f3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
L:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bi == 0 {
		goto av
	}
	jk = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	if jk == aw {
		goto av
	}
	jl = m.Env.PyException_SetTraceback(m, bi, aw)
	a = m.M
av:
	bj = *(*int32)(unsafe.Add(a, uint32(aO)+88))
	*(*int32)(unsafe.Add(a, uint32(aO)+88)) = bi
	if bj == 0 {
		goto M
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < f4 {
		goto M
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = f5
	if f5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
M:
	if bh == 0 {
		goto N
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < f6 {
		goto N
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = f7
	if f7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
N:
	if aw == 0 {
		goto O
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < f8 {
		goto O
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = f9
	if f9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
O:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	K = at
	goto h
n:
	z = 0
	A = bd
	at = be
	goto d
P:
	iV = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[168])))
	iW = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(iW)+72))
	if fe == 0 {
		goto bV
	}
	iX = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, x, fd)
	a = m.M
	ac = iX
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ac
	if ac != 0 {
		goto bX
	}
	z = p
	A = x
	at = aF
	goto d
bF:
	h5 = m.Env.PyObject_GetAttr(m, f, dO)
	a = m.M
	i = h5
	goto bG
c:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bS
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a1 == bS {
		goto Q
	}
	dS = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dS {
		goto Q
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dT
	if dT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
Q:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dU
	if o == dU {
		goto R
	}
	dV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dV {
		goto R
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dW
	if dW != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	dX = *(*int32)(unsafe.Add(a, uint32(aX)+88))
	hM = m.G67
	a2 = 163
	if dX == 0 {
		K = a2
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	D = *(*int32)(unsafe.Add(a, uint32(hM)))
	if Y == D {
		goto S
	}
	hN = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(hN)+84))
	if dY&67108864 == 0 {
		goto bY
	}
	hO = Fn12571(m, Y, D)
	a = m.M
	bW = hO
aw:
	if bW == 0 {
		K = a2
		goto h
	}
S:
	d3 = m.G1
	Fn12445(m, d3+39854, 163, d3+903)
	a = m.M
	Fn12582(m, aX, b+120, b+116, b+124)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+116))
	d4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d4 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = d4 + 1
bZ:
	hW = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[169])))
	hX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(hX)+72))
	if d6 == 0 {
		goto b0
	}
	hY = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, h, d5)
	a = m.M
	p = hY
b1:
	aF = 165
	if p != 0 {
		goto b2
	}
	bd = 0
	be = aF
	goto n
bA:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto ax
	}
	hA = m.G11
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_GivenExceptionMatches(m, dp, hB)
	a = m.M
	if hC != 0 {
		goto b3
	}
	o = 0
	goto c
ax:
	dq = Fn12448(m, bP)
	a = m.M
	if dq != 0 {
		u = dq
		goto an
	}
	o = 0
	goto c
b3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
bB:
	hG = m.Env.PyObject_GetAttr(m, u, dr)
	a = m.M
	n = hG
	goto bC
bD:
	ak = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dv {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dv + 1
b4:
	dw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dw {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dw + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	bQ = 3
	bR = b + 96
	dx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dx {
		C = ak
		X = al
		aY = bR
		aZ = bQ
		goto y
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dy
	if dy != 0 {
		C = ak
		X = al
		aY = bR
		aZ = bQ
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	C = ak
	X = al
	aY = bR
	aZ = bQ
	goto y
bE:
	aE = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a0 == aE {
		o = aE
		goto c
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dQ {
		o = aE
		goto c
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dR
	if dR != 0 {
		o = aE
		goto c
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	o = aE
	goto c
bY:
	hP = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+84))
	if -1 < hQ {
		goto o
	}
	if -1 < dY {
		goto o
	}
	hR = *(*int32)(unsafe.Add(a, uint32(Y)+84))
	if hR&1073741824 == 0 {
		goto o
	}
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if hS&64 == 0 {
		goto o
	}
	bT = *(*int32)(unsafe.Add(a, uint32(Y)+172))
	if bT == 0 {
		goto b6
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	if dZ < 1 {
		K = a2
		goto h
	}
	bU = bT + 16
	d0 = dZ
b7:
	hT = *(*int32)(unsafe.Add(a, uint32(bU)))
	if hT == D {
		goto S
	}
	d1 = d0 + -1
	if d1 == 0 {
		K = a2
		goto h
	}
	bU = bU + 4
	d0 = d1
	goto b7
o:
	hV = m.Env.PyErr_GivenExceptionMatches(m, Y, D)
	a = m.M
	bW = hV
	goto aw
b6:
	bV = Y
b8:
	if bV == 0 {
		goto b9
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bV)+128))
	if d2 != D {
		bV = d2
		goto b8
	}
	goto S
b9:
	hU = m.G14
	bW = base.B2i32(D == hU)
	goto aw
b0:
	hZ = m.Env.PyObject_GetAttr(m, h, d5)
	a = m.M
	p = hZ
	goto b1
b2:
	d7 = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[163])))
	bX = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[169])))
	h1 = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, h0, bX, h1)
	a = m.M
	if aG == 0 {
		goto ca
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d8 {
		x = aG
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = d8 + 1
	x = aG
	goto P
ca:
	d9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d9 == 0 {
		goto ay
	}
	h2 = m.G11
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = m.Env.PyErr_GivenExceptionMatches(m, d9, h3)
	a = m.M
	if h4 != 0 {
		goto cb
	}
	z = p
	A = 0
	at = aF
	goto d
ay:
	ea = Fn12448(m, bX)
	a = m.M
	if ea != 0 {
		x = ea
		goto P
	}
	z = p
	A = 0
	at = aF
	goto d
cb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bH:
	h6 = m.G31
	if i == h6 {
		goto az
	}
	h7 = m.G30
	if i == h7 {
		goto az
	}
	h8 = m.G5
	if i != h8 {
		goto cc
	}
az:
	h9 = m.G31
	ec = base.B2i32(i == h9)
cd:
	ed = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ed {
		goto aA
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ee
	if ee != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if ec != 0 {
		goto e
	}
	am = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ia = *(*int32)(unsafe.Add(a, uint32(am)+92))
	bY = ia
ce:
	Z = *(*int32)(unsafe.Add(a, uint32(bY)))
	if Z == 0 {
		goto cf
	}
	ib = m.G5
	if Z != ib {
		goto cg
	}
cf:
	ef = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if ef != 0 {
		bY = ef
		goto ce
	}
	bZ = 0
	E = bZ
	F = bZ
	G = bZ
ch:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ei
	ej = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[163])))
	b1 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[164])))
	ie = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, id, b1, ie)
	a = m.M
	if aH == ei {
		goto ci
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ek {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ek + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aH
	H = aH
ck:
	ij = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[170])))
	ik = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(ik)+72))
	if eo == 0 {
		goto cl
	}
	il = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, H, en)
	a = m.M
	q = il
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	if q != 0 {
		goto cn
	}
	b3 = H
aB:
	ep = 0
	eB = b3
	eC = ep
	eD = ep
co:
	Fn12417(m, eC)
	a = m.M
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ap
	Fn12417(m, eD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ap
	iu = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn12417(m, iu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	Fn12417(m, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	eE = *(*int32)(unsafe.Add(a, uint32(am)+88))
	if eE == ap {
		eF = ap
		goto cp
	}
	iv = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	eF = iv
cp:
	iw = m.G67
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	iy = m.G25
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = Fn12481(m, eF, iz, ix)
	a = m.M
	if iA != 0 {
		goto cq
	}
	Fn12574(m, am, F, E, G)
	a = m.M
	c = e
	d = 172
	goto a
cc:
	eb = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= eb {
		ec = eb
		goto cd
	}
	c = e
	d = 170
	goto a
e:
	fa = m.G31
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < fb {
		ay = e
		az = fa
		goto af
	}
	fc = m.G31
	*(*int32)(unsafe.Add(a, uint32(fc))) = fb + 1
	ay = e
	az = fc
	goto af
cg:
	eg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eg {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = eg + 1
cr:
	b0 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < eh {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = eh + 1
cs:
	ic = m.Env.PyException_GetTraceback(m, Z)
	a = m.M
	E = Z
	F = b0
	G = ic
	goto ch
cq:
	eP = m.G1
	Fn12445(m, eP+39854, 172, eP+903)
	a = m.M
	Fn12582(m, am, b+124, b+112, b+116)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eQ {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = eQ + 1
ct:
	eR = 0
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[171])))
	J = Fn12432(m, iC)
	a = m.M
	if J == eR {
		b8 = eR
		goto aC
	}
	iD = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[172])))
	iE = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(iE)+72))
	if eT == 0 {
		goto cu
	}
	iF = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, J, eS)
	a = m.M
	w = iF
cv:
	if w != 0 {
		goto cw
	}
	b8 = J
aC:
	a7 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e3
	Fn12417(m, b8)
	a = m.M
	Fn12583(m, a7, b+84, b+88, b+92)
	a = m.M
	Fn12582(m, a7, b+72, b+76, b+80)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e4 {
		goto aD
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e5
	if e5 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aD:
	iM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	iN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	iO = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn12574(m, a7, iM, iN, iO)
	a = m.M
	iP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	iR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn12473(m, a7, iP, iQ, iR)
	a = m.M
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq
	Fn12574(m, am, F, E, G)
	a = m.M
	c = e
	d = 174
	goto a
cx:
	eG = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eG {
		goto aE
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eH
	if eH != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aE:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eI
	if F == eI {
		goto T
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eJ {
		goto T
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eK
	if eK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
T:
	if E == 0 {
		goto U
	}
	eL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eL {
		goto U
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eM
	if eM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
U:
	if G == 0 {
		goto e
	}
	eN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eN {
		goto e
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eO
	if eO != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto e
cn:
	eq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eq {
		goto aF
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = er
	if er != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	in = *(*int32)(unsafe.Add(a, uint32(q)+4))
	io = m.G43
	if in == io {
		goto cy
	}
	I = 0
	aa = q
	a3 = -2147483647
	a4 = bD
V:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iq
	ew = 0
	aI = Fn12434(m, aa, a4, a3, ew)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aI
	if I == ew {
		goto W
	}
	ex = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ex {
		goto W
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ey
	if ey != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ez = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ez {
		goto aG
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eA
	if eA != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	if aI != 0 {
		goto cx
	}
	ir = *(*int32)(unsafe.Add(a, uint32(b)+120))
	is = *(*int32)(unsafe.Add(a, uint32(b)+116))
	it = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eB = ir
	eC = it
	eD = is
	goto co
ci:
	el = m.Env.PyErr_Occurred(m)
	a = m.M
	if el == 0 {
		goto aH
	}
	ig = m.G11
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_GivenExceptionMatches(m, el, ih)
	a = m.M
	if ii != 0 {
		goto cz
	}
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = em
	b3 = em
	goto aB
aH:
	b2 = Fn12448(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b2
	if b2 != 0 {
		H = b2
		goto ck
	}
	b3 = 0
	goto aB
cz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aH
cl:
	im = m.Env.PyObject_GetAttr(m, H, en)
	a = m.M
	q = im
	goto cm
cy:
	an = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(q)+8))
	es = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < es {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = es + 1
cA:
	et = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < et {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = et + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao
	b4 = 2
	b5 = b + 96
	eu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eu {
		I = an
		aa = ao
		a3 = b4
		a4 = b5
		goto V
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ev
	if ev != 0 {
		I = an
		aa = ao
		a3 = b4
		a4 = b5
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	I = an
	aa = ao
	a3 = b4
	a4 = b5
	goto V
cC:
	e6 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < e6 {
		goto aI
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = e7
	if e7 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e8 {
		goto aJ
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e9
	if e9 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aJ:
	iS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn12417(m, iS)
	a = m.M
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b9
	iT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn12417(m, iT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b9
	iU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn12417(m, iU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
	Fn12574(m, am, F, E, G)
	a = m.M
	goto e
cu:
	iG = m.Env.PyObject_GetAttr(m, J, eS)
	a = m.M
	w = iG
	goto cv
cw:
	eU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eU {
		goto aK
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eV
	if eV != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aK:
	iH = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iI = m.G43
	if iH == iI {
		goto cD
	}
	ab = w
	aL = 0
	a5 = -2147483646
	a6 = bD
X:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iK
	e0 = Fn12434(m, ab, a6, a5, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e0
	Fn12417(m, aL)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < e1 {
		aM = e0
		goto cE
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = e2
	if e2 != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cF:
	iL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aM = iL
cE:
	if aM != 0 {
		goto cC
	}
	b8 = 0
	goto aC
cD:
	aJ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eW {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = eW + 1
cG:
	eX = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eX {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eX + 1
cH:
	b6 = 3
	b7 = b + 96
	eY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eY {
		ab = aJ
		aL = aK
		a5 = b6
		a6 = b7
		goto X
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eZ
	if eZ != 0 {
		ab = aJ
		aL = aK
		a5 = b6
		a6 = b7
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	ab = aJ
	aL = aK
	a5 = b6
	a6 = b7
	goto X
bV:
	iY = m.Env.PyObject_GetAttr(m, x, fd)
	a = m.M
	ac = iY
	goto bW
bX:
	ff = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ff {
		goto aL
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fg
	if fg != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aL:
	fh = Fn12584(m, p, ac)
	a = m.M
	if !(0 <= fh) {
		z = p
		A = 0
		at = aF
		goto d
	}
	fi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fi {
		goto aM
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fj
	if fj != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aM:
	fk = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fk {
		goto aN
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fl
	if fl != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aN:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fm
	if fh == fm {
		goto cI
	}
	ca = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iZ = m.G17
	if ca != iZ {
		goto cJ
	}
	fn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fn {
		y = g
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fn + 1
	y = g
aO:
	fw = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = jd
	je = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = je
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	fx = 166
	jf = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(y)+16))
	aN = Fn12578(m, b+96, jf+21, fy<<25>>31+int32(uint32(fy)>>2)&7)
	a = m.M
	if aN == 0 {
		bd = y
		be = fx
		goto n
	}
	fz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fz {
		goto aP
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fA
	if fA != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aP:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	jg = m.G6
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	as = Fn12434(m, jh, b+68, -2147483647, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	fB = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fB {
		goto aQ
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fC
	if fC != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aQ:
	fD = 0
	if as == fD {
		z = fD
		A = cb
		at = fx
		goto d
	}
	cc = 0
	Fn12435(m, as, cc, cc, cc)
	a = m.M
	cd = 166
	ce = b + 112
	fE = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fE {
		bb = ce
		bc = cd
		goto Y
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fF
	if fF != 0 {
		bb = ce
		bc = cd
		goto Y
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	bb = ce
	bc = cd
Y:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(bb))) = fG
	bd = fG
	be = bc
	goto n
cI:
	fo = m.Env.PyThreadState_Get(m)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	jb = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if jb == ar {
		goto cK
	}
	jc = m.Env.PyException_SetTraceback(m, h, ar)
	a = m.M
cK:
	ba = *(*int32)(unsafe.Add(a, uint32(fo)+88))
	*(*int32)(unsafe.Add(a, uint32(fo)+88)) = h
	if ba == 0 {
		goto Z
	}
	fp = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fp {
		goto Z
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fq
	if fq != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
Z:
	if a9 == 0 {
		goto aa
	}
	fr = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fr {
		goto aa
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fs
	if fs != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aa:
	if ar == 0 {
		goto ab
	}
	ft = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ft {
		goto ab
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fu
	if fu != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ab:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fv
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fv
	bb = b + 124
	bc = 168
	goto Y
cJ:
	i0 = m.G36
	if ca != i0 {
		goto cL
	}
	i1 = m.G36
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+44))
	i3 = m.T0[i2].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	a8 = i3
aR:
	if a8 != 0 {
		y = a8
		goto aO
	}
	bd = 0
	be = 166
	goto n
cL:
	i4 = m.G35
	if ca == i4 {
		i5 = m.G35
		i6 = *(*int32)(unsafe.Add(a, uint32(i5)+44))
		i7 = m.T0[i6].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		a8 = i7
		goto aR
	}
	i8 = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[177])))
	ja = m.Env.PyObject_Format(m, g, i9)
	a = m.M
	a8 = ja
	goto aR
bT:
	cf = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < fS {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = fS + 1
cM:
	aP = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if aP != 0 {
		goto cN
	}
	cg = 0
aS:
	au = cg
	av = cf
	ch = B
	goto bU
cN:
	fT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fT {
		cg = aP
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = fT + 1
	cg = aP
	goto aS
}
func Fn12642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gy, b, aG, gz, bf, bg, bY, bh, bZ, bi, b0, bj, b1, bk, b2, bl int32
	var b3, bm, gA, gB, b4, gC, b5, gD, b6, V, b7, gE, b8, gF, b9, W int32
	var gG, bn, gH, bo, gI, bp, gJ, bq, aH, ca, cb, aI, cc, br, bs, bt int32
	var cd, bu, ce, bv, cf, bw, cg, gK, ch, gL, ci, bx, gM, cj, gN, ck int32
	var aj, gO, cl, cm, gP, gQ, gR, L, v, N, gS, gT, gU, c, cn, co int32
	var q, cp, cq, cr, aJ, by, gV, gW, gX, cs, ct, gY, gZ, j, cu, cv int32
	var cw, cx, g0, g1, aK, cy, bz, cz, cA, cB, cC, cD, g2, cE, g3, cF int32
	var g4, g5, O, cG, g6, g7, g8, cH, cI, g9, cJ, ha, cK, hb, hc, cL int32
	var hd, cM, he, cN, hf, hg, cO, cP, cQ, hh, hi, P, cR, cS, hj, cT int32
	var hk, cU, hl, hm, cV, cW, cX, cY, hn, cZ, ho, c0, hp, hq, c1, hr int32
	var c2, hs, c3, ht, hu, hv, hw, c4, hx, c5, hy, c6, hz, hA, hB, hC int32
	var c7, hD, hE, w, hF, c8, hG, c9, hH, hI, k, aL, da, db, hJ, dc int32
	var hK, dd, hL, hM, X, hN, hO, bA, bB, de, df, dg, dh, di, ak, bC int32
	var dj, x, dk, dl, dm, dn, hP, do, hQ, dp, hR, hS, e, dq, dr, hT int32
	var hU, y, hV, ds, hW, dt, hX, hY, r, du, dv, hZ, h0, bD, bE, dw int32
	var dx, dy, dz, al, dA, bF, dB, l, dC, dD, h1, h2, h3, h4, dE, dF int32
	var dG, dH, h5, h6, z, h7, dI, h8, dJ, h9, ia, s, bG, dK, dL, ib int32
	var ic, bH, bI, dM, dN, dO, dP, bJ, dQ, am, dR, n, dS, dT, id, ie int32
	var ig, ih, dU, dV, dW, dX, ii, ij, A, ik, dY, il, dZ, im, in, t int32
	var d0, d1, io, ip, bK, bL, d2, d3, d4, d5, an, d6, bM, d7, o, d8 int32
	var d9, iq, ir, is, it, ea, eb, ec, ed, iu, iv, B, iw, ee, ix, ef int32
	var iy, iz, iA, iB, eg, iC, eh, iD, ei, iE, iF, iG, iH, ej, iI, ek int32
	var iJ, el, iK, iL, iM, iN, em, bN, iO, iP, aM, iQ, iR, ao, bO, en int32
	var eo, iS, ep, iT, eq, iU, iV, p, er, es, iW, et, iX, eu, iY, iZ int32
	var Y, i0, i1, bP, bQ, ev, ew, ex, ey, ez, bR, ap, eA, i2, aN, eB int32
	var eC, eD, eE, eF, eG, i3, eH, i4, eI, i5, i6, g, eJ, i7, eK, i8 int32
	var eL, i9, ja, u, eM, jb, eN, jc, eO, jd, je, Z, eP, eQ, eR, jf int32
	var jg, aO, eS, eT, eU, eV, eW, eX, eY, eZ, jh, e0, ji, e1, jj, jk int32
	var f, e2, jl, e3, jm, e4, jn, jo, C, e5, jp, e6, jq, e7, jr, js int32
	var Q, jt, e8, ju, e9, jv, jw, aa, jx, jy, aP, fa, fb, fc, fd, fe int32
	var ff, fg, fh, fi, fj, fk, fl, jz, jA, fm, jB, fn, jC, jD, h, fo int32
	var jE, jF, D, jG, fp, jH, fq, jI, jJ, ab, fr, fs, jK, jL, jM, aQ int32
	var ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, d, fE, fF, fG, fH int32
	var fI, fJ, fK, fL, fM, fN, fO, bS, ac, ad, ae, fP, fQ, bT, bU, bV int32
	var aR, af, aq, ar, as, at, au, av, fR, fS, E, F, G, H, I, J int32
	var fT, fU, aw, ax, ay, az, aA, aS, aT, aU, aV, aW, fV, fW, aB, aC int32
	var aD, aE, aX, aY, aZ, a0, fX, fY, R, S, T, fZ, f0, f1, f2, f3 int32
	var ag, U, f4, bW, ah, ai, f5, f6, i, f7, K, a1, f8, f9, a2, ga int32
	var gb, a3, gc, gd, a4, ge, gf, a5, gg, gh, a6, gi, gj, a7, a8, jN int32
	var jO, jP, a9, gk, gl, ba, gm, gn, bb, gp, gq, bc, gr, gs, bd, gt int32
	var gu, be, gv, gw, gx, aF int32
	var bX, jQ, jR, jS int64
	_, _, _ = gO, gR, jP
	gy = m.G0
	b = gy - 128
	m.G0 = b
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bX
	aG = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gz
	jQ = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jS
	if l3 == 0 {
		goto D
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bf < 0 {
		goto k
	}
	if bf == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	case 5:
		goto J
	case 6:
		goto aL
	default:
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj + 30434
	gO = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto aN
	}
	cl = aj + 6331
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cl
	if l2 < 4 {
		goto aP
	}
	cm = 6
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cm
	gP = m.G10
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = m.Env.PyErr_Format(m, gQ, aj+123345, b)
	a = m.M
f:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ba == 0 {
		goto l
	}
	gm = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gm {
		goto l
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gn
	if gn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
l:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bb == 0 {
		goto m
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gp {
		goto m
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gq
	if gq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
m:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bc == 0 {
		goto n
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gr {
		goto n
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gs
	if gs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
n:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bd == 0 {
		goto o
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gt {
		goto o
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gu
	if gu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
o:
	be = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if be == 0 {
		goto p
	}
	gv = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gv {
		goto p
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gw
	if gw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
p:
	gx = m.G1
	Fn12445(m, gx+99509, 489, gx+903)
	a = m.M
	aF = 0
g:
	m.G0 = b + 128
	return aF
k:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a9 == 0 {
		goto f
	}
	gk = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gk {
		goto f
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gl
	if gl != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a8 + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a8 + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a8 + 30434
	jN = m.G10
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = m.Env.PyErr_Format(m, jO, a8+123345, b+32)
	a = m.M
	goto k
c:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N != 0 {
		goto aR
	}
	gS = m.G1
	gT = m.G6
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	m.Env.PyErr_SetString(m, gU, gS+54851)
	a = m.M
	i = 490
b:
	f7 = m.G1
	Fn12445(m, f7+99509, i, f7+903)
	a = m.M
	K = 0
i:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a1 == 0 {
		goto q
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < f8 {
		goto q
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = f9
	if f9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a2 == 0 {
		goto r
	}
	ga = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ga {
		goto r
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gb
	if gb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
r:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a3 == 0 {
		goto s
	}
	gc = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gc {
		goto s
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gd
	if gd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
s:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a4 == 0 {
		goto t
	}
	ge = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ge {
		goto t
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gf
	if gf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a5 == 0 {
		goto u
	}
	gg = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gg {
		goto u
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gh
	if gh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
u:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a6 == 0 {
		aF = K
		goto g
	}
	gi = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gi {
		aF = K
		goto g
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gj
	if gj != 0 {
		aF = K
		goto g
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	aF = K
	goto g
D:
	bq = 0
	switch l2 + -4 {
	case 0:
		br = bq
		bs = bq
		goto K
	case 1:
		cb = bq
		goto L
	case 2:
		goto aS
	default:
		goto aM
	}
E:
	bm = 0
	gA = m.G1
	gB = Fn12564(m, l3, l1+l2<<2, b+64, bm, b+96, l2, bf, gA+103078, bm)
	a = m.M
	if gB < bm {
		goto k
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b4 != 0 {
		V = b4
		goto aT
	}
	gC = m.G5
	b5 = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < b5 {
		goto aU
	}
	gD = m.G5
	*(*int32)(unsafe.Add(a, uint32(gD))) = b5 + 1
aU:
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b6
	V = b6
aT:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if b7 != 0 {
		W = b7
		goto aV
	}
	gE = m.G5
	b8 = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < b8 {
		goto aW
	}
	gF = m.G5
	*(*int32)(unsafe.Add(a, uint32(gF))) = b8 + 1
aW:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
	W = b9
aV:
	if 3 < uint32(l2) {
		L = W
		v = V
		goto c
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if gG != 0 {
		goto aX
	}
	a7 = l2
	goto h
F:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < b3 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = b3 + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bl
	goto E
G:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < b2 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = b2 + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bk
	goto F
H:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b1 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b1 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bj
	goto G
I:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < b0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = b0 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bi
	goto H
J:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bZ {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = bZ + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bh
	goto I
aL:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bY {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = bY + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bg
	goto J
aX:
	bn = l2 + 1
	if bn == 4 {
		L = W
		v = V
		goto c
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b+96+bn<<2)))
	if gH == 0 {
		a7 = bn
		goto h
	}
	bo = l2 + 2
	if bo == 4 {
		L = W
		v = V
		goto c
	}
	gI = *(*int32)(unsafe.Add(a, uint32(b+96+bo<<2)))
	if gI == 0 {
		a7 = bo
		goto h
	}
	bp = l2 + 3
	if bp == 4 {
		L = W
		v = V
		goto c
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b+96+bp<<2)))
	if gJ == 0 {
		a7 = bp
		goto h
	}
	L = W
	v = V
	goto c
K:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cd {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cd + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ce {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ce + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cf {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cf + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	cg = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cg {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cg + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bw
	if bs != 0 {
		bx = bs
		goto a8
	}
	gK = m.G5
	ch = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < ch {
		goto a9
	}
	gL = m.G5
	*(*int32)(unsafe.Add(a, uint32(gL))) = ch + 1
a9:
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ci
	bx = ci
a8:
	if br != 0 {
		L = br
		v = bx
		goto c
	}
	gM = m.G5
	cj = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < cj {
		goto ba
	}
	gN = m.G5
	*(*int32)(unsafe.Add(a, uint32(gN))) = cj + 1
ba:
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ck
	L = ck
	v = bx
	goto c
L:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cc {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cc + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aI
	br = cb
	bs = aI
	goto K
aS:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ca {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ca + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aH
	cb = aH
	goto L
aN:
	cl = aj + 7301
	goto aO
aP:
	cm = 4
	goto aQ
aR:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cn {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cn + 1
bd:
	co = *(*int32)(unsafe.Add(a, uint32(b)+108))
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cq = b + 68
	cr = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[182])))
	by = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[183])))
	if by != gV {
		goto be
	}
	cs = 24
bf:
	ct = *(*int32)(unsafe.Add(a, uint32(aJ+cs)))
	if ct == 0 {
		goto M
	}
	gY = m.T0[ct].(func(*base.Module, int32, int32, int32, int32) int32)(m, aJ, cq, -2147483646, 0)
	a = m.M
	j = gY
bg:
	cu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cu {
		goto N
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cv
	if cv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
N:
	cw = 490
	if j == 0 {
		i = cw
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cx {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cx + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	aK = m.Env.PyObject_VectorcallMethod(m, g1, b+64, int32(-2147483646), int32(0))
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cy {
		goto v
	}
	bz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bz
	if bz != 0 {
		cA = bz
		goto bi
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cz {
		goto v
	}
	cA = cz
bi:
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cB
	if cB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if aK == 0 {
		i = cw
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cC {
		goto O
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cD
	if cD != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
O:
	g2 = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[185])))
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(g3)+72))
	if cF == 0 {
		goto bj
	}
	g4 = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, c, cE)
	a = m.M
	O = g4
bk:
	if O != 0 {
		goto bl
	}
	i = 491
	goto b
M:
	gZ = m.Env.PyObject_VectorcallDict(m, aJ, cq, int32(-2147483646), int32(0))
	a = m.M
	j = gZ
	goto bg
be:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(by)+85)))
	if gW&8 == 0 {
		goto M
	}
	gX = *(*int32)(unsafe.Add(a, uint32(by)+28))
	cs = gX
	goto bf
bj:
	g5 = m.Env.PyObject_GetAttr(m, c, cE)
	a = m.M
	O = g5
	goto bk
bl:
	cG = 0
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[186])))
	g8 = m.Env.PyObject_SetItem(m, O, g7, q)
	a = m.M
	if cG <= g8 {
		goto bm
	}
	bT = O
	bU = cG
	bV = 491
P:
	aR = 0
	af = bT
	aq = bU
	ar = aR
	as = bV
	at = aR
	au = aR
	av = aR
w:
	fR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fR {
		goto Q
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fS
	if fS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
Q:
	if ar == 0 {
		aw = aq
		ax = as
		ay = at
		az = au
		aA = av
		goto x
	}
	E = aq
	F = ar
	G = as
	H = at
	I = au
	J = av
d:
	fT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fT {
		aw = E
		ax = G
		ay = H
		az = I
		aA = J
		goto x
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fU
	if fU != 0 {
		aw = E
		ax = G
		ay = H
		az = I
		aA = J
		goto x
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	aw = E
	ax = G
	ay = H
	az = I
	aA = J
x:
	if ay == 0 {
		aB = aw
		aC = ax
		aD = az
		aE = aA
		goto y
	}
	aS = aw
	aT = ax
	aU = ay
	aV = az
	aW = aA
bn:
	fV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fV {
		aB = aS
		aC = aT
		aD = aV
		aE = aW
		goto y
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fW
	if fW != 0 {
		aB = aS
		aC = aT
		aD = aV
		aE = aW
		goto y
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	aB = aS
	aC = aT
	aD = aV
	aE = aW
y:
	if aE == 0 {
		R = aB
		S = aC
		T = aD
		goto z
	}
	aX = aB
	aY = aC
	aZ = aD
	a0 = aE
bo:
	fX = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fX {
		R = aX
		S = aY
		T = aZ
		goto z
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fY
	if fY != 0 {
		R = aX
		S = aY
		T = aZ
		goto z
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	R = aX
	S = aY
	T = aZ
z:
	if R == 0 {
		ag = S
		U = T
		goto e
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fZ {
		ag = S
		U = T
		goto e
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = f0
	if f0 != 0 {
		ag = S
		U = T
		goto e
	}
	f1 = R
	f2 = S
	f3 = T
bp:
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
	ag = f2
	U = f3
e:
	f4 = m.G1
	Fn12445(m, f4+99509, ag, f4+903)
	a = m.M
	bW = 0
	if U == bW {
		K = bW
		goto i
	}
	ah = bW
	ai = U
A:
	f5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < f5 {
		K = ah
		goto i
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = f6
	if f6 != 0 {
		K = ah
		goto i
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	K = ah
	goto i
bm:
	cH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cH {
		goto R
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cI
	if cI != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
R:
	g9 = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[187])))
	ha = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(ha)+76))
	if cK == 0 {
		goto bq
	}
	hb = m.T0[cK].(func(*base.Module, int32, int32, int32) int32)(m, c, cJ, cp)
	a = m.M
	cL = hb
br:
	if 0 <= cL {
		goto bs
	}
	i = 492
	goto b
bq:
	hc = m.Env.PyObject_SetAttr(m, c, cJ, cp)
	a = m.M
	cL = hc
	goto br
bs:
	hd = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[188])))
	he = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(he)+76))
	if cN == 0 {
		goto bt
	}
	hf = m.T0[cN].(func(*base.Module, int32, int32, int32) int32)(m, c, cM, q)
	a = m.M
	cO = hf
bu:
	if 0 <= cO {
		goto bv
	}
	i = 493
	goto b
bt:
	hg = m.Env.PyObject_SetAttr(m, c, cM, q)
	a = m.M
	cO = hg
	goto bu
bv:
	cP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cP {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cP + 1
bw:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cQ
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	P = m.Env.PyObject_VectorcallMethod(m, hi, b+64, int32(-2147483647), cQ)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cR {
		goto S
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cS
	if cS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	if P == 0 {
		i = 494
		goto b
	}
	hj = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[190])))
	hk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(hk)+76))
	if cU == 0 {
		goto bx
	}
	hl = m.T0[cU].(func(*base.Module, int32, int32, int32) int32)(m, c, cT, P)
	a = m.M
	cV = hl
by:
	cW = 0
	if cW <= cV {
		goto bz
	}
	bT = P
	bU = cW
	bV = 494
	goto P
bx:
	hm = m.Env.PyObject_SetAttr(m, c, cT, P)
	a = m.M
	cV = hm
	goto by
bz:
	cX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cX {
		goto T
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cY
	if cY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
T:
	hn = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[191])))
	ho = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(ho)+76))
	if c0 == 0 {
		goto bA
	}
	hp = m.T0[c0].(func(*base.Module, int32, int32, int32) int32)(m, c, cZ, co)
	a = m.M
	c1 = hp
bB:
	if 0 <= c1 {
		goto bC
	}
	i = 495
	goto b
bA:
	hq = m.Env.PyObject_SetAttr(m, c, cZ, co)
	a = m.M
	c1 = hq
	goto bB
bC:
	hr = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[192])))
	hs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(hs)+76))
	if c3 == 0 {
		goto bD
	}
	ht = m.G30
	hu = m.T0[c3].(func(*base.Module, int32, int32, int32) int32)(m, c, c2, ht)
	a = m.M
	c4 = hu
bE:
	if 0 <= c4 {
		goto bF
	}
	i = 496
	goto b
bD:
	hv = m.G30
	hw = m.Env.PyObject_SetAttr(m, c, c2, hv)
	a = m.M
	c4 = hw
	goto bE
bF:
	hx = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[193])))
	hy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(hy)+76))
	if c6 == 0 {
		goto bG
	}
	hz = m.G30
	hA = m.T0[c6].(func(*base.Module, int32, int32, int32) int32)(m, c, c5, hz)
	a = m.M
	c7 = hA
bH:
	if 0 <= c7 {
		goto bI
	}
	i = 497
	goto b
bG:
	hB = m.G30
	hC = m.Env.PyObject_SetAttr(m, c, c5, hB)
	a = m.M
	c7 = hC
	goto bH
bI:
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[194])))
	w = Fn12432(m, hE)
	a = m.M
	if w == 0 {
		i = 499
		goto b
	}
	hF = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[195])))
	hG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(hG)+72))
	if c9 == 0 {
		goto bJ
	}
	hH = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, w, c8)
	a = m.M
	k = hH
bK:
	if k != 0 {
		goto bL
	}
	aL = 0
	E = aL
	F = w
	G = 499
	H = aL
	I = aL
	J = aL
	goto d
bJ:
	hI = m.Env.PyObject_GetAttr(m, w, c8)
	a = m.M
	k = hI
	goto bK
bL:
	da = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < da {
		goto U
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = db
	if db != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
U:
	hJ = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[190])))
	hK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(hK)+72))
	if dd == 0 {
		goto bM
	}
	hL = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, c, dc)
	a = m.M
	X = hL
bN:
	if X != 0 {
		goto bO
	}
	ac = k
	ad = 499
	ae = 0
B:
	fP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fP {
		ag = ad
		U = ae
		goto e
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fQ
	if fQ != 0 {
		ag = ad
		U = ae
		goto e
	}
	f1 = ac
	f2 = ad
	f3 = ae
	goto bp
bM:
	hM = m.Env.PyObject_GetAttr(m, c, dc)
	a = m.M
	X = hM
	goto bN
bO:
	hN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hO = m.G43
	if hN == hO {
		goto bP
	}
	di = b + 68
	ak = k
	bC = 0
	dj = -2147483647
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	x = Fn12434(m, ak, di, dj, 0)
	a = m.M
	Fn12417(m, bC)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dk {
		goto V
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dl
	if dl != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
V:
	dm = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dm {
		goto W
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dn
	if dn != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
W:
	if x != 0 {
		goto bR
	}
	i = 499
	goto b
bP:
	bA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(k)+12))
	de = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < de {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = de + 1
bS:
	df = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < df {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = df + 1
bT:
	dg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dg {
		goto X
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dh
	if dh != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	di = b + 64
	ak = bA
	bC = bB
	dj = 2
	goto bQ
bR:
	hP = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[196])))
	hQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(hQ)+72))
	if dp == 0 {
		goto bU
	}
	hR = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, x, do)
	a = m.M
	e = hR
bV:
	if e != 0 {
		goto bW
	}
	bT = x
	bU = 0
	bV = 499
	goto P
bU:
	hS = m.Env.PyObject_GetAttr(m, x, do)
	a = m.M
	e = hS
	goto bV
bW:
	dq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dq {
		goto Y
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dr
	if dr != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	hT = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[197])))
	y = Fn12432(m, hU)
	a = m.M
	if y != 0 {
		goto bX
	}
	d = 500
a:
	fE = m.G1
	Fn12445(m, fE+99509, d, fE+903)
	a = m.M
	ah = 0
	ai = e
	goto A
Z:
	bS = 0
	E = bS
	F = fN
	G = fO
	H = bS
	I = e
	J = bS
	goto d
aa:
	af = fI
	aq = fJ
	ar = 0
	as = fK
	at = fL
	au = e
	av = fM
	goto w
ab:
	fH = 0
	aS = fH
	aT = fF
	aU = fG
	aV = e
	aW = fH
	goto bn
bX:
	hV = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[198])))
	hW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(hW)+72))
	if dt == 0 {
		goto bY
	}
	hX = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, y, ds)
	a = m.M
	r = hX
bZ:
	if r != 0 {
		goto b0
	}
	fN = y
	fO = 500
	goto Z
bY:
	hY = m.Env.PyObject_GetAttr(m, y, ds)
	a = m.M
	r = hY
	goto bZ
b0:
	du = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < du {
		goto ac
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dv
	if dv != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ac:
	hZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h0 = m.G43
	if hZ == h0 {
		goto b1
	}
	al = r
	dA = b + 68
	bF = 0
	dB = -2147483647
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	l = Fn12434(m, al, dA, dB, 0)
	a = m.M
	Fn12417(m, bF)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dC {
		goto ad
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dD
	if dD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ad:
	if l != 0 {
		goto b3
	}
	d = 500
	goto a
b1:
	bD = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dw {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dw + 1
b4:
	dx = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dx {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dx + 1
b5:
	dy = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dy {
		goto ae
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dz
	if dz != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ae:
	al = bD
	dA = b + 64
	bF = bE
	dB = 2
	goto b2
b3:
	h1 = m.G31
	if l == h1 {
		goto af
	}
	h2 = m.G30
	if l == h2 {
		goto af
	}
	h3 = m.G5
	if l != h3 {
		goto b6
	}
af:
	h4 = m.G31
	dF = base.B2i32(l == h4)
b7:
	dG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dG {
		goto ag
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dH
	if dH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ag:
	if dF != 0 {
		goto C
	}
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[197])))
	z = Fn12432(m, h6)
	a = m.M
	if z != 0 {
		goto b8
	}
	d = 501
	goto a
b6:
	dE = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= dE {
		dF = dE
		goto b7
	}
	ac = l
	ad = 500
	ae = e
	goto B
b9:
	iS = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[199])))
	iT = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(iT)+72))
	if eq == 0 {
		goto ca
	}
	iU = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, B, ep)
	a = m.M
	p = iU
cb:
	if p != 0 {
		goto cc
	}
	fN = B
	fO = 508
	goto Z
cd:
	iw = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[188])))
	ix = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(ix)+76))
	if ef == 0 {
		goto ce
	}
	iy = m.G5
	iz = m.T0[ef].(func(*base.Module, int32, int32, int32) int32)(m, c, ee, iy)
	a = m.M
	eg = iz
cf:
	if 0 <= eg {
		goto cg
	}
	d = 503
	goto a
C:
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[194])))
	B = Fn12432(m, iv)
	a = m.M
	if B != 0 {
		goto b9
	}
	d = 508
	goto a
b8:
	h7 = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[200])))
	h8 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(h8)+72))
	if dJ == 0 {
		goto ch
	}
	h9 = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, z, dI)
	a = m.M
	s = h9
ci:
	if s != 0 {
		goto cj
	}
	bG = 0
	fI = z
	fJ = bG
	fK = 501
	fL = bG
	fM = bG
	goto aa
ch:
	ia = m.Env.PyObject_GetAttr(m, z, dI)
	a = m.M
	s = ia
	goto ci
cj:
	dK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dK {
		goto ah
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dL
	if dL != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ah:
	ib = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ic = m.G43
	if ib == ic {
		goto ck
	}
	bJ = 0
	dQ = b + 68
	am = s
	dR = -2147483647
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bJ
	n = Fn12434(m, am, dQ, dR, 0)
	a = m.M
	Fn12417(m, bJ)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dS {
		goto ai
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dT
	if dT != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ai:
	if n != 0 {
		goto cm
	}
	d = 501
	goto a
ck:
	bH = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < dM {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = dM + 1
cn:
	dN = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dN {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dN + 1
co:
	dO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dO {
		goto aj
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dP
	if dP != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aj:
	bJ = bI
	dQ = b + 64
	am = bH
	dR = 2
	goto cl
cm:
	id = m.G31
	if n == id {
		goto ak
	}
	ie = m.G30
	if n == ie {
		goto ak
	}
	ig = m.G5
	if n != ig {
		goto cp
	}
ak:
	ih = m.G31
	dV = base.B2i32(n == ih)
cq:
	dW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dW {
		goto al
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dX
	if dX != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
al:
	if dV != 0 {
		goto C
	}
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[197])))
	A = Fn12432(m, ij)
	a = m.M
	if A != 0 {
		goto cr
	}
	d = 502
	goto a
cp:
	dU = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= dU {
		dV = dU
		goto cq
	}
	ac = n
	ad = 501
	ae = e
	goto B
cr:
	ik = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[201])))
	il = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(il)+72))
	if dZ == 0 {
		goto cs
	}
	im = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, A, dY)
	a = m.M
	t = im
ct:
	if t != 0 {
		goto cu
	}
	fF = 502
	fG = A
	goto ab
cs:
	in = m.Env.PyObject_GetAttr(m, A, dY)
	a = m.M
	t = in
	goto ct
cu:
	d0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d0 {
		goto am
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d1
	if d1 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
am:
	io = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ip = m.G43
	if io == ip {
		goto cv
	}
	an = t
	d6 = b + 68
	bM = 0
	d7 = -2147483647
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bM
	o = Fn12434(m, an, d6, d7, 0)
	a = m.M
	Fn12417(m, bM)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d8 {
		goto an
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = d9
	if d9 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
an:
	if o != 0 {
		goto cx
	}
	d = 502
	goto a
cv:
	bK = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < d2 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = d2 + 1
cy:
	d3 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < d3 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = d3 + 1
cz:
	d4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d4 {
		goto ao
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d5
	if d5 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ao:
	an = bK
	d6 = b + 64
	bM = bL
	d7 = 2
	goto cw
cx:
	iq = m.G31
	if o == iq {
		goto ap
	}
	ir = m.G30
	if o == ir {
		goto ap
	}
	is = m.G5
	if o != is {
		goto cA
	}
ap:
	it = m.G31
	eb = base.B2i32(o == it)
cB:
	ec = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ec {
		goto aq
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ed
	if ed != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aq:
	if eb == 0 {
		goto cd
	}
	goto C
cA:
	ea = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= ea {
		eb = ea
		goto cB
	}
	ac = o
	ad = 502
	ae = e
	goto B
ce:
	iA = m.G5
	iB = m.Env.PyObject_SetAttr(m, c, ee, iA)
	a = m.M
	eg = iB
	goto cf
cg:
	iC = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[190])))
	iD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(iD)+76))
	if ei == 0 {
		goto cC
	}
	iE = m.G5
	iF = m.T0[ei].(func(*base.Module, int32, int32, int32) int32)(m, c, eh, iE)
	a = m.M
	ej = iF
cD:
	if 0 <= ej {
		goto cE
	}
	d = 504
	goto a
cC:
	iG = m.G5
	iH = m.Env.PyObject_SetAttr(m, c, eh, iG)
	a = m.M
	ej = iH
	goto cD
cE:
	iI = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[191])))
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	el = *(*int32)(unsafe.Add(a, uint32(iJ)+76))
	if el == 0 {
		goto cF
	}
	iK = m.G5
	iL = m.T0[el].(func(*base.Module, int32, int32, int32) int32)(m, c, ek, iK)
	a = m.M
	em = iL
cG:
	if 0 <= em {
		goto cH
	}
	d = 505
	goto a
cF:
	iM = m.G5
	iN = m.Env.PyObject_SetAttr(m, c, ek, iM)
	a = m.M
	em = iN
	goto cG
cH:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bN
	iO = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iP
	aM = 506
	iQ = m.G25
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	ao = Fn12434(m, iR, b+68, -2147483647, bN)
	a = m.M
	if ao == bN {
		d = aM
		goto a
	}
	bO = 0
	Fn12435(m, ao, bO, bO, bO)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < en {
		d = aM
		goto a
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eo
	if eo != 0 {
		d = aM
		goto a
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	d = aM
	goto a
ca:
	iV = m.Env.PyObject_GetAttr(m, B, ep)
	a = m.M
	p = iV
	goto cb
cc:
	er = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < er {
		goto ar
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = es
	if es != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ar:
	iW = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[190])))
	iX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(iX)+72))
	if eu == 0 {
		goto cI
	}
	iY = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, c, et)
	a = m.M
	Y = iY
cJ:
	if Y != 0 {
		goto cK
	}
	fF = 508
	fG = p
	goto ab
cI:
	iZ = m.Env.PyObject_GetAttr(m, c, et)
	a = m.M
	Y = iZ
	goto cJ
cK:
	i0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	i1 = m.G43
	if i0 == i1 {
		goto cL
	}
	ez = b + 68
	bR = 0
	ap = p
	eA = -2147483646
cM:
	i2 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i2
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	aN = Fn12434(m, ap, ez, eA, 0)
	a = m.M
	Fn12417(m, bR)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eB {
		goto as
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eC
	if eC != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
as:
	eD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eD {
		goto at
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eE
	if eE != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
at:
	if aN != 0 {
		goto cN
	}
	d = 508
	goto a
cL:
	bP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ev {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ev + 1
cO:
	ew = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ew {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = ew + 1
cP:
	ex = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ex {
		goto au
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ey
	if ey != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
au:
	ez = b + 64
	bR = bQ
	ap = bP
	eA = 3
	goto cM
cN:
	eF = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eF {
		goto av
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eG
	if eG != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
av:
	i3 = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[187])))
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(i4)+72))
	if eI == 0 {
		goto cQ
	}
	i5 = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, c, eH)
	a = m.M
	g = i5
cR:
	if g != 0 {
		goto cS
	}
	d = 510
	goto a
cQ:
	i6 = m.Env.PyObject_GetAttr(m, c, eH)
	a = m.M
	g = i6
	goto cR
cS:
	eJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eJ {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eJ + 1
cT:
	i7 = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[191])))
	i8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(i8)+72))
	if eL == 0 {
		goto cU
	}
	i9 = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, c, eK)
	a = m.M
	u = i9
cV:
	if u != 0 {
		goto cW
	}
	eM = 0
	E = eM
	F = g
	G = 510
	H = g
	I = e
	J = eM
	goto d
cU:
	ja = m.Env.PyObject_GetAttr(m, c, eK)
	a = m.M
	u = ja
	goto cV
cW:
	jb = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[203])))
	jc = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(jc)+72))
	if eO == 0 {
		goto cX
	}
	jd = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, u, eN)
	a = m.M
	Z = jd
cY:
	if Z != 0 {
		goto cZ
	}
	eP = 0
	af = u
	aq = eP
	ar = g
	as = 510
	at = g
	au = e
	av = eP
	goto w
cX:
	je = m.Env.PyObject_GetAttr(m, u, eN)
	a = m.M
	Z = je
	goto cY
cZ:
	eQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eQ {
		goto aw
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eR
	if eR != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	jf = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	aO = m.Env.PyObject_VectorcallMethod(m, jg, b+64, int32(-2147483645), int32(0))
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eS {
		goto ax
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eT
	if eT != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ax:
	eU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eU {
		goto ay
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eV
	if eV != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ay:
	eW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eW {
		goto az
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eX
	if eX != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
az:
	if aO == 0 {
		d = 510
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eY {
		goto aA
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eZ
	if eZ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aA:
	jh = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[187])))
	ji = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(ji)+72))
	if e1 == 0 {
		goto c0
	}
	jj = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, c, e0)
	a = m.M
	f = jj
c1:
	if f != 0 {
		goto c2
	}
	d = 512
	goto a
c0:
	jk = m.Env.PyObject_GetAttr(m, c, e0)
	a = m.M
	f = jk
	goto c1
c2:
	e2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e2 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e2 + 1
c3:
	jl = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[205])))
	jm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(jm)+72))
	if e4 == 0 {
		goto c4
	}
	jn = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, c, e3)
	a = m.M
	C = jn
c5:
	e5 = 0
	if C != 0 {
		goto c6
	}
	E = e5
	F = f
	G = 512
	H = 0
	I = e
	J = f
	goto d
c4:
	jo = m.Env.PyObject_GetAttr(m, c, e3)
	a = m.M
	C = jo
	goto c5
c6:
	jp = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[190])))
	jq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(jq)+72))
	if e7 == 0 {
		goto c7
	}
	jr = m.T0[e7].(func(*base.Module, int32, int32) int32)(m, c, e6)
	a = m.M
	Q = jr
c8:
	if Q != 0 {
		goto c9
	}
	E = e5
	F = f
	G = 513
	H = C
	I = e
	J = f
	goto d
c7:
	js = m.Env.PyObject_GetAttr(m, c, e6)
	a = m.M
	Q = js
	goto c8
c9:
	jt = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[206])))
	ju = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(ju)+72))
	if e9 == 0 {
		goto da
	}
	jv = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, c, e8)
	a = m.M
	aa = jv
db:
	if aa != 0 {
		goto dc
	}
	af = Q
	aq = 0
	ar = f
	as = 513
	at = C
	au = e
	av = f
	goto w
da:
	jw = m.Env.PyObject_GetAttr(m, c, e8)
	a = m.M
	aa = jw
	goto db
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aP = m.Env.PyObject_VectorcallMethod(m, jy, b+64, int32(-2147483644), int32(0))
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fa {
		goto aB
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fb
	if fb != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aB:
	fc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fc {
		goto aC
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fd
	if fd != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aC:
	fe = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fe {
		goto aD
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ff
	if ff != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aD:
	fg = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fg {
		goto aE
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fh
	if fh != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aE:
	fi = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fi {
		goto aF
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fj
	if fj != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aF:
	if aP == 0 {
		d = 512
		goto a
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fk {
		goto aG
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fl
	if fl != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aG:
	jz = m.G5
	if v == jz {
		goto j
	}
	jA = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[187])))
	jB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(jB)+72))
	if fn == 0 {
		goto dd
	}
	jC = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, c, fm)
	a = m.M
	h = jC
de:
	if h != 0 {
		goto df
	}
	d = 516
	goto a
j:
	fB = m.G5
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < fC {
		ah = fB
		ai = e
		goto A
	}
	fD = m.G5
	*(*int32)(unsafe.Add(a, uint32(fD))) = fC + 1
	ah = fD
	ai = e
	goto A
dd:
	jD = m.Env.PyObject_GetAttr(m, c, fm)
	a = m.M
	h = jD
	goto de
df:
	fo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fo {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fo + 1
dg:
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[207])))
	D = Fn12432(m, jF)
	a = m.M
	if D == 0 {
		aX = h
		aY = 516
		aZ = e
		a0 = h
		goto bo
	}
	jG = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[208])))
	jH = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(jH)+72))
	if fq == 0 {
		goto dh
	}
	jI = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, D, fp)
	a = m.M
	ab = jI
di:
	if ab != 0 {
		goto dj
	}
	fI = D
	fJ = h
	fK = 516
	fL = 0
	fM = h
	goto aa
dh:
	jJ = m.Env.PyObject_GetAttr(m, D, fp)
	a = m.M
	ab = jJ
	goto di
dj:
	fr = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fr {
		goto aH
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fs
	if fs != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aH:
	jK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jK
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	aQ = m.Env.PyObject_VectorcallMethod(m, jM, b+64, int32(-2147483644), int32(0))
	a = m.M
	ft = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ft {
		goto aI
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fu
	if fu != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aI:
	fv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fv {
		goto aJ
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fw
	if fw != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aJ:
	fx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fx {
		goto aK
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fy
	if fy != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aK:
	if aQ == 0 {
		d = 516
		goto a
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fz {
		goto j
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fA
	if fA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto j
}
func Fn13418(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn13416(m, l0)
	return a
}
func Fn13748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hR, b, aK, hS, cI, bK, bL, cJ, bM, cK, bN, cL, bO, cM, hT, hU int32
	var cN, hV, cO, hW, cP, aL, cQ, hX, cR, hY, cS, aM, cT, hZ, cU, h0 int32
	var cV, aN, cW, aO, cX, aP, h1, bP, h2, bQ, aQ, cY, cZ, aR, c0, bR int32
	var bS, bT, c1, bU, c2, h3, c3, h4, c4, c5, h5, c6, h6, c7, c8, h7 int32
	var c9, h8, h9, aS, da, ia, an, ib, db, dc, ic, id, ie, T, x, c int32
	var aT, dd, l, bV, de, ig, ih, ii, ij, df, dg, dh, di, ik, y, dj int32
	var il, im, dk, dl, dm, dn, do, in, io, bW, dp, ip, iq, dq, dr, ir int32
	var bX, is, ao, ds, dt, it, iu, iv, du, bY, z, iw, ix, aU, aV, dv int32
	var dw, dx, dy, dz, U, dA, ap, g, dB, dC, dD, dE, dF, bZ, b0, dG int32
	var iy, iz, dH, iA, b1, dI, dJ, b2, iB, iC, iD, iE, dK, dL, dM, dN int32
	var iF, iG, iH, b3, dO, dP, b4, aq, dQ, dR, k, dS, dT, iI, dU, b5 int32
	var dV, iJ, iK, dW, dX, aW, f, dY, iL, iM, dZ, d0, d1, b6, d2, iN int32
	var d3, d4, iO, iP, iQ, d5, d6, iR, aX, b7, d7, h, d8, iS, iT, d9 int32
	var b8, iU, iV, iW, iX, ar, ea, aY, b9, eb, ec, ed, ee, iY, ca, iZ int32
	var as, ef, eg, i0, i1, i2, eh, cb, O, i3, ei, i4, ej, i5, i6, n int32
	var ek, el, em, en, i7, i8, aZ, a0, eo, ep, eq, er, es, at, et, V int32
	var eu, W, ev, ew, ex, ey, ez, eA, cc, eB, eC, X, P, eD, p, i9 int32
	var cd, Q, ja, eE, ce, eF, cf, eG, jb, a1, i, j, eH, jc, cg, jd int32
	var au, eI, eJ, je, jf, jg, ch, A, jh, eK, ji, eL, jj, jk, o, eM int32
	var eN, jl, eO, jm, eP, jn, jo, R, jp, jq, a2, ci, eQ, eR, eS, eT int32
	var Y, av, eU, eV, aw, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, a3 int32
	var e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, a4, fh, fi, a5, fj int32
	var fk, a6, fl, fm, B, cj, fn, Z, fo, aa, fp, q, d, fq, jr, ck int32
	var js, ax, fr, fs, jt, ju, jv, ft, e, jw, jx, jy, jz, fu, jA, fv int32
	var cl, fw, fx, cm, fy, jB, fz, cn, fA, jC, ay, fB, co, cp, fC, jD int32
	var fD, cq, ab, jE, jF, jG, a7, cr, fE, cs, fF, jH, fG, ct, fH, jI int32
	var fI, az, cu, jJ, a8, fJ, fK, jK, jL, a9, fL, fM, fN, fO, fP, fQ int32
	var aA, fR, jM, fS, jN, cv, jO, aB, fT, fU, jP, jQ, jR, fV, r, jS int32
	var fW, jT, fX, jU, jV, s, cw, fY, fZ, jW, jX, cx, cy, f0, f1, f2 int32
	var f3, f4, ac, aC, f5, f6, ad, f7, f8, f9, ga, cz, gb, jY, jZ, j0 int32
	var gc, gd, ge, gf, gg, j1, j2, j3, j4, ba, gh, j5, cA, j6, aD, gi int32
	var gj, j7, j8, j9, gk, t, ka, gl, kb, gm, kc, kd, u, gn, gp, gq int32
	var ke, kf, cB, cC, gr, gs, gt, gu, gv, aE, ae, gw, bb, gx, gy, gz int32
	var gA, gB, gC, bc, gD, gE, gF, bd, gG, gH, gI, be, gJ, gK, gL, bf int32
	var gM, gN, gO, gP, gQ, gR, gS, bg, bh, bi, bj, gT, aF, aG, aH, aI int32
	var gU, bk, gV, gW, gX, gY, gZ, g0, cD, cE, cF, cG, g1, g2, g3, g4 int32
	var g5, g6, bl, bm, bn, bo, bp, bq, br, g7, g8, bs, bt, C, D, E int32
	var F, g9, G, H, I, J, K, L, bu, ha, hb, v, w, af, ag, ah int32
	var ai, bv, hc, hd, bw, he, hf, hg, hh, hi, hj, hk, aj, ak, al, am int32
	var hl, hm, hn, ho, N, S, hp, hq, bx, hr, hs, by, ht, hu, bz, hv int32
	var hw, bA, hx, hy, bB, hz, hA, bC, hB, hC, hD, bD, kg, kh, ki, bE int32
	var hE, hF, bF, hG, hH, bG, hI, hJ, bH, hK, hL, bI, hM, hN, bJ, hO int32
	var hP, hQ, aJ int32
	var cH, kj, kk, kl int64
	_, _, _, _, _, _, _, _ = ib, ie, iE, iH, iQ, jL, j0, ki
	hR = m.G0
	b = hR - 208
	m.G0 = b
	cH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cH
	aK = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = hS
	kj = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kl
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto ai
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bK < 0 {
		goto q
	}
	if bK == 0 {
		goto ai
	}
	switch l2 {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	case 3:
		goto am
	case 4:
		goto bg
	default:
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 5950
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 30434
	ib = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bi
	}
	db = an + 6331
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = db
	if l2 < 2 {
		goto bk
	}
	dc = 4
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dc
	ic = m.G10
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_Format(m, id, an+123345, b)
	a = m.M
g:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bF == 0 {
		goto r
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hG {
		goto r
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hH
	if hH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
r:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bG == 0 {
		goto s
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hI {
		goto s
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hJ
	if hJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
s:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bH == 0 {
		goto t
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hK {
		goto t
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hL
	if hL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
t:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bI == 0 {
		goto u
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hM {
		goto u
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hN
	if hN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
u:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bJ == 0 {
		goto v
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hO {
		goto v
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hP
	if hP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
v:
	hQ = m.G1
	Fn13657(m, hQ+5887, 173, hQ+1762)
	a = m.M
	aJ = 0
h:
	m.G0 = b + 208
	return aJ
q:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bE == 0 {
		goto g
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hE {
		goto g
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hF
	if hF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	goto g
an:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = hD
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	bD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bD + 5950
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bD + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bD + 30434
	kg = m.G10
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ki = m.Env.PyErr_Format(m, kh, bD+123345, b+96)
	a = m.M
	goto q
i:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+164))
	l = *(*int32)(unsafe.Add(a, uint32(b)+160))
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bV
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < de {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = de + 1
bm:
	ig = m.G31
	if x == ig {
		goto ao
	}
	ih = m.G30
	if x == ih {
		goto ao
	}
	ii = m.G5
	if x != ii {
		goto bn
	}
ao:
	ij = m.G31
	dh = base.B2i32(x == ij)
bo:
	if dh != 0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l
	di = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < di {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = di + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l
	ik = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = y
	if y == 0 {
		goto br
	}
	dj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dj {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = dj + 1
bs:
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[214])))
	dk = m.Env.PyObject_VectorcallMethod(m, im, b+128, int32(-2147483646), y)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dl {
		goto ap
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dm
	if dm != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	dn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dn {
		goto aq
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = do
	if do != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	if dk != 0 {
		N = dk
		S = c
		goto j
	}
br:
	bs = 0
	bt = 214
w:
	C = c
	D = bs
	E = bt
	F = 0
a:
	g9 = 0
	G = g9
	H = g9
	I = C
	J = D
	K = E
	L = F
k:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bu == 0 {
		v = G
		w = H
		af = I
		ag = J
		ah = K
		ai = L
		goto c
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ha {
		v = G
		w = H
		af = I
		ag = J
		ah = K
		ai = L
		goto c
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hb
	if hb != 0 {
		v = G
		w = H
		af = I
		ag = J
		ah = K
		ai = L
		goto c
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	v = G
	w = H
	af = I
	ag = J
	ah = K
	ai = L
c:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bv == 0 {
		goto x
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hc {
		goto x
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hd
	if hd != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
x:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bw == 0 {
		goto y
	}
	he = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < he {
		goto y
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hf
	if hf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
y:
	if w == 0 {
		goto z
	}
	hg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hg {
		goto z
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hh
	if hh != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	if v == 0 {
		goto A
	}
	hi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hi {
		goto A
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hj
	if hj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	hk = m.G1
	Fn13657(m, hk+5887, ah, hk+1762)
	a = m.M
	aj = 0
	ak = af
	al = ag
	am = ai
ar:
	if al == 0 {
		goto B
	}
	hl = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hl {
		goto B
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hm
	if hm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
B:
	if am == 0 {
		N = aj
		S = ak
		goto j
	}
	hn = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hn {
		N = aj
		S = ak
		goto j
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ho
	if ho != 0 {
		N = aj
		S = ak
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	N = aj
	S = ak
j:
	hp = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hp {
		goto as
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hq
	if hq != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
as:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bx == 0 {
		goto C
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hr {
		goto C
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hs
	if hs != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
C:
	by = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if by == 0 {
		goto D
	}
	ht = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ht {
		goto D
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hu
	if hu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
D:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bz == 0 {
		goto E
	}
	hv = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hv {
		goto E
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hw
	if hw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
E:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bA == 0 {
		goto F
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hx {
		goto F
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hy
	if hy != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
F:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bB == 0 {
		goto G
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hz {
		goto G
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hA
	if hA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
G:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bC == 0 {
		aJ = N
		goto h
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hB {
		aJ = N
		goto h
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hC
	if hC != 0 {
		aJ = N
		goto h
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	aJ = N
	goto h
ai:
	bQ = 0
	switch l2 + -2 {
	case 0:
		bR = bQ
		bS = bQ
		goto at
	case 1:
		cZ = bQ
		goto au
	case 2:
		goto bt
	default:
		goto bh
	}
aj:
	hT = m.G1
	hU = Fn13703(m, l3, l1+l2<<2, b+128, b+160, l2, bK, hT+5950)
	a = m.M
	if hU < 0 {
		goto q
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cN != 0 {
		aL = cN
		goto bu
	}
	hV = m.G31
	cO = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < cO {
		goto bv
	}
	hW = m.G31
	*(*int32)(unsafe.Add(a, uint32(hW))) = cO + 1
bv:
	cP = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cP
	aL = cP
bu:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cQ != 0 {
		aM = cQ
		goto bw
	}
	hX = m.G5
	cR = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < cR {
		goto bx
	}
	hY = m.G5
	*(*int32)(unsafe.Add(a, uint32(hY))) = cR + 1
bx:
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cS
	aM = cS
bw:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if cT != 0 {
		aN = cT
		goto by
	}
	hZ = m.G5
	cU = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < cU {
		goto bz
	}
	h0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h0))) = cU + 1
bz:
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cV
	aN = cV
by:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if cW != 0 {
		aP = cW
		goto bA
	}
	aO = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cX {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cX + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aO
	aP = aO
bA:
	if 1 < uint32(l2) {
		T = aN
		x = aL
		c = aM
		aT = aP
		goto i
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(b+160+l2<<2)))
	if h1 == 0 {
		hD = l2
		goto an
	}
	bP = l2 + 1
	if bP == 2 {
		T = aN
		x = aL
		c = aM
		aT = aP
		goto i
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(b+160+bP<<2)))
	if h2 == 0 {
		hD = bP
		goto an
	}
	T = aN
	x = aL
	c = aM
	aT = aP
	goto i
ak:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	cM = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cM {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cM + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bO
	goto aj
al:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cL {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cL + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bN
	goto ak
am:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cK {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cK + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bM
	goto al
bg:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cJ {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cJ + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bL
	goto am
at:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < c1 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = c1 + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < c2 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = c2 + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bU
	if bR != 0 {
		c5 = bR
		goto bI
	}
	h3 = m.G31
	c3 = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < c3 {
		goto bJ
	}
	h4 = m.G31
	*(*int32)(unsafe.Add(a, uint32(h4))) = c3 + 1
bJ:
	c4 = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c4
	c5 = c4
bI:
	if bS != 0 {
		c8 = bS
		goto bK
	}
	h5 = m.G5
	c6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < c6 {
		goto bL
	}
	h6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h6))) = c6 + 1
bL:
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c7
	c8 = c7
bK:
	h7 = m.G5
	c9 = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < c9 {
		goto bM
	}
	h8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h8))) = c9 + 1
bM:
	h9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h9
	aS = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	da = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < da {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = da + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aS
	ia = m.G5
	T = ia
	x = c5
	c = c8
	aT = aS
	goto i
au:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < c0 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = c0 + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aR
	bR = aR
	bS = cZ
	goto at
bt:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cY {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cY + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aQ
	cZ = aQ
	goto au
bi:
	db = an + 7301
	goto bj
bk:
	dc = 2
	goto bl
bn:
	df = 0
	dg = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if df <= dg {
		dh = dg
		goto bo
	}
	bs = df
	bt = 213
	goto w
bp:
	in = m.G5
	if T != in {
		goto bQ
	}
	io = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[215])))
	dp = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dp {
		f = bW
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = dp + 1
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[215])))
	f = iq
av:
	dY = m.G5
	if c == dY {
		X = dY
		P = 0
		goto aw
	}
	iL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iM = m.G36
	if iL != iM {
		goto bR
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if dZ <= 1073741823 {
		goto bS
	}
	h = c
H:
	d8 = 0
	iS = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[216])))
	d9 = Fn13749(m, h, iT)
	a = m.M
	if d8 <= d9 {
		goto bT
	}
	C = h
	D = f
	E = 221
	F = d8
	goto a
ax:
	g7 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < g7 {
		G = bl
		H = bm
		I = bo
		J = bp
		K = bq
		L = br
		goto k
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = g8
	if g8 != 0 {
		G = bl
		H = bm
		I = bo
		J = bp
		K = bq
		L = br
		goto k
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	G = bl
	H = bm
	I = bo
	J = bp
	K = bq
	L = br
	goto k
ay:
	g6 = 0
	bl = g6
	bm = g6
	bn = g1
	bo = g2
	bp = g3
	bq = g4
	br = g5
	goto ax
I:
	g1 = g
	g2 = c
	g3 = cF
	g4 = cG
	g5 = 0
	goto ay
J:
	C = h
	D = f
	E = cD
	F = cE
	goto a
aw:
	eD = b + 132
l:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	i9 = *(*int32)(unsafe.Add(a, uint32(p)+92))
	cd = i9
bU:
	Q = *(*int32)(unsafe.Add(a, uint32(cd)))
	if Q == 0 {
		goto bV
	}
	ja = m.G5
	if Q != ja {
		goto bW
	}
bV:
	eE = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	if eE != 0 {
		cd = eE
		goto bU
	}
	ce = 0
	a1 = ce
	i = ce
	j = ce
bX:
	eH = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[217])))
	cg = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[218])))
	jd = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, jc, cg, jd)
	a = m.M
	if au == 0 {
		goto bY
	}
	eI = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eI {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = eI + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = au
	A = au
b0:
	jh = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[219])))
	ji = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(ji)+72))
	if eL == 0 {
		goto b1
	}
	jj = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, A, eK)
	a = m.M
	o = jj
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = o
	if o == 0 {
		a4 = A
		goto az
	}
	eM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eM {
		goto aA
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eN
	if eN != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aA:
	jl = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[220])))
	jm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(jm)+72))
	if eP == 0 {
		goto b3
	}
	jn = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, l, eO)
	a = m.M
	R = jn
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = R
	if R == 0 {
		goto b
	}
	jp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jq = m.G43
	if jp == jq {
		goto b5
	}
	Y = 0
	av = o
	eU = -2147483645
	eV = b + 128 | 4
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Y
	aw = Fn13652(m, av, eV, eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aw
	if Y == 0 {
		goto K
	}
	eW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eW {
		goto K
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eX
	if eX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
K:
	eY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eY {
		goto aB
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eZ
	if eZ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e0 {
		goto aC
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e1
	if e1 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aC:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e2
	if aw == e2 {
		goto b7
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < e3 {
		goto aD
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = e4
	if e4 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aD:
	e5 = *(*int32)(unsafe.Add(a, uint32(p)+92))
	a3 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = a1
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e6
	if a3 == e6 {
		goto L
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < e7 {
		goto L
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = e8
	if e8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
L:
	if i == 0 {
		goto M
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e9 {
		goto M
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fa
	if fa != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	if j == 0 {
		goto N
	}
	fb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fb {
		goto N
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fc
	if fc != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	fd = m.G5
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < fe {
		aj = fd
		ak = X
		al = f
		am = P
		goto ar
	}
	ff = m.G5
	*(*int32)(unsafe.Add(a, uint32(ff))) = fe + 1
	aj = ff
	ak = X
	al = f
	am = P
	goto ar
aE:
	if 1073741823 < b7 {
		h = aX
		goto H
	}
	d7 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d7
	if d7 != 0 {
		h = aX
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = aX
	goto H
bR:
	d6 = m.Env.PyNumber_Long(m, c)
	a = m.M
	if d6 != 0 {
		goto b8
	}
	bs = f
	bt = 220
	goto w
bS:
	d5 = dZ + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d5
	aX = c
	b7 = d5
	goto aE
b9:
	d0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d0 {
		goto aF
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d1
	if d1 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aF:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b6
	d2 = 218
	iN = Fn13711(m)
	a = m.M
	if iN == b6 {
		goto ca
	}
	C = c
	D = 0
	E = d2
	F = b6
	goto a
bQ:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dq
	dr = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[217])))
	bX = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[221])))
	is = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, ir, bX, is)
	a = m.M
	if ao == dq {
		goto cb
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ds {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = ds + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ao
	z = ao
cd:
	iw = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ix = m.G43
	if iw == ix {
		goto ce
	}
	dz = -2147483647
	U = 0
	dA = b + 132
	ap = z
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = U
	g = Fn13652(m, ap, dA, dz)
	a = m.M
	if U == 0 {
		goto O
	}
	dB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dB {
		goto O
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dC
	if dC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
O:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dE {
		goto aG
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dF
	if dF != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	if g != 0 {
		goto cg
	}
	bZ = dD
aH:
	b0 = 0
	v = bZ
	w = b0
	af = c
	ag = b0
	ah = 218
	ai = b0
	goto c
cg:
	dG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iy = m.G21
	if dG == iy {
		goto ch
	}
	iz = m.G20
	if dG != iz {
		goto ci
	}
	dH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dH != 1 {
		b2 = dH
		goto aI
	}
	iA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(iA)))
	dI = *(*int32)(unsafe.Add(a, uint32(b1)))
	if dI <= 1073741823 {
		dP = dI
		b4 = b1
		goto aJ
	}
	aq = b1
aK:
	dQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dQ {
		aW = aq
		goto P
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dR
	if dR != 0 {
		aW = aq
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aW = aq
P:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	f = aW
	goto av
cb:
	dt = m.Env.PyErr_Occurred(m)
	a = m.M
	if dt == 0 {
		goto aL
	}
	it = m.G11
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = m.Env.PyErr_GivenExceptionMatches(m, dt, iu)
	a = m.M
	if iv != 0 {
		goto cj
	}
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = du
	bZ = du
	goto aH
aL:
	bY = Fn13659(m, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bY
	if bY != 0 {
		z = bY
		goto cd
	}
	bZ = 0
	goto aH
cj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aL
ce:
	aU = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dv {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dv + 1
ck:
	dw = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dw {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = dw + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aV
	dx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dx {
		goto aM
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dy
	if dy != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aM:
	dz = 2
	U = aU
	dA = b + 128
	ap = aV
	goto cf
cm:
	dS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dS {
		goto aN
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dT
	if dT != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aN:
	iI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(iI)+112))
	b5 = m.T0[dU].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b5
	if b5 == 0 {
		goto b9
	}
	dV = 0
	iJ = m.T0[dU].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	iK = Fn13710(m, iJ, 1)
	a = m.M
	if dV <= iK {
		goto cn
	}
	C = c
	D = 0
	E = 218
	F = dV
	goto a
aO:
	cF = 0
	cG = 218
	goto I
ci:
	k = m.Env.PyObject_GetIter(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = k
	if k != 0 {
		goto cm
	}
	goto aO
aJ:
	*(*int32)(unsafe.Add(a, uint32(b4))) = dP + 1
	aq = b4
	goto aK
co:
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dO = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741824 <= dO {
		aq = b3
		goto aK
	}
	dP = dO
	b4 = b3
	goto aJ
aI:
	if b2 < 2 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	iB = m.G1
	iC = m.G25
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_Format(m, iD, iB+123429, b+48)
	a = m.M
	goto aO
ch:
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dJ == 1 {
		goto co
	}
	b2 = dJ
	goto aI
cp:
	dK = 0
	dL = 218
	if b2 < dK {
		cF = dK
		cG = dL
		goto I
	}
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dM
	dN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dN + 30434
	iF = m.G25
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_Format(m, iG, dN+59554, b+64)
	a = m.M
	cF = dM
	cG = dL
	goto I
cn:
	dW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dW {
		goto aP
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dX
	if dX != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	aW = b5
	goto P
ca:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d3
	d4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d4 + 30434
	iO = m.G25
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = m.Env.PyErr_Format(m, iP, d4+59554, b+80)
	a = m.M
	bs = d3
	bt = d2
	goto w
b8:
	iR = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = d6
	b7 = iR
	goto aE
bT:
	if d9 == 0 {
		goto cq
	}
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b8
	iU = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = iV
	iW = m.G25
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	ar = Fn13652(m, iX, b+132, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b8
	if ar != 0 {
		goto cr
	}
	ea = 0
	v = b8
	w = ea
	af = h
	ag = f
	ah = 222
	ai = ea
	goto c
cq:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ed
	ee = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[217])))
	ca = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[223])))
	iZ = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, iY, ca, iZ)
	a = m.M
	if as == ed {
		goto cs
	}
	ef = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ef {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ef + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = as
	O = as
cu:
	i3 = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[224])))
	i4 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(i4)+72))
	if ej == 0 {
		goto cv
	}
	i5 = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, O, ei)
	a = m.M
	n = i5
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = n
	ek = 223
	if n != 0 {
		goto cx
	}
	el = ek
cy:
	C = h
	D = f
	E = el
	F = 0
	goto a
cr:
	aY = 0
	Fn13719(m, ar, aY)
	a = m.M
	b9 = 222
	eb = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eb {
		cD = b9
		cE = aY
		goto J
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ec
	if ec != 0 {
		cD = b9
		cE = aY
		goto J
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	C = h
	D = f
	E = b9
	F = aY
	goto a
cx:
	em = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < em {
		goto aQ
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = en
	if en != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	i7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	i8 = m.G43
	if i7 == i8 {
		goto cz
	}
	es = -2147483648
	at = n
	et = b + 132
	V = 0
cA:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = V
	W = Fn13652(m, at, et, es)
	a = m.M
	if V == eu {
		goto Q
	}
	ev = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ev {
		goto Q
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ew
	if ew != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Q:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ey {
		goto aR
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ez
	if ez != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aR:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eA
	if W == eA {
		cD = ek
		cE = ex
		goto J
	}
	cc = Fn13750(m, W, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cc
	if cc != 0 {
		goto cB
	}
	g1 = W
	g2 = h
	g3 = f
	g4 = 223
	g5 = 0
	goto ay
cs:
	eg = m.Env.PyErr_Occurred(m)
	a = m.M
	if eg == 0 {
		goto aS
	}
	i0 = m.G11
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_GivenExceptionMatches(m, eg, i1)
	a = m.M
	if i2 != 0 {
		goto cC
	}
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eh
	C = h
	D = f
	E = 223
	F = eh
	goto a
aS:
	cb = Fn13659(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cb
	if cb != 0 {
		O = cb
		goto cu
	}
	el = 223
	goto cy
cC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aS
cv:
	i6 = m.Env.PyObject_GetAttr(m, O, ei)
	a = m.M
	n = i6
	goto cw
cz:
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eo {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eo + 1
cD:
	ep = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ep {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = ep + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a0
	eq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eq {
		goto aT
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = er
	if er != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aT:
	es = 1
	at = a0
	et = b + 128
	V = aZ
	goto cA
cB:
	eB = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eB {
		goto aU
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eC
	if eC != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	X = h
	P = cc
	goto aw
m:
	gU = *(*int32)(unsafe.Add(a, uint32(p)+92))
	bk = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = a1
	if bk == 0 {
		goto R
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gV {
		goto R
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gW
	if gW != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
R:
	if i == 0 {
		goto S
	}
	gX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gX {
		goto S
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gY
	if gY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	if j == 0 {
		goto T
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gZ {
		goto T
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = g0
	if g0 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	if aH == 0 {
		G = aF
		H = aG
		I = X
		J = f
		K = aI
		L = P
		goto k
	}
	bl = aF
	bm = aG
	bn = aH
	bo = X
	bp = f
	bq = aI
	br = P
	goto ax
n:
	gT = 0
	aF = bi
	aG = gT
	aH = gT
	aI = bj
	goto m
aV:
	bi = 0
	bj = 227
	goto n
o:
	aF = bg
	aG = 0
	aH = aA
	aI = bh
	goto m
aW:
	bg = 0
	bh = 228
	goto o
cF:
	bg = 0
	bh = 230
	goto o
bW:
	eF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eF {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = eF + 1
cG:
	cf = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < eG {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = eG + 1
cH:
	jb = m.Env.PyException_GetTraceback(m, Q)
	a = m.M
	a1 = Q
	i = cf
	j = jb
	goto bX
b:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if a5 == 0 {
		goto U
	}
	fj = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fj {
		goto U
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fk
	if fk != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
U:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if a6 == 0 {
		goto V
	}
	fl = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fl {
		goto V
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fm
	if fm != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
V:
	B = *(*int32)(unsafe.Add(a, uint32(p)+88))
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = B
	if B != 0 {
		goto cI
	}
	fn = 0
	q = fn
	d = fn
W:
	fq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[217])))
	ck = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[225])))
	js = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, jr, ck, js)
	a = m.M
	if ax == 0 {
		goto cJ
	}
	fr = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fr {
		e = ax
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = fr + 1
	e = ax
aX:
	if d == e {
		a8 = 1
		goto p
	}
	jw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+84))
	if -1 < jx {
		goto X
	}
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if jy&64 == 0 {
		goto X
	}
	jz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(jz)+84))
	if -1 < fu {
		goto aY
	}
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if jA&64 == 0 {
		goto aY
	}
	fv = 1
	if d == e {
		ay = fv
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if cl == 0 {
		goto cK
	}
	fw = 0
	fx = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	if fx < 1 {
		ay = fw
		goto d
	}
	cm = cl + 16
	fy = fx
cL:
	jB = *(*int32)(unsafe.Add(a, uint32(cm)))
	if jB == e {
		goto cM
	}
	fz = fy + -1
	if fz == 0 {
		ay = fw
		goto d
	}
	cm = cm + 4
	fy = fz
	goto cL
bY:
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ == 0 {
		goto cN
	}
	je = m.G11
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = m.Env.PyErr_GivenExceptionMatches(m, eJ, jf)
	a = m.M
	if jg == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cN:
	ch = Fn13659(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ch
	if ch == 0 {
		goto b
	}
	A = ch
	goto b0
b1:
	jk = m.Env.PyObject_GetAttr(m, A, eK)
	a = m.M
	o = jk
	goto b2
az:
	fh = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fh {
		goto b
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fi
	if fi != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	goto b
b3:
	jo = m.Env.PyObject_GetAttr(m, l, eO)
	a = m.M
	R = jo
	goto b4
b5:
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(o)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < eQ {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = eQ + 1
cO:
	eR = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eR {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = eR + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a2
	eS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eS {
		goto aZ
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eT
	if eT != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aZ:
	Y = ci
	av = a2
	eU = 4
	eV = b + 128
	goto b6
b7:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if fg == 0 {
		goto b
	}
	a4 = fg
	goto az
cI:
	Z = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = Z
	fo = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fo {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = fo + 1
cQ:
	aa = *(*int32)(unsafe.Add(a, uint32(B)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aa
	if aa == 0 {
		q = 0
		d = Z
		goto W
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fp {
		q = aa
		d = Z
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = fp + 1
	q = aa
	d = Z
	goto W
cJ:
	fs = m.Env.PyErr_Occurred(m)
	a = m.M
	if fs == 0 {
		goto cR
	}
	jt = m.G11
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	jv = m.Env.PyErr_GivenExceptionMatches(m, fs, ju)
	a = m.M
	if jv == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cR:
	ft = Fn13659(m, ck)
	a = m.M
	if ft == 0 {
		goto aV
	}
	e = ft
	goto aX
p:
	fJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fJ {
		goto a0
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fK
	if fK != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a0:
	if B == 0 {
		goto a1
	}
	jK = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if jK == q {
		goto a1
	}
	jL = m.Env.PyException_SetTraceback(m, B, q)
	a = m.M
a1:
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = B
	if a9 == 0 {
		goto Y
	}
	fL = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fL {
		goto Y
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fM
	if fM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
Y:
	if d == 0 {
		goto Z
	}
	fN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fN {
		goto Z
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fO
	if fO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Z:
	if q == 0 {
		goto aa
	}
	fP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fP {
		goto aa
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fQ
	if fQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aa:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aA
	if a8 != 0 {
		goto cS
	}
	bg = 0
	bh = 226
	goto o
X:
	jJ = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	a8 = jJ
	goto p
aY:
	if fu&67108864 == 0 {
		goto X
	}
	co = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= co {
		goto cT
	}
	cu = 0
a2:
	a8 = cu
	goto p
a3:
	a8 = fB
	goto p
d:
	fB = ay
	goto a3
cK:
	cn = d
cU:
	if cn == 0 {
		goto cV
	}
	fA = *(*int32)(unsafe.Add(a, uint32(cn)+128))
	if fA != e {
		cn = fA
		goto cU
	}
	ay = fv
	goto d
cM:
	fB = 1
	goto a3
cV:
	jC = m.G14
	ay = base.B2i32(e == jC)
	goto d
cT:
	cp = e + 16
	fC = co
cW:
	jD = *(*int32)(unsafe.Add(a, uint32(cp)))
	if d == jD {
		goto cX
	}
	fD = fC + -1
	if fD != 0 {
		cp = cp + 4
		fC = fD
		goto cW
	}
	cq = 0
cY:
	ab = *(*int32)(unsafe.Add(a, uint32(e+16+cq<<2)))
	jE = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+84))
	if -1 < jF {
		goto e
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+87)))
	if jG&64 == 0 {
		goto e
	}
	a7 = 1
	if d == ab {
		az = a7
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if cr == 0 {
		goto cZ
	}
	fE = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	if fE < 1 {
		goto e
	}
	cs = cr + 16
	fF = fE
c0:
	jH = *(*int32)(unsafe.Add(a, uint32(cs)))
	if jH == ab {
		az = a7
		goto f
	}
	fG = fF + -1
	if fG == 0 {
		goto e
	}
	cs = cs + 4
	fF = fG
	goto c0
cX:
	cu = 1
	goto a2
f:
	cu = az
	goto a2
c1:
	az = 0
	goto f
e:
	fI = cq + 1
	if fI != co {
		cq = fI
		goto cY
	}
	goto c1
cZ:
	ct = d
c2:
	if ct == 0 {
		goto c3
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ct)+128))
	if fH != ab {
		ct = fH
		goto c2
	}
	az = a7
	goto f
c3:
	jI = m.G14
	if ab == jI {
		az = a7
		goto f
	}
	goto e
cS:
	fR = m.G1
	Fn13657(m, fR+5887, 226, fR+1762)
	a = m.M
	Fn13733(m, p, b+204, b+200, b+196)
	a = m.M
	jM = m.G5
	if X == jM {
		goto a4
	}
	fS = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[217])))
	cv = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[223])))
	jO = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, jN, cv, jO)
	a = m.M
	if aB == 0 {
		goto c4
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fT {
		r = aB
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = fT + 1
	r = aB
a5:
	jS = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[224])))
	jT = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(jT)+72))
	if fX == 0 {
		goto c5
	}
	jU = m.T0[fX].(func(*base.Module, int32, int32) int32)(m, r, fW)
	a = m.M
	s = jU
c6:
	cw = 228
	if s == 0 {
		bg = r
		bh = cw
		goto o
	}
	fY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fY {
		goto a6
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fZ
	if fZ != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a6:
	jW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	jX = m.G43
	if jW == jX {
		goto c7
	}
	f4 = -2147483648
	ac = 0
	aC = s
	f5 = eD
c8:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f6
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ac
	ad = Fn13652(m, aC, f5, f4)
	a = m.M
	if ac == f6 {
		goto ab
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < f7 {
		goto ab
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = f8
	if f8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ab:
	f9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < f9 {
		goto a7
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ga
	if ga != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
a7:
	cz = 0
	if ad == cz {
		bi = cz
		bj = cw
		goto n
	}
	if P != 0 {
		goto c9
	}
	gb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gb + 86205
	jY = m.G27
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = m.Env.PyErr_Format(m, jZ, gb+11168, b+32)
	a = m.M
	ge = cz
da:
	aF = ge
	aG = 0
	aH = ad
	aI = cw
	goto m
a4:
	gh = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[217])))
	cA = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[223])))
	j6 = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, j5, cA, j6)
	a = m.M
	if aD == 0 {
		goto db
	}
	gi = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gi {
		t = aD
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = gi + 1
	t = aD
a8:
	ka = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[226])))
	kb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(kb)+72))
	if gm == 0 {
		goto dc
	}
	kc = m.T0[gm].(func(*base.Module, int32, int32) int32)(m, t, gl)
	a = m.M
	u = kc
dd:
	gn = 230
	if u != 0 {
		goto de
	}
	aF = 0
	aG = t
	aH = aA
	aI = gn
	goto m
c4:
	fU = m.Env.PyErr_Occurred(m)
	a = m.M
	if fU == 0 {
		goto df
	}
	jP = m.G11
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = m.Env.PyErr_GivenExceptionMatches(m, fU, jQ)
	a = m.M
	if jR == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
df:
	fV = Fn13659(m, cv)
	a = m.M
	if fV == 0 {
		goto aW
	}
	r = fV
	goto a5
c5:
	jV = m.Env.PyObject_GetAttr(m, r, fW)
	a = m.M
	s = jV
	goto c6
c7:
	cx = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(s)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < f0 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = f0 + 1
dg:
	f1 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < f1 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = f1 + 1
dh:
	f2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f2 {
		goto a9
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = f3
	if f3 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a9:
	f4 = 1
	ac = cy
	aC = cx
	f5 = b + 128
	goto c8
di:
	gf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gf {
		goto ba
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gg
	if gg != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ba:
	if gd == 0 {
		goto a4
	}
	j1 = m.Env.PyThreadState_Get(m)
	a = m.M
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn13715(m, j1, j2, j3, j4)
	a = m.M
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ba
	bi = ba
	bj = 229
	goto n
c9:
	gc = 0
	gd = Fn13751(m, ad, P)
	a = m.M
	if gc <= gd {
		goto di
	}
	ge = gc
	goto da
bb:
	goto cF
db:
	gj = m.Env.PyErr_Occurred(m)
	a = m.M
	if gj == 0 {
		goto dj
	}
	j7 = m.G11
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = m.Env.PyErr_GivenExceptionMatches(m, gj, j8)
	a = m.M
	if j9 == 0 {
		goto bb
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dj:
	gk = Fn13659(m, cA)
	a = m.M
	if gk == 0 {
		goto bb
	}
	t = gk
	goto a8
dc:
	kd = m.Env.PyObject_GetAttr(m, t, gl)
	a = m.M
	u = kd
	goto dd
de:
	gp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gp {
		goto bc
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gq
	if gq != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bc:
	ke = *(*int32)(unsafe.Add(a, uint32(u)+4))
	kf = m.G43
	if ke == kf {
		goto dk
	}
	gv = -2147483647
	aE = u
	ae = 0
	gw = eD
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ae
	bb = Fn13652(m, aE, gw, gv)
	a = m.M
	if ae == 0 {
		goto ac
	}
	gx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gx {
		goto ac
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gy
	if gy != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ac:
	gz = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gz {
		goto bd
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gA
	if gA != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bd:
	if bb != 0 {
		goto dm
	}
	bi = 0
	bj = gn
	goto n
dk:
	cB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(u)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < gr {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = gr + 1
dn:
	gs = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < gs {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = gs + 1
do:
	gt = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gt {
		goto be
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gu
	if gu != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
be:
	gv = 2
	aE = cB
	ae = cC
	gw = b + 128
	goto dl
dm:
	gB = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gB {
		goto bf
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gC
	if gC != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bf:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bc == 0 {
		goto ad
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gD {
		goto ad
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gE
	if gE != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ad:
	gF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gF
	bd = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bd == gF {
		goto ae
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gG {
		goto ae
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gH
	if gH != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ae:
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gI
	be = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if be == gI {
		goto af
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gJ {
		goto af
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gK
	if gK != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
af:
	gL = *(*int32)(unsafe.Add(a, uint32(p)+92))
	bf = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = a1
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gM
	if bf == gM {
		goto ag
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gN {
		goto ag
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gO
	if gO != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ag:
	if i == 0 {
		goto ah
	}
	gP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gP {
		goto ah
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gQ
	if gQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ah:
	if j == 0 {
		goto l
	}
	gR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gR {
		goto l
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gS
	if gS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto l
}
