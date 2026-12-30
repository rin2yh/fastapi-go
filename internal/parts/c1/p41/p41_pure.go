//go:build !arm64 && !amd64

package p41

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p40"
	"unsafe"
)

func Fn633(m *base.Module, l0 int32) int32 {
	a := m.M
	var fU, d, fV, bL, fW, fX, fY, bM, bN, aR, a7, bO, bP, bQ, bR, bS int32
	var bT, a8, fZ, f0, f1, f2, a9, bU, ba, bV, f3, bW, bb, f4, bX, f5 int32
	var bY, bZ, b0, b1, b2, b3, b4, bc, t, as, b5, b6, bd, f6, f7, aa int32
	var aS, S, f8, f9, b7, b8, ga, b9, ca, be, at, gb, gc, bf, aT, bg int32
	var bh, aU, aV, bi, aW, bj, bk, gd, ge, cb, cc, aX, gf, aY, cd, ce int32
	var gg, cf, cg, gh, H, ch, gi, ci, gj, cj, gk, ck, gl, cl, gm, cm int32
	var gn, cn, gp, co, gq, cp, cq, cr, bl, cs, gr, gs, gt, ct, bm, gu int32
	var cu, gv, gw, cv, au, cw, cx, cy, cz, gx, gy, bn, gz, gA, gB, cA int32
	var cB, cC, cD, cE, cF, cG, gC, gD, gE, bo, gF, cH, gG, gH, gI, bp int32
	var gJ, gK, gL, gM, bq, gN, gO, cI, gP, gQ, w, br, gR, cJ, cK, gS int32
	var gT, gU, gV, gW, gX, cL, gY, cM, gZ, T, cN, g0, cO, ab, cP, g1 int32
	var g2, g3, cQ, cR, cS, cT, cU, g4, cV, g5, U, cW, g6, cX, ac, cY int32
	var g7, g8, g9, cZ, c0, c1, c2, c3, ha, bs, hb, V, c4, hc, c5, ad int32
	var c6, hd, he, hf, c7, c8, c9, da, bt, hg, hh, hi, F, db, dc, aZ int32
	var dd, ae, de, hj, hk, hl, df, dg, af, dh, hm, hn, ho, di, dj, dk int32
	var dl, dm, hp, x, hq, W, dn, hr, do, ag, dp, hs, ht, hu, dq, dr int32
	var ds, dt, av, hv, hw, hx, hy, q, aw, du, dv, dw, dx, G, dy, ah int32
	var dz, hz, hA, hB, dA, dB, ai, dC, hC, hD, hE, dD, dE, aj, dF, hF int32
	var hG, hH, dG, dH, ak, dI, hI, hJ, hK, dJ, dK, al, dL, hL, hM, hN int32
	var dM, dN, dO, dP, hO, hP, am, dQ, hQ, hR, an, dR, dS, bu, dT, hS int32
	var hT, hU, dU, dV, hV, hW, ao, hX, hY, hZ, X, dW, dX, dY, h0, h1 int32
	var ap, aq, dZ, d0, d1, d2, y, d3, d4, h2, h3, d5, d6, d7, h4, bv int32
	var a0, d8, N, d9, h5, h6, h7, ea, eb, z, bw, ec, h8, h9, ia, ed int32
	var ib, ic, id, ax, bx, ie, ig, ih, ii, O, ij, ay, ee, ef, ik, il int32
	var im, eg, eh, A, ei, by, ej, in, io, ip, ek, el, iq, ir, is, az int32
	var em, it, iu, iv, iw, P, ix, aA, en, iy, iz, iA, eo, ep, B, bz int32
	var eq, iB, iC, iD, er, iE, iF, iG, aB, bA, iH, iI, iJ, iK, Q, iL int32
	var aC, es, et, iM, iN, iO, eu, ev, u, ew, a1, ex, iP, iQ, iR, ey int32
	var ez, iS, iT, iU, eA, eB, iV, iW, iX, aD, eC, iY, iZ, i0, i1, R int32
	var i2, aE, eD, i3, i4, i5, eE, eF, eG, i6, i7, j, C, bB, eH, i8 int32
	var i9, ja, eI, jb, jc, jd, aF, bC, je, jf, jg, jh, I, ji, aG, jj int32
	var jk, jl, eJ, jm, jn, eK, eL, eM, eN, r, eO, aH, eP, jo, jp, jq int32
	var eQ, eR, jr, js, jt, eS, eT, ju, jv, jw, eU, eV, jx, jy, jz, aI int32
	var jA, eW, jB, jC, jD, J, jE, aJ, jF, jG, jH, eX, jI, jJ, eY, eZ int32
	var e0, e1, jK, jL, Y, jM, e2, jN, jO, jP, e3, e4, e5, e6, e7, jQ int32
	var jR, e, v, a2, e8, jS, jT, jU, e9, jV, jW, jX, fa, jY, jZ, j0 int32
	var aK, bD, j1, j2, j3, j4, K, j5, aL, j6, j7, j8, fb, j9, ka, fc int32
	var fd, fe, ff, s, fg, aM, fh, kb, kc, kd, fi, fj, ke, kf, kg, fk int32
	var fl, kh, ki, kj, fm, fn, kk, kl, km, aN, kn, fo, ko, kp, kq, L int32
	var kr, aO, ks, kt, ku, fp, kv, kw, fq, fr, fs, ft, kx, ky, Z, kz int32
	var fu, kA, kB, kC, fv, fw, fx, fy, ar, fz, kD, kE, kF, fA, fB, D int32
	var E, a3, a4, a5, k, f, l, n, fC, fD, g, h, i, fE, fF, aP int32
	var aQ, o, p, bE, fG, fH, fI, bF, bG, fJ, fK, kG, kH, kI, bH, bI int32
	var fL, fM, fN, fO, b, c, kJ, fP, kK, kL, bJ, fQ, a6, kM, fR, fS int32
	var kN, kO, kP, kQ, kR, kS, fT, bK int32
	var kT int64
	_, _, _, _, _, _, _, _, _, _, _ = f3, ij, ix, iL, i2, ji, jE, jM, j5, kr, kz
	fU = m.G0
	d = fU - 256
	m.G0 = d
	fV = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[0])))
	if bL == 0 {
		goto am
	}
	if bL != l0 {
		goto an
	}
	bK = 0
t:
	m.G0 = d + 256
	return bK
am:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bM {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bM + 1
ao:
	bN = m.G1
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[0]))) = l0
	aR = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[1]))) = aR
	a7 = 0
	if aR != 0 {
		goto ap
	}
	b = a7
	c = 1
a:
	kJ = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[0])))
	if fP == 0 {
		goto aq
	}
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[1])))
	if b^1|base.B2i32(kL == 0) != 0 {
		a6 = fP
		goto ar
	}
	bJ = m.G1
	Fn649(m, bJ+10443, c, bJ+1288)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[0])))
	if fQ == 0 {
		goto h
	}
	a6 = fQ
ar:
	kM = m.G1
	*(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[0]))) = 0
	fR = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fR {
		goto h
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fS
	if fS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
h:
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[0])))
	if kS != 0 {
		goto as
	}
	fT = -1
at:
	bK = fT
	goto t
an:
	fW = m.G1
	fX = m.G6
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	m.Env.PyErr_SetString(m, fY, fW+88003)
	a = m.M
	bK = -1
	goto t
ap:
	bO = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bO {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bO + 1
au:
	bP = m.G1
	bQ = m.Env.PyImport_AddModuleRef(m, bP+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[2]))) = bQ
	if bQ == 0 {
		b = a7
		c = 1
		goto a
	}
	bR = m.G1
	bS = m.Env.PyImport_AddModuleRef(m, bR+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[3]))) = bS
	if bS == 0 {
		b = a7
		c = 1
		goto a
	}
	bT = 0
	a8 = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[0])))
	f0 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[2])))
	f1 = m.Env.PyObject_SetAttrString(m, fZ, a8+76223, f0)
	a = m.M
	if !(bT <= f1) {
		b = bT
		c = 1
		goto a
	}
	f2 = m.G7
	a9 = *(*int32)(unsafe.Add(a, uint32(f2)))
	if a9&-65536 == 51314688 {
		goto av
	}
	bU = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(a9) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(a9)>>(uint(bU)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ba + 10448
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ba + 49329
	bV = d + 48
	f3 = m.Env.PyOS_snprintf(m, bV, int32(200), ba+66380, d+bU)
	a = m.M
	bW = 1
	bb = 0
	f4 = m.Env.PyErr_WarnEx(m, bb, bV, bW)
	a = m.M
	if f4 < bb {
		b = bb
		c = bW
		goto a
	}
av:
	bX = 0
	f5 = m.G1
	bY = m.Env.PyTuple_New(m, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[4]))) = bY
	if bY == 0 {
		b = bX
		c = 1
		goto a
	}
	bZ = 0
	b0 = m.G1
	b1 = m.Env.PyBytes_FromStringAndSize(m, b0+95378, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[5]))) = b1
	if b1 == 0 {
		b = bZ
		c = 1
		goto a
	}
	b2 = 0
	b3 = m.G1
	b4 = m.Env.PyUnicode_FromStringAndSize(m, b3+95378, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[6]))) = b4
	if b4 == 0 {
		b = b2
		c = 1
		goto a
	}
	bc = 0
	t = m.Env.PyBytes_FromStringAndSize(m, bc, int32(1541))
	a = m.M
	if t == bc {
		b = bc
		c = 1
		goto a
	}
	as = t + 16
	b5 = 0
	b6 = b5
	bd = b5
aw:
	f6 = m.G1
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(f6+115152+bd))))
	aa = b6
	aS = f7 | 65280
	S = bd + 1
ax:
	if aS&1 == 0 {
		goto ay
	}
	f8 = m.G1
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(f8+115152+S))))
	*(*uint8)(unsafe.Add(a, uint32(as+aa))) = uint8(f9)
	b7 = 1
	aU = aa + b7
	aV = S + b7
az:
	if 1541 <= uint32(aU) {
		goto aA
	}
	if aS&512 == 0 {
		b6 = aU
		bd = aV
		goto aw
	}
	aa = aU
	aS = int32(uint32(aS) >> 1)
	S = aV
	goto ax
aA:
	if aV != 1036 {
		goto aB
	}
	bi = 0
	aW = bi
	bj = bi
	bk = bi
aC:
	gd = m.G1
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(gd+114768+aW))))
	cb = ge & 63
	cc = 0
	aX = m.Env.PyUnicode_DecodeUTF8(m, as+bj, cb, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aX
	if aX == cc {
		aY = aX
		goto u
	}
	if uint32(bk) < 11 {
		aY = aX
		goto u
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	gf = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aY = gf
u:
	if aY != 0 {
		goto aD
	}
	cd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cd {
		goto v
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ce
	if ce != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	b = 0
	c = 1
	goto a
ay:
	b8 = S + 2
	ga = m.G1
	b9 = ga + 115152 + S
	ca = int32(*(*int8)(unsafe.Add(a, uint32(b9))))
	be = ca & 255
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b9+1))))
	if ca <= -1 {
		goto aE
	}
	bf = b8
	aT = at
	bg = be
w:
	bh = aT + 3
	if bh == 0 {
		goto aF
	}
	base.MemoryCopy(m, as+aa, as+(aa-(bg+aT))+-3, bh)
aF:
	aU = bh + aa
	aV = bf
	goto az
aE:
	if !(base.I32_extend8_s(at) < 0) {
		bf = b8
		aT = at & 31
		bg = at<<2&384 + be
		goto w
	}
	gb = m.G1
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(gb+115152+S+2))))
	bf = S + 3
	aT = gc
	bg = at<<7&16256 + be
	goto w
x:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	b = fN
	c = fO
	goto a
aB:
	kG = m.G1
	kH = m.G6
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	m.Env.PyErr_SetString(m, kI, kG+64509)
	a = m.M
	bH = 1
	bI = 0
	fL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fL {
		b = bI
		c = bH
		goto a
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fM
	if fM != 0 {
		b = bI
		c = bH
		goto a
	}
	fN = bI
	fO = bH
	goto x
aG:
	gh = m.G1
	H = as + cf
	ch = m.Env.PyBytes_FromStringAndSize(m, H, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[7]))) = ch
	if ch == 0 {
		goto g
	}
	gi = m.G1
	ci = m.Env.PyBytes_FromStringAndSize(m, H+2, int32(101))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[8]))) = ci
	if ci == 0 {
		goto g
	}
	gj = m.G1
	cj = m.Env.PyBytes_FromStringAndSize(m, H+103, int32(43))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[9]))) = cj
	if cj == 0 {
		goto g
	}
	gk = m.G1
	ck = m.Env.PyBytes_FromStringAndSize(m, H+146, int32(62))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[10]))) = ck
	if ck == 0 {
		goto g
	}
	gl = m.G1
	cl = m.Env.PyBytes_FromStringAndSize(m, H+208, int32(31))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[11]))) = cl
	if cl == 0 {
		goto g
	}
	gm = m.G1
	cm = m.Env.PyBytes_FromStringAndSize(m, H+239, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[12]))) = cm
	if cm == 0 {
		goto g
	}
	gn = m.G1
	cn = m.Env.PyBytes_FromStringAndSize(m, H+253, int32(24))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[13]))) = cn
	if cn == 0 {
		goto g
	}
	gp = m.G1
	co = m.Env.PyBytes_FromStringAndSize(m, H+277, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[14]))) = co
	if co == 0 {
		goto g
	}
	gq = m.G1
	cp = m.Env.PyBytes_FromStringAndSize(m, H+289, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[15]))) = cp
	if cp == 0 {
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cq {
		goto y
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cr
	if cr != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	bl = 160
aH:
	cs = 1
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr+817908+bl)))
	gt = m.Env.PyObject_Hash(m, gs)
	a = m.M
	if gt == -1 {
		goto aI
	}
	ct = bl + 4
	if ct == 580 {
		goto aJ
	}
	bl = ct
	goto aH
aD:
	gg = m.G1
	*(*int32)(unsafe.Add(a, uint32(gg+817908+aW+160))) = aY
	cf = bj + cb
	cg = bk + 1
	if cg != 96 {
		aW = aW + 4
		bj = cf
		bk = cg
		goto aC
	}
	goto aG
g:
	bF = 1
	bG = 0
	fJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fJ {
		b = bG
		c = bF
		goto a
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fK
	if fK == 0 {
		fN = bG
		fO = bF
		goto x
	}
	b = bG
	c = bF
	goto a
aJ:
	bm = 0
	gu = m.G1
	cu = m.Env.PyLong_FromLong(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[16]))) = cu
	if cu == bm {
		b = bm
		c = cs
		goto a
	}
	gv = m.Env.PyErr_Occurred(m)
	a = m.M
	if gv != 0 {
		goto e
	}
	gw = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = gw
	cv = 1
	au = m.Env.PyTuple_Pack(m, cv, d)
	a = m.M
	if au == 0 {
		goto aK
	}
	cw = m.G1
	cx = Fn634(m, 0, cw+638256, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[17]))) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cy {
		bn = cx
		goto aL
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cz
	if cz != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aM:
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[17])))
	bn = gy
aL:
	if bn != 0 {
		cA = bn
		goto z
	}
aK:
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz == 0 {
		goto aN
	}
	b = cv
	c = 1
	goto a
aI:
	b = 0
	c = cs
	goto a
e:
	fI = 1
	b = fI
	c = fI
	goto a
z:
	cB = m.G1
	cC = 0
	cD = Fn634(m, cA, cB+638344, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[18]))) = cD
	if cD == cC {
		goto aO
	}
	cE = m.G1
	cF = 0
	cG = Fn634(m, cF, cE+638364, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[19]))) = cG
	if cG != 0 {
		goto aP
	}
aO:
	gC = m.Env.PyErr_Occurred(m)
	a = m.M
	if gC != 0 {
		goto e
	}
aP:
	gD = m.Env.PyErr_Occurred(m)
	a = m.M
	if gD != 0 {
		goto e
	}
	gE = m.Env.PyErr_Occurred(m)
	a = m.M
	if gE != 0 {
		goto e
	}
	bo = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[17])))
	cH = Fn634(m, gF, bo+638928, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[20]))) = cH
	if cH != 0 {
		goto aQ
	}
	gG = m.Env.PyErr_Occurred(m)
	a = m.M
	if gG != 0 {
		goto e
	}
aQ:
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[21])))
	if gI == 0 {
		goto aR
	}
	bp = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[0])))
	gK = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[22])))
	gL = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[23])))
	gM = m.Env.PyObject_SetAttr(m, gJ, gK, gL)
	a = m.M
	if gM < 0 {
		goto e
	}
aR:
	bq = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bq == 0 {
		goto e
	}
	gN = m.G1
	gO = m.Env.PyDict_GetItemString(m, bq, gN+10448)
	a = m.M
	if gO != 0 {
		goto aS
	}
	cI = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[0])))
	gQ = m.Env.PyDict_SetItemString(m, bq, cI+10448, gP)
	a = m.M
	if gQ < 0 {
		goto e
	}
aS:
	w = m.G1
	br = m.G9
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[24]))) = br
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[25]))) = br
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[26]))) = br
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[27]))) = w + 818444
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[28]))) = w + 818360
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[29]))) = w + 818332
	gR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gR
	cJ = 1
	cK = m.Env.PyTuple_FromArray(m, d+48, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[31]))) = cK
	if cK != 0 {
		goto aT
	}
	b = cJ
	c = 1
	goto a
aN:
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[17])))
	cA = gB
	goto z
aT:
	gS = Fn635(m)
	a = m.M
	if gS < 0 {
		goto e
	}
	gT = Fn636(m)
	a = m.M
	if gT < 0 {
		goto e
	}
	gU = Fn637(m)
	a = m.M
	if gU < 0 {
		goto e
	}
	gV = Fn638(m)
	a = m.M
	if gV < 0 {
		goto e
	}
	gW = Fn639(m)
	a = m.M
	if gW < 0 {
		goto e
	}
	gX = Fn640(m)
	a = m.M
	if gX < 0 {
		goto e
	}
	cL = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gY
	cM = 1
	gZ = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[33])))
	T = Fn641(m, gZ, d+48, cM)
	a = m.M
	if T == 0 {
		b = cM
		c = 1
		goto a
	}
	cN = 1
	g0 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[32])))
	ab = Fn642(m, T, cO)
	a = m.M
	if ab == 0 {
		D = cN
		E = T
		goto f
	}
	cP = 0
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[1])))
	g3 = m.Env.PyDict_SetItem(m, g2, cO, ab)
	a = m.M
	if g3 < cP {
		k = cN
		f = T
		l = cP
		n = ab
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cQ {
		goto A
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cR
	if cR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
A:
	cS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cS {
		goto B
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cT
	if cT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	cU = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = g4
	cV = 1
	g5 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[35])))
	U = Fn641(m, g5, d+48, cV)
	a = m.M
	if U != 0 {
		goto aU
	}
	b = cV
	c = 2
	goto a
d:
	bE = 1
	fG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fG {
		b = bE
		c = o
		goto a
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fH
	if fH != 0 {
		b = bE
		c = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	b = bE
	c = o
	goto a
i:
	if aQ != 0 {
		o = aP
		p = aQ
		goto d
	}
	b = 1
	c = aP
	goto a
c:
	fE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fE {
		aP = g
		aQ = h
		goto i
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fF
	if fF != 0 {
		aP = g
		aQ = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aP = g
	aQ = h
	goto i
b:
	fC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fC {
		goto C
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fD
	if fD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if n == 0 {
		aP = k
		aQ = l
		goto i
	}
	g = k
	h = l
	i = n
	goto c
j:
	k = a3
	f = a4
	l = a5
	n = 0
	goto b
f:
	a3 = D
	a4 = E
	a5 = 0
	goto j
aU:
	cW = 2
	g6 = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[34])))
	ac = Fn642(m, U, cX)
	a = m.M
	if ac == 0 {
		D = cW
		E = U
		goto f
	}
	cY = 0
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[1])))
	g9 = m.Env.PyDict_SetItem(m, g8, cX, ac)
	a = m.M
	if g9 < cY {
		k = cW
		f = U
		l = cY
		n = ac
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cZ {
		goto D
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c0
	if c0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
D:
	c1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c1 {
		goto E
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c2
	if c2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
E:
	c3 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ha
	bs = 1
	hb = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[37])))
	V = Fn641(m, hb, d+48, bs)
	a = m.M
	if V == 0 {
		b = bs
		c = 3
		goto a
	}
	c4 = 3
	hc = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[36])))
	ad = Fn642(m, V, c5)
	a = m.M
	if ad == 0 {
		D = c4
		E = V
		goto f
	}
	c6 = 0
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[1])))
	hf = m.Env.PyDict_SetItem(m, he, c5, ad)
	a = m.M
	if hf < c6 {
		k = c4
		f = V
		l = c6
		n = ad
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c7 {
		goto F
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c8
	if c8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
F:
	c9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c9 {
		goto G
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = da
	if da != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
G:
	bt = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[40])))
	F = Fn641(m, hi, d+48, 2)
	a = m.M
	if F == 0 {
		b = bs
		c = 4
		goto a
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[39])))
	aZ = 4
	dd = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[38])))
	ae = Fn642(m, F, dd)
	a = m.M
	if ae == 0 {
		D = aZ
		E = F
		goto f
	}
	de = 0
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[1])))
	hl = m.Env.PyDict_SetItem(m, hk, dd, ae)
	a = m.M
	if hl < de {
		k = aZ
		f = F
		l = de
		n = ae
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < df {
		goto H
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dg
	if dg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
H:
	af = Fn642(m, F, dc)
	a = m.M
	if af == 0 {
		D = aZ
		E = F
		goto f
	}
	dh = 0
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[1])))
	ho = m.Env.PyDict_SetItem(m, hn, dc, af)
	a = m.M
	if ho < dh {
		k = aZ
		f = F
		l = dh
		n = af
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < di {
		goto I
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dj
	if dj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
I:
	dk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dk {
		goto J
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dl
	if dl != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
J:
	dm = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hp
	x = 1
	hq = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[42])))
	W = Fn641(m, hq, d+48, x)
	a = m.M
	if W == 0 {
		b = x
		c = 8
		goto a
	}
	dn = 8
	hr = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[41])))
	ag = Fn642(m, W, do)
	a = m.M
	if ag == 0 {
		D = dn
		E = W
		goto f
	}
	dp = 0
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[1])))
	hu = m.Env.PyDict_SetItem(m, ht, do, ag)
	a = m.M
	if hu < dp {
		k = dn
		f = W
		l = dp
		n = ag
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dq {
		goto K
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dr
	if dr != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
K:
	ds = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ds {
		goto L
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dt
	if dt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
L:
	av = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = hx
	kT = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = kT
	hy = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[47])))
	q = Fn641(m, hy, d+48, 5)
	a = m.M
	if q == 0 {
		b = x
		c = 9
		goto a
	}
	aw = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[48])))
	dv = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[46])))
	dw = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[45])))
	dx = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[44])))
	G = 9
	dy = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[43])))
	ah = Fn642(m, q, dy)
	a = m.M
	if ah == 0 {
		D = G
		E = q
		goto f
	}
	dz = 0
	hz = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[1])))
	hB = m.Env.PyDict_SetItem(m, hA, dy, ah)
	a = m.M
	if hB < dz {
		k = G
		f = q
		l = dz
		n = ah
		goto b
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dA {
		goto M
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dB
	if dB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
M:
	ai = Fn642(m, q, dx)
	a = m.M
	if ai == 0 {
		D = G
		E = q
		goto f
	}
	dC = 0
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[1])))
	hE = m.Env.PyDict_SetItem(m, hD, dx, ai)
	a = m.M
	if hE < dC {
		k = G
		f = q
		l = dC
		n = ai
		goto b
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dD {
		goto N
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dE
	if dE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
N:
	aj = Fn642(m, q, dw)
	a = m.M
	if aj == 0 {
		D = G
		E = q
		goto f
	}
	dF = 0
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[1])))
	hH = m.Env.PyDict_SetItem(m, hG, dw, aj)
	a = m.M
	if hH < dF {
		k = G
		f = q
		l = dF
		n = aj
		goto b
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dG {
		goto O
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dH
	if dH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
O:
	ak = Fn642(m, q, dv)
	a = m.M
	if ak == 0 {
		D = G
		E = q
		goto f
	}
	dI = 0
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[1])))
	hK = m.Env.PyDict_SetItem(m, hJ, dv, ak)
	a = m.M
	if hK < dI {
		k = G
		f = q
		l = dI
		n = ak
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dJ {
		goto P
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dK
	if dK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
P:
	al = Fn642(m, q, du)
	a = m.M
	if al == 0 {
		D = G
		E = q
		goto f
	}
	dL = 0
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[1])))
	hN = m.Env.PyDict_SetItem(m, hM, du, al)
	a = m.M
	if hN < dL {
		k = G
		f = q
		l = dL
		n = al
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dM {
		goto Q
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dN
	if dN != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Q:
	dO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dO {
		goto R
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dP
	if dP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[36])))
	am = Fn643(m, hP)
	a = m.M
	if am == 0 {
		b = x
		c = 13
		goto a
	}
	dQ = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[49])))
	hR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[4])))
	an = Fn644(m, am, hQ, hR)
	a = m.M
	if an == 0 {
		a3 = 13
		a4 = am
		a5 = 0
		goto j
	}
	dR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dR {
		goto S
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dS
	if dS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
S:
	bu = 0
	dT = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[1])))
	hT = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[50])))
	hU = m.Env.PyDict_SetItem(m, hS, hT, an)
	a = m.M
	if !(bu <= hU) {
		g = 13
		h = bu
		i = an
		goto c
	}
	dU = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dU {
		goto T
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dV
	if dV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
T:
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[36])))
	ao = Fn643(m, hW)
	a = m.M
	if ao == 0 {
		b = x
		c = 16
		goto a
	}
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[51])))
	hZ = m.G5
	X = Fn644(m, ao, hY, hZ)
	a = m.M
	if X == 0 {
		g = 16
		h = bu
		i = ao
		goto c
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dW {
		goto U
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dX
	if dX != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
U:
	dY = 16
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[50])))
	ap = Fn643(m, h1)
	a = m.M
	if ap == 0 {
		k = dY
		f = X
		l = 0
		n = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = X
	aq = m.Env.PyTuple_FromArray(m, d+48, int32(2))
	a = m.M
	if aq == 0 {
		k = dY
		f = X
		l = 0
		n = ap
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dZ {
		goto V
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d0
	if d0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
V:
	d1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d1 {
		goto W
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = d2
	if d2 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
W:
	y = Fn645(m, aq)
	a = m.M
	if y == 0 {
		o = 15
		p = aq
		goto d
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < d3 {
		goto X
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = d4
	if d4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
X:
	h2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h3 = m.G31
	if h2 != h3 {
		goto aV
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if d5 <= 1073741823 {
		goto aW
	}
	N = y
k:
	d9 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[1])))
	h6 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[52])))
	h7 = m.Env.PyDict_SetItem(m, h5, h6, N)
	a = m.M
	if 0 <= h7 {
		goto aX
	}
	o = 14
	p = N
	goto d
Y:
	if 1073741823 < bv {
		N = a0
		goto k
	}
	d8 = bv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d8
	if d8 != 0 {
		N = a0
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	N = a0
	goto k
aV:
	d7 = m.Env.PySequence_Tuple(m, y)
	a = m.M
	if d7 != 0 {
		goto aY
	}
	g = 14
	h = 0
	i = y
	goto c
aW:
	d6 = d5 + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = d6
	bv = d6
	a0 = y
	goto Y
aY:
	h4 = *(*int32)(unsafe.Add(a, uint32(y)))
	bv = h4
	a0 = d7
	goto Y
aX:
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
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		b = x
		c = 21
		goto a
	}
	bw = 21
	ec = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[30])))
	h9 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[53])))
	ia = m.Env.PyDict_SetItem(m, z, h8, h9)
	a = m.M
	if ia < 0 {
		o = bw
		p = z
		goto d
	}
	ed = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[54])))
	ic = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[55])))
	id = m.Env.PyDict_SetItem(m, z, ib, ic)
	a = m.M
	if id < 0 {
		o = bw
		p = z
		goto d
	}
	ax = m.G1
	bx = 0
	ie = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[56])))
	ig = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[57])))
	ih = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[1])))
	ii = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[58])))
	O = Fn646(m, ax+638128, bx, ie, bx, ig, ih, ii)
	a = m.M
	if O == bx {
		o = bw
		p = z
		goto d
	}
	ij = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+76)) = z
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ay {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ay + 1
	if ay == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ay
	if ay != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	ee = 0
	ef = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[1])))
	il = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[56])))
	im = m.Env.PyDict_SetItem(m, ik, il, O)
	a = m.M
	if !(ee <= im) {
		g = 21
		h = ee
		i = O
		goto c
	}
	eg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eg {
		goto aa
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eh
	if eh != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aa:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		b = x
		c = 32
		goto a
	}
	ei = 0
	by = 32
	ej = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[59])))
	io = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[53])))
	ip = m.Env.PyDict_SetItem(m, A, in, io)
	a = m.M
	if ip < ei {
		g = by
		h = ei
		i = A
		goto c
	}
	ek = 0
	el = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[54])))
	ir = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[53])))
	is = m.Env.PyDict_SetItem(m, A, iq, ir)
	a = m.M
	if is < ek {
		g = by
		h = ek
		i = A
		goto c
	}
	az = m.G1
	em = 0
	it = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[60])))
	iu = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[57])))
	iv = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[1])))
	iw = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[61])))
	P = Fn646(m, az+638144, em, it, em, iu, iv, iw)
	a = m.M
	if P == 0 {
		g = by
		h = 0
		i = A
		goto c
	}
	ix = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+76)) = A
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aA {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aA + 1
	if aA == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aA
	if aA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	en = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[1])))
	iz = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[60])))
	iA = m.Env.PyDict_SetItem(m, iy, iz, P)
	a = m.M
	if !(0 <= iA) {
		o = 32
		p = P
		goto d
	}
	eo = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eo {
		goto ab
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ep
	if ep != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ab:
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		b = x
		c = 39
		goto a
	}
	bz = 39
	eq = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[62])))
	iC = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[63])))
	iD = m.Env.PyDict_SetItem(m, B, iB, iC)
	a = m.M
	if iD < 0 {
		o = bz
		p = B
		goto d
	}
	er = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[54])))
	iF = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[64])))
	iG = m.Env.PyDict_SetItem(m, B, iE, iF)
	a = m.M
	if iG < 0 {
		o = bz
		p = B
		goto d
	}
	aB = m.G1
	bA = 0
	iH = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[65])))
	iI = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[57])))
	iJ = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[1])))
	iK = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[66])))
	Q = Fn646(m, aB+638160, bA, iH, bA, iI, iJ, iK)
	a = m.M
	if Q == bA {
		o = bz
		p = B
		goto d
	}
	iL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+76)) = B
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aC {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aC + 1
	if aC == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aC
	if aC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	es = 0
	et = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[1])))
	iN = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[65])))
	iO = m.Env.PyDict_SetItem(m, iM, iN, Q)
	a = m.M
	if !(es <= iO) {
		g = 39
		h = es
		i = Q
		goto c
	}
	eu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eu {
		goto ac
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ev
	if ev != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ac:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		b = x
		c = 53
		goto a
	}
	ew = 0
	a1 = 53
	ex = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[67])))
	iQ = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[43])))
	iR = m.Env.PyDict_SetItem(m, u, iP, iQ)
	a = m.M
	if iR < ew {
		g = a1
		h = ew
		i = u
		goto c
	}
	ey = 0
	ez = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[30])))
	iT = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[53])))
	iU = m.Env.PyDict_SetItem(m, u, iS, iT)
	a = m.M
	if iU < ey {
		g = a1
		h = ey
		i = u
		goto c
	}
	eA = 0
	eB = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[54])))
	iW = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[43])))
	iX = m.Env.PyDict_SetItem(m, u, iV, iW)
	a = m.M
	if iX < eA {
		g = a1
		h = eA
		i = u
		goto c
	}
	aD = m.G1
	eC = 0
	iY = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[68])))
	iZ = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[57])))
	i0 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[1])))
	i1 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[69])))
	R = Fn646(m, aD+638176, eC, iY, eC, iZ, i0, i1)
	a = m.M
	if R == 0 {
		g = a1
		h = 0
		i = u
		goto c
	}
	i2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+76)) = u
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aE {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aE + 1
	if aE == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	eD = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[1])))
	i4 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[68])))
	i5 = m.Env.PyDict_SetItem(m, i3, i4, R)
	a = m.M
	if !(0 <= i5) {
		o = 53
		p = R
		goto d
	}
	eE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eE {
		goto ad
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eF
	if eF != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ad:
	eG = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[70])))
	i7 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[57])))
	j = Fn647(m, i6, i7)
	a = m.M
	if j == 0 {
		b = x
		c = 61
		goto a
	}
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		o = 62
		p = j
		goto d
	}
	bB = 62
	eH = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[67])))
	i9 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[43])))
	ja = m.Env.PyDict_SetItem(m, C, i8, i9)
	a = m.M
	if ja < 0 {
		g = bB
		h = j
		i = C
		goto c
	}
	eI = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[54])))
	jc = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[55])))
	jd = m.Env.PyDict_SetItem(m, C, jb, jc)
	a = m.M
	if jd < 0 {
		g = bB
		h = j
		i = C
		goto c
	}
	aF = m.G1
	bC = 0
	je = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[71])))
	jf = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[57])))
	jg = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[1])))
	jh = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[72])))
	I = Fn646(m, aF+638192, bC, je, bC, jf, jg, jh)
	a = m.M
	if I == bC {
		g = bB
		h = j
		i = C
		goto c
	}
	ji = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+76)) = C
	aG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aG {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aG + 1
	if aG == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aG
	if aG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	jj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jk = m.G9
	jl = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[73])))
	if jj != jk {
		goto aZ
	}
	jm = m.Env.PyDict_SetItem(m, j, eJ, I)
	a = m.M
	eK = jm
a0:
	eL = 0
	if eL <= eK {
		goto a1
	}
	k = 62
	f = I
	l = j
	n = eL
	goto b
aZ:
	jn = m.Env.PyObject_SetItem(m, j, eJ, I)
	a = m.M
	eK = jn
	goto a0
a1:
	eM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eM {
		goto ae
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eN
	if eN != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ae:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		o = 65
		p = j
		goto d
	}
	eO = 0
	aH = 65
	eP = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[74])))
	jp = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[46])))
	jq = m.Env.PyDict_SetItem(m, r, jo, jp)
	a = m.M
	if jq < eO {
		k = aH
		f = r
		l = j
		n = eO
		goto b
	}
	eQ = 0
	eR = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[75])))
	js = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[45])))
	jt = m.Env.PyDict_SetItem(m, r, jr, js)
	a = m.M
	if jt < eQ {
		k = aH
		f = r
		l = j
		n = eQ
		goto b
	}
	eS = 0
	eT = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[76])))
	jv = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[48])))
	jw = m.Env.PyDict_SetItem(m, r, ju, jv)
	a = m.M
	if jw < eS {
		k = aH
		f = r
		l = j
		n = eS
		goto b
	}
	eU = 0
	eV = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[54])))
	jy = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[55])))
	jz = m.Env.PyDict_SetItem(m, r, jx, jy)
	a = m.M
	if jz < eU {
		k = aH
		f = r
		l = j
		n = eU
		goto b
	}
	aI = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[77])))
	eW = 0
	jB = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[57])))
	jC = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[1])))
	jD = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[78])))
	J = Fn646(m, aI+638208, 8, jA, eW, jB, jC, jD)
	a = m.M
	if J == eW {
		a3 = aH
		a4 = r
		a5 = j
		goto j
	}
	jE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+76)) = r
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aJ {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ + 1
	if aJ == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	jF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jG = m.G9
	jH = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[79])))
	if jF != jG {
		goto a2
	}
	jI = m.Env.PyDict_SetItem(m, j, eX, J)
	a = m.M
	eY = jI
