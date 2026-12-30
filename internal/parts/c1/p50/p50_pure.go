//go:build !arm64 && !amd64

package p50

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p49"
	"unsafe"
)

func Fn3267(m *base.Module, l0 int32) int32 {
	a := m.M
	var fW, d, fX, bU, fY, fZ, f0, bV, bW, aS, a8, bX, bY, bZ, b0, b1 int32
	var b2, a9, f1, f2, f3, f4, ba, b3, bb, b4, f5, b5, bc, f6, b6, f7 int32
	var b7, b8, b9, ca, cb, cc, cd, bd, k, ar, ce, cf, be, f8, f9, W int32
	var aT, F, ga, gb, cg, ch, gc, ci, cj, bf, as, gd, ge, bg, aU, bh int32
	var bi, aV, aW, bj, bk, aX, bl, gf, gg, ck, cl, aY, gh, aZ, cm, cn int32
	var gi, co, cp, bm, a0, cq, gj, cr, cs, bn, bo, ct, cu, cv, cw, cx int32
	var bp, bq, gk, gl, gm, cy, q, gn, cz, gp, cA, at, gq, cB, gr, cC int32
	var gs, cD, gt, cE, gu, gv, cF, au, cG, cH, cI, cJ, gw, gx, cK, gy int32
	var gz, br, gA, cL, gB, gC, gD, bs, gE, gF, gG, gH, bt, gI, gJ, cM int32
	var gK, gL, gM, gN, gO, gP, gQ, gR, n, gS, h, gT, gU, gV, gW, gX int32
	var gY, gZ, g0, g1, g2, g3, g4, g5, X, cN, cO, g6, g7, g8, cP, cQ int32
	var bu, g9, ha, Y, cR, hb, hc, hd, cS, cT, bv, he, hf, Z, cU, hg int32
	var hh, hi, cV, cW, bw, hj, hk, aa, cX, hl, hm, hn, cY, cZ, bx, ho int32
	var hp, ab, c0, hq, hr, hs, c1, c2, a1, ht, hu, ac, c3, hv, hw, hx int32
	var c4, c5, c6, hy, hz, G, c7, hA, c8, ad, hB, hC, hD, c9, da, db int32
	var dc, dd, hE, hF, H, de, hG, hH, ae, df, hI, hJ, hK, dg, dh, di int32
	var dj, dk, hL, hM, I, dl, hN, dm, af, hO, hP, hQ, dn, do, dp, dq int32
	var a2, hR, hS, hT, hU, l, by, dr, ds, ag, dt, ah, hV, hW, hX, du int32
	var dv, ai, hY, hZ, h0, dw, dx, aj, h1, h2, h3, dy, dz, dA, dB, bz int32
	var h4, h5, h6, h7, bA, h8, h9, ia, ib, bB, ic, id, ie, ig, bC, ih int32
	var ii, ij, ik, bD, il, im, in, io, ip, iq, r, ir, dC, is, dD, it int32
	var iu, ak, dE, dF, iv, iw, al, dG, dH, dI, dJ, ix, iy, iz, dK, dL int32
	var iA, iB, s, iC, dM, iD, dN, iE, iF, am, dO, dP, iG, iH, an, dQ int32
	var dR, dS, dT, iI, iJ, iK, dU, dV, av, iL, iM, iN, iO, J, iP, dW int32
	var dX, iQ, iR, iS, dY, dZ, aw, iT, iU, iV, iW, K, iX, d0, d1, iY int32
	var iZ, i0, d2, d3, ax, i1, i2, i3, i4, t, i5, i6, bE, d4, d5, d6 int32
	var i7, i8, i9, d7, d8, ay, ja, jb, jc, jd, L, je, d9, ea, jf, jg int32
	var jh, eb, ec, az, ji, jj, jk, jl, N, jm, ed, ee, jn, jo, jp, ef int32
	var eg, eh, jq, jr, js, jt, o, bF, ei, ju, jv, jw, jx, aA, jy, jz int32
	var jA, jB, u, jC, aB, ej, jD, jE, jF, ek, el, aC, jG, jH, jI, jJ int32
	var O, jK, em, jL, jM, jN, en, eo, aD, jO, jP, jQ, jR, P, jS, ep int32
	var jT, jU, jV, eq, er, aE, jW, jX, jY, jZ, Q, j0, es, j1, j2, j3 int32
	var et, eu, aF, j4, j5, j6, j7, R, j8, ev, j9, ka, kb, ew, ex, aG int32
	var kc, kd, ke, kf, v, kg, kh, bG, ey, ez, ki, kj, kk, eA, eB, aH int32
	var kl, km, kn, ko, w, kp, kq, bH, eC, eD, kr, ks, kt, eE, eF, aI int32
	var ku, kv, kw, kx, x, ky, kz, bI, eG, eH, kA, kB, kC, eI, eJ, aJ int32
	var kD, kE, kF, kG, S, kH, eK, kI, kJ, kK, eL, eM, p, eN, kL, kM int32
	var kN, kO, aK, kP, kQ, kR, kS, y, kT, aL, eO, eP, kU, kV, kW, eQ int32
	var eR, aM, kX, kY, kZ, k0, T, k1, eS, eT, k2, k3, k4, eU, eV, aN int32
	var k5, k6, k7, k8, U, k9, eW, eX, la, lb, lc, eY, eZ, aO, ld, le int32
	var lf, lg, z, lh, li, bJ, e0, e1, e2, lj, lk, ll, e3, e4, lm, ln int32
	var A, lo, e5, lp, e6, lq, lr, B, e7, e8, e9, ls, lt, C, lu, fa int32
	var lv, fb, lw, lx, ao, fc, fd, ly, lz, ap, fe, ff, fg, fh, fi, fj int32
	var lA, lB, lC, fk, fl, aP, lD, lE, lF, lG, V, lH, fm, fn, lI, lJ int32
	var lK, fo, fp, aQ, lL, lM, lN, lO, D, lP, lQ, bK, fq, fr, fs, lR int32
	var lS, lT, ft, fu, aR, lU, lV, lW, lX, E, lY, lZ, bL, fv, fw, fx int32
	var l1, l2, l3, fy, fz, aq, fA, fB, l4, l5, l6, fC, fD, i, j, fE int32
	var fF, a3, f, e, g, fG, fH, bM, bN, bO, bP, a4, fI, fJ, a5, a6 int32
	var fK, fL, fM, l7, l8, l9, bQ, bR, fN, fO, fP, fQ, b, c, ma, fR int32
	var mb, mc, bS, fS, a7, md, fT, fU, me, mf, mg, mh, mi, mj, fV, bT int32
	var mk int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = f5, iP, iX, i5, je, jm, jC, jK, jS, j0, j8, kg, kp, ky, kH, kT
	_, _, _, _, _, _ = k1, k9, lh, lH, lP, lY
	fW = m.G0
	d = fW - 256
	m.G0 = d
	fX = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[0])))
	if bU == 0 {
		goto as
	}
	if bU != l0 {
		goto at
	}
	bT = 0
j:
	m.G0 = d + 256
	return bT
as:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bV {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bV + 1
au:
	bW = m.G1
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[0]))) = l0
	aS = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[1]))) = aS
	a8 = 0
	if aS != 0 {
		goto av
	}
	b = a8
	c = 1
a:
	ma = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[0])))
	if fR == 0 {
		goto aw
	}
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[1])))
	if b^1|base.B2i32(mc == 0) != 0 {
		a7 = fR
		goto ax
	}
	bS = m.G1
	Fn3282(m, bS+20016, c, bS+1950)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[0])))
	if fS == 0 {
		goto e
	}
	a7 = fS
ax:
	md = m.G1
	*(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[0]))) = 0
	fT = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fT {
		goto e
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fU
	if fU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
e:
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[0])))
	if mj != 0 {
		goto ay
	}
	fV = -1
az:
	bT = fV
	goto j
at:
	fY = m.G1
	fZ = m.G6
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	m.Env.PyErr_SetString(m, f0, fY+93652)
	a = m.M
	bT = -1
	goto j
av:
	bX = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bX {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bX + 1
aA:
	bY = m.G1
	bZ = m.Env.PyImport_AddModuleRef(m, bY+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[2]))) = bZ
	if bZ == 0 {
		b = a8
		c = 1
		goto a
	}
	b0 = m.G1
	b1 = m.Env.PyImport_AddModuleRef(m, b0+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[3]))) = b1
	if b1 == 0 {
		b = a8
		c = 1
		goto a
	}
	b2 = 0
	a9 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[0])))
	f2 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[2])))
	f3 = m.Env.PyObject_SetAttrString(m, f1, a9+79331, f2)
	a = m.M
	if !(b2 <= f3) {
		b = b2
		c = 1
		goto a
	}
	f4 = m.G7
	ba = *(*int32)(unsafe.Add(a, uint32(f4)))
	if ba&-65536 == 51314688 {
		goto aB
	}
	b3 = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(ba) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(ba)>>(uint(b3)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bb + 20021
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bb + 50919
	b4 = d + 48
	f5 = m.Env.PyOS_snprintf(m, b4, int32(200), bb+70480, d+b3)
	a = m.M
	b5 = 1
	bc = 0
	f6 = m.Env.PyErr_WarnEx(m, bc, b4, b5)
	a = m.M
	if f6 < bc {
		b = bc
		c = b5
		goto a
	}
aB:
	b6 = 0
	f7 = m.G1
	b7 = m.Env.PyTuple_New(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[4]))) = b7
	if b7 == 0 {
		b = b6
		c = 1
		goto a
	}
	b8 = 0
	b9 = m.G1
	ca = m.Env.PyBytes_FromStringAndSize(m, b9+99017, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[5]))) = ca
	if ca == 0 {
		b = b8
		c = 1
		goto a
	}
	cb = 0
	cc = m.G1
	cd = m.Env.PyUnicode_FromStringAndSize(m, cc+99017, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[6]))) = cd
	if cd == 0 {
		b = cb
		c = 1
		goto a
	}
	bd = 0
	k = m.Env.PyBytes_FromStringAndSize(m, bd, int32(4058))
	a = m.M
	if k == bd {
		b = bd
		c = 1
		goto a
	}
	ar = k + 16
	ce = 0
	cf = ce
	be = ce
aC:
	f8 = m.G1
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(f8+266336+be))))
	W = cf
	aT = f9 | 65280
	F = be + 1
aD:
	if aT&1 == 0 {
		goto aE
	}
	ga = m.G1
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(ga+266336+F))))
	*(*uint8)(unsafe.Add(a, uint32(ar+W))) = uint8(gb)
	cg = 1
	aV = W + cg
	aW = F + cg
aF:
	if 4058 <= uint32(aV) {
		goto aG
	}
	if aT&512 == 0 {
		cf = aV
		be = aW
		goto aC
	}
	W = aV
	aT = int32(uint32(aT) >> 1)
	F = aW
	goto aD
aG:
	if aW != 3308 {
		goto aH
	}
	bj = 0
	bk = bj
	aX = bj
	bl = bj
aI:
	gf = m.G1
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(gf+265280+aX))))
	ck = gg & 63
	cl = 0
	aY = m.Env.PyUnicode_DecodeUTF8(m, ar+bk, ck, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aY
	if aY == cl {
		aZ = aY
		goto k
	}
	if uint32(bl) < 42 {
		aZ = aY
		goto k
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aZ = gh
k:
	if aZ != 0 {
		goto aJ
	}
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cm {
		goto l
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cn
	if cn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	b = 0
	c = 1
	goto a
aE:
	ch = F + 2
	gc = m.G1
	ci = gc + 266336 + F
	cj = int32(*(*int8)(unsafe.Add(a, uint32(ci))))
	bf = cj & 255
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ci+1))))
	if cj <= -1 {
		goto aK
	}
	bg = ch
	aU = as
	bh = bf
m:
	bi = aU + 3
	if bi == 0 {
		goto aL
	}
	base.MemoryCopy(m, ar+W, ar+(W-(bh+aU))+-3, bi)
aL:
	aV = bi + W
	aW = bg
	goto aF
aK:
	if !(base.I32_extend8_s(as) < 0) {
		bg = ch
		aU = as & 31
		bh = as<<2&384 + bf
		goto m
	}
	gd = m.G1
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(gd+266336+F+2))))
	bg = F + 3
	aU = ge
	bh = as<<7&16256 + bf
	goto m
n:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	b = fP
	c = fQ
	goto a
aH:
	l7 = m.G1
	l8 = m.G6
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	m.Env.PyErr_SetString(m, l9, l7+69012)
	a = m.M
	bQ = 0
	bR = 1
	fN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fN {
		b = bQ
		c = bR
		goto a
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fO
	if fO != 0 {
		b = bQ
		c = bR
		goto a
	}
	fP = bQ
	fQ = bR
	goto n
aM:
	bm = co
	a0 = -96
aN:
	cq = m.G1
	gj = int32(*(*uint16)(unsafe.Add(a, uint32(cq+266240+a0+96))))
	cr = gj & 511
	cs = m.Env.PyBytes_FromStringAndSize(m, ar+bm, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cq+904468+a0+1324))) = cs
	if cs != 0 {
		goto aO
	}
	bn = 0
	bo = 1
	ct = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ct {
		b = bn
		c = bo
		goto a
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cu
	if cu == 0 {
		fP = bn
		fQ = bo
		goto n
	}
	b = bn
	c = bo
	goto a
aJ:
	gi = m.G1
	*(*int32)(unsafe.Add(a, uint32(gi+904468+aX+280))) = aZ
	co = bk + ck
	cp = bl + 1
	if cp != 237 {
		bk = co
		aX = aX + 4
		bl = cp
		goto aI
	}
	goto aM
aP:
	cw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cw {
		goto o
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cx
	if cx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	bp = 280
aQ:
	bq = 1
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk+904468+bp)))
	gm = m.Env.PyObject_Hash(m, gl)
	a = m.M
	if gm == -1 {
		goto aR
	}
	cy = bp + 4
	if cy != 1324 {
		bp = cy
		goto aQ
	}
	q = 0
	gn = m.G1
	cz = m.Env.PyLong_FromLong(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[7]))) = cz
	if cz == q {
		b = q
		c = bq
		goto a
	}
	gp = m.G1
	cA = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[8]))) = cA
	if cA == 0 {
		b = q
		c = bq
		goto a
	}
	at = 1
	gq = m.G1
	cB = m.Env.PyLong_FromLong(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[9]))) = cB
	if cB == 0 {
		b = q
		c = at
		goto a
	}
	gr = m.G1
	cC = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[10]))) = cC
	if cC == 0 {
		b = q
		c = at
		goto a
	}
	gs = m.G1
	cD = m.Env.PyLong_FromLong(m, int32(64))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[11]))) = cD
	if cD == 0 {
		b = q
		c = at
		goto a
	}
	gt = m.G1
	cE = m.Env.PyLong_FromLong(m, int32(100))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[12]))) = cE
	if cE == 0 {
		b = q
		c = at
		goto a
	}
	gu = m.Env.PyErr_Occurred(m)
	a = m.M
	if gu != 0 {
		goto c
	}
	gv = m.G10
	*(*int32)(unsafe.Add(a, uint32(d))) = gv
	cF = 1
	au = m.Env.PyTuple_Pack(m, cF, d)
	a = m.M
	if au == 0 {
		goto aS
	}
	cG = m.G1
	cH = Fn3268(m, 0, cG+735024, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[13]))) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cI {
		cK = cH
		goto aT
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cJ
	if cJ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aU:
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[13])))
	cK = gx
aT:
	if cK != 0 {
		goto aV
	}
aS:
	gy = m.Env.PyErr_Occurred(m)
	a = m.M
	if gy != 0 {
		a3 = cF
		goto f
	}
aV:
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz != 0 {
		goto c
	}
	br = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[13])))
	cL = Fn3268(m, gA, br+735112, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[14]))) = cL
	if cL != 0 {
		goto aW
	}
	gB = m.Env.PyErr_Occurred(m)
	a = m.M
	if gB != 0 {
		goto c
	}
aW:
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[15])))
	if gD == 0 {
		goto aX
	}
	bs = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[0])))
	gF = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[16])))
	gG = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[17])))
	gH = m.Env.PyObject_SetAttr(m, gE, gF, gG)
	a = m.M
	if gH < 0 {
		goto c
	}
aX:
	bt = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bt == 0 {
		goto c
	}
	gI = m.G1
	gJ = m.Env.PyDict_GetItemString(m, bt, gI+20021)
	a = m.M
	if gJ != 0 {
		goto aY
	}
	cM = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[0])))
	gL = m.Env.PyDict_SetItemString(m, bt, cM+20021, gK)
	a = m.M
	if gL < 0 {
		goto c
	}
aY:
	gM = Fn3269(m)
	a = m.M
	if gM < 0 {
		goto c
	}
	gN = Fn3270(m)
	a = m.M
	if gN < 0 {
		goto c
	}
	gO = Fn3271(m)
	a = m.M
	if gO < 0 {
		goto c
	}
	gP = Fn3272(m)
	a = m.M
	if gP < 0 {
		goto c
	}
	gQ = Fn3273(m)
	a = m.M
	if gQ < 0 {
		goto c
	}
	gR = Fn3274(m)
	a = m.M
	if gR < 0 {
		goto c
	}
	n = 1
	gS = Fn3275(m)
	a = m.M
	if 0 <= gS {
		goto aZ
	}
	b = n
	c = 1
	goto a
aO:
	cv = a0 + 4
	if cv != 0 {
		bm = bm + cr
		a0 = cv
		goto aN
	}
	goto aP
c:
	fM = 1
	b = fM
	c = fM
	goto a
p:
	fK = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fK {
		b = n
		c = a5
		goto a
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fL
	if fL != 0 {
		b = n
		c = a5
		goto a
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	b = n
	c = a5
	goto a
q:
	fI = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fI {
		goto r
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fJ
	if fJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
r:
	if bP == 0 {
		b = n
		c = bO
		goto a
	}
	a5 = bO
	a6 = bP
	goto p
g:
	bO = bM
	bP = 0
	a4 = bN
	goto q
b:
	fG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fG {
		goto s
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fH
	if fH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if g == 0 {
		b = n
		c = f
		goto a
	}
	bM = f
	bN = g
	goto g
t:
	b = 1
	c = 43
	goto a
f:
	b = 1
	c = a3
	goto a
d:
	fE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fE {
		a3 = i
		goto f
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fF
	if fF != 0 {
		a3 = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	a3 = i
	goto f
u:
	b = 1
	c = 44
	goto a
v:
	b = 1
	c = 395
	goto a
aR:
	b = 0
	c = bq
	goto a
aZ:
	h = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = gW
	mk = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = mk
	gX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = g5
	X = Fn3276(m, d+48, 15)
	a = m.M
	if X == 0 {
		b = n
		c = 7
		goto a
	}
	cN = 0
	cO = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[1])))
	g7 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[32])))
	g8 = m.Env.PyDict_SetItem(m, g6, g7, X)
	a = m.M
	if !(cN <= g8) {
		f = 7
		e = X
		g = cN
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cP {
		goto w
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cQ
	if cQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
w:
	bu = 0
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[33])))
	Y = Fn3277(m, ha, bu, bu)
	a = m.M
	if Y == 0 {
		b = n
		c = 25
		goto a
	}
	cR = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[1])))
	hc = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[33])))
	hd = m.Env.PyDict_SetItem(m, hb, hc, Y)
	a = m.M
	if !(0 <= hd) {
		f = 25
		e = Y
		g = bu
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cS {
		goto x
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cT
	if cT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
x:
	bv = 0
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[34])))
	Z = Fn3277(m, hf, bv, bv)
	a = m.M
	if Z == 0 {
		b = n
		c = 26
		goto a
	}
	cU = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[1])))
	hh = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[34])))
	hi = m.Env.PyDict_SetItem(m, hg, hh, Z)
	a = m.M
	if !(0 <= hi) {
		f = 26
		e = Z
		g = bv
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cV {
		goto y
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cW
	if cW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	bw = 0
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[35])))
	aa = Fn3277(m, hk, bw, bw)
	a = m.M
	if aa == 0 {
		b = n
		c = 27
		goto a
	}
	cX = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[1])))
	hm = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[35])))
	hn = m.Env.PyDict_SetItem(m, hl, hm, aa)
	a = m.M
	if !(0 <= hn) {
		f = 27
		e = aa
		g = bw
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cY {
		goto z
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cZ
	if cZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
z:
	bx = 0
	ho = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[36])))
	ab = Fn3277(m, hp, bx, bx)
	a = m.M
	if ab == 0 {
		b = n
		c = 28
		goto a
	}
	c0 = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[1])))
	hr = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[36])))
	hs = m.Env.PyDict_SetItem(m, hq, hr, ab)
	a = m.M
	if !(0 <= hs) {
		f = 28
		e = ab
		g = bx
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c1 {
		goto A
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c2
	if c2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
A:
	a1 = 0
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[37])))
	ac = Fn3277(m, hu, a1, a1)
	a = m.M
	if ac == 0 {
		b = n
		c = 29
		goto a
	}
	c3 = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[1])))
	hw = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[38])))
	hx = m.Env.PyDict_SetItem(m, hv, hw, ac)
	a = m.M
	if !(0 <= hx) {
		f = 29
		e = ac
		g = a1
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c4 {
		goto B
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c5
	if c5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
B:
	c6 = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[40])))
	G = Fn3277(m, hz, d+48, 1)
	a = m.M
	if G == 0 {
		b = 1
		c = 31
		goto a
	}
	c7 = 31
	hA = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[39])))
	ad = Fn3278(m, G, c8)
	a = m.M
	if ad == 0 {
		f = c7
		e = G
		g = a1
		goto b
	}
	hB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[1])))
	hD = m.Env.PyDict_SetItem(m, hC, c8, ad)
	a = m.M
	if !(0 <= hD) {
		f = c7
		e = G
		g = ad
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c9 {
		goto C
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = da
	if da != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
C:
	db = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < db {
		goto D
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dc
	if dc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
D:
	dd = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[40])))
	H = Fn3277(m, hF, d+48, 1)
	a = m.M
	if H == 0 {
		b = 1
		c = 32
		goto a
	}
	de = 32
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[41])))
	ae = Fn3278(m, H, hH)
	a = m.M
	if ae == 0 {
		f = de
		e = H
		g = 0
		goto b
	}
	df = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[1])))
	hJ = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[42])))
	hK = m.Env.PyDict_SetItem(m, hI, hJ, ae)
	a = m.M
	if hK < 0 {
		f = de
		e = H
		g = ae
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dg {
		goto E
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dh
	if dh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
E:
	di = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < di {
		goto F
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dj
	if dj != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
F:
	dk = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[40])))
	I = Fn3277(m, hM, d+48, 1)
	a = m.M
	if I == 0 {
		b = 1
		c = 33
		goto a
	}
	dl = 33
	hN = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[26])))
	af = Fn3278(m, I, dm)
	a = m.M
	if af == 0 {
		f = dl
		e = I
		g = 0
		goto b
	}
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[1])))
	hQ = m.Env.PyDict_SetItem(m, hP, dm, af)
	a = m.M
	if hQ < 0 {
		f = dl
		e = I
		g = af
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dn {
		goto G
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = do
	if do != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
G:
	dp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dp {
		goto H
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dq
	if dq != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	a2 = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[40])))
	l = Fn3277(m, hU, d+48, 3)
	a = m.M
	if l == 0 {
		b = 1
		c = 35
		goto a
	}
	by = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[43])))
	ds = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[29])))
	ag = 35
	dt = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[28])))
	ah = Fn3278(m, l, dt)
	a = m.M
	if ah == 0 {
		f = ag
		e = l
		g = 0
		goto b
	}
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[1])))
	hX = m.Env.PyDict_SetItem(m, hW, dt, ah)
	a = m.M
	if hX < 0 {
		f = ag
		e = l
		g = ah
		goto b
	}
	du = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < du {
		goto I
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dv
	if dv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
I:
	ai = Fn3278(m, l, ds)
	a = m.M
	if ai == 0 {
		f = ag
		e = l
		g = 0
		goto b
	}
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[1])))
	h0 = m.Env.PyDict_SetItem(m, hZ, ds, ai)
	a = m.M
	if h0 < 0 {
		f = ag
		e = l
		g = ai
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dw {
		goto J
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dx
	if dx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
J:
	aj = Fn3278(m, l, dr)
	a = m.M
	if aj == 0 {
		f = ag
		e = l
		g = 0
		goto b
	}
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[1])))
	h3 = m.Env.PyDict_SetItem(m, h2, dr, aj)
	a = m.M
	if h3 < 0 {
		f = ag
		e = l
		g = aj
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dy {
		goto K
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dz
	if dz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
K:
	dA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dA {
		goto L
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dB
	if dB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	bz = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[1])))
	h5 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[44])))
	h6 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[45])))
	h7 = m.Env.PyDict_SetItem(m, h4, h5, h6)
	a = m.M
	if !(0 <= h7) {
		b = 1
		c = 37
		goto a
	}
	bA = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[1])))
	h9 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[46])))
	ia = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[47])))
	ib = m.Env.PyDict_SetItem(m, h8, h9, ia)
	a = m.M
	if !(0 <= ib) {
		b = 1
		c = 38
		goto a
	}
	bB = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[1])))
	id = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[48])))
	ie = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[47])))
	ig = m.Env.PyDict_SetItem(m, ic, id, ie)
	a = m.M
	if !(0 <= ig) {
		b = 1
		c = 39
		goto a
	}
	bC = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[1])))
	ii = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[49])))
	ij = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[50])))
	ik = m.Env.PyDict_SetItem(m, ih, ii, ij)
	a = m.M
	if !(0 <= ik) {
		b = 1
		c = 40
		goto a
	}
	bD = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[1])))
	im = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[51])))
	in = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[52])))
	io = m.Env.PyDict_SetItem(m, il, im, in)
	a = m.M
	if !(0 <= io) {
		b = 1
		c = 41
		goto a
	}
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[34])))
	r = Fn3279(m, iq)
	a = m.M
	if r == 0 {
		goto t
	}
	ir = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[53])))
	is = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(is)+72))
	if dD == 0 {
		goto a0
	}
	it = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, r, dC)
	a = m.M
	ak = it
a1:
	if ak != 0 {
		goto a2
	}
	i = 43
	j = r
	goto d
a0:
	iu = m.Env.PyObject_GetAttr(m, r, dC)
	a = m.M
	ak = iu
	goto a1
a2:
	dE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dE {
		goto M
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dF
	if dF != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = iw
	al = Fn3280(m, ak, d+52, -2147483647)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dG {
		goto N
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dH
	if dH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
N:
	if al == 0 {
		goto t
	}
	dI = 0
	dJ = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[1])))
	iy = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[55])))
	iz = m.Env.PyDict_SetItem(m, ix, iy, al)
	a = m.M
	if !(dI <= iz) {
		f = 43
		e = al
		g = dI
		goto b
	}
	dK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dK {
		goto O
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dL
	if dL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
O:
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[34])))
	s = Fn3279(m, iB)
	a = m.M
	if s == 0 {
		goto u
	}
	iC = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[53])))
	iD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(iD)+72))
	if dN == 0 {
		goto a3
	}
	iE = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, s, dM)
	a = m.M
	am = iE
a4:
	if am != 0 {
		goto a5
	}
	bM = 44
	bN = s
	goto g
a3:
	iF = m.Env.PyObject_GetAttr(m, s, dM)
	a = m.M
	am = iF
	goto a4
a5:
	dO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dO {
		goto P
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dP
	if dP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = iH
	an = Fn3280(m, am, d+52, -2147483647)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dQ {
		goto Q
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dR
	if dR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Q:
	if an == 0 {
		goto u
	}
	dS = 0
	dT = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[1])))
	iJ = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[57])))
	iK = m.Env.PyDict_SetItem(m, iI, iJ, an)
	a = m.M
	if !(dS <= iK) {
		f = 44
		e = an
		g = dS
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dU {
		goto R
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dV
	if dV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
R:
	av = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[58])))
	iM = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[59])))
	iN = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[1])))
	iO = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[60])))
	J = Fn3281(m, av+734688, iL, iM, iN, iO)
	a = m.M
	if J == 0 {
		b = 1
		c = 47
		goto a
	}
	iP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	dW = 0
	dX = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[1])))
	iR = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[58])))
	iS = m.Env.PyDict_SetItem(m, iQ, iR, J)
	a = m.M
	if !(dW <= iS) {
		f = 47
		e = J
		g = dW
		goto b
	}
	dY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dY {
		goto S
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dZ
	if dZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
S:
	aw = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[61])))
	iU = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[59])))
	iV = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[1])))
	iW = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[62])))
	K = Fn3281(m, aw+734704, iT, iU, iV, iW)
	a = m.M
	if K == 0 {
		b = 1
		c = 60
		goto a
	}
	iX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	d0 = 0
	d1 = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[1])))
	iZ = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[61])))
	i0 = m.Env.PyDict_SetItem(m, iY, iZ, K)
	a = m.M
	if !(d0 <= i0) {
		f = 60
		e = K
		g = d0
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d2 {
		goto T
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d3
	if d3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
T:
	ax = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[22])))
	i2 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[59])))
	i3 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[1])))
	i4 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[63])))
	t = Fn3281(m, ax+734720, i1, i2, i3, i4)
	a = m.M
	if t == 0 {
		b = 1
		c = 72
		goto a
	}
	i5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	i6 = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = bE
	d4 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < d4 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = d4 + 1