a3:
	if 0 <= eY {
		goto a4
	}
	g = 65
	h = j
	i = J
	goto c
a2:
	jJ = m.Env.PyObject_SetItem(m, j, eX, J)
	a = m.M
	eY = jJ
	goto a3
a4:
	eZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eZ {
		goto af
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e0
	if e0 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
af:
	e1 = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[70])))
	jL = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[4])))
	Y = Fn648(m, jK, jL, j)
	a = m.M
	if Y == 0 {
		o = 61
		p = j
		goto d
	}
	jM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	e2 = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[1])))
	jO = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[70])))
	jP = m.Env.PyDict_SetItem(m, jN, jO, Y)
	a = m.M
	if !(0 <= jP) {
		g = 61
		h = j
		i = Y
		goto c
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e3 {
		goto ag
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e4
	if e4 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ag:
	e5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e5 {
		goto ah
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e6
	if e6 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ah:
	e7 = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[80])))
	jR = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[57])))
	e = Fn647(m, jQ, jR)
	a = m.M
	if e == 0 {
		b = x
		c = 74
		goto a
	}
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		o = 75
		p = e
		goto d
	}
	a2 = 75
	e8 = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[67])))
	jT = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[43])))
	jU = m.Env.PyDict_SetItem(m, v, jS, jT)
	a = m.M
	if jU < 0 {
		g = a2
		h = e
		i = v
		goto c
	}
	e9 = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[30])))
	jW = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[53])))
	jX = m.Env.PyDict_SetItem(m, v, jV, jW)
	a = m.M
	if jX < 0 {
		g = a2
		h = e
		i = v
		goto c
	}
	fa = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[54])))
	jZ = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[55])))
	j0 = m.Env.PyDict_SetItem(m, v, jY, jZ)
	a = m.M
	if j0 < 0 {
		g = a2
		h = e
		i = v
		goto c
	}
	aK = m.G1
	bD = 0
	j1 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[81])))
	j2 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[57])))
	j3 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[1])))
	j4 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[82])))
	K = Fn646(m, aK+638224, bD, j1, bD, j2, j3, j4)
	a = m.M
	if K == bD {
		g = a2
		h = e
		i = v
		goto c
	}
	j5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+76)) = v
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aL + 1
	if aL == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	j6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j7 = m.G9
	j8 = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[73])))
	if j6 != j7 {
		goto a5
	}
	j9 = m.Env.PyDict_SetItem(m, e, fb, K)
	a = m.M
	fc = j9
a6:
	fd = 0
	if fd <= fc {
		goto a7
	}
	k = 75
	f = K
	l = e
	n = fd
	goto b
a5:
	ka = m.Env.PyObject_SetItem(m, e, fb, K)
	a = m.M
	fc = ka
	goto a6
a7:
	fe = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fe {
		goto ai
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ff
	if ff != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ai:
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		o = 78
		p = e
		goto d
	}
	fg = 0
	aM = 78
	fh = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[74])))
	kc = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[46])))
	kd = m.Env.PyDict_SetItem(m, s, kb, kc)
	a = m.M
	if kd < fg {
		k = aM
		f = s
		l = e
		n = fg
		goto b
	}
	fi = 0
	fj = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[75])))
	kf = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[45])))
	kg = m.Env.PyDict_SetItem(m, s, ke, kf)
	a = m.M
	if kg < fi {
		k = aM
		f = s
		l = e
		n = fi
		goto b
	}
	fk = 0
	fl = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[76])))
	ki = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[48])))
	kj = m.Env.PyDict_SetItem(m, s, kh, ki)
	a = m.M
	if kj < fk {
		k = aM
		f = s
		l = e
		n = fk
		goto b
	}
	fm = 0
	fn = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[54])))
	kl = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[55])))
	km = m.Env.PyDict_SetItem(m, s, kk, kl)
	a = m.M
	if km < fm {
		k = aM
		f = s
		l = e
		n = fm
		goto b
	}
	aN = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[83])))
	fo = 0
	ko = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[57])))
	kp = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[1])))
	kq = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[84])))
	L = Fn646(m, aN+638240, 8, kn, fo, ko, kp, kq)
	a = m.M
	if L == fo {
		a3 = aM
		a4 = s
		a5 = e
		goto j
	}
	kr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+76)) = s
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aO + 1
	if aO == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	ks = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kt = m.G9
	ku = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[79])))
	if ks != kt {
		goto a8
	}
	kv = m.Env.PyDict_SetItem(m, e, fp, L)
	a = m.M
	fq = kv
a9:
	if 0 <= fq {
		goto ba
	}
	g = 78
	h = e
	i = L
	goto c
a8:
	kw = m.Env.PyObject_SetItem(m, e, fp, L)
	a = m.M
	fq = kw
	goto a9
ba:
	fr = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fr {
		goto aj
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fs
	if fs != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aj:
	ft = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[80])))
	ky = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[4])))
	Z = Fn648(m, kx, ky, e)
	a = m.M
	if Z == 0 {
		o = 74
		p = e
		goto d
	}
	kz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	fu = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[1])))
	kB = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[80])))
	kC = m.Env.PyDict_SetItem(m, kA, kB, Z)
	a = m.M
	if !(0 <= kC) {
		g = 74
		h = e
		i = Z
		goto c
	}
	fv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fv {
		goto ak
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fw
	if fw != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ak:
	fx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fx {
		goto al
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fy
	if fy != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
al:
	ar = m.Env.PyDict_New(m)
	a = m.M
	if ar == 0 {
		goto e
	}
	fz = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[1])))
	kE = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[85])))
	kF = m.Env.PyDict_SetItem(m, kD, kE, ar)
	a = m.M
	if !(0 <= kF) {
		o = 1
		p = ar
		goto d
	}
	fA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fA {
		goto h
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fB
	if fB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto h
aq:
	kN = m.Env.PyErr_Occurred(m)
	a = m.M
	if kN != 0 {
		goto h
	}
	kO = m.G1
	kP = m.G3
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	m.Env.PyErr_SetString(m, kQ, kO+10443)
	a = m.M
	goto h
as:
	fT = 0
	goto at
}
func Fn2138(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bT, gK, b, d, gL, gM, bU, gN, gO, gP, gQ, gR, gS, bV, a3, gT int32
	var bW, gU, gV, k, bX, gW, gX, gY, gZ, bY, bZ, b0, b1, b2, b3, g0 int32
	var g1, a4, g2, b4, a5, g3, b5, g4, g5, f, aJ, g6, g7, g8, g9, ha int32
	var hb, b6, a6, hc, b7, q, hd, b8, he, b9, ca, cb, hf, hg, cc, hh int32
	var hi, hj, hk, cd, e, ce, cf, cg, ch, ci, cj, hl, a7, hm, aa, ck int32
	var cl, hn, ho, hp, cm, l, cn, hq, a8, hr, ab, co, cp, hs, ht, hu int32
	var cq, r, hv, hw, cr, cs, ct, cu, cv, cw, cx, hx, a9, hy, ac, cy int32
	var cz, cA, cB, cC, cD, cE, ba, cF, hz, cG, hA, hB, hC, cH, n, hD int32
	var cI, bb, hE, cJ, hF, hG, J, hH, hI, bc, bd, cK, cL, cM, cN, ad int32
	var cO, cP, K, cQ, o, cR, cS, cT, cU, cV, cW, hJ, hK, hL, hM, cX int32
	var cY, cZ, c0, c1, hN, hO, s, c2, ae, hP, hQ, hR, hS, af, hT, hU int32
	var be, bf, c3, c4, c5, c6, c7, ag, c8, bg, z, c9, da, db, dc, dd int32
	var hV, hW, bh, bi, de, df, dg, dh, ah, di, bj, dj, dk, dl, dm, dn int32
	var hX, hY, t, do, ai, hZ, h0, h1, h2, aj, h3, h4, bk, bl, dp, dq int32
	var dr, ds, dt, du, bm, ak, A, dv, dw, dx, dy, dz, h5, h6, bn, bo int32
	var dA, dB, dC, dD, al, dE, bp, dF, dG, dH, dI, dJ, aK, dK, h7, bq int32
	var h8, am, dL, dM, h9, ia, ib, dN, E, ic, dO, dP, dQ, aL, id, ie int32
	var dR, ig, dS, ih, ii, g, dT, an, dU, ij, ik, dV, dW, dX, dY, dZ int32
	var d0, d1, d2, il, br, im, ao, d3, d4, in, io, ip, d5, u, d6, d7 int32
	var iq, bs, ir, ap, d8, d9, is, it, iu, ea, eb, iv, bt, iw, aq, ec int32
	var ed, ix, iy, iz, ee, v, iA, iB, bu, bv, ef, eg, eh, ei, L, ar int32
	var ej, ek, iC, el, em, en, eo, ep, eq, w, iD, iE, bw, bx, er, es int32
	var et, eu, N, as, ev, ew, by, at, ex, ey, ez, eA, iF, iG, eB, eC int32
	var eD, eE, eF, h, eG, iH, bz, iI, au, eH, eI, iJ, iK, iL, eJ, B int32
	var iM, eK, bA, iN, eL, iO, iP, x, eM, eN, eO, iQ, iR, eP, iS, iT int32
	var iU, O, eQ, eR, iV, iW, bB, bC, eS, eT, eU, eV, eW, P, eX, av int32
	var eY, bD, eZ, e0, e1, e2, e3, e4, e5, e6, Q, e7, iX, e8, iY, iZ int32
	var bE, e9, fa, i0, R, fb, fc, i1, i2, C, i3, i4, bF, bG, fd, fe int32
	var ff, fg, fh, aw, bH, fi, fj, ax, fk, fl, i5, i6, fm, fn, fo, bI int32
	var fp, fq, i7, i8, i9, ja, ay, fr, jb, fs, bJ, jc, ft, jd, je, S int32
	var jf, jg, jh, aM, fu, fv, fw, fx, fy, ji, bK, jj, az, fz, fA, jk int32
	var jl, jm, fB, y, jn, jo, bL, bM, fC, fD, fE, fF, T, aA, fG, fH int32
	var jp, jq, fI, fJ, fK, fL, fM, fN, fO, jr, fP, bN, js, fQ, jt, ju int32
	var U, fR, fS, jv, fT, jw, bO, jx, aB, fU, fV, jy, jz, jA, fW, p int32
	var jB, fX, bP, jC, fY, jD, jE, V, jF, jG, bQ, bR, fZ, f0, f1, f2 int32
	var W, f3, f4, aC, jH, f5, f6, f7, f8, f9, ga, gb, gc, bS, gd, ge int32
	var X, gf, jI, jJ, jK, aD, gg, gh, gi, gj, gk, gl, aN, gm, gn, aO int32
	var aP, gp, gq, gr, gs, gt, gu, gv, gw, gx, F, G, H, I, aE, aQ int32
	var aR, aS, aT, gy, gz, aU, aV, aW, aX, aY, gA, gB, aF, aG, aH, aI int32
	var aZ, a0, a1, a2, gC, gD, Y, D, Z, gE, gF, i, j, gG, gH, c int32
	var jL, gI, jM, gJ int32
	bT = 0
	gK = m.G0
	b = gK - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bT
	gL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch gL {
	case 0:
		goto a0
	case 1:
		goto a1
	default:
		gJ = bT
	}
a2:
	m.G0 = b + 16
	return gJ
v:
	jM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gJ = jM
	goto a2
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1817(m, l0)
	a = m.M
	goto v
a:
	jL = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if jL == 0 {
		goto f
	}
	Fn2095(m, 0)
	a = m.M
	gI = m.G1
	Fn1806(m, gI+32808, c, gI+2056)
	a = m.M
	goto f
b:
	gG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gG {
		c = i
		goto a
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gH
	if gH != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = i
	goto a
d:
	if D == 0 {
		goto k
	}
	gE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gE {
		goto k
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gF
	if gF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	if Z == 0 {
		c = Y
		goto a
	}
	i = Y
	j = Z
	goto b
w:
	gC = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gC {
		Y = a0
		D = a1
		Z = a2
		goto d
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gD
	if gD != 0 {
		Y = a0
		D = a1
		Z = a2
		goto d
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	Y = a0
	D = a1
	Z = a2
	goto d
g:
	if aF == 0 {
		Y = aG
		D = aH
		Z = aI
		goto d
	}
	aZ = aF
	a0 = aG
	a1 = aH
	a2 = aI
	goto w
x:
	gA = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gA {
		aF = aU
		aG = aV
		aH = aX
		aI = aY
		goto g
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gB
	if gB != 0 {
		aF = aU
		aG = aV
		aH = aX
		aI = aY
		goto g
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	aF = aU
	aG = aV
	aH = aX
	aI = aY
	goto g
l:
	gy = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gy {
		goto y
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gz
	if gz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
y:
	if aR == 0 {
		Y = aQ
		D = aS
		Z = aT
		goto d
	}
	aU = 0
	aV = aQ
	aW = aR
	aX = aS
	aY = aT
	goto x
c:
	aE = F
	aQ = G
	aR = H
	aS = I
	aT = 0
	goto l
z:
	g2 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[87])))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	g3 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(g3)+72))
	if b5 == 0 {
		goto a3
	}
	g4 = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, a5, b4)
	a = m.M
	f = g4
a4:
	if f != 0 {
		goto a5
	}
	c = 701
	goto a
A:
	b2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b2 {
		goto B
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b3
	if b3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	if b1 != 0 {
		goto z
	}
	g0 = m.G51
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	a4 = 0
	Fn1840(m, g1, a4, a4, a4)
	a = m.M
	c = bX
	goto a
a1:
	if l2 != 0 {
		goto a6
	}
	c = 730
	goto a
a0:
	gM = m.G5
	if l2 == gM {
		goto a7
	}
	bU = 693
	if l2 == 0 {
		c = bU
		goto a
	}
	gN = m.G1
	gO = m.G10
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	m.Env.PyErr_SetString(m, gP, gN+56311)
	a = m.M
	c = bU
	goto a
a7:
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[86])))
	if gR == 0 {
		goto z
	}
	gS = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[87])))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	gT = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(gT)+72))
	if bW == 0 {
		goto a8
	}
	gU = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, a3, bV)
	a = m.M
	k = gU
a9:
	bX = 700
	if k == 0 {
		c = bX
		goto a
	}
	gW = m.G12
	if k == gW {
		goto C
	}
	gX = m.G11
	if k == gX {
		goto C
	}
	gY = m.G5
	if k != gY {
		goto ba
	}
C:
	gZ = m.G12
	b1 = base.B2i32(k == gZ)
	goto A
a8:
	gV = m.Env.PyObject_GetAttr(m, a3, bV)
	a = m.M
	k = gV
	goto a9
ba:
	bY = 0
	bZ = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if bY <= bZ {
		b1 = bZ
		goto A
	}
	F = k
	G = 700
	H = bY
	I = 0
	goto c
a6:
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < b0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b0 + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	goto f
a3:
	g5 = m.Env.PyObject_GetAttr(m, a5, b4)
	a = m.M
	f = g5
	goto a4
a5:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+44))
	g6 = m.G5
	if aJ != g6 {
		goto bc
	}
	g7 = m.G1
	g8 = m.G10
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	m.Env.PyErr_SetString(m, g9, g7+55662)
	a = m.M
bd:
	gv = f
	gw = 701
be:
	gx = 0
	F = gv
	G = gw
	H = gx
	I = gx
	goto c
D:
	hd = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[88])))
	he = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(he)+64))
	if b9 == 0 {
		goto bf
	}
	ca = 701
	cb = 0
	hf = m.G1
	hg = m.Env.Py_EnterRecursiveCall(m, hf+12646)
	a = m.M
	if hg != 0 {
		goto E
	}
	cc = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, f, b8, q)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cc != 0 {
		e = cc
		goto F
	}
	hh = m.Env.PyErr_Occurred(m)
	a = m.M
	if hh != 0 {
		goto E
	}
	hi = m.G1
	hj = m.G14
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	m.Env.PyErr_SetString(m, hk, hi+45831)
	a = m.M
	F = f
	G = ca
	H = q
	I = cb
	goto c
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = a6
	hc = m.G9
	b7 = Fn1802(m, hc, b+4, -2147483647, a6)
	a = m.M
	if b7 != 0 {
		q = b7
		goto D
	}
	F = f
	G = 701
	H = a6
	I = 0
	goto c
bc:
	ha = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	hb = m.G9
	if ha != hb {
		goto bg
	}
	b6 = m.Env.PyDict_Copy(m, aJ)
	a = m.M
	if b6 != 0 {
		q = b6
		goto D
	}
	goto bd
E:
	F = f
	G = ca
	H = q
	I = cb
	goto c
F:
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ce {
		goto G
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	if cf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	cg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cg {
		goto H
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ch
	if ch != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ci {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ci + 1
bh:
	cj = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[89])))
	a7 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[90])))
	hm = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, hl, a7, hm)
	a = m.M
	if aa == 0 {
		goto bi
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ck {
		l = aa
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ck + 1
	l = aa
I:
	cn = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[89])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[91])))
	hr = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, hq, a8, hr)
	a = m.M
	if ab == 0 {
		goto bj
	}
	co = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < co {
		r = ab
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = co + 1
	r = ab
J:
	hv = m.Env.PyObject_IsInstance(m, e, l)
	a = m.M
	if hv != 0 {
		goto bk
	}
	hw = m.Env.PyObject_IsInstance(m, e, r)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cr {
		goto K
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cs
	if cs != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	ct = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ct {
		goto L
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cu
	if cu != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto M
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	if hw != 0 {
		goto h
	}
	cx = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[89])))
	a9 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[92])))
	hy = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, hx, a9, hy)
	a = m.M
	if ac == 0 {
		goto bl
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cy {
		n = ac
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cy + 1
	n = ac
N:
	hD = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[87])))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	hE = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(hE)+72))
	if cJ == 0 {
		goto bm
	}
	hF = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, bb, cI)
	a = m.M
	J = hF
bn:
	if J != 0 {
		goto bo
	}
	gv = n
	gw = 705
	goto be
bf:
	cd = m.Env.PyObject_Call(m, f, b8, q)
	a = m.M
	if cd != 0 {
		e = cd
		goto F
	}
	F = f
	G = 701
	H = q
	I = 0
	goto c
O:
	gu = 0
	aZ = gs
	a0 = gt
	a1 = gu
	a2 = gu
	goto w
P:
	gs = e
	gt = 703
	goto O
bi:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto bp
	}
	hn = m.G15
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = m.Env.PyErr_GivenExceptionMatches(m, cl, ho)
	a = m.M
	if hp == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	cm = Fn1813(m, a7)
	a = m.M
	if cm == 0 {
		goto P
	}
	l = cm
	goto I
Q:
	gr = 0
	aU = e
	aV = 703
	aW = l
	aX = gr
	aY = gr
	goto x
bj:
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto bq
	}
	hs = m.G15
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_GivenExceptionMatches(m, cp, ht)
	a = m.M
	if hu == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	cq = Fn1813(m, a8)
	a = m.M
	if cq == 0 {
		goto Q
	}
	r = cq
	goto J
R:
	gp = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gp {
		c = aP
		goto a
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gq
	if gq != 0 {
		c = aP
		goto a
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	c = aP
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aK
	dK = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[89])))
	bq = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[90])))
	h8 = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, h7, bq, h8)
	a = m.M
	if am == 0 {
		goto br
	}
	dL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dL {
		E = am
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dL + 1
	E = am
S:
	ic = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dO = m.Env.PyObject_IsInstance(m, ic, E)
	a = m.M
	if dO != -1 {
		goto bs
	}
	gs = E
	gt = 710
	goto O
bl:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto T
	}
	hA = m.G15
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_GivenExceptionMatches(m, cG, hB)
	a = m.M
	if hC != 0 {
		goto bt
	}
	c = 705
	goto a
h:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cF {
		aK = ba
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cF + 1
	hz = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aK = hz
	goto i
bk:
	cz = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cz {
		goto U
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cA
	if cA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	cB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cB {
		goto V
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cC
	if cC != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cD {
		goto h
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cE
	if cE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto h
T:
	cH = Fn1813(m, a9)
	a = m.M
	if cH != 0 {
		n = cH
		goto N
	}
	c = 705
	goto a
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
bm:
	hG = m.Env.PyObject_GetAttr(m, bb, cI)
	a = m.M
	J = hG
	goto bn
bo:
	hH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hI = m.G21
	if hH == hI {
		goto bu
	}
	ad = n
	cO = b + 4
	cP = -2147483647
	K = 0
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	cQ = 0
	o = Fn1802(m, ad, cO, cP, cQ)
	a = m.M
	if K == cQ {
		goto m
	}
	cR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cR {
		goto m
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cS
	if cS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	cT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cT {
		goto W
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cU
	if cU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
W:
	cV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cV {
		goto X
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cW
	if cW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
X:
	if o != 0 {
		goto bw
	}
	c = 705
	goto a
bu:
	bc = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cK {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cK + 1
bx:
	cL = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cL {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cL + 1
by:
	cM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cM {
		goto Y
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cN
	if cN != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	ad = bc
	cO = b
	cP = 2
	K = bd
	goto bv
bw:
	hJ = m.G12
	if o == hJ {
		goto Z
	}
	hK = m.G11
	if o == hK {
		goto Z
	}
	hL = m.G5
	if o != hL {
		goto bz
	}
Z:
	hM = m.G12
	cZ = base.B2i32(o == hM)
bA:
	c0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c0 {
		goto aa
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c1
	if c1 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	if cZ == 0 {
		goto bB
	}
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[93])))
	s = Fn1801(m, hO)
	a = m.M
	if s != 0 {
		goto bC
	}
	c = 706
	goto a
bz:
	cX = 0
	cY = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if cX <= cY {
		cZ = cY
		goto bA
	}
	aF = o
	aG = 705
	aH = 0
	aI = cX
	goto g
bB:
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[94])))
	t = Fn1801(m, hY)
	a = m.M
	if t != 0 {
		goto bD
	}
	c = 708
	goto a
bC:
	c2 = 0
	ae = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[95])))
	hQ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[96])))
	hR = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[89])))
	hS = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[97])))
	af = Fn1800(m, ae+665876, c2, hP, d, hQ, hR, hS)
	a = m.M
	if af == 0 {
		aO = s
		aP = 706
		goto R
	}
	hT = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hU = m.G21
	if hT == hU {
		goto bE
	}
	c7 = b + 4
	ag = s
	c8 = -2147483647
	bg = c2
bF:
	*(*int32)(unsafe.Add(a, uint32(b))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	z = Fn1802(m, ag, c7, c8, 0)
	a = m.M
	Fn1763(m, bg)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c9 {
		goto ab
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = da
	if da != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ab:
	db = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < db {
		goto ac
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dc
	if dc != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ac:
	dd = 706
	if z == 0 {
		c = dd
		goto a
	}
	hV = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hW = m.G21
	if hV == hW {
		goto bG
	}
	ah = z
	di = b + 4
	bj = 0
	dj = -2147483648
bH:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(b))) = bj
	dl = Fn1802(m, ah, di, dj, dk)
	a = m.M
	Fn1763(m, bj)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dm {
		goto ad
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dn
	if dn != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ad:
	if dl == 0 {
		c = dd
		goto a
	}
	aK = dl
	goto i
bE:
	be = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < c3 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = c3 + 1
bI:
	c4 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < c4 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = c4 + 1
bJ:
	c5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c5 {
		goto ae
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c6
	if c6 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	c7 = b
	ag = be
	c8 = 2
	bg = bf
	goto bF
bG:
	bh = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(z)+12))
	de = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < de {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = de + 1
bK:
	df = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < df {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = df + 1
bL:
	dg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dg {
		goto af
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dh
	if dh != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
af:
	ah = bh
	di = b
	bj = bi
	dj = 1
	goto bH
bD:
	do = 0
	ai = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[95])))
	h0 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[96])))
	h1 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[89])))
	h2 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[98])))
	aj = Fn1800(m, ai+665892, do, hZ, d, h0, h1, h2)
	a = m.M
	if aj == 0 {
		i = 708
		j = t
		goto b
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	h4 = m.G21
	if h3 == h4 {
		goto bM
	}
	dt = b + 4
	du = -2147483647
	bm = do
	ak = t
bN:
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	A = Fn1802(m, ak, dt, du, 0)
	a = m.M
	Fn1763(m, bm)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dv {
		goto ag
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dw
	if dw != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ag:
	dx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dx {
		goto ah
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dy
	if dy != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ah:
	dz = 708
	if A == 0 {
		c = dz
		goto a
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	h6 = m.G21
	if h5 == h6 {
		goto bO
	}
	al = A
	dE = b + 4
	bp = 0
	dF = -2147483648
bP:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dG
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	dH = Fn1802(m, al, dE, dF, dG)
	a = m.M
	Fn1763(m, bp)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dI {
		goto ai
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dJ
	if dJ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ai:
	if dH == 0 {
		c = dz
		goto a
	}
	aK = dH
	goto i
bM:
	bk = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dp {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dp + 1
bQ:
	dq = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dq {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dq + 1
bR:
	dr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dr {
		goto aj
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ds
	if ds != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aj:
	dt = b
	du = 2
	bm = bl
	ak = bk
	goto bN
bO:
	bn = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dA {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dA + 1
bS:
	dB = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dB {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dB + 1
bT:
	dC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dC {
		goto ak
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dD
	if dD != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ak:
	al = bn
	dE = b
	bp = bo
	dF = 1
	goto bP
br:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto al
	}
	h9 = m.G15
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_GivenExceptionMatches(m, dM, ia)
	a = m.M
	if ib != 0 {
		goto bU
	}
	c = 710
	goto a
al:
	dN = Fn1813(m, bq)
	a = m.M
	if dN != 0 {
		E = dN
		goto S
	}
	c = 710
	goto a
bU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
bs:
	dP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dP {
		goto am
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dQ
	if dQ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
am:
	if dO == 0 {
		goto bV
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	id = m.G5
	if aL == id {
		goto bW
	}
	ie = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[99])))
	ig = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(ig)+72))
	if dS == 0 {
		goto bX
	}
	ih = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, aL, dR)
	a = m.M
	g = ih
bY:
	if g != 0 {
		goto bZ
	}
	c = 713
	goto a
an:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = fO
	jr = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[100])))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	js = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(js)+72))
	if fQ == 0 {
		goto b0
	}
	jt = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, bN, fP)
	a = m.M
	U = jt
b1:
	if U != 0 {
		goto b2
	}
	c = 728
	goto a
e:
	fy = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[89])))
	bK = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[101])))
	jj = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, ji, bK, jj)
	a = m.M
	if az == 0 {
		goto b3
	}
	fz = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fz {
		y = az
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = fz + 1
	y = az
ao:
	jn = *(*int32)(unsafe.Add(a, uint32(y)+4))
	jo = m.G21
	if jn == jo {
		goto b4
	}
	T = 0
	aA = y
	fG = b + 4
	fH = -2147483646
b5:
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	jp = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jq
	fI = 0
	fJ = Fn1802(m, aA, fG, fH, fI)
	a = m.M
	if T == fI {
		goto n
	}
	fK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fK {
		goto n
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fL
	if fL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	fM = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fM {
		goto ap
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fN
	if fN != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ap:
	if fJ != 0 {
		fO = fJ
		goto an
	}
	c = 725
	goto a
o:
	eG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[89])))
	bz = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[102])))
	iI = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, iH, bz, iI)
	a = m.M
	if au == 0 {
		goto b6
	}
	eH = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eH {
		B = au
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = eH + 1
	B = au
aq:
	iM = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[99])))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+28))
	iN = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(iN)+72))
	if eL == 0 {
		goto b7
	}
	iO = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, bA, eK)
	a = m.M
	x = iO
b8:
	eM = 715
	eN = 0
	if x != 0 {
		goto b9
	}
	aE = B
	aQ = eM
	aR = 0
	aS = eN
	aT = h
	goto l
p:
	iD = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iE = m.G21
	if iD == iE {
		goto ca
	}
	N = 0
	as = w
	ev = -2147483648
	ew = b + 4