a6:
	d5 = 0
	d6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[1])))
	i8 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[22])))
	i9 = m.Env.PyDict_SetItem(m, i7, i8, t)
	a = m.M
	if !(d5 <= i9) {
		f = 72
		e = t
		g = d5
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d7 {
		goto U
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d8
	if d8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
U:
	ay = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[65])))
	jb = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[59])))
	jc = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[1])))
	jd = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[66])))
	L = Fn3281(m, ay+734736, ja, jb, jc, jd)
	a = m.M
	if L == 0 {
		b = 1
		c = 107
		goto a
	}
	je = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	d9 = 0
	ea = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[1])))
	jg = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[65])))
	jh = m.Env.PyDict_SetItem(m, jf, jg, L)
	a = m.M
	if !(d9 <= jh) {
		f = 107
		e = L
		g = d9
		goto b
	}
	eb = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eb {
		goto V
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ec
	if ec != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
V:
	az = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[67])))
	jj = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[59])))
	jk = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[1])))
	jl = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[68])))
	N = Fn3281(m, az+734752, ji, jj, jk, jl)
	a = m.M
	if N == 0 {
		b = 1
		c = 122
		goto a
	}
	jm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	ed = 0
	ee = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[1])))
	jo = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[67])))
	jp = m.Env.PyDict_SetItem(m, jn, jo, N)
	a = m.M
	if !(ed <= jp) {
		f = 122
		e = N
		g = ed
		goto b
	}
	ef = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ef {
		goto W
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eg
	if eg != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
W:
	eh = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[1])))
	jr = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[69])))
	js = m.G33
	jt = m.Env.PyDict_SetItem(m, jq, jr, js)
	a = m.M
	if !(0 <= jt) {
		b = 1
		c = 147
		goto a
	}
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		b = 1
		c = 149
		goto a
	}
	bF = 0
	ei = 149
	ju = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[70])))
	jw = m.G33
	jx = m.Env.PyDict_SetItem(m, o, jv, jw)
	a = m.M
	if jx < bF {
		f = ei
		e = o
		g = bF
		goto b
	}
	aA = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[24])))
	jz = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[59])))
	jA = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[1])))
	jB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[71])))
	u = Fn3281(m, aA+734768, jy, jz, jA, jB)
	a = m.M
	if u == 0 {
		f = ei
		e = o
		g = bF
		goto b
	}
	jC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+68)) = o
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aB + 1
	if aB == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	ej = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[1])))
	jE = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[24])))
	jF = m.Env.PyDict_SetItem(m, jD, jE, u)
	a = m.M
	if !(0 <= jF) {
		i = 149
		j = u
		goto d
	}
	ek = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ek {
		goto X
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = el
	if el != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	aC = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[72])))
	jH = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[59])))
	jI = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[1])))
	jJ = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[73])))
	O = Fn3281(m, aC+734784, jG, jH, jI, jJ)
	a = m.M
	if O == 0 {
		b = 1
		c = 193
		goto a
	}
	jK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	em = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[1])))
	jM = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[72])))
	jN = m.Env.PyDict_SetItem(m, jL, jM, O)
	a = m.M
	if !(0 <= jN) {
		i = 193
		j = O
		goto d
	}
	en = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < en {
		goto Y
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eo
	if eo != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Y:
	aD = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[74])))
	jP = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[59])))
	jQ = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[1])))
	jR = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[75])))
	P = Fn3281(m, aD+734800, jO, jP, jQ, jR)
	a = m.M
	if P == 0 {
		b = 1
		c = 208
		goto a
	}
	jS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	ep = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[1])))
	jU = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[74])))
	jV = m.Env.PyDict_SetItem(m, jT, jU, P)
	a = m.M
	if !(0 <= jV) {
		i = 208
		j = P
		goto d
	}
	eq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eq {
		goto Z
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = er
	if er != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Z:
	aE = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[76])))
	jX = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[59])))
	jY = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[1])))
	jZ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[77])))
	Q = Fn3281(m, aE+734816, jW, jX, jY, jZ)
	a = m.M
	if Q == 0 {
		b = 1
		c = 218
		goto a
	}
	j0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	es = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[1])))
	j2 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[76])))
	j3 = m.Env.PyDict_SetItem(m, j1, j2, Q)
	a = m.M
	if !(0 <= j3) {
		i = 218
		j = Q
		goto d
	}
	et = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < et {
		goto aa
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eu
	if eu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aa:
	aF = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[78])))
	j5 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[59])))
	j6 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[1])))
	j7 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[79])))
	R = Fn3281(m, aF+734832, j4, j5, j6, j7)
	a = m.M
	if R == 0 {
		b = 1
		c = 230
		goto a
	}
	j8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	ev = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[1])))
	ka = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[78])))
	kb = m.Env.PyDict_SetItem(m, j9, ka, R)
	a = m.M
	if !(0 <= kb) {
		i = 230
		j = R
		goto d
	}
	ew = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ew {
		goto ab
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ex
	if ex != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ab:
	aG = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[80])))
	kd = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[59])))
	ke = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[1])))
	kf = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[81])))
	v = Fn3281(m, aG+734848, kc, kd, ke, kf)
	a = m.M
	if v == 0 {
		b = 1
		c = 239
		goto a
	}
	kg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	kh = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = bG
	ey = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ey {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = ey + 1
a7:
	ez = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[1])))
	kj = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[80])))
	kk = m.Env.PyDict_SetItem(m, ki, kj, v)
	a = m.M
	if !(0 <= kk) {
		i = 239
		j = v
		goto d
	}
	eA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eA {
		goto ac
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eB
	if eB != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ac:
	aH = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[23])))
	km = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[59])))
	kn = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[1])))
	ko = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[83])))
	w = Fn3281(m, aH+734864, kl, km, kn, ko)
	a = m.M
	if w == 0 {
		b = 1
		c = 268
		goto a
	}
	kp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	kq = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(w)+64)) = bH
	eC = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eC {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eC + 1
a8:
	eD = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[1])))
	ks = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[23])))
	kt = m.Env.PyDict_SetItem(m, kr, ks, w)
	a = m.M
	if !(0 <= kt) {
		i = 268
		j = w
		goto d
	}
	eE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eE {
		goto ad
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eF
	if eF != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ad:
	aI = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[25])))
	kv = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[59])))
	kw = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[1])))
	kx = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[85])))
	x = Fn3281(m, aI+734880, ku, kv, kw, kx)
	a = m.M
	if x == 0 {
		b = 1
		c = 287
		goto a
	}
	ky = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	kz = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(x)+64)) = bI
	eG = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eG {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = eG + 1
a9:
	eH = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[1])))
	kB = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[25])))
	kC = m.Env.PyDict_SetItem(m, kA, kB, x)
	a = m.M
	if !(0 <= kC) {
		i = 287
		j = x
		goto d
	}
	eI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eI {
		goto ae
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eJ
	if eJ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ae:
	aJ = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[30])))
	kE = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[59])))
	kF = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[1])))
	kG = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[87])))
	S = Fn3281(m, aJ+734896, kD, kE, kF, kG)
	a = m.M
	if S == 0 {
		b = 1
		c = 315
		goto a
	}
	kH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	eK = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[1])))
	kJ = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[30])))
	kK = m.Env.PyDict_SetItem(m, kI, kJ, S)
	a = m.M
	if !(0 <= kK) {
		i = 315
		j = S
		goto d
	}
	eL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eL {
		goto af
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eM
	if eM != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
af:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		b = 1
		c = 329
		goto a
	}
	eN = 329
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[70])))
	kN = m.G33
	kO = m.Env.PyDict_SetItem(m, p, kM, kN)
	a = m.M
	if kO < 0 {
		i = eN
		j = p
		goto d
	}
	aK = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[27])))
	kQ = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[59])))
	kR = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[1])))
	kS = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[88])))
	y = Fn3281(m, aK+734912, kP, kQ, kR, kS)
	a = m.M
	if y == 0 {
		i = eN
		j = p
		goto d
	}
	kT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+68)) = p
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aL {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aL + 1
	if aL == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aL
	if aL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	eO = 0
	eP = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[1])))
	kV = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[27])))
	kW = m.Env.PyDict_SetItem(m, kU, kV, y)
	a = m.M
	if !(eO <= kW) {
		f = 329
		e = y
		g = eO
		goto b
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eQ {
		goto ag
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eR
	if eR != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	aM = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[31])))
	kY = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[59])))
	kZ = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[1])))
	k0 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[89])))
	T = Fn3281(m, aM+734928, kX, kY, kZ, k0)
	a = m.M
	if T == 0 {
		b = 1
		c = 360
		goto a
	}
	k1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	eS = 0
	eT = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[1])))
	k3 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[31])))
	k4 = m.Env.PyDict_SetItem(m, k2, k3, T)
	a = m.M
	if !(eS <= k4) {
		f = 360
		e = T
		g = eS
		goto b
	}
	eU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eU {
		goto ah
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eV
	if eV != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ah:
	aN = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[20])))
	k6 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[59])))
	k7 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[1])))
	k8 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[90])))
	U = Fn3281(m, aN+734944, k5, k6, k7, k8)
	a = m.M
	if U == 0 {
		b = 1
		c = 372
		goto a
	}
	k9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	eW = 0
	eX = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[1])))
	lb = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[20])))
	lc = m.Env.PyDict_SetItem(m, la, lb, U)
	a = m.M
	if !(eW <= lc) {
		f = 372
		e = U
		g = eW
		goto b
	}
	eY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eY {
		goto ai
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eZ
	if eZ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ai:
	aO = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[21])))
	le = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[59])))
	lf = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[1])))
	lg = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[91])))
	z = Fn3281(m, aO+734960, ld, le, lf, lg)
	a = m.M
	if z == 0 {
		b = 1
		c = 380
		goto a
	}
	lh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	li = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(z)+64)) = bJ
	e0 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < e0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = e0 + 1
ba:
	e1 = 0
	e2 = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[1])))
	lk = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[21])))
	ll = m.Env.PyDict_SetItem(m, lj, lk, z)
	a = m.M
	if !(e1 <= ll) {
		f = 380
		e = z
		g = e1
		goto b
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < e3 {
		goto aj
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = e4
	if e4 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aj:
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[34])))
	A = Fn3279(m, ln)
	a = m.M
	if A == 0 {
		goto v
	}
	lo = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[53])))
	lp = *(*int32)(unsafe.Add(a, uint32(A)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(lp)+72))
	if e6 == 0 {
		goto bb
	}
	lq = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, A, e5)
	a = m.M
	B = lq
bc:
	if B != 0 {
		goto bd
	}
	a5 = 395
	a6 = A
	goto p
bb:
	lr = m.Env.PyObject_GetAttr(m, A, e5)
	a = m.M
	B = lr
	goto bc
bd:
	e7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < e7 {
		goto ak
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = e8
	if e8 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ak:
	e9 = 396
	ls = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[34])))
	C = Fn3279(m, lt)
	a = m.M
	if C == 0 {
		bM = e9
		bN = B
		goto g
	}
	lu = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[92])))
	lv = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(lv)+72))
	if fb == 0 {
		goto be
	}
	lw = m.T0[fb].(func(*base.Module, int32, int32) int32)(m, C, fa)
	a = m.M
	ao = lw
bf:
	if ao == 0 {
		bO = e9
		bP = C
		a4 = B
		goto q
	}
	fc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fc {
		goto al
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fd
	if fd != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	ly = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = lz
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ao
	ap = Fn3280(m, B, d+52, -2147483646)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fe {
		goto am
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ff
	if ff != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
am:
	fg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fg {
		goto an
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fh
	if fh != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
an:
	if ap == 0 {
		goto v
	}
	fi = 0
	fj = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[1])))
	lB = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[94])))
	lC = m.Env.PyDict_SetItem(m, lA, lB, ap)
	a = m.M
	if fi <= lC {
		goto bg
	}
	f = 395
	e = ap
	g = fi
	goto b
be:
	lx = m.Env.PyObject_GetAttr(m, C, fa)
	a = m.M
	ao = lx
	goto bf
bg:
	fk = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fk {
		goto ao
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fl
	if fl != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ao:
	aP = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[19])))
	lE = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[59])))
	lF = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[1])))
	lG = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[95])))
	V = Fn3281(m, aP+734976, lD, lE, lF, lG)
	a = m.M
	if V == 0 {
		b = 1
		c = 398
		goto a
	}
	lH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	fm = 0
	fn = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[1])))
	lJ = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[19])))
	lK = m.Env.PyDict_SetItem(m, lI, lJ, V)
	a = m.M
	if !(fm <= lK) {
		f = 398
		e = V
		g = fm
		goto b
	}
	fo = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fo {
		goto ap
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fp
	if fp != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ap:
	aQ = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[18])))
	lM = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[59])))
	lN = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[1])))
	lO = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[96])))
	D = Fn3281(m, aQ+734992, lL, lM, lN, lO)
	a = m.M
	if D == 0 {
		b = 1
		c = 452
		goto a
	}
	lP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	lQ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(D)+64)) = bK
	fq = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fq {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = fq + 1
bh:
	fr = 0
	fs = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[1])))
	lS = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[18])))
	lT = m.Env.PyDict_SetItem(m, lR, lS, D)
	a = m.M
	if !(fr <= lT) {
		f = 452
		e = D
		g = fr
		goto b
	}
	ft = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ft {
		goto aq
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fu
	if fu != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aq:
	aR = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[98])))
	lV = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[59])))
	lW = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[1])))
	lX = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[99])))
	E = Fn3281(m, aR+735008, lU, lV, lW, lX)
	a = m.M
	if E == 0 {
		b = 1
		c = 482
		goto a
	}
	lY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	lZ = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(E)+64)) = bL
	fv = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fv {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = fv + 1
bi:
	fw = 0
	fx = m.G1
	l1 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[1])))
	l2 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[98])))
	l3 = m.Env.PyDict_SetItem(m, l1, l2, E)
	a = m.M
	if !(fw <= l3) {
		f = 482
		e = E
		g = fw
		goto b
	}
	fy = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fy {
		goto ar
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fz
	if fz != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ar:
	aq = m.Env.PyDict_New(m)
	a = m.M
	if aq == 0 {
		goto c
	}
	fA = 0
	fB = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[1])))
	l5 = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[101])))
	l6 = m.Env.PyDict_SetItem(m, l4, l5, aq)
	a = m.M
	if !(fA <= l6) {
		f = 1
		e = aq
		g = fA
		goto b
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fC {
		goto e
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fD
	if fD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto e
aw:
	me = m.Env.PyErr_Occurred(m)
	a = m.M
	if me != 0 {
		goto e
	}
	mf = m.G1
	mg = m.G3
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	m.Env.PyErr_SetString(m, mh, mf+20016)
	a = m.M
	goto e
ay:
	fV = 0
	goto az
}
func Fn4559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cy, h1, b, h2, bp, bq, cz, h3, h4, ab, bh, h5, h6, h7, bi, cA int32
	var ay, h8, cB, h9, cC, ia, bj, ib, ic, id, cD, cE, ie, i, cF, ig int32
	var br, ih, az, cG, cH, ii, ij, ik, cI, I, il, cJ, im, cK, in, io int32
	var s, cL, cM, cN, ip, bs, iq, aA, cO, cP, ir, is, it, cQ, J, iu int32
	var iv, bt, bu, cR, cS, cT, cU, aB, al, cV, cW, aC, cX, cY, cZ, c0 int32
	var iw, ix, bv, bw, c1, c2, c3, c4, aD, c5, am, c6, t, c7, c8, c9 int32
	var da, db, dc, an, bx, iy, iz, iA, iB, dd, de, df, dg, dh, di, iC int32
	var by, iD, aE, dj, dk, iE, iF, iG, dl, j, dm, iH, bz, iI, aF, dn int32
	var do, iJ, iK, iL, dp, K, iM, iN, bA, bB, dq, dr, ds, dt, aG, ao int32
	var du, dv, aH, dw, dx, dy, dz, iO, iP, bC, bD, dA, dB, dC, dD, dE int32
	var aI, ap, dF, u, dG, dH, dI, dJ, dK, dL, iQ, iR, iS, iT, dM, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, iU, bE, iV, aJ, dV, dW, iW, iX, iY int32
	var dX, L, iZ, dY, i0, dZ, i1, i2, v, d0, d1, d2, i3, bF, i4, aK int32
	var d3, d4, i5, i6, i7, d5, N, i8, i9, bG, bH, d6, d7, d8, d9, aL int32
	var aq, ea, eb, aM, ec, ed, ee, ef, ja, jb, bI, bJ, eg, eh, ei, ej int32
	var aN, ek, ar, el, w, em, en, eo, ep, eq, er, bk, jc, jd, je, jf int32
	var es, et, eu, ev, ew, jg, bK, jh, aO, ex, ey, ji, jj, jk, ez, x int32
	var eA, jl, bL, jm, aP, eB, eC, jn, jo, jp, eD, O, jq, jr, bM, bN int32
	var eE, eF, eG, eH, aQ, as, eI, eJ, aR, eK, eL, eM, eN, js, jt, bO int32
	var bP, eO, eP, eQ, eR, eS, aS, bQ, eT, y, eU, eV, eW, eX, ju, jv int32
	var jw, jx, eY, eZ, e0, e1, e2, e3, e4, e5, jy, jz, Q, jA, e6, jB int32
	var e7, jC, jD, z, e8, e9, jE, jF, R, jG, jH, bR, bS, fa, fb, fc int32
	var fd, aT, fe, bT, ff, aU, fg, fh, jI, jJ, bU, bV, fi, fj, fk, fl int32
	var aV, fm, bW, fn, A, fo, fp, fq, fr, bX, jK, jL, jM, jN, fs, ft int32
	var fu, fv, fw, fx, fy, fz, fA, jO, jP, S, jQ, jR, bY, bZ, fB, fC int32
	var fD, fE, aW, fF, b0, fG, at, fH, fI, b1, jS, jT, c, fJ, fK, jU int32
	var fL, fM, fN, jV, fO, jW, jX, jY, B, fP, jZ, j0, T, j1, j2, b2 int32
	var b3, fQ, fR, fS, fT, aX, fU, b4, fV, aY, fW, fX, j3, j4, b5, b6 int32
	var fY, fZ, f0, f1, aZ, b7, f2, f3, C, f4, f5, f6, f7, f8, j5, j6 int32
	var j7, j8, f9, ga, gb, gc, j9, ka, D, gd, kb, kc, U, kd, ke, b8 int32
	var b9, ge, gf, gg, gh, a0, gi, ca, gj, a1, gk, gl, kf, kg, cb, cc int32
	var gm, gn, gp, gq, gr, cd, a2, gs, E, gt, gu, gv, gw, gx, kh, ki int32
	var kj, kk, gy, gz, gA, gB, gC, gD, gE, gF, gG, kl, km, V, kn, ko int32
	var ce, cf, gH, gI, gJ, gK, gL, cg, a3, gM, au, gN, gO, kp, kq, d int32
	var gP, gQ, kr, gR, gS, ks, gT, kt, gU, ku, kv, F, gV, kw, kx, W int32
	var ky, kz, ch, ci, gW, gX, gY, gZ, a4, g0, cj, g1, a5, g2, g3, kA int32
	var kB, ck, cl, g4, g5, g6, g7, g8, cm, a6, g9, h, ha, hb, hc, hd int32
	var kC, kD, kE, kF, he, hf, ac, hg, hh, kG, kH, k, kI, kJ, X, kK int32
	var kL, cn, co, hi, hj, hk, hl, a7, hm, cp, hn, a8, ho, hp, kM, kN int32
	var cq, cr, hq, hr, hs, ht, a9, hu, cs, hv, P, hw, hx, hy, hz, ba int32
	var hA, hB, hC, hD, av, aw, ax, hE, hF, ct, cu, bl, bm, Y, Z, hG int32
	var hH, hI, bb, cv, cw, cx, ad, ae, af, ag, hJ, hK, bn, hL, hM, hN int32
	var ah, ai, aj, ak, hO, hP, bc, bd, be, bf, l, n, o, hQ, G, H int32
	var p, q, r, hR, e, f, g, hS, hT, hU, hV, hW, hX, aa, bo, hY int32
	var hZ, h0, bg int32
	var kO int64
	_, _ = h7, id
	cy = 0
	h1 = m.G0
	b = h1 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cy
	h2 = m.G1
	kO = *(*int64)(unsafe.Add(a, uint32(h2)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = kO
	if l3 == cy {
		goto D
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bp < 0 {
		goto e
	}
	if bp == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto bf
	default:
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	bj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bj + 69809
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bj + 99017
	ib = m.G26
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = m.Env.PyErr_Format(m, ic, bj+98397, b)
	a = m.M
e:
	h0 = m.G1
	Fn4446(m, h0+69781, 202, h0+2028)
	a = m.M
	bg = 0
j:
	m.G0 = b + 64
	return bg
F:
	if i == 0 {
		goto bh
	}
	cF = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[104])))
	br = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[105])))
	ih = *(*int32)(unsafe.Add(a, uint32(br)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, ig, br, ih)
	a = m.M
	if az == 0 {
		goto bi
	}
	cG = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cG {
		I = az
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cG + 1
	I = az
G:
	il = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[106])))
	im = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(im)+72))
	if cK == 0 {
		goto bj
	}
	in = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, I, cJ)
	a = m.M
	s = in