cb:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	at = Fn1802(m, as, ew, ev, by)
	a = m.M
	if N == by {
		goto q
	}
	ex = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ex {
		goto q
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ey
	if ey != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
q:
	ez = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ez {
		goto ar
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eA
	if eA != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ar:
	if at != 0 {
		goto cc
	}
	i = 724
	j = u
	goto b
bV:
	eb = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[89])))
	bt = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[103])))
	iw = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, iv, bt, iw)
	a = m.M
	if aq == 0 {
		goto cd
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ec {
		v = aq
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = ec + 1
	v = aq
as:
	iA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	iB = m.G21
	if iA == iB {
		goto ce
	}
	L = 0
	ar = v
	ej = b + 4
	ek = -2147483647
cf:
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	iC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iC
	el = 0
	em = Fn1802(m, ar, ej, ek, el)
	a = m.M
	if L == el {
		goto r
	}
	en = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < en {
		goto r
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eo
	if eo != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
r:
	ep = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ep {
		goto at
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eq
	if eq != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
at:
	if em != 0 {
		fO = em
		goto an
	}
	c = 727
	goto a
bW:
	u = *(*int32)(unsafe.Add(a, uint32(d)+40))
	d6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d6 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = d6 + 1
cg:
	d7 = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[89])))
	bs = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[104])))
	ir = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, iq, bs, ir)
	a = m.M
	if ap == 0 {
		goto ch
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d8 {
		w = ap
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = d8 + 1
	w = ap
	goto p
bX:
	ii = m.Env.PyObject_GetAttr(m, aL, dR)
	a = m.M
	g = ii
	goto bY
bZ:
	dT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dT {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dT + 1
ci:
	an = m.Env.PyDict_New(m)
	a = m.M
	if an == 0 {
		F = g
		G = 713
		H = 0
		I = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	dU = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	dV = m.Env.PyObject_VectorcallMethod(m, ik, b, int32(-2147483645), int32(0))
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dW {
		goto au
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dX
	if dX != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
au:
	dY = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dY {
		goto av
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dZ
	if dZ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
av:
	d0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d0 {
		goto aw
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d1
	if d1 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aw:
	if dV == 0 {
		c = 713
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dV
	d2 = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[89])))
	br = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[107])))
	im = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, il, br, im)
	a = m.M
	if ao == 0 {
		goto cj
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d3 {
		h = ao
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = d3 + 1
	h = ao
	goto o
cj:
	d4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d4 == 0 {
		goto ax
	}
	in = m.G15
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = m.Env.PyErr_GivenExceptionMatches(m, d4, io)
	a = m.M
	if ip != 0 {
		goto ck
	}
	c = 715
	goto a
ax:
	d5 = Fn1813(m, br)
	a = m.M
	if d5 != 0 {
		h = d5
		goto o
	}
	c = 715
	goto a
ck:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
ch:
	d9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d9 == 0 {
		goto ay
	}
	is = m.G15
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = m.Env.PyErr_GivenExceptionMatches(m, d9, it)
	a = m.M
	if iu != 0 {
		goto cl
	}
	i = 724
	j = u
	goto b
ay:
	ea = Fn1813(m, bs)
	a = m.M
	if ea != 0 {
		w = ea
		goto p
	}
	i = 724
	j = u
	goto b
cl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
cd:
	ed = m.Env.PyErr_Occurred(m)
	a = m.M
	if ed == 0 {
		goto az
	}
	ix = m.G15
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = m.Env.PyErr_GivenExceptionMatches(m, ed, iy)
	a = m.M
	if iz != 0 {
		goto cm
	}
	c = 727
	goto a
az:
	ee = Fn1813(m, bt)
	a = m.M
	if ee != 0 {
		v = ee
		goto as
	}
	c = 727
	goto a
cm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
ce:
	bu = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ef {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ef + 1
cn:
	eg = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < eg {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = eg + 1
co:
	eh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eh {
		goto aA
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ei
	if ei != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aA:
	L = bv
	ar = bu
	ej = b
	ek = 2
	goto cf
ca:
	bw = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(w)+12))
	er = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < er {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = er + 1
cp:
	es = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < es {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = es + 1
cq:
	et = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < et {
		goto aB
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eu
	if eu != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aB:
	N = bx
	as = bw
	ev = 1
	ew = b
	goto cb
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	eB = m.Env.PyObject_VectorcallMethod(m, iG, b, int32(-2147483646), int32(0))
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eC {
		goto aC
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eD
	if eD != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aC:
	eE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eE {
		goto aD
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eF
	if eF != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aD:
	if eB == 0 {
		c = 724
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = eB
	goto e
b6:
	eI = m.Env.PyErr_Occurred(m)
	a = m.M
	if eI == 0 {
		goto aE
	}
	iJ = m.G15
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = m.Env.PyErr_GivenExceptionMatches(m, eI, iK)
	a = m.M
	if iL != 0 {
		goto cr
	}
	i = 715
	j = h
	goto b
aE:
	eJ = Fn1813(m, bz)
	a = m.M
	if eJ != 0 {
		B = eJ
		goto aq
	}
	i = 715
	j = h
	goto b
cr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
b7:
	iP = m.Env.PyObject_GetAttr(m, bA, eK)
	a = m.M
	x = iP
	goto b8
b9:
	eO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	iQ = m.G9
	iR = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[109])))
	if eO == iQ {
		goto cs
	}
	iS = m.G32
	if eO != iS {
		goto ct
	}
cs:
	iT = Fn2139(m, x, eP)
	a = m.M
	O = iT
cu:
	if O == 0 {
		aE = B
		aQ = eM
		aR = x
		aS = eN
		aT = h
		goto l
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eQ {
		goto aF
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eR
	if eR != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aF:
	iV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iW = m.G21
	if iV == iW {
		goto cv
	}
	eW = b + 4
	P = 0
	eX = -2147483646
	av = h
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	eY = 0
	bD = Fn1802(m, av, eW, eX, eY)
	a = m.M
	if P == eY {
		goto s
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eZ {
		goto s
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e0
	if e0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
s:
	e1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < e1 {
		goto aG
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = e2
	if e2 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aG:
	e3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e3 {
		goto aH
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e4
	if e4 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aH:
	e5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e5 {
		goto aI
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e6
	if e6 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aI:
	if bD != 0 {
		goto cx
	}
	c = 715
	goto a
ct:
	iU = m.Env.PyObject_GetItem(m, x, eP)
	a = m.M
	O = iU
	goto cu
cv:
	bB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < eS {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = eS + 1
cy:
	eT = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < eT {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = eT + 1
cz:
	eU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eU {
		goto aJ
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eV
	if eV != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aJ:
	eW = b
	P = bC
	eX = 3
	av = bB
	goto cw
cx:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bD
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e7 {
		e8 = bD
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = e7 + 1
	iX = *(*int32)(unsafe.Add(a, uint32(d)+32))
	e8 = iX
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e8
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	bE = m.Env.PyObject_VectorcallMethod(m, iZ, b, int32(-2147483646), int32(0))
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e9 {
		goto aK
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fa
	if fa != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aK:
	if bE == 0 {
		c = 716
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bE
	i0 = m.G5
	if bE != i0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+32))
	fb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fb {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = fb + 1
cB:
	fc = 720
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[104])))
	C = Fn1801(m, i2)
	a = m.M
	if C == 0 {
		i = fc
		j = R
		goto b
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	i4 = m.G21
	if i3 == i4 {
		goto cC
	}
	fh = b + 4
	aw = C
	bH = 0
	fi = -2147483648
cD:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fj
	*(*int32)(unsafe.Add(a, uint32(b))) = bH
	ax = Fn1802(m, aw, fh, fi, fj)
	a = m.M
	Fn1763(m, bH)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fk {
		goto aL
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fl
	if fl != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aL:
	if ax == 0 {
		i = fc
		j = R
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	fm = m.Env.PyObject_VectorcallMethod(m, i6, b, int32(-2147483646), int32(0))
	a = m.M
	Fn1763(m, R)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fn {
		goto aM
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fo
	if fo != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aM:
	if fm != 0 {
		goto cE
	}
	c = 720
	goto a
cC:
	bF = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fd {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = fd + 1
cF:
	fe = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < fe {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = fe + 1
cG:
	ff = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ff {
		goto aN
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fg
	if fg != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aN:
	fh = b
	aw = bF
	bH = bG
	fi = 1
	goto cD
cE:
	bI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = fm
	fp = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fp {
		goto aO
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = fq
	if fq != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aO:
	i7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i8 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	i9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ja = m.Env.PyObject_SetItem(m, i7, i8, i9)
	a = m.M
	if !(0 <= ja) {
		c = 721
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+32))
	fr = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fr {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = fr + 1
cH:
	jb = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[111])))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	jc = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(jc)+72))
	if ft == 0 {
		goto cI
	}
	jd = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, bJ, fs)
	a = m.M
	S = jd
cJ:
	if S != 0 {
		goto cK
	}
	aO = ay
	aP = 722
	goto R
cI:
	je = m.Env.PyObject_GetAttr(m, bJ, fs)
	a = m.M
	S = je
	goto cJ
cK:
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	jf = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jf
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	aM = m.Env.PyObject_VectorcallMethod(m, jh, b, int32(-2147483645), int32(0))
	a = m.M
	Fn1763(m, ay)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fu {
		goto aP
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fv
	if fv != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aP:
	if aM == 0 {
		c = 722
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fw {
		goto e
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fx
	if fx != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	goto e
b3:
	fA = m.Env.PyErr_Occurred(m)
	a = m.M
	if fA == 0 {
		goto aQ
	}
	jk = m.G15
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = m.Env.PyErr_GivenExceptionMatches(m, fA, jl)
	a = m.M
	if jm != 0 {
		goto cL
	}
	c = 725
	goto a
aQ:
	fB = Fn1813(m, bK)
	a = m.M
	if fB != 0 {
		y = fB
		goto ao
	}
	c = 725
	goto a
cL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aQ
b4:
	bL = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fC {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = fC + 1
cM:
	fD = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fD {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = fD + 1
cN:
	fE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fE {
		goto aR
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fF
	if fF != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aR:
	T = bM
	aA = bL
	fG = b
	fH = 3
	goto b5
b0:
	ju = m.Env.PyObject_GetAttr(m, bN, fP)
	a = m.M
	U = ju
	goto b1
b2:
	fR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fR {
		goto aS
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fS
	if fS != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aS:
	jv = m.G5
	if U == jv {
		goto j
	}
	fT = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[89])))
	bO = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[113])))
	jx = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, jw, bO, jx)
	a = m.M
	if aB == 0 {
		goto cO
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fU {
		p = aB
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = fU + 1
	p = aB
aT:
	jB = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[100])))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	jC = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(jC)+72))
	if fY == 0 {
		goto cP
	}
	jD = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, bP, fX)
	a = m.M
	V = jD
cQ:
	if V != 0 {
		goto cR
	}
	i = 729
	j = p
	goto b
j:
	X = *(*int32)(unsafe.Add(a, uint32(d)+40))
	gf = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gf {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = gf + 1
cS:
	jI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jI
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	aD = m.Env.PyObject_VectorcallMethod(m, jK, b, int32(-2147483646), int32(0))
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gg {
		goto aU
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gh
	if gh != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aU:
	gi = 730
	if aD == 0 {
		c = gi
		goto a
	}
	gj = Fn2140(m, l0, aD, b+12)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gk {
		goto aV
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gl
	if gl != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aV:
	if gj == 1 {
		goto cT
	}
	if gj != 0 {
		c = gi
		goto a
	}
	goto f
cO:
	fV = m.Env.PyErr_Occurred(m)
	a = m.M
	if fV == 0 {
		goto aW
	}
	jy = m.G15
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = m.Env.PyErr_GivenExceptionMatches(m, fV, jz)
	a = m.M
	if jA != 0 {
		goto cU
	}
	c = 729
	goto a
aW:
	fW = Fn1813(m, bO)
	a = m.M
	if fW != 0 {
		p = fW
		goto aT
	}
	c = 729
	goto a
cU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aW
cP:
	jE = m.Env.PyObject_GetAttr(m, bP, fX)
	a = m.M
	V = jE
	goto cQ
cR:
	jF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jG = m.G21
	if jF == jG {
		goto cV
	}
	W = 0
	f3 = -2147483646
	f4 = b + 4
	aC = p
cW:
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	jH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jH
	f5 = 0
	f6 = Fn1802(m, aC, f4, f3, f5)
	a = m.M
	if W == f5 {
		goto t
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < f7 {
		goto t
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = f8
	if f8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
t:
	f9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < f9 {
		goto aX
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ga
	if ga != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aX:
	gb = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gb {
		goto aY
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gc
	if gc != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aY:
	if f6 != 0 {
		goto cX
	}
	c = 729
	goto a
cV:
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fZ {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = fZ + 1
cY:
	f0 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < f0 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = f0 + 1
cZ:
	f1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f1 {
		goto aZ
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f2
	if f2 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aZ:
	W = bR
	f3 = 3
	f4 = b
	aC = bQ
	goto cW
cX:
	bS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f6
	gd = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gd {
		goto j
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = ge
	if ge != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	goto j
cT:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aN == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gm = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gm {
		goto u
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gn
	if gn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto v
}
func Fn4315(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var gS, b, h, gT, cK, cL, cM, gU, bo, gV, cN, gW, cO, gX, gY, aD int32
	var cP, cQ, gZ, g0, bp, g1, cR, g2, cS, g3, g4, ah, b0, cT, g5, g6 int32
	var g7, g8, g9, ha, hb, cU, hc, hd, he, b1, cV, cW, hf, bq, hg, cX int32
	var hh, cY, hi, hj, aE, cZ, c0, hk, hl, br, hm, c1, hn, c2, ho, hp int32
	var J, b2, c3, hq, hr, hs, ht, hu, hv, hw, c4, hx, hy, hz, c5, c6 int32
	var hA, c7, b3, c8, hB, aF, hC, hD, hE, hF, c9, da, db, b4, dc, hG int32
	var bs, hH, dd, hI, de, hJ, hK, aG, df, dg, hL, dh, b5, di, hM, bt int32
	var hN, dj, hO, dk, hP, hQ, u, hR, T, hS, hT, dl, hU, b6, hV, hW int32
	var hX, dm, hY, hZ, h0, aU, b7, dn, b8, do, h1, dp, dq, dr, aV, h2 int32
	var ds, b9, ca, cb, h3, h4, cc, dt, h5, h6, aW, h7, du, dv, h8, h9 int32
	var U, dw, dx, aX, ia, i, dy, dz, aY, dA, cd, ib, ic, dB, dC, dD int32
	var ce, cf, bu, V, ai, dE, c, dF, dG, dH, bv, dI, id, ie, ig, ih int32
	var dJ, ii, dK, ij, ik, j, dL, il, im, in, io, dM, dN, dO, ip, iq int32
	var ir, is, dP, dQ, cg, it, dR, dS, dT, dU, W, aH, w, dV, ch, iu int32
	var iv, dW, bw, v, dX, dY, iw, ci, ix, aZ, dZ, d0, iy, iz, iA, d1 int32
	var bx, d2, iB, iC, iD, iE, d3, iF, d4, iG, iH, s, iI, iJ, iK, iL int32
	var d5, d6, d7, aj, d8, iM, cj, d9, iN, iO, x, iP, iQ, ea, eb, ec int32
	var ed, iR, ck, by, ee, K, iS, iT, cl, cm, ef, eg, eh, ei, a0, ej int32
	var aI, ek, el, em, en, eo, ep, L, cn, eq, iU, iV, iW, iX, iY, iZ int32
	var i0, i1, i2, i3, er, es, d, e, N, et, i4, i5, i6, i7, eu, ev int32
	var ew, i8, i9, ja, jb, jc, bz, ex, ey, ez, eA, eB, eC, O, eD, jd int32
	var je, jf, eE, eF, jg, co, jh, a1, eG, eH, ji, jj, jk, eI, P, jl int32
	var eJ, jm, eK, jn, jo, aJ, eL, eM, jp, jq, bA, eN, eO, eP, eQ, eR int32
	var eS, k, eT, jr, js, jt, ju, eU, eV, jv, cp, jw, a2, eW, eX, jx int32
	var jy, jz, eY, Q, jA, jB, cq, cr, eZ, e0, e1, e2, e3, a3, e4, aK int32
	var e5, f, e6, e7, e8, e9, ak, y, r, fa, jC, jD, jE, fb, jF, bB int32
	var jG, jH, jI, fc, jJ, fd, fe, jK, jL, jM, jN, ff, fg, jO, fh, fi int32
	var jP, fj, jQ, fk, jR, fl, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1 int32
	var cs, j2, fm, fn, j3, fo, fp, j4, j5, j6, fq, j7, fr, fs, j8, j9 int32
	var ft, ka, kb, fu, fv, kc, fw, kd, fx, ke, fy, kf, kg, kh, ki, kj int32
	var kk, kl, km, kn, ko, kp, H, kq, bC, ct, bD, fz, g, fA, t, kr int32
	var cu, fB, ks, cv, fC, kt, fD, fE, ku, a4, cw, fF, cx, fG, fH, fI int32
	var fJ, a5, fK, cy, cz, cA, kv, kw, cB, fL, kx, ky, kz, kA, a6, fM int32
	var bE, R, kB, kC, kD, kE, kF, bF, fN, fO, a7, fP, I, fQ, fR, fS int32
	var fT, fU, fV, kG, bG, cC, fW, X, fX, fY, kH, kI, kJ, kK, kL, bH int32
	var fZ, f0, f1, f2, f3, f4, S, f5, kM, kN, kO, kP, f6, f7, f8, kQ int32
	var kR, kS, f9, kT, kU, bI, ga, gb, gc, gd, Y, ge, kV, kW, kX, kY int32
	var gf, gg, kZ, k0, bJ, gh, gi, gj, gk, gl, gm, gn, gp, z, A, B int32
	var C, D, E, F, G, a8, a9, ba, bb, bc, bd, be, aL, bf, gq, gr int32
	var bg, bh, bi, bj, bk, bl, bm, bn, gs, gt, Z, aa, ab, ac, ad, ae int32
	var af, bK, bL, bM, bN, bO, bP, bQ, gu, gv, al, am, an, ao, ap, aq int32
	var gw, gx, cD, cE, cF, cG, l, n, o, p, q, gy, bR, bS, bT, gz int32
	var bU, bV, bW, bX, bY, bZ, gA, gB, gC, gD, gE, gF, gG, gH, ar, as int32
	var at, aM, au, gI, cH, aN, aO, aP, aQ, aR, gJ, gK, av, aw, ax, ay int32
	var gL, gM, gN, gO, az, aA, k1, k2, k3, k4, ag, gP, aB, aC int32
	var aS, k5, k6, gQ, cI, k7, gR, cJ, k8, aT float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = g7, hs, ig, iD, iW, i6, ja, jf, jt, jE, j0, kn, kJ, kO, kS, kX
	_ = k4
	gS = m.G0
	b = gS - 272
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	gT = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if gT == 0 {
		goto aT
	}
	cK = m.G5
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < cL {
		aB = cK
		aC = b
		goto h
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = cL + 1
	aB = cM
	aC = b
h:
	m.G0 = aC + 272
	return aB
aT:
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = 1
	gU = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if bo != 0 {
		goto aU
	}
	az = 369
	aA = gU + 261
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	k1 = m.G1
	k2 = m.G16
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = m.Env.PyErr_Format(m, k3, k1+55760, b)
	a = m.M
	ag = az
f:
	gP = m.G1
	Fn4144(m, gP+48997, ag, gP+2989)
	a = m.M
	aB = 0
	aC = b
	goto h
aU:
	gV = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[115])))
	gW = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if cO == 0 {
		goto aV
	}
	gX = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, bo, cN)
	a = m.M
	aD = gX
aW:
	if aD != 0 {
		goto aX
	}
	ag = 369
	goto f
aV:
	gY = m.Env.PyObject_GetAttr(m, bo, cN)
	a = m.M
	aD = gY
	goto aW
aX:
	cP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cP {
		goto Y
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cQ
	if cQ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
Y:
	gZ = m.G5
	if aD == gZ {
		goto p
	}
	g0 = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if bp != 0 {
		goto aY
	}
	az = 370
	aA = g0 + 261
	goto i
q:
	if ay == 0 {
		goto F
	}
	gL = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gL {
		goto F
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gM
	if gM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
F:
	if ax == 0 {
		aB = av
		aC = aw
		goto h
	}
	gN = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gN {
		aB = av
		aC = aw
		goto h
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gO
	if gO != 0 {
		aB = av
		aC = aw
		goto h
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	aB = av
	aC = aw
	goto h
r:
	gJ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gJ {
		av = aN
		aw = aO
		ax = aP
		ay = aQ
		goto q
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gK
	if gK != 0 {
		av = aN
		aw = aO
		ax = aP
		ay = aQ
		goto q
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	av = aN
	aw = aO
	ax = aP
	ay = aQ
	goto q
j:
	gI = m.G1
	Fn4144(m, gI+48997, aM, gI+2989)
	a = m.M
	cH = 0
	if au == cH {
		av = cH
		aw = ar
		ax = as
		ay = at
		goto q
	}
	aN = cH
	aO = ar
	aP = as
	aQ = at
	aR = au
	goto r
Z:
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
	ar = gC
	as = gD
	at = gF
	aM = gG
	au = gH
	goto j
aa:
	gA = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gA {
		ar = bU
		as = bV
		at = bX
		aM = bY
		au = bZ
		goto j
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = gB
	if gB != 0 {
		ar = bU
		as = bV
		at = bX
		aM = bY
		au = bZ
		goto j
	}
	gC = bU
	gD = bV
	gE = bW
	gF = bX
	gG = bY
	gH = bZ
	goto Z
s:
	gz = 0
	bU = b
	bV = bR
	bW = bS
	bX = gz
	bY = bT
	bZ = gz
	goto aa
p:
	hf = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if bq != 0 {
		goto aZ
	}
	az = 371
	aA = hf + 261
	goto i
aY:
	g1 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[115])))
	g2 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(g2)+72))
	if cS == 0 {
		goto a0
	}
	g3 = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, bp, cR)
	a = m.M
	ah = g3
a1:
	if ah != 0 {
		goto a2
	}
	ag = 370
	goto f
a0:
	g4 = m.Env.PyObject_GetAttr(m, bp, cR)
	a = m.M
	ah = g4
	goto a1
a2:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if b0 != 0 {
		goto a3
	}
	cT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cT + 21069
	g5 = m.G16
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_Format(m, g6, cT+55760, b+256)
	a = m.M
	b1 = 0
ab:
	bR = b1
	bS = ah
	bT = 370
	goto s
a4:
	cV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cV {
		goto p
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cW
	if cW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto p
a3:
	g8 = m.G5
	if b0 == g8 {
		g9 = m.G1
		ha = m.G10
		hb = *(*int32)(unsafe.Add(a, uint32(ha)))
		m.Env.PyErr_SetString(m, hb, g9+58113)
		a = m.M
		b1 = 0
		goto ab
	}
	cU = 0
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[116])))
	he = m.Env.PyDict_SetItem(m, b0, hd, ah)
	a = m.M
	if cU <= he {
		goto a4
	}
	b1 = cU
	goto ab
aZ:
	hg = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[117])))
	hh = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if cY == 0 {
		goto a5
	}
	hi = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, bq, cX)
	a = m.M
	aE = hi
a6:
	if aE != 0 {
		goto a7
	}
	ag = 371
	goto f
a5:
	hj = m.Env.PyObject_GetAttr(m, bq, cX)
	a = m.M
	aE = hj
	goto a6
a7:
	cZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cZ {
		goto ac
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = c0
	if c0 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ac:
	hk = m.G5
	if aE == hk {
		goto t
	}
	hl = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if br != 0 {
		goto a8
	}
	az = 372
	aA = hl + 261
	goto i
t:
	hA = m.G5
	if l1 == hA {
		goto a9
	}
	c7 = 1
	b3 = m.G12
	c8 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741824 <= c8 {
		V = c7
		ai = b3
		goto k
	}
	ce = c8
	cf = c7
	bu = b3
ad:
	*(*int32)(unsafe.Add(a, uint32(bu))) = ce + 1
	V = cf
	ai = bu
k:
	dE = V
	c = ai
	dF = V
	dG = 1
ba:
	if dE != 0 {
		goto bb
	}
	dH = 0
	d = dH
	e = dH
G:
	N = *(*int32)(unsafe.Add(a, uint32(h)+120))
	if N != 0 {
		goto bc
	}
	et = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = et + 44593
	i4 = m.G16
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = m.Env.PyErr_Format(m, i5, et+55760, b+16)
	a = m.M
	l = 389
	n = b
	o = d
	p = e
	q = c
a:
	gy = m.G1
	Fn4144(m, gy+48997, l, gy+2989)
	a = m.M
	aN = 0
	aO = n
	aP = o
	aQ = p
	aR = q
	goto r
a8:
	hm = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[117])))
	hn = *(*int32)(unsafe.Add(a, uint32(br)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(hn)+72))
	if c2 == 0 {
		goto bd
	}
	ho = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, br, c1)
	a = m.M
	J = ho
be:
	if J != 0 {
		goto bf
	}
	ag = 372
	goto f
bd:
	hp = m.Env.PyObject_GetAttr(m, br, c1)
	a = m.M
	J = hp
	goto be
bf:
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if b2 == 0 {
		c3 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+240)) = c3 + 21069
		hq = m.G16
		hr = *(*int32)(unsafe.Add(a, uint32(hq)))
		hs = m.Env.PyErr_Format(m, hr, c3+55760, b+240)
		a = m.M
		bR = 0
		bS = J
		bT = 372
		goto s
	}
	ht = m.G5
	if b2 == ht {
		hu = m.G1
		hv = m.G10
		hw = *(*int32)(unsafe.Add(a, uint32(hv)))
		m.Env.PyErr_SetString(m, hw, hu+58113)
		a = m.M
		bR = 0
		bS = J
		bT = 372
		goto s
	}
	c4 = 0
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[118])))
	hz = m.Env.PyDict_SetItem(m, b2, hy, J)
	a = m.M
	if !(c4 <= hz) {
		bR = c4
		bS = J
		bT = 372
		goto s
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c5 {
		goto t
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c6
	if c6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto t
H:
	l = cD
	n = cE
	o = 0
	p = cF
	q = cG
	goto a
ae:
	cD = 383
	cE = b
	cF = j
	cG = c
	goto H
I:
	bU = b
	bV = v
	bW = L
	bX = j
	bY = 384
	bZ = c
	goto aa
u:
	if an == 0 {
		ar = al
		as = am
		at = ao
		aM = ap
		au = aq
		goto j
	}
	gw = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gw {
		ar = al
		as = am
		at = ao
		aM = ap
		au = aq
		goto j
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gx
	if gx == 0 {
		gC = al
		gD = am
		gE = an
		gF = ao
		gG = ap
		gH = aq
		goto Z
	}
	ar = al
	as = am
	at = ao
	aM = ap
	au = aq
	goto j
af:
	gu = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gu {
		al = bL
		am = bM
		an = bN
		ao = bO
		ap = bP
		aq = bQ
		goto u
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gv
	if gv != 0 {
		al = bL
		am = bM
		an = bN
		ao = bO
		ap = bP
		aq = bQ
		goto u
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	al = bL
	am = bM
	an = bN
	ao = bO
	ap = bP
	aq = bQ
	goto u
g:
	if Z == 0 {
		al = aa
		am = ab
		an = ac
		ao = ad
		ap = ae
		aq = af
		goto u
	}
	bK = Z
	bL = aa
	bM = ab
	bN = ac
	bO = ad
	bP = ae
	bQ = af
	goto af
ag:
	bK = O
	bL = b
	bM = d
	bN = 0
	bO = e
	bP = 392
	bQ = c
	goto af
J:
	gs = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gs {
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		ad = bk
		ae = bl
		af = bm
		goto g
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gt
	if gt != 0 {
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		ad = bk
		ae = bl
		af = bm
		goto g
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	Z = bg
	aa = bh
	ab = bi
	ac = bj
	ad = bk
	ae = bl
	af = bm
	goto g
v:
	gq = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gq {
		goto ah
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gr
	if gr != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ah:
	if bf == 0 {
		Z = a8
		aa = a9
		ab = ba
		ac = bb
		ad = bc
		ae = bd
		af = be
		goto g
	}
	bg = a8
	bh = a9
	bi = ba
	bj = bb
	bk = bc
	bl = bd
	bm = be
	bn = bf
	goto J
b:
	a8 = z
	a9 = A
	ba = B
	bb = C
	bc = D
	bd = E
	be = F
	aL = G
	bf = 0
	goto v
a9:
	hB = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(h)+52))
	if aF == 0 {
		az = 375
		aA = hB + 11605
		goto i
	}
	hC = m.G12
	if aF == hC {
		goto ai
	}
	hD = m.G11
	if aF == hD {
		goto ai
	}
	hE = m.G5
	if aF != hE {
		goto bg
	}
ai:
	hF = m.G12
	da = base.B2i32(aF == hF)
bh:
	if da == 0 {
		goto bi
	}
	db = 0
	b4 = m.G11
	dc = *(*int32)(unsafe.Add(a, uint32(b4)))
	if dc < 1073741824 {
		ce = dc
		cf = db
		bu = b4
		goto ad
	}
	V = db
	ai = b4
	goto k
bg:
	c9 = m.Env.PyObject_IsTrue(m, aF)
	a = m.M
	if 0 <= c9 {
		da = c9
		goto bh
	}
	ag = 375
	goto f
bi:
	hG = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if bs == 0 {
		az = 377
		aA = hG + 261
		goto i
	}
	hH = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[117])))
	hI = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	de = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if de == 0 {
		goto bj
	}
	hJ = m.T0[de].(func(*base.Module, int32, int32) int32)(m, bs, dd)
	a = m.M
	aG = hJ
bk:
	if aG != 0 {
		goto bl
	}
	ag = 377
	goto f
bj:
	hK = m.Env.PyObject_GetAttr(m, bs, dd)
	a = m.M
	aG = hK
	goto bk
bl:
	df = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < df {
		goto aj
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dg
	if dg != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aj:
	hL = m.G5
	if aG != hL {
		goto bm
	}
	dh = 1
	b5 = m.G12
	di = *(*int32)(unsafe.Add(a, uint32(b5)))
	if di < 1073741824 {
		ce = di
		cf = dh
		bu = b5
		goto ad
	}
	V = dh
	ai = b5
	goto k
bm:
	hM = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if bt == 0 {
		az = 378
		aA = hM + 261
		goto i
	}
	hN = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[117])))
	hO = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(hO)+72))
	if dk == 0 {
		goto bn
	}
	hP = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, bt, dj)
	a = m.M
	u = hP
bo:
	if u != 0 {
		goto bp
	}
	ag = 378
	goto f
bn:
	hQ = m.Env.PyObject_GetAttr(m, bt, dj)
	a = m.M
	u = hQ
	goto bo
bp:
	hR = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[119])))
	hS = m.G5
	if T == hS {
		goto w
	}
	hT = m.G12
	if u == T {
		i = hT
		goto d
	}
	dl = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hU = m.G33
	if dl != hU {
		goto bq
	}
	aS = *(*float64)(unsafe.Add(a, uint32(u)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if 15 < uint32(b6) {
		goto br
	}
	hV = *(*int32)(unsafe.Add(a, uint32(T)+12))
	hW = m.G12
	if base.F64_ge(aS, base.F64_convert_i32_s(hV*(1-b6&3))) != 0 {
		i = hW
		goto d
	}
K:
	ia = m.G11
	i = ia
d:
	dy = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dy {
		goto ak
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dz
	if dz != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ak:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aY + 1
	if aY == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	dA = m.G12
	cd = base.B2i32(i == dA)
	if i == dA {
		V = cd
		ai = i
		goto k
	}
	ib = m.G11
	if i == ib {
		V = cd
		ai = i
		goto k
	}
	ic = m.G5
	if i == ic {
		V = cd
		ai = i
		goto k
	}
	dB = 0
	dC = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if dC < dB {
		goto bs
	}
	dD = 0
	dE = dC
	c = i
	dF = dD
	dG = dD
	goto ba
w:
	dx = m.Env.PyObject_RichCompare(m, u, T, int32(5))
	a = m.M
	if dx != 0 {
		i = dx
		goto d
	}
	aX = 0
	z = aX
	A = b
	B = aX
	C = aX
	D = aX
	E = 378
	F = aX
	G = u
	goto b
bq:
	h0 = m.G34
	if dl != h0 {
		goto w
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if aU != b7 {
		goto bt
	}
	aV = int32(uint32(aU) >> 3)
bu:
	h2 = m.G12
	if aV == 0 {
		U = h2
		goto x
	}
	if aV == 1 {
		goto bv
	}
	ds = aV<<2 + 8
	b9 = u + ds
	ca = aV
	cb = T + ds
bw:
	h3 = *(*int32)(unsafe.Add(a, uint32(b9)))
	h4 = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = h3 - h4
	if uint32(ca) < 2 {
		aW = cc
		goto al
	}
	dt = -4
	if cc == 0 {
		b9 = b9 + dt
		ca = ca + -1
		cb = cb + dt
		goto bw
	}
	aW = cc
al:
	h7 = m.G12
	if aW == 0 {
		U = h7
		goto x
	}
	if aU&2 != 0 {
		goto bx
	}
	du = aW
by:
	dv = du
bz:
	h8 = m.G12
	if -1 < dv {
		U = h8
		goto x
	}
bA:
	h9 = m.G11
	U = h9
x:
	dw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dw {
		i = U
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dw + 1
	i = U
	goto d
br:
	if uint64(base.I64_reinterpret_f64(aS)<<1) < 18437736874454810624 {
		goto bB
	}
	hX = m.G12
	if base.F64_ge(aS, float64(0)) == 0 {
		goto K
	}
	i = hX
	goto d
bB:
	dm = b6 & 3
	if base.F64_ge(aS, float64(0)) == 0 {
		goto bC
	}
	hY = m.G12
	if 1 < uint32(dm) {
		i = hY
		goto d
	}
	if base.F64_lt(aS, float64(1.073741824e+09)) != 0 {
		goto K
	}
	goto w
bC:
	if dm == 0 {
		goto K
	}
	hZ = m.G12
	if base.F64_gt(aS, float64(-1.073741824e+09)) == 0 {
		goto w
	}
	i = hZ
	goto d
bt:
	dn = 3
	b8 = aU & dn
	do = b7 & dn
	if uint32(do) < uint32(b8) {
		goto bA
	}
	h1 = m.G12
	if uint32(b8) < uint32(do) {
		U = h1
		goto x
	}
	dp = 3
	dq = int32(uint32(aU) >> (uint(dp) % 32))
	dr = (dq - int32(uint32(b7)>>(uint(dp)%32))) * (1 - b8)
	if dr != 0 {
		dv = dr
		goto bz
	}
	aV = dq
	goto bu
bv:
	h5 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	h6 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	aW = h5 - h6
	goto al
bx:
	du = 0 - aW
	goto by
bs:
	cD = 381
	cE = b
	cF = dB
	cG = i
	goto H
bb:
	bv = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if bv == 0 {
		dI = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+192)) = dI + 261
		id = m.G16
		ie = *(*int32)(unsafe.Add(a, uint32(id)))
		ig = m.Env.PyErr_Format(m, ie, dI+55760, b+192)
		a = m.M
		cD = 382
		cE = b
		cF = 0
		cG = c
		goto H
	}
	ih = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[120])))
	ii = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(ii)+72))
	if dK == 0 {
		goto bD
	}
	ij = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, bv, dJ)
	a = m.M
	j = ij
bE:
	dL = 0
	if j != 0 {
		goto bF
	}
	l = 382
	n = b
	o = dL
	p = 0
	q = c
	goto a
bD:
	ik = m.Env.PyObject_GetAttr(m, bv, dJ)
	a = m.M
	j = ik
	goto bE
bF:
	il = m.G12
	if l1 == il {
		goto am
	}
	im = m.G11
	if l1 == im {
		goto am
	}
	in = m.G5
	if l1 != in {
		goto bG
	}
am:
	io = m.G12
	dN = base.B2i32(l1 == io)
bH:
	if dN == 0 {
		goto bI
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < dO {
		w = l1
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = dO + 1
	w = l1
l:
	dV = m.G12
	ch = base.B2i32(w == dV)
	if w == dV {
		bw = ch
		goto M
	}
	iu = m.G11
	if w == iu {
		bw = ch
		goto M
	}
	iv = m.G5
	if w == iv {
		bw = ch
		goto M
	}
	dW = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if dW < 0 {
		goto bJ
	}
	bw = dW
M:
	v = w
	dX = bw
bK:
	if dX == 0 {
		goto bL
	}
	dY = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[121])))
	ci = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[122])))
	ix = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, iw, ci, ix)
	a = m.M
	if aZ == 0 {
		goto bM
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dZ {
		K = aZ
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dZ + 1
	K = aZ
an:
	iS = *(*int32)(unsafe.Add(a, uint32(K)+4))
	iT = m.G21
	if iS == iT {
		goto bN
	}
	a0 = K
	ej = b + 264
	aI = 0
	ek = -2147483647
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aI
	el = Fn4143(m, a0, ej, ek)
	a = m.M
	if aI == 0 {
		goto N
	}
	em = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < em {
		goto N
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = en
	if en != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
N:
	eo = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eo {
		goto ao
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ep
	if ep != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ao:
	if el != 0 {
		L = el
		goto m
	}
	l = 385
	n = b
	o = v
	p = j
	q = c
	goto a
bG:
	dM = m.Env.PyObject_IsTrue(m, l1)
	a = m.M
	if dM < 0 {
		goto ae
	}
	dN = dM
	goto bH
m:
	cn = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if cn != 0 {
		goto bP
	}
	eq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eq + 21069
	iU = m.G16
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = m.Env.PyErr_Format(m, iV, eq+55760, b+224)
	a = m.M
	goto I
ap:
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if d7 != 0 {
		goto bQ
	}
	if 1073741823 < aj {
		goto aq
	}
	d8 = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d8
	if d8 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aq:
	iM = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[123])))
	d9 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < d9 {
		x = cj
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = d9 + 1
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[123])))
	x = iO
ar:
	iP = *(*int32)(unsafe.Add(a, uint32(x)+4))
	iQ = m.G20
	if iP != iQ {
		goto bR
	}
	ea = *(*int32)(unsafe.Add(a, uint32(x)))
	if ea <= 1073741823 {
		goto bS
	}
	L = x
	goto m
bJ:
	l = 386
	n = b
	o = w
	p = j
	q = c
	goto a
bI:
	ip = m.G12
	if j == ip {
		goto as
	}
	iq = m.G11
	if j == iq {
		goto as
	}
	ir = m.G5
	if j != ir {
		goto bT
	}
as:
	is = m.G12
	dQ = base.B2i32(j == is)
bU:
	if dQ == 0 {
		goto bV
	}
	cg = Fn4270(m, j, -1)
	a = m.M
	if cg != 0 {
		goto bW
	}
	l = 383
	n = b
	o = dL
	p = j
	q = c
	goto a
bT:
	dP = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if dP < 0 {
		goto ae
	}
	dQ = dP
	goto bU
at:
	if 1073741823 < aH {
		w = W
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aH + 1
	if aH == 1073741823 {
		w = W
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aH
	if aH != 0 {
		w = W
		goto l
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	w = W
	goto l
bV:
	dR = m.G5
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < dS {
		v = dR
		dX = 0
		goto bK
	}
	dT = m.G5
	dU = dS + 1
	*(*int32)(unsafe.Add(a, uint32(dT))) = dU
	W = dT
	aH = dU
	goto at
bW:
	it = *(*int32)(unsafe.Add(a, uint32(cg)))
	W = cg
	aH = it
	goto at
bL:
	bx = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if bx != 0 {
		goto bX
	}
	d2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d2 + 261
	iB = m.G16
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = m.Env.PyErr_Format(m, iC, d2+55760, b+208)
	a = m.M
	l = 387
	n = b
	o = v
	p = j
	q = c
	goto a
bM:
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 == 0 {
		goto au
	}
	iy = m.G15
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = m.Env.PyErr_GivenExceptionMatches(m, d0, iz)
	a = m.M
	if iA != 0 {
		goto bY
	}
	l = 385
	n = b
	o = v
	p = j
	q = c
	goto a
au:
	d1 = Fn4147(m, ci)
	a = m.M
	if d1 != 0 {
		K = d1
		goto an
	}
	l = 385
	n = b
	o = v
	p = j
	q = c
	goto a
bY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
bX:
	iE = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[117])))
	iF = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(iF)+72))
	if d4 == 0 {
		goto bZ
	}
	iG = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, bx, d3)
	a = m.M
	s = iG
b0:
	if s != 0 {
		goto b1
	}
	l = 387
	n = b
	o = v
	p = j
	q = c
	goto a
bZ:
	iH = m.Env.PyObject_GetAttr(m, bx, d3)
	a = m.M
	s = iH
	goto b0
b1:
	iI = m.G12
	if s == iI {
		goto av
	}
	iJ = m.G11
	if s == iJ {
		goto av
	}
	iK = m.G5
	if s != iK {
		goto b2
	}
av:
	iL = m.G12
	d7 = base.B2i32(s == iL)
	goto ap
b2:
	d5 = 0
	d6 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if d5 <= d6 {
		d7 = d6
		goto ap
	}
	Z = s
	aa = b
	ab = v
	ac = d5
	ad = j
	ae = 387
	af = c
	goto g