bk:
	if s == 0 {
		bn = I
		goto k
	}
	cL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cL {
		goto H
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cM
	if cM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	cN = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[104])))
	bs = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[107])))
	iq = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, ip, bs, iq)
	a = m.M
	if aA == 0 {
		goto bl
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cO {
		J = aA
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cO + 1
	J = aA
I:
	iu = *(*int32)(unsafe.Add(a, uint32(J)+4))
	iv = m.G32
	if iu == iv {
		goto bm
	}
	aB = J
	al = 0
	cV = b + 60
	cW = -2147483647
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	aC = Fn4444(m, aB, cV, cW)
	a = m.M
	if al == 0 {
		goto m
	}
	cX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cX {
		goto m
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cY
	if cY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
m:
	cZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cZ {
		goto J
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c0
	if c0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
J:
	if aC == 0 {
		goto n
	}
	iw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ix = m.G32
	if iw == ix {
		goto bo
	}
	aD = s
	c5 = b + 60
	am = 0
	c6 = -2147483647
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	t = Fn4444(m, aD, c5, c6)
	a = m.M
	if am == 0 {
		goto o
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c7 {
		goto o
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c8
	if c8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
o:
	c9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c9 {
		goto K
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = da
	if da != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
K:
	db = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < db {
		goto L
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dc
	if dc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
L:
	an = 0
	bx = 206
	if t == an {
		G = an
		H = bx
		goto d
	}
	iy = m.G33
	if t == iy {
		goto M
	}
	iz = m.G34
	if t == iz {
		goto M
	}
	iA = m.G5
	if t != iA {
		goto bq
	}
M:
	iB = m.G33
	df = base.B2i32(t == iB)
br:
	dg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dg {
		goto N
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dh
	if dh != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	if df == 0 {
		goto O
	}
	di = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[104])))
	by = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[108])))
	iD = *(*int32)(unsafe.Add(a, uint32(by)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, iC, by, iD)
	a = m.M
	if aE == 0 {
		goto bs
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dj {
		j = aE
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dj + 1
	j = aE
P:
	dm = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[104])))
	bz = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[107])))
	iI = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, iH, bz, iI)
	a = m.M
	if aF == 0 {
		goto bt
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dn {
		K = aF
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dn + 1
	K = aF
Q:
	iM = *(*int32)(unsafe.Add(a, uint32(K)+4))
	iN = m.G32
	if iM == iN {
		goto bu
	}
	aG = K
	ao = 0
	du = b + 60
	dv = -2147483647
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ao
	aH = Fn4444(m, aG, du, dv)
	a = m.M
	if ao == 0 {
		goto p
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dw {
		goto p
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dx
	if dx != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
p:
	dy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dy {
		goto R
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dz
	if dz != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
R:
	if aH == 0 {
		bn = j
		goto k
	}
	iO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iP = m.G32
	if iO == iP {
		goto bw
	}
	dE = b + 60
	aI = j
	ap = 0
	dF = -2147483647
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	u = Fn4444(m, aI, dE, dF)
	a = m.M
	if ap == 0 {
		goto q
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dG {
		goto q
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dH
	if dH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
q:
	dI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dI {
		goto S
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dJ
	if dJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
S:
	dK = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dK {
		goto T
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dL
	if dL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
T:
	if u == 0 {
		goto r
	}
	iQ = m.G33
	if u == iQ {
		goto U
	}
	iR = m.G34
	if u == iR {
		goto U
	}
	iS = m.G5
	if u != iS {
		goto by
	}
U:
	iT = m.G33
	dN = base.B2i32(u == iT)
bz:
	dO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dO {
		goto V
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dP
	if dP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
V:
	if dN == 0 {
		goto O
	}
	dQ = 0
	dR = m.G33
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < dS {
		bl = dQ
		bm = dR
		goto s
	}
	dT = m.G33
	*(*int32)(unsafe.Add(a, uint32(dT))) = dS + 1
	bl = dQ
	bm = dT
s:
	e = bl
	f = bm
	g = 0
a:
	hS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hS {
		goto W
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hT
	if hT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	if e == 0 {
		goto t
	}
	hU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hU {
		goto t
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hV
	if hV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if g == 0 {
		aa = f
		goto l
	}
	hW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hW {
		aa = f
		goto l
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hX
	if hX != 0 {
		aa = f
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aa = f
l:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bo == 0 {
		bg = aa
		goto j
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hY {
		bg = aa
		goto j
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hZ
	if hZ != 0 {
		bg = aa
		goto j
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	bg = aa
	goto j
bA:
	ie = m.Env.PyObject_GetAttr(m, ay, cB)
	a = m.M
	i = ie
	goto F
bB:
	if ab == 0 {
		goto e
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cD {
		goto e
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cE
	if cE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto e
u:
	h8 = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[103])))
	h9 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(h9)+72))
	if cC == 0 {
		goto bA
	}
	ia = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, ay, cB)
	a = m.M
	i = ia
	goto F
D:
	if l2 != 1 {
		goto bg
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	cA = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cA {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cA + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bi
	ay = bi
	goto u
E:
	h3 = m.G1
	h4 = Fn4532(m, l3, l1+l2<<2, b+56, b+52, l2, bp, h3+69809)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if h4 < 0 {
		goto bB
	}
	if l2 != 0 {
		ay = ab
		goto u
	}
	if ab != 0 {
		ay = ab
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bh + 69809
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bh + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bh + 99017
	h5 = m.G26
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = m.Env.PyErr_Format(m, h6, bh+98397, b+32)
	a = m.M
	goto e
bf:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	cz = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cz {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cz + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bq
	goto E
b:
	hR = m.G1
	Fn4446(m, hR+69781, r, hR+2028)
	a = m.M
	e = p
	f = 0
	g = q
	goto a
d:
	p = 0
	q = G
	r = H
	goto b
r:
	G = 0
	H = 206
	goto d
c:
	hQ = m.G1
	Fn4446(m, hQ+69781, o, hQ+2028)
	a = m.M
	e = l
	f = 0
	g = n
	goto a
g:
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	l = bc
	n = be
	o = bf
	goto c
h:
	hO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hO {
		l = ah
		n = aj
		o = ak
		goto c
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hP
	if hP != 0 {
		l = ah
		n = aj
		o = ak
		goto c
	}
	bc = ah
	bd = ai
	be = aj
	bf = ak
	goto g
X:
	hN = 0
	ah = hN
	ai = hL
	aj = hN
	ak = hM
	goto h
k:
	hL = bn
	hM = 206
	goto X
i:
	hJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hJ {
		l = ad
		n = af
		o = ag
		goto c
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hK
	if hK == 0 {
		bc = ad
		bd = ae
		be = af
		bf = ag
		goto g
	}
	l = ad
	n = af
	o = ag
	goto c
v:
	ad = 0
	ae = cv
	af = cw
	ag = cx
	goto i
n:
	cv = s
	cw = 0
	cx = 206
	goto v
f:
	hG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if hG <= 1073741823 {
		goto bE
	}
	hH = 0
	l = hH
	n = hH
	o = Z
	goto c
bh:
	de = m.G1
	Fn4446(m, de+69781, 204, de+2028)
	a = m.M
	aa = 0
	goto l
bi:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto bF
	}
	ii = m.G8
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = m.Env.PyErr_GivenExceptionMatches(m, cH, ij)
	a = m.M
	if ik == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	cI = Fn4449(m, br)
	a = m.M
	if cI == 0 {
		goto r
	}
	I = cI
	goto G
bj:
	io = m.Env.PyObject_GetAttr(m, I, cJ)
	a = m.M
	s = io
	goto bk
bl:
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP == 0 {
		goto bG
	}
	ir = m.G8
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = m.Env.PyErr_GivenExceptionMatches(m, cP, is)
	a = m.M
	if it == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	cQ = Fn4449(m, bs)
	a = m.M
	if cQ == 0 {
		goto n
	}
	J = cQ
	goto I
bm:
	bt = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cR {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cR + 1
bH:
	cS = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cS {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cS + 1
bI:
	cT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cT {
		goto Y
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cU
	if cU != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Y:
	aB = bt
	al = bu
	cV = b + 56
	cW = 2
	goto bn
bo:
	bv = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < c1 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = c1 + 1
bJ:
	c2 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < c2 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = c2 + 1
bK:
	c3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c3 {
		goto Z
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c4
	if c4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Z:
	aD = bv
	c5 = b + 56
	am = bw
	c6 = 2
	goto bp
bq:
	dd = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= dd {
		df = dd
		goto br
	}
	Y = t
	Z = 206
	goto f
O:
	dU = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[104])))
	bE = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[105])))
	iV = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, iU, bE, iV)
	a = m.M
	if aJ == 0 {
		goto bL
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dV {
		L = aJ
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dV + 1
	L = aJ
aa:
	iZ = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[106])))
	i0 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(i0)+72))
	if dZ == 0 {
		goto bM
	}
	i1 = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, L, dY)
	a = m.M
	v = i1
bN:
	if v != 0 {
		goto bO
	}
	av = 0
	aw = L
	ax = 210
w:
	hE = *(*int32)(unsafe.Add(a, uint32(aw)))
	if hE <= 1073741823 {
		goto bP
	}
	l = av
	n = 0
	o = ax
	goto c
bs:
	dk = m.Env.PyErr_Occurred(m)
	a = m.M
	if dk == 0 {
		goto bQ
	}
	iE = m.G8
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = m.Env.PyErr_GivenExceptionMatches(m, dk, iF)
	a = m.M
	if iG == 0 {
		G = an
		H = bx
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	dl = Fn4449(m, by)
	a = m.M
	if dl == 0 {
		G = an
		H = bx
		goto d
	}
	j = dl
	goto P
bt:
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		goto bR
	}
	iJ = m.G8
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = m.Env.PyErr_GivenExceptionMatches(m, do, iK)
	a = m.M
	if iL == 0 {
		bn = j
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	dp = Fn4449(m, bz)
	a = m.M
	if dp == 0 {
		bn = j
		goto k
	}
	K = dp
	goto Q
bu:
	bA = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(K)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dq {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = dq + 1
bS:
	dr = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dr {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dr + 1
bT:
	ds = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ds {
		goto ab
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dt
	if dt != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ab:
	aG = bA
	ao = bB
	du = b + 56
	dv = 2
	goto bv
bw:
	bC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dA {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dA + 1
bU:
	dB = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dB {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dB + 1
bV:
	dC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dC {
		goto ac
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dD
	if dD != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ac:
	dE = b + 56
	aI = bC
	ap = bD
	dF = 2
	goto bx
by:
	dM = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if 0 <= dM {
		dN = dM
		goto bz
	}
	Y = u
	Z = 206
	goto f
x:
	G = cu
	H = 210
	goto d
bL:
	dW = m.Env.PyErr_Occurred(m)
	a = m.M
	if dW == 0 {
		goto bW
	}
	iW = m.G8
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_GivenExceptionMatches(m, dW, iX)
	a = m.M
	if iY == 0 {
		cu = an
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	dX = Fn4449(m, bE)
	a = m.M
	if dX == 0 {
		cu = an
		goto x
	}
	L = dX
	goto aa
bM:
	i2 = m.Env.PyObject_GetAttr(m, L, dY)
	a = m.M
	v = i2
	goto bN
bO:
	d0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d0 {
		goto ad
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d1
	if d1 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ad:
	d2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[104])))
	bF = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[109])))
	i4 = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, i3, bF, i4)
	a = m.M
	if aK == 0 {
		goto bX
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d3 {
		N = aK
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = d3 + 1
	N = aK
ae:
	i8 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	i9 = m.G32
	if i8 == i9 {
		goto bY
	}
	aL = N
	aq = 0
	ea = b + 60
	eb = -2147483647
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	aM = Fn4444(m, aL, ea, eb)
	a = m.M
	if aq == 0 {
		goto y
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ec {
		goto y
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ed
	if ed != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
y:
	ee = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ee {
		goto af
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ef
	if ef != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
af:
	if aM == 0 {
		goto z
	}
	ja = *(*int32)(unsafe.Add(a, uint32(v)+4))
	jb = m.G32
	if ja == jb {
		goto b0
	}
	aN = v
	ek = b + 60
	ar = 0
	el = -2147483647
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	w = Fn4444(m, aN, ek, el)
	a = m.M
	if ar == 0 {
		goto A
	}
	em = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < em {
		goto A
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = en
	if en != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
A:
	eo = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eo {
		goto ag
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ep
	if ep != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ag:
	eq = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eq {
		goto ah
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = er
	if er != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ah:
	bk = 0
	if w == bk {
		cu = bk
		goto x
	}
	jc = m.G33
	if w == jc {
		goto ai
	}
	jd = m.G34
	if w == jd {
		goto ai
	}
	je = m.G5
	if w != je {
		goto b2
	}
ai:
	jf = m.G33
	et = base.B2i32(w == jf)
b3:
	eu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eu {
		goto aj
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ev
	if ev != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aj:
	if et == 0 {
		goto ak
	}
	ew = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[104])))
	bK = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[108])))
	jh = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, jg, bK, jh)
	a = m.M
	if aO == 0 {
		goto b4
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ex {
		x = aO
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = ex + 1
	x = aO
al:
	eA = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[104])))
	bL = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[109])))
	jm = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, jl, bL, jm)
	a = m.M
	if aP == 0 {
		goto b5
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eB {
		O = aP
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = eB + 1
	O = aP
am:
	jq = *(*int32)(unsafe.Add(a, uint32(O)+4))
	jr = m.G32
	if jq == jr {
		goto b6
	}
	aQ = O
	as = 0
	eI = b + 60
	eJ = -2147483647
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	aR = Fn4444(m, aQ, eI, eJ)
	a = m.M
	if as == 0 {
		goto B
	}
	eK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eK {
		goto B
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eL
	if eL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
B:
	eM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eM {
		goto an
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eN
	if eN != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
an:
	if aR == 0 {
		goto C
	}
	js = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jt = m.G32
	if js == jt {
		goto b8
	}
	eS = b + 60
	aS = x
	bQ = 0
	eT = -2147483647
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	y = Fn4444(m, aS, eS, eT)
	a = m.M
	Fn4428(m, bQ)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eU {
		goto ao
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eV
	if eV != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ao:
	eW = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eW {
		goto ap
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eX
	if eX != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ap:
	if y != 0 {
		goto ca
	}
	G = 0
	H = 211
	goto d
z:
	cv = v
	cw = 0
	cx = 210
	goto v
bX:
	d4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d4 == 0 {
		goto cb
	}
	i5 = m.G8
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = m.Env.PyErr_GivenExceptionMatches(m, d4, i6)
	a = m.M
	if i7 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cb:
	d5 = Fn4449(m, bF)
	a = m.M
	if d5 == 0 {
		goto z
	}
	N = d5
	goto ae
bY:
	bG = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(N)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < d6 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = d6 + 1
cc:
	d7 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < d7 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = d7 + 1
cd:
	d8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d8 {
		goto aq
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d9
	if d9 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aq:
	aL = bG
	aq = bH
	ea = b + 56
	eb = 2
	goto bZ
b0:
	bI = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eg {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eg + 1
ce:
	eh = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eh {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = eh + 1
cf:
	ei = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ei {
		goto ar
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ej
	if ej != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ar:
	aN = bI
	ek = b + 56
	ar = bJ
	el = 2
	goto b1
b2:
	es = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if 0 <= es {
		et = es
		goto b3
	}
	Y = w
	Z = 210
	goto f
ak:
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[105])))
	Q = Fn4439(m, jz)
	a = m.M
	if Q == 0 {
		hD = bk
		goto as
	}
	jA = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[110])))
	jB = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(jB)+72))
	if e7 == 0 {
		goto cg
	}
	jC = m.T0[e7].(func(*base.Module, int32, int32) int32)(m, Q, e6)
	a = m.M
	z = jC
ch:
	if z != 0 {
		goto ci
	}
	hL = Q
	hM = 214
	goto X
at:
	G = bk
	H = 211
	goto d
b4:
	ey = m.Env.PyErr_Occurred(m)
	a = m.M
	if ey == 0 {
		goto cj
	}
	ji = m.G8
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = m.Env.PyErr_GivenExceptionMatches(m, ey, jj)
	a = m.M
	if jk == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cj:
	ez = Fn4449(m, bK)
	a = m.M
	if ez == 0 {
		goto at
	}
	x = ez
	goto al
C:
	av = 0
	aw = x
	ax = 211
	goto w
b5:
	eC = m.Env.PyErr_Occurred(m)
	a = m.M
	if eC == 0 {
		goto ck
	}
	jn = m.G8
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_GivenExceptionMatches(m, eC, jo)
	a = m.M
	if jp == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	eD = Fn4449(m, bL)
	a = m.M
	if eD == 0 {
		goto C
	}
	O = eD
	goto am
b6:
	bM = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(O)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < eE {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = eE + 1
cl:
	eF = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eF {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eF + 1
cm:
	eG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eG {
		goto au
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eH
	if eH != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
au:
	aQ = bM
	as = bN
	eI = b + 56
	eJ = 2
	goto b7
b8:
	bO = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(x)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < eO {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = eO + 1
cn:
	eP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eP {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = eP + 1
co:
	eQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eQ {
		goto av
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eR
	if eR != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
av:
	eS = b + 56
	aS = bO
	bQ = bP
	eT = 2
	goto b9
ca:
	ju = m.G33
	if y == ju {
		goto aw
	}
	jv = m.G34
	if y == jv {
		goto aw
	}
	jw = m.G5
	if y != jw {
		goto cp
	}
aw:
	jx = m.G33
	eZ = base.B2i32(y == jx)
cq:
	e0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < e0 {
		goto ax
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = e1
	if e1 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ax:
	if eZ == 0 {
		goto ak
	}
	e2 = 0
	e3 = m.G33
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < e4 {
		bl = e2
		bm = e3
		goto s
	}
	e5 = m.G33
	*(*int32)(unsafe.Add(a, uint32(e5))) = e4 + 1
	e = e2
	f = e5
	g = 0
	goto a
cp:
	eY = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if 0 <= eY {
		eZ = eY
		goto cq
	}
	Y = y
	Z = 211
	goto f
as:
	G = hD
	H = 214
	goto d
cg:
	jD = m.Env.PyObject_GetAttr(m, Q, e6)
	a = m.M
	z = jD
	goto ch
ci:
	e8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e8 {
		goto ay
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e9
	if e9 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ay:
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[109])))
	R = Fn4439(m, jF)
	a = m.M
	if R == 0 {
		goto az
	}
	jG = *(*int32)(unsafe.Add(a, uint32(R)+4))
	jH = m.G32
	if jG == jH {
		goto cr
	}
	aT = R
	fe = b + 60
	bT = 0
	ff = -2147483647
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bT
	aU = Fn4444(m, aT, fe, ff)
	a = m.M
	Fn4428(m, bT)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fg {
		goto aA
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fh
	if fh != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aA:
	if aU == 0 {
		goto az
	}
	jI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	jJ = m.G32
	if jI == jJ {
		goto ct
	}
	aV = z
	fm = b + 60
	bW = 0
	fn = -2147483647
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	A = Fn4444(m, aV, fm, fn)
	a = m.M
	Fn4428(m, bW)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fo {
		goto aB
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fp
	if fp != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aB:
	fq = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fq {
		goto aC
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fr
	if fr != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aC:
	bX = 0
	if A == bX {
		hD = bX
		goto as
	}
	jK = m.G33
	if A == jK {
		goto aD
	}
	jL = m.G34
	if A == jL {
		goto aD
	}
	jM = m.G5
	if A != jM {
		goto cv
	}
aD:
	jN = m.G33
	ft = base.B2i32(A == jN)
cw:
	fu = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fu {
		goto aE
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fv
	if fv != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aE:
	if ft == 0 {
		goto cx
	}
	fw = 0
	fx = m.G34
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < fy {
		bl = fw
		bm = fx
		goto s
	}
	fz = m.G34
	*(*int32)(unsafe.Add(a, uint32(fz))) = fy + 1
	e = fw
	f = fz
	g = 0
	goto a
az:
	cv = z
	cw = 0
	cx = 214
	goto v
cr:
	bR = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(R)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < fa {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = fa + 1
cy:
	fb = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fb {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = fb + 1
cz:
	fc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fc {
		goto aF
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fd
	if fd != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aF:
	aT = bR
	fe = b + 56
	bT = bS
	ff = 2
	goto cs
ct:
	bU = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fi {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = fi + 1
cA:
	fj = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fj {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = fj + 1
cB:
	fk = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fk {
		goto aG
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fl
	if fl != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aG:
	aV = bU
	fm = b + 56
	bW = bV
	fn = 2
	goto cu
cv:
	fs = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if 0 <= fs {
		ft = fs
		goto cw
	}
	Y = A
	Z = 214
	goto f
cx:
	fA = 216
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[107])))
	S = Fn4439(m, jP)
	a = m.M
	if S == 0 {
		G = bX
		H = fA
		goto d
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	jR = m.G32
	if jQ == jR {
		goto cC
	}
	aW = S
	fF = b + 60
	b0 = 0
	fG = -2147483647
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b0
	at = Fn4444(m, aW, fF, fG)
	a = m.M
	Fn4428(m, b0)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fH {
		goto aH
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fI
	if fI != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aH:
	b1 = 0
	if at == b1 {
		G = b1
		H = fA
		goto d
	}
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[111])))
	c = Fn4555(m, at, jT)
	a = m.M
	if c != 0 {
		goto cE
	}
	Y = at
	Z = 216
	goto f
cC:
	bY = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fB {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fB + 1
cF:
	fC = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < fC {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = fC + 1
cG:
	fD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fD {
		goto aI
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fE
	if fE != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aI:
	aW = bY
	fF = b + 56
	b0 = bZ
	fG = 2
	goto cD
cE:
	fJ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fJ {
		goto aJ
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fK
	if fK != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aJ:
	jU = m.G5
	if c != jU {
		goto cH
	}
	fL = m.G34
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = 0
	jV = m.G5
	if 1073741823 < fM {
		e = jV
		f = fL
		g = fN
		goto a
	}
	fO = m.G34
	*(*int32)(unsafe.Add(a, uint32(fO))) = fM + 1
	jW = m.G5
	e = jW
	f = fO
	g = fN
	goto a
cH:
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[108])))
	B = Fn4439(m, jY)
	a = m.M
	if B == 0 {
		p = c
		q = b1
		r = 220
		goto b
	}
	fP = 220
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[107])))
	T = Fn4439(m, j0)
	a = m.M
	if T == 0 {
		ad = c
		ae = B
		af = 0
		ag = fP
		goto i
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	j2 = m.G32
	if j1 == j2 {
		goto cI
	}
	aX = T
	fU = b + 60
	b4 = 0
	fV = -2147483647
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b4
	aY = Fn4444(m, aX, fU, fV)
	a = m.M
	Fn4428(m, b4)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fW {
		goto aK
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fX
	if fX != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aK:
	if aY != 0 {
		goto cK
	}
	ad = c
	ae = B
	af = 0
	ag = fP
	goto i
cI:
	b2 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fQ {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = fQ + 1
cL:
	fR = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fR {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fR + 1
cM:
	fS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fS {
		goto aL
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fT
	if fT != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aL:
	aX = b2
	fU = b + 56
	b4 = b3
	fV = 2
	goto cJ
cK:
	j3 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	j4 = m.G32
	if j3 == j4 {
		goto cN
	}
	aZ = B
	b7 = 0
	f2 = b + 60
	f3 = -2147483647
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	C = Fn4444(m, aZ, f2, f3)
	a = m.M
	Fn4428(m, b7)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < f4 {
		goto aM
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = f5
	if f5 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aM:
	f6 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < f6 {
		goto aN
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = f7
	if f7 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aN:
	f8 = 0
	if C != 0 {
		goto cP
	}
	p = c
	q = f8
	r = 220
	goto b
cN:
	b5 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fY {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = fY + 1
cQ:
	fZ = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fZ {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = fZ + 1
cR:
	f0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < f0 {
		goto aO
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = f1
	if f1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aO:
	aZ = b5
	b7 = b6
	f2 = b + 56
	f3 = 2
	goto cO
cP:
	j5 = m.G33
	if C == j5 {
		goto aP
	}
	j6 = m.G34
	if C == j6 {
		goto aP
	}
	j7 = m.G5
	if C != j7 {
		goto cS
	}
aP:
	j8 = m.G33
	ga = base.B2i32(C == j8)
cT:
	gb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gb {
		goto aQ
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gc
	if gc != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aQ:
	if ga != 0 {
		goto aR
	}
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[108])))
	D = Fn4439(m, ka)
	a = m.M
	if D != 0 {
		goto cU
	}
	p = c
	q = f8
	r = 221
	goto b
cS:
	f9 = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if 0 <= f9 {
		ga = f9
		goto cT
	}
	ah = c
	ai = C
	aj = 0
	ak = 220
	goto h
cV:
	gG = 224
	kl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[109])))
	V = Fn4439(m, km)
	a = m.M
	if V == 0 {
		p = c
		q = gx
		r = gG
		goto b
	}
	kn = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ko = m.G32
	if kn == ko {
		goto cW
	}
	gL = b + 60
	cg = 0
	a3 = V
	gM = -2147483647
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cg
	au = Fn4444(m, a3, gL, gM)
	a = m.M
	Fn4428(m, cg)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gN {
		goto aS
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gO
	if gO != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aS:
	if au != 0 {
		goto cY
	}
	p = c
	q = 0
	r = gG
	goto b
aR:
	gC = 0
	gD = m.G33
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < gE {
		e = c
		f = gD
		g = gC
		goto a
	}
	gF = m.G33
	*(*int32)(unsafe.Add(a, uint32(gF))) = gE + 1
	e = c
	f = gF
	g = gC
	goto a
cU:
	gd = 221
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[109])))
	U = Fn4439(m, kc)
	a = m.M
	if U == 0 {
		av = c
		aw = D
		ax = gd
		goto w
	}
	kd = *(*int32)(unsafe.Add(a, uint32(U)+4))
	ke = m.G32
	if kd == ke {
		goto cZ
	}
	a0 = U
	gi = b + 60
	ca = 0
	gj = -2147483647
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ca
	a1 = Fn4444(m, a0, gi, gj)
	a = m.M
	Fn4428(m, ca)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gk {
		goto aT
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gl
	if gl != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aT:
	if a1 != 0 {
		goto c1
	}
	av = c
	aw = D
	ax = gd
	goto w
cZ:
	b8 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	ge = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ge {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = ge + 1
c2:
	gf = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < gf {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = gf + 1
c3:
	gg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gg {
		goto aU
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gh
	if gh != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aU:
	a0 = b8
	gi = b + 56
	ca = b9
	gj = 2
	goto c0
c1:
	kf = *(*int32)(unsafe.Add(a, uint32(D)+4))
	kg = m.G32
	if kf == kg {
		goto c4
	}
	gr = b + 60
	cd = 0
	a2 = D
	gs = -2147483647
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	E = Fn4444(m, a2, gr, gs)
	a = m.M
	Fn4428(m, cd)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gt {
		goto aV
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gu
	if gu != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aV:
	gv = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gv {
		goto aW
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gw
	if gw != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aW:
	gx = 0
	if E != 0 {
		goto c6
	}
	p = c
	q = gx
	r = 221
	goto b
c4:
	cb = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(D)+12))
	gm = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < gm {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = gm + 1
c7:
	gn = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gn {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = gn + 1
c8:
	gp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gp {
		goto aX
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gq
	if gq != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aX:
	gr = b + 56
	cd = cc
	a2 = cb
	gs = 2
	goto c5
c6:
	kh = m.G33
	if E == kh {
		goto aY
	}
	ki = m.G34
	if E == ki {
		goto aY
	}
	kj = m.G5
	if E != kj {
		goto c9
	}
aY:
	kk = m.G33
	gz = base.B2i32(E == kk)
da:
	gA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gA {
		goto aZ
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gB
	if gB != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aZ:
	if gz == 0 {
		goto cV
	}
	goto aR
c9:
	gy = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if 0 <= gy {
		gz = gy
		goto da
	}
	ah = c
	ai = E
	aj = 0
	ak = 221
	goto h
cW:
	ce = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(V)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < gH {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = gH + 1
db:
	gI = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < gI {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = gI + 1
dc:
	gJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gJ {
		goto a0
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gK
	if gK != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a0:
	gL = b + 56
	cg = cf
	a3 = ce
	gM = 2
	goto cX
cY:
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[111])))
	d = Fn4555(m, au, kq)
	a = m.M
	if d == 0 {
		ah = c
		ai = au
		aj = 0
		ak = 224
		goto h
	}
	gP = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gP {
		goto a1
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gQ
	if gQ != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a1:
	kr = m.G5
	if d != kr {
		goto dd
	}
	gR = m.G34
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	ks = m.G5
	if 1073741823 < gS {
		e = c
		f = gR
		g = ks
		goto a
	}
	gT = m.G34
	*(*int32)(unsafe.Add(a, uint32(gT))) = gS + 1
	kt = m.G5
	e = c
	f = gT
	g = kt
	goto a
dd:
	gU = 227
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[108])))
	F = Fn4439(m, kv)
	a = m.M
	if F == 0 {
		p = c
		q = d
		r = gU
		goto b
	}
	gV = 228
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[107])))
	W = Fn4439(m, kx)
	a = m.M
	if W == 0 {
		ad = c
		ae = F
		af = d
		ag = gV
		goto i
	}
	ky = *(*int32)(unsafe.Add(a, uint32(W)+4))
	kz = m.G32
	if ky == kz {
		goto de
	}
	a4 = W
	g0 = b + 60
	cj = 0
	g1 = -2147483647
df:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cj
	a5 = Fn4444(m, a4, g0, g1)
	a = m.M
	Fn4428(m, cj)
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < g2 {
		goto a2
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = g3
	if g3 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
a2:
	if a5 != 0 {
		goto dg
	}
	ad = c
	ae = F
	af = d
	ag = gV
	goto i
de:
	ch = *(*int32)(unsafe.Add(a, uint32(W)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(W)+12))
	gW = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < gW {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = gW + 1
dh:
	gX = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < gX {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = gX + 1
di:
	gY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gY {
		goto a3
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gZ
	if gZ != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a3:
	a4 = ch
	g0 = b + 56
	cj = ci
	g1 = 2
	goto df
dg:
	kA = *(*int32)(unsafe.Add(a, uint32(F)+4))
	kB = m.G32
	if kA == kB {
		goto dj
	}
	g8 = b + 60
	cm = 0
	a6 = F
	g9 = -2147483647
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	h = Fn4444(m, a6, g8, g9)
	a = m.M
	Fn4428(m, cm)
	a = m.M
	ha = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ha {
		goto a4
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = hb
	if hb != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
a4:
	hc = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hc {
		goto a5
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hd
	if hd != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
a5:
	if h == 0 {
		p = c
		q = d
		r = gU
		goto b
	}
	kC = m.G33
	if h == kC {
		goto a6
	}
	kD = m.G34
	if h == kD {
		goto a6
	}
	kE = m.G5
	if h != kE {
		goto dl
	}
a6:
	kF = m.G33
	hf = base.B2i32(h == kF)
dm:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if hf != 0 {
		goto dn
	}
	if 1073741823 < ac {
		goto a7
	}
	hg = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hg
	if hg != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a7:
	hh = 229
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[108])))
	k = Fn4439(m, kH)
	a = m.M
	if k == 0 {
		p = c
		q = d
		r = hh
		goto b
	}
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[109])))
	X = Fn4439(m, kJ)
	a = m.M
	if X == 0 {
		goto a8
	}
	kK = *(*int32)(unsafe.Add(a, uint32(X)+4))
	kL = m.G32
	if kK == kL {
		goto do
	}
	a7 = X
	hm = b + 60
	cp = 0
	hn = -2147483647
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cp
	a8 = Fn4444(m, a7, hm, hn)
	a = m.M
	Fn4428(m, cp)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ho {
		goto a9
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hp
	if hp != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
a9:
	if a8 == 0 {
		goto a8
	}
	kM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	kN = m.G32
	if kM == kN {
		goto dq
	}
	a9 = k
	hu = b + 60
	cs = 0
	hv = -2147483647
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	P = Fn4444(m, a9, hu, hv)
	a = m.M
	Fn4428(m, cs)
	a = m.M
	hw = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hw {
		goto ba
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hx
	if hx != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
ba:
	hy = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hy {
		goto bb
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hz
	if hz != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bb:
	if P == 0 {
		p = c
		q = d
		r = hh
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(P)))
	if ba <= 1073741823 {
		goto ds
	}
	e = c
	f = P
	g = d
	goto a
dj:
	ck = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(F)+12))
	g4 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < g4 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = g4 + 1
dt:
	g5 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < g5 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = g5 + 1
du:
	g6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < g6 {
		goto bc
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = g7
	if g7 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bc:
	g8 = b + 56
	cm = cl
	a6 = ck
	g9 = 2
	goto dk
dl:
	he = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= he {
		hf = he
		goto dm
	}
	ah = c
	ai = h
	aj = d
	ak = 227
	goto h
a8:
	hA = *(*int32)(unsafe.Add(a, uint32(k)))
	if hA <= 1073741823 {
		goto dv
	}
	l = c
	n = d
	o = 230
	goto c
do:
	cn = *(*int32)(unsafe.Add(a, uint32(X)+8))
	co = *(*int32)(unsafe.Add(a, uint32(X)+12))
	hi = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < hi {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = hi + 1
dw:
	hj = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < hj {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = hj + 1
dx:
	hk = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hk {
		goto bd
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hl
	if hl != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bd:
	a7 = cn
	hm = b + 56
	cp = co
	hn = 2
	goto dp
dn:
	if 1073741823 < ac {
		e = c
		f = h
		g = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ac + 1
	if ac == 1073741823 {
		e = c
		f = h
		g = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		e = c
		f = h
		g = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = c
	f = h
	g = d
	goto a
dq:
	cq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(k)+12))
	hq = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < hq {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = hq + 1
dy:
	hr = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < hr {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = hr + 1
dz:
	hs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hs {
		goto be
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ht
	if ht != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
be:
	a9 = cq
	hu = b + 56
	cs = cr
	hv = 2
	goto dr
ds:
	*(*int32)(unsafe.Add(a, uint32(P))) = ba + 1
	if ba == 1073741823 {
		e = c
		f = P
		g = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ba
	if ba != 0 {
		e = c
		f = P
		g = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	e = c
	f = P
	g = d
	goto a
dv:
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hB
	hC = 230
	if hB != 0 {
		l = c
		n = d
		o = hC
		goto c
	}
	bc = c
	bd = k
	be = d
	bf = hC
	goto g
bP:
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hF
	ct = 0
	if hF == ct {
		bc = av
		bd = aw
		be = ct
		bf = ax
		goto g
	}
	l = av
	n = ct
	o = ax
	goto c
bE:
	hI = hG + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hI
	bb = 0
	if hI == bb {
		bc = bb
		bd = Y
		be = bb
		bf = Z
		goto g
	}
	l = bb
	n = bb
	o = Z
	goto c
}
func Fn4569(m *base.Module) int32 {
	a := m.M
	var bY, b, az, c, Z, bZ, b0, b1, b2, aA, aa, b3, b4, b5, b6, aB int32
	var ab, b7, b8, b9, ca, aC, o, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, aD, aE, as, co, cp, cq, aF, aG, at, cr, cs, ct int32
	var aH, d, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, c3, c4, aI, ac, c5, c6, c7, c8, aJ, u, c9 int32
	var da, db, dc, dd, de, df, dg, dh, di, aK, P, dj, dk, dl, dm, dn int32
	var aL, ad, do, dp, dq, dr, aM, ae, ds, dt, du, dv, aN, af, dw, dx int32
	var dy, dz, aO, ag, dA, dB, dC, dD, aP, r, dE, dF, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, dO, aQ, Q, dP, dQ, dR, dS, dT, aR, v, dU, dV int32
	var dW, dX, dY, dZ, d0, d1, d2, d3, aS, ah, d4, d5, d6, d7, aT, s int32
	var d8, d9, ea, eb, aU, ec, ed, ee, ef, eg, eh, aV, g, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, aW, es, aX, et, eu, ev, ew, ex, ey int32
	var ez, eA, eB, aY, ai, eC, eD, eE, eF, aZ, aj, eG, eH, eI, eJ, a0 int32
	var ak, eK, eL, eM, eN, a1, al, eO, eP, eQ, eR, a2, am, eS, eT, eU int32
	var eV, a3, an, eW, eX, eY, eZ, a4, ao, e0, e1, e2, e3, a5, R, e4 int32
	var e5, e6, e7, e8, a6, G, e9, fa, fb, fc, fd, fe, a7, S, ff, fg int32
	var fh, fi, fj, a8, x, fk, fl, fm, fn, fo, fp, fq, fr, fs, a9, E int32
	var ft, fu, fv, fw, fx, fy, fz, ba, H, fA, fB, bb, fC, fD, fE, bc int32
	var T, fF, fG, fH, fI, fJ, bd, F, fK, fL, fM, fN, fO, fP, fQ, be int32
	var p, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, bf, I int32
	var f4, f5, f6, f7, f8, f9, bg, y, ga, gb, gc, gd, ge, gf, gg, gh int32
	var bh, U, gi, gj, gk, gl, gm, bi, A, gn, gp, gq, gr, gs, gt, gu int32
	var gv, bj, J, gw, gx, gy, gz, gA, gB, bk, K, gC, gD, gE, gF, gG int32
	var gH, bl, w, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, bm, h, gS int32
	var gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8 int32
	var g9, ha, hb, hc, bn, L, hd, he, hf, hg, hh, hi, bo, j, hj, hk int32
	var hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, bp int32
	var hA, hB, hC, bq, N, hD, hE, hF, hG, hH, br, B, hI, hJ, hK, hL int32
	var hM, hN, hO, hP, bs, V, hQ, bt, hR, hS, hT, bu, ap, hU, hV, hW int32
	var hX, bv, C, hY, hZ, h0, h1, h2, h3, h4, h5, bw, e, h6, h7, h8 int32
	var h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip int32
	var iq, ir, au, is, it, iu, bx, l, iv, iw, ix, iy, iz, iA, iB, iC int32
	var iD, iE, iF, iG, iH, iI, by, iJ, iK, iL, bz, O, iM, iN, iO, iP int32
	var iQ, iR, bA, t, iS, iT, iU, iV, iW, iX, iY, bB, iZ, i0, i1, bC int32
	var q, i2, i3, i4, i5, bD, av, i6, i7, i8, i9, ja, jb, bE, W, jc int32
	var jd, je, jf, jg, bF, X, jh, ji, jj, jk, jl, bG, D, jm, jn, jo int32
	var jp, bH, jq, jr, js, bI, z, jt, ju, jv, jw, jx, jy, jz, jA, jB int32
	var bJ, k, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, aw, jO int32
	var jP, jQ, jR, jS, jT, bK, i, jU, jV, jW, jX, jY, jZ, j0, j1, j2 int32
	var j3, bL, j4, j5, j6, bM, j7, j8, j9, ka, kb, kc, kd, bN, f, ke int32
	var kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku int32
	var kv, aq, kw, kx, ky, kz, kA, bO, Y, kB, kC, kD, kE, kF, bP, n int32
	var kG, kH, bQ, kI, kJ, kK, kL, kM, bR, kN, kO, kP, kQ, kR, bS, bT int32
	var bU, ax, bV, ay, bW, bX, ar int32
	var kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7 int64
	var k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln int64
	var lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD int64
	var lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT int64
	var lU, lV, lW, lX, lY, lZ int64
	bY = m.G0
	b = bY - 672
	m.G0 = b
	az = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		ar = az
		goto b
	}
	Z = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = bZ
	kS = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = kS
	b0 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[114])))
	b1 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[115])))
	b2 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[116])))
	aA = Fn4608(m, b+520, b+528, b0, b1, b2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[117]))) = aA
	if aA == 0 {
		goto a
	}
	aa = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = b3
	kT = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = kT
	b4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[114])))
	b5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[120])))
	b6 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[121])))
	aB = Fn4608(m, b+512, b+528, b4, b5, b6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[122]))) = aB
	if aB == 0 {
		goto a
	}
	ab = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = b7
	kU = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = kU
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[114])))
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[115])))
	ca = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[116])))
	aC = Fn4608(m, b+504, b+528, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[125]))) = aC
	if aC == 0 {
		goto a
	}
	o = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = ck
	kV = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = kV
	cl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[114])))
	cm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[137])))
	cn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[138])))
	aD = Fn4608(m, b+496, b+528, cl, cm, cn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[139]))) = aD
	if aD == 0 {
		goto a
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = aE
	as = m.G1
	kW = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = kW
	co = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[114])))
	cp = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[120])))
	cq = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[141])))
	aF = Fn4608(m, b+488, b+528, co, cp, cq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[142]))) = aF
	if aF == aE {
		goto a
	}
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = aG
	at = m.G1
	kX = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = kX
	cr = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[114])))
	cs = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[120])))
	ct = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[144])))
	aH = Fn4608(m, b+480, b+528, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[145]))) = aH
	if aH == aG {
		goto a
	}
	d = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = cH
	kY = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = kY
	cI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[179])))
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[180])))
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[114])))
	kZ = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = kZ
	aI = Fn4608(m, b+472, b+528, c4, c3, c2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182]))) = aI
	if aI == 0 {
		goto a
	}
	ac = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = c5
	k0 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k0
	c6 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[114])))
	c7 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[115])))
	c8 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[185])))
	aJ = Fn4608(m, b+464, b+528, c6, c7, c8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[186]))) = aJ
	if aJ == 0 {
		goto a
	}
	u = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = da
	db = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = de
	df = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[114])))
	dh = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[193])))
	di = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[194])))
	k1 = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k1
	aK = Fn4608(m, b+456, b+528, dg, dh, di, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[196]))) = aK
	if aK == 0 {
		goto a
	}
	P = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = dk
	k2 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = k2
	dl = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[114])))
	dm = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[115])))
	dn = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[200])))
	aL = Fn4608(m, b+448, b+528, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[201]))) = aL
	if aL == 0 {
		goto a
	}
	ad = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = do
	k3 = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = k3
	dp = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[114])))
	dq = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[115])))
	dr = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[204])))
	aM = Fn4608(m, b+440, b+528, dp, dq, dr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[205]))) = aM
	if aM == 0 {
		goto a
	}
	ae = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ds
	k4 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = k4
	dt = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[114])))
	du = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[115])))
	dv = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[207])))
	aN = Fn4608(m, b+432, b+528, dt, du, dv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[208]))) = aN
	if aN == 0 {
		goto a
	}
	af = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dw
	k5 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k5
	dx = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[114])))
	dy = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[115])))
	dz = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[204])))
	aO = Fn4608(m, b+424, b+528, dx, dy, dz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[210]))) = aO
	if aO == 0 {
		goto a
	}
	ag = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dA
	k6 = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = k6
	dB = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[114])))
	dC = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[115])))
	dD = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[213])))
	aP = Fn4608(m, b+416, b+528, dB, dC, dD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[214]))) = aP
	if aP == 0 {
		goto a
	}
	r = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[114])))
	dN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[219])))
	dO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[220])))
	k7 = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k7
	aQ = Fn4608(m, b+408, b+528, dM, dN, dO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[222]))) = aQ
	if aQ == 0 {
		goto a
	}
	Q = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = dQ
	k8 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = k8
	dR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[114])))
	dS = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[226])))
	dT = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[227])))
	aR = Fn4608(m, b+400, b+528, dR, dS, dT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[228]))) = aR
	if aR == 0 {
		goto a
	}
	v = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[114])))
	d2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[231])))
	d3 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[232])))
	k9 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k9
	aS = Fn4608(m, b+392, b+528, d1, d2, d3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[234]))) = aS
	if aS == 0 {
		goto a
	}
	ah = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = d4
	la = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = la
	d5 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[114])))
	d6 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[115])))
	d7 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[237])))
	aT = Fn4608(m, b+384, b+528, d5, d6, d7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[238]))) = aT
	if aT == 0 {
		goto a
	}
	s = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = eb
	aU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = aU
	ec = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[114])))
	eg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[241])))
	eh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[242])))
	lb = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = lb
	aV = Fn4608(m, b+376, b+528, ef, eg, eh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[244]))) = aV
	if aV == 0 {
		goto a
	}
	g = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = el
	em = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = em
	en = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = er
	aW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = aW
	es = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = es
	aX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = aX
	et = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = aW
	ex = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[254])))
	eA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[255])))
	eB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114])))
	lc = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = lc
	aY = Fn4608(m, b+368, b+528, eB, eA, ez, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[257]))) = aY
	if aY == 0 {
		goto a
	}
	ai = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eC
	ld = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ld
	eD = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[114])))
	eE = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[115])))
	eF = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[259])))
	aZ = Fn4608(m, b+360, b+528, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[260]))) = aZ
	if aZ == 0 {
		goto a
	}
	aj = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eG
	le = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = le
	eH = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[114])))
	eI = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[115])))
	eJ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[262])))
	a0 = Fn4608(m, b+352, b+528, eH, eI, eJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[263]))) = a0
	if a0 == 0 {
		goto a
	}
	ak = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eK
	lf = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = lf
	eL = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[114])))
	eM = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[115])))
	eN = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[265])))
	a1 = Fn4608(m, b+344, b+528, eL, eM, eN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[266]))) = a1
	if a1 == 0 {
		goto a
	}
	al = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eO
	lg = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lg
	eP = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[114])))
	eQ = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[115])))
	eR = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[268])))
	a2 = Fn4608(m, b+336, b+528, eP, eQ, eR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[269]))) = a2
	if a2 == 0 {
		goto a
	}
	am = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eS
	lh = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = lh
	eT = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[114])))
	eU = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[115])))
	eV = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[271])))
	a3 = Fn4608(m, b+328, b+528, eT, eU, eV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[272]))) = a3
	if a3 == 0 {
		goto a
	}
	an = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eW
	li = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = li
	eX = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[114])))
	eY = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[115])))
	eZ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[274])))
	a4 = Fn4608(m, b+320, b+528, eX, eY, eZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[275]))) = a4
	if a4 == 0 {
		goto a
	}
	ao = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = e0
	lj = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = lj
	e1 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[114])))
	e2 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[115])))
	e3 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[277])))
	a5 = Fn4608(m, b+312, b+528, e1, e2, e3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[278]))) = a5
	if a5 == 0 {
		goto a
	}
	R = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = e5
	lk = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = lk
	e6 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[114])))
	e7 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[282])))
	e8 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[283])))
	a6 = Fn4608(m, b+304, b+528, e6, e7, e8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[284]))) = a6
	if a6 == 0 {
		goto a
	}
	G = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fb
	ll = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ll
	fc = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[114])))
	fd = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[288])))
	fe = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[289])))
	a7 = Fn4608(m, b+296, b+528, fc, fd, fe, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[290]))) = a7
	if a7 == 0 {
		goto a
	}
	S = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fg
	lm = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = lm
	fh = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[114])))
	fi = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[293])))
	fj = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[294])))
	a8 = Fn4608(m, b+288, b+528, fh, fi, fj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[295]))) = a8
	if a8 == 0 {
		goto a
	}
	x = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = fp
	ln = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ln
	fq = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[114])))
	fr = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[301])))
	fs = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[302])))
	a9 = Fn4608(m, b+280, b+528, fq, fr, fs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[303]))) = a9
	if a9 == 0 {
		goto a
	}
	E = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = fw
	lo = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = lo
	fx = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[114])))
	fy = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[308])))
	fz = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[309])))
	ba = Fn4608(m, b+272, b+528, fx, fy, fz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[310]))) = ba
	if ba == 0 {
		goto a
	}
	H = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fB
	bb = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = bb
	lp = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = lp
	fC = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[114])))
	fD = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[313])))
	fE = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[314])))
	bc = Fn4608(m, b+264, b+528, fC, fD, fE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[315]))) = bc
	if bc == 0 {
		goto a
	}
	T = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fG
	lq = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = lq
	fH = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[114])))
	fI = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[317])))
	fJ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[318])))
	bd = Fn4608(m, b+256, b+528, fH, fI, fJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[319]))) = bd
	if bd == 0 {
		goto a
	}
	F = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = fN
	lr = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = lr
	fO = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[114])))
	fP = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[323])))
	fQ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[324])))
	be = Fn4608(m, b+248, b+528, fO, fP, fQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[325]))) = be
	if be == 0 {
		goto a
	}
	p = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = f0
	ls = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ls
	f1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[114])))
	f2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[334])))
	f3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[335])))
	bf = Fn4608(m, b+240, b+528, f1, f2, f3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[336]))) = bf
	if bf == 0 {
		goto a
	}
	I = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = f6
	lt = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = lt
	f7 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[114])))
	f8 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[340])))
	f9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[341])))
	bg = Fn4608(m, b+232, b+528, f7, f8, f9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[342]))) = bg
	if bg == 0 {
		goto a
	}
	y = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = gd
	lu = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = lu
	ge = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ge
	lv = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[347])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lv
	gf = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[114])))
	gg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[348])))
	gh = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[349])))
	bh = Fn4608(m, b+224, b+528, gf, gg, gh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[350]))) = bh
	if bh == 0 {
		goto a
	}
	U = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gj
	lw = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lw
	gk = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[114])))
	gl = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[352])))
	gm = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[353])))
	bi = Fn4608(m, b+216, b+528, gk, gl, gm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[354]))) = bi
	if bi == 0 {
		goto a
	}
	A = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gs
	lx = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[355])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = lx
	gt = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[114])))
	gu = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[356])))
	gv = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[357])))
	bj = Fn4608(m, b+208, b+528, gt, gu, gv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[358]))) = bj
	if bj == 0 {
		goto a
	}
	J = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gy
	ly = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[361])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ly
	gz = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[114])))
	gA = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[362])))
	gB = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[363])))
	bk = Fn4608(m, b+200, b+528, gz, gA, gB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[364]))) = bk
	if bk == 0 {
		goto a
	}
	K = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gE
	lz = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[366])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = lz
	gF = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[114])))
	gG = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[367])))
	gH = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[368])))
	bl = Fn4608(m, b+192, b+528, gF, gG, gH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[369]))) = bl
	if bl == 0 {
		goto a
	}
	w = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[114])))
	gQ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[372])))
	gR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[373])))
	lA = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[374])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = lA
	bm = Fn4608(m, b+184, b+528, gP, gQ, gR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[375]))) = bm
	if bm == 0 {
		goto a
	}
	h = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = g5
	lB = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = lB
	g6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[387])))
	hb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[388])))
	hc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[114])))
	lC = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[389])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = lC
	bn = Fn4608(m, b+176, b+528, hc, hb, ha, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[390]))) = bn
	if bn == 0 {
		goto a
	}
	L = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = hf
	lD = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[391])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lD
	hg = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[114])))
	hh = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[392])))
	hi = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[393])))
	bo = Fn4608(m, b+168, b+528, hg, hh, hi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[394]))) = bo
	if bo == 0 {
		goto a
	}
	j = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = hz
	bp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = bp
	hA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[403])))
	hB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[404])))
	hC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[114])))
	lE = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[405])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = lE
	bq = Fn4608(m, b+160, b+528, hC, hB, hA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[406]))) = bq
	if bq == 0 {
		goto a
	}
	N = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hE
	lF = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[396])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = lG
	hF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[114])))
	hG = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[408])))
	hH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[409])))
	br = Fn4608(m, b+152, b+528, hF, hG, hH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[410]))) = br
	if br == 0 {
		goto a
	}
	B = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = hM
	lH = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[412])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lH
	hN = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[114])))
	hO = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[413])))
	hP = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[414])))
	bs = Fn4608(m, b+144, b+528, hN, hO, hP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[415]))) = bs
	if bs == 0 {
		goto a
	}
	V = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hQ
	bt = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = bt
	lI = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[416])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = lI
	hR = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[114])))
	hS = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[417])))
	hT = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[418])))
	bu = Fn4608(m, b+136, b+528, hR, hS, hT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[419]))) = bu
	if bu == 0 {
		goto a
	}
	ap = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hU
	lJ = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[420])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lJ
	hV = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[114])))
	hW = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[421])))
	hX = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[422])))
	bv = Fn4608(m, b+128, b+528, hV, hW, hX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[423]))) = bv
	if bv == 0 {
		goto a
	}
	C = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = h2
	lK = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[424])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = lK
	h3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[114])))
	h4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[425])))
	h5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[426])))
	bw = Fn4608(m, b+120, b+528, h3, h4, h5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[427]))) = bw
	if bw == 0 {
		goto a
	}
	e = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = il
	im = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = im
	in = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = in
	io = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ir
	lL = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[436])))
	*(*int64)(unsafe.Add(a, uint32(b)+612)) = lL
	au = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = au
	is = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	it = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[437])))
	iu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[438])))
	lM = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[439])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lM
	bx = Fn4608(m, b+112, b+528, is, it, iu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[440]))) = bx
	if bx == 0 {
		goto a
	}
	l = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = iy
	iz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = iI
	by = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = by
	lN = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[441])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = lN
	iJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[114])))
	iK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[442])))
	iL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[443])))
	bz = Fn4608(m, b+104, b+528, iJ, iK, iL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[444]))) = bz
	if bz == 0 {
		goto a
	}
	O = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = iO
	lO = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[445])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = lO
	iP = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[114])))
	iQ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[446])))
	iR = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[447])))
	bA = Fn4608(m, b+96, b+528, iP, iQ, iR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[448]))) = bA
	if bA == 0 {
		goto a
	}
	t = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = iX
	iY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = iY
	bB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = bB
	iZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[114])))
	i0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[452])))
	i1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[453])))
	lP = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[454])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = lP
	bC = Fn4608(m, b+88, b+528, iZ, i0, i1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[455]))) = bC
	if bC == 0 {
		goto a
	}
	q = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[457])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = i5
	bD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = bD
	av = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = av
	i6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = i6
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = av
	i7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = i8
	lQ = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lQ
	i9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[114])))
	ja = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[459])))
	jb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[460])))
	bE = Fn4608(m, b+80, b+528, i9, ja, jb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[461]))) = bE
	if bE == 0 {
		goto a
	}
	W = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jd
	lR = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[462])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = lR
	je = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[114])))
	jf = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[463])))
	jg = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[464])))
	bF = Fn4608(m, b+72, b+528, je, jf, jg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[465]))) = bF
	if bF == 0 {
		goto a
	}
	X = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = ji
	lS = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[466])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lS
	jj = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[114])))
	jk = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[467])))
	jl = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[468])))
	bG = Fn4608(m, b+64, b+528, jj, jk, jl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[469]))) = bG
	if bG == 0 {
		goto a
	}
	D = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = jp
	bH = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = bH
	lT = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[471])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = lT
	jq = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[114])))
	jr = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[472])))
	js = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[473])))
	bI = Fn4608(m, b+56, b+528, jq, jr, js, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[474]))) = bI
	if bI == 0 {
		goto a
	}
	z = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jy
	lU = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[475])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = lU
	jz = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[114])))
	jA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[476])))
	jB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[477])))
	bJ = Fn4608(m, b+48, b+528, jz, jA, jB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[478]))) = bJ
	if bJ == 0 {
		goto a
	}
	k = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = jE
	jF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[482])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[483])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[484])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[485])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[486])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = jN
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = aw
	jO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = jP
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = aw
	jQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = jQ
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = aw
	jR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[114])))
	jS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[487])))
	jT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[488])))
	lV = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[489])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = lV
	bK = Fn4608(m, b+40, b+528, jR, jS, jT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[490]))) = bK
	if bK == 0 {
		goto a
	}
	i = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[491])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[483])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[484])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[492])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[493])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[494])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = j3
	bL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = bL
	j4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[495])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[486])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = j6
	bM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = bM
	j7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = j8
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = bL
	j9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ka
	kb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[496])))
	kc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[497])))
	kd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[114])))
	lW = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = lW
	bN = Fn4608(m, b+32, b+528, kd, kc, kb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[499]))) = bN
	if bN == 0 {
		goto a
	}
	f = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[500])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = kh
	ki = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[501])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[502])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = kl
	km = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[493])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = km
	kn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[504])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[505])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[484])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = kr
	ks = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[506])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[507])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[508])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[509])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = kv
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = aq
	kw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = kw
	kx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = kx
	ky = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[510])))
	kz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[511])))
	kA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114])))
	lX = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[512])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = lX
	bO = Fn4608(m, b+24, b+528, kA, kz, ky, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[513]))) = bO
	if bO == 0 {
		goto a
	}
	Y = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[514])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = kC
	lY = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[515])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = lY
	kD = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[114])))
	kE = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[516])))
	kF = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[517])))
	bP = Fn4608(m, b+16, b+528, kD, kE, kF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[518]))) = bP
	if bP == 0 {
		goto a
	}
	n = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = kG
	kH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = kH
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = bQ
	kI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = kL
	kM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[519])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = kM
	bR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = bQ
	kN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = kN
	kO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = kO
	lZ = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[520])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = lZ
	kP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[114])))
	kQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[521])))
	kR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[522])))
	bS = Fn4608(m, b+8, b+528, kP, kQ, kR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[523]))) = bS
	if bS == 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		ar = 0
		goto b
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bU
	ax = 0
	if bU == ax {
		bX = ax
		goto c
	}
	ar = ax
b:
	m.G0 = b + 672
	return ar
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ar = bX
	goto b
a:
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		ar = az
		goto b
	}
	ay = -1
	bW = bV + ay
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	if bW != 0 {
		ar = ay
		goto b
	}
	bX = ay
	goto c
}
func Fn5003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k4, b, fa, k5, dR, dS, fb, k6, k7, fc, k8, fd, k9, fe, dT, la int32
	var cH, lb, lc, ld, cI, ff, fg, dU, fh, le, fi, lf, fj, I, fk, h int32
	var lg, dV, lh, bp, fl, cJ, li, lj, lk, cK, fm, fn, fo, fp, ll, lm int32
	var ln, fq, J, lo, lp, dW, dX, fr, fs, ft, fu, fv, aG, bq, fw, fx int32
	var c, fy, fz, fA, fB, dY, fC, fD, lq, lr, ls, fE, lt, fF, fG, fH int32
	var lu, fI, lv, fJ, lw, lx, aa, fK, fL, fM, fN, ly, fO, lz, fP, lA int32
	var lB, p, lC, fQ, lD, fR, dZ, lE, lF, d0, fS, lG, lH, lI, lJ, fT int32
	var fU, cL, fV, fW, fX, fY, d, lK, fZ, lL, f0, lM, lN, K, lO, f1 int32
	var lP, f2, lQ, lR, f, T, f3, f4, lS, f5, lT, f6, lU, lV, L, f7 int32
	var lW, d1, lX, br, f8, f9, lY, lZ, l4, ga, N, l5, gb, l6, gc, l7 int32
	var l8, ab, gd, cM, ge, gf, gg, d2, gh, gi, gj, gk, gl, l9, d3, ma int32
	var bs, gm, gn, mb, mc, md, gp, ac, gq, gr, gs, bt, gt, gu, d4, me int32
	var d5, bu, gv, gw, l, mf, gx, mg, d6, mh, bv, gy, gz, mi, mj, mk int32
	var gA, ad, gB, gC, gD, ml, gE, mm, gF, mn, mo, t, gG, cN, gH, mp int32
	var gI, gJ, bw, mq, mr, gK, gL, gM, gN, ae, gO, ms, bx, mt, mu, mv int32
	var mw, mx, w, gP, gQ, gR, gS, my, mz, d7, by, cO, gT, d8, gU, gV int32
	var d9, mA, mB, x, gW, gX, gY, mC, mD, mE, mF, gZ, g0, g1, g2, g3 int32
	var g4, g5, O, g6, mG, ea, mH, bz, g7, g8, mI, mJ, mK, g9, u, mL int32
	var ha, hb, hc, hd, mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV, U, bA int32
	var he, mW, hf, mX, hg, mY, mZ, aH, m0, m1, eb, ec, hh, hi, hj, hk int32
	var hl, bB, hm, aI, hn, q, ho, hp, hq, hr, hs, ht, hu, hv, hw, m2 int32
	var m3, hx, hy, hz, hA, cP, m4, hB, m5, ed, cQ, cR, cS, hC, bC, n int32
	var cT, af, ag, m6, m7, hD, m8, ee, hE, ef, hF, eg, hG, eh, hH, hI int32
	var m9, na, nb, hJ, hK, hL, hM, y, hN, hO, hP, P, hQ, hR, nc, ei int32
	var nd, ej, hS, hT, cU, ek, el, em, en, eo, g, ne, hU, nf, hV, ng int32
	var nh, j, hW, ni, nj, nk, nl, hX, hY, cV, hZ, ah, h0, V, bD, h1 int32
	var h2, bE, h3, ep, cW, e, h4, nm, nn, eq, bF, h5, h6, h7, h8, h9 int32
	var no, ia, np, ib, nq, ic, nr, ns, ai, cX, id, nt, nu, bG, ie, ig int32
	var ih, ii, nv, nw, z, ij, ik, il, im, nx, ny, nz, nA, in, io, ip int32
	var iq, ir, is, it, er, iu, iv, iw, nB, ix, nC, iy, nD, nE, r, nF int32
	var iz, iA, nG, iB, nH, iC, nI, nJ, aj, iD, nK, nL, iE, iF, iG, iH int32
	var iI, i, iJ, iK, nM, nN, bH, iL, iM, iN, iO, nO, nP, cY, nQ, cZ int32
	var nR, nS, c0, bI, iP, es, nT, nU, nV, Q, R, o, et, iQ, iR, nW int32
	var iS, c1, eu, W, iT, X, nX, k, iU, iV, nY, nZ, iW, iX, c2, iY int32
	var n0, iZ, ev, i0, i1, bJ, n1, n2, n3, n4, ew, i2, i3, n5, n6, n7 int32
	var c3, i4, ex, i5, i6, i7, ey, bK, bL, i8, i9, s, ja, jb, n8, ez int32
	var ak, bM, jc, n9, oa, jd, je, jf, jg, jh, v, al, ji, jj, jk, jl int32
	var ob, eA, jm, oc, od, c4, jn, oe, of, eB, jo, jp, jq, jr, js, jt int32
	var ju, jv, jw, og, jx, oh, jy, oi, oj, c5, Y, jz, ok, jA, jB, bN int32
	var jC, jD, jE, jF, jG, jH, ol, jI, jJ, om, on, oo, jK, c6, jL, aJ int32
	var aK, bO, aL, aM, aN, bP, jM, eC, eD, eE, eF, jN, jO, jP, jQ, jR int32
	var eG, eH, eI, eJ, eK, bQ, bR, bS, bT, jS, jT, jU, jV, jW, jX, jY int32
	var jZ, j0, j1, c7, c8, c9, aO, j2, j3, j4, j5, Z, am, an, ao, ap int32
	var j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl int32
	var km, kn, ko, kp, kq, kr, ks, kt, ku, eL, eM, eN, eO, eP, eQ, eR int32
	var eS, eT, eU, eV, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, kv, kw, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, kx, ky, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, dn, do, dp, dq, dr, ds, dt, du int32
	var dv, dw, dx, kz, kA, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, kB, kC, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, cd, aq, ce, kD, kE, cf, cg, ch, ci int32
	var cj, ck, cl, cm, cn, co, kF, kG, ar, as, at, au, av, aw, ax, ay int32
	var az, kH, kI, A, B, C, D, E, F, G, H, dK, kJ, kK, eW, dL int32
	var dM, dN, dO, eX, eY, eZ, e0, e1, kL, cp, cq, cr, cs, ct, cu, cv int32
	var cw, kM, e2, e3, e4, e5, e6, e7, e8, e9, cx, cy, cz, cA, cB, cC int32
	var cD, cE, kN, kO, aA, aB, S, aC, aD, aE, aF, kP, kQ, kR, kS, kT int32
	var kU, kV, kW, kX, kY, dP, kZ, k0, dQ, k1, k2, cF, cG int32
	var op, k3 int64
	_, _, _, _, _, _, _ = ld, lk, mq, mB, n4, n7, oo
	k4 = m.G0
	b = k4 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	fa = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[524])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k5
	op = *(*int64)(unsafe.Add(a, uint32(fa)+uint32(_consts[525])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = op
	if l3 == 0 {
		goto Z
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dR < 0 {
		goto w
	}
	if dR == 0 {
		goto Z
	}
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto bt
	default:
	}
bu:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	cJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cJ + 23046
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cJ + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cJ + 99017
	li = m.G26
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = m.Env.PyErr_Format(m, lj, cJ+98397, b+48)
	a = m.M
k:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cK == 0 {
		goto x
	}
	fm = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < fm {
		goto x
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = fn
	if fn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
x:
	fo = m.G1
	Fn4607(m, fo+23019, 1577, fo+1913)
	a = m.M
	cF = 0
	cG = b
l:
	m.G0 = cG + 128
	return cF
m:
	if aD == 0 {
		goto y
	}
	kP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < kP {
		goto y
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = kQ
	if kQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
y:
	if aB == 0 {
		goto z
	}
	kR = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < kR {
		goto z
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = kS
	if kS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
z:
	if aE == 0 {
		goto A
	}
	kT = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kT {
		goto A
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = kU
	if kU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
A:
	if aF == 0 {
		goto B
	}
	kV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < kV {
		goto B
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = kW
	if kW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
B:
	if aC == 0 {
		goto C
	}
	kX = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kX {
		goto C
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kY
	if kY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
C:
	dP = *(*int32)(unsafe.Add(a, uint32(S)+104))
	if dP == 0 {
		goto D
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < kZ {
		goto D
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = k0
	if k0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
D:
	dQ = *(*int32)(unsafe.Add(a, uint32(S)+108))
	if dQ == 0 {
		cF = aA
		cG = S
		goto l
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < k1 {
		cF = aA
		cG = S
		goto l
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = k2
	if k2 != 0 {
		cF = aA
		cG = S
		goto l
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
	cF = aA
	cG = S
	goto l
E:
	kN = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < kN {
		aA = cy
		aB = cz
		S = cA
		aC = cB
		aD = cC
		aE = cD
		aF = cE
		goto m
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = kO
	if kO != 0 {
		aA = cy
		aB = cz
		S = cA
		aC = cB
		aD = cC
		aE = cD
		aF = cE
		goto m
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
	aA = cy
	aB = cz
	S = cA
	aC = cB
	aD = cC
	aE = cD
	aF = cE
	goto m
ab:
	if e2 == 0 {
		aA = e3
		aB = e4
		S = e5
		aC = e6
		aD = e7
		aE = e8
		aF = e9
		goto m
	}
	cx = e2
	cy = e3
	cz = e4
	cA = e5
	cB = e6
	cC = e7
	cD = e8
	cE = e9
	goto E
c:
	kM = m.G1
	Fn4607(m, kM+23019, cv, kM+1913)
	a = m.M
	e2 = cp
	e3 = 0
	e4 = cq
	e5 = cr
	e6 = cs
	e7 = ct
	e8 = cu
	e9 = cw
	goto ab
F:
	kL = 0
	cp = eX
	cq = eY
	cr = b
	cs = kL
	ct = eZ
	cu = e0
	cv = e1
	cw = kL
	goto c
n:
	eX = dL
	eY = dM
	eZ = dN
	e0 = 0
	e1 = dO
	goto F
ac:
	eW = 0
	dL = eW
	dM = eW
	dN = eW
	dO = 1581
	goto n
G:
	lo = *(*int32)(unsafe.Add(a, uint32(J)+4))
	lp = m.G32
	if lo == lp {
		goto bv
	}
	fv = b + 116
	aG = 0
	bq = J
	fw = -2147483647
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG
	fx = 0
	c = Fn4603(m, bq, fv, fw, fx)
	a = m.M
	if aG == fx {
		goto H
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fy {
		goto H
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fz
	if fz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
H:
	fA = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fA {
		goto ad
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fB
	if fB != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ad:
	dY = 0
	if c != 0 {
		goto bx
	}
	fC = 0
	dL = fC
	dM = dY
	dN = fC
	dO = 1581
	goto n
by:
	fp = m.Env.PyErr_Occurred(m)
	a = m.M
	if fp == 0 {
		goto bz
	}
	ll = m.G8
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	ln = m.Env.PyErr_GivenExceptionMatches(m, fp, lm)
	a = m.M
	if ln == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	fq = Fn4614(m, dV)
	a = m.M
	if fq == 0 {
		goto ac
	}
	J = fq
	goto G
I:
	fk = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b)+104))
	lg = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[526])))
	dV = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[516])))
	lh = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, lg, dV, lh)
	a = m.M
	if bp == 0 {
		goto by
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fl {
		J = bp
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = fl + 1
	J = bp
	goto G
Z:
	if l2 != 1 {
		goto bu
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l1)))
	fh = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < fh {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = fh + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dU
	le = m.G34
	fi = *(*int32)(unsafe.Add(a, uint32(le)))
	if 1073741823 < fi {
		goto bB
	}
	lf = m.G34
	*(*int32)(unsafe.Add(a, uint32(lf))) = fi + 1
bB:
	fj = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fj
	I = fj
	goto I
w:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cI == 0 {
		goto k
	}
	ff = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ff {
		goto k
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = fg
	if fg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	goto k
aa:
	k6 = m.G1
	k7 = Fn4873(m, l3, l1+l2<<2, b+112, b+104, l2, dR, k6+23046)
	a = m.M
	if k7 < 0 {
		goto w
	}
	fc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if fc != 0 {
		dT = fc
		goto bC
	}
	k8 = m.G34
	fd = *(*int32)(unsafe.Add(a, uint32(k8)))
	if 1073741823 < fd {
		goto bD
	}
	k9 = m.G34
	*(*int32)(unsafe.Add(a, uint32(k9))) = fd + 1
bD:
	fe = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fe
	dT = fe
bC:
	if l2 != 0 {
		I = dT
		goto I
	}
	la = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if la != 0 {
		I = dT
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	cH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cH + 23046
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cH + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cH + 99017
	lb = m.G26
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = m.Env.PyErr_Format(m, lc, cH+98397, b+80)
	a = m.M
	goto w
bt:
	dS = *(*int32)(unsafe.Add(a, uint32(l1)))
	fb = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < fb {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = fb + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dS
	goto aa
bv:
	dW = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fr = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < fr {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = fr + 1
bF:
	fs = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < fs {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = fs + 1
bG:
	ft = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ft {
		goto ae
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fu
	if fu != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ae:
	fv = b + 112
	aG = dX
	bq = dW
	fw = 2
	goto bw
bx:
	fD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fD {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fD + 1
bH:
	lq = m.G5
	lr = m.G34
	ls = m.G33
	fE = base.B2i32(I == ls) | (base.B2i32(I == lr) | base.B2i32(I == lq))
	if fE != 1 {
		goto bI
	}
	lt = m.G33
	fH = base.B2i32(I == lt)
bJ:
	if fH == 0 {
		d = c
		goto d
	}
	lu = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[198])))
	lv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(lv)+72))
	if fJ == 0 {
		goto bK
	}
	lw = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, h, fI)
	a = m.M
	aa = lw
bL:
	if aa != 0 {
		goto bM
	}
	kJ = dY
	kK = 1583
bN:
	dL = c
	dM = kJ
	dN = c
	dO = kK
	goto n
bI:
	fF = 0
	fG = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if fF <= fG {
		fH = fG
		goto bJ
	}
	eX = c
	eY = 0
	eZ = c
	e0 = fF
	e1 = 1583
	goto F
o:
	eX = c
	eY = f
	eZ = d
	e0 = 0
	e1 = dK
	goto F
a:
	cp = A
	cq = F
	cr = B
	cs = H
	ct = C
	cu = D
	cv = E
	cw = G
	goto c
p:
	if az == 0 {
		A = ar
		B = as
		C = at
		D = au
		E = av
		F = aw
		G = ax
		H = ay
		goto a
	}
	kH = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kH {
		A = ar
		B = as
		C = at
		D = au
		E = av
		F = aw
		G = ax
		H = ay
		goto a
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = kI
	if kI != 0 {
		A = ar
		B = as
		C = at
		D = au
		E = av
		F = aw
		G = ax
		H = ay
		goto a
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	A = ar
	B = as
	C = at
	D = au
	E = av
	F = aw
	G = ax
	H = ay
	goto a
J:
	kF = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < kF {
		ar = cf
		as = cg
		at = ch
		au = ci
		av = cj
		aw = cl
		ax = cm
		ay = cn
		az = co
		goto p
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = kG
	if kG != 0 {
		ar = cf
		as = cg
		at = ch
		au = ci
		av = cj
		aw = cl
		ax = cm
		ay = cn
		az = co
		goto p
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	ar = cf
	as = cg
	at = ch
	au = ci
	av = cj
	aw = cl
	ax = cm
	ay = cn
	az = co
	goto p
q:
	if aq == 0 {
		goto K
	}
	kD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kD {
		goto K
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = kE
	if kE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
K:
	if ca == 0 {
		ar = b5
		as = b6
		at = b7
		au = b8
		av = b9
		aw = cb
		ax = cc
		ay = cd
		az = ce
		goto p
	}
	cf = b5
	cg = b6
	ch = b7
	ci = b8
	cj = b9
	ck = ca
	cl = cb
	cm = cc
	cn = cd
	co = ce
	goto J
af:
	kB = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < kB {
		b5 = dy
		b6 = dz
		b7 = dA
		b8 = dB
		b9 = dC
		ca = dD
		cb = dE
		cc = dF
		cd = dG
		aq = dI
		ce = dJ
		goto q
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = kC
	if kC != 0 {
		b5 = dy
		b6 = dz
		b7 = dA
		b8 = dB
		b9 = dC
		ca = dD
		cb = dE
		cc = dF
		cd = dG
		aq = dI
		ce = dJ
		goto q
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
	b5 = dy
	b6 = dz
	b7 = dA
	b8 = dB
	b9 = dC
	ca = dD
	cb = dE
	cc = dF
	cd = dG
	aq = dI
	ce = dJ
	goto q
e:
	if bm == 0 {
		b5 = bd
		b6 = be
		b7 = bf
		b8 = bg
		b9 = bh
		ca = bi
		cb = bj
		cc = bk
		cd = bl
		aq = bn
		ce = bo
		goto q
	}
	dy = bd
	dz = be
	dA = bf
	dB = bg
	dC = bh
	dD = bi
	dE = bj
	dF = bk
	dG = bl
	dH = bm
	dI = bn
	dJ = bo
	goto af
ag:
	kz = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < kz {
		bd = c
		be = b
		bf = do
		bg = dp
		bh = dq
		bi = dr
		bj = ds
		bk = dt
		bl = du
		bm = dv
		bn = dw
		bo = dx
		goto e
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = kA
	if kA != 0 {
		bd = c
		be = b
		bf = do
		bg = dp
		bh = dq
		bi = dr
		bj = ds
		bk = dt
		bl = du
		bm = dv
		bn = dw
		bo = dx
		goto e
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
	bd = c
	be = b
	bf = do
	bg = dp
	bh = dq
	bi = dr
	bj = ds
	bk = dt
	bl = du
	bm = dv
	bn = dw
	bo = dx
	goto e
r:
	if bU == 0 {
		bd = c
		be = b
		bf = bV
		bg = bW
		bh = bX
		bi = bY
		bj = bZ
		bk = b0
		bl = b1
		bm = b2
		bn = b3
		bo = b4
		goto e
	}
	dn = bU
	do = bV
	dp = bW
	dq = bX
	dr = bY
	ds = bZ
	dt = b0
	du = b1
	dv = b2
	dw = b3
	dx = b4
	goto ag
s:
	kx = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kx {
		bU = a2
		bV = a3
		bW = a4
		bX = a5
		bY = a6
		bZ = a7
		b0 = a8
		b1 = a9
		b2 = ba
		b3 = bb
		b4 = bc
		goto r
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ky
	if ky != 0 {
		bU = a2
		bV = a3
		bW = a4
		bX = a5
		bY = a6
		bZ = a7
		b0 = a8
		b1 = a9
		b2 = ba
		b3 = bb
		b4 = bc
		goto r
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	bU = a2
	bV = a3
	bW = a4
	bX = a5
	bY = a6
	bZ = a7
	b0 = a8
	b1 = a9
	b2 = ba
	b3 = bb
	b4 = bc
	goto r
f:
	if aP == 0 {
		bU = aQ
		bV = aR
		bW = aS
		bX = aT
		bY = aU
		bZ = aV
		b0 = aW
		b1 = aX
		b2 = aY
		b3 = aZ
		b4 = a0
		goto r
	}
	a1 = aP
	a2 = aQ
	a3 = aR
	a4 = aS
	a5 = aT
	a6 = aU
	a7 = aV
	a8 = aW
	a9 = aX
	ba = aY
	bb = aZ
	bc = a0
	goto s
ah:
	kv = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < kv {
		aP = db
		aQ = dc
		aR = dd
		aS = de
		aT = df
		aU = dg
		aV = dh
		aW = di
		aX = dj
		aY = dk
		aZ = dl
		a0 = dm
		goto f
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = kw
	if kw != 0 {
		aP = db
		aQ = dc
		aR = dd
		aS = de
		aT = df
		aU = dg
		aV = dh
		aW = di
		aX = dj
		aY = dk
		aZ = dl
		a0 = dm
		goto f
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
	aP = db
	aQ = dc
	aR = dd
	aS = de
	aT = df
	aU = dg
	aV = dh
	aW = di
	aX = dj
	aY = dk
	aZ = dl
	a0 = dm
	goto f
L:
	eV = 0
	da = eL
	db = eM
	dc = eN
	dd = eO
	de = eP
	df = eQ
	dg = eV
	dh = eR
	di = eS
	dj = eT
	dk = eU
	dl = eV
	dm = eV
	goto ah
ai:
	eL = km
	eM = kn
	eN = ko
	eO = kp
	eP = kq
	eQ = kr
	eR = ks
	eS = kt
	eT = ku
	eU = 0
	goto L
aj:
	km = ke
	kn = kf
	ko = 0
	kp = kg
	kq = kh
	kr = ki
	ks = kj
	kt = kk
	ku = kl
	goto ai
ak:
	kd = 0
	ke = j7
	kf = kd
	kg = j8
	kh = j9
	ki = ka
	kj = kb
	kk = kc
	kl = kd
	goto aj
b:
	j6 = 0
	j7 = am
	j8 = an
	j9 = j6
	ka = ao
	kb = ap
	kc = j6
	goto ak
d:
	lK = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[396])))
	lL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(lL)+72))
	if f0 == 0 {
		goto bO
	}
	lM = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, h, fZ)
	a = m.M
	K = lM
bP:
	if K != 0 {
		goto bQ
	}
	dL = c
	dM = dY
	dN = d
	dO = 1585
	goto n
bK:
	lx = m.Env.PyObject_GetAttr(m, h, fI)
	a = m.M
	aa = lx
	goto bL
bM:
	fK = 0
	fL = Fn4888(m, c, aa)
	a = m.M
	if !(fK <= fL) {
		am = aa
		an = c
		ao = 1583
		ap = fK
		goto b
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fM {
		goto al
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fN
	if fN != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
al:
	if fL == 0 {
		d = c
		goto d
	}
	ly = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[527])))
	lz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(lz)+72))
	if fP == 0 {
		goto bR
	}
	lA = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, c, fO)
	a = m.M
	p = lA
bS:
	if p != 0 {
		goto bT
	}
	kJ = 0
	kK = 1584
	goto bN
bR:
	lB = m.Env.PyObject_GetAttr(m, c, fO)
	a = m.M
	p = lB
	goto bS
bT:
	lC = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[528])))
	lD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(lD)+64))
	if fR == 0 {
		goto bU
	}
	dZ = 1584
	lE = m.G1
	lF = m.Env.Py_EnterRecursiveCall(m, lE+12836)
	a = m.M
	if lF == 0 {
		goto bV
	}
	am = p
	an = c
	ao = dZ
	ap = 0
	goto b
am:
	fV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fV {
		goto an
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fW
	if fW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
an:
	fX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fX {
		d = cL
		goto d
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fY
	if fY != 0 {
		d = cL
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = cL
	goto d
bU:
	fT = 0
	fU = m.Env.PyObject_Call(m, p, fQ, fT)
	a = m.M
	if fU != 0 {
		cL = fU
		goto am
	}
	am = p
	an = c
	ao = 1584
	ap = fT
	goto b
bV:
	d0 = 0
	fS = m.T0[fR].(func(*base.Module, int32, int32, int32) int32)(m, p, fQ, d0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fS != 0 {
		cL = fS
		goto am
	}
	lG = m.Env.PyErr_Occurred(m)
	a = m.M
	if lG != 0 {
		am = p
		an = c
		ao = dZ
		ap = d0
		goto b
	}
	lH = m.G1
	lI = m.G28
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	m.Env.PyErr_SetString(m, lJ, lH+47128)
	a = m.M
	am = p
	an = c
	ao = dZ
	ap = d0
	goto b
bO:
	lN = m.Env.PyObject_GetAttr(m, h, fZ)
	a = m.M
	K = lN
	goto bP
bQ:
	lO = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[402])))
	lP = *(*int32)(unsafe.Add(a, uint32(K)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(lP)+72))
	if f2 == 0 {
		goto bW
	}
	lQ = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, K, f1)
	a = m.M
	f = lQ
bX:
	if f != 0 {
		goto bY
	}
	T = 0
	dn = K
	do = d
	dp = T
	dq = 1585
	dr = T
	ds = T
	dt = T
	du = T
	dv = T
	dw = T
	dx = T
	goto ag
bW:
	lR = m.Env.PyObject_GetAttr(m, K, f1)
	a = m.M
	f = lR
	goto bX
bY:
	f3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < f3 {
		goto ao
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = f4
	if f4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ao:
	lS = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[396])))
	lT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(lT)+72))
	if f6 == 0 {
		goto bZ
	}
	lU = m.T0[f6].(func(*base.Module, int32, int32) int32)(m, h, f5)
	a = m.M
	L = lU
b0:
	if L != 0 {
		goto b1
	}
	dK = 1586
	goto o
bZ:
	lV = m.Env.PyObject_GetAttr(m, h, f5)
	a = m.M
	L = lV
	goto b0
b1:
	f7 = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[526])))
	d1 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[529])))
	lX = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, lW, d1, lX)
	a = m.M
	if br == 0 {
		goto b2
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < f8 {
		N = br
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = f8 + 1
	N = br
ap:
	l5 = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[530])))
	l6 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(l6)+72))
	if gc == 0 {
		goto b3
	}
	l7 = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, N, gb)
	a = m.M
	ab = l7