bQ:
	if 1073741823 < aj {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aj + 1
	if aj == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	x = s
	goto ar
aw:
	if 1073741823 < ck {
		L = by
		goto m
	}
	ee = ck + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ee
	if ee != 0 {
		L = by
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	L = by
	goto m
bR:
	ec = m.Env.PyObject_Str(m, x)
	a = m.M
	if ec != 0 {
		goto b3
	}
	ed = 0
	bg = ed
	bh = b
	bi = v
	bj = ed
	bk = j
	bl = 387
	bm = c
	bn = x
	goto J
bS:
	eb = ea + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = eb
	ck = eb
	by = x
	goto aw
b3:
	iR = *(*int32)(unsafe.Add(a, uint32(x)))
	ck = iR
	by = ec
	goto aw
bN:
	cl = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ef {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = ef + 1
b4:
	eg = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < eg {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = eg + 1
b5:
	eh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eh {
		goto ax
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ei
	if ei != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ax:
	a0 = cl
	ej = b + 260
	aI = cm
	ek = 2
	goto bO
bP:
	iX = m.G5
	if cn == iX {
		iY = m.G1
		iZ = m.G10
		i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
		m.Env.PyErr_SetString(m, i0, iY+58113)
		a = m.M
		goto I
	}
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[124])))
	i3 = m.Env.PyDict_SetItem(m, cn, i2, L)
	a = m.M
	if i3 < 0 {
		goto I
	}
	er = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < er {
		d = v
		e = j
		goto G
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = es
	if es != 0 {
		d = v
		e = j
		goto G
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	d = v
	e = j
	goto G
bc:
	i7 = m.G5
	if N == i7 {
		goto n
	}
	eu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eu {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = eu + 1
b6:
	ev = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if ev != 0 {
		goto b7
	}
	ew = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ew + 21069
	i8 = m.G16
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = m.Env.PyErr_Format(m, i9, ew+55760, b+160)
	a = m.M
	Z = N
	aa = b
	ab = d
	ac = 0
	ad = e
	ae = 390
	af = c
	goto g
n:
	k = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if k != 0 {
		goto b8
	}
	eT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eT + 42654
	jr = m.G16
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	jt = m.Env.PyErr_Format(m, js, eT+55760, b+32)
	a = m.M
	l = 394
	n = b
	o = d
	p = e
	q = c
	goto a
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ev
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = N
	bz = m.Env.PyObject_VectorcallMethod(m, jc, b+260, int32(-2147483646), int32(0))
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ex {
		goto ay
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ey
	if ey != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ay:
	if bz == 0 {
		l = 390
		n = b
		o = d
		p = e
		q = c
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ez {
		goto az
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = eA
	if eA != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
az:
	if dG != 0 {
		eC = dF
		goto aA
	}
	eB = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= eB {
		eC = eB
		goto aA
	}
	l = 391
	n = b
	o = d
	p = e
	q = c
	goto a
aA:
	if eC == 0 {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+120))
	if O == 0 {
		eD = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+176)) = eD + 44593
		jd = m.G16
		je = *(*int32)(unsafe.Add(a, uint32(jd)))
		jf = m.Env.PyErr_Format(m, je, eD+55760, b+176)
		a = m.M
		l = 392
		n = b
		o = d
		p = e
		q = c
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eE {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = eE + 1
b9:
	eF = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[121])))
	co = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[126])))
	jh = *(*int32)(unsafe.Add(a, uint32(co)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, jg, co, jh)
	a = m.M
	if a1 == 0 {
		goto ca
	}
	eG = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eG {
		P = a1
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = eG + 1
	P = a1
aB:
	jl = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[127])))
	jm = *(*int32)(unsafe.Add(a, uint32(P)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(jm)+72))
	if eK == 0 {
		goto cb
	}
	jn = m.T0[eK].(func(*base.Module, int32, int32) int32)(m, P, eJ)
	a = m.M
	aJ = jn
cc:
	if aJ != 0 {
		goto cd
	}
	bg = O
	bh = b
	bi = d
	bj = 0
	bk = e
	bl = 392
	bm = c
	bn = P
	goto J
ca:
	eH = m.Env.PyErr_Occurred(m)
	a = m.M
	if eH == 0 {
		goto ce
	}
	ji = m.G15
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = m.Env.PyErr_GivenExceptionMatches(m, eH, jj)
	a = m.M
	if jk == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	eI = Fn4147(m, co)
	a = m.M
	if eI == 0 {
		goto ag
	}
	P = eI
	goto aB
cb:
	jo = m.Env.PyObject_GetAttr(m, P, eJ)
	a = m.M
	aJ = jo
	goto cc
cd:
	eL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eL {
		goto aC
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eM
	if eM != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aJ
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = O
	bA = m.Env.PyObject_VectorcallMethod(m, jq, b+260, int32(-2147483646), int32(0))
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eN {
		goto aD
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eO
	if eO != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aD:
	eP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eP {
		goto aE
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eQ
	if eQ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aE:
	if bA == 0 {
		l = 392
		n = b
		o = d
		p = e
		q = c
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < eR {
		goto n
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = eS
	if eS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	goto n
b8:
	ju = m.G5
	if k == ju {
		goto y
	}
	eU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eU {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = eU + 1
cf:
	eV = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[121])))
	cp = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[129])))
	jw = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, jv, cp, jw)
	a = m.M
	if a2 == 0 {
		goto cg
	}
	eW = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eW {
		Q = a2
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = eW + 1
	Q = a2
aF:
	jA = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	jB = m.G21
	if jA == jB {
		goto ch
	}
	e3 = b + 264
	a3 = Q
	e4 = -2147483648
	aK = 0
ci:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aK
	f = Fn4143(m, a3, e3, e4)
	a = m.M
	if aK == e5 {
		goto P
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < e6 {
		goto P
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = e7
	if e7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
P:
	e8 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < e8 {
		goto aG
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = e9
	if e9 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aG:
	ak = 0
	y = 395
	if f != 0 {
		goto cj
	}
	z = 0
	A = b
	B = d
	C = ak
	D = e
	E = y
	F = c
	G = k
	goto b
aH:
	gp = 0
	z = gp
	A = b
	B = d
	C = gp
	D = e
	E = 395
	F = c
	G = k
	goto b
y:
	S = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if S != 0 {
		goto ck
	}
	f5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f5 + 51608
	kM = m.G16
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = m.Env.PyErr_Format(m, kN, f5+55760, b+48)
	a = m.M
	l = 396
	n = b
	o = d
	p = e
	q = c
	goto a
cg:
	eX = m.Env.PyErr_Occurred(m)
	a = m.M
	if eX == 0 {
		goto cl
	}
	jx = m.G15
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = m.Env.PyErr_GivenExceptionMatches(m, eX, jy)
	a = m.M
	if jz == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cl:
	eY = Fn4147(m, cp)
	a = m.M
	if eY == 0 {
		goto aH
	}
	Q = eY
	goto aF
ch:
	cq = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < eZ {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = eZ + 1
cm:
	e0 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < e0 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = e0 + 1
cn:
	e1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e1 {
		goto aI
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e2
	if e2 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aI:
	e3 = b + 260
	a3 = cq
	e4 = 1
	aK = cr
	goto ci
cj:
	r = *(*int32)(unsafe.Add(a, uint32(h)+132))
	if r == 0 {
		fa = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = fa + 63741
		jC = m.G16
		jD = *(*int32)(unsafe.Add(a, uint32(jC)))
		jE = m.Env.PyErr_Format(m, jD, fa+55760, b+96)
		a = m.M
		z = f
		A = b
		B = d
		C = ak
		D = e
		E = y
		F = c
		G = k
		goto b
	}
	fb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jF = m.G33
	if fb != jF {
		goto co
	}
	bB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jG = m.G33
	if bB != jG {
		goto cp
	}
	k5 = *(*float64)(unsafe.Add(a, uint32(f)+8))
	k6 = *(*float64)(unsafe.Add(a, uint32(r)+8))
	jH = m.Env.PyFloat_FromDouble(m, base.F64_sub(k5, k6))
	a = m.M
	H = jH
e:
	if H == 0 {
		z = f
		A = b
		B = d
		C = ak
		D = e
		E = y
		F = c
		G = k
		goto b
	}
	kq = *(*int32)(unsafe.Add(a, uint32(f)))
	ct = kq
	bD = H
cq:
	if 1073741823 < ct {
		g = bD
		goto o
	}
	fz = ct + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fz
	if fz != 0 {
		g = bD
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = bD
o:
	fA = 0
	t = m.Env.PyLong_FromLong(m, fA)
	a = m.M
	if t != 0 {
		goto cr
	}
	z = fA
	A = b
	B = d
	C = g
	D = e
	E = y
	F = c
	G = k
	goto b
Q:
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	ct = bC
	bD = f
	goto cq
co:
	j1 = m.G34
	if fb != j1 {
		goto cs
	}
	cs = *(*int32)(unsafe.Add(a, uint32(r)+4))
	j2 = m.G34
	if cs != j2 {
		goto ct
	}
	fm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(fm) {
		goto cu
	}
	fn = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 15 < uint32(fn) {
		goto aJ
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fo = j3 * (1 - fn&3)
	if fo != 0 {
		goto cv
	}
	fp = *(*int32)(unsafe.Add(a, uint32(f)))
	if fp <= 1073741823 {
		goto cw
	}
	g = f
	goto o
cp:
	jI = m.G34
	if bB != jI {
		goto cx
	}
	fc = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 15 < uint32(fc) {
		goto cy
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fd = jJ * (1 - fc&3)
	if fd != 0 {
		goto cz
	}
	fe = *(*int32)(unsafe.Add(a, uint32(f)))
	if fe <= 1073741823 {
		goto cA
	}
	g = f
	goto o
cx:
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+87)))
	if jM&1 == 0 {
		goto R
	}
	jN = m.G33
	ff = *(*int32)(unsafe.Add(a, uint32(jN)+48))
	if ff == 0 {
		goto R
	}
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+4))
	if fg == 0 {
		goto R
	}
	jO = m.T0[fg].(func(*base.Module, int32, int32) int32)(m, f, r)
	a = m.M
	H = jO
	goto e
S:
	k7 = *(*float64)(unsafe.Add(a, uint32(f)+8))
	jL = m.Env.PyFloat_FromDouble(m, base.F64_sub(k7, cI))
	a = m.M
	H = jL
	goto e
cz:
	cI = base.F64_convert_i32_s(fd)
	goto S
cy:
	gQ = m.Env.PyLong_AsDouble(m, r)
	a = m.M
	if base.F64_ne(gQ, float64(-1)) != 0 {
		cI = gQ
		goto S
	}
	jK = m.Env.PyErr_Occurred(m)
	a = m.M
	if jK == 0 {
		cI = float64(-1)
		goto S
	}
	z = f
	A = b
	B = d
	C = ak
	D = e
	E = y
	F = c
	G = k
	goto b
cA:
	bC = fe + 1
	goto Q
R:
	fh = *(*int32)(unsafe.Add(a, uint32(bB)+48))
	if fh == 0 {
		goto z
	}
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	if fi == 0 {
		goto z
	}
	jP = m.G38
	fj = m.T0[fi].(func(*base.Module, int32, int32) int32)(m, f, r)
	a = m.M
	if jP != fj {
		H = fj
		goto e
	}
	jQ = m.G38
	fk = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if 1073741823 < fk {
		goto z
	}
	jR = m.G38
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(jR))) = fl
	if fl != 0 {
		goto z
	}
	jS = m.G38
	m.Env.X_Py_Dealloc(m, jS)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 45
	jT = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+12))
	jV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jW
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = jU
	jX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 260
	jY = m.G10
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = m.Env.PyErr_Format(m, jZ, jX+95158, b+128)
	a = m.M
	z = f
	A = b
	B = d
	C = ak
	D = e
	E = y
	F = c
	G = k
	goto b
T:
	k8 = *(*float64)(unsafe.Add(a, uint32(r)+8))
	kp = m.Env.PyFloat_FromDouble(m, base.F64_sub(cJ, k8))
	a = m.M
	H = kp
	goto e
cs:
	ko = m.Env.PyNumber_Subtract(m, f, r)
	a = m.M
	H = ko
	goto e
U:
	fu = *(*int32)(unsafe.Add(a, uint32(cs)+48))
	if fu == 0 {
		goto A
	}
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	if fv == 0 {
		goto A
	}
	kc = m.G38
	fw = m.T0[fv].(func(*base.Module, int32, int32) int32)(m, f, r)
	a = m.M
	if kc != fw {
		H = fw
		goto e
	}
	kd = m.G38
	fx = *(*int32)(unsafe.Add(a, uint32(kd)))
	if 1073741823 < fx {
		goto A
	}
	ke = m.G38
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(ke))) = fy
	if fy != 0 {
		goto A
	}
	kf = m.G38
	m.Env.X_Py_Dealloc(m, kf)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 45
	kg = *(*int32)(unsafe.Add(a, uint32(r)+4))
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+12))
	ki = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kj
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kh
	kk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 260
	kl = m.G10
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	kn = m.Env.PyErr_Format(m, km, kk+95158, b+144)
	a = m.M
	z = f
	A = b
	B = d
	C = ak
	D = e
	E = y
	F = c
	G = k
	goto b
ct:
	j9 = m.G33
	if cs != j9 {
		goto U
	}
	ft = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(ft) {
		goto cB
	}
	ka = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cJ = base.F64_convert_i32_s(ka * (1 - ft&3))
	goto T
aJ:
	j7 = m.G34
	fr = *(*int32)(unsafe.Add(a, uint32(j7)+48))
	if fr == 0 {
		goto U
	}
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+4))
	if fs == 0 {
		goto U
	}
	j8 = m.T0[fs].(func(*base.Module, int32, int32) int32)(m, f, r)
	a = m.M
	H = j8
	goto e
cu:
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if j6&1 == 0 {
		goto aJ
	}
	fq = *(*int32)(unsafe.Add(a, uint32(f)))
	if fq <= 1073741823 {
		goto cC
	}
	g = f
	goto o
cv:
	j4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	j5 = m.Env.PyLong_FromSsize_t(m, j4*(1-fm&3)-fo)
	a = m.M
	H = j5
	goto e
cw:
	bC = fp + 1
	goto Q
cC:
	bC = fq + 1
	goto Q
cB:
	gR = m.Env.PyLong_AsDouble(m, f)
	a = m.M
	if base.F64_ne(gR, float64(-1)) != 0 {
		cJ = gR
		goto T
	}
	kb = m.Env.PyErr_Occurred(m)
	a = m.M
	if kb == 0 {
		cJ = float64(-1)
		goto T
	}
	z = f
	A = b
	B = d
	C = ak
	D = e
	E = y
	F = c
	G = k
	goto b