b4:
	gd = 1586
	if ab != 0 {
		goto b5
	}
	cM = 0
	km = L
	kn = cM
	ko = N
	kp = d
	kq = cM
	kr = gd
	ks = f
	kt = cM
	ku = cM
	goto ai
aq:
	am = L
	an = d
	ao = 1586
	ap = f
	goto b
b2:
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 == 0 {
		goto b6
	}
	lY = m.G8
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	l4 = m.Env.PyErr_GivenExceptionMatches(m, f9, lZ)
	a = m.M
	if l4 == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b6:
	ga = Fn4614(m, d1)
	a = m.M
	if ga == 0 {
		goto aq
	}
	N = ga
	goto ap
b3:
	l8 = m.Env.PyObject_GetAttr(m, N, gb)
	a = m.M
	ab = l8
	goto b4
b5:
	ge = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ge {
		goto ar
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gf
	if gf != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ar:
	gg = m.Env.PyObject_IsInstance(m, L, ab)
	a = m.M
	if gg == -1 {
		d2 = 0
		ke = L
		kf = ab
		kg = d
		kh = d2
		ki = gd
		kj = f
		kk = d2
		kl = d2
		goto aj
	}
	gh = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gh {
		goto as
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gi
	if gi != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
as:
	gj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gj {
		goto at
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gk
	if gk != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
at:
	if gg != 0 {
		goto au
	}
	gl = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[526])))
	d3 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[531])))
	ma = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	bs = m.Env.X_PyDict_GetItem_KnownHash(m, l9, d3, ma)
	a = m.M
	if bs == 0 {
		goto b7
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gm {
		ac = bs
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = gm + 1
	ac = bs
av:
	gq = m.Env.PyObject_IsInstance(m, f, ac)
	a = m.M
	if gq != -1 {
		goto b8
	}
	j4 = ac
	j5 = 1586
b9:
	Z = 0
	a1 = j4
	a2 = Z
	a3 = d
	a4 = Z
	a5 = j5
	a6 = Z
	a7 = f
	a8 = Z
	a9 = Z
	ba = Z
	bb = Z
	bc = Z
	goto s
aw:
	dK = 1587
	goto o
ca:
	bu = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bu != 0 {
		goto cb
	}
	dK = 1590
	goto o
au:
	bt = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bt != 0 {
		goto cc
	}
	dK = 1589
	goto o
b7:
	gn = m.Env.PyErr_Occurred(m)
	a = m.M
	if gn == 0 {
		goto cd
	}
	mb = m.G8
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = m.Env.PyErr_GivenExceptionMatches(m, gn, mc)
	a = m.M
	if md == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cd:
	gp = Fn4614(m, d3)
	a = m.M
	if gp == 0 {
		goto aw
	}
	ac = gp
	goto av
b8:
	gr = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gr {
		goto ax
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gs
	if gs != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ax:
	if gq == 0 {
		goto ca
	}
	goto au
cc:
	gt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gt {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gt + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(bt)+16)) = c
	gu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gu {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gu + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(bt)+20)) = d
	d4 = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d4 == 0 {
		j4 = bt
		j5 = 1589
		goto b9
	}
	me = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	*(*int32)(unsafe.Add(a, uint32(me))) = bt
	d5 = 0
	cx = c
	cy = d4
	cz = f
	cA = b
	cB = d5
	cC = d
	cD = d5
	cE = d5
	goto E
cb:
	gv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gv {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gv + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(bu)+16)) = c
	gw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gw {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gw + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(bu)+20)) = d
	l = m.Env.PyList_New(m, int32(1))
	a = m.M
	if l == 0 {
		am = bu
		an = d
		ao = 1590
		ap = f
		goto b
	}
	mf = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(mf))) = bu
	gx = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[526])))
	d6 = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[532])))
	mh = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, mg, d6, mh)
	a = m.M
	if bv == 0 {
		goto ci
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gy {
		ad = bv
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = gy + 1
	ad = bv
ay:
	gB = m.Env.PyObject_IsInstance(m, f, ad)
	a = m.M
	if gB != -1 {
		goto cj
	}
	c7 = ad
	c8 = 1591
	c9 = 0
M:
	aO = 0
	a1 = c7
	a2 = aO
	a3 = d
	a4 = l
	a5 = c8
	a6 = aO
	a7 = f
	a8 = aO
	a9 = aO
	ba = aO
	bb = aO
	bc = c9
	goto s
az:
	j3 = 0
	cp = c
	cq = f
	cr = b
	cs = j3
	ct = d
	cu = l
	cv = j2
	cw = j3
	goto c
aA:
	j2 = 1591
	goto az
ci:
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz == 0 {
		goto ck
	}
	mi = m.G8
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = m.Env.PyErr_GivenExceptionMatches(m, gz, mj)
	a = m.M
	if mk == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	gA = Fn4614(m, d6)
	a = m.M
	if gA == 0 {
		goto aA
	}
	ad = gA
	goto ay
cj:
	gC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gC {
		goto aB
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gD
	if gD != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aB:
	if gB == 0 {
		g = l
		goto aC
	}
	ml = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[449])))
	mm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(mm)+72))
	if gF == 0 {
		goto cl
	}
	mn = m.T0[gF].(func(*base.Module, int32, int32) int32)(m, f, gE)
	a = m.M
	t = mn
cm:
	if t != 0 {
		goto cn
	}
	j2 = 1592
	goto az
aD:
	cx = c
	cy = l
	cz = f
	cA = b
	cB = 0
	cC = d
	cD = l
	cE = 0
	goto E
aE:
	j1 = 0
	aP = jT
	aQ = jU
	aR = d
	aS = jV
	aT = jW
	aU = j1
	aV = f
	aW = jX
	aX = jY
	aY = jZ
	aZ = j0
	a0 = j1
	goto f
g:
	Fn4564(m, bQ)
	a = m.M
	jS = 0
	jT = O
	jU = jS
	jV = l
	jW = bR
	jX = g5
	jY = jS
	jZ = bS
	j0 = bT
	goto aE
N:
	eK = 0
	bQ = eK
	bR = eJ
	bS = eK
	bT = eK
	goto g
aF:
	eJ = 1596
	goto N
aG:
	cp = c
	cq = f
	cr = b
	cs = hW
	ct = d
	cu = g
	cv = 1598
	cw = 0
	goto c
O:
	cp = c
	cq = f
	cr = b
	cs = eH
	ct = d
	cu = g
	cv = eI
	cw = e
	goto c
aH:
	eG = 0
	a1 = jN
	a2 = eG
	a3 = d
	a4 = g
	a5 = jO
	a6 = jP
	a7 = f
	a8 = e
	a9 = jQ
	ba = eG
	bb = eG
	bc = jR
	goto s
P:
	jN = eC
	jO = eD
	jP = 0
	jQ = eE
	jR = eF
	goto aH
h:
	Fn4564(m, bO)
	a = m.M
	Fn4564(m, bP)
	a = m.M
	jM = 1607
	if aJ == 0 {
		aP = o
		aQ = aK
		aR = d
		aS = g
		aT = jM
		aU = Q
		aV = f
		aW = e
		aX = i
		aY = aL
		aZ = aM
		a0 = aN
		goto f
	}
	da = aJ
	db = o
	dc = aK
	dd = d
	de = g
	df = jM
	dg = Q
	dh = f
	di = e
	dj = i
	dk = aL
	dl = aM
	dm = aN
	goto ah
t:
	jL = 0
	aJ = k
	aK = jL
	bO = W
	aL = g
	aM = jL
	aN = c6
	bP = X
	goto h
aI:
	jG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jG {
		goto aJ
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jH
	if jH != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aJ:
	ol = Fn4878(m)
	a = m.M
	if ol != 0 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jF
	jI = m.G1
	if ak != 0 {
		goto cp
	}
	jJ = 26280
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jI + jJ
	om = m.G39
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	oo = m.Env.PyErr_Format(m, on, jI+49410, b+32)
	a = m.M
co:
	jK = 0
	aJ = jK
	aK = jK
	bO = W
	aL = g
	aM = ak
	aN = 0
	bP = X
	goto h
aK:
	e2 = c
	e3 = jD
	e4 = f
	e5 = b
	e6 = jE
	e7 = d
	e8 = g
	e9 = e
	goto ab
i:
	jC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jC {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = jC + 1
cr:
	jD = g
	jE = bN
	goto aK
aL:
	nB = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[198])))
	nC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(nC)+72))
	if iy == 0 {
		goto cs
	}
	nD = m.T0[iy].(func(*base.Module, int32, int32) int32)(m, h, ix)
	a = m.M
	r = nD
ct:
	if r != 0 {
		goto cu
	}
	eH = eq
	eI = 1602
	goto O
aM:
	iv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iv {
		goto aN
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iw
	if iw != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aN:
	if iu != 0 {
		goto aL
	}
	bN = 0
	goto i
aO:
	er = 0
	jT = ip
	jU = er
	jV = iq
	jW = ir
	jX = is
	jY = it
	jZ = er
	j0 = er
	goto aE
aC:
	ne = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[503])))
	nf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(nf)+72))
	if hV == 0 {
		goto cv
	}
	ng = m.T0[hV].(func(*base.Module, int32, int32) int32)(m, h, hU)
	a = m.M
	j = ng
cw:
	hW = 0
	if j == hW {
		goto aG
	}
	ni = m.G33
	if j == ni {
		goto aP
	}
	nj = m.G34
	if j == nj {
		goto aP
	}
	nk = m.G5
	if j != nk {
		goto cx
	}
aP:
	nl = m.G33
	hZ = base.B2i32(j == nl)
cy:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if hZ != 0 {
		goto cz
	}
	if 1073741823 < ah {
		goto aQ
	}
	h0 = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = h0
	if h0 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aQ:
	V = m.Env.PyDict_New(m)
	a = m.M
	if V == 0 {
		goto aG
	}
	bD = *(*int32)(unsafe.Add(a, uint32(V)))
	if bD <= 1073741823 {
		goto cA
	}
	e = V
j:
	h4 = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[533])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nm
	nn = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[534])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	eq = 0
	bF = m.Env.PyObject_VectorcallMethod(m, nn, b+112, int32(-2147483646), eq)
	a = m.M
	h5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h5 {
		goto aR
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = h6
	if h6 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aR:
	h7 = 1599
	if bF == 0 {
		eH = eq
		eI = h7
		goto O
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < h8 {
		goto aS
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = h9
	if h9 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aS:
	no = m.G34
	if bF == no {
		goto aL
	}
	ia = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ia {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ia + 1
cB:
	np = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[534])))
	nq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(nq)+72))
	if ic == 0 {
		goto cC
	}
	nr = m.T0[ic].(func(*base.Module, int32, int32) int32)(m, e, ib)
	a = m.M
	ai = nr
cD:
	if ai != 0 {
		goto cE
	}
	cX = 0
	dy = c
	dz = b
	dA = d
	dB = g
	dC = 1600
	dD = cX
	dE = f
	dF = e
	dG = cX
	dH = e
	dI = cX
	dJ = cX
	goto af
cl:
	mo = m.Env.PyObject_GetAttr(m, f, gE)
	a = m.M
	t = mo
	goto cm
cn:
	gG = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[535])))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[536])))
	if gH < 1 {
		goto aT
	}
	mp = *(*int32)(unsafe.Add(a, uint32(cN)+16))
	if mp != 16 {
		goto aT
	}
	gI = m.G1
	gJ = gH + -1
	*(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[536]))) = gJ
	bw = *(*int32)(unsafe.Add(a, uint32(gI+914436+gJ<<2)+uint32(_consts[537])))
	k3 = 0
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = k3
	*(*int64)(unsafe.Add(a, uint32(bw))) = k3
	mq = m.Env.PyObject_Init(m, bw, cN)
	a = m.M
	m.Env.PyObject_GC_Track(m, bw)
	a = m.M
	ae = bw
cF:
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = t
	gO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gO {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = gO + 1
cG:
	ms = m.G2
	bx = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[538])))
	mu = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[278])))
	mv = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[115])))
	mw = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[539])))
	mx = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[540])))
	w = Fn4890(m, mt, ms+2476, mu, ae, mv, mw, mx)
	a = m.M
	if w == 0 {
		by = ae
		goto Q
	}
	gP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gP {
		goto aU
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gQ
	if gQ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aU:
	gR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gR {
		goto aV
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gS
	if gS != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aV:
	my = int32(*(*uint8)(unsafe.Add(a, uint32(w)+60)))
	mz = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+60)) = uint8(mz)
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d7
	if my == d7 {
		goto cH
	}
	Fn4624(m, w)
	a = m.M
	gW = d7
cI:
	j7 = w
	j8 = d
	j9 = l
	ka = 1592
	kb = f
	kc = gW
	goto ak
cJ:
	gX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gX {
		goto aW
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gY
	if gY != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aW:
	mC = m.G33
	if x == mC {
		goto aX
	}
	mD = m.G34
	if x == mD {
		goto aX
	}
	mE = m.G5
	if x != mE {
		goto cK
	}
aX:
	mF = m.G33
	g1 = base.B2i32(x == mF)
cL:
	g2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g2 {
		goto aY
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g3
	if g3 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aY:
	if g1 == 0 {
		goto cM
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < g4 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = g4 + 1
	goto aD
cH:
	d9 = 0
	mA = m.G5
	mB = Fn4627(m, w, mA, b+112, d9)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(w)+60)) = uint8(d9)
	x = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if x != 0 {
		goto cJ
	}
	gW = d9
	goto cI
Q:
	cO = 1592
	gT = m.G1
	Fn4607(m, gT+32087, cO, gT+1913)
	a = m.M
	d8 = 0
	gU = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gU {
		c7 = t
		c8 = cO
		c9 = d8
		goto M
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gV
	if gV != 0 {
		c7 = t
		c8 = cO
		c9 = d8
		goto M
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	c7 = t
	c8 = cO
	c9 = d8
	goto M
aT:
	mr = *(*int32)(unsafe.Add(a, uint32(cN)+152))
	gK = m.T0[mr].(func(*base.Module, int32, int32) int32)(m, cN, 0)
	a = m.M
	if gK != 0 {
		ae = gK
		goto cF
	}
	gL = m.G5
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < gM {
		by = gL
		goto Q
	}
	gN = m.G5
	*(*int32)(unsafe.Add(a, uint32(gN))) = gM + 1
	by = gN
	goto Q
cK:
	gZ = 0
	g0 = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if gZ <= g0 {
		g1 = g0
		goto cL
	}
	ip = x
	iq = l
	ir = 1592
	is = gZ
	it = 0
	goto aO
cM:
	g5 = 0
	O = m.Env.PyList_New(m, g5)
	a = m.M
	if O == 0 {
		eJ = 1595
		goto N
	}
	g6 = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[526])))
	ea = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[541])))
	mH = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, mG, ea, mH)
	a = m.M
	if bz == 0 {
		goto cN
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < g7 {
		u = bz
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = g7 + 1
	u = bz
aZ:
	mL = m.G22
	ha = *(*int32)(unsafe.Add(a, uint32(mL)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+52))
	hc = *(*int32)(unsafe.Add(a, uint32(ha)+56))
	if hc == 0 {
		goto a0
	}
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+4))
	if hd == 0 {
		goto a0
	}
	mM = m.G15
	mN = m.G22
	mO = m.T0[hd].(func(*base.Module, int32, int32) int32)(m, mN, mM)
	a = m.M
	U = mO
a1:
	bA = 1596
	if U != 0 {
		goto cO
	}
	he = 0
	bQ = he
	bR = bA
	bS = u
	bT = he
	goto g
cN:
	g8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g8 == 0 {
		goto cP
	}
	mI = m.G8
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	mK = m.Env.PyErr_GivenExceptionMatches(m, g8, mJ)
	a = m.M
	if mK == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cP:
	g9 = Fn4614(m, ea)
	a = m.M
	if g9 == 0 {
		goto aF
	}
	u = g9
	goto aZ
a0:
	if hb == 0 {
		goto cQ
	}
	mP = *(*int32)(unsafe.Add(a, uint32(hb)+12))
	if mP != 0 {
		mQ = m.G15
		mR = m.G22
		mS = Fn4920(m, mR, mQ)
		a = m.M
		U = mS
		goto a1
	}
cQ:
	mT = m.G15
	mU = m.G22
	mV = Fn4921(m, mU, mT)
	a = m.M
	U = mV
	goto a1
cO:
	mW = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[449])))
	mX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(mX)+72))
	if hg == 0 {
		goto cR
	}
	mY = m.T0[hg].(func(*base.Module, int32, int32) int32)(m, f, hf)
	a = m.M
	aH = mY
cS:
	if aH != 0 {
		goto cT
	}
	bQ = 0
	bR = bA
	bS = u
	bT = U
	goto g
cR:
	mZ = m.Env.PyObject_GetAttr(m, f, hf)
	a = m.M
	aH = mZ
	goto cS
cT:
	m0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m1 = m.G32
	if m0 == m1 {
		goto cU
	}
	hl = b + 116
	bB = u
	hm = -2147483646
	aI = 0
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aI
	hn = 0
	q = Fn4603(m, bB, hl, hm, hn)
	a = m.M
	if aI == hn {
		goto R
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ho {
		goto R
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hp
	if hp != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
R:
	hq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hq {
		goto a2
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hr
	if hr != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a2:
	hs = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hs {
		goto a3
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ht
	if ht != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a3:
	hu = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hu {
		goto a4
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hv
	if hv != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
a4:
	if q == 0 {
		eJ = bA
		goto N
	}
	hw = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m2 = m.G22
	if hw == m2 {
		goto cW
	}
	m3 = m.G16
	if hw != m3 {
		goto cX
	}
cW:
	hx = *(*int32)(unsafe.Add(a, uint32(q)))
	if hx <= 1073741823 {
		goto cY
	}
	bC = 0
	n = q
	cT = 0
S:
	af = 0
	ag = cT
cZ:
	if bC != 0 {
		goto c0
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m7 = m.G22
	hD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if m6 != m7 {
		goto c1
	}
	if hD <= ag {
		goto u
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(m8+ag<<2)))
	hE = *(*int32)(unsafe.Add(a, uint32(ee)))
	if hE < 1073741824 {
		eg = ee
		hG = hE
		goto a5
	}
	eh = ee
a6:
	y = eh
	hN = ag + 1
c2:
	if af == 0 {
		goto T
	}
	hO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hO {
		goto T
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hP
	if hP != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
T:
	P = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if P != 0 {
		goto c3
	}
	bQ = y
	bR = bA
	bS = n
	bT = 0
	goto g
cU:
	eb = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(u)+12))
	hh = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < hh {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = hh + 1
c4:
	hi = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < hi {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = hi + 1
c5:
	hj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hj {
		goto a7
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hk
	if hk != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a7:
	hl = b + 112
	bB = eb
	hm = 3
	aI = ec
	goto cV
U:
	Fn4564(m, el)
	a = m.M
	eo = 0
	eL = ek
	eM = O
	eN = eo
	eO = d
	eP = l
	eQ = em
	eR = f
	eS = eo
	eT = eo
	eU = en
	goto L
a8:
	if 1073741823 < ed {
		bC = cQ
		n = cR
		cT = cS
		goto S
	}
	hC = ed + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hC
	if hC != 0 {
		bC = cQ
		n = cR
		cT = cS
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bC = cQ
	n = cR
	cT = cS
	goto S
cX:
	hA = 0
	cP = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if cP != 0 {
		goto c6
	}
	ek = q
	el = hA
	em = 1596
	en = 0
	goto U
cY:
	hy = hx + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = hy
	hz = 0
	ed = hy
	cQ = hz
	cR = q
	cS = hz
	goto a8
c6:
	m4 = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(m4)+112))
	if hB == 0 {
		ek = q
		el = hA
		em = 1596
		en = cP
		goto U
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(q)))
	ed = m5
	cQ = hB
	cR = cP
	cS = -1
	goto a8
c7:
	ek = P
	el = y
	em = 1595
	en = n
	goto U
u:
	hJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hJ {
		goto a9
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hK
	if hK != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a9:
	Fn4564(m, af)
	a = m.M
	hL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hL {
		goto ba
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hM
	if hM != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ba:
	g = O
	goto aC
c0:
	hH = m.T0[bC].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if hH != 0 {
		y = hH
		hN = ag
		goto c2
	}
	hI = m.Env.PyErr_Occurred(m)
	a = m.M
	if hI == 0 {
		goto u
	}
	m9 = m.G37
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	nb = Fn4642(m, hI, na)
	a = m.M
	if nb != 0 {
		goto c8
	}
	bQ = af
	bR = bA
	bS = n
	bT = 0
	goto g
a5:
	*(*int32)(unsafe.Add(a, uint32(eg))) = hG + 1
	eh = eg
	goto a6
c1:
	if hD <= ag {
		goto u
	}
	ef = *(*int32)(unsafe.Add(a, uint32(n+16+ag<<2)))
	hF = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < hF {
		eh = ef
		goto a6
	}
	eg = ef
	hG = hF
	goto a5
c8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
c3:
	hQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hQ {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = hQ + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = y
	hR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hR {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = hR + 1
da:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = y
	nc = *(*int32)(unsafe.Add(a, uint32(O)+16))
	ei = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if nc <= ei {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ei + 1
	nd = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(nd+ei<<2))) = P
	cU = 0
V:
	if cU == 0 {
		af = y
		ag = hN
		goto cZ
	}
	goto c7
db:
	ej = m.Env.PyList_Append(m, O, P)
	a = m.M
	hS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hS {
		cU = ej
		goto V
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hT
	if hT != 0 {
		cU = ej
		goto V
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	cU = ej
	goto V
cv:
	nh = m.Env.PyObject_GetAttr(m, h, hU)
	a = m.M
	j = nh
	goto cw
cx:
	hX = 0
	hY = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if hX <= hY {
		hZ = hY
		goto cy
	}
	cV = 0
	bd = c
	be = b
	bf = d
	bg = g
	bh = 1598
	bi = cV
	bj = f
	bk = hX
	bl = cV
	bm = j
	bn = cV
	bo = cV
	goto e
W:
	*(*int32)(unsafe.Add(a, uint32(cW))) = ep
	e = cW
	goto j
bb:
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	h3 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if h3 <= 1073741823 {
		goto dc
	}
	e = bE
	goto j
cA:
	h2 = bD + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = h2
	if bD != 1073741823 {
		goto dd
	}
	e = V
	goto j
cz:
	if !(ah <= 1073741823) {
		e = j
		goto j
	}
	h1 = ah + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = h1
	if ah == 1073741823 {
		e = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah == 0 {
		bE = j
		goto bb
	}
	ep = h1
	cW = j
	goto W
dd:
	*(*int32)(unsafe.Add(a, uint32(V))) = bD
	if bD != 0 {
		ep = h2
		cW = V
		goto W
	}
	bE = V
	goto bb
dc:
	ep = h3 + 1
	cW = bE
	goto W
cC:
	ns = m.Env.PyObject_GetAttr(m, e, ib)
	a = m.M
	ai = ns
	goto cD
cE:
	id = 0
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[542])))
	bG = Fn4645(m, ai, nu, id)
	a = m.M
	if bG == 0 {
		ie = 0
		eL = ai
		eM = ie
		eN = ie
		eO = d
		eP = g
		eQ = 1600
		eR = f
		eS = e
		eT = id
		eU = e
		goto L
	}
	ig = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ig {
		goto bc
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ih
	if ih != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bG
	ii = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[543])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nv
	nw = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[534])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	z = m.Env.PyObject_VectorcallMethod(m, nw, b+112, int32(-2147483645), int32(0))
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ij {
		goto bd
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ik
	if ik != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bd:
	il = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < il {
		goto be
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = im
	if im != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
be:
	if z == 0 {
		eH = 0
		eI = h7
		goto O
	}
	nx = m.G33
	if z == nx {
		goto bf
	}
	ny = m.G34
	if z == ny {
		goto bf
	}
	nz = m.G5
	if z != nz {
		goto de
	}
bf:
	nA = m.G33
	iu = base.B2i32(z == nA)
	goto aM
de:
	in = 0
	io = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if in <= io {
		iu = io
		goto aM
	}
	ip = z
	iq = g
	ir = 1599
	is = e
	it = in
	goto aO
cs:
	nE = m.Env.PyObject_GetAttr(m, h, ix)
	a = m.M
	r = nE
	goto ct
cu:
	if fE == 0 {
		goto df
	}
	nF = m.G33
	iA = base.B2i32(I == nF)
dg:
	if iA == 0 {
		i = r
		goto bg
	}
	nG = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[527])))
	nH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	iC = *(*int32)(unsafe.Add(a, uint32(nH)+72))
	if iC == 0 {
		goto dh
	}
	nI = m.T0[iC].(func(*base.Module, int32, int32) int32)(m, r, iB)
	a = m.M
	aj = nI
di:
	if aj != 0 {
		goto dj
	}
	A = c
	B = b
	C = d
	D = g
	E = 1604
	F = f
	G = e
	H = r
	goto a
df:
	iz = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if 0 <= iz {
		iA = iz
		goto dg
	}
	A = c
	B = b
	C = d
	D = g
	E = 1603
	F = f
	G = e
	H = r
	goto a
bg:
	iJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iJ {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = iJ + 1
dk:
	iK = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[533])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nM
	nN = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[534])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	bH = m.Env.PyObject_VectorcallMethod(m, nN, b+112, int32(-2147483646), int32(0))
	a = m.M
	iL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iL {
		goto bh
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iM
	if iM != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bh:
	if bH != 0 {
		goto dl
	}
	A = c
	B = b
	C = d
	D = g
	E = 1605
	F = f
	G = e
	H = i
	goto a
dh:
	nJ = m.Env.PyObject_GetAttr(m, r, iB)
	a = m.M
	aj = nJ
	goto di
dj:
	iD = 0
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[528])))
	iE = Fn4645(m, aj, nL, iD)
	a = m.M
	if iE == 0 {
		eC = aj
		eD = 1604
		eE = r
		eF = iD
		goto P
	}
	iF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < iF {
		goto bi
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = iG
	if iG != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bi:
	iH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iH {
		goto bj
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iI
	if iI != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bj:
	i = iE
	goto bg
dl:
	iN = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < iN {
		goto bk
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = iO
	if iO != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bk:
	nO = m.G34
	nP = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[198])))
	nQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(nQ)+72))
	if bH != nO {
		goto dm
	}
	if cZ == 0 {
		goto dn
	}
	nR = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, h, cY)
	a = m.M
	c0 = nR
do:
	if c0 != 0 {
		goto dp
	}
	A = c
	B = b
	C = d
	D = g
	E = 1606
	F = f
	G = e
	H = i
	goto a
dm:
	if cZ == 0 {
		goto dq
	}
	nU = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, h, cY)
	a = m.M
	Q = nU
dr:
	if Q != 0 {
		goto ds
	}
	A = c
	B = b
	C = d
	D = g
	E = 1607
	F = f
	G = e
	H = i
	goto a
dn:
	nS = m.Env.PyObject_GetAttr(m, h, cY)
	a = m.M
	c0 = nS
	goto do