cr:
	kr = m.G5
	if t == kr {
		goto aK
	}
	cu = 0
	if g == t {
		I = cu
		goto c
	}
	fB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ks = m.G33
	if fB != ks {
		goto cD
	}
	aT = *(*float64)(unsafe.Add(a, uint32(g)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if 15 < uint32(cv) {
		goto cE
	}
	fC = 1
	kt = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if base.F64_gt(aT, base.F64_convert_i32_s(kt*(fC-cv&3))) != 0 {
		I = fC
		goto c
	}
V:
	I = 0
c:
	fQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fQ {
		goto aL
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fR
	if fR != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aL:
	if I == 0 {
		goto cF
	}
	fS = *(*int32)(unsafe.Add(a, uint32(g)))
	if fS <= 1073741823 {
		goto cG
	}
	X = g
W:
	fX = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if fX != 0 {
		goto cH
	}
	fY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fY + 21069
	kH = m.G16
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = m.Env.PyErr_Format(m, kI, fY+55760, b+112)
	a = m.M
	z = X
	A = b
	B = d
	C = 0
	D = e
	E = y
	F = c
	G = k
	goto b
B:
	fP = 0
	if fP <= a7 {
		I = a7
		goto c
	}
	a8 = fP
	a9 = b
	ba = d
	bb = g
	bc = e
	bd = y
	be = c
	aL = k
	bf = t
	goto v
aM:
	R = m.Env.PyObject_RichCompare(m, g, t, int32(4))
	a = m.M
	if R != 0 {
		goto cI
	}
	a8 = 0
	a9 = b
	ba = d
	bb = g
	bc = e
	bd = y
	be = c
	aL = k
	bf = t
	goto v
C:
	I = base.B2i32(0 < bE)
	goto c
X:
	if a6 == 0 {
		I = cu
		goto c
	}
	if a4&2 != 0 {
		goto cJ
	}
	fM = a6
cK:
	bE = fM
	goto C
cL:
	kz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	kA = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a6 = kz - kA
	goto X
aK:
	kx = m.Env.PyObject_RichCompare(m, g, t, int32(4))
	a = m.M
	ky = Fn4281(m, kx)
	a = m.M
	a7 = ky
	goto B
cD:
	ku = m.G34
	if fB != ku {
		goto aK
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if a4 != cw {
		goto cM
	}
	a5 = int32(uint32(a4) >> 3)
cN:
	if a5 == 0 {
		I = cu
		goto c
	}
	if a5 == 1 {
		goto cL
	}
	fK = a5<<2 + 8
	cy = a5
	cz = g + fK
	cA = t + fK
cO:
	kv = *(*int32)(unsafe.Add(a, uint32(cz)))
	kw = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = kv - kw
	if uint32(cy) < 2 {
		a6 = cB
		goto X
	}
	fL = -4
	if cB == 0 {
		cy = cy + -1
		cz = cz + fL
		cA = cA + fL
		goto cO
	}
	a6 = cB
	goto X
cE:
	if uint64(base.I64_reinterpret_f64(aT)<<1) < 18437736874454810624 {
		goto cP
	}
	if base.F64_gt(aT, float64(0)) == 0 {
		goto V
	}
	I = 1
	goto c
cP:
	fD = cv & 3
	if base.F64_ge(aT, float64(0)) == 0 {
		goto cQ
	}
	fE = 1
	if uint32(fE) < uint32(fD) {
		I = fE
		goto c
	}
	if base.F64_lt(aT, float64(1.073741824e+09)) != 0 {
		goto V
	}
	goto aM
cQ:
	if fD == 0 {
		goto V
	}
	if base.F64_gt(aT, float64(-1.073741824e+09)) == 0 {
		goto aM
	}
	I = 1
	goto c
cM:
	fF = 3
	cx = a4 & fF
	fG = cw & fF
	if !(uint32(cx) <= uint32(fG)) {
		bE = -1
		goto C
	}
	if !(uint32(fG) <= uint32(cx)) {
		bE = 1
		goto C
	}
	fH = 3
	fI = int32(uint32(a4) >> (uint(fH) % 32))
	fJ = (fI - int32(uint32(cw)>>(uint(fH)%32))) * (1 - cx)
	if fJ != 0 {
		bE = fJ
		goto C
	}
	a5 = fI
	goto cN
cJ:
	fM = 0 - a6
	goto cK
cI:
	kB = m.G12
	if R == kB {
		goto aN
	}
	kC = m.G11
	if R == kC {
		goto aN
	}
	kD = m.G5
	if R != kD {
		goto cR
	}
aN:
	kE = m.G12
	bF = base.B2i32(R == kE)
cS:
	fN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fN {
		a7 = bF
		goto B
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fO
	if fO != 0 {
		a7 = bF
		goto B
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	a7 = bF
	goto B
cR:
	kF = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	bF = kF
	goto cS
aO:
	if 1073741823 < cC {
		X = bG
		goto W
	}
	fW = cC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fW
	if fW != 0 {
		X = bG
		goto W
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	X = bG
	goto W
cF:
	fU = 0
	fV = m.Env.PyLong_FromLong(m, fU)
	a = m.M
	if fV != 0 {
		goto cT
	}
	a8 = 0
	a9 = b
	ba = d
	bb = g
	bc = e
	bd = y
	be = c
	aL = k
	bf = fU
	goto v
cG:
	fT = fS + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = fT
	bG = g
	cC = fT
	goto aO
cT:
	kG = *(*int32)(unsafe.Add(a, uint32(g)))
	bG = fV
	cC = kG
	goto aO
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fX
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = X
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = k
	bH = m.Env.PyObject_VectorcallMethod(m, kL, b+260, int32(-2147483645), int32(0))
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fZ {
		goto aP
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = f0
	if f0 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aP:
	f1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < f1 {
		goto aQ
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = f2
	if f2 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aQ:
	if bH == 0 {
		l = 395
		n = b
		o = d
		p = e
		q = c
		goto a
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < f3 {
		goto y
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = f4
	if f4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	goto y
ck:
	kP = m.G5
	if S == kP {
		goto D
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < f6 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = f6 + 1
cU:
	f7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if f7 != 0 {
		goto cV
	}
	f8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f8 + 20844
	kQ = m.G16
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kS = m.Env.PyErr_Format(m, kR, f8+55760, b+80)
	a = m.M
	Z = S
	aa = b
	ab = d
	ac = 0
	ad = e
	ae = 397
	af = c
	goto g
D:
	Y = *(*int32)(unsafe.Add(a, uint32(h)+120))
	if Y != 0 {
		goto cW
	}
	ge = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ge + 44593
	kV = m.G16
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	kX = m.Env.PyErr_Format(m, kW, ge+55760, b+64)
	a = m.M
	l = 398
	n = b
	o = d
	p = e
	q = c
	goto a
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = f7
	f9 = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = kT
	kU = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = S
	bI = m.Env.PyObject_VectorcallMethod(m, kU, b+260, int32(-2147483645), int32(0))
	a = m.M
	ga = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ga {
		goto aR
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gb
	if gb != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aR:
	if bI == 0 {
		l = 397
		n = b
		o = d
		p = e
		q = c
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gc {
		goto D
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gd
	if gd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	goto D
cW:
	kY = m.G5
	if Y == kY {
		goto E
	}
	gf = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gf {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = gf + 1
cX:
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gg
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = Y
	bJ = m.Env.PyObject_VectorcallMethod(m, k0, b+260, int32(-2147483647), gg)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gh {
		goto aS
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gi
	if gi != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aS:
	if bJ != 0 {
		goto cY
	}
	l = 399
	n = b
	o = d
	p = e
	q = c
	goto a
E:
	gl = m.G5
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < gm {
		aN = gl
		aO = b
		aP = d
		aQ = e
		aR = c
		goto r
	}
	gn = m.G5
	*(*int32)(unsafe.Add(a, uint32(gn))) = gm + 1
	aN = gn
	aO = b
	aP = d
	aQ = e
	aR = c
	goto r
cY:
	gj = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gj {
		goto E
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gk
	if gk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	goto E
}
func Fn5380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var he, b, aq, hf, x, bL, bM, cS, bN, cT, bO, cU, bP, cV, bQ, cW int32
	var bR, cX, bS, cY, bT, cZ, bU, hg, hh, hi, bV, c0, hj, bW, c1, hk int32
	var bX, c2, hl, bY, c3, c4, a0, c5, ar, hm, bZ, hn, b0, ho, b1, c6 int32
	var b2, c7, b3, c8, b4, c9, b5, da, b6, db, b7, dc, b8, dd, hp, b9 int32
	var de, hq, ca, df, hr, cb, dg, hs, cc, dh, di, a1, dj, as, ht, dk int32
	var dl, hu, hv, hw, i, d, c, hx, hy, at, e, l, dm, dn, hz, hA int32
	var hB, do, hC, dp, dq, dr, ds, ab, dt, du, au, dv, dw, dx, hD, dy int32
	var hE, hF, hG, dz, hH, hI, dA, hJ, hK, dB, dC, cd, G, dD, dE, hL int32
	var hM, ce, cf, dF, dG, hN, A, ac, H, dH, o, j, cg, hO, hP, av int32
	var dI, dJ, aw, dK, dL, dM, dN, dO, hQ, hR, ad, ax, dP, dQ, ch, ci int32
	var dR, dS, B, a2, I, a3, a4, dT, dU, dV, dW, dX, dY, dZ, g, f int32
	var hS, hT, hU, hV, d0, d1, d2, d3, d4, p, d5, d6, hW, hX, d7, d8 int32
	var d9, cj, a5, hY, ea, eb, hZ, h0, a6, ck, ec, ed, ee, ef, eg, eh int32
	var ae, ay, w, ei, ej, ek, el, em, en, h1, eo, ep, h2, h3, h4, eq int32
	var h5, er, h6, az, es, et, eu, cl, aA, ev, h7, h8, a7, cm, ew, ex int32
	var ey, ez, eA, eB, aB, af, ag, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, cn, eM, eN, eO, eP, n, co, a8, h9, q, cp, ia, ib, eQ, ah int32
	var ic, cq, eR, cr, eS, cs, eT, id, ct, cu, eU, eV, eW, ie, ig, ih int32
	var eX, eY, eZ, e0, ii, ij, ik, ai, aC, e1, e2, cv, cw, e3, e4, a9 int32
	var J, C, ba, aj, e5, e6, e7, e8, e9, fa, r, fb, fc, fd, fe, ff int32
	var il, fg, fh, fi, bb, fj, k, fk, im, fl, in, io, ip, fm, iq, ir int32
	var fn, is, it, fo, fp, fq, D, fr, fs, ft, iu, iv, cx, fu, fv, iw int32
	var ak, cy, aD, z, K, cz, ix, iy, bc, fw, fx, fy, iz, iA, aE, aF int32
	var fz, fA, cA, cB, fB, fC, E, L, bd, be, N, fD, fE, fF, fG, iB int32
	var cC, iC, cD, fH, fI, bf, al, fJ, fK, iD, iE, fL, fM, cE, cF, fN int32
	var fO, fP, fQ, fR, cG, aG, fS, am, fT, fU, fV, fW, cH, bg, fX, fY int32
	var fZ, f0, bh, bi, aH, f1, f2, f3, iF, iG, aI, aJ, f4, f5, cI, cJ int32
	var f6, f7, O, F, bj, bk, P, f8, f9, ga, gb, iH, cK, iI, iJ, gc int32
	var gd, ge, bl, cL, cM, gf, gg, y, gh, gi, aK, aL, aM, aN, aO, aP int32
	var aQ, cN, gj, gk, gl, gm, s, t, u, v, gn, Q, R, S, T, U int32
	var V, gp, aR, aS, aT, aU, aV, aW, aX, gq, gr, W, X, bm, Y, bn int32
	var bo, gs, gt, gu, gv, gw, gx, an, ao, ap, bp, gy, gz, gA, gB, gC int32
	var gD, cO, iK, bq, br, cP, bs, cQ, gE, Z, h, aa, gF, gG, bt, gH int32
	var gI, bu, gJ, gK, bv, gL, gM, bw, gN, gO, bx, gP, gQ, by, gR, gS int32
	var bz, gT, gU, bA, gV, gW, cR, bB, iL, iM, iN, bC, gX, gY, bD, gZ int32
	var g0, bE, g1, g2, bF, g3, g4, bG, g5, g6, bH, g7, g8, bI, g9, ha int32
	var bJ, hb, hc, hd, aY, aZ int32
	var bK, iO, iP, iQ, iR int64
	var iS float64
	_, _, _, _, _ = ht, hw, hG, ip, iN
	he = m.G0
	b = he - 192
	m.G0 = b
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bK
	aq = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hf
	iO = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iR
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto ae
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bL < 0 {
		goto n
	}
	if bL == 0 {
		goto ae
	}
	switch l2 {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
		goto ai
	case 4:
		goto aj
	case 5:
		goto ak
	case 6:
		goto al
	case 7:
		goto am
	case 8:
		goto a5
	default:
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 4696
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as + 24961
	ht = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto a7
	}
	dk = as + 7248
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dk
	if l2 < 3 {
		goto a9
	}
	dl = 8
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dl
	hu = m.G10
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.Env.PyErr_Format(m, hv, as+94797, b)
	a = m.M
h:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bD == 0 {
		goto o
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gZ {
		goto o
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = g0
	if g0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
o:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bE == 0 {
		goto p
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < g1 {
		goto p
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = g2
	if g2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
p:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bF == 0 {
		goto q
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < g3 {
		goto q
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = g4
	if g4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
q:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bG == 0 {
		goto r
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < g5 {
		goto r
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = g6
	if g6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
r:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bH == 0 {
		goto s
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < g7 {
		goto s
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = g8
	if g8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
s:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bI == 0 {
		goto t
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < g9 {
		goto t
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = ha
	if ha != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
t:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bJ == 0 {
		goto u
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hb {
		goto u
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hc
	if hc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
u:
	hd = m.G1
	Fn5134(m, hd+4686, 522, hd+2003)
	a = m.M
	aY = 0
	aZ = b
i:
	m.G0 = aZ + 192
	return aY
n:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bC == 0 {
		goto h
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gX {
		goto h
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gY
	if gY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	goto h
v:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bB + 4696
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bB + 24961
	iL = m.G10
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = m.Env.PyErr_Format(m, iM, bB+94797, b+64)
	a = m.M
	goto n
b:
	d = *(*int32)(unsafe.Add(a, uint32(b)+168))
	c = *(*int32)(unsafe.Add(a, uint32(b)+164))
	hx = *(*int32)(unsafe.Add(a, uint32(b)+160))
	hy = *(*int32)(unsafe.Add(a, uint32(b)+156))
	at = *(*int32)(unsafe.Add(a, uint32(b)+152))
	e = *(*int32)(unsafe.Add(a, uint32(b)+148))
	l = *(*int32)(unsafe.Add(a, uint32(b)+144))
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dn {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dn + 1
bb:
	hz = m.G5
	hA = m.G11
	hB = m.G12
	do = base.B2i32(e == hB) | (base.B2i32(e == hA) | base.B2i32(e == hz))
	if do != 1 {
		goto bc
	}
	hC = m.G12
	dr = base.B2i32(e == hC)
bd:
	if dr != 0 {
		goto be
	}
	g = 0
	f = l
w:
	hS = m.G12
	if at == hS {
		goto an
	}
	hT = m.G11
	if at == hT {
		goto an
	}
	hU = m.G5
	if at != hU {
		goto bf
	}
an:
	hV = m.G12
	d2 = base.B2i32(at == hV)
bg:
	if d2 == 0 {
		goto bh
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d3 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d3 + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c
	d4 = 0
	p = m.Env.PyList_New(m, d4)
	a = m.M
	if p != 0 {
		goto bj
	}
	d5 = 0
	aR = d4
	aS = d5
	aT = f
	aU = d5
	aV = c
	aW = g
	aX = 548
ao:
	gq = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gq {
		W = aR
		X = aS
		bm = aT
		Y = aU
		bn = aW
		bo = aX
		goto x
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gr
	if gr != 0 {
		W = aR
		X = aS
		bm = aT
		Y = aU
		bn = aW
		bo = aX
		goto x
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	W = aR
	X = aS
	bm = aT
	Y = aU
	bn = aW
	bo = aX
x:
	if Y == 0 {
		goto y
	}
	gs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gs {
		goto y
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gt
	if gt != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
y:
	if X == 0 {
		goto z
	}
	gu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gu {
		goto z
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gv
	if gv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
z:
	if W == 0 {
		goto A
	}
	gw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gw {
		goto A
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gx
	if gx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
A:
	an = bn
	ao = bo
	ap = bm
e:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bp == 0 {
		goto B
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gy {
		goto B
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gz
	if gz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
B:
	gA = m.G1
	Fn5134(m, gA+4686, ao, gA+2003)
	a = m.M
	gB = 0
	gC = b
	gD = an
	cO = ap
bk:
	iK = *(*int32)(unsafe.Add(a, uint32(cO)))
	bq = gB
	br = gC
	cP = iK
	bs = gD
	cQ = cO
bl:
	if 1073741823 < cP {
		Z = bq
		h = br
		aa = bs
		goto C
	}
	gE = cP + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = gE
	if gE != 0 {
		Z = bq
		h = br
		aa = bs
		goto C
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
	Z = bq
	h = br
	aa = bs
C:
	if aa == 0 {
		goto D
	}
	gF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gF {
		goto D
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gG
	if gG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
D:
	bt = *(*int32)(unsafe.Add(a, uint32(h)+144))
	if bt == 0 {
		goto E
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gH {
		goto E
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gI
	if gI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
E:
	bu = *(*int32)(unsafe.Add(a, uint32(h)+148))
	if bu == 0 {
		goto F
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gJ {
		goto F
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gK
	if gK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
F:
	bv = *(*int32)(unsafe.Add(a, uint32(h)+152))
	if bv == 0 {
		goto G
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gL {
		goto G
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gM
	if gM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
G:
	bw = *(*int32)(unsafe.Add(a, uint32(h)+156))
	if bw == 0 {
		goto H
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gN {
		goto H
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gO
	if gO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
H:
	bx = *(*int32)(unsafe.Add(a, uint32(h)+160))
	if bx == 0 {
		goto I
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gP {
		goto I
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gQ
	if gQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
I:
	by = *(*int32)(unsafe.Add(a, uint32(h)+164))
	if by == 0 {
		goto J
	}
	gR = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gR {
		goto J
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gS
	if gS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
J:
	bz = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if bz == 0 {
		goto K
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gT {
		goto K
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gU
	if gU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
K:
	bA = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if bA == 0 {
		aY = Z
		aZ = h
		goto i
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gV {
		aY = Z
		aZ = h
		goto i
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gW
	if gW != 0 {
		aY = Z
		aZ = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	aY = Z
	aZ = h
	goto i
ae:
	switch l2 + -3 {
	case 0:
		goto ap
	case 1:
		goto aq
	case 2:
		goto ar
	case 3:
		goto as
	case 4:
		goto at
	case 5:
		goto bm
	default:
		goto a6
	}
af:
	bU = 0
	hg = m.G1
	hh = Fn5294(m, l3, l1+l2<<2, b+96, bU, b+144, l2, bL, hg+4696, bU)
	a = m.M
	if hh < bU {
		goto n
	}
	hi = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if hi != 0 {
		goto bn
	}
	bV = *(*int32)(unsafe.Add(a, uint32(x)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < c0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = c0 + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bV
bn:
	hj = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if hj != 0 {
		goto bp
	}
	bW = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < c1 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = c1 + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bW
bp:
	hk = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if hk != 0 {
		goto br
	}
	bX = *(*int32)(unsafe.Add(a, uint32(x)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < c2 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = c2 + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bX
br:
	hl = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if hl != 0 {
		goto bt
	}
	bY = *(*int32)(unsafe.Add(a, uint32(x)+20))
	c3 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < c3 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = c3 + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bY
bt:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c4 != 0 {
		ar = c4
		goto bv
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+24))
	c5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < c5 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = c5 + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a0
	ar = a0
bv:
	if 2 < uint32(l2) {
		i = ar
		goto b
	}
	hm = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if hm != 0 {
		goto bx
	}
	cR = l2
	goto v
ag:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	cZ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < cZ {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = cZ + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bT
	goto af
ah:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cY {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cY + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bS
	goto ag
ai:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cX {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cX + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bR
	goto ah
aj:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < cW {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cW + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bQ
	goto ai
ak:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cV {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cV + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bP
	goto aj
al:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cU {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cU + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bO
	goto ak
am:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cT = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cT {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cT + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bN
	goto al
a5:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cS = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cS {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cS + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bM
	goto am
bx:
	bZ = l2 + 1
	if bZ == 3 {
		i = ar
		goto b
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b+144+bZ<<2)))
	if hn == 0 {
		cR = bZ
		goto v
	}
	b0 = l2 + 2
	if b0 == 3 {
		i = ar
		goto b
	}
	ho = *(*int32)(unsafe.Add(a, uint32(b+144+b0<<2)))
	if ho == 0 {
		cR = b0
		goto v
	}
	i = ar
	goto b
ap:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	db = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < db {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = db + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dc {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dc + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dd = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dd {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dd + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b8
	hp = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if hp != 0 {
		goto bJ
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	de = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < de {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = de + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b9
bJ:
	hq = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if hq != 0 {
		goto bL
	}
	ca = *(*int32)(unsafe.Add(a, uint32(x)+12))
	df = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < df {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = df + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ca
bL:
	hr = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if hr != 0 {
		goto bN
	}
	cb = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < dg {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = dg + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cb
bN:
	hs = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if hs != 0 {
		goto bP
	}
	cc = *(*int32)(unsafe.Add(a, uint32(x)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dh {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dh + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cc
bP:
	di = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if di != 0 {
		i = di
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+24))
	dj = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dj {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dj + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a1
	i = a1
	goto b
aq:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	da = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < da {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = da + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b5
	goto ap
ar:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c9 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < c9 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = c9 + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b4
	goto aq
as:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c8 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < c8 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = c8 + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b3
	goto ar
at:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	c7 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < c7 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = c7 + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b2
	goto as
bm:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	c6 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < c6 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = c6 + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b1
	goto at
a7:
	dk = as + 7675
	goto a8
a9:
	dl = 3
	goto ba
c:
	gp = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if gp == 0 {
		W = Q
		X = R
		bm = S
		Y = T
		bn = U
		bo = V
		goto x
	}
	aR = Q
	aS = R
	aT = S
	aU = T
	aV = gp
	aW = U
	aX = V
	goto ao
a:
	gn = 0
	Q = gn
	R = gn
	S = s
	T = t
	U = u
	V = v
	goto c
au:
	s = l
	t = 0
	u = gl
	v = gm
	goto a
bc:
	dp = 0
	dq = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if dp <= dq {
		dr = dq
		goto bd
	}
	gl = dp
	gm = 541
	goto au
L:
	cN = 0
	gj = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gj {
		s = aO
		t = cN
		u = aP
		v = aQ
		goto a
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gk
	if gk != 0 {
		s = aO
		t = cN
		u = aP
		v = aQ
		goto a
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	s = aO
	t = cN
	u = aP
	v = aQ
	goto a
be:
	ds = 0
	ab = m.Env.PySequence_List(m, l)
	a = m.M
	if ab == 0 {
		gl = ds
		gm = 542
		goto au
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dt {
		goto av
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = du
	if du != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
av:
	au = m.Env.PyNumber_InPlaceAdd(m, ab, hy)
	a = m.M
	if au == 0 {
		s = ab
		t = 0
		u = ds
		v = 543
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dv {
		goto aw
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dw
	if dw != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aw:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dx
	hD = m.G5
	if e == hD {
		dy = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = dy + 18391
		hE = m.G4
		hF = *(*int32)(unsafe.Add(a, uint32(hE)))
		hG = m.Env.PyErr_Format(m, hF, dy+95018, b+48)
		a = m.M
		s = au
		t = 0
		u = dx
		v = 544
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hH = m.G9
	hI = m.G1
	if dz == hH {
		goto bX
	}
	dA = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[139])))
	hJ = m.G32
	if dz != hJ {
		goto bY
	}
bX:
	hK = m.Env.PyDict_Size(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hK
	dB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dB {
		A = e
		ac = 1
		goto f
	}
	dC = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dB + dC
	A = e
	ac = dC
f:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = A
	if A != 0 {
		H = A
		dH = ac
		goto ax
	}
	an = 0
	ao = 544
	ap = au
	goto e
ax:
	o = 0
	j = au
M:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cg
	hO = *(*int32)(unsafe.Add(a, uint32(b)+184))
	hP = Fn5361(m, H, hO, b+188, cg, cg, b+180, dH)
	a = m.M
	switch hP + 1 {
	case 0:
		aN = H
		aO = j
		aP = o
		aQ = 544
		goto L
	case 1:
		goto bZ
	default:
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if o == 0 {
		goto N
	}
	dI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dI {
		goto N
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dJ
	if dJ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
N:
	aw = Fn5381(m, j, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aw
	if aw != 0 {
		goto b0
	}
	aN = H
	aO = j
	aP = av
	aQ = 545
	goto L
ay:
	H = G
	dH = 0
	goto ax
bY:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cd
	if dA == cd {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	G = m.Env.PyObject_VectorcallMethod(m, dA, b+96, int32(-2147483647), int32(0))
	a = m.M
	if G != 0 {
		goto b2
	}
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dD
	an = dD
	ao = 544
	ap = au
	goto e
b1:
	hN = m.Env.PyObject_GetIter(m, e)
	a = m.M
	A = hN
	ac = cd
	goto f
b2:
	dE = *(*int32)(unsafe.Add(a, uint32(G)+4))
	hL = m.G31
	if dE == hL {
		goto ay
	}
	hM = m.G30
	if dE == hM {
		goto ay
	}
	ce = m.Env.PyObject_GetIter(m, G)
	a = m.M
	cf = 0
	dF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dF {
		A = ce
		ac = cf
		goto f
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dG
	if dG != 0 {
		A = ce
		ac = cf
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	A = ce
	ac = cf
	goto f
bZ:
	dM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dM {
		goto az
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dN
	if dN != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
az:
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dO {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dO + 1
b3:
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hR = m.G21
	if hQ == hR {
		goto b4
	}
	B = 0
	a2 = -2147483647
	I = c
	a3 = b + 100
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	a4 = Fn5122(m, I, a3, a2)
	a = m.M
	if B == 0 {
		goto P
	}
	dT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dT {
		goto P
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dU
	if dU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
P:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dW {
		goto aA
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dX
	if dX != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aA:
	if a4 != 0 {
		goto b5
	}
	s = j
	t = dV
	u = o
	v = 546
	goto a
b0:
	dK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dK {
		o = av
		j = aw
		goto M
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dL
	if dL != 0 {
		o = av
		j = aw
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = av
	j = aw
	goto M
b4:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ad
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dP {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dP + 1
b6:
	dQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dQ {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dQ + 1
b7:
	ch = 2
	ci = b + 96
	dR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dR {
		B = ad
		a2 = ch
		I = ax
		a3 = ci
		goto O
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dS
	if dS != 0 {
		B = ad
		a2 = ch
		I = ax
		a3 = ci
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	B = ad
	a2 = ch
	I = ax
	a3 = ci
	goto O
b5:
	dY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dY {
		g = o
		f = a4
		goto w
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dZ
	if dZ != 0 {
		g = o
		f = a4
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = o
	f = a4
	goto w
bf:
	d0 = 0
	d1 = m.Env.PyObject_IsTrue(m, at)
	a = m.M
	if d0 <= d1 {
		d2 = d1
		goto bg
	}
	s = f
	t = d0
	u = g
	v = 547
	goto a
g:
	Q = aK
	R = p
	S = f
	T = aL
	U = g
	V = aM
	goto c
d:
	gh = *(*int32)(unsafe.Add(a, uint32(y)))
	if gh <= 1073741823 {
		goto b8
	}
	Z = y
	h = b
	aa = g
	goto C
aB:
	a8 = b + 100
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	q = 0
	cp = h9
aC:
	if co != 0 {
		goto b9
	}
	ia = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ib = m.G30
	eQ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if ia != ib {
		goto ca
	}
	if eQ <= ah {
		goto aD
	}
	ic = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(ic+ah<<2)))
	eR = *(*int32)(unsafe.Add(a, uint32(cq)))
	if eR < 1073741824 {
		cs = cq
		eT = eR
		goto aE
	}
	ct = ah
	cu = cq
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ct + 1
	aH = cu
cb:
	if q == 0 {
		goto Q
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < f1 {
		goto Q
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = f2
	if f2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	f3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f3 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f3 + 1
cc:
	iF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iG = m.G21
	if iF == iG {
		goto cd
	}
	O = d
	F = 0
	bj = -2147483647
	bk = a8
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	P = Fn5122(m, O, bk, bj)
	a = m.M
	if F == 0 {
		goto S
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < f8 {
		goto S
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = f9
	if f9 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
S:
	ga = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ga {
		goto aG
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gb
	if gb != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aG:
	if P == 0 {
		goto aH
	}
	iH = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if iH <= cK {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = cK + 1
	iI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(iI+cK<<2))) = P
	q = aH
	cp = 0
	goto aC
aI:
	Q = 0
	R = eN
	S = f
	T = eO
	U = g
	V = eP
	goto c
bh:
	eb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eb {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eb + 1
cf:
	hZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	h0 = m.G21
	if hZ == h0 {
		goto cg
	}
	eg = b + 100
	eh = -2147483647
	ae = 0
	ay = i
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ae
	w = Fn5122(m, ay, eg, eh)
	a = m.M
	if ae == 0 {
		goto T
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ei {
		goto T
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ej
	if ej != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
T:
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < el {
		goto aJ
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = em
	if em != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aJ:
	en = 551
	if w != 0 {
		goto ci
	}
	s = f
	t = ek
	u = g
	v = en
	goto a
bj:
	d6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hW = m.G30
	if d6 == hW {
		goto cj
	}
	hX = m.G31
	if d6 != hX {
		goto ck
	}
cj:
	d7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d7 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = d7 + 1
cl:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d8
	n = l
	co = d8
	goto aB
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = -1
	d9 = 548
	cj = 0
	a5 = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if a5 == cj {
		eN = p
		eO = cj
		eP = d9
		goto aI
	}
	hY = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(hY)+112))
	if ea != 0 {
		n = a5
		co = ea
		goto aB
	}
	aK = a5
	aL = cj
	aM = d9
	goto g
cg:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a6
	ck = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ec {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ec + 1
cm:
	ed = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ed {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = ed + 1
cn:
	ee = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ee {
		goto aK
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ef
	if ef != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aK:
	eg = b + 96
	eh = 2
	ae = a6
	ay = ck
	goto ch
ci:
	h1 = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[140])))
	if w != eo {
		goto co
	}
	az = 1
j:
	es = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < es {
		goto aL
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = et
	if et != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aL:
	if az == 0 {
		y = f
		goto d
	}
	eu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eu {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eu + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d
	cl = 0
	aA = Fn5331(m, f, cl, cl)
	a = m.M
	if aA != 0 {
		goto cq
	}
	ev = 0
	aR = cl
	aS = ev
	aT = f
	aU = ev
	aV = d
	aW = g
	aX = 551
	goto ao
co:
	ep = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h2 = m.G34
	if ep != h2 {
		goto cr
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if h3&-6 != 8 {
		az = 0
		goto j
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	az = base.B2i32(h6 == 1)
	goto j
cr:
	h4 = m.G33
	if ep == h4 {
		iS = *(*float64)(unsafe.Add(a, uint32(w)+8))
		az = base.F64_eq(iS, float64(1))
		goto j
	}
	eq = 0
	h5 = m.Env.PyObject_RichCompare(m, w, eo, int32(2))
	a = m.M
	er = Fn5358(m, h5)
	a = m.M
	if eq <= er {
		az = er
		goto j
	}
	Q = eq
	R = w
	S = f
	T = 0
	U = g
	V = en
	goto c
cq:
	h7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h8 = m.G21
	if h7 == h8 {
		goto cs
	}
	eA = -2147483647
	eB = b + 100
	aB = d
	af = 0
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af
	ag = Fn5122(m, aB, eB, eA)
	a = m.M
	if af == 0 {
		goto U
	}
	eC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eC {
		goto U
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eD
	if eD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
U:
	eE = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eE {
		goto aM
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eF
	if eF != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aM:
	eG = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eG {
		goto aN
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eH
	if eH != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aN:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eI
	if ag != 0 {
		goto cu
	}
	an = g
	ao = 551
	ap = f
	goto e
cs:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ew {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = ew + 1
cv:
	ex = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ex {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = ex + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a7
	ey = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ey {
		goto aO
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ez
	if ez != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aO:
	eA = 2
	eB = b + 96
	aB = a7
	af = cm
	goto ct
cu:
	eJ = m.Env.PySequence_Contains(m, hx, ag)
	a = m.M
	if !(0 <= eJ) {
		eN = ag
		eO = eI
		eP = 551
		goto aI
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eK {
		goto aP
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eL
	if eL != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aP:
	if eJ != 1 {
		y = f
		goto d
	}
	cn = 0
	eM = Fn5331(m, f, cn, cn)
	a = m.M
	if eM != 0 {
		gB = eM
		gC = b
		gD = g
		cO = f
		goto bk
	}
	s = f
	t = cn
	u = g
	v = 552
	goto a
aQ:
	cL = 548
	cM = 0
	gf = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gf {
		aK = n
		aL = cM
		aM = cL
		goto g
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gg
	if gg != 0 {
		aK = n
		aL = cM
		aM = cL
		goto g
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	aK = n
	aL = cM
	aM = cL
	goto g
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = P
	bl = aH
	goto aQ
k:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	aj = Fn5122(m, J, ba, a9)
	a = m.M
	if C == 0 {
		goto V
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e5 {
		goto V
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = e6
	if e6 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
V:
	e7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e7 {
		goto aR
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e8
	if e8 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aR:
	e9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e9 {
		goto aS
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fa
	if fa != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if aj != 0 {
		goto cy
	}
	an = g
	ao = 548
	ap = f
	goto e
cz:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < e1 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = e1 + 1
cA:
	e2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < e2 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = e2 + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ai
	cv = 2
	cw = b + 96
	e3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e3 {
		a9 = cv
		J = ai
		C = aC
		ba = cw
		goto k
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e4
	if e4 != 0 {
		a9 = cv
		J = ai
		C = aC
		ba = cw
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	a9 = cv
	J = ai
	C = aC
	ba = cw
	goto k
cC:
	if q != 0 {
		bl = q
		goto aQ
	}
	aK = n
	aL = 0
	aM = 548
	goto g
W:
	eX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eX {
		goto aT
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eY
	if eY != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aT:
	if q == 0 {
		goto X
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eZ {
		goto X
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e0
	if e0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
X:
	ii = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ij = m.G21
	if ii == ij {
		goto cz
	}
	ik = *(*int32)(unsafe.Add(a, uint32(b)+180))
	a9 = -2147483647
	J = ik
	C = 0
	ba = a8
	goto k
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cp
	goto W
b9:
	eU = m.T0[co].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if eU != 0 {
		aH = eU
		goto cb
	}
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eV
	eW = m.Env.PyErr_Occurred(m)
	a = m.M
	if eW == eV {
		goto W
	}
	ie = m.G25
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = Fn5158(m, eW, ig)
	a = m.M
	if ih == 0 {
		goto cC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aE:
	*(*int32)(unsafe.Add(a, uint32(cs))) = eT + 1
	id = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ct = id
	cu = cs
	goto aF
ca:
	if eQ <= ah {
		goto aD
	}
	cr = *(*int32)(unsafe.Add(a, uint32(n+16+ah<<2)))
	eS = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < eS {
		ct = ah
		cu = cr
		goto aF
	}
	cs = cr
	eT = eS
	goto aE
cy:
	r = Fn5381(m, f, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = r
	if r == 0 {
		aN = aj
		aO = f
		aP = g
		aQ = 548
		goto L
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fb {
		goto aU
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fc
	if fc != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aU:
	fd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fd {
		goto aV
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fe
	if fe != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aV:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ff
	if do == ff {
		goto cD
	}
	il = m.G12
	fh = base.B2i32(e == il)
cE:
	if fh != 0 {
		goto cF
	}
	y = r
	goto d
cD:
	fg = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= fg {
		fh = fg
		goto cE
	}
	an = g
	ao = 549
	ap = r
	goto e
cF:
	fi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fi {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fi + 1
cG:
	bb = 550
	fj = 0
	k = m.Env.PyList_New(m, fj)
	a = m.M
	if k != 0 {
		goto cH
	}
	bh = fj
	bi = 0
Y:
	Q = bh
	R = c
	S = r
	T = bi
	U = g
	V = bb
	goto c
cH:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fk
	im = m.G5
	if e == im {
		fl = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = fl + 20412
		in = m.G4
		io = *(*int32)(unsafe.Add(a, uint32(in)))
		ip = m.Env.PyErr_Format(m, io, fl+95018, b+32)
		a = m.M
		bh = fk
		bi = k
		goto Y
	}
	fm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iq = m.G9
	ir = m.G1
	if fm == iq {
		goto cI
	}
	fn = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[141])))
	is = m.G32
	if fm != is {
		goto cJ
	}
cI:
	it = m.Env.PyDict_Size(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = it
	fo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fo {
		aD = 1
		z = e
		goto l
	}
	fp = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = fo + fp
	aD = fp
	z = e
l:
	K = 0
cK:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cz
	ix = *(*int32)(unsafe.Add(a, uint32(b)+188))
	iy = Fn5361(m, z, ix, b+184, cz, b+176, cz, aD)
	a = m.M
	switch iy + 1 {
	case 0:
		al = K
		goto aW
	case 1:
		goto cL
	default:
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if K == 0 {
		goto Z
	}
	fw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fw {
		goto Z
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fx
	if fx != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Z:
	fy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fy {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fy + 1
cM:
	iz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iA = m.G21
	if iz == iA {
		goto cN
	}
	E = 0
	L = d
	bd = -2147483647
	be = a8
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	N = Fn5122(m, L, be, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = N
	if E == 0 {
		goto ab
	}
	fD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fD {
		goto ab
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fE
	if fE != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ab:
	fF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fF {
		goto aX
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fG
	if fG != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aX:
	if N == 0 {
		al = bc
		goto aW
	}
	iB = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if iB <= cC {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cC + 1
	iC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(iC+cC<<2))) = N
	bf = 0
ac:
	if bf == 0 {
		K = bc
		goto cK
	}
	al = bc
aW:
	if al != 0 {
		goto cP
	}
ad:
	Q = z
	R = c
	S = r
	T = k
	U = g
	V = bb
	goto c
cJ:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fq
	if fn == fq {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	D = m.Env.PyObject_VectorcallMethod(m, fn, b+96, int32(-2147483647), int32(0))
	a = m.M
	if D != 0 {
		goto cR
	}
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fr
	bh = fr
	bi = k
	goto Y
m:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ak
	cy = 0
	if ak == cy {
		bh = cy
		bi = k
		goto Y
	}
	aD = cy
	z = ak
	goto l
cQ:
	iw = m.Env.PyObject_GetIter(m, e)
	a = m.M
	ak = iw
	goto m
cR:
	fs = 0
	ft = *(*int32)(unsafe.Add(a, uint32(D)+4))
	iu = m.G31
	if ft == iu {
		aD = fs
		z = D
		goto l
	}
	iv = m.G30
	if ft == iv {
		aD = fs
		z = D
		goto l
	}
	cx = m.Env.PyObject_GetIter(m, D)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fu {
		ak = cx
		goto m
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fv
	if fv != 0 {
		ak = cx
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	ak = cx
	goto m
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	am = Fn5122(m, aG, fS, fR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = am
	Fn5093(m, cG)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fT {
		goto aZ
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fU
	if fU != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aZ:
	fV = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fV {
		goto a0
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fW
	if fW != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a0:
	cH = 0
	if am == cH {
		s = r
		t = cH
		u = g
		v = bb
		goto a
	}
	bg = Fn5381(m, r, am)
	a = m.M
	if bg == 0 {
		s = r
		t = cH
		u = g
		v = bb
		goto a
	}
	fX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fX {
		goto a1
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fY
	if fY != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fZ {
		y = bg
		goto d
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = f0
	if f0 != 0 {
		y = bg
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	y = bg
	goto d
cS:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < fN {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = fN + 1
cT:
	fO = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < fO {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = fO + 1
cU:
	fP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fP {
		goto a2
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fQ
	if fQ != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a2:
	fR = 2
	cG = cF
	aG = cE
	fS = b + 96
	goto aY
cP:
	fL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fL {
		goto ad
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fM
	if fM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto ad
cL:
	fJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fJ {
		goto a3
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fK
	if fK != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a3:
	Fn5093(m, K)
	a = m.M
	iD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iE = m.G21
	if iD == iE {
		goto cS
	}
	fR = -2147483647
	cG = 0
	aG = c
	fS = a8
	goto aY
cN:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fz {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = fz + 1
cV:
	fA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fA {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = fA + 1
cW:
	cA = 2
	cB = b + 96
	fB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fB {
		E = aF
		L = aE
		bd = cA
		be = cB
		goto aa
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fC
	if fC != 0 {
		E = aF
		L = aE
		bd = cA
		be = cB
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	E = aF
	L = aE
	bd = cA
	be = cB
	goto aa
cO:
	cD = m.Env.PyList_Append(m, k, N)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fH {
		bf = cD
		goto ac
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fI
	if fI != 0 {
		bf = cD
		goto ac
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	bf = cD
	goto ac
cd:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < f4 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = f4 + 1
cX:
	f5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < f5 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = f5 + 1
cY:
	cI = 2
	cJ = b + 96
	f6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f6 {
		O = aI
		F = aJ
		bj = cI
		bk = cJ
		goto R
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f7
	if f7 != 0 {
		O = aI
		F = aJ
		bj = cI
		bk = cJ
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	O = aI
	F = aJ
	bj = cI
	bk = cJ
	goto R
aH:
	goto cx
ce:
	iJ = m.Env.PyList_Append(m, p, P)
	a = m.M
	gc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gc {
		goto a4
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gd
	if gd != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
a4:
	ge = 0
	if iJ == ge {
		q = aH
		cp = ge
		goto aC
	}
	goto aH
b8:
	gi = gh + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = gi
	bq = y
	br = b
	cP = gi
	bs = g
	cQ = y
	goto bl
}
func Fn6270(m *base.Module) int32 {
	a := m.M
	var bU, b, aC, c, al, bV, bW, bX, bY, bZ, aD, w, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, aE, am, b8, b9, ca, cb, cc, aF, D, cd, ce, cf int32
	var cg, ch, ci, cj, aG, E, ck, cl, cm, cn, co, cp, cq, aH, k, cr int32
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, aI, x, cB, cC, cD, cE, cF int32
	var cG, cH, cI, aJ, F, cJ, cK, cL, cM, cN, cO, cP, aK, y, cQ, cR int32
	var cS, cT, cU, cV, cW, cX, aL, q, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, aM, r, c7, c8, c9, da, db, dc, dd, de, df, aN, f, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, aO, G, dv int32
	var dw, dx, dy, dz, dA, dB, aP, W, dC, dD, dE, dF, dG, dH, aQ, an int32
	var dI, dJ, dK, dL, dM, aR, ao, dN, dO, dP, dQ, dR, aS, ap, dS, dT int32
	var dU, dV, dW, aT, aq, dX, dY, dZ, d0, d1, aU, H, d2, d3, d4, d5 int32
	var d6, d7, d8, aV, I, d9, ea, eb, ec, ed, ee, ef, aW, J, eg, eh int32
	var ei, ej, ek, el, em, aX, z, en, eo, ep, eq, er, es, et, eu, aY int32
	var X, ev, ew, ex, ey, ez, eA, aZ, s, eB, eC, eD, eE, eF, eG, eH int32
	var eI, eJ, a0, i, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, a1 int32
	var t, eV, eW, eX, eY, eZ, e0, e1, e2, e3, a2, A, e4, e5, e6, e7 int32
	var e8, e9, fa, fb, a3, K, fc, fd, fe, ff, fg, fh, fi, a4, Y, fj int32
	var fk, fl, fm, fn, fo, a5, L, fp, fq, fr, fs, ft, fu, fv, a6, B int32
	var fw, fx, fy, fz, fA, fB, fC, fD, a7, N, fE, fF, fG, fH, fI, fJ int32
	var fK, a8, ar, fL, fM, fN, fO, fP, a9, C, fQ, fR, fS, fT, fU, fV int32
	var fW, fX, ba, as, fY, fZ, f0, f1, f2, bb, at, f3, f4, f5, f6, f7 int32
	var bc, au, f8, f9, ga, gb, gc, bd, av, gd, ge, gf, gg, gh, be, aw int32
	var gi, gj, gk, gl, gm, bf, Z, gn, gp, gq, gr, gs, gt, bg, ax, gu int32
	var gv, gw, gx, gy, bh, O, gz, gA, gB, gC, gD, gE, gF, bi, j, gG int32
	var gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, bj, l, gR, gS, gT, gU int32
	var gV, bk, gW, gX, gY, gZ, bl, u, g0, g1, g2, g3, g4, g5, g6, g7 int32
	var g8, bm, aa, g9, ha, hb, hc, hd, he, bn, ab, hf, hg, hh, hi, hj int32
	var hk, bo, g, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx int32
	var hy, hz, bp, ay, hA, hB, hC, hD, hE, bq, ac, hF, hG, hH, hI, hJ int32
	var hK, br, P, hL, hM, hN, hO, hP, hQ, hR, bs, v, hS, hT, hU, hV int32
	var hW, hX, hY, hZ, h0, bt, ad, h1, h2, h3, h4, h5, h6, bu, n, h7 int32
	var h8, h9, ia, ib, ic, id, ie, ig, ih, bv, d, ii, ij, ik, il, im int32
	var in, io, ip, iq, ir, is, it, iu, iv, iw, ix, bw, ae, iy, iz, iA int32
	var iB, iC, iD, bx, Q, iE, iF, iG, iH, iI, iJ, iK, by, R, iL, iM int32
	var iN, iO, iP, iQ, iR, bz, S, iS, iT, iU, iV, iW, iX, iY, bA, o int32
	var iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, bB, T, i9, ja, jb, jc int32
	var jd, je, jf, bC, p, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, bD int32
	var e, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, bE, jB, jC, jD int32
	var jE, bF, af, jF, jG, jH, jI, jJ, jK, bG, h, jL, jM, jN, jO, jP int32
	var jQ, jR, jS, jT, jU, jV, jW, bH, ag, jX, jY, jZ, j0, j1, j2, bI int32
	var ah, j3, j4, j5, j6, j7, j8, bJ, U, j9, ka, kb, kc, kd, ke, kf int32
	var bK, ai, kg, kh, ki, kj, kk, kl, bL, aj, km, kn, ko, kp, kq, kr int32
	var bM, ak, ks, kt, ku, kv, kw, kx, bN, V, ky, kz, kA, kB, kC, kD int32
	var kE, bO, bP, bQ, aA, bR, aB, bS, bT, az int32
	bU = m.G0
	b = bU - 352
	m.G0 = b
	aC = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		az = aC
		goto b
	}
	al = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[144])))
	bY = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[145])))
	bZ = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[146])))
	aD = Fn6299(m, b+284, b+288, bX, bY, bZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[147]))) = aD
	if aD == 0 {
		goto a
	}
	w = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[144])))
	b6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[153])))
	b7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[154])))
	aE = Fn6299(m, b+280, b+288, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[155]))) = aE
	if aE == 0 {
		goto a
	}
	am = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[144])))
	cb = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[145])))
	cc = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[158])))
	aF = Fn6299(m, b+276, b+288, ca, cb, cc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[159]))) = aF
	if aF == 0 {
		goto a
	}
	D = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[144])))
	ci = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[164])))
	cj = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[165])))
	aG = Fn6299(m, b+272, b+288, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[166]))) = aG
	if aG == 0 {
		goto a
	}
	E = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[144])))
	cp = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[171])))
	cq = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[172])))
	aH = Fn6299(m, b+268, b+288, co, cp, cq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[173]))) = aH
	if aH == 0 {
		goto a
	}
	k = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[144])))
	cz = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[179])))
	cA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[180])))
	aI = Fn6299(m, b+264, b+288, cy, cz, cA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[181]))) = aI
	if aI == 0 {
		goto a
	}
	x = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[144])))
	cH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[186])))
	cI = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[187])))
	aJ = Fn6299(m, b+260, b+288, cG, cH, cI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[188]))) = aJ
	if aJ == 0 {
		goto a
	}
	F = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[144])))
	cO = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[193])))
	cP = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[194])))
	aK = Fn6299(m, b+256, b+288, cN, cO, cP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[195]))) = aK
	if aK == 0 {
		goto a
	}
	y = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[144])))
	cW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[198])))
	cX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[199])))
	aL = Fn6299(m, b+252, b+288, cV, cW, cX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[200]))) = aL
	if aL == 0 {
		goto a
	}
	q = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[144])))
	c5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[206])))
	c6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[207])))
	aM = Fn6299(m, b+248, b+288, c4, c5, c6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[208]))) = aM
	if aM == 0 {
		goto a
	}
	r = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = da
	db = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[144])))
	de = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[213])))
	df = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[214])))
	aN = Fn6299(m, b+244, b+288, dd, de, df, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[215]))) = aN
	if aN == 0 {
		goto a
	}
	f = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144])))
	dt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[222])))
	du = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[223])))
	aO = Fn6299(m, b+240, b+288, ds, dt, du, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[224]))) = aO
	if aO == 0 {
		goto a
	}
	G = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[144])))
	dA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[228])))
	dB = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[229])))
	aP = Fn6299(m, b+236, b+288, dz, dA, dB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[230]))) = aP
	if aP == 0 {
		goto a
	}
	W = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[144])))
	dG = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[232])))
	dH = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[233])))
	aQ = Fn6299(m, b+232, b+288, dF, dG, dH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[234]))) = aQ
	if aQ == 0 {
		goto a
	}
	an = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[144])))
	dL = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[236])))
	dM = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[237])))
	aR = Fn6299(m, b+228, b+288, dK, dL, dM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[238]))) = aR
	if aR == 0 {
		goto a
	}
	ao = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[144])))
	dQ = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[240])))
	dR = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[241])))
	aS = Fn6299(m, b+224, b+288, dP, dQ, dR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[242]))) = aS
	if aS == 0 {
		goto a
	}
	ap = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[144])))
	dV = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[149])))
	dW = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[244])))
	aT = Fn6299(m, b+220, b+288, dU, dV, dW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[245]))) = aT
	if aT == 0 {
		goto a
	}
	aq = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[144])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[247])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[248])))
	aU = Fn6299(m, b+216, b+288, dZ, d0, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[249]))) = aU
	if aU == 0 {
		goto a
	}
	H = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[144])))
	d7 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[253])))
	d8 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[254])))
	aV = Fn6299(m, b+212, b+288, d6, d7, d8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[255]))) = aV
	if aV == 0 {
		goto a
	}
	I = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[144])))
	ee = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[258])))
	ef = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[259])))
	aW = Fn6299(m, b+208, b+288, ed, ee, ef, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[260]))) = aW
	if aW == 0 {
		goto a
	}
	J = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[144])))
	el = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[263])))
	em = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[264])))
	aX = Fn6299(m, b+204, b+288, ek, el, em, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[265]))) = aX
	if aX == 0 {
		goto a
	}
	z = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = er
	es = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[144])))
	et = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[269])))
	eu = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[270])))
	aY = Fn6299(m, b+200, b+288, es, et, eu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[271]))) = aY
	if aY == 0 {
		goto a
	}
	X = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[144])))
	ez = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[274])))
	eA = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[275])))
	aZ = Fn6299(m, b+196, b+288, ey, ez, eA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[276]))) = aZ
	if aZ == 0 {
		goto a
	}
	s = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[144])))
	eI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[280])))
	eJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[281])))
	a0 = Fn6299(m, b+192, b+288, eH, eI, eJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[282]))) = a0
	if a0 == 0 {
		goto a
	}
	i = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[144])))
	eS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[286])))
	eT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[287])))
	eU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eU
	a1 = Fn6299(m, b+188, b+288, eR, eS, eT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[289]))) = a1
	if a1 == 0 {
		goto a
	}
	t = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[144])))
	e2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[293])))
	e3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[294])))
	a2 = Fn6299(m, b+184, b+288, e1, e2, e3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[295]))) = a2
	if a2 == 0 {
		goto a
	}
	A = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[144])))
	fa = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[297])))
	fb = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[298])))
	a3 = Fn6299(m, b+180, b+288, e9, fa, fb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[299]))) = a3
	if a3 == 0 {
		goto a
	}
	K = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[144])))
	fh = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[302])))
	fi = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[303])))
	a4 = Fn6299(m, b+176, b+288, fg, fh, fi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[304]))) = a4
	if a4 == 0 {
		goto a
	}
	Y = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[144])))
	fn = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[306])))
	fo = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[307])))
	a5 = Fn6299(m, b+172, b+288, fm, fn, fo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[308]))) = a5
	if a5 == 0 {
		goto a
	}
	L = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[144])))
	fu = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[311])))
	fv = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[312])))
	a6 = Fn6299(m, b+168, b+288, ft, fu, fv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[313]))) = a6
	if a6 == 0 {
		goto a
	}
	B = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[144])))
	fC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[315])))
	fD = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[316])))
	a7 = Fn6299(m, b+164, b+288, fB, fC, fD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[317]))) = a7
	if a7 == 0 {
		goto a
	}
	N = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[144])))
	fJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[319])))
	fK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[320])))
	a8 = Fn6299(m, b+160, b+288, fI, fJ, fK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[321]))) = a8
	if a8 == 0 {
		goto a
	}
	ar = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[144])))
	fO = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[323])))
	fP = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[324])))
	a9 = Fn6299(m, b+156, b+288, fN, fO, fP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[325]))) = a9
	if a9 == 0 {
		goto a
	}
	C = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[144])))
	fW = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[328])))
	fX = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[329])))
	ba = Fn6299(m, b+152, b+288, fV, fW, fX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[330]))) = ba
	if ba == 0 {
		goto a
	}
	as = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[144])))
	f1 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[332])))
	f2 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[333])))
	bb = Fn6299(m, b+148, b+288, f0, f1, f2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[334]))) = bb
	if bb == 0 {
		goto a
	}
	at = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[144])))
	f6 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[336])))
	f7 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[337])))
	bc = Fn6299(m, b+144, b+288, f5, f6, f7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[338]))) = bc
	if bc == 0 {
		goto a
	}
	au = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[144])))
	gb = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[340])))
	gc = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[341])))
	bd = Fn6299(m, b+140, b+288, ga, gb, gc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[342]))) = bd
	if bd == 0 {
		goto a
	}
	av = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[144])))
	gg = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[344])))
	gh = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[345])))
	be = Fn6299(m, b+136, b+288, gf, gg, gh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[346]))) = be
	if be == 0 {
		goto a
	}
	aw = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[144])))
	gl = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[348])))
	gm = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[349])))
	bf = Fn6299(m, b+132, b+288, gk, gl, gm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[350]))) = bf
	if bf == 0 {
		goto a
	}
	Z = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[144])))
	gs = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[354])))
	gt = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[355])))
	bg = Fn6299(m, b+128, b+288, gr, gs, gt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[356]))) = bg
	if bg == 0 {
		goto a
	}
	ax = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[144])))
	gx = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[359])))
	gy = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[360])))
	bh = Fn6299(m, b+124, b+288, gw, gx, gy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[361]))) = bh
	if bh == 0 {
		goto a
	}
	O = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[144])))
	gE = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[365])))
	gF = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[366])))
	bi = Fn6299(m, b+120, b+288, gD, gE, gF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[367]))) = bi
	if bi == 0 {
		goto a
	}
	j = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[144])))
	gO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[206])))
	gP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[374])))
	gQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gQ
	bj = Fn6299(m, b+116, b+288, gN, gO, gP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[376]))) = bj
	if bj == 0 {
		goto a
	}
	l = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = gV
	bk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bk
	gW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[144])))
	gY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[379])))
	gZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[380])))
	bl = Fn6299(m, b+112, b+288, gX, gY, gZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[381]))) = bl
	if bl == 0 {
		goto a
	}
	u = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[144])))
	g7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[384])))
	g8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[385])))
	bm = Fn6299(m, b+108, b+288, g6, g7, g8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[386]))) = bm
	if bm == 0 {
		goto a
	}
	aa = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[144])))
	hd = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[389])))
	he = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[390])))
	bn = Fn6299(m, b+104, b+288, hc, hd, he, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[391]))) = bn
	if bn == 0 {
		goto a
	}
	ab = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[144])))
	hj = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[394])))
	hk = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[395])))
	bo = Fn6299(m, b+100, b+288, hi, hj, hk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[396]))) = bo
	if bo == 0 {
		goto a
	}
	g = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[144])))
	hy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[404])))
	hz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[405])))
	bp = Fn6299(m, b+96, b+288, hx, hy, hz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[406]))) = bp
	if bp == 0 {
		goto a
	}
	ay = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[144])))
	hD = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[408])))
	hE = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[409])))
	bq = Fn6299(m, b+92, b+288, hC, hD, hE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[410]))) = bq
	if bq == 0 {
		goto a
	}
	ac = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[144])))
	hJ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[397])))
	hK = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[413])))
	br = Fn6299(m, b+88, b+288, hI, hJ, hK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[414]))) = br
	if br == 0 {
		goto a
	}
	P = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[144])))
	hQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[236])))
	hR = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[416])))
	bs = Fn6299(m, b+84, b+288, hP, hQ, hR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[417]))) = bs
	if bs == 0 {
		goto a
	}
	v = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[144])))
	hZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[420])))
	h0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[421])))
	bt = Fn6299(m, b+80, b+288, hY, hZ, h0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[422]))) = bt
	if bt == 0 {
		goto a
	}
	ad = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[144])))
	h5 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[424])))
	h6 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[425])))
	bu = Fn6299(m, b+76, b+288, h4, h5, h6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[426]))) = bu
	if bu == 0 {
		goto a
	}
	n = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[144])))
	ig = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[433])))
	ih = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[434])))
	bv = Fn6299(m, b+72, b+288, ie, ig, ih, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[435]))) = bv
	if bv == 0 {
		goto a
	}
	d = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = il
	im = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = im
	in = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = in
	io = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = is
	it = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[144])))
	iw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[444])))
	ix = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[445])))
	bw = Fn6299(m, b+68, b+288, iv, iw, ix, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[446]))) = bw
	if bw == 0 {
		goto a
	}
	ae = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iy
	iz = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[144])))
	iC = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[448])))
	iD = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[449])))
	bx = Fn6299(m, b+64, b+288, iB, iC, iD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[450]))) = bx
	if bx == 0 {
		goto a
	}
	Q = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[144])))
	iJ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[453])))
	iK = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[454])))
	by = Fn6299(m, b+60, b+288, iI, iJ, iK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[455]))) = by
	if by == 0 {
		goto a
	}
	R = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[144])))
	iQ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[457])))
	iR = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[458])))
	bz = Fn6299(m, b+56, b+288, iP, iQ, iR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[459]))) = bz
	if bz == 0 {
		goto a
	}
	S = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[460])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[144])))
	iX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[461])))
	iY = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[458])))
	bA = Fn6299(m, b+52, b+288, iW, iX, iY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[462]))) = bA
	if bA == 0 {
		goto a
	}
	o = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[464])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[144])))
	i7 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[466])))
	i8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[467])))
	bB = Fn6299(m, b+48, b+288, i6, i7, i8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[468]))) = bB
	if bB == 0 {
		goto a
	}
	T = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[144])))
	je = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[470])))
	jf = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[471])))
	bC = Fn6299(m, b+44, b+288, jd, je, jf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[472]))) = bC
	if bC == 0 {
		goto a
	}
	p = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[144])))
	jo = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[438])))
	jp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[474])))
	bD = Fn6299(m, b+40, b+288, jn, jo, jp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[475]))) = bD
	if bD == 0 {
		goto a
	}
	e = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[476])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = jz
	jA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = jA
	bE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = bE
	jB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
	jD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[480])))
	jE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[481])))
	bF = Fn6299(m, b+36, b+288, jC, jD, jE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[482]))) = bF
	if bF == 0 {
		goto a
	}
	af = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[483])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[144])))
	jJ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[484])))
	jK = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[485])))
	bG = Fn6299(m, b+32, b+288, jI, jJ, jK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[486]))) = bG
	if bG == 0 {
		goto a
	}
	h = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = jQ
	jR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = jR
	jS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[144])))
	jU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[206])))
	jV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[487])))
	jW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[488])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = jW
	bH = Fn6299(m, b+28, b+288, jT, jU, jV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[489]))) = bH
	if bH == 0 {
		goto a
	}
	ag = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[490])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[491])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[144])))
	j1 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[397])))
	j2 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[492])))
	bI = Fn6299(m, b+24, b+288, j0, j1, j2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[493]))) = bI
	if bI == 0 {
		goto a
	}
	ah = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[494])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[144])))
	j7 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[206])))
	j8 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[495])))
	bJ = Fn6299(m, b+20, b+288, j6, j7, j8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[496]))) = bJ
	if bJ == 0 {
		goto a
	}
	U = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[497])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ka
	kb = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[498])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = kb
	kc = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[499])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[144])))
	ke = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[206])))
	kf = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[500])))
	bK = Fn6299(m, b+16, b+288, kd, ke, kf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[501]))) = bK
	if bK == 0 {
		goto a
	}
	ai = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = kh
	ki = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[502])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[144])))
	kk = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[503])))
	kl = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[504])))
	bL = Fn6299(m, b+12, b+288, kj, kk, kl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[505]))) = bL
	if bL == 0 {
		goto a
	}
	aj = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = km
	kn = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[506])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[144])))
	kq = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[206])))
	kr = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[507])))
	bM = Fn6299(m, b+8, b+288, kp, kq, kr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[508]))) = bM
	if bM == 0 {
		goto a
	}
	ak = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[509])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[510])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[144])))
	kw = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[206])))
	kx = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[511])))
	bN = Fn6299(m, b+4, b+288, kv, kw, kx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[512]))) = bN
	if bN == 0 {
		goto a
	}
	V = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[513])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[514])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = kA
	kB = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[515])))
	*(*int32)(unsafe.Add(a, uint32(b))) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[144])))
	kD = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[206])))
	kE = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[516])))
	bO = Fn6299(m, b, b+288, kC, kD, kE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[517]))) = bO
	if bO == 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		az = 0
		goto b
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	aA = 0
	if bQ == aA {
		bT = aA
		goto c
	}
	az = aA