dp:
	bI = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bI == 0 {
		cf = c
		cg = b
		ch = d
		ci = g
		cj = 1606
		ck = c0
		cl = f
		cm = e
		cn = i
		co = 0
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(bI)+16)) = c0
	iP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < iP {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = iP + 1
dt:
	*(*int32)(unsafe.Add(a, uint32(bI)+20)) = i
	es = m.Env.PyList_New(m, int32(1))
	a = m.M
	if es == 0 {
		eC = bI
		eD = 1606
		eE = i
		eF = 0
		goto P
	}
	nT = *(*int32)(unsafe.Add(a, uint32(es)+12))
	*(*int32)(unsafe.Add(a, uint32(nT))) = bI
	jD = es
	jE = i
	goto aK
dq:
	nV = m.Env.PyObject_GetAttr(m, h, cY)
	a = m.M
	Q = nV
	goto dr
ds:
	R = 0
	o = m.Env.PyList_New(m, R)
	a = m.M
	if o == R {
		aJ = R
		aK = R
		bO = R
		aL = R
		aM = R
		aN = R
		bP = R
		goto h
	}
	et = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < et {
		iR = et
		goto du
	}
	iQ = et + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = iQ
	iR = iQ
du:
	nW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= nW {
		goto dv
	}
	iS = 0
	eB = iR
	jo = iS
	jp = iS
dw:
	if 1073741823 < eB {
		goto bl
	}
	jq = eB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = jq
	if jq != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bl:
	Fn4564(m, jp)
	a = m.M
	Fn4564(m, jo)
	a = m.M
	jr = 0
	js = m.Env.PySequence_Contains(m, o, Q)
	a = m.M
	if jr <= js {
		goto dx
	}
	jN = o
	jO = 1607
	jP = Q
	jQ = i
	jR = jr
	goto aH
dv:
	c1 = 0
	eu = c1
	W = c1
	iT = c1
	X = c1
dy:
	nX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	k = *(*int32)(unsafe.Add(a, uint32(nX+eu)))
	iU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iU {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = iU + 1
dz:
	iV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	nY = m.G16
	if iV == nY {
		goto dA
	}
	nZ = m.G22
	if iV != nZ {
		goto dB
	}
	iW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if iW != 2 {
		bJ = iW
		goto bm
	}
	iX = *(*int32)(unsafe.Add(a, uint32(k)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(iX)))
	iY = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < iY {
		iZ = iX
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = iY + 1
	n0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	iZ = n0
dC:
	ev = *(*int32)(unsafe.Add(a, uint32(iZ)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if i0 <= 1073741823 {
		i6 = c2
		i7 = i0
		ey = ev
		goto bn
	}
	bK = c2
	bL = ev
bo:
	i8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < i8 {
		v = bK
		al = bL
		goto v
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = i9
	if i9 == 0 {
		jf = k
		jg = bK
		jh = bL
		goto bp
	}
	v = bK
	al = bL
v:
	if X == 0 {
		goto X
	}
	ji = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ji {
		goto X
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = jj
	if jj != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
X:
	if W == 0 {
		goto Y
	}
	jk = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jk {
		goto Y
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jl
	if jl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Y:
	ob = *(*int32)(unsafe.Add(a, uint32(o)+16))
	eA = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ob <= eA {
		goto dD
	}
	jm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jm {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = jm + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = eA + 1
	oc = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(oc+eA<<2))) = v
dF:
	jn = iT + 1
	oe = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if jn < oe {
		eu = eu + 4
		W = al
		iT = jn
		X = v
		goto dy
	}
	of = *(*int32)(unsafe.Add(a, uint32(g)))
	eB = of
	jo = v
	jp = al
	goto dw
bp:
	m.Env.X_Py_Dealloc(m, jf)
	a = m.M
	v = jg
	al = jh
	goto v
dB:
	s = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if s != 0 {
		goto dG
	}
	c6 = 0
	goto t
bn:
	*(*int32)(unsafe.Add(a, uint32(ey))) = i7 + 1
	bK = i6
	bL = ey
	goto bo
dH:
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	i4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < i4 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = i4 + 1
dI:
	ex = *(*int32)(unsafe.Add(a, uint32(k)+20))
	i5 = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741824 <= i5 {
		bK = c3
		bL = ex
		goto bo
	}
	i6 = c3
	i7 = i5
	ey = ex
	goto bn
bm:
	if bJ < 3 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	n1 = m.G1
	n2 = m.G39
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	n4 = m.Env.PyErr_Format(m, n3, n1+98481, b)
	a = m.M
	c6 = 0
	goto t
dA:
	i1 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if i1 == 2 {
		goto dH
	}
	bJ = i1
	goto bm
dJ:
	ew = 0
	if bJ < ew {
		c6 = ew
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bJ
	i2 = m.G1
	if bJ == 1 {
		goto dK
	}
	i3 = 26280
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i2 + i3
	n5 = m.G39
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	n7 = m.Env.PyErr_Format(m, n6, i2+49410, b+16)
	a = m.M
	c6 = ew
	goto t
dK:
	i3 = 99017
	goto dL
dG:
	ja = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ja {
		goto bq
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jb
	if jb != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bq:
	n8 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(n8)+112))
	ak = m.T0[ez].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if ak == 0 {
		jF = 0
		goto aI
	}
	bM = m.T0[ez].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if bM == 0 {
		jF = 1
		goto aI
	}
	jc = 0
	n9 = m.T0[ez].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	oa = Fn4881(m, n9, 2)
	a = m.M
	if !(jc <= oa) {
		aJ = jc
		aK = bM
		bO = W
		aL = g
		aM = ak
		aN = s
		bP = X
		goto h
	}
	jd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jd {
		v = ak
		al = bM
		goto v
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = je
	if je != 0 {
		v = ak
		al = bM
		goto v
	}
	jf = s
	jg = ak
	jh = bM
	goto bp
dD:
	od = m.Env.PyList_Append(m, o, v)
	a = m.M
	if od == 0 {
		goto dF
	}
	c4 = 0
	aJ = c4
	aK = c4
	bO = al
	aL = g
	aM = c4
	aN = c4
	bP = v
	goto h
dx:
	jt = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jt {
		goto br
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ju
	if ju != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
br:
	jv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jv {
		goto bs
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jw
	if jw != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bs:
	if js != 0 {
		bN = i
		goto i
	}
	og = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[198])))
	oh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(oh)+72))
	if jy == 0 {
		goto dM
	}
	oi = m.T0[jy].(func(*base.Module, int32, int32) int32)(m, h, jx)
	a = m.M
	c5 = oi
dN:
	if c5 != 0 {
		goto dO
	}
	A = c
	B = b
	C = d
	D = g
	E = 1608
	F = f
	G = e
	H = i
	goto a
dM:
	oj = m.Env.PyObject_GetAttr(m, h, jx)
	a = m.M
	c5 = oj
	goto dN
dO:
	Y = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if Y == 0 {
		eC = c5
		eD = 1608
		eE = i
		eF = 0
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = c5
	jz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jz {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = jz + 1
dP:
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = i
	ok = Fn4899(m, g, Y)
	a = m.M
	if ok == -1 {
		cf = c
		cg = b
		ch = d
		ci = g
		cj = 1608
		ck = Y
		cl = f
		cm = e
		cn = i
		co = 0
		goto J
	}
	jA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jA {
		bN = i
		goto i
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = jB
	if jB != 0 {
		bN = i
		goto i
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	bN = i
	goto i
cp:
	jJ = 99017
	goto cq
}
func Fn5980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, gH, b, gI, d, aP, aQ, b2, aR, b3, gJ, gK, gL, aS, b4, gM int32
	var aT, b5, gN, gO, b6, gP, gQ, gR, aU, b7, gS, aV, b8, gT, aW, b9 int32
	var gU, aX, ca, gV, aY, cb, gW, aZ, cc, gX, gY, cd, gZ, g0, g1, g2 int32
	var ce, g3, g4, g5, g6, cf, g7, g8, g9, ha, cg, hb, hc, hd, he, ch int32
	var hf, hg, hh, hi, ci, hj, hk, hl, hm, cj, hn, ho, hp, hq, ck, hr int32
	var hs, ht, a0, cl, hu, a1, cm, hv, a2, cn, hw, a3, co, hx, a4, cp int32
	var hy, a5, cq, hz, a6, cr, hA, a7, cs, hB, a8, ct, hC, a9, cu, hD int32
	var ba, cv, hE, hF, cw, hG, hH, hI, bb, cx, hJ, hK, cy, hL, hM, cz int32
	var ao, cA, bc, hN, ap, hO, hP, hQ, aq, cB, cC, bd, cD, hR, cE, be int32
	var cF, hS, bf, cG, hT, hU, cH, hV, hW, hX, bg, cI, hY, bh, cJ, hZ int32
	var bi, cK, h0, bj, cL, h1, bk, cM, h2, bl, cN, h3, h4, cO, h5, h6 int32
	var h7, h8, cP, h9, ia, ib, ic, cQ, id, ie, ig, ih, cR, ii, ij, ik int32
	var il, cS, im, in, io, ip, cT, iq, ir, is, it, cU, iu, iv, iw, ix int32
	var cV, iy, iz, iA, bm, cW, iB, bn, cX, iC, bo, cY, iD, bp, cZ, iE int32
	var bq, c0, iF, br, c1, iG, bs, c2, iH, bt, c3, iI, bu, c4, iJ, bv int32
	var c5, iK, bw, c6, iL, iM, c7, iN, iO, iP, bx, c8, iQ, iR, c9, iS int32
	var iT, da, ar, db, as, dc, iU, dd, X, iV, iW, iX, iY, iZ, i0, i1 int32
	var i2, i3, i4, at, E, i5, i6, i7, i8, i9, ja, jb, jc, e, jd, y int32
	var je, jf, jg, z, f, de, df, dg, dh, jh, by, ji, Y, di, N, jj int32
	var dj, dk, dl, jk, jl, jm, bz, au, dm, dn, do, dp, dq, dr, jn, jo int32
	var jp, bA, jq, bB, Z, ds, dt, du, jr, bC, js, aa, dv, dw, jt, ju int32
	var jv, dx, C, jw, dy, jx, dz, jy, jz, A, dA, dB, dC, dD, jA, bD int32
	var jB, ab, dE, dF, jC, jD, jE, dG, I, jF, jG, av, bE, dH, dI, dJ int32
	var dK, O, dL, dM, dN, bF, jH, jI, ac, dO, aw, ax, dP, dQ, dR, dS int32
	var bG, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, jJ, d3, jK, d4, jL int32
	var jM, d5, d6, jN, d7, jO, d8, jP, jQ, d9, ea, jR, eb, jS, ec, jT int32
	var jU, ed, ee, c, jV, jW, jX, ef, jY, jZ, j0, eg, j1, j2, j3, eh int32
	var j4, j5, j6, ei, j7, j8, j9, ej, ka, kb, kc, ek, kd, ke, kf, el int32
	var kg, kh, ki, em, kj, kk, kl, en, km, kn, ko, eo, kp, kq, kr, ep int32
	var ks, kt, ku, eq, kv, kw, kx, er, ky, kz, kA, es, kB, kC, kD, et int32
	var kE, kF, kG, eu, kH, kI, kJ, ev, kK, kL, kM, ew, kN, kO, kP, ex int32
	var kQ, kR, kS, kT, kU, kV, F, ey, bH, kW, ez, kX, eA, kY, kZ, B int32
	var eB, eC, k0, k1, bI, k2, k3, bJ, bK, eD, eE, eF, eG, ay, P, eH int32
	var eI, bL, k4, k5, ad, eJ, az, bM, eK, eL, bN, eM, eN, eO, eP, eQ int32
	var eR, eS, eT, eU, eV, k6, k7, k8, eW, k9, la, Q, eX, eY, eZ, e0 int32
	var lb, e1, e2, e3, e4, e5, lc, ld, e6, e7, e8, g, e9, le, lf, R int32
	var fa, fb, fc, fd, lg, fe, ff, fg, fh, fi, fj, fk, fl, i, j, fm int32
	var S, lh, li, lj, fn, lk, ll, lm, fo, ln, lo, lp, fp, lq, lr, ls int32
	var fq, lt, lu, lv, bO, lw, lx, ly, aA, fr, fs, ft, fu, lz, lA, lB int32
	var lC, fv, fw, fx, fy, fz, fA, bP, J, fB, lD, lE, lF, fC, fD, ae int32
	var D, lG, fE, bQ, af, ag, fF, lH, aB, fG, ah, lI, lJ, T, fH, fI int32
	var lK, fJ, fK, G, lL, lM, lN, fL, ai, lO, lP, H, fM, fN, fO, aC int32
	var lQ, fP, lR, fQ, lS, lT, K, fR, fS, U, lU, lV, aD, fT, fU, fV int32
	var fW, fX, fY, fZ, f0, f1, f2, bR, bS, bT, aE, bU, f3, f4, bV, bW int32
	var h, f5, s, t, n, u, v, w, f6, f7, f8, f9, ga, gb, gc, gd int32
	var ge, bX, gf, bY, bZ, gg, gh, gi, gj, aj, ak, al, am, an, gk, k int32
	var o, p, l, q, r, x, aF, gl, gm, gn, gp, gq, gr, aG, gs, gt int32
	var gu, b0, aH, aI, aJ, aK, aL, gv, gw, aM, V, L, W, gx, gy, gz int32
	var gA, gB, gC, b1, aN, gD, gE, gF, gG int32
	_, _, _ = hQ, jj, jm
	aO = 0
	gH = m.G0
	b = gH - 352
	m.G0 = b
	base.MemoryFill(m, b+208, aO, int32(132))
	gI = m.G1
	base.MemoryCopy(m, b+64, gI+780320, int32(136))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == aO {
		goto w
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aP < 0 {
		goto l
	}
	if aP == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 77850
	jj = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto az
	}
	dj = N + 7019
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dj
	if l2 < 1 {
		goto aB
	}
	dk = 2
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dk
	if l2 < 1 {
		goto aD
	}
	dl = N + 26280
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dl
	jk = m.G26
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = m.Env.PyErr_Format(m, jl, N+98397, b)
	a = m.M
l:
	bz = 0
aF:
	au = *(*int32)(unsafe.Add(a, uint32(b+208+bz)))
	if au == 0 {
		goto m
	}
	dm = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dm {
		goto m
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dn
	if dn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
m:
	do = bz + 4
	if do != 132 {
		bz = do
		goto aF
	}
	dp = m.G1
	Fn5924(m, dp+76472, 31, dp+1755)
	a = m.M
	gG = 0
aG:
	m.G0 = b + 352
	return gG
f:
	if L == 0 {
		goto n
	}
	gx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gx {
		goto n
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gy
	if gy != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	gz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gz {
		goto z
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gA
	if gA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
z:
	gB = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gB {
		goto A
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gC
	if gC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
A:
	b1 = 0
aH:
	aN = *(*int32)(unsafe.Add(a, uint32(b+208+b1)))
	if aN == 0 {
		goto o
	}
	gD = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gD {
		goto o
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gE
	if gE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
o:
	gF = b1 + 4
	if gF != 132 {
		b1 = gF
		goto aH
	}
	gG = aM
	goto aG
B:
	gv = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gv {
		aM = aH
		V = aJ
		L = aK
		W = aL
		goto f
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gw
	if gw != 0 {
		aM = aH
		V = aJ
		L = aK
		W = aL
		goto f
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	aM = aH
	V = aJ
	L = aK
	W = aL
	goto f
b:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if aF == 0 {
		goto p
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gl {
		goto p
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gm
	if gm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
p:
	if l == 0 {
		goto q
	}
	gn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gn {
		goto q
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gp
	if gp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if k == 0 {
		goto r
	}
	gq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gq {
		goto r
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gr
	if gr != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if aG == 0 {
		goto s
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gs {
		goto s
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gt
	if gt != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
s:
	gu = m.G1
	Fn5924(m, gu+76472, x, gu+1755)
	a = m.M
	b0 = 0
	if o == b0 {
		aM = b0
		V = p
		L = q
		W = r
		goto f
	}
	aH = b0
	aI = o
	aJ = p
	aK = q
	aL = r
	goto B
e:
	gk = 0
	k = gk
	o = aj
	p = ak
	l = gk
	q = al
	r = am
	x = an
	goto b
C:
	aj = gg
	ak = gh
	al = 0
	am = gi
	an = gj
	goto e
t:
	gg = bY
	gh = f
	gi = e
	gj = bZ
	goto C
D:
	bY = 0
	bZ = gf
	goto t
E:
	gf = 80
	goto D
F:
	gf = 81
	goto D
G:
	bX = 0
	k = A
	o = bX
	p = f
	l = bX
	q = bX
	r = e
	x = 83
	goto b
H:
	aj = 0
	ak = f
	al = ee
	am = e
	an = ge
	goto e
I:
	gd = 0
	k = gd
	o = f8
	p = f9
	l = ga
	q = gd
	r = gb
	x = gc
	goto b
d:
	jJ = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[544])))
	jK = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(jK)+76))
	if d4 == 0 {
		goto aI
	}
	jL = m.T0[d4].(func(*base.Module, int32, int32, int32) int32)(m, z, d3, X)
	a = m.M
	d5 = jL
aJ:
	d6 = 0
	if d6 <= d5 {
		goto aK
	}
	bY = d6
	bZ = 86
	goto t
u:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = dt
	du = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[545])))
	bC = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[546])))
	js = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, jr, bC, js)
	a = m.M
	if aa == dt {
		goto aL
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dv {
		C = aa
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dv + 1
	C = aa
J:
	jw = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[547])))
	jx = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(jx)+72))
	if dz == 0 {
		goto aM
	}
	jy = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, C, dy)
	a = m.M
	A = jy
aN:
	dA = 81
	if A != 0 {
		goto aO
	}
	f8 = 0
	f9 = f
	ga = C
	gb = e
	gc = dA
	goto I
K:
	if 1073741823 < bB {
		goto L
	}
	ds = bB + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ds
	if ds != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	if X != Z {
		goto u
	}
	goto d
aP:
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto aQ
	}
	jn = m.G8
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_GivenExceptionMatches(m, dr, jo)
	a = m.M
	if jp == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bA = Fn5927(m, by)
	a = m.M
	if bA == 0 {
		goto E
	}
	jq = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = jq
	Z = bA
	goto K
aR:
	dq = di + 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dq
	bB = dq
	Z = Y
	goto K
g:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+332))
	iU = *(*int32)(unsafe.Add(a, uint32(b)+328))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+324))
	X = *(*int32)(unsafe.Add(a, uint32(b)+320))
	iV = *(*int32)(unsafe.Add(a, uint32(b)+316))
	iW = *(*int32)(unsafe.Add(a, uint32(b)+312))
	iX = *(*int32)(unsafe.Add(a, uint32(b)+308))
	iY = *(*int32)(unsafe.Add(a, uint32(b)+304))
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+300))
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	at = *(*int32)(unsafe.Add(a, uint32(b)+276))
	E = *(*int32)(unsafe.Add(a, uint32(b)+272))
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	ja = *(*int32)(unsafe.Add(a, uint32(b)+248))
	jb = *(*int32)(unsafe.Add(a, uint32(b)+244))
	jc = *(*int32)(unsafe.Add(a, uint32(b)+240))
	e = *(*int32)(unsafe.Add(a, uint32(b)+236))
	jd = *(*int32)(unsafe.Add(a, uint32(b)+228))
	y = *(*int32)(unsafe.Add(a, uint32(b)+224))
	je = *(*int32)(unsafe.Add(a, uint32(b)+220))
	jf = *(*int32)(unsafe.Add(a, uint32(b)+216))
	jg = *(*int32)(unsafe.Add(a, uint32(b)+212))
	z = *(*int32)(unsafe.Add(a, uint32(b)+208))
	f = *(*int32)(unsafe.Add(a, uint32(b)+232))
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = de
	df = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < df {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = df + 1
aS:
	dg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dg {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dg + 1
aT:
	dh = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[545])))
	by = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[548])))
	ji = *(*int32)(unsafe.Add(a, uint32(by)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, jh, by, ji)
	a = m.M
	if Y == 0 {
		goto aP
	}
	di = *(*int32)(unsafe.Add(a, uint32(Y)))
	if di < 1073741824 {
		goto aR
	}
	if X != Y {
		goto u
	}
	goto d
w:
	switch l2 + -1 {
	case 0:
		cC = aO
		goto M
	case 1:
		goto aU
	default:
		goto ay
	}
x:
	gJ = m.G1
	gK = Fn5981(m, l3, l1+l2<<2, b+64, b+208, l2, aP, gJ+77850)
	a = m.M
	if gK < 0 {
		goto l
	}
	gL = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if gL != 0 {
		goto aV
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < b4 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = b4 + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aS
aV:
	gM = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if gM != 0 {
		goto aX
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < b5 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = b5 + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aT
aX:
	gN = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if gN != 0 {
		goto aZ
	}
	gO = m.G5
	b6 = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < b6 {
		goto a0
	}
	gP = m.G5
	*(*int32)(unsafe.Add(a, uint32(gP))) = b6 + 1
a0:
	gQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gQ
aZ:
	gR = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if gR != 0 {
		goto a1
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < b7 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = b7 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aU
a1:
	gS = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if gS != 0 {
		goto a3
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < b8 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = b8 + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aV
a3:
	gT = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if gT != 0 {
		goto a5
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b9 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < b9 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = b9 + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aW
a5:
	gU = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if gU != 0 {
		goto a7
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ca = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ca {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = ca + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aX
a7:
	gV = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if gV != 0 {
		goto a9
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cb = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cb {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cb + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aY
a9:
	gW = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if gW != 0 {
		goto bb
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cc = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cc {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cc + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aZ
bb:
	gX = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if gX != 0 {
		goto bd
	}
	gY = m.G5
	cd = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < cd {
		goto be
	}
	gZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(gZ))) = cd + 1
be:
	g0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = g0
bd:
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if g1 != 0 {
		goto bf
	}
	g2 = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < ce {
		goto bg
	}
	g3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g3))) = ce + 1
bg:
	g4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = g4
bf:
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if g5 != 0 {
		goto bh
	}
	g6 = m.G5
	cf = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < cf {
		goto bi
	}
	g7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g7))) = cf + 1
bi:
	g8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g8
bh:
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if g9 != 0 {
		goto bj
	}
	ha = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < cg {
		goto bk
	}
	hb = m.G5
	*(*int32)(unsafe.Add(a, uint32(hb))) = cg + 1
bk:
	hc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hc
bj:
	hd = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if hd != 0 {
		goto bl
	}
	he = m.G5
	ch = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < ch {
		goto bm
	}
	hf = m.G5
	*(*int32)(unsafe.Add(a, uint32(hf))) = ch + 1
bm:
	hg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hg
bl:
	hh = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if hh != 0 {
		goto bn
	}
	hi = m.G5
	ci = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < ci {
		goto bo
	}
	hj = m.G5
	*(*int32)(unsafe.Add(a, uint32(hj))) = ci + 1
bo:
	hk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hk
bn:
	hl = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if hl != 0 {
		goto bp
	}
	hm = m.G5
	cj = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < cj {
		goto bq
	}
	hn = m.G5
	*(*int32)(unsafe.Add(a, uint32(hn))) = cj + 1
bq:
	ho = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ho
bp:
	hp = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if hp != 0 {
		goto br
	}
	hq = m.G5
	ck = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < ck {
		goto bs
	}
	hr = m.G5
	*(*int32)(unsafe.Add(a, uint32(hr))) = ck + 1
bs:
	hs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hs
br:
	ht = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if ht != 0 {
		goto bt
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cl = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cl {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cl + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = a0
bt:
	hu = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if hu != 0 {
		goto bv
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cm = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cm {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cm + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = a1
bv:
	hv = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if hv != 0 {
		goto bx
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cn = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cn {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cn + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = a2
bx:
	hw = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if hw != 0 {
		goto bz
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	co = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < co {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = co + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = a3
bz:
	hx = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if hx != 0 {
		goto bB
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	cp = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cp {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cp + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = a4
bB:
	hy = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if hy != 0 {
		goto bD
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	cq = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cq {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cq + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = a5
bD:
	hz = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if hz != 0 {
		goto bF
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	cr = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cr {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cr + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = a6
bF:
	hA = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if hA != 0 {
		goto bH
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	cs = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cs {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cs + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = a7
bH:
	hB = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if hB != 0 {
		goto bJ
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	ct = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ct {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = ct + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = a8
bJ:
	hC = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if hC != 0 {
		goto bL
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+76))
	cu = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cu {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cu + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = a9
bL:
	hD = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if hD != 0 {
		goto bN
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+80))
	cv = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cv {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cv + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ba
bN:
	hE = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if hE != 0 {
		goto bP
	}
	hF = m.G5
	cw = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < cw {
		goto bQ
	}
	hG = m.G5
	*(*int32)(unsafe.Add(a, uint32(hG))) = cw + 1
bQ:
	hH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = hH
bP:
	hI = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if hI != 0 {
		goto bR
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+84))
	cx = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cx {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cx + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bb
bR:
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if hJ != 0 {
		goto bT
	}
	hK = m.G33
	cy = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < cy {
		goto bU
	}
	hL = m.G33
	*(*int32)(unsafe.Add(a, uint32(hL))) = cy + 1
bU:
	hM = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = hM
bT:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if cz != 0 {
		bc = cz
		goto bV
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+88))
	cA = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cA {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cA + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ao
	bc = ao
bV:
	if l2 != 0 {
		as = bc
		goto g
	}
	hN = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if hN != 0 {
		as = bc
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap + 99017
	hO = m.G26
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_Format(m, hP, ap+98397, b+32)
	a = m.M
	goto l
y:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < b3 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = b3 + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aR
	goto x
ax:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < b2 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b2 + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aQ
	goto y
M:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	cD = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cD {
		cE = cC
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cD + 1
	hR = *(*int32)(unsafe.Add(a, uint32(b)+212))
	cE = hR
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bd
	if cE != 0 {
		goto b0
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cF {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cF + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = be
b0:
	hS = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if hS != 0 {
		goto b2
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cG {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cG + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bf
b2:
	hT = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if hT != 0 {
		goto b4
	}
	hU = m.G5
	cH = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < cH {
		goto b5
	}
	hV = m.G5
	*(*int32)(unsafe.Add(a, uint32(hV))) = cH + 1
b5:
	hW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = hW
b4:
	hX = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if hX != 0 {
		goto b6
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cI {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cI + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bg
b6:
	hY = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if hY != 0 {
		goto b8
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cJ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cJ {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cJ + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bh
b8:
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if hZ != 0 {
		goto ca
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cK = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cK {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cK + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bi
ca:
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if h0 != 0 {
		goto cc
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cL = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cL {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cL + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bj
cc:
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if h1 != 0 {
		goto ce
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cM = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cM {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cM + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bk
ce:
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if h2 != 0 {
		goto cg
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cN = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cN {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cN + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bl
cg:
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if h3 != 0 {
		goto ci
	}
	h4 = m.G5
	cO = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < cO {
		goto cj
	}
	h5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h5))) = cO + 1
cj:
	h6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = h6
ci:
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if h7 != 0 {
		goto ck
	}
	h8 = m.G5
	cP = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < cP {
		goto cl
	}
	h9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h9))) = cP + 1
cl:
	ia = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ia
ck:
	ib = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if ib != 0 {
		goto cm
	}
	ic = m.G5
	cQ = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < cQ {
		goto cn
	}
	id = m.G5
	*(*int32)(unsafe.Add(a, uint32(id))) = cQ + 1
cn:
	ie = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ie
cm:
	ig = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if ig != 0 {
		goto co
	}
	ih = m.G5
	cR = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < cR {
		goto cp
	}
	ii = m.G5
	*(*int32)(unsafe.Add(a, uint32(ii))) = cR + 1
cp:
	ij = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ij
co:
	ik = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if ik != 0 {
		goto cq
	}
	il = m.G5
	cS = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < cS {
		goto cr
	}
	im = m.G5
	*(*int32)(unsafe.Add(a, uint32(im))) = cS + 1
cr:
	in = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = in
cq:
	io = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if io != 0 {
		goto cs
	}
	ip = m.G5
	cT = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < cT {
		goto ct
	}
	iq = m.G5
	*(*int32)(unsafe.Add(a, uint32(iq))) = cT + 1
ct:
	ir = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ir
cs:
	is = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if is != 0 {
		goto cu
	}
	it = m.G5
	cU = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < cU {
		goto cv
	}
	iu = m.G5
	*(*int32)(unsafe.Add(a, uint32(iu))) = cU + 1
cv:
	iv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = iv
cu:
	iw = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if iw != 0 {
		goto cw
	}
	ix = m.G5
	cV = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < cV {
		goto cx
	}
	iy = m.G5
	*(*int32)(unsafe.Add(a, uint32(iy))) = cV + 1
cx:
	iz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = iz
cw:
	iA = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if iA != 0 {
		goto cy
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cW = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cW {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cW + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bm
cy:
	iB = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if iB != 0 {
		goto cA
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cX = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cX {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cX + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bn
cA:
	iC = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if iC != 0 {
		goto cC
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cY = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cY {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cY + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bo
cC:
	iD = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if iD != 0 {
		goto cE
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cZ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cZ {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cZ + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bp
cE:
	iE = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if iE != 0 {
		goto cG
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+56))
	c0 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < c0 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = c0 + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bq
cG:
	iF = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if iF != 0 {
		goto cI
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+60))
	c1 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < c1 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = c1 + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = br
cI:
	iG = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if iG != 0 {
		goto cK
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)+64))
	c2 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < c2 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = c2 + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bs
cK:
	iH = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if iH != 0 {
		goto cM
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+68))
	c3 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < c3 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = c3 + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bt
cM:
	iI = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if iI != 0 {
		goto cO
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)+72))
	c4 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < c4 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = c4 + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bu
cO:
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if iJ != 0 {
		goto cQ
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+76))
	c5 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < c5 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = c5 + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bv
cQ:
	iK = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if iK != 0 {
		goto cS
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+80))
	c6 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < c6 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = c6 + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bw
cS:
	iL = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if iL != 0 {
		goto cU
	}
	iM = m.G5
	c7 = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < c7 {
		goto cV
	}
	iN = m.G5
	*(*int32)(unsafe.Add(a, uint32(iN))) = c7 + 1
cV:
	iO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = iO
cU:
	iP = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if iP != 0 {
		goto cW
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+84))
	c8 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < c8 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = c8 + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bx
cW:
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if iQ != 0 {
		goto cY
	}
	iR = m.G33
	c9 = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < c9 {
		goto cZ
	}
	iS = m.G33
	*(*int32)(unsafe.Add(a, uint32(iS))) = c9 + 1
cZ:
	iT = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = iT
cY:
	da = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if da != 0 {
		as = da
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+88))
	db = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < db {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = db + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ar
	as = ar
	goto g
aU:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cB {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cB + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aq
	cC = aq
	goto M
az:
	dj = N + 7679
	goto aA
aB:
	dk = 1
	goto aC
aD:
	dl = N + 99017
	goto aE
L:
	if X == Z {
		goto d
	}
	goto u
aL:
	dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if dw == 0 {
		goto c2
	}
	jt = m.G8
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	jv = m.Env.PyErr_GivenExceptionMatches(m, dw, ju)
	a = m.M
	if jv == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c2:
	dx = Fn5927(m, bC)
	a = m.M
	if dx == 0 {
		goto F
	}
	C = dx
	goto J
aM:
	jz = m.Env.PyObject_GetAttr(m, C, dy)
	a = m.M
	A = jz
	goto aN
aO:
	dB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dB {
		goto N
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dC
	if dC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
N:
	dD = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[545])))
	bD = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[549])))
	jB = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, jA, bD, jB)
	a = m.M
	if ab == 0 {
		goto c3
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dE {
		I = ab
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dE + 1
	I = ab
O:
	jF = *(*int32)(unsafe.Add(a, uint32(A)+4))
	jG = m.G32
	if jF == jG {
		goto c4
	}
	O = A
	dL = 0
	dM = b + 64 | 4
	dN = -2147483647
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	bF = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[550])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[551])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jI
	ac = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[552])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = ac
	if ac == 0 {
		dY = O
		dZ = I
		goto c6
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dO {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dO + 1
c7:
	aw = m.Env.PyObject_Vectorcall(m, O, dM, dN, ac)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if ax == 0 {
		goto v
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dP {
		goto v
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dQ
	if dQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 0
	dR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dR {
		goto P
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dS
	if dS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
P:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+344))
	dT = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dT {
		goto Q
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = dU
	if dU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
Q:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dW {
		goto R
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dX
	if dX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
R:
	if aw != 0 {
		goto c8
	}
	dY = 0
	dZ = dV
c6:
	d0 = 0
	k = dY
	o = d0
	p = f
	l = dZ
	q = d0
	r = e
	x = dA
	goto b
c3:
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF == 0 {
		goto c9
	}
	jC = m.G8
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	jE = m.Env.PyErr_GivenExceptionMatches(m, dF, jD)
	a = m.M
	if jE == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c9:
	dG = Fn5927(m, bD)
	a = m.M
	if dG == 0 {
		goto G
	}
	I = dG
	goto O
c4:
	av = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = av
	bE = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dH {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dH + 1
da:
	dI = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dI {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dI + 1
db:
	dJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dJ {
		goto S
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dK
	if dK != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
S:
	O = bE
	dL = av
	dM = b + 64
	dN = 2
	goto c5
c8:
	d1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d1 {
		goto d
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d2
	if d2 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto d
aI:
	jM = m.Env.PyObject_SetAttr(m, z, d3, X)
	a = m.M
	d5 = jM
	goto aJ
aK:
	jN = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[553])))
	jO = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(jO)+76))
	if d8 == 0 {
		goto dc
	}
	jP = m.T0[d8].(func(*base.Module, int32, int32, int32) int32)(m, z, d7, dc)
	a = m.M
	d9 = jP
dd:
	ea = 0
	if ea <= d9 {
		goto de
	}
	bY = ea
	bZ = 87
	goto t
dc:
	jQ = m.Env.PyObject_SetAttr(m, z, d7, dc)
	a = m.M
	d9 = jQ
	goto dd
de:
	jR = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[554])))
	jS = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(jS)+76))
	if ec == 0 {
		goto df
	}
	jT = m.T0[ec].(func(*base.Module, int32, int32, int32) int32)(m, z, eb, dd)
	a = m.M
	ed = jT
dg:
	ee = 0
	if ee <= ed {
		goto dh
	}
	ge = 88
	goto H
df:
	jU = m.Env.PyObject_SetAttr(m, z, eb, dd)
	a = m.M
	ed = jU
	goto dg
dh:
	c = m.Env.X_PyDict_NewPresized(m, int32(20))
	a = m.M
	if c == 0 {
		ge = 90
		goto H
	}
	jV = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[555])))
	jX = m.Env.PyDict_SetItem(m, c, jW, jg)
	a = m.M
	if 0 <= jX {
		goto di
	}
	f5 = 0
dj:
	s = f
	t = 0
	n = c
	u = e
	v = f5
	w = 90
c:
	f6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < f6 {
		goto T
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = f7
	if f7 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
T:
	f8 = v
	f9 = s
	ga = t
	gb = u
	gc = w
	goto I
di:
	ef = 0
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[556])))
	j0 = m.Env.PyDict_SetItem(m, c, jZ, jf)
	a = m.M
	if j0 < ef {
		h = ef
		goto a
	}
	eg = 0
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[557])))
	j3 = m.Env.PyDict_SetItem(m, c, j2, y)
	a = m.M
	if j3 < eg {
		h = eg
		goto a
	}
	eh = 0
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[558])))
	j6 = m.Env.PyDict_SetItem(m, c, j5, jc)
	a = m.M
	if j6 < eh {
		h = eh
		goto a
	}
	ei = 0
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[559])))
	j9 = m.Env.PyDict_SetItem(m, c, j8, jb)
	a = m.M
	if j9 < ei {
		h = ei
		goto a
	}
	ej = 0
	ka = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[560])))
	kc = m.Env.PyDict_SetItem(m, c, kb, iV)
	a = m.M
	if kc < ej {
		h = ej
		goto a
	}
	ek = 0
	kd = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[561])))
	kf = m.Env.PyDict_SetItem(m, c, ke, ja)
	a = m.M
	if kf < ek {
		h = ek
		goto a
	}
	el = 0
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[562])))
	ki = m.Env.PyDict_SetItem(m, c, kh, i9)
	a = m.M
	if ki < el {
		h = el
		goto a
	}
	em = 0
	kj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[563])))
	kl = m.Env.PyDict_SetItem(m, c, kk, i8)
	a = m.M
	if kl < em {
		h = em
		goto a
	}
	en = 0
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[564])))
	ko = m.Env.PyDict_SetItem(m, c, kn, i7)
	a = m.M
	if ko < en {
		h = en
		goto a
	}
	eo = 0
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[565])))
	kr = m.Env.PyDict_SetItem(m, c, kq, i6)
	a = m.M
	if kr < eo {
		h = eo
		goto a
	}
	ep = 0
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[566])))
	ku = m.Env.PyDict_SetItem(m, c, kt, i5)
	a = m.M
	if ku < ep {
		h = ep
		goto a
	}
	eq = 0
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[567])))
	kx = m.Env.PyDict_SetItem(m, c, kw, i4)
	a = m.M
	if kx < eq {
		h = eq
		goto a
	}
	er = 0
	ky = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[568])))
	kA = m.Env.PyDict_SetItem(m, c, kz, i2)
	a = m.M
	if kA < er {
		h = er
		goto a
	}
	es = 0
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[569])))
	kD = m.Env.PyDict_SetItem(m, c, kC, i1)
	a = m.M
	if kD < es {
		h = es
		goto a
	}
	et = 0
	kE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[570])))
	kG = m.Env.PyDict_SetItem(m, c, kF, i0)
	a = m.M
	if kG < et {
		h = et
		goto a
	}
	eu = 0
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[571])))
	kJ = m.Env.PyDict_SetItem(m, c, kI, iZ)
	a = m.M
	if kJ < eu {
		h = eu
		goto a
	}
	ev = 0
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[572])))
	kM = m.Env.PyDict_SetItem(m, c, kL, iY)
	a = m.M
	if kM < ev {
		h = ev
		goto a
	}
	ew = 0
	kN = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[573])))
	kP = m.Env.PyDict_SetItem(m, c, kO, iX)
	a = m.M
	if kP < ew {
		h = ew
		goto a
	}
	ex = 0
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[574])))
	kS = m.Env.PyDict_SetItem(m, c, kR, iW)
	a = m.M
	if kS < ex {
		h = ex
		goto a
	}
	kT = m.G5
	if at == kT {
		goto h
	}
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[546])))
	F = Fn5906(m, kV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = F
	ey = 112
	bH = 0
	if F == bH {
		goto U
	}
	kW = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[547])))
	kX = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(kX)+72))
	if eA == 0 {
		goto dk
	}
	kY = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, F, ez)
	a = m.M
	B = kY
dl:
	if B == 0 {
		goto U
	}
	eB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eB {
		goto V
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eC
	if eC != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
V:
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[549])))
	bI = Fn5906(m, k1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = bI
	if bI != 0 {
		goto dm
	}
	k = 0
	o = c
	p = f
	l = B
	q = bH
	r = e
	x = 114
	goto b
a:
	f5 = h
	goto dj
U:
	aj = c
	ak = f
	al = bH
	am = e
	an = ey
	goto e
h:
	eV = 0
	k6 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[575])))
	k8 = m.Env.PyDict_SetItem(m, c, k7, iU)
	a = m.M
	if eV <= k8 {
		goto dn
	}
	aj = c
	ak = f
	al = eV
	am = e
	an = 117
	goto e
dk:
	kZ = m.Env.PyObject_GetAttr(m, F, ez)
	a = m.M
	B = kZ
	goto dl
dm:
	k2 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	k3 = m.G32
	if k2 == k3 {
		goto do
	}
	ay = 0
	P = B
	eH = b + 64 | 4
	eI = -2147483647
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bI
	bL = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[576])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k4
	k5 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[551])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k5
	ad = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[552])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ad
	if ad == 0 {
		eR = ay
		eS = P
		goto dq
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eJ {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = eJ + 1
dr:
	az = m.Env.PyObject_Vectorcall(m, P, eH, eI, ad)
	a = m.M
	Fn5895(m, ay)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(b)+344))
	eK = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eK {
		goto W
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = eL
	if eL != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(b)+348))
	eM = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < eM {
		goto X
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = eN
	if eN != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 0
	eO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eO {
		goto Y
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eP
	if eP != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Y:
	if az != 0 {
		goto ds
	}
	eQ = 0
	eR = eQ
	eS = eQ
dq:
	k = eR
	o = c
	p = f
	l = eS
	q = 0
	r = e
	x = ey
	goto b
do:
	bJ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < eD {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = eD + 1
dt:
	eE = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eE {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eE + 1
du:
	eF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eF {
		goto Z
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eG
	if eG != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Z:
	ay = bK
	P = bJ
	eH = b + 64
	eI = 2
	goto dp
ds:
	eT = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eT {
		goto h
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eU
	if eU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto h
dn:
	eW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eW {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eW + 1
dv:
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[548])))
	Q = Fn5906(m, la)
	a = m.M
	if Q != 0 {
		goto dw
	}
	bW = 0
aa:
	s = f
	t = bW
	n = e
	u = e
	v = c
	w = 119
	goto c
dw:
	eX = Fn5982(m, e, Q)
	a = m.M
	if eX < 0 {
		bW = Q
		goto aa
	}
	eY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eY {
		goto ab
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eZ
	if eZ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ab:
	if eX != 0 {
		goto dx
	}
	e0 = 0
	lb = m.G5
	e1 = Fn5982(m, e, lb)
	a = m.M
	if e1 < e0 {
		bW = e0
		goto aa
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e2 {
		goto ac
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e3
	if e3 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ac:
	if e1 != 0 {
		goto i
	}
	g = e
j:
	e9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e9 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e9 + 1
dy:
	le = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[548])))
	R = Fn5906(m, lf)
	a = m.M
	if R != 0 {
		goto dz
	}
	bV = 0
ad:
	s = f
	t = bV
	n = f
	u = g
	v = c
	w = 121
	goto c
i:
	lc = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(lc)+87)))
	if ld&16 != 0 {
		goto dA
	}
	g = e
	goto j
dx:
	e4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e4 {
		goto i
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e5
	if e5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto i
dA:
	e6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < e6 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = e6 + 1
dB:
	e7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e7 {
		g = y
		goto j
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e8
	if e8 != 0 {
		g = y
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = y
	goto j
dz:
	fa = Fn5982(m, f, R)
	a = m.M
	if fa < 0 {
		bV = R
		goto ad
	}
	fb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fb {
		goto ae
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fc
	if fc != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ae:
	if fa != 0 {
		goto dC
	}
	fd = 0
	lg = m.G5
	fe = Fn5982(m, f, lg)
	a = m.M
	if fe < fd {
		bV = fd
		goto ad
	}
	ff = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ff {
		goto af
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fg
	if fg != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
af:
	if fe != 0 {
		goto k
	}
	i = f
dD:
	j = m.Env.PyDict_New(m)
	a = m.M
	if j != 0 {
		goto dE
	}
	gg = c
	gh = i
	gi = g
	gj = 125
	goto C
k:
	fj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fj {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = fj + 1
dF:
	fk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fk {
		goto ag
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fl
	if fl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ag:
	i = y
	goto dD
dC:
	fh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fh {
		goto k
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fi
	if fi != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto k
dE:
	fm = 0
	S = 125
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[577])))
	lj = m.Env.PyDict_SetItem(m, j, li, je)
	a = m.M
	if !(fm <= lj) {
		s = i
		t = fm
		n = j
		u = g
		v = c
		w = S
		goto c
	}
	fn = 0
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[578])))
	lm = m.Env.PyDict_SetItem(m, j, ll, jd)
	a = m.M
	if !(fn <= lm) {
		s = i
		t = fn
		n = j
		u = g
		v = c
		w = S
		goto c
	}
	fo = 0
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[579])))
	lp = m.Env.PyDict_SetItem(m, j, lo, i)
	a = m.M
	if !(fo <= lp) {
		s = i
		t = fo
		n = j
		u = g
		v = c
		w = S
		goto c
	}
	fp = 0
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[580])))
	ls = m.Env.PyDict_SetItem(m, j, lr, g)
	a = m.M
	if !(fp <= ls) {
		s = i
		t = fp
		n = j
		u = g
		v = c
		w = S
		goto c
	}
	fq = 0
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[581])))
	lv = m.Env.PyDict_SetItem(m, j, lu, i3)
	a = m.M
	if !(fq <= lv) {
		s = i
		t = fq
		n = j
		u = g
		v = c
		w = S
		goto c
	}
	bO = 0
	lw = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[582])))
	ly = m.Env.PyDict_SetItem(m, j, lx, as)
	a = m.M
	if !(bO <= ly) {
		s = i
		t = bO
		n = j
		u = g
		v = c
		w = S
		goto c
	}
	aA = Fn5983(m, c, j)
	a = m.M
	if aA == 0 {
		s = i
		t = bO
		n = j
		u = g
		v = c
		w = 123
		goto c
	}
	fr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fr {
		goto ah
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fs
	if fs != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ah:
	ft = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ft {
		goto ai
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fu
	if fu != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ai:
	lz = m.G33
	if E == lz {
		goto aj
	}
	lA = m.G34
	if E == lA {
		goto aj
	}
	lB = m.G5
	if E != lB {
		goto dG
	}
aj:
	lC = m.G33
	fx = base.B2i32(E == lC)
dH:
	if fx == 0 {
		goto dI
	}
	fy = *(*int32)(unsafe.Add(a, uint32(E)))
	if fy < 1073741824 {
		fA = fy
		bP = E
		goto ak
	}
	J = E
al:
	fB = 0
	lD = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[583])))
	lF = m.Env.PyDict_SetItem(m, c, lE, J)
	a = m.M
	if fB <= lF {
		goto dJ
	}
	k = 0
	o = c
	p = i
	l = J
	q = fB
	r = g
	x = 133
	goto b
dG:
	fv = 0
	fw = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if fv <= fw {
		fx = fw
		goto dH
	}
	aj = c
	ak = i
	al = fv
	am = g
	an = 133
	goto e
ak:
	*(*int32)(unsafe.Add(a, uint32(bP))) = fA + 1
	J = bP
	goto al
dI:
	fz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fz {
		J = at
		goto al
	}
	fA = fz
	bP = at
	goto ak
dJ:
	fC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fC {
		goto am
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fD
	if fD != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
am:
	ae = 0
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == ae {
		bT = ae
		aE = ae
		bU = ae
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = 0
	lG = m.Env.PyDict_Size(m, c)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fE {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fE + 1
dK:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = bQ
	af = bQ
	ag = bQ
ao:
	fF = 1
	lH = Fn5984(m, c, lG, b+340, b+348, b+344, fF)
	a = m.M
	switch lH + fF {
	case 0:
		bT = af
		aE = c
		bU = ag
		goto an
	case 1:
		goto dL
	default:
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+348))
	Fn5895(m, ag)
	a = m.M
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = fG
	ah = *(*int32)(unsafe.Add(a, uint32(b)+344))
	Fn5895(m, af)
	a = m.M
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[548])))
	T = Fn5906(m, lJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = T
	if T == fG {
		goto dM
	}
	fH = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fH {
		goto ap
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fI
	if fI != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 0
	if ah == T {
		af = ah
		ag = aB
		goto ao
	}
	lK = m.Env.PyDict_SetItem(m, D, aB, ah)
	a = m.M
	if lK == 0 {
		af = ah
		ag = aB
		goto ao
	}
dM:
	bT = ah
	aE = c
	bU = aB
an:
	Fn5895(m, bU)
	a = m.M
	Fn5895(m, bT)
	a = m.M
	f3 = 135
	f4 = 0
	if aE == f4 {
		k = f4
		o = c
		p = i
		l = D
		q = ae
		r = g
		x = f3
		goto b
	}
	s = i
	t = D
	n = aE
	u = g
	v = c
	w = f3
	goto c
dL:
	fJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fJ {
		goto aq
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fK
	if fK != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	Fn5895(m, ag)
	a = m.M
	Fn5895(m, af)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = G
	if G != 0 {
		goto dN
	}
	lL = m.G1
	lM = m.G6
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	m.Env.PyErr_SetString(m, lN, lL+46945)
	a = m.M
	bR = 0
	bS = 137
ar:
	k = bR
	o = c
	p = i
	l = 0
	q = D
	r = g
	x = bS
	goto b
dN:
	fL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fL {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = fL + 1
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[584])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	H = Fn5921(m, lP, b+68, -2147483646)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fM {
		goto as
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fN
	if fN != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
as:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = fO
	aC = 137
	if H == fO {
		bR = ai
		bS = aC
		goto ar
	}
	lQ = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[585])))
	lR = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(lR)+72))
	if fQ == 0 {
		goto dP
	}
	lS = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, H, fP)
	a = m.M
	K = lS
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = K
	if K != 0 {
		goto dR
	}
	k = ai
	o = c
	p = i
	l = H
	q = D
	r = g
	x = aC
	goto b
dP:
	lT = m.Env.PyObject_GetAttr(m, H, fP)
	a = m.M
	K = lT
	goto dQ
dR:
	fR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fR {
		goto at
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fS
	if fS != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
at:
	U = m.Env.PyDict_Copy(m, D)
	a = m.M
	if U == 0 {
		bR = ai
		bS = aC
		goto ar
	}
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[586])))
	aD = Fn5985(m, K, lV, U)
	a = m.M
	if aD == 0 {
		k = ai
		o = c
		p = i
		l = U
		q = D
		r = g
		x = aC
		goto b
	}
	fT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fT {
		goto au
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fU
	if fU != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 0
	fV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fV {
		goto av
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fW
	if fW != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
av:
	fX = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fX {
		goto aw
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fY
	if fY != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aw:
	fZ = m.G5
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < f0 {
		f2 = fZ
		goto dS
	}
	f1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f1))) = f0 + 1
	f2 = f1
dS:
	aH = f2
	aI = c
	aJ = i
	aK = D
	aL = g
	goto B
}
func Fn6727(m *base.Module, l0 int32) int32 {
	a := m.M
	var h0, e, h1, cP, h2, h3, h4, cQ, cR, bu, bU, cS, cT, cU, cV, cW int32
	var cX, bV, h5, h6, h7, h8, bW, cY, bX, cZ, h9, c0, bY, ia, c1, ib int32
	var c2, c3, c4, c5, c6, c7, c8, bZ, v, aZ, c9, da, b0, ic, id, aD int32
	var bv, ap, ie, ig, db, dc, ih, dd, de, b1, a0, ii, ij, b2, bw, b3 int32
	var b4, bx, by, b5, bz, b6, b7, ik, il, df, dg, bA, im, bB, dh, di int32
	var in, dj, dk, io, aq, dl, ip, dm, iq, dn, ir, do, is, dp, it, dq int32
	var iu, dr, ds, dt, b8, du, b9, iv, iw, ix, dv, iy, dw, ca, iz, dx int32
	var iA, dy, a1, dz, dA, dB, dC, iB, iC, dD, iD, iE, iF, iG, cb, iH int32
	var iI, iJ, iK, cc, iL, iM, dE, iN, iO, V, cd, iP, iQ, iR, dF, iS int32
	var T, dG, dH, bC, dI, aE, dJ, iT, iU, iV, dK, dL, aF, dM, iW, iX int32
	var iY, dN, dO, dP, dQ, dR, iZ, ce, i0, ar, dS, i1, dT, aG, dU, i2 int32
	var i3, i4, dV, dW, dX, dY, a2, i5, i6, i7, i8, dZ, i9, r, bD, d0 int32
	var d1, d2, aa, d3, aH, d4, ja, jb, jc, d5, d6, aI, d7, jd, je, jf int32
	var d8, d9, aJ, ea, jg, jh, ji, eb, ec, aK, ed, jj, jk, jl, ee, ef int32
	var eg, eh, ei, jm, bE, jn, as, ej, jo, ek, aL, el, jp, jq, jr, em int32
	var en, eo, ep, j, bF, eq, js, jt, ju, o, ab, er, es, jv, jw, jx int32
	var et, jy, jz, jA, eu, ev, ew, ac, ex, ey, jB, jC, jD, ez, jE, jF int32
	var jG, eA, eB, eC, ad, eD, eE, jH, jI, jJ, eF, jK, jL, jM, eG, eH int32
	var cf, U, eI, eJ, jN, jO, jP, eK, eL, jQ, jR, jS, eM, jT, jU, jV int32
	var eN, eO, eP, jW, jX, jY, eQ, eR, bG, eS, jZ, j0, j1, eT, eU, j2 int32
	var j3, aM, eV, p, eW, eX, eY, s, cg, eZ, e0, K, bH, ch, e1, j4 int32
	var j5, w, e2, j6, j7, e3, e4, j8, j9, e5, e6, e7, ka, kb, e8, ci int32
	var kc, kd, at, ke, e9, fa, kf, kg, kh, fb, fc, fd, fe, ff, fg, fh int32
	var fi, bI, x, fj, bJ, fk, ki, kj, kk, fl, fm, kl, km, kn, cj, fn int32
	var ko, kp, kq, a3, kr, ks, kt, ku, ae, kv, a4, fo, fp, kw, kx, ky int32
	var fq, fr, L, fs, ck, ft, kz, kA, kB, cl, fu, kC, kD, kE, a5, kF int32
	var kG, kH, kI, af, kJ, a6, fv, fw, kK, kL, kM, fx, fy, N, fz, cm int32
	var fA, kN, kO, kP, cn, fB, kQ, kR, kS, a7, kT, kU, kV, kW, ag, kX int32
	var a8, bK, fC, kY, kZ, k0, fD, fE, k1, k2, aN, fF, q, fG, fH, fI int32
	var f, co, fJ, fK, g, fL, cp, fM, k3, k4, b, fN, k5, k6, fO, fP int32
	var h, fQ, fR, k7, k8, k9, fS, fT, la, lb, lc, fU, fV, ld, le, lf int32
	var fW, fX, lg, lh, li, fY, fZ, lj, lk, ll, f0, f1, lm, ln, lo, lp int32
	var lq, lr, f2, ls, lt, f3, f4, f5, f6, lu, lv, lw, f7, lx, ly, lz int32
	var lA, f8, f9, lB, lC, lD, ga, lE, lF, lG, lH, gb, gc, lI, lJ, lK int32
	var gd, lL, lM, lN, lO, ge, gf, lP, lQ, lR, gg, lS, lT, lU, lV, gh int32
	var gi, lW, lX, lY, gj, lZ, l1, l2, l3, gk, gl, l4, l5, l6, gm, l7 int32
	var l8, l9, ma, gn, cq, ah, mb, mc, aO, cr, gp, md, au, gq, ai, gr int32
	var gs, gt, gu, W, cs, gv, me, mf, mg, a9, mh, mi, mj, mk, av, ml int32
	var ba, aw, gw, gx, gy, gz, gA, mm, mn, mo, gB, mp, mq, gC, gD, gE int32
	var gF, mr, ms, ax, mt, gG, gH, mu, mv, mw, gI, gJ, gK, gL, gM, gN int32
	var gO, gP, bL, O, gQ, ct, gR, mx, my, mz, cu, gS, mA, mB, mC, bb int32
	var mD, mE, mF, mG, aj, mH, bc, gT, gU, mI, mJ, mK, gV, gW, i, gX int32
	var ay, mL, mM, mN, mO, gY, mP, mQ, mR, mS, gZ, mT, mU, mV, mW, g0 int32
	var mX, mY, mZ, m0, cv, m1, m2, m3, m4, t, g1, g2, m5, m6, m7, g3 int32
	var g4, m8, m9, na, g5, g6, nb, nc, nd, g7, g8, ne, nf, ng, g9, ha int32
	var nh, ni, nj, cw, hb, nk, nl, nm, bd, nn, no, np, nq, X, nr, hc int32
	var hd, he, hf, hg, hh, hi, hj, ns, nt, nu, hk, hl, cx, nv, nw, nx int32
	var ny, cy, nz, nA, nB, nC, aP, hm, hn, nD, nE, nF, ho, hp, az, hq int32
	var Y, Z, ak, al, am, hr, cz, cA, cB, cC, cD, hs, cE, cF, cG, cH int32
	var cI, be, bf, aQ, aR, aS, aT, aU, ht, P, Q, R, S, hu, y, z int32
	var A, B, C, D, an, ao, k, l, n, hv, hw, hx, hy, hz, hA, hB int32
	var E, F, G, H, u, I, J, hC, hD, bM, bN, bO, bP, bQ, bR, hE int32
	var hF, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, hG, hH, bq, br, bs int32
	var bt, aV, aW, aX, aY, hI, hJ, aA, aB, aC, hK, hL, bS, hM, hN, hO int32
	var cJ, cK, hP, hQ, nG, nH, nI, cL, cM, hR, hS, hT, hU, c, d, nJ int32
	var hV, nK, nL, cN, hW, bT, nM, hX, hY, nN, nO, nP, nQ, nR, nS, hZ int32
	var cO int32
	var nT int64
	_, _, _, _, _, _, _, _, _ = h9, ke, kv, kJ, kX, ml, mt, mH, nr
	h0 = m.G0
	e = h0 - 256
	m.G0 = e
	h1 = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[587])))
	if cP == 0 {
		goto aG
	}
	if cP != l0 {
		goto aH
	}
	cO = 0
A:
	m.G0 = e + 256
	return cO
aG:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cQ {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cQ + 1
aI:
	cR = m.G1
	*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[587]))) = l0
	bu = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[588]))) = bu
	bU = 0
	if bu != 0 {
		goto aJ
	}
	c = bU
	d = 1
a:
	nJ = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[587])))
	if hV == 0 {
		goto aK
	}
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[588])))
	if c^1|base.B2i32(nL == 0) != 0 {
		bT = hV
		goto aL
	}
	cN = m.G1
	Fn6741(m, cN+56228, d, cN+2879)
	a = m.M
	hW = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[587])))
	if hW == 0 {
		goto h
	}
	bT = hW
aL:
	nM = m.G1
	*(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[587]))) = 0
	hX = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hX {
		goto h
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hY
	if hY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
h:
	nR = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[587])))
	if nS != 0 {
		goto aM
	}
	hZ = -1
aN:
	cO = hZ
	goto A
aH:
	h2 = m.G1
	h3 = m.G6
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	m.Env.PyErr_SetString(m, h4, h2+96483)
	a = m.M
	cO = -1
	goto A
aJ:
	cS = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cS {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cS + 1
aO:
	cT = m.G1
	cU = m.Env.PyImport_AddModuleRef(m, cT+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[589]))) = cU
	if cU == 0 {
		c = bU
		d = 1
		goto a
	}
	cV = m.G1
	cW = m.Env.PyImport_AddModuleRef(m, cV+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[590]))) = cW
	if cW == 0 {
		c = bU
		d = 1
		goto a
	}
	cX = 0
	bV = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[587])))
	h6 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[589])))
	h7 = m.Env.PyObject_SetAttrString(m, h5, bV+79331, h6)
	a = m.M
	if !(cX <= h7) {
		c = cX
		d = 1
		goto a
	}
	h8 = m.G7
	bW = *(*int32)(unsafe.Add(a, uint32(h8)))
	if bW&-65536 == 51314688 {
		goto aP
	}
	cY = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(bW) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(bW)>>(uint(cY)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	bX = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bX + 56233
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bX + 50919
	cZ = e + 48
	h9 = m.Env.PyOS_snprintf(m, cZ, int32(200), bX+70480, e+cY)
	a = m.M
	c0 = 1
	bY = 0
	ia = m.Env.PyErr_WarnEx(m, bY, cZ, c0)
	a = m.M
	if ia < bY {
		c = bY
		d = c0
		goto a
	}
aP:
	c1 = 0
	ib = m.G1
	c2 = m.Env.PyTuple_New(m, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[591]))) = c2
	if c2 == 0 {
		c = c1
		d = 1
		goto a
	}
	c3 = 0
	c4 = m.G1
	c5 = m.Env.PyBytes_FromStringAndSize(m, c4+99017, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[592]))) = c5
	if c5 == 0 {
		c = c3
		d = 1
		goto a
	}
	c6 = 0
	c7 = m.G1
	c8 = m.Env.PyUnicode_FromStringAndSize(m, c7+99017, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[593]))) = c8
	if c8 == 0 {
		c = c6
		d = 1
		goto a
	}
	bZ = 0
	v = m.Env.PyBytes_FromStringAndSize(m, bZ, int32(5012))
	a = m.M
	if v == bZ {
		c = bZ
		d = 1
		goto a
	}
	aZ = v + 16
	c9 = 0
	da = c9
	b0 = c9
aQ:
	ic = m.G1
	id = int32(*(*uint8)(unsafe.Add(a, uint32(ic+369456+b0))))
	aD = da
	bv = id | 65280
	ap = b0 + 1
aR:
	if bv&1 == 0 {
		goto aS
	}
	ie = m.G1
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(ie+369456+ap))))
	*(*uint8)(unsafe.Add(a, uint32(aZ+aD))) = uint8(ig)
	db = 1
	bx = aD + db
	by = ap + db
aT:
	if 5012 <= uint32(bx) {
		goto aU
	}
	if bv&512 == 0 {
		da = bx
		b0 = by
		goto aQ
	}
	aD = bx
	bv = int32(uint32(bv) >> 1)
	ap = by
	goto aR
aU:
	if by != 2956 {
		goto aV
	}
	b5 = 0
	bz = b5
	b6 = b5
	b7 = b5
aW:
	ik = m.G1
	il = int32(*(*uint16)(unsafe.Add(a, uint32(ik+369024+bz))))
	df = il & 1023
	dg = 0
	bA = m.Env.PyUnicode_DecodeUTF8(m, aZ+b6, df, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bA
	if bA == dg {
		bB = bA
		goto B
	}
	if uint32(b7) < 34 {
		bB = bA
		goto B
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	im = *(*int32)(unsafe.Add(a, uint32(e)+48))
	bB = im
B:
	if bB != 0 {
		goto aX
	}
	dh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dh {
		goto C
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = di
	if di != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	c = 0
	d = 1
	goto a
aS:
	dc = ap + 2
	ih = m.G1
	dd = ih + 369456 + ap
	de = int32(*(*int8)(unsafe.Add(a, uint32(dd))))
	b1 = de & 255
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(dd+1))))
	if de <= -1 {
		goto aY
	}
	b2 = dc
	bw = a0
	b3 = b1
D:
	b4 = bw + 3
	if b4 == 0 {
		goto aZ
	}
	base.MemoryCopy(m, aZ+aD, aZ+(aD-(b3+bw))+-3, b4)
aZ:
	bx = b4 + aD
	by = b2
	goto aT
aY:
	if !(base.I32_extend8_s(a0) < 0) {
		b2 = dc
		bw = a0 & 31
		b3 = a0<<2&384 + b1
		goto D
	}
	ii = m.G1
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(ii+369456+ap+2))))
	b2 = ap + 3
	bw = ij
	b3 = a0<<7&16256 + b1
	goto D
E:
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	c = hT
	d = hU
	goto a
aV:
	nG = m.G1
	nH = m.G6
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	m.Env.PyErr_SetString(m, nI, nG+69012)
	a = m.M
	cL = 0
	cM = 1
	hR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hR {
		c = cL
		d = cM
		goto a
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hS
	if hS != 0 {
		c = cL
		d = cM
		goto a
	}
	hT = cL
	hU = cM
	goto E
a0:
	io = m.G1
	aq = aZ + dj
	dl = m.Env.PyBytes_FromStringAndSize(m, aq, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[594]))) = dl
	if dl == 0 {
		goto k
	}
	ip = m.G1
	dm = m.Env.PyBytes_FromStringAndSize(m, aq+8, int32(216))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[595]))) = dm
	if dm == 0 {
		goto k
	}
	iq = m.G1
	dn = m.Env.PyBytes_FromStringAndSize(m, aq+224, int32(43))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[596]))) = dn
	if dn == 0 {
		goto k
	}
	ir = m.G1
	do = m.Env.PyBytes_FromStringAndSize(m, aq+267, int32(45))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[597]))) = do
	if do == 0 {
		goto k
	}
	is = m.G1
	dp = m.Env.PyBytes_FromStringAndSize(m, aq+312, int32(53))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[598]))) = dp
	if dp == 0 {
		goto k
	}
	it = m.G1
	dq = m.Env.PyBytes_FromStringAndSize(m, aq+365, int32(36))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[599]))) = dq
	if dq == 0 {
		goto k
	}
	iu = m.G1
	dr = m.Env.PyBytes_FromStringAndSize(m, aq+401, int32(19))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[600]))) = dr
	if dr == 0 {
		goto k
	}
	ds = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ds {
		goto F
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dt
	if dt != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	b8 = 120
a1:
	du = 0
	b9 = 1
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv+933716+b8)))
	ix = m.Env.PyObject_Hash(m, iw)
	a = m.M
	if ix == -1 {
		c = du
		d = b9
		goto a
	}
	dv = b8 + 4
	if dv != 572 {
		b8 = dv
		goto a1
	}
	iy = m.G1
	dw = m.Env.PyFloat_FromDouble(m, float64(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[601]))) = dw
	if dw == 0 {
		c = du
		d = b9
		goto a
	}
	ca = 0
	iz = m.G1
	dx = m.Env.PyLong_FromLong(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[602]))) = dx
	if dx == ca {
		c = ca
		d = b9
		goto a
	}
	iA = m.G10
	*(*int32)(unsafe.Add(a, uint32(e))) = iA
	dy = 1
	a1 = m.Env.PyTuple_Pack(m, dy, e)
	a = m.M
	if a1 == 0 {
		goto a2
	}
	dz = m.G1
	dA = Fn6728(m, 0, dz+792048, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[603]))) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dB {
		dD = dA
		goto a3
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dC
	if dC != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
a4:
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[603])))
	dD = iC
a3:
	if dD != 0 {
		goto G
	}
a2:
	iD = m.Env.PyErr_Occurred(m)
	a = m.M
	if iD == 0 {
		goto G
	}
	c = 1
	d = dy
	goto a
aX:
	in = m.G1
	*(*int32)(unsafe.Add(a, uint32(in+933716+bz+120))) = bB
	dj = b6 + df
	dk = b7 + 1
	if dk != 106 {
		bz = bz + 4
		b6 = dj
		b7 = dk
		goto aW
	}
	goto a0
k:
	cJ = 0
	cK = 1
	hP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hP {
		c = cJ
		d = cK
		goto a
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hQ
	if hQ == 0 {
		hT = cJ
		hU = cK
		goto E
	}
	c = cJ
	d = cK
	goto a
G:
	iE = m.Env.PyErr_Occurred(m)
	a = m.M
	if iE != 0 {
		goto f
	}
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[604])))
	if iG == 0 {
		goto a5
	}
	cb = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[587])))
	iI = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[605])))
	iJ = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[606])))
	iK = m.Env.PyObject_SetAttr(m, iH, iI, iJ)
	a = m.M
	if iK < 0 {
		goto f
	}
a5:
	cc = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cc == 0 {
		goto f
	}
	iL = m.G1
	iM = m.Env.PyDict_GetItemString(m, cc, iL+56233)
	a = m.M
	if iM != 0 {
		goto a6
	}
	dE = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[587])))
	iO = m.Env.PyDict_SetItemString(m, cc, dE+56233, iN)
	a = m.M
	if iO < 0 {
		goto f
	}
a6:
	V = m.G1
	cd = m.G23
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[607]))) = cd
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[608]))) = cd
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[609]))) = cd
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[610]))) = V + 934256
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[611]))) = V + 934188
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[612]))) = V + 934156
	iP = Fn6729(m)
	a = m.M
	if iP < 0 {
		goto f
	}
	iQ = Fn6730(m)
	a = m.M
	if iQ < 0 {
		goto f
	}
	iR = Fn6731(m)
	a = m.M
	if iR < 0 {
		goto f
	}
	dF = m.G1
	nT = *(*int64)(unsafe.Add(a, uint32(dF)+uint32(_consts[613])))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = nT
	iS = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[614])))
	T = Fn6732(m, iS, e+48, 2)
	a = m.M
	if T == 0 {
		goto f
	}
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[615])))
	bC = 1
	dI = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[613])))
	aE = Fn6733(m, T, dI)
	a = m.M
	if aE == 0 {
		an = bC
		ao = T
		goto i
	}
	dJ = 0
	iT = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[588])))
	iV = m.Env.PyDict_SetItem(m, iU, dI, aE)
	a = m.M
	if iV < dJ {
		P = aE
		Q = bC
		R = dJ
		S = T
		goto e
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dK {
		goto H
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dL
	if dL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
H:
	aF = Fn6733(m, T, dH)
	a = m.M
	if aF == 0 {
		an = bC
		ao = T
		goto i
	}
	dM = 0
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[588])))
	iY = m.Env.PyDict_SetItem(m, iX, dH, aF)
	a = m.M
	if iY < dM {
		P = aF
		Q = bC
		R = dM
		S = T
		goto e
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dN {
		goto I
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dO
	if dO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
I:
	dP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dP {
		goto J
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dQ
	if dQ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
J:
	dR = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[616])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = iZ
	ce = 1
	i0 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[617])))
	ar = Fn6732(m, i0, e+48, ce)
	a = m.M
	if ar != 0 {
		goto a7
	}
	c = ce
	d = 3
	goto a
f:
	hO = 1
	c = hO
	d = hO
	goto a