b:
	m.G0 = b + 352
	return az
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	az = bT
	goto b
a:
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		az = aC
		goto b
	}
	aB = -1
	bS = bR + aB
	*(*int32)(unsafe.Add(a, uint32(c))) = bS
	if bS != 0 {
		az = aB
		goto b
	}
	bT = aB
	goto c
}
func Fn9151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ih, b, cq, ii, bH, dg, cr, dh, cs, di, ct, dj, cu, dk, ij, ik int32
	var cv, dl, cw, dm, cx, dn, cy, do, bI, il, im, in, io, ip, dp, dq int32
	var cz, dr, cA, iq, ds, dt, cB, aF, aG, ir, is, it, iu, du, dv, g int32
	var dw, aS, iv, k, iw, ix, aT, aU, dx, dy, cC, cD, dz, dA, G, bJ int32
	var ac, bK, o, dB, dC, dD, dE, dF, dG, iy, iz, dH, dI, bL, dJ, iA int32
	var dK, cE, dL, dM, aV, iB, iC, iD, iE, cF, dN, dO, dP, iF, iG, iH int32
	var bM, dQ, cG, dR, dS, dT, cH, aW, aX, dU, dV, x, dW, dX, iI, cI int32
	var ad, aY, dY, iJ, iK, bN, dZ, d0, d1, d2, d3, aZ, a0, d4, H, c int32
	var e, d5, d6, iL, iM, d, d7, d8, d9, ea, eb, ec, iN, ed, iO, ee int32
	var iP, iQ, ae, ef, eg, eh, ei, ej, ek, el, em, iR, en, iS, eo, iT int32
	var iU, C, cJ, cK, cL, ep, eq, er, es, iV, iW, iX, iY, h, et, eu int32
	var ev, ew, iZ, bO, i0, i1, i2, ex, i3, ey, ez, i4, i5, i6, i7, eA int32
	var eB, i8, eC, eD, i9, eE, ja, eF, jb, eG, jc, jd, je, jf, jg, jh int32
	var ji, jj, jk, jl, cM, jm, eH, jn, eI, eJ, eK, jo, eL, eM, jp, jq int32
	var eN, jr, eO, eP, js, jt, eQ, ju, eR, eS, jv, jw, eT, eU, jx, eV int32
	var jy, eW, jz, eX, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, D, jK int32
	var eY, jL, eZ, jM, jN, af, e0, e1, e2, e3, jO, e4, jP, e5, jQ, jR int32
	var E, e6, e7, e8, e9, jS, jT, jU, jV, y, fa, fb, fc, jW, jX, cN int32
	var cO, fd, fe, ff, fg, aH, fh, a1, fi, l, fj, fk, fl, fm, fn, jY int32
	var jZ, fo, fp, bP, fq, j0, fr, cP, fs, ft, a2, j1, j2, j3, j4, cQ int32
	var fu, fv, fw, j5, j6, j7, bQ, fx, cR, fy, cS, fz, fA, a3, a4, fB int32
	var fC, z, fD, fE, j8, cT, ag, a5, fF, j9, ka, fG, fH, fI, fJ, fK int32
	var ah, ai, fL, fM, fN, fO, fP, fQ, fR, fS, q, j, f, fT, bR, kb int32
	var kc, i, fU, fV, fW, fX, kd, fY, ke, fZ, kf, kg, aj, f0, p, f1 int32
	var f2, f3, cU, bS, f4, f5, kh, ki, kj, kk, f6, f7, bT, kl, f8, km int32
	var kn, f9, ko, ga, kp, gb, kq, kr, ak, cV, F, gc, gd, ge, gf, gg int32
	var cW, bU, gh, gi, bV, ks, gj, kt, ku, gk, gl, gm, gn, kv, gp, gq int32
	var kw, kx, ky, gr, bW, bX, bY, bZ, b0, b1, gs, cX, a6, kz, cY, cZ int32
	var b2, gt, I, kA, kB, a7, a8, gu, gv, c0, c1, gw, gx, b3, J, al int32
	var b4, n, gy, gz, gA, gB, gC, gD, c2, gE, gF, kC, kD, gG, gH, b5 int32
	var gI, kE, gJ, c3, gK, gL, a9, kF, kG, kH, kI, c4, gM, gN, gO, kJ int32
	var kK, kL, b6, gP, c5, gQ, gR, c6, gS, ba, bb, gT, gU, A, gV, gW int32
	var kM, c7, am, bc, gX, kN, kO, gY, gZ, g0, g1, g2, an, ao, g3, g4 int32
	var g5, g6, g7, g8, g9, kP, ha, hb, kQ, kR, kS, bd, be, bf, c8, hc int32
	var hd, he, hf, hg, r, s, t, u, v, w, hh, hi, hj, hk, kT, hl int32
	var hm, kU, kV, kW, aI, c9, da, db, hn, ho, hp, hq, hr, hs, ht, hu int32
	var hv, hw, hx, hy, hz, hA, b7, b8, b9, ca, cb, cc, bg, cd, ce, hB int32
	var hC, cf, ap, aq, ar, as, at, au, av, aw, ax, dc, hD, hE, K, L int32
	var N, O, P, Q, R, S, T, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var hF, hG, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, hH, hI, by, bz, bA, bB, ay, cg, bC, bD, hJ, hK, hL int32
	var dd, U, V, W, X, Y, Z, aa, hM, hN, az, aA, aB, aC, aD, aE int32
	var hO, hP, hQ, hR, hS, hT, hU, hV, B, ab, ch, hW, hX, ci, hY, hZ int32
	var cj, h0, h1, ck, h2, h3, bE, cl, kX, kY, kZ, cm, h4, h5, cn, h6 int32
	var h7, co, h8, h9, cp, ia, ib, ic, bF, bG int32
	var id, k0, k1 int64
	var k2, k3, ie, de, k4, ig, df, k5 float64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = in, iE, iH, jk, jI, j4, j7, ky, kI, kL, kS, kW, kZ
	ih = m.G0
	b = ih - 288
	m.G0 = b
	id = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = id
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = id
	cq = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[518])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ii
	k0 = *(*int64)(unsafe.Add(a, uint32(cq)+uint32(_consts[519])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(cq)+uint32(_consts[520])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = k1
	if l3 == 0 {
		goto aa
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bH < 0 {
		goto j
	}
	if bH == 0 {
		goto aa
	}
	dg = l1 + l2<<2
	switch l2 {
	case 0:
		goto a7
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto ad
	case 4:
		goto a8
	default:
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(b+192))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 4
	bI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bI + 55247
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bI + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bI + 24961
	il = m.G10
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_Format(m, im, bI+94797, b+176)
	a = m.M
k:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if cn == 0 {
		goto z
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < h6 {
		goto z
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = h7
	if h7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
z:
	co = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if co == 0 {
		goto A
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < h8 {
		goto A
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = h9
	if h9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
A:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if cp == 0 {
		goto B
	}
	ia = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ia {
		goto B
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = ib
	if ib != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
B:
	ic = m.G1
	Fn9023(m, ic+55227, 188, ic+2340)
	a = m.M
	bF = b
	bG = 0
l:
	m.G0 = bF + 288
	return bG
j:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if cm == 0 {
		goto k
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < h4 {
		goto k
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = h5
	if h5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	goto k
d:
	*(*int32)(unsafe.Add(a, uint32(b+224))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 4
	cl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cl + 55247
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cl + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cl + 24961
	kX = m.G10
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	kZ = m.Env.PyErr_Format(m, kY, cl+94797, b+208)
	a = m.M
	goto j
ba:
	bE = aG + 2
	goto d
bb:
	bE = aG + 3
	goto d
m:
	g = *(*int32)(unsafe.Add(a, uint32(b)+284))
	dw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dw {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dw + 1
bc:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+280))
	iv = *(*int32)(unsafe.Add(a, uint32(b)+276))
	k = *(*int32)(unsafe.Add(a, uint32(b)+272))
	iw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ix = m.G21
	if iw == ix {
		goto bd
	}
	G = 0
	bJ = b + 244
	ac = g
	bK = -2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = iv
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = G
	o = Fn9033(m, ac, bJ, bK)
	a = m.M
	if G == 0 {
		goto D
	}
	dB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dB {
		goto D
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dC
	if dC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
D:
	dD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dD {
		goto ae
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dE
	if dE != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ae:
	if o != 0 {
		goto be
	}
	dF = m.G1
	Fn9023(m, dF+55227, 189, dF+2340)
	a = m.M
	B = b
	ab = 0
n:
	ch = *(*int32)(unsafe.Add(a, uint32(B)+272))
	if ch == 0 {
		goto E
	}
	hW = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < hW {
		goto E
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = hX
	if hX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
E:
	ci = *(*int32)(unsafe.Add(a, uint32(B)+276))
	if ci == 0 {
		goto F
	}
	hY = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < hY {
		goto F
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = hZ
	if hZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
F:
	cj = *(*int32)(unsafe.Add(a, uint32(B)+280))
	if cj == 0 {
		goto G
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < h0 {
		goto G
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = h1
	if h1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
G:
	ck = *(*int32)(unsafe.Add(a, uint32(B)+284))
	if ck == 0 {
		bF = B
		bG = ab
		goto l
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < h2 {
		bF = B
		bG = ab
		goto l
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = h3
	if h3 != 0 {
		bF = B
		bG = ab
		goto l
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	bF = B
	bG = ab
	goto l
af:
	dp = 0
	dq = (dp - l2) & 3
	if dq == dp {
		cB = l2
		goto bf
	}
	cz = b + 272 + l2<<2
	dr = dq
	cA = l2
bg:
	iq = *(*int32)(unsafe.Add(a, uint32(cz)))
	if iq == 0 {
		bE = cA
		goto d
	}
	ds = cA + 1
	dt = dr + -1
	if dt != 0 {
		cz = cz + 4
		dr = dt
		cA = ds
		goto bg
	}
	cB = ds
bf:
	if uint32(l2+-1) < 3 {
		goto m
	}
	aF = b + 272 + cB<<2
	aG = cB
bh:
	ir = *(*int32)(unsafe.Add(a, uint32(aF)))
	if ir == 0 {
		bE = aG
		goto d
	}
	is = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	if is != 0 {
		goto bi
	}
	bE = aG + 1
	goto d
a7:
	io = m.G1
	ip = Fn9127(m, l3, dg, b+240, b+272, l2, bH, io+55247)
	a = m.M
	if ip < 0 {
		goto j
	}
	goto af
aa:
	if l2 != 4 {
		goto a9
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l1)))
	dl = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < dl {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = dl + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < dm {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = dm + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < dn {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = dn + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	do = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < do {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = do + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cy
	goto m
ab:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)))
	dk = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < dk {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = dk + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cu
	ij = m.G1
	ik = Fn9127(m, l3, dg, b+240, b+272, l2, bH, ij+55247)
	a = m.M
	if ik < 0 {
		goto j
	}
	if 3 < uint32(l2) {
		goto m
	}
	goto af
ac:
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < dj {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = dj + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ct
	goto ab
ad:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	di = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < di {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = di + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cs
	goto ac
a8:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < dh {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = dh + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cr
	goto ad
bi:
	it = *(*int32)(unsafe.Add(a, uint32(aF+8)))
	if it == 0 {
		goto ba
	}
	iu = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	if iu == 0 {
		goto bb
	}
	du = 4
	dv = aG + du
	if dv != du {
		aF = aF + 16
		aG = dv
		goto bh
	}
	goto m
bd:
	aT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dx {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dx + 1
br:
	dy = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dy {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dy + 1
bs:
	cC = 2
	cD = b + 240
	dz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dz {
		G = aU
		bJ = cD
		ac = aT
		bK = cC
		goto C
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dA
	if dA != 0 {
		G = aU
		bJ = cD
		ac = aT
		bK = cC
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	G = aU
	bJ = cD
	ac = aT
	bK = cC
	goto C
be:
	dG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	iy = m.G31
	if dG == iy {
		goto bt
	}
	iz = m.G30
	if dG != iz {
		goto bu
	}
	dH = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if dH != 2 {
		aV = dH
		goto ag
	}
	dI = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < dJ {
		dK = dI
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = dJ + 1
	iA = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dK = iA
bv:
	cE = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(cE)))
	if dL <= 1073741823 {
		dS = dL
		dT = bL
		cH = cE
		goto ah
	}
	aW = bL
	aX = cE
ai:
	dU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dU {
		aZ = aW
		a0 = aX
		goto o
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dV
	if dV == 0 {
		d1 = aW
		d2 = aX
		d3 = o
		goto aj
	}
	aZ = aW
	a0 = aX
o:
	d4 = b + 244
	H = 0
	c = aZ
	e = a0
H:
	d5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d5 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d5 + 1
bw:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = d6
	iL = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[521])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = e
	d = m.Env.PyObject_VectorcallMethod(m, iM, b+240, int32(-2147483647), d6)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d7 {
		goto ak
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d8
	if d8 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	if d != 0 {
		goto bx
	}
	d9 = 0
	r = 190
	s = e
	t = H
	u = c
	v = d9
	w = d9
a:
	hh = m.G1
	Fn9023(m, hh+55227, r, hh+2340)
	a = m.M
	U = s
	V = b
	W = t
	X = u
	Y = 0
	Z = v
	aa = w
e:
	hM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hM {
		az = U
		aA = V
		aB = W
		aC = Y
		aD = Z
		aE = aa
		goto I
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hN
	if hN != 0 {
		az = U
		aA = V
		aB = W
		aC = Y
		aD = Z
		aE = aa
		goto I
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	az = U
	aA = V
	aB = W
	aC = Y
	aD = Z
	aE = aa
I:
	if az == 0 {
		goto J
	}
	hO = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hO {
		goto J
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hP
	if hP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
J:
	if aE == 0 {
		goto K
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hQ {
		goto K
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hR
	if hR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
K:
	if aD == 0 {
		goto L
	}
	hS = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hS {
		goto L
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hT
	if hT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
L:
	if aB == 0 {
		B = aA
		ab = aC
		goto n
	}
	hU = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hU {
		B = aA
		ab = aC
		goto n
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hV
	if hV != 0 {
		B = aA
		ab = aC
		goto n
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	B = aA
	ab = aC
	goto n
p:
	if ay == 0 {
		goto M
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hJ {
		goto M
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hK
	if hK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
M:
	hL = m.G1
	Fn9023(m, hL+55227, cg, hL+2340)
	a = m.M
	dd = 0
	if bB == dd {
		az = by
		aA = bz
		aB = bA
		aC = dd
		aD = bC
		aE = bD
		goto I
	}
	U = by
	V = bz
	W = bA
	X = bB
	Y = dd
	Z = bC
	aa = bD
	goto e
N:
	hH = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hH {
		by = bq
		bz = br
		bA = bs
		bB = bt
		ay = bu
		cg = bv
		bC = bw
		bD = bx
		goto p
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = hI
	if hI != 0 {
		by = bq
		bz = br
		bA = bs
		bB = bt
		ay = bu
		cg = bv
		bC = bw
		bD = bx
		goto p
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	by = bq
	bz = br
	bA = bs
	bB = bt
	ay = bu
	cg = bv
	bC = bw
	bD = bx
	goto p
q:
	if bh == 0 {
		by = bi
		bz = b
		bA = bj
		bB = bk
		ay = bl
		cg = bm
		bC = bn
		bD = bo
		goto p
	}
	bp = bh
	bq = bi
	br = b
	bs = bj
	bt = bk
	bu = bl
	bv = bm
	bw = bn
	bx = bo
	goto N
r:
	hF = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hF {
		bh = aJ
		bi = aK
		bj = aL
		bk = aM
		bl = aN
		bm = aP
		bn = aQ
		bo = aR
		goto q
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hG
	if hG != 0 {
		bh = aJ
		bi = aK
		bj = aL
		bk = aM
		bl = aN
		bm = aP
		bn = aQ
		bo = aR
		goto q
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	bh = aJ
	bi = aK
	bj = aL
	bk = aM
	bl = aN
	bm = aP
	bn = aQ
	bo = aR
	goto q
c:
	if Q == 0 {
		bh = K
		bi = L
		bj = N
		bk = O
		bl = P
		bm = R
		bn = S
		bo = T
		goto q
	}
	aJ = K
	aK = L
	aL = N
	aM = O
	aN = P
	aO = Q
	aP = R
	aQ = S
	aR = T
	goto r
f:
	dc = 0
	hD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hD {
		K = aq
		L = ar
		N = as
		O = at
		P = dc
		Q = au
		R = av
		S = aw
		T = ax
		goto c
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hE
	if hE != 0 {
		K = aq
		L = ar
		N = as
		O = at
		P = dc
		Q = au
		R = av
		S = aw
		T = ax
		goto c
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	K = aq
	L = ar
	N = as
	O = at
	P = dc
	Q = au
	R = av
	S = aw
	T = ax
	goto c
O:
	hB = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hB {
		goto al
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = hC
	if hC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
al:
	cf = 0
	if b7 == cf {
		K = b8
		L = b9
		N = ca
		O = cb
		P = cf
		Q = cc
		R = cd
		S = cf
		T = ce
		goto c
	}
	ap = b7
	aq = b8
	ar = b9
	as = ca
	at = cb
	au = cc
	av = cd
	aw = cf
	ax = ce
	goto f
am:
	hA = 0
	b7 = ht
	b8 = hA
	b9 = hu
	ca = hv
	cb = hw
	cc = hA
	bg = hx
	cd = hy
	ce = hz
	goto O
an:
	ht = 0
	hu = hn
	hv = ho
	hw = hp
	hx = hq
	hy = hr
	hz = hs
	goto am
P:
	db = 0
	hn = db
	ho = db
	hp = c9
	hq = o
	hr = da
	hs = db
	goto an
ao:
	hj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hj {
		goto ap
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hk
	if hk != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ap:
	kT = Fn9134(m)
	a = m.M
	if kT != 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hi
	hl = m.G1
	if ad != 0 {
		goto bz
	}
	hm = 24961
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hl + hm
	kU = m.G24
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = m.Env.PyErr_Format(m, kV, hl+48057, b+160)
	a = m.M
by:
	aI = 0
	K = aI
	L = aI
	N = aI
	O = aI
	P = 0
	Q = ad
	R = 189
	S = aI
	T = aI
	goto c
aj:
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
	aZ = d1
	a0 = d2
	goto o
bB:
	dW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dW {
		goto aq
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dX
	if dX != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aq:
	iI = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(iI)+112))
	ad = m.T0[cI].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if ad != 0 {
		goto bC
	}
	hi = 0
	goto ao
ar:
	c9 = 0
	da = 189
	goto P
bu:
	x = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if x != 0 {
		goto bB
	}
	goto ar
ah:
	*(*int32)(unsafe.Add(a, uint32(cH))) = dS + 1
	aW = dT
	aX = cH
	goto ai
bD:
	bM = *(*int32)(unsafe.Add(a, uint32(o)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dQ {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = dQ + 1
bE:
	cG = *(*int32)(unsafe.Add(a, uint32(o)+20))
	dR = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741824 <= dR {
		aW = bM
		aX = cG
		goto ai
	}
	dS = dR
	dT = bM
	cH = cG
	goto ah
ag:
	if aV < 3 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	iB = m.G1
	iC = m.G24
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_Format(m, iD, iB+94881, b+128)
	a = m.M
	goto ar
bt:
	dM = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if dM == 2 {
		goto bD
	}
	aV = dM
	goto ag
bF:
	cF = 0
	dN = 189
	if aV < cF {
		c9 = cF
		da = dN
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aV
	dO = m.G1
	if aV == 1 {
		goto bG
	}
	dP = 24961
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dO + dP
	iF = m.G24
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_Format(m, iG, dO+48057, b+144)
	a = m.M
	c9 = cF
	da = dN
	goto P
bG:
	dP = 95378
	goto bH
bC:
	aY = m.T0[cI].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if aY == 0 {
		hi = 1
		goto ao
	}
	dY = 0
	iJ = m.T0[cI].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	iK = Fn9137(m, iJ)
	a = m.M
	if !(dY <= iK) {
		bN = 0
		ap = aY
		aq = x
		ar = bN
		as = dY
		at = bN
		au = ad
		av = 189
		aw = bN
		ax = bN
		goto f
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dZ {
		aZ = ad
		a0 = aY
		goto o
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d0
	if d0 != 0 {
		aZ = ad
		a0 = aY
		goto o
	}
	d1 = ad
	d2 = aY
	d3 = x
	goto aj
as:
	hg = 0
	K = hc
	L = e
	N = d
	O = c
	P = hd
	Q = he
	R = hf
	S = hg
	T = hg
	goto c
g:
	c8 = 0
	ap = bd
	aq = be
	ar = e
	as = d
	at = c
	au = c8
	av = bf
	aw = c8
	ax = c8
	goto f
bI:
	g8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < g8 {
		goto at
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = g9
	if g9 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
at:
	kP = Fn9134(m)
	a = m.M
	if kP != 0 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g7
	ha = m.G1
	if am != 0 {
		goto bK
	}
	hb = 24961
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ha + hb
	kQ = m.G24
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kS = m.Env.PyErr_Format(m, kR, ha+48057, b+32)
	a = m.M
bJ:
	hc = 0
	hd = 0
	he = am
	hf = 191
	goto as
bx:
	ea = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ea {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ea + 1
bM:
	if H == 0 {
		goto Q
	}
	eb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eb {
		goto Q
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ec
	if ec != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Q:
	iN = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[522])))
	iO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(iO)+72))
	if ee == 0 {
		goto bN
	}
	iP = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, k, ed)
	a = m.M
	ae = iP
bO:
	ef = 190
	eg = 0
	if ae != 0 {
		goto bP
	}
	hn = e
	ho = d
	hp = c
	hq = d
	hr = ef
	hs = eg
	goto an
bN:
	iQ = m.Env.PyObject_GetAttr(m, k, ed)
	a = m.M
	ae = iQ
	goto bO
bP:
	eh = m.Env.PySequence_Contains(m, ae, d)
	a = m.M
	if !(0 <= eh) {
		ht = ae
		hu = e
		hv = d
		hw = c
		hx = d
		hy = ef
		hz = eg
		goto am
	}
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ei {
		goto au
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ej
	if ej != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
au:
	ek = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ek {
		goto av
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = el
	if el != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
av:
	if eh != 1 {
		goto bQ
	}
	em = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < em {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = em + 1
bR:
	iR = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[522])))
	iS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(iS)+72))
	if eo == 0 {
		goto bS
	}
	iT = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, k, en)
	a = m.M
	C = iT
bT:
	cJ = 191
	cK = 0
	if C != 0 {
		goto bU
	}
	cL = 0
	aJ = cL
	aK = e
	aL = d
	aM = c
	aN = cL
	aO = g
	aP = cJ
	aQ = cL
	aR = cK
	goto r
bV:
	gF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	kC = m.G31
	if gF == kC {
		goto bW
	}
	kD = m.G30
	if gF != kD {
		goto bX
	}
	gG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if gG != 2 {
		a9 = gG
		goto aw
	}
	gH = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(gH)))
	gI = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gI {
		gJ = gH
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = gI + 1
	kE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	gJ = kE
bY:
	c3 = *(*int32)(unsafe.Add(a, uint32(gJ)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(c3)))
	if gK <= 1073741823 {
		gR = gK
		c6 = c3
		gS = b5
		goto ax
	}
	ba = c3
	bb = b5
ay:
	gT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gT {
		an = ba
		ao = bb
		goto s
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gU
	if gU == 0 {
		g0 = n
		g1 = ba
		g2 = bb
		goto az
	}
	an = ba
	ao = bb
s:
	g3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g3 {
		goto aA
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g4
	if g4 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	g5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g5 {
		H = d
		c = ao
		e = an
		goto H
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = g6
	if g6 != 0 {
		H = d
		c = ao
		e = an
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	H = d
	c = ao
	e = an
	goto H
R:
	gE = 0
	r = c2
	s = e
	t = d
	u = c
	v = gE
	w = gE
	goto a
h:
	kA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kB = m.G21
	if kA == kB {
		goto bZ
	}
	b3 = -2147483647
	J = 0
	al = g
	b4 = d4
S:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = J
	n = Fn9033(m, al, b4, b3)
	a = m.M
	if J == 0 {
		goto T
	}
	gy = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gy {
		goto T
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gz
	if gz != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
T:
	gA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gA {
		goto aB
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gB
	if gB != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aB:
	gC = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gC {
		goto aC
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gD
	if gD != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aC:
	if n != 0 {
		goto bV
	}
	c2 = 191
	goto R
aD:
	if 1073741823 < cZ {
		I = b2
		goto h
	}
	gt = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gt
	if gt != 0 {
		I = b2
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	I = b2
	goto h
aE:
	*(*int32)(unsafe.Add(a, uint32(h))) = cY
	cZ = cY
	b2 = h
	goto aD
i:
	kz = *(*int32)(unsafe.Add(a, uint32(h)))
	cZ = kz
	b2 = a6
	goto aD
U:
	*(*int32)(unsafe.Add(a, uint32(c))) = cX + 1
	a6 = c
	goto i
t:
	gs = 0
	aJ = gs
	aK = e
	aL = d
	aM = c
	aN = h
	aO = g
	aP = cJ
	aQ = gs
	aR = cK
	goto r
bQ:
	jK = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[523])))
	jL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(jL)+72))
	if eZ == 0 {
		goto b0
	}
	jM = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, k, eY)
	a = m.M
	af = jM
b1:
	if af != 0 {
		goto b2
	}
	c2 = 193
	goto R
bS:
	iU = m.Env.PyObject_GetAttr(m, k, en)
	a = m.M
	C = iU
	goto bT
bU:
	ep = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+52))
	er = *(*int32)(unsafe.Add(a, uint32(ep)+56))
	if er == 0 {
		goto aF
	}
	es = *(*int32)(unsafe.Add(a, uint32(er)+4))
	if es == 0 {
		goto aF
	}
	iV = m.T0[es].(func(*base.Module, int32, int32) int32)(m, C, d)
	a = m.M
	h = iV
aG:
	if h != 0 {
		goto b3
	}
	et = 0
	aJ = C
	aK = e
	aL = d
	aM = c
	aN = et
	aO = g
	aP = cJ
	aQ = et
	aR = cK
	goto r
aF:
	if eq == 0 {
		goto b4
	}
	iW = *(*int32)(unsafe.Add(a, uint32(eq)+12))
	if iW != 0 {
		iX = Fn9139(m, C, d)
		a = m.M
		h = iX
		goto aG
	}
b4:
	iY = Fn9140(m, C, d)
	a = m.M
	h = iY
	goto aG
b3:
	eu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eu {
		goto aH
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ev
	if ev != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aH:
	ew = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iZ = m.G33
	if ew != iZ {
		goto b5
	}
	bO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i0 = m.G33
	if bO != i0 {
		goto b6
	}
	k2 = *(*float64)(unsafe.Add(a, uint32(h)+8))
	k3 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	i1 = m.Env.PyFloat_FromDouble(m, base.F64_add(k2, k3))
	a = m.M
	D = i1
b:
	if D != 0 {
		a6 = D
		goto i
	}
	hc = 0
	hd = h
	he = g
	hf = 191
	goto as
b5:
	jl = m.G34
	if ew != jl {
		goto b7
	}
	cM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jm = m.G34
	if cM != jm {
		goto b8
	}
	eH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(eH) {
		goto b9
	}
	jn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eI = jn * (1 - eH&3)
	if eI != 0 {
		goto ca
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if eJ <= 1073741823 {
		goto cb
	}
	I = h
	goto h
b6:
	i2 = m.G34
	if bO != i2 {
		goto cc
	}
	ex = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 15 < uint32(ex) {
		goto cd
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ey = i3 * (1 - ex&3)
	if ey != 0 {
		goto ce
	}
	ez = *(*int32)(unsafe.Add(a, uint32(c)))
	if ez < 1073741824 {
		cX = ez
		goto U
	}
	a6 = c
	goto i
cc:
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+87)))
	if i6&1 == 0 {
		goto V
	}
	i7 = m.G33
	eA = *(*int32)(unsafe.Add(a, uint32(i7)+48))
	if eA == 0 {
		goto V
	}
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	if eB == 0 {
		goto V
	}
	i8 = m.T0[eB].(func(*base.Module, int32, int32) int32)(m, c, h)
	a = m.M
	D = i8
	goto b
W:
	k4 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	i5 = m.Env.PyFloat_FromDouble(m, base.F64_add(de, k4))
	a = m.M
	D = i5
	goto b
ce:
	de = base.F64_convert_i32_s(ey)
	goto W
cd:
	ie = m.Env.PyLong_AsDouble(m, h)
	a = m.M
	if base.F64_ne(ie, float64(-1)) != 0 {
		de = ie
		goto W
	}
	i4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i4 == 0 {
		de = float64(-1)
		goto W
	}
	goto t
V:
	eC = *(*int32)(unsafe.Add(a, uint32(bO)+48))
	if eC == 0 {
		goto u
	}
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	if eD == 0 {
		goto u
	}
	i9 = m.G38
	eE = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, c, h)
	a = m.M
	if i9 != eE {
		D = eE
		goto b
	}
	ja = m.G38
	eF = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < eF {
		goto u
	}
	jb = m.G38
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(jb))) = eG
	if eG != 0 {
		goto u
	}
	jc = m.G38
	m.Env.X_Py_Dealloc(m, jc)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 43
	jd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	je = *(*int32)(unsafe.Add(a, uint32(jd)+12))
	jf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jg
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = je
	jh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 240
	ji = m.G10
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = m.Env.PyErr_Format(m, jj, jh+95158, b+48)
	a = m.M
	goto t
b7:
	jJ = m.Env.PyNumber_Add(m, c, h)
	a = m.M
	D = jJ
	goto b
X:
	eT = *(*int32)(unsafe.Add(a, uint32(cM)+48))
	if eT == 0 {
		goto v
	}
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	if eU == 0 {
		goto v
	}
	jx = m.G38
	eV = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, c, h)
	a = m.M
	if jx != eV {
		D = eV
		goto b
	}
	jy = m.G38
	eW = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < eW {
		goto v
	}
	jz = m.G38
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(jz))) = eX
	if eX != 0 {
		goto v
	}
	jA = m.G38
	m.Env.X_Py_Dealloc(m, jA)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 43
	jB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+12))
	jD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jE
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jC
	jF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 240
	jG = m.G10
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = m.Env.PyErr_Format(m, jH, jF+95158, b+64)
	a = m.M
	goto t
b8:
	jt = m.G33
	if cM != jt {
		goto X
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(eQ) {
		goto cf
	}
	ju = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eR = ju * (1 - eQ&3)
	if eR != 0 {
		goto cg
	}
	eS = *(*int32)(unsafe.Add(a, uint32(h)))
	if eS <= 1073741823 {
		goto ch
	}
	I = h
	goto h
aI:
	jr = m.G34
	eO = *(*int32)(unsafe.Add(a, uint32(jr)+48))
	if eO == 0 {
		goto X
	}
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	if eP == 0 {
		goto X
	}
	js = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, c, h)
	a = m.M
	D = js
	goto b
b9:
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if jq&1 == 0 {
		goto aI
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c)))
	if eN < 1073741824 {
		cX = eN
		goto U
	}
	a6 = c
	goto i
ca:
	eK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 15 < uint32(eK) {
		goto aI
	}
	jo = *(*int32)(unsafe.Add(a, uint32(h)+12))
	eL = jo * (1 - eK&3)
	if eL != 0 {
		goto ci
	}
	eM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= eM {
		a6 = c
		goto i
	}
	cX = eM
	goto U
cb:
	cY = eJ + 1
	goto aE
ci:
	jp = m.Env.PyLong_FromSsize_t(m, eL+eI)
	a = m.M
	D = jp
	goto b
Y:
	k5 = *(*float64)(unsafe.Add(a, uint32(h)+8))
	jw = m.Env.PyFloat_FromDouble(m, base.F64_add(df, k5))
	a = m.M
	D = jw
	goto b
cg:
	df = base.F64_convert_i32_s(eR)
	goto Y
cf:
	ig = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(ig, float64(-1)) != 0 {
		df = ig
		goto Y
	}
	jv = m.Env.PyErr_Occurred(m)
	a = m.M
	if jv == 0 {
		df = float64(-1)
		goto Y
	}
	goto t
ch:
	cY = eS + 1
	goto aE
b0:
	jN = m.Env.PyObject_GetAttr(m, k, eY)
	a = m.M
	af = jN
	goto b1
b2:
	e0 = 0
	e1 = m.Env.PySequence_Contains(m, af, e)
	a = m.M
	if !(e0 <= e1) {
		bd = af
		be = e0
		bf = 193
		goto g
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < e2 {
		goto aJ
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = e3
	if e3 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aJ:
	if e1 != 1 {
		goto cj
	}
	jO = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[523])))
	jP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(jP)+72))
	if e5 == 0 {
		goto ck
	}
	jQ = m.T0[e5].(func(*base.Module, int32, int32) int32)(m, k, e4)
	a = m.M
	E = jQ
cl:
	if E != 0 {
		goto cm
	}
	c2 = 194
	goto R
w:
	bp = bW
	bq = bX
	br = b
	bs = d
	bt = bY
	bu = bZ
	bv = b0
	bw = 0
	bx = b1
	goto N
aK:
	gm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gm {
		goto aL
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gn
	if gn != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aL:
	kv = Fn9134(m)
	a = m.M
	if kv != 0 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gl
	gp = m.G1
	if ag != 0 {
		goto co
	}
	gq = 24961
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gp + gq
	kw = m.G24
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = m.Env.PyErr_Format(m, kx, gp+48057, b+112)
	a = m.M
cn:
	gr = 0
	K = gr
	L = e
	N = d
	O = c
	P = 0
	Q = ag
	R = 195
	S = gr
	T = y
	goto c
x:
	fT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fT {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = fT + 1
cq:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bR
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[521])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = q
	i = m.Env.PyObject_VectorcallMethod(m, kc, b+240, int32(-2147483647), bR)
	a = m.M
	fU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fU {
		goto aM
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fV
	if fV != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aM:
	if i != 0 {
		goto cr
	}
	r = 198
	s = q
	t = d
	u = j
	v = bR
	w = f
	goto a
cj:
	fP = m.G5
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < fQ {
		fS = fP
		goto cs
	}
	fR = m.G5
	*(*int32)(unsafe.Add(a, uint32(fR))) = fQ + 1
	fS = fR
cs:
	q = e
	j = c
	f = fS
	goto x
ck:
	jR = m.Env.PyObject_GetAttr(m, k, e4)
	a = m.M
	E = jR
	goto cl
cm:
	e6 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+52))
	e8 = *(*int32)(unsafe.Add(a, uint32(e6)+56))
	if e8 == 0 {
		goto aN
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	if e9 == 0 {
		goto aN
	}
	jS = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, E, e)
	a = m.M
	y = jS
aO:
	if y != 0 {
		goto ct
	}
	bd = E
	be = 0
	bf = 194
	goto g
aN:
	if e7 == 0 {
		goto cu
	}
	jT = *(*int32)(unsafe.Add(a, uint32(e7)+12))
	if jT != 0 {
		jU = Fn9139(m, E, e)
		a = m.M
		y = jU
		goto aO
	}
cu:
	jV = Fn9140(m, E, e)
	a = m.M
	y = jV
	goto aO
ct:
	fa = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fa {
		goto aP
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fb
	if fb != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aP:
	fc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fc {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fc + 1
cv:
	jW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jX = m.G21
	if jW == jX {
		goto cw
	}
	aH = 0
	fh = -2147483647
	a1 = g
	fi = d4
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aH
	l = Fn9033(m, a1, fi, fh)
	a = m.M
	if aH == 0 {
		goto Z
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fj {
		goto Z
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fk
	if fk != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
Z:
	fl = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fl {
		goto aQ
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fm
	if fm != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aQ:
	if l != 0 {
		goto cy
	}
	r = 195
	s = e
	t = d
	u = c
	v = 0
	w = y
	goto a
cw:
	cN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < fd {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = fd + 1
cz:
	fe = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < fe {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = fe + 1
cA:
	ff = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ff {
		goto aR
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fg
	if fg != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aR:
	aH = cO
	fh = 2
	a1 = cN
	fi = b + 240
	goto cx
cy:
	fn = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jY = m.G31
	if fn == jY {
		goto cB
	}
	jZ = m.G30
	if fn != jZ {
		goto cC
	}
	fo = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if fo != 2 {
		a2 = fo
		goto aS
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < fq {
		fr = fp
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = fq + 1
	j0 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fr = j0
cD:
	cP = *(*int32)(unsafe.Add(a, uint32(fr)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(cP)))
	if fs <= 1073741823 {
		cS = cP
		fz = fs
		fA = bP
		goto aT
	}
	a3 = cP
	a4 = bP
aU:
	fB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fB {
		ah = a3
		ai = a4
		goto y
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fC
	if fC == 0 {
		fI = a3
		fJ = l
		fK = a4
		goto aV
	}
	ah = a3
	ai = a4
y:
	fL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fL {
		goto aW
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fM
	if fM != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aW:
	fN = *(*int32)(unsafe.Add(a, uint32(e)))
	if fN <= 1073741823 {
		goto cE
	}
	q = ah
	j = ai
	f = y
	goto x
aV:
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
	ah = fI
	ai = fK
	goto y
cF:
	fD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fD {
		goto aX
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fE
	if fE != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aX:
	j8 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(j8)+112))
	ag = m.T0[cT].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if ag != 0 {
		goto cG
	}
	gl = 0
	goto aK
aY:
	bW = l
	bX = e
	bY = c
	bZ = 0
	b0 = 195
	b1 = y
	goto w
cC:
	z = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if z != 0 {
		goto cF
	}
	goto aY
aT:
	*(*int32)(unsafe.Add(a, uint32(cS))) = fz + 1
	a3 = cS
	a4 = fA
	goto aU
cH:
	bQ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	fx = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fx {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fx + 1
cI:
	cR = *(*int32)(unsafe.Add(a, uint32(l)+20))
	fy = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741824 <= fy {
		a3 = cR
		a4 = bQ
		goto aU
	}
	cS = cR
	fz = fy
	fA = bQ
	goto aT
aS:
	if a2 < 3 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	j1 = m.G1
	j2 = m.G24
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = m.Env.PyErr_Format(m, j3, j1+94881, b+80)
	a = m.M
	goto aY
cB:
	ft = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ft == 2 {
		goto cH
	}
	a2 = ft
	goto aS
cJ:
	cQ = 0
	fu = 195
	if a2 < cQ {
		bW = l
		bX = e
		bY = c
		bZ = cQ
		b0 = fu
		b1 = y
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a2
	fv = m.G1
	if a2 == 1 {
		goto cK
	}
	fw = 24961
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fv + fw
	j5 = m.G24
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = m.Env.PyErr_Format(m, j6, fv+48057, b+96)
	a = m.M
	bW = l
	bX = e
	bY = c
	bZ = cQ
	b0 = fu
	b1 = y
	goto w
cK:
	fw = 95378
	goto cL
cG:
	a5 = m.T0[cT].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if a5 == 0 {
		gl = 1
		goto aK
	}
	fF = 0
	j9 = m.T0[cT].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	ka = Fn9137(m, j9)
	a = m.M
	if !(fF <= ka) {
		b7 = a5
		b8 = fF
		b9 = e
		ca = d
		cb = c
		cc = ag
		bg = z
		cd = 195
		ce = y
		goto O
	}
	fG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fG {
		ah = a5
		ai = ag
		goto y
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fH
	if fH != 0 {
		ah = a5
		ai = ag
		goto y
	}
	fI = a5
	fJ = z
	fK = ag
	goto aV
cE:
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fO
	if fO != 0 {
		q = ah
		j = ai
		f = y
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	q = ah
	j = ai
	f = y
	goto x
cr:
	fW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fW {
		goto aZ
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fX
	if fX != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aZ:
	kd = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[524])))
	ke = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(ke)+72))
	if fZ == 0 {
		goto cM
	}
	kf = m.T0[fZ].(func(*base.Module, int32, int32) int32)(m, k, fY)
	a = m.M
	aj = kf
cN:
	if aj != 0 {
		goto cO
	}
	r = 199
	s = i
	t = d
	u = j
	v = bR
	w = f
	goto a
cM:
	kg = m.Env.PyObject_GetAttr(m, k, fY)
	a = m.M
	aj = kg
	goto cN
cO:
	f0 = 0
	p = Fn9143(m, aj, 1, f0)
	a = m.M
	if p == 0 {
		bW = aj
		bX = i
		bY = j
		bZ = f0
		b0 = 199
		b1 = f
		goto w
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < f1 {
		goto a0
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = f2
	if f2 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a0:
	f3 = m.Env.PySequence_Contains(m, p, i)
	a = m.M
	if !(0 <= f3) {
		r = 200
		s = i
		t = d
		u = j
		v = p
		w = f
		goto a
	}
	if f3 != 1 {
		goto cP
	}
	cU = Fn9141(m, p, i)
	a = m.M
	if cU != 0 {
		goto cQ
	}
	r = 201
	s = i
	t = d
	u = j
	v = p
	w = f
	goto a
cP:
	kh = m.G12
	if aS == kh {
		goto a1
	}
	ki = m.G11
	if aS == ki {
		goto a1
	}
	kj = m.G5
	if aS != kj {
		goto cR
	}
a1:
	kk = m.G12
	f7 = base.B2i32(aS == kk)
cS:
	if f7 == 0 {
		goto cT
	}
	bT = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bT != 0 {
		goto cU
	}
	r = 203
	s = i
	t = d
	u = j
	v = p
	w = f
	goto a
cQ:
	bS = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bS == 0 {
		f4 = 0
		ap = cU
		aq = f4
		ar = i
		as = d
		at = j
		au = f4
		av = 201
		aw = p
		ax = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(bS)+16)) = cU
	f5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f5 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = f5 + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(bS)+20)) = f
	U = i
	V = b
	W = d
	X = j
	Y = bS
	Z = p
	aa = f
	goto e
cR:
	f6 = m.Env.PyObject_IsTrue(m, aS)
	a = m.M
	if 0 <= f6 {
		f7 = f6
		goto cS
	}
	r = 202
	s = i
	t = d
	u = j
	v = p
	w = f
	goto a
cT:
	ko = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[524])))
	kp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(kp)+72))
	if gb == 0 {
		goto cW
	}
	kq = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, k, ga)
	a = m.M
	ak = kq
cX:
	if ak != 0 {
		goto cY
	}
	r = 204
	s = i
	t = d
	u = j
	v = p
	w = f
	goto a
cU:
	kl = m.G5
	f8 = *(*int32)(unsafe.Add(a, uint32(kl)))
	if 1073741823 < f8 {
		goto cZ
	}
	km = m.G5
	*(*int32)(unsafe.Add(a, uint32(km))) = f8 + 1
cZ:
	kn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT)+16)) = kn
	f9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f9 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = f9 + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(bT)+20)) = f
	U = i
	V = b
	W = d
	X = j
	Y = bT
	Z = p
	aa = f
	goto e
cW:
	kr = m.Env.PyObject_GetAttr(m, k, ga)
	a = m.M
	ak = kr
	goto cX
cY:
	cV = 0
	F = Fn9143(m, ak, cV, cV)
	a = m.M
	if F == 0 {
		bp = ak
		bq = i
		br = b
		bs = d
		bt = j
		bu = cV
		bv = 204
		bw = p
		bx = f
		goto N
	}
	gc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gc {
		goto a2
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gd
	if gd != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
a2:
	ge = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ge {
		goto a3
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gf
	if gf != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a3:
	gg = m.Env.PySequence_Contains(m, F, i)
	a = m.M
	if !(0 <= gg) {
		r = 205
		s = i
		t = d
		u = j
		v = F
		w = f
		goto a
	}
	if gg != 1 {
		goto c1
	}
	cW = Fn9141(m, F, i)
	a = m.M
	if cW != 0 {
		goto c2
	}
	r = 206
	s = i
	t = d
	u = j
	v = F
	w = f
	goto a
c1:
	bV = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bV != 0 {
		goto c3
	}
	r = 208
	s = i
	t = d
	u = j
	v = F
	w = f
	goto a
c2:
	bU = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bU == 0 {
		gh = 0
		ap = cW
		aq = gh
		ar = i
		as = d
		at = j
		au = gh
		av = 206
		aw = F
		ax = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(bU)+16)) = cW
	gi = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gi {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gi + 1
c4:
	*(*int32)(unsafe.Add(a, uint32(bU)+20)) = f
	U = i
	V = b
	W = d
	X = j
	Y = bU
	Z = F
	aa = f
	goto e
c3:
	ks = m.G5
	gj = *(*int32)(unsafe.Add(a, uint32(ks)))
	if 1073741823 < gj {
		goto c5
	}
	kt = m.G5
	*(*int32)(unsafe.Add(a, uint32(kt))) = gj + 1
c5:
	ku = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV)+16)) = ku
	gk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gk {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gk + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(bV)+20)) = f
	U = i
	V = b
	W = d
	X = j
	Y = bV
	Z = F
	aa = f
	goto e
co:
	gq = 95378
	goto cp
bZ:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	gu = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gu {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = gu + 1
c7:
	gv = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gv {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = gv + 1
c8:
	c0 = 2
	c1 = b + 240
	gw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gw {
		b3 = c0
		J = a8
		al = a7
		b4 = c1
		goto S
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gx
	if gx != 0 {
		b3 = c0
		J = a8
		al = a7
		b4 = c1
		goto S
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b3 = c0
	J = a8
	al = a7
	b4 = c1
	goto S
a4:
	goto bI
az:
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
	an = g1
	ao = g2
	goto s
c9:
	gV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gV {
		goto a5
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gW
	if gW != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a5:
	kM = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(kM)+112))
	am = m.T0[c7].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if am != 0 {
		goto da
	}
	g7 = 0
	goto a4
a6:
	bd = n
	be = 0
	bf = 191
	goto g
bX:
	A = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if A != 0 {
		goto c9
	}
	goto a6
ax:
	*(*int32)(unsafe.Add(a, uint32(c6))) = gR + 1
	ba = c6
	bb = gS
	goto ay
db:
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	gP = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gP {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = gP + 1
dc:
	c5 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	gQ = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741824 <= gQ {
		ba = c5
		bb = b6
		goto ay
	}
	gR = gQ
	c6 = c5
	gS = b6
	goto ax
aw:
	if a9 < 3 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	kF = m.G1
	kG = m.G24
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = m.Env.PyErr_Format(m, kH, kF+94881, b)
	a = m.M
	goto a6
bW:
	gL = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if gL == 2 {
		goto db
	}
	a9 = gL
	goto aw
dd:
	c4 = 0
	gM = 191
	if a9 < c4 {
		bd = n
		be = c4
		bf = gM
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a9
	gN = m.G1
	if a9 == 1 {
		goto de
	}
	gO = 24961
df:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gN + gO
	kJ = m.G24
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kL = m.Env.PyErr_Format(m, kK, gN+48057, b+16)
	a = m.M
	bd = n
	be = c4
	bf = gM
	goto g
de:
	gO = 95378
	goto df
da:
	bc = m.T0[c7].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if bc == 0 {
		g7 = 1
		goto a4
	}
	gX = 0
	kN = m.T0[c7].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	kO = Fn9137(m, kN)
	a = m.M
	if !(gX <= kO) {
		b7 = 0
		b8 = bc
		b9 = e
		ca = d
		cb = c
		cc = am
		bg = A
		cd = 191
		ce = gX
		goto O
	}
	gY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gY {
		an = bc
		ao = am
		goto s
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gZ
	if gZ != 0 {
		an = bc
		ao = am
		goto s
	}
	g0 = A
	g1 = bc
	g2 = am
	goto az
bK:
	hb = 95378
	goto bL
bz:
	hm = 95378
	goto bA
}
func Fn9178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dU, iM, b, iN, cH, cI, dV, iO, iP, aL, cJ, dW, cK, dX, aM, iQ int32
	var dY, dZ, iR, iS, iT, d0, d1, cL, d2, cM, bA, bc, z, d3, d4, iU int32
	var cN, iV, bd, d5, d6, iW, iX, iY, d7, W, iZ, i0, cO, cP, d8, d9 int32
	var ea, eb, aN, be, ec, ed, l, ee, ef, eg, eh, ei, i1, i2, ej, ek int32
	var bB, el, i3, em, cQ, en, eo, bf, i4, i5, i6, i7, cR, ep, eq, er int32
	var i8, i9, ja, bC, es, cS, et, eu, ev, cT, bg, bh, ew, ex, u, ey int32
	var ez, jb, cU, ak, bi, eA, jc, jd, bj, eB, eC, eD, eE, eF, d, e int32
	var eG, eH, cV, c, je, eI, jf, eJ, jg, jh, A, ji, jj, jk, jl, eK int32
	var eL, eM, eN, eO, jm, bD, jn, bE, jo, jp, s, eP, jq, jr, eQ, eR int32
	var eS, eT, cW, bF, js, eU, eV, jt, cX, bG, bH, bI, eW, bJ, n, bk int32
	var eX, B, v, C, ju, jv, eY, jw, cY, eZ, cZ, e0, c0, e1, c1, e2 int32
	var e3, jx, jy, jz, bK, e4, e5, e6, k, aO, e7, e8, e9, jA, c2, jB int32
	var bl, fa, fb, jC, jD, jE, fc, D, jF, fd, jG, fe, jH, jI, E, ff int32
	var jJ, jK, jL, jM, fg, fh, fi, fj, fk, jN, jO, al, fl, jP, jQ, c3 int32
	var c4, fm, fn, fo, fp, fq, aP, fr, bm, j, fs, ft, fu, fv, fw, fx int32
	var c5, fy, fz, jR, jS, jT, jU, fA, fB, fC, jV, jW, fD, fE, c6, jX int32
	var fF, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, bL, am, j9, ka int32
	var X, fG, fH, fI, bM, fJ, kb, kc, fK, fL, fM, c7, c8, c9, fN, V int32
	var fO, bN, fP, kd, ke, fQ, fR, fS, kf, kg, w, fT, kh, ki, fU, fV int32
	var fW, bO, kj, fX, fY, bP, kk, da, bQ, bR, bS, fZ, i, bT, bn, db int32
	var F, q, r, G, kl, km, f0, kn, dc, f1, dd, f2, f3, de, df, f4 int32
	var f5, ko, kp, kq, f6, f7, f8, g, aQ, f9, ga, gb, kr, dg, ks, bo int32
	var gc, gd, kt, ku, kv, ge, H, kw, gf, kx, gg, ky, kz, I, gh, kA int32
	var kB, kC, kD, gi, gj, gk, gl, kE, kF, an, gm, kG, kH, dh, di, gn int32
	var gp, gq, gr, bp, aR, gs, gt, o, gu, gv, gw, gx, gy, gz, gA, gB int32
	var kI, kJ, gC, gD, bU, gE, kK, gF, dj, gG, gH, bq, kL, kM, kN, kO int32
	var dk, gI, gJ, gK, kP, kQ, kR, bV, gL, dl, gM, gN, dm, gO, br, bs int32
	var gP, gQ, x, gR, gS, kS, dn, Z, bt, gT, kT, kU, gU, gV, gW, gX int32
	var gY, h, f, gZ, g0, g1, g2, kV, kW, kX, kY, g3, g4, g5, do, kZ int32
	var g6, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9, la, bW, dp, lb, g7 int32
	var lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, bX, ao, ln, lo, Y int32
	var g8, g9, ha, bY, hb, lp, lq, hc, hd, t, dq, lr, he, ls, lt, lu int32
	var lv, lw, lx, ly, lz, lA, lB, lC, bZ, hf, y, dr, lD, lE, hg, lF int32
	var lG, hh, hi, hj, hk, hl, hm, hn, ho, ds, lH, p, b0, hp, hq, lI int32
	var hr, hs, ht, aS, dt, bu, bv, du, hu, lJ, hv, hw, hx, lK, hy, hz int32
	var hA, hB, hC, hD, hE, b1, hF, lL, lM, lN, lO, hG, hH, hI, dv, lP int32
	var hJ, hK, hL, hM, hN, hO, hP, lQ, hQ, hR, lR, lS, lT, dw, dx, bw int32
	var bx, hS, hT, dy, dz, dA, dB, dC, dD, hU, hV, hW, lU, hX, hY, lV int32
	var lW, lX, aT, dE, dF, hZ, dG, dH, dI, dJ, dK, dL, dM, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, dN, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic int32
	var id, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, J, K, L, N int32
	var O, P, Q, R, S, T, U, ie, ig, ap, aq, ar, as, at, au, av int32
	var aw, ax, ay, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, ih, ii int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, ij, ik, aJ, cy, cz, cA, cB, cC, cD, cE, cF, il int32
	var im, dO, dP, dQ, dR, dS, dT, in, io, ip, iq, ir, is, it, iu, iv int32
	var iw, a5, a6, a7, aK, a8, a9, ba, bb, ix, iy, iz, iA, iB, iC, iD int32
	var iE, iF, iG, iH, iI, cG, iJ, iK, iL, by, bz int32
	var lY int64
	_, _, _, _, _, _, _ = iT, i7, ja, kO, kR, lT, lX
	dU = 0
	iM = m.G0
	b = iM - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dU
	iN = m.G1
	lY = *(*int64)(unsafe.Add(a, uint32(iN)+uint32(_consts[525])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lY
	if l3 == dU {
		goto P
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cH <= -1 {
		goto d
	}
	if cH == 0 {
		goto P
	}
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto bf
	default:
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aM + 43501
	iQ = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iQ
	if -1 < l2 {
		goto bh
	}
	dY = aM + 7675
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dY
	if -1 < l2 {
		goto bj
	}
	dZ = aM + 24961
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dZ
	iR = m.G10
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = m.Env.PyErr_Format(m, iS, aM+94797, b)
	a = m.M
d:
	iL = m.G1
	Fn9023(m, iL+43491, 740, iL+2340)
	a = m.M
	by = 0
	bz = b
j:
	m.G0 = bz + 160
	return by
R:
	d3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d3 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = d3 + 1
bl:
	d4 = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[526])))
	cN = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[527])))
	iV = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, iU, cN, iV)
	a = m.M
	if bd == 0 {
		goto bm
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < d5 {
		W = bd
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = d5 + 1
	W = bd
S:
	iZ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	i0 = m.G21
	if iZ == i0 {
		goto bn
	}
	aN = 0
	be = W
	ec = b + 148
	ed = -2147483647
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aN
	l = Fn9033(m, be, ec, ed)
	a = m.M
	if aN == 0 {
		goto r
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ee {
		goto r
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ef
	if ef != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
r:
	eg = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eg {
		goto T
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = eh
	if eh != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
T:
	if l == 0 {
		goto s
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l)+4))
	i1 = m.G31
	if ei == i1 {
		goto bp
	}
	i2 = m.G30
	if ei != i2 {
		goto bq
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ej != 2 {
		bf = ej
		goto U
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < el {
		em = ek
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = el + 1
	i3 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	em = i3
br:
	cQ = *(*int32)(unsafe.Add(a, uint32(em)+4))
	en = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if en <= 1073741823 {
		eu = en
		ev = bB
		cT = cQ
		goto V
	}
	bg = bB
	bh = cQ
W:
	ew = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ew {
		d = bg
		e = bh
		goto k
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ex
	if ex == 0 {
		eD = l
		eE = bg
		eF = bh
		goto X
	}
	d = bg
	e = bh
k:
	eG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eG {
		goto Y
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eH
	if eH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Y:
	cV = 0
	c = m.Env.PyList_New(m, cV)
	a = m.M
	if c != 0 {
		goto bs
	}
	dP = cV
	dQ = d
	dR = e
	dS = 744
	dT = 0
Z:
	in = 0
	io = dP
	ip = dQ
	iq = b
	ir = in
	is = dR
	it = dS
	iu = in
	iv = dT
bt:
	iw = m.G1
	Fn9023(m, iw+43491, it, iw+2340)
	a = m.M
	a5 = io
	a6 = 0
	a7 = ip
	aK = iq
	a8 = ir
	a9 = is
	ba = iu
	bb = iv
aa:
	if a9 == 0 {
		goto t
	}
	ix = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ix {
		goto t
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = iy
	if iy != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
t:
	if bb == 0 {
		goto u
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < iz {
		goto u
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = iA
	if iA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
u:
	if a5 == 0 {
		goto v
	}
	iB = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < iB {
		goto v
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = iC
	if iC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
v:
	if ba == 0 {
		goto w
	}
	iD = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < iD {
		goto w
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = iE
	if iE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
w:
	if a8 == 0 {
		goto x
	}
	iF = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < iF {
		goto x
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = iG
	if iG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
x:
	if a7 == 0 {
		goto y
	}
	iH = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < iH {
		goto y
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = iI
	if iI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
y:
	cG = *(*int32)(unsafe.Add(a, uint32(aK)+128))
	if cG == 0 {
		by = a6
		bz = aK
		goto j
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < iJ {
		by = a6
		bz = aK
		goto j
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = iK
	if iK != 0 {
		by = a6
		bz = aK
		goto j
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
	by = a6
	bz = aK
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bc
	z = bc
	goto R
z:
	*(*int32)(unsafe.Add(a, uint32(bA))) = cM + 1
	bc = bA
	goto l
bu:
	cL = *(*int32)(unsafe.Add(a, uint32(l1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741824 <= d2 {
		bc = cL
		goto l
	}
	cM = d2
	bA = cL
	goto z
bv:
	if aL == 0 {
		goto d
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d0 {
		goto d
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d1
	if d1 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto d
P:
	switch l2 {
	case 0:
		goto bw
	case 1:
		goto bu
	default:
		goto bg
	}
Q:
	iO = m.G1
	iP = Fn9127(m, l3, l1+l2<<2, b+144, b+128, l2, cH, iO+43501)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if iP < 0 {
		goto bv
	}
	if aL != 0 {
		z = aL
		goto R
	}
	cJ = m.G5
	dW = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if dW < 1073741824 {
		cM = dW
		bA = cJ
		goto z
	}
	bc = cJ
	goto l
bf:
	cI = *(*int32)(unsafe.Add(a, uint32(l1)))
	dV = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < dV {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = dV + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cI
	goto Q
bw:
	cK = m.G5
	dX = *(*int32)(unsafe.Add(a, uint32(cK)))
	if dX < 1073741824 {
		cM = dX
		bA = cK
		goto z
	}
	bc = cK
	goto l
bh:
	dY = aM + 7248
	goto bi
bj:
	dZ = aM + 95378
	goto bk
s:
	dO = 0
	dP = dO
	dQ = z
	dR = dO
	dS = 742
	dT = dO
	goto Z
bm:
	d6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d6 == 0 {
		goto by
	}
	iW = m.G15
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_GivenExceptionMatches(m, d6, iX)
	a = m.M
	if iY == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	d7 = Fn9040(m, cN)
	a = m.M
	if d7 == 0 {
		goto s
	}
	W = d7
	goto S
bn:
	cO = *(*int32)(unsafe.Add(a, uint32(W)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(W)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < d8 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = d8 + 1
bz:
	d9 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < d9 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = d9 + 1
bA:
	ea = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ea {
		goto ab
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eb
	if eb != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ab:
	aN = cP
	be = cO
	ec = b + 144
	ed = 2
	goto bo
m:
	if aJ == 0 {
		goto A
	}
	il = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < il {
		goto A
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = im
	if im != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
A:
	io = cE
	ip = cz
	iq = cy
	ir = cC
	is = cA
	it = cB
	iu = cD
	iv = cF
	goto bt
e:
	ij = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ij {
		aJ = az
		cy = aA
		cz = aB
		cA = aC
		cB = aD
		cC = aF
		cD = aG
		cE = aH
		cF = aI
		goto m
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ik
	if ik != 0 {
		aJ = az
		cy = aA
		cz = aB
		cA = aC
		cB = aD
		cC = aF
		cD = aG
		cE = aH
		cF = aI
		goto m
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	aJ = az
	cy = aA
	cz = aB
	cA = aC
	cB = aD
	cC = aF
	cD = aG
	cE = aH
	cF = aI
	goto m
b:
	if af == 0 {
		aJ = aa
		cy = ab
		cz = ac
		cA = ad
		cB = ae
		cC = ag
		cD = ah
		cE = ai
		cF = aj
		goto m
	}
	az = aa
	aA = ab
	aB = ac
	aC = ad
	aD = ae
	aE = af
	aF = ag
	aG = ah
	aH = ai
	aI = aj
	goto e
ac:
	ih = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ih {
		aa = cn
		ab = co
		ac = cp
		ad = cq
		ae = cr
		af = cs
		ag = cu
		ah = cv
		ai = cw
		aj = cx
		goto b
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = ii
	if ii != 0 {
		aa = cn
		ab = co
		ac = cp
		ad = cq
		ae = cr
		af = cs
		ag = cu
		ah = cv
		ai = cw
		aj = cx
		goto b
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	aa = cn
	ab = co
	ac = cp
	ad = cq
	ae = cr
	af = cs
	ag = cu
	ah = cv
	ai = cw
	aj = cx
	goto b
c:
	if au == 0 {
		aa = ap
		ab = b
		ac = aq
		ad = ar
		ae = as
		af = at
		ag = av
		ah = aw
		ai = ax
		aj = ay
		goto b
	}
	cn = ap
	co = b
	cp = aq
	cq = ar
	cr = as
	cs = at
	ct = au
	cu = av
	cv = aw
	cw = ax
	cx = ay
	goto ac
a:
	ie = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ie {
		ap = J
		aq = K
		ar = L
		as = N
		at = O
		au = P
		av = R
		aw = S
		ax = T
		ay = U
		goto c
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ig
	if ig != 0 {
		ap = J
		aq = K
		ar = L
		as = N
		at = O
		au = P
		av = R
		aw = S
		ax = T
		ay = U
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	ap = J
	aq = K
	ar = L
	as = N
	at = O
	au = P
	av = R
	aw = S
	ax = T
	ay = U
	goto c
f:
	if a0 == 0 {
		ap = aU
		aq = aV
		ar = aW
		as = aX
		at = aY
		au = aZ
		av = a1
		aw = a2
		ax = a3
		ay = a4
		goto c
	}
	J = aU
	K = aV
	L = aW
	N = aX
	O = aY
	P = aZ
	Q = a0
	R = a1
	S = a2
	T = a3
	U = a4
	goto a
ad:
	m.Env.X_Py_Dealloc(m, h3)
	a = m.M
	aU = h2
	aV = h4
	aW = h5
	aX = h6
	aY = h7
	aZ = h8
	a0 = h9
	a1 = ia
	a2 = ib
	a3 = ic
	a4 = id
	goto f
ae:
	h0 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if h0 <= 1073741823 {
		goto bB
	}
	aU = cb
	aV = cf
	aW = cg
	aX = ch
	aY = ci
	aZ = cj
	a0 = ck
	a1 = cd
	a2 = cc
	a3 = cl
	a4 = cm
	goto f
n:
	dN = 0
	cb = dN
	cc = b2
	cd = b3
	ce = b4
	cf = b5
	cg = b6
	ch = b7
	ci = dN
	cj = dN
	ck = b8
	cl = b9
	cm = ca
	goto ae
B:
	dM = 0
	b2 = dM
	b3 = dM
	b4 = dG
	b5 = dH
	b6 = dI
	b7 = dJ
	b8 = dM
	b9 = dK
	ca = dL
	goto n
C:
	hZ = 0
	dG = l
	dH = z
	dI = dE
	dJ = dF
	dK = hZ
	dL = hZ
	goto B
af:
	hV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hV {
		goto ag
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hW
	if hW != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ag:
	lU = Fn9134(m)
	a = m.M
	if lU != 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hU
	hX = m.G1
	if ak != 0 {
		goto bD
	}
	hY = 24961
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hX + hY
	lV = m.G24
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	lX = m.Env.PyErr_Format(m, lW, hX+48057, b+112)
	a = m.M
bC:
	aT = 0
	ap = 0
	aq = z
	ar = aT
	as = 742
	at = aT
	au = ak
	av = aT
	aw = aT
	ax = aT
	ay = aT
	goto c
X:
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
	d = eE
	e = eF
	goto k
bF:
	ey = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ey {
		goto ah
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ez
	if ez != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ah:
	jb = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(jb)+112))
	ak = m.T0[cU].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if ak != 0 {
		goto bG
	}
	hU = 0
	goto af
ai:
	dE = 0
	dF = 742
	goto C
bq:
	u = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if u != 0 {
		goto bF
	}
	goto ai
V:
	*(*int32)(unsafe.Add(a, uint32(cT))) = eu + 1
	bg = ev
	bh = cT
	goto W
bH:
	bC = *(*int32)(unsafe.Add(a, uint32(l)+16))
	es = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < es {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = es + 1
bI:
	cS = *(*int32)(unsafe.Add(a, uint32(l)+20))
	et = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741824 <= et {
		bg = bC
		bh = cS
		goto W
	}
	eu = et
	ev = bC
	cT = cS
	goto V
U:
	if bf < 3 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	i4 = m.G1
	i5 = m.G24
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = m.Env.PyErr_Format(m, i6, i4+94881, b+80)
	a = m.M
	goto ai
bp:
	eo = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if eo == 2 {
		goto bH
	}
	bf = eo
	goto U
bJ:
	cR = 0
	ep = 742
	if bf < cR {
		dE = cR
		dF = ep
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bf
	eq = m.G1
	if bf == 1 {
		goto bK
	}
	er = 24961
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eq + er
	i8 = m.G24
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = m.Env.PyErr_Format(m, i9, eq+48057, b+96)
	a = m.M
	dE = cR
	dF = ep
	goto C
bK:
	er = 95378
	goto bL
bG:
	bi = m.T0[cU].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if bi == 0 {
		hU = 1
		goto af
	}
	eA = 0
	jc = m.T0[cU].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	jd = Fn9137(m, jc)
	a = m.M
	if !(eA <= jd) {
		bj = 0
		J = eA
		K = z
		L = bj
		N = 742
		O = u
		P = ak
		Q = bi
		R = bj
		S = bj
		T = bj
		U = bj
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eB {
		d = ak
		e = bi
		goto k
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eC
	if eC != 0 {
		d = ak
		e = bi
		goto k
	}
	eD = u
	eE = ak
	eF = bi
	goto X
bs:
	je = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[528])))
	jf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(jf)+72))
	if eJ == 0 {
		goto bM
	}
	jg = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, d, eI)
	a = m.M
	A = jg
bN:
	if A != 0 {
		goto bO
	}
	dD = 745
aj:
	dP = cV
	dQ = d
	dR = e
	dS = dD
	dT = c
	goto Z
bM:
	jh = m.Env.PyObject_GetAttr(m, d, eI)
	a = m.M
	A = jh
	goto bN
bO:
	ji = m.G12
	if A == ji {
		goto ak
	}
	jj = m.G11
	if A == jj {
		goto ak
	}
	jk = m.G5
	if A != jk {
		goto bP
	}
ak:
	jl = m.G12
	eM = base.B2i32(A == jl)
bQ:
	eN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eN {
		goto al
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eO
	if eO != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
al:
	jm = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[529])))
	jn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(jn)+72))
	if eM == 0 {
		goto bR
	}
	if bE == 0 {
		goto bS
	}
	jo = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, d, bD)
	a = m.M
	s = jo
bT:
	if s != 0 {
		goto bU
	}
	dD = 746
	goto aj
bP:
	eK = 0
	eL = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if eK <= eL {
		eM = eL
		goto bQ
	}
	dG = A
	dH = d
	dI = e
	dJ = 745
	dK = eK
	dL = c
	goto B
D:
	J = dz
	K = d
	L = e
	N = dA
	O = dB
	P = dC
	Q = n
	R = 0
	S = v
	T = k
	U = c
	goto a
am:
	dy = 0
	dz = dy
	dA = 747
	dB = dy
	dC = dy
	goto D
an:
	hT = 0
	dz = hT
	dA = ff
	dB = hS
	dC = hT
	goto D
bR:
	if bE == 0 {
		goto bV
	}
	kf = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, d, bD)
	a = m.M
	w = kf
bW:
	if w != 0 {
		goto bX
	}
	dD = 754
	goto aj
bS:
	jp = m.Env.PyObject_GetAttr(m, d, bD)
	a = m.M
	s = jp
	goto bT
bU:
	eP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	jq = m.G30
	if eP == jq {
		goto bY
	}
	jr = m.G31
	if eP != jr {
		goto bZ
	}
bY:
	eQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if eQ <= 1073741823 {
		goto b0
	}
	bJ = 0
	n = s
	bk = 0
E:
	eX = 0
	B = bJ
	v = eX
	C = eX
g:
	if bk != 0 {
		goto b1
	}
	ju = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jv = m.G30
	eY = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ju != jv {
		goto b2
	}
	if eY <= B {
		goto o
	}
	jw = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(jw+B<<2)))
	eZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	if eZ < 1073741824 {
		c0 = cY
		e1 = eZ
		goto ao
	}
	c1 = cY
ap:
	k = c1
	aO = B + 1
b3:
	if C == 0 {
		goto F
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e7 {
		goto F
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = e8
	if e8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
F:
	e9 = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[526])))
	c2 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[530])))
	jB = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, jA, c2, jB)
	a = m.M
	if bl == 0 {
		goto b4
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fa {
		D = bl
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = fa + 1
	D = bl
aq:
	jF = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[531])))
	jG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(jG)+72))
	if fe == 0 {
		goto b5
	}
	jH = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, d, fd)
	a = m.M
	E = jH
b6:
	ff = 747
	if E == 0 {
		hS = D
		goto an
	}
	jJ = m.G12
	if E == jJ {
		goto ar
	}
	jK = m.G11
	if E == jK {
		goto ar
	}
	jL = m.G5
	if E != jL {
		goto b7
	}
ar:
	jM = m.G12
	fi = base.B2i32(E == jM)
b8:
	fj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fj {
		goto as
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fk
	if fk != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
as:
	jN = m.G12
	jO = m.G11
	if fi != 0 {
		goto b9
	}
	al = jN
ca:
	fl = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fl {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = fl + 1
cb:
	jP = *(*int32)(unsafe.Add(a, uint32(D)+4))
	jQ = m.G21
	if jP == jQ {
		goto cc
	}
	fq = -2147483646
	aP = 0
	fr = b + 148
	bm = D
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aP
	j = Fn9033(m, bm, fr, fq)
	a = m.M
	if aP == 0 {
		goto G
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fs {
		goto G
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ft
	if ft != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
G:
	fu = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fu {
		goto at
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fv
	if fv != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
at:
	fw = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fw {
		goto au
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fx
	if fx != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
au:
	c5 = 0
	if j == c5 {
		hS = c5
		goto an
	}
	if v == 0 {
		goto H
	}
	fy = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fy {
		goto H
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fz
	if fz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	jR = m.G12
	if j == jR {
		goto av
	}
	jS = m.G11
	if j == jS {
		goto av
	}
	jT = m.G5
	if j != jT {
		goto ce
	}
av:
	jU = m.G12
	fC = base.B2i32(j == jU)
cf:
	if fC == 0 {
		goto cg
	}
	jV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jW = m.G20
	if jV != jW {
		goto ch
	}
	fD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fD {
		V = j
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fD + 1
	V = j
aw:
	fO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fO <= bN {
		goto ax
	}
	if bN <= fO>>1 {
		goto ax
	}
	fP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fP {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = fP + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bN + 1
	kd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(kd+bN<<2))) = V
cj:
	fQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fQ {
		B = aO
		v = j
		C = k
		goto g
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fR
	if fR != 0 {
		B = aO
		v = j
		C = k
		goto g
	}
	fS = V
ck:
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
	B = aO
	v = j
	C = k
	goto g
ay:
	if 1073741823 < cX {
		bJ = bG
		n = bH
		bk = bI
		goto E
	}
	eW = cX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eW
	if eW != 0 {
		bJ = bG
		n = bH
		bk = bI
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	bJ = bG
	n = bH
	bk = bI
	goto E
bZ:
	eT = 746
	cW = 0
	bF = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if bF == cW {
		dG = s
		dH = d
		dI = e
		dJ = eT
		dK = cW
		dL = c
		goto B
	}
	js = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(js)+112))
	if eU != 0 {
		goto cl
	}
	eV = 0
	b2 = eV
	b3 = eV
	b4 = s
	b5 = d
	b6 = e
	b7 = eT
	b8 = bF
	b9 = cW
	ca = c
	goto n
b0:
	eR = eQ + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = eR
	eS = 0
	cX = eR
	bG = eS
	bH = s
	bI = eS
	goto ay
cl:
	jt = *(*int32)(unsafe.Add(a, uint32(s)))
	cX = jt
	bG = -1
	bH = bF
	bI = eU
	goto ay
o:
	e4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e4 {
		goto az
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e5
	if e5 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
az:
	e6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e6 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e6 + 1
cm:
	a5 = C
	a6 = c
	a7 = d
	aK = b
	a8 = 0
	a9 = e
	ba = v
	bb = c
	goto aa
b1:
	e2 = m.T0[bk].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if e2 != 0 {
		k = e2
		aO = B
		goto b3
	}
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 == 0 {
		goto o
	}
	jx = m.G25
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = Fn9061(m, e3, jy)
	a = m.M
	if jz != 0 {
		goto cn
	}
	bK = 0
	J = bK
	K = d
	L = e
	N = 746
	O = bK
	P = bK
	Q = n
	R = bK
	S = v
	T = C
	U = c
	goto a
ao:
	*(*int32)(unsafe.Add(a, uint32(c0))) = e1 + 1
	c1 = c0
	goto ap
b2:
	if eY <= B {
		goto o
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(n+16+B<<2)))
	e0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < e0 {
		c1 = cZ
		goto ap
	}
	c0 = cZ
	e1 = e0
	goto ao
cn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
b4:
	fb = m.Env.PyErr_Occurred(m)
	a = m.M
	if fb == 0 {
		goto co
	}
	jC = m.G15
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	jE = m.Env.PyErr_GivenExceptionMatches(m, fb, jD)
	a = m.M
	if jE == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
co:
	fc = Fn9040(m, c2)
	a = m.M
	if fc == 0 {
		goto am
	}
	D = fc
	goto aq
b5:
	jI = m.Env.PyObject_GetAttr(m, d, fd)
	a = m.M
	E = jI
	goto b6
b7:
	fg = 0
	fh = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if fh < fg {
		dz = E
		dA = ff
		dB = D
		dC = fg
		goto D
	}
	fi = fh
	goto b8
b9:
	al = jO
	goto ca
cc:
	c3 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < fm {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = fm + 1
cp:
	fn = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < fn {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = fn + 1
cq:
	fo = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fo {
		goto aA
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fp
	if fp != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aA:
	fq = 3
	aP = c4
	fr = b + 144
	bm = c3
	goto cd
I:
	fN = 0
	J = c7
	K = d
	L = e
	N = c8
	O = c9
	P = fN
	Q = n
	R = fN
	S = j
	T = k
	U = c
	goto a
ce:
	fA = 0
	fB = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if fA <= fB {
		fC = fB
		goto cf
	}
	c7 = fA
	c8 = 748
	c9 = 0
	goto I
aB:
	c7 = 0
	c8 = fM
	c9 = c5
	goto I
cg:
	c6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jX = m.G20
	if c6 != jX {
		goto cr
	}
	fF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fF {
		am = k
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = fF + 1
	am = k
aC:
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[532])))
	X = m.Env.PyUnicode_Concat(m, ka, am)
	a = m.M
	if X != 0 {
		goto cs
	}
	b2 = j
	b3 = 0
	b4 = am
	b5 = d
	b6 = e
	b7 = 751
	b8 = n
	b9 = k
	ca = c
	goto n
ch:
	fE = m.Env.PyObject_Str(m, j)
	a = m.M
	if fE != 0 {
		V = fE
		goto aw
	}
	fM = 749
	goto aB
cr:
	jY = m.G34
	if c6 != jY {
		goto ct
	}
	jZ = m.G34
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+44))
	j1 = m.T0[j0].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	bL = j1
aD:
	if bL != 0 {
		am = bL
		goto aC
	}
	fM = 751
	goto aB
ct:
	j2 = m.G33
	if c6 == j2 {
		j3 = m.G33
		j4 = *(*int32)(unsafe.Add(a, uint32(j3)+44))
		j5 = m.T0[j4].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		bL = j5
		goto aD
	}
	j6 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[533])))
	j8 = m.Env.PyObject_Format(m, k, j7)
	a = m.M
	bL = j8
	goto aD
cs:
	fG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fG {
		goto aE
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fH
	if fH != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aE:
	fI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fI <= bM {
		goto aF
	}
	if bM <= fI>>1 {
		goto aF
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fJ {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = fJ + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bM + 1
	kb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(kb+bM<<2))) = X
cv:
	fK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fK {
		B = aO
		v = j
		C = k
		goto g
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fL
	if fL != 0 {
		B = aO
		v = j
		C = k
		goto g
	}
	fS = X
	goto ck
aF:
	kc = m.Env.PyList_Append(m, c, X)
	a = m.M
	if kc != -1 {
		goto cv
	}
	c7 = 0
	c8 = 751
	c9 = X
	goto I
ax:
	ke = m.Env.PyList_Append(m, c, V)
	a = m.M
	if ke != -1 {
		goto cj
	}
	b2 = j
	b3 = 0
	b4 = V
	b5 = d
	b6 = e
	b7 = 749
	b8 = n
	b9 = k
	ca = c
	goto n
bV:
	kg = m.Env.PyObject_GetAttr(m, d, bD)
	a = m.M
	w = kg
	goto bW
bX:
	fT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kh = m.G30
	if fT == kh {
		goto cw
	}
	ki = m.G31
	if fT != ki {
		goto cx
	}
cw:
	fU = *(*int32)(unsafe.Add(a, uint32(w)))
	if fU <= 1073741823 {
		goto cy
	}
	i = w
	bT = 0
	bn = 0
J:
	db = 0
	F = db
	q = db
	r = db
	G = bT
h:
	if bn != 0 {
		goto cz
	}
	kl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	km = m.G30
	f0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if kl != km {
		goto cA
	}
	if f0 <= G {
		goto p
	}
	kn = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(kn+G<<2)))
	f1 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if f1 < 1073741824 {
		f3 = f1
		de = dc
		goto aG
	}
	df = dc
aH:
	g = df
	aQ = G + 1
cB:
	if F == 0 {
		goto K
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < f9 {
		goto K
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ga
	if ga != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	gb = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[526])))
	dg = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[534])))
	ks = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, kr, dg, ks)
	a = m.M
	if bo == 0 {
		goto cC
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gc {
		H = bo
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = gc + 1
	H = bo
aI:
	kw = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[531])))
	kx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(kx)+72))
	if gg == 0 {
		goto cD
	}
	ky = m.T0[gg].(func(*base.Module, int32, int32) int32)(m, d, gf)
	a = m.M
	I = ky
cE:
	gh = 755
	if I == 0 {
		bw = H
		bx = gh
		goto i
	}
	kA = m.G12
	if I == kA {
		goto aJ
	}
	kB = m.G11
	if I == kB {
		goto aJ
	}
	kC = m.G5
	if I != kC {
		goto cF
	}
aJ:
	kD = m.G12
	gj = base.B2i32(I == kD)
cG:
	gk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gk {
		goto aK
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gl
	if gl != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aK:
	kE = m.G12
	kF = m.G11
	if gj != 0 {
		goto cH
	}
	an = kE
cI:
	gm = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gm {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = gm + 1
cJ:
	kG = *(*int32)(unsafe.Add(a, uint32(H)+4))
	kH = m.G21
	if kG == kH {
		goto cK
	}
	bp = H
	aR = 0
	gs = -2147483646
	gt = b + 136
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aR
	o = Fn9033(m, bp, gt, gs)
	a = m.M
	if aR == 0 {
		goto L
	}
	gu = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gu {
		goto L
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gv
	if gv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
L:
	gw = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gw {
		goto aL
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gx
	if gx != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aL:
	gy = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gy {
		goto aM
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gz
	if gz != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aM:
	gA = 0
	if o == gA {
		bw = gA
		bx = gh
		goto i
	}
	gB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	kI = m.G31
	if gB == kI {
		goto cM
	}
	kJ = m.G30
	if gB != kJ {
		goto cN
	}
	gC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if gC != 2 {
		bq = gC
		goto aN
	}
	gD = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gE {
		gF = gD
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = gE + 1
	kK = *(*int32)(unsafe.Add(a, uint32(o)+12))
	gF = kK
cO:
	dj = *(*int32)(unsafe.Add(a, uint32(gF)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(dj)))
	if gG <= 1073741823 {
		gN = gG
		dm = dj
		gO = bU
		goto aO
	}
	br = dj
	bs = bU
aP:
	gP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gP {
		h = br
		f = bs
		goto q
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gQ
	if gQ == 0 {
		gW = o
		gX = br
		gY = bs
		goto aQ
	}
	h = br
	f = bs
q:
	if q == 0 {
		goto M
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gZ {
		goto M
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = g0
	if g0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	if r == 0 {
		goto N
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < g1 {
		goto N
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = g2
	if g2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	kV = m.G12
	if f == kV {
		goto aR
	}
	kW = m.G11
	if f == kW {
		goto aR
	}
	kX = m.G5
	if f != kX {
		goto cP
	}
aR:
	kY = m.G12
	g5 = base.B2i32(f == kY)
cQ:
	if g5 == 0 {
		goto cR
	}
	do = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kZ = m.G20
	if do != kZ {
		goto cS
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < g6 {
		t = f
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = g6 + 1
	t = f
aS:
	dq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	lr = m.G20
	if dq != lr {
		goto cT
	}
	he = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < he {
		y = h
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = he + 1
	y = h
aT:
	dr = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[535])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = lD
	lE = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[536])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = lE
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = t
	hg = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = y
	lF = *(*int32)(unsafe.Add(a, uint32(t)+8))
	lG = *(*int32)(unsafe.Add(a, uint32(y)+8))
	hh = lF + lG + 17
	hi = *(*int32)(unsafe.Add(a, uint32(y)+16))
	hj = 25
	hk = 31
	hl = 2
	hm = 7
	hn = hi<<(uint(hj)%32)>>(uint(hk)%32) + int32(uint32(hi)>>(uint(hl)%32))&hm | (hg<<(uint(hj)%32)>>(uint(hk)%32) + int32(uint32(hg)>>(uint(hl)%32))&hm)
	ho = 4
	if hn < ho {
		goto cU
	}
	ds = ho
cV:
	lH = *(*int32)(unsafe.Add(a, uint32(dr+518384+ds<<2)))
	p = m.Env.PyUnicode_New(m, hh, lH)
	a = m.M
	if p != 0 {
		goto cW
	}
	J = 0
	K = d
	L = e
	N = 757
	O = i
	P = y
	Q = t
	R = h
	S = f
	T = g
	U = c
	goto a
aU:
	if 1073741823 < da {
		i = bQ
		bT = bR
		bn = bS
		goto J
	}
	fZ = da + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fZ
	if fZ != 0 {
		i = bQ
		bT = bR
		bn = bS
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	i = bQ
	bT = bR
	bn = bS
	goto J
cx:
	bO = m.Env.PyObject_GetIter(m, w)
	a = m.M
	if bO != 0 {
		goto cX
	}
	fY = 0
cY:
	bP = 0
	J = 0
	K = d
	L = e
	N = 754
	O = fY
	P = bP
	Q = w
	R = bP
	S = bP
	T = bP
	U = c
	goto a
cy:
	fV = fU + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = fV
	fW = 0
	da = fV
	bQ = w
	bR = fW
	bS = fW
	goto aU
cZ:
	kk = *(*int32)(unsafe.Add(a, uint32(w)))
	da = kk
	bQ = bO
	bR = -1
	bS = fX
	goto aU
cX:
	kj = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(kj)+112))
	if fX != 0 {
		goto cZ
	}
	fY = bO
	goto cY
i:
	az = bw
	aA = b
	aB = d
	aC = e
	aD = bx
	aE = i
	aF = r
	aG = q
	aH = g
	aI = c
	goto e
aV:
	bw = 0
	bx = 755
	goto i
O:
	J = dw
	K = d
	L = e
	N = dx
	O = i
	P = 0
	Q = o
	R = r
	S = q
	T = g
	U = c
	goto a
c0:
	hN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hN {
		goto aW
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hO
	if hO != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aW:
	hP = 755
	lQ = Fn9134(m)
	a = m.M
	if lQ == 0 {
		goto c1
	}
	bw = Z
	bx = hP
	goto i
p:
	f6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < f6 {
		goto aX
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = f7
	if f7 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aX:
	f8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f8 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f8 + 1
c2:
	a5 = F
	a6 = c
	a7 = d
	aK = b
	a8 = r
	a9 = e
	ba = q
	bb = c
	goto aa
cz:
	f4 = m.T0[bn].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if f4 != 0 {
		g = f4
		aQ = G
		goto cB
	}
	f5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f5 == 0 {
		goto p
	}
	ko = m.G25
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = Fn9061(m, f5, kp)
	a = m.M
	if kq != 0 {
		goto c3
	}
	az = 0
	aA = b
	aB = d
	aC = e
	aD = 754
	aE = i
	aF = r
	aG = q
	aH = F
	aI = c
	goto e
aG:
	*(*int32)(unsafe.Add(a, uint32(de))) = f3 + 1
	df = de
	goto aH
cA:
	if f0 <= G {
		goto p
	}
	dd = *(*int32)(unsafe.Add(a, uint32(i+16+G<<2)))
	f2 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < f2 {
		df = dd
		goto aH
	}
	f3 = f2
	de = dd
	goto aG
c3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
cC:
	gd = m.Env.PyErr_Occurred(m)
	a = m.M
	if gd == 0 {
		goto c4
	}
	kt = m.G15
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_GivenExceptionMatches(m, gd, ku)
	a = m.M
	if kv == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c4:
	ge = Fn9040(m, dg)
	a = m.M
	if ge == 0 {
		goto aV
	}
	H = ge
	goto aI
cD:
	kz = m.Env.PyObject_GetAttr(m, d, gf)
	a = m.M
	I = kz
	goto cE
cF:
	gi = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if 0 <= gi {
		gj = gi
		goto cG
	}
	ap = H
	aq = d
	ar = e
	as = 755
	at = i
	au = I
	av = r
	aw = q
	ax = g
	ay = c
	goto c
cH:
	an = kF
	goto cI
cK:
	dh = *(*int32)(unsafe.Add(a, uint32(H)+8))
	di = *(*int32)(unsafe.Add(a, uint32(H)+12))
	gn = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < gn {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = gn + 1
c5:
	gp = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < gp {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = gp + 1
c6:
	gq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gq {
		goto aY
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gr
	if gr != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aY:
	bp = dh
	aR = di
	gs = 3
	gt = b + 132
	goto cL
aZ:
	goto c0
aQ:
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
	h = gX
	f = gY
	goto q
c7:
	gR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gR {
		goto a0
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gS
	if gS != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a0:
	kS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(kS)+112))
	Z = m.T0[dn].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if Z != 0 {
		goto c8
	}
	hM = 0
	goto aZ
a1:
	dw = 0
	dx = 755
	goto O
cN:
	x = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if x != 0 {
		goto c7
	}
	goto a1
aO:
	*(*int32)(unsafe.Add(a, uint32(dm))) = gN + 1
	br = dm
	bs = gO
	goto aP
c9:
	bV = *(*int32)(unsafe.Add(a, uint32(o)+16))
	gL = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gL {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = gL + 1
da:
	dl = *(*int32)(unsafe.Add(a, uint32(o)+20))
	gM = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741824 <= gM {
		br = dl
		bs = bV
		goto aP
	}
	gN = gM
	dm = dl
	gO = bV
	goto aO
aN:
	if bq < 3 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	kL = m.G1
	kM = m.G24
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = m.Env.PyErr_Format(m, kN, kL+94881, b+32)
	a = m.M
	goto a1
cM:
	gH = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if gH == 2 {
		goto c9
	}
	bq = gH
	goto aN
db:
	dk = 0
	gI = 755
	if bq < dk {
		dw = dk
		dx = gI
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bq
	gJ = m.G1
	if bq == 1 {
		goto dc
	}
	gK = 24961
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gJ + gK
	kP = m.G24
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = m.Env.PyErr_Format(m, kQ, gJ+48057, b+48)
	a = m.M
	dw = dk
	dx = gI
	goto O
dc:
	gK = 95378
	goto dd
c8:
	bt = m.T0[dn].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if bt == 0 {
		hM = 1
		goto aZ
	}
	gT = 0
	kT = m.T0[dn].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	kU = Fn9137(m, kT)
	a = m.M
	if !(gT <= kU) {
		cb = Z
		cc = q
		cd = r
		ce = x
		cf = d
		cg = e
		ch = 755
		ci = i
		cj = bt
		ck = gT
		cl = g
		cm = c
		goto ae
	}
	gU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gU {
		h = bt
		f = Z
		goto q
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gV
	if gV != 0 {
		h = bt
		f = Z
		goto q
	}
	gW = x
	gX = bt
	gY = Z
	goto aQ
cP:
	g3 = 0
	g4 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if g3 <= g4 {
		g5 = g4
		goto cQ
	}
	az = g3
	aA = b
	aB = d
	aC = e
	aD = 756
	aE = i
	aF = h
	aG = f
	aH = g
	aI = c
	goto e
a2:
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
	F = g
	q = f
	r = h
	G = aQ
	goto h
cR:
	dp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	lb = m.G20
	if dp != lb {
		goto de
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < g7 {
		ao = g
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = g7 + 1
	ao = g
a3:
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[537])))
	Y = m.Env.PyUnicode_Concat(m, lo, ao)
	a = m.M
	if Y != 0 {
		goto df
	}
	aa = ao
	ab = b
	ac = d
	ad = e
	ae = 759
	af = i
	ag = h
	ah = f
	ai = g
	aj = c
	goto b
cS:
	k0 = m.G34
	if do != k0 {
		goto dg
	}
	k1 = m.G34
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+44))
	k3 = m.T0[k2].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	bW = k3
a4:
	if bW != 0 {
		t = bW
		goto aS
	}
	az = 0
	aA = b
	aB = d
	aC = e
	aD = 757
	aE = i
	aF = h
	aG = f
	aH = g
	aI = c
	goto e
dg:
	k4 = m.G33
	if do == k4 {
		k5 = m.G33
		k6 = *(*int32)(unsafe.Add(a, uint32(k5)+44))
		k7 = m.T0[k6].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		bW = k7
		goto a4
	}
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[533])))
	la = m.Env.PyObject_Format(m, f, k9)
	a = m.M
	bW = la
	goto a4
de:
	lc = m.G34
	if dp != lc {
		goto dh
	}
	ld = m.G34
	le = *(*int32)(unsafe.Add(a, uint32(ld)+44))
	lf = m.T0[le].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	bX = lf
a5:
	if bX != 0 {
		ao = bX
		goto a3
	}
	aa = 0
	ab = b
	ac = d
	ad = e
	ae = 759
	af = i
	ag = h
	ah = f
	ai = g
	aj = c
	goto b
dh:
	lg = m.G33
	if dp == lg {
		lh = m.G33
		li = *(*int32)(unsafe.Add(a, uint32(lh)+44))
		lj = m.T0[li].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		bX = lj
		goto a5
	}
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[533])))
	lm = m.Env.PyObject_Format(m, g, ll)
	a = m.M
	bX = lm
	goto a5
df:
	g8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < g8 {
		goto a6
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = g9
	if g9 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a6:
	ha = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ha <= bY {
		goto a7
	}
	if bY <= ha>>1 {
		goto a7
	}
	hb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hb {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = hb + 1
di:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bY + 1
	lp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(lp+bY<<2))) = Y
dj:
	hc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hc {
		F = g
		q = f
		r = h
		G = aQ
		goto h
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hd
	if hd != 0 {
		F = g
		q = f
		r = h
		G = aQ
		goto h
	}
	hL = Y
	goto a2
a7:
	lq = m.Env.PyList_Append(m, c, Y)
	a = m.M
	if lq != -1 {
		goto dj
	}
	cn = 0
	co = b
	cp = d
	cq = e
	cr = 759
	cs = i
	ct = Y
	cu = h
	cv = f
	cw = g
	cx = c
	goto ac
cT:
	ls = m.G34
	if dq != ls {
		goto dk
	}
	lt = m.G34
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+44))
	lv = m.T0[lu].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	bZ = lv
a8:
	if bZ != 0 {
		y = bZ
		goto aT
	}
	hf = 0
	J = hf
	K = d
	L = e
	N = 757
	O = i
	P = hf
	Q = t
	R = h
	S = f
	T = g
	U = c
	goto a
dk:
	lw = m.G33
	if dq == lw {
		lx = m.G33
		ly = *(*int32)(unsafe.Add(a, uint32(lx)+44))
		lz = m.T0[ly].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		bZ = lz
		goto a8
	}
	lA = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[533])))
	lC = m.Env.PyObject_Format(m, h, lB)
	a = m.M
	bZ = lC
	goto a8
cW:
	b0 = ds >> 1
	hp = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if hp&32 == 0 {
		goto dl
	}
	if hp&64 != 0 {
		goto dm
	}
	hq = 28
dn:
	hr = p + hq
do:
	hs = int32(base.Ui32(int32(2147483647)) >> (uint(b0) % 32))
	if hs < hh {
		goto a9
	}
	ht = 0
	aS = ht
	dt = ht
dp:
	bu = *(*int32)(unsafe.Add(a, uint32(b+144+dt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	if bv == 0 {
		hy = aS
		goto dq
	}
	if hs-bv < aS {
		goto a9
	}
	du = *(*int32)(unsafe.Add(a, uint32(bu)+16))
	if du&32 == 0 {
		goto dr
	}
	if du&64 != 0 {
		goto ds
	}
	hu = 28
dt:
	hv = bu + hu
du:
	if int32(uint32(du)>>2)&7 != int32(1)<<(uint(b0)%32) {
		goto dv
	}
	hw = bv << (uint(b0) % 32)
	if hw == 0 {
		goto ba
	}
	base.MemoryCopy(m, int32(int64(hr)+int64(aS<<(uint(b0)%32))), hv, hw)
ba:
	hy = bv + aS
dq:
	hz = dt + 4
	if hz != 16 {
		aS = hy
		dt = hz
		goto dp
	}
	hA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hA {
		goto bb
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hB
	if hB != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bb:
	hC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hC {
		goto bc
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hD
	if hD != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bc:
	hE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hE <= b1 {
		goto bd
	}
	if b1 <= hE>>1 {
		goto bd
	}
	hF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hF {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = hF + 1
dw:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b1 + 1
	lL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(lL+b1<<2))) = p
dx:
	hJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hJ {
		F = g
		q = f
		r = h
		G = aQ
		goto h
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hK
	if hK != 0 {
		F = g
		q = f
		r = h
		G = aQ
		goto h
	}
	hL = p
	goto a2
cU:
	ds = hn
	goto cV
dl:
	lI = *(*int32)(unsafe.Add(a, uint32(p)+28))
	hr = lI
	goto do
dm:
	hq = 20
	goto dn
bd:
	lP = m.Env.PyList_Append(m, c, p)
	a = m.M
	if lP != -1 {
		goto dx
	}
	aa = p
	ab = b
	ac = d
	ad = e
	ae = 757
	af = i
	ag = h
	ah = f
	ai = g
	aj = c
	goto b
be:
	hG = *(*int32)(unsafe.Add(a, uint32(p)))
	if hG <= 1073741823 {
		goto dy
	}
	aU = 0
	aV = d
	aW = e
	aX = 757
	aY = i
	aZ = y
	a0 = t
	a1 = h
	a2 = f
	a3 = g
	a4 = c
	goto f
a9:
	lM = m.G1
	lN = m.G28
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	m.Env.PyErr_SetString(m, lO, lM+50295)
	a = m.M
	goto be
dr:
	lJ = *(*int32)(unsafe.Add(a, uint32(bu)+28))
	hv = lJ
	goto du
ds:
	hu = 20
	goto dt
dv:
	hx = 0
	lK = m.Env.PyUnicode_CopyCharacters(m, p, aS, bu, hx, bv)
	a = m.M
	if lK < hx {
		goto be
	}
	goto ba
dy:
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hH
	hI = 757
	dv = 0
	if hH == dv {
		h2 = dv
		h3 = p
		h4 = d
		h5 = e
		h6 = hI
		h7 = i
		h8 = y
		h9 = t
		ia = h
		ib = f
		ic = g
		id = c
		goto ad
	}
	aU = dv
	aV = d
	aW = e
	aX = hI
	aY = i
	aZ = y
	a0 = t
	a1 = h
	a2 = f
	a3 = g
	a4 = c
	goto f
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hM
	hQ = m.G1
	if Z != 0 {
		goto dz
	}
	hR = 24961
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hQ + hR
	lR = m.G24
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = m.Env.PyErr_Format(m, lS, hQ+48057, b+64)
	a = m.M
	bw = Z
	bx = hP
	goto i
dz:
	hR = 95378
	goto dA
bD:
	hY = 95378
	goto bE
bB:
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = h1
	if h1 != 0 {
		aU = cb
		aV = cf
		aW = cg
		aX = ch
		aY = ci
		aZ = cj
		a0 = ck
		a1 = cd
		a2 = cc
		a3 = cl
		a4 = cm
		goto f
	}
	h2 = cb
	h3 = ce
	h4 = cf
	h5 = cg
	h6 = ch
	h7 = ci
	h8 = cj
	h9 = ck
	ia = cd
	ib = cc
	ic = cl
	id = cm
	goto ad
}
func Fn9308(m *base.Module) int32 {
	a := m.M
	var w, b, d, x, y, j, e, z, A, B, C, k, l, n, o, D int32
	var p, f, E, F, G, H, q, g, I, J, K, r, h, L, N, s int32
	var i, O, P, t, c, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, u, v int32
	var ag, ah, ai, aj, ak, al int64
	w = m.G0
	b = w - 96
	m.G0 = b
	d = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[538])))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	ag = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[539])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ag
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[540])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	ah = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[541])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	j = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[542]))) = j
	if j == 0 {
		goto a
	}
	e = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[543])))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	A = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[544])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	B = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[545])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[546])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	k = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[547]))) = k
	if k == 0 {
		goto a
	}
	l = m.G1
	ai = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	n = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[548]))) = n
	if n == 0 {
		goto a
	}
	o = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[543])))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	p = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[549]))) = p
	if p == 0 {
		goto a
	}
	f = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[543])))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[550])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[551])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	H = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[552])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	q = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[553]))) = q
	if q == 0 {
		goto a
	}
	g = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[543])))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	J = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[550])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[544])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	r = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[554]))) = r
	if r == 0 {
		goto a
	}
	h = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[543])))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	N = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[555])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[556]))) = s
	if s == 0 {
		goto a
	}
	i = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[543])))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	P = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[550])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	t = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[557]))) = t
	if t == 0 {
		goto a
	}
	c = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[558])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[559])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	S = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[560])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	aj = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[561])))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[562])))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ak
	T = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[563])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	U = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[564])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[565])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V
	W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[566])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[567])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[568])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[569])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[570])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[571])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[572])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[573])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	al = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[574])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[575])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[576])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af
	u = m.Env.PyTuple_FromArray(m, b, int32(22))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[577]))) = u
	if u != 0 {
		v = 0
		goto b
	}
a:
	v = -1
b:
	m.G0 = b + 96
	return v
}