o:
	if aC == 0 {
		goto s
	}
	hK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hK {
		goto s
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = hL
	if hL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
s:
	bS = 1
	if aB == 0 {
		c = bS
		d = aA
		goto a
	}
	hM = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hM {
		c = bS
		d = aA
		goto a
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hN
	if hN != 0 {
		c = bS
		d = aA
		goto a
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	c = bS
	d = aA
	goto a
p:
	hI = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hI {
		aA = aV
		aB = aW
		aC = aX
		goto o
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hJ
	if hJ != 0 {
		aA = aV
		aB = aW
		aC = aX
		goto o
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	aA = aV
	aB = aW
	aC = aX
	goto o
q:
	if bt == 0 {
		aA = bq
		aB = br
		aC = bs
		goto o
	}
	aV = bq
	aW = br
	aX = bs
	aY = bt
	goto p
t:
	hG = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hG {
		bq = bl
		br = bm
		bs = bn
		bt = bp
		goto q
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hH
	if hH != 0 {
		bq = bl
		br = bm
		bs = bn
		bt = bp
		goto q
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	bq = bl
	br = bm
	bs = bn
	bt = bp
	goto q
r:
	if bj == 0 {
		bq = bg
		br = bh
		bs = bi
		bt = bk
		goto q
	}
	bl = bg
	bm = bh
	bn = bi
	bo = bj
	bp = bk
	goto t
K:
	hE = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hE {
		bg = bN
		bh = bO
		bi = bP
		bj = bQ
		bk = bR
		goto r
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hF
	if hF != 0 {
		bg = bN
		bh = bO
		bi = bP
		bj = bQ
		bk = bR
		goto r
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	bg = bN
	bh = bO
	bi = bP
	bj = bQ
	bk = bR
	goto r
d:
	hC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hC {
		goto L
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hD
	if hD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	if E == 0 {
		bg = F
		bh = G
		bi = H
		bj = I
		bk = J
		goto r
	}
	bM = E
	bN = F
	bO = G
	bP = H
	bQ = I
	bR = J
	goto K
M:
	hB = 0
	E = hB
	F = hw
	G = hx
	H = hy
	u = hz
	I = hB
	J = hA
	goto d
b:
	hv = 0
	hw = k
	hx = l
	hy = hv
	hz = n
	hA = hv
	goto M
i:
	k = an
	l = 0
	n = ao
	goto b
c:
	E = y
	F = z
	G = A
	H = B
	u = C
	I = 0
	J = D
	goto d
e:
	hu = 0
	y = P
	z = Q
	A = R
	B = hu
	C = S
	D = hu
	goto c
a7:
	dS = 3
	i1 = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[616])))
	aG = Fn6733(m, ar, dT)
	a = m.M
	if aG == 0 {
		an = dS
		ao = ar
		goto i
	}
	dU = 0
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[588])))
	i4 = m.Env.PyDict_SetItem(m, i3, dT, aG)
	a = m.M
	if i4 < dU {
		P = aG
		Q = dS
		R = dU
		S = ar
		goto e
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dV {
		goto N
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dW
	if dW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
N:
	dX = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dX {
		goto O
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dY
	if dY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
O:
	a2 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[618])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[619])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[620])))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[621])))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = i8
	dZ = 4
	i9 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[622])))
	r = Fn6732(m, i9, e+48, dZ)
	a = m.M
	if r == 0 {
		c = ce
		d = dZ
		goto a
	}
	bD = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[621])))
	d1 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[620])))
	d2 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[619])))
	aa = 4
	d3 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[618])))
	aH = Fn6733(m, r, d3)
	a = m.M
	if aH == 0 {
		an = aa
		ao = r
		goto i
	}
	d4 = 0
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[588])))
	jc = m.Env.PyDict_SetItem(m, jb, d3, aH)
	a = m.M
	if jc < d4 {
		P = aH
		Q = aa
		R = d4
		S = r
		goto e
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d5 {
		goto P
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d6
	if d6 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
P:
	aI = Fn6733(m, r, d2)
	a = m.M
	if aI == 0 {
		an = aa
		ao = r
		goto i
	}
	d7 = 0
	jd = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[588])))
	jf = m.Env.PyDict_SetItem(m, je, d2, aI)
	a = m.M
	if jf < d7 {
		P = aI
		Q = aa
		R = d7
		S = r
		goto e
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d8 {
		goto Q
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d9
	if d9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
Q:
	aJ = Fn6733(m, r, d1)
	a = m.M
	if aJ == 0 {
		an = aa
		ao = r
		goto i
	}
	ea = 0
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[588])))
	ji = m.Env.PyDict_SetItem(m, jh, d1, aJ)
	a = m.M
	if ji < ea {
		P = aJ
		Q = aa
		R = ea
		S = r
		goto e
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eb {
		goto R
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ec
	if ec != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
R:
	aK = Fn6733(m, r, d0)
	a = m.M
	if aK == 0 {
		an = aa
		ao = r
		goto i
	}
	ed = 0
	jj = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[588])))
	jl = m.Env.PyDict_SetItem(m, jk, d0, aK)
	a = m.M
	if jl < ed {
		P = aK
		Q = aa
		R = ed
		S = r
		goto e
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ee {
		goto S
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ef
	if ef != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
S:
	eg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eg {
		goto T
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eh
	if eh != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	ei = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[623])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = jm
	bE = 1
	jn = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[624])))
	as = Fn6732(m, jn, e+48, bE)
	a = m.M
	if as == 0 {
		c = bE
		d = 5
		goto a
	}
	ej = 5
	jo = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[623])))
	aL = Fn6733(m, as, ek)
	a = m.M
	if aL == 0 {
		an = ej
		ao = as
		goto i
	}
	el = 0
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[588])))
	jr = m.Env.PyDict_SetItem(m, jq, ek, aL)
	a = m.M
	if jr < el {
		P = aL
		Q = ej
		R = el
		S = as
		goto e
	}
	em = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < em {
		goto U
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = en
	if en != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
U:
	eo = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eo {
		goto V
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ep
	if ep != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
V:
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		c = bE
		d = 10
		goto a
	}
	bF = 0
	eq = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[625])))
	jt = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[626])))
	ju = m.Env.PyDict_SetItem(m, j, js, jt)
	a = m.M
	if !(bF <= ju) {
		k = 10
		l = bF
		n = j
		goto b
	}
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		k = 12
		l = bF
		n = j
		goto b
	}
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		P = o
		Q = 12
		R = bF
		S = j
		goto e
	}
	er = 0
	es = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[625])))
	jw = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[627])))
	jx = m.Env.PyDict_SetItem(m, ab, jv, jw)
	a = m.M
	if jx < er {
		be = er
		bf = ab
		goto n
	}
	et = 0
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[628])))
	jA = m.Env.PyDict_SetItem(m, o, jz, ab)
	a = m.M
	if jA < et {
		be = et
		bf = ab
		goto n
	}
	eu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eu {
		goto W
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ev
	if ev != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
W:
	ew = 13
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		cI = ew
		goto u
	}
	ex = 0
	ey = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[625])))
	jC = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[627])))
	jD = m.Env.PyDict_SetItem(m, ac, jB, jC)
	a = m.M
	if jD < ex {
		aQ = o
		aR = ew
		aS = ex
		aT = j
		aU = ac
		goto m
	}
	ez = 0
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[629])))
	jG = m.Env.PyDict_SetItem(m, o, jF, ac)
	a = m.M
	if jG < ez {
		be = ez
		bf = ac
		goto n
	}
	eA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eA {
		goto X
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eB
	if eB != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
X:
	eC = 14
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		cI = eC
		goto u
	}
	eD = 0
	eE = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[625])))
	jI = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[627])))
	jJ = m.Env.PyDict_SetItem(m, ad, jH, jI)
	a = m.M
	if jJ < eD {
		aQ = o
		aR = eC
		aS = eD
		aT = j
		aU = ad
		goto m
	}
	eF = 0
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[630])))
	jM = m.Env.PyDict_SetItem(m, o, jL, ad)
	a = m.M
	if jM < eF {
		be = eF
		bf = ad
		goto n
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eG {
		goto Y
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eH
	if eH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
Y:
	cf = 15
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		cI = cf
		goto u
	}
	eI = 0
	eJ = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[625])))
	jO = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[631])))
	jP = m.Env.PyDict_SetItem(m, U, jN, jO)
	a = m.M
	if jP < eI {
		aQ = o
		aR = cf
		aS = eI
		aT = j
		aU = U
		goto m
	}
	eK = 0
	eL = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[632])))
	jR = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[602])))
	jS = m.Env.PyDict_SetItem(m, U, jQ, jR)
	a = m.M
	if jS < eK {
		aQ = o
		aR = cf
		aS = eK
		aT = j
		aU = U
		goto m
	}
	eM = 0
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[633])))
	jV = m.Env.PyDict_SetItem(m, o, jU, U)
	a = m.M
	if jV < eM {
		be = eM
		bf = U
		goto n
	}
	eN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eN {
		goto Z
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eO
	if eO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Z:
	eP = 0
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[634])))
	jY = m.Env.PyDict_SetItem(m, j, jX, o)
	a = m.M
	if eP <= jY {
		goto a8
	}
	P = o
	Q = 10
	R = eP
	S = j
	goto e
m:
	ht = 0
	E = aQ
	F = aR
	G = aS
	H = ht
	u = aT
	I = aU
	J = ht
	goto d
n:
	aQ = o
	aR = 12
	aS = be
	aT = j
	aU = bf
	goto m
u:
	P = o
	Q = cI
	R = 0
	S = j
	goto e
a8:
	eQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eQ {
		goto aa
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eR
	if eR != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	bG = 0
	eS = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[588])))
	j0 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[635])))
	j1 = m.Env.PyDict_SetItem(m, jZ, j0, j)
	a = m.M
	if !(bG <= j1) {
		k = 9
		l = bG
		n = j
		goto b
	}
	eT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eT {
		goto ab
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eU
	if eU != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ab:
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[623])))
	aM = Fn6734(m, j3)
	a = m.M
	if aM == 0 {
		c = bE
		d = 20
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aM
	eV = 20
	p = m.Env.PyTuple_FromArray(m, e+48, int32(1))
	a = m.M
	if p == 0 {
		k = eV
		l = bG
		n = aM
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eW {
		goto ac
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eX
	if eX != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ac:
	eY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eY {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = eY + 1
a9:
	s = Fn6735(m, p)
	a = m.M
	if s == 0 {
		cg = 0
		E = p
		F = eV
		G = bG
		H = cg
		u = p
		I = cg
		J = cg
		goto d
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eZ {
		goto ad
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e0
	if e0 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ad:
	K = Fn6736(m, s)
	a = m.M
	if K != 0 {
		goto ba
	}
	cE = p
	cF = 20
	cG = s
ae:
	cH = 0
	bM = cE
	bN = cF
	bO = cH
	bP = cH
	bQ = cG
	bR = cH
	goto K
ba:
	bH = 20
	ch = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[636])))
	j4 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[637])))
	j5 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[638])))
	w = Fn6737(m, K, s, e1, e1, j4, j5)
	a = m.M
	if w == 0 {
		aQ = p
		aR = bH
		aS = 0
		aT = K
		aU = s
		goto m
	}
	if s == p {
		goto bb
	}
	e2 = 0
	j6 = m.G1
	j7 = m.Env.PyDict_SetItemString(m, w, j6+79663, p)
	a = m.M
	if !(e2 <= j7) {
		E = p
		F = bH
		G = e2
		H = 0
		u = K
		I = s
		J = w
		goto d
	}
bb:
	e3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e3 {
		goto af
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e4
	if e4 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
af:
	j8 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	j9 = m.G23
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[639])))
	e7 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[640])))
	if j8 != j9 {
		goto bc
	}
	ka = m.Env.PyDict_SetItem(m, w, e7, e6)
	a = m.M
	e8 = ka
bd:
	ci = 0
	if ci <= e8 {
		goto be
	}
	cz = 33
	cA = ci
	cB = K
	cC = s
	cD = w
ag:
	hs = 0
	E = hs
	F = cz
	G = cA
	H = hs
	u = cB
	I = cC
	J = cD
	goto d
bc:
	kb = m.Env.PyObject_SetItem(m, w, e7, e6)
	a = m.M
	e8 = kb
	goto bd
be:
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[636])))
	at = Fn6738(m, K, kd, s, w)
	a = m.M
	if at == 0 {
		cz = bH
		cA = ci
		cB = K
		cC = s
		cD = w
		goto ag
	}
	ke = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	e9 = 0
	fa = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[588])))
	kg = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[636])))
	kh = m.Env.PyDict_SetItem(m, kf, kg, at)
	a = m.M
	if !(e9 <= kh) {
		E = at
		F = bH
		G = e9
		H = 0
		u = K
		I = s
		J = w
		goto d
	}
	fb = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fb {
		goto ah
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fc
	if fc != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ah:
	fd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fd {
		goto ai
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fe
	if fe != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ai:
	ff = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ff {
		goto aj
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fg
	if fg != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aj:
	fh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fh {
		goto ak
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fi
	if fi != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ak:
	bI = 1
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		c = bI
		d = 36
		goto a
	}
	fj = 0
	bJ = 36
	fk = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[641])))
	kj = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[642])))
	kk = m.Env.PyDict_SetItem(m, x, ki, kj)
	a = m.M
	if kk < fj {
		ak = bJ
		al = fj
		am = x
		goto j
	}
	fl = 0
	fm = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[643])))
	km = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[644])))
	kn = m.Env.PyDict_SetItem(m, x, kl, km)
	a = m.M
	if kn < fl {
		ak = bJ
		al = fl
		am = x
		goto j
	}
	cj = 0
	fn = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[645])))
	kp = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[642])))
	kq = m.Env.PyDict_SetItem(m, x, ko, kp)
	a = m.M
	if kq < cj {
		ak = bJ
		al = cj
		am = x
		goto j
	}
	a3 = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[646])))
	ks = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[637])))
	kt = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[588])))
	ku = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[647])))
	ae = Fn6739(m, a3+791952, kr, ks, kt, ku)
	a = m.M
	if ae == 0 {
		ak = bJ
		al = cj
		am = x
		goto j
	}
	kv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = x
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a4 + 1
	if a4 == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a4
	if a4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	fo = 0
	fp = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[588])))
	kx = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[646])))
	ky = m.Env.PyDict_SetItem(m, kw, kx, ae)
	a = m.M
	if fo <= ky {
		goto bf
	}
	k = 36
	l = fo
	n = ae
	goto b
j:
	hr = 0
	bl = ak
	bm = al
	bn = hr
	bo = am
	bp = hr
	goto t
bf:
	fq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fq {
		goto al
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fr
	if fr != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
al:
	L = m.Env.PyDict_New(m)
	a = m.M
	if L == 0 {
		c = bI
		d = 42
		goto a
	}
	fs = 0
	ck = 42
	ft = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[641])))
	kA = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[642])))
	kB = m.Env.PyDict_SetItem(m, L, kz, kA)
	a = m.M
	if kB < fs {
		k = ck
		l = fs
		n = L
		goto b
	}
	cl = 0
	fu = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[645])))
	kD = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[642])))
	kE = m.Env.PyDict_SetItem(m, L, kC, kD)
	a = m.M
	if kE < cl {
		k = ck
		l = cl
		n = L
		goto b
	}
	a5 = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[648])))
	kG = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[637])))
	kH = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[588])))
	kI = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[649])))
	af = Fn6739(m, a5+791968, kF, kG, kH, kI)
	a = m.M
	if af == 0 {
		k = ck
		l = cl
		n = L
		goto b
	}
	kJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = L
	a6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a6 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a6 + 1
	if a6 == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a6
	if a6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
w:
	fv = 0
	fw = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[588])))
	kL = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[648])))
	kM = m.Env.PyDict_SetItem(m, kK, kL, af)
	a = m.M
	if !(fv <= kM) {
		ak = 42
		al = fv
		am = af
		goto j
	}
	fx = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fx {
		goto am
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fy
	if fy != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
am:
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		c = bI
		d = 46
		goto a
	}
	fz = 0
	cm = 46
	fA = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[641])))
	kO = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[642])))
	kP = m.Env.PyDict_SetItem(m, N, kN, kO)
	a = m.M
	if kP < fz {
		ak = cm
		al = fz
		am = N
		goto j
	}
	cn = 0
	fB = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[645])))
	kR = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[642])))
	kS = m.Env.PyDict_SetItem(m, N, kQ, kR)
	a = m.M
	if kS < cn {
		ak = cm
		al = cn
		am = N
		goto j
	}
	a7 = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[650])))
	kU = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[637])))
	kV = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[588])))
	kW = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[651])))
	ag = Fn6739(m, a7+791984, kT, kU, kV, kW)
	a = m.M
	if ag == 0 {
		ak = cm
		al = cn
		am = N
		goto j
	}
	kX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = N
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a8 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a8 + 1
	if a8 == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a8
	if a8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	bK = 0
	fC = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[588])))
	kZ = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[650])))
	k0 = m.Env.PyDict_SetItem(m, kY, kZ, ag)
	a = m.M
	if !(bK <= k0) {
		k = 46
		l = bK
		n = ag
		goto b
	}
	fD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fD {
		goto an
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fE
	if fE != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
an:
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[619])))
	aN = Fn6734(m, k2)
	a = m.M
	if aN == 0 {
		c = bI
		d = 52
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aN
	fF = 52
	q = m.Env.PyTuple_FromArray(m, e+48, int32(1))
	a = m.M
	if q == 0 {
		k = fF
		l = bK
		n = aN
		goto b
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fG {
		goto ao
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fH
	if fH != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ao:
	fI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fI {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = fI + 1
bg:
	f = Fn6735(m, q)
	a = m.M
	if f == 0 {
		co = 0
		E = co
		F = fF
		G = bK
		H = co
		u = q
		I = q
		J = co
		goto d
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fJ {
		goto ap
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fK
	if fK != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ap:
	g = Fn6736(m, f)
	a = m.M
	if g == 0 {
		fL = 0
		bl = 52
		bm = fL
		bn = fL
		bo = q
		bp = f
		goto t
	}
	cp = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[652])))
	k3 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[637])))
	k4 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[653])))
	b = Fn6737(m, g, f, fM, fM, k3, k4)
	a = m.M
	if b == 0 {
		cz = 52
		cA = 0
		cB = g
		cC = q
		cD = f
		goto ag
	}
	if f == q {
		goto bh
	}
	fN = 0
	k5 = m.G1
	k6 = m.Env.PyDict_SetItemString(m, b, k5+79663, q)
	a = m.M
	if k6 < fN {
		Y = fN
		Z = q
		goto g
	}
bh:
	fO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fO {
		goto aq
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fP
	if fP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aq:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		goto ar
	}
	fQ = 0
	fR = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[628])))
	k8 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[654])))
	k9 = m.Env.PyDict_SetItem(m, h, k7, k8)
	a = m.M
	if k9 < fQ {
		Y = fQ
		Z = h
		goto g
	}
	fS = 0
	fT = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[655])))
	lb = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[656])))
	lc = m.Env.PyDict_SetItem(m, h, la, lb)
	a = m.M
	if lc < fS {
		Y = fS
		Z = h
		goto g
	}
	fU = 0
	fV = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[629])))
	le = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[657])))
	lf = m.Env.PyDict_SetItem(m, h, ld, le)
	a = m.M
	if lf < fU {
		Y = fU
		Z = h
		goto g
	}
	fW = 0
	fX = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[630])))
	lh = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[658])))
	li = m.Env.PyDict_SetItem(m, h, lg, lh)
	a = m.M
	if li < fW {
		Y = fW
		Z = h
		goto g
	}
	fY = 0
	fZ = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[633])))
	lk = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[659])))
	ll = m.Env.PyDict_SetItem(m, h, lj, lk)
	a = m.M
	if ll < fY {
		Y = fY
		Z = h
		goto g
	}
	f0 = 0
	f1 = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[660])))
	ln = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[661])))
	lo = m.Env.PyDict_SetItem(m, h, lm, ln)
	a = m.M
	if lo < f0 {
		Y = f0
		Z = h
		goto g
	}
	lp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lq = m.G23
	lr = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[662])))
	if lp != lq {
		goto bi
	}
	ls = m.Env.PyDict_SetItem(m, b, f2, h)
	a = m.M
	f3 = ls
bj:
	f4 = 0
	if f3 < f4 {
		Y = f4
		Z = h
		goto g
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f5 {
		goto as
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f6
	if f6 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
as:
	lu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lv = m.G23
	lw = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[628])))
	if lu != lv {
		goto bk
	}
	lx = m.G5
	ly = m.Env.PyDict_SetItem(m, b, f7, lx)
	a = m.M
	f8 = ly
bl:
	f9 = 0
	if f9 <= f8 {
		goto bm
	}
	y = b
	z = 69
	A = f9
	B = 0
	C = g
	D = f
	goto c
g:
	E = b
	F = 52
	G = Y
	H = 0
	u = g
	I = Z
	J = f
	goto d
ar:
	hq = 0
	y = b
	z = 52
	A = hq
	B = hq
	C = g
	D = f
	goto c
bi:
	lt = m.Env.PyObject_SetItem(m, b, f2, h)
	a = m.M
	f3 = lt
	goto bj
bk:
	lz = m.G5
	lA = m.Env.PyObject_SetItem(m, b, f7, lz)
	a = m.M
	f8 = lA
	goto bl
bm:
	lB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lC = m.G23
	lD = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[655])))
	if lB != lC {
		goto bn
	}
	lE = m.G5
	lF = m.Env.PyDict_SetItem(m, b, ga, lE)
	a = m.M
	gb = lF
bo:
	gc = 0
	if gc <= gb {
		goto bp
	}
	y = b
	z = 83
	A = gc
	B = 0
	C = g
	D = f
	goto c
bn:
	lG = m.G5
	lH = m.Env.PyObject_SetItem(m, b, ga, lG)
	a = m.M
	gb = lH
	goto bo
bp:
	lI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lJ = m.G23
	lK = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[629])))
	if lI != lJ {
		goto bq
	}
	lL = m.G5
	lM = m.Env.PyDict_SetItem(m, b, gd, lL)
	a = m.M
	ge = lM
br:
	gf = 0
	if gf <= ge {
		goto bs
	}
	y = b
	z = 97
	A = gf
	B = 0
	C = g
	D = f
	goto c
bq:
	lN = m.G5
	lO = m.Env.PyObject_SetItem(m, b, gd, lN)
	a = m.M
	ge = lO
	goto br
bs:
	lP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lQ = m.G23
	lR = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[630])))
	if lP != lQ {
		goto bt
	}
	lS = m.G5
	lT = m.Env.PyDict_SetItem(m, b, gg, lS)
	a = m.M
	gh = lT
bu:
	gi = 0
	if gi <= gh {
		goto bv
	}
	y = b
	z = 110
	A = gi
	B = 0
	C = g
	D = f
	goto c
bt:
	lU = m.G5
	lV = m.Env.PyObject_SetItem(m, b, gg, lU)
	a = m.M
	gh = lV
	goto bu
bv:
	lW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lX = m.G23
	lY = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[633])))
	if lW != lX {
		goto bw
	}
	lZ = m.G5
	l1 = m.Env.PyDict_SetItem(m, b, gj, lZ)
	a = m.M
	gk = l1
bx:
	gl = 0
	if gl <= gk {
		goto by
	}
	y = b
	z = 123
	A = gl
	B = 0
	C = g
	D = f
	goto c
bw:
	l2 = m.G5
	l3 = m.Env.PyObject_SetItem(m, b, gj, l2)
	a = m.M
	gk = l3
	goto bx
by:
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l5 = m.G23
	l6 = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[660])))
	if l4 != l5 {
		goto bz
	}
	l7 = m.G5
	l8 = m.Env.PyDict_SetItem(m, b, gm, l7)
	a = m.M
	gn = l8
bA:
	cq = 0
	if cq <= gn {
		goto bB
	}
	y = b
	z = 135
	A = cq
	B = 0
	C = g
	D = f
	goto c
bz:
	l9 = m.G5
	ma = m.Env.PyObject_SetItem(m, b, gm, l9)
	a = m.M
	gn = ma
	goto bA
bB:
	ah = 148
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[621])))
	aO = Fn6734(m, mc)
	a = m.M
	if aO == 0 {
		y = b
		z = ah
		A = cq
		B = 0
		C = g
		D = f
		goto c
	}
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = cr
	gp = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[663])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = md
	au = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[664])))
	if au == 0 {
		y = b
		z = ah
		A = aO
		B = cr
		C = g
		D = f
		goto c
	}
	gq = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gq {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = gq + 1
bC:
	ai = m.Env.PyObject_Vectorcall(m, aO, e+52, int32(-2147483648), au)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gr {
		goto at
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gs
	if gs != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
at:
	gt = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gt {
		goto au
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gu
	if gu != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
au:
	if ai == 0 {
		y = b
		z = ah
		A = 0
		B = cr
		C = g
		D = f
		goto c
	}
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		y = b
		z = ah
		A = 0
		B = ai
		C = g
		D = f
		goto c
	}
	cs = 0
	gv = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[645])))
	mf = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[665])))
	mg = m.Env.PyDict_SetItem(m, W, me, mf)
	a = m.M
	if !(cs <= mg) {
		E = b
		F = ah
		G = W
		H = ai
		u = g
		I = cs
		J = f
		goto d
	}
	a9 = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[666])))
	mi = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[637])))
	mj = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[588])))
	mk = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[667])))
	av = Fn6739(m, a9+792000, mh, mi, mj, mk)
	a = m.M
	if av == 0 {
		E = b
		F = ah
		G = W
		H = ai
		u = g
		I = cs
		J = f
		goto d
	}
	ml = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+76)) = W
	ba = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ba {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ba + 1
	if ba == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ba
	if ba != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = av
	aw = Fn6740(m, ai, e+52, -2147483647)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gw {
		goto av
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gx
	if gx != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
av:
	gy = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gy {
		goto aw
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gz
	if gz != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aw:
	if aw == 0 {
		gA = 0
		y = b
		z = ah
		A = gA
		B = gA
		C = g
		D = f
		goto c
	}
	mm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mn = m.G23
	mo = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[668])))
	if mm != mn {
		goto bD
	}
	mp = m.Env.PyDict_SetItem(m, b, gB, aw)
	a = m.M
	gC = mp
bE:
	gD = 0
	if gD <= gC {
		goto bF
	}
	E = b
	F = ah
	G = gD
	H = 0
	u = g
	I = aw
	J = f
	goto d
bD:
	mq = m.Env.PyObject_SetItem(m, b, gB, aw)
	a = m.M
	gC = mq
	goto bE
bF:
	gE = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gE {
		goto ax
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gF
	if gF != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ax:
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[652])))
	ax = Fn6738(m, g, ms, f, b)
	a = m.M
	if ax == 0 {
		goto ar
	}
	mt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	gG = 0
	gH = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[588])))
	mv = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[652])))
	mw = m.Env.PyDict_SetItem(m, mu, mv, ax)
	a = m.M
	if mw < gG {
		Y = gG
		Z = ax
		goto g
	}
	gI = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gI {
		goto ay
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gJ
	if gJ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ay:
	gK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < gK {
		goto az
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = gL
	if gL != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
az:
	gM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gM {
		goto aA
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gN
	if gN != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aA:
	gO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gO {
		goto aB
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gP
	if gP != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aB:
	bL = 1
	O = m.Env.PyDict_New(m)
	a = m.M
	if O == 0 {
		c = bL
		d = 159
		goto a
	}
	gQ = 0
	ct = 159
	gR = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[669])))
	my = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[644])))
	mz = m.Env.PyDict_SetItem(m, O, mx, my)
	a = m.M
	if !(gQ <= mz) {
		aV = ct
		aW = 0
		aX = gQ
		aY = O
		goto p
	}
	cu = 0
	gS = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[645])))
	mB = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[670])))
	mC = m.Env.PyDict_SetItem(m, O, mA, mB)
	a = m.M
	if !(cu <= mC) {
		aV = ct
		aW = 0
		aX = cu
		aY = O
		goto p
	}
	bb = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[671])))
	mE = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[637])))
	mF = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[588])))
	mG = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[672])))
	aj = Fn6739(m, bb+792016, mD, mE, mF, mG)
	a = m.M
	if aj == 0 {
		aV = ct
		aW = 0
		aX = cu
		aY = O
		goto p
	}
	mH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+76)) = O
	bc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bc {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bc + 1
	if bc == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bc
	if bc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
z:
	gT = 0
	gU = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[588])))
	mJ = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[671])))
	mK = m.Env.PyDict_SetItem(m, mI, mJ, aj)
	a = m.M
	if !(gT <= mK) {
		k = 159
		l = gT
		n = aj
		goto b
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gV {
		goto aC
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gW
	if gW != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aC:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		c = bL
		d = 165
		goto a
	}
	gX = 0
	ay = 165
	mL = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[673])))
	mN = m.G5
	mO = m.Env.PyDict_SetItem(m, i, mM, mN)
	a = m.M
	if mO < gX {
		k = ay
		l = gX
		n = i
		goto b
	}
	gY = 0
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[629])))
	mR = m.G5
	mS = m.Env.PyDict_SetItem(m, i, mQ, mR)
	a = m.M
	if mS < gY {
		k = ay
		l = gY
		n = i
		goto b
	}
	gZ = 0
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[630])))
	mV = m.G5
	mW = m.Env.PyDict_SetItem(m, i, mU, mV)
	a = m.M
	if mW < gZ {
		k = ay
		l = gZ
		n = i
		goto b
	}
	g0 = 0
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[633])))
	mZ = m.G5
	m0 = m.Env.PyDict_SetItem(m, i, mY, mZ)
	a = m.M
	if m0 < g0 {
		k = ay
		l = g0
		n = i
		goto b
	}
	cv = 0
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[660])))
	m3 = m.G5
	m4 = m.Env.PyDict_SetItem(m, i, m2, m3)
	a = m.M
	if m4 < cv {
		k = ay
		l = cv
		n = i
		goto b
	}
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		k = ay
		l = cv
		n = i
		goto b
	}
	g1 = 0
	g2 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[673])))
	m6 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[674])))
	m7 = m.Env.PyDict_SetItem(m, t, m5, m6)
	a = m.M
	if m7 < g1 {
		az = g1
		goto l
	}
	g3 = 0
	g4 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[629])))
	m9 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[675])))
	na = m.Env.PyDict_SetItem(m, t, m8, m9)
	a = m.M
	if na < g3 {
		az = g3
		goto l
	}
	g5 = 0
	g6 = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[630])))
	nc = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[676])))
	nd = m.Env.PyDict_SetItem(m, t, nb, nc)
	a = m.M
	if nd < g5 {
		az = g5
		goto l
	}
	g7 = 0
	g8 = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[633])))
	nf = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[677])))
	ng = m.Env.PyDict_SetItem(m, t, ne, nf)
	a = m.M
	if ng < g7 {
		az = g7
		goto l
	}
	g9 = 0
	ha = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[660])))
	ni = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[678])))
	nj = m.Env.PyDict_SetItem(m, t, nh, ni)
	a = m.M
	if nj < g9 {
		az = g9
		goto l
	}
	cw = 0
	hb = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[645])))
	nl = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[679])))
	nm = m.Env.PyDict_SetItem(m, t, nk, nl)
	a = m.M
	if nm < cw {
		az = cw
		goto l
	}
	bd = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[680])))
	no = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[637])))
	np = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[588])))
	nq = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[681])))
	X = Fn6739(m, bd+792032, nn, no, np, nq)
	a = m.M
	if X == 0 {
		az = cw
		goto l
	}
	nr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+68)) = i
	hc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hc {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = hc + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = t
	hd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hd {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = hd + 1
bH:
	he = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < he {
		goto aD
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hf
	if hf != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aD:
	hg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hg {
		goto aE
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hh
	if hh != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aE:
	hi = 0
	hj = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[588])))
	nt = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[680])))
	nu = m.Env.PyDict_SetItem(m, ns, nt, X)
	a = m.M
	if hi <= nu {
		goto bI
	}
	cE = X
	cF = 165
	cG = hi
	goto ae
l:
	hw = ay
	hx = az
	hy = 0
	hz = i
	hA = t
	goto M
bI:
	hk = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hk {
		goto aF
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hl
	if hl != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aF:
	cx = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[588])))
	nw = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[682])))
	nx = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[594])))
	ny = m.Env.PyDict_SetItem(m, nv, nw, nx)
	a = m.M
	if !(0 <= ny) {
		c = bL
		d = 237
		goto a
	}
	cy = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[588])))
	nA = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[683])))
	nB = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[601])))
	nC = m.Env.PyDict_SetItem(m, nz, nA, nB)
	a = m.M
	if !(0 <= nC) {
		c = bL
		d = 241
		goto a
	}
	aP = m.Env.PyDict_New(m)
	a = m.M
	if aP == 0 {
		goto f
	}
	hm = 0
	hn = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[588])))
	nE = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[684])))
	nF = m.Env.PyDict_SetItem(m, nD, nE, aP)
	a = m.M
	if !(hm <= nF) {
		cE = aP
		cF = 1
		cG = hm
		goto ae
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ho {
		goto h
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hp
	if hp != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	goto h
aK:
	nN = m.Env.PyErr_Occurred(m)
	a = m.M
	if nN != 0 {
		goto h
	}
	nO = m.G1
	nP = m.G3
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	m.Env.PyErr_SetString(m, nQ, nO+56228)
	a = m.M
	goto h
aM:
	hZ = 0
	goto aN
}
func Fn11196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, F, at, l, G, v, H, w, I, au, av, x, J, y, K int32
	var n, aw, ax, ay, az, aA, L, z, A, N, aB, O, P, B, e, f int32
	var aC, aD, aE, aF, Q, R, o, C, D, S, aG, T, U, g, aH, aI int32
	var V, W, X, Y, c, Z, aa, aJ, h, aK, aL, aM, aN, aO, p, ab int32
	var ac, i, ad, ae, af, ag, ah, ai, d, q, aj, ak, r, al, am, j int32
	var s, aP, aQ, aR, t, an, ao, u, ap, aq, ar, k int32
	var aS, E int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[685])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[686])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 64383
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 26280
	aw = m.G26
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+98397, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ar = m.G1
	Fn10864(m, ar+64360, 788, ar+1359)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 64383
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 26280
	aP = m.G26
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+98397, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	R = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[687])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[688])))
	if S < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 24 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[688]))) = U
	g = *(*int32)(unsafe.Add(a, uint32(T+985892+U<<2)+4000))
	E = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(g))) = E
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = D
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[689])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[690])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[691])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[692])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[693])))
	p = Fn11068(m, aK, aJ+5981, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		d = p
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		ah = p
		ai = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		k = d
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	L = (2 - l2) & 3
	if L == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	N = L
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	O = z + 1
	P = N + -1
	if P != 0 {
		z = O
		A = A + 4
		N = P
		goto x
	}
	B = O
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn11049(m, l3, G, b+56, b+72, l2, l, az+64383)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn11049(m, l3, G, b+56, b+72, l2, l, au+64383)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	Q = e + 4
	if Q != 2 {
		e = Q
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	d = ah
	goto f
h:
	ad = m.G1
	Fn10864(m, ad+64360, 788, ad+1359)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		d = 0
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	ag = 0
	if af != 0 {
		d = ag
		goto f
	}
	ah = ag
	ai = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	V = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if V != 0 {
		c = V
		goto t
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		i = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	i = Y
	goto h
}
